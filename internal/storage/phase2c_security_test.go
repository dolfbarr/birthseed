package storage_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/storage"
)

func TestAUD15WorldDataSQLiteSHA256AndQueryOnlyPragma(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "worlddata.sqlite")
	countries := []storage.WorldCountryRecord{
		{ISO3: "DEU", NameEN: "Germany", NameRU: "Германия", Region: "europe", CurrencyCode: "eur", CurrencySymbol: "€", BaseFX: 0.92, Population: 84_000_000, AnnualBirths: 700_000, GDPPerCapitaUSD: 54_000, LifeExpectancy: 81.4, Tier: "high"},
		{ISO3: "USA", NameEN: "United States", NameRU: "США", Region: "north_america", CurrencyCode: "usd", CurrencySymbol: "$", BaseFX: 1.0, Population: 335_000_000, AnnualBirths: 3_600_000, GDPPerCapitaUSD: 82_000, LifeExpectancy: 79.1, Tier: "high"},
	}
	cities := []storage.WorldCityRecord{
		{ID: "world:city:deu_berlin", CountryISO3: "DEU", NameEN: "Berlin", NameRU: "Берлин", Population: 3_700_000, CostOfLivingMult: 1.05, RentIndex: 1.1, MedianFormalWage: 450_000, MonthlyDepthUSD: 140_000_000, IsCapital: true},
		{ID: "world:city:usa_nyc", CountryISO3: "USA", NameEN: "New York", NameRU: "Нью-Йорк", Population: 8_500_000, CostOfLivingMult: 1.35, RentIndex: 1.5, MedianFormalWage: 650_000, MonthlyDepthUSD: 300_000_000},
	}
	if err := storage.WriteWorldDataSQLite(ctx, dbPath, countries, cities, nil, nil); err != nil {
		t.Fatalf("WriteWorldDataSQLite: %v", err)
	}

	// Wrong SHA-256 must fail before opening SQLite.
	if _, err := storage.OpenWorldDataStoreVerified(ctx, dbPath, strings.Repeat("0", 64)); err == nil || !errors.Is(err, storage.ErrWorldDataSchema) {
		t.Fatalf("expected ErrWorldDataSchema on SHA-256 mismatch, got: %v", err)
	}

	// Valid open succeeds with query_only(ON) & trusted_schema(OFF).
	st, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = st.Close() }()
	cCnt, _, err := st.Counts(ctx)
	if err != nil || cCnt != 2 {
		t.Fatalf("unexpected worlddata counts: %d (%v)", cCnt, err)
	}
}

package modern_test

import (
	"encoding/json"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestSimLODCodecV1V2AndUpcaster(t *testing.T) {
	baseCountry := modern.SimLODCountry{
		ISO3:            "USA",
		NameEN:          "United States",
		NameRU:          "США",
		Region:          "north_america",
		CurrencyCode:    "usd",
		CurrencySymbol:  "$",
		BaseFX:          1.0,
		FXRate:          1.0,
		Population:      330_000_000,
		AnnualBirths:    3_600_000,
		GDPPerCapitaUSD: 80_000,
		PotentialGDP:    25_000_000_000,
		GDPGrowth:       0.02,
		Inflation:       0.025,
		PolicyRate:      0.045,
		Unemployment:    0.04,
		Stability:       82,
		CPIIndex:        1.02,
		LifeExpectancy:  78.5,
		IncomeGini:      0.41,
		WealthGini:      0.85,
	}
	baseCity := modern.SimLODCity{
		ID:               "modern:city:nyc",
		CountryISO3:      "USA",
		NameEN:           "New York",
		NameRU:           "Нью-Йорк",
		Population:       8_500_000,
		Latitude:         40.71,
		Longitude:        -74.0,
		TZOffset:         -5,
		IsCapital:        false,
		SectorBonuses:    map[string]float64{"tech": 0.15},
		CostOfLivingMult: 1.45,
	}
	modern.RegisterSimLODStaticProvider(func() (map[string]modern.SimLODCountry, map[string]modern.SimLODCity) {
		return map[string]modern.SimLODCountry{"USA": baseCountry}, map[string]modern.SimLODCity{"modern:city:nyc": baseCity}
	})

	// Empty SimLOD marshals to "{}" and unmarshals cleanly.
	emptyRaw, err := json.Marshal(modern.SimLODComponent{})
	if err != nil || string(emptyRaw) != "{}" {
		t.Fatalf("empty marshal mismatch: raw=%q err=%v", string(emptyRaw), err)
	}
	var emptyDecoded modern.SimLODComponent
	if err := json.Unmarshal(emptyRaw, &emptyDecoded); err != nil || len(emptyDecoded.Countries) != 0 || len(emptyDecoded.Cities) != 0 {
		t.Fatalf("empty unmarshal mismatch: %+v err=%v", emptyDecoded, err)
	}

	// Mixed matching baseline entries (compact v2) + custom unmatched entries (Full lossless).
	modCountry := baseCountry
	modCountry.ISO3 = "ZZZ"
	modCountry.NameEN = "Customland"
	modCity := baseCity
	modCity.ID = "modern:city:custom"
	modCity.SectorBonuses = map[string]float64{"mining": 0.30}

	liveCountry := baseCountry
	liveCountry.Population = 331_234_567
	liveCountry.Inflation = 0.031
	liveCity := baseCity
	liveCity.Population = 8_650_000
	liveCity.MonthlyDepthUSD = 999_000

	comp := modern.SimLODComponent{
		Countries: []modern.SimLODCountry{liveCountry, modCountry},
		Cities:    []modern.SimLODCity{liveCity, modCity},
	}
	v2Raw, err := json.Marshal(comp)
	if err != nil {
		t.Fatalf("marshal v2: %v", err)
	}
	if strings.Contains(string(v2Raw), "United States") || !strings.Contains(string(v2Raw), "Customland") {
		t.Fatalf("expected baseline static fields omitted & custom preserved in v2 payload: %s", string(v2Raw))
	}

	var decodedV2 modern.SimLODComponent
	if err := json.Unmarshal(v2Raw, &decodedV2); err != nil {
		t.Fatalf("unmarshal v2: %v", err)
	}
	if len(decodedV2.Countries) != 2 || decodedV2.Countries[0].NameEN != "United States" || decodedV2.Countries[0].Population != 331_234_567 || decodedV2.Countries[1].NameEN != "Customland" {
		t.Fatalf("decoded v2 countries mismatch: %+v", decodedV2.Countries)
	}
	if len(decodedV2.Cities) != 2 || decodedV2.Cities[0].NameEN != "New York" || decodedV2.Cities[0].MonthlyDepthUSD != 999_000 || decodedV2.Cities[1].SectorBonuses["mining"] != 0.30 {
		t.Fatalf("decoded v2 cities mismatch: %+v", decodedV2.Cities)
	}

	// Legacy v1 wire decode + upcaster through ComponentRegistry.ValidateEnvelope.
	v1JSON := json.RawMessage(`{"countries":[{"iso3":"USA","name_en":"United States","population":330000000}],"cities":[{"id":"modern:city:nyc","country_iso3":"USA","name_en":"New York","population":8500000}]}`)
	var decodedV1 modern.SimLODComponent
	if err := json.Unmarshal(v1JSON, &decodedV1); err != nil || len(decodedV1.Countries) != 1 || len(decodedV1.Cities) != 1 {
		t.Fatalf("legacy v1 unmarshal failed: %+v err=%v", decodedV1, err)
	}
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	up, err := reg.ValidateEnvelope(modern.CompSimLOD, kernel.ComponentEnvelope{
		SchemaVersion: 1,
		Payload:       v1JSON,
	})
	if err != nil || up.SchemaVersion != 2 {
		t.Fatalf("SimLOD v1->v2 upcast failed: ver=%d err=%v", up.SchemaVersion, err)
	}
	up2, err := reg.ValidateEnvelope(modern.CompSimLOD, kernel.ComponentEnvelope{
		SchemaVersion: 2,
		Payload:       v2Raw,
	})
	if err != nil || up2.SchemaVersion != 2 {
		t.Fatalf("SimLOD v2 ValidateEnvelope failed: ver=%d err=%v", up2.SchemaVersion, err)
	}

	// Unsupported version and missing baseline error guards.
	if err := json.Unmarshal([]byte(`{"v":99}`), &decodedV2); err == nil {
		t.Fatal("expected unsupported version error for v=99")
	}
	if err := json.Unmarshal([]byte(`{"v":2,"c":[{"iso3":"MISSING"}]}`), &decodedV2); err == nil {
		t.Fatal("expected error for missing compact country baseline")
	}
	if err := json.Unmarshal([]byte(`{"v":2,"ci":[{"id":"modern:city:missing"}]}`), &decodedV2); err == nil {
		t.Fatal("expected error for missing compact city baseline")
	}
	if err := json.Unmarshal([]byte(`{bad`), &decodedV2); err == nil {
		t.Fatal("expected error on malformed JSON")
	}
}

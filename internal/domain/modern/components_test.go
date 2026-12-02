package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestRegisterAllModernComponentsAndRoundTrip(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll failed: %v", err)
	}
	// Duplicate call must error cleanly.
	if err := modern.RegisterAll(reg); err == nil {
		t.Fatal("expected error registering modern components twice")
	}

	e := &kernel.Entity{ID: 1, Kind: kernel.KindCountry}
	want := modern.CountryComponent{
		ISO3:     "DEU",
		Currency: "eur",
		CPIIndex: 1.0,
		TZOffset: 1,
	}
	if err := kernel.SetComponent(e, reg, modern.CompCountry, want); err != nil {
		t.Fatalf("SetComponent country: %v", err)
	}
	got, ok, err := kernel.GetComponent[modern.CountryComponent](e, reg, modern.CompCountry)
	if err != nil || !ok || got.ISO3 != "DEU" || got.Currency != "eur" {
		t.Fatalf("GetComponent country mismatch: got=%+v ok=%v err=%v", got, ok, err)
	}
	for _, id := range []string{
		modern.CompCountry, modern.CompCity, modern.CompMarket,
		modern.CompFirm, modern.CompPerson, modern.CompProperty, modern.CompBond,
	} {
		if !reg.Has(id) {
			t.Fatalf("missing registered component %q", id)
		}
	}
}

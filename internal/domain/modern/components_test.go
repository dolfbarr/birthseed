package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestRegisterAllAndRoundTripComponents(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	// Second RegisterAll must fail cleanly on duplicate registration.
	if err := modern.RegisterAll(reg); err == nil {
		t.Fatal("expected error on duplicate RegisterAll")
	}

	ent := &kernel.Entity{ID: 1, Kind: kernel.KindPerson, Alive: true}
	if err := kernel.SetComponent(ent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:      18,
		BandwidthCap:  100,
		LifestyleTier: modern.LifestyleModest,
		Mode:          modern.LaunchModeTrueRandom Birth,
	}); err != nil {
		t.Fatalf("SetComponent person: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID:   "software_engineer",
		SectorID:      "tech",
		RemoteTier:    modern.RemoteRegional,
		MonthlySalary: 450_000,
	}); err != nil {
		t.Fatalf("SetComponent career: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompItem, modern.ItemComponent{
		DefID:         "workstation_pro",
		Currency:      "usd",
		PurchasePrice: 250_000,
		Liquidity:     0.65,
	}); err != nil {
		t.Fatalf("SetComponent item: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: 10, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
	}); err != nil {
		t.Fatalf("SetComponent property: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: 5, Currency: "usd", Principal: 500_000, YieldRate: 0.045,
	}); err != nil {
		t.Fatalf("SetComponent bond: %v", err)
	}

	pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	if err != nil || !ok || pc.AgeYears != 18 || pc.BandwidthCap != 100 {
		t.Fatalf("GetComponent person mismatch: %+v ok=%v err=%v", pc, ok, err)
	}
	cc, ok, err := kernel.GetComponent[modern.CareerComponent](ent, reg, modern.CompCareer)
	if err != nil || !ok || cc.RemoteTier != modern.RemoteRegional {
		t.Fatalf("GetComponent career mismatch: %+v ok=%v err=%v", cc, ok, err)
	}
	ic, ok, err := kernel.GetComponent[modern.ItemComponent](ent, reg, modern.CompItem)
	if err != nil || !ok || ic.DefID != "workstation_pro" {
		t.Fatalf("GetComponent item mismatch: %+v ok=%v err=%v", ic, ok, err)
	}
}

package modern_test

import (
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

type mockModernCatalog struct {
	items map[string]kernel.ItemDef
}

func TestStorytellerConfigLiquidAndNetWorthAndForeignCity(t *testing.T) {
	t.Parallel()

	calm := modern.StorytellerConfigFor(modern.PresetCalm)
	bal := modern.StorytellerConfigFor("")
	intense := modern.StorytellerConfigFor(modern.PresetIntense)
	if calm.NarrativeGapTicks <= bal.NarrativeGapTicks || intense.NarrativeGapTicks >= bal.NarrativeGapTicks {
		t.Fatalf("unexpected narrative gap ordering: calm=%d bal=%d intense=%d", calm.NarrativeGapTicks, bal.NarrativeGapTicks, intense.NarrativeGapTicks)
	}
	if calm.OppNormalSpawnChance >= bal.OppNormalSpawnChance || intense.OppNormalSpawnChance <= bal.OppNormalSpawnChance {
		t.Fatalf("unexpected opp spawn chance ordering: calm=%v bal=%v intense=%v", calm.OppNormalSpawnChance, bal.OppNormalSpawnChance, intense.OppNormalSpawnChance)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.90},
	}, 1, 2, 3)

	usa := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usa, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd"})
	deu := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deu, reg, modern.CompCountry, modern.CountryComponent{ISO3: "DEU", Currency: "eur"})
	nyc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(nyc, reg, modern.CompCity, modern.CityComponent{CountryID: usa.ID})
	berlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(berlin, reg, modern.CompCity, modern.CityComponent{CountryID: deu.ID})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:           30,
		ResidenceCountryID: usa.ID,
		ResidenceCityID:    nyc.ID,
		OffshoreBalanceUSD: 500_000,
	})
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 900_000, "init") // $10,000 USD at 0.90

	if liq := modern.ComputeLiquidUSD(ws, actor.ID); liq != 1_000_000 {
		t.Fatalf("expected liquid USD 1_000_000, got %d", liq)
	}

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{
		CityID:       nyc.ID,
		Currency:     "usd",
		CurrentValue: 25_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	if nw := modern.EstimateNetWorthUSD(ws, reg, actor.ID); nw != 26_500_000 {
		t.Fatalf("expected composite net worth 26_500_000, got %d", nw)
	}

	fCity, fCountry, ok := modern.PickForeignExpatCity(ws, reg, usa.ID, ws.RNG)
	if !ok || fCity != berlin.ID || fCountry != deu.ID {
		t.Fatalf("expected foreign city berlin (%d, %d), got (%d, %d, ok=%v)", berlin.ID, deu.ID, fCity, fCountry, ok)
	}

	berlin.Alive = false
	if _, _, ok := modern.PickForeignExpatCity(ws, reg, usa.ID, ws.RNG); ok {
		t.Fatal("expected ok=false when no living foreign cities exist")
	}
}

func (m mockModernCatalog) ItemDef(id string) (kernel.ItemDef, bool) {
	v, ok := m.items[id]
	return v, ok
}

func (mockModernCatalog) ResourceDef(_ kernel.ResourceID) (kernel.ResourceDef, bool) {
	return kernel.ResourceDef{}, false
}

func (mockModernCatalog) Render(_, key string, _ map[string]kernel.ParamValue, _ func(kernel.EntityID) string) string {
	return key
}

func (mockModernCatalog) StatDef(id kernel.StatID) (kernel.StatDef, bool) {
	return kernel.StatDef{ID: id}, false
}
func (mockModernCatalog) SimPackHash() string { return "test" }

func TestWorldHelpersFXTaxAndSeverancePayer(t *testing.T) {
	t.Parallel()

	// 1. ConvertCurrencyFX handles nil/zero, matching currencies, unknown FX rates, and cross-currency math.
	if got := modern.ConvertCurrencyFX(nil, 500, "usd", "eur"); got != 500 {
		t.Fatalf("expected nil WorldState pass-through 500, got %d", got)
	}
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 0.80},
	}, 1, 2, 3)
	if got := modern.ConvertCurrencyFX(ws, 0, "usd", "eur"); got != 0 {
		t.Fatalf("expected zero amount unchanged, got %d", got)
	}
	if got := modern.ConvertCurrencyFX(ws, 1_000, "USD", "usd"); got != 1_000 {
		t.Fatalf("expected identical case-normalized currency unchanged, got %d", got)
	}
	if got := modern.ConvertCurrencyFX(ws, 1_000, "usd", "unknown"); got != 1_000 {
		t.Fatalf("expected missing FX fallback pass-through, got %d", got)
	}
	if got := modern.ConvertCurrencyFX(ws, 1_000, "usd", "eur"); got != 800 {
		t.Fatalf("expected 1000 USD -> 800 EUR at 0.80 FX, got %d", got)
	}

	// 2. WithholdIncomeTax handles guards, clamping >0.65 / <0, and deposits tax into Treasury.
	trUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	trDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", IncomeTaxRate: -0.10, TreasuryID: trUS.ID, HouseholdPoolID: hhUS.ID,
	})
	de := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(de, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", IncomeTaxRate: 0.90, TreasuryID: trDE.ID, HouseholdPoolID: hhDE.ID, // clamped to 0.65
	})
	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, alice.ID, "eur", 100_000, "init")

	if net := modern.WithholdIncomeTax(nil, reg, alice.ID, modern.PersonComponent{}, "eur", 10_000); net != 10_000 {
		t.Fatalf("expected nil guard net=10000, got %d", net)
	}
	if net := modern.WithholdIncomeTax(ws, reg, alice.ID, modern.PersonComponent{TaxResidencyCountryID: us.ID}, "usd", 10_000); net != 10_000 {
		t.Fatalf("expected negative tax rate clamped to 0, net=%d", net)
	}
	if net := modern.WithholdIncomeTax(ws, reg, alice.ID, modern.PersonComponent{TaxResidencyCountryID: de.ID}, "eur", 10_000); net != 3_500 || ws.Ledger.Balance(trDE.ID, "eur") != 6_500 {
		t.Fatalf("expected >0.65 tax clamped to 0.65 (net=3500, treasury=6500), got net=%d tr=%d", net, ws.Ledger.Balance(trDE.ID, "eur"))
	}

	// 3. ResolveSeverancePayer covers nil, liquid firm vs liquid pool, employer country pool fallback,
	// residence country pool fallback, and zero fallback.
	if pid, od := modern.ResolveSeverancePayer(nil, reg, 99, de.ID, modern.PersonComponent{}, "eur", 1_000); pid != 99 || od {
		t.Fatalf("expected nil guard return (99, false), got (%d, %v)", pid, od)
	}
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = ws.Ledger.Mint(0, firm.ID, "eur", 50_000, "firm_cash")
	if pid, od := modern.ResolveSeverancePayer(ws, reg, firm.ID, de.ID, modern.PersonComponent{ResidenceCountryID: us.ID}, "eur", 10_000); pid != firm.ID || od {
		t.Fatalf("expected liquid firm (firmID, false), got (%d, %v)", pid, od)
	}
	_ = ws.Ledger.Mint(0, hhDE.ID, "eur", 50_000, "pool_cash")
	if pid, od := modern.ResolveSeverancePayer(ws, reg, hhDE.ID, de.ID, modern.PersonComponent{}, "eur", 10_000); pid != hhDE.ID || !od {
		t.Fatalf("expected liquid pool (hhDE, true), got (%d, %v)", pid, od)
	}
	brokeFirm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	if pid, od := modern.ResolveSeverancePayer(ws, reg, brokeFirm.ID, de.ID, modern.PersonComponent{ResidenceCountryID: us.ID}, "eur", 10_000); pid != hhDE.ID || !od {
		t.Fatalf("expected broke firm fallback to employer country hhDE, got (%d, %v)", pid, od)
	}
	if pid, od := modern.ResolveSeverancePayer(ws, reg, brokeFirm.ID, 0, modern.PersonComponent{ResidenceCountryID: us.ID}, "usd", 10_000); pid != hhUS.ID || !od {
		t.Fatalf("expected fallback to residence country hhUS when employerCountryID==0, got (%d, %v)", pid, od)
	}
	if pid, od := modern.ResolveSeverancePayer(ws, reg, brokeFirm.ID, 0, modern.PersonComponent{}, "usd", 10_000); pid != 0 || od {
		t.Fatalf("expected (0, false) when no payer or fallback pool exists, got (%d, %v)", pid, od)
	}

	// 4. ActiveCredTags filters foreign jurisdiction-scoped licenses and keeps domestic ones + actor.Tags.
	if got := modern.ActiveCredTags(ws, reg, nil, nil, "USA"); got != nil {
		t.Fatalf("expected nil ActiveCredTags for nil actor, got %v", got)
	}
	alice.Tags["legacy_cert"] = true
	cat := mockModernCatalog{items: map[string]kernel.ItemDef{
		"teaching_license": {ID: "teaching_license", JurisdictionScoped: true, GrantedTags: []string{"teaching_licensed"}},
	}}
	licUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(licUS, reg, modern.CompItem, modern.ItemComponent{DefID: "teaching_license", JurisdictionISO3: "USA"})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: licUS.ID, Kind: kernel.RelOwns})
	if tagsUS := modern.ActiveCredTags(ws, reg, cat, alice, "USA"); !slices.Contains(tagsUS, "teaching_licensed") || !slices.Contains(tagsUS, "legacy_cert") {
		t.Fatalf("expected teaching_licensed active in USA, got %v", tagsUS)
	}
	if tagsDE := modern.ActiveCredTags(ws, reg, cat, alice, "DEU"); slices.Contains(tagsDE, "teaching_licensed") || !slices.Contains(tagsDE, "legacy_cert") {
		t.Fatalf("expected USA license excluded in DEU, got %v", tagsDE)
	}

	// 5. StoryletChoiceDef EffectiveTraitGrantChance & IsBlockedByCongenital bounds.
	if (modern.StoryletChoiceDef{}).EffectiveTraitGrantChance() != 0 {
		t.Fatal("expected 0 chance when GrantTrait is empty")
	}
	if (modern.StoryletChoiceDef{GrantTrait: "ambitious"}).EffectiveTraitGrantChance() != modern.DefaultStoryletTraitGrantChance {
		t.Fatal("expected default chance when TraitGrantChance unset")
	}
	if (modern.StoryletChoiceDef{GrantTrait: "ambitious", TraitGrantChance: 0.75}).EffectiveTraitGrantChance() != 0.75 {
		t.Fatal("expected explicit TraitGrantChance")
	}
	if (modern.StoryletChoiceDef{GrantTrait: "ambitious", TraitGrantChance: 2.0}).EffectiveTraitGrantChance() != 1.0 {
		t.Fatal("expected clamped TraitGrantChance <= 1.0")
	}
	sc := modern.StoryletChoiceDef{BlocksCongenitalTraits: []string{modern.CongLame}}
	if !sc.IsBlockedByCongenital([]string{modern.CongLame}) || sc.IsBlockedByCongenital(nil) {
		t.Fatal("unexpected IsBlockedByCongenital result")
	}

	// 6. ComputeFirmEquityValue (short annualized history, >12m winsorized outlier, negative clamp) & EstimateNetWorthUSD.
	shortEV := modern.ComputeFirmEquityValue(modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{1_000, 1_000, 1_000},
		DebtPrincipal:  2_000,
	}, 5_000)
	if shortEV != 48_000+5_000-2_000 {
		t.Fatalf("expected short annualized equity 51000, got %d", shortEV)
	}
	if clamped := modern.ComputeFirmEquityValue(modern.FirmComponent{
		TrailingEBITDA: make([]kernel.Amount, 14),
		DebtPrincipal:  9_999,
	}, 100); clamped != 0 {
		t.Fatalf("expected underwater firm equity clamped to 0, got %d", clamped)
	}
	winsorized := modern.ComputeFirmEquityValue(modern.FirmComponent{
		TrailingEBITDA: []kernel.Amount{100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 100, 999_999},
	}, 0)
	// Last 12 items: eleven 100s + one 999,999 winsorized to 2*median=200 => TTM=1,300 => 4x=5,200.
	if winsorized != 5_200 {
		t.Fatalf("expected winsorized 4x TTM equity 5200, got %d", winsorized)
	}

	if got := modern.EstimateNetWorthUSD(nil, reg, alice.ID); got != 0 {
		t.Fatalf("expected nil WorldState NetWorthUSD 0, got %d", got)
	}
	pcNW := modern.PersonComponent{OffshoreBalanceUSD: 20_000}
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, pcNW)
	mkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(mkt, reg, modern.CompMarket, modern.MarketComponent{Currency: "eur", Price: 8_000})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: mkt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty": 2}})
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, modern.BondHoldingComponent{Currency: "eur", Principal: 8_000})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: bondEnt.ID, Kind: kernel.RelOwns})
	gearEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(gearEnt, reg, modern.CompItem, modern.ItemComponent{Currency: "usd", PurchasePrice: 2_000, Liquidity: 0.50})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: gearEnt.ID, Kind: kernel.RelOwns})
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(propEnt, reg, modern.CompProperty, modern.PropertyComponent{Currency: "eur", CurrentValue: 16_000})
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: propEnt.ID, Kind: kernel.RelOwns})
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(bizEnt, reg, modern.CompFirm, modern.FirmComponent{Currency: "usd", TrailingEBITDA: []kernel.Amount{500}})
	_ = ws.Ledger.Mint(0, bizEnt.ID, "usd", 1_000, "biz_cash")
	ws.Graph.Add(kernel.Relation{From: alice.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	ws.Contracts.Add(kernel.Contract{
		Kind:          "loan",
		Direction:     kernel.DirectionOutflow,
		Priority:      kernel.PriorityUnsecuredDebt,
		Payer:         alice.ID,
		Payee:         trUS.ID,
		Resource:      "usd",
		Amount:        100,
		ArrearsAmount: 5_000,
		Active:        true,
	})
	nw := modern.EstimateNetWorthUSD(ws, reg, alice.ID)
	if nw <= 0 {
		t.Fatalf("expected composite NetWorthUSD > 0, got %d", nw)
	}

	// Verify locked/pending KindPool trust escrows count in ComputeLockedTrustFundsUSD but NOT EstimateNetWorthUSD.
	lockedEscrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, lockedEscrow.ID, "eur", 80_000, "trust_locked") // $1,000 USD at 0.80 FX
	disbursedEscrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, disbursedEscrow.ID, "usd", 50_000, "trust_disbursed")
	pcNW.TrustFunds = []modern.TrustFundAccount{
		{
			ID:               "tf_locked",
			Kind:             "family",
			EscrowEntityID:   lockedEscrow.ID,
			Currency:         "eur",
			InitialPrincipal: 80_000,
			UnlockAge:        25,
			Status:           modern.TrustStatusLocked,
		},
		{
			ID:               "tf_disbursed",
			Kind:             "family",
			EscrowEntityID:   disbursedEscrow.ID,
			Currency:         "usd",
			InitialPrincipal: 50_000,
			UnlockAge:        18,
			Status:           modern.TrustStatusDisbursed,
		},
	}
	_ = kernel.SetComponent(alice, reg, modern.CompPerson, pcNW)
	if gotNW := modern.EstimateNetWorthUSD(ws, reg, alice.ID); gotNW != nw {
		t.Fatalf("unvested trust escrow leaked into NetWorthUSD: before=%d after=%d", nw, gotNW)
	}
	if lockedUSD := modern.ComputeLockedTrustFundsUSD(ws, reg, alice.ID); lockedUSD != 100_000 {
		t.Fatalf("expected ComputeLockedTrustFundsUSD == 100_000, got %d", lockedUSD)
	}
}

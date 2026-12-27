package sim

import (
	"encoding/json"
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func v480NewTestEngine(t *testing.T, seed uint64, iso3 string, age int, cashUSD kernel.Amount) *Engine {
	t.Helper()
	eng, err := NewPlayableModernEngine(seed, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     iso3,
		StartingAge:     age,
		StartingCashUSD: cashUSD,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(%s): %v", iso3, err)
	}
	return eng
}

func TestV480DisplayCurrencyFXMetadata(t *testing.T) {
	t.Parallel()
	eng := v480NewTestEngine(t, 48001, "DEU", 30, 500_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	// 1. Local currency, nominal basis
	eng.SetDisplayCurrency(DisplayCurrencyLocal)
	eng.SetDisplayPriceBasis(DisplayPriceBasisNominal)
	ovLocal := eng.WireOverview("en", "main")
	if ovLocal.DisplayCurrencyCode != "EUR" {
		t.Fatalf("expected DisplayCurrencyCode=EUR, got %q", ovLocal.DisplayCurrencyCode)
	}
	if ovLocal.DisplayCurrencySymbol == "" {
		t.Fatal("expected non-empty DisplayCurrencySymbol")
	}
	if math.Abs(ovLocal.DisplayPerLocalFX-1.0) > 1e-6 {
		t.Fatalf("expected DisplayPerLocalFX=1.0 for local nominal, got %v", ovLocal.DisplayPerLocalFX)
	}
	wantResConv, _ := eng.convertNominalToCurrency(100_000_00, ws.ReserveCurrency(), cc.Currency)
	wantResFX := float64(wantResConv) / 100_000_00.0
	if math.Abs(ovLocal.DisplayPerReserveFX-wantResFX) > 1e-6 {
		t.Fatalf("expected DisplayPerReserveFX=%v, got %v", wantResFX, ovLocal.DisplayPerReserveFX)
	}

	// 2. Local currency, real_2026 basis with elevated CPI
	cc.CPIIndex = 1.25
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
	eng.SetDisplayPriceBasis(DisplayPriceBasisReal2026)
	ovReal := eng.WireOverview("en", "main")
	if ovReal.DisplayCurrencyCode != "EUR" || ovReal.DisplayPerLocalFX <= 0 || ovReal.DisplayPerLocalFX >= 1.0 {
		t.Fatalf("expected deflated DisplayPerLocalFX in (0,1), got code=%q fx=%v", ovReal.DisplayCurrencyCode, ovReal.DisplayPerLocalFX)
	}
	if ovReal.DisplayPerReserveFX <= 0 || ovReal.DisplayPerReserveFX >= ovLocal.DisplayPerReserveFX {
		t.Fatalf("expected deflated DisplayPerReserveFX < nominal %v, got %v", ovLocal.DisplayPerReserveFX, ovReal.DisplayPerReserveFX)
	}

	// 3. Explicit display currency (GBP) + nominal basis
	eng.SetDisplayPriceBasis(DisplayPriceBasisNominal)
	eng.SetDisplayCurrency("gbp")
	ovGBP := eng.WireOverview("en", "main")
	if ovGBP.DisplayCurrencyCode != "GBP" || ovGBP.DisplayCurrencySymbol != "£" {
		t.Fatalf("expected GBP/£, got %q/%q", ovGBP.DisplayCurrencyCode, ovGBP.DisplayCurrencySymbol)
	}
	if ovGBP.DisplayPerLocalFX <= 0 || ovGBP.DisplayPerReserveFX <= 0 {
		t.Fatalf("expected positive GBP FX multipliers, got local=%v reserve=%v", ovGBP.DisplayPerLocalFX, ovGBP.DisplayPerReserveFX)
	}

	// 4. PPP 2026 basis
	eng.SetDisplayPriceBasis(DisplayPriceBasisPPP2026)
	ovPPP := eng.WireOverview("en", "main")
	if ovPPP.DisplayCurrencySymbol != "Int$" || ovPPP.DisplayPerLocalFX <= 0 || ovPPP.DisplayPerReserveFX <= 0 {
		t.Fatalf("unexpected PPP overview FX: sym=%q local=%v reserve=%v", ovPPP.DisplayCurrencySymbol, ovPPP.DisplayPerLocalFX, ovPPP.DisplayPerReserveFX)
	}

	// 5. Fallback empty currencies helper guard
	code, sym, pl, pr := eng.wireDisplayFXMeta("", "")
	if code == "" || sym == "" || pl <= 0 || pr <= 0 {
		t.Fatalf("wireDisplayFXMeta empty fallback failed: %q %q %v %v", code, sym, pl, pr)
	}
}

func TestV480QueryBusinessesWireParity(t *testing.T) {
	t.Parallel()
	eng := v480NewTestEngine(t, 48002, "USA", 38, 25_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	// Enable tax retainer, add granted patents (both localized key & raw fallback)
	pc.TaxRetainerActive = true
	pc.Patents = []modern.PatentRecord{
		{ID: "pat_1", TitleKey: "modern.patent.sector.tech", SectorID: "tech"},
		{ID: "pat_2", TitleKey: "Custom Quantum Codec", SectorID: "tech"},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Give actor an active private practice license item + startup discount
	licItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:license_medical", Alive: true})
	_ = kernel.SetComponent(licItem, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID:            "modern:item:license_medical",
		JurisdictionISO3: cc.ISO3,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: licItem.ID, Kind: kernel.RelOwns})

	// Add adult child heir candidate + living investor contact
	childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:heir_child", Alive: true, NameRef: kernel.NewTextRef("Alex Heir", nil)})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 85})

	invEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:inv", Alive: true, NameRef: kernel.NewTextRef("Morgan VC", nil)})
	_ = kernel.SetComponent(invEnt, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 45, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: invEnt.ID, Kind: kernel.RelInvestor, Strength: 75})

	// Add owned commercial property + business with R&D, debt tranches, premises, heir, and public listing
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:hq", Alive: true, NameRef: kernel.NewTextRef("Downtown HQ", nil)})
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:acme", Alive: true, NameRef: kernel.NewTextRef("Acme Corp", nil)})
	mktEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:mkt:acme", Alive: true, NameRef: kernel.NewTextRef("ACME", nil)})

	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:               pc.ResidenceCityID,
		Currency:             cc.Currency,
		PropertyClass:        modern.PropClassOffice,
		PropertyTier:         "office_mid",
		CurrentValue:         5_000_000_00,
		OccupiedByBusinessID: bizEnt.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

	_ = kernel.SetComponent(mktEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
		CountryID:         pc.ResidenceCountryID,
		SectorID:          "tech",
		Currency:          cc.Currency,
		Price:             10_00,
		TotalSharesMillis: 100_000_000,
		IsCompanyListing:  true,
		IssuerBusinessID:  bizEnt.ID,
		Ticker:            "ACME",
	})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID:             pc.ResidenceCityID,
		SectorID:           "tech",
		Currency:           cc.Currency,
		PlayerOwned:        true,
		Archetype:          modern.BizArchetypeFranchiseUnit,
		Headcount:          40,
		MonthlyRevenue:     500_000_00,
		MonthlyPayroll:     200_000_00,
		PremisesPropertyID: propEnt.ID,
		HeirGMID:           childEnt.ID,
		PublicMarketID:     mktEnt.ID,
		FundingStage:       modern.FundingStagePublic,
		Ticker:             "ACME",
		LastValuation:      10_000_000_00,
		ExecutiveRole:      modern.ExecRoleOusted,
		BoardPressure:      80,
		CapTable: []modern.EquityHolder{
			{HolderID: actor.ID, Role: modern.EquityRoleFounder, EquityBps: 4000, Active: true, BoardSeat: true},
			{HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: 6000, Active: true, BoardSeat: true},
		},
		RDPrograms: []modern.RDProgram{
			{ID: "rd1", Kind: modern.RDKindEfficiency, ProgressTicks: 3, TargetTicks: 6, Completed: false},
			{ID: "rd2", Kind: modern.RDKindAdjacentSKU, ProgressTicks: 6, TargetTicks: 6, Completed: true},
			{ID: "rd3", Kind: modern.RDKindBreakthrough, ProgressTicks: 1, TargetTicks: 12, Completed: false},
			{ID: "rd4", Kind: "custom_lab", ProgressTicks: 0, TargetTicks: 4, Completed: false},
		},
		DebtTranches: []modern.CorpDebtTranche{
			{ID: "tr_1", Kind: modern.CorpDebtTermLoan, OriginalPrincipal: 1_000_000_00, Principal: 800_000_00, AnnualRate: 0.065, MaturityTick: ws.Clock.Tick + 24},
			{ID: "tr_2", Kind: modern.CorpDebtSeniorNotes, OriginalPrincipal: 500_000_00, Principal: 100_000_00, AnnualRate: 0.08, MaturityTick: ws.Clock.Tick},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

	gv, err := eng.WireQueryGenericView("en", "query.businesses", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.businesses): %v", err)
	}
	if gv.Meta["tax_retainer_active"] != true {
		t.Fatalf("expected tax_retainer_active=true, got %v", gv.Meta["tax_retainer_active"])
	}
	if gv.Meta["granted_patents_count"] != 2 {
		t.Fatalf("expected granted_patents_count=2, got %v", gv.Meta["granted_patents_count"])
	}
	pats, ok := gv.Meta["granted_patents"].([]map[string]any)
	if !ok || len(pats) != 2 || pats[1]["title"] != "Custom Quantum Codec" {
		t.Fatalf("unexpected granted_patents: %+v", gv.Meta["granted_patents"])
	}
	archs, ok := gv.Meta["available_archetypes"].([]map[string]any)
	if !ok || len(archs) != len(modern.CanonicalBusinessArchetypes()) || len(archs) != 11 {
		t.Fatalf("expected 11 available_archetypes, got %d", len(archs))
	}
	for _, a := range archs {
		for _, k := range []string{"id", "name", "description", "sectors", "default_sector", "min_seed", "min_seed_minor", "init_headcount", "requires_license", "license_tag", "eligible", "lock_reason", "is_hospitality", "is_casino", "is_franchise"} {
			if _, exists := a[k]; !exists {
				t.Fatalf("archetype %v missing key %q", a["id"], k)
			}
		}
	}
	cre, ok := gv.Meta["owned_commercial_properties"].([]map[string]any)
	if !ok || len(cre) != 1 || cre[0]["occupied_by_business_id"] != string(wire.NewEntityIDStr(bizEnt.ID)) {
		t.Fatalf("unexpected owned_commercial_properties: %+v", gv.Meta["owned_commercial_properties"])
	}
	heirs, ok := gv.Meta["heir_candidates"].([]map[string]any)
	if !ok || len(heirs) != 1 || heirs[0]["entity_id"] != wire.NewEntityIDStr(childEnt.ID) {
		t.Fatalf("unexpected heir_candidates: %+v", gv.Meta["heir_candidates"])
	}
	invs, ok := gv.Meta["investor_contacts"].([]map[string]any)
	if !ok || len(invs) != 1 || invs[0]["entity_id"] != wire.NewEntityIDStr(invEnt.ID) {
		t.Fatalf("unexpected investor_contacts: %+v", gv.Meta["investor_contacts"])
	}

	if len(gv.Items) != 1 {
		t.Fatalf("expected 1 business item, got %d", len(gv.Items))
	}
	item := gv.Items[0]
	if item["currency"] != string(cc.Currency) ||
		item["assigned_premises_id"] != string(wire.NewEntityIDStr(propEnt.ID)) ||
		item["assigned_premises_name"] == "" ||
		item["pricing_locked"] != true ||
		item["business_heir_id"] != string(wire.NewEntityIDStr(childEnt.ID)) ||
		item["business_heir_name"] == "" ||
		item["is_public"] != true ||
		item["can_proxy_fight"] != true ||
		item["can_lbo"] != true {
		t.Fatalf("unexpected business item parity fields: %+v", item)
	}
	rds, ok := item["rd_programs"].([]map[string]any)
	if !ok || len(rds) != 4 || rds[0]["progress_months"] != 3 || rds[1]["completed"] != true {
		t.Fatalf("unexpected rd_programs: %+v", item["rd_programs"])
	}
	tranches, ok := item["debt_tranches"].([]map[string]any)
	if !ok || len(tranches) != 2 || tranches[0]["tranche_id"] != "tr_1" || tranches[0]["remaining_months"] != 24 || tranches[1]["remaining_months"] != 0 {
		t.Fatalf("unexpected debt_tranches: %+v", item["debt_tranches"])
	}
}

func TestV480QueryHousingWireParity(t *testing.T) {
	t.Parallel()
	eng := v480NewTestEngine(t, 48003, "USA", 32, 2_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	pc.SelfBuild = &modern.SelfBuildProject{CityID: pc.ResidenceCityID, Stage: 1}
	pc.HousingMode = modern.HousingEmergency
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Eligible co-owner (adult friend trust 60), ineligible low-trust friend (trust 20), ineligible minor child
	friendOK := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fr_ok", Alive: true, NameRef: kernel.NewTextRef("Jordan Friend", nil)})
	_ = kernel.SetComponent(friendOK, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friendOK.ID, Kind: kernel.RelFriend, Strength: 60})

	friendLow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fr_low", Alive: true, NameRef: kernel.NewTextRef("Low Trust", nil)})
	_ = kernel.SetComponent(friendLow, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: friendLow.ID, Kind: kernel.RelFriend, Strength: 20})

	minorCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ch_min", Alive: true, NameRef: kernel.NewTextRef("Kid", nil)})
	_ = kernel.SetComponent(minorCh, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 10})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: minorCh.ID, Kind: kernel.RelChild, Strength: 90})

	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:shop", Alive: true, NameRef: kernel.NewTextRef("Corner Shop", nil)})
	creProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:shop", Alive: true, NameRef: kernel.NewTextRef("Retail Unit", nil)})
	_ = kernel.SetComponent(creProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID:               pc.ResidenceCityID,
		Currency:             cc.Currency,
		PropertyClass:        modern.PropClassRetail,
		PropertyTier:         "retail_small",
		CurrentValue:         400_000_00,
		OccupiedByBusinessID: bizEnt.ID,
		DistressedPurchase:   true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: creProp.ID, Kind: kernel.RelOwns})

	gv, err := eng.WireQueryGenericView("en", "query.housing", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.housing): %v", err)
	}
	if gv.Meta["self_build_active"] != true || gv.Meta["can_enter_shelter"] != true {
		t.Fatalf("expected self_build_active=true & can_enter_shelter=true, got %v / %v", gv.Meta["self_build_active"], gv.Meta["can_enter_shelter"])
	}
	if _, ok := gv.Meta["has_owned_local_home"]; !ok {
		t.Fatal("missing has_owned_local_home")
	}
	if _, ok := gv.Meta["overcrowded_slots"]; !ok {
		t.Fatal("missing overcrowded_slots")
	}
	coCands, ok := gv.Meta["co_owner_candidates"].([]map[string]any)
	if !ok || len(coCands) == 0 {
		t.Fatalf("expected non-empty co_owner_candidates, got %+v", gv.Meta["co_owner_candidates"])
	}
	var sawFriendOK, sawFriendLow, sawMinor bool
	for _, c := range coCands {
		switch c["entity_id"] {
		case wire.NewEntityIDStr(friendOK.ID):
			sawFriendOK = true
		case wire.NewEntityIDStr(friendLow.ID):
			sawFriendLow = true
		case wire.NewEntityIDStr(minorCh.ID):
			sawMinor = true
		}
	}
	if !sawFriendOK || sawFriendLow || sawMinor {
		t.Fatalf("co_owner_candidates filtering failed: ok=%v low=%v minor=%v all=%+v", sawFriendOK, sawFriendLow, sawMinor, coCands)
	}
	var propItem map[string]any
	for _, it := range gv.Items {
		if it["kind"] == "property" {
			propItem = it
			break
		}
	}
	if propItem == nil || propItem["is_income_only"] != true || propItem["property_class_label"] == "" ||
		propItem["occupied_by_business_id"] != string(wire.NewEntityIDStr(bizEnt.ID)) || propItem["distressed"] != true {
		t.Fatalf("unexpected housing property item fields: %+v", propItem)
	}

	// Non-emergency housing -> can_enter_shelter=false, completed self-build -> self_build_active=false
	pc.HousingMode = modern.HousingRent
	pc.SelfBuild = &modern.SelfBuildProject{CityID: pc.ResidenceCityID, Stage: modern.SelfBuildStageCount}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	gv2, err := eng.WireQueryGenericView("en", "query.housing", nil)
	if err != nil {
		t.Fatalf("WireQueryGenericView(query.housing 2): %v", err)
	}
	if gv2.Meta["self_build_active"] != false || gv2.Meta["can_enter_shelter"] != false {
		t.Fatalf("expected self_build_active=false & can_enter_shelter=false, got %v / %v", gv2.Meta["self_build_active"], gv2.Meta["can_enter_shelter"])
	}
}

func TestV480MoneyFamilyOfficeMarketsLoansWireParity(t *testing.T) {
	t.Parallel()
	eng := v480NewTestEngine(t, 48004, "USA", 40, 20_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	// 1. query.family_office (pre-SFO eligible + markets)
	foPre, err := eng.WireQueryGenericView("en", "query.family_office", nil)
	if err != nil {
		t.Fatalf("query.family_office pre: %v", err)
	}
	if foPre.Meta["fo_id"] != "" || foPre.Meta["eligible_for_sfo"] != true {
		t.Fatalf("unexpected pre-SFO meta: fo_id=%v eligible=%v", foPre.Meta["fo_id"], foPre.Meta["eligible_for_sfo"])
	}
	for _, k := range []string{"liquid_cash", "gp_equity", "max_additional_lp", "markets"} {
		if _, ok := foPre.Meta[k]; !ok {
			t.Fatalf("query.family_office missing meta key %q", k)
		}
	}
	foMkts, ok := foPre.Meta["markets"].([]map[string]any)
	if !ok || len(foMkts) == 0 {
		t.Fatalf("expected non-empty markets in query.family_office, got %+v", foPre.Meta["markets"])
	}
	// Establish Family Office and verify fo_id + liquid_cash + gp_equity
	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:fo:sfo", Alive: true})
	_ = kernel.SetComponent(foEnt, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID:   actor.ID,
		Tier:      modern.FOTierSFO,
		Strategy:  modern.FOStrategyMultiAsset,
		CountryID: pc.ResidenceCountryID,
		Currency:  cc.Currency,
		GPCapital: 5_000_000_00,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, foEnt.ID, cc.Currency, 5_000_000_00, "test:fo_cash")
	pc.FamilyOfficeID = foEnt.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	foPost, err := eng.WireQueryGenericView("en", "query.family_office", nil)
	if err != nil {
		t.Fatalf("query.family_office post: %v", err)
	}
	if foPost.Meta["fo_id"] != string(wire.NewEntityIDStr(foEnt.ID)) || foPost.Meta["active"] != true {
		t.Fatalf("expected active fo_id=%v, got %+v", foEnt.ID, foPost.Meta)
	}

	// 2. query.markets_extended: offer_slot + min/max ticket/commit USD
	mktExt, err := eng.WireQueryGenericView("en", "query.markets_extended", nil)
	if err != nil {
		t.Fatalf("query.markets_extended: %v", err)
	}
	sawAngel, sawLP := false, false
	for _, it := range mktExt.Items {
		switch it["group"] {
		case "angel_offer":
			sawAngel = true
			if it["offer_slot"] != it["slot"] {
				t.Fatalf("angel offer_slot mismatch: %+v", it)
			}
			minU, _ := it["min_ticket_usd"].(int64)
			maxU, _ := it["max_ticket_usd"].(int64)
			if minU <= 0 || maxU < minU {
				t.Fatalf("invalid angel ticket bounds: min=%d max=%d", minU, maxU)
			}
		case "lp_offer":
			sawLP = true
			if it["offer_slot"] != it["slot"] {
				t.Fatalf("lp offer_slot mismatch: %+v", it)
			}
			minC, _ := it["min_commit_usd"].(int64)
			maxC, _ := it["max_commit_usd"].(int64)
			if minC <= 0 || maxC < minC {
				t.Fatalf("invalid lp commit bounds: min=%d max=%d", minC, maxC)
			}
		}
	}
	if !sawAngel || !sawLP {
		t.Fatalf("expected both angel_offer (%v) and lp_offer (%v)", sawAngel, sawLP)
	}

	// 3. query.loans: SBLOC metadata + bankrupt_months_left
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: mktID, Kind: kernel.RelOwns,
		Meta: map[string]float64{"qty_millis": 1_000_000, "cost_basis": 10_000_000},
	})
	sblocEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sbloc", Alive: true})
	_ = kernel.SetComponent(sblocEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind:           modern.LoanKindSBLOC,
		RateType:           modern.RateTypeVariable,
		Currency:           cc.Currency,
		OriginalPrincipal:  50_000_00,
		RemainingPrincipal: 50_000_00,
		AnnualRate:         0.06,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sblocEnt.ID, Kind: kernel.RelOwes})
	pc.BankruptUntilTick = ws.Clock.Tick + 18
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	loansView, err := eng.WireQueryGenericView("en", "query.loans", nil)
	if err != nil {
		t.Fatalf("query.loans: %v", err)
	}
	if loansView.Meta["bankrupt_months_left"] != 18 {
		t.Fatalf("expected bankrupt_months_left=18, got %v", loansView.Meta["bankrupt_months_left"])
	}
	for _, k := range []string{"sbloc_used", "sbloc_limit", "sbloc_collateral", "sbloc_ltv_pct"} {
		if _, ok := loansView.Meta[k]; !ok {
			t.Fatalf("query.loans missing meta key %q", k)
		}
	}
	if ltv, ok := loansView.Meta["sbloc_ltv_pct"].(float64); !ok || ltv <= 0 {
		t.Fatalf("expected positive sbloc_ltv_pct, got %v", loansView.Meta["sbloc_ltv_pct"])
	}
}

func TestV480PeopleCrimeSecretsParentingElderEstateWireParity(t *testing.T) {
	t.Parallel()
	eng := v480NewTestEngine(t, 48005, "USA", 42, 3_000_000_00)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

	// 1. Crime & Legal + Syndicate
	pc.UnderworldRep = 42.5
	pc.WrongfulConvictionID = "conv_wrongful"
	pc.PendingCase = &modern.LegalCase{
		CaseID:    "case_1",
		OffenseID: modern.OffensePettyTheft,
		Class:     modern.OffenseClassMisdemeanor,
		BailUSD:   500_00,
	}
	pc.CriminalRecord = []modern.ConvictionRecord{
		{ID: "conv_wrongful", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: cc.ISO3, CompletedTick: 1},
		{ID: "conv_exp", OffenseID: modern.OffenseShellTaxFraud, Class: modern.OffenseClassMisdemeanor, CountryISO3: cc.ISO3, CompletedTick: 1},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
		Archetype:     modern.AllSyndicateArchetypes()[0].ID,
		Rank:          modern.SyndRankCapo,
		MarkedTraitor: true,
		Rackets:       []modern.ActiveRacket{{RacketID: modern.AllSyndicateRackets()[0].ID, Active: true}},
		Crew:          []modern.CrewMemberRecord{{ID: "cr1", NameEN: "Vito", Role: modern.CrewRoleEnforcer, Loyalty: 80, Competence: 70}},
		Bribes:        []modern.BribeHook{{Role: modern.AllBribeRoles()[0].ID, MonthlyRetainer: 100_00, Currency: cc.Currency}},
	})

	crimeGV, err := eng.WireQueryGenericView("en", "query.crime_legal", nil)
	if err != nil {
		t.Fatalf("query.crime_legal: %v", err)
	}
	if crimeGV.Meta["underworld_rep"] != 42.5 || crimeGV.Meta["pending_offense_text"] == "" || crimeGV.Meta["bail_text"] == "" ||
		crimeGV.Meta["has_syndicate"] != true || crimeGV.Meta["can_witness_protection"] != true || crimeGV.Meta["convictions_count"] != 2 {
		t.Fatalf("unexpected crime_legal meta: %+v", crimeGV.Meta)
	}
	convs, ok := crimeGV.Meta["convictions"].([]map[string]any)
	if !ok || len(convs) != 2 || convs[0]["wrongful"] != true || convs[1]["wrongful"] != false {
		t.Fatalf("unexpected crime_legal convictions: %+v", crimeGV.Meta["convictions"])
	}
	if rackets, ok := crimeGV.Meta["syndicate_rackets"].([]map[string]any); !ok || len(rackets) == 0 {
		t.Fatalf("expected syndicate_rackets, got %+v", crimeGV.Meta["syndicate_rackets"])
	}
	if crew, ok := crimeGV.Meta["syndicate_crew"].([]map[string]any); !ok || len(crew) != 1 {
		t.Fatalf("expected 1 syndicate_crew, got %+v", crimeGV.Meta["syndicate_crew"])
	}
	if bribes, ok := crimeGV.Meta["syndicate_bribes"].([]map[string]any); !ok || len(bribes) == 0 {
		t.Fatalf("expected syndicate_bribes, got %+v", crimeGV.Meta["syndicate_bribes"])
	}

	// 2. Secrets
	secStoreEnt, sc := modern.FindOrCreateSecretsStore(ws, eng.Components)
	sc.CounterIntelActorID = actor.ID
	sc.CounterIntelUntilTick = ws.Clock.Tick + 5
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{
		ID:            "op_1",
		OperatorID:    actor.ID,
		TargetID:      actor.ID,
		OpKind:        modern.CovertOpPIBasic,
		ResolveTick:   ws.Clock.Tick + 3,
		BandwidthCost: 1,
	})
	_ = kernel.SetComponent(secStoreEnt, eng.Components, modern.CompSecrets, sc)

	secGV, err := eng.WireQueryGenericView("en", "query.secrets", nil)
	if err != nil {
		t.Fatalf("query.secrets: %v", err)
	}
	if secGV.Meta["counter_intel_months_left"] != 5 {
		t.Fatalf("expected counter_intel_months_left=5, got %v", secGV.Meta["counter_intel_months_left"])
	}
	ops, ok := secGV.Meta["active_ops"].([]map[string]any)
	if !ok || len(ops) != 1 || ops[0]["id"] != "op_1" || ops[0]["months_left"] != 3 {
		t.Fatalf("unexpected secrets active_ops: %+v", secGV.Meta["active_ops"])
	}

	// 3. Parenting
	childEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:teen", Alive: true, NameRef: kernel.NewTextRef("Sam Teen", nil)})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:           16,
		ResidenceCountryID: pc.ResidenceCountryID,
		ResidenceCityID:    pc.ResidenceCityID,
		ChildSchoolPlan:    modern.ChildSchoolPrivate,
		HeritageLangIDs:    []string{"es"},
		HeritageLangPlan:   modern.HeritagePlanWeekendSchool,
		Disability:         &modern.DisabilityProfile{Autism: true},
		ChildDev: &modern.ChildDevState{
			Focus:            modern.ChildFocusSTEMCraft,
			Extracurriculars: []string{modern.ExtraRoboticsCoding, modern.ExtraMusicArts},
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 80})

	parGV, err := eng.WireQueryGenericView("en", "query.parenting", nil)
	if err != nil {
		t.Fatalf("query.parenting: %v", err)
	}
	if len(parGV.Items) != 1 {
		t.Fatalf("expected 1 minor child in query.parenting, got %d", len(parGV.Items))
	}
	cItem := parGV.Items[0]
	if cItem["school_plan_id"] != modern.ChildSchoolPrivate ||
		cItem["heritage_plan"] != modern.HeritagePlanWeekendSchool ||
		cItem["has_special_needs"] != true {
		t.Fatalf("unexpected parenting item fields: %+v", cItem)
	}
	extIDs, ok := cItem["extracurriculars"].([]string)
	if !ok || len(extIDs) != 2 || extIDs[0] != modern.ExtraRoboticsCoding {
		t.Fatalf("unexpected extracurriculars: %+v", cItem["extracurriculars"])
	}
	ms, ok := cItem["pending_milestones"].([]string)
	if !ok || len(ms) != 2 {
		t.Fatalf("expected 2 pending_milestones (secondary_track + teen_crossroads), got %+v", cItem["pending_milestones"])
	}
	// Edge guard for missing child entity
	if hp, pm, sn := eng.childExtraWireFields(999999); hp != "" || len(pm) != 0 || sn {
		t.Fatalf("expected empty childExtraWireFields for missing entity, got %q %v %v", hp, pm, sn)
	}

	// 4. Elder Care reciprocal offers
	adultCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:adult_ch", Alive: true, NameRef: kernel.NewTextRef("Elena Adult", nil)})
	_ = kernel.SetComponent(adultCh, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 25, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultCh.ID, Kind: kernel.RelChild, Strength: 85})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ReciprocalCare = &modern.ReciprocalCareOffer{
		ChildID:      adultCh.ID,
		Mode:         modern.ReciprocalModeCostAide,
		CostSharePct: 50,
		Accepted:     false,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	ecGV, err := eng.WireQueryGenericView("en", "query.elder_care", nil)
	if err != nil {
		t.Fatalf("query.elder_care: %v", err)
	}
	offers, ok := ecGV.Meta["reciprocal_offers"].([]map[string]any)
	if !ok || len(offers) != 1 || offers[0]["child_id"] != wire.NewEntityIDStr(adultCh.ID) || offers[0]["offer_text"] == "" {
		t.Fatalf("unexpected elder_care reciprocal_offers: %+v", ecGV.Meta["reciprocal_offers"])
	}
	if formatReciprocalOfferText(nil) != "" || formatReciprocalOfferText(&ReciprocalOfferView{ModeText: "Home"}) != "Home" {
		t.Fatal("formatReciprocalOfferText edge cases failed")
	}

	// 5. Estate: guardian_candidates, civil_will_opt_out, charity_share_bps, businesses
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:est", Alive: true, NameRef: kernel.NewTextRef("Legacy LLC", nil)})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, HeirGMID: adultCh.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.Will.Preset = modern.WillPresetCharityLegacy
	soc.Will.CharityShareBps = 2500
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

	estGV, err := eng.WireQueryGenericView("en", "query.estate", nil)
	if err != nil {
		t.Fatalf("query.estate: %v", err)
	}
	if _, ok := estGV.Meta["civil_will_opt_out"]; !ok {
		t.Fatal("query.estate missing civil_will_opt_out")
	}
	if estGV.Meta["charity_share_bps"] != int64(2500) {
		t.Fatalf("expected charity_share_bps=2500, got %v", estGV.Meta["charity_share_bps"])
	}
	guards, ok := estGV.Meta["guardian_candidates"].([]map[string]any)
	if !ok || len(guards) < 1 {
		t.Fatalf("expected guardian_candidates, got %+v", estGV.Meta["guardian_candidates"])
	}
	estBiz, ok := estGV.Meta["businesses"].([]map[string]any)
	if !ok || len(estBiz) != 1 || estBiz[0]["heir_id"] != string(wire.NewEntityIDStr(adultCh.ID)) {
		t.Fatalf("unexpected estate businesses: %+v", estGV.Meta["businesses"])
	}
}

func TestV480SpouseReunificationAndDomesticMoveIn(t *testing.T) {
	t.Parallel()

	t.Run("abroad_spouse_eu_bloc_investor_and_business_owner", func(t *testing.T) {
		t.Parallel()
		eng := v480NewTestEngine(t, 48010, "DEU", 32, 0)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)

		// Find foreign country (non-DEU) and city for spouse
		var foreignCID, foreignCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cid == pc.ResidenceCountryID {
				continue
			}
			for _, ciID := range ws.Entities.ByKind(kernel.KindCity) {
				if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(ciID), eng.Components, modern.CompCity); ok && ci.CountryID == cid {
					foreignCID, foreignCityID = cid, ciID
					break
				}
			}
			if foreignCID != 0 {
				break
			}
		}
		if foreignCID == 0 {
			t.Fatal("could not find foreign country/city")
		}

		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sp_abroad", Alive: true, NameRef: kernel.NewTextRef("Elena Abroad", nil)})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears:           30,
			ResidenceCountryID: foreignCID,
			ResidenceCityID:    foreignCityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true,
			Strength: 85, Tags: []string{modern.StageMarried, "ldr"},
			Meta: map[string]float64{modern.MetaRomance: 80},
		})

		// 1. Verify QuerySocial places sponsor_relative_visa FIRST for abroad spouse
		socView := eng.QuerySocial("ru")
		var spRow *SocialContactRow
		for i := range socView.Contacts {
			if socView.Contacts[i].PersonID == spouse.ID {
				spRow = &socView.Contacts[i]
				break
			}
		}
		if spRow == nil || len(spRow.AvailableActions) == 0 || spRow.AvailableActions[0].Kind != "sponsor_relative_visa" || spRow.AvailableActions[0].CommandType != CmdSponsorRelativeVisa {
			t.Fatalf("expected sponsor_relative_visa as first hint for abroad spouse, got %+v", spRow)
		}

		// 2. EU-bloc citizen (FRA citizen living in DEU with NO DEU citizenship & NO visa) + profitable business (NO salary, low cash)
		pc.CitizenshipCountryID = 0
		pc.CitizenshipISO3s = []string{"FRA"}
		pc.ActiveVisas = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		// Drain cash to just $2,000 (enough for filing fee, far below 36x income floor)
		curBal := ws.Ledger.Balance(actor.ID, cc.Currency)
		if curBal > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, curBal, "test:drain", false)
		}
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 200_000, "test:fee_only")

		// Without business or net worth -> blocked on income floor
		rawSponsor, _ := MarshalPayload(SponsorRelativeVisaPayload{RelativeID: spouse.ID})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: rawSponsor}); prev.Valid {
			t.Fatal("expected income floor block when unemployed with no business and low net worth")
		}

		// Add profitable player-owned business -> succeeds for EU-bloc resident!
		bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:eu_owner", Alive: true})
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
			MonthlyRevenue: 2_500_000, MonthlyPayroll: 500_000, MonthlyPremisesCost: 100_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})

		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: rawSponsor}); err != nil {
			t.Fatalf("expected EU-bloc business owner spouse reunification to succeed, got: %v", err)
		}

		// 3. Investor visa holder (non-EU citizen, e.g. BRA, holding DEU VisaInvestor) + TrailingEBITDA fallback business
		pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc2.SponsoredRelatives = nil
		pc2.CitizenshipISO3s = []string{"BRA"}
		pc2.ActiveVisas = []modern.VisaRecord{{CountryISO3: cc.ISO3, Kind: modern.VisaInvestor, GrantedAtTick: ws.Clock.Tick, ExpiresAtTick: ws.Clock.Tick + 60}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
			TrailingEBITDA: []kernel.Amount{1_500_000},
		})
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 200_000, "test:fee_only_2")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSponsorRelativeVisa, Payload: rawSponsor}); err != nil {
			t.Fatalf("expected VisaInvestor spouse reunification to succeed, got: %v", err)
		}
	})

	t.Run("domestic_different_city_spouse_move_in", func(t *testing.T) {
		t.Parallel()
		eng := v480NewTestEngine(t, 48011, "USA", 31, 50_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		var otherCityID kernel.EntityID
		for _, ciID := range ws.Entities.ByKind(kernel.KindCity) {
			if ciID == pc.ResidenceCityID {
				continue
			}
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(ciID), eng.Components, modern.CompCity); ok && ci.CountryID == pc.ResidenceCountryID {
				otherCityID = ciID
				break
			}
		}
		if otherCityID == 0 {
			t.Fatal("expected at least two cities in USA")
		}

		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sp_dom", Alive: true, NameRef: kernel.NewTextRef("Taylor Domestic", nil)})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears:           29,
			ResidenceCountryID: pc.ResidenceCountryID,
			ResidenceCityID:    otherCityID,
		})
		rel := ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true,
			Strength: 80, Tags: []string{modern.StageMarried, "ldr"},
			Meta: map[string]float64{modern.MetaRomance: 75, modern.MetaLDRTravelActive: 1},
		})

		// Verify QuerySocial places move_in FIRST for same-country different-city spouse
		socView := eng.QuerySocial("en")
		var spRow *SocialContactRow
		for i := range socView.Contacts {
			if socView.Contacts[i].PersonID == spouse.ID {
				spRow = &socView.Contacts[i]
				break
			}
		}
		if spRow == nil || len(spRow.AvailableActions) == 0 || spRow.AvailableActions[0].Kind != "move_in" || spRow.AvailableActions[0].CommandType != CmdRomanceAction {
			t.Fatalf("expected move_in as first hint for same-country different-city spouse, got %+v", spRow)
		}

		// Execute move_in -> spouse moves to actor's city & ldr tag is removed
		rawMoveIn, _ := MarshalPayload(RomanceActionPayload{TargetID: spouse.ID, Kind: "move_in"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawMoveIn}); err != nil {
			t.Fatalf("CmdRomanceAction(move_in) failed: %v", err)
		}
		spc, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, eng.Components, modern.CompPerson)
		if spc.ResidenceCityID != pc.ResidenceCityID {
			t.Fatalf("expected spouse city %d, got %d", pc.ResidenceCityID, spc.ResidenceCityID)
		}
		if modern.HasRelationTag(rel, "ldr") || !modern.HasRelationTag(rel, "cohabiting_home") {
			t.Fatalf("expected ldr removed & cohabiting_home set, tags=%v", rel.Tags)
		}
		if rel.Meta[modern.MetaLDRTravelActive] != 0 {
			t.Fatalf("expected LDR travel deactivated, got %v", rel.Meta[modern.MetaLDRTravelActive])
		}

		// Re-applying move_in when already co-located -> rejected
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawMoveIn}); err == nil {
			t.Fatal("expected already-in-city error on duplicate move_in")
		}

		// Abroad spouse rejected by move_in
		spc.ResidenceCountryID = 999999
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, spc)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawMoveIn}); err == nil {
			t.Fatal("expected abroad spouse rejected by move_in")
		}

		// Non-spouse rejected by move_in
		friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:fr_mi", Alive: true})
		_ = kernel.SetComponent(friend, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: otherCityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 80})
		rawFriendMove, _ := json.Marshal(RomanceActionPayload{TargetID: friend.ID, Kind: "move_in"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRomanceAction, Payload: rawFriendMove}); err == nil {
			t.Fatal("expected non-spouse rejected by move_in")
		}
	})
}

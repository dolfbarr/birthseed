package sim_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/systems/household"
)

func TestPhase2AUP16YouthPocketMoneyAndThreeBugs(t *testing.T) {
	t.Parallel()

	// 1. Storylet cents-unit bug: all 32 seasonal festivals must be 4500 cents ($45.00), not 45 ($0.45).
	eng, err := sim.NewPlayableModernEngine(22401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       10,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	festCount := 0
	for id, st := range eng.Bundle.Storylets {
		if !strings.HasPrefix(id, "v215_fest_") {
			continue
		}
		festCount++
		found4500 := false
		for _, ch := range st.Choices {
			if ch.CostUSD == 4500 && ch.CashDeltaUSD == -4500 {
				found4500 = true
			}
			if ch.CostUSD == 45 || ch.CashDeltaUSD == -45 {
				t.Fatalf("festival %q still uses dollars instead of cents: cost=%d delta=%d", id, ch.CostUSD, ch.CashDeltaUSD)
			}
		}
		if !found4500 {
			t.Fatalf("festival %q missing 4500-cent choice", id)
		}
	}
	if festCount != 32 {
		t.Fatalf("expected 32 seasonal festivals, got %d", festCount)
	}

	// 2. Verify all 4 affordable youth store items exist with clean EN/RU localization.
	for _, lang := range []string{"en", "ru"} {
		iv := eng.QueryItems(lang)
		found := map[string]bool{}
		for _, it := range iv.Catalog {
			found[it.DefID] = true
			if strings.Contains(it.Name, "[missing:") {
				t.Fatalf("[%s] missing locale for item %q: %q", lang, it.DefID, it.Name)
			}
		}
		for _, want := range []string{"youth_skateboard_scooter", "youth_book_club_shelf", "youth_sketch_music_pack", "youth_handheld_console"} {
			if !found[want] {
				t.Fatalf("[%s] missing youth store item %q in catalog", lang, want)
			}
		}
	}

	// 3. Dead code bug fixed: ChildhoodActivity (sports) runs at age 10 (<18)!
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:health"] = 80
	actor.BaseStats["core:stat:stress"] = 25
	ws.Focus = kernel.FocusRecover
	rawAct, _ := sim.MarshalPayload(sim.SetChildhoodActivityPayload{Activity: modern.ChildActSports})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildhoodActivity, Payload: rawAct}); err != nil {
		t.Fatalf("CmdSetChildhoodActivity: %v", err)
	}
	preHP := actor.BaseStats["core:stat:health"]
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	// FocusRecover (+0.50) + ChildActSports (+0.45) = +0.95 HP!
	if gotHP := actor.BaseStats["core:stat:health"]; gotHP < preHP+0.90 {
		t.Fatalf("UP-16 dead-code bug: expected ChildActSports to add +0.45 HP at age 10 (total >= +0.90), got pre=%.2f post=%.2f", preHP, gotHP)
	}

	// 4. Age-banded pocket money (6-11: 0.35x < 12-14: 0.75x < 15-17: 1.15x) + YouthAllowancePolicy save vs spend + QueryCashflow.
	t10 := modern.ComputeYouthAllowanceTarget(680_000, modern.FamilyClassAffluent, 10)
	t13 := modern.ComputeYouthAllowanceTarget(680_000, modern.FamilyClassAffluent, 13)
	t16 := modern.ComputeYouthAllowanceTarget(680_000, modern.FamilyClassAffluent, 16)
	if t10 <= 0 || t10 >= t13 || t13 >= t16 {
		t.Fatalf("expected strictly increasing age-banded allowance 6-11 < 12-14 < 15-17, got %d, %d, %d", t10, t13, t16)
	}

	// Ensure qualifying affluent parent so allowance flows cleanly.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	parentEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, parentEnt.ID, kernel.ReserveCurrency, 20_000_000, "test:parent_funds")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parentEnt.ID, Kind: kernel.RelParent, Strength: 85})

	// Test CmdSetYouthAllowancePolicy Plan == Execute and save vs fun_friends cash retention.
	rawSave, _ := sim.MarshalPayload(sim.SetYouthAllowancePolicyPayload{Policy: modern.YouthAllowanceSave})
	prevSave := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetYouthAllowancePolicy, Payload: rawSave})
	if !prevSave.Valid {
		t.Fatalf("expected CmdSetYouthAllowancePolicy valid at age 10, got %+v", prevSave)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetYouthAllowancePolicy, Payload: rawSave}); err != nil {
		t.Fatalf("Apply save policy: %v", err)
	}
	cfSave := eng.QueryCashflow("en")
	var allowAmt, spendSave kernel.Amount
	for _, ln := range cfSave.ActiveIncome {
		if ln.Key == "youth_allowance" {
			allowAmt = ln.AmountLocal
		}
	}
	for _, ln := range cfSave.LivingLines {
		if ln.Key == "youth_pocket_spend" {
			spendSave = ln.AmountLocal
		}
	}
	if allowAmt <= 0 || spendSave <= 0 || spendSave >= allowAmt/2 {
		t.Fatalf("expected youth_allowance > 0 and save youth_pocket_spend (~10%%) in QueryCashflow, got allow=%d spend=%d", allowAmt, spendSave)
	}

	cashBeforeSave := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	ws.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick save: %v", err)
	}
	netGainSave := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) - cashBeforeSave

	rawFun, _ := sim.MarshalPayload(sim.SetYouthAllowancePolicyPayload{Policy: modern.YouthAllowanceFunFriends})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetYouthAllowancePolicy, Payload: rawFun}); err != nil {
		t.Fatalf("Apply fun_friends policy: %v", err)
	}
	cashBeforeFun := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	ws.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick fun_friends: %v", err)
	}
	netGainFun := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) - cashBeforeFun
	if netGainSave <= netGainFun {
		t.Fatalf("expected save policy to retain more cash than fun_friends: save=%d fun=%d", netGainSave, netGainFun)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after youth pocket spend: %v", err)
	}

	// 5. Free-upkeep bug fixed: youth-owned gear bills monthly upkeep when < 18.
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, kernel.ReserveCurrency, 500_000, "test:youth_gear_funds")
	rawBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "youth_handheld_console"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy}); err != nil {
		t.Fatalf("BuyItem youth_handheld_console: %v", err)
	}
	// Pause allowance temporarily (ExtremePoverty) so we isolate item upkeep billing cleanly.
	pcNoAllow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNoAllow.FamilyWealthClass = modern.FamilyClassExtremePoverty
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNoAllow)
	balPreUpkeep := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	ws.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick youth item upkeep: %v", err)
	}
	balPostUpkeep := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if balPostUpkeep >= balPreUpkeep {
		t.Fatalf("UP-16 free-upkeep bug: expected youth-owned item to bill monthly upkeep (<18), pre=%d post=%d", balPreUpkeep, balPostUpkeep)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed after youth item upkeep: %v", err)
	}
}

func TestPhase2AUP17AdultExpenseRealismAndCashflowParity(t *testing.T) {
	t.Parallel()

	// 1. Engel's Law & solvency across NYC, Zurich, Berlin, Tokyo, Mumbai, Lagos.
	type cityCase struct {
		name      string
		iso3      string
		wage      kernel.Amount
		col       float64
		rentIdx   float64
		gdpPC     float64
		maxTotPct float64
	}
	cities := []cityCase{
		{"NYC", "USA", 680_000, 1.55, 1.60, 85_000, 0.62},
		{"Zurich", "CHE", 520_000, 1.75, 1.75, 100_000, 0.64},
		{"Berlin", "DEU", 410_000, 1.05, 1.05, 55_000, 0.56},
		{"Tokyo", "JPN", 38_000_000, 1.10, 1.05, 35_000, 0.58},
		{"Mumbai", "IND", 2_500_000, 0.50, 0.55, 2_700, 0.62},
		{"Lagos", "NGA", 45_000_000, 0.45, 0.50, 1_600, 0.64},
	}
	shares := map[string]float64{}
	for _, c := range cities {
		liv := modern.ComputeBaseLivingCostForCountry(c.wage, c.col, c.gdpPC, modern.LifestyleModest)
		rent := modern.ComputeBase1BRRent(c.wage, c.rentIdx)
		livShare := float64(liv) / float64(c.wage)
		totShare := float64(liv+rent) / float64(c.wage)
		shares[c.name] = livShare
		if totShare > c.maxTotPct {
			t.Fatalf("%s 1BR+Modest total share %.1f%% exceeds solvency cap %.1f%%", c.name, totShare*100, c.maxTotPct*100)
		}
	}
	// Real Engel's Law: low-GDP cities spend a strictly higher share of wage on food/daily living than NYC/Zurich!
	if shares["Mumbai"] <= shares["NYC"] || shares["Lagos"] <= shares["Zurich"] {
		t.Fatalf("Engel's Law inverted: Mumbai=%.3f Lagos=%.3f vs NYC=%.3f Zurich=%.3f", shares["Mumbai"], shares["Lagos"], shares["NYC"], shares["Zurich"])
	}

	// 2. Berlin property tax localized (Grundsteuer << US property tax).
	deuTax, _ := modern.ComputeMonthlyPropertyCarryForCountry(50_000_000, "DEU", "europe", 0.35, modern.PropClassResidential)
	usaTax, _ := modern.ComputeMonthlyPropertyCarryForCountry(50_000_000, "USA", "north_america", 0.25, modern.PropClassResidential)
	if deuTax >= usaTax/3 {
		t.Fatalf("expected Berlin property tax << US property tax: DEU=%d USA=%d", deuTax, usaTax)
	}

	// 3. Low-COL Mumbai health_plan_plus not overpriced at 35% of wage.
	ws := kernel.NewWorldState(22402, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "inr", Symbol: "₹", BaseFX: 84.0},
	}, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	indCC := &modern.CountryComponent{ISO3: "IND", Currency: "inr", CPIIndex: 1.0, GDPPerCapitaUSD: 2_700}
	mumCity := &modern.CityComponent{MedianFormalWage: 2_500_000, CostOfLivingMult: 0.50, RentIndex: 0.55} // ~298 USD/mo
	hpDef := kernel.ItemDef{ID: "health_plan_plus", Surface: kernel.SurfaceSubscription, PricingModel: kernel.PricingLocalPPP, UpkeepPerMonth: 38_000}
	_, mumHP := modern.ComputeItemPricing(ws, reg, mumCity, indCC, nil, hpDef, 0)
	if pct := float64(mumHP) / float64(mumCity.MedianFormalWage); pct > 0.15 {
		t.Fatalf("expected Mumbai health_plan_plus <= 15%% of median wage, got %.1f%% (%d / %d)", pct*100, mumHP, mumCity.MedianFormalWage)
	}

	// 4. HousingParents charges 0.40x livingLocal; HousingEmergency charges >0 subsistence cost; CommuteZone RentMult works.
	usaCC := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, GDPPerCapitaUSD: 85_000}
	nycCity := modern.CityComponent{MedianFormalWage: 680_000, CostOfLivingMult: 1.55, RentIndex: 1.60}
	_, livRent, _ := household.EstimateMonthlyLivingCost(ws, nycCity, usaCC, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest}, false)
	rentPar, livPar, _ := household.EstimateMonthlyLivingCost(ws, nycCity, usaCC, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingParents, LifestyleTier: modern.LifestyleModest}, false)
	if rentPar != 0 || math.Abs(float64(livPar)/float64(livRent)-0.40) > 0.02 {
		t.Fatalf("expected HousingParents rent=0 and living=0.40x (%d vs %d)", livPar, livRent)
	}
	rentEmerg, livEmerg, _ := household.EstimateMonthlyLivingCost(ws, nycCity, usaCC, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingEmergency, LifestyleTier: modern.LifestyleFrugal}, false)
	if rentEmerg != 0 || livEmerg <= 0 {
		t.Fatalf("expected HousingEmergency rent=0 and living > 0 subsistence cost, got rent=%d living=%d", rentEmerg, livEmerg)
	}
	rentSub, _, _ := household.EstimateMonthlyLivingCost(ws, nycCity, usaCC, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, CommuteZone: modern.ZoneSuburb}, false)
	rentDT, _, _ := household.EstimateMonthlyLivingCost(ws, nycCity, usaCC, modern.PersonComponent{AgeYears: 25, HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, CommuteZone: modern.ZoneDowntown}, false)
	if rentSub >= rentDT {
		t.Fatalf("expected CommuteZone suburb rent (%d) < downtown rent (%d)", rentSub, rentDT)
	}

	// 5. QueryCashflow UP-17/UP-80/UP-81 parity: unemployed commute=0, Rent vs Living separated, HasDebt=false when 0 debt.
	eng, err := sim.NewPlayableModernEngine(22403, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.CommuteMode = modern.CommuteCar
	pc.Rituals = []string{"dawn_5k_run"}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{}) // unemployed
	cf := eng.QueryCashflow("en")
	if cf.HasDebt || cf.TotalDebtMinor != 0 {
		t.Fatalf("UP-81: expected HasDebt=false and TotalDebtMinor=0 when debt-free, got has=%v debt=%d", cf.HasDebt, cf.TotalDebtMinor)
	}
	if cf.HousingAndLivingLabel != "Living & Housing" {
		t.Fatalf("UP-80: expected EN HousingAndLivingLabel 'Living & Housing', got %q", cf.HousingAndLivingLabel)
	}
	if cfRU := eng.QueryCashflow("ru"); cfRU.HousingAndLivingLabel != "Быт и жильё" {
		t.Fatalf("UP-80: expected RU HousingAndLivingLabel 'Быт и жильё', got %q", cfRU.HousingAndLivingLabel)
	}
	for _, ln := range cf.LivingLines {
		if ln.Key == "commute_cost" {
			t.Fatalf("UP-17: unemployed adult must not be billed commute_cost in QueryCashflow, got %+v", ln)
		}
	}
	if cf.TotalLiving <= 0 {
		t.Fatalf("UP-80: expected TotalLiving > 0, got %d", cf.TotalLiving)
	}
}

func TestPhase2AUP22UP23FinancialHorizonsAndJournalCadence(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(22404, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 3_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	for i := 0; i < 6; i++ {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}

	// Verify all 5 non-heir horizons scale BOTH headlines AND itemized lines consistently.
	cf1M := eng.QueryCashflowForHorizon("en", modern.HorizonMonth)
	cf1Y := eng.QueryCashflowForHorizon("en", modern.HorizonYear)
	cf5Y := eng.QueryCashflowForHorizon("en", modern.Horizon5Y)
	cfBirth := eng.QueryCashflowForHorizon("en", modern.HorizonBirth)

	if cf1Y.TotalOutflow != cf1M.TotalOutflow*12 {
		t.Fatalf("expected 1Y TotalOutflow == 12x 1M (%d vs %d)", cf1Y.TotalOutflow, cf1M.TotalOutflow*12)
	}
	if cf5Y.HorizonMonths != 60 || cf5Y.TotalOutflow != cf1M.TotalOutflow*60 {
		t.Fatalf("expected 5Y horizon 60m outflow=%d, got months=%d outflow=%d", cf1M.TotalOutflow*60, cf5Y.HorizonMonths, cf5Y.TotalOutflow)
	}
	if cfBirth.TotalOutflow <= 0 || len(cfBirth.LivingLines) == 0 {
		t.Fatalf("expected Since Birth horizon populated, got %+v", cfBirth)
	}
	// Sum of itemized lines in 5Y must equal 5Y TotalOutflow!
	var sum5Y kernel.Amount
	for _, ln := range cf5Y.TaxAndStatutory {
		sum5Y += ln.AmountLocal
	}
	for _, ln := range cf5Y.HousingLines {
		sum5Y += ln.AmountLocal
	}
	for _, ln := range cf5Y.LivingLines {
		sum5Y += ln.AmountLocal
	}
	for _, ln := range cf5Y.DebtService {
		sum5Y += ln.AmountLocal
	}
	if sum5Y != cf5Y.TotalOutflow {
		t.Fatalf("UP-23 itemized scaling mismatch in 5Y: sum(lines)=%d vs TotalOutflow=%d", sum5Y, cf5Y.TotalOutflow)
	}

	// Verify Wire query.cashflow supports horizon param & exposes horizons map.
	rawParams, _ := json.Marshal(map[string]any{"horizon": "5y"})
	gv, err := eng.WireQueryGenericView("en", "query.cashflow", rawParams)
	if err != nil {
		t.Fatalf("WireQueryGenericView query.cashflow 5y: %v", err)
	}
	if gv.Meta["horizon"] != "5y" || gv.Meta["horizons"] == nil {
		t.Fatalf("expected horizon='5y' and horizons map in wire meta, got %+v", gv.Meta)
	}

	// Verify JournalHistory tick-window slicing fixes 3-month vs 1-month cadence bug (UP-23).
	pts := []modern.JournalPoint{
		{Tick: 0},
		{Tick: 3},
		{Tick: 6},
		{Tick: 9},
		{Tick: 12},
		{Tick: 15},
		{Tick: 18},
		{Tick: 21},
		{Tick: 24},
		{Tick: 36},
		{Tick: 48},
		{Tick: 60},
		{Tick: 72},
	}
	oneY := modern.FilterJournalByHorizon(pts, 72, 0, 48, "1y")
	if len(oneY) != 2 || oneY[0].Tick != 60 || oneY[1].Tick != 72 {
		t.Fatalf("UP-23: expected 1y tick window [60, 72], got %+v", oneY)
	}
	inh := modern.FilterJournalByHorizon(pts, 72, 0, 48, "inheritance")
	if len(inh) != 3 || inh[0].Tick != 48 {
		t.Fatalf("UP-23: expected inheritance window starting at tick 48 (3 pts), got %+v", inh)
	}

	// Verify query.journal_trajectory exposes birth_tick, inherited_tick, is_heir.
	traj, err := eng.WireQueryGenericView("en", "query.journal_trajectory", nil)
	if err != nil {
		t.Fatalf("query.journal_trajectory: %v", err)
	}
	if _, ok := traj.Meta["birth_tick"]; !ok {
		t.Fatalf("expected birth_tick in query.journal_trajectory meta: %+v", traj.Meta)
	}
	if _, ok := traj.Meta["inherited_tick"]; !ok {
		t.Fatalf("expected inherited_tick in query.journal_trajectory meta: %+v", traj.Meta)
	}
}

func TestPhase2AUP79CareerInterviewAndNegotiationBalance(t *testing.T) {
	t.Parallel()

	// 1. Interview odds competitive rung ceiling & diminishing log-odds (no trivial 95% saturation).
	execRole := modern.CareerDef{ID: "vp_eng", SectorID: "tech", TrackID: "tech", Rung: 5, MinEducation: 70}
	midRole := modern.CareerDef{ID: "swe", SectorID: "tech", TrackID: "tech", Rung: 3, MinEducation: 55}
	baseExec := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 95, Rep: 60, Unemp: 0.04, Career: execRole,
		MajorMatch: modern.CareerMajorMatch{OddsDelta: 0.14},
		ExpMatch:   modern.CareerExperienceMatch{ExperienceOnlyDelta: 0.12},
	})
	preppedExec := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 95, Rep: 60, Unemp: 0.04, Career: execRole,
		MajorMatch: modern.CareerMajorMatch{OddsDelta: 0.14},
		ExpMatch:   modern.CareerExperienceMatch{ExperienceOnlyDelta: 0.12},
		PrepBonus:  0.12, PitchDelta: 0.08,
	})
	if preppedExec.FinalOdds > 0.761 {
		t.Fatalf("UP-79: Rung 5 executive odds should cap <= 0.76, got %.3f", preppedExec.FinalOdds)
	}
	if preppedExec.FinalOdds <= baseExec.FinalOdds {
		t.Fatalf("expected prep+pitch to improve odds: base=%.3f prepped=%.3f", baseExec.FinalOdds, preppedExec.FinalOdds)
	}
	preppedMid := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 90, Rep: 40, Unemp: 0.04, Career: midRole,
		MajorMatch: modern.CareerMajorMatch{OddsDelta: 0.12},
		PrepBonus:  0.12, PitchDelta: 0.08,
	})
	if preppedMid.FinalOdds > 0.851 {
		t.Fatalf("UP-79: Rung 3 mid odds should cap <= 0.85 (no 95%% saturation), got %.3f", preppedMid.FinalOdds)
	}

	// 2. Offer negotiation +12% rescind risk is meaningful and unemployment-sensitive.
	winUnemp, _, rescUnemp := modern.ComputeOfferNegotiationOdds(false, 0.05, 1, 0, 0, 0)
	winEmp, _, rescEmp := modern.ComputeOfferNegotiationOdds(true, 0.05, 3, 20, 0, 0)
	_, _, rescRecess := modern.ComputeOfferNegotiationOdds(false, 0.11, 2, 0, 0, 0)
	if rescUnemp < 0.25 {
		t.Fatalf("UP-79: expected meaningful unemployed entry-level rescind risk (>=25%%), got %.2f%%", rescUnemp*100)
	}
	if rescRecess <= rescEmp || winEmp <= winUnemp {
		t.Fatalf("UP-79: expected recession/unemployment sensitivity: unempWin=%.2f empWin=%.2f empResc=%.2f recessResc=%.2f", winUnemp, winEmp, rescEmp, rescRecess)
	}
}

func TestPhase2AUP31UP06UP45VitalsExactSumAndOneTickParity(t *testing.T) {
	t.Parallel()

	assertExactVitalsInvariants := func(t *testing.T, label string, eng *sim.Engine) sim.VitalStatusBreakdownView {
		t.Helper()
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pcBefore, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		vs := eng.QueryVitalStatus("en")
		// Read-only invariant: UnemployedMonths must NOT mutate on query!
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.UnemployedMonths != pcBefore.UnemployedMonths {
			t.Fatalf("[%s] QueryVitalStatus mutated UnemployedMonths: %d -> %d", label, pcBefore.UnemployedMonths, pcAfter.UnemployedMonths)
		}

		// 1. Health exact sum & strictly hp/mo units (no hp_biotech/hp_wear_mult pollution).
		hpSum := 0.0
		for _, d := range vs.HealthDrivers {
			if d.Unit != "hp/mo" {
				t.Fatalf("[%s] HealthDriver %q has non-hp/mo unit %q", label, d.DriverKey, d.Unit)
			}
			if d.DriverKey == "hp_biotech" || d.DriverKey == "hp_wear_mult" {
				t.Fatalf("[%s] %q must stay in metadata, not HealthDrivers", label, d.DriverKey)
			}
			hpSum += d.Delta
		}
		if math.Abs(hpSum-vs.HealthNetMonthly) > 1e-6 {
			t.Fatalf("[%s] sum(HealthDrivers)=%.6f != HealthNetMonthly=%.6f", label, hpSum, vs.HealthNetMonthly)
		}

		// 2. Stress monthly exact sum & equilibrium unit purity (no monthly drift in StressDrivers, no opaque health_ambient).
		for _, d := range vs.StressDrivers {
			if d.Unit != "stress_eq" {
				t.Fatalf("[%s] StressDriver %q has wrong unit %q (want stress_eq)", label, d.DriverKey, d.Unit)
			}
			if d.DriverKey == "health_ambient" {
				t.Fatalf("[%s] opaque health_ambient must be decomposed into explicit drivers", label)
			}
		}
		stSum := 0.0
		for _, d := range vs.StressMonthlyDrivers {
			if d.Unit != "stress/mo" {
				t.Fatalf("[%s] StressMonthlyDriver %q has wrong unit %q", label, d.DriverKey, d.Unit)
			}
			stSum += d.Delta
		}
		if math.Abs(stSum-vs.StressNetMonthly) > 1e-6 {
			t.Fatalf("[%s] sum(StressMonthlyDrivers)=%.6f != StressNetMonthly=%.6f", label, stSum, vs.StressNetMonthly)
		}

		// 3. Bandwidth exact sum with remBW == 0 ALWAYS (zero bw_social fallback!).
		bwSum := 0
		for _, d := range vs.BWDrivers {
			if d.DriverKey == "bw_social" {
				t.Fatalf("[%s] remBW leaked into bw_social (%+.0f BW)!", label, d.Delta)
			}
			bwSum += int(math.Round(d.Delta))
		}
		if bwSum != vs.BandwidthUsed {
			t.Fatalf("[%s] sum(BWDrivers)=%d != BandwidthUsed=%d (remBW=%d)", label, bwSum, vs.BandwidthUsed, vs.BandwidthUsed-bwSum)
		}

		// 4. Wire VitalStatusDTO preserves Unit, Group, and TUI [W] causality fields.
		wireVS := eng.WireVitalStatus("en")
		if len(wireVS.Bars) != 3 {
			t.Fatalf("[%s] expected 3 wire vital bars, got %d", label, len(wireVS.Bars))
		}
		for _, bar := range wireVS.Bars {
			for _, c := range bar.Contributors {
				if c.Unit == "" || c.Group == "" {
					t.Fatalf("[%s] wire contributor %q missing Unit=%q or Group=%q", label, c.Label.Key, c.Unit, c.Group)
				}
			}
		}
		return vs
	}

	// Persona 1: Infant (age 2)
	t.Run("Infant_Age2", func(t *testing.T) {
		eng, err := sim.NewPlayableModernEngine(31001, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 2,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		eng.State.Focus = kernel.FocusRecover
		vs := assertExactVitalsInvariants(t, "infant", eng)
		// UP-45: healthy infant should have zero urgent remediations and no therapy/sabbatical.
		for _, r := range vs.Remediations {
			if r.Urgent || r.ActionID == "start_therapy" || r.ActionID == "sabbatical_3m" {
				t.Fatalf("UP-45: unexpected remediation on healthy infant: %+v", r)
			}
		}
	})

	// Persona 2: Child (age 9 with ChildActSports)
	t.Run("Child_Age9_Sports", func(t *testing.T) {
		eng, err := sim.NewPlayableModernEngine(31002, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin", StartingAge: 9,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		actor.BaseStats["core:stat:health"] = 85
		actor.BaseStats["core:stat:stress"] = 18
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.ChildhoodActivity = modern.ChildActSports
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		eng.State.Focus = kernel.FocusRecover
		vs := assertExactVitalsInvariants(t, "child9", eng)
		preHP := actor.BaseStats["core:stat:health"]
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step: %v", err)
		}
		gotHPDelta := actor.BaseStats["core:stat:health"] - preHP
		if math.Abs(gotHPDelta-vs.HealthNetMonthly) > 0.05 {
			t.Fatalf("child9 1-tick HP parity mismatch: predicted=%.3f actual=%.3f", vs.HealthNetMonthly, gotHPDelta)
		}
	})

	// Persona 3: Teen 15 in FocusRecover with 3 qualifying contacts (EXACT UP-31 +16/-2 vs 5/100 bug!)
	t.Run("Teen_15_FocusRecover_3Contacts", func(t *testing.T) {
		eng, err := sim.NewPlayableModernEngine(31003, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 15,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:health"] = 88
		actor.BaseStats["core:stat:stress"] = 5.0
		ws.Focus = kernel.FocusRecover
		// Mark default bucket list goals already completed so adding 3 friends doesn't fire a one-shot -8 stress celebration on Tick 1.
		pc15, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if len(pc15.BucketList) == 0 {
			pc15.BucketList = modern.DefaultBucketListForPerson(pc15, ws.Clock.Tick)
		}
		for i := range pc15.BucketList {
			pc15.BucketList[i].Completed = true
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc15)
		for i := 0; i < 3; i++ {
			f := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindPerson,
				Alive: true,
				BaseStats: map[kernel.StatID]float64{
					"core:stat:health": 90,
					"core:stat:stress": 10,
				},
			})
			_ = kernel.SetComponent(f, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 15, BirthTick: -15 * 12})
			ws.Graph.Add(kernel.Relation{From: actor.ID, To: f.ID, Kind: kernel.RelFriend, Strength: 75})
		}
		// Measure 1-tick parity on a quiet tick without random auto-resolved storylet shocks.
		var checkedParity bool
		for attempt := 0; attempt < 6; attempt++ {
			ws.PendingInterrupts = nil
			actor.BaseStats["core:stat:stress"] = 5.0
			actor.BaseStats["core:stat:health"] = 88.0
			vs := assertExactVitalsInvariants(t, "teen15", eng)
			if !vs.IsRecoveryMode || vs.RecoveryFloor <= 5.0 {
				t.Fatalf("expected IsRecoveryMode=true & RecoveryFloor > 5.0, got mode=%v floor=%.2f", vs.IsRecoveryMode, vs.RecoveryFloor)
			}
			chronPre := len(ws.Chronicle)
			preStress := actor.BaseStats["core:stat:stress"]
			preHP := actor.BaseStats["core:stat:health"]
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("step: %v", err)
			}
			storyletFired := false
			for _, ce := range ws.Chronicle[chronPre:] {
				if ce.Text.Key == "modern.chron.storylet" {
					storyletFired = true
					break
				}
			}
			if storyletFired {
				continue
			}
			gotStressDelta := actor.BaseStats["core:stat:stress"] - preStress
			gotHPDelta := actor.BaseStats["core:stat:health"] - preHP
			if math.Abs(gotStressDelta-vs.StressNetMonthly) > 0.05 {
				t.Fatalf("teen15 1-tick Stress parity mismatch: predicted=%.3f actual=%.3f (drivers=%+v)", vs.StressNetMonthly, gotStressDelta, vs.StressMonthlyDrivers)
			}
			if math.Abs(gotHPDelta-vs.HealthNetMonthly) > 0.05 {
				t.Fatalf("teen15 1-tick HP parity mismatch: predicted=%.3f actual=%.3f (drivers=%+v)", vs.HealthNetMonthly, gotHPDelta, vs.HealthDrivers)
			}
			checkedParity = true
			break
		}
		if !checkedParity {
			t.Fatal("failed to find a storylet-free tick within 6 attempts for teen15 parity check")
		}
	})

	// Persona 4: Overloaded Adult (BioAge sign + Rituals + BW overload + UP-45 remediation urgency)
	t.Run("Overloaded_Adult", func(t *testing.T) {
		eng, err := sim.NewPlayableModernEngine(31004, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "DEU", CityDefID: "modern:city:berlin", StartingAge: 36, StartingCashUSD: 5_000_000,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:health"] = 80
		actor.BaseStats["core:stat:stress"] = 68
		ws.Focus = kernel.FocusGrindCareer
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.BioAgeOffsetYears = 4.0 // +4y longevity -> BioAgeDelta == -4.0!
		pc.EnrolledDegree = modern.DegreeMasters
		pc.DegreeMonthsLeft = 12
		pc.ActiveSideHustle = modern.SideHustleFreelanceConsulting
		pc.Rituals = []string{"dawn_5k_run"}
		pc.BandwidthCap = 60 // force overload cleanly
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: 999, CareerDefID: "software_engineer", MonthlySalary: 500_000, Currency: "eur", BandwidthCost: 48,
		})
		vs := assertExactVitalsInvariants(t, "overloaded_adult", eng)
		if vs.BioAgeDelta >= 0 || vs.EffectiveBioAge >= float64(vs.AgeYears) {
			t.Fatalf("UP-06/31 BioAge sign bug: +4y offset must yield BioAgeDelta < 0, got eff=%.1f age=%d delta=%.1f", vs.EffectiveBioAge, vs.AgeYears, vs.BioAgeDelta)
		}
		if vs.BandwidthUsed <= vs.BandwidthCap {
			t.Fatalf("expected overloaded adult BWUsed > BWCap, got %d/%d", vs.BandwidthUsed, vs.BandwidthCap)
		}
		foundUrgentFocus := false
		for _, r := range vs.Remediations {
			if r.ActionID == "focus_recover" && r.Urgent {
				foundUrgentFocus = true
			}
		}
		if !foundUrgentFocus {
			t.Fatalf("UP-45: expected focus_recover Urgent=true at stress=68, got %+v", vs.Remediations)
		}
	})

	// Persona 5: Distressed / Detained Adult (Pretrial Detention + Emergency Housing + Uncontrolled Chronic)
	t.Run("Distressed_Detained_Adult", func(t *testing.T) {
		eng, err := sim.NewPlayableModernEngine(31005, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", CityDefID: "modern:city:nyc", StartingAge: 40, StartingCashUSD: 1_000_000,
		})
		if err != nil {
			t.Fatalf("engine: %v", err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		actor.BaseStats["core:stat:health"] = 60
		actor.BaseStats["core:stat:stress"] = 55
		ws.Focus = kernel.FocusUpskill
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.HousingMode = modern.HousingEmergency
		pc.PendingCase = &modern.LegalCase{CaseID: "c1", OffenseID: modern.OffenseBurglary, DetainedPretrial: true, TrialTick: ws.Clock.Tick + 12}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Chronics = []modern.ChronicCondition{{Kind: "hypertension", Stage: "uncontrolled"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		vs := assertExactVitalsInvariants(t, "distressed_detained", eng)

		var sawEmergencyBW, sawPretrialHP, sawPretrialStress bool
		for _, d := range vs.BWDrivers {
			if d.DriverKey == "bw_emergency_housing" && d.Delta == 6 {
				sawEmergencyBW = true
			}
		}
		for _, d := range vs.HealthDrivers {
			if d.DriverKey == "hp_pretrial_detention" && d.Delta < 0 {
				sawPretrialHP = true
			}
		}
		for _, d := range vs.StressMonthlyDrivers {
			if d.DriverKey == "stress_pretrial_detention" && d.Delta > 0 {
				sawPretrialStress = true
			}
		}
		if !sawEmergencyBW || !sawPretrialHP || !sawPretrialStress {
			t.Fatalf("expected emergency BW (+6), pretrial HP, and pretrial Stress drivers: bw=%v hp=%v st=%v", sawEmergencyBW, sawPretrialHP, sawPretrialStress)
		}
	})
}

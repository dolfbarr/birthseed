package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0142EmployActorAtCitySector(t *testing.T, eng *sim.Engine, cityID kernel.EntityID, sectorID, roleDefID, remoteTier string, rung, tenureMo int, perf float64) kernel.EntityID {
	t.Helper()
	act, pc := v0140ActorPC(t, eng)
	var firmID kernel.EntityID
	var firmFC modern.FirmComponent
	for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
		fEnt := eng.State.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); ok && fc.CityID == cityID && fc.SectorID == sectorID {
			firmID = fid
			firmFC = fc
			break
		}
	}
	if firmID == 0 {
		t.Fatalf("no firm in city %d sector %s", cityID, sectorID)
	}
	cityEnt := eng.State.Entities.Get(cityID)
	cityComp, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	for _, e := range eng.State.Graph.Outgoing(act.ID, kernel.RelEmployedBy) {
		eng.State.Graph.Remove(e.ID)
	}
	eng.State.Graph.Add(kernel.Relation{From: act.ID, To: firmID, Kind: kernel.RelEmployedBy, CreatedAt: eng.State.Clock.Tick})
	sal := cityComp.MedianFormalWage * 2
	if sal < 400_000 {
		sal = 400_000
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firmID,
		EmployerCityID:    cityID,
		EmployerCountryID: cityComp.CountryID,
		CareerDefID:       roleDefID,
		SectorID:          sectorID,
		TrackID:           sectorID,
		Rung:              rung,
		RemoteTier:        remoteTier,
		Currency:          firmFC.Currency,
		MonthlySalary:     sal,
		BaseMonthlySalary: sal,
		TenureMonths:      tenureMo,
		Performance:       perf,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	return firmID
}

func TestV0142MNCSeedingRequestICTAndAccompanyFamily(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Verify bootstrap linked global MNCs deterministically across hubs with VisaSponsorshipTier == 2.
	mncCount := 0
	for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
		fEnt := eng.State.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); ok && fc.MNCGroupID != "" {
			mncCount++
			if fc.VisaSponsorshipTier != 2 || len(fc.MNCFootprintISO3s) < 3 {
				t.Fatalf("expected MNC firm %d to have tier=2 and footprint>=3, got %+v", fid, fc)
			}
		}
	}
	if mncCount < 15 {
		t.Fatalf("expected >=15 MNC firms across 8 active cities, got %d", mncCount)
	}

	act, pc := v0140ActorPC(t, eng)
	nycID := pc.ResidenceCityID
	berlinID, _ := v0140FindCityByISO(t, eng, "DEU")
	tokyoID, _ := v0140FindCityByISO(t, eng, "JPN")
	lagosID, _ := v0140FindCityByISO(t, eng, "NGA")

	// Add healthy spouse (synthetic NPC health >= 85) to test G3 accompanying relocation via ICT.
	spouse := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:spouse",
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:happiness": 75},
		CreatedAt: eng.State.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:             27,
		CitizenshipCountryID: pc.CitizenshipCountryID,
		ResidenceCountryID:   pc.ResidenceCountryID,
		ResidenceCityID:      nycID,
	})
	spRel := kernel.Relation{
		From:      act.ID,
		To:        spouse.ID,
		Kind:      kernel.RelSpouse,
		Strength:  82,
		Symmetric: true,
		CreatedAt: 0,
	}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	eng.State.Graph.Add(spRel)

	// 2. ICT gate checks: unemployed -> blocked; short tenure -> blocked; out-of-footprint (NGA for citrus_devices) -> blocked.
	rawBer, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: berlinID, AccompanyFamily: true})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid {
		t.Fatalf("expected unemployed actor to fail CmdRequestICT")
	}

	v0142EmployActorAtCitySector(t, eng, nycID, "tech", "senior_engineer", modern.RemoteOnsite, 3, 6, 82)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid || !strings.Contains(prev.ErrorText, "18") {
		t.Fatalf("expected <18m tenure to block CmdRequestICT cleanly, got %+v", prev)
	}

	// Satisfy 18m tenure + test out-of-footprint NGA block + cooling-off block + WorldView projection.
	car, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)
	car.TenureMonths = 22
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)

	rawLagos, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: lagosID})
	if prevLagos := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawLagos}); prevLagos.Valid {
		t.Fatalf("expected tech MNC without NGA footprint to block Lagos ICT, got %+v", prevLagos)
	}

	worldEN := eng.QueryWorld("en")
	var berRow sim.CityRow
	for _, ci := range worldEN.Cities {
		if ci.CityID == berlinID {
			berRow = ci
			break
		}
	}
	if !berRow.IsMNCHub || !berRow.CanRequestICT {
		t.Fatalf("expected Berlin to project IsMNCHub=true CanRequestICT=true for NYC tech MNC employee, got %+v", berRow)
	}

	// 3. Execute CmdRequestICT to Berlin (retrying across ticks if stochastic roll denies), asserting $0 actor debit, VisaICT, stipend, CumulativeMNCMonths, and spouse move.
	act.BaseStats["core:stat:reputation"] = 90
	car.Performance = 96
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)
	prevBer := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer})
	if !prevBer.Valid || len(prevBer.GuaranteedDeltas) < 2 {
		t.Fatalf("expected valid Berlin ICT preview, got %+v", prevBer)
	}
	for i := 0; i < 6; i++ {
		balBeforeApply := eng.State.Ledger.Balance(act.ID, "usd")
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); err != nil {
			t.Fatalf("CmdRequestICT Berlin error: %v", err)
		}
		if balAfterApply := eng.State.Ledger.Balance(act.ID, "usd"); balBeforeApply != balAfterApply {
			t.Fatalf("expected MNC to cover 100%% of ICT relocation cost, actor USD changed %d -> %d", balBeforeApply, balAfterApply)
		}
		_, pcCheck := v0140ActorPC(t, eng)
		if pcCheck.ResidenceCityID == berlinID {
			break
		}
		v0140StepAndCheck(t, eng, 1, nil)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after ICT: %v", err)
	}

	act, pcAfter := v0140ActorPC(t, eng)
	if pcAfter.ResidenceCityID != berlinID {
		t.Fatalf("expected actor relocated to Berlin %d, got %d", berlinID, pcAfter.ResidenceCityID)
	}
	avICT := modern.FindActiveVisa(pcAfter.ActiveVisas, "DEU", eng.State.Clock.Tick)
	if avICT == nil || avICT.Kind != modern.VisaICT || avICT.WorkRight != modern.WorkRightEmployerBound {
		t.Fatalf("expected VisaICT granted on DEU transfer, got %+v", avICT)
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)
	if carAfter.CumulativeMNCMonths < 22 || carAfter.ExpatStipendMonthly <= 0 || carAfter.ExpatStipendMonthsLeft < 20 {
		t.Fatalf("expected CumulativeMNCMonths>=22 & 24m expat stipend, got %+v", carAfter)
	}
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, eng.Components, modern.CompPerson)
	if spPC.ResidenceCityID != berlinID {
		t.Fatalf("expected accompanying spouse moved to Berlin %d, got %d", berlinID, spPC.ResidenceCityID)
	}

	// 4. Subsequent ICT from Berlin -> London via GlobalCityID (SimLOD country promotion + MNC sister creation).
	carAfter.Performance = 96
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, carAfter)
	rawLon, _ := sim.MarshalPayload(sim.RequestICTPayload{GlobalCityID: "world:city:gbr_london"})
	prevLon := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawLon})
	if !prevLon.Valid {
		t.Fatalf("expected valid GlobalCityID ICT preview for London (GBR), got %+v", prevLon)
	}
	for i := 0; i < 6; i++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawLon}); err != nil {
			t.Fatalf("CmdRequestICT London error: %v", err)
		}
		_, pcCheck := v0140ActorPC(t, eng)
		if resolveTestCountryISO(eng, pcCheck.ResidenceCountryID) == "GBR" {
			break
		}
		v0140StepAndCheck(t, eng, 1, nil)
	}
	_, pcLon := v0140ActorPC(t, eng)
	if iso := resolveTestCountryISO(eng, pcLon.ResidenceCountryID); iso != "GBR" {
		t.Fatalf("expected promoted relocation to GBR, got %q (city=%d)", iso, pcLon.ResidenceCityID)
	}
	_ = tokyoID
}

func resolveTestCountryISO(eng *sim.Engine, cid kernel.EntityID) string {
	if cEnt := eng.State.Entities.Get(cid); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
			return cc.ISO3
		}
	}
	return ""
}

func TestV0142OpenForeignSubsidiaryDigitalNomadVisasAndMortgageBlock(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       30,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   90_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act, pc := v0140ActorPC(t, eng)
	nycID := pc.ResidenceCityID
	berlinID, _ := v0140FindCityByISO(t, eng, "DEU")

	// 1. Launch player business -> check OpenForeignSubsidiary gate enforcement -> upgrade scale -> open subsidiary in DEU.
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: nycID, SectorID: "tech", SeedCapital: 20_000_000, HireManager: true})
	var bizID kernel.EntityID
	for attempt := 0; attempt < 6 && bizID == 0; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart}); err != nil {
			t.Fatalf("StartBusiness error: %v", err)
		}
		for _, edge := range eng.State.Graph.Outgoing(act.ID, kernel.RelOwns) {
			if bEnt := eng.State.Entities.Get(edge.To); bEnt != nil && bEnt.Kind == kernel.KindBusiness {
				bizID = bEnt.ID
				break
			}
		}
	}
	if bizID == 0 {
		t.Fatalf("expected StartBusiness to launch a player business within 6 attempts")
	}
	rawSubFail, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{BusinessID: bizID, TargetCityID: berlinID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubFail}); prev.Valid {
		t.Fatalf("expected unscaled business (<50 headcount) to fail OpenForeignSubsidiary")
	}
	bizEnt := eng.State.Entities.Get(bizID)
	bfc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	bfc.Headcount = 55
	bfc.Productivity = 1.6
	bfc.PositiveEBITDAStreak = 14
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, bfc)

	prevSubOK := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubFail})
	if !prevSubOK.Valid {
		t.Fatalf("expected scaled business to pass OpenForeignSubsidiary preview, got %+v", prevSubOK)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubFail}); err != nil {
		t.Fatalf("OpenForeignSubsidiary error: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violated after subsidiary: %v", err)
	}
	bfcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	if bfcAfter.MNCGroupID == "" || bfcAfter.VisaSponsorshipTier != 2 || len(bfcAfter.MNCFootprintISO3s) != 2 {
		t.Fatalf("expected parent business promoted to player MNC, got %+v", bfcAfter)
	}
	// Founder can now request ICT as L-1A executive into DEU footprint!
	rawFounderICT, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: berlinID})
	if prevFICT := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawFounderICT}); !prevFICT.Valid {
		t.Fatalf("expected player-MNC founder to qualify for CmdRequestICT preview, got %+v", prevFICT)
	}

	// 2. Digital Nomad Visas: ESP (Beckham 24% 72m), PRT (IFICI 20% 120m tech + Edu>=60), DEU unavailable, THA savings-only.
	rawDEUNomad, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaDigitalNomad})
	if pDEU := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawDEUNomad}); pDEU.Valid || !strings.Contains(strings.ToLower(pDEU.ErrorText), "nomad") {
		t.Fatalf("expected DEU to reject Digital Nomad Visa with localized error, got %+v", pDEU)
	}

	// Employ actor in Global Remote Tech role -> apply for Spain (ESP) DNV -> assert WorkRightRemoteOnly & Beckham regime.
	v0142EmployActorAtCitySector(t, eng, nycID, "tech", "principal_architect", modern.RemoteGlobal, 4, 12, 85)
	car, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)
	car.MonthlySalary = 1_200_000
	car.BaseMonthlySalary = 1_200_000
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)

	rawESP, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "ESP", Kind: modern.VisaDigitalNomad})
	prevESP := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawESP})
	if !prevESP.Valid {
		t.Fatalf("expected RemoteGlobal high earner to qualify for ESP DNV, got %+v", prevESP)
	}
	// Step ticks up to 5 if stochastic roll denies first attempt.
	var avESP *modern.VisaRecord
	for i := 0; i < 6; i++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawESP}); err != nil {
			t.Fatalf("ApplyVisa ESP DNV error: %v", err)
		}
		_, pcNow := v0140ActorPC(t, eng)
		if av := modern.FindActiveVisa(pcNow.ActiveVisas, "ESP", eng.State.Clock.Tick); av != nil && av.Kind == modern.VisaDigitalNomad {
			avESP = av
			break
		}
		v0140StepAndCheck(t, eng, 1, nil)
	}
	if avESP == nil || avESP.WorkRight != modern.WorkRightRemoteOnly || mathAbs(avESP.ExpatFlatTaxRate-0.24) > 0.001 || avESP.ExpatTaxActiveUntil == 0 {
		t.Fatalf("expected ESP DNV with WorkRightRemoteOnly and 24%% Beckham tax rate, got %+v", avESP)
	}

	// Enforce WorkRightRemoteOnly in applyJobHandler + Mortgage block on DNV!
	rawMadridJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{
		CareerDefID:  "junior_developer",
		TargetCityID: findCityIDByISO3(t, eng, "ESP"),
		RemoteTier:   modern.RemoteOnsite,
	})
	if prevJob := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawMadridJob}); prevJob.Valid {
		t.Fatalf("expected DNV WorkRightRemoteOnly to block local Spain onsite job")
	}
	espCityID := findCityIDByISO3(t, eng, "ESP")
	rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        espCityID,
		PurchasePrice: 20_000_000,
		DownPayment:   6_000_000,
	})
	if prevMort := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); prevMort.Valid || !strings.Contains(strings.ToLower(prevMort.ErrorText), "mortgage") {
		t.Fatalf("expected DNV permit to block local mortgage cleanly, got %+v", prevMort)
	}
}

func mathAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func findCityIDByISO3(t *testing.T, eng *sim.Engine, iso string) kernel.EntityID {
	t.Helper()
	w := eng.QueryWorld("en")
	for _, ci := range w.Cities {
		if strings.EqualFold(ci.CountryISO3, iso) {
			return ci.CityID
		}
	}
	t.Fatalf("promoted city for %s not found", iso)
	return 0
}

func TestV0142USCBTCapitalGainsExpatPostingVsBusinessTripAndOverview(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       29,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   80_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	_, pc := v0140ActorPC(t, eng)
	nycID := pc.ResidenceCityID
	berlinID, _ := v0140FindCityByISO(t, eng, "DEU")
	austinID, _ := v0140FindCityByISO(t, eng, "USA")
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		if cid != nycID {
			if cEnt := eng.State.Entities.Get(cid); cEnt != nil {
				if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); hasC && ci.CountryID == pc.ResidenceCountryID {
					austinID = cid
					break
				}
			}
		}
	}

	// 1. Verify Territorial foreign passive/capital gains shield vs US Citizenship FTC residual on CmdSellAsset.
	_, areID := promoteTestCountry(t, eng, "ARE")
	_, areCC, _ := modern.ResolveCountryByISO(eng.State, eng.Components, "ARE")
	_, usaCC := v0140FindCountryByISO(t, eng, "USA")

	// Buy shares in Germany market and set tax residency to UAE (Territorial 0% cap gains) while actor holds USA citizenship.
	var deuMktID kernel.EntityID
	deuID, _ := v0140FindCountryByISO(t, eng, "DEU")
	for _, mid := range eng.State.Entities.ByKind(kernel.KindMarket) {
		mEnt := eng.State.Entities.Get(mid)
		if mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket); ok && mc.CountryID == deuID {
			deuMktID = mid
			break
		}
	}
	rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: deuMktID, Qty: 10})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy}); err != nil {
		t.Fatalf("BuyAsset DEU: %v", err)
	}
	// Double DEU market price to generate realized capital gain.
	mEnt := eng.State.Entities.Get(deuMktID)
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	mc.Price *= 2
	_ = kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, mc)

	act, pc := v0140ActorPC(t, eng)
	pc.TaxResidencyCountryID = areID
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	usTreasBefore := eng.State.Ledger.Balance(usaCC.TreasuryID, mc.Currency)
	areTreasBefore := eng.State.Ledger.Balance(areCC.TreasuryID, mc.Currency)
	rawSell, _ := sim.MarshalPayload(sim.SellAssetPayload{MarketID: deuMktID, Qty: 5})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: rawSell}); err != nil {
		t.Fatalf("SellAsset DEU under UAE+USA CBT: %v", err)
	}
	usTaxCollected := eng.State.Ledger.Balance(usaCC.TreasuryID, mc.Currency) - usTreasBefore
	areTaxCollected := eng.State.Ledger.Balance(areCC.TreasuryID, mc.Currency) - areTreasBefore
	if usTaxCollected <= 0 || areTaxCollected != 0 {
		t.Fatalf("expected US CBT cap-gains FTC residual > 0 and UAE territorial tax = 0, got US=%d UAE=%d", usTaxCollected, areTaxCollected)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violated after CBT SellAsset: %v", err)
	}

	// 2. Test business_trip vs expat_posting ("pass" 24m cooldown + "full" actual foreign relocation vs zero relocation on business_trip).
	v0142EmployActorAtCitySector(t, eng, nycID, "tech", "senior_engineer", modern.RemoteOnsite, 3, 12, 78)
	resCityBefore := pc.ResidenceCityID
	resCountryBefore := pc.ResidenceCountryID
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_bt_1", Kind: "business_trip", Category: modern.OppCatCareer, Tier: modern.OppTierStretch,
		TargetID: austinID, Resource: "usd", CreatedAt: eng.State.Clock.Tick, ExpiresAt: eng.State.Clock.Tick + 4,
	})
	rawBT, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_bt_1", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawBT}); err != nil {
		t.Fatalf("AcceptOpportunity business_trip: %v", err)
	}
	_, pcAfterBT := v0140ActorPC(t, eng)
	if pcAfterBT.ResidenceCityID != resCityBefore || pcAfterBT.ResidenceCountryID != resCountryBefore {
		t.Fatalf("expected business_trip zero residency change, got city %d->%d", resCityBefore, pcAfterBT.ResidenceCityID)
	}

	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_ex_pass", Kind: "expat_posting", Category: modern.OppCatLife, Tier: modern.OppTierDream,
		TargetID: berlinID, Resource: "eur", CreatedAt: eng.State.Clock.Tick, ExpiresAt: eng.State.Clock.Tick + 4,
	})
	rawExPass, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_ex_pass", ChoiceID: "pass"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawExPass}); err != nil {
		t.Fatalf("AcceptOpportunity expat_posting pass: %v", err)
	}
	_, pcAfterPass := v0140ActorPC(t, eng)
	if pcAfterPass.ExpatCooldownUntil != eng.State.Clock.Tick+24 {
		t.Fatalf("expected 24m expat cooldown on pass, got %d", pcAfterPass.ExpatCooldownUntil)
	}

	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_ex_full", Kind: "expat_posting", Category: modern.OppCatLife, Tier: modern.OppTierDream,
		TargetID: berlinID, Resource: "eur", CreatedAt: eng.State.Clock.Tick, ExpiresAt: eng.State.Clock.Tick + 4,
	})
	rawExFull, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_ex_full", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawExFull}); err != nil {
		t.Fatalf("AcceptOpportunity expat_posting full: %v", err)
	}
	_, pcAfterEx := v0140ActorPC(t, eng)
	if pcAfterEx.ResidenceCityID != berlinID || modern.FindActiveVisa(pcAfterEx.ActiveVisas, "DEU", eng.State.Clock.Tick) == nil {
		t.Fatalf("expected expat_posting full to relocate to Berlin %d with visa, got city=%d visas=%+v", berlinID, pcAfterEx.ResidenceCityID, pcAfterEx.ActiveVisas)
	}

	// 3. QueryMobilityOverview (8 pathways, TaxRegime, MNCGroupName, error_l10n EN/RU).
	mobEN := eng.QueryMobilityOverview("en", "ESP")
	mobRU := eng.QueryMobilityOverview("ru", "ESP")
	if len(mobEN.Pathways) != 8 || len(mobRU.Pathways) != 8 || !slices.Contains([]string{modern.TaxRegimeTerritorial, modern.TaxRegimeCitizenship, modern.TaxRegimeWorldwide, modern.TaxRegimeSpecialExpat, modern.TaxRegimeExemptDNV}, mobEN.TaxRegime) {
		t.Fatalf("unexpected QueryMobilityOverview v0.14.2 fields: EN=%+v RU=%+v", mobEN, mobRU)
	}
	if mobEN.TaxRegimeText == "" || mobEN.MNCGroupName == "" {
		t.Fatalf("expected populated TaxRegimeText and MNCGroupName, got %+v", mobEN)
	}
	if msg := eng.FormatCommandErrorText("ru", "digital_nomad_visa_unavailable"); msg == "" {
		t.Fatal("empty")
	}
	for _, rawErr := range []string{
		"digital_nomad_visa_unavailable",
		"dnv_requires_remote_income",
		"dnv_income_or_savings_insufficient",
		"nomad_visa_forbids_mortgage",
		"remote-only permit",
		"ict_requires_mnc_employer",
		"ict_requires_tenure",
		"ict_requires_rung",
		"ict_requires_performance",
		"ict_employer_distressed",
		"ict_requires_foreign_hub",
		"ict_not_in_mnc_footprint",
		"ict_cooling_off_active",
		"subsidiary_requires_headcount",
		"subsidiary_requires_productivity",
		"subsidiary_requires_ebitda_streak",
		"subsidiary must target a foreign country",
	} {
		msgEN := eng.FormatCommandErrorText("en", rawErr)
		msgRU := eng.FormatCommandErrorText("ru", rawErr)
		if msgEN == rawErr || msgRU == rawErr || msgEN == "" || msgRU == "" {
			t.Fatalf("expected localized EN/RU message for %q, got EN=%q RU=%q", rawErr, msgEN, msgRU)
		}
	}
}

func TestV0142DeterminismAndTemporaryHopExitTaxScope(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14204, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       27,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   500_000_000, // $5M > $2M US ExitTaxThreshold
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act, pc := v0140ActorPC(t, eng)
	// Grant temporary Croatian DNV (0% tax-exempt) -> temporary hop quote skips ExitTaxThreshold.
	_, hrvID := promoteTestCountry(t, eng, "HRV")
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:   "HRV",
		CountryID:     hrvID,
		Kind:          modern.VisaDigitalNomad,
		GrantedAtTick: 0,
		ExpiresAtTick: 18,
		WorkRight:     modern.WorkRightRemoteOnly,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	var estTemp, estPerm sim.CityRow
	for _, ci := range eng.QueryWorld("en").Cities {
		if ci.CountryISO3 == "HRV" {
			estTemp = ci
		}
		if ci.CountryISO3 == "DEU" {
			estPerm = ci
		}
	}
	if estTemp.EstExitTaxLocal != 0 {
		t.Fatalf("expected $0 ExitTax on temporary HRV DNV hop, got %d", estTemp.EstExitTaxLocal)
	}
	if estPerm.CountryISO3 == "DEU" && estPerm.CityID == 0 {
		t.Fatalf("expected valid DEU CityRow")
	}

	// Deterministic snapshot hash check across two independently seeded runs executing business_trip + ICT.
	runSeq := func() []byte {
		e, err := sim.NewPlayableModernEngine(14205, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 10_000_000, StartingEducation: 85,
		})
		if err != nil {
			t.Fatalf("seed engine: %v", err)
		}
		a, p := v0140ActorPC(t, e)
		berID, _ := v0140FindCityByISO(t, e, "DEU")
		v0142EmployActorAtCitySector(t, e, p.ResidenceCityID, "tech", "senior_engineer", modern.RemoteOnsite, 3, 24, 92)
		a.BaseStats["core:stat:reputation"] = 80
		e.State.Opportunities = append(e.State.Opportunities, kernel.Opportunity{
			ID: "bt_det", Kind: "business_trip", Category: modern.OppCatCareer, Tier: modern.OppTierStretch,
			TargetID: p.ResidenceCityID, Resource: "usd", CreatedAt: 0, ExpiresAt: 4,
		})
		rawBT, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "bt_det", ChoiceID: "full"})
		_, _ = e.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawBT})
		rawICT, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: berID})
		_, _ = e.Apply(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawICT})
		v0140StepAndCheck(t, e, 2, nil)
		snap, err := e.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot: %v", err)
		}
		return snap
	}
	s1 := runSeq()
	s2 := runSeq()
	if string(s1) != string(s2) {
		t.Fatalf("determinism mismatch across identical v0.14.2 ICT runs (%d vs %d bytes)", len(s1), len(s2))
	}
}

func promoteTestCountry(t *testing.T, eng *sim.Engine, iso string) (kernel.EntityID, kernel.EntityID) {
	t.Helper()
	cid, err := eng.PromoteCountryToActive(iso)
	if err != nil {
		t.Fatalf("PromoteCountryToActive(%s): %v", iso, err)
	}
	return cid, cid
}

func TestV0142AdditionalGateAndCoveragePaths(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14206, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 95_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act, pc := v0140ActorPC(t, eng)
	nycID := pc.ResidenceCityID
	berlinID, _ := v0140FindCityByISO(t, eng, "DEU")
	tokyoID, _ := v0140FindCityByISO(t, eng, "JPN")

	// 1. Bad payloads & ICT prerequisite gates (rung < 2, perf < 68, distressed employer, domestic hub, cooling-off).
	for _, cmd := range []kernel.CommandEnvelope{
		{Type: sim.CmdRequestICT, Payload: []byte("{bad")},
		{Type: sim.CmdOpenForeignSubsidiary, Payload: []byte("{bad")},
	} {
		if _, err := eng.Apply(cmd); err == nil {
			t.Fatalf("expected error on bad JSON for %s", cmd.Type)
		}
	}

	firmID := v0142EmployActorAtCitySector(t, eng, nycID, "tech", "junior_developer", modern.RemoteOnsite, 1, 24, 90)
	rawBer, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: berlinID})
	if prev := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid {
		t.Fatal("expected rung<2 blocked for ICT")
	}

	car, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)
	car.Rung = 3
	car.Performance = 55
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid {
		t.Fatal("expected perf<68 blocked for ICT")
	}
	car.Performance = 88
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)

	fEnt := eng.State.Entities.Get(firmID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm)
	fc.DistressStreak = 2
	_ = kernel.SetComponent(fEnt, eng.Components, modern.CompFirm, fc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid {
		t.Fatal("expected distressed employer blocked for ICT")
	}
	fc.DistressStreak = 0
	_ = kernel.SetComponent(fEnt, eng.Components, modern.CompFirm, fc)

	rawDomestic, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: nycID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawDomestic}); prev.Valid {
		t.Fatal("expected domestic hub blocked for ICT")
	}

	act, pc = v0140ActorPC(t, eng)
	pc.ICTCoolingOff = map[string]kernel.Tick{"DEU": eng.State.Clock.Tick + 6}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawBer}); prev.Valid {
		t.Fatal("expected cooling-off blocked for ICT")
	}
	pc.ICTCoolingOff = nil
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// 2. Digital Nomad checks: Regional remote TZ>6h blocked for JPN, THA DTV savings-only, HRV lump-sum, PRT IFICI.
	car.RemoteTier = modern.RemoteRegional
	car.MonthlySalary = 900_000
	car.BaseMonthlySalary = 900_000
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)
	rawJPN, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "JPN", Kind: modern.VisaDigitalNomad})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawJPN}); prev.Valid {
		t.Fatal("expected RemoteRegional USA->JPN (>6h TZ gap) to block JPN DNV")
	}
	rawTHA, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "THA", Kind: modern.VisaDigitalNomad})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawTHA}); !prev.Valid {
		t.Fatalf("expected liquid savings to qualify for THA DTV preview, got %+v", prev)
	}
	rawHRV, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "HRV", Kind: modern.VisaDigitalNomad})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawHRV}); !prev.Valid {
		t.Fatalf("expected lump-sum savings to qualify for HRV DNV preview, got %+v", prev)
	}
	car.RemoteTier = modern.RemoteGlobal
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, car)
	rawPRT, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "PRT", Kind: modern.VisaDigitalNomad})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPRT}); !prev.Valid {
		t.Fatalf("expected RemoteGlobal tech earner to qualify for PRT DNV preview, got %+v", prev)
	}

	// ShortStay mortgage block check.
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{CountryISO3: "DEU", GrantedAtTick: 0, ExpiresAtTick: 3, Kind: modern.VisaShortStay, WorkRight: modern.WorkRightNone})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	rawMortDE, _ := sim.MarshalPayload(sim.TakeMortgagePayload{CityID: berlinID, PurchasePrice: 20_000_000, DownPayment: 6_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMortDE}); prev.Valid {
		t.Fatal("expected ShortStay permit to block mortgage")
	}

	// 3. OpenForeignSubsidiary gates (productivity, ebitda, domestic target, TargetISO3 SimLOD promotion) + CmdExitBusiness CBT split.
	rawStart, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: nycID, SectorID: "tech", SeedCapital: 15_000_000, HireManager: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawStart}); err != nil {
		t.Fatalf("StartBusiness: %v", err)
	}
	var bizID kernel.EntityID
	for _, edge := range eng.State.Graph.Outgoing(act.ID, kernel.RelOwns) {
		if bEnt := eng.State.Entities.Get(edge.To); bEnt != nil && bEnt.Kind == kernel.KindBusiness {
			bizID = bEnt.ID
			break
		}
	}
	bEnt := eng.State.Entities.Get(bizID)
	bfc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
	bfc.Headcount = 55
	bfc.Productivity = 1.0
	_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, bfc)
	rawSubIRL, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{BusinessID: bizID, TargetISO3: "IRL"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubIRL}); prev.Valid {
		t.Fatal("expected low productivity to block OpenForeignSubsidiary")
	}
	bfc.Productivity = 1.6
	bfc.PositiveEBITDAStreak = 4
	_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, bfc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubIRL}); prev.Valid {
		t.Fatal("expected <12m EBITDA streak to block OpenForeignSubsidiary")
	}
	bfc.PositiveEBITDAStreak = 15
	_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, bfc)
	rawSubDom, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{BusinessID: bizID, TargetISO3: "USA"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubDom}); prev.Valid {
		t.Fatal("expected same-country subsidiary to be blocked")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: rawSubIRL}); err != nil {
		t.Fatalf("OpenForeignSubsidiary IRL promote: %v", err)
	}

	// Exit a German business while UAE tax resident + USA citizen to exercise US CBT residual on CmdExitBusiness.
	_, areID := promoteTestCountry(t, eng, "ARE")
	_, usaCC := v0140FindCountryByISO(t, eng, "USA")
	rawBizDE, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: berlinID, SectorID: "tech", SeedCapital: 8_000_000, HireManager: true})
	var bizDE kernel.EntityID
	for attempt := 0; attempt < 10 && bizDE == 0; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBizDE}); err != nil {
			t.Fatalf("StartBusiness DE: %v", err)
		}
		for _, edge := range eng.State.Graph.Outgoing(act.ID, kernel.RelOwns) {
			if b2 := eng.State.Entities.Get(edge.To); b2 != nil && b2.Kind == kernel.KindBusiness && b2.ID != bizID {
				if f2, ok2, _ := kernel.GetComponent[modern.FirmComponent](b2, eng.Components, modern.CompFirm); ok2 && f2.CityID == berlinID {
					bizDE = b2.ID
					f2.TrailingEBITDA = []kernel.Amount{6_000_000, 6_000_000, 6_000_000}
					_ = kernel.SetComponent(b2, eng.Components, modern.CompFirm, f2)
					break
				}
			}
		}
		if bizDE == 0 {
			v0140StepAndCheck(t, eng, 1, nil)
		}
	}
	if bizDE == 0 {
		t.Fatal("failed to launch Berlin business for CBT test")
	}
	act, pc = v0140ActorPC(t, eng)
	pc.TaxResidencyCountryID = areID
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	usTreasBefore := eng.State.Ledger.Balance(usaCC.TreasuryID, "eur")
	rawExitDE, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bizDE})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: rawExitDE}); err != nil {
		t.Fatalf("ExitBusiness DE CBT: %v", err)
	}
	if eng.State.Ledger.Balance(usaCC.TreasuryID, "eur") <= usTreasBefore {
		t.Fatalf("expected US CBT cap gains residual collected on foreign business exit")
	}
	_ = tokyoID
}

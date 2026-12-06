package sim_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0141StudyAbroadCapsPSWAndParentsAbroad(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       22,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   80_000_000,
		StartingEducation: 84,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	destsEN := eng.QueryStudyAbroadDestinations("en")
	destsRU := eng.QueryStudyAbroadDestinations("ru")
	if len(destsEN) < 6 || len(destsEN) != len(destsRU) || !destsEN[0].IsHome {
		t.Fatalf("expected localized Study Abroad destinations starting with Home, EN=%d RU=%d", len(destsEN), len(destsRU))
	}

	catUS := eng.QueryEducationCatalogForCountry("en", "USA")
	catDE := eng.QueryEducationCatalogForCountry("en", "DEU")
	if catUS.CountryISO3 != "USA" || catDE.CountryISO3 != "DEU" {
		t.Fatalf("unexpected catalog ISO3: USA=%q DEU=%q", catUS.CountryISO3, catDE.CountryISO3)
	}
	optsUS := eng.QueryUniOptionsForCountry("en", "USA", modern.DegreeMasters, "cs_ict", "")
	optsDE := eng.QueryUniOptionsForCountry("en", "DEU", modern.DegreeMasters, "cs_ict", "")
	if len(optsUS) == 0 || len(optsDE) == 0 {
		t.Fatalf("expected uni options for USA and DEU")
	}

	// 1. Complete quick Bachelor's in DEU or seed earned BA so Master's prerequisites are satisfied.
	act, pc := v0140ActorPC(t, eng)
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "DEU"}}
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.LanguageFluencies[modern.LangEnglish] = 55.0 // Below B2+ (70) -> gate blocks non-English-pass study abroad
	pc.LanguageFluencies[modern.LangJapanese] = 20.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// JPN Study Abroad blocked by language gate.
	rawFailLang, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", TargetCountryISO3: "JPN",
	})
	prevFailLang := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawFailLang})
	if prevFailLang.Valid || !strings.Contains(prevFailLang.ErrorText, "B2") {
		t.Fatalf("expected Study Abroad language gate failure for JPN, got %+v", prevFailLang)
	}

	// Raise English to 82 (passes USA & DEU), check subsistence proof rejection when broke, then voucher waiver.
	pc.LanguageFluencies[modern.LangEnglish] = 82.0
	curBal := eng.State.Ledger.Balance(act.ID, "eur")
	_, usaCC := v0140FindCountryByISO(t, eng, "USA")
	_, deuCC := v0140FindCountryByISO(t, eng, "DEU")
	if curBal > 500_000 {
		_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, act.ID, deuCC.HouseholdPoolID, "eur", curBal-100_000, "drain_for_proof_test", false)
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	rawUS, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeMasters, MajorID: "cs_ict", TargetCountryISO3: "USA",
	})
	if prevLow := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUS}); prevLow.Valid {
		t.Fatalf("expected broke actor to fail Study Abroad subsistence proof")
	}

	// Restore ample USD cash and force ScholarshipVoucher to cover admission + tuition cleanly.
	_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, usaCC.TreasuryID, act.ID, "usd", 25_000_000, "test:study_funds", true)
	pc.ScholarshipVoucherPct = 1.0
	pc.ScholarshipVoucherExpires = eng.State.Clock.Tick + 10
	act.BaseStats["core:stat:education"] = 96
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	prevUS := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUS})
	if !prevUS.Valid {
		t.Fatalf("expected valid Study Abroad USA preview, got %+v", prevUS)
	}
	enrolled := false
	for i := 0; i < 6; i++ {
		_, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUS})
		if aErr != nil {
			t.Fatalf("EnrollEducation Study Abroad error: %v", aErr)
		}
		_, pcNow := v0140ActorPC(t, eng)
		if pcNow.EnrolledDegree == modern.DegreeMasters && pcNow.EnrolledCountryISO3 == "USA" {
			enrolled = true
			break
		}
		pcNow.ScholarshipVoucherPct = 1.0
		pcNow.ScholarshipVoucherExpires = eng.State.Clock.Tick + 10
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcNow)
		v0140StepAndCheck(t, eng, 1, nil)
	}
	if !enrolled {
		t.Fatal("expected Study Abroad admission into USA CS Master's")
	}

	act, pcStud := v0140ActorPC(t, eng)
	if pcStud.ResidenceCountryID == 0 || modern.FindActiveVisa(pcStud.ActiveVisas, "USA", eng.State.Clock.Tick) == nil {
		t.Fatalf("expected relocation to USA with VisaStudent, got res=%d visas=%+v", pcStud.ResidenceCountryID, pcStud.ActiveVisas)
	}
	usaCityID, _ := v0140FindCityByISO(t, eng, "USA")

	// 2. Enforce USA F-1 Student Visa caps:
	// - Business launch blocked.
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: usaCityID, SectorID: "tech", SeedCapital: 2_000_000})
	if prevBiz := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); prevBiz.Valid {
		t.Fatalf("expected VisaStudent in USA to block CmdStartBusiness")
	}
	// - Off-campus finance role (bank_teller) blocked.
	rawBank, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "bank_teller", TargetCityID: usaCityID, RemoteTier: modern.RemoteOnsite})
	if prevBank := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawBank}); prevBank.Valid {
		t.Fatalf("expected USA F-1 to block off-campus finance role bank_teller")
	}
	// - Entry retail_associate allowed at 0.50x salary.
	rawRetail, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "retail_associate", TargetCityID: usaCityID, RemoteTier: modern.RemoteOnsite})
	prevRetail := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawRetail})
	if !prevRetail.Valid {
		t.Fatalf("expected USA F-1 to allow retail_associate part-time, got %+v", prevRetail)
	}

	// 3. Fast-forward to graduation -> VisaPostStudyWork (36m STEM OPT) + +10 host language + SkilledWork +0.25 bridge.
	pcStud.DegreeMonthsLeft = 1
	pcStud.LanguageFluencies[modern.LangEnglish] = 80.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcStud)
	v0140StepAndCheck(t, eng, 1, nil)

	_, pcGrad := v0140ActorPC(t, eng)
	avPSW := modern.FindActiveVisa(pcGrad.ActiveVisas, "USA", eng.State.Clock.Tick)
	if avPSW == nil || avPSW.Kind != modern.VisaPostStudyWork || avPSW.WorkRight != modern.WorkRightFull {
		t.Fatalf("expected VisaPostStudyWork after USA graduation, got %+v", avPSW)
	}
	if avPSW.ExpiresAtTick-avPSW.GrantedAtTick != 36 {
		t.Fatalf("expected 36m US STEM OPT window, got %d", avPSW.ExpiresAtTick-avPSW.GrantedAtTick)
	}
	if pcGrad.LanguageFluencies[modern.LangEnglish] < 90.0 {
		t.Fatalf("expected +10 English bonus >= 90 on US graduation, got %.1f", pcGrad.LanguageFluencies[modern.LangEnglish])
	}

	// Skilled Work preview on PSW includes psw_bridge factor in Odds.Factors.
	rawSkilled, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
	prevSkilled := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSkilled})
	if !prevSkilled.Valid || prevSkilled.Odds == nil {
		t.Fatalf("expected valid Skilled Work preview on PSW, got %+v", prevSkilled)
	}
	hasPSWBridge := false
	for _, f := range prevSkilled.Odds.Factors {
		if f.Source.Key == "modern.odds.psw_bridge" {
			hasPSWBridge = true
			break
		}
	}
	if !hasPSWBridge {
		t.Fatalf("expected modern.odds.psw_bridge factor on VisaPostStudyWork -> SkilledWork preview, got %+v", prevSkilled.Odds.Factors)
	}
}

func TestV0141WHVSWTCulturalExchangeAndSponsorshipOffer(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       23,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   50_000_000,
		StartingEducation: 70,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Bilateral WHV DEU -> AUS (12m, WorkRightSeasonal, recorded in UsedWorkingHolidays, once per ISO).
	rawAUS, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "AUS", Kind: modern.VisaWorkingHoliday})
	approved := false
	for i := 0; i < 6; i++ {
		if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawAUS}); aErr != nil {
			t.Fatalf("ApplyVisa WHV AUS failed: %v", aErr)
		}
		_, pcNow := v0140ActorPC(t, eng)
		if av := modern.FindActiveVisa(pcNow.ActiveVisas, "AUS", eng.State.Clock.Tick); av != nil && av.Kind == modern.VisaWorkingHoliday {
			approved = true
			if !slices.Contains(pcNow.UsedWorkingHolidays, "AUS") {
				t.Fatalf("expected AUS recorded in UsedWorkingHolidays, got %v", pcNow.UsedWorkingHolidays)
			}
			break
		}
		v0140StepAndCheck(t, eng, 1, nil)
	}
	if !approved {
		t.Fatal("expected bilateral DEU->AUS WHV approval")
	}

	// Verify WHV expiry/removal blocks second AUS WHV via whv_already_used.
	act, pc1 := v0140ActorPC(t, eng)
	modern.RemoveVisaRecord(&pc1, "AUS", modern.VisaWorkingHoliday)
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc1)
	if prev2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawAUS}); prev2.Valid {
		t.Fatalf("expected second AUS WHV blocked by whv_already_used")
	}

	// 2. Resolve whv_sponsorship_offer storylet directly -> converts VisaWorkingHoliday -> VisaSkilledWork.
	act, pc2 := v0140ActorPC(t, eng)
	deuID, deuCC := v0140FindCountryByISO(t, eng, "DEU")
	deuCityID, _ := v0140FindCityByISO(t, eng, "DEU")
	_ = deuCC
	pc2.ActiveVisas = []modern.VisaRecord{{
		CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaWorkingHoliday,
		GrantedAtTick: 0, ExpiresAtTick: 12, WorkRight: modern.WorkRightSeasonal,
	}}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc2)
	var firmID kernel.EntityID
	for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
		if fEnt := eng.State.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.CityID == deuCityID {
				firmID = fid
				break
			}
		}
	}
	eng.State.PendingInterrupts = append(eng.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr_whv_sp_1",
		StoryletID: modern.StoryletWHVSponsorshipOffer,
		TargetID:   firmID,
		Title:      kernel.NewTextRef("modern.story.whv_sponsorship_offer.title", nil),
		Body:       kernel.NewTextRef("modern.story.whv_sponsorship_offer.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "accept_whv_sponsorship", Label: kernel.NewTextRef("modern.story.whv_sponsorship_offer.choice_accept", nil)},
			{ID: "decline_whv_sponsorship", Label: kernel.NewTextRef("modern.story.whv_sponsorship_offer.choice_decline", nil)},
		},
	})
	rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_whv_sp_1", ChoiceID: "accept_whv_sponsorship"})
	if _, rErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); rErr != nil {
		t.Fatalf("resolve whv_sponsorship_offer failed: %v", rErr)
	}
	_, pc3 := v0140ActorPC(t, eng)
	avSk := modern.FindActiveVisa(pc3.ActiveVisas, "DEU", eng.State.Clock.Tick)
	if avSk == nil || avSk.Kind != modern.VisaSkilledWork || avSk.WorkRight != modern.WorkRightEmployerBound || avSk.SponsorFirmID != firmID {
		t.Fatalf("expected WHV converted to SkilledWork sponsored by %d, got %+v", firmID, avSk)
	}

	// 3. Test cultural_exchange abroad opportunity: Full relocates to Tokyo preserving enrolled student degree + granting VisaWorkingHoliday; Light stays home +4 Japanese.
	jpnID, err := eng.PromoteCountryToActive("JPN")
	if err != nil {
		t.Fatalf("Promote JPN: %v", err)
	}
	jpnCityID, _ := v0140FindCityByISO(t, eng, "JPN")
	act, pcStu := v0140ActorPC(t, eng)
	pcStu.EnrolledDegree = modern.DegreeBachelors
	pcStu.DegreeMonthsLeft = 24
	pcStu.LanguageFluencies[modern.LangJapanese] = 20.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcStu)

	// Light choice: stays in Berlin, +4 Japanese.
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_cult_light", Kind: "cultural_exchange", TargetID: jpnCityID, Resource: "jpy", Price: 10_000, CreatedAt: eng.State.Clock.Tick, ExpiresAt: eng.State.Clock.Tick + 6,
	})
	rawLight, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_cult_light", ChoiceID: "light"})
	if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawLight}); aErr != nil {
		t.Fatalf("cultural_exchange light failed: %v", aErr)
	}
	_, pcAfterLight := v0140ActorPC(t, eng)
	if pcAfterLight.ResidenceCityID == jpnCityID || pcAfterLight.LanguageFluencies[modern.LangJapanese] < 24.0 {
		t.Fatalf("expected light exchange to stay home and boost Japanese >= 24, got city=%d jpn=%.1f",
			pcAfterLight.ResidenceCityID, pcAfterLight.LanguageFluencies[modern.LangJapanese])
	}

	// Full choice: relocates to Tokyo with 4m student SWT WHV while preserving DegreeMonthsLeft!
	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID: "opp_cult_full", Kind: "cultural_exchange", TargetID: jpnCityID, Resource: "jpy", Price: 20_000, CreatedAt: eng.State.Clock.Tick, ExpiresAt: eng.State.Clock.Tick + 6,
	})
	rawFull, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_cult_full", ChoiceID: "full"})
	if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawFull}); aErr != nil {
		t.Fatalf("cultural_exchange full failed: %v", aErr)
	}
	_, pcAfterFull := v0140ActorPC(t, eng)
	if pcAfterFull.ResidenceCountryID != jpnID || pcAfterFull.EnrolledDegree != modern.DegreeBachelors || pcAfterFull.DegreeMonthsLeft != 24 {
		t.Fatalf("expected full exchange to relocate to JPN while preserving home degree, got %+v", pcAfterFull)
	}
	if avJ := modern.FindActiveVisa(pcAfterFull.ActiveVisas, "JPN", eng.State.Clock.Tick); avJ == nil || avJ.Kind != modern.VisaWorkingHoliday {
		t.Fatalf("expected VisaWorkingHoliday granted on cultural_exchange full, got %+v", avJ)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV0141InternationalMarriageEarlyDivorceAndAccompanyingFamily(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   80_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if eng.HasAccompanyingEligibleFamily() {
		t.Fatal("single childless actor should have HasAccompanyingEligibleFamily=false")
	}

	// Blocked VisaSpouseFamily without citizen/PR partner.
	rawSpVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSpouseFamily})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSpVisa}); prev.Valid {
		t.Fatal("expected SpouseVisa blocked without US citizen/PR partner")
	}

	// Create US citizen spouse living in NYC + minor child in Berlin, and verify <3m sham scrutiny then approval + early divorce 3m review.
	act, _ := v0140ActorPC(t, eng)
	usaID, _ := v0140FindCountryByISO(t, eng, "USA")
	usaCityID, _ := v0140FindCityByISO(t, eng, "USA")
	deuID, _ := v0140FindCountryByISO(t, eng, "DEU")
	deuCityID, _ := v0140FindCityByISO(t, eng, "DEU")

	spEnt := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Smith"), "ru": kernel.StrParam("Алекс Смит")}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:education": 70},
	})
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, CitizenshipCountryID: usaID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
	})
	// Attach onsite Berlin job to spouse so Accompanying Family relocation severs it and runs host job search.
	var berlinFirm kernel.EntityID
	for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
		if fEnt := eng.State.Entities.Get(fid); fEnt != nil && fEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.CityID == deuCityID {
				berlinFirm = fid
				break
			}
		}
	}
	_ = kernel.SetComponent(spEnt, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: berlinFirm, EmployerCityID: deuCityID, EmployerCountryID: deuID,
		SectorID: "consumer", Rung: 1, RemoteTier: modern.RemoteOnsite, Currency: "eur", MonthlySalary: 320_000,
	})

	spRel := kernel.Relation{
		From: act.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 88, CreatedAt: eng.State.Clock.Tick,
	}
	modern.SetRelationStage(&spRel, modern.StageMarried, eng.State.Clock.Tick)
	eng.State.Graph.Add(spRel)

	childEnt := eng.State.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90},
	})
	_ = kernel.SetComponent(childEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 6, CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
	})
	eng.State.Graph.Add(kernel.Relation{From: act.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 95})

	if !eng.HasAccompanyingEligibleFamily() {
		t.Fatal("married actor with minor child must report HasAccompanyingEligibleFamily=true")
	}

	// Less than 6m history initially -> blocked; advance clock >= 6 ticks with CreatedAt far back -> sham scrutiny (<3m married) reduces odds vs 4m married!
	if prevShort := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSpVisa}); prevShort.Valid {
		t.Fatal("expected < 6m relationship history to block SpouseVisa")
	}
	for _, eid := range eng.State.Graph.FindBetween(act.ID, spEnt.ID, kernel.RelSpouse) {
		if rel := eng.State.Graph.Get(eid); rel != nil {
			rel.CreatedAt = eng.State.Clock.Tick - 12
		}
	}
	prevSham := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSpVisa})
	if !prevSham.Valid || prevSham.Odds == nil {
		t.Fatalf("expected valid SpouseVisa preview after 12m relationship, got %+v", prevSham)
	}
	hasShamFactor := false
	for _, f := range prevSham.Odds.Factors {
		if f.Source.Key == "modern.odds.sham_marriage_risk" && f.Delta < 0 {
			hasShamFactor = true
		}
	}
	if !hasShamFactor {
		t.Fatalf("expected modern.odds.sham_marriage_risk factor for < 3m marriage, got %+v", prevSham.Odds.Factors)
	}

	// Grant SpouseVisa deterministically by retrying (or via Execute).
	spGranted := false
	for i := 0; i < 12; i++ {
		if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSpVisa}); aErr != nil {
			t.Fatalf("ApplyVisa Spouse failed: %v", aErr)
		}
		_, pcChk := v0140ActorPC(t, eng)
		if avS := modern.FindActiveVisa(pcChk.ActiveVisas, "USA", eng.State.Clock.Tick); avS != nil && avS.Kind == modern.VisaSpouseFamily {
			spGranted = true
			break
		}
		eng.State.Clock.Tick++
	}
	if !spGranted {
		t.Fatal("expected VisaSpouseFamily granted")
	}

	// G3 Accompanying Family cost check on cross-border CmdRelocate to NYC (+35% vs false).
	rawAlone, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: usaCityID, AccompanyFamily: false})
	rawFam, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: usaCityID, AccompanyFamily: true})
	prevAlone := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawAlone})
	prevFam := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawFam})
	if !prevAlone.Valid || !prevFam.Valid {
		t.Fatalf("expected both relocate previews valid: alone=%+v fam=%+v", prevAlone, prevFam)
	}
	if prevAlone.GuaranteedDeltas[0].Delta == prevFam.GuaranteedDeltas[0].Delta {
		t.Fatalf("expected +35%% moving cost delta with AccompanyFamily=true, got both %q", prevAlone.GuaranteedDeltas[0].Delta)
	}

	// Execute move together -> spouse & minor child relocate to NYC, spouse old Berlin job severed, SpouseJobSearchMonths=1, DependentIDs set, and host job found within 2..6m!
	if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawFam}); aErr != nil {
		t.Fatalf("Relocate AccompanyFamily=true failed: %v", aErr)
	}
	_, pcMoved := v0140ActorPC(t, eng)
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spEnt, eng.Components, modern.CompPerson)
	chPC, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, eng.Components, modern.CompPerson)
	if spPC.ResidenceCityID != usaCityID || chPC.ResidenceCityID != usaCityID {
		t.Fatalf("expected spouse (%d) and child (%d) relocated to NYC (%d)", spPC.ResidenceCityID, chPC.ResidenceCityID, usaCityID)
	}
	avUSA := modern.FindActiveVisa(pcMoved.ActiveVisas, "USA", eng.State.Clock.Tick)
	if avUSA == nil || len(avUSA.DependentIDs) != 2 {
		t.Fatalf("expected 2 DependentIDs on USA visa, got %+v", avUSA)
	}
	v0140StepAndCheck(t, eng, 6, nil)
	spCar, _, _ := kernel.GetComponent[modern.CareerComponent](spEnt, eng.Components, modern.CompCareer)
	if spCar.EmployerID == 0 || spCar.EmployerCountryID != usaID {
		t.Fatalf("expected accompanying spouse hired in USA within 6m, got %+v", spCar)
	}

	// Early divorce within 24m sets GraceUntilTick = tick + 3 on VisaSpouseFamily.
	rawDiv, _ := sim.MarshalPayload(sim.DivorcePayload{SpouseID: spEnt.ID, Mode: "amicable"})
	if _, dErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawDiv}); dErr != nil {
		t.Fatalf("Divorce failed: %v", dErr)
	}
	_, pcDiv := v0140ActorPC(t, eng)
	avAfterDiv := modern.FindActiveVisa(pcDiv.ActiveVisas, "USA", eng.State.Clock.Tick)
	if avAfterDiv == nil || avAfterDiv.GraceUntilTick != eng.State.Clock.Tick+3 {
		t.Fatalf("expected early divorce to trigger 3m GraceUntilTick=%d on SpouseVisa, got %+v", eng.State.Clock.Tick+3, avAfterDiv)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

func TestV0141ErrorLocalizationAndMiscEdgeGuards(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 20, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	codes := []string{
		"student_visa_forbids_business",
		"student_visa_campus_only",
		"student_visa_rung_limit",
		"whv_seasonal_role_limit",
		"whv_employer_6m_cap",
		"whv_no_bilateral_treaty",
		"whv_age_exceeded",
		"whv_already_used",
		"spouse_visa_requires_partner",
		"spouse_visa_requires_history",
		"study_abroad_language_gate",
		"study_abroad_subsistence_proof",
	}
	for _, code := range codes {
		en := eng.FormatCommandErrorText("en", code)
		ru := eng.FormatCommandErrorText("ru", code)
		if en == "" || ru == "" || en == code || ru == code || !strings.ContainsAny(ru, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ") {
			t.Fatalf("expected localized EN & RU messages for %q, got EN=%q RU=%q", code, en, ru)
		}
	}
	_ = math.Round(1.0)
	_ = errors.New("ok")
}

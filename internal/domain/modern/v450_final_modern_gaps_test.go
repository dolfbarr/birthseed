package modern

import (
	"math"
	"testing"

	"birthseed/internal/kernel"
)

func TestV450FinalModernGaps(t *testing.T) {
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4560, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "E", BaseFX: 0.90},
		{ID: "aed", Symbol: "A", BaseFX: 3.67},
	}, 1, 2, 3)
	ws.Clock.Tick = 24
	ws.RedenomFactor = map[kernel.ResourceID]float64{"usd": 1.0, "eur": 1.0, "aed": 1.0}

	// components.go: IsInCustody
	if IsInCustody(PersonComponent{LegalStatus: LegalStatusClean}) ||
		!IsInCustody(PersonComponent{LegalStatus: LegalStatusIncarcerated}) ||
		!IsInCustody(PersonComponent{LegalStatus: LegalStatusArrested}) ||
		!IsInCustody(PersonComponent{LegalStatus: LegalStatusClean, PendingCase: &LegalCase{DetainedPretrial: true}}) {
		t.Fatal("IsInCustody mismatch")
	}

	// scale.go: ReserveAnchorCPIIndex, USCPIIndex, ScaleUSDReal2026ToLocal
	if ReserveAnchorCPIIndex(nil, comps, "USA") != 1.0 {
		t.Fatal("nil ws ReserveAnchorCPIIndex must be 1.0")
	}
	usEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(usEnt, comps, CompCountry, CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.25, IncomeTaxRate: 0.30, CapGainsTaxRate: 0.20,
		MedianWageLocal: 500_000, HasCitizenshipTax: true, FEIEThresholdMinor: 12_650_000, TreasuryID: 1, HouseholdPoolID: 2,
	})
	deEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(deEnt, comps, CompCountry, CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.10, IncomeTaxRate: 0.35, CapGainsTaxRate: 0.25,
		MedianWageLocal: 400_000, PropCGTExemptMonths: 120, EqCGTExemptMonths: 60, TreasuryID: 3, HouseholdPoolID: 4,
	})
	aeEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(aeEnt, comps, CompCountry, CountryComponent{
		ISO3: "ARE", Currency: "aed", CPIIndex: 1.05, IncomeTaxRate: 0.0, CapGainsTaxRate: 0.0,
		MedianWageLocal: 1_500_000, TreasuryID: 5, HouseholdPoolID: 6,
	})
	paEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(paEnt, comps, CompCountry, CountryComponent{
		ISO3: "PAN", Currency: "usd", CPIIndex: 1.05, IncomeTaxRate: 0.25, CapGainsTaxRate: 0.10,
		MedianWageLocal: 200_000, TreasuryID: 7, HouseholdPoolID: 8,
	})
	cityBerlin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	if ReserveAnchorCPIIndex(ws, comps, "USA") != 1.25 || ReserveAnchorCPIIndex(ws, comps, "") != 1.25 || USCPIIndex(ws, comps) != 1.25 {
		t.Fatal("ReserveAnchorCPIIndex / USCPIIndex mismatch")
	}
	if ScaleUSDReal2026ToLocal(0, 1.2, 1.0) != 0 ||
		ScaleUSDReal2026ToLocal(100_000, math.NaN(), math.Inf(1)) != 100_000 ||
		ScaleUSDReal2026ToLocal(1, 0.001, 0.001) != 1 {
		t.Fatal("ScaleUSDReal2026ToLocal edge cases mismatch")
	}

	// tax_projection.go: EstimateIncomeTaxBreakdown (guards, expat visa, territorial, US CBT + FEIE + residual + church tax) & EstimateCapitalGainsTaxBreakdown.
	if b := EstimateIncomeTaxBreakdown(nil, comps, 0, PersonComponent{}, "usd", 100_000, true, 0); b.NetLocal != 100_000 {
		t.Fatal("nil ws income tax must return gross")
	}
	if b := EstimateIncomeTaxBreakdown(ws, comps, 0, PersonComponent{TaxResidencyCountryID: 99999}, "usd", 100_000, true, 0); b.NetLocal != 100_000 {
		t.Fatal("missing tax country must return gross")
	}
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, comps, CompCareer, CareerComponent{EmployerID: 77, EmployerCountryID: usEnt.ID})
	pcExpat := PersonComponent{
		CitizenshipCountryID:  usEnt.ID,
		ResidenceCountryID:    deEnt.ID,
		ResidenceCityID:       cityBerlin.ID,
		TaxResidencyCountryID: deEnt.ID,
		ReligionID:            string(ReligionCatholic),
		ActiveVisas: []VisaRecord{
			{CountryISO3: "DEU", ExpatTaxActiveUntil: 100, ExpatFlatTaxRate: 0.15},
		},
	}
	bdExpat := EstimateIncomeTaxBreakdown(ws, comps, actor.ID, pcExpat, "eur", 3_000_000, true, 0)
	if !bdExpat.ExpatRegimeApplied || bdExpat.HostPITLocal <= 0 || bdExpat.ChurchTaxLocal <= 0 || bdExpat.NetLocal >= bdExpat.GrossLocal {
		t.Fatalf("EstimateIncomeTaxBreakdown expat+church mismatch: %+v", bdExpat)
	}
	// Territorial tax in PAN with foreign employer + US CBT residual above FEIE.
	pcPan := PersonComponent{
		CitizenshipCountryID:  usEnt.ID,
		ResidenceCountryID:    paEnt.ID,
		TaxResidencyCountryID: paEnt.ID,
	}
	paCC, _, _ := kernel.GetComponent[CountryComponent](paEnt, comps, CompCountry)
	bdTerr := EstimateIncomeTaxBreakdownForCountry(ws, comps, pcPan, paCC, "", "usd", 5_000_000, true, true, false, 0)
	if !bdTerr.TerritorialApplied || bdTerr.HostPITLocal != 0 || bdTerr.USResidualLocal <= 0 {
		t.Fatalf("territorial + US CBT residual mismatch: %+v", bdTerr)
	}
	// US citizen living in ARE (zero PIT) with earned income <= FEIE -> FEIE applied, 0 US residual.
	aeCC, _, _ := kernel.GetComponent[CountryComponent](aeEnt, comps, CompCountry)
	bdFEIE := EstimateIncomeTaxBreakdownForCountry(ws, comps, pcExpat, aeCC, "", "aed", 200_000, true, false, false, 0)
	if !bdFEIE.USFEIEApplied || bdFEIE.USResidualLocal != 0 {
		t.Fatalf("FEIE below cap should yield 0 residual: %+v", bdFEIE)
	}
	// ComputeProgressivePIT edge cases: gross <= 0, baseRate > 0.65.
	if tax, r := ComputeProgressivePIT(0, 400_000, 0.30, "progressive"); tax != 0 || r != 0 {
		t.Fatal("zero gross PIT must be 0")
	}
	if tax, _ := ComputeProgressivePIT(1_000_000, 400_000, 0.90, "progressive"); tax <= 0 {
		t.Fatal("clamped high baseRate PIT must be > 0")
	}
	// EstimateCapitalGainsTaxBreakdown: expat exempt, zero PIT ISO, property & equity holding exempt, US CBT residual.
	deCC, _, _ := kernel.GetComponent[CountryComponent](deEnt, comps, CompCountry)
	if cgt := EstimateCapitalGainsTaxBreakdown(ws, comps, pcExpat, deCC, 0, 12, false, false); cgt.TotalTaxLocal != 0 {
		t.Fatal("zero gain CGT must be 0")
	}
	if cgt := EstimateCapitalGainsTaxBreakdown(ws, comps, pcExpat, deCC, 2_000_000, 12, false, true); !cgt.HostExempt || cgt.USResidualLocal <= 0 {
		t.Fatalf("expat exempt CGT with US CBT mismatch: %+v", cgt)
	}
	if cgt := EstimateCapitalGainsTaxBreakdown(ws, comps, pcExpat, aeCC, 2_000_000, 12, false, false); !cgt.HostExempt || cgt.USResidualLocal <= 0 {
		t.Fatalf("zero-PIT ARE CGT with US CBT mismatch: %+v", cgt)
	}
	if cgt := EstimateCapitalGainsTaxBreakdown(ws, comps, pcExpat, deCC, 2_000_000, 140, true, false); !cgt.HostExempt || cgt.HostTaxLocal != 0 {
		t.Fatalf("DEU property holding exempt CGT mismatch: %+v", cgt)
	}
	if cgt := EstimateCapitalGainsTaxBreakdown(ws, comps, pcExpat, deCC, 2_000_000, 72, false, false); !cgt.HostExempt || cgt.HostTaxLocal != 0 {
		t.Fatalf("DEU equity holding exempt CGT mismatch: %+v", cgt)
	}

	// hazards_env_v2150.go: WASH, PowerOutage, ActiveHistoricalWarFor, SafeMHCrisisMortalityEligible.
	if WASHWaterborneCMNNMult(CityComponent{}, false, LifestyleFrugal) != 1.0 ||
		WASHWaterborneCMNNMult(CityComponent{WASHSafeWaterPct: 40, WASHSanitationPct: 30}, true, LifestyleLuxury) <= 1.0 ||
		PowerOutageProductivityPenalty(CityComponent{PowerOutageMonthlyAvg: 12}, true) != 0 ||
		PowerOutageProductivityPenalty(CityComponent{PowerOutageMonthlyAvg: 12}, false) <= 0 {
		t.Fatal("WASH / PowerOutage mismatch")
	}
	if w, ok := ActiveHistoricalWarFor("UKR", 2024); !ok || w.ID != "rus_ukr_war" {
		t.Fatalf("ActiveHistoricalWarFor(UKR,2024) mismatch: %+v %v", w, ok)
	}
	if _, ok := ActiveHistoricalWarFor("CHE", 2024); ok {
		t.Fatal("CHE 2024 should not have active historical war")
	}
	depHC := HealthComponent{
		Chronics:              []ChronicCondition{{Kind: MHKindDepression, Stage: "uncontrolled"}},
		SocialIsolationMonths: 8,
	}
	depPC := PersonComponent{MHCrisisWarnings: 3, UntreatedSevereMHMonths: 8}
	if SafeMHCrisisMortalityEligible("classroom", 30, 95, depHC, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 16, 95, depHC, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 30, 80, depHC, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 30, 95, HealthComponent{TherapyActive: true}, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 30, 95, HealthComponent{}, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 30, 95, HealthComponent{Chronics: depHC.Chronics, SocialIsolationMonths: 2}, depPC) ||
		SafeMHCrisisMortalityEligible("standard", 30, 95, depHC, PersonComponent{MHCrisisWarnings: 1}) ||
		!SafeMHCrisisMortalityEligible("standard", 30, 95, depHC, depPC) {
		t.Fatal("SafeMHCrisisMortalityEligible gate mismatch")
	}

	// civil_lawsuits_v0213.go
	for _, k := range []string{CivilKindWrongfulTerm, CivilKindMalpractice, CivilKindLandlordTenant, CivilKindIPPatent, CivilKindDefamationNDA, "other"} {
		cl := CivilLawsuitBaseClaimUSD(k, 80_000, 1_500_000)
		if cl < 250_000 {
			t.Fatalf("CivilLawsuitBaseClaimUSD(%s) = %d", k, cl)
		}
		if ComputeCivilWinOdds(k, CivilRolePlaintiff, 1.5, 2, true, true, 60) <= 0 ||
			ComputeCivilWinOdds(k, CivilRoleDefendant, 1.0, 1, false, false, -20) <= 0 {
			t.Fatalf("ComputeCivilWinOdds(%s) invalid", k)
		}
	}
	if CivilLawsuitSettlementUSD(0) != 0 || CivilLawsuitSettlementUSD(10_000) != 100_000 || CivilLawsuitSettlementUSD(2_000_000) != 900_000 ||
		CivilLawsuitCourtCostUSD(0) != 30_000 || CivilLawsuitCourtCostUSD(10_000) != 30_000 || CivilLawsuitCourtCostUSD(1_000_000) != 120_000 ||
		CivilLawsuitCounselFeeUSD(1_000_000, true) != 0 || CivilLawsuitCounselFeeUSD(0, false) != 120_000 ||
		CivilLawsuitCounselFeeUSD(50_000_000, false) != 1_500_000 {
		t.Fatal("civil lawsuit fee/settlement helpers mismatch")
	}

	// justice_migration_v2190.go
	if WrongfulConvictionMonthlyHazard(35, true, true) <= WrongfulConvictionMonthlyHazard(90, false, false) ||
		OverstayDeportationMonthlyHazard("ARE", 50, true) <= OverstayDeportationMonthlyHazard("USA", 10, false) ||
		OverstayDeportationMonthlyHazard("DEU", 10, false) <= 0 ||
		ExonerationAppealOdds(80, true, 24) <= ExonerationAppealOdds(30, false, 0) ||
		StatutoryExonerationCompUSD(0, 60_000) <= 0 {
		t.Fatal("justice_migration_v2190 hazard/exoneration helpers mismatch")
	}
	if dep, yrs := ShouldTriggerCriminalDeportation(PersonComponent{}, "USA", "USA", OffenseClassFelViolent, 24); dep || yrs != 0 {
		t.Fatal("citizen must not be deported")
	}
	if dep, yrs := ShouldTriggerCriminalDeportation(PersonComponent{}, "BRA", "USA", OffenseClassFelViolent, 24); !dep || yrs != 10 {
		t.Fatalf("violent felony deportation mismatch: %v %d", dep, yrs)
	}
	if dep, yrs := ShouldTriggerCriminalDeportation(PersonComponent{}, "BRA", "USA", OffenseClassFelProperty, 3); dep || yrs != 0 {
		t.Fatal("short property felony < 6m must not deport")
	}
	if dep, yrs := ShouldTriggerCriminalDeportation(PersonComponent{}, "BRA", "USA", OffenseClassFelProperty, 12); !dep || yrs != 5 {
		t.Fatalf("property felony >= 6m deportation mismatch: %v %d", dep, yrs)
	}
	if dep, yrs := ShouldTriggerCriminalDeportation(PersonComponent{}, "BRA", "USA", OffenseClassMisdemeanor, 18); !dep || yrs != 5 {
		t.Fatalf("misdemeanor >= 12m deportation mismatch: %v %d", dep, yrs)
	}
	if dep, _ := ShouldTriggerCriminalDeportation(PersonComponent{}, "BRA", "USA", OffenseClassMisdemeanor, 6); dep {
		t.Fatal("misdemeanor < 12m must not deport")
	}
	if DeportationHardshipAppealOdds(60, true, 80) <= DeportationHardshipAppealOdds(0, false, 30) {
		t.Fatal("DeportationHardshipAppealOdds ordering failed")
	}
	for _, pair := range [][2]string{{"defense", ""}, {"healthcare", ""}, {"education", ""}, {"hospitality", ""}, {"construction", ""}, {"tech", ""}} {
		if WorkplaceHarassmentVariantForSector(pair[0], pair[1]) == "" {
			t.Fatalf("harassment variant empty for %v", pair)
		}
	}

	// conscription_v143.go
	var cs ConscriptionState
	AddDraftEvaderISO3(nil, "KOR")
	AddDraftEvaderISO3(&cs, "")
	AddDraftEvaderISO3(&cs, "kor")
	AddDraftEvaderISO3(&cs, "ISR")
	if !HasDraftEvasionWarrant(cs, "KOR", 25) || HasDraftEvasionWarrant(cs, "USA", 25) || HasDraftEvasionWarrant(cs, "", 25) {
		t.Fatal("HasDraftEvasionWarrant mismatch")
	}
	RemoveDraftEvaderISO3(nil, "KOR")
	RemoveDraftEvaderISO3(&cs, "KOR")
	RemoveDraftEvaderISO3(&cs, "ISR")
	if len(cs.EvaderISO3) != 0 {
		t.Fatal("RemoveDraftEvaderISO3 should clear slice")
	}
	if ConscriptionEvasionFineLocal(0, 1.5) <= 0 || ConscriptionEvasionSentenceMonths(0.1) != 3 || ConscriptionEvasionSentenceMonths(5.0) != 24 {
		t.Fatal("conscription evasion fine/sentence mismatch")
	}
	tags := map[string]bool{TagVeteranService: true}
	if VeteranInterviewBonus(nil, "USA", "military") != 0 ||
		VeteranInterviewBonus(tags, "USA", "military") != 0.10 ||
		VeteranInterviewBonus(tags, "USA", "public_safety") != 0.06 {
		t.Fatal("VeteranInterviewBonus mismatch")
	}

	// statelessness_v2150.go
	rng := kernel.NewRNG(4561, 1)
	if EffectiveBirthRegistrationProb(CountryBirthRegProfile{BirthRegistrationRate: 0}, SettlementPeriUrban) <= 0 ||
		EffectiveBirthRegistrationProb(CountryBirthRegProfile{BirthRegistrationRate: 0.8}, SettlementRural) >= 0.8 {
		t.Fatal("EffectiveBirthRegistrationProb mismatch")
	}
	for _, iso := range []string{"USA", "DEU", "ARE", "JPN", "LVA", "EST", "MMR", "KWT"} {
		for i := 0; i < 8; i++ {
			_ = ResolveNewbornCitizenship(iso, "asia", 15_000, SettlementRural, []string{"FRA"}, []string{"DEU"}, rng)
		}
	}
	if !BlocksPassportAndForeignTravel(PersonComponent{BirthUnregistered: true}) ||
		!BlocksPassportAndForeignTravel(PersonComponent{StatelessCohortID: "rohingya_myanmar"}) ||
		BlocksPassportAndForeignTravel(PersonComponent{StatelessCohortID: StatelessLatviaNonCitizen}) ||
		!BlocksStrictStateExam(PersonComponent{BirthUnregistered: true}, "USA") ||
		BlocksStrictStateExam(PersonComponent{}, "USA") {
		t.Fatal("BlocksPassportAndForeignTravel / BlocksStrictStateExam mismatch")
	}
	if BirthRegistrationFeeUSD("USA", "", true) != 0 || BirthRegistrationFeeUSD("USA", "", false) != 7_500 || BirthRegistrationFeeUSD("BRA", "", false) != 2_500 {
		t.Fatal("BirthRegistrationFeeUSD mismatch")
	}

	// military_v2170.go
	if OfficerBoardPromotionOdds(4, 80, 75, 50, InnateAttributes{Willpower: 14}, true) <= 0.12 ||
		!HasMilitaryAviatorATPLCredit(&MilitaryCareerState{AviationDutyMonths: MilitaryAviatorATPLMonths}) ||
		ComputeMilitaryPensionReplacement(100) != 0 || ComputeMilitaryPensionReplacement(360) != 0.50 ||
		MilitaryPensionMonthlyNominal(nil, 1.0, 1.0) != 0 ||
		MilitaryPensionMonthlyNominal(&MilitaryCareerState{PensionVested: true, PensionBaseMonthlyReal: 500_000, PensionReplacementPct: 0.45}, 1.1, 1.0) <= 0 ||
		MilitaryAcademyBuyoutLocal(0, 400_000) != 0 || MilitaryAcademyBuyoutLocal(100, 400_000) != 400_000*18 {
		t.Fatal("military_v2170 helpers mismatch")
	}
	if ls, st := LineOfDutySurvivorGratuityLocal(0, 0); ls != 0 || st != 0 {
		t.Fatal("zero salary/wage gratuity must be 0")
	}
	if ls, st := LineOfDutySurvivorGratuityLocal(300_000, 400_000); ls != 4_800_000 || st != 160_000 {
		t.Fatalf("LineOfDutySurvivorGratuityLocal = (%d,%d)", ls, st)
	}

	// remittances_v140.go
	if NormalizeHeritageLangPlan("bogus") != HeritagePlanHomeOnly {
		t.Fatal("NormalizeHeritageLangPlan default mismatch")
	}
	for _, pl := range AllHeritageLangPlans() {
		_, _, _, _, _ = HeritagePlanMonthlySpec(pl)
	}
	if fee, blk := ComputeRemittanceCorridorFeeBps("USA", "USA", "usd", "usd", 1, 1, 0, 0); fee != 0 || blk {
		t.Fatal("domestic remittance must be free")
	}
	if _, blk := ComputeRemittanceCorridorFeeBps("USA", "IRN", "usd", "irr", 1, 4, 0.90, 0); !blk {
		t.Fatal("tier-3 sanctions must block remittance")
	}
	if fee, _ := ComputeRemittanceCorridorFeeBps("DEU", "FRA", "eur", "eur", 1, 1, 0, 0); fee != 50 {
		t.Fatalf("SEPA fee = %d want 50", fee)
	}
	if fee, _ := ComputeRemittanceCorridorFeeBps("USA", "NGA", "usd", "ngn", 1, 4, 0.30, 0.10); fee != 1000 {
		t.Fatalf("frontier+sanctions fee = %d want 1000", fee)
	}
	for _, rel := range []string{kernel.RelSpouse, kernel.RelChild, kernel.RelParent, kernel.RelSibling, "unknown"} {
		for _, iso := range []string{"USA", "CAN", "SGP", "DEU", "BRA"} {
			_ = FamilyReunificationPolicyForISO(iso, rel, false)
			_ = FamilyReunificationPolicyForISO(iso, rel, true)
		}
	}
	if ComputeFamilyReunificationOdds(false, 0, 0, 2.5) <= ComputeFamilyReunificationOdds(true, 40, 0.5, 0.8) {
		t.Fatal("ComputeFamilyReunificationOdds monotonicity failed")
	}

	// ruleset.go, welfare.go, tuition_tiers.go, wealth_v0205.go
	if rs := ActiveRuleset(nil); rs == nil {
		t.Fatal("ActiveRuleset nil fallback nil")
	}
	if HighestEarnedUniTier([]EarnedDegree{{InstitutionTier: UniTier2NationalFlagship}, {InstitutionTier: UniTier1GlobalElite}}) != UniTier1GlobalElite ||
		HighestEarnedUniTier(nil) != "" {
		t.Fatal("HighestEarnedUniTier mismatch")
	}
	if r, _ := ComputeEffectiveTaxRateForCharity(nil, comps, PersonComponent{}); r != 0 {
		t.Fatal("nil ws charity tax rate must be 0")
	}
	if r, _ := ComputeEffectiveTaxRateForCharity(ws, comps, PersonComponent{TaxResidencyCountryID: 99999}); r != 0 {
		t.Fatal("missing tax country charity tax rate must be 0")
	}
	if r, tid := ComputeEffectiveTaxRateForCharity(ws, comps, PersonComponent{TaxResidencyCountryID: deEnt.ID}); r <= 0 || tid != 3 {
		t.Fatalf("DEU charity tax rate = (%f,%d)", r, tid)
	}
	if BumpCrisisAdaptation(0.2, 0) != 0.2 || BumpCrisisAdaptation(0.2, 0.3) != 0.5 {
		t.Fatal("BumpCrisisAdaptation mismatch")
	}
}

func TestV450ModernMarginTuitionRelAndCapTable(t *testing.T) {
	// tuition_tiers.go: EvaluateTuitionQuote across secondDegree, seats, tiers, non-bloc intl, Pell/need aid, UniTier* helpers.
	pUSA := CountryTuitionProfileFor("USA")
	pDEU := CountryTuitionProfileFor("DEU")
	pRUS := CountryTuitionProfileFor("RUS")
	for _, seat := range []SeatTrack{SeatPublicFree, SeatPublicStandard, SeatContract, SeatPrivateStandard, SeatElitePrivate} {
		for _, tier := range []InstitutionTier{UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced} {
			for _, cls := range []string{FamilyClassExtremePoverty, FamilyClassWorkingClass, FamilyClassMiddleClass, FamilyClassAffluent} {
				_ = EvaluateTuitionQuote(TuitionQuoteInput{
					Profile: pUSA, DegreeTier: DegreeBachelors, UniTier: tier, Seat: seat, FacTuitionMult: 1.2,
					EffectiveClass: cls, Edu: 75, MinEdu: 50, ScaledAnnualWageLocal: 6_000_000, FXRate: 1.0,
				})
				_ = EvaluateTuitionQuote(TuitionQuoteInput{
					Profile: pDEU, DegreeTier: DegreeVocational, UniTier: tier, Seat: seat,
					EffectiveClass: cls, HasSameOrHigherDegree: true, IsInternational: true, HasLocalLangB2: true,
					ScaledAnnualWageLocal: 4_800_000, FXRate: 0.90,
				})
				_ = EvaluateTuitionQuote(TuitionQuoteInput{
					Profile: pRUS, DegreeTier: DegreeBachelors, UniTier: tier, Seat: seat,
					EffectiveClass: cls, IsInternational: true, HasLocalLangB2: false,
					ScaledAnnualWageLocal: 1_800_000, FXRate: 90.0,
				})
			}
		}
	}
	// Pell vocational full/partial waiver + funded PhD waiver.
	if q := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: pUSA, DegreeTier: DegreeVocational, UniTier: UniTier3StandardRegional, Seat: SeatPublicStandard,
		EffectiveClass: FamilyClassExtremePoverty, ScaledAnnualWageLocal: 6_000_000, FXRate: 1.0,
	}); q.WaiverTag != "pell" {
		t.Fatalf("expected Pell waiver on US vocational poor student, got %+v", q)
	}
	if q := EvaluateTuitionQuote(TuitionQuoteInput{
		Profile: pUSA, DegreeTier: DegreeVocational, UniTier: UniTier3StandardRegional, Seat: SeatPublicStandard,
		EffectiveClass: FamilyClassWorkingClass, ScaledAnnualWageLocal: 6_000_000, FXRate: 1.0,
	}); q.WaiverTag != "pell" {
		t.Fatalf("expected Pell partial waiver on US vocational working-class student, got %+v", q)
	}
	for _, tier := range []InstitutionTier{UniTier1GlobalElite, UniTier2NationalFlagship, UniTier3StandardRegional, UniTier4OpenUnderresourced, ""} {
		_ = UniTierEduGainMult(tier)
		_, _ = UniTierGradBonuses(tier)
		earned := []EarnedDegree{{Tier: DegreeBachelors, InstitutionTier: tier, CountryISO3: "FRA"}}
		_ = UniTierHiringDelta(earned, 2)
		_ = UniTierHiringDelta(earned, 5)
		_ = UniTierHiringDeltaForWorkISO(earned, 2, "DEU")
		_ = UniTierHiringDeltaForWorkISO(earned, 2, "JPN")
		_ = UniTierStartingSalaryMult(earned, 2, 0)
		_ = UniTierStartingSalaryMult(earned, 2, 24)
		_ = UniTierStartingSalaryMult(earned, 2, 72)
		_ = UniTierPromotionDelta(earned)
		_ = UniTierResearchDelta(earned, UniTier1GlobalElite)
		_ = UniTierResearchDelta(earned, "")
	}
	if UniTierHiringDelta(nil, 2) != 0 || UniTierPromotionDelta(nil) != 0 || UniTierResearchDelta(nil, "") != 0 {
		t.Fatal("empty earned degree uni tier deltas must be 0")
	}

	// relationships_v121.go: disputes, finance mode, consent/relocate/infidelity odds, divorce share/fees, alimony.
	if NormalizeFinanceMode("bogus") != FinanceModeSeparate || SeparationStressLoad(StageSeparated) != 0.80 || SeparationStressLoad(StageMarried) != 0 {
		t.Fatal("finance mode / separation stress mismatch")
	}
	var disp []DisputeState
	disp = UpsertDispute(disp, DisputeState{ID: "d2", PartnerID: 20})
	disp = UpsertDispute(disp, DisputeState{ID: "d1", PartnerID: 10})
	disp = UpsertDispute(disp, DisputeState{ID: "d1b", PartnerID: 10})
	if !HasDisputeForPartner(disp, 10) || HasDisputeForPartner(disp, 99) {
		t.Fatal("HasDisputeForPartner mismatch")
	}
	if d, ok := GetDisputeForPartner(disp, 10); !ok || d.ID != "d1b" {
		t.Fatalf("GetDisputeForPartner = (%+v,%v)", d, ok)
	}
	if _, ok := GetDisputeForPartner(disp, 99); ok {
		t.Fatal("missing partner must return false")
	}
	disp = RemoveDispute(disp, 10)
	if len(disp) != 1 || disp[0].PartnerID != 20 {
		t.Fatal("RemoveDispute mismatch")
	}
	for _, act := range []string{DisputeActTalkItOut, DisputeActApologize, DisputeActUltimatum, "other"} {
		if ComputeDisputeResolutionOdds(act, 65, 30, 0.05, []string{TraitEmpathetic, TraitCalculating}, true).FinalOdds <= 0 {
			t.Fatalf("ComputeDisputeResolutionOdds(%s) invalid", act)
		}
	}
	if ComputePartnerSupportedConsentOdds(70, []string{TraitEmpathetic}, true).FinalOdds <=
		ComputePartnerSupportedConsentOdds(40, []string{TraitFrugal}, false).FinalOdds {
		t.Fatal("ComputePartnerSupportedConsentOdds ordering failed")
	}
	if ComputePartnerRelocateOdds(StageMarried, 80, 1.4, 1, []string{TraitLoyal}).FinalOdds <=
		ComputePartnerRelocateOdds(StageDating, 40, 0.7, 4, []string{TraitAmbitious}).FinalOdds {
		t.Fatal("ComputePartnerRelocateOdds ordering failed")
	}
	if ComputeMonthlyInfidelityHazard(20, 70, 80, 0, nil, 12) != 0 ||
		ComputeMonthlyInfidelityHazard(75, 25, 30, 6, []string{TraitRiskTaker}, 0) <=
			ComputeMonthlyInfidelityHazard(75, 25, 30, 6, []string{TraitLoyal}, 12) {
		t.Fatal("ComputeMonthlyInfidelityHazard mismatch")
	}
	if ComputeDivorceAssetShareFrac(MaritalLawProfile{MaritalProp: MaritalPropCommunity}, true, false) != 0.25 ||
		ComputeDivorceAssetShareFrac(MaritalLawProfile{MaritalProp: MaritalPropSeparation}, false, false) != 0.15 ||
		ComputeDivorceAssetShareFrac(MaritalLawProfile{MaritalProp: MaritalPropEquitable}, false, true) != 0.35 ||
		ComputeDivorceAssetShareFrac(MaritalLawProfile{MaritalProp: MaritalPropEquitable}, false, false) != 0.50 {
		t.Fatal("ComputeDivorceAssetShareFrac mismatch")
	}
	for _, mode := range []string{"amicable", "annulment", "contested"} {
		for tier := 0; tier <= 3; tier++ {
			if ComputeDivorceLegalFee(mode, 50_000_000, 100, tier) < 200 {
				t.Fatalf("divorce fee floor violated for %s tier %d", mode, tier)
			}
		}
	}
	if amt, dur := ComputeAlimonyMonthly(36, 1_000_000, 100_000, false); amt != 0 || dur != 0 {
		t.Fatal("short marriage < 60m must yield 0 alimony")
	}
	if amt, _ := ComputeAlimonyMonthly(120, 500_000, 400_000, false); amt != 0 {
		t.Fatal("narrow income gap must yield 0 alimony")
	}
	if amt, dur := ComputeAlimonyMonthly(240, 1_000_000, 200_000, true); amt <= 0 || dur != 60 {
		t.Fatalf("long marriage alimony = (%d,%d)", amt, dur)
	}

	// business_equity.go: NormalizeCapTable, ReassignCapTableFounder, FounderEquityBps, HasBoardSeat, HasActiveLockup, ActiveCofounderIDs, VestedEquityBps, ApplyDilution.
	NormalizeCapTable(nil, 1)
	fcLegacy := FirmComponent{InvestorID: 50, InvestorEquityBps: 9000, InvestorPrincipal: 1_000_000, InvestorLockUntil: 40}
	NormalizeCapTable(&fcLegacy, 10)
	if FounderEquityBps(fcLegacy, 10) != 2000 {
		t.Fatalf("legacy cap table clamp founder bps = %d want 2000", FounderEquityBps(fcLegacy, 10))
	}
	fcNoFounder := FirmComponent{CapTable: []EquityHolder{
		{HolderID: 50, Role: EquityRoleAngel, EquityBps: 12_000, Active: true, BoardSeat: true, LockupUntil: 50},
		{HolderID: 51, Role: EquityRoleCofounder, EquityBps: 500, Active: false},
	}}
	NormalizeCapTable(&fcNoFounder, 10)
	ReassignCapTableFounder(&fcNoFounder, 20)
	if !HasBoardSeat(fcNoFounder) {
		t.Fatal("expected board seat")
	}
	if locked, rem := HasActiveLockup(fcNoFounder, 20); !locked || rem != 30 {
		t.Fatalf("HasActiveLockup = (%v,%d)", locked, rem)
	}
	if VestedEquityBps(EquityHolder{Active: false, EquityBps: 1000}, 10) != 0 ||
		VestedEquityBps(EquityHolder{Active: true, Role: EquityRoleCofounder, EquityBps: 1000, VestTotalMonths: 48, VestCliffMonths: 12, VestStartTick: 10}, 15) != 0 ||
		VestedEquityBps(EquityHolder{Active: true, Role: EquityRoleCofounder, EquityBps: 1000, VestTotalMonths: 48, VestCliffMonths: 12, VestStartTick: 10}, 34) != 500 ||
		VestedEquityBps(EquityHolder{Active: true, Role: EquityRoleCofounder, EquityBps: 1000, VestTotalMonths: 48, VestStartTick: 10}, 100) != 1000 {
		t.Fatal("VestedEquityBps cliff/linear/full vesting mismatch")
	}
	fcDil := FirmComponent{}
	ApplyDilution(&fcDil, 10, EquityHolder{HolderID: 60, Role: EquityRoleCofounder, EquityBps: 2000})
	ApplyDilution(&fcDil, 10, EquityHolder{HolderID: 70, Role: EquityRoleVC, EquityBps: 2500, BoardSeat: true})
	if len(ActiveCofounderIDs(nil, fcDil)) != 1 || FounderEquityBps(fcDil, 10)+2500+1500 != 10_000 {
		t.Fatalf("ApplyDilution cap table mismatch: %+v", fcDil.CapTable)
	}
}

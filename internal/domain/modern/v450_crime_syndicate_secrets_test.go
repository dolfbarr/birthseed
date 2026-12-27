package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV450CrimeSyndicateAndSecrets(t *testing.T) {
	// crime.go: offense odds, trial odds across jurisdictions, sentencing, legal defense cost, parole, expungement, career/visa impact, archetype, prison wear, public expression, BuildLegalCase, interrupt builders.
	if len(AllOffenseDefs()) < 10 || len(AllPrisonRoutines()) != 6 || NormalizePrisonRoutine("bogus") != PrisonRoutineYardPT {
		t.Fatal("crime catalog / prison routine mismatch")
	}
	t1, _ := OffenseDefByID(OffenseBurglary)
	t2, _ := OffenseDefByID(OffenseSmugglingRun)
	t3, _ := OffenseDefByID(OffenseEmbezzlement)
	rkt, _ := OffenseDefByID(OffenseUndergroundRkt)
	if ComputeOffenseSuccessOdds(OffenseSuccessInput{Def: rkt}).FinalOdds != 1.0 {
		t.Fatal("toggle racket success odds must be 1.0")
	}
	if ComputeOffenseSuccessOdds(OffenseSuccessInput{Def: t1, Innate: InnateAttributes{Physique: 14, Luck: 14}, Stress: 75, GDPPerCapita: 50_000}).FinalOdds <= 0 ||
		ComputeOffenseSuccessOdds(OffenseSuccessInput{Def: t2, Innate: InnateAttributes{Charisma: 14, Intellect: 14}, UnderworldRep: 40, HasBizFront: true}).FinalOdds <= 0 ||
		ComputeOffenseSuccessOdds(OffenseSuccessInput{Def: t3, Innate: InnateAttributes{Intellect: 15}, Education: 80, CareerRung: 4, ComplianceRisk: 50}).FinalOdds <= 0 {
		t.Fatal("offense success odds invalid")
	}
	if ComputeOffenseDetectionOdds(OffenseDetectionInput{
		Def: rkt, Innate: InnateAttributes{Intellect: 14, Luck: 13}, ClearanceMult: 0, IllicitHeat: 40,
		ActiveConvictions: 2, StakeUSD: 15_000_000, HasBizFront: true, LegalDefenseTier: 2,
	}).FinalOdds <= 0 {
		t.Fatal("detection odds invalid")
	}
	// Trial odds across JPN, CHN, KOR, DEU, USA.
	pUSA := ComputeCriminalTrialOddsForISO("USA", 2, EvidenceWeak, 0, 50, 14, true).FinalOdds
	pJPN := ComputeCriminalTrialOddsForISO("JPN", 2, EvidenceStrong, 2, 50, 14, false).FinalOdds
	pCHN := ComputeCriminalTrialOddsForISO("CHN", 1, EvidenceModerate, 1, 20, 10, false).FinalOdds
	pKOR := ComputeCriminalTrialOddsForISO("KOR", 0, EvidenceModerate, 0, 20, 10, false).FinalOdds
	pDEU := ComputeCriminalTrialOddsForISO("DEU", 1, EvidenceModerate, 0, 20, 10, false).FinalOdds
	if pJPN >= pUSA || pCHN >= pUSA || pKOR <= 0 || pDEU <= 0 {
		t.Fatalf("trial odds ordering mismatch: USA=%f JPN=%f CHN=%f KOR=%f DEU=%f", pUSA, pJPN, pCHN, pKOR, pDEU)
	}
	// Sentencing & scaled defense cost.
	tm1, pm1 := ComputeSentencingMonths(OffenseClassMisdemeanor, 100_000, 1, 0, false)
	tm2, pm2 := ComputeSentencingMonths(OffenseClassFelViolent, 10_000_000, 2, 1.2, true)
	tm3, _ := ComputeSentencingMonths(OffenseClassFelOrganized, 50_000_000, 0, 1.0, false)
	tm4, _ := ComputeSentencingMonths(OffenseClassFelWhiteCol, 100_000_000, 0, 1.0, false)
	if tm1 <= 0 || pm1 < 6 || tm2 <= pm2 || tm3 <= 0 || tm4 <= 0 {
		t.Fatalf("sentencing invalid: %d/%d %d/%d %d %d", tm1, pm1, tm2, pm2, tm3, tm4)
	}
	if ScaledLegalDefenseCostUSD(1, &LegalCase{Class: OffenseClassFelProperty}) != 350_000 ||
		ScaledLegalDefenseCostUSD(1, &LegalCase{Class: OffenseClassFelOrganized}) != 1_000_000 ||
		ScaledLegalDefenseCostUSD(1, nil) != 2_500_000 ||
		ScaledLegalDefenseCostUSD(2, &LegalCase{Class: OffenseClassMisdemeanor}) != 2_000_000 ||
		ScaledLegalDefenseCostUSD(2, &LegalCase{Class: OffenseClassFelOrganized}) != 4_500_000 ||
		ScaledLegalDefenseCostUSD(2, nil) != 12_000_000 ||
		ScaledLegalDefenseCostUSD(0, nil) != 0 {
		t.Fatal("ScaledLegalDefenseCostUSD mismatch")
	}
	if ComputeParoleOdds(80, true, true, 1, 1, 0.2).FinalOdds <= 0 ||
		ComputeParoleOdds(30, false, false, 2, 2, 0).FinalOdds <= 0 {
		t.Fatal("ComputeParoleOdds invalid")
	}
	if ComputeExpungementOdds(ConvictionRecord{Class: OffenseClassFelViolent}, 2, -10, true, true, 3).FinalOdds <= 0 ||
		ComputeExpungementOdds(ConvictionRecord{Class: OffenseClassMisdemeanor}, 1, 50, false, false, 1).FinalOdds <= 0 {
		t.Fatal("ComputeExpungementOdds invalid")
	}
	// Career & visa criminal impact.
	recs := []ConvictionRecord{
		{Class: OffenseClassMisdemeanor, SentenceMonths: 12, ConvictedTick: 10},
		{Class: OffenseClassFelProperty, SentenceMonths: 24, ConvictedTick: 20, Expunged: true},
		{Class: OffenseClassFelViolent, SentenceMonths: 48, ConvictedTick: 30},
	}
	if blk, pen := EvaluateCriminalCareerImpactForTrack(recs[:1], "consumer", "consumer", 3, false); blk || pen != -0.25 {
		t.Fatalf("misdemeanor rung 3 impact = (%v,%f)", blk, pen)
	}
	if blk, _ := EvaluateCriminalCareerImpactForTrack([]ConvictionRecord{{Class: OffenseClassFelProperty}}, "science", "science", 3, true); !blk {
		t.Fatal("felony on science rung 3 must block")
	}
	if blk, pen := EvaluateCriminalCareerImpactForTrack([]ConvictionRecord{{Class: OffenseClassFelProperty}}, "consumer", "consumer", 2, true); blk || pen != -0.50 {
		t.Fatalf("felony with prisonEdu offset = (%v,%f) want (false,-0.50)", blk, pen)
	}
	if blk, pen := EvaluateCriminalVisaImpact(recs[:1], VisaCrimStrict, 100); blk || pen != -1.10 {
		t.Fatalf("strict misd >6m visa impact = (%v,%f)", blk, pen)
	}
	if blk, _ := EvaluateCriminalVisaImpact([]ConvictionRecord{{Class: OffenseClassFelProperty, ConvictedTick: 10, SentenceMonths: 12, Expunged: true}}, VisaCrimStrict, 50); !blk {
		t.Fatal("strict felony within 5y waiver must hard-block even if expunged")
	}
	if blk, pen := EvaluateCriminalVisaImpact([]ConvictionRecord{{Class: OffenseClassFelProperty, ConvictedTick: 10, SentenceMonths: 12, Expunged: true}}, VisaCrimStrict, 200); blk || pen != -0.90 {
		t.Fatalf("strict expunged felony past waiver = (%v,%f)", blk, pen)
	}
	if blk, pen := EvaluateCriminalVisaImpact(recs, VisaCrimLenient, 100); blk || pen != -0.60 {
		t.Fatalf("lenient violent felony = (%v,%f)", blk, pen)
	}
	if blk, pen := EvaluateCriminalVisaImpact([]ConvictionRecord{{Class: OffenseClassMisdemeanor}}, "", 100); blk || pen != -0.25 {
		t.Fatalf("default moderate misd = (%v,%f)", blk, pen)
	}
	if RegionalSyndicateArchetype("ZZZ", "latin_america") != "cartel" ||
		RegionalSyndicateArchetype("ZZZ", "east_asia") != "triad_yakuza" ||
		RegionalSyndicateArchetype("ITA", "europe") != "mafia_camorra" {
		t.Fatal("RegionalSyndicateArchetype fallback mismatch")
	}
	if PrisonDailyWear(80) != -0.25 || PrisonDailyWear(50) != -0.45 || PrisonDailyWear(20) != -0.80 {
		t.Fatal("PrisonDailyWear mismatch")
	}
	if !IsPublicExpressionExposed("IRN", "", BioSexMale, GenderMan, OrientHomo, false) ||
		IsPublicExpressionExposed("IRN", "", BioSexMale, GenderMan, OrientHomo, true) ||
		IsPublicExpressionExposed("USA", "", BioSexFemale, GenderNonBinary, OrientBi, false) ||
		IsPublicExpressionExposed("ZZZ", "", BioSexFemale, GenderWoman, OrientHomo, false) {
		t.Fatal("IsPublicExpressionExposed mismatch")
	}
	if FormatUSDDisplay(-123_456_700) != "-$1,234,567" {
		t.Fatalf("FormatUSDDisplay negative = %q", FormatUSDDisplay(-123_456_700))
	}
	rng := kernel.NewRNG(4531, 1)
	gov := CountryGovernanceProfile{SentencingMult: 1.0, EnforcementClearanceMult: 1.0}
	for _, cls := range []string{"", OffenseClassMisdemeanor, OffenseClassFelProperty, OffenseClassFelViolent, OffenseClassFelWhiteCol} {
		lc := BuildLegalCase(rng, 20, OffenseBurglary, cls, "usa", 1_000_000_000, 1, gov, true)
		if lc.BailUSD <= 0 || lc.TrialMonths <= 0 {
			t.Fatalf("BuildLegalCase(%s) invalid: %+v", cls, lc)
		}
		if intr := BuildArrestBookingInterrupt(20, lc); intr.StoryletID != StoryletCriminalArrestBooking {
			t.Fatal("BuildArrestBookingInterrupt mismatch")
		}
		if intr := BuildCriminalCourtInterrupt(20, lc, 0.35); intr.StoryletID != StoryletCriminalCourtHearing {
			t.Fatal("BuildCriminalCourtInterrupt mismatch")
		}
	}
	if intr := BuildPrisonParoleInterrupt(20, 12, 0.55); intr.StoryletID != StoryletPrisonParoleHearing {
		t.Fatal("BuildPrisonParoleInterrupt mismatch")
	}

	// syndicate.go: wash ratios, launder haircuts, racket/bribe helpers, odds, hazards, interrupts, costs.
	if len(AllCrewRoles()) != 4 || SectorWashRatio("legal") != 0.20 || SectorWashRatio("energy") != 0.15 || SectorWashRatio("other") != 0.10 {
		t.Fatal("syndicate sector wash ratios mismatch")
	}
	for _, sec := range []string{"consumer", "real_estate", "tech", "other"} {
		if h := LaunderHaircutRate(sec, "unknown_arch", 0.05); h < 0.06 || h > 0.30 {
			t.Fatalf("LaunderHaircutRate(%s) out of bounds: %f", sec, h)
		}
	}
	syn := SyndicateProfileComponent{
		Rank:    SyndRankCapo,
		Rackets: []ActiveRacket{{Active: true, FrontFirmID: 99}},
		Bribes:  []BribeHook{{Role: "police"}},
	}
	if ActiveSyndicateRacketCount(syn) != 1 || !IsFirmSyndicateFrontBound(syn, 99) || IsFirmSyndicateFrontBound(syn, 0) ||
		!HasActiveBribeRole(syn, "police") || HasActiveBribeRole(syn, "judge") ||
		SyndicateBandwidthCost(syn, LegalStatusIncarcerated) != 0 || SyndicateBandwidthCost(syn, LegalStatusClean) <= 0 {
		t.Fatal("syndicate profile helpers mismatch")
	}
	if CaseStageForEvidence(92, 0, false) != CaseStageGrandJury ||
		CaseStageForEvidence(50, 0, false) != CaseStageWiretapWarrant ||
		CaseStageForEvidence(0, 0, true) != CaseStagePreliminary ||
		CaseStageForEvidence(0, 0, false) != CaseStageNone {
		t.Fatal("CaseStageForEvidence mismatch")
	}
	if ComputeJoinSyndicateOdds(JoinSyndicateInput{UnderworldRep: 50, Innate: InnateAttributes{Charisma: 14}, HasPrisonSponsor: true, RuleOfLaw: 85, HeatSuspicion: 50}).FinalOdds <= 0 ||
		ComputePromoteSyndicateOdds(PromoteSyndicateInput{BossTrust: 80, UnderworldRep: 60, Innate: InnateAttributes{Intellect: 13, Charisma: 13}, WiretapEvidence: 50}).FinalOdds <= 0 ||
		ComputeTurfEnforceOdds(TurfEnforceInput{Innate: InnateAttributes{Physique: 14, Willpower: 13}, CrewCount: 4, CrewLoyalty: 75, RegionalViolenceMult: 1.2}).FinalOdds <= 0 ||
		ComputeBribeOfficialOdds(BribeOfficialInput{BriberyEfficacyMult: 0, Innate: InnateAttributes{Charisma: 14}, RetainerRatio: 0.5, CaseActive: true}).FinalOdds <= 0 ||
		ComputeRICOTrialAcquittalOdds(RICOTrialInput{LegalDefenseTier: 1, PredicateCount: 3, InformantTestifying: true, HasProsecutorBribe: true, RuleOfLaw: 40}).FinalOdds <= 0 ||
		ComputeRICOTrialAcquittalOdds(RICOTrialInput{LegalDefenseTier: 2, PredicateCount: 1, HasProsecutorBribe: true, RuleOfLaw: 70}).FinalOdds <= 0 {
		t.Fatal("syndicate odds helpers invalid")
	}
	if ComputeRICOSentenceMonths(SyndRankBoss, 5, 0, nil) < 36 ||
		ComputeTurfConflictHazard(0, 1.0, false) != 0 ||
		ComputeTurfConflictHazard(2, 0, true) <= 0 ||
		ComputeInformantFlipHazard(70, 30, 80, true) <= 0 ||
		ComputeBribeStingHazard(75, 40, "police") <= 0 ||
		ComputeFrontGMLeakHazard(false, true, 50) != 0 ||
		ComputeFrontGMLeakHazard(true, true, 80) <= 0 {
		t.Fatal("syndicate hazard helpers invalid")
	}
	if BuildTurfConflictInterrupt(10, "$1,000", 0.55).StoryletID != StoryletSyndicateTurfConflict ||
		BuildInformantSuspicionInterrupt(10, "Alex").StoryletID != StoryletSyndicateInformant ||
		BuildInformantSuspicionInterruptEntity(10, 42, "Alex", "Алекс").StoryletID != StoryletSyndicateInformant ||
		BuildInformantSuspicionInterruptEntity(10, 0, "Alex", "Алекс").StoryletID != StoryletSyndicateInformant ||
		BuildInformantSuspicionInterruptEntity(10, 0, "Alex", "Alex").StoryletID != StoryletSyndicateInformant ||
		BuildInternalAuditInterrupt(10, "$2,000").StoryletID != StoryletSyndicateInternalAudit ||
		BuildRICOIndictmentInterrupt(10, LegalCase{BailUSD: 500_000, TrialMonths: 96, PleaMonths: 48}, 0.15).StoryletID != StoryletRICOIndictment ||
		BuildWitnessProtectionInterrupt(10, "Boise").StoryletID != StoryletWitnessProtectionOffer ||
		BuildWitnessProtectionInterruptForCity(10, 77, "Boise").StoryletID != StoryletWitnessProtectionOffer ||
		BuildInheritSyndicateInterrupt(10, "cartel").StoryletID != StoryletInheritSyndicate ||
		BuildWITSECRetaliationInterrupt(10).StoryletID != StoryletWITSECRetaliation {
		t.Fatal("syndicate interrupt builders mismatch")
	}
	if SyndicateTurfBribeCostLocal(200_000, 0) < 100_000 || SyndicateAuditBuyoutCostLocal(200_000, 0) < 150_000 {
		t.Fatal("syndicate cost helpers mismatch")
	}

	// secrets.go: FindSecretsStore, UpsertSecret eviction, IntelKnowledge, MutualKompromat, BandwidthCost, ExposureRiskBand, odds, EmitSecretExposure, ExtractSecretID, interrupt builders.
	comps := kernel.NewComponentRegistry()
	_ = RegisterAll(comps)
	ws := kernel.NewWorldState(4532, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
	if _, _, ok := FindSecretsStore(nil, comps); ok {
		t.Fatal("nil ws should not find secrets store")
	}
	if _, _, ok := FindSecretsStore(ws, comps); ok {
		t.Fatal("empty ws should not find secrets store")
	}
	poolEnt, sc := FindOrCreateSecretsStore(ws, comps)
	if poolEnt == nil {
		t.Fatal("FindOrCreateSecretsStore failed")
	}
	// Fill MaxActiveSecrets to trigger eviction path and rejection of lower-severity secret.
	for i := 0; i < MaxActiveSecrets; i++ {
		UpsertSecret(&sc, SecretRecord{
			SubjectID: kernel.EntityID(100 + i), Kind: SecretKindHiddenAffair,
			Severity: 20 + float64(i%50), EvidenceStrength: 40, CreatedTick: 5,
		})
	}
	if low := UpsertSecret(&sc, SecretRecord{SubjectID: 999, Kind: SecretKindHiddenAffair, Severity: 5}); low != nil {
		t.Fatal("secret with severity below min active should not evict")
	}
	high := UpsertSecret(&sc, SecretRecord{
		SubjectID: 777, Kind: SecretKindAccountingFraud, Severity: 95, EvidenceStrength: 85,
		IllicitAmountUSD: 5_000_000, CountryISO3: "USA", HolderIDs: []kernel.EntityID{888}, WitnessIDs: []kernel.EntityID{901},
		CreatedTick: 10, LeverageDemandActive: true, NDAContractID: 55, NDAExpiresTick: 50,
	})
	if high == nil || high.StatuteExpiryTick != 82 {
		t.Fatalf("high severity eviction/upsert failed: %+v", high)
	}
	// Merge update path for existing active secret.
	UpsertSecret(&sc, SecretRecord{
		SubjectID: 777, Kind: SecretKindAccountingFraud, Severity: 98, EvidenceStrength: 90,
		IllicitAmountUSD: 9_000_000, HolderIDs: []kernel.EntityID{889}, WitnessIDs: []kernel.EntityID{902},
	})
	SetIntelKnowledge(&sc, IntelKnowledgeRecord{ViewerID: 888, SecretID: high.ID, Tier: IntelSuspected, Confidence: 0.4, SourceChannel: "rumor"})
	SetIntelKnowledge(&sc, IntelKnowledgeRecord{ViewerID: 888, SecretID: high.ID, Tier: IntelConfirmed, Confidence: 0.9, SourceChannel: "pi"})
	if tier, conf := GetIntelTier(sc, 888, high.ID); tier != IntelConfirmed || conf != 0.9 {
		t.Fatalf("GetIntelTier = (%d,%f)", tier, conf)
	}
	if !HasMutualKompromat(sc, 888, 777) || HasMutualKompromat(sc, 0, 777) {
		t.Fatal("HasMutualKompromat mismatch")
	}
	sc.CounterIntelActorID = 777
	sc.CounterIntelUntilTick = 40
	sc.ActiveOps = []CovertOpRecord{{OperatorID: 777, BandwidthCost: 6}}
	_ = kernel.SetComponent(poolEnt, comps, CompSecrets, sc)
	if SecretsBandwidthCost(ws, comps, 777, LegalStatusIncarcerated) != 0 ||
		SecretsBandwidthCost(ws, comps, 777, LegalStatusClean) != 8 {
		t.Fatalf("SecretsBandwidthCost = %d want 8", SecretsBandwidthCost(ws, comps, 777, LegalStatusClean))
	}
	if ComputeExposureRiskBand(sc, 777, 15) == ExposureBandQuiet || ComputeExposureRiskBand(sc, 12345, 15) != ExposureBandQuiet {
		t.Fatal("ComputeExposureRiskBand mismatch")
	}
	// Trigger whispers/heat/imminent thresholds cleanly.
	for _, tc := range []struct {
		sev, ev float64
		want    string
	}{
		{10, 10, ExposureBandQuiet},
		{35, 35, ExposureBandWhispers},
		{60, 60, ExposureBandHeat},
		{90, 90, ExposureBandImminent},
	} {
		tmp := SecretsStoreComponent{Secrets: []SecretRecord{{SubjectID: 1, Severity: tc.sev, EvidenceStrength: tc.ev}}}
		if got := ComputeExposureRiskBand(tmp, 1, 1); got != tc.want {
			t.Fatalf("ExposureRiskBand(%v,%v) = %q want %q", tc.sev, tc.ev, got, tc.want)
		}
	}
	if s, d := ComputePIOdds(2, true, 14, 12, true, 90, true); s <= 0 || d <= 0 {
		t.Fatal("ComputePIOdds invalid")
	}
	if s, d := ComputeCorpEspionageOdds(14, 75, true, 70, true); s <= 0 || d <= 0 {
		t.Fatal("ComputeCorpEspionageOdds invalid")
	}
	for _, trk := range []string{CivicTrackCPARM, CivicTrackMDP, CivicTrackOPB} {
		if pub, burn := ComputePressLeakOdds(trk, 70, 70, 14, true); pub <= 0 || burn <= 0 {
			t.Fatalf("ComputePressLeakOdds(%s) invalid", trk)
		}
		if pub, burn := ComputePressLeakOdds(trk, 70, 70, 14, false); pub <= 0 || burn != 0 {
			t.Fatalf("non-anon press leak burn must be 0")
		}
		_ = PressFreedomLogOdds(trk)
	}
	_ = PressFreedomLogOdds("other")
	if c, bf := ComputeBlackmailOdds(70, 70, true, false, 1.5); c <= 0 || bf <= 0 {
		t.Fatal("ComputeBlackmailOdds cautious invalid")
	}
	if c, _ := ComputeBlackmailOdds(40, 40, false, true, 3.0); c <= 0 {
		t.Fatal("ComputeBlackmailOdds riskTaker invalid")
	}
	if ComputeNDAAcceptOdds(14, 2, true) <= ComputeNDAAcceptOdds(8, 0, false) ||
		ComputeShredOdds(0, 14, 50) <= ComputeShredOdds(3, 8, 90) ||
		NDAAnchorUSD(80) <= NDAAnchorUSD(20) {
		t.Fatal("NDA / shred odds monotonicity failed")
	}
	ws.Clock.Tick = 12
	bus := kernel.NewEventBus()
	tctx := &kernel.TickContext{State: ws, Bus: bus}
	if EmitSecretExposure(nil, high, ExposureChannelPress, false, 888) {
		t.Fatal("nil ctx must return false")
	}
	if !EmitSecretExposure(tctx, high, ExposureChannelPress, true, 888) || EmitSecretExposure(tctx, high, ExposureChannelPress, true, 888) {
		t.Fatal("EmitSecretExposure must succeed once and be idempotent")
	}
	if ExtractSecretIDFromInterruptID("secret_press_inquiry|sec_000001|10") != "sec_000001" ||
		ExtractSecretIDFromInterruptID("malformed") != "" {
		t.Fatal("ExtractSecretIDFromInterruptID mismatch")
	}
	if BuildBlackmailDemandInterrupt(10, *high, 888, 500_000, "usd").StoryletID != StoryletBlackmailDemand ||
		BuildWhistleblowerWarningInterrupt(10, *high, 901, 200_000, "usd").StoryletID != StoryletWhistleblowerWarning ||
		BuildPressInquiryInterrupt(10, *high, 300_000, "usd").StoryletID != StoryletPressInquiry ||
		BuildNDABreachInterrupt(10, *high, 901, 100_000, "usd").StoryletID != StoryletNDABreachNotice ||
		BuildCorpInsiderApproachInterrupt(10, 55, 100_000, "usd").StoryletID != StoryletCorporateInsiderApproach ||
		BuildDeadMansSwitchInterrupt(10, *high, 888, 100_000, "usd").StoryletID != StoryletDeadMansSwitch {
		t.Fatal("secret interrupt builders mismatch")
	}
	if SecretCategoryForKind("unknown_kind") != SecretCatPersonal || !IsValidSecretKind(SecretKindBribery) || IsValidSecretKind("fake") {
		t.Fatal("secret kind helpers mismatch")
	}
	if len(RemoveEntityID(AddUniqueEntityID([]kernel.EntityID{1, 3}, 2), 2)) != 2 {
		t.Fatal("AddUniqueEntityID / RemoveEntityID mismatch")
	}
	if FindSecretByID(&sc, high.ID) == nil || FindSecretByID(&sc, "missing") != nil {
		t.Fatal("FindSecretByID mismatch")
	}
}

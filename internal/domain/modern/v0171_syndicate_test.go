package modern_test

import (
	"encoding/json"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestSyndicateCatalogsGovernanceAndHelpers(t *testing.T) {
	t.Parallel()

	// Governance multipliers follow §2.1 bounds cleanly across clean & corrupt states.
	if eff := modern.BriberyEfficacyMult(84); eff < 0.45 || eff > 0.60 {
		t.Fatalf("SGP BriberyEfficacyMult = %.2f, want ~0.53", eff)
	}
	if eff := modern.BriberyEfficacyMult(22); eff < 1.15 || eff > 1.25 {
		t.Fatalf("RUS BriberyEfficacyMult = %.2f, want ~1.21", eff)
	}
	if risk := modern.BribeDetectionRisk(98); risk < 0.25 || risk > 0.28 {
		t.Fatalf("SGP BribeDetectionRisk = %.3f, want ~0.275", risk)
	}
	if pq := modern.ProsecutionQualityMult(90); pq <= 1.0 {
		t.Fatalf("expected high RuleOfLaw ProsecutionQualityMult > 1.0, got %.2f", pq)
	}
	if wg := modern.WiretapGrowthMult(90); wg <= 1.0 {
		t.Fatalf("expected high RuleOfLaw WiretapGrowthMult > 1.0, got %.2f", wg)
	}

	// All 6 archetypes & 5 rackets & 4 bribe roles & 4 crew roles resolve cleanly.
	archs := modern.AllSyndicateArchetypes()
	if len(archs) != 6 {
		t.Fatalf("expected 6 archetypes, got %d", len(archs))
	}
	for _, a := range archs {
		got, ok := modern.SyndicateArchetypeByID(a.ID)
		if !ok || got.ViolenceMult <= 0 || got.LaunderFeeRate <= 0 {
			t.Fatalf("invalid archetype lookup %+v", got)
		}
	}
	if _, ok := modern.SyndicateArchetypeByID("missing"); ok {
		t.Fatal("expected false for unknown archetype")
	}

	rackets := modern.AllSyndicateRackets()
	if len(rackets) != 5 {
		t.Fatalf("expected 5 rackets, got %d", len(rackets))
	}
	for _, r := range rackets {
		got, ok := modern.SyndicateRacketByID(r.ID)
		if !ok || got.MinWageMult <= 0 || len(got.AllowedSectors) == 0 || !got.AllowsSector(got.AllowedSectors[0]) {
			t.Fatalf("invalid racket %+v", got)
		}
		if got.AllowsSector("unknown_sector") {
			t.Fatalf("expected unknown_sector rejected for %s", r.ID)
		}
	}
	if _, ok := modern.SyndicateRacketByID("missing"); ok {
		t.Fatal("expected false for unknown racket")
	}

	roles := modern.AllBribeRoles()
	if len(roles) != 4 || len(modern.AllCrewRoles()) != 4 {
		t.Fatalf("expected 4 bribe and 4 crew roles")
	}
	for _, b := range roles {
		if _, ok := modern.BribeRoleByID(b.ID); !ok {
			t.Fatalf("BribeRoleByID(%s) missing", b.ID)
		}
	}
	if _, ok := modern.BribeRoleByID("missing"); ok {
		t.Fatal("expected false for unknown bribe role")
	}

	// Ranks, BW & CaseStage checks.
	if spec := modern.GetSyndicateRankSpec(modern.SyndRankBoss); spec.CrewCap != 12 || spec.BandwidthCost != 42 || spec.TributeRate != 0 {
		t.Fatalf("unexpected boss spec: %+v", spec)
	}
	if spec := modern.GetSyndicateRankSpec(99); spec.Rank != modern.SyndRankNone {
		t.Fatalf("expected fallback rank 0, got %+v", spec)
	}
	if got := modern.SectorWashRatio("retail"); got != 0.45 {
		t.Fatalf("retail SectorWashRatio = %.2f, want 0.45", got)
	}
	if got := modern.SectorWashRatio("consumer"); got != 0.45 {
		t.Fatalf("consumer SectorWashRatio = %.2f, want 0.45", got)
	}
	if got := modern.SectorWashRatio("real_estate"); got != 0.35 {
		t.Fatalf("real_estate SectorWashRatio = %.2f, want 0.35", got)
	}
	if got := modern.SectorWashRatio("energy"); got != 0.15 {
		t.Fatalf("energy SectorWashRatio = %.2f, want 0.15", got)
	}
	if got := modern.SectorWashRatio("other"); got != 0.10 {
		t.Fatalf("default SectorWashRatio = %.2f, want 0.10", got)
	}
	if fee := modern.LaunderHaircutRate("consumer", modern.SyndicateCyber, 0.15); fee < 0.10 || fee > 0.25 {
		t.Fatalf("unexpected LaunderHaircutRate = %.2f", fee)
	}

	syn := modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateMafiaCamorra,
		Rank:      modern.SyndRankCapo,
		Rackets: []modern.ActiveRacket{
			{RacketID: modern.RacketProtectionExtortion, FrontFirmID: 11, Active: true},
			{RacketID: modern.RacketBidRiggingWaste, FrontFirmID: 12, Active: false},
		},
		Bribes: []modern.BribeHook{{Role: modern.BribePoliceChief}},
	}
	if modern.ActiveSyndicateRacketCount(syn) != 1 || !modern.IsFirmSyndicateFrontBound(syn, 11) || modern.IsFirmSyndicateFrontBound(syn, 12) {
		t.Fatalf("unexpected active racket helpers on %+v", syn)
	}
	if !modern.HasActiveBribeRole(syn, modern.BribePoliceChief) || modern.HasActiveBribeRole(syn, modern.BribeCustomsPort) {
		t.Fatal("HasActiveBribeRole mismatch")
	}
	if bw := modern.SyndicateBandwidthCost(syn, modern.LegalStatusClean); bw != 26 {
		t.Fatalf("Capo BW = %d, want 26", bw)
	}
	if bw := modern.SyndicateBandwidthCost(syn, modern.LegalStatusIncarcerated); bw != 0 {
		t.Fatalf("incarcerated BW should be 0, got %d", bw)
	}
	if st := modern.CaseStageForEvidence(80, 2, false); st != modern.CaseStageGrandJury {
		t.Fatalf("CaseStage = %q, want grand_jury", st)
	}
	if st := modern.CaseStageForEvidence(50, 1, false); st != modern.CaseStageWiretapWarrant {
		t.Fatalf("CaseStage = %q, want wiretap_warrant", st)
	}
	if st := modern.CaseStageForEvidence(20, 0, false); st != modern.CaseStagePreliminary {
		t.Fatalf("CaseStage = %q, want preliminary", st)
	}
	if st := modern.CaseStageForEvidence(5, 0, false); st != modern.CaseStageNone {
		t.Fatalf("CaseStage = %q, want none", st)
	}
}

func TestSyndicateOddsHazardsInterruptsGraphAndCodec(t *testing.T) {
	t.Parallel()

	inn := modern.InnateAttributes{Physique: 14, Intellect: 14, Charisma: 14, Willpower: 14, Luck: 12}

	joinSponsored := modern.ComputeJoinSyndicateOdds(modern.JoinSyndicateInput{
		UnderworldRep: 50, Innate: inn, HasPrisonSponsor: true, RuleOfLaw: 40, HeatSuspicion: 10,
	})
	joinHard := modern.ComputeJoinSyndicateOdds(modern.JoinSyndicateInput{
		UnderworldRep: 20, Innate: modern.InnateAttributes{}, HasPrisonSponsor: false, RuleOfLaw: 90, HeatSuspicion: 60,
	})
	if joinSponsored.FinalOdds <= joinHard.FinalOdds {
		t.Fatalf("sponsored join (%.2f) should exceed penalized join (%.2f)", joinSponsored.FinalOdds, joinHard.FinalOdds)
	}

	promo := modern.ComputePromoteSyndicateOdds(modern.PromoteSyndicateInput{
		BossTrust: 80, UnderworldRep: 70, Innate: inn, WiretapEvidence: 10,
	})
	if promo.FinalOdds <= 0.55 || promo.FinalOdds > 0.92 {
		t.Fatalf("promote odds out of expected high range: %.2f", promo.FinalOdds)
	}

	turf := modern.ComputeTurfEnforceOdds(modern.TurfEnforceInput{
		Innate: inn, CrewCount: 5, CrewLoyalty: 80, RegionalViolenceMult: 1.0,
	})
	if turf.FinalOdds < 0.50 || turf.FinalOdds > 0.90 {
		t.Fatalf("turf enforce odds unexpected: %.2f", turf.FinalOdds)
	}

	bribe := modern.ComputeBribeOfficialOdds(modern.BribeOfficialInput{
		BriberyEfficacyMult: 1.25, Innate: inn, RetainerRatio: 3.0, CaseActive: false,
	})
	if bribe.FinalOdds <= 0.58 || bribe.FinalOdds > 0.92 {
		t.Fatalf("bribe odds unexpected: %.2f", bribe.FinalOdds)
	}

	// RICO trial conviction risk matches 75%-92% benchmark when informant + predicates align.
	ricoWeakDefense := modern.ComputeRICOTrialAcquittalOdds(modern.RICOTrialInput{
		LegalDefenseTier: 0, PredicateCount: 3, InformantTestifying: true, RuleOfLaw: 80,
	})
	if ricoWeakDefense.FinalOdds > 0.12 {
		t.Fatalf("expected weak RICO defense acquittal <= 12%%, got %.2f", ricoWeakDefense.FinalOdds)
	}
	ricoBribed := modern.ComputeRICOTrialAcquittalOdds(modern.RICOTrialInput{
		LegalDefenseTier: 2, PredicateCount: 1, HasProsecutorBribe: true, RuleOfLaw: 35,
	})
	if ricoBribed.FinalOdds <= ricoWeakDefense.FinalOdds {
		t.Fatal("expected bribed defense to raise acquittal odds")
	}

	rng := kernel.NewRNG(171, 2)
	if term := modern.ComputeRICOSentenceMonths(modern.SyndRankCapo, 3, 1.60, rng); term < 60 || term > 240 {
		t.Fatalf("ComputeRICOSentenceMonths = %d out of bounds", term)
	}

	// AnnualToTickHazard checks.
	if h := modern.ComputeTurfConflictHazard(2, 2.20, false); h <= modern.ComputeTurfConflictHazard(2, 0.45, true) {
		t.Fatal("expected high-violence unbribed turf hazard > low-violence bribed hazard")
	}
	if h := modern.ComputeInformantFlipHazard(70, 25, 80, true); h <= modern.ComputeInformantFlipHazard(10, 90, 30, false) {
		t.Fatal("expected panicked wiretapped arrested crew informant hazard higher")
	}
	if h := modern.ComputeBribeStingHazard(90, 50, modern.BribeProsecutorJudge); h <= modern.ComputeBribeStingHazard(20, 0, modern.BribeCustomsPort) {
		t.Fatal("expected high-RuleOfLaw wiretapped judicial bribe sting > low RoL customs")
	}
	if h := modern.ComputeFrontGMLeakHazard(true, true, 40); h <= modern.ComputeFrontGMLeakHazard(true, true, 90) || modern.ComputeFrontGMLeakHazard(false, true, 40) != 0 {
		t.Fatal("ComputeFrontGMLeakHazard invariant mismatch")
	}

	// All 7 interrupt builders produce populated TextRefs and >=2 choices.
	lc := modern.LegalCase{BailUSD: 25_000_000, PleaMonths: 40, TrialMonths: 90}
	intrs := []kernel.PendingInterrupt{
		modern.BuildTurfConflictInterrupt(10, "$12,000", 0.65),
		modern.BuildInformantSuspicionInterrupt(11, "Marco V."),
		modern.BuildInternalAuditInterrupt(12, "$15,000"),
		modern.BuildRICOIndictmentInterrupt(13, lc, 0.14),
		modern.BuildWitnessProtectionInterrupt(14, "Austin"),
		modern.BuildInheritSyndicateInterrupt(15, modern.SyndicateCartel),
		modern.BuildWITSECRetaliationInterrupt(16),
	}
	for _, intr := range intrs {
		if intr.Title.Key == "" || intr.Body.Key == "" || len(intr.Choices) < 2 {
			t.Fatalf("malformed interrupt: %+v", intr)
		}
	}

	// RelCorruptOfficial graph helpers & CompSyndicate codec round-trip.
	ws := kernel.NewWorldState(17101, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	official := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	rel := kernel.Relation{From: actor.ID, To: official.ID, Kind: kernel.RelCorruptOfficial, Tags: []string{"role:police_chief"}}
	ws.Graph.Add(rel)
	if n := modern.CountCorruptOfficials(ws, actor.ID); n != 1 {
		t.Fatalf("CountCorruptOfficials = %d, want 1", n)
	}
	if modern.CircleForRelation(&rel) != modern.CircleUseful || modern.ClassifyContactCategory(&rel, true) != modern.ContactCatUsefulHobby {
		t.Fatal("RelCorruptOfficial should map to CircleUseful / ContactCatUsefulHobby")
	}
	if n := modern.CountNonFamilyLivingContacts(ws, actor.ID); n != 1 {
		t.Fatalf("CountNonFamilyLivingContacts = %d, want 1", n)
	}

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	src := modern.SyndicateProfileComponent{
		Archetype: modern.SyndicateBratva, Rank: modern.SyndRankCapo, BossTrust: 78,
		Crew:                []modern.CrewMemberRecord{{ID: "c1", NameEN: "Viktor", NameRU: "Виктор", Role: modern.CrewRoleEnforcer, Loyalty: 80, Competence: 1.1}},
		Bribes:              []modern.BribeHook{{Role: modern.BribePoliceChief, MonthlyRetainer: 500_000, Currency: "usd"}},
		InWitnessProtection: false,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSyndicate, src)
	raw, err := json.Marshal(ws)
	if err != nil {
		t.Fatalf("marshal WorldState: %v", err)
	}
	var dec kernel.WorldState
	if err := json.Unmarshal(raw, &dec); err != nil {
		t.Fatalf("unmarshal WorldState: %v", err)
	}
	got, ok, err := kernel.GetComponent[modern.SyndicateProfileComponent](dec.Entities.Get(actor.ID), reg, modern.CompSyndicate)
	if err != nil || !ok || got.Archetype != modern.SyndicateBratva || len(got.Crew) != 1 || len(got.Bribes) != 1 {
		t.Fatalf("CompSyndicate round-trip failed: ok=%v err=%v got=%+v", ok, err, got)
	}
}

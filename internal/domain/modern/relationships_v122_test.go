package modern

import (
	"math"
	"math/rand/v2"
	"testing"

	"worldline/internal/kernel"
)

func TestContraceptionCalibrationAndPregnancyConcurrencyLock(t *testing.T) {
	t.Parallel()

	female := PersonComponent{AgeYears: 25, BiologicalSex: BioSexFemale}
	male := PersonComponent{AgeYears: 27, BiologicalSex: BioSexMale}

	if ok, _ := CanConceive(female, male, true, true, 10); !ok {
		t.Fatal("expected fertile adult M+F pair to be eligible to conceive")
	}
	if ok, reason := CanConceive(male, female, true, true, 10); ok || reason != "biological_sex" {
		t.Fatalf("expected biological_sex block when gest is male, got ok=%v reason=%s", ok, reason)
	}
	femalePreg := female
	femalePreg.PregnancyMonthsLeft = 5
	if ok, reason := CanConceive(femalePreg, male, true, true, 10); ok || reason != "already_pregnant" {
		t.Fatalf("expected max-1 pregnancy concurrency lock, got ok=%v reason=%s", ok, reason)
	}
	femalePost := female
	femalePost.PostpartumCooldownUntilTick = 13
	if ok, reason := CanConceive(femalePost, male, true, true, 11); ok || reason != "postpartum_cooldown" {
		t.Fatalf("expected 3m postpartum cooldown lock, got ok=%v reason=%s", ok, reason)
	}
	femaleOld := female
	femaleOld.AgeYears = 49
	if ok, reason := CanConceive(femaleOld, male, true, true, 10); ok || reason != "age_limit" {
		t.Fatalf("expected >=49 age limit lock, got ok=%v reason=%s", ok, reason)
	}

	// Verify N=5000 Monte Carlo single-encounter conception bands cleanly match Wilcox/Trussell calibration.
	rng := rand.New(rand.NewPCG(12201, 991))
	const N = 5000
	counts := map[string]int{ContraceptionNone: 0, ContraceptionBarrierPill: 0, ContraceptionLARC: 0}
	for _, stance := range []string{ContraceptionNone, ContraceptionBarrierPill, ContraceptionLARC} {
		p := CasualEncounterConceptionProb(25, stance, 90, 15)
		for i := 0; i < N; i++ {
			if rng.Float64() < p {
				counts[stance]++
			}
		}
	}
	rateNone := float64(counts[ContraceptionNone]) / N
	rateBar := float64(counts[ContraceptionBarrierPill]) / N
	rateLARC := float64(counts[ContraceptionLARC]) / N
	if rateNone < 0.025 || rateNone > 0.048 {
		t.Fatalf("expected none single-act rate ~3.5%%, got %.4f", rateNone)
	}
	if rateBar < 0.002 || rateBar > 0.012 {
		t.Fatalf("expected barrier_pill single-act rate ~0.49%%, got %.4f", rateBar)
	}
	if rateLARC > 0.003 {
		t.Fatalf("expected LARC single-act rate <0.3%%, got %.4f", rateLARC)
	}

	// Stress/Health drag & trimester progression.
	pHealthy := MonthlyUnplannedConceptionProb(25, ContraceptionNone, 90, 10)
	pStressed := MonthlyUnplannedConceptionProb(25, ContraceptionNone, 40, 85)
	if math.Abs(pStressed-pHealthy*0.65) > 0.001 {
		t.Fatalf("expected 0.65 stress/health drag, healthy=%.4f stressed=%.4f", pHealthy, pStressed)
	}
	if bw1, st1 := PregnancyTrimesterLoad(8, false); bw1 != 4 || st1 != 2.5 {
		t.Fatalf("unexpected T1 load: bw=%d stress=%v", bw1, st1)
	}
	if bw3, st3 := PregnancyTrimesterLoad(2, true); bw3 != 14 || st3 != 5.5 {
		t.Fatalf("unexpected T3 twin load: bw=%d stress=%v", bw3, st3)
	}
	if SpontaneousTwinProb(38) <= SpontaneousTwinProb(25) {
		t.Fatal("expected peak twin rate around age 35-42")
	}
}

func TestV0122GraphInvariantsAndLogOddsCalibration(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(12202, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd"}}, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	c := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{StageMarried}})
	if has, id := HasActiveLegalMarriage(ws, a.ID); !has || id != b.ID {
		t.Fatalf("expected active legal marriage with %d, got has=%v id=%d", b.ID, has, id)
	}
	if CountCommittedPartners(ws, a.ID) != 1 {
		t.Fatalf("expected 1 committed partner, got %d", CountCommittedPartners(ws, a.ID))
	}
	if err := ValidateNoBigamyInvariant(ws, a.ID); err != nil {
		t.Fatalf("expected single spouse valid: %v", err)
	}
	if err := ValidateSingleRomanticEdgePerPair(ws, a.ID, b.ID); err != nil {
		t.Fatalf("expected single edge per pair valid: %v", err)
	}
	// Duplicate romantic edge between same pair triggers invariant error.
	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelFling, Symmetric: true, Tags: []string{StageCasual}})
	if err := ValidateSingleRomanticEdgePerPair(ws, a.ID, b.ID); err == nil {
		t.Fatal("expected duplicate romantic edge error")
	}
	// Bigamy check detects second active spouse.
	ws.Graph.Add(kernel.Relation{From: a.ID, To: c.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{StageMarried}})
	if err := ValidateNoBigamyInvariant(ws, a.ID); err == nil {
		t.Fatal("expected bigamy invariant error when >1 active spouse")
	}
	// Secret affair & fling helpers.
	d := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: a.ID, To: d.ID, Kind: kernel.RelFling, Symmetric: true, Tags: []string{StageCasual, "rel_mode:" + RelModeAffairSecret}})
	if !HasActiveAffairEdge(ws, a.ID) || CountActiveFlings(ws, a.ID) != 2 {
		t.Fatalf("expected HasActiveAffairEdge=true and 2 flings, got flings=%d", CountActiveFlings(ws, a.ID))
	}
	if EffectiveEncounterContraception(ContraceptionNone, ContraceptionLARC, true) != ContraceptionLARC {
		t.Fatal("expected partner LARC to dominate even when actor is unprotected")
	}
	if EffectiveEncounterContraception(ContraceptionBarrierPill, ContraceptionNone, true) != ContraceptionNone {
		t.Fatal("expected actorForceUnprotected=true to drop barrier protection")
	}

	// Open/poly consent & affair discovery ordering.
	openSE := ComputeOpenPolyConsentOdds(RelModeOpen, 80, 10, 0.06, []string{TraitCurious}, OrientBi, 5, false)
	openSA := ComputeOpenPolyConsentOdds(RelModePolyPrimary, 40, 55, 0, []string{TraitLoyal, TraitCautious}, OrientHetero, 1, true)
	if openSE.FinalOdds <= openSA.FinalOdds {
		t.Fatalf("expected open SE/bi/curious odds (%v) > Band1/loyal/scarred poly (%v)", openSE.FinalOdds, openSA.FinalOdds)
	}

	discHigh := ComputeMonthlyAffairDiscoveryHazard(
		[]string{TraitRiskTaker}, []string{TraitCurious}, []string{TraitHighStrung},
		120_000, true, 88, true, 60, LifestyleModest, true, 75, true, true, 12,
	)
	discLow := ComputeMonthlyAffairDiscoveryHazard(
		[]string{TraitCautious}, nil, nil,
		8_000_000, false, 15, false, 10, LifestyleLuxury, false, 10, false, false, 12,
	)
	if discHigh <= discLow*3 {
		t.Fatalf("expected high-risk small-town civic/joint/pregnant discovery (%v) >> discreet megacity (%v)", discHigh, discLow)
	}

	affAcc := ComputeStartAffairOdds(85, 0.08, []string{TraitRiskTaker}, false, false)
	affRej := ComputeStartAffairOdds(40, 0, []string{TraitLoyal}, true, true)
	if affAcc.FinalOdds <= affRej.FinalOdds {
		t.Fatalf("expected affair acceptance (%v) > married loyal target (%v)", affAcc.FinalOdds, affRej.FinalOdds)
	}

	stayCounsel := ComputeAffairStayOdds([]string{TraitLoyal}, true, 30, true)
	stayAngry := ComputeAffairStayOdds(nil, false, 70, false)
	if stayCounsel.FinalOdds <= stayAngry.FinalOdds {
		t.Fatalf("expected stay w/ counseling (%v) > strained unmarried (%v)", stayCounsel.FinalOdds, stayAngry.FinalOdds)
	}
	if d1 := ComputeAffairDenyOdds(16, []string{TraitCalculating}, false, 10); d1.FinalOdds <= ComputeAffairDenyOdds(8, nil, true, 80).FinalOdds {
		t.Fatal("expected calculating high-CHA separate-finance deny odds > joint-pool public-figure odds")
	}
	if ComputePostPregnancyProposalOdds(80, 75, 0.05, nil, 2).FinalOdds <= ComputePostPregnancyProposalOdds(35, 30, 0, []string{TraitCautious, TraitAmbitious}, 5).FinalOdds {
		t.Fatal("expected high compat conservative proposal acceptance > low compat cautious/ambitious")
	}
	if SocialAcceptanceBandForISO("SWE") != 5 || SocialAcceptanceBandForISO("SAU") != 1 || !IsCommonLawRecognizedISO("FRA") {
		t.Fatal("unexpected social acceptance band or common-law ISO mapping")
	}
}

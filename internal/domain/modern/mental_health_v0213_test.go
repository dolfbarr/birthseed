package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
)

func TestGranularMentalHealthHelpersAndRemission(t *testing.T) {
	t.Parallel()

	if len(modern.AllGranularMentalHealthKinds()) != 4 {
		t.Fatalf("expected 4 granular mental health kinds")
	}
	for _, k := range append(modern.AllGranularMentalHealthKinds(), modern.MHKindLegacy) {
		if !modern.IsMentalHealthKind(k) {
			t.Fatalf("expected %q to match IsMentalHealthKind", k)
		}
		if modern.MentalHealthTreatmentHintKey(k) == "" {
			t.Fatalf("expected treatment hint key for %q", k)
		}
	}
	if modern.IsMentalHealthKind("hypertension") {
		t.Fatal("expected physical chronic hypertension to NOT match IsMentalHealthKind")
	}

	hc := &modern.HealthComponent{
		Chronics: []modern.ChronicCondition{
			{Kind: "hypertension", Stage: "uncontrolled"},
			{Kind: modern.MHKindDepression, Stage: "uncontrolled"},
			{Kind: modern.MHKindAnxiety, Stage: "undiagnosed"},
		},
	}
	if !modern.HasAnyMentalHealthCondition(hc) {
		t.Fatal("expected HasAnyMentalHealthCondition true")
	}
	active := modern.ActiveMentalHealthConditions(hc)
	if len(active) != 2 || active[0].Kind != modern.MHKindDepression || active[1].Kind != modern.MHKindAnxiety {
		t.Fatalf("unexpected sorted active MH conditions: %+v", active)
	}
	if off := modern.MentalHealthAmbientStressOffset(hc); off != 9.0 {
		t.Fatalf("expected capped ambient stress offset 9.0, got %v", off)
	}
	if bw := modern.MentalHealthBandwidthPenalty(hc); bw != 4 {
		t.Fatalf("expected anxiety+depression BW penalty 4, got %d", bw)
	}

	untreated := modern.MentalHealthMonthlyRemissionOdds(modern.MHKindDepression, "uncontrolled", false, 0, false, 0, 0, false, 80, 9)
	combined := modern.MentalHealthMonthlyRemissionOdds(modern.MHKindDepression, "uncontrolled", true, 6, true, 3, 2, true, 35, 0)
	if combined <= untreated || combined > 0.32 {
		t.Fatalf("expected combined treatment odds > untreated (%v > %v)", combined, untreated)
	}

	if modern.HasAnyMentalHealthCondition(nil) || modern.MentalHealthAmbientStressOffset(nil) != 0 || modern.MentalHealthBandwidthPenalty(nil) != 0 || modern.ActiveMentalHealthConditions(nil) != nil {
		t.Fatal("expected nil HealthComponent safe defaults")
	}
	managedHC := &modern.HealthComponent{
		Chronics: []modern.ChronicCondition{
			{Kind: modern.MHKindAnxiety, Stage: "managed"},
		},
	}
	if off := modern.MentalHealthAmbientStressOffset(managedHC); off != 3.0 {
		t.Fatalf("expected managed offset 3.0, got %v", off)
	}
	if bw := modern.MentalHealthBandwidthPenalty(managedHC); bw != 1 {
		t.Fatalf("expected managed anxiety BW penalty 1, got %d", bw)
	}
	_ = modern.MentalHealthMonthlyRemissionOdds(modern.MHKindPTSDGrief, "managed", true, 4, true, 3, 2, true, 25, 0)
	_ = modern.MentalHealthMonthlyRemissionOdds(modern.MHKindChronicBurnout, "uncontrolled", true, 1, true, 3, 0, false, 60, 2)
}

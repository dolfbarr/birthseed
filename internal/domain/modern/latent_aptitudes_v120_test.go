package modern_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV120LatentAptitudesHeritabilityDiscoveryAndGravity(t *testing.T) {
	t.Parallel()

	// 1. Canonical 7 axes, normalization, zero check, and SetAxis/Axis clamping.
	axes := modern.AllAptitudeAxes()
	if len(axes) != 7 {
		t.Fatalf("expected 7 canonical aptitude axes, got %d", len(axes))
	}
	var zero modern.LatentAptitudes
	if !zero.IsZero() {
		t.Fatal("expected zero LatentAptitudes.IsZero() == true")
	}
	norm := zero.Normalized()
	for _, ax := range axes {
		if norm.Axis(ax) != 10 {
			t.Fatalf("expected default normalized axis %s=10, got %d", ax, norm.Axis(ax))
		}
	}
	norm.SetAxis(modern.AptAxisAnalytical, 25)
	norm.SetAxis(modern.AptAxisVerbal, -3)
	if norm.Analytical != 20 || norm.Verbal != 1 || norm.Axis("unknown") != 10 {
		t.Fatalf("unexpected clamped values: %+v", norm)
	}

	// 2. Deterministic heritability: high-axis parents produce materially higher children than low-axis parents.
	highP := modern.LatentAptitudes{Analytical: 18, Verbal: 18, Aesthetic: 18, Kinesthetic: 18, Empathic: 18, Strategic: 18, Practical: 18}
	lowP := modern.LatentAptitudes{Analytical: 3, Verbal: 3, Aesthetic: 3, Kinesthetic: 3, Empathic: 3, Strategic: 3, Practical: 3}
	var sumHigh, sumLow int
	const N = 200
	for i := 0; i < N; i++ {
		cH := modern.InheritLatentAptitudes(highP, highP, kernel.NewRNG(uint64(1000+i), 1))
		cL := modern.InheritLatentAptitudes(lowP, lowP, kernel.NewRNG(uint64(2000+i), 1))
		sumHigh += cH.Analytical
		sumLow += cL.Analytical
	}
	if float64(sumHigh)/N <= float64(sumLow)/N+6.0 {
		t.Fatalf("expected clear parent-child heritability gradient: highAvg=%.2f lowAvg=%.2f", float64(sumHigh)/N, float64(sumLow)/N)
	}

	// 3. Deterministic backfill on pre-v1.2.0 saves (zero LatentAptitudes).
	pcOld := modern.PersonComponent{}
	bf1 := modern.EffectiveLatentAptitudes(pcOld, 4242, 7)
	bf2 := modern.EffectiveLatentAptitudes(pcOld, 4242, 7)
	if bf1 != bf2 || bf1.IsZero() {
		t.Fatalf("expected deterministic non-zero backfill, got %+v vs %+v", bf1, bf2)
	}

	// 4. Fog-of-Discovery state transitions & qualitative locale keys (zero profession names).
	disc, st1, ch1 := modern.AdvanceAptitudeDiscovery(nil, modern.AptAxisVerbal)
	if !ch1 || st1 != modern.AptDiscHinted {
		t.Fatalf("expected first advance -> hinted, got (%q, %v)", st1, ch1)
	}
	disc, st2, ch2 := modern.AdvanceAptitudeDiscovery(disc, modern.AptAxisVerbal)
	if !ch2 || st2 != modern.AptDiscObserved {
		t.Fatalf("expected second advance -> observed, got (%q, %v)", st2, ch2)
	}
	_, st3, ch3 := modern.AdvanceAptitudeDiscovery(disc, modern.AptAxisVerbal)
	if ch3 || st3 != modern.AptDiscObserved {
		t.Fatalf("expected third advance idempotent, got (%q, %v)", st3, ch3)
	}
	for _, ax := range axes {
		if k := modern.AptitudeClueLocaleKey(ax, 18, modern.AptDiscHinted); !strings.HasSuffix(k, ".high") {
			t.Fatalf("unexpected high clue key for %s: %q", ax, k)
		}
		if k := modern.AptitudeClueLocaleKey(ax, 4, modern.AptDiscHinted); !strings.HasSuffix(k, ".low") {
			t.Fatalf("unexpected low clue key for %s: %q", ax, k)
		}
		if k := modern.AptitudeClueLocaleKey(ax, 11, modern.AptDiscObserved); !strings.HasSuffix(k, ".mid") {
			t.Fatalf("unexpected mid clue key for %s: %q", ax, k)
		}
		if k := modern.AptitudeClueLocaleKey(ax, 18, modern.AptDiscUndiscovered); k != "" {
			t.Fatalf("expected undiscovered clue empty, got %q", k)
		}
	}

	// 5. Organic gravity: Flow vs Drag, SoftCap bonus, study/hobby velocity, and full track/faculty coverage.
	stemProfile := modern.LatentAptitudes{Analytical: 19, Verbal: 4, Aesthetic: 5, Kinesthetic: 10, Empathic: 10, Strategic: 12, Practical: 16}
	if aff := modern.TrackAptitudeAffinity(stemProfile, "tech"); aff <= 0.5 {
		t.Fatalf("expected strong positive tech affinity, got %.3f", aff)
	}
	if delta := modern.VocationAlignmentStressDelta(stemProfile, "tech"); delta >= 0 {
		t.Fatalf("expected negative Flow stress delta for aligned tech track, got %.3f", delta)
	}
	if delta := modern.VocationAlignmentStressDelta(stemProfile, "creative"); delta < 2.0 {
		t.Fatalf("expected positive Misaligned Drag (+2..+3.5) for mismatched creative track, got %.3f", delta)
	}
	if capBonus := modern.SoftCapBonusFromAptitude(0.85); capBonus < 4.0 || capBonus > 8.0 {
		t.Fatalf("expected SoftCap bonus in [4, 8], got %.2f", capBonus)
	}
	if vm := modern.StudyVelocityMultFromAptitude(stemProfile, "cs_ict"); vm <= 1.05 {
		t.Fatalf("expected positive study velocity mult for aligned cs_ict, got %.3f", vm)
	}
	if hm := modern.HobbyVelocityMultFromAptitude(stemProfile, modern.HobbyCoding); hm <= 1.05 {
		t.Fatalf("expected positive hobby velocity mult for aligned coding, got %.3f", hm)
	}
	for _, tr := range modern.CanonicalCareerTracks() {
		_ = modern.TrackAptitudeAffinity(stemProfile, tr)
		if modern.PrimaryAxisForTrack(tr) == "" {
			t.Fatalf("empty PrimaryAxisForTrack(%q)", tr)
		}
	}
	for _, fac := range []string{
		"cs_ict", "elec_energy_eng", "medicine_clinical", "law_jurisprudence", "economics_finance",
		"natural_sciences", "arts_media_journalism", "applied_trades", "civil_mech_eng", "pharmacy_nursing",
		"business_management", "psychology_social", "education_pedagogy", "architecture_design",
		"agri_biotech_vet", "public_policy_diplomacy", "aviation_maritime", "humanities_languages", "hospitality_culinary",
	} {
		_ = modern.FacultyAptitudeAffinity(stemProfile, fac)
		if modern.PrimaryAxisForFaculty(fac) == "" {
			t.Fatalf("empty PrimaryAxisForFaculty(%q)", fac)
		}
	}
	for _, hob := range modern.AllHobbyDisciplines() {
		_ = modern.HobbyAptitudeAffinity(stemProfile, hob)
		if modern.PrimaryAxisForHobby(hob) == "" {
			t.Fatalf("empty PrimaryAxisForHobby(%q)", hob)
		}
	}

	// 6. Monotonic OECD/UNESCO socioeconomic university prompt gradient.
	classes := []string{
		modern.FamilyClassUltraWealthy,
		modern.FamilyClassAffluent,
		modern.FamilyClassMiddleClass,
		modern.FamilyClassWorkingClass,
		modern.FamilyClassExtremePoverty,
	}
	for _, isAdult := range []bool{false, true} {
		prev := 2.0
		for _, cl := range classes {
			p := modern.UniCrossroadsAnnualProb(cl, isAdult)
			if p >= prev {
				t.Fatalf("expected strictly decreasing UniCrossroadsAnnualProb(adult=%v): %s=%.3f >= prev=%.3f", isAdult, cl, p, prev)
			}
			prev = p
		}
	}
}

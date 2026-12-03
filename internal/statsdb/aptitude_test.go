package statsdb_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

func TestSampleBirthAptitudeDistributionAndDeterminism(t *testing.T) {
	t.Parallel()

	r1 := kernel.NewRNG(4242, 1)
	r2 := kernel.NewRNG(4242, 1)
	p1 := statsdb.SampleBirthAptitude(r1)
	p2 := statsdb.SampleBirthAptitude(r2)
	if p1.Innate != p2.Innate || len(p1.CongenitalTraits) != len(p2.CongenitalTraits) {
		t.Fatalf("non-deterministic birth aptitude roll: %+v vs %+v", p1, p2)
	}

	rng := kernel.NewRNG(9001, 1)
	const n = 2000
	var sumInt, sumPhy, sumCha, sumWil, sumLck float64
	seenCong := make(map[string]int)
	for range n {
		res := statsdb.SampleBirthAptitude(rng)
		a := res.Innate
		if a.Intellect < 1 || a.Intellect > 20 || a.Physique < 1 || a.Physique > 20 ||
			a.Charisma < 1 || a.Charisma > 20 || a.Willpower < 1 || a.Willpower > 20 || a.Luck < 1 || a.Luck > 20 {
			t.Fatalf("birth attribute out of [1,20]: %+v", a)
		}
		if len(res.CongenitalTraits) > 2 {
			t.Fatalf("expected at most 2 congenital traits, got %v", res.CongenitalTraits)
		}
		for _, tr := range res.CongenitalTraits {
			seenCong[tr]++
		}
		for _, vis := range res.RevealedCongenital {
			if !modern.IsEarlyVisibleCongenital(vis) {
				t.Fatalf("latent trait %q leaked into early visible slice", vis)
			}
		}
		sumInt += float64(a.Intellect)
		sumPhy += float64(a.Physique)
		sumCha += float64(a.Charisma)
		sumWil += float64(a.Willpower)
		sumLck += float64(a.Luck)
	}
	for name, mean := range map[string]float64{
		"INT": sumInt / n, "PHY": sumPhy / n, "CHA": sumCha / n, "WIL": sumWil / n, "LCK": sumLck / n,
	} {
		if mean < 9.2 || mean > 10.8 {
			t.Errorf("expected zero-mean birth attribute %s near 10.0, got %.2f", name, mean)
		}
	}
	for _, want := range []string{modern.CongSportsTalent, modern.CongLame, modern.CongCharming, modern.CongLucky, modern.CongUnlucky, modern.CongProdigy} {
		if seenCong[want] == 0 {
			t.Errorf("expected congenital trait %q to appear in %d draws", want, n)
		}
	}
}

func TestInheritBirthAptitudeMeanReversionAndHereditaryTraits(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNG(5150, 1)
	highParent := modern.InnateAttributes{Intellect: 19, Physique: 18, Charisma: 17, Willpower: 16, Luck: 18}
	parentCong := []string{modern.CongProdigy, modern.CongSportsTalent}

	var sumInt float64
	inheritedProdigy := 0
	const trials = 500
	for range trials {
		ch := statsdb.InheritBirthAptitude(rng, highParent, highParent, parentCong, parentCong)
		sumInt += float64(ch.Innate.Intellect)
		if modern.HasTrait(ch.CongenitalTraits, modern.CongProdigy) {
			inheritedProdigy++
		}
	}
	meanInt := sumInt / trials
	// 0.75*19 + 0.25*10 = 16.75 -> strictly regresses below 19 while staying well above 10!
	if meanInt < 15.5 || meanInt > 18.0 {
		t.Fatalf("expected mean-reverting inherited INT near 16.75, got %.2f", meanInt)
	}
	if inheritedProdigy < 240 || inheritedProdigy > 410 {
		t.Fatalf("expected ~65%% dual-parent Prodigy inheritance (325/500), got %d", inheritedProdigy)
	}
}

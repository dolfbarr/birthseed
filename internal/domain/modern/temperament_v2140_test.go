package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV2140TemperamentGiftsDreamsAndPetAppearance(t *testing.T) {
	t.Parallel()
	rng := kernel.NewRNG(2140, 1)
	lat := LatentAptitudes{Analytical: 18, Verbal: 15, Aesthetic: 17, Kinesthetic: 12, Empathic: 14, Strategic: 16, Practical: 13}

	// 1. Childhood gifts sampling & hobby velocity bonus.
	if len(AllChildhoodGifts()) != 6 {
		t.Fatalf("expected 6 canonical childhood gifts, got %d", len(AllChildhoodGifts()))
	}
	foundNonEmpty := false
	for i := 0; i < 12; i++ {
		gifts := SampleChildhoodGifts(lat, kernel.SplitRNG(2140, "gifts", kernel.EntityID(i+1), 0))
		if len(gifts) > 2 {
			t.Fatalf("expected <=2 gifts, got %v", gifts)
		}
		if len(gifts) > 0 {
			foundNonEmpty = true
		}
	}
	if !foundNonEmpty {
		t.Fatal("expected at least one non-empty childhood gift sample")
	}
	for _, tc := range []struct {
		gift string
		disc string
		want float64
	}{
		{ChildhoodGiftMusicalEar, "music", 0.25},
		{ChildhoodGiftSpatialEye, "photography", 0.25},
		{ChildhoodGiftNumberSense, "chess", 0.25},
		{ChildhoodGiftStoryteller, "writing", 0.25},
		{ChildhoodGiftKinestheticGrace, "running", 0.25},
		{ChildhoodGiftSocialMagnet, "volunteering", 0.20},
		{ChildhoodGiftMusicalEar, "chess", 0},
	} {
		if got := GiftHobbyVelocityBonus([]string{tc.gift}, tc.disc); got != tc.want {
			t.Fatalf("GiftHobbyVelocityBonus(%s, %s)=%v want %v", tc.gift, tc.disc, got, tc.want)
		}
	}

	// 2. Emergent Age-5 temperament across parental traits & stability bands.
	tempHi, traitsHi := EmergeAge5Temperament([]string{TraitGregarious, "diligent"}, []string{"empathetic", TraitCurious}, 0.95, rng)
	if !tempHi.Emerged || tempHi.Surgency < 1 || tempHi.Surgency > 100 || tempHi.EffortfulControl < 1 || tempHi.NegativeAffectivity < 1 {
		t.Fatalf("invalid emerged temperament: %+v", tempHi)
	}
	if len(traitsHi) != 2 {
		t.Fatalf("expected 2 emerged traits, got %v", traitsHi)
	}
	tempLo, traitsLo := EmergeAge5Temperament([]string{TraitCautious, TraitHighStrung}, []string{"frugal"}, 0.05, rng)
	if !tempLo.Emerged || len(traitsLo) != 2 {
		t.Fatalf("expected valid low-stability temperament, got %+v %v", tempLo, traitsLo)
	}

	// 3. Childhood Dream Track sampling across gifts & nil fallback.
	for _, g := range AllChildhoodGifts() {
		if tr := SampleChildhoodDreamTrack(lat, []string{g}, rng); tr == "" {
			t.Fatalf("expected non-empty dream track for gift %s", g)
		}
	}
	if tr := SampleChildhoodDreamTrack(lat, nil, rng); tr == "" {
		t.Fatal("expected non-empty fallback dream track")
	}
	if tr := SampleChildhoodDreamTrack(lat, nil, nil); tr == "" {
		t.Fatal("expected non-empty nil-rng dream track")
	}

	// 4. Pet appearance: varied shelter ages, breeder, litter, nil rng.
	seenAge := make(map[int]bool)
	for i := 0; i < 20; i++ {
		breed, coat, ageMo := SamplePetAppearance(PetSpeciesDog, "shelter", kernel.SplitRNG(99, "pet", kernel.EntityID(i+1), 0))
		if breed == "" || coat == "" || ageMo < 4 {
			t.Fatalf("unexpected shelter dog appearance: %s %s %d", breed, coat, ageMo)
		}
		seenAge[ageMo] = true
	}
	if len(seenAge) < 3 {
		t.Fatalf("expected varied shelter pet ages, got %v", seenAge)
	}
	_, _, bAge := SamplePetAppearance(PetSpeciesCat, "breeder", rng)
	_, _, lAge := SamplePetAppearance(PetSpeciesSmallPet, "litter", rng)
	_, _, nAge := SamplePetAppearance("unknown", "shelter", nil)
	if bAge > 8 || lAge != 2 || nAge != 12 {
		t.Fatalf("unexpected pet ages breeder=%d litter=%d nil=%d", bAge, lAge, nAge)
	}
}

func TestV2140CrisisHelplinesAndFourGenerations(t *testing.T) {
	t.Parallel()
	for _, iso := range []string{"USA", "CAN", "GBR", "DEU", "FRA", "RUS", "JPN", "KOR", "AUS", "SWE", "ZZZ"} {
		list := LookupCrisisHelplines(iso)
		if len(list) == 0 {
			t.Fatalf("expected helplines for %s", iso)
		}
		last := list[len(list)-1]
		if last.CountryISO3 != "GLOBAL" || last.URL != "findahelpline.com" {
			t.Fatalf("expected global fallback for %s, got %+v", iso, last)
		}
	}

	// 4th-generation Great-Grandparent / Great-Grandchild kin wiring.
	ws := kernel.NewWorldState(77, kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}, []kernel.ResourceDef{{ID: kernel.ReserveCurrency, BaseFX: 1}}, 1, 2, 3)
	ggp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	gp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	par := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	kid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	WireExtendedKinEdges(ws, ggp.ID, 0, gp.ID)
	WireExtendedKinEdges(ws, gp.ID, 0, par.ID)
	WireExtendedKinEdges(ws, par.ID, 0, kid.ID)

	if len(ws.Graph.FindBetween(kid.ID, ggp.ID, kernel.RelGreatGrandparent)) == 0 {
		t.Fatal("expected RelGreatGrandparent edge from 4th-gen child to great-grandparent")
	}
	if len(ws.Graph.FindBetween(ggp.ID, kid.ID, kernel.RelGreatGrandchild)) == 0 {
		t.Fatal("expected RelGreatGrandchild edge from great-grandparent to 4th-gen child")
	}
	if !HasForbiddenRomanticEdge(ws.Graph, ggp.ID, kid.ID) {
		t.Fatal("expected great-grandparent/great-grandchild edge to block romance")
	}
	if !slices.Contains(AllKinRelKinds(), kernel.RelGreatGrandchild) {
		t.Fatal("expected AllKinRelKinds to include RelGreatGrandchild")
	}
}

package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2100MemoryAnchorHelpersAndCreativeMath(t *testing.T) {
	t.Parallel()

	// Nil safety and clamping
	modern.RecordMemoryAnchor(nil, modern.MemoryAnchor{ID: "x", Kind: modern.AnchorKindCareer})
	var pc modern.PersonComponent
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{ID: "empty_kind"})
	if len(pc.MemoryAnchors) != 0 {
		t.Fatal("expected empty kind ignored")
	}
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{ID: "a1", Kind: modern.AnchorKindChildhood, Tick: 1, Weight: 0, Tag: "t1"})
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{ID: "a2", Kind: modern.AnchorKindMentor, Tick: 2, Weight: 99, Tag: "t2"})
	if pc.MemoryAnchors[0].Weight != 5 || pc.MemoryAnchors[1].Weight != 10 {
		t.Fatalf("unexpected weight clamping: %+v", pc.MemoryAnchors)
	}
	// Update existing anchor with higher weight
	modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{ID: "a1", Kind: modern.AnchorKindChildhood, Tick: 3, Weight: 9, Tag: "t1"})
	if len(pc.MemoryAnchors) != 2 || pc.MemoryAnchors[0].Weight != 9 {
		t.Fatalf("expected in-place upgrade of a1: %+v", pc.MemoryAnchors)
	}
	// Fill past MaxMemoryAnchors including echoed anchor to exercise eviction preference
	modern.MarkMemoryAnchorEchoed(&pc, "a1")
	modern.MarkMemoryAnchorEchoed(nil, "a1")
	modern.MarkMemoryAnchorEchoed(&pc, "")
	for i := 0; i < modern.MaxMemoryAnchors+4; i++ {
		id := "fill:" + string(rune('A'+(i%26))) + string(rune('0'+(i/26)))
		modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
			ID:     id,
			Kind:   modern.AnchorKindBusiness,
			Tick:   kernel.Tick(10 + i),
			Tag:    id,
			Weight: 4 + (i % 6),
		})
	}
	if len(pc.MemoryAnchors) != modern.MaxMemoryAnchors {
		t.Fatalf("expected cap %d, got %d", modern.MaxMemoryAnchors, len(pc.MemoryAnchors))
	}
	if anc, ok := modern.FindMatureAnchor(pc, modern.AnchorKindMentor, 300, 15); !ok || anc.ID != "a2" {
		t.Fatalf("expected mature mentor anchor a2, got %+v ok=%v", anc, ok)
	}

	// Creative studio specs, policies, niches, bandwidth, evaluation & buyout
	for _, med := range []string{modern.CreativeMediumFilm, modern.CreativeMediumMusicAlbum, modern.CreativeMediumBookDoc} {
		spec, ok := modern.LookupCreativeProjectSpec(med)
		if !ok || spec.Months <= 0 || spec.MinBudgetUSD <= 0 {
			t.Fatalf("invalid spec for %s: %+v", med, spec)
		}
	}
	if _, ok := modern.LookupCreativeProjectSpec("unknown"); ok {
		t.Fatal("expected unknown medium false")
	}
	if !modern.IsValidCreatorNiche(modern.CreatorNicheTechEssays) || modern.IsValidCreatorNiche("invalid") {
		t.Fatal("unexpected IsValidCreatorNiche result")
	}
	if !modern.IsValidCreatorPolicy(modern.CreatorPolicyAggressive) || modern.IsValidCreatorPolicy("invalid") {
		t.Fatal("unexpected IsValidCreatorPolicy result")
	}
	if modern.CreatorPolicyBandwidth(modern.CreatorPolicyCasual) != 6 ||
		modern.CreatorPolicyBandwidth(modern.CreatorPolicyConsistent) != 10 ||
		modern.CreatorPolicyBandwidth(modern.CreatorPolicyAggressive) != 14 ||
		modern.CreatorPolicyBandwidth(modern.CreatorPolicyPaused) != 0 {
		t.Fatal("unexpected CreatorPolicyBandwidth values")
	}
	cs := modern.CreativeStudioComponent{
		Channel:       &modern.CreatorChannelState{Active: true, Policy: modern.CreatorPolicyConsistent},
		ActiveProject: &modern.CreativeProject{Medium: modern.CreativeMediumFilm},
	}
	if bw := modern.ActiveCreativeBandwidth(cs); bw != 22 {
		t.Fatalf("expected ActiveCreativeBandwidth=22, got %d", bw)
	}

	// Sweep EvaluateCreativeRelease across many seeds to hit all Pareto tiers
	seenAwards := map[string]bool{}
	for seed := uint64(1); seed <= 250; seed++ {
		rng := kernel.NewRNG(seed, seed+1)
		launch, roy, award, _ := modern.EvaluateCreativeRelease(rng, modern.CreativeProject{
			Medium:       modern.CreativeMediumFilm,
			BudgetUSD:    5_000_000,
			QualityScore: 88,
		}, 85, 80, 16)
		if launch <= 0 || roy < 2500 {
			t.Fatalf("unexpected release amounts: launch=%d roy=%d", launch, roy)
		}
		seenAwards[award] = true
	}
	if !seenAwards[modern.AwardTierWinner] || !seenAwards[modern.AwardTierNominee] || !seenAwards[modern.AwardTierCultClassic] {
		t.Fatalf("expected all Pareto award tiers exercised, got %+v", seenAwards)
	}
	if l, r, a, d := modern.EvaluateCreativeRelease(nil, modern.CreativeProject{Medium: "bad"}, 0, 0, 0); l != 0 || r != 0 || a != modern.AwardTierNone || d != 0 {
		t.Fatalf("expected zeroed unknown medium release")
	}

	// Catalog buyout & deterministic sort/cap
	var cat []modern.CreativeWorkRecord
	for i := 0; i < modern.MaxCreativeCatalog+5; i++ {
		cat = append(cat, modern.CreativeWorkRecord{
			ID:                "w_" + string(rune('a'+(i%26))) + string(rune('0'+(i/26))),
			ReleasedTick:      kernel.Tick(i * 3),
			MonthlyRoyaltyUSD: 10_000,
		})
	}
	cat[0].RightsSold = true
	if buyout := modern.ComputeCatalogBuyoutValue(cat); buyout <= 0 {
		t.Fatalf("expected positive buyout value, got %d", buyout)
	}
	if modern.ComputeCatalogBuyoutValue(nil) != 0 {
		t.Fatal("expected 0 buyout on empty catalog")
	}
	sorted := modern.SortCreativeCatalog(cat)
	if len(sorted) != modern.MaxCreativeCatalog || sorted[0].ReleasedTick < sorted[len(sorted)-1].ReleasedTick {
		t.Fatalf("unexpected sorted catalog len=%d", len(sorted))
	}
}

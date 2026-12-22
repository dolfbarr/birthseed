package packs_test

import (
	"testing"

	modernDom "birthseed/internal/domain/modern"
	"birthseed/packs"
)

func TestV2230RitualsCollectionsAndStoryletsPackcheck(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if len(b.RitualList()) != 8 {
		t.Fatalf("expected 8 signature rituals, got %d", len(b.RitualList()))
	}
	if len(b.CollectionList()) != 7 {
		t.Fatalf("expected 7 themed collections, got %d", len(b.CollectionList()))
	}
	for _, col := range b.CollectionList() {
		if len(col.Pieces) != 5 {
			t.Fatalf("collection %q expected 5 pieces, got %d", col.ID, len(col.Pieces))
		}
	}
	if _, ok := b.Storylets["v2230_sunday_flea_market_find"]; !ok {
		t.Fatalf("expected v2230_sunday_flea_market_find storylet")
	}

	// Verify Clone & ShallowClone preserve rituals/collections
	cl := b.Clone()
	if len(cl.RitualList()) != 8 || len(cl.CollectionList()) != 7 {
		t.Fatalf("Clone lost rituals/collections")
	}

	// Verify packcheck catches invalid ritual & collection entries
	bad := b.Clone()
	bad.Rituals["bad_rit"] = modernDom.RitualDef{
		ID:             "bad_rit",
		BandwidthCost:  9,
		MonthlyCostUSD: -10,
		StressAtten:    0.5,
		NameKey:        "missing.key",
		DescKey:        "missing.key",
		MemoirKey:      "missing.key",
	}
	bad.Collections["bad_col"] = modernDom.CollectionDef{
		ID:      "bad_col",
		Tier:    "invalid",
		NameKey: "missing.key",
		DescKey: "missing.key",
		Pieces: []modernDom.CollectionPieceDef{
			{ID: "p1", Source: "bad_src", BasePriceUSD: 0, NameKey: "missing.key"},
			{ID: "p1", Source: "flea_market", BasePriceUSD: 100, NameKey: "missing.key"},
		},
	}
	if err := packs.Check(bad); err == nil {
		t.Fatalf("expected packs.Check to fail on invalid ritual/collection")
	}
}

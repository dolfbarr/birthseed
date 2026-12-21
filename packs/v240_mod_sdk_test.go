package packs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/packs"
)

func TestV240ScaffoldAndDiscoverPacks(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	for _, tc := range []struct {
		kind packs.PackKind
		id   string
	}{
		{packs.PackKindMod, "test-mod-alpha"},
		{packs.PackKindLocale, "test-loc-es"},
		{packs.PackKindScenario, "test-scen-beta"},
	} {
		dst := filepath.Join(tmp, tc.id)
		res, err := packs.ScaffoldPack(packs.PackScaffoldOptions{
			TargetDir: dst,
			ID:        tc.id,
			Kind:      string(tc.kind),
			Name:      "Test " + tc.id,
			Author:    "Birthseed QA",
			Lang:      "es",
		})
		if err != nil {
			t.Fatalf("ScaffoldPack(%s): %v", tc.kind, err)
		}
		if len(res.CreatedFiles) < 2 {
			t.Fatalf("expected >= 2 created files for %s, got %v", tc.kind, res.CreatedFiles)
		}
		if _, err := os.Stat(filepath.Join(dst, "pack.yaml")); err != nil {
			t.Fatalf("missing pack.yaml for %s: %v", tc.kind, err)
		}
		if tc.kind == packs.PackKindMod || tc.kind == packs.PackKindLocale {
			b, lErr := packs.LoadLayered(packs.LoadOptions{
				PackDirs: []string{tmp},
				PackIDs:  []string{"core", "modern-2026", tc.id},
			})
			if lErr != nil {
				t.Fatalf("LoadLayered(%s): %v", tc.id, lErr)
			}
			if cErr := packs.Check(b); cErr != nil {
				t.Fatalf("packs.Check(%s): %v", tc.id, cErr)
			}
		}
	}

	// Add an invalid disk pack to verify DiscoverPacks captures non-fatal errors without aborting.
	badDir := filepath.Join(tmp, "broken-pack")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("mkdir broken-pack: %v", err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "pack.yaml"), []byte("id: [invalid yaml"), 0o644); err != nil {
		t.Fatalf("write broken pack.yaml: %v", err)
	}

	disc := packs.DiscoverPacks([]string{tmp}, "2.4.0")
	if len(disc) < 5 {
		t.Fatalf("expected >= 5 discovered packs (2 embedded + 3 valid + 1 invalid), got %d", len(disc))
	}
	foundBad := false
	foundMod := false
	for _, d := range disc {
		if d.Error != "" && strings.Contains(d.DiskPath, "broken-pack") {
			foundBad = true
		}
		if d.ID == "test-mod-alpha" && d.Origin == "disk" && d.Error == "" {
			foundMod = true
		}
	}
	if !foundBad || !foundMod {
		t.Fatalf("DiscoverPacks missing expected entries: foundBad=%v foundMod=%v disc=%+v", foundBad, foundMod, disc)
	}
}

func TestV240StoryletVerbsValidationAndCycleDetector(t *testing.T) {
	t.Parallel()

	b, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if len(b.ScenarioList()) < 10 {
		t.Fatalf("expected >= 10 curated scenarios in v2.4.0, got %d", len(b.ScenarioList()))
	}
	if len(b.MNCList()) < 54 {
		t.Fatalf("expected >= 54 global/regional MNCs in v2.4.0, got %d", len(b.MNCList()))
	}
	if len(b.Storylets) < 180 {
		t.Fatalf("expected >= 180 storylets including v2.4.0 expansion, got %d", len(b.Storylets))
	}

	// 1. Zero-delay storylet chain cycle must fail packcheck.
	bCycle := b.Clone()
	bCycle.Storylets["cycle_a"] = modern.StoryletDef{
		ID: "cycle_a", TitleKey: "modern.story.v24_uhnw_art_auction_gala.title", BodyKey: "modern.story.v24_uhnw_art_auction_gala.body",
		Category: "life", Weight: 0.1, CooldownTicks: 12,
		Choices: []modern.StoryletChoiceDef{{ID: "go_b", LabelKey: "modern.story.v24_uhnw_art_auction_gala.c2", ChainStoryletID: "cycle_b", ChainDelayTicks: 0}},
	}
	bCycle.Storylets["cycle_b"] = modern.StoryletDef{
		ID: "cycle_b", TitleKey: "modern.story.v24_uhnw_art_auction_gala.title", BodyKey: "modern.story.v24_uhnw_art_auction_gala.body",
		Category: "life", Weight: 0.1, CooldownTicks: 12,
		Choices: []modern.StoryletChoiceDef{{ID: "go_a", LabelKey: "modern.story.v24_uhnw_art_auction_gala.c2", ChainStoryletID: "cycle_a", ChainDelayTicks: 0}},
	}
	if err := packs.Check(bCycle); err == nil || !strings.Contains(err.Error(), "zero-delay chain_storylet_id cycle") {
		t.Fatalf("expected zero-delay cycle error, got: %v", err)
	}

	// 2. Unknown chain target & invalid CashDeltaWageMult must fail packcheck.
	bBad := b.Clone()
	bBad.Storylets["bad_verbs"] = modern.StoryletDef{
		ID: "bad_verbs", TitleKey: "modern.story.v24_uhnw_art_auction_gala.title", BodyKey: "modern.story.v24_uhnw_art_auction_gala.body",
		Category: "life", Critical: true, Weight: 0.1, CooldownTicks: 12,
		Choices: []modern.StoryletChoiceDef{
			{ID: "c1", LabelKey: "modern.story.v24_uhnw_art_auction_gala.c1", CashDeltaWageMult: -150, ChainStoryletID: "missing_storylet", AddTags: []string{""}},
			{ID: "c2", LabelKey: "modern.story.v24_uhnw_art_auction_gala.c2", CashDeltaWageMult: -2.0},
			{ID: "c3", LabelKey: "modern.story.v24_uhnw_art_auction_gala.c3", CashDeltaWageMult: -1.0},
		},
	}
	if err := packs.Check(bBad); err == nil || !strings.Contains(err.Error(), "missing_storylet") || !strings.Contains(err.Error(), "cash_delta_wage_mult") {
		t.Fatalf("expected missing_storylet & cash_delta_wage_mult errors, got: %v", err)
	}
}

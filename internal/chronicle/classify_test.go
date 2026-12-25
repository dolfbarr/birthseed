package chronicle_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/kernel"
)

func TestUP56ClassifyChronicleEntryPackCoverage(t *testing.T) {
	t.Parallel()

	packsRoot := filepath.Join("..", "..", "packs")
	keyRe := regexp.MustCompile(`\b(?:modern|core)\.chron\.[a-zA-Z0-9_]+\b`)
	catRe := regexp.MustCompile(`(?m)^\s*category:\s*"?([a-zA-Z0-9_-]+)"?\s*$`)

	keys := make(map[string]bool)
	storyletCats := make(map[string]bool)

	err := filepath.WalkDir(packsRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		raw, rErr := os.ReadFile(path)
		if rErr != nil {
			return rErr
		}
		text := string(raw)
		for _, m := range keyRe.FindAllString(text, -1) {
			keys[m] = true
		}
		if strings.Contains(d.Name(), "storylets") {
			for _, sm := range catRe.FindAllStringSubmatch(text, -1) {
				if len(sm) > 1 {
					storyletCats[sm[1]] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk packs: %v", err)
	}
	if len(keys) < 500 {
		t.Fatalf("expected >= 500 pack chronicle keys, found %d", len(keys))
	}

	// All 29 raw categories across engine emitters and storylets must map deterministically.
	rawCats := []string{
		"", "autopilot", "business", "career", "civic", "creative", "crime", "culture",
		"economy", "education", "event", "family", "finance", "fx", "health", "hobby",
		"housing", "item", "legal", "life", "macro", "market", "migration", "politics",
		"secrets", "social", "study", "tech", "wealth", "world",
	}
	for c := range storyletCats {
		if !slices.Contains(rawCats, c) {
			rawCats = append(rawCats, c)
		}
	}
	for _, cat := range rawCats {
		dom, mapped := chronicle.NormalizeChronicleDomain(cat, "", false)
		if !mapped {
			t.Errorf("raw category %q is unmapped in NormalizeChronicleDomain", cat)
		}
		if !chronicle.IsCanonicalDomain(dom) {
			t.Errorf("raw category %q mapped to non-canonical domain %q", cat, dom)
		}
	}

	validScopes := []string{
		chronicle.ScopePersonal, chronicle.ScopeFamily, chronicle.ScopeResidence,
		chronicle.ScopeExposedAsset, chronicle.ScopeWorldMacro,
	}
	validSentiments := []string{
		chronicle.SentimentPositive, chronicle.SentimentNegative,
		chronicle.SentimentWarning, chronicle.SentimentNeutral,
	}
	validImportances := []string{
		chronicle.ImportanceMilestone, chronicle.ImportanceNotable, chronicle.ImportanceRoutine,
	}

	for key := range keys {
		entry := kernel.ChronicleEntry{
			Seq:      1,
			Tick:     12,
			ActorID:  10,
			Category: "life",
			Text:     kernel.NewTextRef(key, nil),
		}
		c1 := chronicle.ClassifyChronicleEntry(entry)
		c2 := chronicle.ClassifyChronicleEntry(entry)
		if c1 != c2 {
			t.Fatalf("non-deterministic classification for %s: %+v vs %+v", key, c1, c2)
		}
		if !slices.Contains(validScopes, c1.Scope) {
			t.Errorf("key %s invalid scope %q", key, c1.Scope)
		}
		if !slices.Contains(validSentiments, c1.Sentiment) {
			t.Errorf("key %s invalid sentiment %q", key, c1.Sentiment)
		}
		if !slices.Contains(validImportances, c1.Importance) {
			t.Errorf("key %s invalid importance %q", key, c1.Importance)
		}
		if !chronicle.IsCanonicalDomain(c1.Domain) {
			t.Errorf("key %s invalid domain %q", key, c1.Domain)
		}
	}

	// Reconciled welfare_enrolled tone must be warning ("bad" legacy tone).
	wf := chronicle.ClassifyChronicleEntry(kernel.ChronicleEntry{
		ActorID:  10,
		Category: "finance",
		Text:     kernel.NewTextRef("modern.chron.welfare_enrolled", nil),
	})
	if wf.Sentiment != chronicle.SentimentWarning || wf.LegacyTone() != "bad" {
		t.Fatalf("expected welfare_enrolled reconciled to warning/bad, got %+v", wf)
	}
}

func TestUP54BookHighlightsDeduplicatedAndTagged(t *testing.T) {
	t.Parallel()

	clock := kernel.NewClock(kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12})
	book := chronicle.Build(chronicle.BuildInput{
		Seed:  42,
		Lang:  "en",
		Voice: chronicle.VoiceThirdPerson,
		Clock: clock,
		Actor: chronicle.ActorProfile{
			FullName:    "Alex Rivera",
			BirthCity:   "Madrid",
			CurrentCity: "Madrid",
			CurrentTick: 24,
			CurrentAge:  2,
			Alive:       true,
		},
		Entries: []kernel.ChronicleEntry{
			{Seq: 1, Tick: 0, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.born", nil)},
			{Seq: 2, Tick: 12, ActorID: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", nil)},
		},
		Journal: []chronicle.JournalSnapshot{
			{Tick: 0, CashUSD: 100_00, Health: 90, Education: 10, Stress: 5},
			{Tick: 24, CashUSD: 500_00, Health: 95, Education: 20, Stress: 15},
		},
		StarredSeqs: []uint64{2},
		RenderFallback: func(ref kernel.TextRef, _ kernel.Tick) string {
			return ref.Key
		},
	})
	if len(book.Chapters) == 0 {
		t.Fatalf("expected chapters")
	}
	foundStatDelta := false
	foundMilestone := false
	for _, ch := range book.Chapters {
		for _, h := range ch.Highlights {
			if h.Label == "Ages" || h.Label == "Setting" || h.Label == "Возраст" || h.Label == "Город" {
				t.Errorf("duplicate chapter meta leaked into highlights: %+v", h)
			}
			if h.Kind != "stat_delta" && h.Kind != "milestone" {
				t.Errorf("expected highlight Kind to be stat_delta or milestone, got %+v", h)
			}
			if h.Kind == "stat_delta" {
				foundStatDelta = true
			}
			if h.Kind == "milestone" {
				foundMilestone = true
			}
		}
	}
	if !foundStatDelta || !foundMilestone {
		t.Fatalf("expected both stat_delta (%v) and milestone (%v) highlights", foundStatDelta, foundMilestone)
	}
}

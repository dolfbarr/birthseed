package chronicle_test

import (
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/packs"
)

func TestV130DynastySagaPreHistoryHighlightsAndConditionedVariants(t *testing.T) {
	t.Parallel()

	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	clock := kernel.NewClock(kernel.DefaultMonthlyCalendar())

	if chronicle.ParseMemoirScope("dynasty_saga") != chronicle.ScopeDynastySaga ||
		chronicle.ParseMemoirScope("other") != chronicle.ScopeCurrentLife {
		t.Fatal("ParseMemoirScope mismatch")
	}

	// Empty dynasty saga fallback.
	empty := chronicle.BuildDynastySaga(1, "en", "", clock, bundle.Catalog, "", nil, nil, nil, nil)
	if empty.Scope != chronicle.ScopeDynastySaga || empty.Generations != 0 {
		t.Fatalf("unexpected empty saga: %+v", empty)
	}

	// 3-generation saga: Gen 1 legacy ancestor (0 entries -> ancestor summary fallback),
	// Gen 2 active entries + journal highlights + conditioned burnout/ultra variants,
	// Gen 3 adult heir with PreSuccession "Before the Mantle" chapter.
	gen2Entries := []kernel.ChronicleEntry{
		{Seq: 1, Tick: 0, ActorID: 2, Category: "life", Text: kernel.NewTextRef("modern.chron.born", nil)},
		{Seq: 2, Tick: 240, ActorID: 2, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", nil)},
		{Seq: 3, Tick: 264, ActorID: 2, Category: "career", Text: kernel.NewTextRef("modern.chron.promoted", nil)},
		{Seq: 4, Tick: 300, ActorID: 2, Category: "social", Text: kernel.NewTextRef("modern.chron.child_mentored", nil)},
		{Seq: 5, Tick: 304, ActorID: 2, Category: "social", Text: kernel.NewTextRef("modern.chron.child_extra_enrolled", nil)},
		{Seq: 6, Tick: 360, ActorID: 2, Category: "social", Text: kernel.NewTextRef("modern.chron.child_crossroads_chosen", nil)},
		{Seq: 7, Tick: 720, ActorID: 2, Category: "social", Text: kernel.NewTextRef("modern.chron.elder_reciprocal_care", nil)},
	}
	gen2Journal := []chronicle.JournalSnapshot{
		{Tick: 0, AgeYears: 0, Health: 92, Stress: 8, Education: 5, CashUSD: 100_000},
		{Tick: 240, AgeYears: 20, Health: 88, Stress: 76, Education: 64, CashUSD: 1_500_000},
		{Tick: 360, AgeYears: 30, Health: 80, Stress: 52, Education: 78, CashUSD: 18_000_000},
		{Tick: 720, AgeYears: 60, Health: 68, Stress: 30, Education: 82, CashUSD: 120_000_000},
	}
	gen3Entries := []kernel.ChronicleEntry{
		{Seq: 10, Tick: 730, ActorID: 3, Category: "life", Text: kernel.NewTextRef("modern.chron.pet_inherited", nil)},
		{Seq: 11, Tick: 742, ActorID: 3, Category: "career", Text: kernel.NewTextRef("modern.chron.business_started", nil)},
	}

	resolve := func(_ kernel.TextRef, _ kernel.Tick) map[string]i18n.Param {
		return map[string]i18n.Param{
			"City":    {Text: "Berlin"},
			"Country": {Text: "Germany"},
			"Role":    {Text: "Lead Engineer"},
			"Child":   {Text: "Elena Vance", Class: i18n.ClassPersonFull, Gender: i18n.GenderFem, Animate: true},
			"Kind":    {Text: "Shared Hobby"},
			"Extra":   {Text: "Robotics Club"},
			"Choice":  {Text: "University Preparation"},
			"Mode":    {Text: "Family Co-Residence"},
			"Count":   {Text: "1", IntVal: 1, HasInt: true},
			"From":    {Text: "Victor Vance", Class: i18n.ClassPersonFull, Gender: i18n.GenderMasc, Animate: true},
		}
	}
	members := []chronicle.DynastyMemberInput{
		{
			Generation: 1,
			Actor: chronicle.ActorProfile{
				ID: 1, FullName: "Arthur Vance", FirstName: "Arthur",
				BirthCity: "London", CurrentCity: "London", BirthTick: 0, CurrentTick: 480, CurrentAge: 78, Alive: false,
			},
			PeakRole:    "Chief Architect",
			FinalNWText: "$4.2M",
			DeathAge:    78,
		},
		{
			Generation: 2,
			Actor: chronicle.ActorProfile{
				ID: 2, FullName: "Victor Vance", FirstName: "Victor",
				BirthCity: "Berlin", CurrentCity: "Berlin", BirthTick: 0, CurrentTick: 720, CurrentAge: 60, Alive: false,
			},
			Entries:       gen2Entries,
			Journal:       gen2Journal,
			InheritedFrom: "Arthur Vance",
			NarrativeCtx: func(tick kernel.Tick) chronicle.NarrativeContext {
				if tick <= 264 {
					return chronicle.NarrativeContext{Traits: []string{"ambitious"}, WealthTier: "distressed", StrainBand: "burnout"}
				}
				return chronicle.NarrativeContext{Traits: []string{"ambitious"}, WealthTier: "ultra", StrainBand: "calm"}
			},
		},
		{
			Generation: 3,
			Actor: chronicle.ActorProfile{
				ID: 3, FullName: "Elena Vance", FirstName: "Elena",
				BirthCity: "Berlin", CurrentCity: "Berlin", BirthTick: 360, CurrentTick: 750, CurrentAge: 32, Alive: true,
			},
			Entries:        gen3Entries,
			InheritedFrom:  "Victor Vance",
			SuccessionTick: 720,
			PreSuccession: &chronicle.HeirPreHistoryProfile{
				BirthYear:      2056,
				SuccessionAge:  30,
				BirthCity:      "Berlin",
				SchoolPlan:     "Private Academy",
				SecondaryTrack: "STEM",
				DevFocus:       "STEM & Engineering",
				EarnedDegrees:  []string{"Bachelor's"},
				InitialRole:    "Software Engineer",
				SpouseName:     "Liam Weber",
				ChildrenNames:  []string{"Noah Vance"},
			},
		},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, voice := range []chronicle.VoiceMode{chronicle.VoiceThirdPerson, chronicle.VoiceFirstPerson, chronicle.VoiceSecondPerson} {
			saga := chronicle.BuildDynastySaga(1301, lang, voice, clock, bundle.Catalog, "", members, resolve, func(r kernel.TextRef, _ kernel.Tick) string { return r.Key }, nil)
			if saga.Generations != 3 || saga.Scope != chronicle.ScopeDynastySaga {
				t.Fatalf("unexpected saga metadata (%s/%s): gens=%d scope=%q", lang, voice, saga.Generations, saga.Scope)
			}
			hasPreHistory := false
			hasJournalDelta := false
			for _, ch := range saga.Chapters {
				if ch.IsPreHistory {
					hasPreHistory = true
				}
				for _, h := range ch.Highlights {
					if strings.Contains(h.Label, "Δ") {
						hasJournalDelta = true
					}
				}
			}
			if !hasPreHistory {
				t.Fatalf("expected synthesized Before the Mantle pre-history chapter (%s/%s)", lang, voice)
			}
			if !hasJournalDelta {
				t.Fatalf("expected real JournalSnapshot delta highlights (%s/%s)", lang, voice)
			}
			md := string(chronicle.ExportMarkdown(saga))
			htmlOut := string(chronicle.ExportHTML(saga))
			if !strings.Contains(md, "**") || !strings.Contains(htmlOut, `class="highlights"`) {
				t.Fatalf("expected highlights rendered in MD and HTML (%s/%s)", lang, voice)
			}
		}
	}
}

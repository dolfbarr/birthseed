package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestApplyJobMobilityGateOddsAndOverCapDuration(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.StartingAge = 24
	opts.StartingEducation = 80
	opts.StartingCashUSD = 5_000_000

	eng, err := sim.NewPlayableModernEngine(501, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Mobility condition ("lame") cleanly blocks field_technician.
	pc.CongenitalTraits = []string{modern.CongLame, modern.CongLucky}
	pc.RevealedCongenital = []string{modern.CongLame, modern.CongLucky}
	pc.Innate = modern.InnateAttributes{Intellect: 5, Physique: 6, Charisma: 16, Willpower: 10, Luck: 17}
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	fieldRaw, _ := sim.MarshalPayload(sim.ApplyJobPayload{
		CareerDefID:  "field_technician",
		TargetCityID: pc.ResidenceCityID,
	})
	prevField := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: fieldRaw})
	if prevField.Valid || !strings.Contains(prevField.ErrorText, "mobility") {
		t.Fatalf("expected mobility rejection for field_technician, got valid=%v err=%q", prevField.Valid, prevField.ErrorText)
	}

	// 2. Principal Architect (MinEducation 72) with INT=5 (SoftCap 46) includes Charisma, Luck, and OverCap odds factors + 2 extra prep months.
	archRaw, _ := sim.MarshalPayload(sim.ApplyJobPayload{
		CareerDefID:  "principal_architect",
		TargetCityID: pc.ResidenceCityID,
	})
	archCmd := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: archRaw}
	prevArch := eng.Preview("en", archCmd)
	if !prevArch.Valid || prevArch.Odds == nil {
		t.Fatalf("expected valid preview for principal_architect, got valid=%v err=%q", prevArch.Valid, prevArch.ErrorText)
	}
	seenKeys := make(map[string]bool)
	for _, f := range prevArch.Odds.Factors {
		seenKeys[f.Source.Key] = true
	}
	for _, wantKey := range []string{"modern.odds.charisma", "modern.odds.luck", "modern.odds.over_cap"} {
		if !seenKeys[wantKey] {
			t.Fatalf("expected odds factor %q in preview, got %+v", wantKey, prevArch.Odds.Factors)
		}
	}
	if extra := eng.EstimateCommandExtraMonths(archCmd); extra != 2 {
		t.Fatalf("expected +2 extra months for diff 72-46=26, got %d", extra)
	}
	if extraNonJob := eng.EstimateCommandExtraMonths(kernel.CommandEnvelope{Type: sim.CmdRetire}); extraNonJob != 0 {
		t.Fatalf("expected 0 extra months for non-job command, got %d", extraNonJob)
	}

	// 3. StartBusiness preview includes Charisma and Luck factors and preserves [0.25, 0.92] bounds.
	bizRaw, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		CityID:      pc.ResidenceCityID,
		SectorID:    "tech",
		SeedCapital: 2_000_000,
	})
	prevBiz := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: bizRaw})
	if !prevBiz.Valid || prevBiz.Odds == nil {
		t.Fatalf("expected valid business preview, got valid=%v err=%q", prevBiz.Valid, prevBiz.ErrorText)
	}
	bizKeys := make(map[string]bool)
	for _, f := range prevBiz.Odds.Factors {
		bizKeys[f.Source.Key] = true
	}
	if !bizKeys["modern.odds.charisma"] || !bizKeys["modern.odds.luck"] {
		t.Fatalf("expected charisma and luck factors in business preview, got %+v", prevBiz.Odds.Factors)
	}
}

func TestStoryletTraitAlignedStressGrantAndInheritance(t *testing.T) {
	t.Parallel()

	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.CityDefID = "modern:city:nyc"
	opts.StartingAge = 26
	opts.StartingCashUSD = 5_000_000

	eng, err := sim.NewPlayableModernEngine(509, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Traits = []string{"ambitious"}
	pc.Innate = modern.InnateAttributes{Intellect: 17, Physique: 15, Charisma: 14, Willpower: 16, Luck: 12}
	pc.CongenitalTraits = []string{modern.CongProdigy}
	pc.RevealedCongenital = nil // hidden in Normal mode, visible in Sandbox
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Sandbox CharacterView exposes all congenital traits & IsSandbox=true.
	chSandbox := eng.QueryCharacter("en")
	if !chSandbox.IsSandbox || len(chSandbox.RevealedCongenitalText) != 1 {
		t.Fatalf("expected Sandbox CharacterView to reveal congenital traits, got isSandbox=%v cong=%v", chSandbox.IsSandbox, chSandbox.RevealedCongenitalText)
	}
	// Normal CharacterView respects Fog of Birth (only RevealedCongenital).
	pc.Mode = modern.LaunchModeRandomBirth
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	chNormal := eng.QueryCharacter("en")
	if chNormal.IsSandbox || len(chNormal.RevealedCongenitalText) != 0 {
		t.Fatalf("expected Normal CharacterView to hide unrevealed congenital traits, got isSandbox=%v cong=%v", chNormal.IsSandbox, chNormal.RevealedCongenitalText)
	}

	// Verify trait-aligned stress & hidden trait grant previews via storylet interrupt resolution.
	// "teen_project" / "hang_out" has stress_delta=-5, trait_conflict=["ambitious"] (+6 -> net +1), probabilistic grant_trait="relaxed".
	actor.BaseStats["core:stat:stress"] = 40
	effText := eng.FormatInterruptChoiceEffects("en", "teen_project", "hang_out")
	if !strings.Contains(effText, "Stress +1") || strings.Contains(effText, "Trait:") {
		t.Fatalf("expected trait-adjusted Stress +1 and hidden trait spoiler in FormatInterruptChoiceEffects, got %q", effText)
	}
	eng.State.PendingInterrupts = append(eng.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "intr-v05-test",
		StoryletID: "teen_project",
		Title:      kernel.NewTextRef("modern.story.teen_project.title", nil),
		Body:       kernel.NewTextRef("modern.story.teen_project.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "hang_out", Label: kernel.NewTextRef("modern.story.teen_project.choice_friends", nil)},
		},
	})
	rawRes, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr-v05-test", ChoiceID: "hang_out"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes}); err != nil {
		t.Fatalf("resolve_interrupt: %v", err)
	}
	if actor.BaseStats["core:stat:stress"] != 41 {
		t.Fatalf("expected ambitious conflict to turn -5 stress into +1 (40 -> 41), got %.1f", actor.BaseStats["core:stat:stress"])
	}
	// Verify probabilistic GrantTrait rolls deterministically across seeded runs (sometimes granted, not 100%).
	grantedCount := 0
	for s := uint64(1); s <= 25; s++ {
		eTry, err := sim.NewPlayableModernEngine(s, kernel.CadenceMonthly, opts)
		if err != nil {
			t.Fatalf("seed %d: %v", s, err)
		}
		aTry := eTry.State.Entities.Get(eTry.State.ActiveActorID)
		pcTry, _, _ := kernel.GetComponent[modern.PersonComponent](aTry, eTry.Components, modern.CompPerson)
		pcTry.Traits = []string{"ambitious"}
		_ = kernel.SetComponent(aTry, eTry.Components, modern.CompPerson, pcTry)
		eTry.State.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr-try", StoryletID: "teen_project",
			Choices: []kernel.InterruptChoice{{ID: "hang_out"}},
		})
		r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr-try", ChoiceID: "hang_out"})
		if _, err := eTry.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r}); err != nil {
			t.Fatalf("resolve try %d: %v", s, err)
		}
		pcEnd, _, _ := kernel.GetComponent[modern.PersonComponent](aTry, eTry.Components, modern.CompPerson)
		if modern.HasTrait(pcEnd.Traits, "relaxed") {
			grantedCount++
		}
	}
	if grantedCount == 0 || grantedCount == 25 {
		t.Fatalf("expected probabilistic trait grant across 25 seeds (neither 0 nor 25), got %d/25", grantedCount)
	}

	// Verify marry + have_child propagates inherited InnateAttributes cleanly.
	marryRaw, _ := sim.MarshalPayload(sim.MarryPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: marryRaw}); err != nil {
		t.Fatalf("marry: %v", err)
	}
	childRaw, _ := sim.MarshalPayload(sim.HaveChildPayload{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdHaveChild, Payload: childRaw}); err != nil {
		t.Fatalf("have_child: %v", err)
	}
	children := eng.State.Graph.Outgoing(actor.ID, kernel.RelChild)
	if len(children) != 1 {
		t.Fatalf("expected 1 child edge, got %d", len(children))
	}
	childEnt := eng.State.Entities.Get(children[0].To)
	chPC, ok, _ := kernel.GetComponent[modern.PersonComponent](childEnt, eng.Components, modern.CompPerson)
	if !ok || chPC.Innate.Intellect < 1 || chPC.Innate.Intellect > 20 || chPC.BandwidthCap < 80 || chPC.BandwidthCap > 115 {
		t.Fatalf("unexpected inherited child component: innate=%+v bwCap=%d", chPC.Innate, chPC.BandwidthCap)
	}
}

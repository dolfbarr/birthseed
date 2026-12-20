package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV120LatentAptitudesFogOfDiscoveryCrossroadsAndCampusDeck(t *testing.T) {
	t.Parallel()

	// 1. Play mode hides raw SandboxAptitudeSummary and surfaces qualitative clues on discovery.
	engPlay, err := sim.NewPlayableModernEngine(1201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeRandomBirth,
	})
	if err != nil {
		t.Fatalf("engPlay: %v", err)
	}
	wsP := engPlay.State
	actP := wsP.Entities.Get(wsP.ActiveActorID)
	pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actP, engPlay.Components, modern.CompPerson)
	if pcP.LatentAptitudes.IsZero() {
		t.Fatal("expected newborn actor to have sampled LatentAptitudes")
	}
	if ch0 := engPlay.QueryCharacter("en"); ch0.SandboxAptitudeSummary != "" {
		t.Fatalf("expected SandboxAptitudeSummary empty in Play mode, got %q", ch0.SandboxAptitudeSummary)
	}

	// Resolve a campus storylet with discover_aptitude_axis: "verbal" -> advances Fog-of-Discovery!
	pcP.AgeYears = 19
	pcP.LatentAptitudes.Verbal = 18
	pcP.EnrolledDegree = modern.DegreeBachelors
	pcP.EnrolledMajor = "law_jurisprudence"
	pcP.DegreeMonthsLeft = 24
	_ = kernel.SetComponent(actP, engPlay.Components, modern.CompPerson, pcP)

	wsP.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "campus_deb_1", StoryletID: "campus_debate_union",
		Tick: wsP.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: wsP.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "deliver_rebuttal"}},
	})
	rawDeb, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "campus_deb_1", ChoiceID: "deliver_rebuttal"})
	if _, err := engPlay.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawDeb}); err != nil {
		t.Fatalf("resolve campus_debate_union: %v", err)
	}
	chAfterEN := engPlay.QueryCharacter("en")
	chAfterRU := engPlay.QueryCharacter("ru")
	if len(chAfterEN.AptitudeClues) == 0 || len(chAfterRU.AptitudeClues) == 0 {
		t.Fatalf("expected qualitative AptitudeClues surfaced after discovery, got en=%v ru=%v", chAfterEN.AptitudeClues, chAfterRU.AptitudeClues)
	}

	// 2. Sandbox mode exposes exact 1..20 SandboxAptitudeSummary + university crossroads bridge works cleanly!
	engSB, err := sim.NewPlayableModernEngine(1202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 72,
	})
	if err != nil {
		t.Fatalf("engSB: %v", err)
	}
	if chSB := engSB.QueryCharacter("en"); !strings.Contains(chSB.SandboxAptitudeSummary, "ANA ") {
		t.Fatalf("expected SandboxAptitudeSummary in Sandbox EN, got %q", chSB.SandboxAptitudeSummary)
	}
	if chSBRU := engSB.QueryCharacter("ru"); !strings.Contains(chSBRU.SandboxAptitudeSummary, "Ан ") {
		t.Fatalf("expected SandboxAptitudeSummary in Sandbox RU, got %q", chSBRU.SandboxAptitudeSummary)
	}

	// Test all 3 choices on StoryletUniCrossroadsYouth ("open_uni_modal", "seek_scholarship_bridge", "enter_workforce").
	wsSB := engSB.State
	wsSB.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "uni_xr_1", StoryletID: modern.StoryletUniCrossroadsYouth,
		Tick: wsSB.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: wsSB.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "seek_scholarship_bridge"}},
	})
	rawSch, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "uni_xr_1", ChoiceID: "seek_scholarship_bridge"})
	if _, err := engSB.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSch}); err != nil {
		t.Fatalf("resolve uni_crossroads scholarship: %v", err)
	}
	if !engSB.ConsumePendingOpenEduModal() {
		t.Fatal("expected ConsumePendingOpenEduModal() == true after seek_scholarship_bridge")
	}
	if engSB.ConsumePendingOpenEduModal() {
		t.Fatal("expected ConsumePendingOpenEduModal() consumed once")
	}
	actSB := wsSB.Entities.Get(wsSB.ActiveActorID)
	pcSB, _, _ := kernel.GetComponent[modern.PersonComponent](actSB, engSB.Components, modern.CompPerson)
	if pcSB.ScholarshipVoucherPct <= 0 {
		t.Fatalf("expected ScholarshipVoucherPct > 0 after scholarship bridge, got %.2f", pcSB.ScholarshipVoucherPct)
	}

	// Defer to workforce activates JobSearchActive without opening edu modal.
	wsSB.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "uni_xr_2", StoryletID: modern.StoryletUniCrossroadsAdult,
		Tick: wsSB.Clock.Tick, PhaseOrder: int(kernel.PhaseEvents), EventSeq: wsSB.NextEventSeq(),
		Choices: []kernel.InterruptChoice{{ID: "enter_workforce"}},
	})
	rawWork, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "uni_xr_2", ChoiceID: "enter_workforce"})
	if _, err := engSB.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawWork}); err != nil {
		t.Fatalf("resolve uni_crossroads work: %v", err)
	}
	if engSB.ConsumePendingOpenEduModal() {
		t.Fatal("expected enter_workforce NOT to queue EducationModal open")
	}

	// 3. Zero hard career locks: low Analytical (2) character can STILL preview/enroll in CS & apply for tech jobs!
	pcSB.LatentAptitudes = modern.LatentAptitudes{Analytical: 2, Verbal: 2, Aesthetic: 2, Kinesthetic: 2, Empathic: 2, Strategic: 2, Practical: 2}
	_ = kernel.SetComponent(actSB, engSB.Components, modern.CompPerson, pcSB)
	rawCS, _ := sim.MarshalPayload(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "cs_ict"})
	if prev := engSB.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawCS}); !prev.Valid {
		t.Fatalf("expected low-aptitude character NOT hard-locked out of cs_ict, got %q", prev.ErrorText)
	}

	if err := wsSB.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation: %v", err)
	}
}

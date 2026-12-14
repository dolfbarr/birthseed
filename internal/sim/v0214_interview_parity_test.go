package sim

import (
	"math"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV0214ApplyJobPreviewVsPanelParity(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(21401, kernel.CadenceMonthly, LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       28,
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{
		Tier:        modern.DegreeBachelors,
		MajorID:     "cs_ict",
		CountryISO3: "DEU",
		GradTick:    0,
	}}
	pc.CriminalRecord = []modern.ConvictionRecord{{
		ID:            "misd_1",
		OffenseID:     "petty_theft",
		Class:         modern.OffenseClassMisdemeanor,
		CountryISO3:   "DEU",
		ConvictedTick: 0,
	}}
	pc.LanguageFluencies = map[string]float64{} // Missing German fluency triggers lang_barrier in DEU
	pc.UnionActive = true
	pc.UnionSectorID = "tech"
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("SetComponent person: %v", err)
	}

	raw, _ := MarshalPayload(ApplyJobPayload{
		CareerDefID:  "junior_developer",
		TargetCityID: pc.ResidenceCityID,
	})
	env := kernel.CommandEnvelope{Type: CmdApplyJob, Payload: raw}
	prev := eng.Preview("en", env)
	if !prev.Valid || prev.Odds == nil {
		t.Fatalf("expected valid CmdApplyJob preview with odds, got valid=%v err=%q", prev.Valid, prev.ErrorText)
	}

	seen := map[string]bool{}
	for _, f := range prev.Odds.Factors {
		seen[f.Source.Key] = true
	}
	for _, reqKey := range []string{"modern.odds.criminal_record", "modern.odds.lang_barrier", "modern.odds.union_member"} {
		if !seen[reqKey] {
			t.Fatalf("expected Preview factor %s, got %+v", reqKey, prev.Odds.Factors)
		}
	}

	// Verify Stage 2 Panel input calculation computes identical baseline odds before pitch alignment.
	cdef := eng.Bundle.Careers["junior_developer"]
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	activeTags := eng.actorActiveCredTags(ws, actor, "DEU")
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, "DEU")
	mm := modern.EvaluateCareerMajorMatch(cdef, pc.EarnedDegrees, pc.Degrees, "DEU", hasMeister)
	expMatch := modern.EvaluateCareerExperienceMatch(cdef, pc.CareerHistory, activeCar, pc.EarnedDegrees, pc.Degrees, activeTags, "DEU", hasMeister, ws.Clock.Tick)
	_, crimDelta := modern.EvaluateCriminalCareerImpact(pc.CriminalRecord, cdef.SectorID, cdef.Rung, false)
	langDelta := modern.ForeignJobLanguageLogDelta(pc.LanguageFluencies, "DEU", cdef.SectorID)
	unionBonus := modern.UnionInterviewBonus(pc.UnionActive, pc.UnionSectorID, cdef.SectorID)
	agg := eng.itemAggregateEffects(ws, actor.ID)
	extraCred := agg.NetworkingBonus + modern.HobbyCareerExtraCredBonus(eng.actorHobbies(ws, actor), cdef)
	unemp := ws.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:unemployment"]

	panelZero := eng.computeInterviewOdds(modern.InterviewOddsInput{
		Edu:                ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true),
		Rep:                ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true),
		Unemp:              unemp,
		Career:             cdef,
		RemoteTier:         modern.RemoteOnsite,
		ChronicBurnout:     pc.ChronicBurnout,
		Innate:             pc.Innate,
		CongenitalTraits:   pc.CongenitalTraits,
		EarnedTraits:       pc.EarnedTraits,
		MajorMatch:         mm,
		ExpMatch:           expMatch,
		CredBonus:          eng.careerCredentialBonus(cdef, activeTags) + extraCred,
		PublicationsCount:  pc.PublicationsCount,
		UniTierHiringDelta: modern.UniTierHiringDeltaForWorkISO(pc.EarnedDegrees, cdef.Rung, "DEU"),
		VeteranHiringBonus: modern.VeteranInterviewBonus(actor.Tags, "DEU", cdef.TrackID),
		CriminalLogDelta:   crimDelta,
		LanguageLogDelta:   langDelta,
		UnionBonus:         unionBonus,
	})
	if math.Abs(panelZero.FinalOdds-prev.Odds.FinalOdds) > 1e-12 {
		t.Fatalf("Preview vs Panel parity drift: preview=%.12f panelZero=%.12f", prev.Odds.FinalOdds, panelZero.FinalOdds)
	}

	// Execute full 2-tick interview trajectory through Stage 2 Panel without panic/conservation drift.
	if _, err := eng.Apply(env); err != nil {
		t.Fatalf("Apply CmdApplyJob: %v", err)
	}
	for step := 0; step < 3; step++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", step, err)
		}
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			choice := intr.Choices[len(intr.Choices)-1].ID
			if intr.StoryletID == modern.StoryletJobInterviewScreen {
				choice = "wing_it"
			} else if intr.StoryletID == modern.StoryletJobInterviewPanel {
				choice = "steady_textbook"
			}
			rPay, _ := MarshalPayload(ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveInterrupt, Payload: rPay}); err != nil {
				t.Fatalf("resolve interrupt %s: %v", intr.StoryletID, err)
			}
		}
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

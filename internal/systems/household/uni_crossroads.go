package household

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CheckUniCrossroads evaluates OECD/UNESCO class-stratified post-secondary university prompts
// for school-leavers (ages 17..22) and working-age second-chance adults (ages 23..35) who are
// not currently enrolled in a degree and do not yet hold a Bachelor's/Professional/PhD degree.
func CheckUniCrossroads(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) bool {
	ws := ctx.State
	if ent == nil || !ent.Alive || ent.ID != ws.ActiveActorID {
		return false
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.Retired || modern.IsInFullTimeConscription(pc.Conscription) {
		return false
	}
	if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
		return false
	}
	if modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", cc.ISO3, false) ||
		modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", cc.ISO3, false) {
		return false
	}
	if pc.AgeYears < 17 || pc.AgeYears > 35 || pc.UniCrossroadsCount >= 2 {
		return false
	}
	// Evaluate on quarterly cadence after initial 6-month spawn grace so tick-1 coming-of-age / sandbox starts stay clean.
	if ws.Clock.Tick < 6 || ws.Clock.Tick%3 != 0 {
		return false
	}
	// Do not overlap with another pending interrupt on the same tick.
	if len(ws.PendingInterrupts) > 0 {
		return false
	}

	isAdult := pc.AgeYears >= 23
	if !isAdult && pc.SecondaryEnrolled {
		return false
	}
	storyletID := modern.StoryletUniCrossroadsYouth
	if isAdult {
		storyletID = modern.StoryletUniCrossroadsAdult
	}
	if ws.StoryletCooldowns != nil && ws.StoryletCooldowns[storyletID] > ws.Clock.Tick {
		return false
	}

	famClass := pc.FamilyWealthClass
	if famClass == "" {
		famClass = modern.FamilyClassMiddleClass
	}
	pAnnual := modern.UniCrossroadsAnnualProb(famClass, isAdult)
	// Modulate modestly by national tertiary enrollment context (centered around 0.55).
	if cc.TertiaryEnrollRate > 0 {
		pAnnual = kernel.Clamp(pAnnual*(0.75+0.45*cc.TertiaryEnrollRate), 0.05, 0.95)
	}
	pQuarter := 1.0 - math.Pow(1.0-pAnnual, 1.0/4.0)
	rng := kernel.SplitRNG(ws.Seed, "uni_crossroads", ent.ID, ws.Clock.Tick)
	if rng.Float64() >= pQuarter {
		return false
	}

	if ws.StoryletCooldowns == nil {
		ws.StoryletCooldowns = make(map[string]kernel.Tick)
	}
	ws.StoryletCooldowns[storyletID] = ws.Clock.Tick + 36
	pc.UniCrossroadsCount++

	titleKey := "modern.story.uni_crossroads_youth.title"
	bodyKey := "modern.story.uni_crossroads_youth.body"
	if isAdult {
		titleKey = "modern.story.uni_crossroads_adult.title"
		bodyKey = "modern.story.uni_crossroads_adult.body"
	}
	_ = city
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", storyletID, ws.Clock.Tick, pc.UniCrossroadsCount),
		StoryletID: storyletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef(titleKey, nil),
		Body:       kernel.NewTextRef(bodyKey, nil),
		Choices: []kernel.InterruptChoice{
			{ID: "open_uni_modal", Label: kernel.NewTextRef("modern.story.uni_crossroads.choice_apply", nil)},
			{ID: "seek_scholarship_bridge", Label: kernel.NewTextRef("modern.story.uni_crossroads.choice_scholarship", nil)},
			{ID: "enter_workforce", Label: kernel.NewTextRef("modern.story.uni_crossroads.choice_work", nil)},
		},
	})
	return true
}

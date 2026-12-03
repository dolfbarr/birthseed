package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
	"worldline/internal/statsdb"
)

// v0.6 Structured Education, Child Schooling & Tiered Campaign commands.
const (
	CmdEnrollEducation = "enroll_education"
	CmdSetChildSchool  = "set_child_school"
	CmdRunCampaign     = "run_campaign"
)

func (e *Engine) registerEducationCommands() {
	e.RegisterCommand(CmdEnrollEducation, &enrollEducationHandler{eng: e})
	e.RegisterCommand(CmdSetChildSchool, &setChildSchoolHandler{eng: e})
	e.RegisterCommand(CmdRunCampaign, &runCampaignHandler{eng: e})
}

// --- 1. EnrollEducation (night_school | secondary_track | degree: vocational/bachelors/mba/phd) ---

type EnrollEducationPayload struct {
	Kind       string `json:"kind"`                  // "night_school", "secondary_track", "degree"
	Track      string `json:"track,omitempty"`       // for secondary_track: stem, economics, humanities, trades, athletics
	DegreeTier string `json:"degree_tier,omitempty"` // for degree: vocational, bachelors, mba, phd
}

type enrollEducationPlan struct {
	ActorID       kernel.EntityID
	Kind          string
	Track         string
	DegreeTier    string
	DurationMo    int
	TuitionLocal  kernel.Amount
	Currency      kernel.ResourceID
	HHPoolID      kernel.EntityID
	DepthUSD      kernel.Amount
	FinalOdds     float64
	Deterministic bool
}

type enrollEducationHandler struct{ eng *Engine }

func (h *enrollEducationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnrollEducationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot enroll in education while incarcerated", ErrInvalidCommand)
	}

	switch p.Kind {
	case "night_school":
		if pc.AgeYears < 8 {
			return ActionPlan{}, fmt.Errorf("%w: night school requires age 8+ (current age %d)", ErrInvalidCommand, pc.AgeYears)
		}
		if pc.SchoolStatus == modern.SchoolStatusNightSchool {
			return ActionPlan{}, fmt.Errorf("%w: already enrolled in night school", ErrInvalidCommand)
		}
		if pc.SchoolStatus == modern.SchoolStatusEnrolled {
			return ActionPlan{}, fmt.Errorf("%w: already attending formal school", ErrInvalidCommand)
		}
		beforeRef := kernel.NewTextRef("modern.school."+defaultSchoolKey(pc.SchoolStatus), nil)
		afterRef := kernel.NewTextRef("modern.school.night_school", nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.school", nil),
				Before:    h.eng.RenderTextRef("en", beforeRef),
				After:     h.eng.RenderTextRef("en", afterRef),
				Delta:     "+0.16-0.24 Edu/mo",
				BeforeRef: &beforeRef,
				AfterRef:  &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "secondary_track":
		if pc.AgeYears < 12 || pc.AgeYears >= 18 {
			return ActionPlan{}, fmt.Errorf("%w: secondary track selection is for ages 12-17 (current age %d)", ErrInvalidCommand, pc.AgeYears)
		}
		if !modern.IsValidSecondaryTrack(p.Track) {
			return ActionPlan{}, fmt.Errorf("%w: unknown secondary track %q", ErrInvalidCommand, p.Track)
		}
		if pc.SchoolStatus == modern.SchoolStatusNotEnrolled {
			return ActionPlan{}, fmt.Errorf("%w: enroll in school or night school before selecting a track", ErrInvalidCommand)
		}
		prevTrack := pc.SecondaryTrack
		if prevTrack == "" {
			prevTrack = "none"
		}
		afterRef := kernel.NewTextRef("modern.track."+p.Track, nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.school", nil),
				Before:   prevTrack,
				After:    h.eng.RenderTextRef("en", afterRef),
				Delta:    "+2",
				AfterRef: &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Track:         p.Track,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "degree":
		if pc.AgeYears < 17 {
			return ActionPlan{}, fmt.Errorf("%w: degree programs require age 17+ (current age %d)", ErrInvalidCommand, pc.AgeYears)
		}
		spec, ok := modern.DegreeSpecFor(p.DegreeTier)
		if !ok {
			return ActionPlan{}, fmt.Errorf("%w: unknown degree tier %q", ErrInvalidCommand, p.DegreeTier)
		}
		if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
			return ActionPlan{}, fmt.Errorf("%w: already enrolled in %s (%d months remaining)", ErrInvalidCommand, pc.EnrolledDegree, pc.DegreeMonthsLeft)
		}
		if modern.HasDegree(pc.Degrees, spec.Tier) {
			return ActionPlan{}, fmt.Errorf("%w: already hold %s degree", ErrInvalidCommand, spec.Tier)
		}

		edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		discount := modern.ScholarshipDiscount(pc.Innate, pc.CongenitalTraits, edu, spec.MinEducation)
		fx := state.Ledger.FXRates[cc.Currency]
		if fx <= 0 {
			fx = 1.0
		}
		redenom := state.RedenomFactor[cc.Currency]
		if redenom <= 0 {
			redenom = 1.0
		}
		scale := cc.CPIIndex / redenom
		if scale < 0.001 {
			scale = 1.0
		}
		tuitionLocal := kernel.Amount(math.Round(float64(spec.TuitionUSD) * fx * scale * (1.0 - discount)))
		if tuitionLocal < 0 {
			tuitionLocal = 0
		}
		if tuitionLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, tuitionLocal) {
			return ActionPlan{}, fmt.Errorf("%w: insufficient funds for tuition (%s)", ErrInvalidCommand, FormatHumanMoney(tuitionLocal, h.eng.currencySymbol(cc.Currency)))
		}

		baseRate, eduD, aptD, tertD, luckD := modern.DegreeAdmissionOdds(spec, edu, pc.Innate, pc.CongenitalTraits, cc.TertiaryEnrollRate, pc.Degrees)
		factors := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.education", Delta: eduD},
			{LabelKey: "modern.odds.aptitude", Delta: aptD},
			{LabelKey: "modern.odds.tertiary_access", Delta: tertD},
		}
		if luckD != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckD})
		}
		if overPen := modern.OverCapOddsPenalty(spec.MinEducation, modern.SoftCapFor(pc.Innate.Normalized().Intellect)); overPen < 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.over_cap", Delta: overPen})
		}
		if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "education"); earnedBias != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
		}
		odds := statsdb.ComputeOdds(baseRate, factors)

		dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
		for _, f := range odds.Factors {
			dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}

		sym := h.eng.currencySymbol(cc.Currency)
		tuitionLabel := "Full Scholarship ($0)"
		if tuitionLocal > 0 {
			tuitionLabel = "-" + FormatHumanMoney(tuitionLocal, sym)
			if discount > 0 {
				tuitionLabel += " (50% scholarship)"
			}
		}
		degName := h.eng.RenderTextRef("en", kernel.NewTextRef("modern.degree."+spec.Tier, nil))
		stressBefore := actor.BaseStats["core:stat:stress"]
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+3, 0, 100)),
				Delta:  "+3",
			}},
			Odds: &wire.OddsBreakdownDTO{
				BaseRate:      odds.BaseRate,
				Factors:       dtoFactors,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
			OnSuccess: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  fmt.Sprintf("%s (%s)", degName, FormatHumanDuration(spec.DurationMonths, "en")),
				Delta:  tuitionLabel,
			}},
			OnFailure: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  "Not admitted",
				Delta:  "Tuition refunded (try again next cycle)",
			}},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				DegreeTier:    spec.Tier,
				DurationMo:    spec.DurationMonths,
				TuitionLocal:  tuitionLocal,
				Currency:      cc.Currency,
				HHPoolID:      cc.HouseholdPoolID,
				DepthUSD:      city.MonthlyDepthUSD,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
		}, nil

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown enroll_education kind %q", ErrInvalidCommand, p.Kind)
	}
}

func (h *enrollEducationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enrollEducationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enroll_education plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	switch p.Kind {
	case "night_school":
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.night_school_enrolled", nil), nil)
		return nil

	case "secondary_track":
		pc.SecondaryTrack = p.Track
		switch p.Track {
		case modern.TrackAthletics:
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+2, 0, 100)
		case modern.TrackTrades:
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		default:
			actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.secondary_track_set", map[string]kernel.ParamValue{
			"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+p.Track, nil)),
		}), nil)
		return nil

	case "degree":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		if ws.RNG.Float64() >= p.FinalOdds {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_rejected", map[string]kernel.ParamValue{
				"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+p.DegreeTier, nil)),
			}), nil)
			return nil
		}
		if p.TuitionLocal > 0 && p.HHPoolID != 0 {
			depth := p.DepthUSD
			if depth <= 0 {
				depth = 1_000_000_000
			}
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.TuitionLocal, depth, "edu:tuition"); err != nil {
				return err
			}
		}
		pc.EnrolledDegree = p.DegreeTier
		pc.DegreeMonthsLeft = p.DurationMo
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_enrolled", map[string]kernel.ParamValue{
			"Degree":   kernel.RefParam(kernel.NewTextRef("modern.degree."+p.DegreeTier, nil)),
			"Duration": kernel.StrParam(FormatHumanDuration(p.DurationMo, "en")),
		}), nil)
		return nil
	}
	return nil
}

func defaultSchoolKey(status string) string {
	if status == "" {
		return modern.SchoolStatusNotYet
	}
	return status
}

// --- 2. SetChildSchool (public | tutored | private schooling plan for a living minor child) ---

type SetChildSchoolPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Plan    string          `json:"plan"` // "public", "tutored", "private"
}

type setChildSchoolPlan struct {
	ActorID     kernel.EntityID
	ChildID     kernel.EntityID
	Plan        string
	MonthlyCost kernel.Amount
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	RemainingMo int
}

type setChildSchoolHandler struct{ eng *Engine }

func (h *setChildSchoolHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildSchoolPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if !modern.IsValidChildSchoolPlan(p.Plan) {
		return ActionPlan{}, fmt.Errorf("%w: unknown child school plan %q", ErrInvalidCommand, p.Plan)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: entity %d is not a child of active character", ErrInvalidCommand, p.ChildID)
	}
	childEnt := state.Entities.Get(p.ChildID)
	if childEnt == nil || !childEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: child %d not alive", ErrInvalidCommand, p.ChildID)
	}
	cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](childEnt, h.eng.Components, modern.CompPerson)
	if !ok || cpc.AgeYears >= 18 {
		return ActionPlan{}, fmt.Errorf("%w: child school plan applies to minor children (< 18)", ErrInvalidCommand)
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costMult := modern.ChildSchoolPlanCostMult(p.Plan)
	monthlyCost := kernel.Amount(0)
	if costMult > 0 {
		monthlyCost, _ = kernel.MulDiv(scaledWage, int64(math.Round(costMult*10_000)), 10_000)
		if monthlyCost < 100 {
			monthlyCost = 100
		}
	}
	remMo := (18 - cpc.AgeYears) * 12
	if remMo < 12 {
		remMo = 12
	}
	prevPlan := cpc.ChildSchoolPlan
	if prevPlan == "" {
		prevPlan = modern.ChildSchoolPublic
	}
	sym := h.eng.currencySymbol(cc.Currency)
	costStr := "Free"
	if monthlyCost > 0 {
		costStr = "-" + FormatHumanMoney(monthlyCost, sym) + "/mo"
	}
	beforeRef := kernel.NewTextRef("modern.child_school."+prevPlan, nil)
	afterRef := kernel.NewTextRef("modern.child_school."+p.Plan, nil)
	return ActionPlan{
		CommandType: CmdSetChildSchool,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.school", nil),
			Before:    h.eng.RenderTextRef("en", beforeRef),
			After:     h.eng.RenderTextRef("en", afterRef),
			Delta:     costStr,
			BeforeRef: &beforeRef,
			AfterRef:  &afterRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildSchoolPlan{
			ActorID:     actor.ID,
			ChildID:     p.ChildID,
			Plan:        p.Plan,
			MonthlyCost: monthlyCost,
			Currency:    cc.Currency,
			HHPoolID:    cc.HouseholdPoolID,
			RemainingMo: remMo,
		},
	}, nil
}

func (*setChildSchoolHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildSchoolPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_child_school plan", ErrInvalidCommand)
	}
	ws := ctx.State
	childEnt := ws.Entities.Get(p.ChildID)
	cpc, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, ctx.Components, modern.CompPerson)
	cpc.ChildSchoolPlan = p.Plan
	if err := kernel.SetComponent(childEnt, ctx.Components, modern.CompPerson, cpc); err != nil {
		return err
	}

	// Replace any existing child_school tuition contract for this child cleanly.
	contractKind := fmt.Sprintf("child_school:%d", p.ChildID)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == p.ActorID && c.Kind == contractKind {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	if p.MonthlyCost > 0 && p.HHPoolID != 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      contractKind,
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyCost,
			OnDefault: kernel.DefaultCancel,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.RemainingMo),
			Active:    true,
		})
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_school_plan", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(p.ChildID),
		"Plan":  kernel.RefParam(kernel.NewTextRef("modern.child_school."+p.Plan, nil)),
	}), nil)
	return nil
}

// --- 3. RunCampaign (Job Hunt or Venture Pitch -> 3 tiered Likely / Stretch / Dream Opportunities) ---

type RunCampaignPayload struct {
	Kind string `json:"kind"` // "job_hunt" or "venture_pitch"
}

type runCampaignPlan struct {
	ActorID    kernel.EntityID
	CityID     kernel.EntityID
	Kind       string
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	CostLocal  kernel.Amount
	DepthUSD   kernel.Amount
	ScaledWage kernel.Amount
}

type runCampaignHandler struct{ eng *Engine }

func (h *runCampaignHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RunCampaignPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
	}
	if p.Kind != "job_hunt" && p.Kind != "venture_pitch" {
		return ActionPlan{}, fmt.Errorf("%w: unknown campaign kind %q", ErrInvalidCommand, p.Kind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: campaigns require age 18+", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot run campaigns while incarcerated", ErrInvalidCommand)
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costLocal := kernel.Amount(0)
	if p.Kind == "venture_pitch" {
		costLocal, _ = kernel.MulDiv(scaledWage, 10, 100)
		if costLocal < 100 {
			costLocal = 100
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, fmt.Errorf("%w: insufficient funds for venture pitch campaign", ErrInvalidCommand)
		}
	}

	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdRunCampaign,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+5, 0, 100)),
				Delta:  "+5",
			},
			{
				Label:  kernel.NewTextRef("modern.delta.campaign", nil),
				Before: fmt.Sprintf("%d leads", len(state.Opportunities)),
				After:  "3 tiered leads",
				Delta:  "Likely / Stretch / Dream",
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: runCampaignPlan{
			ActorID:    actor.ID,
			CityID:     pc.ResidenceCityID,
			Kind:       p.Kind,
			Currency:   cc.Currency,
			HHPoolID:   cc.HouseholdPoolID,
			CostLocal:  costLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			ScaledWage: scaledWage,
		},
	}, nil
}

func (*runCampaignHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(runCampaignPlan)
	if !ok {
		return fmt.Errorf("%w: invalid run_campaign plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "campaign:outreach"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)

	// Keep pinned opportunities while replacing unpinned slots with fresh Likely / Stretch / Dream leads.
	var pinned []kernel.Opportunity
	for _, o := range ws.Opportunities {
		if o.Pinned {
			pinned = append(pinned, o)
		}
	}

	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}
	expiry := ws.Clock.Tick + 5
	var generated []kernel.Opportunity
	if p.Kind == "job_hunt" {
		edu := actor.BaseStats["core:stat:education"]
		currentRung := 0
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			currentRung = car.Rung
		}
		// Refresh active Job Search Board on PersonComponent with 6 freshly discovered rung- & degree-gated vacancies!
		searchRNG := kernel.SplitRNG(ws.Seed, "job_search", p.ActorID, ws.Clock.Tick)
		pc.JobBoardDefIDs = modern.BuildJobSearchBoard(edu, pc.Degrees, pc.CongenitalTraits, currentRung, searchRNG)
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

		likelyRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierLikely, int(ws.Clock.Tick))
		stretchRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierStretch, int(ws.Clock.Tick)+1)
		if len(pc.JobBoardDefIDs) >= 4 {
			likelyRole = pc.JobBoardDefIDs[0]
			stretchRole = pc.JobBoardDefIDs[3]
		}
		likelyParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+likelyRole, nil)),
		}
		stretchParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+stretchRole, nil)),
		}
		dreamKind := "research_fellowship"
		dreamCat := modern.OppCatCareer
		if modern.HasTrait(pc.Traits, "gregarious") || modern.HasTrait(pc.CongenitalTraits, modern.CongCharming) {
			dreamKind = "expat_posting"
			dreamCat = modern.OppCatLife
		}
		generated = []kernel.Opportunity{
			{
				ID:          fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:        "job_offer",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierLikely,
				CareerDefID: likelyRole,
				Title:       kernel.NewTextRef("modern.opp.job_offer.title", likelyParams),
				Detail:      kernel.NewTextRef("modern.opp.job_offer.detail", likelyParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			},
			{
				ID:          fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:        "headhunter_pitch",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierStretch,
				CareerDefID: stretchRole,
				Title:       kernel.NewTextRef("modern.opp.headhunter_pitch.title", stretchParams),
				Detail:      kernel.NewTextRef("modern.opp.headhunter_pitch.detail", stretchParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:      dreamKind,
				Category:  dreamCat,
				Tier:      modern.OppTierDream,
				Title:     kernel.NewTextRef("modern.opp."+dreamKind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+dreamKind+".detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     0,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
		}
	} else {
		microPrice, _ := kernel.MulDiv(p.ScaledWage, 20, 100)
		coPrice, _ := kernel.MulDiv(p.ScaledWage, 75, 100)
		franPrice, _ := kernel.MulDiv(p.ScaledWage, 350, 100)
		generated = []kernel.Opportunity{
			{
				ID:        fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:      "micro_venture",
				Category:  modern.OppCatBusiness,
				Tier:      modern.OppTierLikely,
				Title:     kernel.NewTextRef("modern.opp.micro_venture.title", params),
				Detail:    kernel.NewTextRef("modern.opp.micro_venture.detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     microPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:      "cofounder_pitch",
				Category:  modern.OppCatBusiness,
				Tier:      modern.OppTierStretch,
				Title:     kernel.NewTextRef("modern.opp.cofounder_pitch.title", params),
				Detail:    kernel.NewTextRef("modern.opp.cofounder_pitch.detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     coPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:      "franchise_buyout",
				Category:  modern.OppCatBusiness,
				Tier:      modern.OppTierDream,
				Title:     kernel.NewTextRef("modern.opp.franchise_buyout.title", params),
				Detail:    kernel.NewTextRef("modern.opp.franchise_buyout.detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     franPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
		}
	}

	ws.Opportunities = append(pinned, generated...)
	if len(ws.Opportunities) > 4 {
		ws.Opportunities = ws.Opportunities[:4]
	}
	campLabel := "Job Hunt"
	if p.Kind == "venture_pitch" {
		campLabel = "Venture Pitch"
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.campaign_launched", map[string]kernel.ParamValue{
		"Campaign": kernel.StrParam(campLabel),
	}), nil)
	return nil
}

package sim

import (
	"cmp"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// MinorChildRow projects one living minor child for ParentingModal and [3] People.
type MinorChildRow struct {
	ChildID            kernel.EntityID
	Name               string
	AgeYears           int
	SchoolPlan         string
	SchoolPlanText     string
	Focus              string
	FocusText          string
	Extracurriculars   []string
	ExtraTexts         []string
	ParentInvolvement  float64
	RelationshipTrust  float64
	MentorCooldownLeft int
	ObservedAptitudes  []string
	SecondaryTrackText string
}

// ParentingOverviewView aggregates all living minor children for ParentingModal.
type ParentingOverviewView struct {
	Children          []MinorChildRow
	ChildCareTier     string
	ChildCareTierText string
}

// AgingParentRow projects one living parent for ElderCareModal.
type AgingParentRow struct {
	ParentID          kernel.EntityID
	Name              string
	AgeYears          int
	SameCity          bool
	CityName          string
	MobilityTier      int
	CognitiveTier     int
	CareNeed          string
	CareNeedText      string
	CareMode          string
	CareModeText      string
	CareQuality       float64
	MonthlyCostText   string
	RelationshipTrust float64
}

// ReciprocalOfferView projects an adult child's elder-care offer.
type ReciprocalOfferView struct {
	ChildID      kernel.EntityID
	ChildName    string
	Mode         string
	ModeText     string
	CostSharePct int
	Accepted     bool
}

// ElderCareOverviewView aggregates per-parent caregiving and protagonist self elder care.
type ElderCareOverviewView struct {
	Parents          []AgingParentRow
	HasLivingSibling bool
	ActorAge         int
	MobilityTier     int
	CognitiveTier    int
	CareNeed         string
	CareNeedText     string
	PhysioActive     bool
	SelfCareMode     string
	SelfCareModeText string
	SelfCareCostText string
	SelfCareQuality  float64
	ReciprocalOffer  *ReciprocalOfferView
}

// QueryParentingOverview returns all living minor children with focus, extras, involvement, and aptitude clues.
func (e *Engine) QueryParentingOverview(lang string) ParentingOverviewView {
	out := ParentingOverviewView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok {
		return out
	}
	tier := pc.ChildCareTier
	if tier == "" {
		tier = modern.ChildCareFamily
	}
	out.ChildCareTier = tier
	out.ChildCareTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.childcare."+tier, nil))

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		chEnt := ws.Entities.Get(edge.OtherEnd(actor.ID))
		if chEnt == nil || !chEnt.Alive {
			continue
		}
		cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, e.Components, modern.CompPerson)
		if !okC || cpc.AgeYears >= 18 {
			continue
		}
		plan := cpc.ChildSchoolPlan
		if plan == "" {
			plan = modern.ChildSchoolPublic
		}
		focus := modern.ChildFocusBalanced
		inv := 55.0
		var extras []string
		cdLeft := 0
		if cpc.ChildDev != nil {
			focus = modern.NormalizeChildFocus(cpc.ChildDev.Focus)
			inv = cpc.ChildDev.ParentInvolvement
			extras = append([]string(nil), cpc.ChildDev.Extracurriculars...)
			if cpc.ChildDev.LastMentoredTick > 0 && ws.Clock.Tick < cpc.ChildDev.LastMentoredTick+modern.ChildMentorCooldownTicks {
				cdLeft = int(cpc.ChildDev.LastMentoredTick + modern.ChildMentorCooldownTicks - ws.Clock.Tick)
			}
		}
		extraTexts := make([]string, 0, len(extras))
		for _, ex := range extras {
			extraTexts = append(extraTexts, e.RenderTextRef(lang, kernel.NewTextRef("modern.child_extra."+ex, nil)))
		}
		var clues []string
		lat := modern.EffectiveLatentAptitudes(cpc, ws.Seed, chEnt.ID)
		for _, ax := range modern.AllAptitudeAxes() {
			if st := cpc.AptitudeDiscovery[ax]; st != "" {
				if key := modern.AptitudeClueLocaleKey(ax, lat.Axis(ax), st); key != "" {
					clues = append(clues, e.RenderTextRef(lang, kernel.NewTextRef(key, nil)))
				}
			}
		}
		secText := ""
		if cpc.SecondaryTrack != "" {
			secText = e.RenderTextRef(lang, kernel.NewTextRef("modern.track."+cpc.SecondaryTrack, nil))
		}
		out.Children = append(out.Children, MinorChildRow{
			ChildID:            chEnt.ID,
			Name:               e.RenderTextRef(lang, chEnt.NameRef),
			AgeYears:           cpc.AgeYears,
			SchoolPlan:         plan,
			SchoolPlanText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.child_school."+plan, nil)),
			Focus:              focus,
			FocusText:          e.RenderTextRef(lang, kernel.NewTextRef("modern.child_focus."+focus, nil)),
			Extracurriculars:   extras,
			ExtraTexts:         extraTexts,
			ParentInvolvement:  inv,
			RelationshipTrust:  edge.Strength,
			MentorCooldownLeft: cdLeft,
			ObservedAptitudes:  clues,
			SecondaryTrackText: secText,
		})
	}
	slices.SortFunc(out.Children, func(a, b MinorChildRow) int {
		if c := cmp.Compare(b.AgeYears, a.AgeYears); c != 0 {
			return c
		}
		return cmp.Compare(a.ChildID, b.ChildID)
	})
	return out
}

// QueryElderCareOverview returns per-parent caregiving telemetry and protagonist self elder care state.
func (e *Engine) QueryElderCareOverview(lang string) ElderCareOverviewView {
	out := ElderCareOverviewView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSibling) {
		if sEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); sEnt != nil && sEnt.Alive {
			out.HasLivingSibling = true
			break
		}
	}

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if modern.IsEstrangedEdge(edge) {
			continue
		}
		pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID))
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
		if !okP {
			continue
		}
		phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, e.Components, modern.CompHealth)
		mode := modern.GetParentCareMode(pc, pEnt.ID)
		if !modern.IsParentElderCareEligible(ppc, phc, mode) {
			continue
		}
		var mob, cog int
		var qual float64
		if phc.ElderAutonomy != nil {
			mob = phc.ElderAutonomy.MobilityTier
			cog = phc.ElderAutonomy.CognitiveTier
			qual = phc.ElderAutonomy.ActiveCareQuality
		}
		need := modern.CareNeedTier(phc.ElderAutonomy)
		if qual == 0 {
			qual = modern.ParentCareQuality(mode)
		}
		cost := modern.ParentCareMonthlyCostForNeed(mode, phc.ElderAutonomy, scaledWage)
		costText := e.FormatDisplayMoney(cost, cc.Currency)
		cityName := ""
		if cEnt := ws.Entities.Get(ppc.ResidenceCityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		out.Parents = append(out.Parents, AgingParentRow{
			ParentID:          pEnt.ID,
			Name:              e.RenderTextRef(lang, pEnt.NameRef),
			AgeYears:          ppc.AgeYears,
			SameCity:          ppc.ResidenceCityID == 0 || ppc.ResidenceCityID == pc.ResidenceCityID,
			CityName:          cityName,
			MobilityTier:      mob,
			CognitiveTier:     cog,
			CareNeed:          need,
			CareNeedText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.elder_autonomy."+need, nil)),
			CareMode:          mode,
			CareModeText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+mode, nil)),
			CareQuality:       qual,
			MonthlyCostText:   costText,
			RelationshipTrust: edge.Strength,
		})
	}
	slices.SortFunc(out.Parents, func(a, b AgingParentRow) int {
		return cmp.Compare(a.ParentID, b.ParentID)
	})

	out.ActorAge = pc.AgeYears
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	if hc.ElderAutonomy != nil {
		out.MobilityTier = hc.ElderAutonomy.MobilityTier
		out.CognitiveTier = hc.ElderAutonomy.CognitiveTier
		out.PhysioActive = hc.ElderAutonomy.PhysioActive
		out.SelfCareQuality = hc.ElderAutonomy.ActiveCareQuality
	}
	out.CareNeed = modern.CareNeedTier(hc.ElderAutonomy)
	out.CareNeedText = e.RenderTextRef(lang, kernel.NewTextRef("modern.elder_autonomy."+out.CareNeed, nil))
	out.SelfCareMode = modern.NormalizeSelfElderCareMode(pc.SelfElderCareMode)
	out.SelfCareModeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.elder_care."+out.SelfCareMode, nil))
	if out.SelfCareQuality == 0 {
		out.SelfCareQuality = modern.SelfElderCareQuality(out.SelfCareMode, out.CareNeed)
	}
	selfCost := modern.SelfElderCareMonthlyCostLocal(out.SelfCareMode, hc.ElderAutonomy, scaledWage)
	if out.PhysioActive {
		selfCost += modern.PhysioMonthlyCostLocal(scaledWage)
	}
	out.SelfCareCostText = e.FormatDisplayMoney(selfCost, cc.Currency)

	if pc.ReciprocalCare != nil {
		chName := ""
		if chEnt := ws.Entities.Get(pc.ReciprocalCare.ChildID); chEnt != nil {
			chName = e.RenderTextRef(lang, chEnt.NameRef)
		}
		modeKey := modern.SelfElderCareFamilyHome
		switch pc.ReciprocalCare.Mode {
		case modern.ReciprocalModeCostAide:
			modeKey = modern.SelfElderCareInHomeAide
		case modern.ReciprocalModeCostFac:
			modeKey = modern.SelfElderCareAssisted
		}
		out.ReciprocalOffer = &ReciprocalOfferView{
			ChildID:      pc.ReciprocalCare.ChildID,
			ChildName:    chName,
			Mode:         pc.ReciprocalCare.Mode,
			ModeText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.elder_care."+modeKey, nil)),
			CostSharePct: pc.ReciprocalCare.CostSharePct,
			Accepted:     pc.ReciprocalCare.Accepted,
		}
	}
	return out
}

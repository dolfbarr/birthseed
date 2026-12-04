package opportunities

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	maxActiveOpportunities = 3
	defaultExpiryTicks     = 6
	normalSpawnChance      = 0.15 // ~0.6 opportunities/year passively unless actively scouting or running a campaign
	scoutSpawnChance       = 0.65 // brisk lead flow when focusing on Explore Opportunities
	scoutSecondChance      = 0.20 // occasional bonus lead when actively scouting
	youthSpawnChance       = 0.18 // gentle youth activity/grant pacing for ages 10-17
)

// System expires stale desk Opportunities and generates paced state-responsive Opportunities
// across 4 categorized pools (career, university, business, life) with Likely/Stretch/Dream tiers.
type System struct {
	careers   []modern.CareerDef
	faculties []modern.FacultyDef
}

func New() *System { return &System{} }

// WithCatalog injects pack-loaded CareerDef and FacultyDef definitions without violating the package DAG.
func (s *System) WithCatalog(careers []modern.CareerDef, faculties []modern.FacultyDef) *System {
	s.careers = slices.Clone(careers)
	slices.SortFunc(s.careers, func(a, b modern.CareerDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	s.faculties = slices.Clone(faculties)
	slices.SortFunc(s.faculties, func(a, b modern.FacultyDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return s
}

func (*System) Name() string        { return "opportunities" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State

	// 1. Prune expired opportunities cleanly (preserving slice order).
	kept := ws.Opportunities[:0]
	for _, opp := range ws.Opportunities {
		if ws.Clock.Tick < opp.ExpiresAt {
			kept = append(kept, opp)
		}
	}
	ws.Opportunities = kept

	// 2. Generate 0-2 opportunities on quarter boundaries (including tick 0) for active alive actor.
	if ws.Clock.Tick > 0 && !ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		return nil
	}
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !ok {
		return nil
	}
	if pc.AgeYears < 10 {
		return nil // young children do not receive financial/career deal cards
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	city, ok1, err1 := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, ok2, err2 := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err1 != nil || err2 != nil || !ok1 || !ok2 {
		return nil
	}

	redenom := ws.RedenomFactor[cc.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scale := cc.CPIIndex / redenom
	if scale < 0.001 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1.0
	}

	if pc.AgeYears < 18 {
		// Youth (ages 10-17) receive age-appropriate activities/grants:
		// - Out-of-school youth get guaranteed free skill_grant catch-up leads.
		// - Ages 10-14 enrolled youth get school_club (olympiad/hobby fair), never adult grants or university scholarships.
		// - Age 15 gets skill_grant; Ages 16-17 can receive skill_grant or uni_scholarship.
		mustCatchUp := pc.SchoolStatus == modern.SchoolStatusNotEnrolled
		if len(ws.Opportunities) == 0 && (mustCatchUp || ws.Clock.Tick == 0 || ws.RNG.Float64() < youthSpawnChance) {
			kind := "skill_grant"
			cat := modern.OppCatUniversity
			tier := modern.OppTierLikely
			switch {
			case mustCatchUp:
				kind = "skill_grant"
				cat = modern.OppCatUniversity
				tier = modern.OppTierLikely
			case pc.AgeYears < 15:
				kind = "school_club"
				cat = modern.OppCatLife
				tier = modern.OppTierLikely
			case pc.AgeYears >= 16 && pc.EnrolledDegree == "" && pc.ScholarshipVoucherPct == 0 && ws.RNG.Float64() < 0.45:
				kind = "uni_scholarship"
				cat = modern.OppCatUniversity
				tier = modern.OppTierStretch
			}
			params := map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}
			ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
				ID:        fmt.Sprintf("opp_%d_youth", ws.Clock.Tick),
				Kind:      kind,
				Category:  cat,
				Tier:      tier,
				Title:     kernel.NewTextRef("modern.opp."+kind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+kind+".detail", params),
				TargetID:  pc.ResidenceCityID,
				Resource:  cc.Currency,
				Price:     0,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + 6,
			})
		}
		return nil
	}

	// Paced adult opportunity generation across the 4 independent categories.
	targetCount := 0
	switch {
	case ws.Clock.Tick == 0:
		targetCount = 1
		if ws.Focus == kernel.FocusScoutDeals {
			targetCount = 2
		}
	case ws.Focus == kernel.FocusScoutDeals:
		if ws.RNG.Float64() < scoutSpawnChance {
			targetCount = 1
			if ws.RNG.Float64() < scoutSecondChance {
				targetCount = 2
			}
		}
	default:
		if len(ws.Opportunities) < 2 && ws.RNG.Float64() < normalSpawnChance {
			targetCount = 1
		}
	}
	if targetCount == 0 {
		return nil
	}

	cash := ws.Ledger.Balance(actor.ID, cc.Currency)
	car, hasCareerComp, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	hasCareer := hasCareerComp && car.EmployerID != 0
	currentRung := 0
	if hasCareer {
		currentRung = car.Rung
	}
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, car, ws.Clock.Tick)
	peakEffRung := currentRung
	for _, h := range effHist {
		dec := modern.DecayTrackExperience(h, car, ws.Clock.Tick)
		if dec.EffRung > peakEffRung {
			peakEffRung = dec.EffRung
		}
	}
	activeTags := modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, actor, cc.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, cc.ISO3)
	edu := actor.BaseStats["core:stat:education"]
	rep := actor.BaseStats["core:stat:reputation"]

	for i := 0; i < targetCount && len(ws.Opportunities) < maxActiveOpportunities; i++ {
		opp := s.buildOpportunity(ws, pc, car, effHist, activeTags, hasMeister, city, cc, scale, cash, hasCareer, peakEffRung, edu, rep, i)
		ws.Opportunities = append(ws.Opportunities, opp)
	}
	return nil
}

func (s *System) buildOpportunity(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	effHist []modern.TrackExperience,
	activeTags []string,
	hasMeister bool,
	city modern.CityComponent,
	cc modern.CountryComponent,
	scale float64,
	cash kernel.Amount,
	hasCareer bool,
	peakEffRung int,
	edu, rep float64,
	slot int,
) kernel.Opportunity {
	cityID := pc.ResidenceCityID
	id := fmt.Sprintf("opp_%d_%d", ws.Clock.Tick, slot)
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(cityID)}
	expiry := ws.Clock.Tick + defaultExpiryTicks
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])

	// Tick 0 low-wealth bootstrap safeguard ONLY (eliminates micro_venture spam on all subsequent quarters).
	if ws.Clock.Tick == 0 && slot == 0 && (!hasCareer || cash < scaledWage*2) {
		cost, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(0.15*scale*1000)), 1000)
		if err != nil || cost < 0 {
			cost = 0
		}
		if cost > cash {
			cost = 0
		}
		return kernel.Opportunity{
			ID:        id,
			Kind:      "micro_venture",
			Category:  modern.OppCatBusiness,
			Tier:      modern.OppTierLikely,
			Title:     kernel.NewTextRef("modern.opp.micro_venture.title", params),
			Detail:    kernel.NewTextRef("modern.opp.micro_venture.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     cost,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	}

	// Pick from the 4 categorized pools, prioritizing categories not currently active on Desk.
	usedCats := make(map[string]bool, len(ws.Opportunities))
	for _, existing := range ws.Opportunities {
		cat := existing.Category
		if cat == "" {
			cat = modern.OpportunityCategory(existing.Kind)
		}
		usedCats[cat] = true
	}
	// Routine unsolicited job offers are disabled during passive play:
	// OppCatCareer enters the pool ONLY when actively scouting deals, OR via a rare (~10%) headhunter referral
	// for established characters (Rep >= 35 or Rung >= 2). Active job search uses [H: Job Hunt].
	allowCareer := !pc.NotSeekingJob && ws.Focus == kernel.FocusScoutDeals
	rareReferral := false
	if !pc.NotSeekingJob && !allowCareer && (rep >= 35 || peakEffRung >= 2) && ws.RNG.Float64() < 0.10 {
		allowCareer = true
		rareReferral = true
	}
	allCats := []string{modern.OppCatUniversity, modern.OppCatBusiness, modern.OppCatLife}
	if allowCareer {
		allCats = append([]string{modern.OppCatCareer}, allCats...)
	}
	pool := make([]string, 0, len(allCats))
	for _, c := range allCats {
		if !usedCats[c] {
			pool = append(pool, c)
		}
	}
	if len(pool) == 0 {
		pool = allCats
	}
	chosenCat := pool[ws.RNG.IntN(len(pool))]
	roll := ws.RNG.Float64()

	switch chosenCat {
	case modern.OppCatCareer:
		pickRole := func(tier string) string {
			return modern.PickCareerForOpportunity(
				s.careers, s.faculties, edu, pc.EarnedDegrees, pc.Degrees,
				activeTags, pc.CongenitalTraits, cc.ISO3, hasMeister,
				effHist, car, ws.Clock.Tick, tier, ws.RNG.IntN(16),
			)
		}
		if rareReferral {
			roleID := pickRole(modern.OppTierStretch)
			roleParams := map[string]kernel.ParamValue{
				"City": kernel.EntityParam(cityID),
				"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
			}
			opp := makeOpp(id, "headhunter_pitch", modern.OppCatCareer, modern.OppTierStretch, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
			opp.CareerDefID = roleID
			return opp
		}
		switch {
		case roll < 0.45:
			roleID := pickRole(modern.OppTierLikely)
			roleParams := map[string]kernel.ParamValue{
				"City": kernel.EntityParam(cityID),
				"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
			}
			opp := makeOpp(id, "job_offer", modern.OppCatCareer, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
			opp.CareerDefID = roleID
			return opp
		case roll < 0.80 || edu < 54:
			roleID := pickRole(modern.OppTierStretch)
			roleParams := map[string]kernel.ParamValue{
				"City": kernel.EntityParam(cityID),
				"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
			}
			opp := makeOpp(id, "headhunter_pitch", modern.OppCatCareer, modern.OppTierStretch, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
			opp.CareerDefID = roleID
			return opp
		default:
			return makeOpp(id, "research_fellowship", modern.OppCatCareer, modern.OppTierDream, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params)
		}

	case modern.OppCatUniversity:
		canScholarship := pc.EnrolledDegree == "" && pc.ScholarshipVoucherPct == 0
		switch {
		case roll < 0.45:
			cost := scaledFraction(city.MedianFormalWage, 0.30*scale, 100)
			return makeOpp(id, "skill_grant", modern.OppCatUniversity, modern.OppTierLikely, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		case canScholarship && (roll < 0.80 || edu < 52):
			cost := scaledFraction(city.MedianFormalWage, 0.20*scale, 0)
			return makeOpp(id, "uni_scholarship", modern.OppCatUniversity, modern.OppTierStretch, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		case !canScholarship && edu < 55:
			cost := scaledFraction(city.MedianFormalWage, 0.30*scale, 100)
			return makeOpp(id, "skill_grant", modern.OppCatUniversity, modern.OppTierLikely, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		default:
			cost := scaledFraction(city.MedianFormalWage, 0.35*scale, 100)
			return makeOpp(id, "lab_exchange", modern.OppCatUniversity, modern.OppTierDream, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		}

	case modern.OppCatBusiness:
		// Micro-venture incidence calibrated by ILO informal-economy proxy (rare ~13% in high-income cities, higher in Lagos).
		microProb := 0.12 + cc.ChildLabourRate*0.65
		if microProb > 0.38 {
			microProb = 0.38
		}
		switch {
		case roll < microProb:
			cost := scaledFraction(city.MedianFormalWage, 0.25*scale, 100)
			return makeOpp(id, "micro_venture", modern.OppCatBusiness, modern.OppTierLikely, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		case roll < microProb+0.34:
			cost := scaledFraction(city.MedianFormalWage, 0.80*scale, 100)
			return makeOpp(id, "cofounder_pitch", modern.OppCatBusiness, modern.OppTierStretch, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		case roll < 0.78 && cash >= scaledWage*5:
			cost := scaledFraction(city.MedianFormalWage, 4.0*scale, 5_000)
			return makeOpp(id, "franchise_buyout", modern.OppCatBusiness, modern.OppTierDream, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		default:
			downPay := scaledFraction(city.MedianFormalWage, 12.0*scale, 10_000)
			return makeOpp(id, "discount_property", modern.OppCatBusiness, modern.OppTierStretch, cityID, cc.Currency, downPay, ws.Clock.Tick, expiry, params)
		}

	default: // modern.OppCatLife
		hasHumanities := false
		for _, d := range pc.EarnedDegrees {
			if d.MajorID == "humanities_languages" || d.MinorMajorID == "humanities_languages" {
				hasHumanities = true
				break
			}
		}
		commCutoff := 0.42
		cultCutoff := 0.78
		if hasHumanities {
			// Humanities & Languages (+12% cultural / expat international opportunity affinity).
			commCutoff = 0.30
			cultCutoff = 0.66
		}
		switch {
		case roll < commCutoff:
			return makeOpp(id, "community_project", modern.OppCatLife, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params)
		case roll < cultCutoff || (edu < 48 && rep < 25 && !hasHumanities):
			cost := scaledFraction(city.MedianFormalWage, 0.25*scale, 100)
			return makeOpp(id, "cultural_exchange", modern.OppCatLife, modern.OppTierStretch, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params)
		default:
			return makeOpp(id, "expat_posting", modern.OppCatLife, modern.OppTierDream, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params)
		}
	}
}

func makeOpp(
	id, kind, category, tier string,
	cityID kernel.EntityID,
	ccy kernel.ResourceID,
	price kernel.Amount,
	created, expires kernel.Tick,
	params map[string]kernel.ParamValue,
) kernel.Opportunity {
	return kernel.Opportunity{
		ID:        id,
		Kind:      kind,
		Category:  category,
		Tier:      tier,
		Title:     kernel.NewTextRef("modern.opp."+kind+".title", params),
		Detail:    kernel.NewTextRef("modern.opp."+kind+".detail", params),
		TargetID:  cityID,
		Resource:  ccy,
		Price:     price,
		CreatedAt: created,
		ExpiresAt: expires,
	}
}

func scaledFraction(baseWage kernel.Amount, mult float64, floorAmt kernel.Amount) kernel.Amount {
	amt, err := kernel.MulDiv(baseWage, int64(math.Round(mult*1000)), 1000)
	if err != nil || amt < floorAmt {
		return floorAmt
	}
	return amt
}

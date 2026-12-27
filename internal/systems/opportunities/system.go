package opportunities

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	maxActiveOpportunities = 3
	defaultExpiryTicks     = 6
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
		return err
	}
	if pc.AgeYears < 6 || modern.IsInCustody(pc) {
		return nil // toddlers (<6) and incarcerated/detained actors do not receive routine opportunity cards
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	city, ok1, err1 := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	if err1 != nil || !ok1 {
		return err1
	}
	cc, ok2, err2 := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err2 != nil || !ok2 {
		return err2
	}

	scale := modern.NominalScale(cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	sc := modern.StorytellerConfigFor(ws.StorytellerPreset)

	if pc.AgeYears < 18 {
		// Youth (ages 6-17) receive age-appropriate activities/grants:
		// - Ages 6-14 enrolled youth get school_club (sports/olympiad/hobby fair).
		// - Out-of-school youth get guaranteed free skill_grant catch-up leads.
		// - Age 15 gets skill_grant; Ages 16-17 can receive skill_grant or uni_scholarship.
		if pc.AgeYears < 6 {
			return nil
		}
		mustCatchUp := pc.SchoolStatus == modern.SchoolStatusNotEnrolled && pc.AgeYears >= 10
		if len(ws.Opportunities) == 0 && (mustCatchUp || ws.Clock.Tick == 0 || ws.RNG.Float64() < sc.OppYouthSpawnChance) {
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

	// Active Retirement loop (v2.4.0 G3): retired / 65+ actors receive board advisory & mentoring leads.
	if (pc.Retired || pc.AgeYears >= 65) && len(ws.Opportunities) < 2 && ws.RNG.Float64() < 0.14 {
		kind := "senior_mentorship"
		if actor.BaseStats["core:stat:reputation"] >= 45 && ws.RNG.Float64() < 0.50 {
			kind = "board_advisory"
		}
		params := map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}
		ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
			ID:        fmt.Sprintf("opp_%d_%s", ws.Clock.Tick, kind),
			Kind:      kind,
			Category:  modern.OppCatLife,
			Tier:      modern.OppTierLikely,
			Title:     kernel.NewTextRef("modern.opp."+kind+".title", params),
			Detail:    kernel.NewTextRef("modern.opp."+kind+".detail", params),
			TargetID:  pc.ResidenceCityID,
			Resource:  cc.Currency,
			Price:     0,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + 6,
		})
	}

	// Paced adult opportunity generation across the eligible categorized pools.
	targetCount := 0
	switch {
	case ws.Clock.Tick == 0:
		targetCount = 1
		if ws.Focus == kernel.FocusScoutDeals {
			targetCount = 2
		}
	case ws.Focus == kernel.FocusScoutDeals:
		if ws.RNG.Float64() < sc.OppScoutSpawnChance {
			targetCount = 1
			if ws.RNG.Float64() < sc.OppScoutSecondChance {
				targetCount = 2
			}
		}
	default:
		spawnChance := sc.OppNormalSpawnChance
		if pc.HousingMode == modern.HousingEmergency || ws.Clock.Tick < pc.BankruptUntilTick {
			spawnChance = math.Min(0.60, spawnChance*modern.CrisisRecoveryMultiplier(pc.CrisisAdaptation))
		}
		if len(ws.Opportunities) < 2 && ws.RNG.Float64() < spawnChance {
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
		opp, okOpp := s.buildOpportunity(ctx, pc, car, effHist, activeTags, hasMeister, city, cc, scale, cash, hasCareer, currentRung, peakEffRung, edu, rep, i)
		if !okOpp {
			continue
		}
		// QA-22: Never emit a career offer for the actor's exact currently held role or duplicate an already-pending offer.
		if opp.CareerDefID != "" {
			if hasCareer && opp.CareerDefID == car.CareerDefID {
				continue
			}
			dup := false
			for _, existing := range ws.Opportunities {
				if existing.CareerDefID != "" && existing.CareerDefID == opp.CareerDefID {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
		} else {
			dup := false
			for _, existing := range ws.Opportunities {
				if existing.Kind == opp.Kind && existing.TargetID == opp.TargetID {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
		}
		ws.Opportunities = append(ws.Opportunities, opp)
	}
	return nil
}

func (s *System) buildOpportunity(
	ctx *kernel.TickContext,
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
	currentRung int,
	peakEffRung int,
	edu, rep float64,
	slot int,
) (kernel.Opportunity, bool) {
	ws := ctx.State
	cityID := pc.ResidenceCityID
	id := fmt.Sprintf("opp_%d_%d", ws.Clock.Tick, slot)
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(cityID)}
	expiry := ws.Clock.Tick + defaultExpiryTicks
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	isBankrupt := ws.Clock.Tick < pc.BankruptUntilTick
	enrolledUni := pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0

	// Tick 0 low-wealth bootstrap safeguard ONLY (eliminates micro_venture spam on all subsequent quarters).
	if ws.Clock.Tick == 0 && slot == 0 && !pc.Retired && !isBankrupt && (!hasCareer || cash < scaledWage*2) {
		cost := scaledFraction(city.MedianFormalWage, 0.15*scale, 0)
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
		}, true
	}

	careerNet := modern.ComputeDomainNetworkScore(ws, ws.ActiveActorID, "career", "", cityID)
	bizNet := modern.ComputeDomainNetworkScore(ws, ws.ActiveActorID, "business", "", cityID)
	eduNet := modern.ComputeDomainNetworkScore(ws, ws.ActiveActorID, "research", "", cityID)
	hasCrossBorder := hasStrongCrossBorderContact(ws, ctx, ws.ActiveActorID, pc.ResidenceCountryID)

	// Determine strictly eligible categories for the protagonist's current state.
	canAcademic := !pc.Retired && (edu >= 65 || len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0 || pc.PublicationsCount > 0 || enrolledUni)
	allowCareer := !pc.Retired && !pc.NotSeekingJob && (ws.Focus == kernel.FocusScoutDeals) && (!enrolledUni || canAcademic)
	rareReferral := false
	if !pc.Retired && !pc.NotSeekingJob && !enrolledUni && !allowCareer && (rep >= 35 || peakEffRung >= 2 || careerNet >= 0.45) && ws.RNG.Float64() < (0.10+careerNet*0.10) {
		allowCareer = true
		rareReferral = true
	}

	canUniScholarship := !pc.Retired && pc.SecondaryCompleted && !enrolledUni && pc.ScholarshipVoucherPct == 0 &&
		len(pc.EarnedDegrees) == 0 && len(pc.Degrees) == 0 && pc.AgeYears <= 35 && (!hasCareer || currentRung <= 1)
	canSkillGrant := !pc.Retired && pc.AgeYears <= 58 && edu <= 75
	canLabExchange := !pc.Retired && (enrolledUni || edu >= 65 || len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0)
	allowUni := canUniScholarship || canSkillGrant || canLabExchange

	microCost := scaledFraction(city.MedianFormalWage, 0.25*scale, 100)
	if microCost > cash {
		microCost = 0
	}
	cofounderCost := scaledFraction(city.MedianFormalWage, 0.80*scale, 100)
	franchiseCost := scaledFraction(city.MedianFormalWage, 4.0*scale, 100)
	propDownPay := scaledFraction(city.MedianFormalWage, 12.0*scale, 100)

	canMicro := !pc.Retired && !isBankrupt
	canCofounder := !pc.Retired && !isBankrupt && !enrolledUni && cash >= cofounderCost && (edu >= 45 || rep >= 15)
	canFranchise := !isBankrupt && cash >= scaledWage*5
	canProperty := !isBankrupt && cash >= scaledWage*6
	allowBusiness := canMicro || canCofounder || canFranchise || canProperty

	cultCost := scaledFraction(city.MedianFormalWage, 0.25*scale, 100)
	canCommunity := pc.ResidencyMonths >= 6
	canCultural := !isBankrupt && cash >= cultCost
	if cultCost > cash {
		cultCost = 0
	}
	if !isBankrupt && cash == 0 && pc.ResidencyMonths < 6 {
		// Still permit zero-cost cultural discovery if actor is not bankrupt and cash-strapped.
		canCultural = true
	}
	hasHumanities := false
	for _, d := range pc.EarnedDegrees {
		if d.MajorID == "humanities_languages" || d.MinorMajorID == "humanities_languages" {
			hasHumanities = true
			break
		}
	}
	citISO := cc.ISO3
	if citEnt := ws.Entities.Get(pc.CitizenshipCountryID); citEnt != nil {
		if citCC, okCit, _ := kernel.GetComponent[modern.CountryComponent](citEnt, ctx.Components, modern.CompCountry); okCit && citCC.ISO3 != "" {
			citISO = citCC.ISO3
		}
	}
	whvCityID, whvCCY, whvCost, hasWHVAbroad := pickWHVCulturalExchangeCity(ws, ctx.Components, pc, citISO, cc, scale)
	var foreignCityID, foreignCountryID kernel.EntityID
	var hasForeignCity bool
	if hasCareer {
		if fEnt := ws.Entities.Get(car.EmployerID); fEnt != nil && fEnt.Alive {
			if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" && len(fc.MNCFootprintISO3s) > 0 {
				foreignCityID, foreignCountryID, hasForeignCity = pickMNCExpatCity(ws, ctx.Components, pc.ResidenceCountryID, fc.MNCFootprintISO3s, ws.RNG)
			}
		}
	}
	if !hasForeignCity {
		foreignCityID, foreignCountryID, hasForeignCity = modern.PickForeignExpatCity(ws, ctx.Components, pc.ResidenceCountryID, ws.RNG)
	}
	foreignCCY := cc.Currency
	if hasForeignCity {
		if fcEnt := ws.Entities.Get(foreignCountryID); fcEnt != nil {
			if fCC, okFCC, _ := kernel.GetComponent[modern.CountryComponent](fcEnt, ctx.Components, modern.CompCountry); okFCC && fCC.Currency != "" {
				foreignCCY = fCC.Currency
			}
		}
	}
	canExpat := hasForeignCity && ws.Clock.Tick >= pc.ExpatCooldownUntil && !pc.Retired && !enrolledUni && hasCareer && currentRung >= 2 &&
		pc.AgeYears >= 23 && pc.AgeYears <= 60 && (edu >= 48 || rep >= 25 || hasHumanities || hasCrossBorder)
	branchCityID, hasBranchCity := pickDomesticBranchCity(ws, ctx.Components, pc.ResidenceCountryID, pc.ResidenceCityID, ws.RNG)
	canBizTrip := hasBranchCity && !pc.Retired && !enrolledUni && hasCareer && currentRung >= 1 &&
		pc.AgeYears >= 21 && pc.AgeYears <= 62
	allowLife := canCommunity || canCultural || canExpat || canBizTrip

	var allCats []string
	if allowCareer {
		allCats = append(allCats, modern.OppCatCareer)
	}
	if allowUni {
		allCats = append(allCats, modern.OppCatUniversity)
	}
	if allowBusiness {
		allCats = append(allCats, modern.OppCatBusiness)
	}
	if allowLife {
		allCats = append(allCats, modern.OppCatLife)
	}
	if len(allCats) == 0 {
		return kernel.Opportunity{}, false
	}

	usedCats := make(map[string]bool, len(ws.Opportunities))
	for _, existing := range ws.Opportunities {
		cat := existing.Category
		if cat == "" {
			cat = modern.OpportunityCategory(existing.Kind)
		}
		usedCats[cat] = true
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
				pc.JobSearchTargetTrack, pc.JobSearchTargetBranch,
			)
		}
		if rareReferral && !enrolledUni {
			if roleID := pickRole(modern.OppTierStretch); roleID != "" {
				roleParams := map[string]kernel.ParamValue{
					"City": kernel.EntityParam(cityID),
					"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
				}
				opp := makeOpp(id, "headhunter_pitch", modern.OppCatCareer, modern.OppTierStretch, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
				opp.CareerDefID = roleID
				return opp, true
			}
		}
		if enrolledUni && canAcademic {
			return makeOpp(id, "research_fellowship", modern.OppCatCareer, modern.OppTierDream, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params), true
		}
		switch {
		case roll < 0.45 && !enrolledUni:
			if roleID := pickRole(modern.OppTierLikely); roleID != "" {
				roleParams := map[string]kernel.ParamValue{
					"City": kernel.EntityParam(cityID),
					"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
				}
				opp := makeOpp(id, "job_offer", modern.OppCatCareer, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
				opp.CareerDefID = roleID
				return opp, true
			}
			return kernel.Opportunity{}, false
		case (roll < maxFloat(0.55, 0.80-eduNet*0.12) || !canAcademic) && !enrolledUni && (hasCareer || peakEffRung >= 2 || edu >= 50):
			if roleID := pickRole(modern.OppTierStretch); roleID != "" {
				roleParams := map[string]kernel.ParamValue{
					"City": kernel.EntityParam(cityID),
					"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
				}
				opp := makeOpp(id, "headhunter_pitch", modern.OppCatCareer, modern.OppTierStretch, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
				opp.CareerDefID = roleID
				return opp, true
			}
			if canAcademic {
				return makeOpp(id, "research_fellowship", modern.OppCatCareer, modern.OppTierDream, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params), true
			}
			return kernel.Opportunity{}, false
		case canAcademic:
			return makeOpp(id, "research_fellowship", modern.OppCatCareer, modern.OppTierDream, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params), true
		default:
			if roleID := pickRole(modern.OppTierLikely); roleID != "" {
				roleParams := map[string]kernel.ParamValue{
					"City": kernel.EntityParam(cityID),
					"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
				}
				opp := makeOpp(id, "job_offer", modern.OppCatCareer, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, roleParams)
				opp.CareerDefID = roleID
				return opp, true
			}
			return kernel.Opportunity{}, false
		}

	case modern.OppCatUniversity:
		switch {
		case canSkillGrant && roll < 0.45:
			cost := scaledFraction(city.MedianFormalWage, 0.30*scale, 100)
			if cost > cash {
				cost = 0
			}
			return makeOpp(id, "skill_grant", modern.OppCatUniversity, modern.OppTierLikely, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params), true
		case canUniScholarship && (roll < 0.80 || !canLabExchange):
			cost := scaledFraction(city.MedianFormalWage, 0.20*scale, 0)
			if cost > cash {
				cost = 0
			}
			return makeOpp(id, "uni_scholarship", modern.OppCatUniversity, modern.OppTierStretch, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params), true
		case canLabExchange && (roll >= 0.65 || !canSkillGrant):
			cost := scaledFraction(city.MedianFormalWage, 0.35*scale, 100)
			if cost > cash {
				cost = 0
			}
			return makeOpp(id, "lab_exchange", modern.OppCatUniversity, modern.OppTierDream, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params), true
		case canSkillGrant:
			cost := scaledFraction(city.MedianFormalWage, 0.30*scale, 100)
			if cost > cash {
				cost = 0
			}
			return makeOpp(id, "skill_grant", modern.OppCatUniversity, modern.OppTierLikely, cityID, cc.Currency, cost, ws.Clock.Tick, expiry, params), true
		default:
			return kernel.Opportunity{}, false
		}

	case modern.OppCatBusiness:
		microProb := 0.12 + cc.ChildLabourRate*0.65
		if microProb > 0.38 {
			microProb = 0.38
		}
		if cc.InformalEmpRate > 0 {
			microProb = 0.10 + cc.InformalEmpRate*0.25
			if microProb < 0.08 {
				microProb = 0.08
			} else if microProb > 0.42 {
				microProb = 0.42
			}
		}
		switch {
		case canMicro && roll < microProb:
			return makeOpp(id, "micro_venture", modern.OppCatBusiness, modern.OppTierLikely, cityID, cc.Currency, microCost, ws.Clock.Tick, expiry, params), true
		case canCofounder && roll < minFloat(0.85, microProb+0.34+bizNet*0.10):
			opp := makeOpp(id, "cofounder_pitch", modern.OppCatBusiness, modern.OppTierStretch, cityID, cc.Currency, cofounderCost, ws.Clock.Tick, expiry, params)
			if cofID := findEligibleCofounderContact(ws, ctx.Components, ws.ActiveActorID); cofID != 0 {
				opp.TargetID = cofID
			}
			return opp, true
		case canFranchise && roll < 0.78:
			return makeOpp(id, "franchise_buyout", modern.OppCatBusiness, modern.OppTierDream, cityID, cc.Currency, franchiseCost, ws.Clock.Tick, expiry, params), true
		case canProperty:
			return makeOpp(id, "discount_property", modern.OppCatBusiness, modern.OppTierStretch, cityID, cc.Currency, propDownPay, ws.Clock.Tick, expiry, params), true
		case canFranchise:
			return makeOpp(id, "franchise_buyout", modern.OppCatBusiness, modern.OppTierDream, cityID, cc.Currency, franchiseCost, ws.Clock.Tick, expiry, params), true
		case canCofounder:
			opp := makeOpp(id, "cofounder_pitch", modern.OppCatBusiness, modern.OppTierStretch, cityID, cc.Currency, cofounderCost, ws.Clock.Tick, expiry, params)
			if cofID := findEligibleCofounderContact(ws, ctx.Components, ws.ActiveActorID); cofID != 0 {
				opp.TargetID = cofID
			}
			return opp, true
		case canMicro:
			return makeOpp(id, "micro_venture", modern.OppCatBusiness, modern.OppTierLikely, cityID, cc.Currency, microCost, ws.Clock.Tick, expiry, params), true
		default:
			return kernel.Opportunity{}, false
		}

	default: // modern.OppCatLife
		commCutoff := 0.42
		cultCutoff := 0.78
		if hasHumanities {
			commCutoff = 0.30
			cultCutoff = 0.66
		}
		if hasCrossBorder || careerNet > 0 {
			shift := careerNet * 0.06
			if hasCrossBorder {
				shift += 0.12
			}
			cultCutoff = maxFloat(0.50, cultCutoff-shift)
		}
		switch {
		case canCommunity && roll < commCutoff:
			return makeOpp(id, "community_project", modern.OppCatLife, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params), true
		case canExpat && roll >= cultCutoff:
			expatParams := map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}
			return makeOpp(id, "expat_posting", modern.OppCatLife, modern.OppTierDream, foreignCityID, foreignCCY, 0, ws.Clock.Tick, expiry, expatParams), true
		case canBizTrip && (!canCultural || roll >= (commCutoff+cultCutoff)*0.5) && roll < cultCutoff:
			bizParams := map[string]kernel.ParamValue{"City": kernel.EntityParam(branchCityID)}
			return makeOpp(id, "business_trip", modern.OppCatLife, modern.OppTierLikely, branchCityID, cc.Currency, 0, ws.Clock.Tick, expiry, bizParams), true
		case canCultural:
			if hasWHVAbroad {
				whvParams := map[string]kernel.ParamValue{"City": kernel.EntityParam(whvCityID)}
				homeFX := ws.Ledger.FXRates[cc.Currency]
				if homeFX <= 0 {
					homeFX = 1.0
				}
				whvFX := ws.Ledger.FXRates[whvCCY]
				if whvFX <= 0 {
					whvFX = 1.0
				}
				cashUSD := float64(cash) / homeFX
				whvCostUSD := float64(whvCost) / whvFX
				if whvCostUSD > cashUSD {
					whvCost = 0
				}
				return makeOpp(id, "cultural_exchange", modern.OppCatLife, modern.OppTierStretch, whvCityID, whvCCY, whvCost, ws.Clock.Tick, expiry, whvParams), true
			}
			return makeOpp(id, "cultural_exchange", modern.OppCatLife, modern.OppTierStretch, cityID, cc.Currency, cultCost, ws.Clock.Tick, expiry, params), true
		case canCommunity:
			return makeOpp(id, "community_project", modern.OppCatLife, modern.OppTierLikely, cityID, cc.Currency, 0, ws.Clock.Tick, expiry, params), true
		case canExpat:
			expatParams := map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}
			return makeOpp(id, "expat_posting", modern.OppCatLife, modern.OppTierDream, foreignCityID, foreignCCY, 0, ws.Clock.Tick, expiry, expatParams), true
		case canBizTrip:
			bizParams := map[string]kernel.ParamValue{"City": kernel.EntityParam(branchCityID)}
			return makeOpp(id, "business_trip", modern.OppCatLife, modern.OppTierLikely, branchCityID, cc.Currency, 0, ws.Clock.Tick, expiry, bizParams), true
		default:
			return kernel.Opportunity{}, false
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

func hasStrongCrossBorderContact(ws *kernel.WorldState, ctx *kernel.TickContext, pid, homeCountryID kernel.EntityID) bool {
	if ws == nil || pid == 0 {
		return false
	}
	kinds := []string{
		kernel.RelFriend, kernel.RelColleague, kernel.RelMentor, kernel.RelBoss,
		kernel.RelProfessor, kernel.RelInvestor, kernel.RelClient, kernel.RelProtege,
	}
	for _, kind := range kinds {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			if e.Strength < 60 {
				continue
			}
			other := ws.Entities.Get(e.OtherEnd(pid))
			if other == nil || !other.Alive {
				continue
			}
			if modern.HasRelationTag(e, "cross_border") {
				return true
			}
			if homeCountryID != 0 {
				if opc, ok, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); ok && opc.ResidenceCountryID != 0 && opc.ResidenceCountryID != homeCountryID {
					return true
				}
			}
		}
	}
	return false
}

func pickWHVCulturalExchangeCity(
	ws *kernel.WorldState,
	reg *kernel.ComponentRegistry,
	pc modern.PersonComponent,
	citISO string,
	homeCC modern.CountryComponent,
	scale float64,
) (cityID kernel.EntityID, ccy kernel.ResourceID, cost kernel.Amount, ok bool) {
	if ws == nil || pc.AgeYears < 18 {
		return 0, "", 0, false
	}
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	monthInYear := int(int64(ws.Clock.Tick)%tpy) + 1
	type cand struct {
		cityID kernel.EntityID
		ccy    kernel.ResourceID
		wage   kernel.Amount
		cpi    float64
	}
	var cands []cand
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		ciEnt := ws.Entities.Get(cid)
		if ciEnt == nil || !ciEnt.Alive {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, reg, modern.CompCity)
		if !okCi || ci.CountryID == 0 || ci.CountryID == pc.ResidenceCountryID {
			continue
		}
		cEnt := ws.Entities.Get(ci.CountryID)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
		if !okCC || cc.SanctionRisk >= 0.75 {
			continue
		}
		elig := modern.WHVEligibilityFor(citISO, cc.ISO3, pc.AgeYears, pc.EnrolledDegree, monthInYear, pc.UsedWorkingHolidays)
		if !elig.Eligible {
			continue
		}
		cands = append(cands, cand{cityID: cid, ccy: cc.Currency, wage: ci.MedianFormalWage, cpi: maxFloat(cc.CPIIndex, 1.0)})
	}
	if len(cands) == 0 {
		return 0, "", 0, false
	}
	picked := cands[ws.RNG.IntN(len(cands))]
	tRed := ws.RedenomFactor[picked.ccy]
	if tRed <= 0 {
		tRed = 1.0
	}
	_ = scale
	tScale := picked.cpi / tRed
	_ = homeCC
	amt := scaledFraction(picked.wage, 0.25*tScale, 100)
	return picked.cityID, picked.ccy, amt, true
}

func pickMNCExpatCity(
	ws *kernel.WorldState,
	reg *kernel.ComponentRegistry,
	homeCountryID kernel.EntityID,
	footprintISO3s []string,
	rng *kernel.RNG,
) (cityID, countryID kernel.EntityID, ok bool) {
	want := make(map[string]bool, len(footprintISO3s))
	for _, iso := range footprintISO3s {
		if u := strings.ToUpper(strings.TrimSpace(iso)); u != "" {
			want[u] = true
		}
	}
	type cand struct{ cityID, countryID kernel.EntityID }
	var pool []cand
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		ciEnt := ws.Entities.Get(cid)
		if ciEnt == nil || !ciEnt.Alive {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, reg, modern.CompCity)
		if !okCi || ci.CountryID == 0 || ci.CountryID == homeCountryID {
			continue
		}
		cEnt := ws.Entities.Get(ci.CountryID)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
		if okCC && want[strings.ToUpper(cc.ISO3)] && cc.SanctionRisk < 0.75 {
			pool = append(pool, cand{cityID: cid, countryID: ci.CountryID})
		}
	}
	if len(pool) == 0 {
		return 0, 0, false
	}
	picked := pool[rng.IntN(len(pool))]
	return picked.cityID, picked.countryID, true
}

func pickDomesticBranchCity(
	ws *kernel.WorldState,
	reg *kernel.ComponentRegistry,
	homeCountryID kernel.EntityID,
	currentCityID kernel.EntityID,
	rng *kernel.RNG,
) (kernel.EntityID, bool) {
	var others []kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		ciEnt := ws.Entities.Get(cid)
		if ciEnt == nil || !ciEnt.Alive {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ciEnt, reg, modern.CompCity)
		if okCi && ci.CountryID == homeCountryID && cid != currentCityID {
			others = append(others, cid)
		}
	}
	if len(others) > 0 {
		return others[rng.IntN(len(others))], true
	}
	if currentCityID != 0 {
		return currentCityID, true
	}
	return 0, false
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func findEligibleCofounderContact(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID) kernel.EntityID {
	if ws == nil || actorID == 0 {
		return 0
	}
	var bestID kernel.EntityID
	bestStrength := -1.0
	kinds := []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse}
	for _, kind := range kinds {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			otherID := edge.OtherEnd(actorID)
			if otherID == 0 || otherID == actorID || edge.Strength < 35 {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
				continue
			}
			if reg != nil {
				if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson); ok && pc.AgeYears < 18 {
					continue
				}
			}
			if edge.Strength > bestStrength || (edge.Strength == bestStrength && (bestID == 0 || otherID < bestID)) {
				bestID = otherID
				bestStrength = edge.Strength
			}
		}
	}
	return bestID
}

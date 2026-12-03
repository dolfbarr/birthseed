package opportunities

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	maxActiveOpportunities = 3
	defaultExpiryTicks     = 4
	normalSpawnChance      = 0.35 // ~1.4 opportunities/year (~1 every 8-9 months)
	scoutSpawnChance       = 0.75 // ~3.0 opportunities/year when focusing on Explore Opportunities
	scoutSecondChance      = 0.20 // occasional bonus lead when actively scouting
	youthSpawnChance       = 0.30 // ~1.2 free learning grants/year for ages 10-17
)

// System expires stale desk Opportunities and generates paced state-responsive Opportunities
// (~1.4/year normally, ~3/year when scouting deals) across micro-ventures, job offers,
// skill grants, cultural exchanges, community projects, and distressed properties.
type System struct{}

func New() *System { return &System{} }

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
		// Youth (ages 10-17) occasionally receive free skill/scholarship learning grants (~1.2/year).
		if len(ws.Opportunities) == 0 && (ws.Clock.Tick == 0 || ws.RNG.Float64() < youthSpawnChance) {
			ws.Opportunities = append(ws.Opportunities, kernel.Opportunity{
				ID:        fmt.Sprintf("opp_%d_youth", ws.Clock.Tick),
				Kind:      "skill_grant",
				Title:     kernel.NewTextRef("modern.opp.skill_grant.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
				Detail:    kernel.NewTextRef("modern.opp.skill_grant.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
				TargetID:  pc.ResidenceCityID,
				Resource:  cc.Currency,
				Price:     0,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + 6,
			})
		}
		return nil
	}

	// Paced adult opportunity generation so decision modals feel meaningful rather than noisy.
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
	_, hasCareer, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)

	for i := 0; i < targetCount && len(ws.Opportunities) < maxActiveOpportunities; i++ {
		opp := s.buildOpportunity(ws, actor.ID, pc.ResidenceCityID, city, cc, scale, cash, hasCareer, i)
		ws.Opportunities = append(ws.Opportunities, opp)
	}
	return nil
}

func (*System) buildOpportunity(
	ws *kernel.WorldState,
	actorID kernel.EntityID,
	cityID kernel.EntityID,
	city modern.CityComponent,
	cc modern.CountryComponent,
	scale float64,
	cash kernel.Amount,
	hasCareer bool,
	slot int,
) kernel.Opportunity {
	_ = actorID
	id := fmt.Sprintf("opp_%d_%d", ws.Clock.Tick, slot)
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(cityID)}
	expiry := ws.Clock.Tick + defaultExpiryTicks

	// Low-wealth / unemployed actors reliably see low-capital micro-ventures and direct job offers.
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if slot == 0 && (!hasCareer || cash < scaledWage*2) {
		cost, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(0.15*scale*1000)), 1000)
		if err != nil || cost < 0 {
			cost = 0
		}
		if cost > cash {
			cost = 0 // always offer a sweat-equity bootstrap entry when cash is very tight
		}
		return kernel.Opportunity{
			ID:        id,
			Kind:      "micro_venture",
			Title:     kernel.NewTextRef("modern.opp.micro_venture.title", params),
			Detail:    kernel.NewTextRef("modern.opp.micro_venture.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     cost,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	}

	roll := ws.RNG.Float64()
	switch {
	case roll < 0.22:
		return kernel.Opportunity{
			ID:        id,
			Kind:      "job_offer",
			Title:     kernel.NewTextRef("modern.opp.job_offer.title", params),
			Detail:    kernel.NewTextRef("modern.opp.job_offer.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     0,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	case roll < 0.44:
		cost, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(0.30*scale*1000)), 1000)
		if err != nil || cost < 100 {
			cost = 100
		}
		return kernel.Opportunity{
			ID:        id,
			Kind:      "skill_grant",
			Title:     kernel.NewTextRef("modern.opp.skill_grant.title", params),
			Detail:    kernel.NewTextRef("modern.opp.skill_grant.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     cost,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	case roll < 0.64:
		cost, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(0.25*scale*1000)), 1000)
		if err != nil || cost < 100 {
			cost = 100
		}
		return kernel.Opportunity{
			ID:        id,
			Kind:      "cultural_exchange",
			Title:     kernel.NewTextRef("modern.opp.cultural_exchange.title", params),
			Detail:    kernel.NewTextRef("modern.opp.cultural_exchange.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     cost,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	case roll < 0.82:
		return kernel.Opportunity{
			ID:        id,
			Kind:      "community_project",
			Title:     kernel.NewTextRef("modern.opp.community_project.title", params),
			Detail:    kernel.NewTextRef("modern.opp.community_project.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     0,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	default:
		// Distressed property priced at ~20% down payment on discounted 60x monthly wage unit.
		downPay, err := kernel.MulDiv(city.MedianFormalWage, int64(math.Round(12.0*scale*1000)), 1000)
		if err != nil || downPay < 10_000 {
			downPay = 10_000
		}
		return kernel.Opportunity{
			ID:        id,
			Kind:      "discount_property",
			Title:     kernel.NewTextRef("modern.opp.discount_property.title", params),
			Detail:    kernel.NewTextRef("modern.opp.discount_property.detail", params),
			TargetID:  cityID,
			Resource:  cc.Currency,
			Price:     downPay,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: expiry,
		}
	}
}

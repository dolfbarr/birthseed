package sim

import (
	"encoding/json"
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical v2.10.0 Creative & Media Production Studio commands.
const (
	CmdStartCreativeProject    = "start_creative_project"
	CmdSetCreatorChannelPolicy = "set_creator_channel_policy"
	CmdSellCatalogRights       = "sell_catalog_rights"
)

// CreativeStudioView is the read projection for the contextual Creative & Media Studio panel (TUI + WebUI).
type CreativeStudioView struct {
	Unlocked          bool                         `json:"unlocked"`
	ActiveBandwidth   int                          `json:"active_bandwidth"`
	TotalRoyaltiesUSD kernel.Amount                `json:"total_royalties_usd"`
	TotalAwards       int                          `json:"total_awards"`
	BuyoutValueUSD    kernel.Amount                `json:"buyout_value_usd"`
	Channel           *modern.CreatorChannelState  `json:"channel,omitempty"`
	ChannelNicheLabel string                       `json:"channel_niche_label,omitempty"`
	ChannelPolicyText string                       `json:"channel_policy_text,omitempty"`
	ActiveProject     *modern.CreativeProject      `json:"active_project,omitempty"`
	ActiveMediumLabel string                       `json:"active_medium_label,omitempty"`
	Catalog           []CreativeWorkDisplayRow     `json:"catalog"`
	ProjectOptions    []CreativeProjectOptionView  `json:"project_options"`
	ChannelPolicies   []CreativeChannelPolicyView  `json:"channel_policies"`
	ChannelNiches     []CreativeChannelNicheOption `json:"channel_niches"`
}

type CreativeWorkDisplayRow struct {
	ID                 string        `json:"id"`
	Medium             string        `json:"medium"`
	MediumLabel        string        `json:"medium_label"`
	ReleaseAge         int           `json:"release_age"`
	QualityScore       float64       `json:"quality_score"`
	AwardTier          string        `json:"award_tier"`
	AwardLabel         string        `json:"award_label"`
	MonthlyRoyaltyUSD  kernel.Amount `json:"monthly_royalty_usd"`
	LifetimeRevenueUSD kernel.Amount `json:"lifetime_revenue_usd"`
	RightsSold         bool          `json:"rights_sold"`
}

type CreativeProjectOptionView struct {
	Medium        string        `json:"medium"`
	Label         string        `json:"label"`
	MinBudgetUSD  kernel.Amount `json:"min_budget_usd"`
	MaxBudgetUSD  kernel.Amount `json:"max_budget_usd"`
	Months        int           `json:"months"`
	BandwidthCost int           `json:"bandwidth_cost"`
	CanStart      bool          `json:"can_start"`
}

type CreativeChannelPolicyView struct {
	Policy        string `json:"policy"`
	Label         string `json:"label"`
	BandwidthCost int    `json:"bandwidth_cost"`
	Current       bool   `json:"current"`
}

type CreativeChannelNicheOption struct {
	Niche string `json:"niche"`
	Label string `json:"label"`
}

func (e *Engine) registerCreativeV2100Commands() {
	e.RegisterCommand(CmdStartCreativeProject, &startCreativeProjectHandler{eng: e})
	e.RegisterCommand(CmdSetCreatorChannelPolicy, &setCreatorChannelPolicyHandler{eng: e})
	e.RegisterCommand(CmdSellCatalogRights, &sellCatalogRightsHandler{eng: e})
}

// QueryCreativeStudio projects the active actor's Creative & Media Production Studio state.
func (e *Engine) QueryCreativeStudio(lang string) CreativeStudioView {
	if lang != "ru" {
		lang = "en"
	}
	v := CreativeStudioView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return v
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC {
		return v
	}
	v.Unlocked = pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, e.Components, modern.CompCreative)
	v.ActiveBandwidth = modern.ActiveCreativeBandwidth(cs)
	v.TotalRoyaltiesUSD = cs.TotalRoyaltiesUSD
	v.TotalAwards = cs.TotalAwards
	v.BuyoutValueUSD = modern.ComputeCatalogBuyoutValue(cs.Catalog)
	if cs.Channel != nil {
		cp := *cs.Channel
		v.Channel = &cp
		v.ChannelNicheLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.niche."+cp.Niche, nil))
		v.ChannelPolicyText = e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.policy."+cp.Policy, nil))
	}
	if cs.ActiveProject != nil {
		cp := *cs.ActiveProject
		v.ActiveProject = &cp
		v.ActiveMediumLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.medium."+cp.Medium, nil))
	}
	for _, w := range cs.Catalog {
		v.Catalog = append(v.Catalog, CreativeWorkDisplayRow{
			ID:                 w.ID,
			Medium:             w.Medium,
			MediumLabel:        e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.medium."+w.Medium, nil)),
			ReleaseAge:         w.ReleaseAge,
			QualityScore:       w.QualityScore,
			AwardTier:          w.AwardTier,
			AwardLabel:         e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.award."+w.AwardTier, nil)),
			MonthlyRoyaltyUSD:  w.MonthlyRoyaltyUSD,
			LifetimeRevenueUSD: w.LifetimeRevenueUSD,
			RightsSold:         w.RightsSold,
		})
	}
	liquidUSD := modern.ComputeLiquidUSD(ws, actor.ID)
	for _, m := range []string{modern.CreativeMediumBookDoc, modern.CreativeMediumMusicAlbum, modern.CreativeMediumFilm} {
		if spec, ok := modern.LookupCreativeProjectSpec(m); ok {
			v.ProjectOptions = append(v.ProjectOptions, CreativeProjectOptionView{
				Medium:        spec.Medium,
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.medium."+spec.Medium, nil)),
				MinBudgetUSD:  spec.MinBudgetUSD,
				MaxBudgetUSD:  spec.MaxBudgetUSD,
				Months:        spec.Months,
				BandwidthCost: spec.BandwidthCost,
				CanStart:      v.Unlocked && cs.ActiveProject == nil && liquidUSD >= spec.MinBudgetUSD,
			})
		}
	}
	curPolicy := modern.CreatorPolicyPaused
	if cs.Channel != nil && cs.Channel.Active {
		curPolicy = cs.Channel.Policy
	}
	for _, pol := range []string{modern.CreatorPolicyPaused, modern.CreatorPolicyCasual, modern.CreatorPolicyConsistent, modern.CreatorPolicyAggressive} {
		v.ChannelPolicies = append(v.ChannelPolicies, CreativeChannelPolicyView{
			Policy:        pol,
			Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.policy."+pol, nil)),
			BandwidthCost: modern.CreatorPolicyBandwidth(pol),
			Current:       pol == curPolicy,
		})
	}
	for _, niche := range []string{
		modern.CreatorNicheTechEssays,
		modern.CreatorNicheDocumentary,
		modern.CreatorNicheMusicAudio,
		modern.CreatorNicheLifestyle,
		modern.CreatorNicheFinanceMacro,
	} {
		v.ChannelNiches = append(v.ChannelNiches, CreativeChannelNicheOption{
			Niche: niche,
			Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.niche."+niche, nil)),
		})
	}
	return v
}

// --- Command 1: Start Creative Project (Film / Music Album / Book-Documentary) ---

type StartCreativeProjectPayload struct {
	Medium    string        `json:"medium"`
	BudgetUSD kernel.Amount `json:"budget_usd,omitempty"`
}

type startCreativeProjectPlan struct {
	ActorID   kernel.EntityID
	PoolID    kernel.EntityID
	Currency  kernel.ResourceID
	LocalCost kernel.Amount
	BudgetUSD kernel.Amount
	Spec      modern.CreativeProjectSpec
}

type startCreativeProjectHandler struct{ eng *Engine }

func (h *startCreativeProjectHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartCreativeProjectPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	spec, ok := modern.LookupCreativeProjectSpec(p.Medium)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown creative medium %q", ErrInvalidCommand, p.Medium)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: creative studio unavailable", ErrInvalidCommand)
	}
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, h.eng.Components, modern.CompCreative)
	if cs.ActiveProject != nil {
		return ActionPlan{}, fmt.Errorf("%w: creative project already in production", ErrInvalidCommand)
	}
	budgetUSD := p.BudgetUSD
	if budgetUSD <= 0 {
		budgetUSD = spec.MinBudgetUSD
	}
	if budgetUSD < spec.MinBudgetUSD || budgetUSD > spec.MaxBudgetUSD {
		return ActionPlan{}, fmt.Errorf("%w: budget %d outside [%d, %d]", ErrInvalidCommand, budgetUSD, spec.MinBudgetUSD, spec.MaxBudgetUSD)
	}
	localCost := convertUSDToLocalAmount(state, budgetUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	if bal < localCost {
		return ActionPlan{}, fmt.Errorf("%w: insufficient funds for creative production", ErrInvalidCommand)
	}
	return ActionPlan{
		CommandType: CmdStartCreativeProject,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.cmd.start_creative_project", map[string]kernel.ParamValue{"Medium": kernel.RefParam(kernel.NewTextRef("modern.creative.medium."+spec.Medium, nil))}),
				Before: formatMoneyShort(bal, cc.Currency),
				After:  formatMoneyShort(bal-localCost, cc.Currency),
				Delta:  "-" + formatMoneyShort(localCost, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.vital.driver.bw_creative_studio", nil),
				Before: fmt.Sprintf("%d", modern.ActiveCreativeBandwidth(cs)),
				After:  fmt.Sprintf("%d", modern.ActiveCreativeBandwidth(cs)+spec.BandwidthCost),
				Delta:  fmt.Sprintf("+%d", spec.BandwidthCost),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: startCreativeProjectPlan{
			ActorID:   actor.ID,
			PoolID:    cc.HouseholdPoolID,
			Currency:  cc.Currency,
			LocalCost: localCost,
			BudgetUSD: budgetUSD,
			Spec:      spec,
		},
	}, nil
}

func (h *startCreativeProjectHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startCreativeProjectPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_creative_project plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	if err := ctx.State.Ledger.Transfer(ctx.State.Clock.Tick, p.ActorID, p.PoolID, p.Currency, p.LocalCost, "creative:production_budget", false); err != nil {
		return err
	}
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, ctx.Components, modern.CompCreative)
	cs.ActiveProject = &modern.CreativeProject{
		ID:           fmt.Sprintf("work_%s_%d_%d", p.Spec.Medium, ctx.State.Clock.Tick, len(cs.Catalog)+1),
		Medium:       p.Spec.Medium,
		BudgetUSD:    p.BudgetUSD,
		MonthsTotal:  p.Spec.Months,
		MonthsDone:   0,
		QualityScore: 15.0,
		StartedTick:  ctx.State.Clock.Tick,
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompCreative, cs)
}

// --- Command 2: Set Standing Creator / Media Channel Policy ---

type SetCreatorChannelPolicyPayload struct {
	Policy string `json:"policy"`
	Niche  string `json:"niche,omitempty"`
}

type setCreatorChannelPolicyPlan struct {
	ActorID kernel.EntityID
	Policy  string
	Niche   string
}

type setCreatorChannelPolicyHandler struct{ eng *Engine }

func (h *setCreatorChannelPolicyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetCreatorChannelPolicyPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if !modern.IsValidCreatorPolicy(p.Policy) {
		return ActionPlan{}, fmt.Errorf("%w: invalid creator policy %q", ErrInvalidCommand, p.Policy)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 16 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: creator channel unavailable", ErrInvalidCommand)
	}
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, h.eng.Components, modern.CompCreative)
	niche := p.Niche
	if niche == "" {
		if cs.Channel != nil && cs.Channel.Niche != "" {
			niche = cs.Channel.Niche
		} else {
			niche = modern.CreatorNicheTechEssays
		}
	}
	if !modern.IsValidCreatorNiche(niche) {
		return ActionPlan{}, fmt.Errorf("%w: invalid creator niche %q", ErrInvalidCommand, niche)
	}
	prevPolicy := modern.CreatorPolicyPaused
	if cs.Channel != nil && cs.Channel.Active {
		prevPolicy = cs.Channel.Policy
	}
	return ActionPlan{
		CommandType: CmdSetCreatorChannelPolicy,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.set_creator_channel_policy", map[string]kernel.ParamValue{"Policy": kernel.RefParam(kernel.NewTextRef("modern.creative.policy."+p.Policy, nil))}),
			Before: prevPolicy,
			After:  p.Policy,
			Delta:  fmt.Sprintf("%+d BW", modern.CreatorPolicyBandwidth(p.Policy)-modern.CreatorPolicyBandwidth(prevPolicy)),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setCreatorChannelPolicyPlan{
			ActorID: actor.ID,
			Policy:  p.Policy,
			Niche:   niche,
		},
	}, nil
}

func (h *setCreatorChannelPolicyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setCreatorChannelPolicyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_creator_channel_policy plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, ctx.Components, modern.CompCreative)
	if cs.Channel == nil {
		cs.Channel = &modern.CreatorChannelState{
			Active:      true,
			Niche:       p.Niche,
			Policy:      p.Policy,
			StartedTick: ctx.State.Clock.Tick,
		}
	} else {
		cs.Channel.Active = true
		cs.Channel.Niche = p.Niche
		cs.Channel.Policy = p.Policy
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompCreative, cs)
}

// --- Command 3: Sell Back-Catalog IP Rights (Lump-Sum Buyout via SFC Pool) ---

type SellCatalogRightsPayload struct {
	WorkID string `json:"work_id,omitempty"` // empty = sell all unsold catalog works
}

type sellCatalogRightsPlan struct {
	ActorID    kernel.EntityID
	PoolID     kernel.EntityID
	Currency   kernel.ResourceID
	WorkID     string
	ProceedsUS kernel.Amount
	ProceedsLo kernel.Amount
}

type sellCatalogRightsHandler struct{ eng *Engine }

func (h *sellCatalogRightsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellCatalogRightsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, _, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	cs, hasCS, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, h.eng.Components, modern.CompCreative)
	if !hasCS || len(cs.Catalog) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: no creative catalog available", ErrInvalidCommand)
	}
	var subset []modern.CreativeWorkRecord
	for _, w := range cs.Catalog {
		if w.RightsSold || w.MonthlyRoyaltyUSD <= 0 {
			continue
		}
		if p.WorkID != "" && w.ID != p.WorkID {
			continue
		}
		subset = append(subset, w)
	}
	buyoutUSD := modern.ComputeCatalogBuyoutValue(subset)
	if buyoutUSD <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: no unsold royalty-bearing works found", ErrInvalidCommand)
	}
	localAmt := convertUSDToLocalAmount(state, buyoutUSD, cc.Currency)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdSellCatalogRights,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.cmd.sell_catalog_rights", nil),
			Before: formatMoneyShort(bal, cc.Currency),
			After:  formatMoneyShort(bal+localAmt, cc.Currency),
			Delta:  "+" + formatMoneyShort(localAmt, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellCatalogRightsPlan{
			ActorID:    actor.ID,
			PoolID:     cc.HouseholdPoolID,
			Currency:   cc.Currency,
			WorkID:     p.WorkID,
			ProceedsUS: buyoutUSD,
			ProceedsLo: localAmt,
		},
	}, nil
}

func (h *sellCatalogRightsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellCatalogRightsPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_catalog_rights plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	cs, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, ctx.Components, modern.CompCreative)
	if err := ctx.State.Ledger.Transfer(ctx.State.Clock.Tick, p.PoolID, p.ActorID, p.Currency, p.ProceedsLo, "creative:catalog_buyout", true); err != nil {
		return err
	}
	soldMedium := modern.CreativeMediumFilm
	for i := range cs.Catalog {
		w := &cs.Catalog[i]
		if w.RightsSold || w.MonthlyRoyaltyUSD <= 0 {
			continue
		}
		if p.WorkID != "" && w.ID != p.WorkID {
			continue
		}
		soldMedium = w.Medium
		w.RightsSold = true
		w.MonthlyRoyaltyUSD = 0
		w.LifetimeRevenueUSD += p.ProceedsUS
	}
	cs.TotalRoyaltiesUSD += p.ProceedsUS
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompCreative, cs); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.creative_rights_sold", map[string]kernel.ParamValue{
		"Medium": kernel.RefParam(kernel.NewTextRef("modern.creative.medium."+soldMedium, nil)),
		"Amount": kernel.MoneyValParam(p.ProceedsUS, kernel.ReserveCurrency),
	}), nil)
	return nil
}

func convertUSDToLocalAmount(ws *kernel.WorldState, amountUSD kernel.Amount, ccy kernel.ResourceID) kernel.Amount {
	if amountUSD <= 0 || ccy == "" || ccy == kernel.ReserveCurrency || ws == nil {
		return amountUSD
	}
	rate := ws.Ledger.FXRates[ccy]
	if rate <= 0 {
		rate = 1.0
	}
	out := kernel.Amount(math.Round(float64(amountUSD) * rate))
	if out <= 0 {
		return 1
	}
	return out
}

func formatMoneyShort(amt kernel.Amount, ccy kernel.ResourceID) string {
	return fmt.Sprintf("%.0f %s", float64(amt)/100.0, ccy)
}

package sim

import (
	"encoding/json"
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

const (
	CmdHirePI             = "hire_pi"
	CmdCorporateEspionage = "corporate_espionage"
	CmdLeakToPress        = "leak_to_press"
	CmdDemandBlackmail    = "demand_blackmail"
	CmdNegotiateNDA       = "negotiate_nda"
	CmdCounterIntel       = "counter_intel"
	CmdPreemptiveConfess  = "preemptive_confess"
	CmdCancelCovertOp     = "cancel_covert_op"
)

func (e *Engine) registerSecretsCommands() {
	e.RegisterCommand(CmdHirePI, &hirePIHandler{eng: e})
	e.RegisterCommand(CmdCorporateEspionage, &corpEspionageHandler{eng: e})
	e.RegisterCommand(CmdLeakToPress, &leakToPressHandler{eng: e})
	e.RegisterCommand(CmdDemandBlackmail, &demandBlackmailHandler{eng: e})
	e.RegisterCommand(CmdNegotiateNDA, &negotiateNDAHandler{eng: e})
	e.RegisterCommand(CmdCounterIntel, &counterIntelHandler{eng: e})
	e.RegisterCommand(CmdPreemptiveConfess, &preemptiveConfessHandler{eng: e})
	e.RegisterCommand(CmdCancelCovertOp, &cancelCovertOpHandler{eng: e})
}

func secretsCooldownRemaining(pc modern.PersonComponent, key string, now kernel.Tick) int {
	if pc.CommandCooldowns == nil {
		return 0
	}
	if until, ok := pc.CommandCooldowns[key]; ok && until > now {
		return int(until - now)
	}
	return 0
}

func setSecretsCooldown(pc *modern.PersonComponent, key string, until kernel.Tick) {
	if pc.CommandCooldowns == nil {
		pc.CommandCooldowns = make(map[string]kernel.Tick)
	}
	pc.CommandCooldowns[key] = until
}

func (e *Engine) secretsScaleUSDToLocal(ws *kernel.WorldState, cc modern.CountryComponent, usd2026 kernel.Amount) kernel.Amount {
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	scaledUSD := modern.ScaleUSDReal2026ToLocal(usd2026, cpi, 1.0)
	ccy := cc.Currency
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	amt := modern.ConvertCurrencyFX(ws, scaledUSD, kernel.ReserveCurrency, ccy)
	if amt < 100 {
		amt = 100
	}
	return amt
}

// --- 1. CmdHirePI ---

type HirePIPayload struct {
	TargetID kernel.EntityID `json:"target_id"`
	Scope    string          `json:"scope,omitempty"`
	Tier     int             `json:"tier,omitempty"` // 1 local ($2,500) | 2 corporate ($15,000)
}

type hirePIPlan struct {
	ActorID    kernel.EntityID
	TargetID   kernel.EntityID
	Scope      string
	Tier       int
	OpKind     string
	FeeLocal   kernel.Amount
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	SuccessOdd float64
	DetectRisk float64
}

type hirePIHandler struct{ eng *Engine }

func (h *hirePIHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p HirePIPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "incarcerated"}
	}
	target := state.Entities.Get(p.TargetID)
	if target == nil || !target.Alive || target.ID == actor.ID {
		return ActionPlan{}, fmt.Errorf("%w: invalid target entity", ErrInvalidCommand)
	}
	cdKey := fmt.Sprintf("secrets:pi:%d", p.TargetID)
	if rem := secretsCooldownRemaining(pc, cdKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "pi_cooldown"}
	}
	_, sc, _ := modern.FindSecretsStore(state, h.eng.Components)
	activeOps := 0
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].OperatorID == actor.ID {
			activeOps++
		}
	}
	if activeOps >= modern.MaxActiveCovertOps {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "max_covert_ops_reached"}
	}

	tier := p.Tier
	if tier < 1 || tier > 2 {
		tier = 1
	}
	var baseUSD kernel.Amount = 250_000
	opKind := modern.CovertOpPIBasic
	if tier == 2 {
		baseUSD = 1_500_000
		opKind = modern.CovertOpPICorporate
	}
	feeLocal := h.eng.secretsScaleUSDToLocal(state, cc, baseUSD)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}

	hasSuspected := false
	for i := range sc.Secrets {
		if sc.Secrets[i].ExposedTick == 0 && sc.Secrets[i].SubjectID == target.ID {
			if t, _ := modern.GetIntelTier(sc, actor.ID, sc.Secrets[i].ID); t == modern.IntelSuspected {
				hasSuspected = true
				break
			}
		}
	}
	hasFixer := len(state.Graph.Outgoing(actor.ID, kernel.RelCorruptOfficial)) > 0
	targetINT := 10.0
	targetHasSec := false
	if tPC, okT, _ := kernel.GetComponent[modern.PersonComponent](target, h.eng.Components, modern.CompPerson); okT {
		targetINT = float64(tPC.Innate.Normalized().Intellect)
	}
	for _, edge := range state.Graph.Outgoing(target.ID, kernel.RelOwns) {
		if it := state.Entities.Get(edge.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
			if ic, okI, _ := kernel.GetComponent[modern.ItemComponent](it, h.eng.Components, modern.CompItem); okI && ic.DefID == "personal_security_detail" {
				targetHasSec = true
				break
			}
		}
	}
	succ, det := modern.ComputePIOdds(tier, hasSuspected, float64(pc.Innate.Normalized().Intellect), targetINT, hasFixer, cc.RuleOfLaw, targetHasSec)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdHirePI,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.48,
			FinalOdds:     succ,
			Factors:       []wire.OddsFactorDTO{{Source: wire.LocalizedText{Key: "modern.secret.factor.detect_risk"}, Delta: -det}},
			Deterministic: false,
		},
		InternalData: hirePIPlan{
			ActorID: actor.ID, TargetID: target.ID, Scope: p.Scope, Tier: tier, OpKind: opKind,
			FeeLocal: feeLocal, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID,
			SuccessOdd: succ, DetectRisk: det,
		},
	}, nil
}

func (h *hirePIHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(hirePIPlan)
	if !ok {
		return fmt.Errorf("%w: invalid hire_pi plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, 10_000_000_000, "secrets:pi_retainer"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, fmt.Sprintf("secrets:pi:%d", p.TargetID), ws.Clock.Tick+3)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{
		ID:              modern.NextSecretID(&sc, "op"),
		OperatorID:      p.ActorID,
		TargetID:        p.TargetID,
		OpKind:          p.OpKind,
		Scope:           p.Scope,
		StartedTick:     ws.Clock.Tick,
		ResolveTick:     ws.Clock.Tick + 2,
		EscrowCostLocal: p.FeeLocal,
		Currency:        p.Currency,
		BandwidthCost:   4,
		SuccessOdds:     p.SuccessOdd,
		DetectionRisk:   p.DetectRisk,
	})
	_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_pi_hired", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 2. CmdCorporateEspionage ---

type CorporateEspionagePayload struct {
	TargetFirmID     kernel.EntityID `json:"target_firm_id,omitempty"`
	MarketID         kernel.EntityID `json:"market_id,omitempty"`
	Mode             string          `json:"mode"` // insider_tip | trade_secret | competitor_dirt
	BeneficiaryBizID kernel.EntityID `json:"beneficiary_biz_id,omitempty"`
}

type corpEspionagePlan struct {
	ActorID          kernel.EntityID
	TargetID         kernel.EntityID
	MarketID         kernel.EntityID
	BeneficiaryBizID kernel.EntityID
	OpKind           string
	FeeLocal         kernel.Amount
	Currency         kernel.ResourceID
	HHPoolID         kernel.EntityID
	SuccessOdd       float64
	DetectRisk       float64
}

type corpEspionageHandler struct{ eng *Engine }

func (h *corpEspionageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CorporateEspionagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "incarcerated"}
	}
	if rem := secretsCooldownRemaining(pc, "secrets:corp_esp", state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "corp_esp_cooldown"}
	}
	_, sc, _ := modern.FindSecretsStore(state, h.eng.Components)
	activeOps := 0
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].OperatorID == actor.ID {
			activeOps++
		}
	}
	if activeOps >= modern.MaxActiveCovertOps {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "max_covert_ops_reached"}
	}

	var baseUSD kernel.Amount
	var opKind string
	switch p.Mode {
	case "insider_tip":
		baseUSD = 800_000
		opKind = modern.CovertOpCorpInsiderTip
	case "competitor_dirt":
		baseUSD = 2_000_000
		opKind = modern.CovertOpCorpDirt
	case "trade_secret":
		baseUSD = 3_500_000
		opKind = modern.CovertOpCorpTradeSecret
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid corporate espionage mode %q", ErrInvalidCommand, p.Mode)
	}

	targetID := p.TargetFirmID
	marketID := p.MarketID
	if targetID == 0 {
		targetID = marketID
	}
	tEnt := state.Entities.Get(targetID)
	if tEnt == nil || !tEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid corporate target", ErrInvalidCommand)
	}
	if opKind == modern.CovertOpCorpInsiderTip && marketID == 0 {
		if tEnt.Kind == kernel.KindMarket {
			marketID = tEnt.ID
		} else if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](tEnt, h.eng.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
			marketID = fc.PublicMarketID
		} else {
			return ActionPlan{}, fmt.Errorf("%w: insider_tip requires a market_id or public firm", ErrInvalidCommand)
		}
	}

	feeLocal := h.eng.secretsScaleUSDToLocal(state, cc, baseUSD)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}

	inSector := false
	isPublicIPO := false
	if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](tEnt, h.eng.Components, modern.CompFirm); okF {
		isPublicIPO = fc.PublicMarketID != 0
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.SectorID == fc.SectorID && fc.SectorID != "" {
			inSector = true
		}
	}
	succ, det := modern.ComputeCorpEspionageOdds(float64(pc.Innate.Normalized().Intellect), actor.BaseStats["core:stat:education"], inSector, cc.RuleOfLaw, isPublicIPO)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdCorporateEspionage,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.56,
			FinalOdds:     succ,
			Factors:       []wire.OddsFactorDTO{{Source: wire.LocalizedText{Key: "modern.secret.factor.detect_risk"}, Delta: -det}},
			Deterministic: false,
		},
		InternalData: corpEspionagePlan{
			ActorID: actor.ID, TargetID: targetID, MarketID: marketID, BeneficiaryBizID: p.BeneficiaryBizID,
			OpKind: opKind, FeeLocal: feeLocal, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID,
			SuccessOdd: succ, DetectRisk: det,
		},
	}, nil
}

func (h *corpEspionageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(corpEspionagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid corp_espionage plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, 10_000_000_000, "secrets:corp_espionage"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, "secrets:corp_esp", ws.Clock.Tick+12)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{
		ID:               modern.NextSecretID(&sc, "op"),
		OperatorID:       p.ActorID,
		TargetID:         p.TargetID,
		MarketID:         p.MarketID,
		BeneficiaryBizID: p.BeneficiaryBizID,
		OpKind:           p.OpKind,
		StartedTick:      ws.Clock.Tick,
		ResolveTick:      ws.Clock.Tick + 2,
		EscrowCostLocal:  p.FeeLocal,
		Currency:         p.Currency,
		BandwidthCost:    8,
		SuccessOdds:      p.SuccessOdd,
		DetectionRisk:    p.DetectRisk,
	})
	_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_corp_esp_launched", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(p.TargetID),
	}), nil)
	return nil
}

// --- 3. CmdLeakToPress ---

type LeakToPressPayload struct {
	SecretID  string `json:"secret_id"`
	Anonymous bool   `json:"anonymous"`
}

type leakToPressPlan struct {
	ActorID    kernel.EntityID
	SecretID   string
	SubjectID  kernel.EntityID
	Anonymous  bool
	PublishOdd float64
	BurnRisk   float64
}

type leakToPressHandler struct{ eng *Engine }

func (h *leakToPressHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LeakToPressPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if rem := secretsCooldownRemaining(pc, "secrets:press_leak", state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "press_leak_cooldown"}
	}
	_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
	if !okS {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_found"}
	}
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_active"}
	}
	// Hard Replay-Parity Invariant: checks HolderIDs, never sandbox flag!
	if sec.SubjectID != actor.ID && !slices.Contains(sec.HolderIDs, actor.ID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_confirmed"}
	}
	pub, burn := modern.ComputePressLeakOdds(cc.CivicTrack, sec.EvidenceStrength, sec.Severity, float64(pc.Innate.Normalized().Intellect), p.Anonymous)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdLeakToPress,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal, cc.Currency),
			Delta:  h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.45,
			FinalOdds:     pub,
			Factors:       []wire.OddsFactorDTO{{Source: wire.LocalizedText{Key: "modern.secret.factor.burn_risk"}, Delta: -burn}},
			Deterministic: false,
		},
		InternalData: leakToPressPlan{
			ActorID: actor.ID, SecretID: sec.ID, SubjectID: sec.SubjectID,
			Anonymous: p.Anonymous, PublishOdd: pub, BurnRisk: burn,
		},
	}, nil
}

func (h *leakToPressHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(leakToPressPlan)
	if !ok {
		return fmt.Errorf("%w: invalid leak_to_press plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, "secrets:press_leak", ws.Clock.Tick+6)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 {
		return nil
	}
	rng := kernel.SplitRNG(ws.Seed, "secrets:press_leak", p.SubjectID, ws.Clock.Tick)
	if rng.Float64() < p.PublishOdd {
		exposedBy := p.ActorID
		if p.Anonymous && rng.Float64() >= p.BurnRisk {
			exposedBy = 0
		} else if p.Anonymous {
			// Source burned: compliance + reputation hit.
			modern.AddComplianceRisk(actor, ctx.Components, 10)
		}
		modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPress, false, exposedBy)
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_leaked_published", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.SubjectID),
		}), nil)
	} else {
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_leaked_spiked", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.SubjectID),
		}), nil)
	}
	return nil
}

// --- 4. CmdDemandBlackmail ---

type DemandBlackmailPayload struct {
	SecretID          string        `json:"secret_id"`
	DemandKind        string        `json:"demand_kind,omitempty"` // cash | civic_favor | career_leverage
	DemandAmountLocal kernel.Amount `json:"demand_amount_local,omitempty"`
}

type demandBlackmailPlan struct {
	ActorID           kernel.EntityID
	SecretID          string
	SubjectID         kernel.EntityID
	DemandKind        string
	DemandAmountLocal kernel.Amount
	Currency          kernel.ResourceID
	HHPoolID          kernel.EntityID
	ComplianceOdd     float64
	BackfireRisk      float64
}

type demandBlackmailHandler struct{ eng *Engine }

func (h *demandBlackmailHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DemandBlackmailPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	cdKey := "secrets:blackmail:" + p.SecretID
	if rem := secretsCooldownRemaining(pc, cdKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "blackmail_cooldown"}
	}
	_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
	if !okS {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_found"}
	}
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 || sec.SubjectID == actor.ID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_leverage"}
	}
	// Hard Replay-Parity Invariant: checks HolderIDs, never sandbox mode!
	if !slices.Contains(sec.HolderIDs, actor.ID) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_confirmed"}
	}
	kind := p.DemandKind
	if kind == "" {
		kind = "cash"
	}
	if kind != "cash" && kind != "civic_favor" && kind != "career_leverage" {
		return ActionPlan{}, fmt.Errorf("%w: invalid demand_kind %q", ErrInvalidCommand, kind)
	}
	amt := p.DemandAmountLocal
	if kind == "cash" && amt <= 0 {
		amt = h.eng.secretsScaleUSDToLocal(state, cc, modern.NDAAnchorUSD(sec.Severity))
	}
	cautious, riskTaker := false, false
	refWealth := float64(max(kernel.Amount(500_000), h.eng.secretsScaleUSDToLocal(state, cc, 2_500_000)))
	if subj := state.Entities.Get(sec.SubjectID); subj != nil && subj.Alive {
		if sPC, okSP, _ := kernel.GetComponent[modern.PersonComponent](subj, h.eng.Components, modern.CompPerson); okSP {
			cautious = modern.HasTrait(sPC.Traits, "cautious")
			riskTaker = modern.HasTrait(sPC.Traits, "risk_taker")
		}
		if bal := state.Ledger.Balance(subj.ID, cc.Currency); float64(bal) > refWealth {
			refWealth = float64(bal)
		}
	}
	ratio := float64(amt) / refWealth
	comp, back := modern.ComputeBlackmailOdds(sec.Severity, sec.EvidenceStrength, cautious, riskTaker, ratio)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdDemandBlackmail,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal, cc.Currency),
			Delta:  h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.52,
			FinalOdds:     comp,
			Factors:       []wire.OddsFactorDTO{{Source: wire.LocalizedText{Key: "modern.secret.factor.backfire_risk"}, Delta: -back}},
			Deterministic: false,
		},
		InternalData: demandBlackmailPlan{
			ActorID: actor.ID, SecretID: sec.ID, SubjectID: sec.SubjectID,
			DemandKind: kind, DemandAmountLocal: amt, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID,
			ComplianceOdd: comp, BackfireRisk: back,
		},
	}, nil
}

func (h *demandBlackmailHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(demandBlackmailPlan)
	if !ok {
		return fmt.Errorf("%w: invalid demand_blackmail plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, "secrets:blackmail:"+p.SecretID, ws.Clock.Tick+6)

	rng := kernel.SplitRNG(ws.Seed, "secrets:blackmail", p.SubjectID, ws.Clock.Tick)
	if rng.Float64() < p.ComplianceOdd {
		switch p.DemandKind {
		case "cash":
			payer := p.HHPoolID
			allowOD := true
			if p.SubjectID != 0 && ws.Ledger.Balance(p.SubjectID, p.Currency) >= p.DemandAmountLocal {
				payer = p.SubjectID
				allowOD = false
			}
			if payer != 0 && p.DemandAmountLocal > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, payer, p.ActorID, p.Currency, p.DemandAmountLocal, "secrets:blackmail_payout", allowOD); err != nil {
					return err
				}
				usdAmt := modern.ConvertCurrencyFX(ws, p.DemandAmountLocal, p.Currency, kernel.ReserveCurrency)
				pc.DirtyProceedsUSD += usdAmt
			}
		case "civic_favor":
			if pc.CivicOffice != nil {
				pc.CivicOffice.CampaignBoostLogOdds += 0.30
			}
		case "career_leverage":
			if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); okC {
				car.Performance = kernel.Clamp(car.Performance+15, 0, 100)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
			}
		}
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_blackmail_paid", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.SubjectID),
		}), nil)
		return nil
	}

	// Refused: roll extortion backfire.
	if rng.Float64() < p.BackfireRisk {
		pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat+18, 0, 100)
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+12, 0, 100)
		pc.DelayedInvestigations = append(pc.DelayedInvestigations, modern.DelayedInvestigation{
			ID:           fmt.Sprintf("extort_%s_%d", p.SecretID, ws.Clock.Tick),
			OffenseID:    modern.OffenseEmbezzlement,
			Class:        modern.OffenseClassFelWhiteCol,
			IllicitUSD:   max(kernel.Amount(500_000), modern.ConvertCurrencyFX(ws, p.DemandAmountLocal, p.Currency, kernel.ReserveCurrency)),
			AnnualHazard: 0.35,
			ExpiresTick:  ws.Clock.Tick + 48,
		})
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_blackmail_backfired", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.SubjectID),
		}), nil)
	} else {
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_blackmail_refused", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(p.SubjectID),
		}), nil)
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 5. CmdNegotiateNDA ---

type NegotiateNDAPayload struct {
	SecretID       string          `json:"secret_id"`
	CounterpartyID kernel.EntityID `json:"counterparty_id,omitempty"`
	PaymentMode    string          `json:"payment_mode"` // lump_sum | monthly_retainer
	DurationMonths int             `json:"duration_months,omitempty"`
}

type negotiateNDAPlan struct {
	ActorID        kernel.EntityID
	SecretID       string
	Category       string
	CounterpartyID kernel.EntityID
	PaymentMode    string
	DurationMonths int
	UpfrontLocal   kernel.Amount
	MonthlyLocal   kernel.Amount
	Currency       kernel.ResourceID
	HHPoolID       kernel.EntityID
	AcceptOdd      float64
}

type negotiateNDAHandler struct{ eng *Engine }

func (h *negotiateNDAHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p NegotiateNDAPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	cdKey := "secrets:nda:" + p.SecretID
	if rem := secretsCooldownRemaining(pc, cdKey, state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "nda_cooldown"}
	}
	_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
	if !okS {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_found"}
	}
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 || sec.SubjectID != actor.ID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_own"}
	}
	mode := p.PaymentMode
	if mode == "" {
		mode = "lump_sum"
	}
	if mode != "lump_sum" && mode != "monthly_retainer" {
		return ActionPlan{}, fmt.Errorf("%w: invalid payment_mode %q", ErrInvalidCommand, mode)
	}
	dur := p.DurationMonths
	if dur < 12 {
		dur = 12
	}
	if dur > 60 {
		dur = 60
	}
	cpID := p.CounterpartyID
	if cpID == 0 {
		if len(sec.WitnessIDs) > 0 {
			cpID = sec.WitnessIDs[0]
		} else if len(sec.HolderIDs) > 0 {
			cpID = sec.HolderIDs[0]
		}
	}
	anchorLocal := h.eng.secretsScaleUSDToLocal(state, cc, modern.NDAAnchorUSD(sec.Severity))
	var upfront, monthly kernel.Amount
	if mode == "lump_sum" {
		upfront = anchorLocal
	} else {
		monthly = max(kernel.Amount(1000), anchorLocal/kernel.Amount(dur))
		upfront = monthly
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, upfront) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: upfront, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	accept := modern.ComputeNDAAcceptOdds(float64(pc.Innate.Normalized().Charisma), pc.LegalDefenseTier, true)
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdNegotiateNDA,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-upfront, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(upfront, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      0.64,
			FinalOdds:     accept,
			Deterministic: false,
		},
		InternalData: negotiateNDAPlan{
			ActorID: actor.ID, SecretID: sec.ID, Category: sec.Category, CounterpartyID: cpID,
			PaymentMode: mode, DurationMonths: dur, UpfrontLocal: upfront, MonthlyLocal: monthly,
			Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID, AcceptOdd: accept,
		},
	}, nil
}

func (h *negotiateNDAHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(negotiateNDAPlan)
	if !ok {
		return fmt.Errorf("%w: invalid negotiate_nda plan", ErrInvalidCommand)
	}
	ws := ctx.State
	payee := p.CounterpartyID
	if payee == 0 || ws.Entities.Get(payee) == nil || !ws.Entities.Get(payee).Alive {
		payee = p.HHPoolID
	}
	if p.UpfrontLocal > 0 && payee != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, payee, p.Currency, p.Currency, p.UpfrontLocal, 10_000_000_000, "secrets:nda_settlement"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, "secrets:nda:"+p.SecretID, ws.Clock.Tick+3)
	if p.Category == modern.SecretCatCriminal || p.Category == modern.SecretCatCivic {
		pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+8, 0, 100)
	}
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 {
		return nil
	}
	rng := kernel.SplitRNG(ws.Seed, "secrets:nda_accept", payee, ws.Clock.Tick)
	if rng.Float64() < p.AcceptOdd {
		sec.NDAExpiresTick = ws.Clock.Tick + kernel.Tick(p.DurationMonths)
		if p.CounterpartyID != 0 {
			sec.SilencedWitnessIDs = modern.AddUniqueEntityID(sec.SilencedWitnessIDs, p.CounterpartyID)
		}
		if p.PaymentMode == "monthly_retainer" && p.MonthlyLocal > 0 {
			c := ws.Contracts.Add(kernel.Contract{
				Kind:      modern.ContractKindNDAHushMoney,
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PriorityUnsecuredDebt,
				Payer:     p.ActorID,
				Payee:     payee,
				Resource:  p.Currency,
				Amount:    p.MonthlyLocal,
				OnDefault: kernel.DefaultCancel,
				Active:    true,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: sec.NDAExpiresTick,
			})
			ws.Contracts.RebuildIndexes()
			sec.NDAContractID = c.ID
		} else {
			sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength-12, 5, 100)
		}
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_nda_signed", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}), nil)
	} else {
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_nda_rejected", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}), nil)
	}
	return nil
}

// --- 6. CmdCounterIntel ---

type CounterIntelPayload struct {
	Mode     string `json:"mode"` // sweep_leaks | shred_evidence
	SecretID string `json:"secret_id,omitempty"`
}

type counterIntelPlan struct {
	ActorID    kernel.EntityID
	Mode       string
	SecretID   string
	FeeLocal   kernel.Amount
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	SuccessOdd float64
}

type counterIntelHandler struct{ eng *Engine }

func (h *counterIntelHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CounterIntelPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked}
	}
	if rem := secretsCooldownRemaining(pc, "secrets:counter_intel", state.Clock.Tick); rem > 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "counter_intel_cooldown"}
	}
	var baseUSD kernel.Amount
	succ := 1.0
	switch p.Mode {
	case "sweep_leaks":
		baseUSD = 400_000
	case "shred_evidence":
		baseUSD = 600_000
		_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
		if !okS {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_found"}
		}
		sec := modern.FindSecretByID(&sc, p.SecretID)
		if sec == nil || sec.ExposedTick > 0 || sec.SubjectID != actor.ID {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_own"}
		}
		succ = modern.ComputeShredOdds(sec.ShredCount, float64(pc.Innate.Normalized().Intellect), cc.RuleOfLaw)
	default:
		return ActionPlan{}, fmt.Errorf("%w: invalid counter_intel mode %q", ErrInvalidCommand, p.Mode)
	}
	feeLocal := h.eng.secretsScaleUSDToLocal(state, cc, baseUSD)
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: feeLocal, RequiredCcy: cc.Currency, Detail: "insufficient_funds"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdCounterIntel,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      succ,
			FinalOdds:     succ,
			Deterministic: p.Mode == "sweep_leaks",
		},
		InternalData: counterIntelPlan{
			ActorID: actor.ID, Mode: p.Mode, SecretID: p.SecretID,
			FeeLocal: feeLocal, Currency: cc.Currency, HHPoolID: cc.HouseholdPoolID,
			SuccessOdd: succ,
		},
	}, nil
}

func (h *counterIntelHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(counterIntelPlan)
	if !ok {
		return fmt.Errorf("%w: invalid counter_intel plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, 10_000_000_000, "secrets:counter_intel"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	setSecretsCooldown(&pc, "secrets:counter_intel", ws.Clock.Tick+6)
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	if p.Mode == "sweep_leaks" {
		sc.CounterIntelActorID = p.ActorID
		sc.CounterIntelUntilTick = ws.Clock.Tick + 12
		// Reveal external holders on all own secrets and expose syndicate crew informant flags.
		for i := range sc.Secrets {
			sec := &sc.Secrets[i]
			if sec.ExposedTick == 0 && sec.SubjectID == p.ActorID {
				modern.SetIntelKnowledge(&sc, modern.IntelKnowledgeRecord{
					ViewerID:        p.ActorID,
					SecretID:        sec.ID,
					Tier:            modern.IntelConfirmed,
					Confidence:      100,
					SourceChannel:   "counter_intel",
					LastUpdatedTick: ws.Clock.Tick,
				})
			}
		}
		if syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate); okS {
			changedSyn := false
			for i := range syn.Crew {
				if syn.Crew[i].IsInformant && !syn.Crew[i].SuspectedRat {
					syn.Crew[i].SuspectedRat = true
					changedSyn = true
				}
			}
			if changedSyn {
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompSyndicate, syn)
			}
		}
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_sweep_done", nil), nil)
		return nil
	}

	// shred_evidence
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 {
		return nil
	}
	rng := kernel.SplitRNG(ws.Seed, "secrets:counter_intel", p.ActorID, ws.Clock.Tick)
	if rng.Float64() < p.SuccessOdd {
		sec.ShredCount++
		sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength-24, 5, 100)
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_shred_success", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}), nil)
	} else {
		// Obstruction fallout -> immediate regulatory audit exposure!
		sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength+25, 0, 100)
		modern.AddComplianceRisk(actor, ctx.Components, 20)
		modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelRegAudit, false, 0)
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_shred_obstruction", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}), nil)
	}
	return nil
}

// --- 7. CmdPreemptiveConfess ---

type PreemptiveConfessPayload struct {
	SecretID string `json:"secret_id"`
}

type preemptiveConfessPlan struct {
	ActorID  kernel.EntityID
	SecretID string
}

type preemptiveConfessHandler struct{ eng *Engine }

func (h *preemptiveConfessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PreemptiveConfessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
	if !okS {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_found"}
	}
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 || sec.SubjectID != actor.ID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "secret_not_own"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdPreemptiveConfess,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal, cc.Currency),
			Delta:  h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: preemptiveConfessPlan{ActorID: actor.ID, SecretID: sec.ID},
	}, nil
}

func (h *preemptiveConfessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(preemptiveConfessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid preemptive_confess plan", ErrInvalidCommand)
	}
	ws := ctx.State
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	sec := modern.FindSecretByID(&sc, p.SecretID)
	if sec == nil || sec.ExposedTick > 0 {
		return nil
	}
	if modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPreemptive, true, p.ActorID) {
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
		if ctx.Bus != nil {
			ctx.Bus.Emit(kernel.Event{
				Type: modern.EventReliefShock,
				Tick: ws.Clock.Tick,
				Payload: modern.ReliefShockPayload{
					PersonID: p.ActorID,
					Key:      "clean_conscience",
					Shock: modern.ReliefEventShock{
						ID:             "clean_conscience",
						Channel:        "secrets",
						ImmediateDelta: -8.0,
						AfterglowPeak:  5.0,
						HalfLifeMonths: 3.0,
						MaxMonths:      6,
						Source:         kernel.NewTextRef("modern.relief.clean_conscience", nil),
					},
				},
			})
		}
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_preemptive_confess", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}), nil)
	}
	return nil
}

// --- 8. CmdCancelCovertOp ---

type CancelCovertOpPayload struct {
	OpID string `json:"op_id"`
}

type cancelCovertOpPlan struct {
	ActorID kernel.EntityID
	OpID    string
}

type cancelCovertOpHandler struct{ eng *Engine }

func (h *cancelCovertOpHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CancelCovertOpPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, _, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	_, sc, okS := modern.FindSecretsStore(state, h.eng.Components)
	if !okS {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "op_not_found"}
	}
	found := false
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].ID == p.OpID && sc.ActiveOps[i].OperatorID == actor.ID {
			found = true
			break
		}
	}
	if !found {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "op_not_found"}
	}
	bal := state.Ledger.Balance(actor.ID, cc.Currency)
	return ActionPlan{
		CommandType: CmdCancelCovertOp,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal, cc.Currency),
			Delta:  h.eng.FormatDisplayMoney(0, cc.Currency),
		}},
		Odds:         &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: cancelCovertOpPlan{ActorID: actor.ID, OpID: p.OpID},
	}, nil
}

func (h *cancelCovertOpHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(cancelCovertOpPlan)
	if !ok {
		return fmt.Errorf("%w: invalid cancel_covert_op plan", ErrInvalidCommand)
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	kept := sc.ActiveOps[:0]
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].ID == p.OpID && sc.ActiveOps[i].OperatorID == p.ActorID {
			continue
		}
		kept = append(kept, sc.ActiveOps[i])
	}
	sc.ActiveOps = kept
	return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
}

// --- Programmatic Secrets Interrupt Dispatch, Effect Formatting & Guardrails ---

func isSecretsStoryletID(id string) bool {
	switch id {
	case modern.StoryletBlackmailDemand,
		modern.StoryletWhistleblowerWarning,
		modern.StoryletPressInquiry,
		modern.StoryletNDABreachNotice,
		modern.StoryletCorporateInsiderApproach,
		modern.StoryletDeadMansSwitch:
		return true
	default:
		return false
	}
}

func (e *Engine) secretsInterruptCostLocal(intr kernel.PendingInterrupt, choiceID string) (kernel.Amount, kernel.ResourceID) {
	switch intr.StoryletID {
	case modern.StoryletBlackmailDemand:
		if choiceID == "pay_blackmail" {
			return intr.Amount, intr.Resource
		}
	case modern.StoryletWhistleblowerWarning:
		if choiceID == "offer_nda_severance" || choiceID == "discredit_counter_intel" {
			return intr.Amount, intr.Resource
		}
	case modern.StoryletPressInquiry:
		if choiceID == "file_injunction" {
			return intr.Amount, intr.Resource
		}
	case modern.StoryletNDABreachNotice:
		if choiceID == "emergency_catchup_pay" {
			return intr.Amount, intr.Resource
		}
	case modern.StoryletCorporateInsiderApproach:
		if choiceID == "buy_insider_intel" {
			return intr.Amount, intr.Resource
		}
	case modern.StoryletDeadMansSwitch:
		if choiceID == "acquire_estate_vault" {
			return intr.Amount, intr.Resource
		}
	}
	return 0, ""
}

func (e *Engine) isSecretsInterruptChoiceBlocked(intr kernel.PendingInterrupt, choiceID string) bool {
	if intr.StoryletID == modern.StoryletBlackmailDemand && choiceID == "counter_threaten" {
		_, sc, ok := modern.FindSecretsStore(e.State, e.Components)
		if !ok {
			return true
		}
		return !modern.HasMutualKompromat(sc, e.State.ActiveActorID, intr.TargetID)
	}
	return false
}

func (e *Engine) formatSecretsInterruptEffects(lang string, intr kernel.PendingInterrupt, choiceID string) string {
	ru := lang == "ru"
	switch choiceID {
	case "pay_blackmail", "offer_nda_severance", "file_injunction", "emergency_catchup_pay", "acquire_estate_vault":
		if ru {
			return "Оплата из средств, сдерживание утечки"
		}
		return "Pay settlement, contain exposure"
	case "counter_threaten":
		if ru {
			return "Ответный компромат: нейтрализует шантаж ($0)"
		}
		return "Mutual leverage neutralizes blackmail ($0)"
	case "preemptive_confess", "voluntary_disclose", "give_preemptive_interview":
		if ru {
			return "Добровольное признание: скидка -45% на санкции и скандал"
		}
		return "Preemptive disclosure: -45% fines & scandal discount"
	case "refuse_defy", "ignore_threat", "no_comment_brace", "let_it_break", "leave_sealed":
		if ru {
			return "Без затрат ($0), высокий риск полной огласки"
		}
		return "No upfront cost ($0), high risk of full exposure"
	case "discredit_counter_intel":
		if ru {
			return "Контрразведка против свидетеля, риск комплаенса"
		}
		return "Counter-intel smear campaign, compliance risk"
	case "sue_nda_breach":
		if ru {
			return "Иск о нарушении соглашения о неразглашении"
		}
		return "File civil NDA breach lawsuit"
	case "buy_insider_intel":
		if ru {
			return "Покупка инсайда перед отчётом, риск расследования"
		}
		return "Acquire pre-earnings tip, insider trading risk"
	case "report_to_regulators":
		if ru {
			return "Сообщить регулятору: +4 к репутации ($0)"
		}
		return "Report to regulators: +4 Reputation ($0)"
	case "decline_clean":
		if ru {
			return "Отказаться без последствий ($0)"
		}
		return "Decline cleanly ($0)"
	default:
		return ""
	}
}

func (e *Engine) resolveSecretsStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) error {
	ws := ctx.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	var cc modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}
	storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
	secID := modern.ExtractSecretIDFromInterruptID(intr.ID)
	sec := modern.FindSecretByID(&sc, secID)

	payFee := func(payee kernel.EntityID, reason string) {
		if intr.Amount <= 0 {
			return
		}
		dst := payee
		if dst == 0 || ws.Entities.Get(dst) == nil || !ws.Entities.Get(dst).Alive {
			dst = cc.HouseholdPoolID
		}
		ccy := intr.Resource
		if ccy == "" {
			ccy = cc.Currency
		}
		if dst != 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actorID, dst, ccy, cc.Currency, intr.Amount, 10_000_000_000, reason)
		}
	}

	switch intr.StoryletID {
	case modern.StoryletBlackmailDemand:
		switch choiceID {
		case "pay_blackmail":
			payFee(intr.TargetID, "secrets:blackmail_settlement")
			if sec != nil {
				sec.LeverageDemandActive = false
				sec.NDAExpiresTick = ws.Clock.Tick + 24
			}
		case "counter_threaten":
			if sec != nil {
				sec.LeverageDemandActive = false
				sec.HolderIDs = modern.RemoveEntityID(sec.HolderIDs, intr.TargetID)
			}
		case "preemptive_confess":
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPreemptive, true, actorID)
			}
		default: // refuse_defy
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelBlackmailLeak, false, intr.TargetID)
			}
		}

	case modern.StoryletWhistleblowerWarning:
		switch choiceID {
		case "offer_nda_severance":
			payFee(intr.TargetID, "secrets:nda_severance")
			if sec != nil {
				sec.SilencedWitnessIDs = modern.AddUniqueEntityID(sec.SilencedWitnessIDs, intr.TargetID)
				sec.NDAExpiresTick = ws.Clock.Tick + 24
			}
		case "discredit_counter_intel":
			payFee(cc.HouseholdPoolID, "secrets:counter_intel")
			pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+10, 0, 100)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			if sec != nil {
				sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength-20, 5, 100)
			}
		case "voluntary_disclose":
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPreemptive, true, actorID)
			}
		default: // ignore_threat
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelWhistleblower, false, intr.TargetID)
			}
		}

	case modern.StoryletPressInquiry:
		switch choiceID {
		case "file_injunction":
			payFee(cc.HouseholdPoolID, "secrets:press_injunction")
			if sec != nil {
				sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength-18, 5, 100)
			}
		case "give_preemptive_interview":
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPreemptive, true, actorID)
			}
		default: // no_comment_brace
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPress, false, 0)
			}
		}

	case modern.StoryletNDABreachNotice:
		switch choiceID {
		case "emergency_catchup_pay":
			payFee(intr.TargetID, "secrets:nda_catchup")
			if sec != nil {
				sec.SilencedWitnessIDs = modern.AddUniqueEntityID(sec.SilencedWitnessIDs, intr.TargetID)
				sec.NDAExpiresTick = ws.Clock.Tick + 12
			}
		case "sue_nda_breach":
			if len(pc.ActiveCivilCases) < modern.MaxActiveCivilCases {
				claimUSD := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindDefamationNDA, cc.GDPPerCapitaUSD, 0)
				pc.ActiveCivilCases = append(pc.ActiveCivilCases, modern.CivilLawsuit{
					CaseID:        fmt.Sprintf("civil_nda_%s_%d", secID, ws.Clock.Tick),
					Kind:          modern.CivilKindDefamationNDA,
					Role:          modern.CivilRolePlaintiff,
					CountryISO3:   cc.ISO3,
					ClaimUSD:      claimUSD,
					SettlementUSD: modern.CivilLawsuitSettlementUSD(claimUSD),
					FiledTick:     ws.Clock.Tick,
					ResolveTick:   ws.Clock.Tick + modern.CivilCaseDurationTicks,
					WinOdds:       0.62,
				})
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		default: // let_it_break
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelWhistleblower, false, intr.TargetID)
			}
		}

	case modern.StoryletCorporateInsiderApproach:
		switch choiceID {
		case "buy_insider_intel":
			payFee(cc.HouseholdPoolID, "secrets:insider_approach")
			tipSec := modern.UpsertSecret(&sc, modern.SecretRecord{
				SubjectID:        actorID,
				RelatedEntityID:  intr.TargetID,
				Category:         modern.SecretCatFinancial,
				Kind:             modern.SecretKindInsiderTrading,
				Severity:         75,
				EvidenceStrength: 48,
				CreatedTick:      ws.Clock.Tick,
			})
			tipSecID := ""
			if tipSec != nil {
				tipSecID = tipSec.ID
			}
			sc.InsiderTips = append(sc.InsiderTips, modern.InsiderTipRecord{
				ID:                 modern.NextSecretID(&sc, "tip"),
				HolderID:           actorID,
				MarketID:           intr.TargetID,
				PredictedDirection: 1,
				MagnitudeBps:       420,
				ExpiresTick:        ws.Clock.Tick + 3,
				SourceSecretID:     tipSecID,
			})
		case "report_to_regulators":
			actor.BaseStats["core:stat:reputation"] = kernel.Clamp(actor.BaseStats["core:stat:reputation"]+4, -100, 100)
		default: // decline_clean
		}

	case modern.StoryletDeadMansSwitch:
		switch choiceID {
		case "acquire_estate_vault":
			payFee(cc.HouseholdPoolID, "secrets:estate_vault")
			if sec != nil {
				sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength-30, 5, 100)
			}
		default: // leave_sealed
			if sec != nil {
				modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelDeadMansSwitch, false, intr.TargetID)
			}
		}
	}

	return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
}

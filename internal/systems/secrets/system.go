package secrets

import (
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// System owns covert knowledge, Fog-of-War dossiers, covert operations, insider tips,
// passive whistleblower/press leak hazards, and NDA lifecycle maintenance.
// It communicates strictly via WorldState, RelationGraph, ContractStore, and EventBus
// with zero imports of sibling internal/systems/* packages.
type System struct {
	capPoolID kernel.EntityID
}

func New(capPoolID kernel.EntityID) *System {
	return &System{capPoolID: capPoolID}
}

func (s *System) Name() string        { return "modern:secrets" }
func (s *System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires EventBus handlers for NDA defaults, deaths, redenominations, bankruptcies, and tax audits.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventContractDefault, s.onContractDefault)
	bus.Subscribe(modern.EventPersonDied, s.onPersonDied)
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventFirmBankrupt, s.onFirmBankrupt)
	bus.Subscribe(modern.EventTaxAudit, s.onTaxAudit)
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	actorID := ws.ActiveActorID
	if actorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okP {
		return nil
	}

	storeEnt, sc, hasStore := modern.FindSecretsStore(ws, ctx.Components)
	dirty := false

	// 1. Sync organic concealed facts into SecretsStoreComponent (lazily creating store only if needed).
	ensureStore := func() {
		if !hasStore {
			storeEnt, sc = modern.FindOrCreateSecretsStore(ws, ctx.Components)
			hasStore = true
		}
		dirty = true
	}

	s.syncOrganicSecrets(ctx, actor, pc, &sc, &hasStore, ensureStore)
	if !hasStore {
		return nil
	}

	// 2. Resolve matured active covert operations.
	if s.resolveMaturedOps(ctx, &sc) {
		dirty = true
	}

	// 3. Detect insider-tip consumption, expire stale tips/NDAs, and prune old archived records.
	if s.maintainTipsNDAsAndArchive(ctx, &sc, actorID) {
		dirty = true
	}

	// 4. Passive whistleblower & investigative press hazard rolls for active actor's concealed secrets.
	if pc.AgeYears >= 18 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		if s.rollPassiveLeaks(ctx, actor, pc, &sc) {
			dirty = true
		}
	}

	if dirty && storeEnt != nil {
		if err := kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) syncOrganicSecrets(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	sc *modern.SecretsStoreComponent,
	hasStore *bool,
	ensureStore func(),
) {
	ws := ctx.State
	now := ws.Clock.Tick
	actorID := actor.ID
	countryISO := ""
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC {
			countryISO = cc.ISO3
		}
	}

	// a) Secret affair edge -> SecretKindHiddenAffair
	if affair := modern.FindActiveAffairEdge(ws, actorID); affair != nil {
		ensureStore()
		modern.UpsertSecret(sc, modern.SecretRecord{
			SubjectID:        actorID,
			RelatedEntityID:  affair.To,
			Category:         modern.SecretCatPersonal,
			Kind:             modern.SecretKindHiddenAffair,
			Severity:         58,
			EvidenceStrength: 42,
			WitnessIDs:       []kernel.EntityID{affair.To},
			CreatedTick:      now,
			CountryISO3:      countryISO,
		})
	}

	// b) Undeclared offshore >= $50,000 (5_000_000 minor USD) -> SecretKindUndeclaredOffshore
	if pc.OffshoreBalanceUSD >= 5_000_000 {
		ensureStore()
		sev := kernel.Clamp(45+math.Log10(float64(pc.OffshoreBalanceUSD)/1_000_000.0)*18, 45, 92)
		modern.UpsertSecret(sc, modern.SecretRecord{
			SubjectID:        actorID,
			Category:         modern.SecretCatFinancial,
			Kind:             modern.SecretKindUndeclaredOffshore,
			Severity:         sev,
			EvidenceStrength: 38,
			CreatedTick:      now,
			CountryISO3:      countryISO,
			IllicitAmountUSD: pc.OffshoreBalanceUSD,
		})
	}

	// c) Dependent alcohol/substance habit while career Rung >= 3 or holding civic office
	if hc, okH, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth); okH {
		dep := modern.HasActiveHabitStage(&hc, modern.HabitSubstance, modern.HabitStageDependent) ||
			modern.HasActiveHabitStage(&hc, modern.HabitAlcohol, modern.HabitStageDependent)
		if dep {
			highProfile := pc.CivicOffice != nil && pc.CivicOffice.Rung >= 1
			if !highProfile {
				if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); okC && car.Rung >= 3 {
					highProfile = true
				}
			}
			if highProfile {
				ensureStore()
				modern.UpsertSecret(sc, modern.SecretRecord{
					SubjectID:        actorID,
					Category:         modern.SecretCatPersonal,
					Kind:             modern.SecretKindUndisclosedAddiction,
					Severity:         52,
					EvidenceStrength: 35,
					CreatedTick:      now,
					CountryISO3:      countryISO,
				})
			}
		}
	}

	// d) Civic illicit funds or active syndicate bribes -> SecretKindBribery
	if pc.CivicOffice != nil && pc.CivicOffice.IllicitFundsTaken > 0 {
		ensureStore()
		modern.UpsertSecret(sc, modern.SecretRecord{
			SubjectID:        actorID,
			Category:         modern.SecretCatCivic,
			Kind:             modern.SecretKindBribery,
			Severity:         78,
			EvidenceStrength: 50,
			CreatedTick:      now,
			CountryISO3:      countryISO,
			IllicitAmountUSD: pc.CivicOffice.IllicitFundsUSD,
		})
	}
	if syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate); okS {
		if len(syn.Bribes) > 0 {
			ensureStore()
			var witnesses []kernel.EntityID
			for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelCorruptOfficial) {
				witnesses = modern.AddUniqueEntityID(witnesses, edge.To)
			}
			modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        actorID,
				Category:         modern.SecretCatCivic,
				Kind:             modern.SecretKindBribery,
				Severity:         74,
				EvidenceStrength: 46,
				WitnessIDs:       witnesses,
				CreatedTick:      now,
				CountryISO3:      countryISO,
			})
		}
		// e) Syndicate informant identity (hidden from actor until CounterIntel sweep or PI!)
		for i := range syn.Crew {
			cm := syn.Crew[i]
			if cm.IsInformant {
				ensureStore()
				modern.UpsertSecret(sc, modern.SecretRecord{
					SubjectID:        actorID,
					Category:         modern.SecretCatCriminal,
					Kind:             modern.SecretKindInformantIdentity,
					Severity:         86,
					EvidenceStrength: 68,
					CreatedTick:      now,
					CountryISO3:      countryISO,
				})
				break
			}
		}
	}

	// f) Undetected DelayedInvestigations -> SecretKindUnsolvedOffense
	for i := range pc.DelayedInvestigations {
		di := pc.DelayedInvestigations[i]
		if di.ExpiresTick > now {
			ensureStore()
			modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        actorID,
				Category:         modern.SecretCatCriminal,
				Kind:             modern.SecretKindUnsolvedOffense,
				Severity:         72,
				EvidenceStrength: 44,
				CreatedTick:      now,
				CountryISO3:      countryISO,
				IllicitAmountUSD: di.IllicitUSD,
			})
		}
	}

	// g) Owned business with TaintedProceedsUSD > 0 -> SecretKindAccountingFraud
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		bEnt := ws.Entities.Get(edge.To)
		if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
			continue
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm)
		if !okF || fc.TaintedProceedsUSD <= 0 {
			continue
		}
		ensureStore()
		modern.UpsertSecret(sc, modern.SecretRecord{
			SubjectID:        actorID,
			RelatedEntityID:  bEnt.ID,
			Category:         modern.SecretCatFinancial,
			Kind:             modern.SecretKindAccountingFraud,
			Severity:         76,
			EvidenceStrength: 48,
			CreatedTick:      now,
			CountryISO3:      countryISO,
			IllicitAmountUSD: fc.TaintedProceedsUSD,
		})
	}

	// h) v2.19.0 V2230 §2.8: Organic NPC/firm secrets synced from real affairs, distressed firm fraud,
	// syndicate bribes across living entities + 1-hop witness-to-close-contact gossip.
	for _, eid := range ws.Entities.ByKind(kernel.KindBusiness) {
		bEnt := ws.Entities.Get(eid)
		if bEnt == nil || !bEnt.Alive {
			continue
		}
		fc, okF, _ := kernel.BorrowComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm)
		if !okF || (fc.DistressStreak < 3 && fc.TaintedProceedsUSD <= 0) {
			continue
		}
		var ownerID kernel.EntityID
		for _, ownEdge := range ws.Graph.Incoming(eid, kernel.RelOwns) {
			if ownEdge.From != 0 && ownEdge.From != actorID {
				ownerID = ownEdge.From
				break
			}
		}
		if ownerID == 0 {
			continue
		}
		ensureStore()
		modern.UpsertSecret(sc, modern.SecretRecord{
			SubjectID:        ownerID,
			RelatedEntityID:  bEnt.ID,
			Category:         modern.SecretCatFinancial,
			Kind:             modern.SecretKindAccountingFraud,
			Severity:         68,
			EvidenceStrength: 48,
			CreatedTick:      now,
			CountryISO3:      countryISO,
			IllicitAmountUSD: fc.TaintedProceedsUSD,
		})
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid == actorID {
			continue
		}
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if affair := modern.FindActiveAffairEdge(ws, pid); affair != nil {
			ensureStore()
			modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        pid,
				RelatedEntityID:  affair.To,
				Category:         modern.SecretCatPersonal,
				Kind:             modern.SecretKindHiddenAffair,
				Severity:         62,
				EvidenceStrength: 45,
				WitnessIDs:       []kernel.EntityID{affair.To},
				CreatedTick:      now,
				CountryISO3:      countryISO,
			})
		}
		if syn, okSyn, _ := kernel.BorrowComponent[modern.SyndicateProfileComponent](pEnt, ctx.Components, modern.CompSyndicate); okSyn && len(syn.Bribes) > 0 {
			ensureStore()
			modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        pid,
				Category:         modern.SecretCatCriminal,
				Kind:             modern.SecretKindBribery,
				Severity:         74,
				EvidenceStrength: 46,
				CreatedTick:      now,
				CountryISO3:      countryISO,
			})
		}
	}
	// 1-hop witness-to-close-contact gossip propagation along ws.Graph.
	if hasStore != nil && *hasStore && sc != nil {
		for i := range sc.Secrets {
			sec := &sc.Secrets[i]
			if sec.ExposedTick > 0 || len(sec.WitnessIDs) == 0 || len(sec.WitnessIDs) >= 6 {
				continue
			}
			for _, wid := range sec.WitnessIDs {
				if slices.Contains(sec.SilencedWitnessIDs, wid) {
					continue
				}
				for _, e := range ws.Graph.Outgoing(wid, kernel.RelFriend) {
					if e.Strength >= 72 && e.To != sec.SubjectID && !slices.Contains(sec.WitnessIDs, e.To) {
						gRNG := kernel.SplitRNG(ws.Seed, "secrets:gossip_1hop:"+sec.ID, wid, now)
						if gRNG.Float64() < 0.04 {
							sec.WitnessIDs = append(sec.WitnessIDs, e.To)
							sec.SpreadCount++
						}
						break
					}
				}
				if len(sec.WitnessIDs) >= 6 {
					break
				}
			}
		}
	}
	_ = hasStore
}

func (s *System) resolveMaturedOps(ctx *kernel.TickContext, sc *modern.SecretsStoreComponent) bool {
	ws := ctx.State
	now := ws.Clock.Tick
	if len(sc.ActiveOps) == 0 {
		return false
	}
	changed := false
	totalActiveOps := len(sc.ActiveOps)
	remaining := sc.ActiveOps[:0]
	for i := range sc.ActiveOps {
		op := sc.ActiveOps[i]
		if now < op.ResolveTick {
			remaining = append(remaining, op)
			continue
		}
		changed = true
		if totalActiveOps > 1 {
			op.DetectionRisk = kernel.Clamp(op.DetectionRisk*modern.CovertOpsExposureHeatMult(totalActiveOps), 0, 0.95)
		}
		switch op.OpKind {
		case modern.CovertOpPIBasic, modern.CovertOpPICorporate:
			s.resolvePIOp(ctx, sc, op)
		case modern.CovertOpCorpInsiderTip, modern.CovertOpCorpTradeSecret, modern.CovertOpCorpDirt:
			s.resolveCorpEspionageOp(ctx, sc, op)
		default:
		}
	}
	sc.ActiveOps = remaining
	return changed
}

func (s *System) resolvePIOp(ctx *kernel.TickContext, sc *modern.SecretsStoreComponent, op modern.CovertOpRecord) {
	ws := ctx.State
	now := ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "secrets:pi_resolve", op.TargetID, now)
	success := rng.Float64() < op.SuccessOdds
	detected := rng.Float64() < op.DetectionRisk

	if success {
		// Upgrade existing unexposed secret on TargetID or uncover an organic kompromat dossier.
		var targetSec *modern.SecretRecord
		for i := range sc.Secrets {
			sec := &sc.Secrets[i]
			if sec.ExposedTick == 0 && sec.SubjectID == op.TargetID {
				targetSec = sec
				break
			}
		}
		if targetSec == nil {
			kind := modern.SecretKindKompromat
			cat := modern.SecretCatCivic
			if op.OpKind == modern.CovertOpPICorporate {
				kind = modern.SecretKindAccountingFraud
				cat = modern.SecretCatFinancial
			}
			sev := 55.0 + rng.Float64()*30.0
			ev := 52.0 + rng.Float64()*32.0
			targetSec = modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        op.TargetID,
				Category:         cat,
				Kind:             kind,
				Severity:         sev,
				EvidenceStrength: ev,
				HolderIDs:        []kernel.EntityID{op.OperatorID},
				CreatedTick:      now,
			})
		} else {
			targetSec.HolderIDs = modern.AddUniqueEntityID(targetSec.HolderIDs, op.OperatorID)
			targetSec.EvidenceStrength = kernel.Clamp(targetSec.EvidenceStrength+15, 0, 100)
		}
		if targetSec != nil {
			modern.SetIntelKnowledge(sc, modern.IntelKnowledgeRecord{
				ViewerID:        op.OperatorID,
				SecretID:        targetSec.ID,
				Tier:            modern.IntelConfirmed,
				Confidence:      95,
				SourceChannel:   "pi",
				LastUpdatedTick: now,
			})
			ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_pi_success", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(op.TargetID),
				"Kind":   kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+targetSec.Kind, nil)),
			}), nil)
		}
	} else {
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_pi_empty", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(op.TargetID),
		}), nil)
	}

	if detected {
		s.applyOpDetectionFallout(ctx, op.OperatorID, op.TargetID, false)
	}
}

func (s *System) resolveCorpEspionageOp(ctx *kernel.TickContext, sc *modern.SecretsStoreComponent, op modern.CovertOpRecord) {
	ws := ctx.State
	now := ws.Clock.Tick
	rng := kernel.SplitRNG(ws.Seed, "secrets:corp_esp", op.TargetID, now)
	success := rng.Float64() < op.SuccessOdds
	detected := rng.Float64() < op.DetectionRisk

	if success {
		switch op.OpKind {
		case modern.CovertOpCorpInsiderTip:
			s.grantInsiderTip(ctx, sc, op)
		case modern.CovertOpCorpTradeSecret:
			sec := modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        op.OperatorID,
				RelatedEntityID:  op.TargetID,
				Category:         modern.SecretCatFinancial,
				Kind:             modern.SecretKindTradeSecretTheft,
				Severity:         74,
				EvidenceStrength: 50,
				CreatedTick:      now,
			})
			sectorID := ""
			if fEnt := ws.Entities.Get(op.TargetID); fEnt != nil {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
					sectorID = fc.SectorID
				}
			}
			secID := ""
			if sec != nil {
				secID = sec.ID
			}
			if ctx.Bus != nil {
				ctx.Bus.Emit(kernel.Event{
					Type: modern.EventTradeSecretStolen,
					Tick: now,
					Payload: modern.TradeSecretStolenPayload{
						SecretID:          secID,
						ThiefBusinessID:   op.BeneficiaryBizID,
						VictimFirmID:      op.TargetID,
						SectorID:          sectorID,
						ProductivityDelta: 0.18,
						ExpiresTick:       now + 12,
					},
				})
			}
			ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_trade_secret_stolen", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(op.TargetID),
			}), nil)
		case modern.CovertOpCorpDirt:
			sec := modern.UpsertSecret(sc, modern.SecretRecord{
				SubjectID:        op.TargetID,
				Category:         modern.SecretCatFinancial,
				Kind:             modern.SecretKindAccountingFraud,
				Severity:         72,
				EvidenceStrength: 66,
				HolderIDs:        []kernel.EntityID{op.OperatorID},
				CreatedTick:      now,
			})
			if sec != nil {
				modern.SetIntelKnowledge(sc, modern.IntelKnowledgeRecord{
					ViewerID:        op.OperatorID,
					SecretID:        sec.ID,
					Tier:            modern.IntelConfirmed,
					Confidence:      92,
					SourceChannel:   "corp_espionage",
					LastUpdatedTick: now,
				})
				ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_corp_dirt_found", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(op.TargetID),
				}), nil)
			}
		default:
		}
	} else {
		ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_corp_esp_failed", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(op.TargetID),
		}), nil)
	}

	if detected {
		s.applyOpDetectionFallout(ctx, op.OperatorID, op.TargetID, true)
	}
}

func (s *System) grantInsiderTip(ctx *kernel.TickContext, sc *modern.SecretsStoreComponent, op modern.CovertOpRecord) {
	ws := ctx.State
	now := ws.Clock.Tick
	mid := op.MarketID
	if mid == 0 {
		mid = op.TargetID
	}
	mEnt := ws.Entities.Get(mid)
	if mEnt == nil || !mEnt.Alive {
		return
	}
	mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
	if !okM {
		return
	}

	// Deterministic peek using the exact same SplitRNG tags as internal/systems/markets without importing it.
	var dir int
	var magBps int64
	var expires kernel.Tick
	if mc.IsCompanyListing {
		qTick := now + (3 - (now % 3))
		if qTick == now {
			qTick = now + 3
		}
		zEarn := kernel.SplitRNG(ws.Seed, "ipo_earnings", mid, qTick).NormFloat64()
		rawBps := int64(math.Round(zEarn * 550.0))
		if rawBps < 0 {
			dir = -1
			magBps = -rawBps
		} else {
			dir = 1
			magBps = max(int64(150), rawBps)
		}
		expires = qTick
	} else {
		nextTick := now + 1
		zIdio := kernel.SplitRNG(ws.Seed, "mkt_idio", mid, nextTick).NormFloat64()
		rawBps := int64(math.Round(zIdio * 320.0))
		if rawBps < 0 {
			dir = -1
			magBps = -rawBps
		} else {
			dir = 1
			magBps = max(int64(100), rawBps)
		}
		expires = nextTick
	}

	sec := modern.UpsertSecret(sc, modern.SecretRecord{
		SubjectID:        op.OperatorID,
		RelatedEntityID:  mid,
		Category:         modern.SecretCatFinancial,
		Kind:             modern.SecretKindInsiderTrading,
		Severity:         76,
		EvidenceStrength: 45,
		CreatedTick:      now,
	})
	srcSecID := ""
	if sec != nil {
		srcSecID = sec.ID
	}
	if len(sc.InsiderTips) >= modern.MaxInsiderTips {
		sc.InsiderTips = sc.InsiderTips[1:]
	}
	sc.InsiderTips = append(sc.InsiderTips, modern.InsiderTipRecord{
		ID:                 modern.NextSecretID(sc, "tip"),
		HolderID:           op.OperatorID,
		MarketID:           mid,
		TargetFirmID:       op.TargetID,
		PredictedDirection: dir,
		MagnitudeBps:       magBps,
		ExpiresTick:        expires,
		SourceSecretID:     srcSecID,
	})
	ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_insider_tip_acquired", map[string]kernel.ParamValue{
		"Market": kernel.EntityParam(mid),
	}), nil)
}

func (s *System) applyOpDetectionFallout(ctx *kernel.TickContext, operatorID, targetID kernel.EntityID, corporate bool) {
	ws := ctx.State
	opEnt := ws.Entities.Get(operatorID)
	if opEnt == nil || !opEnt.Alive {
		return
	}
	if corporate {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](opEnt, ctx.Components, modern.CompPerson); okP {
			pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+18, 0, 100)
			pc.IllicitHeat = kernel.Clamp(pc.IllicitHeat+15, 0, 100)
			pc.DelayedInvestigations = append(pc.DelayedInvestigations, modern.DelayedInvestigation{
				ID:           "corp_esp_inv",
				OffenseID:    modern.OffenseInsiderTrading,
				Class:        modern.OffenseClassFelWhiteCol,
				IllicitUSD:   2_500_000,
				AnnualHazard: 0.25,
				ExpiresTick:  ws.Clock.Tick + 36,
			})
			_ = kernel.SetComponent(opEnt, ctx.Components, modern.CompPerson, pc)
		}
	} else {
		modern.AddComplianceRisk(opEnt, ctx.Components, 6)
		for _, edge := range ws.Graph.Outgoing(operatorID, "") {
			if edge.To == targetID {
				edge.Strength = kernel.Clamp(edge.Strength-25, 0, 100)
			}
		}
	}
	ctx.RecordChronicle("secrets", kernel.NewTextRef("modern.chron.secret_op_detected", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(targetID),
	}), nil)
}

func (s *System) maintainTipsNDAsAndArchive(ctx *kernel.TickContext, sc *modern.SecretsStoreComponent, actorID kernel.EntityID) bool {
	ws := ctx.State
	now := ws.Clock.Tick
	changed := false

	// 1. Detect insider-tip consumption & prune expired tips.
	if len(sc.InsiderTips) > 0 {
		keptTips := sc.InsiderTips[:0]
		for i := range sc.InsiderTips {
			tip := sc.InsiderTips[i]
			if !tip.Consumed && tip.HolderID == actorID && len(ws.Graph.FindBetween(actorID, tip.MarketID, kernel.RelOwns)) > 0 {
				tip.Consumed = true
				changed = true
				if sec := modern.FindSecretByID(sc, tip.SourceSecretID); sec != nil && sec.ExposedTick == 0 {
					sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength+25, 0, 100)
					if sec.IllicitAmountUSD < 5_000_000 {
						sec.IllicitAmountUSD = 5_000_000
					}
				}
			}
			if now <= tip.ExpiresTick {
				keptTips = append(keptTips, tip)
			} else {
				changed = true
			}
		}
		sc.InsiderTips = keptTips
	}

	// 2. Clean inactive/expired NDA links.
	archivedIdx := make([]int, 0)
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.NDAContractID != 0 {
			c := ws.Contracts.Get(sec.NDAContractID)
			if c == nil || !c.Active || (sec.NDAExpiresTick > 0 && now >= sec.NDAExpiresTick) {
				sec.NDAContractID = 0
				sec.SilencedWitnessIDs = nil
				changed = true
			}
		}
		if sec.ExposedTick > 0 {
			archivedIdx = append(archivedIdx, i)
		}
	}

	// 3. Prune archived exposed secrets older than 60 ticks beyond MaxArchivedSecrets.
	if len(archivedIdx) > modern.MaxArchivedSecrets {
		toDrop := len(archivedIdx) - modern.MaxArchivedSecrets
		dropIDs := make(map[string]bool, toDrop)
		for _, idx := range archivedIdx {
			if toDrop <= 0 {
				break
			}
			if now-sc.Secrets[idx].ExposedTick >= 60 {
				dropIDs[sc.Secrets[idx].ID] = true
				toDrop--
			}
		}
		if len(dropIDs) > 0 {
			kept := sc.Secrets[:0]
			for i := range sc.Secrets {
				if !dropIDs[sc.Secrets[i].ID] {
					kept = append(kept, sc.Secrets[i])
				}
			}
			sc.Secrets = kept
			changed = true
		}
	}
	return changed
}

func (s *System) rollPassiveLeaks(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, sc *modern.SecretsStoreComponent) bool {
	ws := ctx.State
	now := ws.Clock.Tick
	var cc modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}
	hasBribeShield := false
	if cc.RuleOfLaw < 60 {
		if syn, okS, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate); okS {
			if modern.HasActiveBribeRole(syn, modern.BribeCivicPolitician) || modern.HasActiveBribeRole(syn, modern.BribePoliceChief) {
				hasBribeShield = true
			}
		}
	}
	hasPublicIPO := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, ctx.Components, modern.CompFirm); okF && fc.PublicMarketID != 0 {
				hasPublicIPO = true
				break
			}
		}
	}

	changed := false
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.ExposedTick > 0 || sec.SubjectID != actor.ID {
			continue
		}
		if sec.StatuteExpiryTick > 0 && now >= sec.StatuteExpiryTick {
			continue
		}
		// Count unsilenced witnesses & hostile external holders.
		unsilenced := 0
		var firstWitness kernel.EntityID
		for _, wid := range sec.WitnessIDs {
			if !slices.Contains(sec.SilencedWitnessIDs, wid) {
				unsilenced++
				if firstWitness == 0 {
					firstWitness = wid
				}
			}
		}
		var hostileHolder kernel.EntityID
		for _, hid := range sec.HolderIDs {
			if hid != actor.ID {
				hostileHolder = hid
				break
			}
		}

		// Whistleblower annual hazard.
		wFactors := []modern.LogOddsFactor{
			{LabelKey: "witnesses", LogOddsDelta: 0.28 * float64(min(unsilenced, 4))},
			{LabelKey: "evidence", LogOddsDelta: 0.015 * (sec.EvidenceStrength - 45.0)},
		}
		pWhistleYr := modern.ComputeLogOdds(0.05, wFactors, 0.005, 0.75).FinalOdds
		if sec.NDAContractID != 0 {
			pWhistleYr *= 0.25
		}
		if hasBribeShield {
			pWhistleYr *= 0.65
		}

		// Investigative press annual hazard.
		pFactors := []modern.LogOddsFactor{
			{LabelKey: "press_freedom", LogOddsDelta: modern.PressFreedomLogOdds(cc.CivicTrack)},
		}
		if actor.BaseStats["core:stat:reputation"] >= 60 {
			pFactors = append(pFactors, modern.LogOddsFactor{LabelKey: "rep", LogOddsDelta: 0.35})
		}
		if pc.CivicOffice != nil && pc.CivicOffice.Rung >= 1 {
			pFactors = append(pFactors, modern.LogOddsFactor{LabelKey: "civic", LogOddsDelta: 0.45})
		}
		if hasPublicIPO {
			pFactors = append(pFactors, modern.LogOddsFactor{LabelKey: "ipo", LogOddsDelta: 0.35})
		}
		if pc.OffshoreBalanceUSD >= 50_000_000 {
			pFactors = append(pFactors, modern.LogOddsFactor{LabelKey: "offshore", LogOddsDelta: 0.30})
		}
		pPressYr := modern.ComputeLogOdds(0.03, pFactors, 0.004, 0.65).FinalOdds
		if sc.CounterIntelActorID == actor.ID && sc.CounterIntelUntilTick > now {
			pPressYr *= 0.60
		}
		if hasBribeShield {
			pPressYr *= 0.65
		}

		pTick := modern.AnnualToTickHazard(kernel.Clamp(pWhistleYr+pPressYr, 0, 0.90), 12)
		rng := kernel.SplitRNG(ws.Seed, "secrets:leak_roll:"+sec.ID, sec.SubjectID, now)
		// v2.19.0 I5: Discrete-time SIR rumor/secret diffusion over WitnessIDs & graph edges.
		if unsilenced > 0 {
			sirSpread, sirExposed := modern.StepSecretSIR(sec.Severity, unsilenced, 50.0, rng)
			if sirSpread > 0 {
				sec.SpreadCount += sirSpread
				changed = true
			}
			if sirExposed && sec.EvidenceStrength >= 60 {
				if modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelPress, false, 0) {
					changed = true
				}
				continue
			}
		}
		if rng.Float64() >= pTick {
			continue
		}

		// Dawn-raid / high-RoL immediate exposure when evidence >= 85 && RuleOfLaw >= 75.
		if sec.EvidenceStrength >= 85 && cc.RuleOfLaw >= 75 {
			if modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelRegAudit, false, 0) {
				changed = true
			}
			continue
		}

		// Otherwise enqueue interactive dilemma if queue is clear.
		if len(ws.PendingInterrupts) == 0 {
			anchorLocal := modern.ConvertCurrencyFX(ws, modern.ScaleUSDReal2026ToLocal(modern.NDAAnchorUSD(sec.Severity), cc.CPIIndex, 1.0), kernel.ReserveCurrency, cc.Currency)
			if anchorLocal < 10_000 {
				anchorLocal = 10_000
			}
			switch {
			case hostileHolder != 0:
				sec.LeverageDemandActive = true
				sec.DemanderID = hostileHolder
				sec.DemandAmountLocal = anchorLocal
				sec.DemandCurrency = cc.Currency
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildBlackmailDemandInterrupt(now, *sec, hostileHolder, anchorLocal, cc.Currency))
				if ctx.Bus != nil {
					ctx.Bus.Emit(kernel.Event{
						Type: modern.EventSecretBlackmailDemanded,
						Tick: now,
						Payload: modern.SecretBlackmailPayload{
							SecretID:          sec.ID,
							SubjectID:         sec.SubjectID,
							DemanderID:        hostileHolder,
							DemandAmountLocal: anchorLocal,
							Currency:          cc.Currency,
						},
					})
				}
				changed = true
			case firstWitness != 0:
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildWhistleblowerWarningInterrupt(now, *sec, firstWitness, anchorLocal, cc.Currency))
				changed = true
			default:
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildPressInquiryInterrupt(now, *sec, anchorLocal, cc.Currency))
				changed = true
			}
		}
	}
	return changed
}

func (s *System) onContractDefault(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.ContractDefaultPayload)
	if !ok || p.Kind != modern.ContractKindNDAHushMoney {
		return nil
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	dirty := false
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.NDAContractID != p.ContractID {
			continue
		}
		sec.NDAContractID = 0
		sec.SilencedWitnessIDs = nil
		dirty = true
		if sec.ExposedTick == 0 && sec.SubjectID == ws.ActiveActorID {
			ccy := kernel.ReserveCurrency
			var catchup kernel.Amount = 500_000
			if c := ws.Contracts.Get(p.ContractID); c != nil {
				ccy = c.Resource
				if c.Amount > 0 {
					catchup = c.Amount * 2
				}
			}
			ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildNDABreachInterrupt(ws.Clock.Tick, *sec, p.PayeeID, catchup, ccy))
		}
	}
	if dirty && storeEnt != nil {
		return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	return nil
}

func (s *System) onPersonDied(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.PersonDiedPayload)
	if !ok || p.PersonID == 0 {
		return nil
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	dirty := false
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		wasHolder := slices.Contains(sec.HolderIDs, p.PersonID)
		wasWitness := slices.Contains(sec.WitnessIDs, p.PersonID)
		if !wasHolder && !wasWitness {
			continue
		}
		sec.HolderIDs = modern.RemoveEntityID(sec.HolderIDs, p.PersonID)
		sec.WitnessIDs = modern.RemoveEntityID(sec.WitnessIDs, p.PersonID)
		sec.SilencedWitnessIDs = modern.RemoveEntityID(sec.SilencedWitnessIDs, p.PersonID)
		dirty = true
		if sec.ExposedTick == 0 && sec.Severity >= 75 && sec.SubjectID == ws.ActiveActorID && len(ws.PendingInterrupts) == 0 {
			rng := kernel.SplitRNG(ws.Seed, "secrets:deadman:"+sec.ID, p.PersonID, ws.Clock.Tick)
			if rng.Float64() < 0.25 {
				ccy := kernel.ReserveCurrency
				var vaultCost kernel.Amount = 1_500_000
				if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
					if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
						if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
							if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC {
								ccy = cc.Currency
								vaultCost = modern.ConvertCurrencyFX(ws, modern.ScaleUSDReal2026ToLocal(1_500_000, cc.CPIIndex, 1.0), kernel.ReserveCurrency, cc.Currency)
							}
						}
					}
				}
				ws.PendingInterrupts = append(ws.PendingInterrupts, modern.BuildDeadMansSwitchInterrupt(ws.Clock.Tick, *sec, p.PersonID, vaultCost, ccy))
			}
		}
	}
	if dirty && storeEnt != nil {
		return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	return nil
}

func (s *System) onRedenominate(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	dirty := false
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.DemandCurrency == p.Currency && sec.DemandAmountLocal > 0 {
			if scaled, err := kernel.MulDiv(sec.DemandAmountLocal, 1, p.Factor); err == nil {
				sec.DemandAmountLocal = max(kernel.Amount(1), scaled)
				dirty = true
			}
		}
		if p.Currency == kernel.ReserveCurrency && sec.IllicitAmountUSD > 0 {
			if scaled, err := kernel.MulDiv(sec.IllicitAmountUSD, 1, p.Factor); err == nil {
				sec.IllicitAmountUSD = max(kernel.Amount(1), scaled)
				dirty = true
			}
		}
	}
	for i := range sc.ActiveOps {
		op := &sc.ActiveOps[i]
		if op.Currency == p.Currency && op.EscrowCostLocal > 0 {
			if scaled, err := kernel.MulDiv(op.EscrowCostLocal, 1, p.Factor); err == nil {
				op.EscrowCostLocal = max(kernel.Amount(1), scaled)
				dirty = true
			}
		}
	}
	if dirty && storeEnt != nil {
		return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	return nil
}

func (s *System) onFirmBankrupt(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.FirmBankruptPayload)
	if !ok || p.FirmID == 0 {
		return nil
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	dirty := false
	keptOps := sc.ActiveOps[:0]
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].TargetID == p.FirmID {
			dirty = true
			continue
		}
		keptOps = append(keptOps, sc.ActiveOps[i])
	}
	sc.ActiveOps = keptOps
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.ExposedTick == 0 && sec.Kind == modern.SecretKindAccountingFraud && (sec.SubjectID == p.FirmID || sec.RelatedEntityID == p.FirmID) {
			if modern.EmitSecretExposure(ctx, sec, modern.ExposureChannelRegAudit, false, 0) {
				dirty = true
			}
		}
	}
	if dirty && storeEnt != nil {
		return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	return nil
}

func (s *System) onTaxAudit(ctx *kernel.TickContext, ev kernel.Event) error {
	p, ok := ev.Payload.(modern.TaxAuditPayload)
	if !ok || p.PersonID == 0 {
		return nil
	}
	ws := ctx.State
	storeEnt, sc, okS := modern.FindSecretsStore(ws, ctx.Components)
	if !okS {
		return nil
	}
	dirty := false
	for i := range sc.Secrets {
		sec := &sc.Secrets[i]
		if sec.ExposedTick == 0 && sec.SubjectID == p.PersonID &&
			(sec.Kind == modern.SecretKindUndeclaredOffshore || sec.Kind == modern.SecretKindAccountingFraud) {
			sec.EvidenceStrength = kernel.Clamp(sec.EvidenceStrength+20, 0, 100)
			dirty = true
		}
	}
	if dirty && storeEnt != nil {
		return kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	return nil
}

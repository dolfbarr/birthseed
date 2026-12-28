package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// --- 4. BuyItem / SellItem ---

type BuyItemPayload struct {
	ItemDefID        string  `json:"item_def_id"`
	FinanceAutoLoan  bool    `json:"finance_auto_loan,omitempty"`
	DownPaymentPct   float64 `json:"down_payment_pct,omitempty"`
	TermMonths       int     `json:"term_months,omitempty"` // 36, 48, 60
	TradeInVehicleID string  `json:"trade_in_vehicle_id,omitempty"`
}

type buyItemPlan struct {
	ActorID            kernel.EntityID
	CountryID          kernel.EntityID
	ItemDef            kernel.ItemDef
	PriceLocal         kernel.Amount
	UpkeepLocal        kernel.Amount
	Currency           kernel.ResourceID
	CountryISO3        string
	HouseholdPool      kernel.EntityID
	DepthUSD           kernel.Amount
	IsExam             bool
	NeedsRecert        bool
	FinalOdds          float64
	FinanceAutoLoan    bool
	DownPayment        kernel.Amount
	LoanPrincipal      kernel.Amount
	LoanRate           float64
	LoanSpread         float64
	LoanTermMonths     int
	LoanMonthlyPmt     kernel.Amount
	TradeInVehicleID   string
	TradeInItemEntID   kernel.EntityID
	TradeInRelID       kernel.RelationID
	TradeInCreditLocal kernel.Amount
}

type buyItemHandler struct{ eng *Engine }

func (h *buyItemHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p BuyItemPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	def, ok := h.eng.Bundle.ItemDef(p.ItemDefID)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown item %q", ErrInvalidCommand, p.ItemDefID)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable while incarcerated",
		}
	}
	elig := h.eng.evaluateItemEligibility(state, actor, pc, cc, def)
	if !elig.Eligible {
		switch {
		case elig.AlreadyOwned:
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusCompleted,
				Detail: elig.RawErr,
			}
		case elig.MinAge > 0 || elig.MaxAge > 0:
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: elig.MinAge,
				MaxAge: elig.MaxAge,
				Detail: elig.RawErr,
			}
		case elig.CooldownMonths > 0:
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: elig.CooldownMonths,
				Detail:         elig.RawErr,
			}
		default:
			var code ErrorCode
			if elig.RawErr == "requires_coastal_city" {
				code = "modern.err.requires_coastal_city"
			}
			en := elig.ReasonEN
			if en == "" {
				en = "Prereq"
			}
			ru := elig.ReasonRU
			if ru == "" {
				ru = "Условие"
			}
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				Code:         code,
				PrereqTextEN: en,
				PrereqTextRU: ru,
				Detail:       elig.RawErr,
			}
		}
	}
	var carPtr *modern.CareerComponent
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); okC && car.EmployerID != 0 {
		carPtr = &car
	}
	nwUSD := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
	spreadAdd, _, tradeWar := macroCreditHooks(state, h.eng.Components, city.CountryID)
	priceLocal, upkeepLocal := modern.ComputeItemPricingWithShock(state, h.eng.Components, &city, &cc, carPtr, def, nwUSD, tradeWar)
	if def.EffectiveSurface() == kernel.SurfaceSubscription {
		priceLocal = upkeepLocal
	} else if elig.NeedsRecert {
		feeMult := elig.RecertFeeMult
		if feeMult <= 0 {
			feeMult = 0.35
		}
		priceLocal = kernel.Amount(math.Round(float64(priceLocal) * feeMult))
		if priceLocal < 100 {
			priceLocal = 100
		}
	}
	// v2.17.0 G4: Military Aviator >= 60m flight duty grants -60% ATPL licensing fee credit.
	if def.ID == "atpl_pilot_license" && modern.HasMilitaryAviatorATPLCredit(pc.Military) && priceLocal > 100 {
		if disc, errD := kernel.MulDiv(priceLocal, 40, 100); errD == nil && disc >= 100 {
			priceLocal = disc
		}
	}
	// v2.19.0 I2: Health-system subsidy on assistive devices (wheelchairs, hearing aids, cochlear, Braille, AAC).
	if modern.IsAssistiveItemDef(def) && priceLocal > 100 {
		oopMult := modern.AssistiveDeviceOOPMultiplier(cc.HealthcareRegime, carPtr != nil)
		oopBps := int64(math.Round(oopMult * 10_000))
		if disc, errD := kernel.MulDiv(priceLocal, oopBps, 10_000); errD == nil && disc >= 100 {
			priceLocal = disc
		}
	}
	isExam := def.EffectiveSurface() == kernel.SurfaceCredential && def.ExamBaseOdds > 0 && def.ExamBaseOdds < 1.0
	_, isVehiclePurchase := modern.VehicleKindForItemDef(def)
	var tradeInEntID kernel.EntityID
	var tradeInRelID kernel.RelationID
	var tradeInCreditLocal kernel.Amount
	if p.TradeInVehicleID != "" {
		if !isVehiclePurchase {
			return ActionPlan{}, fmt.Errorf("%w: trade_in_vehicle_id only applies when buying a vehicle", ErrInvalidCommand)
		}
		gc := h.eng.readGarageReadOnly(state, actor)
		_, veh, okV := modern.FindGarageVehicle(gc, p.TradeInVehicleID)
		if !okV {
			return ActionPlan{}, fmt.Errorf("%w: vehicle %q not found in garage", ErrInvalidCommand, p.TradeInVehicleID)
		}
		if veh.ItemID == def.ID {
			return ActionPlan{}, fmt.Errorf("%w: trade-in vehicle must differ from purchased vehicle", ErrInvalidCommand)
		}
		if veh.ItemEntityID != 0 {
			rels := state.Graph.FindBetween(actor.ID, veh.ItemEntityID, kernel.RelOwns)
			if len(rels) == 0 {
				return ActionPlan{}, fmt.Errorf("%w: trade-in vehicle item not owned", ErrInvalidCommand)
			}
			tradeInEntID = veh.ItemEntityID
			tradeInRelID = rels[0]
			if itEnt := state.Entities.Get(veh.ItemEntityID); itEnt != nil && itEnt.Alive {
				if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, h.eng.Components, modern.CompItem); okIC && ic.IsHeirloom {
					return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "item_is_protected_heirloom"}
				}
			}
		}
		creditUSD := modern.EstimateVehicleTradeInValueUSD(veh, state.Clock.Tick)
		tradeInCreditLocal = modern.ConvertCurrencyFX(state, creditUSD, state.ReserveCurrency(), cc.Currency)
	} else if isVehiclePurchase {
		gc := h.eng.readGarageReadOnly(state, actor)
		if len(gc.Vehicles) >= modern.MaxGarageVehicles {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: fmt.Sprintf("garage capacity reached (%d/%d vehicles)", len(gc.Vehicles), modern.MaxGarageVehicles),
			}
		}
	}
	if p.FinanceAutoLoan {
		if !slices.Contains(def.GrantedTags, "vehicle") || def.EffectiveSurface() != kernel.SurfaceStore || isExam || elig.NeedsRecert {
			return ActionPlan{}, fmt.Errorf("%w: auto loan financing only available on qualifying vehicles", ErrInvalidCommand)
		}
		if pc.AgeYears < 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
		}
		if pc.LegalStatus == modern.LegalStatusIncarcerated {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot finance vehicle while incarcerated"}
		}
		if state.Clock.Tick < pc.BankruptUntilTick {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Post-bankruptcy lock",
				PrereqTextRU: "Ограничение банкротства",
				Detail:       "auto loan unavailable during bankruptcy",
			}
		}
		cs := actor.BaseStats["core:stat:credit_score"]
		if cs < 580 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqTextEN: "Credit 580+", PrereqTextRU: "Рейтинг 580+",
				Detail: "credit score below minimum 580 for auto loan",
			}
		}
		pct := clampFloat(p.DownPaymentPct, 0.15, 0.80)
		if p.DownPaymentPct <= 0 {
			pct = 0.20
		}
		term := p.TermMonths
		if term != 36 && term != 48 && term != 60 {
			term = 48
		}
		downAmt, _ := kernel.MulDiv(priceLocal, int64(math.Round(pct*10_000)), 10_000)
		if downAmt < 100 {
			downAmt = 100
		}
		if downAmt >= priceLocal {
			downAmt = priceLocal - 1
		}
		loanPrincipal := priceLocal - downAmt
		policyRate := 0.04
		if cEnt := state.Entities.Get(city.CountryID); cEnt != nil {
			policyRate = cEnt.BaseStats["modern:stat:policy_rate"]
		}
		apr, baseSpread := modern.ComputeAutoLoanAnnualRate(policyRate, cs, spreadAdd)
		monthlyPmt := modern.AmortizedMonthlyPayment(loanPrincipal, apr, term)

		qualIncome := h.eng.qualifyingMonthlyIncomeLocal(state, actor, pc, cc)
		if carPtr != nil {
			gross := modern.ConvertCurrencyFX(state, carPtr.MonthlySalary, carPtr.Currency, cc.Currency)
			if gross > qualIncome {
				qualIncome = gross
			}
		}
		existingDebt := h.eng.activeMonthlyDebtLocal(state, actor.ID, cc.Currency)
		maxDebt, _ := kernel.MulDiv(qualIncome, 45, 100)
		if monthlyPmt+existingDebt > maxDebt {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.income_dti",
				Detail: "auto loan fails 45% DTI underwriting",
			}
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, downAmt) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusNeedCash, RequiredMinor: downAmt, RequiredCcy: cc.Currency,
				Detail: "insufficient funds for auto loan down payment",
			}
		}
		itemName := h.eng.RenderTextRef("en", kernel.NewTextRef(def.NameKey, nil))
		nameRef := kernel.NewTextRef(def.NameKey, nil)
		return ActionPlan{
			CommandType: CmdBuyItem,
			GuaranteedDeltas: []PlanDelta{
				{
					Label: kernel.NewTextRef("modern.delta.item", nil), Before: "—", After: itemName, AfterRef: &nameRef,
					Delta: "-" + h.eng.FormatDisplayMoney(downAmt, cc.Currency),
				},
				{
					Label:  kernel.NewTextRef("modern.delta.auto_loan", nil),
					Before: h.eng.FormatDisplayMoney(existingDebt, cc.Currency),
					After:  h.eng.FormatDisplayMoney(existingDebt+monthlyPmt, cc.Currency),
					Delta:  fmt.Sprintf("+%s/mo (%dm)", h.eng.FormatDisplayMoney(monthlyPmt, cc.Currency), term),
					DeltaRef: textRefPtr("modern.preview.plus_money_mo_term", map[string]kernel.ParamValue{
						"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(monthlyPmt, cc.Currency)),
						"Term":   kernel.IntParam(int64(term)),
					}),
				},
			},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: buyItemPlan{
				ActorID: actor.ID, CountryID: city.CountryID, ItemDef: def, PriceLocal: priceLocal, UpkeepLocal: upkeepLocal,
				Currency: cc.Currency, CountryISO3: cc.ISO3, HouseholdPool: cc.HouseholdPoolID, DepthUSD: city.MonthlyDepthUSD,
				FinalOdds: 1.0, FinanceAutoLoan: true, DownPayment: downAmt, LoanPrincipal: loanPrincipal,
				LoanRate: apr, LoanSpread: baseSpread, LoanTermMonths: term, LoanMonthlyPmt: monthlyPmt,
			},
		}, nil
	}

	netPriceLocal := priceLocal - tradeInCreditLocal
	if netPriceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, netPriceLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: netPriceLocal,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for item %q", def.ID),
		}
	}
	itemNameKey := def.NameKey
	if isExam {
		if locKey := modern.LocalizedLicenseExamKey(def.ID, cc.ISO3); locKey != "" {
			itemNameKey = locKey
		}
	}
	itemNameRef := kernel.NewTextRef(itemNameKey, nil)
	itemName := h.eng.RenderTextRef("en", itemNameRef)

	if isExam {
		odds := h.eng.computeCredentialExamOddsWithRecert(state, actor, pc, def, elig)
		dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
		for _, f := range odds.Factors {
			dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}
		return ActionPlan{
			CommandType: CmdBuyItem,
			GuaranteedDeltas: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.license_exam", nil),
				Before:   "—",
				After:    itemName,
				AfterRef: &itemNameRef,
				Delta:    "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{
				BaseRate:      odds.BaseRate,
				Factors:       dtoFactors,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
			OnSuccess: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.item", nil),
				Before:   "—",
				After:    itemName,
				AfterRef: &itemNameRef,
				Delta:    "Passed licensing exam",
				DeltaRef: textRefPtr("modern.preview.passed_licensing_exam", nil),
			}},
			OnFailure: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.license_exam", nil),
				Before:   "—",
				After:    "Retake in 3 months",
				AfterRef: textRefPtr("modern.preview.retake_3m", nil),
				Delta:    "+6 Stress, +2 Education (fee non-refundable)",
				DeltaRef: textRefPtr("modern.preview.exam_fail_delta", nil),
			}},
			InternalData: buyItemPlan{
				ActorID:       actor.ID,
				ItemDef:       def,
				PriceLocal:    priceLocal,
				UpkeepLocal:   upkeepLocal,
				Currency:      cc.Currency,
				CountryISO3:   cc.ISO3,
				HouseholdPool: cc.HouseholdPoolID,
				DepthUSD:      city.MonthlyDepthUSD,
				IsExam:        true,
				NeedsRecert:   elig.NeedsRecert,
				FinalOdds:     odds.FinalOdds,
			},
		}, nil
	}

	deltaLabel := kernel.NewTextRef("modern.delta.item", nil)
	deltaAfter := "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency)
	var deltaRef *kernel.TextRef
	if def.EffectiveSurface() == kernel.SurfaceSubscription {
		deltaLabel = kernel.NewTextRef("modern.delta.subscription", nil)
		deltaAfter = "-" + h.eng.FormatDisplayMoney(priceLocal, cc.Currency) + "/mo"
		deltaRef = textRefPtr("modern.preview.minus_money_mo", map[string]kernel.ParamValue{"Amount": kernel.StrParam(h.eng.FormatDisplayMoney(priceLocal, cc.Currency))})
	}
	return ActionPlan{
		CommandType: CmdBuyItem,
		GuaranteedDeltas: []PlanDelta{{
			Label:    deltaLabel,
			Before:   "—",
			After:    itemName,
			AfterRef: &itemNameRef,
			Delta:    deltaAfter,
			DeltaRef: deltaRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: buyItemPlan{
			ActorID:            actor.ID,
			ItemDef:            def,
			PriceLocal:         priceLocal,
			UpkeepLocal:        upkeepLocal,
			Currency:           cc.Currency,
			CountryISO3:        cc.ISO3,
			HouseholdPool:      cc.HouseholdPoolID,
			DepthUSD:           city.MonthlyDepthUSD,
			IsExam:             false,
			NeedsRecert:        elig.NeedsRecert,
			FinalOdds:          1.0,
			TradeInVehicleID:   p.TradeInVehicleID,
			TradeInItemEntID:   tradeInEntID,
			TradeInRelID:       tradeInRelID,
			TradeInCreditLocal: tradeInCreditLocal,
		},
	}, nil
}

func (h *buyItemHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(buyItemPlan)
	if !ok {
		return fmt.Errorf("%w: invalid buy_item plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	catTag := "item:buy"
	if p.FinanceAutoLoan {
		catTag = "item:auto_down_payment"
	} else if p.ItemDef.EffectiveSurface() == kernel.SurfaceSubscription {
		catTag = "subscription:enroll"
	}
	upfront := p.PriceLocal
	if p.FinanceAutoLoan {
		upfront = p.DownPayment
	}
	if p.TradeInCreditLocal > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdPool, p.ActorID, p.Currency, p.TradeInCreditLocal, "garage:trade_in_credit", true); err != nil {
			return err
		}
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdPool, p.Currency, p.Currency, upfront, depth, catTag); err != nil {
		return err
	}
	if p.TradeInItemEntID != 0 {
		ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", p.TradeInItemEntID))
		if p.TradeInRelID != 0 {
			ws.Graph.Remove(p.TradeInRelID)
		}
		if oldEnt := ws.Entities.Get(p.TradeInItemEntID); oldEnt != nil {
			oldEnt.Alive = false
		}
	}
	if p.IsExam && ws.RNG.Float64() >= p.FinalOdds {
		// Failed licensing exam: fee retained, +6 Stress, +2 Education, 3-month retake cooldown.
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			if pc.LicenseRetakeCooldown == nil {
				pc.LicenseRetakeCooldown = make(map[string]kernel.Tick)
			}
			pc.LicenseRetakeCooldown[p.ItemDef.ID] = ws.Clock.Tick + 3
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_failed", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
		return nil
	}

	if p.NeedsRecert {
		if existingEnt, existingIC, has := h.eng.findOwnedItemByDef(ws, p.ActorID, p.ItemDef.ID); has {
			// v2.17.0 G3: Cross-system foreign medical/legal relicensing enters a 3-12m supervised adaptation bridge.
			_, adaptMo := modern.ForeignRelicensingAdaptationPolicy(existingIC.JurisdictionISO3, p.CountryISO3, p.ItemDef.ID)
			if adaptMo > 0 {
				if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
					pc.LicenseAdaptations = append(pc.LicenseAdaptations, modern.LicenseAdaptationState{
						ItemDefID:   p.ItemDef.ID,
						TargetISO3:  p.CountryISO3,
						MonthsLeft:  adaptMo,
						TotalMonths: adaptMo,
						StartedTick: ws.Clock.Tick,
					})
					if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
						return err
					}
					locKey := modern.LocalizedLicenseExamKey(p.ItemDef.ID, p.CountryISO3)
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_adaptation_started", map[string]kernel.ParamValue{
						"Months":  kernel.IntParam(int64(adaptMo)),
						"License": kernel.RefParam(kernel.NewTextRef(locKey, nil)),
						"Country": kernel.StrParam(p.CountryISO3),
					}), nil)
					return nil
				}
			}
			existingIC.JurisdictionISO3 = p.CountryISO3
			if err := kernel.SetComponent(existingEnt, ctx.Components, modern.CompItem, existingIC); err != nil {
				return err
			}
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_recertified", map[string]kernel.ParamValue{
				"Item":    kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
				"Country": kernel.StrParam(p.CountryISO3),
			}), nil)
			h.refreshJobBoardAfterCredential(ctx, actor, p)
			return nil
		}
	}

	surface := p.ItemDef.EffectiveSurface()
	var itemEnt *kernel.Entity
	if surface == kernel.SurfaceSubscription {
		if existingEnt, existingIC, has := h.eng.findOwnedItemByDef(ws, p.ActorID, p.ItemDef.ID); has {
			existingIC.Surface = string(surface)
			existingIC.Slot = p.ItemDef.Slot
			existingIC.Currency = p.Currency
			existingIC.PurchasePrice = 0
			existingIC.UpkeepMonthly = p.UpkeepLocal
			existingIC.Liquidity = 0
			existingIC.AcquiredTick = ws.Clock.Tick
			existingIC.JurisdictionISO3 = p.CountryISO3
			existingIC.SubscriptionActive = true
			existingIC.SubscribedMonths = 1
			existingIC.MissedUpkeepMonths = 0
			existingIC.UpkeepLapsed = false
			if err := kernel.SetComponent(existingEnt, ctx.Components, modern.CompItem, existingIC); err != nil {
				return err
			}
			itemEnt = existingEnt
		}
	}
	if itemEnt == nil {
		purchasePrice := p.PriceLocal
		if surface == kernel.SurfaceSubscription {
			purchasePrice = 0
		}
		itemEnt = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindItem,
			DefID:     p.ItemDef.ID,
			NameRef:   kernel.NewTextRef(p.ItemDef.NameKey, nil),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		if err := kernel.SetComponent(itemEnt, ctx.Components, modern.CompItem, modern.ItemComponent{
			DefID:                p.ItemDef.ID,
			Surface:              string(surface),
			Slot:                 p.ItemDef.Slot,
			Currency:             p.Currency,
			PurchasePrice:        purchasePrice,
			UpkeepMonthly:        p.UpkeepLocal,
			Liquidity:            p.ItemDef.Liquidity,
			DepreciationPerMonth: p.ItemDef.DepreciationPerMonth,
			AppreciationPerMonth: p.ItemDef.AppreciationPerMonth,
			AcquiredTick:         ws.Clock.Tick,
			JurisdictionISO3:     p.CountryISO3,
			SubscriptionActive:   surface == kernel.SurfaceSubscription,
			SubscribedMonths:     1,
		}); err != nil {
			return err
		}
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: itemEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	}

	tag := fmt.Sprintf("item:%d", itemEnt.ID)
	ws.Modifiers.RemoveBySourceTag(tag)
	for i, m := range p.ItemDef.GrantedModifiers {
		_ = ws.Modifiers.Add(kernel.Modifier{
			ID:        fmt.Sprintf("%s:%d", tag, i),
			EntityID:  p.ActorID,
			Stat:      m.Stat,
			Op:        m.Op,
			Value:     m.Value,
			Source:    kernel.NewTextRef(p.ItemDef.NameKey, nil),
			SourceTag: tag,
		})
	}
	if p.ItemDef.Effects.ExamPassOneShotEdu > 0 {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
			addSoftCapStatDelta(actor, pc, true, "core:stat:education", p.ItemDef.Effects.ExamPassOneShotEdu)
		}
	}
	if p.ItemDef.ID == "tax_legal_retainer" {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC && !pc.TaxRetainerActive {
			pc.TaxRetainerActive = true
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
	if _, isVeh := modern.VehicleKindForItemDef(p.ItemDef); isVeh {
		modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	}

	if p.FinanceAutoLoan && p.LoanPrincipal > 0 && itemEnt != nil {
		loanEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindLoan, DefID: "modern:loan:auto",
			NameRef: kernel.NewTextRef("modern.loan_kind.auto", nil), CreatedAt: ws.Clock.Tick, Alive: true,
		})
		contract := ws.Contracts.Add(kernel.Contract{
			Kind: "auto_loan", Direction: kernel.DirectionOutflow, Priority: kernel.PrioritySecuredDebt,
			Payer: p.ActorID, Payee: p.HouseholdPool, Resource: p.Currency, Amount: p.LoanMonthlyPmt,
			CollateralEntityID: itemEnt.ID, OnDefault: kernel.DefaultGracePeriod, GraceLimit: 2,
			Source: kernel.NewTextRef(p.ItemDef.NameKey, nil), CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.LoanTermMonths), Active: true,
		})
		_ = kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindAuto, RateType: modern.RateTypeFixed, CountryID: p.CountryID,
			Currency: p.Currency, LenderID: p.HouseholdPool, CollateralEntityID: itemEnt.ID, ContractID: contract.ID,
			OriginalPrincipal: p.LoanPrincipal, RemainingPrincipal: p.LoanPrincipal,
			AnnualRate: p.LoanRate, BaseSpread: p.LoanSpread, InitialRate: p.LoanRate,
			TermMonths: p.LoanTermMonths, RemainingMonths: p.LoanTermMonths,
		})
		ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
	}

	switch {
	case p.IsExam:
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_passed", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
	case surface == kernel.SurfaceSubscription:
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.policy_enrolled", map[string]kernel.ParamValue{
			"Item":    kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
			"Monthly": kernel.MoneyValParam(p.UpkeepLocal, p.Currency),
		}), nil)
	default:
		ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.item_trade", map[string]kernel.ParamValue{
			"Item": kernel.RefParam(kernel.NewTextRef(p.ItemDef.NameKey, nil)),
		}), nil)
	}
	h.refreshJobBoardAfterCredential(ctx, actor, p)
	return nil
}

func (h *buyItemHandler) refreshJobBoardAfterCredential(ctx *kernel.TickContext, actor *kernel.Entity, p buyItemPlan) {
	if actor == nil || h == nil || h.eng == nil || ctx == nil {
		return
	}
	isCredential := p.NeedsRecert || p.IsExam || p.ItemDef.Category == "credential" || len(p.ItemDef.GrantedTags) > 0
	if !isCredential {
		return
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !okPC || (!pc.JobSearchActive && len(pc.JobBoardDefIDs) == 0) {
		return
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	h.eng.refreshJobBoard(ctx.State, actor, &pc, activeCar, "job_search_cred")
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

type SellItemPayload struct {
	ItemID kernel.EntityID `json:"item_id"`
}

type sellItemPlan struct {
	ActorID            kernel.EntityID
	ItemID             kernel.EntityID
	DefID              string
	RelID              kernel.RelationID
	ResalePrice        kernel.Amount
	Currency           kernel.ResourceID
	ResCcy             kernel.ResourceID
	HouseholdPool      kernel.EntityID
	DepthUSD           kernel.Amount
	NameRef            kernel.TextRef
	IsCancelSub        bool
	LoanEntityID       kernel.EntityID
	LoanContractID     kernel.ContractID
	LenderID           kernel.EntityID
	LoanPayoff         kernel.Amount
	HostCapGainsTax    kernel.Amount
	USCapGainsResidual kernel.Amount
	TaxTreasuryID      kernel.EntityID
	USTreasuryID       kernel.EntityID
}

type sellItemHandler struct{ eng *Engine }

func (h *sellItemHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SellItemPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	rels := state.Graph.FindBetween(actor.ID, p.ItemID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: item %d not owned", ErrInvalidCommand, p.ItemID)
	}
	itemEnt := state.Entities.Get(p.ItemID)
	if itemEnt == nil || !itemEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: item not active", ErrInvalidCommand)
	}
	ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, h.eng.Components, modern.CompItem)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing item component", ErrInvalidCommand)
	}
	surface := ic.Surface
	if surface == "" && h.eng.Bundle != nil {
		if def, hasDef := h.eng.Bundle.ItemDef(ic.DefID); hasDef {
			surface = string(def.EffectiveSurface())
		}
	}
	if surface == string(kernel.SurfaceSubscription) {
		return ActionPlan{
			CommandType: CmdSellItem,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.subscription", nil),
				Before:    "Active",
				BeforeRef: textRefPtr("modern.preview.active_f", nil),
				After:     "Canceled",
				AfterRef:  textRefPtr("modern.preview.canceled", nil),
				Delta:     h.eng.FormatDisplayMoney(0, cc.Currency),
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: sellItemPlan{
				ActorID:     actor.ID,
				ItemID:      itemEnt.ID,
				DefID:       ic.DefID,
				RelID:       rels[0],
				Currency:    ic.Currency,
				NameRef:     itemEnt.NameRef,
				IsCancelSub: true,
			},
		}, nil
	}
	if surface == string(kernel.SurfaceCredential) || ic.Liquidity <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: this credential cannot be sold", ErrInvalidCommand)
	}
	if ic.IsHeirloom {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "item_is_protected_heirloom",
		}
	}
	ic.Surface = surface
	resale := modern.EstimateItemResaleValue(ic, state.Clock.Tick)

	var loanEntID kernel.EntityID
	var loanCID kernel.ContractID
	var lenderID kernel.EntityID
	var loanPayoff kernel.Amount
	var depth kernel.Amount = 1_000_000_000
	if cEnt := state.Entities.Get(actor.ID); cEnt != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](cEnt, h.eng.Components, modern.CompPerson); okP {
			if ciEnt := state.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
				if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, h.eng.Components, modern.CompCity); hasC && ci.MonthlyDepthUSD > 0 {
					depth = ci.MonthlyDepthUSD
				}
			}
		}
	}
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		if lEnt := state.Entities.Get(lid); lEnt != nil && lEnt.Alive {
			if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == itemEnt.ID {
				loanEntID = lid
				loanCID = lc.ContractID
				lenderID = lc.LenderID
				loanPayoff = lc.RemainingPrincipal
				if lc.ContractID != 0 {
					if mc := state.Contracts.Get(lc.ContractID); mc != nil && mc.ArrearsAmount > 0 {
						loanPayoff += mc.ArrearsAmount
					}
				}
				break
			}
		}
	}
	if lenderID == 0 {
		lenderID = cc.HouseholdPoolID
	}
	var capTax, hostCapTax, usResidual kernel.Amount
	var taxTreasuryID, usTreasuryID kernel.EntityID
	if ic.AppreciationPerMonth > 0 && resale > ic.PurchasePrice && ic.PurchasePrice > 0 {
		gain := resale - ic.PurchasePrice
		hostCapTax, taxTreasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, pc.ResidenceCountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > resale {
			capTax = resale
			hostCapTax = min(hostCapTax, capTax)
			usResidual = capTax - hostCapTax
		}
	}
	shortfall := loanPayoff + capTax - resale
	if shortfall > 0 && !canAffordWithAutoFX(state, actor.ID, ic.Currency, cc.Currency, shortfall) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: shortfall, RequiredCcy: ic.Currency,
			Detail: "insufficient funds to cover underwater auto loan payoff",
		}
	}

	netCash := resale - loanPayoff - capTax
	balBefore := state.Ledger.Balance(actor.ID, ic.Currency)
	deltaStr := "+" + h.eng.FormatDisplayMoney(netCash, ic.Currency)
	if netCash < 0 {
		deltaStr = "-" + h.eng.FormatDisplayMoney(-netCash, ic.Currency)
	}
	return ActionPlan{
		CommandType: CmdSellItem,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(ic.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, ic.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+netCash, ic.Currency),
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: sellItemPlan{
			ActorID:            actor.ID,
			ItemID:             itemEnt.ID,
			DefID:              ic.DefID,
			RelID:              rels[0],
			ResalePrice:        resale,
			Currency:           ic.Currency,
			ResCcy:             cc.Currency,
			HouseholdPool:      cc.HouseholdPoolID,
			DepthUSD:           depth,
			NameRef:            itemEnt.NameRef,
			LoanEntityID:       loanEntID,
			LoanContractID:     loanCID,
			LenderID:           lenderID,
			LoanPayoff:         loanPayoff,
			HostCapGainsTax:    hostCapTax,
			USCapGainsResidual: usResidual,
			TaxTreasuryID:      taxTreasuryID,
			USTreasuryID:       usTreasuryID,
		},
	}, nil
}

func (h *sellItemHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(sellItemPlan)
	if !ok {
		return fmt.Errorf("%w: invalid sell_item plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if p.IsCancelSub {
		return h.eng.executeCancelSubscription(ctx, actor, ws.Entities.Get(p.ItemID), p.RelID, p.DefID, p.NameRef)
	}
	if p.ResalePrice > 0 && p.HouseholdPool != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdPool, p.ActorID, p.Currency, p.ResalePrice, "item:sell", true); err != nil {
			return err
		}
	}
	if p.LoanPayoff > 0 && p.LenderID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.LenderID, p.Currency, p.ResCcy, p.LoanPayoff, depth, "loan:auto_sale_payoff"); err != nil {
			return err
		}
	}
	if p.HostCapGainsTax > 0 && p.TaxTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.TaxTreasuryID, p.Currency, p.HostCapGainsTax, "tax:cap_gains", false); err != nil {
			return err
		}
	}
	if p.USCapGainsResidual > 0 && p.USTreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, p.USTreasuryID, p.Currency, p.USCapGainsResidual, "tax:us_cbt_cap_gains", false); err != nil {
			return err
		}
	}
	if p.LoanEntityID != 0 {
		if lEnt := ws.Entities.Get(p.LoanEntityID); lEnt != nil {
			lEnt.Alive = false
		}
	}
	if p.LoanContractID != 0 {
		if c := ws.Contracts.Get(p.LoanContractID); c != nil {
			c.Active = false
			c.ArrearsAmount = 0
			ws.Contracts.RebuildIndexes()
		}
	}
	ws.Modifiers.RemoveBySourceTag(fmt.Sprintf("item:%d", p.ItemID))
	ws.Graph.Remove(p.RelID)
	if ent := ws.Entities.Get(p.ItemID); ent != nil {
		ent.Alive = false
	}
	if actor != nil {
		modern.RebuildActorItemTags(ws, ctx.Components, h.eng.Bundle, actor)
		modern.SyncGarageFromItems(ws, ctx.Components, h.eng.Bundle, actor)
	}
	ctx.RecordChronicle("item", kernel.NewTextRef("modern.chron.item_trade", map[string]kernel.ParamValue{
		"Item": kernel.RefParam(p.NameRef),
	}), nil)
	return nil
}

// CancelSubscriptionPayload cancels an active recurring policy or retainer cleanly with $0 refund.

package sim

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) resolveConscriptionCallup(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return
	}

	citID, citCC, citISO := e.conscriptionInterruptCountry(ws, pc, intr)
	policy := modern.CountryConscriptionPolicyFor(citISO)
	pc.Conscription.PendingNoticeCountryISO3 = ""

	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, e.actorActiveCredTags(ws, actor, citISO), citISO)
	hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", citISO, hasMeister)
	employed := e.actorHasActiveJob(ws, actor.ID)

	_, resCC, _ := e.actorResidenceGeo(ws, pc)

	switch choiceID {
	case "defer_university":
		if !policy.AllowsUniDeferment || pc.EnrolledDegree == "" || pc.DegreeMonthsLeft <= 0 || pc.AgeYears >= effectiveMaxDeferAge(policy) {
			return
		}
		pc.Conscription.Status = modern.ConscriptionStatusDeferred
		pc.Conscription.CountryISO3 = citISO
		pc.Conscription.DeferredUntilTick = ws.Clock.Tick + kernel.Tick(pc.DegreeMonthsLeft+2)
		pc.Conscription.JobPausedForService = false
		pc.Conscription.WeekendOnlyActive = false
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_deferred", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}), nil)

	case "serve_civilian":
		months := policy.CivilianAltMonths
		if months <= 0 {
			months = policy.ServiceMonths
		}
		if months < 1 {
			months = 1
		}
		if months > modern.MaxConscriptionGameplayMonths {
			months = modern.MaxConscriptionGameplayMonths
		}
		pc.Conscription.Status = modern.ConscriptionStatusCivilian
		pc.Conscription.CountryISO3 = citISO
		pc.Conscription.MonthsLeft = months
		pc.Conscription.DeferredUntilTick = 0
		pc.Conscription.WeekendOnlyActive = false
		pc.Conscription.JobPausedForService = employed
		pc.ActiveInterview = nil
		pc.JobSearchActive = false
		modern.RemoveDraftEvaderISO3(&pc.Conscription, citISO)
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool)
		}
		actor.Tags[modern.TagConscripted] = true
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_civilian_started", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
			"Months":  kernel.IntParam(int64(months)),
		}), nil)

	case "pay_buyout":
		buyoutLocal, ccy, destID := e.conscriptionBuyoutCost(ws, pc, policy, citCC)
		if buyoutLocal > 0 && destID != 0 {
			fromCcy := conscriptionPayCurrency(ws, actor.ID, ccy, resCC.Currency)
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, destID, ccy, fromCcy, buyoutLocal, 1_000_000_000, "military:buyout_fee"); err != nil {
				return
			}
		}
		modern.RemoveDraftEvaderISO3(&pc.Conscription, citISO)
		if policy.BuyoutIsDeferOnly {
			pc.Conscription.Status = modern.ConscriptionStatusDeferred
			pc.Conscription.CountryISO3 = citISO
			pc.Conscription.DeferredUntilTick = ws.Clock.Tick + 12
			pc.Conscription.BuyoutDeferCount++
			pc.Conscription.JobPausedForService = false
			pc.Conscription.WeekendOnlyActive = false
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_buyout_deferred", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(citID),
			}), nil)
			return
		}
		if policy.BuyoutShortMonths > 0 {
			pc.Conscription.Status = modern.ConscriptionStatusActive
			pc.Conscription.CountryISO3 = citISO
			pc.Conscription.MonthsLeft = policy.BuyoutShortMonths
			pc.Conscription.DeferredUntilTick = 0
			pc.Conscription.WeekendOnlyActive = false
			pc.Conscription.JobPausedForService = employed
			if actor.Tags == nil {
				actor.Tags = make(map[string]bool)
			}
			actor.Tags[modern.TagConscripted] = true
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_buyout_completed", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(citID),
				"Months":  kernel.IntParam(int64(policy.BuyoutShortMonths)),
			}), nil)
			return
		}
		pc.Conscription.Status = modern.ConscriptionStatusCompleted
		pc.Conscription.CountryISO3 = citISO
		pc.Conscription.MonthsLeft = 0
		pc.Conscription.DeferredUntilTick = 0
		pc.Conscription.JobPausedForService = false
		pc.Conscription.WeekendOnlyActive = false
		delete(actor.Tags, modern.TagConscripted)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_buyout_full", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}), nil)

	case "evade_draft":
		pc.Conscription.Status = modern.ConscriptionStatusEvaded
		pc.Conscription.CountryISO3 = citISO
		pc.Conscription.DeferredUntilTick = 0
		pc.Conscription.JobPausedForService = false
		pc.Conscription.WeekendOnlyActive = false
		modern.AddDraftEvaderISO3(&pc.Conscription, citISO)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+14.0, 0, 100)
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+25.0, 0, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_evaded", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
		}), nil)

	default: // "serve_active"
		months := modern.EffectiveConscriptionMonths(policy, pc.BiologicalSex, hasBach)
		pc.Conscription.Status = modern.ConscriptionStatusActive
		pc.Conscription.CountryISO3 = citISO
		pc.Conscription.MonthsLeft = months
		pc.Conscription.DeferredUntilTick = 0
		pc.Conscription.WeekendOnlyActive = policy.WeekendOnly
		pc.Conscription.JobPausedForService = !policy.WeekendOnly && employed
		if !policy.WeekendOnly {
			pc.ActiveInterview = nil
			pc.JobSearchActive = false
		}
		modern.RemoveDraftEvaderISO3(&pc.Conscription, citISO)
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool)
		}
		actor.Tags[modern.TagConscripted] = true
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_started", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(citID),
			"Months":  kernel.IntParam(int64(months)),
		}), nil)
	}
}

func (e *Engine) resolveConscriptionEvasionArrest(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	if ctx == nil || ctx.State == nil {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return
	}
	targetID, targetCC, targetISO := e.conscriptionInterruptCountry(ws, pc, intr)
	if len(pc.Conscription.EvaderISO3) > 0 && targetISO != "" && !modern.HasDraftEvasionWarrant(pc.Conscription, targetISO, pc.AgeYears) {
		targetISO = pc.Conscription.EvaderISO3[0]
		targetID, targetCC = e.findCountryEntityByISO3(ws, targetISO)
	}
	policy := modern.CountryConscriptionPolicyFor(targetISO)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, e.actorActiveCredTags(ws, actor, targetISO), targetISO)
	hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", targetISO, hasMeister)
	months := modern.EffectiveConscriptionMonths(policy, pc.BiologicalSex, hasBach)
	employed := e.actorHasActiveJob(ws, actor.ID)
	_, resCC, _ := e.actorResidenceGeo(ws, pc)

	switch choiceID {
	case "pay_fine_serve":
		fineLocal, ccy, destID := e.conscriptionEvasionFineCost(ws, pc, targetID, targetCC, policy)
		if fineLocal > 0 && destID != 0 {
			fromCcy := conscriptionPayCurrency(ws, actor.ID, ccy, resCC.Currency)
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, destID, ccy, fromCcy, fineLocal, 1_000_000_000, "military:evasion_fine"); err != nil {
				return
			}
		}
		modern.RemoveDraftEvaderISO3(&pc.Conscription, targetISO)
		pc.Conscription.Status = modern.ConscriptionStatusActive
		pc.Conscription.CountryISO3 = targetISO
		pc.Conscription.MonthsLeft = months
		pc.Conscription.WeekendOnlyActive = false
		pc.Conscription.JobPausedForService = employed
		pc.ActiveInterview = nil
		pc.JobSearchActive = false
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool)
		}
		actor.Tags[modern.TagConscripted] = true
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_started", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(targetID),
			"Months":  kernel.IntParam(int64(months)),
		}), nil)

	case "contest_indictment":
		sentMo := modern.ConscriptionEvasionSentenceMonths(policy.HarshnessMult)
		modern.RemoveDraftEvaderISO3(&pc.Conscription, targetISO)
		pc.Conscription.Status = modern.ConscriptionStatusCompleted
		pc.Conscription.CountryISO3 = targetISO
		pc.Conscription.MonthsLeft = 0
		pc.Conscription.JobPausedForService = false
		pc.Conscription.WeekendOnlyActive = false
		delete(actor.Tags, modern.TagConscripted)
		pc.LegalStatus = modern.LegalStatusIncarcerated
		pc.IncarceratedUntilTick = ws.Clock.Tick + kernel.Tick(sentMo)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+12.0, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-10.0, -100, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.incarcerated", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(sentMo)),
		}), nil)

	default: // "forced_service" (free fallback: never soft-locks low-cash actors)
		modern.RemoveDraftEvaderISO3(&pc.Conscription, targetISO)
		pc.Conscription.Status = modern.ConscriptionStatusActive
		pc.Conscription.CountryISO3 = targetISO
		pc.Conscription.MonthsLeft = months
		pc.Conscription.WeekendOnlyActive = false
		pc.Conscription.JobPausedForService = employed
		pc.ActiveInterview = nil
		pc.JobSearchActive = false
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+15.0, 0, 100)
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-8.0, -100, 100)
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool)
		}
		actor.Tags[modern.TagConscripted] = true
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_started", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(targetID),
			"Months":  kernel.IntParam(int64(months)),
		}), nil)
	}
}

func (e *Engine) checkBorderDraftEvasionArrest(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, targetCountryID kernel.EntityID) {
	if e == nil || ctx == nil || ctx.State == nil || actor == nil || pc == nil || targetCountryID == 0 {
		return
	}
	ws := ctx.State
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return
	}
	tISO := resolveCountryISO3(ws, e.Components, targetCountryID)
	if tISO == "" || !modern.HasDraftEvasionWarrant(pc.Conscription, tISO, pc.AgeYears) {
		return
	}
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletConscriptionEvasionArrest {
			return
		}
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_border_%s_%d", modern.StoryletConscriptionEvasionArrest, tISO, ws.Clock.Tick),
		StoryletID: modern.StoryletConscriptionEvasionArrest,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   targetCountryID,
		Title:      kernel.NewTextRef("modern.story.conscription_evasion_arrest.title", nil),
		Body: kernel.NewTextRef("modern.story.conscription_evasion_arrest.body", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(targetCountryID),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "pay_fine_serve", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_pay_fine_serve", nil)},
			{ID: "forced_service", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_forced_service", nil)},
			{ID: "contest_indictment", Label: kernel.NewTextRef("modern.story.conscription_evasion_arrest.choice_contest_indictment", nil)},
		},
	})
	ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.conscription_arrest_border", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(targetCountryID),
	}), nil)
}

func (e *Engine) isConscriptionInterruptChoiceBlocked(storyletID, choiceID string) bool {
	if storyletID != modern.StoryletConscriptionCallup || e == nil || e.State == nil {
		return false
	}
	actor := e.State.Entities.Get(e.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return false
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return false
	}
	var headIntr kernel.PendingInterrupt
	if len(e.State.PendingInterrupts) > 0 && e.State.PendingInterrupts[0].StoryletID == storyletID {
		headIntr = e.State.PendingInterrupts[0]
	}
	_, _, citISO := e.conscriptionInterruptCountry(e.State, pc, headIntr)
	pol := modern.CountryConscriptionPolicyFor(citISO)

	switch choiceID {
	case "defer_university":
		return !pol.AllowsUniDeferment || pc.EnrolledDegree == "" || pc.DegreeMonthsLeft <= 0 || pc.AgeYears >= effectiveMaxDeferAge(pol)
	case "serve_civilian":
		return pol.CivilianAltMonths <= 0
	case "pay_buyout":
		return pol.BuyoutUSD <= 0
	default:
		return false
	}
}

func (e *Engine) conscriptionInterruptCostLocal(state *kernel.WorldState, storyletID, choiceID string) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if e == nil || state == nil {
		return 0, "", 0
	}
	if storyletID != modern.StoryletConscriptionCallup && storyletID != modern.StoryletConscriptionEvasionArrest {
		return 0, "", 0
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil || !actor.Alive {
		return 0, "", 0
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return 0, "", 0
	}
	var headIntr kernel.PendingInterrupt
	if len(state.PendingInterrupts) > 0 && state.PendingInterrupts[0].StoryletID == storyletID {
		headIntr = state.PendingInterrupts[0]
	}
	cID, cc, iso := e.conscriptionInterruptCountry(state, pc, headIntr)
	pol := modern.CountryConscriptionPolicyFor(iso)

	if storyletID == modern.StoryletConscriptionCallup && choiceID == "pay_buyout" {
		return e.conscriptionBuyoutCost(state, pc, pol, cc)
	}
	if storyletID == modern.StoryletConscriptionEvasionArrest && choiceID == "pay_fine_serve" {
		return e.conscriptionEvasionFineCost(state, pc, cID, cc, pol)
	}
	return 0, "", 0
}

func (e *Engine) formatConscriptionInterruptEffects(lang, storyletID, choiceID string) string {
	if e == nil || e.State == nil {
		return ""
	}
	if storyletID != modern.StoryletConscriptionCallup && storyletID != modern.StoryletConscriptionEvasionArrest {
		return ""
	}
	ru := lang == "ru"
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	var pc modern.PersonComponent
	if actor != nil {
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	}
	var headIntr kernel.PendingInterrupt
	if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == storyletID {
		headIntr = ws.PendingInterrupts[0]
	}
	cID, cc, iso := e.conscriptionInterruptCountry(ws, pc, headIntr)
	pol := modern.CountryConscriptionPolicyFor(iso)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, e.actorActiveCredTags(ws, actor, iso), iso)
	hasBach := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", iso, hasMeister)
	months := modern.EffectiveConscriptionMonths(pol, pc.BiologicalSex, hasBach)

	if storyletID == modern.StoryletConscriptionCallup {
		switch choiceID {
		case "serve_active":
			if pol.WeekendOnly {
				if ru {
					return fmt.Sprintf("Срок %d мес. (выходные) · +8 нагр. · Работа и учёба не прерываются", months)
				}
				return fmt.Sprintf("%dm weekend SMN · +8 Load · Job & university keep running", months)
			}
			if ru {
				return fmt.Sprintf("Срок %d мес. · +85 нагр. · Пауза работы/вуза · Пособие + +0.5 Здоровье/мес · +4 Реп.", months)
			}
			return fmt.Sprintf("%dm service · +85 Load · Pauses job/uni · Stipend + +0.5 Health/mo · +4 Rep", months)
		case "defer_university":
			maxDef := effectiveMaxDeferAge(pol)
			if !pol.AllowsUniDeferment || pc.EnrolledDegree == "" || pc.DegreeMonthsLeft <= 0 || pc.AgeYears >= maxDef {
				if ru {
					return fmt.Sprintf("Требуется активная учёба в вузе (возраст <%d)", maxDef)
				}
				return fmt.Sprintf("Requires active university enrollment (Age <%d)", maxDef)
			}
			if ru {
				return fmt.Sprintf("Отсрочка до окончания учёбы (до %d лет)", maxDef)
			}
			return fmt.Sprintf("Defers draft until degree ends (up to age %d)", maxDef)
		case "serve_civilian":
			alt := pol.CivilianAltMonths
			if alt <= 0 {
				alt = months
			}
			if ru {
				return fmt.Sprintf("Альтернативная служба %d мес. · +85 нагр. · Пауза работы/вуза · Низкий стресс", alt)
			}
			return fmt.Sprintf("%dm civilian alt · +85 Load · Pauses job/uni · Low stress", alt)
		case "pay_buyout":
			costLocal, ccy, _ := e.conscriptionBuyoutCost(ws, pc, pol, cc)
			costTxt := e.FormatDisplayMoney(costLocal, ccy)
			if pol.BuyoutIsDeferOnly {
				if ru {
					return fmt.Sprintf("Стоимость %s · Отсрочка от призыва на 12 мес.", costTxt)
				}
				return fmt.Sprintf("Cost %s · Grants 12-month deferment", costTxt)
			}
			if pol.BuyoutShortMonths > 0 {
				if ru {
					return fmt.Sprintf("Стоимость %s · Сокращённая служба %d мес.", costTxt, pol.BuyoutShortMonths)
				}
				return fmt.Sprintf("Cost %s · Short %dm basic service", costTxt, pol.BuyoutShortMonths)
			}
			if ru {
				return fmt.Sprintf("Стоимость %s · Полное освобождение от призыва", costTxt)
			}
			return fmt.Sprintf("Cost %s · Full statutory exemption", costTxt)
		case "evade_draft":
			if ru {
				return "Стресс +14 · Риск комплаенса +25 · Активный ордер на арест в стране"
			}
			return "Stress +14 · Compliance Risk +25 · Active arrest warrant in country"
		}
		return ""
	}

	// StoryletConscriptionEvasionArrest
	switch choiceID {
	case "pay_fine_serve":
		fineLocal, ccy, _ := e.conscriptionEvasionFineCost(ws, pc, cID, cc, pol)
		fineTxt := e.FormatDisplayMoney(fineLocal, ccy)
		if ru {
			return fmt.Sprintf("Штраф %s · Призыв на %d мес. · Снятие розыска", fineTxt, months)
		}
		return fmt.Sprintf("Fine %s · Serve %dm active duty · Clear warrant", fineTxt, months)
	case "forced_service":
		if ru {
			return fmt.Sprintf("Немедленный призыв на %d мес. · Стресс +15 · Репутация -8 · Снятие розыска", months)
		}
		return fmt.Sprintf("Immediate %dm active duty · Stress +15 · Rep -8 · Clear warrant", months)
	case "contest_indictment":
		sent := modern.ConscriptionEvasionSentenceMonths(pol.HarshnessMult)
		if ru {
			return fmt.Sprintf("Заключение %d мес. · Стресс +12 · Репутация -10 · Снятие ордера", sent)
		}
		return fmt.Sprintf("%dm custody sentence · Stress +12 · Rep -10 · Clear warrant", sent)
	}
	return ""
}

func (e *Engine) conscriptionInterruptCountry(ws *kernel.WorldState, pc modern.PersonComponent, intr kernel.PendingInterrupt) (kernel.EntityID, modern.CountryComponent, string) {
	if intr.TargetID != 0 {
		if cEnt := ws.Entities.Get(intr.TargetID); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				return cEnt.ID, cc, strings.ToUpper(cc.ISO3)
			}
		}
	}
	if pc.Conscription.PendingNoticeCountryISO3 != "" {
		cID, cc := e.findCountryEntityByISO3(ws, pc.Conscription.PendingNoticeCountryISO3)
		return cID, cc, strings.ToUpper(pc.Conscription.PendingNoticeCountryISO3)
	}
	if pc.CitizenshipCountryID != 0 {
		if cEnt := ws.Entities.Get(pc.CitizenshipCountryID); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				return cEnt.ID, cc, strings.ToUpper(cc.ISO3)
			}
		}
	}
	if pc.ResidenceCountryID != 0 {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				return cEnt.ID, cc, strings.ToUpper(cc.ISO3)
			}
		}
	}
	return 0, modern.CountryComponent{}, ""
}

func (e *Engine) findCountryEntityByISO3(ws *kernel.WorldState, iso3 string) (kernel.EntityID, modern.CountryComponent) {
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso3) {
			return cid, cc
		}
	}
	return 0, modern.CountryComponent{}
}

func (e *Engine) actorResidenceGeo(ws *kernel.WorldState, pc modern.PersonComponent) (modern.CityComponent, modern.CountryComponent, bool) {
	cEnt := ws.Entities.Get(pc.ResidenceCityID)
	ctEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil || ctEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	city, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
	cc, okCt, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry)
	return city, cc, okC && okCt
}

func (e *Engine) actorHasActiveJob(ws *kernel.WorldState, actorID kernel.EntityID) bool {
	actor := ws.Entities.Get(actorID)
	if actor == nil {
		return false
	}
	car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	return ok && car.EmployerID != 0
}

func (e *Engine) conscriptionBuyoutCost(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	pol modern.CountryConscriptionPolicy,
	citCC modern.CountryComponent,
) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	if pol.BuyoutUSD <= 0 {
		return 0, "", 0
	}
	cc := citCC
	if cc.Currency == "" {
		_, resCC, ok := e.actorResidenceGeo(ws, pc)
		if !ok {
			cc = modern.CountryComponent{Currency: kernel.ReserveCurrency, CPIIndex: 1.0}
		} else {
			cc = resCC
		}
	}
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	costLocal := modern.ScaleUSDReal2026ToLocal(pol.BuyoutUSD, modern.USCPIIndex(ws, e.Components), fx)
	dest := cc.TreasuryID
	if dest == 0 {
		dest = cc.HouseholdPoolID
	}
	return costLocal, cc.Currency, dest
}

func (e *Engine) conscriptionEvasionFineCost(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	targetID kernel.EntityID,
	targetCC modern.CountryComponent,
	pol modern.CountryConscriptionPolicy,
) (kernel.Amount, kernel.ResourceID, kernel.EntityID) {
	cc := targetCC
	if cc.Currency == "" {
		_, resCC, ok := e.actorResidenceGeo(ws, pc)
		if ok {
			cc = resCC
		} else {
			cc = modern.CountryComponent{Currency: kernel.ReserveCurrency, CPIIndex: 1.0}
		}
	}
	var medianWage kernel.Amount
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); ok && ci.CountryID == targetID && ci.MedianFormalWage > 0 {
			medianWage = ci.MedianFormalWage
			break
		}
	}
	if medianWage <= 0 {
		resCity, _, ok := e.actorResidenceGeo(ws, pc)
		if ok && resCity.MedianFormalWage > 0 {
			medianWage = resCity.MedianFormalWage
		} else {
			medianWage = 200_000
		}
	}
	redenom := max(ws.RedenomFactor[cc.Currency], 1.0)
	scaledMedian := modern.ScaledNominalAmount(medianWage, max(cc.CPIIndex, 0.5), redenom)
	fineLocal := modern.ConscriptionEvasionFineLocal(scaledMedian, pol.HarshnessMult)
	dest := cc.TreasuryID
	if dest == 0 {
		dest = cc.HouseholdPoolID
	}
	return fineLocal, cc.Currency, dest
}

func conscriptionPayCurrency(ws *kernel.WorldState, actorID kernel.EntityID, targetCcy, resCcy kernel.ResourceID) kernel.ResourceID {
	if targetCcy != "" && ws.Ledger.Balance(actorID, targetCcy) > 0 {
		return targetCcy
	}
	if resCcy != "" && ws.Ledger.Balance(actorID, resCcy) > 0 {
		return resCcy
	}
	if targetCcy != "" {
		return targetCcy
	}
	return kernel.ReserveCurrency
}

func effectiveMaxDeferAge(pol modern.CountryConscriptionPolicy) int {
	if pol.MaxDeferAge > 0 {
		return pol.MaxDeferAge
	}
	if pol.MaxAge > 0 {
		return pol.MaxAge
	}
	return 27
}

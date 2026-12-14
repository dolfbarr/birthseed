package sim

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// FamilyPlanOverviewDTO projects all v0.13.2 fertility, pregnancy, prenatal, ART/adoption queue, and parental leave details for TUI/queries.
type FamilyPlanOverviewDTO struct {
	TryingToConceive        bool
	ContraceptionStance     string
	ContraceptionText       string
	FertilityPreserved      bool
	IsPregnant              bool
	GestatorName            string
	PregnancyMonthsLeft     int
	PregnancyFetusCount     int
	PrenatalPrepTier        string
	PrenatalPrepText        string
	PostpartumCooldownMo    int
	MonthlyTTCOddsPct       float64
	CanToggleTTC            bool
	ToggleTTCReason         string
	CanUpgradePrenatal      bool
	PrenatalUpgradeReason   string
	PrenatalCostText        string
	PrenatalStdCostText     string
	PrenatalCompCostText    string
	CanPreserveFertility    bool
	PreserveFertilityReason string
	PreserveCostText        string
	HasActiveIVF            bool
	IVFMonthsLeft           int
	IVFCyclesAttempted      int
	CanStartIVF             bool
	IVFReason               string
	IVFCostText             string
	HasActiveSurrogacy      bool
	SurrogacyMonthsLeft     int
	CanStartSurrogacy       bool
	SurrogacyReason         string
	SurrogacyCostText       string
	HasActiveAdoption       bool
	AdoptionMonthsLeft      int
	AdoptionBracket         string
	CanStartAdoption        bool
	AdoptionReason          string
	AdoptionCostText        string
	OnParentalLeave         bool
	ParentalLeaveMonthsLeft int
	ParentalLeavePayPct     int
	StatusSummaryText       string
	QueueSummaryText        string
	PartnerID               kernel.EntityID
	PartnerName             string
}

// QueryFamilyPlanOverview returns localized reproductive status, active queues, parental leave, and legal/cost previews.
func (e *Engine) QueryFamilyPlanOverview(lang string) FamilyPlanOverviewDTO {
	if e == nil || e.State == nil {
		return FamilyPlanOverviewDTO{}
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return FamilyPlanOverviewDTO{}
	}
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &pc)
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)

	stance := modern.NormalizeContraceptionStance(pc.ContraceptionStance)
	partnerEnt, _, hasPartner := e.resolveFamilyPartner(ws, actor.ID, 0)
	var partnerID kernel.EntityID
	var partnerName string
	if hasPartner {
		partnerID = partnerEnt.ID
		partnerName = e.RenderTextRef(lang, partnerEnt.NameRef)
	}

	gestEnt, gestPC, hasPreg := e.activePregnantGestator(ws, actor, pc)
	prepTier := modern.NormalizePrenatalPrepTier(pc.PrenatalPrepTier)
	var gestName string
	var pregMonths, fetuses int
	if hasPreg {
		pregMonths = gestPC.PregnancyMonthsLeft
		fetuses = max(1, gestPC.PregnancyFetusCount)
		gestName = e.RenderTextRef(lang, gestEnt.NameRef)
		gPrep := modern.NormalizePrenatalPrepTier(gestPC.PrenatalPrepTier)
		if gPrep != modern.PrenatalPrepNone {
			prepTier = gPrep
		}
	}
	prepText := e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.prep_"+prepTier, nil))

	out := FamilyPlanOverviewDTO{
		TryingToConceive:    pc.TryingToConceive,
		ContraceptionStance: stance,
		ContraceptionText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.contraception."+stance, nil)),
		FertilityPreserved:  pc.FertilityPreserved,
		IsPregnant:          hasPreg,
		GestatorName:        gestName,
		PregnancyMonthsLeft: pregMonths,
		PregnancyFetusCount: fetuses,
		PrenatalPrepTier:    prepTier,
		PrenatalPrepText:    prepText,
		IVFCyclesAttempted:  soc.IVFCyclesAttempted,
		PartnerID:           partnerID,
		PartnerName:         partnerName,
	}
	if pc.PostpartumCooldownUntilTick > ws.Clock.Tick {
		out.PostpartumCooldownMo = int(pc.PostpartumCooldownUntilTick - ws.Clock.Tick)
	}
	if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
		out.OnParentalLeave = true
		out.ParentalLeaveMonthsLeft = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
		out.ParentalLeavePayPct = int(math.Round(pc.ParentalLeavePayRatio * 100))
	}
	if soc.ActiveIVF != nil {
		out.HasActiveIVF = true
		out.IVFMonthsLeft = soc.ActiveIVF.MonthsLeft
		out.QueueSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.queue_ivf", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(soc.ActiveIVF.MonthsLeft))}))
	} else if soc.ActiveSurrogacy != nil {
		out.HasActiveSurrogacy = true
		out.SurrogacyMonthsLeft = soc.ActiveSurrogacy.MonthsLeft
		out.QueueSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.queue_surrogacy", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(soc.ActiveSurrogacy.MonthsLeft))}))
	} else if soc.ActiveAdoption != nil {
		out.HasActiveAdoption = true
		out.AdoptionMonthsLeft = soc.ActiveAdoption.MonthsLeft
		out.AdoptionBracket = soc.ActiveAdoption.Bracket
		out.QueueSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.queue_adoption", map[string]kernel.ParamValue{"Months": kernel.IntParam(int64(soc.ActiveAdoption.MonthsLeft))}))
	}

	if hasPreg {
		out.StatusSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.pregnant_t", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(pregMonths)),
			"Prep":   kernel.StrParam(prepText),
		}))
	} else if pc.TryingToConceive {
		out.StatusSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.ttc_active", nil))
	} else if out.QueueSummaryText != "" {
		out.StatusSummaryText = out.QueueSummaryText
	} else if out.OnParentalLeave {
		out.StatusSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.parental_leave", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(out.ParentalLeaveMonthsLeft)),
			"PayPct": kernel.IntParam(int64(out.ParentalLeavePayPct)),
		}))
	} else {
		out.StatusSummaryText = e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.not_pregnant", nil))
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	oop := modern.EffectiveMedicalOOPFraction(hp, modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actor.ID, &city, &cc, &pc, nil), hasCar && car.EmployerID != 0, false)

	// Cost hints for UI display.
	stdFeeRaw, _ := kernel.MulDiv(scaledWage, 18, 100)
	compFeeRaw, _ := kernel.MulDiv(scaledWage, 45, 100)
	if prepTier == modern.PrenatalPrepStandard {
		compFeeRaw, _ = kernel.MulDiv(scaledWage, 30, 100)
	}
	out.PrenatalStdCostText = e.FormatDisplayMoney(kernel.Amount(math.Round(float64(stdFeeRaw)*oop)), cc.Currency)
	out.PrenatalCompCostText = e.FormatDisplayMoney(kernel.Amount(math.Round(float64(compFeeRaw)*oop)), cc.Currency)
	if hasPreg {
		switch prepTier {
		case modern.PrenatalPrepNone:
			out.PrenatalCostText = out.PrenatalStdCostText
		case modern.PrenatalPrepStandard:
			out.PrenatalCostText = out.PrenatalCompCostText
		}
	}
	presFeeRaw, _ := kernel.MulDiv(scaledWage, 120, 100)
	out.PreserveCostText = e.FormatDisplayMoney(max(50_00, kernel.Amount(math.Round(float64(presFeeRaw)*oop))), cc.Currency)
	ivfRaw, _ := kernel.MulDiv(scaledWage, 35_000, 10_000)
	out.IVFCostText = e.FormatDisplayMoney(max(10_000, kernel.Amount(math.Round(float64(ivfRaw)*modern.IVFSubsidyOOPMult(cc.ISO3)))), cc.Currency)
	_, surMult := modern.SurrogacyTerms(cc.ISO3, false)
	surCost, _ := kernel.MulDiv(scaledWage, surMult, 10_000)
	out.SurrogacyCostText = e.FormatDisplayMoney(max(50_000, surCost), cc.Currency)
	_, _, adoptMult := modern.AdoptionWaitlistRange(modern.AdoptBracketInfant, false)
	adCost, _ := kernel.MulDiv(scaledWage, adoptMult, 10_000)
	out.AdoptionCostText = e.FormatDisplayMoney(max(20_000, adCost), cc.Currency)

	if pc.BiologicalSex == modern.BioSexFemale {
		out.MonthlyTTCOddsPct = modern.MonthlyTTCConceptionProb(pc.AgeYears, actor.BaseStats["core:stat:health"], actor.BaseStats["core:stat:stress"]) * 100
	} else if hasPartner {
		if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](partnerEnt, e.Components, modern.CompPerson); okP && ppc.BiologicalSex == modern.BioSexFemale {
			out.MonthlyTTCOddsPct = modern.MonthlyTTCConceptionProb(ppc.AgeYears, partnerEnt.BaseStats["core:stat:health"], partnerEnt.BaseStats["core:stat:stress"]) * 100
		}
	}

	previewFlag := func(p FamilyPlanPayload) (bool, string) {
		raw, _ := MarshalPayload(p)
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: CmdFamilyPlan, Payload: raw})
		return prev.Valid, prev.ErrorText
	}
	out.CanToggleTTC, out.ToggleTTCReason = previewFlag(FamilyPlanPayload{Kind: "toggle_ttc", PartnerID: partnerID})
	out.CanUpgradePrenatal, out.PrenatalUpgradeReason = previewFlag(FamilyPlanPayload{Kind: "set_prenatal_prep"})
	out.CanPreserveFertility, out.PreserveFertilityReason = previewFlag(FamilyPlanPayload{Kind: "preserve_fertility"})
	out.CanStartIVF, out.IVFReason = previewFlag(FamilyPlanPayload{Kind: "start_ivf", PartnerID: partnerID})
	out.CanStartSurrogacy, out.SurrogacyReason = previewFlag(FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID})
	if !out.CanStartSurrogacy {
		if cbOk, _ := previewFlag(FamilyPlanPayload{Kind: "start_surrogacy", PartnerID: partnerID, CrossBorder: true}); cbOk {
			out.CanStartSurrogacy = true
			cbNote := "cross-border available"
			if lang == "ru" {
				cbNote = "доступно за рубежом"
			}
			out.SurrogacyReason = fmt.Sprintf("%s (%s)", out.SurrogacyReason, cbNote)
		}
	}
	out.CanStartAdoption, out.AdoptionReason = previewFlag(FamilyPlanPayload{Kind: "start_adoption", PartnerID: partnerID, AdoptBracket: modern.AdoptBracketInfant})

	return out
}

package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
	"birthseed/internal/systems/business"
)

// v0.1b Business & Real Estate two-phase commands.
const (
	CmdStartBusiness          = "start_business"
	CmdSetBusinessLevers      = "set_business_levers"
	CmdInjectBusinessCapital  = "inject_business_capital"
	CmdTakeBusinessDebt       = "take_business_debt"
	CmdExitBusiness           = "exit_business"
	CmdTogglePropertyRental   = "toggle_property_rental"
	CmdLaunchFranchiseNetwork = "launch_franchise_network"
	CmdIncorporateSideHustle  = "incorporate_side_hustle"
)

func (e *Engine) registerBusinessCommands() {
	e.RegisterCommand(CmdStartBusiness, &startBusinessHandler{eng: e})
	e.RegisterCommand(CmdSetBusinessLevers, &setBusinessLeversHandler{eng: e})
	e.RegisterCommand(CmdInjectBusinessCapital, &injectBusinessCapitalHandler{eng: e})
	e.RegisterCommand(CmdTakeBusinessDebt, &takeBusinessDebtHandler{eng: e})
	e.RegisterCommand(CmdExitBusiness, &exitBusinessHandler{eng: e})
	e.RegisterCommand(CmdTogglePropertyRental, &togglePropertyRentalHandler{eng: e})
	e.RegisterCommand(CmdLaunchFranchiseNetwork, &launchFranchiseNetworkHandler{eng: e})
	e.RegisterCommand(CmdIncorporateSideHustle, &incorporateSideHustleHandler{eng: e})
	e.registerBusinessV0202Commands()
}

// --- 1. StartBusiness ---

type StartBusinessPayload struct {
	CityID      kernel.EntityID `json:"city_id"`
	SectorID    string          `json:"sector_id"`
	SeedCapital kernel.Amount   `json:"seed_capital"`
	HireManager bool            `json:"hire_manager,omitempty"`
	Archetype   string          `json:"archetype,omitempty"`
	LicenseTag  string          `json:"license_tag,omitempty"`
}

type startBusinessPlan struct {
	ActorID           kernel.EntityID
	CityID            kernel.EntityID
	HHPoolID          kernel.EntityID
	TreasuryID        kernel.EntityID
	SectorID          string
	SectorKey         string
	Archetype         string
	LicenseTag        string
	InitHeadcount     int
	RoyaltyBps        int64
	Currency          kernel.ResourceID
	ResCcy            kernel.ResourceID
	SeedCapital       kernel.Amount
	CasinoLicenseFee  kernel.Amount
	CasinoLicenseUSD  kernel.Amount
	InvestorID        kernel.EntityID
	InvestorEquityBps int64
	InvestorCheck     kernel.Amount
	SunkLoss          kernel.Amount
	DepthUSD          kernel.Amount
	HireManager       bool
	Productivity      float64
	FinalOdds         float64
}

// isActiveSittingJudge reports whether actor currently holds an active judicial bench role.
func isActiveSittingJudge(comps *kernel.ComponentRegistry, actor *kernel.Entity) bool {
	if actor == nil || comps == nil {
		return false
	}
	car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, comps, modern.CompCareer)
	return ok && car.EmployerID != 0 && modern.IsJudicialRole(car.CareerDefID)
}

type startBusinessHandler struct{ eng *Engine }

func (h *startBusinessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p StartBusinessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if isActiveSittingJudge(h.eng.Components, actor) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Judicial Separation of Powers",
			PrereqTextRU: "Ограничение статуса судьи",
			Detail:       "sitting judges cannot start or operate commercial businesses",
		}
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot launch a business while incarcerated",
		}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
			Detail: "available from age 18",
		}
	}
	arch := modern.NormalizeBusinessArchetype(p.Archetype)
	archSpec, okArch := modern.LookupBusinessArchetype(arch)
	if !okArch {
		return ActionPlan{}, fmt.Errorf("%w: unknown business archetype %q", ErrInvalidCommand, p.Archetype)
	}
	if modern.IsCasinoArchetype(arch) && h.eng.ContentFilter() == "classroom" {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "casino_venue creation is disabled in classroom mode",
		}
	}
	cityID := p.CityID
	if cityID == 0 {
		cityID = pc.ResidenceCityID
	}
	cityEnt := state.Entities.Get(cityID)
	city, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid city %d", ErrInvalidCommand, cityID)
	}
	cEnt := state.Entities.Get(city.CountryID)
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid country", ErrInvalidCommand)
	}

	sectorID := p.SectorID
	licenseTag := ""
	if arch == modern.BizArchetypePrivatePractice {
		activeTags := h.eng.actorActiveCredTags(state, actor, cc.ISO3)
		licSpec, okLic := modern.MatchActivePrivatePracticeLicense(activeTags, p.LicenseTag, sectorID)
		if !okLic && p.LicenseTag == "" && sectorID == "" {
			licSpec, okLic = modern.FirstActivePrivatePracticeLicense(activeTags)
		}
		if !okLic {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: "Active License",
				PrereqTextRU: "Лицензия",
				Detail:       "private practice requires an active local professional license",
			}
		}
		sectorID = licSpec.SectorID
		licenseTag = licSpec.Tag
	} else if !modern.ArchetypeSupportsSector(arch, sectorID) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Compatible Sector",
			PrereqTextRU: "Профиль сектора",
			Detail:       fmt.Sprintf("business archetype %q is incompatible with sector %q", arch, sectorID),
		}
	}
	sec, ok := h.eng.Bundle.Sectors[sectorID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown sector %q", ErrInvalidCommand, sectorID)
	}
	// Enforce hard active business portfolio cap (max 5 without Family Office, max 10 with active Family Office, v2.2.0 B3)
	// and self-managed cap (max 2 without GM).
	if capErr := h.eng.checkActiveBusinessCap(state, actor.ID, pc, p.HireManager); capErr != nil {
		return ActionPlan{}, capErr
	}
	if av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, state.Clock.Tick); av != nil && av.Kind == modern.VisaStudent {
		if !modern.StudentWorkPolicyForISO(cc.ISO3, pc.EnrolledDegree).AllowBusiness {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: "student_visa_forbids_business",
			}
		}
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	seedBps := int64(math.Round(archSpec.MinSeedMult * 10_000))
	minSeed, _ := kernel.MulDiv(scaledWage, seedBps, 10_000)
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	if agg.StartupCostDiscount > 0 && minSeed > 0 {
		discBps := int64(math.Round((1.0 - clampFloat(agg.StartupCostDiscount, 0, 0.35)) * 10_000))
		if discounted, dErr := kernel.MulDiv(minSeed, discBps, 10_000); dErr == nil && discounted > 100 {
			minSeed = discounted
		}
	}
	if p.SeedCapital < minSeed {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: minSeed,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("seed capital must be at least %s", h.eng.FormatDisplayMoney(minSeed, cc.Currency)),
		}
	}
	var casinoLicenseFee, casinoLicenseUSD kernel.Amount
	if modern.IsCasinoArchetype(arch) {
		if !modern.IsCasinoJurisdictionLegal(cc.ISO3) {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusBlocked,
				Detail: fmt.Sprintf("regulated casino licensing is prohibited in %s", cc.ISO3),
			}
		}
		if len(pc.CriminalRecord) > 0 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusPrereq,
				Detail: "gaming commission requires a clean criminal record for casino licensing",
			}
		}
		feeLocal, _ := kernel.MulDiv(p.SeedCapital, modern.CasinoLicenseFeeBps, 10_000)
		minFeeLocal := modern.ConvertCurrencyFX(state, modern.CasinoMinLicenseUSD, state.ReserveCurrency(), cc.Currency)
		if feeLocal < minFeeLocal {
			feeLocal = minFeeLocal
		}
		casinoLicenseFee = feeLocal
		casinoLicenseUSD = modern.ConvertCurrencyFX(state, feeLocal, cc.Currency, state.ReserveCurrency())
	}
	totalLaunchCash := p.SeedCapital + casinoLicenseFee
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, totalLaunchCash) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: totalLaunchCash,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for business seed capital (%s required)", h.eng.FormatDisplayMoney(totalLaunchCash, cc.Currency)),
		}
	}
	sunkLoss, _ := kernel.MulDiv(p.SeedCapital, 35, 100)
	if sunkLoss < 100 {
		sunkLoss = 100
	}

	// Launching a business ALWAYS carries transparent risk (never 100% deterministic).
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	unemp := cEnt.BaseStats["modern:stat:unemployment"]
	baseRate := clampFloat(0.78-sec.Volatility*2.0, 0.55, 0.76)
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-45)*0.003, -0.15, 0.15)},
		{LabelKey: "modern.odds.reputation", Delta: clampFloat(rep*0.002, -0.10, 0.12)},
		{LabelKey: "modern.odds.macro_unemp", Delta: clampFloat((0.06-unemp)*0.8, -0.12, 0.08)},
	}
	if p.SeedCapital >= minSeed*2 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.seed_cushion", Delta: 0.05})
	}
	if hasEarnedFaculty(pc.EarnedDegrees, "business_management") {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.business_faculty", Delta: 0.10})
	}
	if pc.ChronicBurnout {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.15})
	}
	if chaBias := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits) * 0.5; math.Abs(chaBias) >= 0.005 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.charisma", Delta: chaBias})
	}
	if luckBias := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); luckBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckBias})
	}
	if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "business"); earnedBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
	}
	if agg.NetworkingBonus > 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.cred_match", Delta: agg.NetworkingBonus})
	}
	if agg.HasStatus {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.status", Delta: 0.04})
	}
	hobAct := h.eng.actorHobbies(state, actor)
	prod := 1.0
	if modern.HasTechHobbySynergy(hobAct) && sectorID == "tech" {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.tech_hobby", Delta: 0.12})
		prod = 1.15
	}
	if modern.HasChessMasterSynergy(hobAct) {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.chess_master", Delta: 0.05})
	}
	var invID kernel.EntityID
	var invEqBps int64
	var invCheck kernel.Amount
	socBiz, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	if off := socBiz.ActiveInvestorOffer; off != nil && off.ExpiresAt > state.Clock.Tick {
		invID = off.InvestorID
		invEqBps = off.EquityBps
		if chk, cErr := kernel.MulDiv(p.SeedCapital, int64(math.Round(off.MatchMult*100)), 100); cErr == nil && chk > 0 {
			if off.MaxCheckLocal > 0 && chk > off.MaxCheckLocal {
				chk = off.MaxCheckLocal
			}
			invCheck = chk
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(off.LaunchLogDelta*0.25, 0.04, 0.15)})
	} else if bizNet := modern.ComputeDomainNetworkScore(state, actor.ID, "business", sectorID, cityID); bizNet > 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(bizNet*0.08, 0, 0.08)})
	}
	odds := statsdb.ComputeOdds(baseRate, factors)
	odds.FinalOdds = clampFloat(odds.FinalOdds, 0.25, 0.92)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	secName := h.eng.RenderTextRef("en", kernel.NewTextRef(sec.NameKey, nil))
	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdStartBusiness,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", stressBefore),
			After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.business", nil),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  fmt.Sprintf("%s (%s left)", secName, h.eng.FormatDisplayMoney(balBefore-totalLaunchCash, cc.Currency)),
			Delta:  "-" + h.eng.FormatDisplayMoney(totalLaunchCash, cc.Currency),
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-sunkLoss, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(sunkLoss, cc.Currency) + " (+4 Education)",
		}},
		InternalData: startBusinessPlan{
			ActorID:           actor.ID,
			CityID:            cityID,
			HHPoolID:          cc.HouseholdPoolID,
			TreasuryID:        cc.TreasuryID,
			SectorID:          sectorID,
			SectorKey:         sec.NameKey,
			Archetype:         arch,
			LicenseTag:        licenseTag,
			InitHeadcount:     archSpec.InitHeadcount,
			RoyaltyBps:        archSpec.RoyaltyBps,
			Currency:          cc.Currency,
			ResCcy:            resCC.Currency,
			SeedCapital:       p.SeedCapital,
			CasinoLicenseFee:  casinoLicenseFee,
			CasinoLicenseUSD:  casinoLicenseUSD,
			InvestorID:        invID,
			InvestorEquityBps: invEqBps,
			InvestorCheck:     invCheck,
			SunkLoss:          sunkLoss,
			DepthUSD:          city.MonthlyDepthUSD,
			HireManager:       p.HireManager,
			Productivity:      prod,
			FinalOdds:         odds.FinalOdds,
		},
	}, nil
}

func (h *startBusinessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(startBusinessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid start_business plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if ws.RNG.Float64() >= p.FinalOdds {
		if p.HHPoolID != 0 && p.SunkLoss > 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, p.SunkLoss, depth, "business:failed_launch")
		}
		if pcFail, hasPCFail, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPCFail {
			shock := modern.StressEventShock(10.0, pcFail.Innate, pcFail.CongenitalTraits, pcFail.CrisisAdaptation)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+shock, 0, 100)
			pcFail.ActiveTraumas = modern.UpsertTrauma(pcFail.ActiveTraumas, modern.StressTrauma{
				ID:          fmt.Sprintf("biz_launch_fail:%d", ws.Clock.Tick),
				Kind:        "business",
				SourceKey:   "modern.chron.business_failed",
				InitialLoad: 5.0,
				HalfLifeMo:  2.0,
				StartTick:   ws.Clock.Tick,
				ExpiresTick: ws.Clock.Tick + 4,
			}, ws.Clock.Tick)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcFail)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+10.0, 0, 100)
		}
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+4, 0, 100)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_failed", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}), nil)
		return nil
	}

	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindBusiness,
		DefID: fmt.Sprintf("modern:business:%s", p.SectorID),
		NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, bizEnt.ID, p.Currency, p.ResCcy, p.SeedCapital, depth, "business:seed"); err != nil {
		bizEnt.Alive = false
		return err
	}
	if p.CasinoLicenseFee > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.ResCcy, p.CasinoLicenseFee, depth, "business:casino_license_fee"); err != nil {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, p.ActorID, p.Currency, p.SeedCapital, "business:seed_refund", false)
			bizEnt.Alive = false
			return err
		}
	}
	prod := p.Productivity
	if prod <= 0 {
		prod = 1.0
	}
	var lockUntil kernel.Tick
	if p.InvestorID != 0 {
		lockUntil = ws.Clock.Tick + 18
		if p.InvestorCheck > 0 && h.eng.CapPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, bizEnt.ID, p.Currency, p.InvestorCheck, "business:investor_seed", true)
		}
	}
	initHC := p.InitHeadcount
	if initHC <= 0 {
		initHC = 4
	}
	archStore := p.Archetype
	if archStore == modern.BizArchetypeStandard {
		archStore = ""
	}
	fcStart := modern.FirmComponent{
		CityID:              p.CityID,
		SectorID:            p.SectorID,
		Currency:            p.Currency,
		Headcount:           initHC,
		PlayerOwned:         true,
		HasGM:               p.HireManager,
		SeedCapital:         p.SeedCapital,
		Productivity:        prod,
		MarketShare:         0.05,
		InvestorID:          p.InvestorID,
		InvestorEquityBps:   p.InvestorEquityBps,
		InvestorPrincipal:   p.InvestorCheck,
		InvestorLockUntil:   lockUntil,
		Archetype:           archStore,
		LicenseTag:          p.LicenseTag,
		FranchiseRoyaltyBps: p.RoyaltyBps,
	}
	if modern.IsCasinoArchetype(p.Archetype) {
		fcStart.CasinoCompliance = &modern.CasinoComplianceState{
			LicenseActive:     true,
			LicenseFeePaidUSD: p.CasinoLicenseUSD,
			ComplianceScore:   85.0,
		}
	}
	if modern.IsHospitalityArchetype(p.Archetype) || modern.IsVenueExpandableArchetype(p.Archetype) {
		origISO := "LOCAL"
		if pcOrig, hasPCO, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPCO && pcOrig.BirthCityID != 0 {
			if bCiEnt := ws.Entities.Get(pcOrig.BirthCityID); bCiEnt != nil {
				if bCi, okBCi, _ := kernel.GetComponent[modern.CityComponent](bCiEnt, ctx.Components, modern.CompCity); okBCi {
					if bCoEnt := ws.Entities.Get(bCi.CountryID); bCoEnt != nil {
						if bCo, okBCo, _ := kernel.GetComponent[modern.CountryComponent](bCoEnt, ctx.Components, modern.CompCountry); okBCo && bCo.ISO3 != "" {
							origISO = bCo.ISO3
						}
					}
				}
			}
		}
		initOps := modern.DefaultHospitalityOps(origISO)
		fcStart.HospitalityOps = &initOps
	}
	modern.NormalizeCapTable(&fcStart, p.ActorID)
	if p.InvestorID != 0 {
		fcStart.FundingStage = modern.FundingStageSeed
		fcStart.LastRoundTick = ws.Clock.Tick
		invDenom := max(p.InvestorEquityBps, int64(1))
		estVal, _ := kernel.MulDiv(p.InvestorCheck, 10_000, invDenom)
		fcStart.LastValuation = max(p.SeedCapital+p.InvestorCheck, estVal)
	}
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fcStart); err != nil {
		return err
	}
	if p.InvestorID != 0 {
		if socBiz, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial); hasSoc {
			socBiz.ActiveInvestorOffer = nil
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, socBiz)
		}
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: bizEnt.ID, To: p.CityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
	// When launching a business without a salaried day job, auto-opt out of unsolicited job hunting.
	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC {
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		if !hasCar || car.EmployerID == 0 {
			pc.JobSearchActive = false
			pc.JobSearchMonthsActive = 0
			pc.NotSeekingJob = true
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_started", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(bizEnt.ID),
	}), nil)
	return nil
}

// --- 2. SetBusinessLevers (4 Levers + GM Delegation) ---

type SetBusinessLeversPayload struct {
	BusinessID     kernel.EntityID `json:"business_id"`
	Headcount      int             `json:"headcount"`
	PricingLever   float64         `json:"pricing_lever"`   // -0.20..+0.25
	MarketingLever float64         `json:"marketing_lever"` // 0.00..0.30
	ReinvestLever  float64         `json:"reinvest_lever"`  // 0.00..0.50
	HasGM          bool            `json:"has_gm"`
}

type setBusinessLeversPlan struct {
	Payload        SetBusinessLeversPayload
	Currency       kernel.ResourceID
	HHPoolID       kernel.EntityID
	OnboardingCost kernel.Amount
}

type setBusinessLeversHandler struct{ eng *Engine }

func (h *setBusinessLeversHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetBusinessLeversPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pcLev, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pcLev.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pcLev) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot adjust business levers while incarcerated",
		}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_business", Detail: "select an owned business"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d inactive", ErrInvalidCommand, p.BusinessID)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	archSpec, okArch := modern.LookupBusinessArchetype(fc.Archetype)
	if !okArch {
		archSpec, _ = modern.LookupBusinessArchetype(modern.BizArchetypeStandard)
	}
	maxHC := archSpec.MaxHeadcount
	if maxHC <= 0 {
		maxHC = 250
	}
	if p.Headcount < 1 || p.Headcount > maxHC {
		if maxHC < 250 {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusPrereq,
				PrereqTextEN: fmt.Sprintf("Boutique max %d staff", maxHC),
				PrereqTextRU: fmt.Sprintf("Лимит практики %d сотр.", maxHC),
				Detail:       fmt.Sprintf("private practice staffing is capped at %d", maxHC),
			}
		}
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "headcount must be in [1, 250]"}
	}
	if math.IsNaN(p.PricingLever) || math.IsInf(p.PricingLever, 0) || p.PricingLever < -0.20-1e-9 || p.PricingLever > 0.25+1e-9 {
		return ActionPlan{}, fmt.Errorf("%w: pricing_lever must be finite and in [-0.20, 0.25]", ErrInvalidCommand)
	}
	if math.IsNaN(p.MarketingLever) || math.IsInf(p.MarketingLever, 0) || p.MarketingLever < -1e-9 || p.MarketingLever > 0.30+1e-9 {
		return ActionPlan{}, fmt.Errorf("%w: marketing_lever must be finite and in [0.00, 0.30]", ErrInvalidCommand)
	}
	if math.IsNaN(p.ReinvestLever) || math.IsInf(p.ReinvestLever, 0) || p.ReinvestLever < -1e-9 || p.ReinvestLever > 0.50+1e-9 {
		return ActionPlan{}, fmt.Errorf("%w: reinvest_lever must be finite and in [0.00, 0.50]", ErrInvalidCommand)
	}
	if archSpec.PricingLocked && math.Abs(p.PricingLever) > 1e-6 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Brand Pricing Lock",
			PrereqTextRU: "Фикс. цены франшизы",
			Detail:       "franchise unit pricing is locked by franchisor",
		}
	}
	// v2.11.0 N1: removing GM is governed organically by convex SelfManagedBusinessBW + BandwidthOverloadStress
	// (no arbitrary 2-firm hard lock).

	var onboardingCost kernel.Amount
	bizCcy := fc.Currency
	if bizCcy == "" {
		bizCcy = resCC.Currency
	}
	hhPool := resCC.HouseholdPoolID
	var cityWage kernel.Amount = 300_000
	cpiIdx := 1.0
	if cityEnt := state.Entities.Get(fc.CityID); cityEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity); okCi {
			if ci.MedianFormalWage > 0 {
				cityWage = ci.MedianFormalWage
			}
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				if bizCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
					if bizCC.Currency != "" {
						bizCcy = bizCC.Currency
					}
					if bizCC.HouseholdPoolID != 0 {
						hhPool = bizCC.HouseholdPoolID
					}
					if bizCC.CPIIndex > 0 {
						cpiIdx = bizCC.CPIIndex
					}
				}
			}
		}
	}
	if p.Headcount > fc.Headcount {
		if state.Clock.Tick < fc.HireCooldownUntilTick {
			rem := int(fc.HireCooldownUntilTick - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{
				Status:         wire.ActionStatusCooldown,
				CooldownMonths: rem,
				Detail:         fmt.Sprintf("business hiring cooldown active (%dm remaining)", rem),
			}
		}
		deltaHC := p.Headcount - fc.Headcount
		maxStep := min(25, max(8, fc.Headcount/2))
		if deltaHC > maxStep {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: fmt.Sprintf("Max +%d hires/step", maxStep),
				PrereqTextRU: fmt.Sprintf("Лимит найма +%d", maxStep),
				Detail:       fmt.Sprintf("single-step hiring capped at +%d staff (requested +%d)", maxStep, deltaHC),
			}
		}
		scaledWage := modern.ScaleLocalReal2026(cityWage, cpiIdx, state.RedenomFactor[bizCcy])
		onboardingCost, _ = kernel.MulDiv(scaledWage, int64(deltaHC)*50, 100)
		bizCash := state.Ledger.Balance(p.BusinessID, bizCcy)
		if onboardingCost > 0 && bizCash < onboardingCost {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: onboardingCost,
				RequiredCcy:   bizCcy,
				Detail:        "insufficient business cash for hiring onboarding",
			}
		}
	}

	p.PricingLever = clampFloat(p.PricingLever, -0.20, 0.25)
	p.MarketingLever = clampFloat(p.MarketingLever, 0.0, 0.30)
	p.ReinvestLever = clampFloat(p.ReinvestLever, 0.0, 0.50)

	yesNo := func(b bool) string {
		if b {
			return "Yes"
		}
		return "No"
	}
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.business", nil),
		Before: fmt.Sprintf("Staff %d, Manager: %s", fc.Headcount, yesNo(fc.HasGM)),
		After:  fmt.Sprintf("Staff %d, Manager: %s", p.Headcount, yesNo(p.HasGM)),
		Delta:  fmt.Sprintf("Price %+.0f%%, Marketing %.0f%%", p.PricingLever*100, p.MarketingLever*100),
	}}
	if onboardingCost > 0 {
		bizCash := state.Ledger.Balance(p.BusinessID, bizCcy)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(bizCcy))}),
			Before: h.eng.FormatDisplayMoney(bizCash, bizCcy),
			After:  h.eng.FormatDisplayMoney(bizCash-onboardingCost, bizCcy),
			Delta:  "-" + h.eng.FormatDisplayMoney(onboardingCost, bizCcy),
		})
	}
	return ActionPlan{
		CommandType:      CmdSetBusinessLevers,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setBusinessLeversPlan{
			Payload:        p,
			Currency:       bizCcy,
			HHPoolID:       hhPool,
			OnboardingCost: onboardingCost,
		},
	}, nil
}

func (h *setBusinessLeversHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	lp, ok := plan.InternalData.(setBusinessLeversPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_business_levers plan", ErrInvalidCommand)
	}
	p := lp.Payload
	if lp.OnboardingCost > 0 && lp.HHPoolID != 0 {
		if err := ctx.State.Ledger.Transfer(ctx.State.Clock.Tick, p.BusinessID, lp.HHPoolID, lp.Currency, lp.OnboardingCost, "business:hiring_onboarding", false); err != nil {
			return err
		}
	}
	ent := ctx.State.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
	if p.Headcount > fc.Headcount {
		fc.HireCooldownUntilTick = ctx.State.Clock.Tick + 3
	}
	fc.Headcount = p.Headcount
	fc.PricingLever = p.PricingLever
	fc.MarketingLever = p.MarketingLever
	fc.ReinvestLever = p.ReinvestLever
	fc.HasGM = p.HasGM
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_levers", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 3. TakeBusinessDebt (with strict Debt Covenant underwriting) ---

type TakeBusinessDebtPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
	Amount     kernel.Amount   `json:"amount"`
}

type takeBusinessDebtPlan struct {
	BusinessID      kernel.EntityID
	Currency        kernel.ResourceID
	Amount          kernel.Amount
	MonthlyInterest kernel.Amount
}

type takeBusinessDebtHandler struct{ eng *Engine }

func (h *takeBusinessDebtHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TakeBusinessDebtPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Amount <= 0 {
		return ActionPlan{}, fmt.Errorf("%w: debt draw must be > 0", ErrInvalidCommand)
	}
	actor, pcDebt, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pcDebt.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pcDebt) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot draw business debt while incarcerated",
		}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_business", Detail: "select an owned business"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok || !bizEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid business", ErrInvalidCommand)
	}

	// Debt Covenant: total corporate debt <= max(50% of business cash, 2x annualized EBITDA),
	// adjusted by local financial inclusion (AccountOwnershipRate, Schema v3 D2).
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	covenantCap := bizCash / 2
	eqVal := business.ComputeEquityValue(fc, bizCash)
	if eqVal/2 > covenantCap {
		covenantCap = eqVal / 2
	}

	// Monthly interest payment at local policy_rate + 3.5% credit spread + financial inclusion spread.
	rate := 0.08
	if cityEnt := state.Entities.Get(fc.CityID); cityEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity); okCi {
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				inclSpread := 0.0
				inclLimitMult := 1.0
				if cCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
					_, inclSpread, inclLimitMult = modern.FinancialInclusionCreditAdjustment(cCC.AccountOwnershipRate)
				}
				if inclLimitMult < 1.0 && covenantCap > 0 {
					covenantCap = kernel.Amount(math.Round(float64(covenantCap) * inclLimitMult))
				}
				rate = clampFloat(cEnt.BaseStats["modern:stat:policy_rate"]+0.035+inclSpread, 0.04, 0.45)
			}
		}
	}
	if fc.DebtPrincipal+p.Amount > covenantCap {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "corporate debt covenant exceeded"}
	}
	monthlyBps := int64(math.Round((rate / 12.0) * 100_000))
	interest, _ := kernel.MulDiv(p.Amount, monthlyBps, 100_000)
	if interest < 100 {
		interest = 100
	}
	return ActionPlan{
		CommandType: CmdTakeBusinessDebt,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.corp_debt", nil),
			Before: h.eng.FormatDisplayMoney(fc.DebtPrincipal, fc.Currency),
			After:  h.eng.FormatDisplayMoney(fc.DebtPrincipal+p.Amount, fc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(p.Amount, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: takeBusinessDebtPlan{
			BusinessID:      p.BusinessID,
			Currency:        fc.Currency,
			Amount:          p.Amount,
			MonthlyInterest: interest,
		},
	}, nil
}

func (h *takeBusinessDebtHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(takeBusinessDebtPlan)
	if !ok {
		return fmt.Errorf("%w: invalid take_business_debt plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, p.BusinessID, p.Currency, p.Amount, "business:debt_draw", true); err != nil {
		return err
	}
	ent := ws.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](ent, ctx.Components, modern.CompFirm)
	cid := ws.Contracts.Add(kernel.Contract{
		Kind:      "corp_interest",
		Direction: kernel.DirectionOutflow,
		Priority:  kernel.PrioritySecuredDebt,
		Payer:     p.BusinessID,
		Payee:     h.eng.CapPoolID,
		Resource:  p.Currency,
		Amount:    p.MonthlyInterest,
		OnDefault: kernel.DefaultAccrueArrears,
		CreatedAt: ws.Clock.Tick,
		ExpiresAt: ws.Clock.Tick + 60,
		Active:    true,
	})
	rate := 0.08
	if p.Amount > 0 && p.MonthlyInterest > 0 {
		rate = (float64(p.MonthlyInterest) * 12.0) / float64(p.Amount)
	}
	fc.DebtTranches = append(fc.DebtTranches, modern.CorpDebtTranche{
		ID:                fmt.Sprintf("tr_%d_%d", ws.Clock.Tick, len(fc.DebtTranches)+1),
		Kind:              modern.CorpDebtTermLoan,
		Principal:         p.Amount,
		OriginalPrincipal: p.Amount,
		AnnualRate:        rate,
		ContractID:        cid.ID,
		LenderID:          h.eng.CapPoolID,
		IssuedTick:        ws.Clock.Tick,
		MaturityTick:      ws.Clock.Tick + 60,
	})
	modern.SyncFirmDebtPrincipal(&fc)
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_debt", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 4. ExitBusiness (Anti-Spike TTM Equity-Value Exit through CapitalMarketsPool) ---

type ExitBusinessPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type exitBusinessPlan struct {
	ActorID       kernel.EntityID
	BusinessID    kernel.EntityID
	RelID         kernel.RelationID
	FirmComp      modern.FirmComponent
	GrossProceeds kernel.Amount
}

type exitBusinessHandler struct{ eng *Engine }

func (h *exitBusinessHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ExitBusinessPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot exit business while incarcerated",
		}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_business", Detail: "select an owned business"}
	}
	rels := state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)
	if len(rels) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d not active", ErrInvalidCommand, p.BusinessID)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	if locked, left := modern.HasActiveLockup(fc, state.Clock.Tick); locked {
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: left,
			PrereqTextEN:   fmt.Sprintf("18m lockup (%dm left)", left),
			PrereqTextRU:   fmt.Sprintf("Локап (%d мес.)", left),
			Detail:         "investor_lockup",
		}
	}
	bizCash := state.Ledger.Balance(p.BusinessID, fc.Currency)
	eqProceed := business.ComputeEquityValue(fc, bizCash)
	founderProceed, _ := modern.ComputeExitWaterfall(fc, actor.ID, eqProceed, state.Clock.Tick)

	var capTax, hostCapTax, usResidual kernel.Amount
	var bizCountryID kernel.EntityID
	if cEnt := state.Entities.Get(fc.CityID); cEnt != nil {
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, h.eng.Components, modern.CompCity); hasC {
			bizCountryID = ci.CountryID
		}
	}
	if founderProceed > fc.SeedCapital {
		gain := founderProceed - fc.SeedCapital
		hostCapTax, _, usResidual, _ = modern.ComputeCapitalGainsTaxSplit(state, h.eng.Components, pc, bizCountryID, gain)
		capTax = hostCapTax + usResidual
		if capTax > founderProceed {
			capTax = founderProceed
		}
	}
	net := founderProceed - capTax
	balBefore := state.Ledger.Balance(actor.ID, fc.Currency)
	return ActionPlan{
		CommandType: CmdExitBusiness,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.equity_exit", nil),
			Before: h.eng.FormatDisplayMoney(balBefore, fc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore+net, fc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(net, fc.Currency),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: exitBusinessPlan{
			ActorID:       actor.ID,
			BusinessID:    p.BusinessID,
			RelID:         rels[0],
			FirmComp:      fc,
			GrossProceeds: eqProceed,
		},
	}, nil
}

func (h *exitBusinessHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(exitBusinessPlan)
	if !ok {
		return fmt.Errorf("%w: invalid exit_business plan", ErrInvalidCommand)
	}
	return executeBusinessExitCore(ctx, ctx.State, h.eng, p.ActorID, p.BusinessID, p.RelID, p.FirmComp, p.GrossProceeds, "modern.chron.business_exit")
}

// --- 5. TogglePropertyRental (enforces 12-tick Occupancy Lock) ---

type TogglePropertyRentalPayload struct {
	PropertyID      kernel.EntityID `json:"property_id"`
	IsPrimary       bool            `json:"is_primary"`
	UseMode         string          `json:"use_mode,omitempty"` // primary | rental | vacation | commercial_rental
	ManagedByAgency bool            `json:"managed_by_agency"`
}

type togglePropertyRentalPlan struct {
	ActorID          kernel.EntityID
	Payload          TogglePropertyRentalPayload
	NextUseMode      string
	NextIsPrimary    bool
	OldLeaseID       kernel.ContractID
	OldLeaseDeposit  kernel.Amount
	OldLeaseCcy      kernel.ResourceID
	OldLeaseHHPoolID kernel.EntityID
}

type togglePropertyRentalHandler struct{ eng *Engine }

func (h *togglePropertyRentalHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p TogglePropertyRentalPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot manage property occupancy while incarcerated",
		}
	}
	if p.PropertyID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_property", Detail: "select an owned property"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.PropertyID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: property %d not owned", ErrInvalidCommand, p.PropertyID)
	}
	propEnt := state.Entities.Get(p.PropertyID)
	prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, h.eng.Components, modern.CompProperty)
	if !ok || !propEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: invalid property", ErrInvalidCommand)
	}
	if prop.PendingRenovationLevel > 0 && state.Clock.Tick < prop.RenovationLockUntil {
		rem := max(int(prop.RenovationLockUntil-state.Clock.Tick), 1)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "property under renovation"}
	}
	if prop.OccupiedByBusinessID != 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Vacant premises",
			PrereqTextRU: "Свободный объект",
			Detail:       "property is occupied by an active business",
		}
	}
	curMode := modern.NormalizePropertyUseMode(prop)
	nextMode := strings.TrimSpace(p.UseMode)
	if nextMode == "" {
		if p.IsPrimary {
			nextMode = modern.PropUsePrimary
		} else if modern.IsCommercialPropertyClass(prop.PropertyClass) {
			nextMode = modern.PropUseCommercialRent
		} else {
			nextMode = modern.PropUseRental
		}
	}
	if modern.IsIncomeOnlyPropertyClass(prop.PropertyClass) {
		if nextMode == modern.PropUsePrimary || p.IsPrimary {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Residential home",
				PrereqTextRU: "Жилая недвижимость",
				Detail:       "cannot set commercial real estate as primary residence",
			}
		}
		if nextMode == modern.PropUseVacation {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqTextEN: "Residential home",
				PrereqTextRU: "Жилая недвижимость",
				Detail:       "vacation home requires residential property",
			}
		}
		if modern.IsCommercialPropertyClass(prop.PropertyClass) {
			nextMode = modern.PropUseCommercialRent
		} else {
			nextMode = modern.PropUseRental
		}
	} else {
		switch nextMode {
		case modern.PropUsePrimary, modern.PropUseVacation, modern.PropUseShortTermRental, modern.PropUseRental:
		default:
			nextMode = modern.PropUseRental
		}
	}
	nextPrimary := nextMode == modern.PropUsePrimary
	if nextPrimary && prop.CityID != pc.ResidenceCityID {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.same_city", Detail: "primary residence must be in current residence city"}
	}
	if nextPrimary != prop.IsPrimary && state.Clock.Tick < prop.OccupancyLockUntil {
		rem := max(int(prop.OccupancyLockUntil-state.Clock.Tick), 1)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "property occupancy locked"}
	}
	var oldLeaseID kernel.ContractID
	var oldLeaseDep kernel.Amount
	var oldLeaseCcy kernel.ResourceID
	var oldLeaseHH kernel.EntityID
	if nextPrimary && pc.PrimaryLeaseContractID != 0 {
		if lc := state.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			oldLeaseID = lc.ID
			oldLeaseDep = pc.LeaseDepositHeld
			oldLeaseCcy = lc.Resource
			if oldLeaseCcy == "" {
				oldLeaseCcy = resCC.Currency
			}
			oldLeaseHH = resCC.HouseholdPoolID
			if oldLeaseHH == 0 {
				oldLeaseHH = lc.Payee
			}
		}
	}
	modeLabel := func(um string, ru bool) string {
		if um == modern.PropUsePrimary {
			if ru {
				return "Основное жильё"
			}
			return "Primary Home"
		}
		if um == modern.PropUseVacation {
			if ru {
				return "Для отдыха / дача"
			}
			return "Vacation Retreat"
		}
		if ru {
			return "Сдача в аренду"
		}
		return "Rental Property"
	}
	mgmtEN := "Self Managed"
	mgmtKey := "modern.preview.self_managed"
	if p.ManagedByAgency {
		if nextMode == modern.PropUseVacation {
			mgmtEN = "Short-Term Rental"
			mgmtKey = "modern.preview.short_term_rental"
		} else {
			mgmtEN = "Agency Managed"
			mgmtKey = "modern.preview.agency_managed"
		}
	} else if nextMode == modern.PropUseVacation {
		mgmtEN = "Private Retreat"
		mgmtKey = "modern.preview.private_retreat"
	}
	return ActionPlan{
		CommandType: CmdTogglePropertyRental,
		GuaranteedDeltas: []PlanDelta{{
			Label:    kernel.NewTextRef("modern.delta.property", nil),
			Before:   modeLabel(curMode, false),
			After:    modeLabel(nextMode, false),
			Delta:    mgmtEN,
			DeltaRef: textRefPtr(mgmtKey, nil),
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: togglePropertyRentalPlan{
			ActorID:          actor.ID,
			Payload:          p,
			NextUseMode:      nextMode,
			NextIsPrimary:    nextPrimary,
			OldLeaseID:       oldLeaseID,
			OldLeaseDeposit:  oldLeaseDep,
			OldLeaseCcy:      oldLeaseCcy,
			OldLeaseHHPoolID: oldLeaseHH,
		},
	}, nil
}

func (h *togglePropertyRentalHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	tp, ok := plan.InternalData.(togglePropertyRentalPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_property_rental plan", ErrInvalidCommand)
	}
	p := tp.Payload
	ent := ctx.State.Entities.Get(p.PropertyID)
	prop, _, _ := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
	if tp.NextIsPrimary != prop.IsPrimary {
		prop.IsPrimary = tp.NextIsPrimary
		prop.OccupancyLockUntil = ctx.State.Clock.Tick + 12
	}
	prop.UseMode = tp.NextUseMode
	prop.ManagedByAgency = p.ManagedByAgency
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
		return err
	}
	if tp.NextIsPrimary {
		clearOtherPrimaryResidences(ctx.State, ctx.Components, tp.ActorID, p.PropertyID, prop.CityID)
		if tp.OldLeaseID != 0 {
			if c := ctx.State.Contracts.Get(tp.OldLeaseID); c != nil {
				c.Active = false
				c.ArrearsAmount = 0
			}
			ctx.State.Contracts.RebuildIndexes()
		}
		if tp.OldLeaseDeposit > 0 && tp.OldLeaseHHPoolID != 0 && tp.OldLeaseCcy != "" {
			if err := ctx.State.Ledger.Transfer(ctx.State.Clock.Tick, tp.OldLeaseHHPoolID, tp.ActorID, tp.OldLeaseCcy, tp.OldLeaseDeposit, "housing:deposit_refund_on_purchase", true); err != nil {
				return err
			}
		}
	}
	if actor := ctx.State.Entities.Get(tp.ActorID); actor != nil {
		if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okP {
			if tp.NextIsPrimary {
				pc.PrimaryLeaseContractID = 0
				pc.LeaseDepositHeld = 0
				pc.LeaseLockUntilTick = 0
				pc.HousingMode = modern.HousingOwnedPrimary
				if prop.PropertyTier != "" {
					pc.HousingTier = prop.PropertyTier
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			} else if pc.HousingMode == modern.HousingOwnedPrimary && !h.eng.actorOwnsPrimaryHome(tp.ActorID, pc.ResidenceCityID) {
				if actorHasLivingLocalParent(ctx.State, ctx.Components, tp.ActorID, pc.ResidenceCityID) {
					pc.HousingMode = modern.HousingParents
				} else {
					pc.HousingMode = modern.HousingRoommates
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
		}
	}
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_rental", map[string]kernel.ParamValue{
		"Property": kernel.EntityParam(p.PropertyID),
	}), nil)
	return nil
}

// --- 6. LaunchFranchiseNetwork (v0.20.1 Franchisor Expansion) ---

type LaunchFranchiseNetworkPayload struct {
	BusinessID kernel.EntityID `json:"business_id"`
}

type launchFranchiseNetworkPlan struct {
	ActorID    kernel.EntityID
	BusinessID kernel.EntityID
	HHPoolID   kernel.EntityID
	Currency   kernel.ResourceID
	LaunchFee  kernel.Amount
}

type launchFranchiseNetworkHandler struct{ eng *Engine }

func (h *launchFranchiseNetworkHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p LaunchFranchiseNetworkPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
			Detail: "cannot expand franchise while incarcerated",
		}
	}
	if p.BusinessID == 0 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.select_business", Detail: "select an owned business"}
	}
	if len(state.Graph.FindBetween(actor.ID, p.BusinessID, kernel.RelOwns)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: business %d not owned", ErrInvalidCommand, p.BusinessID)
	}
	bizEnt := state.Entities.Get(p.BusinessID)
	if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
		return ActionPlan{}, fmt.Errorf("%w: business %d inactive", ErrInvalidCommand, p.BusinessID)
	}
	fc, ok, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, h.eng.Components, modern.CompFirm)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: missing firm component", ErrInvalidCommand)
	}
	if fc.FranchiseNetworkActive {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Already Active",
			PrereqTextRU: "Уже активна",
			Detail:       "franchise network is already active",
		}
	}
	archSpec, okArch := modern.LookupBusinessArchetype(fc.Archetype)
	if !okArch || !archSpec.Franchisable {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Non-Franchisable",
			PrereqTextRU: "Не франшизный тип",
			Detail:       "business archetype cannot launch a franchise network",
		}
	}
	if fc.Headcount < modern.FranchisorMinHeadcount {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: fmt.Sprintf("Staff %d+", modern.FranchisorMinHeadcount),
			PrereqTextRU: fmt.Sprintf("Штат %d+", modern.FranchisorMinHeadcount),
			Detail:       fmt.Sprintf("franchise network requires headcount >= %d", modern.FranchisorMinHeadcount),
		}
	}
	if fc.Productivity < modern.FranchisorMinProductivity {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: fmt.Sprintf("Prod %.2f+", modern.FranchisorMinProductivity),
			PrereqTextRU: fmt.Sprintf("Продукт. %.2f+", modern.FranchisorMinProductivity),
			Detail:       fmt.Sprintf("franchise network requires productivity >= %.2f", modern.FranchisorMinProductivity),
		}
	}
	bizCcy := fc.Currency
	if bizCcy == "" {
		bizCcy = resCC.Currency
	}
	hhPool := resCC.HouseholdPoolID
	var scaledWage kernel.Amount = 300_000
	if cityEnt := state.Entities.Get(fc.CityID); cityEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity); okCi {
			cpi := 1.0
			if cEnt := state.Entities.Get(ci.CountryID); cEnt != nil {
				if bizCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry); okCC {
					if bizCC.HouseholdPoolID != 0 {
						hhPool = bizCC.HouseholdPoolID
					}
					if bizCC.CPIIndex > 0 {
						cpi = bizCC.CPIIndex
					}
				}
			}
			scaledWage = modern.ScaledNominalAmount(ci.MedianFormalWage, cpi, state.RedenomFactor[bizCcy])
		}
	}
	launchFee, _ := kernel.MulDiv(scaledWage, 3, 1)
	bizCash := state.Ledger.Balance(p.BusinessID, bizCcy)
	if launchFee > 0 && bizCash < launchFee {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: launchFee,
			RequiredCcy:   bizCcy,
			Detail:        "insufficient business cash for franchise network launch",
		}
	}
	return ActionPlan{
		CommandType: CmdLaunchFranchiseNetwork,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.franchise_network", nil),
				Before:    "None",
				BeforeRef: textRefPtr("modern.preview.none", nil),
				After:     "2+ Units",
				AfterRef:  textRefPtr("modern.preview.two_plus_units", nil),
				Delta:     "Launch",
				DeltaRef:  textRefPtr("modern.preview.launch", nil),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(bizCcy))}),
				Before: h.eng.FormatDisplayMoney(bizCash, bizCcy),
				After:  h.eng.FormatDisplayMoney(bizCash-launchFee, bizCcy),
				Delta:  "-" + h.eng.FormatDisplayMoney(launchFee, bizCcy),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: launchFranchiseNetworkPlan{
			ActorID:    actor.ID,
			BusinessID: p.BusinessID,
			HHPoolID:   hhPool,
			Currency:   bizCcy,
			LaunchFee:  launchFee,
		},
	}, nil
}

func (h *launchFranchiseNetworkHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(launchFranchiseNetworkPlan)
	if !ok {
		return fmt.Errorf("%w: invalid launch_franchise_network plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if p.LaunchFee > 0 && p.HHPoolID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.BusinessID, p.HHPoolID, p.Currency, p.LaunchFee, "business:franchise_launch", false); err != nil {
			return err
		}
	}
	bizEnt := ws.Entities.Get(p.BusinessID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm)
	fc.FranchiseNetworkActive = true
	if fc.FranchiseNetworkUnits < 2 {
		fc.FranchiseNetworkUnits = 2
	}
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fc); err != nil {
		return err
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.franchise_network_launched", map[string]kernel.ParamValue{
		"Firm": kernel.EntityParam(p.BusinessID),
	}), nil)
	return nil
}

// --- 7. IncorporateSideHustle (v0.20.1 12m+ Seasoned Hustle -> KindBusiness at -50% Seed) ---

type IncorporateSideHustlePayload struct {
	HireManager bool `json:"hire_manager,omitempty"`
}

type incorporateSideHustlePlan struct {
	ActorID       kernel.EntityID
	CityID        kernel.EntityID
	HustleID      string
	SectorID      string
	SectorKey     string
	Archetype     string
	LicenseTag    string
	InitHeadcount int
	Currency      kernel.ResourceID
	ResCcy        kernel.ResourceID
	SeedCapital   kernel.Amount
	DepthUSD      kernel.Amount
	HireManager   bool
	BWDelta       int
}

type incorporateSideHustleHandler struct{ eng *Engine }

func (h *incorporateSideHustleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	if len(state.PendingInterrupts) > 0 {
		return ActionPlan{}, ErrPendingInterrupt
	}
	var p IncorporateSideHustlePayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if isActiveSittingJudge(h.eng.Components, actor) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Judicial Separation of Powers",
			PrereqTextRU: "Ограничение статуса судьи",
			Detail:       "sitting judges cannot incorporate commercial businesses",
		}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "cannot incorporate side hustle while incarcerated"}
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "available from age 18"}
	}
	if pc.Retired {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot incorporate side hustle while retired"}
	}
	if pc.ActiveSideHustle == "" || pc.ActiveSideHustle == modern.SideHustleTeenPartTime {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Adult Hustle",
			PrereqTextRU: "Подработка",
			Detail:       "no eligible active adult side hustle to incorporate",
		}
	}
	if pc.SideHustleMonths < 12 {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: fmt.Sprintf("12m Hustle (%d/12)", pc.SideHustleMonths),
			PrereqTextRU: fmt.Sprintf("12 мес. (%d/12)", pc.SideHustleMonths),
			Detail:       fmt.Sprintf("incorporation requires 12+ months in side hustle (%d/12)", pc.SideHustleMonths),
		}
	}
	if av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, state.Clock.Tick); av != nil && av.Kind == modern.VisaStudent {
		if !modern.StudentWorkPolicyForISO(cc.ISO3, pc.EnrolledDegree).AllowBusiness {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "student_visa_forbids_business"}
		}
	}
	if capErr := h.eng.checkActiveBusinessCap(state, actor.ID, pc, p.HireManager); capErr != nil {
		return ActionPlan{}, capErr
	}

	activeTags := h.eng.actorActiveCredTags(state, actor, cc.ISO3)
	arch, sectorID, licTag, okTarget := modern.IncorporationTargetForHustle(pc.ActiveSideHustle, activeTags)
	if !okTarget {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Active License",
			PrereqTextRU: "Лицензия",
			Detail:       "private practice requires an active local professional license",
		}
	}
	archSpec, _ := modern.LookupBusinessArchetype(arch)
	sec, okSec := h.eng.Bundle.Sectors[sectorID]
	if !okSec {
		return ActionPlan{}, fmt.Errorf("%w: unknown sector %q", ErrInvalidCommand, sectorID)
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	baseSeedBps := int64(math.Round(archSpec.MinSeedMult * 10_000))
	baseMinSeed, _ := kernel.MulDiv(scaledWage, baseSeedBps, 10_000)
	seedCap, _ := kernel.MulDiv(baseMinSeed, 50, 100) // -50% incorporation discount
	agg := h.eng.itemAggregateEffects(state, actor.ID)
	if agg.StartupCostDiscount > 0 && seedCap > 0 {
		discBps := int64(math.Round((1.0 - clampFloat(agg.StartupCostDiscount, 0, 0.35)) * 10_000))
		if d, dErr := kernel.MulDiv(seedCap, discBps, 10_000); dErr == nil && d >= 100 {
			seedCap = d
		}
	}
	if seedCap < 100 {
		seedCap = 100
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, seedCap) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: seedCap,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for business seed capital (%s required)", h.eng.FormatDisplayMoney(seedCap, cc.Currency)),
		}
	}

	var bwCost int
	if specH, okH := modern.LookupSideHustle(pc.ActiveSideHustle); okH {
		bwCost = specH.BWCost
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			bwCost += 4
		}
	}
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	secName := h.eng.RenderTextRef("en", kernel.NewTextRef(sec.NameKey, nil))
	oldRef := kernel.NewTextRef("modern.hustle."+pc.ActiveSideHustle, nil)
	return ActionPlan{
		CommandType: CmdIncorporateSideHustle,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.business", nil),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  fmt.Sprintf("%s (%s left)", secName, h.eng.FormatDisplayMoney(balBefore-seedCap, cc.Currency)),
				Delta:  "-" + h.eng.FormatDisplayMoney(seedCap, cc.Currency),
			},
			{
				Label:     kernel.NewTextRef("modern.delta.side_hustle", nil),
				Before:    h.eng.RenderTextRef("en", oldRef),
				BeforeRef: &oldRef,
				After:     "Incorporated",
				AfterRef:  textRefPtr("modern.preview.incorporated", nil),
				Delta:     "-50% Seed",
				DeltaRef:  textRefPtr("modern.preview.minus_50_seed", nil),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: incorporateSideHustlePlan{
			ActorID:       actor.ID,
			CityID:        pc.ResidenceCityID,
			HustleID:      pc.ActiveSideHustle,
			SectorID:      sectorID,
			SectorKey:     sec.NameKey,
			Archetype:     arch,
			LicenseTag:    licTag,
			InitHeadcount: archSpec.InitHeadcount,
			Currency:      cc.Currency,
			ResCcy:        cc.Currency,
			SeedCapital:   seedCap,
			DepthUSD:      city.MonthlyDepthUSD,
			HireManager:   p.HireManager,
			BWDelta:       -bwCost,
		},
	}, nil
}

func (h *incorporateSideHustleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(incorporateSideHustlePlan)
	if !ok {
		return fmt.Errorf("%w: invalid incorporate_side_hustle plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindBusiness,
		DefID: fmt.Sprintf("modern:business:%s", p.SectorID),
		NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, bizEnt.ID, p.Currency, p.ResCcy, p.SeedCapital, depth, "business:seed"); err != nil {
		bizEnt.Alive = false
		return err
	}
	initHC := p.InitHeadcount
	if initHC <= 0 {
		initHC = 4
	}
	archStore := p.Archetype
	if archStore == modern.BizArchetypeStandard {
		archStore = ""
	}
	fcInc := modern.FirmComponent{
		CityID:       p.CityID,
		SectorID:     p.SectorID,
		Currency:     p.Currency,
		Headcount:    initHC,
		PlayerOwned:  true,
		HasGM:        p.HireManager,
		SeedCapital:  p.SeedCapital,
		Productivity: 1.10,
		MarketShare:  0.05,
		Archetype:    archStore,
		LicenseTag:   p.LicenseTag,
	}
	modern.NormalizeCapTable(&fcInc, p.ActorID)
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fcInc); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: bizEnt.ID, To: p.CityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})

	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC {
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
		pc.TeenWorkRemitShare = 0
		pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed+p.BWDelta, 0)
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		if !hasCar || car.EmployerID == 0 {
			pc.JobSearchActive = false
			pc.JobSearchMonthsActive = 0
			pc.NotSeekingJob = true
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.side_hustle_incorporated", map[string]kernel.ParamValue{
		"Business": kernel.EntityParam(bizEnt.ID),
		"Hustle":   kernel.RefParam(kernel.NewTextRef("modern.hustle."+p.HustleID, nil)),
	}), nil)
	return nil
}

// checkActiveBusinessCap enforces only the generous anti-OOM safety ceiling (MaxOwnedBusinesses = 32);
// portfolio size & self-management load are governed organically by convex SelfManagedBusinessBW, GM payroll, and board drag (v2.11.0 N1).
func (e *Engine) checkActiveBusinessCap(state *kernel.WorldState, actorID kernel.EntityID, _ modern.PersonComponent, _ bool) error {
	totalOwned := 0
	for _, edge := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := state.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindBusiness {
			continue
		}
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm); hasF && fc.PlayerOwned {
			totalOwned++
		}
	}
	if totalOwned >= modern.MaxOwnedBusinesses {
		return &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqKey:    "modern.prereq.max_businesses",
			PrereqParams: map[string]kernel.ParamValue{"Max": kernel.IntParam(modern.MaxOwnedBusinesses)},
			PrereqTextEN: fmt.Sprintf("Max %d active businesses", modern.MaxOwnedBusinesses),
			Detail:       fmt.Sprintf("active business portfolio cap reached (%d/%d)", totalOwned, modern.MaxOwnedBusinesses),
		}
	}
	return nil
}

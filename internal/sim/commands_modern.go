package sim

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// Modern domain two-phase command names.
const (
	CmdBuyAsset           = "buy_asset"
	CmdSellAsset          = "sell_asset"
	CmdSellAllAssets      = "modern:sell_all_assets"
	CmdBuyBond            = "buy_bond"
	CmdSellBond           = "sell_bond"
	CmdBuyItem            = "buy_item"
	CmdSellItem           = "sell_item"
	CmdCancelSubscription = "cancel_subscription"
	CmdSetLifestyle       = "set_lifestyle"
	CmdApplyJob           = "apply_job"
	CmdRelocate           = "relocate"
	CmdAcceptOpportunity  = "accept_opportunity"
	CmdPinOpportunity     = "pin_opportunity"
	CmdTakeMortgage       = "take_mortgage"
	CmdNegotiateCOLARaise = "negotiate_cola_raise"
	CmdManageUnion        = "manage_union"
)

func (e *Engine) registerModernCommands() {
	e.RegisterCommand(CmdBuyAsset, &buyAssetHandler{eng: e})
	e.RegisterCommand(CmdSellAsset, &sellAssetHandler{eng: e})
	e.RegisterCommand(CmdSellAllAssets, &sellAllAssetsHandler{eng: e})
	e.RegisterCommand(CmdBuyBond, &buyBondHandler{eng: e})
	e.RegisterCommand(CmdSellBond, &sellBondHandler{eng: e})
	e.RegisterCommand(CmdOpenCD, &openCDHandler{eng: e})
	e.RegisterCommand(CmdRedeemCD, &redeemCDHandler{eng: e})
	e.RegisterCommand(CmdBuyItem, &buyItemHandler{eng: e})
	e.RegisterCommand(CmdSellItem, &sellItemHandler{eng: e})
	e.RegisterCommand(CmdCancelSubscription, &cancelSubscriptionHandler{eng: e})
	e.RegisterCommand(CmdSetLifestyle, &setLifestyleHandler{eng: e})
	e.RegisterCommand(CmdApplyJob, &applyJobHandler{eng: e})
	e.RegisterCommand(CmdRelocate, &relocateHandler{eng: e})
	e.RegisterCommand(CmdAcceptOpportunity, &acceptOpportunityHandler{eng: e})
	e.RegisterCommand(CmdPinOpportunity, &pinOpportunityHandler{eng: e})
	e.RegisterCommand(CmdTakeMortgage, &takeMortgageHandler{eng: e})
	e.RegisterCommand(CmdNegotiateCOLARaise, &negotiateCOLARaiseHandler{eng: e})
	e.RegisterCommand(CmdManageUnion, &manageUnionHandler{eng: e})
	e.RegisterCommand(CmdRetire, &retireHandler{eng: e})
	e.RegisterCommand(CmdResignJob, &resignJobHandler{eng: e})
	e.RegisterCommand(CmdToggleSideHustle, &toggleSideHustleHandler{eng: e})
}

func addSoftCapStatDelta(actor *kernel.Entity, pc modern.PersonComponent, hasPC bool, statID kernel.StatID, baseDelta float64) {
	if actor == nil || baseDelta == 0 {
		return
	}
	effDelta := baseDelta
	if hasPC && baseDelta > 0 {
		switch statID {
		case "core:stat:education":
			effDelta = modern.ApplySoftCapGain(
				actor.BaseStats[statID],
				baseDelta,
				modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Intellect),
			)
		case "core:stat:reputation":
			effDelta = modern.ApplySoftCapGain(
				actor.BaseStats[statID],
				baseDelta,
				modern.SocialRateMult(pc.Innate, pc.CongenitalTraits),
				modern.SoftCapFor(pc.Innate.Normalized().Charisma),
			)
		}
	}
	lo, hi := 0.0, 100.0
	if statID == "core:stat:reputation" {
		lo, hi = -100.0, 100.0
	}
	actor.BaseStats[statID] = clampFloat(actor.BaseStats[statID]+effDelta, lo, hi)
}

func spawnStoryletFriend(ctx *kernel.TickContext, ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent) {
	var firstFriendEdgeID kernel.RelationID
	livingFriends := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			livingFriends++
			if firstFriendEdgeID == 0 {
				firstFriendEdgeID = edge.ID
			}
		}
	}
	if livingFriends >= 8 {
		if rel := ws.Graph.Get(firstFriendEdgeID); rel != nil {
			rel.Strength = clampFloat(rel.Strength+10, 0, 100)
		}
		return
	}
	iso := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.ISO3 != "" {
			iso = cc.ISO3
		}
	}
	fRNG := kernel.SplitRNG(ws.Seed, "storylet_friend", actor.ID, ws.Clock.Tick)
	ident := statsdb.GenerateIdentity(fRNG, iso)
	friendAge := pc.AgeYears + fRNG.IntN(9) - 4
	if friendAge < 18 {
		friendAge = 18
	}
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	traitPool := [][]string{{"loyal"}, {"curious"}, {"gregarious"}, {"empathetic"}, {"diligent"}}
	friend := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:friend:story_%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       88,
			"core:stat:stress":       12,
			"core:stat:education":    clampFloat(actor.BaseStats["core:stat:education"], 25, 75),
			"core:stat:credit_score": 660,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(friend, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(friendAge*int(tpy)),
		AgeYears:              friendAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Traits:                traitPool[fRNG.IntN(len(traitPool))],
	})
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        friend.ID,
		Kind:      kernel.RelFriend,
		Strength:  58 + float64(fRNG.IntN(12)),
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.new_friend", map[string]kernel.ParamValue{
		"Context": kernel.RefParam(kernel.NewTextRef("modern.friend_ctx.community", nil)),
		"Target":  kernel.EntityParam(friend.ID),
	}), nil)
}

func (e *Engine) activeActorContext(ws *kernel.WorldState) (*kernel.Entity, modern.PersonComponent, modern.CityComponent, modern.CountryComponent, error) {
	if ws.ActiveActorID == 0 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if err != nil || !ok {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: invalid residence geo", ErrInvalidCommand)
	}
	city, ok1, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	cc, ok2, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, e.Components, modern.CompCountry)
	if !ok1 || !ok2 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, fmt.Errorf("%w: missing city/country component", ErrInvalidCommand)
	}
	return actor, pc, city, cc, nil
}

func (e *Engine) requireAdultFreeActor(ws *kernel.WorldState) (*kernel.Entity, modern.PersonComponent, modern.CityComponent, modern.CountryComponent, error) {
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, err
	}
	if pc.AgeYears < 18 {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, &ActionBlockedError{
			Code:   ErrCodeAge18,
			Status: wire.ActionStatusAgeLocked,
			MinAge: 18,
		}
	}
	if modern.IsInCustody(pc) {
		return nil, modern.PersonComponent{}, modern.CityComponent{}, modern.CountryComponent{}, &ActionBlockedError{
			Code:   ErrCodeIncarcerated,
			Status: wire.ActionStatusBlocked,
		}
	}
	return actor, pc, city, cc, nil
}

func (e *Engine) resolveActorGeoPtrs(ws *kernel.WorldState, actor *kernel.Entity) (*modern.CityComponent, *modern.CountryComponent, bool) {
	if ws == nil || actor == nil {
		return nil, nil, false
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return nil, nil, false
	}
	var city modern.CityComponent
	var cc modern.CountryComponent
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
			city = ci
			cityPtr = &city
		}
	}
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if ctry, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); okCC {
			cc = ctry
			ccPtr = &cc
		}
	}
	if ccPtr == nil || cc.Currency == "" {
		return cityPtr, nil, false
	}
	return cityPtr, ccPtr, true
}

func maxAffordableInTargetCcy(ws *kernel.WorldState, personID kernel.EntityID, reqCcy kernel.ResourceID, maxTarget kernel.Amount, fallbackFX float64) kernel.Amount {
	if maxTarget <= 0 {
		return 0
	}
	if canAffordWithAutoFX(ws, personID, reqCcy, reqCcy, maxTarget, fallbackFX) {
		return maxTarget
	}
	lo, hi := kernel.Amount(0), maxTarget
	best := kernel.Amount(0)
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if canAffordWithAutoFX(ws, personID, reqCcy, reqCcy, mid, fallbackFX) {
			best = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func findLivingSpouseOrCivilPartner(ws *kernel.WorldState, actorID kernel.EntityID) (kernel.EntityID, *kernel.Entity) {
	if ws == nil || ws.Graph == nil {
		return 0, nil
	}
	var ids []kernel.EntityID
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, e := range ws.Graph.Outgoing(actorID, kind) {
			otherID := e.OtherEnd(actorID)
			if oEnt := ws.Entities.Get(otherID); oEnt != nil && oEnt.Alive {
				ids = append(ids, otherID)
			}
		}
	}
	if len(ids) == 0 {
		return 0, nil
	}
	slices.Sort(ids)
	return ids[0], ws.Entities.Get(ids[0])
}

// cleanupActorCityRelocationHousingAndJob closes prior rental leases, demotes foreign primary homes,
// updates HousingMode for targetCityID, and severs city/country/timezone-incompatible jobs cleanly.
func pickLangLocal(lang, en, ru string) string {
	if lang == "ru" {
		return ru
	}
	return en
}

func canAffordWithAutoFX(ws *kernel.WorldState, actorID kernel.EntityID, reqCcy, _ kernel.ResourceID, amt kernel.Amount, fallbackReqFX ...float64) bool {
	if amt <= 0 {
		return true
	}
	if ws.Ledger.Balance(actorID, reqCcy) >= amt {
		return true
	}
	reqFX := ws.Ledger.FXRates[reqCcy]
	if reqFX <= 0 && len(fallbackReqFX) > 0 && fallbackReqFX[0] > 0 {
		reqFX = fallbackReqFX[0]
	}
	if reqFX <= 0 {
		return false
	}
	reqUSD := float64(amt) / reqFX
	var availUSD float64
	if acc, ok := ws.Ledger.Accounts[actorID]; ok {
		ccys := make([]kernel.ResourceID, 0, len(acc))
		for ccy := range acc {
			ccys = append(ccys, ccy)
		}
		slices.Sort(ccys)
		for _, ccy := range ccys {
			bal := acc[ccy]
			fx := ws.Ledger.FXRates[ccy]
			if bal > 0 && fx > 0 {
				availUSD += float64(bal) / fx
			}
		}
	}
	// Include 3% buffer for FX spread when converting from non-target currencies.
	return availUSD >= reqUSD*1.03
}

func clampFloat(v, lo, hi float64) float64 {
	return kernel.Clamp(v, lo, hi)
}

func addCopingTrait(pc *modern.PersonComponent, trait string) {
	if pc == nil || trait == "" || slices.Contains(pc.CopingTraits, trait) {
		return
	}
	pc.CopingTraits = append(pc.CopingTraits, trait)
	slices.Sort(pc.CopingTraits)
}

func adjustRelKindStrength(ws *kernel.WorldState, actorID kernel.EntityID, kind string, delta float64) {
	if ws == nil || ws.Graph == nil {
		return
	}
	for _, rel := range ws.Graph.Outgoing(actorID, kind) {
		target := ws.Entities.Get(rel.OtherEnd(actorID))
		if target == nil || !target.Alive {
			continue
		}
		rel.Strength = clampFloat(rel.Strength+delta, 0, 100)
	}
}

func applyFatalActorDeath(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, causeKey string) {
	ws := ctx.State
	actor.Alive = false
	pc.DeathCauseKey = causeKey
	pc.DeathTick = ws.Clock.Tick
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *pc)
	cause := kernel.NewTextRef("modern.death_cause."+causeKey, nil)
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
		"Age": kernel.IntParam(int64(pc.AgeYears)),
	}), &cause)
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventPersonDied,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: actor.ID,
		Payload: modern.PersonDiedPayload{
			PersonID:      actor.ID,
			AgeYears:      pc.AgeYears,
			DeathCauseKey: causeKey,
		},
	})
}

func buildCityComponent(
	countryID kernel.EntityID,
	cityDefID, iso3, region string,
	gdpPerCapitaUSD float64,
	population int64,
	colMult float64,
	medianWage kernel.Amount,
	propIdx, rentIdx float64,
	depthUSD kernel.Amount,
	sectorBonuses map[string]float64,
	seismic, cyclone, flood, droughtHeat float64,
	coastalTsunami bool,
	resilience, latitude float64,
) modern.CityComponent {
	subProf := modern.ResolveSubnationalCityProfile(cityDefID, iso3, population)
	envProf := modern.ResolveCityEnvironmentalProfile(iso3, region, subProf.SettlementTier, droughtHeat, gdpPerCapitaUSD)
	return modern.CityComponent{
		CountryID:               countryID,
		Population:              population,
		CostOfLivingMult:        colMult,
		MedianFormalWage:        medianWage,
		PropertyIndex:           propIdx,
		RentIndex:               rentIdx,
		MonthlyDepthUSD:         depthUSD,
		SectorBonuses:           sectorBonuses,
		SeismicAnnualProb:       seismic,
		CycloneAnnualProb:       cyclone,
		FloodAnnualProb:         flood,
		DroughtHeatAnnualProb:   droughtHeat,
		CoastalTsunamiRisk:      coastalTsunami,
		BuildingCodeResilience:  resilience,
		Latitude:                latitude,
		AdminRegion:             subProf.AdminRegion,
		SettlementTier:          subProf.SettlementTier,
		SubnationalLEDeltaYears: subProf.LEDeltaYears,
		SubnationalLiteracyMult: subProf.LiteracyMult,
		SubnationalInformalMult: subProf.InformalMult,
		WildfireAnnualProb:      envProf.WildfireAnnualProb,
		PM25AnnualUgM3:          envProf.PM25AnnualUgM3,
		CleanCookingAccessPct:   envProf.CleanCookingAccessPct,
		PowerOutageMonthlyAvg:   envProf.PowerOutageMonthlyAvg,
		WASHSafeWaterPct:        envProf.WASHSafeWaterPct,
		WASHSanitationPct:       envProf.WASHSanitationPct,
	}
}

func previewEquitySaleCapGainsTax(
	state *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	pc modern.PersonComponent,
	ledger *modern.CapitalTaxLedger,
	mc modern.MarketComponent,
	rel *kernel.Relation,
	gross kernel.Amount,
	costBasisPortion kernel.Amount,
) (capTax, hostCapTax kernel.Amount, treasuryID kernel.EntityID, usResidual kernel.Amount, usTreasuryID kernel.EntityID) {
	if gross <= costBasisPortion {
		return 0, 0, 0, 0, 0
	}
	gain := gross - costBasisPortion
	if ledger != nil {
		availLoss := ledger.YTDRealizedLoss[mc.Currency] + ledger.LossCarryforward[mc.Currency]
		if availLoss >= gain {
			gain = 0
		} else {
			gain -= availLoss
		}
	}
	if gain <= 0 {
		return 0, 0, 0, 0, 0
	}
	acqTick := rel.Meta["acquired_tick"]
	if acqTick <= 0 {
		acqTick = float64(rel.CreatedAt)
	}
	heldMonths := max(int(state.Clock.Tick)-int(math.Round(acqTick)), 0)
	hostCapTax, treasuryID, usResidual, usTreasuryID = modern.ComputeCapitalGainsTaxSplitWithHolding(state, comps, pc, mc.CountryID, gain, heldMonths, false)
	capTax = hostCapTax + usResidual
	if capTax > gross {
		capTax = gross
		hostCapTax = min(hostCapTax, capTax)
		usResidual = capTax - hostCapTax
	}
	return capTax, hostCapTax, treasuryID, usResidual, usTreasuryID
}

func settleFounderCashWithCGT(
	ws *kernel.WorldState,
	poolID, actorID kernel.EntityID,
	ccy kernel.ResourceID,
	cash kernel.Amount,
	reason string,
	hostTax kernel.Amount,
	treasuryID kernel.EntityID,
	usTax kernel.Amount,
	usTreasuryID kernel.EntityID,
) error {
	if cash <= 0 || poolID == 0 {
		return nil
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, poolID, actorID, ccy, cash, reason, true); err != nil {
		return err
	}
	if hostTax > 0 && treasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, treasuryID, ccy, hostTax, "tax:business_exit_cgt", false)
	}
	if usTax > 0 && usTreasuryID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actorID, usTreasuryID, ccy, usTax, "tax:us_cbt_cap_gains", false)
	}
	return nil
}

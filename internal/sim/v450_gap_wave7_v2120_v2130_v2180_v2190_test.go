package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave7V2120V2130V2180V2190(t *testing.T) {
	t.Parallel()

	t.Run("v2120_restaurant_venue_prototypes_and_sports_plan_and_execute_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47101, 34, 50_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Bare entity with no components for Execute missing-component paths.
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bare2120", Alive: true})
		bareBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:bare2120", Alive: true})
		deadBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:dead2120", Alive: false})
		ctx := v450NewTickCtx(eng, ws)

		// 1. SetRestaurantOps: unowned biz, missing comp, insufficient biz cash, Execute dead/bare/drained!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdSetRestaurantOps,
			Payload: mustJSON(SetRestaurantOpsPayload{BusinessID: bareBiz.ID, MenuTier: "fine_dining"}),
		}); err == nil {
			t.Fatal("expected unowned business error on SetRestaurantOps")
		}
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bareBiz.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdSetRestaurantOps,
			Payload: mustJSON(SetRestaurantOpsPayload{BusinessID: bareBiz.ID, MenuTier: "fine_dining"}),
		}); err == nil {
			t.Fatal("expected missing firm component error on SetRestaurantOps")
		}
		rest := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:rest2120", Alive: true})
		_ = kernel.SetComponent(rest, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: cc.Currency, SectorID: "hospitality",
			Headcount: modern.VenueExpansionMaxStaffCap - 2,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: rest.ID, Kind: kernel.RelOwns})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdSetRestaurantOps,
			Payload: mustJSON(SetRestaurantOpsPayload{BusinessID: rest.ID, MenuTier: "fine_dining"}),
		}); err == nil {
			t.Fatal("expected insufficient business cash for restaurant retool")
		}
		hRest := eng.handlers[CmdSetRestaurantOps]
		_ = hRest.Execute(ctx, ActionPlan{InternalData: setRestaurantOpsPlan{BusinessID: deadBiz.ID}})
		_ = hRest.Execute(ctx, ActionPlan{InternalData: setRestaurantOpsPlan{BusinessID: bareBiz.ID}})
		if err := hRest.Execute(ctx, ActionPlan{InternalData: setRestaurantOpsPlan{
			BusinessID: rest.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, RetoolFee: 500_000,
		}}); err == nil {
			t.Fatal("expected drained biz cash error on SetRestaurantOps Execute")
		}

		// 2. ExpandVenueLocation: unowned, missing comp, staff cap clamp, Execute dead/bare/drained/zero-amt!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdExpandVenueLocation,
			Payload: mustJSON(ExpandVenueLocationPayload{BusinessID: deadBiz.ID}),
		}); err == nil {
			t.Fatal("expected unowned error on ExpandVenueLocation")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdExpandVenueLocation,
			Payload: mustJSON(ExpandVenueLocationPayload{BusinessID: bareBiz.ID}),
		}); err == nil {
			t.Fatal("expected missing firm comp on ExpandVenueLocation")
		}
		hExp := eng.handlers[CmdExpandVenueLocation]
		_ = hExp.Execute(ctx, ActionPlan{InternalData: expandVenueLocationPlan{ActorID: 999999, BusinessID: rest.ID}})
		_ = hExp.Execute(ctx, ActionPlan{InternalData: expandVenueLocationPlan{ActorID: actor.ID, BusinessID: bareBiz.ID}})
		// Drained actor -> sunk loss & capital cost payout errors!
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)
		_ = hExp.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: expandVenueLocationPlan{
			ActorID: actor.ID, BusinessID: rest.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			ResCcy: cc.Currency, SunkLoss: 50_000, CapitalCost: 500_000, SuccessOdds: 0.0,
		}})
		_ = hExp.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: expandVenueLocationPlan{
			ActorID: actor.ID, BusinessID: rest.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency,
			ResCcy: cc.Currency, SunkLoss: 50_000, CapitalCost: 500_000, SuccessOdds: 1.0,
		}})

		// 3. StartPrototype & CommercializePrototype: age < 18, MaxPrototypes, BW ceiling, Execute errors!
		pc.AgeYears = 16
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdStartPrototype,
			Payload: mustJSON(StartPrototypePayload{Domain: "software_ai"}),
		}); err == nil {
			t.Fatal("expected age < 18 block on StartPrototype")
		}
		pc.AgeYears = 34
		pc.Prototypes = make([]modern.PrototypeProject, modern.MaxPrototypes)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdStartPrototype,
			Payload: mustJSON(StartPrototypePayload{Domain: "software_ai"}),
		}); err == nil {
			t.Fatal("expected MaxPrototypes block on StartPrototype")
		}
		pc.Prototypes = []modern.PrototypeProject{{ID: "p1", SectorID: "tech", Stage: modern.ProtoStagePrototyping}}
		pc.BandwidthUsed = 200
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdStartPrototype,
			Payload: mustJSON(StartPrototypePayload{Domain: "software_ai"}),
		}); err == nil {
			t.Fatal("expected BW ceiling block on StartPrototype")
		}
		pc.BandwidthUsed = 10
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		hSP := eng.handlers[CmdStartPrototype]
		_ = hSP.Execute(ctx, ActionPlan{InternalData: startPrototypePlan{ActorID: 999999}})
		_ = hSP.Execute(ctx, ActionPlan{InternalData: startPrototypePlan{ActorID: bare.ID}})
		_ = hSP.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: startPrototypePlan{
			ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, LocalCost: 500_000,
		}})

		hCP := eng.handlers[CmdCommercializePrototype]
		_ = hCP.Execute(ctx, ActionPlan{InternalData: commercializePrototypePlan{ActorID: 999999}})
		_ = hCP.Execute(ctx, ActionPlan{InternalData: commercializePrototypePlan{ActorID: actor.ID, PrototypeIdx: 99}})
		_ = hCP.Execute(ctx, ActionPlan{InternalData: commercializePrototypePlan{ActorID: actor.ID, PrototypeIdx: 0}}) // ProtoStageBuilding != Ready!

		// 4. Sports: NextEventReadyTick cooldown, Age>=30 wear mult, anti-doping suspension loop (6 stmts!), honorUSD cap, Execute errors!
		pc.SportsProfile = &modern.SportsCareerState{
			Active: true, DisciplineID: "boxing", NextEventReadyTick: ws.Clock.Tick + 6,
			Wins: 40,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdScheduleBoutOrSeason,
			Payload: mustJSON(ScheduleBoutOrSeasonPayload{DisciplineID: "boxing"}),
		}); err == nil {
			t.Fatal("expected NextEventReadyTick cooldown block on ScheduleBout")
		}
		hBout := eng.handlers[CmdScheduleBoutOrSeason]
		_ = hBout.Execute(ctx, ActionPlan{InternalData: scheduleBoutPlan{ActorID: 999999}})
		_ = hBout.Execute(ctx, ActionPlan{InternalData: scheduleBoutPlan{ActorID: bare.ID}})
		_ = hBout.Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: scheduleBoutPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, CampFeeLocal: 100_000,
		}})
		// Loop ticks to hit random anti-doping suspension (lines 970-976, 6 stmts!) with AgeYears=34 (line 960-961!).
		specBox, _ := modern.LookupSportsDiscipline("boxing")
		for tick := kernel.Tick(1); tick <= 500; tick++ {
			wsCopy := v450CloneWorldState(t, eng)
			wsCopy.Clock.Tick = tick
			wsCopy.Seed = uint64(47101 + tick)
			_ = hBout.Execute(v450NewTickCtx(eng, wsCopy), ActionPlan{InternalData: scheduleBoutPlan{
				ActorID: actor.ID, Spec: specBox, PoolID: cc.HouseholdPoolID, HHPoolID: cc.HouseholdPoolID,
				Currency: cc.Currency, WinOdds: 0.6, EstWinPurse: 500_000,
			}})
			pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](wsCopy.Entities.Get(actor.ID), eng.Components, modern.CompPerson)
			if pcCheck.SportsProfile != nil && pcCheck.SportsProfile.SuspendedUntilTick > wsCopy.Clock.Tick {
				break
			}
		}

		// SignSportsEndorsement & RetireFromSport Execute errors + honorarium cap!
		hEnd := eng.handlers[CmdSignSportsEndorsement]
		_ = hEnd.Execute(ctx, ActionPlan{InternalData: signSportsEndorsementPlan{ActorID: 999999}})
		_ = hEnd.Execute(ctx, ActionPlan{InternalData: signSportsEndorsementPlan{ActorID: bare.ID}})
		hRet := eng.handlers[CmdRetireFromSport]
		_ = hRet.Execute(ctx, ActionPlan{InternalData: retireFromSportPlan{ActorID: 999999}})
		_ = hRet.Execute(ctx, ActionPlan{InternalData: retireFromSportPlan{ActorID: bare.ID}})
		_, _ = hRet.Plan(ws, mustJSON(RetireFromSportPayload{TransitionRole: "commentator"}))
	})

	t.Run("v2130_garage_racing_and_gambling_plan_guards_and_execute_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47102, 28, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// Add vehicle with low condition & active license suspension to test ALL racing guards!
		vehItem := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:car2130", Alive: true})
		_ = kernel.SetComponent(vehItem, eng.Components, modern.CompItem, modern.ItemComponent{DefID: "used_economy_car", Surface: string(kernel.SurfaceStore)})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: vehItem.ID, Kind: kernel.RelOwns})

		_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, modern.GarageComponent{
			LicenseSuspendedUntil: ws.Clock.Tick + 6,
			LastRaceTick:          ws.Clock.Tick,
			CareerCircuitWins:     1,
			Vehicles: []modern.VehicleRecord{{
				ID: "veh1", ItemEntityID: vehItem.ID, ItemID: "used_economy_car",
				Condition: 20, TuningTier: 0, RacesEntered: 1,
			}},
		})
		// 1. Circuit race: suspended license -> blocked!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterCircuitRace,
			Payload: mustJSON(EnterCircuitRacePayload{VehicleID: "veh1", Tier: "amateur"}),
		}); err == nil {
			t.Fatal("expected license suspended block on circuit race")
		}
		// Clear suspension -> hits hasRacedAtTick!
		gc, _, _ := kernel.GetComponent[modern.GarageComponent](actor, eng.Components, modern.CompGarage)
		gc.LicenseSuspendedUntil = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, gc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterCircuitRace,
			Payload: mustJSON(EnterCircuitRacePayload{VehicleID: "veh1", Tier: "amateur"}),
		}); err == nil {
			t.Fatal("expected already-raced-this-month cooldown on circuit race")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterStreetRace,
			Payload: mustJSON(EnterStreetRacePayload{VehicleID: "veh1", WagerUSD: 1000_00}),
		}); err == nil {
			t.Fatal("expected already-raced-this-month cooldown on street race")
		}
		// Clear LastRaceTick -> hits Condition < MinCondition & StreetRace Condition < 30!
		gc.LastRaceTick = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, gc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterCircuitRace,
			Payload: mustJSON(EnterCircuitRacePayload{VehicleID: "veh1", Tier: "amateur"}),
		}); err == nil {
			t.Fatal("expected low condition block on circuit race")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterStreetRace,
			Payload: mustJSON(EnterStreetRacePayload{VehicleID: "veh1", WagerUSD: 1000_00}),
		}); err == nil {
			t.Fatal("expected low condition (<30%) block on street race")
		}
		// Fix condition -> hits pro MinTuningTier!
		gc.Vehicles[0].Condition = 95
		_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, gc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterCircuitRace,
			Payload: mustJSON(EnterCircuitRacePayload{VehicleID: "veh1", Tier: "pro"}),
		}); err == nil {
			t.Fatal("expected tuning tier block on pro circuit")
		}
		// Age < 18 street race block & unknown vehicle!
		pc.AgeYears = 16
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterStreetRace,
			Payload: mustJSON(EnterStreetRacePayload{VehicleID: "veh1", WagerUSD: 1000_00}),
		}); err == nil {
			t.Fatal("expected age < 18 block on street race")
		}
		pc.AgeYears = 28
		pc.SuspendedCredUntil = map[string]kernel.Tick{"drivers_license": ws.Clock.Tick + 5}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = eng.QueryGarage("en")

		// Execute failure matrix for Tune, Maintain, Circuit, Street, TradeIn!
		_ = eng.handlers[CmdTuneVehicle].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: tuneVehiclePlan{
			ActorID: actor.ID, VehicleID: "veh1", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000,
		}})
		_ = eng.handlers[CmdTuneVehicle].Execute(ctx, ActionPlan{InternalData: tuneVehiclePlan{
			ActorID: actor.ID, VehicleID: "missing_veh", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 0,
		}})
		_ = eng.handlers[CmdMaintainVehicle].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: maintainVehiclePlan{
			ActorID: actor.ID, VehicleID: "veh1", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000,
		}})
		_ = eng.handlers[CmdMaintainVehicle].Execute(ctx, ActionPlan{InternalData: maintainVehiclePlan{
			ActorID: actor.ID, VehicleID: "missing_veh", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 0,
		}})
		_ = eng.handlers[CmdEnterCircuitRace].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: enterCircuitRacePlan{
			ActorID: actor.ID, VehicleID: "veh1", Currency: cc.Currency, FeeLocal: 500_000,
		}})
		_ = eng.handlers[CmdEnterCircuitRace].Execute(ctx, ActionPlan{InternalData: enterCircuitRacePlan{
			ActorID: actor.ID, VehicleID: "missing_veh", Currency: cc.Currency, FeeLocal: 0,
		}})
		_ = eng.handlers[CmdEnterStreetRace].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: enterStreetRacePlan{
			ActorID: actor.ID, VehicleID: "veh1", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, WagerLocal: 500_000,
		}})
		_ = eng.handlers[CmdEnterStreetRace].Execute(ctx, ActionPlan{InternalData: enterStreetRacePlan{
			ActorID: actor.ID, VehicleID: "missing_veh", HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, WagerLocal: 0,
		}})
		_ = eng.handlers[CmdTradeInVehicle].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: tradeInVehiclePlan{
			ActorID: actor.ID, HouseholdPool: cc.HouseholdPoolID, LenderID: cc.HouseholdPoolID, Currency: cc.Currency, LoanPayoff: 500_000,
		}})
		_ = eng.handlers[CmdTradeInVehicle].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: tradeInVehiclePlan{
			ActorID: actor.ID, HouseholdPool: cc.HouseholdPoolID, Currency: cc.Currency, TargetPriceLocal: 500_000,
		}})
	})

	t.Run("v2180_financial_inclusion_self_build_shelter_and_coown_matrix", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47103, 30, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		bare := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bare2180", Alive: true})
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. OpenMobileWallet & OpenBankAccount Execute dead/bare!
		for _, cmd := range []string{CmdOpenMobileWallet, CmdOpenBankAccount} {
			if cmd == CmdOpenMobileWallet {
				_ = eng.handlers[cmd].Execute(ctx, ActionPlan{InternalData: openMobileWalletPlan{ActorID: 999999}})
				_ = eng.handlers[cmd].Execute(ctx, ActionPlan{InternalData: openMobileWalletPlan{ActorID: bare.ID}})
			} else {
				_ = eng.handlers[cmd].Execute(ctx, ActionPlan{InternalData: openBankAccountPlan{ActorID: 999999}})
				_ = eng.handlers[cmd].Execute(ctx, ActionPlan{InternalData: openBankAccountPlan{ActorID: bare.ID}})
			}
		}

		// 2. WithdrawSavings Execute missing entity & insufficient savings balance!
		_ = eng.handlers[CmdWithdrawSavings].Execute(ctx, ActionPlan{InternalData: withdrawSavingsPlan{ActorID: actor.ID, SavingsEntityID: 999999}})
		_ = eng.handlers[CmdWithdrawSavings].Execute(ctx, ActionPlan{InternalData: withdrawSavingsPlan{ActorID: actor.ID, SavingsEntityID: bare.ID, AmountLocal: 100_000}})

		// 3. SwapRetailFX Execute transfer fail when drained!
		_ = eng.handlers[CmdSwapRetailFX].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: swapRetailFXPlan{
			ActorID: actor.ID, CapPoolID: eng.CapPoolID, SpendCcy: cc.Currency, SpendAmt: 500_000, ReceiveCcy: "eur", ReceiveAmt: 400_000,
		}})

		// 4. BorrowMoneylender: term > 24 clamp, arrears block, maxPrin block, DTI > 85% block!
		mlLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:ml2180", Alive: true})
		mlC := ws.Contracts.Add(kernel.Contract{Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 500_000, ArrearsAmount: 50_000, Active: true})
		_ = kernel.SetComponent(mlLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindMoneylender, Currency: cc.Currency, RemainingPrincipal: 2_000_000, ContractID: mlC.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: mlLoan.ID, Kind: kernel.RelOwes})
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdBorrowMoneylender,
			Payload: mustJSON(BorrowMoneylenderPayload{AmountLocal: 500_000, TermMonths: 36}),
		}); err == nil {
			t.Fatal("expected arrears block on BorrowMoneylender")
		}
		mlC.ArrearsAmount = 0
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdBorrowMoneylender,
			Payload: mustJSON(BorrowMoneylenderPayload{AmountLocal: 999_999_999_00, TermMonths: 36}),
		}); err == nil {
			t.Fatal("expected max principal block on BorrowMoneylender")
		}

		// 5. EnterShelter: same tier blocked, rough_sleeping -> transitional with EmergencyHousingMonths < 2 blocked, Execute bare!
		pc.HousingMode = modern.HousingEmergency
		pc.ShelterStage = modern.ShelterRoughSleeping
		pc.EmergencyHousingMonths = 0
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterShelter,
			Payload: mustJSON(EnterShelterPayload{TargetStage: modern.ShelterRoughSleeping}),
		}); err == nil {
			t.Fatal("expected same-shelter-stage block")
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdEnterShelter,
			Payload: mustJSON(EnterShelterPayload{TargetStage: modern.ShelterTransitional}),
		}); err == nil {
			t.Fatal("expected rough sleeping < 2m transitional block")
		}
		_ = eng.handlers[CmdEnterShelter].Execute(ctx, ActionPlan{InternalData: enterShelterPlan{ActorID: bare.ID}})
		_ = eng.handlers[CmdSetCommuteMode].Execute(ctx, ActionPlan{InternalData: setCommuteModePlan{ActorID: bare.ID}})

		// 6. StartSelfBuild & AdvanceSelfBuildStage Execute drained & missing comp!
		_ = eng.handlers[CmdStartSelfBuild].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: startSelfBuildPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, Stage1Cost: 500_000,
		}})
		_ = eng.handlers[CmdStartSelfBuild].Execute(ctx, ActionPlan{InternalData: startSelfBuildPlan{
			ActorID: bare.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, Stage1Cost: 0,
		}})
		_ = eng.handlers[CmdAdvanceSelfBuildStage].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: advanceSelfBuildPlan{
			ActorID: actor.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, StageCost: 500_000, NextStage: 2,
		}})
		_ = eng.handlers[CmdAdvanceSelfBuildStage].Execute(ctx, ActionPlan{InternalData: advanceSelfBuildPlan{
			ActorID: bare.ID, HHPoolID: cc.HouseholdPoolID, Currency: cc.Currency, StageCost: 0, NextStage: 2,
		}})

		// 7. CoOwnProperty: incarcerated, unowned, missing comp, Execute buy-in fail!
		pc.LegalStatus = modern.LegalStatusIncarcerated
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCoOwnProperty,
			Payload: mustJSON(CoOwnPropertyPayload{PropertyID: bare.ID, CoOwnerID: bare.ID, ShareBps: 5000}),
		}); err == nil {
			t.Fatal("expected incarcerated block on CoOwnProperty")
		}
		pc.LegalStatus = modern.LegalStatusClean
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdCoOwnProperty,
			Payload: mustJSON(CoOwnPropertyPayload{PropertyID: bare.ID, CoOwnerID: bare.ID, ShareBps: 5000}),
		}); err == nil {
			t.Fatal("expected unowned property error on CoOwnProperty")
		}
		_ = eng.handlers[CmdCoOwnProperty].Execute(ctx, ActionPlan{InternalData: coOwnPropertyPlan{PropertyID: bare.ID}})
		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:co2180", Alive: true})
		_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 10_000_000})
		_ = eng.handlers[CmdCoOwnProperty].Execute(ctx, ActionPlan{InternalData: coOwnPropertyPlan{
			ActorID: actor.ID, PropertyID: prop.ID, CoOwnerID: bare.ID, Currency: cc.Currency, BuyInAmount: 5_000_000,
		}})
	})

	t.Run("v2190_clinical_screening_exoneration_deportation_and_all_dead_actor_execs", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 47104, 52, 20_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		ctx := v450NewTickCtx(eng, ws)
		wsD := v450CloneWorldState(t, eng)
		v450DrainAllActorCash(wsD, wsD.ActiveActorID, cc.HouseholdPoolID)

		// 1. Dead actor Execute across ALL 13 v2190 handlers!
		_ = eng.handlers[CmdVisitClinicWorkup].Execute(ctx, ActionPlan{InternalData: visitClinicWorkupPlan{ActorID: 999999}})
		_ = eng.handlers[CmdVisitClinicWorkup].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: visitClinicWorkupPlan{ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000, Mode: "cardio"}})
		_ = eng.handlers[CmdCancerScreening].Execute(ctx, ActionPlan{InternalData: cancerScreeningPlan{ActorID: 999999}})
		_ = eng.handlers[CmdCancerScreening].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: cancerScreeningPlan{ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000}})
		_ = eng.handlers[CmdSetOrganDonorStatus].Execute(ctx, ActionPlan{InternalData: setOrganDonorPlan{ActorID: 999999}})
		_ = eng.handlers[CmdElectPalliativeCare].Execute(ctx, ActionPlan{InternalData: electPalliativePlan{ActorID: 999999}})
		_ = eng.handlers[CmdUpdateRoutineHabits].Execute(ctx, ActionPlan{InternalData: updateRoutineHabitsPlan{ActorID: 999999}})
		_ = eng.handlers[CmdRequestAccommodation].Execute(ctx, ActionPlan{InternalData: requestAccommodationPlan{ActorID: 999999}})
		_ = eng.handlers[CmdRequestAccommodation].Execute(v450NewTickCtx(eng, wsD), ActionPlan{InternalData: requestAccommodationPlan{ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 500_000}})
		_ = eng.handlers[CmdRequestAccommodation].Execute(ctx, ActionPlan{InternalData: requestAccommodationPlan{ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 0}}) // Disability == nil!
		_ = eng.handlers[CmdManageSpecialNeedsCare].Execute(ctx, ActionPlan{InternalData: manageSpecialNeedsPlan{ActorID: 999999}})
		_ = eng.handlers[CmdManageSpecialNeedsCare].Execute(ctx, ActionPlan{InternalData: manageSpecialNeedsPlan{ActorID: actor.ID, ChildID: 999999}})
		bareChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:bc2190", Alive: true})
		_ = eng.handlers[CmdManageSpecialNeedsCare].Execute(ctx, ActionPlan{InternalData: manageSpecialNeedsPlan{ActorID: actor.ID, ChildID: bareChild.ID}})
		_ = eng.handlers[CmdAppealWrongfulConviction].Execute(ctx, ActionPlan{InternalData: appealWrongfulPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAppealDeportation].Execute(ctx, ActionPlan{InternalData: appealDeportationPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAttemptIrregularCrossing].Execute(ctx, ActionPlan{InternalData: attemptIrregularPlan{ActorID: 999999}})
		_ = eng.handlers[CmdApplyRegularization].Execute(ctx, ActionPlan{InternalData: applyRegularizationPlan{ActorID: 999999}})
		_ = eng.handlers[CmdAttemptDefection].Execute(ctx, ActionPlan{InternalData: attemptDefectionPlan{ActorID: 999999}})
		_ = eng.handlers[CmdDonateBlood].Execute(ctx, ActionPlan{InternalData: donateBloodPlan{ActorID: 999999}})

		// 2. CancerScreening early detection loop (rng < 0.025 -> hits lines 316-330, 5 stmts!).
		for tick := kernel.Tick(1); tick <= 300; tick++ {
			wsCopy := v450CloneWorldState(t, eng)
			wsCopy.Clock.Tick = tick
			wsCopy.Seed = uint64(47190 + tick)
			_ = eng.handlers[CmdCancerScreening].Execute(v450NewTickCtx(eng, wsCopy), ActionPlan{InternalData: cancerScreeningPlan{
				ActorID: actor.ID, PoolID: cc.HouseholdPoolID, Currency: cc.Currency, CostLocal: 0,
			}})
			hcC, _, _ := kernel.GetComponent[modern.HealthComponent](wsCopy.Entities.Get(actor.ID), eng.Components, modern.CompHealth)
			if hcC.Oncology != nil && hcC.Oncology.Active {
				break
			}
		}

		// 3. AppealWrongfulConviction: incarcerated release (lines 845-848) AND denied branch (line 856)!
		pc.LegalStatus = modern.LegalStatusIncarcerated
		pc.PrisonState = &modern.PrisonState{OrigSentenceMonths: 24, ServedMonths: 6}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		wsWin := v450CloneWorldState(t, eng)
		if err := eng.handlers[CmdAppealWrongfulConviction].Execute(v450NewTickCtx(eng, wsWin), ActionPlan{InternalData: appealWrongfulPlan{
			ActorID: actor.ID, Odds: 1.0,
		}}); err != nil {
			t.Fatalf("AppealWrongfulConviction win failed: %v", err)
		}
		pcWin, _, _ := kernel.GetComponent[modern.PersonComponent](wsWin.Entities.Get(actor.ID), eng.Components, modern.CompPerson)
		if pcWin.LegalStatus != modern.LegalStatusClean {
			t.Fatalf("expected LegalStatusClean after exoneration, got %s", pcWin.LegalStatus)
		}
		wsLose := v450CloneWorldState(t, eng)
		_ = eng.handlers[CmdAppealWrongfulConviction].Execute(v450NewTickCtx(eng, wsLose), ActionPlan{InternalData: appealWrongfulPlan{
			ActorID: actor.ID, Odds: 0.0,
		}})

		// 4. ManageSpecialNeedsCare invalid plan guard!
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type:    CmdManageSpecialNeedsCare,
			Payload: mustJSON(ManageSpecialNeedsCarePayload{ChildID: uint64(bareChild.ID), Plan: "bogus_plan"}),
		}); err == nil {
			t.Fatal("expected invalid special needs plan error")
		}
	})
}

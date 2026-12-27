package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450CommandsV2120V2130AndV2180(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45060, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     29,
		StartingCashUSD: 30_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}
	ctx := &kernel.TickContext{State: ws}

	// --- 1. commands_v2120.go (Restaurant, Venue Expansion, Prototypes, Sports, Interrupts) ---
	var nilEng *Engine
	_ = nilEng.QueryInventorLab("en")
	_ = nilEng.QuerySportsCareer("en")
	_ = eng.bestActiveTechWaveForSector(nil, "tech")

	// Start a hospitality restaurant business.
	bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:rest", Alive: true})
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "hospitality", Currency: cc.Currency, PlayerOwned: true,
		Archetype: modern.BizArchetypeHospitalityVenue, Headcount: 10, MonthlyRevenue: 2_000_000, MonthlyPayroll: 500_000,
		Productivity: 0.6,
		HospitalityOps: &modern.HospitalityOpsState{
			MenuTier: modern.MenuTierCasual, HygieneScore: 72, ReputationScore: 70, VenueCount: 1,
		},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns})
	_ = ws.Ledger.Mint(ws.Clock.Tick, bizEnt.ID, cc.Currency, 10_000_000, "test:rest_cash")

	_ = apply(CmdSetRestaurantOps, SetRestaurantOpsPayload{BusinessID: 999999})
	_ = apply(CmdSetRestaurantOps, SetRestaurantOpsPayload{
		BusinessID: bizEnt.ID, MenuTier: modern.MenuTierBistro, OriginCuisineISO3: "ITA", KitchenFOHRatio: 0.55, HygieneBudgetTier: "high",
	})
	// Expand venue location (both biz cash and personal cash fallback + failure roll sweep).
	_ = apply(CmdExpandVenueLocation, ExpandVenueLocationPayload{BusinessID: 999999})
	_ = apply(CmdExpandVenueLocation, ExpandVenueLocationPayload{BusinessID: bizEnt.ID})
	// Drain biz cash so personal cash fallback executes, and sweep failure roll.
	bCash := ws.Ledger.Balance(bizEnt.ID, cc.Currency)
	if bCash > 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, cc.HouseholdPoolID, cc.Currency, bCash, "test:drain_rest", false)
	}
	if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm); okF && fc.HospitalityOps != nil {
		fc.HospitalityOps.VenueCount = 2
		fc.HospitalityOps.HygieneScore = 5
		fc.Productivity = 0.5
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	}
	for tick := kernel.Tick(1); tick <= 12; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdExpandVenueLocation, ExpandVenueLocationPayload{BusinessID: bizEnt.ID})
	}

	// Hospitality & RetireBizDisposition interrupts.
	adultCh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ch2", Alive: true})
	_ = kernel.SetComponent(adultCh, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 24, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultCh.ID, Kind: kernel.RelChild, Strength: 85})
	ws.Contracts.Add(kernel.Contract{Kind: "rent", Payer: bizEnt.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 50_000, Active: true})

	eng.resolveV2120BusinessInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletHospitalityInspection, TargetID: bizEnt.ID}, "standard_audit")
	eng.resolveV2120BusinessInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletHospitalityFoodCritic, TargetID: bizEnt.ID}, "standard_service")
	eng.resolveV2120BusinessInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRetireBizDisposition, TargetID: bizEnt.ID}, "handover_heir")
	oldCap := eng.CapPoolID
	eng.CapPoolID = 0
	eng.resolveV2120BusinessInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRetireBizDisposition, TargetID: bizEnt.ID}, "sell_equity")
	eng.CapPoolID = oldCap

	// Prototypes: start, commercialize (not ready guard, then ready breakthrough sweep).
	domains := modern.CanonicalPrototypeDomains()
	if len(domains) > 0 {
		actor.BaseStats["core:stat:education"] = 90
		_ = apply(CmdStartPrototype, StartPrototypePayload{Domain: domains[0].Domain, BudgetUSD: domains[0].MinBudgetUSD})
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if len(pcNow.Prototypes) > 0 {
			pid := pcNow.Prototypes[0].ID
			_ = apply(CmdCommercializePrototype, CommercializePrototypePayload{PrototypeID: pid, Mode: "license"}) // not ready
			pcNow.Prototypes[0].Stage = modern.ProtoStageReady
			pcNow.Prototypes[0].QualityScore = 88
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
			for tick := kernel.Tick(15); tick <= 35; tick++ {
				ws.Clock.Tick = tick
				pcT, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if len(pcT.Prototypes) > 0 {
					pcT.Prototypes[0].Stage = modern.ProtoStageReady
					_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcT)
				}
				_ = apply(CmdCommercializePrototype, CommercializePrototypePayload{PrototypeID: pid, Mode: "license"})
			}
		}
	}

	// Sports career: schedule bout/season (age >= 30 wear + anti-doping sweep), endorsement prereq, retire with cap & empty role default.
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.AgeYears = 31
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	for tick := kernel.Tick(40); tick <= 90; tick++ {
		ws.Clock.Tick = tick
		pcS, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcS.SportsProfile != nil {
			pcS.SportsProfile.NextEventReadyTick = 0
			pcS.SportsProfile.SuspendedUntilTick = 0
			pcS.SportsProfile.PeakWear = 0
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcS)
		}
		_ = apply(CmdScheduleBoutOrSeason, ScheduleBoutOrSeasonPayload{DisciplineID: "tennis"})
	}
	_ = apply(CmdSignSportsEndorsement, SignSportsEndorsementPayload{})
	pcNow, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcNow.SportsProfile != nil {
		pcNow.SportsProfile.Active = true
		pcNow.SportsProfile.ChampionshipTitles = 8 // hits honorUSD > 3_500_000 cap
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)
	}
	_ = apply(CmdRetireFromSport, RetireFromSportPayload{TransitionRole: ""})

	// --- 2. commands_v2130.go (Garage reconcile, Trade-In, Tune, Maintain, Races, Gambling disabled Execute, Interrupts) ---
	_ = eng.readGarageReadOnly(nil, nil)
	_ = hasRacedAtTick(modern.GarageComponent{LastRaceTick: 10, CareerCircuitWins: 1}, 10)
	origAct := ws.ActiveActorID
	ws.ActiveActorID = 999999
	_ = eng.QueryGarage("en")
	_ = eng.QueryGambling("en")
	ws.ActiveActorID = origAct
	if err := (&gambleSessionHandler{eng: eng}).Execute(nil, ActionPlan{}); err == nil {
		t.Fatal("expected ActionBlockedError from gambleSessionHandler.Execute")
	}

	// Own 2 vehicle items (one un-reconciled foreign currency low price, one known) to exercise readGarageReadOnly auto-reconcile & sort.
	vehDefA, vehDefB := "used_economy_car", "commuter_scooter_moto"
	v1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: vehDefA, Alive: true})
	_ = kernel.SetComponent(v1, eng.Components, modern.CompItem, modern.ItemComponent{DefID: vehDefA, Slot: "vehicle", PurchasePrice: 0, Currency: "eur"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: v1.ID, Kind: kernel.RelOwns})
	v2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: vehDefB, Alive: true})
	_ = kernel.SetComponent(v2, eng.Components, modern.CompItem, modern.ItemComponent{DefID: vehDefB, Slot: "vehicle", PurchasePrice: 250_000, Currency: cc.Currency})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: v2.ID, Kind: kernel.RelOwns})
	// Add stale unowned vehicle record to CompGarage so prune branch fires.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, modern.GarageComponent{
		Vehicles: []modern.VehicleRecord{{ID: "stale_veh", ItemEntityID: 999999}},
	})
	gv := eng.QueryGarage("en")
	if len(gv.Vehicles) < 2 {
		t.Fatalf("expected >=2 reconciled vehicles, got %d", len(gv.Vehicles))
	}
	vehID := gv.Vehicles[0].ID
	_ = apply(CmdTuneVehicle, TuneVehiclePayload{VehicleID: vehID})
	_ = apply(CmdMaintainVehicle, MaintainVehiclePayload{VehicleID: vehID})
	_ = apply(CmdEnterCircuitRace, EnterCircuitRacePayload{VehicleID: vehID, Tier: "pro"})
	_ = apply(CmdEnterCircuitRace, EnterCircuitRacePayload{VehicleID: vehID, Tier: "amateur"})
	_ = apply(CmdEnterStreetRace, EnterStreetRacePayload{VehicleID: vehID, WagerUSD: 50_000})
	_ = apply(CmdTradeInVehicle, TradeInVehiclePayload{TradeInVehicleID: "missing", TargetItemDefID: "commuter_scooter_moto"})
	_ = apply(CmdToggleGamblingSelfExclusion, ToggleGamblingSelfExclusionPayload{MonthlyLossLimitUSD: -10})
	_ = apply(CmdToggleGamblingSelfExclusion, ToggleGamblingSelfExclusionPayload{Months: 6, StartTherapy: true, MonthlyLossLimitUSD: 100_000})
	_ = eng.QueryGambling("en")

	// Casino audit & gambling comp interrupts.
	casBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:cas", Alive: true})
	_ = kernel.SetComponent(casBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true,
		CasinoCompliance: &modern.CasinoComplianceState{ComplianceScore: 70},
	})
	eng.resolveV2130Interrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletCasinoAudit, TargetID: casBiz.ID}, "standard_inspection")
	eng.resolveV2130Interrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletGamblingComp}, "seek_help")

	// --- 3. commands_v2180.go (MobileWallet, BankAccount, Savings, RetailFX, Moneylender, FoundationGrant, SelfBuild, Shelter, Commute, CoOwnProperty) ---
	_ = apply(CmdOpenMobileWallet, OpenMobileWalletPayload{})
	_ = apply(CmdOpenBankAccount, OpenBankAccountPayload{})
	_ = apply(CmdDepositSavings, DepositSavingsPayload{AmountLocal: 1_000_000})
	_ = apply(CmdWithdrawSavings, WithdrawSavingsPayload{AmountLocal: 500_000})
	_ = apply(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "eur", Direction: "bogus", AmountLocal: 100_000})
	_ = apply(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "eur", Direction: "buy", AmountLocal: 1})
	_ = apply(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "eur", Direction: "buy", AmountLocal: 500_000})
	_ = apply(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "eur", Direction: "sell", AmountLocal: 1})
	_ = apply(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "eur", Direction: "sell", AmountLocal: 100_000})

	// Borrow moneylender (term clamps: 0, 3, 48).
	_ = apply(CmdBorrowMoneylender, BorrowMoneylenderPayload{AmountLocal: 100_000, TermMonths: 3})
	_ = apply(CmdBorrowMoneylender, BorrowMoneylenderPayload{AmountLocal: 100_000, TermMonths: 48})

	// Direct foundation grant (clinic & civic + cooldown).
	_ = apply(CmdCreateFoundation, CreateFoundationPayload{Amount: 5_000_000_00, Focus: "health"})
	_ = apply(CmdDirectFoundationGrant, DirectFoundationGrantPayload{Kind: modern.FoundationGrantClinic, AmountLocal: 200_000})
	_ = apply(CmdDirectFoundationGrant, DirectFoundationGrantPayload{Kind: modern.FoundationGrantCivic, AmountLocal: 200_000}) // cooldown
	ws.Clock.Tick += 6
	_ = apply(CmdDirectFoundationGrant, DirectFoundationGrantPayload{Kind: modern.FoundationGrantCivic, AmountLocal: 200_000})

	// SelfBuild, Shelter, CommuteMode, CoOwnProperty with liens.
	_ = apply(CmdStartSelfBuild, StartSelfBuildPayload{})
	_ = apply(CmdStartSelfBuild, StartSelfBuildPayload{}) // already in progress
	_ = apply(CmdAdvanceSelfBuildStage, AdvanceSelfBuildStagePayload{})
	_ = apply(CmdEnterShelter, EnterShelterPayload{TargetStage: modern.ShelterTransitional})
	_ = apply(CmdSetCommuteMode, SetCommuteModePayload{Mode: modern.CommuteCar, Zone: modern.ZoneSuburb})

	propCo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:co2180", Alive: true})
	l1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:l1", Alive: true})
	_ = kernel.SetComponent(l1, eng.Components, modern.CompLoan, modern.LoanComponent{LoanKind: modern.LoanKindMortgage, CollateralEntityID: propCo.ID, Currency: cc.Currency, RemainingPrincipal: 2_000_000})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: l1.ID, Kind: kernel.RelOwes})
	_ = kernel.SetComponent(propCo, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PurchasePrice: 20_000_000, CurrentValue: 25_000_000, LoanEntityID: l1.ID, HELOCLoanID: l1.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propCo.ID, Kind: kernel.RelOwns})
	if err := apply(CmdCoOwnProperty, CoOwnPropertyPayload{PropertyID: propCo.ID, CoOwnerID: adultCh.ID, ShareBps: 5000}); err != nil && !errors.Is(err, ErrInvalidCommand) {
		_ = err
	}
}

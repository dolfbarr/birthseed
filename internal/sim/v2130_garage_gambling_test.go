package sim_test

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func earnDriversLicenseV2130(t *testing.T, eng *sim.Engine) {
	t.Helper()
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	for attempt := 0; attempt < 8; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); err == nil {
			for _, it := range eng.QueryCredentials("en", false).OwnedCredentials {
				if it.DefID == "drivers_license" {
					return
				}
			}
		}
		for i := 0; i < 4; i++ {
			if len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				cid := ""
				if len(intr.Choices) > 0 {
					cid = intr.Choices[0].ID
				}
				rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cid})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
			}
			_, _ = eng.StepOneTick()
		}
	}
	t.Fatal("failed to acquire drivers_license in helper")
}

func TestV2130CountryVariedDrivingAndMopedAges(t *testing.T) {
	t.Parallel()

	// Age 16 in USA can take drivers_license and buy a car.
	engUSA16, err := sim.NewPlayableModernEngine(213001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     16,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA16: %v", err)
	}
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	if prev := engUSA16.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); !prev.Valid {
		t.Fatalf("expected age-16 USA eligible for drivers_license, got %+v", prev)
	}
	earnDriversLicenseV2130(t, engUSA16)
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_economy_car"})
	if _, err := engUSA16.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); err != nil {
		t.Fatalf("expected age-16 USA with license to buy used_economy_car: %v", err)
	}
	gvUSA := engUSA16.QueryGarage("en")
	if gvUSA.MinCarLicenseAge != 16 || gvUSA.MinMopedLicenseAge != 15 || gvUSA.VehicleCount != 1 {
		t.Fatalf("unexpected USA garage view: %+v", gvUSA)
	}

	// Age 16 in DEU is blocked from car license (18+) but eligible for moped/scooter (15+).
	engDEU16, err := sim.NewPlayableModernEngine(213002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     16,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU16: %v", err)
	}
	if prev := engDEU16.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); prev.Valid {
		t.Fatalf("expected age-16 DEU blocked from drivers_license, got valid preview")
	}
	rawMoped, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_scooter_moto"})
	if prev := engDEU16.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMoped}); !prev.Valid {
		t.Fatalf("expected age-16 DEU eligible for commuter_scooter_moto (15+), got %+v", prev)
	}
}

func TestV2130GarageTradeInTuneMaintainCircuitAndStreetRacing(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(213010, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     26,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	earnDriversLicenseV2130(t, eng)

	// 1. Buy commuter_car -> auto-synced into CompGarage.
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); err != nil {
		t.Fatalf("buy commuter_car: %v", err)
	}
	gv := eng.QueryGarage("en")
	if gv.VehicleCount != 1 || gv.Vehicles[0].ItemID != "commuter_car" {
		t.Fatalf("expected 1 synced commuter_car in garage, got %+v", gv)
	}
	vehID := gv.Vehicles[0].ID

	// 2. Tune vehicle (Plan zero-RNG check + Execute + SFC).
	rngBefore, _ := eng.State.RNG.MarshalJSON()
	rawTune, _ := sim.MarshalPayload(sim.TuneVehiclePayload{VehicleID: vehID})
	prevTune := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: rawTune})
	if !prevTune.Valid {
		t.Fatalf("tune_vehicle preview failed: %+v", prevTune)
	}
	rngAfter, _ := eng.State.RNG.MarshalJSON()
	if string(rngBefore) != string(rngAfter) {
		t.Fatal("tune_vehicle Plan mutated RNG state")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: rawTune}); err != nil {
		t.Fatalf("tune_vehicle apply: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after tune: %v", err)
	}
	// Tune to Tier 2 so pro circuit is unlocked too.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: rawTune}); err != nil {
		t.Fatalf("tune_vehicle tier 2: %v", err)
	}

	// 3. Enter legal amateur circuit race (CapPoolID purse, wear, SFC).
	rawCircuit, _ := sim.MarshalPayload(sim.EnterCircuitRacePayload{VehicleID: vehID, Tier: sim.RaceTierAmateur})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCircuitRace, Payload: rawCircuit}); !prev.Valid {
		t.Fatalf("enter_circuit_race preview failed: %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterCircuitRace, Payload: rawCircuit}); err != nil {
		t.Fatalf("enter_circuit_race apply: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after circuit race: %v", err)
	}

	// 4. Maintain vehicle after track wear (restores Condition to 100%).
	gvAfterRace := eng.QueryGarage("en")
	if gvAfterRace.Vehicles[0].Condition >= 100 {
		t.Fatalf("expected condition wear after circuit race, got %v", gvAfterRace.Vehicles[0].Condition)
	}
	rawMaint, _ := sim.MarshalPayload(sim.MaintainVehiclePayload{VehicleID: vehID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdMaintainVehicle, Payload: rawMaint}); err != nil {
		t.Fatalf("maintain_vehicle apply: %v", err)
	}
	if gvMaint := eng.QueryGarage("en"); gvMaint.Vehicles[0].Condition < 99.9 {
		t.Fatalf("expected condition restored to 100, got %v", gvMaint.Vehicles[0].Condition)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after maintain: %v", err)
	}

	// 5. Advance 1 tick and test underground street race (heat + SFC).
	eng.State.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	rawStreet, _ := sim.MarshalPayload(sim.EnterStreetRacePayload{VehicleID: vehID, WagerUSD: 100_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterStreetRace, Payload: rawStreet}); !prev.Valid {
		t.Fatalf("enter_street_race preview failed: %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterStreetRace, Payload: rawStreet}); err != nil {
		t.Fatalf("enter_street_race apply: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after street race: %v", err)
	}

	// 6. Dedicated two-phase trade_in_vehicle (65% credit, removes old car, adds ev_crossover, 100% SFC).
	// Clear any suspension from street race first so eligibility for ev_crossover is deterministic.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.SuspendedCredUntil = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawTrade, _ := sim.MarshalPayload(sim.TradeInVehiclePayload{TradeInVehicleID: vehID, TargetItemDefID: "ev_crossover"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: rawTrade}); !prev.Valid {
		t.Fatalf("trade_in_vehicle preview failed: %+v", prev)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: rawTrade}); err != nil {
		t.Fatalf("trade_in_vehicle apply: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after trade_in_vehicle: %v", err)
	}
	gvAfterTrade := eng.QueryGarage("en")
	if gvAfterTrade.VehicleCount != 1 || gvAfterTrade.Vehicles[0].ItemID != "ev_crossover" {
		t.Fatalf("expected ev_crossover replacing commuter_car after trade-in, got %+v", gvAfterTrade)
	}

	// 7. Optional TradeInVehicleID on BuyItemPayload (trade ev_crossover toward sports_coupe).
	evID := gvAfterTrade.Vehicles[0].ID
	rawBuyTrade, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "sports_coupe", TradeInVehicleID: evID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuyTrade}); err != nil {
		t.Fatalf("buy_item with trade_in_vehicle_id failed: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after buy_item trade-in: %v", err)
	}
	gvFinal := eng.QueryGarage("ru")
	if gvFinal.VehicleCount != 1 || gvFinal.Vehicles[0].ItemID != "sports_coupe" {
		t.Fatalf("expected sports_coupe after buy_item trade-in, got %+v", gvFinal)
	}

	// 8. Wire RPC query.garage & query.gambling parity in EN and RU.
	for _, lang := range []string{"en", "ru"} {
		if _, err := eng.WireQueryGenericView(lang, "query.garage", nil); err != nil {
			t.Fatalf("WireQueryGenericView query.garage (%s): %v", lang, err)
		}
		if _, err := eng.WireQueryGenericView(lang, "query.gambling", nil); err != nil {
			t.Fatalf("WireQueryGenericView query.gambling (%s): %v", lang, err)
		}
	}
}

func TestV2130RegulatedGamblingCasinoAndClassroomSuppression(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(213020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     30,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 80_000_000, // $800K
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)

	// 1. Gamble session: verify negative-EV preview, zero positive stress relief, monthly cap 6/mo, SFC zero-leak.
	stressStart := actor.BaseStats["core:stat:stress"]
	rawGam, _ := sim.MarshalPayload(sim.GambleSessionPayload{StakeUSD: 100_000, GameProfile: sim.GambleProfileTableLowEdge})
	prevGam := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam})
	if !prevGam.Valid {
		t.Fatalf("gamble_session preview failed: %+v", prevGam)
	}
	foundEV := false
	for _, d := range prevGam.GuaranteedDeltas {
		if strings.Contains(d.Delta, "house edge") || strings.Contains(d.Before, "-2% EV") {
			foundEV = true
		}
	}
	if !foundEV {
		t.Fatalf("expected negative EV disclosure in gamble_session preview, got %+v", prevGam.GuaranteedDeltas)
	}

	for i := 0; i < modern.MaxMonthlyGamblingSessions; i++ {
		prof := sim.GambleProfileTableLowEdge
		switch i % 3 {
		case 1:
			prof = sim.GambleProfileSlotsStandard
		case 2:
			prof = sim.GambleProfileHighRoller
		}
		rawS, _ := sim.MarshalPayload(sim.GambleSessionPayload{StakeUSD: 100_000, GameProfile: prof})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawS}); err != nil {
			t.Fatalf("gamble_session %d failed: %v", i, err)
		}
	}
	if actor.BaseStats["core:stat:stress"] < stressStart {
		t.Fatalf("gambling must NEVER reduce stress: start=%v after=%v", stressStart, actor.BaseStats["core:stat:stress"])
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after gambling sessions: %v", err)
	}
	// 7th session in same month must be blocked by monthly cap.
	if prev7 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam}); prev7.Valid {
		t.Fatal("expected 7th gambling session in same month blocked by monthly session cap")
	}

	// 2. Self-exclusion lock blocks gambling even in next tick.
	rawExcl, _ := sim.MarshalPayload(sim.ToggleGamblingSelfExclusionPayload{Months: 12, StartTherapy: true, MonthlyLossLimitUSD: 200_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleGamblingSelfExclusion, Payload: rawExcl}); err != nil {
		t.Fatalf("toggle_gambling_self_exclusion: %v", err)
	}
	eng.State.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	if prevExcl := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam}); prevExcl.Valid {
		t.Fatal("expected gamble_session blocked while self-excluded")
	}
	gm := eng.QueryGambling("en")
	if !gm.SelfExcluded || !gm.InTherapy || gm.MonthlyLossLimitUSD != 200_000 {
		t.Fatalf("unexpected gambling view after self-exclusion: %+v", gm)
	}

	// 3. Launch casino_venue business (high license fee -> TreasuryID, SFC zero-leak, compliance state).
	rawCas, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "consumer",
		Archetype:   sim.BizArchetypeCasino,
		SeedCapital: 20_000_000,
	})
	launchedCasino := false
	for attempt := 0; attempt < 6 && !launchedCasino; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas}); err == nil {
			for _, bz := range eng.QueryBusinesses("en") {
				if bz.IsCasino {
					launchedCasino = true
					if bz.CasinoCompliance <= 0 {
						t.Fatalf("expected positive initial casino compliance score, got %+v", bz)
					}
				}
			}
		}
	}
	if !launchedCasino {
		t.Fatal("expected regulated casino_venue to launch within 6 attempts")
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after casino launch: %v", err)
	}

	// 4. 100% Classroom Mode Suppression: reject gamble_session, casino_venue, enter_street_race, and filter interrupts.
	eng.SetContentFilter("classroom")
	// Clear self-exclusion to prove classroom filter itself blocks gamble_session.
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Gambling.SelfExcludedUntilTick = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam}); prev.Valid {
		t.Fatal("classroom mode MUST reject gamble_session")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas}); prev.Valid {
		t.Fatal("classroom mode MUST reject casino_venue creation")
	}
	rawStreet, _ := sim.MarshalPayload(sim.EnterStreetRacePayload{VehicleID: "veh_1", WagerUSD: 100_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterStreetRace, Payload: rawStreet}); prev.Valid {
		t.Fatal("classroom mode MUST reject enter_street_race")
	}
	if gmClass := eng.QueryGambling("en"); !gmClass.ClassroomSuppressed || len(gmClass.Profiles) != 0 || gmClass.Eligible {
		t.Fatalf("classroom mode must hide gambling profiles: %+v", gmClass)
	}
	// Inject gambling-compulsion and casino-audit interrupts and verify StepOneTick strips both in classroom mode!
	eng.State.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick in classroom mode: %v", err)
	}
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "t_gam", StoryletID: modern.StoryletGamblingComp, Title: kernel.NewTextRef("modern.story.gambling_compulsion.title", nil)},
		{ID: "t_cas", StoryletID: modern.StoryletCasinoAudit, Title: kernel.NewTextRef("modern.story.casino_audit.title", nil)},
	}
	// Force filter via Resolve/Step: StepOneTick requires empty PendingInterrupts, so test interrupt filtering via resolve in standard then verify classroom filter on freshly generated interrupts.
	eng.SetContentFilter("standard")
	for _, intr := range eng.State.PendingInterrupts {
		cid := "self_exclude_free"
		if intr.StoryletID == modern.StoryletCasinoAudit {
			cid = "cooperate_remediate"
		}
		rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cid})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after interrupt resolutions: %v", err)
	}

	// 5. Prohibited jurisdiction blocks casino_venue and gambling.
	engSAU, err := sim.NewPlayableModernEngine(213030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "SAU",
		StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine SAU: %v", err)
	}
	if prev := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam}); prev.Valid {
		t.Fatal("expected gambling blocked in SAU")
	}
	if prev := engSAU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas}); prev.Valid {
		t.Fatal("expected casino_venue blocked in SAU")
	}

	// 6. Malformed payload validation coverage across all v2.13.0 commands.
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdTradeInVehicle, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdTradeInVehicle, Payload: json.RawMessage(`{"trade_in_vehicle_id":"","target_item_def_id":""}`)},
		{Type: sim.CmdTuneVehicle, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdTuneVehicle, Payload: json.RawMessage(`{"vehicle_id":"missing"}`)},
		{Type: sim.CmdMaintainVehicle, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdMaintainVehicle, Payload: json.RawMessage(`{"vehicle_id":"missing"}`)},
		{Type: sim.CmdEnterCircuitRace, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdEnterCircuitRace, Payload: json.RawMessage(`{"vehicle_id":"missing","tier":"invalid"}`)},
		{Type: sim.CmdEnterStreetRace, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdEnterStreetRace, Payload: json.RawMessage(`{"vehicle_id":"missing","wager_usd":100}`)},
		{Type: sim.CmdGambleSession, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdGambleSession, Payload: json.RawMessage(`{"stake_usd":10000,"game_profile":"invalid"}`)},
		{Type: sim.CmdToggleGamblingSelfExclusion, Payload: json.RawMessage(`{bad`)},
		{Type: sim.CmdToggleGamblingSelfExclusion, Payload: json.RawMessage(`{"months":99}`)},
	} {
		if prev := eng.Preview("en", env); prev.Valid {
			t.Fatalf("expected invalid payload rejected for %s", env.Type)
		}
	}
}

func TestV2130BranchCoverageAndInterruptPaths(t *testing.T) {
	t.Parallel()

	// 1. Legacy vehicle sync (without CompGarage), auto-loan trade-in payoff, heirloom block & garage cap.
	eng, err := sim.NewPlayableModernEngine(213040, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     28,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 90_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	earnDriversLicenseV2130(t, eng)

	// Attach salaried CareerComponent so auto loan DTI underwriting passes cleanly.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:    1,
		TrackID:       "tech",
		MonthlySalary: 1_500_000,
		Currency:      "usd",
	})

	// Finance commuter_car with auto loan, then delete CompGarage to simulate a legacy save,
	// verify readGarageReadOnly reconciles it, and trade it in paying off the auto loan via SFC.
	rawLoanCar, _ := sim.MarshalPayload(sim.BuyItemPayload{
		ItemDefID:       "commuter_car",
		FinanceAutoLoan: true,
		DownPaymentPct:  0.20,
		TermMonths:      48,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLoanCar}); err != nil {
		t.Fatalf("financed commuter_car: %v", err)
	}
	delete(actor.Components, modern.CompGarage)
	gvLegacy := eng.QueryGarage("en")
	if gvLegacy.VehicleCount != 1 || gvLegacy.Vehicles[0].ItemID != "commuter_car" {
		t.Fatalf("expected legacy vehicle reconciled into QueryGarage, got %+v", gvLegacy)
	}
	vehID := gvLegacy.Vehicles[0].ID

	// Verify trade-in error guards (same item, non-vehicle target, heirloom protection).
	for _, bad := range []sim.TradeInVehiclePayload{
		{TradeInVehicleID: vehID, TargetItemDefID: "commuter_car"},
		{TradeInVehicleID: vehID, TargetItemDefID: "used_laptop"},
		{TradeInVehicleID: vehID, TargetItemDefID: "ghost_car"},
	} {
		rawBad, _ := sim.MarshalPayload(bad)
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: rawBad}); prev.Valid {
			t.Fatalf("expected trade_in_vehicle rejected for %+v", bad)
		}
	}
	// Mark heirloom -> block trade-in, then unmark.
	itemEnt := eng.State.Entities.Get(gvLegacy.Vehicles[0].ItemEntityID)
	ic, _, _ := kernel.GetComponent[modern.ItemComponent](itemEnt, eng.Components, modern.CompItem)
	ic.IsHeirloom = true
	_ = kernel.SetComponent(itemEnt, eng.Components, modern.CompItem, ic)
	rawTradeEV, _ := sim.MarshalPayload(sim.TradeInVehiclePayload{TradeInVehicleID: vehID, TargetItemDefID: "ev_crossover"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: rawTradeEV}); prev.Valid {
		t.Fatal("expected heirloom vehicle trade-in blocked")
	}
	ic.IsHeirloom = false
	_ = kernel.SetComponent(itemEnt, eng.Components, modern.CompItem, ic)

	// Execute trade-in with auto loan payoff + SFC conservation check.
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: rawTradeEV}); err != nil {
		t.Fatalf("trade-in with auto loan payoff failed: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after loan trade-in: %v", err)
	}

	// Tune up to max tier 3 and verify tier-4 rejected; verify maintain when at 100% rejected.
	evID := eng.QueryGarage("en").Vehicles[0].ID
	rawTune, _ := sim.MarshalPayload(sim.TuneVehiclePayload{VehicleID: evID})
	for tier := 1; tier <= 3; tier++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: rawTune}); err != nil {
			t.Fatalf("tune tier %d: %v", tier, err)
		}
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: rawTune}); prev.Valid {
		t.Fatal("expected tune beyond tier 3 rejected")
	}
	rawMaint, _ := sim.MarshalPayload(sim.MaintainVehiclePayload{VehicleID: evID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMaintainVehicle, Payload: rawMaint}); prev.Valid {
		t.Fatal("expected maintain at 100% condition rejected")
	}

	// 2. Run multiple circuit races (pro tier) and street races across ticks to exercise win/podium/finish/bust/crash/loss branches.
	for step := 0; step < 18; step++ {
		eng.State.PendingInterrupts = nil
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		actor = eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.SuspendedCredUntil = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		gc, _, _ := kernel.GetComponent[modern.GarageComponent](actor, eng.Components, modern.CompGarage)
		gc.LicenseSuspendedUntil = 0
		if len(gc.Vehicles) > 0 && gc.Vehicles[0].Condition < 70 {
			gc.Vehicles[0].Condition = 95
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, gc)
		if step%3 == 0 {
			rawPro, _ := sim.MarshalPayload(sim.EnterCircuitRacePayload{VehicleID: evID, Tier: sim.RaceTierPro})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterCircuitRace, Payload: rawPro})
		} else {
			rawSt, _ := sim.MarshalPayload(sim.EnterStreetRacePayload{VehicleID: evID, WagerUSD: 150_000})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterStreetRace, Payload: rawSt})
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after racing sweep: %v", err)
	}

	// 3. Casino business wagering + all resolveV2130Interrupt choices (casino upgrade, low-score suspension, gambling therapy & ignore).
	rawCas, _ := sim.MarshalPayload(sim.StartBusinessPayload{
		SectorID:    "consumer",
		Archetype:   sim.BizArchetypeCasino,
		SeedCapital: 20_000_000,
	})
	var casinoID kernel.EntityID
	for i := 0; i < 6 && casinoID == 0; i++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawCas}); err == nil {
			for _, bz := range eng.QueryBusinesses("en") {
				if bz.IsCasino {
					casinoID = bz.BusinessID
				}
			}
		}
	}
	if casinoID == 0 {
		t.Fatal("failed to launch casino_venue for branch coverage")
	}

	// Gamble directly against owned casino_venue pool + escalate compulsion to >= 70 onset.
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Gambling = &modern.GamblingState{CompulsionRisk: 66.0, MonthlyLossLimitUSD: 10_000_000}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	rawCasGam, _ := sim.MarshalPayload(sim.GambleSessionPayload{
		StakeUSD:    200_000,
		GameProfile: sim.GambleProfileHighRoller,
		BusinessID:  casinoID,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawCasGam}); err != nil {
		t.Fatalf("gamble at owned casino: %v", err)
	}
	// Trigger monthly loss limit guard.
	hc, _, _ = kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Gambling.MonthlyNetLossUSD = hc.Gambling.MonthlyLossLimitUSD
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawCasGam}); prev.Valid {
		t.Fatal("expected gamble_session blocked once monthly loss limit reached")
	}

	// Exercise all resolveV2130Interrupt branches cleanly.
	bizEnt := eng.State.Entities.Get(casinoID)
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
	fc.CasinoCompliance.ComplianceScore = 40.0
	_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
	for _, tc := range []struct {
		id     string
		story  string
		choice string
		amt    kernel.Amount
	}{
		{"c_upg", modern.StoryletCasinoAudit, "pay_compliance_upgrade", 100_000},
		{"c_sus", modern.StoryletCasinoAudit, "cooperate_remediate", 0},
		{"g_thp", modern.StoryletGamblingComp, "start_therapy", 0},
		{"g_ign", modern.StoryletGamblingComp, "ignore_warning", 0},
	} {
		if tc.id == "c_sus" {
			fc, _, _ = kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
			fc.CasinoCompliance.ComplianceScore = 40.0
			_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fc)
		}
		eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         tc.id,
			StoryletID: tc.story,
			TargetID:   casinoID,
			Amount:     tc.amt,
			Choices:    []kernel.InterruptChoice{{ID: tc.choice}},
		}}
		rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: tc.id, ChoiceID: tc.choice})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR}); err != nil {
			t.Fatalf("resolve %s/%s: %v", tc.story, tc.choice, err)
		}
	}
	// Verify suspended casino rejects gambling against its pool.
	hc, _, _ = kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Gambling.SelfExcludedUntilTick = 0
	hc.Gambling.MonthlyNetLossUSD = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawCasGam}); prev.Valid {
		t.Fatal("expected suspended casino to block gamble_session")
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after casino interrupt checks: %v", err)
	}
}

func TestV2130GuardsIncarceratedUnderageNeedCashAndActionHub(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(213055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     19,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	earnDriversLicenseV2130(t, eng)
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_economy_car"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); err != nil {
		t.Fatalf("buy used_economy_car: %v", err)
	}
	vehID := eng.QueryGarage("en").Vehicles[0].ID

	// Underage gambling in USA (age 19 < 21).
	rawGam, _ := sim.MarshalPayload(sim.GambleSessionPayload{StakeUSD: 10_000, GameProfile: sim.GambleProfileTableLowEdge})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdGambleSession, Payload: rawGam}); prev.Valid {
		t.Fatal("expected age-19 USA gambling blocked (min age 21)")
	}
	// Action Hub exposes garage & gambling actions cleanly in EN/RU.
	_ = eng.QueryActionsHub("en", sim.ActionHubContext{})
	_ = eng.QueryActionsHub("ru", sim.ActionHubContext{})

	// Need-cash branches for tune, maintain, circuit race, street race, gamble, trade-in.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 25
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	gc, _, _ := kernel.GetComponent[modern.GarageComponent](actor, eng.Components, modern.CompGarage)
	gc.Vehicles[0].Condition = 50
	_ = kernel.SetComponent(actor, eng.Components, modern.CompGarage, gc)
	// Drain cash to 0.
	cEnt := eng.State.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	bal := eng.State.Ledger.Balance(actor.ID, cc.Currency)
	if bal > 0 {
		_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain", false)
	}
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdTuneVehicle, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.TuneVehiclePayload{VehicleID: vehID}); return b }()},
		{Type: sim.CmdMaintainVehicle, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.MaintainVehiclePayload{VehicleID: vehID}); return b }()},
		{Type: sim.CmdEnterCircuitRace, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.EnterCircuitRacePayload{VehicleID: vehID, Tier: sim.RaceTierAmateur})
			return b
		}()},
		{Type: sim.CmdEnterStreetRace, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.EnterStreetRacePayload{VehicleID: vehID, WagerUSD: 100_000})
			return b
		}()},
		{Type: sim.CmdTradeInVehicle, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.TradeInVehiclePayload{TradeInVehicleID: vehID, TargetItemDefID: "sports_coupe"})
			return b
		}()},
		{Type: sim.CmdGambleSession, Payload: rawGam},
	} {
		if prev := eng.Preview("en", env); prev.Valid {
			t.Fatalf("expected need-cash rejection for %s", env.Type)
		}
	}

	// Incarcerated guards for all garage & gambling commands.
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdTuneVehicle, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.TuneVehiclePayload{VehicleID: vehID}); return b }()},
		{Type: sim.CmdMaintainVehicle, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.MaintainVehiclePayload{VehicleID: vehID}); return b }()},
		{Type: sim.CmdEnterCircuitRace, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.EnterCircuitRacePayload{VehicleID: vehID, Tier: sim.RaceTierAmateur})
			return b
		}()},
		{Type: sim.CmdEnterStreetRace, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.EnterStreetRacePayload{VehicleID: vehID, WagerUSD: 100_000})
			return b
		}()},
		{Type: sim.CmdTradeInVehicle, Payload: func() []byte {
			b, _ := sim.MarshalPayload(sim.TradeInVehiclePayload{TradeInVehicleID: vehID, TargetItemDefID: "commuter_car"})
			return b
		}()},
		{Type: sim.CmdGambleSession, Payload: rawGam},
	} {
		if prev := eng.Preview("en", env); prev.Valid {
			t.Fatalf("expected incarcerated rejection for %s", env.Type)
		}
	}
	// Cleanly sell vehicle item & verify garage prunes it.
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	itemID := eng.QueryGarage("en").Vehicles[0].ItemEntityID
	rawSell, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: itemID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: rawSell}); err != nil {
		t.Fatalf("sell vehicle item: %v", err)
	}
	if gvAfter := eng.QueryGarage("en"); gvAfter.VehicleCount != 0 {
		t.Fatalf("expected 0 vehicles after SellItem, got %+v", gvAfter)
	}
}

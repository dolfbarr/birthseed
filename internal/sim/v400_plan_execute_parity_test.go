package sim_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV400PlanExecuteParityAndQASanitation(t *testing.T) {
	t.Parallel()

	t.Run("QA10_SandboxGrantCashOverflowBounds", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40010, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 26, StartingCashUSD: 500_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		for _, badAmt := range []kernel.Amount{0, math.MaxInt64, math.MinInt64, 500_000_000_000_000, -500_000_000_000_000} {
			raw, _ := sim.MarshalPayload(sim.SandboxGrantCashPayload{Amount: badAmt})
			prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSandboxGrantCash, Payload: raw})
			if prev.Valid {
				t.Fatalf("QA-10: expected sandbox_grant_cash(%d) preview invalid, got valid", badAmt)
			}
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSandboxGrantCash, Payload: raw}); err == nil {
				t.Fatalf("QA-10: expected sandbox_grant_cash(%d) Apply to fail", badAmt)
			}
		}
		// Valid bounded grant passes both Plan and Execute with exact conservation.
		okRaw, _ := sim.MarshalPayload(sim.SandboxGrantCashPayload{Amount: 1_000_000})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSandboxGrantCash, Payload: okRaw}); !prev.Valid {
			t.Fatalf("QA-10: expected bounded sandbox grant valid, got %+v", prev)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSandboxGrantCash, Payload: okRaw}); err != nil {
			t.Fatalf("QA-10: bounded sandbox grant Apply failed: %v", err)
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("QA-10: conservation failed: %v", err)
		}
	})

	t.Run("QA13_ExtremeInputBoundsRejectedInPlan", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40013, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 28, StartingCashUSD: 50_000_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// 1. set_business_levers extreme floats rejected.
		bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, Productivity: 1.0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		for _, p := range []sim.SetBusinessLeversPayload{
			{BusinessID: bizEnt.ID, Headcount: 4, PricingLever: 1e9},
			{BusinessID: bizEnt.ID, Headcount: 4, PricingLever: -1e9},
			{BusinessID: bizEnt.ID, Headcount: 4, MarketingLever: 0.99},
			{BusinessID: bizEnt.ID, Headcount: 4, ReinvestLever: -0.5},
		} {
			raw, _ := sim.MarshalPayload(p)
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: raw}); prev.Valid {
				t.Fatalf("QA-13: set_business_levers accepted out-of-range payload %+v", p)
			}
		}

		// 2. set_household_finance extreme AllowanceFrac rejected.
		for _, frac := range []float64{-1e9, -0.01, 0.50, 1e18} {
			raw, _ := sim.MarshalPayload(sim.SetHouseholdFinancePayload{Mode: modern.FinanceModeSeparate, AllowanceFrac: frac})
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetHouseholdFinance, Payload: raw}); prev.Valid {
				t.Fatalf("QA-13: set_household_finance accepted out-of-range allowance_frac=%v", frac)
			}
		}

		// 3. update_routine_habits out-of-range floats rejected.
		for _, p := range []sim.UpdateRoutineHabitsPayload{
			{SleepQuality: -1e9, DietQuality: 80},
			{SleepQuality: 10, DietQuality: 80},
			{SleepQuality: 80, DietQuality: 1e18},
		} {
			raw, _ := sim.MarshalPayload(p)
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdUpdateRoutineHabits, Payload: raw}); prev.Valid {
				t.Fatalf("QA-13: update_routine_habits accepted out-of-range payload %+v", p)
			}
		}

		// 4. manage_dating_profile absurd age bounds rejected.
		for _, p := range []sim.ManageDatingProfilePayload{
			{Action: "configure", MinAge: -1_000_000, MaxAge: 35},
			{Action: "configure", MinAge: 20, MaxAge: math.MaxInt32},
			{Action: "configure", MinAge: 40, MaxAge: 25},
		} {
			raw, _ := sim.MarshalPayload(p)
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: raw}); prev.Valid {
				t.Fatalf("QA-13: manage_dating_profile accepted absurd age bounds %+v", p)
			}
		}

		// 5. add_journal_note absurd sequence rejected.
		badNoteRaw, _ := sim.MarshalPayload(sim.AddJournalNotePayload{Text: "hello", Seq: math.MaxInt64})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: badNoteRaw}); prev.Valid {
			t.Fatal("QA-13: add_journal_note accepted math.MaxInt64 chronicle seq")
		}
	})

	t.Run("QA27_BusinessHiringCooldownPaidMarketingArrearsAndPostTaxPublicDividends", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40027, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 30, StartingCashUSD: 100_000_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		bizEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:tech", Alive: true})
		_ = ws.Ledger.Mint(ws.Clock.Tick, bizEnt.ID, "usd", 50_000_000, "test:biz_seed")
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, Productivity: 1.0,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

		// First hire (+8: 4 -> 12) succeeds.
		hire1, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: bizEnt.ID, Headcount: 12, HasGM: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: hire1}); err != nil {
			t.Fatalf("QA-27 first hire 4->12: %v", err)
		}
		// Immediate second hire in the same tick is blocked by hiring cooldown.
		hire2, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{BusinessID: bizEnt.ID, Headcount: 16, HasGM: true})
		prev2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: hire2})
		if prev2.Valid || prev2.Status != wire.ActionStatusCooldown {
			t.Fatalf("QA-27: expected hiring cooldown on same-tick second hire, got %+v", prev2)
		}

		// Cash-exhausted firm with MarketingLever=0.30 and RivalLobbyRegulation must NOT free-ride and must accrue OpExArrears when unable to cover rent/compliance.
		if bal := ws.Ledger.Balance(bizEnt.ID, "usd"); bal > 0 {
			cEnt := ws.Entities.Get(pc.ResidenceCountryID)
			cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
			_ = ws.Ledger.Transfer(ws.Clock.Tick, bizEnt.ID, cc.HouseholdPoolID, "usd", bal, "test:drain_biz", false)
		}
		fcLow, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
		fcLow.Productivity = 0.50
		fcLow.MarketingLever = 0.30
		fcLow.PricingLever = -0.20
		fcLow.RivalReaction = "lobby_regulation"
		fcLow.RivalReactionUntil = ws.Clock.Tick + 6
		_ = kernel.SetComponent(bizEnt, eng.Components, modern.CompFirm, fcLow)
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick cash-exhausted biz: %v", err)
		}
		fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, eng.Components, modern.CompFirm)
		if fcAfter.OpExArrears <= 0 {
			t.Fatalf("QA-27: expected unpaid rent/compliance to accrue OpExArrears, got %d", fcAfter.OpExArrears)
		}

		// Public company quarterly dividend must be computed strictly from post-tax QuarterNetProfitAcc and available cash,
		// NEVER from pre-tax Trailing4QtrEBITDA when QuarterNetProfitAcc <= 0.
		pubMkt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:market:pub_qa27", Alive: true})
		_ = kernel.SetComponent(pubMkt, eng.Components, modern.CompMarket, modern.MarketComponent{
			CountryID: pc.ResidenceCountryID, SectorID: "tech", Currency: "usd",
			Price: 10_000, PrevPrice: 10_000, TotalSharesMillis: 100_000_000, IsCompanyListing: true,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: pubMkt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick,
			Meta: map[string]float64{"qty": 100_000, "qty_millis": 100_000_000},
		})
		pubBiz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:business:pub_qa27", Alive: true})
		_ = ws.Ledger.Mint(ws.Clock.Tick, pubBiz.ID, "usd", 20_000_000, "test:pub_cash")
		_ = kernel.SetComponent(pubBiz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 4, PlayerOwned: true, HasGM: true,
			Productivity: 0.45, PricingLever: -0.20, PublicMarketID: pubMkt.ID,
			DividendPayoutBps: 5000, DividendPayoutSet: true,
			Trailing4QtrEBITDA:  [4]kernel.Amount{50_000_000, 50_000_000, 50_000_000, 50_000_000},
			QuarterNetProfitAcc: -5_000_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: pubBiz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		// Advance to next quarter boundary and confirm zero pre-tax dividend leakage when net profit is negative.
		actorCashBefore := ws.Ledger.Balance(actor.ID, "usd")
		for !ws.Clock.IsQuarterBoundary(ws.Clock.Tick) || ws.Clock.Tick == 0 {
			ws.PendingInterrupts = nil
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("StepOneTick pub dividend: %v", err)
			}
		}
		if gotCash := ws.Ledger.Balance(actor.ID, "usd"); gotCash > actorCashBefore {
			t.Fatalf("QA-27: loss-making public company leaked pre-tax dividend to shareholder (before=%d after=%d)", actorCashBefore, gotCash)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("QA-27 conservation failed: %v", err)
		}
	})

	t.Run("QA28_AgingWearSub005SuppressedAndLabelAligned", func(t *testing.T) {
		t.Parallel()
		eng27, err := sim.NewPlayableModernEngine(40028, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 27,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine 27: %v", err)
		}
		vs27 := eng27.QueryVitalStatus("en")
		for _, d := range vs27.HealthDrivers {
			if d.DriverKey == "hp_aging" {
				t.Fatalf("QA-28: 27yo must not emit sub-0.05 hp_aging driver (got %+v)", d)
			}
		}

		eng78, err := sim.NewPlayableModernEngine(400281, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 78,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine 78: %v", err)
		}
		vs78EN := eng78.QueryVitalStatus("en")
		vs78RU := eng78.QueryVitalStatus("ru")
		foundEN, foundRU := false, false
		for _, d := range vs78EN.HealthDrivers {
			if d.DriverKey == "hp_aging" {
				foundEN = true
				if strings.Contains(d.Label, "(45+)") {
					t.Fatalf("QA-28: EN hp_aging label still contains stale (45+): %q", d.Label)
				}
			}
		}
		for _, d := range vs78RU.HealthDrivers {
			if d.DriverKey == "hp_aging" {
				foundRU = true
				if strings.Contains(d.Label, "(45+)") {
					t.Fatalf("QA-28: RU hp_aging label still contains stale (45+): %q", d.Label)
				}
			}
		}
		if !foundEN || !foundRU {
			t.Fatalf("QA-28: expected hp_aging driver at age 78 (foundEN=%v foundRU=%v)", foundEN, foundRU)
		}
	})

	t.Run("QA30_ZeroDecimalCurrenciesAndParentCareerSeniority", func(t *testing.T) {
		t.Parallel()
		if got := kernel.FormatMoneyForCurrency(1500055, "jpy", "¥"); got != "¥15,001" {
			t.Fatalf("QA-30 JPY formatting = %q, want ¥15,001", got)
		}
		if got := kernel.FormatMoneyForCurrency(76174084, "idr", "Rp"); got != "Rp761,741" {
			t.Fatalf("QA-30 IDR formatting = %q, want Rp761,741", got)
		}
		if got := kernel.FormatMoneyForCurrency(125000000, "krw", "₩"); got != "₩1,250,000" {
			t.Fatalf("QA-30 KRW formatting = %q, want ₩1,250,000", got)
		}
		if got := kernel.FormatMoneyForCurrency(25000000, "vnd", "₫"); got != "₫250,000" {
			t.Fatalf("QA-30 VND formatting = %q, want ₫250,000", got)
		}
		if got := kernel.FormatMoneyForCurrency(123456, "usd", "$"); got != "$1,234.56" {
			t.Fatalf("QA-30 USD formatting regression = %q, want $1,234.56", got)
		}
		if got := kernel.FormatMoneyForCurrency(123456, "cny", "CN¥"); got != "CN¥1,234.56" {
			t.Fatalf("QA-30 CNY formatting regression = %q, want CN¥1,234.56", got)
		}
		dtoJPY := wire.NewMoneyDTO(85939208555, "jpy", "¥")
		if strings.Contains(dtoJPY.Formatted, ".") {
			t.Fatalf("QA-30 MoneyDTO JPY formatted with decimals: %q", dtoJPY.Formatted)
		}

		// Older parents (starting age 35 -> parents age 59..73) must never spawn as junior_developer.
		for seed := uint64(400300); seed < 400340; seed++ {
			eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
				Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 35, FamilyWealthClass: "middle_class",
			})
			if err != nil {
				t.Fatalf("seed %d: %v", seed, err)
			}
			for _, edge := range eng.State.Graph.Outgoing(eng.State.ActiveActorID, kernel.RelParent) {
				pEnt := eng.State.Entities.Get(edge.To)
				if pEnt == nil {
					continue
				}
				ppc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, eng.Components, modern.CompPerson)
				car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](pEnt, eng.Components, modern.CompCareer)
				if hasCar && ppc.AgeYears >= 40 && car.CareerDefID == "junior_developer" {
					t.Fatalf("QA-30: seed %d spawned %dyo parent as junior_developer", seed, ppc.AgeYears)
				}
			}
		}
	})

	t.Run("QA38_Tick0ParentPropertyNormalizedForSnapshotParity", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40038, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 18, FamilyWealthClass: "affluent",
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		for _, pid := range eng.State.Entities.ByKind(kernel.KindProperty) {
			pEnt := eng.State.Entities.Get(pid)
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, eng.Components, modern.CompProperty)
			if !ok {
				continue
			}
			norm := prop
			modern.NormalizePropertyDefaults(&norm, 1.0)
			rawA, _ := json.Marshal(prop)
			rawB, _ := json.Marshal(norm)
			if string(rawA) != string(rawB) {
				t.Fatalf("QA-38: Tick-0 parent property not normalized!\nbefore=%s\nafter =%s", rawA, rawB)
			}
		}
	})

	t.Run("V2232_SimLODCityEnvHydrationAndLivelihoodNormalization", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40039, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "NOR", StartingAge: 20,
			TraditionalLivelihoodOverride: "sami",
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine NOR: %v", err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pc.TraditionalLivelihoodID != modern.LivelihoodSamiReindeer {
			t.Fatalf("V2232: expected normalized livelihood %q, got %q", modern.LivelihoodSamiReindeer, pc.TraditionalLivelihoodID)
		}

		// PromoteCountryToActive (KEN) & PromoteCityToActive (GBR London) must hydrate subnational & environmental profiles.
		_, err = eng.PromoteCountryToActive("KEN")
		if err != nil {
			t.Fatalf("PromoteCountryToActive KEN: %v", err)
		}
		foundKEN := false
		for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
			cEnt := eng.State.Entities.Get(cid)
			if cEnt == nil || !strings.Contains(cEnt.DefID, "ken_") {
				continue
			}
			ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity)
			if ok {
				foundKEN = true
				if ci.SettlementTier == "" || ci.PM25AnnualUgM3 <= 0 || ci.WASHSafeWaterPct <= 0 {
					t.Fatalf("V2232: promoted KEN city %s missing subnational/env profile: %+v", cEnt.DefID, ci)
				}
			}
		}
		if !foundKEN {
			t.Fatal("V2232: expected promoted KEN cities")
		}

		// PromoteCityToActive on an unpromoted city inside an already-active core country (USA San Francisco).
		_, sfCityID, err := eng.PromoteCityToActive("world:city:usa_san_francisco")
		if err != nil {
			t.Fatalf("PromoteCityToActive SF: %v", err)
		}
		sfEnt := eng.State.Entities.Get(sfCityID)
		sfComp, ok, _ := kernel.GetComponent[modern.CityComponent](sfEnt, eng.Components, modern.CompCity)
		if !ok || sfComp.SettlementTier == "" || sfComp.PM25AnnualUgM3 <= 0 || sfComp.WASHSafeWaterPct <= 0 {
			t.Fatalf("V2232: PromoteCityToActive SF missing subnational/env profile: %+v", sfComp)
		}
	})

	t.Run("PlanExecuteContractParity", func(t *testing.T) {
		t.Parallel()
		eng, err := sim.NewPlayableModernEngine(40040, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "USA", StartingAge: 26, StartingCashUSD: 5_000_000,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		// Every command whose Preview returns Valid==false must also return non-nil error on Apply
		// and leave Ledger conservation intact.
		cat := eng.WireCommandCatalogLocalized("en")
		if len(cat.Commands) < 150 {
			t.Fatalf("expected >=150 registered commands in catalog, got %d", len(cat.Commands))
		}
		for _, c := range cat.Commands {
			env := kernel.CommandEnvelope{Type: c.Type, Payload: []byte("{}")}
			prev := eng.Preview("en", env)
			if !prev.Valid {
				if _, aErr := eng.Apply(env); aErr == nil {
					t.Fatalf("Plan/Execute parity violation for %q: Preview(Valid=false, err=%q) succeeded on Apply", c.Type, prev.ErrorText)
				}
			}
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("PlanExecuteContractParity conservation failed: %v", err)
		}
	})
}

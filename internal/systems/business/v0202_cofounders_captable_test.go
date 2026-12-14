package business_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/business"
)

func TestV0202CapTableDividendsRedenominationAndInterrupts(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20202, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	capPool := ws.Entities.Add(kernel.Entity{ID: 4, Kind: kernel.KindPool, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 5_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 5_000_000_000, "init")

	ctry := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindCountry, Alive: true,
		BaseStats: map[kernel.StatID]float64{"modern:stat:gdp_growth": 0.03},
	})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.20, CapGainsTaxRate: 0.15,
		TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, MedianFormalWage: 500_000, RentIndex: 1.0, SectorBonuses: map[string]float64{"tech": 0.10},
	})

	owner := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:education": 85, "core:stat:reputation": 70, "core:stat:stress": 20},
	})
	ws.ActiveActorID = owner.ID
	_ = kernel.SetComponent(owner, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 34, BandwidthCap: 100})

	cofounder := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(cofounder, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 33})
	cofRel := ws.Graph.Add(kernel.Relation{From: owner.ID, To: cofounder.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 75, Tags: []string{"cofounder"}})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true, CreatedAt: 0})
	_ = ws.Ledger.Mint(0, biz.ID, "usd", 50_000_000, "seed")
	ws.Graph.Add(kernel.Relation{From: owner.ID, To: biz.ID, Kind: kernel.RelOwns})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{
		CityID:            city.ID,
		SectorID:          "tech",
		Currency:          "usd",
		Headcount:         10,
		PlayerOwned:       true,
		HasGM:             true,
		Productivity:      1.8,
		MarketingLever:    0.15,
		MarketShare:       0.30,
		LastValuation:     10_000_000,
		InvestorID:        capPool.ID,
		InvestorPrincipal: 2_000_000,
		FundingStage:      modern.FundingStageSeriesA,
		CapTable: []modern.EquityHolder{
			{HolderID: owner.ID, Role: modern.EquityRoleFounder, EquityBps: 6000, Active: true},
			{HolderID: cofounder.ID, Role: modern.EquityRoleCofounder, EquityBps: 2500, InvestedPrincipal: 500_000, VestStartTick: 0, VestCliffMonths: 12, VestTotalMonths: 48, Active: true},
			{HolderID: capPool.ID, Role: modern.EquityRoleVC, RoundStage: modern.FundingStageSeriesA, EquityBps: 1500, InvestedPrincipal: 2_000_000, BoardSeat: true, Active: true},
		},
		BoardPressure: 80, // triggers board_pressure interrupt on tick
	})

	bus := kernel.NewEventBus()
	sys := business.New(capPool.ID)
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Dividends split across owner, living co-founder, and VC pool + board pressure fires.
	ws.Clock.Tick = 14
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("business tick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}
	if ws.Ledger.Balance(cofounder.ID, "usd") <= 0 || ws.Ledger.Balance(owner.ID, "usd") <= 0 {
		t.Fatalf("expected CapTable dividend split to pay both owner (%d) and living co-founder (%d)",
			ws.Ledger.Balance(owner.ID, "usd"), ws.Ledger.Balance(cofounder.ID, "usd"))
	}
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != "biz_board_pressure" {
		t.Fatalf("expected biz_board_pressure interrupt, got %+v", ws.PendingInterrupts)
	}

	// 2. Strategic buyout offer fires when MarketShare >= 25%, profitable, no lockup & strong cofounder bond.
	ws.PendingInterrupts = nil
	fc, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
	fc.BoardPressure = 10
	fc.DistressStreak = 0
	fc.TrailingEBITDA = []kernel.Amount{1_000_000, 1_000_000, 1_000_000, 1_000_000, 1_000_000, 1_000_000}
	fc.CapTable[2].LockupUntil = 0
	fc.InvestorLockUntil = 0
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, fc)

	sawBuyout := false
	for tick := kernel.Tick(15); tick <= 60 && !sawBuyout; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == "biz_strategic_buyout_offer" {
			sawBuyout = true
			if ws.PendingInterrupts[0].Choices[0].ID != "decline" {
				t.Fatalf("expected free decline at Choices[0] for MC safety, got %+v", ws.PendingInterrupts[0].Choices)
			}
		}
	}
	if !sawBuyout {
		t.Fatal("expected deterministic biz_strategic_buyout_offer interrupt when MarketShare >= 25% & profitable")
	}

	// 3. Co-founder dispute fires under relationship strain (<50) and guarantees free Compromise at Choices[0].
	ws.PendingInterrupts = nil
	cofRel.Strength = 35
	fc, _, _ = kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
	fc.MarketShare = 0.10
	fc.MarketingLever = 0
	fc.CofounderDisputeCooldownUntil = 0
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, fc)
	sawDispute := false
	for tick := kernel.Tick(61); tick <= 130 && !sawDispute; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("dispute tick %d: %v", tick, err)
		}
		if len(ws.PendingInterrupts) > 0 && ws.PendingInterrupts[0].StoryletID == "biz_cofounder_dispute" {
			sawDispute = true
			if ws.PendingInterrupts[0].Choices[0].ID != "compromise" {
				t.Fatalf("expected free compromise at Choices[0] for MC safety, got %+v", ws.PendingInterrupts[0].Choices)
			}
		}
	}
	if !sawDispute {
		t.Fatal("expected deterministic biz_cofounder_dispute interrupt under co-founder relation tension")
	}

	// 4. Redenomination rescales InvestorPrincipal, LastValuation, and CapTable principals cleanly.
	bus.Emit(kernel.Event{Type: modern.EventCurrencyRedenominated, Payload: modern.CurrencyRedenominatedPayload{Currency: "usd", Factor: 1000}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("drain redenom: %v", err)
	}
	fcRed, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
	if fcRed.LastValuation != 10_000 || fcRed.InvestorPrincipal != 2_000 || fcRed.CapTable[1].InvestedPrincipal != 500 || fcRed.CapTable[2].InvestedPrincipal != 2_000 {
		t.Fatalf("unexpected post-redenom CapTable/InvestorPrincipal values: %+v", fcRed)
	}
}

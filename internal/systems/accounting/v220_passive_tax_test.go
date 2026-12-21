package accounting_test

import (
	"fmt"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/accounting"
)

func TestV220PassiveIncomeTaxWithholdingAndLPDistributions(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(19, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:capital_markets", Alive: true})
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 50_000_000_000, "init")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000_000, "init")
	_ = ws.Ledger.Mint(0, capPool.ID, "usd", 50_000_000_000, "init")

	cEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.05,
		"modern:stat:gdp_growth":  0.03,
	}})
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3:            "USA",
		Currency:        "usd",
		TreasuryID:      tr.ID,
		HouseholdPoolID: hh.ID,
		IncomeTaxRate:   0.25,
		CapGainsTaxRate: 0.20,
		MedianWageLocal: 500_000,
	})
	cityEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityEnt, reg, modern.CompCity, modern.CityComponent{CountryID: cEnt.ID, MedianFormalWage: 500_000})

	angels := make([]modern.AngelInvestment, 0, 16)
	for i := range 16 {
		angels = append(angels, modern.AngelInvestment{
			ID:            fmt.Sprintf("ang_%d", i),
			DealNameEN:    fmt.Sprintf("Deal %d", i),
			DealNameRU:    fmt.Sprintf("Deal %d", i),
			SectorID:      "tech",
			Currency:      "usd",
			InvestedLocal: 5_000_000,
			EntryTick:     kernel.Tick(i),
			MaturityTick:  kernel.Tick(i + 4),
			TechWaveBonus: 0.4,
			InvestorEdge:  0.8,
			Status:        modern.PrivateWealthStatusActive,
		})
	}

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 100_000_000, "actor_seed")
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID:    cEnt.ID,
		ResidenceCityID:       cityEnt.ID,
		TaxResidencyCountryID: cEnt.ID,
		OffshoreJurisdiction:  "CHE",
		OffshoreBalanceUSD:    500_000_000,
		AngelInvestments:      angels,
		LPFundCommitments: []modern.LPFundCommitment{
			{
				ID:              "lp_vc_1",
				FundNameEN:      "Horizon VC",
				FundNameRU:      "Horizon VC",
				Strategy:        "vc_growth",
				Currency:        "usd",
				CommittedLocal:  20_000_000,
				CalledLocal:     10_000_000,
				CurrentNAVLocal: 12_000_000,
				EntryTick:       0,
				MaturityTick:    36,
				NextCallTick:    6,
				RemainingCalls:  1,
				Status:          modern.PrivateWealthStatusActive,
			},
			{
				ID:              "lp_pe_1",
				FundNameKey:     "modern.lp.pe_buyout",
				Strategy:        "pe_buyout",
				Currency:        "usd",
				CommittedLocal:  10_000_000,
				CalledLocal:     10_000_000,
				CurrentNAVLocal: 12_000_000,
				EntryTick:       0,
				MaturityTick:    60,
				Status:          modern.PrivateWealthStatusActive,
			},
		},
	})

	// Second broke actor exercising LP capital call shortfall dilution path.
	broke := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(broke, reg, modern.CompPerson, modern.PersonComponent{
		ResidenceCountryID:    cEnt.ID,
		ResidenceCityID:       cityEnt.ID,
		TaxResidencyCountryID: cEnt.ID,
		LPFundCommitments: []modern.LPFundCommitment{
			{
				ID:              "lp_short",
				FundNameEN:      "Shortfall VC",
				Strategy:        "vc_growth",
				Currency:        "usd",
				CommittedLocal:  20_000_000,
				CalledLocal:     5_000_000,
				CurrentNAVLocal: 5_000_000,
				EntryTick:       0,
				MaturityTick:    72,
				NextCallTick:    3,
				RemainingCalls:  1,
				Status:          modern.PrivateWealthStatusActive,
			},
		},
	})

	// Fixed deposit maturing at tick 12 to exercise CD interest withholding.
	cdEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(cdEnt, reg, modern.CompDeposit, modern.DepositComponent{
		CountryID:    cEnt.ID,
		Currency:     "usd",
		Principal:    1_000_000,
		AnnualRate:   0.06,
		TenorMonths:  12,
		IssuedTick:   0,
		MaturityTick: 12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: cdEnt.ID, Kind: kernel.RelOwns})

	// Bond holding to exercise bond coupon tax withholding.
	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: cEnt.ID,
		Currency:  "usd",
		Principal: 2_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})

	sys := accounting.New()
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}
	for range 65 {
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("accounting tick %d: %v", ws.Clock.Tick, err)
		}
		ws.Clock.Tick++
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation failed: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") <= 0 {
		t.Fatalf("expected positive cash after coupons/CD/offshore/angel/LP ticks, got %d", ws.Ledger.Balance(actor.ID, "usd"))
	}
}

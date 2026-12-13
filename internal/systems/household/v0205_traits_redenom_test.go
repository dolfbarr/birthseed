package household_test

import (
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/household"
)

func TestV0205PermanentEarnedTraitsAndRedenomination(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20502, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cty := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true, BaseStats: map[kernel.StatID]float64{
		"modern:stat:policy_rate": 0.03, "modern:stat:inflation": 0.02, "modern:stat:unemployment": 0.05,
	}})
	_ = kernel.SetComponent(cty, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, HouseholdPoolID: hh.ID, CPIIndex: 1.0,
	})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: cty.ID, MedianFormalWage: 400_000, RentIndex: 1.0,
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{
		"core:stat:health": 80, "core:stat:stress": 20, "core:stat:education": 70, "core:stat:reputation": 40,
	}})
	ws.ActiveActorID = actor.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 35, ResidenceCountryID: cty.ID, ResidenceCityID: city.ID,
		EarnedTraits:             []string{modern.EarnedPhilanthropist, modern.EarnedResilient, "global_operator"},
		YTDCharitableGivingLocal: 5_000_000,
		Foundation: &modern.PrivateFoundationAccount{
			ID: "f1", EscrowEntityID: 0, Focus: modern.FoundationFocusArts, Currency: "usd",
			InitialCorpus: 10_000_000, TotalGrantsPaid: 500_000,
		},
		AngelInvestments: []modern.AngelInvestment{
			{ID: "a1", Currency: "usd", InvestedLocal: 2_000_000, ExitPayoutLocal: 6_000_000, Status: modern.PrivateWealthStatusExited},
		},
		LPFundCommitments: []modern.LPFundCommitment{
			{ID: "l1", Currency: "usd", CommittedLocal: 10_000_000, CalledLocal: 5_000_000, DistributedLocal: 2_000_000, CurrentNAVLocal: 4_000_000, Status: modern.PrivateWealthStatusActive},
		},
	})
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 50_000_000, "seed")
	_ = ws.Ledger.Mint(0, tr.ID, "usd", 50_000_000, "seed")
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 50_000_000, "seed")

	bus := kernel.NewEventBus()
	sys := household.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// Step through a birthday tick (tick 12 % 12 == 0) and confirm permanent traits survive updateEarnedTraits.
	ws.Clock.Tick = 12
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Tick(12): %v", err)
	}
	pcAfterBday, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	for _, want := range []string{modern.EarnedPhilanthropist, modern.EarnedResilient, "global_operator"} {
		if !slices.Contains(pcAfterBday.EarnedTraits, want) {
			t.Fatalf("permanent earned trait %q wiped across birthday tick! got %v", want, pcAfterBday.EarnedTraits)
		}
	}

	// Emit currency redenomination (1000:1) and verify wealth_v0205 fields rescale proportionally.
	bus.Emit(kernel.Event{
		Type: modern.EventCurrencyRedenominated,
		Tick: 13,
		Seq:  ws.NextEventSeq(),
		Payload: modern.CurrencyRedenominatedPayload{
			Currency: "usd",
			Factor:   1000,
		},
	})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain redenom: %v", err)
	}
	pcRedenom, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcRedenom.YTDCharitableGivingLocal != 5_000 || pcRedenom.Foundation.InitialCorpus != 10_000 ||
		pcRedenom.AngelInvestments[0].InvestedLocal != 2_000 || pcRedenom.LPFundCommitments[0].CommittedLocal != 10_000 {
		t.Fatalf("unexpected redenom rescaling: ytd=%d found=%+v angel=%+v lp=%+v",
			pcRedenom.YTDCharitableGivingLocal, pcRedenom.Foundation, pcRedenom.AngelInvestments[0], pcRedenom.LPFundCommitments[0])
	}
}

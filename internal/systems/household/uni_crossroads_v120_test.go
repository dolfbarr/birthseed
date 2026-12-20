package household_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func TestV120UniCrossroadsMonotonicClassStratification(t *testing.T) {
	t.Parallel()

	countTriggers := func(class string, age int) int {
		hits := 0
		for seed := uint64(1); seed <= 250; seed++ {
			ws := kernel.NewWorldState(seed*7919, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)
			reg := kernel.NewComponentRegistry()
			_ = modern.RegisterAll(reg)
			actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
			ws.ActiveActorID = actor.ID
			pc := modern.PersonComponent{
				AgeYears:          age,
				FamilyWealthClass: class,
			}
			city := modern.CityComponent{MedianFormalWage: 400_000}
			cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", TertiaryEnrollRate: 0.65}
			ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
			fired := false
			for tick := kernel.Tick(6); tick <= 17; tick++ {
				ws.Clock.Tick = tick
				if household.CheckUniCrossroads(ctx, actor, &pc, city, cc) {
					fired = true
					break
				}
			}
			if fired {
				hits++
			}
		}
		return hits
	}

	aff := countTriggers(modern.FamilyClassAffluent, 18)
	mid := countTriggers(modern.FamilyClassMiddleClass, 18)
	wrk := countTriggers(modern.FamilyClassWorkingClass, 18)
	pov := countTriggers(modern.FamilyClassExtremePoverty, 18)
	if aff <= mid || mid <= wrk || wrk <= pov || pov <= 0 {
		t.Fatalf("expected strictly monotonic class-stratified youth university prompts (Aff > Mid > Wrk > Pov > 0), got Aff=%d Mid=%d Wrk=%d Pov=%d", aff, mid, wrk, pov)
	}

	adultHits := countTriggers(modern.FamilyClassWorkingClass, 27)
	if adultHits == 0 || adultHits >= wrk {
		t.Fatalf("expected non-zero lower-frequency adult second-chance prompts (0 < %d < %d)", adultHits, wrk)
	}

	// Enrolled or degree-holding actors must NOT trigger crossroads prompts.
	ws := kernel.NewWorldState(99, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: kernel.NewEventBus()}
	pcEnr := modern.PersonComponent{AgeYears: 19, FamilyWealthClass: modern.FamilyClassUltraWealthy, EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 36}
	if household.CheckUniCrossroads(ctx, actor, &pcEnr, modern.CityComponent{}, modern.CountryComponent{ISO3: "USA"}) {
		t.Fatal("expected enrolled student skipped by CheckUniCrossroads")
	}
	pcGrad := modern.PersonComponent{AgeYears: 24, FamilyWealthClass: modern.FamilyClassUltraWealthy, Degrees: []string{modern.DegreeBachelors}}
	if household.CheckUniCrossroads(ctx, actor, &pcGrad, modern.CityComponent{}, modern.CountryComponent{ISO3: "USA"}) {
		t.Fatal("expected BA graduate skipped by CheckUniCrossroads")
	}
}

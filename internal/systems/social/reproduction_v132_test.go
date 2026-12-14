package social_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV0132PlannedTTCConceptionScreeningComplicationsAndLeave(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, spouseID, _, _ := setupSocialConflictFixture(t, 91321)
	actor := ws.Entities.Get(actorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.AgeYears = 36
	apc.BiologicalSex = modern.BioSexFemale
	apc.GenderIdentity = modern.GenderWoman
	apc.TryingToConceive = true
	apc.PrenatalPrepTier = modern.PrenatalPrepComprehensive
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)
	_ = kernel.SetComponent(actor, reg, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 500_000})
	_ = ws.Ledger.Mint(0, actorID, "usd", 5_000_000, "init")

	spouse := ws.Entities.Get(spouseID)
	spc, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, reg, modern.CompPerson)
	spc.AgeYears = 37
	spc.BiologicalSex = modern.BioSexMale
	spc.GenderIdentity = modern.GenderMan
	spc.TryingToConceive = true
	_ = kernel.SetComponent(spouse, reg, modern.CompPerson, spc)
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: spouseID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85,
		Tags: []string{modern.StageMarried},
	})

	bus := kernel.NewEventBus()
	foundRelief := false
	bus.Subscribe(modern.EventReliefShock, func(_ *kernel.TickContext, ev kernel.Event) error {
		if p, ok := ev.Payload.(modern.ReliefShockPayload); ok && p.Key == "child_birth" {
			foundRelief = true
		}
		return nil
	})
	var conceivedTick kernel.Tick
	for tick := kernel.Tick(1); tick <= 48; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("ttc tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if cur.PregnancyMonthsLeft > 0 {
			conceivedTick = tick
			if cur.PregnancyOrigin != modern.PregnancyOriginNatural || cur.TryingToConceive {
				t.Fatalf("expected PregnancyOriginNatural & cleared TTC on conception, got %+v", cur)
			}
			curSpouse, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, reg, modern.CompPerson)
			if curSpouse.TryingToConceive {
				t.Fatalf("expected spouse TTC cleared upon conception")
			}
			break
		}
	}
	if conceivedTick == 0 {
		t.Fatal("expected planned TTC conception within 48 ticks for age 36 couple")
	}

	foundScreening := false
	foundLeave := false
	delivered := false
	for tick := conceivedTick + 1; tick <= conceivedTick+12; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("gestation tick %d: %v", tick, err)
		}
		_ = bus.Drain(ctx)
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletPrenatalScreening35 {
				foundScreening = true
			}
			if intr.StoryletID == modern.StoryletBirthParentalLeave {
				foundLeave = true
			}
		}
		cur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if cur.PregnancyMonthsLeft == 0 {
			delivered = true
			break
		}
	}
	if !foundScreening {
		t.Fatal("expected StoryletPrenatalScreening35 at Month 5 for age 36 mother")
	}
	if !delivered {
		t.Fatal("expected natural pregnancy delivery within 9 months")
	}
	if !foundLeave {
		t.Fatal("expected StoryletBirthParentalLeave interrupt on employed delivery")
	}

	afterPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if afterPC.PrenatalPrepTier != "" || afterPC.PregnancyOrigin != "" || afterPC.PrenatalScreened {
		t.Fatalf("expected prenatal & pregnancy metadata cleared on delivery, got %+v", afterPC)
	}
	foundNewbornTrauma := false
	for _, tr := range afterPC.ActiveTraumas {
		if tr.Kind == "newborn" {
			foundNewbornTrauma = true
			if tr.InitialLoad >= 4.5 {
				t.Fatalf("expected comprehensive prenatal attenuation (<4.5), got %.2f", tr.InitialLoad)
			}
		}
	}
	if !foundNewbornTrauma {
		t.Fatal("expected newborn StressTrauma attached after delivery")
	}
	if !foundRelief {
		t.Fatal("expected EventReliefShock child_birth emitted on delivery")
	}
}

func TestV0132FamilyBuildingQueuesIVFSurrogacyAndAdoption(t *testing.T) {
	t.Parallel()

	// 1. IVF fail -> IVF success on partner -> TryingToConceive cleared.
	var sawIVFFail, sawIVFSuccess bool
	for seed := uint64(1); seed <= 40 && (!sawIVFFail || !sawIVFSuccess); seed++ {
		ws, reg, sys, actorID, partnerID, _, _ := setupSocialConflictFixture(t, 92000+seed)
		actor := ws.Entities.Get(actorID)
		apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		apc.AgeYears = 31
		apc.BiologicalSex = modern.BioSexMale
		apc.TryingToConceive = true
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

		partner := ws.Entities.Get(partnerID)
		ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partner, reg, modern.CompPerson)
		ppc.AgeYears = 31
		ppc.BiologicalSex = modern.BioSexFemale
		ppc.TryingToConceive = true
		_ = kernel.SetComponent(partner, reg, modern.CompPerson, ppc)

		_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
			ActiveIVF: &modern.IVFCycleState{
				MonthsLeft: 1, TotalMonths: 3, PartnerID: partnerID, EggAgeYears: 31, Currency: "usd",
			},
		})
		ws.Clock.Tick = 2
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("ivf tick: %v", err)
		}
		socAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, reg, modern.CompSocial)
		if socAfter.ActiveIVF != nil {
			t.Fatal("expected ActiveIVF cleared when MonthsLeft reaches 0")
		}
		pAfter, _, _ := kernel.GetComponent[modern.PersonComponent](partner, reg, modern.CompPerson)
		aAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if pAfter.PregnancyOrigin == modern.PregnancyOriginIVF && pAfter.PregnancyMonthsLeft == 9 {
			if aAfter.TryingToConceive {
				t.Fatal("expected male actor TTC cleared on partner IVF success")
			}
			sawIVFSuccess = true
		} else if socAfter.IVFCyclesAttempted == 1 {
			sawIVFFail = true
		}
	}
	if !sawIVFFail || !sawIVFSuccess {
		t.Fatalf("expected both IVF fail (%v) and success (%v) across deterministic seeds", sawIVFFail, sawIVFSuccess)
	}

	// 2. Surrogacy retry branch + completion with extraterritorial fine.
	var retrySeed uint64
	for seed := uint64(1); seed <= 80; seed++ {
		if kernel.SplitRNG(93000+seed, "surr_complete_v132", 4, 1).Float64() >= 0.85 {
			retrySeed = seed
			break
		}
	}
	wsS, regS, sysS, sActorID, sPartnerID, _, _ := setupSocialConflictFixture(t, 93000+retrySeed)
	sActor := wsS.Entities.Get(sActorID)
	_ = kernel.SetComponent(sActor, regS, modern.CompCareer, modern.CareerComponent{EmployerID: 99, MonthlySalary: 500_000})
	_ = wsS.Ledger.Mint(0, sActorID, "usd", 2_000_000, "surr_cash")
	_ = kernel.SetComponent(sActor, regS, modern.CompSocial, modern.SocialProfileComponent{
		ActiveSurrogacy: &modern.SurrogacyState{
			MonthsLeft: 1, TotalMonths: 15, PartnerID: sPartnerID, ExtraterritorialRisk: true, Currency: "usd",
		},
	})
	sBus := kernel.NewEventBus()
	wsS.Clock.Tick = 1
	if err := sysS.Tick(&kernel.TickContext{State: wsS, Bus: sBus, Components: regS}); err != nil {
		t.Fatalf("surrogacy retry tick: %v", err)
	}
	socS1, _, _ := kernel.GetComponent[modern.SocialProfileComponent](sActor, regS, modern.CompSocial)
	// Trigger completion by stepping MonthsLeft down after forcing completion/retry check.
	if socS1.ActiveSurrogacy != nil && socS1.ActiveSurrogacy.RetryCount == 1 {
		for tick := kernel.Tick(2); tick <= 6; tick++ {
			wsS.Clock.Tick = tick
			wsS.PendingInterrupts = nil
			if err := sysS.Tick(&kernel.TickContext{State: wsS, Bus: sBus, Components: regS}); err != nil {
				t.Fatalf("surrogacy finish tick %d: %v", tick, err)
			}
		}
	}
	socSFin, _, _ := kernel.GetComponent[modern.SocialProfileComponent](sActor, regS, modern.CompSocial)
	if socSFin.ActiveSurrogacy != nil {
		t.Fatalf("expected ActiveSurrogacy finished after retry countdown, got %+v", socSFin.ActiveSurrogacy)
	}
	if len(wsS.Graph.Outgoing(sActorID, kernel.RelChild)) != 1 {
		t.Fatalf("expected 1 surrogacy child spawned, got %d", len(wsS.Graph.Outgoing(sActorID, kernel.RelChild)))
	}
	if wsS.Ledger.Balance(sActorID, "usd") >= 2_000_000 {
		t.Fatal("expected extraterritorial surrogacy fine deducted from actor balance")
	}
	if err := wsS.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error after surrogacy fine: %v", err)
	}

	// 3. Adoption Month-2 fail (70% refund) + pass -> match interrupt.
	var sawAdoptFail, sawAdoptPass bool
	for seed := uint64(1); seed <= 60 && (!sawAdoptFail || !sawAdoptPass); seed++ {
		wsA, regA, sysA, aID, _, _, _ := setupSocialConflictFixture(t, 94000+seed)
		aEnt := wsA.Entities.Get(aID)
		aEnt.BaseStats["core:stat:stress"] = 85
		apcA, _, _ := kernel.GetComponent[modern.PersonComponent](aEnt, regA, modern.CompPerson)
		apcA.LegalStatus = modern.LegalStatusIndicted
		_ = kernel.SetComponent(aEnt, regA, modern.CompPerson, apcA)
		_ = kernel.SetComponent(aEnt, regA, modern.CompSocial, modern.SocialProfileComponent{
			ActiveAdoption: &modern.AdoptionState{
				Bracket: modern.AdoptBracketInfant, MonthsLeft: 2, TotalMonths: 3, CostPaid: 100_000, Currency: "usd",
			},
		})
		if sawAdoptFail && !sawAdoptPass {
			// Improve pass odds for remaining branch.
			aEnt.BaseStats["core:stat:stress"] = 5
			aEnt.BaseStats["core:stat:reputation"] = 80
			apcA.LegalStatus = modern.LegalStatusClean
			_ = kernel.SetComponent(aEnt, regA, modern.CompPerson, apcA)
		}
		wsA.Clock.Tick = 1
		if err := sysA.Tick(&kernel.TickContext{State: wsA, Bus: kernel.NewEventBus(), Components: regA}); err != nil {
			t.Fatalf("adopt tick 1: %v", err)
		}
		socA, _, _ := kernel.GetComponent[modern.SocialProfileComponent](aEnt, regA, modern.CompSocial)
		if socA.ActiveAdoption == nil {
			if wsA.Ledger.Balance(aID, "usd") != 70_000 {
				t.Fatalf("expected 70%% adoption refund (70_000), got %d", wsA.Ledger.Balance(aID, "usd"))
			}
			sawAdoptFail = true
		} else if socA.ActiveAdoption.HomeStudyPassed {
			wsA.Clock.Tick = 2
			wsA.PendingInterrupts = nil
			_ = sysA.Tick(&kernel.TickContext{State: wsA, Bus: kernel.NewEventBus(), Components: regA})
			if slices.ContainsFunc(wsA.PendingInterrupts, func(i kernel.PendingInterrupt) bool {
				return i.StoryletID == modern.StoryletFamilyAdoptionMatch
			}) {
				sawAdoptPass = true
			}
		}
	}
	if !sawAdoptFail || !sawAdoptPass {
		t.Fatalf("expected both adoption home study fail (%v) and match interrupt (%v)", sawAdoptFail, sawAdoptPass)
	}
}

func TestV0132DeliveryComplicationAndPartnerGestation(t *testing.T) {
	t.Parallel()

	var compSeed uint64
	for seed := uint64(1); seed <= 80; seed++ {
		if kernel.SplitRNG(95000+seed, "delivery_complication_v132", 4, 1).Float64() < modern.DeliveryComplicationProb(42, true, modern.PrenatalPrepNone) {
			compSeed = seed
			break
		}
	}
	ws, reg, sys, actorID, partnerID, _, _ := setupSocialConflictFixture(t, 95000+compSeed)
	actor := ws.Entities.Get(actorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.BiologicalSex = modern.BioSexMale
	apc.GenderIdentity = modern.GenderMan
	apc.PrenatalPrepTier = modern.PrenatalPrepNone
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)
	_ = ws.Ledger.Mint(0, actorID, "usd", 5_000_000, "cash")

	// Partner (entity ID likely 5 or 4) holds twin gestation at 1 month remaining -> delivers to actor too!
	partner := ws.Entities.Get(partnerID)
	partner.BaseStats["core:stat:health"] = 90
	partner.BaseStats["core:stat:stress"] = 10
	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partner, reg, modern.CompPerson)
	ppc.AgeYears = 42
	ppc.BiologicalSex = modern.BioSexFemale
	ppc.GenderIdentity = modern.GenderWoman
	ppc.PregnancyMonthsLeft = 1
	ppc.PregnancyPartnerID = actorID
	ppc.PregnancyFetusCount = 2
	ppc.PregnancyConfirmed = true
	ppc.PrenatalPrepTier = modern.PrenatalPrepNone
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, ppc)

	// Align tick so complication roll evaluates on partner.ID.
	delivTick := kernel.Tick(1)
	for tick := kernel.Tick(1); tick <= 80; tick++ {
		if kernel.SplitRNG(95000+compSeed, "delivery_complication_v132", partner.ID, tick).Float64() <
			modern.DeliveryComplicationProb(42, true, modern.PrenatalPrepNone) {
			delivTick = tick
			break
		}
	}
	ws.Clock.Tick = delivTick
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("partner complication delivery tick: %v", err)
	}
	if partner.BaseStats["core:stat:health"] != 82 || partner.BaseStats["core:stat:stress"] != 20 {
		t.Fatalf("expected complication penalty (-8 health, +10 stress), got health=%.1f stress=%.1f",
			partner.BaseStats["core:stat:health"], partner.BaseStats["core:stat:stress"])
	}
	actorAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if !slices.ContainsFunc(actorAfter.ActiveTraumas, func(tr modern.StressTrauma) bool {
		return tr.Kind == "newborn" && tr.InitialLoad == 6.0
	}) {
		t.Fatalf("expected unattenuated 6.0 newborn trauma persisted on male actor, got %+v", actorAfter.ActiveTraumas)
	}
	if len(ws.Graph.Outgoing(actorID, kernel.RelChild)) != 2 {
		t.Fatalf("expected 2 newborn children linked to actor, got %d", len(ws.Graph.Outgoing(actorID, kernel.RelChild)))
	}
}

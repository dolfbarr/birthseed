package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
	"birthseed/internal/systems/social"
)

func TestSocialV0212AutonomousNPCLifeCapsAndKinWiring(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	mktPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 1_000_000_000, "init")

	co := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(co, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	cityA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityA, reg, modern.CompCity, modern.CityComponent{
		CountryID: co.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
	})
	cityB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityB, reg, modern.CompCity, modern.CityComponent{
		CountryID: co.ID, MedianFormalWage: 540_000, CostOfLivingMult: 1.1, MonthlyDepthUSD: 10_000_000,
	})
	firmA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmA, reg, modern.CompFirm, modern.FirmComponent{CityID: cityA.ID, SectorID: "tech"})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 80}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Jordan Hayes", FullNameRU: "Джордан Хейс", BirthTick: -32 * 12, AgeYears: 32,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCityID: cityA.ID, ResidenceCountryID: co.ID, CitizenshipCountryID: co.ID,
		BandwidthCap: 100,
	})
	ws.ActiveActorID = actor.ID

	// Create 6 unmarried sibling/peer kin NPCs in age range 24..34 with ample cash to test marriage, birth, promotion, reloc & bond cap.
	for i := 0; i < 6; i++ {
		ident := statsdb.GenerateIdentityForSex(kernel.SplitRNG(ws.Seed, "seed_sib", kernel.EntityID(i+1), 0), "USA", modern.BioSexFemale)
		npc := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(ident.FullNameEN), "ru": kernel.StrParam(ident.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 75, "core:stat:stress": 20},
		})
		_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
			FullNameEN: ident.FullNameEN, FullNameRU: ident.FullNameRU,
			BirthTick: -kernel.Tick((24 + i*2) * 12), AgeYears: 24 + i*2,
			BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCityID: cityA.ID, ResidenceCountryID: co.ID, CitizenshipCountryID: co.ID,
			IsPeer: true, Traits: []string{"ambitious"}, BandwidthCap: 100,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: npc.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 75})
		_ = ws.Ledger.Transfer(0, hh.ID, npc.ID, "usd", 25_000_000, "test:npc_seed", true)
	}

	sys := social.New(mktPool.ID)
	bus := kernel.NewEventBus()

	marriedChron, bornChron := false, false
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
			if pid == ws.ActiveActorID {
				continue
			}
			ent := ws.Entities.Get(pid)
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson); ok && ws.Clock.Tick%12 == 0 {
				pc.AgeYears++
				_ = kernel.SetComponent(ent, reg, modern.CompPerson, pc)
			}
		}
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("social tick %d failed: %v", q, err)
		}
		for _, ch := range ws.Chronicle {
			if ch.Text.Key == "modern.chron.npc_married" {
				marriedChron = true
			}
			if ch.Text.Key == "modern.chron.npc_child_born" {
				bornChron = true
			}
		}
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC broken: %v", err)
	}
	if !marriedChron || !bornChron {
		t.Fatalf("expected autonomous NPC marriage & child chronicles across 10 years, married=%v born=%v", marriedChron, bornChron)
	}

	living := 0
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if p := ws.Entities.Get(pid); p != nil && p.Alive {
			living++
		}
	}
	if living > modern.MaxAutonomousLivingPersons {
		t.Fatalf("autonomous living person cap exceeded: %d > %d", living, modern.MaxAutonomousLivingPersons)
	}

	// Verify bond spawning cap per NPC.
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		bonds := 0
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
			if it := ws.Entities.Get(e.To); it != nil && it.Kind == kernel.KindItem {
				if _, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](it, reg, modern.CompBond); okB {
					bonds++
				}
			}
		}
		if bonds > modern.MaxAutonomousNPCBonds {
			t.Fatalf("NPC %d exceeded bond cap: %d > %d", pid, bonds, modern.MaxAutonomousNPCBonds)
		}
	}
}

func TestSocialV0212ActiveParentsStayLocalAndDeferPensionRetirement(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(21299, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	mktPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 1_000_000_000, "init")

	co := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(co, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, LifeExpectancy: 80, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	cityA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityA, reg, modern.CompCity, modern.CityComponent{
		CountryID: co.ID, MedianFormalWage: 500_000, CostOfLivingMult: 1.0, MonthlyDepthUSD: 10_000_000,
	})
	cityB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(cityB, reg, modern.CompCity, modern.CityComponent{
		CountryID: co.ID, MedianFormalWage: 540_000, CostOfLivingMult: 1.1, MonthlyDepthUSD: 10_000_000,
	})
	firmA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmA, reg, modern.CompFirm, modern.FirmComponent{CityID: cityA.ID, SectorID: "tech"})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 94}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Riley Morgan", FullNameRU: "Райли Морган", BirthTick: -6 * 12, AgeYears: 6,
		ResidenceCityID: cityA.ID, ResidenceCountryID: co.ID, CitizenshipCountryID: co.ID, BandwidthCap: 100,
	})
	ws.ActiveActorID = actor.ID

	addFam := func(name string, age int, sex, gender, relKind string) *kernel.Entity {
		ent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 70}})
		_ = kernel.SetComponent(ent, reg, modern.CompPerson, modern.PersonComponent{
			FullNameEN: name, FullNameRU: name, BirthTick: -kernel.Tick(age * 12), AgeYears: age,
			BiologicalSex: sex, GenderIdentity: gender,
			ResidenceCityID: cityA.ID, ResidenceCountryID: co.ID, CitizenshipCountryID: co.ID, BandwidthCap: 100,
		})
		_ = kernel.SetComponent(ent, reg, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmA.ID, EmployerCityID: cityA.ID, EmployerCountryID: co.ID, Currency: "usd", MonthlySalary: 450_000, Rung: 1,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: ent.ID, Kind: relKind, Strength: 85})
		return ent
	}

	mother := addFam("Elena Morgan", 32, modern.BioSexFemale, modern.GenderWoman, kernel.RelParent)
	father := addFam("David Morgan", 34, modern.BioSexMale, modern.GenderMan, kernel.RelParent)
	spRel := kernel.Relation{From: mother.ID, To: father.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85}
	modern.SetRelationStage(&spRel, modern.StageMarried, 0)
	ws.Graph.Add(spRel)
	ws.Graph.Add(kernel.Relation{From: mother.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: father.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 82})

	oldParent := addFam("Arthur Morgan", 65, modern.BioSexMale, modern.GenderMan, kernel.RelParent)
	oldAunt := addFam("Clara Morgan", 65, modern.BioSexFemale, modern.GenderWoman, kernel.RelAuntUncle)

	sys := social.New(mktPool.ID)
	bus := kernel.NewEventBus()
	for q := 1; q <= 40; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: bus, Components: reg}); err != nil {
			t.Fatalf("quarter %d tick failed: %v", q, err)
		}
		for _, pid := range []kernel.EntityID{mother.ID, father.ID} {
			pPC, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(pid), reg, modern.CompPerson)
			if pPC.ResidenceCityID != cityA.ID {
				t.Fatalf("active parent %d relocated from home city %d to %d at tick %d", pid, cityA.ID, pPC.ResidenceCityID, ws.Clock.Tick)
			}
			pCar, _, _ := kernel.GetComponent[modern.CareerComponent](ws.Entities.Get(pid), reg, modern.CompCareer)
			if pCar.EmployerID == 0 {
				t.Fatalf("active parent %d lost employment at tick %d", pid, ws.Clock.Tick)
			}
		}
		oldParPC, _, _ := kernel.GetComponent[modern.PersonComponent](oldParent, reg, modern.CompPerson)
		if oldParPC.Retired {
			t.Fatalf("social tick must defer Age-65 retirement on RelParent %d so household ProcessParentalRetirement awards pension", oldParent.ID)
		}
	}

	auntPC, _, _ := kernel.GetComponent[modern.PersonComponent](oldAunt, reg, modern.CompPerson)
	if !auntPC.Retired {
		t.Fatalf("expected non-parent Age-65 RelAuntUncle %d to retire under autonomous NPC policy", oldAunt.ID)
	}
}

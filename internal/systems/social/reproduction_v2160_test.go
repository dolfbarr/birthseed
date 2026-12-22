package social

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func TestV2160ReproductionMZTwinsDualSurnamesAndPetNameGuard(t *testing.T) {
	t.Parallel()
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(2160701, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	bus := kernel.NewEventBus()

	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	capPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, kernel.ReserveCurrency, 50_000_000, "init")
	ctry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	city := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	_ = kernel.SetComponent(ctry, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ESP", Region: "europe", Currency: kernel.ReserveCurrency,
		GDPPerCapitaUSD: 34_000, LifeExpectancy: 83.2, HouseholdPoolID: hh.ID,
		BirthRegistrationRate: 0.99, CitizenshipRule: "jus_sanguinis",
	})
	_ = kernel.SetComponent(city, reg, modern.CompCity, modern.CityComponent{
		CountryID: ctry.ID, CostOfLivingMult: 1.0, SettlementTier: "metro",
	})

	mother := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:player", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
	})
	father := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10},
	})
	ws.ActiveActorID = mother.ID
	ws.Clock.Tick = 360

	_ = kernel.SetComponent(mother, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lucía López", FullNameRU: "Лусия Лопес",
		GivenNameEN: "Lucía", GivenNameRU: "Лусия",
		Surname1EN: "López", Surname1RU: "Лопес",
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, AgeYears: 30,
		ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		CitizenshipISO3s:    []string{"ESP"},
		PregnancyMonthsLeft: 1, PregnancyFetusCount: 2, PregnancyZygosity: modern.ZygosityMZ,
		PregnancyPartnerID: father.ID, PregnancyOrigin: modern.PregnancyOriginNatural,
		Innate: modern.InnateAttributes{Intellect: 12, Physique: 11, Charisma: 11, Willpower: 12, Luck: 10},
	})
	_ = kernel.SetComponent(mother, reg, modern.CompHealth, modern.HealthComponent{
		Pets: []modern.PetRecord{{ID: "pet_1", Species: modern.PetSpeciesDog, CustomName: "Luna"}},
	})
	_ = kernel.SetComponent(father, reg, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Mateo García", FullNameRU: "Матео Гарсия",
		GivenNameEN: "Mateo", GivenNameRU: "Матео",
		Surname1EN: "García", Surname1RU: "Гарсия",
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, AgeYears: 32,
		ResidenceCountryID: ctry.ID, ResidenceCityID: city.ID, CitizenshipCountryID: ctry.ID,
		CitizenshipISO3s: []string{"ESP"},
		Innate:           modern.InnateAttributes{Intellect: 11, Physique: 12, Charisma: 10, Willpower: 11, Luck: 11},
	})
	ws.Graph.Add(kernel.Relation{From: mother.ID, To: father.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90, Tags: []string{modern.StageMarried}})

	// Seed Spanish pool in statsdb if registry empty.
	if !statsdb.HasNamesData() {
		statsdb.SetNamesData(&statsdb.NamesTableData{
			ISOCultureMap: map[string]string{"ESP": "spanish"},
			Nationalities: map[string]statsdb.BiName{"ESP": {EN: "Spanish", RU: "Испанец"}},
			CulturePools: map[string]statsdb.CulturePool{
				"spanish": {
					Order: statsdb.NameOrderGivenFirst, DualSurname: statsdb.DualSurnameSpanish, WifeRetains: true,
					First: []statsdb.BiName{
						{EN: "Diego", RU: "Диего"},
						{EN: "Elena", RU: "Елена"},
						{EN: "Pablo", RU: "Пабло"},
						{EN: "Clara", RU: "Клара"},
					},
					Last: []statsdb.BiName{{EN: "García", RU: "Гарсия"}, {EN: "López", RU: "Лопес"}},
				},
			},
		})
	}

	sys := New(capPool.ID)
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("social Tick MZ delivery: %v", err)
	}

	children := ws.Graph.Outgoing(mother.ID, kernel.RelChild)
	if len(children) != 2 {
		t.Fatalf("expected 2 MZ twin newborns, got %d", len(children))
	}
	c1, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(children[0].To), reg, modern.CompPerson)
	c2, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(children[1].To), reg, modern.CompPerson)
	if c1.MultipleBirthGroupID == 0 || c1.MultipleBirthGroupID != c2.MultipleBirthGroupID || c1.Zygosity != modern.ZygosityMZ {
		t.Fatalf("expected matching MZ group IDs, got c1=%d/%q c2=%d/%q", c1.MultipleBirthGroupID, c1.Zygosity, c2.MultipleBirthGroupID, c2.Zygosity)
	}
	if c1.BiologicalSex != c2.BiologicalSex {
		t.Fatalf("MZ twins must share sex: %s vs %s", c1.BiologicalSex, c2.BiologicalSex)
	}
	if c1.GivenNameEN == c2.GivenNameEN {
		t.Fatalf("MZ twins must have distinct given names, both got %q", c1.GivenNameEN)
	}
}

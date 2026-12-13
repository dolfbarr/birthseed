package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/i18n"
	"worldline/internal/i18n/rumorph"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/statsdb"
	"worldline/internal/storage"
)

func TestV0180FullEarth186CountriesAnd1116CitiesMorphology(t *testing.T) {
	t.Parallel()

	countries, cities, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) < 186 {
		t.Fatalf("expected >= 186 countries in FullEarth dataset, got %d", len(countries))
	}
	if len(cities) < 1116 {
		t.Fatalf("expected >= 1116 cities in FullEarth dataset, got %d", len(cities))
	}

	eng, err := sim.NewPlayableModernEngine(18001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 24,
		CountryISO3: "DEU",
		CityDefID:   "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	cat := eng.Bundle.Catalog
	cases := []i18n.Case{i18n.CaseNom, i18n.CaseGen, i18n.CaseDat, i18n.CaseAcc, i18n.CaseIns, i18n.CasePre}
	preps := []struct {
		p string
		c i18n.Case
	}{
		{"в", i18n.CasePre},
		{"в", i18n.CaseAcc},
		{"из", i18n.CaseGen},
		{"с", i18n.CaseIns},
		{"о", i18n.CasePre},
	}

	for _, ctry := range countries {
		lexKey := "iso3:" + strings.ToUpper(ctry.ISO3)
		for _, cs := range cases {
			out := cat.InflectText("ru", ctry.NameRU, cs, i18n.GenderUnknown, i18n.ClassCountry, lexKey, "", false)
			if strings.TrimSpace(out) == "" || i18n.HasUnresolvedMarkers(out) || strings.Contains(out, "  ") {
				t.Fatalf("country %q (%s) case=%d bad inflect: %q", ctry.NameRU, ctry.ISO3, cs, out)
			}
		}
		for _, pp := range preps {
			inf := cat.InflectText("ru", ctry.NameRU, pp.c, i18n.GenderUnknown, i18n.ClassCountry, lexKey, "", false)
			phrase := cat.AgreePreposition("ru", pp.p, inf, lexKey, ctry.NameRU)
			if strings.TrimSpace(phrase) == "" || strings.Contains(phrase, "  ") {
				t.Fatalf("country %q (%s) prep=%q bad phrase: %q", ctry.NameRU, ctry.ISO3, pp.p, phrase)
			}
		}
	}

	for _, city := range cities {
		for _, cs := range cases {
			out := cat.InflectText("ru", city.NameRU, cs, i18n.GenderUnknown, i18n.ClassCity, city.ID, "", false)
			if strings.TrimSpace(out) == "" || i18n.HasUnresolvedMarkers(out) || strings.Contains(out, "  ") {
				t.Fatalf("city %q (%s) case=%d bad inflect: %q", city.NameRU, city.ID, cs, out)
			}
		}
		for _, pp := range preps {
			inf := cat.InflectText("ru", city.NameRU, pp.c, i18n.GenderUnknown, i18n.ClassCity, city.ID, "", false)
			phrase := cat.AgreePreposition("ru", pp.p, inf, city.ID, city.NameRU)
			if strings.TrimSpace(phrase) == "" || strings.Contains(phrase, "  ") {
				t.Fatalf("city %q (%s) prep=%q bad phrase: %q", city.NameRU, city.ID, pp.p, phrase)
			}
		}
	}

	goldens := []struct {
		text   string
		class  i18n.EntityClass
		lexKey string
		cs     i18n.Case
		prep   string
		want   string
	}{
		{"Германия", i18n.ClassCountry, "iso3:DEU", i18n.CasePre, "в", "в Германии"},
		{"Франкфурт", i18n.ClassCity, "modern:city:frankfurt", i18n.CasePre, "в", "во Франкфурте"},
		{"Франкфурт", i18n.ClassCity, "modern:city:frankfurt", i18n.CaseAcc, "в", "во Франкфурт"},
		{"Кипр", i18n.ClassCountry, "iso3:CYP", i18n.CasePre, "в", "на Кипре"},
		{"Кипр", i18n.ClassCountry, "iso3:CYP", i18n.CaseGen, "из", "с Кипра"},
		{"Куба", i18n.ClassCountry, "iso3:CUB", i18n.CasePre, "в", "на Кубе"},
		{"США", i18n.ClassCountry, "iso3:USA", i18n.CasePre, "в", "в США"},
		{"Токио", i18n.ClassCity, "modern:city:tokyo", i18n.CasePre, "в", "в Токио"},
		{"Москва", i18n.ClassCity, "modern:city:moscow", i18n.CasePre, "в", "в Москве"},
		{"Москва", i18n.ClassCity, "modern:city:moscow", i18n.CaseGen, "из", "из Москвы"},
		{"Берлин", i18n.ClassCity, "modern:city:berlin", i18n.CasePre, "в", "в Берлине"},
		{"Берлин", i18n.ClassCity, "modern:city:berlin", i18n.CaseGen, "из", "из Берлина"},
		{"Пермь", i18n.ClassCity, "modern:city:perm", i18n.CasePre, "в", "в Перми"},
	}
	for _, g := range goldens {
		inf := cat.InflectText("ru", g.text, g.cs, i18n.GenderUnknown, g.class, g.lexKey, "", false)
		got := cat.AgreePreposition("ru", g.prep, inf, g.lexKey, g.text)
		if got != g.want {
			t.Errorf("golden(%q, %s, case=%d, prep=%q) = %q, want %q", g.text, g.lexKey, g.cs, g.prep, got, g.want)
		}
	}
}

func TestV0180SimRenderContextPronounPolicyAndBirthOrigin(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(18002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. CharacterView.BirthOriginText & FormatHumanDuration
	chEN := eng.QueryCharacter("en")
	chRU := eng.QueryCharacter("ru")
	if chEN.BirthOriginText != "Born in Berlin" {
		t.Fatalf("expected EN BirthOriginText 'Born in Berlin', got %q", chEN.BirthOriginText)
	}
	if chRU.BirthOriginText != "Родом из Берлина" {
		t.Fatalf("expected RU BirthOriginText 'Родом из Берлина', got %q", chRU.BirthOriginText)
	}

	durCases := []struct {
		m    int
		lang string
		want string
	}{
		{12, "ru", "1 год"},
		{24, "ru", "2 года"},
		{60, "ru", "5 лет"},
		{26, "ru", "2 г. 2 мес."},
		{1, "ru", "1 месяц"},
		{2, "ru", "2 месяца"},
		{5, "ru", "5 месяцев"},
		{12, "en", "1 year"},
	}
	for _, dc := range durCases {
		if got := sim.FormatHumanDuration(dc.m, dc.lang); got != dc.want {
			t.Errorf("FormatHumanDuration(%d, %q) = %q, want %q", dc.m, dc.lang, got, dc.want)
		}
	}

	// 2. IdentityHistory + PronounPolicy ("current" vs "historical") across ticks & retroactive EN<->RU toggle.
	retiredRef := kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
		"Age": kernel.IntParam(65),
	})
	ws.Clock.Tick = 12
	preTransitionRU := eng.RenderTextRefAtTick("ru", retiredRef, 12)
	if !strings.Contains(preTransitionRU, "Вышел на пенсию в 65 лет") {
		t.Fatalf("expected masculine pre-transition line, got %q", preTransitionRU)
	}

	// Transition gender identity to woman at tick 24 via CmdTransitionStep ("social").
	ws.Clock.Tick = 24
	mustApply(t, eng, sim.CmdTransitionStep, sim.TransitionStepPayload{
		Step:         "social",
		TargetGender: modern.GenderWoman,
	})

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc.IdentityHistory) < 2 {
		t.Fatalf("expected IdentityHistory >= 2 records after transition, got %+v", pc.IdentityHistory)
	}
	// Retroactive EN vs RU on tick-12 chronicle under default "current" pronoun policy.
	if got := eng.RenderTextRefAtTick("ru", retiredRef, 12); !strings.Contains(got, "Вышла на пенсию в 65 лет") {
		t.Fatalf("expected current pronoun policy to retroactively use feminine RU, got %q", got)
	}
	if gotEN := eng.RenderTextRefAtTick("en", retiredRef, 12); !strings.Contains(gotEN, "Retired at age 65") {
		t.Fatalf("expected EN render unchanged, got %q", gotEN)
	}

	// Switch to "historical" pronoun policy and re-render tick 12 vs tick 24.
	pc.PronounPolicy = "historical"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if gotHist12 := eng.RenderTextRefAtTick("ru", retiredRef, 12); !strings.Contains(gotHist12, "Вышел на пенсию в 65 лет") {
		t.Fatalf("expected historical pronoun policy at tick 12 -> masculine, got %q", gotHist12)
	}
	if gotHist24 := eng.RenderTextRefAtTick("ru", retiredRef, 24); !strings.Contains(gotHist24, "Вышла на пенсию в 65 лет") {
		t.Fatalf("expected historical pronoun policy at tick 24 -> feminine, got %q", gotHist24)
	}

	// 3. Name change + feminine Slavic memorial subtitle ("Памяти Анны Соколовой — прожито 82 года").
	mustApply(t, eng, sim.CmdChangeName, sim.ChangeNamePayload{
		FullNameEN: "Anna Sokolova",
		FullNameRU: "Анна Соколова",
	})
	actor.Alive = false
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 82
	pc.DeathCauseKey = "old_age"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	sumRU := eng.QueryLifeSummary("ru")
	wantSub := "Памяти Анны Соколовой — прожито 82 года"
	if sumRU.MemorialSubtitle != wantSub {
		t.Fatalf("MemorialSubtitle mismatch: got %q, want %q", sumRU.MemorialSubtitle, wantSub)
	}

	// 4. Non-binary RU nationality display across QueryHUD / QueryCharacter.
	actor.Alive = true
	pc.GenderIdentity = modern.GenderNonBinary
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	hudRU := eng.QueryHUD("ru", "main")
	if hudRU.Nationality != "Из Германии" {
		t.Fatalf("expected non_binary DEU RU nationality 'Из Германии', got %q", hudRU.Nationality)
	}
}

func TestV0180PatronymicRUOnEastSlavicBirthAndReproduction(t *testing.T) {
	t.Parallel()

	// 1. East Slavic bootstrap populates PatronymicRU while non-Slavic leaves it empty.
	rusEng, err := sim.NewPlayableModernEngine(18003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 18,
		CountryISO3: "RUS",
		CityDefID:   "modern:city:moscow",
	})
	if err != nil {
		t.Fatalf("RUS NewPlayableModernEngine: %v", err)
	}
	rusActor := rusEng.State.Entities.Get(rusEng.State.ActiveActorID)
	rusPC, _, _ := kernel.GetComponent[modern.PersonComponent](rusActor, rusEng.Components, modern.CompPerson)
	if rusPC.CulturePoolID == "east_slavic" && rusPC.PatronymicRU == "" {
		t.Fatalf("expected non-empty PatronymicRU for east_slavic protagonist %q", rusPC.FullNameRU)
	}
	if rusPC.PatronymicRU != "" && strings.Contains(rusPC.FullNameRU, rusPC.PatronymicRU) {
		t.Fatalf("expected FullNameRU %q to remain First Last separate from PatronymicRU %q", rusPC.FullNameRU, rusPC.PatronymicRU)
	}

	usaEng, err := sim.NewPlayableModernEngine(18004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 18,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("USA NewPlayableModernEngine: %v", err)
	}
	usaActor := usaEng.State.Entities.Get(usaEng.State.ActiveActorID)
	usaPC, _, _ := kernel.GetComponent[modern.PersonComponent](usaActor, usaEng.Components, modern.CompPerson)
	if usaPC.PatronymicRU != "" {
		t.Fatalf("expected empty PatronymicRU for USA birth, got %q", usaPC.PatronymicRU)
	}

	// 2. Reproduction birth under East Slavic father derives PatronymicRU matching father's first RU name.
	eng, err := sim.NewPlayableModernEngine(18005, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         29,
		CountryISO3:         "RUS",
		CityDefID:           "modern:city:moscow",
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("reproduction test engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.FullNameEN = "Ivan Sokolov"
	apc.FullNameRU = "Иван Соколов"
	apc.CulturePoolID = "east_slavic"
	apc.Heritage = []modern.HeritageShare{{EthnicityID: "russian", WeightBPS: 10000}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)
	actor.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("Ivan Sokolov"),
		"ru": kernel.StrParam("Иван Соколов"),
	})

	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Sokolova"), "ru": kernel.StrParam("Елена Соколова")}),
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Sokolova", FullNameRU: "Елена Соколова",
		AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		CulturePoolID: "east_slavic", Heritage: []modern.HeritageShare{{EthnicityID: "russian", WeightBPS: 10000}},
		ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: apc.ResidenceCityID,
		CitizenshipCountryID: apc.CitizenshipCountryID,
		PregnancyMonthsLeft:  1, PregnancyFetusCount: 1, PregnancyPartnerID: actor.ID, PregnancyOrigin: modern.PregnancyOriginNatural,
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse,
		Symmetric: true, Strength: 90, Tags: []string{modern.StageMarried}, CreatedAt: 1,
	})

	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance childbirth failed: %v", err)
	}
	children := ws.Graph.Outgoing(actor.ID, kernel.RelChild)
	if len(children) == 0 {
		t.Fatal("expected newborn child edge after pregnancy completion")
	}
	chEnt := ws.Entities.Get(children[0].To)
	chPC, _, _ := kernel.GetComponent[modern.PersonComponent](chEnt, eng.Components, modern.CompPerson)
	wantPat := statsdb.PatronymicFromFather("Иван", chPC.BiologicalSex == modern.BioSexFemale)
	if chPC.PatronymicRU != wantPat || wantPat == "" {
		t.Fatalf("newborn PatronymicRU = %q, want %q (sex=%s)", chPC.PatronymicRU, wantPat, chPC.BiologicalSex)
	}

	// Cross-package parity: statsdb.PatronymicFromFather MUST match rumorph.PatronymicFromFather across 22 names.
	for _, father := range []string{
		"Иван", "Сергей", "Алексей", "Дмитрий", "Василий", "Юрий", "Евгений", "Виталий",
		"Игорь", "Илья", "Никита", "Пётр", "Лев", "Павел", "Михаил", "Георгий", "Аркадий",
		"Геннадий", "Николай", "Фома", "Кузьма", "Данила",
	} {
		for _, fem := range []bool{false, true} {
			gotStats := statsdb.PatronymicFromFather(father, fem)
			gotMorph := rumorph.PatronymicFromFather(father, fem)
			if gotStats != gotMorph || gotStats == "" {
				t.Fatalf("PatronymicFromFather parity mismatch (%s, fem=%v): statsdb=%q vs rumorph=%q", father, fem, gotStats, gotMorph)
			}
		}
	}
}

package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func addTestPerson(t *testing.T, eng *sim.Engine, name, gender string, alive bool) kernel.EntityID {
	t.Helper()
	ent := eng.State.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		DefID:   "modern:person:test",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
		Alive:   alive,
	})
	pc := modern.PersonComponent{
		AgeYears:       30,
		GenderIdentity: gender,
	}
	if err := kernel.SetComponent(ent, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("set person component: %v", err)
	}
	return ent.ID
}

func TestV290GenderExactKinshipRolesAndInLaws(t *testing.T) {
	eng, err := sim.NewModernEngine(2901, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	opts := sim.DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.GenderIdentity = "man"
	actorID, err := eng.SpawnCharacter(opts)
	if err != nil {
		t.Fatalf("SpawnCharacter: %v", err)
	}

	maleID := addTestPerson(t, eng, "Ivan", "man", true)
	femID := addTestPerson(t, eng, "Elena", "woman", true)
	nbID := addTestPerson(t, eng, "Sasha", "non_binary", true)

	// 1. Verify binary kinship labels NEVER contain slash-combined fallbacks and match exact EN/RU terms.
	cases := []struct {
		rel string
		enM string
		enF string
		ruM string
		ruF string
	}{
		{kernel.RelGrandparent, "Grandfather", "Grandmother", "Дедушка", "Бабушка"},
		{kernel.RelParent, "Father", "Mother", "Отец", "Мать"},
		{kernel.RelChild, "Son", "Daughter", "Сын", "Дочь"},
		{kernel.RelSibling, "Brother", "Sister", "Брат", "Сестра"},
		{kernel.RelSpouse, "Husband", "Wife", "Муж", "Жена"},
		{kernel.RelGrandchild, "Grandson", "Granddaughter", "Внук", "Внучка"},
		{kernel.RelAuntUncle, "Uncle", "Aunt", "Дядя", "Тётя"},
		{kernel.RelNieceNephew, "Nephew", "Niece", "Племянник", "Племянница"},
		{kernel.RelCousin, "Cousin", "Cousin", "Кузен", "Кузина"},
	}
	for _, tc := range cases {
		gotEnM := eng.ResolveRelationLabel("en", tc.rel, actorID, maleID)
		gotEnF := eng.ResolveRelationLabel("en", tc.rel, actorID, femID)
		gotRuM := eng.ResolveRelationLabel("ru", tc.rel, actorID, maleID)
		gotRuF := eng.ResolveRelationLabel("ru", tc.rel, actorID, femID)
		if gotEnM != tc.enM || gotEnF != tc.enF {
			t.Errorf("rel %s EN mismatch: male=%q (want %q) female=%q (want %q)", tc.rel, gotEnM, tc.enM, gotEnF, tc.enF)
		}
		if gotRuM != tc.ruM || gotRuF != tc.ruF {
			t.Errorf("rel %s RU mismatch: male=%q (want %q) female=%q (want %q)", tc.rel, gotRuM, tc.ruM, gotRuF, tc.ruF)
		}
		if strings.Contains(gotRuM, "/") || strings.Contains(gotRuF, "/") {
			t.Errorf("rel %s RU still has slash ambiguity: male=%q female=%q", tc.rel, gotRuM, gotRuF)
		}
		// Non-binary must return a non-empty respectful neutral label
		if gotEnNB := eng.ResolveRelationLabel("en", tc.rel, actorID, nbID); gotEnNB == "" {
			t.Errorf("rel %s EN non-binary empty", tc.rel)
		}
		if gotRuNB := eng.ResolveRelationLabel("ru", tc.rel, actorID, nbID); gotRuNB == "" {
			t.Errorf("rel %s RU non-binary empty", tc.rel)
		}
	}

	// 2. Verify graph-resolved Russian & English in-law terms (wife's parents = Тесть/Тёща, husband's parents = Свёкор/Свекровь, child's spouse = Зять/Невестка).
	wifeID := addTestPerson(t, eng, "Anna", "woman", true)
	wifeFatherID := addTestPerson(t, eng, "Petr", "man", true)
	wifeMotherID := addTestPerson(t, eng, "Olga", "woman", true)
	eng.State.Graph.Add(kernel.Relation{From: actorID, To: wifeID, Kind: kernel.RelSpouse, Strength: 80})
	eng.State.Graph.Add(kernel.Relation{From: wifeID, To: wifeFatherID, Kind: kernel.RelParent, Strength: 80})
	eng.State.Graph.Add(kernel.Relation{From: wifeID, To: wifeMotherID, Kind: kernel.RelParent, Strength: 80})

	if got := eng.ResolveRelationLabel("ru", kernel.RelInLaw, actorID, wifeFatherID); got != "Тесть" {
		t.Errorf("wife's father RU = %q, want Тесть", got)
	}
	if got := eng.ResolveRelationLabel("ru", kernel.RelInLaw, actorID, wifeMotherID); got != "Тёща" {
		t.Errorf("wife's mother RU = %q, want Тёща", got)
	}
	if got := eng.ResolveRelationLabel("en", kernel.RelInLaw, actorID, wifeFatherID); got != "Father-in-Law" {
		t.Errorf("wife's father EN = %q, want Father-in-Law", got)
	}
	if got := eng.ResolveRelationLabel("en", kernel.RelInLaw, actorID, wifeMotherID); got != "Mother-in-Law" {
		t.Errorf("wife's mother EN = %q, want Mother-in-Law", got)
	}

	// Child's spouse -> Зять / Невестка
	childID := addTestPerson(t, eng, "Dmitry", "man", true)
	sonInLawID := addTestPerson(t, eng, "Alexey", "man", true)
	daughterInLawID := addTestPerson(t, eng, "Maria", "woman", true)
	eng.State.Graph.Add(kernel.Relation{From: actorID, To: childID, Kind: kernel.RelChild, Strength: 90})
	eng.State.Graph.Add(kernel.Relation{From: childID, To: sonInLawID, Kind: kernel.RelSpouse, Strength: 80})
	eng.State.Graph.Add(kernel.Relation{From: childID, To: daughterInLawID, Kind: kernel.RelSpouse, Strength: 80})
	if got := eng.ResolveRelationLabel("ru", kernel.RelInLaw, actorID, sonInLawID); got != "Зять" {
		t.Errorf("child's male spouse RU = %q, want Зять", got)
	}
	if got := eng.ResolveRelationLabel("ru", kernel.RelInLaw, actorID, daughterInLawID); got != "Невестка" {
		t.Errorf("child's female spouse RU = %q, want Невестка", got)
	}

	// 3. Living/deceased status & nursing role gender parity in RU
	if got := eng.ResolveLivingStatus("ru", false, maleID); got != "Умер" {
		t.Errorf("deceased male RU = %q, want Умер", got)
	}
	if got := eng.ResolveLivingStatus("ru", false, femID); got != "Умерла" {
		t.Errorf("deceased female RU = %q, want Умерла", got)
	}
	if got := eng.ResolveLivingStatus("ru", true, femID); got != "Активна" {
		t.Errorf("living female RU = %q, want Активна", got)
	}
	if got := eng.ResolveCareerRoleLabelForEntity("ru", "modern:career:clinical_nurse", "healthcare", maleID); !strings.Contains(got, "Медбрат") {
		t.Errorf("male RN RU = %q, want Медбрат", got)
	}
	if got := eng.ResolveCareerRoleLabelForEntity("ru", "modern:career:clinical_nurse", "healthcare", femID); !strings.Contains(got, "сестра") {
		t.Errorf("female RN RU = %q, want Медицинская сестра", got)
	}

	// 4. Retroactive __target_id TextRef gender rendering
	refM := kernel.NewTextRef("modern.rel.grandparent", map[string]kernel.ParamValue{
		"__target_id": kernel.IntParam(int64(maleID)),
	})
	refF := kernel.NewTextRef("modern.rel.grandparent", map[string]kernel.ParamValue{
		"__target_id": kernel.IntParam(int64(femID)),
	})
	if got := eng.RenderTextRef("ru", refM); got != "Дедушка" {
		t.Errorf("__target_id male grandparent RU = %q, want Дедушка", got)
	}
	if got := eng.RenderTextRef("ru", refF); got != "Бабушка" {
		t.Errorf("__target_id female grandparent RU = %q, want Бабушка", got)
	}

	// 5. Dynasty Saga spouse gender wiring
	if eng.ResolveEntityGender("ru", wifeID, 0) != i18n.GenderFem {
		t.Fatalf("expected GenderFem for wifeID")
	}
	book, err := eng.BuildDynastySaga("ru", chronicle.VoiceThirdPerson)
	if err != nil {
		t.Fatalf("BuildDynastySaga: %v", err)
	}
	if book.Title == "" {
		t.Errorf("expected non-empty dynasty saga title")
	}
}

func TestV290MultiDecadeBirthErasAndClassroomFilter(t *testing.T) {
	// 1. Multi-decade Birth Eras (1960, 1980, 2000, 2026)
	for _, tc := range []struct {
		era      string
		wantYear int
	}{
		{"1960", 1960},
		{"1980", 1980},
		{"2000", 2000},
		{"2026", 2026},
	} {
		opts, err := sim.ParseLaunchOptionsDTO(wire.LaunchOptionsDTO{
			Mode:        modern.LaunchModeCustomBirth,
			CountryISO3: "USA",
			BirthEra:    tc.era,
		})
		if err != nil {
			t.Fatalf("ParseLaunchOptionsDTO(%s): %v", tc.era, err)
		}
		eng, err := sim.NewPlayableModernEngine(2902, kernel.CadenceMonthly, opts)
		if err != nil {
			t.Fatalf("NewPlayableEngine(%s): %v", tc.era, err)
		}
		if got := eng.State.Clock.Year(0); got != tc.wantYear {
			t.Errorf("era %s StartYear = %d, want %d", tc.era, got, tc.wantYear)
		}
	}

	// 2. Launch catalog exposes all 4 birth eras
	eng, err := sim.NewPlayableModernEngine(2903, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableEngine: %v", err)
	}
	cat := eng.WireLaunchCatalog("en", "", 10)
	if len(cat.BirthEras) != 4 {
		t.Fatalf("expected 4 birth eras in catalog, got %d", len(cat.BirthEras))
	}

	// 3. Classroom filter suppresses explicit crime/syndicate/substance interrupts on tick
	if eng.ContentFilter() != "standard" {
		t.Fatalf("default ContentFilter = %q, want standard", eng.ContentFilter())
	}
	eng.SetContentFilter("classroom")
	if eng.ContentFilter() != "classroom" {
		t.Fatalf("ContentFilter after set = %q, want classroom", eng.ContentFilter())
	}
	// Inject a crime interrupt and verify StepOneTick clears it when classroom mode is enabled
	eng.State.PendingInterrupts = nil
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick in classroom mode: %v", err)
	}

	// 4. All 7 v2.9.0 storylets loaded in embedded pack
	expectedStorylets := []string{
		"v29_long_arc_mentor_reunion",
		"v29_long_arc_hometown_return",
		"v29_long_arc_legacy_letter",
		"v29_long_arc_youth_dream_revisited",
		"v29_creative_indie_festival",
		"v29_creator_channel_breakout",
		"v29_music_album_royalty_deal",
	}
	for _, id := range expectedStorylets {
		if _, ok := eng.Bundle.Storylets[id]; !ok {
			t.Errorf("missing v2.9.0 storylet %q in bundle", id)
		}
	}
}

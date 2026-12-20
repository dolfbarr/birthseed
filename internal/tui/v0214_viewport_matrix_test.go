package tui_test

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
	"birthseed/internal/tui/kit"
)

func assertFrameAndASCII(t *testing.T, label, frame string, w, h int, ascii bool) {
	t.Helper()
	assertFrameGeometry(t, label, frame, w, h)
	if ascii {
		if bad, ch := kit.HasNonASCIIChrome(frame); bad {
			t.Fatalf("[%s] leaked non-ASCII chrome rune %q (%U) in --ascii mode:\n%s", label, ch, ch, ansi.Strip(frame))
		}
	}
}

func buildPopulatedV0214ViewportEngine(t *testing.T, seed uint64) *sim.Engine {
	t.Helper()

	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         38,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     35_000_000,
		StartingEducation:   90,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	ws := eng.State
	for i := 0; i < 8 && len(ws.PendingInterrupts) > 0; i++ {
		intr := ws.PendingInterrupts[0]
		if len(intr.Choices) == 0 {
			break
		}
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
	}
	for step := 0; step < 3; step++ {
		_, _ = eng.Advance(1)
		for i := 0; i < 8 && len(ws.PendingInterrupts) > 0; i++ {
			intr := ws.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
	}
	ws.PendingInterrupts = nil

	act := ws.Entities.Get(ws.ActiveActorID)
	act.BaseStats["core:stat:reputation"] = 70
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.VisitedISO3s = []string{"USA", "DEU", "JPN", "FRA", "GBR"}
	pc.TripsTaken = 5
	pc.TaxRetainerActive = true
	pc.DynastySurnameEN = "Mercer"
	pc.DynastySurnameRU = "Мерсер"
	pc.DynastyGeneration = 3
	pc.DynastyLineage = []modern.AncestorRecord{
		{
			EntityID: 901, Generation: 1, FullNameEN: "Arthur Mercer", FullNameRU: "Артур Мерсер",
			BirthTick: -62 * 12, EndTick: -18 * 12, DeathCauseKey: modern.DeathCauseOldAge,
			FinalNetWorthUSD: 18_500_000, CountryISO3: "USA",
		},
		{
			EntityID: 902, Generation: 2, FullNameEN: "Claire Mercer", FullNameRU: "Клэр Мерсер",
			BirthTick: -38 * 12, EndTick: -2 * 12, DeathCauseKey: modern.DeathCauseCardiovascular,
			FinalNetWorthUSD: 34_200_000, CountryISO3: "USA",
		},
	}
	pc.BucketList = []modern.BucketGoalRecord{
		{GoalID: "visit_5_countries", SelectedTick: 1, Completed: true, CompletedTick: ws.Clock.Tick},
		{GoalID: "visit_12_countries", SelectedTick: 1},
		{GoalID: "reach_executive", SelectedTick: 1},
		{GoalID: "own_primary_home", SelectedTick: 1},
	}
	pc.CivilHistory = []modern.CivilLawsuitRecord{
		{CaseID: "civ_hist_1", Kind: modern.CivilKindLandlordTenant, Role: modern.CivilRolePlaintiff, Outcome: modern.CivilOutcomeWon, NetDeltaUSD: 1_500_000, ResolvedTick: 1},
		{CaseID: "civ_hist_2", Kind: modern.CivilKindIPPatent, Role: modern.CivilRoleDefendant, Outcome: modern.CivilOutcomeSettled, NetDeltaUSD: -1_575_000, ResolvedTick: 1},
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	addKin := func(nameEN, nameRU, relKind, stage string, age int, alive bool) {
		ent := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: alive,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU),
			}),
		})
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: nameEN, FullNameRU: nameRU, AgeYears: age,
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		rel := kernel.Relation{From: act.ID, To: ent.ID, Kind: relKind, Strength: 84, CreatedAt: 1}
		if stage != "" {
			modern.SetRelationStage(&rel, stage, 1)
		}
		ws.Graph.Add(rel)
	}
	addKin("Eleanor Mercer", "Элеонора Мерсер", kernel.RelGrandparent, "", 84, false)
	addKin("Robert Mercer", "Роберт Мерсер", kernel.RelParent, "", 64, true)
	addKin("David Hall", "Дэвид Холл", kernel.RelSpouse, modern.StageMarried, 39, true)
	addKin("Emily Hall", "Эмили Холл", kernel.RelChild, "", 20, true)
	addKin("Liam Hall", "Лиам Холл", kernel.RelGrandchild, "", 2, true)

	rawSuit, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA, RetainCounsel: true})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawSuit})

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](act, eng.Components, modern.CompHealth)
	hc.Chronics = append(hc.Chronics,
		modern.ChronicCondition{Kind: modern.MHKindChronicBurnout, Stage: "managed", Severity: 0.50, OnsetTick: 1},
		modern.ChronicCondition{Kind: modern.MHKindAnxiety, Stage: "uncontrolled", Severity: 0.45, OnsetTick: 1},
	)
	hc.SocialIsolationMonths = 4
	_ = kernel.SetComponent(act, eng.Components, modern.CompHealth, hc)
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy})

	bi := func(en, ru string) kernel.ParamValue {
		return kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(en), "ru": kernel.StrParam(ru),
		}))
	}
	ws.Chronicle = append(ws.Chronicle,
		kernel.ChronicleEntry{Tick: pc.BirthTick, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": bi("New York", "Нью-Йорк"), "Country": bi("United States", "США")})},
		kernel.ChronicleEntry{Tick: pc.BirthTick + 72, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": bi("New York", "Нью-Йорк")})},
		kernel.ChronicleEntry{Tick: pc.BirthTick + 216, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18), "City": bi("New York", "Нью-Йорк")})},
		kernel.ChronicleEntry{Tick: pc.BirthTick + 264, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": bi("BSc Computer Science", "бакалавр информатики")})},
		kernel.ChronicleEntry{Tick: pc.BirthTick + 288, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": bi("Staff Engineer", "ведущий инженер"), "Remote": bi("hybrid", "гибрид")})},
		kernel.ChronicleEntry{Tick: pc.BirthTick + 360, Seq: ws.NextChronicleSeq(), ActorID: act.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.milestone_birthday", map[string]kernel.ParamValue{"Age": kernel.IntParam(30)})},
	)

	return eng
}

func TestV0214FullViewportMatrix(t *testing.T) {
	t.Parallel()

	viewports := []struct {
		name string
		w, h int
	}{
		{"wide_120x36", 120, 36},
		{"mid_100x30", 100, 30},
		{"compact_80x24", 80, 24},
	}

	tabs := []tui.Tab{
		tui.TabDesk,
		tui.TabCareer,
		tui.TabBusiness,
		tui.TabMarkets,
		tui.TabItems,
		tui.TabCashflow,
		tui.TabSocial,
		tui.TabWorld,
	}

	for _, lang := range []string{"en", "ru"} {
		for _, forceUnicode := range []bool{true, false} {
			modeName := "unicode"
			if !forceUnicode {
				modeName = "ascii"
			}
			eng := buildPopulatedV0214ViewportEngine(t, 21401)
			m := tui.NewModel(eng, tui.Options{
				Lang:              lang,
				ASCII:             !forceUnicode,
				ForceColorUnicode: forceUnicode,
				Width:             120,
				Height:            36,
				StartOnFork:       true,
			})
			_ = m.Init()

			// 1. Launch Screen across 120x36, 100x30, 80x24 (Random & Custom).
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				m.OpenModal("launch_fork")
				m.LaunchMode = modern.LaunchModeRandomBirth
				assertFrameAndASCII(t, fmt.Sprintf("launch_random/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.LaunchMode = modern.LaunchModeCustomBirth
				assertFrameAndASCII(t, fmt.Sprintf("launch_custom/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
			}
			m.CloseModal("launch_fork")
			m.Playing = false

			// 2. All 8 main tabs, Drawer, Actions Hub, Modals, and Book modes across all 3 viewports.
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})

				for _, tab := range tabs {
					m.ActiveTab = tab
					if tab == tui.TabMarkets {
						m.ProMarketsMode = false
						assertFrameAndASCII(t, fmt.Sprintf("tab_markets_easy/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
						m.ProMarketsMode = true
					}
					assertFrameAndASCII(t, fmt.Sprintf("tab_%d/%s/%s/%s", int(tab), lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				}

				m.ActiveTab = tui.TabDesk
				m.ShowDrawer = true
				assertFrameAndASCII(t, fmt.Sprintf("drawer/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.ShowDrawer = false

				m.OpenActionsHub()
				for cat := 0; cat < 3; cat++ {
					m.HubCategoryIdx = cat
					assertFrameAndASCII(t, fmt.Sprintf("actions_hub_c%d/%s/%s/%s", cat, lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				}
				m.CloseModal("actions_hub")

				m.OpenFamilyTreeModal(false)
				m.FamilyTreeTab = 0
				assertFrameAndASCII(t, fmt.Sprintf("family_tree_0/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.FamilyTreeTab = 1
				assertFrameAndASCII(t, fmt.Sprintf("family_tree_1/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.CloseModal("family_tree")

				m.OpenBucketListModal(false)
				assertFrameAndASCII(t, fmt.Sprintf("bucket_list/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.CloseModal("bucket_list")

				m.OpenCivilCourtModal()
				assertFrameAndASCII(t, fmt.Sprintf("civil_court/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.CloseModal("crime")
				m.CrimeTab = 0

				m.ActiveTab = tui.TabDesk
				m.ShowBookMode = true
				assertFrameAndASCII(t, fmt.Sprintf("book_mode/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.ShowBookMode = false

				m.OpenMemoirReader()
				assertFrameAndASCII(t, fmt.Sprintf("memoir_reader/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
				m.CloseModal("memoir")
			}

			// 3. End Screen across all 3 viewports.
			act := eng.State.Entities.Get(eng.State.ActiveActorID)
			pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
			act.Alive = false
			pc.DeathCauseKey = modern.DeathCauseCardiovascular
			_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
			m.OpenModal("end_screen")
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				assertFrameAndASCII(t, fmt.Sprintf("end_screen/%s/%s/%s", lang, modeName, vp.name), m.View(), vp.w, vp.h, !forceUnicode)
			}
			m.CloseModal("end_screen")
		}
	}
}

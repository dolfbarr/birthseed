package tui_test

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV0151StoreHobbyAislePillsEmptyPetsHintAndDesireModalUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(15150, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000_000,
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")

	// 1. Store 5th aisle pills all visible & clickable across 120x36, 100x30, 80x24 in EN & RU.
	m.ActiveTab = tui.TabItems
	m.ItemsFocusCatalog = true
	m.ItemAisleFilter = "hobby_fitness"
	wantPills := map[string][]string{
		"en": {"[All]", "[Tech]", "[Mob.]", "[Home]", "[Lux]", "[Hobby]"},
		"ru": {"[Все]", "[Техн.]", "[Авто]", "[Дом]", "[Люкс]", "[Хобби]"},
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertFrameGeometry(t, fmt.Sprintf("store_hobby_aisle_%s_%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			for _, pill := range wantPills[lang] {
				if !strings.Contains(plain, pill) {
					t.Fatalf("[%s %dx%d] expected Store aisle pill %q in frame", lang, vp[0], vp[1], pill)
				}
			}
			for _, badTok := range []string{"hobby_fitness", "fitness_gear", "arts_gear", "maker_gear", "micro_mobility", "art_collection"} {
				if strings.Contains(plain, badTok) {
					t.Fatalf("[%s %dx%d] leaked raw token %q in Store frame", lang, vp[0], vp[1], badTok)
				}
			}
		}
	}

	// 2. Empty-state Pets discovery hint on [1] Life Desk for age >= 16 without pets; hidden after adopting.
	m.ActiveTab = tui.TabDesk
	m.ItemAisleFilter = ""
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	for _, tc := range []struct {
		lang string
		want string
	}{
		{"en", "Adopt Dog/Cat"},
		{"ru", "Завести питомца"},
	} {
		m.Lang = tc.lang
		plain := ansi.Strip(m.View())
		if !strings.Contains(plain, tc.want) {
			t.Fatalf("[%s] expected Desk empty-state Pets hint %q", tc.lang, tc.want)
		}
		assertFrameGeometry(t, "desk_pets_hint_"+tc.lang, m.View(), 120, 36)
	}

	rawAdopt, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: "dog"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawAdopt}); err != nil {
		t.Fatalf("adopt dog: %v", err)
	}
	m.Lang = "en"
	if plain := ansi.Strip(m.View()); strings.Contains(plain, "Adopt Dog/Cat") {
		t.Fatal("expected empty-state Pets hint to disappear after adopting a pet")
	}

	// Age < 16 youth engine should NOT show adult Pets hint.
	engYouth, err := sim.NewPlayableModernEngine(15151, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 12,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(youth): %v", err)
	}
	mYouth := tui.NewModel(engYouth, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mYouth.CloseModal("launch_fork")
	mYouth.ActiveTab = tui.TabDesk
	if plain := ansi.Strip(mYouth.View()); strings.Contains(plain, "Adopt Dog/Cat") {
		t.Fatal("expected youth (<16) Desk NOT to show adult Pets adoption hint")
	}

	// 3. Organic Desire interrupt modal renders cleanly in EN & RU without leaks.
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "tui_desire_test",
		StoryletID: "desire_commute_upgrade",
		Tick:       eng.State.Clock.Tick,
		Title:      kernel.NewTextRef("modern.story.desire_commute_upgrade.title", nil),
		Body:       kernel.NewTextRef("modern.story.desire_commute_upgrade.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "keep_walking", Label: kernel.NewTextRef("modern.story.desire_commute_upgrade.choice_walk", nil)},
			{ID: "enroll_transit_pass", Label: kernel.NewTextRef("modern.story.desire_commute_upgrade.choice_transit", nil)},
			{ID: "buy_city_bicycle", Label: kernel.NewTextRef("modern.story.desire_commute_upgrade.choice_bicycle", nil)},
		},
	})
	m.OpenModal("interrupt")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frame := m.View()
		assertFrameGeometry(t, "desire_modal_"+lang, frame, 120, 36)
		plain := ansi.Strip(frame)
		if strings.Contains(plain, "[missing:") || strings.Contains(plain, "modern.story.") {
			t.Fatalf("[%s] unresolved text in desire modal: %q", lang, plain)
		}
	}
	m.CloseModal("interrupt")
	eng.State.PendingInterrupts = nil
}

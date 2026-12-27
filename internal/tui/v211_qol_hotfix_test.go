package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func newV211TUIModel(t *testing.T) *Model {
	t.Helper()
	opts := sim.DefaultLaunchOptions()
	opts.Mode = "custom_birth"
	opts.CountryISO3 = "USA"
	opts.StartingAge = 28
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 21110, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:   "en",
		Width:  120,
		Height: 36,
	})
	m.closeModal("launch_fork")
	m.Width = 120
	m.Height = 36
	return m
}

func TestV211PlannerKeyPassThroughAndSettingsPersistence(t *testing.T) {
	m := newV211TUIModel(t)

	// Q1: "f" on TabCashflow must open Tax & FIRE modal instead of cycling Focus.
	m.ActiveTab = TabCashflow
	m.handleKey("f")
	if m.ActiveModalID() != "tax_fire_sim" {
		t.Fatalf("expected 'f' on TabCashflow to open tax_fire_sim modal, got %q", m.ActiveModalID())
	}
	m.closeModal("tax_fire_sim")

	// Q1: "c" on TabWorld must open City Compare modal instead of cycling Cadence.
	m.ActiveTab = TabWorld
	m.handleKey("c")
	if m.ActiveModalID() != "city_compare" {
		t.Fatalf("expected 'c' on TabWorld to open city_compare modal, got %q", m.ActiveModalID())
	}
	m.closeModal("city_compare")

	// Q2: buildConfigSnapshot & applyConfigToSession must preserve MemoirVoice, DefaultIronman, DefaultQuickStart.
	m.MemoirVoice = "first_person"
	m.LaunchIronman = true
	m.LaunchQuickStart = "age25_early_career"
	snap := m.buildConfigSnapshot()
	if snap.MemoirVoice != "first_person" || !snap.DefaultIronman || snap.DefaultQuickStart != "age25_early_career" {
		t.Fatalf("buildConfigSnapshot dropped fields: %+v", snap)
	}
	m2 := newV211TUIModel(t)
	m2.applyConfigToSession(config.Config{
		MemoirVoice:       "second_person",
		DefaultIronman:    true,
		DefaultQuickStart: "age35_mid_family",
	})
	if m2.MemoirVoice != "second_person" || !m2.LaunchIronman || m2.LaunchQuickStart != "age35_mid_family" {
		t.Fatalf("applyConfigToSession failed to restore fields: voice=%q ironman=%v qs=%q", m2.MemoirVoice, m2.LaunchIronman, m2.LaunchQuickStart)
	}
}

func TestV211V160ModalsClearHitsAndLocalizeRU(t *testing.T) {
	m := newV211TUIModel(t)
	m.Lang = "ru"

	// Inject a stale background hitbox and verify all 4 v1.6.0 modals clear it and register modal hits.
	for _, tc := range []struct {
		name   string
		render func() string
	}{
		{"visa_matrix", func() string { return m.RenderVisaMatrixModal(120, 36) }},
		{"city_compare", func() string { return m.RenderCityCompareModal(120, 36) }},
		{"tax_fire", func() string { return m.RenderTaxFIRESimModal(120, 36) }},
		{"hall_of_fame", func() string {
			m.HOFEntries = []sim.HallOfFameRecord{{
				FullNameEN: "Test Person", FullNameRU: "Тест Имя",
				BirthYear: 1995, EndYear: 2070, AgeYears: 75, DynastyGeneration: 1,
				PeakNetWorthUSD: 10_000_000, Outcome: "deceased",
			}}
			return m.RenderHallOfFameModal(120, 36)
		}},
	} {
		staleCalled := false
		m.addHit(0, 0, 1, 1, func(_ *Model) tea.Cmd { staleCalled = true; return nil })
		out := tc.render()
		if len(m.hits) == 0 {
			t.Fatalf("%s: expected modal hitboxes registered", tc.name)
		}
		if m.hits[0].X1 == 0 && m.hits[0].Y1 == 0 && m.hits[0].X2 == 1 {
			_ = m.hits[0].Action(m)
			if staleCalled {
				t.Fatalf("%s: stale background hitbox was not cleared", tc.name)
			}
		}
		if strings.Contains(out, "true") || strings.Contains(out, "false") {
			t.Fatalf("%s: raw Go %%v bool leaked into RU modal output", tc.name)
		}
		if tc.name == "hall_of_fame" && strings.Contains(out, "deceased") {
			t.Fatalf("hall_of_fame: raw English 'deceased' leaked in RU mode")
		}
	}
}

func TestV211StatusInspectorKeysKeymapAndHelpAccuracy(t *testing.T) {
	m := newV211TUIModel(t)
	m.OpenStatusModal(0)
	m.StatusModalTab = 0

	// Q9: "l" navigates tab right; "ctrl+l" toggles language.
	m.handleStatusModalKey("l")
	if m.StatusModalTab != 1 || m.Lang != "en" {
		t.Fatalf("expected 'l' in status modal to move to tab 1 without changing lang, got tab=%d lang=%q", m.StatusModalTab, m.Lang)
	}
	m.handleStatusModalKey("ctrl+l")
	if m.Lang != "ru" {
		t.Fatalf("expected 'ctrl+l' in status modal to toggle lang to ru, got %q", m.Lang)
	}

	// Q10: Cyrillic 'ж' normalizes to ';' (Chronicle scroll-down) and 'Ж' to ':'.
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'ж'}}); got != ";" {
		t.Fatalf("expected 'ж' -> ';', got %q", got)
	}
	if got := NormalizeKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'Ж'}}); got != ":" {
		t.Fatalf("expected 'Ж' -> ':', got %q", got)
	}

	// Q10: Help overlay accurately reflects tabs 4/5/6 and [W]/[Y]/[X]/[H].
	m.Lang = "en"
	helpOut := m.RenderHelpOverlay(120, 36)
	for _, want := range []string{"[4] Business", "[5] Social", "[6] World", "Vital Status [W]", "Family Tree [Y]", "Visa Matrix [X]", "Hall of Fame [H]"} {
		if !strings.Contains(helpOut, want) {
			t.Fatalf("help modal missing expected string %q", want)
		}
	}
}

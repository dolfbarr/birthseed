package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV130ParentingElderCareAndMemoirSagaTUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13042, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     40,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Nora Vance"), "ru": kernel.StrParam("Нора Вэнс")}),
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 10, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		ChildSchoolPlan: modern.ChildSchoolTutored,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 82})

	parent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Owen Vance"), "ru": kernel.StrParam("Оуэн Вэнс")}),
	})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 79, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 80})

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Pets = append(hc.Pets, modern.PetRecord{ID: "pet_ui", Species: modern.PetSpeciesDog, NameKey: "modern.pet.name.dog_0", Health: 95})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	for _, lang := range []string{"en", "ru"} {
		m := NewModel(eng, Options{Lang: lang, Width: 120, Height: 36})
		m.BookSaveDir = t.TempDir()
		m.CloseModal("launch_fork")

		// 1. ParentingModal open, navigate, render (120x36 & 80x24), minimize & restore.
		m.OpenParentingModal()
		frameP := m.RenderParentingModal(120, 36)
		if !strings.Contains(frameP, "Nora") && !strings.Contains(frameP, "Нора") {
			t.Fatalf("expected child name in ParentingModal (%s)", lang)
		}
		_ = m.RenderParentingModal(80, 24)
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
		if !m.HasModal("preview") {
			t.Fatalf("expected [F] in ParentingModal to queue preview (%s)", lang)
		}
		m.CloseModal("preview")
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		if m.HasModal("parenting") || len(m.MinimizedModals) == 0 {
			t.Fatalf("expected Tab to minimize ParentingModal (%s)", lang)
		}
		m.ReopenMinimizedModal(0)
		if !m.HasModal("parenting") {
			t.Fatalf("expected restore to reopen ParentingModal (%s)", lang)
		}
		m.CloseModal("parenting")

		// 2. ElderCareModal both tabs, minimize & restore.
		m.OpenElderCareModal()
		frameE := m.RenderElderCareModal(120, 36)
		if !strings.Contains(frameE, "Owen") && !strings.Contains(frameE, "Оуэн") {
			t.Fatalf("expected parent name in ElderCareModal (%s)", lang)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
		_ = m.RenderElderCareModal(80, 24)
		m.Update(tea.KeyMsg{Type: tea.KeyTab})
		m.ReopenMinimizedModal(0)
		m.CloseModal("elder_care")

		// 3. MemoirReaderModal: Voice [V], Scope [G], Format [F], Export [E].
		m.OpenMemoirReader()
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
		frameM := m.RenderMemoirReaderModal(120, 36)
		if !strings.Contains(frameM, "[V:") || !strings.Contains(frameM, "[G:") || !strings.Contains(frameM, "[F:HTML]") {
			t.Fatalf("expected voice/scope/format badges in MemoirReaderModal (%s)", lang)
		}
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
		m.CloseModal("memoir")

		// 4. EndScreen pet custody toggle [P].
		m.OpenModal("end_screen")
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
		frameEnd := m.RenderEndScreen(120, 36)
		if !strings.Contains(frameEnd, "[P]") {
			t.Fatalf("expected [P] pet custody selector on EndScreen when LivingPetCount>0 (%s)", lang)
		}
		m.CloseModal("end_screen")
	}
}

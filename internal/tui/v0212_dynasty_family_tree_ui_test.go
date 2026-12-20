package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0212DynastyFamilyTreeAndHeirloomUI(t *testing.T) {
	t.Parallel()

	// 1. humanCommandTitle EN/RU parity for CmdDesignateHeirloom + isBloodRelativeRelation & socialRelationBucket.
	enT := humanCommandTitle(sim.CmdDesignateHeirloom, false)
	ruT := humanCommandTitle(sim.CmdDesignateHeirloom, true)
	if enT == "" || enT == sim.CmdDesignateHeirloom || ruT == "" || ruT == sim.CmdDesignateHeirloom || ruT == enT {
		t.Fatalf("invalid humanCommandTitle(CmdDesignateHeirloom): en=%q ru=%q", enT, ruT)
	}
	for _, rk := range []string{kernel.RelGrandchild, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw} {
		if !isBloodRelativeRelation(rk) {
			t.Fatalf("expected isBloodRelativeRelation(%q) == true", rk)
		}
	}
	if socialRelationBucket("niece_nephew") != 2 {
		t.Fatalf("expected socialRelationBucket(niece_nephew) == 2, got %d", socialRelationBucket("niece_nephew"))
	}

	// 2. Build a rich Gen 3 dynasty state with ancestor lineage, multi-tier kin & heirloom watch.
	eng, err := sim.NewPlayableModernEngine(21290, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 40_000_000, StartingEducation: 86,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DynastyGeneration = 3
	pc.DynastySurnameEN = "Mercer"
	pc.DynastySurnameRU = "Мерсер"
	pc.DynastyLineage = []modern.AncestorRecord{
		{
			EntityID: 901, Generation: 1, FullNameEN: "Arthur Mercer", FullNameRU: "Артур Мерсер",
			BirthTick: -62 * 12, EndTick: -18 * 12, DeathCauseKey: modern.DeathCauseOldAge,
			FinalNetWorthUSD: 14_500_000, CountryISO3: "USA",
		},
		{
			EntityID: 902, Generation: 2, FullNameEN: "Claire Mercer", FullNameRU: "Клэр Мерсер",
			BirthTick: -38 * 12, EndTick: -2 * 12, DeathCauseKey: modern.DeathCauseCardiovascular,
			FinalNetWorthUSD: 32_000_000, CountryISO3: "USA",
		},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	addKin := func(nameEN, nameRU, relKind string, age int, alive bool) kernel.EntityID {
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
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: ent.ID, Kind: relKind, Strength: 82, CreatedAt: 1})
		return ent.ID
	}
	gcID := addKin("Liam Mercer", "Лиам Мерсер", kernel.RelGrandchild, 4, true)
	addKin("Sofia Hayes", "София Хейс", kernel.RelNieceNephew, 14, true)
	addKin("Daniel Brooks", "Дэниел Брукс", kernel.RelCousin, 31, true)
	addKin("Victor Stone", "Виктор Стоун", kernel.RelInLaw, 40, true)

	buyRaw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "luxury_watch"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyRaw}); err != nil {
		t.Fatalf("buy luxury_watch: %v", err)
	}
	var watchID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if it := ws.Entities.Get(edge.To); it != nil && it.Kind == kernel.KindItem {
			watchID = it.ID
			ic, _, _ := kernel.GetComponent[modern.ItemComponent](it, eng.Components, modern.CompItem)
			ic.IsHeirloom = true
			ic.HeirloomOriginID = 901
			ic.HeirloomOriginNameEN = "Arthur Mercer"
			ic.HeirloomOriginNameRU = "Артур Мерсер"
			ic.HeirloomGenCount = 3
			_ = kernel.SetComponent(it, eng.Components, modern.CompItem, ic)
		}
	}
	if watchID == 0 {
		t.Fatal("missing owned watchID")
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 3. TabSocial Cyrillic 'н' (-> 'y') opens FamilyTreeModal; Tab 0 & Tab 1 render cleanly across viewports & langs.
	m.ActiveTab = TabSocial
	m.WorldSubTab = worldSubPeople
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'н'}})
	if !m.HasModal("family_tree") {
		t.Fatal("expected Cyrillic 'н' ('y') on TabSocial to open FamilyTreeModal")
	}
	for _, tabIdx := range []int{0, 1} {
		m.FamilyTreeTab = tabIdx
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			for _, lang := range []string{"en", "ru"} {
				m.Lang = lang
				_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				frame := ansi.Strip(m.View())
				checkFrameBounds(t, lang, "FamilyTreeModal", frame, vp)
				if tabIdx == 0 && !strings.Contains(frame, "Mercer") && !strings.Contains(frame, "Мерсер") {
					t.Fatalf("expected surname in FamilyTreeModal Tab 0 (%s):\n%s", lang, frame)
				}
				if tabIdx == 1 && !strings.Contains(frame, "Arthur") && !strings.Contains(frame, "Артур") {
					t.Fatalf("expected ancestor in FamilyTreeModal Tab 1 (%s):\n%s", lang, frame)
				}
			}
		}
	}

	// Minimize & Reopen preserves FamilyTreeTab.
	m.Lang = "en"
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.FamilyTreeTab = 1
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("family_tree") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != MinimizedFamilyTree {
		t.Fatalf("expected Tab to minimize FamilyTreeModal, show=%v dock=%+v", m.HasModal("family_tree"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("family_tree") || m.FamilyTreeTab != 1 {
		t.Fatalf("expected Reopen to restore FamilyTreeModal Tab 1, show=%v tab=%d", m.HasModal("family_tree"), m.FamilyTreeTab)
	}

	// Switch to Tab 0, select grandchild Liam Mercer, press Enter -> closes modal & selects contact on TabSocial.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	ft := eng.QueryFamilyTree("en")
	for i, n := range ft.Nodes {
		if n.PersonID == gcID {
			m.FamilyTreeCursor = i
			break
		}
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("family_tree") || m.ActiveTab != TabSocial {
		t.Fatalf("expected Enter in FamilyTreeModal to jump to TabSocial, show=%v tab=%v", m.HasModal("family_tree"), m.ActiveTab)
	}

	// 4. EndScreen [Y] opens FamilyTreeModal with FamilyTreeReturnToEnd, and Esc returns cleanly to EndScreen.
	m.OpenModal("end_screen")
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if !m.HasModal("family_tree") || !m.FamilyTreeReturnToEnd {
		t.Fatalf("expected [Y] on EndScreen to open FamilyTreeModal with return flag, show=%v ret=%v",
			m.HasModal("family_tree"), m.FamilyTreeReturnToEnd)
	}
	checkFrameBounds(t, "en", "FamilyTreeOverEnd", ansi.Strip(m.View()), [2]int{120, 36})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("family_tree") || !m.HasModal("end_screen") {
		t.Fatalf("expected Esc to return cleanly from FamilyTreeModal to EndScreen, tree=%v end=%v",
			m.HasModal("family_tree"), m.HasModal("end_screen"))
	}
	m.CloseModal("end_screen")

	// 5. TabItems [D] toggles heirloom via preview + [Heirloom Gen 3] badge + Desk/Drawer provenance.
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		frameItems := ansi.Strip(m.View())
		checkFrameBounds(t, lang, "TabItemsHeirloom", frameItems, [2]int{120, 36})
		if lang == "en" && !strings.Contains(frameItems, "Heirloom Gen 3") {
			t.Fatalf("expected Heirloom Gen 3 badge on TabItems:\n%s", frameItems)
		}
		if lang == "ru" && !strings.Contains(frameItems, "Реликвия Пок. 3") {
			t.Fatalf("expected RU heirloom badge on TabItems:\n%s", frameItems)
		}
	}
	m.ShowDrawer = true
	m.Lang = "en"
	if drawerFrame := ansi.Strip(m.View()); !strings.Contains(drawerFrame, "Gen 3 (+16%") || !strings.Contains(drawerFrame, "Arthur") {
		t.Fatalf("expected Drawer heirloom provenance (+16%% resale):\n%s", drawerFrame)
	}
	m.ShowDrawer = false
	m.ActiveTab = TabDesk
	if deskFrame := ansi.Strip(m.View()); !strings.Contains(deskFrame, "Gen 3") {
		t.Fatalf("expected Desk Dynasty Gen 3 line:\n%s", deskFrame)
	}
	m.ActiveTab = TabItems
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = 0
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdDesignateHeirloom {
		t.Fatalf("expected [D] on TabItems to queue CmdDesignateHeirloom preview, pending=%+v", m.PendingCmd)
	}
	var hp sim.DesignateHeirloomPayload
	if err := json.Unmarshal(m.PendingCmd.Payload, &hp); err != nil || hp.ItemEntityID != watchID {
		t.Fatalf("unexpected DesignateHeirloomPayload: %+v err=%v", hp, err)
	}
}

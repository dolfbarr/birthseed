package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func v104KeyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func v104AssertFrame(t *testing.T, label, frame string, width, height int, ascii bool) {
	t.Helper()
	if strings.Contains(frame, "{{") {
		t.Fatalf("%s contains unresolved template marker:\n%s", label, frame)
	}
	if bad := tuiKeyPrefixLeakRe.FindString(ansi.Strip(frame)); bad != "" {
		t.Fatalf("%s leaked raw i18n key %q:\n%s", label, bad, ansi.Strip(frame))
	}
	lines := strings.Split(frame, "\n")
	if len(lines) > height {
		t.Fatalf("%s height overflow: %d > %d", label, len(lines), height)
	}
	for i, ln := range lines {
		if w := ansi.StringWidth(ln); w > width {
			t.Fatalf("%s line %d width overflow: %d > %d (%q)", label, i+1, w, width, ansi.Strip(ln))
		}
	}
	if ascii {
		if bad, badRune := kit.HasNonASCIIChrome(frame); bad {
			t.Fatalf("%s ASCII mode emitted non-ASCII frame rune %q", label, badRune)
		}
	}
}

func buildV104RichEngine(t *testing.T, seed uint64) *sim.Engine {
	t.Helper()
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         32,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     100_000_000,
		StartingEducation:   88,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil
	for i := 0; i < 6; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}

	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	// Ensure spouse/partner + deceased grandparent with explicit DeathCauseKey + DeathYear.
	partner := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":     88,
			"core:stat:stress":     20,
			"core:stat:education":  75,
			"core:stat:reputation": 25,
		},
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Jordan Taylor"),
			"ru": kernel.StrParam("Джордан Тейлор"),
		}),
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         "Jordan Taylor",
		FullNameRU:         "Джордан Тейлор",
		AgeYears:           31,
		BirthTick:          pc.BirthTick + 12,
		BiologicalSex:      modern.BioSexMale,
		GenderIdentity:     modern.GenderMan,
		ResidenceCityID:    pc.ResidenceCityID,
		ResidenceCountryID: pc.ResidenceCountryID,
	})
	relPartner := ws.Graph.Add(kernel.Relation{
		From: act.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 85,
		Meta: map[string]float64{modern.MetaRomance: 82}, CreatedAt: 1,
	})
	modern.SetRelationStage(relPartner, modern.StageEngaged, 1)

	deadKin := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: false,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Arthur Hale"),
			"ru": kernel.StrParam("Артур Хейл"),
		}),
	})
	_ = kernel.SetComponent(deadKin, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         "Arthur Hale",
		FullNameRU:         "Артур Хейл",
		AgeYears:           79,
		BirthTick:          pc.BirthTick - 47*12,
		BiologicalSex:      modern.BioSexMale,
		GenderIdentity:     modern.GenderMan,
		ResidenceCityID:    pc.ResidenceCityID,
		ResidenceCountryID: pc.ResidenceCountryID,
		DeathCauseKey:      modern.DeathCauseCardiovascular,
		DeathTick:          ws.Clock.Tick - 1,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: deadKin.ID, Kind: kernel.RelGrandparent, Strength: 75, CreatedAt: 1})

	// Buy equity + home_medical_monitor + adopt dog + open one business for full multi-system UI testing.
	var eqID kernel.EntityID
	for _, eq := range eng.QueryMarkets("en", 0, 25).Equities {
		eqID = eq.MarketID
		break
	}
	if eqID != 0 {
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eqID, Qty: 5})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy}); err != nil {
			t.Fatalf("buy equity: %v", err)
		}
	}
	rawMon, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "home_medical_monitor"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMon}); err != nil {
		t.Fatalf("buy home monitor: %v", err)
	}
	rawDog, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: modern.PetSpeciesDog, Origin: modern.PetOriginShelter})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawDog}); err != nil {
		t.Fatalf("adopt dog: %v", err)
	}
	if hcUpd, okH, _ := kernel.GetComponent[modern.HealthComponent](act, eng.Components, modern.CompHealth); okH && len(hcUpd.Pets) > 0 {
		hcUpd.Pets[0].TrainingSkill = 55
		_ = kernel.SetComponent(act, eng.Components, modern.CompHealth, hcUpd)
	}
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 5_000_000, HireManager: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz}); err != nil {
		t.Fatalf("start business: %v", err)
	}

	return eng
}

func TestV104_V101PortfolioAutoInvestMemorialLifestyleUI(t *testing.T) {
	t.Parallel()
	eng := buildV104RichEngine(t, 10401)
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")

	m := NewModel(eng, Options{
		Lang:                    "en",
		ForceColorUnicode:       true,
		Width:                   120,
		Height:                  36,
		ProMarketsMode:          true,
		ConfigPath:              cfgPath,
		AutoInvestBasis:         config.AutoInvestBasisNetIncome,
		AutoInvestPct:           15,
		AutoInvestReserveMonths: 6,
	})
	m.CloseModal("launch_fork")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 1. Markets [Z] buy size presets, [S] LiquidationModal, [A] AutoInvestModal & RU zero-"SBLOC".
	m.ActiveTab = TabMarkets
	m.Update(v104KeyRune('z'))
	if m.MarketBuyPresetIdx != 1 {
		t.Fatalf("expected MarketBuyPresetIdx 1 after [Z], got %d", m.MarketBuyPresetIdx)
	}
	m.Update(v104KeyRune('s'))
	if !m.HasModal("liquidation") {
		t.Fatal("expected [S] on Markets to open LiquidationModal")
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			fr := m.RenderFrame()
			v104AssertFrame(t, fmt.Sprintf("Liquidation/%s/%dx%d", lang, vp[0], vp[1]), fr, vp[0], vp[1], false)
			if lang == "ru" && strings.Contains(ansi.Strip(fr), "SBLOC") {
				t.Fatalf("LiquidationModal RU leaked raw SBLOC:\n%s", ansi.Strip(fr))
			}
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("liquidation") || len(m.MinimizedModals) == 0 || m.MinimizedModals[0].Kind != MinimizedLiquidation {
		t.Fatalf("expected Tab to minimize LiquidationModal, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("liquidation") {
		t.Fatal("expected ReopenMinimizedModal to restore LiquidationModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.HasModal("liquidation") {
		t.Fatal("expected Esc to close LiquidationModal")
	}

	// AutoInvest modal: cycle basis, mode, pct, reserve.
	m.Lang = "en"
	m.ActiveTab = TabMarkets
	m.Update(v104KeyRune('a'))
	if !m.HasModal("autoinvest") {
		t.Fatal("expected [A] on Markets to open AutoInvestModal")
	}
	frAI := m.RenderFrame()
	v104AssertFrame(t, "AutoInvest/en/120x36", frAI, 120, 36, false)
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // row 0: basis
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // row 1: mode -> balanced_50_50 or next
	if m.AutoInvestBasis != config.AutoInvestBasisCashSurplus {
		t.Fatalf("expected AutoInvestBasis toggled to cash_surplus, got %q", m.AutoInvestBasis)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("autoinvest") || len(m.MinimizedModals) == 0 || m.MinimizedModals[0].Kind != MinimizedAutoInvest {
		t.Fatalf("expected Tab to minimize AutoInvestModal, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. Settings [F2] rows 17..19 persistence check.
	m.OpenSettingsModal()
	m.SettingsCursor = 17
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // toggle basis back to net_income
	m.SettingsCursor = 18
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // advance pct
	m.SettingsCursor = 19
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // advance reserve months
	m.Update(v104KeyRune('s'))               // persist to ConfigPath
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected Settings save to write %s: %v", cfgPath, err)
	}
	cfgLoaded, _, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load(%s): %v", cfgPath, err)
	}
	if cfgLoaded.AutoInvestPct == 15 && cfgLoaded.AutoInvestReserveMonths == 6 {
		t.Fatalf("expected Settings rows 18..19 persisted changes, got %+v", cfgLoaded)
	}

	// 3. Direct LifestyleModal via Desk [S] -> pick tier 3 -> Preview CmdSetLifestyle -> Minimize.
	m.ActiveTab = TabDesk
	m.Update(v104KeyRune('s'))
	if !m.HasModal("lifestyle") {
		t.Fatal("expected [S] on Desk to open LifestyleModal")
	}
	v104AssertFrame(t, "Lifestyle/en/120x36", m.RenderFrame(), 120, 36, false)
	m.Lang = "ru"
	v104AssertFrame(t, "Lifestyle/ru/80x24", m.RenderFrame(), 80, 24, false)
	m.Lang = "en"
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("lifestyle") || len(m.MinimizedModals) == 0 || m.MinimizedModals[0].Kind != MinimizedLifestyle {
		t.Fatalf("expected Tab to minimize LifestyleModal, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	m.Update(v104KeyRune('4')) // luxury -> directly queues CmdSetLifestyle preview
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdSetLifestyle {
		t.Fatalf("expected LifestyleModal [4] to open CmdSetLifestyle preview, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 4. Deceased Memorial Cause of Death in Social & Drawer (EN & RU).
	m.ActiveTab = TabSocial
	soc := m.cachedSocial()
	memIdx := len(soc.Contacts) + len(soc.Peers)
	if len(soc.Memorial) == 0 {
		t.Fatal("expected deceased ancestor in Memorial")
	}
	m.SocialCursor = memIdx
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		socLang := m.Engine.QuerySocial(lang)
		fr := strings.Join(strings.Fields(ansi.Strip(m.RenderFrame())), " ")
		if !strings.Contains(fr, socLang.Memorial[0].DeathCauseText) {
			t.Fatalf("[%s] expected Memorial / Drawer to render DeathCauseText %q:\n%s", lang, socLang.Memorial[0].DeathCauseText, fr)
		}
	}
	m.ShowDrawer = false
}

func TestV104_V102VitalStatusInspectorAndDriversUI(t *testing.T) {
	t.Parallel()
	eng := buildV104RichEngine(t, 10402)
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Test Stress escalation & HUD delta arrows on tick advance.
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	pc.BandwidthUsed = pc.BandwidthCap + 4
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	act.BaseStats["core:stat:stress"] = 68
	act.BaseStats["core:stat:health"] = 72
	m.LastDelta = TurnDelta{HasData: true, HealthDiff: -2.0, StressDiff: 6.0}

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, ascii := range []bool{false, true} {
			m.Theme = NewThemeWithOptions(ThemeOptions{
				ASCII:             ascii,
				ForceColorUnicode: true,
				ColorMode:         m.ColorMode,
				Polarity:          m.ColorPolarity,
			})
			hudStr := ansi.Strip(m.RenderHUD(m.cachedHUD(), 120))
			if w := ansi.StringWidth(strings.Split(hudStr, "\n")[0]); w > 120 {
				t.Fatalf("[%s ascii=%v] HUD line 1 exceeded 120 cols: %d", lang, ascii, w)
			}
			lines := strings.Split(hudStr, "\n")
			if len(lines) < 2 || ansi.StringWidth(lines[1]) > 120 {
				t.Fatalf("[%s ascii=%v] HUD line 2 exceeded 120 cols", lang, ascii)
			}
			if ascii && !strings.Contains(hudStr, "^") && !strings.Contains(hudStr, "v") {
				t.Fatalf("[%s ascii=true] expected ASCII delta arrow ^/v in HUD:\n%s", lang, hudStr)
			}
		}
	}
	m.Theme = NewThemeWithOptions(ThemeOptions{ASCII: false, ForceColorUnicode: true, ColorMode: m.ColorMode, Polarity: m.ColorPolarity})

	// [W] and ЙЦУКЕН 'ц' open & toggle StatusInspectorModal across all 5 tabs and viewports.
	m.Lang = "ru"
	m.Update(v104KeyRune('ц'))
	if !m.HasModal("status_inspector") {
		t.Fatal("expected Cyrillic 'ц' (YTsUKEN W) to open StatusInspectorModal")
	}
	for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for tabIdx := 0; tabIdx < statusModalTabCount; tabIdx++ {
				m.Update(v104KeyRune(rune('1' + tabIdx)))
				if m.StatusModalTab != tabIdx {
					t.Fatalf("expected StatusModalTab=%d on key %d, got %d", tabIdx, tabIdx+1, m.StatusModalTab)
				}
				fr := m.RenderFrame()
				v104AssertFrame(t, fmt.Sprintf("StatusModal/tab%d/%s/%dx%d", tabIdx, lang, vp[0], vp[1]), fr, vp[0], vp[1], false)
				plain := ansi.Strip(fr)
				if tabIdx == 2 {
					if !strings.Contains(plain, "55") || !strings.Contains(plain, "78") || !strings.Contains(plain, "95") {
						t.Fatalf("expected 55/78/95 stress thresholds in tab %d (%s):\n%s", tabIdx, lang, plain)
					}
					if strings.Contains(plain, ">65") || strings.Contains(plain, " 65 ") {
						t.Fatalf("unexpected stale StressBreak 65 threshold rendered:\n%s", plain)
					}
				}
			}
		}
	}

	// Minimize StatusModal with Tab -> Dock -> Reopen -> trigger Remediation -> closes StatusModal & opens Preview or updates Focus.
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("status_inspector") || len(m.MinimizedModals) == 0 || m.MinimizedModals[0].Kind != MinimizedStatusInspector {
		t.Fatalf("expected Tab to minimize StatusInspectorModal, got %+v", m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("status_inspector") {
		t.Fatal("expected ReopenMinimizedModal to restore StatusInspectorModal")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter}) // triggers Focus Recover (switch_focus) or remediation preview
	if m.ActivePreview == nil && m.cachedHUD().FocusKey != string(kernel.FocusRecover) {
		t.Fatalf("expected remediation in StatusInspectorModal to queue Preview or apply remediation")
	}
	if m.ActivePreview != nil {
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	}
	m.CloseModal("status_inspector")

	// Upgraded [i] Drawer shows Home Monitor badge & live drivers + [W] cue.
	m.ActiveTab = TabDesk
	m.ShowDrawer = true
	_ = m.RenderFrame()
	m.scrollPane("inspect_drawer", 34, m.maxOffsetForPane("inspect_drawer"))
	drPlain := ansi.Strip(m.RenderFrame())
	if !strings.Contains(drPlain, "[W:") || !strings.Contains(drPlain, "Home Monitor") {
		t.Fatalf("expected upgraded Drawer with Home Monitor badge & [W:] cue:\n%s", drPlain)
	}
	v104AssertFrame(t, "DeskDrawer/120x36/en", m.RenderFrame(), 120, 36, false)
	m.ShowDrawer = false
}

func TestV104_V10XDeadHooksPayloadsPickersFiltersCustomBirthUI(t *testing.T) {
	t.Parallel()
	eng := buildV104RichEngine(t, 10403)
	m := NewModel(eng, Options{
		Lang:              "en",
		ForceColorUnicode: true,
		Width:             120,
		Height:            36,
		ProMarketsMode:    true,
	})
	m.CloseModal("launch_fork")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 1. Complete train_therapy_pet via preview_options.go selector + CmdTrainPet.
	needBucketSelect := true
	for _, g := range eng.QueryBucketList("en").Goals {
		if g.GoalID == "train_therapy_pet" && g.Selected {
			needBucketSelect = false
			break
		}
	}
	if needBucketSelect {
		if _, err := eng.Apply(kernel.CommandEnvelope{
			Type: sim.CmdToggleBucketGoal,
			Payload: func() []byte {
				b, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: "train_therapy_pet"})
				return b
			}(),
		}); err != nil {
			t.Fatalf("toggle bucket goal: %v", err)
		}
	}
	hcPet, _, _ := kernel.GetComponent[modern.HealthComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompHealth)
	if len(hcPet.Pets) == 0 {
		t.Fatal("expected adopted dog in HealthComponent.Pets")
	}
	petID := hcPet.Pets[0].ID
	rawTrain, _ := sim.MarshalPayload(sim.TrainPetPayload{PetID: petID, Mode: "obedience"})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdTrainPet, Payload: rawTrain})
	prevFrame := m.RenderFrame()
	v104AssertFrame(t, "Preview/TrainPet/120x36", prevFrame, 120, 36, false)
	m.Update(v104KeyRune('2')) // therapy_cert
	var tp sim.TrainPetPayload
	if err := json.Unmarshal(m.PendingCmd.Payload, &tp); err != nil || tp.Mode != "therapy_cert" {
		t.Fatalf("expected key [2] in CmdTrainPet preview to select therapy_cert, got %+v", tp)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	eng.State.PendingInterrupts = nil
	for step := 0; step < 2; step++ {
		eng.State.PendingInterrupts = nil
		m.StepOneMonth()
		if len(eng.State.PendingInterrupts) > 0 {
			eng.State.PendingInterrupts = nil
			_, _ = eng.Advance(1)
		}
	}
	eng.State.PendingInterrupts = nil
	completed := false
	var goalDebug string
	for _, g := range eng.QueryBucketList("en").Goals {
		if g.GoalID == "train_therapy_pet" {
			goalDebug = fmt.Sprintf("sel=%v cur=%d/%d comp=%v", g.Selected, g.Current, g.Target, g.Completed)
			if g.Completed {
				completed = true
			}
		}
	}
	if !completed {
		hcChk, _, _ := kernel.GetComponent[modern.HealthComponent](eng.State.Entities.Get(eng.State.ActiveActorID), eng.Components, modern.CompHealth)
		t.Fatalf("expected train_therapy_pet completed through CmdTrainPet preview picker (cert=%v %s tick=%d intr=%d status=%q)",
			len(hcChk.Pets) > 0 && hcChk.Pets[0].TherapyCertified, goalDebug, eng.State.Clock.Tick, len(eng.State.PendingInterrupts), m.StatusMsg)
	}

	// 2. Test remaining preview_options.go command pickers cleanly.
	rawAdopt, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: modern.PetSpeciesCat, Origin: "shelter"})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawAdopt})
	m.Update(v104KeyRune('o'))
	var ap sim.AdoptPetPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &ap)
	if ap.Origin != "breeder" {
		t.Fatalf("expected [O] to toggle AdoptPet Origin to breeder, got %q", ap.Origin)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	cities := m.cachedWorld().Cities
	var targetCityID kernel.EntityID
	var targetISO string
	for _, c := range cities {
		if !c.IsCurrent {
			targetCityID = c.CityID
			targetISO = c.CountryISO3
			break
		}
	}
	rawRel, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: targetCityID})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRel})
	m.Update(v104KeyRune('p'))
	var rp sim.RelocatePayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &rp)
	if rp.PartnerPlan != "move_together" {
		var kinds []string
		for _, r := range eng.State.Graph.Outgoing(eng.State.ActiveActorID, "") {
			tEnt := eng.State.Entities.Get(r.To)
			alive := tEnt != nil && tEnt.Alive
			kinds = append(kinds, fmt.Sprintf("%s(alive=%v)", r.Kind, alive))
		}
		t.Fatalf("expected [P] on CmdRelocate to set move_together, got %q (hasPartner=%v city=%d rels=%v msg=%q)",
			rp.PartnerPlan, m.hasLivingPartner(), targetCityID, kinds, m.StatusMsg)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	rawSab, _ := sim.MarshalPayload(sim.SabbaticalPayload{Months: 3, Abroad: false})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdStartSabbatical, Payload: rawSab})
	m.Update(v104KeyRune('o'))
	m.Update(v104KeyRune('p'))
	var sp sim.SabbaticalPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &sp)
	if sp.Months != 6 || !sp.Abroad {
		t.Fatalf("expected sabbatical picker to update 6m + abroad, got %+v", sp)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	rawOff, _ := sim.MarshalPayload(sim.OffshoreTransferPayload{Jurisdiction: "CHE", AmountUSD: 1_000_000})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdOffshoreTransfer, Payload: rawOff})
	m.Update(v104KeyRune('o'))
	m.Update(v104KeyRune('p'))
	var op sim.OffshoreTransferPayload
	_ = json.Unmarshal(m.PendingCmd.Payload, &op)
	if op.Jurisdiction != "SGP" || op.AmountUSD != 2_500_000 {
		t.Fatalf("expected offshore picker SGP + 2.5M, got %+v", op)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. People [Z]/[S] filter & sort + [M] -> WeddingModal.
	m.ClearModals()
	m.ActiveTab = TabSocial
	soc := m.Engine.QuerySocial(m.Lang)
	foundEngaged := false
	for i, c := range soc.Contacts {
		if c.CanMarryDirect {
			m.SocialCursor = i
			foundEngaged = true
			break
		}
	}
	if !foundEngaged {
		t.Fatalf("expected an engaged contact with CanMarryDirect=true in %+v", soc.Contacts)
	}
	m.Update(v104KeyRune('m'))
	if !m.HasModal("wedding") {
		t.Fatalf("expected People [M] on engaged partner to open WeddingModal (cursor=%d status=%q showIntr=%v activePreview=%v)",
			m.SocialCursor, m.StatusMsg, m.HasModal("interrupt"), m.ActivePreview != nil)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	for fIdx := 0; fIdx < 5; fIdx++ {
		m.Update(v104KeyRune('z'))
		m.Update(v104KeyRune('s'))
		v104AssertFrame(t, fmt.Sprintf("SocialFilter/%d", fIdx), m.RenderFrame(), 120, 36, false)
	}
	m.SocialFilterMode = 0
	m.SocialSortMode = 0

	// 4. Markets [H]/[Y], Career [Y]/[O], Business [T]/[Y], World [Y].
	m.ActiveTab = TabMarkets
	m.Update(v104KeyRune('h'))
	m.Update(v104KeyRune('y'))
	v104AssertFrame(t, "MarketsFilterSort/120x36", m.RenderFrame(), 120, 36, false)
	m.MarketsSectorFilter = ""
	m.MarketsSortMode = 0

	m.ActiveTab = TabCareer
	v104AssertFrame(t, "CareerBtns/120x36", m.RenderFrame(), 120, 36, false)
	m.Update(v104KeyRune('y'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdPublishPaper {
		t.Fatalf("expected Career [Y] to queue CmdPublishPaper, got %+v", m.ActivePreview)
	}
	m.Update(v104KeyRune('2')) // switch to Patent inside preview
	if m.PendingCmd.Type != sim.CmdFilePatent {
		t.Fatalf("expected key [2] to switch research preview to CmdFilePatent, got %q", m.PendingCmd.Type)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(v104KeyRune('o'))
	if !m.HasModal("actions_hub") {
		t.Fatal("expected Career [O] to open ActionsHub on wellness")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.ActiveTab = TabBusiness
	m.BizFocusLaunch = false
	m.BizCursor = 0
	m.Update(v104KeyRune('t'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdTakeBusinessDebt {
		t.Fatalf("expected Business [T] to queue CmdTakeBusinessDebt, got %+v", m.ActivePreview)
	}
	m.Update(v104KeyRune('2')) // scaled tier 2
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(v104KeyRune('y'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdOpenForeignSubsidiary {
		t.Fatalf("expected Business [Y] to queue CmdOpenForeignSubsidiary, got %+v", m.ActivePreview)
	}
	_ = targetISO
	m.Update(v104KeyRune('o'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.ActiveTab = TabWorld
	v104AssertFrame(t, "WorldLobby/80x24/ru", func() string {
		m.Lang = "ru"
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		return m.RenderFrame()
	}(), 80, 24, false)
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Update(v104KeyRune('y'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdLobbyPolicy {
		t.Fatalf("expected World [Y] to queue CmdLobbyPolicy, got %+v", m.ActivePreview)
	}
	m.Update(v104KeyRune('o'))
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 5. JobSearch [S]/[E], GlobalSearch [Ctrl+R], Credit/Retirement/Estate [Z], Civic [Y], LifeReview [S] MD export.
	m.OpenJobSearchModal()
	m.Update(v104KeyRune('s'))
	m.Update(v104KeyRune('e'))
	v104AssertFrame(t, "JobSearchFilter/120x36", m.RenderFrame(), 120, 36, false)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenGlobalSearch()
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	if m.GlobalSearchRegionFilter == "" {
		t.Fatal("expected Ctrl+R in GlobalSearch to cycle GlobalSearchRegionFilter")
	}
	v104AssertFrame(t, "GlobalSearchFilter/120x36", m.RenderFrame(), 120, 36, false)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenCreditModal()
	m.Update(v104KeyRune('z'))
	if m.CreditPrepayPresetIdx != 1 {
		t.Fatalf("expected Credit [Z] to cycle CreditPrepayPresetIdx, got %d", m.CreditPrepayPresetIdx)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenRetirementModal()
	m.Update(v104KeyRune('z'))
	if m.RetirementWithdrawPresetIdx != 1 {
		t.Fatalf("expected Retirement [Z] to cycle RetirementWithdrawPresetIdx, got %d", m.RetirementWithdrawPresetIdx)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenEstateModal()
	m.Update(v104KeyRune('z'))
	if m.EstateAmountTierIdx != 1 {
		t.Fatalf("expected Estate [Z] to cycle EstateAmountTierIdx, got %d", m.EstateAmountTierIdx)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	m.OpenCivicModal()
	m.Update(v104KeyRune('y'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdLobbyPolicy {
		t.Fatalf("expected Civic [Y] to queue CmdLobbyPolicy, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.CloseModal("civic")

	exportDir := t.TempDir()
	m.BookSaveDir = exportDir
	m.OpenLifeReview()
	m.Update(v104KeyRune('s'))
	files, _ := filepath.Glob(filepath.Join(exportDir, "birthseed_dossier_*.md"))
	if len(files) == 0 {
		t.Fatalf("expected LifeReview [S] to write markdown dossier in %s", exportDir)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 6. Chronicle Filter [H] & Pagination [Left]/[Right] with >25 entries + Net Worth graph/EndScreen.
	for i := 0; i < 30; i++ {
		eng.State.Chronicle = append(eng.State.Chronicle, kernel.ChronicleEntry{
			Tick:     kernel.Tick(i + 1),
			Seq:      uint64(9000 + i),
			Category: "finance",
			Text:     kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(fmt.Sprintf("Dividend event #%d", i)), "ru": kernel.StrParam(fmt.Sprintf("Дивиденд #%d", i))}),
		})
	}
	m.ActiveTab = TabDesk
	m.Update(v104KeyRune('h')) // career
	m.Update(v104KeyRune('h')) // finance
	if m.ChronicleCategory != "finance" {
		t.Fatalf("expected second [H] to select finance chronicle category, got %q", m.ChronicleCategory)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if m.ChroniclePageOffset == 0 {
		t.Fatal("expected Right arrow on finance chronicle (>25 entries) to page forward")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	if m.ChroniclePageOffset != 0 {
		t.Fatalf("expected Left arrow to page back to 0, got %d", m.ChroniclePageOffset)
	}
	v104AssertFrame(t, "DeskChronicleFilter/120x36", m.RenderFrame(), 120, 36, false)

	// 7. Custom Birth overrides (Ctrl+E/Y/U/O/K) & character spawn verification.
	engFresh, err := sim.NewModernEngine(10409, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	mLaunch := NewModel(engFresh, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 10409})
	mLaunch.LaunchMode = modern.LaunchModeCustomBirth
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyCtrlE})
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	if mLaunch.LaunchReligion == "" || mLaunch.LaunchReligiosityIdx == 0 || mLaunch.LaunchRomantic == "" || mLaunch.LaunchStartingCashIdx == 0 {
		t.Fatalf("expected Custom Birth Ctrl shortcuts to populate overrides, got rel=%q obs=%d ori=%q cash=%d",
			mLaunch.LaunchReligion, mLaunch.LaunchReligiosityIdx, mLaunch.LaunchRomantic, mLaunch.LaunchStartingCashIdx)
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			mLaunch.Lang = lang
			mLaunch.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			v104AssertFrame(t, fmt.Sprintf("LaunchCustomOverrides/%s/%dx%d", lang, vp[0], vp[1]), mLaunch.RenderFrame(), vp[0], vp[1], false)
		}
	}
	mLaunch.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if mLaunch.HasModal("launch_fork") {
		t.Fatal("expected Enter on Custom Birth wizard to spawn character")
	}
	if pcNew, okP, _ := kernel.GetComponent[modern.PersonComponent](engFresh.State.Entities.Get(engFresh.State.ActiveActorID), engFresh.Components, modern.CompPerson); !okP || pcNew.ReligionID != mLaunch.LaunchReligion {
		t.Fatalf("expected spawned character ReligionID=%q, got %q", mLaunch.LaunchReligion, pcNew.ReligionID)
	}
}

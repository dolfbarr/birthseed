package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func v103KeyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func assertV103Frame(t *testing.T, label, frame string, width, height int, ascii bool) {
	t.Helper()
	if strings.Contains(frame, "{{") {
		t.Fatalf("%s contains unresolved template marker:\n%s", label, frame)
	}
	lines := strings.Split(frame, "\n")
	if len(lines) > height {
		t.Fatalf("%s height overflow: %d > %d", label, len(lines), height)
	}
	for i, ln := range lines {
		w := ansi.StringWidth(ln)
		if w > width {
			t.Fatalf("%s line %d width overflow: %d > %d (%q)", label, i+1, w, width, ansi.Strip(ln))
		}
	}
	if ascii {
		if bad, badRune := kit.HasNonASCIIChrome(frame); bad {
			t.Fatalf("%s ASCII mode emitted non-ASCII frame rune %q:\n%s", label, badRune, ansi.Strip(frame))
		}
	}
}

func buildV103PopulatedEngine(t *testing.T, seed uint64) *sim.Engine {
	t.Helper()

	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         34,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     2_500_000,
		StartingEducation:   88,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	eng.State.PendingInterrupts = nil

	// Advance 3 ticks so chronicle, markets, and monthly flows populate cleanly.
	for i := 0; i < 3; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}

	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)

	// Add a living parent and a deceased Memorial ancestor so Social + Memorial tests exercise real entities.
	addKin := func(nameEN, nameRU, relKind string, age int, alive bool) {
		ent := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: alive,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN),
				"ru": kernel.StrParam(nameRU),
			}),
		})
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:         nameEN,
			FullNameRU:         nameRU,
			AgeYears:           age,
			BiologicalSex:      modern.BioSexFemale,
			GenderIdentity:     modern.GenderWoman,
			ResidenceCityID:    pc.ResidenceCityID,
			ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: act.ID, To: ent.ID, Kind: relKind, Strength: 82, CreatedAt: 1})
	}
	addKin("Eleanor Mercer", "Элеонора Мерсер", kernel.RelGrandparent, 84, false)
	addKin("Clara Hayes", "Клара Хейс", kernel.RelParent, 61, true)

	// Buy an asset & heirloom watch for Pro Markets and EndScreen coverage.
	if mkts := eng.QueryMarkets("en", 60, 12); len(mkts.Equities) > 0 {
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mkts.Equities[0].MarketID, Millis: 2000})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy})
	}
	rawWatch, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "luxury_watch"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawWatch})
	for _, edge := range ws.Graph.Outgoing(act.ID, kernel.RelOwns) {
		if it := ws.Entities.Get(edge.To); it != nil && it.Kind == kernel.KindItem {
			rawHeir, _ := sim.MarshalPayload(sim.DesignateHeirloomPayload{ItemEntityID: it.ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDesignateHeirloom, Payload: rawHeir})
			break
		}
	}
	return eng
}

func clickPlainSubstring(t *testing.T, m *Model, frame string, rowHint int, target string) {
	t.Helper()
	lines := strings.Split(ansi.Strip(frame), "\n")
	if rowHint >= 0 && rowHint < len(lines) {
		if idx := strings.Index(lines[rowHint], target); idx >= 0 {
			col := ansi.StringWidth(lines[rowHint][:idx]) + 1
			_, _ = m.Update(tea.MouseMsg{X: col, Y: rowHint, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			return
		}
	}
	for y, ln := range lines {
		if idx := strings.Index(ln, target); idx >= 0 {
			col := ansi.StringWidth(ln[:idx]) + 1
			_, _ = m.Update(tea.MouseMsg{X: col, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
			return
		}
	}
	t.Fatalf("could not locate clickable %q in frame:\n%s", target, ansi.Strip(frame))
}

func TestV103HUDLine2PillsBWRepAndClickableDrawer(t *testing.T) {
	t.Parallel()

	eng := buildV103PopulatedEngine(t, 10301)
	specs := []struct {
		lang   string
		w, h   int
		ascii  bool
		repTok string
		bwTok  string
	}{
		{"en", 120, 36, false, "Reputation", "Load"},
		{"en", 100, 30, false, "Rep", "Load"},
		{"en", 80, 24, false, "Rep", ""},
		{"ru", 120, 36, false, "Репутация", "Нагр"},
		{"ru", 100, 30, false, "Реп.", "Нагр"},
		{"ru", 80, 24, false, "Реп.", ""},
		{"en", 80, 24, true, "Rep", ""},
	}
	for _, sp := range specs {
		m := NewModel(eng, Options{
			Lang:              sp.lang,
			ASCII:             sp.ascii,
			ForceColorUnicode: !sp.ascii,
			Width:             sp.w,
			Height:            sp.h,
		})
		m.CloseModal("launch_fork")
		frame := m.RenderFrame()
		label := fmt.Sprintf("hud-%s-%dx%d-ascii=%v", sp.lang, sp.w, sp.h, sp.ascii)
		assertV103Frame(t, label, frame, sp.w, sp.h, sp.ascii)
		lines := strings.Split(ansi.Strip(frame), "\n")
		if len(lines) < 3 {
			t.Fatalf("%s: expected >= 3 lines", label)
		}
		if !strings.Contains(lines[1], sp.repTok) {
			t.Fatalf("%s: HUD line 2 missing preserved rep %q: %q", label, sp.repTok, lines[1])
		}
		if sp.bwTok != "" && !strings.Contains(lines[1], sp.bwTok) {
			t.Fatalf("%s: HUD line 2 missing bandwidth %q: %q", label, sp.bwTok, lines[1])
		}
	}

	// Click HUD Line 2 Health & Load segments to open [W] Vital Status Inspector on matching tab.
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	frame := m.RenderFrame()
	if m.HasModal("status_inspector") {
		t.Fatal("expected ShowStatusModal=false initially")
	}
	clickPlainSubstring(t, m, frame, 1, "Health")
	if !m.HasModal("status_inspector") || m.StatusModalTab != 1 {
		t.Fatalf("expected clicking HUD Health segment to open StatusModal tab 1, got show=%v tab=%d", m.HasModal("status_inspector"), m.StatusModalTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	frame = m.RenderFrame()
	clickPlainSubstring(t, m, frame, 1, "Load")
	if !m.HasModal("status_inspector") || m.StatusModalTab != 3 {
		t.Fatalf("expected clicking HUD Load segment to open StatusModal tab 3, got show=%v tab=%d", m.HasModal("status_inspector"), m.StatusModalTab)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
}

func TestV103FooterAndToastParity(t *testing.T) {
	t.Parallel()

	eng := buildV103PopulatedEngine(t, 10302)
	for _, lang := range []string{"en", "ru"} {
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: vp[0], Height: vp[1]})
			m.CloseModal("launch_fork")
			toastMsg := "Auto-invested €420"
			if lang == "ru" {
				toastMsg = "Автоинвест €420"
			}
			m.SetToast(toastMsg, ToastInfo)
			frame := m.RenderFrame()
			assertV103Frame(t, fmt.Sprintf("footer-%s-%dx%d", lang, vp[0], vp[1]), frame, vp[0], vp[1], false)

			lines := strings.Split(ansi.Strip(frame), "\n")
			footerPlain := lines[len(lines)-1]
			if !strings.Contains(footerPlain, "[?]") {
				t.Fatalf("footer (%s %dx%d) missing [?]: %q", lang, vp[0], vp[1], footerPlain)
			}
			if vp[0] >= 100 && !strings.Contains(footerPlain, toastMsg) {
				t.Fatalf("footer (%s %dx%d) suppressed toast %q: %q", lang, vp[0], vp[1], toastMsg, footerPlain)
			}
			if lang == "ru" && vp[0] == 120 {
				if hintsW := ansi.StringWidth(m.tr("ui.footer.hints")); hintsW > 110 {
					t.Fatalf("RU ui.footer.hints too wide (%d > 110): %q", hintsW, m.tr("ui.footer.hints"))
				}
			}
		}
	}
}

func TestV103DeskThreePaneRailsAndDrawer(t *testing.T) {
	t.Parallel()

	eng := buildV103PopulatedEngine(t, 10303)
	for _, lang := range []string{"en", "ru"} {
		m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		m.CloseModal("launch_fork")
		frame := m.RenderFrame()
		assertV103Frame(t, "desk-closed-"+lang, frame, 120, 36, false)
		plain := ansi.Strip(frame)
		btnTok := "[I: Drawer]"
		if lang == "ru" {
			btnTok = "[I: Детали]"
		}
		if !strings.Contains(plain, btnTok) {
			t.Fatalf("expected About You header toggle %q in %s:\n%s", btnTok, lang, plain)
		}
		clickPlainSubstring(t, m, frame, -1, btnTok)
		if !m.ShowDrawer {
			t.Fatalf("expected clicking %q to open docked Inspect Drawer", btnTok)
		}

		// With ShowDrawer=true at 120x36, mainW >= 80 maintains 3 side-by-side panes.
		threePane := m.RenderFrame()
		assertV103Frame(t, "desk-3pane-"+lang, threePane, 120, 36, false)
		threePlain := ansi.Strip(threePane)
		for _, want := range []string{m.tr("ui.life.about"), m.tr("ui.life.journal"), m.tr("ui.drawer.title"), "[Esc]"} {
			if !strings.Contains(threePlain, want) {
				t.Fatalf("expected 3-pane %s desk to contain %q:\n%s", lang, want, threePlain)
			}
		}
		if !strings.Contains(threePlain, "┃ ") {
			t.Fatalf("expected 1-cell ┃ left-rail accents on %s Life Story cards", lang)
		}
	}

	mSmall := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 80, Height: 24})
	mSmall.CloseModal("launch_fork")
	smallFrame := mSmall.RenderFrame()
	assertV103Frame(t, "desk-80x24", smallFrame, 80, 24, false)
}

func TestV103MarketsCashflowSocialAndWorld(t *testing.T) {
	t.Parallel()

	eng := buildV103PopulatedEngine(t, 10304)

	// 1. Pro Markets pinned Selected Asset 3-line footer (EN & RU zero leak).
	for _, lang := range []string{"en", "ru"} {
		m := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
		m.CloseModal("launch_fork")
		m.ActiveTab = TabMarkets
		frame := m.RenderFrame()
		assertV103Frame(t, "pro-markets-"+lang, frame, 120, 36, false)
		plain := ansi.Strip(frame)
		if lang == "en" {
			for _, tok := range []string{"Selected:", "Div Yield:", "Beta:"} {
				if !strings.Contains(plain, tok) {
					t.Fatalf("expected EN Pro Markets pinned footer %q:\n%s", tok, plain)
				}
			}
		} else {
			for _, tok := range []string{"Выбрано:", "Див. дох.:", "Бета:"} {
				if !strings.Contains(plain, tok) {
					t.Fatalf("expected RU Pro Markets pinned footer %q:\n%s", tok, plain)
				}
			}
			for _, leak := range []string{"SBLOC", "Max LTV", "Call 70%"} {
				if strings.Contains(plain, leak) {
					t.Fatalf("unexpected English leak %q in RU Pro Markets frame:\n%s", leak, plain)
				}
			}
		}
	}

	// 2. Cashflow compact Y1 >= 13 hitbox & Light polarity render.
	mCF := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, ColorPolarity: string(PolarityLight), Width: 80, Height: 24})
	mCF.CloseModal("launch_fork")
	mCF.ActiveTab = TabCashflow
	cfFrame := mCF.RenderFrame()
	assertV103Frame(t, "cashflow-light-80x24", cfFrame, 80, 24, false)
	foundOut := false
	for _, pr := range mCF.paneRects {
		if pr.ID == "cashflow_out" {
			foundOut = true
			if pr.Y1 < 13 {
				t.Fatalf("expected compact cashflow_out Y1 >= 13, got %d", pr.Y1)
			}
		}
	}
	if !foundOut {
		t.Fatal("expected cashflow_out paneRect registered")
	}

	// 3. Social Memorial selected dossier + World current country + Relocation rail card.
	for _, lang := range []string{"en", "ru"} {
		soc := eng.QuerySocial(lang)
		mSoc := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		mSoc.CloseModal("launch_fork")
		mSoc.ActiveTab = TabSocial
		mSoc.SocialCursor = len(soc.Contacts) + len(soc.Peers)
		socFrame := mSoc.RenderFrame()
		assertV103Frame(t, "social-memorial-"+lang, socFrame, 120, 36, false)
		socPlain := ansi.Strip(socFrame)
		wantMem := "Memorial Dossier"
		if lang == "ru" {
			wantMem = "Памятное досье"
		}
		if !strings.Contains(socPlain, "†") || !strings.Contains(socPlain, wantMem) {
			t.Fatalf("expected † and %q in %s Social Memorial view:\n%s", wantMem, lang, socPlain)
		}

		mWorld := NewModel(eng, Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36})
		mWorld.CloseModal("launch_fork")
		mWorld.ActiveTab = TabWorld
		if w := eng.QueryWorld(lang); len(w.Cities) > 1 {
			mWorld.CityCursor = 1
		}
		wFrame := mWorld.RenderFrame()
		assertV103Frame(t, "world-"+lang, wFrame, 120, 36, false)
		wPlain := ansi.Strip(wFrame)
		wantReloc := "Relocation Target:"
		if lang == "ru" {
			wantReloc = "Цель переезда:"
		}
		if !strings.Contains(wPlain, wantReloc) {
			t.Fatalf("expected %q rail card in %s World view:\n%s", wantReloc, lang, wPlain)
		}
	}
}

func TestV103ModalsLaunchAndEndScreen(t *testing.T) {
	t.Parallel()

	eng := buildV103PopulatedEngine(t, 10305)

	// 1. ActionsHub dedicated ┃ Block Reason strip with footer hints intact.
	mHub := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 80, Height: 24})
	mHub.CloseModal("launch_fork")
	mHub.OpenActionsHub()
	mHub.HubNotice = "Action blocked due to insufficient liquid cash reserve"
	hubFrame := mHub.RenderFrame()
	assertV103Frame(t, "hub-80x24", hubFrame, 80, 24, false)
	hubLines := strings.Split(ansi.Strip(hubFrame), "\n")
	blockCount := 0
	for _, ln := range hubLines {
		if strings.Contains(ln, "┃ Action blocked") {
			blockCount++
		}
	}
	if blockCount != 1 {
		t.Fatalf("expected single-line ┃ Block Reason strip on 80x24 ActionsHub, got count=%d:\n%s", blockCount, ansi.Strip(hubFrame))
	}
	if !strings.Contains(ansi.Strip(hubFrame), mHub.tr("ui.hub.footer_compact")) {
		t.Fatalf("expected compact footer hints preserved alongside Block Reason strip:\n%s", ansi.Strip(hubFrame))
	}

	// 2. ActionPreview 5-zone layout: timed badge, outcomes, and non-destructive Toast.
	mPrev := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mPrev.CloseModal("launch_fork")
	jobs := eng.QueryCharacter("en").Careers
	if len(jobs) > 0 {
		raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: jobs[0].DefID})
		mPrev.queuePreview(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw})
		mPrev.SetToast("Preview ready", ToastInfo)
		prevFrame := mPrev.RenderFrame()
		assertV103Frame(t, "preview-120x36", prevFrame, 120, 36, false)
		prevPlain := ansi.Strip(prevFrame)
		if !strings.Contains(prevPlain, "Preview ready") {
			t.Fatalf("expected non-destructive Toast inside ActionPreview:\n%s", prevPlain)
		}
		if mPrev.ActivePreview != nil && mPrev.ActivePreview.DurationMonths > 0 && !strings.Contains(prevPlain, "◷") {
			t.Fatalf("expected ◷ timed badge inside timed ActionPreview:\n%s", prevPlain)
		}
	}

	// 3. LaunchScreen 2-column 186-country Explorer & [T]/[Ctrl+T] polarity toggle (preserving [V]).
	engLaunch, err := sim.NewModernEngine(10306, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	for _, lang := range []string{"en", "ru"} {
		mL := NewModel(engLaunch, Options{Lang: lang, ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 10306})
		lf := mL.RenderFrame()
		assertV103Frame(t, "launch-wide-"+lang, lf, 120, 36, false)
		lp := ansi.Strip(lf)
		if !strings.Contains(lp, mL.tr("ui.launch.region_label")) || !strings.Contains(lp, mL.tr("ui.launch.city_label")) {
			t.Fatalf("expected 2-column Launch Explorer in %s 120x36:\n%s", lang, lp)
		}
		if strings.Contains(strings.ToLower(lp), "scenarios") || strings.Contains(strings.ToLower(lp), "сценарии") {
			t.Fatalf("unexpected v1.6.0 scenario mode on v1.0.3 LaunchScreen:\n%s", lp)
		}
	}
	mL := NewModel(engLaunch, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 10306})
	_, _ = mL.Update(v103KeyRune('t'))
	if mL.ColorPolarity != PolarityDark {
		t.Fatalf("expected [t] in Random mode to cycle PolarityDark, got %q", mL.ColorPolarity)
	}
	_, _ = mL.Update(v103KeyRune('v'))
	if mL.IconMode != IconNerd {
		t.Fatalf("expected [v] in Random mode to preserve IconMode cycle -> IconNerd, got %v", mL.IconMode)
	}
	_, _ = mL.Update(tea.KeyMsg{Type: tea.KeyTab})
	_, _ = mL.Update(v103KeyRune('t'))
	if mL.LaunchSearchQuery != "t" || mL.ColorPolarity != PolarityDark {
		t.Fatalf("expected bare 't' in Sandbox to filter city search, got query=%q polarity=%q", mL.LaunchSearchQuery, mL.ColorPolarity)
	}
	_, _ = mL.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if mL.ColorPolarity != PolarityLight {
		t.Fatalf("expected [Ctrl+T] in Sandbox to cycle PolarityLight, got %q", mL.ColorPolarity)
	}

	// 4. EndScreen 2-column Key Moments left rail + Heirloom & Transfer across EN/RU/ASCII.
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	act.Alive = false
	for _, spec := range []struct {
		lang  string
		w, h  int
		ascii bool
	}{
		{"en", 120, 36, false},
		{"ru", 100, 30, false},
		{"en", 100, 30, true},
	} {
		mEnd := NewModel(eng, Options{
			Lang:              spec.lang,
			ASCII:             spec.ascii,
			ForceColorUnicode: !spec.ascii,
			Width:             spec.w,
			Height:            spec.h,
		})
		mEnd.CloseModal("launch_fork")
		mEnd.OpenModal("end_screen")
		ef := mEnd.RenderFrame()
		label := fmt.Sprintf("end-%s-%dx%d-ascii=%v", spec.lang, spec.w, spec.h, spec.ascii)
		assertV103Frame(t, label, ef, spec.w, spec.h, spec.ascii)
		ep := ansi.Strip(ef)
		wantKM := "Key Moments"
		wantHT := "Heirloom & Transfer"
		if spec.lang == "ru" {
			wantKM = "Ключевые события"
			wantHT = "Реликвии и передача"
		}
		if !strings.Contains(ep, wantKM) || !strings.Contains(ep, wantHT) {
			t.Fatalf("%s: expected %q and %q on EndScreen:\n%s", label, wantKM, wantHT, ep)
		}
	}
}

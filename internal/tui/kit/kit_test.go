package kit

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type stubModal struct {
	id          string
	title       string
	minimizable bool
	blocking    bool
	lastKey     string
	wheelCount  int
}

func (s *stubModal) ID() string            { return s.id }
func (s *stubModal) Title(_ string) string { return s.title }
func (s *stubModal) Minimizable() bool     { return s.minimizable }
func (s *stubModal) IsBlockingClock() bool { return s.blocking }
func (s *stubModal) HandleKey(msg tea.KeyMsg, _ *ModalContext) ModalAction {
	s.lastKey = msg.String()
	if msg.Type == tea.KeyEsc {
		return ModalAction{Kind: ModalClose}
	}
	return ModalAction{Kind: ModalContinue}
}

func (s *stubModal) HandleWheel(_ tea.MouseMsg, _ *ModalContext) bool {
	s.wheelCount++
	return true
}

func (s *stubModal) Render(w, h int, ctx *RenderContext) string {
	return RenderModalShell(ModalShell{
		Title:     s.title,
		BodyLines: []string{fmt.Sprintf("Modal %s", s.id)},
		Toast:     ctx.Toast,
		WideCap:   60,
	}, w, h, ctx)
}

func TestMathTextChromeAndSanitizeASCII(t *testing.T) {
	t.Parallel()

	if MinInt(3, 7) != 3 || MinInt(7, 3) != 3 {
		t.Fatal("MinInt mismatch")
	}
	if MaxInt(3, 7) != 7 || MaxInt(7, 3) != 7 {
		t.Fatal("MaxInt mismatch")
	}
	if ClampInt(-5, 0, 10) != 0 || ClampInt(15, 0, 10) != 10 || ClampInt(5, 0, 10) != 5 {
		t.Fatal("ClampInt mismatch")
	}
	if PickLang(true, "EN", "RU") != "RU" || PickLang(false, "EN", "RU") != "EN" {
		t.Fatal("PickLang mismatch")
	}

	if got := TruncateTail("abcdef", 0, true); got != "" {
		t.Fatalf("expected empty on maxW=0, got %q", got)
	}
	if got := TruncateTail("abcdef", 3, true); got != "..." {
		t.Fatalf("expected '...' on maxW=3 ASCII, got %q", got)
	}
	if got := TruncateTail("abcdef", 1, false); got != "." {
		t.Fatalf("expected '.' on maxW=1 Unicode, got %q", got)
	}
	if got := FitWidth("hi", 5, true); got != "hi   " {
		t.Fatalf("FitWidth pad mismatch: %q", got)
	}
	if got := FitWidth("abcdef", 4, true); got != "a..." {
		t.Fatalf("FitWidth truncate mismatch: %q", got)
	}
	if got := FitWidth("hi", 0, true); got != "" {
		t.Fatalf("FitWidth zero width mismatch: %q", got)
	}
	if got := ClampLine("abcdef", 0, true); got != "" {
		t.Fatalf("ClampLine zero width mismatch: %q", got)
	}
	if got := ClampFrame("abcd\nefgh\nijkl", 3, 2, true); got != "...\n..." {
		t.Fatalf("ClampFrame mismatch: %q", got)
	}
	if got := JoinLeftRight("Left", "Right", 0, true); got != "" {
		t.Fatalf("JoinLeftRight zero mismatch: %q", got)
	}
	if got := JoinLeftRight("Left", "", 3, true); got != "..." {
		t.Fatalf("JoinLeftRight empty right mismatch: %q", got)
	}
	if got := JoinLeftRight("Left", "Right", 15, true); ansi.StringWidth(got) != 15 {
		t.Fatalf("JoinLeftRight width mismatch: %d (%q)", ansi.StringWidth(got), got)
	}
	if got := JoinLeftRight("VeryLongLeft", "Right", 12, true); !strings.HasSuffix(got, "Right") || ansi.StringWidth(got) > 12 {
		t.Fatalf("JoinLeftRight truncation mismatch: %q", got)
	}
	if got := JoinLeftRight("VeryLongLeft", "VeryLongRight", 8, true); ansi.StringWidth(got) > 8 {
		t.Fatalf("JoinLeftRight tight fallback overflow: %q", got)
	}

	if WrapPlain("abc", 0) != nil {
		t.Fatal("WrapPlain width=0 should return nil")
	}
	wrapped := WrapPlain("Привет мир и длинное слово сверхлимита", 10)
	for _, ln := range wrapped {
		if ansi.StringWidth(ln) > 10 {
			t.Fatalf("WrapPlain overflow: %q", ln)
		}
	}
	_ = WrapPlain("Привет мир и длинное слово сверхлимита", 10)
	if empty := WrapPlain("", 10); len(empty) != 1 || empty[0] != "" {
		t.Fatalf("WrapPlain empty mismatch: %+v", empty)
	}

	// SanitizeASCIIFrame must strip all UI chrome while preserving ANSI SGR/OSC sequences, Cyrillic, diacritics, and currencies.
	styled := "\x1b]0;Title\x07\x1b[32m╭─ Москва · Zürich €100 ₽50 ← → ↑ ↓ ↔ ▲ ▼ ▶ ◀ ● ✕ ✓ † ⊘ ◷ ♥ ⚡ ≤ ≥ ≠ ≈ ‘a’ “b” «c» σ β °C m² … ▁▂▃▄▅▆▇█ ░ 󰋑 ⏸ ─╮\x1b[0m"
	san := SanitizeASCIIFrame(styled)
	if has, bad := HasNonASCIIChrome(san); has {
		t.Fatalf("SanitizeASCIIFrame leaked non-ASCII chrome rune %U (%q) in %q", bad, string(bad), ansi.Strip(san))
	}
	plainSan := ansi.Strip(san)
	for _, wantKeep := range []string{"Москва", "Zürich", "€100", "₽50"} {
		if !strings.Contains(plainSan, wantKeep) {
			t.Fatalf("SanitizeASCIIFrame stripped allowed content %q from %q", wantKeep, plainSan)
		}
	}
	if !strings.Contains(san, "\x1b[32m") || !strings.Contains(san, "\x1b]0;Title\x07") {
		t.Fatalf("SanitizeASCIIFrame stripped ANSI escapes: %q", san)
	}
	if SanitizeASCIIFrame("") != "" {
		t.Fatal("SanitizeASCIIFrame empty should return empty")
	}
	// Extra ranges (arrows, math, geometric, PUA planes, incomplete escape, invalid UTF-8).
	extra := SanitizeASCIIFrame("\x1b[1m↗ ∅ ⏻ ◆ ☀ ⬅ \U000F0001 \xff \x1b]")
	if has, bad := HasNonASCIIChrome(extra); has {
		t.Fatalf("SanitizeASCIIFrame leaked rune %U in extra", bad)
	}
}

func TestThemeModesPolaritiesAndNoColor(t *testing.T) {
	for _, mode := range []ColorMode{ColorModeDefault, ColorModeOkabeIto, ColorModeHighContrast} {
		for _, pol := range []ColorPolarity{PolarityAuto, PolarityDark, PolarityLight} {
			th := NewThemeWithOptions(ThemeOptions{
				ASCII:             mode == ColorModeDefault && pol == PolarityDark,
				ForceColorUnicode: true,
				ColorMode:         mode,
				Polarity:          pol,
			})
			if th.NoColor || th.ColorMode != mode || th.Polarity != pol {
				t.Fatalf("unexpected theme metadata for %s/%s: %+v", mode, pol, th)
			}
			if w := ansi.StringWidth(th.RuleLine(12)); w != 12 {
				t.Fatalf("RuleLine width mismatch: %d", w)
			}
			if th.RuleLine(0) != "" {
				t.Fatal("RuleLine(0) should be empty")
			}
			if w := ansi.StringWidth(th.FitWidth("hello", 8)); w != 8 {
				t.Fatalf("Theme.FitWidth mismatch: %d", w)
			}
			if w := ansi.StringWidth(th.ClampLine("hello world", 5)); w > 5 {
				t.Fatalf("Theme.ClampLine mismatch: %d", w)
			}
			if fr := th.ClampFrame("123456\n789", 4, 1); strings.Contains(fr, "\n") || ansi.StringWidth(fr) > 4 {
				t.Fatalf("Theme.ClampFrame mismatch: %q", fr)
			}
		}
	}

	if NormalizeColorMode("okabe_ito") != ColorModeOkabeIto || NormalizeColorMode("aaa") != ColorModeHighContrast || NormalizeColorMode("bogus") != ColorModeDefault {
		t.Fatal("NormalizeColorMode mismatch")
	}
	if NormalizeColorPolarity("DARK") != PolarityDark || NormalizeColorPolarity("light") != PolarityLight || NormalizeColorPolarity("other") != PolarityAuto {
		t.Fatal("NormalizeColorPolarity mismatch")
	}

	t.Setenv("NO_COLOR", "1")
	noCol := NewTheme(false, false)
	if !noCol.NoColor {
		t.Fatal("expected NoColor=true under NO_COLOR=1")
	}
	if noCol.Warning.GetItalic() == noCol.Positive.GetItalic() {
		t.Fatal("NO_COLOR Warning must be Italic to distinguish from Positive")
	}
	if noCol.Negative.GetUnderline() == noCol.Positive.GetUnderline() {
		t.Fatal("NO_COLOR Negative must be Underline to distinguish from Positive")
	}
	if !noCol.Critical.GetReverse() {
		t.Fatal("NO_COLOR Critical must be Reverse")
	}
	if noCol.Locked.GetFaint() {
		t.Fatal("NO_COLOR Locked must not rely on Faint")
	}

	t.Setenv("TERM", "dumb")
	dumb := NewTheme(false, false)
	if !dumb.ASCII || !dumb.NoColor {
		t.Fatal("TERM=dumb should enable both ASCII and NoColor")
	}
}

func TestIconsAndToasts(t *testing.T) {
	t.Parallel()

	nerd := IconsFor(IconNerd)
	for name, glyph := range map[string]string{
		"Play": nerd.Play, "Pause": nerd.Pause, "Health": nerd.Health, "Stress": nerd.Stress,
		"Education": nerd.Education, "Reputation": nerd.Reputation, "Cash": nerd.Cash,
		"TabLife": nerd.TabLife, "TabMoney": nerd.TabMoney, "TabWorld": nerd.TabWorld,
		"Good": nerd.Good, "Bad": nerd.Bad, "News": nerd.News, "Queue": nerd.Queue,
		"Opp": nerd.Opp, "Pin": nerd.Pin, "Lock": nerd.Lock, "Death": nerd.Death, "Bullet": nerd.Bullet,
	} {
		if !strings.HasSuffix(glyph, " ") {
			t.Fatalf("Nerd icon %s (%q) missing mandatory trailing space", name, glyph)
		}
	}
	asc := IconsFor(IconASCII)
	if asc.News != "* " || asc.Queue != "~ " || asc.Opp != "! " {
		t.Fatalf("ASCII icon drift: %+v", asc)
	}
	uni := IconsFor(IconUnicode)
	if uni.Good != "▲ " || uni.Bad != "▼ " {
		t.Fatalf("Unicode icons unexpected: %+v", uni)
	}
	if IconModeLabel(IconNerd, true) != "Nerd Fonts" || IconModeLabel(IconASCII, false) != "ASCII" || IconModeLabel(IconUnicode, true) != "Юникод" || IconModeLabel(IconUnicode, false) != "Unicode" {
		t.Fatal("IconModeLabel mismatch")
	}

	th := NewTheme(true, true)
	if RenderToastBanner(Toast{}, 40, th) != "" {
		t.Fatal("empty Toast banner must be empty")
	}
	for _, lv := range []ToastLevel{ToastInfo, ToastSuccess, ToastWarning, ToastError} {
		tt := Toast{Text: "Alert message", Level: lv}
		out := RenderToastBanner(tt, 24, th)
		if ansi.StringWidth(out) != 24 {
			t.Fatalf("Toast banner width mismatch for level %d: %d", lv, ansi.StringWidth(out))
		}
		if narrow := tt.Render(6, th); ansi.StringWidth(narrow) > 6 {
			t.Fatalf("narrow Toast overflow: %q", narrow)
		}
	}
}

func TestModalStackDockFrameAndShell(t *testing.T) {
	t.Parallel()

	transitions := 0
	stack := NewModalStack(func() { transitions++ })
	dock := NewMinimizedDock(func() { transitions++ })

	m1 := &stubModal{id: "m1", title: "First", minimizable: true, blocking: true}
	m2 := &stubModal{id: "m2", title: "Second", minimizable: false, blocking: false}
	stack.Push(m1)
	stack.Push(m2)
	stack.Push(m1) // dedup moves m1 to top
	if stack.Len() != 2 || stack.Top().ID() != "m1" || !stack.Has("m2") || stack.Has("missing") || !stack.HasBlockingClock() || len(stack.Items()) != 2 {
		t.Fatalf("unexpected stack state: len=%d top=%v", stack.Len(), stack.Top())
	}
	if poppedID := stack.PopByID("m2"); poppedID == nil || poppedID.ID() != "m2" || stack.Has("m2") {
		t.Fatalf("PopByID failed: %v", poppedID)
	}
	if stack.PopByID("nope") != nil {
		t.Fatal("PopByID missing should return nil")
	}
	if !stack.HasBlockingClock() {
		t.Fatal("m1 is blocking")
	}

	popped := stack.Pop()
	if popped == nil || popped.ID() != "m1" || stack.Top() != nil || stack.Pop() != nil || stack.HasBlockingClock() {
		t.Fatalf("Pop mismatch: popped=%v top=%v", popped, stack.Top())
	}
	dock.Park(popped)
	dock.Park(&stubModal{id: "m3", title: "Third", minimizable: true})
	dock.Park(popped) // dedup moves m1 back to front
	if dock.Len() != 2 || dock.Items()[0].ID() != "m1" {
		t.Fatalf("dock Park order unexpected: %+v", dock.Items())
	}
	if taken := dock.TakeByID("m1"); taken == nil || taken.ID() != "m1" {
		t.Fatalf("TakeByID failed: %v", taken)
	}
	if dock.Take(99) != nil || dock.TakeByID("missing") != nil {
		t.Fatal("out-of-range Take / missing TakeByID should return nil")
	}
	dock.RemoveByID("m3")
	if dock.Len() != 0 {
		t.Fatal("expected empty dock after RemoveByID")
	}
	dock.Park(&stubModal{id: "m4"})
	dock.Clear()
	stack.Push(m2)
	stack.Clear()
	if stack.Len() != 0 || dock.Len() != 0 || transitions < 7 {
		t.Fatalf("expected empty stack/dock after Clear, transitions=%d", transitions)
	}

	// RenderModalShell across 4 canonical viewports verifying bounds, non-destructive toast, and clickable buttons.
	th := NewTheme(false, true)
	for _, vp := range [][2]int{{80, 24}, {96, 28}, {120, 36}, {160, 48}} {
		hits := NewHitRegistry()
		panes := NewScrollTracker()
		clickedFooter := ""
		clickedHeader := false
		ctx := &RenderContext{
			Width: vp[0], Height: vp[1], Lang: "en", Theme: th, Hits: hits, Panes: panes,
			Toast: Toast{Text: "Validation warning banner", Level: ToastWarning},
		}
		frame := RenderModalShell(ModalShell{
			Title: "Test Shell",
			HeaderButtons: []ActionButton{
				{Label: "[Esc: Close]", Style: th.Muted, OnClick: func() tea.Cmd { clickedHeader = true; return nil }},
			},
			BodyLines: []string{"Body line 1", "Body line 2"},
			Toast:     ctx.Toast,
			FooterButtons: []ActionButton{
				{Label: "[Enter: Save]", Style: th.Positive, OnClick: func() tea.Cmd { clickedFooter = "save"; return nil }},
				{Label: "[Locked]", Style: th.Positive, Disabled: true, DisabledTag: " (x)", OnClick: func() tea.Cmd { clickedFooter = "locked"; return nil }},
			},
			FooterRight: "[Hints]",
			WideCap:     82,
			CompactCap:  76,
			Urgent:      vp[0] == 80,
		}, vp[0], vp[1], ctx)

		lines := strings.Split(frame, "\n")
		if len(lines) > vp[1] {
			t.Fatalf("%dx%d height overflow: %d", vp[0], vp[1], len(lines))
		}
		plain := ansi.Strip(frame)
		if !strings.Contains(plain, "[!] Validation warning") || !strings.Contains(plain, "[Enter: Save]") || !strings.Contains(plain, "[Locked] (x)") {
			t.Fatalf("%dx%d missing toast or footer button:\n%s", vp[0], vp[1], plain)
		}
		for y, ln := range lines {
			pln := ansi.Strip(ln)
			if idx := strings.Index(pln, "[Enter: Save]"); idx >= 0 {
				x := ansi.StringWidth(pln[:idx]) + 2
				_, ok := hits.Dispatch(x, y)
				if !ok || clickedFooter != "save" {
					t.Fatalf("footer hitbox miss at (%d,%d) ok=%v clicked=%q", x, y, ok, clickedFooter)
				}
			}
			if idx := strings.Index(pln, "[Esc: Close]"); idx >= 0 {
				x := ansi.StringWidth(pln[:idx]) + 2
				_, ok := hits.Dispatch(x, y)
				if !ok || !clickedHeader {
					t.Fatalf("header hitbox miss at (%d,%d) ok=%v", x, y, ok)
				}
			}
		}
	}
	if fmTiny := ComputeModalFrame(24, 18, 0, 0); fmTiny.BoxW < 20 || !fmTiny.Compact {
		t.Fatalf("tiny modal frame bounds unexpected: %+v", fmTiny)
	}
}

func TestHitsScrollTrackerSplitBadgesListsAndMeters(t *testing.T) {
	t.Parallel()

	hits := NewHitRegistry()
	topHit := false
	hits.Add(0, 0, 10, 5, func() tea.Cmd { return nil })
	hits.AddClamped(2, 2, 8, 4, 20, 20, func() tea.Cmd { topHit = true; return nil })
	hits.AddClamped(0, 0, 5, 5, 0, 10, func() tea.Cmd { return nil }) // invalid maxW ignored
	if len(hits.Regions()) != 2 {
		t.Fatalf("expected 2 regions, got %d", len(hits.Regions()))
	}
	if _, ok := hits.Dispatch(4, 3); !ok || !topHit {
		t.Fatal("expected topmost overlapping HitRegion to win")
	}
	if _, ok := hits.Dispatch(99, 99); ok {
		t.Fatal("expected miss outside hits")
	}
	hits.Clear()
	if hits.Len() != 0 || hits.Regions() != nil {
		t.Fatal("expected empty HitRegistry after Clear")
	}

	st := NewScrollTracker()
	off := st.EnsureCursorVisible("list_a", 0, 0, 0, 5)
	if off != 0 {
		t.Fatalf("expected initial offset 0, got %d", off)
	}
	st.RegisterRect("list_a", 0, 0, 30, 5, 10)
	if st.MaxOffset("list_a") != 10 {
		t.Fatalf("MaxOffset mismatch: %d", st.MaxOffset("list_a"))
	}
	if pr, ok := st.HitRect(5, 3); !ok || pr.ID != "list_a" {
		t.Fatalf("HitRect failed: ok=%v pr=%+v", ok, pr)
	}
	if _, ok := st.HitRect(99, 99); ok {
		t.Fatal("HitRect miss expected")
	}
	st.Scroll("list_a", 4, 10)
	if got := st.EnsureCursorVisible("list_a", 0, 0, 0, 5); got != 4 {
		t.Fatalf("wheel scroll snapped back to cursor! got offset %d, want 4", got)
	}
	if got := st.EnsureCursorVisible("list_a", 8, 8, 8, 5); got != 4 {
		t.Fatalf("expected offset 4 when row 8 is in [4..8], got %d", got)
	}
	if got := st.EnsureCursorVisible("list_a", 9, 9, 9, 5); got != 5 {
		t.Fatalf("expected offset 5 when cursor moves to 9, got %d", got)
	}
	if got := st.EnsureCursorVisible("list_a", 2, 2, 2, 5); got != 2 {
		t.Fatalf("expected offset 2 when cursor moves back up to 2, got %d", got)
	}
	if got := st.Scroll("list_a", 1, 0); got != 0 {
		t.Fatalf("Scroll with maxOff=0 must reset to 0, got %d", got)
	}
	st.ClearRects()
	st.ResetExcept(map[string]bool{"desk_story": true})
	if st.Offset("list_a") != 0 {
		t.Fatal("expected ResetExcept to drop list_a")
	}

	th := NewTheme(false, true)
	thASCII := NewTheme(true, true)

	// SplitPaneLayout wide and stacked.
	spWide := ComputeSplit(62, 50, 20, 20, 2, 50)
	if spWide.Stacked {
		t.Fatal("expected wide split not stacked")
	}
	joined := RenderSplitPane([]string{"Left", "Left2"}, []string{"Right"}, spWide, th)
	if !strings.Contains(joined, "Left") || !strings.Contains(joined, "Right") {
		t.Fatalf("RenderSplitPane wide unexpected: %q", joined)
	}
	spClamp := ComputeSplit(44, 10, 15, 25, 2, 30)
	if spClamp.LeftW != 15 || spClamp.RightW != 27 {
		t.Fatalf("ComputeSplit min clamp unexpected: %+v", spClamp)
	}
	spStack := ComputeSplit(40, 50, 20, 20, 2, 50)
	if !spStack.Stacked {
		t.Fatal("expected narrow split stacked")
	}
	stacked := RenderSplitPane([]string{"Top"}, []string{"Bottom"}, spStack, thASCII)
	if !strings.Contains(stacked, "---") {
		t.Fatalf("expected ASCII divider in stacked split: %q", stacked)
	}

	// TabStrip off-screen clipping + disabled tab.
	var tabHits int
	strip := RenderTabStrip([]TabItem{
		{Label: "Tab1", Active: true, OnClick: func() tea.Cmd { return nil }},
		{Label: "Dis", Disabled: true, OnClick: func() tea.Cmd { return nil }},
		{Label: "Tab3Offscreen", OnClick: func() tea.Cmd { return nil }},
	}, "  ", 15, th, func(_, x2 int, _ func() tea.Cmd) {
		if x2 >= 15 {
			t.Fatalf("RenderTabStrip hitbox exceeded maxW=15: x2=%d", x2)
		}
		tabHits++
	})
	if ansi.StringWidth(strip) > 15 || tabHits != 1 {
		t.Fatalf("RenderTabStrip overflow or hit mismatch: %q hits=%d", strip, tabHits)
	}

	// RenderBadge all tones.
	for _, tc := range []struct {
		tone BadgeTone
		txt  string
	}{
		{BadgeDefault, "DEF"},
		{BadgeOK, "OK"},
		{BadgeWarn, "WARN"},
		{BadgeCrit, "ALERT"},
		{BadgeMuted, "MUTED"},
		{BadgeAccent, "ACC"},
	} {
		r, cw := RenderBadge(tc.txt, tc.tone, th)
		if cw != ansi.StringWidth(r) || cw == 0 {
			t.Fatalf("RenderBadge tone %v mismatch: cw=%d", tc.tone, cw)
		}
	}

	// ScrollablePane with rail, hits, and ASCII clamp.
	paneStr, pHits, pMax, pAct := RenderScrollablePane(ScrollablePane{
		ID:       "p_test",
		Width:    20,
		Height:   3,
		Lines:    []string{"L0", "L1", "L2 very long line overflowing width", "L3", "L4"},
		Offset:   1,
		ShowRail: true,
		Hits: []PaneHit{
			{LineIdx: 0, X1: 0, X2: 5, Target: func() tea.Cmd { return nil }},
			{LineIdx: 2, X1: 0, X2: 100, Target: func() tea.Cmd { return nil }},
			{LineIdx: 2, X1: 0, X2: 5, Target: nil},
		},
	}, thASCII)
	if pMax != 2 || pAct != 1 || len(pHits) != 1 || pHits[0].Y1 != 1 {
		t.Fatalf("RenderScrollablePane unexpected: max=%d act=%d hits=%+v\n%s", pMax, pAct, pHits, paneStr)
	}
	if emptyPane, _, _, _ := RenderScrollablePane(ScrollablePane{Width: 0, Height: 3}, th); emptyPane != "" {
		t.Fatal("zero width ScrollablePane should return empty")
	}

	// SelectableList keeps selected disabled row styled with Selected!
	listOut, lHits, _, _ := RenderSelectableList(SelectableListConfig{
		ID:      "sel_list",
		Width:   30,
		Height:  4,
		Cursor:  0,
		Focused: true,
		Items: []SelectableListItem{
			{Title: "Locked Choice", Subtitle: "Sub", Disabled: true, DisabledTag: " [Locked]", OnClick: func() tea.Cmd { return nil }},
			{Title: "Open Choice", OnClick: func() tea.Cmd { return nil }},
		},
	}, th, st)
	if !strings.Contains(ansi.Strip(listOut), "> Locked Choice [Locked]") || len(lHits) != 3 {
		t.Fatalf("SelectableList unexpected output:\n%s hits=%d", ansi.Strip(listOut), len(lHits))
	}

	// SettingRow kinds.
	sr := RenderSettingRow(SettingRowSpec{Label: "Opt", Value: "Val", Selected: true, Kind: SettingCycle}, 10, 12, 24, th)
	srT := RenderSettingRow(SettingRowSpec{Label: "Chk", Value: "On", Checked: true, Kind: SettingToggle}, 10, 12, 24, th)
	srD := RenderSettingRow(SettingRowSpec{Label: "Act", Value: "", Disabled: true, Kind: SettingAction}, 10, 12, 24, th)
	if !strings.Contains(ansi.Strip(sr), "< Val >") || !strings.Contains(ansi.Strip(srT), "[x]") || ansi.StringWidth(srD) == 0 {
		t.Fatalf("RenderSettingRow unexpected: %q | %q | %q", ansi.Strip(sr), ansi.Strip(srT), ansi.Strip(srD))
	}

	// KV, Bullet, KVGrid2Col (wide and stacked < 54), RailCard (wide and narrow fallback).
	kvWide := RenderKVGrid2Col([]KVItem{
		{Label: "A:", Value: "1"},
		{Label: "B", Value: "Very long wrapped value spanning columns cleanly", ValueStyle: th.Positive, HasStyle: true},
	}, 60, th.Label, th.Value, false)
	kvNarrow := RenderKVGrid2Col([]KVItem{{Label: "Key", Value: "Long value forcing stacked wrap"}}, 20, th.Label, th.Value, true)
	bullets := RenderWrappedBullet("* ", "Bullet body text wrapping cleanly", 16, th.Badge, th.Value)
	bulletsTiny := RenderWrappedBullet("* ", "Tiny", 4, th.Badge, th.Value)
	if len(kvWide) == 0 || len(kvNarrow) < 2 || len(bullets) < 2 || len(bulletsTiny) == 0 {
		t.Fatalf("KV/Bullet layout unexpected: wide=%d narrow=%d b=%d bt=%d", len(kvWide), len(kvNarrow), len(bullets), len(bulletsTiny))
	}
	if card := RenderRailCard("Title", []string{"Body line", "", "\x1b[32mColored line"}, 24, th.RailPositive, th.PanelTitle, true); len(card) < 4 {
		t.Fatalf("RenderRailCard ASCII unexpected: %+v", card)
	}
	if cardTiny := RenderRailCard("Title", []string{"Body"}, 3, th.RailPositive, th.PanelTitle, true); len(cardTiny) < 2 {
		t.Fatalf("RenderRailCard tiny unexpected: %+v", cardTiny)
	}

	// Meters (Unicode, ASCII, NoColor), gauges, sparklines.
	noColorTh := Theme{NoColor: true, Positive: lipgloss.NewStyle(), Warning: lipgloss.NewStyle(), Negative: lipgloss.NewStyle(), Badge: lipgloss.NewStyle()}
	if mPos := RenderMeter(0.5, 6, noColorTh, "positive"); mPos != "===---" {
		t.Fatalf("NoColor positive meter mismatch: %q", mPos)
	}
	if mWarn := RenderMeter(0.5, 6, noColorTh, "warning"); mWarn != "~~~---" {
		t.Fatalf("NoColor warning meter mismatch: %q", mWarn)
	}
	if mNeg := RenderMeter(0.5, 6, noColorTh, "negative"); mNeg != "!!!---" {
		t.Fatalf("NoColor negative meter mismatch: %q", mNeg)
	}
	if mUni := ansi.Strip(RenderMeter(0.67, 10, th, "default")); ansi.StringWidth(mUni) != 10 {
		t.Fatalf("Unicode RenderMeter width mismatch: %d", ansi.StringWidth(mUni))
	}
	if mAsc := ansi.Strip(RenderMeter(-1, 6, thASCII, "positive")); mAsc != "------" {
		t.Fatalf("ASCII clamped RenderMeter mismatch: %q", mAsc)
	}
	if MeterBandTag("negative", false) != "[HIGH]" || MeterBandTag("warning", true) != "[ВНИМ]" || MeterBandTag("positive", false) != "[OK]" || MeterBandTag("other", false) != "" {
		t.Fatal("MeterBandTag mismatch")
	}
	if g := RenderGauge4(50, true); g != "##.." {
		t.Fatalf("RenderGauge4 ASCII mismatch: %q", g)
	}
	if sp := RenderSparklineInt64([]int64{10, 20, 30}, 5, true); ansi.StringWidth(sp) != 5 {
		t.Fatalf("RenderSparklineInt64 width mismatch: %q", sp)
	}
	if spTrim := RenderSparklineInt64([]int64{1, 2, 3, 4, 5}, 3, false); ansi.StringWidth(spTrim) != 3 {
		t.Fatalf("RenderSparklineInt64 trim mismatch: %q", spTrim)
	}
	if fr := RenderFixedRangeSpark([]int64{0, 5000, 10000}, 5, true, true); ansi.StringWidth(fr) != 5 {
		t.Fatalf("RenderFixedRangeSpark fixed width mismatch: %q", fr)
	}
	if frVar := RenderFixedRangeSpark([]int64{10, 25, 5}, 5, false, false); ansi.StringWidth(frVar) != 5 {
		t.Fatalf("RenderFixedRangeSpark variable width mismatch: %q", frVar)
	}
	if frEmpty := RenderFixedRangeSpark(nil, 4, true, false); ansi.StringWidth(frEmpty) != 4 {
		t.Fatalf("RenderFixedRangeSpark empty width mismatch: %q", frEmpty)
	}
	if FormatDeltaPct(2.5) != "+2.5%" || FormatDeltaPct(-1.2) != "-1.2%" || FormatDeltaPct(0) != " 0.0%" {
		t.Fatal("FormatDeltaPct mismatch")
	}
}

func relLumHex(hex string) float64 {
	s := strings.TrimPrefix(hex, "#")
	r, _ := strconv.ParseUint(s[0:2], 16, 8)
	g, _ := strconv.ParseUint(s[2:4], 16, 8)
	b, _ := strconv.ParseUint(s[4:6], 16, 8)
	ch := func(v uint64) float64 {
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(r) + 0.7152*ch(g) + 0.0722*ch(b)
}

func contrastRatioHex(fg, bg string) float64 {
	l1 := relLumHex(fg)
	l2 := relLumHex(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestStitchPaletteContrastAndSurfacePainting(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		mode   ColorMode
		minReq float64
	}{
		{ColorModeDefault, 4.5},
		{ColorModeOkabeIto, 4.5},
		{ColorModeHighContrast, 7.0},
	} {
		pal := resolvePalette(tc.mode)
		checkPair := func(name, fg, bg string) {
			t.Helper()
			if r := contrastRatioHex(fg, bg); r < tc.minReq {
				t.Fatalf("mode=%s pair %s (%s on %s) contrast %.2f < %.1f", tc.mode, name, fg, bg, r, tc.minReq)
			}
		}
		for _, pair := range [][3]string{
			{"text/surfaceL", pal.textL.TrueColor, pal.surfaceL.TrueColor},
			{"text/surfaceD", pal.textD.TrueColor, pal.surfaceD.TrueColor},
			{"label/chromeL", pal.labelL.TrueColor, pal.chromeL.TrueColor},
			{"label/chromeD", pal.labelD.TrueColor, pal.chromeD.TrueColor},
			{"muted/chromeL", pal.mutedL.TrueColor, pal.chromeL.TrueColor},
			{"muted/chromeD", pal.mutedD.TrueColor, pal.chromeD.TrueColor},
			{"pos/chromeL", pal.posL.TrueColor, pal.chromeL.TrueColor},
			{"warn/chromeL", pal.warnL.TrueColor, pal.chromeL.TrueColor},
			{"neg/chromeL", pal.negL.TrueColor, pal.chromeL.TrueColor},
			{"accent/chromeL", pal.accentL.TrueColor, pal.chromeL.TrueColor},
			{"locked/surfaceL", pal.lockedL.TrueColor, pal.surfaceL.TrueColor},
			{"locked/surfaceD", pal.lockedD.TrueColor, pal.surfaceD.TrueColor},
			{"pos/surfaceL", pal.posL.TrueColor, pal.surfaceL.TrueColor},
			{"pos/surfaceD", pal.posD.TrueColor, pal.surfaceD.TrueColor},
			{"warn/surfaceL", pal.warnL.TrueColor, pal.surfaceL.TrueColor},
			{"warn/surfaceD", pal.warnD.TrueColor, pal.surfaceD.TrueColor},
			{"neg/surfaceL", pal.negL.TrueColor, pal.surfaceL.TrueColor},
			{"neg/surfaceD", pal.negD.TrueColor, pal.surfaceD.TrueColor},
			{"accent/surfaceL", pal.accentL.TrueColor, pal.surfaceL.TrueColor},
			{"accent/surfaceD", pal.accentD.TrueColor, pal.surfaceD.TrueColor},
			{"sel/selBgL", pal.selFgL.TrueColor, pal.selBgL.TrueColor},
			{"sel/selBgD", pal.selFgD.TrueColor, pal.selBgD.TrueColor},
			{"pillOK/L", pal.posL.TrueColor, pal.pillOkBgL.TrueColor},
			{"pillOK/D", pal.posD.TrueColor, pal.pillOkBgD.TrueColor},
			{"pillWarn/L", pal.warnL.TrueColor, pal.pillWarnBgL.TrueColor},
			{"pillWarn/D", pal.warnD.TrueColor, pal.pillWarnBgD.TrueColor},
			{"pillCrit/L", pal.critFgL.TrueColor, pal.critBgL.TrueColor},
			{"pillCrit/D", pal.critFgD.TrueColor, pal.critBgD.TrueColor},
		} {
			checkPair(pair[0], pair[1], pair[2])
		}
		if pal.surfaceL.ANSI256 == "" || pal.surfaceD.ANSI256 == "" || pal.chromeL.ANSI256 == "" || pal.chromeD.ANSI256 == "" {
			t.Fatalf("mode=%s missing ANSI256 surface/chrome fallbacks", tc.mode)
		}
	}

	// Verify SGR reset parser + paintLinesWithBG preserve nested backgrounds and restore surface BG after resets.
	if !sgrResetsBackground("") || !sgrResetsBackground("0") || !sgrResetsBackground("39;49") || sgrResetsBackground("48;2;49;10;20") || sgrResetsBackground("42") || sgrResetsBackground("101") || !sgrResetsBackground("38;5;49;49") {
		t.Fatal("sgrResetsBackground classification mismatch")
	}
	painted := paintLinesWithBG("A\x1b[0mB\x1b[48;2;30;41;59mSel\x1b[0mC\x1b[38;2;1;2;3", "\x1b[48;2;15;23;42m")
	if !strings.HasPrefix(painted, "\x1b[48;2;15;23;42mA\x1b[0m\x1b[48;2;15;23;42mB") || !strings.HasSuffix(painted, "\x1b[0m") {
		t.Fatalf("paintLinesWithBG unexpected sequence: %q", painted)
	}
	if got := paintLinesWithBG("plain", ""); got != "plain" {
		t.Fatalf("paintLinesWithBG empty seq mismatch: %q", got)
	}

	th := NewThemeWithOptions(ThemeOptions{ForceColorUnicode: true, Polarity: PolarityDark})
	if ansi.StringWidth(th.PaintChromeLine("HUD", 20)) != 20 {
		t.Fatal("PaintChromeLine width mismatch")
	}
	if p := th.RenderPanel(24, 5, "Body"); lipgloss.Width(p) != 26 || lipgloss.Height(p) != 7 {
		t.Fatalf("RenderPanel dims mismatch: w=%d h=%d", lipgloss.Width(p), lipgloss.Height(p))
	}
	if d := th.RenderDrawer(26, 6, "Inspect"); lipgloss.Width(d) != 28 || lipgloss.Height(d) != 8 {
		t.Fatalf("RenderDrawer dims mismatch: w=%d h=%d", lipgloss.Width(d), lipgloss.Height(d))
	}
	if m := th.RenderModalSurface(30, 1, 2, true, "Alert"); lipgloss.Width(m) != 32 {
		t.Fatalf("RenderModalSurface width mismatch: %d", lipgloss.Width(m))
	}
	if bgEscapeSeq(nil) != "" {
		t.Fatal("bgEscapeSeq(nil) should be empty")
	}
}

func TestModalStackPushSorted(t *testing.T) {
	t.Parallel()

	transitions := 0
	st := NewModalStack(func() { transitions++ })
	prio := func(id string) int {
		switch id {
		case "low":
			return 1
		case "mid":
			return 5
		case "high":
			return 10
		default:
			return 0
		}
	}

	st.PushSorted(&stubModal{id: "high"}, prio)
	st.PushSorted(&stubModal{id: "low"}, prio)
	st.PushSorted(&stubModal{id: "mid"}, prio)
	st.PushSorted(&stubModal{id: "mid"}, prio) // dedup

	items := st.Items()
	if len(items) != 3 || items[0].ID() != "low" || items[1].ID() != "mid" || items[2].ID() != "high" {
		t.Fatalf("unexpected priority order: %+v", items)
	}
	if st.Top().ID() != "high" {
		t.Fatalf("expected high on top, got %q", st.Top().ID())
	}
	// Fallback nil priority behaves like LIFO Push.
	st.PushSorted(&stubModal{id: "fallback"}, nil)
	if st.Top().ID() != "fallback" {
		t.Fatalf("expected fallback on top with nil priority, got %q", st.Top().ID())
	}
	st.PushSorted(nil, prio)
	if transitions != 5 {
		t.Fatalf("expected 5 transitions, got %d", transitions)
	}
}

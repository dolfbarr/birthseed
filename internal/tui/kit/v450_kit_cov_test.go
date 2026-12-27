package kit

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestV450HitRegistryAndScrollTrackerNilAndEdgeGuards(t *testing.T) {
	t.Parallel()

	// Nil HitRegistry safety.
	var nilHits *HitRegistry
	nilHits.Clear()
	nilHits.Add(0, 0, 1, 1, func() tea.Cmd { return nil })
	nilHits.AddClamped(0, 0, 1, 1, 10, 10, func() tea.Cmd { return nil })
	if cmd, ok := nilHits.Dispatch(0, 0); ok || cmd != nil {
		t.Fatalf("nil Dispatch = (%v, %v), want (nil, false)", cmd, ok)
	}
	if nilHits.Len() != 0 || nilHits.Regions() != nil {
		t.Fatalf("nil Len/Regions unexpected")
	}

	// Inverted AddClamped bounds after clamping and nil-action region dispatch.
	hr := NewHitRegistry()
	hr.AddClamped(20, 20, 30, 30, 10, 10, func() tea.Cmd { return nil })
	if hr.Len() != 0 {
		t.Fatalf("out-of-bounds AddClamped should not register, got %d", hr.Len())
	}
	hr.regions = append(hr.regions, HitRegion{X1: 1, Y1: 1, X2: 3, Y2: 3, Action: nil})
	if cmd, ok := hr.Dispatch(2, 2); !ok || cmd != nil {
		t.Fatalf("nil-action region Dispatch = (%v, %v), want (nil, true)", cmd, ok)
	}

	// Nil ScrollTracker safety.
	var nilScroll *ScrollTracker
	if nilScroll.Offset("a") != 0 || nilScroll.MaxOffset("a") != 0 {
		t.Fatal("nil ScrollTracker Offset/MaxOffset must be 0")
	}
	nilScroll.SetOffset("a", 5)
	if nilScroll.Scroll("a", 2, 10) != 0 {
		t.Fatal("nil ScrollTracker Scroll must return 0")
	}
	nilScroll.ClearRects()
	nilScroll.RegisterRect("a", 0, 0, 5, 5, 10)
	if _, ok := nilScroll.HitRect(1, 1); ok {
		t.Fatal("nil ScrollTracker HitRect must return false")
	}
	if nilScroll.EnsureCursorVisible("a", 0, 0, 1, 5) != 0 {
		t.Fatal("nil ScrollTracker EnsureCursorVisible must return 0")
	}
	nilScroll.ResetExcept(map[string]bool{"a": true})

	// Zero-value ScrollTracker initializes maps lazily and handles negative/zero clamps.
	st := &ScrollTracker{}
	st.SetOffset("pane", -5)
	if st.Offset("pane") != 0 {
		t.Fatalf("negative SetOffset should clamp to 0, got %d", st.Offset("pane"))
	}
	st.RegisterRect("pane", 0, 0, 10, 5, 4)
	if st.MaxOffset("pane") != 4 {
		t.Fatalf("MaxOffset = %d, want 4", st.MaxOffset("pane"))
	}
	if off := st.EnsureCursorVisible("pane", 1, 0, 1, 0); off != 0 {
		t.Fatalf("viewH<=0 EnsureCursorVisible = %d, want 0", off)
	}
	if off := st.EnsureCursorVisible("pane", 2, 3, 6, 4); off != 3 {
		t.Fatalf("EnsureCursorVisible scroll down = %d, want 3", off)
	}
	if st.Scroll("pane", 5, 0) != 0 {
		t.Fatal("Scroll with maxOffset<=0 must reset offset to 0")
	}
	st.ResetExcept(map[string]bool{})
	if st.Offset("pane") != 0 || st.MaxOffset("pane") != 0 {
		t.Fatal("ResetExcept should drop unkept panes")
	}
}

func TestV450ModalStackAndMinimizedDockGuardsAndNilCtxShell(t *testing.T) {
	t.Parallel()

	var nilStack *ModalStack
	nilStack.Push(nil)
	nilStack.PushSorted(nil, nil)
	if nilStack.Pop() != nil || nilStack.PopByID("x") != nil || nilStack.Top() != nil {
		t.Fatal("nil ModalStack must return nil")
	}
	if nilStack.Len() != 0 || nilStack.Has("x") || nilStack.Items() != nil || nilStack.HasBlockingClock() {
		t.Fatal("nil ModalStack queries must be empty/false")
	}
	nilStack.Clear()

	ms := NewModalStack(nil)
	if ms.Items() != nil {
		t.Fatal("empty ModalStack Items must be nil")
	}
	ms.Clear()
	if ms.Has("") || ms.PopByID("") != nil {
		t.Fatal("empty ID queries must return false/nil")
	}

	var nilDock *MinimizedDock
	nilDock.Park(nil)
	if nilDock.Take(0) != nil || nilDock.TakeByID("x") != nil || nilDock.Items() != nil || nilDock.Len() != 0 {
		t.Fatal("nil MinimizedDock must return nil/0")
	}
	nilDock.Clear()

	dock := NewMinimizedDock(nil)
	if dock.TakeByID("") != nil || dock.Items() != nil {
		t.Fatal("empty MinimizedDock queries must return nil")
	}
	dock.Clear()

	// RenderModalShell with nil RenderContext must fall back to default theme cleanly.
	out := RenderModalShell(ModalShell{
		Title:     "Nil Ctx Modal",
		BodyLines: []string{"Body line"},
		FooterButtons: []ActionButton{
			{Label: "[Esc] Close", Style: NewTheme(false, true).Muted},
		},
		FooterRight: "1/1",
	}, 72, 18, nil)
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "Nil Ctx Modal") || !strings.Contains(plain, "Body line") {
		t.Fatalf("unexpected RenderModalShell(nil ctx) output:\n%s", plain)
	}
}

func TestV450TextSanitizeEscapeSequencesAndWrapCacheEviction(t *testing.T) {
	t.Parallel()

	// Long string bypasses WrapPlain cache; also exercise cache eviction past 1024 entries.
	longStr := strings.Repeat("word ", 260) // > 1024 bytes
	wrappedLong := WrapPlain(longStr, 20)
	if len(wrappedLong) < 10 {
		t.Fatalf("expected long string to wrap into >=10 lines, got %d", len(wrappedLong))
	}
	for i := 0; i < wrapPlainCacheMaxEntries+8; i++ {
		lines := WrapPlain(fmt.Sprintf("cache-evict-probe-%d", i), 12)
		if len(lines) == 0 {
			t.Fatalf("WrapPlain empty at %d", i)
		}
	}

	// SanitizeASCIIFrame covering invalid UTF-8, escape sequences (CSI, OSC BEL, OSC ST, 2-byte, truncated),
	// and every non-ASCII chrome category (box drawing, block elements, arrows, math, technical, geometric,
	// dingbats, misc symbols+arrows, BMP/Plane15/Plane16 PUA, degree/nbsp).
	samples := []struct {
		name string
		in   string
		want string
	}{
		{"invalid-utf8", "a\xffb", "a?b"},
		{"trailing-esc", "abc\x1b", "abc\x1b"},
		{"unterminated-csi", "a\x1b[31", "a\x1b[31"},
		{"osc-bel", "\x1b]0;title\x07ok", "\x1b]0;title\x07ok"},
		{"osc-st", "\x1b]0;title\x1b\\ok", "\x1b]0;title\x1b\\ok"},
		{"osc-unterminated", "\x1b]0;title", "\x1b]0;title"},
		{"two-byte-esc", "\x1bMok", "\x1bMok"},
		{"degree-nbsp", "45°\u00a0C", "45  C"},
		{"unmapped-box", "\u2570", "+"},
		{"unmapped-block", "\u2590", "#"},
		{"unmapped-arrow", "\u21c0", "*"},
		{"pua-bmp", "\ue001", " "},
		{"pua-plane15", "\U000f0001", " "},
		{"pua-plane16", "\U00100001", " "},
		{"math-op", "\u2200", "*"},
		{"tech-sym", "\u231a", "*"},
		{"geom-shape", "\u25c8", "*"},
		{"dingbat", "\u2605", "*"},
		{"misc-arrow", "\u2b50", "*"},
	}
	for _, tc := range samples {
		got := SanitizeASCIIFrame(tc.in)
		if got != tc.want {
			t.Errorf("%s: SanitizeASCIIFrame(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}

	// Verify HasNonASCIIChrome detects every unicode range in isASCIIChromeRune.
	for _, r := range []rune{'\u2200', '\u231a', '\u2570', '\u2590', '\u25c8', '\u2605', '\u2b50', '\ue001', '\U000f0001', '\U00100001'} {
		ok, found := HasNonASCIIChrome("x" + string(r) + "y")
		if !ok || found != r {
			t.Errorf("HasNonASCIIChrome(%U) = (%v, %U), want (true, %U)", r, ok, found, r)
		}
	}
}

func TestV450LayoutPrimitivesAndThemeToastEdges(t *testing.T) {
	t.Parallel()

	th := NewTheme(false, true)
	thASCII := NewTheme(true, true)
	thNoColor := NewTheme(false, false)

	// Theme surface/chrome paint edge cases and sgrResetsBackground variants.
	if bgEscapeSeq(nil) != "" {
		t.Fatal("bgEscapeSeq(nil) must be empty")
	}
	if !sgrResetsBackground("") || !sgrResetsBackground("0") || !sgrResetsBackground("49") {
		t.Fatal("expected reset SGR codes to return true")
	}
	if sgrResetsBackground("7") {
		t.Fatal("reverse video SGR 7 must not report bg reset")
	}
	if sgrResetsBackground("48;5;236") || sgrResetsBackground("48;2;10;20;30") || sgrResetsBackground("42") || sgrResetsBackground("100") {
		t.Fatal("explicit background SGR codes must not report bg reset")
	}
	if got := thNoColor.PaintSurface("hello"); got != "hello" {
		t.Fatalf("NoColor PaintSurface = %q, want hello", got)
	}
	if got := thNoColor.PaintChromeLine("hi", 5); got != "hi   " {
		t.Fatalf("NoColor PaintChromeLine = %q, want padded hi", got)
	}

	// Toast narrow width (< 10).
	narrowToast := Toast{Text: "Saved successfully", Level: ToastSuccess}.Render(8, thASCII)
	if w := ansi.StringWidth(narrowToast); w > 8 || w == 0 {
		t.Fatalf("narrow Toast width = %d, want 1..8", w)
	}

	// ComputeSplit negative gutter + rw < minRight adjustment.
	sm := ComputeSplit(40, 80, 10, 20, -2, 30)
	if sm.Stacked || sm.Gutter != 0 || sm.RightW != 20 || sm.LeftW != 20 {
		t.Fatalf("ComputeSplit adjustment unexpected: %+v", sm)
	}

	// RenderActionBar maxW<=0 and horizontal truncation break.
	if got := RenderActionBar([]ActionButton{{Label: "A"}}, " ", 0, th, nil); got != "" {
		t.Fatalf("RenderActionBar(maxW=0) = %q, want empty", got)
	}
	barOut := RenderActionBar([]ActionButton{
		{Label: "FirstButton", Style: th.Value},
		{Label: "SecondButton", Style: th.Value},
	}, " ", 8, th, nil)
	if ansi.StringWidth(barOut) > 8 {
		t.Fatalf("RenderActionBar overflowed maxW=8: %q", barOut)
	}

	// RenderTabStrip maxW<=0 and disabled tab styling.
	if got := RenderTabStrip([]TabItem{{Label: "T"}}, " ", 0, th, nil); got != "" {
		t.Fatalf("RenderTabStrip(maxW=0) = %q, want empty", got)
	}
	tabs := RenderTabStrip([]TabItem{
		{Label: "Active", Active: true},
		{Label: "Locked", Disabled: true},
		{Label: "Overflow", Active: false},
	}, " ", 16, th, nil)
	if !strings.Contains(ansi.Strip(tabs), "Active") {
		t.Fatalf("RenderTabStrip missing Active: %q", ansi.Strip(tabs))
	}

	// RenderScrollablePane edge cases: zero dims, nil target hit, non-rail clamping, padRightExact over/exact.
	if out, hits, mo, ao := RenderScrollablePane(ScrollablePane{Width: 0, Height: 4}, th); out != "" || hits != nil || mo != 0 || ao != 0 {
		t.Fatalf("zero-width RenderScrollablePane unexpected: %q %v %d %d", out, hits, mo, ao)
	}
	outNoRail, relHits, mo, ao := RenderScrollablePane(ScrollablePane{
		Width:    10,
		Height:   2,
		Lines:    []string{"0123456789ABCDEF", "ok"},
		Hits:     []PaneHit{{LineIdx: 0, Target: nil}, {LineIdx: 1, X1: 0, X2: 5, Target: func() tea.Cmd { return nil }}},
		ShowRail: false,
	}, thASCII)
	if mo != 0 || ao != 0 || len(relHits) != 1 || len(strings.Split(outNoRail, "\n")) != 2 {
		t.Fatalf("RenderScrollablePane non-rail unexpected: mo=%d ao=%d hits=%d", mo, ao, len(relHits))
	}
	if got := padRightExact("abcdef", 4, true); ansi.StringWidth(got) != 4 {
		t.Fatalf("padRightExact overflow = %q", got)
	}
	if got := padRightExact("abcd", 4, true); got != "abcd" {
		t.Fatalf("padRightExact exact = %q", got)
	}

	// RenderSelectableList edge cases: zero width, unselected disabled item, unfocused with tracker.
	if out, _, _, _ := RenderSelectableList(SelectableListConfig{Width: 0, Height: 3}, th, nil); out != "" {
		t.Fatalf("zero-width RenderSelectableList = %q", out)
	}
	tracker := NewScrollTracker()
	tracker.SetOffset("list", 0)
	listOut, _, _, _ := RenderSelectableList(SelectableListConfig{
		ID:      "list",
		Width:   24,
		Height:  3,
		Cursor:  0,
		Focused: false,
		Items: []SelectableListItem{
			{Title: "Item 1"},
			{Title: "Locked 2", Disabled: true, DisabledTag: " [LOCK]"},
		},
	}, th, tracker)
	if !strings.Contains(ansi.Strip(listOut), "Locked 2 [LOCK]") {
		t.Fatalf("RenderSelectableList missing locked item: %q", ansi.Strip(listOut))
	}

	// RenderRailCard width<=0.
	if got := RenderRailCard("T", []string{"body"}, 0, th.Muted, th.PanelTitle, false); got != nil {
		t.Fatalf("RenderRailCard(0) = %v, want nil", got)
	}

	// formatKVPrefix, RenderWrappedKV, RenderWrappedBullet, RenderKVGrid2Col edges.
	if formatKVPrefix("") != "" || formatKVPrefix("Key: ") != "Key: " {
		t.Fatalf("formatKVPrefix edge failed")
	}
	if RenderWrappedKV("k", "v", 0, th.Label, th.Value) != nil {
		t.Fatal("RenderWrappedKV(0) must be nil")
	}
	if lines := RenderWrappedKV("", "plain value", 20, th.Label, th.Value); len(lines) != 1 {
		t.Fatalf("RenderWrappedKV empty label = %v", lines)
	}
	if lines := RenderWrappedKV("VeryLongLabelText", "Long value text here", 2, th.Label, th.Value); len(lines) == 0 {
		t.Fatal("RenderWrappedKV narrow width should still emit lines")
	}

	if RenderWrappedBullet("* ", "text", 0, th.Muted, th.Value) != nil {
		t.Fatal("RenderWrappedBullet(0) must be nil")
	}
	narrowBullet := RenderWrappedBullet("BULLET ", "wrapped body text", 10, th.Muted, th.Value)
	if len(narrowBullet) < 2 {
		t.Fatalf("narrow RenderWrappedBullet expected wrap, got %v", narrowBullet)
	}
	hangingBullet := RenderWrappedBullet("- ", "alpha beta gamma delta epsilon zeta", 16, th.Muted, th.Value)
	if len(hangingBullet) < 2 || !strings.HasPrefix(ansi.Strip(hangingBullet[1]), "  ") {
		t.Fatalf("hanging RenderWrappedBullet expected indent, got %v", hangingBullet)
	}

	if RenderKVGrid2Col(nil, 60, th.Label, th.Value, false) != nil {
		t.Fatal("RenderKVGrid2Col(nil) must be nil")
	}
	grid := RenderKVGrid2Col([]KVItem{
		{Label: "A", Value: "1", ValueStyle: th.Positive, HasStyle: true},
		{Label: "B", Value: "2"},
	}, 60, th.Label, th.Value, true)
	if len(grid) != 1 || !strings.Contains(ansi.Strip(grid[0]), "A: 1") {
		t.Fatalf("RenderKVGrid2Col unexpected: %v", grid)
	}

	// RenderSettingRow toggle without value and disabled row.
	rowToggle := RenderSettingRow(SettingRowSpec{Label: "Auto", Kind: SettingToggle, Checked: true}, 12, 10, 26, th)
	if !strings.Contains(ansi.Strip(rowToggle), "[x]") {
		t.Fatalf("SettingToggle missing [x]: %q", ansi.Strip(rowToggle))
	}
	rowDisabled := RenderSettingRow(SettingRowSpec{Label: "Locked", Value: "N/A", Disabled: true, Kind: SettingAction}, 12, 10, 26, th)
	if !strings.Contains(ansi.Strip(rowDisabled), "Locked") {
		t.Fatalf("Disabled SettingRow missing label: %q", ansi.Strip(rowDisabled))
	}

	// RenderMeter edges.
	if RenderMeter(0.5, 0, th, "positive") != "" {
		t.Fatal("RenderMeter(width=0) must be empty")
	}
	if mLow := RenderMeter(-0.5, 6, thASCII, "warning"); !strings.Contains(ansi.Strip(mLow), "------") {
		t.Fatalf("RenderMeter(-0.5) = %q", ansi.Strip(mLow))
	}
	if mHigh := RenderMeter(1.5, 6, thASCII, "negative"); !strings.Contains(ansi.Strip(mHigh), "######") {
		t.Fatalf("RenderMeter(1.5) = %q", ansi.Strip(mHigh))
	}

	// RenderSparklineInt64 edges.
	if RenderSparklineInt64([]int64{1, 2}, 0, false) != "" {
		t.Fatal("RenderSparklineInt64(0) must be empty")
	}
	if got := RenderSparklineInt64(nil, 4, true); got != "...." {
		t.Fatalf("RenderSparklineInt64(nil, ascii) = %q, want ....", got)
	}
	if got := RenderSparklineInt64([]int64{1, 2, 3, 4, 5, 6}, 3, true); len(got) != 3 {
		t.Fatalf("RenderSparklineInt64 truncation = %q", got)
	}

	// RenderFixedRangeSpark, RenderGauge4, FormatDeltaPct.
	if got := RenderFixedRangeSpark(nil, 4, true, true); got != "    " {
		t.Fatalf("RenderFixedRangeSpark(nil) = %q", got)
	}
	fixed := RenderFixedRangeSpark([]int64{-500, 5000, 15000}, 3, true, true)
	if fixed != ".=%" {
		t.Fatalf("RenderFixedRangeSpark(fixed0to100) = %q, want .=%%", fixed)
	}
	dyn := RenderFixedRangeSpark([]int64{10, 20, 30}, 3, true, false)
	if dyn != ".=%" {
		t.Fatalf("RenderFixedRangeSpark(dynamic) = %q, want .=%%", dyn)
	}
	if g0 := RenderGauge4(-10, true); g0 != "...." {
		t.Fatalf("RenderGauge4(-10) = %q, want ....", g0)
	}
	if g100 := RenderGauge4(150, true); g100 != "####" {
		t.Fatalf("RenderGauge4(150) = %q, want ####", g100)
	}
	if gUni := RenderGauge4(50, false); gUni != "██░░" {
		t.Fatalf("RenderGauge4(50, unicode) = %q, want ██░░", gUni)
	}
	if FormatDeltaPct(2.5) != "+2.5%" || FormatDeltaPct(-1.2) != "-1.2%" || FormatDeltaPct(0.01) != " 0.0%" {
		t.Fatalf("FormatDeltaPct unexpected outputs")
	}
	_ = lipgloss.NewStyle()
}

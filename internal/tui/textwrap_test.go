package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"worldline/internal/sim/wire"
)

func TestTextWrapAndTruncateTailCyrillicSafety(t *testing.T) {
	t.Parallel()

	sample := "Старший преподаватель и научный исследователь с длинным токеном безпробеловвообщениразувоттак"
	for _, w := range []int{12, 20, 32, 48, 72} {
		lines := WrapPlain(sample, w)
		if len(lines) == 0 {
			t.Fatalf("WrapPlain width %d returned empty", w)
		}
		for i, ln := range lines {
			if got := ansi.StringWidth(ln); got > w {
				t.Fatalf("WrapPlain width %d line %d overflow: %d > %d (%q)", w, i, got, w, ln)
			}
		}
		styled := WrapStyledLines(sample, w, NewTheme(false, true).Positive)
		for i, ln := range styled {
			if got := ansi.StringWidth(ln); got > w {
				t.Fatalf("WrapStyledLines width %d line %d overflow: %d > %d (%q)", w, i, got, w, ansi.Strip(ln))
			}
		}
	}

	if got := ansi.Strip(TruncateTail("Длинный текст для проверки", 10, true)); !strings.HasSuffix(got, "...") || ansi.StringWidth(got) > 10 {
		t.Fatalf("ASCII TruncateTail unexpected: %q", got)
	}
	if got := ansi.Strip(TruncateTail("Длинный текст для проверки", 10, false)); !strings.HasSuffix(got, "…") || ansi.StringWidth(got) > 10 {
		t.Fatalf("Unicode TruncateTail unexpected: %q", got)
	}
}

func TestRenderKVBulletGridAndWidgets(t *testing.T) {
	t.Parallel()

	th := NewTheme(false, true)
	thASCII := NewTheme(true, true)

	for _, w := range []int{24, 38, 54, 80} {
		kvLines := RenderWrappedKV("Специализация", "Разработка высоконагруженных распределённых систем и криптографии", w, th.Label, th.Value)
		if len(kvLines) < 2 && w < 54 {
			t.Fatalf("expected wrapped KV on narrow width %d, got %v", w, kvLines)
		}
		for _, ln := range kvLines {
			if ansi.StringWidth(ln) > w {
				t.Fatalf("RenderWrappedKV width %d overflow: %d (%q)", w, ansi.StringWidth(ln), ansi.Strip(ln))
			}
		}
		bulLines := RenderWrappedBullet("• ", "Опубликованная монография по макроэкономическим моделям развивающихся рынков", w, th.Badge, th.Value)
		for _, ln := range bulLines {
			if ansi.StringWidth(ln) > w {
				t.Fatalf("RenderWrappedBullet width %d overflow: %d (%q)", w, ansi.StringWidth(ln), ansi.Strip(ln))
			}
		}
	}

	gridItems := []KVItem{
		{Label: "Education", Value: "94/100"},
		{Label: "Reputation", Value: "72/100", ValueStyle: th.Positive, HasStyle: true},
		{Label: "Lifestyle", Value: "Comfortable (Средний)"},
		{Label: "Debt", Value: "$0"},
	}
	for _, w := range []int{40, 68} {
		grid := RenderKVGrid2Col(gridItems, w, th.Label, th.Value)
		for _, ln := range grid {
			if ansi.StringWidth(ln) > w {
				t.Fatalf("RenderKVGrid2Col width %d overflow: %d (%q)", w, ansi.StringWidth(ln), ansi.Strip(ln))
			}
		}
	}

	headers := []string{"Metric", "Now", "After", "Delta"}
	rows := [][]string{
		{"Monthly Cashflow", "$4,200", "$6,400", "+$2,200"},
		{"Stress", "32", "44", "+12"},
	}
	for _, w := range []int{24, 32, 48, 72} {
		for _, theme := range []Theme{th, thASCII} {
			tbl := NewBorderlessTable(headers, rows, w, theme, map[int]bool{1: true, 2: true, 3: true}, nil)
			for _, ln := range strings.Split(tbl, "\n") {
				if ansi.StringWidth(ln) > w {
					t.Fatalf("NewBorderlessTable width %d (ascii=%v) overflow: %d (%q)", w, theme.ASCII, ansi.StringWidth(ln), ansi.Strip(ln))
				}
			}
		}
	}

	treeUni := NewStyledTree("Family", th).Child(NewStyledTree("Elders", th).Child("Anna (64)"))
	treeAsc := NewStyledTree("Family", thASCII).Child("Max (22)")
	if !strings.Contains(ansi.Strip(treeAsc.String()), "+-- ") {
		t.Fatalf("expected ASCII tree enumerator, got:\n%s", treeAsc.String())
	}
	if ansi.Strip(treeUni.String()) == "" {
		t.Fatal("expected non-empty Unicode tree")
	}

	lst := NewStyledList([]string{"Очень длинный элемент списка с переносом строк"}, 26, th, th.Badge, th.Value)
	for _, ln := range lst {
		if ansi.StringWidth(ln) > 26 {
			t.Fatalf("NewStyledList overflow: %d (%q)", ansi.StringWidth(ln), ansi.Strip(ln))
		}
	}

	meter := ansi.Strip(RenderMeter(0.68, 12, th, "positive"))
	if ansi.StringWidth(meter) != 12 {
		t.Fatalf("RenderMeter expected width 12, got %d (%q)", ansi.StringWidth(meter), meter)
	}
	meterAsc := ansi.Strip(RenderMeter(0.50, 10, thASCII, "warning"))
	if meterAsc != "#####-----" {
		t.Fatalf("ASCII RenderMeter unexpected: %q", meterAsc)
	}

	card := RenderRailCard("Outcome", []string{"Promotion chance raises compensation band"}, 28, th.RailPositive, th.Positive, false)
	for _, ln := range card {
		if ansi.StringWidth(ln) > 28 {
			t.Fatalf("RenderRailCard overflow: %d (%q)", ansi.StringWidth(ln), ansi.Strip(ln))
		}
	}

	if st := classifyDeltaStyle(wire.DeltaLineDTO{Label: wire.LocalizedText{Text: "Stress"}, Delta: "-10"}, th); st.GetForeground() != th.Positive.GetForeground() {
		t.Fatal("expected negative stress delta to classify as Positive")
	}
	if st := classifyDeltaStyle(wire.DeltaLineDTO{Label: wire.LocalizedText{Text: "Стресс"}, Delta: "+8"}, th); st.GetForeground() != th.Negative.GetForeground() {
		t.Fatal("expected positive RU stress delta to classify as Negative")
	}
}

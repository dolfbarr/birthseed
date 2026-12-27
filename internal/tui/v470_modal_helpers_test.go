package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func newModalHelperTestModel(t *testing.T) *Model {
	t.Helper()
	eng, err := sim.NewModernEngine(20260470, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:   "en",
		Width:  100,
		Height: 30,
	})
	m.CloseModal("launch_fork")
	return m
}

func TestV470ModalHelpersHeadersAndPlacement(t *testing.T) {
	t.Parallel()
	m := newModalHelperTestModel(t)

	if cmd := noopModalAction(); cmd != nil {
		t.Fatalf("expected noopModalAction to return nil, got %v", cmd)
	}

	fm := kit.ComputeModalFrame(100, 30, 86, 76)
	innerW := fm.InnerW

	// Minimizable header + rule.
	m.clearHits()
	var lines []string
	var hits []modalHitSpec
	m.appendModalHeaderRule("Test Modal Title", true, innerW, &lines, &hits)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines (header + rule), got %d", len(lines))
	}
	if len(hits) != 1 {
		t.Fatalf("expected 1 minimize hit, got %d", len(hits))
	}
	if !strings.Contains(ansi.Strip(lines[0]), "Test Modal Title") {
		t.Fatalf("expected title in header line, got %q", ansi.Strip(lines[0]))
	}
	// Non-minimizable header adds no hit.
	m.appendModalHeader("Plain Title", false, innerW, &lines, &hits)
	if len(hits) != 1 {
		t.Fatalf("expected non-minimizable header to add 0 hits, got %d", len(hits))
	}

	// Close header with callback and with nil callback.
	closed := false
	m.appendModalCloseHeader("Closable Title", func(*Model) tea.Cmd {
		closed = true
		return nil
	}, innerW, &lines, &hits)
	m.appendModalCloseHeader("NoCB Title", nil, innerW, &lines, &hits)
	if len(hits) != 2 {
		t.Fatalf("expected 2 hits (min + close), got %d", len(hits))
	}

	// Place with empty pane spec (ignored) and real pane spec.
	frame := m.placeModalFrame(lines, fm, 100, 30, false, hits, modalScrollPaneSpec{}, modalScrollPaneSpec{
		paneID: "test_pane",
		relX:   2,
		relY:   1,
		width:  20,
		height: 4,
		maxOff: 3,
	})
	if frame == "" {
		t.Fatal("expected non-empty rendered modal frame")
	}
	if m.maxOffsetForPane("test_pane") != 3 {
		t.Fatalf("expected test_pane maxOffset 3, got %d", m.maxOffsetForPane("test_pane"))
	}

	// Trigger close hitbox via direct invocation of registered hit callback.
	for _, h := range hits {
		_ = h.cb(m)
	}
	if !closed {
		t.Fatal("expected close header callback to fire")
	}
}

func TestV470ModalHelpersScrollBodyActionRowAndTabs(t *testing.T) {
	t.Parallel()
	m := newModalHelperTestModel(t)
	m.clearHits()

	fm := kit.ComputeModalFrame(100, 30, 88, 76)
	innerW := fm.InnerW
	var lines []string
	var hits []modalHitSpec

	// Tab strip with active, inactive, disabled, and right metadata.
	pickedTab := -1
	m.renderModalTabRowWithRight([]modalTabSpec{
		{label: "[1] Alpha", cb: func(*Model) tea.Cmd { pickedTab = 0; return nil }},
		{label: "[2] Beta", cb: func(*Model) tea.Cmd { pickedTab = 1; return nil }},
		{label: "[3] Locked", disabled: true, cb: func(*Model) tea.Cmd { pickedTab = 2; return nil }},
	}, 0, " ", m.Theme.Muted.Render("Cash: $100"), innerW, &lines, &hits)
	if len(hits) != 2 {
		t.Fatalf("expected 2 enabled tab hits, got %d", len(hits))
	}
	_ = hits[1].cb(m)
	if pickedTab != 1 {
		t.Fatalf("expected tab 1 callback to set pickedTab=1, got %d", pickedTab)
	}

	// Plain tab strip without right text.
	m.renderModalTabRow([]modalTabSpec{
		{label: "One", cb: func(*Model) tea.Cmd { return nil }},
		{label: "Two", cb: func(*Model) tea.Cmd { return nil }},
	}, 1, " ", innerW, &lines, &hits)

	// Overflowing appendModalScrollBody triggers innerW-1 rebuild.
	buildCalls := 0
	pane1 := m.appendModalScrollBody("helper_scroll_1", innerW, 3, 2, func(w int) ([]string, []PaneHit, []int) {
		buildCalls++
		b := make([]string, 6)
		ph := make([]PaneHit, 6)
		rl := make([]int, 6)
		for i := range b {
			b[i] = fmt.Sprintf("row-%d-w%d", i, w)
			rl[i] = i
			idx := i
			ph[i] = PaneHit{
				LineIdx: i, X1: 0, X2: w - 1,
				Target: func(*Model) tea.Cmd { _ = idx; return nil },
			}
		}
		return b, ph, rl
	}, &lines)
	if buildCalls != 2 {
		t.Fatalf("expected 2 build calls (overflow rail rebuild), got %d", buildCalls)
	}
	if pane1.maxOff != 3 {
		t.Fatalf("expected maxOff 3 for 6 lines in height 3, got %d", pane1.maxOff)
	}

	// Plain scroll body with clampHeight=true and overflow rebuild.
	plainCalls := 0
	pane2 := m.appendModalPlainScrollBody("helper_scroll_2", innerW, 2, true, func(w int) []string {
		plainCalls++
		return []string{fmt.Sprintf("a-%d", w), fmt.Sprintf("b-%d", w), fmt.Sprintf("c-%d", w)}
	}, &lines)
	if plainCalls != 2 || pane2.height != 2 || pane2.maxOff != 1 {
		t.Fatalf("unexpected plain scroll pane: calls=%d h=%d maxOff=%d", plainCalls, pane2.height, pane2.maxOff)
	}

	// Action rows: full row + left/right row + footer actions.
	clicked := map[string]bool{}
	m.renderModalActionRow([]modalActionBtn{
		{label: "[A: Run]", style: m.Theme.Positive, cb: func(*Model) tea.Cmd { clicked["a"] = true; return nil }},
		{label: "[B: Disabled]", style: m.Theme.Locked, disabled: true, disabledTag: "!", cb: func(*Model) tea.Cmd { clicked["b"] = true; return nil }},
	}, " ", innerW, &lines, &hits)

	m.renderModalActionRowWithRight(
		[]modalActionBtn{{label: "[C: Go]", style: m.Theme.Badge, cb: func(*Model) tea.Cmd { clicked["c"] = true; return nil }}},
		" ",
		modalActionBtn{label: "[Esc: Close]", style: m.Theme.Muted, cb: func(*Model) tea.Cmd { clicked["esc"] = true; return nil }},
		innerW, &lines, &hits,
	)

	m.appendModalFooterActions("Footer hint text", []modalActionBtn{
		{label: "[S: Save]", style: m.Theme.Positive, cb: func(*Model) tea.Cmd { clicked["s"] = true; return nil }},
		{label: "[Esc]", style: m.Theme.Muted, cb: func(*Model) tea.Cmd { clicked["fesc"] = true; return nil }},
	}, innerW, &lines, &hits)

	frame := m.placeModalFrame(lines, fm, 100, 30, true, hits, pane1, pane2)
	if frame == "" {
		t.Fatal("expected non-empty urgent modal frame")
	}
	for _, h := range hits {
		_ = h.cb(m)
	}
	for _, k := range []string{"a", "c", "esc", "s", "fesc"} {
		if !clicked[k] {
			t.Fatalf("expected action %q callback to fire", k)
		}
	}
	if clicked["b"] {
		t.Fatal("expected disabled button callback not to be registered")
	}
}

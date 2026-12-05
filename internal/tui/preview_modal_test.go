package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

func TestActionPreviewModalRedesignAndZeroPercentFilter(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	prev := wire.ActionPreviewDTO{
		CommandType:    sim.CmdApplyJob,
		Valid:          true,
		DurationMonths: 1,
		GuaranteedDeltas: []wire.DeltaLineDTO{
			{Label: wire.LocalizedText{Key: "stress", Text: "Stress"}, Before: "22", After: "30", Delta: "+8"},
			{Label: wire.LocalizedText{Key: "cash", Text: "Cash"}, Before: "$50,000", After: "$49,500", Delta: "-$500"},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:  0.42,
			FinalOdds: 0.71,
			Factors: []wire.OddsFactorDTO{
				{Source: wire.LocalizedText{Text: "Degree match (Bachelor's CS)"}, Delta: 0.22},
				{Source: wire.LocalizedText{Text: "Prior experience bonus"}, Delta: 0.14},
				{Source: wire.LocalizedText{Text: "Negligible rounding drag"}, Delta: -0.002},
				{Source: wire.LocalizedText{Text: "City competition"}, Delta: -0.07},
				{Source: wire.LocalizedText{Text: "Extra burnout penalty"}, Delta: -0.05},
			},
		},
		OnSuccess: []wire.DeltaLineDTO{
			{Label: wire.LocalizedText{Text: "Senior Engineer"}, After: "$8,500/mo", Delta: "+$4,000/mo"},
		},
		OnFailure: []wire.DeltaLineDTO{
			{Label: wire.LocalizedText{Text: "Rejection stress"}, After: "35", Delta: "+5"},
		},
	}

	viewports := []struct {
		w, h int
	}{
		{120, 36},
		{100, 30},
		{80, 24},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, ascii := range []bool{false, true} {
			m := NewModel(eng, Options{Lang: lang, ASCII: ascii, ForceColorUnicode: !ascii, Width: 120, Height: 36})
			m.ActivePreview = &prev
			rawCmd, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "staff_engineer", RemoteTier: modern.RemoteRegional})
			cmd := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawCmd}
			m.PendingCmd = &cmd

			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				frame := m.RenderActionPreviewModal(prev, vp.w, vp.h)
				lines := strings.Split(frame, "\n")
				if len(lines) > vp.h {
					t.Fatalf("lang=%s ascii=%v %dx%d height overflow: %d > %d", lang, ascii, vp.w, vp.h, len(lines), vp.h)
				}
				for i, ln := range lines {
					if ansi.StringWidth(ln) > vp.w {
						t.Fatalf("lang=%s ascii=%v %dx%d line %d width overflow: %d > %d", lang, ascii, vp.w, vp.h, i+1, ansi.StringWidth(ln), vp.w)
					}
				}
				plain := ansi.Strip(frame)
				if strings.Contains(plain, "-0%") || strings.Contains(plain, "+0%") {
					t.Fatalf("lang=%s %dx%d leaked -0%% / +0%% factor:\n%s", lang, vp.w, vp.h, plain)
				}
				if !ascii && !strings.ContainsAny(plain, "▏▎▍▌▋▊▉█░") {
					t.Fatalf("expected Unicode odds meter in %s %dx%d:\n%s", lang, vp.w, vp.h, plain)
				}
				if ascii && !strings.ContainsAny(plain, "#-") {
					t.Fatalf("expected ASCII odds meter in %s %dx%d:\n%s", lang, vp.w, vp.h, plain)
				}
				if !strings.Contains(plain, "┃") && !ascii {
					t.Fatalf("expected left-rail outcome card glyph in %s %dx%d:\n%s", lang, vp.w, vp.h, plain)
				}
			}
		}
	}

	// Verify mouse wheel scrolls overflowing preview_body at 80x24 and bottom Confirm/Cancel buttons click accurately.
	m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 80, Height: 24})
	rawCmd, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "staff_engineer", RemoteTier: modern.RemoteRegional})
	cmd := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawCmd}
	m.PendingCmd = &cmd
	m.ActivePreview = &prev

	frame := m.RenderFrame()
	if m.maxOffsetForPane("preview_body") > 0 {
		_, _ = m.handleMouse(tea.MouseMsg{X: 40, Y: 12, Button: tea.MouseButtonWheelDown})
		if m.paneOffset("preview_body") == 0 {
			t.Fatal("expected wheel down on 80x24 preview modal to scroll preview_body")
		}
	}

	// Click Cancel button at its rendered X/Y coordinates.
	plainLines := strings.Split(ansi.Strip(frame), "\n")
	cancelLabel := "[Esc: Отмена]"
	cx, cy := -1, -1
	for y, ln := range plainLines {
		if idx := strings.Index(ln, cancelLabel); idx >= 0 {
			cx = ansi.StringWidth(ln[:idx]) + ansi.StringWidth(cancelLabel) - 2
			cy = y
			break
		}
	}
	if cx < 0 {
		t.Fatalf("could not find %q in 80x24 RU preview:\n%s", cancelLabel, ansi.Strip(frame))
	}
	_, _ = m.handleMouse(tea.MouseMsg{X: cx, Y: cy, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	if m.ActivePreview != nil || m.PendingCmd != nil {
		t.Fatalf("expected click on right edge of %q at (%d,%d) to close preview modal", cancelLabel, cx, cy)
	}
}

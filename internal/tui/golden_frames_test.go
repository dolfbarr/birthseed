package tui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

var updateTUIGolden = flag.Bool("update-tui-golden", false, "overwrite canonical TUI golden frames")

func buildGoldenEngine(t *testing.T, seed uint64, lang string) *sim.Engine {
	t.Helper()

	cityID := "modern:city:nyc"
	countryISO3 := "USA"
	if lang == "ru" {
		cityID = "modern:city:ber"
		countryISO3 = "DEU"
	}
	eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         32,
		CountryISO3:         countryISO3,
		CityDefID:           cityID,
		StartingCashUSD:     2_500_000,
		StartingEducation:   88,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(%s): %v", lang, err)
	}
	eng.State.PendingInterrupts = nil
	for i := 0; i < 3; i++ {
		_, _ = eng.Advance(1)
		eng.State.PendingInterrupts = nil
	}
	return eng
}

func normalizeGoldenFrame(frame string) string {
	plain := ansi.Strip(frame)
	plain = strings.ReplaceAll(plain, "\r\n", "\n")
	plain = strings.ReplaceAll(plain, "v"+sim.SimVersion, "v<SIM_VERSION>")
	if !strings.HasSuffix(plain, "\n") {
		plain += "\n"
	}
	return plain
}

func firstDiffLine(want, got string) string {
	wLines := strings.Split(want, "\n")
	gLines := strings.Split(got, "\n")
	limit := max(len(wLines), len(gLines))
	for i := 0; i < limit; i++ {
		var wl, gl string
		if i < len(wLines) {
			wl = wLines[i]
		}
		if i < len(gLines) {
			gl = gLines[i]
		}
		if wl != gl {
			return fmt.Sprintf("line %d mismatch:\n  want: %q\n   got: %q", i+1, wl, gl)
		}
	}
	return "unknown diff"
}

func TestTUIGoldenFrames(t *testing.T) {
	t.Parallel()

	goldenDir := filepath.Join("..", "..", "testdata", "tui_golden")
	update := *updateTUIGolden || os.Getenv("UPDATE_TUI_GOLDEN") == "1"
	if update {
		if err := os.MkdirAll(goldenDir, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", goldenDir, err)
		}
	}

	type frameCase struct {
		name string
		w, h int
		make func(t *testing.T) string
	}

	cases := []frameCase{
		{
			name: "01_launch_random_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
				if err != nil {
					t.Fatalf("NewModernEngine: %v", err)
				}
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 2026})
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "02_launch_sandbox_ru_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
				if err != nil {
					t.Fatalf("NewModernEngine: %v", err)
				}
				m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 2026})
				m.LaunchMode = modern.LaunchModeCustomBirth
				m.LaunchSearchQuery = "мюнх"
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "03_launch_sandbox_en_80x24",
			w:    80,
			h:    24,
			make: func(t *testing.T) string {
				eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
				if err != nil {
					t.Fatalf("NewModernEngine: %v", err)
				}
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 80, Height: 24, StartOnFork: true, Seed: 2026})
				m.LaunchMode = modern.LaunchModeCustomBirth
				m.LaunchSearchQuery = "munich"
				m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				return m.RenderFrame()
			},
		},
		{
			name: "04_desk_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.ShowDrawer = true
				m.ActiveTab = TabDesk
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "05_desk_ru_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "ru")
				m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.ActiveTab = TabDesk
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "06_desk_en_80x24",
			w:    80,
			h:    24,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 80, Height: 24})
				m.CloseModal("launch_fork")
				m.ActiveTab = TabDesk
				m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				return m.RenderFrame()
			},
		},
		{
			name: "07_markets_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.ActiveTab = TabMarkets
				m.MarketCursor = 0
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "08_markets_ru_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "ru")
				m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.ActiveTab = TabMarkets
				m.MarketCursor = 0
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
		{
			name: "09_action_preview_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "staff_engineer", RemoteTier: modern.RemoteGlobal})
				m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
				return m.RenderFrame()
			},
		},
		{
			name: "10_status_inspector_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.LastDelta = TurnDelta{HasData: true, HealthDiff: -1.5, StressDiff: 3.0, NetWorthDiff: 45_000}
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				m.OpenStatusModal(0)
				return m.RenderFrame()
			},
		},
		{
			name: "11_status_inspector_ru_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "ru")
				m := NewModel(eng, Options{Lang: "ru", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.LastDelta = TurnDelta{HasData: true, HealthDiff: -1.5, StressDiff: 3.0, NetWorthDiff: 45_000}
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				m.OpenStatusModal(2)
				return m.RenderFrame()
			},
		},
		{
			name: "12_end_screen_en_120x36",
			w:    120,
			h:    36,
			make: func(t *testing.T) string {
				eng := buildGoldenEngine(t, 4242, "en")
				act := eng.State.Entities.Get(eng.State.ActiveActorID)
				act.Alive = false
				pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
				pc.DeathCauseKey = modern.DeathCauseCardiovascular
				_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

				m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
				m.CloseModal("launch_fork")
				m.OpenModal("end_screen")
				m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
				return m.RenderFrame()
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rawFrame := tc.make(t)
			v104AssertFrame(t, tc.name, rawFrame, tc.w, tc.h, false)

			got := normalizeGoldenFrame(rawFrame)
			goldenPath := filepath.Join(goldenDir, tc.name+".ansi")
			if update {
				if err := os.WriteFile(goldenPath, []byte(got), 0o600); err != nil {
					t.Fatalf("write golden %s: %v", goldenPath, err)
				}
				return
			}
			wantBytes, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden %s (run with UPDATE_TUI_GOLDEN=1 to generate): %v", goldenPath, err)
			}
			if want := string(wantBytes); got != want {
				t.Fatalf("%s diverged from %s:\n%s", tc.name, goldenPath, firstDiffLine(want, got))
			}
		})
	}
}

func TestTUIGoldenStyledSGRAndASCIIPurity(t *testing.T) {
	prevProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(prevProfile)

	eng := buildGoldenEngine(t, 2026107, "en")
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	for _, tab := range []Tab{TabDesk, TabMarkets, TabCashflow} {
		m.ActiveTab = tab
		styled := m.RenderFrame()
		sgrCount := strings.Count(styled, "\x1b[")
		if sgrCount < 20 {
			t.Fatalf("expected rich SGR styling (>=20 escapes) on tab %v with ForceColorUnicode=true, got %d", tab, sgrCount)
		}
		if !strings.Contains(styled, "\x1b[0m") && !strings.Contains(styled, "\x1b[m") {
			t.Fatalf("expected balanced SGR reset codes on tab %v", tab)
		}
	}

	mASCII := NewModel(eng, Options{Lang: "en", ASCII: true, Width: 80, Height: 24})
	mASCII.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if bad, r := kit.HasNonASCIIChrome(mASCII.RenderFrame()); bad {
		t.Fatalf("ASCII mode frame leaked non-ASCII chrome rune %U", r)
	}
}

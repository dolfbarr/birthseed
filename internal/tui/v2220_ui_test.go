package tui_test

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2220TUIBadgeWidthAndViewsENRU(t *testing.T) {
	t.Parallel()

	// 1. Verify width-1 3-char badge [▣|◎][●|❀|◆|✿][◈|▲] has exact terminal cell width == 3 across all 16 archetypes.
	signs := []int8{-60, 60}
	for _, h := range signs {
		for _, v := range signs {
			for _, d := range signs {
				for _, p := range signs {
					badge := modern.TypologyTUIBadge([4]int8{h, v, d, p})
					if lw := lipgloss.Width(badge); lw != 3 {
						t.Fatalf("badge %q lipgloss.Width = %d, want 3", badge, lw)
					}
					if aw := ansi.StringWidth(badge); aw != 3 {
						t.Fatalf("badge %q ansi.StringWidth = %d, want 3", badge, aw)
					}
				}
			}
		}
	}

	// 2. Render Drawer (Typology), People, Family Tree, and Hall of Fame ("My Grain") in EN & RU.
	eng, err := sim.NewPlayableModernEngine(222088, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 32,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	archive, err := sim.OpenTimelineArchive(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()
	rec := eng.BuildHallOfFameRecord("tl_tui", "retired")
	_ = archive.UpsertHallOfFame(context.Background(), rec)

	for _, lang := range []string{"en", "ru"} {
		m := tui.NewModelWithClient(sim.NewInProcessClient(eng), tui.Options{Lang: lang})
		m.Width = 120
		m.Height = 36
		m.TimelineStore = archive

		// Inspector Drawer shows Behavioral Typology section.
		drawer := m.RenderInspectDrawerDocked(42, 120)
		plainDrawer := ansi.Strip(drawer)
		if lang == "en" && !strings.Contains(plainDrawer, "Behavioral Typology") {
			t.Fatalf("expected Behavioral Typology in EN drawer, got:\n%s", plainDrawer)
		}
		if lang == "ru" && !strings.Contains(plainDrawer, "Поведенческая типология") {
			t.Fatalf("expected Поведенческая типология in RU drawer, got:\n%s", plainDrawer)
		}

		// People tab + Family Tree + Hall of Fame ("My Grain").
		m.ActiveTab = tui.TabSocial
		outSoc := m.View()
		if len(outSoc) == 0 {
			t.Fatalf("empty TabSocial render for %s", lang)
		}

		m.OpenFamilyTreeModal(false)
		outFT := m.RenderFamilyTreeModal(120, 36)
		if len(outFT) == 0 {
			t.Fatalf("empty FamilyTreeModal render for %s", lang)
		}
		m.CloseModal("family_tree")

		m.OpenHallOfFameModal()
		outHOF := ansi.Strip(m.RenderHallOfFameModal(120, 36))
		if lang == "en" && !strings.Contains(outHOF, "My Grain") {
			t.Fatalf("expected My Grain header in EN Hall of Fame modal, got:\n%s", outHOF)
		}
		if lang == "ru" && !strings.Contains(outHOF, "Мой почерк") {
			t.Fatalf("expected Мой почерк header in RU Hall of Fame modal, got:\n%s", outHOF)
		}
		m.CloseModal("hall_of_fame")
	}
}

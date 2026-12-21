package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/tui/kit"
)

// TestV212AllCanonicalModalsMatrixENRU verifies every modal spec registered in canonicalModalSpecs
// renders within exact WxH viewport geometry across EN/RU, 120x36/80x24, and Unicode/ASCII modes
// with zero panics, zero unresolved i18n markers, and clean Esc close behavior.
func TestV212AllCanonicalModalsMatrixENRU(t *testing.T) {
	t.Parallel()

	if len(canonicalModalSpecs) < 45 {
		t.Fatalf("expected >= 45 canonicalModalSpecs, got %d", len(canonicalModalSpecs))
	}

	eng := buildGoldenEngine(t, 20262126, "en")
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "matrix_intr",
		StoryletID: "burnout_warning",
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
		},
	})

	viewports := []struct {
		w, h  int
		ascii bool
	}{
		{120, 36, false},
		{80, 24, false},
		{80, 24, true},
	}

	for _, lang := range []string{"en", "ru"} {
		for _, vp := range viewports {
			m := NewModel(eng, Options{
				Lang:              lang,
				ASCII:             vp.ascii,
				ForceColorUnicode: !vp.ascii,
				Width:             vp.w,
				Height:            vp.h,
			})
			m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})

			for _, spec := range canonicalModalSpecs {
				if spec.id == "too_small" {
					continue
				}
				m.ClearModals()
				m.openModal(spec.id)
				frame := m.RenderFrame()
				plain := ansi.Strip(frame)
				lines := strings.Split(plain, "\n")
				if len(lines) > vp.h {
					t.Errorf("modal=%s lang=%s %dx%d ascii=%v overflowed height: got %d > %d",
						spec.id, lang, vp.w, vp.h, vp.ascii, len(lines), vp.h)
				}
				for idx, line := range lines {
					if w := ansi.StringWidth(line); w > vp.w {
						t.Errorf("modal=%s lang=%s %dx%d ascii=%v line %d width %d > %d: %q",
							spec.id, lang, vp.w, vp.h, vp.ascii, idx+1, w, vp.w, line)
						break
					}
				}
				if i18n.HasUnresolvedMarkers(plain) {
					t.Errorf("modal=%s lang=%s %dx%d contains unresolved i18n marker", spec.id, lang, vp.w, vp.h)
				}
				if vp.ascii {
					if bad, r := kit.HasNonASCIIChrome(frame); bad {
						t.Errorf("modal=%s lang=%s ascii frame leaked non-ASCII chrome rune %U", spec.id, lang, r)
					}
				}
				// Verify Esc never panics.
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			}
		}
	}
}

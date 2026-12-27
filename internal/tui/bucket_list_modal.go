package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenBucketListModal opens the v0.21.3 Lifetime Bucket List & Aspirations modal.
func (m *Model) OpenBucketListModal(returnToEnd bool) {
	if !returnToEnd {
		m.pauseForModal()
	}
	m.openModal("bucket_list")
	m.BucketListReturnToEnd = returnToEnd
	m.BucketListCursor = 0
	m.setPaneOffset("bucket_list_body", 0)
}

func (m *Model) handleBucketListModalKey(key string) (tea.Model, tea.Cmd) {
	bl := m.client().QueryBucketList(m.Lang)
	maxIdx := max(len(bl.Goals)-1, 0)
	m.BucketListCursor = kit.ClampInt(m.BucketListCursor, 0, maxIdx)

	switch key {
	case "esc", "g":
		m.popModal("bucket_list")
		retEnd := m.BucketListReturnToEnd
		m.BucketListReturnToEnd = false
		if retEnd {
			m.openModal("end_screen")
			return m, nil
		}
		return m, m.maybeResumeAutoPlay()
	case "tab":
		if !m.BucketListReturnToEnd && !m.HasModal("end_screen") {
			m.MinimizeActiveModal()
		}
		return m, nil
	case "l":
		m.ToggleLang()
		return m, nil
	case "up", "k":
		if m.BucketListCursor > 0 {
			m.BucketListCursor--
		}
		return m, nil
	case "down", "j":
		if m.BucketListCursor < maxIdx {
			m.BucketListCursor++
		}
		return m, nil
	case "pgup":
		m.BucketListCursor = kit.ClampInt(m.BucketListCursor-4, 0, maxIdx)
		return m, nil
	case "pgdown":
		m.BucketListCursor = kit.ClampInt(m.BucketListCursor+4, 0, maxIdx)
		return m, nil
	case "y":
		if !m.HasModal("end_screen") && !m.BucketListReturnToEnd {
			m.popModal("bucket_list")
			m.OpenAgencyRhythmModal(0)
			return m, nil
		}
		return m, nil
	case "enter":
		if !m.HasModal("end_screen") && !m.BucketListReturnToEnd &&
			m.BucketListCursor >= 0 && m.BucketListCursor < len(bl.Goals) {
			goal := bl.Goals[m.BucketListCursor]
			raw, _ := sim.MarshalPayload(sim.ToggleBucketGoalPayload{GoalID: goal.GoalID})
			m.popModal("bucket_list")
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdToggleBucketGoal, Payload: raw})
		}
		return m, nil
	}
	return m, nil
}

// RenderBucketListModal renders the v0.21.3 interactive 16-goal Lifetime Bucket List modal.
func (m *Model) RenderBucketListModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	bl := m.client().QueryBucketList(m.Lang)

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	compact := fm.Compact
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	canMinimize := !m.BucketListReturnToEnd && !m.HasModal("end_screen")
	m.appendModalHeader(m.tr("ui.bucket.title"), canMinimize, innerW, &lines, &hits)

	pct := 0.0
	if bl.SelectedCount > 0 {
		pct = float64(bl.CompletedCount) / float64(bl.SelectedCount)
	}
	bar := RenderMeter(pct, kit.ClampInt(innerW/5, 8, 18), m.Theme, "positive")
	progLine := m.trParams("ui.bucket.progress", map[string]kernel.ParamValue{
		"Done":   kernel.IntParam(int64(bl.CompletedCount)),
		"Total":  kernel.IntParam(int64(bl.SelectedCount)),
		"Rating": kernel.StrParam(bl.FulfillmentText),
	})
	selCountTxt := fmt.Sprintf("%d/%d", bl.SelectedCount, bl.MaxSelection)
	lines = append(lines, ClampLine(m.Theme.Value.Render(TruncateTail(progLine, max(innerW-ansi.StringWidth(bar)-ansi.StringWidth(selCountTxt)-4, 16), m.Theme.ASCII))+"  "+bar+"  "+m.Theme.Badge.Render(selCountTxt), innerW))
	if !compact {
		lines = append(lines, m.Theme.Muted.Render(TruncateTail(m.tr("ui.bucket.subtitle"), innerW, m.Theme.ASCII)))
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var blLines []string
		var ph []PaneHit
		rowLines := make([]int, len(bl.Goals))
		cur := kit.ClampInt(m.BucketListCursor, 0, max(len(bl.Goals)-1, 0))
		prevCat := ""

		for i, g := range bl.Goals {
			if g.Category != prevCat {
				if prevCat != "" {
					blLines = append(blLines, "")
				}
				blLines = append(blLines, m.Theme.SectionHeader.Render(TruncateTail(g.CategoryText, w, m.Theme.ASCII)))
				prevCat = g.Category
			}
			rowLines[i] = len(blLines)

			prefix := "  "
			mark := "[ ]"
			rowSt := m.Theme.Muted
			if g.Completed {
				mark = "[*]"
				rowSt = m.Theme.Positive
			} else if g.Selected {
				mark = "[+]"
				rowSt = m.Theme.Value
			}
			if i == cur {
				prefix = "> "
				rowSt = m.Theme.Selected
			}

			progW := min(max(ansi.StringWidth(g.ProgressText), 6), 24)
			titleMax := max(w-ansi.StringWidth(prefix)-ansi.StringWidth(mark)-progW-4, 14)
			leftTxt := fmt.Sprintf("%s%s %s", prefix, mark, TruncateTail(g.Title, titleMax, m.Theme.ASCII))
			startY := len(blLines)
			blLines = append(blLines, joinLeftRightOpt(rowSt.Render(leftTxt), m.Theme.Badge.Render(g.ProgressText), w, m.Theme.ASCII))

			if i == cur && g.Description != "" {
				for _, wl := range WrapPlain("    "+g.Description, w) {
					blLines = append(blLines, m.Theme.Muted.Render(wl))
				}
			}

			endY := len(blLines) - 1
			idxCopy := i
			for ly := startY; ly <= endY; ly++ {
				ph = append(ph, PaneHit{
					LineIdx: ly, X1: 0, X2: max(w-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.BucketListCursor = idxCopy
						if !mod.HasModal("end_screen") && !mod.BucketListReturnToEnd {
							_, cmd := mod.handleBucketListModalKey("enter")
							return cmd
						}
						return nil
					},
				})
			}
		}
		return blLines, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*fm.PadV + 2
	paneH := min(max(height-chromeH-1, 5), 20)
	if compact {
		paneH = min(max(height-chromeH-1, 4), 13)
	}
	pane := m.appendModalScrollBody("bucket_list_body", innerW, paneH, m.BucketListCursor, buildBody, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))

	var footBtns []modalActionBtn
	if !m.HasModal("end_screen") && !m.BucketListReturnToEnd {
		footBtns = append(footBtns, modalActionBtn{
			label: kit.PickLang(ru, "[Enter: Toggle Goal]", "[Enter: Выбрать/Снять]"),
			style: m.Theme.Positive,
			cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleBucketListModalKey("enter"); return cmd },
		})
	}
	footBtns = append(footBtns, modalActionBtn{
		label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"),
		style: m.Theme.Muted,
		cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleBucketListModalKey("esc"); return cmd },
	})
	m.appendModalFooterActions(m.tr("ui.bucket.hint"), footBtns, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

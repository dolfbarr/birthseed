package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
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
	maxIdx := maxInt(len(bl.Goals)-1, 0)
	m.BucketListCursor = clampInt(m.BucketListCursor, 0, maxIdx)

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
		m.BucketListCursor = clampInt(m.BucketListCursor-4, 0, maxIdx)
		return m, nil
	case "pgdown":
		m.BucketListCursor = clampInt(m.BucketListCursor+4, 0, maxIdx)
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

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 96)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec = crimeHitSpec
	var hits []hitSpec

	title := m.tr("ui.bucket.title")
	canMinimize := !m.BucketListReturnToEnd && !m.HasModal("end_screen")
	var lines []string
	if canMinimize {
		minBtn := m.tr("ui.dock.minimize_btn")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		))
		minW := ansi.StringWidth(minBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
			cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
		})
	} else {
		lines = append(lines, m.Theme.PanelTitle.Render(TruncateTail(title, innerW, m.Theme.ASCII)))
	}

	pct := 0.0
	if bl.SelectedCount > 0 {
		pct = float64(bl.CompletedCount) / float64(bl.SelectedCount)
	}
	bar := RenderMeter(pct, clampInt(innerW/5, 8, 18), m.Theme, "positive")
	progLine := m.trParams("ui.bucket.progress", map[string]kernel.ParamValue{
		"Done":   kernel.IntParam(int64(bl.CompletedCount)),
		"Total":  kernel.IntParam(int64(bl.SelectedCount)),
		"Rating": kernel.StrParam(bl.FulfillmentText),
	})
	selCountTxt := fmt.Sprintf("%d/%d", bl.SelectedCount, bl.MaxSelection)
	lines = append(lines, ClampLine(m.Theme.Value.Render(TruncateTail(progLine, maxInt(innerW-ansi.StringWidth(bar)-ansi.StringWidth(selCountTxt)-4, 16), m.Theme.ASCII))+"  "+bar+"  "+m.Theme.Badge.Render(selCountTxt), innerW))
	if !compact {
		lines = append(lines, m.Theme.Muted.Render(TruncateTail(m.tr("ui.bucket.subtitle"), innerW, m.Theme.ASCII)))
	}
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var blLines []string
		var ph []PaneHit
		rowLines := make([]int, len(bl.Goals))
		cur := clampInt(m.BucketListCursor, 0, maxInt(len(bl.Goals)-1, 0))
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

			progW := minInt(maxInt(ansi.StringWidth(g.ProgressText), 6), 24)
			titleMax := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(mark)-progW-4, 14)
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
					LineIdx: ly, X1: 0, X2: maxInt(w-1, 0),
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

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-1, 5), 20)
	if compact {
		paneH = minInt(maxInt(height-chromeH-1, 4), 13)
	}
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("bucket_list_body")
	if m.BucketListCursor >= 0 && m.BucketListCursor < len(rowLines) {
		rl := rowLines[m.BucketListCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "bucket_list_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("bucket_list_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	footRelY := len(lines)
	if !m.HasModal("end_screen") && !m.BucketListReturnToEnd {
		toggleBtn := pickLang(ru, "[Enter: Toggle Goal]", "[Enter: Выбрать/Снять]")
		rightBtns := toggleBtn + " " + closeBtn
		footLeft := m.tr("ui.bucket.hint")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-ansi.StringWidth(rightBtns)-2, 10), m.Theme.ASCII)),
			m.Theme.Positive.Render(toggleBtn)+" "+m.Theme.Muted.Render(closeBtn),
			innerW, m.Theme.ASCII,
		))
		rw := ansi.StringWidth(rightBtns)
		tw := ansi.StringWidth(toggleBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: tw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleBucketListModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + tw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleBucketListModalKey("esc"); return cmd },
			},
		)
	} else {
		footLeft := m.tr("ui.bucket.hint")
		lines = append(lines, joinLeftRightOpt(
			m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 10), m.Theme.ASCII)),
			m.Theme.Muted.Render(closeBtn),
			innerW, m.Theme.ASCII,
		))
		cw := ansi.StringWidth(closeBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleBucketListModalKey("esc"); return cmd },
		})
	}

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("bucket_list_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenLifestyleModal opens the direct 5-tier Lifestyle selector from Desk [S], Career [S], or Actions Hub.
func (m *Model) OpenLifestyleModal() {
	m.pauseForModal()
	m.openModal("lifestyle")
	m.LifestyleCursor = 0
	if m.client() != nil {
		opts := m.client().QueryLifestyleOptions(m.Lang)
		for i, o := range opts {
			if o.Current {
				m.LifestyleCursor = i
				break
			}
		}
	}
	m.clearHits()
}

func (m *Model) confirmLifestyleChoice(opts []sim.LifestyleOptionRow, idx int) tea.Cmd {
	ru := m.Lang == "ru"
	if idx < 0 || idx >= len(opts) {
		return nil
	}
	sel := opts[idx]
	if sel.Current {
		m.SetToast(pickLang(ru, "Already living at this tier.", "Этот уровень жизни уже активен."), ToastInfo)
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: sel.Tier})
	m.popModal("lifestyle")
	return m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: raw})
}

func (m *Model) handleLifestyleModalKey(key string) (tea.Model, tea.Cmd) {
	opts := m.client().QueryLifestyleOptions(m.Lang)
	maxIdx := maxInt(len(opts)-1, 0)
	m.LifestyleCursor = clampInt(m.LifestyleCursor, 0, maxIdx)

	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "s":
		return m, m.closeModal("lifestyle")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "l":
		m.ToggleLang()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up", "k":
		if m.LifestyleCursor > 0 {
			m.LifestyleCursor--
		}
		return m, nil
	case "down", "j":
		if m.LifestyleCursor < maxIdx {
			m.LifestyleCursor++
		}
		return m, nil
	case "enter":
		return m, m.confirmLifestyleChoice(opts, m.LifestyleCursor)
	case "1", "2", "3", "4", "5":
		idx := int(key[0] - '1')
		if idx >= 0 && idx < len(opts) {
			m.LifestyleCursor = idx
			return m, m.confirmLifestyleChoice(opts, idx)
		}
	}
	return m, nil
}

// RenderLifestyleModal renders the direct 5-tier Lifestyle selector cleanly across 80x24..120x36.
func (m *Model) RenderLifestyleModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 92, 74)
	innerW := fm.InnerW

	opts := m.client().QueryLifestyleOptions(m.Lang)
	m.LifestyleCursor = clampInt(m.LifestyleCursor, 0, maxInt(len(opts)-1, 0))

	minBtn := m.tr("ui.dock.minimize_btn")
	closeBtn := pickLang(ru, "[Esc: Cancel]", "[Esc: Отмена]")
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 16)
	title := TruncateTail(pickLang(ru, "Select Lifestyle Tier", "Выбор уровня жизни"), titleMax, m.Theme.ASCII)

	var hits []crimeHitSpec
	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	perMo := pickLang(ru, "/mo", "/мес.")
	curTag := pickLang(ru, "[Current]", "[Текущий]")
	warnTag := pickLang(ru, "[<1m Runway]", "[<1м резерв]")

	paneH := maxInt(fm.MaxBodyH-4, 6)
	buildBody := func(w int) ([]string, []PaneHit, []int, []int) {
		var body []string
		var pHits []PaneHit
		starts := make([]int, len(opts))
		ends := make([]int, len(opts))
		for i, o := range opts {
			prefix := "  "
			rowSt := m.Theme.Value
			if i == m.LifestyleCursor {
				prefix = "> "
				rowSt = m.Theme.Selected
			} else if o.Current {
				rowSt = m.Theme.Badge
			} else if o.Unaffordable {
				rowSt = m.Theme.Warning
			}

			left := fmt.Sprintf("%s[%d] %s", prefix, i+1, o.Label)
			if o.Current {
				left += " " + curTag
			}
			if o.Unaffordable {
				left += " " + warnTag
			}
			stressTxt := fmt.Sprintf("%s %+.1f", pickLang(ru, "Stress", "Стресс"), o.StressDelta)
			right := fmt.Sprintf("%s%s · %s %d · %s",
				o.MonthlyCostText, perMo,
				pickLang(ru, "BW", "Нагр"), o.BWCost,
				stressTxt)

			y1 := len(body)
			starts[i] = y1
			body = append(body, rowSt.Render(FitWidth(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)))
			var subParts []string
			if hc := strings.TrimSpace(o.HealthCueText); hc != "" && hc != "0" {
				subParts = append(subParts, hc)
			}
			if rc := strings.TrimSpace(o.RepCueText); rc != "" {
				subParts = append(subParts, rc)
			}
			if o.Unaffordable {
				subParts = append(subParts, pickLang(ru, "Warning: cash runway below 1 month", "Внимание: запас наличных меньше 1 месяца"))
			}
			sub := "    " + strings.Join(subParts, " · ")
			for _, wl := range WrapPlain(sub, w) {
				body = append(body, m.Theme.Muted.Render(FitWidth(wl, w)))
			}
			y2 := len(body) - 1
			ends[i] = y2
			idxCopy := i
			for ly := y1; ly <= y2; ly++ {
				pHits = append(pHits, PaneHit{
					LineIdx: ly, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						mod.LifestyleCursor = idxCopy
						return mod.confirmLifestyleChoice(opts, idxCopy)
					},
				})
			}
		}
		return body, pHits, starts, ends
	}
	bodyLines, pHits, starts, ends := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, pHits, starts, ends = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("lifestyle_body")
	if len(starts) > 0 && m.LifestyleCursor < len(starts) {
		reqOff = m.ensureCursorVisible("lifestyle_body", m.LifestyleCursor, starts[m.LifestyleCursor], ends[m.LifestyleCursor], paneH)
	}
	paneStr, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "lifestyle_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     pHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("lifestyle_body", actOff)
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneStr, "\n")...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	footRelY := len(lines)
	confirmBtn := pickLang(ru, "[Enter: Preview Tier]", "[Enter: Предпросмотр]")
	cw := ansi.StringWidth(closeBtn)
	rightTxt := confirmBtn + " " + closeBtn
	rw := ansi.StringWidth(rightTxt)
	footLeft := pickLang(ru, "[1-5: Pick Tier] [Tab: Dock]", "[1-5: Выбор] [Tab: В док]")
	lines = append(lines, joinLeftRightOpt(
		m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-rw-2, 10), m.Theme.ASCII)),
		m.Theme.Positive.Render(confirmBtn)+" "+m.Theme.Muted.Render(closeBtn),
		innerW,
		m.Theme.ASCII,
	))
	rightX := maxInt(innerW-rw, 0)
	cfW := ansi.StringWidth(confirmBtn)
	hits = append(hits,
		crimeHitSpec{
			relX: rightX, relY: footRelY, w: cfW,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleLifestyleModalKey("enter"); return cmd },
		},
		crimeHitSpec{
			relX: rightX + cfW + 1, relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { return mod.closeModal("lifestyle") },
		},
	)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("lifestyle_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+paneH-1, height-1), maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return m.Theme.ClampFrame(placed, width, height)
}

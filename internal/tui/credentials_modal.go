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

// OpenCredentialsModal opens the dedicated Surface 2 modal for Statutory Licenses,
// Civic Permits, and Industry Certifications (RTM #64 + UP-14 3-bucket parity).
func (m *Model) OpenCredentialsModal() {
	m.pauseForModal()
	m.openModal("credentials")
	m.CredModalNotice = ""
	if m.CredTab < 0 || m.CredTab > 2 {
		m.CredTab = 1
	}
	if m.CredShowAll {
		m.CredTab = 2
	}
	if m.client() != nil {
		rows := m.credentialBucketRows(m.client().QueryCredentials(m.Lang, true))
		m.CredCursor = clampInt(m.CredCursor, 0, maxInt(len(rows)-1, 0))
	}
}

func credentialModalRows(cv sim.CredentialsView) []sim.CatalogItemRow {
	rows := make([]sim.CatalogItemRow, 0, len(cv.Licenses)+len(cv.Certifications))
	rows = append(rows, cv.Licenses...)
	rows = append(rows, cv.Certifications...)
	return rows
}

func (m *Model) credentialBucketRows(cvAll sim.CredentialsView) []sim.CatalogItemRow {
	all := credentialModalRows(cvAll)
	switch m.CredTab {
	case 0: // Earned
		var out []sim.CatalogItemRow
		for _, r := range all {
			if r.AlreadyOwned {
				out = append(out, r)
			}
		}
		return out
	case 2: // Browse All (18)
		return all
	default: // 1: Eligible Now (relevant or ready/recert, unowned or needing recert)
		var out []sim.CatalogItemRow
		for _, r := range all {
			if r.AlreadyOwned && !r.NeedsRecert {
				continue
			}
			if r.Relevant || !r.EligibilityBlocked || r.NeedsRecert {
				out = append(out, r)
			}
		}
		return out
	}
}

func (m *Model) handleCredentialsModalKey(key string) (tea.Model, tea.Cmd) {
	cv := m.client().QueryCredentials(m.Lang, true)
	rows := m.credentialBucketRows(cv)
	ru := m.Lang == "ru"

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("credentials")
		m.CredModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "1":
		m.CredTab = 0
		m.CredShowAll = false
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "2":
		m.CredTab = 1
		m.CredShowAll = false
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "3":
		m.CredTab = 2
		m.CredShowAll = true
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "left":
		m.CredTab = (m.CredTab + 2) % 3
		m.CredShowAll = m.CredTab == 2
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "right":
		m.CredTab = (m.CredTab + 1) % 3
		m.CredShowAll = m.CredTab == 2
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "up":
		if m.CredCursor > 0 {
			m.CredCursor--
			m.CredModalNotice = ""
		}
		return m, nil
	case "down":
		if m.CredCursor+1 < len(rows) {
			m.CredCursor++
			m.CredModalNotice = ""
		}
		return m, nil
	case "pgup":
		m.CredCursor = maxInt(m.CredCursor-5, 0)
		m.CredModalNotice = ""
		return m, nil
	case "pgdown":
		m.CredCursor = minInt(m.CredCursor+5, maxInt(len(rows)-1, 0))
		m.CredModalNotice = ""
		return m, nil
	case "home":
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "end":
		m.CredCursor = maxInt(len(rows)-1, 0)
		m.CredModalNotice = ""
		return m, nil
	case "a":
		m.CredShowAll = !m.CredShowAll
		if m.CredShowAll {
			m.CredTab = 2
		} else {
			m.CredTab = 1
		}
		nextRows := m.credentialBucketRows(m.client().QueryCredentials(m.Lang, true))
		m.CredCursor = clampInt(m.CredCursor, 0, maxInt(len(nextRows)-1, 0))
		m.CredModalNotice = ""
		return m, nil
	case "enter":
		if len(rows) == 0 {
			return m, nil
		}
		sel := rows[clampInt(m.CredCursor, 0, len(rows)-1)]
		if sel.AlreadyOwned && !sel.NeedsRecert {
			m.CredModalNotice = pickLang(ru, "Credential already held.", "Лицензия или сертификат уже получены.")
			return m, nil
		}
		if sel.CooldownMonths > 0 {
			m.CredModalNotice = fmt.Sprintf(pickLang(ru, "Retake available in %d months.", "Пересдача доступна через %d мес."), sel.CooldownMonths)
			return m, nil
		}
		if sel.EligibilityBlocked {
			if sel.EligibilityReason != "" {
				m.CredModalNotice = sel.EligibilityReason
			} else {
				m.CredModalNotice = pickLang(ru, "Prerequisites not yet satisfied.", "Требования пока не выполнены.")
			}
			return m, nil
		}
		if cv.CashLocal < sel.PriceLocal {
			if ru {
				m.CredModalNotice = fmt.Sprintf("Недостаточно средств (нужно %s).", sel.PriceText)
			} else {
				m.CredModalNotice = fmt.Sprintf("Insufficient cash (need %s).", sel.PriceText)
			}
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: sel.DefID})
		env := kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw}
		m.popModal("credentials")
		m.CredModalNotice = ""
		return m, m.queuePreview(env)
	default:
		return m, nil
	}
}

// RenderCredentialsModal renders the Surface 2 modal for statutory board licenses, civic permits,
// and domain-gated industry certifications across Wide and 80x24 Compact viewports.
func (m *Model) RenderCredentialsModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	cv := m.client().QueryCredentials(m.Lang, true)
	allRows := credentialModalRows(cv)
	earnedCnt, eligCnt := 0, 0
	for _, r := range allRows {
		if r.AlreadyOwned {
			earnedCnt++
		}
		if (!r.AlreadyOwned || r.NeedsRecert) && (r.Relevant || !r.EligibilityBlocked || r.NeedsRecert) {
			eligCnt++
		}
	}
	if m.CredShowAll && m.CredTab != 2 {
		m.CredTab = 2
	}
	rows := m.credentialBucketRows(cv)
	m.CredCursor = clampInt(m.CredCursor, 0, maxInt(len(rows)-1, 0))

	boxW := minInt(width-4, 94)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 38)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.credentials_modal.title")
	if cv.CountryISO3 != "" {
		title = fmt.Sprintf("%s (%s)", title, cv.CountryISO3)
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRightOpt(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)), m.Theme.Badge.Render(minBtn), innerW, m.Theme.ASCII),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	// Toolbar row: 3-bucket tabs ([1] Earned | [2] Eligible Now | [3] Browse All) + Cash (UP-14).
	bucketTabs := []string{
		m.trParams("ui.tui.cred.tab_earned", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(earnedCnt))}),
		m.trParams("ui.tui.cred.tab_elig", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(eligCnt))}),
		m.trParams("ui.tui.cred.tab_all", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(len(allRows)))}),
	}
	if compact {
		bucketTabs = []string{
			m.trParams("ui.tui.cred.tab_earned_c", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(earnedCnt))}),
			m.trParams("ui.tui.cred.tab_elig_c", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(eligCnt))}),
			m.trParams("ui.tui.cred.tab_all_c", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(len(allRows)))}),
		}
	}
	var tabParts []string
	toolRelY := len(lines)
	tx := 0
	for ti, lbl := range bucketTabs {
		st := m.Theme.Muted
		if ti == m.CredTab {
			st = m.Theme.Selected
		}
		tabParts = append(tabParts, st.Render(lbl))
		tw := ansi.StringWidth(lbl)
		tCopy := ti
		if tx < innerW {
			hits = append(hits, hitSpec{
				relX: tx, relY: toolRelY, w: minInt(tw, innerW-tx),
				cb: func(mod *Model) tea.Cmd {
					mod.CredTab = tCopy
					mod.CredShowAll = tCopy == 2
					mod.CredCursor = 0
					mod.CredModalNotice = ""
					return nil
				},
			})
		}
		tx += tw + 2
	}
	cashTxt := fmt.Sprintf("%s: %s", m.tr("ui.tui.cred.cash"), m.formatMoney(cv.CashLocal, cv.CashCurrency))
	lines = append(lines,
		joinLeftRightOpt(strings.Join(tabParts, "  "), m.Theme.Muted.Render(cashTxt), innerW, m.Theme.ASCII),
		m.Theme.RuleLine(innerW),
	)

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var b []string
		var pHits []PaneHit
		rowLines := make([]int, len(rows))

		renderSection := func(hdr string, slice []sim.CatalogItemRow, baseIdx int) {
			if len(slice) == 0 {
				return
			}
			if len(b) > 0 {
				b = append(b, "")
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(hdr, w, m.Theme.ASCII)))
			for j, c := range slice {
				idx := baseIdx + j
				rowLines[idx] = len(b)
				prefix := "  "
				if idx == m.CredCursor {
					prefix = "> "
				}
				canSit := (!c.AlreadyOwned || c.NeedsRecert) && !c.EligibilityBlocked && c.CooldownMonths == 0 && cv.CashLocal >= c.PriceLocal
				statusMark := ""
				switch {
				case c.AlreadyOwned && !c.NeedsRecert:
					if c.ValidInCurrentISO {
						statusMark = pickLang(ru, " [Active]", " [Активна]")
					} else {
						statusMark = pickLang(ru, " [Held]", " [Есть]")
					}
				case c.CooldownMonths > 0:
					statusMark = fmt.Sprintf(pickLang(ru, " [Cooldown %dm]", " [Пауза %dм]"), c.CooldownMonths)
				case c.NeedsRecert:
					pct := c.RecertFeePct
					if pct <= 0 {
						pct = 35
					}
					statusMark = fmt.Sprintf(pickLang(ru, " [Recert %d%%]", " [Переатт. %d%%]"), pct)
				case c.EligibilityBlocked:
					statusMark = " " + m.tr("ui.badge.locked")
				case cv.CashLocal < c.PriceLocal:
					statusMark = pickLang(ru, " [Need cash]", " [Нет средств]")
				case c.ExamOdds > 0:
					statusMark = fmt.Sprintf(pickLang(ru, " [Exam %.0f%%]", " [Экзамен %.0f%%]"), c.ExamOdds*100)
				}
				right := c.PriceText + statusMark
				leftCap := maxInt(w-ansi.StringWidth(right)-2, 16)
				left := TruncateTail(prefix+c.Name, leftCap, m.Theme.ASCII)
				line := ClampLine(joinLeftRightOpt(left, right, w, m.Theme.ASCII), w)
				st := m.Theme.Value
				if idx == m.CredCursor {
					st = m.Theme.Selected
				} else if c.EligibilityBlocked || c.CooldownMonths > 0 || (cv.CashLocal < c.PriceLocal && (!c.AlreadyOwned || c.NeedsRecert)) {
					st = m.Theme.Locked
				} else if c.AlreadyOwned && !c.NeedsRecert {
					st = m.Theme.Positive
				} else if !canSit {
					st = m.Theme.Muted
				}
				y1 := len(b)
				b = append(b, st.Render(line))
				if !compact {
					sub := c.BonusesText
					if c.EligibilityBlocked && c.EligibilityReason != "" {
						sub = c.EligibilityReason
					} else if c.NeedsRecert && c.EligibilityReason != "" {
						sub = c.EligibilityReason
					}
					if sub != "" {
						for _, wl := range WrapPlain("    "+sub, w) {
							b = append(b, m.Theme.Muted.Render(wl))
						}
					}
				}
				y2 := len(b) - 1
				idxCopy := idx
				for ly := y1; ly <= y2; ly++ {
					pHits = append(pHits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.CredCursor = idxCopy
							_, cmd := mod.handleCredentialsModalKey("enter")
							return cmd
						},
					})
				}
			}
		}

		var bucketLic, bucketCert []sim.CatalogItemRow
		for _, r := range rows {
			if r.Category == "license" {
				bucketLic = append(bucketLic, r)
			} else {
				bucketCert = append(bucketCert, r)
			}
		}
		renderSection(m.tr("ui.credentials_modal.licenses_hdr"), bucketLic, 0)
		renderSection(m.tr("ui.credentials_modal.certs_hdr"), bucketCert, len(bucketLic))
		if len(rows) == 0 {
			emptyMsg := m.tr("ui.tui.cred.empty_tab")
			b = append(b, WrapStyledLines(emptyMsg, w, m.Theme.Muted)...)
		}
		b = append(b, "")
		b = append(b, WrapStyledLines(m.tr("ui.tip.reciprocity"), w, m.Theme.Muted)...)
		return b, pHits, rowLines
	}

	var detailCard []string
	if len(rows) > 0 && m.CredCursor < len(rows) {
		sel := rows[m.CredCursor]
		var meta []string
		feeLine := fmt.Sprintf("%s · %s", sel.CategoryText, sel.PriceText)
		if sel.ExamOdds > 0 {
			feeLine += fmt.Sprintf(pickLang(ru, " · Exam %.0f%%", " · Экзамен %.0f%%"), sel.ExamOdds*100)
		}
		meta = append(meta, feeLine)
		if sel.EligibilityBlocked && sel.EligibilityReason != "" {
			meta = append(meta, sel.EligibilityReason)
		} else if sel.BonusesText != "" {
			meta = append(meta, sel.BonusesText)
		}
		railSt := m.Theme.RailPositive
		titleSt := m.Theme.PanelTitle
		if sel.EligibilityBlocked || cv.CashLocal < sel.PriceLocal || sel.CooldownMonths > 0 {
			railSt = m.Theme.RailWarning
			titleSt = m.Theme.Warning
		}
		detailCard = RenderRailCard(sel.Name, meta, innerW, railSt, titleSt, m.Theme.ASCII)
		if compact && len(detailCard) > 3 {
			detailCard = detailCard[:3]
		}
	}

	chromeH := 5 + 2*padV + len(detailCard)
	if len(detailCard) > 0 {
		chromeH++
	}
	paneH := maxInt(height-chromeH-4, 5)
	if paneH > 16 {
		paneH = 16
	}

	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	reqOff := m.paneOffset("credentials_body")
	if len(rowLines) > 0 && m.CredCursor < len(rowLines) {
		rl := rowLines[m.CredCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl+1 >= reqOff+paneH {
			reqOff = maxInt(rl+2-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "credentials_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("credentials_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	if len(detailCard) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailCard...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.CredModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	footRelY := len(lines)
	footTxt := TruncateTail(m.tr("ui.credentials_modal.footer"), maxInt(innerW-ansi.StringWidth(closeBtn)-2, 16), m.Theme.ASCII)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(footTxt), m.Theme.Muted.Render(closeBtn), innerW))
	cw := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
		cb: func(mod *Model) tea.Cmd {
			_, cmd := mod.handleCredentialsModalKey("esc")
			return cmd
		},
	})

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("credentials_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

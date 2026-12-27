package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
		m.CredCursor = kit.ClampInt(m.CredCursor, 0, max(len(rows)-1, 0))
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
		m.CredCursor = max(m.CredCursor-5, 0)
		m.CredModalNotice = ""
		return m, nil
	case "pgdown":
		m.CredCursor = min(m.CredCursor+5, max(len(rows)-1, 0))
		m.CredModalNotice = ""
		return m, nil
	case "home":
		m.CredCursor = 0
		m.CredModalNotice = ""
		return m, nil
	case "end":
		m.CredCursor = max(len(rows)-1, 0)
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
		m.CredCursor = kit.ClampInt(m.CredCursor, 0, max(len(nextRows)-1, 0))
		m.CredModalNotice = ""
		return m, nil
	case "enter":
		if len(rows) == 0 {
			return m, nil
		}
		sel := rows[kit.ClampInt(m.CredCursor, 0, len(rows)-1)]
		if sel.AlreadyOwned && !sel.NeedsRecert {
			m.CredModalNotice = kit.PickLang(ru, "Credential already held.", "Лицензия или сертификат уже получены.")
			return m, nil
		}
		if sel.CooldownMonths > 0 {
			m.CredModalNotice = fmt.Sprintf(kit.PickLang(ru, "Retake available in %d months.", "Пересдача доступна через %d мес."), sel.CooldownMonths)
			return m, nil
		}
		if sel.EligibilityBlocked {
			if sel.EligibilityReason != "" {
				m.CredModalNotice = sel.EligibilityReason
			} else {
				m.CredModalNotice = kit.PickLang(ru, "Prerequisites not yet satisfied.", "Требования пока не выполнены.")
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
	m.CredCursor = kit.ClampInt(m.CredCursor, 0, max(len(rows)-1, 0))

	fm := kit.ComputeModalFrame(width, height, 94, 78)
	innerW := fm.InnerW

	title := m.tr("ui.credentials_modal.title")
	if cv.CountryISO3 != "" {
		title = fmt.Sprintf("%s (%s)", title, cv.CountryISO3)
	}

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(title, true, innerW, &lines, &hits)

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
	tabSpecs := make([]modalTabSpec, len(bucketTabs))
	for ti, lbl := range bucketTabs {
		tCopy := ti
		tabSpecs[ti] = modalTabSpec{
			label: lbl,
			cb: func(mod *Model) tea.Cmd {
				mod.CredTab = tCopy
				mod.CredShowAll = tCopy == 2
				mod.CredCursor = 0
				mod.CredModalNotice = ""
				return nil
			},
		}
	}
	cashTxt := fmt.Sprintf("%s: %s", m.tr("ui.tui.cred.cash"), m.formatMoney(cv.CashLocal, cv.CashCurrency))
	m.renderModalTabRowWithRight(tabSpecs, m.CredTab, " ", m.Theme.Muted.Render(cashTxt), innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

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
						statusMark = kit.PickLang(ru, " [Active]", " [Активна]")
					} else {
						statusMark = kit.PickLang(ru, " [Held]", " [Есть]")
					}
				case c.CooldownMonths > 0:
					statusMark = fmt.Sprintf(kit.PickLang(ru, " [Cooldown %dm]", " [Пауза %dм]"), c.CooldownMonths)
				case c.NeedsRecert:
					pct := c.RecertFeePct
					if pct <= 0 {
						pct = 35
					}
					statusMark = fmt.Sprintf(kit.PickLang(ru, " [Recert %d%%]", " [Переатт. %d%%]"), pct)
				case c.EligibilityBlocked:
					statusMark = " " + m.tr("ui.badge.locked")
				case cv.CashLocal < c.PriceLocal:
					statusMark = kit.PickLang(ru, " [Need cash]", " [Нет средств]")
				case c.ExamOdds > 0:
					statusMark = fmt.Sprintf(kit.PickLang(ru, " [Exam %.0f%%]", " [Экзамен %.0f%%]"), c.ExamOdds*100)
				}
				right := c.PriceText + statusMark
				leftCap := max(w-ansi.StringWidth(right)-2, 16)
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
			feeLine += fmt.Sprintf(kit.PickLang(ru, " · Exam %.0f%%", " · Экзамен %.0f%%"), sel.ExamOdds*100)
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

	chromeH := 5 + 2*fm.PadV + len(detailCard)
	if len(detailCard) > 0 {
		chromeH++
	}
	paneH := min(max(height-chromeH-4, 5), 16)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}
	selStart, selEnd := -1, -1
	if len(rowLines) > 0 && m.CredCursor >= 0 && m.CredCursor < len(rowLines) {
		selStart, selEnd = rowLines[m.CredCursor], rowLines[m.CredCursor]+1
	}
	pane := m.renderModalScrollBodyRange("credentials_body", innerW, paneH, m.CredCursor, selStart, selEnd, bodyLines, paneHits, &lines)
	if len(detailCard) > 0 {
		lines = append(lines, m.Theme.RuleLine(innerW))
		lines = append(lines, detailCard...)
	}
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.CredModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	m.appendModalFooterActions(m.tr("ui.credentials_modal.footer"), []modalActionBtn{
		{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCredentialsModalKey("esc"); return cmd }},
	}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

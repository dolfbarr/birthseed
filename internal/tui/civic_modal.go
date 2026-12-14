package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// OpenCivicModal opens the Civic Office, Electoral Campaigns & Policy Levers modal.
func (m *Model) OpenCivicModal() {
	m.pauseForModal()
	m.CivicNotice = ""
	m.setPaneOffset("civic_body", 0)
	if m.Engine != nil {
		cv := m.Engine.QueryCivicOffice(m.Lang)
		limit := len(cv.Ladder) - 1
		if m.CivicTab == 1 {
			limit = len(cv.CampaignActions) + len(cv.Policies) - 1
		}
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(limit, 0))
	} else {
		m.CivicCursor = 0
	}
	m.ShowCivicModal = true
}

func (m *Model) handleCivicModalKey(key string) (tea.Model, tea.Cmd) {
	cv := m.Engine.QueryCivicOffice(m.Lang)
	switch key {
	case "esc":
		return m, m.closeModal("civic")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "1":
		m.CivicTab = 0
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "2":
		m.CivicTab = 1
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "left", "h":
		if m.CivicTab != 0 {
			m.CivicTab = 0
			m.CivicCursor = 0
			m.CivicNotice = ""
		}
		return m, nil
	case "right", "l":
		if m.CivicTab != 1 {
			m.CivicTab = 1
			m.CivicCursor = 0
			m.CivicNotice = ""
		}
		return m, nil
	case "up", "k":
		if m.CivicCursor > 0 {
			m.CivicCursor--
		}
		m.CivicNotice = ""
		return m, nil
	case "down", "j":
		limit := len(cv.Ladder) - 1
		if m.CivicTab == 1 {
			limit = len(cv.CampaignActions) + len(cv.Policies) - 1
		}
		if m.CivicCursor < limit {
			m.CivicCursor++
		}
		m.CivicNotice = ""
		return m, nil
	case "x":
		raw, _ := sim.MarshalPayload(sim.ResignCivicOfficePayload{})
		m.ShowCivicModal = false
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdResignCivicOffice, Payload: raw})
	case "i":
		raw, _ := sim.MarshalPayload(sim.AcceptIllicitCampaignFundsPayload{})
		m.ShowCivicModal = false
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcceptIllicitCampaignFunds, Payload: raw})
	case "y":
		raw, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
		m.ShowCivicModal = false
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw})
	case "enter":
		if m.CivicTab == 0 {
			if len(cv.Ladder) == 0 {
				return m, nil
			}
			idx := clampInt(m.CivicCursor, 0, len(cv.Ladder)-1)
			m.ShowCivicModal = false
			m.CivicNotice = ""
			return m, m.queuePreview(cv.Ladder[idx].Command)
		}
		totalOps := len(cv.CampaignActions) + len(cv.Policies)
		if totalOps == 0 {
			return m, nil
		}
		idx := clampInt(m.CivicCursor, 0, totalOps-1)
		m.ShowCivicModal = false
		m.CivicNotice = ""
		if idx < len(cv.CampaignActions) {
			return m, m.queuePreview(cv.CampaignActions[idx].Command)
		}
		return m, m.queuePreview(cv.Policies[idx-len(cv.CampaignActions)].Command)
	}
	return m, nil
}

// RenderCivicModal renders the centered Civic Office, Campaigns & Policy Levers dialog.
func (m *Model) RenderCivicModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 92
	cv := m.Engine.QueryCivicOffice(m.Lang)

	boxW := minInt(width-4, 114)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 42)

	minBtn := m.tr("ui.dock.minimize_btn")
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 20)
	title := TruncateTail(m.tr("ui.civic.title")+" · "+cv.CountryName, titleMax, m.Theme.ASCII)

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

	tab0Lbl := "[" + m.tr("ui.civic.tab_ladder") + "]"
	tab1Lbl := "[" + m.tr("ui.civic.tab_policy") + "]"
	tab0St, tab1St := m.Theme.Muted, m.Theme.Muted
	if m.CivicTab == 0 {
		tab0St = m.Theme.Selected
	} else {
		tab1St = m.Theme.Selected
	}
	tabY := len(lines)
	lines = append(lines, FitWidth(tab0St.Render(tab0Lbl)+"  "+tab1St.Render(tab1Lbl), innerW))
	w0 := ansi.StringWidth(tab0Lbl)
	w1 := ansi.StringWidth(tab1Lbl)
	hits = append(hits,
		crimeHitSpec{
			relX: 0, relY: tabY, w: minInt(w0, innerW),
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey("1"); return cmd },
		},
		crimeHitSpec{
			relX: minInt(w0+2, innerW), relY: tabY, w: minInt(w1, maxInt(innerW-w0-2, 0)),
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey("2"); return cmd },
		},
	)

	// Country civic overview banner.
	moUnit := pickLang(ru, "mo", "мес.")
	hdrStats := fmt.Sprintf("%s: %s · %s: %s · %s: %s",
		pickLang(ru, "Regime", "Строй"), cv.CivicTrackText,
		m.tr("ui.civic.next_election"), cv.NextCycleText,
		pickLang(ru, "Term Cap", "Лимит"), cv.TermLimitText)
	lines = append(lines, m.Theme.Badge.Render(FitWidth(hdrStats, innerW)))

	if cv.InOffice {
		perMo := pickLang(ru, "/mo", "/мес.")
		offLine := fmt.Sprintf("%s: %s · %s: %.0f%% · %s: %s%s · %s: %d %s · %s: %.0f",
			m.tr("ui.civic.current_office"), cv.TitleText,
			m.tr("ui.civic.approval"), cv.ApprovalRating,
			pickLang(ru, "Salary", "Оклад"), cv.OfficeSalaryText, perMo,
			pickLang(ru, "Term", "Срок"), cv.TermsRemainingMonths, moUnit,
			pickLang(ru, "Scandal", "Скандал"), cv.ScandalHeat)
		lines = append(lines, m.Theme.Positive.Render(FitWidth(offLine, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.out_of_office"), innerW)))
	}
	if cv.CampaignActive {
		campLine := fmt.Sprintf("%s: %s (%d %s) · %s: %s · +%d%%",
			m.tr("ui.civic.campaign_active"), cv.CampaignTargetText, cv.CampaignMonthsLeft, moUnit,
			m.tr("ui.civic.war_chest"), cv.CampaignWarChestText, cv.CampaignBoostPct)
		lines = append(lines, m.Theme.Warning.Render(FitWidth(campLine, innerW)))
	}
	if cv.TaskforceActive {
		tfLine := fmt.Sprintf("%s (%d %s)", m.tr("modern.civic.policy.anti_corruption_taskforce"), cv.TaskforceMonthsLeft, moUnit)
		lines = append(lines, m.Theme.Positive.Render(FitWidth(tfLine, innerW)))
	}

	var bLines []string
	var bHits []PaneHit
	var rowLines []int

	if m.CivicTab == 0 {
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(len(cv.Ladder)-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.ladder_section"), innerW, m.Theme.ASCII)))

		titleW := 28
		if compact {
			titleW = 19
		}
		bwLbl := pickLang(ru, "BW", "нагр.")
		yrLbl := pickLang(ru, "y+", "л+")
		perMo := pickLang(ru, "/mo", "/м")
		for i, r := range cv.Ladder {
			rowLines = append(rowLines, len(bLines))
			prefix := fmt.Sprintf("  R%d ", r.Rung)
			st := m.Theme.Value
			if r.Current || r.Targeting {
				prefix = fmt.Sprintf("* R%d ", r.Rung)
				st = m.Theme.Positive
			} else if !r.Eligible {
				st = m.Theme.Muted
			}
			if i == m.CivicCursor {
				prefix = fmt.Sprintf("> R%d ", r.Rung)
				st = m.Theme.Selected
			}
			tCol := FitWidth(TruncateTail(r.TitleText, titleW, m.Theme.ASCII), titleW)
			tail := fmt.Sprintf("%s %s%s · %d%s · %d %s · %s",
				r.OddsText, r.SalaryText, perMo, r.MinAge, yrLbl, r.BWCost, bwLbl, r.StatusText)
			line := prefix + tCol + " " + tail
			bLines = append(bLines, st.Render(FitWidth(line, maxInt(innerW-1, 16))))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(innerW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
		if len(cv.Ladder) > 0 {
			sel := cv.Ladder[clampInt(m.CivicCursor, 0, len(cv.Ladder)-1)]
			if !sel.Eligible && sel.BlockReason != "" {
				bLines = append(bLines, m.Theme.Warning.Render(FitWidth(sel.BlockReason, maxInt(innerW-1, 16))))
			}
		}
	} else {
		totalOps := len(cv.CampaignActions) + len(cv.Policies)
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(totalOps-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.actions_section"), innerW, m.Theme.ASCII)))

		bodyW := maxInt(innerW-1, 20)
		lblW := 34
		if compact {
			lblW = 20
		}
		for i, a := range cv.CampaignActions {
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if !a.Eligible {
				st = m.Theme.Muted
			}
			if i == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			tail := a.Detail
			if !a.Eligible && a.BlockReason != "" {
				tail = a.BlockReason
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(a.Label, lblW, m.Theme.ASCII), lblW), tail)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}

		bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.policies_section"), bodyW, m.Theme.ASCII)))
		for j, pol := range cv.Policies {
			idx := len(cv.CampaignActions) + j
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if !pol.Eligible {
				st = m.Theme.Muted
			}
			if idx == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			tail := fmt.Sprintf("[R%d+ · %s]", pol.MinRung, pol.OddsText)
			if !pol.Eligible && pol.BlockReason != "" {
				tail = fmt.Sprintf("[R%d+] %s", pol.MinRung, pol.BlockReason)
			}
			pLblW := 40
			if compact {
				pLblW = 22
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(pol.Label, pLblW, m.Theme.ASCII), pLblW), tail)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := idx
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
	}

	paneH := clampInt(height-len(lines)-5-2*padV, 4, 15)
	reqOff := m.paneOffset("civic_body")
	if m.CivicCursor >= 0 && m.CivicCursor < len(rowLines) {
		rl := rowLines[m.CivicCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "civic_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bLines,
		Hits:     bHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("civic_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CivicNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CivicNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.hint"), innerW)))
	}

	btnY := len(lines)
	var barParts []string
	bx := 0
	addBtn := func(lbl string, st lipgloss.Style, k string) {
		barParts = append(barParts, st.Render(lbl))
		bw := ansi.StringWidth(lbl)
		kCopy := k
		if bx < innerW {
			hits = append(hits, crimeHitSpec{
				relX: bx, relY: btnY, w: minInt(bw, innerW-bx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey(kCopy); return cmd },
			})
		}
		bx += bw + 1
	}
	addBtn("["+m.tr("ui.civic.btn_apply")+"]", m.Theme.Positive, "enter")
	addBtn(pickLang(ru, "[Y: Lobby Policy]", "[Y: Лоббировать]"), m.Theme.Badge, "y")
	illSt := m.Theme.Locked
	if cv.CanAcceptIllicit {
		illSt = m.Theme.Warning
	}
	addBtn("["+m.tr("ui.civic.btn_illicit")+"]", illSt, "i")
	resSt := m.Theme.Locked
	if cv.InOffice || cv.CampaignActive {
		resSt = m.Theme.Warning
	}
	addBtn("["+m.tr("ui.civic.btn_resign")+"]", resSt, "x")

	btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines = append(lines, FitWidth(m.Theme.JoinLeftRight(strings.Join(barParts, " "), m.Theme.Muted.Render(btnEsc), innerW), innerW))
	xw := ansi.StringWidth(btnEsc)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey("esc"); return cmd },
	})

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("civic_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

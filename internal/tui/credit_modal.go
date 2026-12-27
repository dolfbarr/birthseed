package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenCreditModal opens the Credit Score, Active Loans & Credit Line overlay ([C]).
func (m *Model) OpenCreditModal() {
	m.pauseForModal()
	m.openModal("credit")
	m.CreditNotice = ""
	if m.CreditRefiTermMonths != 180 && m.CreditRefiTermMonths != 240 && m.CreditRefiTermMonths != 360 {
		m.CreditRefiTermMonths = 240
	}
	if m.client() != nil {
		loans := m.client().QueryLoans(m.Lang)
		m.CreditCursor = kit.ClampInt(m.CreditCursor, 0, max(len(loans)-1, 0))
	}
}

func (m *Model) handleCreditModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("credit")
		return m, nil
	}
	loans := m.client().QueryLoans(m.Lang)
	ch := m.client().QueryCharacter(m.Lang)
	ru := m.Lang == "ru"
	if len(loans) > 0 {
		m.CreditCursor = kit.ClampInt(m.CreditCursor, 0, len(loans)-1)
	} else {
		m.CreditCursor = 0
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.CreditCursor > 0 {
			m.CreditCursor--
			m.CreditNotice = ""
		}
		return m, nil
	case "down":
		if m.CreditCursor+1 < len(loans) {
			m.CreditCursor++
			m.CreditNotice = ""
		}
		return m, nil
	case "v":
		if m.CreditRefiRateType == sim.RateTypeVariable {
			m.CreditRefiRateType = sim.RateTypeFixed
		} else {
			m.CreditRefiRateType = sim.RateTypeVariable
		}
		m.CreditNotice = ""
		return m, nil
	case "l":
		switch m.CreditRefiTermMonths {
		case 180:
			m.CreditRefiTermMonths = 240
		case 240:
			m.CreditRefiTermMonths = 360
		default:
			m.CreditRefiTermMonths = 180
		}
		m.CreditNotice = ""
		return m, nil
	case "r":
		if len(loans) == 0 {
			m.CreditNotice = kit.PickLang(ru, "No active loan selected.", "Активный займ не выбран.")
			return m, nil
		}
		sel := loans[m.CreditCursor]
		nextType := m.CreditRefiRateType
		if nextType == "" {
			nextType = sim.RateTypeFixed
			if sel.RateType == sim.RateTypeFixed {
				nextType = sim.RateTypeVariable
			}
		}
		termMo := m.CreditRefiTermMonths
		if termMo != 180 && termMo != 240 && termMo != 360 {
			termMo = 240
		}
		raw, _ := sim.MarshalPayload(sim.RefinanceLoanPayload{
			LoanID: sel.LoanID, RateType: nextType, TermMonths: termMo,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdRefinanceLoan, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "z":
		m.CreditPrepayPresetIdx = (m.CreditPrepayPresetIdx + 1) % 4
		m.CreditNotice = ""
		return m, nil
	case "1", "2", "3", "4":
		m.CreditPrepayPresetIdx = int(key[0] - '1')
		m.CreditNotice = ""
		return m, nil
	case "p":
		if len(loans) == 0 {
			m.CreditNotice = kit.PickLang(ru, "No active loan to prepay.", "Нет активного займа для досрочного погашения.")
			return m, nil
		}
		sel := loans[m.CreditCursor]
		pcts := [4]kernel.Amount{10, 25, 50, 100}
		pct := pcts[kit.ClampInt(m.CreditPrepayPresetIdx, 0, 3)]
		pay := (sel.RemainingPrincipal * pct) / 100
		if pay < 10_000 {
			pay = sel.RemainingPrincipal
		}
		raw, _ := sim.MarshalPayload(sim.PrepayLoanPayload{LoanID: sel.LoanID, Amount: pay})
		env := kernel.CommandEnvelope{Type: sim.CmdPrepayLoan, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "d":
		if ch.BankruptMonthsLeft > 0 {
			raw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 10_000})
			env := kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: raw}
			prev := m.client().Preview(m.Lang, env)
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		headroom := ch.CreditLineLimitLocal - ch.CreditLineUsedLocal
		if headroom <= 0 {
			m.CreditNotice = kit.PickLang(ru, "Credit line limit reached — repay before drawing more.", "Лимит кредитной линии исчерпан — сначала погасите долг.")
			return m, nil
		}
		drawAmt := headroom / 4
		if drawAmt < 10_000 {
			drawAmt = headroom
		}
		raw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: drawAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "y":
		var clRow *sim.LoanRow
		for i := range loans {
			if loans[i].LoanKind == sim.LoanKindCreditLine && loans[i].RemainingPrincipal > 0 {
				clRow = &loans[i]
				break
			}
		}
		if clRow == nil {
			m.CreditNotice = kit.PickLang(ru, "No drawn credit line balance to repay.", "Задолженность по кредитной линии отсутствует.")
			return m, nil
		}
		repAmt := clRow.RemainingPrincipal / 2
		if repAmt < 10_000 {
			repAmt = clRow.RemainingPrincipal
		}
		raw, _ := sim.MarshalPayload(sim.RepayCreditLinePayload{LoanID: clRow.LoanID, Amount: repAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdRepayCreditLine, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "s":
		headroom := ch.SBLOCLimitLocal - ch.SBLOCUsedLocal
		drawAmt := headroom / 4
		if drawAmt < 500_000 {
			drawAmt = headroom
		}
		if drawAmt <= 0 {
			drawAmt = 500_000
		}
		raw, _ := sim.MarshalPayload(sim.DrawSBLOCPayload{Amount: drawAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdDrawSBLOC, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "w":
		if ch.SBLOCUsedLocal <= 0 || ch.SBLOCLoanID == 0 {
			m.CreditNotice = kit.PickLang(ru, "No drawn SBLOC balance to repay.", "Задолженность по кредиту под портфель отсутствует.")
			return m, nil
		}
		repAmt := ch.SBLOCUsedLocal / 4
		if repAmt < 100_000 {
			repAmt = ch.SBLOCUsedLocal
		}
		raw, _ := sim.MarshalPayload(sim.RepaySBLOCPayload{LoanID: ch.SBLOCLoanID, Amount: repAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdRepaySBLOC, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "b":
		raw, _ := sim.MarshalPayload(sim.FileBankruptcyPayload{})
		env := kernel.CommandEnvelope{Type: sim.CmdFileBankruptcy, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("credit")
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderCreditModal renders the Active Loans, Credit Score & Credit Line modal.
func (m *Model) RenderCreditModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	loans := m.client().QueryLoans(m.Lang)
	ch := m.client().QueryCharacter(m.Lang)
	hud := m.client().QueryHUD(m.Lang, m.ActiveTimelineID)
	if len(loans) > 0 {
		m.CreditCursor = kit.ClampInt(m.CreditCursor, 0, len(loans)-1)
	}

	fm := kit.ComputeModalFrame(width, height, 106, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(kit.PickLang(ru, "Credit Profile, Loans & Credit Line", "Кредитный профиль и займы"), true, innerW, &lines, &hits)

	headSummary := fmt.Sprintf("%s: %.0f/850 · %s: %s / %s · %s: %s",
		kit.PickLang(ru, "Credit Score", "Рейтинг"), ch.CreditScore,
		kit.PickLang(ru, "Credit Line", "Кред. линия"), ch.CreditLineUsedText, ch.CreditLineLimitText,
		kit.PickLang(ru, "Cash", "Кэш"), m.formatMoney(hud.CashLocal, hud.CashCurrency))
	lines = append(lines, m.Theme.Value.Render(FitWidth(headSummary, innerW)))
	if ch.BankruptMonthsLeft > 0 {
		bnkTxt := fmt.Sprintf("%s (%d %s)", m.tr("ui.credit.bankruptcy_banner"), ch.BankruptMonthsLeft, kit.PickLang(ru, "mo", "мес."))
		lines = append(lines, m.Theme.Critical.Render(FitWidth(bnkTxt, innerW)))
	}
	if ch.SBLOCLimitLocal > 0 || ch.SBLOCUsedLocal > 0 || ch.SBLOCMarginCallCount > 0 {
		callNote := ""
		if ch.SBLOCMarginCallCount > 0 {
			callNote = fmt.Sprintf(kit.PickLang(ru, " · Calls x%d", " · Сброс x%d"), ch.SBLOCMarginCallCount)
		}
		sbHead := fmt.Sprintf(kit.PickLang(ru,
			"SBLOC: %s / %s (50%% Max LTV) · Collat: %s · %.2f%%%s",
			"Залог портфеля: %s / %s (макс 50%%) · База: %s · %.2f%%%s"),

			ch.SBLOCUsedText, ch.SBLOCLimitText, ch.SBLOCCollateralText, ch.SBLOCAnnualRate*100, callNote)
		lines = append(lines, m.Theme.Value.Render(FitWidth(sbHead, innerW)))
		ltvRatio := ch.SBLOCLTVPct / 100.0
		tone := "positive"
		ltvTag := kit.PickLang(ru, "[OK]", "[ОК]")
		if ch.SBLOCLTVPct >= 70.0 {
			tone = "negative"
			ltvTag = kit.PickLang(ru, "[CALL!]", "[СБРОС!]")
		} else if ch.SBLOCLTVPct >= 45.0 {
			tone = "warning"
			ltvTag = kit.PickLang(ru, "[WARN]", "[ВНИМ]")
		}
		barW := min(max(innerW-44, 8), 18)
		if compact {
			barW = min(max(innerW-44, 6), 10)
		}
		bar := RenderMeter(ltvRatio, barW, m.Theme, tone)
		ltvLine := fmt.Sprintf(kit.PickLang(ru,
			"LTV %.1f%% %s [%s] 50%% Draw · Call 70%%",
			"Долг/залог %.1f%% %s [%s] 50%% · Сброс 70%%"),

			ch.SBLOCLTVPct, ltvTag, bar)
		lines = append(lines, ClampLine(ltvLine, innerW))
	} else {
		sbHint := fmt.Sprintf(kit.PickLang(ru,
			"SBLOC (50%% Max LTV): Hold unlocked stocks/bonds >= $10K (Collat: %s)",
			"Кредит под портфель: ликвидные акции/бонды >= $10 тыс. (база %s)"),

			ch.SBLOCCollateralText)
		lines = append(lines, m.Theme.Muted.Render(FitWidth(sbHint, innerW)))
	}
	if !compact {
		lines = append(lines, "")
	}

	if len(loans) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(
			kit.PickLang(ru, "You currently have zero active loans. Use [D] to draw from your personal credit line.",
				"Активных займов нет. Нажмите [D], чтобы воспользоваться кредитной линией."),
			innerW)))
	} else {
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		maxVisible := len(loans)
		if compact && maxVisible > 2 {
			maxVisible = 2
		}
		startIdx := 0
		if len(loans) > maxVisible {
			startIdx = kit.ClampInt(m.CreditCursor-maxVisible/2, 0, len(loans)-maxVisible)
		}
		endIdx := min(startIdx+maxVisible, len(loans))
		for i := startIdx; i < endIdx; i++ {
			ln := loans[i]
			prefix := "  "
			if i == m.CreditCursor {
				prefix = "> "
			}
			colPart := ""
			if ln.CollateralName != "" {
				colPart = " · " + ln.CollateralName
			}
			pmiPart := ""
			if ln.PMISpread > 0 {
				pmiPart = fmt.Sprintf(" (+%.2f%% PMI)", ln.PMISpread*100)
			}
			rateLabel := ln.RateTypeText
			if ln.LoanKind == sim.LoanKindCreditLine {
				rateLabel = kit.PickLang(ru, "Variable", "Плавающая")
			} else if ln.RateType == sim.RateTypeVariable {
				rateLabel = kit.PickLang(ru, "ARM", "Плав. ARM")
			}
			rowTxt := fmt.Sprintf("%s%s (%s)%s · %s: %s · %s%s · %.2f%%%s · %d%s",
				prefix, ln.LoanKindText, rateLabel, colPart,
				kit.PickLang(ru, "Bal", "Ост."), ln.RemainingText,
				ln.MonthlyPaymentText, perMo, ln.AnnualRate*100, pmiPart,
				ln.RemainingMonths, kit.PickLang(ru, "m", "м."))
			st := m.Theme.Value
			if i == m.CreditCursor {
				st = m.Theme.Selected
			}
			relY := len(lines)
			lines = append(lines, st.Render(FitWidth(rowTxt, innerW)))
			idxCopy := i
			hits = append(hits, modalHitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd { mod.CreditCursor = idxCopy; mod.CreditNotice = ""; return nil },
			})
			if i == m.CreditCursor && ln.LoanKind == sim.LoanKindMortgage && !ln.CanRefinance && ln.RefiBlockReason != "" {
				lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+kit.PickLang(ru, "Refi note: ", "Рефинанс.: ")+ln.RefiBlockReason, innerW)))
			}
		}
	}

	refiRate := m.CreditRefiRateType
	if refiRate == "" {
		refiRate = sim.RateTypeFixed
		if len(loans) > 0 && loans[m.CreditCursor].RateType == sim.RateTypeFixed {
			refiRate = sim.RateTypeVariable
		}
	}
	refiTerm := m.CreditRefiTermMonths
	if refiTerm != 180 && refiTerm != 240 && refiTerm != 360 {
		refiTerm = 240
	}
	rateLbl := kit.PickLang(ru, "Fixed", "Фикс.")
	if refiRate == sim.RateTypeVariable {
		rateLbl = kit.PickLang(ru, "ARM Variable", "Плав. ARM")
	}
	vPill := fmt.Sprintf("[V: %s]", rateLbl)
	lPill := fmt.Sprintf("[L: %dm]", refiTerm)
	if ru {
		lPill = fmt.Sprintf("[L: %dм]", refiTerm)
	}
	refiCfgY := len(lines)
	lines = append(lines, FitWidth(
		m.Theme.Label.Render(kit.PickLang(ru, "Refinance terms: ", "Условия реф.: "))+
			m.Theme.Badge.Render(vPill)+" · "+m.Theme.Badge.Render(lPill),
		innerW,
	))
	prefixW := ansi.StringWidth(kit.PickLang(ru, "Refinance terms: ", "Условия реф.: "))
	hits = append(hits,
		modalHitSpec{
			relX: prefixW, relY: refiCfgY, w: min(ansi.StringWidth(vPill), max(innerW-prefixW, 0)),
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey("v"); return cmd },
		},
		modalHitSpec{
			relX: prefixW + ansi.StringWidth(vPill) + 3, relY: refiCfgY, w: min(ansi.StringWidth(lPill), max(innerW-prefixW-ansi.StringWidth(vPill)-3, 0)),
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey("l"); return cmd },
		},
	)
	dtiLines := WrapStyledLines(m.tr("ui.tip.dti"), innerW, m.Theme.Muted)
	if compact && len(dtiLines) > 1 {
		dtiLines = []string{m.Theme.Muted.Render(FitWidth(TruncateTail(m.tr("ui.tip.dti"), innerW, m.Theme.ASCII), innerW))}
	}
	lines = append(lines, dtiLines...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CreditNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CreditNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Positive.Render(FitWidth(
			kit.PickLang(ru, "Choose an action below to preview & confirm.", "Выберите действие ниже для предпросмотра."), innerW)))
	}

	pcts := [4]int{10, 25, 50, 100}
	prePct := pcts[kit.ClampInt(m.CreditPrepayPresetIdx, 0, 3)]
	refiBtn := kit.PickLang(ru, "[R: Refinance]", "[R: Рефинанс.]")
	preBtn := fmt.Sprintf(kit.PickLang(ru, "[P: Prepay %d%%]", "[P: Погасить %d%%]"), prePct)
	sizeBtn := fmt.Sprintf("[Z: %d%%]", prePct)
	drawBtn := kit.PickLang(ru, "[D: Draw Line]", "[D: Взять с линии]")
	repBtn := kit.PickLang(ru, "[Y: Repay Line]", "[Y: Погасить линию]")
	sbDrawBtn := kit.PickLang(ru, "[S: Draw SBLOC]", "[S: Залог+]")
	sbRepBtn := kit.PickLang(ru, "[W: Repay SBLOC]", "[W: Погасить залог]")
	closeBtn := kit.PickLang(ru, "[Esc]", "[Esc]")
	if compact {
		refiBtn = kit.PickLang(ru, "[R:Refi]", "[R:Реф.]")
		preBtn = fmt.Sprintf(kit.PickLang(ru, "[P:%d%%]", "[P:%d%%]"), prePct)
		sizeBtn = "[Z]"
		drawBtn = kit.PickLang(ru, "[D:Draw]", "[D:Снять]")
		repBtn = kit.PickLang(ru, "[Y:Repay]", "[Y:Линия]")
		sbDrawBtn = kit.PickLang(ru, "[S:SBLOC+]", "[S:Залог+]")
		sbRepBtn = kit.PickLang(ru, "[W:SBLOC-]", "[W:Залог-]")
	}
	creditKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey(k); return cmd }
	}
	refiSt := m.Theme.Locked
	if len(loans) > 0 && loans[m.CreditCursor].CanRefinance {
		refiSt = m.Theme.Positive
	}
	preSt := m.Theme.Locked
	if len(loans) > 0 {
		preSt = m.Theme.Badge
	}
	drawSt := m.Theme.Locked
	if ch.CreditLineLimitLocal > ch.CreditLineUsedLocal && ch.BankruptMonthsLeft == 0 {
		drawSt = m.Theme.Badge
	}
	repSt := m.Theme.Locked
	if ch.CreditLineUsedLocal > 0 {
		repSt = m.Theme.Warning
	}
	m.renderModalActionRow([]modalActionBtn{
		{label: refiBtn, style: refiSt, cb: creditKeyCB("r")},
		{label: preBtn, style: preSt, cb: creditKeyCB("p")},
		{label: sizeBtn, style: m.Theme.Muted, cb: creditKeyCB("z")},
		{label: drawBtn, style: drawSt, cb: creditKeyCB("d")},
		{label: repBtn, style: repSt, cb: creditKeyCB("y")},
	}, " ", innerW, &lines, &hits)

	sbDrawSt := m.Theme.Locked
	if ch.SBLOCLimitLocal > ch.SBLOCUsedLocal && ch.BankruptMonthsLeft == 0 {
		sbDrawSt = m.Theme.Positive
	}
	sbRepSt := m.Theme.Locked
	if ch.SBLOCUsedLocal > 0 {
		sbRepSt = m.Theme.Warning
	}
	row2Btns := []modalActionBtn{
		{label: sbDrawBtn, style: sbDrawSt, cb: creditKeyCB("s")},
		{label: sbRepBtn, style: sbRepSt, cb: creditKeyCB("w")},
	}
	if ch.CanFileBankruptcy {
		bkBtn := kit.PickLang(ru, "[B: Bankrupt]", "[B: Банкротство]")
		if compact {
			bkBtn = kit.PickLang(ru, "[B:Bankr]", "[B:Банкр]")
		}
		row2Btns = append(row2Btns, modalActionBtn{label: bkBtn, style: m.Theme.Warning, cb: creditKeyCB("b")})
	}
	m.renderModalActionRowWithRight(row2Btns, " ", modalActionBtn{
		label: closeBtn, style: m.Theme.Muted, cb: creditKeyCB("esc"),
	}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits)
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// OpenCreditModal opens the Credit Score, Active Loans & Credit Line overlay ([C]).
func (m *Model) OpenCreditModal() {
	m.pauseForModal()
	m.ShowCreditModal = true
	m.CreditNotice = ""
	if m.CreditRefiTermMonths != 180 && m.CreditRefiTermMonths != 240 && m.CreditRefiTermMonths != 360 {
		m.CreditRefiTermMonths = 240
	}
	if m.Engine != nil {
		loans := m.Engine.QueryLoans(m.Lang)
		m.CreditCursor = clampInt(m.CreditCursor, 0, maxInt(len(loans)-1, 0))
	}
}

func (m *Model) handleCreditModalKey(key string) (tea.Model, tea.Cmd) {
	if m.Engine == nil {
		m.ShowCreditModal = false
		return m, nil
	}
	loans := m.Engine.QueryLoans(m.Lang)
	ch := m.Engine.QueryCharacter(m.Lang)
	ru := m.Lang == "ru"
	if len(loans) > 0 {
		m.CreditCursor = clampInt(m.CreditCursor, 0, len(loans)-1)
	} else {
		m.CreditCursor = 0
	}

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowCreditModal = false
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
		if m.CreditRefiRateType == modern.RateTypeVariable {
			m.CreditRefiRateType = modern.RateTypeFixed
		} else {
			m.CreditRefiRateType = modern.RateTypeVariable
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
			m.CreditNotice = pickLang(ru, "No active loan selected.", "Активный займ не выбран.")
			return m, nil
		}
		sel := loans[m.CreditCursor]
		nextType := m.CreditRefiRateType
		if nextType == "" {
			nextType = modern.RateTypeFixed
			if sel.RateType == modern.RateTypeFixed {
				nextType = modern.RateTypeVariable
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
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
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
			m.CreditNotice = pickLang(ru, "No active loan to prepay.", "Нет активного займа для досрочного погашения.")
			return m, nil
		}
		sel := loans[m.CreditCursor]
		pcts := [4]kernel.Amount{10, 25, 50, 100}
		pct := pcts[clampInt(m.CreditPrepayPresetIdx, 0, 3)]
		pay := (sel.RemainingPrincipal * pct) / 100
		if pay < 10_000 {
			pay = sel.RemainingPrincipal
		}
		raw, _ := sim.MarshalPayload(sim.PrepayLoanPayload{LoanID: sel.LoanID, Amount: pay})
		env := kernel.CommandEnvelope{Type: sim.CmdPrepayLoan, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "d":
		if ch.BankruptMonthsLeft > 0 {
			raw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 10_000})
			env := kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: raw}
			prev := m.Engine.Preview(m.Lang, env)
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		headroom := ch.CreditLineLimitLocal - ch.CreditLineUsedLocal
		if headroom <= 0 {
			m.CreditNotice = pickLang(ru, "Credit line limit reached — repay before drawing more.", "Лимит кредитной линии исчерпан — сначала погасите долг.")
			return m, nil
		}
		drawAmt := headroom / 4
		if drawAmt < 10_000 {
			drawAmt = headroom
		}
		raw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: drawAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "y":
		var clRow *sim.LoanRow
		for i := range loans {
			if loans[i].LoanKind == modern.LoanKindCreditLine && loans[i].RemainingPrincipal > 0 {
				clRow = &loans[i]
				break
			}
		}
		if clRow == nil {
			m.CreditNotice = pickLang(ru, "No drawn credit line balance to repay.", "Задолженность по кредитной линии отсутствует.")
			return m, nil
		}
		repAmt := clRow.RemainingPrincipal / 2
		if repAmt < 10_000 {
			repAmt = clRow.RemainingPrincipal
		}
		raw, _ := sim.MarshalPayload(sim.RepayCreditLinePayload{LoanID: clRow.LoanID, Amount: repAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdRepayCreditLine, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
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
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "w":
		if ch.SBLOCUsedLocal <= 0 || ch.SBLOCLoanID == 0 {
			m.CreditNotice = pickLang(ru, "No drawn SBLOC balance to repay.", "Задолженность по кредиту под портфель отсутствует.")
			return m, nil
		}
		repAmt := ch.SBLOCUsedLocal / 4
		if repAmt < 100_000 {
			repAmt = ch.SBLOCUsedLocal
		}
		raw, _ := sim.MarshalPayload(sim.RepaySBLOCPayload{LoanID: ch.SBLOCLoanID, Amount: repAmt})
		env := kernel.CommandEnvelope{Type: sim.CmdRepaySBLOC, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
		m.CreditNotice = ""
		return m, m.queuePreview(env)
	case "b":
		raw, _ := sim.MarshalPayload(sim.FileBankruptcyPayload{})
		env := kernel.CommandEnvelope{Type: sim.CmdFileBankruptcy, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.CreditNotice = prev.ErrorText
			return m, nil
		}
		m.ShowCreditModal = false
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
	loans := m.Engine.QueryLoans(m.Lang)
	ch := m.Engine.QueryCharacter(m.Lang)
	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	if len(loans) > 0 {
		m.CreditCursor = clampInt(m.CreditCursor, 0, len(loans)-1)
	}

	boxW := minInt(width-4, 106)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := pickLang(ru, "Credit Profile, Loans & Credit Line", "Кредитный профиль и займы")
	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	headSummary := fmt.Sprintf("%s: %.0f/850 · %s: %s / %s · %s: %s",
		pickLang(ru, "Credit Score", "Рейтинг"), ch.CreditScore,
		pickLang(ru, "Credit Line", "Кред. линия"), ch.CreditLineUsedText, ch.CreditLineLimitText,
		pickLang(ru, "Cash", "Кэш"), m.formatMoney(hud.CashLocal, hud.CashCurrency))
	lines = append(lines, m.Theme.Value.Render(FitWidth(headSummary, innerW)))
	if ch.BankruptMonthsLeft > 0 {
		bnkTxt := fmt.Sprintf("%s (%d %s)", m.tr("ui.credit.bankruptcy_banner"), ch.BankruptMonthsLeft, pickLang(ru, "mo", "мес."))
		lines = append(lines, m.Theme.Critical.Render(FitWidth(bnkTxt, innerW)))
	}
	if ch.SBLOCLimitLocal > 0 || ch.SBLOCUsedLocal > 0 || ch.SBLOCMarginCallCount > 0 {
		callNote := ""
		if ch.SBLOCMarginCallCount > 0 {
			callNote = fmt.Sprintf(pickLang(ru, " · Calls x%d", " · Сброс x%d"), ch.SBLOCMarginCallCount)
		}
		sbHead := fmt.Sprintf(pickLang(ru,
			"SBLOC: %s / %s (50%% Max LTV) · Collat: %s · %.2f%%%s",
			"Залог портфеля: %s / %s (макс 50%%) · База: %s · %.2f%%%s"),
			ch.SBLOCUsedText, ch.SBLOCLimitText, ch.SBLOCCollateralText, ch.SBLOCAnnualRate*100, callNote)
		lines = append(lines, m.Theme.Value.Render(FitWidth(sbHead, innerW)))
		ltvRatio := ch.SBLOCLTVPct / 100.0
		tone := "positive"
		ltvTag := pickLang(ru, "[OK]", "[ОК]")
		if ch.SBLOCLTVPct >= 70.0 {
			tone = "negative"
			ltvTag = pickLang(ru, "[CALL!]", "[СБРОС!]")
		} else if ch.SBLOCLTVPct >= 45.0 {
			tone = "warning"
			ltvTag = pickLang(ru, "[WARN]", "[ВНИМ]")
		}
		barW := minInt(maxInt(innerW-44, 8), 18)
		if compact {
			barW = minInt(maxInt(innerW-44, 6), 10)
		}
		bar := RenderMeter(ltvRatio, barW, m.Theme, tone)
		ltvLine := fmt.Sprintf(pickLang(ru,
			"LTV %.1f%% %s [%s] 50%% Draw · Call 70%%",
			"Долг/залог %.1f%% %s [%s] 50%% · Сброс 70%%"),
			ch.SBLOCLTVPct, ltvTag, bar)
		lines = append(lines, ClampLine(ltvLine, innerW))
	} else {
		sbHint := fmt.Sprintf(pickLang(ru,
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
			pickLang(ru, "You currently have zero active loans. Use [D] to draw from your personal credit line.",
				"Активных займов нет. Нажмите [D], чтобы воспользоваться кредитной линией."), innerW)))
	} else {
		perMo := pickLang(ru, "/mo", "/мес.")
		maxVisible := len(loans)
		if compact && maxVisible > 2 {
			maxVisible = 2
		}
		startIdx := 0
		if len(loans) > maxVisible {
			startIdx = clampInt(m.CreditCursor-maxVisible/2, 0, len(loans)-maxVisible)
		}
		endIdx := minInt(startIdx+maxVisible, len(loans))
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
			if ln.LoanKind == modern.LoanKindCreditLine {
				rateLabel = pickLang(ru, "Variable", "Плавающая")
			} else if ln.RateType == modern.RateTypeVariable {
				rateLabel = pickLang(ru, "ARM", "Плав. ARM")
			}
			rowTxt := fmt.Sprintf("%s%s (%s)%s · %s: %s · %s%s · %.2f%%%s · %d%s",
				prefix, ln.LoanKindText, rateLabel, colPart,
				pickLang(ru, "Bal", "Ост."), ln.RemainingText,
				ln.MonthlyPaymentText, perMo, ln.AnnualRate*100, pmiPart,
				ln.RemainingMonths, pickLang(ru, "m", "м."))
			st := m.Theme.Value
			if i == m.CreditCursor {
				st = m.Theme.Selected
			}
			relY := len(lines)
			lines = append(lines, st.Render(FitWidth(rowTxt, innerW)))
			idxCopy := i
			hits = append(hits, hitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd { mod.CreditCursor = idxCopy; mod.CreditNotice = ""; return nil },
			})
			if i == m.CreditCursor && ln.LoanKind == modern.LoanKindMortgage && !ln.CanRefinance && ln.RefiBlockReason != "" {
				lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+pickLang(ru, "Refi note: ", "Рефинанс.: ")+ln.RefiBlockReason, innerW)))
			}
		}
	}

	refiRate := m.CreditRefiRateType
	if refiRate == "" {
		refiRate = modern.RateTypeFixed
		if len(loans) > 0 && loans[m.CreditCursor].RateType == modern.RateTypeFixed {
			refiRate = modern.RateTypeVariable
		}
	}
	refiTerm := m.CreditRefiTermMonths
	if refiTerm != 180 && refiTerm != 240 && refiTerm != 360 {
		refiTerm = 240
	}
	rateLbl := pickLang(ru, "Fixed", "Фикс.")
	if refiRate == modern.RateTypeVariable {
		rateLbl = pickLang(ru, "ARM Variable", "Плав. ARM")
	}
	vPill := fmt.Sprintf("[V: %s]", rateLbl)
	lPill := fmt.Sprintf("[L: %dm]", refiTerm)
	if ru {
		lPill = fmt.Sprintf("[L: %dм]", refiTerm)
	}
	refiCfgY := len(lines)
	lines = append(lines, FitWidth(
		m.Theme.Label.Render(pickLang(ru, "Refinance terms: ", "Условия реф.: "))+
			m.Theme.Badge.Render(vPill)+" · "+m.Theme.Badge.Render(lPill),
		innerW,
	))
	prefixW := ansi.StringWidth(pickLang(ru, "Refinance terms: ", "Условия реф.: "))
	hits = append(hits,
		hitSpec{
			relX: prefixW, relY: refiCfgY, w: minInt(ansi.StringWidth(vPill), maxInt(innerW-prefixW, 0)),
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey("v"); return cmd },
		},
		hitSpec{
			relX: prefixW + ansi.StringWidth(vPill) + 3, relY: refiCfgY, w: minInt(ansi.StringWidth(lPill), maxInt(innerW-prefixW-ansi.StringWidth(vPill)-3, 0)),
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
			pickLang(ru, "Choose an action below to preview & confirm.", "Выберите действие ниже для предпросмотра."), innerW)))
	}

	pcts := [4]int{10, 25, 50, 100}
	prePct := pcts[clampInt(m.CreditPrepayPresetIdx, 0, 3)]
	refiBtn := pickLang(ru, "[R: Refinance]", "[R: Рефинанс.]")
	preBtn := fmt.Sprintf(pickLang(ru, "[P: Prepay %d%%]", "[P: Погасить %d%%]"), prePct)
	sizeBtn := fmt.Sprintf("[Z: %d%%]", prePct)
	drawBtn := pickLang(ru, "[D: Draw Line]", "[D: Взять с линии]")
	repBtn := pickLang(ru, "[Y: Repay Line]", "[Y: Погасить линию]")
	sbDrawBtn := pickLang(ru, "[S: Draw SBLOC]", "[S: Залог+]")
	sbRepBtn := pickLang(ru, "[W: Repay SBLOC]", "[W: Погасить залог]")
	closeBtn := pickLang(ru, "[Esc]", "[Esc]")
	if compact {
		refiBtn = pickLang(ru, "[R:Refi]", "[R:Реф.]")
		preBtn = fmt.Sprintf(pickLang(ru, "[P:%d%%]", "[P:%d%%]"), prePct)
		sizeBtn = "[Z]"
		drawBtn = pickLang(ru, "[D:Draw]", "[D:Снять]")
		repBtn = pickLang(ru, "[Y:Repay]", "[Y:Линия]")
		sbDrawBtn = pickLang(ru, "[S:SBLOC+]", "[S:Залог+]")
		sbRepBtn = pickLang(ru, "[W:SBLOC-]", "[W:Залог-]")
	}
	btnRelY := len(lines)
	btnSep := " "
	var barStrs []string
	bx := 0
	addActTo := func(rowY int, dst *[]string, x *int, lbl string, st lipgloss.Style, k string) {
		*dst = append(*dst, st.Render(lbl))
		w := ansi.StringWidth(lbl)
		keyCopy := k
		if *x < innerW {
			hits = append(hits, hitSpec{
				relX: *x, relY: rowY, w: minInt(w, innerW-*x),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey(keyCopy); return cmd },
			})
		}
		*x += w + 1
	}
	canRefi := len(loans) > 0 && loans[m.CreditCursor].CanRefinance
	if canRefi {
		addActTo(btnRelY, &barStrs, &bx, refiBtn, m.Theme.Positive, "r")
	} else {
		addActTo(btnRelY, &barStrs, &bx, refiBtn, m.Theme.Locked, "r")
	}
	if len(loans) > 0 {
		addActTo(btnRelY, &barStrs, &bx, preBtn, m.Theme.Badge, "p")
	} else {
		addActTo(btnRelY, &barStrs, &bx, preBtn, m.Theme.Locked, "p")
	}
	addActTo(btnRelY, &barStrs, &bx, sizeBtn, m.Theme.Muted, "z")
	if ch.CreditLineLimitLocal > ch.CreditLineUsedLocal && ch.BankruptMonthsLeft == 0 {
		addActTo(btnRelY, &barStrs, &bx, drawBtn, m.Theme.Badge, "d")
	} else {
		addActTo(btnRelY, &barStrs, &bx, drawBtn, m.Theme.Locked, "d")
	}
	if ch.CreditLineUsedLocal > 0 {
		addActTo(btnRelY, &barStrs, &bx, repBtn, m.Theme.Warning, "y")
	} else {
		addActTo(btnRelY, &barStrs, &bx, repBtn, m.Theme.Locked, "y")
	}
	lines = append(lines, FitWidth(strings.Join(barStrs, btnSep), innerW))

	btn2RelY := len(lines)
	var barStrs2 []string
	bx2 := 0
	if ch.SBLOCLimitLocal > ch.SBLOCUsedLocal && ch.BankruptMonthsLeft == 0 {
		addActTo(btn2RelY, &barStrs2, &bx2, sbDrawBtn, m.Theme.Positive, "s")
	} else {
		addActTo(btn2RelY, &barStrs2, &bx2, sbDrawBtn, m.Theme.Locked, "s")
	}
	if ch.SBLOCUsedLocal > 0 {
		addActTo(btn2RelY, &barStrs2, &bx2, sbRepBtn, m.Theme.Warning, "w")
	} else {
		addActTo(btn2RelY, &barStrs2, &bx2, sbRepBtn, m.Theme.Locked, "w")
	}
	if ch.CanFileBankruptcy {
		bkBtn := pickLang(ru, "[B: Bankrupt]", "[B: Банкротство]")
		if compact {
			bkBtn = pickLang(ru, "[B:Bankr]", "[B:Банкр]")
		}
		addActTo(btn2RelY, &barStrs2, &bx2, bkBtn, m.Theme.Warning, "b")
	}
	leftBar2 := strings.Join(barStrs2, btnSep)
	lines = append(lines, FitWidth(m.Theme.JoinLeftRight(leftBar2, m.Theme.Muted.Render(closeBtn), innerW), innerW))
	cw := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-cw, 0), relY: btn2RelY, w: cw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCreditModalKey("esc"); return cmd },
	})

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

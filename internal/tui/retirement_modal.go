package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenRetirementModal opens the National State Pension & Tax-Advantaged Retirement modal.
func (m *Model) OpenRetirementModal() {
	m.pauseForModal()
	m.RetirementNotice = ""
	if m.client() != nil {
		rv := m.client().QueryRetirement(m.Lang)
		m.RetirementCursor = kit.ClampInt(m.RetirementCursor, 0, max(len(rv.Accounts)-1, 0))
	} else {
		m.RetirementCursor = 0
	}
	m.openModal("retirement")
}

func (m *Model) handleRetirementModalKey(key string) (tea.Model, tea.Cmd) {
	rv := m.client().QueryRetirement(m.Lang)
	ru := m.Lang == "ru"
	switch key {
	case "esc":
		return m, m.closeModal("retirement")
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
		if m.RetirementCursor > 0 {
			m.RetirementCursor--
		}
		m.RetirementNotice = ""
		return m, nil
	case "down", "j":
		if m.RetirementCursor+1 < len(rv.Accounts) {
			m.RetirementCursor++
		}
		m.RetirementNotice = ""
		return m, nil
	case "1":
		if !rv.HasWrapper {
			m.RetirementNotice = m.tr("ui.retirement.none_wrapper")
			return m, nil
		}
		if rv.AgeYears < 18 {
			m.RetirementNotice = kit.PickLang(ru, "Retirement contributions require age 18+.", "Пополнение доступно с 18 лет.")
			return m, nil
		}
		if rv.Quick10Amount <= 0 {
			m.RetirementNotice = kit.PickLang(ru, "No cash or annual contribution limit remaining.", "Нет наличных или остатка годового лимита.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: rv.Quick10Amount})
		m.popModal("retirement")
		m.RetirementNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: raw})
	case "2":
		if !rv.HasWrapper {
			m.RetirementNotice = m.tr("ui.retirement.none_wrapper")
			return m, nil
		}
		if rv.AgeYears < 18 {
			m.RetirementNotice = kit.PickLang(ru, "Retirement contributions require age 18+.", "Пополнение доступно с 18 лет.")
			return m, nil
		}
		if rv.QuickMaxAmount <= 0 {
			m.RetirementNotice = kit.PickLang(ru, "No cash or annual contribution limit remaining.", "Нет наличных или остатка годового лимита.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: rv.QuickMaxAmount})
		m.popModal("retirement")
		m.RetirementNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: raw})
	case "z":
		m.RetirementWithdrawPresetIdx = (m.RetirementWithdrawPresetIdx + 1) % 4
		m.RetirementNotice = ""
		return m, nil
	case "w":
		if len(rv.Accounts) == 0 {
			m.RetirementNotice = kit.PickLang(m.Lang == "ru", "No positive retirement account balance to withdraw.", "Нет активного пенсионного счёта для снятия.")
			return m, nil
		}
		idx := kit.ClampInt(m.RetirementCursor, 0, len(rv.Accounts)-1)
		acct := rv.Accounts[idx]
		if acct.Balance <= 0 && acct.Withdraw25Amount <= 0 {
			m.RetirementNotice = kit.PickLang(m.Lang == "ru", "Selected retirement account balance is zero.", "Баланс выбранного пенсионного счёта равен нулю.")
			return m, nil
		}
		pcts := [4]kernel.Amount{25, 10, 50, 100}
		pct := pcts[kit.ClampInt(m.RetirementWithdrawPresetIdx, 0, 3)]
		drawAmt := (acct.Balance * pct) / 100
		if drawAmt <= 0 {
			drawAmt = acct.Withdraw25Amount
		}
		raw, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{
			CountryISO3: acct.CountryISO3,
			Amount:      drawAmt,
		})
		m.popModal("retirement")
		m.RetirementNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: raw})
	}
	return m, nil
}

// RenderRetirementModal renders the centered State Pension & Tax-Advantaged Retirement modal.
func (m *Model) RenderRetirementModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	rv := m.client().QueryRetirement(m.Lang)
	m.RetirementCursor = kit.ClampInt(m.RetirementCursor, 0, max(len(rv.Accounts)-1, 0))

	fm := kit.ComputeModalFrame(width, height, 96, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(m.tr("ui.retirement.title"), true, innerW, &lines, &hits)

	perMo := kit.PickLang(ru, "/mo", "/мес.")
	moUnit := kit.PickLang(ru, "mo", "мес.")
	yrFull := kit.PickLang(ru, "yr full", "л. полн.")

	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.retirement.state_section"), innerW, m.Theme.ASCII)))
	stateLine := fmt.Sprintf("%s (%s) · %s: %s · %s: %d",
		rv.CountryName, rv.CountryISO3,
		m.tr("ui.retirement.arch"), rv.WrapperArchText,
		m.tr("ui.retirement.stat_age"), rv.StatRetireAge)
	lines = append(lines, m.Theme.Value.Render(FitWidth(stateLine, innerW)))

	ratesLine := fmt.Sprintf("%s: %.1f%% / %.1f%% · %s: %d / %d %s (%d %s)",
		m.tr("ui.retirement.rates"), rv.EmpRatePct, rv.ErRatePct,
		m.tr("ui.retirement.vesting"), rv.CurrentCountryMonths, rv.VestYears*12, moUnit, rv.FullYears, yrFull)
	lines = append(lines, m.Theme.Value.Render(FitWidth(ratesLine, innerW)))
	if rv.TotalizedNoteText != "" {
		lines = append(lines, m.Theme.Badge.Render(FitWidth(fmt.Sprintf("%s: %s", m.tr("ui.retirement.totalized"), rv.TotalizedNoteText), innerW)))
	}

	claimsLine := fmt.Sprintf("%s: %s %s · %s %d: %s · %s 70: %s",
		m.tr("ui.retirement.claim_curves"),
		kit.PickLang(ru, "Now", "Сейчас"), rv.CurrentProjText,
		kit.PickLang(ru, "Age", "В"), rv.StatRetireAge, rv.FRAProjText,
		kit.PickLang(ru, "Age", "В"), rv.DelayedProjText)
	if rv.SocialFloorText != "" {
		claimsLine += fmt.Sprintf(" · %s: %s", kit.PickLang(ru, "Floor", "Мин."), rv.SocialFloorText)
	}
	lines = append(lines, m.Theme.Positive.Render(FitWidth(claimsLine, innerW)))

	maxEnt := 4
	if compact {
		maxEnt = 2
	}
	if len(rv.Entitlements) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.retirement.no_contrib"), innerW)))
	} else {
		shown := min(len(rv.Entitlements), maxEnt)
		for i := 0; i < shown; i++ {
			ent := rv.Entitlements[i]
			eLine := fmt.Sprintf("  %s (%s) · %d/%d %s · %s · %s%s",
				ent.CountryName, ent.CountryISO3, ent.ContribMonths, ent.VestMonths, moUnit, ent.StatusText, ent.MonthlyText, perMo)
			st := m.Theme.Muted
			if ent.Vested || ent.IsProvident {
				st = m.Theme.Value
			}
			lines = append(lines, st.Render(FitWidth(eLine, innerW)))
		}
	}

	if !compact {
		lines = append(lines, "")
	}
	wrapHeader := m.tr("ui.retirement.wrapper_section")
	if rv.TotalRetBalanceUSD > 0 {
		wrapHeader = fmt.Sprintf("%s · %s: %s", wrapHeader, kit.PickLang(ru, "Total Balance", "Общий баланс"), rv.TotalRetBalanceText)
	}
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(wrapHeader, innerW, m.Theme.ASCII)))

	if rv.HasWrapper {
		wLine := fmt.Sprintf("%s (%s) · %s: %s / %s",
			rv.WrapperName, rv.TaxTreatmentText,
			m.tr("ui.retirement.cap_ytd"), rv.YTDContribText, rv.AnnualCapText)
		lines = append(lines, m.Theme.Value.Render(FitWidth(wLine, innerW)))

		matchPrefix := ""
		if rv.MatchRatePct > 0 {
			src := kit.PickLang(ru, "Employer", "Работод.")
			if rv.IsStateMatch {
				src = kit.PickLang(ru, "State", "Гос.")
			}
			matchPrefix = fmt.Sprintf("%s: +%.0f%% (%s) · ", m.tr("ui.retirement.match_rate"), rv.MatchRatePct, src)
		}
		ruleLine := fmt.Sprintf("%s%s: %d (%.0f%% %s)",
			matchPrefix, m.tr("ui.retirement.unlock"), rv.UnlockAge, rv.EarlyPenaltyPct, kit.PickLang(ru, "early penalty", "досрочн. штраф"))
		lines = append(lines, m.Theme.Muted.Render(FitWidth(ruleLine, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.retirement.none_wrapper"), innerW)))
	}

	maxAccts := 4
	if compact {
		maxAccts = 2
	}
	if len(rv.Accounts) > 0 {
		startIdx := 0
		if len(rv.Accounts) > maxAccts {
			startIdx = kit.ClampInt(m.RetirementCursor-maxAccts/2, 0, len(rv.Accounts)-maxAccts)
		}
		endIdx := min(startIdx+maxAccts, len(rv.Accounts))
		for i := startIdx; i < endIdx; i++ {
			acct := rv.Accounts[i]
			prefix := "  "
			st := m.Theme.Value
			if i == m.RetirementCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			aLine := fmt.Sprintf("%s%s (%s) · %s · %s · %s %d",
				prefix, acct.WrapperName, acct.CountryISO3, acct.BalanceText, acct.TaxTreatmentText,
				kit.PickLang(ru, "Unlock", "Возраст"), acct.UnlockAge)
			relY := len(lines)
			lines = append(lines, st.Render(FitWidth(aLine, innerW)))
			idxCopy := i
			hits = append(hits, modalHitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd { mod.RetirementCursor = idxCopy; mod.RetirementNotice = ""; return nil },
			})
		}
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.RetirementNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.RetirementNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.retirement.hint"), innerW)))
	}

	canContrib10 := rv.HasWrapper && rv.AgeYears >= 18 && rv.Quick10Amount > 0
	canContribMax := rv.HasWrapper && rv.AgeYears >= 18 && rv.QuickMaxAmount > 0
	canWithdraw := len(rv.Accounts) > 0 && rv.Accounts[m.RetirementCursor].Withdraw25Amount > 0

	c10St := m.Theme.Locked
	if canContrib10 {
		c10St = m.Theme.Positive
	}
	cMaxSt := m.Theme.Locked
	if canContribMax {
		cMaxSt = m.Theme.Positive
	}
	wSt := m.Theme.Locked
	if canWithdraw {
		wSt = m.Theme.Warning
	}

	wPcts := [4]int{25, 10, 50, 100}
	wPct := wPcts[kit.ClampInt(m.RetirementWithdrawPresetIdx, 0, 3)]
	btn1 := "[" + m.tr("ui.retirement.btn_contrib_10") + "]"
	btn2 := "[" + m.tr("ui.retirement.btn_contrib_max") + "]"
	btnW := fmt.Sprintf("[%s %d%%]", m.tr("ui.retirement.btn_withdraw"), wPct)
	btnZ := fmt.Sprintf("[Z: %d%%]", wPct)
	btnEsc := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")

	retKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleRetirementModalKey(k); return cmd }
	}
	m.renderModalActionRowWithRight([]modalActionBtn{
		{label: btn1, style: c10St, cb: retKeyCB("1")},
		{label: btn2, style: cMaxSt, cb: retKeyCB("2")},
		{label: btnW, style: wSt, cb: retKeyCB("w")},
		{label: btnZ, style: m.Theme.Muted, cb: retKeyCB("z")},
	}, " ", modalActionBtn{label: btnEsc, style: m.Theme.Muted, cb: retKeyCB("esc")}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits)
}

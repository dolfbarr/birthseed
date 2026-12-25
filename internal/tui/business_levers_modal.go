package tui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const bizLeversRowCount = 6

var bizCapitalPresetsUSD = []kernel.Amount{
	500_000,    // $5,000
	2_500_000,  // $25,000
	10_000_000, // $100,000
	50_000_000, // $500,000
}

// OpenBusinessLeversModal opens the Business Staffing, Operational Levers & Capital Injection modal (P0-2 / Stage 1).
func (m *Model) OpenBusinessLeversModal(focusCapital bool) {
	bizList := m.cachedBusinesses()
	if len(bizList) == 0 {
		m.SetToast(pickLang(m.Lang == "ru", "No owned business selected.", "Нет выбранного бизнеса."), ToastWarning)
		return
	}
	m.BizCursor = clampInt(m.BizCursor, 0, len(bizList)-1)
	bz := bizList[m.BizCursor]
	m.pauseForModal()
	m.openModal("business_levers")
	m.BizLeversBizID = bz.BusinessID
	m.BizLeversHeadcount = bz.Headcount
	m.BizLeversHasGM = bz.HasGM
	m.BizLeversPricing = bz.PricingLever
	m.BizLeversMarketing = bz.MarketingLever
	m.BizLeversReinvest = bz.ReinvestLever
	m.BizLeversNotice = ""
	m.BizLeversCursor = 0
	if focusCapital {
		m.BizLeversCursor = 5
	}
	m.BizCapitalPresetIdx = clampInt(m.BizCapitalPresetIdx, 0, len(bizCapitalPresetsUSD)-1)
}

func (m *Model) selectedBusinessForLevers() (sim.BusinessRow, bool) {
	bizList := m.cachedBusinesses()
	for _, bz := range bizList {
		if bz.BusinessID == m.BizLeversBizID {
			return bz, true
		}
	}
	if len(bizList) > 0 {
		idx := clampInt(m.BizCursor, 0, len(bizList)-1)
		m.BizLeversBizID = bizList[idx].BusinessID
		return bizList[idx], true
	}
	return sim.BusinessRow{}, false
}

func (m *Model) capitalInjectionAmount(bz sim.BusinessRow) kernel.Amount {
	idx := clampInt(m.BizCapitalPresetIdx, 0, len(bizCapitalPresetsUSD)-1)
	usd := bizCapitalPresetsUSD[idx]
	if c := m.client(); c != nil {
		if amt := c.ConvertCurrencyFX(usd, kernel.ReserveCurrency, bz.Currency); amt > 0 {
			return amt
		}
	}
	return usd
}

func roundLeverStep(v float64) float64 {
	return math.Round(v*100.0) / 100.0
}

func (m *Model) handleBusinessLeversModalKey(key string) (tea.Model, tea.Cmd) {
	bz, ok := m.selectedBusinessForLevers()
	if !ok {
		m.popModal("business_levers")
		return m, m.maybeResumeAutoPlay()
	}
	ru := m.Lang == "ru"
	maxHC := bz.MaxHeadcount
	if maxHC <= 0 {
		maxHC = maxInt(bz.Headcount+10, 50)
	}
	maxStep := bz.MaxHireStep
	if maxStep <= 0 {
		maxStep = 5
	}
	minHC := 0
	maxAllowedHC := minInt(maxHC, bz.Headcount+maxStep)

	adjustRow := func(delta int) {
		switch m.BizLeversCursor {
		case 0: // Headcount (±1 or ±5)
			m.BizLeversHeadcount = clampInt(m.BizLeversHeadcount+delta, minHC, maxAllowedHC)
		case 1: // GM toggle
			m.BizLeversHasGM = !m.BizLeversHasGM
		case 2: // Pricing lever (-0.20..+0.25)
			if bz.PricingLocked {
				m.BizLeversNotice = pickLang(ru, "Brand pricing is locked by franchise agreement.", "Ценообразование зафиксировано договором франшизы.")
				return
			}
			next := roundLeverStep(m.BizLeversPricing + float64(delta)*0.05)
			if next < -0.20 {
				next = -0.20
			}
			if next > 0.25 {
				next = 0.25
			}
			m.BizLeversPricing = next
		case 3: // Marketing lever (0.00..0.30)
			next := roundLeverStep(m.BizLeversMarketing + float64(delta)*0.05)
			if next < 0 {
				next = 0
			}
			if next > 0.30 {
				next = 0.30
			}
			m.BizLeversMarketing = next
		case 4: // Reinvest lever (0.00..0.50)
			next := roundLeverStep(m.BizLeversReinvest + float64(delta)*0.05)
			if next < 0 {
				next = 0
			}
			if next > 0.50 {
				next = 0.50
			}
			m.BizLeversReinvest = next
		case 5: // Capital injection preset
			n := len(bizCapitalPresetsUSD)
			m.BizCapitalPresetIdx = (m.BizCapitalPresetIdx + delta%n + n) % n
		}
		m.BizLeversNotice = ""
	}

	switch key {
	case "esc":
		m.popModal("business_levers")
		m.BizLeversNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		if m.BizLeversCursor > 0 {
			m.BizLeversCursor--
			m.BizLeversNotice = ""
		}
	case "down", "j":
		if m.BizLeversCursor+1 < bizLeversRowCount {
			m.BizLeversCursor++
			m.BizLeversNotice = ""
		}
	case "left", "-":
		adjustRow(-1)
	case "right", "+", "=":
		adjustRow(1)
	case "<", ",", "shift+left":
		if m.BizLeversCursor == 0 {
			adjustRow(-5)
		} else {
			adjustRow(-1)
		}
	case ">", ".", "shift+right":
		if m.BizLeversCursor == 0 {
			adjustRow(5)
		} else {
			adjustRow(1)
		}
	case "space":
		if m.BizLeversCursor == 1 {
			adjustRow(1)
		}
	case "i", "c":
		// Direct capital injection trigger.
		amt := m.capitalInjectionAmount(bz)
		raw, _ := sim.MarshalPayload(sim.InjectBusinessCapitalPayload{
			BusinessID: bz.BusinessID,
			Amount:     amt,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdInjectBusinessCapital, Payload: raw}
		if m.client() != nil {
			prev := m.client().Preview(m.Lang, env)
			if !prev.Valid {
				m.BizLeversNotice = prev.ErrorText
				return m, nil
			}
		}
		m.popModal("business_levers")
		m.BizLeversNotice = ""
		return m, m.queuePreview(env)
	case "enter":
		if m.BizLeversCursor == 5 {
			return m.handleBusinessLeversModalKey("c")
		}
		raw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
			BusinessID:     bz.BusinessID,
			Headcount:      m.BizLeversHeadcount,
			PricingLever:   m.BizLeversPricing,
			MarketingLever: m.BizLeversMarketing,
			ReinvestLever:  m.BizLeversReinvest,
			HasGM:          m.BizLeversHasGM,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: raw}
		if m.client() != nil {
			prev := m.client().Preview(m.Lang, env)
			if !prev.Valid {
				m.BizLeversNotice = prev.ErrorText
				return m, nil
			}
		}
		m.popModal("business_levers")
		m.BizLeversNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderBusinessLeversModal renders the interactive Staffing, Levers & Capital Injection modal (P0-2 / Stage 1).
func (m *Model) RenderBusinessLeversModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	bz, ok := m.selectedBusinessForLevers()
	fm := kit.ComputeModalFrame(width, height, 90, 76)
	innerW := fm.InnerW

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	title := pickLang(ru, "Business Staffing, Levers & Capital", "Штат, рычаги и капитал бизнеса")
	if ok && bz.Name != "" {
		title = bz.Name + " · " + pickLang(ru, "Levers & Capital", "Рычаги и капитал")
	}
	hdrLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(closeBtn)-2, 12), m.Theme.ASCII)), m.Theme.Muted.Render(closeBtn), innerW)

	lines := []string{hdrLine, m.Theme.RuleLine(innerW)}
	if !ok {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No owned business available.", "Нет активного бизнеса."), innerW)))
		placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
		closeW := ansi.StringWidth(closeBtn)
		m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
			_, cmd := mod.handleBusinessLeversModalKey("esc")
			return cmd
		})
		return ClampFrame(placed, width, height)
	}

	hud := m.cachedHUD()
	maxHC := bz.MaxHeadcount
	if maxHC <= 0 {
		maxHC = maxInt(bz.Headcount+10, 50)
	}
	maxStep := bz.MaxHireStep
	if maxStep <= 0 {
		maxStep = 5
	}
	summary1 := fmt.Sprintf("%s: %s · %s: %s · %s: %d/%d",
		pickLang(ru, "Firm Cash", "Касса"), m.formatMoney(bz.Cash, bz.Currency),
		pickLang(ru, "Your Cash", "Ваши средства"), m.formatMoney(hud.CashLocal, hud.CashCurrency),
		pickLang(ru, "Staff", "Штат"), bz.Headcount, maxHC)
	summary2 := fmt.Sprintf("%s: %s · %s: +%d",
		pickLang(ru, "Onboarding / Hire", "Найм / чел."), m.formatMoney(bz.OnboardingCostPerHire, bz.Currency),
		pickLang(ru, "Max Hire Step", "Макс. шаг найма"), maxStep)
	lines = append(lines,
		m.Theme.Value.Render(FitWidth(TruncateTail(summary1, innerW, m.Theme.ASCII), innerW)),
		m.Theme.Muted.Render(FitWidth(TruncateTail(summary2, innerW, m.Theme.ASCII), innerW)),
		m.Theme.RuleLine(innerW),
	)

	hires := maxInt(m.BizLeversHeadcount-bz.Headcount, 0)
	hireCost := kernel.Amount(hires) * bz.OnboardingCostPerHire
	hcDetail := fmt.Sprintf("%d / %d", m.BizLeversHeadcount, maxHC)
	if hires > 0 {
		hcDetail += fmt.Sprintf(" (+%d · %s)", hires, m.formatMoney(hireCost, bz.Currency))
	} else if m.BizLeversHeadcount < bz.Headcount {
		hcDetail += fmt.Sprintf(" (%d)", m.BizLeversHeadcount-bz.Headcount)
	}
	gmVal := pickLang(ru, "Self-Managed (OFF)", "Личное управление (ВЫКЛ)")
	if m.BizLeversHasGM {
		gmVal = pickLang(ru, "General Manager (ON)", "Директор нанят (ВКЛ)")
	}
	priceVal := fmt.Sprintf("%+.0f%%", m.BizLeversPricing*100)
	if bz.PricingLocked {
		priceVal += pickLang(ru, " (Locked)", " (Фикс.)")
	}
	capAmt := m.capitalInjectionAmount(bz)

	rows := []struct {
		label string
		value string
		hint  string
	}{
		{pickLang(ru, "Headcount", "Численность штата"), hcDetail, pickLang(ru, "[←/→ ±1] [</ > ±5]", "[←/→ ±1] [</ > ±5]")},
		{pickLang(ru, "General Manager", "Генеральный директор"), gmVal, pickLang(ru, "[Space/←/→]", "[Пробел/←/→]")},
		{pickLang(ru, "Pricing Lever", "Ценообразование"), priceVal, "[-20%..+25%]"},
		{pickLang(ru, "Marketing Lever", "Маркетинг"), fmt.Sprintf("%.0f%%", m.BizLeversMarketing*100), "[0%..30%]"},
		{pickLang(ru, "Reinvest Lever", "Реинвестирование"), fmt.Sprintf("%.0f%%", m.BizLeversReinvest*100), "[0%..50%]"},
		{pickLang(ru, "Inject Capital", "Внести капитал"), m.formatMoney(capAmt, bz.Currency), pickLang(ru, "[←/→ Amount] [Enter/C: Inject]", "[←/→ Сумма] [Enter/C: Внести]")},
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec
	for i, r := range rows {
		if i == 5 {
			lines = append(lines, m.Theme.RuleLine(innerW))
		}
		sel := i == m.BizLeversCursor
		prefix := "  "
		st := m.Theme.Value
		if sel {
			prefix = "> "
			st = m.Theme.Selected
		}
		left := fmt.Sprintf("%s%s: %s", prefix, r.label, r.value)
		rowLine := ClampLine(joinLeftRightOpt(left, r.hint, innerW, m.Theme.ASCII), innerW)
		relY := len(lines)
		lines = append(lines, st.Render(rowLine))
		idxCopy := i
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.BizLeversCursor = idxCopy
				mod.BizLeversNotice = ""
				return nil
			},
		})
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.BizLeversNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(TruncateTail(m.BizLeversNotice, innerW, m.Theme.ASCII), innerW)))
	}
	foot := pickLang(ru, "[Enter] Apply Levers / Inject · [C] Inject Capital · [Esc] Close", "[Enter] Применить / Внести · [C] Внести капитал · [Esc] Закрыть")
	lines = append(lines, m.Theme.Footer.Render(FitWidth(TruncateTail(foot, innerW, m.Theme.ASCII), innerW)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	closeW := ansi.StringWidth(closeBtn)
	m.addHit(startX+maxInt(innerW-closeW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		_, cmd := mod.handleBusinessLeversModalKey("esc")
		return cmd
	})
	for _, h := range hits {
		m.addHit(startX+h.relX, startY+h.relY, minInt(startX+h.relX+h.w-1, width-1), startY+h.relY, h.cb)
	}
	return ClampFrame(placed, width, height)
}

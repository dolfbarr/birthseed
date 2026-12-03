package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// RenderHUD renders the borderless 2-line HUD + 1 thin 6-tab/rule separator (strictly 3 lines total),
// adapting cleanly between Wide (>=100 cols) and Compact (80..99 cols) tiers.
func (m *Model) RenderHUD(hud sim.HUDView, width int) string {
	compact := width < CompactBreakpointW

	// Line 1: WORLDLINE · Date · Age · City (ISO3) · [Cadence] · Focus · Timeline · [LANG]
	brand := m.Theme.Brand.Render("WORLDLINE")
	ageLabel := fmt.Sprintf("Age %d", hud.AgeYears)
	if m.Lang == "ru" {
		ageLabel = fmt.Sprintf("%d л.", hud.AgeYears)
	}
	var left1, right1 string
	if compact {
		left1 = fmt.Sprintf("%s %s · %s · %s · [%s]",
			brand,
			m.Theme.Value.Render(hud.Date),
			m.Theme.Value.Render(ageLabel),
			m.Theme.Value.Render(hud.CityName),
			m.Theme.Badge.Render(hud.Cadence),
		)
		right1 = m.Theme.Badge.Render("[" + strings.ToUpper(m.Lang) + "]")
	} else {
		left1 = fmt.Sprintf("%s %s · %s · %s (%s) · [%s] · %s",
			brand,
			m.Theme.Value.Render(hud.Date),
			m.Theme.Value.Render(ageLabel),
			m.Theme.Value.Render(hud.CityName),
			m.Theme.Muted.Render(hud.CountryISO3),
			m.Theme.Badge.Render(hud.Cadence),
			m.Theme.Value.Render(hud.FocusText),
		)
		if m.Theme.ASCII {
			right1 = fmt.Sprintf("%s [%s]",
				m.Theme.Muted.Render("#"+hud.ActiveTimelineName),
				m.Theme.Badge.Render(strings.ToUpper(m.Lang)),
			)
		} else {
			right1 = fmt.Sprintf("%s [%s]",
				m.Theme.Muted.Render("▸ "+hud.ActiveTimelineName),
				m.Theme.Badge.Render(strings.ToUpper(m.Lang)),
			)
		}
	}
	line1 := joinLeftRight(left1, right1, width)

	// Line 2: Compact 4-cell gauges (HP, Stress), BW, Cash, NetW, Debt, and critical status pills.
	hpLbl := m.tr("hud.hp")
	stLbl := m.tr("hud.stress")
	cashLbl := m.tr("hud.cash")
	nwLbl := m.tr("hud.nw")
	debtLbl := m.tr("hud.debt")

	hpStyle := m.Theme.Positive
	if hud.Health < 40 {
		hpStyle = m.Theme.Negative
	} else if hud.Health < 65 {
		hpStyle = m.Theme.Warning
	}
	stStyle := m.Theme.Positive
	if hud.Stress >= 75 {
		stStyle = m.Theme.Negative
	} else if hud.Stress >= 50 {
		stStyle = m.Theme.Warning
	}
	bwStyle := m.Theme.Value
	if hud.BandwidthUsed > hud.BandwidthCap {
		bwStyle = m.Theme.Negative
	}

	var parts2 []string
	if compact {
		parts2 = []string{
			fmt.Sprintf("%s %s", m.Theme.Label.Render(hpLbl), hpStyle.Render(fmt.Sprintf("%.0f", hud.Health))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(stLbl), stStyle.Render(fmt.Sprintf("%.0f", hud.Stress))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render("BW"), bwStyle.Render(fmt.Sprintf("%d/%d", hud.BandwidthUsed, hud.BandwidthCap))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(cashLbl), m.Theme.Value.Render(sim.FormatCompactMoney(hud.CashLocal, hud.CashSymbol))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(nwLbl), m.Theme.Positive.Render(sim.FormatCompactMoney(hud.NetWorthUSD, "$"))),
		}
	} else {
		parts2 = []string{
			fmt.Sprintf("%s %s %.0f", m.Theme.Label.Render(hpLbl), hpStyle.Render(RenderGauge4(hud.Health, m.Theme.ASCII)), hud.Health),
			fmt.Sprintf("%s %s %.0f", m.Theme.Label.Render(stLbl), stStyle.Render(RenderGauge4(hud.Stress, m.Theme.ASCII)), hud.Stress),
			fmt.Sprintf("%s %s", m.Theme.Label.Render("BW"), bwStyle.Render(fmt.Sprintf("%d/%d", hud.BandwidthUsed, hud.BandwidthCap))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(cashLbl), m.Theme.Value.Render(sim.FormatCompactMoney(hud.CashLocal, hud.CashSymbol))),
			fmt.Sprintf("%s %s", m.Theme.Label.Render(nwLbl), m.Theme.Positive.Render(sim.FormatCompactMoney(hud.NetWorthUSD, "$"))),
			fmt.Sprintf("%s %s/m", m.Theme.Label.Render(debtLbl), m.Theme.Value.Render(sim.FormatCompactMoney(hud.MonthlyDebtUSD, "$"))),
		}
	}
	var pills []string
	if hud.PendingInterrupts > 0 {
		pills = append(pills, m.Theme.Critical.Render(fmt.Sprintf("! %d", hud.PendingInterrupts)))
	}
	if hud.ChronicBurnout {
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.burnout")))
	}
	if hud.Bankrupt {
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.bankrupt")))
	}
	switch hud.LegalStatus {
	case modern.LegalStatusIncarcerated:
		pills = append(pills, m.Theme.Critical.Render(m.tr("ui.status.incarcerated")))
	case modern.LegalStatusIndicted:
		pills = append(pills, m.Theme.Critical.Render(m.tr("ui.status.indicted")))
	case modern.LegalStatusUnderAudit:
		pills = append(pills, m.Theme.Warning.Render(m.tr("ui.status.audit")))
	}
	if !hud.Alive && m.Engine.State.ActiveActorID != 0 {
		pills = append(pills, m.Theme.Critical.Render(m.tr("ui.status.deceased")))
	}
	line2 := joinLeftRight(strings.Join(parts2, "  "), strings.Join(pills, " "), width)

	// Line 3: 6 compact tab headers embedded into a thin horizontal rule.
	tabKeys := []string{
		"tab.desk.short",
		"tab.markets.short",
		"tab.career.short",
		"tab.business.short",
		"tab.social.short",
		"tab.world.short",
	}
	var tabs []string
	for i, k := range tabKeys {
		label := fmt.Sprintf("[%d] %s", i+1, m.tr(k))
		if Tab(i) == m.ActiveTab {
			tabs = append(tabs, m.Theme.TabActive.Render(label))
		} else {
			tabs = append(tabs, m.Theme.TabIdle.Render(label))
		}
	}
	sep := "  "
	if compact {
		sep = " "
	}
	tabStrip := strings.Join(tabs, sep)
	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	rem := width - ansi.StringWidth(tabStrip) - 1
	if rem < 0 {
		rem = 0
	}
	line3 := ClampLine(tabStrip+" "+m.Theme.Rule.Render(strings.Repeat(ruleChar, rem)), width)

	return strings.Join([]string{
		ClampLine(line1, width),
		ClampLine(line2, width),
		line3,
	}, "\n")
}

func (m *Model) tr(key string) string {
	return m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(key, nil))
}

func (m *Model) trParams(key string, params map[string]kernel.ParamValue) string {
	return m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef(key, params))
}

func joinLeftRight(left, right string, width int) string {
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		return ClampLine(left, width)
	}
	if lw+rw+1 >= width {
		availLeft := width - rw - 1
		if availLeft < 4 {
			return ClampLine(left, width)
		}
		return ansi.Truncate(left, availLeft, "…") + " " + right
	}
	return left + strings.Repeat(" ", width-lw-rw) + right
}

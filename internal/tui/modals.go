package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

// RenderTooSmallGate renders the fullscreen guard whenever terminal dimensions are below 80x24.
func (m *Model) RenderTooSmallGate(width, height int) string {
	title := m.Theme.Critical.Render(m.tr("ui.too_small.title"))
	body := m.Theme.Value.Render(m.trParams("ui.too_small.body", map[string]kernel.ParamValue{
		"W": kernel.IntParam(int64(width)),
		"H": kernel.IntParam(int64(height)),
	}))
	boxW := minInt(maxInt(width-4, 24), 56)
	box := m.Theme.ModalBox.Width(boxW).Render(title + "\n\n" + body)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

// RenderLaunchFork renders the Age-0 New Life Launch Screen with 7-region UN WPP 2024 random birth filter
// and a 186-country / 1,116-city searchable Sandbox birthplace picker with full mouse & keyboard support.
func (m *Model) RenderLaunchFork(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	sum := m.Engine.QuerySimLODSummary()
	boxW := minInt(width-4, 94)
	innerW := maxInt(boxW-6, 40)
	compactH := height <= 25

	trueMark := "( ) "
	customMark := "( ) "
	if m.LaunchMode == modern.LaunchModeRandomBirth {
		trueMark = "(●) "
		if m.Theme.ASCII {
			trueMark = "(*) "
		}
	} else {
		customMark = "(●) "
		if m.Theme.ASCII {
			customMark = "(*) "
		}
	}

	worldBadge := fmt.Sprintf("%d countries · %d cities", sum.TotalCountries, sum.TotalCities)
	if ru {
		worldBadge = fmt.Sprintf("%d стран · %d гор.", sum.TotalCountries, sum.TotalCities)
	}
	lines := []string{
		joinLeftRight(
			m.Theme.Brand.Render("WORLDLINE")+"  "+m.Theme.PanelTitle.Render(m.tr("ui.launch.title")),
			m.Theme.Muted.Render(worldBadge),
			innerW,
		),
		m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s  ·  v%s  ·  Seed #%d", m.tr("ui.launch.subtitle"), sim.SimVersion, m.Seed), innerW)),
	}
	if !compactH {
		lines = append(lines, "")
	}

	mode1RelY := len(lines)
	if m.LaunchMode == modern.LaunchModeRandomBirth {
		lines = append(lines,
			m.Theme.Selected.Render(FitWidth(trueMark+m.tr("ui.launch.mode_true"), innerW)),
			m.Theme.Muted.Render(FitWidth(customMark+m.tr("ui.launch.mode_custom"), innerW)),
		)
	} else {
		lines = append(lines,
			m.Theme.Muted.Render(FitWidth(trueMark+m.tr("ui.launch.mode_true"), innerW)),
			m.Theme.Selected.Render(FitWidth(customMark+m.tr("ui.launch.mode_custom"), innerW)),
		)
	}
	mode2RelY := mode1RelY + 1

	type rowHit struct {
		relY int
		idx  int
	}
	var regionHits []rowHit
	var cityHits []rowHit
	famRelY := -1

	var hintText string
	if m.LaunchMode == modern.LaunchModeRandomBirth {
		if !compactH {
			lines = append(lines, "")
		}
		lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.launch.region_label")+":", innerW)))
		regions := m.Engine.QueryBirthRegions()
		activeKey := sim.NormalizeBirthRegion(m.LaunchBirthRegion)
		for i, r := range regions {
			if r.Key == activeKey {
				m.LaunchRegionCursor = i
			}
			prefix := "  "
			mark := "[ ] "
			if r.Key == activeKey {
				prefix = "> "
				mark = "[●] "
				if m.Theme.ASCII {
					mark = "[*] "
				}
			}
			name := m.tr("ui.launch.region." + r.Key)
			left := fmt.Sprintf("%s%s%s (%d)", prefix, mark, name, r.CountryCount)
			topN := 3
			if innerW < 76 {
				topN = 2
			}
			if len(r.TopShares) < topN {
				topN = len(r.TopShares)
			}
			parts := make([]string, 0, topN)
			for j := 0; j < topN; j++ {
				parts = append(parts, fmt.Sprintf("%s %.0f%%", r.TopShares[j].ISO3, r.TopShares[j].SharePct))
			}
			right := ""
			if len(parts) > 0 {
				right = pickLang(ru, "Top: ", "Топ: ") + strings.Join(parts, ", ")
			}
			row := FitWidth(joinLeftRight(left, right, innerW), innerW)
			relY := len(lines)
			if r.Key == activeKey {
				lines = append(lines, m.Theme.Selected.Render(row))
			} else {
				lines = append(lines, m.Theme.Value.Render(row))
			}
			regionHits = append(regionHits, rowHit{relY: relY, idx: i})
		}
		hintText = m.tr("ui.launch.hint_random")
	} else {
		if !compactH {
			lines = append(lines, "")
		}
		matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		m.LaunchCityCursor = clampInt(m.LaunchCityCursor, 0, maxInt(len(matches)-1, 0))
		rightMeta := pickLang(ru,
			fmt.Sprintf("Quick-select · %d total", sum.TotalCities),
			fmt.Sprintf("Быстрый выбор · %d всего", sum.TotalCities))
		if strings.TrimSpace(m.LaunchSearchQuery) != "" {
			if len(matches) == 1 {
				rightMeta = pickLang(ru, "1 match", "Найдено: 1")
			} else {
				rightMeta = pickLang(ru,
					fmt.Sprintf("%d matches", len(matches)),
					fmt.Sprintf("Найдено: %d", len(matches)))
			}
		}
		lines = append(lines, joinLeftRight(
			m.Theme.PanelTitle.Render(m.tr("ui.launch.city_label")+":"),
			m.Theme.Muted.Render(rightMeta),
			innerW,
		))

		var inputLine string
		if m.LaunchSearchQuery == "" {
			inputLine = m.Theme.Badge.Render("> ") + m.Theme.Muted.Render(FitWidth(m.tr("ui.launch.search_placeholder"), innerW-2))
		} else {
			inputLine = m.Theme.Badge.Render("> ") + m.Theme.CharName.Render(FitWidth(m.LaunchSearchQuery+"_", innerW-2))
		}
		lines = append(lines, inputLine)

		famLabel := pickLang(ru, "Auto (Country Distribution)", "Авто (по стране)")
		if m.LaunchFamilyClass != "" {
			famLabel = m.tr("modern.background." + m.LaunchFamilyClass)
		}
		famRelY = len(lines)
		lines = append(lines, FitWidth(
			m.Theme.Label.Render(pickLang(ru, "[Ctrl+B] Family: ", "[Ctrl+B] Семья: "))+m.Theme.Badge.Render(famLabel),
			innerW,
		))

		maxRows := clampInt(height-16, 4, 10)
		if len(matches) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.launch.search_empty"), innerW)))
		} else {
			start := 0
			if m.LaunchCityCursor >= maxRows {
				start = m.LaunchCityCursor - maxRows + 1
			}
			end := minInt(start+maxRows, len(matches))
			perMo := pickLang(ru, "/mo", "/мес.")
			for i := start; i < end; i++ {
				ci := matches[i]
				prefix := "  "
				if i == m.LaunchCityCursor {
					prefix = "> "
				}
				tag := pickLang(ru, "[World]", "[Мир]")
				if ci.Promoted {
					tag = pickLang(ru, "[Core]", "[База]")
				}
				left := fmt.Sprintf("%s%s, %s (%s)", prefix, ci.CityName, ci.CountryName, ci.CountryISO3)
				wageTxt := m.formatMoney(ci.MedianFormalWage, kernel.ResourceID(strings.ToLower(ci.CurrencyCode)))
				right := fmt.Sprintf("%s%s · %s %s",
					wageTxt, perMo,
					costOfLivingWord(ci.COLMult, ru), tag)
				if innerW < 76 {
					right = fmt.Sprintf("%s%s %s", wageTxt, perMo, tag)
				}
				row := FitWidth(joinLeftRight(left, right, innerW), innerW)
				relY := len(lines)
				if i == m.LaunchCityCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else if ci.Promoted {
					lines = append(lines, m.Theme.Positive.Render(row))
				} else {
					lines = append(lines, m.Theme.Value.Render(row))
				}
				cityHits = append(cityHits, rowHit{relY: relY, idx: i})
			}
		}
		hintText = m.tr("ui.launch.hint_sandbox")
	}

	startBtn := pickLang(ru, "[> Begin Life (Age 0)]", "[> Начать жизнь (0 лет)]")
	rerollBtn := pickLang(ru, "[R: Seed]", "[R: Новый сид]")
	iconsBtn := fmt.Sprintf("[V: %s: %s]", pickLang(ru, "Icons", "Иконки"), IconModeLabel(m.IconMode, ru))
	langBtn := "[L: " + strings.ToUpper(m.Lang) + "]"
	settingsBtn := m.tr("ui.settings.nav_btn")
	if innerW < 84 {
		rerollBtn = pickLang(ru, "[R: Seed]", "[R: Сид]")
		iconsBtn = fmt.Sprintf("[V: %s]", IconModeLabel(m.IconMode, ru))
		settingsBtn = m.tr("ui.settings.nav_btn_compact")
	}
	if !compactH {
		lines = append(lines, "")
	}
	btnRelY := len(lines)
	btnSep := "  "
	if innerW < 78 {
		btnSep = " "
	}
	btnLine := m.Theme.Positive.Render(startBtn) + btnSep + m.Theme.Badge.Render(rerollBtn) + btnSep +
		m.Theme.Badge.Render(iconsBtn) + btnSep + m.Theme.Badge.Render(langBtn) + btnSep + m.Theme.Muted.Render(settingsBtn)
	lines = append(lines,
		FitWidth(btnLine, innerW),
		m.Theme.Footer.Render(FitWidth(hintText, innerW)),
	)
	if m.StatusMsg != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 3
	startY := maxInt((height-modalH)/2, 0) + 2

	m.addHit(startX, startY+mode1RelY, startX+innerW-1, startY+mode1RelY, func(mod *Model) tea.Cmd {
		mod.LaunchMode = modern.LaunchModeRandomBirth
		mod.StatusMsg = ""
		return nil
	})
	m.addHit(startX, startY+mode2RelY, startX+innerW-1, startY+mode2RelY, func(mod *Model) tea.Cmd {
		mod.LaunchMode = modern.LaunchModeCustomBirth
		mod.LaunchCityCursor = 0
		mod.StatusMsg = ""
		return nil
	})
	for _, rh := range regionHits {
		idx := rh.idx
		y := startY + rh.relY
		m.addHit(startX, y, startX+innerW-1, y, func(mod *Model) tea.Cmd {
			mod.selectLaunchBirthRegion(idx)
			return nil
		})
	}
	for _, ch := range cityHits {
		idx := ch.idx
		y := startY + ch.relY
		m.addHit(startX, y, startX+innerW-1, y, func(mod *Model) tea.Cmd {
			mod.LaunchCityCursor = idx
			return nil
		})
	}
	if famRelY >= 0 {
		y := startY + famRelY
		m.addHit(startX, y, startX+innerW-1, y, func(mod *Model) tea.Cmd {
			mod.cycleLaunchFamilyClass()
			return nil
		})
	}
	sw := ansi.StringWidth(startBtn)
	rw := ansi.StringWidth(rerollBtn)
	iw := ansi.StringWidth(iconsBtn)
	lw := ansi.StringWidth(langBtn)
	fw := ansi.StringWidth(settingsBtn)
	gap := ansi.StringWidth(btnSep)
	bx := startX
	m.addHit(bx, startY+btnRelY, bx+sw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		return mod.launchCharacterFromFork()
	})
	bx += sw + gap
	m.addHit(bx, startY+btnRelY, bx+rw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.rerollLaunchSeed()
		return nil
	})
	bx += rw + gap
	m.addHit(bx, startY+btnRelY, bx+iw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.CycleIconMode()
		return nil
	})
	bx += iw + gap
	m.addHit(bx, startY+btnRelY, bx+lw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.ToggleLang()
		return nil
	})
	bx += lw + gap
	m.addHit(bx, startY+btnRelY, minInt(bx+fw-1, width-1), startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.OpenSettingsModal()
		return nil
	})

	return ClampFrame(placed, width, height)
}

// RenderOpportunityModal renders the multi-choice Opportunity decision dialog with full details and 3 clickable options.
func (m *Model) RenderOpportunityModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	desk := m.Engine.QueryDesk(m.Lang, 4)
	var opp *sim.OpportunityRow
	for i := range desk.Opportunities {
		if desk.Opportunities[i].ID == m.ActiveOppID {
			opp = &desk.Opportunities[i]
			break
		}
	}
	if opp == nil {
		m.ActiveOppID = ""
		return m.RenderFrame()
	}

	hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	boxW := minInt(width-6, 82)
	innerW := boxW - 6
	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}

	badgeTxt := opp.KindLabel
	if opp.CategoryLabel != "" && opp.TierLabel != "" {
		badgeTxt = opp.CategoryLabel + " · " + opp.TierLabel
	}
	minBtn := m.tr("ui.dock.minimize_btn")
	lines := []string{
		joinLeftRight(
			m.Theme.PanelTitle.Render(m.tr("ui.opp_modal.title"))+" "+m.Theme.Muted.Render("["+badgeTxt+"]"),
			m.Theme.Badge.Render(minBtn),
			innerW,
		),
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
		m.Theme.CharName.Render(FitWidth(opp.Title, innerW)),
	}
	for _, dl := range WrapText(opp.Detail, innerW) {
		lines = append(lines, m.Theme.Value.Render(FitWidth(dl, innerW)))
	}
	lines = append(lines,
		m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: %s   ·   %s: %s   ·   %s: %s",
			pickLang(ru, "Full Cost", "Полная цена"), opp.PriceText,
			pickLang(ru, "Your Cash", "Ваши деньги"), m.formatMoney(hud.CashLocal, hud.CashCurrency),
			pickLang(ru, "Time Left", "Срок"), sim.FormatHumanDuration(int(opp.ExpiresIn), m.Lang)), innerW)),
		"",
		m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Choose How to Respond:", "Выберите вариант действий:"), innerW)),
	)

	type choiceHit struct {
		y1, y2 int
		idx    int
	}
	var cHits []choiceHit
	m.OppChoiceCursor = clampInt(m.OppChoiceCursor, 0, maxInt(len(opp.Choices)-1, 0))
	for i, ch := range opp.Choices {
		prefix := "  "
		if i == m.OppChoiceCursor {
			prefix = "> "
		}
		y1 := len(lines)
		lockTag := ""
		if !ch.Affordable {
			lockTag = pickLang(ru, " [Need cash]", " [Нет средств]")
		}
		row := FitWidth(fmt.Sprintf("%s[%d] %s%s", prefix, i+1, ch.Label, lockTag), innerW)
		sub := FitWidth("      "+ch.Summary, innerW)
		switch {
		case !ch.Affordable:
			lines = append(lines, m.Theme.Locked.Render(row), m.Theme.Muted.Render(sub))
		case i == m.OppChoiceCursor:
			lines = append(lines, m.Theme.Selected.Render(row), m.Theme.Value.Render(sub))
		default:
			lines = append(lines, m.Theme.Value.Render(row), m.Theme.Muted.Render(sub))
		}
		if ch.Affordable {
			cHits = append(cHits, choiceHit{y1: y1, y2: y1 + 1, idx: i})
		}
	}

	pinBtn := pickLang(ru, "[P: Pin]", "[P: Закрепить]")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	btnRelY := len(lines) + 1
	lines = append(lines,
		"",
		m.Theme.Badge.Render(pinBtn)+"   "+m.Theme.Muted.Render(closeBtn),
		m.Theme.Footer.Render(FitWidth(m.tr("ui.opp_modal.footer"), innerW)),
	)
	if m.StatusMsg != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalW := lipgloss.Width(modal)
	modalH := strings.Count(modal, "\n") + 1
	startX := maxInt((width-modalW)/2, 0) + 3
	startY := maxInt((height-modalH)/2, 0) + 2
	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, startX+innerW-1, startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	oppCopy := *opp
	for _, ch := range cHits {
		idx := ch.idx
		m.addHit(startX, startY+ch.y1, startX+innerW-1, startY+ch.y2, func(mod *Model) tea.Cmd {
			mod.OppChoiceCursor = idx
			return mod.executeOppChoice(&oppCopy)
		})
	}
	pw := ansi.StringWidth(pinBtn)
	cw := ansi.StringWidth(closeBtn)
	m.addHit(startX, startY+btnRelY, startX+pw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: oppCopy.ID})
		_, _ = mod.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw})
		return nil
	})
	m.addHit(startX+pw+3, startY+btnRelY, startX+pw+3+cw-1, startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.ActiveOppID = ""
		return mod.maybeResumeAutoPlay()
	})

	return ClampFrame(placed, width, height)
}

// RenderActionPreviewModal renders the human-readable 3-part Action Preview modal with clickable Confirm & Cancel buttons.
func (m *Model) RenderActionPreviewModal(prev wire.ActionPreviewDTO, width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	boxW := minInt(width-6, 76)
	innerW := boxW - 6

	dur := decisionDurationMonths(prev.CommandType)
	durLine := pickLang(ru, "Takes effect immediately", "Применяется сразу")
	if dur > 0 {
		durLine = fmt.Sprintf("%s: %s", pickLang(ru, "Implementation time", "Время реализации"), sim.FormatHumanDuration(dur, m.Lang))
	}
	minBtn := m.tr("ui.dock.minimize_btn")
	lines := []string{
		joinLeftRight(
			m.Theme.PanelTitle.Render(fmt.Sprintf("%s — %s", m.tr("ui.preview.title"), humanCommandTitle(prev.CommandType, ru))),
			m.Theme.Badge.Render(minBtn),
			innerW,
		),
		m.Theme.Muted.Render(FitWidth(durLine, innerW)),
		"",
	}
	confirmRelY := -1
	var cancelRelY int
	confirmBtn := pickLang(ru, "[✓ Schedule (Enter)]", "[✓ В план (Enter)]")
	if dur == 0 {
		confirmBtn = pickLang(ru, "[✓ Confirm (Enter)]", "[✓ Принять (Enter)]")
	}
	cancelBtn := pickLang(ru, "[✕ Cancel (Esc)]", "[✕ Отмена (Esc)]")

	if !prev.Valid {
		lines = append(lines,
			m.Theme.Critical.Render(m.tr("ui.preview.invalid")),
			"",
		)
		for _, el := range WrapText(prev.ErrorText, innerW) {
			lines = append(lines, m.Theme.Negative.Render(FitWidth(el, innerW)))
		}
		lines = append(lines, "")
		cancelRelY = len(lines)
		lines = append(lines, m.Theme.Badge.Render(cancelBtn))
	} else {
		// Part 1: Guaranteed Deltas
		lines = append(lines, m.Theme.Badge.Render(m.tr("ui.preview.guaranteed")))
		if len(prev.GuaranteedDeltas) == 0 {
			lines = append(lines, m.Theme.Muted.Render("  "+pickLang(ru, "(none)", "(нет)")))
		} else {
			for _, d := range prev.GuaranteedDeltas {
				row := fmt.Sprintf("  %s: %s -> %s (%s)", d.Label.Text, d.Before, d.After, d.Delta)
				lines = append(lines, m.Theme.Value.Render(FitWidth(row, innerW)))
			}
		}

		// Part 2: Transparent Odds Breakdown
		lines = append(lines, "", m.Theme.Badge.Render(m.tr("ui.preview.odds")))
		if prev.Odds == nil || prev.Odds.Deterministic {
			lines = append(lines, m.Theme.Positive.Render("  "+m.tr("ui.preview.deterministic")))
		} else {
			oddsLine := fmt.Sprintf("  Base %.0f%% -> Final %.0f%%", prev.Odds.BaseRate*100, prev.Odds.FinalOdds*100)
			if ru {
				oddsLine = fmt.Sprintf("  База %.0f%% -> Итого %.0f%%", prev.Odds.BaseRate*100, prev.Odds.FinalOdds*100)
			}
			lines = append(lines, m.Theme.Value.Render(oddsLine))
			for _, f := range prev.Odds.Factors {
				row := fmt.Sprintf("    %s: %+.0f%%", f.Source.Text, f.Delta*100)
				style := m.Theme.Positive
				if f.Delta < 0 {
					style = m.Theme.Negative
				}
				lines = append(lines, style.Render(FitWidth(row, innerW)))
			}
		}

		// Part 3: Success / Failure Outcomes
		if len(prev.OnSuccess) > 0 || len(prev.OnFailure) > 0 {
			lines = append(lines, "", m.Theme.Badge.Render(m.tr("ui.preview.outcomes")))
			for _, d := range prev.OnSuccess {
				row := fmt.Sprintf("  + %s: %s (%s)", d.Label.Text, d.After, d.Delta)
				lines = append(lines, m.Theme.Positive.Render(FitWidth(row, innerW)))
			}
			for _, d := range prev.OnFailure {
				row := fmt.Sprintf("  - %s: %s (%s)", d.Label.Text, d.After, d.Delta)
				lines = append(lines, m.Theme.Negative.Render(FitWidth(row, innerW)))
			}
		}
		lines = append(lines, "")
		confirmRelY = len(lines)
		cancelRelY = confirmRelY
		lines = append(lines, m.Theme.Positive.Render(confirmBtn)+"   "+m.Theme.Muted.Render(cancelBtn))
	}

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalW := lipgloss.Width(modal)
	modalH := strings.Count(modal, "\n") + 1
	startX := maxInt((width-modalW)/2, 0) + 3
	startY := maxInt((height-modalH)/2, 0) + 2
	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, startX+innerW-1, startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	if confirmRelY >= 0 {
		cw := ansi.StringWidth(confirmBtn)
		kw := ansi.StringWidth(cancelBtn)
		m.addHit(startX, startY+confirmRelY, startX+cw-1, startY+confirmRelY, func(mod *Model) tea.Cmd {
			return mod.confirmPendingPreview()
		})
		m.addHit(startX+cw+3, startY+cancelRelY, startX+cw+3+kw-1, startY+cancelRelY, func(mod *Model) tea.Cmd {
			mod.PendingCmd = nil
			mod.ActivePreview = nil
			return mod.maybeResumeAutoPlay()
		})
	} else if cancelRelY >= 0 {
		kw := ansi.StringWidth(cancelBtn)
		m.addHit(startX, startY+cancelRelY, startX+kw-1, startY+cancelRelY, func(mod *Model) tea.Cmd {
			mod.PendingCmd = nil
			mod.ActivePreview = nil
			return mod.maybeResumeAutoPlay()
		})
	}

	return ClampFrame(placed, width, height)
}

// RenderInterruptModal renders the blocking Life Event decision dialog with wrapped text, real effects, and clickable options.
func (m *Model) RenderInterruptModal(intr kernel.PendingInterrupt, width, height int) string {
	m.clearHits()
	boxW := minInt(width-6, 80)
	innerW := boxW - 6

	title := m.Engine.RenderTextRef(m.Lang, intr.Title)
	body := m.Engine.RenderTextRef(m.Lang, intr.Body)
	minBtn := m.tr("ui.dock.minimize_btn")
	lines := []string{
		joinLeftRight(m.Theme.Critical.Render(m.tr("ui.interrupt.title")), m.Theme.Badge.Render(minBtn), innerW),
		"",
		m.Theme.PanelTitle.Render(FitWidth(title, innerW)),
	}
	for _, bl := range WrapText(body, innerW) {
		lines = append(lines, m.Theme.Value.Render(FitWidth(bl, innerW)))
	}
	lines = append(lines, "")

	type choiceHit struct {
		y1, y2 int
		idx    int
	}
	var cHits []choiceHit
	ru := m.Lang == "ru"
	m.InterruptCursor = clampInt(m.InterruptCursor, 0, maxInt(len(intr.Choices)-1, 0))
	for i, ch := range intr.Choices {
		affordable := m.Engine.CanAffordInterruptChoice(intr.StoryletID, ch.ID)
		blocked := m.Engine.IsInterruptChoiceBlocked(intr.StoryletID, ch.ID)
		selectable := affordable && !blocked
		prefix := "  "
		if i == m.InterruptCursor {
			prefix = "> "
		}
		lockTag := ""
		if blocked {
			lockTag = pickLang(ru, " [Condition locked]", " [Недоступно по состоянию]")
		} else if !affordable {
			lockTag = pickLang(ru, " [Need cash]", " [Нет средств]")
		}
		y1 := len(lines)
		row := FitWidth(fmt.Sprintf("%s[%d] %s%s", prefix, i+1, m.Engine.RenderTextRef(m.Lang, ch.Label), lockTag), innerW)
		if !selectable {
			lines = append(lines, m.Theme.Locked.Render(row))
		} else if i == m.InterruptCursor {
			lines = append(lines, m.Theme.Selected.Render(row))
		} else {
			lines = append(lines, m.Theme.Value.Render(row))
		}
		y2 := y1
		if fx := m.Engine.FormatInterruptChoiceEffects(m.Lang, intr.StoryletID, ch.ID); fx != "" {
			fxLines := WrapText(fx, maxInt(innerW-6, 20))
			for _, fl := range fxLines {
				sub := FitWidth("      "+fl, innerW)
				if !selectable {
					lines = append(lines, m.Theme.Muted.Render(sub))
				} else if i == m.InterruptCursor {
					lines = append(lines, m.Theme.Badge.Render(sub))
				} else {
					lines = append(lines, m.Theme.Muted.Render(sub))
				}
				y2++
			}
		}
		if selectable {
			cHits = append(cHits, choiceHit{y1: y1, y2: y2, idx: i})
		}
	}
	if m.StatusMsg != "" {
		lines = append(lines, "", m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}
	lines = append(lines, "", m.Theme.Footer.Render(FitWidth(m.tr("ui.interrupt.choose"), innerW)))
	modal := m.Theme.IntrBox.Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalW := lipgloss.Width(modal)
	modalH := strings.Count(modal, "\n") + 1
	startX := maxInt((width-modalW)/2, 0) + 3
	startY := maxInt((height-modalH)/2, 0) + 2
	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, startX+innerW-1, startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	for _, ch := range cHits {
		idx := ch.idx
		m.addHit(startX, startY+ch.y1, startX+innerW-1, startY+ch.y2, func(mod *Model) tea.Cmd {
			mod.InterruptCursor = idx
			return mod.resolveActiveInterrupt(intr)
		})
	}

	return ClampFrame(placed, width, height)
}

func humanCommandTitle(cmdType string, ru bool) string {
	switch cmdType {
	case sim.CmdBuyAsset:
		return pickLang(ru, "Buy Shares", "Покупка акций")
	case sim.CmdSellAsset:
		return pickLang(ru, "Sell Shares", "Продажа акций")
	case sim.CmdBuyBond:
		return pickLang(ru, "Buy Government Bond", "Покупка гособлигаций")
	case sim.CmdSellBond:
		return pickLang(ru, "Redeem Government Bond", "Погашение гособлигаций")
	case sim.CmdBuyItem:
		return pickLang(ru, "Purchase Item", "Покупка имущества")
	case sim.CmdSellItem:
		return pickLang(ru, "Sell Item", "Продажа имущества")
	case sim.CmdSetLifestyle:
		return pickLang(ru, "Change Lifestyle", "Смена уровня жизни")
	case sim.CmdApplyJob:
		return pickLang(ru, "Job Application", "Отклик на вакансию")
	case sim.CmdRelocate:
		return pickLang(ru, "Move to City", "Переезд в город")
	case sim.CmdPromoteAndRelocate:
		return pickLang(ru, "Move to World City", "Переезд в мировой город")
	case sim.CmdAcceptOpportunity:
		return pickLang(ru, "Opportunity", "Возможность")
	case sim.CmdTakeMortgage:
		return pickLang(ru, "Home Mortgage", "Ипотека на жильё")
	case sim.CmdStartBusiness:
		return pickLang(ru, "Start New Business", "Открытие нового бизнеса")
	case sim.CmdSetBusinessLevers:
		return pickLang(ru, "Update Business Management", "Управление бизнесом")
	case sim.CmdTakeBusinessDebt:
		return pickLang(ru, "Business Credit Line", "Кредит для бизнеса")
	case sim.CmdExitBusiness:
		return pickLang(ru, "Sell Business", "Продажа бизнеса")
	case sim.CmdSocialAction:
		return pickLang(ru, "Relationship Action", "Отношения")
	case sim.CmdMarry:
		return pickLang(ru, "Marriage", "Брак")
	case sim.CmdDivorce:
		return pickLang(ru, "Divorce", "Развод")
	case sim.CmdHaveChild:
		return pickLang(ru, "Welcome Child", "Рождение ребёнка")
	case sim.CmdSwitchActor:
		return pickLang(ru, "Switch Perspective", "Смена персонажа")
	case sim.CmdPassToHeir:
		return pickLang(ru, "Dynastic Succession", "Передача наследства")
	case sim.CmdRetire:
		return pickLang(ru, "Voluntary Retirement", "Выход на пенсию")
	case sim.CmdLobbyPolicy:
		return pickLang(ru, "Policy Campaign", "Политическая кампания")
	case sim.CmdBiotechTherapy:
		return pickLang(ru, "Longevity Therapy", "Терапия долголетия")
	case sim.CmdOffshoreTransfer:
		return pickLang(ru, "Offshore Transfer", "Офшорный перевод")
	case sim.CmdLegalDefense:
		return pickLang(ru, "Legal Counsel", "Юридическая защита")
	case sim.CmdEnrollEducation:
		return pickLang(ru, "Education & Degree", "Образование и диплом")
	case sim.CmdSetChildSchool:
		return pickLang(ru, "Child Schooling Plan", "Обучение ребёнка")
	case sim.CmdRunCampaign:
		return pickLang(ru, "Targeted Opportunity Campaign", "Целевая кампания поиска")
	case sim.CmdToggleJobSearch:
		return pickLang(ru, "Active Job Search", "Активный поиск работы")
	case sim.CmdResignJob:
		return pickLang(ru, "Resign from Current Job", "Уволиться с текущей работы")
	case sim.CmdPublishPaper:
		return pickLang(ru, "Publish Academic Paper", "Публикация научной статьи")
	case sim.CmdFilePatent:
		return pickLang(ru, "File IP Patent", "Подача патентной заявки")
	case sim.CmdSpinoutDeepTech:
		return pickLang(ru, "Deep-Tech Patent Spinout", "Наукоёмкий спин-аут по патенту")
	default:
		return cmdType
	}
}

func costOfLivingWord(col float64, ru bool) string {
	switch {
	case col < 0.85:
		return pickLang(ru, "Low", "Низкие")
	case col < 1.15:
		return pickLang(ru, "Moderate", "Умеренные")
	case col < 1.40:
		return pickLang(ru, "High", "Высокие")
	default:
		return pickLang(ru, "Very High", "Очень высокие")
	}
}

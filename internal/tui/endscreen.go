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

func (m *Model) handleEndScreenKey(key string) (tea.Model, tea.Cmd) {
	sum := m.Engine.QueryLifeSummary(m.Lang)
	switch key {
	case "q":
		m.Quitting = true
		return m, tea.Quit
	case "l":
		m.ToggleLang()
	case "up":
		if m.EndHeirCursor > 0 {
			m.EndHeirCursor--
		}
	case "down":
		if m.EndHeirCursor+1 < len(sum.Heirs) {
			m.EndHeirCursor++
		}
	case "n":
		m.RestartNewLife()
	case "e":
		m.ShowLifeReview = true
		m.LifeReviewScroll = 0
	case "j":
		m.OpenJournalGraph()
	case "esc":
		// Only allow dismissing End Screen if character is still alive (voluntary retirement review).
		if sum.Alive {
			m.ShowEndScreen = false
		}
	case "enter":
		m.continueWithSelectedHeir(sum)
	}
	return m, nil
}

func (m *Model) continueWithSelectedHeir(sum sim.LifeSummaryView) {
	if len(sum.Heirs) == 0 {
		m.RestartNewLife()
		return
	}
	idx := clampInt(m.EndHeirCursor, 0, len(sum.Heirs)-1)
	heir := sum.Heirs[idx]
	if !heir.Eligible {
		if m.Lang == "ru" {
			m.StatusMsg = "Этот наследник несовершеннолетний или недоступен. Выберите другого или начните новую жизнь [N]."
		} else {
			m.StatusMsg = "This person is not eligible (must be living & age 18+). Pick another heir or start a New Life [N]."
		}
		return
	}
	raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: heir.PersonID})
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw}); err != nil {
		m.StatusMsg = err.Error()
		return
	}
	m.ShowEndScreen = false
	m.EndHeirCursor = 0
	m.Playing = false
	m.ActiveTab = TabDesk
	m.syncActiveTimelineHead()
	if m.Lang == "ru" {
		m.StatusMsg = "Династия продолжена: " + heir.Name
	} else {
		m.StatusMsg = "Dynasty continued as " + heir.Name
	}
}

// RestartNewLife creates a fresh deterministic engine with a new seed and returns to the Launch Screen.
func (m *Model) RestartNewLife() {
	m.Playing = false
	m.ShowEndScreen = false
	m.ShowLifeReview = false
	m.ShowJournalGraph = false
	m.ActiveOppID = ""
	m.PendingCmd = nil
	m.ActivePreview = nil
	m.MinimizedModals = nil
	m.ShowMortgageModal = false
	m.ShowJobSearchModal = false
	m.ShowEducationModal = false
	m.ShowActionsHub = false
	m.Seed = nextEntropySeed(m.Seed)
	if nextEng, err := sim.NewModernEngine(m.Seed, kernel.CadenceMonthly); err == nil {
		nextEng.SetDisplayCurrency(m.DisplayCurrency)
		nextEng.SetMeasurementUnits(m.MeasurementUnits)
		if m.RunLog != nil {
			nextEng.SetRunLogger(m.RunLog)
			m.RunLog.Logf("RESTART", "new_seed=%d", m.Seed)
		}
		m.Engine = nextEng
		snap, _ := nextEng.EncodeSnapshot()
		m.Timelines = []TimelineBranch{{
			ID:       "main",
			Name:     "main",
			HeadTick: 0,
			Snapshot: snap,
			History:  map[kernel.Tick][]byte{0: snap},
		}}
		m.ActiveTimelineID = "main"
	}
	m.ShowLaunchFork = true
	m.LaunchSearchQuery = ""
	m.LaunchCityCursor = 0
	m.ActiveTab = TabDesk
	m.JournalScroll = 0
	m.StatusMsg = ""
}

// RenderEndScreen renders the automatic End-of-Life biography and Dynastic Succession screen upon death or retirement.
func (m *Model) RenderEndScreen(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	sum := m.Engine.QueryLifeSummary(m.Lang)

	boxW := minInt(width-4, 110)
	if boxW < 74 {
		boxW = width - 2
	}
	innerW := maxInt(boxW-6, 44)
	compact := boxW < 92

	titleKey := "ui.end.title_death"
	subtitle := fmt.Sprintf("In memory of %s — lived %d years", sum.FullName, sum.AgeYears)
	if ru {
		subtitle = fmt.Sprintf("Памяти %s — прожито лет: %d", sum.FullName, sum.AgeYears)
	}
	if sum.Alive {
		titleKey = "ui.end.title_retire"
		subtitle = fmt.Sprintf("%s retired at age %d — choose your legacy", sum.FullName, sum.AgeYears)
		if ru {
			subtitle = fmt.Sprintf("%s на пенсии в возрасте %d — выберите наследие", sum.FullName, sum.AgeYears)
		}
	}

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	rule := m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW))

	// Build Left Column: Biography & Milestones.
	buildBio := func(colW int) []string {
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Life Biography", "Биография"), colW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s · %s", sum.FullName, sum.Nationality), colW)),
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s -> %s, %s", sum.BirthCityName, sum.FinalCityName, sum.FinalCountryName), colW)),
		}
		if !sum.Alive && sum.DeathCauseText != "" {
			causeLbl := pickLang(ru, "Cause of death: ", "Причина смерти: ")
			for _, wl := range WrapText(m.Icons.Death+causeLbl+sum.DeathCauseText, colW) {
				lines = append(lines, m.Theme.Negative.Render(FitWidth(wl, colW)))
			}
		}
		lines = append(lines,
			m.Theme.Positive.Render(FitWidth(fmt.Sprintf("%s: %s  ·  %s: %s",
				pickLang(ru, "Net Worth", "Капитал"), m.formatMoney(sum.FinalNetWorthUSD, kernel.ReserveCurrency),
				pickLang(ru, "Peak", "Пик"), m.formatMoney(sum.PeakCashUSD, kernel.ReserveCurrency)), colW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %.0f   ·   %s: %.0f",
				pickLang(ru, "Education", "Образование"), sum.Education,
				pickLang(ru, "Reputation", "Репутация"), sum.Reputation), colW)),
		)
		if len(sum.JournalHistory) > 1 {
			cashHist := make([]kernel.Amount, len(sum.JournalHistory))
			for i, pt := range sum.JournalHistory {
				cashHist[i] = pt.CashUSD
			}
			spark := strings.TrimSpace(renderFixedRangeSpark(cashHist, minInt(maxInt(colW-18, 12), 28), m.Theme.ASCII, false))
			lines = append(lines, m.Theme.Label.Render(pickLang(ru, "Wealth Curve: ", "Кривая капитала: "))+m.Theme.Badge.Render(spark))
		}
		lines = append(lines, "", m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Key Moments", "Ключевые события"), colW)))
		maxM := 5
		if compact {
			maxM = 3
		}
		for i, ms := range sum.Milestones {
			if i >= maxM {
				break
			}
			lines = append(lines, m.Theme.Muted.Render(FitWidth(fmt.Sprintf("• %s — %s", ms.Date, ms.Text), colW)))
		}
		return lines
	}

	// Build Right Column: Eligible Heirs / Dynasty Succession.
	type heirHit struct {
		relY int
		idx  int
	}
	var heirHits []heirHit
	buildHeirs := func(colW int) []string {
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.end.heirs"), colW)),
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: %.0f%% + 5%% %s",
				pickLang(ru, "Estate tax", "Налог на наследство"), sum.InheritanceTax*100,
				pickLang(ru, "probate", "оформление")), colW)),
			"",
		}
		if len(sum.Heirs) == 0 {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(m.tr("ui.end.no_heirs"), colW)))
			return lines
		}
		m.EndHeirCursor = clampInt(m.EndHeirCursor, 0, len(sum.Heirs)-1)
		maxH := 7
		if compact {
			maxH = 4
		}
		for i, h := range sum.Heirs {
			if i >= maxH {
				break
			}
			prefix := "  "
			if i == m.EndHeirCursor {
				prefix = "> "
			}
			tag := ""
			if !h.Eligible {
				tag = pickLang(ru, " (under 18)", " (до 18)")
			}
			row := fmt.Sprintf("%s%s · %s · %d%s · %s%s",
				prefix, h.Name, h.RelationText, h.AgeYears, pickLang(ru, "y", "л"), m.formatMoney(h.NetWorthUSD, kernel.ReserveCurrency), tag)
			row = FitWidth(row, colW)
			heirHits = append(heirHits, heirHit{relY: len(lines), idx: i})
			switch {
			case !h.Eligible:
				lines = append(lines, m.Theme.Locked.Render(row))
			case i == m.EndHeirCursor:
				lines = append(lines, m.Theme.Selected.Render(row))
			default:
				lines = append(lines, m.Theme.Value.Render(row))
			}
		}
		return lines
	}

	var bodyBlock string
	var leftW int
	var bioLineCount int
	if compact {
		bioLines := buildBio(innerW)
		bioLineCount = len(bioLines)
		heirLines := buildHeirs(innerW)
		bodyBlock = strings.Join(bioLines, "\n") + "\n" + rule + "\n" + strings.Join(heirLines, "\n")
	} else {
		leftW = innerW * 50 / 100
		rightW := innerW - leftW - 2
		bioLines := buildBio(leftW)
		heirLines := buildHeirs(rightW)
		leftPane := lipgloss.NewStyle().Width(leftW).Render(strings.Join(bioLines, "\n"))
		rightPane := lipgloss.NewStyle().Width(rightW).Render(strings.Join(heirLines, "\n"))
		bodyBlock = lipgloss.JoinHorizontal(lipgloss.Top, leftPane, "  ", rightPane)
	}

	hasEligible := false
	for _, h := range sum.Heirs {
		if h.Eligible {
			hasEligible = true
			break
		}
	}
	contBtn := pickLang(ru, "[Enter: Continue as Heir]", "[Enter: Продолжить за наследника]")
	newBtn := "[N: " + m.tr("ui.end.new_life") + "]"
	dosBtn := "[E: " + m.tr("ui.end.dossier") + "]"
	btnRow := m.Theme.Positive.Render(newBtn) + "  " + m.Theme.Badge.Render(dosBtn)
	if hasEligible {
		btnRow = m.Theme.Selected.Render(contBtn) + "  " + btnRow
	}

	allLines := []string{
		joinLeftRight(m.Theme.Brand.Render("WORLDLINE")+"  "+m.Theme.PanelTitle.Render(m.tr(titleKey)), m.Theme.Muted.Render(subtitle), innerW),
		rule,
		bodyBlock,
		rule,
		ClampLine(btnRow, innerW),
		m.Theme.Footer.Render(FitWidth(m.tr("ui.end.footer"), innerW)),
	}
	if m.StatusMsg != "" {
		allLines = append(allLines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(allLines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	// Register clickable hit-boxes for heirs and action buttons.
	modalW := lipgloss.Width(modal)
	modalH := strings.Count(modal, "\n") + 1
	startX := maxInt((width-modalW)/2, 0)
	startY := maxInt((height-modalH)/2, 0)
	contentX := startX + 3
	bodyStartY := startY + 4 // header + rule
	for _, hh := range heirHits {
		idx := hh.idx
		if compact {
			y := bodyStartY + bioLineCount + 1 + hh.relY
			m.addHit(contentX, y, contentX+innerW-1, y, func(mod *Model) tea.Cmd {
				mod.EndHeirCursor = idx
				mod.continueWithSelectedHeir(mod.Engine.QueryLifeSummary(mod.Lang))
				return nil
			})
		} else {
			y := bodyStartY + hh.relY
			rx := contentX + leftW + 2
			m.addHit(rx, y, contentX+innerW-1, y, func(mod *Model) tea.Cmd {
				mod.EndHeirCursor = idx
				mod.continueWithSelectedHeir(mod.Engine.QueryLifeSummary(mod.Lang))
				return nil
			})
		}
	}
	bodyLinesCount := strings.Count(bodyBlock, "\n") + 1
	btnY := bodyStartY + bodyLinesCount + 1
	cx := contentX
	if hasEligible {
		w := ansi.StringWidth(contBtn)
		m.addHit(cx, btnY, cx+maxInt(w-1, 0), btnY, func(mod *Model) tea.Cmd {
			mod.continueWithSelectedHeir(mod.Engine.QueryLifeSummary(mod.Lang))
			return nil
		})
		cx += w + 2
	}
	nw := ansi.StringWidth(newBtn)
	m.addHit(cx, btnY, cx+maxInt(nw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.RestartNewLife()
		return nil
	})
	cx += nw + 2
	dw := ansi.StringWidth(dosBtn)
	m.addHit(cx, btnY, cx+maxInt(dw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.ShowLifeReview = true
		mod.LifeReviewScroll = 0
		return nil
	})

	return ClampFrame(placed, width, height)
}

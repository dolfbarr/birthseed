package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/tui/kit"
)

func (m *Model) handleEndScreenKey(key string) (tea.Model, tea.Cmd) {
	if m.resetQuitConfirm(key) {
		return m, nil
	}
	sum := m.Engine.QueryLifeSummary(m.Lang)
	switch key {
	case "q":
		return m.handleQuitConfirm()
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
	case "b":
		m.OpenMemoirReader()
	case "e":
		m.ShowLifeReview = true
		m.LifeReviewScroll = 0
	case "j":
		m.OpenJournalGraph()
	case "y":
		m.OpenFamilyTreeModal(true)
	case "g":
		m.OpenBucketListModal(true)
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
		m.StatusMsg = m.Engine.FormatCommandError(m.Lang, err)
		return
	}
	m.ShowEndScreen = false
	m.EndHeirCursor = 0
	m.Playing = false
	m.ActiveTab = TabDesk
	m.syncActiveTimelineHead()
	if heir.IsMinorTrust {
		if m.Lang == "ru" {
			m.StatusMsg = "Династия продолжена под опекой (траст до 18): " + heir.Name
		} else {
			m.StatusMsg = "Dynasty continued under Minor Guardianship Trust (until 18): " + heir.Name
		}
	} else if m.Lang == "ru" {
		m.StatusMsg = "Династия продолжена: " + heir.Name
	} else {
		m.StatusMsg = "Dynasty continued as " + heir.Name
	}
}

// RestartNewLife creates a fresh deterministic engine with a new seed and returns to the Launch Screen.
func (m *Model) RestartNewLife() {
	m.Playing = false
	m.ResumeAfterModal = false
	m.ShowEndScreen = false
	m.ShowLifeReview = false
	m.ShowBookMode = false
	m.BookChapterIdx = 0
	m.ShowMemoirReader = false
	m.MemoirScroll = 0
	m.ShowJournalGraph = false
	m.ShowDiff = false
	m.ShowHelp = false
	m.ShowDrawer = false
	m.ShowSettings = false
	m.ShowAutopilotModal = false
	m.ShowGlobalSearch = false
	m.GlobalSearchQuery = ""
	m.GlobalSearchCursor = 0
	m.ShowInterrupt = false
	m.ActiveOppID = ""
	m.PendingCmd = nil
	m.ActivePreview = nil
	m.MinimizedModals = nil
	m.DecisionQueue = nil
	m.SeenOppIDs = nil
	m.LastDelta = TurnDelta{}
	m.ShowMortgageModal = false
	m.MortCityID = 0
	m.MortCityDefID = ""
	m.MortCityCursor = 0
	m.MortUseMode = ""
	m.MortJointSpouse = false
	m.MortDistressed = false
	m.ShowHousingModal = false
	m.ShowCreditModal = false
	m.ShowRetirementModal = false
	m.ShowJobSearchModal = false
	m.ShowCredentialsModal = false
	m.ShowPlansModal = false
	m.ShowDatingModal = false
	m.ShowFinanceModal = false
	m.ShowDisputeModal = false
	m.ShowContraceptionModal = false
	m.ShowSocialCirclesModal = false
	m.ShowIdentityModal = false
	m.ShowEducationModal = false
	m.ShowFamilyPlanModal = false
	m.ShowEstateModal = false
	m.EstateChildTrustIdx = 0
	m.EstateCharityCauseIdx = 0
	m.EstateFoundationFocusIdx = 0
	m.PrivateDealCursor = 0
	m.ShowMobilityModal = false
	m.ShowWeddingModal = false
	m.WeddingTargetID = 0
	m.WeddingTierIdx = 0
	m.WeddingHoneymoon = false
	m.WeddingPrenup = false
	m.ShowTravelModal = false
	m.ShowFamilyTreeModal = false
	m.FamilyTreeReturnToEnd = false
	m.ShowBucketListModal = false
	m.BucketListReturnToEnd = false
	m.TravelCursor = 0
	m.TravelStyleIdx = 1
	m.TravelCompIdx = 0
	m.ShowCrimeModal = false
	m.CrimeTab = 0
	m.ShowCivicModal = false
	m.CivicTab = 0
	m.ShowActionsHub = false
	cad := kernel.CadenceQuarterly
	if m.Engine != nil && m.Engine.State != nil && m.Engine.State.Clock.Cadence > 0 {
		cad = m.Engine.State.Clock.Cadence
	}
	m.Seed = nextEntropySeed(m.Seed)
	if nextEng, err := sim.NewModernEngine(m.Seed, cad); err == nil {
		nextEng.SetDisplayCurrency(m.DisplayCurrency)
		nextEng.SetMeasurementUnits(m.MeasurementUnits)
		if m.RunLog != nil {
			nextEng.SetRunLogger(m.RunLog)
			m.RunLog.Logf("RESTART", "new_seed=%d", m.Seed)
		}
		m.Engine = nextEng
		m.initRootTimelineBranch()
	}
	m.ShowLaunchFork = true
	m.LaunchSearchQuery = ""
	m.LaunchCityCursor = 0
	m.ActiveTab = TabDesk
	m.FocusedPaneIdx = 0
	m.JournalScroll = 0
	m.QuitConfirmPending = false
	m.ClearToast()
	m.clearHits()
	m.ensureStack().Clear()
	m.ensureDock().Clear()
	m.scrollTracker = kit.NewScrollTracker()
	m.PaneScroll = make(map[string]int)
	m.paneMaxOffsets = make(map[string]int)
	m.MortNotice = ""
	m.HousingNotice = ""
	m.CreditNotice = ""
	m.RetirementNotice = ""
	m.CrimeNotice = ""
	m.CivicNotice = ""
	m.JobModalNotice = ""
	m.CredModalNotice = ""
	m.PlansModalNotice = ""
	m.DatingModalNotice = ""
	m.FinanceModalNotice = ""
	m.DisputeModalNotice = ""
	m.ContraceptionModalNotice = ""
	m.SocialCirclesNotice = ""
	m.IdentityModalNotice = ""
	m.FamilyPlanNotice = ""
	m.EstateNotice = ""
	m.MobilityNotice = ""
	m.TravelNotice = ""
	m.WeddingNotice = ""
	m.SettingsNotice = ""
	m.AutopilotNotice = ""
	m.HubNotice = ""
	m.syncModalStack()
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
	padV, padX := 1, 2
	if height <= 25 {
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 44)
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
	if sum.MemorialSubtitle != "" {
		subtitle = sum.MemorialSubtitle
	}

	rule := m.Theme.RuleLine(innerW)

	// Build Left Column: Biography & Milestones.
	buildBio := func(colW int) []string {
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Life Biography", "Биография"), colW)),
		}
		lines = append(lines, WrapStyledLines(fmt.Sprintf("%s · %s", sum.FullName, sum.Nationality), colW, m.Theme.Value)...)
		lines = append(lines, WrapStyledLines(fmt.Sprintf("%s -> %s, %s", sum.BirthCityName, sum.FinalCityName, sum.FinalCountryName), colW, m.Theme.Muted)...)
		if !sum.Alive && sum.DeathCauseText != "" {
			causeLbl := pickLang(ru, "Cause of death: ", "Причина смерти: ")
			lines = append(lines, WrapStyledLines(m.Icons.Death+causeLbl+sum.DeathCauseText, colW, m.Theme.Negative)...)
		}
		lines = append(lines,
			WrapStyledLines(fmt.Sprintf("%s: %s  ·  %s: %s",
				pickLang(ru, "Net Worth", "Капитал"), m.formatMoney(sum.FinalNetWorthUSD, kernel.ReserveCurrency),
				pickLang(ru, "Peak", "Пик"), m.formatMoney(sum.PeakCashUSD, kernel.ReserveCurrency)), colW, m.Theme.Positive)...,
		)
		lines = append(lines,
			WrapStyledLines(fmt.Sprintf("%s: %.0f  ·  %s: %.0f",
				pickLang(ru, "Education", "Образование"), sum.Education,
				pickLang(ru, "Reputation", "Репутация"), sum.Reputation), colW, m.Theme.Value)...,
		)
		if cv := m.Engine.QueryCrimeLegal(m.Lang); len(cv.Convictions) > 0 || cv.UnderworldRep > 0 || cv.Syndicate.Rank > 0 || cv.Syndicate.InWitnessProtection {
			if len(cv.Convictions) > 0 || cv.UnderworldRep > 0 {
				recNote := fmt.Sprintf("%s: %d · %s: %.0f",
					pickLang(ru, "Convictions", "Судимости"), len(cv.Convictions),
					m.tr("ui.crime.underworld_rep"), cv.UnderworldRep)
				lines = append(lines, WrapStyledLines(recNote, colW, m.Theme.Warning)...)
			}
			if cv.Syndicate.InWitnessProtection {
				lines = append(lines, WrapStyledLines(m.tr("ui.syndicate.witsec_active"), colW, m.Theme.Positive)...)
			} else if cv.Syndicate.Rank > 0 {
				synBio := fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Syndicate", "Синдикат"), cv.Syndicate.RankText, cv.Syndicate.ArchetypeText)
				lines = append(lines, WrapStyledLines(synBio, colW, m.Theme.Warning)...)
			}
		}
		if civ := m.Engine.QueryCivicOffice(m.Lang); civ.InOffice || civ.PeakRung > 0 {
			civLbl := civ.TitleText
			if civLbl == "" {
				civLbl = m.tr(fmt.Sprintf("modern.civic.track.%s", civ.CivicTrack))
			}
			civBio := fmt.Sprintf("%s: R%d · %s", pickLang(ru, "Civic Office", "Госслужба"), maxInt(civ.Rung, civ.PeakRung), civLbl)
			lines = append(lines, WrapStyledLines(civBio, colW, m.Theme.Positive)...)
		}
		if chBio := m.Engine.QueryCharacter(m.Lang); chBio.FoundationActive || chBio.HasPhilanthropistTrait {
			phTxt := pickLang(ru, "Philanthropist", "Меценат")
			if chBio.FoundationActive {
				phTxt = fmt.Sprintf("%s (%s)", chBio.FoundationCorpusText, chBio.FoundationFocusLabel)
			}
			lines = append(lines, WrapStyledLines(fmt.Sprintf("%s: %s", pickLang(ru, "Foundation & Legacy", "Фонд и наследие"), phTxt), colW, m.Theme.Positive)...)
		}
		if sum.DynastyGeneration > 1 || sum.HeirloomCount > 0 {
			dynLine := fmt.Sprintf("%s %d · %s: %d",
				pickLang(ru, "Dynasty Gen", "Династия: Пок."), maxInt(sum.DynastyGeneration, 1),
				pickLang(ru, "Heirlooms", "Реликвий"), sum.HeirloomCount)
			lines = append(lines, WrapStyledLines(dynLine, colW, m.Theme.Badge)...)
		}
		if sum.BucketTotal > 0 {
			blLine := fmt.Sprintf("%s: %d/%d (%s) · [G]",
				pickLang(ru, "Bucket List", "Цели жизни"),
				sum.BucketCompleted, sum.BucketTotal, sum.BucketRatingText)
			lines = append(lines, WrapStyledLines(blLine, colW, m.Theme.Positive)...)
		}
		if len(sum.JournalHistory) > 1 {
			cashHist := make([]kernel.Amount, len(sum.JournalHistory))
			for i, pt := range sum.JournalHistory {
				cashHist[i] = pt.EffectiveNetWorthUSD()
			}
			spark := strings.TrimSpace(renderFixedRangeSpark(cashHist, minInt(maxInt(colW-18, 12), 28), m.Theme.ASCII, false))
			lines = append(lines, ClampLine(m.Theme.Label.Render(pickLang(ru, "Wealth Curve: ", "Кривая капитала: "))+m.Theme.Badge.Render(spark), colW))
		}
		maxM := 4
		if height >= 34 {
			maxM = 5
		}
		if compact || height <= 25 {
			maxM = 2
		}
		if len(sum.Milestones) > 0 {
			lines = append(lines, m.Theme.RuleLine(colW), m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Key Moments", "Ключевые события"), colW, m.Theme.ASCII)))
			rail := "┃ "
			if m.Theme.ASCII {
				rail = "| "
			}
			innerMsW := maxInt(colW-2, 12)
			for i, ms := range sum.Milestones {
				if i >= maxM {
					break
				}
				railSt := m.Theme.RailAccent
				valSt := m.Theme.Value
				switch ms.Tone {
				case "good":
					railSt = m.Theme.RailPositive
					valSt = m.Theme.Positive
				case "bad":
					railSt = m.Theme.RailNegative
					valSt = m.Theme.Negative
				}
				msg := fmt.Sprintf("%s — %s", ms.Date, ms.Text)
				for _, wl := range WrapStyledLines(msg, innerMsW, valSt) {
					lines = append(lines, ClampLine(railSt.Render(rail)+wl, colW))
				}
			}
		}
		return lines
	}

	// Build Right Column: Eligible Heirs / Dynasty Succession (inside ScrollablePane "end_heirs").
	renderHeirsPane := func(colW, targetPaneH int) (hdr []string, paneRendered string, relHits []clickRegion, maxOff, paneH int) {
		estOv := m.Engine.QueryEstateOverview(m.Lang)
		probatePct := estOv.ProbatePct
		if probatePct <= 0 {
			probatePct = 5
		}
		hdr = []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.end.heirs"), colW)),
			WrapStyledLines(fmt.Sprintf("%s: %.0f%% + %d%% %s",
				pickLang(ru, "Estate tax", "Налог на наследство"), sum.InheritanceTax*100,
				probatePct, pickLang(ru, "probate", "оформление")), colW, m.Theme.Muted)[0],
		}
		contentW := maxInt(colW-2, 18)
		var lines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		if len(sum.Heirs) == 0 {
			lines = WrapStyledLines(m.tr("ui.end.no_heirs"), contentW, m.Theme.Warning)
		} else {
			m.EndHeirCursor = clampInt(m.EndHeirCursor, 0, len(sum.Heirs)-1)
			for i, h := range sum.Heirs {
				prefix := "  "
				if i == m.EndHeirCursor {
					prefix = "> "
				}
				tag := ""
				if !h.Eligible {
					tag = pickLang(ru, " (under 18)", " (до 18)")
				} else if h.IsMinorTrust {
					tag = pickLang(ru, " [Trust <18]", " [Траст <18]")
				}
				row := fmt.Sprintf("%s%s · %s · %d%s · %s%s",
					prefix, h.Name, h.RelationText, h.AgeYears, pickLang(ru, "y", "л"), m.formatMoney(h.NetWorthUSD, kernel.ReserveCurrency), tag)
				st := m.Theme.Value
				if i == m.EndHeirCursor {
					st = m.Theme.Selected
				} else if !h.Eligible {
					st = m.Theme.Locked
				}
				startY := len(lines)
				lines = append(lines, WrapStyledLines(row, contentW, st)...)
				endY := len(lines) - 1
				idx := i
				for ly := startY; ly <= endY; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      colW - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.EndHeirCursor = idx
							mod.continueWithSelectedHeir(mod.Engine.QueryLifeSummary(mod.Lang))
							return nil
						},
					})
				}
				if i == m.EndHeirCursor {
					selStartY, selEndY = startY, endY
				}
			}
		}

		paneH = targetPaneH
		if paneH < 1 {
			paneH = minInt(maxInt(len(lines), 1), 6)
		}
		off := m.paneOffset("end_heirs")
		if selStartY >= 0 {
			off = m.ensureCursorVisible("end_heirs", m.EndHeirCursor, selStartY, selEndY, paneH)
		}
		var actualOff int
		paneRendered, relHits, maxOff, actualOff = RenderScrollablePane(ScrollablePane{
			ID:       "end_heirs",
			Width:    colW,
			Height:   paneH,
			Lines:    lines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("end_heirs", actualOff)
		return hdr, paneRendered, relHits, maxOff, paneH
	}

	// Build Pinned Heirloom & Estate Transfer summary for Right Column.
	buildTransferBlock := func(colW int) []string {
		estOv := m.Engine.QueryEstateOverview(m.Lang)
		itemsView := m.Engine.QueryItems(m.Lang)
		var heirloomNames []string
		for _, it := range itemsView.OwnedItems {
			if it.IsHeirloom {
				lbl := it.Name
				if it.HeirloomGenCount > 1 {
					lbl = fmt.Sprintf("%s (G%d)", it.Name, it.HeirloomGenCount)
				}
				heirloomNames = append(heirloomNames, lbl)
			}
		}
		heirloomSummary := pickLang(ru, "None stored", "Нет реликвий")
		if len(heirloomNames) > 0 {
			if len(heirloomNames) <= 2 {
				heirloomSummary = strings.Join(heirloomNames, ", ")
			} else {
				heirloomSummary = fmt.Sprintf("%s, %s (+%d)", heirloomNames[0], heirloomNames[1], len(heirloomNames)-2)
			}
		}
		transferBody := []string{
			fmt.Sprintf("%s: %s · %s", pickLang(ru, "Will", "Воля"), estOv.WillPresetLabel, estOv.HeirshipLabel),
			fmt.Sprintf("%s: %s", pickLang(ru, "Heirlooms", "Реликвии"), heirloomSummary),
		}
		out := []string{m.Theme.RuleLine(colW)}
		return append(out, RenderRailCard(
			pickLang(ru, "Heirloom & Transfer", "Реликвии и передача"),
			transferBody,
			colW,
			m.Theme.RailAccent,
			m.Theme.Badge,
			m.Theme.ASCII,
		)...)
	}

	var bodyBlock string
	var leftW int
	var bioLineCount int
	var heirHdrLen int
	var heirPaneH int
	var heirMaxOff int
	var heirRelHits []clickRegion
	var rightW int
	if compact {
		bioLines := buildBio(innerW)
		bioLineCount = len(bioLines)
		maxAvailHeirs := maxInt(height-bioLineCount-9-2*padV, 2)
		var transferBlock []string
		heirHBudget := minInt(maxAvailHeirs, 4)
		if height >= 26 && maxAvailHeirs >= 6 {
			transferBlock = buildTransferBlock(innerW)
			heirHBudget = maxInt(minInt(maxAvailHeirs-len(transferBlock), 4), 2)
		}
		heirHdr, heirRendered, relHits, maxOff, hPaneH := renderHeirsPane(innerW, heirHBudget)
		heirHdrLen = len(heirHdr)
		heirPaneH = hPaneH
		heirMaxOff = maxOff
		heirRelHits = relHits
		heirFull := append(append([]string(nil), heirHdr...), strings.Split(heirRendered, "\n")...)
		heirFull = append(heirFull, transferBlock...)
		bodyBlock = strings.Join(bioLines, "\n") + "\n" + rule + "\n" + strings.Join(heirFull, "\n")
	} else {
		leftW = innerW * 50 / 100
		rightW = innerW - leftW - 2
		bioLines := buildBio(leftW)
		transferBlock := buildTransferBlock(rightW)
		availRightH := maxInt(height-9-2*padV-2, 6)
		targetH := maxInt(minInt(len(bioLines)-2, availRightH)-len(transferBlock), 4)
		heirHdr, heirRendered, relHits, maxOff, hPaneH := renderHeirsPane(rightW, targetH)
		heirHdrLen = len(heirHdr)
		heirPaneH = hPaneH
		heirMaxOff = maxOff
		heirRelHits = relHits
		heirFull := append(append([]string(nil), heirHdr...), strings.Split(heirRendered, "\n")...)
		heirFull = append(heirFull, transferBlock...)
		bodyBlock = kit.RenderSplitPane(bioLines, heirFull, kit.SplitMetrics{
			Stacked: false,
			LeftW:   leftW,
			RightW:  rightW,
			Gutter:  2,
		}, m.Theme)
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
	bookBtn := "[B: " + m.tr("ui.end.book") + "]"
	dosBtn := "[E: " + m.tr("ui.end.dossier") + "]"
	treeBtn := pickLang(ru, "[Y: Family Tree]", "[Y: Семейное древо]")
	if compact {
		contBtn = pickLang(ru, "[Enter: Heir]", "[Enter: Наследник]")
		newBtn = pickLang(ru, "[N: New Life]", "[N: Новая]")
		bookBtn = pickLang(ru, "[B: Book]", "[B: Книга]")
		dosBtn = pickLang(ru, "[E: Dossier]", "[E: Досье]")
		treeBtn = pickLang(ru, "[Y: Tree]", "[Y: Древо]")
	} else {
		rowW := ansi.StringWidth(newBtn) + 2 + ansi.StringWidth(bookBtn) + 2 + ansi.StringWidth(dosBtn) + 2 + ansi.StringWidth(treeBtn)
		if hasEligible {
			rowW += ansi.StringWidth(contBtn) + 2
		}
		if rowW > innerW {
			contBtn = pickLang(ru, "[Enter: Heir]", "[Enter: Наследник]")
			bookBtn = pickLang(ru, "[B: Book]", "[B: Книга]")
			treeBtn = pickLang(ru, "[Y: Tree]", "[Y: Древо]")
		}
	}
	btnRow := m.Theme.Positive.Render(newBtn) + "  " + m.Theme.Badge.Render(bookBtn) + "  " + m.Theme.Badge.Render(dosBtn) + "  " + m.Theme.Badge.Render(treeBtn)
	if hasEligible {
		btnRow = m.Theme.Selected.Render(contBtn) + "  " + btnRow
	}

	allLines := []string{
		m.Theme.JoinLeftRight(m.Theme.Brand.Render("WORLDLINE")+"  "+m.Theme.PanelTitle.Render(m.tr(titleKey)), m.Theme.Muted.Render(subtitle), innerW),
		rule,
		bodyBlock,
		rule,
		ClampLine(btnRow, innerW),
		m.Theme.Footer.Render(TruncateTail(m.tr("ui.end.footer"), innerW, m.Theme.ASCII)),
	}
	if toast := m.effectiveToast(); !toast.IsEmpty() {
		allLines = append(allLines, kit.RenderToastBanner(toast, innerW, m.Theme))
	}

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(allLines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	// Register clickable hit-boxes and scrollable pane bounds for heirs and action buttons.
	modalW := lipgloss.Width(modal)
	modalH := lipgloss.Height(modal)
	startX := maxInt((width-modalW)/2, 0)
	startY := maxInt((height-modalH)/2, 0)
	contentX := startX + 1 + padX
	bodyStartY := startY + 1 + padV + 2 // header + rule
	if compact {
		hPaneY := bodyStartY + bioLineCount + 1 + heirHdrLen
		m.registerPaneHits(contentX, hPaneY, heirRelHits)
		m.registerPaneRect("end_heirs", contentX, hPaneY, contentX+innerW-1, hPaneY+maxInt(heirPaneH-1, 0), heirMaxOff)
	} else {
		rx := contentX + leftW + 2
		hPaneY := bodyStartY + heirHdrLen
		m.registerPaneHits(rx, hPaneY, heirRelHits)
		m.registerPaneRect("end_heirs", rx, hPaneY, rx+rightW-1, hPaneY+maxInt(heirPaneH-1, 0), heirMaxOff)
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
	bw := ansi.StringWidth(bookBtn)
	m.addHit(cx, btnY, cx+maxInt(bw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.OpenMemoirReader()
		return nil
	})
	cx += bw + 2
	dw := ansi.StringWidth(dosBtn)
	m.addHit(cx, btnY, cx+maxInt(dw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.ShowLifeReview = true
		mod.LifeReviewScroll = 0
		return nil
	})
	cx += dw + 2
	tw := ansi.StringWidth(treeBtn)
	m.addHit(cx, btnY, cx+maxInt(tw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.OpenFamilyTreeModal(true)
		return nil
	})

	return ClampFrame(placed, width, height)
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) handleEndScreenKey(key string) (tea.Model, tea.Cmd) {
	if m.resetQuitConfirm(key) {
		return m, nil
	}
	sum := m.client().QueryLifeSummary(m.Lang)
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
		m.startNewLifeFromEndScreen(sum)
	case "h":
		m.OpenHallOfFameModal()
		return m, nil
	case "w":
		return m, m.StartNewLifeInEvolvedWorld()
	case "b":
		m.OpenMemoirReader()
	case "e":
		m.OpenLifeReview()
	case "j":
		m.OpenJournalGraph()
	case "y":
		m.OpenFamilyTreeModal(true)
	case "g":
		m.OpenBucketListModal(true)
	case "p":
		if sum.LivingPetCount > 0 {
			maxOpts := 2
			if sum.Alive {
				maxOpts = 3
			}
			m.EndPetCustodyIdx = (m.EndPetCustodyIdx + 1) % maxOpts
		}
	case "esc":
		// Only allow dismissing End Screen if character is still alive (voluntary retirement review).
		if sum.Alive {
			m.popModal("end_screen")
		}
	case "enter":
		m.continueWithSelectedHeir(sum)
	}
	return m, nil
}

func (m *Model) startNewLifeFromEndScreen(sum sim.LifeSummaryView) {
	if sum.Alive {
		m.archiveCurrentLifeToHallOfFame("retired")
	} else {
		m.archiveCurrentLifeToHallOfFame("deceased")
	}
	m.RestartNewLife()
}

func (m *Model) continueWithSelectedHeir(sum sim.LifeSummaryView) {
	if sum.Alive {
		m.archiveCurrentLifeToHallOfFame("retired")
	} else {
		m.archiveCurrentLifeToHallOfFame("deceased")
	}
	if len(sum.Heirs) == 0 {
		m.RestartNewLife()
		return
	}
	idx := kit.ClampInt(m.EndHeirCursor, 0, len(sum.Heirs)-1)
	heir := sum.Heirs[idx]
	if !heir.Eligible {
		if m.Lang == "ru" {
			m.StatusMsg = "Этот наследник несовершеннолетний или недоступен. Выберите другого или начните новую жизнь [N]."
		} else {
			m.StatusMsg = "This person is not eligible (must be living & age 18+). Pick another heir or start a New Life [N]."
		}
		return
	}
	petPolicies := []string{"transfer_to_heir", "rehome_shelter", "keep_with_retiree"}
	petPol := ""
	if sum.LivingPetCount > 0 {
		idxPol := kit.ClampInt(m.EndPetCustodyIdx, 0, len(petPolicies)-1)
		if !sum.Alive && idxPol == 2 {
			idxPol = 0
		}
		petPol = petPolicies[idxPol]
	}
	raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: heir.PersonID, PetCustodyOverride: petPol})
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw}); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return
	}
	m.popModal("end_screen")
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
	m.ClearModals()
	m.ShowBookMode = false
	m.BookChapterIdx = 0
	m.MemoirScroll = 0
	m.ShowDrawer = false
	m.GlobalSearchQuery = ""
	m.GlobalSearchCursor = 0
	m.SeenOppIDs = nil
	m.NotificationLog = nil
	m.seenPanelsInitialized = false
	m.seenPanels = nil
	m.LastDelta = TurnDelta{}
	m.MortCityID = 0
	m.MortCityDefID = ""
	m.MortCityCursor = 0
	m.MortUseMode = ""
	m.MortJointSpouse = false
	m.MortDistressed = false
	m.EstateChildTrustIdx = 0
	m.EstateCharityCauseIdx = 0
	m.EstateFoundationFocusIdx = 0
	m.PrivateDealCursor = 0
	m.WeddingTargetID = 0
	m.WeddingTierIdx = 0
	m.WeddingHoneymoon = false
	m.WeddingPrenup = false
	m.FamilyTreeReturnToEnd = false
	m.BucketListReturnToEnd = false
	m.TravelCursor = 0
	m.TravelStyleIdx = 1
	m.TravelCompIdx = 0
	m.CrimeTab = 0
	m.CivicTab = 0
	cad := kernel.CadenceQuarterly
	if st := m.stateSummary(); st.Cadence > 0 {
		cad = st.Cadence
	}
	m.Seed = nextEntropySeed(m.Seed)
	if c := m.client(); c != nil {
		if err := c.ResetWorld(m.Seed, cad); err == nil {
			c.SetDisplayCurrency(m.DisplayCurrency)
			c.SetMeasurementUnits(m.MeasurementUnits)
			if m.RunLog != nil {
				c.SetRunLogger(m.RunLog)
				m.RunLog.Logf("RESTART", "new_seed=%d", m.Seed)
			}
			m.syncUnderlyingEngine()
			m.worldGen++
			m.initRootTimelineBranch()
		}
	}
	m.LaunchSearchQuery = ""
	m.LaunchCityCursor = 0
	m.ActiveTab = TabDesk
	m.FocusedPaneIdx = 0
	m.JournalScroll = 0
	m.QuitConfirmPending = false
	m.ClearToast()
	m.clearHits()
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
	m.openModal("launch_fork")
}

// RenderEndScreen renders the automatic End-of-Life biography and Dynastic Succession screen upon death or retirement.
func (m *Model) RenderEndScreen(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	sum := m.client().QueryLifeSummary(m.Lang)

	boxW := min(width-4, 110)
	if boxW < 74 {
		boxW = width - 2
	}
	padV, padX := 1, 2
	if height <= 25 {
		padV, padX = 0, 1
	}
	innerW := max(boxW-2-2*padX, 44)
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
			m.Theme.PanelTitle.Render(FitWidth(kit.PickLang(ru, "Life Biography", "Биография"), colW)),
		}
		lines = append(lines, WrapStyledLines(fmt.Sprintf("%s · %s", sum.FullName, sum.Nationality), colW, m.Theme.Value)...)
		lines = append(lines, WrapStyledLines(fmt.Sprintf("%s -> %s, %s", sum.BirthCityName, sum.FinalCityName, sum.FinalCountryName), colW, m.Theme.Muted)...)
		if !sum.Alive && sum.DeathCauseText != "" {
			causeLbl := kit.PickLang(ru, "Cause of death: ", "Причина смерти: ")
			lines = append(lines, WrapStyledLines(m.Icons.Death+causeLbl+sum.DeathCauseText, colW, m.Theme.Negative)...)
		}
		peakNW := sum.PeakNetWorthUSD
		if peakNW == 0 && sum.PeakCashUSD > 0 {
			peakNW = sum.PeakCashUSD
		}
		lines = append(lines,
			WrapStyledLines(fmt.Sprintf("%s: %s  ·  %s: %s",
				kit.PickLang(ru, "Net Worth", "Капитал"), m.formatMoney(sum.FinalNetWorthUSD, kernel.ReserveCurrency),
				kit.PickLang(ru, "Peak", "Пик"), m.formatMoney(peakNW, kernel.ReserveCurrency)), colW, m.Theme.Positive)...,
		)
		lines = append(lines,
			WrapStyledLines(fmt.Sprintf("%s: %.0f  ·  %s: %.0f",
				kit.PickLang(ru, "Education", "Образование"), sum.Education,
				kit.PickLang(ru, "Reputation", "Репутация"), sum.Reputation), colW, m.Theme.Value)...,
		)
		if cv := m.client().QueryCrimeLegal(m.Lang); len(cv.Convictions) > 0 || cv.UnderworldRep > 0 || cv.Syndicate.Rank > 0 || cv.Syndicate.InWitnessProtection {
			if len(cv.Convictions) > 0 || cv.UnderworldRep > 0 {
				recNote := fmt.Sprintf("%s: %d · %s: %.0f",
					kit.PickLang(ru, "Convictions", "Судимости"), len(cv.Convictions),
					m.tr("ui.crime.underworld_rep"), cv.UnderworldRep)
				lines = append(lines, WrapStyledLines(recNote, colW, m.Theme.Warning)...)
			}
			if cv.Syndicate.InWitnessProtection {
				lines = append(lines, WrapStyledLines(m.tr("ui.syndicate.witsec_active"), colW, m.Theme.Positive)...)
			} else if cv.Syndicate.Rank > 0 {
				synBio := fmt.Sprintf("%s: %s (%s)", kit.PickLang(ru, "Syndicate", "Синдикат"), cv.Syndicate.RankText, cv.Syndicate.ArchetypeText)
				lines = append(lines, WrapStyledLines(synBio, colW, m.Theme.Warning)...)
			}
		}
		if civ := m.client().QueryCivicOffice(m.Lang); civ.InOffice || civ.PeakRung > 0 {
			civLbl := civ.TitleText
			if civLbl == "" {
				civLbl = m.tr(fmt.Sprintf("modern.civic.track.%s", civ.CivicTrack))
			}
			civBio := fmt.Sprintf("%s: %s · %s", kit.PickLang(ru, "Civic Office", "Госслужба"),
				m.trParams("ui.tui.rung_short", map[string]kernel.ParamValue{"Rung": kernel.IntParam(int64(max(civ.Rung, civ.PeakRung)))}), civLbl)
			lines = append(lines, WrapStyledLines(civBio, colW, m.Theme.Positive)...)
		}
		if chBio := m.client().QueryCharacter(m.Lang); chBio.FoundationActive || chBio.HasPhilanthropistTrait {
			phTxt := kit.PickLang(ru, "Philanthropist", "Меценат")
			if chBio.FoundationActive {
				phTxt = fmt.Sprintf("%s (%s)", chBio.FoundationCorpusText, chBio.FoundationFocusLabel)
			}
			lines = append(lines, WrapStyledLines(fmt.Sprintf("%s: %s", kit.PickLang(ru, "Foundation & Legacy", "Фонд и наследие"), phTxt), colW, m.Theme.Positive)...)
		}
		if sum.DynastyGeneration > 1 || sum.HeirloomCount > 0 {
			dynLine := fmt.Sprintf("%s %d · %s: %d",
				kit.PickLang(ru, "Dynasty Gen", "Династия: Пок."), max(sum.DynastyGeneration, 1),
				kit.PickLang(ru, "Heirlooms", "Реликвий"), sum.HeirloomCount)
			lines = append(lines, WrapStyledLines(dynLine, colW, m.Theme.Badge)...)
		}
		if sum.BucketTotal > 0 {
			blLine := fmt.Sprintf("%s: %d/%d (%s) · [G]",
				kit.PickLang(ru, "Bucket List", "Цели жизни"),
				sum.BucketCompleted, sum.BucketTotal, sum.BucketRatingText)
			lines = append(lines, WrapStyledLines(blLine, colW, m.Theme.Positive)...)
		}
		maxBioLines := max(height-10, 14)
		if rf := m.client().QueryLifeReflection(m.Lang); rf.BirthCountryISO3 != "" || len(rf.Metrics) > 0 || rf.MemoryAnchorsTotal > 0 || rf.CreativeWorksCount > 0 || rf.LocalHallRunsCount > 0 || len(rf.Farewells) > 0 || len(rf.UnachievedDreams) > 0 || len(rf.EstrangedKin) > 0 {
			cohortPlace := rf.BirthCountryISO3
			if cohortPlace == "" {
				cohortPlace = rf.BirthCountryName
			}
			cohortMeta := m.trParams("ui.tui.eol_cohort_meta", map[string]kernel.ParamValue{
				"LE":   kernel.StrParam(fmt.Sprintf("%.0f", rf.BirthLifeExpectancy)),
				"Gini": kernel.StrParam(fmt.Sprintf("%.2f", rf.BirthIncomeGini)),
			})
			refLine := fmt.Sprintf("%s: %s (%s) · %s %d/%d",
				m.tr("ui.end.cohort_label"),
				cohortPlace, cohortMeta,
				m.tr("ui.end.echoes_label"), rf.MemoryAnchorsEchoed, rf.MemoryAnchorsTotal)
			if rf.LocalHallRunsCount > 0 {
				refLine += " · " + m.trParams("ui.tui.hof_pct", map[string]kernel.ParamValue{"Pct": kernel.StrParam(fmt.Sprintf("%.0f", rf.LocalHallWealthPct))})
			}
			lines = append(lines, m.Theme.Badge.Render(TruncateTail(refLine, colW, m.Theme.ASCII)))
			if len(rf.Metrics) > 0 && len(lines) < maxBioLines-2 {
				var metricParts []string
				maxMetrics := 3
				if compact || height < 30 {
					maxMetrics = 2
				}
				for _, mt := range rf.Metrics {
					if len(metricParts) >= maxMetrics {
						break
					}
					seg := fmt.Sprintf("%s %s", mt.Label, mt.ActorValue)
					if mt.DeltaText != "" {
						seg += fmt.Sprintf(" (%s)", mt.DeltaText)
					}
					metricParts = append(metricParts, seg)
				}
				if len(metricParts) > 0 {
					lines = append(lines, m.Theme.Muted.Render(TruncateTail(strings.Join(metricParts, " · "), colW, m.Theme.ASCII)))
				}
			}
			if rf.CustomEpitaph != "" && len(lines) < maxBioLines-1 {
				lines = append(lines, m.Theme.Muted.Render(TruncateTail(fmt.Sprintf("%q", rf.CustomEpitaph), colW, m.Theme.ASCII)))
			}
			if len(rf.Farewells) > 0 && len(lines) < maxBioLines-1 {
				lines = append(lines, m.Theme.Value.Render(TruncateTail(m.tr("ui.end.farewells_label")+": "+rf.Farewells[0], colW, m.Theme.ASCII)))
			}
			if len(rf.UnachievedDreams) > 0 && len(lines) < maxBioLines-1 {
				lines = append(lines, m.Theme.Muted.Render(TruncateTail(m.tr("ui.end.dreams_label")+": "+rf.UnachievedDreams[0], colW, m.Theme.ASCII)))
			}
			if len(rf.EstrangedKin) > 0 && len(lines) < maxBioLines-1 {
				lines = append(lines, m.Theme.Warning.Render(TruncateTail(m.tr("ui.end.estranged_label")+": "+rf.EstrangedKin[0], colW, m.Theme.ASCII)))
			}
			if !compact && height >= 30 {
				if len(rf.QuirkyTrivia) > 0 && len(lines) < maxBioLines-1 {
					var parts []string
					for _, qt := range rf.QuirkyTrivia {
						if len(parts) < 3 {
							parts = append(parts, qt.Label+": "+qt.Value)
						}
					}
					if len(parts) > 0 {
						lines = append(lines, m.Theme.Muted.Render(TruncateTail(strings.Join(parts, " · "), colW, m.Theme.ASCII)))
					}
				}
				if len(rf.CrisisHelplines) > 0 && len(lines) < maxBioLines-1 {
					hl := rf.CrisisHelplines[0]
					lines = append(lines, m.Theme.Muted.Render(TruncateTail(fmt.Sprintf("%s: %s (%s · %s)", m.tr("ui.end.helpline_label"), hl.Name, hl.Phone, hl.URL), colW, m.Theme.ASCII)))
				}
				if height >= 36 && len(rf.CohortPeers) > 0 && len(lines) < maxBioLines-1 {
					var pNames []string
					for _, cp := range rf.CohortPeers {
						pNames = append(pNames, fmt.Sprintf("%s (%s)", cp.Name, cp.CountryISO3))
					}
					lines = append(lines, m.Theme.Muted.Render(TruncateTail(m.tr("ui.epilogue.cohort_peers")+": "+strings.Join(pNames, ", "), colW, m.Theme.ASCII)))
				}
				if height >= 36 && len(rf.HumanitarianNGOs) > 0 && len(lines) < maxBioLines-1 {
					var nNames []string
					for _, ng := range rf.HumanitarianNGOs {
						nNames = append(nNames, ng.Name)
					}
					lines = append(lines, m.Theme.Muted.Render(TruncateTail(m.tr("ui.epilogue.ngo_directory")+": "+strings.Join(nNames, ", "), colW, m.Theme.ASCII)))
				}
			}
		}
		if len(sum.JournalHistory) > 1 {
			cashHist := make([]kernel.Amount, len(sum.JournalHistory))
			for i, pt := range sum.JournalHistory {
				cashHist[i] = pt.EffectiveNetWorthUSD()
			}
			spark := strings.TrimSpace(renderFixedRangeSpark(cashHist, min(max(colW-18, 12), 28), m.Theme.ASCII, false))
			lines = append(lines, ClampLine(m.Theme.Label.Render(kit.PickLang(ru, "Wealth Curve: ", "Кривая капитала: "))+m.Theme.Badge.Render(spark), colW))
		}
		maxM := 3
		if height >= 38 {
			maxM = 4
		}
		if compact || height <= 28 {
			maxM = 2
		}
		if len(sum.Milestones) > 0 && len(lines)+3 <= maxBioLines {
			lines = append(lines, m.Theme.RuleLine(colW), m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Key Moments", "Ключевые события"), colW, m.Theme.ASCII)))
			rail := "┃ "
			if m.Theme.ASCII {
				rail = "| "
			}
			innerMsW := max(colW-2, 12)
			for i, ms := range sum.Milestones {
				if i >= maxM || len(lines)+2 > maxBioLines {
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
		estOv := m.client().QueryEstateOverview(m.Lang)
		probatePct := estOv.ProbatePct
		if probatePct <= 0 {
			probatePct = 5
		}
		hdr = []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.end.heirs"), colW)),
			WrapStyledLines(fmt.Sprintf("%s: %.0f%% + %d%% %s",
				kit.PickLang(ru, "Estate tax", "Налог на наследство"), sum.InheritanceTax*100,
				probatePct, kit.PickLang(ru, "probate", "оформление")), colW, m.Theme.Muted)[0],
		}
		if sum.LivingPetCount > 0 {
			polIDs := []string{"transfer_to_heir", "rehome_shelter", "keep_with_retiree"}
			polIdx := kit.ClampInt(m.EndPetCustodyIdx, 0, len(polIDs)-1)
			if !sum.Alive && polIdx == 2 {
				polIdx = 0
			}
			polLbl := m.renderCatalogStr("modern.pet_custody."+polIDs[polIdx], nil)
			hdr = append(hdr, m.Theme.Badge.Render(TruncateTail(
				fmt.Sprintf("%s (%d): %s [P]", kit.PickLang(ru, "Pets", "Питомцы"), sum.LivingPetCount, polLbl),
				colW, m.Theme.ASCII,
			)))
		}
		contentW := max(colW-2, 18)
		var lines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		if len(sum.Heirs) == 0 {
			lines = WrapStyledLines(m.tr("ui.end.no_heirs"), contentW, m.Theme.Warning)
		} else {
			m.EndHeirCursor = kit.ClampInt(m.EndHeirCursor, 0, len(sum.Heirs)-1)
			for i, h := range sum.Heirs {
				prefix := "  "
				if i == m.EndHeirCursor {
					prefix = "> "
				}
				tag := ""
				if !h.Eligible {
					tag = kit.PickLang(ru, " (under 18)", " (до 18)")
				} else if h.IsMinorTrust {
					tag = kit.PickLang(ru, " [Trust <18]", " [Траст <18]")
				}
				row := fmt.Sprintf("%s%s · %s · %d%s · %s%s",
					prefix, h.Name, h.RelationText, h.AgeYears, kit.PickLang(ru, "y", "л"), m.formatMoney(h.NetWorthUSD, kernel.ReserveCurrency), tag)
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
							mod.continueWithSelectedHeir(mod.client().QueryLifeSummary(mod.Lang))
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
			paneH = min(max(len(lines), 1), 6)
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
		estOv := m.client().QueryEstateOverview(m.Lang)
		itemsView := m.client().QueryItems(m.Lang)
		var heirloomNames []string
		for _, it := range itemsView.OwnedItems {
			if it.IsHeirloom {
				lbl := it.Name
				if it.HeirloomGenCount > 1 {
					lbl = fmt.Sprintf("%s (%s)", it.Name, m.trParams("ui.tui.gen_short", map[string]kernel.ParamValue{"Gen": kernel.IntParam(int64(it.HeirloomGenCount))}))
				}
				heirloomNames = append(heirloomNames, lbl)
			}
		}
		heirloomSummary := kit.PickLang(ru, "None stored", "Нет реликвий")
		if len(heirloomNames) > 0 {
			if len(heirloomNames) <= 2 {
				heirloomSummary = strings.Join(heirloomNames, ", ")
			} else {
				heirloomSummary = fmt.Sprintf("%s, %s (+%d)", heirloomNames[0], heirloomNames[1], len(heirloomNames)-2)
			}
		}
		transferBody := []string{
			fmt.Sprintf("%s: %s · %s", kit.PickLang(ru, "Will", "Воля"), estOv.WillPresetLabel, estOv.HeirshipLabel),
			fmt.Sprintf("%s: %s", kit.PickLang(ru, "Heirlooms", "Реликвии"), heirloomSummary),
		}
		out := []string{m.Theme.RuleLine(colW)}
		return append(out, RenderRailCard(
			kit.PickLang(ru, "Heirloom & Transfer", "Реликвии и передача"),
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
		maxAvailHeirs := max(height-bioLineCount-9-2*padV, 2)
		var transferBlock []string
		heirHBudget := min(maxAvailHeirs, 4)
		if height >= 26 && maxAvailHeirs >= 6 {
			transferBlock = buildTransferBlock(innerW)
			heirHBudget = max(min(maxAvailHeirs-len(transferBlock), 4), 2)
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
		availRightH := max(height-9-2*padV-2, 6)
		targetH := max(min(len(bioLines)-2, availRightH)-len(transferBlock), 4)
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
	contBtn := kit.PickLang(ru, "[Enter: Continue as Heir]", "[Enter: Продолжить за наследника]")
	newBtn := "[N: " + m.tr("ui.end.new_life") + "]"
	bookBtn := "[B: " + m.tr("ui.end.book") + "]"
	dosBtn := "[E: " + m.tr("ui.end.dossier") + "]"
	treeBtn := kit.PickLang(ru, "[Y: Family Tree]", "[Y: Семейное древо]")
	hofBtn := kit.PickLang(ru, "[H: Hall of Fame]", "[H: Зал славы]")
	evoBtn := kit.PickLang(ru, "[W: Evolved]", "[W: Мир]")
	if compact {
		contBtn = kit.PickLang(ru, "[Enter: Heir]", "[Enter: Наследник]")
		newBtn = kit.PickLang(ru, "[N: New Life]", "[N: Новая]")
		bookBtn = kit.PickLang(ru, "[B: Book]", "[B: Книга]")
		dosBtn = kit.PickLang(ru, "[E: Dossier]", "[E: Досье]")
		treeBtn = kit.PickLang(ru, "[Y: Tree]", "[Y: Древо]")
		hofBtn = kit.PickLang(ru, "[H:HoF]", "[H:Слава]")
		evoBtn = kit.PickLang(ru, "[W:Evo]", "[W:Мир]")
	} else {
		rowW := ansi.StringWidth(newBtn) + 2 + ansi.StringWidth(bookBtn) + 2 + ansi.StringWidth(dosBtn) + 2 + ansi.StringWidth(treeBtn) + 2 + ansi.StringWidth(hofBtn) + 2 + ansi.StringWidth(evoBtn)
		if hasEligible {
			rowW += ansi.StringWidth(contBtn) + 2
		}
		if rowW > innerW {
			contBtn = kit.PickLang(ru, "[Enter: Heir]", "[Enter: Наследник]")
			if ru {
				newBtn = "[N: Новая]"
				dosBtn = "[E: Досье]"
			}
			bookBtn = kit.PickLang(ru, "[B: Book]", "[B: Книга]")
			treeBtn = kit.PickLang(ru, "[Y: Tree]", "[Y: Древо]")
			hofBtn = kit.PickLang(ru, "[H:HoF]", "[H:Слава]")
			evoBtn = kit.PickLang(ru, "[W:Evo]", "[W:Мир]")
		}
	}
	btnRow := m.Theme.Positive.Render(newBtn) + "  " + m.Theme.Badge.Render(bookBtn) + "  " + m.Theme.Badge.Render(dosBtn) + "  " + m.Theme.Badge.Render(treeBtn) + "  " + m.Theme.Badge.Render(hofBtn) + "  " + m.Theme.Positive.Render(evoBtn)
	if hasEligible {
		btnRow = m.Theme.Selected.Render(contBtn) + "  " + btnRow
	}

	allLines := []string{
		m.Theme.JoinLeftRight(m.Theme.Brand.Render("BIRTHSEED")+"  "+m.Theme.PanelTitle.Render(m.tr(titleKey)), m.Theme.Muted.Render(subtitle), innerW),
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
	startX := max((width-modalW)/2, 0)
	startY := max((height-modalH)/2, 0)
	contentX := startX + 1 + padX
	bodyStartY := startY + 1 + padV + 2 // header + rule
	if compact {
		hPaneY := bodyStartY + bioLineCount + 1 + heirHdrLen
		m.registerPaneHits(contentX, hPaneY, heirRelHits)
		m.registerPaneRect("end_heirs", contentX, hPaneY, contentX+innerW-1, hPaneY+max(heirPaneH-1, 0), heirMaxOff)
	} else {
		rx := contentX + leftW + 2
		hPaneY := bodyStartY + heirHdrLen
		m.registerPaneHits(rx, hPaneY, heirRelHits)
		m.registerPaneRect("end_heirs", rx, hPaneY, rx+rightW-1, hPaneY+max(heirPaneH-1, 0), heirMaxOff)
	}
	bodyLinesCount := strings.Count(bodyBlock, "\n") + 1
	btnY := bodyStartY + bodyLinesCount + 1
	cx := contentX
	if hasEligible {
		w := ansi.StringWidth(contBtn)
		m.addHit(cx, btnY, cx+max(w-1, 0), btnY, func(mod *Model) tea.Cmd {
			mod.continueWithSelectedHeir(mod.client().QueryLifeSummary(mod.Lang))
			return nil
		})
		cx += w + 2
	}
	nw := ansi.StringWidth(newBtn)
	m.addHit(cx, btnY, cx+max(nw-1, 0), btnY, func(mod *Model) tea.Cmd {
		var s sim.LifeSummaryView
		if mod.client() != nil {
			s = mod.client().QueryLifeSummary(mod.Lang)
		}
		mod.startNewLifeFromEndScreen(s)
		return nil
	})
	cx += nw + 2
	bw := ansi.StringWidth(bookBtn)
	m.addHit(cx, btnY, cx+max(bw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.OpenMemoirReader()
		return nil
	})
	cx += bw + 2
	dw := ansi.StringWidth(dosBtn)
	m.addHit(cx, btnY, cx+max(dw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.OpenLifeReview()
		return nil
	})
	cx += dw + 2
	tw := ansi.StringWidth(treeBtn)
	m.addHit(cx, btnY, cx+max(tw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.OpenFamilyTreeModal(true)
		return nil
	})

	return ClampFrame(placed, width, height)
}

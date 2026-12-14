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
)

// OpenCivilCourtModal opens the Crime & Legal modal directly to the v0.21.3 Civil Litigation Docket tab.
func (m *Model) OpenCivilCourtModal() {
	m.CrimeTab = 2
	m.OpenCrimeModal()
}

// OpenCrimeModal opens the Underworld Operations, Laundering, Record Expungement, Syndicate & Civil Court modal.
func (m *Model) OpenCrimeModal() {
	m.pauseForModal()
	m.CrimeNotice = ""
	m.setPaneOffset("crime_syndicate", 0)
	m.setPaneOffset("crime_civil", 0)
	if m.Engine != nil {
		cv := m.Engine.QueryCrimeLegal(m.Lang)
		limit := len(cv.Offenses) - 1
		if cv.Incarcerated {
			limit = len(cv.Routines) - 1
		} else if m.CrimeTab == 1 {
			limit = len(cv.Syndicate.Rackets) - 1
		} else if m.CrimeTab == 2 {
			cl := m.Engine.QueryCivilLegal(m.Lang)
			limit = len(cl.ActiveCases) + len(cl.FileOptions) - 1
		}
		m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(limit, 0))
		if m.CrimeLaunderMode == "" {
			m.CrimeLaunderMode = sim.LaunderModeBusinessFront
			if !cv.HasBizFront && cv.OffshoreOK {
				m.CrimeLaunderMode = sim.LaunderModeOffshore
			}
		}
		m.CrimeConvCursor = 0
		for i, c := range cv.Convictions {
			if c.CanExpunge {
				m.CrimeConvCursor = i
				break
			}
		}
		if len(cv.Syndicate.Bribes) > 0 {
			m.CrimeBribeRoleIdx = clampInt(m.CrimeBribeRoleIdx, 0, len(cv.Syndicate.Bribes)-1)
		}
	} else {
		m.CrimeCursor = 0
	}
	m.ShowCrimeModal = true
}

func (m *Model) handleCrimeModalKey(key string) (tea.Model, tea.Cmd) {
	cv := m.Engine.QueryCrimeLegal(m.Lang)
	ru := m.Lang == "ru"

	if cv.Incarcerated {
		switch key {
		case "esc", "q":
			m.ShowCrimeModal = false
			m.CrimeNotice = ""
			return m, m.maybeResumeAutoPlay()
		case "tab":
			m.MinimizeActiveModal()
			return m, nil
		case "v":
			m.CycleIconMode()
			return m, nil
		case "up", "k":
			if m.CrimeCursor > 0 {
				m.CrimeCursor--
			}
			m.CrimeNotice = ""
			return m, nil
		case "down", "j":
			if m.CrimeCursor+1 < len(cv.Routines) {
				m.CrimeCursor++
			}
			m.CrimeNotice = ""
			return m, nil
		case "1":
			return m.applyPrisonRoutineChoice(modern.PrisonRoutineGEDStudy)
		case "2":
			return m.applyPrisonRoutineChoice(modern.PrisonRoutineWorkshop)
		case "3":
			return m.applyPrisonRoutineChoice(modern.PrisonRoutineYardPT)
		case "4":
			return m.applyPrisonRoutineChoice(modern.PrisonRoutineHustle)
		case "enter":
			if len(cv.Routines) > 0 {
				idx := clampInt(m.CrimeCursor, 0, len(cv.Routines)-1)
				return m.applyPrisonRoutineChoice(cv.Routines[idx].ID)
			}
		}
		return m, nil
	}

	switch key {
	case "s", "right":
		m.CrimeTab = (m.CrimeTab + 1) % 3
		m.CrimeCursor = 0
		m.CrimeNotice = ""
		return m, nil
	case "left":
		m.CrimeTab = (m.CrimeTab + 2) % 3
		m.CrimeCursor = 0
		m.CrimeNotice = ""
		return m, nil
	}
	if m.CrimeTab == 1 {
		return m.handleSyndicateModalKey(key, cv)
	}
	if m.CrimeTab == 2 {
		return m.handleCivilModalKey(key)
	}

	switch key {
	case "esc", "q":
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up", "k":
		if m.CrimeCursor > 0 {
			m.CrimeCursor--
		}
		m.CrimeNotice = ""
		return m, nil
	case "down", "j":
		if m.CrimeCursor+1 < len(cv.Offenses) {
			m.CrimeCursor++
		}
		m.CrimeNotice = ""
		return m, nil
	case "enter":
		if len(cv.Offenses) == 0 {
			return m, nil
		}
		idx := clampInt(m.CrimeCursor, 0, len(cv.Offenses)-1)
		op := cv.Offenses[idx]
		raw, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: op.OffenseID, StakeUSD: op.DefaultStakeUSD})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: raw})
	case "r":
		raw, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseUndergroundRkt})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: raw})
	case "m":
		if m.CrimeLaunderMode == sim.LaunderModeOffshore {
			m.CrimeLaunderMode = sim.LaunderModeBusinessFront
		} else {
			m.CrimeLaunderMode = sim.LaunderModeOffshore
		}
		m.CrimeNotice = ""
		return m, nil
	case "n":
		if len(cv.Convictions) > 0 {
			m.CrimeConvCursor = (m.CrimeConvCursor + 1) % len(cv.Convictions)
		}
		m.CrimeNotice = ""
		return m, nil
	case "l":
		mode := m.CrimeLaunderMode
		if mode == "" {
			mode = sim.LaunderModeBusinessFront
			if !cv.HasBizFront && cv.OffshoreOK {
				mode = sim.LaunderModeOffshore
			}
		}
		raw, _ := sim.MarshalPayload(sim.LaunderProceedsPayload{Mode: mode})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: raw})
	case "e":
		if len(cv.Convictions) == 0 {
			m.CrimeNotice = m.tr("ui.crime.no_records")
			return m, nil
		}
		convIdx := clampInt(m.CrimeConvCursor, 0, len(cv.Convictions)-1)
		convID := cv.Convictions[convIdx].ID
		raw, _ := sim.MarshalPayload(sim.ExpungeRecordPayload{ConvictionID: convID})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: raw})
	case "1", "2":
		tier := 1
		if key == "2" {
			tier = 2
		}
		if cv.LegalDefenseTier >= tier {
			m.CrimeNotice = pickLang(ru, fmt.Sprintf("Tier %d legal defense is already retained.", tier), fmt.Sprintf("Защита уровня %d уже нанята.", tier))
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: tier})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: raw})
	}
	return m, nil
}

func (m *Model) applyPrisonRoutineChoice(routine string) (tea.Model, tea.Cmd) {
	raw, _ := sim.MarshalPayload(sim.SetPrisonRoutinePayload{Routine: routine})
	m.ShowCrimeModal = false
	m.CrimeNotice = ""
	return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetPrisonRoutine, Payload: raw})
}

// RenderCrimeModal renders the centered Crime, Justice, Laundering, Record & Prison Routine modal.
func (m *Model) RenderCrimeModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	cv := m.Engine.QueryCrimeLegal(m.Lang)

	boxW := minInt(width-4, 98)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	titleKey := "ui.crime.title"
	if cv.Incarcerated {
		titleKey = "ui.crime.prison_title"
	} else if m.CrimeTab == 1 {
		titleKey = "ui.syndicate.title"
	} else if m.CrimeTab == 2 {
		titleKey = "ui.civil.tab_civil"
	}
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 20)
	title := TruncateTail(m.tr(titleKey), titleMax, m.Theme.ASCII)

	type hitSpec = crimeHitSpec
	var hits []hitSpec

	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	if !cv.Incarcerated {
		tab0Lbl := "[" + m.tr("ui.crime.tab_street") + "]"
		tab1Lbl := "[" + m.tr("ui.crime.tab_syndicate") + "]"
		tab2Lbl := "[" + m.tr("ui.civil.tab_civil") + "]"
		if compact {
			tab0Lbl = "[" + pickLang(ru, "Street", "Улица") + "]"
			tab1Lbl = "[" + pickLang(ru, "Syndicate", "Синдикат") + "]"
			tab2Lbl = "[" + pickLang(ru, "Civil Court", "Гражданские") + "]"
		}
		tab0St, tab1St, tab2St := m.Theme.Muted, m.Theme.Muted, m.Theme.Muted
		switch m.CrimeTab {
		case 1:
			tab1St = m.Theme.Selected
		case 2:
			tab2St = m.Theme.Selected
		default:
			tab0St = m.Theme.Selected
		}
		sep := "  "
		if compact {
			sep = " "
		}
		tabY := len(lines)
		lines = append(lines, FitWidth(tab0St.Render(tab0Lbl)+sep+tab1St.Render(tab1Lbl)+sep+tab2St.Render(tab2Lbl), innerW))
		w0 := ansi.StringWidth(tab0Lbl)
		w1 := ansi.StringWidth(tab1Lbl)
		w2 := ansi.StringWidth(tab2Lbl)
		sepW := ansi.StringWidth(sep)
		x1 := w0 + sepW
		x2 := x1 + w1 + sepW
		hits = append(hits,
			hitSpec{
				relX: 0, relY: tabY, w: minInt(w0, innerW),
				cb: func(mod *Model) tea.Cmd {
					mod.CrimeTab = 0
					mod.CrimeCursor = 0
					mod.CrimeNotice = ""
					return nil
				},
			},
			hitSpec{
				relX: minInt(x1, innerW), relY: tabY, w: minInt(w1, maxInt(innerW-x1, 0)),
				cb: func(mod *Model) tea.Cmd {
					mod.CrimeTab = 1
					mod.CrimeCursor = 0
					mod.CrimeNotice = ""
					return nil
				},
			},
			hitSpec{
				relX: minInt(x2, innerW), relY: tabY, w: minInt(w2, maxInt(innerW-x2, 0)),
				cb: func(mod *Model) tea.Cmd {
					mod.CrimeTab = 2
					mod.CrimeCursor = 0
					mod.CrimeNotice = ""
					return nil
				},
			},
		)
	}

	moUnit := pickLang(ru, "mo", "мес.")

	if cv.Incarcerated {
		m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(len(cv.Routines)-1, 0))
		totalSentence := maxInt(cv.ServedMonths+cv.RemainingMonths, 1)
		pct := float64(cv.ServedMonths) / float64(totalSentence)
		meterW := clampInt(innerW/3, 10, 22)
		bar := RenderMeter(pct, meterW, m.Theme, "warning")

		gedLbl := pickLang(ru, "GED", "Аттестат")
		progLine := fmt.Sprintf("%s: %d/%d %s  %s · %s: %.0f%% · %s %d/12",
			m.tr("ui.crime.prison_progress"), cv.ServedMonths, totalSentence, moUnit,
			bar, m.tr("ui.crime.good_behavior"), cv.GoodBehavior, gedLbl, minInt(cv.StudyMonths, 12))
		lines = append(lines, m.Theme.Value.Render(FitWidth(progLine, innerW)))
		if cv.RemainingMonths > 0 {
			remLine := fmt.Sprintf("%s: %d %s · %s: %s",
				pickLang(ru, "Remaining Term", "Осталось срока"), cv.RemainingMonths, moUnit,
				m.tr("ui.crime.routine_section"), m.tr("modern.prison.routine."+modern.NormalizePrisonRoutine(cv.ActiveRoutine)))
			lines = append(lines, m.Theme.Badge.Render(FitWidth(remLine, innerW)))
		}
		lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.crime.routine_section"), innerW, m.Theme.ASCII)))

		for i, r := range cv.Routines {
			prefix := fmt.Sprintf("  %d) ", i+1)
			st := m.Theme.Value
			if r.Active {
				prefix = fmt.Sprintf("* %d) ", i+1)
				st = m.Theme.Positive
			}
			if i == m.CrimeCursor {
				prefix = fmt.Sprintf("> %d) ", i+1)
				st = m.Theme.Selected
			}
			rLine := fmt.Sprintf("%s%s — %s", prefix, r.Title, r.Desc)
			relY := len(lines)
			lines = append(lines, st.Render(FitWidth(rLine, innerW)))
			idxCopy := i
			rID := r.ID
			hits = append(hits, hitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					mod.CrimeCursor = idxCopy
					_, cmd := mod.applyPrisonRoutineChoice(rID)
					return cmd
				},
			})
		}

		lines = append(lines, m.Theme.RuleLine(innerW))
		if m.CrimeNotice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
		} else {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.crime.prison_hint"), innerW)))
		}

		btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		btnLabels := []string{
			"[" + m.tr("ui.crime.btn_ged") + "]",
			"[" + m.tr("ui.crime.btn_work") + "]",
			"[" + m.tr("ui.crime.btn_pt") + "]",
			"[" + m.tr("ui.crime.btn_hustle") + "]",
		}
		btnKeys := []string{"1", "2", "3", "4"}
		btnY := len(lines)
		var barParts []string
		bx := 0
		for i, lbl := range btnLabels {
			barParts = append(barParts, m.Theme.Badge.Render(lbl))
			bw := ansi.StringWidth(lbl)
			kCopy := btnKeys[i]
			if bx < innerW {
				hits = append(hits, hitSpec{
					relX: bx, relY: btnY, w: minInt(bw, innerW-bx),
					cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(kCopy); return cmd },
				})
			}
			bx += bw + 1
		}
		lines = append(lines, FitWidth(joinLeftRight(strings.Join(barParts, " "), m.Theme.Muted.Render(btnEsc), innerW), innerW))
		xw := ansi.StringWidth(btnEsc)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("esc"); return cmd },
		})

		return m.finalizeModalPlacement(lines, hits, boxW, padV, padX, width, height)
	}

	if m.CrimeTab == 1 {
		return m.renderSyndicateModalTab(cv, lines, hits, boxW, innerW, padV, padX, width, height, compact)
	}
	if m.CrimeTab == 2 {
		return m.renderCivilModalTab(lines, hits, boxW, innerW, padV, padX, width, height, compact)
	}

	// Non-incarcerated: Operations, Laundering/Counsel & Criminal Record.
	m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(len(cv.Offenses)-1, 0))
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.crime.status_section"), innerW, m.Theme.ASCII)))

	statSt := m.Theme.Value
	if cv.LegalStatus != modern.LegalStatusClean {
		statSt = m.Theme.Warning
	}
	if cv.LegalStatus == modern.LegalStatusArrested || cv.LegalStatus == modern.LegalStatusFugitive || cv.LegalStatus == modern.LegalStatusIndicted {
		statSt = m.Theme.Critical
	}
	statusLine := fmt.Sprintf("%s · %s: %.0f%% · %s: %s · %s: %.0f",
		cv.LegalStatusText,
		m.tr("ui.crime.heat"), cv.IllicitHeat,
		m.tr("ui.crime.dirty_cash"), cv.DirtyProceedsText,
		m.tr("ui.crime.underworld_rep"), cv.UnderworldRep)
	lines = append(lines, statSt.Render(FitWidth(statusLine, innerW)))

	if cv.PendingOffenseText != "" {
		caseLine := fmt.Sprintf("%s: %s · %s: %s · %s: T1 %s / T2 %s",
			m.tr("ui.crime.pending_case"), cv.PendingOffenseText,
			pickLang(ru, "Bail", "Залог"), cv.BailText,
			pickLang(ru, "Counsel", "Адвокат"), cv.DefenseTier1Fee, cv.DefenseTier2Fee)
		lines = append(lines, m.Theme.Critical.Render(FitWidth(caseLine, innerW)))
	}

	if !compact {
		lines = append(lines, "")
	}
	opsHdr := fmt.Sprintf("%s (%d)", m.tr("ui.crime.ops_section"), len(cv.Offenses))
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(opsHdr, innerW, m.Theme.ASCII)))

	maxOps := 6
	if compact {
		maxOps = 3
	}
	startIdx := 0
	if len(cv.Offenses) > maxOps {
		startIdx = clampInt(m.CrimeCursor-maxOps/2, 0, len(cv.Offenses)-maxOps)
	}
	endIdx := minInt(startIdx+maxOps, len(cv.Offenses))
	for i := startIdx; i < endIdx; i++ {
		op := cv.Offenses[i]
		prefix := "  "
		st := m.Theme.Value
		if !op.Available {
			st = m.Theme.Muted
		}
		if i == m.CrimeCursor {
			prefix = "> "
			st = m.Theme.Selected
		}
		payTxt := fmt.Sprintf("%s–%s", op.MinPayText, op.MaxPayText)
		if op.IsToggleRacket {
			if op.ToggleActive {
				payTxt = pickLang(ru, "[ACTIVE]", "[АКТИВЕН]")
			} else {
				payTxt = pickLang(ru, "[Toggle Monthly]", "[Регулярно/мес]")
			}
		}
		titleW := 34
		if compact {
			titleW = 22
		}
		opTitleCol := FitWidth(TruncateTail(op.Title, titleW, m.Theme.ASCII), titleW)
		opLine := fmt.Sprintf("%s%s %s · %d%% / !%d%%",
			prefix, opTitleCol, payTxt, op.SuccessOddsPct, op.DetectionOddsPct)
		if op.CooldownLeft > 0 {
			opLine += fmt.Sprintf(" [%d%s]", op.CooldownLeft, moUnit)
		} else if !op.Available && op.BlockedReason != "" {
			opLine += " · " + TruncateTail(op.BlockedReason, 22, m.Theme.ASCII)
		}
		relY := len(lines)
		lines = append(lines, st.Render(FitWidth(opLine, innerW)))
		idxCopy := i
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.CrimeCursor = idxCopy
				_, cmd := mod.handleCrimeModalKey("enter")
				return cmd
			},
		})
	}

	if !compact {
		lines = append(lines, "")
	}
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.crime.records_section"), innerW, m.Theme.ASCII)))
	m.CrimeConvCursor = clampInt(m.CrimeConvCursor, 0, maxInt(len(cv.Convictions)-1, 0))
	if len(cv.Convictions) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.crime.no_records"), innerW)))
	} else {
		shown := minInt(len(cv.Convictions), 2)
		convStart := 0
		if len(cv.Convictions) > shown && m.CrimeConvCursor >= shown {
			convStart = clampInt(m.CrimeConvCursor-shown+1, 0, len(cv.Convictions)-shown)
		}
		for i := convStart; i < convStart+shown; i++ {
			c := cv.Convictions[i]
			status := pickLang(ru, fmt.Sprintf("Wait %dm · %s (%d%%)", c.WaitRemainingMo, c.FeeText, c.ExpungeOddsPct), fmt.Sprintf("Ждать %dм · %s (%d%%)", c.WaitRemainingMo, c.FeeText, c.ExpungeOddsPct))
			st := m.Theme.Muted
			if c.Expunged {
				status = pickLang(ru, "Expunged", "Погашена")
				st = m.Theme.Positive
			} else if c.CanExpunge {
				status = pickLang(ru, fmt.Sprintf("Eligible · %s (%d%%)", c.FeeText, c.ExpungeOddsPct), fmt.Sprintf("Доступно · %s (%d%%)", c.FeeText, c.ExpungeOddsPct))
				st = m.Theme.Warning
			}
			prefix := "  "
			if i == m.CrimeConvCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			rLine := fmt.Sprintf("%s%s (%s · %s) — %s", prefix, c.Title, c.ClassText, c.CountryISO3, status)
			relY := len(lines)
			lines = append(lines, st.Render(FitWidth(rLine, innerW)))
			idxCopy := i
			hits = append(hits, hitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd { mod.CrimeConvCursor = idxCopy; mod.CrimeNotice = ""; return nil },
			})
		}
	}

	lndMode := m.CrimeLaunderMode
	if lndMode == "" {
		lndMode = sim.LaunderModeBusinessFront
		if !cv.HasBizFront && cv.OffshoreOK {
			lndMode = sim.LaunderModeOffshore
		}
	}
	lndModeLbl := pickLang(ru, "Biz Front", "Фронт-бизнес")
	if lndMode == sim.LaunderModeOffshore {
		lndModeLbl = pickLang(ru, "Offshore", "Офшор")
	}
	convSelLbl := pickLang(ru, "None", "Нет")
	if len(cv.Convictions) > 0 {
		convSelLbl = TruncateTail(cv.Convictions[m.CrimeConvCursor].Title, 18, m.Theme.ASCII)
	}
	mPill := fmt.Sprintf("[M: %s]", lndModeLbl)
	nPill := fmt.Sprintf("[N: %s]", convSelLbl)
	pickY := len(lines)
	lines = append(lines, FitWidth(m.Theme.Badge.Render(mPill)+" · "+m.Theme.Badge.Render(nPill), innerW))
	mw := ansi.StringWidth(mPill)
	nw := ansi.StringWidth(nPill)
	hits = append(hits,
		hitSpec{relX: 0, relY: pickY, w: minInt(mw, innerW), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("m"); return cmd }},
		hitSpec{relX: mw + 3, relY: pickY, w: minInt(nw, maxInt(innerW-mw-3, 0)), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("n"); return cmd }},
	)
	ricoLines := WrapStyledLines(m.tr("ui.tip.crime_rico"), innerW, m.Theme.Muted)
	if compact && len(ricoLines) > 1 {
		ricoLines = []string{m.Theme.Muted.Render(FitWidth(TruncateTail(m.tr("ui.tip.crime_rico"), innerW, m.Theme.ASCII), innerW))}
	}
	lines = append(lines, ricoLines...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CrimeNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.crime.hint"), innerW)))
	}

	btnRun := "[" + m.tr("ui.crime.btn_run") + "]"
	btnRkt := "[" + m.tr("ui.crime.btn_racket") + "]"
	btnLnd := "[" + m.tr("ui.crime.btn_launder") + "]"
	btnExp := "[" + m.tr("ui.crime.btn_expunge") + "]"
	btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")

	lndSt := m.Theme.Locked
	if cv.DirtyProceedsUSD > 0 && (cv.HasBizFront || cv.OffshoreOK) {
		lndSt = m.Theme.Positive
	}
	expSt := m.Theme.Locked
	for _, c := range cv.Convictions {
		if c.CanExpunge {
			expSt = m.Theme.Positive
			break
		}
	}

	btnY := len(lines)
	var barParts []string
	bx := 0
	addBtn := func(lbl string, st lipgloss.Style, k string) {
		barParts = append(barParts, st.Render(lbl))
		bw := ansi.StringWidth(lbl)
		kCopy := k
		if bx < innerW {
			hits = append(hits, hitSpec{
				relX: bx, relY: btnY, w: minInt(bw, innerW-bx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(kCopy); return cmd },
			})
		}
		bx += bw + 1
	}
	addBtn(btnRun, m.Theme.Positive, "enter")
	addBtn(btnRkt, m.Theme.Badge, "r")
	addBtn(btnLnd, lndSt, "l")
	addBtn(btnExp, expSt, "e")

	lines = append(lines, FitWidth(joinLeftRight(strings.Join(barParts, " "), m.Theme.Muted.Render(btnEsc), innerW), innerW))
	xw := ansi.StringWidth(btnEsc)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("esc"); return cmd },
	})

	return m.finalizeModalPlacement(lines, hits, boxW, padV, padX, width, height)
}

func (m *Model) handleSyndicateModalKey(key string, cv sim.CrimeLegalView) (tea.Model, tea.Cmd) {
	sv := cv.Syndicate
	switch key {
	case "esc", "q":
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up":
		if m.CrimeCursor > 0 {
			m.CrimeCursor--
		}
		m.CrimeNotice = ""
		return m, nil
	case "down":
		if m.CrimeCursor+1 < len(sv.Rackets) {
			m.CrimeCursor++
		}
		m.CrimeNotice = ""
		return m, nil
	case "j":
		raw, _ := sim.MarshalPayload(sim.JoinSyndicatePayload{})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdJoinSyndicate, Payload: raw})
	case "f":
		raw, _ := sim.MarshalPayload(sim.FoundSyndicateCrewPayload{})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFoundSyndicateCrew, Payload: raw})
	case "p":
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPromoteSyndicateRank})
	case "r", "enter":
		rID := modern.RacketProtectionExtortion
		var frontID kernel.EntityID
		stop := false
		if len(sv.Rackets) > 0 {
			idx := clampInt(m.CrimeCursor, 0, len(sv.Rackets)-1)
			chosen := sv.Rackets[idx]
			if !chosen.Active && !chosen.CanBind {
				for _, r := range sv.Rackets {
					if r.CanBind {
						chosen = r
						break
					}
				}
			}
			rID = chosen.RacketID
			frontID = chosen.FrontFirmID
			stop = chosen.Active
		}
		raw, _ := sim.MarshalPayload(sim.ManageSyndicateRacketPayload{RacketID: rID, FrontFirmID: frontID, Stop: stop})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdManageSyndicateRacket, Payload: raw})
	case "t":
		roles := modern.AllCrewRoles()
		if len(roles) > 0 {
			m.CrimeCrewRoleIdx = (m.CrimeCrewRoleIdx + 1) % len(roles)
		}
		m.CrimeNotice = ""
		return m, nil
	case "u":
		if len(sv.Bribes) > 0 {
			m.CrimeBribeRoleIdx = (m.CrimeBribeRoleIdx + 1) % len(sv.Bribes)
		}
		m.CrimeNotice = ""
		return m, nil
	case "d":
		if len(sv.Crew) == 0 {
			m.CrimeNotice = pickLang(m.Lang == "ru", "No active crew member to dismiss.", "Нет активных бойцов для увольнения.")
			return m, nil
		}
		cm := sv.Crew[0]
		raw, _ := sim.MarshalPayload(sim.RecruitCrewPayload{Action: sim.CrewActionDismiss, MemberID: cm.ID, Role: cm.Role})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCrew, Payload: raw})
	case "c":
		roles := modern.AllCrewRoles()
		idx := clampInt(m.CrimeCrewRoleIdx, 0, maxInt(len(roles)-1, 0))
		role := roles[idx]
		raw, _ := sim.MarshalPayload(sim.RecruitCrewPayload{Action: sim.CrewActionRecruit, Role: role})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCrew, Payload: raw})
	case "b":
		role := modern.BribePoliceChief
		if len(sv.Bribes) > 0 {
			bIdx := clampInt(m.CrimeBribeRoleIdx, 0, len(sv.Bribes)-1)
			role = sv.Bribes[bIdx].Role
		}
		raw, _ := sim.MarshalPayload(sim.BribeOfficialPayload{Role: role})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBribeOfficial, Payload: raw})
	case "o":
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSyndicateBuyoutClean})
	case "w":
		raw, _ := sim.MarshalPayload(sim.AcceptWitnessProtectionPayload{IncludeFamily: true})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcceptWitnessProtection, Payload: raw})
	}
	return m, nil
}

func (m *Model) renderSyndicateModalTab(
	cv sim.CrimeLegalView,
	lines []string,
	hits []crimeHitSpec,
	boxW, innerW, padV, padX, width, height int,
	compact bool,
) string {
	ru := m.Lang == "ru"
	sv := cv.Syndicate
	m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(len(sv.Rackets)-1, 0))
	bodyW := maxInt(innerW-1, 20)
	var bLines []string
	var bHits []PaneHit
	var rowLines []int

	if sv.InWitnessProtection {
		bLines = append(bLines, m.Theme.Positive.Render(FitWidth(m.tr("ui.syndicate.witsec_active"), bodyW)))
	} else if sv.Rank == 0 {
		bLines = append(bLines, m.Theme.Muted.Render(FitWidth(m.tr("ui.syndicate.unaffiliated"), bodyW)))
	} else {
		statLine := fmt.Sprintf("%s · %s · %s: %.0f%% (%s)",
			sv.RankText, sv.ArchetypeText,
			m.tr("ui.syndicate.wiretap"), sv.WiretapEvidence, sv.CaseStageText)
		bLines = append(bLines, m.Theme.Warning.Render(FitWidth(statLine, bodyW)))
		metricsLine := fmt.Sprintf("%s: %.0f · %s: %.0f · %s: %.0f%% · %s: %d/%d",
			m.tr("ui.syndicate.boss_trust"), sv.BossTrust,
			m.tr("ui.syndicate.crew_loyalty"), sv.CrewLoyalty,
			m.tr("ui.syndicate.suspicion"), sv.HeatSuspicion,
			pickLang(ru, "Crew", "Кадры"), len(sv.Crew), sv.CrewCap)
		bLines = append(bLines, m.Theme.Value.Render(FitWidth(metricsLine, bodyW)))
	}

	bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.syndicate.rackets_section"), bodyW, m.Theme.ASCII)))
	if sv.Rank == 0 || len(sv.Rackets) == 0 {
		bLines = append(bLines, m.Theme.Muted.Render(FitWidth(m.tr("ui.syndicate.no_rackets"), bodyW)))
	} else {
		for i, r := range sv.Rackets {
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			rTitleW := 32
			if ru {
				rTitleW = 28
			}
			if compact {
				rTitleW = 21
			}
			maxStatusW := maxInt(bodyW-rTitleW-4, 18)
			st := m.Theme.Muted
			statusTxt := TruncateTail(r.BlockedReason, maxStatusW, m.Theme.ASCII)
			if r.Active {
				st = m.Theme.Positive
				statusTxt = fmt.Sprintf("[%s · %s]", pickLang(ru, "ACTIVE", "АКТИВНА"), TruncateTail(r.FrontFirmName, maxInt(maxStatusW-12, 12), m.Theme.ASCII))
			} else if r.CanBind {
				st = m.Theme.Value
				statusTxt = pickLang(ru, "[Ready]", "[Доступна]")
			}
			if i == m.CrimeCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(r.Title, rTitleW, m.Theme.ASCII), rTitleW), statusTxt)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CrimeCursor = idxCopy
					_, cmd := mod.handleCrimeModalKey("r")
					return cmd
				},
			})
		}
	}

	bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.syndicate.crew_section"), bodyW, m.Theme.ASCII)))
	var crewParts []string
	for i, cm := range sv.Crew {
		if i >= 3 {
			crewParts = append(crewParts, fmt.Sprintf("+%d", len(sv.Crew)-3))
			break
		}
		crewParts = append(crewParts, fmt.Sprintf("%s (%s)", cm.Name, cm.RoleText))
	}
	crewStr := pickLang(ru, "No crew yet", "Бойцы не наняты")
	if len(crewParts) > 0 {
		crewStr = strings.Join(crewParts, ", ")
	}
	var bribeParts []string
	for _, b := range sv.Bribes {
		if b.Active {
			bribeParts = append(bribeParts, fmt.Sprintf("%s (%s)", b.RoleText, b.MonthlyFeeText))
		}
	}
	bribeStr := pickLang(ru, "None", "Нет")
	if len(bribeParts) > 0 {
		bribeStr = strings.Join(bribeParts, ", ")
	}
	bLines = append(bLines, WrapStyledLines(fmt.Sprintf("%s (%d/%d): %s", pickLang(ru, "Crew", "Кадры"), len(sv.Crew), sv.CrewCap, crewStr), bodyW, m.Theme.Value)...)
	bLines = append(bLines, WrapStyledLines(fmt.Sprintf("%s: %s", pickLang(ru, "Officials", "Связи"), bribeStr), bodyW, m.Theme.Value)...)

	roles := modern.AllCrewRoles()
	crewRole := roles[clampInt(m.CrimeCrewRoleIdx, 0, maxInt(len(roles)-1, 0))]
	crewLbl := m.tr("modern.crew_role." + crewRole)
	bribeLbl := m.tr("modern.bribe." + modern.BribePoliceChief)
	if len(sv.Bribes) > 0 {
		bIdx := clampInt(m.CrimeBribeRoleIdx, 0, len(sv.Bribes)-1)
		bribeLbl = sv.Bribes[bIdx].RoleText
		if bribeLbl == "" {
			bribeLbl = m.tr("modern.bribe." + sv.Bribes[bIdx].Role)
		}
	}
	tPill := fmt.Sprintf("[T: %s]", TruncateTail(crewLbl, 18, m.Theme.ASCII))
	uPill := fmt.Sprintf("[U: %s]", TruncateTail(bribeLbl, 18, m.Theme.ASCII))
	dPill := pickLang(ru, "[D: Dismiss]", "[D: Уволить]")
	pickY := len(bLines)
	bLines = append(bLines, FitWidth(m.Theme.Badge.Render(tPill)+" "+m.Theme.Badge.Render(uPill)+" "+m.Theme.Warning.Render(dPill), bodyW))
	tw := ansi.StringWidth(tPill)
	uw := ansi.StringWidth(uPill)
	dw := ansi.StringWidth(dPill)
	bHits = append(bHits,
		PaneHit{LineIdx: pickY, X1: 0, X2: minInt(tw-1, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("t"); return cmd }},
		PaneHit{LineIdx: pickY, X1: tw + 1, X2: minInt(tw+uw, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("u"); return cmd }},
		PaneHit{LineIdx: pickY, X1: tw + uw + 2, X2: minInt(tw+uw+1+dw, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("d"); return cmd }},
	)
	bLines = append(bLines, WrapStyledLines(m.tr("ui.tip.crime_rico"), bodyW, m.Theme.Muted)...)

	paneH := clampInt(height-len(lines)-5-2*padV, 4, 15)
	reqOff := m.paneOffset("crime_syndicate")
	if m.CrimeCursor >= 0 && m.CrimeCursor < len(rowLines) {
		rl := rowLines[m.CrimeCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "crime_syndicate",
		Width:    innerW,
		Height:   paneH,
		Lines:    bLines,
		Hits:     bHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("crime_syndicate", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CrimeNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.syndicate.hint"), innerW)))
	}

	btnY := len(lines)
	var barParts []string
	bx := 0
	addSynBtn := func(lbl string, st lipgloss.Style, k string) {
		barParts = append(barParts, st.Render(lbl))
		bw := ansi.StringWidth(lbl)
		kCopy := k
		if bx < innerW {
			hits = append(hits, crimeHitSpec{
				relX: bx, relY: btnY, w: minInt(bw, innerW-bx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(kCopy); return cmd },
			})
		}
		bx += bw + 1
	}
	styleIf := func(ok bool) lipgloss.Style {
		if ok {
			return m.Theme.Positive
		}
		return m.Theme.Locked
	}
	if sv.Rank == 0 {
		addSynBtn("["+m.tr("ui.syndicate.btn_join")+"]", styleIf(sv.CanJoin), "j")
		addSynBtn("["+m.tr("ui.syndicate.btn_found")+"]", styleIf(sv.CanFound), "f")
	} else {
		addSynBtn("["+m.tr("ui.syndicate.btn_promote")+"]", styleIf(sv.CanPromote), "p")
		addSynBtn("["+m.tr("ui.syndicate.btn_racket")+"]", m.Theme.Badge, "r")
		addSynBtn("["+m.tr("ui.syndicate.btn_crew")+"]", styleIf(sv.Rank >= modern.SyndRankCapo && len(sv.Crew) < sv.CrewCap), "c")
		addSynBtn("["+m.tr("ui.syndicate.btn_bribe")+"]", m.Theme.Badge, "b")
		addSynBtn("["+m.tr("ui.syndicate.btn_buyout")+"]", styleIf(sv.CanBuyout), "o")
	}
	if sv.CanWITSEC {
		addSynBtn("["+m.tr("ui.syndicate.btn_witsec")+"]", m.Theme.Positive, "w")
	}

	btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines = append(lines, FitWidth(joinLeftRight(strings.Join(barParts, " "), m.Theme.Muted.Render(btnEsc), innerW), innerW))
	xw := ansi.StringWidth(btnEsc)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("esc"); return cmd },
	})

	modal := m.Theme.ModalBox.Padding(padV, padX).Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("crime_syndicate", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

func (m *Model) handleCivilModalKey(key string) (tea.Model, tea.Cmd) {
	cl := m.Engine.QueryCivilLegal(m.Lang)
	totalRows := len(cl.ActiveCases) + len(cl.FileOptions)
	maxIdx := maxInt(totalRows-1, 0)
	m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxIdx)

	switch key {
	case "esc", "q":
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up", "k":
		if m.CrimeCursor > 0 {
			m.CrimeCursor--
		}
		m.CrimeNotice = ""
		return m, nil
	case "down", "j":
		if m.CrimeCursor < maxIdx {
			m.CrimeCursor++
		}
		m.CrimeNotice = ""
		return m, nil
	case "pgup":
		m.CrimeCursor = clampInt(m.CrimeCursor-4, 0, maxIdx)
		m.CrimeNotice = ""
		return m, nil
	case "pgdown":
		m.CrimeCursor = clampInt(m.CrimeCursor+4, 0, maxIdx)
		m.CrimeNotice = ""
		return m, nil
	case "c":
		m.CivilRetainCounsel = !m.CivilRetainCounsel
		m.CrimeNotice = ""
		return m, nil
	case "enter":
		if totalRows == 0 {
			return m, nil
		}
		idx := clampInt(m.CrimeCursor, 0, maxIdx)
		if idx < len(cl.ActiveCases) {
			c := cl.ActiveCases[idx]
			raw, _ := sim.MarshalPayload(sim.SettleCivilLawsuitPayload{CaseID: c.CaseID})
			m.ShowCrimeModal = false
			m.CrimeNotice = ""
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSettleCivilLawsuit, Payload: raw})
		}
		opt := cl.FileOptions[idx-len(cl.ActiveCases)]
		raw, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{
			Kind:          opt.Kind,
			RetainCounsel: m.CivilRetainCounsel,
		})
		m.ShowCrimeModal = false
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: raw})
	}
	return m, nil
}

func (m *Model) renderCivilModalTab(
	lines []string,
	hits []crimeHitSpec,
	boxW, innerW, padV, padX, width, height int,
	compact bool,
) string {
	ru := m.Lang == "ru"
	cl := m.Engine.QueryCivilLegal(m.Lang)
	totalRows := len(cl.ActiveCases) + len(cl.FileOptions)
	m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(totalRows-1, 0))

	bodyW := maxInt(innerW-1, 20)
	var bLines []string
	var bHits []PaneHit
	rowLines := make([]int, 0, totalRows)

	retTxt := pickLang(ru, "Standard Fees", "Базовые пошлины")
	if cl.RetainerActive {
		retTxt = pickLang(ru, "Legal Retainer Active", "Абонемент активен")
	}
	counselMode := pickLang(ru, "Pro Se ($0 counsel)", "Сам (без адвоката)")
	if m.CivilRetainCounsel {
		counselMode = pickLang(ru, "Retain Civil Counsel", "С адвокатом (+14%)")
	}
	hdrLine := fmt.Sprintf("%s: %d/%d · %s · %s",
		pickLang(ru, "Docket", "Дела"), len(cl.ActiveCases), cl.MaxActiveCases, retTxt, counselMode)
	bLines = append(bLines, m.Theme.Value.Render(FitWidth(hdrLine, bodyW)))
	if cl.ActiveJudgments > 0 {
		jLine := fmt.Sprintf("%s: %d (%s/%s)",
			pickLang(ru, "Court Judgments", "Рассрочки суда"),
			cl.ActiveJudgments, cl.MonthlyJudgmentText, pickLang(ru, "mo", "мес."))
		bLines = append(bLines, m.Theme.Warning.Render(FitWidth(jLine, bodyW)))
	}

	bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Active Civil Cases (Enter to Settle)", "Активные гражданские дела (Enter — мировое)"), bodyW, m.Theme.ASCII)))
	if len(cl.ActiveCases) == 0 {
		bLines = append(bLines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No active non-criminal lawsuits on docket.", "Активных гражданских исков в производстве нет."), bodyW)))
	} else {
		moUnit := pickLang(ru, "mo", "мес.")
		for i, c := range cl.ActiveCases {
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if i == m.CrimeCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			cLine := fmt.Sprintf("%s[%s] %s · %s · %s %s · %d%% · %d%s",
				prefix, c.RoleText, c.KindText, c.ClaimText,
				pickLang(ru, "Settle", "Мир"), c.SettlementText, c.WinOddsPct, c.MonthsRemaining, moUnit)
			startY := len(bLines)
			for _, wl := range WrapPlain(cLine, bodyW) {
				bLines = append(bLines, st.Render(wl))
			}
			endY := len(bLines) - 1
			idxCopy := i
			for ly := startY; ly <= endY; ly++ {
				bHits = append(bHits, PaneHit{
					LineIdx: ly, X1: 0, X2: maxInt(bodyW-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.CrimeCursor = idxCopy
						_, cmd := mod.handleCivilModalKey("enter")
						return cmd
					},
				})
			}
		}
	}

	bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "File Civil Claim as Plaintiff", "Подать гражданский иск как истец"), bodyW, m.Theme.ASCII)))
	for i, opt := range cl.FileOptions {
		rowIdx := len(cl.ActiveCases) + i
		rowLines = append(rowLines, len(bLines))
		prefix := "  "
		st := m.Theme.Muted
		if opt.Eligible {
			st = m.Theme.Value
		}
		if rowIdx == m.CrimeCursor {
			prefix = "> "
			st = m.Theme.Selected
		}
		feeTxt := opt.FilingCostProSeText
		oddsPct := opt.WinOddsProSePct
		if m.CivilRetainCounsel {
			feeTxt = opt.FilingCostCounselText
			oddsPct = opt.WinOddsCounselPct
		}
		tagTxt := pickLang(ru, "[Ready]", "[Доступно]")
		if !opt.Eligible {
			tagTxt = "[" + opt.ReasonText + "]"
		}
		optLine := fmt.Sprintf("%s%s · %s · %s %s (%d%%) %s",
			prefix, opt.KindText, opt.ClaimText,
			pickLang(ru, "Fee", "Взнос"), feeTxt, oddsPct, tagTxt)
		startY := len(bLines)
		for _, wl := range WrapPlain(optLine, bodyW) {
			bLines = append(bLines, st.Render(wl))
		}
		endY := len(bLines) - 1
		idxCopy := rowIdx
		for ly := startY; ly <= endY; ly++ {
			bHits = append(bHits, PaneHit{
				LineIdx: ly, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CrimeCursor = idxCopy
					_, cmd := mod.handleCivilModalKey("enter")
					return cmd
				},
			})
		}
	}

	if len(cl.History) > 0 {
		bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Recent Civil Verdicts", "Последние решения суда"), bodyW, m.Theme.ASCII)))
		lim := minInt(len(cl.History), 4)
		for i := 0; i < lim; i++ {
			h := cl.History[i]
			hLine := fmt.Sprintf("  %s · %s · %s (%s)", h.KindText, h.OutcomeText, h.NetDeltaText, h.DateText)
			hSt := m.Theme.Muted
			if h.Outcome == modern.CivilOutcomeWon {
				hSt = m.Theme.Positive
			} else if h.Outcome == modern.CivilOutcomeLost {
				hSt = m.Theme.Critical
			}
			bLines = append(bLines, hSt.Render(FitWidth(hLine, bodyW)))
		}
	}

	paneH := clampInt(height-len(lines)-5-2*padV, 4, 16)
	reqOff := m.paneOffset("crime_civil")
	if m.CrimeCursor >= 0 && m.CrimeCursor < len(rowLines) {
		rl := rowLines[m.CrimeCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "crime_civil",
		Width:    innerW,
		Height:   paneH,
		Lines:    bLines,
		Hits:     bHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("crime_civil", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CrimeNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civil.hint"), innerW)))
	}

	btnAct := pickLang(ru, "[Enter: File/Settle]", "[Enter: Иск/Мир]")
	btnCounsel := pickLang(ru, "[C: Toggle Counsel]", "[C: Адвокат]")
	btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	btnY := len(lines)
	leftBtns := m.Theme.Positive.Render(btnAct) + " " + m.Theme.Badge.Render(btnCounsel)
	lines = append(lines, FitWidth(joinLeftRight(leftBtns, m.Theme.Muted.Render(btnEsc), innerW), innerW))
	aw := ansi.StringWidth(btnAct)
	cw := ansi.StringWidth(btnCounsel)
	xw := ansi.StringWidth(btnEsc)
	hits = append(hits,
		crimeHitSpec{relX: 0, relY: btnY, w: minInt(aw, innerW), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivilModalKey("enter"); return cmd }},
		crimeHitSpec{relX: aw + 1, relY: btnY, w: minInt(cw, maxInt(innerW-aw-1, 0)), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivilModalKey("c"); return cmd }},
		crimeHitSpec{relX: maxInt(innerW-xw, 0), relY: btnY, w: xw, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivilModalKey("esc"); return cmd }},
	)

	modal := m.Theme.ModalBox.Padding(padV, padX).Width(boxW).Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("crime_civil", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

type crimeHitSpec struct {
	relX, relY, w int
	cb            func(*Model) tea.Cmd
}

func (m *Model) finalizeModalPlacement(
	lines []string,
	hits []crimeHitSpec,
	boxW, padV, padX, width, height int,
) string {
	modal := m.Theme.ModalBox.Padding(padV, padX).Width(boxW).Render(strings.Join(lines, "\n"))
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

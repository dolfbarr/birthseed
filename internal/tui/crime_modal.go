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
	if m.client() != nil {
		cv := m.client().QueryCrimeLegal(m.Lang)
		limit := len(cv.Offenses) - 1
		if cv.Incarcerated {
			limit = len(cv.Routines) - 1
		} else if m.CrimeTab == 1 {
			limit = len(cv.Syndicate.Rackets) - 1
		} else if m.CrimeTab == 2 {
			cl := m.client().QueryCivilLegal(m.Lang)
			limit = len(cl.ActiveCases) + len(cl.FileOptions) - 1
		}
		m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, max(limit, 0))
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
			m.CrimeBribeRoleIdx = kit.ClampInt(m.CrimeBribeRoleIdx, 0, len(cv.Syndicate.Bribes)-1)
		}
	} else {
		m.CrimeCursor = 0
	}
	m.openModal("crime")
}

func (m *Model) handleCrimeModalKey(key string) (tea.Model, tea.Cmd) {
	cv := m.client().QueryCrimeLegal(m.Lang)
	ru := m.Lang == "ru"

	if cv.Incarcerated {
		switch key {
		case "esc":
			return m, m.closeModal("crime")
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
			return m.applyPrisonRoutineChoice(sim.PrisonRoutineGEDStudy)
		case "2":
			return m.applyPrisonRoutineChoice(sim.PrisonRoutineWorkshop)
		case "3":
			return m.applyPrisonRoutineChoice(sim.PrisonRoutineYardPT)
		case "4":
			return m.applyPrisonRoutineChoice(sim.PrisonRoutineHustle)
		case "enter":
			if len(cv.Routines) > 0 {
				idx := kit.ClampInt(m.CrimeCursor, 0, len(cv.Routines)-1)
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
	case "esc":
		return m, m.closeModal("crime")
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
		idx := kit.ClampInt(m.CrimeCursor, 0, len(cv.Offenses)-1)
		op := cv.Offenses[idx]
		raw, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: op.OffenseID, StakeUSD: op.DefaultStakeUSD})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: raw})
	case "r":
		raw, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: sim.OffenseUndergroundRkt})
		m.popModal("crime")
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
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLaunderProceeds, Payload: raw})
	case "e":
		if len(cv.Convictions) == 0 {
			m.CrimeNotice = m.tr("ui.crime.no_records")
			return m, nil
		}
		convIdx := kit.ClampInt(m.CrimeConvCursor, 0, len(cv.Convictions)-1)
		convID := cv.Convictions[convIdx].ID
		raw, _ := sim.MarshalPayload(sim.ExpungeRecordPayload{ConvictionID: convID})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExpungeRecord, Payload: raw})
	case "1", "2":
		tier := 1
		if key == "2" {
			tier = 2
		}
		if cv.LegalDefenseTier >= tier {
			m.CrimeNotice = kit.PickLang(ru, fmt.Sprintf("Tier %d legal defense is already retained.", tier), fmt.Sprintf("Защита уровня %d уже нанята.", tier))
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.LegalDefensePayload{Tier: tier})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLegalDefense, Payload: raw})
	}
	return m, nil
}

func (m *Model) applyPrisonRoutineChoice(routine string) (tea.Model, tea.Cmd) {
	raw, _ := sim.MarshalPayload(sim.SetPrisonRoutinePayload{Routine: routine})
	m.popModal("crime")
	m.CrimeNotice = ""
	return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetPrisonRoutine, Payload: raw})
}

// RenderCrimeModal renders the centered Crime, Justice, Laundering, Record & Prison Routine modal.
func (m *Model) RenderCrimeModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	cv := m.client().QueryCrimeLegal(m.Lang)

	fm := kit.ComputeModalFrame(width, height, 98, 76)
	innerW := fm.InnerW

	titleKey := "ui.crime.title"
	if cv.Incarcerated {
		titleKey = "ui.crime.prison_title"
	} else if m.CrimeTab == 1 {
		titleKey = "ui.syndicate.title"
	} else if m.CrimeTab == 2 {
		titleKey = "ui.civil.tab_civil"
	}

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(m.tr(titleKey), true, innerW, &lines, &hits)

	if !cv.Incarcerated {
		tab0Lbl := "[" + m.tr("ui.crime.tab_street") + "]"
		tab1Lbl := "[" + m.tr("ui.crime.tab_syndicate") + "]"
		tab2Lbl := "[" + m.tr("ui.civil.tab_civil") + "]"
		if compact {
			tab0Lbl = "[" + kit.PickLang(ru, "Street", "Улица") + "]"
			tab1Lbl = "[" + kit.PickLang(ru, "Syndicate", "Синдикат") + "]"
			tab2Lbl = "[" + kit.PickLang(ru, "Civil Court", "Гражданские") + "]"
		}
		setCrimeTab := func(tab int) func(*Model) tea.Cmd {
			return func(mod *Model) tea.Cmd {
				mod.CrimeTab = tab
				mod.CrimeCursor = 0
				mod.CrimeNotice = ""
				return nil
			}
		}
		m.renderModalTabRow([]modalTabSpec{
			{label: tab0Lbl, cb: setCrimeTab(0)},
			{label: tab1Lbl, cb: setCrimeTab(1)},
			{label: tab2Lbl, cb: setCrimeTab(2)},
		}, m.CrimeTab, " ", innerW, &lines, &hits)
	}

	moUnit := kit.PickLang(ru, "mo", "мес.")

	if cv.Incarcerated {
		m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, max(len(cv.Routines)-1, 0))
		totalSentence := max(cv.ServedMonths+cv.RemainingMonths, 1)
		pct := float64(cv.ServedMonths) / float64(totalSentence)
		meterW := kit.ClampInt(innerW/3, 10, 22)
		bar := RenderMeter(pct, meterW, m.Theme, "warning")

		gedLbl := kit.PickLang(ru, "Diploma", "Аттестат")
		progLine := fmt.Sprintf("%s: %d/%d %s  %s · %s: %.0f%% · %s %d/12",
			m.tr("ui.crime.prison_progress"), cv.ServedMonths, totalSentence, moUnit,
			bar, m.tr("ui.crime.good_behavior"), cv.GoodBehavior, gedLbl, min(cv.StudyMonths, 12))
		lines = append(lines, m.Theme.Value.Render(FitWidth(progLine, innerW)))
		if cv.RemainingMonths > 0 {
			remLine := fmt.Sprintf("%s: %d %s · %s: %s",
				kit.PickLang(ru, "Remaining Term", "Осталось срока"), cv.RemainingMonths, moUnit,
				m.tr("ui.crime.routine_section"), m.tr("modern.prison.routine."+sim.NormalizePrisonRoutine(cv.ActiveRoutine)))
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
			hits = append(hits, modalHitSpec{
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

		btnEsc := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		btnLabels := []string{
			"[" + m.tr("ui.crime.btn_ged") + "]",
			"[" + m.tr("ui.crime.btn_work") + "]",
			"[" + m.tr("ui.crime.btn_pt") + "]",
			"[" + m.tr("ui.crime.btn_hustle") + "]",
		}
		btnKeys := []string{"1", "2", "3", "4"}
		crimeKeyCB := func(k string) func(*Model) tea.Cmd {
			return func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(k); return cmd }
		}
		prisonBtns := make([]modalActionBtn, len(btnLabels))
		for i, lbl := range btnLabels {
			prisonBtns[i] = modalActionBtn{label: lbl, style: m.Theme.Badge, cb: crimeKeyCB(btnKeys[i])}
		}
		m.renderModalActionRowWithRight(prisonBtns, " ", modalActionBtn{label: btnEsc, style: m.Theme.Muted, cb: crimeKeyCB("esc")}, innerW, &lines, &hits)
		return m.placeModalFrame(lines, fm, width, height, false, hits)
	}

	if m.CrimeTab == 1 {
		return m.renderSyndicateModalTab(cv, lines, hits, fm, width, height, compact)
	}
	if m.CrimeTab == 2 {
		return m.renderCivilModalTab(lines, hits, fm, width, height, compact)
	}

	// Non-incarcerated: Operations, Laundering/Counsel & Criminal Record.
	m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, max(len(cv.Offenses)-1, 0))
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.crime.status_section"), innerW, m.Theme.ASCII)))

	statSt := m.Theme.Value
	if cv.LegalStatus != sim.LegalStatusClean {
		statSt = m.Theme.Warning
	}
	if cv.LegalStatus == sim.LegalStatusArrested || cv.LegalStatus == sim.LegalStatusFugitive || cv.LegalStatus == sim.LegalStatusIndicted {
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
			kit.PickLang(ru, "Bail", "Залог"), cv.BailText,
			kit.PickLang(ru, "Counsel", "Адвокат"), cv.DefenseTier1Fee, cv.DefenseTier2Fee)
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
		startIdx = kit.ClampInt(m.CrimeCursor-maxOps/2, 0, len(cv.Offenses)-maxOps)
	}
	endIdx := min(startIdx+maxOps, len(cv.Offenses))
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
				payTxt = kit.PickLang(ru, "[ACTIVE]", "[АКТИВЕН]")
			} else {
				payTxt = kit.PickLang(ru, "[Toggle Monthly]", "[Регулярно/мес]")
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
		hits = append(hits, modalHitSpec{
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
	m.CrimeConvCursor = kit.ClampInt(m.CrimeConvCursor, 0, max(len(cv.Convictions)-1, 0))
	if len(cv.Convictions) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.crime.no_records"), innerW)))
	} else {
		shown := min(len(cv.Convictions), 2)
		convStart := 0
		if len(cv.Convictions) > shown && m.CrimeConvCursor >= shown {
			convStart = kit.ClampInt(m.CrimeConvCursor-shown+1, 0, len(cv.Convictions)-shown)
		}
		for i := convStart; i < convStart+shown; i++ {
			c := cv.Convictions[i]
			status := kit.PickLang(ru, fmt.Sprintf("Wait %dm · %s (%d%%)", c.WaitRemainingMo, c.FeeText, c.ExpungeOddsPct), fmt.Sprintf("Ждать %dм · %s (%d%%)", c.WaitRemainingMo, c.FeeText, c.ExpungeOddsPct))
			st := m.Theme.Muted
			if c.Expunged {
				status = kit.PickLang(ru, "Expunged", "Погашена")
				st = m.Theme.Positive
			} else if c.CanExpunge {
				status = kit.PickLang(ru, fmt.Sprintf("Eligible · %s (%d%%)", c.FeeText, c.ExpungeOddsPct), fmt.Sprintf("Доступно · %s (%d%%)", c.FeeText, c.ExpungeOddsPct))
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
			hits = append(hits, modalHitSpec{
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
	lndModeLbl := kit.PickLang(ru, "Biz Front", "Фронт-бизнес")
	if lndMode == sim.LaunderModeOffshore {
		lndModeLbl = kit.PickLang(ru, "Offshore", "Офшор")
	}
	convSelLbl := kit.PickLang(ru, "None", "Нет")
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
		modalHitSpec{relX: 0, relY: pickY, w: min(mw, innerW), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("m"); return cmd }},
		modalHitSpec{relX: mw + 3, relY: pickY, w: min(nw, max(innerW-mw-3, 0)), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("n"); return cmd }},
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
	btnEsc := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")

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

	crimeKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(k); return cmd }
	}
	m.renderModalActionRowWithRight([]modalActionBtn{
		{label: btnRun, style: m.Theme.Positive, cb: crimeKeyCB("enter")},
		{label: btnRkt, style: m.Theme.Badge, cb: crimeKeyCB("r")},
		{label: btnLnd, style: lndSt, cb: crimeKeyCB("l")},
		{label: btnExp, style: expSt, cb: crimeKeyCB("e")},
	}, " ", modalActionBtn{label: btnEsc, style: m.Theme.Muted, cb: crimeKeyCB("esc")}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits)
}

func (m *Model) handleSyndicateModalKey(key string, cv sim.CrimeLegalView) (tea.Model, tea.Cmd) {
	sv := cv.Syndicate
	switch key {
	case "esc":
		return m, m.closeModal("crime")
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
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdJoinSyndicate, Payload: raw})
	case "f":
		raw, _ := sim.MarshalPayload(sim.FoundSyndicateCrewPayload{})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFoundSyndicateCrew, Payload: raw})
	case "p":
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPromoteSyndicateRank})
	case "r", "enter":
		rID := sim.RacketProtectionExtortion
		var frontID kernel.EntityID
		stop := false
		if len(sv.Rackets) > 0 {
			idx := kit.ClampInt(m.CrimeCursor, 0, len(sv.Rackets)-1)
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
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdManageSyndicateRacket, Payload: raw})
	case "t":
		roles := sim.AllCrewRoles()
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
			m.CrimeNotice = kit.PickLang(m.Lang == "ru", "No active crew member to dismiss.", "Нет активных бойцов для увольнения.")
			return m, nil
		}
		cm := sv.Crew[0]
		raw, _ := sim.MarshalPayload(sim.RecruitCrewPayload{Action: sim.CrewActionDismiss, MemberID: cm.ID, Role: cm.Role})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCrew, Payload: raw})
	case "c":
		roles := sim.AllCrewRoles()
		idx := kit.ClampInt(m.CrimeCrewRoleIdx, 0, max(len(roles)-1, 0))
		role := roles[idx]
		raw, _ := sim.MarshalPayload(sim.RecruitCrewPayload{Action: sim.CrewActionRecruit, Role: role})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCrew, Payload: raw})
	case "b":
		role := sim.BribePoliceChief
		if len(sv.Bribes) > 0 {
			bIdx := kit.ClampInt(m.CrimeBribeRoleIdx, 0, len(sv.Bribes)-1)
			role = sv.Bribes[bIdx].Role
		}
		raw, _ := sim.MarshalPayload(sim.BribeOfficialPayload{Role: role})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBribeOfficial, Payload: raw})
	case "o":
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSyndicateBuyoutClean})
	case "w":
		raw, _ := sim.MarshalPayload(sim.AcceptWitnessProtectionPayload{IncludeFamily: true})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcceptWitnessProtection, Payload: raw})
	}
	return m, nil
}

func (m *Model) renderSyndicateModalTab(
	cv sim.CrimeLegalView,
	lines []string,
	hits []modalHitSpec,
	fm kit.ModalFrameMetrics,
	width, height int,
	compact bool,
) string {
	innerW := fm.InnerW
	ru := m.Lang == "ru"
	sv := cv.Syndicate
	m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, max(len(sv.Rackets)-1, 0))
	bodyW := max(innerW-1, 20)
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
			kit.PickLang(ru, "Crew", "Кадры"), len(sv.Crew), sv.CrewCap)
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
			maxStatusW := max(bodyW-rTitleW-4, 18)
			st := m.Theme.Muted
			statusTxt := TruncateTail(r.BlockedReason, maxStatusW, m.Theme.ASCII)
			if r.Active {
				st = m.Theme.Positive
				statusTxt = fmt.Sprintf("[%s · %s]", kit.PickLang(ru, "ACTIVE", "АКТИВНА"), TruncateTail(r.FrontFirmName, max(maxStatusW-12, 12), m.Theme.ASCII))
			} else if r.CanBind {
				st = m.Theme.Value
				statusTxt = kit.PickLang(ru, "[Ready]", "[Доступна]")
			}
			if i == m.CrimeCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(r.Title, rTitleW, m.Theme.ASCII), rTitleW), statusTxt)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: max(bodyW-1, 0),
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
	crewStr := kit.PickLang(ru, "No crew yet", "Бойцы не наняты")
	if len(crewParts) > 0 {
		crewStr = strings.Join(crewParts, ", ")
	}
	var bribeParts []string
	for _, b := range sv.Bribes {
		if b.Active {
			bribeParts = append(bribeParts, fmt.Sprintf("%s (%s)", b.RoleText, b.MonthlyFeeText))
		}
	}
	bribeStr := kit.PickLang(ru, "None", "Нет")
	if len(bribeParts) > 0 {
		bribeStr = strings.Join(bribeParts, ", ")
	}
	bLines = append(bLines, WrapStyledLines(fmt.Sprintf("%s (%d/%d): %s", kit.PickLang(ru, "Crew", "Кадры"), len(sv.Crew), sv.CrewCap, crewStr), bodyW, m.Theme.Value)...)
	bLines = append(bLines, WrapStyledLines(fmt.Sprintf("%s: %s", kit.PickLang(ru, "Officials", "Связи"), bribeStr), bodyW, m.Theme.Value)...)

	roles := sim.AllCrewRoles()
	crewRole := roles[kit.ClampInt(m.CrimeCrewRoleIdx, 0, max(len(roles)-1, 0))]
	crewLbl := m.tr("modern.crew_role." + crewRole)
	bribeLbl := m.tr("modern.bribe." + sim.BribePoliceChief)
	if len(sv.Bribes) > 0 {
		bIdx := kit.ClampInt(m.CrimeBribeRoleIdx, 0, len(sv.Bribes)-1)
		bribeLbl = sv.Bribes[bIdx].RoleText
		if bribeLbl == "" {
			bribeLbl = m.tr("modern.bribe." + sv.Bribes[bIdx].Role)
		}
	}
	tPill := fmt.Sprintf("[T: %s]", TruncateTail(crewLbl, 18, m.Theme.ASCII))
	uPill := fmt.Sprintf("[U: %s]", TruncateTail(bribeLbl, 18, m.Theme.ASCII))
	dPill := kit.PickLang(ru, "[D: Dismiss]", "[D: Уволить]")
	pickY := len(bLines)
	bLines = append(bLines, FitWidth(m.Theme.Badge.Render(tPill)+" "+m.Theme.Badge.Render(uPill)+" "+m.Theme.Warning.Render(dPill), bodyW))
	tw := ansi.StringWidth(tPill)
	uw := ansi.StringWidth(uPill)
	dw := ansi.StringWidth(dPill)
	bHits = append(bHits,
		PaneHit{LineIdx: pickY, X1: 0, X2: min(tw-1, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("t"); return cmd }},
		PaneHit{LineIdx: pickY, X1: tw + 1, X2: min(tw+uw, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("u"); return cmd }},
		PaneHit{LineIdx: pickY, X1: tw + uw + 2, X2: min(tw+uw+1+dw, bodyW-1), Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey("d"); return cmd }},
	)
	bLines = append(bLines, WrapStyledLines(m.tr("ui.tip.crime_rico"), bodyW, m.Theme.Muted)...)

	paneH := kit.ClampInt(height-len(lines)-5-2*fm.PadV, 4, 15)
	pane := m.renderModalScrollBody("crime_syndicate", innerW, paneH, m.CrimeCursor, rowLines, bLines, bHits, &lines)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CrimeNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.syndicate.hint"), innerW)))
	}

	crimeKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleCrimeModalKey(k); return cmd }
	}
	styleIf := func(ok bool) lipgloss.Style {
		if ok {
			return m.Theme.Positive
		}
		return m.Theme.Locked
	}
	var synBtns []modalActionBtn
	if sv.Rank == 0 {
		synBtns = append(synBtns,
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_join") + "]", style: styleIf(sv.CanJoin), cb: crimeKeyCB("j")},
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_found") + "]", style: styleIf(sv.CanFound), cb: crimeKeyCB("f")},
		)
	} else {
		synBtns = append(synBtns,
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_promote") + "]", style: styleIf(sv.CanPromote), cb: crimeKeyCB("p")},
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_racket") + "]", style: m.Theme.Badge, cb: crimeKeyCB("r")},
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_crew") + "]", style: styleIf(sv.Rank >= sim.SyndRankCapo && len(sv.Crew) < sv.CrewCap), cb: crimeKeyCB("c")},
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_bribe") + "]", style: m.Theme.Badge, cb: crimeKeyCB("b")},
			modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_buyout") + "]", style: styleIf(sv.CanBuyout), cb: crimeKeyCB("o")},
		)
	}
	if sv.CanWITSEC {
		synBtns = append(synBtns, modalActionBtn{label: "[" + m.tr("ui.syndicate.btn_witsec") + "]", style: m.Theme.Positive, cb: crimeKeyCB("w")})
	}
	m.renderModalActionRowWithRight(
		synBtns, " ",
		modalActionBtn{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: crimeKeyCB("esc")},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

func (m *Model) handleCivilModalKey(key string) (tea.Model, tea.Cmd) {
	cl := m.client().QueryCivilLegal(m.Lang)
	totalRows := len(cl.ActiveCases) + len(cl.FileOptions)
	maxIdx := max(totalRows-1, 0)
	m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, maxIdx)

	switch key {
	case "esc":
		return m, m.closeModal("crime")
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
		m.CrimeCursor = kit.ClampInt(m.CrimeCursor-4, 0, maxIdx)
		m.CrimeNotice = ""
		return m, nil
	case "pgdown":
		m.CrimeCursor = kit.ClampInt(m.CrimeCursor+4, 0, maxIdx)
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
		idx := kit.ClampInt(m.CrimeCursor, 0, maxIdx)
		if idx < len(cl.ActiveCases) {
			c := cl.ActiveCases[idx]
			raw, _ := sim.MarshalPayload(sim.SettleCivilLawsuitPayload{CaseID: c.CaseID})
			m.popModal("crime")
			m.CrimeNotice = ""
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSettleCivilLawsuit, Payload: raw})
		}
		opt := cl.FileOptions[idx-len(cl.ActiveCases)]
		raw, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{
			Kind:          opt.Kind,
			RetainCounsel: m.CivilRetainCounsel,
		})
		m.popModal("crime")
		m.CrimeNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: raw})
	}
	return m, nil
}

func (m *Model) renderCivilModalTab(
	lines []string,
	hits []modalHitSpec,
	fm kit.ModalFrameMetrics,
	width, height int,
	compact bool,
) string {
	innerW := fm.InnerW
	ru := m.Lang == "ru"
	cl := m.client().QueryCivilLegal(m.Lang)
	totalRows := len(cl.ActiveCases) + len(cl.FileOptions)
	m.CrimeCursor = kit.ClampInt(m.CrimeCursor, 0, max(totalRows-1, 0))

	bodyW := max(innerW-1, 20)
	var bLines []string
	var bHits []PaneHit
	rowLines := make([]int, 0, totalRows)

	retTxt := kit.PickLang(ru, "Standard Fees", "Базовые пошлины")
	if cl.RetainerActive {
		retTxt = kit.PickLang(ru, "Legal Retainer Active", "Абонемент активен")
	}
	counselMode := kit.PickLang(ru, "Pro Se ($0 counsel)", "Сам (без адвоката)")
	if m.CivilRetainCounsel {
		counselMode = kit.PickLang(ru, "Retain Civil Counsel", "С адвокатом (+14%)")
	}
	hdrLine := fmt.Sprintf("%s: %d/%d · %s · %s",
		kit.PickLang(ru, "Docket", "Дела"), len(cl.ActiveCases), cl.MaxActiveCases, retTxt, counselMode)
	bLines = append(bLines, m.Theme.Value.Render(FitWidth(hdrLine, bodyW)))
	if cl.ActiveJudgments > 0 {
		jLine := fmt.Sprintf("%s: %d (%s/%s)",
			kit.PickLang(ru, "Court Judgments", "Рассрочки суда"),
			cl.ActiveJudgments, cl.MonthlyJudgmentText, kit.PickLang(ru, "mo", "мес."))
		bLines = append(bLines, m.Theme.Warning.Render(FitWidth(jLine, bodyW)))
	}

	bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Active Civil Cases (Enter to Settle)", "Активные гражданские дела (Enter — мировое)"), bodyW, m.Theme.ASCII)))
	if len(cl.ActiveCases) == 0 {
		bLines = append(bLines, m.Theme.Muted.Render(FitWidth(kit.PickLang(ru, "No active non-criminal lawsuits on docket.", "Активных гражданских исков в производстве нет."), bodyW)))
	} else {
		moUnit := kit.PickLang(ru, "mo", "мес.")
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
				kit.PickLang(ru, "Settle", "Мир"), c.SettlementText, c.WinOddsPct, c.MonthsRemaining, moUnit)
			startY := len(bLines)
			for _, wl := range WrapPlain(cLine, bodyW) {
				bLines = append(bLines, st.Render(wl))
			}
			endY := len(bLines) - 1
			idxCopy := i
			for ly := startY; ly <= endY; ly++ {
				bHits = append(bHits, PaneHit{
					LineIdx: ly, X1: 0, X2: max(bodyW-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.CrimeCursor = idxCopy
						_, cmd := mod.handleCivilModalKey("enter")
						return cmd
					},
				})
			}
		}
	}

	bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "File Civil Claim as Plaintiff", "Подать гражданский иск как истец"), bodyW, m.Theme.ASCII)))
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
		tagTxt := kit.PickLang(ru, "[Ready]", "[Доступно]")
		if !opt.Eligible {
			tagTxt = "[" + opt.ReasonText + "]"
		}
		optLine := fmt.Sprintf("%s%s · %s · %s %s (%d%%) %s",
			prefix, opt.KindText, opt.ClaimText,
			kit.PickLang(ru, "Fee", "Взнос"), feeTxt, oddsPct, tagTxt)
		startY := len(bLines)
		for _, wl := range WrapPlain(optLine, bodyW) {
			bLines = append(bLines, st.Render(wl))
		}
		endY := len(bLines) - 1
		idxCopy := rowIdx
		for ly := startY; ly <= endY; ly++ {
			bHits = append(bHits, PaneHit{
				LineIdx: ly, X1: 0, X2: max(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CrimeCursor = idxCopy
					_, cmd := mod.handleCivilModalKey("enter")
					return cmd
				},
			})
		}
	}

	if len(cl.History) > 0 {
		bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Recent Civil Verdicts", "Последние решения суда"), bodyW, m.Theme.ASCII)))
		lim := min(len(cl.History), 4)
		for i := 0; i < lim; i++ {
			h := cl.History[i]
			hLine := fmt.Sprintf("  %s · %s · %s (%s)", h.KindText, h.OutcomeText, h.NetDeltaText, h.DateText)
			hSt := m.Theme.Muted
			switch h.Outcome {
			case sim.CivilOutcomeWon:
				hSt = m.Theme.Positive
			case sim.CivilOutcomeLost:
				hSt = m.Theme.Critical
			}
			bLines = append(bLines, hSt.Render(FitWidth(hLine, bodyW)))
		}
	}

	paneH := kit.ClampInt(height-len(lines)-5-2*fm.PadV, 4, 16)
	pane := m.renderModalScrollBody("crime_civil", innerW, paneH, m.CrimeCursor, rowLines, bLines, bHits, &lines)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CrimeNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CrimeNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civil.hint"), innerW)))
	}

	civilKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleCivilModalKey(k); return cmd }
	}
	m.renderModalActionRowWithRight(
		[]modalActionBtn{
			{label: kit.PickLang(ru, "[Enter: File/Settle]", "[Enter: Иск/Мир]"), style: m.Theme.Positive, cb: civilKeyCB("enter")},
			{label: kit.PickLang(ru, "[C: Toggle Counsel]", "[C: Адвокат]"), style: m.Theme.Badge, cb: civilKeyCB("c")},
		},
		" ",
		modalActionBtn{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: civilKeyCB("esc")},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

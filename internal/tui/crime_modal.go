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

// OpenCrimeModal opens the Underworld Operations, Laundering, Record Expungement & Prison Routine modal.
func (m *Model) OpenCrimeModal() {
	m.CrimeNotice = ""
	if m.Engine != nil {
		cv := m.Engine.QueryCrimeLegal(m.Lang)
		limit := len(cv.Offenses) - 1
		if cv.Incarcerated {
			limit = len(cv.Routines) - 1
		}
		m.CrimeCursor = clampInt(m.CrimeCursor, 0, maxInt(limit, 0))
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
	case "l":
		mode := sim.LaunderModeBusinessFront
		if !cv.HasBizFront && cv.OffshoreOK {
			mode = sim.LaunderModeOffshore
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
		convID := cv.Convictions[0].ID
		for _, c := range cv.Convictions {
			if c.CanExpunge {
				convID = c.ID
				break
			}
		}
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
		maxOps = 4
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
	if len(cv.Convictions) == 0 {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.crime.no_records"), innerW)))
	} else {
		shown := minInt(len(cv.Convictions), 2)
		for i := 0; i < shown; i++ {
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
			rLine := fmt.Sprintf("  %s (%s · %s) — %s", c.Title, c.ClassText, c.CountryISO3, status)
			lines = append(lines, st.Render(FitWidth(rLine, innerW)))
		}
	}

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

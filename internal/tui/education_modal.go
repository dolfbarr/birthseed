package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// OpenEducationModal opens the interactive Country-Localized Degree, Faculty, Specialization,
// Optional Minor, and Deferred Student Loan enrollment picker, positioning cursor on the first eligible tier
// (preferring Bachelor's when eligible).
func (m *Model) OpenEducationModal() {
	m.Playing = false
	m.ShowEducationModal = true
	m.EduStep = 0 // 0=Degree Tier, 1=Faculty, 2=Specialization + Minor + Loan
	m.EduTierCursor = 0
	if m.Engine != nil {
		cat := m.Engine.QueryEducationCatalog(m.Lang)
		firstElig := -1
		for i, d := range cat.Degrees {
			if !d.Eligible {
				continue
			}
			if firstElig < 0 {
				firstElig = i
			}
			if d.Tier == modern.DegreeBachelors {
				firstElig = i
				break
			}
		}
		if firstElig >= 0 {
			m.EduTierCursor = firstElig
		}
	}
	m.EduFacultyCursor = 0
	m.EduSpecCursor = 0
	m.EduMinorCursor = 0 // 0 = None
	m.EduUseLoan = false
	m.StatusMsg = ""
}

func (m *Model) handleEducationModalKey(key string) (tea.Model, tea.Cmd) {
	cat := m.Engine.QueryEducationCatalog(m.Lang)
	if len(cat.Degrees) == 0 || len(cat.Faculties) == 0 {
		m.ShowEducationModal = false
		return m, nil
	}
	m.EduTierCursor = clampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
	selDeg := cat.Degrees[m.EduTierCursor]

	// Filter faculties eligible for the selected tier (including 24m Conversion Master's for non-medical fields).
	eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
	if len(eligFacs) == 0 {
		eligFacs = cat.Faculties
	}
	m.EduFacultyCursor = clampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)
	selFac := eligFacs[m.EduFacultyCursor]
	m.EduSpecCursor = clampInt(m.EduSpecCursor, 0, maxInt(len(selFac.Specializations)-1, 0))

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		if m.EduStep > 0 {
			m.EduStep--
			return m, nil
		}
		m.ShowEducationModal = false
		return m, nil
	case "left":
		if m.EduStep > 0 {
			m.EduStep--
		}
		return m, nil
	case "up":
		switch m.EduStep {
		case 0:
			if m.EduTierCursor > 0 {
				m.EduTierCursor--
				m.EduFacultyCursor = 0
				m.EduSpecCursor = 0
			}
		case 1:
			if m.EduFacultyCursor > 0 {
				m.EduFacultyCursor--
				m.EduSpecCursor = 0
			}
		case 2:
			if m.EduSpecCursor > 0 {
				m.EduSpecCursor--
			}
		}
		return m, nil
	case "down":
		switch m.EduStep {
		case 0:
			if m.EduTierCursor+1 < len(cat.Degrees) {
				m.EduTierCursor++
				m.EduFacultyCursor = 0
				m.EduSpecCursor = 0
			}
		case 1:
			if m.EduFacultyCursor+1 < len(eligFacs) {
				m.EduFacultyCursor++
				m.EduSpecCursor = 0
			}
		case 2:
			if m.EduSpecCursor+1 < len(selFac.Specializations) {
				m.EduSpecCursor++
			}
		}
		return m, nil
	case "pgup":
		if m.EduStep == 1 {
			m.EduFacultyCursor = maxInt(m.EduFacultyCursor-6, 0)
			m.EduSpecCursor = 0
		}
		return m, nil
	case "pgdown":
		if m.EduStep == 1 {
			m.EduFacultyCursor = minInt(m.EduFacultyCursor+6, maxInt(len(eligFacs)-1, 0))
			m.EduSpecCursor = 0
		}
		return m, nil
	case "home":
		if m.EduStep == 1 {
			m.EduFacultyCursor = 0
			m.EduSpecCursor = 0
		}
		return m, nil
	case "end":
		if m.EduStep == 1 {
			m.EduFacultyCursor = maxInt(len(eligFacs)-1, 0)
			m.EduSpecCursor = 0
		}
		return m, nil
	case "m":
		// Cycle optional interdisciplinary Minor for Bachelor's degrees (0 = None, 1..N = other core faculty).
		if selDeg.Tier == modern.DegreeBachelors {
			m.EduMinorCursor = (m.EduMinorCursor + 1) % (len(cat.Faculties) + 1)
			if m.EduMinorCursor > 0 && cat.Faculties[m.EduMinorCursor-1].ID == selFac.ID {
				m.EduMinorCursor = (m.EduMinorCursor + 1) % (len(cat.Faculties) + 1)
			}
		}
		return m, nil
	case "f":
		// Toggle Deferred Student Loan financing (requires CreditScore >= 620).
		if cat.CanUseLoan {
			m.EduUseLoan = !m.EduUseLoan
		} else {
			m.StatusMsg = pickLang(m.Lang == "ru", "Student loans require credit score 620+.", "Учебный кредит доступен при кредитном рейтинге от 620.")
		}
		return m, nil
	case "enter", "right":
		if m.EduStep == 0 && !selDeg.Eligible {
			if selDeg.PrerequisiteText != "" {
				m.StatusMsg = selDeg.PrerequisiteText
			} else {
				m.StatusMsg = pickLang(m.Lang == "ru", "Prerequisites not met for this degree.", "Не выполнены требования для этой ступени.")
			}
			return m, nil
		}
		if m.EduStep < 2 {
			m.EduStep++
			m.StatusMsg = ""
			return m, nil
		}
		specID := ""
		if m.EduSpecCursor < len(selFac.Specializations) {
			specID = selFac.Specializations[m.EduSpecCursor].ID
		}
		minorID := ""
		if selDeg.Tier == modern.DegreeBachelors && m.EduMinorCursor > 0 && m.EduMinorCursor <= len(cat.Faculties) {
			cand := cat.Faculties[m.EduMinorCursor-1].ID
			if cand != selFac.ID {
				minorID = cand
			}
		}
		raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
			Kind:             "degree",
			DegreeTier:       selDeg.Tier,
			MajorID:          selFac.ID,
			SpecializationID: specID,
			MinorMajorID:     minorID,
			UseLoan:          m.EduUseLoan,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.StatusMsg = prev.ErrorText
			return m, nil
		}
		m.ShowEducationModal = false
		return m, m.queuePreview(env)
	}
	return m, nil
}

func (m *Model) eligibleFacultiesForTier(cat sim.EducationCatalogView, tier string) []sim.FacultyOptionRow {
	var out []sim.FacultyOptionRow
	for _, fac := range cat.Faculties {
		if slices.Contains(fac.AllowedTiers, tier) {
			out = append(out, fac)
			continue
		}
		if tier == modern.DegreeMasters && fac.ID != "medicine_clinical" {
			out = append(out, fac)
		}
	}
	return out
}

// RenderEducationModal renders the 3-step Higher-Education Enrollment Picker cleanly within 80x24..120x36.
func (m *Model) RenderEducationModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	cat := m.Engine.QueryEducationCatalog(m.Lang)
	boxW := minInt(width-4, 88)
	innerW := maxInt(boxW-6, 40)

	grantBadge := ""
	if cat.HasScholarshipVoucher {
		pct := int(cat.ScholarshipVoucherPct * 100)
		if pct <= 0 {
			pct = 100
		}
		grantBadge = fmt.Sprintf(pickLang(ru, " [Grant -%d%%]", " [Грант -%d%%]"), pct)
	}
	stepTitle := pickLang(ru,
		fmt.Sprintf("University Enrollment (%s) — Step %d/3%s", cat.CountryISO3, m.EduStep+1, grantBadge),
		fmt.Sprintf("Поступление в вуз (%s) — Шаг %d/3%s", cat.CountryISO3, m.EduStep+1, grantBadge))
	minPill := m.tr("ui.dock.minimize")
	headerLine := joinLeftRight(m.Theme.Brand.Render(stepTitle), m.Theme.Badge.Render(minPill), innerW)
	hintLine := pickLang(ru,
		"↑/↓: Choose · Enter: Next · [M]: Minor · [F]: Loan · Tab: Minimize · Esc: Back",
		"↑/↓: Выбор · Enter: Далее · [M]: Minor · [F]: Кредит · Tab: Свернуть · Esc: Назад")
	if innerW >= 78 {
		hintLine = pickLang(ru,
			"↑/↓/PgUp/PgDn: Choose · Enter: Next · [M]: Minor · [F]: Loan · Tab: Min · Esc: Back",
			"↑/↓/PgUp/PgDn: Выбор · Enter: Далее · [M]: Minor · [F]: Кредит · Tab: Св. · Esc: Назад")
	}
	lines := []string{
		headerLine,
		m.Theme.Muted.Render(FitWidth(hintLine, innerW)),
		"",
	}

	type modalRowHit struct {
		lineIdx int
		action  func(*Model) tea.Cmd
	}
	var rowHits []modalRowHit

	if len(cat.Degrees) == 0 || len(cat.Faculties) == 0 {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(pickLang(ru, "No programs available.", "Нет доступных программ."), innerW)))
	} else {
		m.EduTierCursor = clampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
		selDeg := cat.Degrees[m.EduTierCursor]
		eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
		if len(eligFacs) == 0 {
			eligFacs = cat.Faculties
		}
		m.EduFacultyCursor = clampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)
		selFac := eligFacs[m.EduFacultyCursor]

		switch m.EduStep {
		case 0:
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "1. Select Degree Tier", "1. Выберите ступень образования"), innerW)))
			for i, d := range cat.Degrees {
				idx := i
				lineIdx := len(lines)
				prefix := "  "
				if i == m.EduTierCursor {
					prefix = "> "
				}
				if !d.Eligible {
					prereq := d.PrerequisiteText
					if prereq == "" {
						prereq = pickLang(ru, "Prerequisites not met", "Недоступно")
					}
					lockTag := fmt.Sprintf("[%s · %s]", pickLang(ru, "Locked", "Закрыто"), prereq)
					row := FitWidth(joinLeftRight(prefix+d.FullName, lockTag, innerW), innerW)
					lines = append(lines, m.Theme.Locked.Render(row))
					continue
				}
				row := FitWidth(fmt.Sprintf("%s%s · %s · %s", prefix, d.FullName, d.DurationText, d.EstTuitionText), innerW)
				rowHits = append(rowHits, modalRowHit{
					lineIdx: lineIdx,
					action: func(mod *Model) tea.Cmd {
						mod.EduTierCursor = idx
						mod.EduFacultyCursor = 0
						mod.EduSpecCursor = 0
						mod.EduStep = 1
						mod.StatusMsg = ""
						return nil
					},
				})
				if i == m.EduTierCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Value.Render(row))
				}
			}
		case 1:
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(
				fmt.Sprintf("%s: %s (%d/%d)", pickLang(ru, "2. Select Academic Faculty", "2. Выберите факультет"),
					selDeg.FullName, m.EduFacultyCursor+1, len(eligFacs)), innerW)))

			maxRows := clampInt(height-12, 6, 18)
			if len(eligFacs) < maxRows {
				maxRows = len(eligFacs)
			}
			startIdx := 0
			if len(eligFacs) > maxRows {
				startIdx = m.EduFacultyCursor - maxRows/2
				if startIdx < 0 {
					startIdx = 0
				}
				if startIdx+maxRows > len(eligFacs) {
					startIdx = len(eligFacs) - maxRows
				}
			}
			endIdx := minInt(startIdx+maxRows, len(eligFacs))

			for i := startIdx; i < endIdx; i++ {
				f := eligFacs[i]
				idx := i
				lineIdx := len(lines)
				prefix := "  "
				if i == m.EduFacultyCursor {
					prefix = "> "
				}
				row := FitWidth(fmt.Sprintf("%s%2d. %s (ISCED %s · %.2fx)", prefix, i+1, f.Name, f.ISCEDFCode, f.TuitionMult), innerW)
				rowHits = append(rowHits, modalRowHit{
					lineIdx: lineIdx,
					action: func(mod *Model) tea.Cmd {
						mod.EduFacultyCursor = idx
						mod.EduSpecCursor = 0
						mod.EduStep = 2
						mod.StatusMsg = ""
						return nil
					},
				})
				if i == m.EduFacultyCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Value.Render(row))
				}
			}
			if len(eligFacs) > maxRows {
				scrollHint := fmt.Sprintf(pickLang(ru,
					"Showing %d–%d of %d faculties · ↑/↓, PgUp/PgDn or Wheel to scroll",
					"Показано %d–%d из %d факультетов · ↑/↓, PgUp/PgDn или колесо"),
					startIdx+1, endIdx, len(eligFacs))
				lines = append(lines, m.Theme.Muted.Render(FitWidth(scrollHint, innerW)))
			}
		default:
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(
				fmt.Sprintf("%s: %s · %s", pickLang(ru, "3. Specialization & Financing", "3. Специализация и оплата"), selDeg.ShortName, selFac.ShortName), innerW)))
			for i, sp := range selFac.Specializations {
				idx := i
				lineIdx := len(lines)
				prefix := "  "
				if i == m.EduSpecCursor {
					prefix = "> "
				}
				row := FitWidth(prefix+sp.Name, innerW)
				rowHits = append(rowHits, modalRowHit{
					lineIdx: lineIdx,
					action: func(mod *Model) tea.Cmd {
						mod.EduSpecCursor = idx
						return nil
					},
				})
				if i == m.EduSpecCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Value.Render(row))
				}
			}
			lines = append(lines, "")
			if selDeg.Tier == modern.DegreeBachelors {
				minorTxt := pickLang(ru, "None (+0 load)", "Нет (+0 нагр.)")
				if m.EduMinorCursor > 0 && m.EduMinorCursor <= len(cat.Faculties) {
					minorTxt = cat.Faculties[m.EduMinorCursor-1].ShortName + pickLang(ru, " (+4 load, +15% tuition)", " (+4 нагр., +15% оплаты)")
				}
				lines = append(lines, m.Theme.Label.Render(FitWidth(
					fmt.Sprintf("[M] %s: %s", pickLang(ru, "Optional Minor", "Доп. специализация (Minor)"), minorTxt), innerW)))
			}
			payTxt := pickLang(ru, "Cash Upfront", "Оплата сразу")
			if cat.HasScholarshipVoucher {
				zeroTxt := m.formatMoney(0, cat.Currency)
				payTxt = pickLang(ru,
					fmt.Sprintf("Full Scholarship Grant (%s + 15%% admission odds)", zeroTxt),
					fmt.Sprintf("Полный грант (%s + 15%% к шансу зачисления)", zeroTxt))
			} else if m.EduUseLoan {
				payTxt = pickLang(ru, "Deferred Student Loan (10y after grad, ", "Учебный кредит (10 лет после выпуска, ") + selDeg.LoanMonthlyText + ")"
			} else if !cat.CanUseLoan {
				payTxt += pickLang(ru, " (Loan needs Credit 620+)", " (Кредит от рейтинга 620)")
			}
			lines = append(lines, m.Theme.Badge.Render(FitWidth(
				fmt.Sprintf("[F] %s: %s", pickLang(ru, "Financing", "Оплата"), payTxt), innerW)))
		}
	}

	if m.StatusMsg != "" {
		lines = append(lines, "", m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	box := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	boxH := len(strings.Split(box, "\n"))
	boxX := maxInt((width-boxW)/2, 0)
	boxY := maxInt((height-boxH)/2, 0)
	minW := ansi.StringWidth(minPill)
	minX2 := minInt(boxX+2+innerW, width-1)
	minX1 := maxInt(minX2-minW, boxX+2)
	m.addHit(minX1, boxY+2, minX2, boxY+2, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	for _, rh := range rowHits {
		y := boxY + 2 + rh.lineIdx
		if y >= 0 && y < height {
			m.addHit(boxX+2, y, minInt(boxX+boxW-3, width-1), y, rh.action)
		}
	}
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

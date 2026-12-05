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

type eduPayModeOption struct {
	ChoiceID    string // cash, loan, parents_full, parents_copay_cash, parents_copay_loan, icl_loan
	PaymentMode string
	UseLoan     bool
	Label       string
}

// OpenEducationModal opens the 4-step Country-Localized Degree, Faculty, University Tier & Seat,
// Specialization, Optional Minor, and Financing picker, positioning cursor on the first eligible tier
// (preferring Bachelor's when eligible).
func (m *Model) OpenEducationModal() {
	m.Playing = false
	m.ShowEducationModal = true
	m.EduStep = 0 // 0=Degree Tier, 1=Faculty, 2=University Tier & Seat, 3=Spec + Minor + Financing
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
	m.EduUniCursor = 0
	m.EduSpecCursor = 0
	m.EduMinorCursor = 0 // 0 = None
	m.EduUseLoan = false
	m.EduPayMode = ""
	m.StatusMsg = ""
}

func eduSelectedMinorID(cat sim.EducationCatalogView, tier, facID string, minorCursor int) string {
	if tier != modern.DegreeBachelors || minorCursor <= 0 || minorCursor > len(cat.Faculties) {
		return ""
	}
	cand := cat.Faculties[minorCursor-1].ID
	if cand == facID {
		return ""
	}
	return cand
}

func (m *Model) eligibleEduPayModes(
	cat sim.EducationCatalogView,
	uni sim.UniOptionRow,
	ps sim.ParentalTuitionSupportView,
) []eduPayModeOption {
	ru := m.Lang == "ru"
	if uni.TotalLocal <= 0 {
		zeroTxt := m.formatMoney(0, cat.Currency)
		lbl := pickLang(ru,
			fmt.Sprintf("Statutory Free / Covered (%s)", zeroTxt),
			fmt.Sprintf("Бесплатно / Покрыто (%s)", zeroTxt))
		if cat.HasScholarshipVoucher {
			lbl = pickLang(ru,
				fmt.Sprintf("Full Scholarship Grant (%s + 15%% odds)", zeroTxt),
				fmt.Sprintf("Полный грант (%s + 15%% к шансу)", zeroTxt))
		} else if uni.MonthlyStipendLocal > 0 {
			stipTxt := m.formatMoney(uni.MonthlyStipendLocal, cat.Currency)
			lbl = pickLang(ru,
				fmt.Sprintf("Free Seat (%s) + %s/mo stipend", zeroTxt, stipTxt),
				fmt.Sprintf("Бюджет (%s) + стипендия %s/мес.", zeroTxt, stipTxt))
		}
		return []eduPayModeOption{{
			ChoiceID:    modern.EduPayCash,
			PaymentMode: modern.EduPayCash,
			Label:       lbl,
		}}
	}

	totTxt := m.formatMoney(uni.TotalLocal, cat.Currency)
	modes := []eduPayModeOption{{
		ChoiceID:    modern.EduPayCash,
		PaymentMode: modern.EduPayCash,
		Label: pickLang(ru,
			fmt.Sprintf("Cash Upfront (%s)", totTxt),
			fmt.Sprintf("Оплата сразу (%s)", totTxt)),
	}}
	if ps.FullEligible {
		pTxt := m.formatMoney(ps.ParentShareFull, cat.Currency)
		modes = append(modes, eduPayModeOption{
			ChoiceID:    modern.EduPayParentsFull,
			PaymentMode: modern.EduPayParentsFull,
			Label: pickLang(ru,
				fmt.Sprintf("Pay via Parents (100%% · %s)", pTxt),
				fmt.Sprintf("Оплата родителями (100%% · %s)", pTxt)),
		})
	}
	if ps.CopayEligible {
		half := ps.ParentShareHalf
		stuCash := uni.TotalLocal - half
		modes = append(modes, eduPayModeOption{
			ChoiceID:    "parents_copay_cash",
			PaymentMode: modern.EduPayParentsCopay,
			Label: pickLang(ru,
				fmt.Sprintf("Parents 50%% (%s) + Cash (%s)", m.formatMoney(half, cat.Currency), m.formatMoney(stuCash, cat.Currency)),
				fmt.Sprintf("Родители 50%% (%s) + Наличные (%s)", m.formatMoney(half, cat.Currency), m.formatMoney(stuCash, cat.Currency))),
		})
		if cat.CanUseLoan {
			modes = append(modes, eduPayModeOption{
				ChoiceID:    "parents_copay_loan",
				PaymentMode: modern.EduPayParentsCopay,
				UseLoan:     true,
				Label: pickLang(ru,
					fmt.Sprintf("Parents 50%% (%s) + Student Loan", m.formatMoney(half, cat.Currency)),
					fmt.Sprintf("Родители 50%% (%s) + Кредит", m.formatMoney(half, cat.Currency))),
			})
		}
	}
	if uni.ICLEligible {
		modes = append(modes, eduPayModeOption{
			ChoiceID:    modern.EduPayICLLoan,
			PaymentMode: modern.EduPayICLLoan,
			Label: pickLang(ru,
				fmt.Sprintf("Income-Contingent Loan (%s, income-linked)", totTxt),
				fmt.Sprintf("Кредит по доходу ICL (%s)", totTxt)),
		})
	}
	if cat.CanUseLoan {
		modes = append(modes, eduPayModeOption{
			ChoiceID:    modern.EduPayLoan,
			PaymentMode: modern.EduPayLoan,
			UseLoan:     true,
			Label: pickLang(ru,
				"Deferred Student Loan (10y after grad, "+uni.LoanMonthlyText+")",
				"Учебный кредит (10 лет после выпуска, "+uni.LoanMonthlyText+")"),
		})
	}
	return modes
}

func resolveActiveEduPayMode(modes []eduPayModeOption, selected string, legacyLoan bool) (int, eduPayModeOption) {
	if len(modes) == 0 {
		return 0, eduPayModeOption{ChoiceID: modern.EduPayCash, PaymentMode: modern.EduPayCash}
	}
	for i, pm := range modes {
		if selected != "" && pm.ChoiceID == selected {
			return i, pm
		}
	}
	if legacyLoan {
		for i, pm := range modes {
			if pm.UseLoan {
				return i, pm
			}
		}
	}
	return 0, modes[0]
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
	minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
	unis := m.Engine.QueryDomesticUniOptions(m.Lang, selDeg.Tier, selFac.ID, minorID)
	m.EduUniCursor = clampInt(m.EduUniCursor, 0, maxInt(len(unis)-1, 0))
	var selUni sim.UniOptionRow
	if len(unis) > 0 {
		selUni = unis[m.EduUniCursor]
	}
	m.EduSpecCursor = clampInt(m.EduSpecCursor, 0, maxInt(len(selFac.Specializations)-1, 0))

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		if m.EduStep > 0 {
			m.EduStep--
			m.StatusMsg = ""
			return m, nil
		}
		m.ShowEducationModal = false
		return m, nil
	case "left":
		if m.EduStep > 0 {
			m.EduStep--
			m.StatusMsg = ""
		}
		return m, nil
	case "up":
		switch m.EduStep {
		case 0:
			if m.EduTierCursor > 0 {
				m.EduTierCursor--
				m.EduFacultyCursor = 0
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			}
		case 1:
			if m.EduFacultyCursor > 0 {
				m.EduFacultyCursor--
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			}
		case 2:
			if m.EduUniCursor > 0 {
				m.EduUniCursor--
				m.EduPayMode = ""
			}
		case 3:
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
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			}
		case 1:
			if m.EduFacultyCursor+1 < len(eligFacs) {
				m.EduFacultyCursor++
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			}
		case 2:
			if m.EduUniCursor+1 < len(unis) {
				m.EduUniCursor++
				m.EduPayMode = ""
			}
		case 3:
			if m.EduSpecCursor+1 < len(selFac.Specializations) {
				m.EduSpecCursor++
			}
		}
		return m, nil
	case "pgup":
		if m.EduStep == 1 {
			m.EduFacultyCursor = maxInt(m.EduFacultyCursor-6, 0)
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "pgdown":
		if m.EduStep == 1 {
			m.EduFacultyCursor = minInt(m.EduFacultyCursor+6, maxInt(len(eligFacs)-1, 0))
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "home":
		if m.EduStep == 1 {
			m.EduFacultyCursor = 0
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "end":
		if m.EduStep == 1 {
			m.EduFacultyCursor = maxInt(len(eligFacs)-1, 0)
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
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
		// Cycle eligible financing modes (Cash, Parents 100%, Parents 50% + Cash/Loan, ICL, Deferred Loan).
		ps := m.Engine.QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
		modes := m.eligibleEduPayModes(cat, selUni, ps)
		if len(modes) <= 1 {
			if selUni.TotalLocal > 0 && !cat.CanUseLoan && !ps.FullEligible && !ps.CopayEligible && !selUni.ICLEligible {
				m.StatusMsg = pickLang(m.Lang == "ru", "Student loans require credit score 620+.", "Учебный кредит доступен при кредитном рейтинге от 620.")
			}
			return m, nil
		}
		curIdx, _ := resolveActiveEduPayMode(modes, m.EduPayMode, m.EduUseLoan)
		next := modes[(curIdx+1)%len(modes)]
		m.EduPayMode = next.ChoiceID
		m.EduUseLoan = next.UseLoan
		m.StatusMsg = ""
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
		if m.EduStep < 3 {
			m.EduStep++
			if m.EduStep == 2 {
				m.EduPayMode = ""
			}
			m.StatusMsg = ""
			return m, nil
		}
		specID := ""
		if m.EduSpecCursor < len(selFac.Specializations) {
			specID = selFac.Specializations[m.EduSpecCursor].ID
		}
		ps := m.Engine.QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
		modes := m.eligibleEduPayModes(cat, selUni, ps)
		_, activeMode := resolveActiveEduPayMode(modes, m.EduPayMode, m.EduUseLoan)

		raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
			Kind:             "degree",
			DegreeTier:       selDeg.Tier,
			MajorID:          selFac.ID,
			SpecializationID: specID,
			MinorMajorID:     minorID,
			InstitutionTier:  selUni.Tier,
			SeatTrack:        selUni.Seat,
			PaymentMode:      activeMode.PaymentMode,
			UseLoan:          activeMode.UseLoan,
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

// RenderEducationModal renders the 4-step Higher-Education Enrollment Picker cleanly within 80x24..120x36.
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
		fmt.Sprintf("University Enrollment (%s) — Step %d/4%s", cat.CountryISO3, m.EduStep+1, grantBadge),
		fmt.Sprintf("Поступление в вуз (%s) — Шаг %d/4%s", cat.CountryISO3, m.EduStep+1, grantBadge))
	minPill := m.tr("ui.dock.minimize")
	headerLine := joinLeftRight(m.Theme.Brand.Render(stepTitle), m.Theme.Badge.Render(minPill), innerW)
	hintLine := pickLang(ru,
		"↑/↓: Choose · Enter: Next · [M]: Minor · [F]: Pay · Tab: Min · Esc: Back",
		"↑/↓: Выбор · Enter: Далее · [M]: Minor · [F]: Оплата · Tab: Св. · Esc: Назад")
	if innerW >= 78 {
		hintLine = pickLang(ru,
			"↑/↓/PgUp/PgDn: Choose · Enter: Next · [M]: Minor · [F]: Financing · Tab: Min · Esc: Back",
			"↑/↓/PgUp/PgDn: Выбор · Enter: Далее · [M]: Minor · [F]: Оплата · Tab: Св. · Esc: Назад")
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
		minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
		unis := m.Engine.QueryDomesticUniOptions(m.Lang, selDeg.Tier, selFac.ID, minorID)
		m.EduUniCursor = clampInt(m.EduUniCursor, 0, maxInt(len(unis)-1, 0))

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
						mod.EduUniCursor = 0
						mod.EduSpecCursor = 0
						mod.EduPayMode = ""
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
						mod.EduUniCursor = 0
						mod.EduSpecCursor = 0
						mod.EduPayMode = ""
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

		case 2:
			ceilName := m.tr("modern.uni_tier." + string(cat.CountryMaxTier))
			stepHead := fmt.Sprintf("%s · %s (%s)",
				pickLang(ru, "3. Select University Tier & Seat", "3. Уровень вуза и форма обучения"),
				selDeg.ShortName, ceilName)
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(stepHead, innerW)))

			verbosePayoff := height >= 28
			for i, u := range unis {
				idx := i
				lineIdx := len(lines)
				prefix := "  "
				if i == m.EduUniCursor {
					prefix = "> "
				}
				rightMeta := fmt.Sprintf("%s · %s ~%d%%", u.CostText, pickLang(ru, "Odds", "Шанс"), u.OddsPct)
				row := FitWidth(joinLeftRight(prefix+u.Title, rightMeta, innerW), innerW)
				rowHits = append(rowHits, modalRowHit{
					lineIdx: lineIdx,
					action: func(mod *Model) tea.Cmd {
						mod.EduUniCursor = idx
						mod.EduPayMode = ""
						mod.EduStep = 3
						mod.StatusMsg = ""
						return nil
					},
				})
				if i == m.EduUniCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Value.Render(row))
				}
				if verbosePayoff {
					lines = append(lines, m.Theme.Muted.Render(FitWidth("    "+u.PayoffLine, innerW)))
				}
			}
			if !verbosePayoff && len(unis) > 0 {
				lines = append(lines, "", m.Theme.Label.Render(FitWidth("  "+unis[m.EduUniCursor].PayoffLine, innerW)))
			}
			if cat.CountryNote != "" {
				lines = append(lines, "", m.Theme.Muted.Render(FitWidth(cat.CountryNote, innerW)))
			}

		default:
			var selUni sim.UniOptionRow
			if len(unis) > 0 {
				selUni = unis[m.EduUniCursor]
			}
			stepHead := fmt.Sprintf("%s: %s · %s",
				pickLang(ru, "4. Specialization & Financing", "4. Специализация и оплата"),
				selDeg.ShortName, selFac.ShortName)
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(stepHead, innerW)))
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
			ps := m.Engine.QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
			modes := m.eligibleEduPayModes(cat, selUni, ps)
			_, activeMode := resolveActiveEduPayMode(modes, m.EduPayMode, m.EduUseLoan)
			lines = append(lines, m.Theme.Badge.Render(FitWidth(
				fmt.Sprintf("[F] %s: %s", pickLang(ru, "Financing", "Оплата"), activeMode.Label), innerW)))
			if ps.StatusLine != "" {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(ps.StatusLine, innerW)))
			}
			if selUni.BreakdownLine != "" {
				lines = append(lines, m.Theme.Muted.Render(FitWidth(selUni.BreakdownLine, innerW)))
			}
		}
	}

	if m.StatusMsg != "" {
		lines = append(lines, "", m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	box := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	boxRenderedW := lipgloss.Width(box)
	boxH := len(strings.Split(box, "\n"))
	boxX := maxInt((width-boxRenderedW)/2, 0)
	boxY := maxInt((height-boxH)/2, 0)
	contentX := boxX + 3
	minW := ansi.StringWidth(minPill)
	minX2 := minInt(contentX+innerW-1, width-1)
	minX1 := maxInt(minX2-minW+1, contentX)
	m.addHit(minX1, boxY+2, minX2, boxY+2, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	for _, rh := range rowHits {
		y := boxY + 2 + rh.lineIdx
		if y >= 0 && y < height {
			m.addHit(contentX, y, minInt(contentX+innerW-1, width-1), y, rh.action)
		}
	}
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

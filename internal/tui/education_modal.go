package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
func (m *Model) firstEligibleDegreeIndex(cat sim.EducationCatalogView) int {
	firstElig := -1
	for i, d := range cat.Degrees {
		if !d.Eligible {
			continue
		}
		if firstElig < 0 {
			firstElig = i
		}
		if d.Tier == sim.DegreeBachelors {
			return i
		}
	}
	return firstElig
}

func (m *Model) OpenEducationModal() {
	m.pauseForModal()
	m.openModal("education")
	m.EduTargetISO = ""
	m.EduStep = 0 // 0=Degree Tier, 1=Faculty, 2=University Tier & Seat, 3=Spec + Minor + Financing
	m.EduTierCursor = 0
	if m.client() != nil {
		cat := m.client().QueryEducationCatalogForCountry(m.Lang, m.EduTargetISO)
		if firstElig := m.firstEligibleDegreeIndex(cat); firstElig >= 0 {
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

func (m *Model) cycleEduDestination(delta int) {
	if m.client() == nil {
		return
	}
	dests := m.client().QueryStudyAbroadDestinations(m.Lang)
	if len(dests) <= 1 {
		return
	}
	idx := 0
	for i, d := range dests {
		if m.EduTargetISO == "" {
			if d.IsHome {
				idx = i
				break
			}
		} else if strings.EqualFold(d.ISO3, m.EduTargetISO) {
			idx = i
			break
		}
	}
	next := (idx + delta + len(dests)) % len(dests)
	if dests[next].IsHome {
		m.EduTargetISO = ""
	} else {
		m.EduTargetISO = dests[next].ISO3
	}
	m.EduTierCursor = 0
	m.EduFacultyCursor = 0
	m.EduUniCursor = 0
	m.EduSpecCursor = 0
	m.EduMinorCursor = 0
	m.EduPayMode = ""
	m.StatusMsg = ""
	m.setPaneOffset("edu_body", 0)
	cat := m.client().QueryEducationCatalogForCountry(m.Lang, m.EduTargetISO)
	if firstElig := m.firstEligibleDegreeIndex(cat); firstElig >= 0 {
		m.EduTierCursor = firstElig
	}
}

func eduSelectedMinorID(cat sim.EducationCatalogView, tier, facID string, minorCursor int) string {
	if tier != sim.DegreeBachelors || minorCursor <= 0 || minorCursor > len(cat.Faculties) {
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
		lbl := kit.PickLang(ru,
			fmt.Sprintf("Statutory Free / Covered (%s)", zeroTxt),
			fmt.Sprintf("Бесплатно / Покрыто (%s)", zeroTxt))

		if cat.HasScholarshipVoucher {
			lbl = kit.PickLang(ru,
				fmt.Sprintf("Full Scholarship Grant (%s + 15%% odds)", zeroTxt),
				fmt.Sprintf("Полный грант (%s + 15%% к шансу)", zeroTxt))
		} else if uni.MonthlyStipendLocal > 0 {
			stipTxt := m.formatMoney(uni.MonthlyStipendLocal, cat.Currency)
			lbl = kit.PickLang(ru,
				fmt.Sprintf("Free Seat (%s) + %s/mo stipend", zeroTxt, stipTxt),
				fmt.Sprintf("Бюджет (%s) + стипендия %s/мес.", zeroTxt, stipTxt))

		}
		return []eduPayModeOption{{
			ChoiceID:    sim.EduPayCash,
			PaymentMode: sim.EduPayCash,
			Label:       lbl,
		}}
	}

	totTxt := m.formatMoney(uni.TotalLocal, cat.Currency)
	modes := []eduPayModeOption{{
		ChoiceID:    sim.EduPayCash,
		PaymentMode: sim.EduPayCash,
		Label: kit.PickLang(ru,
			fmt.Sprintf("Cash Upfront (%s)", totTxt),
			fmt.Sprintf("Оплата сразу (%s)", totTxt)),
	}}
	if ps.FullEligible {
		pTxt := m.formatMoney(ps.ParentShareFull, cat.Currency)
		modes = append(modes, eduPayModeOption{
			ChoiceID:    sim.EduPayParentsFull,
			PaymentMode: sim.EduPayParentsFull,
			Label: kit.PickLang(ru,
				fmt.Sprintf("Pay via Parents (100%% · %s)", pTxt),
				fmt.Sprintf("Оплата родителями (100%% · %s)", pTxt)),
		})
	}
	if ps.CopayEligible {
		half := ps.ParentShareHalf
		stuCash := uni.TotalLocal - half
		modes = append(modes, eduPayModeOption{
			ChoiceID:    "parents_copay_cash",
			PaymentMode: sim.EduPayParentsCopay,
			Label: kit.PickLang(ru,
				fmt.Sprintf("Parents 50%% (%s) + Cash (%s)", m.formatMoney(half, cat.Currency), m.formatMoney(stuCash, cat.Currency)),
				fmt.Sprintf("Родители 50%% (%s) + Наличные (%s)", m.formatMoney(half, cat.Currency), m.formatMoney(stuCash, cat.Currency))),
		})
		if cat.CanUseLoan {
			modes = append(modes, eduPayModeOption{
				ChoiceID:    "parents_copay_loan",
				PaymentMode: sim.EduPayParentsCopay,
				UseLoan:     true,
				Label: kit.PickLang(ru,
					fmt.Sprintf("Parents 50%% (%s) + Student Loan", m.formatMoney(half, cat.Currency)),
					fmt.Sprintf("Родители 50%% (%s) + Кредит", m.formatMoney(half, cat.Currency))),
			})
		}
	}
	if uni.ICLEligible {
		modes = append(modes, eduPayModeOption{
			ChoiceID:    sim.EduPayICLLoan,
			PaymentMode: sim.EduPayICLLoan,
			Label: kit.PickLang(ru,
				fmt.Sprintf("Income-Contingent Loan (%s, income-linked)", totTxt),
				fmt.Sprintf("Кредит по доходу ICL (%s)", totTxt)),
		})
	}
	if cat.CanUseLoan {
		modes = append(modes, eduPayModeOption{
			ChoiceID:    sim.EduPayLoan,
			PaymentMode: sim.EduPayLoan,
			UseLoan:     true,
			Label: kit.PickLang(ru,
				"Deferred Student Loan (10y after grad, "+uni.LoanMonthlyText+")",
				"Учебный кредит (10 лет после выпуска, "+uni.LoanMonthlyText+")"),
		})
	}
	return modes
}

func resolveActiveEduPayMode(modes []eduPayModeOption, selected string, legacyLoan bool) (int, eduPayModeOption) {
	if len(modes) == 0 {
		return 0, eduPayModeOption{ChoiceID: sim.EduPayCash, PaymentMode: sim.EduPayCash}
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

func eduTierVisualOrder(degrees []sim.DegreeOptionRow) []int {
	if len(degrees) == 0 {
		return nil
	}
	byTier := make(map[string]int, len(degrees))
	for i, d := range degrees {
		if _, exists := byTier[d.Tier]; !exists {
			byTier[d.Tier] = i
		}
	}
	used := make([]bool, len(degrees))
	order := make([]int, 0, len(degrees))
	claim := func(tier string) bool {
		idx, ok := byTier[tier]
		if !ok || used[idx] {
			return false
		}
		used[idx] = true
		order = append(order, idx)
		return true
	}

	claim(sim.DegreeVocational)
	if claim(sim.DegreeBachelors) {
		if claim(sim.DegreeMasters) {
			claim(sim.DegreePhD)
		}
		claim(sim.DegreeMBA)
		claim(sim.DegreePhD)
	}
	if claim(sim.DegreeProfessional) {
		claim(sim.DegreePhD)
	}
	for i := range degrees {
		if !used[i] {
			order = append(order, i)
		}
	}
	return order
}

func stepEduTierCursor(degrees []sim.DegreeOptionRow, currentIdx, delta int) int {
	order := eduTierVisualOrder(degrees)
	if len(order) == 0 {
		return 0
	}
	cur := kit.ClampInt(currentIdx, 0, len(degrees)-1)
	pos := 0
	for i, idx := range order {
		if idx == cur {
			pos = i
			break
		}
	}
	return order[kit.ClampInt(pos+delta, 0, len(order)-1)]
}

func (m *Model) setEduTierCursor(next int) {
	if next == m.EduTierCursor {
		return
	}
	m.EduTierCursor = next
	m.EduFacultyCursor = 0
	m.EduUniCursor = 0
	m.EduSpecCursor = 0
	m.EduPayMode = ""
}

func (m *Model) handleEducationModalKey(key string) (tea.Model, tea.Cmd) {
	cat := m.client().QueryEducationCatalogForCountry(m.Lang, m.EduTargetISO)
	if len(cat.Degrees) == 0 || len(cat.Faculties) == 0 {
		m.popModal("education")
		return m, m.maybeResumeAutoPlay()
	}
	m.EduTierCursor = kit.ClampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
	selDeg := cat.Degrees[m.EduTierCursor]

	// Filter faculties eligible for the selected tier (including 24m Conversion Master's for non-medical fields).
	eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
	if len(eligFacs) == 0 {
		eligFacs = cat.Faculties
	}
	m.EduFacultyCursor = kit.ClampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)
	selFac := eligFacs[m.EduFacultyCursor]
	minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
	unis := m.client().QueryUniOptionsForCountry(m.Lang, m.EduTargetISO, selDeg.Tier, selFac.ID, minorID)
	m.EduUniCursor = kit.ClampInt(m.EduUniCursor, 0, max(len(unis)-1, 0))
	var selUni sim.UniOptionRow
	if len(unis) > 0 {
		selUni = unis[m.EduUniCursor]
	}
	m.EduSpecCursor = kit.ClampInt(m.EduSpecCursor, 0, max(len(selFac.Specializations)-1, 0))

	switch key {
	case "c", "]":
		m.cycleEduDestination(1)
		return m, nil
	case "[":
		m.cycleEduDestination(-1)
		return m, nil
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		if m.EduStep > 0 {
			m.EduStep--
			m.StatusMsg = ""
			return m, nil
		}
		m.popModal("education")
		return m, m.maybeResumeAutoPlay()
	case "left":
		if m.EduStep > 0 {
			m.EduStep--
			m.StatusMsg = ""
		}
		return m, nil
	case "up":
		switch m.EduStep {
		case 0:
			m.setEduTierCursor(stepEduTierCursor(cat.Degrees, m.EduTierCursor, -1))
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
			m.setEduTierCursor(stepEduTierCursor(cat.Degrees, m.EduTierCursor, 1))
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
			m.EduFacultyCursor = max(m.EduFacultyCursor-6, 0)
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "pgdown":
		if m.EduStep == 1 {
			m.EduFacultyCursor = min(m.EduFacultyCursor+6, max(len(eligFacs)-1, 0))
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "home":
		switch m.EduStep {
		case 0:
			if order := eduTierVisualOrder(cat.Degrees); len(order) > 0 {
				m.setEduTierCursor(order[0])
			}
		case 1:
			m.EduFacultyCursor = 0
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "end":
		switch m.EduStep {
		case 0:
			if order := eduTierVisualOrder(cat.Degrees); len(order) > 0 {
				m.setEduTierCursor(order[len(order)-1])
			}
		case 1:
			m.EduFacultyCursor = max(len(eligFacs)-1, 0)
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		}
		return m, nil
	case "m":
		// Cycle optional interdisciplinary Minor for Bachelor's degrees (0 = None, 1..N = other core faculty).
		if selDeg.Tier == sim.DegreeBachelors {
			m.EduMinorCursor = (m.EduMinorCursor + 1) % (len(cat.Faculties) + 1)
			if m.EduMinorCursor > 0 && cat.Faculties[m.EduMinorCursor-1].ID == selFac.ID {
				m.EduMinorCursor = (m.EduMinorCursor + 1) % (len(cat.Faculties) + 1)
			}
		}
		return m, nil
	case "f":
		// Cycle eligible financing modes (Cash, Parents 100%, Parents 50% + Cash/Loan, ICL, Deferred Loan).
		ps := m.client().QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
		modes := m.eligibleEduPayModes(cat, selUni, ps)
		if len(modes) <= 1 {
			if selUni.TotalLocal > 0 && !cat.CanUseLoan && !ps.FullEligible && !ps.CopayEligible && !selUni.ICLEligible {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Student loans require credit score 620+.", "Учебный кредит доступен при кредитном рейтинге от 620.")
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
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Prerequisites not met for this degree.", "Не выполнены требования для этой ступени.")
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
		ps := m.client().QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
		modes := m.eligibleEduPayModes(cat, selUni, ps)
		_, activeMode := resolveActiveEduPayMode(modes, m.EduPayMode, m.EduUseLoan)

		raw, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
			Kind:              "degree",
			DegreeTier:        selDeg.Tier,
			MajorID:           selFac.ID,
			SpecializationID:  specID,
			MinorMajorID:      minorID,
			TargetCountryISO3: m.EduTargetISO,
			InstitutionTier:   selUni.Tier,
			SeatTrack:         selUni.Seat,
			PaymentMode:       activeMode.PaymentMode,
			UseLoan:           activeMode.UseLoan,
		})
		env := kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.StatusMsg = prev.ErrorText
			return m, nil
		}
		m.popModal("education")
		return m, m.queuePreview(env)
	}
	return m, nil
}

func (m *Model) eligibleFacultiesForTier(cat sim.EducationCatalogView, tier string) []sim.FacultyOptionRow {
	var out []sim.FacultyOptionRow
	for _, fac := range cat.Faculties {
		if tier == sim.DegreeProfessional && fac.RequiresBachelorsForProf && !cat.HasBachelors {
			continue
		}
		if tier == sim.DegreeMasters && fac.ID == "medicine_clinical" && !cat.CanEnrollMedMasters {
			continue
		}
		if slices.Contains(fac.AllowedTiers, tier) {
			out = append(out, fac)
			continue
		}
		if tier == sim.DegreeMasters && fac.ID != "medicine_clinical" {
			out = append(out, fac)
		}
	}
	return out
}

// RenderEducationModal renders the 4-step Higher-Education Enrollment Picker cleanly within 80x24..120x36.
func (m *Model) RenderEducationModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compactV := height <= 25
	padY, padX := 1, 2
	if compactV {
		padY, padX = 0, 1
	}
	cat := m.client().QueryEducationCatalogForCountry(m.Lang, m.EduTargetISO)
	boxW := min(width-4, 88)
	innerW := max(boxW-padX*2, 40)

	grantBadge := ""
	if cat.HasScholarshipVoucher {
		pct := int(cat.ScholarshipVoucherPct * 100)
		if pct <= 0 {
			pct = 100
		}
		grantBadge = fmt.Sprintf(kit.PickLang(ru, " [Grant -%d%%]", " [Грант -%d%%]"), pct)
	}
	stepTitle := kit.PickLang(ru,
		fmt.Sprintf("University Enrollment (%s) — Step %d/4%s", cat.CountryISO3, m.EduStep+1, grantBadge),
		fmt.Sprintf("Поступление в вуз (%s) — Шаг %d/4%s", cat.CountryISO3, m.EduStep+1, grantBadge))

	minPill := m.tr("ui.dock.minimize")
	headerLine := joinLeftRightOpt(m.Theme.Brand.Render(stepTitle), m.Theme.Badge.Render(minPill), innerW, m.Theme.ASCII)
	hintLine := kit.PickLang(ru,
		"↑/↓ · [C]: Country · Enter: Next · [M]: Minor · [F]: Pay · Tab: Min · Esc: Back",
		"↑/↓ · [C]: Страна · Enter: Далее · [M]: Доп. профиль · [F]: Оплата · Tab · Esc: Назад")

	if innerW >= 96 {
		hintLine = kit.PickLang(ru,
			"↑/↓/PgUp/PgDn: Choose · [C]: Country · Enter: Next · [M]: Minor · [F]: Financing · Tab: Min · Esc: Back",
			"↑/↓/PgUp/PgDn: Выбор · [C]: Страна · Enter: Далее · [M]: Доп. профиль · [F]: Оплата · Tab: Св. · Esc: Назад")
	}

	dests := m.client().QueryStudyAbroadDestinations(m.Lang)
	selDest := sim.StudyAbroadDestRow{
		ISO3:   cat.CountryISO3,
		Name:   cat.CountryISO3,
		IsHome: true,
	}
	for _, d := range dests {
		if m.EduTargetISO == "" {
			if d.IsHome {
				selDest = d
				break
			}
		} else if strings.EqualFold(d.ISO3, m.EduTargetISO) {
			selDest = d
			break
		}
	}
	leftArrow := "[<]"
	rightArrow := "[>]"
	tag := m.tr("ui.edu.home_country")
	statusTxt := ""
	if !selDest.IsHome {
		tag = m.tr("ui.edu.abroad_tag")
		langTag := m.tr("ui.edu.lang_gate_fail")
		if selDest.LangGateOK {
			langTag = m.tr("ui.edu.lang_gate_ok")
		}
		if selDest.NeedsVisa {
			statusTxt = fmt.Sprintf(" · %s · %s %d%%", langTag, m.tr("ui.edu.visa_odds"), selDest.VisaOddsPct)
		} else {
			statusTxt = fmt.Sprintf(" · %s", langTag)
		}
	}
	midText := fmt.Sprintf("%s: %s (%s) [%s]%s", m.tr("ui.edu.study_country"), selDest.Name, selDest.ISO3, tag, statusTxt)
	midCap := max(innerW-ansi.StringWidth(leftArrow)-ansi.StringWidth(rightArrow)-2, 8)
	midFit := TruncateTail(midText, midCap, m.Theme.ASCII)
	destLeft := m.Theme.Badge.Render(leftArrow) + " "
	if !selDest.IsHome && !selDest.LangGateOK {
		destLeft += m.Theme.Warning.Render(midFit)
	} else if !selDest.IsHome {
		destLeft += m.Theme.Positive.Render(midFit)
	} else {
		destLeft += m.Theme.Value.Render(midFit)
	}
	destBar := joinLeftRightOpt(destLeft, m.Theme.Badge.Render(rightArrow), innerW, m.Theme.ASCII)

	const destBarIdx = 2
	hdrLines := []string{
		headerLine,
		m.Theme.Muted.Render(FitWidth(hintLine, innerW)),
		destBar,
		m.Theme.RuleLine(innerW),
	}

	buildEduBody := func(w int) ([]string, []PaneHit, int, int) {
		var body []string
		var hits []PaneHit
		selStart, selEnd := -1, -1

		if len(cat.Degrees) == 0 || len(cat.Faculties) == 0 {
			body = append(body, WrapStyledLines(kit.PickLang(ru, "No programs available.", "Нет доступных программ."), w, m.Theme.Warning)...)
			return body, hits, selStart, selEnd
		}
		m.EduTierCursor = kit.ClampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
		selDeg := cat.Degrees[m.EduTierCursor]
		eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
		if len(eligFacs) == 0 {
			eligFacs = cat.Faculties
		}
		m.EduFacultyCursor = kit.ClampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)
		selFac := eligFacs[m.EduFacultyCursor]
		minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
		unis := m.client().QueryUniOptionsForCountry(m.Lang, m.EduTargetISO, selDeg.Tier, selFac.ID, minorID)
		m.EduUniCursor = kit.ClampInt(m.EduUniCursor, 0, max(len(unis)-1, 0))

		switch m.EduStep {
		case 0:
			body = append(body, m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "1. Select Degree Tier", "1. Выберите ступень образования"), w, m.Theme.ASCII)))
			formatDeg := func(i int, d sim.DegreeOptionRow) (string, bool) {
				prefix := "  "
				if i == m.EduTierCursor {
					prefix = "> "
				}
				if !d.Eligible {
					prereq := d.PrerequisiteText
					if prereq == "" {
						prereq = kit.PickLang(ru, "Prerequisites not met", "Недоступно")
					}
					if d.Subtitle != "" {
						return fmt.Sprintf("%s%s · %s [%s · %s]", prefix, d.FullName, d.Subtitle, kit.PickLang(ru, "Locked", "Закрыто"), prereq), false
					}
					return fmt.Sprintf("%s%s [%s · %s]", prefix, d.FullName, kit.PickLang(ru, "Locked", "Закрыто"), prereq), false
				}
				gemTag := ""
				if d.GEMEligible {
					gemTag = kit.PickLang(ru, " [GEM 48m]", " [Ускор. 48м]")
				}
				subTag := ""
				if d.Subtitle != "" {
					subTag = " · " + d.Subtitle
				}
				return fmt.Sprintf("%s%s · %s · %s%s%s", prefix, d.FullName, d.DurationText, d.EstTuitionText, gemTag, subTag), true
			}
			// Render degree prerequisite progression using lipgloss/tree cleanly mapping leaf tokens back to hits.
			byTier := map[string]int{}
			for i, d := range cat.Degrees {
				byTier[d.Tier] = i
			}
			used := map[string]bool{}
			claimTier := func(tier string) (string, bool) {
				idx, ok := byTier[tier]
				if !ok || used[tier] {
					return "", false
				}
				used[tier] = true
				return fmt.Sprintf("__WL_DEG_%d__", idx), true
			}
			t := NewStyledTree(kit.PickLang(ru, "Secondary / High School", "Среднее образование"), m.Theme)
			if tok, ok := claimTier(sim.DegreeVocational); ok {
				t.Child(tok)
			}
			if tok, ok := claimTier(sim.DegreeBachelors); ok {
				baTree := NewStyledTree(tok, m.Theme)
				if mTok, hasM := claimTier(sim.DegreeMasters); hasM {
					mTree := NewStyledTree(mTok, m.Theme)
					if phdTok, hasPhD := claimTier(sim.DegreePhD); hasPhD {
						mTree.Child(phdTok)
					}
					baTree.Child(mTree)
				}
				if mbaTok, hasMBA := claimTier(sim.DegreeMBA); hasMBA {
					baTree.Child(mbaTok)
				}
				if phdTok, hasPhD := claimTier(sim.DegreePhD); hasPhD {
					baTree.Child(phdTok)
				}
				t.Child(baTree)
			}
			if tok, ok := claimTier(sim.DegreeProfessional); ok {
				profTree := NewStyledTree(tok, m.Theme)
				if phdTok, hasPhD := claimTier(sim.DegreePhD); hasPhD {
					profTree.Child(phdTok)
				}
				t.Child(profTree)
			}
			for i, d := range cat.Degrees {
				if !used[d.Tier] {
					t.Child(fmt.Sprintf("__WL_DEG_%d__", i))
				}
			}
			treeStr := t.String()
			for _, rawLn := range strings.Split(strings.TrimRight(treeStr, "\n"), "\n") {
				tokenIdx := -1
				if pos := strings.Index(rawLn, "__WL_DEG_"); pos >= 0 {
					endPos := strings.Index(rawLn[pos+9:], "__")
					if endPos > 0 {
						var idxParsed int
						if _, scanErr := fmt.Sscanf(rawLn[pos+9:pos+9+endPos], "%d", &idxParsed); scanErr == nil {
							tokenIdx = idxParsed
						}
					}
				}
				if tokenIdx >= 0 && tokenIdx < len(cat.Degrees) {
					d := cat.Degrees[tokenIdx]
					tok := fmt.Sprintf("__WL_DEG_%d__", tokenIdx)
					treePref := rawLn[:strings.Index(rawLn, tok)]
					prefW := ansi.StringWidth(treePref)
					lbl, elig := formatDeg(tokenIdx, d)
					st := m.Theme.Value
					if tokenIdx == m.EduTierCursor {
						st = m.Theme.Selected
					} else if !elig {
						st = m.Theme.Locked
					}
					wrapped := WrapPlain(lbl, max(w-prefW, 12))
					idxCopy := tokenIdx
					if tokenIdx == m.EduTierCursor {
						selStart = len(body)
					}
					for li, wl := range wrapped {
						lead := treePref
						if li > 0 {
							lead = strings.Repeat(" ", prefW)
						}
						if elig {
							hits = append(hits, PaneHit{
								LineIdx: len(body), X1: 0, X2: w - 1,
								Target: func(mod *Model) tea.Cmd {
									mod.EduTierCursor = idxCopy
									mod.EduFacultyCursor = 0
									mod.EduUniCursor = 0
									mod.EduSpecCursor = 0
									mod.EduPayMode = ""
									mod.EduStep = 1
									mod.StatusMsg = ""
									return nil
								},
							})
						}
						body = append(body, ClampLine(m.Theme.ScrollRail.Render(lead)+st.Render(wl), w))
					}
					if tokenIdx == m.EduTierCursor {
						selEnd = len(body) - 1
					}
				} else {
					body = append(body, ClampLine(rawLn, w))
				}
			}

		case 1:
			body = append(body, m.Theme.SectionHeader.Render(TruncateTail(
				fmt.Sprintf("%s: %s (%d/%d)", kit.PickLang(ru, "2. Select Academic Faculty", "2. Выберите факультет"),
					selDeg.FullName, m.EduFacultyCursor+1, len(eligFacs)), w, m.Theme.ASCII)))

			maxRows := kit.ClampInt(height-12, 6, 18)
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
			endIdx := min(startIdx+maxRows, len(eligFacs))

			for i := startIdx; i < endIdx; i++ {
				f := eligFacs[i]
				idx := i
				prefix := "  "
				if i == m.EduFacultyCursor {
					prefix = "> "
				}
				row := FitWidth(fmt.Sprintf("%s%2d. %s (ISCED %s · %.2fx)", prefix, i+1, f.Name, f.ISCEDFCode, f.TuitionMult), w)
				hits = append(hits, PaneHit{
					LineIdx: len(body), X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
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
					body = append(body, m.Theme.Selected.Render(row))
				} else {
					body = append(body, m.Theme.Value.Render(row))
				}
			}
			if len(eligFacs) > maxRows {
				scrollHint := fmt.Sprintf(kit.PickLang(ru,
					"Showing %d–%d of %d faculties · ↑/↓, PgUp/PgDn or Wheel to scroll",
					"Показано %d–%d из %d факультетов · ↑/↓, PgUp/PgDn или колесо"),

					startIdx+1, endIdx, len(eligFacs))
				body = append(body, WrapStyledLines(scrollHint, w, m.Theme.Muted)...)
			}

		case 2:
			ceilName := m.tr("modern.uni_tier." + string(cat.CountryMaxTier))
			stepHead := fmt.Sprintf("%s · %s (%s)",
				kit.PickLang(ru, "3. Select University Tier & Seat", "3. Уровень вуза и форма обучения"),
				selDeg.ShortName, ceilName)
			body = append(body, WrapStyledLines(stepHead, w, m.Theme.SectionHeader)...)

			verbosePayoff := height >= 28
			for i, u := range unis {
				idx := i
				prefix := "  "
				if i == m.EduUniCursor {
					prefix = "> "
				}
				rightMeta := fmt.Sprintf("%s · %s ~%d%%", u.CostText, kit.PickLang(ru, "Odds", "Шанс"), u.OddsPct)
				row := FitWidth(joinLeftRightOpt(prefix+u.Title, rightMeta, w, m.Theme.ASCII), w)
				hits = append(hits, PaneHit{
					LineIdx: len(body), X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						mod.EduUniCursor = idx
						mod.EduPayMode = ""
						mod.EduStep = 3
						mod.StatusMsg = ""
						return nil
					},
				})
				if i == m.EduUniCursor {
					selStart = len(body)
					body = append(body, m.Theme.Selected.Render(row))
				} else {
					body = append(body, m.Theme.Value.Render(row))
				}
				if verbosePayoff {
					body = append(body, WrapStyledLines("    "+u.PayoffLine, w, m.Theme.Muted)...)
				}
				if i == m.EduUniCursor {
					selEnd = len(body) - 1
				}
			}
			if !verbosePayoff && len(unis) > 0 {
				body = append(body, "")
				body = append(body, WrapStyledLines("  "+unis[m.EduUniCursor].PayoffLine, w, m.Theme.Label)...)
			}
			if cat.CountryNote != "" {
				body = append(body, "")
				body = append(body, WrapStyledLines(cat.CountryNote, w, m.Theme.Muted)...)
			}

		default:
			var selUni sim.UniOptionRow
			if len(unis) > 0 {
				selUni = unis[m.EduUniCursor]
			}
			stepHead := fmt.Sprintf("%s: %s · %s",
				kit.PickLang(ru, "4. Specialization & Financing", "4. Специализация и оплата"),
				selDeg.ShortName, selFac.ShortName)
			body = append(body, WrapStyledLines(stepHead, w, m.Theme.SectionHeader)...)
			for i, sp := range selFac.Specializations {
				idx := i
				prefix := "  "
				if i == m.EduSpecCursor {
					prefix = "> "
				}
				st := m.Theme.Value
				if i == m.EduSpecCursor {
					st = m.Theme.Selected
				}
				if i == m.EduSpecCursor {
					selStart = len(body)
				}
				for _, wl := range WrapPlain(prefix+sp.Name, w) {
					hits = append(hits, PaneHit{
						LineIdx: len(body), X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.EduSpecCursor = idx
							return nil
						},
					})
					body = append(body, st.Render(wl))
				}
				if i == m.EduSpecCursor {
					selEnd = len(body) - 1
				}
			}
			body = append(body, "")
			if selDeg.Tier == sim.DegreeBachelors {
				minorTxt := kit.PickLang(ru, "None (+0 load)", "Нет (+0 нагр.)")
				if m.EduMinorCursor > 0 && m.EduMinorCursor <= len(cat.Faculties) {
					minorTxt = cat.Faculties[m.EduMinorCursor-1].ShortName + kit.PickLang(ru, " (+4 load, +15% tuition)", " (+4 нагр., +15% оплаты)")
				}
				mStart := len(body)
				for _, wl := range WrapStyledLines(
					fmt.Sprintf("[M] %s: %s", kit.PickLang(ru, "Optional Minor", "Доп. специализация"), minorTxt), w, m.Theme.Label) {
					hits = append(hits, PaneHit{
						LineIdx: len(body), X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleEducationModalKey("m"); return cmd },
					})
					body = append(body, wl)
				}
				_ = mStart
			}
			ps := m.client().QueryParentTuitionSupport(m.Lang, selDeg.Tier, selUni.TotalLocal)
			modes := m.eligibleEduPayModes(cat, selUni, ps)
			_, activeMode := resolveActiveEduPayMode(modes, m.EduPayMode, m.EduUseLoan)
			for _, wl := range WrapStyledLines(
				fmt.Sprintf("[F] %s: %s", kit.PickLang(ru, "Financing", "Оплата"), activeMode.Label), w, m.Theme.Badge) {
				hits = append(hits, PaneHit{
					LineIdx: len(body), X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleEducationModalKey("f"); return cmd },
				})
				body = append(body, wl)
			}
			if ps.StatusLine != "" {
				body = append(body, WrapStyledLines(ps.StatusLine, w, m.Theme.Muted)...)
			}
			if selUni.BreakdownLine != "" {
				body = append(body, WrapStyledLines(selUni.BreakdownLine, w, m.Theme.Muted)...)
			}
			body = append(body, WrapStyledLines(m.tr("ui.tip.icl"), w, m.Theme.Muted)...)
		}

		if m.StatusMsg != "" {
			body = append(body, "")
			body = append(body, WrapStyledLines(m.StatusMsg, w, m.Theme.Warning)...)
		}
		return body, hits, selStart, selEnd
	}

	maxBodyCap := max(height-2-2*padY-len(hdrLines), 4)
	bodyLines, paneHits, selStart, selEnd := buildEduBody(innerW)
	if len(bodyLines) > maxBodyCap && innerW >= 8 {
		bodyLines, paneHits, selStart, selEnd = buildEduBody(innerW - 1)
	}
	bodyH := kit.ClampInt(len(bodyLines), 1, maxBodyCap)
	eduCurKey := m.EduStep*100000 + m.EduTierCursor
	switch m.EduStep {
	case 1:
		eduCurKey = m.EduStep*100000 + m.EduFacultyCursor
	case 2:
		eduCurKey = m.EduStep*100000 + m.EduUniCursor
	case 3:
		eduCurKey = m.EduStep*100000 + m.EduSpecCursor*100 + m.EduMinorCursor
	}
	off := m.paneOffset("edu_body")
	if selStart >= 0 && selEnd >= selStart {
		off = m.ensureCursorVisible("edu_body", eduCurKey, selStart, selEnd, bodyH)
	}
	paneRendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "edu_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   off,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("edu_body", actOff)

	lines := append(hdrLines, strings.Split(paneRendered, "\n")...)
	box := m.Theme.RenderModalSurface(boxW, padY, padX, false, strings.Join(lines, "\n"))
	boxRenderedW := lipgloss.Width(box)
	boxH := len(strings.Split(box, "\n"))
	boxX := max((width-boxRenderedW)/2, 0)
	boxY := max((height-boxH)/2, 0)
	contentX := boxX + 1 + padX
	contentY := boxY + 1 + padY
	minW := ansi.StringWidth(minPill)
	minX2 := min(contentX+innerW-1, width-1)
	minX1 := max(minX2-minW+1, contentX)
	m.addHit(minX1, contentY, minX2, contentY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	if len(dests) > 1 {
		lw := ansi.StringWidth(leftArrow)
		rw := ansi.StringWidth(rightArrow)
		m.addHit(contentX, contentY+destBarIdx, min(contentX+lw-1, width-1), contentY+destBarIdx, func(mod *Model) tea.Cmd {
			mod.cycleEduDestination(-1)
			return nil
		})
		rx2 := min(contentX+innerW-1, width-1)
		rx1 := max(rx2-rw+1, contentX)
		m.addHit(rx1, contentY+destBarIdx, rx2, contentY+destBarIdx, func(mod *Model) tea.Cmd {
			mod.cycleEduDestination(1)
			return nil
		})
	}
	m.registerPaneHits(contentX, contentY+len(hdrLines), relHits)
	m.registerPaneRect("edu_body", contentX, contentY+len(hdrLines), contentX+innerW-1, contentY+len(hdrLines)+bodyH-1, maxOff)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

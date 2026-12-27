package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

func (m *Model) mortgageConfig() (propClass, propTier, rateType string, termMonths int, useMode string) {
	propClass = sim.NormalizePropertyClass(m.MortPropClass)
	propTier = m.MortPropTier
	switch {
	case sim.IsCommercialPropertyClass(propClass):
		if !containsStr(sim.AllCommercialGrades(), propTier) {
			propTier = sim.CommGradeSmall
		}
	case sim.IsMultifamilyPropertyClass(propClass):
		if !containsStr(sim.AllMultifamilyGrades(), propTier) {
			propTier = sim.MFGrade4Plex
		}
	case sim.IsLandAgriPropertyClass(propClass):
		if !containsStr(sim.AllLandAgriGrades(), propTier) {
			propTier = sim.LandGradeSmallPlot
		}
	default:
		if !containsStr(sim.AllResidentialPurchaseTiers(), propTier) {
			propTier = sim.Tier1BR
		}
	}
	rateType = m.MortRateType
	if rateType != sim.RateTypeVariable {
		rateType = sim.RateTypeFixed
	}
	termMonths = m.MortTermMonths
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}
	switch {
	case sim.IsCommercialPropertyClass(propClass):
		useMode = sim.PropUseCommercialRent
	case sim.IsIncomeOnlyPropertyClass(propClass):
		useMode = sim.PropUseRental
	case m.MortUseMode == sim.PropUsePrimary || m.MortUseMode == sim.PropUseRental || m.MortUseMode == sim.PropUseVacation:
		useMode = m.MortUseMode
	case m.MortIsPrimary:
		useMode = sim.PropUsePrimary
	default:
		useMode = sim.PropUseRental
	}
	return propClass, propTier, rateType, termMonths, useMode
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func mortClassLabel(cls string, compact, ru bool) string {
	switch cls {
	case sim.PropClassMultifamily:
		if compact {
			return kit.PickLang(ru, "Multifamily", "Мн.дом")
		}
		return kit.PickLang(ru, "Multifamily", "Многокв. дом")
	case sim.PropClassLandAgri:
		if compact {
			return kit.PickLang(ru, "Land/Timber", "Земля")
		}
		return kit.PickLang(ru, "Land / Agri / Timber", "Земля и лес")
	case sim.PropClassRetail:
		if compact {
			return kit.PickLang(ru, "Retail CRE", "Торг.")
		}
		return kit.PickLang(ru, "Commercial Retail", "Торговая площадь")
	case sim.PropClassOffice:
		if compact {
			return kit.PickLang(ru, "Office CRE", "Офис")
		}
		return kit.PickLang(ru, "Commercial Office", "Офисная недв.")
	case sim.PropClassWarehouse:
		if compact {
			return kit.PickLang(ru, "Warehouse CRE", "Склад")
		}
		return kit.PickLang(ru, "Warehouse / Logistics", "Склад / Логистика")
	default:
		if compact {
			return kit.PickLang(ru, "Residential", "Жильё")
		}
		return kit.PickLang(ru, "Residential Home", "Жилая недвижимость")
	}
}

func mortTierLabel(cls, tier string, compact, ru bool) string {
	switch {
	case sim.IsCommercialPropertyClass(cls):
		switch tier {
		case sim.CommGradePrime:
			return kit.PickLang(ru, "Class A Prime", "Класс A (Премиум)")
		case sim.CommGradeMid:
			return kit.PickLang(ru, "Mid-Tier Space", "Средний формат")
		default:
			return kit.PickLang(ru, "Small Starter", "Малый формат")
		}
	case sim.IsMultifamilyPropertyClass(cls):
		switch tier {
		case sim.MFGrade40Unit:
			return kit.PickLang(ru, "40-Unit Block", "40-кв. комплекс")
		case sim.MFGrade12Unit:
			return kit.PickLang(ru, "12-Unit Bldg", "12-кв. дом")
		default:
			return kit.PickLang(ru, "4-Plex (4u)", "4-кв. дом")
		}
	case sim.IsLandAgriPropertyClass(cls):
		switch tier {
		case sim.LandGradeCropland:
			if compact {
				return kit.PickLang(ru, "Crop 40 ha", "Пашня 40 га")
			}
			return kit.PickLang(ru, "Cropland (40 ha)", "Пашня (40 га)")
		case sim.LandGradeTimberland:
			if compact {
				return kit.PickLang(ru, "Timber 150 ha", "Лес 150 га")
			}
			return kit.PickLang(ru, "Timberland (150 ha)", "Лес (150 га)")
		default:
			if compact {
				return kit.PickLang(ru, "Plot 5 ha", "Участок 5 га")
			}
			return kit.PickLang(ru, "Small Plot (5 ha)", "Участок (5 га)")
		}
	}
	switch tier {
	case sim.TierStudio:
		return kit.PickLang(ru, "Studio", "Студия")
	case sim.TierFamily:
		return kit.PickLang(ru, "Family (2-3BR)", "Сем. (2-3 к.)")
	case sim.TierSuburban:
		return kit.PickLang(ru, "Suburban House", "Загор. дом")
	case sim.TierPenthouse:
		return kit.PickLang(ru, "Penthouse", "Пентхаус")
	case sim.TierLuxuryVilla:
		return kit.PickLang(ru, "Luxury Villa", "Вилла / поместье")
	case sim.TierPrivateIsland:
		if compact {
			return kit.PickLang(ru, "Priv. Island", "Част. остров")
		}
		return kit.PickLang(ru, "Private Island", "Частный остров")
	default:
		if compact {
			return kit.PickLang(ru, "1BR Apt", "1-к. кв.")
		}
		return kit.PickLang(ru, "1BR Apartment", "1-комн. кв.")
	}
}

func (m *Model) cycleMortClass() {
	order := sim.AllPropertyClasses()
	cur := sim.NormalizePropertyClass(m.MortPropClass)
	next := order[0]
	for i, c := range order {
		if c == cur {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.MortPropClass = next
	switch {
	case sim.IsCommercialPropertyClass(next):
		m.MortPropTier = sim.CommGradeSmall
		m.MortUseMode = sim.PropUseCommercialRent
		m.MortIsPrimary = false
		m.MortDistressed = false
	case sim.IsMultifamilyPropertyClass(next):
		m.MortPropTier = sim.MFGrade4Plex
		m.MortUseMode = sim.PropUseRental
		m.MortIsPrimary = false
	case sim.IsLandAgriPropertyClass(next):
		m.MortPropTier = sim.LandGradeSmallPlot
		m.MortUseMode = sim.PropUseRental
		m.MortIsPrimary = false
		m.MortDistressed = false
	default:
		m.MortPropTier = sim.Tier1BR
		if m.mortSelectedCityIsLocal() {
			m.MortUseMode = sim.PropUsePrimary
			m.MortIsPrimary = true
		} else {
			m.MortUseMode = sim.PropUseVacation
			m.MortIsPrimary = false
		}
	}
	m.MortNotice = ""
}

func (m *Model) cycleMortTier(delta int) {
	cls := sim.NormalizePropertyClass(m.MortPropClass)
	var opts []string
	switch {
	case sim.IsCommercialPropertyClass(cls):
		opts = sim.AllCommercialGrades()
	case sim.IsMultifamilyPropertyClass(cls):
		opts = sim.AllMultifamilyGrades()
	case sim.IsLandAgriPropertyClass(cls):
		opts = sim.AllLandAgriGrades()
	default:
		opts = sim.AllResidentialPurchaseTiers()
	}
	idx := 0
	for i, t := range opts {
		if t == m.MortPropTier {
			idx = i
			break
		}
	}
	next := (idx + delta) % len(opts)
	if next < 0 {
		next += len(opts)
	}
	m.MortPropTier = opts[next]
	if m.MortPropTier == sim.TierPrivateIsland || m.MortPropTier == sim.MFGrade40Unit {
		m.MortDistressed = false
	}
	m.MortNotice = ""
}

func (m *Model) mortSelectedCityIsLocal() bool {
	if m.client() == nil {
		return true
	}
	cities := m.client().QueryRealEstateCities(m.Lang)
	if len(cities) == 0 {
		return true
	}
	if m.MortCityID == 0 && m.MortCityDefID == "" {
		return true
	}
	for _, c := range cities {
		if (m.MortCityID != 0 && c.CityID == m.MortCityID) || (m.MortCityDefID != "" && c.CityDefID == m.MortCityDefID) {
			return c.IsLocal
		}
	}
	return false
}

func (m *Model) cycleMortCity(delta int) {
	if m.client() == nil {
		return
	}
	cities := m.client().QueryRealEstateCities(m.Lang)
	if len(cities) == 0 {
		return
	}
	cur := kit.ClampInt(m.MortCityCursor, 0, len(cities)-1)
	for i, c := range cities {
		if (m.MortCityID != 0 && c.CityID == m.MortCityID) || (m.MortCityDefID != "" && c.CityDefID == m.MortCityDefID) {
			cur = i
			break
		}
	}
	next := (cur + delta) % len(cities)
	if next < 0 {
		next += len(cities)
	}
	opt := cities[next]
	m.MortCityCursor = next
	m.MortCityID = opt.CityID
	m.MortCityDefID = opt.CityDefID
	if !opt.IsLocal && !sim.IsIncomeOnlyPropertyClass(sim.NormalizePropertyClass(m.MortPropClass)) && m.MortUseMode == sim.PropUsePrimary {
		m.MortUseMode = sim.PropUseVacation
		m.MortIsPrimary = false
	}
	m.MortNotice = ""
}

// OpenMortgageModal opens the on-demand Global Residential, Vacation & Investment Property Purchase configurator.
func (m *Model) OpenMortgageModal() {
	m.OpenMortgageModalForCity(0, "", "")
}

// OpenMortgageModalForCity opens the Property Purchase & Mortgage configurator pre-targeted to cityID/cityDefID.
func (m *Model) OpenMortgageModalForCity(cityID kernel.EntityID, cityDefID, initUseMode string) {
	m.pauseForModal()
	m.openModal("mortgage")
	m.MortPresetCursor = 0
	m.MortPropClass = sim.PropClassResidential
	m.MortPropTier = sim.Tier1BR
	m.MortRateType = sim.RateTypeFixed
	m.MortTermMonths = 240
	m.MortJointSpouse = false
	m.MortDistressed = false
	m.MortNotice = ""
	m.MortCityCursor = 0
	m.MortCityID = cityID
	m.MortCityDefID = cityDefID

	isLocal := true
	if m.client() != nil {
		cities := m.client().QueryRealEstateCities(m.Lang)
		if len(cities) > 0 {
			pickedIdx := -1
			for i, c := range cities {
				if (cityID != 0 && c.CityID == cityID) || (cityDefID != "" && c.CityDefID == cityDefID) {
					pickedIdx = i
					break
				}
			}
			if pickedIdx < 0 {
				pickedIdx = 0
			}
			opt := cities[pickedIdx]
			m.MortCityCursor = pickedIdx
			m.MortCityID = opt.CityID
			m.MortCityDefID = opt.CityDefID
			isLocal = opt.IsLocal
		}
		hasPrimary := false
		for _, pr := range m.client().QueryItems(m.Lang).OwnedProperties {
			if pr.IsPrimary {
				hasPrimary = true
				break
			}
		}
		switch initUseMode {
		case sim.PropUsePrimary, sim.PropUseRental, sim.PropUseVacation:
			m.MortUseMode = initUseMode
		default:
			if !isLocal {
				m.MortUseMode = sim.PropUseVacation
			} else if hasPrimary {
				m.MortUseMode = sim.PropUseRental
			} else {
				m.MortUseMode = sim.PropUsePrimary
			}
		}
		if !isLocal && m.MortUseMode == sim.PropUsePrimary {
			m.MortUseMode = sim.PropUseVacation
		}
		m.MortIsPrimary = m.MortUseMode == sim.PropUsePrimary

		cls, tier, rt, term, useMode := m.mortgageConfig()
		if q := m.client().EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			for i, p := range q.Presets {
				if p.Preview.Valid {
					m.MortPresetCursor = i
					break
				}
			}
		}
	} else {
		m.MortUseMode = sim.PropUsePrimary
		m.MortIsPrimary = true
	}
}

func (m *Model) mortgagePresetCommand(q *sim.HomeMortgageQuoteView, presetIdx int) (kernel.CommandEnvelope, wire.ActionPreviewDTO) {
	if q == nil || len(q.Presets) == 0 || m.client() == nil {
		return kernel.CommandEnvelope{}, wire.ActionPreviewDTO{}
	}
	idx := kit.ClampInt(presetIdx, 0, len(q.Presets)-1)
	pr := q.Presets[idx]
	cls, tier, rt, term, _ := m.mortgageConfig()
	effUse := q.UseMode
	occPrimary := effUse == sim.PropUsePrimary && !sim.IsIncomeOnlyPropertyClass(cls)
	raw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:          q.CityID,
		TargetCityDefID: q.TargetCityDefID,
		PurchasePrice:   q.PurchasePriceLocal,
		DownPayment:     pr.DownPaymentLocal,
		IsPrimary:       occPrimary,
		UseMode:         effUse,
		PropertyClass:   cls,
		PropertyTier:    tier,
		RateType:        rt,
		TermMonths:      term,
		CashPurchase:    pr.DownPct == 100,
		JointWithSpouse: q.JointWithSpouse,
		Distressed:      q.Distressed,
	})
	env := kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw}
	prev := m.client().Preview(m.Lang, env)
	return env, prev
}

func (m *Model) handleMortgageModalKey(key string) (tea.Model, tea.Cmd) {
	cls, tier, rt, term, useMode := m.mortgageConfig()
	quote := m.client().EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed)
	if quote == nil || len(quote.Presets) == 0 {
		m.popModal("mortgage")
		return m, m.maybeResumeAutoPlay()
	}
	m.MortPresetCursor = kit.ClampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
	isLocal := m.mortSelectedCityIsLocal()

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("mortgage")
		m.MortNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.MortPresetCursor > 0 {
			m.MortPresetCursor--
			m.MortNotice = ""
		}
		return m, nil
	case "down":
		if m.MortPresetCursor+1 < len(quote.Presets) {
			m.MortPresetCursor++
			m.MortNotice = ""
		}
		return m, nil
	case "o":
		m.cycleMortCity(1)
		return m, nil
	case "c":
		m.cycleMortClass()
		return m, nil
	case "g", "right":
		m.cycleMortTier(1)
		return m, nil
	case "left":
		m.cycleMortTier(-1)
		return m, nil
	case "v":
		if m.MortRateType == sim.RateTypeVariable {
			m.MortRateType = sim.RateTypeFixed
		} else {
			m.MortRateType = sim.RateTypeVariable
		}
		m.MortNotice = ""
		return m, nil
	case "l":
		switch m.MortTermMonths {
		case 180:
			m.MortTermMonths = 240
		case 240:
			m.MortTermMonths = 360
		default:
			m.MortTermMonths = 180
		}
		m.MortNotice = ""
		return m, nil
	case "t":
		if !sim.IsIncomeOnlyPropertyClass(cls) {
			switch useMode {
			case sim.PropUsePrimary:
				m.MortUseMode = sim.PropUseRental
			case sim.PropUseRental:
				m.MortUseMode = sim.PropUseVacation
			default:
				if isLocal {
					m.MortUseMode = sim.PropUsePrimary
				} else {
					m.MortUseMode = sim.PropUseRental
				}
			}
			m.MortIsPrimary = m.MortUseMode == sim.PropUsePrimary
			m.MortNotice = ""
		}
		return m, nil
	case "j":
		if quote.SpouseEligible {
			m.MortJointSpouse = !m.MortJointSpouse
			m.MortNotice = ""
		}
		return m, nil
	case "d":
		if quote.DistressedAllowed {
			m.MortDistressed = !m.MortDistressed
			m.MortNotice = ""
		}
		return m, nil
	case "enter":
		env, prev := m.mortgagePresetCommand(quote, m.MortPresetCursor)
		if !prev.Valid {
			m.MortNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("mortgage")
		m.MortNotice = ""
		m.queuePreview(env)
		return m, nil
	default:
		return m, nil
	}
}

// RenderMortgageModal renders the Global Residential, Vacation & Investment Property Purchase configurator.
func (m *Model) RenderMortgageModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	cls, tier, rt, term, useMode := m.mortgageConfig()
	quote := m.client().EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed)
	items := m.client().QueryItems(m.Lang)

	fm := kit.ComputeModalFrame(width, height, 90, 78)
	innerW := fm.InnerW

	title := m.tr("ui.mortgage.title")
	if quote != nil && quote.CityName != "" {
		if quote.TargetISO3 != "" {
			title = fmt.Sprintf("%s (%s · %s)", title, quote.CityName, quote.TargetISO3)
		} else {
			title = fmt.Sprintf("%s (%s)", title, quote.CityName)
		}
	}

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(title, true, innerW, &lines, &hits)

	if quote == nil || len(quote.Presets) == 0 {
		lines = append(lines,
			"",
			m.Theme.Muted.Render(FitWidth(kit.PickLang(ru, "No property quote available right now.", "Предложения по недвижимости сейчас недоступны."), innerW)),
		)
	} else {
		m.MortPresetCursor = kit.ClampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		cashTxt := m.formatMoney(items.CashLocal, items.CashCurrency)

		rateTxt := kit.PickLang(ru, "Fixed", "Фикс.")
		if rt == sim.RateTypeVariable {
			if compact {
				rateTxt = kit.PickLang(ru, "5/1 ARM", "Плав.")
			} else {
				rateTxt = kit.PickLang(ru, "5/1 ARM", "Плав. (5/1)")
			}
		}
		cityLbl := quote.CityName
		if quote.TargetISO3 != "" {
			cityMax := 18
			if compact {
				cityMax = 11
			}
			cityLbl = fmt.Sprintf("%s (%s)", TruncateTail(quote.CityName, cityMax, m.Theme.ASCII), quote.TargetISO3)
		}
		clsLbl := mortClassLabel(cls, compact, ru)
		tierLbl := mortTierLabel(cls, tier, compact, ru)

		renderPillRow := func(pills []modalActionBtn) {
			for i := range pills {
				pills[i].style = m.Theme.Badge
			}
			m.renderModalActionRow(pills, " · ", innerW, &lines, &hits)
		}

		pO := fmt.Sprintf("[O: %s]", cityLbl)
		pC := fmt.Sprintf("[C: %s]", clsLbl)
		pG := fmt.Sprintf("[G: %s]", tierLbl)
		renderPillRow([]modalActionBtn{
			{label: pO, cb: func(mod *Model) tea.Cmd { mod.cycleMortCity(1); return nil }},
			{label: pC, cb: func(mod *Model) tea.Cmd { mod.cycleMortClass(); return nil }},
			{label: pG, cb: func(mod *Model) tea.Cmd { mod.cycleMortTier(1); return nil }},
		})

		row2Pills := []modalActionBtn{
			{label: fmt.Sprintf("[V: %s]", rateTxt), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("v"); return cmd }},
			{label: fmt.Sprintf("[L: %d%s]", term/12, kit.PickLang(ru, "y", " л.")), cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("l"); return cmd }},
		}
		if quote.SpouseEligible {
			mark := kit.PickLang(ru, "off", "—")
			if m.MortJointSpouse {
				mark = "✓"
			}
			row2Pills = append(row2Pills, modalActionBtn{
				label: fmt.Sprintf("[J: %s %s]", kit.PickLang(ru, "Joint", "Совм."), mark),
				cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("j"); return cmd },
			})
		}
		if quote.DistressedAllowed {
			mark := ""
			if m.MortDistressed {
				mark = " ✓"
			}
			row2Pills = append(row2Pills, modalActionBtn{
				label: fmt.Sprintf("[D: %s%s]", kit.PickLang(ru, "Fixer -25%", "Ремонт -25%"), mark),
				cb:    func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("d"); return cmd },
			})
		}
		renderPillRow(row2Pills)

		pmiBadge := ""
		if quote.PMISpread > 0 {
			pmiBadge = fmt.Sprintf(kit.PickLang(ru, " (+%.2f%% PMI)", " (+%.2f%% страх.)"), quote.PMISpread*100)
		}
		priceLabel := kit.PickLang(ru, "Price", "Цена")
		if quote.Distressed {
			priceLabel = kit.PickLang(ru, "Fixer Price", "Цена (рем.)")
		}
		summary1 := fmt.Sprintf("%s: %s · %s: ~%s · %.2f%% %s%s (%d%s)",
			priceLabel, quote.PurchasePriceText,
			kit.PickLang(ru, "Area", "Пл."), quote.FloorAreaText,
			quote.AnnualRate*100, kit.PickLang(ru, "APR", "год."), pmiBadge,
			quote.TermMonths, kit.PickLang(ru, "m", " м."))
		rentUnitPart := ""
		if quote.EstMonthlyRentText != "" && (sim.IsIncomeOnlyPropertyClass(cls) || quote.UseMode == sim.PropUseRental || quote.UseMode == sim.PropUseVacation) {
			if quote.UnitsCount > 1 {
				rentUnitPart = fmt.Sprintf(" · %s: %s%s (%d%s)",
					kit.PickLang(ru, "Est.Rent", "Доход"), quote.EstMonthlyRentText, perMo,
					quote.UnitsCount, kit.PickLang(ru, "u", "кв."))
			} else {
				rentUnitPart = fmt.Sprintf(" · %s: %s%s",
					kit.PickLang(ru, "Est.Rent", "Доход"), quote.EstMonthlyRentText, perMo)
			}
		}
		summary2 := fmt.Sprintf("%s: %s · %s: %.0f · %s: 45%%%s",
			kit.PickLang(ru, "Your Cash", "Средства"), cashTxt,
			kit.PickLang(ru, "Credit", "Рейт."), quote.CreditScore,
			kit.PickLang(ru, "Max DTI", "Макс. ПДН"), rentUnitPart)
		lines = append(lines,
			m.Theme.Value.Render(FitWidth(TruncateTail(summary1, innerW, m.Theme.ASCII), innerW)),
			m.Theme.Muted.Render(FitWidth(TruncateTail(summary2, innerW, m.Theme.ASCII), innerW)),
		)

		if quote.IsForeignBuyer || quote.GoldenVisaREEligible {
			var regParts []string
			if compact {
				if quote.IsForeignBuyer {
					leSym := "≤"
					if m.Theme.ASCII {
						leSym = "<="
					}
					regParts = append(regParts, fmt.Sprintf(kit.PickLang(ru, "Max LTV %d%%", "Займ %s%d%%"), leSym, quote.NonResidentMaxLTVPct))
					if quote.StampDutyLocal > 0 {
						pctStr := fmt.Sprintf("%.0f", float64(quote.StampDutyBps)/100.0)
						if quote.StampDutyBps%100 != 0 {
							pctStr = fmt.Sprintf("%.1f", float64(quote.StampDutyBps)/100.0)
						}
						regParts = append(regParts, fmt.Sprintf(kit.PickLang(ru, "Duty %s%% (%s)", "Сбор %s%% (%s)"), pctStr, quote.StampDutyText))
					}
				}
				if quote.GoldenVisaREEligible && quote.GoldenVisaMinText != "" {
					regParts = append(regParts, fmt.Sprintf(kit.PickLang(ru, "Golden Visa %s+", "Зол. виза %s+"), quote.GoldenVisaMinText))
				}
			} else {
				if quote.IsForeignBuyer {
					regParts = append(regParts, m.trParams("ui.mortgage.foreign_ltv", map[string]kernel.ParamValue{
						"Pct": kernel.IntParam(int64(quote.NonResidentMaxLTVPct)),
					}))
					if quote.StampDutyLocal > 0 {
						pctStr := fmt.Sprintf("%.0f", float64(quote.StampDutyBps)/100.0)
						if quote.StampDutyBps%100 != 0 {
							pctStr = fmt.Sprintf("%.1f", float64(quote.StampDutyBps)/100.0)
						}
						regParts = append(regParts, m.trParams("ui.mortgage.stamp_duty", map[string]kernel.ParamValue{
							"Pct":    kernel.StrParam(pctStr),
							"Amount": kernel.StrParam(quote.StampDutyText),
						}))
					}
				}
				if quote.GoldenVisaREEligible && quote.GoldenVisaMinText != "" {
					regParts = append(regParts, m.trParams("ui.mortgage.golden_visa_re_badge", map[string]kernel.ParamValue{
						"Amount": kernel.StrParam(quote.GoldenVisaMinText),
					}))
				}
			}
			if len(regParts) > 0 {
				style := m.Theme.Warning
				if !quote.IsForeignBuyer || quote.GoldenVisaREEligible {
					style = m.Theme.Positive
				}
				regJoined := strings.Join(regParts, " · ")
				if compact {
					lines = append(lines, style.Render(FitWidth(TruncateTail(regJoined, innerW, m.Theme.ASCII), innerW)))
				} else {
					lines = append(lines, WrapStyledLines(regJoined, innerW, style)...)
				}
			}
		}

		if !compact {
			lines = append(lines, "")
		}
		lines = append(lines, m.Theme.Label.Render(FitWidth(kit.PickLang(ru, "Choose Financing / Down Payment:", "Выберите финансирование / взнос:"), innerW)))

		var selPrev wire.ActionPreviewDTO
		for i, pr := range quote.Presets {
			_, prev := m.mortgagePresetCommand(quote, i)
			if i == m.MortPresetCursor {
				selPrev = prev
			}
			prefix := "  "
			if i == m.MortPresetCursor {
				prefix = "> "
			}
			left := fmt.Sprintf("%s%d%% %s: %s  ·  %s: %s%s",
				prefix, pr.DownPct,
				kit.PickLang(ru, "down", "взнос"), pr.DownPaymentText,
				kit.PickLang(ru, "Monthly", "Платёж"), pr.MonthlyPaymentText, perMo)
			if pr.DownPct == 100 {
				left = fmt.Sprintf("%s100%% %s (%s)",
					prefix, kit.PickLang(ru, "Cash Purchase", "Покупка наличными"), pr.DownPaymentText)
			}
			badge := prev.BadgeText
			badgeW := ansi.StringWidth(badge)
			leftFit := FitWidth(TruncateTail(left, max(innerW-badgeW-1, 20), m.Theme.ASCII), max(innerW-badgeW-1, 20))
			var leftStyled string
			if i == m.MortPresetCursor {
				leftStyled = m.Theme.Selected.Render(leftFit)
			} else if prev.Valid {
				leftStyled = m.Theme.Value.Render(leftFit)
			} else {
				leftStyled = m.Theme.Locked.Render(leftFit)
			}
			relY := len(lines)
			lines = append(lines, FitWidth(leftStyled+" "+m.hubBadgeStyle(prev.Status).Render(badge), innerW))
			idxCopy := i
			hits = append(hits, modalHitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					mod.MortPresetCursor = idxCopy
					mod.MortNotice = ""
					return nil
				},
			})
		}

		if !compact {
			lines = append(lines, "")
		}
		switch {
		case sim.IsCommercialPropertyClass(cls):
			creNote := kit.PickLang(ru, "Commercial Leasehold / Own-Business Premises [C: Class]", "Арендаторам или под свой бизнес [C: Класс]")
			lines = append(lines, FitWidth(TruncateTail(m.Theme.Badge.Render("[C / G / V / L]  ")+m.Theme.Muted.Render(creNote), innerW, m.Theme.ASCII), innerW))
		case sim.IsMultifamilyPropertyClass(cls):
			mfNote := kit.PickLang(ru, "Multi-unit residential income building (partial occupancy)", "Доходный многоквартирный дом (частичная заполняемость)")
			lines = append(lines, FitWidth(TruncateTail(m.Theme.Badge.Render("[C / G / J / D]  ")+m.Theme.Muted.Render(mfNote), innerW, m.Theme.ASCII), innerW))
		case sim.IsLandAgriPropertyClass(cls):
			landNote := kit.PickLang(ru, "Agricultural lease & biological timber appreciation [C / G]", "Сельхозаренда и биоприрост леса [C / G]")
			lines = append(lines, FitWidth(TruncateTail(m.Theme.Badge.Render("[C / G / J]  ")+m.Theme.Muted.Render(landNote), innerW, m.Theme.ASCII), innerW))
		default:
			hasPrimary := false
			for _, pr := range items.OwnedProperties {
				if pr.IsPrimary {
					hasPrimary = true
					break
				}
			}
			starMark := "★"
			if m.Theme.ASCII {
				starMark = "*"
			}
			occLabel := m.tr("ui.mortgage.primary")
			occNote := kit.PickLang(ru, "Owner-occupied (no rent)", "Собственное жильё без аренды")
			if hasPrimary {
				occNote = fmt.Sprintf(kit.PickLang(ru, "Replaces current %s Primary", "Заменит текущее %s Основное"), starMark)
			}
			switch quote.UseMode {
			case sim.PropUseVacation:
				occLabel = m.tr("ui.mortgage.vacation")
				occNote = kit.PickLang(ru, "Private stress relief / 75% trip discount", "Отдых, -стресс, скидка 75% на отпуск")
			case sim.PropUseRental:
				occLabel = m.tr("ui.mortgage.rental")
				occNote = kit.PickLang(ru, "Agency-managed rental yield", "Доход от долгосрочной аренды")
			}
			occBtn := fmt.Sprintf("[T: %s]", occLabel)
			occRelY := len(lines)
			occLine := m.Theme.Badge.Render(occBtn) + "  " + m.Theme.Muted.Render(occNote)
			lines = append(lines, FitWidth(TruncateTail(occLine, innerW, m.Theme.ASCII), innerW))
			hits = append(hits, modalHitSpec{
				relX: 0, relY: occRelY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					_, cmd := mod.handleMortgageModalKey("t")
					return cmd
				},
			})
		}

		dtiTip := WrapStyledLines(m.tr("ui.tip.dti"), innerW, m.Theme.Muted)
		if compact && len(dtiTip) > 1 {
			dtiTip = []string{m.Theme.Muted.Render(FitWidth(TruncateTail(m.tr("ui.tip.dti"), innerW, m.Theme.ASCII), innerW))}
		}
		lines = append(lines, dtiTip...)
		lines = append(lines, m.Theme.RuleLine(innerW))

		notice := m.MortNotice
		if notice == "" && !selPrev.Valid {
			notice = selPrev.ErrorText
		}
		if notice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(TruncateTail(notice, innerW, m.Theme.ASCII), innerW)))
		} else {
			lines = append(lines, m.Theme.Positive.Render(FitWidth(TruncateTail(
				kit.PickLang(ru, "Underwriting passed — ready for Action Preview.", "Проверка пройдена — можно открыть предпросмотр."), innerW, m.Theme.ASCII), innerW)))
		}

		confirmBtn := m.tr("ui.mortgage.preview_btn")
		cancelBtn := kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		confirmStyle := m.Theme.Positive
		if !selPrev.Valid {
			confirmStyle = m.Theme.Locked
		}
		m.renderModalActionRowWithRight(
			[]modalActionBtn{{label: confirmBtn, style: confirmStyle, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("enter"); return cmd }}},
			" ",
			modalActionBtn{label: cancelBtn, style: m.Theme.Muted, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("esc"); return cmd }},
			innerW, &lines, &hits,
		)
	}

	return m.placeModalFrame(lines, fm, width, height, false, hits)
}

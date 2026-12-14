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
	"worldline/internal/sim/wire"
)

func (m *Model) mortgageConfig() (propClass, propTier, rateType string, termMonths int, useMode string) {
	propClass = modern.NormalizePropertyClass(m.MortPropClass)
	propTier = m.MortPropTier
	switch {
	case modern.IsCommercialPropertyClass(propClass):
		if !containsStr(modern.AllCommercialGrades(), propTier) {
			propTier = modern.CommGradeSmall
		}
	case modern.IsMultifamilyPropertyClass(propClass):
		if !containsStr(modern.AllMultifamilyGrades(), propTier) {
			propTier = modern.MFGrade4Plex
		}
	case modern.IsLandAgriPropertyClass(propClass):
		if !containsStr(modern.AllLandAgriGrades(), propTier) {
			propTier = modern.LandGradeSmallPlot
		}
	default:
		if !containsStr(modern.AllResidentialPurchaseTiers(), propTier) {
			propTier = modern.Tier1BR
		}
	}
	rateType = m.MortRateType
	if rateType != modern.RateTypeVariable {
		rateType = modern.RateTypeFixed
	}
	termMonths = m.MortTermMonths
	if termMonths != 180 && termMonths != 240 && termMonths != 360 {
		termMonths = 240
	}
	switch {
	case modern.IsCommercialPropertyClass(propClass):
		useMode = modern.PropUseCommercialRent
	case modern.IsIncomeOnlyPropertyClass(propClass):
		useMode = modern.PropUseRental
	case m.MortUseMode == modern.PropUsePrimary || m.MortUseMode == modern.PropUseRental || m.MortUseMode == modern.PropUseVacation:
		useMode = m.MortUseMode
	case m.MortIsPrimary:
		useMode = modern.PropUsePrimary
	default:
		useMode = modern.PropUseRental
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
	case modern.PropClassMultifamily:
		if compact {
			return pickLang(ru, "Multifamily", "Мн.дом")
		}
		return pickLang(ru, "Multifamily", "Многокв. дом")
	case modern.PropClassLandAgri:
		if compact {
			return pickLang(ru, "Land/Timber", "Земля")
		}
		return pickLang(ru, "Land / Agri / Timber", "Земля и лес")
	case modern.PropClassRetail:
		if compact {
			return pickLang(ru, "Retail CRE", "Торг.")
		}
		return pickLang(ru, "Commercial Retail", "Торговая площадь")
	case modern.PropClassOffice:
		if compact {
			return pickLang(ru, "Office CRE", "Офис")
		}
		return pickLang(ru, "Commercial Office", "Офисная недв.")
	case modern.PropClassWarehouse:
		if compact {
			return pickLang(ru, "Warehouse CRE", "Склад")
		}
		return pickLang(ru, "Warehouse / Logistics", "Склад / Логистика")
	default:
		if compact {
			return pickLang(ru, "Residential", "Жильё")
		}
		return pickLang(ru, "Residential Home", "Жилая недвижимость")
	}
}

func mortTierLabel(cls, tier string, compact, ru bool) string {
	switch {
	case modern.IsCommercialPropertyClass(cls):
		switch tier {
		case modern.CommGradePrime:
			return pickLang(ru, "Class A Prime", "Класс A (Премиум)")
		case modern.CommGradeMid:
			return pickLang(ru, "Mid-Tier Space", "Средний формат")
		default:
			return pickLang(ru, "Small Starter", "Малый формат")
		}
	case modern.IsMultifamilyPropertyClass(cls):
		switch tier {
		case modern.MFGrade40Unit:
			return pickLang(ru, "40-Unit Block", "40-кв. комплекс")
		case modern.MFGrade12Unit:
			return pickLang(ru, "12-Unit Bldg", "12-кв. дом")
		default:
			return pickLang(ru, "4-Plex (4u)", "4-кв. дом")
		}
	case modern.IsLandAgriPropertyClass(cls):
		switch tier {
		case modern.LandGradeCropland:
			if compact {
				return pickLang(ru, "Crop 40 ha", "Пашня 40 га")
			}
			return pickLang(ru, "Cropland (40 ha)", "Пашня (40 га)")
		case modern.LandGradeTimberland:
			if compact {
				return pickLang(ru, "Timber 150 ha", "Лес 150 га")
			}
			return pickLang(ru, "Timberland (150 ha)", "Лес (150 га)")
		default:
			if compact {
				return pickLang(ru, "Plot 5 ha", "Участок 5 га")
			}
			return pickLang(ru, "Small Plot (5 ha)", "Участок (5 га)")
		}
	}
	switch tier {
	case modern.TierStudio:
		return pickLang(ru, "Studio", "Студия")
	case modern.TierFamily:
		return pickLang(ru, "Family (2-3BR)", "Сем. (2-3 к.)")
	case modern.TierSuburban:
		return pickLang(ru, "Suburban House", "Загор. дом")
	case modern.TierPenthouse:
		return pickLang(ru, "Penthouse", "Пентхаус")
	case modern.TierLuxuryVilla:
		return pickLang(ru, "Luxury Villa", "Вилла / поместье")
	case modern.TierPrivateIsland:
		if compact {
			return pickLang(ru, "Priv. Island", "Част. остров")
		}
		return pickLang(ru, "Private Island", "Частный остров")
	default:
		if compact {
			return pickLang(ru, "1BR Apt", "1-к. кв.")
		}
		return pickLang(ru, "1BR Apartment", "1-комн. кв.")
	}
}

func (m *Model) cycleMortClass() {
	order := modern.AllPropertyClasses()
	cur := modern.NormalizePropertyClass(m.MortPropClass)
	next := order[0]
	for i, c := range order {
		if c == cur {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.MortPropClass = next
	switch {
	case modern.IsCommercialPropertyClass(next):
		m.MortPropTier = modern.CommGradeSmall
		m.MortUseMode = modern.PropUseCommercialRent
		m.MortIsPrimary = false
		m.MortDistressed = false
	case modern.IsMultifamilyPropertyClass(next):
		m.MortPropTier = modern.MFGrade4Plex
		m.MortUseMode = modern.PropUseRental
		m.MortIsPrimary = false
	case modern.IsLandAgriPropertyClass(next):
		m.MortPropTier = modern.LandGradeSmallPlot
		m.MortUseMode = modern.PropUseRental
		m.MortIsPrimary = false
		m.MortDistressed = false
	default:
		m.MortPropTier = modern.Tier1BR
		if m.mortSelectedCityIsLocal() {
			m.MortUseMode = modern.PropUsePrimary
			m.MortIsPrimary = true
		} else {
			m.MortUseMode = modern.PropUseVacation
			m.MortIsPrimary = false
		}
	}
	m.MortNotice = ""
}

func (m *Model) cycleMortTier(delta int) {
	cls := modern.NormalizePropertyClass(m.MortPropClass)
	var opts []string
	switch {
	case modern.IsCommercialPropertyClass(cls):
		opts = modern.AllCommercialGrades()
	case modern.IsMultifamilyPropertyClass(cls):
		opts = modern.AllMultifamilyGrades()
	case modern.IsLandAgriPropertyClass(cls):
		opts = modern.AllLandAgriGrades()
	default:
		opts = modern.AllResidentialPurchaseTiers()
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
	if m.MortPropTier == modern.TierPrivateIsland || m.MortPropTier == modern.MFGrade40Unit {
		m.MortDistressed = false
	}
	m.MortNotice = ""
}

func (m *Model) mortSelectedCityIsLocal() bool {
	if m.Engine == nil {
		return true
	}
	cities := m.Engine.QueryRealEstateCities(m.Lang)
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
	if m.Engine == nil {
		return
	}
	cities := m.Engine.QueryRealEstateCities(m.Lang)
	if len(cities) == 0 {
		return
	}
	cur := clampInt(m.MortCityCursor, 0, len(cities)-1)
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
	if !opt.IsLocal && !modern.IsIncomeOnlyPropertyClass(modern.NormalizePropertyClass(m.MortPropClass)) && m.MortUseMode == modern.PropUsePrimary {
		m.MortUseMode = modern.PropUseVacation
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
	m.ShowMortgageModal = true
	m.MortPresetCursor = 0
	m.MortPropClass = modern.PropClassResidential
	m.MortPropTier = modern.Tier1BR
	m.MortRateType = modern.RateTypeFixed
	m.MortTermMonths = 240
	m.MortJointSpouse = false
	m.MortDistressed = false
	m.MortNotice = ""
	m.MortCityCursor = 0
	m.MortCityID = cityID
	m.MortCityDefID = cityDefID

	isLocal := true
	if m.Engine != nil {
		cities := m.Engine.QueryRealEstateCities(m.Lang)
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
		for _, pr := range m.Engine.QueryItems(m.Lang).OwnedProperties {
			if pr.IsPrimary {
				hasPrimary = true
				break
			}
		}
		switch initUseMode {
		case modern.PropUsePrimary, modern.PropUseRental, modern.PropUseVacation:
			m.MortUseMode = initUseMode
		default:
			if !isLocal {
				m.MortUseMode = modern.PropUseVacation
			} else if hasPrimary {
				m.MortUseMode = modern.PropUseRental
			} else {
				m.MortUseMode = modern.PropUsePrimary
			}
		}
		if !isLocal && m.MortUseMode == modern.PropUsePrimary {
			m.MortUseMode = modern.PropUseVacation
		}
		m.MortIsPrimary = m.MortUseMode == modern.PropUsePrimary

		cls, tier, rt, term, useMode := m.mortgageConfig()
		if q := m.Engine.EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			for i, p := range q.Presets {
				if p.Preview.Valid {
					m.MortPresetCursor = i
					break
				}
			}
		}
	} else {
		m.MortUseMode = modern.PropUsePrimary
		m.MortIsPrimary = true
	}
}

func (m *Model) mortgagePresetCommand(q *sim.HomeMortgageQuoteView, presetIdx int) (kernel.CommandEnvelope, wire.ActionPreviewDTO) {
	if q == nil || len(q.Presets) == 0 || m.Engine == nil {
		return kernel.CommandEnvelope{}, wire.ActionPreviewDTO{}
	}
	idx := clampInt(presetIdx, 0, len(q.Presets)-1)
	pr := q.Presets[idx]
	cls, tier, rt, term, _ := m.mortgageConfig()
	effUse := q.UseMode
	occPrimary := effUse == modern.PropUsePrimary && !modern.IsIncomeOnlyPropertyClass(cls)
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
	prev := m.Engine.Preview(m.Lang, env)
	return env, prev
}

func (m *Model) handleMortgageModalKey(key string) (tea.Model, tea.Cmd) {
	cls, tier, rt, term, useMode := m.mortgageConfig()
	quote := m.Engine.EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed)
	if quote == nil || len(quote.Presets) == 0 {
		m.ShowMortgageModal = false
		return m, m.maybeResumeAutoPlay()
	}
	m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
	isLocal := m.mortSelectedCityIsLocal()

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowMortgageModal = false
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
		if m.MortRateType == modern.RateTypeVariable {
			m.MortRateType = modern.RateTypeFixed
		} else {
			m.MortRateType = modern.RateTypeVariable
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
		if !modern.IsIncomeOnlyPropertyClass(cls) {
			switch useMode {
			case modern.PropUsePrimary:
				m.MortUseMode = modern.PropUseRental
			case modern.PropUseRental:
				m.MortUseMode = modern.PropUseVacation
			default:
				if isLocal {
					m.MortUseMode = modern.PropUsePrimary
				} else {
					m.MortUseMode = modern.PropUseRental
				}
			}
			m.MortIsPrimary = m.MortUseMode == modern.PropUsePrimary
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
		m.ShowMortgageModal = false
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
	quote := m.Engine.EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed)
	items := m.Engine.QueryItems(m.Lang)

	boxW := minInt(width-4, 90)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.mortgage.title")
	if quote != nil && quote.CityName != "" {
		if quote.TargetISO3 != "" {
			title = fmt.Sprintf("%s (%s · %s)", title, quote.CityName, quote.TargetISO3)
		} else {
			title = fmt.Sprintf("%s (%s)", title, quote.CityName)
		}
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	minW := ansi.StringWidth(minBtn)
	titleFit := TruncateTail(title, maxInt(innerW-minW-2, 16), m.Theme.ASCII)
	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(titleFit), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	if quote == nil || len(quote.Presets) == 0 {
		lines = append(lines,
			"",
			m.Theme.Muted.Render(FitWidth(pickLang(ru, "No property quote available right now.", "Предложения по недвижимости сейчас недоступны."), innerW)),
		)
	} else {
		m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
		perMo := pickLang(ru, "/mo", "/мес.")
		cashTxt := m.formatMoney(items.CashLocal, items.CashCurrency)

		rateTxt := pickLang(ru, "Fixed", "Фикс.")
		if rt == modern.RateTypeVariable {
			if compact {
				rateTxt = pickLang(ru, "5/1 ARM", "Плав.")
			} else {
				rateTxt = pickLang(ru, "5/1 ARM", "Плав. (5/1)")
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

		cfgSep := " · "
		sepW := ansi.StringWidth(cfgSep)
		type pillItem struct {
			txt string
			cb  func(*Model) tea.Cmd
		}
		renderPillRow := func(pills []pillItem) {
			relY := len(lines)
			rawParts := make([]string, len(pills))
			for i, p := range pills {
				rawParts[i] = p.txt
			}
			rowTxt := strings.Join(rawParts, cfgSep)
			lines = append(lines, m.Theme.Badge.Render(FitWidth(rowTxt, innerW)))
			cx := 0
			for _, p := range pills {
				pw := ansi.StringWidth(p.txt)
				if cx < innerW && pw > 0 {
					cb := p.cb
					hits = append(hits, hitSpec{
						relX: cx, relY: relY, w: minInt(pw, innerW-cx),
						cb: cb,
					})
				}
				cx += pw + sepW
			}
		}

		pO := fmt.Sprintf("[O: %s]", cityLbl)
		pC := fmt.Sprintf("[C: %s]", clsLbl)
		pG := fmt.Sprintf("[G: %s]", tierLbl)
		renderPillRow([]pillItem{
			{pO, func(mod *Model) tea.Cmd { mod.cycleMortCity(1); return nil }},
			{pC, func(mod *Model) tea.Cmd { mod.cycleMortClass(); return nil }},
			{pG, func(mod *Model) tea.Cmd { mod.cycleMortTier(1); return nil }},
		})

		row2Pills := []pillItem{
			{fmt.Sprintf("[V: %s]", rateTxt), func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("v"); return cmd }},
			{fmt.Sprintf("[L: %d%s]", term/12, pickLang(ru, "y", " л.")), func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("l"); return cmd }},
		}
		if quote.SpouseEligible {
			mark := pickLang(ru, "off", "—")
			if m.MortJointSpouse {
				mark = "✓"
			}
			row2Pills = append(row2Pills, pillItem{
				fmt.Sprintf("[J: %s %s]", pickLang(ru, "Joint", "Совм."), mark),
				func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("j"); return cmd },
			})
		}
		if quote.DistressedAllowed {
			mark := ""
			if m.MortDistressed {
				mark = " ✓"
			}
			row2Pills = append(row2Pills, pillItem{
				fmt.Sprintf("[D: %s%s]", pickLang(ru, "Fixer -25%", "Ремонт -25%"), mark),
				func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("d"); return cmd },
			})
		}
		renderPillRow(row2Pills)

		pmiBadge := ""
		if quote.PMISpread > 0 {
			pmiBadge = fmt.Sprintf(pickLang(ru, " (+%.2f%% PMI)", " (+%.2f%% страх.)"), quote.PMISpread*100)
		}
		priceLabel := pickLang(ru, "Price", "Цена")
		if quote.Distressed {
			priceLabel = pickLang(ru, "Fixer Price", "Цена (рем.)")
		}
		summary1 := fmt.Sprintf("%s: %s · %s: ~%s · %.2f%% %s%s (%d%s)",
			priceLabel, quote.PurchasePriceText,
			pickLang(ru, "Area", "Пл."), quote.FloorAreaText,
			quote.AnnualRate*100, pickLang(ru, "APR", "год."), pmiBadge,
			quote.TermMonths, pickLang(ru, "m", " м."))
		rentUnitPart := ""
		if quote.EstMonthlyRentText != "" && (modern.IsIncomeOnlyPropertyClass(cls) || quote.UseMode == modern.PropUseRental || quote.UseMode == modern.PropUseVacation) {
			if quote.UnitsCount > 1 {
				rentUnitPart = fmt.Sprintf(" · %s: %s%s (%d%s)",
					pickLang(ru, "Est.Rent", "Доход"), quote.EstMonthlyRentText, perMo,
					quote.UnitsCount, pickLang(ru, "u", "кв."))
			} else {
				rentUnitPart = fmt.Sprintf(" · %s: %s%s",
					pickLang(ru, "Est.Rent", "Доход"), quote.EstMonthlyRentText, perMo)
			}
		}
		summary2 := fmt.Sprintf("%s: %s · %s: %.0f · %s: 45%%%s",
			pickLang(ru, "Your Cash", "Средства"), cashTxt,
			pickLang(ru, "Credit", "Рейт."), quote.CreditScore,
			pickLang(ru, "Max DTI", "Макс. ПДН"), rentUnitPart)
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
					regParts = append(regParts, fmt.Sprintf(pickLang(ru, "Max LTV %d%%", "Займ %s%d%%"), leSym, quote.NonResidentMaxLTVPct))
					if quote.StampDutyLocal > 0 {
						pctStr := fmt.Sprintf("%.0f", float64(quote.StampDutyBps)/100.0)
						if quote.StampDutyBps%100 != 0 {
							pctStr = fmt.Sprintf("%.1f", float64(quote.StampDutyBps)/100.0)
						}
						regParts = append(regParts, fmt.Sprintf(pickLang(ru, "Duty %s%% (%s)", "Сбор %s%% (%s)"), pctStr, quote.StampDutyText))
					}
				}
				if quote.GoldenVisaREEligible && quote.GoldenVisaMinText != "" {
					regParts = append(regParts, fmt.Sprintf(pickLang(ru, "Golden Visa %s+", "Зол. виза %s+"), quote.GoldenVisaMinText))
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
		lines = append(lines, m.Theme.Label.Render(FitWidth(pickLang(ru, "Choose Financing / Down Payment:", "Выберите финансирование / взнос:"), innerW)))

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
				pickLang(ru, "down", "взнос"), pr.DownPaymentText,
				pickLang(ru, "Monthly", "Платёж"), pr.MonthlyPaymentText, perMo)
			if pr.DownPct == 100 {
				left = fmt.Sprintf("%s100%% %s (%s)",
					prefix, pickLang(ru, "Cash Purchase", "Покупка наличными"), pr.DownPaymentText)
			}
			badge := prev.BadgeText
			badgeW := ansi.StringWidth(badge)
			leftFit := FitWidth(TruncateTail(left, maxInt(innerW-badgeW-1, 20), m.Theme.ASCII), maxInt(innerW-badgeW-1, 20))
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
			hits = append(hits, hitSpec{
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
		case modern.IsCommercialPropertyClass(cls):
			creNote := pickLang(ru, "Commercial Leasehold / Own-Business Premises [C: Class]", "Арендаторам или под свой бизнес [C: Класс]")
			lines = append(lines, FitWidth(TruncateTail(m.Theme.Badge.Render("[C / G / V / L]  ")+m.Theme.Muted.Render(creNote), innerW, m.Theme.ASCII), innerW))
		case modern.IsMultifamilyPropertyClass(cls):
			mfNote := pickLang(ru, "Multi-unit residential income building (partial occupancy)", "Доходный многоквартирный дом (частичная заполняемость)")
			lines = append(lines, FitWidth(TruncateTail(m.Theme.Badge.Render("[C / G / J / D]  ")+m.Theme.Muted.Render(mfNote), innerW, m.Theme.ASCII), innerW))
		case modern.IsLandAgriPropertyClass(cls):
			landNote := pickLang(ru, "Agricultural lease & biological timber appreciation [C / G]", "Сельхозаренда и биоприрост леса [C / G]")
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
			occNote := pickLang(ru, "Owner-occupied (no rent)", "Собственное жильё без аренды")
			if hasPrimary {
				occNote = fmt.Sprintf(pickLang(ru, "Replaces current %s Primary", "Заменит текущее %s Основное"), starMark)
			}
			switch quote.UseMode {
			case modern.PropUseVacation:
				occLabel = m.tr("ui.mortgage.vacation")
				occNote = pickLang(ru, "Private stress relief / 75% trip discount", "Отдых, -стресс, скидка 75% на отпуск")
			case modern.PropUseRental:
				occLabel = m.tr("ui.mortgage.rental")
				occNote = pickLang(ru, "Agency-managed rental yield", "Доход от долгосрочной аренды")
			}
			occBtn := fmt.Sprintf("[T: %s]", occLabel)
			occRelY := len(lines)
			occLine := m.Theme.Badge.Render(occBtn) + "  " + m.Theme.Muted.Render(occNote)
			lines = append(lines, FitWidth(TruncateTail(occLine, innerW, m.Theme.ASCII), innerW))
			hits = append(hits, hitSpec{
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
				pickLang(ru, "Underwriting passed — ready for Action Preview.", "Проверка пройдена — можно открыть предпросмотр."), innerW, m.Theme.ASCII), innerW)))
		}

		confirmBtn := m.tr("ui.mortgage.preview_btn")
		cancelBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		confirmStyle := m.Theme.Positive
		if !selPrev.Valid {
			confirmStyle = m.Theme.Locked
		}
		btnRelY := len(lines)
		lines = append(lines, m.Theme.JoinLeftRight(confirmStyle.Render(confirmBtn), m.Theme.Muted.Render(cancelBtn), innerW))
		cw := ansi.StringWidth(confirmBtn)
		hits = append(hits, hitSpec{
			relX: 0, relY: btnRelY, w: cw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMortgageModalKey("enter")
				return cmd
			},
		})
		xw := ansi.StringWidth(cancelBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-xw, 0), relY: btnRelY, w: xw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMortgageModalKey("esc")
				return cmd
			},
		})
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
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

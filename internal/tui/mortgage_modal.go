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

func (m *Model) mortgageConfig() (propClass, propTier, rateType string, termMonths int) {
	propClass = modern.NormalizePropertyClass(m.MortPropClass)
	isCRE := modern.IsCommercialPropertyClass(propClass)
	propTier = m.MortPropTier
	if propTier == "" {
		if isCRE {
			propTier = modern.CommGradeSmall
		} else {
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
	return propClass, propTier, rateType, termMonths
}

func mortClassLabel(cls string, ru bool) string {
	switch cls {
	case modern.PropClassRetail:
		return pickLang(ru, "Commercial Retail", "Торговая площадь")
	case modern.PropClassOffice:
		return pickLang(ru, "Commercial Office", "Офисная недв.")
	case modern.PropClassWarehouse:
		return pickLang(ru, "Warehouse / Logistics", "Склад / Логистика")
	default:
		return pickLang(ru, "Residential Home", "Жилая недвижимость")
	}
}

func mortTierLabel(cls, tier string, ru bool) string {
	if modern.IsCommercialPropertyClass(cls) {
		switch tier {
		case modern.CommGradePrime:
			return pickLang(ru, "Class A Prime", "Класс A (Премиум)")
		case modern.CommGradeMid:
			return pickLang(ru, "Mid-Tier Space", "Средний формат")
		default:
			return pickLang(ru, "Small Starter", "Малый формат")
		}
	}
	switch tier {
	case modern.TierStudio:
		return pickLang(ru, "Studio", "Студия")
	case modern.TierFamily:
		return pickLang(ru, "Family (2-3BR)", "Семейная (2-3 к.)")
	case modern.TierSuburban:
		return pickLang(ru, "Suburban House", "Загородный дом")
	case modern.TierPenthouse:
		return pickLang(ru, "Penthouse", "Пентхаус")
	default:
		return pickLang(ru, "1BR Apartment", "1-комн. квартира")
	}
}

func (m *Model) cycleMortClass() {
	order := []string{modern.PropClassResidential, modern.PropClassRetail, modern.PropClassOffice, modern.PropClassWarehouse}
	cur := modern.NormalizePropertyClass(m.MortPropClass)
	next := order[0]
	for i, c := range order {
		if c == cur {
			next = order[(i+1)%len(order)]
			break
		}
	}
	m.MortPropClass = next
	if modern.IsCommercialPropertyClass(next) {
		m.MortPropTier = modern.CommGradeSmall
		m.MortIsPrimary = false
	} else {
		m.MortPropTier = modern.Tier1BR
	}
	m.MortNotice = ""
}

func (m *Model) cycleMortTier(delta int) {
	cls := modern.NormalizePropertyClass(m.MortPropClass)
	opts := modern.AllResidentialTiers()
	if modern.IsCommercialPropertyClass(cls) {
		opts = modern.AllCommercialGrades()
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
	m.MortNotice = ""
}

// OpenMortgageModal opens the on-demand Residential & Commercial Property Purchase & Mortgage configurator modal.
func (m *Model) OpenMortgageModal() {
	m.pauseForModal()
	m.ShowMortgageModal = true
	m.MortPresetCursor = 0
	m.MortIsPrimary = true
	m.MortPropClass = modern.PropClassResidential
	m.MortPropTier = modern.Tier1BR
	m.MortRateType = modern.RateTypeFixed
	m.MortTermMonths = 240
	m.MortNotice = ""
	if m.Engine != nil {
		cls, tier, rt, term := m.mortgageConfig()
		if q := m.Engine.EstimatePropertyQuote(m.Lang, cls, tier, rt, term, m.MortIsPrimary); q != nil {
			m.MortIsPrimary = q.DefaultIsPrimary
			for i, p := range q.Presets {
				if p.Preview.Valid {
					m.MortPresetCursor = i
					break
				}
			}
		}
	}
}

func (m *Model) mortgagePresetCommand(q *sim.HomeMortgageQuoteView, presetIdx int, isPrimary bool) (kernel.CommandEnvelope, wire.ActionPreviewDTO) {
	if q == nil || len(q.Presets) == 0 || m.Engine == nil {
		return kernel.CommandEnvelope{}, wire.ActionPreviewDTO{}
	}
	idx := clampInt(presetIdx, 0, len(q.Presets)-1)
	pr := q.Presets[idx]
	cls, tier, rt, term := m.mortgageConfig()
	occPrimary := isPrimary && !modern.IsCommercialPropertyClass(cls)
	raw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        q.CityID,
		PurchasePrice: q.PurchasePriceLocal,
		DownPayment:   pr.DownPaymentLocal,
		IsPrimary:     occPrimary,
		PropertyClass: cls,
		PropertyTier:  tier,
		RateType:      rt,
		TermMonths:    term,
		CashPurchase:  pr.DownPct == 100,
	})
	env := kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw}
	prev := m.Engine.Preview(m.Lang, env)
	return env, prev
}

func (m *Model) handleMortgageModalKey(key string) (tea.Model, tea.Cmd) {
	cls, tier, rt, term := m.mortgageConfig()
	quote := m.Engine.EstimatePropertyQuote(m.Lang, cls, tier, rt, term, m.MortIsPrimary)
	if quote == nil || len(quote.Presets) == 0 {
		m.ShowMortgageModal = false
		return m, m.maybeResumeAutoPlay()
	}
	m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)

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
		if !modern.IsCommercialPropertyClass(cls) {
			m.MortIsPrimary = !m.MortIsPrimary
			m.MortNotice = ""
		}
		return m, nil
	case "enter":
		env, prev := m.mortgagePresetCommand(quote, m.MortPresetCursor, m.MortIsPrimary)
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

// RenderMortgageModal renders the on-demand residential & CRE property configurator.
func (m *Model) RenderMortgageModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	cls, tier, rt, term := m.mortgageConfig()
	quote := m.Engine.EstimatePropertyQuote(m.Lang, cls, tier, rt, term, m.MortIsPrimary)
	items := m.Engine.QueryItems(m.Lang)

	boxW := minInt(width-4, 88)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.mortgage.title")
	if quote != nil && quote.CityName != "" {
		title = fmt.Sprintf("%s (%s)", title, quote.CityName)
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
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
			m.Theme.Muted.Render(FitWidth(pickLang(ru, "No residential home quote available right now.", "Предложения по ипотеке сейчас недоступны."), innerW)),
		)
	} else {
		m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
		perMo := pickLang(ru, "/mo", "/мес.")
		cashTxt := m.formatMoney(items.CashLocal, items.CashCurrency)

		rateTxt := pickLang(ru, "Fixed", "Фикс.")
		if rt == modern.RateTypeVariable {
			rateTxt = pickLang(ru, "5/1 ARM Variable", "Плавающая (5/1 ARM)")
		}
		clsLbl := mortClassLabel(cls, ru)
		if compact && ru && cls == modern.PropClassResidential {
			clsLbl = "Жильё"
		}
		pC := fmt.Sprintf("[C: %s]", clsLbl)
		pG := fmt.Sprintf("[G: %s]", mortTierLabel(cls, tier, ru))
		pV := fmt.Sprintf("[V: %s]", rateTxt)
		pL := fmt.Sprintf("[L: %d%s]", term/12, pickLang(ru, "y", " л."))
		cfgSep := " · "
		cfgLine := pC + cfgSep + pG + cfgSep + pV + cfgSep + pL
		cfgRelY := len(lines)
		lines = append(lines, m.Theme.Badge.Render(FitWidth(cfgLine, innerW)))
		sepW := ansi.StringWidth(cfgSep)
		cx := 0
		wC := ansi.StringWidth(pC)
		wG := ansi.StringWidth(pG)
		wV := ansi.StringWidth(pV)
		wL := ansi.StringWidth(pL)
		addCfgHit := func(w int, cb func(*Model) tea.Cmd) {
			if cx < innerW && w > 0 {
				hits = append(hits, hitSpec{
					relX: cx, relY: cfgRelY, w: minInt(w, innerW-cx),
					cb: cb,
				})
			}
			cx += w + sepW
		}
		addCfgHit(wC, func(mod *Model) tea.Cmd { mod.cycleMortClass(); return nil })
		addCfgHit(wG, func(mod *Model) tea.Cmd { mod.cycleMortTier(1); return nil })
		addCfgHit(wV, func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("v"); return cmd })
		addCfgHit(wL, func(mod *Model) tea.Cmd { _, cmd := mod.handleMortgageModalKey("l"); return cmd })

		pmiBadge := ""
		if quote.PMISpread > 0 {
			pmiBadge = fmt.Sprintf(" (+%.2f%% PMI)", quote.PMISpread*100)
		}
		summary1 := fmt.Sprintf("%s: %s · %s: ~%s · %.2f%% %s%s (%d%s)",
			pickLang(ru, "Market Price", "Рыночная цена"), quote.PurchasePriceText,
			pickLang(ru, "Area", "Площадь"), quote.FloorAreaText,
			quote.AnnualRate*100, pickLang(ru, "APR", "год."), pmiBadge,
			quote.TermMonths, pickLang(ru, "m", " м."))
		summary2 := fmt.Sprintf("%s: %s · %s: %.0f · %s: 45%%",
			pickLang(ru, "Your Cash", "Ваши средства"), cashTxt,
			pickLang(ru, "Credit", "Рейтинг"), quote.CreditScore,
			pickLang(ru, "Max DTI", "Макс. DTI"))
		lines = append(lines,
			m.Theme.Value.Render(FitWidth(summary1, innerW)),
			m.Theme.Muted.Render(FitWidth(summary2, innerW)),
		)
		if !compact {
			lines = append(lines, "")
		}
		lines = append(lines, m.Theme.Label.Render(FitWidth(pickLang(ru, "Choose Financing / Down Payment:", "Выберите финансирование / взнос:"), innerW)))

		var selPrev wire.ActionPreviewDTO
		for i, pr := range quote.Presets {
			_, prev := m.mortgagePresetCommand(quote, i, m.MortIsPrimary)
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
			leftFit := FitWidth(left, maxInt(innerW-badgeW-1, 20))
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
		if modern.IsCommercialPropertyClass(cls) {
			creNote := pickLang(ru, "Commercial Leasehold / Own-Business Premises [C: Class]", "Арендаторам или под свой бизнес [C: Класс]")
			lines = append(lines, FitWidth(m.Theme.Badge.Render("[C / G / V / L]  ")+m.Theme.Muted.Render(creNote), innerW))
		} else {
			occLabel := m.tr("ui.mortgage.primary")
			occNote := pickLang(ru, "Owner-occupied (no rent; property tax & insurance)", "Собственное жильё без аренды")
			if !quote.DefaultIsPrimary && m.MortIsPrimary {
				occNote = pickLang(ru, "Replaces current ★ Primary (prior home -> Rental)", "Заменит текущее ★ Основное (прошлое -> Аренда)")
			}
			if !m.MortIsPrimary {
				occLabel = m.tr("ui.mortgage.rental")
				occNote = pickLang(ru, "Generates agency-managed rental yield", "Приносит доход от сдачи через агентство")
			}
			occBtn := fmt.Sprintf("[T: %s]", occLabel)
			occRelY := len(lines)
			lines = append(lines, FitWidth(m.Theme.Badge.Render(occBtn)+"  "+m.Theme.Muted.Render(occNote), innerW))
			hits = append(hits, hitSpec{
				relX: 0, relY: occRelY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					mod.MortIsPrimary = !mod.MortIsPrimary
					mod.MortNotice = ""
					return nil
				},
			})
		}

		dtiTip := WrapStyledLines(m.tr("ui.tip.dti"), innerW, m.Theme.Muted)
		if compact && len(dtiTip) > 2 {
			dtiTip = []string{m.Theme.Muted.Render(FitWidth(TruncateTail(m.tr("ui.tip.dti"), innerW, m.Theme.ASCII), innerW))}
		}
		lines = append(lines, dtiTip...)
		lines = append(lines, m.Theme.RuleLine(innerW))

		notice := m.MortNotice
		if notice == "" && !selPrev.Valid {
			notice = selPrev.ErrorText
		}
		if notice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(notice, innerW)))
		} else {
			lines = append(lines, m.Theme.Positive.Render(FitWidth(
				pickLang(ru, "Underwriting passed — ready for Action Preview.", "Проверка пройдена — можно открыть предпросмотр."), innerW)))
		}

		confirmBtn := m.tr("ui.mortgage.preview_btn")
		cancelBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		confirmStyle := m.Theme.Positive
		if !selPrev.Valid {
			confirmStyle = m.Theme.Locked
		}
		btnRelY := len(lines)
		lines = append(lines, joinLeftRight(confirmStyle.Render(confirmBtn), m.Theme.Muted.Render(cancelBtn), innerW))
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

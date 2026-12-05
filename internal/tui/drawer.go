package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// InspectKind discriminates typed targets rendered by the cross-tab [i] Inspect Drawer.
type InspectKind int

const (
	InspectStats InspectKind = iota
	InspectOpportunity
	InspectEquity
	InspectCareer
	InspectBusiness
	InspectPerson
	InspectCity
)

// InspectTarget identifies the currently highlighted entity or stat across any of the 6 tabs.
type InspectTarget struct {
	Kind     InspectKind
	EntityID kernel.EntityID
	RefID    string
	Title    string
}

// ActiveInspectTarget resolves the typed InspectTarget for the currently focused view & cursor.
func (m *Model) ActiveInspectTarget() InspectTarget {
	switch m.ActiveTab {
	case TabDesk:
		desk := m.Engine.QueryDesk(m.Lang, 4)
		minOppIDs := make(map[string]bool, len(m.MinimizedModals))
		for _, mm := range m.MinimizedModals {
			if mm.Kind == MinimizedOpportunity && mm.RefID != "" {
				minOppIDs[mm.RefID] = true
			}
		}
		var dockOpps []sim.OpportunityRow
		for _, o := range desk.Opportunities {
			if !minOppIDs[o.ID] {
				dockOpps = append(dockOpps, o)
			}
		}
		idx := m.DeskCursor - len(m.MinimizedModals)
		if idx >= 0 && idx < len(dockOpps) {
			o := dockOpps[idx]
			return InspectTarget{Kind: InspectOpportunity, RefID: o.ID, Title: o.Title}
		}
		return InspectTarget{Kind: InspectStats, EntityID: m.Engine.State.ActiveActorID, Title: m.tr("ui.drawer.modifiers")}
	case TabMarkets:
		mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
		if m.MarketCursor >= 0 && m.MarketCursor < len(mkts.Equities) {
			eq := mkts.Equities[m.MarketCursor]
			return InspectTarget{Kind: InspectEquity, EntityID: eq.MarketID, Title: eq.Name}
		}
	case TabCareer, TabItems:
		ch := m.Engine.QueryCharacter(m.Lang)
		if m.CareerCursor >= 0 && m.CareerCursor < len(ch.Careers) {
			c := ch.Careers[m.CareerCursor]
			return InspectTarget{Kind: InspectCareer, RefID: c.DefID, Title: c.Name}
		}
	case TabBusiness:
		bizList := m.Engine.QueryBusinesses(m.Lang)
		if m.BizCursor >= 0 && m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			return InspectTarget{Kind: InspectBusiness, EntityID: bz.BusinessID, Title: bz.Name}
		}
	case TabSocial:
		soc := m.Engine.QuerySocial(m.Lang)
		all := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
		if m.SocialCursor >= 0 && m.SocialCursor < len(all) {
			p := all[m.SocialCursor]
			return InspectTarget{Kind: InspectPerson, EntityID: p.PersonID, Title: p.Name}
		}
	case TabWorld:
		w := m.Engine.QueryWorld(m.Lang)
		if m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
			ci := w.Cities[m.CityCursor]
			return InspectTarget{Kind: InspectCity, EntityID: ci.CityID, Title: ci.Name}
		}
	}
	return InspectTarget{Kind: InspectStats, EntityID: m.Engine.State.ActiveActorID, Title: m.tr("ui.drawer.modifiers")}
}

// RenderInspectDrawerDocked renders the right-hand side Inspect Drawer for Wide (>=100x30) viewports.
func (m *Model) RenderInspectDrawerDocked(width, height int) string {
	innerW := maxInt(width-4, 20)
	innerH := maxInt(height-2, 6)
	lines := m.buildInspectDrawerLines(innerW, innerH)
	return m.Theme.ModalBox.Padding(0, 1).Width(width - 2).Height(innerH).Render(strings.Join(lines, "\n"))
}

// RenderInspectDrawerOverlay renders the centered Inspect Drawer overlay for Compact (80x24) viewports.
func (m *Model) RenderInspectDrawerOverlay(width, height int) string {
	boxW := minInt(width-4, 72)
	innerW := maxInt(boxW-6, 24)
	innerH := maxInt(height-6, 10)
	lines := m.buildInspectDrawerLines(innerW, innerH)
	modal := m.Theme.ModalBox.Width(boxW).Render(strings.Join(lines, "\n"))
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal), width, height)
}

func (m *Model) buildInspectDrawerLines(innerW, maxLines int) []string {
	ru := m.Lang == "ru"
	target := m.ActiveInspectTarget()
	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}
	lines := []string{
		m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.drawer.title"), innerW)),
		m.Theme.Badge.Render(FitWidth(target.Title, innerW)),
		m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)),
	}

	kv := func(enKey, ruKey, val string) string {
		k := enKey
		if ru {
			k = ruKey
		}
		return m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s", k, val), innerW))
	}

	switch target.Kind {
	case InspectOpportunity:
		desk := m.Engine.QueryDesk(m.Lang, 2)
		for _, o := range desk.Opportunities {
			if o.ID == target.RefID {
				lines = append(lines,
					kv("Category", "Категория", o.KindLabel),
					kv("Cost", "Цена", o.PriceText),
					kv("Time Left", "Срок", sim.FormatHumanDuration(int(o.ExpiresIn), m.Lang)),
					m.Theme.Muted.Render(FitWidth(o.Detail, innerW)),
				)
				break
			}
		}
		lines = append(lines, "")
		lines = append(lines, m.renderStatProvenanceLines(innerW, maxLines-len(lines)-1)...)

	case InspectEquity:
		mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
		for _, eq := range mkts.Equities {
			if eq.MarketID == target.EntityID {
				minP, maxP := eq.Price, eq.Price
				for _, p := range eq.History {
					if p < minP {
						minP = p
					}
					if p > maxP {
						maxP = p
					}
				}
				ownedVal := kernel.Amount(math.Round(float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0))
				lines = append(lines,
					kv("Country", "Страна", eq.CountryISO3),
					kv("Price", "Цена", m.formatMoney(eq.Price, eq.Currency)),
					kv("Monthly", "За месяц", strings.TrimSpace(FormatDeltaPct(eq.DeltaPct))),
					kv("2-Yr Range", "За 2 года", m.formatMoney(minP, eq.Currency)+".."+m.formatMoney(maxP, eq.Currency)),
					kv("Dividend", "Дивиденд", m.formatMoney(eq.QuarterlyDividend, eq.Currency)),
					kv("Volatility", "Волатильн.", fmt.Sprintf("%.2f", eq.Beta)),
					kv("Owned", "В портфеле", fmt.Sprintf("%.1f (%s)", float64(eq.OwnedMillis)/1000.0, m.formatMoney(ownedVal, eq.Currency))),
					m.Theme.Value.Render(FitWidth(RenderSparkline(eq.History, minInt(innerW, 20), m.Theme.ASCII), innerW)),
				)
				break
			}
		}

	case InspectCareer:
		ch := m.Engine.QueryCharacter(m.Lang)
		for _, c := range ch.Careers {
			if c.DefID == target.RefID {
				lines = append(lines,
					kv("Industry", "Отрасль", c.SectorText),
					kv("Work Style", "Формат", c.RemoteText),
					kv("Est. Pay", "Зарплата", c.EstSalaryText),
					kv("Education", "Образование", fmt.Sprintf("%.0f+", c.MinEducation)),
					kv("Schedule", "График", c.WorkloadText),
				)
				if c.MatchBadge != "" || c.ExpOddsDelta != 0 {
					fitStr := c.MatchBadge
					if fitStr == "" {
						fitStr = pickLang(ru, "General", "Общий")
					}
					if c.ExpOddsDelta != 0 {
						fitStr = fmt.Sprintf("%s (%+.0f%%)", fitStr, c.ExpOddsDelta*100)
					}
					lines = append(lines, kv("Role Fit", "Совпадение", fitStr))
				}
				if c.MinEducation > ch.EduSoftCap {
					lines = append(lines, m.Theme.Warning.Render(FitWidth(pickLang(ru,
						"Stretch role: extra prep & steeper odds",
						"Сложная цель: дольше подготовка, ниже шанс"), innerW)))
				}
				break
			}
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			lines = append(lines, kv("Studying", "Учёба", fmt.Sprintf("%s (%s)", enrolledStudyLabel(ch), dur)))
		}
		if len(ch.Resume) > 0 {
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Resume", "Опыт работы"), innerW)))
			topN := minInt(len(ch.Resume), 3)
			for i := 0; i < topN; i++ {
				r := ch.Resume[i]
				note := ""
				if r.GapMonths > 36 {
					note = fmt.Sprintf(pickLang(ru, " (gap %s)", " (пауза %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
				}
				lines = append(lines, m.Theme.Value.Render(FitWidth(
					fmt.Sprintf("• %s: %s (%s)%s", r.TrackText, r.PeakRoleName, r.DurationText, note), innerW)))
			}
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipVal := fmt.Sprintf("%d %s · %d %s",
				ch.PublicationsCount, pickLang(ru, "papers", "публ."),
				ch.PatentsCount, pickLang(ru, "patents", "пат."))
			if ch.MonthlyRoyaltyText != "" {
				ipVal += " · " + ch.MonthlyRoyaltyText + pickLang(ru, "/mo", "/мес.")
			}
			lines = append(lines, kv("Research & IP", "Наука и патенты", ipVal))
		}
		lines = append(lines,
			kv("Legal", "Право", fmt.Sprintf("%s (%.0f%%)", ch.LegalStatusText, ch.ComplianceRisk)),
			kv("Offshore", "Офшор", m.formatMoney(ch.OffshoreBalanceUSD, kernel.ReserveCurrency)),
			kv("Longevity", "Долголетие", fmt.Sprintf("+%.0f %s", ch.BioAgeOffsetYears, pickLang(ru, "years", "л."))),
		)
		lines = append(lines, "")
		lines = append(lines, m.renderStatProvenanceLines(innerW, maxLines-len(lines)-1)...)

	case InspectBusiness:
		for _, bz := range m.Engine.QueryBusinesses(m.Lang) {
			if bz.BusinessID == target.EntityID {
				gm := pickLang(ru, "No (Self-run)", "Нет (сам)")
				if bz.HasGM {
					gm = pickLang(ru, "Yes (Delegated)", "Да (делегировано)")
				}
				perMo := pickLang(ru, "/mo", "/мес.")
				secName := m.Engine.RenderTextRef(m.Lang, kernel.NewTextRef("modern.sector."+bz.SectorID, nil))
				lines = append(lines,
					kv("City", "Город", bz.CityName),
					kv("Industry", "Отрасль", secName),
					kv("Revenue", "Выручка", m.formatMoney(bz.MonthlyRevenue, bz.Currency)+perMo),
					kv("Payroll", "Зарплаты", m.formatMoney(bz.MonthlyPayroll, bz.Currency)+perMo),
					kv("Market Share", "Доля рынка", fmt.Sprintf("%.1f%%", bz.MarketShare*100)),
					kv("Staff", "Сотрудники", fmt.Sprintf("%d", bz.Headcount)),
					kv("Manager", "Директор", gm),
					kv("Pricing", "Цена", fmt.Sprintf("%+.0f%%", bz.PricingLever*100)),
					kv("Marketing", "Маркетинг", fmt.Sprintf("%.0f%%", bz.MarketingLever*100)),
					kv("Reinvest", "Реинвест.", fmt.Sprintf("%.0f%%", bz.ReinvestLever*100)),
					kv("Business Debt", "Долг", m.formatMoney(bz.DebtPrincipal, bz.Currency)),
				)
				if bz.RivalReaction != "" {
					rem := bz.RivalReactionUntil - m.Engine.State.Clock.Tick
					if rem < 0 {
						rem = 0
					}
					lines = append(lines, m.Theme.Warning.Render(FitWidth(fmt.Sprintf("! %s (%s)", bz.RivalReactionText, sim.FormatHumanDuration(int(rem), m.Lang)), innerW)))
				}
				break
			}
		}

	case InspectPerson:
		soc := m.Engine.QuerySocial(m.Lang)
		all := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
		for _, p := range all {
			if p.PersonID == target.EntityID {
				stateStr := pickLang(ru, "Living", "Жив")
				if !p.Alive {
					stateStr = pickLang(ru, "Deceased", "Умер")
				}
				traits := "-"
				if len(p.TraitsText) > 0 {
					traits = strings.Join(p.TraitsText, ", ")
				}
				lines = append(lines,
					kv("Relationship", "Связь", p.RelationText),
					kv("Nationality", "Гражданство", p.Nationality),
					kv("Status", "Статус", stateStr),
					kv("Age", "Возраст", fmt.Sprintf("%d", p.AgeYears)),
					kv("City", "Город", p.CityName),
					kv("Trust", "Доверие", fmt.Sprintf("%.0f%%", p.Strength)),
					kv("Net Worth", "Капитал", m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency)),
					kv("Traits", "Черты", traits),
				)
				break
			}
		}

	case InspectCity:
		w := m.Engine.QueryWorld(m.Lang)
		for _, ci := range w.Cities {
			if ci.CityID == target.EntityID {
				perMo := pickLang(ru, "/mo", "/мес.")
				lines = append(lines,
					kv("Country", "Страна", ci.CountryISO3),
					kv("Population", "Население", fmt.Sprintf("%.1fM", float64(ci.Population)/1_000_000.0)),
					kv("Avg. Wage", "Ср. ЗП", m.formatMoney(ci.MedianWage, ci.Currency)+perMo),
					kv("Living Cost", "Уровень цен", costOfLivingWord(ci.COLMult, ru)),
					kv("Housing", "Жильё", costOfLivingWord(ci.RentIndex, ru)),
				)
				if ci.DistanceText != "" {
					lines = append(lines, kv("Distance", "Расстояние", ci.DistanceText))
				}
				for _, co := range w.Countries {
					if co.ISO3 == ci.CountryISO3 {
						lines = append(lines,
							kv("Government", "Власть", co.CoalitionText),
							kv("Income Tax", "Подох. налог", fmt.Sprintf("%.0f%%", co.IncomeTaxRate*100)),
							kv("Cap. Gains", "Налог инвест.", fmt.Sprintf("%.0f%%", co.CapGainsTaxRate*100)),
							kv("Cap. Controls", "Вал. контроль", fmt.Sprintf("%.0f%%", co.CapitalControlRate*100)),
						)
						break
					}
				}
				break
			}
		}

	case InspectStats:
		lines = append(lines, m.renderStatProvenanceLines(innerW, maxLines-len(lines)-1)...)
	}

	if len(lines) >= maxLines {
		lines = lines[:maxLines-1]
	}
	lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.drawer.close"), innerW)))
	return lines
}

func (m *Model) renderStatProvenanceLines(innerW, budget int) []string {
	if budget <= 1 {
		return nil
	}
	ru := m.Lang == "ru"
	ch := m.Engine.QueryCharacter(m.Lang)
	lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.drawer.modifiers"), innerW))}
	if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 && len(lines) < budget {
		dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
		lines = append(lines, m.Theme.Value.Render(FitWidth(
			fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Studying", "Учёба"), enrolledStudyLabel(ch), dur), innerW)))
	}
	if len(ch.RevealedCongenitalText) > 0 && len(lines) < budget {
		lines = append(lines, m.Theme.Badge.Render(FitWidth(pickLang(ru, "Natural: ", "Природа: ")+strings.Join(ch.RevealedCongenitalText, ", "), innerW)))
	}
	if ch.IsSandbox {
		if len(lines) < budget {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(fmt.Sprintf("INT %d · PHY %d · CHA %d · WIL %d · LCK %d",
				ch.Innate.Intellect, ch.Innate.Physique, ch.Innate.Charisma, ch.Innate.Willpower, ch.Innate.Luck), innerW)))
		}
		if len(lines) < budget {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s: Edu %.0f · Soc %.0f",
				pickLang(ru, "Soft Caps", "Мягк. пороги"), ch.EduSoftCap, ch.SocialSoftCap), innerW)))
		}
	} else if (ch.AboveEduSoftCap || ch.AboveSocialSoftCap) && len(lines) < budget {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(pickLang(ru,
			"Comfort zone passed: mastery slows naturally",
			"Выше зоны комфорта: прогресс замедляется"), innerW)))
	}
	stats := []struct {
		id kernel.StatID
		en string
		ru string
	}{
		{"core:stat:health", "Health", "Здоровье"},
		{"core:stat:stress", "Stress", "Стресс"},
		{"core:stat:education", "Education", "Образование"},
		{"core:stat:reputation", "Reputation", "Репутация"},
	}
	anyMod := false
	for _, st := range stats {
		if len(lines) >= budget {
			break
		}
		insp := m.Engine.InspectActorStat(m.Lang, st.id)
		lbl := st.en
		if m.Lang == "ru" {
			lbl = st.ru
		}
		lines = append(lines, m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %.0f -> %.0f", lbl, insp.Base, insp.Effective), innerW)))
		for _, mod := range insp.Modifiers {
			if len(lines) >= budget {
				break
			}
			anyMod = true
			opStr := fmt.Sprintf("%+.1f", mod.Value)
			if mod.Op == kernel.ModMul {
				opStr = fmt.Sprintf("%+.0f%%", mod.Value*100)
			}
			lines = append(lines, m.Theme.Muted.Render(FitWidth(fmt.Sprintf("  %s %s", opStr, mod.SourceText), innerW)))
		}
	}
	if !anyMod && len(lines) < budget {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.drawer.none"), innerW)))
	}
	return lines
}

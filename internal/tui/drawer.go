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

// ActiveInspectTarget resolves the typed InspectTarget for the currently focused tab & cursor.
func (m *Model) ActiveInspectTarget() InspectTarget {
	switch m.ActiveTab {
	case TabDesk:
		desk := m.Engine.QueryDesk(m.Lang, 4)
		if m.DeskCursor >= 0 && m.DeskCursor < len(desk.Opportunities) {
			o := desk.Opportunities[m.DeskCursor]
			return InspectTarget{Kind: InspectOpportunity, RefID: o.ID, Title: o.Title}
		}
		return InspectTarget{Kind: InspectStats, EntityID: m.Engine.State.ActiveActorID, Title: m.tr("ui.drawer.modifiers")}
	case TabMarkets:
		mkts := m.Engine.QueryMarkets(m.Lang, 0, 36)
		if m.MarketCursor >= 0 && m.MarketCursor < len(mkts.Equities) {
			eq := mkts.Equities[m.MarketCursor]
			return InspectTarget{Kind: InspectEquity, EntityID: eq.MarketID, Title: eq.Name}
		}
	case TabCareer:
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
		all := append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...)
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
					kv("Kind", "Тип", o.Kind),
					kv("Cost", "Цена", o.PriceText),
					kv("Expires", "Срок", fmt.Sprintf("%dm", o.ExpiresIn)),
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
					kv("Price", "Цена", sim.FormatCompactMoney(eq.Price, eq.Symbol)),
					kv("1m Chg", "Изм. 1м", strings.TrimSpace(FormatDeltaPct(eq.DeltaPct))),
					kv("24m Range", "Диап. 24м", sim.FormatCompactMoney(minP, eq.Symbol)+".."+sim.FormatCompactMoney(maxP, eq.Symbol)),
					kv("Qtr Div", "Див./кв.", sim.FormatCompactMoney(eq.QuarterlyDividend, eq.Symbol)),
					kv("Beta / Rate", "Бета / Ст.", fmt.Sprintf("%.2f / %.1f", eq.Beta, eq.RateSensitivity)),
					kv("Depth USD", "Глубина", sim.FormatCompactMoney(eq.MarketDepthUSD, "$")),
					kv("Owned", "В портф.", fmt.Sprintf("%.1f (%s)", float64(eq.OwnedMillis)/1000.0, sim.FormatCompactMoney(ownedVal, eq.Symbol))),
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
					kv("Sector", "Сектор", c.SectorID),
					kv("Remote", "Формат", c.RemoteText),
					kv("Min Edu", "Мин. обр.", fmt.Sprintf("%.0f", c.MinEducation)),
					kv("Wage Mult", "Множ. ЗП", fmt.Sprintf("%.2fx", c.WageMult)),
					kv("Bandwidth", "Нагрузка", fmt.Sprintf("%d slots", c.BandwidthCost)),
				)
				break
			}
		}
		lines = append(lines,
			kv("Legal", "Право", fmt.Sprintf("%s (%.0f%%)", ch.LegalStatusText, ch.ComplianceRisk)),
			kv("Offshore", "Офшор", sim.FormatCompactMoney(ch.OffshoreBalanceUSD, "$")),
			kv("Bio Offset", "Биодолгол.", fmt.Sprintf("+%.0fy (Def T%d)", ch.BioAgeOffsetYears, ch.LegalDefenseTier)),
		)
		lines = append(lines, "")
		lines = append(lines, m.renderStatProvenanceLines(innerW, maxLines-len(lines)-1)...)

	case InspectBusiness:
		for _, bz := range m.Engine.QueryBusinesses(m.Lang) {
			if bz.BusinessID == target.EntityID {
				gm := "No"
				if bz.HasGM {
					gm = "Yes (-20 BW)"
				}
				if ru {
					gm = "Нет"
					if bz.HasGM {
						gm = "Да (-20 слот)"
					}
				}
				perMo := "/m"
				if ru {
					perMo = "/м"
				}
				lines = append(lines,
					kv("City", "Город", bz.CityName),
					kv("Sector", "Сектор", bz.SectorID),
					kv("Revenue", "Выручка", sim.FormatCompactMoney(bz.MonthlyRevenue, bz.Symbol)+perMo),
					kv("Payroll", "ФОТ", sim.FormatCompactMoney(bz.MonthlyPayroll, bz.Symbol)+perMo),
					kv("Share", "Доля", fmt.Sprintf("%.1f%%", bz.MarketShare*100)),
					kv("Headcount", "Штат", fmt.Sprintf("%d", bz.Headcount)),
					kv("GM Hired", "Директор", gm),
					kv("Pricing", "Цена", fmt.Sprintf("%+.0f%%", bz.PricingLever*100)),
					kv("Marketing", "Маркетинг", fmt.Sprintf("%.0f%%", bz.MarketingLever*100)),
					kv("Reinvest", "Реинвест.", fmt.Sprintf("%.0f%%", bz.ReinvestLever*100)),
					kv("Productiv.", "Производ.", fmt.Sprintf("%.2fx", bz.Productivity)),
					kv("Corp Debt", "Корп. долг", sim.FormatCompactMoney(bz.DebtPrincipal, bz.Symbol)),
				)
				if bz.RivalReaction != "" {
					rem := bz.RivalReactionUntil - m.Engine.State.Clock.Tick
					if rem < 0 {
						rem = 0
					}
					lines = append(lines, m.Theme.Warning.Render(FitWidth(fmt.Sprintf("! %s (%dm)", bz.RivalReactionText, rem), innerW)))
				}
				break
			}
		}

	case InspectPerson:
		soc := m.Engine.QuerySocial(m.Lang)
		all := append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...)
		for _, p := range all {
			if p.PersonID == target.EntityID {
				stateStr := "Alive"
				if !p.Alive {
					stateStr = "Deceased"
				}
				if ru {
					stateStr = "Жив"
					if !p.Alive {
						stateStr = "Умер"
					}
				}
				traits := "-"
				if len(p.Traits) > 0 {
					traits = strings.Join(p.Traits, ", ")
				}
				lines = append(lines,
					kv("Relation", "Связь", p.Relation),
					kv("Status", "Статус", stateStr),
					kv("Age", "Возраст", fmt.Sprintf("%d", p.AgeYears)),
					kv("City", "Город", p.CityName),
					kv("Trust", "Доверие", fmt.Sprintf("%.0f/100", p.Strength)),
					kv("Net Worth", "Капитал", sim.FormatCompactMoney(p.NetWorthUSD, "$")),
					kv("Traits", "Черты", traits),
				)
				break
			}
		}

	case InspectCity:
		w := m.Engine.QueryWorld(m.Lang)
		for _, ci := range w.Cities {
			if ci.CityID == target.EntityID {
				lines = append(lines,
					kv("Country", "Страна", ci.CountryISO3),
					kv("Population", "Население", fmt.Sprintf("%.1fM", float64(ci.Population)/1_000_000.0)),
					kv("Med. Wage", "Мед. ЗП", sim.FormatCompactMoney(ci.MedianWage, ci.Symbol)+"/m"),
					kv("COL Mult", "Инд. цен", fmt.Sprintf("%.2fx", ci.COLMult)),
					kv("Prop Idx", "Недвиж.", fmt.Sprintf("%.2fx", ci.PropertyIndex)),
					kv("Rent Idx", "Аренда", fmt.Sprintf("%.2fx", ci.RentIndex)),
				)
				for _, co := range w.Countries {
					if co.ISO3 == ci.CountryISO3 {
						lines = append(lines,
							kv("Coalition", "Коалиция", co.CoalitionText),
							kv("Inc / CGT", "Налоги", fmt.Sprintf("%.0f%% / %.0f%%", co.IncomeTaxRate*100, co.CapGainsTaxRate*100)),
							kv("Cap Ctrl", "Вал.контр.", fmt.Sprintf("%.0f%%", co.CapitalControlRate*100)),
							kv("Next Vote", "Выборы", fmt.Sprintf("t=%d", co.NextElectionTick)),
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
	lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.drawer.modifiers"), innerW))}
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

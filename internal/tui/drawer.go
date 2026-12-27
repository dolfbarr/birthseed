package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// InspectKind discriminates typed targets rendered by the cross-tab [i] Inspect Drawer.
type InspectKind int

const (
	InspectStats InspectKind = iota
	InspectOpportunity
	InspectEquity
	InspectCareer
	InspectItem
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
		desk := m.cachedDesk(4)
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
		return InspectTarget{Kind: InspectStats, EntityID: m.stateSummary().ActiveActorID, Title: m.tr("ui.drawer.modifiers")}
	case TabMarkets:
		mkts := m.cachedMarkets()
		visEq := m.visibleMarketEquities(mkts)
		if m.MarketCursor >= 0 && m.MarketCursor < len(visEq) {
			eq := visEq[m.MarketCursor]
			return InspectTarget{Kind: InspectEquity, EntityID: eq.MarketID, Title: eq.Name}
		}
	case TabCareer:
		ch := m.cachedCharacter()
		if m.CareerCursor >= 0 && m.CareerCursor < len(ch.Careers) {
			c := ch.Careers[m.CareerCursor]
			return InspectTarget{Kind: InspectCareer, RefID: c.DefID, Title: c.Name}
		}
	case TabItems:
		items := m.cachedItems()
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= 0 && m.ItemOwnedCursor < len(items.OwnedItems) {
			it := items.OwnedItems[m.ItemOwnedCursor]
			return InspectTarget{Kind: InspectItem, EntityID: it.EntityID, RefID: it.DefID, Title: it.Name}
		}
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= len(items.OwnedItems) {
			pIdx := m.ItemOwnedCursor - len(items.OwnedItems)
			if pIdx >= 0 && pIdx < len(items.OwnedProperties) {
				pr := items.OwnedProperties[pIdx]
				return InspectTarget{Kind: InspectItem, EntityID: pr.EntityID, RefID: "property", Title: pr.Name}
			}
		}
		catalog := m.filteredStoreCatalog(items)
		if len(catalog) > 0 {
			c := catalog[kit.ClampInt(m.ItemCatalogCursor, 0, len(catalog)-1)]
			return InspectTarget{Kind: InspectItem, RefID: c.DefID, Title: c.Name}
		}
	case TabCashflow:
		return InspectTarget{Kind: InspectStats, EntityID: m.stateSummary().ActiveActorID, Title: kit.PickLang(m.Lang == "ru", "Monthly Cashflow", "Денежный поток")}
	case TabBusiness:
		bizList := m.cachedBusinesses()
		if m.BizCursor >= 0 && m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			return InspectTarget{Kind: InspectBusiness, EntityID: bz.BusinessID, Title: bz.Name}
		}
	case TabSocial:
		if m.WorldSubTab == worldSubWorld {
			w := m.cachedWorld()
			if m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
				ci := w.Cities[m.CityCursor]
				return InspectTarget{Kind: InspectCity, EntityID: ci.CityID, Title: ci.Name}
			}
		}
		soc := m.cachedSocial()
		all := m.visibleSocialContacts(soc)
		if m.SocialCursor >= 0 && m.SocialCursor < len(all) {
			p := all[m.SocialCursor]
			return InspectTarget{Kind: InspectPerson, EntityID: p.PersonID, Title: p.Name}
		}
	case TabWorld:
		w := m.cachedWorld()
		if m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
			ci := w.Cities[m.CityCursor]
			return InspectTarget{Kind: InspectCity, EntityID: ci.CityID, Title: ci.Name}
		}
	}
	return InspectTarget{Kind: InspectStats, EntityID: m.stateSummary().ActiveActorID, Title: m.tr("ui.drawer.modifiers")}
}

// RenderInspectDrawerDocked renders the right-hand side Inspect Drawer for Wide (>=100x30) viewports.
func (m *Model) RenderInspectDrawerDocked(width, height int) string {
	innerW := max(width-4, 20)
	innerH := max(height-2, 6)
	lines, _ := m.buildInspectDrawerLines(innerW, innerH)
	return m.Theme.RenderDrawer(width-2, innerH, strings.Join(lines, "\n"))
}

// RenderInspectDrawerOverlay renders the centered Inspect Drawer overlay for Compact (80x24) viewports.
func (m *Model) RenderInspectDrawerOverlay(width, height int) string {
	fm := kit.ComputeModalFrame(width, height, 72, 72)
	innerW := fm.InnerW
	innerH := max(fm.MaxBodyH-2, 10)
	lines, maxOff := m.buildInspectDrawerLines(innerW, innerH)
	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	paneH := max(innerH-4, 2)
	m.registerPaneRect("inspect_drawer", startX, startY+3, min(startX+innerW-1, width-1), min(startY+3+paneH-1, height-1), maxOff)
	return m.Theme.ClampFrame(placed, width, height)
}

func (m *Model) buildInspectDrawerLines(innerW, maxLines int) ([]string, int) {
	ru := m.Lang == "ru"
	target := m.ActiveInspectTarget()
	escHint := "[Esc]"
	titleLine := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.drawer.title"), max(innerW-len(escHint)-1, 8), m.Theme.ASCII)),
		m.Theme.Muted.Render(escHint),
		innerW,
		m.Theme.ASCII,
	)
	header := []string{
		titleLine,
		m.Theme.Badge.Render(TruncateTail(target.Title, innerW, m.Theme.ASCII)),
		m.Theme.RuleLine(innerW),
	}
	footerLine := m.Theme.Muted.Render(TruncateTail(m.tr("ui.drawer.close"), innerW, m.Theme.ASCII))

	paneH := max(maxLines-4, 2)
	contentW := max(innerW-2, 18)
	var body []string

	kv := func(enKey, ruKey, val string, st ...lipgloss.Style) {
		k := enKey
		if ru {
			k = ruKey
		}
		valSt := m.Theme.Value
		if len(st) > 0 {
			valSt = st[0]
		}
		body = append(body, RenderWrappedKV(k+":", val, contentW, m.Theme.Label, valSt)...)
	}

	switch target.Kind {
	case InspectOpportunity:
		desk := m.cachedDesk(2)
		for _, o := range desk.Opportunities {
			if o.ID == target.RefID {
				kv("Category", "Категория", o.KindLabel)
				kv("Cost", "Цена", o.PriceText)
				kv("Time Left", "Срок", sim.FormatHumanDuration(int(o.ExpiresIn), m.Lang))
				if o.Detail != "" {
					body = append(body, WrapStyledLines(o.Detail, contentW, m.Theme.Muted)...)
				}
				break
			}
		}
		body = append(body, "")
		body = append(body, m.renderStatProvenanceLines(contentW)...)

	case InspectEquity:
		mkts := m.cachedMarkets()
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
				countryDisp := eq.CountryISO3
				if eq.CountryISO3 == "GLB" {
					countryDisp = kit.PickLang(ru, "Global", "Глобальный")
				}
				kv("Country", "Страна", countryDisp)
				if eq.AssetClassText != "" {
					kv("Asset Class", "Класс актива", eq.AssetClassText)
				}
				if eq.IsCompanyListing {
					kv("Listing", "Листинг", eq.Ticker+" (IPO)", m.Theme.Positive)
					if eq.LastEarningsSurpriseBps != 0 {
						sign := "+"
						if eq.LastEarningsSurpriseBps < 0 {
							sign = ""
						}
						kv("Earnings Beat", "Отчётность", fmt.Sprintf("%s%.1f%%", sign, float64(eq.LastEarningsSurpriseBps)/100.0))
					}
					if eq.FounderLockupLeft > 0 {
						kv("IPO Lockup", "Локап IPO", sim.FormatHumanDuration(eq.FounderLockupLeft, m.Lang), m.Theme.Warning)
					}
				}
				kv("Price", "Цена", m.formatMoney(eq.Price, eq.Currency))
				deltaSt := m.Theme.Muted
				if eq.DeltaPct > 0.0001 {
					deltaSt = m.Theme.Positive
				} else if eq.DeltaPct < -0.0001 {
					deltaSt = m.Theme.Negative
				}
				kv("Monthly", "За месяц", strings.TrimSpace(FormatDeltaPct(eq.DeltaPct)), deltaSt)
				kv("2-Yr Range", "За 2 года", m.formatMoney(minP, eq.Currency)+".."+m.formatMoney(maxP, eq.Currency))
				if sim.IsNonDividendAssetClass(eq.AssetClass) {
					kv("Dividend", "Дивиденд", kit.PickLang(ru, "No dividend", "Без дивидендов"), m.Theme.Muted)
				} else {
					kv("Dividend", "Дивиденд", fmt.Sprintf("%s (%.1f%%)", m.formatMoney(eq.QuarterlyDividend, eq.Currency), eq.DividendYieldPct))
				}
				volFmt := "σ %.1f%% · β %.2f"
				volKey := "Vol · β"
				if m.Theme.ASCII {
					volFmt = "sd %.1f%% | b %.2f"
					volKey = "Vol | b"
				}
				kv(volKey, "Риск/β", fmt.Sprintf(volFmt, eq.Volatility*100.0, eq.Beta))
				kv("Owned", "В портфеле", fmt.Sprintf("%.1f (%s)", float64(eq.OwnedMillis)/1000.0, m.formatMoney(ownedVal, eq.Currency)))
				body = append(body, m.Theme.Value.Render(TruncateTail(RenderSparkline(eq.History, min(contentW, 20), m.Theme.ASCII), contentW, m.Theme.ASCII)))
				break
			}
		}

	case InspectCareer:
		ch := m.cachedCharacter()
		for _, c := range ch.Careers {
			if c.DefID == target.RefID {
				kv("Industry", "Отрасль", c.SectorText)
				kv("Work Style", "Формат", c.RemoteText)
				kv("Est. Pay", "Зарплата", c.EstSalaryText)
				kv("Education", "Образование", fmt.Sprintf("%.0f+", c.MinEducation))
				kv("Schedule", "График", c.WorkloadText)
				if c.MatchBadge != "" || c.ExpOddsDelta != 0 {
					fitStr := c.MatchBadge
					if fitStr == "" {
						fitStr = kit.PickLang(ru, "General", "Общий")
					}
					if c.ExpOddsDelta != 0 {
						fitStr = fmt.Sprintf("%s (%+.0f%%)", fitStr, c.ExpOddsDelta*100)
					}
					kv("Role Fit", "Совпадение", fitStr)
				}
				if c.MinEducation > ch.EduSoftCap {
					body = append(body, WrapStyledLines(kit.PickLang(ru,
						"Stretch role: extra prep & steeper odds",
						"Сложная цель: дольше подготовка, ниже шанс"),

						contentW, m.Theme.Warning)...)
				}
				break
			}
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			kv("Studying", "Учёба", fmt.Sprintf("%s (%s)", enrolledStudyLabel(ch), dur))
		}
		if len(ch.Resume) > 0 {
			body = append(body, m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Resume", "Опыт работы"), contentW, m.Theme.ASCII)))
			resItems := make([]string, 0, len(ch.Resume))
			for _, r := range ch.Resume {
				note := ""
				if r.GapMonths > 36 {
					note = fmt.Sprintf(kit.PickLang(ru, " (gap %s)", " (пауза %s)"), sim.FormatHumanDuration(r.GapMonths, m.Lang))
				}
				resItems = append(resItems, fmt.Sprintf("%s: %s (%s)%s", r.TrackText, r.PeakRoleName, r.DurationText, note))
			}
			body = append(body, NewStyledList(resItems, contentW, m.Theme, m.Theme.Badge, m.Theme.Value)...)
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipVal := fmt.Sprintf("%d %s · %d %s",
				ch.PublicationsCount, kit.PickLang(ru, "papers", "публ."),
				ch.PatentsCount, kit.PickLang(ru, "patents", "пат."))
			if ch.MonthlyRoyaltyText != "" {
				ipVal += " · " + ch.MonthlyRoyaltyText + kit.PickLang(ru, "/mo", "/мес.")
			}
			kv("Research & IP", "Наука и патенты", ipVal)
		}
		kv("Legal", "Право", fmt.Sprintf("%s (%.0f%%)", ch.LegalStatusText, ch.ComplianceRisk))
		kv("Offshore", "Офшор", m.formatMoney(ch.OffshoreBalanceUSD, kernel.ReserveCurrency))
		kv("Longevity", "Долголетие", fmt.Sprintf("+%.0f %s", ch.BioAgeOffsetYears, kit.PickLang(ru, "years", "л.")))
		body = append(body, "")
		body = append(body, m.renderStatProvenanceLines(contentW)...)

	case InspectItem:
		items := m.cachedItems()
		if target.RefID == "property" && target.EntityID != 0 {
			for _, pr := range items.OwnedProperties {
				if pr.EntityID == target.EntityID {
					kv("Class", "Класс", pr.PropertyClassText)
					if pr.PropertyTierText != "" {
						kv("Tier", "Уровень", pr.PropertyTierText)
					}
					if pr.UseModeText != "" {
						kv("Use Mode", "Режим", pr.UseModeText)
					}
					if pr.CountryName != "" {
						kv("Country", "Страна", pr.CountryName)
					} else if pr.CountryISO3 != "" {
						kv("Country", "Страна", pr.CountryISO3)
					}
					kv("City", "Город", pr.CityName)
					kv("Valuation", "Оценка", pr.ValueText)
					if pr.FloorAreaText != "" {
						kv("Area", "Площадь", pr.FloorAreaText)
					}
					kv("Condition", "Состояние", fmt.Sprintf("%.0f%% (L%d)", pr.Condition, pr.RenovationLevel))
					if pr.TotalUnits > 1 {
						kv("Occupancy", "Юниты", fmt.Sprintf("%d / %d", pr.OccupiedUnits, pr.TotalUnits))
					}
					if pr.RenovationMonthsLeft > 0 {
						kv("Renovation", "Реконструкция", fmt.Sprintf(kit.PickLang(ru, "%dm -> L%d", "%d мес. -> L%d"), pr.RenovationMonthsLeft, pr.PendingRenovationLevel))
					}
					if pr.CoOwnerName != "" {
						kv("Co-Owner", "Совладелец", fmt.Sprintf("%s (%.0f%%)", pr.CoOwnerName, pr.CoOwnerSharePct))
					}
					if pr.JointMortgage {
						kv("Mortgage", "Ипотека", kit.PickLang(ru, "Joint Co-Borrower", "Совместный заём"))
					}
					if pr.TenantEvictionActive {
						kv("Tenant", "Арендатор", kit.PickLang(ru, "Eviction active", "Идёт выселение"), m.Theme.Warning)
					}
					if pr.RezonedBonusPct > 0 {
						kv("Rezoning", "Резонинг", fmt.Sprintf("+%d%%", pr.RezonedBonusPct), m.Theme.Positive)
					}
					if pr.GoldenVisaAsset {
						kv("Golden Visa", "Золотая виза", kit.PickLang(ru, "Qualifying RE Asset", "Базовый актив ВНЖ"), m.Theme.Positive)
					}
					if pr.LoanRemainingText != "" {
						kv("Debt", "Ипотека", pr.LoanRemainingText)
					}
					break
				}
			}
		} else if target.EntityID != 0 {
			for _, it := range items.OwnedItems {
				if it.EntityID == target.EntityID {
					if it.StoreAisle != "" {
						kv("Aisle", "Отдел", m.storeAisleLabel(it.StoreAisle))
					}
					if it.Slot != "" {
						kv("Slot", "Слот", formatItemSlotLabel(it.Slot, ru))
					}
					kv("Paid", "Куплено", it.PriceText)
					if it.ResaleText != "" && it.ResaleLocal > 0 {
						if it.AppreciationPct > 0 {
							kv("Resale", "Выкуп", fmt.Sprintf("%s (+%.0f%%)", it.ResaleText, it.AppreciationPct*100), m.Theme.Positive)
						} else if it.DepreciationPct > 0 {
							kv("Resale", "Выкуп", fmt.Sprintf("%s (-%.0f%%)", it.ResaleText, it.DepreciationPct*100))
						} else {
							kv("Resale", "Выкуп", it.ResaleText)
						}
					}
					if it.UpkeepText != "" {
						kv("Upkeep", "Содерж.", it.UpkeepText)
					}
					if it.IsHeirloom {
						gen := max(it.HeirloomGenCount, 1)
						bps := sim.HeirloomResaleBonusBps(gen)
						prov := fmt.Sprintf(kit.PickLang(ru, "Gen %d (+%d%% resale)", "Пок. %d (+%d%% выкуп)"), gen, bps/100)
						if it.HeirloomOriginName != "" {
							prov += " · " + it.HeirloomOriginName
						}
						kv("Heirloom", "Реликвия", prov, m.Theme.Positive)
					}
					if it.BonusesText != "" {
						body = append(body, WrapStyledLines(it.BonusesText, contentW, m.Theme.Positive)...)
					}
					break
				}
			}
		} else {
			for _, cat := range items.Catalog {
				if cat.DefID == target.RefID {
					if cat.StoreAisle != "" {
						kv("Aisle", "Отдел", m.storeAisleLabel(cat.StoreAisle))
					}
					if cat.Slot != "" {
						kv("Slot", "Слот", formatItemSlotLabel(cat.Slot, ru))
					}
					kv("Price", "Цена", cat.PriceText)
					if cat.AppreciationPerMonth > 0 {
						kv("Appreciation", "Рост стоимости", fmt.Sprintf("+%.2f%%/%s", cat.AppreciationPerMonth*100, kit.PickLang(ru, "mo", "мес.")), m.Theme.Positive)
					} else if cat.DepreciationPerMonth > 0 {
						kv("Depreciation", "Амортизация", fmt.Sprintf("-%.1f%%/%s", cat.DepreciationPerMonth*100, kit.PickLang(ru, "mo", "мес.")))
					}
					if cat.UpkeepText != "" {
						kv("Upkeep", "Содерж.", cat.UpkeepText)
					}
					if cat.EligibilityBlocked && cat.EligibilityReason != "" {
						body = append(body, WrapStyledLines(cat.EligibilityReason, contentW, m.Theme.Warning)...)
					} else if cat.BonusesText != "" {
						body = append(body, WrapStyledLines(cat.BonusesText, contentW, m.Theme.Positive)...)
					}
					break
				}
			}
		}
		body = append(body, "")
		body = append(body, m.renderStatProvenanceLines(contentW)...)

	case InspectBusiness:
		for _, bz := range m.cachedBusinesses() {
			if bz.BusinessID == target.EntityID {
				gm := kit.PickLang(ru, "No (Self-run)", "Нет (сам)")
				if bz.HasGM {
					gm = kit.PickLang(ru, "Yes (Delegated)", "Да (делегировано)")
				}
				perMo := kit.PickLang(ru, "/mo", "/мес.")
				secName := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.sector."+bz.SectorID, nil))
				kv("City", "Город", bz.CityName)
				kv("Industry", "Отрасль", secName)
				kv("Format", "Формат", bz.ArchetypeText)
				kv("Stage", "Этап", bz.FundingStageText)
				kv("Equity Value", "Оценка фирмы", m.formatMoney(bz.EstimatedEquityValue, bz.Currency))
				kv("Your Stake", "Ваша доля", fmt.Sprintf("%.1f%% (%s)", float64(bz.FounderEquityBps)/100.0, m.formatMoney(bz.EstimatedOwnerEquity, bz.Currency)))
				for _, ct := range bz.CapTable {
					holder := ct.HolderName
					if holder == "" {
						holder = ct.RoleText
					}
					boardTag := ""
					if ct.BoardSeat {
						boardTag = kit.PickLang(ru, " [Board]", " [Совет]")
					}
					kv("  Cap Table", "  Капитал", fmt.Sprintf("%s · %.1f%% (%s)%s", holder, float64(ct.EquityBps)/100.0, ct.RoleText, boardTag))
				}
				if len(bz.CofounderNames) > 0 {
					kv("Co-Founders", "Сооснователи", strings.Join(bz.CofounderNames, ", "))
				}
				if bz.HasBoardSeat {
					kv("Board Pressure", "Давление совета", fmt.Sprintf("%.0f/100", bz.BoardPressure))
				}
				kv("Profit Streak", "Прибыль подряд", kit.PickLang(ru, fmt.Sprintf("%d/24m", bz.PositiveEBITDAStreak), fmt.Sprintf("%d/24 мес.", bz.PositiveEBITDAStreak)))
				if bz.LicenseText != "" {
					kv("License", "Лицензия", bz.LicenseText)
				}
				if bz.FranchiseRoyaltyBps > 0 {
					kv("Royalty", "Роялти", fmt.Sprintf("%.0f%%", float64(bz.FranchiseRoyaltyBps)/100))
				}
				if bz.FranchiseNetworkActive {
					kv("Franchise Units", "Точек франшизы", fmt.Sprintf("%d", bz.FranchiseNetworkUnits))
				}
				kv("Revenue", "Выручка", m.formatMoney(bz.MonthlyRevenue, bz.Currency)+perMo)
				kv("Payroll", "Зарплаты", m.formatMoney(bz.MonthlyPayroll, bz.Currency)+perMo)
				kv("Market Share", "Доля рынка", fmt.Sprintf("%.1f%%", bz.MarketShare*100))
				kv("Staff", "Сотрудники", fmt.Sprintf("%d", bz.Headcount))
				kv("Manager", "Директор", gm)
				kv("Pricing", "Цена", fmt.Sprintf("%+.0f%%", bz.PricingLever*100))
				kv("Marketing", "Маркетинг", fmt.Sprintf("%.0f%%", bz.MarketingLever*100))
				kv("Reinvest", "Реинвест.", fmt.Sprintf("%.0f%%", bz.ReinvestLever*100))
				kv("Business Debt", "Долг", m.formatMoney(bz.DebtPrincipal, bz.Currency))
				if bz.RivalReaction != "" {
					rem := bz.RivalReactionUntil - m.stateSummary().Tick
					if rem < 0 {
						rem = 0
					}
					body = append(body, WrapStyledLines(fmt.Sprintf("! %s (%s)", bz.RivalReactionText, sim.FormatHumanDuration(int(rem), m.Lang)), contentW, m.Theme.Warning)...)
				}
				break
			}
		}

	case InspectPerson:
		soc := m.cachedSocial()
		all := append(append(append([]sim.SocialContactRow(nil), soc.Contacts...), soc.Peers...), soc.Memorial...)
		for _, p := range all {
			if p.PersonID == target.EntityID {
				stateStr := kit.PickLang(ru, "Living", livingStatusRU(p.Gender, true))
				if !p.Alive {
					stateStr = kit.PickLang(ru, "Deceased", livingStatusRU(p.Gender, false))
				}
				traits := "-"
				if len(p.TraitsText) > 0 {
					traits = strings.Join(p.TraitsText, ", ")
				}
				kv("Relationship", "Связь", p.RelationText)
				if p.CategoryText != "" {
					kv("Category", "Категория", p.CategoryText)
				}
				if p.StageText != "" && p.Category != "family" && (p.OriginText != "" || p.Romance > 0 || p.Category == "partner_dating") {
					kv("Stage", "Этап", p.StageText)
				}
				if p.OriginText != "" {
					kv("Met Via", "Знакомство", p.OriginText)
				}
				if p.CoParentName != "" {
					kv("Co-parent", "Второй родит.", p.CoParentName)
				}
				if p.GenderText != "" {
					kv("Gender", "Пол", p.GenderText)
				}
				kv("Nationality", "Гражданство", p.Nationality)
				if p.HeritageInline != "" {
					kv("Heritage", "Наследие", p.HeritageInline)
				}
				if p.BeliefSummary != "" {
					kv("Belief", "Убеждения", p.BeliefSummary)
				}
				if p.TypologyFogTier >= 2 && p.TypologyBadge != "" {
					bSt := m.Theme.Badge
					if !m.Theme.ASCII && p.TypologyColorHex != "" {
						bSt = lipgloss.NewStyle().Foreground(lipgloss.Color(p.TypologyColorHex)).Bold(true)
					}
					typVal := p.TypologyBadge
					if m.Theme.ASCII {
						typVal = p.TypologyArchetype
					}
					if p.TypologyFogTier >= 3 && p.TypologyArchetypeName != "" {
						typVal = strings.TrimSpace(typVal + " " + p.TypologyArchetype + " · " + p.TypologyArchetypeName)
					}
					if typVal != "" {
						body = append(body, RenderWrappedKV(m.tr("ui.typology.title")+":", typVal, contentW, m.Theme.Label, bSt)...)
					}
				}
				if p.HostLawChip != "" {
					kv("Host Law", "Закон", p.HostLawChip)
				}
				kv("Status", "Статус", stateStr)
				if !p.Alive {
					if p.DeathCauseText != "" {
						kv("Cause of Death", "Причина смерти", p.DeathCauseText, m.Theme.Negative)
					}
					if p.DeathYear > 0 {
						kv("Death Year", "Год смерти", fmt.Sprintf("%d", p.DeathYear))
					}
				}
				kv("Age", "Возраст", fmt.Sprintf("%d", p.AgeYears))
				kv("City", "Город", p.CityName)
				if p.IsLDR {
					distStr := kit.PickLang(ru, "Long-Distance (LDR)", "На расстоянии (LDR)")
					if p.LDRTravelActive {
						distStr += kit.PickLang(ru, " + Travel Visits", " + Поездки")
					}
					kv("Distance", "Дистанция", distStr)
				}
				if p.HasPrenup {
					kv("Prenup", "Брачный дог.", kit.PickLang(ru, "Signed (25% cap)", "Подписан (потолок 25%)"))
				}
				if p.InCounseling {
					kv("Counseling", "Психотерапия", kit.PickLang(ru, "Active (3m)", "Активна (3 мес.)"))
				}
				if p.HasActiveDispute {
					kv("Dispute", "Конфликт", fmt.Sprintf("%s (Lv.%d)", p.DisputeTopicText, p.DisputeSeverity))
				}
				if p.AlimonyActive {
					kv("Alimony", "Алименты", kit.PickLang(ru, "Active Support Contract", "Активный контракт"))
				}
				if p.RelMode != "" && p.RelMode != "monogamous" && p.RelModeText != "" {
					kv("Agreement", "Формат", p.RelModeText)
				}
				if p.IsPregnant {
					kv("Pregnancy", "Беременность", fmt.Sprintf(kit.PickLang(ru, "Expecting (%dm remaining)", "Ожидание (%d мес.)"), p.PregnancyMonthsLeft))
				}
				kv("Trust", "Доверие", fmt.Sprintf("%.0f%%", p.Strength))
				if p.Romance > 0 {
					kv("Romance", "Романтика", fmt.Sprintf("%.0f%%", p.Romance))
				}
				if p.Strain > 0 {
					kv("Strain", "Напряжение", fmt.Sprintf("%.0f%%", p.Strain))
				}
				if p.Compatibility > 0 && p.IsRomanticEligible {
					compStr := fmt.Sprintf("%.0f%%", p.Compatibility)
					if p.CompatUncertainty > 0.5 {
						pmSym := "±"
						if m.Theme.ASCII {
							pmSym = "+/-"
						}
						compStr += fmt.Sprintf(" (%s%.0f)", pmSym, p.CompatUncertainty)
					}
					if p.CompatTierText != "" {
						compStr += " · " + p.CompatTierText
					}
					kv("Compatibility", "Совместимость", compStr)
				}
				if p.StatedIntentText != "" {
					kv("Intent", "Цель", p.StatedIntentText)
				}
				if p.OccupationText != "" {
					kv("Occupation", "Занятие", p.OccupationText)
				}
				if p.ReachTierText != "" {
					kv("Reach", "Влияние", p.ReachTierText)
				}
				if p.FavorBalance != 0 {
					kv("Favor", "Взаимность", fmt.Sprintf("%+.1f", p.FavorBalance))
				}
				if p.PinLevel != "" && p.PinLevel != "pin_normal" && p.PinLevelText != "" {
					kv("Pin", "Приоритет", p.PinLevelText)
				}
				if p.RivalryScore > 0 {
					kv("Rivalry", "Соперничество", fmt.Sprintf("%.0f", p.RivalryScore))
				}
				finStr := p.FinancesText
				if finStr == "" {
					finStr = m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency)
				}
				kv("Finances", "Финансы", finStr)
				kv("Traits", "Черты", traits)
				if sv := m.client().QuerySecrets(m.Lang); true {
					confCnt, suspCnt := 0, 0
					for _, lr := range sv.LeverageSecrets {
						if lr.SubjectID == p.PersonID {
							if lr.IntelTier >= 2 {
								confCnt++
							} else {
								suspCnt++
							}
						}
					}
					switch {
					case confCnt > 0:
						kv("Intelligence", "Разведка", fmt.Sprintf("%d %s", confCnt, kit.PickLang(ru, "confirmed dossier(s)", "подтв. досье")))
					case suspCnt > 0:
						kv("Intelligence", "Разведка", kit.PickLang(ru, "Suspected lead — [Z] Hire PI", "Есть наводка — [Z] Детектив"))
					default:
						kv("Intelligence", "Разведка", kit.PickLang(ru, "None — [Z] Hire PI", "Нет — [Z] Детектив"))
					}
					if sv.IsSandbox {
						for _, hs := range sv.SandboxHidden {
							if hs.SubjectID == p.PersonID {
								kv("Sandbox", "Песочница", fmt.Sprintf("[Hidden] %s (%.0f)", hs.KindLabel, hs.Severity))
							}
						}
					}
				}
				break
			}
		}

	case InspectCity:
		w := m.cachedWorld()
		for _, ci := range w.Cities {
			if ci.CityID == target.EntityID {
				perMo := kit.PickLang(ru, "/mo", "/мес.")
				kv("Country", "Страна", ci.CountryISO3)
				kv("Population", "Население", fmt.Sprintf("%.1fM", float64(ci.Population)/1_000_000.0))
				kv("Avg. Wage", "Ср. ЗП", m.formatMoney(ci.MedianWage, ci.Currency)+perMo)
				kv("Living Cost", "Уровень цен", costOfLivingWord(ci.COLMult, ru))
				kv("Housing", "Жильё", costOfLivingWord(ci.RentIndex, ru))
				if ci.NonResidentMaxLTVPct > 0 {
					kv("Foreign RE", "Покупка нерез.", fmt.Sprintf(kit.PickLang(ru, "%.0f%% duty · %d%% max LTV", "сбор %.0f%% · макс. займ %d%%"), ci.ForeignStampDutyPct, ci.NonResidentMaxLTVPct))
				}
				if ci.GoldenVisaREEligible {
					kv("Golden Visa", "Золотая виза", kit.PickLang(ru, "Real Estate Eligible", "Доступна за жильё"), m.Theme.Positive)
				}
				if ci.DistanceText != "" {
					kv("Distance", "Расстояние", ci.DistanceText)
				}
				if ci.MoveCostText != "" {
					kv("Move Cost", "Переезд", ci.MoveCostText)
				}
				if ci.VisaFeeText != "" {
					kv("Visa Fee", "Виз. сбор", ci.VisaFeeText)
				}
				if ci.EstExitTaxText != "" {
					kv("Exit Tax", "Налог выезда", ci.EstExitTaxText)
				}
				if ci.TotalUpfrontText != "" {
					kv("Total Upfront", "Всего к оплате", ci.TotalUpfrontText)
				}
				if ci.VisaStatusText != "" {
					acc := ci.VisaStatusText
					if ci.BlocName != "" {
						acc += " (" + ci.BlocName + ")"
					}
					kv("Access", "Доступ", acc)
				}
				if ci.HostLangName != "" {
					kv("Host Language", "Язык страны", fmt.Sprintf("%s · %s (%.0f%%)", ci.HostLangName, ci.HostLangCEFR, ci.HostLangFluency))
				}
				if ci.ActiveDisasterKind != "" && ci.ActiveDisasterMonthsLeft > 0 {
					disVal := fmt.Sprintf("%s (%d%s)",
						m.tr("modern.hazard."+ci.ActiveDisasterKind),
						ci.ActiveDisasterMonthsLeft,
						kit.PickLang(ru, "m", " мес."),
					)
					kv("Active Disaster", "Бедствие", disVal, m.Theme.Critical)
				}
				if ci.BuildingCodeResilience > 0 {
					kv("Building Code", "Сейсмостойкость", fmt.Sprintf("%.0f%%", ci.BuildingCodeResilience*100))
				}
				hazStr := fmt.Sprintf("%s %.1f%% · %s %.1f%% · %s %.1f%% · %s %.1f%%",
					m.tr("ui.hazard.seismic_short"), ci.SeismicAnnualProb*100,
					m.tr("ui.hazard.cyclone_short"), ci.CycloneAnnualProb*100,
					m.tr("ui.hazard.flood_short"), ci.FloodAnnualProb*100,
					m.tr("ui.hazard.heat_short"), ci.DroughtHeatAnnualProb*100)
				kv("Hazards (/yr)", "Риски (/год)", hazStr)
				if ci.CoastalTsunamiRisk {
					kv("Tsunami Risk", "Угроза цунами", m.tr("ui.hazard.tsunami_zone"), m.Theme.Warning)
				}
				if ci.BlockReason != "" {
					kv("Block Reason", "Причина", ci.BlockReason, m.Theme.Warning)
				}
				for _, co := range w.Countries {
					if co.ISO3 == ci.CountryISO3 {
						kv("Government", "Власть", co.CoalitionText)
						kv("Income Tax", "Подох. налог", fmt.Sprintf("%.0f%%", co.IncomeTaxRate*100))
						kv("Cap. Gains", "Налог инвест.", fmt.Sprintf("%.0f%%", co.CapGainsTaxRate*100))
						kv("Cap. Controls", "Вал. контроль", fmt.Sprintf("%.0f%%", co.CapitalControlRate*100))
						break
					}
				}
				break
			}
		}

	case InspectStats:
		body = append(body, m.renderStatProvenanceLines(contentW)...)
	}

	rendered, _, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
		ID:       "inspect_drawer",
		Width:    innerW,
		Height:   paneH,
		Lines:    body,
		Offset:   m.paneOffset("inspect_drawer"),
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("inspect_drawer", actualOff)
	if m.paneMaxOffsets == nil {
		m.paneMaxOffsets = make(map[string]int)
	}
	m.paneMaxOffsets["inspect_drawer"] = maxOff

	out := make([]string, 0, len(header)+paneH+1)
	out = append(out, header...)
	out = append(out, strings.Split(rendered, "\n")...)
	out = append(out, footerLine)
	return out, maxOff
}

func (m *Model) renderStatProvenanceLines(innerW int) []string {
	ru := m.Lang == "ru"
	ch := m.cachedCharacter()
	lines := []string{m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.drawer.modifiers"), innerW, m.Theme.ASCII))}
	if idSummary := formatActorIdentitySummary(ch); idSummary != "" {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Identity:", "Идентичность:"), idSummary, innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if ch.MonthlyPassiveIncomeLocal > 0 {
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		hud := m.cachedHUD()
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Passive Income:", "Пассив. доход:"), m.formatMoney(ch.MonthlyPassiveIncomeLocal, hud.CashCurrency)+perMo, innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
		dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Studying:", "Учёба:"), fmt.Sprintf("%s (%s)", enrolledStudyLabel(ch), dur), innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if len(ch.RevealedCongenitalText) > 0 {
		lines = append(lines, WrapStyledLines(kit.PickLang(ru, "Natural: ", "Природа: ")+strings.Join(ch.RevealedCongenitalText, ", "), innerW, m.Theme.Badge)...)
	}
	if ch.IsSandbox {
		lines = append(lines, WrapStyledLines(m.trParams("ui.tui.attrs_short", map[string]kernel.ParamValue{
			"Int": kernel.IntParam(int64(ch.Innate.Intellect)),
			"Phy": kernel.IntParam(int64(ch.Innate.Physique)),
			"Cha": kernel.IntParam(int64(ch.Innate.Charisma)),
			"Wil": kernel.IntParam(int64(ch.Innate.Willpower)),
			"Lck": kernel.IntParam(int64(ch.Innate.Luck)),
		}), innerW, m.Theme.Muted)...)
		if ch.SandboxAptitudeSummary != "" {
			lines = append(lines, WrapStyledLines(ch.SandboxAptitudeSummary, innerW, m.Theme.Muted)...)
		}
		lines = append(lines, WrapStyledLines(m.trParams("ui.tui.soft_caps_line", map[string]kernel.ParamValue{
			"Edu": kernel.StrParam(fmt.Sprintf("%.0f", ch.EduSoftCap)),
			"Soc": kernel.StrParam(fmt.Sprintf("%.0f", ch.SocialSoftCap)),
		}), innerW, m.Theme.Muted)...)
	} else {
		if len(ch.AptitudeClues) > 0 {
			lines = append(lines, WrapStyledLines(kit.PickLang(ru, "Inclinations: ", "Склонности: ")+strings.Join(ch.AptitudeClues, "; "), innerW, m.Theme.Badge)...)
		}
		if ch.AboveEduSoftCap || ch.AboveSocialSoftCap {
			lines = append(lines, WrapStyledLines(kit.PickLang(ru,
				"Comfort zone passed: mastery slows naturally",
				"Выше зоны комфорта: прогресс замедляется"),

				innerW, m.Theme.Warning)...)
		}
	}
	durUnit := kit.PickLang(ru, "m", " мес.")
	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.health.header"), innerW, m.Theme.ASCII)))
	lines = append(lines, RenderWrappedKV(m.tr("ui.health.bio_age")+":", fmt.Sprintf("%.1f", ch.Health.EffectiveBioAge), innerW, m.Theme.Label, m.Theme.Value)...)
	if ch.Health.HealthcareRegimeText != "" {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.regime")+":", ch.Health.HealthcareRegimeText, innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if m.client() != nil {
		sv := m.client().QuerySecrets(m.Lang)
		if len(sv.OwnSecrets) > 0 || len(sv.ActiveOps) > 0 || sv.CounterIntelMonthsLeft > 0 {
			ciLbl := kit.PickLang(ru, "Off", "Нет")
			if sv.CounterIntelMonthsLeft > 0 {
				ciLbl = fmt.Sprintf("%d%s", sv.CounterIntelMonthsLeft, durUnit)
			}
			lines = append(lines, RenderWrappedKV(
				kit.PickLang(ru, "Exposure / Shield:", "Риск / Щит:"),
				fmt.Sprintf("%s · %s · +%d BW", sv.ExposureRiskText, ciLbl, sv.BandwidthUsed),
				innerW, m.Theme.Label, m.Theme.Warning,
			)...)
		}
	}
	if ch.Health.PaidSickTierText != "" {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.paid_sick")+":", ch.Health.PaidSickTierText, innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if ch.Health.HasAcute {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.acute")+":", fmt.Sprintf("%s (%d%s)", ch.Health.AcuteText, ch.Health.AcuteMonthsLeft, durUnit), innerW, m.Theme.Label, m.Theme.Warning)...)
	}
	if ch.Health.HasInjury {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.injury")+":", fmt.Sprintf("%s (%d%s)", ch.Health.InjuryText, ch.Health.InjuryMonthsLeft, durUnit), innerW, m.Theme.Label, m.Theme.Warning)...)
	}
	chronicsVal := m.tr("ui.health.none")
	chronicsStyle := m.Theme.Muted
	if len(ch.Health.ChronicsText) > 0 {
		chronicsVal = strings.Join(ch.Health.ChronicsText, ", ")
		chronicsStyle = m.Theme.Warning
	}
	lines = append(lines, RenderWrappedKV(m.tr("ui.health.chronics")+":", chronicsVal, innerW, m.Theme.Label, chronicsStyle)...)
	if ch.Health.AcquiredMobilityLimit {
		lines = append(lines, WrapStyledLines(m.tr("ui.health.mob_acquired"), innerW, m.Theme.Warning)...)
	}
	therapyVal := m.tr("ui.health.therapy_inactive")
	therapyStyle := m.Theme.Muted
	if ch.Health.TherapyActive {
		therapyVal = m.trParams("ui.health.therapy_active", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(ch.Health.TherapyStreakMonths)),
		})
		therapyStyle = m.Theme.Positive
	}
	lines = append(lines, RenderWrappedKV(m.tr("ui.health.therapy")+":", therapyVal, innerW, m.Theme.Label, therapyStyle)...)
	psychVal := m.tr("ui.health.therapy_inactive")
	psychSt := m.Theme.Muted
	if ch.Health.PsychMedActive {
		psychVal = fmt.Sprintf("%d%s", ch.Health.PsychMedStreakMonths, durUnit)
		psychSt = m.Theme.Positive
	}
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Psychiatric Rx:", "Препараты:"), psychVal, innerW, m.Theme.Label, psychSt)...)
	for _, hint := range ch.Health.MentalHealthHints {
		lines = append(lines, WrapStyledLines("  "+hint, innerW, m.Theme.Muted)...)
	}
	if ch.Health.SocialIsolationMonths >= 3 {
		isoTxt := fmt.Sprintf("%d%s", ch.Health.SocialIsolationMonths, durUnit)
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Social Isolation:", "Соц. изоляция:"), isoTxt, innerW, m.Theme.Label, m.Theme.Warning)...)
	}
	if ch.BucketTotalCount > 0 {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Bucket List:", "Цели жизни:"),
			fmt.Sprintf("%d/%d", ch.BucketCompletedCount, ch.BucketTotalCount),
			innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if ch.ActiveCivilCasesCount > 0 {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Civil Docket:", "Гражд. иски:"),
			fmt.Sprintf("%d/%d", ch.ActiveCivilCasesCount, sim.MaxActiveCivilCases),
			innerW, m.Theme.Label, m.Theme.Warning)...)
	}
	if ch.Health.ScreeningDamperMonths > 0 {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.screening_active")+":", fmt.Sprintf("%d%s", ch.Health.ScreeningDamperMonths, durUnit), innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if ch.Health.OnSabbatical {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.sabbatical")+":", m.trParams("ui.health.desk_on_sabbatical", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(ch.Health.SabbaticalMonthsLeft)),
		}), innerW, m.Theme.Label, m.Theme.Badge)...)
	}
	if ch.Health.OnMedicalLeave {
		lines = append(lines, RenderWrappedKV(m.tr("ui.health.medical_leave")+":", fmt.Sprintf("%s (%d%%)", m.trParams("ui.health.desk_on_medical_leave", map[string]kernel.ParamValue{
			"Months": kernel.IntParam(int64(ch.Health.MedicalLeaveMonthsLeft)),
		}), ch.Health.MedicalLeavePayPct), innerW, m.Theme.Label, m.Theme.Warning)...)
	}
	if ch.Health.OnParentalLeave {
		lines = append(lines, RenderWrappedKV(m.tr("modern.delta.parental_leave")+":", fmt.Sprintf("%d%s (%d%% %s)", ch.Health.ParentalLeaveMonthsLeft, durUnit, ch.Health.ParentalLeavePayPct, kit.PickLang(ru, "pay", "оплаты")), innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if fpOv := m.client().QueryFamilyPlanOverview(m.Lang); fpOv.IsPregnant || fpOv.TryingToConceive || fpOv.QueueSummaryText != "" {
		lines = append(lines, RenderWrappedKV(m.tr("ui.family_plan.status")+":", fpOv.StatusSummaryText, innerW, m.Theme.Label, m.Theme.Badge)...)
	}
	if estOv := m.client().QueryEstateOverview(m.Lang); estOv.ProbatePct == 2 || estOv.TermLifeActive || len(estOv.BusinessHandoverRows) > 0 || ch.FoundationActive || ch.SBLOCUsedLocal > 0 {
		estTxt := estOv.WillPresetLabel
		if estOv.TermLifeActive {
			estTxt += " · " + m.formatMoney(estOv.TermLifeFaceLocal, estOv.Currency)
		}
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Wills & Life", "Завещание")+":", estTxt, innerW, m.Theme.Label, m.Theme.Badge)...)
		if ch.FoundationActive {
			lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Foundation", "Личный фонд")+":", fmt.Sprintf("%s · %s", ch.FoundationCorpusText, ch.FoundationFocusLabel), innerW, m.Theme.Label, m.Theme.Positive)...)
		}
		if ch.SBLOCUsedLocal > 0 {
			lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Portfolio Line", "Залог портфеля")+":", fmt.Sprintf("%s (%.1f%%)", ch.SBLOCUsedText, ch.SBLOCLTVPct), innerW, m.Theme.Label, m.Theme.Warning)...)
		}
	}
	if ch.ParentCareMode != "" && ch.ParentCareMode != sim.ParentCareNone && ch.ParentCareText != "" {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Parent Care:", "Уход за род.:"), ch.ParentCareText, innerW, m.Theme.Label, m.Theme.Badge)...)
	}
	petsVal := m.tr("ui.health.none")
	petsStyle := m.Theme.Muted
	if len(ch.Health.Pets) > 0 {
		petParts := make([]string, 0, len(ch.Health.Pets))
		for _, p := range ch.Health.Pets {
			extra := []string{p.SpeciesText}
			if p.OriginText != "" {
				extra = append(extra, p.OriginText)
			}
			extra = append(extra, fmt.Sprintf("%.0f%%", p.Health))
			if p.TherapyCertified {
				extra = append(extra, kit.PickLang(ru, "Therapy", "Терапия"))
			}
			if p.ShowAwards > 0 {
				extra = append(extra, fmt.Sprintf("%s %d", kit.PickLang(ru, "Awards", "Наград"), p.ShowAwards))
			}
			petParts = append(petParts, fmt.Sprintf("%s (%s)", p.Name, strings.Join(extra, ", ")))
		}
		petsVal = strings.Join(petParts, ", ")
		petsStyle = m.Theme.Badge
	} else if ch.AgeYears >= 16 {
		petsVal = kit.PickLang(ru, "None ([/: Actions Hub -> Pets])", "Нет ([/: Центр действий -> Питомцы])")
	}
	lines = append(lines, RenderWrappedKV(m.tr("ui.health.pets")+":", petsVal, innerW, m.Theme.Label, petsStyle)...)

	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.habits.header"), innerW, m.Theme.ASCII)))
	yc := ch.Health.YouthConduct
	if len(ch.Health.Habits) == 0 && (ch.AgeYears >= 18 && yc.TruancyScore == 0 && yc.BadCompanyLevel == 0 && yc.DelinquencyCount == 0) {
		lines = append(lines, RenderWrappedKV(m.tr("ui.habits.title")+":", m.tr("ui.habits.clean"), innerW, m.Theme.Label, m.Theme.Muted)...)
	} else {
		if len(ch.Health.Habits) == 0 {
			lines = append(lines, RenderWrappedKV(m.tr("ui.habits.title")+":", m.tr("ui.habits.clean"), innerW, m.Theme.Label, m.Theme.Muted)...)
		} else {
			for _, hb := range ch.Health.Habits {
				val := hb.StageText
				st := m.Theme.Warning
				if hb.Stage == "in_remission" {
					st = m.Theme.Positive
					val = m.trParams("ui.habits.sober_months", map[string]kernel.ParamValue{
						"Months": kernel.IntParam(int64(hb.MonthsSober)),
					})
					if hb.Withdrawal > 0 {
						val += " · " + m.trParams("ui.habits.withdrawal", map[string]kernel.ParamValue{
							"Months": kernel.IntParam(int64(hb.Withdrawal)),
						})
					}
					if hb.RehabBoost {
						val += " · " + m.tr("ui.habits.rehab_boost")
					}
				}
				lines = append(lines, RenderWrappedKV(hb.KindText+":", val, innerW, m.Theme.Label, st)...)
			}
		}
		if ch.Health.InRehab {
			lines = append(lines, RenderWrappedKV(m.tr("ui.cmd.rehab_program")+":", fmt.Sprintf("%d%s", ch.Health.RehabMonthsLeft, durUnit), innerW, m.Theme.Label, m.Theme.Positive)...)
		}
		if ch.AgeYears < 18 || yc.TruancyScore > 0 || yc.BadCompanyLevel > 0 || yc.DelinquencyCount > 0 {
			ycVal := fmt.Sprintf("%s %.0f%% · %s %d · %s %d",
				m.tr("ui.habits.truancy"), yc.TruancyScore,
				m.tr("ui.habits.bad_company"), yc.BadCompanyLevel,
				m.tr("ui.habits.strikes"), yc.DisciplinaryStrikes)
			lines = append(lines, RenderWrappedKV(m.tr("ui.habits.youth_conduct")+":", ycVal, innerW, m.Theme.Label, m.Theme.Warning)...)
		}
	}

	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.hobbies.header"), innerW, m.Theme.ASCII)))
	hbView := ch.Hobbies
	if len(hbView.Active) == 0 && len(hbView.Archived) == 0 && hbView.PublishedWorks == 0 && hbView.CompetitionMedals == 0 && hbView.ScholarshipPct == 0 && hbView.ProAthletePeakRung == 0 {
		lines = append(lines, RenderWrappedKV(m.tr("ui.hobbies.title")+":", m.tr("ui.hobbies.none"), innerW, m.Theme.Label, m.Theme.Muted)...)
	} else {
		bwUnit := m.tr("ui.hobbies.bw_unit")
		for _, hb := range hbView.Active {
			val := fmt.Sprintf("%s · %.0f · %d %s", hb.TierText, hb.Skill, hb.BandwidthCost, bwUnit)
			st := m.Theme.Positive
			if hb.InjuryPaused {
				val = fmt.Sprintf("%s · %.0f · %s", hb.TierText, hb.Skill, m.tr("ui.hobbies.paused_injury"))
				st = m.Theme.Warning
			}
			lines = append(lines, RenderWrappedKV(hb.DisciplineText+":", val, innerW, m.Theme.Label, st)...)
		}
		for _, hb := range hbView.Archived {
			val := fmt.Sprintf("%s · %s · %.0f", m.tr("ui.hobbies.archived"), hb.TierText, hb.Skill)
			lines = append(lines, RenderWrappedKV(hb.DisciplineText+":", val, innerW, m.Theme.Label, m.Theme.Muted)...)
		}
		pathParts := []string{
			m.trParams("ui.hobbies.pathway_summary", map[string]kernel.ParamValue{
				"Works":  kernel.IntParam(int64(hbView.PublishedWorks)),
				"Medals": kernel.IntParam(int64(hbView.CompetitionMedals)),
			}),
		}
		if hbView.ScholarshipPct > 0 {
			pathParts = append(pathParts, m.trParams("ui.hobbies.scholarship", map[string]kernel.ParamValue{
				"Pct": kernel.IntParam(int64(hbView.ScholarshipPct)),
			}))
		}
		if hbView.ProAthletePeakRung > 0 {
			pathParts = append(pathParts, m.trParams("ui.hobbies.pro_peak", map[string]kernel.ParamValue{
				"Rung": kernel.IntParam(int64(hbView.ProAthletePeakRung)),
			}))
		}
		lines = append(lines, RenderWrappedKV(m.tr("ui.hobbies.title")+":", strings.Join(pathParts, " · "), innerW, m.Theme.Label, m.Theme.Badge)...)
		if hbView.MonthlyCreativeRoyaltyLocal > 0 && hbView.MonthlyCreativeRoyaltyText != "" {
			perMo := "/mo"
			if m.Lang == "ru" {
				perMo = "/мес."
			}
			lines = append(lines, RenderWrappedKV(m.tr("modern.delta.royalty")+":", hbView.MonthlyCreativeRoyaltyText+perMo, innerW, m.Theme.Label, m.Theme.Positive)...)
		}
	}

	vs := m.client().QueryVitalStatus(m.Lang)
	perMo := kit.PickLang(ru, "/mo", "/мес.")
	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Vital Causality", "Причинность состояния"), innerW, m.Theme.ASCII)))
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Health:", "Здоровье:"),
		fmt.Sprintf("%.0f -> %.0f (%+.2f%s)", vs.HealthBase, vs.HealthEffective, vs.HealthNetMonthly, perMo),
		innerW, m.Theme.Label, m.Theme.Value)...)
	for i := 0; i < len(vs.HealthDrivers) && i < 3; i++ {
		d := vs.HealthDrivers[i]
		if d.Unit == "mult" {
			lines = append(lines, WrapStyledLines(fmt.Sprintf("  %.2fx %s", d.Delta, d.Label), innerW, m.Theme.Muted)...)
		} else {
			lines = append(lines, WrapStyledLines(fmt.Sprintf("  %+.2f%s %s", d.Delta, perMo, d.Label), innerW, m.Theme.Muted)...)
		}
	}
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Stress:", "Стресс:"),
		fmt.Sprintf("%.0f -> %s %.0f", vs.StressEffective, kit.PickLang(ru, "Eq.", "Равн."), vs.StressEquilibrium),
		innerW, m.Theme.Label, m.Theme.Value)...)
	for i := 0; i < len(vs.StressDrivers) && i < 3; i++ {
		d := vs.StressDrivers[i]
		lines = append(lines, WrapStyledLines(fmt.Sprintf("  %+.1f %s", d.Delta, d.Label), innerW, m.Theme.Muted)...)
	}
	bwSt := m.Theme.Value
	if vs.BandwidthHeadroom < 0 {
		bwSt = m.Theme.Negative
	}
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Bandwidth:", "Нагрузка:"),
		fmt.Sprintf("%d/%d (%s %d)", vs.BandwidthUsed, vs.BandwidthCap, kit.PickLang(ru, "Strain", "Штамм"), vs.StrainLevel),
		innerW, m.Theme.Label, bwSt)...)
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Efficiency:", "Эффективность:"),
		fmt.Sprintf("%.2fx", vs.EfficiencyMult),
		innerW, m.Theme.Label, m.Theme.Badge)...)
	if vs.HasHomeMedicalMonitor {
		lines = append(lines, WrapStyledLines("  "+kit.PickLang(ru, "Home Monitor active", "Меднабор активен"), innerW, m.Theme.Positive)...)
	}

	stats := []struct {
		id kernel.StatID
		en string
		ru string
	}{
		{"core:stat:education", "Education", "Образование"},
		{"core:stat:reputation", "Reputation", "Репутация"},
	}
	for _, st := range stats {
		insp := m.client().InspectActorStat(m.Lang, st.id)
		lbl := st.en
		if m.Lang == "ru" {
			lbl = st.ru
		}
		lines = append(lines, RenderWrappedKV(lbl+":", fmt.Sprintf("%.0f -> %.0f", insp.Base, insp.Effective), innerW, m.Theme.Label, m.Theme.Value)...)
		var modItems []string
		for _, mod := range insp.Modifiers {
			opStr := fmt.Sprintf("%+.1f", mod.Value)
			if mod.Op == kernel.ModMul {
				opStr = fmt.Sprintf("%+.0f%%", mod.Value*100)
			}
			modItems = append(modItems, fmt.Sprintf("%s %s", opStr, mod.SourceText))
		}
		if len(modItems) > 0 {
			lines = append(lines, NewStyledList(modItems, max(innerW-2, 12), m.Theme, m.Theme.Badge, m.Theme.Muted)...)
		}
	}
	lines = append(lines, WrapStyledLines(kit.PickLang(ru, "[W: Full Status Diagnostics]", "[W: Полная диагностика]"), innerW, m.Theme.Badge)...)

	mobOv := m.client().QueryMobilityOverview(m.Lang, "")
	lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Mobility & Languages", "Визы и языки"), innerW, m.Theme.ASCII)))
	passVal := "—"
	if len(mobOv.Passports) > 0 {
		passVal = strings.Join(mobOv.Passports, ", ")
	}
	lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Passports:", "Паспорта:"), passVal, innerW, m.Theme.Label, m.Theme.Value)...)
	if ch.TripsTaken > 0 || len(ch.VisitedISO3s) > 0 {
		stamps := "—"
		if len(ch.VisitedISO3s) > 0 {
			stamps = strings.Join(ch.VisitedISO3s, ", ")
		}
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Travel Stamps:", "Штампы в паспорте:"), fmt.Sprintf("%d · %s", ch.TripsTaken, stamps), innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if mobOv.TaxResidencyISO3 != "" {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Tax Residency:", "Налог. резд.:"), mobOv.TaxResidencyISO3, innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if len(mobOv.ActiveVisas) > 0 {
		vp := make([]string, 0, len(mobOv.ActiveVisas))
		for _, av := range mobOv.ActiveVisas {
			vp = append(vp, fmt.Sprintf("%s:%s", av.CountryISO3, av.KindText))
		}
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Active Visas:", "Активные визы:"), strings.Join(vp, ", "), innerW, m.Theme.Label, m.Theme.Badge)...)
	}
	if len(mobOv.Languages) > 0 {
		maxLangs := min(len(mobOv.Languages), 4)
		lp := make([]string, 0, maxLangs)
		for i := 0; i < maxLangs; i++ {
			lr := mobOv.Languages[i]
			lp = append(lp, fmt.Sprintf("%s %s (%.0f%%)", lr.Name, lr.CEFR, lr.Fluency))
		}
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Languages:", "Языки:"), strings.Join(lp, " · "), innerW, m.Theme.Label, m.Theme.Value)...)
	}
	if mobOv.ActiveCourseLangName != "" {
		lines = append(lines, RenderWrappedKV(kit.PickLang(ru, "Course:", "Курс:"), mobOv.ActiveCourseLangName, innerW, m.Theme.Label, m.Theme.Positive)...)
	}
	if m.client() != nil {
		tv := m.client().QueryTypology(m.Lang)
		if tv.ArchetypeCode != "" {
			bSt := m.Theme.Badge
			if !m.Theme.ASCII && tv.Palette.DarkPrimary != "" {
				bSt = lipgloss.NewStyle().Foreground(lipgloss.Color(tv.Palette.DarkPrimary)).Bold(true)
			}
			badge := tv.TUIBadge
			if m.Theme.ASCII {
				badge = tv.ArchetypeCode
			}
			lines = append(lines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.typology.title"), innerW, m.Theme.ASCII)))
			typLine := fmt.Sprintf("%s %s · %s", badge, tv.ArchetypeCode, tv.ArchetypeName)
			lines = append(lines, WrapStyledLines(typLine, innerW, bSt)...)
		}
	}
	return lines
}

func formatItemSlotLabel(slot string, ru bool) string {
	return localizedItemSlot(slot, ru)
}

func livingStatusRU(gender string, alive bool) string {
	switch gender {
	case "woman":
		if alive {
			return "Жива"
		}
		return "Умерла"
	case "non_binary":
		if alive {
			return "Живы"
		}
		return "Умерли"
	default:
		if alive {
			return "Жив"
		}
		return "Умер"
	}
}

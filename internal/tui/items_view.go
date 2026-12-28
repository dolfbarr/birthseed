package tui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

var storeAisleCycle = []string{
	"",
	"tech_office",
	"mobility",
	"home_appliances",
	"personal_luxury",
	"hobby_fitness",
	"ultra_luxury",
}

func (m *Model) filteredStoreCatalog(items sim.ItemsView) []sim.CatalogItemRow {
	if m.ItemAisleFilter == "" {
		return items.Catalog
	}
	out := make([]sim.CatalogItemRow, 0, len(items.Catalog))
	for _, c := range items.Catalog {
		if c.StoreAisle == m.ItemAisleFilter {
			out = append(out, c)
		}
	}
	return out
}

func (m *Model) storeAisleLabel(aisle string) string {
	switch aisle {
	case "tech_office", "mobility", "home_appliances", "personal_luxury", "hobby_fitness", "ultra_luxury":
		return m.tr("ui.items.aisle." + aisle)
	default:
		return m.tr("ui.items.aisle.all")
	}
}

func (m *Model) storeAislePillLabel(aisle string, compact, ru bool) string {
	if !compact {
		return m.storeAisleLabel(aisle)
	}
	switch aisle {
	case "tech_office":
		return kit.PickLang(ru, "Tech", "Техн.")
	case "mobility":
		return kit.PickLang(ru, "Mob.", "Авто")
	case "home_appliances":
		return kit.PickLang(ru, "Home", "Дом")
	case "personal_luxury":
		return kit.PickLang(ru, "Lux", "Люкс")
	case "hobby_fitness":
		return kit.PickLang(ru, "Hobby", "Хобби")
	case "ultra_luxury":
		return kit.PickLang(ru, "Ultra", "Ультра")
	default:
		return kit.PickLang(ru, "All", "Все")
	}
}

func (m *Model) formatItemSlot(slot string) string {
	if slot == "" {
		return ""
	}
	k := "ui.tui.slot." + slot
	if tr := m.tr(k); tr != "" && tr != k && !strings.HasPrefix(tr, "[missing:") {
		return tr
	}
	return localizedItemSlot(slot, m.Lang == "ru")
}

func localizedItemSlot(slot string, ru bool) string {
	switch slot {
	case "computer":
		return kit.PickLang(ru, "Computer", "Компьютер")
	case "furniture":
		return kit.PickLang(ru, "Workspace", "Рабочее место")
	case "phone":
		return kit.PickLang(ru, "Phone", "Смартфон")
	case "micro_mobility":
		return kit.PickLang(ru, "Micro-mobility", "Микромобильность")
	case "transport":
		return kit.PickLang(ru, "Transport", "Транспорт")
	case "appliance":
		return kit.PickLang(ru, "Appliance", "Техника")
	case "utility":
		return kit.PickLang(ru, "Power", "Энергосеть")
	case "climate":
		return kit.PickLang(ru, "Climate", "Климат")
	case "wardrobe":
		return kit.PickLang(ru, "Wardrobe", "Гардероб")
	case "luxury_watch":
		return kit.PickLang(ru, "Watch", "Часы")
	case "art_collection":
		return kit.PickLang(ru, "Fine Art", "Искусство")
	case "fitness_gear":
		return kit.PickLang(ru, "Fitness Gear", "Спортивный инвентарь")
	case "arts_gear":
		return kit.PickLang(ru, "Arts & Studio", "Творчество и студия")
	case "maker_gear":
		return kit.PickLang(ru, "Maker Lab", "Мастерская")
	case "transit_pass":
		return kit.PickLang(ru, "Transit Pass", "Проездной")
	case "health_plan":
		return kit.PickLang(ru, "Health Plan", "Медстраховка")
	case "coaching":
		return kit.PickLang(ru, "Coaching", "Коучинг")
	case "legal_retainer":
		return kit.PickLang(ru, "Legal Counsel", "Юр. защита")
	case "property_ins":
		return kit.PickLang(ru, "Home Insurance", "Страховка жилья")
	case "life_ins":
		return kit.PickLang(ru, "Life Insurance", "Страхование жизни")
	case "home_gym":
		return kit.PickLang(ru, "Home Gym", "Домашний зал")
	case "air_water_filter":
		return kit.PickLang(ru, "Air & Water", "Фильтрация")
	case "home_security":
		return kit.PickLang(ru, "Home Security", "Охрана дома")
	case "sleep_system":
		return kit.PickLang(ru, "Sleep Recovery", "Система сна")
	case "home_medical":
		return kit.PickLang(ru, "Home Medical", "Медмониторинг")
	case "ev_charger":
		return kit.PickLang(ru, "EV Charging", "Зарядка и АКБ")
	case "wine_cellar":
		return kit.PickLang(ru, "Wine Cellar", "Винный погреб")
	case "collector_car":
		return kit.PickLang(ru, "Collector Car", "Ретро-авто")
	case "marine_vessel":
		return kit.PickLang(ru, "Marine Vessel", "Судно / Яхта")
	case "aircraft":
		return kit.PickLang(ru, "Aviation", "Авиация")
	case "gym_club":
		return kit.PickLang(ru, "Athletic Club", "Фитнес-клуб")
	case "personal_trainer":
		return kit.PickLang(ru, "Trainer & Diet", "Тренер и питание")
	case "domestic_staff":
		return kit.PickLang(ru, "Domestic Staff", "Домашний персонал")
	case "concierge_medicine":
		return kit.PickLang(ru, "Concierge Care", "Консьерж-медицина")
	case "private_security":
		return kit.PickLang(ru, "Security Detail", "Личная охрана")
	case "wealth_manager":
		return kit.PickLang(ru, "Wealth Manager", "Управляющий капиталом")
	case "martial_arts_gear":
		return kit.PickLang(ru, "Martial Arts Gear", "Экипировка единоборств")
	case "camera_gear":
		return kit.PickLang(ru, "Photography Gear", "Фототехника")
	case "garden_gear":
		return kit.PickLang(ru, "Garden & Greenhouse", "Сад и теплица")
	case "sailing_craft":
		return kit.PickLang(ru, "Sailing Craft", "Парусное судно")
	default:
		return slot
	}
}

func (m *Model) cycleStoreAisleFilter() {
	idx := 0
	for i, a := range storeAisleCycle {
		if a == m.ItemAisleFilter {
			idx = i
			break
		}
	}
	m.ItemAisleFilter = storeAisleCycle[(idx+1)%len(storeAisleCycle)]
	m.ItemCatalogCursor = 0
}

// RenderItemsTab renders Surface 1 (My Stuff, Real Estate & Consumer Store) inside Career & Money:
// Left: Owned Gear (Slot/Resale), Homes & compact Plans strip; Right: Aisle-filtered Consumer Store.
func (m *Model) RenderItemsTab(items sim.ItemsView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	catalog := m.filteredStoreCatalog(items)
	m.ItemCatalogCursor = kit.ClampInt(m.ItemCatalogCursor, 0, max(len(catalog)-1, 0))
	selectedCanBuy := false
	selectedCanLoan := false
	if m.ItemCatalogCursor < len(catalog) {
		sel := catalog[m.ItemCatalogCursor]
		selectedCanLoan = sel.CanAutoFinance
		req := sel.PriceLocal
		if sel.CanAutoFinance && m.ItemFinanceAuto {
			req, _ = kernel.MulDiv(sel.PriceLocal, 20, 100)
		}
		selectedCanBuy = !sel.AlreadyOwned && !sel.EligibilityBlocked && items.CashLocal >= req
	}
	aisleLabel := m.storeAisleLabel(m.ItemAisleFilter)
	buyBtn := kit.PickLang(ru, "[Enter: Buy]", "[Enter: Купить]")
	aisleBtn := fmt.Sprintf("[A: %s]", aisleLabel)
	loanBtn := kit.PickLang(ru, "[F: Loan Off]", "[F: Кредит Выкл]")
	if m.ItemFinanceAuto {
		loanBtn = kit.PickLang(ru, "[F: Auto Loan]", "[F: Автокредит]")
	}
	mortBtn := kit.PickLang(ru, "[M: Property]", "[M: Объект]")
	houseBtn := kit.PickLang(ru, "[H: Housing]", "[H: Жильё]")
	credBtn := kit.PickLang(ru, "[C: Credit]", "[C: Займы]")
	plansBtn := m.tr("ui.items.plans_btn")
	heirloomBtn := kit.PickLang(ru, "[D: Heirloom]", "[D: Реликвия]")
	sellBtn := kit.PickLang(ru, "[S: Sell]", "[S: Продать]")
	rentBtn := kit.PickLang(ru, "[R: Rent/Own]", "[R: Сдать/дом]")
	if compact {
		buyBtn = kit.PickLang(ru, "[Enter:Buy]", "[Ent:Куп.]")
		aisleBtn = fmt.Sprintf("[A:%s]", TruncateTail(aisleLabel, 8, m.Theme.ASCII))
		loanBtn = kit.PickLang(ru, "[F:Loan]", "[F:Кред.]")
		mortBtn = kit.PickLang(ru, "[M:Prop]", "[M:Жильё]")
		houseBtn = kit.PickLang(ru, "[H:Rent]", "[H:Аренда]")
		credBtn = kit.PickLang(ru, "[C:Debt]", "[C:Долг]")
		plansBtn = kit.PickLang(ru, "[P:Plans]", "[P:План]")
		sellBtn = kit.PickLang(ru, "[S:Sell]", "[S:Прод.]")
		rentBtn = kit.PickLang(ru, "[R:Use]", "[R:Реж.]")
	}
	anyMortgageReady := false
	if items.HomeQuote != nil {
		for _, pr := range items.HomeQuote.Presets {
			if pr.Preview.Valid {
				anyMortgageReady = true
				break
			}
		}
	}
	mortStyle := m.Theme.Warning
	if anyMortgageReady {
		mortStyle = m.Theme.Positive
	}
	plansStyle := m.Theme.Badge
	if items.ActivePlansCount > 0 {
		plansStyle = m.Theme.Positive
	}
	btnSep := "  "
	if compact {
		btnSep = " "
	}
	sepW := ansi.StringWidth(btnSep)
	var barParts []string
	ax := 0
	addBtn := func(txt string, style lipgloss.Style, fn func(*Model) tea.Cmd) {
		barParts = append(barParts, style.Render(txt))
		bw := ansi.StringWidth(txt)
		if fn != nil && ax < width {
			m.addHit(ax, topY, min(ax+bw-1, width-1), topY, fn)
		}
		ax += bw + sepW
	}
	if selectedCanBuy {
		addBtn(buyBtn, m.Theme.Positive, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("b"); return cmd })
	} else {
		addBtn(disabledBtnLabel(buyBtn), m.Theme.Locked, nil)
	}
	addBtn(aisleBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("a"); return cmd })
	if selectedCanLoan || m.ItemFinanceAuto {
		st := m.Theme.Badge
		if m.ItemFinanceAuto {
			st = m.Theme.Positive
		}
		addBtn(loanBtn, st, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("f"); return cmd })
	}
	if items.HomeQuote != nil {
		addBtn(mortBtn, mortStyle, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("m"); return cmd })
	}
	addBtn(houseBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenHousingModal(); return nil })
	addBtn(credBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.OpenCreditModal(); return nil })
	addBtn(plansBtn, plansStyle, func(mod *Model) tea.Cmd { mod.OpenPlansModal(); return nil })
	if !compact && len(items.OwnedItems) > 0 {
		addBtn(heirloomBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("d"); return cmd })
	}
	if len(items.OwnedItems) > 0 || len(items.OwnedProperties) > 0 {
		addBtn(sellBtn, m.Theme.Warning, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("s"); return cmd })
	}
	if len(items.OwnedProperties) > 0 {
		addBtn(rentBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { _, cmd := mod.handleItemsKey("r"); return cmd })
	}
	hint := ClampLine(strings.Join(barParts, btnSep), width)

	panelH := max(bodyHeight-1, 8)
	buildOwned := func(innerW, innerH int) ([]string, []clickRegion, int) {
		ownedTitle := kit.PickLang(ru, "Your Owned Gear & Homes", "Ваши вещи и жильё")
		if len(items.OwnedItems) > 0 {
			ownedTitle = kit.PickLang(ru, "Owned Gear & Homes ([D] Heirloom)", "Ваши вещи и жильё ([D] Реликвия)")
		}
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(ownedTitle, innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		totalOwned := len(items.OwnedItems) + len(items.OwnedProperties)
		m.ItemOwnedCursor = kit.ClampInt(m.ItemOwnedCursor, 0, max(totalOwned-1, 0))

		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if c := m.client(); c != nil {
				gv := c.QueryGarage(m.Lang)
				ageSummary := m.trParams("ui.garage.driving_ages", map[string]kernel.ParamValue{
					"CarAge":   kernel.IntParam(int64(gv.MinCarLicenseAge)),
					"MopedAge": kernel.IntParam(int64(gv.MinMopedLicenseAge)),
				})
				if len(gv.Vehicles) > 0 {
					v0 := gv.Vehicles[0]
					vehLine := fmt.Sprintf("%s %d/%d · %s %.0f%% T%d · %s",
						m.tr("ui.garage.summary_label"), gv.VehicleCount, gv.MaxVehicles,
						v0.Name, v0.Condition, v0.TuningTier, ageSummary)
					b = append(b, WrapStyledLines(vehLine, w, m.Theme.Badge)...)
					btnLine := fmt.Sprintf("%s %s %s %s",
						m.tr("ui.garage.btn_tune"), m.tr("ui.garage.btn_maint"),
						m.tr("ui.garage.btn_circuit"), m.tr("ui.garage.btn_tradein"))
					b = append(b, WrapStyledLines(btnLine, w, m.Theme.Muted)...)
				} else {
					b = append(b, WrapStyledLines(fmt.Sprintf("%s: %s", m.tr("ui.garage.summary_label"), ageSummary), w, m.Theme.Muted)...)
				}
			}
			if len(items.OwnedItems) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No gear owned yet — browse the Store aisles on the right.", "Вещей пока нет — выберите товар справа."), w, m.Theme.Muted)...)
			}
			for i, it := range items.OwnedItems {
				prefix := "  "
				if !m.ItemsFocusCatalog && i == m.ItemOwnedCursor {
					prefix = "> "
				}
				var detailParts []string
				if it.Slot != "" {
					detailParts = append(detailParts, m.formatItemSlot(it.Slot))
				}
				if it.ResaleText != "" && it.ResaleLocal > 0 {
					resale := fmt.Sprintf("%s %s", m.tr("ui.items.resale_label"), it.ResaleText)
					if it.AppreciationPct > 0 {
						resale += fmt.Sprintf(" (+%.0f%%)", it.AppreciationPct*100)
					}
					detailParts = append(detailParts, resale)
				} else {
					detailParts = append(detailParts, it.PriceText)
				}
				if it.UpkeepText != "" {
					detailParts = append(detailParts, fmt.Sprintf("%s %s", m.tr("ui.items.upkeep_label"), it.UpkeepText))
				}
				if it.UpkeepLapsed {
					detailParts = append(detailParts, m.tr("ui.badge.lapsed"))
				}
				if it.IsHeirloom {
					detailParts = append(detailParts, fmt.Sprintf(kit.PickLang(ru, "[Heirloom Gen %d]", "[Реликвия Пок. %d]"), max(it.HeirloomGenCount, 1)))
				}
				st := m.Theme.Value
				if !m.ItemsFocusCatalog && i == m.ItemOwnedCursor {
					st = m.Theme.Selected
				} else if it.UpkeepLapsed {
					st = m.Theme.Warning
				}
				y1 := len(b)
				idxCopy := i
				for _, wl := range WrapPlain(fmt.Sprintf("%s[%s] %s · %s", prefix, it.CategoryText, it.Name, strings.Join(detailParts, " · ")), w) {
					b = append(b, st.Render(wl))
				}
				if it.BonusesText != "" {
					b = append(b, WrapStyledLines("    "+it.BonusesText, w, m.Theme.Positive)...)
				}
				y2 := len(b) - 1
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.ItemsFocusCatalog = false
							mod.ItemOwnedCursor = idxCopy
							return nil
						},
					})
				}
			}

			star := "★ "
			if m.Theme.ASCII {
				star = "* "
			}
			hasPrimaryHome := false
			for _, prop := range items.OwnedProperties {
				if prop.IsPrimary {
					hasPrimaryHome = true
					break
				}
			}
			homeHdr := kit.PickLang(ru, "Homes & Real Estate (Renting)", "Недвижимость (Аренда)")
			if hasPrimaryHome {
				homeHdr = fmt.Sprintf(kit.PickLang(ru, "Homes & Real Estate (%sHome)", "Недвижимость (%sНаш дом)"), star)
			}
			if len(b) > 0 {
				b = append(b, "")
			}
			b = append(b, m.Theme.SectionHeader.Render(TruncateTail(homeHdr, w, m.Theme.ASCII)))
			for j, prop := range items.OwnedProperties {
				idx := len(items.OwnedItems) + j
				prefix := "  "
				if !m.ItemsFocusCatalog && idx == m.ItemOwnedCursor {
					prefix = "> "
				}
				mode := star + kit.PickLang(ru, "Home", "Наш дом")
				switch {
				case prop.RenovationMonthsLeft > 0:
					mode = fmt.Sprintf(kit.PickLang(ru, "Renovating %dm->L%d", "Ремонт %dм->L%d"), prop.RenovationMonthsLeft, prop.PendingRenovationLevel)
				case prop.TenantEvictionActive:
					mode = kit.PickLang(ru, "Eviction", "Выселение")
				case prop.OccupiedByBizName != "":
					mode = fmt.Sprintf("%s (%s)", kit.PickLang(ru, "CRE Biz", "Под бизнес"), prop.OccupiedByBizName)
				case prop.UseMode == sim.PropUseVacation:
					if prop.ManagedByAgency {
						mode = kit.PickLang(ru, "Short-Stay", "Посуточная")
					} else {
						mode = kit.PickLang(ru, "Private Retreat", "Личная дача")
					}
				case !prop.IsPrimary:
					if prop.VacantMonths > 0 {
						mode = fmt.Sprintf("%s (%s %dm)", kit.PickLang(ru, "Vacant", "Простой"), kit.PickLang(ru, "vac.", "мес."), prop.VacantMonths)
					} else {
						mode = kit.PickLang(ru, "Rented Out", "Сдаётся в аренду")
					}
				}
				nameWithCity := prop.Name
				if prop.CityName != "" && !strings.Contains(prop.Name, prop.CityName) {
					if prop.IsForeign && prop.CountryISO3 != "" {
						nameWithCity = fmt.Sprintf("%s (%s, %s)", prop.Name, prop.CityName, prop.CountryISO3)
					} else {
						nameWithCity = fmt.Sprintf("%s (%s)", prop.Name, prop.CityName)
					}
				} else if prop.IsForeign && prop.CountryISO3 != "" {
					nameWithCity = fmt.Sprintf("%s (%s)", prop.Name, prop.CountryISO3)
				}
				metaParts := []string{prop.ValueText}
				if prop.FloorAreaText != "" {
					metaParts = append(metaParts, prop.FloorAreaText)
				}
				if prop.PropertyTierText != "" {
					metaParts = append(metaParts, prop.PropertyTierText)
				}
				metaParts = append(metaParts, fmt.Sprintf("%.0f%% L%d", prop.Condition, prop.RenovationLevel))
				if prop.TotalUnits > 1 {
					metaParts = append(metaParts, fmt.Sprintf(kit.PickLang(ru, "%d/%du", "%d/%d кв."), prop.OccupiedUnits, prop.TotalUnits))
				}
				if prop.CoOwnerName != "" {
					metaParts = append(metaParts, fmt.Sprintf(kit.PickLang(ru, "Joint %.0f%%", "Совм. %.0f%%"), prop.CoOwnerSharePct))
				}
				if prop.GoldenVisaAsset {
					metaParts = append(metaParts, kit.PickLang(ru, "Golden Visa", "Золотая виза"))
				}
				if prop.RezonedBonusPct > 0 {
					metaParts = append(metaParts, fmt.Sprintf(kit.PickLang(ru, "Rezoned +%d%%", "Резонинг +%d%%"), prop.RezonedBonusPct))
				}
				if prop.DistressedPurchase && prop.RenovationLevel == 0 && prop.PendingRenovationLevel == 0 {
					metaParts = append(metaParts, kit.PickLang(ru, "Fixer", "Под ремонт"))
				}
				if prop.LoanRemainingText != "" {
					metaParts = append(metaParts, fmt.Sprintf("%s %s", kit.PickLang(ru, "Debt", "Долг"), prop.LoanRemainingText))
				}
				metaParts = append(metaParts, mode)
				st := m.Theme.Value
				if !m.ItemsFocusCatalog && idx == m.ItemOwnedCursor {
					st = m.Theme.Selected
				} else if prop.IsPrimary {
					st = m.Theme.Positive
				}
				y1 := len(b)
				for _, wl := range WrapPlain(fmt.Sprintf("%s%s · %s", prefix, nameWithCity, strings.Join(metaParts, " · ")), w) {
					b = append(b, st.Render(wl))
				}
				y2 := len(b) - 1
				idxCopy := idx
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.ItemsFocusCatalog = false
							mod.ItemOwnedCursor = idxCopy
							return nil
						},
					})
				}
			}
			if len(items.OwnedProperties) > 0 {
				propOps := kit.PickLang(ru, "[R: Use/Rent] [X: Repair] [U: Renovate] [K: Rent Ask]", "[R: Режим] [X: Ремонт] [U: Реновация] [K: Аренда %]")
				b = append(b, m.Theme.Muted.Render(TruncateTail("  "+propOps, w, m.Theme.ASCII)))
			}
			if items.HomeQuote != nil && len(items.HomeQuote.Presets) > 0 {
				q := items.HomeQuote
				p0 := q.Presets[0]
				badge := p0.Preview.BadgeText
				ctaFull := fmt.Sprintf("+ %s · %s (%s · %s · 20%% %s)",
					kit.PickLang(ru, "Buy Home", "Купить жильё"),
					q.CityName, q.PurchasePriceText, q.FloorAreaText, p0.DownPaymentText)
				if badge != "" {
					ctaFull += " " + badge
				}
				ctaStyle := m.Theme.Badge
				if anyMortgageReady {
					ctaStyle = m.Theme.Positive
				}
				y1 := len(b)
				for _, wl := range WrapPlain(ctaFull, w) {
					b = append(b, ctaStyle.Render(wl))
				}
				y2 := len(b) - 1
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.OpenMortgageModal(); return nil },
					})
				}
			}

			// Compact Plans & Insurance summary strip at bottom of owned pane.
			monthlyTxt := items.ActivePlansMonthlyText
			if monthlyTxt == "" {
				monthlyTxt = m.formatMoney(0, items.CashCurrency)
			}
			stripTxt := m.trParams("ui.items.plans_strip", map[string]kernel.ParamValue{
				"Active":  kernel.IntParam(int64(items.ActivePlansCount)),
				"Monthly": kernel.StrParam(monthlyTxt),
			}) + "  [P]"
			if len(b) > 0 {
				b = append(b, "")
			}
			y1 := len(b)
			for _, wl := range WrapPlain(stripTxt, w) {
				b = append(b, plansStyle.Render(wl))
			}
			y2 := len(b) - 1
			for ly := y1; ly <= y2; ly++ {
				hits = append(hits, PaneHit{
					LineIdx: ly, X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenPlansModal(); return nil },
				})
			}
			return b, hits
		}

		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "items_owned",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("items_owned"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("items_owned", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	type pillHit struct {
		x1, x2 int
		relY   int
		aisle  string
	}
	var aisleHits []pillHit
	buildCatalog := func(innerW, innerH int) ([]string, []clickRegion, int, int, int) {
		aisleHits = aisleHits[:0]
		m.ItemCatalogCursor = kit.ClampInt(m.ItemCatalogCursor, 0, max(len(catalog)-1, 0))
		catPos := ""
		if len(catalog) > 0 {
			catPos = fmt.Sprintf(" %d/%d", m.ItemCatalogCursor+1, len(catalog))
		}
		headerLines := []string{
			m.Theme.PanelTitle.Render(TruncateTail(fmt.Sprintf("%s%s (%s: %s)",
				m.tr("ui.items.store_title"), catPos,
				kit.PickLang(ru, "Cash", "Деньги"),
				m.formatMoney(items.CashLocal, items.CashCurrency)), innerW, m.Theme.ASCII)),
		}

		// Clickable aisle pill bar inside Store panel (concise labels on standard widths, wrap instead of dropping).
		var pills []string
		px := 0
		for _, a := range storeAisleCycle {
			lbl := m.storeAislePillLabel(a, innerW < 86, ru)
			tag := "[" + lbl + "]"
			if innerW < 42 {
				tag = "[" + TruncateTail(lbl, 8, m.Theme.ASCII) + "]"
			}
			tw := ansi.StringWidth(tag)
			if px > 0 && px+1+tw > innerW {
				headerLines = append(headerLines, ClampLine(strings.Join(pills, " "), innerW))
				pills = pills[:0]
				px = 0
			}
			st := m.Theme.Muted
			if a == m.ItemAisleFilter {
				st = m.Theme.Selected
			}
			pills = append(pills, st.Render(tag))
			startX := px
			aisleHits = append(aisleHits, pillHit{
				x1: startX, x2: min(startX+tw-1, innerW-1), relY: len(headerLines), aisle: a,
			})
			px += tw + 1
		}
		if len(pills) > 0 {
			headerLines = append(headerLines, ClampLine(strings.Join(pills, " "), innerW))
		}

		detailLines := []string{}
		if innerH >= 10 && m.ItemCatalogCursor < len(catalog) {
			sel := catalog[m.ItemCatalogCursor]
			var meta []string
			info := fmt.Sprintf("%s · %s", sel.CategoryText, sel.PriceText)
			if sel.Slot != "" {
				info += " · " + m.formatItemSlot(sel.Slot)
			}
			if sel.AppreciationPerMonth > 0 {
				info += fmt.Sprintf(kit.PickLang(ru, " · +%.2f%%/mo", " · +%.2f%%/мес."), sel.AppreciationPerMonth*100)
			} else if sel.DepreciationPerMonth > 0 {
				info += fmt.Sprintf(kit.PickLang(ru, " · -%.1f%%/mo", " · -%.1f%%/мес."), sel.DepreciationPerMonth*100)
			}
			if sel.UpkeepText != "" {
				info += " · " + m.tr("ui.items.upkeep_label") + " " + sel.UpkeepText
			}
			if sel.CanAutoFinance {
				info += kit.PickLang(ru, " · [F: 20% Loan]", " · [F: Кредит 20%]")
			}
			meta = append(meta, info)
			if sel.EligibilityBlocked && sel.EligibilityReason != "" {
				meta = append(meta, sel.EligibilityReason)
			} else if sel.BonusesText != "" {
				meta = append(meta, sel.BonusesText)
			}
			railSt := m.Theme.RailPositive
			titleSt := m.Theme.PanelTitle
			req := sel.PriceLocal
			if sel.CanAutoFinance && m.ItemFinanceAuto {
				req, _ = kernel.MulDiv(sel.PriceLocal, 20, 100)
			}
			if sel.EligibilityBlocked || items.CashLocal < req {
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			}
			card := RenderRailCard(sel.Name, meta, innerW, railSt, titleSt, m.Theme.ASCII)
			if len(card) > 3 {
				card = card[:3]
			}
			detailLines = append([]string{m.Theme.RuleLine(innerW)}, card...)
		}
		listH := max(innerH-len(headerLines)-len(detailLines), 1)
		buildCatBody := func(w int) ([]string, []PaneHit, []int, []int) {
			var b []string
			var hits []PaneHit
			starts := make([]int, len(catalog))
			ends := make([]int, len(catalog))
			isFocused := m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0
			for i, c := range catalog {
				starts[i] = len(b)
				prefix := "  "
				if isFocused && i == m.ItemCatalogCursor {
					prefix = "> "
				}
				statusMark := ""
				reqCash := c.PriceLocal
				if c.CanAutoFinance && m.ItemFinanceAuto {
					reqCash, _ = kernel.MulDiv(c.PriceLocal, 20, 100)
				}
				canBuy := !c.AlreadyOwned && !c.EligibilityBlocked && items.CashLocal >= reqCash
				switch {
				case c.AlreadyOwned:
					statusMark = " " + m.tr("ui.badge.owned")
				case c.EligibilityBlocked:
					statusMark = " " + m.tr("ui.badge.locked")
				case items.CashLocal < reqCash:
					statusMark = kit.PickLang(ru, " [Need cash]", " [Нет средств]")
				}
				left := fmt.Sprintf("%s%s", prefix, c.Name)
				right := c.PriceText + statusMark
				row := FitWidth(m.Theme.JoinLeftRight(left, right, w), w)
				rowStyle := m.Theme.Locked
				if isFocused && i == m.ItemCatalogCursor {
					rowStyle = m.Theme.Selected
				} else if canBuy {
					rowStyle = m.Theme.Value
				}
				b = append(b, rowStyle.Render(row))
				sub := c.BonusesText
				if c.EligibilityBlocked && c.EligibilityReason != "" {
					sub = c.EligibilityReason
				} else if c.UpkeepText != "" {
					if sub != "" {
						sub += " · "
					}
					sub += m.tr("ui.items.upkeep_label") + " " + c.UpkeepText
				}
				if sub != "" {
					b = append(b, m.Theme.Muted.Render(FitWidth("    "+sub, w)))
				}
				ends[i] = len(b) - 1
				idxCopy := i
				for ly := starts[i]; ly <= ends[i]; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.ItemsFocusCatalog = true
							mod.ItemCatalogCursor = idxCopy
							_, cmd := mod.handleItemsKey("b")
							return cmd
						},
					})
				}
			}
			return b, hits, starts, ends
		}

		catLines, catPaneHits, starts, ends := buildCatBody(innerW)
		if len(catLines) > listH && innerW >= 8 {
			catLines, catPaneHits, starts, ends = buildCatBody(innerW - 1)
		}
		catOff := m.paneOffset("items_catalog")
		if len(catalog) > 0 && listH > 0 {
			catOff = m.ensureCursorVisible("items_catalog", m.ItemCatalogCursor, starts[m.ItemCatalogCursor], ends[m.ItemCatalogCursor], listH)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "items_catalog",
			Width:    innerW,
			Height:   listH,
			Lines:    catLines,
			Hits:     catPaneHits,
			Offset:   catOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("items_catalog", actOff)

		lines := make([]string, 0, innerH)
		lines = append(lines, headerLines...)
		lines = append(lines, strings.Split(rendered, "\n")...)
		if len(detailLines) > 0 {
			lines = append(lines, detailLines...)
		}
		return lines, relHits, maxOff, len(headerLines), listH
	}

	if compact {
		topH := max(panelH*45/100, 5)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		oH := max(topH-2, 3)
		cH := max(botH-2, 3)
		oLines, oRelHits, oMaxOff := buildOwned(innerW, oH)
		cLines, cRelHits, cMaxOff, cHdrN, cListH := buildCatalog(innerW, cH)
		m.registerPaneHits(2, topY+3, oRelHits)
		m.registerPaneRect("items_owned", 2, topY+3, width-3, topY+1+oH, oMaxOff)
		for _, ph := range aisleHits {
			aisle := ph.aisle
			y := topY + 1 + topH + 1 + ph.relY
			m.addHit(2+ph.x1, y, min(2+ph.x2, width-3), y, func(mod *Model) tea.Cmd {
				mod.ItemsFocusCatalog = true
				mod.ItemAisleFilter = aisle
				mod.ItemCatalogCursor = 0
				return nil
			})
		}
		catOriginY := topY + 1 + topH + 1 + cHdrN
		m.registerPaneHits(2, catOriginY, cRelHits)
		m.registerPaneRect("items_catalog", 2, catOriginY, width-3, catOriginY+cListH-1, cMaxOff)
		topBox := m.Theme.RenderPanel(width-2, oH, strings.Join(oLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, cH, strings.Join(cLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 46 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	oLines, oRelHits, oMaxOff := buildOwned(leftW-4, innerH)
	cLines, cRelHits, cMaxOff, cHdrN, cListH := buildCatalog(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, oRelHits)
	m.registerPaneRect("items_owned", 2, topY+3, leftW-3, topY+1+innerH, oMaxOff)
	for _, ph := range aisleHits {
		aisle := ph.aisle
		y := topY + 2 + ph.relY
		m.addHit(leftW+3+ph.x1, y, min(leftW+3+ph.x2, width-3), y, func(mod *Model) tea.Cmd {
			mod.ItemsFocusCatalog = true
			mod.ItemAisleFilter = aisle
			mod.ItemCatalogCursor = 0
			return nil
		})
	}
	catOriginY := topY + 2 + cHdrN
	m.registerPaneHits(leftW+3, catOriginY, cRelHits)
	m.registerPaneRect("items_catalog", leftW+3, catOriginY, width-3, catOriginY+cListH-1, cMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(oLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(cLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

// renderEasyMarketsTab renders the approachable Easy Investing interface (3 guided funds + Monthly Auto-Invest)
// with a one-click [M: Pro Manual] switch for advanced traders.
func (m *Model) renderEasyMarketsTab(mkts sim.MarketsView, width, bodyHeight int, compact bool, topY int, ru bool) string {
	proBtn := fmt.Sprintf(kit.PickLang(ru, "[M: Pro Manual (%d Markets)]", "[M: Профи-режим (%d рынков)]"), len(mkts.Equities))
	autoLbl := fmt.Sprintf("[A: %s: %s]", kit.PickLang(ru, "Auto-Invest", "Автоинвест"), m.autoInvestRuleSummary(ru))
	sellBtn := kit.PickLang(ru, "[S: Sell Holding]", "[S: Продать актив]")

	var barParts []string
	ax := 0
	addBtn := func(txt string, style lipgloss.Style, fn func(*Model) tea.Cmd) {
		barParts = append(barParts, style.Render(txt))
		bw := ansi.StringWidth(txt)
		m.addHit(ax, topY, ax+bw-1, topY, fn)
		ax += bw + 2
	}
	addBtn(proBtn, m.Theme.Badge, func(mod *Model) tea.Cmd { mod.ProMarketsMode = true; return nil })
	addBtn(autoLbl, m.Theme.Positive, func(mod *Model) tea.Cmd {
		mod.OpenAutoInvestModal()
		return nil
	})
	hasHoldings := false
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis > 0 {
			hasHoldings = true
			break
		}
	}
	if hasHoldings {
		addBtn(sellBtn, m.Theme.Warning, func(mod *Model) tea.Cmd { _, cmd := mod.handleMarketsKey("s"); return cmd })
	} else {
		barParts = append(barParts, m.Theme.Locked.Render(sellBtn))
	}
	hint := ClampLine(strings.Join(barParts, "  "), width)

	panelH := max(bodyHeight-1, 8)
	type fundOption struct {
		name string
		desc string
		risk string
	}
	funds := []fundOption{
		{
			name: kit.PickLang(ru, "1. Safe Savings (Government Bonds)", "1. Надёжные сбережения (Гособлигации)"),
			desc: kit.PickLang(ru, "Steady annual interest in your home country's sovereign bonds.", "Стабильный годовой процент в гособлигациях вашей страны."),
			risk: kit.PickLang(ru, "Low risk · Predictable income", "Низкий риск · Стабильный доход"),
		},
		{
			name: m.tr("ui.markets.balanced_6040_title"),
			desc: m.tr("ui.markets.balanced_6040_desc"),
			risk: kit.PickLang(ru, "Medium risk · Dividends + growth", "Средний риск · Дивиденды и рост"),
		},
		{
			name: kit.PickLang(ru, "3. Global Technology Growth Fund", "3. Глобальный технологический фонд"),
			desc: kit.PickLang(ru, "High-growth global technology sector shares (1 share).", "Акции быстрорастущего мирового технологического сектора."),
			risk: kit.PickLang(ru, "Higher risk · Higher long-term return", "Высокий риск · Высокий потенциал"),
		},
	}

	buildFunds := func(innerW, innerH int) ([]string, []clickRegion, int) {
		title := kit.PickLang(ru, "Markets — Easy Investing (Click / Enter to Invest)", "Фондовый рынок — Простой режим (Клик / Enter)")
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(title, innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		m.EasyMarketCursor = kit.ClampInt(m.EasyMarketCursor, 0, len(funds)-1)

		buildBody := func(w int) ([]string, []PaneHit, []int) {
			var b []string
			if innerH > 10 {
				b = append(b, WrapStyledLines(fmt.Sprintf(kit.PickLang(ru, "Simple guided options. Switch to Pro Manual [M] for all %d markets.", "Простые фонды. Нажмите [M] для ручной торговли по всем %d рынкам."), len(mkts.Equities)), w, m.Theme.Muted)...)
				b = append(b, WrapStyledLines(kit.PickLang(ru, "Auto-Invest: ", "Автоинвест: ")+m.autoInvestRuleSummary(ru), w, m.Theme.Badge)...)
				b = append(b, "")
			}
			var hits []PaneHit
			fundStartLines := make([]int, len(funds))
			for i, f := range funds {
				prefix := "  "
				selected := i == m.EasyMarketCursor
				if selected {
					prefix = "> "
				}
				y1 := len(b)
				fundStartLines[i] = y1
				rowStyle := m.Theme.Value
				subStyle := m.Theme.Muted
				if selected {
					rowStyle = m.Theme.Selected
					subStyle = m.Theme.Value
				}
				b = append(b, WrapStyledLines(prefix+f.name, w, rowStyle)...)
				b = append(b, WrapStyledLines("    "+f.desc, w, subStyle)...)
				if !compact {
					b = append(b, WrapStyledLines("    "+f.risk, w, m.Theme.Positive)...)
				}
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.EasyMarketCursor = idxCopy
							return mod.triggerEasyInvest(idxCopy, mkts)
						},
					})
				}
				if !compact && i+1 < len(funds) {
					b = append(b, "")
				}
			}
			return b, hits, fundStartLines
		}

		body, hits, fundStartLines := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits, fundStartLines = buildBody(innerW - 1)
		}
		reqOff := m.paneOffset("easy_funds")
		if len(fundStartLines) > 0 && bodyH > 1 {
			tl := fundStartLines[m.EasyMarketCursor]
			reqOff = m.ensureCursorVisible("easy_funds", m.EasyMarketCursor, tl, tl+1, bodyH)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "easy_funds",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("easy_funds", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	buildPortfolio := func(innerW, innerH int) ([]string, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(kit.PickLang(ru, "Your Investment Portfolio", "Ваш инвестиционный портфель"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) []string {
			var b []string
			hasHoldings := false
			bul := "• "
			if m.Theme.ASCII {
				bul = "* "
			}
			for _, eq := range mkts.Equities {
				if eq.OwnedMillis <= 0 {
					continue
				}
				hasHoldings = true
				qty := float64(eq.OwnedMillis) / 1000.0
				val := kernel.Amount(float64(eq.Price) * qty)
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s (%.1f) · %s", eq.Name, qty, m.formatMoney(val, eq.Currency)), w, m.Theme.Badge, m.Theme.Value)...)
			}
			for _, bd := range mkts.Bonds {
				if bd.OwnedPrincipal <= 0 {
					continue
				}
				hasHoldings = true
				coupon := bd.CouponRate
				if coupon <= 0 {
					coupon = bd.PolicyRate
				}
				val := bd.OwnedMarketValue
				if val <= 0 {
					val = bd.OwnedPrincipal
				}
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s %.1f%% · %s", bd.CountryName, coupon*100, m.formatMoney(val, bd.Currency)), w, m.Theme.Badge, m.Theme.Value)...)
			}
			nowTick := m.stateSummary().Tick
			for _, dep := range mkts.Deposits {
				if dep.Principal <= 0 {
					continue
				}
				hasHoldings = true
				rem := kit.PickLang(ru, "matured", "завершён")
				if dep.MaturityTick > nowTick {
					rem = sim.FormatHumanDuration(int(dep.MaturityTick-nowTick), m.Lang)
				}
				cdName := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.cd.name", map[string]kernel.ParamValue{
					"Tenor":   kernel.IntParam(int64(dep.TenorMonths)),
					"Country": kernel.EntityParam(dep.CountryID),
				}))
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s · %.1f%% · %s (%s)", cdName, dep.AnnualRate*100.0, m.formatMoney(dep.Principal, dep.Currency), rem), w, m.Theme.Badge, m.Theme.Value)...)
			}
			for _, ag := range mkts.ActiveAngels {
				hasHoldings = true
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s (%s · %s)", ag.DealName, ag.InvestedText, ag.StatusText), w, m.Theme.Badge, m.Theme.Positive)...)
			}
			for _, lp := range mkts.ActiveLPs {
				hasHoldings = true
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s · %s %s", lp.FundName, kit.PickLang(ru, "NAV", "Ст-ть"), lp.NAVText), w, m.Theme.Badge, m.Theme.Positive)...)
			}
			if ch := m.client().QueryCharacter(m.Lang); ch.FoundationActive {
				hasHoldings = true
				b = append(b, RenderWrappedBullet(bul, fmt.Sprintf("%s: %s (%s)", kit.PickLang(ru, "Foundation", "Личный фонд"), ch.FoundationCorpusText, ch.FoundationFocusLabel), w, m.Theme.Badge, m.Theme.Value)...)
			}
			if !hasHoldings {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "No investments yet. Pick a fund on the left or turn on Auto-Invest [A].", "Инвестиций пока нет. Выберите фонд слева или включите Автоинвест [A]."), w, m.Theme.Muted)...)
			}
			b = append(b, "", m.Theme.SectionHeader.Render(TruncateTail(kit.PickLang(ru, "Active Debts", "Активные долги"), w, m.Theme.ASCII)))
			if len(mkts.Debts) == 0 {
				b = append(b, WrapStyledLines(kit.PickLang(ru, "Debt-free.", "Долгов нет."), w, m.Theme.Positive)...)
			} else {
				perMo := kit.PickLang(ru, "/mo", "/мес.")
				for _, d := range mkts.Debts {
					kindLbl := d.KindLabel
					if kindLbl == "" {
						kindLbl = d.Kind
					}
					b = append(b, RenderWrappedKV(kindLbl, m.formatMoney(d.MonthlyAmt, d.Currency)+perMo, w, m.Theme.Label, m.Theme.Warning)...)
				}
			}
			return b
		}
		body := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body = buildBody(innerW - 1)
		}
		rendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "easy_portfolio",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Offset:   m.paneOffset("easy_portfolio"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("easy_portfolio", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), maxOff
	}

	if compact {
		topH := max(panelH*58/100, 6)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		fH := max(topH-2, 4)
		pH := max(botH-2, 3)
		fLines, fRelHits, fMaxOff := buildFunds(innerW, fH)
		pLines, pMaxOff := buildPortfolio(innerW, pH)
		m.registerPaneHits(2, topY+3, fRelHits)
		m.registerPaneRect("easy_funds", 2, topY+3, width-3, topY+1+fH, fMaxOff)
		pOriginY := topY + 1 + topH + 2
		m.registerPaneRect("easy_portfolio", 2, pOriginY, width-3, topY+1+topH+pH, pMaxOff)
		topBox := m.Theme.RenderPanel(width-2, fH, strings.Join(fLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, pH, strings.Join(pLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 58 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	fLines, fRelHits, fMaxOff := buildFunds(leftW-4, innerH)
	pLines, pMaxOff := buildPortfolio(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, fRelHits)
	m.registerPaneRect("easy_funds", 2, topY+3, leftW-3, topY+1+innerH, fMaxOff)
	m.registerPaneRect("easy_portfolio", leftW+3, topY+3, width-3, topY+1+innerH, pMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(fLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(pLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func autoInvestLabel(mode int, ru bool) string {
	switch mode {
	case 1:
		return kit.PickLang(ru, "Safe Bonds", "Облигации")
	case 2:
		return kit.PickLang(ru, "Index Fund", "Индекс")
	case 3:
		return kit.PickLang(ru, "Tech Growth", "Технологии")
	case 4:
		return kit.PickLang(ru, "Balanced 50/50", "Баланс 50/50")
	default:
		return kit.PickLang(ru, "Off", "Выкл")
	}
}

func (m *Model) autoInvestRuleSummary(ru bool) string {
	mode := kit.ClampInt(m.AutoInvestMode, 0, 4)
	if mode == 0 {
		return kit.PickLang(ru, "Off", "Выкл")
	}
	defCfg := config.Default()
	pct := m.AutoInvestPct
	if pct <= 0 {
		pct = defCfg.AutoInvestPct
	}
	resMo := m.AutoInvestReserveMonths
	if resMo <= 0 {
		resMo = defCfg.AutoInvestReserveMonths
	}
	basisShort := kit.PickLang(ru, "Net", "Дох.")
	if m.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		basisShort = kit.PickLang(ru, "Surplus", "Сверхрез.")
	}
	moTag := kit.PickLang(ru, "m", "м")
	return fmt.Sprintf("%s %d%% %s (%d%s)", autoInvestLabel(mode, ru), pct, basisShort, resMo, moTag)
}

func convertLocalMinorAmount(amt kernel.Amount, fromCcy, toCcy kernel.ResourceID, fxMap map[kernel.ResourceID]float64) kernel.Amount {
	if amt <= 0 || fromCcy == toCcy || toCcy == "" {
		return amt
	}
	fromFX := 1.0
	if fromCcy != "" && fxMap != nil && fxMap[fromCcy] > 0 {
		fromFX = fxMap[fromCcy]
	}
	toFX := 1.0
	if fxMap != nil && fxMap[toCcy] > 0 {
		toFX = fxMap[toCcy]
	}
	return kernel.Amount(math.Round(float64(amt) / fromFX * toFX))
}

func (m *Model) fxRatesMap() map[kernel.ResourceID]float64 {
	return m.stateSummary().FXRates
}

func (m *Model) easyInvestCommand(idx int, mkts sim.MarketsView) (kernel.CommandEnvelope, bool) {
	return m.easyInvestCommandWithBudget(idx, mkts, 0)
}

func (m *Model) easyInvestCommandWithBudget(idx int, mkts sim.MarketsView, budgetLocal kernel.Amount) (kernel.CommandEnvelope, bool) {
	return m.easyInvestCommandWithBudgetAndFee(idx, mkts, budgetLocal, 0)
}

func (m *Model) easyInvestCommandWithBudgetAndFee(idx int, mkts sim.MarketsView, budgetLocal kernel.Amount, autoInvestFeeBps int) (kernel.CommandEnvelope, bool) {
	hud := m.cachedHUD()
	fxMap := m.fxRatesMap()
	localFX := 1.0
	if fxMap != nil && fxMap[hud.CashCurrency] > 0 {
		localFX = fxMap[hud.CashCurrency]
	}

	pickBond := func() (sim.BondRow, bool) {
		for _, b := range mkts.Bonds {
			if b.ISO3 == hud.CountryISO3 {
				return b, true
			}
		}
		for _, b := range mkts.Bonds {
			if hud.CashCurrency != "" && b.Currency == hud.CashCurrency {
				return b, true
			}
		}
		if len(mkts.Bonds) > 0 {
			return mkts.Bonds[0], true
		}
		return sim.BondRow{}, false
	}

	orderedEquities := func(preferTech bool) []sim.EquityRow {
		seen := make(map[kernel.EntityID]bool, len(mkts.Equities))
		var out []sim.EquityRow
		addIf := func(pred func(sim.EquityRow) bool) {
			for _, eq := range mkts.Equities {
				if seen[eq.MarketID] || eq.Price <= 0 || eq.IsCompanyListing {
					continue
				}
				if pred(eq) {
					seen[eq.MarketID] = true
					out = append(out, eq)
				}
			}
		}
		if preferTech {
			addIf(func(eq sim.EquityRow) bool {
				return eq.SectorID == "tech" && (eq.CountryISO3 == hud.CountryISO3 || (hud.CashCurrency != "" && eq.Currency == hud.CashCurrency))
			})
			addIf(func(eq sim.EquityRow) bool { return eq.SectorID == "tech" })
		} else {
			addIf(func(eq sim.EquityRow) bool {
				return eq.AssetClass == sim.AssetClassBalancedFund
			})
			addIf(func(eq sim.EquityRow) bool {
				return eq.AssetClass == sim.AssetClassIndexETF && eq.SectorID == "etf_world"
			})
			addIf(func(eq sim.EquityRow) bool { return eq.AssetClass == sim.AssetClassIndexETF })
		}
		addIf(func(eq sim.EquityRow) bool { return eq.CountryISO3 == hud.CountryISO3 })
		addIf(func(eq sim.EquityRow) bool { return hud.CashCurrency != "" && eq.Currency == hud.CashCurrency })
		addIf(func(sim.EquityRow) bool { return true })
		return out
	}

	switch idx {
	case 0: // Home / local-currency sovereign bonds first
		b, ok := pickBond()
		if !ok {
			return kernel.CommandEnvelope{}, false
		}
		var principal kernel.Amount
		if budgetLocal > 0 {
			principal = convertLocalMinorAmount(budgetLocal, hud.CashCurrency, b.Currency, fxMap)
		} else {
			defaultLocal := kernel.Amount(math.Round(100_000 * localFX))
			if defaultLocal < 100 {
				defaultLocal = 100
			}
			principal = convertLocalMinorAmount(defaultLocal, hud.CashCurrency, b.Currency, fxMap)
		}
		if principal <= 0 {
			return kernel.CommandEnvelope{}, false
		}
		if autoInvestFeeBps > 0 {
			principal = (principal * 10_000) / kernel.Amount(10_000+autoInvestFeeBps)
			if principal <= 0 {
				return kernel.CommandEnvelope{}, false
			}
		}
		raw, _ := sim.MarshalPayload(sim.BuyBondPayload{
			CountryID:        b.CountryID,
			Principal:        principal,
			TenorMonths:      m.selectedBondTenor(),
			AutoInvestFeeBps: autoInvestFeeBps,
		})
		return kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw}, true
	case 1, 2: // Index / Tech Growth Funds with currency & price fallback
		cands := orderedEquities(idx == 2)
		if len(cands) == 0 {
			return kernel.CommandEnvelope{}, false
		}
		if budgetLocal > 0 {
			for _, eq := range cands {
				budgetAsset := convertLocalMinorAmount(budgetLocal, hud.CashCurrency, eq.Currency, fxMap)
				// Leave ~2% headroom for slippage + robo fee so automated orders clear reliably.
				effBudget := budgetAsset * 98 / 100
				if autoInvestFeeBps > 0 {
					effBudget = (effBudget * 10_000) / kernel.Amount(10_000+autoInvestFeeBps)
				}
				millis := (effBudget * 1000) / eq.Price
				if millis >= 10 {
					raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{
						MarketID:         eq.MarketID,
						Qty:              int64(millis / 1000),
						Millis:           int64(millis),
						AutoInvestFeeBps: autoInvestFeeBps,
					})
					return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
				}
			}
			return kernel.CommandEnvelope{}, false
		}
		raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: cands[0].MarketID, Qty: 1, AutoInvestFeeBps: autoInvestFeeBps})
		return kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw}, true
	}
	return kernel.CommandEnvelope{}, false
}

func (m *Model) triggerEasyInvest(idx int, mkts sim.MarketsView) tea.Cmd {
	env, ok := m.easyInvestCommand(idx, mkts)
	if !ok {
		return nil
	}
	return m.queuePreview(env)
}

func (m *Model) computeAutoInvestOrderBudget(hud sim.HUDView) (reserve, budgetLocal, netCF kernel.Amount) {
	fxMap := m.fxRatesMap()
	localFX := 1.0
	if fxMap != nil && fxMap[hud.CashCurrency] > 0 {
		localFX = fxMap[hud.CashCurrency]
	}
	defCfg := config.Default()
	resMonths := m.AutoInvestReserveMonths
	if resMonths <= 0 {
		resMonths = defCfg.AutoInvestReserveMonths
	}
	pct := m.AutoInvestPct
	if pct <= 0 {
		pct = defCfg.AutoInvestPct
	}
	minReserve := kernel.Amount(math.Round(300_000 * localFX))
	reserve = (hud.MonthlyRentLocal + hud.MonthlyLivingLocal) * kernel.Amount(resMonths)
	if reserve < minReserve {
		reserve = minReserve
	}
	if m.client() != nil {
		netCF = m.client().QueryCashflow(m.Lang).NetMonthlySurplus
	}
	if hud.CashLocal <= reserve {
		return reserve, 0, netCF
	}
	headroom := hud.CashLocal - reserve
	if m.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		return reserve, (headroom * kernel.Amount(pct)) / 100, netCF
	}
	if netCF <= 0 {
		return reserve, 0, netCF
	}
	budget := (netCF * kernel.Amount(pct)) / 100
	if budget > headroom {
		budget = headroom
	}
	return reserve, budget, netCF
}

func (m *Model) runMonthlyAutoInvest() {
	if m.AutoInvestMode <= 0 || !m.stateSummary().HasState {
		return
	}
	hud := m.cachedHUD()
	if hud.AutopilotEnabled || hud.AgeYears < 18 {
		return
	}
	fxMap := m.fxRatesMap()
	localFX := 1.0
	if fxMap != nil && fxMap[hud.CashCurrency] > 0 {
		localFX = fxMap[hud.CashCurrency]
	}
	reserve, budgetLocal, _ := m.computeAutoInvestOrderBudget(hud)
	minOrder := kernel.Amount(math.Round(1_000 * localFX))
	if minOrder < 1 {
		minOrder = 1
	}
	mkts := m.cachedMarkets()
	var arrearsLocal kernel.Amount
	for _, d := range mkts.Debts {
		if d.Arrears > 0 {
			arrearsLocal += convertLocalMinorAmount(d.Arrears, d.Currency, hud.CashCurrency, fxMap)
		}
	}
	if hud.CashLocal < reserve || arrearsLocal > 0 {
		if hud.CashLocal < (reserve*3)/4 || arrearsLocal > 0 {
			targetCash := reserve + arrearsLocal
			shortfall := targetCash - hud.CashLocal
			if shortfall >= minOrder {
				m.runTUIAutoInvestReverseSell(hud, mkts, fxMap, targetCash, minOrder)
			}
		}
		return
	}
	if budgetLocal < minOrder {
		return
	}
	if m.AutoInvestMode == 4 { // Balanced 50/50: 50% Safe Bonds + 50% Index Fund
		bondBudget := budgetLocal / 2
		idxBudget := budgetLocal - bondBudget
		if bondBudget >= minOrder {
			if env, ok := m.easyInvestCommandWithBudgetAndFee(0, mkts, bondBudget, sim.AutoInvestRoboFeeBps); ok {
				if _, err := m.client().Apply(env); err != nil {
					m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
				}
			}
		}
		if idxBudget >= minOrder {
			if env, ok := m.easyInvestCommandWithBudgetAndFee(1, mkts, idxBudget, sim.AutoInvestRoboFeeBps); ok {
				if _, err := m.client().Apply(env); err != nil {
					m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
				}
			}
		}
		return
	}
	env, ok := m.easyInvestCommandWithBudgetAndFee(m.AutoInvestMode-1, mkts, budgetLocal, sim.AutoInvestRoboFeeBps)
	if !ok {
		return
	}
	if _, err := m.client().Apply(env); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
	}
}

func (m *Model) runTUIAutoInvestReverseSell(
	hud sim.HUDView,
	mkts sim.MarketsView,
	fxMap map[kernel.ResourceID]float64,
	targetCash, minOrder kernel.Amount,
) {
	type eqCand struct {
		row      sim.EquityRow
		valLocal kernel.Amount
	}
	var cands []eqCand
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis < 100 || eq.Price <= 0 || eq.FrozenByCountryID != 0 || eq.FounderLockupLeft > 0 {
			continue
		}
		valAsset, errVal := kernel.MulDiv(eq.Price, eq.OwnedMillis, 1000)
		if errVal != nil || valAsset <= 0 {
			continue
		}
		cands = append(cands, eqCand{
			row:      eq,
			valLocal: convertLocalMinorAmount(valAsset, eq.Currency, hud.CashCurrency, fxMap),
		})
	}
	slices.SortFunc(cands, func(a, b eqCand) int {
		if c := cmp.Compare(b.valLocal, a.valLocal); c != 0 {
			return c
		}
		return cmp.Compare(a.row.MarketID, b.row.MarketID)
	})
	shortfall := targetCash - hud.CashLocal
	for _, ec := range cands {
		if shortfall < minOrder {
			break
		}
		eq := ec.row
		grossNeedLocal := kernel.Amount(math.Ceil(float64(shortfall) * 1.12))
		needMktCcy := convertLocalMinorAmount(grossNeedLocal, hud.CashCurrency, eq.Currency, fxMap)
		if needMktCcy <= 0 {
			needMktCcy = 1
		}
		needMillisF := math.Ceil(float64(needMktCcy) * 1000.0 / float64(eq.Price))
		var sellMillis int64
		if needMillisF >= float64(eq.OwnedMillis) {
			sellMillis = eq.OwnedMillis
		} else {
			sellMillis = max(int64(needMillisF), 10)
		}
		raw, _ := sim.MarshalPayload(sim.SellAssetPayload{
			MarketID:         eq.MarketID,
			Millis:           sellMillis,
			AutoInvestFeeBps: sim.AutoInvestRoboFeeBps,
		})
		if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: raw}); err != nil {
			continue
		}
		hudAfter := m.client().QueryHUD(m.Lang, m.ActiveTimelineID)
		shortfall = targetCash - hudAfter.CashLocal
	}
}

package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) selectedBondTenor() int {
	return sim.NormalizeBondTenor(m.BondTenorMonths)
}

func formatBondTenorLabel(tenor int, ru bool) string {
	switch sim.NormalizeBondTenor(tenor) {
	case 12:
		if ru {
			return "1г"
		}
		return "1Y"
	case 120:
		if ru {
			return "10л"
		}
		return "10Y"
	default:
		if ru {
			return "5л"
		}
		return "5Y"
	}
}

func (m *Model) selectedCDTenor() int {
	switch m.CDTenorMonths {
	case 3, 12, 36:
		return m.CDTenorMonths
	default:
		return 12
	}
}

func formatCDTenorLabel(tenor int, ru bool) string {
	switch tenor {
	case 3:
		if ru {
			return "3м"
		}
		return "3m"
	case 36:
		if ru {
			return "36м"
		}
		return "36m"
	default:
		if ru {
			return "12м"
		}
		return "12m"
	}
}

func (m *Model) visibleMarketEquities(mkts sim.MarketsView) []sim.EquityRow {
	filter := strings.TrimSpace(m.MarketsSectorFilter)
	sortMode := m.MarketsSortMode
	if filter == "" && sortMode == 0 {
		return mkts.Equities
	}
	out := make([]sim.EquityRow, 0, len(mkts.Equities))
	for _, eq := range mkts.Equities {
		if filter != "" && eq.SectorID != filter {
			continue
		}
		out = append(out, eq)
	}
	switch sortMode {
	case 1:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].DividendYieldPct != out[j].DividendYieldPct {
				return out[i].DividendYieldPct > out[j].DividendYieldPct
			}
			return out[i].MarketID < out[j].MarketID
		})
	case 2:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Volatility != out[j].Volatility {
				return out[i].Volatility < out[j].Volatility
			}
			return out[i].MarketID < out[j].MarketID
		})
	case 3:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].OwnedMillis != out[j].OwnedMillis {
				return out[i].OwnedMillis > out[j].OwnedMillis
			}
			return out[i].MarketID < out[j].MarketID
		})
	}
	return out
}

func (m *Model) cycleMarketSectorFilter(mkts sim.MarketsView) {
	seen := make(map[string]bool)
	sectors := []string{""}
	for _, eq := range mkts.Equities {
		if eq.SectorID != "" && !seen[eq.SectorID] {
			seen[eq.SectorID] = true
			sectors = append(sectors, eq.SectorID)
		}
	}
	if len(sectors) > 1 {
		sort.Strings(sectors[1:])
	}
	m.MarketsSectorFilter = cycleOptionIndex(sectors, m.MarketsSectorFilter, 1)
	m.MarketCursor = 0
}

func (m *Model) marketSectorFilterLabel(ru bool) string {
	if m.MarketsSectorFilter == "" {
		return kit.PickLang(ru, "All Sectors", "Все сектора")
	}
	if c := m.client(); c != nil {
		if lbl := c.SectorName(m.MarketsSectorFilter, m.Lang); lbl != "" {
			return lbl
		}
	}
	return m.MarketsSectorFilter
}

func (m *Model) marketSortLabel(ru bool) string {
	switch m.MarketsSortMode {
	case 1:
		return kit.PickLang(ru, "Yield", "Дивид.")
	case 2:
		return kit.PickLang(ru, "Low Vol", "Низк. вол.")
	case 3:
		return kit.PickLang(ru, "Owned", "В портф.")
	default:
		return kit.PickLang(ru, "Default", "По умолч.")
	}
}

func (m *Model) handleMarketsKey(key string) (tea.Model, tea.Cmd) {
	mkts := m.cachedMarkets()
	visEq := m.visibleMarketEquities(mkts)
	switch key {
	case "m":
		m.ProMarketsMode = !m.ProMarketsMode
		return m, nil
	case "h":
		if m.ProMarketsMode {
			m.cycleMarketSectorFilter(mkts)
		}
		return m, nil
	case "y":
		if m.ProMarketsMode {
			m.MarketsSortMode = (m.MarketsSortMode + 1) % 4
			m.MarketCursor = 0
		}
		return m, nil
	case "a":
		m.OpenAutoInvestModal()
		return m, nil
	case "z":
		if m.ProMarketsMode {
			m.MarketBuyPresetIdx = (m.MarketBuyPresetIdx + 1) % 5
			m.SetToast(kit.PickLang(m.Lang == "ru", "Buy Size: ", "Размер покупки: ")+m.marketBuyPresetLabel(m.Lang == "ru"), ToastInfo)
		}
		return m, nil
	case "left":
		if m.ProMarketsMode {
			m.MarketsFocusBonds = false
		}
		return m, nil
	case "right":
		if m.ProMarketsMode && len(mkts.Bonds) > 0 {
			m.MarketsFocusBonds = true
		}
		return m, nil
	case "[":
		if m.BondCursor > 0 {
			m.BondCursor--
		}
		return m, nil
	case "]":
		if m.BondCursor+1 < len(mkts.Bonds) {
			m.BondCursor++
		}
		return m, nil
	case "up":
		if !m.ProMarketsMode {
			if m.EasyMarketCursor > 0 {
				m.EasyMarketCursor--
			}
		} else if m.MarketsFocusBonds {
			if m.BondCursor > 0 {
				m.BondCursor--
			}
		} else if m.MarketCursor > 0 {
			m.MarketCursor--
		}
	case "down":
		if !m.ProMarketsMode {
			if m.EasyMarketCursor < 2 {
				m.EasyMarketCursor++
			}
		} else if m.MarketsFocusBonds {
			if m.BondCursor+1 < len(mkts.Bonds) {
				m.BondCursor++
			}
		} else if m.MarketCursor+1 < len(visEq) {
			m.MarketCursor++
		}
	case "enter":
		if !m.ProMarketsMode {
			return m, m.triggerEasyInvest(m.EasyMarketCursor, mkts)
		}
		if m.MarketsFocusBonds && m.BondCursor < len(mkts.Bonds) {
			return m.handleMarketsKey("o")
		}
		if m.MarketCursor < len(visEq) {
			eq := visEq[m.MarketCursor]
			qty := m.marketBuyQty(eq, m.cachedHUD())
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: qty})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
		}
	case "b":
		if m.MarketCursor < len(visEq) {
			eq := visEq[m.MarketCursor]
			qty := m.marketBuyQty(eq, m.cachedHUD())
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: qty})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
		}
	case "s":
		var firstHeld kernel.EntityID
		for _, eq := range visEq {
			if eq.OwnedMillis > 0 {
				firstHeld = eq.MarketID
				break
			}
		}
		if firstHeld == 0 {
			for _, eq := range mkts.Equities {
				if eq.OwnedMillis > 0 {
					firstHeld = eq.MarketID
					break
				}
			}
		}
		if firstHeld == 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "You do not hold any shares to sell.", "У вас пока нет акций для продажи.")
			return m, nil
		}
		targetID := firstHeld
		if m.ProMarketsMode && m.MarketCursor < len(visEq) && visEq[m.MarketCursor].OwnedMillis > 0 {
			targetID = visEq[m.MarketCursor].MarketID
		}
		m.OpenLiquidationModal(targetID)
		return m, nil
	case "k":
		next := 36
		switch m.selectedCDTenor() {
		case 36:
			next = 3
		case 3:
			next = 12
		}
		m.CDTenorMonths = next
		m.StatusMsg = fmt.Sprintf(kit.PickLang(m.Lang == "ru", "Term deposit tenor: %s", "Срок вклада: %s"), formatCDTenorLabel(next, m.Lang == "ru"))
		return m, nil
	case "d":
		hud := m.cachedHUD()
		var countryID kernel.EntityID
		ccy := hud.CashCurrency
		if m.ProMarketsMode && m.BondCursor < len(mkts.Bonds) {
			countryID = mkts.Bonds[m.BondCursor].CountryID
			ccy = mkts.Bonds[m.BondCursor].Currency
		}
		if ccy == "" {
			ccy = kernel.ReserveCurrency
		}
		principal := m.client().ConvertCurrencyFX(100_000, kernel.ReserveCurrency, ccy)
		if principal < 10_000 {
			principal = 10_000
		}
		raw, _ := sim.MarshalPayload(sim.OpenCDPayload{
			CountryID:   countryID,
			Principal:   principal,
			TenorMonths: m.selectedCDTenor(),
		})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: raw})
	case "r":
		if len(mkts.Deposits) == 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "You hold no active term deposits.", "У вас нет активных срочных вкладов.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.RedeemCDPayload{DepositID: mkts.Deposits[0].DepositID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRedeemCD, Payload: raw})
	case "t":
		next := 120
		switch m.selectedBondTenor() {
		case 120:
			next = 12
		case 12:
			next = 60
		}
		m.BondTenorMonths = next
		m.StatusMsg = fmt.Sprintf(kit.PickLang(m.Lang == "ru", "Bond tenor: %s", "Срок облигаций: %s"), formatBondTenorLabel(next, m.Lang == "ru"))
		return m, nil
	case "o":
		if m.BondCursor < len(mkts.Bonds) {
			bondCcy := mkts.Bonds[m.BondCursor].Currency
			principal := m.client().ConvertCurrencyFX(100_000, kernel.ReserveCurrency, bondCcy)
			if principal < 10_000 {
				principal = 10_000
			}
			raw, _ := sim.MarshalPayload(sim.BuyBondPayload{
				CountryID:   mkts.Bonds[m.BondCursor].CountryID,
				Principal:   principal,
				TenorMonths: m.selectedBondTenor(),
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
		}
	case "x":
		var bondID kernel.EntityID
		if m.BondCursor < len(mkts.Bonds) && mkts.Bonds[m.BondCursor].BondEntityID != 0 {
			bondID = mkts.Bonds[m.BondCursor].BondEntityID
		} else {
			for _, b := range mkts.Bonds {
				if b.BondEntityID != 0 {
					bondID = b.BondEntityID
					break
				}
			}
		}
		if bondID == 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "You hold no sovereign bonds to sell.", "У вас нет государственных облигаций для продажи.")
			return m, nil
		}
		raw, _ := sim.MarshalPayload(sim.SellBondPayload{BondID: bondID})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: raw})
	case "p":
		m.OpenRetirementModal()
		return m, nil
	case "n":
		total := max(len(mkts.AngelOffers), len(mkts.LPOffers))
		if total <= 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "No open private deals available.", "Открытых частных сделок пока нет.")
			return m, nil
		}
		m.PrivateDealCursor = (m.PrivateDealCursor + 1) % total
		var parts []string
		if len(mkts.AngelOffers) > 0 {
			a := mkts.AngelOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.AngelOffers)-1)]
			parts = append(parts, fmt.Sprintf("%s: %s (%s)", kit.PickLang(m.Lang == "ru", "Angel", "Ангел"), a.DealName, m.formatMoney(a.MinTicketUSD, kernel.ReserveCurrency)))
		}
		if len(mkts.LPOffers) > 0 {
			lp := mkts.LPOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.LPOffers)-1)]
			parts = append(parts, fmt.Sprintf("%s: %s (%s)", kit.PickLang(m.Lang == "ru", "Fund", "Фонд"), lp.FundName, m.formatMoney(lp.MinCommitUSD, kernel.ReserveCurrency)))
		}
		m.StatusMsg = strings.Join(parts, " · ")
		return m, nil
	case "u":
		if len(mkts.AngelOffers) == 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "No open angel startup rounds.", "Нет доступных ангельских раундов.")
			return m, nil
		}
		off := mkts.AngelOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.AngelOffers)-1)]
		raw, _ := sim.MarshalPayload(sim.InvestAngelPayload{OfferSlot: off.Slot, TicketUSD: off.MinTicketUSD})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdInvestAngel, Payload: raw})
	case "g":
		if len(mkts.LPOffers) == 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "No open venture/PE funds.", "Нет открытых венчурных фондов.")
			return m, nil
		}
		lp := mkts.LPOffers[kit.ClampInt(m.PrivateDealCursor, 0, len(mkts.LPOffers)-1)]
		raw, _ := sim.MarshalPayload(sim.CommitLPFundPayload{OfferSlot: lp.Slot, CommitmentUSD: lp.MinCommitUSD})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCommitLPFund, Payload: raw})
	}
	return m, nil
}

func (m *Model) handleItemsKey(key string) (tea.Model, tea.Cmd) {
	items := m.cachedItems()
	catalog := m.filteredStoreCatalog(items)
	totalOwned := len(items.OwnedItems) + len(items.OwnedProperties)
	if totalOwned == 0 {
		m.ItemsFocusCatalog = true
	}
	switch key {
	case "left":
		if totalOwned > 0 {
			m.ItemsFocusCatalog = false
		}
	case "right":
		m.ItemsFocusCatalog = true
	case "a":
		m.cycleStoreAisleFilter()
		return m, nil
	case "p":
		m.OpenPlansModal()
		return m, nil
	case "up":
		if m.ItemsFocusCatalog {
			if m.ItemCatalogCursor > 0 {
				m.ItemCatalogCursor--
			}
		} else if m.ItemOwnedCursor > 0 {
			m.ItemOwnedCursor--
		}
	case "down":
		if m.ItemsFocusCatalog {
			if m.ItemCatalogCursor+1 < len(catalog) {
				m.ItemCatalogCursor++
			}
		} else if m.ItemOwnedCursor+1 < totalOwned {
			m.ItemOwnedCursor++
		}
	case "h":
		m.OpenHousingModal()
		return m, nil
	case "c":
		m.OpenCreditModal()
		return m, nil
	case "f":
		m.ItemFinanceAuto = !m.ItemFinanceAuto
		return m, nil
	case "enter":
		if !m.ItemsFocusCatalog && totalOwned > 0 {
			if m.ItemOwnedCursor >= len(items.OwnedItems) {
				return m.handleItemsKey("r")
			}
			return m.handleItemsKey("s")
		}
		fallthrough
	case "b":
		m.ItemCatalogCursor = kit.ClampInt(m.ItemCatalogCursor, 0, max(len(catalog)-1, 0))
		if m.ItemCatalogCursor < len(catalog) {
			sel := catalog[m.ItemCatalogCursor]
			if sel.AlreadyOwned {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Already owned: "+sel.Name, "Уже куплено: "+sel.Name)
				return m, nil
			}
			if sel.EligibilityBlocked {
				if sel.EligibilityReason != "" {
					m.StatusMsg = sel.EligibilityReason
				} else {
					m.StatusMsg = kit.PickLang(m.Lang == "ru", "Prerequisites not met.", "Требования не выполнены.")
				}
				return m, nil
			}
			financeLoan := sel.CanAutoFinance && m.ItemFinanceAuto
			reqCash := sel.PriceLocal
			if financeLoan {
				reqCash, _ = kernel.MulDiv(sel.PriceLocal, 20, 100)
			}
			if items.CashLocal < reqCash {
				reqTxt := m.formatMoney(reqCash, items.CashCurrency)
				if m.Lang == "ru" {
					m.StatusMsg = fmt.Sprintf("Недостаточно средств для «%s» (нужно %s).", sel.Name, reqTxt)
				} else {
					m.StatusMsg = fmt.Sprintf("Not enough cash for %s (need %s).", sel.Name, reqTxt)
				}
				return m, nil
			}
			pl := sim.BuyItemPayload{ItemDefID: sel.DefID}
			if financeLoan {
				pl.FinanceAutoLoan = true
				pl.DownPaymentPct = 0.20
				pl.TermMonths = 48
			}
			raw, _ := sim.MarshalPayload(pl)
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw})
		}
	case "m":
		m.OpenMortgageModal()
		return m, nil
	case "d":
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= 0 && m.ItemOwnedCursor < len(items.OwnedItems) {
			raw, _ := sim.MarshalPayload(sim.DesignateHeirloomPayload{ItemEntityID: items.OwnedItems[m.ItemOwnedCursor].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdDesignateHeirloom, Payload: raw})
		}
		if len(items.OwnedItems) > 0 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Select an owned store item on the left first.", "Сначала выберите купленную вещь в списке слева.")
		} else {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Buy a durable store item first.", "Сначала купите долговечную вещь в магазине.")
		}
		return m, nil
	case "s":
		if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= len(items.OwnedItems) {
			propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
			if propIdx >= 0 && propIdx < len(items.OwnedProperties) {
				raw, _ := sim.MarshalPayload(sim.SellPropertyPayload{PropertyID: items.OwnedProperties[propIdx].EntityID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellProperty, Payload: raw})
			}
		} else if m.ItemOwnedCursor < len(items.OwnedItems) {
			raw, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: items.OwnedItems[m.ItemOwnedCursor].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: raw})
		}
	case "x":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			raw, _ := sim.MarshalPayload(sim.RepairPropertyPayload{PropertyID: items.OwnedProperties[propIdx].EntityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRepairProperty, Payload: raw})
		}
	case "u":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			raw, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: prop.EntityID, TargetLevel: min(prop.RenovationLevel+1, 2)})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: raw})
		}
	case "t":
		if c := m.client(); c != nil {
			if gv := c.QueryGarage(m.Lang); len(gv.Vehicles) > 0 {
				raw, _ := sim.MarshalPayload(sim.TuneVehiclePayload{VehicleID: gv.Vehicles[0].ID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTuneVehicle, Payload: raw})
			}
		}
	case "g":
		if c := m.client(); c != nil {
			if gv := c.QueryGarage(m.Lang); len(gv.Vehicles) > 0 {
				raw, _ := sim.MarshalPayload(sim.MaintainVehiclePayload{VehicleID: gv.Vehicles[0].ID})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdMaintainVehicle, Payload: raw})
			}
		}
	case "e":
		if c := m.client(); c != nil {
			if gv := c.QueryGarage(m.Lang); len(gv.Vehicles) > 0 {
				raw, _ := sim.MarshalPayload(sim.EnterCircuitRacePayload{VehicleID: gv.Vehicles[0].ID, Tier: sim.RaceTierAmateur})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdEnterCircuitRace, Payload: raw})
			}
		}
	case "w":
		if c := m.client(); c != nil {
			if gv := c.QueryGarage(m.Lang); len(gv.Vehicles) > 0 {
				v0 := gv.Vehicles[0]
				target := "commuter_car"
				if v0.ItemID == target {
					target = "ev_crossover"
				}
				raw, _ := sim.MarshalPayload(sim.TradeInVehiclePayload{TradeInVehicleID: v0.ID, TargetItemDefID: target})
				return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTradeInVehicle, Payload: raw})
			}
		}
	case "k":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			var nextMult float64
			switch {
			case prop.RentAskMult < 0.95:
				nextMult = 1.00
			case prop.RentAskMult < 1.10:
				nextMult = 1.15
			default:
				nextMult = 0.85
			}
			raw, _ := sim.MarshalPayload(sim.SetPropertyRentPayload{PropertyID: prop.EntityID, RentAskMult: nextMult})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetPropertyRent, Payload: raw})
		}
	case "r":
		propIdx := m.ItemOwnedCursor - len(items.OwnedItems)
		if propIdx < 0 {
			propIdx = 0
		}
		if propIdx < len(items.OwnedProperties) {
			prop := items.OwnedProperties[propIdx]
			var pay sim.TogglePropertyRentalPayload
			if sim.IsIncomeOnlyPropertyClass(prop.PropertyClass) {
				pay = sim.TogglePropertyRentalPayload{
					PropertyID:      prop.EntityID,
					IsPrimary:       false,
					UseMode:         prop.UseMode,
					ManagedByAgency: !prop.ManagedByAgency,
				}
			} else {
				inResCity := items.HomeQuote != nil && prop.CityName == items.HomeQuote.CityName
				nextUse := sim.PropUseVacation
				nextAgency := false
				switch prop.UseMode {
				case sim.PropUsePrimary:
					nextUse = sim.PropUseRental
					nextAgency = true
				case sim.PropUseRental:
					nextUse = sim.PropUseVacation
					nextAgency = false
				case sim.PropUseVacation:
					if !prop.ManagedByAgency {
						nextUse = sim.PropUseVacation
						nextAgency = true
					} else if inResCity {
						nextUse = sim.PropUsePrimary
						nextAgency = false
					} else {
						nextUse = sim.PropUseRental
						nextAgency = true
					}
				default:
					if prop.IsPrimary {
						nextUse = sim.PropUseRental
						nextAgency = true
					}
				}
				pay = sim.TogglePropertyRentalPayload{
					PropertyID:      prop.EntityID,
					IsPrimary:       nextUse == sim.PropUsePrimary,
					UseMode:         nextUse,
					ManagedByAgency: nextAgency,
				}
			}
			raw, _ := sim.MarshalPayload(pay)
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTogglePropertyRental, Payload: raw})
		}
	}
	return m, nil
}

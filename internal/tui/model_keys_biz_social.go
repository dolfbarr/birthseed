package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

func (m *Model) handleBusinessKey(key string) (tea.Model, tea.Cmd) {
	bizList := m.cachedBusinesses()
	var sectors []wire.SectorOptionDTO
	if c := m.client(); c != nil {
		sectors = c.SectorList()
	}
	if len(bizList) == 0 {
		m.BizFocusLaunch = true
	}
	switch key {
	case "left":
		if len(bizList) > 0 {
			m.BizFocusLaunch = false
		}
	case "right":
		m.BizFocusLaunch = true
	case "up":
		if m.BizFocusLaunch {
			if m.BizSectorCursor > 0 {
				m.BizSectorCursor--
			}
		} else if m.BizCursor > 0 {
			m.BizCursor--
		}
	case "down":
		if m.BizFocusLaunch {
			if m.BizSectorCursor+1 < len(sectors) {
				m.BizSectorCursor++
			}
		} else if m.BizCursor+1 < len(bizList) {
			m.BizCursor++
		}
	case "enter", "n":
		if m.BizSectorCursor < len(sectors) {
			hud := m.cachedHUD()
			seedCap := m.defaultSeedCapital()
			if hud.CashLocal < seedCap {
				req := m.formatMoney(seedCap, hud.CashCurrency)
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					"Not enough cash for startup capital ("+req+" needed).",
					"Недостаточно средств для старта бизнеса (нужно "+req+").")

				return m, nil
			}
			selfManaged := 0
			for _, bz := range bizList {
				if !bz.HasGM {
					selfManaged++
				}
			}
			if selfManaged >= 2 {
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					"Already self-managing 2 businesses — hire a Manager [G] or press [M] to launch with a Manager.",
					"Вы уже управляете 2 бизнесами — наймите директора [G] или нажмите [M] для запуска с директором.")

				return m, nil
			}
			return m, m.previewStartBusiness(sectors[m.BizSectorCursor].ID)
		}
	case "a":
		archs := sim.CanonicalBusinessArchetypes()
		if len(archs) > 0 {
			m.BizArchetypeCursor = (m.BizArchetypeCursor + 1) % len(archs)
			m.BizFocusLaunch = true
			m.snapSectorForArchetype(m.selectedBusinessArchetype())
		}
	case "r":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.LaunchFranchiseNetworkPayload{BusinessID: bz.BusinessID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLaunchFranchiseNetwork, Payload: raw})
		}
	case "k":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			cands := m.client().QueryEligibleCofounders(m.Lang, bz.BusinessID)
			var pid kernel.EntityID
			if len(cands) > 0 {
				pid = cands[0].PersonID
			}
			raw, _ := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: bz.BusinessID, PersonID: pid, EquityBps: 2500})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: raw})
		}
	case "u":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			secPct := 0
			if bz.NextRoundStage == sim.FundingStageSeriesA || bz.NextRoundStage == sim.FundingStageSeriesB {
				secPct = 10
			}
			raw, _ := sim.MarshalPayload(sim.RaiseFundingRoundPayload{BusinessID: bz.BusinessID, SecondaryPct: secPct})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: raw})
		}
	case "b":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			targets := m.client().QueryAcquirableFirms(m.Lang, bz.BusinessID)
			var tgtID kernel.EntityID
			if len(targets) > 0 {
				tgtID = targets[0].FirmID
			}
			raw, _ := sim.MarshalPayload(sim.AcquireFirmPayload{BuyerBusinessID: bz.BusinessID, TargetFirmID: tgtID, LeveragePct: 50})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcquireFirm, Payload: raw})
		}
	case "o":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: bz.BusinessID, SecondarySellPct: 10})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: raw})
		}
	case "m":
		if m.BizSectorCursor < len(sectors) {
			hud := m.cachedHUD()
			seedCap := m.defaultSeedCapital()
			if hud.CashLocal < seedCap {
				req := m.formatMoney(seedCap, hud.CashCurrency)
				m.StatusMsg = kit.PickLang(m.Lang == "ru",
					"Not enough cash for startup capital ("+req+" needed).",
					"Недостаточно средств для старта бизнеса (нужно "+req+").")

				return m, nil
			}
			raw, _ := sim.MarshalPayload(m.startBusinessPayloadForCursor(sectors[m.BizSectorCursor].ID, true))
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
		}
	case "g":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.SetBusinessLeversPayload{
				BusinessID:     bz.BusinessID,
				Headcount:      bz.Headcount,
				PricingLever:   bz.PricingLever,
				MarketingLever: bz.MarketingLever,
				ReinvestLever:  bz.ReinvestLever,
				HasGM:          !bz.HasGM,
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetBusinessLevers, Payload: raw})
		}
	case "t":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.TakeBusinessDebtPayload{BusinessID: bz.BusinessID, Amount: m.scaledUSDToLocal(500_000)})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeBusinessDebt, Payload: raw})
		}
	case "y":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			world := m.cachedWorld()
			var tgtCity sim.CityRow
			curISO := ""
			for _, ci := range world.Cities {
				if ci.IsCurrent {
					curISO = ci.CountryISO3
					break
				}
			}
			for _, ci := range world.Cities {
				if !ci.IsCurrent && !strings.EqualFold(ci.CountryISO3, curISO) {
					tgtCity = ci
					break
				}
			}
			if tgtCity.CityID == 0 {
				for _, ci := range world.Cities {
					if !ci.IsCurrent {
						tgtCity = ci
						break
					}
				}
			}
			raw, _ := sim.MarshalPayload(sim.OpenForeignSubsidiaryPayload{
				BusinessID:   bz.BusinessID,
				TargetCityID: tgtCity.CityID,
				TargetISO3:   tgtCity.CountryISO3,
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdOpenForeignSubsidiary, Payload: raw})
		}
	case "p":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			items := m.cachedItems()
			var cands []kernel.EntityID
			for _, pr := range items.OwnedProperties {
				if pr.IsCommercial && pr.CityName == bz.CityName && sim.IsBusinessCompatibleWithCRE(bz.SectorID, bz.Archetype, pr.PropertyClass) {
					if pr.OccupiedByBusinessID == 0 || pr.OccupiedByBusinessID == bz.BusinessID {
						cands = append(cands, pr.EntityID)
					}
				}
			}
			nextPropID := kernel.EntityID(0)
			if bz.PremisesPropertyID == 0 {
				if len(cands) > 0 {
					nextPropID = cands[0]
				}
			} else {
				for idx, cid := range cands {
					if cid == bz.PremisesPropertyID && idx+1 < len(cands) {
						nextPropID = cands[idx+1]
						break
					}
				}
			}
			raw, _ := sim.MarshalPayload(sim.AssignBusinessPremisesPayload{BusinessID: bz.BusinessID, PropertyID: nextPropID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAssignBusinessPremises, Payload: raw})
		}
	case "x":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bz.BusinessID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: raw})
		}
	case "h":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			nextTier := sim.MenuTierBistro
			switch bz.MenuTier {
			case sim.MenuTierBistro:
				nextTier = sim.MenuTierFineDining
			case sim.MenuTierFineDining:
				nextTier = sim.MenuTierCasual
			}
			raw, _ := sim.MarshalPayload(sim.SetRestaurantOpsPayload{
				BusinessID:        bz.BusinessID,
				MenuTier:          nextTier,
				HygieneBudgetTier: sim.HygieneBudgetStrict,
			})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetRestaurantOps, Payload: raw})
		}
	case "v":
		if m.BizCursor < len(bizList) {
			bz := bizList[m.BizCursor]
			raw, _ := sim.MarshalPayload(sim.ExpandVenueLocationPayload{BusinessID: bz.BusinessID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdExpandVenueLocation, Payload: raw})
		}
	case "s":
		if len(bizList) > 0 {
			m.OpenBusinessLeversModal(false)
			return m, nil
		}
	case "c":
		if len(bizList) > 0 {
			m.OpenBusinessLeversModal(true)
			return m, nil
		}
	case "f":
		m.OpenFamilyOfficeModal()
		return m, nil
	}
	return m, nil
}

func (m *Model) selectedBusinessArchetype() string {
	archs := sim.CanonicalBusinessArchetypes()
	if len(archs) == 0 {
		return sim.BizArchetypeStandard
	}
	idx := kit.ClampInt(m.BizArchetypeCursor, 0, len(archs)-1)
	return archs[idx].ID
}

func (m *Model) activeActorLicenseForSector(sectorID string) string {
	c := m.client()
	if c == nil {
		return ""
	}
	return c.QueryBusinessSetupDefaults(m.Lang, sim.BizArchetypePrivatePractice, sectorID).ActivePracticeLicenseTag
}

func (m *Model) snapSectorForArchetype(archID string) {
	c := m.client()
	if c == nil {
		return
	}
	sectors := c.SectorList()
	if len(sectors) == 0 {
		return
	}
	curSector := ""
	if m.BizSectorCursor >= 0 && m.BizSectorCursor < len(sectors) {
		curSector = sectors[m.BizSectorCursor].ID
	}
	targetSector := c.QueryBusinessSetupDefaults(m.Lang, archID, curSector).SnappedSectorID
	if targetSector == "" || targetSector == curSector {
		return
	}
	for i, s := range sectors {
		if s.ID == targetSector {
			m.BizSectorCursor = i
			return
		}
	}
}

func (m *Model) defaultSeedCapital() kernel.Amount {
	c := m.client()
	if c == nil {
		return kernel.Amount(1_000_000)
	}
	curSector := ""
	sectors := c.SectorList()
	if m.BizSectorCursor >= 0 && m.BizSectorCursor < len(sectors) {
		curSector = sectors[m.BizSectorCursor].ID
	}
	seedCap := c.QueryBusinessSetupDefaults(m.Lang, m.selectedBusinessArchetype(), curSector).DefaultSeedCapital
	if seedCap <= 0 {
		return kernel.Amount(1_000_000)
	}
	return seedCap
}

func (m *Model) startBusinessPayloadForCursor(sectorID string, hireManager bool) sim.StartBusinessPayload {
	arch := m.selectedBusinessArchetype()
	p := sim.StartBusinessPayload{
		SectorID:    sectorID,
		SeedCapital: m.defaultSeedCapital(),
		HireManager: hireManager,
	}
	if arch != sim.BizArchetypeStandard {
		p.Archetype = arch
		if arch == sim.BizArchetypePrivatePractice {
			p.LicenseTag = m.activeActorLicenseForSector(sectorID)
		}
	}
	return p
}

func (m *Model) previewStartBusiness(sectorID string) tea.Cmd {
	raw, _ := sim.MarshalPayload(m.startBusinessPayloadForCursor(sectorID, false))
	return m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: raw})
}

func sortSocialRows(rows []sim.SocialContactRow, sortMode int) []sim.SocialContactRow {
	if sortMode == 0 || len(rows) <= 1 {
		return rows
	}
	out := append([]sim.SocialContactRow(nil), rows...)
	switch sortMode {
	case 1:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].Strength != out[j].Strength {
				return out[i].Strength > out[j].Strength
			}
			return out[i].PersonID < out[j].PersonID
		})
	case 2:
		sort.SliceStable(out, func(i, j int) bool {
			if out[i].AgeYears != out[j].AgeYears {
				return out[i].AgeYears > out[j].AgeYears
			}
			return out[i].PersonID < out[j].PersonID
		})
	}
	return out
}

func (m *Model) visibleSocialGroups(soc sim.SocialView) (contacts, peers, memorial []sim.SocialContactRow) {
	if m.SocialFilterMode == 0 && m.SocialSortMode == 0 {
		return soc.Contacts, soc.Peers, soc.Memorial
	}
	switch m.SocialFilterMode {
	case 4:
		memorial = sortSocialRows(soc.Memorial, m.SocialSortMode)
		return nil, nil, memorial
	case 1, 2, 3:
		for _, c := range soc.Contacts {
			switch m.SocialFilterMode {
			case 1:
				if socialContactBucket(c) == 0 {
					contacts = append(contacts, c)
				}
			case 2:
				if socialContactBucket(c) == 1 {
					contacts = append(contacts, c)
				}
			case 3:
				if b := socialContactBucket(c); b >= 2 {
					contacts = append(contacts, c)
				}
			}
		}
		contacts = sortSocialRows(contacts, m.SocialSortMode)
		return contacts, nil, nil
	default:
		contacts = sortSocialRows(soc.Contacts, m.SocialSortMode)
		peers = sortSocialRows(soc.Peers, m.SocialSortMode)
		memorial = sortSocialRows(soc.Memorial, m.SocialSortMode)
		return contacts, peers, memorial
	}
}

func (m *Model) visibleSocialContacts(soc sim.SocialView) []sim.SocialContactRow {
	contacts, peers, memorial := m.visibleSocialGroups(soc)
	all := make([]sim.SocialContactRow, 0, len(contacts)+len(peers)+len(memorial))
	all = append(all, contacts...)
	all = append(all, peers...)
	all = append(all, memorial...)
	return all
}

func (m *Model) socialFilterLabel(ru bool) string {
	switch m.SocialFilterMode {
	case 1:
		return kit.PickLang(ru, "Family", "Семья")
	case 2:
		return kit.PickLang(ru, "Partner", "Пара")
	case 3:
		return kit.PickLang(ru, "Network", "Связи")
	case 4:
		return kit.PickLang(ru, "Memorial", "Память")
	default:
		return kit.PickLang(ru, "All", "Все")
	}
}

func (m *Model) socialSortLabel(ru bool) string {
	switch m.SocialSortMode {
	case 1:
		return kit.PickLang(ru, "Trust", "Дов.")
	case 2:
		return kit.PickLang(ru, "Age", "Возраст")
	default:
		return kit.PickLang(ru, "Default", "Умолч.")
	}
}

func (m *Model) handleSocialKey(key string) (tea.Model, tea.Cmd) {
	soc := m.cachedSocial()
	all := m.visibleSocialContacts(soc)
	switch key {
	case "z":
		m.SocialFilterMode = (m.SocialFilterMode + 1) % 5
		m.SocialCursor = 0
		m.setPaneOffset("social_contacts", 0)
		return m, nil
	case "s":
		m.SocialSortMode = (m.SocialSortMode + 1) % 3
		m.SocialCursor = 0
		m.setPaneOffset("social_contacts", 0)
		return m, nil
	case "up":
		if m.SocialCursor > 0 {
			m.SocialCursor--
		}
	case "down":
		if m.SocialCursor+1 < len(all) {
			m.SocialCursor++
		}
	case "g", "enter":
		if m.SocialCursor < len(all) {
			if !all[m.SocialCursor].Alive {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "You cannot interact with someone who has passed away.", "Нельзя взаимодействовать с умершим человеком.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "deepen_bond"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
		}
	case "v":
		if m.SocialCursor < len(all) {
			if !all[m.SocialCursor].Alive {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "You cannot interact with someone who has passed away.", "Нельзя взаимодействовать с умершим человеком.")
				return m, nil
			}
		}
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Available from age 18.", "Доступно с 18 лет.")
			return m, nil
		}
		if !soc.CanAffordGift {
			if m.Lang == "ru" {
				m.StatusMsg = fmt.Sprintf("Недостаточно средств для подарка (нужно %s).", soc.GiftCostText)
			} else {
				m.StatusMsg = fmt.Sprintf("Not enough cash to send a gift (need %s).", soc.GiftCostText)
			}
			return m, nil
		}
		if m.SocialCursor < len(all) {
			raw, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: all[m.SocialCursor].PersonID, Kind: "gift_support"})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: raw})
		}
	case "d":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Online dating requires age 18+.", "Знакомства онлайн доступны с 18 лет.")
			return m, nil
		}
		m.OpenDatingModal()
		return m, nil
	case "u":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Household finances require age 18+.", "Семейный бюджет доступен с 18 лет.")
			return m, nil
		}
		m.OpenFinanceModal()
		return m, nil
	case "r":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Conflict resolution requires age 18+.", "Урегулирование конфликтов доступно с 18 лет.")
			return m, nil
		}
		m.OpenDisputeModal()
		return m, nil
	case "k":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Contraception & family planning require age 18+.", "Контрацепция и планирование доступны с 18 лет.")
			return m, nil
		}
		m.OpenContraceptionModal()
		return m, nil
	case "o":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Social circles require age 18+.", "Круги общения доступны с 18 лет.")
			return m, nil
		}
		m.OpenSocialCirclesModal()
		return m, nil
	case "n":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "VIP pins require age 18+.", "Закрепление VIP доступно с 18 лет.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.IsPeer {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Select a living contact to pin.", "Выберите живого контакта для приоритета.")
				return m, nil
			}
			nextPin := "pin_high"
			switch target.PinLevel {
			case "pin_high":
				nextPin = "pin_low"
			case "pin_low":
				nextPin = "pin_normal"
			}
			raw, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: target.PersonID, Pin: nextPin})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: raw})
		}
	case "t":
		m.SocialShowPeers = !m.SocialShowPeers
		return m, nil
	case "y":
		m.OpenFamilyTreeModal(false)
		return m, nil
	case "a":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Romance actions require age 18+.", "Романтика доступна с 18 лет.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.IsPeer {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Select a living contact to take a romance or dating action.", "Выберите живого контакта для действия.")
				return m, nil
			}
			if hint := selectPrimarySocialAction(target.AvailableActions); hint != nil {
				return m, m.queuePreview(kernel.CommandEnvelope{Type: hint.CommandType, Payload: hint.Payload})
			}
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "No dating or courtship action available for this contact right now.", "Для этого контакта сейчас нет романтических действий.")
			return m, nil
		}
	case "x":
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			for _, h := range target.AvailableActions {
				if h.Kind == "unmatch" || h.Kind == "break_up" {
					return m, m.queuePreview(kernel.CommandEnvelope{Type: h.CommandType, Payload: h.Payload})
				}
			}
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "No active match or relationship to end for this contact.", "Нет активного матча или романа с этим контактом.")
			return m, nil
		}
	case "m":
		if m.cachedHUD().AgeYears < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Marriage requires age 18+.", "Брак доступен с 18 лет.")
			return m, nil
		}
		for _, c := range soc.Contacts {
			if c.Alive && c.Relation == "spouse" && c.Stage != sim.StageDivorced && c.Stage != sim.StageWidowed {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Character is already married.", "Персонаж уже состоит в браке.")
				return m, nil
			}
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "You cannot marry someone who has passed away.", "Нельзя вступить в брак с умершим человеком.")
				return m, nil
			}
			if isBloodRelativeRelation(target.Relation) {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Cannot marry a close family member.", "Нельзя вступить в брак с близким родственником.")
				return m, nil
			}
			if target.AgeYears < 18 {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Select a living adult contact for marriage.", "Выберите взрослого живого контакта для брака.")
				return m, nil
			}
			if !target.CanMarryDirect {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Build courtship to Engaged (or long-term Trust 75+) before marriage.", "Сначала постройте отношения до помолвки (или долгосрочного доверия 75+).")
				return m, nil
			}
			m.OpenWeddingModal(target.PersonID)
			return m, nil
		}
	case "h":
		age := m.cachedHUD().AgeYears
		if age < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Family planning opens at age 18+.", "Планирование семьи доступно с 18 лет.")
			return m, nil
		}
		m.OpenFamilyPlanModal()
		return m, nil
	case "c":
		m.OpenParentingModal()
		return m, nil
	case "f":
		m.OpenElderCareModal()
		return m, nil
	case "b":
		age := m.cachedHUD().AgeYears
		if age < 18 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Wills & estate planning require age 18+.", "Завещание и страхование жизни доступны с 18 лет.")
			return m, nil
		}
		m.OpenEstateModal()
		return m, nil
	case "alt+w":
		if !m.IsSandboxMode() {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Switching characters is available in Sandbox mode only.", "Переключение персонажа доступно только в режиме Песочницы.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			target := all[m.SocialCursor]
			if !target.Alive || target.AgeYears < 18 {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "Target character must be alive and at least age 18.", "Персонаж для переключения должен быть жив и старше 18 лет.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: target.PersonID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: raw})
		}
	case "p":
		hud := m.cachedHUD()
		if hud.Alive && hud.AgeYears < 55 {
			m.StatusMsg = kit.PickLang(m.Lang == "ru", "Succession requires retirement (age 55+) or end of life.", "Передача наследства доступна с 55 лет или в конце жизни.")
			return m, nil
		}
		if m.SocialCursor < len(all) {
			raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: all[m.SocialCursor].PersonID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw})
		}
	}
	return m, nil
}

func (m *Model) handleWorldKey(key string) (tea.Model, tea.Cmd) {
	world := m.cachedWorld()
	switch key {
	case "up":
		if m.CityCursor > 0 {
			m.CityCursor--
		}
	case "down":
		if m.CityCursor+1 < len(world.Cities) {
			m.CityCursor++
		}
	case "r", "enter":
		if m.CityCursor < len(world.Cities) {
			if world.Cities[m.CityCursor].IsCurrent {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "You already live in this city.", "Вы уже живёте в этом городе.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: world.Cities[m.CityCursor].CityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: raw})
		}
	case "g":
		m.OpenGlobalSearch()
	case "x":
		m.OpenVisaMatrixModal()
	case "c":
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) && !world.Cities[m.CityCursor].IsCurrent {
			m.AddCityToComparison(world.Cities[m.CityCursor].DefID)
		}
		m.OpenCityCompareModal()
	case "[":
		m.cycleTabPaneFocus(-1)
	case "]":
		m.cycleTabPaneFocus(1)
	case "v":
		targetISO := ""
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			targetISO = world.Cities[m.CityCursor].CountryISO3
		}
		m.OpenMobilityModal(targetISO)
	case "t":
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			if world.Cities[m.CityCursor].IsCurrent {
				m.StatusMsg = kit.PickLang(m.Lang == "ru", "You already live in this city.", "Вы уже живёте в этом городе.")
				return m, nil
			}
			raw, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: world.Cities[m.CityCursor].CityID})
			return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: raw})
		}
	case "k":
		m.ForkTimeline()
	case "o":
		m.OpenCivicModal()
	case "y":
		raw, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw})
	case "b":
		m.SwitchNextTimeline()
	case "d":
		m.OpenTimelineDiff()
	case "m":
		var cityID kernel.EntityID
		cityDefID := ""
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			cityID = world.Cities[m.CityCursor].CityID
			cityDefID = world.Cities[m.CityCursor].DefID
		}
		m.OpenMortgageModalForCity(cityID, cityDefID, "")
	case "e":
		m.OpenLifeReview()
	case "p":
		targetISO := ""
		if m.CityCursor >= 0 && m.CityCursor < len(world.Cities) {
			targetISO = world.Cities[m.CityCursor].CountryISO3
		}
		m.OpenTravelModal(targetISO)
	case "f":
		m.OpenRemittanceModal()
	}
	return m, nil
}

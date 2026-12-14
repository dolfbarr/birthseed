package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"worldline/internal/domain/modern"
)

// clickRegion maps a rendered screen rectangle (inclusive 0-based terminal cells) to a mouse click action.
type clickRegion struct {
	X1, Y1 int
	X2, Y2 int
	Action func(*Model) tea.Cmd
}

func (m *Model) clearHits() {
	m.hits = m.hits[:0]
	m.paneRects = m.paneRects[:0]
}

func (m *Model) addHit(x1, y1, x2, y2 int, fn func(*Model) tea.Cmd) {
	if fn == nil || x2 < x1 || y2 < y1 {
		return
	}
	m.hits = append(m.hits, clickRegion{X1: x1, Y1: y1, X2: x2, Y2: y2, Action: fn})
}

// handleMouse dispatches left-click hit-boxes and mouse wheel scrolling across all views and modals.
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		return m.handleWheel(-1, msg.X, msg.Y)
	case tea.MouseButtonWheelDown:
		return m.handleWheel(1, msg.X, msg.Y)
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return m, nil
		}
		// Ensure hit-boxes are populated even if Update receives a mouse event before View in headless tests.
		if len(m.hits) == 0 {
			_ = m.RenderFrame()
		}
		// Iterate in reverse so topmost overlays and buttons take precedence.
		for i := len(m.hits) - 1; i >= 0; i-- {
			r := m.hits[i]
			if msg.X >= r.X1 && msg.X <= r.X2 && msg.Y >= r.Y1 && msg.Y <= r.Y2 {
				cmd := r.Action(m)
				return m, cmd
			}
		}
	default:
	}
	return m, nil
}

func (m *Model) handleWheel(delta, mouseX, mouseY int) (tea.Model, tea.Cmd) {
	// Ensure paneRects are populated in headless desktop wheel dispatch before first RenderFrame.
	if len(m.paneRects) == 0 && !m.isModalBlockingClock() && (mouseX > 0 || mouseY > 0) {
		_ = m.RenderFrame()
	}
	for i := len(m.paneRects) - 1; i >= 0; i-- {
		pr := m.paneRects[i]
		if pr.MaxOffset > 0 && mouseX >= pr.X1 && mouseX <= pr.X2 && mouseY >= pr.Y1 && mouseY <= pr.Y2 {
			next := m.scrollPane(pr.ID, delta*3, pr.MaxOffset)
			switch pr.ID {
			case "desk_story":
				m.JournalScroll = next
			case "journal_graph_events":
				m.GraphEventScroll = next
			case "life_dossier":
				m.LifeReviewScroll = next
			case "memoir_body":
				m.MemoirScroll = next
			case "actions_hub_list":
				m.HubScroll = next
				_, rows := m.currentHubActions()
				if len(rows) > 0 {
					visH := maxInt(pr.Y2-pr.Y1+1, 1)
					if m.HubActionCursor < m.HubScroll {
						m.HubActionCursor = m.HubScroll
					} else if m.HubActionCursor >= m.HubScroll+visH {
						m.HubActionCursor = minInt(m.HubScroll+visH-1, len(rows)-1)
					}
				}
			}
			return m, nil
		}
	}
	if m.ActivePreview != nil {
		if maxOff := m.maxOffsetForPane("preview_body"); maxOff > 0 {
			m.scrollPane("preview_body", delta*3, maxOff)
		}
		return m, nil
	}
	if m.ShowMemoirReader {
		maxOff := m.maxOffsetForPane("memoir_body")
		next := m.scrollPane("memoir_body", delta*3, maxOff)
		m.MemoirScroll = next
		return m, nil
	}
	if m.ShowDiff {
		if maxOff := m.maxOffsetForPane("timeline_diff"); maxOff > 0 {
			m.scrollPane("timeline_diff", delta*3, maxOff)
		}
		return m, nil
	}
	if m.ShowSettings {
		m.SettingsCursor = clampInt(m.SettingsCursor+delta, 0, settingsRowCount-1)
		return m, nil
	}
	if m.ShowAutopilotModal {
		m.AutopilotCursor = clampInt(m.AutopilotCursor+delta, 0, autopilotModalRowCount-1)
		return m, nil
	}
	if m.ShowCrimeModal {
		cv := m.Engine.QueryCrimeLegal(m.Lang)
		if cv.Incarcerated {
			m.CrimeCursor = clampInt(m.CrimeCursor+delta, 0, maxInt(len(cv.Routines)-1, 0))
		} else if m.CrimeTab == 1 {
			m.CrimeCursor = clampInt(m.CrimeCursor+delta, 0, maxInt(len(cv.Syndicate.Rackets)-1, 0))
			if maxOff := m.maxOffsetForPane("crime_syndicate"); maxOff > 0 {
				m.scrollPane("crime_syndicate", delta, maxOff)
			}
		} else if m.CrimeTab == 2 {
			cl := m.Engine.QueryCivilLegal(m.Lang)
			m.CrimeCursor = clampInt(m.CrimeCursor+delta, 0, maxInt(len(cl.ActiveCases)+len(cl.FileOptions)-1, 0))
			if maxOff := m.maxOffsetForPane("crime_civil"); maxOff > 0 {
				m.scrollPane("crime_civil", delta, maxOff)
			}
		} else {
			m.CrimeCursor = clampInt(m.CrimeCursor+delta, 0, maxInt(len(cv.Offenses)-1, 0))
		}
		return m, nil
	}
	if m.ShowCivicModal {
		cv := m.Engine.QueryCivicOffice(m.Lang)
		limit := len(cv.Ladder) - 1
		if m.CivicTab == 1 {
			limit = len(cv.CampaignActions) + len(cv.Policies) - 1
		}
		m.CivicCursor = clampInt(m.CivicCursor+delta, 0, maxInt(limit, 0))
		return m, nil
	}
	if m.ShowActionsHub {
		_, rows := m.currentHubActions()
		if len(rows) > 0 {
			m.HubActionCursor = clampInt(m.HubActionCursor+delta, 0, len(rows)-1)
			if m.HubActionCursor < m.HubScroll {
				m.HubScroll = m.HubActionCursor
			}
			m.setPaneOffset("actions_hub_list", m.HubScroll)
		} else {
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.setPaneOffset("actions_hub_list", 0)
		}
		return m, nil
	}
	if m.ShowMortgageModal {
		maxPreset := 3
		cls, tier, rt, term, useMode := m.mortgageConfig()
		if q := m.Engine.EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil && len(q.Presets) > 0 {
			maxPreset = len(q.Presets) - 1
		}
		m.MortPresetCursor = clampInt(m.MortPresetCursor+delta, 0, maxPreset)
		return m, nil
	}
	if m.ShowHousingModal {
		rows := buildHousingChoices(m.Engine.QueryHousingSummary(m.Lang), m.MeasurementUnits, m.Lang == "ru")
		m.HousingCursor = clampInt(m.HousingCursor+delta, 0, maxInt(len(rows)-1, 0))
		return m, nil
	}
	if m.ShowCreditModal {
		loans := m.Engine.QueryLoans(m.Lang)
		m.CreditCursor = clampInt(m.CreditCursor+delta, 0, maxInt(len(loans)-1, 0))
		return m, nil
	}
	if m.ShowRetirementModal {
		rv := m.Engine.QueryRetirement(m.Lang)
		m.RetirementCursor = clampInt(m.RetirementCursor+delta, 0, maxInt(len(rv.Accounts)-1, 0))
		return m, nil
	}
	if m.ShowJobSearchModal {
		ch := m.Engine.QueryCharacter(m.Lang)
		m.CareerCursor = clampInt(m.CareerCursor+delta, 0, maxInt(len(ch.Careers)-1, 0))
		return m, nil
	}
	if m.ShowCredentialsModal {
		rows := credentialModalRows(m.Engine.QueryCredentials(m.Lang, m.CredShowAll))
		m.CredCursor = clampInt(m.CredCursor+delta, 0, maxInt(len(rows)-1, 0))
		return m, nil
	}
	if m.ShowPlansModal {
		entries := plansModalEntries(m.Engine.QuerySubscriptions(m.Lang))
		m.PlansCursor = clampInt(m.PlansCursor+delta, 0, maxInt(len(entries)-1, 0))
		return m, nil
	}
	if m.ShowDatingModal {
		m.DatingModalCursor = clampInt(m.DatingModalCursor+delta, 0, datingModalRowCount-1)
		return m, nil
	}
	if m.ShowFinanceModal {
		m.FinanceModalCursor = clampInt(m.FinanceModalCursor+delta, 0, financeModalRowCount-1)
		return m, nil
	}
	if m.ShowDisputeModal {
		m.DisputeModalCursor = clampInt(m.DisputeModalCursor+delta, 0, len(disputeActionOrder)-1)
		return m, nil
	}
	if m.ShowContraceptionModal {
		m.ContraceptionModalCursor = clampInt(m.ContraceptionModalCursor+delta, 0, contraceptionModalRowCount-1)
		return m, nil
	}
	if m.ShowSocialCirclesModal {
		m.SocialCirclesCursor = clampInt(m.SocialCirclesCursor+delta, 0, socialCirclesRowCount-1)
		m.syncSocialCirclesEditPrioFromState()
		return m, nil
	}
	if m.ShowIdentityModal {
		m.IdentityModalCursor = clampInt(m.IdentityModalCursor+delta, 0, identityModalRowCount-1)
		m.IdentityModalNotice = ""
		return m, nil
	}
	if m.ShowFamilyPlanModal {
		m.FamilyPlanModalCursor = clampInt(m.FamilyPlanModalCursor+delta, 0, familyPlanModalRowCount-1)
		m.FamilyPlanNotice = ""
		return m, nil
	}
	if m.ShowEstateModal {
		m.EstateModalCursor = clampInt(m.EstateModalCursor+delta, 0, estateModalRowCount-1)
		m.EstateNotice = ""
		return m, nil
	}
	if m.ShowMobilityModal {
		if rc := m.mobilityRowCount(); rc > 0 {
			m.MobilityCursor = clampInt(m.MobilityCursor+delta, 0, rc-1)
		}
		m.MobilityNotice = ""
		return m, nil
	}
	if m.ShowWeddingModal {
		m.WeddingCursor = clampInt(m.WeddingCursor+delta, 0, weddingModalRowCount-1)
		m.WeddingNotice = ""
		return m, nil
	}
	if m.ShowTravelModal {
		dests := m.Engine.QueryTravelCatalog(m.Lang)
		if len(dests) > 0 {
			m.TravelCursor = clampInt(m.TravelCursor+delta, 0, len(dests)-1)
		}
		m.TravelNotice = ""
		return m, nil
	}
	if m.ShowFamilyTreeModal {
		if delta > 0 {
			_, _ = m.handleFamilyTreeModalKey("down")
		} else {
			_, _ = m.handleFamilyTreeModalKey("up")
		}
		return m, nil
	}
	if m.ShowBucketListModal {
		if delta > 0 {
			_, _ = m.handleBucketListModalKey("down")
		} else {
			_, _ = m.handleBucketListModalKey("up")
		}
		return m, nil
	}
	if m.ShowEducationModal {
		cat := m.Engine.QueryEducationCatalog(m.Lang)
		if len(cat.Degrees) > 0 && len(cat.Faculties) > 0 {
			m.EduTierCursor = clampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
			selDeg := cat.Degrees[m.EduTierCursor]
			eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
			if len(eligFacs) == 0 {
				eligFacs = cat.Faculties
			}
			switch m.EduStep {
			case 0:
				m.EduTierCursor = clampInt(m.EduTierCursor+delta, 0, len(cat.Degrees)-1)
				m.EduFacultyCursor = 0
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			case 1:
				m.EduFacultyCursor = clampInt(m.EduFacultyCursor+delta, 0, len(eligFacs)-1)
				m.EduUniCursor = 0
				m.EduSpecCursor = 0
				m.EduPayMode = ""
			case 2:
				selFac := eligFacs[clampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)]
				minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
				unis := m.Engine.QueryDomesticUniOptions(m.Lang, selDeg.Tier, selFac.ID, minorID)
				m.EduUniCursor = clampInt(m.EduUniCursor+delta, 0, maxInt(len(unis)-1, 0))
				m.EduPayMode = ""
			default:
				selFac := eligFacs[clampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)]
				m.EduSpecCursor = clampInt(m.EduSpecCursor+delta, 0, maxInt(len(selFac.Specializations)-1, 0))
			}
		}
		return m, nil
	}
	if m.ShowLifeReview {
		m.LifeReviewScroll = maxInt(m.LifeReviewScroll+delta*2, 0)
		return m, nil
	}
	if m.ShowJournalGraph {
		m.GraphEventScroll = maxInt(m.GraphEventScroll+delta, 0)
		return m, nil
	}
	if m.ShowGlobalSearch {
		matches := m.Engine.SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
		m.GlobalSearchCursor = clampInt(m.GlobalSearchCursor+delta, 0, maxInt(len(matches)-1, 0))
		return m, nil
	}
	if m.ShowEndScreen {
		sum := m.Engine.QueryLifeSummary(m.Lang)
		m.EndHeirCursor = clampInt(m.EndHeirCursor+delta, 0, maxInt(len(sum.Heirs)-1, 0))
		return m, nil
	}
	if m.ShowLaunchFork {
		if m.LaunchMode == modern.LaunchModeRandomBirth {
			m.cycleLaunchBirthRegion(delta)
		} else {
			matches := m.Engine.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
			m.LaunchCityCursor = clampInt(m.LaunchCityCursor+delta, 0, maxInt(len(matches)-1, 0))
		}
		return m, nil
	}

	if m.isModalBlockingClock() || m.ShowHelp || m.ShowBookMode {
		return m, nil
	}

	switch m.ActiveTab {
	case TabDesk:
		m.JournalScroll = maxInt(m.JournalScroll+delta*2, 0)
	case TabCareer:
		ch := m.Engine.QueryCharacter(m.Lang)
		m.CareerCursor = clampInt(m.CareerCursor+delta, 0, maxInt(len(ch.Careers)-1, 0))
	case TabBusiness:
		sectors := m.Engine.Bundle.SectorList()
		bizList := m.Engine.QueryBusinesses(m.Lang)
		if len(bizList) == 0 || m.BizFocusLaunch {
			m.BizSectorCursor = clampInt(m.BizSectorCursor+delta, 0, maxInt(len(sectors)-1, 0))
		} else {
			m.BizCursor = clampInt(m.BizCursor+delta, 0, maxInt(len(bizList)-1, 0))
		}
	case TabMarkets:
		if !m.ProMarketsMode {
			m.EasyMarketCursor = clampInt(m.EasyMarketCursor+delta, 0, 2)
		} else {
			mkts := m.Engine.QueryMarkets(m.Lang, 0, 0)
			m.MarketCursor = clampInt(m.MarketCursor+delta, 0, maxInt(len(mkts.Equities)-1, 0))
		}
	case TabItems:
		items := m.Engine.QueryItems(m.Lang)
		filteredCat := m.filteredStoreCatalog(items)
		if m.ItemsFocusCatalog || len(items.OwnedItems)+len(items.OwnedProperties) == 0 {
			m.ItemCatalogCursor = clampInt(m.ItemCatalogCursor+delta, 0, maxInt(len(filteredCat)-1, 0))
		} else {
			m.ItemOwnedCursor = clampInt(m.ItemOwnedCursor+delta, 0, maxInt(len(items.OwnedItems)+len(items.OwnedProperties)-1, 0))
		}
	case TabCashflow:
		m.setPaneOffset("cashflow_in", maxInt(m.paneOffset("cashflow_in")+delta, 0))
		m.setPaneOffset("cashflow_out", maxInt(m.paneOffset("cashflow_out")+delta, 0))
	case TabSocial:
		soc := m.Engine.QuerySocial(m.Lang)
		total := len(soc.Contacts) + len(soc.Peers) + len(soc.Memorial)
		m.SocialCursor = clampInt(m.SocialCursor+delta, 0, maxInt(total-1, 0))
	case TabWorld:
		w := m.Engine.QueryWorld(m.Lang)
		m.CityCursor = clampInt(m.CityCursor+delta, 0, maxInt(len(w.Cities)-1, 0))
	}
	return m, nil
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

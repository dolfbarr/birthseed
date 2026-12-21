package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/tui/kit"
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
	if m.hitRegistry != nil {
		m.hitRegistry.Clear()
	}
	if m.scrollTracker != nil {
		m.scrollTracker.ClearRects()
	}
}

func (m *Model) addHit(x1, y1, x2, y2 int, fn func(*Model) tea.Cmd) {
	if fn == nil || x2 < x1 || y2 < y1 {
		return
	}
	m.hits = append(m.hits, clickRegion{X1: x1, Y1: y1, X2: x2, Y2: y2, Action: fn})
	m.ensureHits().Add(x1, y1, x2, y2, func() tea.Cmd { return fn(m) })
}

// handleMouse dispatches left-click hit-boxes and mouse wheel scrolling across all views and modals.
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	m.reconcileDerivedModals()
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
				m.reconcileDerivedModals()
				return m, cmd
			}
		}
	default:
	}
	return m, nil
}

func (m *Model) handleWheel(delta, mouseX, mouseY int) (tea.Model, tea.Cmd) {
	top := m.topModal()
	// Ensure paneRects are populated in headless desktop/modal wheel dispatch before first RenderFrame.
	if len(m.paneRects) == 0 && (mouseX > 0 || mouseY > 0) {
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

	if top != nil {
		btn := tea.MouseButtonWheelDown
		if delta < 0 {
			btn = tea.MouseButtonWheelUp
		}
		top.HandleWheel(tea.MouseMsg{Button: btn, X: mouseX, Y: mouseY}, m.newModalContext())
		return m, nil
	}

	if m.isModalBlockingClock() || m.ShowBookMode {
		return m, nil
	}

	switch m.ActiveTab {
	case TabDesk:
		m.JournalScroll = maxInt(m.JournalScroll+delta*2, 0)
	case TabCareer:
		ch := m.cachedCharacter()
		m.CareerCursor = clampInt(m.CareerCursor+delta, 0, maxInt(len(ch.Careers)-1, 0))
	case TabBusiness:
		sectors := m.client().SectorList()
		bizList := m.cachedBusinesses()
		if len(bizList) == 0 || m.BizFocusLaunch {
			m.BizSectorCursor = clampInt(m.BizSectorCursor+delta, 0, maxInt(len(sectors)-1, 0))
		} else {
			m.BizCursor = clampInt(m.BizCursor+delta, 0, maxInt(len(bizList)-1, 0))
		}
	case TabMarkets:
		if !m.ProMarketsMode {
			m.EasyMarketCursor = clampInt(m.EasyMarketCursor+delta, 0, 2)
		} else if m.MarketsFocusBonds {
			mkts := m.cachedMarkets()
			m.BondCursor = clampInt(m.BondCursor+delta, 0, maxInt(len(mkts.Bonds)-1, 0))
		} else {
			mkts := m.cachedMarkets()
			visEq := m.visibleMarketEquities(mkts)
			m.MarketCursor = clampInt(m.MarketCursor+delta, 0, maxInt(len(visEq)-1, 0))
		}
	case TabItems:
		items := m.cachedItems()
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
		soc := m.cachedSocial()
		total := len(m.visibleSocialContacts(soc))
		m.SocialCursor = clampInt(m.SocialCursor+delta, 0, maxInt(total-1, 0))
	case TabWorld:
		w := m.cachedWorld()
		m.CityCursor = clampInt(m.CityCursor+delta, 0, maxInt(len(w.Cities)-1, 0))
	}
	return m, nil
}

func clampInt(v, lo, hi int) int {
	return kit.ClampInt(v, lo, hi)
}

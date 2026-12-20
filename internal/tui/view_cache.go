package tui

import (
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

type tuiViewCacheKey struct {
	worldGen    uint64
	state       wire.StateCacheKey
	displayCurr string
	units       string
	lang        string
	timelineID  string
	branchCount int
}

type actionsHubCacheKey struct {
	base               tuiViewCacheKey
	isSandbox          bool
	queueSeq           uint64
	queueLen           int
	queueHeadRem       int
	careerCursor       int
	bizCursor          int
	bizSectorCursor    int
	bizArchetypeCursor int
	marketCursor       int
	bondCursor         int
	socialCursor       int
	cityCursor         int
	itemCatalogCursor  int
	itemOwnedCursor    int
	itemsFocusCatalog  bool
	itemAisleFilter    string
}

type tuiViewCache struct {
	hudKey tuiViewCacheKey
	hasHUD bool
	hud    sim.HUDView

	charKey tuiViewCacheKey
	hasChar bool
	char    sim.CharacterView

	deskKey      tuiViewCacheKey
	deskMaxChron int
	hasDesk      bool
	desk         sim.DeskView

	bizKey tuiViewCacheKey
	hasBiz bool
	biz    []sim.BusinessRow

	marketsKey tuiViewCacheKey
	hasMarkets bool
	markets    sim.MarketsView

	itemsKey tuiViewCacheKey
	hasItems bool
	items    sim.ItemsView

	cashflowKey tuiViewCacheKey
	hasCashflow bool
	cashflow    sim.CashflowBreakdownView

	socialKey tuiViewCacheKey
	hasSocial bool
	social    sim.SocialView

	worldKey tuiViewCacheKey
	hasWorld bool
	world    sim.WorldView

	bookKey tuiViewCacheKey
	hasBook bool
	book    wire.LifeBookDTO

	hubKey actionsHubCacheKey
	hasHub bool
	hub    sim.ActionsHubView
}

func newTuiViewCache() *tuiViewCache {
	return &tuiViewCache{}
}

func (m *Model) viewCacheKey() tuiViewCacheKey {
	k := tuiViewCacheKey{
		worldGen:    m.worldGen,
		displayCurr: m.DisplayCurrency,
		units:       m.MeasurementUnits,
		lang:        m.Lang,
		timelineID:  m.ActiveTimelineID,
		branchCount: len(m.Timelines),
	}
	c := m.client()
	if c == nil {
		return k
	}
	k.state = c.StateCacheKey()
	if k.state.DisplayCurr != "" {
		k.displayCurr = k.state.DisplayCurr
	}
	if k.state.Units != "" {
		k.units = k.state.Units
	}
	return k
}

func (m *Model) cachedHUD() sim.HUDView {
	if m.client() == nil {
		return sim.HUDView{}
	}
	if m.viewCache == nil {
		return m.client().QueryHUD(m.Lang, m.ActiveTimelineID)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasHUD && m.viewCache.hudKey == k {
		return m.viewCache.hud
	}
	v := m.client().QueryHUD(m.Lang, m.ActiveTimelineID)
	m.viewCache.hud = v
	m.viewCache.hudKey = k
	m.viewCache.hasHUD = true
	return v
}

func (m *Model) cachedCharacter() sim.CharacterView {
	if m.client() == nil {
		return sim.CharacterView{}
	}
	if m.viewCache == nil {
		return m.client().QueryCharacter(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasChar && m.viewCache.charKey == k {
		return m.viewCache.char
	}
	v := m.client().QueryCharacter(m.Lang)
	m.viewCache.char = v
	m.viewCache.charKey = k
	m.viewCache.hasChar = true
	return v
}

func (m *Model) cachedDesk(maxChron int) sim.DeskView {
	if m.client() == nil {
		return sim.DeskView{}
	}
	if m.viewCache == nil {
		return m.client().QueryDesk(m.Lang, maxChron)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasDesk && m.viewCache.deskKey == k && m.viewCache.deskMaxChron == maxChron {
		return m.viewCache.desk
	}
	v := m.client().QueryDesk(m.Lang, maxChron)
	m.viewCache.desk = v
	m.viewCache.deskKey = k
	m.viewCache.deskMaxChron = maxChron
	m.viewCache.hasDesk = true
	return v
}

func (m *Model) cachedBusinesses() []sim.BusinessRow {
	if m.client() == nil {
		return nil
	}
	if m.viewCache == nil {
		return m.client().QueryBusinesses(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasBiz && m.viewCache.bizKey == k {
		return m.viewCache.biz
	}
	v := m.client().QueryBusinesses(m.Lang)
	m.viewCache.biz = v
	m.viewCache.bizKey = k
	m.viewCache.hasBiz = true
	return v
}

func (m *Model) cachedMarkets() sim.MarketsView {
	if m.client() == nil {
		return sim.MarketsView{}
	}
	if m.viewCache == nil {
		return m.client().QueryMarkets(m.Lang, 0, 0)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasMarkets && m.viewCache.marketsKey == k {
		return m.viewCache.markets
	}
	v := m.client().QueryMarkets(m.Lang, 0, 0)
	m.viewCache.markets = v
	m.viewCache.marketsKey = k
	m.viewCache.hasMarkets = true
	return v
}

func (m *Model) cachedItems() sim.ItemsView {
	if m.client() == nil {
		return sim.ItemsView{}
	}
	if m.viewCache == nil {
		return m.client().QueryItems(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasItems && m.viewCache.itemsKey == k {
		return m.viewCache.items
	}
	v := m.client().QueryItems(m.Lang)
	m.viewCache.items = v
	m.viewCache.itemsKey = k
	m.viewCache.hasItems = true
	return v
}

func (m *Model) cachedCashflow() sim.CashflowBreakdownView {
	if m.client() == nil {
		return sim.CashflowBreakdownView{}
	}
	if m.viewCache == nil {
		return m.client().QueryCashflow(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasCashflow && m.viewCache.cashflowKey == k {
		return m.viewCache.cashflow
	}
	v := m.client().QueryCashflow(m.Lang)
	m.viewCache.cashflow = v
	m.viewCache.cashflowKey = k
	m.viewCache.hasCashflow = true
	return v
}

func (m *Model) cachedSocial() sim.SocialView {
	if m.client() == nil {
		return sim.SocialView{}
	}
	if m.viewCache == nil {
		return m.client().QuerySocial(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasSocial && m.viewCache.socialKey == k {
		return m.viewCache.social
	}
	v := m.client().QuerySocial(m.Lang)
	m.viewCache.social = v
	m.viewCache.socialKey = k
	m.viewCache.hasSocial = true
	return v
}

func (m *Model) cachedWorld() sim.WorldView {
	if m.client() == nil {
		return sim.WorldView{}
	}
	if m.viewCache == nil {
		return m.client().QueryWorld(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasWorld && m.viewCache.worldKey == k {
		return m.viewCache.world
	}
	v := m.client().QueryWorld(m.Lang)
	m.viewCache.world = v
	m.viewCache.worldKey = k
	m.viewCache.hasWorld = true
	return v
}

func (m *Model) cachedLifeBook() wire.LifeBookDTO {
	if m.client() == nil {
		return wire.LifeBookDTO{}
	}
	voice := m.memoirVoice()
	scope := m.memoirScope()
	if m.viewCache == nil || voice != "third_person" || scope != "current_life" {
		return m.client().QueryLifeBookWithOptions(m.Lang, voice, scope)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasBook && m.viewCache.bookKey == k {
		return m.viewCache.book
	}
	v := m.client().QueryLifeBookWithOptions(m.Lang, voice, scope)
	m.viewCache.book = v
	m.viewCache.bookKey = k
	m.viewCache.hasBook = true
	return v
}

func (m *Model) cachedActionsHub() sim.ActionsHubView {
	if m.client() == nil {
		return sim.ActionsHubView{}
	}
	if m.viewCache == nil {
		return m.client().QueryActionsHub(m.Lang, m.buildActionHubContext())
	}
	headRem := 0
	if len(m.DecisionQueue) > 0 {
		headRem = m.DecisionQueue[0].RemainingMonths
	}
	hk := actionsHubCacheKey{
		base:               m.viewCacheKey(),
		isSandbox:          m.IsSandboxMode(),
		queueSeq:           m.QueueSeq,
		queueLen:           len(m.DecisionQueue),
		queueHeadRem:       headRem,
		careerCursor:       m.CareerCursor,
		bizCursor:          m.BizCursor,
		bizSectorCursor:    m.BizSectorCursor,
		bizArchetypeCursor: m.BizArchetypeCursor,
		marketCursor:       m.MarketCursor,
		bondCursor:         m.BondCursor,
		socialCursor:       m.SocialCursor,
		cityCursor:         m.CityCursor,
		itemCatalogCursor:  m.ItemCatalogCursor,
		itemOwnedCursor:    m.ItemOwnedCursor,
		itemsFocusCatalog:  m.ItemsFocusCatalog,
		itemAisleFilter:    m.ItemAisleFilter,
	}
	if m.viewCache.hasHub && m.viewCache.hubKey == hk {
		return m.viewCache.hub
	}
	v := m.client().QueryActionsHub(m.Lang, m.buildActionHubContext())
	m.viewCache.hub = v
	m.viewCache.hubKey = hk
	m.viewCache.hasHub = true
	return v
}

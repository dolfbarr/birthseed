package tui

import (
	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

type tuiViewCacheKey struct {
	engine        *sim.Engine
	state         *kernel.WorldState
	epoch         uint64
	compSeq       uint64
	graphRev      uint64
	tick          kernel.Tick
	cadence       kernel.TurnCadence
	actorID       kernel.EntityID
	actorAlive    bool
	focus         kernel.FocusMode
	chronLen      int
	chronSeq      uint64
	intrCount     int
	oppCount      int
	storyteller   string
	pronounPolicy string
	displayCurr   string
	units         string
	lang          string
	timelineID    string
	branchCount   int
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
		engine:      m.Engine,
		displayCurr: m.DisplayCurrency,
		units:       m.MeasurementUnits,
		lang:        m.Lang,
		timelineID:  m.ActiveTimelineID,
		branchCount: len(m.Timelines),
	}
	if m.Engine == nil {
		return k
	}
	k.epoch = m.Engine.StateMutationSeq()
	if m.Engine.Components != nil {
		k.compSeq = m.Engine.Components.WriteSeq()
	}
	if m.Engine.DisplayCurrency() != "" {
		k.displayCurr = m.Engine.DisplayCurrency()
	}
	if m.Engine.MeasurementUnits() != "" {
		k.units = m.Engine.MeasurementUnits()
	}
	ws := m.Engine.State
	k.state = ws
	if ws == nil {
		return k
	}
	if ws.Graph != nil {
		k.graphRev = ws.Graph.Revision()
	}
	k.tick = ws.Clock.Tick
	k.cadence = ws.Clock.Cadence
	k.actorID = ws.ActiveActorID
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		k.actorAlive = actor.Alive
		if pc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](actor, m.Engine.Components, modern.CompPerson); ok {
			k.pronounPolicy = pc.PronounPolicy
		}
	}
	k.focus = ws.Focus
	k.chronLen = len(ws.Chronicle)
	k.chronSeq = ws.ChronSeqCounter
	k.intrCount = len(ws.PendingInterrupts)
	k.oppCount = len(ws.Opportunities)
	k.storyteller = ws.StorytellerPreset
	return k
}

func (m *Model) cachedHUD() sim.HUDView {
	if m.Engine == nil {
		return sim.HUDView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasHUD && m.viewCache.hudKey == k {
		return m.viewCache.hud
	}
	v := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	m.viewCache.hud = v
	m.viewCache.hudKey = k
	m.viewCache.hasHUD = true
	return v
}

func (m *Model) cachedCharacter() sim.CharacterView {
	if m.Engine == nil {
		return sim.CharacterView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryCharacter(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasChar && m.viewCache.charKey == k {
		return m.viewCache.char
	}
	v := m.Engine.QueryCharacter(m.Lang)
	m.viewCache.char = v
	m.viewCache.charKey = k
	m.viewCache.hasChar = true
	return v
}

func (m *Model) cachedDesk(maxChron int) sim.DeskView {
	if m.Engine == nil {
		return sim.DeskView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryDesk(m.Lang, maxChron)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasDesk && m.viewCache.deskKey == k && m.viewCache.deskMaxChron == maxChron {
		return m.viewCache.desk
	}
	v := m.Engine.QueryDesk(m.Lang, maxChron)
	m.viewCache.desk = v
	m.viewCache.deskKey = k
	m.viewCache.deskMaxChron = maxChron
	m.viewCache.hasDesk = true
	return v
}

func (m *Model) cachedBusinesses() []sim.BusinessRow {
	if m.Engine == nil {
		return nil
	}
	if m.viewCache == nil {
		return m.Engine.QueryBusinesses(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasBiz && m.viewCache.bizKey == k {
		return m.viewCache.biz
	}
	v := m.Engine.QueryBusinesses(m.Lang)
	m.viewCache.biz = v
	m.viewCache.bizKey = k
	m.viewCache.hasBiz = true
	return v
}

func (m *Model) cachedMarkets() sim.MarketsView {
	if m.Engine == nil {
		return sim.MarketsView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryMarkets(m.Lang, 0, 0)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasMarkets && m.viewCache.marketsKey == k {
		return m.viewCache.markets
	}
	v := m.Engine.QueryMarkets(m.Lang, 0, 0)
	m.viewCache.markets = v
	m.viewCache.marketsKey = k
	m.viewCache.hasMarkets = true
	return v
}

func (m *Model) cachedItems() sim.ItemsView {
	if m.Engine == nil {
		return sim.ItemsView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryItems(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasItems && m.viewCache.itemsKey == k {
		return m.viewCache.items
	}
	v := m.Engine.QueryItems(m.Lang)
	m.viewCache.items = v
	m.viewCache.itemsKey = k
	m.viewCache.hasItems = true
	return v
}

func (m *Model) cachedCashflow() sim.CashflowBreakdownView {
	if m.Engine == nil {
		return sim.CashflowBreakdownView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryCashflow(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasCashflow && m.viewCache.cashflowKey == k {
		return m.viewCache.cashflow
	}
	v := m.Engine.QueryCashflow(m.Lang)
	m.viewCache.cashflow = v
	m.viewCache.cashflowKey = k
	m.viewCache.hasCashflow = true
	return v
}

func (m *Model) cachedSocial() sim.SocialView {
	if m.Engine == nil {
		return sim.SocialView{}
	}
	if m.viewCache == nil {
		return m.Engine.QuerySocial(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasSocial && m.viewCache.socialKey == k {
		return m.viewCache.social
	}
	v := m.Engine.QuerySocial(m.Lang)
	m.viewCache.social = v
	m.viewCache.socialKey = k
	m.viewCache.hasSocial = true
	return v
}

func (m *Model) cachedWorld() sim.WorldView {
	if m.Engine == nil {
		return sim.WorldView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryWorld(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasWorld && m.viewCache.worldKey == k {
		return m.viewCache.world
	}
	v := m.Engine.QueryWorld(m.Lang)
	m.viewCache.world = v
	m.viewCache.worldKey = k
	m.viewCache.hasWorld = true
	return v
}

func (m *Model) cachedLifeBook() wire.LifeBookDTO {
	if m.Engine == nil {
		return wire.LifeBookDTO{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryLifeBook(m.Lang)
	}
	k := m.viewCacheKey()
	if m.viewCache.hasBook && m.viewCache.bookKey == k {
		return m.viewCache.book
	}
	v := m.Engine.QueryLifeBook(m.Lang)
	m.viewCache.book = v
	m.viewCache.bookKey = k
	m.viewCache.hasBook = true
	return v
}

func (m *Model) cachedActionsHub() sim.ActionsHubView {
	if m.Engine == nil {
		return sim.ActionsHubView{}
	}
	if m.viewCache == nil {
		return m.Engine.QueryActionsHub(m.Lang, m.buildActionHubContext())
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
	v := m.Engine.QueryActionsHub(m.Lang, m.buildActionHubContext())
	m.viewCache.hub = v
	m.viewCache.hubKey = hk
	m.viewCache.hasHub = true
	return v
}

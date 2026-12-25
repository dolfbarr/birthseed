package tui

import (
	"context"
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// Optional client extension interfaces satisfied by *sim.InProcessClient (which embeds *sim.Engine)
// without breaking lightweight mock SimClient implementations.
type activeProcessesQuerier interface {
	QueryActiveProcesses(lang string) []wire.ActiveProcessDTO
}

type uiVisibilityQuerier interface {
	QueryUIVisibility(contentFilter string) wire.UIVisibilityDTO
	QueryUIVisibilityWithSeen(contentFilter string, seenPanels []string) wire.UIVisibilityDTO
}

type cashflowHorizonQuerier interface {
	QueryCashflowForHorizon(lang, horizon string) sim.CashflowBreakdownView
}

// NotificationEntry stores one chronological notification in the in-session/life Notification Log (UP-44).
type NotificationEntry struct {
	Tick     kernel.Tick
	Date     string
	Category string // "milestone" | "finance" | "warning" | "unlock" | "info"
	Level    ToastLevel
	Text     string
	Read     bool
}

const maxNotificationHistory = 120

func (m *Model) recordNotification(text string, level ToastLevel, category string) {
	msg := strings.TrimSpace(text)
	if msg == "" {
		return
	}
	if category == "" {
		switch level {
		case ToastError, ToastWarning:
			category = "warning"
		case ToastSuccess:
			category = "milestone"
		default:
			category = "info"
		}
	}
	// Deduplicate identical consecutive messages at the same tick.
	var tick kernel.Tick
	var date string
	if c := m.client(); c != nil {
		st := c.StateSummary()
		tick = st.Tick
		if st.HasState {
			date = c.FormatTickDate(tick, m.Lang)
		}
	}
	if n := len(m.NotificationLog); n > 0 {
		last := m.NotificationLog[n-1]
		if last.Tick == tick && last.Text == msg {
			return
		}
	}
	m.NotificationLog = append(m.NotificationLog, NotificationEntry{
		Tick:     tick,
		Date:     date,
		Category: category,
		Level:    level,
		Text:     msg,
	})
	if len(m.NotificationLog) > maxNotificationHistory {
		m.NotificationLog = m.NotificationLog[len(m.NotificationLog)-maxNotificationHistory:]
	}
}

// queryActiveProcesses returns all real persisted multi-month WorldState processes (UP-68).
func (m *Model) queryActiveProcesses() []wire.ActiveProcessDTO {
	if q, ok := m.client().(activeProcessesQuerier); ok {
		return q.QueryActiveProcesses(m.Lang)
	}
	if m.Engine != nil {
		return m.Engine.QueryActiveProcesses(m.Lang)
	}
	return nil
}

// queryCashflowForHorizon returns consistently scaled cashflow data for the selected horizon (UP-22/UP-23).
func (m *Model) queryCashflowForHorizon(horizon string) sim.CashflowBreakdownView {
	h := normalizeCashflowHorizon(horizon)
	if q, ok := m.client().(cashflowHorizonQuerier); ok {
		return q.QueryCashflowForHorizon(m.Lang, h)
	}
	if m.Engine != nil {
		return m.Engine.QueryCashflowForHorizon(m.Lang, h)
	}
	return m.cachedCashflow()
}

func normalizeCashflowHorizon(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "ytd":
		return "ytd"
	case "year", "annual", "1y":
		return "year"
	case "5y":
		return "5y"
	case "birth":
		return "birth"
	case "inheritance":
		return "inheritance"
	default:
		return "month"
	}
}

// ensureSeenPanelsLoaded synchronizes the active (timeline, actor) seen-panels cache from TimelineArchive
// and seeds initially unlocked panels on first observation so only live transitions trigger green dots (UP-46).
func (m *Model) ensureSeenPanelsLoaded(visBase wire.UIVisibilityDTO) {
	st := m.stateSummary()
	if !st.HasState || st.ActiveActorID == 0 {
		return
	}
	tlID := m.ActiveTimelineID
	if tlID == "" {
		tlID = "main"
	}
	if m.seenPanelsTimelineID == tlID && m.seenPanelsActorID == st.ActiveActorID && m.seenPanelsInitialized {
		return
	}
	m.seenPanelsTimelineID = tlID
	m.seenPanelsActorID = st.ActiveActorID
	m.seenPanelsInitialized = true
	m.seenPanels = make(map[string]bool, len(visBase.UnlockedPanels))

	if m.TimelineStore != nil {
		ctx := context.Background()
		if existing, err := m.TimelineStore.GetSeenPanels(ctx, tlID, st.ActiveActorID); err == nil && len(existing) > 0 {
			for _, k := range existing {
				m.seenPanels[k] = true
			}
			return
		}
		if len(visBase.UnlockedPanels) > 0 {
			_ = m.TimelineStore.SeedSeenPanels(ctx, tlID, st.ActiveActorID, visBase.UnlockedPanels, st.Tick)
		}
	}
	for _, k := range visBase.UnlockedPanels {
		m.seenPanels[k] = true
	}
}

func (m *Model) seenPanelsSlice() []string {
	if len(m.seenPanels) == 0 {
		return nil
	}
	out := make([]string, 0, len(m.seenPanels))
	for k, ok := range m.seenPanels {
		if ok {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// queryUIVisibility returns the shared progressive-disclosure contract with live unlock diffing (UP-15, UP-46).
func (m *Model) queryUIVisibility() wire.UIVisibilityDTO {
	var q uiVisibilityQuerier
	if c, ok := m.client().(uiVisibilityQuerier); ok {
		q = c
	} else if m.Engine != nil {
		q = m.Engine
	}
	if q == nil {
		hud := m.cachedHUD()
		return wire.UIVisibilityDTO{
			IsAdult:            hud.AgeYears >= 18,
			ShowFinanceSidebar: hud.AgeYears >= 14,
			ShowUniversity:     hud.AgeYears >= 16,
			ShowTotalDebt:      hud.MonthlyDebtUSD > 0,
		}
	}
	base := q.QueryUIVisibility(m.ContentFilter)
	m.ensureSeenPanelsLoaded(base)
	return q.QueryUIVisibilityWithSeen(m.ContentFilter, m.seenPanelsSlice())
}

// markPanelsSeen clears the green unlock dot for keys and persists to SQLite when TimelineStore is attached (UP-46).
func (m *Model) markPanelsSeen(keys ...string) {
	if len(keys) == 0 {
		return
	}
	if m.seenPanels == nil {
		m.seenPanels = make(map[string]bool)
	}
	var fresh []string
	for _, k := range keys {
		if k == "" || m.seenPanels[k] {
			continue
		}
		m.seenPanels[k] = true
		fresh = append(fresh, k)
	}
	if len(fresh) == 0 {
		return
	}
	if m.TimelineStore != nil {
		st := m.stateSummary()
		if st.HasState && st.ActiveActorID != 0 {
			tlID := m.ActiveTimelineID
			if tlID == "" {
				tlID = "main"
			}
			_ = m.TimelineStore.MarkPanelsSeen(context.Background(), tlID, st.ActiveActorID, fresh, st.Tick)
		}
	}
}

// markActiveTabPanelsSeen clears green unlock dots corresponding to the currently active TUI tab.
func (m *Model) markActiveTabPanelsSeen() {
	vis := m.queryUIVisibility()
	if len(vis.NewUnlocks) == 0 {
		return
	}
	switch m.ActiveTab {
	case TabDesk:
		m.markPanelsSeen(sim.PanelLifeHealthAdult, sim.PanelLifeHousing, sim.PanelLifeHousingHomestead)
	case TabCareer:
		m.markPanelsSeen(sim.PanelLifeCareer, sim.PanelLifeEducationUniversity, sim.PanelMoney)
	case TabBusiness:
		m.markPanelsSeen(sim.PanelMoney, sim.PanelMoneyBusinesses)
	case TabMarkets:
		m.markPanelsSeen(sim.PanelMoney, sim.PanelMoneyMarkets, sim.PanelMoneyFO)
	case TabItems:
		m.markPanelsSeen(sim.PanelMoney, sim.PanelPeopleItems, sim.PanelLifeHousing)
	case TabCashflow:
		m.markPanelsSeen(sim.PanelMoney, sim.PanelMoneyCashflow, sim.PanelMoneyBalance, sim.PanelMoneyPlanners)
	case TabSocial:
		m.markPanelsSeen(
			sim.PanelPeopleSocialDating,
			sim.PanelPeopleSocialJointBudget,
			sim.PanelPeopleKinshipParenting,
			sim.PanelPeopleKinshipElderCare,
			sim.PanelPeopleLegacyEstate,
			sim.PanelPeopleLegacyRetirement,
		)
	case TabWorld:
		m.markPanelsSeen(sim.PanelWorldMobility, sim.PanelWorldGeo, sim.PanelWorldRemit, sim.PanelPeopleCivic)
	}
}

func hasAnyPanelKey(list []string, keys ...string) bool {
	for _, k := range keys {
		if slices.Contains(list, k) {
			return true
		}
	}
	return false
}

// unlockDot returns the green unlock indicator (" ●" or " *" in ASCII) when hasNew is true (UP-46).
func (m *Model) unlockDot(hasNew bool) string {
	if !hasNew {
		return ""
	}
	if m.Theme.ASCII {
		return " " + m.Theme.Positive.Render("*")
	}
	return " " + m.Theme.Positive.Render("●")
}

func (m *Model) unlockDotPlain(hasNew bool) string {
	if !hasNew {
		return ""
	}
	if m.Theme.ASCII {
		return " *"
	}
	return " ●"
}

// tuiBirthRegionOrder returns the canonical Random Birth scope order excluding legacy Core 6 (UP-76).
func tuiBirthRegionOrder() []string {
	raw := sim.BirthRegionOrder()
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		if r == sim.BirthRegionCore6 {
			continue
		}
		out = append(out, r)
	}
	if len(out) == 0 {
		return []string{sim.BirthRegionWholeWorld}
	}
	return out
}

// tuiBirthRegions returns QueryBirthRegions filtered to exclude legacy Core 6 (UP-76).
func (m *Model) tuiBirthRegions() []sim.BirthRegionInfo {
	if m.client() == nil {
		return nil
	}
	raw := m.client().QueryBirthRegions()
	out := make([]sim.BirthRegionInfo, 0, len(raw))
	for _, r := range raw {
		if r.Key == sim.BirthRegionCore6 {
			continue
		}
		out = append(out, r)
	}
	return out
}

// normalizeTUIBirthRegion normalizes a birth region and falls back from retired core_6 to whole_world (UP-76).
func normalizeTUIBirthRegion(reg string) string {
	n := sim.NormalizeBirthRegion(reg)
	if n == sim.BirthRegionCore6 {
		return sim.BirthRegionWholeWorld
	}
	return n
}

// canonicalDomainLabel maps the 9 canonical UP-56 chronicle domains (and legacy categories) to clean EN/RU labels.
func canonicalDomainLabel(domain, fallbackCat string, ru bool) string {
	rawCat := strings.ToLower(strings.TrimSpace(fallbackCat))
	if rawCat == "autopilot" {
		return pickLang(ru, "Autopilot", "Автопилот")
	}
	key := strings.ToLower(strings.TrimSpace(domain))
	if key == "" {
		key = rawCat
	}
	switch key {
	case "life", "event", "autopilot", "culture", "hobby":
		return pickLang(ru, "Life", "Жизнь")
	case "career", "business", "creative":
		return pickLang(ru, "Career", "Карьера")
	case "education", "study":
		return pickLang(ru, "Education", "Образование")
	case "finance", "market", "economy", "item", "housing", "wealth":
		return pickLang(ru, "Finance", "Финансы")
	case "health":
		return pickLang(ru, "Health", "Здоровье")
	case "family", "social":
		return pickLang(ru, "Family", "Семья")
	case "legal", "crime", "justice":
		return pickLang(ru, "Legal", "Право")
	case "civic", "politics":
		return pickLang(ru, "Civic", "Общество")
	case "world", "tech", "macro", "migration":
		return pickLang(ru, "World", "Мир")
	default:
		return pickLang(ru, "Life", "Жизнь")
	}
}

// chronicleCellStyle maps the 12-cell Sentiment × Importance matrix (UP-56) to TUI rail, icon, and text styles.
func chronicleCellStyle(row sim.ChronicleRow, theme Theme, icons IconSet) (rail string, railStyle, textStyle lipgloss.Style, glyph string) {
	sent := strings.ToLower(strings.TrimSpace(row.Sentiment))
	if sent == "" {
		switch row.Tone {
		case "good":
			sent = "positive"
		case "bad":
			sent = "negative"
		default:
			if row.Category == "health" {
				sent = "warning"
			} else {
				sent = "neutral"
			}
		}
	}
	imp := strings.ToLower(strings.TrimSpace(row.Importance))
	if imp == "" {
		imp = "notable"
	}

	// Rail weight encodes Importance (milestone = heavy ┃, notable = light │, routine = dotted ┆).
	if theme.ASCII {
		switch imp {
		case "milestone":
			rail = "# "
		case "routine":
			rail = ": "
		default:
			rail = "| "
		}
	} else {
		switch imp {
		case "milestone":
			rail = "┃ "
		case "routine":
			rail = "┆ "
		default:
			rail = "│ "
		}
	}

	switch sent {
	case "positive":
		railStyle = theme.RailPositive
		glyph = icons.Good
		switch imp {
		case "milestone":
			textStyle = theme.Positive.Bold(true)
		case "routine":
			textStyle = theme.Value
		default:
			textStyle = theme.Positive
		}
	case "negative":
		railStyle = theme.RailNegative
		glyph = icons.Bad
		switch imp {
		case "milestone":
			textStyle = theme.Critical
		case "routine":
			textStyle = theme.Negative
		default:
			textStyle = theme.Negative
		}
	case "warning":
		railStyle = theme.RailWarning
		switch imp {
		case "milestone":
			textStyle = theme.Warning.Bold(true)
			glyph = "! "
		case "routine":
			textStyle = theme.Muted
			glyph = "~ "
		default:
			textStyle = theme.Warning
			glyph = "! "
		}
	default: // neutral
		if row.Domain == "world" || row.Category == "world" || row.Category == "tech" {
			railStyle = theme.RailAccent
			if imp == "milestone" {
				textStyle = theme.Badge.Bold(true)
			} else {
				textStyle = theme.Badge
			}
		} else {
			railStyle = theme.ScrollRail
			switch imp {
			case "milestone":
				textStyle = theme.PanelTitle
			case "routine":
				textStyle = theme.Muted
			default:
				textStyle = theme.Value
			}
		}
	}
	return rail, railStyle, textStyle, glyph
}

// activeRegimeBannerText builds a clear, localized status banner for Conscription or Incarceration (UP-53).
func (m *Model) activeRegimeBannerText(hud sim.HUDView, ch sim.CharacterView) (text string, isCritical bool) {
	ru := m.Lang == "ru"
	if hud.LegalStatus == sim.LegalStatusIncarcerated || ch.Incarcerated {
		rem := 0
		if hud.IncarceratedUntilTick > hud.Tick {
			rem = int(hud.IncarceratedUntilTick - hud.Tick)
		}
		if rem > 0 {
			return pickLang(ru,
				"INCARCERATED ("+sim.FormatHumanDuration(rem, m.Lang)+" left) — Civilian jobs, travel & investments are paused. Press [K] for Legal & Prison options.",
				"В ЗАКЛЮЧЕНИИ (осталось "+sim.FormatHumanDuration(rem, m.Lang)+") — Гражданская работа, поездки и инвестиции приостановлены. Нажмите [K] для суда и тюремных действий."), true
		}
		return pickLang(ru,
			"INCARCERATED — Civilian jobs, travel & investments are paused. Press [K] for Legal & Prison options.",
			"В ЗАКЛЮЧЕНИИ — Гражданская работа, поездки и инвестиции приостановлены. Нажмите [K] для суда и тюремных действий."), true
	}
	if ch.ConscriptionStatus == "active" {
		rem := maxInt(ch.ConscriptionMonthsLeft, 0)
		if rem > 0 {
			return pickLang(ru,
				"CONSCRIPTION ACTIVE ("+sim.FormatHumanDuration(rem, m.Lang)+" left) — Civilian career & relocation paused during mandatory military service.",
				"СРОЧНАЯ СЛУЖБА (осталось "+sim.FormatHumanDuration(rem, m.Lang)+") — Гражданская карьера и переезды приостановлены на время службы."), false
		}
		return pickLang(ru,
			"CONSCRIPTION ACTIVE — Civilian career & relocation paused during mandatory military service.",
			"СРОЧНАЯ СЛУЖБА — Гражданская карьера и переезды приостановлены на время службы."), false
	}
	if hud.LegalStatus == sim.LegalStatusArrested {
		return pickLang(ru,
			"PRETRIAL DETENTION — Civilian actions restricted pending hearing. Press [K] for Legal Defense.",
			"ПОД СТРАЖЕЙ — Гражданские действия ограничены до суда. Нажмите [K] для юридической защиты."), true
	}
	return "", false
}

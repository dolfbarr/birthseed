package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

type modalSpec struct {
	id            string
	priority      int
	minimizable   bool
	blockingClock bool
	clearNotice   func(*Model)
	onClose       func(*Model)
	title         func(*Model, bool) string
	handleKey     func(*Model, tea.KeyMsg) (tea.Model, tea.Cmd)
	handleWheel   func(*Model, int) bool
	render        func(*Model, int, int) string
}

// initModalSpecs builds the single authoritative Z-order from bottom (index 0) to top (last).
// RenderFrame, Update/HandleKey, and HandleWheel all resolve through this single table.
var (
	canonicalModalSpecs []modalSpec
	modalSpecByID       map[string]*modalSpec
)

func init() {
	canonicalModalSpecs = []modalSpec{
		{
			id:            "drawer_compact",
			minimizable:   false,
			blockingClock: false,
			onClose:       func(m *Model) { m.ShowDrawer = false },
			title:         func(m *Model, _ bool) string { return m.tr("ui.drawer.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCompactDrawerKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("inspect_drawer", delta*3, m.maxOffsetForPane("inspect_drawer"))
				return true
			},
			render: func(m *Model, w, h int) string {
				m.clearHits()
				return m.RenderInspectDrawerOverlay(w, h)
			},
		},
		{
			id:            "end_screen",
			minimizable:   false,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "End of Life", "Итоги жизни") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleEndScreenKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() == nil {
					return true
				}
				sum := m.client().QueryLifeSummary(m.Lang)
				m.EndHeirCursor = kit.ClampInt(m.EndHeirCursor+delta, 0, max(len(sum.Heirs)-1, 0))
				return true
			},
			render: func(m *Model, w, h int) string {
				m.Playing = false
				return m.RenderEndScreen(w, h)
			},
		},
		{
			id:            "interrupt",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Interrupt", "Событие") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleInterruptModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if intrs := m.stateSummary().PendingInterrupts; len(intrs) > 0 {
					n := len(intrs[0].Choices)
					m.InterruptCursor = kit.ClampInt(m.InterruptCursor+delta, 0, max(n-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string {
				return m.RenderInterruptModal(m.stateSummary().PendingInterrupts[0], w, h)
			},
		},
		{
			id:            "opportunity",
			minimizable:   true,
			blockingClock: true,
			onClose:       func(m *Model) { m.ActiveOppID = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Opportunity", "Возможность") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleOppModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				desk := m.cachedDesk(4)
				for _, o := range desk.Opportunities {
					if o.ID == m.ActiveOppID {
						m.OppChoiceCursor = kit.ClampInt(m.OppChoiceCursor+delta, 0, max(len(o.Choices)-1, 0))
						break
					}
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderOpportunityModal(w, h) },
		},
		{
			id:            "education",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Education", "Образование") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleEducationModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				return m.handleEducationWheel(delta)
			},
			render: func(m *Model, w, h int) string { return m.RenderEducationModal(w, h) },
		},
		{
			id:            "bucket_list",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Bucket List", "Цели жизни") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleBucketListModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if delta > 0 {
					_, _ = m.handleBucketListModalKey("down")
				} else {
					_, _ = m.handleBucketListModalKey("up")
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderBucketListModal(w, h) },
		},
		{
			id:            "family_tree",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Family Tree", "Семейное древо") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleFamilyTreeModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if delta > 0 {
					_, _ = m.handleFamilyTreeModalKey("down")
				} else {
					_, _ = m.handleFamilyTreeModalKey("up")
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderFamilyTreeModal(w, h) },
		},
		{
			id:            "travel",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.TravelNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Travel", "Туризм") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleTravelModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					dests := m.client().QueryTravelCatalog(m.Lang)
					if len(dests) > 0 {
						m.TravelCursor = kit.ClampInt(m.TravelCursor+delta, 0, len(dests)-1)
					}
				}
				m.TravelNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderTravelModal(w, h) },
		},
		{
			id:            "wedding",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.WeddingNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Wedding Planner", "Свадьба") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleWeddingModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.WeddingCursor = kit.ClampInt(m.WeddingCursor+delta, 0, weddingModalRowCount-1)
				m.WeddingNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderWeddingModal(w, h) },
		},
		{
			id:            "mobility",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.MobilityNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Visas & Languages", "Визы и языки") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleMobilityModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if rc := m.mobilityRowCount(); rc > 0 {
					m.MobilityCursor = kit.ClampInt(m.MobilityCursor+delta, 0, rc-1)
				}
				m.MobilityNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderMobilityModal(w, h) },
		},
		{
			id:            "estate",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.EstateNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Estate & Wills", "Наследство и воля")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleEstateModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.EstateModalCursor = kit.ClampInt(m.EstateModalCursor+delta, 0, estateModalRowCount-1)
				m.EstateNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderEstateModal(w, h) },
		},
		{
			id:            "family_plan",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.FamilyPlanNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Family Planning", "Планирование семьи")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleFamilyPlanModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.FamilyPlanModalCursor = kit.ClampInt(m.FamilyPlanModalCursor+delta, 0, familyPlanModalRowCount-1)
				m.FamilyPlanNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderFamilyPlanModal(w, h) },
		},
		{
			id:            "identity",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.IdentityModalNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Identity & Beliefs", "Идентичность")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleIdentityModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.IdentityModalCursor = kit.ClampInt(m.IdentityModalCursor+delta, 0, identityModalRowCount-1)
				m.IdentityModalNotice = ""
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderIdentityModal(w, h) },
		},
		{
			id:            "social_circles",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.SocialCirclesNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Social Circles", "Круги общения") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleSocialCirclesModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.SocialCirclesCursor = kit.ClampInt(m.SocialCirclesCursor+delta, 0, socialCirclesRowCount-1)
				m.syncSocialCirclesEditPrioFromState()
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderSocialCirclesModal(w, h) },
		},
		{
			id:            "contraception",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.ContraceptionModalNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Contraception", "Контрацепция") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleContraceptionModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.ContraceptionModalCursor = kit.ClampInt(m.ContraceptionModalCursor+delta, 0, contraceptionModalRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderContraceptionModal(w, h) },
		},
		{
			id:            "dispute",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.DisputeModalNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Dispute Resolution", "Разрешение спора")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleDisputeModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.DisputeModalCursor = kit.ClampInt(m.DisputeModalCursor+delta, 0, len(disputeActionOrder)-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderDisputeModal(w, h) },
		},
		{
			id:            "finance",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.FinanceModalNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Household Finances", "Семейный бюджет")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleFinanceModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.FinanceModalCursor = kit.ClampInt(m.FinanceModalCursor+delta, 0, financeModalRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderFinanceModal(w, h) },
		},
		{
			id:            "dating",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.DatingModalNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Online Dating", "Знакомства") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleDatingModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.DatingModalCursor = kit.ClampInt(m.DatingModalCursor+delta, 0, datingModalRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderDatingModal(w, h) },
		},
		{
			id:            "plans",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.PlansModalNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Plans & Insurance", "Полисы и подписки")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handlePlansModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					entries := plansModalEntries(m.client().QuerySubscriptions(m.Lang))
					m.PlansCursor = kit.ClampInt(m.PlansCursor+delta, 0, max(len(entries)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderPlansModal(w, h) },
		},
		{
			id:            "credentials",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.CredModalNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Licenses & Certs", "Лицензии") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCredentialsModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					rows := credentialModalRows(m.client().QueryCredentials(m.Lang, m.CredShowAll))
					m.CredCursor = kit.ClampInt(m.CredCursor+delta, 0, max(len(rows)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderCredentialsModal(w, h) },
		},
		{
			id:            "job_search",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.JobModalNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Job Search", "Поиск работы") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleJobSearchModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				ch := m.cachedCharacter()
				m.CareerCursor = kit.ClampInt(m.CareerCursor+delta, 0, max(len(ch.Careers)-1, 0))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderJobSearchModal(w, h) },
		},
		{
			id:            "civic",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.CivicNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Civic Office", "Госслужба") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCivicModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					cv := m.client().QueryCivicOffice(m.Lang)
					limit := m.civicTabRowCount(cv) - 1
					m.CivicCursor = kit.ClampInt(m.CivicCursor+delta, 0, max(limit, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderCivicModal(w, h) },
		},
		{
			id:            "crime",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.CrimeNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Justice & Operations", "Правосудие")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCrimeModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() == nil {
					return true
				}
				cv := m.client().QueryCrimeLegal(m.Lang)
				switch {
				case cv.Incarcerated:
					m.CrimeCursor = kit.ClampInt(m.CrimeCursor+delta, 0, max(len(cv.Routines)-1, 0))
				case m.CrimeTab == 1:
					m.CrimeCursor = kit.ClampInt(m.CrimeCursor+delta, 0, max(len(cv.Syndicate.Rackets)-1, 0))
					if maxOff := m.maxOffsetForPane("crime_syndicate"); maxOff > 0 {
						m.scrollPane("crime_syndicate", delta, maxOff)
					}
				case m.CrimeTab == 2:
					cl := m.client().QueryCivilLegal(m.Lang)
					m.CrimeCursor = kit.ClampInt(m.CrimeCursor+delta, 0, max(len(cl.ActiveCases)+len(cl.FileOptions)-1, 0))
					if maxOff := m.maxOffsetForPane("crime_civil"); maxOff > 0 {
						m.scrollPane("crime_civil", delta, maxOff)
					}
				default:
					m.CrimeCursor = kit.ClampInt(m.CrimeCursor+delta, 0, max(len(cv.Offenses)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderCrimeModal(w, h) },
		},
		{
			id:            "retirement",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.RetirementNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Retirement", "Пенсия") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleRetirementModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					rv := m.client().QueryRetirement(m.Lang)
					m.RetirementCursor = kit.ClampInt(m.RetirementCursor+delta, 0, max(len(rv.Accounts)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderRetirementModal(w, h) },
		},
		{
			id:            "credit",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.CreditNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Credit & Loans", "Кредиты") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCreditModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					loans := m.client().QueryLoans(m.Lang)
					m.CreditCursor = kit.ClampInt(m.CreditCursor+delta, 0, max(len(loans)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderCreditModal(w, h) },
		},
		{
			id:            "housing",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.HousingNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Housing & Lease", "Жильё") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleHousingModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					rows := buildHousingChoices(m.client().QueryHousingSummary(m.Lang), m.MeasurementUnits, m.Lang == "ru")
					m.HousingCursor = kit.ClampInt(m.HousingCursor+delta, 0, max(len(rows)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderHousingModal(w, h) },
		},
		{
			id:            "mortgage",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.MortNotice = "" },
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Property & Mortgage", "Недвижимость")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleMortgageModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				maxPreset := 3
				if m.client() != nil {
					cls, tier, rt, term, useMode := m.mortgageConfig()
					if q := m.client().EstimatePropertyQuoteForCity(m.Lang, m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil && len(q.Presets) > 0 {
						maxPreset = len(q.Presets) - 1
					}
				}
				m.MortPresetCursor = kit.ClampInt(m.MortPresetCursor+delta, 0, maxPreset)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderMortgageModal(w, h) },
		},
		{
			id:            "autoinvest",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Auto-Invest", "Автоинвест") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleAutoInvestModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.AutoInvestCursor = (m.AutoInvestCursor + delta + autoInvestModalRows) % autoInvestModalRows
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderAutoInvestModal(w, h) },
		},
		{
			id:            "liquidation",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Sell Shares", "Продажа акций") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleLiquidationModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					total := liquidationOptionCount(m.client().QueryAssetLiquidationOptions(m.Lang, m.LiquidationMarketID))
					if total > 0 {
						m.LiquidationCursor = kit.ClampInt(m.LiquidationCursor+delta, 0, total-1)
					}
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderLiquidationModal(w, h) },
		},
		{
			id:            "lifestyle",
			minimizable:   true,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Lifestyle", "Уровень жизни") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleLifestyleModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					opts := m.client().QueryLifestyleOptions(m.Lang)
					if len(opts) > 0 {
						m.LifestyleCursor = kit.ClampInt(m.LifestyleCursor+delta, 0, len(opts)-1)
					}
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderLifestyleModal(w, h) },
		},
		{
			id:            "status_inspector",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Status Inspector", "Инспектор состояния")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleStatusModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("status_inspector_body", delta*3, m.maxOffsetForPane("status_inspector_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderStatusModal(w, h) },
		},
		{
			id:            "parenting",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Active Parenting", "Воспитание детей")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleParentingModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("parenting_body", delta*3, m.maxOffsetForPane("parenting_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderParentingModal(w, h) },
		},
		{
			id:            "elder_care",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Elder Care", "Уход за старшими")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleElderCareModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("elder_care_body", delta*3, m.maxOffsetForPane("elder_care_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderElderCareModal(w, h) },
		},
		{
			id:            "family_office",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Family Office", "Семейный офис")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleFamilyOfficeModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("fo_body", delta*3, m.maxOffsetForPane("fo_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderFamilyOfficeModal(w, h) },
		},
		{
			id:            "remittance",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Diaspora Remittances", "Переводы диаспоры")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleRemittanceModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("remit_body", delta*3, m.maxOffsetForPane("remit_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderRemittanceModal(w, h) },
		},
		{
			id:            "secrets",
			minimizable:   true,
			blockingClock: true,
			title: func(_ *Model, ru bool) string {
				return kit.PickLang(ru, "Secrets & Espionage", "Тайны и разведка")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleSecretsModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("secrets_body", delta*3, m.maxOffsetForPane("secrets_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderSecretsModal(w, h) },
		},
		{
			id:            "preview",
			minimizable:   true,
			blockingClock: true,
			onClose: func(m *Model) {
				m.PendingCmd = nil
				m.ActivePreview = nil
			},
			title: func(_ *Model, ru bool) string { return kit.PickLang(ru, "Action Preview", "Предпросмотр") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handlePreviewModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if maxOff := m.maxOffsetForPane("preview_body"); maxOff > 0 {
					m.scrollPane("preview_body", delta*3, maxOff)
				}
				return true
			},
			render: func(m *Model, w, h int) string {
				if m.ActivePreview == nil && m.PendingCmd != nil && m.client() != nil {
					prev := m.client().Preview(m.Lang, *m.PendingCmd)
					m.ActivePreview = &prev
				}
				if m.ActivePreview == nil {
					m.clearHits()
					return ""
				}
				return m.RenderActionPreviewModal(*m.ActivePreview, w, h)
			},
		},
		{
			id:            "journal_graph",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.graph.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleJournalGraphKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if maxOff := m.maxOffsetForPane("journal_graph_events"); maxOff > 0 {
					next := m.scrollPane("journal_graph_events", delta*3, maxOff)
					m.GraphEventScroll = next
				} else {
					m.GraphEventScroll = max(m.GraphEventScroll+delta, 0)
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderJournalGraphModal(w, h) },
		},
		{
			id:            "life_review",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.review.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleLifeReviewModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if maxOff := m.maxOffsetForPane("life_dossier"); maxOff > 0 {
					next := m.scrollPane("life_dossier", delta*3, maxOff)
					m.LifeReviewScroll = next
				} else {
					m.LifeReviewScroll = max(m.LifeReviewScroll+delta*2, 0)
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderLifeReviewModal(w, h) },
		},
		{
			id:            "memoir",
			minimizable:   false,
			blockingClock: true,
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Memoir Reader", "Мемуары") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				if m.NotePromptActive {
					return m.handleNotePromptKeyMsg(msg)
				}
				return m.handleMemoirReaderKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				maxOff := m.maxOffsetForPane("memoir_body")
				next := m.scrollPane("memoir_body", delta*3, maxOff)
				m.MemoirScroll = next
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderMemoirReaderModal(w, h) },
		},
		{
			id:            "diff",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.diff.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleDiffModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if maxOff := m.maxOffsetForPane("timeline_diff"); maxOff > 0 {
					m.scrollPane("timeline_diff", delta*3, maxOff)
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderTimelineDiffModal(w, h) },
		},
		{
			id:            "global_search",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.globalsearch.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleGlobalSearchKey(msg)
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.client() != nil {
					matches := m.client().SearchGlobalCities(m.Lang, m.GlobalSearchQuery, 30)
					m.GlobalSearchCursor = kit.ClampInt(m.GlobalSearchCursor+delta, 0, max(len(matches)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string {
				m.clearHits()
				return m.RenderGlobalSearchModal(w, h)
			},
		},
		{
			id:            "actions_hub",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.HubNotice = "" },
			title:         func(_ *Model, ru bool) string { return kit.PickLang(ru, "Actions Hub", "Центр действий") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleActionsHubKey(msg)
			},
			handleWheel: func(m *Model, delta int) bool {
				_, rows := m.currentHubActions()
				if len(rows) > 0 {
					m.HubActionCursor = kit.ClampInt(m.HubActionCursor+delta, 0, len(rows)-1)
					if m.HubActionCursor < m.HubScroll {
						m.HubScroll = m.HubActionCursor
					}
					m.setPaneOffset("actions_hub_list", m.HubScroll)
				} else {
					m.HubActionCursor = 0
					m.HubScroll = 0
					m.setPaneOffset("actions_hub_list", 0)
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderActionsHubModal(w, h) },
		},
		{
			id:            "launch_fork",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.launch.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				if m.LaunchMode == sim.LaunchModeCustomBirth {
					return m.handleLaunchSandboxKey(msg)
				}
				return m.handleLaunchForkKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if m.LaunchMode == sim.LaunchModeRandomBirth {
					m.cycleLaunchBirthRegion(delta)
				} else if m.LaunchMode == sim.LaunchModeScenario && m.client() != nil {
					scs := m.client().QueryScenarios(m.Lang)
					m.LaunchScenarioCursor = kit.ClampInt(m.LaunchScenarioCursor+delta, 0, max(len(scs)-1, 0))
				} else if m.client() != nil {
					matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
					m.LaunchCityCursor = kit.ClampInt(m.LaunchCityCursor+delta, 0, max(len(matches)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderLaunchFork(w, h) },
		},
		{
			id:            "visa_matrix",
			minimizable:   true,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.planner.visa.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleVisaMatrixKeyMsg(msg)
			},
			handleWheel: func(m *Model, delta int) bool {
				m.VisaMatrixCursor = max(m.VisaMatrixCursor+delta, 0)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderVisaMatrixModal(w, h) },
		},
		{
			id:            "city_compare",
			minimizable:   true,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.planner.city.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleCityCompareKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("city_compare_body", delta*3, m.maxOffsetForPane("city_compare_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderCityCompareModal(w, h) },
		},
		{
			id:            "tax_fire_sim",
			minimizable:   true,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.planner.tax_fire.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleTaxFIRESimKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("tax_fire_body", delta*3, m.maxOffsetForPane("tax_fire_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderTaxFIRESimModal(w, h) },
		},
		{
			id:            "hall_of_fame",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.hof.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleHallOfFameKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				switch m.HOFTab {
				case 1:
					m.HOFTrophyScroll = max(m.HOFTrophyScroll+delta, 0)
				case 2:
					if len(m.HOFEntries) > 0 {
						n := len(m.HOFEntries)
						m.HOFCompareIdxA = (m.HOFCompareIdxA + delta%n + n) % n
					}
				default:
					m.HOFCursor = kit.ClampInt(m.HOFCursor+delta, 0, max(len(m.HOFEntries)-1, 0))
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderHallOfFameModal(w, h) },
		},
		{
			id:            "timeline_manager",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.timeline_mgr.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleTimelineManagerKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.TimelineManagerCursor = kit.ClampInt(m.TimelineManagerCursor+delta, 0, max(len(m.TimelineManagerEntries)-1, 0))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderTimelineManagerModal(w, h) },
		},
		{
			id:            "pack_manager",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.packmgr.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handlePackManagerKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.PackManagerCursor = kit.ClampInt(m.PackManagerCursor+delta, 0, max(len(m.PackManagerItems)-1, 0))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderPackManagerModal(w, h) },
		},
		{
			id:            "active_processes",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.ActiveProcNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.tui.in_progress.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleActiveProcessesModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				procs := m.queryActiveProcesses()
				m.ActiveProcCursor = kit.ClampInt(m.ActiveProcCursor+delta, 0, max(len(procs)-1, 0))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderActiveProcessesModal(w, h) },
		},
		{
			id:            "notifications",
			minimizable:   false,
			blockingClock: true,
			title: func(m *Model, _ bool) string {
				return m.tr("ui.tui.notif.title")
			},
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleNotificationLogModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("notif_log_body", delta*3, m.maxOffsetForPane("notif_log_body"))
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderNotificationLogModal(w, h) },
		},
		{
			id:            "business_levers",
			minimizable:   true,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.BizLeversNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.tui.biz_levers.title_short") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleBusinessLeversModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.BizLeversCursor = kit.ClampInt(m.BizLeversCursor+delta, 0, bizLeversRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderBusinessLeversModal(w, h) },
		},
		{
			id:            "agency_rhythm",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.AgencyNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.tui.agency.title_short") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleAgencyRhythmModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if delta > 0 {
					_, _ = m.handleAgencyRhythmModalKey("down")
				} else {
					_, _ = m.handleAgencyRhythmModalKey("up")
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderAgencyRhythmModal(w, h) },
		},
		{
			id:            "sanctuary",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.SanctuaryNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.tui.sanctuary.title_short") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleSanctuaryModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				if delta > 0 {
					_, _ = m.handleSanctuaryModalKey("down")
				} else {
					_, _ = m.handleSanctuaryModalKey("up")
				}
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderSanctuaryModal(w, h) },
		},
		{
			id:            "settings",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.SettingsNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.settings.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleSettingsModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.SettingsCursor = kit.ClampInt(m.SettingsCursor+delta, 0, settingsRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderSettingsModal(w, h) },
		},
		{
			id:            "autopilot",
			minimizable:   false,
			blockingClock: true,
			clearNotice:   func(m *Model) { m.AutopilotNotice = "" },
			title:         func(m *Model, _ bool) string { return m.tr("ui.autopilot.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleAutopilotModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.AutopilotCursor = kit.ClampInt(m.AutopilotCursor+delta, 0, autopilotModalRowCount-1)
				return true
			},
			render: func(m *Model, w, h int) string { return m.RenderAutopilotModal(w, h) },
		},
		{
			id:            "help",
			minimizable:   false,
			blockingClock: true,
			title:         func(m *Model, _ bool) string { return m.tr("ui.help.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				return m.handleHelpModalKey(NormalizeKey(msg))
			},
			handleWheel: func(m *Model, delta int) bool {
				m.scrollPane("help_body", delta*3, m.maxOffsetForPane("help_body"))
				return true
			},
			render: func(m *Model, w, h int) string {
				m.clearHits()
				return m.RenderHelpOverlay(w, h)
			},
		},
		{
			id:            "too_small",
			minimizable:   false,
			blockingClock: false,
			title:         func(m *Model, _ bool) string { return m.tr("ui.too_small.title") },
			handleKey: func(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
				if NormalizeKey(msg) == "q" {
					m.Quitting = true
					return m, tea.Quit
				}
				return m, nil
			},
			handleWheel: func(_ *Model, _ int) bool { return true },
			render: func(m *Model, w, h int) string {
				m.clearHits()
				return m.RenderTooSmallGate(w, h)
			},
		},
	}
	modalSpecByID = buildModalSpecIndex()
}

func buildModalSpecIndex() map[string]*modalSpec {
	out := make(map[string]*modalSpec, len(canonicalModalSpecs))
	for i := range canonicalModalSpecs {
		canonicalModalSpecs[i].priority = i
		out[canonicalModalSpecs[i].id] = &canonicalModalSpecs[i]
	}
	return out
}

func modalPriority(id string) int {
	if spec, ok := modalSpecByID[id]; ok {
		return spec.priority
	}
	return -1
}

type modelModalAdapter struct {
	m    *Model
	spec *modalSpec
}

func (a *modelModalAdapter) ID() string               { return a.spec.id }
func (a *modelModalAdapter) Title(lang string) string { return a.spec.title(a.m, lang == "ru") }
func (a *modelModalAdapter) Minimizable() bool        { return a.spec.minimizable }
func (a *modelModalAdapter) IsBlockingClock() bool    { return a.spec.blockingClock }

func (a *modelModalAdapter) HandleKey(msg tea.KeyMsg, _ *kit.ModalContext) kit.ModalAction {
	_, cmd := a.spec.handleKey(a.m, msg)
	if a.m.Quitting {
		return kit.ModalAction{Kind: kit.ModalQuit, Cmd: cmd}
	}
	return kit.ModalAction{Kind: kit.ModalContinue, Cmd: cmd}
}

func (a *modelModalAdapter) HandleWheel(msg tea.MouseMsg, _ *kit.ModalContext) bool {
	if a == nil || a.spec == nil || a.spec.handleWheel == nil {
		return true
	}
	delta := 1
	if msg.Button == tea.MouseButtonWheelUp {
		delta = -1
	}
	return a.spec.handleWheel(a.m, delta)
}

func (a *modelModalAdapter) Render(w, h int, _ *kit.RenderContext) string {
	return a.spec.render(a.m, w, h)
}

func (m *Model) ensureHits() *kit.HitRegistry {
	if m.hitRegistry == nil {
		m.hitRegistry = kit.NewHitRegistry()
	}
	return m.hitRegistry
}

func (m *Model) ensureStack() *kit.ModalStack {
	if m.modalStack == nil {
		m.modalStack = kit.NewModalStack(m.clearHits)
	}
	return m.modalStack
}

func (m *Model) ensureDock() *kit.MinimizedDock {
	if m.minimizedDock == nil {
		m.minimizedDock = kit.NewMinimizedDock(m.clearHits)
	}
	return m.minimizedDock
}

func (m *Model) initUIKit() {
	m.scrollTracker = kit.NewScrollTracker()
	m.hitRegistry = kit.NewHitRegistry()
	m.modalStack = kit.NewModalStack(m.clearHits)
	m.minimizedDock = kit.NewMinimizedDock(m.clearHits)
}

func (m *Model) newModalContext() *kit.ModalContext {
	return &kit.ModalContext{
		Width:  m.Width,
		Height: m.Height,
		Lang:   m.Lang,
		Theme:  m.Theme,
		Icons:  m.Icons,
	}
}

func (m *Model) modalAdapter(id string) kit.Modal {
	spec, ok := modalSpecByID[id]
	if !ok {
		return nil
	}
	return &modelModalAdapter{m: m, spec: spec}
}

// reconcileDerivedModals keeps the 4 non-bool derived overlays (deceased end_screen,
// pending interrupt queue, active opportunity, pending preview) and dock aligned with modalStack.
func (m *Model) reconcileDerivedModals() {
	st := m.ensureStack()
	if len(m.MinimizedModals) == 0 && m.ensureDock().Len() > 0 {
		m.ensureDock().Clear()
	}
	if m.isActorDeceased() && !st.Has("end_screen") {
		st.PushSorted(m.modalAdapter("end_screen"), modalPriority)
	}
	if st.Has("interrupt") && len(m.stateSummary().PendingInterrupts) == 0 {
		st.PopByID("interrupt")
	}
	if m.ActiveOppID != "" && !st.Has("opportunity") {
		st.PushSorted(m.modalAdapter("opportunity"), modalPriority)
	} else if m.ActiveOppID == "" && st.Has("opportunity") {
		st.PopByID("opportunity")
	}
	if (m.ActivePreview != nil || m.PendingCmd != nil) && !st.Has("preview") {
		st.PushSorted(m.modalAdapter("preview"), modalPriority)
	} else if m.ActivePreview == nil && m.PendingCmd == nil && st.Has("preview") {
		st.PopByID("preview")
	}
}

func (m *Model) topModal() kit.Modal {
	if m.ViewportTier() == TierTooSmall {
		return m.modalAdapter("too_small")
	}
	m.reconcileDerivedModals()
	if top := m.ensureStack().Top(); top != nil {
		return top
	}
	if m.ShowDrawer && m.ViewportTier() == TierCompact {
		return m.modalAdapter("drawer_compact")
	}
	return nil
}

// OpenModal pushes modal id onto the single-authority overlay stack in canonical Z-order.
func (m *Model) OpenModal(id string) {
	m.openModal(id)
}

// CloseModal removes modal id from the overlay stack, resets modal scroll/hits, and resumes playback if eligible.
func (m *Model) CloseModal(id string) tea.Cmd {
	return m.closeModal(id)
}

// CloseTopModal closes whichever overlay is currently topmost on the stack.
func (m *Model) CloseTopModal() tea.Cmd {
	if id := m.ActiveModalID(); id != "" {
		return m.closeModal(id)
	}
	return nil
}

// HasModal reports whether overlay id is currently active.
func (m *Model) HasModal(id string) bool {
	if m == nil || id == "" {
		return false
	}
	switch id {
	case "too_small":
		return m.ViewportTier() == TierTooSmall
	case "drawer_compact":
		return m.ShowDrawer && m.ViewportTier() == TierCompact
	case "end_screen":
		return m.ensureStack().Has("end_screen") || m.isActorDeceased()
	case "interrupt":
		return m.ensureStack().Has("interrupt") && len(m.stateSummary().PendingInterrupts) > 0
	case "opportunity":
		return m.ActiveOppID != "" || m.ensureStack().Has("opportunity")
	case "preview":
		return m.ActivePreview != nil || m.PendingCmd != nil || m.ensureStack().Has("preview")
	default:
		return m.ensureStack().Has(id)
	}
}

// ActiveModalID returns the ID of the topmost active overlay, or empty string when none is open.
func (m *Model) ActiveModalID() string {
	if top := m.topModal(); top != nil {
		return top.ID()
	}
	return ""
}

// ClearModals removes every overlay from the stack, clears minimized dock items, and resets modal state.
func (m *Model) ClearModals() {
	m.QuitConfirmPending = false
	for _, mod := range m.ensureStack().Items() {
		if spec, ok := modalSpecByID[mod.ID()]; ok {
			if spec.clearNotice != nil {
				spec.clearNotice(m)
			}
			if spec.onClose != nil {
				spec.onClose(m)
			}
		}
	}
	m.ensureStack().Clear()
	m.ActiveOppID = ""
	m.PendingCmd = nil
	m.ActivePreview = nil
	m.MinimizedModals = nil
	m.ensureDock().Clear()
	m.resetModalPaneScrolls()
	m.clearHits()
}

func (m *Model) openModal(id string) {
	spec, ok := modalSpecByID[id]
	if !ok {
		return
	}
	m.QuitConfirmPending = false
	if id == "drawer_compact" {
		m.ShowDrawer = true
		m.clearHits()
		return
	}
	if id == "too_small" {
		return
	}
	if spec.blockingClock {
		m.pauseForModal()
	}
	if spec.clearNotice != nil {
		spec.clearNotice(m)
	}
	m.ensureStack().PushSorted(&modelModalAdapter{m: m, spec: spec}, modalPriority)
	m.clearHits()
}

func (m *Model) popModal(id string) {
	spec, ok := modalSpecByID[id]
	if !ok {
		return
	}
	m.QuitConfirmPending = false
	if spec.clearNotice != nil {
		spec.clearNotice(m)
	}
	if spec.onClose != nil {
		spec.onClose(m)
	}
	m.ensureStack().PopByID(id)
	m.resetModalPaneScrolls()
	m.clearHits()
}

func (m *Model) closeModal(id string) tea.Cmd {
	m.popModal(id)
	return m.maybeResumeAutoPlay()
}

// SetToast records a non-sticky typed notification banner and syncs StatusMsg for legacy readers.
func (m *Model) SetToast(text string, level ToastLevel) {
	m.ActiveToast = Toast{Text: text, Level: level}
	m.StatusMsg = text
	m.recordNotification(text, level, "")
}

// SetStickyToast records a sticky typed notification banner and syncs StatusMsg.
func (m *Model) SetStickyToast(text string, level ToastLevel) {
	m.ActiveToast = Toast{Text: text, Level: level, Sticky: true}
	m.StatusMsg = text
	m.recordNotification(text, level, "")
}

// ClearToast clears any active toast and StatusMsg.
func (m *Model) ClearToast() {
	m.ActiveToast = Toast{}
	m.StatusMsg = ""
}

func (m *Model) effectiveToast() Toast {
	if strings.TrimSpace(m.StatusMsg) == "" {
		if m.ActiveToast.Sticky && !m.ActiveToast.IsEmpty() {
			return m.ActiveToast
		}
		return Toast{}
	}
	if !m.ActiveToast.IsEmpty() && m.ActiveToast.Text == m.StatusMsg {
		return m.ActiveToast
	}
	return Toast{Text: m.StatusMsg, Level: ToastInfo}
}

func (m *Model) noticeToast(notice string) Toast {
	if strings.TrimSpace(notice) == "" {
		return Toast{}
	}
	return Toast{Text: notice, Level: ToastWarning}
}

func (m *Model) renderNoticeBanner(notice string, width int) string {
	toast := m.noticeToast(notice)
	if toast.IsEmpty() {
		return ""
	}
	return kit.RenderToastBanner(toast, width, m.Theme)
}

func (m *Model) resetQuitConfirm(key string) bool {
	if !m.QuitConfirmPending || key == "q" {
		return false
	}
	m.QuitConfirmPending = false
	if key == "esc" {
		m.ClearToast()
		return true
	}
	m.ClearToast()
	return false
}

func (m *Model) handleQuitConfirm() (tea.Model, tea.Cmd) {
	if m.QuitConfirmPending {
		m.QuitConfirmPending = false
		m.Quitting = true
		return m, tea.Quit
	}
	m.QuitConfirmPending = true
	m.SetToast(kit.PickLang(m.Lang == "ru", "Press [Q] again to quit · [Esc] Cancel", "Нажмите [Q] ещё раз для выхода · [Esc] Отмена"), ToastWarning)
	return m, nil
}

func (m *Model) handleCompactDrawerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "i":
		m.ShowDrawer = false
		m.clearHits()
	case "w":
		m.ShowDrawer = false
		m.OpenStatusModal(0)
	case "l":
		m.ToggleLang()
	case "up", "k":
		m.scrollPane("inspect_drawer", -1, m.maxOffsetForPane("inspect_drawer"))
	case "down", "j":
		m.scrollPane("inspect_drawer", 1, m.maxOffsetForPane("inspect_drawer"))
	case "pgup":
		m.scrollPane("inspect_drawer", -6, m.maxOffsetForPane("inspect_drawer"))
	case "pgdown":
		m.scrollPane("inspect_drawer", 6, m.maxOffsetForPane("inspect_drawer"))
	case "home":
		m.setPaneOffset("inspect_drawer", 0)
	case "end":
		m.setPaneOffset("inspect_drawer", m.maxOffsetForPane("inspect_drawer"))
	}
	return m, nil
}

func (m *Model) handleHelpModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "?", "f1", "esc", "enter":
		return m, m.closeModal("help")
	case "up", "k":
		m.scrollPane("help_body", -1, m.maxOffsetForPane("help_body"))
	case "down", "j":
		m.scrollPane("help_body", 1, m.maxOffsetForPane("help_body"))
	case "pgup":
		m.scrollPane("help_body", -6, m.maxOffsetForPane("help_body"))
	case "pgdown":
		m.scrollPane("help_body", 6, m.maxOffsetForPane("help_body"))
	case "home":
		m.setPaneOffset("help_body", 0)
	case "end":
		m.setPaneOffset("help_body", m.maxOffsetForPane("help_body"))
	}
	return m, nil
}

func (m *Model) handleEducationWheel(delta int) bool {
	if m.client() == nil {
		return true
	}
	cat := m.client().QueryEducationCatalogForCountry(m.Lang, m.EduTargetISO)
	if len(cat.Degrees) > 0 && len(cat.Faculties) > 0 {
		m.EduTierCursor = kit.ClampInt(m.EduTierCursor, 0, len(cat.Degrees)-1)
		selDeg := cat.Degrees[m.EduTierCursor]
		eligFacs := m.eligibleFacultiesForTier(cat, selDeg.Tier)
		if len(eligFacs) == 0 {
			eligFacs = cat.Faculties
		}
		switch m.EduStep {
		case 0:
			m.setEduTierCursor(stepEduTierCursor(cat.Degrees, m.EduTierCursor, delta))
		case 1:
			m.EduFacultyCursor = kit.ClampInt(m.EduFacultyCursor+delta, 0, len(eligFacs)-1)
			m.EduUniCursor = 0
			m.EduSpecCursor = 0
			m.EduPayMode = ""
		case 2:
			selFac := eligFacs[kit.ClampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)]
			minorID := eduSelectedMinorID(cat, selDeg.Tier, selFac.ID, m.EduMinorCursor)
			unis := m.client().QueryUniOptionsForCountry(m.Lang, m.EduTargetISO, selDeg.Tier, selFac.ID, minorID)
			m.EduUniCursor = kit.ClampInt(m.EduUniCursor+delta, 0, max(len(unis)-1, 0))
			m.EduPayMode = ""
		default:
			selFac := eligFacs[kit.ClampInt(m.EduFacultyCursor, 0, len(eligFacs)-1)]
			m.EduSpecCursor = kit.ClampInt(m.EduSpecCursor+delta, 0, max(len(selFac.Specializations)-1, 0))
		}
	}
	return true
}

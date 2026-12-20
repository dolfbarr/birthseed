package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

// OpenActionsHub opens the 8-category clickable Actions Hub, remembering the last visited category within the session.
func (m *Model) OpenActionsHub() {
	m.openModal("actions_hub")
	m.HubQuery = ""
	m.HubSearchMode = false
	m.HubActionCursor = 0
	m.HubScroll = 0
	m.setPaneOffset("actions_hub_list", 0)
	m.HubNotice = ""
	m.HubCategoryIdx = clampInt(m.HubCategoryIdx, 0, 7)
}

// OpenActionsHubCategory opens the Actions Hub scrolled directly to the requested domain category.
func (m *Model) OpenActionsHubCategory(catID sim.ActionCategoryID) {
	m.OpenActionsHub()
	if m.client() == nil {
		return
	}
	hub := m.client().QueryActionsHub(m.Lang, m.buildActionHubContext())
	for i, cat := range hub.Categories {
		if cat.ID == catID {
			m.HubCategoryIdx = i
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.setPaneOffset("actions_hub_list", 0)
			return
		}
	}
}

// FuzzyMatchScore computes a deterministic Unicode case-folded fuzzy subsequence match score.
// Higher scores represent tighter matches (exact substring / prefix / contiguous runes).
func FuzzyMatchScore(query, target string) (int, bool) {
	q := []rune(strings.TrimSpace(strings.ToLower(query)))
	if len(q) == 0 {
		return 100, true
	}
	t := []rune(strings.ToLower(target))
	if len(t) == 0 || len(q) > len(t) {
		return 0, false
	}

	qStr := string(q)
	tStr := string(t)
	if idx := strings.Index(tStr, qStr); idx >= 0 {
		bonus := 0
		if idx == 0 {
			bonus = 300
		} else {
			prev := []rune(tStr[:idx])
			if len(prev) > 0 && !unicode.IsLetter(prev[len(prev)-1]) && !unicode.IsDigit(prev[len(prev)-1]) {
				bonus = 200
			}
		}
		return 1000 + bonus - idx*2 - len(t), true
	}

	score := 0
	qi := 0
	lastMatch := -2
	for ti, tr := range t {
		if qi < len(q) && tr == q[qi] {
			score += 20
			if ti == lastMatch+1 {
				score += 35
			}
			if ti == 0 || (!unicode.IsLetter(t[ti-1]) && !unicode.IsDigit(t[ti-1])) {
				score += 25
			}
			lastMatch = ti
			qi++
		}
	}
	if qi < len(q) {
		return 0, false
	}
	return score - len(t)/2, true
}

func (m *Model) buildActionHubContext() sim.ActionHubContext {
	ctx := sim.ActionHubContext{
		IsSandbox:          m.IsSandboxMode(),
		QueuedCommandTypes: make(map[string]int, len(m.DecisionQueue)),
	}
	for _, q := range m.DecisionQueue {
		if q.RemainingMonths > 0 {
			if prev, exists := ctx.QueuedCommandTypes[q.Cmd.Type]; !exists || q.RemainingMonths < prev {
				ctx.QueuedCommandTypes[q.Cmd.Type] = q.RemainingMonths
			}
		}
	}
	if m.client() == nil {
		return ctx
	}

	ch := m.cachedCharacter()
	if len(ch.Careers) > 0 {
		idx := clampInt(m.CareerCursor, 0, len(ch.Careers)-1)
		ctx.SelectedCareerDefID = ch.Careers[idx].DefID
	}
	bizList := m.cachedBusinesses()
	if len(bizList) > 0 {
		idx := clampInt(m.BizCursor, 0, len(bizList)-1)
		ctx.SelectedBusinessID = bizList[idx].BusinessID
	}
	if secs := m.client().SectorList(); len(secs) > 0 {
		ctx.SelectedSectorID = secs[clampInt(m.BizSectorCursor, 0, len(secs)-1)].ID
	}
	ctx.SelectedArchetype = m.selectedBusinessArchetype()
	mkts := m.cachedMarkets()
	if len(mkts.Equities) > 0 {
		ctx.SelectedMarketID = mkts.Equities[clampInt(m.MarketCursor, 0, len(mkts.Equities)-1)].MarketID
	}
	if len(mkts.Bonds) > 0 {
		ctx.SelectedBondCountryID = mkts.Bonds[clampInt(m.BondCursor, 0, len(mkts.Bonds)-1)].CountryID
	}
	soc := m.cachedSocial()
	if len(soc.Contacts) > 0 && m.SocialCursor < len(soc.Contacts) {
		ctx.SelectedContactID = soc.Contacts[clampInt(m.SocialCursor, 0, len(soc.Contacts)-1)].PersonID
	} else if len(soc.Peers) > 0 && m.SocialCursor < len(soc.Contacts)+len(soc.Peers) {
		pIdx := clampInt(m.SocialCursor-len(soc.Contacts), 0, len(soc.Peers)-1)
		ctx.SelectedContactID = soc.Peers[pIdx].PersonID
	}
	world := m.cachedWorld()
	if len(world.Cities) > 0 {
		ctx.SelectedCityID = world.Cities[clampInt(m.CityCursor, 0, len(world.Cities)-1)].CityID
	}
	items := m.cachedItems()
	filteredCat := m.filteredStoreCatalog(items)
	if len(filteredCat) > 0 {
		ctx.SelectedItemDefID = filteredCat[clampInt(m.ItemCatalogCursor, 0, len(filteredCat)-1)].DefID
	}
	if !m.ItemsFocusCatalog && m.ItemOwnedCursor >= 0 && m.ItemOwnedCursor < len(items.OwnedItems) {
		ctx.SelectedOwnedItemID = items.OwnedItems[m.ItemOwnedCursor].EntityID
	} else if len(items.OwnedItems) > 0 {
		ctx.SelectedOwnedItemID = items.OwnedItems[0].EntityID
	}
	if len(items.OwnedProperties) > 0 {
		pIdx := clampInt(m.ItemOwnedCursor-len(items.OwnedItems), 0, len(items.OwnedProperties)-1)
		ctx.SelectedPropertyID = items.OwnedProperties[pIdx].EntityID
	}
	return ctx
}

// FilterHubActions performs deterministic bilingual fuzzy search across all 8 Actions Hub categories.
func filterHubRows(hub sim.ActionsHubView, query string) []sim.ActionRowView {
	q := strings.TrimSpace(query)

	type scoredRow struct {
		row   sim.ActionRowView
		score int
		order int
	}
	var scored []scoredRow
	ord := 0
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			ord++
			if q == "" {
				scored = append(scored, scoredRow{row: act, score: 100, order: ord})
				continue
			}
			hay := act.Title + " " + act.Subtitle + " " + act.Keywords + " " + act.Shortcut + " " + cat.Title
			if sc, ok := FuzzyMatchScore(q, hay); ok {
				if act.Status == wire.ActionStatusReady {
					sc += 15
				}
				scored = append(scored, scoredRow{row: act, score: sc, order: ord})
			}
		}
	}
	if q != "" {
		slices.SortFunc(scored, func(a, b scoredRow) int {
			if n := cmp.Compare(b.score, a.score); n != 0 {
				return n
			}
			return cmp.Compare(a.order, b.order)
		})
	}
	out := make([]sim.ActionRowView, len(scored))
	for i, s := range scored {
		out[i] = s.row
	}
	return out
}

func (m *Model) FilterHubActions(query string) []sim.ActionRowView {
	return filterHubRows(m.cachedActionsHub(), query)
}

func (m *Model) currentHubActions() (sim.ActionsHubView, []sim.ActionRowView) {
	hub := m.cachedActionsHub()
	if strings.TrimSpace(m.HubQuery) != "" {
		return hub, filterHubRows(hub, m.HubQuery)
	}
	if len(hub.Categories) == 0 {
		return hub, nil
	}
	m.HubCategoryIdx = clampInt(m.HubCategoryIdx, 0, len(hub.Categories)-1)
	return hub, hub.Categories[m.HubCategoryIdx].Actions
}

func (m *Model) handleActionsHubKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	hub, rows := m.currentHubActions()

	switch msg.Type {
	case tea.KeyEsc:
		if m.HubSearchMode && m.HubQuery != "" {
			m.HubQuery = ""
			m.HubSearchMode = false
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
			return m, nil
		}
		m.HubSearchMode = false
		return m, m.closeModal("actions_hub")
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyCtrlP, tea.KeyCtrlK:
		m.HubSearchMode = false
		return m, m.closeModal("actions_hub")
	case tea.KeyF2:
		m.popModal("actions_hub")
		m.HubSearchMode = false
		m.ensureStack().PopByID("actions_hub")
		m.OpenSettingsModal()
		return m, nil
	case tea.KeyTab:
		if len(hub.Categories) > 0 {
			m.HubCategoryIdx = (m.HubCategoryIdx + 1) % len(hub.Categories)
			m.HubQuery = ""
			m.HubSearchMode = false
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyShiftTab:
		if len(hub.Categories) > 0 {
			m.HubCategoryIdx = (m.HubCategoryIdx - 1 + len(hub.Categories)) % len(hub.Categories)
			m.HubQuery = ""
			m.HubSearchMode = false
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyLeft:
		if !m.HubSearchMode && m.HubQuery == "" && len(hub.Categories) > 0 {
			m.HubCategoryIdx = (m.HubCategoryIdx - 1 + len(hub.Categories)) % len(hub.Categories)
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyRight:
		if !m.HubSearchMode && m.HubQuery == "" && len(hub.Categories) > 0 {
			m.HubCategoryIdx = (m.HubCategoryIdx + 1) % len(hub.Categories)
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyUp:
		if m.HubActionCursor > 0 {
			m.HubActionCursor--
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyDown:
		if m.HubActionCursor+1 < len(rows) {
			m.HubActionCursor++
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyPgUp:
		m.HubActionCursor = maxInt(m.HubActionCursor-5, 0)
		m.HubNotice = ""
		return m, nil
	case tea.KeyPgDown:
		m.HubActionCursor = minInt(m.HubActionCursor+5, maxInt(len(rows)-1, 0))
		m.HubNotice = ""
		return m, nil
	case tea.KeyHome:
		m.HubActionCursor = 0
		m.HubNotice = ""
		return m, nil
	case tea.KeyEnd:
		m.HubActionCursor = maxInt(len(rows)-1, 0)
		m.HubNotice = ""
		return m, nil
	case tea.KeyEnter:
		if len(rows) == 0 {
			return m, nil
		}
		idx := clampInt(m.HubActionCursor, 0, len(rows)-1)
		return m, m.executeHubAction(rows[idx])
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.HubQuery)
		if len(runes) > 0 {
			m.HubQuery = string(runes[:len(runes)-1])
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		if m.HubQuery == "" {
			m.HubSearchMode = false
		}
		return m, nil
	case tea.KeySpace:
		if m.HubSearchMode || m.HubQuery != "" {
			m.HubQuery += " "
			m.HubSearchMode = true
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
			if m.HubSearchMode || m.HubQuery != "" {
				m.HubQuery += " "
				m.HubSearchMode = true
				m.HubActionCursor = 0
				m.HubScroll = 0
				m.HubNotice = ""
			}
			return m, nil
		}
		if len(msg.Runes) == 1 {
			r := msg.Runes[0]
			if !m.HubSearchMode && m.HubQuery == "" {
				if r >= '1' && r <= '8' {
					idx := int(r - '1')
					if idx < len(hub.Categories) {
						m.HubCategoryIdx = idx
						m.HubActionCursor = 0
						m.HubScroll = 0
						m.HubNotice = ""
					}
					return m, nil
				}
				if r == '/' {
					m.HubSearchMode = true
					m.HubNotice = ""
					return m, nil
				}
			}
		}
		var appended []rune
		for _, r := range msg.Runes {
			if unicode.IsPrint(r) {
				appended = append(appended, r)
			}
		}
		if len(appended) > 0 {
			m.HubSearchMode = true
			m.HubQuery += string(appended)
			m.HubActionCursor = 0
			m.HubScroll = 0
			m.HubNotice = ""
		}
		return m, nil
	default:
		return m, nil
	}
}

func isMouseEscapeFragment(runes []rune, paste bool) bool {
	if len(runes) == 0 {
		return false
	}
	if len(runes) == 1 {
		r := runes[0]
		return r < 0x20 || r == 0x7f
	}
	// Reject SGR/X10 mouse escape fragments even when Bubble Tea classifies rapid mouse bursts as paste.
	_ = paste
	if runes[0] == '[' && (runes[1] == '<' || runes[1] == 'M') {
		return true
	}
	hasDelim := false
	hasTerminator := false
	hasDigit := false
	for _, r := range runes {
		switch {
		case r == '[' || r == '<' || r == ';':
			hasDelim = true
		case r == 'M' || r == 'm':
			hasTerminator = true
		case r >= '0' && r <= '9':
			hasDigit = true
		case r < 0x20 || r == 0x7f:
			return true
		default:
			return false
		}
	}
	return hasDelim && (hasDigit || hasTerminator)
}

func (m *Model) executeHubAction(act sim.ActionRowView) tea.Cmd {
	if act.Status != wire.ActionStatusReady {
		if act.BlockReason != "" {
			m.HubNotice = act.BlockReason
		} else {
			m.HubNotice = pickLang(m.Lang == "ru", "Action currently unavailable.", "Действие сейчас недоступно.")
		}
		return nil
	}
	m.popModal("actions_hub")
	m.HubSearchMode = false
	m.HubNotice = ""
	if act.Kind == sim.ActionKindCommand && act.Command != nil {
		m.queuePreview(*act.Command)
		return nil
	}
	return m.executeHubIntent(act.IntentID)
}

func (m *Model) executeHubIntent(intentID string) tea.Cmd {
	switch intentID {
	case "open_job_search":
		m.ActiveTab = TabCareer
		m.OpenJobSearchModal()
	case "open_education_modal":
		m.OpenEducationModal()
	case "open_mortgage_modal":
		m.OpenMortgageModal()
	case "open_housing_modal":
		m.ActiveTab = TabCashflow
		m.OpenHousingModal()
	case "open_credit_modal":
		m.ActiveTab = TabCashflow
		m.OpenCreditModal()
	case "retirement":
		m.ActiveTab = TabCashflow
		m.OpenRetirementModal()
	case "open_crime_modal":
		m.OpenCrimeModal()
	case "open_civil_modal":
		m.OpenCivilCourtModal()
	case "open_civic_modal":
		m.OpenCivicModal()
	case "open_items_shop":
		m.ActiveTab = TabItems
	case "open_credentials_modal", "open_items_licenses":
		m.ActiveTab = TabCareer
		m.OpenCredentialsModal()
	case "open_plans_modal":
		m.ActiveTab = TabItems
		m.OpenPlansModal()
	case "dating_profile":
		m.ActiveTab = TabSocial
		m.OpenDatingModal()
	case "household_finance":
		m.ActiveTab = TabSocial
		m.OpenFinanceModal()
	case "resolve_dispute":
		m.ActiveTab = TabSocial
		m.OpenDisputeModal()
	case "contraception":
		m.ActiveTab = TabSocial
		m.OpenContraceptionModal()
	case "social_circles":
		m.ActiveTab = TabSocial
		m.OpenSocialCirclesModal()
	case "identity_beliefs":
		m.OpenIdentityModal()
	case "change_name":
		m.OpenIdentityModal()
		m.IdentityModalCursor = 9
	case "family_planning":
		m.ActiveTab = TabSocial
		m.OpenFamilyPlanModal()
	case "estate_wills":
		m.ActiveTab = TabSocial
		m.OpenEstateModal()
	case "open_mobility_modal":
		m.ActiveTab = TabWorld
		targetISO := ""
		if w := m.client().QueryWorld(m.Lang); m.CityCursor >= 0 && m.CityCursor < len(w.Cities) {
			targetISO = w.Cities[m.CityCursor].CountryISO3
		}
		m.OpenMobilityModal(targetISO)
	case "open_wedding_modal":
		m.ActiveTab = TabSocial
		m.OpenWeddingModal(0)
	case "open_family_tree":
		m.ActiveTab = TabSocial
		m.OpenFamilyTreeModal(false)
	case "open_bucket_modal":
		m.OpenBucketListModal(false)
	case "open_travel_modal":
		m.OpenTravelModal("")
	case "open_lifestyle_modal":
		m.OpenLifestyleModal()
	case "parenting":
		m.OpenParentingModal()
	case "elder_care":
		m.OpenElderCareModal()
	case "open_global_search":
		m.OpenGlobalSearch()
	case "open_settings":
		m.OpenSettingsModal()
	case "open_autopilot_modal":
		m.OpenAutopilotModal()
	case "open_journal_graph":
		m.OpenJournalGraph()
	case "open_life_review":
		m.OpenLifeReview()
	case "open_memoir_reader":
		m.OpenMemoirReader()
	case "open_family_office":
		m.OpenFamilyOfficeModal()
	case "open_remittance":
		m.OpenRemittanceModal()
	case "open_secrets_modal":
		m.OpenSecretsModal()
	case "open_visa_matrix":
		m.OpenVisaMatrixModal()
	case "open_city_compare":
		m.OpenCityCompareModal()
	case "open_tax_fire_sim":
		m.OpenTaxFIRESimModal()
	case "open_hall_of_fame":
		m.OpenHallOfFameModal()
	case "toggle_inspector":
		m.ShowDrawer = !m.ShowDrawer
	case "toggle_lang":
		m.ToggleLang()
	case "cycle_icon_mode":
		m.CycleIconMode()
	case "open_help":
		m.openModal("help")
	case "cycle_focus":
		m.cycleFocus()
	case "toggle_play":
		return m.TogglePlay()
	case "step_month":
		m.AdvanceTurn()
	case "fork_timeline":
		if m.IsSandboxMode() {
			m.ForkTimeline()
		}
	case "compare_timelines":
		if m.IsSandboxMode() {
			m.OpenTimelineDiff()
		}
	}
	return nil
}

func (m *Model) hubBadgeStyle(status wire.ActionAvailabilityStatus) lipgloss.Style {
	switch status {
	case wire.ActionStatusReady:
		return m.Theme.Positive
	case wire.ActionStatusNeedCash, wire.ActionStatusCooldown:
		return m.Theme.Warning
	case wire.ActionStatusInProgress:
		return m.Theme.Badge
	case wire.ActionStatusCompleted:
		return m.Theme.Muted
	default:
		return m.Theme.Locked
	}
}

// RenderActionsHubModal renders the 8-category Actions Hub overlay (Wide 2-pane or Compact 2x4 grid)
// with EN/RU fuzzy search, live semantic status badges, and full mouse hit-testing.
func (m *Model) RenderActionsHubModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := width < 96 || height <= 25
	hub, rows := m.currentHubActions()
	if len(rows) > 0 {
		m.HubActionCursor = clampInt(m.HubActionCursor, 0, len(rows)-1)
	} else {
		m.HubActionCursor = 0
	}

	fm := kit.ComputeModalFrame(width, height, 108, 78)
	boxW := fm.BoxW
	padV := fm.PadV
	padX := fm.PadX
	innerW := fm.InnerW

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	titleTxt := m.tr("ui.hub.title")
	if strings.TrimSpace(m.HubQuery) != "" {
		titleTxt = fmt.Sprintf("%s · %s (%d)", m.tr("ui.hub.title"), m.tr("ui.hub.search_results"), len(rows))
	}

	headerLine := m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(titleTxt), m.Theme.Muted.Render(closeBtn), innerW)

	var searchLine string
	searchLabel := pickLang(ru, "Search: ", "Поиск: ")
	if m.HubQuery == "" && !m.HubSearchMode {
		searchLine = m.Theme.Badge.Render(searchLabel) + m.Theme.Muted.Render(FitWidth(m.tr("ui.hub.search_hint"), innerW-ansi.StringWidth(searchLabel)))
	} else {
		searchLine = m.Theme.Badge.Render(searchLabel) + m.Theme.CharName.Render(FitWidth(m.HubQuery+"_", innerW-ansi.StringWidth(searchLabel)))
	}
	ruleLine := m.Theme.RuleLine(innerW)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec
	listRelX, listRelY, listW, listH := 0, 0, 0, 0

	lines := []string{headerLine, searchLine}
	// Search bar click focuses search mode.
	hits = append(hits, hitSpec{
		relX: 0, relY: 1, w: innerW,
		cb: func(mod *Model) tea.Cmd {
			mod.HubSearchMode = true
			return nil
		},
	})
	// Close button click on header line.
	closeW := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-closeW, 0), relY: 0, w: closeW,
		cb: func(mod *Model) tea.Cmd {
			mod.HubSearchMode = false
			return mod.closeModal("actions_hub")
		},
	})
	prevHubCur, hadPrevHubCur := m.paneMaxOffsets["__cur_hub"]
	hubCurChanged := !hadPrevHubCur || prevHubCur != m.HubActionCursor

	blockText := strings.TrimSpace(m.HubNotice)
	if blockText == "" && len(rows) > 0 {
		sel := rows[clampInt(m.HubActionCursor, 0, len(rows)-1)]
		if sel.Status != wire.ActionStatusReady && sel.BlockReason != "" {
			blockText = sel.BlockReason
		}
	}
	var blockLines []string
	if blockText != "" {
		rail := "┃ "
		if m.Theme.ASCII {
			rail = "| "
		}
		blockW := maxInt(innerW-2, 10)
		wrapped := WrapPlain(blockText, blockW)
		maxBlockLines := 2
		if height <= 26 {
			maxBlockLines = 1
		}
		if len(wrapped) > maxBlockLines {
			wrapped = append([]string(nil), wrapped[:maxBlockLines]...)
			wrapped[maxBlockLines-1] = TruncateTail(wrapped[maxBlockLines-1], blockW, m.Theme.ASCII)
		}
		for _, wl := range wrapped {
			blockLines = append(blockLines, ClampLine(m.Theme.RailWarning.Render(rail)+m.Theme.Warning.Render(wl), innerW))
		}
	}

	renderActionRow := func(act sim.ActionRowView, rowW int, selected bool) string {
		prefix := "  "
		if selected {
			prefix = "> "
		}
		badge := act.BadgeText
		if act.Status == wire.ActionStatusReady && act.DurationMonths > 0 {
			badge = fmt.Sprintf("[%d%s] %s", act.DurationMonths, pickLang(ru, "m", "м"), badge)
		}
		badgeW := ansi.StringWidth(badge)
		leftBudget := maxInt(rowW-badgeW-1, 14)

		leftPlain := prefix + act.Title
		if act.Shortcut != "" && leftBudget >= 30 {
			leftPlain += " " + act.Shortcut
		}
		if act.Subtitle != "" && !compact && ansi.StringWidth(leftPlain)+4 < leftBudget {
			leftPlain += " · " + act.Subtitle
		}
		leftFit := FitWidth(leftPlain, leftBudget)

		var leftStyled string
		if selected {
			leftStyled = m.Theme.Selected.Render(leftFit)
		} else if act.Status == wire.ActionStatusReady {
			leftStyled = m.Theme.Value.Render(leftFit)
		} else {
			leftStyled = m.Theme.Locked.Render(leftFit)
		}
		badgeStyled := m.hubBadgeStyle(act.Status).Render(badge)
		return FitWidth(leftStyled+" "+badgeStyled, rowW)
	}

	if compact {
		// Compact 2x4 Category Grid.
		cols := 4
		colW := maxInt((innerW-3)/cols, 10)
		for rowIdx := 0; rowIdx < 2; rowIdx++ {
			relY := len(lines)
			var cells []string
			curX := 0
			for col := 0; col < cols; col++ {
				catI := rowIdx*cols + col
				if catI >= len(hub.Categories) {
					break
				}
				cat := hub.Categories[catI]
				lbl := fmt.Sprintf("[%d]%s", cat.Index, cat.CompactTitle)
				cellTxt := FitWidth(lbl, colW)
				activeCat := strings.TrimSpace(m.HubQuery) == "" && catI == m.HubCategoryIdx
				if activeCat {
					cells = append(cells, m.Theme.Selected.Render(cellTxt))
				} else if cat.ReadyCount > 0 {
					cells = append(cells, m.Theme.Badge.Render(cellTxt))
				} else {
					cells = append(cells, m.Theme.Muted.Render(cellTxt))
				}
				idxCopy := catI
				hits = append(hits, hitSpec{
					relX: curX, relY: relY, w: colW,
					cb: func(mod *Model) tea.Cmd {
						mod.HubCategoryIdx = idxCopy
						mod.HubQuery = ""
						mod.HubSearchMode = false
						mod.HubActionCursor = 0
						mod.HubScroll = 0
						mod.HubNotice = ""
						return nil
					},
				})
				curX += colW + 1
			}
			lines = append(lines, FitWidth(strings.Join(cells, " "), innerW))
		}
		lines = append(lines, ruleLine)

		maxVisible := clampInt(height-11-len(blockLines), 4, 11)
		if hubCurChanged {
			if m.HubActionCursor < m.HubScroll {
				m.HubScroll = m.HubActionCursor
			}
			if m.HubActionCursor >= m.HubScroll+maxVisible {
				m.HubScroll = m.HubActionCursor - maxVisible + 1
			}
		}
		maxScroll := maxInt(len(rows)-maxVisible, 0)
		m.HubScroll = clampInt(m.HubScroll, 0, maxScroll)
		m.setPaneOffset("actions_hub_list", m.HubScroll)
		m.paneMaxOffsets["__cur_hub"] = m.HubActionCursor
		listRelX, listRelY, listW, listH = 0, len(lines), innerW, maxVisible

		if len(rows) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.hub.empty"), innerW)))
			for i := 1; i < maxVisible; i++ {
				lines = append(lines, FitWidth("", innerW))
			}
		} else {
			end := minInt(m.HubScroll+maxVisible, len(rows))
			for i := m.HubScroll; i < end; i++ {
				relY := len(lines)
				act := rows[i]
				lines = append(lines, renderActionRow(act, innerW, i == m.HubActionCursor))
				idxCopy := i
				actCopy := act
				hits = append(hits, hitSpec{
					relX: 0, relY: relY, w: innerW,
					cb: func(mod *Model) tea.Cmd {
						mod.HubActionCursor = idxCopy
						return mod.executeHubAction(actCopy)
					},
				})
			}
			for n := end - m.HubScroll; n < maxVisible; n++ {
				lines = append(lines, FitWidth("", innerW))
			}
		}
	} else {
		// Wide 2-Pane Split: Left 31-cell Categories | Right Action List.
		lines = append(lines, ruleLine)
		leftW := 31
		rightW := maxInt(innerW-leftW-3, 36)
		bodyRows := clampInt(height-13-len(blockLines), 8, 16)
		if hubCurChanged {
			if m.HubActionCursor < m.HubScroll {
				m.HubScroll = m.HubActionCursor
			}
			if m.HubActionCursor >= m.HubScroll+bodyRows {
				m.HubScroll = m.HubActionCursor - bodyRows + 1
			}
		}
		maxScroll := maxInt(len(rows)-bodyRows, 0)
		m.HubScroll = clampInt(m.HubScroll, 0, maxScroll)
		m.setPaneOffset("actions_hub_list", m.HubScroll)
		m.paneMaxOffsets["__cur_hub"] = m.HubActionCursor
		listRelX, listRelY, listW, listH = leftW+3, len(lines), rightW, bodyRows

		sepChar := " │ "
		if m.Theme.ASCII {
			sepChar = " | "
		}
		sep := m.Theme.Rule.Render(sepChar)
		for r := 0; r < bodyRows; r++ {
			relY := len(lines)
			var leftCell string
			if r < len(hub.Categories) {
				cat := hub.Categories[r]
				lbl := fmt.Sprintf("[%d] %s", cat.Index, cat.Title)
				cnt := fmt.Sprintf("(%d)", cat.ReadyCount)
				rowStr := m.Theme.FitWidth(m.Theme.JoinLeftRight(lbl, cnt, leftW), leftW)
				activeCat := strings.TrimSpace(m.HubQuery) == "" && r == m.HubCategoryIdx
				if activeCat {
					leftCell = m.Theme.Selected.Render(rowStr)
				} else if cat.ReadyCount > 0 {
					leftCell = m.Theme.Value.Render(rowStr)
				} else {
					leftCell = m.Theme.Muted.Render(rowStr)
				}
				idxCopy := r
				hits = append(hits, hitSpec{
					relX: 0, relY: relY, w: leftW,
					cb: func(mod *Model) tea.Cmd {
						mod.HubCategoryIdx = idxCopy
						mod.HubQuery = ""
						mod.HubSearchMode = false
						mod.HubActionCursor = 0
						mod.HubScroll = 0
						mod.HubNotice = ""
						return nil
					},
				})
			} else {
				leftCell = FitWidth("", leftW)
			}

			var rightCell string
			if len(rows) == 0 {
				if r == 0 {
					rightCell = m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.hub.empty"), rightW))
				} else {
					rightCell = FitWidth("", rightW)
				}
			} else if idx := m.HubScroll + r; idx < len(rows) {
				act := rows[idx]
				rightCell = renderActionRow(act, rightW, idx == m.HubActionCursor)
				idxCopy := idx
				actCopy := act
				hits = append(hits, hitSpec{
					relX: leftW + 3, relY: relY, w: rightW,
					cb: func(mod *Model) tea.Cmd {
						mod.HubActionCursor = idxCopy
						return mod.executeHubAction(actCopy)
					},
				})
			} else {
				rightCell = FitWidth("", rightW)
			}
			lines = append(lines, FitWidth(leftCell+sep+rightCell, innerW))
		}
	}

	lines = append(lines, ruleLine)
	if len(blockLines) > 0 {
		lines = append(lines, blockLines...)
	}
	footerText := m.tr("ui.hub.footer")
	if innerW < 84 {
		footerText = m.tr("ui.hub.footer_compact")
	}
	lines = append(lines, m.Theme.Footer.Render(FitWidth(footerText, innerW)))

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	if listH > 0 && listW > 0 {
		m.registerPaneRect("actions_hub_list", startX+listRelX, startY+listRelY, minInt(startX+listRelX+listW-1, width-1), minInt(startY+listRelY+listH-1, height-1), maxInt(len(rows)-listH, 0))
	}
	return ClampFrame(placed, width, height)
}

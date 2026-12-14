package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

const weddingModalRowCount = 4

var (
	weddingTierOrder   = modern.AllWeddingTiers()
	travelStyleOrder   = []string{modern.TripStyleBudget, modern.TripStyleStandard, modern.TripStyleLuxury}
	travelCompOrder    = []string{modern.TripCompSolo, modern.TripCompPartner, modern.TripCompFamily}
	travelStyleCostPct = [3]kernel.Amount{65, 100, 220}
	travelCompCostPct  = [3]kernel.Amount{100, 165, 215}
)

func (m *Model) weddingEligiblePartners() []sim.SocialContactRow {
	if m.Engine == nil {
		return nil
	}
	soc := m.Engine.QuerySocial(m.Lang)
	hasSpouse := false
	for _, c := range soc.Contacts {
		if c.Alive && c.Relation == "spouse" && c.Stage != modern.StageDivorced && c.Stage != modern.StageWidowed {
			hasSpouse = true
			break
		}
	}
	if hasSpouse {
		return nil
	}
	var out []sim.SocialContactRow
	for _, c := range soc.Contacts {
		if c.Alive && c.AgeYears >= 18 && c.CanMarryDirect {
			out = append(out, c)
		}
	}
	return out
}

// OpenWeddingModal opens the v0.21.1 Wedding Ceremony Tier, Honeymoon & Prenup planner modal.
func (m *Model) OpenWeddingModal(targetID kernel.EntityID) {
	m.pauseForModal()
	m.ShowWeddingModal = true
	m.WeddingNotice = ""
	m.WeddingCursor = clampInt(m.WeddingCursor, 0, weddingModalRowCount-1)
	m.WeddingTierIdx = clampInt(m.WeddingTierIdx, 0, len(weddingTierOrder)-1)
	elig := m.weddingEligiblePartners()
	if targetID != 0 {
		m.WeddingTargetID = targetID
	}
	found := false
	for _, c := range elig {
		if c.PersonID == m.WeddingTargetID {
			found = true
			break
		}
	}
	if !found {
		if len(elig) > 0 {
			m.WeddingTargetID = elig[0].PersonID
		} else {
			m.WeddingTargetID = 0
		}
	}
	m.setPaneOffset("wedding_modal_body", 0)
}

func (m *Model) handleWeddingModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	elig := m.weddingEligiblePartners()
	m.WeddingCursor = clampInt(m.WeddingCursor, 0, weddingModalRowCount-1)
	m.WeddingTierIdx = clampInt(m.WeddingTierIdx, 0, len(weddingTierOrder)-1)

	switch key {
	case "esc", "q":
		m.ShowWeddingModal = false
		m.WeddingNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		m.WeddingCursor = (m.WeddingCursor - 1 + weddingModalRowCount) % weddingModalRowCount
		m.WeddingNotice = ""
		return m, nil
	case "down", "j":
		m.WeddingCursor = (m.WeddingCursor + 1) % weddingModalRowCount
		m.WeddingNotice = ""
		return m, nil
	case "left", "h", "right", "l", "space", " ":
		delta := 1
		if key == "left" || key == "h" {
			delta = -1
		}
		switch m.WeddingCursor {
		case 0:
			if len(elig) > 1 {
				curIdx := 0
				for i, c := range elig {
					if c.PersonID == m.WeddingTargetID {
						curIdx = i
						break
					}
				}
				next := (curIdx + delta + len(elig)) % len(elig)
				m.WeddingTargetID = elig[next].PersonID
			} else if len(elig) == 1 {
				m.WeddingTargetID = elig[0].PersonID
			}
		case 1:
			m.WeddingTierIdx = (m.WeddingTierIdx + delta + len(weddingTierOrder)) % len(weddingTierOrder)
		case 2:
			m.WeddingHoneymoon = !m.WeddingHoneymoon
		case 3:
			m.WeddingPrenup = !m.WeddingPrenup
		}
		m.WeddingNotice = ""
		return m, nil
	case "enter":
		if len(elig) == 0 || m.WeddingTargetID == 0 {
			m.WeddingNotice = pickLang(ru,
				"No eligible partner ready for marriage (reach Engagement or long-term Trust 75+).",
				"Нет подходящего партнёра для брака (нужна помолвка или доверие 75+).")
			return m, nil
		}
		tier := weddingTierOrder[m.WeddingTierIdx]
		raw, _ := sim.MarshalPayload(sim.MarryPayload{
			TargetID:    m.WeddingTargetID,
			Prenup:      m.WeddingPrenup,
			WeddingTier: tier,
			Honeymoon:   m.WeddingHoneymoon,
		})
		m.ShowWeddingModal = false
		m.WeddingNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: raw})
	}
	return m, nil
}

// RenderWeddingModal renders the interactive v0.21.1 Wedding Ceremony Planner modal.
func (m *Model) RenderWeddingModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	elig := m.weddingEligiblePartners()
	m.WeddingCursor = clampInt(m.WeddingCursor, 0, weddingModalRowCount-1)
	m.WeddingTierIdx = clampInt(m.WeddingTierIdx, 0, len(weddingTierOrder)-1)

	var selPartner *sim.SocialContactRow
	for i := range elig {
		if elig[i].PersonID == m.WeddingTargetID {
			selPartner = &elig[i]
			break
		}
	}
	if selPartner == nil && len(elig) > 0 {
		selPartner = &elig[0]
		m.WeddingTargetID = elig[0].PersonID
	}

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 92)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	minBtn := m.tr("ui.dock.minimize_btn")
	title := pickLang(ru, "Wedding & Ceremony Planner", "Планировщик свадьбы и медового месяца")
	lines := []string{
		joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	tier := weddingTierOrder[m.WeddingTierIdx]
	tierText := tier
	if m.Engine != nil {
		tierText = m.tr("modern.wedding.tier." + tier)
	}
	cerUSD := modern.WeddingCeremonyUSD(tier)
	totalBaseUSD := cerUSD
	if m.WeddingHoneymoon {
		totalBaseUSD += modern.HoneymoonBaseUSD
	}
	cerCostStr := pickLang(ru, "Free", "Бесплатно")
	if cerUSD > 0 {
		cerCostStr = "~" + m.formatMoney(cerUSD, kernel.ReserveCurrency)
	}
	hmCostStr := m.formatMoney(modern.HoneymoonBaseUSD, kernel.ReserveCurrency)
	estTotalStr := pickLang(ru, "Registration only", "Только пошлина ЗАГСа")
	if totalBaseUSD > 0 {
		estTotalStr = "~" + m.formatMoney(totalBaseUSD, kernel.ReserveCurrency)
	}

	subLine := fmt.Sprintf("%s: %s · %s: %.2fx (+%.0f %s, +%.0f %s)",
		pickLang(ru, "Base Budget", "Базовый бюджет"), estTotalStr,
		pickLang(ru, "Joy", "Эффект"), modern.WeddingReliefMultiplier(tier, m.WeddingHoneymoon),
		modern.WeddingBondDelta(tier), pickLang(ru, "Bond", "Близость"),
		modern.WeddingReputationDelta(tier), pickLang(ru, "Rep", "Реп."),
	)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(subLine, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	partnerVal := pickLang(ru, "None eligible", "Нет подходящего партнёра")
	if selPartner != nil {
		partnerVal = fmt.Sprintf("%s (%s)", selPartner.Name, selPartner.StageText)
	}
	yesLbl := pickLang(ru, "Yes", "Да")
	noLbl := pickLang(ru, "No", "Нет")
	hmVal := noLbl
	if m.WeddingHoneymoon {
		hmVal = fmt.Sprintf("%s (+%s)", yesLbl, hmCostStr)
	}
	prVal := noLbl
	if m.WeddingPrenup {
		prVal = yesLbl
	}

	rows := []struct {
		label string
		val   string
		avail bool
	}{
		{pickLang(ru, "Partner", "Партнёр"), partnerVal, selPartner != nil},
		{pickLang(ru, "Ceremony Tier", "Формат церемонии"), fmt.Sprintf("< %s > (%s)", tierText, cerCostStr), true},
		{pickLang(ru, "Honeymoon Trip", "Медовый месяц"), fmt.Sprintf("< %s >", hmVal), true},
		{pickLang(ru, "Prenuptial Agreement", "Брачный договор"), fmt.Sprintf("< %s >", prVal), true},
	}

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		rowLines := make([]int, len(rows))
		for i, r := range rows {
			rowLines[i] = len(bl)
			active := m.WeddingCursor == i
			prefix := "  "
			nameSt := m.Theme.Value
			valSt := m.Theme.Badge
			if !r.avail {
				nameSt = m.Theme.Muted
				valSt = m.Theme.Muted
			}
			if active {
				prefix = "> "
				nameSt = m.Theme.Selected
			}
			valTxt := TruncateTail(r.val, maxInt(w/2, 16), m.Theme.ASCII)
			leftW := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(valTxt)-2, 12)
			lblTxt := TruncateTail(r.label, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), valSt.Render(valTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.WeddingCursor = idxCopy
					key := "enter"
					if idxCopy > 0 {
						key = "right"
					}
					_, cmd := mod.handleWeddingModalKey(key)
					return cmd
				},
			})
			bl = append(bl, line)
		}
		bl = append(bl, "")
		bl = append(bl, WrapStyledLines(pickLang(ru,
			"Left/Right or Space cycles partner, tier, honeymoon and prenup. Confirm via Enter -> Preview.",
			"Влево/Вправо или Пробел меняет параметры. Enter открывает расчёт и подтверждение."),
			w, m.Theme.Muted)...)
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-4, 5), 14)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("wedding_modal_body")
	if m.WeddingCursor >= 0 && m.WeddingCursor < len(rowLines) {
		rl := rowLines[m.WeddingCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "wedding_modal_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("wedding_modal_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.WeddingNotice != "" {
		lines = append(lines, WrapStyledLines(m.WeddingNotice, innerW, m.Theme.Warning)...)
	} else {
		applyBtn := pickLang(ru, "[Enter: Confirm]", "[Enter: Подтвердить]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := applyBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Down Row · Left/Right Option · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		aw := ansi.StringWidth(applyBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: aw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleWeddingModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + aw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleWeddingModalKey("esc"); return cmd },
			},
		)
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("wedding_modal_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

func localizedTripCompanionsLabel(comp string, ru bool) string {
	switch modern.NormalizeTripCompanions(comp) {
	case modern.TripCompPartner:
		return pickLang(ru, "With Partner", "С партнёром")
	case modern.TripCompFamily:
		return pickLang(ru, "Whole Family", "Со всей семьёй")
	default:
		return pickLang(ru, "Solo", "Соло")
	}
}

// OpenTravelModal opens the v0.21.1 Destination Tourism & Passport Stamps planner modal.
func (m *Model) OpenTravelModal(targetISO string) {
	m.pauseForModal()
	m.ShowTravelModal = true
	m.TravelNotice = ""
	m.TravelStyleIdx = clampInt(m.TravelStyleIdx, 0, len(travelStyleOrder)-1)
	m.TravelCompIdx = clampInt(m.TravelCompIdx, 0, len(travelCompOrder)-1)
	if m.Engine != nil {
		dests := m.Engine.QueryTravelCatalog(m.Lang)
		if targetISO != "" {
			for i, d := range dests {
				if strings.EqualFold(d.ISO3, targetISO) {
					m.TravelCursor = i
					break
				}
			}
		}
		m.TravelCursor = clampInt(m.TravelCursor, 0, maxInt(len(dests)-1, 0))
	} else {
		m.TravelCursor = 0
	}
	m.setPaneOffset("travel_modal_body", 0)
}

func (m *Model) handleTravelModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	if m.Engine == nil {
		if key == "esc" || key == "q" {
			m.ShowTravelModal = false
			return m, m.maybeResumeAutoPlay()
		}
		return m, nil
	}
	dests := m.Engine.QueryTravelCatalog(m.Lang)
	if len(dests) > 0 {
		m.TravelCursor = clampInt(m.TravelCursor, 0, len(dests)-1)
	} else {
		m.TravelCursor = 0
	}
	m.TravelStyleIdx = clampInt(m.TravelStyleIdx, 0, len(travelStyleOrder)-1)
	m.TravelCompIdx = clampInt(m.TravelCompIdx, 0, len(travelCompOrder)-1)

	switch key {
	case "esc", "q":
		m.ShowTravelModal = false
		m.TravelNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		if len(dests) > 0 {
			m.TravelCursor = (m.TravelCursor - 1 + len(dests)) % len(dests)
			m.TravelNotice = ""
		}
		return m, nil
	case "down", "j":
		if len(dests) > 0 {
			m.TravelCursor = (m.TravelCursor + 1) % len(dests)
			m.TravelNotice = ""
		}
		return m, nil
	case "left", "h":
		m.TravelStyleIdx = (m.TravelStyleIdx - 1 + len(travelStyleOrder)) % len(travelStyleOrder)
		m.TravelNotice = ""
		return m, nil
	case "right", "l":
		m.TravelStyleIdx = (m.TravelStyleIdx + 1) % len(travelStyleOrder)
		m.TravelNotice = ""
		return m, nil
	case "1":
		m.TravelStyleIdx = 0
		m.TravelNotice = ""
		return m, nil
	case "2":
		m.TravelStyleIdx = 1
		m.TravelNotice = ""
		return m, nil
	case "3":
		m.TravelStyleIdx = 2
		m.TravelNotice = ""
		return m, nil
	case "[":
		m.TravelCompIdx = (m.TravelCompIdx - 1 + len(travelCompOrder)) % len(travelCompOrder)
		m.TravelNotice = ""
		return m, nil
	case "]", "c":
		m.TravelCompIdx = (m.TravelCompIdx + 1) % len(travelCompOrder)
		m.TravelNotice = ""
		return m, nil
	case "enter":
		if len(dests) == 0 {
			m.TravelNotice = pickLang(ru, "No travel destinations currently available.", "Сейчас нет доступных направлений.")
			return m, nil
		}
		sel := dests[m.TravelCursor]
		raw, _ := sim.MarshalPayload(sim.VacationPayload{
			Mode:       "standard",
			TargetISO3: sel.ISO3,
			TripStyle:  travelStyleOrder[m.TravelStyleIdx],
			Companions: travelCompOrder[m.TravelCompIdx],
		})
		m.ShowTravelModal = false
		m.TravelNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdTakeVacation, Payload: raw})
	}
	return m, nil
}

// RenderTravelModal renders the interactive v0.21.1 Destination Tourism & Passport Stamps modal.
func (m *Model) RenderTravelModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	var dests []sim.TravelDestinationRow
	var ch sim.CharacterView
	var hud sim.HUDView
	if m.Engine != nil {
		dests = m.Engine.QueryTravelCatalog(m.Lang)
		ch = m.Engine.QueryCharacter(m.Lang)
		hud = m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
	}
	if len(dests) > 0 {
		m.TravelCursor = clampInt(m.TravelCursor, 0, len(dests)-1)
	} else {
		m.TravelCursor = 0
	}
	m.TravelStyleIdx = clampInt(m.TravelStyleIdx, 0, len(travelStyleOrder)-1)
	m.TravelCompIdx = clampInt(m.TravelCompIdx, 0, len(travelCompOrder)-1)

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 98)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	minBtn := m.tr("ui.dock.minimize_btn")
	title := pickLang(ru, "Global Travel & Passport Planner", "Туризм и штампы в паспорте")
	lines := []string{
		joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(title, maxInt(innerW-ansi.StringWidth(minBtn)-2, 16), m.Theme.ASCII)),
			m.Theme.Badge.Render(minBtn),
			innerW,
			m.Theme.ASCII,
		),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	stampStr := "—"
	if len(ch.VisitedISO3s) > 0 {
		stampStr = strings.Join(ch.VisitedISO3s, "/")
	}
	summaryLine := fmt.Sprintf("%s: %d · %s (%d): %s",
		pickLang(ru, "Trips", "Поездок"), ch.TripsTaken,
		pickLang(ru, "Passport Stamps", "Штампы в паспорте"), len(ch.VisitedISO3s), stampStr,
	)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(summaryLine, innerW, m.Theme.ASCII)), innerW))

	curStyle := travelStyleOrder[m.TravelStyleIdx]
	curStyleLabel := curStyle
	if m.Engine != nil {
		curStyleLabel = m.tr("modern.trip.style." + curStyle)
	}
	curCompLabel := localizedTripCompanionsLabel(travelCompOrder[m.TravelCompIdx], ru)
	stylePill := fmt.Sprintf("%s: < %s >", pickLang(ru, "Style", "Стиль"), curStyleLabel)
	compPill := fmt.Sprintf("%s: [ %s ]", pickLang(ru, "Group", "Группа"), curCompLabel)
	ctrlRelY := len(lines)
	lines = append(lines, joinLeftRightOpt(m.Theme.Badge.Render(stylePill), m.Theme.Value.Render(compPill), innerW, m.Theme.ASCII))
	styleW := ansi.StringWidth(stylePill)
	compW := ansi.StringWidth(compPill)
	hits = append(hits,
		hitSpec{relX: 0, relY: ctrlRelY, w: styleW, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleTravelModalKey("right"); return cmd }},
		hitSpec{relX: maxInt(innerW-compW, 0), relY: ctrlRelY, w: compW, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleTravelModalKey("]"); return cmd }},
	)
	lines = append(lines, m.Theme.RuleLine(innerW))

	stylePct := travelStyleCostPct[m.TravelStyleIdx]
	compPct := travelCompCostPct[m.TravelCompIdx]

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		rowLines := make([]int, len(dests))
		for i, d := range dests {
			rowLines[i] = len(bl)
			active := m.TravelCursor == i
			prefix := "  "
			nameSt := m.Theme.Value
			if active {
				prefix = "> "
				nameSt = m.Theme.Selected
			}
			costTxt := d.BaseCostText
			if stylePct != 100 || compPct != 100 {
				scaled := d.BaseCostLocal * stylePct * compPct / 10_000
				if scaled < 100 && d.BaseCostLocal > 0 {
					scaled = 100
				}
				costTxt = m.formatMoney(scaled, hud.CashCurrency)
			}
			var tags []string
			if d.Visited {
				tags = append(tags, pickLang(ru, "Stamped", "Посещено"))
			}
			switch {
			case d.IsDomestic:
				tags = append(tags, pickLang(ru, "Domestic", "Внутри страны"))
			case d.VisaRequired:
				tags = append(tags, pickLang(ru, "Tourist Visa", "Тур. виза"))
			default:
				tags = append(tags, pickLang(ru, "Visa Free", "Без визы"))
			}
			rightTxt := fmt.Sprintf("[%s] %s", strings.Join(tags, " · "), costTxt)
			rightSt := m.Theme.Muted
			if d.Visited {
				rightSt = m.Theme.Positive
			} else if d.VisaRequired {
				rightSt = m.Theme.Warning
			}
			leftW := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(rightTxt)-2, 14)
			lbl := fmt.Sprintf("%s (%s)", d.CountryName, d.ISO3)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+TruncateTail(lbl, leftW, m.Theme.ASCII)), rightSt.Render(rightTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.TravelCursor = idxCopy
					_, cmd := mod.handleTravelModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
		}
		if len(dests) == 0 {
			bl = append(bl, WrapStyledLines(pickLang(ru, "No travel destinations loaded.", "Список направлений пуст."), w, m.Theme.Muted)...)
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-4, 5), 18)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("travel_modal_body")
	if m.TravelCursor >= 0 && m.TravelCursor < len(rowLines) {
		rl := rowLines[m.TravelCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "travel_modal_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("travel_modal_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.TravelNotice != "" {
		lines = append(lines, WrapStyledLines(m.TravelNotice, innerW, m.Theme.Warning)...)
	} else {
		applyBtn := pickLang(ru, "[Enter: Book Trip]", "[Enter: Поехать]")
		closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		rightBtns := applyBtn + " " + closeBtn
		footRelY := len(lines)
		footTxt := TruncateTail(pickLang(ru, "Up/Down Dest · Left/Right Style · [/] Group · Tab Min", "Вверх/Вниз · Влево/Вправо Стиль · [/] Группа · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
		lines = append(lines, joinLeftRightOpt(m.Theme.Footer.Render(footTxt), m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW, m.Theme.ASCII))
		rw := ansi.StringWidth(rightBtns)
		aw := ansi.StringWidth(applyBtn)
		cw := ansi.StringWidth(closeBtn)
		rightX := maxInt(innerW-rw, 0)
		hits = append(hits,
			hitSpec{
				relX: rightX, relY: footRelY, w: aw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleTravelModalKey("enter"); return cmd },
			},
			hitSpec{
				relX: rightX + aw + 1, relY: footRelY, w: cw,
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleTravelModalKey("esc"); return cmd },
			},
		)
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("travel_modal_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

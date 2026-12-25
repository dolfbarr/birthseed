package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

type housingChoiceRow struct {
	mode      string
	tier      string
	label     string
	detail    string
	isCurrent bool
	available bool
	isAlt     bool
}

func buildHousingChoices(hs sim.HousingSummaryView, units string, ru bool) []housingChoiceRow {
	lang := "en"
	if ru {
		lang = "ru"
	}
	var rows []housingChoiceRow
	if hs.HasLivingLocalParent {
		rows = append(rows, housingChoiceRow{
			mode:      sim.HousingParents,
			label:     pickLang(ru, "Living with Parents", "Жить с родителями"),
			detail:    pickLang(ru, "Free shelter (privacy impact after 24)", "Бесплатное жильё (стресс после 24 л.)"),
			isCurrent: hs.Mode == sim.HousingParents,
			available: true,
		})
	}
	rows = append(rows, housingChoiceRow{
		mode:      sim.HousingRoommates,
		label:     pickLang(ru, "Shared Apartment (Roommates)", "Комната с соседями"),
		detail:    pickLang(ru, "~50% 1BR rent · no deposit lock", "~50% от 1-комн. · без долгого контракта"),
		isCurrent: hs.Mode == sim.HousingRoommates,
		available: true,
	})
	for _, opt := range hs.Options {
		capLbl := fmt.Sprintf("%d%s", opt.AdultCap, pickLang(ru, "A", "взр."))
		if opt.ChildCap > 0 {
			capLbl += fmt.Sprintf("+%d%s", opt.ChildCap, pickLang(ru, "C", "дет."))
		}
		areaTxt := i18n.FormatArea(float64(opt.AreaSqm), units, lang)
		det := fmt.Sprintf("%s%s · %s %s · %s · %s",
			opt.MonthlyRentText, pickLang(ru, "/mo", "/мес."),
			pickLang(ru, "dep", "деп."), opt.DepositText,
			areaTxt, capLbl,
		)
		rows = append(rows, housingChoiceRow{
			mode:      sim.HousingRent,
			tier:      opt.Tier,
			label:     opt.TierText,
			detail:    det,
			isCurrent: hs.Mode == sim.HousingRent && hs.Tier == opt.Tier,
			available: true,
		})
	}
	// v2.23.0 O3: Alternative & Nomadic Dwellings (listed before Owned Residence so Owned Residence remains the final row).
	for _, am := range []string{"camper_van", "liveaboard_sailboat", "off_grid_cabin", "intentional_cohousing"} {
		rows = append(rows, housingChoiceRow{
			mode:      am,
			label:     sim.LookupPackLocaleText(lang, "modern.housing_mode."+am),
			detail:    sim.LookupPackLocaleText(lang, "modern.v2230.dwelling."+am+".short"),
			isCurrent: hs.Mode == am,
			available: true,
			isAlt:     true,
		})
	}
	if hs.HasOwnedLocalHome {
		rows = append(rows, housingChoiceRow{
			mode:      sim.HousingOwnedPrimary,
			label:     pickLang(ru, "Move into Owned Residence ★", "Переехать в своё жильё ★"),
			detail:    pickLang(ru, "0 rent · tax & ins only", "0 аренды · налог и страховка"),
			isCurrent: hs.Mode == sim.HousingOwnedPrimary,
			available: true,
		})
	}
	return rows
}

// OpenHousingModal opens the residential housing arrangement and lease picker modal ([H]).
func (m *Model) OpenHousingModal() {
	m.pauseForModal()
	m.openModal("housing")
	m.HousingNotice = ""
	if m.client() != nil {
		rows := buildHousingChoices(m.client().QueryHousingSummary(m.Lang), m.MeasurementUnits, m.Lang == "ru")
		m.HousingCursor = 0
		for i, r := range rows {
			if r.isCurrent {
				m.HousingCursor = i
				break
			}
		}
	}
}

func (m *Model) housingRowPreview(r housingChoiceRow) (kernel.CommandEnvelope, wire.ActionPreviewDTO) {
	if m.client() == nil {
		return kernel.CommandEnvelope{}, wire.ActionPreviewDTO{}
	}
	if r.isAlt {
		raw, _ := sim.MarshalPayload(sim.SwitchAlternativeDwellingPayload{Mode: r.mode})
		env := kernel.CommandEnvelope{Type: sim.CmdSwitchAlternativeDwelling, Payload: raw}
		return env, m.client().Preview(m.Lang, env)
	}
	raw, _ := sim.MarshalPayload(sim.ChangeHousingPayload{Mode: r.mode, Tier: r.tier})
	env := kernel.CommandEnvelope{Type: sim.CmdChangeHousing, Payload: raw}
	return env, m.client().Preview(m.Lang, env)
}

func (m *Model) handleHousingModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("housing")
		return m, nil
	}
	rows := buildHousingChoices(m.client().QueryHousingSummary(m.Lang), m.MeasurementUnits, m.Lang == "ru")
	if len(rows) == 0 {
		m.popModal("housing")
		return m, m.maybeResumeAutoPlay()
	}
	m.HousingCursor = clampInt(m.HousingCursor, 0, len(rows)-1)

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("housing")
		m.HousingNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.HousingCursor > 0 {
			m.HousingCursor--
			m.HousingNotice = ""
		}
		return m, nil
	case "down":
		if m.HousingCursor+1 < len(rows) {
			m.HousingCursor++
			m.HousingNotice = ""
		}
		return m, nil
	case "enter":
		sel := rows[m.HousingCursor]
		env, prev := m.housingRowPreview(sel)
		if !prev.Valid {
			m.HousingNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("housing")
		m.HousingNotice = ""
		return m, m.queuePreview(env)
	case "s":
		raw, _ := sim.MarshalPayload(sim.RequestFamilyShelterPayload{})
		env := kernel.CommandEnvelope{Type: sim.CmdRequestFamilyShelter, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.HousingNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("housing")
		m.HousingNotice = ""
		return m, m.queuePreview(env)
	case "r":
		m.popModal("housing")
		m.HousingNotice = ""
		m.OpenSanctuaryModal(2)
		return m, nil
	case "w":
		raw, _ := sim.MarshalPayload(sim.ApplyWelfarePayload{Program: sim.WelfareProgramBasicAid})
		env := kernel.CommandEnvelope{Type: sim.CmdApplyWelfare, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.HousingNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("housing")
		m.HousingNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderHousingModal renders the centered Housing & Lease Selector overlay.
func (m *Model) RenderHousingModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	hs := m.client().QueryHousingSummary(m.Lang)
	rows := buildHousingChoices(hs, m.MeasurementUnits, ru)
	m.HousingCursor = clampInt(m.HousingCursor, 0, maxInt(len(rows)-1, 0))

	boxW := minInt(width-4, 92)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := pickLang(ru, "Housing & Residential Lease", "Жильё и аренда")
	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	tierLbl := hs.TierText
	if hs.Mode == sim.HousingEmergency || hs.Mode == sim.HousingParents || hs.Mode == sim.HousingRoommates {
		tierLbl = hs.ModeText
	}
	curSummary := fmt.Sprintf("%s: %s · %s: %s",
		pickLang(ru, "Current", "Текущее"), tierLbl,
		pickLang(ru, "Rent", "Аренда"), hs.CurrentRentText)
	if hs.Mode == sim.HousingRent && hs.TierText != "" {
		curSummary = fmt.Sprintf("%s: %s (%s) · %s: %s",
			pickLang(ru, "Current", "Текущее"), hs.ModeText, hs.TierText,
			pickLang(ru, "Rent", "Аренда"), hs.CurrentRentText)
	}
	if hs.ActiveLease {
		curSummary += fmt.Sprintf(" · %s: %s", pickLang(ru, "Deposit", "Депозит"), hs.DepositHeldText)
	}
	if hs.WelfareTierText != "" {
		curSummary += fmt.Sprintf(" · %s: %s", pickLang(ru, "Safety Net", "Соцзащита"), hs.WelfareTierText)
	}
	lines = append(lines, m.Theme.Value.Render(FitWidth(curSummary, innerW)))
	if hs.Mode == sim.HousingEmergency {
		lines = append(lines, m.Theme.Critical.Render(FitWidth(m.tr("ui.housing.emergency_banner"), innerW)))
	}
	if hs.LeaseLockMonthsLeft > 0 {
		lockTxt := fmt.Sprintf("%s: %d %s (%s: %s)",
			pickLang(ru, "Lease lock remaining", "До конца договора"), hs.LeaseLockMonthsLeft, pickLang(ru, "mo", "мес."),
			pickLang(ru, "early break fee", "штраф досрочн."), hs.EarlyBreakFeeText)
		lines = append(lines, m.Theme.Warning.Render(FitWidth(lockTxt, innerW)))
	}
	if hs.OvercrowdedSlots > 0 {
		lines = append(lines, m.Theme.Negative.Render(FitWidth(fmt.Sprintf(
			pickLang(ru, "Overcrowded by %d child slot(s) — upgrade recommended", "Нехватка места (%d дет. слот.) — лучше расширить жильё"),
			hs.OvercrowdedSlots), innerW)))
	}
	if sanc := m.client().QuerySanctuary(m.Lang); sanc.Homestead.Active || len(sanc.Properties) > 0 {
		var sParts []string
		if len(sanc.Properties) > 0 {
			pr := sanc.Properties[0]
			if len(pr.RoomLabels) > 0 {
				sParts = append(sParts, fmt.Sprintf("%s: %s", m.tr("ui.v2230.housing.rooms"), strings.Join(pr.RoomLabels, ", ")))
			}
			if pr.DecorLabel != "" {
				sParts = append(sParts, fmt.Sprintf("%s: %s", m.tr("ui.v2230.housing.decor"), pr.DecorLabel))
			}
		}
		if sanc.Homestead.Active {
			sParts = append(sParts, fmt.Sprintf("%s: %s (-%d%%)", m.tr("ui.v2230.housing.homestead"), sanc.Homestead.Name, sanc.Homestead.GroceryOffsetPct))
		}
		if len(sParts) > 0 {
			lines = append(lines, m.Theme.Positive.Render(FitWidth(strings.Join(sParts, " · "), innerW)))
		}
	}
	if !compact {
		lines = append(lines, "")
	}

	var selPrev wire.ActionPreviewDTO
	maxRows := len(rows)
	if compact && maxRows > 8 {
		maxRows = 8
	}
	startIdx := 0
	if len(rows) > maxRows {
		startIdx = clampInt(m.HousingCursor-maxRows/2, 0, len(rows)-maxRows)
	}
	endIdx := minInt(startIdx+maxRows, len(rows))
	for i := startIdx; i < endIdx; i++ {
		r := rows[i]
		_, prev := m.housingRowPreview(r)
		if i == m.HousingCursor {
			selPrev = prev
		}
		prefix := "  "
		if i == m.HousingCursor {
			prefix = "> "
		}
		curTag := ""
		if r.isCurrent {
			curTag = pickLang(ru, " [Current]", " [Сейчас]")
		}
		left := fmt.Sprintf("%s%s%s · %s", prefix, r.label, curTag, r.detail)
		badge := prev.BadgeText
		bw := ansi.StringWidth(badge)
		leftFit := FitWidth(left, maxInt(innerW-bw-1, 20))
		st := m.Theme.Value
		if i == m.HousingCursor {
			st = m.Theme.Selected
		} else if !prev.Valid {
			st = m.Theme.Locked
		}
		relY := len(lines)
		lines = append(lines, FitWidth(st.Render(leftFit)+" "+m.hubBadgeStyle(prev.Status).Render(badge), innerW))
		idxCopy := i
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd { mod.HousingCursor = idxCopy; mod.HousingNotice = ""; return nil },
		})
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	notice := m.HousingNotice
	if notice == "" && !selPrev.Valid {
		notice = selPrev.ErrorText
	}
	if notice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(notice, innerW)))
	} else {
		lines = append(lines, m.Theme.Positive.Render(FitWidth(
			pickLang(ru, "Select an arrangement and press [Enter] to review.", "Выберите вариант и нажмите [Enter] для предпросмотра."), innerW)))
	}

	confirmBtn := pickLang(ru, "[Enter: Confirm Move]", "[Enter: Подтвердить]")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	confirmSt := m.Theme.Positive
	if !selPrev.Valid {
		confirmSt = m.Theme.Locked
	}
	btnY := len(lines)
	var barParts []string
	bx := 0
	addBarBtn := func(lbl string, st lipgloss.Style, k string) {
		barParts = append(barParts, st.Render(lbl))
		w := ansi.StringWidth(lbl)
		keyCopy := k
		if bx < innerW {
			hits = append(hits, hitSpec{
				relX: bx, relY: btnY, w: minInt(w, innerW-bx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleHousingModalKey(keyCopy); return cmd },
			})
		}
		bx += w + 1
	}
	addBarBtn(confirmBtn, confirmSt, "enter")
	sancBtn := pickLang(ru, "[R: Sanctuary]", "[R: Дом/сад]")
	if compact {
		sancBtn = pickLang(ru, "[R:Home]", "[R:Дом]")
	}
	addBarBtn(sancBtn, m.Theme.Badge, "r")
	if hs.CanFamilyShelter {
		shBtn := pickLang(ru, "[S: Family Shelter]", "[S: К родителям]")
		if compact {
			shBtn = pickLang(ru, "[S:Parents]", "[S:Семья]")
		}
		addBarBtn(shBtn, m.Theme.Badge, "s")
	}
	if hs.CanApplyBasicAid {
		aidBtn := pickLang(ru, "[W: Social Aid]", "[W: Пособие]")
		if compact {
			aidBtn = pickLang(ru, "[W:Aid]", "[W:Пособ.]")
		}
		addBarBtn(aidBtn, m.Theme.Positive, "w")
	}
	leftBar := strings.Join(barParts, " ")
	lines = append(lines, FitWidth(m.Theme.JoinLeftRight(leftBar, m.Theme.Muted.Render(closeBtn), innerW), innerW))
	xw := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleHousingModalKey("esc"); return cmd },
	})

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
	return ClampFrame(placed, width, height)
}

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

const estateModalRowCount = 10

var estatePresetCycle = []struct {
	id, en, ru string
}{
	{modern.WillPresetIntestate, "Intestate (5% Probate)", "Без завещания (5%)"},
	{modern.WillPresetEqualFamily, "Equal Family Will (2%)", "Поровну семье (2%)"},
	{modern.WillPresetPrimaryHeir, "Primary Heir Will (2%)", "Основному наследнику (2%)"},
	{modern.WillPresetCharityLegacy, "Charity Legacy Will (2%)", "Благотворит. завещание (2%)"},
}

var estateCauseCycle = []struct {
	id, en, ru string
}{
	{"education", "Education", "Образование"},
	{"health", "Medical & Health", "Медицина"},
	{"climate", "Climate & Science", "Экология"},
	{"arts", "Arts & Culture", "Культура"},
	{"poverty_relief", "Poverty Relief", "Помощь семьям"},
}

var estateChildTrustPresetCycle = []struct {
	unlockAge int
	stip      string
	en, ru    string
}{
	{18, modern.TrustStipNone, "18 · Standard", "18 · Обычный"},
	{21, modern.TrustStipCleanRecord, "21 · Clean Record", "21 · Без судим."},
	{25, modern.TrustStipBachelorsDegree, "25 · Bachelor's", "25 · Диплом"},
}

type estateChildTrustChoice struct {
	ChildID         kernel.EntityID
	ChildName       string
	AgeYears        int
	ActiveTrusts    int
	TotalEscrowText string
	UnlockAge       int
	Stipulation     string
	PresetEN        string
	PresetRU        string
}

func buildEstateChildTrustChoices(ov sim.EstateOverviewDTO) []estateChildTrustChoice {
	var out []estateChildTrustChoice
	for _, c := range ov.ChildTrusts {
		for _, p := range estateChildTrustPresetCycle {
			if c.AgeYears >= p.unlockAge {
				continue
			}
			out = append(out, estateChildTrustChoice{
				ChildID: c.ChildID, ChildName: c.ChildName, AgeYears: c.AgeYears,
				ActiveTrusts: c.ActiveTrustCount, TotalEscrowText: c.TotalEscrowText,
				UnlockAge: p.unlockAge, Stipulation: p.stip, PresetEN: p.en, PresetRU: p.ru,
			})
		}
	}
	return out
}

func charityShareForPreset(preset string) int64 {
	if preset == modern.WillPresetCharityLegacy {
		return 5000
	}
	return 0
}

var estateTermLifeCycle = []struct {
	id, en, ru string
}{
	{"off", "Off (Cancel / None)", "Выкл (отмена / нет)"},
	{modern.TermLifeTier2x, "2x Annual Median", "2x годовой медианы"},
	{modern.TermLifeTier5x, "5x Annual Median", "5x годовой медианы"},
	{modern.TermLifeTier10x, "10x Annual Median", "10x годовой медианы"},
}

// OpenEstateModal opens the v0.13.3 Formal Wills, Forced Heirship, Term Life & Business Handover modal.
func (m *Model) OpenEstateModal() {
	m.pauseForModal()
	m.ShowEstateModal = true
	m.EstateNotice = ""
	m.EstateModalCursor = clampInt(m.EstateModalCursor, 0, estateModalRowCount-1)

	if m.Engine == nil {
		return
	}
	ov := m.Engine.QueryEstateOverview(m.Lang)
	for i, p := range estatePresetCycle {
		if p.id == ov.WillPreset {
			m.EstatePresetIdx = i
			break
		}
	}
	m.EstateHeirIdx = 0
	for i, h := range ov.HeirCandidates {
		if h.PersonID == ov.PrimaryHeirID {
			m.EstateHeirIdx = i + 1
			break
		}
	}
	m.EstateGuardIdx = 0
	for i, g := range ov.GuardianCandidates {
		if g.PersonID == ov.GuardianID {
			m.EstateGuardIdx = i + 1
			break
		}
	}
	m.EstateTermTierIdx = 0
	if ov.TermLifeTier != "" {
		for i, t := range estateTermLifeCycle {
			if t.id == ov.TermLifeTier {
				m.EstateTermTierIdx = i
				break
			}
		}
	}
	m.EstateBizIdx = clampInt(m.EstateBizIdx, 0, maxInt(len(ov.BusinessHandoverRows)-1, 0))
	m.EstateBizHeirIdx = clampInt(m.EstateBizHeirIdx, 0, len(ov.HeirCandidates))
}

func (m *Model) estateSelectedHeirID(ov sim.EstateOverviewDTO) kernel.EntityID {
	if len(ov.HeirCandidates) == 0 {
		return 0
	}
	idx := clampInt(m.EstateHeirIdx, 0, len(ov.HeirCandidates))
	if idx == 0 {
		return 0
	}
	return ov.HeirCandidates[idx-1].PersonID
}

func (m *Model) estateSelectedGuardianID(ov sim.EstateOverviewDTO) kernel.EntityID {
	if len(ov.GuardianCandidates) == 0 {
		return 0
	}
	idx := clampInt(m.EstateGuardIdx, 0, len(ov.GuardianCandidates))
	if idx == 0 {
		return 0
	}
	return ov.GuardianCandidates[idx-1].PersonID
}

func (m *Model) estateSelectedBizHeirID(ov sim.EstateOverviewDTO) kernel.EntityID {
	var bizHeirs []sim.EstateCandidateDTO
	for _, c := range ov.HeirCandidates {
		if c.EligibleBiz {
			bizHeirs = append(bizHeirs, c)
		}
	}
	if len(bizHeirs) == 0 {
		return 0
	}
	idx := clampInt(m.EstateBizHeirIdx, 0, len(bizHeirs))
	if idx == 0 {
		return 0
	}
	return bizHeirs[idx-1].PersonID
}

func (m *Model) estateActionCommand(ov sim.EstateOverviewDTO, row int) (kernel.CommandEnvelope, bool) {
	presetOpt := estatePresetCycle[clampInt(m.EstatePresetIdx, 0, len(estatePresetCycle)-1)]
	primaryHeirID := m.estateSelectedHeirID(ov)
	guardianID := m.estateSelectedGuardianID(ov)

	switch row {
	case 0:
		raw, _ := sim.MarshalPayload(sim.SetWillPayload{
			Preset:          presetOpt.id,
			PrimaryHeirID:   primaryHeirID,
			GuardianID:      guardianID,
			CharityShareBps: charityShareForPreset(presetOpt.id),
			CivilWillOptOut: ov.CivilWillOptOut,
		})
		return kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: raw}, true
	case 1:
		nextPreset := presetOpt.id
		if nextPreset == modern.WillPresetIntestate && primaryHeirID != 0 {
			nextPreset = modern.WillPresetPrimaryHeir
		}
		raw, _ := sim.MarshalPayload(sim.SetWillPayload{
			Preset:          nextPreset,
			PrimaryHeirID:   primaryHeirID,
			GuardianID:      guardianID,
			CharityShareBps: charityShareForPreset(nextPreset),
			CivilWillOptOut: ov.CivilWillOptOut,
		})
		return kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: raw}, true
	case 2:
		nextPreset := presetOpt.id
		if nextPreset == modern.WillPresetIntestate && guardianID != 0 {
			nextPreset = modern.WillPresetEqualFamily
		}
		raw, _ := sim.MarshalPayload(sim.SetWillPayload{
			Preset:          nextPreset,
			PrimaryHeirID:   primaryHeirID,
			GuardianID:      guardianID,
			CharityShareBps: charityShareForPreset(nextPreset),
			CivilWillOptOut: ov.CivilWillOptOut,
		})
		return kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: raw}, true
	case 3:
		nextOpt := !ov.CivilWillOptOut
		nextPreset := presetOpt.id
		if nextOpt && nextPreset == modern.WillPresetIntestate {
			nextPreset = modern.WillPresetPrimaryHeir
		}
		raw, _ := sim.MarshalPayload(sim.SetWillPayload{
			Preset:          nextPreset,
			PrimaryHeirID:   primaryHeirID,
			GuardianID:      guardianID,
			CharityShareBps: charityShareForPreset(nextPreset),
			CivilWillOptOut: nextOpt,
		})
		return kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: raw}, true
	case 4:
		tOpt := estateTermLifeCycle[clampInt(m.EstateTermTierIdx, 0, len(estateTermLifeCycle)-1)]
		if tOpt.id == "off" {
			raw, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: "cancel"})
			return kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: raw}, true
		}
		act := "enroll"
		if ov.TermLifeActive && ov.TermLifeSource == "contract" {
			act = "change_tier"
		}
		raw, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: act, Tier: tOpt.id})
		return kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: raw}, true
	case 5:
		var bizID kernel.EntityID
		if len(ov.BusinessHandoverRows) > 0 {
			bizID = ov.BusinessHandoverRows[clampInt(m.EstateBizIdx, 0, len(ov.BusinessHandoverRows)-1)].BusinessID
		}
		raw, _ := sim.MarshalPayload(sim.AssignBusinessHeirPayload{
			BusinessID: bizID,
			HeirID:     m.estateSelectedBizHeirID(ov),
		})
		return kernel.CommandEnvelope{Type: sim.CmdAssignBusinessHeir, Payload: raw}, true
	case 6:
		var bizID kernel.EntityID
		if len(ov.BusinessHandoverRows) > 0 {
			bizID = ov.BusinessHandoverRows[clampInt(m.EstateBizIdx, 0, len(ov.BusinessHandoverRows)-1)].BusinessID
		}
		raw, _ := sim.MarshalPayload(sim.HandoverBusinessPayload{BusinessID: bizID})
		return kernel.CommandEnvelope{Type: sim.CmdHandoverBusiness, Payload: raw}, true
	case 7:
		amt := m.estateScaledAmount(max(ov.ChildTrustMinLocal, 10_000))
		choices := buildEstateChildTrustChoices(ov)
		if len(choices) == 0 {
			raw, _ := sim.MarshalPayload(sim.CreateChildTrustPayload{ChildID: 0, Amount: amt, UnlockAge: 21, Stipulation: modern.TrustStipCleanRecord})
			return kernel.CommandEnvelope{Type: sim.CmdCreateChildTrust, Payload: raw}, true
		}
		sel := choices[clampInt(m.EstateChildTrustIdx, 0, len(choices)-1)]
		raw, _ := sim.MarshalPayload(sim.CreateChildTrustPayload{
			ChildID:     sel.ChildID,
			Amount:      amt,
			UnlockAge:   sel.UnlockAge,
			Stipulation: sel.Stipulation,
		})
		return kernel.CommandEnvelope{Type: sim.CmdCreateChildTrust, Payload: raw}, true
	case 8:
		cause := estateCauseCycle[clampInt(m.EstateCharityCauseIdx, 0, len(estateCauseCycle)-1)]
		amt := m.estateScaledAmount(max(ov.SuggestedDonationLocal, 10_000))
		raw, _ := sim.MarshalPayload(sim.DonateCharityPayload{Amount: amt, Cause: cause.id})
		return kernel.CommandEnvelope{Type: sim.CmdDonateCharity, Payload: raw}, true
	case 9:
		focus := estateCauseCycle[clampInt(m.EstateFoundationFocusIdx, 0, len(estateCauseCycle)-1)]
		amt := ov.FoundationMinLocal
		if ov.FoundationActive {
			amt = m.estateScaledAmount(max(ov.SuggestedDonationLocal, 10_000))
		} else {
			if amt < 10_000 {
				amt = 10_000
			}
			amt = m.estateScaledAmount(amt)
		}
		raw, _ := sim.MarshalPayload(sim.CreateFoundationPayload{Amount: amt, Focus: focus.id})
		return kernel.CommandEnvelope{Type: sim.CmdCreateFoundation, Payload: raw}, true
	default:
		return kernel.CommandEnvelope{}, false
	}
}

func (m *Model) cycleEstateOption(delta int) {
	ov := sim.EstateOverviewDTO{}
	if m.Engine != nil {
		ov = m.Engine.QueryEstateOverview(m.Lang)
	}
	switch m.EstateModalCursor {
	case 0:
		m.EstatePresetIdx = (m.EstatePresetIdx + delta + len(estatePresetCycle)) % len(estatePresetCycle)
	case 1:
		n := len(ov.HeirCandidates) + 1
		m.EstateHeirIdx = (m.EstateHeirIdx + delta + n) % n
	case 2:
		n := len(ov.GuardianCandidates) + 1
		m.EstateGuardIdx = (m.EstateGuardIdx + delta + n) % n
	case 4:
		m.EstateTermTierIdx = (m.EstateTermTierIdx + delta + len(estateTermLifeCycle)) % len(estateTermLifeCycle)
	case 5:
		var bizCount int
		for _, c := range ov.HeirCandidates {
			if c.EligibleBiz {
				bizCount++
			}
		}
		n := bizCount + 1
		m.EstateBizHeirIdx = (m.EstateBizHeirIdx + delta + n) % n
	case 6:
		if len(ov.BusinessHandoverRows) > 1 {
			n := len(ov.BusinessHandoverRows)
			m.EstateBizIdx = (m.EstateBizIdx + delta + n) % n
		}
	case 7:
		choices := buildEstateChildTrustChoices(ov)
		if len(choices) > 0 {
			n := len(choices)
			m.EstateChildTrustIdx = (m.EstateChildTrustIdx + delta + n) % n
		}
	case 8:
		n := len(estateCauseCycle)
		m.EstateCharityCauseIdx = (m.EstateCharityCauseIdx + delta + n) % n
	case 9:
		n := len(estateCauseCycle)
		m.EstateFoundationFocusIdx = (m.EstateFoundationFocusIdx + delta + n) % n
	}
}

func (m *Model) handleEstateModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	m.EstateModalCursor = clampInt(m.EstateModalCursor, 0, estateModalRowCount-1)

	switch key {
	case "esc":
		return m, m.closeModal("estate")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "up", "k":
		m.EstateModalCursor = (m.EstateModalCursor - 1 + estateModalRowCount) % estateModalRowCount
		m.EstateNotice = ""
		return m, nil
	case "down", "j":
		m.EstateModalCursor = (m.EstateModalCursor + 1) % estateModalRowCount
		m.EstateNotice = ""
		return m, nil
	case "left", "h":
		m.cycleEstateOption(-1)
		m.EstateNotice = ""
		return m, nil
	case "right", "l":
		m.cycleEstateOption(1)
		m.EstateNotice = ""
		return m, nil
	case "z":
		m.EstateAmountTierIdx = (m.EstateAmountTierIdx + 1) % 4
		m.EstateNotice = ""
		return m, nil
	case "enter":
		if m.Engine == nil {
			return m, nil
		}
		ov := m.Engine.QueryEstateOverview(m.Lang)
		env, ok := m.estateActionCommand(ov, m.EstateModalCursor)
		if !ok {
			return m, nil
		}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			if prev.ErrorText != "" {
				m.EstateNotice = prev.ErrorText
			} else {
				m.EstateNotice = pickLang(ru, "This estate option is currently unavailable.", "Этот параметр наследования сейчас недоступен.")
			}
			return m, nil
		}
		m.ShowEstateModal = false
		m.EstateNotice = ""
		return m, m.queuePreview(env)
	}
	return m, nil
}

// RenderEstateModal renders the interactive Wills, Forced Heirship, Term Life & Business Handover modal.
func (m *Model) RenderEstateModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	ov := sim.EstateOverviewDTO{}
	if m.Engine != nil {
		ov = m.Engine.QueryEstateOverview(m.Lang)
	}

	compact := height <= 25 || width < 96
	boxW := minInt(width-4, 96)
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
	title := m.tr("ui.actions.item.estate_wills")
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

	subSummary := fmt.Sprintf("%s · %s · %s", ov.ISO3, ov.WillPresetLabel, ov.HeirshipLabel)
	lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(subSummary, innerW, m.Theme.ASCII)), innerW))
	lines = append(lines, m.Theme.RuleLine(innerW))

	presetOpt := estatePresetCycle[clampInt(m.EstatePresetIdx, 0, len(estatePresetCycle)-1)]
	termOpt := estateTermLifeCycle[clampInt(m.EstateTermTierIdx, 0, len(estateTermLifeCycle)-1)]

	heirNameSel := pickLang(ru, "None (Auto)", "Автовыбор")
	if hid := m.estateSelectedHeirID(ov); hid != 0 {
		for _, c := range ov.HeirCandidates {
			if c.PersonID == hid {
				heirNameSel = c.Name
				break
			}
		}
	}
	guardNameSel := pickLang(ru, "None (Kin Auto)", "Авто (родня)")
	if gid := m.estateSelectedGuardianID(ov); gid != 0 {
		for _, g := range ov.GuardianCandidates {
			if g.PersonID == gid {
				guardNameSel = g.Name
				break
			}
		}
	}

	optOutBadgeEN, optOutBadgeRU := "N/A", "Не применимо"
	if ov.CanUseCivilWillOptOut {
		if ov.CivilWillOptOut {
			optOutBadgeEN, optOutBadgeRU = "Enabled (Free)", "Вкл (Свобода)"
		} else {
			optOutBadgeEN, optOutBadgeRU = "Off (Faraid)", "Выкл (Фараид)"
		}
	}

	tlBadgeEN, tlBadgeRU := "Off", "Выкл"
	if ov.TermLifeActive {
		amt := m.formatMoney(ov.TermLifeFaceLocal, ov.Currency)
		tlBadgeEN = fmt.Sprintf("%s (%s)", strings.ToUpper(ov.TermLifeTier), amt)
		tlBadgeRU = tlBadgeEN
	}

	var bizRowsName string
	var bizHeirNow string
	var bizCount int
	var hasHandoverReady bool
	if len(ov.BusinessHandoverRows) > 0 {
		br := ov.BusinessHandoverRows[clampInt(m.EstateBizIdx, 0, len(ov.BusinessHandoverRows)-1)]
		bizRowsName = br.Name
		bizHeirNow = br.HeirGMName
		if bizHeirNow == "" {
			bizHeirNow = pickLang(ru, "Unassigned", "Не назначен")
		}
		hasHandoverReady = br.HeirGMID != 0
		bizCount = len(ov.BusinessHandoverRows)
	}
	bizPickName := pickLang(ru, "Clear Heir", "Снять")
	if bhid := m.estateSelectedBizHeirID(ov); bhid != 0 {
		for _, c := range ov.HeirCandidates {
			if c.PersonID == bhid {
				bizPickName = c.Name
				break
			}
		}
	}
	if bizCount == 0 {
		bizRowsName = pickLang(ru, "No Owned Firm", "Нет фирмы")
		bizHeirNow = "—"
	}

	trustChoices := buildEstateChildTrustChoices(ov)
	trustEN, trustRU := "No minor child", "Нет несоверш. детей"
	trustBadgeEN, trustBadgeRU := ov.ChildTrustMinText, ov.ChildTrustMinText
	if len(trustChoices) > 0 {
		selT := trustChoices[clampInt(m.EstateChildTrustIdx, 0, len(trustChoices)-1)]
		trustEN = fmt.Sprintf("%s (%s)", selT.ChildName, selT.PresetEN)
		trustRU = fmt.Sprintf("%s (%s)", selT.ChildName, selT.PresetRU)
		if ov.ChildTrustCooldownMonths > 0 {
			trustBadgeEN = fmt.Sprintf("%dm CD", ov.ChildTrustCooldownMonths)
			trustBadgeRU = fmt.Sprintf("%dм КД", ov.ChildTrustCooldownMonths)
		} else {
			trustBadgeEN = fmt.Sprintf("%d/2 · %s", selT.ActiveTrusts, selT.TotalEscrowText)
			trustBadgeRU = trustBadgeEN
		}
	}
	causeOpt := estateCauseCycle[clampInt(m.EstateCharityCauseIdx, 0, len(estateCauseCycle)-1)]
	charityBadgeEN := fmt.Sprintf("%.0f%% tax · %s", ov.CharityRebateRatePct, ov.YTDCharityHeadroomText)
	charityBadgeRU := fmt.Sprintf("%.0f%% вычет · %s", ov.CharityRebateRatePct, ov.YTDCharityHeadroomText)
	focusOpt := estateCauseCycle[clampInt(m.EstateFoundationFocusIdx, 0, len(estateCauseCycle)-1)]
	foundActEN, foundActRU := "Establish", "Учредить"
	foundBadge := ov.FoundationMinText
	if ov.FoundationActive {
		foundActEN, foundActRU = "Endow", "Пополнить"
		foundBadge = ov.FoundationCorpusText
	}

	rows := []struct {
		en, ru  string
		avail   bool
		badgeEN string
		badgeRU string
	}{
		{
			fmt.Sprintf("Will Preset -> < %s >", presetOpt.en),
			fmt.Sprintf("Порядок завещания -> < %s >", presetOpt.ru),
			true, fmt.Sprintf("%d%% prob.", ov.ProbatePct), fmt.Sprintf("%d%% пошл.", ov.ProbatePct),
		},
		{
			fmt.Sprintf("Designated Primary Heir -> < %s >", heirNameSel),
			fmt.Sprintf("Основной наследник -> < %s >", heirNameSel),
			len(ov.HeirCandidates) > 0, ov.PrimaryHeirName, ov.PrimaryHeirName,
		},
		{
			fmt.Sprintf("Minor Child Guardian -> < %s >", guardNameSel),
			fmt.Sprintf("Опекун для детей <18 -> < %s >", guardNameSel),
			len(ov.GuardianCandidates) > 0, ov.GuardianName, ov.GuardianName,
		},
		{
			"Toggle GCC Non-Muslim Civil Will Opt-Out",
			"Гражданское завещание (ОАЭ/Бахрейн/Катар)",
			ov.CanUseCivilWillOptOut, optOutBadgeEN, optOutBadgeRU,
		},
		{
			fmt.Sprintf("Term Life Policy (<65) -> < %s >", termOpt.en),
			fmt.Sprintf("Срочное страхование (<65) -> < %s >", termOpt.ru),
			ov.CanEnrollTermLife || ov.TermLifeActive, tlBadgeEN, tlBadgeRU,
		},
		{
			fmt.Sprintf("Assign Business Heir (%s) -> < %s >", bizRowsName, bizPickName),
			fmt.Sprintf("Преемник бизнеса (%s) -> < %s >", bizRowsName, bizPickName),
			bizCount > 0, bizHeirNow, bizHeirNow,
		},
		{
			fmt.Sprintf("Hand Over Family Business (%s)", bizRowsName),
			fmt.Sprintf("Передать бизнес преемнику (%s)", bizRowsName),
			bizCount > 0 && hasHandoverReady, "+10% Ops", "+10% оп.",
		},
		{
			fmt.Sprintf("Child Trust Fund -> < %s >", trustEN),
			fmt.Sprintf("Детский траст -> < %s >", trustRU),
			len(trustChoices) > 0 && ov.ChildTrustCooldownMonths == 0, trustBadgeEN, trustBadgeRU,
		},
		{
			fmt.Sprintf("Direct Charity Gift (%s) -> < %s >", ov.SuggestedDonationText, causeOpt.en),
			fmt.Sprintf("Пожертвование (%s) -> < %s >", ov.SuggestedDonationText, causeOpt.ru),
			true, charityBadgeEN, charityBadgeRU,
		},
		{
			fmt.Sprintf("%s Family Foundation -> < %s >", foundActEN, focusOpt.en),
			fmt.Sprintf("%s личный фонд -> < %s >", foundActRU, focusOpt.ru),
			true, foundBadge, foundBadge,
		},
	}

	buildBody := func(w int) ([]string, []PaneHit, []int) {
		var bl []string
		var ph []PaneHit
		rowLines := make([]int, len(rows))

		appendKV := func(kEN, kRU, val string, st lipgloss.Style) {
			if strings.TrimSpace(val) == "" {
				return
			}
			bl = append(bl, RenderWrappedKV(pickLang(ru, kEN, kRU), val, w, m.Theme.Label, st)...)
		}

		taxPct := int(ov.InheritanceTaxRate * 100)
		exTxt := m.formatMoney(ov.EstateExemptionUSD, kernel.ReserveCurrency)
		estTaxTxt := m.formatMoney(ov.EstEstateTaxLocal, ov.Currency)
		appendKV("Forced Heirship", "Обязат. доля", ov.HeirshipLabel, m.Theme.Value)
		appendKV("Estate Tax", "Налог на насл.", fmt.Sprintf("%d%% (> %s) · %s %s", taxPct, exTxt, pickLang(ru, "Est:", "Оценка:"), estTaxTxt), m.Theme.Muted)
		appendKV("Custody", "Опека детей", ov.CustodySummaryText, m.Theme.Badge)
		if ov.TermLifeActive {
			tlVal := fmt.Sprintf("%s -> %d", m.formatMoney(ov.TermLifeFaceLocal, ov.Currency), ov.TermLifeExpiresAge)
			if ov.TermLifeMonthlyLocal > 0 {
				premTxt := m.formatMoney(ov.TermLifeMonthlyLocal, ov.Currency)
				durMo := pickLang(ru, "/m", "/м")
				tlVal = fmt.Sprintf("%s · %s%s -> %d", m.formatMoney(ov.TermLifeFaceLocal, ov.Currency), premTxt, durMo, ov.TermLifeExpiresAge)
			}
			appendKV("Term Life", "Страх. жизни", tlVal, m.Theme.Positive)
		}
		if ov.FoundationActive {
			fVal := fmt.Sprintf("%s · %s (%s)", ov.FoundationCorpusText, ov.FoundationFocusText, pickLang(ru, "5%/yr", "5%/год"))
			appendKV("Foundation", "Личный фонд", fVal, m.Theme.Positive)
		}
		if len(ov.PreviewShares) > 0 {
			var parts []string
			for i, s := range ov.PreviewShares {
				if i >= 3 {
					break
				}
				parts = append(parts, fmt.Sprintf("%s: %s", s.RecipientName, m.formatMoney(s.AmountLocal, s.Currency)))
			}
			appendKV("Est. Split", "Распределение", strings.Join(parts, " | "), m.Theme.Muted)
		}
		bl = append(bl, m.Theme.RuleLine(w))

		for i, r := range rows {
			rowLines[i] = len(bl)
			active := m.EstateModalCursor == i
			prefix := "  "
			nameSt := m.Theme.Value
			if !r.avail {
				nameSt = m.Theme.Muted
			}
			if active {
				prefix = "> "
				nameSt = m.Theme.Selected
			}
			lbl := pickLang(ru, r.en, r.ru)
			badge := pickLang(ru, r.badgeEN, r.badgeRU)
			if strings.TrimSpace(badge) == "" {
				badge = "—"
			}
			badgeTxt := TruncateTail(badge, maxInt(minInt(w/3, 22), 8), m.Theme.ASCII)
			leftW := maxInt(w-ansi.StringWidth(prefix)-ansi.StringWidth(badgeTxt)-2, 16)
			lblTxt := TruncateTail(lbl, leftW, m.Theme.ASCII)
			line := ClampLine(joinLeftRightOpt(nameSt.Render(prefix+lblTxt), m.Theme.Muted.Render(badgeTxt), w, m.Theme.ASCII), w)
			idxCopy := i
			ph = append(ph, PaneHit{
				LineIdx: len(bl), X1: 0, X2: maxInt(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.EstateModalCursor = idxCopy
					_, cmd := mod.handleEstateModalKey("enter")
					return cmd
				},
			})
			bl = append(bl, line)
		}
		return bl, ph, rowLines
	}

	chromeH := len(lines) + 2 + 2*padV + 2
	paneH := minInt(maxInt(height-chromeH-4, 6), 19)
	bodyLines, paneHits, rowLines := buildBody(innerW)
	if len(bodyLines) > paneH && innerW >= 8 {
		bodyLines, paneHits, rowLines = buildBody(innerW - 1)
	}

	reqOff := m.paneOffset("estate_wills_body")
	if m.EstateModalCursor < len(rowLines) {
		rl := rowLines[m.EstateModalCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "estate_wills_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("estate_wills_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.EstateNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	tierTag := [4]string{"1x", "2x", "5x", "10%"}[clampInt(m.EstateAmountTierIdx, 0, 3)]
	applyBtn := pickLang(ru, "[Enter: Select]", "[Enter: Выбрать]")
	tierBtn := fmt.Sprintf("[Z: %s]", tierTag)
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	rightBtns := tierBtn + " " + applyBtn + " " + closeBtn
	footRelY := len(lines)
	footTxt := TruncateTail(pickLang(ru, "Up/Down Row · Left/Right Cycle · Tab Min", "Вверх/Вниз · Влево/Вправо · Tab Свернуть"), maxInt(innerW-ansi.StringWidth(rightBtns)-2, 12), m.Theme.ASCII)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(footTxt), m.Theme.Badge.Render(tierBtn)+" "+m.Theme.Positive.Render(applyBtn)+" "+m.Theme.Muted.Render(closeBtn), innerW))
	rw := ansi.StringWidth(rightBtns)
	zw := ansi.StringWidth(tierBtn)
	aw := ansi.StringWidth(applyBtn)
	cw := ansi.StringWidth(closeBtn)
	rightX := maxInt(innerW-rw, 0)
	hits = append(hits,
		hitSpec{
			relX: rightX, relY: footRelY, w: zw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleEstateModalKey("z"); return cmd },
		},
		hitSpec{
			relX: rightX + zw + 1, relY: footRelY, w: aw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleEstateModalKey("enter"); return cmd },
		},
		hitSpec{
			relX: rightX + zw + 1 + aw + 1, relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleEstateModalKey("esc"); return cmd },
		},
	)

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("estate_wills_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

func (m *Model) estateScaledAmount(base kernel.Amount) kernel.Amount {
	if base < 10_000 {
		base = 10_000
	}
	switch clampInt(m.EstateAmountTierIdx, 0, 3) {
	case 1:
		return base * 2
	case 2:
		return base * 5
	case 3:
		ten := m.cachedHUD().CashLocal / 10
		if ten > base {
			return ten
		}
		return base * 10
	default:
		return base
	}
}

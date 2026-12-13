package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/config"
	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

const autopilotModalRowCount = 10 // 0=enabled, 1=preset, 2..9=8 milestones

func configMilestonesToModern(cfg config.AutopilotMilestones) modern.MilestoneGuardrails {
	return modern.MilestoneGuardrails{
		MarriageOrProposal:      cfg.MarriageOrProposal,
		ChildBirthOrAdoption:    cfg.ChildBirthOrAdoption,
		UniversityGraduation:    cfg.UniversityGraduation,
		LayoffOrTermination:     cfg.LayoffOrTermination,
		ArrestIndictmentAudit:   cfg.ArrestIndictmentAudit,
		InternationalRelocation: cfg.InternationalRelocation,
		ChronicIllnessOrCrisis:  cfg.ChronicIllnessOrCrisis,
		DeathOrHeirSelection:    cfg.DeathOrHeirSelection,
	}
}

func modernMilestonesToConfig(m modern.MilestoneGuardrails) config.AutopilotMilestones {
	return config.AutopilotMilestones{
		MarriageOrProposal:      m.MarriageOrProposal,
		ChildBirthOrAdoption:    m.ChildBirthOrAdoption,
		UniversityGraduation:    m.UniversityGraduation,
		LayoffOrTermination:     m.LayoffOrTermination,
		ArrestIndictmentAudit:   m.ArrestIndictmentAudit,
		InternationalRelocation: m.InternationalRelocation,
		ChronicIllnessOrCrisis:  m.ChronicIllnessOrCrisis,
		DeathOrHeirSelection:    m.DeathOrHeirSelection,
	}
}

func (m *Model) autopilotModeLabel(mode string) string {
	switch mode {
	case modern.MilestoneModeAll:
		return m.tr("ui.autopilot.mode_all")
	case modern.MilestoneModeStandard:
		return m.tr("ui.autopilot.mode_standard")
	case modern.MilestoneModeMinimal:
		return m.tr("ui.autopilot.mode_minimal")
	case modern.MilestoneModeOff:
		return m.tr("ui.autopilot.mode_off")
	default:
		return m.tr("ui.autopilot.mode_custom")
	}
}

func (m *Model) activeActorExists() bool {
	return m.Engine != nil && m.Engine.State != nil && m.Engine.State.ActiveActorID != 0
}

// OpenAutopilotModal opens the Whole-Character Autopilot temperament & milestone modal.
func (m *Model) OpenAutopilotModal() {
	m.pauseForModal()
	if m.activeActorExists() {
		hud := m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID)
		if hud.AutopilotPreset != "" {
			m.AutopilotPreset = string(modern.NormalizeAutopilotPreset(hud.AutopilotPreset))
		}
		if hud.AutopilotMilestones != (modern.MilestoneGuardrails{}) || hud.AutopilotEnabled {
			m.AutopilotMilestones = modernMilestonesToConfig(hud.AutopilotMilestones)
			m.AutopilotMilestoneMode = modern.InferMilestoneMode(hud.AutopilotMilestones)
		}
	}
	m.ShowAutopilotModal = true
	m.AutopilotCursor = clampInt(m.AutopilotCursor, 0, autopilotModalRowCount-1)
	m.AutopilotNotice = ""
}

func (m *Model) applyAutopilotToActor(enabled *bool, preset string, ms config.AutopilotMilestones, resume bool) {
	if !m.activeActorExists() {
		return
	}
	actor := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	gms := configMilestonesToModern(ms)
	payload := sim.ToggleAutopilotPayload{
		Enabled:          enabled,
		Preset:           modern.NormalizeAutopilotPreset(preset),
		Milestones:       &gms,
		ResumeAfterPause: resume,
	}
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		return
	}
	if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: raw}); err != nil {
		m.AutopilotNotice = m.Engine.FormatCommandError(m.Lang, err)
	}
}

func (m *Model) currentAutopilotEnabledDisplay() bool {
	if m.activeActorExists() {
		return m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID).AutopilotEnabled
	}
	return m.AutopilotDefault
}

func (m *Model) toggleMilestoneRow(idx int) {
	switch idx {
	case 0:
		m.AutopilotMilestones.MarriageOrProposal = !m.AutopilotMilestones.MarriageOrProposal
	case 1:
		m.AutopilotMilestones.ChildBirthOrAdoption = !m.AutopilotMilestones.ChildBirthOrAdoption
	case 2:
		m.AutopilotMilestones.UniversityGraduation = !m.AutopilotMilestones.UniversityGraduation
	case 3:
		m.AutopilotMilestones.LayoffOrTermination = !m.AutopilotMilestones.LayoffOrTermination
	case 4:
		m.AutopilotMilestones.ArrestIndictmentAudit = !m.AutopilotMilestones.ArrestIndictmentAudit
	case 5:
		m.AutopilotMilestones.InternationalRelocation = !m.AutopilotMilestones.InternationalRelocation
	case 6:
		m.AutopilotMilestones.ChronicIllnessOrCrisis = !m.AutopilotMilestones.ChronicIllnessOrCrisis
	case 7:
		m.AutopilotMilestones.DeathOrHeirSelection = !m.AutopilotMilestones.DeathOrHeirSelection
	}
	m.AutopilotMilestoneMode = modern.InferMilestoneMode(configMilestonesToModern(m.AutopilotMilestones))
	m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
	m.SettingsDirty = true
	m.AutopilotNotice = ""
}

func (m *Model) applyAutopilotQuickMode(mode string) {
	m.AutopilotMilestones = config.AutopilotMilestonesForMode(mode)
	m.AutopilotMilestoneMode = modern.InferMilestoneMode(configMilestonesToModern(m.AutopilotMilestones))
	m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
	m.SettingsDirty = true
	m.AutopilotNotice = ""
}

func (m *Model) adjustAutopilotModalRow(row, delta int) {
	switch row {
	case 0:
		if m.ShowLaunchFork || !m.activeActorExists() {
			m.AutopilotDefault = !m.AutopilotDefault
			m.SettingsDirty = true
			return
		}
		next := !m.Engine.QueryHUD(m.Lang, m.ActiveTimelineID).AutopilotEnabled
		m.applyAutopilotToActor(&next, m.AutopilotPreset, m.AutopilotMilestones, next)
		m.AutopilotNotice = ""
	case 1:
		m.AutopilotPreset = cycleOptionIndex(config.AutopilotPresetOptions(), m.AutopilotPreset, delta)
		m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
		m.SettingsDirty = true
		m.AutopilotNotice = ""
	default:
		if row >= 2 && row <= 9 {
			m.toggleMilestoneRow(row - 2)
		}
	}
}

func (m *Model) handleAutopilotModalKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc":
		m.ShowAutopilotModal = false
		return m, m.maybeResumeAutoPlay()
	case "up":
		m.AutopilotCursor = (m.AutopilotCursor - 1 + autopilotModalRowCount) % autopilotModalRowCount
		return m, nil
	case "down":
		m.AutopilotCursor = (m.AutopilotCursor + 1) % autopilotModalRowCount
		return m, nil
	case "left":
		m.adjustAutopilotModalRow(m.AutopilotCursor, -1)
		return m, nil
	case "right", "space", "enter":
		m.adjustAutopilotModalRow(m.AutopilotCursor, +1)
		return m, nil
	case "1":
		m.applyAutopilotQuickMode(modern.MilestoneModeAll)
		return m, nil
	case "2":
		m.applyAutopilotQuickMode(modern.MilestoneModeStandard)
		return m, nil
	case "3":
		m.applyAutopilotQuickMode(modern.MilestoneModeMinimal)
		return m, nil
	case "4":
		m.applyAutopilotQuickMode(modern.MilestoneModeOff)
		return m, nil
	case "s":
		m.saveSettingsToDisk()
		m.AutopilotNotice = m.SettingsNotice
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) milestoneRowsData() []struct {
	label string
	on    bool
} {
	ms := m.AutopilotMilestones
	return []struct {
		label string
		on    bool
	}{
		{m.tr("ui.autopilot.ms.marriage"), ms.MarriageOrProposal},
		{m.tr("ui.autopilot.ms.child"), ms.ChildBirthOrAdoption},
		{m.tr("ui.autopilot.ms.graduation"), ms.UniversityGraduation},
		{m.tr("ui.autopilot.ms.layoff"), ms.LayoffOrTermination},
		{m.tr("ui.autopilot.ms.legal"), ms.ArrestIndictmentAudit},
		{m.tr("ui.autopilot.ms.relocation"), ms.InternationalRelocation},
		{m.tr("ui.autopilot.ms.crisis"), ms.ChronicIllnessOrCrisis},
		{m.tr("ui.autopilot.ms.death"), ms.DeathOrHeirSelection},
	}
}

// RenderAutopilotModal renders the [M] Autopilot Temperament & Milestone Guardrails modal fitting 80x24 through 120x36.
func (m *Model) RenderAutopilotModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 92

	boxW := minInt(width-4, 86)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 2
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	m.AutopilotCursor = clampInt(m.AutopilotCursor, 0, autopilotModalRowCount-1)
	preset := string(modern.NormalizeAutopilotPreset(m.AutopilotPreset))
	enabled := m.currentAutopilotEnabledDisplay()

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.autopilot.title")), m.Theme.Muted.Render(closeBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	closeW := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-closeW, 0), relY: 0, w: closeW,
		cb: func(mod *Model) tea.Cmd {
			mod.ShowAutopilotModal = false
			return nil
		},
	})

	labelColW := minInt(innerW*44/100, 32)
	valColW := maxInt(innerW-labelColW-2, 20)

	// Row 0: Enabled ON / OFF.
	onVal := pickLang(ru, "OFF", "ВЫКЛ")
	if enabled {
		onVal = pickLang(ru, "ON", "ВКЛ")
	}
	addOptRow := func(rowIdx int, lbl, val string) {
		relY := len(lines)
		prefix := "  "
		if rowIdx == m.AutopilotCursor {
			prefix = "> "
		}
		left := FitWidth(prefix+lbl, labelColW)
		right := FitWidth("< "+val+" >", valColW)
		if rowIdx == m.AutopilotCursor {
			lines = append(lines, m.Theme.Selected.Render(FitWidth(left+"  "+right, innerW)))
		} else {
			valStyle := m.Theme.Value
			if rowIdx == 0 && enabled {
				valStyle = m.Theme.Positive
			}
			lines = append(lines, m.Theme.Label.Render(left)+"  "+valStyle.Render(right))
		}
		idxCopy := rowIdx
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.AutopilotCursor = idxCopy
				mod.adjustAutopilotModalRow(idxCopy, +1)
				return nil
			},
		})
	}
	addOptRow(0, m.tr("ui.autopilot.enabled"), onVal)
	addOptRow(1, m.tr("ui.autopilot.preset"), m.tr("modern.autopilot.preset."+preset))

	descLine := m.tr("ui.autopilot.preset_desc." + preset)
	lines = append(lines, m.Theme.Muted.Render(FitWidth("  "+descLine, innerW)))

	if !compact {
		lines = append(lines, "")
	}
	modeTag := "[" + m.autopilotModeLabel(m.AutopilotMilestoneMode) + "]"
	lines = append(lines, joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.autopilot.milestones_header")), m.Theme.Badge.Render(modeTag), innerW))

	msRows := m.milestoneRowsData()
	for i, mr := range msRows {
		rowIdx := i + 2
		relY := len(lines)
		prefix := "  "
		if rowIdx == m.AutopilotCursor {
			prefix = "> "
		}
		box := "[ ]"
		if mr.on {
			if m.Theme.ASCII {
				box = "[x]"
			} else {
				box = "[✓]"
			}
		}
		txt := FitWidth(fmt.Sprintf("%s%s %s", prefix, box, mr.label), innerW)
		if rowIdx == m.AutopilotCursor {
			lines = append(lines, m.Theme.Selected.Render(txt))
		} else if mr.on {
			lines = append(lines, m.Theme.Positive.Render(txt))
		} else {
			lines = append(lines, m.Theme.Muted.Render(txt))
		}
		idxCopy := rowIdx
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.AutopilotCursor = idxCopy
				mod.adjustAutopilotModalRow(idxCopy, +1)
				return nil
			},
		})
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	if compact {
		if m.AutopilotNotice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(TruncateTail(m.AutopilotNotice, innerW, m.Theme.ASCII), innerW)))
		} else {
			lines = append(lines, m.Theme.Footer.Render(FitWidth(m.tr("ui.autopilot.footer_compact"), innerW)))
		}
	} else {
		if m.AutopilotNotice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(TruncateTail(m.AutopilotNotice, innerW, m.Theme.ASCII), innerW)))
		} else {
			saveBtn := m.tr("ui.settings.save_btn")
			btnRelY := len(lines)
			lines = append(lines, joinLeftRight(m.Theme.Positive.Render(saveBtn), m.Theme.Footer.Render(pickLang(ru, "[1-4] Quick Mode", "[1-4] Режим")), innerW))
			hits = append(hits, hitSpec{
				relX: 0, relY: btnRelY, w: ansi.StringWidth(saveBtn),
				cb: func(mod *Model) tea.Cmd {
					mod.saveSettingsToDisk()
					mod.AutopilotNotice = mod.SettingsNotice
					return nil
				},
			})
		}
		lines = append(lines, m.Theme.Footer.Render(FitWidth(m.tr("ui.autopilot.footer"), innerW)))
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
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

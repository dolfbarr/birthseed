package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/config"
	"worldline/internal/domain/modern"
	"worldline/internal/i18n"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

const settingsRowCount = 14

// OpenSettingsModal opens the persistent Settings modal ([F2]) from either the Launch Screen or active gameplay.
func (m *Model) OpenSettingsModal() {
	m.pauseForModal()
	m.ShowSettings = true
	m.SettingsCursor = clampInt(m.SettingsCursor, 0, settingsRowCount-1)
	m.SettingsNotice = ""
	if m.ConfigWarning != "" {
		m.SettingsNotice = m.ConfigWarning
	}
}

func (m *Model) buildConfigSnapshot() config.Config {
	cad := "3m"
	if m.Engine != nil && m.Engine.State != nil {
		cad = m.Engine.State.Clock.Cadence.String()
	}
	return config.Config{
		SchemaVersion:          config.CurrentSchemaVersion,
		Language:               m.Lang,
		DisplayCurrency:        sim.NormalizeDisplayCurrency(m.DisplayCurrency),
		MeasurementUnits:       i18n.NormalizeUnits(m.MeasurementUnits),
		ASCIIMode:              m.IconMode == IconASCII,
		NerdFonts:              m.IconMode == IconNerd,
		DefaultCadence:         cad,
		StorytellerPreset:      m.StorytellerPreset,
		DefaultBirthRegion:     sim.NormalizeBirthRegion(m.DefaultBirthRegion),
		ProMarketsMode:         m.ProMarketsMode,
		AutoInvestMode:         config.AutoInvestModeFromIndex(m.AutoInvestMode),
		LogFileMode:            m.LogFileMode,
		AutopilotDefault:       m.AutopilotDefault,
		AutopilotPreset:        m.AutopilotPreset,
		AutopilotMilestoneMode: m.AutopilotMilestoneMode,
		AutopilotMilestones:    m.AutopilotMilestones,
		PronounPolicy:          m.PronounPolicy,
	}.Normalized()
}

func (m *Model) applyConfigToSession(cfg config.Config) {
	cfg = cfg.Normalized()
	m.Lang = cfg.Language
	m.DisplayCurrency = cfg.DisplayCurrency
	m.MeasurementUnits = cfg.MeasurementUnits
	switch {
	case cfg.ASCIIMode:
		m.IconMode = IconASCII
	case cfg.NerdFonts:
		m.IconMode = IconNerd
	default:
		m.IconMode = IconUnicode
	}
	m.Icons = IconsFor(m.IconMode)
	m.Theme = NewTheme(m.IconMode == IconASCII, m.ForceColorUnicode)
	m.StorytellerPreset = cfg.StorytellerPreset
	m.DefaultBirthRegion = cfg.DefaultBirthRegion
	m.LaunchBirthRegion = cfg.DefaultBirthRegion
	m.ProMarketsMode = cfg.ProMarketsMode
	m.AutoInvestMode = cfg.AutoInvestIndex()
	m.LogFileMode = cfg.LogFileMode
	m.AutopilotDefault = cfg.AutopilotDefault
	m.AutopilotPreset = cfg.AutopilotPreset
	m.AutopilotMilestoneMode = cfg.AutopilotMilestoneMode
	m.AutopilotMilestones = cfg.AutopilotMilestones
	m.PronounPolicy = cfg.PronounPolicy

	if m.Engine != nil {
		m.Engine.SetDisplayCurrency(m.DisplayCurrency)
		m.Engine.SetMeasurementUnits(m.MeasurementUnits)
		if m.Engine.State != nil {
			m.Engine.State.StorytellerPreset = m.StorytellerPreset
		}
		if raw, err := sim.MarshalPayload(sim.SetCadencePayload{Cadence: cfg.DefaultCadence}); err == nil {
			_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw})
		}
		m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
		m.applyPronounPolicyToActor(m.PronounPolicy)
		if m.PendingCmd != nil {
			prev := m.Engine.Preview(m.Lang, *m.PendingCmd)
			m.ActivePreview = &prev
		}
	}
}

func cycleOptionIndex(list []string, cur string, delta int) string {
	if len(list) == 0 {
		return cur
	}
	idx := 0
	for i, v := range list {
		if v == cur {
			idx = i
			break
		}
	}
	next := (idx + delta + len(list)) % len(list)
	return list[next]
}

func (m *Model) cycleSettingRow(row, delta int) {
	cfg := m.buildConfigSnapshot()
	switch row {
	case 0: // Language
		cfg.Language = cycleOptionIndex([]string{"en", "ru"}, cfg.Language, delta)
	case 1: // Display Currency
		cfg.DisplayCurrency = cycleOptionIndex(config.DisplayCurrencies(), cfg.DisplayCurrency, delta)
	case 2: // Measurement Units
		cfg.MeasurementUnits = cycleOptionIndex(config.MeasurementUnitOptions(), cfg.MeasurementUnits, delta)
	case 3: // Icon & Border Style
		cur := "unicode"
		if cfg.ASCIIMode {
			cur = "ascii"
		} else if cfg.NerdFonts {
			cur = "nerd"
		}
		next := cycleOptionIndex([]string{"unicode", "ascii", "nerd"}, cur, delta)
		cfg.ASCIIMode = next == "ascii"
		cfg.NerdFonts = next == "nerd"
	case 4: // Default Cadence
		cfg.DefaultCadence = cycleOptionIndex(config.CadenceOptions(), cfg.DefaultCadence, delta)
	case 5: // Storyteller Pacing
		cfg.StorytellerPreset = cycleOptionIndex(config.StorytellerOptions(), cfg.StorytellerPreset, delta)
	case 6: // Default Birth Region
		cfg.DefaultBirthRegion = cycleOptionIndex(config.BirthRegionOptions(), cfg.DefaultBirthRegion, delta)
	case 7: // Markets Default View
		cfg.ProMarketsMode = !cfg.ProMarketsMode
	case 8: // Monthly Auto-Invest
		cfg.AutoInvestMode = cycleOptionIndex(config.AutoInvestOptions(), cfg.AutoInvestMode, delta)
	case 9: // Debug Run Log
		if cfg.LogFileMode == "off" {
			cfg.LogFileMode = "default"
		} else {
			cfg.LogFileMode = "off"
		}
	case 10: // Autopilot on Start
		cfg.AutopilotDefault = !cfg.AutopilotDefault
	case 11: // Autopilot Preset
		cfg.AutopilotPreset = cycleOptionIndex(config.AutopilotPresetOptions(), cfg.AutopilotPreset, delta)
	case 12: // Milestone Guardrails quick mode
		nextMode := cycleOptionIndex(config.AutopilotMilestoneModeOptions(), cfg.AutopilotMilestoneMode, delta)
		cfg.AutopilotMilestoneMode = nextMode
		cfg.AutopilotMilestones = config.AutopilotMilestonesForMode(nextMode)
	case 13: // Chronicle Pronouns policy
		cfg.PronounPolicy = cycleOptionIndex(config.PronounPolicyOptions(), cfg.PronounPolicy, delta)
	}
	m.applyConfigToSession(cfg)
	m.SettingsDirty = true
	m.SettingsNotice = ""
}

func (m *Model) saveSettingsToDisk() {
	ru := m.Lang == "ru"
	if strings.TrimSpace(m.ConfigPath) == "" {
		m.SettingsNotice = pickLang(ru,
			"Config saving disabled (--no-config); changes apply to this session only.",
			"Сохранение на диск отключено (--no-config); изменения действуют в этой сессии.")
		return
	}
	cfg := m.buildConfigSnapshot()
	if err := config.Save(m.ConfigPath, cfg); err != nil {
		m.SettingsNotice = pickLang(ru, "Failed to save config: ", "Ошибка сохранения: ") + err.Error()
		return
	}
	m.SettingsDirty = false
	m.ConfigWarning = ""
	m.SettingsNotice = pickLang(ru, "Saved to ", "Сохранено в ") + m.ConfigPath
}

func (m *Model) handleSettingsModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "f2":
		m.ShowSettings = false
		return m, m.maybeResumeAutoPlay()
	case "up":
		m.SettingsCursor = (m.SettingsCursor - 1 + settingsRowCount) % settingsRowCount
		return m, nil
	case "down":
		m.SettingsCursor = (m.SettingsCursor + 1) % settingsRowCount
		return m, nil
	case "left":
		m.cycleSettingRow(m.SettingsCursor, -1)
		return m, nil
	case "m":
		if m.SettingsCursor == 12 {
			m.OpenAutopilotModal()
		}
		return m, nil
	case "right", "enter", "space":
		if m.SettingsCursor == 12 && (key == "enter" || key == "space") {
			m.OpenAutopilotModal()
			return m, nil
		}
		m.cycleSettingRow(m.SettingsCursor, +1)
		return m, nil
	case "s":
		m.saveSettingsToDisk()
		return m, nil
	case "r":
		m.applyConfigToSession(config.Default())
		m.SettingsDirty = true
		m.SettingsNotice = pickLang(ru, "Defaults restored. Press [S] to save.", "Сброшено по умолчанию. Нажмите [S] для сохранения.")
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) settingsDisplayValues(cfg config.Config) [settingsRowCount]struct{ label, value string } {
	ru := m.Lang == "ru"
	langVal := "English (EN)"
	if cfg.Language == "ru" {
		langVal = "Русский (RU)"
	}

	ccyVal := pickLang(ru, "Local (native)", "Локальная (страны)")
	for _, info := range sim.AllDisplayCurrencies() {
		if info.Code == cfg.DisplayCurrency && info.Code != sim.DisplayCurrencyLocal {
			sym := strings.TrimSpace(info.Symbol)
			ccyVal = fmt.Sprintf("%s (%s)", info.Label, sym)
			break
		}
	}

	unitsVal := pickLang(ru, "Metric (m², km, kg, °C)", "Метрические (м², км, кг, °C)")
	if cfg.MeasurementUnits == i18n.UnitsImperial {
		unitsVal = pickLang(ru, "Imperial (sq ft, mi, lb, °F)", "Имперские (кв. фт, мили, фунты, °F)")
	}

	styleVal := IconModeLabel(m.IconMode, ru)
	cadVal := cfg.DefaultCadence
	if ru {
		switch cfg.DefaultCadence {
		case "1m":
			cadVal = "1м"
		case "3m":
			cadVal = "3м"
		case "12m":
			cadVal = "12м"
		}
	}

	paceVal := pickLang(ru, "Balanced", "Сбалансированный")
	switch cfg.StorytellerPreset {
	case "calm":
		paceVal = pickLang(ru, "Calm", "Спокойный")
	case "intense":
		paceVal = pickLang(ru, "Intense", "Насыщенный")
	}

	regionVal := m.tr("ui.launch.region." + sim.NormalizeBirthRegion(cfg.DefaultBirthRegion))
	mktVal := pickLang(ru, "Easy", "Простой")
	if cfg.ProMarketsMode {
		mktVal = pickLang(ru, "Pro Manual", "Профи (ручной)")
	}
	autoVal := pickLang(ru, "Off", "Выкл.")
	switch cfg.AutoInvestMode {
	case "bonds":
		autoVal = pickLang(ru, "Bonds", "Облигации")
	case "index":
		autoVal = pickLang(ru, "Index", "Индекс")
	case "tech":
		autoVal = pickLang(ru, "Tech", "Техно")
	}
	logVal := pickLang(ru, "Default", "По умолчанию")
	if cfg.LogFileMode == "off" {
		logVal = pickLang(ru, "Off", "Выкл.")
	} else if cfg.LogFileMode != "" && cfg.LogFileMode != "default" {
		logVal = cfg.LogFileMode
	}

	autoStartVal := pickLang(ru, "Off", "Выкл.")
	if cfg.AutopilotDefault {
		autoStartVal = pickLang(ru, "On", "Вкл.")
	}
	presetVal := m.tr("modern.autopilot.preset." + string(modern.NormalizeAutopilotPreset(cfg.AutopilotPreset)))
	msModeVal := m.autopilotModeLabel(cfg.AutopilotMilestoneMode) + pickLang(ru, " [Enter: Edit]", " [Enter: Настр.]")
	pronounVal := pickLang(ru, "Current Identity", "Текущая идент.")
	if cfg.PronounPolicy == "historical" {
		pronounVal = pickLang(ru, "Historical Per-Tick", "По эпохам")
	}

	return [settingsRowCount]struct{ label, value string }{
		{m.tr("ui.settings.language"), langVal},
		{m.tr("ui.settings.currency"), ccyVal},
		{m.tr("ui.settings.units"), unitsVal},
		{m.tr("ui.settings.style"), styleVal},
		{m.tr("ui.settings.cadence"), cadVal},
		{m.tr("ui.settings.pacing"), paceVal},
		{m.tr("ui.settings.region"), regionVal},
		{m.tr("ui.settings.markets"), mktVal},
		{m.tr("ui.settings.autoinvest"), autoVal},
		{m.tr("ui.settings.log"), logVal},
		{m.tr("ui.settings.autopilot_default"), autoStartVal},
		{m.tr("ui.settings.autopilot_preset"), presetVal},
		{m.tr("ui.settings.autopilot_milestones"), msModeVal},
		{m.tr("ui.settings.pronoun_policy"), pronounVal},
	}
}

// RenderSettingsModal renders the [F2] Settings & Config modal fitting 80x24 through 120x36 cleanly.
func (m *Model) RenderSettingsModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 92

	boxW := minInt(width-4, 86)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 2
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	cfg := m.buildConfigSnapshot()
	rows := m.settingsDisplayValues(cfg)
	m.SettingsCursor = clampInt(m.SettingsCursor, 0, settingsRowCount-1)

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	dirtyMark := ""
	if m.SettingsDirty {
		dirtyMark = pickLang(ru, " · unsaved", " · не сохранено")
	}
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.settings.title")+dirtyMark), m.Theme.Muted.Render(closeBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	closeW := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-closeW, 0), relY: 0, w: closeW,
		cb: func(mod *Model) tea.Cmd {
			mod.ShowSettings = false
			return nil
		},
	})

	startIdx, endIdx := 0, settingsRowCount
	if compact {
		const maxVisible = 9
		if m.SettingsCursor < m.SettingsScroll {
			m.SettingsScroll = m.SettingsCursor
		} else if m.SettingsCursor >= m.SettingsScroll+maxVisible {
			m.SettingsScroll = m.SettingsCursor - maxVisible + 1
		}
		m.SettingsScroll = clampInt(m.SettingsScroll, 0, settingsRowCount-maxVisible)
		startIdx = m.SettingsScroll
		endIdx = minInt(startIdx+maxVisible, settingsRowCount)
		scrollMark := ""
		if startIdx > 0 {
			scrollMark += "▲"
		}
		if endIdx < settingsRowCount {
			scrollMark += "▼"
		}
		if scrollMark != "" {
			lines[0] = joinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.settings.title")+dirtyMark+" "+scrollMark), m.Theme.Muted.Render(closeBtn), innerW)
		}
	}

	labelColW := minInt(innerW*42/100, 30)
	valColW := maxInt(innerW-labelColW-2, 20)
	for i := startIdx; i < endIdx; i++ {
		r := rows[i]
		relY := len(lines)
		prefix := "  "
		if i == m.SettingsCursor {
			prefix = "> "
		}
		left := FitWidth(prefix+r.label, labelColW)
		right := FitWidth("< "+r.value+" >", valColW)
		rowStr := FitWidth(left+"  "+right, innerW)
		if i == m.SettingsCursor {
			lines = append(lines, m.Theme.Selected.Render(rowStr))
		} else {
			lines = append(lines, m.Theme.Label.Render(left)+"  "+m.Theme.Value.Render(right))
		}
		idxCopy := i
		hits = append(hits, hitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.SettingsCursor = idxCopy
				if idxCopy == 12 {
					mod.OpenAutopilotModal()
					return nil
				}
				mod.cycleSettingRow(idxCopy, +1)
				return nil
			},
		})
	}

	// Live FX spot rate readout for active display currency.
	fxHint := ""
	if m.Engine != nil {
		fxHint = m.Engine.DisplayCurrencySpotHint(m.Lang, cfg.DisplayCurrency)
	}
	lines = append(lines,
		m.Theme.RuleLine(innerW),
		m.Theme.Badge.Render(FitWidth(pickLang(ru, "FX Rate: ", "Курс валюты: ")+fxHint, innerW)),
	)

	cfgLine := m.ConfigPath
	if cfgLine == "" {
		cfgLine = pickLang(ru, "Config: ephemeral (--no-config)", "Конфиг: временный (--no-config)")
	} else {
		cfgLine = pickLang(ru, "Config: ", "Файл: ") + cfgLine
	}
	if m.SettingsNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.SettingsNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(cfgLine, innerW)))
	}

	saveBtn := m.tr("ui.settings.save_btn")
	resetBtn := m.tr("ui.settings.reset_btn")
	btnRelY := len(lines)
	btnLeft := m.Theme.Positive.Render(saveBtn) + "  " + m.Theme.Warning.Render(resetBtn)
	lines = append(lines, joinLeftRight(btnLeft, m.Theme.Footer.Render(pickLang(ru, "[←/→] Change", "[←/→] Выбрать")), innerW))
	sw := ansi.StringWidth(saveBtn)
	rw := ansi.StringWidth(resetBtn)
	hits = append(hits,
		hitSpec{
			relX: 0, relY: btnRelY, w: sw,
			cb: func(mod *Model) tea.Cmd {
				mod.saveSettingsToDisk()
				return nil
			},
		},
		hitSpec{
			relX: sw + 2, relY: btnRelY, w: rw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleSettingsModalKey("r")
				return cmd
			},
		},
	)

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

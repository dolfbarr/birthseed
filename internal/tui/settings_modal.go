package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/config"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

const settingsRowCount = 25

// OpenSettingsModal opens the persistent Settings modal ([F2]) from either the Launch Screen or active gameplay.
func (m *Model) OpenSettingsModal() {
	m.pauseForModal()
	m.openModal("settings")
	m.SettingsCursor = kit.ClampInt(m.SettingsCursor, 0, settingsRowCount-1)
	m.SettingsNotice = ""
	if m.ConfigWarning != "" {
		m.SettingsNotice = m.ConfigWarning
	}
}

func (m *Model) buildConfigSnapshot() config.Config {
	cad := "3m"
	if st := m.stateSummary(); st.HasState {
		cad = st.Cadence.String()
	}
	// Preserve existing Desktop/non-TUI config fields (AudioEnabled, FontScale, Tutorial*, etc.) when saving from TUI.
	cfg := config.Default()
	if m.ConfigPath != "" {
		if existing, status, err := config.Load(m.ConfigPath); err == nil && status == config.LoadOK {
			cfg = existing
		}
	}
	cfg.SchemaVersion = config.CurrentSchemaVersion
	cfg.Language = m.Lang
	cfg.DisplayCurrency = sim.NormalizeDisplayCurrency(m.DisplayCurrency)
	cfg.DisplayPriceBasis = sim.NormalizeDisplayPriceBasis(m.DisplayPriceBasis)
	cfg.MeasurementUnits = i18n.NormalizeUnits(m.MeasurementUnits)
	cfg.ContentFilter = m.ContentFilter
	cfg.LeaveOutFrighteningScenes = m.LeaveOutFrightening
	cfg.PauseAndReflect = m.PauseAndReflect
	cfg.DefaultPlaySpeed = speedMultiplierForIdx(m.SpeedIdx)
	cfg.ASCIIMode = m.IconMode == IconASCII
	cfg.NerdFonts = m.IconMode == IconNerd
	cfg.DefaultCadence = cad
	cfg.StorytellerPreset = m.StorytellerPreset
	cfg.DefaultBirthRegion = normalizeTUIBirthRegion(m.DefaultBirthRegion)
	cfg.ProMarketsMode = m.ProMarketsMode
	cfg.AutoInvestMode = config.AutoInvestModeFromIndex(m.AutoInvestMode)
	cfg.AutoInvestBasis = m.AutoInvestBasis
	cfg.AutoInvestPct = m.AutoInvestPct
	cfg.AutoInvestReserveMonths = m.AutoInvestReserveMonths
	cfg.LogFileMode = m.LogFileMode
	cfg.AutopilotDefault = m.AutopilotDefault
	cfg.AutopilotPreset = m.AutopilotPreset
	cfg.AutopilotMilestoneMode = m.AutopilotMilestoneMode
	cfg.AutopilotMilestones = m.AutopilotMilestones
	cfg.PronounPolicy = m.PronounPolicy
	cfg.MemoirVoice = m.MemoirVoice
	cfg.DefaultIronman = m.LaunchIronman
	cfg.DefaultQuickStart = m.LaunchQuickStart
	cfg.PackDirs = m.PackDirs
	cfg.EnabledPackIDs = m.EnabledPackIDs
	cfg.ColorMode = string(m.ColorMode)
	cfg.ColorPolarity = string(m.ColorPolarity)
	cfg.MouseEnabled = m.MouseEnabled
	cfg.CharacterPresets = m.LaunchPresets
	return cfg.Normalized()
}

func (m *Model) applyConfigToSession(cfg config.Config) {
	cfg = cfg.Normalized()
	m.Lang = cfg.Language
	m.DisplayCurrency = cfg.DisplayCurrency
	m.DisplayPriceBasis = cfg.DisplayPriceBasis
	m.MeasurementUnits = cfg.MeasurementUnits
	m.ContentFilter = cfg.ContentFilter
	m.LeaveOutFrightening = cfg.LeaveOutFrighteningScenes
	m.PauseAndReflect = cfg.PauseAndReflect
	m.SpeedIdx = speedIdxForMultiplier(cfg.DefaultPlaySpeed)
	switch {
	case cfg.ASCIIMode:
		m.IconMode = IconASCII
	case cfg.NerdFonts:
		m.IconMode = IconNerd
	default:
		m.IconMode = IconUnicode
	}
	m.Icons = IconsFor(m.IconMode)
	m.ColorMode = kit.NormalizeColorMode(cfg.ColorMode)
	m.ColorPolarity = kit.NormalizeColorPolarity(cfg.ColorPolarity)
	m.MouseEnabled = cfg.MouseEnabled
	m.Theme = NewThemeWithOptions(ThemeOptions{
		ASCII:             m.IconMode == IconASCII,
		ForceColorUnicode: m.ForceColorUnicode,
		ColorMode:         m.ColorMode,
		Polarity:          m.ColorPolarity,
	})
	m.StorytellerPreset = cfg.StorytellerPreset
	m.DefaultBirthRegion = cfg.DefaultBirthRegion
	m.LaunchBirthRegion = cfg.DefaultBirthRegion
	m.ProMarketsMode = cfg.ProMarketsMode
	m.AutoInvestMode = cfg.AutoInvestIndex()
	m.AutoInvestBasis = cfg.AutoInvestBasis
	m.AutoInvestPct = cfg.AutoInvestPct
	m.AutoInvestReserveMonths = cfg.AutoInvestReserveMonths
	m.LogFileMode = cfg.LogFileMode
	m.AutopilotDefault = cfg.AutopilotDefault
	m.AutopilotPreset = cfg.AutopilotPreset
	m.AutopilotMilestoneMode = cfg.AutopilotMilestoneMode
	m.AutopilotMilestones = cfg.AutopilotMilestones
	m.PronounPolicy = cfg.PronounPolicy
	m.MemoirVoice = cfg.MemoirVoice
	m.LaunchIronman = cfg.DefaultIronman
	m.LaunchQuickStart = cfg.DefaultQuickStart
	if len(cfg.CharacterPresets) > 0 {
		m.LaunchPresets = cfg.CharacterPresets
	}

	if c := m.client(); c != nil {
		c.SetDisplayCurrency(m.DisplayCurrency)
		c.SetDisplayPriceBasis(m.DisplayPriceBasis)
		c.SetMeasurementUnits(m.MeasurementUnits)
		c.SetContentFilter(m.ContentFilter)
		c.SetLeaveOutFrightening(m.LeaveOutFrightening)
		c.SetPauseAndReflect(m.PauseAndReflect)
		c.SetStorytellerPreset(m.StorytellerPreset)
		if raw, err := sim.MarshalPayload(sim.SetCadencePayload{Cadence: cfg.DefaultCadence}); err == nil {
			_, _ = c.Apply(kernel.CommandEnvelope{Type: sim.CmdSetCadence, Payload: raw})
		}
		m.applyAutopilotToActor(nil, m.AutopilotPreset, m.AutopilotMilestones, false)
		m.applyPronounPolicyToActor(m.PronounPolicy)
		if m.PendingCmd != nil {
			prev := c.Preview(m.Lang, *m.PendingCmd)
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

func cycleIntOptionIndex(list []int, cur, delta int) int {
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

func (m *Model) savePrefs() {
	if strings.TrimSpace(m.ConfigPath) == "" {
		return
	}
	_ = config.Save(m.ConfigPath, m.buildConfigSnapshot())
}

func (m *Model) cycleSettingRow(row, delta int) tea.Cmd {
	cfg := m.buildConfigSnapshot()
	switch row {
	case 0: // Language (dynamic from loaded pack bundle)
		langs := []string{"en", "ru"}
		if c := m.client(); c != nil {
			if avail := c.AvailableLanguages(); len(avail) > 0 {
				langs = avail
			}
		}
		cfg.Language = cycleOptionIndex(langs, cfg.Language, delta)
	case 1: // Display Currency (dynamic from active WorldRuleset + built-ins)
		ccys := config.DisplayCurrencies()
		if c := m.client(); c != nil {
			if avail := c.AvailableDisplayCurrencies(); len(avail) > 0 {
				ccys = make([]string, 0, len(avail))
				for _, info := range avail {
					ccys = append(ccys, info.Code)
				}
			}
		}
		cfg.DisplayCurrency = cycleOptionIndex(ccys, cfg.DisplayCurrency, delta)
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
		cfg.DefaultBirthRegion = cycleOptionIndex(tuiBirthRegionOrder(), normalizeTUIBirthRegion(cfg.DefaultBirthRegion), delta)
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
	case 14: // Color & Contrast Palette Mode
		cfg.ColorMode = cycleOptionIndex(config.ColorModeOptions(), cfg.ColorMode, delta)
	case 15: // Terminal Polarity
		cfg.ColorPolarity = cycleOptionIndex(config.ColorPolarityOptions(), cfg.ColorPolarity, delta)
	case 16: // Mouse Capture
		cfg.MouseEnabled = !cfg.MouseEnabled
	case 17: // Auto-Invest Basis
		cfg.AutoInvestBasis = cycleOptionIndex(config.AutoInvestBasisOptions(), cfg.AutoInvestBasis, delta)
	case 18: // Auto-Invest Contribution Rate (%)
		cfg.AutoInvestPct = cycleIntOptionIndex(config.AutoInvestPctOptions(), cfg.AutoInvestPct, delta)
	case 19: // Auto-Invest Cash Reserve Floor (Months)
		cfg.AutoInvestReserveMonths = cycleIntOptionIndex(config.AutoInvestReserveMonthsOptions(), cfg.AutoInvestReserveMonths, delta)
	case 20: // Price Basis (Nominal vs Real 2026)
		cfg.DisplayPriceBasis = cycleOptionIndex(config.DisplayPriceBasisOptions(), cfg.DisplayPriceBasis, delta)
	case 21: // Default Play Speed (1x..16x)
		cfg.DefaultPlaySpeed = cycleIntOptionIndex(config.PlaySpeedOptions(), cfg.DefaultPlaySpeed, delta)
	case 22: // Content Filter (Standard / Classroom)
		cfg.ContentFilter = cycleOptionIndex(config.ContentFilterOptions(), cfg.ContentFilter, delta)
	case 23: // Leave Out Frightening Scenes
		cfg.LeaveOutFrighteningScenes = !cfg.LeaveOutFrighteningScenes
	case 24: // Pause & Reflect Milestone Prompts
		cfg.PauseAndReflect = !cfg.PauseAndReflect
	}
	m.applyConfigToSession(cfg)
	m.SettingsDirty = true
	m.SettingsNotice = ""
	if row == 16 {
		if m.MouseEnabled {
			return tea.EnableMouseCellMotion
		}
		return tea.DisableMouse
	}
	return nil
}

func (m *Model) saveSettingsToDisk() {
	ru := m.Lang == "ru"
	if strings.TrimSpace(m.ConfigPath) == "" {
		m.SettingsNotice = kit.PickLang(ru,
			"Config saving disabled (--no-config); changes apply to this session only.",
			"Сохранение на диск отключено (--no-config); изменения действуют в этой сессии.")

		return
	}
	cfg := m.buildConfigSnapshot()
	if err := config.Save(m.ConfigPath, cfg); err != nil {
		m.SettingsNotice = kit.PickLang(ru, "Failed to save config: ", "Ошибка сохранения: ") + m.formatFileIOError(err)
		return
	}
	m.SettingsDirty = false
	m.ConfigWarning = ""
	m.SettingsNotice = kit.PickLang(ru, "Saved to ", "Сохранено в ") + m.ConfigPath
}

func (m *Model) handleSettingsModalKey(key string) (tea.Model, tea.Cmd) {
	ru := m.Lang == "ru"
	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "f2":
		return m, m.closeModal("settings")
	case "up":
		m.SettingsCursor = (m.SettingsCursor - 1 + settingsRowCount) % settingsRowCount
		return m, nil
	case "down":
		m.SettingsCursor = (m.SettingsCursor + 1) % settingsRowCount
		return m, nil
	case "left":
		return m, m.cycleSettingRow(m.SettingsCursor, -1)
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
		return m, m.cycleSettingRow(m.SettingsCursor, +1)
	case "s":
		m.saveSettingsToDisk()
		return m, nil
	case "r":
		prevMouse := m.MouseEnabled
		m.applyConfigToSession(config.Default())
		m.SettingsDirty = true
		m.SettingsNotice = kit.PickLang(ru, "Defaults restored. Press [S] to save.", "Сброшено по умолчанию. Нажмите [S] для сохранения.")
		if prevMouse != m.MouseEnabled {
			if m.MouseEnabled {
				return m, tea.EnableMouseCellMotion
			}
			return m, tea.DisableMouse
		}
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

	ccyVal := kit.PickLang(ru, "Local (native)", "Локальная (страны)")
	for _, info := range sim.AllDisplayCurrencies() {
		if info.Code == cfg.DisplayCurrency && info.Code != sim.DisplayCurrencyLocal {
			sym := strings.TrimSpace(info.Symbol)
			ccyVal = fmt.Sprintf("%s (%s)", info.Label, sym)
			break
		}
	}

	unitsVal := kit.PickLang(ru, "Metric (m², km, kg, °C)", "Метрические (м², км, кг, °C)")
	if m.Theme.ASCII {
		unitsVal = kit.PickLang(ru, "Metric (m2, km, kg, C)", "Метрические (м2, км, кг, C)")
	}
	if cfg.MeasurementUnits == i18n.UnitsImperial {
		unitsVal = kit.PickLang(ru, "Imperial (sq ft, mi, lb, °F)", "Имперские (кв. фт, мили, фунты, °F)")
		if m.Theme.ASCII {
			unitsVal = kit.PickLang(ru, "Imperial (sq ft, mi, lb, F)", "Имперские (кв. фт, мили, фунты, F)")
		}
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

	paceVal := kit.PickLang(ru, "Balanced", "Сбалансированный")
	switch cfg.StorytellerPreset {
	case "calm":
		paceVal = kit.PickLang(ru, "Calm", "Спокойный")
	case "intense":
		paceVal = kit.PickLang(ru, "Intense", "Насыщенный")
	}

	regionVal := m.tr("ui.launch.region." + normalizeTUIBirthRegion(cfg.DefaultBirthRegion))
	mktVal := kit.PickLang(ru, "Easy", "Простой")
	if cfg.ProMarketsMode {
		mktVal = kit.PickLang(ru, "Pro Manual", "Профи (ручной)")
	}
	autoVal := kit.PickLang(ru, "Off", "Выкл.")
	switch cfg.AutoInvestMode {
	case "bonds":
		autoVal = kit.PickLang(ru, "Bonds", "Облигации")
	case "index":
		autoVal = kit.PickLang(ru, "Index", "Индекс")
	case "tech":
		autoVal = kit.PickLang(ru, "Tech", "Техно")
	case config.AutoInvestModeBalanced:
		autoVal = kit.PickLang(ru, "Balanced 50/50", "Баланс 50/50")
	}
	logVal := kit.PickLang(ru, "Default", "По умолчанию")
	if cfg.LogFileMode == "off" {
		logVal = kit.PickLang(ru, "Off", "Выкл.")
	} else if cfg.LogFileMode != "" && cfg.LogFileMode != "default" {
		logVal = cfg.LogFileMode
	}

	autoStartVal := kit.PickLang(ru, "Off", "Выкл.")
	if cfg.AutopilotDefault {
		autoStartVal = kit.PickLang(ru, "On", "Вкл.")
	}
	presetVal := m.tr("modern.autopilot.preset." + string(sim.NormalizeAutopilotPreset(cfg.AutopilotPreset)))
	msModeVal := m.autopilotModeLabel(cfg.AutopilotMilestoneMode) + kit.PickLang(ru, " [Enter: Edit]", " [Enter: Настр.]")
	pronounVal := kit.PickLang(ru, "Current Identity", "Текущая идент.")
	if cfg.PronounPolicy == "historical" {
		pronounVal = kit.PickLang(ru, "Historical Per-Tick", "По эпохам")
	}

	var colorModeVal string
	switch kit.NormalizeColorMode(cfg.ColorMode) {
	case kit.ColorModeOkabeIto:
		colorModeVal = kit.PickLang(ru, "Okabe-Ito (Colorblind)", "Окабе-Ито (дальтонизм)")
	case kit.ColorModeHighContrast:
		colorModeVal = kit.PickLang(ru, "High Contrast", "Высокий контраст")
	case kit.ColorModeDefault:
		colorModeVal = kit.PickLang(ru, "Default", "Стандартная")
	}

	var polarityVal string
	switch kit.NormalizeColorPolarity(cfg.ColorPolarity) {
	case kit.PolarityDark:
		polarityVal = kit.PickLang(ru, "Dark", "Тёмная")
	case kit.PolarityLight:
		polarityVal = kit.PickLang(ru, "Light", "Светлая")
	case kit.PolarityAuto:
		polarityVal = kit.PickLang(ru, "Auto", "Авто")
	}

	mouseVal := kit.PickLang(ru, "Off", "Выкл.")
	if cfg.MouseEnabled {
		mouseVal = kit.PickLang(ru, "On", "Вкл.")
	}

	basisVal := kit.PickLang(ru, "Net Income", "Чистый доход")
	if cfg.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		basisVal = kit.PickLang(ru, "Cash Surplus Sweep", "Остаток сверх резерва")
	}
	pctVal := fmt.Sprintf("%d%%", cfg.AutoInvestPct)
	resVal := sim.FormatHumanDuration(cfg.AutoInvestReserveMonths, m.Lang)
	basisPriceVal := m.tr("ui.settings.price_basis_nominal")
	switch cfg.DisplayPriceBasis {
	case sim.DisplayPriceBasisReal2026:
		basisPriceVal = m.tr("ui.settings.price_basis_real2026")
	case sim.DisplayPriceBasisPPP2026:
		basisPriceVal = m.tr("ui.price_basis.ppp_2026")
	}
	speedVal := fmt.Sprintf("%dx", cfg.DefaultPlaySpeed)
	filterVal := m.tr("ui.settings.filter_standard")
	if cfg.ContentFilter == "classroom" {
		filterVal = m.tr("ui.settings.filter_classroom")
	}
	frightVal := m.tr("ui.toggle.off")
	if cfg.LeaveOutFrighteningScenes {
		frightVal = m.tr("ui.toggle.on")
	}
	reflectVal := m.tr("ui.toggle.off")
	if cfg.PauseAndReflect {
		reflectVal = m.tr("ui.toggle.on")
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
		{m.tr("ui.settings.color_mode"), colorModeVal},
		{m.tr("ui.settings.color_polarity"), polarityVal},
		{m.tr("ui.settings.mouse_enabled"), mouseVal},
		{m.tr("ui.settings.autoinvest_basis"), basisVal},
		{m.tr("ui.settings.autoinvest_pct"), pctVal},
		{m.tr("ui.settings.autoinvest_reserve"), resVal},
		{m.tr("ui.settings.price_basis"), basisPriceVal},
		{m.tr("ui.settings.play_speed"), speedVal},
		{m.tr("ui.settings.content_filter"), filterVal},
		{m.tr("ui.settings.leave_out_frightening"), frightVal},
		{m.tr("ui.settings.pause_and_reflect"), reflectVal},
	}
}

// RenderSettingsModal renders the [F2] Settings & Config modal fitting 80x24 through 120x36 cleanly.
func (m *Model) RenderSettingsModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 86, 76)
	innerW := fm.InnerW

	cfg := m.buildConfigSnapshot()
	rows := m.settingsDisplayValues(cfg)
	m.SettingsCursor = kit.ClampInt(m.SettingsCursor, 0, settingsRowCount-1)

	var hits []modalHitSpec
	var lines []string
	dirtyMark := ""
	if m.SettingsDirty {
		dirtyMark = kit.PickLang(ru, " · unsaved", " · не сохранено")
	}
	m.appendModalCloseHeader(m.tr("ui.settings.title")+dirtyMark, func(mod *Model) tea.Cmd { return mod.closeModal("settings") }, innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	rowsH := kit.ClampInt(fm.MaxBodyH-7, 4, settingsRowCount)
	rowContentW := innerW
	if settingsRowCount > rowsH && innerW >= 6 {
		rowContentW = innerW - 1
	}
	labelColW := min(rowContentW*42/100, 30)
	valColW := max(rowContentW-labelColW-2, 20)

	rowLines := make([]string, settingsRowCount)
	rowHits := make([]PaneHit, settingsRowCount)
	for i := 0; i < settingsRowCount; i++ {
		r := rows[i]
		rowLines[i] = kit.RenderSettingRow(kit.SettingRowSpec{
			Label:    r.label,
			Value:    r.value,
			Selected: i == m.SettingsCursor,
			Kind:     kit.SettingCycle,
		}, labelColW, valColW, rowContentW, m.Theme)
		idxCopy := i
		rowHits[i] = PaneHit{
			LineIdx: i, X1: 0, X2: rowContentW - 1,
			Target: func(mod *Model) tea.Cmd {
				mod.SettingsCursor = idxCopy
				if idxCopy == 12 {
					mod.OpenAutopilotModal()
					return nil
				}
				return mod.cycleSettingRow(idxCopy, +1)
			},
		}
	}

	pane := m.renderModalScrollBodyRange("settings_rows", innerW, rowsH, m.SettingsCursor, m.SettingsCursor, m.SettingsCursor, rowLines, rowHits, &lines)
	m.SettingsScroll = m.paneOffset("settings_rows")

	// Live FX spot rate readout for active display currency.
	fxHint := ""
	if m.client() != nil {
		fxHint = m.client().DisplayCurrencySpotHint(m.Lang, cfg.DisplayCurrency)
	}
	lines = append(lines,
		m.Theme.RuleLine(innerW),
		m.Theme.Badge.Render(m.Theme.FitWidth(kit.PickLang(ru, "FX Rate: ", "Курс валюты: ")+fxHint, innerW)),
	)

	cfgLine := m.ConfigPath
	if cfgLine == "" {
		cfgLine = kit.PickLang(ru, "Config: ephemeral (--no-config)", "Конфиг: временный (--no-config)")
	} else {
		cfgLine = kit.PickLang(ru, "Config: ", "Файл: ") + cfgLine
	}
	lines = append(lines, m.Theme.Muted.Render(m.Theme.FitWidth(cfgLine, innerW)))
	if toast := m.noticeToast(m.SettingsNotice); !toast.IsEmpty() {
		lines = append(lines, kit.RenderToastBanner(toast, innerW, m.Theme))
	}

	m.renderModalActionRowWithRight(
		[]modalActionBtn{
			{label: m.tr("ui.settings.save_btn"), style: m.Theme.Positive, cb: func(mod *Model) tea.Cmd { mod.saveSettingsToDisk(); return nil }},
			{label: m.tr("ui.settings.reset_btn"), style: m.Theme.Warning, cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleSettingsModalKey("r"); return cmd }},
		},
		"  ",
		modalActionBtn{label: kit.PickLang(ru, "[←/→] Change", "[←/→] Выбрать"), style: m.Theme.Footer},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

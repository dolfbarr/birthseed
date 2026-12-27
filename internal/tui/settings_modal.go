package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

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
	m.SettingsCursor = clampInt(m.SettingsCursor, 0, settingsRowCount-1)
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
		m.SettingsNotice = pickLang(ru,
			"Config saving disabled (--no-config); changes apply to this session only.",
			"Сохранение на диск отключено (--no-config); изменения действуют в этой сессии.")
		return
	}
	cfg := m.buildConfigSnapshot()
	if err := config.Save(m.ConfigPath, cfg); err != nil {
		m.SettingsNotice = pickLang(ru, "Failed to save config: ", "Ошибка сохранения: ") + m.formatFileIOError(err)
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
		m.SettingsNotice = pickLang(ru, "Defaults restored. Press [S] to save.", "Сброшено по умолчанию. Нажмите [S] для сохранения.")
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

	ccyVal := pickLang(ru, "Local (native)", "Локальная (страны)")
	for _, info := range sim.AllDisplayCurrencies() {
		if info.Code == cfg.DisplayCurrency && info.Code != sim.DisplayCurrencyLocal {
			sym := strings.TrimSpace(info.Symbol)
			ccyVal = fmt.Sprintf("%s (%s)", info.Label, sym)
			break
		}
	}

	unitsVal := pickLang(ru, "Metric (m², km, kg, °C)", "Метрические (м², км, кг, °C)")
	if m.Theme.ASCII {
		unitsVal = pickLang(ru, "Metric (m2, km, kg, C)", "Метрические (м2, км, кг, C)")
	}
	if cfg.MeasurementUnits == i18n.UnitsImperial {
		unitsVal = pickLang(ru, "Imperial (sq ft, mi, lb, °F)", "Имперские (кв. фт, мили, фунты, °F)")
		if m.Theme.ASCII {
			unitsVal = pickLang(ru, "Imperial (sq ft, mi, lb, F)", "Имперские (кв. фт, мили, фунты, F)")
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

	paceVal := pickLang(ru, "Balanced", "Сбалансированный")
	switch cfg.StorytellerPreset {
	case "calm":
		paceVal = pickLang(ru, "Calm", "Спокойный")
	case "intense":
		paceVal = pickLang(ru, "Intense", "Насыщенный")
	}

	regionVal := m.tr("ui.launch.region." + normalizeTUIBirthRegion(cfg.DefaultBirthRegion))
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
	case config.AutoInvestModeBalanced:
		autoVal = pickLang(ru, "Balanced 50/50", "Баланс 50/50")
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
	presetVal := m.tr("modern.autopilot.preset." + string(sim.NormalizeAutopilotPreset(cfg.AutopilotPreset)))
	msModeVal := m.autopilotModeLabel(cfg.AutopilotMilestoneMode) + pickLang(ru, " [Enter: Edit]", " [Enter: Настр.]")
	pronounVal := pickLang(ru, "Current Identity", "Текущая идент.")
	if cfg.PronounPolicy == "historical" {
		pronounVal = pickLang(ru, "Historical Per-Tick", "По эпохам")
	}

	var colorModeVal string
	switch kit.NormalizeColorMode(cfg.ColorMode) {
	case kit.ColorModeOkabeIto:
		colorModeVal = pickLang(ru, "Okabe-Ito (Colorblind)", "Окабе-Ито (дальтонизм)")
	case kit.ColorModeHighContrast:
		colorModeVal = pickLang(ru, "High Contrast", "Высокий контраст")
	case kit.ColorModeDefault:
		colorModeVal = pickLang(ru, "Default", "Стандартная")
	}

	var polarityVal string
	switch kit.NormalizeColorPolarity(cfg.ColorPolarity) {
	case kit.PolarityDark:
		polarityVal = pickLang(ru, "Dark", "Тёмная")
	case kit.PolarityLight:
		polarityVal = pickLang(ru, "Light", "Светлая")
	case kit.PolarityAuto:
		polarityVal = pickLang(ru, "Auto", "Авто")
	}

	mouseVal := pickLang(ru, "Off", "Выкл.")
	if cfg.MouseEnabled {
		mouseVal = pickLang(ru, "On", "Вкл.")
	}

	basisVal := pickLang(ru, "Net Income", "Чистый доход")
	if cfg.AutoInvestBasis == config.AutoInvestBasisCashSurplus {
		basisVal = pickLang(ru, "Cash Surplus Sweep", "Остаток сверх резерва")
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
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(m.tr("ui.settings.title")+dirtyMark), m.Theme.Muted.Render(closeBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	closeW := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-closeW, 0), relY: 0, w: closeW,
		cb: func(mod *Model) tea.Cmd {
			return mod.closeModal("settings")
		},
	})

	rowsH := clampInt(fm.MaxBodyH-7, 4, settingsRowCount)
	rowContentW := innerW
	if settingsRowCount > rowsH && innerW >= 6 {
		rowContentW = innerW - 1
	}
	labelColW := minInt(rowContentW*42/100, 30)
	valColW := maxInt(rowContentW-labelColW-2, 20)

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

	rowsOff := m.ensureCursorVisible("settings_rows", m.SettingsCursor, m.SettingsCursor, m.SettingsCursor, rowsH)
	rowsRelY := len(lines)
	rowsRendered, relRowHits, rowsMaxOff, rowsActOff := RenderScrollablePane(ScrollablePane{
		ID:       "settings_rows",
		Width:    innerW,
		Height:   rowsH,
		Lines:    rowLines,
		Hits:     rowHits,
		Offset:   rowsOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("settings_rows", rowsActOff)
	m.SettingsScroll = rowsActOff
	lines = append(lines, strings.Split(rowsRendered, "\n")...)

	// Live FX spot rate readout for active display currency.
	fxHint := ""
	if m.client() != nil {
		fxHint = m.client().DisplayCurrencySpotHint(m.Lang, cfg.DisplayCurrency)
	}
	lines = append(lines,
		m.Theme.RuleLine(innerW),
		m.Theme.Badge.Render(m.Theme.FitWidth(pickLang(ru, "FX Rate: ", "Курс валюты: ")+fxHint, innerW)),
	)

	cfgLine := m.ConfigPath
	if cfgLine == "" {
		cfgLine = pickLang(ru, "Config: ephemeral (--no-config)", "Конфиг: временный (--no-config)")
	} else {
		cfgLine = pickLang(ru, "Config: ", "Файл: ") + cfgLine
	}
	lines = append(lines, m.Theme.Muted.Render(m.Theme.FitWidth(cfgLine, innerW)))
	if toast := m.noticeToast(m.SettingsNotice); !toast.IsEmpty() {
		lines = append(lines, kit.RenderToastBanner(toast, innerW, m.Theme))
	}

	saveBtn := m.tr("ui.settings.save_btn")
	resetBtn := m.tr("ui.settings.reset_btn")
	btnRelY := len(lines)
	btnLeft := m.Theme.Positive.Render(saveBtn) + "  " + m.Theme.Warning.Render(resetBtn)
	lines = append(lines, m.Theme.JoinLeftRight(btnLeft, m.Theme.Footer.Render(pickLang(ru, "[←/→] Change", "[←/→] Выбрать")), innerW))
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

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	m.registerPaneHits(startX, startY+rowsRelY, relRowHits)
	m.registerPaneRect("settings_rows", startX, startY+rowsRelY, minInt(startX+innerW-1, width-1), minInt(startY+rowsRelY+rowsH-1, height-1), rowsMaxOff)
	return m.Theme.ClampFrame(placed, width, height)
}

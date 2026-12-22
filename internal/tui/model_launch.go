package tui

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func (m *Model) selectLaunchBirthRegion(idx int) {
	order := sim.BirthRegionOrder()
	if len(order) == 0 {
		return
	}
	m.LaunchRegionCursor = clampInt(idx, 0, len(order)-1)
	m.LaunchBirthRegion = order[m.LaunchRegionCursor]
}

func (m *Model) cycleLaunchBirthRegion(delta int) {
	order := sim.BirthRegionOrder()
	if len(order) == 0 {
		return
	}
	next := (m.LaunchRegionCursor + delta) % len(order)
	if next < 0 {
		next += len(order)
	}
	m.LaunchRegionCursor = next
	m.LaunchBirthRegion = order[next]
}

func (m *Model) cycleLaunchQuickStart() {
	order := []string{sim.QuickStartNone, sim.QuickStartAge18, sim.QuickStartAge25, sim.QuickStartAge35, sim.QuickStartAge50}
	idx := 0
	for i, p := range order {
		if p == m.LaunchQuickStart {
			idx = (i + 1) % len(order)
			break
		}
	}
	m.LaunchQuickStart = order[idx]
}

func (m *Model) handleLaunchForkKey(key string) (tea.Model, tea.Cmd) {
	if m.resetQuitConfirm(key) {
		return m, nil
	}
	switch key {
	case "q":
		return m.handleQuitConfirm()
	case "f2":
		m.OpenSettingsModal()
		return m, nil
	case "l":
		m.ToggleLang()
	case "t":
		m.CycleColorPolarity()
	case "v":
		m.CycleIconMode()
	case "h":
		m.OpenHallOfFameModal()
		return m, nil
	case "c":
		if m.HasSavedTimelines() {
			return m, m.ResumeSavedTimeline("")
		}
		return m, nil
	case "b":
		if m.TimelineStore != nil {
			m.OpenTimelineManagerModal()
		}
		return m, nil
	case "p":
		m.OpenPackManagerModal()
		return m, nil
	case "x":
		return m, m.launchWeeklyChallenge()
	case "1":
		m.LaunchMode = sim.LaunchModeRandomBirth
		m.ClearToast()
		m.clearHits()
		return m, nil
	case "2":
		m.LaunchMode = sim.LaunchModeCustomBirth
		m.LaunchCityCursor = 0
		m.ClearToast()
		m.clearHits()
		return m, nil
	case "3":
		m.LaunchMode = sim.LaunchModeScenario
		m.LaunchScenarioCursor = 0
		m.ClearToast()
		m.clearHits()
		return m, nil
	case "i":
		m.LaunchIronman = !m.LaunchIronman
	case "e":
		m.cycleLaunchBirthEra()
	case "k":
		m.cycleLaunchQuickStart()
	case "w":
		m.LaunchEvolved2070 = !m.LaunchEvolved2070
	case "tab":
		switch m.LaunchMode {
		case sim.LaunchModeRandomBirth:
			m.LaunchMode = sim.LaunchModeCustomBirth
			m.LaunchCityCursor = 0
		case sim.LaunchModeCustomBirth:
			m.LaunchMode = sim.LaunchModeScenario
			m.LaunchScenarioCursor = 0
		default:
			m.LaunchMode = sim.LaunchModeRandomBirth
		}
		m.ClearToast()
		m.clearHits()
	case "shift+tab":
		switch m.LaunchMode {
		case sim.LaunchModeRandomBirth:
			m.LaunchMode = sim.LaunchModeScenario
			m.LaunchScenarioCursor = 0
		case sim.LaunchModeScenario:
			m.LaunchMode = sim.LaunchModeCustomBirth
			m.LaunchCityCursor = 0
		default:
			m.LaunchMode = sim.LaunchModeRandomBirth
		}
		m.ClearToast()
		m.clearHits()
	case "up", "left":
		if m.LaunchMode == sim.LaunchModeScenario {
			if m.LaunchScenarioCursor > 0 {
				m.LaunchScenarioCursor--
			}
		} else {
			m.cycleLaunchBirthRegion(-1)
		}
	case "down", "right", "g":
		if m.LaunchMode == sim.LaunchModeScenario && m.client() != nil {
			scs := m.client().QueryScenarios(m.Lang)
			if m.LaunchScenarioCursor+1 < len(scs) {
				m.LaunchScenarioCursor++
			}
		} else {
			m.cycleLaunchBirthRegion(1)
		}
	case "r":
		m.rerollLaunchSeed()
	case "enter":
		return m, m.launchCharacterFromFork()
	}
	return m, nil
}

func (m *Model) launchWeeklyChallenge() tea.Cmd {
	packHash := ""
	if c := m.client(); c != nil {
		packHash = c.StateSummary().PackSimHash
	}
	spec := sim.WeeklyChallengeForTime(time.Now().UTC(), packHash)
	opts := sim.LaunchOptionsForChallenge(spec)
	m.Seed = spec.Seed
	m.LaunchMode = opts.Mode
	m.LaunchBirthRegion = opts.BirthRegion
	m.LaunchIronman = opts.Ironman
	if opts.ScenarioID != "" && m.client() != nil {
		for idx, sc := range m.client().QueryScenarios(m.Lang) {
			if sc.ID == opts.ScenarioID {
				m.LaunchScenarioCursor = idx
				break
			}
		}
	}
	return m.launchCharacterFromFork()
}

// handleLaunchSandboxKey traps raw Unicode/Cyrillic runes on the Launch Screen when Sandbox Mode
// is selected so typing immediately filters all 186 countries / 1,116 cities in EN or RU.
func (m *Model) handleLaunchSandboxKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.LaunchChallengeInputActive {
		return m.handleLaunchChallengeInputKey(msg)
	}
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyF2:
		m.OpenSettingsModal()
		return m, nil
	case tea.KeyF3:
		m.cycleLaunchBirthEra()
		return m, nil
	case tea.KeyF4:
		m.cycleLaunchStudioMode()
		return m, nil
	case tea.KeyF5:
		m.LaunchChallengeInputActive = true
		m.ClearToast()
		return m, nil
	case tea.KeyF6:
		m.CycleLaunchCharacterPreset()
		return m, nil
	case tea.KeyF7:
		m.SaveLaunchCharacterPreset()
		return m, nil
	case tea.KeyF8:
		m.DeleteLaunchCharacterPreset()
		return m, nil
	case tea.KeyLeft:
		if m.LaunchStudioMode != "" {
			m.LaunchInnateAttrCursor = (m.LaunchInnateAttrCursor + 4) % 5
		}
		return m, nil
	case tea.KeyRight:
		if m.LaunchStudioMode != "" {
			m.LaunchInnateAttrCursor = (m.LaunchInnateAttrCursor + 1) % 5
		}
		return m, nil
	case tea.KeyPgUp, tea.KeyShiftUp:
		if m.LaunchStudioMode != "" {
			m.adjustLaunchInnateAttr(1)
		}
		return m, nil
	case tea.KeyPgDown, tea.KeyShiftDown:
		if m.LaunchStudioMode != "" {
			m.adjustLaunchInnateAttr(-1)
		}
		return m, nil
	case tea.KeyCtrlT:
		m.CycleColorPolarity()
		return m, nil
	case tea.KeyTab:
		m.LaunchMode = sim.LaunchModeScenario
		m.LaunchScenarioCursor = 0
		m.ClearToast()
		m.clearHits()
		return m, nil
	case tea.KeyShiftTab:
		m.LaunchMode = sim.LaunchModeRandomBirth
		m.ClearToast()
		m.clearHits()
		return m, nil
	case tea.KeyEsc:
		if m.LaunchSearchQuery != "" {
			m.LaunchSearchQuery = ""
			m.LaunchCityCursor = 0
			m.ClearToast()
			return m, nil
		}
		m.LaunchMode = sim.LaunchModeRandomBirth
		m.ClearToast()
		m.clearHits()
		return m, nil
	case tea.KeyUp, tea.KeyCtrlP:
		if m.LaunchCityCursor > 0 {
			m.LaunchCityCursor--
		}
		return m, nil
	case tea.KeyDown, tea.KeyCtrlN:
		matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		if m.LaunchCityCursor+1 < len(matches) {
			m.LaunchCityCursor++
		}
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.LaunchSearchQuery)
		if len(runes) > 0 {
			m.LaunchSearchQuery = string(runes[:len(runes)-1])
			m.LaunchCityCursor = 0
			m.ClearToast()
		}
		return m, nil
	case tea.KeySpace:
		m.LaunchSearchQuery += " "
		m.LaunchCityCursor = 0
		m.ClearToast()
		return m, nil
	case tea.KeyCtrlR:
		m.rerollLaunchSeed()
		return m, nil
	case tea.KeyCtrlL:
		m.ToggleLang()
		return m, nil
	case tea.KeyCtrlB:
		m.cycleLaunchFamilyClass()
		return m, nil
	case tea.KeyCtrlG:
		m.cycleLaunchGender()
		return m, nil
	case tea.KeyCtrlE:
		matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		m.cycleLaunchEthnicity(matches)
		return m, nil
	case tea.KeyCtrlY:
		m.cycleLaunchReligion()
		return m, nil
	case tea.KeyCtrlU:
		m.cycleLaunchReligiosity()
		return m, nil
	case tea.KeyCtrlO:
		m.cycleLaunchRomantic()
		return m, nil
	case tea.KeyCtrlK:
		m.cycleLaunchStartingCash()
		return m, nil
	case tea.KeyCtrlF:
		m.cycleLaunchFamilyStructure()
		return m, nil
	case tea.KeyCtrlD:
		m.cycleLaunchMultipleBirth()
		return m, nil
	case tea.KeyCtrlV:
		order := []string{"", sim.BankingTierFormalBank, sim.BankingTierMobileMoney, sim.BankingTierUnbanked}
		m.LaunchBankingTier = cycleOptionIndex(order, m.LaunchBankingTier, 1)
		return m, nil
	case tea.KeyCtrlJ:
		order := []string{"", "none", "autism", "adhd", "dyslexia", "low_vision", "blind", "hard_of_hearing", "deaf", "mobility_gmfcs2", "mobility_cp_spastic", "down_syndrome", "intellectual_t1"}
		m.LaunchDisability = cycleOptionIndex(order, m.LaunchDisability, 1)
		return m, nil
	case tea.KeyCtrlA:
		m.cycleLaunchBirthMonth()
		return m, nil
	case tea.KeyCtrlW:
		m.applyLaunchWildcardRoll()
		return m, nil
	case tea.KeyCtrlX:
		matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		m.rollLaunchCustomName(matches)
		return m, nil
	case tea.KeyEnter:
		return m, m.launchCharacterFromFork()
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
			m.LaunchSearchQuery += " "
			m.LaunchCityCursor = 0
			m.ClearToast()
			return m, nil
		}
		if len(msg.Runes) > 0 {
			m.LaunchSearchQuery += string(msg.Runes)
			m.LaunchCityCursor = 0
			m.ClearToast()
		}
		return m, nil
	default:
		return m, nil
	}
}

func nextEntropySeed(cur uint64) uint64 {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		v := binary.LittleEndian.Uint64(buf[:])
		if v != 0 && v != cur {
			return v
		}
	}
	// Deterministic splitmix64 fallback if crypto/rand ever returns cur or 0.
	z := cur + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	z = z ^ (z >> 31)
	if z == 0 || z == cur {
		return cur + 1
	}
	return z
}

func (m *Model) rerollLaunchSeed() {
	m.Seed = nextEntropySeed(m.Seed)
	c := m.client()
	if c == nil {
		return
	}
	cadence := m.stateSummary().Cadence
	if cadence == 0 {
		cadence = kernel.CadenceMonthly
	}
	if err := c.ResetWorld(m.Seed, cadence); err == nil {
		c.SetDisplayCurrency(m.DisplayCurrency)
		c.SetMeasurementUnits(m.MeasurementUnits)
		if m.RunLog != nil {
			c.SetRunLogger(m.RunLog)
			m.RunLog.Logf("REROLL", "new_seed=%d", m.Seed)
		}
		m.worldGen++
		m.syncUnderlyingEngine()
		m.initRootTimelineBranch()
	}
}

func (m *Model) cycleLaunchFamilyClass() {
	order := []string{
		"",
		sim.FamilyClassExtremePoverty,
		sim.FamilyClassWorkingClass,
		sim.FamilyClassMiddleClass,
		sim.FamilyClassAffluent,
		sim.FamilyClassUltraWealthy,
	}
	nextIdx := 0
	for i, k := range order {
		if k == m.LaunchFamilyClass {
			nextIdx = (i + 1) % len(order)
			break
		}
	}
	m.LaunchFamilyClass = order[nextIdx]
}

func (m *Model) cycleLaunchGender() {
	order := []string{
		"",
		sim.GenderWoman,
		sim.GenderMan,
		sim.GenderNonBinary,
	}
	nextIdx := 0
	for i, g := range order {
		if g == m.LaunchGender {
			nextIdx = (i + 1) % len(order)
			break
		}
	}
	m.LaunchGender = order[nextIdx]
}

type customBirthChipHit struct {
	x, relY, w int
	cb         func(*Model) tea.Cmd
}

var customBirthCashTiersUSD = []kernel.Amount{
	-1,
	0,
	100_000,
	1_000_000,
	25_000_000,
	500_000_000,
}

func (m *Model) customBirthSelectedCity(matches []sim.GlobalCityRow) (iso3, cityDefID string) {
	if len(matches) == 0 {
		return "USA", "modern:city:nyc"
	}
	ci := matches[clampInt(m.LaunchCityCursor, 0, len(matches)-1)]
	return ci.CountryISO3, ci.CityID
}

func (m *Model) cycleLaunchEthnicity(matches []sim.GlobalCityRow) {
	iso3, cityDefID := m.customBirthSelectedCity(matches)
	opts := sim.QueryCountryEthnicities(m.Lang, iso3, cityDefID)
	if len(opts) == 0 {
		m.LaunchEthnicity = ""
		return
	}
	if m.LaunchEthnicity == "" {
		m.LaunchEthnicity = opts[0].EthnicityID
		return
	}
	for i, o := range opts {
		if o.EthnicityID == m.LaunchEthnicity {
			if i+1 < len(opts) {
				m.LaunchEthnicity = opts[i+1].EthnicityID
			} else {
				m.LaunchEthnicity = ""
			}
			return
		}
	}
	m.LaunchEthnicity = opts[0].EthnicityID
}

func (m *Model) cycleLaunchReligion() {
	rels := sim.AllCanonicalReligions()
	order := make([]string, 0, len(rels)+2)
	order = append(order, "")
	for _, r := range rels {
		order = append(order, string(r))
	}
	order = append(order, string(sim.ReligionUnaffiliated))
	m.LaunchReligion = cycleOptionIndex(order, m.LaunchReligion, 1)
}

func (m *Model) launchReligiosityValue() string {
	order := []string{
		"",
		string(sim.ReligiositySecular),
		string(sim.ReligiosityCultural),
		string(sim.ReligiosityObservant),
		string(sim.ReligiosityDevout),
	}
	return order[clampInt(m.LaunchReligiosityIdx, 0, len(order)-1)]
}

func (m *Model) cycleLaunchReligiosity() {
	m.LaunchReligiosityIdx = (m.LaunchReligiosityIdx + 1) % 5
}

func (m *Model) cycleLaunchRomantic() {
	order := []string{
		"",
		sim.OrientHetero,
		sim.OrientHomo,
		sim.OrientBi,
		sim.OrientAro,
	}
	m.LaunchRomantic = cycleOptionIndex(order, m.LaunchRomantic, 1)
}

func (m *Model) cycleLaunchStartingCash() {
	m.LaunchStartingCashIdx = (m.LaunchStartingCashIdx + 1) % len(customBirthCashTiersUSD)
}

func (m *Model) cycleLaunchFamilyStructure() {
	order := []string{"", "two_parents", "single_parent", "orphan_kin", "orphan_foster"}
	m.LaunchFamilyStructure = cycleOptionIndex(order, m.LaunchFamilyStructure, 1)
}

func (m *Model) cycleLaunchMultipleBirth() {
	order := []string{"", "single", "mz_twin", "dz_twin", "triplet"}
	m.LaunchMultipleBirthMode = cycleOptionIndex(order, m.LaunchMultipleBirthMode, 1)
}

func (m *Model) cycleLaunchBirthMonth() {
	m.LaunchBirthMonth = (m.LaunchBirthMonth + 1) % 13
}

func (m *Model) cycleLaunchBirthEra() {
	eras := sim.BirthEraOptions()
	cur := sim.NormalizeBirthEra(m.LaunchBirthEra)
	// Cycle 2026 -> 2000 -> 1980 -> 1960 -> 2026 for intuitive recency-first browsing.
	m.LaunchBirthEra = cycleOptionIndex(eras, cur, -1)
}

func (m *Model) launchInnateAttrValues() [5]int {
	return [5]int{
		m.LaunchInnateIntellect,
		m.LaunchInnatePhysique,
		m.LaunchInnateCharisma,
		m.LaunchInnateWillpower,
		m.LaunchInnateLuck,
	}
}

func (m *Model) launchInnateAttrSum() int {
	vals := m.launchInnateAttrValues()
	return vals[0] + vals[1] + vals[2] + vals[3] + vals[4]
}

func (m *Model) setLaunchInnateAttrValues(vals [5]int) {
	m.LaunchInnateIntellect = vals[0]
	m.LaunchInnatePhysique = vals[1]
	m.LaunchInnateCharisma = vals[2]
	m.LaunchInnateWillpower = vals[3]
	m.LaunchInnateLuck = vals[4]
}

func (m *Model) ensureLaunchInnateDefaults() {
	vals := m.launchInnateAttrValues()
	changed := false
	for i := range vals {
		if vals[i] < 1 || vals[i] > 20 {
			vals[i] = 10
			changed = true
		}
	}
	if changed {
		m.setLaunchInnateAttrValues(vals)
	}
}

func (m *Model) cycleLaunchStudioMode() {
	order := []string{"", "custom", "sandbox"}
	m.LaunchStudioMode = cycleOptionIndex(order, m.LaunchStudioMode, 1)
	if m.LaunchStudioMode != "" {
		m.ensureLaunchInnateDefaults()
		if m.LaunchStudioMode == "custom" {
			vals := m.launchInnateAttrValues()
			sum := vals[0] + vals[1] + vals[2] + vals[3] + vals[4]
			for i := 4; sum > 55 && i >= 0; i-- {
				for sum > 55 && vals[i] > 1 {
					vals[i]--
					sum--
				}
			}
			m.setLaunchInnateAttrValues(vals)
		}
	}
}

func (m *Model) adjustLaunchInnateAttr(delta int) {
	if m.LaunchStudioMode == "" {
		return
	}
	m.ensureLaunchInnateDefaults()
	vals := m.launchInnateAttrValues()
	idx := clampInt(m.LaunchInnateAttrCursor, 0, 4)
	next := clampInt(vals[idx]+delta, 1, 20)
	if m.LaunchStudioMode == "custom" && next > vals[idx] {
		curSum := vals[0] + vals[1] + vals[2] + vals[3] + vals[4]
		if curSum+(next-vals[idx]) > 55 {
			return
		}
	}
	vals[idx] = next
	m.setLaunchInnateAttrValues(vals)
}

// ApplyLaunchChallengeCode validates and applies a manual BS25-... challenge seed code.
func (m *Model) ApplyLaunchChallengeCode(code string) error {
	ru := m.Lang == "ru"
	spec, err := sim.DecodeChallengeCode(strings.TrimSpace(code))
	if err != nil {
		m.SetToast(pickLang(ru, "Invalid BS25 challenge code", "Неверный код испытания BS25"), ToastWarning)
		return err
	}
	opts := sim.LaunchOptionsForChallenge(spec)
	m.Seed = spec.Seed
	m.LaunchChallengeCode = sim.EncodeChallengeCode(spec)
	m.LaunchChallengeInputActive = false
	m.LaunchMode = opts.Mode
	m.LaunchBirthRegion = opts.BirthRegion
	m.LaunchIronman = opts.Ironman
	if c := m.client(); c != nil {
		cadence := m.stateSummary().Cadence
		if cadence == 0 {
			cadence = kernel.CadenceMonthly
		}
		if rErr := c.ResetWorld(m.Seed, cadence); rErr == nil {
			c.SetDisplayCurrency(m.DisplayCurrency)
			c.SetMeasurementUnits(m.MeasurementUnits)
			m.worldGen++
			m.syncUnderlyingEngine()
			m.initRootTimelineBranch()
		}
		if opts.ScenarioID != "" {
			for idx, sc := range c.QueryScenarios(m.Lang) {
				if sc.ID == opts.ScenarioID {
					m.LaunchScenarioCursor = idx
					break
				}
			}
		}
	}
	m.SetToast(pickLang(ru,
		fmt.Sprintf("Challenge code applied: %s (Seed #%d)", m.LaunchChallengeCode, m.Seed),
		fmt.Sprintf("Код испытания применён: %s (Сид #%d)", m.LaunchChallengeCode, m.Seed)), ToastSuccess)
	return nil
}

func (m *Model) handleLaunchChallengeInputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.LaunchChallengeInputActive = false
		return m, nil
	case tea.KeyEnter:
		if strings.TrimSpace(m.LaunchChallengeCode) == "" {
			m.LaunchChallengeInputActive = false
			return m, nil
		}
		_ = m.ApplyLaunchChallengeCode(m.LaunchChallengeCode)
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.LaunchChallengeCode)
		if len(runes) > 0 {
			m.LaunchChallengeCode = string(runes[:len(runes)-1])
		}
		return m, nil
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		for _, r := range msg.Runes {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
				if len([]rune(m.LaunchChallengeCode)) < 256 {
					m.LaunchChallengeCode += strings.ToUpper(string(r))
				}
			}
		}
		return m, nil
	default:
		return m, nil
	}
}

// SaveLaunchCharacterPreset saves the active Launch Studio build to config.Config.CharacterPresets.
func (m *Model) SaveLaunchCharacterPreset() config.CharacterBuildPreset {
	ru := m.Lang == "ru"
	var iso3, cityID, cityName string
	if c := m.client(); c != nil {
		matches := c.QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		if len(matches) > 0 {
			ci := matches[clampInt(m.LaunchCityCursor, 0, len(matches)-1)]
			iso3 = ci.CountryISO3
			cityID = ci.CityID
			cityName = ci.CityName
		}
	}
	era := sim.NormalizeBirthEra(m.LaunchBirthEra)
	name := m.LaunchCustomGivenEN
	if ru && m.LaunchCustomGivenRU != "" {
		name = m.LaunchCustomGivenRU
	}
	if name == "" {
		if cityName != "" {
			name = fmt.Sprintf("%s (%s)", cityName, era)
		} else {
			name = fmt.Sprintf("Preset %s #%d", era, len(m.LaunchPresets)+1)
		}
	}
	id := fmt.Sprintf("tui-%d", time.Now().UTC().UnixNano())
	if m.LaunchPresetIdx >= 0 && m.LaunchPresetIdx < len(m.LaunchPresets) {
		// Create a distinct ID so saving multiple builds does not silently overwrite an unrelated preset.
		id = fmt.Sprintf("tui-%s-%d", strings.ToLower(iso3), len(m.LaunchPresets)+1)
	}
	preset := config.CharacterBuildPreset{
		ID:                  id,
		Name:                name,
		UpdatedAt:           time.Now().UTC().Unix(),
		Mode:                m.LaunchMode,
		CountryISO3:         iso3,
		CityDefID:           cityID,
		BirthEra:            era,
		BirthMonth:          m.LaunchBirthMonth,
		QuickStartPreset:    m.LaunchQuickStart,
		FamilyWealthClass:   m.LaunchFamilyClass,
		GenderIdentity:      m.LaunchGender,
		RomanticOrientation: m.LaunchRomantic,
		EthnicityOverride:   m.LaunchEthnicity,
		ReligionOverride:    m.LaunchReligion,
		ReligiosityOverride: m.launchReligiosityValue(),
		FamilyStructure:     m.LaunchFamilyStructure,
		MultipleBirthMode:   m.LaunchMultipleBirthMode,
		StudioMode:          m.LaunchStudioMode,
		CustomGivenEN:       m.LaunchCustomGivenEN,
		CustomGivenRU:       m.LaunchCustomGivenRU,
		CustomSurname1EN:    m.LaunchCustomSurname1EN,
		CustomSurname1RU:    m.LaunchCustomSurname1RU,
		InnateIntellect:     m.LaunchInnateIntellect,
		InnatePhysique:      m.LaunchInnatePhysique,
		InnateCharisma:      m.LaunchInnateCharisma,
		InnateWillpower:     m.LaunchInnateWillpower,
		InnateLuck:          m.LaunchInnateLuck,
		Ironman:             m.LaunchIronman,
	}
	cfg := m.buildConfigSnapshot()
	cfg.UpsertCharacterPreset(preset)
	m.LaunchPresets = cfg.CharacterPresets
	m.LaunchPresetIdx = 0
	if strings.TrimSpace(m.ConfigPath) != "" {
		_ = config.Save(m.ConfigPath, cfg)
	}
	m.SetToast(pickLang(ru,
		fmt.Sprintf("Saved character preset: %s", preset.Name),
		fmt.Sprintf("Сохранён пресет персонажа: %s", preset.Name)), ToastSuccess)
	return preset
}

// CycleLaunchCharacterPreset cycles through saved CharacterBuildPresets and applies the selected preset.
func (m *Model) CycleLaunchCharacterPreset() {
	ru := m.Lang == "ru"
	if len(m.LaunchPresets) == 0 {
		m.SetToast(pickLang(ru, "No saved presets yet — press [F7] to save", "Нет сохранённых пресетов — нажмите [F7]"), ToastInfo)
		return
	}
	m.LaunchPresetIdx = (m.LaunchPresetIdx + 1) % len(m.LaunchPresets)
	p := m.LaunchPresets[m.LaunchPresetIdx]
	m.applyLaunchCharacterPreset(p)
	m.SetToast(pickLang(ru,
		fmt.Sprintf("Loaded preset: %s (%d/%d)", p.Name, m.LaunchPresetIdx+1, len(m.LaunchPresets)),
		fmt.Sprintf("Загружен пресет: %s (%d/%d)", p.Name, m.LaunchPresetIdx+1, len(m.LaunchPresets))), ToastInfo)
}

func (m *Model) applyLaunchCharacterPreset(p config.CharacterBuildPreset) {
	if p.Mode != "" {
		m.LaunchMode = p.Mode
	}
	m.LaunchBirthEra = sim.NormalizeBirthEra(p.BirthEra)
	m.LaunchBirthMonth = p.BirthMonth
	m.LaunchQuickStart = p.QuickStartPreset
	m.LaunchFamilyClass = p.FamilyWealthClass
	m.LaunchGender = p.GenderIdentity
	m.LaunchRomantic = p.RomanticOrientation
	m.LaunchEthnicity = p.EthnicityOverride
	m.LaunchReligion = p.ReligionOverride
	relOrder := []string{"", string(sim.ReligiositySecular), string(sim.ReligiosityCultural), string(sim.ReligiosityObservant), string(sim.ReligiosityDevout)}
	m.LaunchReligiosityIdx = 0
	for i, rv := range relOrder {
		if rv == p.ReligiosityOverride {
			m.LaunchReligiosityIdx = i
			break
		}
	}
	m.LaunchFamilyStructure = p.FamilyStructure
	m.LaunchMultipleBirthMode = p.MultipleBirthMode
	m.LaunchStudioMode = p.StudioMode
	m.LaunchCustomGivenEN = p.CustomGivenEN
	m.LaunchCustomGivenRU = p.CustomGivenRU
	m.LaunchCustomSurname1EN = p.CustomSurname1EN
	m.LaunchCustomSurname1RU = p.CustomSurname1RU
	m.LaunchInnateIntellect = p.InnateIntellect
	m.LaunchInnatePhysique = p.InnatePhysique
	m.LaunchInnateCharisma = p.InnateCharisma
	m.LaunchInnateWillpower = p.InnateWillpower
	m.LaunchInnateLuck = p.InnateLuck
	m.LaunchIronman = p.Ironman
	if p.CityDefID != "" && m.client() != nil {
		m.LaunchSearchQuery = ""
		matches := m.client().QueryLaunchSandboxCities(m.Lang, "", 40)
		found := false
		for i, ci := range matches {
			if ci.CityID == p.CityDefID {
				m.LaunchCityCursor = i
				found = true
				break
			}
		}
		if !found && p.CountryISO3 != "" {
			m.LaunchSearchQuery = p.CountryISO3
			matches = m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
			for i, ci := range matches {
				if ci.CityID == p.CityDefID {
					m.LaunchCityCursor = i
					break
				}
			}
		}
	}
}

// DeleteLaunchCharacterPreset deletes the currently selected CharacterBuildPreset and persists config.yaml.
func (m *Model) DeleteLaunchCharacterPreset() bool {
	ru := m.Lang == "ru"
	if len(m.LaunchPresets) == 0 || m.LaunchPresetIdx < 0 || m.LaunchPresetIdx >= len(m.LaunchPresets) {
		m.SetToast(pickLang(ru, "Select a preset [F6] before deleting", "Выберите пресет [F6] перед удалением"), ToastWarning)
		return false
	}
	target := m.LaunchPresets[m.LaunchPresetIdx]
	cfg := m.buildConfigSnapshot()
	if !cfg.DeleteCharacterPreset(target.ID) {
		return false
	}
	m.LaunchPresets = cfg.CharacterPresets
	if len(m.LaunchPresets) == 0 {
		m.LaunchPresetIdx = -1
	} else if m.LaunchPresetIdx >= len(m.LaunchPresets) {
		m.LaunchPresetIdx = len(m.LaunchPresets) - 1
	}
	if strings.TrimSpace(m.ConfigPath) != "" {
		_ = config.Save(m.ConfigPath, cfg)
	}
	m.SetToast(pickLang(ru,
		fmt.Sprintf("Deleted preset: %s", target.Name),
		fmt.Sprintf("Удалён пресет: %s", target.Name)), ToastInfo)
	return true
}

func (m *Model) rollLaunchCustomName(matches []sim.GlobalCityRow) {
	if m.client() == nil {
		return
	}
	iso3, cityDefID := m.customBirthSelectedCity(matches)
	sex := sim.BioSexFemale
	if m.LaunchGender == sim.GenderMan {
		sex = sim.BioSexMale
	}
	m.LaunchStudioRollSeq++
	res := m.client().WireNamePool(wire.NamePoolRequestDTO{
		Lang:          m.Lang,
		ISO3:          iso3,
		CityDefID:     cityDefID,
		EthnicityID:   m.LaunchEthnicity,
		ReligionID:    m.LaunchReligion,
		BiologicalSex: sex,
		Seed:          m.Seed + m.LaunchStudioRollSeq*97 + 1,
	})
	m.LaunchCustomGivenEN = res.RolledGivenEN
	m.LaunchCustomGivenRU = res.RolledGivenRU
	m.LaunchCustomSurname1EN = res.RolledSurname1EN
	m.LaunchCustomSurname1RU = res.RolledSurname1RU
}

func (m *Model) applyLaunchWildcardRoll() {
	if m.client() == nil {
		return
	}
	m.LaunchStudioRollSeq++
	res := m.client().WireWildcardRoll(wire.WildcardRollRequestDTO{
		Lang: m.Lang,
		Seed: m.Seed + m.LaunchStudioRollSeq*131 + 7,
	})
	m.LaunchMode = sim.LaunchModeCustomBirth
	m.LaunchFamilyClass = res.Launch.FamilyWealthClass
	m.LaunchGender = res.Launch.GenderIdentity
	m.LaunchEthnicity = res.Launch.EthnicityOverride
	m.LaunchReligion = res.Launch.ReligionOverride
	m.LaunchRomantic = res.Launch.RomanticOrientation
	m.LaunchFamilyStructure = res.Launch.FamilyStructure
	m.LaunchMultipleBirthMode = res.Launch.MultipleBirthMode
	m.LaunchBirthMonth = res.Launch.BirthMonth
	m.LaunchCustomGivenEN = res.Launch.CustomGivenEN
	m.LaunchCustomGivenRU = res.Launch.CustomGivenRU
	m.LaunchCustomSurname1EN = res.Launch.CustomSurname1EN
	m.LaunchCustomSurname1RU = res.Launch.CustomSurname1RU
	if m.Lang == "ru" && res.PremiseRU != "" {
		m.StatusMsg = res.PremiseRU
	} else {
		m.StatusMsg = res.PremiseEN
	}
}

func (m *Model) customBirthOverrideLabels(matches []sim.GlobalCityRow, ru bool) (ethLbl, relLbl, obsLbl, oriLbl, cashLbl string) {
	autoTxt := pickLang(ru, "Auto", "Авто")
	ethLbl = pickLang(ru, "Origin: ", "Происх.: ") + autoTxt
	if m.LaunchEthnicity != "" {
		iso3, cityDefID := m.customBirthSelectedCity(matches)
		for _, o := range sim.QueryCountryEthnicities(m.Lang, iso3, cityDefID) {
			if o.EthnicityID == m.LaunchEthnicity {
				ethLbl = o.Label
				break
			}
		}
	}
	relLbl = pickLang(ru, "Faith: ", "Вера: ") + autoTxt
	if m.LaunchReligion != "" {
		relLbl = m.tr("modern.religion." + m.LaunchReligion)
	}
	obsLbl = pickLang(ru, "Lvl: ", "Степ.: ") + autoTxt
	if obs := m.launchReligiosityValue(); obs != "" {
		obsLbl = m.tr("modern.religiosity." + obs)
	}
	oriVal := autoTxt
	if m.LaunchRomantic != "" {
		oriVal = m.tr("modern.orient." + m.LaunchRomantic)
	}
	cashVal := autoTxt
	if idx := clampInt(m.LaunchStartingCashIdx, 0, len(customBirthCashTiersUSD)-1); idx > 0 {
		cashVal = m.formatMoney(customBirthCashTiersUSD[idx], kernel.ReserveCurrency)
	}
	oriLbl = pickLang(ru, "Orient: ", "Ориент.: ") + oriVal
	cashLbl = pickLang(ru, "Cash: ", "Капитал: ") + cashVal
	return ethLbl, relLbl, obsLbl, oriLbl, cashLbl
}

func (m *Model) buildCustomBirthHitRects(baseX, baseY, colW int) []customBirthChipHit {
	matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
	ethLbl, relLbl, obsLbl, oriLbl, cashLbl := m.customBirthOverrideLabels(matches, m.Lang == "ru")
	var out []customBirthChipHit
	appendRowHits := func(relY int, segs []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	},
	) {
		x := 0
		for i, seg := range segs {
			if i > 0 {
				x += 3
			}
			bw := ansi.StringWidth(seg.lbl)
			if x < colW {
				out = append(out, customBirthChipHit{
					x:    baseX + x,
					relY: relY,
					w:    minInt(bw, colW-x),
					cb:   seg.cb,
				})
			}
			x += bw
		}
	}
	appendRowHits(baseY, []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	}{
		{
			lbl: "[^E] " + ethLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = sim.LaunchModeCustomBirth
				ms := mod.client().QueryLaunchSandboxCities(mod.Lang, mod.LaunchSearchQuery, 40)
				mod.cycleLaunchEthnicity(ms)
				return nil
			},
		},
		{
			lbl: "[^Y] " + relLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = sim.LaunchModeCustomBirth
				mod.cycleLaunchReligion()
				return nil
			},
		},
		{
			lbl: "[^U] " + obsLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = sim.LaunchModeCustomBirth
				mod.cycleLaunchReligiosity()
				return nil
			},
		},
	})
	appendRowHits(baseY+1, []struct {
		lbl string
		cb  func(*Model) tea.Cmd
	}{
		{
			lbl: "[^O] " + oriLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = sim.LaunchModeCustomBirth
				mod.cycleLaunchRomantic()
				return nil
			},
		},
		{
			lbl: "[^K] " + cashLbl,
			cb: func(mod *Model) tea.Cmd {
				mod.LaunchMode = sim.LaunchModeCustomBirth
				mod.cycleLaunchStartingCash()
				return nil
			},
		},
	})
	return out
}

func (m *Model) launchCharacterFromFork() tea.Cmd {
	opts := sim.DefaultLaunchOptions()
	opts.Mode = m.LaunchMode
	opts.BirthRegion = sim.NormalizeBirthRegion(m.LaunchBirthRegion)
	opts.StorytellerPreset = m.StorytellerPreset
	opts.QuickStartPreset = m.LaunchQuickStart
	opts.BirthEra = sim.NormalizeBirthEra(m.LaunchBirthEra)
	opts.Ironman = m.LaunchIronman
	if m.LaunchMode == sim.LaunchModeScenario && m.client() != nil {
		scs := m.client().QueryScenarios(m.Lang)
		if len(scs) > 0 {
			idx := clampInt(m.LaunchScenarioCursor, 0, len(scs)-1)
			opts.ScenarioID = scs[idx].ID
			m.LaunchScenarioID = scs[idx].ID
		}
	}
	if m.LaunchEvolved2070 && m.client() != nil {
		if err := m.client().EvolveWorldToYear(2070); err != nil {
			m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
			return nil
		}
	}
	if m.LaunchMode == sim.LaunchModeCustomBirth {
		matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
		if len(matches) == 0 {
			m.StatusMsg = m.tr("ui.launch.search_empty")
			return nil
		}
		idx := clampInt(m.LaunchCityCursor, 0, len(matches)-1)
		ci := matches[idx]
		opts.CityDefID = ci.CityID
		opts.CountryISO3 = ci.CountryISO3
		opts.FamilyWealthClass = m.LaunchFamilyClass
		switch m.LaunchGender {
		case sim.GenderWoman:
			opts.BiologicalSex = sim.BioSexFemale
			opts.GenderIdentity = sim.GenderWoman
		case sim.GenderMan:
			opts.BiologicalSex = sim.BioSexMale
			opts.GenderIdentity = sim.GenderMan
		case sim.GenderNonBinary:
			opts.GenderIdentity = sim.GenderNonBinary
		}
		if m.LaunchEthnicity != "" {
			for _, eo := range sim.QueryCountryEthnicities(m.Lang, ci.CountryISO3, ci.CityID) {
				if eo.EthnicityID == m.LaunchEthnicity {
					opts.EthnicityOverride = m.LaunchEthnicity
					break
				}
			}
		}
		if m.LaunchReligion != "" {
			opts.ReligionOverride = m.LaunchReligion
		}
		if obs := m.launchReligiosityValue(); obs != "" {
			opts.ReligiosityOverride = obs
		}
		if m.LaunchRomantic != "" {
			opts.RomanticOrientation = m.LaunchRomantic
		}
		if cashIdx := clampInt(m.LaunchStartingCashIdx, 0, len(customBirthCashTiersUSD)-1); cashIdx > 0 {
			opts.StartingCashUSD = customBirthCashTiersUSD[cashIdx]
		}
		if m.LaunchBirthMonth >= 1 && m.LaunchBirthMonth <= 12 {
			opts.BirthMonth = m.LaunchBirthMonth
		}
		if m.LaunchFamilyStructure != "" {
			opts.FamilyStructure = m.LaunchFamilyStructure
		}
		if m.LaunchMultipleBirthMode != "" {
			opts.MultipleBirthMode = m.LaunchMultipleBirthMode
		}
		if m.LaunchBankingTier != "" {
			opts.BankingTierOverride = m.LaunchBankingTier
		}
		if m.LaunchDisability != "" {
			opts.DisabilityOverride = m.LaunchDisability
		}
		if m.LaunchCustomGivenEN != "" {
			opts.CustomGivenEN = m.LaunchCustomGivenEN
			opts.CustomGivenRU = m.LaunchCustomGivenRU
		}
		if m.LaunchCustomSurname1EN != "" {
			opts.CustomSurname1EN = m.LaunchCustomSurname1EN
			opts.CustomSurname1RU = m.LaunchCustomSurname1RU
		}
		if m.LaunchStudioMode != "" {
			m.ensureLaunchInnateDefaults()
			opts.StudioMode = m.LaunchStudioMode
			opts.InnateIntellect = m.LaunchInnateIntellect
			opts.InnatePhysique = m.LaunchInnatePhysique
			opts.InnateCharisma = m.LaunchInnateCharisma
			opts.InnateWillpower = m.LaunchInnateWillpower
			opts.InnateLuck = m.LaunchInnateLuck
		}
	}
	if _, err := m.client().SpawnCharacter(opts); err != nil {
		m.StatusMsg = m.client().FormatCommandError(m.Lang, err)
		return nil
	}
	m.ClearModals()
	m.LaunchSearchQuery = ""
	m.ActiveTab = TabDesk
	m.JournalScroll = 0
	m.DecisionQueue = nil
	m.SeenOppIDs = make(map[string]bool)
	m.StatusMsg = ""
	m.applyAutopilotDefaultsToActor()
	m.applyPronounPolicyToActor(m.PronounPolicy)
	m.initRootTimelineBranch()
	// Start live time progression automatically on new life!
	m.Playing = true
	return m.scheduleAutoTick()
}

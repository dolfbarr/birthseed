package tui

import (
	"fmt"
	"math"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

// RenderTooSmallGate renders the fullscreen guard whenever terminal dimensions are below 80x24.
func (m *Model) RenderTooSmallGate(width, height int) string {
	title := m.Theme.Critical.Render(m.tr("ui.too_small.title"))
	body := m.Theme.Value.Render(m.trParams("ui.too_small.body", map[string]kernel.ParamValue{
		"W": kernel.IntParam(int64(width)),
		"H": kernel.IntParam(int64(height)),
	}))
	boxW := minInt(maxInt(width-4, 24), 56)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, title+"\n\n"+body)
	return ClampFrame(lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box), width, height)
}

// RenderLaunchFork renders the Age-0 New Life Launch Screen with 7-region UN WPP 2024 random birth filter
// and a 186-country / 1,116-city searchable Sandbox birthplace picker with full mouse & keyboard support.
func (m *Model) RenderLaunchFork(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	sum := m.client().QuerySimLODSummary()
	wide := width >= 96 && height >= 26
	compactH := height <= 25
	padV, padX := 1, 2
	if compactH {
		padV, padX = 0, 1
	}
	boxW := minInt(width-4, 94)
	if wide {
		boxW = minInt(width-4, 112)
	}
	innerW := maxInt(boxW-2*padX, 40)

	trueMark := "( ) "
	customMark := "( ) "
	if m.LaunchMode == sim.LaunchModeRandomBirth {
		trueMark = "(●) "
		if m.Theme.ASCII {
			trueMark = "(*) "
		}
	} else {
		customMark = "(●) "
		if m.Theme.ASCII {
			customMark = "(*) "
		}
	}

	worldBadge := fmt.Sprintf("%d countries · %d cities", sum.TotalCountries, sum.TotalCities)
	if ru {
		worldBadge = fmt.Sprintf("%d стран · %d гор.", sum.TotalCountries, sum.TotalCities)
	}
	themeKey := "[T: " + colorPolarityLabel(m.ColorPolarity, ru) + "]"
	if m.LaunchMode == sim.LaunchModeCustomBirth {
		themeKey = "[Ctrl+T: " + colorPolarityLabel(m.ColorPolarity, ru) + "]"
		if !wide && innerW < 80 {
			themeKey = "[^T:" + colorPolarityLabel(m.ColorPolarity, ru) + "]"
		}
	}
	rightTop := m.Theme.Muted.Render(worldBadge) + "  " + m.Theme.Badge.Render(themeKey)
	lines := []string{
		m.Theme.JoinLeftRight(
			m.Theme.Brand.Render("BIRTHSEED")+"  "+m.Theme.PanelTitle.Render(m.tr("ui.launch.title")),
			rightTop,
			innerW,
		),
		m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s  ·  v%s  ·  %s #%d", m.tr("ui.launch.subtitle"), sim.SimVersion, m.tr("ui.tui.seed_word"), m.Seed), innerW)),
	}
	if !compactH {
		lines = append(lines, m.Theme.RuleLine(innerW))
	}

	mode1RelY := len(lines)
	scenMark := "( ) "
	if m.LaunchMode == sim.LaunchModeScenario {
		scenMark = "(●) "
		if m.Theme.ASCII {
			scenMark = "(*) "
		}
		trueMark = "( ) "
		customMark = "( ) "
	}
	tab1Label := "[1] " + trueMark + m.tr("ui.launch.mode_true")
	tab2Label := "[2] " + customMark + m.tr("ui.launch.mode_custom")
	tab3Label := "[3] " + scenMark + m.tr("ui.launch.tab_scenario")
	switch m.LaunchMode {
	case sim.LaunchModeRandomBirth:
		lines = append(lines,
			m.Theme.Selected.Render(FitWidth(tab1Label, innerW)),
			m.Theme.Muted.Render(FitWidth(tab2Label, innerW)),
			m.Theme.Muted.Render(FitWidth(tab3Label, innerW)),
		)
	case sim.LaunchModeCustomBirth:
		lines = append(lines,
			m.Theme.Muted.Render(FitWidth(tab1Label, innerW)),
			m.Theme.Selected.Render(FitWidth(tab2Label, innerW)),
			m.Theme.Muted.Render(FitWidth(tab3Label, innerW)),
		)
	default:
		lines = append(lines,
			m.Theme.Muted.Render(FitWidth(tab1Label, innerW)),
			m.Theme.Muted.Render(FitWidth(tab2Label, innerW)),
			m.Theme.Selected.Render(FitWidth(tab3Label, innerW)),
		)
	}
	mode2RelY := mode1RelY + 1
	mode3RelY := mode1RelY + 2

	type boxHit struct {
		x, relY, w int
	}
	type regionHitSpec struct {
		hit boxHit
		idx int
	}
	type cityHitSpec struct {
		hit boxHit
		idx int
	}
	type scenarioHitSpec struct {
		hit boxHit
		idx int
	}
	var regionHits []regionHitSpec
	var cityHits []cityHitSpec
	var scenarioHits []scenarioHitSpec
	var famHitX, famHitW, genHitX, genHitW, famRelY, genRelY int
	famRelY = -1
	genRelY = -1
	var customChipHits []customBirthChipHit

	regions := m.tuiBirthRegions()
	activeKey := normalizeTUIBirthRegion(m.LaunchBirthRegion)
	matches := m.client().QueryLaunchSandboxCities(m.Lang, m.LaunchSearchQuery, 40)
	m.LaunchCityCursor = clampInt(m.LaunchCityCursor, 0, maxInt(len(matches)-1, 0))

	buildRegionLines := func(colW int, active bool) ([]string, []regionHitSpec) {
		hdrStyle := m.Theme.PanelTitle
		if !active {
			hdrStyle = m.Theme.SectionHeader
		}
		out := []string{hdrStyle.Render(FitWidth(m.tr("ui.launch.region_label")+":", colW))}
		var rHits []regionHitSpec
		var selRegionTops []string
		var selRegionName string
		var selRegionCountries int
		for i, r := range regions {
			isSel := r.Key == activeKey
			if isSel {
				m.LaunchRegionCursor = i
			}
			prefix := "  "
			mark := "[ ] "
			if isSel {
				prefix = "> "
				mark = "[●] "
				if m.Theme.ASCII {
					mark = "[*] "
				}
			}
			name := m.tr("ui.launch.region." + r.Key)
			left := fmt.Sprintf("%s%s%s (%d)", prefix, mark, name, r.CountryCount)
			topN := 3
			if colW < 76 {
				topN = 2
			}
			if len(r.TopShares) < topN {
				topN = len(r.TopShares)
			}
			parts := make([]string, 0, topN)
			for j := 0; j < topN; j++ {
				parts = append(parts, fmt.Sprintf("%s %.0f%%", r.TopShares[j].ISO3, r.TopShares[j].SharePct))
			}
			right := ""
			if len(parts) > 0 && colW >= 44 {
				topPrefix := pickLang(ru, "Top: ", "Топ: ")
				if colW < 54 {
					topPrefix = ""
				}
				right = topPrefix + strings.Join(parts, ", ")
			}
			if isSel {
				selRegionName = name
				selRegionCountries = r.CountryCount
				for j := 0; j < len(r.TopShares) && j < 4; j++ {
					selRegionTops = append(selRegionTops, fmt.Sprintf("%s %.0f%%", r.TopShares[j].ISO3, r.TopShares[j].SharePct))
				}
			}
			row := FitWidth(m.Theme.JoinLeftRight(left, right, colW), colW)
			relY := len(out)
			switch {
			case active && isSel:
				out = append(out, m.Theme.Selected.Render(row))
			case active:
				out = append(out, m.Theme.Value.Render(row))
			case isSel:
				out = append(out, m.Theme.Badge.Render(row))
			default:
				out = append(out, m.Theme.Muted.Render(row))
			}
			rHits = append(rHits, regionHitSpec{hit: boxHit{x: 0, relY: relY, w: colW}, idx: i})
		}
		if wide && selRegionName != "" {
			railSt := m.Theme.ScrollRail
			titleSt := m.Theme.Muted
			if active {
				railSt = m.Theme.RailAccent
				titleSt = m.Theme.Badge
			}
			cardBody := []string{
				fmt.Sprintf("%d %s · %s",
					selRegionCountries,
					pickLang(ru, "countries weighted by UN WPP 2024 births", "стран по весу рождаемости ООН WPP 2024"),
					strings.Join(selRegionTops, ", ")),
			}
			out = append(out, "")
			out = append(out, RenderRailCard(selRegionName, cardBody, colW, railSt, titleSt, m.Theme.ASCII)...)
		}
		return out, rHits
	}

	buildSandboxLines := func(colW int, active bool, maxRows int) ([]string, []cityHitSpec, int, int, int, bool) {
		var out []string
		var cHits []cityHitSpec
		rightMeta := pickLang(ru,
			fmt.Sprintf("Quick-select · %d total", sum.TotalCities),
			fmt.Sprintf("Быстрый выбор · %d всего", sum.TotalCities))
		if strings.TrimSpace(m.LaunchSearchQuery) != "" {
			if len(matches) == 1 {
				rightMeta = pickLang(ru, "1 match", "Найдено: 1")
			} else {
				rightMeta = pickLang(ru,
					fmt.Sprintf("%d matches", len(matches)),
					fmt.Sprintf("Найдено: %d", len(matches)))
			}
		}
		hdrSt := m.Theme.PanelTitle
		if !active {
			hdrSt = m.Theme.SectionHeader
		}
		out = append(out, m.Theme.JoinLeftRight(
			hdrSt.Render(m.tr("ui.launch.city_label")+":"),
			m.Theme.Muted.Render(rightMeta),
			colW,
		))

		var inputLine string
		if m.LaunchSearchQuery == "" {
			inputLine = m.Theme.Badge.Render("> ") + m.Theme.Muted.Render(FitWidth(m.tr("ui.launch.search_placeholder"), colW-2))
		} else {
			inputLine = m.Theme.Badge.Render("> ") + m.Theme.CharName.Render(FitWidth(m.LaunchSearchQuery+"_", colW-2))
		}
		out = append(out, inputLine)

		famLabel := pickLang(ru, "Auto (Country Distribution)", "Авто (по стране)")
		if wide && m.LaunchFamilyClass == "" {
			famLabel = pickLang(ru, "Auto", "Авто")
		}
		if m.LaunchFamilyClass != "" {
			famLabel = m.tr("modern.background." + m.LaunchFamilyClass)
		}
		if wide && ansi.StringWidth(famLabel) > 20 {
			famLabel = TruncateTail(famLabel, 20, m.Theme.ASCII)
		}
		genderLabel := pickLang(ru, "Random", "Случайный")
		switch m.LaunchGender {
		case sim.GenderWoman:
			genderLabel = pickLang(ru, "Woman", "Женский")
		case sim.GenderMan:
			genderLabel = pickLang(ru, "Man", "Мужской")
		case sim.GenderNonBinary:
			genderLabel = pickLang(ru, "Non-Binary", "Небинарный")
		}
		famPlain := pickLang(ru, "[Ctrl+B] Family: ", "[Ctrl+B] Семья: ") + famLabel
		genPlain := pickLang(ru, "[Ctrl+G] Gender: ", "[Ctrl+G] Пол: ") + genderLabel
		famText := m.Theme.Label.Render(pickLang(ru, "[Ctrl+B] Family: ", "[Ctrl+B] Семья: ")) + m.Theme.Badge.Render(famLabel)
		genText := m.Theme.Label.Render(pickLang(ru, "[Ctrl+G] Gender: ", "[Ctrl+G] Пол: ")) + m.Theme.Badge.Render(genderLabel)
		famRel := len(out)
		genRel := famRel
		famWrapped := false
		if ansi.StringWidth(famPlain)+3+ansi.StringWidth(genPlain) <= colW {
			out = append(out, FitWidth(famText+" · "+genText, colW))
		} else {
			genRel = famRel + 1
			famWrapped = true
			out = append(out, FitWidth(famText, colW), FitWidth(genText, colW))
		}
		ethLbl, relLbl, obsLbl, oriLbl, cashLbl := m.customBirthOverrideLabels(matches, ru)
		chipsLine1 := fmt.Sprintf("[^E] %s · [^Y] %s · [^U] %s", ethLbl, relLbl, obsLbl)
		studioTag := ""
		if m.LaunchMultipleBirthMode != "" {
			studioTag += " · [^D] " + m.tr("ui.studio.mult."+m.LaunchMultipleBirthMode)
		}
		if m.LaunchBankingTier != "" {
			studioTag += " · [^V] " + m.tr("ui.banking_tier."+m.LaunchBankingTier)
		}
		if m.LaunchDisability != "" {
			studioTag += " · [^J] " + m.tr("modern.disability.preset."+m.LaunchDisability)
		}
		if m.LaunchFamilyStructure != "" {
			studioTag += " · [^F] " + m.tr("ui.studio.fam."+m.LaunchFamilyStructure)
		}
		if m.LaunchCustomGivenEN != "" {
			cname := m.LaunchCustomGivenEN
			if ru && m.LaunchCustomGivenRU != "" {
				cname = m.LaunchCustomGivenRU
			}
			studioTag += " · [^X] " + cname
		}
		chipsLine2 := fmt.Sprintf("[^O] %s · [^K] %s%s", oriLbl, cashLbl, studioTag)
		eraTxt := sim.NormalizeBirthEra(m.LaunchBirthEra)
		modeLbl := m.tr("ui.v2232.launch_auto")
		switch m.LaunchStudioMode {
		case "custom":
			modeLbl = fmt.Sprintf(m.tr("ui.v2232.launch_ptbuy"), m.launchInnateAttrSum())
		case "sandbox":
			modeLbl = m.tr("ui.v2232.launch_sandbox_attrs")
		}
		presetLbl := fmt.Sprintf(m.tr("ui.v2232.launch_presets_count"), len(m.LaunchPresets))
		if m.LaunchPresetIdx >= 0 && m.LaunchPresetIdx < len(m.LaunchPresets) {
			presetLbl = TruncateTail(m.LaunchPresets[m.LaunchPresetIdx].Name, 14, m.Theme.ASCII)
		}
		codeLbl := m.tr("ui.v2232.launch_code")
		if m.LaunchChallengeCode != "" {
			codeLbl = TruncateTail(m.LaunchChallengeCode, 12, m.Theme.ASCII)
		}
		studioLine := fmt.Sprintf("[F3] %s:%s · [F4] %s · [F5] %s · [F6/7/8] %s",
			m.tr("ui.v2232.launch_era"), eraTxt, modeLbl, codeLbl, presetLbl)
		chipBaseRel := len(out)
		out = append(out,
			m.Theme.Muted.Render(FitWidth(TruncateTail(chipsLine1, colW, m.Theme.ASCII), colW)),
			m.Theme.Muted.Render(FitWidth(TruncateTail(chipsLine2, colW, m.Theme.ASCII), colW)),
			m.Theme.Badge.Render(FitWidth(TruncateTail(studioLine, colW, m.Theme.ASCII), colW)),
		)
		if m.LaunchChallengeInputActive {
			codePrompt := fmt.Sprintf("%s %s_ [Enter/Esc]",
				m.tr("ui.v2232.launch_bs25_prompt"), m.LaunchChallengeCode)
			out = append(out, m.Theme.Selected.Render(FitWidth(TruncateTail(codePrompt, colW, m.Theme.ASCII), colW)))
		} else if m.LaunchStudioMode != "" {
			m.ensureLaunchInnateDefaults()
			vals := m.launchInnateAttrValues()
			names := [5]string{
				m.tr("ui.v2232.attr_int"),
				m.tr("ui.v2232.attr_phy"),
				m.tr("ui.v2232.attr_cha"),
				m.tr("ui.v2232.attr_wil"),
				m.tr("ui.v2232.attr_lck"),
			}
			var parts []string
			for i := 0; i < 5; i++ {
				seg := fmt.Sprintf("%s:%d", names[i], vals[i])
				if i == m.LaunchInnateAttrCursor {
					seg = "[" + seg + "]"
				}
				parts = append(parts, seg)
			}
			attrLine := strings.Join(parts, " ") + " [<-/-> PgUp/Dn]"
			out = append(out, m.Theme.Value.Render(FitWidth(TruncateTail(attrLine, colW, m.Theme.ASCII), colW)))
		}

		if wide && len(matches) > 0 && m.LaunchCityCursor < len(matches) {
			selCity := matches[m.LaunchCityCursor]
			wageTxt := m.formatMoney(selCity.MedianFormalWage, kernel.ResourceID(strings.ToLower(selCity.CurrencyCode)))
			tierTag := pickLang(ru, "World Tier", "Мировой уровень")
			if selCity.Promoted {
				tierTag = pickLang(ru, "Core Tier", "Базовый уровень")
			}
			railSt := m.Theme.ScrollRail
			titleSt := m.Theme.Muted
			if active {
				railSt = m.Theme.RailAccent
				titleSt = m.Theme.Badge
			}
			cardTitle := fmt.Sprintf("%s, %s (%s)", selCity.CityName, selCity.CountryName, selCity.CountryISO3)
			cardBody := []string{
				fmt.Sprintf("%s: %s%s · %s · %s",
					pickLang(ru, "Median", "Медиана"), wageTxt, pickLang(ru, "/mo", "/мес."),
					costOfLivingWord(selCity.COLMult, ru), tierTag),
			}
			out = append(out, RenderRailCard(cardTitle, cardBody, colW, railSt, titleSt, m.Theme.ASCII)...)
		}

		if len(matches) == 0 {
			out = append(out, m.Theme.Muted.Render(FitWidth("  "+m.tr("ui.launch.search_empty"), colW)))
		} else {
			start := 0
			if m.LaunchCityCursor >= maxRows {
				start = m.LaunchCityCursor - maxRows + 1
			}
			end := minInt(start+maxRows, len(matches))
			perMo := pickLang(ru, "/mo", "/мес.")
			for i := start; i < end; i++ {
				ci := matches[i]
				prefix := "  "
				if i == m.LaunchCityCursor {
					prefix = "> "
				}
				tag := pickLang(ru, "[World]", "[Мир]")
				if ci.Promoted {
					tag = pickLang(ru, "[Core]", "[База]")
				}
				left := fmt.Sprintf("%s%s, %s (%s)", prefix, ci.CityName, ci.CountryName, ci.CountryISO3)
				wageTxt := m.formatMoney(ci.MedianFormalWage, kernel.ResourceID(strings.ToLower(ci.CurrencyCode)))
				right := fmt.Sprintf("%s%s · %s %s",
					wageTxt, perMo,
					costOfLivingWord(ci.COLMult, ru), tag)
				if colW < 76 {
					right = fmt.Sprintf("%s%s %s", wageTxt, perMo, tag)
				}
				row := FitWidth(m.Theme.JoinLeftRight(left, right, colW), colW)
				relY := len(out)
				switch {
				case active && i == m.LaunchCityCursor:
					out = append(out, m.Theme.Selected.Render(row))
				case active && ci.Promoted:
					out = append(out, m.Theme.Positive.Render(row))
				case active:
					out = append(out, m.Theme.Value.Render(row))
				case i == m.LaunchCityCursor:
					out = append(out, m.Theme.Badge.Render(row))
				default:
					out = append(out, m.Theme.Muted.Render(row))
				}
				cHits = append(cHits, cityHitSpec{hit: boxHit{x: 0, relY: relY, w: colW}, idx: i})
			}
		}
		return out, cHits, famRel, genRel, chipBaseRel, famWrapped
	}

	var hintText string
	if m.LaunchMode == sim.LaunchModeRandomBirth {
		hintText = m.tr("ui.launch.hint_random")
	} else {
		hintText = m.tr("ui.launch.hint_sandbox")
	}

	if wide {
		lines = append(lines, m.Theme.RuleLine(innerW))
		leftW := innerW * 43 / 100
		gutter := 2
		rightW := innerW - leftW - gutter
		maxCityRows := clampInt(height-23, 4, 7)
		if m.LaunchChallengeInputActive || m.LaunchStudioMode != "" {
			maxCityRows = clampInt(height-24, 3, 6)
		}
		leftCol, lHits := buildRegionLines(leftW, m.LaunchMode == sim.LaunchModeRandomBirth)
		var rightCol []string
		var rHits []cityHitSpec
		var rScenHits []scenarioHitSpec
		var rFamRel, rGenRel, rChipRel int
		var rWrapped bool
		if m.LaunchMode == sim.LaunchModeScenario && m.client() != nil {
			scs := m.client().QueryScenarios(m.Lang)
			rightCol = append(rightCol, m.Theme.Badge.Render(ClampLine(m.tr("ui.launch.tab_scenario"), rightW)))
			for i, sc := range scs {
				cur := "  "
				st := m.Theme.Value
				if i == clampInt(m.LaunchScenarioCursor, 0, maxInt(len(scs)-1, 0)) {
					cur = "> "
					st = m.Theme.Selected
				}
				relY := len(rightCol)
				rightCol = append(rightCol, st.Render(ClampLine(fmt.Sprintf("%s%s [%s · %s]", cur, sc.Title, sc.Difficulty, sc.CountryISO3), rightW)))
				rScenHits = append(rScenHits, scenarioHitSpec{hit: boxHit{x: 0, relY: relY, w: rightW}, idx: i})
				if i == clampInt(m.LaunchScenarioCursor, 0, maxInt(len(scs)-1, 0)) {
					rightCol = append(rightCol, m.Theme.Muted.Render(ClampLine("   "+sc.Summary, rightW)))
				}
			}
		} else {
			rightCol, rHits, rFamRel, rGenRel, rChipRel, rWrapped = buildSandboxLines(rightW, m.LaunchMode == sim.LaunchModeCustomBirth, maxCityRows)
		}
		splitStartY := len(lines)
		splitStr := kit.RenderSplitPane(leftCol, rightCol, kit.SplitMetrics{
			Stacked: false,
			LeftW:   leftW,
			RightW:  rightW,
			Gutter:  gutter,
		}, m.Theme)
		lines = append(lines, strings.Split(splitStr, "\n")...)
		for _, rh := range lHits {
			regionHits = append(regionHits, regionHitSpec{
				hit: boxHit{x: 0, relY: splitStartY + rh.hit.relY, w: leftW},
				idx: rh.idx,
			})
		}
		for _, ch := range rHits {
			cityHits = append(cityHits, cityHitSpec{
				hit: boxHit{x: leftW + gutter, relY: splitStartY + ch.hit.relY, w: rightW},
				idx: ch.idx,
			})
		}
		for _, sh := range rScenHits {
			scenarioHits = append(scenarioHits, scenarioHitSpec{
				hit: boxHit{x: leftW + gutter, relY: splitStartY + sh.hit.relY, w: rightW},
				idx: sh.idx,
			})
		}
		famRelY = splitStartY + rFamRel
		genRelY = splitStartY + rGenRel
		famHitX = leftW + gutter
		if rWrapped {
			famHitW = rightW
			genHitX = leftW + gutter
			genHitW = rightW
		} else {
			famHitW = rightW / 2
			genHitX = leftW + gutter + famHitW
			genHitW = rightW - famHitW
		}
		customChipHits = append(customChipHits, m.buildCustomBirthHitRects(leftW+gutter, splitStartY+rChipRel, rightW)...)
	} else {
		if !compactH {
			lines = append(lines, "")
		}
		baseY := len(lines)
		if m.LaunchMode == sim.LaunchModeRandomBirth {
			regLines, rHits := buildRegionLines(innerW, true)
			lines = append(lines, regLines...)
			for _, rh := range rHits {
				regionHits = append(regionHits, regionHitSpec{
					hit: boxHit{x: 0, relY: baseY + rh.hit.relY, w: innerW},
					idx: rh.idx,
				})
			}
		} else if m.LaunchMode == sim.LaunchModeScenario && m.client() != nil {
			scs := m.client().QueryScenarios(m.Lang)
			lines = append(lines, m.Theme.Badge.Render(ClampLine(m.tr("ui.launch.tab_scenario"), innerW)))
			for i, sc := range scs {
				cur := "  "
				st := m.Theme.Value
				if i == clampInt(m.LaunchScenarioCursor, 0, maxInt(len(scs)-1, 0)) {
					cur = "> "
					st = m.Theme.Selected
				}
				relY := len(lines)
				lines = append(lines, st.Render(ClampLine(fmt.Sprintf("%s%s [%s · %s]", cur, sc.Title, sc.Difficulty, sc.CountryISO3), innerW)))
				scenarioHits = append(scenarioHits, scenarioHitSpec{
					hit: boxHit{x: 0, relY: relY, w: innerW},
					idx: i,
				})
				if i == clampInt(m.LaunchScenarioCursor, 0, maxInt(len(scs)-1, 0)) {
					lines = append(lines, m.Theme.Muted.Render(ClampLine("   "+sc.Summary, innerW)))
				}
			}
		} else {
			extra := 1
			if m.LaunchChallengeInputActive || m.LaunchStudioMode != "" {
				extra = 2
			}
			maxRows := clampInt(height-18-extra, 2, 9)
			sbLines, cHits, cFamRel, cGenRel, cChipRel, cWrapped := buildSandboxLines(innerW, true, maxRows)
			lines = append(lines, sbLines...)
			for _, ch := range cHits {
				cityHits = append(cityHits, cityHitSpec{
					hit: boxHit{x: 0, relY: baseY + ch.hit.relY, w: innerW},
					idx: ch.idx,
				})
			}
			famRelY = baseY + cFamRel
			genRelY = baseY + cGenRel
			famHitX = 0
			if cWrapped {
				famHitW = innerW
				genHitX = 0
				genHitW = innerW
			} else {
				famHitW = innerW / 2
				genHitX = famHitW
				genHitW = innerW - famHitW
			}
			customChipHits = append(customChipHits, m.buildCustomBirthHitRects(0, baseY+cChipRel, innerW)...)
		}
	}

	qsAge := 0
	switch m.LaunchQuickStart {
	case sim.QuickStartAge18:
		qsAge = 18
	case sim.QuickStartAge25:
		qsAge = 25
	case sim.QuickStartAge35:
		qsAge = 35
	case sim.QuickStartAge50:
		qsAge = 50
	}
	startBtn := pickLang(ru, fmt.Sprintf("[> Begin Life (Age %d)]", qsAge), fmt.Sprintf("[> Начать жизнь (%d лет)]", qsAge))
	if m.LaunchIronman {
		startBtn += " [" + m.tr("ui.ironman.badge_short") + "]"
	}
	rerollBtn := pickLang(ru, "[R: Seed]", "[R: Новый сид]")
	iconsBtn := fmt.Sprintf("[V: %s: %s]", pickLang(ru, "Icons", "Иконки"), IconModeLabel(m.IconMode, ru))
	langBtn := "[L: " + strings.ToUpper(m.Lang) + "]"
	settingsBtn := m.tr("ui.settings.nav_btn")
	if innerW < 84 {
		rerollBtn = pickLang(ru, "[R: Seed]", "[R: Сид]")
		iconsBtn = fmt.Sprintf("[V: %s]", IconModeLabel(m.IconMode, ru))
		settingsBtn = m.tr("ui.settings.nav_btn_compact")
	}
	if !compactH {
		lines = append(lines, m.Theme.RuleLine(innerW))
	}
	btnRelY := len(lines)
	btnSep := "  "
	if innerW < 78 {
		btnSep = " "
	}
	type launchBtnSpec struct {
		label  string
		style  lipgloss.Style
		action func(*Model) tea.Cmd
	}
	type launchBtnHit struct {
		x1, x2 int
		action func(*Model) tea.Cmd
	}
	var btnSpecs []launchBtnSpec
	if m.HasSavedTimelines() {
		btnSpecs = append(btnSpecs,
			launchBtnSpec{
				label: m.tr("ui.launch.continue_btn"),
				style: m.Theme.Positive,
				action: func(mod *Model) tea.Cmd {
					return mod.ResumeSavedTimeline("")
				},
			},
			launchBtnSpec{
				label: m.tr("ui.launch.branches_btn"),
				style: m.Theme.Badge,
				action: func(mod *Model) tea.Cmd {
					mod.OpenTimelineManagerModal()
					return nil
				},
			},
		)
	}
	btnSpecs = append(btnSpecs,
		launchBtnSpec{
			label: startBtn,
			style: m.Theme.Positive,
			action: func(mod *Model) tea.Cmd {
				return mod.launchCharacterFromFork()
			},
		},
		launchBtnSpec{
			label: rerollBtn,
			style: m.Theme.Badge,
			action: func(mod *Model) tea.Cmd {
				mod.rerollLaunchSeed()
				return nil
			},
		},
		launchBtnSpec{
			label: iconsBtn,
			style: m.Theme.Badge,
			action: func(mod *Model) tea.Cmd {
				mod.CycleIconMode()
				return nil
			},
		},
		launchBtnSpec{
			label: langBtn,
			style: m.Theme.Badge,
			action: func(mod *Model) tea.Cmd {
				mod.ToggleLang()
				return nil
			},
		},
		launchBtnSpec{
			label: settingsBtn,
			style: m.Theme.Muted,
			action: func(mod *Model) tea.Cmd {
				mod.OpenSettingsModal()
				return nil
			},
		},
		launchBtnSpec{
			label: m.tr("ui.launch.weekly_btn"),
			style: m.Theme.Badge,
			action: func(mod *Model) tea.Cmd {
				return mod.launchWeeklyChallenge()
			},
		},
	)
	var btnParts []string
	var btnHits []launchBtnHit
	gap := ansi.StringWidth(btnSep)
	bx := 0
	for i, b := range btnSpecs {
		if i > 0 {
			bx += gap
		}
		bw := ansi.StringWidth(b.label)
		btnParts = append(btnParts, b.style.Render(b.label))
		if bx < innerW && bw > 0 {
			btnHits = append(btnHits, launchBtnHit{
				x1:     bx,
				x2:     minInt(bx+bw-1, innerW-1),
				action: b.action,
			})
		}
		bx += bw
	}
	btnLine := strings.Join(btnParts, btnSep)
	lines = append(lines,
		FitWidth(btnLine, innerW),
		m.Theme.Footer.Render(FitWidth(hintText, innerW)),
	)
	if !compactH {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.launch.disclaimer"), innerW)))
	}
	if toast := m.effectiveToast(); !toast.IsEmpty() {
		lines = append(lines, ClampLine(kit.RenderToastBanner(toast, innerW, m.Theme), innerW))
	} else if m.StatusMsg != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	themeBtnW := ansi.StringWidth(themeKey)
	m.addHit(startX+maxInt(innerW-themeBtnW, 0), startY, startX+innerW-1, startY, func(mod *Model) tea.Cmd {
		mod.CycleColorPolarity()
		return nil
	})
	m.addHit(startX, startY+mode1RelY, startX+innerW-1, startY+mode1RelY, func(mod *Model) tea.Cmd {
		mod.LaunchMode = sim.LaunchModeRandomBirth
		mod.StatusMsg = ""
		return nil
	})
	m.addHit(startX, startY+mode2RelY, startX+innerW-1, startY+mode2RelY, func(mod *Model) tea.Cmd {
		mod.LaunchMode = sim.LaunchModeCustomBirth
		mod.LaunchCityCursor = 0
		mod.StatusMsg = ""
		return nil
	})
	m.addHit(startX, startY+mode3RelY, startX+innerW-1, startY+mode3RelY, func(mod *Model) tea.Cmd {
		mod.LaunchMode = sim.LaunchModeScenario
		mod.LaunchScenarioCursor = 0
		mod.StatusMsg = ""
		return nil
	})
	for _, rh := range regionHits {
		idx := rh.idx
		y := startY + rh.hit.relY
		x1 := startX + rh.hit.x
		x2 := minInt(x1+rh.hit.w-1, width-1)
		m.addHit(x1, y, x2, y, func(mod *Model) tea.Cmd {
			mod.LaunchMode = sim.LaunchModeRandomBirth
			mod.selectLaunchBirthRegion(idx)
			return nil
		})
	}
	for _, ch := range cityHits {
		idx := ch.idx
		y := startY + ch.hit.relY
		x1 := startX + ch.hit.x
		x2 := minInt(x1+ch.hit.w-1, width-1)
		m.addHit(x1, y, x2, y, func(mod *Model) tea.Cmd {
			mod.LaunchMode = sim.LaunchModeCustomBirth
			mod.LaunchCityCursor = idx
			return nil
		})
	}
	for _, sh := range scenarioHits {
		idx := sh.idx
		y := startY + sh.hit.relY
		x1 := startX + sh.hit.x
		x2 := minInt(x1+sh.hit.w-1, width-1)
		m.addHit(x1, y, x2, y, func(mod *Model) tea.Cmd {
			mod.LaunchMode = sim.LaunchModeScenario
			mod.LaunchScenarioCursor = idx
			return nil
		})
	}
	if famRelY >= 0 {
		y := startY + famRelY
		gy := startY + genRelY
		m.addHit(startX+famHitX, y, minInt(startX+famHitX+maxInt(famHitW-1, 0), width-1), y, func(mod *Model) tea.Cmd {
			mod.LaunchMode = sim.LaunchModeCustomBirth
			mod.cycleLaunchFamilyClass()
			return nil
		})
		m.addHit(startX+genHitX, gy, minInt(startX+genHitX+maxInt(genHitW-1, 0), width-1), gy, func(mod *Model) tea.Cmd {
			mod.LaunchMode = sim.LaunchModeCustomBirth
			mod.cycleLaunchGender()
			return nil
		})
	}
	for _, ch := range customChipHits {
		cy := startY + ch.relY
		cx1 := startX + ch.x
		cx2 := minInt(cx1+maxInt(ch.w-1, 0), width-1)
		if cy < height {
			m.addHit(cx1, cy, cx2, cy, ch.cb)
		}
	}
	for _, bh := range btnHits {
		m.addHit(startX+bh.x1, startY+btnRelY, minInt(startX+bh.x2, width-1), startY+btnRelY, bh.action)
	}

	return ClampFrame(placed, width, height)
}

// RenderOpportunityModal renders the multi-choice Opportunity decision dialog with full details and 3 clickable options.
func (m *Model) RenderOpportunityModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	desk := m.cachedDesk(4)
	var opp *sim.OpportunityRow
	for i := range desk.Opportunities {
		if desk.Opportunities[i].ID == m.ActiveOppID {
			opp = &desk.Opportunities[i]
			break
		}
	}
	if opp == nil {
		m.ActiveOppID = ""
		return m.RenderFrame()
	}

	hud := m.cachedHUD()
	fm := kit.ComputeModalFrame(width, height, 82, 78)
	innerW := fm.InnerW

	badgeTxt := opp.KindLabel
	if opp.CategoryLabel != "" && opp.TierLabel != "" {
		badgeTxt = opp.CategoryLabel + " · " + opp.TierLabel
	}
	minBtn := m.tr("ui.dock.minimize_btn")
	hdrLine := m.Theme.JoinLeftRight(
		m.Theme.PanelTitle.Render(m.tr("ui.opp_modal.title"))+" "+m.Theme.Muted.Render("["+badgeTxt+"]"),
		m.Theme.Badge.Render(minBtn),
		innerW,
	)

	m.OppChoiceCursor = clampInt(m.OppChoiceCursor, 0, maxInt(len(opp.Choices)-1, 0))
	oppCopy := *opp
	buildBody := func(w int) ([]string, []PaneHit, int, int) {
		b := []string{
			m.Theme.CharName.Render(FitWidth(opp.Title, w)),
		}
		for _, dl := range WrapText(opp.Detail, w) {
			b = append(b, m.Theme.Value.Render(FitWidth(dl, w)))
		}
		metaLine := fmt.Sprintf("%s: %s   ·   %s: %s   ·   %s: %s",
			pickLang(ru, "Full Cost", "Полная цена"), opp.PriceText,
			pickLang(ru, "Your Cash", "Ваши деньги"), m.formatMoney(hud.CashLocal, hud.CashCurrency),
			pickLang(ru, "Time Left", "Срок"), sim.FormatHumanDuration(int(opp.ExpiresIn), m.Lang))
		b = append(b, WrapStyledLines(metaLine, w, m.Theme.Muted)...)
		b = append(b,
			"",
			m.Theme.PanelTitle.Render(FitWidth(pickLang(ru, "Choose How to Respond:", "Выберите вариант действий:"), w)),
		)
		var pHits []PaneHit
		selStart, selEnd := -1, -1
		for i, ch := range opp.Choices {
			prefix := "  "
			if i == m.OppChoiceCursor {
				prefix = "> "
			}
			y1 := len(b)
			lockTag := ""
			if !ch.Affordable {
				lockTag = pickLang(ru, " [Need cash]", " [Нет средств]")
			}
			row := FitWidth(fmt.Sprintf("%s[%d] %s%s", prefix, i+1, ch.Label, lockTag), w)
			sub := FitWidth("      "+ch.Summary, w)
			switch {
			case i == m.OppChoiceCursor:
				b = append(b, m.Theme.Selected.Render(row), m.Theme.Value.Render(sub))
			case !ch.Affordable:
				b = append(b, m.Theme.Locked.Render(row), m.Theme.Muted.Render(sub))
			default:
				b = append(b, m.Theme.Value.Render(row), m.Theme.Muted.Render(sub))
			}
			y2 := len(b) - 1
			if i == m.OppChoiceCursor {
				selStart, selEnd = y1, y2
			}
			if ch.Affordable {
				idx := i
				for ly := y1; ly <= y2; ly++ {
					pHits = append(pHits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      maxInt(w-1, 0),
						Target: func(mod *Model) tea.Cmd {
							mod.OppChoiceCursor = idx
							return mod.executeOppChoice(&oppCopy)
						},
					})
				}
			}
		}
		return b, pHits, selStart, selEnd
	}

	chromeLines := 5 // hdr + rule + bottom rule + buttons + footer
	if m.StatusMsg != "" {
		chromeLines++
	}
	maxBodyH := maxInt(fm.MaxBodyH-chromeLines, 4)
	bodyLines, paneHits, selStart, selEnd := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines, paneHits, selStart, selEnd = buildBody(innerW - 1)
	}
	bodyH := clampInt(len(bodyLines), 1, maxBodyH)
	reqOff := m.paneOffset("opportunity_body")
	if selStart >= 0 && selEnd >= selStart {
		reqOff = m.ensureCursorVisible("opportunity_body", m.OppChoiceCursor, selStart, selEnd, bodyH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "opportunity_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("opportunity_body", actOff)

	pinBtn := pickLang(ru, "[P: Pin]", "[P: Закрепить]")
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines := []string{
		hdrLine,
		m.Theme.RuleLine(innerW),
	}
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	btnRelY := len(lines)
	lines = append(lines,
		m.Theme.Badge.Render(pinBtn)+"   "+m.Theme.Muted.Render(closeBtn),
		m.Theme.Footer.Render(FitWidth(m.tr("ui.opp_modal.footer"), innerW)),
	)
	if m.StatusMsg != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("opportunity_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)
	pw := ansi.StringWidth(pinBtn)
	cw := ansi.StringWidth(closeBtn)
	m.addHit(startX, startY+btnRelY, minInt(startX+pw-1, width-1), startY+btnRelY, func(mod *Model) tea.Cmd {
		raw, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: oppCopy.ID})
		_, _ = mod.client().Apply(kernel.CommandEnvelope{Type: sim.CmdPinOpportunity, Payload: raw})
		return nil
	})
	m.addHit(startX+pw+3, startY+btnRelY, minInt(startX+pw+3+cw-1, width-1), startY+btnRelY, func(mod *Model) tea.Cmd {
		mod.ActiveOppID = ""
		return mod.maybeResumeAutoPlay()
	})

	return m.Theme.ClampFrame(placed, width, height)
}

// RenderActionPreviewModal renders the redesigned 5-zone Action Preview modal with borderless delta tables,
// visual odds meter, -0% factor filtering, left-rail outcomes, scrollable middle body, and clickable pinned footer.
func (m *Model) RenderActionPreviewModal(prev wire.ActionPreviewDTO, width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compactV := height <= 25
	padY, padX := 1, 2
	if compactV {
		padY, padX = 0, 1
	}
	boxW := clampInt(width-14, 72, 92)
	if width < CompactBreakpointW {
		boxW = clampInt(width-8, 68, 86)
	}
	if boxW > width-2 {
		boxW = maxInt(width-2, 20)
	}
	innerW := maxInt(boxW-padX*2, 20)

	dur := prev.DurationMonths
	durText := m.tr("ui.preview.exec_time_instant")
	durStyle := m.Theme.PillMuted
	if dur > 0 {
		timedIcon := "◷ "
		if m.Theme.ASCII {
			timedIcon = "[T] "
		}
		durText = timedIcon + m.trParams("ui.preview.exec_time_months", map[string]kernel.ParamValue{
			"Dur": kernel.StrParam(sim.FormatHumanDuration(dur, m.Lang)),
		})
		durStyle = m.Theme.PillWarn
	}
	minBtn := m.tr("ui.dock.minimize_btn")
	durPill := durStyle.Render(durText)
	headerRight := durPill + " " + m.Theme.Badge.Render(minBtn)
	headerTitle := m.Theme.PanelTitle.Render(fmt.Sprintf("%s — %s", m.tr("ui.preview.title"), humanCommandTitle(prev.CommandType, ru)))
	headerRow := m.Theme.JoinLeftRight(headerTitle, headerRight, innerW)
	headerRule := m.Theme.RuleLine(innerW)

	confirmIcon := "✓ "
	if m.Theme.ASCII {
		confirmIcon = ""
	}
	confirmBtn := pickLang(ru, "["+confirmIcon+"Confirm (Enter)]", "["+confirmIcon+"Принять (Enter)]")
	if dur > 0 {
		confirmBtn = pickLang(ru, "["+confirmIcon+"Schedule (Enter)]", "["+confirmIcon+"В план (Enter)]")
	}
	cancelBtn := pickLang(ru, "[Esc: Cancel]", "[Esc: Отмена]")

	formatOutcomeLines := func(deltas []wire.DeltaLineDTO) []string {
		out := make([]string, 0, len(deltas))
		for _, d := range deltas {
			if d.After != "" {
				out = append(out, fmt.Sprintf("%s: %s (%s)", d.Label.Text, d.After, d.Delta))
			} else {
				out = append(out, fmt.Sprintf("%s: %s", d.Label.Text, d.Delta))
			}
		}
		return out
	}

	buildBody := func(contentW int) []string {
		var b []string
		if !prev.Valid {
			errTxt := strings.TrimSpace(prev.ErrorText)
			if errTxt == "" {
				errTxt = m.tr("ui.preview.invalid")
			}
			b = append(b, "")
			b = append(b, RenderRailCard(m.tr("ui.preview.invalid"), []string{errTxt}, contentW, m.Theme.RailNegative, m.Theme.Negative, m.Theme.ASCII)...)
			return b
		}

		// Zone 2: Plain-Language Changes (UP-52: crisp summary instead of bulky 4-column delta grid)
		b = append(b, m.Theme.SectionHeader.Render(m.tr("ui.preview.guaranteed")))
		if len(prev.GuaranteedDeltas) == 0 {
			b = append(b, "  "+m.Theme.Muted.Render(pickLang(ru, "(none)", "(нет)")))
		} else {
			bul := "• "
			if m.Theme.ASCII {
				bul = "* "
			}
			for _, d := range prev.GuaranteedDeltas {
				valTxt := d.Delta
				if d.Before != "" && d.After != "" {
					valTxt = fmt.Sprintf("%s -> %s (%s)", d.Before, d.After, d.Delta)
				} else if d.After != "" {
					valTxt = fmt.Sprintf("%s (%s)", d.After, d.Delta)
				}
				dSt := classifyDeltaStyle(d, m.Theme)
				b = append(b, RenderWrappedBullet(bul+d.Label.Text+": ", valTxt, contentW, m.Theme.Label, dSt)...)
			}
		}

		// Zone 3: Transparent Odds Breakdown
		b = append(b, m.Theme.RuleLine(contentW), m.Theme.SectionHeader.Render(m.tr("ui.preview.odds")))
		if prev.Odds == nil || prev.Odds.Deterministic {
			meterW := clampInt(contentW/3, 10, 20)
			meter := RenderMeter(1.0, meterW, m.Theme, "positive")
			okTag := kit.MeterBandTag("positive", ru)
			b = append(b, ClampLine(meter+" "+m.Theme.Positive.Render(okTag)+"  "+m.Theme.Positive.Render(m.tr("ui.preview.deterministic")), contentW))
		} else {
			finalOdds := prev.Odds.FinalOdds
			tone := "negative"
			pctStyle := m.Theme.Negative
			switch {
			case finalOdds >= 0.65:
				tone = "positive"
				pctStyle = m.Theme.Positive
			case finalOdds >= 0.35:
				tone = "warning"
				pctStyle = m.Theme.Warning
			}
			meterW := clampInt(contentW/3, 10, 20)
			meter := RenderMeter(finalOdds, meterW, m.Theme, tone)
			bandTag := kit.MeterBandTag(tone, ru)
			chanceStr := fmt.Sprintf("%s: %.0f%%", m.tr("ui.preview.odds_label"), finalOdds*100)
			baseStr := fmt.Sprintf("(%s %.0f%%)", pickLang(ru, "base", "база"), prev.Odds.BaseRate*100)
			b = append(b, ClampLine(pctStyle.Render(chanceStr)+"  "+meter+" "+pctStyle.Render(bandTag)+"  "+m.Theme.Muted.Render(baseStr), contentW))

			var posFactors, negFactors []wire.OddsFactorDTO
			for _, f := range prev.Odds.Factors {
				if math.Abs(f.Delta) < 0.005 {
					continue
				}
				if f.Delta > 0 {
					posFactors = append(posFactors, f)
				} else {
					negFactors = append(negFactors, f)
				}
			}
			if len(posFactors) == 0 && len(negFactors) == 0 {
				b = append(b, "  "+m.Theme.Muted.Render(m.tr("ui.preview.no_factors")))
			} else if contentW >= 68 {
				divStr := " │ "
				if m.Theme.ASCII {
					divStr = " | "
				}
				colW := (contentW - 3) / 2
				rightW := contentW - 3 - colW
				leftBlock := []string{m.Theme.Positive.Render(ClampLine(m.tr("ui.preview.drivers_pos"), colW))}
				if len(posFactors) == 0 {
					leftBlock = append(leftBlock, m.Theme.Muted.Render("—"))
				} else {
					for _, pf := range posFactors {
						bul := fmt.Sprintf("%+.0f%% ", pf.Delta*100)
						leftBlock = append(leftBlock, RenderWrappedBullet(bul, pf.Source.Text, colW, m.Theme.Positive, m.Theme.Value)...)
					}
				}
				rightBlock := []string{m.Theme.Negative.Render(ClampLine(m.tr("ui.preview.drivers_neg"), rightW))}
				if len(negFactors) == 0 {
					rightBlock = append(rightBlock, m.Theme.Muted.Render("—"))
				} else {
					for _, nf := range negFactors {
						bul := fmt.Sprintf("%+.0f%% ", nf.Delta*100)
						rightBlock = append(rightBlock, RenderWrappedBullet(bul, nf.Source.Text, rightW, m.Theme.Negative, m.Theme.Value)...)
					}
				}
				maxRows := maxInt(len(leftBlock), len(rightBlock))
				for r := 0; r < maxRows; r++ {
					lStr, rStr := "", ""
					if r < len(leftBlock) {
						lStr = leftBlock[r]
					}
					if r < len(rightBlock) {
						rStr = rightBlock[r]
					}
					b = append(b, ClampLine(FitWidth(lStr, colW)+m.Theme.ScrollRail.Render(divStr)+rStr, contentW))
				}
			} else {
				if len(posFactors) > 0 {
					b = append(b, m.Theme.Positive.Render(ClampLine(m.tr("ui.preview.drivers_pos"), contentW)))
					for _, pf := range posFactors {
						bul := fmt.Sprintf("%+.0f%% ", pf.Delta*100)
						b = append(b, RenderWrappedBullet(bul, pf.Source.Text, contentW, m.Theme.Positive, m.Theme.Value)...)
					}
				}
				if len(negFactors) > 0 {
					b = append(b, m.Theme.Negative.Render(ClampLine(m.tr("ui.preview.drivers_neg"), contentW)))
					for _, nf := range negFactors {
						bul := fmt.Sprintf("%+.0f%% ", nf.Delta*100)
						b = append(b, RenderWrappedBullet(bul, nf.Source.Text, contentW, m.Theme.Negative, m.Theme.Value)...)
					}
				}
			}
		}
		if prev.RiskOdds != nil && !prev.RiskOdds.Deterministic {
			riskPct := prev.RiskOdds.FinalOdds
			rTone := "positive"
			rStyle := m.Theme.Positive
			switch {
			case riskPct >= 0.35:
				rTone = "negative"
				rStyle = m.Theme.Negative
			case riskPct >= 0.15:
				rTone = "warning"
				rStyle = m.Theme.Warning
			}
			rMeterW := clampInt(contentW/3, 10, 20)
			rMeter := RenderMeter(riskPct, rMeterW, m.Theme, rTone)
			rTag := kit.MeterBandTag(rTone, ru)
			rLine := fmt.Sprintf("%s: %.0f%%", m.tr("ui.preview.risk_odds"), riskPct*100)
			rBase := fmt.Sprintf("(%s %.0f%%)", pickLang(ru, "base", "база"), prev.RiskOdds.BaseRate*100)
			b = append(b, "", ClampLine(rStyle.Render(rLine)+"  "+rMeter+" "+rStyle.Render(rTag)+"  "+m.Theme.Muted.Render(rBase), contentW))
			for _, rf := range prev.RiskOdds.Factors {
				if math.Abs(rf.Delta) < 0.005 {
					continue
				}
				fStyle := m.Theme.Positive
				if rf.Delta > 0 {
					fStyle = m.Theme.Negative
				}
				bul := fmt.Sprintf("%+.0f%% ", rf.Delta*100)
				b = append(b, RenderWrappedBullet(bul, rf.Source.Text, contentW, fStyle, m.Theme.Value)...)
			}
		}

		// Zone 4: Success / Failure Outcomes
		if len(prev.OnSuccess) > 0 && len(prev.OnFailure) > 0 && contentW >= 64 {
			gap := 1
			leftOutW := (contentW - gap) / 2
			rightOutW := contentW - gap - leftOutW
			sm := kit.SplitMetrics{
				Stacked: false,
				LeftW:   leftOutW,
				RightW:  rightOutW,
				Gutter:  gap,
			}
			succCard := RenderRailCard(m.tr("ui.preview.outcome_success"), formatOutcomeLines(prev.OnSuccess), sm.LeftW, m.Theme.RailPositive, m.Theme.Positive, m.Theme.ASCII)
			failCard := RenderRailCard(m.tr("ui.preview.outcome_failure"), formatOutcomeLines(prev.OnFailure), sm.RightW, m.Theme.RailNegative, m.Theme.Negative, m.Theme.ASCII)
			b = append(b, "")
			b = append(b, strings.Split(kit.RenderSplitPane(succCard, failCard, sm, m.Theme), "\n")...)
		} else {
			if len(prev.OnSuccess) > 0 {
				b = append(b, "")
				b = append(b, RenderRailCard(m.tr("ui.preview.outcome_success"), formatOutcomeLines(prev.OnSuccess), contentW, m.Theme.RailPositive, m.Theme.Positive, m.Theme.ASCII)...)
			}
			if len(prev.OnFailure) > 0 {
				b = append(b, "")
				b = append(b, RenderRailCard(m.tr("ui.preview.outcome_failure"), formatOutcomeLines(prev.OnFailure), contentW, m.Theme.RailNegative, m.Theme.Negative, m.Theme.ASCII)...)
			}
		}
		return b
	}

	// Reserve space for header (2 rows) and footer (divider + buttons + optional family toggle/toast).
	toast := m.effectiveToast()
	showFamToggle, famOn := m.canTogglePreviewFamily()
	optLines, optRelHits := renderPreviewOptionLines(m, innerW)
	reservedRows := 4 + len(optLines)
	if len(optLines) > 0 {
		reservedRows++ // separator rule
	}
	if showFamToggle {
		reservedRows++
	}
	if !toast.IsEmpty() {
		reservedRows++
	}
	maxBodyCap := maxInt(height-2-2*padY-reservedRows, 4)
	bodyLines := buildBody(innerW)
	needsScroll := len(bodyLines) > maxBodyCap
	showScrollHint := needsScroll && maxBodyCap >= 6
	if showScrollHint {
		maxBodyCap--
	}
	if needsScroll && innerW >= 8 {
		bodyLines = buildBody(innerW - 1)
	}
	bodyH := clampInt(len(bodyLines), 1, maxBodyCap)

	paneRendered, _, maxOff, _ := RenderScrollablePane(ScrollablePane{
		ID:       "preview_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Offset:   m.paneOffset("preview_body"),
		ShowRail: true,
	}, m.Theme)

	var btnLine string
	if prev.Valid {
		btnLine = m.Theme.Positive.Render(confirmBtn) + "  " + m.Theme.Badge.Render(minBtn) + "  " + m.Theme.Muted.Render(cancelBtn)
	} else {
		btnLine = m.Theme.Badge.Render(minBtn) + "  " + m.Theme.Muted.Render(cancelBtn)
	}

	var allLines []string
	allLines = append(allLines, headerRow, headerRule)
	optRelBaseY := len(allLines)
	if len(optLines) > 0 {
		allLines = append(allLines, optLines...)
		allLines = append(allLines, m.Theme.RuleLine(innerW))
	}
	bodyRelY := len(allLines)
	allLines = append(allLines, strings.Split(paneRendered, "\n")...)
	allLines = append(allLines, m.Theme.RuleLine(innerW))
	if showScrollHint {
		allLines = append(allLines, m.Theme.Footer.Render(ClampLine(m.tr("ui.preview.scroll_hint"), innerW)))
	}
	famRelY := -1
	if showFamToggle {
		famRelY = len(allLines)
		if famOn {
			allLines = append(allLines, m.Theme.Positive.Render(ClampLine(m.tr("ui.preview.family_move_together"), innerW)))
		} else {
			allLines = append(allLines, m.Theme.Badge.Render(ClampLine(m.tr("ui.preview.family_stay_home"), innerW)))
		}
	}
	if !toast.IsEmpty() {
		allLines = append(allLines, ClampLine(kit.RenderToastBanner(toast, innerW, m.Theme), innerW))
	}
	btnRelY := len(allLines)
	allLines = append(allLines, ClampLine(btnLine, innerW))

	modal := m.Theme.RenderModalSurface(boxW, padY, padX, false, strings.Join(allLines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalW := lipgloss.Width(modal)
	modalH := strings.Count(modal, "\n") + 1
	boxLeft := maxInt((width-modalW)/2, 0)
	boxTop := maxInt((height-modalH)/2, 0)
	startX := boxLeft + 1 + padX
	startY := boxTop + 1 + padY

	m.registerPaneRect("preview_body", startX, startY+bodyRelY, startX+innerW-1, startY+bodyRelY+bodyH-1, maxOff)
	for _, oh := range optRelHits {
		oy := startY + optRelBaseY + oh.relY
		ox1 := startX + oh.relX
		ox2 := minInt(ox1+oh.w-1, width-1)
		m.addHit(ox1, oy, ox2, oy, oh.cb)
	}

	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, startX+innerW-1, startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})

	btnY := startY + btnRelY
	cx := startX
	if prev.Valid {
		cw := ansi.StringWidth(confirmBtn)
		m.addHit(cx, btnY, cx+maxInt(cw-1, 0), btnY, func(mod *Model) tea.Cmd {
			return mod.confirmPendingPreview()
		})
		cx += cw + 2
	}
	m.addHit(cx, btnY, cx+maxInt(minW-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	cx += minW + 2
	kw := ansi.StringWidth(cancelBtn)
	m.addHit(cx, btnY, cx+maxInt(kw-1, 0), btnY, func(mod *Model) tea.Cmd {
		mod.PendingCmd = nil
		mod.ActivePreview = nil
		mod.resetModalPaneScrolls()
		return mod.maybeResumeAutoPlay()
	})

	if showFamToggle && famRelY >= 0 {
		famY := startY + famRelY
		m.addHit(startX, famY, startX+maxInt(innerW-1, 0), famY, func(mod *Model) tea.Cmd {
			mod.togglePreviewFamily()
			return nil
		})
	}

	return ClampFrame(placed, width, height)
}

// RenderInterruptModal renders the blocking Life Event decision dialog with wrapped text, real effects, and clickable options.
func (m *Model) RenderInterruptModal(intr kernel.PendingInterrupt, width, height int) string {
	m.clearHits()
	fm := kit.ComputeModalFrame(width, height, 80, 76)
	innerW := fm.InnerW

	title := m.client().RenderTextRef(m.Lang, intr.Title)
	body := m.client().RenderTextRef(m.Lang, intr.Body)
	minBtn := m.tr("ui.dock.minimize_btn")
	hdrLine := m.Theme.JoinLeftRight(m.Theme.Critical.Render(m.tr("ui.interrupt.title")), m.Theme.Badge.Render(minBtn), innerW)

	ru := m.Lang == "ru"
	m.InterruptCursor = clampInt(m.InterruptCursor, 0, maxInt(len(intr.Choices)-1, 0))
	buildBody := func(w int) ([]string, []PaneHit, int, int) {
		b := []string{
			m.Theme.PanelTitle.Render(FitWidth(title, w)),
		}
		for _, bl := range WrapText(body, w) {
			b = append(b, m.Theme.Value.Render(FitWidth(bl, w)))
		}
		b = append(b, "")
		var pHits []PaneHit
		selStart, selEnd := -1, -1
		for i, ch := range intr.Choices {
			affordable := m.client().CanAffordInterruptChoice(intr.StoryletID, ch.ID)
			blocked := m.client().IsInterruptChoiceBlocked(intr.StoryletID, ch.ID)
			selectable := affordable && !blocked
			prefix := "  "
			if i == m.InterruptCursor {
				prefix = "> "
			}
			lockTag := ""
			if blocked {
				lockTag = pickLang(ru, " [Condition locked]", " [Недоступно по состоянию]")
			} else if !affordable {
				lockTag = pickLang(ru, " [Need cash]", " [Нет средств]")
			}
			y1 := len(b)
			row := FitWidth(fmt.Sprintf("%s[%d] %s%s", prefix, i+1, sim.StripEventChoiceStatSpoilers(m.client().RenderTextRef(m.Lang, ch.Label)), lockTag), w)
			if i == m.InterruptCursor {
				b = append(b, m.Theme.Selected.Render(row))
			} else if !selectable {
				b = append(b, m.Theme.Locked.Render(row))
			} else {
				b = append(b, m.Theme.Value.Render(row))
			}
			if fx := m.client().FormatInterruptChoiceEffects(m.Lang, intr.StoryletID, ch.ID); fx != "" {
				fxLines := WrapText(fx, maxInt(w-6, 20))
				for _, fl := range fxLines {
					sub := FitWidth("      "+fl, w)
					if !selectable {
						b = append(b, m.Theme.Muted.Render(sub))
					} else if i == m.InterruptCursor {
						b = append(b, m.Theme.Badge.Render(sub))
					} else {
						b = append(b, m.Theme.Muted.Render(sub))
					}
				}
			}
			y2 := len(b) - 1
			if i == m.InterruptCursor {
				selStart, selEnd = y1, y2
			}
			if selectable {
				idx := i
				for ly := y1; ly <= y2; ly++ {
					pHits = append(pHits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      maxInt(w-1, 0),
						Target: func(mod *Model) tea.Cmd {
							mod.InterruptCursor = idx
							return mod.resolveActiveInterrupt(intr)
						},
					})
				}
			}
		}
		return b, pHits, selStart, selEnd
	}

	chromeLines := 4 // hdr + top rule + bottom rule + footer
	if m.StatusMsg != "" {
		chromeLines++
	}
	maxBodyH := maxInt(fm.MaxBodyH-chromeLines, 4)
	bodyLines, paneHits, selStart, selEnd := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines, paneHits, selStart, selEnd = buildBody(innerW - 1)
	}
	bodyH := clampInt(len(bodyLines), 1, maxBodyH)
	reqOff := m.paneOffset("interrupt_body")
	if selStart >= 0 && selEnd >= selStart {
		reqOff = m.ensureCursorVisible("interrupt_body", m.InterruptCursor, selStart, selEnd, bodyH)
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "interrupt_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    bodyLines,
		Hits:     paneHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("interrupt_body", actOff)

	lines := []string{
		hdrLine,
		m.Theme.RuleLine(innerW),
	}
	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)
	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.StatusMsg != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.StatusMsg, innerW)))
	}
	lines = append(lines, m.Theme.Footer.Render(FitWidth(m.tr("ui.interrupt.choose"), innerW)))

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, true, m.Theme)
	minW := ansi.StringWidth(minBtn)
	m.addHit(startX+maxInt(innerW-minW, 0), startY, minInt(startX+innerW-1, width-1), startY, func(mod *Model) tea.Cmd {
		mod.MinimizeActiveModal()
		return nil
	})
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("interrupt_body", startX, startY+paneRelY, minInt(startX+innerW-1, width-1), minInt(startY+paneRelY+bodyH-1, height-1), maxOff)

	return m.Theme.ClampFrame(placed, width, height)
}

func humanCommandTitle(cmdType string, ru bool) string {
	switch cmdType {
	case sim.CmdBuyAsset:
		return pickLang(ru, "Buy Shares", "Покупка акций")
	case sim.CmdSellAsset:
		return pickLang(ru, "Sell Shares", "Продажа акций")
	case sim.CmdSellAllAssets:
		return pickLang(ru, "Sell All Holdings", "Продать весь портфель")
	case sim.CmdBuyBond:
		return pickLang(ru, "Buy Government Bond", "Покупка гособлигаций")
	case sim.CmdSellBond:
		return pickLang(ru, "Redeem Government Bond", "Погашение гособлигаций")
	case sim.CmdOpenCD:
		return pickLang(ru, "Open Term Deposit", "Открыть вклад")
	case sim.CmdRedeemCD:
		return pickLang(ru, "Redeem Term Deposit", "Закрыть вклад")
	case sim.CmdBuyItem:
		return pickLang(ru, "Purchase Item", "Покупка имущества")
	case sim.CmdSellItem:
		return pickLang(ru, "Sell Item", "Продажа имущества")
	case sim.CmdDesignateHeirloom:
		return pickLang(ru, "Toggle Family Heirloom", "Статус семейной реликвии")
	case sim.CmdCancelSubscription:
		return pickLang(ru, "Cancel Plan / Policy", "Отмена полиса / подписки")
	case sim.CmdSetLifestyle:
		return pickLang(ru, "Change Lifestyle", "Смена уровня жизни")
	case sim.CmdApplyJob:
		return pickLang(ru, "Job Application", "Отклик на вакансию")
	case sim.CmdRelocate:
		return pickLang(ru, "Move to City", "Переезд в город")
	case sim.CmdPromoteAndRelocate:
		return pickLang(ru, "Move to World City", "Переезд в мировой город")
	case sim.CmdAcceptOpportunity:
		return pickLang(ru, "Opportunity", "Возможность")
	case sim.CmdTakeMortgage:
		return pickLang(ru, "Home Mortgage", "Ипотека на жильё")
	case sim.CmdStartBusiness:
		return pickLang(ru, "Start New Business", "Открытие нового бизнеса")
	case sim.CmdSetBusinessLevers:
		return pickLang(ru, "Update Business Management", "Управление бизнесом")
	case sim.CmdTakeBusinessDebt:
		return pickLang(ru, "Business Credit Line", "Кредит для бизнеса")
	case sim.CmdExitBusiness:
		return pickLang(ru, "Sell Business", "Продажа бизнеса")
	case sim.CmdLaunchFranchiseNetwork:
		return pickLang(ru, "Launch Franchise Network", "Запуск франчайзинговой сети")
	case sim.CmdIncorporateSideHustle:
		return pickLang(ru, "Incorporate Side Hustle", "Регистрация бизнеса из подработки")
	case sim.CmdRecruitCofounder:
		return pickLang(ru, "Recruit Co-Founder", "Наём сооснователя")
	case sim.CmdRaiseFundingRound:
		return pickLang(ru, "Raise Venture Round", "Привлечение раунда инвестиций")
	case sim.CmdAcquireFirm:
		return pickLang(ru, "Acquire Rival Firm", "Поглощение конкурента")
	case sim.CmdTakeCompanyPublic:
		return pickLang(ru, "Take Company Public (IPO)", "Выход на IPO")
	case sim.CmdSocialAction:
		return pickLang(ru, "Relationship Action", "Отношения")
	case sim.CmdMarry:
		return pickLang(ru, "Marriage", "Брак")
	case sim.CmdDivorce:
		return pickLang(ru, "Divorce", "Развод")
	case sim.CmdHaveChild:
		return pickLang(ru, "Try to Conceive", "Планирование зачатия")
	case sim.CmdFamilyPlan:
		return pickLang(ru, "Family Planning", "Планирование семьи")
	case sim.CmdEndParentalLeaveEarly:
		return pickLang(ru, "End Parental Leave Early", "Досрочно выйти из декрета")
	case sim.CmdSetWill:
		return pickLang(ru, "Formal Will & Guardianship", "Завещание и опекунство")
	case sim.CmdAssignBusinessHeir:
		return pickLang(ru, "Designate Business Heir", "Назначить преемника бизнеса")
	case sim.CmdHandoverBusiness:
		return pickLang(ru, "Hand Over Family Business", "Передать семейный бизнес")
	case sim.CmdManageTermLife:
		return pickLang(ru, "Term Life Insurance", "Срочное страхование жизни")
	case sim.CmdApplyVisa:
		return pickLang(ru, "Visa & Permit Application", "Заявление на визу / ВНЖ")
	case sim.CmdTakeLanguageCourse:
		return pickLang(ru, "Language Course Enrollment", "Языковой курс")
	case sim.CmdApplyNaturalization:
		return pickLang(ru, "Citizenship Naturalization", "Заявление о натурализации")
	case sim.CmdRequestICT:
		return pickLang(ru, "Intra-Company Transfer (MNC)", "Внутрикорпоративный перевод (MNC)")
	case sim.CmdOpenForeignSubsidiary:
		return pickLang(ru, "Open Foreign Subsidiary", "Открыть зарубежный филиал")
	case sim.CmdSwitchActor:
		return pickLang(ru, "Switch Perspective", "Смена персонажа")
	case sim.CmdPassToHeir:
		return pickLang(ru, "Dynastic Succession", "Передача наследства")
	case sim.CmdRetire:
		return pickLang(ru, "Voluntary Retirement", "Выход на пенсию")
	case sim.CmdLobbyPolicy:
		return pickLang(ru, "Policy Campaign", "Политическая кампания")
	case sim.CmdBiotechTherapy:
		return pickLang(ru, "Longevity Therapy", "Терапия долголетия")
	case sim.CmdOffshoreTransfer:
		return pickLang(ru, "Offshore Transfer", "Офшорный перевод")
	case sim.CmdLegalDefense:
		return pickLang(ru, "Legal Counsel", "Юридическая защита")
	case sim.CmdEnrollEducation:
		return pickLang(ru, "Education & Degree", "Образование и диплом")
	case sim.CmdSetChildSchool:
		return pickLang(ru, "Child Schooling Plan", "Обучение ребёнка")
	case sim.CmdSetChildFocus:
		return pickLang(ru, "Set Child Developmental Focus", "Направление развития ребёнка")
	case sim.CmdToggleChildExtra:
		return pickLang(ru, "Child Extracurricular Club", "Кружок / секция ребёнка")
	case sim.CmdMentorChild:
		return pickLang(ru, "Mentor Child", "Наставничество ребёнка")
	case sim.CmdResolveChildMilestone:
		return pickLang(ru, "Guide Child Milestone", "Выбор пути ребёнка")
	case sim.CmdSetSelfElderCare:
		return pickLang(ru, "Self Elder Care Plan", "Личный уход в старости")
	case sim.CmdRespondReciprocalCare:
		return pickLang(ru, "Family Elder Care Offer", "Помощь взрослых детей")
	case sim.CmdRunCampaign:
		return pickLang(ru, "Targeted Opportunity Campaign", "Целевая кампания поиска")
	case sim.CmdToggleJobSearch:
		return pickLang(ru, "Active Job Search", "Активный поиск работы")
	case sim.CmdSetCadence:
		return pickLang(ru, "Change Simulation Speed", "Смена скорости времени")
	case sim.CmdSetFocus:
		return pickLang(ru, "Change Weekly Focus", "Смена фокуса")
	case sim.CmdResolveInterrupt:
		return pickLang(ru, "Resolve Life Event", "Решение события")
	case sim.CmdToggleAutopilot:
		return pickLang(ru, "Configure Autopilot", "Настройка автопилота")
	case sim.CmdPinOpportunity:
		return pickLang(ru, "Pin Opportunity", "Закрепить возможность")
	case sim.CmdSetTaxRetainer:
		return pickLang(ru, "Tax Representation", "Налоговый представитель")
	case sim.CmdTogglePropertyRental:
		return pickLang(ru, "Manage Property Rental", "Аренда недвижимости")
	case sim.CmdSetChildCare:
		return pickLang(ru, "Childcare Arrangement", "Уход за ребёнком")
	case sim.CmdToggleSideHustle:
		return pickLang(ru, "Manage Side Hustle", "Подработка")
	case sim.CmdResignJob:
		return pickLang(ru, "Resign from Current Job", "Уволиться с текущей работы")
	case sim.CmdNegotiateCOLARaise:
		return pickLang(ru, "Negotiate Inflation COLA Raise", "Индексация зарплаты (COLA)")
	case sim.CmdManageUnion:
		return pickLang(ru, "Trade Union Membership", "Членство в профсоюзе")
	case sim.CmdFileBankruptcy:
		return pickLang(ru, "File Personal Bankruptcy", "Личное банкротство")
	case sim.CmdApplyWelfare:
		return pickLang(ru, "Apply for Public Welfare", "Оформить государственное пособие")
	case sim.CmdDayLabor:
		return pickLang(ru, "Temporary Day Labor Shift", "Разовая подённая подработка")
	case sim.CmdRequestFamilyShelter:
		return pickLang(ru, "Request Family Emergency Shelter", "Кризисный переезд к родителям")
	case sim.CmdPublishPaper:
		return pickLang(ru, "Publish Academic Paper", "Публикация научной статьи")
	case sim.CmdFilePatent:
		return pickLang(ru, "File IP Patent", "Подача патентной заявки")
	case sim.CmdSpinoutDeepTech:
		return pickLang(ru, "Deep-Tech Patent Spinout", "Наукоёмкий спин-аут по патенту")
	case sim.CmdPreventiveScreening:
		return pickLang(ru, "Preventive Health Screening", "Профилактический медосмотр")
	case sim.CmdAttendTherapy:
		return pickLang(ru, "Psychotherapy Sessions", "Сеансы психотерапии")
	case sim.CmdTakeVacation:
		return pickLang(ru, "Restorative Vacation Break", "Восстановительный отпуск")
	case sim.CmdStartSabbatical:
		return pickLang(ru, "Career Sabbatical", "Карьерный саббатикал")
	case sim.CmdEndSabbaticalEarly:
		return pickLang(ru, "Return Early from Sabbatical", "Досрочный выход из саббатикала")
	case sim.CmdTakeMedicalLeave:
		return pickLang(ru, "Take Medical Leave", "Больничный отпуск")
	case sim.CmdAdoptPet:
		return pickLang(ru, "Adopt Companion Pet", "Завести питомца")
	case sim.CmdQuitHabit:
		return pickLang(ru, "Quit Habit / Detox", "Бросить привычку / Детокс")
	case sim.CmdRehabProgram:
		return pickLang(ru, "Clinical Rehab Program", "Клиническая реабилитация")
	case sim.CmdDistancePeer:
		return pickLang(ru, "Distance Bad-Influence Peers", "Отдалиться от плохой компании")
	case sim.CmdStartHobby:
		return pickLang(ru, "Start Hobby / Youth Team", "Начать хобби / секцию")
	case sim.CmdUpgradeHobbyTier:
		return pickLang(ru, "Advance Hobby Commitment", "Повысить уровень хобби")
	case sim.CmdDropHobby:
		return pickLang(ru, "Pause / Drop Hobby", "Пауза / отказ от хобби")
	case sim.CmdPublishWork:
		return pickLang(ru, "Publish Creative Work", "Публикация творческой работы")
	case sim.CmdEnterCompetition:
		return pickLang(ru, "Enter Competition / Olympiad", "Турнир / Олимпиада")
	case sim.CmdManageDatingProfile:
		return pickLang(ru, "Online Dating Profile", "Анкета знакомств")
	case sim.CmdDatingMessage:
		return pickLang(ru, "Dating Match Action", "Действие по матчу")
	case sim.CmdRomanceAction:
		return pickLang(ru, "Romance & Courtship", "Романтика и отношения")
	case sim.CmdSetHouseholdFinance:
		return pickLang(ru, "Household Finances", "Семейный бюджет")
	case sim.CmdResolveDispute:
		return pickLang(ru, "Resolve Relationship Dispute", "Урегулирование конфликта")
	case sim.CmdDraftPrenup:
		return pickLang(ru, "Prenuptial Agreement", "Брачный договор")
	case sim.CmdSeparate:
		return pickLang(ru, "Trial Separation", "Раздельное проживание")
	case sim.CmdStartAffair:
		return pickLang(ru, "Start Secret Affair", "Начать тайный роман")
	case sim.CmdFlingEncounter:
		return pickLang(ru, "Casual Encounter", "Случайная связь")
	case sim.CmdProposeOpenRelationship:
		return pickLang(ru, "Propose Open / Poly Agreement", "Открытые / поли-отношения")
	case sim.CmdAddPolyPartner:
		return pickLang(ru, "Add Committed Poly Partner", "Добавить поли-партнёра")
	case sim.CmdCloseRelationship:
		return pickLang(ru, "Return to Strict Monogamy", "Вернуться к моногамии")
	case sim.CmdSetContraception:
		return pickLang(ru, "Contraception & Family Planning", "Контрацепция и планирование")
	case sim.CmdSetSocialPriority:
		return pickLang(ru, "Set Social Circle Priority", "Приоритет круга общения")
	case sim.CmdSetContactPin:
		return pickLang(ru, "Pin Priority Contact", "Приоритет контакта (VIP)")
	case sim.CmdNetworkGive:
		return pickLang(ru, "Reciprocal Networking", "Деловая взаимопомощь")
	case sim.CmdAskRecommendation:
		return pickLang(ru, "Ask Recommendation Letter", "Запросить рекомендацию")
	case sim.CmdRequestIntro:
		return pickLang(ru, "Request Warm Introduction", "Попросить тёплое знакомство")
	case sim.CmdPitchInvestor:
		return pickLang(ru, "Pitch Investor", "Питч инвестору")
	case sim.CmdEnrollApprenticeship:
		return pickLang(ru, "Trade Apprenticeship", "Профессиональная стажировка")
	case sim.CmdEnterCivilUnion:
		return pickLang(ru, "Register Civil Union", "Оформить гражданский союз")
	case sim.CmdToggleDiscreetMode:
		return pickLang(ru, "Toggle Discreet Mode", "Приватный режим пары")
	case sim.CmdTransitionStep:
		return pickLang(ru, "Gender Transition Step", "Шаг гендерной транзиции")
	case sim.CmdChangeName:
		return pickLang(ru, "Legal Name Change", "Смена имени")
	case sim.CmdChangeBelief:
		return pickLang(ru, "Update Belief & Worldview", "Изменение убеждений")
	case sim.CmdChurchTaxOptOut:
		return pickLang(ru, "Opt Out of Church Tax", "Отказ от церковного налога")
	case sim.CmdSetPronounPolicy:
		return pickLang(ru, "Chronicle Pronoun Policy", "Местоимения в хронике")
	case sim.CmdChangeHousing:
		return pickLang(ru, "Change Housing & Lease", "Смена жилья и аренды")
	case sim.CmdSellProperty:
		return pickLang(ru, "Sell Real Estate", "Продажа недвижимости")
	case sim.CmdSetPropertyRent:
		return pickLang(ru, "Adjust Property Rent Ask", "Изменение ставки аренды")
	case sim.CmdRepairProperty:
		return pickLang(ru, "Repair Property", "Ремонт недвижимости")
	case sim.CmdRenovateProperty:
		return pickLang(ru, "Renovate Property", "Реновация недвижимости")
	case sim.CmdAssignBusinessPremises:
		return pickLang(ru, "Assign Business Premises", "Помещение для бизнеса")
	case sim.CmdRefinanceLoan:
		return pickLang(ru, "Refinance Loan", "Рефинансирование кредита")
	case sim.CmdPrepayLoan:
		return pickLang(ru, "Prepay Loan Principal", "Досрочное погашение долга")
	case sim.CmdDrawCreditLine:
		return pickLang(ru, "Draw Credit Line", "Снятие с кредитной линии")
	case sim.CmdRepayCreditLine:
		return pickLang(ru, "Repay Credit Line", "Погашение кредитной линии")
	case sim.CmdContributeRetirement:
		return pickLang(ru, "Contribute to Retirement", "Пополнить пенсионный счёт")
	case sim.CmdWithdrawRetirement:
		return pickLang(ru, "Withdraw Retirement Funds", "Снять с пенсионного счёта")
	case sim.CmdCommitOffense:
		return pickLang(ru, "Criminal Operation", "Криминальная операция")
	case sim.CmdSetPrisonRoutine:
		return pickLang(ru, "Set Prison Routine", "Выбор тюремного режима")
	case sim.CmdLaunderProceeds:
		return pickLang(ru, "Launder Proceeds", "Легализация доходов")
	case sim.CmdExpungeRecord:
		return pickLang(ru, "Petition Record Expungement", "Снятие судимости")
	case sim.CmdJoinSyndicate:
		return pickLang(ru, "Join Crime Syndicate", "Вступить в синдикат")
	case sim.CmdFoundSyndicateCrew:
		return pickLang(ru, "Found Independent Crew", "Основать свой клан")
	case sim.CmdPromoteSyndicateRank:
		return pickLang(ru, "Promote Syndicate Rank", "Повышение в синдикате")
	case sim.CmdRecruitCrew:
		return pickLang(ru, "Manage Syndicate Crew", "Управление кадрами клана")
	case sim.CmdManageSyndicateRacket:
		return pickLang(ru, "Manage Front Racket", "Схема через свой бизнес")
	case sim.CmdBribeOfficial:
		return pickLang(ru, "Official Protection Retainer", "Подкуп должностного лица")
	case sim.CmdSyndicateBuyoutClean:
		return pickLang(ru, "Clean Syndicate Buyout", "Чистый выход из синдиката")
	case sim.CmdAcceptWitnessProtection:
		return pickLang(ru, "Enter Witness Protection", "Программа защиты свидетелей")
	case sim.CmdDeclareCandidacy:
		return pickLang(ru, "Declare Political Candidacy", "Выдвинуть кандидатуру на выборы")
	case sim.CmdApplyCivicAppointment:
		return pickLang(ru, "Apply for Civic Appointment", "Заявка на госдолжность")
	case sim.CmdCampaignAction:
		return pickLang(ru, "Run Campaign Operation", "Провести акцию кампании")
	case sim.CmdEnactCivicPolicy:
		return pickLang(ru, "Enact Civic Policy / Bill", "Принять закон / указ")
	case sim.CmdAcceptIllicitCampaignFunds:
		return pickLang(ru, "Accept Covert Campaign Funds", "Принять теневое финансирование")
	case sim.CmdResignCivicOffice:
		return pickLang(ru, "Resign from Civic Office", "Уйти в отставку с поста")
	case sim.CmdDonateCharity:
		return pickLang(ru, "Direct Charitable Gift", "Благотворительное пожертвование")
	case sim.CmdCreateFoundation:
		return pickLang(ru, "Endow Family Foundation", "Учредить личный фонд")
	case sim.CmdCreateChildTrust:
		return pickLang(ru, "Establish Child Trust", "Трастовый счёт ребёнка")
	case sim.CmdInvestAngel:
		return pickLang(ru, "Angel Startup Investment", "Ангельская инвестиция в стартап")
	case sim.CmdCommitLPFund:
		return pickLang(ru, "Venture / Private Equity Fund", "Взнос в венчурный / частный фонд")
	case sim.CmdDrawSBLOC:
		return pickLang(ru, "Draw Portfolio Credit Line (SBLOC)", "Займ под залог портфеля")
	case sim.CmdRepaySBLOC:
		return pickLang(ru, "Repay Portfolio Credit Line (SBLOC)", "Погасить займ под портфель")
	case sim.CmdSetParentCare:
		return pickLang(ru, "Aging Parent Care Plan", "Уход за пожилыми родителями")
	case sim.CmdAttendHobbyClub:
		return pickLang(ru, "Attend Hobby Club Meetup", "Встреча клуба по интересам")
	case sim.CmdTrainPet:
		return pickLang(ru, "Pet Training & Shows", "Дрессировка и выставки питомца")
	case sim.CmdToggleBucketGoal:
		return pickLang(ru, "Bucket List Goal", "Цель списка желаний")
	case sim.CmdFileCivilLawsuit:
		return pickLang(ru, "File Civil Lawsuit", "Подать гражданский иск")
	case sim.CmdSettleCivilLawsuit:
		return pickLang(ru, "Settle Civil Lawsuit", "Мировое по гражданскому иску")
	case sim.CmdTogglePsychMed:
		return pickLang(ru, "Psychiatric Medication", "Медикаментозная терапия")
	case sim.CmdSetCorporateGovernance:
		return pickLang(ru, "Corporate Governance & Capital Allocation", "Корпоративное управление и распределение капитала")
	case sim.CmdCorporateBuyback:
		return pickLang(ru, "Corporate Share Buyback", "Обратный выкуп акций компании")
	case sim.CmdSecondaryOffering:
		return pickLang(ru, "Secondary Equity Offering", "Дополнительная эмиссия акций")
	case sim.CmdLaunchRDProgram:
		return pickLang(ru, "Launch Corporate R&D Track", "Запустить программу НИОКР")
	case sim.CmdRepayBusinessDebt:
		return pickLang(ru, "Repay Business Debt Tranche", "Погасить транш корпоративного долга")
	case sim.CmdRefinanceBusinessDebt:
		return pickLang(ru, "Refinance Business Debt Tranche", "Рефинансировать корпоративный долг")
	case sim.CmdEstablishFamilyOffice:
		return pickLang(ru, "Establish Family Office", "Учредить семейный офис")
	case sim.CmdFundFamilyOffice:
		return pickLang(ru, "Transfer Family Office Capital", "Перевод капитала семейного офиса")
	case sim.CmdRaiseFOLPCapital:
		return pickLang(ru, "Raise External Investor Capital (2/20)", "Привлечь капитал внешних пайщиков (2/20)")
	case sim.CmdFOAllocate:
		return pickLang(ru, "Family Office Portfolio Allocation", "Операция с портфелем семейного офиса")
	case sim.CmdStartLandDevelopment:
		return pickLang(ru, "Start Ground-Up Land Development", "Начать застройку земельного участка")
	case sim.CmdDrawHELOC:
		return pickLang(ru, "Draw Home Equity Line", "Выбрать кредитную линию под залог жилья")
	case sim.CmdRepayHELOC:
		return pickLang(ru, "Repay Home Equity Line", "Погасить линию под залог жилья")
	case sim.CmdHarvestTaxLoss:
		return pickLang(ru, "Harvest Capital Tax Loss", "Зафиксировать налоговый убыток")
	case sim.CmdApplySanctionsLicense:
		return pickLang(ru, "Petition Sanctions Unfreeze License", "Подать ходатайство на разблокировку активов")
	case sim.CmdSetRemittance:
		return pickLang(ru, "Configure Monthly Family Remittance", "Настроить ежемесячный перевод семье")
	case sim.CmdSendRemittanceOneOff:
		return pickLang(ru, "Send One-Off Family Remittance", "Отправить разовый перевод семье")
	case sim.CmdSponsorRelativeVisa:
		return pickLang(ru, "Sponsor Relative Reunification Visa", "Спонсировать визу воссоединения семьи")
	case sim.CmdSetChildHeritagePlan:
		return pickLang(ru, "Child Heritage Language Plan", "План сохранения языка наследия")
	case sim.CmdHirePI:
		return pickLang(ru, "Hire Private Investigator", "Нанять частного детектива")
	case sim.CmdCorporateEspionage:
		return pickLang(ru, "Launch Corporate Espionage", "Запустить корпоративную разведку")
	case sim.CmdLeakToPress:
		return pickLang(ru, "Leak Dossier to Press", "Передать досье прессе")
	case sim.CmdDemandBlackmail:
		return pickLang(ru, "Demand Blackmail Leverage", "Предъявить шантаж")
	case sim.CmdNegotiateNDA:
		return pickLang(ru, "Negotiate Non-Disclosure Agreement", "Заключить соглашение о неразглашении")
	case sim.CmdCounterIntel:
		return pickLang(ru, "Run Counter-Intelligence Operation", "Провести контрразведку")
	case sim.CmdPreemptiveConfess:
		return pickLang(ru, "Issue Preemptive Disclosure", "Сделать упреждающее признание")
	case sim.CmdCancelCovertOp:
		return pickLang(ru, "Cancel Active Covert Operation", "Отменить активную операцию")
	default:
		lang := "en"
		if ru {
			lang = "ru"
		}
		if title := sim.LookupCommandTitle(lang, cmdType); title != "" {
			return title
		}
		return cmdType
	}
}

func costOfLivingWord(col float64, ru bool) string {
	switch {
	case col < 0.85:
		return pickLang(ru, "Low", "Низкие")
	case col < 1.15:
		return pickLang(ru, "Moderate", "Умеренные")
	case col < 1.40:
		return pickLang(ru, "High", "Высокие")
	default:
		return pickLang(ru, "Very High", "Очень высокие")
	}
}

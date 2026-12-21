package packs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PackScaffoldOptions configures `birthseed pack init` starter pack generation (v2.4.0 F5).
type PackScaffoldOptions struct {
	ID            string
	Kind          string // mod | locale | scenario
	TargetDir     string
	Name          string
	Author        string
	Lang          string // BCP-47 tag when Kind == "locale" (default "de")
	EngineVersion string
	Force         bool
}

// PackScaffoldResult reports the directory and files created by ScaffoldPack.
type PackScaffoldResult struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Dir          string   `json:"dir"`
	CreatedFiles []string `json:"created_files"`
}

// ScaffoldPack writes a valid manifest_version: 2 starter pack directory for mod, locale, or scenario authors.
func ScaffoldPack(opts PackScaffoldOptions) (PackScaffoldResult, error) {
	id := strings.TrimSpace(opts.ID)
	if !packIDPattern.MatchString(id) {
		return PackScaffoldResult{}, fmt.Errorf("invalid pack id %q (must match ^[a-z0-9][a-z0-9_-]{1,63}$)", id)
	}
	if id == "core" || id == "modern-2026" {
		return PackScaffoldResult{}, fmt.Errorf("pack id %q is reserved for embedded base packs", id)
	}
	kind := PackKind(strings.ToLower(strings.TrimSpace(opts.Kind)))
	if kind == "" {
		kind = PackKindMod
	}
	if kind != PackKindMod && kind != PackKindLocale && kind != PackKindScenario {
		return PackScaffoldResult{}, fmt.Errorf("invalid pack kind %q (expected mod, locale, or scenario)", opts.Kind)
	}
	lang := strings.ToLower(strings.TrimSpace(opts.Lang))
	if kind == PackKindLocale {
		if lang == "" {
			lang = "de"
		}
		if !bcp47Pattern.MatchString(lang) {
			return PackScaffoldResult{}, fmt.Errorf("invalid BCP-47 language tag %q", lang)
		}
	}
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		name = strings.ReplaceAll(strings.ReplaceAll(id, "-", " "), "_", " ")
	}
	author := strings.TrimSpace(opts.Author)
	if author == "" {
		author = "Community Author"
	}
	targetDir := strings.TrimSpace(opts.TargetDir)
	if targetDir == "" {
		targetDir = id
	}
	if entries, err := os.ReadDir(targetDir); err == nil && len(entries) > 0 && !opts.Force {
		return PackScaffoldResult{}, fmt.Errorf("target directory %q is not empty (pass --force to overwrite)", targetDir)
	}

	files := make(map[string]string)
	switch kind {
	case PackKindLocale:
		files["pack.yaml"] = fmt.Sprintf(`manifest_version: 2
id: %s
name: %q
version: "1.0.0"
kind: locale
author: %q
license: "MIT"
engine_compat: ">=2.0.0 <3.0.0"
depends_on:
  - id: modern-2026
    version: ">=1.0.0"
languages:
  - %s
`, id, name, author, lang)
		files[filepath.Join("locale", lang+".yaml")] = fmt.Sprintf(`strings:
  tab.life.short:
    text: "Life (%s)"
  hud.cash:
    text: "Cash"
`, strings.ToUpper(lang))

	case PackKindScenario:
		files["pack.yaml"] = fmt.Sprintf(`manifest_version: 2
id: %s
name: %q
version: "1.0.0"
kind: scenario
author: %q
license: "MIT"
engine_compat: ">=2.0.0 <3.0.0"
depends_on:
  - id: core
    version: ">=1.0.0"
languages:
  - en
  - ru
reserve_currency: credits
reserve_anchor_iso3: SOL
calendar:
  start_year: 2150
  ticks_per_year: 12
  unit_name: month
  ticks_per_quarter: 3
  default_cadence: 3
worlddata:
  disable_default_earth: true
ruleset: "ruleset.yaml"
`, id, name, author)
		files["ruleset.yaml"] = `id: ` + id + `
base_epoch_year: 2150
reserve_currency: credits
reserve_anchor_iso3: SOL
default_fallback_iso3: SOL
ppp_wage_anchor_minor: 500000
`
		files["resources.yaml"] = `resources:
  - id: credits
    name: "Credits"
    symbol: "Cr"
    kind: currency
    base_fx: 1.0
`
		files["geography.yaml"] = `countries:
  - id: "scn:cty:sol"
    iso3: "SOL"
    name_key: "scn.cty.sol"
    currency: credits
    potential_gdp: 0.03
    target_inflation: 0.02
    natural_unemp: 0.04
    neutral_rate: 0.035
    init_gdp: 0.03
    init_inflation: 0.02
    init_policy_rate: 0.035
    init_unemployment: 0.04
    init_stability: 80.0
    income_tax_rate: 0.22
    cap_gains_tax_rate: 0.15
    inheritance_tax_rate: 0.10
    exit_tax_threshold: 500000000
    life_expectancy: 85.0
    income_gini: 0.35
    wealth_gini: 0.68
    annual_births: 250000
    tz_offset: 0
    gdp_per_capita_usd: 65000
    wealth_pareto_alpha: 1.85
    region: north_america
cities:
  - id: "scn:city:luna"
    country_id: "scn:cty:sol"
    name_key: "scn.city.luna"
    population: 1200000
    cost_of_living_mult: 1.0
    median_formal_wage: 500000
    property_index: 1.0
    rent_index: 1.0
`
		files["sectors.yaml"] = `sectors:
  - id: tech
    name_key: "scn.sec.tech"
    base_price_usd: 18000
    dividend_yield: 0.015
    rate_sensitivity: 1.0
    inflation_passthrough: 0.50
    beta: 1.10
    volatility: 0.04
    market_depth_usd: 500000000
`
		files["storylets.yaml"] = `storylets:
  - id: "` + id + `_opening"
    title_key: "scn.story.opening.title"
    body_key: "scn.story.opening.body"
    category: "life"
    critical: false
    one_shot: true
    cooldown_ticks: 12
    min_age: 18
    weight: 10
    choices:
      - id: "accept"
        label_key: "scn.story.opening.accept"
        add_tags: ["` + id + `_started"]
        cash_delta_wage_mult: 0.25
`
		files[filepath.Join("locale", "en.yaml")] = `strings:
  scn.ccy.credits:
    text: "Credits"
  scn.cty.sol:
    text: "Sol Federation"
  scn.city.luna:
    text: "Luna Prime"
  scn.sec.tech:
    text: "Orbital Engineering"
  scn.story.opening.title:
    text: "Frontier Charter"
  scn.story.opening.body:
    text: "A new life begins on the orbital frontier."
  scn.story.opening.accept:
    text: "Sign the charter"
`
		files[filepath.Join("locale", "ru.yaml")] = `strings:
  scn.ccy.credits:
    text: "Кредиты"
  scn.cty.sol:
    text: "Федерация Сол"
  scn.city.luna:
    text: "Луна Прайм"
  scn.sec.tech:
    text: "Орбитальная инженерия"
  scn.story.opening.title:
    text: "Хартия фронтира"
  scn.story.opening.body:
    text: "На орбитальном фронтире начинается новая жизнь."
  scn.story.opening.accept:
    text: "Подписать хартию"
`

	default: // mod
		files["pack.yaml"] = fmt.Sprintf(`manifest_version: 2
id: %s
name: %q
version: "1.0.0"
kind: mod
author: %q
license: "MIT"
engine_compat: ">=2.0.0 <3.0.0"
depends_on:
  - id: modern-2026
    version: ">=1.0.0"
languages:
  - en
  - ru
`, id, name, author)
		files["storylets.yaml"] = fmt.Sprintf(`storylets:
  - id: "%s_beat_1"
    title_key: "mod.%s.beat1.title"
    body_key: "mod.%s.beat1.body"
    category: "career"
    critical: false
    one_shot: true
    cooldown_ticks: 12
    min_age: 18
    weight: 4
    choices:
      - id: "pursue"
        label_key: "mod.%s.beat1.pursue"
        add_tags: ["%s_enrolled"]
        chain_storylet_id: "%s_beat_2"
        chain_delay_ticks: 2
        cash_delta_wage_mult: 0.20
      - id: "decline"
        label_key: "mod.%s.beat1.decline"
  - id: "%s_beat_2"
    title_key: "mod.%s.beat2.title"
    body_key: "mod.%s.beat2.body"
    category: "career"
    critical: false
    manual_trigger: true
    one_shot: true
    cooldown_ticks: 12
    min_age: 18
    required_tags: ["%s_enrolled"]
    weight: 1
    choices:
      - id: "complete"
        label_key: "mod.%s.beat2.complete"
        remove_tags: ["%s_enrolled"]
        reputation_delta: 4
`, id, id, id, id, id, id, id, id, id, id, id, id, id)
		files[filepath.Join("locale", "en.yaml")] = fmt.Sprintf(`strings:
  mod.%s.beat1.title:
    text: "Community Fellowship Offer"
  mod.%s.beat1.body:
    text: "A local guild invites you to join a short-term fellowship."
  mod.%s.beat1.pursue:
    text: "Accept fellowship (+stipend)"
  mod.%s.beat1.decline:
    text: "Politely decline"
  mod.%s.beat2.title:
    text: "Fellowship Showcase"
  mod.%s.beat2.body:
    text: "Your fellowship wraps up with a public presentation."
  mod.%s.beat2.complete:
    text: "Present results (+reputation)"
`, id, id, id, id, id, id, id)
		files[filepath.Join("locale", "ru.yaml")] = fmt.Sprintf(`strings:
  mod.%s.beat1.title:
    text: "Приглашение на стажировку"
  mod.%s.beat1.body:
    text: "Местное профессиональное сообщество предлагает краткую стипендиальную программу."
  mod.%s.beat1.pursue:
    text: "Принять приглашение"
  mod.%s.beat1.decline:
    text: "Вежливо отказаться"
  mod.%s.beat2.title:
    text: "Итоговая презентация"
  mod.%s.beat2.body:
    text: "Программа завершается публичным выступлением перед коллегами."
  mod.%s.beat2.complete:
    text: "Представить итоги"
`, id, id, id, id, id, id, id)
	}

	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return PackScaffoldResult{}, fmt.Errorf("create pack dir %q: %w", targetDir, err)
	}
	created := make([]string, 0, len(files))
	for rel, body := range files {
		full := filepath.Join(targetDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			return PackScaffoldResult{}, err
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			return PackScaffoldResult{}, err
		}
		created = append(created, full)
	}
	return PackScaffoldResult{
		ID:           id,
		Kind:         string(kind),
		Dir:          targetDir,
		CreatedFiles: created,
	}, nil
}

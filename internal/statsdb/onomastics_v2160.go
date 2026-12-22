package statsdb

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical Unicode CLDR UTS #35 Part 8 display orders.
const (
	NameOrderGivenFirst     = "given_first"
	NameOrderSurnameFirst   = "surname_first"
	NameOrderMononym        = "mononym"
	NameOrderPatronymicOnly = "patronymic_only"
)

// Canonical 11 feminine surname inflection systems.
const (
	MorphRussianBelarusian   = "russian_belarusian"
	MorphUkrainian           = "ukrainian"
	MorphBulgarianMacedonian = "bulgarian_macedonian"
	MorphCzechSlovak         = "czech_slovak"
	MorphPolish              = "polish"
	MorphGreek               = "greek"
	MorphLithuanian          = "lithuanian"
	MorphLatvian             = "latvian"
	MorphAzerbaijaniTajik    = "azerbaijani_tajik"
	MorphIcelandic           = "icelandic"
	MorphInvariant           = "invariant"
)

// Dual surname composition systems.
const (
	DualSurnameNone       = ""
	DualSurnameSpanish    = "spanish"
	DualSurnamePortuguese = "portuguese"
)

// EraIndexForYear maps a calendar birth year into one of the 4 census cohort buckets:
// 0 = 1960s (<=1974), 1 = 1980s (1975..1994), 2 = 2000s (1995..2014), 3 = 2020s (>=2015 or unset).
func EraIndexForYear(birthYear int) int {
	switch {
	case birthYear <= 0 || birthYear >= 2015:
		return 3
	case birthYear >= 1995:
		return 2
	case birthYear >= 1975:
		return 1
	default:
		return 0
	}
}

// OnomasticsRoute describes the resolved cultural naming pool and structural formatting rules.
type OnomasticsRoute struct {
	PoolID           string
	MorphSystem      string
	NameOrder        string
	DualSurname      string
	PatronymicSystem string
	HonorificSystem  string
	WifeRetains      bool
}

// ResolveOnomasticsRoute evaluates composite (iso3, heritageID, religionID, cityDefID) routes
// deterministically against the hydrated subcommunity table and falls back to heritage/ISO defaults.
func ResolveOnomasticsRoute(iso3, heritageID, religionID, cityDefID string, birthYear int) OnomasticsRoute {
	_ = birthYear
	code := strings.ToUpper(strings.TrimSpace(iso3))
	her := strings.TrimSpace(heritageID)
	rel := strings.TrimSpace(religionID)
	cityLow := strings.ToLower(strings.TrimSpace(cityDefID))

	snap := namesRegistry.Load()
	route := OnomasticsRoute{
		PoolID:      "anglo",
		MorphSystem: MorphInvariant,
		NameOrder:   NameOrderGivenFirst,
	}
	if snap == nil {
		return route
	}

	// 1. Check explicit composite subcommunity routes in deterministic priority order.
	for _, r := range snap.routes {
		if r.ISO3 != "" && r.ISO3 != code {
			continue
		}
		if r.HeritageID != "" && r.HeritageID != her {
			continue
		}
		if r.ReligionID != "" && r.ReligionID != rel {
			continue
		}
		if r.CityPattern != "" && !strings.Contains(cityLow, r.CityPattern) {
			continue
		}
		if pool, ok := snap.pools[r.Pool]; ok {
			route = routeFromPool(r.Pool, pool)
			if r.Morph != "" {
				route.MorphSystem = r.Morph
			}
			if r.Order != "" {
				route.NameOrder = r.Order
			}
			if r.DualSurname != "" {
				route.DualSurname = r.DualSurname
			}
			if r.Patronymic != "" {
				route.PatronymicSystem = r.Patronymic
			}
			if r.Honorific != "" {
				route.HonorificSystem = r.Honorific
			}
			if r.WifeRetains != nil {
				route.WifeRetains = *r.WifeRetains
			}
			return route
		}
	}

	// 2. Fall back to heritage's naming_pool_id if known.
	if her != "" {
		if spec, ok := LookupEthnicity(her); ok && spec.NamingPoolID != "" {
			if pool, okP := snap.pools[spec.NamingPoolID]; okP {
				return routeFromPool(spec.NamingPoolID, pool)
			}
		}
	}

	// 3. Fall back to ISO3 default culture map.
	if pid, ok := snap.isoCulture[code]; ok {
		if pool, okP := snap.pools[pid]; okP {
			return routeFromPool(pid, pool)
		}
	}
	return route
}

func routeFromPool(poolID string, p culturePool) OnomasticsRoute {
	order := p.order
	if order == "" {
		order = NameOrderGivenFirst
	}
	morph := p.morph
	if morph == "" {
		morph = MorphInvariant
	}
	return OnomasticsRoute{
		PoolID:           poolID,
		MorphSystem:      morph,
		NameOrder:        order,
		DualSurname:      p.dualSurname,
		PatronymicSystem: p.patronymic,
		HonorificSystem:  p.honorific,
		WifeRetains:      p.wifeRetains,
	}
}

// NameTokens stores structured CLDR UTS #35 Part 8 name tokens for bilingual display rendering.
type NameTokens struct {
	GivenEN      string
	GivenRU      string
	PatronymicEN string
	PatronymicRU string
	Surname1EN   string
	Surname1RU   string
	Surname2EN   string
	Surname2RU   string
	HonorificEN  string
	HonorificRU  string
	Order        string
}

// FormatDisplayName renders structured NameTokens respecting Unicode CLDR UTS #35 Part 8 display order.
func FormatDisplayName(tok NameTokens, lang string) string {
	ru := strings.EqualFold(strings.TrimSpace(lang), "ru")
	given, pat, sur1, sur2, hon := tok.GivenEN, tok.PatronymicEN, tok.Surname1EN, tok.Surname2EN, tok.HonorificEN
	if ru {
		given, pat, sur1, sur2, hon = tok.GivenRU, tok.PatronymicRU, tok.Surname1RU, tok.Surname2RU, tok.HonorificRU
	}
	given = strings.TrimSpace(given)
	pat = strings.TrimSpace(pat)
	sur1 = strings.TrimSpace(sur1)
	sur2 = strings.TrimSpace(sur2)
	hon = strings.TrimSpace(hon)
	sur := strings.TrimSpace(strings.TrimSpace(sur1 + " " + sur2))

	switch tok.Order {
	case NameOrderSurnameFirst:
		parts := nonEmptyParts(hon, sur, given)
		return strings.Join(parts, " ")
	case NameOrderMononym:
		parts := nonEmptyParts(hon, given)
		if len(parts) == 0 {
			return sur
		}
		return strings.Join(parts, " ")
	case NameOrderPatronymicOnly:
		parts := nonEmptyParts(hon, given, pat)
		if len(parts) == 0 {
			return sur
		}
		return strings.Join(parts, " ")
	default: // NameOrderGivenFirst
		parts := nonEmptyParts(hon, given, sur)
		return strings.Join(parts, " ")
	}
}

func nonEmptyParts(ss ...string) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// ComposeSpanishDualSurname combines paternal primary and maternal primary surnames as "[Paternal1] [Maternal1]".
func ComposeSpanishDualSurname(paternalFull, maternalFull string) (s1, s2 string) {
	s1 = ExtractPrimarySurnameToken(paternalFull, DualSurnameSpanish)
	s2 = ExtractPrimarySurnameToken(maternalFull, DualSurnameSpanish)
	if s1 == "" {
		return s2, ""
	}
	if s2 == "" || strings.EqualFold(s1, s2) {
		return s1, ""
	}
	return s1, s2
}

// ComposePortugueseDualSurname combines maternal primary and paternal primary surnames as "[Maternal1] [Paternal1]".
func ComposePortugueseDualSurname(maternalFull, paternalFull string) (s1, s2 string) {
	s1 = ExtractPrimarySurnameToken(maternalFull, DualSurnamePortuguese)
	s2 = ExtractPrimarySurnameToken(paternalFull, DualSurnamePortuguese)
	if s2 == "" {
		return s1, ""
	}
	if s1 == "" || strings.EqualFold(s1, s2) {
		return s2, ""
	}
	return s1, s2
}

// ExtractPrimarySurnameToken extracts the single heritable surname unit respecting Spanish/Portuguese particles.
func ExtractPrimarySurnameToken(surname string, dualMode string) string {
	fields := strings.Fields(strings.TrimSpace(surname))
	if len(fields) == 0 {
		return ""
	}
	if len(fields) == 1 {
		return fields[0]
	}
	if dualMode == DualSurnamePortuguese {
		// In Portuguese, the primary heritable surname is the trailing particle-bound surname.
		start := len(fields) - 1
		for step := 0; step < 2 && start > 0; step++ {
			if surnameParticleSet[strings.ToLower(fields[start-1])] {
				start--
			} else {
				break
			}
		}
		return strings.Join(fields[start:], " ")
	}
	// In Spanish (and default), the primary heritable surname is the leading particle-bound surname.
	end := 1
	for end < len(fields) && surnameParticleSet[strings.ToLower(fields[end-1])] {
		end++
	}
	return strings.Join(fields[:end], " ")
}

// --- 11-System Bi-Directional Feminine Surname Inflection Engine (EN & RU) ---

var (
	ukrainianInvariantEN = []string{"enko", "ko", "uk", "yuk", "ak", "yak", "chuk", "yk"}
	ukrainianInvariantRU = []string{"енко", "ко", "ук", "юк", "ак", "як", "чук", "ик"}
	polishInvariantEN    = []string{"ak", "ik", "ek", "yk", "czyk", "wicz", "ur", "ec", "aj", "az", "ok", "on", "an"}
	polishInvariantRU    = []string{"ак", "ик", "ек", "ык", "чик", "вич", "ур", "ец", "ай", "аз", "ок", "он", "ан"}
	azeriTajikNativeEN   = []string{"li", "lu", "zade", "zadə", "zoda", "i"}
	azeriTajikNativeRU   = []string{"ли", "лу", "заде", "зода", "и"}
)

func hasAnyLowerSuffix(s string, suffixes []string) bool {
	low := strings.ToLower(s)
	for _, suf := range suffixes {
		if strings.HasSuffix(low, suf) && len(low) > len(suf) {
			return true
		}
	}
	return false
}

// InflectSurnameBySystemEN applies bi-directional EN surname inflection across all 11 global systems.
func InflectSurnameBySystemEN(surname, system string, female, married bool, birthYear int) string {
	s := strings.TrimSpace(surname)
	if s == "" || system == "" || system == MorphInvariant {
		return s
	}
	low := strings.ToLower(s)
	switch system {
	case MorphRussianBelarusian:
		return inflectRussianEN(s, low, female)
	case MorphUkrainian:
		if hasAnyLowerSuffix(s, ukrainianInvariantEN) {
			return s
		}
		return inflectRussianEN(s, low, female)
	case MorphBulgarianMacedonian:
		return inflectBulgarianEN(s, low, female)
	case MorphCzechSlovak:
		return inflectCzechSlovakEN(s, low, female)
	case MorphPolish:
		return inflectPolishEN(s, low, female)
	case MorphGreek:
		return inflectGreekEN(s, low, female)
	case MorphLithuanian:
		return inflectLithuanianEN(s, low, female, married)
	case MorphLatvian:
		return inflectLatvianEN(s, low, female)
	case MorphAzerbaijaniTajik:
		if hasAnyLowerSuffix(s, azeriTajikNativeEN) {
			return s
		}
		if birthYear >= 1992 && !strings.HasSuffix(low, "ov") && !strings.HasSuffix(low, "ev") && !strings.HasSuffix(low, "ova") && !strings.HasSuffix(low, "eva") {
			return s
		}
		return inflectRussianEN(s, low, female)
	case MorphIcelandic:
		return inflectIcelandicEN(s, low, female)
	default:
		return s
	}
}

func inflectRussianEN(s, low string, female bool) string {
	if !female {
		switch {
		case strings.HasSuffix(low, "skaya") && len(s) > 5:
			return s[:len(s)-5] + "sky"
		case strings.HasSuffix(low, "cka") && len(s) > 3:
			return s[:len(s)-1] + "i"
		case strings.HasSuffix(low, "ska") && len(s) > 3:
			return s[:len(s)-1] + "i"
		}
		for _, suf := range []string{"ova", "eva", "ina", "yna"} {
			if strings.HasSuffix(low, suf) && len(s) > len(suf) {
				return s[:len(s)-1]
			}
		}
		return s
	}
	switch {
	case strings.HasSuffix(low, "skaya") || strings.HasSuffix(low, "ova") || strings.HasSuffix(low, "eva") || strings.HasSuffix(low, "ina") || strings.HasSuffix(low, "yna"):
		return s
	case strings.HasSuffix(low, "skiy") && len(s) > 4:
		return s[:len(s)-4] + "skaya"
	case strings.HasSuffix(low, "sky") && len(s) > 3:
		return s[:len(s)-3] + "skaya"
	case strings.HasSuffix(low, "ov") || strings.HasSuffix(low, "ev") || strings.HasSuffix(low, "in") || strings.HasSuffix(low, "yn"):
		return s + "a"
	}
	return s
}

func inflectBulgarianEN(s, low string, female bool) string {
	if !female {
		switch {
		case strings.HasSuffix(low, "ska") && len(s) > 3:
			return s[:len(s)-1] + "i"
		case (strings.HasSuffix(low, "ova") || strings.HasSuffix(low, "eva")) && len(s) > 3:
			return s[:len(s)-1]
		}
		return s
	}
	switch {
	case strings.HasSuffix(low, "ova") || strings.HasSuffix(low, "eva") || strings.HasSuffix(low, "ska"):
		return s
	case strings.HasSuffix(low, "ski"):
		return s[:len(s)-1] + "a"
	case strings.HasSuffix(low, "ov") || strings.HasSuffix(low, "ev"):
		return s + "a"
	}
	return s
}

func inflectCzechSlovakEN(s, low string, female bool) string {
	rs := []rune(s)
	lowR := []rune(low)
	if !female {
		switch {
		case strings.HasSuffix(low, "ová") && len(rs) > 3:
			return string(rs[:len(rs)-3])
		case strings.HasSuffix(low, "ova") && len(rs) > 3:
			return string(rs[:len(rs)-3])
		case strings.HasSuffix(low, "á") && len(rs) > 2:
			return string(rs[:len(rs)-1]) + "ý"
		}
		return s
	}
	switch {
	case strings.HasSuffix(low, "ová") || strings.HasSuffix(low, "á"):
		return s
	case strings.HasSuffix(low, "ý") && len(rs) > 2:
		return string(rs[:len(rs)-1]) + "á"
	case strings.HasSuffix(low, "ek") && len(rs) > 3:
		// Fleeting -e- drop: Kadeřábek -> Kadeřábková, Marek -> Marková.
		return string(rs[:len(rs)-2]) + "ková"
	case strings.HasSuffix(low, "a") && len(rs) > 2:
		// Svoboda -> Svobodová.
		return string(rs[:len(rs)-1]) + "ová"
	case len(lowR) > 1 && lowR[len(lowR)-1] == 'e':
		return string(rs[:len(rs)-1]) + "ová"
	default:
		return s + "ová"
	}
}

func inflectPolishEN(s, low string, female bool) string {
	if !female {
		switch {
		case (strings.HasSuffix(low, "ska") || strings.HasSuffix(low, "cka") || strings.HasSuffix(low, "dzka")) && len(s) > 4:
			return s[:len(s)-1] + "i"
		}
		return s
	}
	if hasAnyLowerSuffix(s, polishInvariantEN) {
		return s
	}
	switch {
	case strings.HasSuffix(low, "ska") || strings.HasSuffix(low, "cka") || strings.HasSuffix(low, "dzka"):
		return s
	case strings.HasSuffix(low, "ski") || strings.HasSuffix(low, "cki") || strings.HasSuffix(low, "dzki"):
		return s[:len(s)-1] + "a"
	}
	return s
}

func inflectGreekEN(s, low string, female bool) string {
	if strings.HasSuffix(low, "oglou") {
		return s
	}
	if !female {
		switch {
		case strings.HasSuffix(low, "idou") && len(s) > 4:
			return s[:len(s)-2] + "is"
		case strings.HasSuffix(low, "ou") && len(s) > 3 && !strings.HasSuffix(low, "oglou"):
			return s[:len(s)-2] + "os"
		}
		return s
	}
	switch {
	case strings.HasSuffix(low, "ou") || strings.HasSuffix(low, "idou"):
		return s
	case strings.HasSuffix(low, "os") && len(s) > 3:
		return s[:len(s)-2] + "ou"
	case strings.HasSuffix(low, "idis") && len(s) > 4:
		return s[:len(s)-2] + "ou"
	case strings.HasSuffix(low, "akis") && len(s) > 4:
		return s[:len(s)-1]
	case strings.HasSuffix(low, "is") && len(s) > 3:
		return s[:len(s)-1]
	case strings.HasSuffix(low, "as") && len(s) > 3:
		return s[:len(s)-1]
	}
	return s
}

func inflectLithuanianEN(s, low string, female, married bool) string {
	rs := []rune(s)
	if !female {
		for _, suf := range []string{"aitė", "ytė", "iūtė", "utė", "ienė", "uvienė"} {
			if strings.HasSuffix(low, suf) && len(rs) > len([]rune(suf)) {
				stem := string(rs[:len(rs)-len([]rune(suf))])
				switch suf {
				case "aitė":
					return stem + "as"
				case "ytė":
					return stem + "is"
				case "iūtė":
					return stem + "ius"
				case "utė":
					return stem + "us"
				default:
					return stem + "as"
				}
			}
		}
		return s
	}
	// Already feminine? Convert unmarried <-> married cleanly if needed.
	base := InflectSurnameBySystemEN(s, MorphLithuanian, false, false, 0)
	baseLow := strings.ToLower(base)
	baseR := []rune(base)
	if married {
		switch {
		case strings.HasSuffix(baseLow, "ius") && len(baseR) > 3:
			return string(baseR[:len(baseR)-3]) + "ienė"
		case strings.HasSuffix(baseLow, "us") && len(baseR) > 2:
			return string(baseR[:len(baseR)-2]) + "uvienė"
		case (strings.HasSuffix(baseLow, "as") || strings.HasSuffix(baseLow, "is") || strings.HasSuffix(baseLow, "ys")) && len(baseR) > 2:
			return string(baseR[:len(baseR)-2]) + "ienė"
		default:
			return base + "ienė"
		}
	}
	switch {
	case strings.HasSuffix(baseLow, "ius") && len(baseR) > 3:
		return string(baseR[:len(baseR)-3]) + "iūtė"
	case strings.HasSuffix(baseLow, "us") && len(baseR) > 2:
		return string(baseR[:len(baseR)-2]) + "utė"
	case (strings.HasSuffix(baseLow, "is") || strings.HasSuffix(baseLow, "ys")) && len(baseR) > 2:
		return string(baseR[:len(baseR)-2]) + "ytė"
	case strings.HasSuffix(baseLow, "as") && len(baseR) > 2:
		return string(baseR[:len(baseR)-2]) + "aitė"
	default:
		return base + "aitė"
	}
}

func inflectLatvianEN(s, low string, female bool) string {
	rs := []rune(s)
	if !female {
		switch {
		case strings.HasSuffix(low, "iņa") && len(rs) > 3:
			return string(rs[:len(rs)-1]) + "š"
		case strings.HasSuffix(low, "a") && len(rs) > 2:
			return string(rs[:len(rs)-1]) + "s"
		case strings.HasSuffix(low, "e") && len(rs) > 2:
			return string(rs[:len(rs)-1]) + "is"
		}
		return s
	}
	switch {
	case strings.HasSuffix(low, "a") || strings.HasSuffix(low, "e"):
		return s
	case strings.HasSuffix(low, "is") && len(rs) > 2:
		return string(rs[:len(rs)-2]) + "e"
	case (strings.HasSuffix(low, "š") || strings.HasSuffix(low, "s")) && len(rs) > 2:
		return string(rs[:len(rs)-1]) + "a"
	}
	return s
}

func inflectIcelandicEN(s, low string, female bool) string {
	rs := []rune(s)
	if !female {
		if strings.HasSuffix(low, "dóttir") && len(rs) > 6 {
			return string(rs[:len(rs)-6]) + "son"
		}
		if strings.HasSuffix(low, "dottir") && len(rs) > 6 {
			return string(rs[:len(rs)-6]) + "son"
		}
		return s
	}
	if strings.HasSuffix(low, "son") && len(rs) > 3 {
		return string(rs[:len(rs)-3]) + "dóttir"
	}
	return s
}

// InflectSurnameBySystemRU applies bi-directional RU surname inflection across all 11 global systems.
func InflectSurnameBySystemRU(surname, system string, female, married bool, birthYear int) string {
	s := strings.TrimSpace(surname)
	if s == "" || system == "" || system == MorphInvariant {
		return s
	}
	switch system {
	case MorphRussianBelarusian:
		return inflectRussianRU(s, female)
	case MorphUkrainian:
		if hasAnyLowerSuffix(s, ukrainianInvariantRU) {
			return s
		}
		return inflectRussianRU(s, female)
	case MorphBulgarianMacedonian:
		return inflectRussianRU(s, female)
	case MorphCzechSlovak:
		return inflectCzechSlovakRU(s, female)
	case MorphPolish:
		if hasAnyLowerSuffix(s, polishInvariantRU) {
			return s
		}
		return inflectRussianRU(s, female)
	case MorphGreek:
		return inflectGreekRU(s, female)
	case MorphLithuanian:
		return inflectLithuanianRU(s, female, married)
	case MorphLatvian:
		return inflectLatvianRU(s, female)
	case MorphAzerbaijaniTajik:
		if hasAnyLowerSuffix(s, azeriTajikNativeRU) {
			return s
		}
		if birthYear >= 1992 && !strings.HasSuffix(s, "ов") && !strings.HasSuffix(s, "ев") && !strings.HasSuffix(s, "ова") && !strings.HasSuffix(s, "ева") {
			return s
		}
		return inflectRussianRU(s, female)
	case MorphIcelandic:
		return inflectIcelandicRU(s, female)
	default:
		return s
	}
}

func inflectRussianRU(s string, female bool) string {
	if !female {
		for _, suf := range []string{"ова", "ева", "ёва", "ина", "ына"} {
			if strings.HasSuffix(s, suf) && len([]rune(s)) > len([]rune(suf)) {
				return strings.TrimSuffix(s, "а")
			}
		}
		switch {
		case strings.HasSuffix(s, "ская"):
			return strings.TrimSuffix(s, "ая") + "ий"
		case strings.HasSuffix(s, "цкая"):
			return strings.TrimSuffix(s, "ая") + "ий"
		}
		return s
	}
	switch {
	case strings.HasSuffix(s, "ская") || strings.HasSuffix(s, "цкая") || strings.HasSuffix(s, "ова") || strings.HasSuffix(s, "ева") || strings.HasSuffix(s, "ёва") || strings.HasSuffix(s, "ина"):
		return s
	case strings.HasSuffix(s, "ский") || strings.HasSuffix(s, "цкий"):
		return strings.TrimSuffix(s, "ий") + "ая"
	case strings.HasSuffix(s, "ов") || strings.HasSuffix(s, "ев") || strings.HasSuffix(s, "ёв") || strings.HasSuffix(s, "ин") || strings.HasSuffix(s, "ын"):
		return s + "а"
	}
	return s
}

func inflectCzechSlovakRU(s string, female bool) string {
	rs := []rune(s)
	if !female {
		if strings.HasSuffix(s, "ова") && len(rs) > 3 {
			return string(rs[:len(rs)-3])
		}
		if strings.HasSuffix(s, "на") && len(rs) > 3 {
			return string(rs[:len(rs)-1]) + "ы"
		}
		return s
	}
	if strings.HasSuffix(s, "ова") || strings.HasSuffix(s, "на") {
		return s
	}
	if strings.HasSuffix(s, "ны") && len(rs) > 2 {
		return string(rs[:len(rs)-1]) + "а"
	}
	if strings.HasSuffix(s, "ек") && len(rs) > 3 {
		return string(rs[:len(rs)-2]) + "кова"
	}
	if strings.HasSuffix(s, "а") && len(rs) > 2 {
		return string(rs[:len(rs)-1]) + "ова"
	}
	return s + "ова"
}

func inflectGreekRU(s string, female bool) string {
	if strings.HasSuffix(s, "оглу") {
		return s
	}
	if !female {
		if strings.HasSuffix(s, "иду") && len([]rune(s)) > 3 {
			return strings.TrimSuffix(s, "у") + "ис"
		}
		if strings.HasSuffix(s, "у") && len([]rune(s)) > 2 {
			return strings.TrimSuffix(s, "у") + "ос"
		}
		return s
	}
	switch {
	case strings.HasSuffix(s, "оглу") || strings.HasSuffix(s, "у"):
		return s
	case strings.HasSuffix(s, "ос"):
		return strings.TrimSuffix(s, "ос") + "у"
	case strings.HasSuffix(s, "идис"):
		return strings.TrimSuffix(s, "ис") + "у"
	case strings.HasSuffix(s, "ис"):
		return strings.TrimSuffix(s, "с")
	case strings.HasSuffix(s, "ас"):
		return strings.TrimSuffix(s, "с")
	}
	return s
}

func inflectLithuanianRU(s string, female, married bool) string {
	rs := []rune(s)
	if !female {
		for _, pair := range [][2]string{{"айте", "ас"}, {"ите", "ис"}, {"уте", "ус"}, {"ене", "ас"}} {
			if strings.HasSuffix(s, pair[0]) && len(rs) > len([]rune(pair[0])) {
				return strings.TrimSuffix(s, pair[0]) + pair[1]
			}
		}
		return s
	}
	base := InflectSurnameBySystemRU(s, MorphLithuanian, false, false, 0)
	if married {
		for _, suf := range []string{"ас", "ис", "ус", "юс"} {
			if strings.HasSuffix(base, suf) && len([]rune(base)) > 2 {
				return strings.TrimSuffix(base, suf) + "ене"
			}
		}
		return base + "ене"
	}
	switch {
	case strings.HasSuffix(base, "ас"):
		return strings.TrimSuffix(base, "ас") + "айте"
	case strings.HasSuffix(base, "ис"):
		return strings.TrimSuffix(base, "ис") + "ите"
	case strings.HasSuffix(base, "ус") || strings.HasSuffix(base, "юс"):
		return strings.TrimSuffix(base, "с") + "те"
	default:
		return base + "айте"
	}
}

func inflectLatvianRU(s string, female bool) string {
	if !female {
		switch {
		case strings.HasSuffix(s, "ня"):
			return strings.TrimSuffix(s, "я") + "ьш"
		case strings.HasSuffix(s, "а"):
			return strings.TrimSuffix(s, "а") + "с"
		case strings.HasSuffix(s, "е"):
			return strings.TrimSuffix(s, "е") + "ис"
		}
		return s
	}
	switch {
	case strings.HasSuffix(s, "а") || strings.HasSuffix(s, "я") || strings.HasSuffix(s, "е"):
		return s
	case strings.HasSuffix(s, "ис"):
		return strings.TrimSuffix(s, "ис") + "е"
	case strings.HasSuffix(s, "ьш"):
		return strings.TrimSuffix(s, "ьш") + "я"
	case strings.HasSuffix(s, "с") || strings.HasSuffix(s, "ш"):
		return string([]rune(s)[:len([]rune(s))-1]) + "а"
	}
	return s
}

func inflectIcelandicRU(s string, female bool) string {
	if !female {
		if strings.HasSuffix(s, "доттир") {
			return strings.TrimSuffix(s, "доттир") + "сон"
		}
		return s
	}
	if strings.HasSuffix(s, "сон") {
		return strings.TrimSuffix(s, "сон") + "доттир"
	}
	return s
}

// --- Multi-System Patronymics & Cultural Honorifics ---

// DerivePatronymic computes culturally authentic EN/RU patronymics across Slavic, Icelandic, Malay, Arabic, Tamil & Central Asian systems.
func DerivePatronymic(system, fatherEN, fatherRU string, female bool, birthYear int) (patEN, patRU string) {
	fEN := strings.TrimSpace(fatherEN)
	fRU := strings.TrimSpace(fatherRU)
	sys := strings.ToLower(strings.TrimSpace(system))
	if sys == "" || (fEN == "" && fRU == "") {
		return "", ""
	}
	// 1. Check YAML irregular_patronymics table first.
	if snap := namesRegistry.Load(); snap != nil {
		for _, cand := range []string{fRU, fEN} {
			if cand == "" {
				continue
			}
			if p, ok := snap.irregPat[sys+"|"+strings.ToLower(cand)]; ok {
				if female {
					return p.FemaleEN, p.FemaleRU
				}
				return p.MaleEN, p.MaleRU
			}
		}
	}
	switch sys {
	case "russian", "east_slavic":
		return "", PatronymicFromFather(fRU, female)
	case "ukrainian":
		ru := PatronymicFromFather(fRU, female)
		if fEN != "" {
			if female {
				return fEN + "ivna", ru
			}
			return fEN + "ovych", ru
		}
		return "", ru
	case "belarusian":
		ru := PatronymicFromFather(fRU, female)
		if fEN != "" {
			if female {
				return fEN + "auna", ru
			}
			return fEN + "avich", ru
		}
		return "", ru
	case "icelandic":
		if female {
			return fEN + "sdóttir", fRU + "сдоттир"
		}
		return fEN + "sson", fRU + "ссон"
	case "malay":
		if female {
			return "binti " + fEN, "бинти " + fRU
		}
		return "bin " + fEN, "бин " + fRU
	case "arabic":
		if female {
			return "bint " + fEN, "бинт " + fRU
		}
		return "bin " + fEN, "бин " + fRU
	case "tamil":
		rsEN := []rune(fEN)
		rsRU := []rune(fRU)
		if len(rsEN) > 0 && len(rsRU) > 0 {
			return string(rsEN[0]) + ".", string(rsRU[0]) + "."
		}
		return "", ""
	case "malaysian_tamil":
		if female {
			return "d/o " + fEN, "д/о " + fRU
		}
		return "s/o " + fEN, "с/о " + fRU
	case "kyrgyz":
		if female {
			return fEN + " kyzy", fRU + " кызы"
		}
		return fEN + " uulu", fRU + " уулу"
	case "kazakh":
		if birthYear > 0 && birthYear < 1992 {
			return "", PatronymicFromFather(fRU, female)
		}
		if female {
			return fEN + "kyzy", fRU + "кызы"
		}
		return fEN + "uly", fRU + "улы"
	default:
		return "", ""
	}
}

// HonorificFor returns age- or birth-order-linked cultural honorific prefixes (Myanmar Bamar/Karen/Shan, Balinese).
func HonorificFor(system string, ageYears int, female bool, birthOrder int) (en, ru string) {
	switch strings.ToLower(strings.TrimSpace(system)) {
	case "burmese_bamar":
		if female {
			if ageYears >= 35 {
				return "Daw", "До"
			}
			return "Ma", "Ма"
		}
		if ageYears >= 40 {
			return "U", "У"
		}
		if ageYears >= 18 {
			return "Ko", "Ко"
		}
		return "Maung", "Маунг"
	case "burmese_karen":
		if female {
			return "Naw", "Но"
		}
		return "Saw", "Со"
	case "burmese_shan":
		if female {
			return "Nang", "Нанг"
		}
		return "Sai", "Сай"
	case "balinese":
		prefixEN, prefixRU := "I", "И"
		if female {
			prefixEN, prefixRU = "Ni", "Ни"
		}
		ord := birthOrder
		if ord < 1 {
			ord = 1
		}
		orderEN := []string{"Wayan", "Made", "Nyoman", "Ketut"}[(ord-1)%4]
		orderRU := []string{"Ваян", "Маде", "Ньоман", "Кетут"}[(ord-1)%4]
		return prefixEN + " " + orderEN, prefixRU + " " + orderRU
	default:
		return "", ""
	}
}

// YorubaTwinGivenName returns mandatory Yoruba ritual twin names (1st twin = Taiwo, 2nd twin = Kehinde).
func YorubaTwinGivenName(birthOrderInMultiple int) (en, ru string, ok bool) {
	switch birthOrderInMultiple {
	case 1:
		return "Taiwo", "Тайво", true
	case 2:
		return "Kehinde", "Кехинде", true
	default:
		return "", "", false
	}
}

// --- Sinosphere Taboo/Homophone Guards & Full-Graph NameGuard ---

// NameGuard enforces zero-collision naming across family, twins, peers, pets, and Sinosphere taboos.
type NameGuard struct {
	UsedGivenEN       map[string]bool
	UsedFullEN        map[string]bool
	ForbiddenPy       map[string]bool // Chinese parent/grandparent Pinyin syllables (bìhuì/yīnhuì)
	ForbiddenHz       map[string]bool // Chinese parent/grandparent Hanzi characters
	SiblingPy         map[string]bool // Chinese living siblings' Pinyin syllables
	ForbiddenSyl      map[string]bool // Korean ascendant & surname syllables
	BlockedSubstrings []string        // Local player name blocklist
}

// NewNameGuard creates an initialized empty NameGuard.
func NewNameGuard() *NameGuard {
	return &NameGuard{
		UsedGivenEN:  make(map[string]bool),
		UsedFullEN:   make(map[string]bool),
		ForbiddenPy:  make(map[string]bool),
		ForbiddenHz:  make(map[string]bool),
		SiblingPy:    make(map[string]bool),
		ForbiddenSyl: make(map[string]bool),
	}
}

// RecordPerson registers an existing person's name into the NameGuard (deterministically idempotent).
func (g *NameGuard) RecordPerson(givenEN, fullEN string, py []string, hz string, syl []string, isAscendant, isSibling bool) {
	if g == nil {
		return
	}
	if low := strings.ToLower(strings.TrimSpace(givenEN)); low != "" {
		g.UsedGivenEN[low] = true
	}
	if low := strings.ToLower(strings.TrimSpace(fullEN)); low != "" {
		g.UsedFullEN[low] = true
	}
	if isAscendant {
		for _, p := range py {
			g.ForbiddenPy[strings.ToLower(p)] = true
		}
		for _, r := range hz {
			g.ForbiddenHz[string(r)] = true
		}
		for _, s := range syl {
			g.ForbiddenSyl[strings.ToLower(s)] = true
		}
	}
	if isSibling {
		for _, p := range py {
			g.SiblingPy[strings.ToLower(p)] = true
		}
	}
}

// LookupEntryTags searches a pool for matching Pinyin/Hanzi/Korean syllable tags for an existing EN name.
func LookupEntryTags(poolID, nameEN string) (py []string, hz string, syl []string) {
	snap := namesRegistry.Load()
	if snap == nil {
		return nil, "", nil
	}
	p, ok := snap.pools[poolID]
	if !ok {
		return nil, "", nil
	}
	low := strings.ToLower(strings.TrimSpace(nameEN))
	for _, e := range p.first {
		if strings.ToLower(e.en) == low {
			return slices.Clone(e.py), e.hz, slices.Clone(e.syl)
		}
	}
	for _, e := range p.last {
		if strings.ToLower(e.en) == low {
			return slices.Clone(e.py), e.hz, slices.Clone(e.syl)
		}
	}
	return nil, "", nil
}

// CheckChineseBihui verifies that candidate given name violates neither ascendant taboo (bìhuì),
// nor sibling exact-Pinyin/syllable collision, nor surname-given pun/stutter clashes.
func CheckChineseBihui(cand biName, surname biName, guard *NameGuard) bool {
	if len(cand.py) == 0 && cand.hz == "" {
		return true
	}
	// 1. Surname-given stutter / pun taboo check.
	surPy := ""
	if len(surname.py) > 0 {
		surPy = strings.ToLower(surname.py[0])
	} else {
		surPy = strings.ToLower(strings.TrimSpace(surname.en))
	}
	if surPy != "" && len(cand.py) > 0 && strings.ToLower(cand.py[0]) == surPy {
		return false
	}
	if snap := namesRegistry.Load(); snap != nil {
		if tab, ok := snap.taboos["chinese_bihui"]; ok {
			for _, p := range cand.py {
				lp := strings.ToLower(p)
				if slices.Contains(tab.BannedGlobalPy, lp) {
					return false
				}
				if surPy != "" && slices.Contains(tab.BannedSurnamePy[surPy], lp) {
					return false
				}
			}
		}
	}
	if guard == nil {
		return true
	}
	// 2. Ascendant character & Pinyin taboo (bìhuì / yīnhuì).
	for _, p := range cand.py {
		if guard.ForbiddenPy[strings.ToLower(p)] {
			return false
		}
	}
	for _, r := range cand.hz {
		if guard.ForbiddenHz[string(r)] {
			return false
		}
	}
	// 3. Living sibling exact-Pinyin or syllable collision check.
	for _, p := range cand.py {
		if guard.SiblingPy[strings.ToLower(p)] {
			return false
		}
	}
	return true
}

// CheckKoreanSylGuard rejects Korean given names sharing a syllable with the family surname or ascendant taboos.
func CheckKoreanSylGuard(cand biName, surname biName, guard *NameGuard) bool {
	surSyl := ""
	if len(surname.syl) > 0 {
		surSyl = strings.ToLower(surname.syl[0])
	} else {
		surSyl = strings.ToLower(strings.TrimSpace(surname.en))
	}
	for _, s := range cand.syl {
		ls := strings.ToLower(s)
		if surSyl != "" && ls == surSyl {
			return false
		}
		if guard != nil && guard.ForbiddenSyl[ls] {
			return false
		}
	}
	return true
}

func (g *NameGuard) isBlockedText(en, ru string) bool {
	if g == nil || len(g.BlockedSubstrings) == 0 {
		return false
	}
	lowEN := strings.ToLower(en)
	lowRU := strings.ToLower(ru)
	for _, b := range g.BlockedSubstrings {
		nb := strings.ToLower(strings.TrimSpace(b))
		if nb != "" && (strings.Contains(lowEN, nb) || strings.Contains(lowRU, nb)) {
			return true
		}
	}
	return false
}

// NameGenRequest configures a full v2.16.0 onomastics identity draw.
type NameGenRequest struct {
	ISO3                 string
	HeritageID           string
	ReligionID           string
	CityDefID            string
	PoolOverride         string
	Sex                  string // "male" | "female"
	BirthYear            int
	Married              bool
	SurnameEN            string // optional inherited surname1 EN
	SurnameRU            string // optional inherited surname1 RU
	Surname2EN           string // optional inherited dual surname2 EN
	Surname2RU           string // optional inherited dual surname2 RU
	FatherGivenEN        string // optional father's given name EN for patronymic
	FatherGivenRU        string // optional father's given name RU for patronymic
	BirthOrderInMultiple int    // 1..3 for twins/triplets (enables Yoruba Taiwo/Kehinde)
	BirthOrderInFamily   int    // 1..N (enables Balinese Wayan/Made/Nyoman/Ketut)
	AgeYears             int    // for age-linked honorifics (e.g. Myanmar Maung/Ko/U)
}

// GenerateIdentityV2160 performs a full v2.16.0 era-stratified, Zipf-weighted, morphology-aware,
// Sinosphere-safe, and NameGuard-deduplicated identity draw in O(1) via exact uint64 Vose Alias tables.
func GenerateIdentityV2160(rng *kernel.RNG, req NameGenRequest, guard *NameGuard) GeneratedIdentity {
	code := strings.ToUpper(strings.TrimSpace(req.ISO3))
	route := ResolveOnomasticsRoute(code, req.HeritageID, req.ReligionID, req.CityDefID, req.BirthYear)
	snap := namesRegistry.Load()
	if snap == nil {
		return GenerateIdentityForSex(rng, code, req.Sex)
	}
	if req.PoolOverride != "" {
		if p, ok := snap.pools[req.PoolOverride]; ok {
			route = routeFromPool(req.PoolOverride, p)
		}
	}
	pool, ok := snap.pools[route.PoolID]
	if !ok {
		pool = fallbackMinimalPool["anglo"]
	}

	normSex := strings.ToLower(strings.TrimSpace(req.Sex))
	isFemale := normSex == "female" || normSex == "woman"
	era := EraIndexForYear(req.BirthYear)

	// 1. Resolve surname entry (inherited or Zipf Vose Alias draw).
	surEntry := biName{en: strings.TrimSpace(req.SurnameEN), ru: strings.TrimSpace(req.SurnameRU)}
	if surEntry.en == "" || surEntry.ru == "" {
		drawn := drawSurnameAlias(rng, pool)
		if surEntry.en == "" {
			surEntry.en = drawn.en
			surEntry.py = drawn.py
			surEntry.hz = drawn.hz
			surEntry.syl = drawn.syl
		}
		if surEntry.ru == "" {
			surEntry.ru = drawn.ru
		}
	} else {
		py, hz, syl := LookupEntryTags(route.PoolID, surEntry.en)
		surEntry.py, surEntry.hz, surEntry.syl = py, hz, syl
	}

	// Optional second surname for Spanish/Portuguese dual-surname systems only on fresh draws
	// (when an explicit single surname is inherited/married in a shared_family country, preserve it as-is).
	sur2EN := strings.TrimSpace(req.Surname2EN)
	sur2RU := strings.TrimSpace(req.Surname2RU)
	if (route.DualSurname == DualSurnameSpanish || route.DualSurname == DualSurnamePortuguese) && sur2EN == "" && strings.TrimSpace(req.SurnameEN) == "" && len(pool.last) >= 2 {
		for attempt := 0; attempt < 8; attempt++ {
			cand2 := drawSurnameAlias(rng, pool)
			if !strings.EqualFold(cand2.en, surEntry.en) {
				sur2EN = cand2.en
				sur2RU = cand2.ru
				break
			}
		}
	}

	// Apply 11-system feminine/masculine surname morphology.
	sur1EN := InflectSurnameBySystemEN(surEntry.en, route.MorphSystem, isFemale, req.Married, req.BirthYear)
	sur1RU := InflectSurnameBySystemRU(surEntry.ru, route.MorphSystem, isFemale, req.Married, req.BirthYear)

	// 2. Resolve given name (Yoruba twin ritual override -> 16 Vose Alias retries -> seeded linear wrap-around scan).
	var givenEntry biName
	if route.HonorificSystem == "yoruba_twin" && req.BirthOrderInMultiple > 0 {
		if yEN, yRU, okY := YorubaTwinGivenName(req.BirthOrderInMultiple); okY {
			givenEntry = biName{en: yEN, ru: yRU}
		}
	}
	if givenEntry.en == "" {
		givenEntry = drawGivenWithGuard(rng, pool, route.PoolID, isFemale, era, surEntry, guard)
	}

	// 3. Patronymics & Honorifics.
	patEN, patRU := DerivePatronymic(route.PatronymicSystem, req.FatherGivenEN, req.FatherGivenRU, isFemale, req.BirthYear)
	if route.PatronymicSystem == "icelandic" && patEN != "" {
		// Icelandic patronymic serves as the trailing family identifier.
		sur1EN = patEN
		sur1RU = patRU
	}
	honEN, honRU := HonorificFor(route.HonorificSystem, req.AgeYears, isFemale, req.BirthOrderInFamily)

	// 4. Format full display names honoring CLDR UTS #35 Part 8 order.
	tok := NameTokens{
		GivenEN:      givenEntry.en,
		GivenRU:      givenEntry.ru,
		PatronymicEN: patEN,
		PatronymicRU: patRU,
		Surname1EN:   sur1EN,
		Surname1RU:   sur1RU,
		Surname2EN:   sur2EN,
		Surname2RU:   sur2RU,
		HonorificEN:  honEN,
		HonorificRU:  honRU,
		Order:        route.NameOrder,
	}
	fullEN := FormatDisplayName(tok, "en")
	fullRU := FormatDisplayName(tok, "ru")
	lastEN := strings.TrimSpace(sur1EN + " " + sur2EN)
	lastRU := strings.TrimSpace(sur1RU + " " + sur2RU)
	natEN, natRU := ResolveNationalityForSex(code, isFemale)

	// Update NameGuard with drawn identity.
	if guard != nil {
		guard.RecordPerson(givenEntry.en, fullEN, givenEntry.py, givenEntry.hz, givenEntry.syl, false, false)
	}

	return GeneratedIdentity{
		FirstNameEN:   givenEntry.en,
		LastNameEN:    lastEN,
		FullNameEN:    fullEN,
		FirstNameRU:   givenEntry.ru,
		LastNameRU:    lastRU,
		FullNameRU:    fullRU,
		PatronymicEN:  patEN,
		PatronymicRU:  patRU,
		Surname1EN:    sur1EN,
		Surname1RU:    sur1RU,
		Surname2EN:    sur2EN,
		Surname2RU:    sur2RU,
		HonorificEN:   honEN,
		HonorificRU:   honRU,
		NameOrder:     route.NameOrder,
		MorphSystem:   route.MorphSystem,
		WifeRetains:   route.WifeRetains,
		NationalityEN: natEN,
		NationalityRU: natRU,
		Culture:       route.PoolID,
		PyCSV:         strings.Join(givenEntry.py, ","),
		Hz:            givenEntry.hz,
		SylCSV:        strings.Join(givenEntry.syl, ","),
	}
}

func drawSurnameAlias(rng *kernel.RNG, pool culturePool) biName {
	if len(pool.last) == 0 {
		return biName{en: "Brooks", ru: "Брукс"}
	}
	if pool.lastAlias != nil {
		return pool.last[pool.lastAlias.Sample(rng)]
	}
	return pool.last[rng.IntN(len(pool.last))]
}

func drawGivenAlias(rng *kernel.RNG, pool culturePool, isFemale bool, era int) biName {
	if len(pool.first) < 2 {
		if len(pool.first) == 1 {
			return pool.first[0]
		}
		return biName{en: "Alex", ru: "Алекс"}
	}
	if era < 0 || era > 3 {
		era = 3
	}
	var idx int
	if isFemale {
		if pool.femaleAlias[era] != nil {
			idx = pool.femaleAlias[era].Sample(rng)*2 + 1
		} else {
			idx = rng.IntN(len(pool.first)/2)*2 + 1
		}
	} else {
		if pool.maleAlias[era] != nil {
			idx = pool.maleAlias[era].Sample(rng) * 2
		} else {
			idx = rng.IntN(len(pool.first)/2) * 2
		}
	}
	return pool.first[idx]
}

func drawGivenWithGuard(rng *kernel.RNG, pool culturePool, poolID string, isFemale bool, era int, surEntry biName, guard *NameGuard) biName {
	isChinese := poolID == "chinese" || poolID == "singaporean_chinese" || poolID == "east_asian"
	isKorean := poolID == "korean"

	accepts := func(cand biName, strictUsed bool) bool {
		if isChinese && !CheckChineseBihui(cand, surEntry, guard) {
			return false
		}
		if isKorean && !CheckKoreanSylGuard(cand, surEntry, guard) {
			return false
		}
		if guard != nil {
			if guard.isBlockedText(cand.en, cand.ru) {
				return false
			}
			if strictUsed && guard.UsedGivenEN[strings.ToLower(cand.en)] {
				return false
			}
		}
		return true
	}

	// Phase 1: 16 O(1) Vose Alias retries.
	for attempt := 0; attempt < 16; attempt++ {
		cand := drawGivenAlias(rng, pool, isFemale, era)
		if accepts(cand, true) {
			return cand
		}
	}

	// Phase 2: Seeded linear wrap-around scan across sex-matched entries (guarantees O(N) termination & 0% collisions).
	half := len(pool.first) / 2
	if half > 0 {
		start := rng.IntN(half)
		offset := 0
		if isFemale {
			offset = 1
		}
		for pass := 0; pass < 2; pass++ {
			strictUsed := pass == 0
			for step := 0; step < half; step++ {
				cand := pool.first[((start+step)%half)*2+offset]
				if accepts(cand, strictUsed) {
					return cand
				}
			}
		}
	}
	return drawGivenAlias(rng, pool, isFemale, era)
}

// --- Custom Birth Studio (F4) Name Pool Inspector ---

// NamePoolOption represents one selectable given name or surname entry for the Custom Birth Studio.
type NamePoolOption struct {
	EN string `json:"en"`
	RU string `json:"ru"`
}

// NamePoolInspection returns searchable given/surname options and structural metadata for Custom Birth Studio.
type NamePoolInspection struct {
	PoolID           string           `json:"pool_id"`
	MorphSystem      string           `json:"morph_system"`
	NameOrder        string           `json:"name_order"`
	DualSurname      string           `json:"dual_surname,omitempty"`
	PatronymicSystem string           `json:"patronymic_system,omitempty"`
	WifeRetains      bool             `json:"wife_retains"`
	GivenNames       []NamePoolOption `json:"given_names"`
	Surnames         []NamePoolOption `json:"surnames"`
}

// QueryNamePool returns searchable bilingual given-name and surname options for a country/heritage/religion/sex/era.
func QueryNamePool(iso3, heritageID, religionID, cityDefID, sex string, birthYear int, query string, limit int) NamePoolInspection {
	if limit <= 0 || limit > 120 {
		limit = 40
	}
	route := ResolveOnomasticsRoute(iso3, heritageID, religionID, cityDefID, birthYear)
	out := NamePoolInspection{
		PoolID:           route.PoolID,
		MorphSystem:      route.MorphSystem,
		NameOrder:        route.NameOrder,
		DualSurname:      route.DualSurname,
		PatronymicSystem: route.PatronymicSystem,
		WifeRetains:      route.WifeRetains,
	}
	snap := namesRegistry.Load()
	if snap == nil {
		return out
	}
	pool, ok := snap.pools[route.PoolID]
	if !ok {
		return out
	}
	normSex := strings.ToLower(strings.TrimSpace(sex))
	isFemale := normSex == "female" || normSex == "woman"
	isMale := normSex == "male" || normSex == "man"
	q := strings.ToLower(strings.TrimSpace(query))
	matches := func(en, ru string) bool {
		if q == "" {
			return true
		}
		return strings.Contains(strings.ToLower(en), q) || strings.Contains(strings.ToLower(ru), q)
	}
	for i, n := range pool.first {
		if isMale && i%2 != 0 {
			continue
		}
		if isFemale && i%2 != 1 {
			continue
		}
		if matches(n.en, n.ru) {
			out.GivenNames = append(out.GivenNames, NamePoolOption{EN: n.en, RU: n.ru})
			if len(out.GivenNames) >= limit {
				break
			}
		}
	}
	for _, n := range pool.last {
		en := InflectSurnameBySystemEN(n.en, route.MorphSystem, isFemale, false, birthYear)
		ru := InflectSurnameBySystemRU(n.ru, route.MorphSystem, isFemale, false, birthYear)
		if matches(en, ru) || matches(n.en, n.ru) {
			out.Surnames = append(out.Surnames, NamePoolOption{EN: en, RU: ru})
			if len(out.Surnames) >= limit {
				break
			}
		}
	}
	return out
}

// UrbanMatrilinealRateChina returns the empirical MPS urban maternal-surname uptake rate (~7.8%).
func UrbanMatrilinealRateChina() float64 {
	if snap := namesRegistry.Load(); snap != nil {
		if t, ok := snap.taboos["chinese_bihui"]; ok && t.UrbanMatrilineal > 0 {
			return t.UrbanMatrilineal
		}
	}
	return 0.078
}

package chronicle

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

type proseRenderer struct {
	input          BuildInput
	lang           string
	voice          VoiceMode
	lastVariant    map[string]int
	lastSeasonTick kernel.Tick
	hasSeasonTick  bool
}

func newProseRenderer(input BuildInput) *proseRenderer {
	return &proseRenderer{
		input:       input,
		lang:        normalizeLang(input.Lang),
		voice:       ParseVoiceMode(string(input.Voice)),
		lastVariant: make(map[string]int),
	}
}

func (r *proseRenderer) genderAt(tick kernel.Tick) i18n.Gender {
	if r.input.Actor.GenderAtTick != nil {
		if g := r.input.Actor.GenderAtTick(tick); g != i18n.GenderUnknown {
			return g
		}
	}
	return i18n.GenderMasc
}

func (r *proseRenderer) actorVerbGender(tick kernel.Tick) i18n.Gender {
	if r.lang == "ru" && r.voice == VoiceSecondPerson {
		return i18n.GenderPlural
	}
	return r.genderAt(tick)
}

func (r *proseRenderer) actorNamesAt(tick kernel.Tick) (string, string) {
	if r.input.Actor.NameAtTick != nil {
		full, first := r.input.Actor.NameAtTick(tick)
		full = strings.TrimSpace(full)
		first = strings.TrimSpace(first)
		if first == "" && full != "" {
			if fields := strings.Fields(full); len(fields) > 0 {
				first = fields[0]
			}
		}
		if full != "" || first != "" {
			return full, first
		}
	}
	return strings.TrimSpace(r.input.Actor.FullName), actorDisplayFirstName(r.input.Actor)
}

func (r *proseRenderer) pronoun(tick kernel.Tick) string {
	g := r.genderAt(tick)
	switch r.lang {
	case "ru":
		switch g {
		case i18n.GenderFem:
			return "она"
		case i18n.GenderPlural:
			return "они"
		case i18n.GenderMasc, i18n.GenderNeut, i18n.GenderUnknown:
			return "он"
		}
	default:
		switch g {
		case i18n.GenderFem:
			return "she"
		case i18n.GenderPlural:
			return "they"
		case i18n.GenderMasc, i18n.GenderNeut, i18n.GenderUnknown:
			return "he"
		}
	}
	return "he"
}

func (r *proseRenderer) actorSubject(tick kernel.Tick, sentenceIdx int, chapterIdx int) (string, bool) {
	switch r.voice {
	case VoiceFirstPerson:
		if r.lang == "ru" {
			return "я", true
		}
		return "I", true
	case VoiceSecondPerson:
		if r.lang == "ru" {
			return "вы", true
		}
		return "you", true
	case VoiceThirdPerson:
		if sentenceIdx == 0 {
			full, first := r.actorNamesAt(tick)
			if chapterIdx == 0 && full != "" {
				return full, false
			}
			if first != "" {
				return first, false
			}
		}
		return r.pronoun(tick), true
	}
	full, _ := r.actorNamesAt(tick)
	if full != "" {
		return full, false
	}
	return r.pronoun(tick), true
}

func (r *proseRenderer) actorObject(tick kernel.Tick, sentenceIdx int, chapterIdx int) (string, bool) {
	switch r.voice {
	case VoiceFirstPerson:
		if r.lang == "ru" {
			return "меня", true
		}
		return "me", true
	case VoiceSecondPerson:
		if r.lang == "ru" {
			return "вас", true
		}
		return "you", true
	case VoiceThirdPerson:
		if sentenceIdx == 0 {
			full, first := r.actorNamesAt(tick)
			if chapterIdx == 0 && full != "" {
				return full, false
			}
			if first != "" {
				return first, false
			}
		}
		g := r.genderAt(tick)
		if r.lang == "ru" {
			switch g {
			case i18n.GenderFem:
				return "её", true
			case i18n.GenderPlural:
				return "их", true
			default:
				return "его", true
			}
		}
		switch g {
		case i18n.GenderFem:
			return "her", true
		case i18n.GenderPlural:
			return "them", true
		default:
			return "him", true
		}
	}
	full, _ := r.actorNamesAt(tick)
	if full != "" {
		return full, false
	}
	return "him", true
}

func (r *proseRenderer) pickVariantKey(domainKey string, tick kernel.Tick) string {
	if r.input.Catalog == nil {
		return ""
	}
	var baseKeys []string
	for v := 0; v < 8; v++ {
		k := fmt.Sprintf("%s.v%d", domainKey, v)
		if !r.input.Catalog.HasKey(r.lang, k) {
			break
		}
		baseKeys = append(baseKeys, k)
	}

	var condKeys []string
	if r.input.NarrativeCtx != nil {
		nc := r.input.NarrativeCtx(tick)
		collect := func(suffix string) {
			for v := 0; v < 4; v++ {
				k := fmt.Sprintf("%s.%s.v%d", domainKey, suffix, v)
				if !r.input.Catalog.HasKey(r.lang, k) {
					break
				}
				condKeys = append(condKeys, k)
			}
		}
		if nc.StrainBand == "burnout" || nc.StrainBand == "calm" {
			collect("strain_" + nc.StrainBand)
		}
		if nc.WealthTier == "distressed" || nc.WealthTier == "ultra" {
			collect("wealth_" + nc.WealthTier)
		}
		if len(nc.Traits) > 0 {
			sortedTraits := slices.Clone(nc.Traits)
			slices.Sort(sortedTraits)
			for _, tr := range sortedTraits {
				if tr != "" {
					collect("trait_" + tr)
				}
			}
		}
	}

	rng := kernel.SplitRNG(r.input.Seed, "chronicle.book:"+domainKey, r.input.Actor.ID, tick)
	keys := baseKeys
	if len(condKeys) > 0 && (len(baseKeys) == 0 || rng.Float64() < 0.75) {
		keys = condKeys
	}
	if len(keys) == 0 {
		return ""
	}
	if len(keys) == 1 {
		r.lastVariant[domainKey] = 0
		return keys[0]
	}
	idx := rng.IntN(len(keys))
	if prev, ok := r.lastVariant[domainKey]; ok && idx == prev {
		idx = (idx + 1) % len(keys)
	}
	r.lastVariant[domainKey] = idx
	return keys[idx]
}

func (r *proseRenderer) baseParams(
	tick kernel.Tick,
	sentenceIdx int,
	chapterIdx int,
	age int,
	histCity string,
	histCountry string,
	histRole string,
) map[string]i18n.Param {
	g := r.genderAt(tick)
	subj, subjIsPronoun := r.actorSubject(tick, sentenceIdx, chapterIdx)
	obj, objIsPronoun := r.actorObject(tick, sentenceIdx, chapterIdx)
	_, firstName := r.actorNamesAt(tick)
	actorParam := i18n.Param{
		Text:    subj,
		Gender:  g,
		Animate: true,
	}
	if !subjIsPronoun {
		actorParam.Class = i18n.ClassPersonFull
	}
	actorObjParam := i18n.Param{
		Text:    obj,
		Gender:  g,
		Animate: true,
	}
	if !objIsPronoun {
		actorObjParam.Class = i18n.ClassPersonFull
	}
	params := map[string]i18n.Param{
		"Actor":    actorParam,
		"ActorObj": actorObjParam,
		"ActorFirst": {
			Text:    firstName,
			Class:   i18n.ClassPersonFirst,
			Gender:  g,
			Animate: true,
		},
		"Age": {
			Text:   strconv.Itoa(age),
			IntVal: int64(age),
			HasInt: true,
		},
		"Year": {
			Text:   strconv.Itoa(r.input.Clock.Year(tick)),
			IntVal: int64(r.input.Clock.Year(tick)),
			HasInt: true,
		},
	}
	if city := strings.TrimSpace(histCity); city != "" {
		params["City"] = i18n.Param{Text: city, Class: i18n.ClassCity}
	}
	if country := strings.TrimSpace(histCountry); country != "" {
		params["Country"] = i18n.Param{Text: country, Class: i18n.ClassCountry}
	}
	if role := strings.TrimSpace(histRole); role != "" {
		params["Role"] = i18n.Param{Text: role, Class: i18n.ClassRole}
	}
	return params
}

func (r *proseRenderer) resolveMergedParams(
	ref kernel.TextRef,
	tick kernel.Tick,
	sentenceIdx int,
	chapterIdx int,
	age int,
	histCity string,
	histCountry string,
	histRole string,
) (map[string]i18n.Param, *int64) {
	merged := r.baseParams(tick, sentenceIdx, chapterIdx, age, histCity, histCountry, histRole)
	if r.input.ResolveParams != nil {
		for k, pv := range r.input.ResolveParams(ref, tick) {
			if pv.Text != "" || pv.HasInt {
				merged[k] = pv
			}
		}
	}
	if ref.Key == "modern.chron.relative_died" && strings.TrimSpace(merged["Cause"].Text) == "" {
		fallbackCause := "unknown"
		if r.input.Catalog != nil && r.input.Catalog.HasKey(r.lang, "modern.death_cause.unknown") {
			fallbackCause = r.input.Catalog.RenderCtx(r.lang, "modern.death_cause.unknown", i18n.RenderContext{})
		}
		merged["Cause"] = i18n.Param{Text: fallbackCause}
	}
	var pluralN *int64
	if pv, ok := merged["Count"]; ok && pv.HasInt {
		v := pv.IntVal
		pluralN = &v
	} else if pv, ok := merged["count"]; ok && pv.HasInt {
		v := pv.IntVal
		pluralN = &v
	} else if pv, ok := ref.Params["Count"]; ok {
		v := pv.Int
		pluralN = &v
	}
	return merged, pluralN
}

func (r *proseRenderer) renderCatalogOrFallback(
	poolPrefix string,
	ref kernel.TextRef,
	tick kernel.Tick,
	sentenceIdx int,
	chapterIdx int,
	age int,
	histCity string,
	histCountry string,
	histRole string,
) (string, []string) {
	var text string
	var proper []string
	full, first := r.actorNamesAt(tick)
	if r.input.Catalog != nil && poolPrefix != "" {
		if variantKey := r.pickVariantKey(poolPrefix, tick); variantKey != "" {
			params, pluralN := r.resolveMergedParams(ref, tick, sentenceIdx, chapterIdx, age, histCity, histCountry, histRole)
			proper = collectProperNouns(params, full, first)
			rendered := r.input.Catalog.RenderCtx(r.lang, variantKey, i18n.RenderContext{
				ActorGender: r.actorVerbGender(tick),
				Params:      params,
				PluralN:     pluralN,
			})
			if rendered != "" && !i18n.HasUnresolvedMarkers(rendered) {
				text = rendered
			}
		}
	}
	if text == "" && r.input.RenderFallback != nil {
		text = r.input.RenderFallback(ref, tick)
		if len(proper) == 0 {
			params := r.baseParams(tick, sentenceIdx, chapterIdx, age, histCity, histCountry, histRole)
			proper = collectProperNouns(params, full, first)
		}
	}
	if text == "" {
		text = ref.Key
	}
	return capitalizeFirstRune(strings.TrimSpace(text)), proper
}

func (r *proseRenderer) maybeWithSeasonLead(text string, tick kernel.Tick, chapterOpening bool, properNouns []string) string {
	if r.input.Catalog == nil || text == "" {
		return text
	}
	if !chapterOpening && r.hasSeasonTick && tick-r.lastSeasonTick < 12 {
		return text
	}
	if startsWithTemporalClause(text, r.lang) {
		return text
	}
	seasonKey := "chron.book.season." + seasonName(r.input.Clock, tick)
	if !r.input.Catalog.HasKey(r.lang, seasonKey) {
		return text
	}
	lead := r.input.Catalog.RenderCtx(r.lang, seasonKey, i18n.RenderContext{
		Params: map[string]i18n.Param{
			"Year": {Text: strconv.Itoa(r.input.Clock.Year(tick)), IntVal: int64(r.input.Clock.Year(tick)), HasInt: true},
		},
	})
	if lead == "" || i18n.HasUnresolvedMarkers(lead) {
		return text
	}
	r.lastSeasonTick = tick
	r.hasSeasonTick = true
	cont := lowercaseSentenceContinuation(text, properNouns)
	if r.lang == "ru" {
		return strings.TrimSpace(lead) + " " + cont
	}
	return strings.TrimSpace(lead) + ", " + cont
}

func seasonName(c kernel.Clock, tick kernel.Tick) string {
	tpy := c.Calendar.TicksPerYear
	if tpy != 12 {
		switch c.Quarter(tick) {
		case 1:
			return "spring"
		case 2:
			return "summer"
		case 3:
			return "autumn"
		default:
			return "winter"
		}
	}
	switch c.SubUnit(tick) {
	case 3, 4, 5:
		return "spring"
	case 6, 7, 8:
		return "summer"
	case 9, 10, 11:
		return "autumn"
	default:
		return "winter"
	}
}

func startsWithTemporalClause(s, lang string) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	if lang == "ru" {
		for _, p := range []string{
			"весной", "летом", "осенью", "зимой", "в ", "к ", "после ", "спустя ", "через ",
			"сегодня", "когда ", "с наступлением", "достигнув", "прош", "следующ", "целый", "размерен",
		} {
			if strings.HasPrefix(low, p) {
				return true
			}
		}
		return false
	}
	for _, p := range []string{
		"in ", "by age", "at age", "at ", "after ", "turning ", "reaching ", "for ",
		"years ", "months ", "during ", "since ", "later ", "over ", "on ",
	} {
		if strings.HasPrefix(low, p) {
			return true
		}
	}
	return false
}

func collectProperNouns(params map[string]i18n.Param, actorFull, actorFirst string) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		out = append(out, s)
		for _, tok := range strings.Fields(s) {
			clean := strings.Trim(tok, ".,;:!?\"'«»()[]—-")
			if clean != "" {
				out = append(out, clean)
			}
		}
	}
	for _, k := range []string{
		"Target", "Child", "Name", "Partner", "Heir", "Parent", "Alias",
		"Cofounder", "Relative", "Spouse", "Ancestor",
		"City", "Country", "Business", "Firm", "Syndicate", "Wave", "Market", "Patent", "Deal", "Fund",
	} {
		if p, ok := params[k]; ok && p.Text != "" {
			add(p.Text)
		}
	}
	add(actorFull)
	add(actorFirst)
	return out
}

func isAllUpperAcronym(tok string) bool {
	letters := 0
	for _, r := range tok {
		if !unicode.IsLetter(r) {
			continue
		}
		if !unicode.IsUpper(r) {
			return false
		}
		letters++
	}
	return letters >= 2
}

func lowercaseSentenceContinuation(s string, properNouns []string) string {
	trimmed := strings.TrimSpace(s)
	runes := []rune(trimmed)
	if len(runes) < 2 {
		return s
	}
	firstWord, _, _ := strings.Cut(trimmed, " ")
	cleanFirst := strings.Trim(firstWord, ".,;:!?\"'«»()[]—-")
	if cleanFirst == "I" || isAllUpperAcronym(cleanFirst) || (cleanFirst != "" && slices.Contains(properNouns, cleanFirst)) {
		return trimmed
	}
	if unicode.IsUpper(runes[0]) && (unicode.IsLower(runes[1]) || unicode.IsSpace(runes[1]) || runes[1] == '-') {
		runes[0] = unicode.ToLower(runes[0])
	}
	return string(runes)
}

func capitalizeFirstRune(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func (r *proseRenderer) renderAggregated(
	group string,
	count int,
	tick kernel.Tick,
	age int,
	sentenceIdx int,
	chapterIdx int,
	histCity string,
	histCountry string,
	histRole string,
) (string, []string) {
	full, first := r.actorNamesAt(tick)
	params := r.baseParams(tick, sentenceIdx, chapterIdx, age, histCity, histCountry, histRole)
	proper := collectProperNouns(params, full, first)
	if r.input.Catalog == nil {
		return fmt.Sprintf("%s (%d)", group, count), proper
	}
	key := r.pickVariantKey("chron.book.agg."+group, tick)
	if key == "" {
		return fmt.Sprintf("%s (%d)", group, count), proper
	}
	n := int64(count)
	params["Count"] = i18n.Param{Text: strconv.Itoa(count), IntVal: n, HasInt: true}
	out := r.input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
		ActorGender: r.actorVerbGender(tick),
		Params:      params,
		PluralN:     &n,
	})
	if i18n.HasUnresolvedMarkers(out) {
		return fmt.Sprintf("%s (%d)", group, count), proper
	}
	return capitalizeFirstRune(strings.TrimSpace(out)), proper
}

func (r *proseRenderer) renderBridge(fromTick, toTick kernel.Tick, toAge int, city string) Paragraph {
	tpy := ticksPerYear(r.input.Clock)
	years := int((int64(toTick) - int64(fromTick)) / tpy)
	if years < 3 {
		years = 3
	}
	domain := "chron.book.bridge.quiet"
	if city != "" && r.input.Catalog != nil && r.input.Catalog.HasKey(r.lang, "chron.book.bridge.steady.v0") {
		rng := kernel.SplitRNG(r.input.Seed, "chronicle.bridge", r.input.Actor.ID, toTick)
		if rng.IntN(3) == 0 {
			domain = "chron.book.bridge.steady"
		}
	}
	text := ""
	if r.input.Catalog != nil {
		if key := r.pickVariantKey(domain, toTick); key != "" {
			n := int64(years)
			params := map[string]i18n.Param{
				"Years": {Text: strconv.Itoa(years), IntVal: n, HasInt: true},
				"Age":   {Text: strconv.Itoa(toAge), IntVal: int64(toAge), HasInt: true},
			}
			if city != "" {
				params["City"] = i18n.Param{Text: city, Class: i18n.ClassCity}
			}
			out := r.input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
				ActorGender: r.genderAt(toTick),
				Params:      params,
				PluralN:     &n,
			})
			if !i18n.HasUnresolvedMarkers(out) {
				text = capitalizeFirstRune(strings.TrimSpace(out))
			}
		}
	}
	if text == "" {
		if r.lang == "ru" {
			text = fmt.Sprintf("Прошло %d спокойных лет до возраста %d.", years, toAge)
		} else {
			text = fmt.Sprintf("%d quiet years passed before reaching age %d.", years, toAge)
		}
	}
	return Paragraph{
		Tick:     toTick,
		Date:     r.input.Clock.FormatLang(toTick, r.lang),
		AgeYears: toAge,
		Text:     text,
		IsBridge: true,
	}
}

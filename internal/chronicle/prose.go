package chronicle

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"worldline/internal/i18n"
	"worldline/internal/kernel"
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

func (r *proseRenderer) actorSubject(tick kernel.Tick, sentenceIdx int, chapterIdx int) string {
	switch r.voice {
	case VoiceFirstPerson:
		if r.lang == "ru" {
			return "Я"
		}
		return "I"
	case VoiceSecondPerson:
		if r.lang == "ru" {
			return "Вы"
		}
		return "You"
	case VoiceThirdPerson:
		if sentenceIdx == 0 {
			if chapterIdx == 0 && strings.TrimSpace(r.input.Actor.FullName) != "" {
				return strings.TrimSpace(r.input.Actor.FullName)
			}
			if first := actorDisplayFirstName(r.input.Actor); first != "" {
				return first
			}
		}
		return r.pronoun(tick)
	}
	return strings.TrimSpace(r.input.Actor.FullName)
}

func (r *proseRenderer) pickVariantKey(domainKey string, tick kernel.Tick) string {
	if r.input.Catalog == nil {
		return ""
	}
	var keys []string
	for v := 0; v < 8; v++ {
		k := fmt.Sprintf("%s.v%d", domainKey, v)
		if !r.input.Catalog.HasKey(r.lang, k) {
			break
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return ""
	}
	if len(keys) == 1 {
		r.lastVariant[domainKey] = 0
		return keys[0]
	}
	rng := kernel.SplitRNG(r.input.Seed, "chronicle.book:"+domainKey, r.input.Actor.ID, tick)
	idx := rng.IntN(len(keys))
	if prev, ok := r.lastVariant[domainKey]; ok && idx == prev {
		idx = (idx + 1) % len(keys)
	}
	r.lastVariant[domainKey] = idx
	return keys[idx]
}

func (r *proseRenderer) baseParams(tick kernel.Tick, sentenceIdx int, chapterIdx int, age int) map[string]i18n.Param {
	g := r.genderAt(tick)
	params := map[string]i18n.Param{
		"Actor": {
			Text:    r.actorSubject(tick, sentenceIdx, chapterIdx),
			Class:   i18n.ClassPersonFull,
			Gender:  g,
			Animate: true,
		},
		"ActorFirst": {
			Text:    actorDisplayFirstName(r.input.Actor),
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
	if city := strings.TrimSpace(r.input.Actor.CurrentCity); city != "" {
		params["City"] = i18n.Param{Text: city, Class: i18n.ClassCity}
	}
	if country := strings.TrimSpace(r.input.Actor.CurrentCountry); country != "" {
		params["Country"] = i18n.Param{Text: country, Class: i18n.ClassCountry}
	}
	if role := strings.TrimSpace(r.input.Actor.CurrentRole); role != "" {
		params["Role"] = i18n.Param{Text: role, Class: i18n.ClassRole}
	}
	return params
}

func (r *proseRenderer) resolveMergedParams(ref kernel.TextRef, tick kernel.Tick, sentenceIdx int, chapterIdx int, age int) (map[string]i18n.Param, *int64) {
	merged := r.baseParams(tick, sentenceIdx, chapterIdx, age)
	if r.input.ResolveParams != nil {
		for k, pv := range r.input.ResolveParams(ref, tick) {
			if pv.Text != "" || pv.HasInt {
				merged[k] = pv
			}
		}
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

func (r *proseRenderer) renderCatalogOrFallback(poolPrefix string, ref kernel.TextRef, tick kernel.Tick, sentenceIdx int, chapterIdx int, age int) string {
	var text string
	if r.input.Catalog != nil && poolPrefix != "" {
		if variantKey := r.pickVariantKey(poolPrefix, tick); variantKey != "" {
			params, pluralN := r.resolveMergedParams(ref, tick, sentenceIdx, chapterIdx, age)
			rendered := r.input.Catalog.RenderCtx(r.lang, variantKey, i18n.RenderContext{
				ActorGender: r.genderAt(tick),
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
	}
	if text == "" {
		text = ref.Key
	}
	return capitalizeFirstRune(strings.TrimSpace(text))
}

func (r *proseRenderer) maybeWithSeasonLead(text string, tick kernel.Tick, chapterOpening bool) string {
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
	return strings.TrimSpace(lead) + ", " + lowercaseSentenceContinuation(text)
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
		for _, p := range []string{"весной", "летом", "осенью", "зимой", "в ", "к ", "с наступлением", "достигнув", "прош", "следующ", "целый", "размерен"} {
			if strings.HasPrefix(low, p) {
				return true
			}
		}
		return false
	}
	for _, p := range []string{"in ", "by age", "at age", "at ", "after ", "turning ", "reaching ", "for "} {
		if strings.HasPrefix(low, p) {
			return true
		}
	}
	return false
}

func lowercaseSentenceContinuation(s string) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) < 2 {
		return s
	}
	// Preserve standalone "I " pronoun in English and proper names starting with two-word capitalized tokens only when single word is a pronoun/article.
	firstWord, _, _ := strings.Cut(string(runes), " ")
	switch firstWord {
	case "I", "Alexey", "Anna":
		return string(runes)
	}
	// If the sentence begins with a generic Russian or English non-acronym determiner/pronoun/noun, lowercasing the first rune reads naturally after a comma.
	if unicode.IsUpper(runes[0]) && unicode.IsLower(runes[1]) {
		switch strings.ToLower(firstWord) {
		case "he", "she", "they", "you", "the", "a", "years", "months", "after",
			"он", "она", "они", "вы", "я", "эта", "история", "годы", "месяцы",
			"утренние", "школьный", "подписанный", "упорство", "сокращение", "пересекая",
			"дальняя", "заключив", "брак", "позади", "многолетний", "последний", "груз",
			"приговор", "выйдя", "достигнув", "рождение", "жизнь":
			runes[0] = unicode.ToLower(runes[0])
		}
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

func (r *proseRenderer) renderAggregated(group string, count int, tick kernel.Tick, age int, sentenceIdx int, chapterIdx int) string {
	if r.input.Catalog == nil {
		return fmt.Sprintf("%s (%d)", group, count)
	}
	key := r.pickVariantKey("chron.book.agg."+group, tick)
	if key == "" {
		return fmt.Sprintf("%s (%d)", group, count)
	}
	n := int64(count)
	params := r.baseParams(tick, sentenceIdx, chapterIdx, age)
	params["Count"] = i18n.Param{Text: strconv.Itoa(count), IntVal: n, HasInt: true}
	out := r.input.Catalog.RenderCtx(r.lang, key, i18n.RenderContext{
		ActorGender: r.genderAt(tick),
		Params:      params,
		PluralN:     &n,
	})
	if i18n.HasUnresolvedMarkers(out) {
		return fmt.Sprintf("%s (%d)", group, count)
	}
	return capitalizeFirstRune(strings.TrimSpace(out))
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

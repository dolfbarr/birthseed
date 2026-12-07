package rumorph

import (
	"strings"
	"unicode"
)

type capEnvelope struct {
	allUpper bool
	title    bool
}

func captureEnvelope(s string) capEnvelope {
	rs := []rune(s)
	if len(rs) == 0 {
		return capEnvelope{}
	}
	hasLetter := false
	allUpper := true
	for _, r := range rs {
		if unicode.IsLetter(r) {
			hasLetter = true
			if !unicode.IsUpper(r) {
				allUpper = false
				break
			}
		}
	}
	title := false
	for _, r := range rs {
		if unicode.IsLetter(r) {
			title = unicode.IsUpper(r)
			break
		}
	}
	return capEnvelope{allUpper: hasLetter && allUpper, title: title}
}

func (e capEnvelope) apply(s string) string {
	rs := []rune(s)
	if len(rs) == 0 {
		return s
	}
	if e.allUpper {
		return strings.ToUpper(s)
	}
	if e.title && unicode.IsLetter(rs[0]) && !unicode.IsUpper(rs[0]) {
		rs[0] = unicode.ToUpper(rs[0])
		return string(rs)
	}
	return s
}

func isAllUpperToken(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if !unicode.IsUpper(r) {
				return false
			}
		}
	}
	return letters >= 2
}

func isAllDigits(s string) bool {
	rs := []rune(s)
	if len(rs) == 0 {
		return false
	}
	for _, r := range rs {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func endsInAnySuffix(s string, suffixes []string) bool {
	for _, suf := range suffixes {
		if strings.HasSuffix(s, suf) {
			return true
		}
	}
	return false
}

func lastRune(s string) rune {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0
	}
	return rs[len(rs)-1]
}

func trimLastRunes(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return ""
	}
	return string(rs[:len(rs)-n])
}

func isSevenLetter(r rune) bool {
	switch unicode.ToLower(r) {
	case 'г', 'к', 'х', 'ж', 'ч', 'ш', 'щ':
		return true
	default:
		return false
	}
}

func isFiveLetterSibilant(r rune) bool {
	switch unicode.ToLower(r) {
	case 'ж', 'ч', 'ш', 'щ', 'ц':
		return true
	default:
		return false
	}
}

func isVelarOrSibilant(r rune) bool {
	switch unicode.ToLower(r) {
	case 'г', 'к', 'х', 'ж', 'ч', 'ш', 'щ':
		return true
	default:
		return false
	}
}

func isRussianVowel(r rune) bool {
	switch unicode.ToLower(r) {
	case 'а', 'е', 'ё', 'и', 'о', 'у', 'ы', 'э', 'ю', 'я':
		return true
	default:
		return false
	}
}

var invariantHyphenLeft = map[string]bool{
	"нью": true, "сан": true, "сент": true, "сен": true, "ла": true, "лос": true,
	"лас": true, "ле": true, "эль": true, "аль": true, "абу": true, "дар": true,
	"порт": true, "кейп": true, "улан": true, "куала": true, "белу": true,
	"нови": true, "кота": true, "рас": true, "шарм": true, "вице": true, "экс": true,
	"санкт": true,
}

var syntheticHubSuffixes = map[string]bool{
	"порт": true, "север": true, "юг": true, "запад": true, "восток": true, "центр": true,
}

func inflectAlgorithmic(text string, caseCode, gender, class uint8, culture string, animate bool) string {
	if caseCode == CaseNom || caseCode > CasePre {
		return text
	}
	if isAllUpperToken(text) || isAllDigits(text) {
		return text
	}

	// Person full name splitting ("First Last", "First Patronymic Last", etc.).
	toks := strings.Fields(text)
	if class == ClassPersonFull && len(toks) > 1 {
		out := make([]string, len(toks))
		lastIdx := len(toks) - 1
		if len(toks) == 2 {
			out[0] = inflectSingleToken(toks[0], caseCode, gender, ClassPersonFirst, culture, true)
			out[1] = inflectSingleToken(toks[1], caseCode, gender, ClassPersonLast, culture, true)
			return strings.Join(out, " ")
		}
		// Check 3+ tokens: Slavic patronymic vs multi-word Southeast Asian / Western name.
		midLow := strings.ToLower(toks[1])
		isPat := strings.HasSuffix(midLow, "ович") || strings.HasSuffix(midLow, "евич") ||
			strings.HasSuffix(midLow, "ич") || strings.HasSuffix(midLow, "овна") ||
			strings.HasSuffix(midLow, "евна") || strings.HasSuffix(midLow, "ична")
		if isPat {
			out[0] = inflectSingleToken(toks[0], caseCode, gender, ClassPersonFirst, culture, true)
			out[1] = inflectSingleToken(toks[1], caseCode, gender, ClassPersonPatronymic, culture, true)
			for i := 2; i < lastIdx; i++ {
				out[i] = toks[i]
			}
			out[lastIdx] = inflectSingleToken(toks[lastIdx], caseCode, gender, ClassPersonLast, culture, true)
			return strings.Join(out, " ")
		}
		for i := 0; i < lastIdx; i++ {
			if i == 0 {
				out[i] = inflectSingleToken(toks[i], caseCode, gender, ClassPersonFirst, culture, true)
			} else {
				out[i] = toks[i]
			}
		}
		out[lastIdx] = inflectSingleToken(toks[lastIdx], caseCode, gender, ClassPersonLast, culture, true)
		return strings.Join(out, " ")
	}

	// Handle multi-word cities/places/generic noun phrases cleanly.
	if len(toks) > 1 {
		lastLow := strings.ToLower(toks[len(toks)-1])
		// Synthetic full-earth cities: "<Country> Центр 3" or "<Country> Порт/Север/Юг/Запад/Восток".
		if class == ClassCity && len(toks) >= 2 && isAllDigits(lastLow) {
			prevLow := strings.ToLower(toks[len(toks)-2])
			if prevLow == "центр" {
				out := append([]string(nil), toks...)
				out[len(out)-2] = inflectSingleToken(toks[len(toks)-2], caseCode, GenderMasc, ClassCity, culture, false)
				return strings.Join(out, " ")
			}
		}
		if class == ClassCity && syntheticHubSuffixes[lastLow] {
			out := append([]string(nil), toks...)
			out[len(out)-1] = inflectSingleToken(toks[len(toks)-1], caseCode, GenderMasc, ClassCity, culture, false)
			return strings.Join(out, " ")
		}
		// Agreement on Adjective + Noun phrase (e.g. "Великий Новгород", "Северная Ирландия").
		if isAdjectiveNom(toks[0]) {
			out := make([]string, len(toks))
			for i, tok := range toks {
				if isAdjectiveNom(tok) || i == 1 {
					out[i] = inflectSingleToken(tok, caseCode, gender, class, culture, animate)
				} else {
					out[i] = tok
				}
			}
			return strings.Join(out, " ")
		}
		// Multi-token fallback: inflect last head token only if standalone (avoid distorting foreign phrases).
		out := append([]string(nil), toks...)
		out[0] = inflectSingleToken(toks[0], caseCode, gender, class, culture, animate)
		return strings.Join(out, " ")
	}

	return inflectSingleToken(text, caseCode, gender, class, culture, animate)
}

func inflectSingleToken(tok string, caseCode, gender, class uint8, culture string, animate bool) string {
	trimmed := strings.TrimSpace(tok)
	if trimmed == "" || caseCode == CaseNom || isAllUpperToken(trimmed) || isAllDigits(trimmed) {
		return tok
	}

	// Curated first names inside single-token dispatch.
	if class == ClassPersonFirst {
		if p, ok := irregularFirstNames[strings.ToLower(trimmed)]; ok {
			return capEnvelopeOf(trimmed).apply(p.cases[caseCode])
		}
	}

	// Hyphenated tokens (e.g., "Нью-Йорк", "Салтыков-Щедрин", "Инженер-программист").
	if strings.ContainsRune(trimmed, '-') {
		parts := strings.Split(trimmed, "-")
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			leftLow := strings.ToLower(parts[0])
			if invariantHyphenLeft[leftLow] || isAllUpperToken(parts[0]) || containsLatin(parts[0]) {
				return parts[0] + "-" + inflectSingleToken(parts[1], caseCode, gender, class, culture, animate)
			}
			// Native compound: inflect both halves.
			lInf := inflectSingleToken(parts[0], caseCode, gender, class, culture, animate)
			rInf := inflectSingleToken(parts[1], caseCode, gender, class, culture, animate)
			return lInf + "-" + rInf
		}
	}

	// Non-Cyrillic words remain invariant.
	if !hasCyrillic(trimmed) {
		return tok
	}

	env := captureEnvelope(trimmed)
	low := strings.ToLower(trimmed)
	rs := []rune(low)
	if len(rs) < 2 {
		return tok
	}

	// Tier-2 Indeclinability Guard.
	if isIndeclinable(low, rs, gender, class, culture) {
		return tok
	}

	// Rule 1: Possessive / Pronominal Slavic surnames (ClassPersonLast ONLY — excludes cities like Берлин/Остин/Киев).
	if class == ClassPersonLast {
		if res, ok := inflectSlavicSurname(low, rs, caseCode, gender); ok {
			return env.apply(res)
		}
	}

	// Rule 2: Adjectival words & surnames (-ский/-цкий/-ой/-ый/-ий, -ская/-цкая/-ая).
	if class != ClassCity || (!strings.HasSuffix(low, "бая") && !strings.HasSuffix(low, "рая")) {
		if res, ok := inflectAdjectivalWord(low, rs, caseCode, gender, animate); ok {
			return env.apply(res)
		}
	}

	// Rule 3: Patronymics (-ович/-евич/-ич, -овна/-евна/-ична).
	if class == ClassPersonPatronymic {
		if res, ok := inflectPatronymic(low, rs, caseCode, gender); ok {
			return env.apply(res)
		}
	}

	// Rule 4: 1st Declension (-а / -я).
	if res, ok := inflectFirstDeclension(low, rs, caseCode); ok {
		return env.apply(res)
	}

	// Rule 5: 2nd & 3rd Declension (consonant-final, -й, -ь).
	if res, ok := inflectSecondThirdDeclension(low, rs, caseCode, gender, animate); ok {
		return env.apply(res)
	}

	return tok
}

func capEnvelopeOf(s string) capEnvelope {
	return captureEnvelope(s)
}

func hasCyrillic(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

func isIndeclinable(low string, rs []rune, gender, class uint8, culture string) bool {
	last := rs[len(rs)-1]
	// Indeclinable vowels (-о, -е, -э, -и, -у, -ю, -ё).
	switch last {
	case 'о', 'е', 'э', 'и', 'у', 'ю', 'ё':
		return true
	}
	if class == ClassPersonLast {
		// Invariant Slavic/Ukrainian/Russian surnames (-ко, -их, -ых, -аго, -яго, -ово).
		if endsInAnySuffix(low, []string{"ко", "их", "ых", "аго", "яго", "ово", "дзе", "швили", "ия", "уа"}) {
			return true
		}
		if gender == GenderFem && last != 'а' && last != 'я' {
			return true
		}
		if culture == "french" && (last == 'а' || last == 'я') {
			return true
		}
	}
	if class == ClassPersonFirst && gender == GenderFem {
		// Foreign female consonant-final & soft-sign first names (Клэр, Грейс, Элиф, Астрид, Николь, Линь).
		if last != 'а' && last != 'я' {
			return true
		}
	}
	return false
}

func inflectSlavicSurname(low string, rs []rune, caseCode, gender uint8) (string, bool) {
	if gender == GenderFem {
		for _, suf := range []string{"ова", "ева", "ёва", "ина", "ына"} {
			if strings.HasSuffix(low, suf) && len([]rune(low)) > len([]rune(suf))+1 {
				stem := trimLastRunes(low, 1)
				switch caseCode {
				case CaseAcc:
					return stem + "у", true
				default: // Gen, Dat, Ins, Pre -> -ой
					return stem + "ой", true
				}
			}
		}
		return "", false
	}
	for _, suf := range []string{"ов", "ев", "ёв", "ин", "ын"} {
		if strings.HasSuffix(low, suf) && len(rs) > len([]rune(suf))+1 {
			switch caseCode {
			case CaseGen, CaseAcc:
				return low + "а", true
			case CaseDat:
				return low + "у", true
			case CaseIns:
				return low + "ым", true
			case CasePre:
				return low + "е", true
			}
		}
	}
	return "", false
}

func inflectAdjectivalWord(low string, rs []rune, caseCode, gender uint8, animate bool) (string, bool) {
	if len(rs) < 4 {
		return "", false
	}
	if gender == GenderPlural {
		if strings.HasSuffix(low, "ие") || strings.HasSuffix(low, "ые") {
			stem := trimLastRunes(low, 2)
			soft := strings.HasSuffix(low, "ие")
			switch caseCode {
			case CaseGen, CasePre:
				if soft {
					return stem + "их", true
				}
				return stem + "ых", true
			case CaseDat:
				if soft {
					return stem + "им", true
				}
				return stem + "ым", true
			case CaseAcc:
				if animate {
					if soft {
						return stem + "их", true
					}
					return stem + "ых", true
				}
				return low, true
			case CaseIns:
				if soft {
					return stem + "ими", true
				}
				return stem + "ыми", true
			}
		}
		return "", false
	}
	if gender == GenderFem && (strings.HasSuffix(low, "ская") || strings.HasSuffix(low, "цкая") || strings.HasSuffix(low, "ая") || strings.HasSuffix(low, "яя")) {
		stem := trimLastRunes(low, 2)
		soft := strings.HasSuffix(low, "яя")
		sibilantStem := strings.HasSuffix(low, "ая") && isFiveLetterSibilant(lastRune(stem))
		switch caseCode {
		case CaseAcc:
			if soft {
				return stem + "юю", true
			}
			return stem + "ую", true
		default:
			if soft || sibilantStem {
				return stem + "ей", true
			}
			return stem + "ой", true
		}
	}
	for _, suf := range []string{"ский", "цкий", "ый", "ий", "ой"} {
		if strings.HasSuffix(low, suf) && len(rs) >= 4 {
			// Guard against short nouns in -ий (Дмитрий, Маврикий, Сергий -> 2nd declension -ий, NOT adjective!).
			if suf == "ий" && !strings.HasSuffix(low, "ский") && !strings.HasSuffix(low, "цкий") &&
				!strings.HasSuffix(low, "щий") && !strings.HasSuffix(low, "ший") && !strings.HasSuffix(low, "ний") &&
				!isVelarOrSibilant(lastRune(trimLastRunes(low, 2))) {
				return "", false
			}
			// Guard against short proper nouns like "Дубай", "Ханой", "Толстой" vs "Андрей" (-ой in Masc Adj: "Толстой").
			if suf == "ой" && (low == "ханой" || low == "дубай") {
				return "", false
			}
			stem := trimLastRunes(low, 2)
			sRunes := []rune(stem)
			stemLast := sRunes[len(sRunes)-1]
			softAdj := strings.HasSuffix(low, "ний") ||
				(suf == "ий" && (stemLast == 'ж' || stemLast == 'ч' || stemLast == 'ш' || stemLast == 'щ'))
			switch caseCode {
			case CaseGen:
				if softAdj {
					return stem + "его", true
				}
				return stem + "ого", true
			case CaseDat:
				if softAdj {
					return stem + "ему", true
				}
				return stem + "ому", true
			case CaseAcc:
				if animate {
					if softAdj {
						return stem + "его", true
					}
					return stem + "ого", true
				}
				return low, true
			case CaseIns:
				if strings.HasSuffix(low, "ий") || isVelarOrSibilant(stemLast) {
					return stem + "им", true
				}
				return stem + "ым", true
			case CasePre:
				if softAdj {
					return stem + "ем", true
				}
				return stem + "ом", true
			}
		}
	}
	return "", false
}

func inflectPatronymic(low string, rs []rune, caseCode, gender uint8) (string, bool) {
	if gender == GenderFem || strings.HasSuffix(low, "а") {
		return inflectFirstDeclension(low, rs, caseCode)
	}
	if strings.HasSuffix(low, "ич") {
		switch caseCode {
		case CaseGen, CaseAcc:
			return low + "а", true
		case CaseDat:
			return low + "у", true
		case CaseIns:
			return low + "ем", true
		case CasePre:
			return low + "е", true
		}
	}
	return "", false
}

func inflectFirstDeclension(low string, rs []rune, caseCode uint8) (string, bool) {
	last := rs[len(rs)-1]
	if last != 'а' && last != 'я' {
		return "", false
	}
	switch {
	case strings.HasSuffix(low, "ия"):
		stem := trimLastRunes(low, 1) // ends in 'и'
		switch caseCode {
		case CaseGen, CaseDat, CasePre:
			return stem + "и", true
		case CaseAcc:
			return stem + "ю", true
		case CaseIns:
			return stem + "ей", true
		}
	case strings.HasSuffix(low, "ья"):
		stem := trimLastRunes(low, 1) // ends in 'ь'
		switch caseCode {
		case CaseGen:
			return stem + "и", true
		case CaseDat, CasePre:
			return stem + "е", true
		case CaseAcc:
			return stem + "ю", true
		case CaseIns:
			return stem + "ей", true
		}
	case strings.HasSuffix(low, "ея") || strings.HasSuffix(low, "оя") || strings.HasSuffix(low, "айя"):
		stem := trimLastRunes(low, 1)
		switch caseCode {
		case CaseGen:
			return stem + "и", true
		case CaseDat, CasePre:
			return stem + "е", true
		case CaseAcc:
			return stem + "ю", true
		case CaseIns:
			return stem + "ей", true
		}
	case last == 'я':
		stem := trimLastRunes(low, 1)
		switch caseCode {
		case CaseGen:
			return stem + "и", true
		case CaseDat, CasePre:
			return stem + "е", true
		case CaseAcc:
			return stem + "ю", true
		case CaseIns:
			return stem + "ей", true
		}
	default: // regular '-а'
		stem := trimLastRunes(low, 1)
		stemLast := lastRune(stem)
		switch caseCode {
		case CaseGen:
			if isSevenLetter(stemLast) {
				return stem + "и", true
			}
			return stem + "ы", true
		case CaseDat, CasePre:
			return stem + "е", true
		case CaseAcc:
			return stem + "у", true
		case CaseIns:
			if isFiveLetterSibilant(stemLast) {
				return stem + "ей", true
			}
			return stem + "ой", true
		}
	}
	return "", false
}

func inflectSecondThirdDeclension(low string, rs []rune, caseCode, gender uint8, animate bool) (string, bool) {
	last := rs[len(rs)-1]
	// -ий (Дмитрий, Маврикий).
	if strings.HasSuffix(low, "ий") {
		stem := trimLastRunes(low, 1) // ends in 'и'
		switch caseCode {
		case CaseGen:
			return stem + "я", true
		case CaseDat:
			return stem + "ю", true
		case CaseAcc:
			if animate {
				return stem + "я", true
			}
			return low, true
		case CaseIns:
			return stem + "ем", true
		case CasePre:
			return stem + "и", true
		}
	}
	// -й (Алексей, Сергей, Дубай, Ханой).
	if last == 'й' {
		stem := trimLastRunes(low, 1)
		switch caseCode {
		case CaseGen:
			return stem + "я", true
		case CaseDat:
			return stem + "ю", true
		case CaseAcc:
			if animate {
				return stem + "я", true
			}
			return low, true
		case CaseIns:
			return stem + "ем", true
		case CasePre:
			return stem + "е", true
		}
	}
	// -ь (3rd declension Fem vs soft 2nd declension Masc).
	if last == 'ь' {
		stem := trimLastRunes(low, 1)
		if gender == GenderFem || femSoftCities[low] {
			switch caseCode {
			case CaseGen, CaseDat, CasePre:
				return stem + "и", true
			case CaseAcc:
				return low, true
			case CaseIns:
				return low + "ю", true
			}
		}
		switch caseCode {
		case CaseGen:
			return stem + "я", true
		case CaseDat:
			return stem + "ю", true
		case CaseAcc:
			if animate {
				return stem + "я", true
			}
			return low, true
		case CaseIns:
			return stem + "ем", true
		case CasePre:
			return stem + "е", true
		}
	}
	// Consonant-final masculine 2nd declension (if last rune is Cyrillic consonant).
	if !isRussianVowel(last) {
		stem := fleetingStem(low, rs)
		stemLast := lastRune(stem)
		switch caseCode {
		case CaseGen:
			return stem + "а", true
		case CaseDat:
			return stem + "у", true
		case CaseAcc:
			if animate {
				return stem + "а", true
			}
			return low, true
		case CaseIns:
			if isFiveLetterSibilant(stemLast) {
				return stem + "ем", true
			}
			return stem + "ом", true
		case CasePre:
			return stem + "е", true
		}
	}
	return "", false
}

func fleetingStem(low string, rs []rune) string {
	// Fleeting vowel -ец -> -ц (Немец -> Немц, Американец -> Американц, Либерец -> Либерц),
	// excluding single-syllable roots like "Спец" (len <= 4).
	if strings.HasSuffix(low, "ец") && len(rs) >= 5 {
		base := trimLastRunes(low, 2)
		bLast := lastRune(base)
		// Guard against losing a vowel before another vowel ("боец" -> "бойц", avoid weird double vowel).
		if !isRussianVowel(bLast) {
			return base + "ц"
		}
	}
	return low
}

func resolvePrep(prep, inflected, lexemeKey, nomText string) string {
	useNa := lexemeKey == "forced:na" || countryUsesNa(lexemeKey, nomText)
	rs := []rune(strings.ToLower(inflected))
	var r0, r1 rune
	if len(rs) > 0 {
		r0 = rs[0]
	}
	if len(rs) > 1 {
		r1 = rs[1]
	}
	isCons := func(r rune) bool {
		return r != 0 && hasCyrillic(string(r)) && !isRussianVowel(r)
	}

	switch prep {
	case "в":
		if useNa {
			return "на " + inflected
		}
		if ((r0 == 'в' || r0 == 'ф') && isCons(r1)) ||
			(len(rs) >= 2 && (r0 == 'л' || r0 == 'р') && r1 == 'ь') {
			return "во " + inflected
		}
		return "в " + inflected
	case "из":
		if useNa {
			if (r0 == 'ш' || r0 == 'с' || r0 == 'щ') && (isCons(r1) || r1 == 'р') {
				return "со " + inflected
			}
			return "с " + inflected
		}
		return "из " + inflected
	case "с":
		if ((r0 == 'с' || r0 == 'з' || r0 == 'ш' || r0 == 'ж') && (isCons(r1) || inflected == "США")) ||
			(len(rs) >= 2 && (r0 == 'л' && r1 == 'ь')) ||
			(len(rs) >= 2 && r0 == 'м' && r1 == 'н') {
			return "со " + inflected
		}
		return "с " + inflected
	case "о":
		switch r0 {
		case 'а', 'и', 'о', 'у', 'э':
			return "об " + inflected
		default:
			return "о " + inflected
		}
	default:
		return prep + " " + inflected
	}
}

var knownFemNames = map[string]bool{
	"любовь": true, "нинель": true, "клэр": true, "грейс": true, "элиф": true,
	"зейнеп": true, "селин": true, "астрид": true, "ингрид": true, "манон": true,
	"беатрис": true, "нур": true, "ясмин": true, "линь": true, "мэй": true,
	"юйсинь": true, "чжиын": true, "соён": true, "меган": true, "кармен": true,
	"айгуль": true, "айгерим": true, "айшат": true, "алсу": true, "анук": true,
	"гульназ": true, "дениз": true, "зайнаб": true, "индира": true, "лакшми": true,
	"мишель": true, "надин": true, "патимат": true, "рахель": true, "софи": true,
	"тамар": true, "флёр": true, "хыонг": true, "чулпан": true, "яэль": true,
	"мирей": true, "кларисс": true, "шанталь": true, "алин": true, "адель": true,
	"наят": true, "шочитль": true, "ишчель": true, "ади": true, "михаль": true,
	"авигайль": true, "хафсат": true, "нгози": true, "эстель": true, "ширин": true,
	"инес": true, "алис": true, "луиз": true, "беатриче": true, "мелис": true,
	"аслы": true, "хуэй": true, "синьи": true, "мин": true, "ниамх": true,
}

var knownMascVowelNames = map[string]bool{
	"илья": true, "никита": true, "данила": true, "лука": true, "никола": true,
	"фома": true, "кузьма": true, "савва": true, "эмека": true, "арда": true,
	"костя": true, "ваня": true, "саня": true, "миша": true, "лёша": true,
	"муса": true, "адитья": true, "сурья": true, "кхамла": true, "ибрагима": true,
	"мусса": true, "мандла": true, "кава": true, "чуквуэмека": true, "обинна": true,
	"куаме": true, "реза": true, "дара": true, "бунми": true,
}

func guessFirstNameGender(firstRU string) uint8 {
	low := strings.ToLower(strings.TrimSpace(firstRU))
	if low == "" {
		return GenderUnknown
	}
	if knownMascVowelNames[low] {
		return GenderMasc
	}
	if knownFemNames[low] {
		return GenderFem
	}
	last := lastRune(low)
	if last == 'а' || last == 'я' {
		return GenderFem
	}
	return GenderMasc
}

// PatronymicFromFather derives the authentic Russian patronymic from a father's nominative Russian given name.
func PatronymicFromFather(fatherFirstRU string, female bool) string {
	name := strings.TrimSpace(fatherFirstRU)
	if name == "" {
		return ""
	}
	low := strings.ToLower(name)
	env := captureEnvelope(name)
	if !hasCyrillic(name) {
		return ""
	}

	// Curated irregular East Slavic patronymics.
	type patPair struct{ m, f string }
	irregular := map[string]patPair{
		"илья":    {"Ильич", "Ильинична"},
		"никита":  {"Никитич", "Никитична"},
		"фома":    {"Фомич", "Фоминична"},
		"лука":    {"Лукич", "Лукинична"},
		"кузьма":  {"Кузьмич", "Кузьминична"},
		"яков":    {"Яковлевич", "Яковлевна"},
		"павел":   {"Павлович", "Павловна"},
		"пётр":    {"Петрович", "Петровна"},
		"петр":    {"Петрович", "Петровна"},
		"лев":     {"Львович", "Львовна"},
		"данила":  {"Данилович", "Даниловна"},
		"гаврила": {"Гаврилович", "Гавриловна"},
		"михаил":  {"Михайлович", "Михайловна"},
	}
	if p, ok := irregular[low]; ok {
		if female {
			return env.apply(p.f)
		}
		return env.apply(p.m)
	}

	rs := []rune(low)
	last := rs[len(rs)-1]
	var mForm, fForm string
	switch {
	case strings.HasSuffix(low, "ий"):
		stem := trimLastRunes(low, 2)
		if low == "георгий" || low == "юрий" || low == "дмитрий" || low == "аркадий" || low == "геннадий" || low == "евгений" || low == "виталий" {
			mForm = stem + "иевич"
			fForm = stem + "иевна"
		} else if strings.HasSuffix(low, "илий") || strings.HasSuffix(low, "ерий") || strings.HasSuffix(low, "рий") {
			mForm = stem + "ьевич"
			fForm = stem + "ьевна"
		} else {
			mForm = stem + "ьевич"
			fForm = stem + "ьевна"
		}
	case last == 'й' || last == 'ь':
		stem := trimLastRunes(low, 1)
		mForm = stem + "евич"
		fForm = stem + "евна"
	case last == 'а' || last == 'я':
		stem := trimLastRunes(low, 1)
		if isFiveLetterSibilant(lastRune(stem)) {
			mForm = stem + "евич"
			fForm = stem + "евна"
		} else {
			mForm = stem + "ович"
			fForm = stem + "овна"
		}
	case isFiveLetterSibilant(last) && last != 'ц':
		mForm = low + "евич"
		fForm = low + "евна"
	default:
		mForm = low + "ович"
		fForm = low + "овна"
	}
	if female {
		return env.apply(fForm)
	}
	return env.apply(mForm)
}

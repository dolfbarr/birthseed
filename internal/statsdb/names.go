package statsdb

import (
	"strings"

	"birthseed/internal/kernel"
)

// GeneratedIdentity holds culturally authentic bilingual name and nationality fields.
type GeneratedIdentity struct {
	FirstNameEN   string
	LastNameEN    string
	FullNameEN    string
	FirstNameRU   string
	LastNameRU    string
	FullNameRU    string
	NationalityEN string
	NationalityRU string
	Culture       string
}

type biName struct {
	en string
	ru string
}

type culturePool struct {
	first []biName
	last  []biName
}

var fallbackMinimalPool = map[string]culturePool{
	"anglo": {
		first: []biName{{"Alex", "Алекс"}, {"Claire", "Клэр"}},
		last:  []biName{{"Brooks", "Брукс"}},
	},
}

func activeNameTables() (map[string]culturePool, map[string]string, map[string]biName, map[string]string, map[string]string) {
	if snap := namesRegistry.Load(); snap != nil {
		return snap.pools, snap.isoCulture, snap.nationality, snap.femOverrides, snap.neutralRU
	}
	return fallbackMinimalPool, nil, nil, nil, nil
}

// HasCulture reports whether iso3 has an explicit cultural name pool mapping.
func HasCulture(iso3 string) bool {
	_, isoMap, _, _, _ := activeNameTables()
	_, ok := isoMap[strings.ToUpper(strings.TrimSpace(iso3))]
	return ok
}

// HasNationality reports whether iso3 has an explicit bilingual EN/RU demonym entry.
func HasNationality(iso3 string) bool {
	_, _, natMap, _, _ := activeNameTables()
	_, ok := natMap[strings.ToUpper(strings.TrimSpace(iso3))]
	return ok
}

func resolveNationality(code string) biName {
	_, _, natMap, _, _ := activeNameTables()
	if nat, hasNat := natMap[code]; hasNat {
		return nat
	}
	if code == "" {
		return biName{"Citizen", "Гражданин"}
	}
	return biName{"Global Citizen", "Гражданин мира"}
}

// GenerateIdentity deterministically creates a culturally authentic bilingual full name and nationality for iso3.
func GenerateIdentity(rng *kernel.RNG, iso3 string) GeneratedIdentity {
	return GenerateIdentityForSex(rng, iso3, "")
}

// GenerateIdentityForSex deterministically selects a sex-matched (even=male, odd=female) culturally authentic
// bilingual first name paired with a surname and nationality for iso3.
func GenerateIdentityForSex(rng *kernel.RNG, iso3, sex string) GeneratedIdentity {
	pools, isoMap, _, _, _ := activeNameTables()
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := pools[culture]
	var f biName
	normSex := strings.ToLower(strings.TrimSpace(sex))
	switch {
	case (normSex == "male" || normSex == "man") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2]
	case (normSex == "female" || normSex == "woman") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2+1]
	default:
		f = pool.first[rng.IntN(len(pool.first))]
	}
	l := pool.last[rng.IntN(len(pool.last))]

	nat := resolveNationality(code)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    l.en,
		FullNameEN:    f.en + " " + l.en,
		FirstNameRU:   f.ru,
		LastNameRU:    l.ru,
		FullNameRU:    f.ru + " " + l.ru,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}

var surnameParticleSet = map[string]bool{
	"al": true, "ben": true, "bin": true, "da": true, "das": true, "de": true,
	"del": true, "della": true, "den": true, "der": true, "des": true, "di": true,
	"dos": true, "du": true, "el": true, "ibn": true, "la": true, "le": true,
	"st": true, "st.": true, "van": true, "von": true,
	"аль": true, "ван": true, "де": true, "фон": true,
}

// ExtractSurname extracts the trailing family surname (including multi-word nobiliary/preposition particles) from a bilingual full name.
func ExtractSurname(fullName string) string {
	fields := strings.Fields(strings.TrimSpace(fullName))
	if len(fields) == 0 {
		return ""
	}
	if len(fields) == 1 {
		return fields[0]
	}
	start := len(fields) - 1
	// Walk backward across at most 2 surname particles while keeping at least fields[0] as the given name.
	for step := 0; step < 2 && start > 1; step++ {
		prev := strings.ToLower(strings.TrimSpace(fields[start-1]))
		if !surnameParticleSet[prev] {
			break
		}
		start--
	}
	return strings.Join(fields[start:], " ")
}

// GenerateRelativeIdentity deterministically creates a culturally authentic bilingual relative identity
// sharing the protagonist's family surname in EN and RU. When female is non-nil, selects strictly from
// female (odd-indexed) or male (even-indexed) first names in the culture pool.
func GenerateRelativeIdentity(rng *kernel.RNG, iso3, surnameEN, surnameRU string, female *bool) GeneratedIdentity {
	pools, isoMap, _, _, _ := activeNameTables()
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture, ok := isoMap[code]
	if !ok {
		culture = "anglo"
	}
	pool := pools[culture]
	var f biName
	if female != nil && len(pool.first) >= 2 {
		half := len(pool.first) / 2
		idx := rng.IntN(half) * 2
		if *female {
			idx++
		}
		f = pool.first[idx]
	} else {
		f = pool.first[rng.IntN(len(pool.first))]
	}
	lastEN := strings.TrimSpace(surnameEN)
	lastRU := strings.TrimSpace(surnameRU)
	if lastEN == "" || lastRU == "" {
		l := pool.last[rng.IntN(len(pool.last))]
		if lastEN == "" {
			lastEN = l.en
		}
		if lastRU == "" {
			lastRU = l.ru
		}
	}
	if female != nil {
		declClass := inferSlavicDeclensionClass(lastEN, lastRU, culture)
		if declClass != "" {
			lastEN = InflectSurnameEN(lastEN, declClass, *female)
			lastRU = InflectSurnameRU(lastRU, declClass, *female)
		}
	}
	nat := resolveNationality(code)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: nat.en,
		NationalityRU: nat.ru,
		Culture:       culture,
	}
}

// HasCulturePool reports whether poolID exists in the naming registry.
func HasCulturePool(poolID string) bool {
	pools, _, _, _, _ := activeNameTables()
	_, ok := pools[strings.TrimSpace(poolID)]
	return ok
}

// CulturePoolCounts returns (firstNamesTotal, lastNamesTotal) for poolID.
func CulturePoolCounts(poolID string) (int, int) {
	pools, _, _, _, _ := activeNameTables()
	p, ok := pools[strings.TrimSpace(poolID)]
	if !ok {
		return 0, 0
	}
	return len(p.first), len(p.last)
}

// ResolveNationalityForSex returns EN/RU bilingual demonyms with natural feminine Russian inflection when female=true.
func ResolveNationalityForSex(iso3 string, female bool) (string, string) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	nat := resolveNationality(code)
	if !female {
		return nat.en, nat.ru
	}
	_, _, _, femMap, _ := activeNameTables()
	if ov, ok := femMap[nat.ru]; ok {
		return nat.en, ov
	}
	ru := nat.ru
	switch {
	case strings.HasPrefix(ru, "Житель "):
		return nat.en, "Жительница " + strings.TrimPrefix(ru, "Житель ")
	case ru == "Гражданин" || ru == "Гражданин мира":
		return nat.en, strings.Replace(ru, "Гражданин", "Гражданка", 1)
	case strings.HasSuffix(ru, "анин"):
		return nat.en, strings.TrimSuffix(ru, "анин") + "анка"
	case strings.HasSuffix(ru, "янин"):
		return nat.en, strings.TrimSuffix(ru, "янин") + "янка"
	case strings.HasSuffix(ru, "еец"):
		return nat.en, strings.TrimSuffix(ru, "еец") + "ейка"
	case strings.HasSuffix(ru, "иец"):
		return nat.en, strings.TrimSuffix(ru, "иец") + "ийка"
	case strings.HasSuffix(ru, "аец"):
		return nat.en, strings.TrimSuffix(ru, "аец") + "айка"
	case strings.HasSuffix(ru, "ец"):
		return nat.en, strings.TrimSuffix(ru, "ец") + "ка"
	}
	return nat.en, ru
}

// ResolveNationalityForGender resolves EN and RU demonyms honoring masculine, feminine, and non-binary identities.
func ResolveNationalityForGender(iso3, genderIdentity string) (string, string) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	switch strings.ToLower(strings.TrimSpace(genderIdentity)) {
	case "woman", "fem", "female":
		return ResolveNationalityForSex(code, true)
	case "non_binary", "nb", "plural":
		_, _, _, _, neutMap := activeNameTables()
		nat := resolveNationality(code)
		if ov, ok := neutMap[code]; ok {
			return nat.en, ov
		}
		if strings.HasPrefix(nat.ru, "Житель ") {
			return nat.en, "Из " + strings.TrimPrefix(nat.ru, "Житель ")
		}
		if nat.ru == "" || strings.HasPrefix(nat.ru, "Гражданин") {
			return nat.en, "Житель"
		}
		return nat.en, "Человек (" + nat.ru + ")"
	default:
		return ResolveNationalityForSex(code, false)
	}
}

// PatronymicFromFather derives the authentic Russian patronymic from an East Slavic father's nominative given name.
func PatronymicFromFather(fatherFirstRU string, female bool) string {
	name := strings.TrimSpace(fatherFirstRU)
	if name == "" {
		return ""
	}
	low := strings.ToLower(name)
	type patPair struct{ m, f string }
	irregular := map[string]patPair{
		"илья": {"Ильич", "Ильинична"}, "никита": {"Никитич", "Никитична"},
		"фома": {"Фомич", "Фоминична"}, "лука": {"Лукич", "Лукинична"},
		"кузьма": {"Кузьмич", "Кузьминична"}, "яков": {"Яковлевич", "Яковлевна"},
		"павел": {"Павлович", "Павловна"}, "пётр": {"Петрович", "Петровна"},
		"петр": {"Петрович", "Петровна"}, "лев": {"Львович", "Львовна"},
		"данила": {"Данилович", "Даниловна"}, "михаил": {"Михайлович", "Михайловна"},
	}
	if p, ok := irregular[low]; ok {
		if female {
			return p.f
		}
		return p.m
	}
	rs := []rune(low)
	if len(rs) < 2 {
		return ""
	}
	// Reject non-Cyrillic father names cleanly.
	for _, r := range rs {
		if r < 'а' || r > 'я' {
			if r != 'ё' {
				return ""
			}
		}
	}
	last := rs[len(rs)-1]
	title := func(s string) string {
		r := []rune(s)
		if len(r) == 0 {
			return s
		}
		// Uppercase first Cyrillic rune matching А..Я / Ё.
		if r[0] >= 'а' && r[0] <= 'я' {
			r[0] -= 'а' - 'А'
		} else if r[0] == 'ё' {
			r[0] = 'Ё'
		}
		return string(r)
	}
	var mForm, fForm string
	switch {
	case strings.HasSuffix(low, "ий"):
		stem := string(rs[:len(rs)-2])
		if low == "георгий" || low == "дмитрий" || low == "аркадий" || low == "геннадий" {
			mForm, fForm = stem+"иевич", stem+"иевна"
		} else {
			mForm, fForm = stem+"ьевич", stem+"ьевна"
		}
	case last == 'й' || last == 'ь':
		stem := string(rs[:len(rs)-1])
		mForm, fForm = stem+"евич", stem+"евна"
	case last == 'а' || last == 'я':
		stem := string(rs[:len(rs)-1])
		sLast := rs[len(rs)-2]
		if sLast == 'ж' || sLast == 'ч' || sLast == 'ш' || sLast == 'щ' || sLast == 'ц' {
			mForm, fForm = stem+"евич", stem+"евна"
		} else {
			mForm, fForm = stem+"ович", stem+"овна"
		}
	case last == 'ж' || last == 'ч' || last == 'ш' || last == 'щ':
		mForm, fForm = low+"евич", low+"евна"
	default:
		mForm, fForm = low+"ович", low+"овна"
	}
	if female {
		return title(fForm)
	}
	return title(mForm)
}

func inferSlavicDeclensionClass(lastEN, lastRU, culture string) string {
	lowerEN := strings.ToLower(lastEN)
	for _, suf := range []string{"ский", "цкий", "ская", "цкая"} {
		if strings.HasSuffix(lastRU, suf) {
			return "slavic_adjectival"
		}
	}
	for _, suf := range []string{"sky", "ski", "cki", "skaya", "ska", "cka"} {
		if strings.HasSuffix(lowerEN, suf) {
			return "slavic_adjectival"
		}
	}
	if isSlavicDeclensionCulture(culture) {
		for _, suf := range []string{"ов", "ев", "ёв", "ин", "ын", "ова", "ева", "ёва", "ина", "ына"} {
			if strings.HasSuffix(lastRU, suf) {
				return "slavic_possessive"
			}
		}
		for _, suf := range []string{"ov", "ev", "in", "yn", "ova", "eva", "ina", "yna"} {
			if strings.HasSuffix(lowerEN, suf) {
				return "slavic_possessive"
			}
		}
	}
	return ""
}

func isSlavicDeclensionCulture(culture string) bool {
	switch culture {
	case "east_slavic", "west_slavic", "balkan_slavic", "volga_tatar", "north_caucasus", "central_asian_turkic":
		return true
	default:
		return false
	}
}

// InflectSurnameEN applies bi-directional EN Slavic surname inflection:
// adds feminine suffixes when female=true and strips them back to masculine stems when female=false.
func InflectSurnameEN(surname, declClass string, female bool) string {
	s := strings.TrimSpace(surname)
	if s == "" {
		return s
	}
	lower := strings.ToLower(s)
	if !female {
		switch declClass {
		case "slavic_possessive":
			for _, suf := range []string{"ova", "eva", "ina", "yna"} {
				if strings.HasSuffix(lower, suf) && len(s) > len(suf) {
					return s[:len(s)-1]
				}
			}
		case "slavic_adjectival":
			switch {
			case strings.HasSuffix(lower, "skaya") && len(s) > 5:
				return s[:len(s)-5] + "sky"
			case strings.HasSuffix(lower, "cka") && len(s) > 3:
				return s[:len(s)-1] + "i"
			case strings.HasSuffix(lower, "ska") && len(s) > 3:
				return s[:len(s)-1] + "i"
			case strings.HasSuffix(lower, "na") && len(s) > 3:
				return s[:len(s)-1] + "y"
			}
		}
		return s
	}
	switch declClass {
	case "slavic_possessive":
		for _, suf := range []string{"ov", "ev", "in", "yn"} {
			if strings.HasSuffix(lower, suf) {
				return s + "a"
			}
		}
	case "slavic_adjectival":
		switch {
		case strings.HasSuffix(lower, "sky"):
			return s[:len(s)-3] + "skaya"
		case strings.HasSuffix(lower, "cki"):
			return s[:len(s)-1] + "a"
		case strings.HasSuffix(lower, "ski"):
			return s[:len(s)-1] + "a"
		case strings.HasSuffix(lower, "ny"):
			return s[:len(s)-1] + "a"
		}
	}
	return s
}

// InflectSurnameRU applies bi-directional Russian surname inflection according to Rosenthal/Gramota.ru DeclensionClass:
// adds feminine suffixes when female=true and de-inflects feminine suffixes back to masculine when female=false.
func InflectSurnameRU(surname, declClass string, female bool) string {
	s := strings.TrimSpace(surname)
	if s == "" {
		return s
	}
	if !female {
		switch declClass {
		case "slavic_possessive":
			for _, suf := range []string{"ова", "ева", "ёва", "ина", "ына"} {
				if strings.HasSuffix(s, suf) && len(s) > len(suf) {
					return strings.TrimSuffix(s, "а")
				}
			}
		case "slavic_adjectival":
			switch {
			case strings.HasSuffix(s, "ская"):
				return strings.TrimSuffix(s, "ая") + "ий"
			case strings.HasSuffix(s, "цкая"):
				return strings.TrimSuffix(s, "ая") + "ий"
			case strings.HasSuffix(s, "ая") && len(s) > len("ая"):
				return strings.TrimSuffix(s, "ая") + "ой"
			case strings.HasSuffix(s, "на") && len(s) > len("на"):
				return strings.TrimSuffix(s, "а") + "ы"
			}
		}
		return s
	}
	switch declClass {
	case "slavic_possessive":
		for _, suf := range []string{"ов", "ев", "ёв", "ин", "ын"} {
			if strings.HasSuffix(s, suf) {
				return s + "а"
			}
		}
	case "slavic_adjectival":
		switch {
		case strings.HasSuffix(s, "ский"):
			return strings.TrimSuffix(s, "ий") + "ая"
		case strings.HasSuffix(s, "цкий"):
			return strings.TrimSuffix(s, "ий") + "ая"
		case strings.HasSuffix(s, "ой"):
			return strings.TrimSuffix(s, "ой") + "ая"
		case strings.HasSuffix(s, "ны"):
			return strings.TrimSuffix(s, "ы") + "а"
		}
	}
	return s
}

// GenerateIdentityForPool creates a sex-matched identity drawn explicitly from poolID and iso3 citizenship.
func GenerateIdentityForPool(rng *kernel.RNG, iso3, poolID, sex, declClass string) GeneratedIdentity {
	pools, isoMap, _, _, _ := activeNameTables()
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture := strings.TrimSpace(poolID)
	pool, ok := pools[culture]
	if !ok {
		culture, ok = isoMap[code]
		if !ok {
			culture = "anglo"
		}
		pool = pools[culture]
	}
	normSex := strings.ToLower(strings.TrimSpace(sex))
	isFemale := normSex == "female" || normSex == "woman"
	var f biName
	switch {
	case (normSex == "male" || normSex == "man") && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2]
	case isFemale && len(pool.first) >= 2:
		half := len(pool.first) / 2
		f = pool.first[rng.IntN(half)*2+1]
	default:
		f = pool.first[rng.IntN(len(pool.first))]
	}
	l := pool.last[rng.IntN(len(pool.last))]
	lastEN := InflectSurnameEN(l.en, declClass, isFemale)
	lastRU := InflectSurnameRU(l.ru, declClass, isFemale)
	natEN, natRU := ResolveNationalityForSex(code, isFemale)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: natEN,
		NationalityRU: natRU,
		Culture:       culture,
	}
}

// GenerateRelativeIdentityForPool creates a sex-matched relative using poolID given name and inflected/supplied family surname.
func GenerateRelativeIdentityForPool(rng *kernel.RNG, iso3, poolID, surnameEN, surnameRU, declClass string, female *bool) GeneratedIdentity {
	pools, isoMap, _, _, _ := activeNameTables()
	code := strings.ToUpper(strings.TrimSpace(iso3))
	culture := strings.TrimSpace(poolID)
	pool, ok := pools[culture]
	if !ok {
		culture, ok = isoMap[code]
		if !ok {
			culture = "anglo"
		}
		pool = pools[culture]
	}
	isFemale := false
	var f biName
	if female != nil && len(pool.first) >= 2 {
		isFemale = *female
		half := len(pool.first) / 2
		idx := rng.IntN(half) * 2
		if isFemale {
			idx++
		}
		f = pool.first[idx]
	} else {
		f = pool.first[rng.IntN(len(pool.first))]
	}
	lastEN := strings.TrimSpace(surnameEN)
	lastRU := strings.TrimSpace(surnameRU)
	if lastEN == "" || lastRU == "" {
		l := pool.last[rng.IntN(len(pool.last))]
		if lastEN == "" {
			lastEN = l.en
		}
		if lastRU == "" {
			lastRU = l.ru
		}
	}
	if female != nil {
		lastEN = InflectSurnameEN(lastEN, declClass, *female)
		lastRU = InflectSurnameRU(lastRU, declClass, *female)
	}
	natEN, natRU := ResolveNationalityForSex(code, isFemale)
	return GeneratedIdentity{
		FirstNameEN:   f.en,
		LastNameEN:    lastEN,
		FullNameEN:    f.en + " " + lastEN,
		FirstNameRU:   f.ru,
		LastNameRU:    lastRU,
		FullNameRU:    f.ru + " " + lastRU,
		NationalityEN: natEN,
		NationalityRU: natRU,
		Culture:       culture,
	}
}

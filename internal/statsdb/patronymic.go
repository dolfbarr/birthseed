package statsdb

import (
	"strings"
	"unicode"
)

type patCapEnvelope struct {
	allUpper bool
	title    bool
}

func capturePatEnvelope(s string) patCapEnvelope {
	rs := []rune(s)
	if len(rs) == 0 {
		return patCapEnvelope{}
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
	return patCapEnvelope{allUpper: hasLetter && allUpper, title: title}
}

func (e patCapEnvelope) apply(s string) string {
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

func hasCyrillicRune(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

func lastPatRune(s string) rune {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0
	}
	return rs[len(rs)-1]
}

func trimLastPatRunes(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return ""
	}
	return string(rs[:len(rs)-n])
}

func isPatFiveLetterSibilant(r rune) bool {
	switch unicode.ToLower(r) {
	case 'ж', 'ч', 'ш', 'щ', 'ц':
		return true
	default:
		return false
	}
}

// russianPatronymicFromFather derives the Russian patronymic from a father's nominative Russian given name
// using pure stdlib suffix rules with 100% parity with internal/i18n/rumorph.PatronymicFromFather.
func russianPatronymicFromFather(fatherFirstRU string, female bool) string {
	name := strings.TrimSpace(fatherFirstRU)
	if name == "" {
		return ""
	}
	low := strings.ToLower(name)
	env := capturePatEnvelope(name)
	if !hasCyrillicRune(name) {
		return ""
	}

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
		stem := trimLastPatRunes(low, 2)
		if low == "георгий" || low == "дмитрий" || low == "аркадий" || low == "геннадий" {
			mForm = stem + "иевич"
			fForm = stem + "иевна"
		} else {
			mForm = stem + "ьевич"
			fForm = stem + "ьевна"
		}
	case last == 'й' || last == 'ь':
		stem := trimLastPatRunes(low, 1)
		mForm = stem + "евич"
		fForm = stem + "евна"
	case last == 'а' || last == 'я':
		stem := trimLastPatRunes(low, 1)
		if isPatFiveLetterSibilant(lastPatRune(stem)) {
			mForm = stem + "евич"
			fForm = stem + "евна"
		} else {
			mForm = stem + "ович"
			fForm = stem + "овна"
		}
	case isPatFiveLetterSibilant(last) && last != 'ц':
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

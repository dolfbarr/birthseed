package rumorph

import (
	"strings"
	"unicode"
)

type nameParadigm struct {
	cases  [6]string
	gender uint8
}

var irregularFirstNames = map[string]nameParadigm{
	"любовь": {cases: [6]string{"Любовь", "Любови", "Любови", "Любовь", "Любовью", "Любови"}, gender: GenderFem},
	"нинель": {cases: [6]string{"Нинель", "Нинели", "Нинели", "Нинель", "Нинелью", "Нинели"}, gender: GenderFem},
	"лев":    {cases: [6]string{"Лев", "Льва", "Льву", "Льва", "Львом", "Льве"}, gender: GenderMasc},
	"павел":  {cases: [6]string{"Павел", "Павла", "Павлу", "Павла", "Павлом", "Павле"}, gender: GenderMasc},
	"пётр":   {cases: [6]string{"Пётр", "Петра", "Петру", "Петра", "Петром", "Петре"}, gender: GenderMasc},
	"петр":   {cases: [6]string{"Пётр", "Петра", "Петру", "Петра", "Петром", "Петре"}, gender: GenderMasc},
	"илья":   {cases: [6]string{"Илья", "Ильи", "Илье", "Илью", "Ильёй", "Илье"}, gender: GenderMasc},
	"никита": {cases: [6]string{"Никита", "Никиты", "Никите", "Никиту", "Никитой", "Никите"}, gender: GenderMasc},
	"данила": {cases: [6]string{"Данила", "Данилы", "Даниле", "Данилу", "Данилой", "Даниле"}, gender: GenderMasc},
	"лука":   {cases: [6]string{"Лука", "Луки", "Луке", "Луку", "Лукой", "Луке"}, gender: GenderMasc},
	"никола": {cases: [6]string{"Никола", "Николы", "Николе", "Николу", "Николой", "Николе"}, gender: GenderMasc},
	"фома":   {cases: [6]string{"Фома", "Фомы", "Фоме", "Фому", "Фомой", "Фоме"}, gender: GenderMasc},
	"кузьма": {cases: [6]string{"Кузьма", "Кузьмы", "Кузьме", "Кузьму", "Кузьмой", "Кузьме"}, gender: GenderMasc},
}

var roleParadigms = map[string][6]string{
	"ведущий системный архитектор": {
		"Ведущий системный архитектор",
		"Ведущего системного архитектора",
		"Ведущему системному архитектору",
		"Ведущего системного архитектора",
		"Ведущим системным архитектором",
		"Ведущем системном архитекторе",
	},
	"управляющий недвижимостью": {
		"Управляющий недвижимостью",
		"Управляющего недвижимостью",
		"Управляющему недвижимостью",
		"Управляющего недвижимостью",
		"Управляющим недвижимостью",
		"Управляющем недвижимостью",
	},
	"вице-президент по финансам": {
		"Вице-президент по финансам",
		"Вице-президента по финансам",
		"Вице-президенту по финансам",
		"Вице-президента по финансам",
		"Вице-президентом по финансам",
		"Вице-президенте по финансам",
	},
	"инженер-программист": {
		"Инженер-программист",
		"Инженера-программиста",
		"Инженеру-программисту",
		"Инженера-программиста",
		"Инженером-программистом",
		"Инженере-программисте",
	},
	"специалист it-поддержки": {
		"Специалист IT-поддержки",
		"Специалиста IT-поддержки",
		"Специалисту IT-поддержки",
		"Специалиста IT-поддержки",
		"Специалистом IT-поддержки",
		"Специалисте IT-поддержки",
	},
	"главный конструктор обороны": {
		"Главный конструктор обороны",
		"Главного конструктора обороны",
		"Главному конструктору обороны",
		"Главного конструктора обороны",
		"Главным конструктором обороны",
		"Главном конструкторе обороны",
	},
	"главный врач": {
		"Главный врач",
		"Главного врача",
		"Главному врачу",
		"Главного врача",
		"Главным врачом",
		"Главном враче",
	},
	"финансовый директор": {
		"Финансовый директор",
		"Финансового директора",
		"Финансовому директору",
		"Финансового директора",
		"Финансовым директором",
		"Финансовом директоре",
	},
	"генеральный директор": {
		"Генеральный директор",
		"Генерального директора",
		"Генеральному директору",
		"Генерального директора",
		"Генеральным директором",
		"Генеральном директоре",
	},
	"старший научный сотрудник": {
		"Старший научный сотрудник",
		"Старшего научного сотрудника",
		"Старшему научному сотруднику",
		"Старшего научного сотрудника",
		"Старшим научным сотрудником",
		"Старшем научном сотруднике",
	},
}

func lookupRole(name string, caseCode, _ uint8) (string, bool) {
	if caseCode > CasePre {
		return name, true
	}
	low := strings.ToLower(strings.TrimSpace(name))
	if p, ok := roleParadigms[low]; ok {
		return p[caseCode], true
	}
	return "", false
}

var rolePrepositions = map[string]bool{
	"по": true, "в": true, "во": true, "с": true, "из": true, "для": true, "на": true, "и": true, "от": true,
}

var invariantRoleModifiers = map[string]bool{
	"обороны": true, "финансов": true, "данных": true, "недвижимостью": true, "рисков": true,
	"проектов": true, "продукта": true, "продаж": true, "кадров": true, "персонала": true,
	"поддержки": true, "отдела": true, "компании": true, "безопасности": true, "качества": true,
}

func inflectRolePhrase(phrase string, caseCode uint8) string {
	// Keep parenthetical qualifier (e.g. "Старший инженер (R4)") untouched.
	base := phrase
	suffix := ""
	if idx := strings.IndexByte(phrase, '('); idx > 0 {
		base = strings.TrimSpace(phrase[:idx])
		suffix = " " + strings.TrimSpace(phrase[idx:])
	}

	toks := strings.Fields(base)
	if len(toks) == 0 {
		return phrase
	}
	out := make([]string, len(toks))
	frozen := false
	for i, tok := range toks {
		low := strings.ToLower(tok)
		if frozen {
			out[i] = tok
			continue
		}
		if i > 0 && (rolePrepositions[low] || invariantRoleModifiers[low] || containsLatin(tok)) {
			frozen = true
			out[i] = tok
			continue
		}
		if i > 0 && isAdjectiveNom(toks[i-1]) {
			// Head noun right after adjective(s); inflect head noun and freeze trailing genitive qualifiers.
			out[i] = inflectAlgorithmic(tok, caseCode, GenderMasc, ClassRole, "", true)
			frozen = true
			continue
		}
		if !isAdjectiveNom(tok) && i == 0 && len(toks) > 1 {
			// Noun at start followed by genitive/prepositional modifiers (e.g. "Директор по маркетингу").
			out[i] = inflectAlgorithmic(tok, caseCode, GenderMasc, ClassRole, "", true)
			frozen = true
			continue
		}
		out[i] = inflectAlgorithmic(tok, caseCode, GenderMasc, ClassRole, "", true)
	}
	return strings.Join(out, " ") + suffix
}

func containsLatin(s string) bool {
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			return true
		}
	}
	return false
}

func isAdjectiveNom(tok string) bool {
	if strings.ContainsRune(tok, '-') {
		return false
	}
	low := strings.ToLower(tok)
	for _, suf := range []string{"ый", "ий", "ой", "ое", "ее", "ая", "яя"} {
		if strings.HasSuffix(low, suf) && len([]rune(low)) > 3 {
			return true
		}
	}
	// Participle-like nominalized roles ("Управляющий", "Заведующий").
	return strings.HasSuffix(low, "ющий") || strings.HasSuffix(low, "ящий")
}

// Unused unicode reference guard eliminated if needed; verify helper cleanly.
var _ = unicode.IsUpper

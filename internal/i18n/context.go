package i18n

import "strings"

// Case identifies a Russian grammatical case.
type Case uint8

const (
	CaseNom Case = iota // Nominative (кто? что?)
	CaseGen             // Genitive (кого? чего?)
	CaseDat             // Dative (кому? чему?)
	CaseAcc             // Accusative (кого? что?)
	CaseIns             // Instrumental (кем? чем?)
	CasePre             // Prepositional (о ком? о чём?)
)

// ParseCase converts a lowercase template case tag into a Case constant.
func ParseCase(tag string) (Case, bool) {
	switch strings.ToLower(strings.TrimSpace(tag)) {
	case "nom":
		return CaseNom, true
	case "gen":
		return CaseGen, true
	case "dat":
		return CaseDat, true
	case "acc":
		return CaseAcc, true
	case "ins":
		return CaseIns, true
	case "pre", "loc":
		return CasePre, true
	default:
		return CaseNom, false
	}
}

// CaseTag returns the canonical 3-letter tag for c.
func CaseTag(c Case) string {
	switch c {
	case CaseGen:
		return "gen"
	case CaseDat:
		return "dat"
	case CaseAcc:
		return "acc"
	case CaseIns:
		return "ins"
	case CasePre:
		return "pre"
	default:
		return "nom"
	}
}

// Gender identifies grammatical agreement gender for actors, nouns, and countries.
type Gender uint8

const (
	GenderUnknown Gender = iota
	GenderMasc           // Masculine (also default fallback)
	GenderFem            // Feminine
	GenderNeut           // Neuter (Марокко, Перу, Чили)
	GenderPlural         // Plural (США, Нидерланды, non-binary plural)
)

// ParseGender converts common pack or model gender identifiers into a Gender constant.
func ParseGender(s string) Gender {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "masc", "masculine", "male", "man", "m":
		return GenderMasc
	case "fem", "feminine", "female", "woman", "f":
		return GenderFem
	case "neut", "neuter", "n":
		return GenderNeut
	case "pl", "plural", "nb", "nb_plural", "non_binary":
		return GenderPlural
	default:
		return GenderUnknown
	}
}

// EntityClass hints the morphological class of a parameter string for declension rules.
type EntityClass uint8

const (
	ClassGeneric EntityClass = iota
	ClassPersonFirst
	ClassPersonPatronymic
	ClassPersonLast
	ClassPersonFull
	ClassCity
	ClassCountry
	ClassRole
	ClassOrg
	ClassItem
)

// Param carries typed value plus grammatical metadata for rich template rendering.
type Param struct {
	Text      string
	IntVal    int64
	HasInt    bool
	Gender    Gender
	Class     EntityClass
	LexemeKey string
	Culture   string
	Animate   bool
}

// RenderContext holds full grammatical context passed to Catalog.RenderCtx.
type RenderContext struct {
	ActorGender Gender
	Params      map[string]Param
	PluralN     *int64
}

// MorphEngine decouples concrete inflection implementations (e.g. rumorph) from internal/i18n
// while preserving strict acyclic package isolation.
type MorphEngine interface {
	Inflect(text string, caseCode uint8, genderCode uint8, classCode uint8, lexemeKey string, culture string, animate bool) string
	AgreePrep(prep string, inflected string, lexemeKey string, nomText string) string
	GuessFirstNameGender(firstNameRU string) uint8
	GuessEntityGender(text string, classCode uint8, lexemeKey string) uint8
}

// PluralizeRU selects one/few/many strictly using CLDR cardinal Russian rules.
func PluralizeRU(n int64, one, few, many string) string {
	switch PluralCategoryFor("ru", n) {
	case PluralOne:
		return one
	case PluralFew:
		return few
	default:
		return many
	}
}

// FormatAgeRU returns the grammatically pluralized Russian unit word for age ("год"/"года"/"лет").
// When genitive is true ("в возрасте X ..."), RU requires "года" for one and "лет" for few/many.
func FormatAgeRU(age int, genitive bool) string {
	n := int64(age)
	if n < 0 {
		n = 0
	}
	if genitive {
		return PluralizeRU(n, "года", "лет", "лет")
	}
	return PluralizeRU(n, "год", "года", "лет")
}

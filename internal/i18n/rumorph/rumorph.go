// Package rumorph provides a deterministic, zero-dependency Russian 6-case morphological inflector,
// preposition euphony resolver, Slavic patronymic builder, and grammatical gender classifier.
package rumorph

import "strings"

// Grammatical cases matching internal/i18n.Case values.
const (
	CaseNom uint8 = 0 // Nominative (кто? что?)
	CaseGen uint8 = 1 // Genitive (кого? чего?)
	CaseDat uint8 = 2 // Dative (кому? чему?)
	CaseAcc uint8 = 3 // Accusative (кого? что?)
	CaseIns uint8 = 4 // Instrumental (кем? чем?)
	CasePre uint8 = 5 // Prepositional (о ком? о чём?)
)

// Grammatical genders matching internal/i18n.Gender values.
const (
	GenderUnknown uint8 = 0
	GenderMasc    uint8 = 1
	GenderFem     uint8 = 2
	GenderNeut    uint8 = 3
	GenderPlural  uint8 = 4
)

// Entity classes matching internal/i18n.EntityClass values.
const (
	ClassGeneric          uint8 = 0
	ClassPersonFirst      uint8 = 1
	ClassPersonPatronymic uint8 = 2
	ClassPersonLast       uint8 = 3
	ClassPersonFull       uint8 = 4
	ClassCity             uint8 = 5
	ClassCountry          uint8 = 6
	ClassRole             uint8 = 7
	ClassOrg              uint8 = 8
	ClassItem             uint8 = 9
)

// Engine implements i18n.MorphEngine via Tier-1 curated tables and Tier-2 algorithmic rules.
type Engine struct{}

// New constructs a stateless, deterministic Russian morphology engine.
func New() *Engine {
	return &Engine{}
}

// Inflect declines text into caseCode using explicit Tier-1 lookup tables first
// and deterministic Tier-2 Russian declension algorithms second.
func (e *Engine) Inflect(
	text string,
	caseCode uint8,
	genderCode uint8,
	classCode uint8,
	lexemeKey string,
	culture string,
	animate bool,
) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || caseCode == CaseNom || caseCode > CasePre {
		return text
	}

	env := captureEnvelope(trimmed)
	effGender := genderCode
	effAnim := animate || classCode == ClassPersonFirst || classCode == ClassPersonPatronymic ||
		classCode == ClassPersonLast || classCode == ClassPersonFull || classCode == ClassRole

	// Tier 1: curated tables by lexemeKey or canonical lowercase text.
	if classCode == ClassCountry || strings.HasPrefix(lexemeKey, "iso3:") || strings.HasPrefix(lexemeKey, "modern.country.") {
		if entry, ok := lookupCountry(trimmed, lexemeKey); ok {
			return env.apply(entry.cases[caseCode])
		}
	}
	if classCode == ClassCity || strings.HasPrefix(lexemeKey, "modern.city.") {
		if res, ok := lookupCity(trimmed, caseCode); ok {
			return env.apply(res)
		}
	}
	if classCode == ClassRole || strings.HasPrefix(lexemeKey, "modern.career.") {
		if res, ok := lookupRole(trimmed, caseCode, effGender); ok {
			return env.apply(res)
		}
		if res := inflectRolePhrase(trimmed, caseCode); res != "" {
			return res
		}
	}
	if classCode == ClassPersonFirst || classCode == ClassPersonFull {
		if p, ok := irregularFirstNames[strings.ToLower(trimmed)]; ok {
			return env.apply(p.cases[caseCode])
		}
	}

	// Infer gender/class when caller supplies ClassGeneric or GenderUnknown.
	if effGender == GenderUnknown {
		effGender = e.GuessEntityGender(trimmed, classCode, lexemeKey)
	}
	if effGender == GenderUnknown {
		effGender = GenderMasc
	}

	// Tier 2: algorithmic inflector (multi-word, hyphenated, declension classes).
	return inflectAlgorithmic(trimmed, caseCode, effGender, classCode, culture, effAnim)
}

// AgreePrep selects the euphonic Russian preposition ("в"/"во"/"на", "из"/"с"/"со", "с"/"со", "о"/"об")
// paired with the already-inflected noun phrase.
func (e *Engine) AgreePrep(prep string, inflected string, lexemeKey string, nomText string) string {
	inf := strings.TrimSpace(inflected)
	if inf == "" {
		return prep
	}
	return resolvePrep(strings.ToLower(strings.TrimSpace(prep)), inf, lexemeKey, strings.TrimSpace(nomText))
}

// GuessFirstNameGender infers grammatical gender (Masc/Fem/Plural/Unknown) from a Russian given name.
func (e *Engine) GuessFirstNameGender(firstNameRU string) uint8 {
	return guessFirstNameGender(firstNameRU)
}

// GuessEntityGender infers grammatical gender from curated country/city/person rules.
func (e *Engine) GuessEntityGender(text string, classCode uint8, lexemeKey string) uint8 {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return GenderUnknown
	}
	if classCode == ClassCountry || strings.HasPrefix(lexemeKey, "iso3:") || strings.HasPrefix(lexemeKey, "modern.country.") {
		if entry, ok := lookupCountry(trimmed, lexemeKey); ok {
			return entry.gender
		}
	}
	if classCode == ClassCity || strings.HasPrefix(lexemeKey, "modern.city.") {
		low := strings.ToLower(trimmed)
		if pluraleTantumCities[low] {
			return GenderPlural
		}
		if femSoftCities[low] {
			return GenderFem
		}
		if endsInAnySuffix(low, []string{"а", "я"}) && !indeclCitySet[low] {
			return GenderFem
		}
		return GenderMasc
	}
	if classCode == ClassPersonFirst || classCode == ClassPersonFull {
		toks := strings.Fields(trimmed)
		if len(toks) > 0 {
			if g := guessFirstNameGender(toks[0]); g != GenderUnknown {
				return g
			}
			// Check second token if unisex first name + Slavic gendered surname (-а/-ая).
			if len(toks) >= 2 {
				lastLow := strings.ToLower(toks[len(toks)-1])
				for _, femSuf := range []string{"ова", "ева", "ёва", "ина", "ына", "ская", "цкая"} {
					if strings.HasSuffix(lastLow, femSuf) {
						return GenderFem
					}
				}
			}
		}
		return GenderMasc
	}
	low := strings.ToLower(trimmed)
	if strings.HasSuffix(low, "ия") || strings.HasSuffix(low, "а") || strings.HasSuffix(low, "я") {
		return GenderFem
	}
	if strings.HasSuffix(low, "о") || strings.HasSuffix(low, "е") {
		return GenderNeut
	}
	return GenderMasc
}

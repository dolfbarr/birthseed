package i18n

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type directiveKind uint8

const (
	dirParam directiveKind = iota
	dirPrep
	dirGender
	dirPlural
)

type parsedDirective struct {
	Kind     directiveKind
	Param    string
	Case     Case
	HasCase  bool
	Prep     string
	HasParam bool
	Forms    []string
}

func isValidIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		isAlpha := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
		isDigit := r >= '0' && r <= '9'
		if i == 0 && !isAlpha {
			return false
		}
		if !isAlpha && !isDigit && r != '_' {
			return false
		}
	}
	return true
}

func isValidPrep(p string) bool {
	switch p {
	case "в", "из", "с", "о":
		return true
	default:
		return false
	}
}

func parseDirective(inner string) (parsedDirective, error) {
	raw := strings.TrimSpace(inner)
	if raw == "" {
		return parsedDirective{}, fmt.Errorf("empty directive")
	}
	switch {
	case strings.HasPrefix(raw, "prep:"):
		parts := strings.Split(raw, ":")
		if len(parts) != 4 {
			return parsedDirective{}, fmt.Errorf("invalid prep directive %q", raw)
		}
		prep := strings.ToLower(strings.TrimSpace(parts[1]))
		if !isValidPrep(prep) {
			return parsedDirective{}, fmt.Errorf("unsupported preposition %q in %q", prep, raw)
		}
		ident := strings.TrimPrefix(strings.TrimSpace(parts[2]), ".")
		if !isValidIdent(ident) {
			return parsedDirective{}, fmt.Errorf("invalid identifier %q in %q", parts[2], raw)
		}
		cs, ok := ParseCase(parts[3])
		if !ok {
			return parsedDirective{}, fmt.Errorf("invalid case %q in %q", parts[3], raw)
		}
		return parsedDirective{
			Kind: dirPrep, Prep: prep, Param: ident, HasParam: true, Case: cs, HasCase: true,
		}, nil

	case strings.HasPrefix(raw, "g:"):
		rest := strings.TrimPrefix(raw, "g:")
		if !strings.Contains(rest, "|") {
			return parsedDirective{}, fmt.Errorf("gender directive missing '|' in %q", raw)
		}
		if colonIdx := strings.IndexByte(rest, ':'); colonIdx >= 0 {
			// Ensure the colon belongs to a leading Param identifier rather than text inside a slot.
			candIdent := strings.TrimPrefix(rest[:colonIdx], ".")
			formsPart := rest[colonIdx+1:]
			if !strings.Contains(candIdent, "|") && isValidIdent(candIdent) {
				forms := strings.Split(formsPart, "|")
				if len(forms) < 3 || len(forms) > 4 {
					return parsedDirective{}, fmt.Errorf("param-bound gender directive %q must have 3 or 4 forms", raw)
				}
				return parsedDirective{Kind: dirGender, Param: candIdent, HasParam: true, Forms: forms}, nil
			}
		}
		forms := strings.Split(rest, "|")
		if len(forms) != 3 {
			return parsedDirective{}, fmt.Errorf("actor-bound gender directive %q must have 3 forms", raw)
		}
		return parsedDirective{Kind: dirGender, Forms: forms}, nil

	case strings.HasPrefix(raw, "pl:"):
		parts := strings.SplitN(raw, ":", 3)
		if len(parts) != 3 {
			return parsedDirective{}, fmt.Errorf("invalid plural directive %q", raw)
		}
		ident := strings.TrimPrefix(strings.TrimSpace(parts[1]), ".")
		if !isValidIdent(ident) {
			return parsedDirective{}, fmt.Errorf("invalid identifier %q in %q", parts[1], raw)
		}
		forms := strings.Split(parts[2], "|")
		if len(forms) < 2 || len(forms) > 4 {
			return parsedDirective{}, fmt.Errorf("plural directive %q must have 2..4 forms", raw)
		}
		return parsedDirective{Kind: dirPlural, Param: ident, HasParam: true, Forms: forms}, nil

	default:
		clean := strings.TrimPrefix(raw, ".")
		ident := clean
		var cs Case
		hasCase := false
		if colonIdx := strings.IndexByte(clean, ':'); colonIdx >= 0 {
			ident = clean[:colonIdx]
			caseStr := clean[colonIdx+1:]
			parsed, ok := ParseCase(caseStr)
			if !ok {
				return parsedDirective{}, fmt.Errorf("invalid case %q in %q", caseStr, raw)
			}
			cs = parsed
			hasCase = true
		}
		if !isValidIdent(ident) {
			return parsedDirective{}, fmt.Errorf("invalid parameter expression %q", raw)
		}
		return parsedDirective{
			Kind: dirParam, Param: ident, HasParam: true, Case: cs, HasCase: hasCase,
		}, nil
	}
}

// ValidateTemplate checks balanced delimiters and DSL syntax across all tokens in tmpl.
func ValidateTemplate(lang, tmpl string) []string {
	var errs []string
	i := 0
	for i < len(tmpl) {
		if i+1 < len(tmpl) && tmpl[i] == '{' && tmpl[i+1] == '{' {
			endRel := strings.Index(tmpl[i+2:], "}}")
			if endRel < 0 {
				errs = append(errs, fmt.Sprintf("unclosed '{{' at byte %d in %q", i, tmpl))
				break
			}
			inner := tmpl[i+2 : i+2+endRel]
			d, err := parseDirective(inner)
			if err != nil {
				errs = append(errs, err.Error())
			} else if d.Kind == dirPlural {
				if lang == "ru" && len(d.Forms) < 3 {
					errs = append(errs, fmt.Sprintf("ru plural directive {{%s}} requires >= 3 forms", inner))
				}
				if lang != "ru" && len(d.Forms) < 2 {
					errs = append(errs, fmt.Sprintf("%s plural directive {{%s}} requires >= 2 forms", lang, inner))
				}
			}
			i += 2 + endRel + 2
			continue
		}
		if i+1 < len(tmpl) && tmpl[i] == '}' && tmpl[i+1] == '}' {
			errs = append(errs, fmt.Sprintf("stray '}}' at byte %d in %q", i, tmpl))
			i += 2
			continue
		}
		i++
	}
	return errs
}

func extractDirectiveParams(tmpl string) []string {
	var names []string
	i := 0
	for i < len(tmpl) {
		if i+1 < len(tmpl) && tmpl[i] == '{' && tmpl[i+1] == '{' {
			endRel := strings.Index(tmpl[i+2:], "}}")
			if endRel < 0 {
				break
			}
			inner := tmpl[i+2 : i+2+endRel]
			if d, err := parseDirective(inner); err == nil && d.HasParam && d.Param != "" {
				names = append(names, d.Param)
			}
			i += 2 + endRel + 2
			continue
		}
		i++
	}
	return names
}

// InflectText returns text inflected into targetCase for Russian using Tier-1 YAML overrides first
// and Catalog.Morph second. Non-Russian locales return text verbatim.
func (c *Catalog) InflectText(lang, text string, targetCase Case, gender Gender, class EntityClass, lexemeKey, culture string, animate bool) string {
	if text == "" || lang != "ru" {
		return text
	}
	effGender := gender
	if lexemeKey != "" {
		if entry, _, ok := c.Lookup("ru", lexemeKey); ok {
			if effGender == GenderUnknown && entry.Gender != "" {
				effGender = ParseGender(entry.Gender)
			}
			if targetCase == CaseNom && entry.Text != "" {
				return matchOuterCase(text, entry.Text)
			}
			if entry.Cases != nil {
				if override, exists := entry.Cases[CaseTag(targetCase)]; exists && override != "" {
					return matchOuterCase(text, override)
				}
			}
		}
	}
	if c.Morph != nil {
		return c.Morph.Inflect(text, uint8(targetCase), uint8(effGender), uint8(class), lexemeKey, culture, animate)
	}
	return text
}

// AgreePreposition chooses euphonic Russian preposition + inflected noun ("во Франкфурте", "на Кипре", "со Светланой").
func (c *Catalog) AgreePreposition(lang, prep, inflected, lexemeKey, nomText string) string {
	if inflected == "" {
		return prep
	}
	if lang != "ru" {
		return prep + " " + inflected
	}
	if lexemeKey != "" {
		if entry, _, ok := c.Lookup("ru", lexemeKey); ok && entry.Prep == "на" {
			if prep == "в" {
				return "на " + inflected
			}
			if prep == "из" {
				return c.agreePrepWithMorph("из", inflected, "forced:na", nomText)
			}
		}
	}
	return c.agreePrepWithMorph(prep, inflected, lexemeKey, nomText)
}

func (c *Catalog) agreePrepWithMorph(prep, inflected, lexemeKey, nomText string) string {
	if c.Morph != nil {
		return c.Morph.AgreePrep(prep, inflected, lexemeKey, nomText)
	}
	return prep + " " + inflected
}

// GuessGender resolves grammatical gender via Tier-1 YAML metadata or Catalog.Morph heuristics.
func (c *Catalog) GuessGender(lang, text string, class EntityClass, lexemeKey string) Gender {
	if lang != "ru" {
		return GenderUnknown
	}
	if lexemeKey != "" {
		if entry, _, ok := c.Lookup("ru", lexemeKey); ok && entry.Gender != "" {
			if g := ParseGender(entry.Gender); g != GenderUnknown {
				return g
			}
		}
	}
	if c.Morph != nil {
		if g := Gender(c.Morph.GuessEntityGender(text, uint8(class), lexemeKey)); g != GenderUnknown {
			return g
		}
	}
	return GenderUnknown
}

// RenderCtx resolves (lang, key) using full grammatical context (6 cases, prepositions, gender agreement, plurals).
func (c *Catalog) RenderCtx(lang, key string, ctx RenderContext) string {
	entry, resolvedLang, ok := c.Lookup(lang, key)
	if !ok {
		return fmt.Sprintf("[missing:%s]", key)
	}
	pluralN := ctx.PluralN
	if pluralN == nil {
		for _, k := range []string{"Count", "count"} {
			if p, exists := ctx.Params[k]; exists && p.HasInt {
				v := p.IntVal
				pluralN = &v
				break
			}
		}
	}

	var tmpl string
	if entry.IsPlural() {
		cat := PluralOther
		if pluralN != nil {
			cat = PluralCategoryFor(resolvedLang, *pluralN)
		}
		if f, exists := entry.Forms[cat]; exists {
			tmpl = f
		} else if f, exists := entry.Forms[PluralOther]; exists {
			tmpl = f
		} else {
			return fmt.Sprintf("[missing-plural:%s:%s]", key, cat)
		}
	} else {
		tmpl = entry.Text
	}

	if !strings.Contains(tmpl, "{{") {
		return tmpl
	}

	var out strings.Builder
	out.Grow(len(tmpl))
	i := 0
	for i < len(tmpl) {
		if i+1 < len(tmpl) && tmpl[i] == '{' && tmpl[i+1] == '{' {
			endRel := strings.Index(tmpl[i+2:], "}}")
			if endRel < 0 {
				out.WriteString(tmpl[i:])
				break
			}
			match := tmpl[i : i+2+endRel+2]
			inner := tmpl[i+2 : i+2+endRel]
			out.WriteString(c.evalDirective(resolvedLang, match, inner, ctx))
			i += 2 + endRel + 2
			continue
		}
		out.WriteByte(tmpl[i])
		i++
	}
	return out.String()
}

func (c *Catalog) evalDirective(lang, match, inner string, ctx RenderContext) string {
	d, err := parseDirective(inner)
	if err != nil {
		return match
	}
	switch d.Kind {
	case dirParam:
		p, exists := ctx.Params[d.Param]
		if !exists {
			return match
		}
		if !d.HasCase || d.Case == CaseNom || lang != "ru" {
			return p.Text
		}
		return c.InflectText(lang, p.Text, d.Case, p.Gender, p.Class, p.LexemeKey, p.Culture, p.Animate)

	case dirPrep:
		p, exists := ctx.Params[d.Param]
		if !exists {
			return match
		}
		if lang != "ru" {
			return d.Prep + " " + p.Text
		}
		inflected := c.InflectText(lang, p.Text, d.Case, p.Gender, p.Class, p.LexemeKey, p.Culture, p.Animate)
		return c.AgreePreposition(lang, d.Prep, inflected, p.LexemeKey, p.Text)

	case dirGender:
		g := ctx.ActorGender
		if d.HasParam {
			p, exists := ctx.Params[d.Param]
			if !exists {
				return match
			}
			g = p.Gender
			if g == GenderUnknown {
				g = c.GuessGender(lang, p.Text, p.Class, p.LexemeKey)
			}
		}
		return selectGenderForm(d.Forms, g)

	case dirPlural:
		p, exists := ctx.Params[d.Param]
		if !exists {
			return match
		}
		n := p.IntVal
		if !p.HasInt {
			if parsed, pErr := strconv.ParseInt(strings.TrimSpace(p.Text), 10, 64); pErr == nil {
				n = parsed
			}
		}
		cat := PluralCategoryFor(lang, n)
		return selectPluralForm(lang, d.Forms, cat)
	}
	return match
}

func selectGenderForm(forms []string, g Gender) string {
	if len(forms) == 0 {
		return ""
	}
	if len(forms) >= 4 {
		switch g {
		case GenderFem:
			return forms[1]
		case GenderNeut:
			return forms[2]
		case GenderPlural:
			return forms[3]
		case GenderUnknown, GenderMasc:
			return forms[0]
		default:
			return forms[0]
		}
	}
	switch g {
	case GenderFem:
		if len(forms) > 1 {
			return forms[1]
		}
	case GenderPlural:
		if len(forms) > 2 {
			return forms[2]
		}
	case GenderUnknown, GenderMasc, GenderNeut:
		return forms[0]
	default:
		return forms[0]
	}
	return forms[0]
}

func selectPluralForm(lang string, forms []string, cat PluralCategory) string {
	if len(forms) == 0 {
		return ""
	}
	if lang != "ru" {
		if cat == PluralOne {
			return forms[0]
		}
		if len(forms) > 1 {
			return forms[1]
		}
		return forms[0]
	}
	switch cat {
	case PluralOne:
		return forms[0]
	case PluralFew:
		if len(forms) > 1 {
			return forms[1]
		}
	case PluralMany:
		if len(forms) > 2 {
			return forms[2]
		}
	default:
		if len(forms) > 3 {
			return forms[3]
		}
		if len(forms) > 2 {
			return forms[2]
		}
	}
	return forms[len(forms)-1]
}

func matchOuterCase(templateText, replacement string) string {
	rT := []rune(strings.TrimSpace(templateText))
	rR := []rune(replacement)
	if len(rT) == 0 || len(rR) == 0 {
		return replacement
	}
	allUpper := true
	hasLetter := false
	for _, r := range rT {
		if unicode.IsLetter(r) {
			hasLetter = true
			if !unicode.IsUpper(r) {
				allUpper = false
				break
			}
		}
	}
	if hasLetter && allUpper {
		return strings.ToUpper(replacement)
	}
	return replacement
}

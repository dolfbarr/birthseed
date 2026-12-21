package sim

import (
	"fmt"
	"strconv"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

// RenderTextRef recursively resolves a language-agnostic kernel.TextRef into localized copy for lang.
// Supports retroactive --lang switches on saved timelines with zero state mutation.
func (e *Engine) RenderTextRef(lang string, ref kernel.TextRef) string {
	return e.RenderTextRefAtTick(lang, ref, 0)
}

// RenderTextRefAtTick resolves ref at a specific timeline tick so historical pronoun policies can reflect
// the actor/subject identity active when an event occurred.
func (e *Engine) RenderTextRefAtTick(lang string, ref kernel.TextRef, atTick kernel.Tick) string {
	return e.renderTextRefDepth(lang, ref, atTick, 0)
}

func (e *Engine) renderTextRefDepth(lang string, ref kernel.TextRef, atTick kernel.Tick, depth int) string {
	if depth > 8 {
		return ref.Key
	}
	if ref.Key == "core.bilingual" {
		if lang == "ru" {
			if pv, ok := ref.Params["ru"]; ok && pv.Str != "" {
				return pv.Str
			}
		}
		if pv, ok := ref.Params["en"]; ok && pv.Str != "" {
			return pv.Str
		}
	}

	rctx := i18n.RenderContext{}
	if pv, hasTarget := ref.Params[targetGenderParamKey]; hasTarget && pv.Kind == kernel.ParamInt64 && pv.Int > 0 {
		rctx.ActorGender = e.ResolveEntityGender(lang, kernel.EntityID(pv.Int), atTick) // #nosec G115 -- guarded > 0
	} else if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
			rctx.ActorGender = e.personGenderAtTick(lang, pc, atTick)
		}
	}

	resolveRef := ref
	if ref.Key == "modern.chron.relative_died" || ref.Key == "modern.story.bereavement.body" {
		if _, hasCause := ref.Params["Cause"]; !hasCause {
			clonedParams := make(map[string]kernel.ParamValue, len(ref.Params)+1)
			for k, v := range ref.Params {
				clonedParams[k] = v
			}
			clonedParams["Cause"] = kernel.RefParam(kernel.NewTextRef("modern.death_cause."+modern.DeathCauseUnknown, nil))
			resolveRef = kernel.TextRef{Key: ref.Key, Params: clonedParams}
		}
	}
	if len(resolveRef.Params) > 0 {
		params, pluralN := e.ResolveTextRefParamsAtTick(lang, resolveRef, atTick, depth)
		rctx.Params = params
		rctx.PluralN = pluralN
	}
	return e.Bundle.Catalog.RenderCtx(lang, resolveRef.Key, rctx)
}

// ResolveTextRefParamsAtTick converts kernel.TextRef parameters into localized i18n.Params
// with grammatical class/gender metadata resolved at atTick.
func (e *Engine) ResolveTextRefParamsAtTick(lang string, ref kernel.TextRef, atTick kernel.Tick, depth int) (map[string]i18n.Param, *int64) {
	if len(ref.Params) == 0 {
		return nil, nil
	}
	params := make(map[string]i18n.Param, len(ref.Params))
	var pluralN *int64
	for k, pv := range ref.Params {
		switch pv.Kind {
		case kernel.ParamString:
			cls, animate := inferParamClassByName(k)
			p := i18n.Param{
				Text:    pv.Str,
				Class:   cls,
				Animate: animate,
			}
			if isCountLikeParamName(k) {
				if parsed, err := strconv.ParseInt(strings.TrimSpace(pv.Str), 10, 64); err == nil {
					p.IntVal = parsed
					p.HasInt = true
				}
			}
			if lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil && (cls == i18n.ClassPersonFull || cls == i18n.ClassCountry || cls == i18n.ClassCity) {
				p.Gender = e.Bundle.Catalog.GuessGender(lang, pv.Str, cls, "")
			}
			params[k] = p
		case kernel.ParamInt64:
			params[k] = i18n.Param{
				Text:   strconv.FormatInt(pv.Int, 10),
				IntVal: pv.Int,
				HasInt: true,
			}
			if k == "Count" || k == "count" {
				v := pv.Int
				pluralN = &v
			}
		case kernel.ParamFloat64:
			params[k] = i18n.Param{Text: fmt.Sprintf("%.2f", pv.Float)}
		case kernel.ParamMoney:
			if pv.Money != nil {
				params[k] = i18n.Param{Text: e.FormatDisplayMoney(pv.Money.Amount, pv.Money.Resource)}
			}
		case kernel.ParamTextRef:
			if pv.Ref != nil {
				txt := e.renderTextRefDepth(lang, *pv.Ref, atTick, depth+1)
				cls, animate := inferParamClassByName(k)
				if keyCls, okK := inferClassFromTextKey(pv.Ref.Key); okK {
					cls = keyCls
				}
				var g i18n.Gender
				if lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil && (cls == i18n.ClassPersonFull || cls == i18n.ClassCountry || cls == i18n.ClassCity) {
					g = e.Bundle.Catalog.GuessGender(lang, txt, cls, pv.Ref.Key)
				}
				params[k] = i18n.Param{
					Text:      txt,
					Gender:    g,
					Class:     cls,
					LexemeKey: pv.Ref.Key,
					Animate:   animate || cls == i18n.ClassPersonFull,
				}
			}
		case kernel.ParamEntityRef:
			if ent := e.State.Entities.Get(pv.EntityID); ent != nil {
				nameText := e.renderTextRefDepth(lang, ent.NameRef, atTick, depth+1)
				p := i18n.Param{
					Text:      nameText,
					LexemeKey: ent.DefID,
				}
				switch ent.Kind {
				case kernel.KindPerson:
					p.Class = i18n.ClassPersonFull
					p.Animate = true
					if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson); okPC {
						p.Gender = e.personGenderAtTick(lang, pc, atTick)
						p.Culture = pc.CulturePoolID
					} else if lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil {
						p.Gender = e.Bundle.Catalog.GuessGender(lang, nameText, i18n.ClassPersonFull, "")
					}
				case kernel.KindCity:
					p.Class = i18n.ClassCity
					if lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil {
						p.Gender = e.Bundle.Catalog.GuessGender(lang, nameText, i18n.ClassCity, ent.DefID)
					}
				case kernel.KindCountry:
					p.Class = i18n.ClassCountry
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); okCC && cc.ISO3 != "" {
						p.LexemeKey = "iso3:" + strings.ToUpper(cc.ISO3)
					}
					if lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil {
						p.Gender = e.Bundle.Catalog.GuessGender(lang, nameText, i18n.ClassCountry, p.LexemeKey)
					}
				case kernel.KindFirm, kernel.KindBusiness, kernel.KindBank, kernel.KindMarket, kernel.KindFamilyOffice:
					p.Class = i18n.ClassOrg
				case kernel.KindItem:
					p.Class = i18n.ClassItem
				case kernel.KindWorld, kernel.KindBloc, kernel.KindTreasury, kernel.KindPool, kernel.KindProperty, kernel.KindLoan:
					p.Class = i18n.ClassGeneric
				}
				params[k] = p
			} else {
				params[k] = i18n.Param{Text: fmt.Sprintf("#%d", pv.EntityID)}
			}
		}
	}
	return params, pluralN
}

func (e *Engine) personGenderAtTick(lang string, pc modern.PersonComponent, atTick kernel.Tick) i18n.Gender {
	genderStr := pc.GenderIdentity
	if atTick > 0 && pc.PronounPolicy == "historical" && len(pc.IdentityHistory) > 0 {
		matched := ""
		for _, rec := range pc.IdentityHistory {
			if rec.Tick <= atTick && rec.GenderIdentity != "" {
				matched = rec.GenderIdentity
			}
		}
		if matched != "" {
			genderStr = matched
		} else if pc.BiologicalSex != "" {
			genderStr = pc.BiologicalSex
		}
	}
	g := i18n.ParseGender(genderStr)
	if g == i18n.GenderUnknown && pc.BiologicalSex != "" {
		g = i18n.ParseGender(pc.BiologicalSex)
	}
	if g == i18n.GenderUnknown && lang == "ru" && e.Bundle != nil && e.Bundle.Catalog != nil {
		g = e.Bundle.Catalog.GuessGender(lang, pc.FullNameRU, i18n.ClassPersonFull, pc.CulturePoolID)
	}
	return g
}

func isCountLikeParamName(k string) bool {
	switch k {
	case "Age", "Months", "Years", "Peers", "Streak", "Count", "count", "Days", "UnlockAge", "Wait", "PleaMonths", "TrialMonths", "Served":
		return true
	default:
		return false
	}
}

func inferParamClassByName(k string) (i18n.EntityClass, bool) {
	switch k {
	case "City", "FromCity", "ToCity", "BirthCity":
		return i18n.ClassCity, false
	case "Country", "FromCountry", "ToCountry":
		return i18n.ClassCountry, false
	case "Role", "Title", "ICRole", "MgmtRole", "Job", "Position", "Occupation":
		return i18n.ClassRole, false
	case "Business", "Firm", "Company", "Org", "Employer", "Syndicate", "Market":
		return i18n.ClassOrg, false
	case "Target", "Child", "Name", "Heir", "Partner", "Spouse", "Parent", "Person", "Friend", "Rival", "Candidate":
		return i18n.ClassPersonFull, true
	default:
		return i18n.ClassGeneric, false
	}
}

func inferClassFromTextKey(key string) (i18n.EntityClass, bool) {
	switch {
	case strings.HasPrefix(key, "modern.career."), strings.HasPrefix(key, "modern.role."), strings.HasPrefix(key, "modern.civic.title."):
		return i18n.ClassRole, true
	case strings.HasPrefix(key, "modern.city."):
		return i18n.ClassCity, true
	case strings.HasPrefix(key, "modern.country."):
		return i18n.ClassCountry, true
	case strings.HasPrefix(key, "modern.item."):
		return i18n.ClassItem, true
	default:
		return i18n.ClassGeneric, false
	}
}

package sim

import (
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
)

// targetGenderParamKey is an internal TextRef parameter storing the target person's EntityID
// so parameterless {{g:masc|fem|nb}} directives render with that person's gender rather than the active actor's.
const targetGenderParamKey = "__target_id"

// ResolveEntityGender resolves the grammatical gender (GenderMasc, GenderFem, or GenderPlural for non-binary)
// of entity targetID at tick atTick (0 = current state).
func (e *Engine) ResolveEntityGender(lang string, targetID kernel.EntityID, atTick kernel.Tick) i18n.Gender {
	if e == nil || e.State == nil || targetID == 0 {
		return i18n.GenderUnknown
	}
	ent := e.State.Entities.Get(targetID)
	if ent == nil {
		return i18n.GenderUnknown
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson); okPC {
		return e.personGenderAtTick(lang, pc, atTick)
	}
	return i18n.GenderUnknown
}

// RenderTextRefForEntity resolves ref using targetID's grammatical gender for any parameterless {{g:...}} directive.
func (e *Engine) RenderTextRefForEntity(lang string, ref kernel.TextRef, targetID kernel.EntityID, atTick kernel.Tick) string {
	if targetID == 0 {
		return e.RenderTextRefAtTick(lang, ref, atTick)
	}
	cloned := make(map[string]kernel.ParamValue, len(ref.Params)+1)
	for k, v := range ref.Params {
		cloned[k] = v
	}
	cloned[targetGenderParamKey] = kernel.IntParam(int64(targetID)) // #nosec G115 -- EntityID fits in int64
	return e.RenderTextRefAtTick(lang, kernel.TextRef{Key: ref.Key, Params: cloned}, atTick)
}

// ResolveRelationLabel returns the exact gender-inflected EN/RU kinship or social role label for targetID
// relative to actorID, including family-graph resolution for in-laws (Father/Mother/Son/Daughter-in-Law,
// Тесть/Тёща/Свёкор/Свекровь/Зять/Невестка).
func (e *Engine) ResolveRelationLabel(lang string, relKind string, actorID, targetID kernel.EntityID) string {
	key := "modern.rel." + relKind
	if relKind == kernel.RelInLaw && actorID != 0 && targetID != 0 && e != nil && e.State != nil {
		key = e.resolveInLawLocaleKey(lang, actorID, targetID)
	}
	return e.RenderTextRefForEntity(lang, kernel.NewTextRef(key, nil), targetID, 0)
}

func (e *Engine) resolveInLawLocaleKey(lang string, actorID, targetID kernel.EntityID) string {
	g := e.State.Graph
	// 1. Check if targetID is a parent of actorID's spouse/partner -> Father/Mother-in-Law (Тесть/Тёща vs Свёкор/Свекровь).
	for _, relType := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range g.Outgoing(actorID, relType) {
			spouseID := edge.OtherEnd(actorID)
			if len(g.FindBetween(spouseID, targetID, kernel.RelParent)) > 0 || len(g.FindBetween(targetID, spouseID, kernel.RelChild)) > 0 {
				spGender := e.ResolveEntityGender(lang, spouseID, 0)
				switch spGender {
				case i18n.GenderFem:
					return "modern.rel.in_law_parent_wife"
				case i18n.GenderMasc:
					return "modern.rel.in_law_parent_husband"
				default:
					return "modern.rel.in_law_parent"
				}
			}
		}
	}
	// 2. Check if targetID is a spouse/partner of actorID's child -> Son/Daughter-in-Law (Зять/Невестка).
	for _, cEdge := range g.Outgoing(actorID, kernel.RelChild) {
		childID := cEdge.OtherEnd(actorID)
		for _, relType := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
			if len(g.FindBetween(childID, targetID, relType)) > 0 || len(g.FindBetween(targetID, childID, relType)) > 0 {
				return "modern.rel.in_law_child"
			}
		}
	}
	return "modern.rel.in_law"
}

// ResolveLivingStatus returns the gender-exact EN/RU living or deceased status string for targetID.
func (e *Engine) ResolveLivingStatus(lang string, alive bool, targetID kernel.EntityID) string {
	key := "modern.status.deceased"
	if alive {
		key = "modern.status.living"
	}
	return e.RenderTextRefForEntity(lang, kernel.NewTextRef(key, nil), targetID, 0)
}

// ResolveCareerRoleLabelForEntity renders a career role title using targetID's grammatical gender
// (fixing RU nursing titles such as Медбрат vs Медицинская сестра).
func (e *Engine) ResolveCareerRoleLabelForEntity(lang, careerDefID, sectorID string, targetID kernel.EntityID) string {
	if careerDefID == "direct_offer" {
		return e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.career.direct_offer", nil), targetID, 0)
	}
	if e != nil && e.Bundle != nil {
		if careerDefID != "" {
			if def, ok := e.Bundle.Careers[careerDefID]; ok && def.NameKey != "" {
				return e.RenderTextRefForEntity(lang, kernel.NewTextRef(def.NameKey, nil), targetID, 0)
			}
		}
		if defID := modern.DefaultCareerIDForSector(sectorID); defID != "" {
			if def, ok := e.Bundle.Careers[defID]; ok && def.NameKey != "" {
				return e.RenderTextRefForEntity(lang, kernel.NewTextRef(def.NameKey, nil), targetID, 0)
			}
		}
	}
	if careerDefID != "" {
		slug := careerDefID
		if idx := strings.LastIndex(careerDefID, ":"); idx >= 0 {
			slug = careerDefID[idx+1:]
		}
		roleKey := "modern.career." + slug
		if rendered := e.RenderTextRefForEntity(lang, kernel.NewTextRef(roleKey, nil), targetID, 0); rendered != "" && !strings.HasPrefix(rendered, "[missing:") && rendered != roleKey {
			return rendered
		}
	}
	if sectorID != "" {
		return e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.sector."+sectorID, nil), targetID, 0)
	}
	return careerDefID
}

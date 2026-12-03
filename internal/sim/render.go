package sim

import (
	"fmt"
	"strconv"

	"worldline/internal/kernel"
)

// RenderTextRef recursively resolves a language-agnostic kernel.TextRef into localized copy for lang.
// Supports retroactive --lang switches on saved timelines with zero state mutation.
func (e *Engine) RenderTextRef(lang string, ref kernel.TextRef) string {
	return e.renderTextRefDepth(lang, ref, 0)
}

func (e *Engine) renderTextRefDepth(lang string, ref kernel.TextRef, depth int) string {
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
	var params map[string]string
	var pluralN *int64

	if len(ref.Params) > 0 {
		params = make(map[string]string, len(ref.Params))
		for k, pv := range ref.Params {
			switch pv.Kind {
			case kernel.ParamString:
				params[k] = pv.Str
			case kernel.ParamInt64:
				params[k] = strconv.FormatInt(pv.Int, 10)
				if k == "Count" || k == "count" {
					v := pv.Int
					pluralN = &v
				}
			case kernel.ParamFloat64:
				params[k] = fmt.Sprintf("%.2f", pv.Float)
			case kernel.ParamMoney:
				if pv.Money != nil {
					sym := "$"
					if def, ok := e.Bundle.ResourceDef(pv.Money.Resource); ok && def.Symbol != "" {
						sym = def.Symbol
					}
					params[k] = kernel.FormatMoney(pv.Money.Amount, sym)
				}
			case kernel.ParamTextRef:
				if pv.Ref != nil {
					params[k] = e.renderTextRefDepth(lang, *pv.Ref, depth+1)
				}
			case kernel.ParamEntityRef:
				if ent := e.State.Entities.Get(pv.EntityID); ent != nil {
					params[k] = e.renderTextRefDepth(lang, ent.NameRef, depth+1)
				} else {
					params[k] = fmt.Sprintf("#%d", pv.EntityID)
				}
			}
		}
	}
	return e.Bundle.Catalog.Render(lang, ref.Key, params, pluralN)
}

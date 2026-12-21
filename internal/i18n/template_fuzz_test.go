package i18n_test

import (
	"testing"

	"birthseed/internal/i18n"
	"birthseed/internal/i18n/rumorph"
)

func FuzzTemplateValidateAndRender(f *testing.F) {
	f.Add("en", "Born in {{.City}} ({{pl:Count:year|years}})")
	f.Add("ru", "Родился {{prep:в:City:loc}} ({{g:он|она|они}}) {{pl:Count:год|года|лет}}")
	f.Add("ru", "{{.Unclosed")
	f.Add("en", "{{unknown:foo:bar}}")

	f.Fuzz(func(t *testing.T, lang, tmpl string) {
		if lang != "en" && lang != "ru" && lang != "de" {
			lang = "en"
		}
		_ = i18n.ValidateTemplate(lang, tmpl)
		cat := i18n.NewCatalog()
		cat.Morph = rumorph.New()
		cat.Merge(lang, map[string]i18n.Entry{"fuzz.key": {Text: tmpl}})
		_ = cat.RenderCtx(lang, "fuzz.key", i18n.RenderContext{
			ActorGender: i18n.GenderMasc,
			Params: map[string]i18n.Param{
				"City":  {Text: "Москва", Class: i18n.ClassCity, Gender: i18n.GenderFem},
				"Count": {Text: "3", IntVal: 3, HasInt: true},
			},
		})
	})
}

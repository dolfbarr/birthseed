package packs_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"worldline/internal/i18n"
	"worldline/packs"
)

func TestL10nASTAllCodeKeysExistAndMatchParams(t *testing.T) {
	t.Parallel()

	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	if err := packs.Check(bundle); err != nil {
		t.Fatalf("packs.Check failed:\n%v", err)
	}

	roots := []string{
		filepath.Join("..", "internal", "domain"),
		filepath.Join("..", "internal", "systems"),
		filepath.Join("..", "internal", "sim"),
		filepath.Join("..", "internal", "tui"),
	}

	fset := token.NewFileSet()
	var issues []string

	checkKeyExistsAndParams := func(pos token.Position, key string, paramKeys []string, nilParams bool) {
		if !bundle.Catalog.HasKey("en", key) {
			issues = append(issues, pos.String()+": missing EN locale key "+key)
			return
		}
		if !bundle.Catalog.HasKey("ru", key) {
			issues = append(issues, pos.String()+": missing RU locale key "+key)
			return
		}
		enEntry := bundle.Catalog.Bundles["en"][key]
		tmpl := enEntry.Text
		if enEntry.IsPlural() {
			tmpl = enEntry.Forms[i18n.PluralOther]
		}
		reqPH := i18n.Placeholders(tmpl)
		if len(reqPH) == 0 {
			return
		}
		if nilParams {
			issues = append(issues, pos.String()+": key "+key+" expects placeholders "+strings.Join(reqPH, ",")+" but nil params passed")
			return
		}
		if len(paramKeys) > 0 {
			for _, ph := range reqPH {
				if ph == "Count" && enEntry.IsPlural() {
					continue
				}
				if !slices.Contains(paramKeys, ph) {
					issues = append(issues, pos.String()+": key "+key+" expects placeholder "+ph+" missing from param map "+strings.Join(paramKeys, ","))
				}
			}
		}
	}

	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			fileAST, parseErr := parser.ParseFile(fset, path, nil, 0)
			if parseErr != nil {
				return parseErr
			}
			ast.Inspect(fileAST, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				fnName := ""
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					fnName = fun.Name
				case *ast.SelectorExpr:
					fnName = fun.Sel.Name
				}
				var keyArg, paramArg ast.Expr
				switch fnName {
				case "NewTextRef", "textRefPtr", "trParams":
					if len(call.Args) >= 2 {
						keyArg, paramArg = call.Args[0], call.Args[1]
					}
				case "tr":
					if len(call.Args) >= 1 {
						keyArg = call.Args[0]
					}
				default:
					return true
				}
				lit, okLit := keyArg.(*ast.BasicLit)
				if !okLit || lit.Kind != token.STRING {
					return true
				}
				keyVal, uErr := strconv.Unquote(lit.Value)
				if uErr != nil || keyVal == "" || keyVal == "core.bilingual" {
					return true
				}
				var paramKeys []string
				nilParams := false
				if paramArg != nil {
					switch p := paramArg.(type) {
					case *ast.Ident:
						if p.Name == "nil" {
							nilParams = true
						}
					case *ast.CompositeLit:
						for _, elt := range p.Elts {
							if kv, okKV := elt.(*ast.KeyValueExpr); okKV {
								if kl, okK := kv.Key.(*ast.BasicLit); okK && kl.Kind == token.STRING {
									if ks, errK := strconv.Unquote(kl.Value); errK == nil {
										paramKeys = append(paramKeys, ks)
									}
								}
							}
						}
					}
				}
				checkKeyExistsAndParams(fset.Position(call.Pos()), keyVal, paramKeys, nilParams)
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}

	if len(issues) > 0 {
		t.Fatalf("Gate 1 AST / Bundle Check failed (%d issue(s)):\n- %s", len(issues), strings.Join(issues, "\n- "))
	}

	// Verify known dynamic prefix enums used across sim/systems resolve in both EN and RU.
	dynamicSets := map[string][]string{
		"modern.opp_kind.": {
			"micro_venture", "job_offer", "skill_grant", "discount_property", "cultural_exchange",
			"community_project", "headhunter_pitch", "research_fellowship", "uni_scholarship",
			"lab_exchange", "cofounder_pitch", "franchise_buyout", "expat_posting", "school_club", "business_trip",
		},
		"ui.transition.": {"none", "social", "medical", "legal_complete"},
		"ui.bio_sex.":    {"female", "male"},
		"ui.gender.":     {"woman", "man", "non_binary"},
		"ui.orient.":     {"heteroromantic", "homoromantic", "biromantic", "aromantic"},
		"modern.gender.": {"woman", "man", "non_binary"},
		"modern.orient.": {"heteroromantic", "homoromantic", "biromantic", "aromantic"},
		"modern.rel.mode.": {
			"monogamous", "open", "poly_primary", "poly_partner", "affair_secret",
		},
		"modern.contraception.": {"none", "barrier_pill", "larc"},
		"modern.remote.":        {"onsite", "domestic", "regional", "global"},
		"modern.hustle.":        {"teen_part_time", "gig_delivery", "freelance_consulting", "digital_microshop"},
		"modern.childcare.":     {"family", "daycare", "nanny"},
		"modern.compat_factor.": {
			"traits", "hobbies", "sector_major", "age_gap", "lifestyle", "charisma_spark", "intent", "shared_faith", "interfaith_gap",
		},
		"modern.rel.": {
			"parent", "sibling", "grandparent", "aunt_uncle", "spouse", "civil_partner", "child",
			"friend", "rival", "mentor", "parallel_peer", "peer", "app_match", "acquaintance",
			"colleague", "boss", "partner", "fling", "ex_partner", "ex_spouse", "guardian",
		},
		"core.focus.":         {"grind_career", "upskill", "network", "scout_deals", "recover"},
		"modern.macro_shock.": {"energy_shock", "credit_crisis", "trade_war", "sovereign_haircut", "housing_boom", "housing_bust"},
	}
	var dynIssues []string
	for prefix, suffixes := range dynamicSets {
		for _, suf := range suffixes {
			k := prefix + suf
			if !bundle.Catalog.HasKey("en", k) || !bundle.Catalog.HasKey("ru", k) {
				dynIssues = append(dynIssues, "missing dynamic key "+k)
			}
		}
	}
	for k, e := range bundle.Catalog.Bundles["ru"] {
		txt := e.Text
		for _, slashHack := range []string{"(а)", "(ась)", "(ая)", "(це)"} {
			if strings.Contains(txt, slashHack) {
				dynIssues = append(dynIssues, "ru key "+k+" contains parenthetical gender hack "+slashHack+": "+txt)
			}
		}
	}
	if len(dynIssues) > 0 {
		t.Fatalf("Gate 1 Dynamic / RU Narrative Check failed (%d issue(s)):\n- %s", len(dynIssues), strings.Join(dynIssues, "\n- "))
	}
}

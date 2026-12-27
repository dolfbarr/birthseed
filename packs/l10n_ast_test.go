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
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/packs"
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
				case "launchOptionLabel":
					if len(call.Args) >= 2 {
						keyArg = call.Args[1]
					}
				case "Render":
					// Catalog.Render(lang, key, params, ctx) takes 4 args (distinguishes from lipgloss.Style.Render(s)).
					if len(call.Args) >= 3 {
						keyArg, paramArg = call.Args[1], call.Args[2]
					}
				case "lookupLocaleFirst":
					// lookupLocaleFirst(lang, key1, key2, ...): verify literal key arguments exist in EN & RU.
					var litKeys []string
					for _, arg := range call.Args[1:] {
						if l, okL := arg.(*ast.BasicLit); okL && l.Kind == token.STRING {
							if kv, uErr := strconv.Unquote(l.Value); uErr == nil && kv != "" {
								litKeys = append(litKeys, kv)
							}
						}
					}
					if len(litKeys) == 1 {
						checkKeyExistsAndParams(fset.Position(call.Pos()), litKeys[0], nil, false)
					} else if len(litKeys) > 1 {
						foundAny := false
						for _, lk := range litKeys {
							if bundle.Catalog.HasKey("en", lk) && bundle.Catalog.HasKey("ru", lk) {
								foundAny = true
								break
							}
						}
						if !foundAny {
							issues = append(issues, fset.Position(call.Pos()).String()+": none of lookupLocaleFirst literal keys exist in both EN & RU: "+strings.Join(litKeys, ", "))
						}
					}
					return true
				case "RenderTextRef", "RenderTextRefAtTick", "RenderTextRefForEntity":
					// Check inline TextRef{Key: "...", Params: ...} passed directly as arg 1.
					if len(call.Args) >= 2 {
						if comp, okC := call.Args[1].(*ast.CompositeLit); okC {
							var kExpr, pExpr ast.Expr
							for _, elt := range comp.Elts {
								if kv, okKV := elt.(*ast.KeyValueExpr); okKV {
									if id, okID := kv.Key.(*ast.Ident); okID {
										switch id.Name {
										case "Key":
											kExpr = kv.Value
										case "Params":
											pExpr = kv.Value
										}
									}
								}
							}
							keyArg, paramArg = kExpr, pExpr
						}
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

			// Gate 1 (UP-61): Enforce ActionBlockedError prereq localization & validate PrereqKey literals.
			ast.Inspect(fileAST, func(n ast.Node) bool {
				comp, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				typeName := ""
				switch tp := comp.Type.(type) {
				case *ast.Ident:
					typeName = tp.Name
				case *ast.SelectorExpr:
					typeName = tp.Sel.Name
				}
				if typeName != "ActionBlockedError" {
					return true
				}
				var hasPrereqEN, hasPrereqRU, hasPrereqKey bool
				var prereqKeyLit *ast.BasicLit
				var prereqParamsExpr ast.Expr
				for _, elt := range comp.Elts {
					kv, okKV := elt.(*ast.KeyValueExpr)
					if !okKV {
						continue
					}
					id, okID := kv.Key.(*ast.Ident)
					if !okID {
						continue
					}
					switch id.Name {
					case "PrereqTextEN":
						if lit, okL := kv.Value.(*ast.BasicLit); !okL || lit.Value != `""` {
							hasPrereqEN = true
						}
					case "PrereqTextRU":
						if lit, okL := kv.Value.(*ast.BasicLit); !okL || lit.Value != `""` {
							hasPrereqRU = true
						}
					case "PrereqKey":
						if lit, okL := kv.Value.(*ast.BasicLit); okL && lit.Kind == token.STRING {
							if lit.Value != `""` {
								hasPrereqKey = true
								prereqKeyLit = lit
							}
						} else {
							hasPrereqKey = true
						}
					case "PrereqParams":
						prereqParamsExpr = kv.Value
					}
				}
				if hasPrereqEN && !hasPrereqRU && !hasPrereqKey {
					issues = append(issues, fset.Position(comp.Pos()).String()+": ActionBlockedError sets PrereqTextEN without PrereqTextRU or PrereqKey")
				}
				if prereqKeyLit != nil {
					if keyVal, uErr := strconv.Unquote(prereqKeyLit.Value); uErr == nil && keyVal != "" {
						var paramKeys []string
						nilParams := prereqParamsExpr == nil
						if pComp, okPC := prereqParamsExpr.(*ast.CompositeLit); okPC {
							for _, elt := range pComp.Elts {
								if kv, okKV := elt.(*ast.KeyValueExpr); okKV {
									if kl, okK := kv.Key.(*ast.BasicLit); okK && kl.Kind == token.STRING {
										if ks, errK := strconv.Unquote(kl.Value); errK == nil {
											paramKeys = append(paramKeys, ks)
										}
									}
								}
							}
						}
						checkKeyExistsAndParams(fset.Position(prereqKeyLit.Pos()), keyVal, paramKeys, nilParams)
					}
				}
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
		"modern.hustle.": {
			"teen_part_time", "gig_delivery", "freelance_consulting", "digital_microshop",
			"academic_tutoring", "rideshare_driver", "skilled_handyman", "creator_channel",
			"licensed_advisory", "indie_app_sideproject",
		},
		"modern.business.archetype.": {
			"standard", "private_practice", "saas_digital", "agency_consultancy",
			"hospitality_venue", "trades_contractor", "franchise_unit",
			"small_retail_shop", "convenience_mini_mart", "specialty_cafe_chain",
			"casino_venue",
		},
		"modern.garage.kind.": {
			"car", "motorbike", "collector",
		},
		"modern.gambling.profile.": {
			"table_low_edge", "slots_standard", "high_roller",
		},
		"modern.property.class.": {
			"residential", "residential_multifamily", "land_agri_timber",
			"commercial_retail", "commercial_office", "commercial_warehouse",
		},
		"modern.property.tier.": {
			"studio", "apartment_1br", "family_home", "suburban_house",
			"luxury_penthouse", "luxury_villa_estate", "private_compound_island",
			"small", "mid", "prime", "mf_4plex", "mf_12unit", "mf_40unit",
			"land_small_plot", "land_cropland", "land_timberland",
		},
		"modern.property.use.": {
			"primary", "rental", "vacation", "commercial_self", "commercial_rental", "renovating",
		},
		"modern.cap_role.": {
			"founder", "cofounder", "angel", "vc", "public_float",
		},
		"modern.funding_stage.": {
			"bootstrapped", "seed", "series_a", "series_b", "public",
		},
		"modern.childcare.": {"family", "daycare", "nanny"},
		"modern.compat_factor.": {
			"traits", "hobbies", "sector_major", "age_gap", "lifestyle", "charisma_spark", "intent", "shared_faith", "interfaith_gap",
		},
		"modern.rel.": {
			"parent", "sibling", "grandparent", "aunt_uncle", "spouse", "civil_partner", "child",
			"grandchild", "niece_nephew", "cousin", "in_law",
			"friend", "rival", "mentor", "parallel_peer", "peer", "app_match", "acquaintance",
			"colleague", "boss", "partner", "fling", "ex_partner", "ex_spouse", "guardian",
			"fixer", "syndicate_contact", "corrupt_official",
		},
		"modern.syndicate.arch.": {
			"mafia_camorra", "cartel", "triad_yakuza", "bratva_eurasian", "cyber_syndicate", "white_collar_ring",
		},
		"modern.syndicate.rank.":  {"1", "2", "3", "4", "5"},
		"modern.syndicate.stage.": {"none", "preliminary", "wiretap_warrant", "grand_jury"},
		"modern.racket.": {
			"protection_extortion", "smuggling_corridor", "bid_rigging_waste", "cyber_fraud_ops", "illicit_finance_skim",
		},
		"modern.bribe.":     {"police_chief", "prosecutor_judge", "customs_port", "civic_politician"},
		"modern.crew_role.": {"enforcer", "smuggler", "hacker", "accountant"},
		"modern.legal.": {
			"clean", "under_audit", "indicted", "incarcerated", "arrested", "parole", "fugitive",
		},
		"modern.autopilot.preset.": {
			"personality_driven", "cautious", "ambitious", "balanced", "underworld",
		},
		"modern.crime.offense.": {
			"petty_theft", "burglary", "auto_theft", "street_robbery", "fence_goods",
			"smuggling_run", "underground_racket", "corporate_embezzlement", "insider_trading", "shell_tax_fraud",
		},
		"modern.crime.class.": {
			"misdemeanor", "felony_property", "felony_violent", "felony_organized", "felony_white_collar",
		},
		"modern.prison.routine.": {
			"prison_ged_study", "prison_workshop", "prison_yard_pt", "prison_hustle",
		},
		"core.focus.":         {"grind_career", "upskill", "network", "scout_deals", "recover"},
		"modern.macro_shock.": {"energy_shock", "credit_crisis", "trade_war", "sovereign_haircut", "housing_boom", "housing_bust"},
		"modern.wrapper_arch.": {
			"mandatory_provident", "voluntary_tax_deferred", "payg_state_only", "informal_family_support",
		},
		"modern.ret.tax.": {"eet", "tee"},
		"modern.ret.": {
			"usa_401k_ira", "deu_riester", "jpn_ideco_nisa", "sgp_cpf", "tur_bes",
			"nga_pencom", "gbr_isa_sipp", "fra_per", "can_rrsp_tfsa", "aus_super",
			"che_bvg_3a", "nld_aow_fund", "swe_isk", "nor_otp_ips", "rus_pds_iis3",
			"chn_personal", "ind_epf_nps", "mys_epf", "mex_afore", "bra_pgbl_vgbl",
			"kor_irp_isa", "zaf_twopot", "are_dews", "est_pillar", "hun_nyesz",
			"bgr_upf", "rou_pilon", "kaz_enpf", "esp_plan", "ita_fondo",
			"prt_ppr", "grc_teka", "nzl_kiwisaver", "hkg_mpf", "chl_afp",
			"arch_provident", "arch_voluntary", "arch_payg", "arch_informal",
		},
		"modern.health.chronic.": {
			"mental_health", "chronic_burnout", "depression", "anxiety", "ptsd_grief",
		},
		"modern.health.mh_hint.": {
			"chronic_burnout", "depression", "anxiety", "ptsd_grief", "mental_health",
		},
		"modern.civil.kind.": {
			"wrongful_termination", "medical_malpractice", "landlord_tenant_breach",
			"ip_patent_infringement", "defamation_nda",
		},
		"modern.civil.role.": {
			"plaintiff", "defendant",
		},
		"modern.civil.outcome.": {
			"won", "lost", "settled",
		},
		"modern.bucket.cat.": {
			"travel", "mastery", "family_legacy", "career_civic",
		},
		"modern.bucket.rating.": {
			"unfulfilled", "partial", "fulfilled", "legendary",
		},
		"modern.bucket.goal.": {
			"visit_5_countries", "visit_12_countries", "master_second_language", "dual_citizenship",
			"earn_graduate_degree", "publish_or_patent", "hobby_mastery", "train_therapy_pet",
			"own_primary_home", "build_family_home", "multi_gen_heirloom", "philanthropy_legacy",
			"reach_executive", "found_profitable_firm", "millionaire_net_worth", "serve_civic_office",
		},
		"modern.bucket.goal_desc.": {
			"visit_5_countries", "visit_12_countries", "master_second_language", "dual_citizenship",
			"earn_graduate_degree", "publish_or_patent", "hobby_mastery", "train_therapy_pet",
			"own_primary_home", "build_family_home", "multi_gen_heirloom", "philanthropy_legacy",
			"reach_executive", "found_profitable_firm", "millionaire_net_worth", "serve_civic_office",
		},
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

func TestV0162WrapperKeysWidthAndParity(t *testing.T) {
	t.Parallel()
	bundle, err := packs.LoadEmbeddedModern()
	if err != nil {
		t.Fatalf("LoadEmbeddedModern: %v", err)
	}
	for _, key := range modern.AllWrapperKeys() {
		for _, lang := range []string{"en", "ru"} {
			if !bundle.Catalog.HasKey(lang, key) {
				t.Fatalf("missing wrapper key %s in %s", key, lang)
			}
			txt := bundle.Catalog.Bundles[lang][key].Text
			if w := ansi.StringWidth(txt); w == 0 || w > 18 {
				t.Fatalf("wrapper key %s (%s) width %d out of [1,18]: %q", key, lang, w, txt)
			}
		}
	}
}

func hasCyrillicRune(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Cyrillic, r) {
			return true
		}
	}
	return false
}

// TestL10nASTNoBilingualRefAndCyrillicRatchet enforces the ADR-0003 Wave 3 two-stage l10n ratchet:
//  1. Zero bilingualRef calls or definitions anywhere in internal/.
//  2. Zero static string literals inside core.bilingual TextRefs in non-test code.
//  3. Zero strings.Contains calls in internal/sim/error_l10n.go or internal/sim/error_codes.go.
//  4. Zero Cyrillic string literals in internal/domain/*, internal/systems/*, internal/sim/error_l10n.go,
//     internal/sim/error_codes.go, and internal/sim/commands.go.
//  5. Strict per-file Cyrillic string-literal ratchet across internal/sim and internal/tui (no new files
//     may introduce Cyrillic literals, and existing files may never increase above their locked count).
func TestL10nASTNoBilingualRefAndCyrillicRatchet(t *testing.T) {
	t.Parallel()

	roots := []string{
		filepath.Join("..", "internal", "domain"),
		filepath.Join("..", "internal", "systems"),
		filepath.Join("..", "internal", "sim"),
		filepath.Join("..", "internal", "tui"),
	}

	// Exempt files that legitimately contain Cyrillic tables (ЙЦУКЕН keymap normalizer).
	exemptCyrillicFiles := map[string]bool{
		"internal/tui/keymap.go": true,
	}

	// Exact locked per-file Cyrillic string-literal caps (Wave 3 ratchet).
	// Any file not listed here MUST have 0 Cyrillic string literals.
	cyrillicRatchetCaps := map[string]int{
		"internal/sim/chronicle_bridge.go":                  1,
		"internal/sim/commands_apply_job.go":                4,
		"internal/sim/commands_bonds.go":                    1,
		"internal/sim/commands_business.go":                 21,
		"internal/sim/commands_business_v0202.go":           22,
		"internal/sim/commands_business_v140.go":            4,
		"internal/sim/commands_career_v08.go":               39,
		"internal/sim/commands_civic.go":                    7,
		"internal/sim/commands_cola_union.go":               3,
		"internal/sim/commands_conflicts_v121.go":           10,
		"internal/sim/commands_conscription_v143.go":        12,
		"internal/sim/commands_credit.go":                   5,
		"internal/sim/commands_crime.go":                    13,
		"internal/sim/commands_education.go":                18,
		"internal/sim/commands_equities.go":                 5,
		"internal/sim/commands_estate_v133.go":              10,
		"internal/sim/commands_expanded_v122.go":            6,
		"internal/sim/commands_geopolitics_v140.go":         2,
		"internal/sim/commands_habits.go":                   15,
		"internal/sim/commands_health.go":                   29,
		"internal/sim/commands_hobbies.go":                  16,
		"internal/sim/commands_housing.go":                  9,
		"internal/sim/commands_identity_v131.go":            4,
		"internal/sim/commands_items.go":                    4,
		"internal/sim/commands_migration.go":                30,
		"internal/sim/commands_migration_v140.go":           5,
		"internal/sim/commands_mortgage.go":                 8,
		"internal/sim/commands_networking_v130.go":          10,
		"internal/sim/commands_opportunities_exec.go":       1,
		"internal/sim/commands_parenting_elder_v130.go":     9,
		"internal/sim/commands_realestate_quotes.go":        1,
		"internal/sim/commands_reproduction_v132.go":        12,
		"internal/sim/commands_romance.go":                  23,
		"internal/sim/commands_secrets.go":                  9,
		"internal/sim/commands_social.go":                   11,
		"internal/sim/commands_survival.go":                 9,
		"internal/sim/commands_syndicate.go":                21,
		"internal/sim/commands_techwaves.go":                1,
		"internal/sim/commands_v0211.go":                    28,
		"internal/sim/commands_v0212.go":                    1,
		"internal/sim/commands_v0213.go":                    26,
		"internal/sim/commands_wealth_v0205.go":             9,
		"internal/sim/commands_wealth_v140.go":              8,
		"internal/sim/currency_display.go":                  2,
		"internal/sim/diff.go":                              20,
		"internal/sim/lifereview.go":                        59,
		"internal/sim/queries_actions.go":                   21,
		"internal/sim/queries_actions_business.go":          50,
		"internal/sim/queries_actions_career_edu.go":        65,
		"internal/sim/queries_actions_housing.go":           51,
		"internal/sim/queries_actions_markets.go":           53,
		"internal/sim/queries_actions_people.go":            81,
		"internal/sim/queries_actions_wellness_health.go":   80,
		"internal/sim/queries_actions_wellness_pursuits.go": 29,
		"internal/sim/queries_actions_world_sys.go":         85,
		"internal/sim/queries_cashflow.go":                  29,
		"internal/sim/queries_character.go":                 18,
		"internal/sim/queries_character_helpers.go":         35,
		"internal/sim/queries_civic.go":                     10,
		"internal/sim/queries_desk_chronicle.go":            1,
		"internal/sim/queries_education.go":                 46,
		"internal/sim/queries_estate_v133.go":               3,
		"internal/sim/queries_format.go":                    5,
		"internal/sim/queries_housing.go":                   44,
		"internal/sim/queries_identity_v131.go":             3,
		"internal/sim/queries_interrupts.go":                117,
		"internal/sim/queries_lifestyle_travel.go":          10,
		"internal/sim/queries_markets.go":                   10,
		"internal/sim/queries_planners.go":                  1,
		"internal/sim/queries_reproduction_v132.go":         1,
		"internal/sim/queries_retirement.go":                4,
		"internal/sim/queries_social.go":                    1,
		"internal/sim/queries_store_format.go":              78,
		"internal/sim/queries_store_items.go":               2,
		"internal/sim/queries_v0212.go":                     7,
		"internal/sim/queries_v0213.go":                     7,
		"internal/sim/queries_vitals.go":                    46,
		"internal/sim/queries_world.go":                     3,
		"internal/tui/actions_hub.go":                       4,
		"internal/tui/autoinvest_modal.go":                  12,
		"internal/tui/autopilot_modal.go":                   4,
		"internal/tui/bucket_list_modal.go":                 2,
		"internal/tui/cashflow_view.go":                     31,
		"internal/tui/city_compare_modal.go":                16,
		"internal/tui/civic_modal.go":                       12,
		"internal/tui/contraception_modal.go":               11,
		"internal/tui/credentials_modal.go":                 14,
		"internal/tui/credit_modal.go":                      43,
		"internal/tui/crime_modal.go":                       47,
		"internal/tui/dating_modal.go":                      31,
		"internal/tui/desk.go":                              117,
		"internal/tui/diff.go":                              60,
		"internal/tui/dispute_modal.go":                     9,
		"internal/tui/drawer.go":                            225,
		"internal/tui/education_modal.go":                   31,
		"internal/tui/elder_care_modal.go":                  22,
		"internal/tui/endscreen.go":                         49,
		"internal/tui/estate_modal.go":                      55,
		"internal/tui/family_office_modal.go":               13,
		"internal/tui/family_plan_modal.go":                 43,
		"internal/tui/family_tree_modal.go":                 24,
		"internal/tui/finance_modal.go":                     9,
		"internal/tui/global_search.go":                     11,
		"internal/tui/hall_of_fame_modal.go":                3,
		"internal/tui/help.go":                              15,
		"internal/tui/housing_modal.go":                     29,
		"internal/tui/hud.go":                               35,
		"internal/tui/identity_modal.go":                    57,
		"internal/tui/items_view.go":                        124,
		"internal/tui/job_search_modal.go":                  32,
		"internal/tui/journal_graph.go":                     12,
		"internal/tui/kit/icons.go":                         1,
		"internal/tui/kit/layout.go":                        3,
		"internal/tui/lifestyle_modal.go":                   11,
		"internal/tui/liquidation_modal.go":                 14,
		"internal/tui/memoir.go":                            10,
		"internal/tui/mobility_modal.go":                    32,
		"internal/tui/modal_stack.go":                       39,
		"internal/tui/modals.go":                            237,
		"internal/tui/model_commands.go":                    14,
		"internal/tui/model_keys_biz_social.go":             39,
		"internal/tui/model_keys_life_career.go":            8,
		"internal/tui/model_keys_markets_items.go":          27,
		"internal/tui/model_launch.go":                      6,
		"internal/tui/model_minimize.go":                    39,
		"internal/tui/model_timelines_render.go":            10,
		"internal/tui/model_update.go":                      7,
		"internal/tui/mortgage_modal.go":                    69,
		"internal/tui/parenting_modal.go":                   18,
		"internal/tui/plans_modal.go":                       7,
		"internal/tui/preview_options.go":                   65,
		"internal/tui/remittance_modal.go":                  5,
		"internal/tui/retirement_modal.go":                  19,
		"internal/tui/secrets_modal.go":                     29,
		"internal/tui/settings_modal.go":                    46,
		"internal/tui/social_circles_modal.go":              7,
		"internal/tui/status_modal.go":                      103,
		"internal/tui/tax_fire_modal.go":                    5,
		"internal/tui/travel_wedding_modal.go":              36,
		"internal/tui/views.go":                             205,
		"internal/tui/views_v01b.go":                        145,
		"internal/tui/visa_matrix_modal.go":                 6,
		"internal/tui/widgets.go":                           12,
	}

	fset := token.NewFileSet()
	var violations []string
	observedCounts := make(map[string]int)

	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, rErr := filepath.Rel("..", path)
			if rErr != nil {
				return rErr
			}
			rel = filepath.ToSlash(rel)

			fileAST, parseErr := parser.ParseFile(fset, path, nil, 0)
			if parseErr != nil {
				return parseErr
			}

			cyrCount := 0
			ast.Inspect(fileAST, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.FuncDecl:
					if node.Name != nil && node.Name.Name == "bilingualRef" {
						violations = append(violations, fset.Position(node.Pos()).String()+": forbidden bilingualRef definition")
					}
				case *ast.CallExpr:
					switch fun := node.Fun.(type) {
					case *ast.Ident:
						if fun.Name == "bilingualRef" {
							violations = append(violations, fset.Position(node.Pos()).String()+": forbidden bilingualRef call")
						}
					case *ast.SelectorExpr:
						if xIdent, okX := fun.X.(*ast.Ident); okX && xIdent.Name == "strings" && fun.Sel.Name == "Contains" {
							if rel == "internal/sim/error_l10n.go" || rel == "internal/sim/error_codes.go" {
								violations = append(violations, fset.Position(node.Pos()).String()+": forbidden strings.Contains in "+rel)
							}
						}
					}
					// Ban static string literals inside core.bilingual TextRefs.
					fnName := ""
					switch fun := node.Fun.(type) {
					case *ast.Ident:
						fnName = fun.Name
					case *ast.SelectorExpr:
						fnName = fun.Sel.Name
					}
					if (fnName == "NewTextRef" || fnName == "textRefPtr") && len(node.Args) >= 2 {
						if keyLit, okK := node.Args[0].(*ast.BasicLit); okK && keyLit.Kind == token.STRING {
							if keyVal, uErr := strconv.Unquote(keyLit.Value); uErr == nil && keyVal == "core.bilingual" {
								if comp, okC := node.Args[1].(*ast.CompositeLit); okC {
									for _, elt := range comp.Elts {
										kv, okKV := elt.(*ast.KeyValueExpr)
										if !okKV {
											continue
										}
										if callVal, okCall := kv.Value.(*ast.CallExpr); okCall && len(callVal.Args) == 1 {
											if litVal, okLit := callVal.Args[0].(*ast.BasicLit); okLit && litVal.Kind == token.STRING {
												violations = append(violations, fset.Position(litVal.Pos()).String()+": static literal "+litVal.Value+" inside core.bilingual")
											}
										}
									}
								}
							}
						}
					}
				case *ast.BasicLit:
					if node.Kind == token.STRING {
						if val, uErr := strconv.Unquote(node.Value); uErr == nil && hasCyrillicRune(val) {
							cyrCount++
						}
					}
				}
				return true
			})

			if cyrCount > 0 && !exemptCyrillicFiles[rel] {
				observedCounts[rel] = cyrCount
				if strings.HasPrefix(rel, "internal/domain/") || strings.HasPrefix(rel, "internal/systems/") ||
					rel == "internal/sim/error_l10n.go" || rel == "internal/sim/error_codes.go" || rel == "internal/sim/commands.go" {
					violations = append(violations, rel+": forbidden Cyrillic string literals ("+strconv.Itoa(cyrCount)+")")
				} else if maxAllowed, ok := cyrillicRatchetCaps[rel]; !ok || cyrCount > maxAllowed {
					violations = append(violations, rel+": Cyrillic string literals "+strconv.Itoa(cyrCount)+" exceed ratchet cap "+strconv.Itoa(maxAllowed))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}

	if len(violations) > 0 {
		var keys []string
		for k := range observedCounts {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		var b strings.Builder
		for _, k := range keys {
			b.WriteString("\t\"")
			b.WriteString(k)
			b.WriteString("\": ")
			b.WriteString(strconv.Itoa(observedCounts[k]))
			b.WriteString(",\n")
		}
		t.Fatalf("Wave 3 L10n AST Ratchet failed (%d violation(s)):\n- %s\nObserved Cyrillic literal counts:\n%s",
			len(violations), strings.Join(violations, "\n- "), b.String())
	}
}

// TestPickLangUsageRatchet enforces strict per-package ceilings on pickLang / pickLangLocal calls
// across internal/sim and internal/tui so new multi-language UI strings use locale catalog keys (v2.3.0 CQ8).
func TestPickLangUsageRatchet(t *testing.T) {
	t.Parallel()

	fset := token.NewFileSet()
	caps := map[string]int{
		"internal/sim": 60,
		"internal/tui": 2200,
	}
	for dir, maxCalls := range caps {
		count := 0
		err := filepath.WalkDir(filepath.Join("..", dir), func(path string, d os.DirEntry, walkErr error) error {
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
				var name string
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					name = fun.Name
				case *ast.SelectorExpr:
					name = fun.Sel.Name
				}
				if name == "pickLang" || name == "pickLangLocal" {
					count++
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
		if count > maxCalls {
			t.Fatalf("%s pickLang/pickLangLocal call count %d exceeds v2.3.0 ratchet ceiling %d", dir, count, maxCalls)
		}
	}
}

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
		"modern.hustle.": {
			"teen_part_time", "gig_delivery", "freelance_consulting", "digital_microshop",
			"academic_tutoring", "rideshare_driver", "skilled_handyman", "creator_channel",
			"licensed_advisory", "indie_app_sideproject",
		},
		"modern.business.archetype.": {
			"standard", "private_practice", "saas_digital", "agency_consultancy",
			"hospitality_venue", "trades_contractor", "franchise_unit",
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

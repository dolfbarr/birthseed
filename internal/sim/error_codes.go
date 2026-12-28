package sim

import (
	"strings"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Core typed ErrorCode constants for structured ActionBlockedError construction (Wave 3).
const (
	ErrCodeInsufficientFunds           ErrorCode = "modern.err.no_cash.generic"
	ErrCodeIncarcerated                ErrorCode = "modern.err.cmd.incarcerated"
	ErrCodeAge18                       ErrorCode = "modern.err.cmd.age_18"
	ErrCodeAlreadyMarried              ErrorCode = "modern.err.already_married"
	ErrCodeNotEmployed                 ErrorCode = "modern.err.cmd.not_employed"
	ErrCodeInsufficientBW              ErrorCode = "modern.err.cmd.insufficient_bandwidth"
	ErrCodeActorNotAlive               ErrorCode = "modern.err.cmd.actor_not_alive"
	ErrCodeResolveInterrupt            ErrorCode = "modern.err.cmd.resolve_interrupt_first"
	ErrCodeSandboxOnly                 ErrorCode = "modern.err.cmd.sandbox_only"
	ErrCodeSanctionsAssetFrozen        ErrorCode = "modern.err.cmd.sanctions_asset_frozen"
	ErrCodeInteractiveGamblingDisabled ErrorCode = "modern.err.v400_interactive_gambling_disabled"
	ErrCodeClassroomBlocked            ErrorCode = "modern.err.v400_classroom_blocked"
)

type prefixErrorRule struct {
	prefix string
	code   ErrorCode
}

type suffixErrorRule struct {
	suffix string
	code   ErrorCode
}

type wordErrorRule struct {
	word string
	code ErrorCode
}

// exactErrorCodes maps exact normalized (lowercased, trimmed) legacy detail strings and
// snake_case domain error codes to their canonical pack locale keys in O(1).
//
//nolint:gosec // G101 false positive on localization keys containing "secret_"
var exactErrorCodes = map[string]ErrorCode{
	// Already-existing modern.err.* keys (reused directly without duplication).
	"finance_requires_partner":     "modern.err.finance_requires_partner",
	"partner_supported_trust":      "modern.err.partner_supported_trust",
	"supporter_insufficient":       "modern.err.supporter_insufficient",
	"prenup_requires_engaged":      "modern.err.prenup_requires_engaged",
	"prenup_threshold":             "modern.err.prenup_threshold",
	"divorce_phl_annulment":        "modern.err.divorce_phl_annulment",
	"divorce_wait_required":        "modern.err.divorce_wait_required",
	"no_active_dispute":            "modern.err.no_active_dispute",
	"already_pregnant":             "modern.err.already_pregnant",
	"already_married":              "modern.err.already_married",
	"already married":              "modern.err.already_married",
	"affair_requires_monogamy":     "modern.err.affair_requires_monogamy",
	"poly_cap_reached":             "modern.err.poly_cap_reached",
	"poly_requires_mode":           "modern.err.poly_requires_mode",
	"close_rel_active_secondaries": "modern.err.close_rel_active_secondaries",
	"vip_pin_cap":                  "modern.err.vip_pin_cap",
	"favor_too_low":                "modern.err.favor_too_low",
	"letter_exists":                "modern.err.letter_exists",
	"bribery_blocked":              "modern.err.bribery_blocked",
	"investor_lockup":              "modern.err.investor_lockup",
	"apprenticeship_ineligible":    "modern.err.apprenticeship_ineligible",
	"not_eligible_broker":          "modern.err.not_eligible_broker",
	"will_age_18":                  "modern.err.will_age_18",
	"term_life_age_window":         "modern.err.term_life_age_window",
	"term_life_not_active":         "modern.err.term_life_not_active",
	"biz_heir_ineligible":          "modern.err.biz_heir_ineligible",
	"biz_no_heir_designated":       "modern.err.biz_no_heir_designated",
	"civil_opt_out_restricted":     "modern.err.civil_opt_out_restricted",
	"item_is_protected_heirloom":   "modern.err.item_is_protected_heirloom",
	"item_not_heirloom_eligible":   "modern.err.item_not_heirloom_eligible",
	"requires_coastal_city":        "modern.err.requires_coastal_city",
	"parent_not_elder_eligible":    "modern.err.parent_not_elder_eligible",

	// v2.10–v2.23 UP-71 human-readable error contract mappings.
	"civic_party_not_found_or_banned":                                                      "modern.err.cmd.civic_party_not_found_or_banned",
	"civic_party_founding_banned_in_regime":                                                "modern.err.cmd.civic_party_founding_banned",
	"interactive casino wagering is disabled under acb/pegi age-rating compliance posture": "modern.err.v400_interactive_gambling_disabled",
	"criminal actions are disabled in classroom mode":                                      "modern.err.v400_classroom_blocked",
	"syndicate actions are disabled in classroom mode":                                     "modern.err.v400_classroom_blocked",
	// v5.0.0 structural bias, gender institutions, work schedule, health/loan plans & national regimes.
	"modern.err.female_edu_banned":                 "modern.err.female_edu_banned",
	"modern.err.guardianship_required":             "modern.err.guardianship_required",
	"modern.err.wartime_exit_ban":                  "modern.err.wartime_exit_ban",
	"modern.err.hague_consent_required":            "modern.err.hague_consent_required",
	"modern.err.trailing_spouse_ead_required":      "modern.err.trailing_spouse_ead_required",
	"modern.err.sgp_bto_age35_or_married":          "modern.err.sgp_bto_age35_or_married",
	"modern.err.public_housing_scheme_unavailable": "modern.err.public_housing_scheme_unavailable",
	"modern.err.hukou_points_insufficient":         "modern.err.hukou_points_insufficient",
	"hukou_points_insufficient":                    "modern.err.hukou_points_insufficient",
	"invalid_bias_axis":                            "modern.err.v500_invalid_bias_axis",
	"invalid_claim_domain":                         "modern.err.v500_invalid_claim_domain",
	"underground_study_not_needed":                 "modern.err.v500_underground_not_needed",
	"invalid_study_channel":                        "modern.err.v500_invalid_study_channel",
	"invalid_fte_pct":                              "modern.err.v500_invalid_fte",
	"cobra_mep_only":                               "modern.err.v500_cobra_mep_only",
	"invalid_health_plan":                          "modern.err.v500_invalid_health_plan",
	"cobra_requires_separation":                    "modern.err.v500_cobra_requires_separation",
	"invalid_student_loan_plan":                    "modern.err.v500_invalid_student_loan_plan",
	"no_student_loan":                              "modern.err.v500_no_student_loan",
	"hukou_not_rural":                              "modern.err.v500_hukou_not_rural",
	"already_in_housing_queue":                     "modern.err.v500_already_in_housing_queue",
	"public_housing_scheme_unavailable":            "modern.err.public_housing_scheme_unavailable",
	"student_coop_requires_enrollment":             "modern.err.v500_student_coop_requires_enrollment",
	"no_frozen_deposit":                            "modern.err.v500_no_frozen_deposit",
	"accept_haircut_required":                      "modern.err.v500_accept_haircut_required",
	"ead_already_active":                           "modern.err.v500_ead_already_active",
	"ead_requires_spouse_visa":                     "modern.err.v500_ead_requires_spouse_visa",
	"hague_already_obtained":                       "modern.err.v500_hague_already_obtained",
	"hague_no_minor_coparent":                      "modern.err.v500_hague_no_minor_coparent",
	"civic_party_limit_reached":                                                            "modern.err.cmd.civic_party_limit_reached",
	"civic_already_voted_cycle":                                                            "modern.err.cmd.civic_already_voted_cycle",
	"civic_no_public_ballot_in_regime":                                                     "modern.err.cmd.civic_no_public_ballot",
	"civic_not_party_leader":                                                               "modern.err.cmd.civic_not_party_leader",
	"civic_bill_already_active":                                                            "modern.err.cmd.civic_bill_already_active",
	"civic_no_active_draft_bill":                                                           "modern.err.cmd.civic_no_active_draft_bill",
	"civic_primary_required":                                                               "modern.err.cmd.civic_primary_required",
	"civic_post_office_not_unlocked":                                                       "modern.err.cmd.civic_post_office_locked",
	"civic_found_party_requires_standing":                                                  "modern.err.cmd.civic_found_party_standing",
	"civic_legislation_requires_rung_3":                                                    "modern.err.cmd.civic_legislation_rung",
	"civic_sign_veto_requires_head_of_gov":                                                 "modern.err.cmd.civic_exec_sign_veto",
	"civic_budget_requires_exec_or_finance":                                                "modern.err.cmd.civic_budget_requires_role",
	"civic_vote_requires_age_18":                                                           "modern.err.cmd.age_18",
	"business not owned":                                                                   "modern.err.cmd.biz_not_owned",
	"business inactive":                                                                    "modern.err.cmd.biz_inactive",
	"physical field role incompatible with mobility condition":                             "modern.err.cmd.mobility_incompatible",
	"unknown transition step":                                                              "modern.err.cmd.unknown_transition_step",
	"unknown transition step \"\"":                                                         "modern.err.cmd.unknown_transition_step",
	"no active actor":                                                                      "modern.err.cmd.no_active_actor",

	// Cash / insufficient funds exact forms.
	"insufficient_funds":                                  "modern.err.no_cash.generic",
	"insufficient funds":                                  "modern.err.no_cash.generic",
	"insufficient_permit_fee":                             "modern.err.no_cash.permit_fee",
	"fo_insufficient_gp_liquidity":                        "modern.err.no_cash.fo_gp_liquidity",
	"fo_insufficient_cash":                                "modern.err.no_cash.fo_cash",
	"insufficient funds for equity purchase":              "modern.err.no_cash.equity",
	"insufficient funds for sovereign bond":               "modern.err.no_cash.bond",
	"insufficient funds for relocation":                   "modern.err.no_cash.relocation",
	"insufficient funds for trade union dues":             "modern.err.no_cash.union_dues",
	"insufficient funds for opportunity":                  "modern.err.no_cash.opportunity",
	"insufficient funds for down payment":                 "modern.err.no_cash.down_payment",
	"insufficient funds for gift_support":                 "modern.err.no_cash.gift",
	"insufficient funds for venture pitch":                "modern.err.no_cash.venture_pitch",
	"insufficient funds for biotech":                      "modern.err.no_cash.biotech",
	"insufficient funds for lobbying":                     "modern.err.no_cash.lobbying",
	"insufficient funds for offshore deposit":             "modern.err.no_cash.offshore_deposit",
	"insufficient offshore balance":                       "modern.err.no_cash.offshore_balance",
	"insufficient funds for legal defense":                "modern.err.no_cash.legal_defense",
	"insufficient funds for storylet choice":              "modern.err.no_cash.storylet_choice",
	"insufficient funds for research publication fee":     "modern.err.no_cash.pub_fee",
	"insufficient funds for patent filing fee":            "modern.err.no_cash.patent_fee",
	"insufficient funds for divorce legal fees":           "modern.err.no_cash.divorce_fees",
	"insufficient funds for counseling":                   "modern.err.no_cash.counseling",
	"insufficient funds for prenuptial drafting":          "modern.err.no_cash.prenup_drafting",
	"insufficient funds for larc insertion":               "modern.err.no_cash.larc",
	"insufficient funds for will registration notary fee": "modern.err.no_cash.will_notary",
	"insufficient funds for term life monthly premium":    "modern.err.no_cash.term_life",
	"insufficient funds for foreign subsidiary":           "modern.err.no_cash.foreign_sub",
	"insufficient funds for visa":                         "modern.err.no_cash.visa",
	"insufficient funds for fixed deposit":                "modern.err.no_cash.fixed_deposit",
	"insufficient cash for retirement contribution":       "modern.err.no_cash.retirement_contrib",
	"insufficient cash for operation stake":               "modern.err.no_cash.crime_stake",
	"insufficient cash for laundering structuring cost":   "modern.err.no_cash.launder_fee",
	"insufficient cash for expungement filing":            "modern.err.no_cash.expungement_fee",
	"insufficient cash for syndicate startup escrow":      "modern.err.no_cash.syndicate_escrow",
	"insufficient cash for crew bonus":                    "modern.err.no_cash.crew_bonus",
	"insufficient cash for bribe retainer":                "modern.err.no_cash.bribe_retainer",
	"insufficient cash for buyout severance":              "modern.err.no_cash.buyout_severance",
	"need cash for m&a acquisition":                       "modern.err.no_cash.ma_acquisition",
	"insufficient funds to repay sbloc":                   "modern.err.no_cash.repay_sbloc",
	"insufficient funds for charitable gift":              "modern.err.no_cash.wealth_alloc",
	"insufficient funds to endow foundation":              "modern.err.no_cash.wealth_alloc",
	"insufficient funds for child trust":                  "modern.err.no_cash.wealth_alloc",
	"insufficient cash for angel ticket":                  "modern.err.no_cash.wealth_alloc",
	"insufficient cash for initial lp capital call":       "modern.err.no_cash.wealth_alloc",
	"insufficient funds for wedding ceremony":             "modern.err.no_cash.wedding",
	"insufficient funds for parent care arrangement":      "modern.err.no_cash.parent_care",
	"insufficient cash for hobby club meetup":             "modern.err.no_cash.hobby_club",
	"insufficient cash for pet training":                  "modern.err.no_cash.pet_training",
	"insufficient cash to file civil lawsuit":             "modern.err.no_cash.civil_file",
	"insufficient cash to settle civil lawsuit":           "modern.err.no_cash.civil_settle",
	"insufficient cash to start psychiatric medication":   "modern.err.no_cash.psych_med",

	// General, career, education, romance, property, credit, migration, welfare, retirement.
	"inflation lag below 3% cola threshold":                   "modern.err.cmd.cola_lag_below_3",
	"cola raise negotiation":                                  "modern.err.cmd.cola_cooldown",
	"not currently employed for cola negotiation":             "modern.err.cmd.cola_not_employed",
	"not an active trade union member":                        "modern.err.cmd.union_not_member",
	"already an active trade union member":                    "modern.err.cmd.union_already_member",
	"cannot join union while incarcerated":                    "modern.err.cmd.union_incarcerated",
	"incarcerated":                                            "modern.err.cmd.incarcerated",
	"while incarcerated":                                      "modern.err.cmd.incarcerated",
	"unavailable while incarcerated":                          "modern.err.cmd.incarcerated",
	"action unavailable while incarcerated":                   "modern.err.cmd.incarcerated",
	"compulsory military service":                             "modern.err.cmd.compulsory_military",
	"not currently employed":                                  "modern.err.cmd.not_employed",
	"pending layoff notice":                                   "modern.err.cmd.pending_layoff",
	"primary residence must be in current residence city":     "modern.err.cmd.primary_res_city",
	"age_18_required":                                         "modern.err.cmd.age_18",
	"available from age 18":                                   "modern.err.cmd.age_18",
	"requires age 18+":                                        "modern.err.cmd.age_18",
	"require age 18+":                                         "modern.err.cmd.age_18",
	"age 18+ required":                                        "modern.err.cmd.age_18",
	"age 18+":                                                 "modern.err.cmd.age_18",
	"age 18":                                                  "modern.err.cmd.age_18",
	"requires age 16+":                                        "modern.err.cmd.age_16",
	"age 17+":                                                 "modern.err.cmd.age_17",
	"age 8+":                                                  "modern.err.cmd.age_8",
	"ages 12-17":                                              "modern.err.cmd.age_12_17",
	"available for ages 12-17":                                "modern.err.cmd.age_12_17",
	"age >= 55":                                               "modern.err.cmd.age_55",
	"age 55+":                                                 "modern.err.cmd.age_55",
	"outside parenting range":                                 "modern.err.cmd.parenting_age",
	"already enrolled in night school":                        "modern.err.cmd.already_night_school",
	"already attending formal school":                         "modern.err.cmd.already_formal_school",
	"enroll in school or night school before selecting":       "modern.err.cmd.enroll_school_first",
	"mobility condition":                                      "modern.err.cmd.mobility_condition",
	"requires degree":                                         "modern.err.cmd.requires_degree_generic",
	"close blood relative":                                    "modern.err.cmd.close_blood_relative",
	"cannot marry a close blood relative":                     "modern.err.cmd.close_blood_relative",
	"marry_requires_partner":                                  "modern.err.cmd.marry_requires_partner",
	"marry_requires_engagement":                               "modern.err.cmd.marry_requires_engagement",
	"already_in_exclusive_relationship":                       "modern.err.cmd.already_exclusive",
	"aromantic_dating_blocked":                                "modern.err.cmd.aromantic_dating",
	"dating_boost_requires_profile":                           "modern.err.cmd.dating_boost_profile",
	"orientation or gender does not match":                    "modern.err.cmd.orientation_mismatch",
	"target orientation or gender does not match":             "modern.err.cmd.orientation_mismatch",
	"child not found":                                         "modern.err.cmd.child_not_found",
	"business_id required":                                    "modern.err.cmd.requires_owned_business",
	"business_id is required":                                 "modern.err.cmd.requires_owned_business",
	"age < 17":                                                "modern.err.cmd.age_17",
	"pro athlete rookie window closes at age 26":              "modern.err.cmd.hobby_pro_rookie_age",
	"requires para-sports skill >= 78 when mobility-impaired": "modern.err.cmd.hobby_para_sports_78",
	"requires sports hobby skill >= 78":                       "modern.err.cmd.hobby_sports_78",
	"requires prior pro athlete standing, sports skill >= 78, and physical eligibility": "modern.err.cmd.hobby_pro_standing",
	"requires former pro athlete history or elite youth squad + bachelor's degree":      "modern.err.cmd.hobby_youth_coach",
	"requires pro starter+ career or 5y coaching experience":                            "modern.err.cmd.hobby_club_coach",
	"requires senior coaching record, reputation >= 55, and charisma >= 12":             "modern.err.cmd.hobby_national_coach",
	"requires age 18+ and arts hobby skill >= 72":                                       "modern.err.cmd.hobby_arts_72",
	"requires arts skill >= 72 and 1+ published work":                                   "modern.err.cmd.hobby_arts_72_work1",
	"requires arts skill >= 72 and 2+ published works":                                  "modern.err.cmd.hobby_arts_72_work2",
	"requires arts skill >= 72, 4+ published works, and reputation >= 65":               "modern.err.cmd.hobby_cultural_icon",
	"requires age 18+ and arts hobby skill >= 55":                                       "modern.err.cmd.hobby_arts_55",
	"requires arts skill >= 68 and 1+ published work":                                   "modern.err.cmd.hobby_arts_68_work1",
	"requires arts skill >= 78 and 2+ published works":                                  "modern.err.cmd.hobby_arts_78_work2",
	"requires arts skill >= 84, 4+ published works, and reputation >= 60":               "modern.err.cmd.hobby_arts_84_work4",
	"requires age 16-32 and arts/sports skill >= 55":                                    "modern.err.cmd.hobby_dancer_corps",
	"requires age 18-38 and arts/sports skill >= 70":                                    "modern.err.cmd.hobby_dancer_soloist",
	"requires age 24+, arts/sports skill >= 72, and reputation >= 40":                   "modern.err.cmd.hobby_dancer_director",
	"requires age 13-21 and music/arts skill >= 30":                                     "modern.err.cmd.hobby_idol_trainee",
	"requires age 15-32 and music/arts skill >= 55":                                     "modern.err.cmd.hobby_idol_member",
	"requires music/arts skill >= 70 and reputation >= 45":                              "modern.err.cmd.hobby_idol_star",
	"requires age 18+ and music skill >= 60":                                            "modern.err.cmd.hobby_symphony_60",
	"requires music skill >= 75":                                                        "modern.err.cmd.hobby_symphony_75",
	"requires music skill >= 82 and reputation >= 45":                                   "modern.err.cmd.hobby_symphony_conductor",
	"requires age 16+ and go_baduk skill >= 72":                                         "modern.err.cmd.hobby_go_72",
	"requires go_baduk skill >= 84":                                                     "modern.err.cmd.hobby_go_84",
	"requires go_baduk skill >= 92 and 1+ medal":                                        "modern.err.cmd.hobby_go_92",
	"requires age 18+ and chess skill >= 78":                                            "modern.err.cmd.hobby_chess_78",
	"requires chess skill >= 86":                                                        "modern.err.cmd.hobby_chess_86",
	"requires chess skill >= 94 and competition medal":                                  "modern.err.cmd.hobby_chess_94",
	"pro esports rookie window is ages 16-24":                                           "modern.err.cmd.hobby_esports_age",
	"requires esports hobby skill >= 76":                                                "modern.err.cmd.hobby_esports_76",
	"requires prior pro esports standing or medal and esports >= 80":                    "modern.err.cmd.hobby_esports_80",
	"requires age < 29, esports skill >= 88, and 1+ medal":                              "modern.err.cmd.hobby_esports_88",
	"requires age < 30, esports skill >= 94, 2+ medals, and reputation >= 55":           "modern.err.cmd.hobby_esports_94",
	"requires coding/robotics skill >= 74 and 1+ medal or published work":               "modern.err.cmd.hobby_oss_74",
	"requires coding skill >= 82 and 1+ competition medal":                              "modern.err.cmd.hobby_bug_bounty_82",
	"requires coding/robotics skill >= 94, 3+ medals, and reputation >= 60":             "modern.err.cmd.hobby_tech_fellow_94",
	"already verified on video call":                                                    "modern.err.cmd.already_video_verified",
	"requires >=3m dating":                                                              "modern.err.cmd.dating_3m",
	"requires >=6m exclusive":                                                           "modern.err.cmd.exclusive_6m",
	"requires >=9m":                                                                     "modern.err.cmd.tenure_9m_12m",
	"requires >=12m":                                                                    "modern.err.cmd.tenure_9m_12m",
	"same city to move in together":                                                     "modern.err.cmd.cohabit_same_city",
	"cannot interact with a deceased person":                                            "modern.err.cmd.interact_deceased",
	"cannot marry a deceased person":                                                    "modern.err.cmd.marry_deceased",
	"requires regulated faculty":                                                        "modern.err.cmd.requires_faculty_generic",
	"drivers_license":                                                                   "modern.err.cmd.drivers_license",
	"prerequisite degree":                                                               "modern.err.cmd.prereq_degree_generic",
	"exam retake cooldown":                                                              "modern.err.cmd.exam_retake_cooldown",
	"exam retake cooldown active":                                                       "modern.err.cmd.exam_retake_cooldown",
	"requires a living spouse or partner":                                               "modern.err.cmd.living_spouse_partner",
	"academic publishing requires":                                                      "modern.err.cmd.academic_publishing",
	"publish paper cooldown active":                                                     "modern.err.cmd.publish_cooldown",
	"patent filing requires":                                                            "modern.err.cmd.patent_filing_prereq",
	"patent filing cooldown active":                                                     "modern.err.cmd.patent_cooldown",
	"no eligible granted patent":                                                        "modern.err.cmd.no_eligible_patent",
	"already launched a spinout":                                                        "modern.err.cmd.spinout_already_launched",
	"credential eligibility":                                                            "modern.err.cmd.credential_eligibility",
	"credential eligibility failed":                                                     "modern.err.cmd.credential_eligibility",
	"already own credential":                                                            "modern.err.cmd.already_own_credential",
	"credential cannot be sold":                                                         "modern.err.cmd.credential_unsellable",
	"already occupied":                                                                  "modern.err.cmd.slot_occupied",
	"already subscribed":                                                                "modern.err.cmd.already_subscribed",
	"not offered in universal healthcare":                                               "modern.err.cmd.universal_healthcare_catastrophic",
	"interview already in progress":                                                     "modern.err.cmd.interview_in_progress",
	"already residing in city":                                                          "modern.err.cmd.already_residing_city",
	"no active spouse":                                                                  "modern.err.cmd.no_active_spouse",
	"spouse must be at least age 18":                                                    "modern.err.cmd.spouse_age_18",
	"already retired":                                                                   "modern.err.cmd.already_retired",
	"max 2 opportunities may be pinned":                                                 "modern.err.cmd.max_pinned_opps",
	"no holdings in market":                                                             "modern.err.cmd.no_holdings_to_sell",
	"credit score below minimum":                                                        "modern.err.cmd.credit_score_min",
	"prior foreclosure or bankruptcy":                                                   "modern.err.cmd.bankruptcy_mortgage_cooldown",
	"36% dti":                                                                           "modern.err.cmd.dti_36",
	"45% dti":                                                                           "modern.err.cmd.dti_45",
	"exceeds 45% dti":                                                                   "modern.err.cmd.dti_45",
	"minimum 20% down payment":                                                          "modern.err.cmd.down_payment_20",
	"minimum 35% down payment":                                                          "modern.err.cmd.down_payment_35",
	"minimum 25% down payment":                                                          "modern.err.cmd.down_payment_25",
	"minimum 10% down payment":                                                          "modern.err.cmd.down_payment_10",
	"no living local parent for co-residence":                                           "modern.err.cmd.no_local_parent_coreside",
	"adult coding requires a remote-ready computer":                                     "modern.err.cmd.coding_needs_pc",
	"adult coding or esports requires a remote-ready computer":                          "modern.err.cmd.coding_needs_pc",
	"digital side hustle requires a remote-ready computer":                              "modern.err.cmd.digital_hustle_needs_pc",
	"no owned local residential property available":                                     "modern.err.cmd.no_vacant_local_res",
	"commercial real estate cannot be primary residence":                                "modern.err.cmd.cre_cannot_be_primary",
	"occupied by an active business":                                                    "modern.err.cmd.prop_occupied_biz",
	"occupied by another business":                                                      "modern.err.cmd.prop_occupied_biz",
	"already in mint condition":                                                         "modern.err.cmd.prop_mint_condition",
	"already at requested or max renovation":                                            "modern.err.cmd.prop_max_renovation",
	"incompatible with business sector":                                                 "modern.err.cmd.cre_sector_incompatible",
	"capacity smaller than business headcount":                                          "modern.err.cmd.cre_capacity_small",
	"commercial premises must be in business city":                                      "modern.err.cmd.cre_wrong_city",
	"620 refinance minimum":                                                             "modern.err.cmd.refi_credit_620",
	"ltv above 85% blocks refinancing":                                                  "modern.err.cmd.refi_ltv_85",
	"12m seasoning cooldown":                                                            "modern.err.cmd.refi_seasoning_12m",
	"required for credit line":                                                          "modern.err.cmd.credit_line_560",
	"qualifying income too low":                                                         "modern.err.cmd.credit_line_income_low",
	"exceeds available revolving credit limit":                                          "modern.err.cmd.credit_line_limit_exceeded",
	"no active credit line balance to repay":                                            "modern.err.cmd.credit_line_no_balance",
	"corporate debt covenant exceeded":                                                  "modern.err.cmd.corp_debt_covenant",
	"property occupancy locked":                                                         "modern.err.cmd.prop_occupancy_locked",
	"joint_mortgage_requires_spouse":                                                    "modern.err.cmd.joint_mortgage_spouse",
	"renovation already in progress":                                                    "modern.err.cmd.prop_renovating",
	"property under renovation":                                                         "modern.err.cmd.prop_renovating",
	"raw land cannot be renovated":                                                      "modern.err.cmd.raw_land_no_renovate",
	"distressed fixer-upper not available":                                              "modern.err.cmd.distressed_unavailable",
	"vacation home requires residential property":                                       "modern.err.cmd.vacation_residential_only",
	"sandbox mode only":                                                                 "modern.err.cmd.sandbox_only",
	"maximum longevity protocol reached":                                                "modern.err.cmd.max_longevity",
	"already retained higher tier":                                                      "modern.err.cmd.counsel_already_active",
	"counsel already active":                                                            "modern.err.cmd.counsel_already_active",
	"minimum offshore transfer":                                                         "modern.err.cmd.min_offshore_10k",
	"active character not alive":                                                        "modern.err.cmd.actor_not_alive",
	"no hiring firm in sector":                                                          "modern.err.cmd.no_hiring_firm",
	"must resolve fifo head interrupt":                                                  "modern.err.cmd.resolve_interrupt_first",
	"unavailable for character condition":                                               "modern.err.cmd.condition_unavailable",
	"retired character cannot launch":                                                   "modern.err.cmd.retired_no_campaign",
	"campaign cooldown active":                                                          "modern.err.cmd.campaign_cooldown",
	"venture campaigns unavailable during bankruptcy":                                   "modern.err.cmd.bankruptcy_no_venture",
	"finance_cooldown":                                                                  "modern.err.cmd.finance_cooldown",
	"trial separation requires spouse":                                                  "modern.err.cmd.trial_sep_requires_spouse",
	"already_trying_to_conceive":                                                        "modern.err.cmd.already_ttc",
	"contact_cap_reached":                                                               "modern.err.cmd.contact_cap_28",
	"requires valid visa":                                                               "modern.err.cmd.requires_valid_visa",
	"entry restricted or re-entry ban":                                                  "modern.err.cmd.entry_restricted",
	"skilled_work_requires_qualification":                                               "modern.err.cmd.skilled_work_qual",
	"golden_visa_unavailable":                                                           "modern.err.cmd.golden_visa_unavail",
	"permanent_residency_requires_stay":                                                 "modern.err.cmd.pr_requires_stay",
	"naturalization_requires_b1_language":                                               "modern.err.cmd.nat_requires_b1",
	"naturalization_requires_stay":                                                      "modern.err.cmd.nat_requires_stay",
	"asylum_requires_crisis_or_persecution":                                             "modern.err.cmd.asylum_requires_crisis",
	"asylum_article_1f_bar":                                                             "modern.err.cmd.asylum_article_1f",
	"asylum_destination_unsafe":                                                         "modern.err.cmd.asylum_dest_unsafe",
	"classroom language cap c1":                                                         "modern.err.cmd.classroom_c1_cap",
	"student_visa_forbids_business":                                                     "modern.err.cmd.student_visa_no_biz",
	"student_visa_campus_only":                                                          "modern.err.cmd.student_visa_campus_only",
	"student_visa_rung_limit":                                                           "modern.err.cmd.student_visa_rung_limit",
	"whv_seasonal_role_limit":                                                           "modern.err.cmd.whv_seasonal_limit",
	"whv_employer_6m_cap":                                                               "modern.err.cmd.whv_employer_6m",
	"whv_no_bilateral_treaty":                                                           "modern.err.cmd.whv_no_treaty",
	"whv_age_exceeded":                                                                  "modern.err.cmd.whv_age_exceeded",
	"whv_already_used":                                                                  "modern.err.cmd.whv_already_used",
	"spouse_visa_requires_partner":                                                      "modern.err.cmd.spouse_visa_partner",
	"spouse_visa_requires_history":                                                      "modern.err.cmd.spouse_visa_history",
	"study_abroad_language_gate":                                                        "modern.err.cmd.study_abroad_lang",
	"study_abroad_subsistence_proof":                                                    "modern.err.cmd.study_abroad_funds",
	"digital_nomad_visa_unavailable":                                                    "modern.err.cmd.dnv_unavailable",
	"dnv_requires_remote_income":                                                        "modern.err.cmd.dnv_remote_income",
	"dnv_income_or_savings_insufficient":                                                "modern.err.cmd.dnv_income_low",
	"nomad_visa_forbids_mortgage":                                                       "modern.err.cmd.nomad_no_mortgage",
	"remote-only permit":                                                                "modern.err.cmd.remote_permit_no_local_job",
	"prohibits local domestic employment":                                               "modern.err.cmd.remote_permit_no_local_job",
	"ict_requires_mnc_employer":                                                         "modern.err.cmd.ict_mnc_employer",
	"ict_requires_tenure":                                                               "modern.err.cmd.ict_tenure",
	"ict_requires_rung":                                                                 "modern.err.cmd.ict_rung",
	"ict_requires_performance":                                                          "modern.err.cmd.ict_performance",
	"ict_employer_distressed":                                                           "modern.err.cmd.ict_distressed",
	"ict_requires_foreign_hub":                                                          "modern.err.cmd.ict_foreign_hub",
	"ict_not_in_mnc_footprint":                                                          "modern.err.cmd.ict_not_in_footprint",
	"ict_cooling_off_active":                                                            "modern.err.cmd.ict_cooling_off",
	"subsidiary_requires_headcount":                                                     "modern.err.cmd.sub_headcount",
	"subsidiary_requires_productivity":                                                  "modern.err.cmd.sub_productivity",
	"subsidiary_requires_ebitda_streak":                                                 "modern.err.cmd.sub_ebitda_streak",
	"subsidiary must target a foreign country":                                          "modern.err.cmd.sub_foreign_country",
	"irregular overstay status":                                                         "modern.err.cmd.irregular_overstay",
	"requires local work authorization or visa":                                         "modern.err.cmd.local_work_auth",
	"asylum claim is under adjudication":                                                "modern.err.cmd.asylum_adjudication",
	"employer-bound and firm does not sponsor":                                          "modern.err.cmd.employer_bound_visa",
	"active permit does not grant local work authorization":                             "modern.err.cmd.permit_no_work_auth",
	"whv_same_country":                                                                  "modern.err.cmd.whv_same_country",
	"whv_free_move_held":                                                                "modern.err.cmd.whv_free_move_held",
	"whv_age_under_18":                                                                  "modern.err.cmd.whv_age_under_18",
	"discreet_mode_requires_partner":                                                    "modern.err.cmd.discreet_partner",
	"transition_lgr_requires_clinical":                                                  "modern.err.cmd.transition_lgr_clinical",
	"already at maximum observance":                                                     "modern.err.cmd.max_observance",
	"already secular":                                                                   "modern.err.cmd.already_secular",
	"already_unaffiliated":                                                              "modern.err.cmd.already_secular",
	"already following this religion":                                                   "modern.err.cmd.already_following_religion",
	"insufficient mental bandwidth":                                                     "modern.err.cmd.insufficient_bandwidth",
	"target is already a spouse":                                                        "modern.err.cmd.target_already_spouse",
	"target is already a committed partner":                                             "modern.err.cmd.target_already_partner",
	"requires an active partner or spouse":                                              "modern.err.cmd.requires_partner_or_spouse",
	"no residential market quote available":                                             "modern.err.cmd.no_residential_quote",
	"requires a minor child":                                                            "modern.err.cmd.requires_minor_child",
	"requires at least one living minor child":                                          "modern.err.cmd.requires_minor_child",
	"no owned property to toggle":                                                       "modern.err.cmd.no_property_to_toggle",
	"no resellable owned gear":                                                          "modern.err.cmd.no_resellable_gear",
	"no owned business":                                                                 "modern.err.cmd.no_owned_business",
	"no active fixed deposit":                                                           "modern.err.cmd.no_active_deposit",
	"no bond holding to sell":                                                           "modern.err.cmd.no_bond_to_sell",
	"subscription is not active":                                                        "modern.err.cmd.sub_not_active",
	"cannot relocate while incarcerated":                                                "modern.err.cmd.relocate_incarcerated",
	"cannot relocate during compulsory military service":                                "modern.err.cmd.relocate_military",
	"income-contingent loan unavailable":                                                "modern.err.cmd.icl_unavail_text",
	"luxury lease unavailable during bankruptcy":                                        "modern.err.cmd.luxury_lease_bankrupt",
	"credit line unavailable during bankruptcy":                                         "modern.err.cmd.credit_line_bankrupt",
	"auto loan unavailable during bankruptcy":                                           "modern.err.cmd.auto_loan_bankrupt",
	"already in active bankruptcy restructuring":                                        "modern.err.cmd.already_bankrupt",
	"debt load or arrears insufficient for voluntary bankruptcy":                        "modern.err.cmd.voluntary_bankruptcy_low",
	"already enrolled in this welfare program":                                          "modern.err.cmd.already_welfare",
	"unemployment insurance requires unemployment":                                      "modern.err.cmd.ui_requires_unemployed",
	"unemployment insurance requires recent involuntary layoff":                         "modern.err.cmd.ui_requires_layoff",
	"unemployment insurance unavailable in current welfare tier or residency":           "modern.err.cmd.ui_tier_unavail",
	"social assistance unavailable for current citizenship or tier":                     "modern.err.cmd.sa_tier_unavail",
	"income or savings exceed social assistance threshold":                              "modern.err.cmd.sa_means_exceeded",
	"day labor available once per month":                                                "modern.err.cmd.day_labor_cooldown",
	"day labor reserved for unemployed, homeless, or low-cash households":               "modern.err.cmd.day_labor_distress",
	"already living with parents":                                                       "modern.err.cmd.already_living_parents",
	"family shelter reserved for housing distress":                                      "modern.err.cmd.family_shelter_distress",
	"no living local parent available for emergency shelter":                            "modern.err.cmd.no_local_parent_shelter",
	"retirement contributions require age":                                              "modern.err.cmd.retire_contrib_age",
	"no tax-advantaged retirement wrapper available":                                    "modern.err.cmd.no_retire_wrapper",
	"contribution amount must be positive":                                              "modern.err.cmd.contrib_positive",
	"contribution exceeds remaining annual retirement limit":                            "modern.err.cmd.contrib_exceeds_limit",
	"no positive retirement account balance to withdraw":                                "modern.err.cmd.no_retire_balance",
	"withdrawal amount must be positive":                                                "modern.err.cmd.withdraw_positive",
	"withdrawal exceeds retirement account balance":                                     "modern.err.cmd.withdraw_exceeds_bal",

	// Crime, syndicate, civic, business, M&A/IPO, SBLOC/wealth, pets/hobbies/bucket/civil/psych.
	"crime_blocked_in_custody":                                        "modern.err.cmd.crime_in_custody",
	"crime_requires_min_age":                                          "modern.err.cmd.crime_min_age",
	"offense cooldown active":                                         "modern.err.cmd.offense_cooldown",
	"insufficient bandwidth for offense":                              "modern.err.cmd.offense_bandwidth",
	"embezzlement_requires_position":                                  "modern.err.cmd.embezzlement_position",
	"tax_fraud_requires_assets":                                       "modern.err.cmd.tax_fraud_assets",
	"prison_routine_requires_incarceration":                           "modern.err.cmd.prison_routine_only",
	"no_dirty_proceeds_to_launder":                                    "modern.err.cmd.no_dirty_proceeds",
	"launder_business_requires_owned_firm":                            "modern.err.cmd.launder_needs_firm",
	"launder_offshore_requires_50k":                                   "modern.err.cmd.launder_offshore_50k",
	"expungement_requires_clean_status":                               "modern.err.cmd.expunge_clean_status",
	"expungement cooldown active":                                     "modern.err.cmd.expunge_cooldown",
	"no_unexpunged_conviction":                                        "modern.err.cmd.no_unexpunged_conviction",
	"expungement_statutory_wait_active":                               "modern.err.cmd.expunge_wait",
	"criminal_record_sector_blocked":                                  "modern.err.cmd.crime_sector_blocked",
	"visa_criminal_inadmissible":                                      "modern.err.cmd.visa_criminal_inadmissible",
	"syndicate_witsec_barred":                                         "modern.err.cmd.syndicate_witsec_barred",
	"syndicate_already_member":                                        "modern.err.cmd.syndicate_already_member",
	"syndicate_requires_rep_30":                                       "modern.err.cmd.syndicate_rep_30",
	"syndicate_found_requires_age_23":                                 "modern.err.cmd.syndicate_found_age_23",
	"syndicate_found_requires_rep_50":                                 "modern.err.cmd.syndicate_found_rep_50",
	"syndicate_found_requires_front_or_contacts":                      "modern.err.cmd.syndicate_found_front",
	"syndicate_requires_membership":                                   "modern.err.cmd.syndicate_requires_member",
	"syndicate_already_max_rank":                                      "modern.err.cmd.syndicate_max_rank",
	"syndicate_promotion_gates_unmet":                                 "modern.err.cmd.syndicate_promo_gates",
	"syndicate_crew_requires_capo":                                    "modern.err.cmd.syndicate_crew_capo",
	"syndicate_crew_at_cap":                                           "modern.err.cmd.syndicate_crew_cap",
	"syndicate_crew_member_not_found":                                 "modern.err.cmd.syndicate_crew_not_found",
	"syndicate_racket_requires_soldier":                               "modern.err.cmd.syndicate_racket_soldier",
	"syndicate_racket_requires_edu_50":                                "modern.err.cmd.syndicate_racket_edu_50",
	"syndicate_racket_requires_owned_firm":                            "modern.err.cmd.syndicate_racket_firm",
	"syndicate_racket_sector_incompatible":                            "modern.err.cmd.syndicate_racket_sector",
	"syndicate_bribe_not_active":                                      "modern.err.cmd.syndicate_bribe_not_active",
	"syndicate_bribe_requires_soldier":                                "modern.err.cmd.syndicate_bribe_soldier",
	"syndicate_bribe_role_already_active":                             "modern.err.cmd.syndicate_bribe_active",
	"syndicate_bribe_at_cap":                                          "modern.err.cmd.syndicate_bribe_cap",
	"syndicate_buyout_requires_capo":                                  "modern.err.cmd.syndicate_buyout_capo",
	"syndicate_buyout_requires_clean_case":                            "modern.err.cmd.syndicate_buyout_case",
	"syndicate_buyout_requires_zero_dirty":                            "modern.err.cmd.syndicate_buyout_dirty",
	"witsec_requires_cooperation":                                     "modern.err.cmd.witsec_cooperation",
	"launder_exceeds_front_cap":                                       "modern.err.cmd.launder_front_cap",
	"civic_witsec_barred":                                             "modern.err.cmd.civic_witsec",
	"civic_requires_citizenship":                                      "modern.err.cmd.civic_citizenship",
	"civic_felony_barred":                                             "modern.err.cmd.civic_felony",
	"civic_campaign_already_active":                                   "modern.err.cmd.civic_campaign_active",
	"civic_country_not_electoral":                                     "modern.err.cmd.civic_not_electoral",
	"civic_term_limit_reached":                                        "modern.err.cmd.civic_term_limit",
	"civic_appointment_unsupported":                                   "modern.err.cmd.civic_appt_unsupported",
	"civic_cadre_requires_degree":                                     "modern.err.cmd.civic_cadre_degree",
	"civic_cabinet_requires_rep_55":                                   "modern.err.cmd.civic_cabinet_rep",
	"civic_no_active_campaign":                                        "modern.err.cmd.civic_no_campaign",
	"civic_campaign_action_cooldown":                                  "modern.err.cmd.civic_campaign_cd",
	"civic_action_unavailable_in_track":                               "modern.err.cmd.civic_action_track",
	"civic_policy_requires_rung_2":                                    "modern.err.cmd.civic_policy_r2",
	"civic_policy_requires_rung_3":                                    "modern.err.cmd.civic_policy_r3",
	"civic_policy_requires_rung_4":                                    "modern.err.cmd.civic_policy_r4",
	"civic_policy_cooldown":                                           "modern.err.cmd.civic_policy_cd",
	"civic_taskforce_requires_mayor_or_exec":                          "modern.err.cmd.civic_taskforce_rank",
	"civic_taskforce_requires_clean_officeholder":                     "modern.err.cmd.civic_taskforce_clean",
	"civic_taskforce_cooldown":                                        "modern.err.cmd.civic_taskforce_cd",
	"civic_requires_office_or_campaign":                               "modern.err.cmd.civic_needs_office",
	"civic_illicit_requires_underworld_tie":                           "modern.err.cmd.civic_illicit_tie",
	"civic_illicit_funds_cooldown":                                    "modern.err.cmd.civic_illicit_cd",
	"civic_not_in_office":                                             "modern.err.cmd.civic_not_in_office",
	"private practice requires an active local professional license":  "modern.err.cmd.private_practice_license",
	"incompatible with sector":                                        "modern.err.cmd.biz_sector_incompat",
	"private practice staffing is capped":                             "modern.err.cmd.private_practice_cap",
	"franchise unit pricing is locked":                                "modern.err.cmd.franchise_pricing_locked",
	"already active":                                                  "modern.err.cmd.franchise_already_active",
	"cannot launch a franchise network":                               "modern.err.cmd.cannot_launch_franchise",
	"no eligible active adult side hustle to incorporate":             "modern.err.cmd.no_hustle_incorporate",
	"rideshare driving requires an owned vehicle":                     "modern.err.cmd.rideshare_vehicle",
	"licensed advisory requires an active local professional license": "modern.err.cmd.licensed_advisory_lic",
	"cannot expand franchise while incarcerated":                      "modern.err.cmd.franchise_incarcerated",
	"cannot incorporate side hustle while incarcerated":               "modern.err.cmd.incorporate_incarcerated",
	"cannot incorporate side hustle while retired":                    "modern.err.cmd.incorporate_retired",
	"ipo_lockup":                              "modern.err.cmd.ipo_lockup",
	"ipo_already_public":                      "modern.err.cmd.ipo_already_public",
	"ipo_prereqs_unmet":                       "modern.err.cmd.ipo_prereqs",
	"funding_max_stage":                       "modern.err.cmd.funding_max_stage",
	"funding_cooldown":                        "modern.err.cmd.funding_cooldown",
	"funding_prereqs_unmet":                   "modern.err.cmd.funding_prereqs",
	"funding_founder_floor":                   "modern.err.cmd.funding_founder_floor",
	"max_cofounders":                          "modern.err.cmd.max_cofounders",
	"no_eligible_cofounder":                   "modern.err.cmd.no_eligible_cofounder",
	"already_cofounder":                       "modern.err.cmd.already_cofounder",
	"cannot_acquire_own_employer":             "modern.err.cmd.acquire_own_employer",
	"no_eligible_target_firm":                 "modern.err.cmd.no_target_firm",
	"ma_incompatible_target":                  "modern.err.cmd.ma_incompat_target",
	"ma_target_too_young":                     "modern.err.cmd.ma_target_young",
	"ma_practice_blocked":                     "modern.err.cmd.ma_practice_blocked",
	"lbo_covenant_exceeded":                   "modern.err.cmd.lbo_covenant",
	"sbloc_collateral_locked":                 "modern.err.cmd.sbloc_collateral_locked",
	"sbloc_min_collateral_unmet":              "modern.err.cmd.sbloc_min_collateral",
	"sbloc_ltv_50_exceeded":                   "modern.err.cmd.sbloc_ltv_50",
	"no active sbloc balance to repay":        "modern.err.cmd.sbloc_no_balance",
	"philanthropy_arrears_or_bankruptcy":      "modern.err.cmd.philanthropy_arrears",
	"foundation_min_corpus":                   "modern.err.cmd.foundation_min_corpus",
	"child_trust_cooldown":                    "modern.err.cmd.child_trust_cd",
	"child_trust_requires_living_child":       "modern.err.cmd.child_trust_living",
	"child_trust_age_reached":                 "modern.err.cmd.child_trust_age",
	"child_trust_max_per_child":               "modern.err.cmd.child_trust_max",
	"child_trust_min_principal":               "modern.err.cmd.child_trust_min_prin",
	"angel_accredited_required":               "modern.err.cmd.angel_accredited",
	"lp_qualified_required":                   "modern.err.cmd.lp_qualified",
	"angel_max_positions":                     "modern.err.cmd.angel_max_pos",
	"lp_max_positions":                        "modern.err.cmd.lp_max_pos",
	"private_markets_restricted":              "modern.err.cmd.private_markets_restricted",
	"parent_care_requires_living_parent":      "modern.err.cmd.parent_care_living",
	"no_living_sibling":                       "modern.err.cmd.no_living_sibling",
	"hobby_not_competitive":                   "modern.err.cmd.hobby_not_competitive",
	"parent_care_already_set":                 "modern.err.cmd.parent_care_set",
	"hobby_club_requires_active_hobby":        "modern.err.cmd.hobby_club_active",
	"train_pet_requires_pet":                  "modern.err.cmd.train_pet_needs_pet",
	"pet_therapy_species_ineligible":          "modern.err.cmd.pet_therapy_species",
	"pet_already_therapy_certified":           "modern.err.cmd.pet_already_certified",
	"pet_therapy_requires_skill_50":           "modern.err.cmd.pet_therapy_50",
	"pet_show_requires_skill_40":              "modern.err.cmd.pet_show_40",
	"bucket_list_age_locked":                  "modern.err.cmd.bucket_age_locked",
	"bucket goal already completed":           "modern.err.cmd.bucket_completed",
	"bucket_list_full":                        "modern.err.cmd.bucket_full",
	"bucket_list_min_three":                   "modern.err.cmd.bucket_min_three",
	"civil_age_locked":                        "modern.err.cmd.civil_age_locked",
	"civil_incarcerated":                      "modern.err.cmd.civil_incarcerated",
	"civil_docket_full":                       "modern.err.cmd.civil_docket_full",
	"civil_cooldown":                          "modern.err.cmd.civil_cooldown",
	"civil_prereq_wrongful_term":              "modern.err.cmd.civil_wrongful_term",
	"civil_prereq_landlord_tenant":            "modern.err.cmd.civil_landlord_tenant",
	"civil_prereq_ip_patent":                  "modern.err.cmd.civil_ip_patent",
	"civil_prereq_defamation_nda":             "modern.err.cmd.civil_defamation_nda",
	"no active civil case matching selection": "modern.err.cmd.civil_no_case",
	"psych_med_age_locked":                    "modern.err.cmd.psych_med_age",
	"psych_med_incarcerated":                  "modern.err.cmd.psych_med_incarcerated",
	"psych_med_requires_condition":            "modern.err.cmd.psych_med_condition",

	// v1.4.0 & v1.5.0 domain codes (previously unmapped).
	"fo_exists":                       "modern.err.cmd.fo_exists",
	"fo_min_net_worth":                "modern.err.cmd.fo_min_net_worth",
	"fo_min_seed":                     "modern.err.cmd.fo_min_seed",
	"no_family_office":                "modern.err.cmd.no_family_office",
	"fo_fundraise_cooldown":           "modern.err.cmd.fo_fundraise_cd",
	"fo_mfo_prereq":                   "modern.err.cmd.fo_mfo_prereq",
	"fo_lp_cap_reached":               "modern.err.cmd.fo_lp_cap",
	"requires_raw_land":               "modern.err.cmd.requires_raw_land",
	"already_developing":              "modern.err.cmd.already_developing",
	"sanctions_asset_frozen":          "modern.err.cmd.sanctions_asset_frozen",
	"heloc_ineligible_actor":          "modern.err.cmd.heloc_ineligible_actor",
	"heloc_credit_low":                "modern.err.cmd.heloc_credit_low",
	"heloc_property_ineligible":       "modern.err.cmd.heloc_prop_ineligible",
	"heloc_cltv_capped":               "modern.err.cmd.heloc_cltv_capped",
	"tlh_not_underwater":              "modern.err.cmd.tlh_not_underwater",
	"tlh_wash_sale_same":              "modern.err.cmd.tlh_wash_sale",
	"remittance_not_family":           "modern.err.cmd.remittance_not_family",
	"remittance_sanctions_embargo":    "modern.err.cmd.remittance_embargo",
	"reunification_not_family":        "modern.err.cmd.reunification_not_family",
	"already_in_country":              "modern.err.cmd.already_in_country",
	"already_sponsored":               "modern.err.cmd.already_sponsored",
	"reunification_requires_citizen":  "modern.err.cmd.reunification_citizen",
	"reunification_status_ineligible": "modern.err.cmd.reunification_status",
	"reunification_net_worth_low":     "modern.err.cmd.reunification_nw_low",
	"reunification_parent_age_65":     "modern.err.cmd.reunification_parent_65",
	"reunification_sanctions_embargo": "modern.err.cmd.reunification_embargo",
	"reunification_income_floor":      "modern.err.cmd.reunification_income_floor",
	"child_not_minor":                 "modern.err.cmd.child_not_minor",
	"no_heritage_lang":                "modern.err.cmd.no_heritage_lang",
	"sanctions_license_cooldown":      "modern.err.cmd.sanctions_license_cd",
	"no_frozen_assets":                "modern.err.cmd.no_frozen_assets",
	"sanctions_license_prereq":        "modern.err.cmd.sanctions_license_prereq",
	"pi_cooldown":                     "modern.err.cmd.pi_cooldown",
	"corp_esp_cooldown":               "modern.err.cmd.corp_esp_cooldown",
	"press_leak_cooldown":             "modern.err.cmd.press_leak_cooldown",
	"blackmail_cooldown":              "modern.err.cmd.blackmail_cooldown",
	"nda_cooldown":                    "modern.err.cmd.nda_cooldown",
	"counter_intel_cooldown":          "modern.err.cmd.counter_intel_cooldown",
	"max_covert_ops_reached":          "modern.err.cmd.max_covert_ops",
	"secret_not_found":                "modern.err.cmd.secret_not_found",
	"secret_not_active":               "modern.err.cmd.secret_not_active",
	"secret_not_confirmed":            "modern.err.cmd.secret_not_confirmed",
	"secret_not_leverage":             "modern.err.cmd.secret_not_leverage",
	"secret_not_own":                  "modern.err.cmd.secret_not_own",
	"op_not_found":                    "modern.err.cmd.op_not_found",

	// v3.2.0 Wave 2 complete ActionBlockedError contract mappings (V32-L10N-01..13).
	"civic_already_founded_party":                                                    "modern.err.cmd.civic_already_founded_party",
	"civic_party_roster_full":                                                        "modern.err.cmd.civic_party_roster_full",
	"civic_bill_max_amendments_reached":                                              "modern.err.cmd.civic_bill_max_amendments",
	"civic_no_bill_for_executive_action":                                             "modern.err.cmd.civic_no_bill_exec",
	"civic_bill_not_on_executive_desk":                                               "modern.err.cmd.civic_bill_not_exec_desk",
	"civic_override_requires_legislator":                                             "modern.err.cmd.civic_override_legislator",
	"civic_bill_not_vetoed":                                                          "modern.err.cmd.civic_bill_not_vetoed",
	"civic_memoir_already_published":                                                 "modern.err.cmd.civic_memoir_published",
	"civic_foundation_already_established":                                           "modern.err.cmd.civic_foundation_established",
	"civic_budget_annual_cooldown":                                                   "modern.err.cmd.civic_budget_cooldown",
	"civic_budget_shares_sum_invalid":                                                "modern.err.cmd.civic_budget_shares_invalid",
	"civic_outside_election_window":                                                  "modern.err.cmd.civic_outside_election_window",
	"civic_envoy_cooldown":                                                           "modern.err.cmd.civic_envoy_cooldown",
	"civic_primary_cooldown":                                                         "modern.err.cmd.civic_primary_cooldown",
	"civic_primary_already_won":                                                      "modern.err.cmd.civic_primary_already_won",
	"civic_mayor_requires_rep_35_or_r1":                                              "modern.err.cmd.civic_mayor_prereq",
	"civic_r3_requires_rep_45_or_r1":                                                 "modern.err.cmd.civic_r3_prereq",
	"civic_speaker_requires_legislator_or_party_leader":                              "modern.err.cmd.civic_speaker_prereq",
	"civic_exec_requires_r3_or_rep_65_primary":                                       "modern.err.cmd.civic_exec_prereq",
	"already has mobile wallet or formal bank access":                                "modern.err.cmd.v2180_has_wallet_or_bank",
	"already holds formal bank account":                                              "modern.err.cmd.v2180_has_formal_bank",
	"savings account frozen under sanctions":                                         "modern.err.cmd.v2180_savings_frozen",
	"amount exceeds informal moneylender ceiling (3x monthly median wage)":           "modern.err.cmd.v2180_moneylender_cap",
	"requires an active private foundation":                                          "modern.err.cmd.v2180_requires_foundation",
	"no in-progress self-build project to advance":                                   "modern.err.cmd.v2180_no_self_build",
	"self-build project already in progress":                                         "modern.err.cmd.v2180_self_build_active",
	"current job is onsite and does not permit remote commuting":                     "modern.err.cmd.v2180_job_onsite_only",
	"property already has a co-owner":                                                "modern.err.cmd.v2180_prop_has_coowner",
	"co-owner must be a trusted kin, friend, partner, or roommate (trust 35+)":       "modern.err.cmd.v2180_coowner_trust",
	"active moneylender loan limit reached":                                          "modern.err.cmd.v2180_moneylender_limit",
	"cannot borrow while in moneylender arrears":                                     "modern.err.cmd.v2180_moneylender_arrears",
	"moneylender unavailable during bankruptcy":                                      "modern.err.cmd.v2180_moneylender_bankrupt",
	"credit score too low for moneylender":                                           "modern.err.cmd.v2180_moneylender_credit",
	"debt-to-income ratio too high for moneylender":                                  "modern.err.cmd.v2180_moneylender_dti",
	"target currency matches residence currency":                                     "modern.err.cmd.v2180_same_currency",
	"already in requested shelter tier":                                              "modern.err.cmd.v2180_shelter_same_tier",
	"only available during housing emergency":                                        "modern.err.cmd.v2180_shelter_emergency_only",
	"enter public shelter or complete caseworker intake before transitional housing": "modern.err.cmd.v2180_transitional_prereq",
	"no active savings account found":                                                "modern.err.cmd.v2180_no_savings",
	"maximum active custom goals reached":                                            "modern.err.cmd.v2230_max_goals",
	"maximum active life vows reached (3)":                                           "modern.err.cmd.v2230_max_vows",
	"vow already active":                                                             "modern.err.cmd.v2230_vow_active",
	"maximum active rituals reached (4)":                                             "modern.err.cmd.v2230_max_rituals",
	"passion project already in progress":                                            "modern.err.cmd.v2230_passion_in_progress",
	"maximum active passion projects reached":                                        "modern.err.cmd.v2230_max_passions",
	"floor area room capacity reached":                                               "modern.err.cmd.v2230_room_capacity",
	"room already built":                                                             "modern.err.cmd.v2230_room_built",
	"piece already owned":                                                            "modern.err.cmd.v2230_piece_owned",
	"travel collectible requires at least one trip or visited country":               "modern.err.cmd.v2230_travel_collectible",
	"collection already loaned to museum":                                            "modern.err.cmd.v2230_collection_loaned",
	"collection set incomplete":                                                      "modern.err.cmd.v2230_collection_incomplete",
	"homestead already established":                                                  "modern.err.cmd.v2230_homestead_active",
	"no active homestead":                                                            "modern.err.cmd.v2230_no_homestead",
	"homestead requires suburban/rural home or land":                                 "modern.err.cmd.v2230_homestead_land_req",
	"owned property required for homestead":                                          "modern.err.cmd.v2230_homestead_prop_req",
	"board_ousted":                                                                   "modern.err.cmd.board_ousted",
	"insufficient_public_float":                                                      "modern.err.cmd.insufficient_public_float",
	"not_public":                                                                     "modern.err.cmd.not_public",
	"no_business_debt":                                                               "modern.err.cmd.no_business_debt",
	"buyback_cooldown":                                                               "modern.err.cmd.buyback_cooldown",
	"secondary_cooldown":                                                             "modern.err.cmd.secondary_cooldown",
	"debt_refi_cooldown":                                                             "modern.err.cmd.debt_refi_cooldown",
	"re_ipo_cooldown":                                                                "modern.err.cmd.re_ipo_cooldown",
	"casino_venue creation is disabled in classroom mode":                            "modern.err.cmd.casino_classroom_disabled",
	"gaming commission requires a clean criminal record for casino licensing":        "modern.err.cmd.casino_clean_record",
	"headcount must be in [1, 250]":                                                  "modern.err.cmd.headcount_bounds",
	"rd_cap_reached":                                                                 "modern.err.cmd.rd_cap_reached",
	"rd_headcount_low":                                                               "modern.err.cmd.rd_headcount_low",
	"fo_gp_skin_in_game_floor":                                                       "modern.err.cmd.fo_gp_skin_floor",
	"select an owned business":                                                       "modern.err.cmd.select_business",
	"select an owned property":                                                       "modern.err.cmd.select_property",
	"select an active loan":                                                          "modern.err.cmd.select_loan",
	"select a sovereign bond to sell":                                                "modern.err.cmd.select_bond",
	"select a fixed deposit to redeem":                                               "modern.err.cmd.select_cd",
	"cannot sell more shares than owned":                                             "modern.err.cmd.cannot_sell_more_owned",
	"character is already retired":                                                   "modern.err.cmd.already_retired",
	"already a citizen of target country":                                            "modern.err.cmd.already_citizen",
	"already citizen of target country":                                              "modern.err.cmd.already_citizen",
	"already holds work authorization in target country":                             "modern.err.cmd.already_work_auth",
	"already permanent resident":                                                     "modern.err.cmd.already_pr",
	"free movement already held":                                                     "modern.err.cmd.already_free_movement",
	"digital nomad visa or residency already held":                                   "modern.err.cmd.already_dnv",
	"investor visa or pr already held":                                               "modern.err.cmd.already_investor_visa",
	"spouse visa or free movement already held":                                      "modern.err.cmd.already_spouse_visa",
	"ancestry repatriation or pr already held":                                       "modern.err.cmd.already_ancestry_pr",
	"cannot request asylum inside current residence country":                         "modern.err.cmd.asylum_same_country",
	"naturalization_requires_active_residency":                                       "modern.err.cmd.naturalization_active_res",
	"entry timing applies before primary school enrollment":                          "modern.err.cmd.entry_timing_before_primary",
	"unavailable during incarceration or conscription":                               "modern.err.cmd.unavailable_custody_conscription",
	"unavailable while incarcerated or serving conscription":                         "modern.err.cmd.unavailable_custody_conscription",
	"evening academic bridge requires age 16+ on a non-university secondary track":   "modern.err.cmd.evening_bridge_prereq",
	"not experiencing school refusal":                                                "modern.err.cmd.not_school_refusal",
	"destination restricted by sanctions or visa ban":                                "modern.err.cmd.destination_sanctioned",
	"already on an active gap year":                                                  "modern.err.cmd.already_gap_year",
	"already on an active semester exchange":                                         "modern.err.cmd.already_semester_exchange",
	"already passed national civil-service exam":                                     "modern.err.cmd.already_passed_civil_exam",
	"enroll in school or night school before selecting a track":                      "modern.err.cmd.enroll_school_for_track",
	"clinical health sciences master's requires a biomedical or healthcare bachelor's degree": "modern.err.cmd.medical_masters_prereq",
	"professional degree requires medicine or law faculty":                                    "modern.err.cmd.professional_med_law",
	"classroom language cap c1 (85%) reached; live abroad for c2 immersion":                   "modern.err.cmd.classroom_lang_cap",
	"restaurant operations apply only to hospitality or specialty cafe venues":                "modern.err.cmd.restaurant_ops_only",
	"multi-venue expansion applies to hospitality, retail, and franchise firms":               "modern.err.cmd.multivenue_sector_only",
	"multi-venue smb expansion is scoped to firms with fewer than 30 staff":                   "modern.err.cmd.multivenue_smb_cap",
	"no ready prototype found":                                        "modern.err.cmd.no_ready_prototype",
	"prototype is not ready for commercialization":                    "modern.err.cmd.prototype_not_ready",
	"athlete is under medical or anti-doping suspension":              "modern.err.cmd.athlete_suspended",
	"requires an active pro sports profile":                           "modern.err.cmd.requires_pro_sports",
	"endorsements blocked during suspension":                          "modern.err.cmd.endorsements_suspended",
	"higher division ranking or wins required for endorsement offers": "modern.err.cmd.endorsements_rank_req",
	"no active sports career to retire from":                          "modern.err.cmd.no_sports_career_retire",
	"already retired from active sports competition":                  "modern.err.cmd.already_retired_sports",
	"recovery cooldown active before next bout or season":             "modern.err.cmd.sports_recovery_cooldown",
	"already competed in current quadrennial olympic cycle":           "modern.err.cmd.olympic_cycle_done",
	"already reached national tournament finals":                      "modern.err.cmd.national_finals_done",
	"already entered a motorsport event this month":                   "modern.err.cmd.action_cooldown",
	"already entered a race this month":                               "modern.err.cmd.action_cooldown",
	"driving license is currently suspended":                          "modern.err.cmd.license_suspended",
	"vehicle is already in peak condition":                            "modern.err.cmd.vehicle_peak_condition",
	"vehicle is already at maximum tuning tier 3":                     "modern.err.cmd.vehicle_max_tuning",
	"street racing is disabled in classroom mode":                     "modern.err.cmd.street_racing_classroom",
	"gambling is disabled in classroom mode":                          "modern.err.cmd.gambling_classroom",
	"casino venue is currently suspended":                             "modern.err.cmd.casino_suspended",
	"monthly responsible-gambling loss limit reached":                 "modern.err.cmd.gambling_loss_limit",
	"already enrolled in an active idol track":                        "modern.err.cmd.idol_already_enrolled",
	"requires an active idol trainee or artist contract":              "modern.err.cmd.idol_contract_req",
	"requires active idol contract":                                   "modern.err.cmd.idol_contract_req",
	"debut evaluation applies only to idol trainees":                  "modern.err.cmd.idol_trainee_only",
	"requires 3+ trainee months or vocal/dance average >= 50":         "modern.err.cmd.idol_debut_prereq",
	"requires debuted group or solo idol status":                      "modern.err.cmd.idol_debuted_req",
	"7-year contract renewal opens within 18 months of expiry":        "modern.err.cmd.idol_renewal_window",
	"solo pivot requires active idol group standing":                  "modern.err.cmd.idol_solo_group_req",
	"requires 1+ group comeback or 15k fanclub":                       "modern.err.cmd.idol_solo_prereq",
	"requires an active pro team league contract":                     "modern.err.cmd.pro_league_contract_req",
	"adopt a favorite local club first":                               "modern.err.cmd.adopt_club_first",
	"requires an arts hobby with skill >= 35":                         "modern.err.cmd.arts_hobby_skill_35",
	"requires any hobby with skill >= 30":                             "modern.err.cmd.any_hobby_skill_30",
	"requires music hobby skill >= 40 or conservatory degree":         "modern.err.cmd.music_skill_40",
	"requires sports hobby skill >= 55 or active pro profile":         "modern.err.cmd.sports_skill_55",
	"requires sports skill >= 60 or active pro athlete standing":      "modern.err.cmd.sports_skill_60",
	"requires skill >= 35":                                            "modern.err.cmd.skill_35_req",
	"requires skill >= 70 and competition medal":                      "modern.err.cmd.skill_70_medal_req",
	"pet not found":                                                            "modern.err.cmd.pet_not_found",
	"pet adoption requires stable housing":                                     "modern.err.cmd.pet_requires_stable_housing",
	"already enrolled in a university degree":                                  "modern.err.cmd.already_enrolled_degree",
	"requires owned primary residence":                                         "modern.err.cmd.requires_owned_primary",
	"reverse mortgage already active on primary home":                          "modern.err.cmd.reverse_mortgage_active",
	"primary residence ltv must be <= 20% for reverse mortgage":                "modern.err.cmd.reverse_mortgage_ltv",
	"insufficient home equity for reverse mortgage":                            "modern.err.cmd.reverse_mortgage_equity",
	"only active mortgages can be refinanced":                                  "modern.err.cmd.refi_mortgages_only",
	"collateral valuation unavailable":                                         "modern.err.cmd.collateral_val_unavail",
	"loan balance already zero":                                                "modern.err.cmd.loan_balance_zero",
	"mortgage locked due to prior foreclosure or bankruptcy":                   "modern.err.cmd.mortgage_foreclosure_lock",
	"qualifying income too low for revolving credit line":                      "modern.err.cmd.credit_line_income_low",
	"requested draw exceeds available revolving credit limit":                  "modern.err.cmd.credit_line_limit_exceeded",
	"auto loan fails 45% dti underwriting":                                     "modern.err.cmd.auto_loan_dti",
	"tax retainer already in requested state":                                  "modern.err.cmd.tax_retainer_same",
	"requires $250k net worth, an active business, or offshore account":        "modern.err.cmd.tax_retainer_prereq",
	"tourist travel blocked for destination":                                   "modern.err.cmd.travel_blocked_dest",
	"sabbatical destination restricted":                                        "modern.err.cmd.sabbatical_restricted",
	"already on sabbatical":                                                    "modern.err.cmd.already_on_sabbatical",
	"no active sabbatical":                                                     "modern.err.cmd.no_active_sabbatical",
	"biotech longevity wave has not emerged yet":                               "modern.err.cmd.biotech_not_emerged",
	"maximum longevity protocol reached (+50y)":                                "modern.err.cmd.max_longevity_reached",
	"requires active acute illness, injury, or uncontrolled chronic condition": "modern.err.cmd.requires_active_illness",
	"hrt is available only after female menopause":                             "modern.err.cmd.hrt_female_menopause",
	"hrt requires menopause onset":                                             "modern.err.cmd.hrt_menopause_onset",
	"already maintaining an active secret affair":                              "modern.err.cmd.affair_already_active",
	"cannot start a secret affair with primary spouse or partner":              "modern.err.cmd.affair_not_primary",
	"relationship is not active":                                               "modern.err.cmd.rel_not_active",
	"no existing relationship with target":                                     "modern.err.cmd.no_existing_rel",
	"already romantically linked or former partner":                            "modern.err.cmd.already_romantically_linked",
	"become_exclusive requires active dating stage":                            "modern.err.cmd.dating_stage_req",
	"become_exclusive requires >=3m dating, trust >= 45, romance >= 45":        "modern.err.cmd.dating_3m",
	"date_night requires an active dating or romantic partner":                 "modern.err.cmd.date_night_partner_req",
	"shared_trip requires exclusive, cohabiting, engaged, or married partner":  "modern.err.cmd.shared_trip_partner_req",
	"cohabit requires exclusive stage":                                         "modern.err.cmd.cohabit_exclusive_req",
	"cohabit requires >=6m exclusive, trust >= 60, romance >= 55":              "modern.err.cmd.exclusive_6m",
	"propose requires exclusive or cohabiting relationship":                    "modern.err.cmd.propose_stage_req",
	"break_up requires a non-married dating/engaged partner":                   "modern.err.cmd.break_up_partner_req",
	"rekindle requires an ex-partner":                                          "modern.err.cmd.rekindle_ex_req",
	"rekindle requires trust >= 40":                                            "modern.err.cmd.rekindle_trust_req",
	"counseling requires an active partner or spouse":                          "modern.err.cmd.counseling_partner_req",
	"reconcile requires a separated spouse":                                    "modern.err.cmd.reconcile_separated_req",
	"toggle_ldr_travel requires a long-distance partner or active ldr plan":    "modern.err.cmd.ldr_travel_req",
	"move_in requires an active spouse or civil partner":                       "modern.err.cmd.no_active_spouse",
	"spouse resides abroad; sponsor family reunification visa instead":         "modern.err.cmd.cohabit_same_city",
	"spouse already resides in your city":                                      "modern.err.cmd.already_in_country",
	"prenuptial agreement already signed":                                      "modern.err.cmd.prenup_already_signed",
	"target is not an active online dating match":                              "modern.err.cmd.not_dating_match",
	"target is not your child":                                                 "modern.err.cmd.target_not_child",
	"child is already an adult":                                                "modern.err.cmd.child_already_adult",
	"requires a minor child (< 18)":                                            "modern.err.cmd.requires_minor_child",
	"requires at least one living minor child (< 18)":                          "modern.err.cmd.requires_minor_child",
	"extracurricular_already_enrolled":                                         "modern.err.cmd.extracurricular_enrolled",
	"extracurricular_not_enrolled":                                             "modern.err.cmd.extracurricular_not_enrolled",
	"child_focus_already_set":                                                  "modern.err.cmd.child_focus_set",
	"self_elder_care_already_set":                                              "modern.err.cmd.elder_care_set",
	"hands_on_parent_care_requires_same_city":                                  "modern.err.cmd.hands_on_same_city",
	"family co-residence requires an accepted adult child offer":               "modern.err.cmd.family_coresidence_offer",
	"no active reciprocal care offer":                                          "modern.err.cmd.no_reciprocal_care_offer",
	"no active language course to stop":                                        "modern.err.cmd.no_lang_course_stop",
	"unsupported civil cause":                                                  "modern.err.cmd.unsupported_civil_cause",
	"invalid habit track":                                                      "modern.err.cmd.invalid_habit_track",
	"habit track is not currently active":                                      "modern.err.cmd.habit_not_active",
	"invalid quit mode":                                                        "modern.err.cmd.invalid_quit_mode",
	"invalid rehab mode":                                                       "modern.err.cmd.invalid_rehab_mode",
	"already in rehab program":                                                 "modern.err.cmd.already_in_rehab",
	"inpatient rehab requires protected leave or unemployment":                 "modern.err.cmd.inpatient_rehab_leave",
	"rehab requires dependent or recovering track":                             "modern.err.cmd.rehab_track_req",
	"unknown hobby discipline":                                                 "modern.err.cmd.unknown_hobby",
	"already at elite hobby tier":                                              "modern.err.cmd.hobby_already_elite",
	"no active hobby to pause":                                                 "modern.err.cmd.no_hobby_pause",
	"no upgradeable active hobby":                                              "modern.err.cmd.no_hobby_upgrade",
	"no bad-influence peers active":                                            "modern.err.cmd.no_bad_peers",
	"active syndicate members cannot hold judicial office":                     "modern.err.cmd.syndicate_no_judicial",
	"full-time public office holders cannot hold private employment":           "modern.err.cmd.civic_office_no_private_job",
	"sitting judges cannot found criminal syndicates":                          "modern.err.cmd.judge_conflict_incompat",
	"sitting judges cannot incorporate commercial businesses":                  "modern.err.cmd.judge_conflict_incompat",
	"sitting judges cannot join criminal syndicates":                           "modern.err.cmd.judge_conflict_incompat",
	"sitting judges cannot operate paid side hustles":                          "modern.err.cmd.judge_conflict_incompat",
	"sitting judges cannot start or operate commercial businesses":             "modern.err.cmd.judge_conflict_incompat",
	"onsite role requires residing in target city":                             "modern.err.cmd.onsite_same_city",
	"domestic remote role requires residing in employer country":               "modern.err.cmd.domestic_remote_country",
	"requires active employment":                                               "modern.err.cmd.requires_active_employment",
	"open job search first to discover available roles":                        "modern.err.cmd.open_job_search_first",
	"creator channel requires >= 10,000 subscribers to incorporate":            "modern.err.cmd.creator_subs_10k",
	"cannot set commercial real estate as primary residence":                   "modern.err.cmd.cre_not_primary",
	"cannot set external rent ask on primary or self-occupied cre property":    "modern.err.cmd.cre_no_external_rent",
	"must assign a commercial real estate property":                            "modern.err.cmd.cre_must_assign",
	"commercial property capacity smaller than business headcount":             "modern.err.cmd.cre_capacity_small",
	"property already in mint condition":                                       "modern.err.cmd.prop_mint_condition",
	"invalid_target":                                                           "modern.err.cmd.invalid_target",
	"no living social contact available":                                       "modern.err.cmd.no_living_contact",
	"no owned store item":                                                      "modern.err.cmd.no_owned_store_item",
	"no foreign market":                                                        "modern.err.cmd.no_foreign_market",
	"no active fixed deposit to redeem":                                        "modern.err.cmd.no_active_cd_redeem",
	"foundation_grant_cooldown":                                                "modern.err.cmd.foundation_grant_cooldown",
	"switching characters is available in sandbox mode only":                   "modern.err.cmd.sandbox_only",
	"business archetype cannot launch a franchise network":                     "modern.err.cmd.cannot_launch_franchise",
	"inventor's lab requires age 18+ and free status":                          "modern.err.cmd.age_18",
}

// needCashPrefixRules maps ActionStatusNeedCash detail prefixes (with amount parameter) to locale keys.
var needCashPrefixRules = []prefixErrorRule{
	{"insufficient funds for gift_support", "modern.err.cash.gift"},
	{"insufficient funds for down payment", "modern.err.cash.down_payment"},
	{"insufficient funds for tuition", "modern.err.cash.tuition"},
	{"insufficient funds for franchise network launch", "modern.err.cash.franchise_launch"},
	{"insufficient funds for business seed capital", "modern.err.cash.seed_capital"},
	{"insufficient funds for seed capital", "modern.err.cash.seed_capital"},
	{"insufficient funds for relocation", "modern.err.cash.relocation"},
	{"insufficient funds for biotech", "modern.err.cash.biotech"},
	{"insufficient funds for lobbying", "modern.err.cash.lobbying"},
	{"insufficient funds for offshore deposit", "modern.err.cash.offshore_deposit"},
	{"insufficient funds for legal defense", "modern.err.cash.legal_defense"},
	{"insufficient funds for dating_boost", "modern.err.cash.dating_boost"},
	{"insufficient funds for date_night", "modern.err.cash.date_night"},
	{"insufficient funds for shared_trip", "modern.err.cash.shared_trip"},
	{"insufficient cash for prenatal prep", "modern.err.cash.prenatal_prep"},
	{"insufficient cash for fertility preservation", "modern.err.cash.fertility_preservation"},
	{"insufficient cash for ivf cycle", "modern.err.cash.ivf_cycle"},
	{"insufficient cash for surrogacy", "modern.err.cash.surrogacy"},
	{"insufficient cash for adoption", "modern.err.cash.adoption"},
	{"insufficient funds for cohabit", "modern.err.cash.cohabit"},
	{"insufficient funds for underwater mortgage payoff", "modern.err.cash.underwater_mortgage"},
	{"insufficient funds for underwater auto loan payoff", "modern.err.cash.underwater_auto"},
	{"insufficient funds for housing deposit", "modern.err.cash.housing_deposit"},
	{"insufficient funds for property repair", "modern.err.cash.property_repair"},
	{"insufficient funds for property renovation", "modern.err.cash.property_renovation"},
	{"insufficient funds for refinance closing fee", "modern.err.cash.refinance_fee"},
	{"insufficient funds to repay credit line", "modern.err.cash.repay_credit_line"},
	{"insufficient funds for auto loan down payment", "modern.err.cash.auto_down_payment"},
	{"insufficient funds for civic candidacy", "modern.err.cash.civic_candidacy"},
	{"insufficient funds for civil service", "modern.err.cash.civil_service"},
	{"insufficient funds for civic media blitz", "modern.err.cash.civic_media_blitz"},
	{"insufficient funds for civic town hall", "modern.err.cash.civic_town_hall"},
	{"insufficient funds for civic patronage", "modern.err.cash.civic_patronage"},
	// V32-L10N-13: Statutory minimum-amount thresholds (not generic insufficient funds).
	{"charity_min_amount", "modern.err.cash.min_amount"},
	{"foundation_min_topup", "modern.err.cash.min_amount"},
	{"endowment below minimum", "modern.err.cash.min_amount"},
	{"cd_min_principal", "modern.err.cash.min_amount"},
	{"directed grant must be", "modern.err.cash.directed_grant_bounds"},
}

// prefixErrorRules handles structured legacy error strings that append dynamic suffixes/numbers.
var prefixErrorRules = []prefixErrorRule{
	{"insufficient funds for equity purchase", "modern.err.no_cash.equity"},
	{"insufficient funds for sovereign bond", "modern.err.no_cash.bond"},
	{"insufficient funds for relocation", "modern.err.no_cash.relocation"},
	{"insufficient funds for trade union dues", "modern.err.no_cash.union_dues"},
	{"insufficient funds for opportunity", "modern.err.no_cash.opportunity"},
	{"insufficient funds for down payment", "modern.err.no_cash.down_payment"},
	{"insufficient funds for gift_support", "modern.err.no_cash.gift"},
	{"insufficient funds for venture pitch", "modern.err.no_cash.venture_pitch"},
	{"insufficient funds for biotech", "modern.err.no_cash.biotech"},
	{"insufficient funds for lobbying", "modern.err.no_cash.lobbying"},
	{"insufficient funds for offshore deposit", "modern.err.no_cash.offshore_deposit"},
	{"insufficient offshore balance", "modern.err.no_cash.offshore_balance"},
	{"insufficient funds for legal defense", "modern.err.no_cash.legal_defense"},
	{"insufficient funds for storylet choice", "modern.err.no_cash.storylet_choice"},
	{"insufficient funds for research publication fee", "modern.err.no_cash.pub_fee"},
	{"insufficient funds for patent filing fee", "modern.err.no_cash.patent_fee"},
	{"insufficient funds for divorce legal fees", "modern.err.no_cash.divorce_fees"},
	{"insufficient funds for counseling", "modern.err.no_cash.counseling"},
	{"insufficient funds for prenuptial drafting", "modern.err.no_cash.prenup_drafting"},
	{"insufficient funds for larc insertion", "modern.err.no_cash.larc"},
	{"insufficient funds for will registration notary fee", "modern.err.no_cash.will_notary"},
	{"insufficient funds for term life monthly premium", "modern.err.no_cash.term_life"},
	{"insufficient funds for foreign subsidiary", "modern.err.no_cash.foreign_sub"},
	{"insufficient funds for visa", "modern.err.no_cash.visa"},
	{"insufficient funds for fixed deposit", "modern.err.no_cash.fixed_deposit"},
	{"insufficient cash for retirement contribution", "modern.err.no_cash.retirement_contrib"},
	{"insufficient cash for operation stake", "modern.err.no_cash.crime_stake"},
	{"insufficient cash for laundering structuring cost", "modern.err.no_cash.launder_fee"},
	{"insufficient cash for expungement filing", "modern.err.no_cash.expungement_fee"},
	{"insufficient cash for syndicate startup escrow", "modern.err.no_cash.syndicate_escrow"},
	{"insufficient cash for crew bonus", "modern.err.no_cash.crew_bonus"},
	{"insufficient cash for bribe retainer", "modern.err.no_cash.bribe_retainer"},
	{"insufficient cash for buyout severance", "modern.err.no_cash.buyout_severance"},
	{"need cash for m&a acquisition", "modern.err.no_cash.ma_acquisition"},
	{"insufficient funds to repay sbloc", "modern.err.no_cash.repay_sbloc"},
	{"insufficient funds for charitable gift", "modern.err.no_cash.wealth_alloc"},
	{"insufficient funds to endow foundation", "modern.err.no_cash.wealth_alloc"},
	{"insufficient funds for child trust", "modern.err.no_cash.wealth_alloc"},
	{"insufficient cash for angel ticket", "modern.err.no_cash.wealth_alloc"},
	{"insufficient cash for initial lp capital call", "modern.err.no_cash.wealth_alloc"},
	{"insufficient funds for wedding ceremony", "modern.err.no_cash.wedding"},
	{"insufficient funds for parent care arrangement", "modern.err.no_cash.parent_care"},
	{"insufficient cash for hobby club meetup", "modern.err.no_cash.hobby_club"},
	{"insufficient cash for pet training", "modern.err.no_cash.pet_training"},
	{"insufficient cash to file civil lawsuit", "modern.err.no_cash.civil_file"},
	{"insufficient cash to settle civil lawsuit", "modern.err.no_cash.civil_settle"},
	{"insufficient cash to start psychiatric medication", "modern.err.no_cash.psych_med"},
	{"insufficient funds", "modern.err.no_cash.generic"},
	{"insufficient cash", "modern.err.no_cash.generic"},
	{"requires license tag \"atpl_pilot\"", "modern.err.cmd.atpl_pilot"},
	{"requires license tag \"drivers_license\"", "modern.err.cmd.drivers_license"},
	{"requires license ", "modern.err.cmd.requires_local_license"},
	{"already enrolled in ", "modern.err.cmd.already_enrolled_degree"},
	{"already hold ", "modern.err.cmd.already_hold_degree"},
	{"already self-managing", "modern.err.cmd.max_self_managed_biz"},
	{"cannot sell ", "modern.err.cmd.no_holdings_to_sell"},
	{"voluntary retirement requires age", "modern.err.cmd.voluntary_retire_age"},
	{"insufficient mental bandwidth", "modern.err.cmd.insufficient_bandwidth"},
	{"requires health >=", "modern.err.cmd.health_below_license_min"},
	{"student loan requires credit score", "modern.err.cmd.student_loan_credit"},
	{"spinout seed capital must be at least", "modern.err.cmd.spinout_min_seed"},
	{"already using childcare tier", "modern.err.cmd.childcare_already_active"},
	{"credit score below", "modern.err.cmd.credit_score_min"},
	{"civic_requires_min_age_", "modern.err.cmd.civic_min_age"},
	{"franchise unit pricing is locked", "modern.err.cmd.franchise_pricing_locked"},
	{"franchise network requires headcount", "modern.err.cmd.franchise_headcount"},
	{"franchise network requires productivity", "modern.err.cmd.franchise_productivity"},
	{"incorporation requires 12+ months", "modern.err.cmd.incorporation_12m"},
	{"cola raise negotiation", "modern.err.cmd.cola_cooldown"},
	{"academic publishing requires", "modern.err.cmd.academic_publishing"},
	{"patent filing requires", "modern.err.cmd.patent_filing_prereq"},
	{"retired character cannot launch", "modern.err.cmd.retired_no_campaign"},
	{"retirement contributions require age", "modern.err.cmd.retire_contrib_age"},
	{"requires age 18+", "modern.err.cmd.age_18"},
	{"age 18+ required", "modern.err.cmd.age_18"},
	{"available from age 18", "modern.err.cmd.age_18"},
	{"requires age 16+", "modern.err.cmd.age_16"},
	{"age 16+ required", "modern.err.cmd.age_16"},
	{"age 17+ required", "modern.err.cmd.age_17"},
	{"age 8+ required", "modern.err.cmd.age_8"},
	{"pass_to_heir requires", "modern.err.cmd.age_55"},
	{"digital_nomad_visa_unavailable", "modern.err.cmd.dnv_unavailable"},
	{"crime_requires_min_age", "modern.err.cmd.crime_min_age"},
	{"no tax-advantaged retirement wrapper available", "modern.err.cmd.no_retire_wrapper"},
	{"publish paper cooldown active", "modern.err.cmd.publish_cooldown"},
	{"patent filing cooldown active", "modern.err.cmd.patent_cooldown"},
	{"offense cooldown active", "modern.err.cmd.offense_cooldown"},
	{"expungement cooldown active", "modern.err.cmd.expunge_cooldown"},
	{"campaign cooldown active", "modern.err.cmd.campaign_cooldown"},
	{"day labor available once per month", "modern.err.cmd.day_labor_cooldown"},
	{"basic_health_plan not offered in universal healthcare", "modern.err.cmd.universal_healthcare_catastrophic"},
	{"credential eligibility: requires health >=", "modern.err.cmd.health_below_license_min"},
	{"credential eligibility: mobility condition", "modern.err.cmd.mobility_condition"},
	{"slot \"", "modern.err.cmd.slot_occupied"},
	{"requires valid visa", "modern.err.cmd.requires_valid_visa"},
	{"entry restricted or re-entry ban", "modern.err.cmd.entry_restricted"},
	{"requires >=3m dating", "modern.err.cmd.dating_3m"},
	{"requires >=6m exclusive", "modern.err.cmd.exclusive_6m"},
	{"requires >=9m", "modern.err.cmd.tenure_9m_12m"},
	{"requires >=12m", "modern.err.cmd.tenure_9m_12m"},
	{"minimum 20% down payment", "modern.err.cmd.down_payment_20"},
	{"minimum 35% down payment", "modern.err.cmd.down_payment_35"},
	{"minimum 25% down payment", "modern.err.cmd.down_payment_25"},
	{"minimum 10% down payment", "modern.err.cmd.down_payment_10"},
	{"minimum offshore transfer", "modern.err.cmd.min_offshore_10k"},
	{"not currently employed", "modern.err.cmd.not_employed"},
	{"cannot launch a franchise network", "modern.err.cmd.cannot_launch_franchise"},
	{"private practice staffing is capped", "modern.err.cmd.private_practice_cap"},
	{"private practice requires an active local professional license", "modern.err.cmd.private_practice_license"},
	{"licensed advisory requires an active local professional license", "modern.err.cmd.licensed_advisory_lic"},
	{"no hiring firm in sector", "modern.err.cmd.no_hiring_firm"},
	{"credential eligibility", "modern.err.cmd.credential_eligibility"},
	{"already own credential", "modern.err.cmd.already_own_credential"},
	{"exam retake cooldown", "modern.err.cmd.exam_retake_cooldown"},
	{"no eligible granted patent", "modern.err.cmd.no_eligible_patent"},
	{"already launched a spinout", "modern.err.cmd.spinout_already_launched"},
	{"already residing in ", "modern.err.cmd.already_residing_city"},
	{"already at requested or max renovation", "modern.err.cmd.prop_max_renovation"},
	{"no holdings in market", "modern.err.cmd.no_holdings_to_sell"},
	{"already occupied", "modern.err.cmd.slot_occupied"},
	{"already subscribed", "modern.err.cmd.already_subscribed"},
	{"property occupancy locked", "modern.err.cmd.prop_occupancy_locked"},
	// V32-L10N-01..12 structured prefix rules.
	{"exceeds physical bandwidth ceiling", "modern.err.cmd.insufficient_bandwidth"},
	{"exceeds physical mental bandwidth ceiling", "modern.err.cmd.insufficient_bandwidth"},
	{"bookmark limit reached", "modern.err.cmd.bookmark_limit"},
	{"journal note limit reached", "modern.err.cmd.journal_note_limit"},
	{"prototype catalog ceiling", "modern.err.cmd.prototype_catalog_cap"},
	{"garage capacity reached", "modern.err.cmd.garage_capacity"},
	{"active business portfolio cap reached", "modern.err.cmd.biz_portfolio_cap"},
	{"single-step hiring capped", "modern.err.cmd.hiring_step_cap"},
	{"monthly gambling session cap reached", "modern.err.cmd.gambling_monthly_cap"},
	{"voluntary gambling self-exclusion active", "modern.err.cmd.gambling_self_excluded"},
	{"vehicle condition below 30%", "modern.err.cmd.vehicle_condition_race"},
	{"vehicle condition below ", "modern.err.cmd.vehicle_condition_low"},
	{"pro circuit requires tuning tier ", "modern.err.cmd.pro_circuit_tuning"},
	{"already retained higher tier ", "modern.err.cmd.higher_counsel_retained"},
	{"mortgage fails ", "modern.err.cmd.mortgage_dti"},
	{"naturalization_requires_stay", "modern.err.cmd.naturalization_stay"},
	{"permanent_residency_requires_stay", "modern.err.cmd.pr_stay"},
	{"budget ", "modern.err.cmd.prototype_budget_range"},
	{"propose requires ", "modern.err.cmd.propose_prereq"},
	{"prototype domain ", "modern.err.cmd.prototype_edu_req"},
	{"requires education >= ", "modern.err.cmd.min_education_req"},
	{"regional remote exceeds max timezone gap", "modern.err.cmd.remote_tz_gap"},
	{"counseling cooldown", "modern.err.cmd.counseling_cooldown"},
	{"finance_cooldown", "modern.err.cmd.finance_cooldown"},
	{"child mentoring on cooldown", "modern.err.cmd.child_mentor_cooldown"},
	{"business archetype ", "modern.err.cmd.biz_sector_incompat"},
}

// suffixErrorRules catches wrapped error clauses cleanly without substring scanning.
var suffixErrorRules = []suffixErrorRule{
	{"while incarcerated", "modern.err.cmd.incarcerated"},
	{"compulsory military service", "modern.err.cmd.compulsory_military"},
	{"ages 12-17", "modern.err.cmd.age_12_17"},
	{"age 17+", "modern.err.cmd.age_17"},
	{"age 8+", "modern.err.cmd.age_8"},
	{"age 18+", "modern.err.cmd.age_18"},
	{"age >= 55", "modern.err.cmd.age_55"},
	{"age 55+", "modern.err.cmd.age_55"},
	{"outside parenting range", "modern.err.cmd.parenting_age"},
	{"36% dti", "modern.err.cmd.dti_36"},
	{"45% dti", "modern.err.cmd.dti_45"},
	{"same city to move in together", "modern.err.cmd.cohabit_same_city"},
	{"already occupied", "modern.err.cmd.slot_occupied"},
	{"already subscribed", "modern.err.cmd.already_subscribed"},
	{"not offered in universal healthcare", "modern.err.cmd.universal_healthcare_catastrophic"},
	{"incompatible with business sector", "modern.err.cmd.cre_sector_incompatible"},
	{"incompatible with sector", "modern.err.cmd.biz_sector_incompat"},
	{"occupied by an active business", "modern.err.cmd.prop_occupied_biz"},
	{"occupied by another business", "modern.err.cmd.prop_occupied_biz"},
	{"620 refinance minimum", "modern.err.cmd.refi_credit_620"},
	{"12m seasoning cooldown", "modern.err.cmd.refi_seasoning_12m"},
	{"required for credit line", "modern.err.cmd.credit_line_560"},
	{"prohibits local domestic employment", "modern.err.cmd.remote_permit_no_local_job"},
	{"already active", "modern.err.cmd.franchise_already_active"},
	{"requires age 18+", "modern.err.cmd.age_18"},
	{"require age 18+", "modern.err.cmd.age_18"},
	{"requires age 16+", "modern.err.cmd.age_16"},
	{"drivers_license", "modern.err.cmd.drivers_license"},
	// V32-L10N-06..12 structured suffix rules.
	{"while retired", "modern.err.cmd.unavailable_while_retired"},
	{"requires a clean criminal record", "modern.err.cmd.requires_clean_record"},
	{"requires completed surgical residency", "modern.err.cmd.requires_surgical_residency"},
	{"is not eligible for global remote", "modern.err.cmd.not_global_remote"},
	{"is not eligible for regional remote", "modern.err.cmd.not_regional_remote"},
	{"active hobbies reached", "modern.err.cmd.max_hobbies"},
	{"active side hustles reached", "modern.err.cmd.max_side_hustles"},
	{"companion pets reached", "modern.err.cmd.max_pets"},
	{"concurrent active prototypes reached", "modern.err.cmd.max_active_prototypes"},
	{"concurrent language courses reached", "modern.err.cmd.max_lang_courses"},
	{"extracurriculars per child", "modern.err.cmd.max_extracurriculars"},
	{"local venues reached", "modern.err.cmd.max_local_venues"},
	{"tournament requires skill >= 50", "modern.err.cmd.tournament_skill_50"},
	{"cooldown active", "modern.err.cmd.action_cooldown"},
	{"m remaining)", "modern.err.cmd.action_cooldown"},
}

var wordErrorRules = []wordErrorRule{
	{"drivers_license", "modern.err.cmd.drivers_license"},
}

func resolveNeedCashErrorCode(e *Engine, lang, detail, amt string) kernel.TextRef {
	lower := strings.ToLower(strings.TrimSpace(detail))
	if strings.HasPrefix(lower, "insufficient funds for item ") {
		itemName := extractQuotedToken(detail)
		if itemName != "" && e != nil && e.Bundle != nil {
			if def, ok := e.Bundle.ItemDef(itemName); ok {
				itemName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
			}
		}
		if itemName != "" {
			return kernel.NewTextRef("modern.err.cash.item", map[string]kernel.ParamValue{
				"Item":   kernel.StrParam(itemName),
				"Amount": kernel.StrParam(amt),
			})
		}
	}
	for _, r := range needCashPrefixRules {
		if strings.HasPrefix(lower, r.prefix) {
			return kernel.NewTextRef(string(r.code), map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(amt),
			})
		}
	}
	return kernel.NewTextRef("modern.err.cash.generic", map[string]kernel.ParamValue{
		"Amount": kernel.StrParam(amt),
	})
}

func parseMinDownPaymentPct(lower string) (string, bool) {
	rest, ok := strings.CutPrefix(lower, "minimum ")
	if !ok {
		return "", false
	}
	pct, tail, ok := strings.Cut(rest, "%")
	if !ok || !strings.HasPrefix(tail, " down payment required") {
		return "", false
	}
	return strings.TrimSpace(pct), true
}

func resolveLegacyErrorRef(e *Engine, lang, msg string) (kernel.TextRef, bool) {
	lower := strings.ToLower(msg)

	if pct, ok := parseMinDownPaymentPct(lower); ok {
		if pct != "" {
			return kernel.NewTextRef("modern.err.cmd.down_payment_pct", map[string]kernel.ParamValue{
				"Pct": kernel.StrParam(pct),
			}), true
		}
		return kernel.NewTextRef("modern.err.cmd.down_payment_20", nil), true
	}

	// 1. Dynamic parameterized prefixes first.
	switch {
	case strings.HasPrefix(lower, "insufficient funds for item "):
		itemName := extractQuotedToken(msg)
		if itemName != "" && e != nil && e.Bundle != nil {
			if def, ok := e.Bundle.ItemDef(itemName); ok {
				itemName = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
			}
		}
		if itemName != "" {
			return kernel.NewTextRef("modern.err.no_cash.item_named", map[string]kernel.ParamValue{
				"Item": kernel.StrParam(itemName),
			}), true
		}
		return kernel.NewTextRef("modern.err.no_cash.item_generic", nil), true

	case strings.HasPrefix(lower, "insufficient funds for tuition"):
		if idx := strings.IndexByte(msg, '('); idx >= 0 {
			return kernel.NewTextRef("modern.err.no_cash.tuition_amt", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(msg[idx:]),
			}), true
		}
		return kernel.NewTextRef("modern.err.no_cash.tuition", nil), true

	case strings.HasPrefix(lower, "insufficient funds for business seed capital"):
		if idx := strings.IndexByte(msg, '('); idx >= 0 {
			amt := strings.TrimSuffix(strings.TrimPrefix(msg[idx:], "("), ")")
			amt = strings.TrimSpace(strings.TrimSuffix(amt, "required"))
			if amt != "" {
				return kernel.NewTextRef("modern.err.no_cash.seed_amt", map[string]kernel.ParamValue{
					"Amount": kernel.StrParam(amt),
				}), true
			}
		}
		return kernel.NewTextRef("modern.err.no_cash.seed", nil), true

	case strings.HasPrefix(lower, "seed capital must be at least "):
		amt := strings.TrimSpace(msg[len("seed capital must be at least "):])
		if amt != "" {
			return kernel.NewTextRef("modern.err.cmd.biz_min_seed", map[string]kernel.ParamValue{
				"Amount": kernel.StrParam(amt),
			}), true
		}
		return kernel.NewTextRef("modern.err.cmd.spinout_min_seed", nil), true

	case strings.HasPrefix(lower, "requires degree "):
		tier := extractQuotedToken(msg)
		if tier != "" && e != nil && e.Bundle != nil {
			return kernel.NewTextRef("modern.err.cmd.requires_degree_named", map[string]kernel.ParamValue{
				"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+tier, nil)),
			}), true
		}
		return kernel.NewTextRef("modern.err.cmd.requires_degree_generic", nil), true

	case strings.HasPrefix(lower, "requires regulated faculty "):
		facID := extractQuotedToken(msg)
		if facID != "" && e != nil && e.Bundle != nil {
			if fac, ok := e.Bundle.Faculties[facID]; ok {
				return kernel.NewTextRef("modern.err.cmd.requires_faculty_named", map[string]kernel.ParamValue{
					"Faculty": kernel.RefParam(kernel.NewTextRef(fac.NameKey, nil)),
				}), true
			}
		}
		return kernel.NewTextRef("modern.err.cmd.requires_faculty_generic", nil), true

	case strings.HasPrefix(lower, "prerequisite degree "):
		tier := extractQuotedToken(msg)
		if tier != "" && e != nil && e.Bundle != nil {
			return kernel.NewTextRef("modern.err.cmd.prereq_degree_named", map[string]kernel.ParamValue{
				"Degree": kernel.RefParam(kernel.NewTextRef("modern.degree."+tier, nil)),
			}), true
		}
		return kernel.NewTextRef("modern.err.cmd.prereq_degree_generic", nil), true

	case strings.HasPrefix(lower, "entry restricted or re-entry ban active for "):
		iso := strings.TrimSpace(msg[len("entry restricted or re-entry ban active for "):])
		return kernel.NewTextRef("modern.err.cmd.entry_restricted_country", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "requires valid visa or free-movement rights for "):
		iso := strings.TrimSpace(msg[len("requires valid visa or free-movement rights for "):])
		return kernel.NewTextRef("modern.err.cmd.visa_required_country", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "visa_banned_or_sanctioned "):
		iso := strings.TrimSpace(msg[len("visa_banned_or_sanctioned "):])
		return kernel.NewTextRef("modern.err.cmd.visa_banned_country", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "golden_visa_unavailable "):
		iso := strings.TrimSpace(msg[len("golden_visa_unavailable "):])
		return kernel.NewTextRef("modern.err.cmd.golden_visa_unavailable", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "guest_worker_visa_unavailable "):
		iso := strings.TrimSpace(msg[len("guest_worker_visa_unavailable "):])
		return kernel.NewTextRef("modern.err.cmd.guest_worker_unavailable", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "regulated casino licensing is prohibited in "):
		iso := strings.TrimSpace(msg[len("regulated casino licensing is prohibited in "):])
		return kernel.NewTextRef("modern.err.cmd.casino_prohibited_country", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true

	case strings.HasPrefix(lower, "regulated gambling is prohibited in "):
		iso := strings.TrimSpace(msg[len("regulated gambling is prohibited in "):])
		return kernel.NewTextRef("modern.err.cmd.gambling_prohibited_country", map[string]kernel.ParamValue{
			"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, iso)),
		}), true
	}

	// 2. O(1) exact lookup.
	if code, ok := exactErrorCodes[lower]; ok {
		return kernel.NewTextRef(string(code), nil), true
	}

	// 3. Structured prefix rules.
	for _, r := range prefixErrorRules {
		if strings.HasPrefix(lower, r.prefix) {
			return kernel.NewTextRef(string(r.code), nil), true
		}
	}

	// 4. Structured suffix rules.
	for _, r := range suffixErrorRules {
		if strings.HasSuffix(lower, r.suffix) {
			return kernel.NewTextRef(string(r.code), nil), true
		}
	}

	// 5. Colon-separated wrapped error clauses ("prefix: detail").
	if idx := strings.Index(lower, ": "); idx >= 0 && idx+2 < len(lower) {
		tail := strings.TrimSpace(msg[idx+2:])
		if ref, ok := resolveLegacyErrorRef(e, lang, tail); ok {
			return ref, true
		}
	}

	// 6. Token match for isolated snake_case tokens inside prose.
	for _, tok := range strings.FieldsFunc(lower, func(r rune) bool {
		return r == ' ' || r == '"' || r == '\'' || r == '(' || r == ')' || r == ',' || r == ';' || r == '.'
	}) {
		for _, r := range wordErrorRules {
			if tok == r.word {
				return kernel.NewTextRef(string(r.code), nil), true
			}
		}
	}

	return kernel.TextRef{}, false
}

// classifyLegacyErrorMeta maps legacy plain-text error messages to structured ActionBlockedError
// metadata using O(1) exact maps, prefixes, suffixes, and token checks (zero strings.Contains).
func classifyLegacyErrorMeta(raw string) *ActionBlockedError {
	msg := strings.TrimSpace(raw)
	for _, prefix := range []string{
		"sim: invalid command payload: ",
		"sim: unknown command type: ",
		"sim: unknown command: ",
		"sim: ",
	} {
		msg = strings.TrimPrefix(msg, prefix)
	}
	lower := strings.ToLower(msg)

	if meta, ok := exactErrorMeta[lower]; ok {
		cp := meta
		return &cp
	}
	for _, r := range prefixErrorMeta {
		if strings.HasPrefix(lower, r.prefix) {
			cp := r.meta
			return &cp
		}
	}
	for _, r := range suffixErrorMeta {
		if strings.HasSuffix(lower, r.suffix) {
			cp := r.meta
			return &cp
		}
	}
	for _, tok := range strings.FieldsFunc(lower, func(r rune) bool {
		return r == ' ' || r == '"' || r == '\'' || r == '(' || r == ')' || r == ',' || r == ';' || r == '.' || r == ':'
	}) {
		if meta, ok := wordErrorMeta[tok]; ok {
			cp := meta
			return &cp
		}
	}
	return &ActionBlockedError{Status: wire.ActionStatusBlocked}
}

type prefixMetaRule struct {
	prefix string
	meta   ActionBlockedError
}

type suffixMetaRule struct {
	suffix string
	meta   ActionBlockedError
}

var exactErrorMeta = map[string]ActionBlockedError{
	"sandbox mode only":                   {Status: wire.ActionStatusSandboxOnly},
	"outside parenting range":             {Status: wire.ActionStatusAgeLocked, MinAge: 18, MaxAge: 58},
	"age >= 55":                           {Status: wire.ActionStatusAgeLocked, MinAge: 55},
	"age 55+":                             {Status: wire.ActionStatusAgeLocked, MinAge: 55},
	"age 17+":                             {Status: wire.ActionStatusAgeLocked, MinAge: 17},
	"age 8+":                              {Status: wire.ActionStatusAgeLocked, MinAge: 8},
	"age 18+":                             {Status: wire.ActionStatusAgeLocked, MinAge: 18},
	"age 18":                              {Status: wire.ActionStatusAgeLocked, MinAge: 18},
	"age_18_required":                     {Status: wire.ActionStatusAgeLocked, MinAge: 18},
	"marry_requires_partner":              {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.engaged_partner"},
	"marry_requires_engagement":           {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.engagement"},
	"parent_care_requires_living_parent":  {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.living_parent"},
	"no_living_sibling":                   {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.living_sibling"},
	"hobby_not_competitive":               {Status: wire.ActionStatusBlocked, PrereqKey: "modern.prereq.competitive_hobby"},
	"hobby_club_requires_active_hobby":    {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.active_hobby"},
	"train_pet_requires_pet":              {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.owned_pet"},
	"pet_therapy_requires_skill_50":       {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.training_50"},
	"pet_show_requires_skill_40":          {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.training_40"},
	"already_in_exclusive_relationship":   {Status: wire.ActionStatusCompleted, PrereqKey: "modern.prereq.exclusive"},
	"aromantic_dating_blocked":            {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.orientation"},
	"not currently employed":              {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.job"},
	"no holdings in market":               {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.holding"},
	"no bond holding to sell":             {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.holding"},
	"no active fixed deposit":             {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.holding"},
	"no eligible granted patent":          {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.patent"},
	"bucket_list_full":                    {Status: wire.ActionStatusBlocked, PrereqKey: "modern.prereq.max_5_goals"},
	"bucket_list_min_three":               {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.min_3_goals"},
	"bucket goal already completed":       {Status: wire.ActionStatusCompleted, PrereqKey: "modern.prereq.completed"},
	"psych_med_requires_condition":        {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.mental_health_condition"},
	"civil_docket_full":                   {Status: wire.ActionStatusBlocked, PrereqKey: "modern.prereq.docket_full_2"},
	"civil_cooldown":                      {Status: wire.ActionStatusCooldown},
	"interview already in progress":       {Status: wire.ActionStatusInProgress},
	"already attending formal school":     {Status: wire.ActionStatusInProgress},
	"already married":                     {Status: wire.ActionStatusCompleted},
	"already retired":                     {Status: wire.ActionStatusCompleted},
	"already residing in city":            {Status: wire.ActionStatusCompleted},
	"already retained higher tier":        {Status: wire.ActionStatusCompleted},
	"counsel already active":              {Status: wire.ActionStatusCompleted},
	"maximum longevity protocol reached":  {Status: wire.ActionStatusCompleted},
	"already launched a spinout":          {Status: wire.ActionStatusCompleted},
	"no active spouse":                    {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.spouse"},
	"requires a living spouse":            {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.spouse"},
	"requires a living spouse or partner": {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.spouse"},
}

var prefixErrorMeta = []prefixMetaRule{
	{"insufficient funds", ActionBlockedError{Status: wire.ActionStatusNeedCash}},
	{"insufficient cash", ActionBlockedError{Status: wire.ActionStatusNeedCash}},
	{"insufficient offshore balance", ActionBlockedError{Status: wire.ActionStatusNeedCash}},
	{"already enrolled", ActionBlockedError{Status: wire.ActionStatusInProgress}},
	{"already hold ", ActionBlockedError{Status: wire.ActionStatusCompleted}},
	{"already own ", ActionBlockedError{Status: wire.ActionStatusCompleted}},
	{"retired character", ActionBlockedError{Status: wire.ActionStatusCompleted}},
	{"credit score below", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.credit"}},
	{"requires credit score", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.credit"}},
	{"requires degree", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.degree"}},
	{"prerequisite degree", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.degree"}},
	{"requires regulated faculty", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.faculty"}},
	{"requires license", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.license"}},
	{"credential eligibility", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.license"}},
	{"cannot sell ", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.holding"}},
	{"academic publishing requires", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.grad_sci"}},
	{"patent filing requires", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.pub_stem"}},
	{"civil_prereq_", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.legal_standing"}},
	{"requires age 18", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18}},
	{"available from age 18", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18}},
}

var suffixErrorMeta = []suffixMetaRule{
	{"ages 12-17", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, MaxAge: 17}},
	{"age >= 55", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 55}},
	{"age 55+", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 55}},
	{"age 17+", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 17}},
	{"age 8+", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 8}},
	{"age 18+", ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18}},
	{"dti", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.income_dti"}},
	{"dti underwriting", ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.income_dti"}},
}

var wordErrorMeta = map[string]ActionBlockedError{
	"cooldown":   {Status: wire.ActionStatusCooldown},
	"bankruptcy": {Status: wire.ActionStatusCooldown},
	"dti":        {Status: wire.ActionStatusPrereq, PrereqKey: "modern.prereq.income_dti"},
}

func isInvalidInputRawError(raw string) bool {
	low := strings.ToLower(strings.TrimSpace(raw))
	for _, pfx := range []string{"invalid ", "unknown ", "missing ", "unexpected ", "json:", "cannot unmarshal"} {
		if strings.HasPrefix(low, pfx) {
			return true
		}
	}
	for _, tok := range strings.Fields(low) {
		switch strings.Trim(tok, ".,:;\"'()") {
		case "invalid", "unknown", "missing", "required", "json", "unmarshal", "payload":
			return true
		}
	}
	return false
}

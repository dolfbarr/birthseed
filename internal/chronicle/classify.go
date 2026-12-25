package chronicle

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical Chronicle Scope values (UP-56).
const (
	ScopePersonal     = "personal"
	ScopeFamily       = "family"
	ScopeResidence    = "residence"
	ScopeExposedAsset = "exposed_asset"
	ScopeWorldMacro   = "world_macro"
)

// Canonical Chronicle Sentiment values (UP-56).
const (
	SentimentPositive = "positive"
	SentimentNegative = "negative"
	SentimentWarning  = "warning"
	SentimentNeutral  = "neutral"
)

// Canonical Chronicle Importance values (UP-56).
const (
	ImportanceMilestone = "milestone"
	ImportanceNotable   = "notable"
	ImportanceRoutine   = "routine"
)

// Canonical Chronicle Domain values normalizing all 29 raw engine & storylet categories (UP-56).
const (
	DomainLife      = "life"
	DomainCareer    = "career"
	DomainEducation = "education"
	DomainFinance   = "finance"
	DomainHealth    = "health"
	DomainFamily    = "family"
	DomainLegal     = "legal"
	DomainCivic     = "civic"
	DomainWorld     = "world"
)

// CanonicalDomains lists all 9 canonical chronicle domains in display order.
var CanonicalDomains = []string{
	DomainLife,
	DomainCareer,
	DomainEducation,
	DomainFinance,
	DomainHealth,
	DomainFamily,
	DomainLegal,
	DomainCivic,
	DomainWorld,
}

// ChronicleClassification is the single-source deterministic classification for any ChronicleEntry.
type ChronicleClassification struct {
	Scope      string
	Sentiment  string
	Importance string
	Domain     string
	WorldNews  bool
	CountryID  kernel.EntityID
}

// LegacyTone maps canonical Sentiment to legacy TUI/Book tone ("good", "bad", or "").
func (c ChronicleClassification) LegacyTone() string {
	switch c.Sentiment {
	case SentimentPositive:
		return "good"
	case SentimentNegative, SentimentWarning:
		return "bad"
	default:
		return ""
	}
}

// NormalizeChronicleDomain maps any raw engine or storylet category into one of the 9 canonical domains.
// The second return value reports whether rawCategory was a known mapped category.
func NormalizeChronicleDomain(rawCategory, key string, isWorldNews bool) (string, bool) {
	cat := strings.ToLower(strings.TrimSpace(rawCategory))
	// Key-level overrides for mis-categorized personal entries.
	if !isWorldNews {
		if key == "modern.chron.biotech_therapy" {
			return DomainHealth, true
		}
		if strings.HasPrefix(key, "modern.chron.civic_") {
			return DomainCivic, true
		}
	}
	switch cat {
	case "", "life", "event", "autopilot", "culture", "hobby":
		return DomainLife, true
	case "career", "business", "creative":
		return DomainCareer, true
	case "education", "study":
		return DomainEducation, true
	case "finance", "economy", "wealth", "housing", "item":
		return DomainFinance, true
	case "market":
		if isWorldNews {
			return DomainWorld, true
		}
		return DomainFinance, true
	case "health":
		return DomainHealth, true
	case "family", "social":
		return DomainFamily, true
	case "legal", "crime", "secrets":
		return DomainLegal, true
	case "civic", "politics", "migration":
		return DomainCivic, true
	case "world", "macro":
		return DomainWorld, true
	case "fx":
		if isWorldNews {
			return DomainWorld, true
		}
		return DomainFinance, true
	case "tech":
		if isWorldNews {
			return DomainWorld, true
		}
		return DomainCareer, true
	default:
		return DomainLife, false
	}
}

// IsCanonicalDomain reports whether domain is one of the 9 canonical chronicle domains.
func IsCanonicalDomain(domain string) bool {
	return slices.Contains(CanonicalDomains, domain)
}

// ClassifyChronicleEntry deterministically classifies any ChronicleEntry into canonical
// Scope, Sentiment, Importance, Domain, WorldNews, and extracted CountryID.
func ClassifyChronicleEntry(entry kernel.ChronicleEntry) ChronicleClassification {
	isWorld := isClassifiedWorldNews(entry)
	key := strings.TrimSpace(entry.Text.Key)
	slug := normalizeChronicleSlug(key)
	domain, _ := NormalizeChronicleDomain(entry.Category, key, isWorld)
	countryID := extractEntryCountryID(entry)

	scope := classifyScope(entry, key, slug, domain, isWorld)
	sentiment := classifySentiment(key, slug, entry.Category, isWorld)
	importance := classifyImportance(entry, key, slug, sentiment, isWorld)

	return ChronicleClassification{
		Scope:      scope,
		Sentiment:  sentiment,
		Importance: importance,
		Domain:     domain,
		WorldNews:  isWorld,
		CountryID:  countryID,
	}
}

func isClassifiedWorldNews(entry kernel.ChronicleEntry) bool {
	if kernel.IsWorldNewsEntry(entry) {
		return true
	}
	switch entry.Text.Key {
	case "modern.chron.election",
		"modern.chron.capital_controls",
		"modern.chron.policy_rate",
		"modern.chron.redenom",
		"modern.chron.tech_wave_phase",
		"modern.chron.country_promoted",
		"modern.chron.macro_shock_started",
		"modern.chron.macro_shock_ended",
		"modern.chron.sovereign_haircut",
		"modern.chron.world_disaster",
		"modern.chron.v2200_coalition_collapsed",
		"modern.chron.sanctions_imposed",
		"modern.chron.sanctions_lifted",
		"modern.chron.trade_pact_signed":
		return true
	case "modern.chron.firm_bankrupt":
		return entry.Category != "business" && entry.ActorID == 0
	default:
		return false
	}
}

func normalizeChronicleSlug(key string) string {
	slug := strings.ToLower(strings.TrimSpace(key))
	slug = strings.TrimPrefix(slug, "modern.chron.")
	slug = strings.TrimPrefix(slug, "core.chron.")
	return slug
}

func extractEntryCountryID(entry kernel.ChronicleEntry) kernel.EntityID {
	if len(entry.Text.Params) == 0 {
		return 0
	}
	for _, k := range []string{"Country", "CountryID", "From", "To"} {
		if p, ok := entry.Text.Params[k]; ok && p.Kind == kernel.ParamEntityRef && p.EntityID != 0 {
			return p.EntityID
		}
	}
	return 0
}

func classifyScope(entry kernel.ChronicleEntry, key, slug, domain string, isWorld bool) string {
	if isWorld {
		return ScopeWorldMacro
	}
	if key == "modern.chron.regional_war_shock" ||
		key == "modern.chron.disaster_moderate" ||
		key == "modern.chron.disaster_major" ||
		key == "modern.chron.disaster_tsunami" ||
		key == "modern.chron.world_inflation_hit" ||
		key == "modern.chron.world_recession_hit" ||
		key == "modern.chron.world_boom_hit" {
		return ScopeResidence
	}
	if domain == DomainFamily ||
		strings.HasPrefix(slug, "child_") ||
		strings.HasPrefix(slug, "parent_") ||
		strings.HasPrefix(slug, "relative_") ||
		strings.HasPrefix(slug, "npc_") ||
		strings.HasPrefix(slug, "pet_") ||
		strings.HasPrefix(slug, "spouse_") ||
		strings.HasPrefix(slug, "heir_") ||
		strings.HasPrefix(slug, "dynasty_") ||
		strings.Contains(slug, "married") ||
		strings.Contains(slug, "divorce") ||
		strings.Contains(slug, "wedding") ||
		strings.Contains(slug, "adoption") ||
		strings.Contains(slug, "surrogacy") {
		return ScopeFamily
	}
	_ = entry
	return ScopePersonal
}

// Explicit sentiment overrides reconciling historical sim.chronicleTone and chronicle.beatRules.
var explicitSentimentRules = map[string]string{
	// Positive milestones & outcomes
	"modern.chron.born":                        SentimentPositive,
	"modern.chron.born_evolved_world":          SentimentPositive,
	"modern.chron.born_twin":                   SentimentPositive,
	"modern.chron.born_triplet":                SentimentPositive,
	"modern.chron.started_school":              SentimentPositive,
	"modern.chron.graduated_secondary":         SentimentPositive,
	"modern.chron.degree_enrolled":             SentimentPositive,
	"modern.chron.degree_graduated":            SentimentPositive,
	"modern.chron.exam_honors":                 SentimentPositive,
	"modern.chron.uni_exam_passed":             SentimentPositive,
	"modern.chron.child_school_enrolled":       SentimentPositive,
	"modern.chron.child_uni_admitted":          SentimentPositive,
	"modern.chron.came_of_age":                 SentimentPositive,
	"modern.chron.promoted":                    SentimentPositive,
	"modern.chron.rung_promoted":               SentimentPositive,
	"modern.chron.hired":                       SentimentPositive,
	"modern.chron.business_started":            SentimentPositive,
	"modern.chron.business_exit":               SentimentPositive,
	"modern.chron.married":                     SentimentPositive,
	"modern.chron.child_born":                  SentimentPositive,
	"modern.chron.child_born_solo":             SentimentPositive,
	"modern.chron.child_born_marital":          SentimentPositive,
	"modern.chron.child_born_v122":             SentimentPositive,
	"modern.chron.world_boom_hit":              SentimentPositive,
	"modern.chron.world_tech_tailwind":         SentimentPositive,
	"modern.chron.trial_acquitted":             SentimentPositive,
	"modern.chron.trial_acquitted_case":        SentimentPositive,
	"modern.chron.rico_acquitted":              SentimentPositive,
	"modern.chron.released_prison":             SentimentPositive,
	"modern.chron.parole_granted":              SentimentPositive,
	"modern.chron.parole_completed":            SentimentPositive,
	"modern.chron.expunged":                    SentimentPositive,
	"modern.chron.lobby_success":               SentimentPositive,
	"modern.chron.biotech_therapy":             SentimentPositive,
	"modern.chron.opportunity":                 SentimentPositive,
	"modern.chron.milestone_peers":             SentimentPositive,
	"modern.chron.milestone_birthday":          SentimentPositive,
	"modern.chron.new_friend":                  SentimentPositive,
	"modern.chron.interview_passed":            SentimentPositive,
	"modern.chron.offer_negotiated_win":        SentimentPositive,
	"modern.chron.license_passed":              SentimentPositive,
	"modern.chron.license_recertified":         SentimentPositive,
	"modern.chron.layoff_transfer_saved":       SentimentPositive,
	"modern.chron.layoff_transfer_extra":       SentimentPositive,
	"modern.chron.paper_published":             SentimentPositive,
	"modern.chron.patent_granted":              SentimentPositive,
	"modern.chron.spinout_launched":            SentimentPositive,
	"modern.chron.foreign_subsidiary_opened":   SentimentPositive,
	"modern.chron.scholarship_awarded":         SentimentPositive,
	"modern.chron.scholarship_stipend":         SentimentPositive,
	"modern.chron.enrolled_university":         SentimentPositive,
	"modern.chron.enrolled_university_basic":   SentimentPositive,
	"modern.chron.screening_clear":             SentimentPositive,
	"modern.chron.therapy_remission":           SentimentPositive,
	"modern.chron.vacation":                    SentimentPositive,
	"modern.chron.vacation_dest":               SentimentPositive,
	"modern.chron.sabbatical_ended":            SentimentPositive,
	"modern.chron.medical_leave_ended":         SentimentPositive,
	"modern.chron.acute_recovered":             SentimentPositive,
	"modern.chron.injury_recovered":            SentimentPositive,
	"modern.chron.burnout_recovered":           SentimentPositive,
	"modern.chron.pet_adopted":                 SentimentPositive,
	"modern.chron.pet_trained":                 SentimentPositive,
	"modern.chron.pet_therapy_certified":       SentimentPositive,
	"modern.chron.pet_show_win":                SentimentPositive,
	"modern.chron.pet_inherited":               SentimentPositive,
	"modern.chron.habit_craving_resisted":      SentimentPositive,
	"modern.chron.habit_rehab_done":            SentimentPositive,
	"modern.chron.youth_peer_distanced":        SentimentPositive,
	"modern.chron.youth_night_school":          SentimentPositive,
	"modern.chron.hobby_started":               SentimentPositive,
	"modern.chron.hobby_upgraded":              SentimentPositive,
	"modern.chron.hobby_club_attended":         SentimentPositive,
	"modern.chron.hobby_publish_acclaimed":     SentimentPositive,
	"modern.chron.hobby_publish_hit":           SentimentPositive,
	"modern.chron.hobby_publish_bestseller":    SentimentPositive,
	"modern.chron.hobby_comp_win":              SentimentPositive,
	"modern.chron.bucket_goal_completed":       SentimentPositive,
	"modern.chron.bucket_list_all_completed":   SentimentPositive,
	"modern.chron.civil_lawsuit_won":           SentimentPositive,
	"modern.chron.mh_condition_remitted":       SentimentPositive,
	"modern.chron.psych_med_started":           SentimentPositive,
	"modern.chron.civil_union_registered":      SentimentPositive,
	"modern.chron.church_tax_opt_out":          SentimentPositive,
	"modern.chron.exited_emergency_housing":    SentimentPositive,
	"modern.chron.day_labor_paid":              SentimentPositive,
	"modern.chron.emergency_outreach_rescue":   SentimentPositive,
	"modern.chron.state_pension_started":       SentimentPositive,
	"modern.chron.adoption_completed":          SentimentPositive,
	"modern.chron.surrogacy_completed":         SentimentPositive,
	"modern.chron.naturalized":                 SentimentPositive,
	"modern.chron.pr_granted":                  SentimentPositive,
	"modern.chron.asylum_granted":              SentimentPositive,
	"modern.chron.relocated":                   SentimentPositive,
	"modern.chron.franchise_network_launched":  SentimentPositive,
	"modern.chron.side_hustle_incorporated":    SentimentPositive,
	"modern.chron.cofounder_recruited":         SentimentPositive,
	"modern.chron.funding_round_closed":        SentimentPositive,
	"modern.chron.firm_acquired":               SentimentPositive,
	"modern.chron.strategic_buyout_accepted":   SentimentPositive,
	"modern.chron.company_ipo":                 SentimentPositive,
	"modern.chron.disaster_insurance_payout":   SentimentPositive,
	"modern.chron.climate_tps_granted":         SentimentPositive,
	"modern.chron.npc_married":                 SentimentPositive,
	"modern.chron.npc_child_born":              SentimentPositive,
	"modern.chron.heirloom_designated":         SentimentPositive,
	"modern.chron.dynasty_succeeded":           SentimentPositive,
	"modern.chron.civic_elected":               SentimentPositive,
	"modern.chron.civic_appointed":             SentimentPositive,
	"modern.chron.civic_policy_enacted":        SentimentPositive,
	"modern.chron.civic_term_limited":          SentimentPositive,
	"modern.chron.civic_scandal_survived":      SentimentPositive,
	"modern.chron.retired":                     SentimentPositive,
	"modern.chron.conscription_completed":      SentimentPositive,
	"modern.chron.cola_raise_won":              SentimentPositive,
	"modern.chron.mortgage":                    SentimentPositive,
	"modern.chron.property_sold":               SentimentPositive,
	"modern.chron.property_renovated":          SentimentPositive,
	"modern.chron.golden_visa_property":        SentimentPositive,
	"modern.chron.property_rezoned":            SentimentPositive,
	"modern.chron.loan_paid_off":               SentimentPositive,
	"modern.chron.debt_paid_off":               SentimentPositive,
	"modern.chron.bond_matured":                SentimentPositive,
	"modern.chron.cd_matured":                  SentimentPositive,
	"modern.chron.charity_donated":             SentimentPositive,
	"modern.chron.philanthropist_earned":       SentimentPositive,
	"modern.chron.foundation_established":      SentimentPositive,
	"modern.chron.foundation_endowed":          SentimentPositive,
	"modern.chron.child_trust_created":         SentimentPositive,
	"modern.chron.charity_legacy_bequest":      SentimentPositive,
	"modern.chron.angel_exit_win":              SentimentPositive,
	"modern.chron.lp_matured":                  SentimentPositive,
	"modern.chron.sbloc_repaid":                SentimentPositive,
	"modern.chron.business_handover_completed": SentimentPositive,
	"modern.chron.romance_engaged":             SentimentPositive,
	"modern.chron.transition_updated":          SentimentPositive,
	"modern.chron.welfare_ended":               SentimentPositive,
	"modern.chron.wedding_ceremony":            SentimentPositive,
	"modern.chron.honeymoon":                   SentimentPositive,
	"modern.chron.gap_year_started":            SentimentPositive,
	"modern.chron.child_focus_changed":         SentimentPositive,
	"modern.chron.child_extra_enrolled":        SentimentPositive,
	"modern.chron.child_mentored":              SentimentPositive,
	"modern.chron.child_trait_revealed":        SentimentPositive,
	"modern.chron.child_crossroads_chosen":     SentimentPositive,
	"modern.chron.child_uni_cofunded":          SentimentPositive,
	"modern.chron.elder_reciprocal_care":       SentimentPositive,
	"modern.chron.sanctions_lifted":            SentimentPositive,
	"modern.chron.trade_pact_signed":           SentimentPositive,
	"modern.chron.macro_shock_ended":           SentimentPositive,
	"modern.chron.country_promoted":            SentimentPositive,

	// Warnings (reconciled stress/distress/caution states)
	"modern.chron.welfare_enrolled":          SentimentWarning,
	"modern.chron.autopilot_paused":          SentimentWarning,
	"modern.chron.tax_audit":                 SentimentWarning,
	"modern.chron.exam_struggled":            SentimentWarning,
	"modern.chron.therapy_paused_funds":      SentimentWarning,
	"modern.chron.hobby_robotics_paused":     SentimentWarning,
	"modern.chron.psych_med_paused":          SentimentWarning,
	"modern.chron.parent_care_shortfall":     SentimentWarning,
	"modern.chron.biz_debt_distress":         SentimentWarning,
	"modern.chron.sbloc_margin_call":         SentimentWarning,
	"modern.chron.lp_call_shortfall":         SentimentWarning,
	"modern.chron.world_tech_disrupt":        SentimentWarning,
	"modern.chron.policy_rate":               SentimentWarning,
	"modern.chron.capital_controls":          SentimentWarning,
	"modern.chron.sanctions_imposed":         SentimentWarning,
	"modern.chron.v2200_coalition_collapsed": SentimentWarning,
	"modern.chron.macro_shock_started":       SentimentWarning,
	"modern.chron.sovereign_haircut":         SentimentWarning,
	"modern.chron.redenom":                   SentimentWarning,
	"modern.chron.exit_tax":                  SentimentWarning,
	"modern.chron.child_trust_clawback":      SentimentWarning,
	"modern.chron.habit_overdose_survived":   SentimentWarning,

	// Negative / crisis outcomes
	"modern.chron.burnout":                    SentimentNegative,
	"modern.chron.bankruptcy":                 SentimentNegative,
	"modern.chron.bankruptcy_filed":           SentimentNegative,
	"modern.chron.entered_emergency_housing":  SentimentNegative,
	"modern.chron.nw_crash_shock":             SentimentNegative,
	"modern.chron.job_lost":                   SentimentNegative,
	"modern.chron.laid_off":                   SentimentNegative,
	"modern.chron.job_rejected":               SentimentNegative,
	"modern.chron.business_failed":            SentimentNegative,
	"modern.chron.firm_bankrupt":              SentimentNegative,
	"modern.chron.school_missed_primary":      SentimentNegative,
	"modern.chron.school_missed_secondary":    SentimentNegative,
	"modern.chron.child_school_missed":        SentimentNegative,
	"modern.chron.degree_rejected":            SentimentNegative,
	"modern.chron.rival_reaction":             SentimentNegative,
	"modern.chron.divorced":                   SentimentNegative,
	"modern.chron.divorced_settlement":        SentimentNegative,
	"modern.chron.divorce_property_split":     SentimentNegative,
	"modern.chron.death":                      SentimentNegative,
	"modern.chron.relative_died":              SentimentNegative,
	"modern.chron.funeral_rites":              SentimentNegative,
	"modern.chron.incarcerated":               SentimentNegative,
	"modern.chron.crime_arrested":             SentimentNegative,
	"modern.chron.contract_default":           SentimentNegative,
	"modern.chron.plea_accepted":              SentimentNegative,
	"modern.chron.trial_convicted_case":       SentimentNegative,
	"modern.chron.rico_convicted":             SentimentNegative,
	"modern.chron.civic_scandal_impeached":    SentimentNegative,
	"modern.chron.civic_scandal_resigned":     SentimentNegative,
	"modern.chron.civic_election_lost":        SentimentNegative,
	"modern.chron.visa_deported":              SentimentNegative,
	"modern.chron.witsec_protocol_breach":     SentimentNegative,
	"modern.chron.lobby_failed":               SentimentNegative,
	"modern.chron.world_inflation_hit":        SentimentNegative,
	"modern.chron.world_recession_hit":        SentimentNegative,
	"modern.chron.interview_failed":           SentimentNegative,
	"modern.chron.offer_rescinded":            SentimentNegative,
	"modern.chron.license_failed":             SentimentNegative,
	"modern.chron.layoff_severance":           SentimentNegative,
	"modern.chron.layoff_lump_sum":            SentimentNegative,
	"modern.chron.layoff_recovery":            SentimentNegative,
	"modern.chron.paper_rejected":             SentimentNegative,
	"modern.chron.patent_rejected":            SentimentNegative,
	"modern.chron.acute_onset":                SentimentNegative,
	"modern.chron.injury_onset":               SentimentNegative,
	"modern.chron.chronic_onset":              SentimentNegative,
	"modern.chron.chronic_uncontrolled":       SentimentNegative,
	"modern.chron.mh_condition_onset":         SentimentNegative,
	"modern.chron.pet_died":                   SentimentNegative,
	"modern.chron.pet_rehomed":                SentimentNegative,
	"modern.chron.habit_started":              SentimentNegative,
	"modern.chron.habit_escalated":            SentimentNegative,
	"modern.chron.habit_relapsed":             SentimentNegative,
	"modern.chron.habit_auto_lapse":           SentimentNegative,
	"modern.chron.youth_bad_peer":             SentimentNegative,
	"modern.chron.youth_expelled":             SentimentNegative,
	"modern.chron.pro_athlete_aging_cut":      SentimentNegative,
	"modern.chron.esports_aging_cut":          SentimentNegative,
	"modern.chron.practice_malpractice_claim": SentimentNegative,
	"modern.chron.cofounder_dispute_departed": SentimentNegative,
	"modern.chron.disaster_moderate":          SentimentNegative,
	"modern.chron.disaster_major":             SentimentNegative,
	"modern.chron.disaster_tsunami":           SentimentNegative,
	"modern.chron.world_disaster":             SentimentNegative,
	"modern.chron.regional_war_shock":         SentimentNegative,
	"modern.chron.civil_lawsuit_lost":         SentimentNegative,
	"modern.chron.property_eviction":          SentimentNegative,
	"modern.chron.angel_writeoff":             SentimentNegative,

	// Explicit neutral entries
	"modern.chron.election":          SentimentNeutral,
	"modern.chron.tech_wave_phase":   SentimentNeutral,
	"modern.chron.started_secondary": SentimentNeutral,
}

func classifySentiment(key, slug, rawCategory string, _ bool) string {
	if s, ok := explicitSentimentRules[key]; ok {
		return s
	}
	// Deterministic slug heuristics covering all remaining pack keys.
	switch {
	case containsAny(slug,
		"died", "death", "bankrupt", "convicted", "arrested", "incarcerat", "deport",
		"evict", "impeach", "ousted", "expelled", "foreclos", "default", "malpractice",
		"overdose", "relaps", "burnout", "crash", "disaster", "tsunami", "war_shock",
		"scandal_resigned", "stung", "failed", "rejected", "denied", "rescinded",
		"lost", "writeoff", "botched", "breach", "exposed_split", "amputat", "chronic_onset",
		"acute_onset", "injury_onset", "suspended", "revoked", "seized", "frozen", "robbed",
		"scammed", "extorted", "estranged", "breakup", "divorc", "miscarriage", "layoff", "fired"):
		return SentimentNegative
	case containsAny(slug,
		"warning", "shortfall", "distress", "paused", "audit", "struggled", "margin_call",
		"penalty", "fine", "arrears", "overdue", "delinquent", "sanction", "tariff",
		"haircut", "dispute", "conflict", "collapsed", "shock", "clawback", "lapse",
		"caution", "risk", "heat", "investigat", "subpoena", "indict", "probation", "detain"):
		return SentimentWarning
	case containsAny(slug,
		"won", "win", "passed", "graduat", "admitted", "promoted", "elected", "appointed",
		"granted", "acquired", "married", "engaged", "born", "recovered", "remitted",
		"remission", "cleared", "clear", "awarded", "honors", "bestseller", "acclaimed",
		"hit", "ipo", "paid_off", "matured", "repaid", "rescued", "released", "acquitted",
		"expunged", "naturalized", "completed", "achieved", "milestone", "succeeded",
		"established", "endowed", "upgraded", "certified", "published", "patent", "lifted",
		"signed", "saved", "reconciled", "healed", "breakthrough", "scholarship", "medal"):
		return SentimentPositive
	case rawCategory == "health" && containsAny(slug, "onset", "ill", "sick", "diagnos", "hospital", "emergenc", "disorder", "addict"):
		return SentimentNegative
	default:
		return SentimentNeutral
	}
}

func classifyImportance(entry kernel.ChronicleEntry, key, slug, sentiment string, isWorld bool) string {
	if rule, ok := beatRules[key]; ok {
		switch rule.tier {
		case Tier3TurningPoint:
			return ImportanceMilestone
		case Tier2Milestone:
			return ImportanceNotable
		case Tier1Routine, Tier0Noise:
			return ImportanceRoutine
		}
	}
	if isWorld {
		switch key {
		case "modern.chron.world_disaster", "modern.chron.macro_shock_started",
			"modern.chron.sovereign_haircut", "modern.chron.redenom",
			"modern.chron.v2200_coalition_collapsed", "modern.chron.sanctions_imposed":
			return ImportanceNotable
		default:
			return ImportanceRoutine
		}
	}
	if entry.Category == "autopilot" {
		return ImportanceRoutine
	}
	if containsAny(slug,
		"born", "death", "died", "married", "divorc", "graduat", "came_of_age", "retired",
		"company_ipo", "firm_acquired", "business_started", "business_exit", "business_failed",
		"bankrupt", "incarcerat", "released_prison", "civic_elected", "impeached", "naturalized",
		"asylum_granted", "deport", "relocated", "dynasty_succeeded", "passed_to_heir",
		"bucket_list_all_completed", "foundation_established", "philanthropist_earned",
		"regional_war_shock", "disaster_major", "disaster_tsunami", "adoption_completed",
		"surrogacy_completed", "child_born", "wedding_ceremony") {
		return ImportanceMilestone
	}
	if containsAny(slug,
		"toggled", "updated", "set", "changed", "paused", "resumed", "repaired", "repair",
		"contrib", "yield", "cola_adjustment", "msg", "pinned", "passed", "opened", "drawn",
		"repaid", "trade", "bought", "sold", "paid", "attended", "trained", "mentored",
		"routine", "checkup", "withdrawn", "cancelled", "skipped") && sentiment == SentimentNeutral {
		return ImportanceRoutine
	}
	if sentiment == SentimentNegative || sentiment == SentimentPositive || sentiment == SentimentWarning {
		return ImportanceNotable
	}
	return ImportanceRoutine
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

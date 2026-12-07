package chronicle

import (
	"strings"

	"worldline/internal/kernel"
)

type beatRule struct {
	tier     BeatTier
	slug     string
	aggGroup string
	arch     ChapterArchetype
	tone     string
}

var beatRules = map[string]beatRule{
	// Tier 0: ambient maintenance / financial micro-ticks excluded from personal literary prose.
	"modern.chron.day_labor_paid":        {tier: Tier0Noise},
	"modern.chron.property_repair":       {tier: Tier0Noise},
	"modern.chron.hobby_robotics_paused": {tier: Tier0Noise},
	"modern.chron.cola_adjustment":       {tier: Tier0Noise},
	"modern.chron.retirement_contrib":    {tier: Tier0Noise},

	// Tier 3: pivotal life turning points capable of anchoring chapters.
	"modern.chron.born":               {tier: Tier3TurningPoint, slug: "born", arch: ArchChildhood, tone: "good"},
	"modern.chron.came_of_age":        {tier: Tier3TurningPoint, slug: "came_of_age", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.degree_graduated":   {tier: Tier3TurningPoint, slug: "degree_graduated", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.relocated":          {tier: Tier3TurningPoint, slug: "relocated", arch: ArchMigration, tone: "good"},
	"modern.chron.married":            {tier: Tier3TurningPoint, slug: "married", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.divorced":           {tier: Tier3TurningPoint, slug: "divorced", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.child_born":         {tier: Tier3TurningPoint, slug: "child_born", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_born_solo":    {tier: Tier3TurningPoint, slug: "child_born_solo", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.child_born_marital": {tier: Tier3TurningPoint, slug: "child_born_marital", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.business_started":   {tier: Tier3TurningPoint, slug: "business_started", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.business_exit":      {tier: Tier3TurningPoint, slug: "business_exit", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.business_failed":    {tier: Tier3TurningPoint, slug: "business_failed", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.bankruptcy_filed":   {tier: Tier3TurningPoint, slug: "bankruptcy_filed", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.incarcerated":       {tier: Tier3TurningPoint, slug: "incarcerated", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.released_prison":    {tier: Tier3TurningPoint, slug: "released_prison", arch: ArchCrisisTrial, tone: "good"},
	"modern.chron.civic_elected":      {tier: Tier3TurningPoint, slug: "civic_elected", arch: ArchCivicPower, tone: "good"},
	"modern.chron.civic_appointed":    {tier: Tier3TurningPoint, slug: "civic_appointed", arch: ArchCivicPower, tone: "good"},
	"modern.chron.relative_died":      {tier: Tier3TurningPoint, slug: "relative_died", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.retired":            {tier: Tier3TurningPoint, slug: "retired", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.death":              {tier: Tier3TurningPoint, slug: "death", arch: ArchEpilogue, tone: "bad"},

	// Tier 2: significant personal milestones.
	"modern.chron.started_school":              {tier: Tier2Milestone, slug: "started_school", arch: ArchChildhood, tone: "good"},
	"modern.chron.started_secondary":           {tier: Tier2Milestone, slug: "started_secondary", arch: ArchYouthEducation},
	"modern.chron.graduated_secondary":         {tier: Tier2Milestone, slug: "graduated_secondary", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.hired":                       {tier: Tier2Milestone, slug: "hired", arch: ArchEarlyCareer, tone: "good"},
	"modern.chron.promoted":                    {tier: Tier2Milestone, slug: "promoted", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.layoff_severance":            {tier: Tier2Milestone, slug: "layoff_severance", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.layoff_lump_sum":             {tier: Tier2Milestone, slug: "layoff_lump_sum", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.layoff_recovery":             {tier: Tier2Milestone, slug: "layoff_recovery", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.mortgage":                    {tier: Tier2Milestone, slug: "mortgage", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.loan_paid_off":               {tier: Tier2Milestone, slug: "loan_paid_off", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.business_handover_completed": {tier: Tier2Milestone, slug: "business_handover_completed", arch: ArchVentureWealth, tone: "good"},
	"modern.chron.adoption_completed":          {tier: Tier2Milestone, slug: "adoption_completed", arch: ArchLoveFamily, tone: "good"},
	"modern.chron.syndicate_joined":            {tier: Tier2Milestone, slug: "syndicate_joined", arch: ArchCrisisTrial},
	"modern.chron.syndicate_crew_founded":      {tier: Tier2Milestone, slug: "syndicate_crew_founded", arch: ArchCrisisTrial},

	// Tier 1: routine beats collapsible into literary streak aggregators when clustered.
	"modern.chron.uni_exam_passed":         {tier: Tier1Routine, slug: "uni_exam_passed", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.exam_passed":             {tier: Tier1Routine, slug: "exam_passed", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.exam_honors":             {tier: Tier1Routine, slug: "exam_honors", aggGroup: "study", arch: ArchYouthEducation, tone: "good"},
	"modern.chron.night_school_enrolled":   {tier: Tier1Routine, slug: "night_school_enrolled", aggGroup: "study", arch: ArchYouthEducation},
	"modern.chron.business_levers":         {tier: Tier1Routine, slug: "business_levers", aggGroup: "career", arch: ArchVentureWealth},
	"modern.chron.business_trip_completed": {tier: Tier1Routine, slug: "business_trip_completed", aggGroup: "career", arch: ArchCareerAscent},
	"modern.chron.license_passed":          {tier: Tier1Routine, slug: "license_passed", aggGroup: "career", arch: ArchEarlyCareer, tone: "good"},
	"modern.chron.paper_published":         {tier: Tier1Routine, slug: "paper_published", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.patent_granted":          {tier: Tier1Routine, slug: "patent_granted", aggGroup: "career", arch: ArchCareerAscent, tone: "good"},
	"modern.chron.loan_refinanced":         {tier: Tier1Routine, slug: "loan_refinanced", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.credit_line_drawn":       {tier: Tier1Routine, slug: "credit_line_drawn", aggGroup: "finance", arch: ArchVentureWealth},
	"modern.chron.retirement_withdraw":     {tier: Tier1Routine, slug: "retirement_withdraw", aggGroup: "finance", arch: ArchAutumnWisdom},
	"modern.chron.welfare_enrolled":        {tier: Tier1Routine, slug: "welfare_enrolled", aggGroup: "finance", arch: ArchCrisisTrial, tone: "bad"},
	"modern.chron.welfare_ended":           {tier: Tier1Routine, slug: "welfare_ended", aggGroup: "finance", arch: ArchAutumnWisdom, tone: "good"},
	"modern.chron.ttc_started":             {tier: Tier1Routine, slug: "ttc_started", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.ttc_paused":              {tier: Tier1Routine, slug: "ttc_paused", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.prenatal_prep":           {tier: Tier1Routine, slug: "prenatal_prep", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.adoption_prep":           {tier: Tier1Routine, slug: "adoption_prep", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.parental_leave_started":  {tier: Tier1Routine, slug: "parental_leave_started", aggGroup: "social", arch: ArchLoveFamily},
	"modern.chron.parental_leave_ended":    {tier: Tier1Routine, slug: "parental_leave_ended", aggGroup: "social", arch: ArchLoveFamily},
}

type classifiedBeat struct {
	entry    kernel.ChronicleEntry
	tier     BeatTier
	slug     string
	aggGroup string
	arch     ChapterArchetype
	tone     string
	age      int
}

// ClassifyBeatTier returns narrative tier, normalized slug, and aggregator group for a chronicle entry.
func ClassifyBeatTier(entry kernel.ChronicleEntry) (BeatTier, string, string) {
	b := classifyBeat(entry, 0)
	return b.tier, b.slug, b.aggGroup
}

func classifyBeat(entry kernel.ChronicleEntry, age int) classifiedBeat {
	if entry.Text.Key == "" || entry.Category == "autopilot" || kernel.IsWorldNewsChronicle(entry.Category) {
		return classifiedBeat{entry: entry, tier: Tier0Noise, age: age}
	}
	if rule, ok := beatRules[entry.Text.Key]; ok {
		return classifiedBeat{
			entry:    entry,
			tier:     rule.tier,
			slug:     rule.slug,
			aggGroup: rule.aggGroup,
			arch:     rule.arch,
			tone:     rule.tone,
			age:      age,
		}
	}
	slug := strings.TrimPrefix(entry.Text.Key, "modern.chron.")
	arch := inferArchetypeByCategory(entry.Category, age)
	tone := inferToneByCategoryAndSlug(entry.Category, slug)
	return classifiedBeat{
		entry: entry,
		tier:  Tier2Milestone,
		slug:  slug,
		arch:  arch,
		tone:  tone,
		age:   age,
	}
}

func inferArchetypeByCategory(cat string, age int) ChapterArchetype {
	switch cat {
	case "career":
		return ArchCareerAscent
	case "business":
		return ArchVentureWealth
	case "social":
		return ArchLoveFamily
	case "legal":
		return ArchCrisisTrial
	case "politics":
		return ArchCivicPower
	default:
		if age < 15 {
			return ArchChildhood
		}
		if age <= 22 {
			return ArchYouthEducation
		}
		if age >= 60 {
			return ArchAutumnWisdom
		}
		return ArchEarlyCareer
	}
}

func inferToneByCategoryAndSlug(cat, slug string) string {
	switch {
	case strings.Contains(slug, "arrest"), strings.Contains(slug, "failed"),
		strings.Contains(slug, "botched"), strings.Contains(slug, "impeached"),
		strings.Contains(slug, "convicted"), strings.Contains(slug, "evicted"):
		return "bad"
	case strings.Contains(slug, "won"), strings.Contains(slug, "passed"),
		strings.Contains(slug, "granted"), strings.Contains(slug, "promoted"),
		strings.Contains(slug, "acquired"):
		return "good"
	case cat == "health":
		return "bad"
	default:
		return ""
	}
}

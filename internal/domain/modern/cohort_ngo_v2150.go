package modern

import (
	"fmt"
	"slices"

	"birthseed/internal/kernel"
)

// CohortPeerSummary represents one of 3 deterministic offline same-tick contemporaries across
// Low / Middle / High income countries, checking in at Ages 18, 35, 60, and End-of-Life (v2.15.0 E5).
type CohortPeerSummary struct {
	ID           string `json:"id"`
	IncomeTier   string `json:"income_tier"` // "low_income" | "middle_income" | "high_income"
	Name         string `json:"name"`
	NameKey      string `json:"name_key,omitempty"`
	CountryISO3  string `json:"country_iso3"`
	CountryKey   string `json:"country_key,omitempty"`
	CountryName  string `json:"country_name,omitempty"`
	AgeYears     int    `json:"age_years"`
	MilestoneKey string `json:"milestone_key"` // locale key describing their life stage snapshot
	SummaryText  string `json:"summary_text,omitempty"`
}

// HumanitarianNGO represents one static offline verified international humanitarian/SDG organization
// contextually matched to challenges faced during the run ("The World This Life Met", zero outbound tracking).
type HumanitarianNGO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	NameKey    string `json:"name_key,omitempty"`
	FocusKey   string `json:"focus_key"`
	FocusText  string `json:"focus_text,omitempty"`
	MatchedFor string `json:"matched_for"` // "statelessness" | "unregistered_birth" | "health_crisis" | "wash_poverty" | "war_disaster" | "general_sdg"
	DomainHint string `json:"domain_hint"` // plain informational reference, never fetched
}

type peerTemplate struct {
	tier       string
	iso3       string
	countryKey string
	namesEN    []string
	nameKeyPfx string
	age18Key   string
	age35Key   string
	age60Key   string
	eolKey     string
}

var cohortPeerTemplates = [3]peerTemplate{
	{
		tier:       "low_income",
		iso3:       "ETH",
		countryKey: "modern.cohort_peer.country.eth",
		namesEN:    []string{"Abebe Tadesse", "Hanna Bekele", "Dawit Tesfaye", "Selamawit Kebede"},
		nameKeyPfx: "modern.cohort_peer.low.name.",
		age18Key:   "modern.cohort_peer.low.age18",
		age35Key:   "modern.cohort_peer.low.age35",
		age60Key:   "modern.cohort_peer.low.age60",
		eolKey:     "modern.cohort_peer.low.eol",
	},
	{
		tier:       "middle_income",
		iso3:       "BRA",
		countryKey: "modern.cohort_peer.country.bra",
		namesEN:    []string{"Lucas Ferreira", "Camila Oliveira", "Mateus Santos", "Beatriz Costa"},
		nameKeyPfx: "modern.cohort_peer.mid.name.",
		age18Key:   "modern.cohort_peer.mid.age18",
		age35Key:   "modern.cohort_peer.mid.age35",
		age60Key:   "modern.cohort_peer.mid.age60",
		eolKey:     "modern.cohort_peer.mid.eol",
	},
	{
		tier:       "high_income",
		iso3:       "NOR",
		countryKey: "modern.cohort_peer.country.nor",
		namesEN:    []string{"Henrik Solberg", "Ingrid Lindholm", "Oskar Nystrom", "Astrid Berg"},
		nameKeyPfx: "modern.cohort_peer.high.name.",
		age18Key:   "modern.cohort_peer.high.age18",
		age35Key:   "modern.cohort_peer.high.age35",
		age60Key:   "modern.cohort_peer.high.age60",
		eolKey:     "modern.cohort_peer.high.eol",
	},
}

// GenerateCohortPeers deterministically derives 3 offline contemporaries (Low / Middle / High income)
// anchored to the world seed and current protagonist age.
func GenerateCohortPeers(worldSeed uint64, actorID kernel.EntityID, ageYears int, _ string) []CohortPeerSummary {
	out := make([]CohortPeerSummary, 0, 3)
	for i, tpl := range cohortPeerTemplates {
		rng := kernel.SplitRNG(worldSeed, fmt.Sprintf("cohort_peer_%d", i), actorID, 0)
		idx := rng.IntN(len(tpl.namesEN))
		name := tpl.namesEN[idx]
		mKey := tpl.eolKey
		switch {
		case ageYears < 25:
			mKey = tpl.age18Key
		case ageYears < 50:
			mKey = tpl.age35Key
		case ageYears < 72:
			mKey = tpl.age60Key
		}
		out = append(out, CohortPeerSummary{
			ID:           fmt.Sprintf("peer_%s_%d", tpl.tier, i+1),
			IncomeTier:   tpl.tier,
			Name:         name,
			NameKey:      fmt.Sprintf("%s%d", tpl.nameKeyPfx, idx),
			CountryISO3:  tpl.iso3,
			CountryKey:   tpl.countryKey,
			AgeYears:     ageYears,
			MilestoneKey: mKey,
		})
	}
	return out
}

// NGOMatchContext captures life challenges experienced during a run for strictly offline NGO matching.
type NGOMatchContext struct {
	HadStatelessness     bool
	HadUnregisteredBirth bool
	HadSevereHealth      bool
	HadWASHOrPoverty     bool
	HadWarOrDisaster     bool
}

var offlineNGODirectory = []HumanitarianNGO{
	{ID: "unhcr", Name: "UNHCR", NameKey: "modern.ngo.unhcr.name", FocusKey: "modern.ngo.unhcr.focus", MatchedFor: "statelessness", DomainHint: "unhcr.org"},
	{ID: "unicef", Name: "UNICEF", NameKey: "modern.ngo.unicef.name", FocusKey: "modern.ngo.unicef.focus", MatchedFor: "unregistered_birth", DomainHint: "unicef.org"},
	{ID: "msf", Name: "Médecins Sans Frontières (MSF)", NameKey: "modern.ngo.msf.name", FocusKey: "modern.ngo.msf.focus", MatchedFor: "health_crisis", DomainHint: "msf.org"},
	{ID: "wateraid", Name: "WaterAid", NameKey: "modern.ngo.wateraid.name", FocusKey: "modern.ngo.wateraid.focus", MatchedFor: "wash_poverty", DomainHint: "wateraid.org"},
	{ID: "irc", Name: "International Rescue Committee (IRC)", NameKey: "modern.ngo.irc.name", FocusKey: "modern.ngo.irc.focus", MatchedFor: "war_disaster", DomainHint: "rescue.org"},
	{ID: "givedirectly", Name: "GiveDirectly", NameKey: "modern.ngo.givedirectly.name", FocusKey: "modern.ngo.givedirectly.focus", MatchedFor: "wash_poverty", DomainHint: "givedirectly.org"},
}

// MatchHumanitarianNGOs returns 2..4 verified international humanitarian organizations contextually matched
// to the challenges encountered during the life (100% offline, zero tracking).
func MatchHumanitarianNGOs(ctx NGOMatchContext) []HumanitarianNGO {
	var matched []HumanitarianNGO
	addByID := func(id string) {
		for _, n := range offlineNGODirectory {
			if n.ID == id {
				for _, ex := range matched {
					if ex.ID == id {
						return
					}
				}
				matched = append(matched, n)
				return
			}
		}
	}
	if ctx.HadStatelessness {
		addByID("unhcr")
	}
	if ctx.HadUnregisteredBirth {
		addByID("unicef")
	}
	if ctx.HadWarOrDisaster {
		addByID("irc")
	}
	if ctx.HadSevereHealth {
		addByID("msf")
	}
	if ctx.HadWASHOrPoverty {
		addByID("wateraid")
		addByID("givedirectly")
	}
	// Always provide at least 2 baseline SDG references on End-of-Life Reflection.
	if len(matched) < 2 {
		addByID("unicef")
		addByID("givedirectly")
	}
	if len(matched) > 4 {
		matched = matched[:4]
	}
	return slices.Clone(matched)
}

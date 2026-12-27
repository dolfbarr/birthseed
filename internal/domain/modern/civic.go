package modern

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Constitutional country civic regime archetypes (Wikidata Constitutional Open Data CC0 / CIA World Factbook PD / World Bank WGI CC BY 4.0).
const (
	CivicTrackCPARM = "competitive_parliamentary"
	CivicTrackCPRES = "competitive_presidential"
	CivicTrackMDP   = "managed_dominant_party"
	CivicTrackOPB   = "one_party_bureaucratic"
	CivicTrackMJA   = "monarchy_or_junta_appointive"
)

// Personal actor civic service paths inside CivicOfficeState.Track.
const (
	CivicModeElectoral    = "electoral"
	CivicModeBureaucratic = "bureaucratic"
	CivicModeAppointive   = "appointive"
	CivicModeOpposition   = "opposition"
)

// Campaign action identifiers for CmdCampaignAction.
const (
	CivicActFundraise    = "fundraise"
	CivicActMediaBlitz   = "media_blitz"
	CivicActTownHall     = "town_hall"
	CivicActPolicyBrief  = "policy_brief"
	CivicActPatronageNet = "patronage_networking"
)

// Official policy lever identifiers for CmdEnactCivicPolicy.
const (
	CivicPolicyLocalPolicing   = "local_policing"
	CivicPolicyLocalCostRelief = "local_cost_relief"
	CivicPolicyTaxCut          = "tax_cut"
	CivicPolicyTaxHike         = "tax_hike"
	CivicPolicyEaseControls    = "ease_controls"
	CivicPolicyEduFunding      = "education_funding"
	CivicPolicyHealthSubsidy   = "healthcare_subsidy"
	CivicPolicyAntiCorruption  = "anti_corruption_taskforce"
)

// Programmatic v0.17.2 civic politics, media debate, kickback, and scandal interrupts.
const (
	StoryletPoliticalScandal   = "political_scandal_hearing"
	StoryletCivicKickback      = "civic_kickback_offer"
	StoryletCivicMediaDebate   = "civic_media_debate"
	StoryletCivicCoupReshuffle = "civic_coup_reshuffle"
)

// CountryCivicProfile stores civic track, semi-constitutional hybrid flag, election cycle length, and term limits.
type CountryCivicProfile struct {
	ISO3               string
	CivicTrack         string
	SemiConstMonarchy  bool
	ElectionCycleTicks kernel.Tick
	ExecTermLimit      int     // 0 = none, 1 = single term, 2 = two consecutive terms, -1 = non-elected
	IncumbentBonus     float64 // +0.35 dominant-democratic incumbent edge (SGP/HUN)
}

type rawCivicSpec struct {
	track     string
	termLimit int
	cycleMos  int
	semiConst bool
	incBonus  float64
}

var civicProfileByISO = map[string]rawCivicSpec{
	// North America (4)
	"CAN": {CivicTrackCPARM, 0, 60, false, 0},
	"MEX": {CivicTrackCPRES, 1, 72, false, 0},
	"PRI": {CivicTrackCPRES, 0, 48, false, 0},
	"USA": {CivicTrackCPRES, 2, 48, false, 0},

	// Europe (47)
	"ALB": {CivicTrackCPARM, 0, 48, false, 0},
	"AND": {CivicTrackCPARM, 0, 48, false, 0},
	"ARM": {CivicTrackCPARM, 0, 48, false, 0},
	"AUT": {CivicTrackCPARM, 0, 48, false, 0},
	"AZE": {CivicTrackMDP, 0, 60, false, 0},
	"BEL": {CivicTrackCPARM, 0, 48, false, 0},
	"BGR": {CivicTrackCPARM, 0, 48, false, 0},
	"BIH": {CivicTrackCPARM, 0, 48, false, 0},
	"BLR": {CivicTrackMDP, 0, 60, false, 0},
	"CHE": {CivicTrackCPARM, 0, 48, false, 0},
	"CYP": {CivicTrackCPRES, 2, 60, false, 0},
	"CZE": {CivicTrackCPARM, 0, 48, false, 0},
	"DEU": {CivicTrackCPARM, 0, 48, false, 0},
	"DNK": {CivicTrackCPARM, 0, 48, false, 0},
	"ESP": {CivicTrackCPARM, 0, 48, false, 0},
	"EST": {CivicTrackCPARM, 0, 48, false, 0},
	"FIN": {CivicTrackCPARM, 0, 48, false, 0},
	"FRA": {CivicTrackCPRES, 2, 60, false, 0},
	"GBR": {CivicTrackCPARM, 0, 60, false, 0},
	"GEO": {CivicTrackMDP, 0, 60, false, 0},
	"GRC": {CivicTrackCPARM, 0, 48, false, 0},
	"HRV": {CivicTrackCPARM, 0, 48, false, 0},
	"HUN": {CivicTrackCPARM, 0, 48, false, 0.35},
	"IRL": {CivicTrackCPARM, 0, 48, false, 0},
	"ISL": {CivicTrackCPARM, 0, 48, false, 0},
	"ITA": {CivicTrackCPARM, 0, 48, false, 0},
	"LIE": {CivicTrackMJA, -1, 60, true, 0},
	"LTU": {CivicTrackCPARM, 0, 48, false, 0},
	"LUX": {CivicTrackCPARM, 0, 48, false, 0},
	"LVA": {CivicTrackCPARM, 0, 48, false, 0},
	"MCO": {CivicTrackMJA, -1, 60, true, 0},
	"MDA": {CivicTrackCPARM, 0, 48, false, 0},
	"MKD": {CivicTrackCPARM, 0, 48, false, 0},
	"MLT": {CivicTrackCPARM, 0, 48, false, 0},
	"MNE": {CivicTrackCPARM, 0, 48, false, 0},
	"NLD": {CivicTrackCPARM, 0, 48, false, 0},
	"NOR": {CivicTrackCPARM, 0, 48, false, 0},
	"POL": {CivicTrackCPARM, 0, 48, false, 0},
	"PRT": {CivicTrackCPARM, 0, 48, false, 0},
	"ROU": {CivicTrackCPARM, 0, 48, false, 0},
	"RUS": {CivicTrackMDP, 0, 60, false, 0},
	"SMR": {CivicTrackCPARM, 0, 48, false, 0},
	"SRB": {CivicTrackCPARM, 0, 48, false, 0},
	"SVK": {CivicTrackCPARM, 0, 48, false, 0},
	"SVN": {CivicTrackCPARM, 0, 48, false, 0},
	"SWE": {CivicTrackCPARM, 0, 48, false, 0},
	"UKR": {CivicTrackCPRES, 2, 48, false, 0},

	// East & Central Asia (13)
	"CHN": {CivicTrackOPB, -1, 60, false, 0},
	"HKG": {CivicTrackOPB, -1, 60, false, 0},
	"JPN": {CivicTrackCPARM, 0, 48, false, 0},
	"KAZ": {CivicTrackMDP, 1, 60, false, 0},
	"KGZ": {CivicTrackMDP, 2, 60, false, 0},
	"KOR": {CivicTrackCPRES, 1, 60, false, 0},
	"MAC": {CivicTrackOPB, -1, 60, false, 0},
	"MNG": {CivicTrackCPARM, 0, 48, false, 0},
	"PRK": {CivicTrackOPB, -1, 60, false, 0},
	"TJK": {CivicTrackMDP, 0, 60, false, 0},
	"TKM": {CivicTrackMDP, 0, 60, false, 0},
	"TWN": {CivicTrackCPRES, 2, 48, false, 0},
	"UZB": {CivicTrackMDP, 2, 60, false, 0},

	// South & Southeast Asia (19)
	"AFG": {CivicTrackMJA, -1, 60, false, 0},
	"BGD": {CivicTrackMDP, 0, 60, false, 0},
	"BRN": {CivicTrackMJA, -1, 60, false, 0},
	"BTN": {CivicTrackCPARM, 0, 48, false, 0},
	"IDN": {CivicTrackCPRES, 2, 60, false, 0},
	"IND": {CivicTrackCPARM, 0, 60, false, 0},
	"KHM": {CivicTrackMDP, 0, 60, false, 0},
	"LAO": {CivicTrackOPB, -1, 60, false, 0},
	"LKA": {CivicTrackCPRES, 2, 48, false, 0},
	"MDV": {CivicTrackCPRES, 2, 48, false, 0},
	"MMR": {CivicTrackMJA, -1, 60, false, 0},
	"MYS": {CivicTrackCPARM, 0, 60, false, 0},
	"NPL": {CivicTrackCPARM, 0, 48, false, 0},
	"PAK": {CivicTrackMDP, 0, 60, false, 0},
	"PHL": {CivicTrackCPRES, 1, 72, false, 0},
	"SGP": {CivicTrackCPARM, 0, 60, false, 0.35},
	"THA": {CivicTrackCPARM, 0, 48, false, 0},
	"TLS": {CivicTrackCPARM, 0, 48, false, 0},
	"VNM": {CivicTrackOPB, -1, 60, false, 0},

	// Middle East & North Africa (22)
	"ARE": {CivicTrackMJA, -1, 60, false, 0},
	"BHR": {CivicTrackMJA, -1, 60, true, 0},
	"DZA": {CivicTrackMDP, 2, 60, false, 0},
	"EGY": {CivicTrackMDP, 2, 60, false, 0},
	"IRN": {CivicTrackMDP, 2, 60, false, 0},
	"IRQ": {CivicTrackMDP, 0, 60, false, 0},
	"ISR": {CivicTrackCPARM, 0, 48, false, 0},
	"JOR": {CivicTrackMJA, -1, 60, true, 0},
	"KWT": {CivicTrackMJA, -1, 60, true, 0},
	"LBN": {CivicTrackMDP, 0, 60, false, 0},
	"LBY": {CivicTrackMJA, -1, 60, false, 0},
	"MAR": {CivicTrackMJA, -1, 60, true, 0},
	"MRT": {CivicTrackMDP, 2, 60, false, 0},
	"OMN": {CivicTrackMJA, -1, 60, false, 0},
	"PSE": {CivicTrackMDP, 0, 60, false, 0},
	"QAT": {CivicTrackMJA, -1, 60, false, 0},
	"SAU": {CivicTrackMJA, -1, 60, false, 0},
	"SDN": {CivicTrackMJA, -1, 60, false, 0},
	"SYR": {CivicTrackMDP, 0, 60, false, 0},
	"TUN": {CivicTrackMDP, 2, 60, false, 0},
	"TUR": {CivicTrackCPRES, 2, 60, false, 0},
	"YEM": {CivicTrackMJA, -1, 60, false, 0},

	// Latin America, Caribbean & Oceania (40)
	"ARG": {CivicTrackCPRES, 2, 48, false, 0},
	"ATG": {CivicTrackCPARM, 0, 48, false, 0},
	"AUS": {CivicTrackCPARM, 0, 36, false, 0},
	"BHS": {CivicTrackCPARM, 0, 48, false, 0},
	"BLZ": {CivicTrackCPARM, 0, 48, false, 0},
	"BOL": {CivicTrackCPRES, 2, 48, false, 0},
	"BRA": {CivicTrackCPRES, 2, 48, false, 0},
	"BRB": {CivicTrackCPARM, 0, 48, false, 0},
	"CHL": {CivicTrackCPRES, 1, 48, false, 0},
	"COL": {CivicTrackCPRES, 1, 48, false, 0},
	"CRI": {CivicTrackCPRES, 1, 48, false, 0},
	"CUB": {CivicTrackOPB, -1, 60, false, 0},
	"DMA": {CivicTrackCPARM, 0, 48, false, 0},
	"DOM": {CivicTrackCPRES, 2, 48, false, 0},
	"ECU": {CivicTrackCPRES, 2, 48, false, 0},
	"FJI": {CivicTrackCPARM, 0, 48, false, 0},
	"GRD": {CivicTrackCPARM, 0, 48, false, 0},
	"GTM": {CivicTrackCPRES, 1, 48, false, 0},
	"GUY": {CivicTrackCPRES, 2, 48, false, 0},
	"HND": {CivicTrackCPRES, 1, 48, false, 0},
	"HTI": {CivicTrackMJA, -1, 60, false, 0},
	"JAM": {CivicTrackCPARM, 0, 48, false, 0},
	"KNA": {CivicTrackCPARM, 0, 48, false, 0},
	"LCA": {CivicTrackCPARM, 0, 48, false, 0},
	"NIC": {CivicTrackMDP, 0, 60, false, 0},
	"NZL": {CivicTrackCPARM, 0, 36, false, 0},
	"PAN": {CivicTrackCPRES, 1, 48, false, 0},
	"PER": {CivicTrackCPRES, 1, 48, false, 0},
	"PNG": {CivicTrackCPARM, 0, 48, false, 0},
	"PRY": {CivicTrackCPRES, 1, 48, false, 0},
	"SLB": {CivicTrackCPARM, 0, 48, false, 0},
	"SLV": {CivicTrackCPRES, 2, 48, false, 0},
	"SUR": {CivicTrackCPRES, 0, 48, false, 0},
	"TON": {CivicTrackMJA, -1, 60, true, 0},
	"TTO": {CivicTrackCPARM, 0, 48, false, 0},
	"URY": {CivicTrackCPRES, 1, 48, false, 0},
	"VCT": {CivicTrackCPARM, 0, 48, false, 0},
	"VEN": {CivicTrackMDP, 0, 60, false, 0},
	"VUT": {CivicTrackCPARM, 0, 48, false, 0},
	"WSM": {CivicTrackCPARM, 0, 48, false, 0},

	// Sub-Saharan Africa (41)
	"AGO": {CivicTrackMDP, 2, 60, false, 0},
	"BDI": {CivicTrackMDP, 2, 60, false, 0},
	"BEN": {CivicTrackCPRES, 2, 48, false, 0},
	"BFA": {CivicTrackMJA, -1, 60, false, 0},
	"BWA": {CivicTrackCPARM, 2, 48, false, 0},
	"CIV": {CivicTrackMDP, 2, 60, false, 0},
	"CMR": {CivicTrackMDP, 0, 60, false, 0},
	"COD": {CivicTrackCPRES, 2, 48, false, 0},
	"COG": {CivicTrackMDP, 0, 60, false, 0},
	"CPV": {CivicTrackCPARM, 0, 48, false, 0},
	"DJI": {CivicTrackMDP, 0, 60, false, 0},
	"ETH": {CivicTrackMDP, 0, 60, false, 0},
	"GAB": {CivicTrackMJA, -1, 60, false, 0},
	"GHA": {CivicTrackCPRES, 2, 48, false, 0},
	"GIN": {CivicTrackMJA, -1, 60, false, 0},
	"GMB": {CivicTrackCPRES, 2, 48, false, 0},
	"KEN": {CivicTrackCPRES, 2, 60, false, 0},
	"LBR": {CivicTrackCPRES, 2, 48, false, 0},
	"LSO": {CivicTrackCPARM, 0, 48, false, 0},
	"MDG": {CivicTrackCPRES, 2, 48, false, 0},
	"MLI": {CivicTrackMJA, -1, 60, false, 0},
	"MOZ": {CivicTrackMDP, 2, 60, false, 0},
	"MUS": {CivicTrackCPARM, 0, 48, false, 0},
	"MWI": {CivicTrackCPRES, 2, 48, false, 0},
	"NAM": {CivicTrackCPRES, 2, 48, false, 0},
	"NER": {CivicTrackMJA, -1, 60, false, 0},
	"NGA": {CivicTrackCPRES, 2, 48, false, 0},
	"RWA": {CivicTrackMDP, 2, 60, false, 0},
	"SEN": {CivicTrackCPRES, 2, 60, false, 0},
	"SLE": {CivicTrackCPRES, 2, 48, false, 0},
	"SOM": {CivicTrackMJA, -1, 60, false, 0},
	"SSD": {CivicTrackMDP, 0, 60, false, 0},
	"SWZ": {CivicTrackMJA, -1, 60, false, 0},
	"SYC": {CivicTrackCPRES, 2, 48, false, 0},
	"TCD": {CivicTrackMDP, 2, 60, false, 0},
	"TGO": {CivicTrackMDP, 0, 60, false, 0},
	"TZA": {CivicTrackMDP, 2, 60, false, 0},
	"UGA": {CivicTrackMDP, 0, 60, false, 0},
	"ZAF": {CivicTrackCPARM, 2, 60, false, 0},
	"ZMB": {CivicTrackCPRES, 2, 48, false, 0},
	"ZWE": {CivicTrackMDP, 2, 60, false, 0},
}

// AllCivicProfileISO3s returns all 186 ISO3 codes covered by the civic matrix sorted lexicographically.
func AllCivicProfileISO3s() []string {
	out := make([]string, 0, len(civicProfileByISO))
	for k := range civicProfileByISO {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// CivicProfileForISO returns the deterministic civic regime profile for any ISO3 nation.
func CivicProfileForISO(iso3 string) CountryCivicProfile {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if u == "" {
		u = "USA"
	}
	if raw, ok := civicProfileByISO[u]; ok {
		cyc := raw.cycleMos
		if cyc <= 0 {
			cyc = 48
		}
		return CountryCivicProfile{
			ISO3:               u,
			CivicTrack:         raw.track,
			SemiConstMonarchy:  raw.semiConst,
			ElectionCycleTicks: kernel.Tick(cyc),
			ExecTermLimit:      raw.termLimit,
			IncumbentBonus:     raw.incBonus,
		}
	}
	return CountryCivicProfile{
		ISO3:               u,
		CivicTrack:         CivicTrackCPARM,
		ElectionCycleTicks: 48,
	}
}

// EffectiveCountryCivic resolves CountryCivicProfile zero-value-safely from CountryComponent.
func EffectiveCountryCivic(cc CountryComponent) CountryCivicProfile {
	prof := CivicProfileForISO(cc.ISO3)
	if cc.CivicTrack != "" {
		prof.CivicTrack = cc.CivicTrack
	}
	if cc.ElectionCycleTicks > 0 {
		prof.ElectionCycleTicks = cc.ElectionCycleTicks
	}
	if cc.SemiConstMonarchy {
		prof.SemiConstMonarchy = true
	}
	if cc.ExecTermLimit != 0 {
		prof.ExecTermLimit = cc.ExecTermLimit
	}
	return prof
}

// DefaultNextElectionTick returns a deterministic future scheduled election tick (24..60 months
// after now) for a country whose NextElectionTick is uninitialized or stale (QA-26).
func DefaultNextElectionTick(cc CountryComponent, now kernel.Tick) kernel.Tick {
	iso := strings.ToUpper(strings.TrimSpace(cc.ISO3))
	var sum int
	for i := 0; i < len(iso); i++ {
		sum += int(iso[i]) * (i + 1)
	}
	stagger := kernel.Tick((sum % 4) * 12)
	return now + 24 + stagger
}

// HydrateCountryCivic populates missing v0.17.2 civic track fields on CountryComponent safely.
func HydrateCountryCivic(cc *CountryComponent) {
	if cc == nil {
		return
	}
	prof := CivicProfileForISO(cc.ISO3)
	if cc.CivicTrack == "" {
		cc.CivicTrack = prof.CivicTrack
		cc.SemiConstMonarchy = prof.SemiConstMonarchy
		cc.ExecTermLimit = prof.ExecTermLimit
	}
	if cc.ElectionCycleTicks <= 0 {
		cc.ElectionCycleTicks = prof.ElectionCycleTicks
	}
	if cc.NextElectionTick <= 0 {
		cc.NextElectionTick = DefaultNextElectionTick(*cc, 0)
	}
	if cc.EducationFundingMult <= 0 {
		cc.EducationFundingMult = 1.0
	}
}

// HydrateSimLODCivic populates missing v0.17.2 civic fields on SimLODCountry safely.
func HydrateSimLODCivic(c *SimLODCountry) {
	if c == nil {
		return
	}
	prof := CivicProfileForISO(c.ISO3)
	if c.CivicTrack == "" {
		c.CivicTrack = prof.CivicTrack
		c.SemiConstMonarchy = prof.SemiConstMonarchy
		c.ExecTermLimit = prof.ExecTermLimit
	}
	if c.ElectionCycleTicks <= 0 {
		c.ElectionCycleTicks = prof.ElectionCycleTicks
	}
}

// CivicEffectiveRuleOfLaw returns RuleOfLaw boosted by +8 while an anti-corruption taskforce is active.
func CivicEffectiveRuleOfLaw(cc CountryComponent, now kernel.Tick) float64 {
	gov := EffectiveCountryGovernance(cc)
	rol := gov.RuleOfLaw
	if cc.AntiCorruptionUntilTick > now {
		rol = clampApt(rol+8.0, 0, 100)
	}
	return rol
}

// CivicTaskforceRacketMult returns 0.80 (-20% yield) while an anti-corruption taskforce is active.
func CivicTaskforceRacketMult(cc CountryComponent, now kernel.Tick) float64 {
	if cc.AntiCorruptionUntilTick > now {
		return 0.80
	}
	return 1.0
}

// CivicIsElectoralCountry reports whether the country supports ballot campaigns (CPARM/CPRES or MJA* MP).
func CivicIsElectoralCountry(track string, semiConst bool, targetRung int) bool {
	switch track {
	case CivicTrackCPARM, CivicTrackCPRES:
		return targetRung >= 1 && targetRung <= 4
	case CivicTrackMJA:
		return semiConst && (targetRung == 2 || targetRung == 3)
	default:
		return false
	}
}

// CivicSupportsAppointment reports whether rung is filled through civil-service / patronage appointment.
func CivicSupportsAppointment(track string, targetRung int) bool {
	switch track {
	case CivicTrackOPB, CivicTrackMJA, CivicTrackMDP:
		return targetRung >= 1 && targetRung <= 4
	default:
		return false
	}
}

// CivicRungMinAge returns constitutional/statutory minimum age for civic office rung 1..4.
func CivicRungMinAge(rung int) int {
	switch rung {
	case 1:
		return 21
	case 2, 3:
		return 25
	case 4:
		return 30
	default:
		return 21
	}
}

// CivicSalaryWageMult returns monthly formal wage multiple paid TreasuryID -> ActorID for rung 1..4.
func CivicSalaryWageMult(rung int) float64 {
	switch rung {
	case 1:
		return 0.90
	case 2:
		return 2.20
	case 3:
		return 3.00
	case 4:
		return 4.80
	default:
		return 0
	}
}

// CivicTitleKey maps country civic track and rung (1..4) to its canonical i18n title key.
func CivicTitleKey(civicTrack string, semiConst bool, rung int) string {
	if rung <= 0 {
		return "modern.civic.title.candidate"
	}
	switch civicTrack {
	case CivicTrackCPRES:
		switch rung {
		case 1:
			return "modern.civic.title.city_councilor"
		case 2:
			return "modern.civic.title.mayor"
		case 3:
			return "modern.civic.title.senator_governor"
		case 4:
			return "modern.civic.title.president"
		}
	case CivicTrackOPB:
		switch rung {
		case 1:
			return "modern.civic.title.dept_director"
		case 2:
			return "modern.civic.title.district_secretary"
		case 3:
			return "modern.civic.title.provincial_governor"
		case 4:
			return "modern.civic.title.cabinet_minister"
		}
	case CivicTrackMDP:
		switch rung {
		case 1:
			return "modern.civic.title.municipal_director"
		case 2:
			return "modern.civic.title.regional_deputy"
		case 3:
			return "modern.civic.title.deputy_minister"
		case 4:
			return "modern.civic.title.cabinet_minister"
		}
	case CivicTrackMJA:
		switch rung {
		case 1:
			return "modern.civic.title.municipal_director"
		case 2:
			if semiConst {
				return "modern.civic.title.elected_mp"
			}
			return "modern.civic.title.undersecretary"
		case 3:
			if semiConst {
				return "modern.civic.title.elected_mp"
			}
			return "modern.civic.title.agency_head"
		case 4:
			return "modern.civic.title.cabinet_minister"
		}
	default: // CPARM
		switch rung {
		case 1:
			return "modern.civic.title.city_councilor"
		case 2:
			return "modern.civic.title.mayor"
		case 3:
			return "modern.civic.title.mp"
		case 4:
			return "modern.civic.title.prime_minister"
		}
	}
	return "modern.civic.title.city_councilor"
}

// CivicOfficeBandwidthCost computes active civic office + campaigning bandwidth load.
func CivicOfficeBandwidthCost(co *CivicOfficeState, civicTrack, legalStatus string) int {
	if co == nil || legalStatus == LegalStatusIncarcerated || legalStatus == LegalStatusArrested {
		return 0
	}
	nonElectoral := civicTrack == CivicTrackMDP || civicTrack == CivicTrackOPB || civicTrack == CivicTrackMJA
	var bw int
	switch co.Rung {
	case 1:
		if nonElectoral {
			bw = 35
		} else {
			bw = 20
		}
	case 2:
		if nonElectoral {
			bw = 50
		} else {
			bw = 45
		}
	case 3:
		switch {
		case civicTrack == CivicTrackOPB:
			bw = 60
		case nonElectoral:
			bw = 55
		default:
			bw = 50
		}
	case 4:
		bw = 65
	case 5:
		bw = 70
	}
	if co.CampaignActive {
		if co.Rung == 0 {
			bw += 10
		} else {
			bw += 8
		}
	}
	return bw
}

// CivicElectionInput captures voter, campaign finance, macro, and scandal inputs for electoral odds.
type CivicElectionInput struct {
	TargetRung            int
	Charisma              float64
	Reputation            float64
	WarChestLocal         kernel.Amount
	MedianWageLocal       kernel.Amount
	CampaignBoostLogOdds  float64
	IsIncumbent           bool
	CountryIncumbentBonus float64
	GDPGrowth             float64
	Inflation             float64
	Unemployment          float64
	HasPolicyDegree       bool
	EndorsementClout      float64
	ScandalHeat           float64
	IllicitFundsTaken     int
	OppositionChallenger  bool
	ApprovalRating        float64
}

// ComputeCivicElectionOdds calculates ballot win probability via ComputeLogOdds (GLOBAL_186 §4.2.3).
func ComputeCivicElectionOdds(in CivicElectionInput) LogOddsResult {
	baseRate := 0.42
	switch in.TargetRung {
	case 2:
		baseRate = 0.28
	case 3:
		baseRate = 0.22
	case 4:
		baseRate = 0.15
	case 5:
		baseRate = 0.13
	}
	var factors []LogOddsFactor
	if d := 0.08 * (in.Charisma - 10.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: clampApt(d, -0.50, 0.80)})
	}
	if d := 0.015 * (in.Reputation - 35.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: clampApt(d, -0.50, 0.85)})
	}
	if in.WarChestLocal > 0 {
		wage := float64(in.MedianWageLocal)
		if wage <= 0 {
			wage = 400_000
		}
		ratio := float64(in.WarChestLocal) / wage
		spendDelta := clampApt(0.26*math.Log1p(ratio), 0, 0.90)
		if spendDelta >= 0.02 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_war_chest", LogOddsDelta: spendDelta})
		}
	}
	if in.CampaignBoostLogOdds > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_campaign_effort", LogOddsDelta: clampApt(in.CampaignBoostLogOdds, 0, 1.0)})
	}
	if in.IsIncumbent {
		incMood := 0.35 + in.CountryIncumbentBonus + 3.0*in.GDPGrowth - 2.5*in.Inflation - 2.0*in.Unemployment
		if in.ApprovalRating > 0 {
			incMood += 0.012 * (in.ApprovalRating - 50.0)
		}
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_incumbent_macro", LogOddsDelta: clampApt(incMood, -0.90, 1.10)})
	} else if d := 2.0*in.Inflation + 1.5*in.Unemployment - 2.5*in.GDPGrowth; math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_macro_mood", LogOddsDelta: clampApt(d, -0.45, 0.55)})
	}
	if in.HasPolicyDegree {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_policy_degree", LogOddsDelta: 0.32})
	}
	if in.EndorsementClout > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_endorsement", LogOddsDelta: clampApt(in.EndorsementClout, 0, 0.65)})
	}
	if in.IllicitFundsTaken > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_dark_money", LogOddsDelta: 0.30})
	}
	if in.ScandalHeat > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_scandal", LogOddsDelta: -clampApt(0.018*in.ScandalHeat, 0, 1.35)})
	}
	if in.OppositionChallenger {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_opposition_bar", LogOddsDelta: -0.95})
	}
	return ComputeLogOdds(baseRate, factors, 0.03, 0.92)
}

// CivicAppointmentInput captures civil-service / patronage appointment odds in OPB/MDP/MJA tracks.
type CivicAppointmentInput struct {
	TargetRung           int
	CurrentRung          int
	Education            float64
	HasPolicyOrLawDegree bool
	HasAnyDegree         bool
	Intellect            float64
	Charisma             float64
	Reputation           float64
	Stability            float64
	GDPGrowth            float64
	CampaignBoostLogOdds float64
	ScandalHeat          float64
	EndorsementClout     float64
}

// ComputeCivicAppointmentOdds calculates cadre/technocratic selection probability via ComputeLogOdds.
func ComputeCivicAppointmentOdds(in CivicAppointmentInput) LogOddsResult {
	baseRate := 0.45
	switch in.TargetRung {
	case 2:
		baseRate = 0.32
	case 3:
		baseRate = 0.24
	case 4:
		baseRate = 0.16
	case 5:
		baseRate = 0.14
	}
	var factors []LogOddsFactor
	if in.HasPolicyOrLawDegree {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_policy_degree", LogOddsDelta: 0.45})
	} else if in.HasAnyDegree {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: 0.25})
	}
	if d := 0.015 * (in.Education - 60.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.education", LogOddsDelta: clampApt(d, -0.45, 0.60)})
	}
	if d := 0.018 * (in.Reputation - 40.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: clampApt(d, -0.50, 0.85)})
	}
	if d := 0.06*(in.Intellect-10.0) + 0.04*(in.Charisma-10.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_merit_exam", LogOddsDelta: clampApt(d, -0.40, 0.70)})
	}
	if in.CurrentRung >= in.TargetRung-1 && in.CurrentRung > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_seniority", LogOddsDelta: 0.40})
	}
	if d := 2.5*in.GDPGrowth + 0.01*(in.Stability-55.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_macro_kpi", LogOddsDelta: clampApt(d, -0.45, 0.50)})
	}
	if in.CampaignBoostLogOdds > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_campaign_effort", LogOddsDelta: clampApt(in.CampaignBoostLogOdds, 0, 0.90)})
	}
	if in.EndorsementClout > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_endorsement", LogOddsDelta: clampApt(in.EndorsementClout, 0, 0.55)})
	}
	if in.ScandalHeat > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_scandal", LogOddsDelta: -clampApt(0.020*in.ScandalHeat, 0, 1.40)})
	}
	return ComputeLogOdds(baseRate, factors, 0.05, 0.93)
}

// CivicBillInput captures legislative bill vote inputs at Rung 3 (MP / Senator / Deputy Minister).
type CivicBillInput struct {
	Charisma         float64
	ApprovalRating   float64
	Reputation       float64
	HasPolicyDegree  bool
	EndorsementClout float64
}

// ComputeCivicBillOdds evaluates legislative coalition passage probability for Rung-3 sponsors.
func ComputeCivicBillOdds(in CivicBillInput) LogOddsResult {
	var factors []LogOddsFactor
	if d := 0.015 * (in.ApprovalRating - 50.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_approval", LogOddsDelta: clampApt(d, -0.60, 0.70)})
	}
	if d := 0.06 * (in.Charisma - 10.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: clampApt(d, -0.40, 0.60)})
	}
	if d := 0.012 * (in.Reputation - 50.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: clampApt(d, -0.40, 0.50)})
	}
	if in.HasPolicyDegree {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_policy_degree", LogOddsDelta: 0.30})
	}
	if in.EndorsementClout > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_endorsement", LogOddsDelta: clampApt(in.EndorsementClout, 0, 0.50)})
	}
	return ComputeLogOdds(0.55, factors, 0.15, 0.92)
}

// CivicScandalDefenseInput evaluates survival odds during a political_scandal_hearing inquiry.
type CivicScandalDefenseInput struct {
	LegalDefenseTier int
	Charisma         float64
	Reputation       float64
	ScandalHeat      float64
	ComplianceRisk   float64
	IllicitFundsUsed int
	RuleOfLaw        float64
	HasCivicBribe    bool
}

// ComputeScandalDefenseOdds calculates probability of surviving an impeachment/disciplinary inquiry.
func ComputeScandalDefenseOdds(in CivicScandalDefenseInput) LogOddsResult {
	var factors []LogOddsFactor
	if in.LegalDefenseTier > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.legal_counsel", LogOddsDelta: 0.55 * float64(in.LegalDefenseTier)})
	}
	if d := 0.06 * (in.Charisma - 10.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: clampApt(d, -0.35, 0.55)})
	}
	if d := 0.012 * (in.Reputation - 50.0); math.Abs(d) >= 0.02 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.reputation", LogOddsDelta: clampApt(d, -0.40, 0.50)})
	}
	if in.ScandalHeat > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_scandal", LogOddsDelta: -clampApt(0.018*in.ScandalHeat, 0, 1.20)})
	}
	if in.IllicitFundsUsed > 0 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_dark_money", LogOddsDelta: -clampApt(0.35*float64(in.IllicitFundsUsed), 0, 1.05)})
	}
	if in.RuleOfLaw >= 70 && in.ComplianceRisk >= 55 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.compliance_scrutiny", LogOddsDelta: -0.40})
	}
	if in.HasCivicBribe {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.civic_endorsement", LogOddsDelta: 0.35})
	}
	return ComputeLogOdds(0.45, factors, 0.05, 0.90)
}

// BuildPoliticalScandalInterrupt builds the 3-choice ethics / anti-corruption inquiry interrupt.
func BuildPoliticalScandalInterrupt(now kernel.Tick, civicTrack string, surviveOdds float64, legalFeeText string) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(surviveOdds, 0.05, 0.95) * 100))
	titleKey := "modern.story.political_scandal.title"
	bodyKey := "modern.story.political_scandal.body"
	if civicTrack == CivicTrackOPB || civicTrack == CivicTrackMDP || civicTrack == CivicTrackMJA {
		titleKey = "modern.story.political_scandal.title_purge"
		bodyKey = "modern.story.political_scandal.body_purge"
	}
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletPoliticalScandal, now),
		StoryletID: StoryletPoliticalScandal,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef(titleKey, nil),
		Body: kernel.NewTextRef(bodyKey, map[string]kernel.ParamValue{
			"Odds": kernel.IntParam(int64(pct)),
			"Fee":  kernel.StrParam(legalFeeText),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "resign_office", Label: kernel.NewTextRef("modern.story.political_scandal.choice_resign", nil)},
			{ID: "fight_inquiry", Label: kernel.NewTextRef("modern.story.political_scandal.choice_fight", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "settle_discredit", Label: kernel.NewTextRef("modern.story.political_scandal.choice_settle", map[string]kernel.ParamValue{"Fee": kernel.StrParam(legalFeeText)})},
		},
	}
}

// BuildCivicKickbackInterrupt builds a corrupt procurement kickback storylet for Rung 2+ officials.
func BuildCivicKickbackInterrupt(now kernel.Tick, bribeText string) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletCivicKickback, now),
		StoryletID: StoryletCivicKickback,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.civic_kickback.title", nil),
		Body: kernel.NewTextRef("modern.story.civic_kickback.body", map[string]kernel.ParamValue{
			"Amount": kernel.StrParam(bribeText),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "refuse_report", Label: kernel.NewTextRef("modern.story.civic_kickback.choice_refuse", nil)},
			{ID: "accept_lobby_legal", Label: kernel.NewTextRef("modern.story.civic_kickback.choice_legal", nil)},
			{ID: "take_kickback", Label: kernel.NewTextRef("modern.story.civic_kickback.choice_take", map[string]kernel.ParamValue{"Amount": kernel.StrParam(bribeText)})},
		},
	}
}

// BuildCivicMediaDebateInterrupt builds a live televised campaign debate dilemma.
func BuildCivicMediaDebateInterrupt(now kernel.Tick, debateOdds float64) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(debateOdds, 0.10, 0.95) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletCivicMediaDebate, now),
		StoryletID: StoryletCivicMediaDebate,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.civic_debate.title", nil),
		Body: kernel.NewTextRef("modern.story.civic_debate.body", map[string]kernel.ParamValue{
			"Odds": kernel.IntParam(int64(pct)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "debate_policy", Label: kernel.NewTextRef("modern.story.civic_debate.choice_policy", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "debate_populist", Label: kernel.NewTextRef("modern.story.civic_debate.choice_populist", nil)},
			{ID: "debate_safe", Label: kernel.NewTextRef("modern.story.civic_debate.choice_safe", nil)},
		},
	}
}

// BuildCivicCoupReshuffleInterrupt builds an instability reshuffle dilemma in low-stability MJA/MDP states.
func BuildCivicCoupReshuffleInterrupt(now kernel.Tick, survivalOdds float64) kernel.PendingInterrupt {
	pct := int(math.Round(clampApt(survivalOdds, 0.10, 0.90) * 100))
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", StoryletCivicCoupReshuffle, now),
		StoryletID: StoryletCivicCoupReshuffle,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseWorldMacro),
		Title:      kernel.NewTextRef("modern.story.civic_reshuffle.title", nil),
		Body: kernel.NewTextRef("modern.story.civic_reshuffle.body", map[string]kernel.ParamValue{
			"Odds": kernel.IntParam(int64(pct)),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "step_aside_quietly", Label: kernel.NewTextRef("modern.story.civic_reshuffle.choice_retire", nil)},
			{ID: "pledge_loyalist", Label: kernel.NewTextRef("modern.story.civic_reshuffle.choice_loyal", map[string]kernel.ParamValue{"Odds": kernel.IntParam(int64(pct))})},
			{ID: "back_coalition", Label: kernel.NewTextRef("modern.story.civic_reshuffle.choice_hedge", nil)},
		},
	}
}

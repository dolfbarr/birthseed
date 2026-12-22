package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical bilateral linguistic, institutional, and post-colonial bloc identifiers (v2.15.0 E1).
const (
	HistBlocPostSoviet    = "post_soviet"
	HistBlocExYugoslav    = "ex_yugoslav"
	HistBlocIberoAmerica  = "ibero_america"
	HistBlocLusophone     = "lusophone"
	HistBlocCommonwealth  = "commonwealth"
	HistBlocFrancophonie  = "francophonie"
	HistBlocNordic        = "nordic"
	HistBlocEUEEA         = "eu_eea"
	HistBlocGCC           = "gcc"
	HistBlocASEAN         = "asean"
	HistBlocWesternAllies = "western_sanction_coalition"
)

// BilateralTieDef models a curated institutional, linguistic, or diplomatic friction relationship between two sovereigns.
type BilateralTieDef struct {
	FromISO3                   string
	ToISO3                     string
	BlocID                     string
	BaseAffinity               float64 // [-1.0, +1.0]; negative = historical/diplomatic friction, positive = institutional tie
	Era1960Mult                float64
	Era1980Mult                float64
	Era2000Mult                float64
	Era2026Mult                float64
	VisaBarrier                bool
	NonRecognition             bool
	FastTrackNaturalizationYrs int
	ClearanceFriction          float64 // [0.0, 1.0] penalty to defense/diplomatic security clearance
	LinguaFranca               string
}

var histBlocOrder = []string{
	HistBlocPostSoviet,
	HistBlocExYugoslav,
	HistBlocIberoAmerica,
	HistBlocLusophone,
	HistBlocCommonwealth,
	HistBlocFrancophonie,
	HistBlocNordic,
	HistBlocEUEEA,
	HistBlocGCC,
	HistBlocASEAN,
}

var histBlocMembers = map[string][]string{
	HistBlocPostSoviet: {
		"ARM", "AZE", "BLR", "EST", "GEO", "KAZ", "KGZ", "LTU", "LVA", "MDA", "RUS", "TJK", "TKM", "UKR", "UZB",
	},
	HistBlocExYugoslav: {
		"BIH", "HRV", "MKD", "MNE", "SRB", "SVN", "XKX",
	},
	HistBlocIberoAmerica: {
		"ARG", "BOL", "CHL", "COL", "CRI", "CUB", "DOM", "ECU", "ESP", "GTM", "HND", "MEX", "NIC", "PAN", "PER", "PRY", "SLV", "URY", "VEN",
	},
	HistBlocLusophone: {
		"AGO", "BRA", "CPV", "GNB", "MOZ", "PRT", "STP", "TLS",
	},
	HistBlocCommonwealth: {
		"AUS", "BGD", "BHS", "BRB", "BWA", "CAN", "CYP", "FJI", "GBR", "GHA", "GUY", "IND", "JAM", "KEN", "LKA", "MLT", "MUS", "MYS", "NAM", "NGA", "NZL", "PAK", "SGP", "TTO", "TZA", "UGA", "ZAF", "ZMB",
	},
	HistBlocFrancophonie: {
		"BEL", "BEN", "BFA", "CAN", "CHE", "CIV", "CMR", "COD", "COG", "FRA", "GAB", "GIN", "HTI", "LBN", "LUX", "MAR", "MDG", "MLI", "NER", "SEN", "TCD", "TGO", "TUN",
	},
	HistBlocNordic: {
		"DNK", "FIN", "ISL", "NOR", "SWE",
	},
	HistBlocEUEEA: {
		"AUT", "BEL", "BGR", "CHE", "CYP", "CZE", "DEU", "DNK", "ESP", "EST", "FIN", "FRA", "GRC", "HRV", "HUN", "IRL", "ISL", "ITA", "LIE", "LTU", "LUX", "LVA", "MLT", "NLD", "NOR", "POL", "PRT", "ROU", "SVK", "SVN", "SWE",
	},
	HistBlocGCC: {
		"ARE", "BHR", "KWT", "OMN", "QAT", "SAU",
	},
	HistBlocASEAN: {
		"BRN", "IDN", "KHM", "LAO", "MMR", "MYS", "PHL", "SGP", "THA", "VNM",
	},
}

// SanctionCoalitionBloc defines data-driven geopolitical sanction initiator blocs (replacing hardcoded 8 ISOs).
type SanctionCoalitionBloc struct {
	ID         string
	Initiators []string
	// RequireNonStateCap limits initiation to states not governed by CoalitionStateCap.
	RequireNonStateCap bool
}

var sanctionCoalitionBlocs = []SanctionCoalitionBloc{
	{
		ID: "transatlantic_g7_eu",
		Initiators: []string{
			"AUS", "AUT", "BEL", "CAN", "CHE", "CZE", "DEU", "DNK", "ESP", "EST",
			"FIN", "FRA", "GBR", "GRC", "IRL", "ITA", "JPN", "KOR", "LTU", "LUX",
			"LVA", "NLD", "NOR", "NZL", "POL", "PRT", "SGP", "SWE", "USA",
		},
		RequireNonStateCap: true,
	},
	{
		ID: "regional_gcc_arab",
		Initiators: []string{
			"ARE", "BHR", "EGY", "KWT", "QAT", "SAU",
		},
		RequireNonStateCap: false,
	},
}

// IsSanctionBlocInitiator reports whether iso3 belongs to any data-driven sanction initiator coalition.
func IsSanctionBlocInitiator(iso3 string) bool {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	for _, bloc := range sanctionCoalitionBlocs {
		if slices.Contains(bloc.Initiators, u) {
			return true
		}
	}
	return false
}

// CanInitiateSanctionsAgainst evaluates data-driven geopolitical sanction eligibility between fromISO and toISO.
func CanInitiateSanctionsAgainst(fromISO, toISO, fromCoalition string, fromStability float64) bool {
	from := strings.ToUpper(strings.TrimSpace(fromISO))
	to := strings.ToUpper(strings.TrimSpace(toISO))
	if from == "" || to == "" || from == to || fromStability < 55.0 {
		return false
	}
	for _, bloc := range sanctionCoalitionBlocs {
		if !slices.Contains(bloc.Initiators, from) {
			continue
		}
		// Bloc members do not sanction core allies inside the exact same coalition unless bilateral scar is deeply negative.
		if slices.Contains(bloc.Initiators, to) {
			continue
		}
		if bloc.RequireNonStateCap && fromCoalition == CoalitionStateCap {
			continue
		}
		return true
	}
	return false
}

// Curated documented bilateral diplomatic/border frictions (symmetric canonical ordering handled at lookup).
var bilateralFrictionDefs = []BilateralTieDef{
	// IND <-> PAK
	{FromISO3: "IND", ToISO3: "PAK", BaseAffinity: -0.75, Era1960Mult: 1.1, Era1980Mult: 1.0, Era2000Mult: 1.0, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.70},
	// ARM <-> AZE
	{FromISO3: "ARM", ToISO3: "AZE", BaseAffinity: -0.85, Era1960Mult: 0.2, Era1980Mult: 0.6, Era2000Mult: 1.0, Era2026Mult: 1.0, VisaBarrier: true, NonRecognition: false, ClearanceFriction: 0.80},
	// PRK <-> KOR / USA / JPN
	{FromISO3: "PRK", ToISO3: "KOR", BaseAffinity: -0.95, Era1960Mult: 1.0, Era1980Mult: 1.0, Era2000Mult: 0.9, Era2026Mult: 1.0, VisaBarrier: true, NonRecognition: true, ClearanceFriction: 0.95},
	{FromISO3: "PRK", ToISO3: "USA", BaseAffinity: -0.95, Era1960Mult: 1.0, Era1980Mult: 1.0, Era2000Mult: 1.0, Era2026Mult: 1.0, VisaBarrier: true, NonRecognition: true, ClearanceFriction: 0.95},
	{FromISO3: "PRK", ToISO3: "JPN", BaseAffinity: -0.90, Era1960Mult: 1.0, Era1980Mult: 1.0, Era2000Mult: 1.0, Era2026Mult: 1.0, VisaBarrier: true, NonRecognition: true, ClearanceFriction: 0.90},
	// GRC / CYP <-> TUR
	{FromISO3: "GRC", ToISO3: "TUR", BaseAffinity: -0.45, Era1960Mult: 0.9, Era1980Mult: 1.0, Era2000Mult: 0.8, Era2026Mult: 0.8, ClearanceFriction: 0.45},
	{FromISO3: "CYP", ToISO3: "TUR", BaseAffinity: -0.70, Era1960Mult: 0.7, Era1980Mult: 1.1, Era2000Mult: 1.0, Era2026Mult: 0.95, VisaBarrier: true, NonRecognition: true, ClearanceFriction: 0.70},
	// SRB <-> XKX / HRV / BIH
	{FromISO3: "SRB", ToISO3: "XKX", BaseAffinity: -0.75, Era1960Mult: 0.2, Era1980Mult: 0.5, Era2000Mult: 1.1, Era2026Mult: 0.95, NonRecognition: true, ClearanceFriction: 0.65},
	{FromISO3: "SRB", ToISO3: "HRV", BaseAffinity: -0.40, Era1960Mult: 0.1, Era1980Mult: 0.2, Era2000Mult: 1.1, Era2026Mult: 0.65, ClearanceFriction: 0.35},
	{FromISO3: "SRB", ToISO3: "BIH", BaseAffinity: -0.35, Era1960Mult: 0.1, Era1980Mult: 0.2, Era2000Mult: 1.1, Era2026Mult: 0.60, ClearanceFriction: 0.30},
	// RUS <-> UKR / Baltic / Sanctioned EU corridors
	{FromISO3: "RUS", ToISO3: "UKR", BaseAffinity: -0.90, Era1960Mult: -0.5, Era1980Mult: -0.5, Era2000Mult: -0.2, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.90},
	{FromISO3: "RUS", ToISO3: "EST", BaseAffinity: -0.70, Era1960Mult: 0.3, Era1980Mult: 0.4, Era2000Mult: 0.6, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.75},
	{FromISO3: "RUS", ToISO3: "LVA", BaseAffinity: -0.70, Era1960Mult: 0.3, Era1980Mult: 0.4, Era2000Mult: 0.6, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.75},
	{FromISO3: "RUS", ToISO3: "LTU", BaseAffinity: -0.70, Era1960Mult: 0.3, Era1980Mult: 0.4, Era2000Mult: 0.6, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.75},
	{FromISO3: "RUS", ToISO3: "POL", BaseAffinity: -0.68, Era1960Mult: 0.4, Era1980Mult: 0.6, Era2000Mult: 0.6, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.75},
	{FromISO3: "RUS", ToISO3: "FIN", BaseAffinity: -0.55, Era1960Mult: 0.3, Era1980Mult: 0.2, Era2000Mult: 0.1, Era2026Mult: 1.0, VisaBarrier: true, ClearanceFriction: 0.65},
	{FromISO3: "RUS", ToISO3: "USA", BaseAffinity: -0.65, Era1960Mult: 1.1, Era1980Mult: 1.0, Era2000Mult: 0.4, Era2026Mult: 1.0, ClearanceFriction: 0.80},
	{FromISO3: "RUS", ToISO3: "GBR", BaseAffinity: -0.60, Era1960Mult: 1.0, Era1980Mult: 0.9, Era2000Mult: 0.4, Era2026Mult: 1.0, ClearanceFriction: 0.75},
	{FromISO3: "RUS", ToISO3: "DEU", BaseAffinity: -0.50, Era1960Mult: 0.9, Era1980Mult: 0.7, Era2000Mult: 0.2, Era2026Mult: 0.95, ClearanceFriction: 0.65},
	// USA <-> IRN / CUB
	{FromISO3: "USA", ToISO3: "IRN", BaseAffinity: -0.80, Era1960Mult: -0.4, Era1980Mult: 1.0, Era2000Mult: 1.0, Era2026Mult: 1.0, VisaBarrier: true, NonRecognition: true, ClearanceFriction: 0.85},
	{FromISO3: "USA", ToISO3: "CUB", BaseAffinity: -0.65, Era1960Mult: 1.1, Era1980Mult: 1.0, Era2000Mult: 0.8, Era2026Mult: 0.85, VisaBarrier: true, ClearanceFriction: 0.65},
	// CHN <-> TWN
	{FromISO3: "CHN", ToISO3: "TWN", BaseAffinity: -0.55, Era1960Mult: 1.1, Era1980Mult: 0.9, Era2000Mult: 0.7, Era2026Mult: 0.95, NonRecognition: true, ClearanceFriction: 0.65},
}

// Non-recognizing MENA / OIC states with documented passport/entry restrictions vis-a-vis ISR.
var isrNonRecognizingISOs = []string{
	"AFG", "BGD", "BRN", "DZA", "IDN", "IRN", "IRQ", "KWT", "LBN", "LBY", "MYS", "OMN", "PAK", "QAT", "SAU", "SOM", "SYR", "TUN", "YEM",
}

// SharedHistoricalBlocs returns all linguistic/institutional historical blocs shared by isoA and isoB in deterministic order.
func SharedHistoricalBlocs(isoA, isoB string) []string {
	a := strings.ToUpper(strings.TrimSpace(isoA))
	b := strings.ToUpper(strings.TrimSpace(isoB))
	if a == "" || b == "" || a == b {
		return nil
	}
	var out []string
	for _, bloc := range histBlocOrder {
		members := histBlocMembers[bloc]
		if slices.Contains(members, a) && slices.Contains(members, b) {
			out = append(out, bloc)
		}
	}
	return out
}

// LookupBilateralHistory resolves the static curated tie or friction between isoA and isoB.
func LookupBilateralHistory(isoA, isoB string) (BilateralTieDef, bool) {
	a := strings.ToUpper(strings.TrimSpace(isoA))
	b := strings.ToUpper(strings.TrimSpace(isoB))
	if a == "" || b == "" || a == b {
		return BilateralTieDef{}, false
	}
	for _, d := range bilateralFrictionDefs {
		if (d.FromISO3 == a && d.ToISO3 == b) || (d.FromISO3 == b && d.ToISO3 == a) {
			return d, true
		}
	}
	if (a == "ISR" && slices.Contains(isrNonRecognizingISOs, b)) || (b == "ISR" && slices.Contains(isrNonRecognizingISOs, a)) {
		return BilateralTieDef{
			FromISO3:          a,
			ToISO3:            b,
			BaseAffinity:      -0.85,
			Era1960Mult:       1.0,
			Era1980Mult:       1.0,
			Era2000Mult:       1.0,
			Era2026Mult:       0.95,
			VisaBarrier:       true,
			NonRecognition:    true,
			ClearanceFriction: 0.75,
		}, true
	}
	// Shared institutional/linguistic blocs yield positive affinity and fast-track naturalization where applicable.
	blocs := SharedHistoricalBlocs(a, b)
	if len(blocs) == 0 {
		return BilateralTieDef{}, false
	}
	tie := BilateralTieDef{
		FromISO3:     a,
		ToISO3:       b,
		BlocID:       blocs[0],
		BaseAffinity: 0.35,
		Era1960Mult:  0.8,
		Era1980Mult:  0.9,
		Era2000Mult:  1.0,
		Era2026Mult:  1.0,
	}
	switch {
	case slices.Contains(blocs, HistBlocNordic):
		tie.BaseAffinity = 0.75
		tie.FastTrackNaturalizationYrs = 2
	case slices.Contains(blocs, HistBlocEUEEA):
		tie.BaseAffinity = 0.65
	case slices.Contains(blocs, HistBlocGCC):
		tie.BaseAffinity = 0.60
	case slices.Contains(blocs, HistBlocIberoAmerica):
		tie.BaseAffinity = 0.45
		tie.LinguaFranca = "spa"
		if a == "ESP" || b == "ESP" {
			tie.FastTrackNaturalizationYrs = 2 // Spain 2-year Ibero-American fast-track citizenship
		}
	case slices.Contains(blocs, HistBlocLusophone):
		tie.BaseAffinity = 0.45
		tie.LinguaFranca = "por"
		if a == "PRT" || b == "PRT" {
			tie.FastTrackNaturalizationYrs = 3
		}
	case slices.Contains(blocs, HistBlocPostSoviet):
		tie.BaseAffinity = 0.25
		tie.LinguaFranca = "rus"
	case slices.Contains(blocs, HistBlocExYugoslav):
		tie.BaseAffinity = 0.20
		tie.LinguaFranca = "hbs"
	case slices.Contains(blocs, HistBlocASEAN):
		tie.BaseAffinity = 0.40
	case slices.Contains(blocs, HistBlocCommonwealth):
		tie.BaseAffinity = 0.30
		tie.LinguaFranca = "eng"
	case slices.Contains(blocs, HistBlocFrancophonie):
		tie.BaseAffinity = 0.30
		tie.LinguaFranca = "fra"
	}
	return tie, true
}

// SeedBilateralScarStrength scales static BilateralHistory affinity by the timeline's starting birth era year
// into [-1.0, +1.0] for seeding RelHistoricalScar graph edges at bootstrap.
func SeedBilateralScarStrength(isoA, isoB string, originYear int) (float64, bool) {
	tie, ok := LookupBilateralHistory(isoA, isoB)
	if !ok {
		return 0, false
	}
	mult := tie.Era2026Mult
	switch {
	case originYear > 0 && originYear < 1975:
		mult = tie.Era1960Mult
	case originYear >= 1975 && originYear < 1995:
		mult = tie.Era1980Mult
	case originYear >= 1995 && originYear < 2015:
		mult = tie.Era2000Mult
	}
	if mult == 0 {
		mult = 1.0
	}
	s := kernel.Clamp(tie.BaseAffinity*mult, -1.0, 1.0)
	if s > -0.05 && s < 0.05 {
		return 0, false
	}
	return s, true
}

// LookupRuntimeHistoricalScar returns the live RelHistoricalScar edge strength in [-1.0, +1.0] between two countries.
func LookupRuntimeHistoricalScar(ws *kernel.WorldState, countryA, countryB kernel.EntityID) float64 {
	if ws == nil || ws.Graph == nil || countryA == 0 || countryB == 0 || countryA == countryB {
		return 0
	}
	for _, rid := range ws.Graph.FindBetween(countryA, countryB, kernel.RelHistoricalScar) {
		if e := ws.Graph.Get(rid); e != nil {
			return kernel.Clamp(e.Strength, -1.0, 1.0)
		}
	}
	return 0
}

// EvaluateBilateralVisaBarrier reports whether a bilateral non-recognition or deep historical scar
// imposes a hard visa/border entry barrier or log-odds penalty.
func EvaluateBilateralVisaBarrier(ws *kernel.WorldState, fromCountryID, toCountryID kernel.EntityID, fromISO, toISO string) (blocked bool, logOddsDelta float64) {
	tie, hasTie := LookupBilateralHistory(fromISO, toISO)
	scar := LookupRuntimeHistoricalScar(ws, fromCountryID, toCountryID)
	if hasTie && tie.NonRecognition && scar <= -0.60 {
		return true, -3.0
	}
	if hasTie && tie.VisaBarrier && scar <= -0.50 {
		return false, -1.35
	}
	if scar < -0.25 {
		return false, scar * 1.1
	}
	if scar > 0.25 {
		return false, scar * 0.65
	}
	return false, 0
}

// EvaluateDefenseClearancePenalty computes defense/diplomatic security clearance friction in [0.0, 0.90]
// from an actor's citizenships/heritage against hostISO3.
func EvaluateDefenseClearancePenalty(ws *kernel.WorldState, hostCountryID kernel.EntityID, hostISO3 string, actorCitizenships []string, countryIDByISO map[string]kernel.EntityID) float64 {
	host := strings.ToUpper(strings.TrimSpace(hostISO3))
	if host == "" {
		return 0
	}
	worst := 0.0
	for _, cit := range actorCitizenships {
		c := strings.ToUpper(strings.TrimSpace(cit))
		if c == "" || c == host {
			continue
		}
		if tie, ok := LookupBilateralHistory(c, host); ok && tie.ClearanceFriction > worst {
			worst = tie.ClearanceFriction
		}
		if cid := countryIDByISO[c]; cid != 0 && hostCountryID != 0 {
			scar := LookupRuntimeHistoricalScar(ws, cid, hostCountryID)
			if scar < -0.35 {
				pen := -scar * 0.85
				if pen > worst {
					worst = pen
				}
			}
		}
	}
	return kernel.Clamp(worst, 0, 0.90)
}

// AncestryRepatriationProfile defines statutory Jus Sanguinis ancestry repatriation eligibility (>= 25% HeritageShare).
type AncestryRepatriationProfile struct {
	TargetISO3           string
	AcceptedEthnicities  []string
	MinHeritageShareFrac float64 // default 0.25 (2500 bps)
	FilingFeeUSD         kernel.Amount
	GrantsImmediatePR    bool
}

var ancestryRepatriationProfiles = map[string]AncestryRepatriationProfile{
	"ISR": {TargetISO3: "ISR", AcceptedEthnicities: []string{"ashkenazi_jewish", "mizrahi_jewish", "sephardic_jewish", "israeli_jewish", "jewish"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 15_000, GrantsImmediatePR: true},
	"DEU": {TargetISO3: "DEU", AcceptedEthnicities: []string{"german", "deu_german", "volga_german"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 25_000, GrantsImmediatePR: true},
	"POL": {TargetISO3: "POL", AcceptedEthnicities: []string{"polish", "pol_polish"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 20_000, GrantsImmediatePR: true},
	"HUN": {TargetISO3: "HUN", AcceptedEthnicities: []string{"hungarian", "hun_magyar", "magyar"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 20_000, GrantsImmediatePR: true},
	"ITA": {TargetISO3: "ITA", AcceptedEthnicities: []string{"italian", "ita_north", "ita_south", "ita_italian"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 35_000, GrantsImmediatePR: true},
	"IRL": {TargetISO3: "IRL", AcceptedEthnicities: []string{"irish", "irl_irish"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 30_000, GrantsImmediatePR: true},
	"ESP": {TargetISO3: "ESP", AcceptedEthnicities: []string{"spanish", "esp_castilian", "esp_catalan", "esp_basque", "esp_galician", "sephardic_jewish"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 25_000, GrantsImmediatePR: true},
	"PRT": {TargetISO3: "PRT", AcceptedEthnicities: []string{"portuguese", "prt_portuguese", "sephardic_jewish"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 25_000, GrantsImmediatePR: true},
	"ARM": {TargetISO3: "ARM", AcceptedEthnicities: []string{"armenian", "arm_armenian"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 12_000, GrantsImmediatePR: true},
	"GRC": {TargetISO3: "GRC", AcceptedEthnicities: []string{"greek", "grc_greek", "pontic_greek"}, MinHeritageShareFrac: 0.25, FilingFeeUSD: 20_000, GrantsImmediatePR: true},
}

// EligibleForAncestryRepatriation checks whether pc holds >= 25% HeritageShare qualifying for Jus Sanguinis
// VisaAncestryRepatriation in targetISO3 (ISR/DEU/POL/HUN/ITA/IRL/ESP/PRT/ARM/GRC).
func EligibleForAncestryRepatriation(pc PersonComponent, targetISO3 string) (AncestryRepatriationProfile, float64, bool) {
	iso := strings.ToUpper(strings.TrimSpace(targetISO3))
	prof, ok := ancestryRepatriationProfiles[iso]
	if !ok {
		return AncestryRepatriationProfile{}, 0, false
	}
	minShare := prof.MinHeritageShareFrac
	if minShare <= 0 {
		minShare = 0.25
	}
	totalMatch := 0.0
	for _, share := range pc.Heritage {
		eth := strings.ToLower(strings.TrimSpace(share.EthnicityID))
		if eth == "" {
			continue
		}
		matched := false
		for _, acc := range prof.AcceptedEthnicities {
			if eth == acc || strings.Contains(eth, acc) {
				matched = true
				break
			}
		}
		if matched {
			totalMatch += float64(share.WeightBPS) / float64(HeritageTotalBPS)
		}
	}
	if totalMatch >= minShare {
		return prof, totalMatch, true
	}
	return prof, totalMatch, false
}

// AllAncestryRepatriationISO3s returns all supported Jus Sanguinis countries in sorted order.
func AllAncestryRepatriationISO3s() []string {
	out := make([]string, 0, len(ancestryRepatriationProfiles))
	for iso := range ancestryRepatriationProfiles {
		out = append(out, iso)
	}
	slices.Sort(out)
	return out
}

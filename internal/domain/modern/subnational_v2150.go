package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical settlement tiers (v2.15.0 E2).
const (
	SettlementMetro     = "metro"
	SettlementUrban     = "urban"
	SettlementPeriUrban = "peri_urban"
	SettlementRural     = "rural"
)

// Canonical structural SocialStratum values (zero innate attribute bias — strictly structural/affirmative-action quotas).
const (
	// India (NFHS-5 2019-21 / SRS)
	StratumINDGeneral = "general"
	StratumINDOBC     = "obc"
	StratumINDSC      = "sc"
	StratumINDST      = "st"
	// Nepal (NSO 2021)
	StratumNPLKhasArya = "khas_arya"
	StratumNPLJanajati = "janajati"
	StratumNPLMadhesi  = "madhesi"
	StratumNPLDalit    = "dalit"
	// South Africa (Stats SA 2022)
	StratumZAFBlackAfrican = "black_african"
	StratumZAFColoured     = "coloured"
	StratumZAFWhite        = "white"
	StratumZAFIndianAsian  = "indian_asian"
	// Brazil (IBGE Censo 2022)
	StratumBRAParda      = "parda"
	StratumBRABranca     = "branca"
	StratumBRAPreta      = "preta"
	StratumBRAIndigena   = "indigena"
	StratumBRAQuilombola = "quilombola"
)

// Canonical TraditionalLivelihoodID values (UNESCO ICH & national census grounded, zero innate bias).
const (
	LivelihoodJejuHaenyeo    = "jeju_haenyeo"
	LivelihoodSamiReindeer   = "sami_reindeer"
	LivelihoodMaasaiPastoral = "maasai_pastoral"
	LivelihoodInuitArctic    = "inuit_arctic"
	LivelihoodMongolMalchin  = "mongolian_malchin"
	LivelihoodAndeanAgro     = "andean_quechua_aymara"
	LivelihoodMayaMilpa      = "maya_milpa"
	LivelihoodMaoriKaitiaki  = "maori_kaitiakitanga"
	LivelihoodFirstNations   = "first_nations_metis"
	LivelihoodAdivasiForest  = "adivasi_forest"
)

// Canonical transnational diaspora networks wired via HeritageOverlap (zero innate bias).
const (
	DiasporaRoma     = "roma"
	DiasporaJewish   = "jewish"
	DiasporaArmenian = "armenian"
	DiasporaKurdish  = "kurdish"
	DiasporaAmazigh  = "amazigh"
)

// SubnationalCityProfile provides structural regional scalars grounded in primary national censuses/surveys
// (India NFHS-5/SRS, China NBS 2020, ABS 2021, Stats NZ 2023, IBGE 2022, Stats SA 2022, US Census, Rosstat, etc.).
type SubnationalCityProfile struct {
	AdminRegion    string
	SettlementTier string
	LEDeltaYears   float64 // structural regional life expectancy delta vs national average
	LiteracyMult   float64 // 1.0 = national average
	InformalMult   float64 // 1.0 = national average
}

// Curated city-level subnational overrides covering key regional disparities across 57+ countries.
var subnationalCityOverrides = map[string]SubnationalCityProfile{
	// India: Kerala (LE >75y, literacy ~96-99%) vs UP/Bihar (LE 64-66y) vs metros
	"modern:city:kochi":              {AdminRegion: "Kerala", SettlementTier: SettlementUrban, LEDeltaYears: +6.5, LiteracyMult: 1.28, InformalMult: 0.72},
	"modern:city:thiruvananthapuram": {AdminRegion: "Kerala", SettlementTier: SettlementUrban, LEDeltaYears: +6.5, LiteracyMult: 1.28, InformalMult: 0.72},
	"modern:city:lucknow":            {AdminRegion: "Uttar Pradesh", SettlementTier: SettlementUrban, LEDeltaYears: -4.2, LiteracyMult: 0.86, InformalMult: 1.22},
	"modern:city:patna":              {AdminRegion: "Bihar", SettlementTier: SettlementPeriUrban, LEDeltaYears: -4.8, LiteracyMult: 0.80, InformalMult: 1.30},
	"modern:city:mumbai":             {AdminRegion: "Maharashtra", SettlementTier: SettlementMetro, LEDeltaYears: +3.2, LiteracyMult: 1.18, InformalMult: 0.82},
	"modern:city:delhi":              {AdminRegion: "Delhi NCT", SettlementTier: SettlementMetro, LEDeltaYears: +2.8, LiteracyMult: 1.16, InformalMult: 0.84},
	"modern:city:bengaluru":          {AdminRegion: "Karnataka", SettlementTier: SettlementMetro, LEDeltaYears: +3.4, LiteracyMult: 1.20, InformalMult: 0.78},
	// China: Shanghai (LE ~84y) vs Tibet/Qinghai & Xinjiang/Uyghur (LE 70-75y)
	"modern:city:shanghai": {AdminRegion: "Shanghai", SettlementTier: SettlementMetro, LEDeltaYears: +5.2, LiteracyMult: 1.10, InformalMult: 0.65},
	"modern:city:beijing":  {AdminRegion: "Beijing", SettlementTier: SettlementMetro, LEDeltaYears: +4.6, LiteracyMult: 1.10, InformalMult: 0.68},
	"modern:city:shenzhen": {AdminRegion: "Guangdong", SettlementTier: SettlementMetro, LEDeltaYears: +4.2, LiteracyMult: 1.08, InformalMult: 0.72},
	"modern:city:lhasa":    {AdminRegion: "Tibet (Xizang)", SettlementTier: SettlementRural, LEDeltaYears: -6.5, LiteracyMult: 0.78, InformalMult: 1.45},
	"modern:city:xining":   {AdminRegion: "Qinghai", SettlementTier: SettlementPeriUrban, LEDeltaYears: -4.5, LiteracyMult: 0.86, InformalMult: 1.32},
	"modern:city:urumqi":   {AdminRegion: "Xinjiang", SettlementTier: SettlementUrban, LEDeltaYears: -3.5, LiteracyMult: 0.90, InformalMult: 1.25},
	// Japan: Tokyo vs Hokkaido (Ainu regional heritage)
	"modern:city:tokyo":   {AdminRegion: "Kanto", SettlementTier: SettlementMetro, LEDeltaYears: +0.6, LiteracyMult: 1.02, InformalMult: 0.85},
	"modern:city:sapporo": {AdminRegion: "Hokkaido", SettlementTier: SettlementUrban, LEDeltaYears: -0.6, LiteracyMult: 1.00, InformalMult: 1.05},
	// Taiwan: Taipei vs Eastern/Indigenous counties
	"modern:city:taipei":  {AdminRegion: "Northern Taiwan", SettlementTier: SettlementMetro, LEDeltaYears: +2.0, LiteracyMult: 1.04, InformalMult: 0.85},
	"modern:city:hualien": {AdminRegion: "Eastern Taiwan", SettlementTier: SettlementRural, LEDeltaYears: -3.5, LiteracyMult: 0.94, InformalMult: 1.25},
	// Australia: Sydney/Melbourne vs Northern Territory / Regional
	"modern:city:sydney": {AdminRegion: "New South Wales", SettlementTier: SettlementMetro, LEDeltaYears: +1.0, LiteracyMult: 1.02, InformalMult: 0.90},
	"modern:city:darwin": {AdminRegion: "Northern Territory", SettlementTier: SettlementPeriUrban, LEDeltaYears: -4.0, LiteracyMult: 0.92, InformalMult: 1.22},
	// Brazil: Sao Paulo vs North/Northeast
	"modern:city:sao_paulo": {AdminRegion: "Sao Paulo", SettlementTier: SettlementMetro, LEDeltaYears: +3.0, LiteracyMult: 1.08, InformalMult: 0.75},
	"modern:city:salvador":  {AdminRegion: "Bahia", SettlementTier: SettlementUrban, LEDeltaYears: -1.8, LiteracyMult: 0.93, InformalMult: 1.20},
	"modern:city:manaus":    {AdminRegion: "Amazonas", SettlementTier: SettlementPeriUrban, LEDeltaYears: -2.8, LiteracyMult: 0.90, InformalMult: 1.28},
	// South Africa: Western Cape / Gauteng vs rural Eastern Cape / Limpopo
	"modern:city:cape_town":    {AdminRegion: "Western Cape", SettlementTier: SettlementMetro, LEDeltaYears: +3.2, LiteracyMult: 1.08, InformalMult: 0.78},
	"modern:city:johannesburg": {AdminRegion: "Gauteng", SettlementTier: SettlementMetro, LEDeltaYears: +1.8, LiteracyMult: 1.05, InformalMult: 0.85},
	// Korea: Seoul vs Jeju
	"modern:city:seoul": {AdminRegion: "Seoul Capital Area", SettlementTier: SettlementMetro, LEDeltaYears: +1.0, LiteracyMult: 1.02, InformalMult: 0.88},
	"modern:city:jeju":  {AdminRegion: "Jeju Special Self-Governing", SettlementTier: SettlementRural, LEDeltaYears: +0.8, LiteracyMult: 0.98, InformalMult: 1.15},
	// Nordic / Arctic / Russia / Canada / Andes / East Africa / Mongolia
	"modern:city:tromso":         {AdminRegion: "Troms (Sapmi)", SettlementTier: SettlementRural, LEDeltaYears: -0.4, LiteracyMult: 1.00, InformalMult: 1.05},
	"modern:city:moscow":         {AdminRegion: "Moscow Federal City", SettlementTier: SettlementMetro, LEDeltaYears: +5.0, LiteracyMult: 1.06, InformalMult: 0.70},
	"modern:city:yakutsk":        {AdminRegion: "Sakha Republic", SettlementTier: SettlementPeriUrban, LEDeltaYears: -2.2, LiteracyMult: 0.98, InformalMult: 1.15},
	"modern:city:ulaanbaatar":    {AdminRegion: "Ulaanbaatar / Steppe", SettlementTier: SettlementUrban, LEDeltaYears: +1.0, LiteracyMult: 1.02, InformalMult: 0.92},
	"modern:city:nairobi":        {AdminRegion: "Nairobi Metro", SettlementTier: SettlementMetro, LEDeltaYears: +2.2, LiteracyMult: 1.12, InformalMult: 0.82},
	"modern:city:lima":           {AdminRegion: "Lima Metro", SettlementTier: SettlementMetro, LEDeltaYears: +2.5, LiteracyMult: 1.08, InformalMult: 0.80},
	"modern:city:cusco":          {AdminRegion: "Cusco (Andes)", SettlementTier: SettlementRural, LEDeltaYears: -3.2, LiteracyMult: 0.88, InformalMult: 1.30},
	"modern:city:la_paz":         {AdminRegion: "La Paz / Altiplano", SettlementTier: SettlementUrban, LEDeltaYears: -1.5, LiteracyMult: 0.94, InformalMult: 1.18},
	"modern:city:guatemala_city": {AdminRegion: "Guatemala Dept", SettlementTier: SettlementMetro, LEDeltaYears: +2.0, LiteracyMult: 1.10, InformalMult: 0.85},
	"modern:city:auckland":       {AdminRegion: "Auckland", SettlementTier: SettlementMetro, LEDeltaYears: +1.0, LiteracyMult: 1.02, InformalMult: 0.90},
	"modern:city:kathmandu":      {AdminRegion: "Bagmati Province", SettlementTier: SettlementUrban, LEDeltaYears: +3.0, LiteracyMult: 1.15, InformalMult: 0.80},
	"modern:city:lagos":          {AdminRegion: "Lagos State", SettlementTier: SettlementMetro, LEDeltaYears: +3.5, LiteracyMult: 1.22, InformalMult: 0.82},
	"modern:city:kano":           {AdminRegion: "Kano State", SettlementTier: SettlementPeriUrban, LEDeltaYears: -3.0, LiteracyMult: 0.78, InformalMult: 1.28},
}

// ResolveSubnationalCityProfile derives deterministic structural subnational attributes for any city.
func ResolveSubnationalCityProfile(cityDefID, iso3 string, pop int64) SubnationalCityProfile {
	key := strings.ToLower(strings.TrimSpace(cityDefID))
	if prof, ok := subnationalCityOverrides[key]; ok {
		return prof
	}
	var tier string
	var leDelta, litMult, infMult float64
	switch {
	case pop >= 3_000_000:
		tier = SettlementMetro
		leDelta = +1.4
		litMult = 1.06
		infMult = 0.85
	case pop >= 500_000:
		tier = SettlementUrban
		leDelta = +0.4
		litMult = 1.02
		infMult = 0.95
	case pop >= 100_000:
		tier = SettlementPeriUrban
		leDelta = -0.6
		litMult = 0.96
		infMult = 1.10
	default:
		tier = SettlementRural
		leDelta = -1.8
		litMult = 0.90
		infMult = 1.25
	}
	region := strings.ToUpper(strings.TrimSpace(iso3)) + " " + tier
	return SubnationalCityProfile{
		AdminRegion:    region,
		SettlementTier: tier,
		LEDeltaYears:   leDelta,
		LiteracyMult:   litMult,
		InformalMult:   infMult,
	}
}

// SubnationalStructuralLEDelta returns the structural life-expectancy delta (years) combining regional city tier
// and documented indigenous/structural cohort gaps (e.g., ABS 2021 Australia Indigenous LE gap -8.1..-8.8y).
// Strictly models structural health/infrastructure access, never innate biological bias.
func SubnationalStructuralLEDelta(city CityComponent, pc PersonComponent, iso3 string) float64 {
	delta := city.SubnationalLEDeltaYears
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if u == "AUS" && (HeritageOverlap(pc.Heritage, "aboriginal_australian") >= 0.25 || HeritageOverlap(pc.Heritage, "indigenous_australian") >= 0.25) {
		delta -= 8.4 // ABS 2020-2022 Life Tables for Aboriginal and Torres Strait Islander Australians
	}
	if u == "TWN" && HeritageOverlap(pc.Heritage, "taiwanese_indigenous") >= 0.25 {
		delta -= 4.2 // Taiwan MOI Indigenous life expectancy gap
	}
	return delta
}

type weightedStratum struct {
	id     string
	weight float64
}

// SampleSocialStratum deterministically assigns an optional structural SocialStratum for countries with
// documented statutory social strata / affirmative-action frameworks (IND, NPL, ZAF, BRA).
func SampleSocialStratum(iso3, adminRegion string, rng *kernel.RNG) string {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	reg := strings.ToLower(strings.TrimSpace(adminRegion))
	var dist []weightedStratum
	switch u {
	case "IND":
		// NFHS-5 (2019-21) national/state-weighted distributions
		switch {
		case strings.Contains(reg, "kerala"):
			dist = []weightedStratum{{StratumINDGeneral, 0.30}, {StratumINDOBC, 0.58}, {StratumINDSC, 0.10}, {StratumINDST, 0.02}}
		case strings.Contains(reg, "uttar pradesh"), strings.Contains(reg, "bihar"):
			dist = []weightedStratum{{StratumINDGeneral, 0.20}, {StratumINDOBC, 0.54}, {StratumINDSC, 0.23}, {StratumINDST, 0.03}}
		default:
			dist = []weightedStratum{{StratumINDGeneral, 0.28}, {StratumINDOBC, 0.43}, {StratumINDSC, 0.20}, {StratumINDST, 0.09}}
		}
	case "NPL":
		// Nepal NSO 2021 Census
		dist = []weightedStratum{{StratumNPLKhasArya, 0.30}, {StratumNPLJanajati, 0.36}, {StratumNPLMadhesi, 0.20}, {StratumNPLDalit, 0.14}}
	case "ZAF":
		// Stats SA Census 2022
		if strings.Contains(reg, "western cape") {
			dist = []weightedStratum{{StratumZAFColoured, 0.42}, {StratumZAFBlackAfrican, 0.39}, {StratumZAFWhite, 0.16}, {StratumZAFIndianAsian, 0.03}}
		} else {
			dist = []weightedStratum{{StratumZAFBlackAfrican, 0.814}, {StratumZAFColoured, 0.082}, {StratumZAFWhite, 0.073}, {StratumZAFIndianAsian, 0.031}}
		}
	case "BRA":
		// IBGE Censo 2022
		if strings.Contains(reg, "sao paulo") {
			dist = []weightedStratum{{StratumBRABranca, 0.57}, {StratumBRAParda, 0.34}, {StratumBRAPreta, 0.08}, {StratumBRAIndigena, 0.005}, {StratumBRAQuilombola, 0.005}}
		} else {
			dist = []weightedStratum{{StratumBRAParda, 0.453}, {StratumBRABranca, 0.435}, {StratumBRAPreta, 0.102}, {StratumBRAIndigena, 0.006}, {StratumBRAQuilombola, 0.004}}
		}
	case "CHN":
		// China NBS 2020 Hukou registration split (rural vs urban household registration).
		if strings.Contains(reg, "shanghai") || strings.Contains(reg, "beijing") {
			dist = []weightedStratum{{StratumCHNHukouUrban, 0.72}, {StratumCHNHukouRural, 0.28}}
		} else if strings.Contains(reg, "tibet") || strings.Contains(reg, "qinghai") || strings.Contains(reg, "rural") {
			dist = []weightedStratum{{StratumCHNHukouRural, 0.72}, {StratumCHNHukouUrban, 0.28}}
		} else {
			dist = []weightedStratum{{StratumCHNHukouRural, 0.52}, {StratumCHNHukouUrban, 0.48}}
		}
	default:
		return ""
	}
	if rng == nil {
		return dist[0].id
	}
	roll := rng.Float64()
	acc := 0.0
	for _, item := range dist {
		acc += item.weight
		if roll < acc {
			return item.id
		}
	}
	return dist[len(dist)-1].id
}

// AffirmativeActionQuotaLogBonus returns structural admission/civil-service quota log-odds adjustments
// for statutory affirmative-action policies (India Reservation for OBC/SC/ST, Brazil Lei de Cotas public universities,
// South Africa BEE civil/corporate inclusion). Returns 0 outside statutory regimes.
func AffirmativeActionQuotaLogBonus(iso3, stratum, contextKind string) float64 {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	s := strings.ToLower(strings.TrimSpace(stratum))
	ctx := strings.ToLower(strings.TrimSpace(contextKind)) // "public_uni" | "civil_service"
	switch u {
	case "IND":
		if ctx == "public_uni" || ctx == "civil_service" {
			switch s {
			case StratumINDOBC:
				return 0.22 // 27% Central OBC reservation
			case StratumINDSC:
				return 0.32 // 15% SC reservation
			case StratumINDST:
				return 0.36 // 7.5% ST reservation
			}
		}
	case "BRA":
		if ctx == "public_uni" {
			switch s {
			case StratumBRAPreta, StratumBRAParda, StratumBRAIndigena, StratumBRAQuilombola:
				return 0.30 // Lei de Cotas (Law 12.711 / 2023 renewal)
			}
		}
	case "ZAF":
		if ctx == "civil_service" {
			switch s {
			case StratumZAFBlackAfrican, StratumZAFColoured, StratumZAFIndianAsian:
				return 0.20 // B-BBEE employment equity
			}
		}
	}
	return 0
}

// TraditionalLivelihoodDef describes a documented traditional/indigenous livelihood cohort (zero innate stat bias).
type TraditionalLivelihoodDef struct {
	ID              string
	Countries       []string
	SettlementTiers []string
	HeritageHints   []string
	ClimateRiskKind string // e.g. "dzud", "arctic_thaw", "drought_heat", "marine_warming"
	BaseAssignProb  float64
}

var traditionalLivelihoods = []TraditionalLivelihoodDef{
	{ID: LivelihoodJejuHaenyeo, Countries: []string{"KOR"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"korean", "jeju"}, ClimateRiskKind: "marine_warming", BaseAssignProb: 0.14},
	{ID: LivelihoodSamiReindeer, Countries: []string{"NOR", "SWE", "FIN"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"sami"}, ClimateRiskKind: "arctic_thaw", BaseAssignProb: 0.25},
	{ID: LivelihoodMaasaiPastoral, Countries: []string{"KEN", "TZA"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"maasai"}, ClimateRiskKind: "drought_heat", BaseAssignProb: 0.30},
	{ID: LivelihoodInuitArctic, Countries: []string{"CAN", "GRL", "USA"}, SettlementTiers: []string{SettlementRural}, HeritageHints: []string{"inuit", "arctic"}, ClimateRiskKind: "arctic_thaw", BaseAssignProb: 0.35},
	{ID: LivelihoodMongolMalchin, Countries: []string{"MNG"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban, SettlementUrban}, HeritageHints: []string{"mongol", "khalkha"}, ClimateRiskKind: "dzud", BaseAssignProb: 0.28},
	{ID: LivelihoodAndeanAgro, Countries: []string{"PER", "BOL"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"quechua", "aymara"}, ClimateRiskKind: "drought_heat", BaseAssignProb: 0.32},
	{ID: LivelihoodMayaMilpa, Countries: []string{"GTM", "MEX"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"maya", "indigenous"}, ClimateRiskKind: "drought_heat", BaseAssignProb: 0.24},
	{ID: LivelihoodMaoriKaitiaki, Countries: []string{"NZL"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban, SettlementUrban}, HeritageHints: []string{"maori"}, ClimateRiskKind: "cyclone", BaseAssignProb: 0.18},
	{ID: LivelihoodFirstNations, Countries: []string{"CAN"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"first_nations", "metis", "indigenous"}, ClimateRiskKind: "wildfire", BaseAssignProb: 0.25},
	{ID: LivelihoodAdivasiForest, Countries: []string{"IND"}, SettlementTiers: []string{SettlementRural, SettlementPeriUrban}, HeritageHints: []string{"adivasi", "gond", "bhil", "santhal"}, ClimateRiskKind: "drought_heat", BaseAssignProb: 0.30},
}

// SampleTraditionalLivelihood deterministically checks if a character born in a matching country/tier/heritage
// inherits a traditional livelihood cohort.
func SampleTraditionalLivelihood(iso3, settlementTier, stratum string, heritage []HeritageShare, rng *kernel.RNG) string {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	for _, def := range traditionalLivelihoods {
		if !slices.Contains(def.Countries, u) {
			continue
		}
		if len(def.SettlementTiers) > 0 && settlementTier != "" && !slices.Contains(def.SettlementTiers, settlementTier) {
			continue
		}
		prob := def.BaseAssignProb
		herMatch := false
		for _, h := range heritage {
			el := strings.ToLower(h.EthnicityID)
			for _, hint := range def.HeritageHints {
				if strings.Contains(el, hint) && h.WeightBPS >= 2500 {
					herMatch = true
					break
				}
			}
		}
		if def.ID == LivelihoodAdivasiForest && stratum == StratumINDST {
			herMatch = true
		}
		if herMatch {
			prob = kernel.Clamp(prob*1.8, 0.15, 0.65)
		} else if settlementTier != SettlementRural && u != "MNG" {
			continue
		} else {
			prob *= 0.25
		}
		if rng != nil && rng.Float64() < prob {
			return def.ID
		}
	}
	return ""
}

// LookupTraditionalLivelihood returns metadata for a TraditionalLivelihoodID.
func LookupTraditionalLivelihood(id string) (TraditionalLivelihoodDef, bool) {
	for _, def := range traditionalLivelihoods {
		if def.ID == id {
			return def, true
		}
	}
	return TraditionalLivelihoodDef{}, false
}

// NormalizeTraditionalLivelihood canonicalizes a raw traditional livelihood ID or common alias
// to a valid Livelihood* constant, returning "" for unknown/empty values (V2232).
func NormalizeTraditionalLivelihood(raw string) string {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if norm == "" {
		return ""
	}
	if _, ok := LookupTraditionalLivelihood(norm); ok {
		return norm
	}
	aliases := map[string]string{
		"jeju":                  LivelihoodJejuHaenyeo,
		"haenyeo":               LivelihoodJejuHaenyeo,
		"sami":                  LivelihoodSamiReindeer,
		"sami_reindeer_herding": LivelihoodSamiReindeer,
		"reindeer_herder":       LivelihoodSamiReindeer,
		"maasai":                LivelihoodMaasaiPastoral,
		"maasai_pastoralist":    LivelihoodMaasaiPastoral,
		"inuit":                 LivelihoodInuitArctic,
		"inuit_subsistence":     LivelihoodInuitArctic,
		"malchin":               LivelihoodMongolMalchin,
		"mongol_malchin":        LivelihoodMongolMalchin,
		"andean":                LivelihoodAndeanAgro,
		"quechua":               LivelihoodAndeanAgro,
		"aymara":                LivelihoodAndeanAgro,
		"andean_agro":           LivelihoodAndeanAgro,
		"maya":                  LivelihoodMayaMilpa,
		"milpa":                 LivelihoodMayaMilpa,
		"maori":                 LivelihoodMaoriKaitiaki,
		"kaitiakitanga":         LivelihoodMaoriKaitiaki,
		"first_nations":         LivelihoodFirstNations,
		"metis":                 LivelihoodFirstNations,
		"adivasi":               LivelihoodAdivasiForest,
	}
	if canon, ok := aliases[norm]; ok {
		return canon
	}
	return ""
}

// MatchingDiasporaNetworks wires HeritageOverlap (>= 0.25) to transnational Roma, Jewish, Armenian, Kurdish,
// and Amazigh mutual-aid and language-preservation networks (zero innate stat bias).
func MatchingDiasporaNetworks(heritage []HeritageShare) []string {
	type netSpec struct {
		id       string
		ethHints []string
	}
	specs := []netSpec{
		{DiasporaRoma, []string{"roma", "romani", "sinti"}},
		{DiasporaJewish, []string{"jewish", "ashkenazi", "sephardic", "mizrahi"}},
		{DiasporaArmenian, []string{"armenian"}},
		{DiasporaKurdish, []string{"kurdish", "kurd"}},
		{DiasporaAmazigh, []string{"amazigh", "berber", "kabyle", "tuareg"}},
	}
	var out []string
	for _, sp := range specs {
		share := 0.0
		for _, h := range heritage {
			el := strings.ToLower(h.EthnicityID)
			// Direct HeritageOverlap check for exact ID + substring family match.
			if ov := HeritageOverlap(heritage, sp.id); ov >= 0.25 {
				share = ov
				break
			}
			for _, hint := range sp.ethHints {
				if strings.Contains(el, hint) {
					share += float64(h.WeightBPS) / float64(HeritageTotalBPS)
					break
				}
			}
		}
		if share >= 0.25 {
			out = append(out, sp.id)
		}
	}
	return out
}

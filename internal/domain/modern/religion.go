package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// ReligionID identifies one of the 12 canonical macro religious/worldview affiliations (RELIGION_BELIEF_SPEC §1.1).
type ReligionID string

const (
	ReligionCatholic       ReligionID = "catholic"
	ReligionProtestant     ReligionID = "protestant"
	ReligionOrthodox       ReligionID = "orthodox"
	ReligionSunniIslam     ReligionID = "sunni_islam"
	ReligionShiaIslam      ReligionID = "shia_islam"
	ReligionHindu          ReligionID = "hindu"
	ReligionBuddhist       ReligionID = "buddhist"
	ReligionJewish         ReligionID = "jewish"
	ReligionSikh           ReligionID = "sikh"
	ReligionShintoFolk     ReligionID = "shinto_folk"
	ReligionIndigenousTrad ReligionID = "indigenous_traditional"
	ReligionUnaffiliated   ReligionID = "unaffiliated"
)

// ReligiosityLevel separates nominal cultural affiliation from active behavioral observance (§1.2).
type ReligiosityLevel string

const (
	ReligiositySecular   ReligiosityLevel = "secular"
	ReligiosityCultural  ReligiosityLevel = "cultural"
	ReligiosityObservant ReligiosityLevel = "observant"
	ReligiosityDevout    ReligiosityLevel = "devout"
)

// Storylet IDs for v0.13.1 identity, law exposure, and worldview crossroads.
const (
	StoryletBeliefWorldviewCrossroads       = "belief_worldview_crossroads"
	StoryletFamilyBeliefConversation        = "family_belief_conversation"
	StoryletRomanceInterfaithMarriage       = "romance_interfaith_marriage"
	StoryletIdentityExpressionCitation      = "identity_expression_citation"
	StoryletIdentityPoliceInvestigationWarn = "identity_police_investigation_warning"
)

// ChurchTaxBase classifies statutory public-law church tax assessment bases (§3.4A).
type ChurchTaxBase uint8

const (
	ChurchTaxNone          ChurchTaxBase = iota
	ChurchTaxOfPIT                       // DEU: 8% or 9% of assessed PIT
	ChurchTaxOfGross                     // AUT, CHE, FIN, SWE, DNK: bps of gross income
	ChurchTaxAllocatedOnly               // ISL: 0% extra surcharge
)

type ReligionWeight struct {
	ID  ReligionID `yaml:"id" json:"id"`
	Bps uint16     `yaml:"bps" json:"bps"` // sums strictly to 10_000
}

type ReligiosityDist struct {
	SecularBps   uint16 `yaml:"secular_bps" json:"secular_bps"`
	CulturalBps  uint16 `yaml:"cultural_bps" json:"cultural_bps"`
	ObservantBps uint16 `yaml:"observant_bps" json:"observant_bps"`
	DevoutBps    uint16 `yaml:"devout_bps" json:"devout_bps"` // sums strictly to 10_000
}

type ChurchTaxRule struct {
	CountryISO3    string        `yaml:"country_iso3" json:"country_iso3"`
	Base           ChurchTaxBase `yaml:"base" json:"base"`
	RateBps        uint16        `yaml:"rate_bps" json:"rate_bps"`
	AltRateBps     uint16        `yaml:"alt_rate_bps,omitempty" json:"alt_rate_bps"`
	AltCitySlugs   []string      `yaml:"alt_city_slugs,omitempty" json:"alt_city_slugs,omitempty"`
	TaxedReligions []ReligionID  `yaml:"taxed_religions" json:"taxed_religions"`
	ExitFeeUSD     kernel.Amount `yaml:"exit_fee_usd,omitempty" json:"exit_fee_usd"` // real USD minor units (e.g. 3300 = $33)
	LocaleNameKey  string        `yaml:"locale_name_key" json:"locale_name_key"`
}

type CountryReligionProfile struct {
	ISO3               string           `yaml:"iso3" json:"iso3"`
	Affiliations       []ReligionWeight `yaml:"affiliations" json:"affiliations"`
	Religiosity        ReligiosityDist  `yaml:"religiosity" json:"religiosity"`
	InterfaithRateBps  uint16           `yaml:"interfaith_rate_bps" json:"interfaith_rate_bps"`
	YouthSwitchBps     uint16           `yaml:"youth_switch_bps" json:"youth_switch_bps"`
	PluralPersonalLaw  bool             `yaml:"plural_personal_law,omitempty" json:"plural_personal_law,omitempty"`
	CivilInterfaithBar bool             `yaml:"civil_interfaith_bar,omitempty" json:"civil_interfaith_bar,omitempty"`
	ChurchTax          *ChurchTaxRule   `yaml:"church_tax,omitempty" json:"church_tax,omitempty"`
}

var allReligionsList = []ReligionID{
	ReligionCatholic, ReligionProtestant, ReligionOrthodox,
	ReligionSunniIslam, ReligionShiaIslam, ReligionHindu,
	ReligionBuddhist, ReligionJewish, ReligionSikh,
	ReligionShintoFolk, ReligionIndigenousTrad, ReligionUnaffiliated,
}

// AllCanonicalReligions returns the 12 canonical macro affiliations in deterministic order.
func AllCanonicalReligions() []ReligionID {
	out := make([]ReligionID, len(allReligionsList))
	copy(out, allReligionsList)
	return out
}

// CountryReligionProfileFor returns the YAML-hydrated country affiliation and religiosity profile.
func CountryReligionProfileFor(iso3 string) (CountryReligionProfile, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	if snap := religionRegistry.Load(); snap != nil {
		p, ok := snap.profiles[code]
		return p, ok
	}
	return CountryReligionProfile{}, false
}

// AllReligionProfileISO3s returns all ISO3 codes covered by the hydrated religion registry in sorted order.
func AllReligionProfileISO3s() []string {
	if snap := religionRegistry.Load(); snap != nil {
		return slices.Clone(snap.isoList)
	}
	return nil
}

// HeritageReligionConditionalRow represents one heritage-conditioned religion table entry.
type HeritageReligionConditionalRow struct {
	ISO3        string
	EthnicityID string
	Weights     []ReligionWeight
}

// AllHeritageReligionConditionals returns all heritage_religion_conditionals sorted by (ISO3, EthnicityID).
func AllHeritageReligionConditionals() []HeritageReligionConditionalRow {
	snap := religionRegistry.Load()
	if snap == nil {
		return nil
	}
	out := make([]HeritageReligionConditionalRow, 0, len(snap.heritage))
	for k, w := range snap.heritage {
		iso, eth, ok := strings.Cut(k, ":")
		if !ok {
			continue
		}
		out = append(out, HeritageReligionConditionalRow{
			ISO3:        iso,
			EthnicityID: eth,
			Weights:     slices.Clone(w),
		})
	}
	slices.SortFunc(out, func(a, b HeritageReligionConditionalRow) int {
		if c := strings.Compare(a.ISO3, b.ISO3); c != 0 {
			return c
		}
		return strings.Compare(a.EthnicityID, b.EthnicityID)
	})
	return out
}

func drawReligionWeight(rng *kernel.RNG, weights []ReligionWeight) ReligionID {
	if len(weights) == 0 {
		return ReligionUnaffiliated
	}
	total := 0
	for _, w := range weights {
		total += int(w.Bps)
	}
	if total <= 0 {
		return weights[0].ID
	}
	pick := rng.IntN(total)
	cum := 0
	for _, w := range weights {
		cum += int(w.Bps)
		if pick < cum {
			return w.ID
		}
	}
	return weights[len(weights)-1].ID
}

func conditionalReligiosity(rng *kernel.RNG, rel ReligionID, unafShare float64, dist ReligiosityDist) ReligiosityLevel {
	sec := float64(dist.SecularBps) / 10000.0
	cul := float64(dist.CulturalBps) / 10000.0
	obs := float64(dist.ObservantBps) / 10000.0
	dev := float64(dist.DevoutBps) / 10000.0

	qSec := 0.82
	if unafShare > 0.001 {
		qSec = math.Min(0.82, sec/unafShare)
	}
	if rel == ReligionUnaffiliated {
		if rng.Float64() < qSec {
			return ReligiositySecular
		}
		return ReligiosityCultural
	}
	rSec := math.Max(0, sec-unafShare*qSec)
	rCul := math.Max(0, cul-unafShare*(1.0-qSec))
	sum := rSec + rCul + obs + dev
	if sum <= 0 {
		return ReligiosityCultural
	}
	roll := rng.Float64() * sum
	if roll < rSec {
		return ReligiositySecular
	}
	if roll < rSec+rCul {
		return ReligiosityCultural
	}
	if roll < rSec+rCul+obs {
		return ReligiosityObservant
	}
	return ReligiosityDevout
}

// SampleBirthReligion executes conditional two-step sampling guaranteeing unaffiliated never rolls observant/devout.
func SampleBirthReligion(rng *kernel.RNG, iso3, cityDefID, heritageID string) (ReligionID, ReligiosityLevel) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	prof, ok := CountryReligionProfileFor(code)
	if !ok {
		return ReligionUnaffiliated, ReligiositySecular
	}
	aff := prof.Affiliations
	if snap := religionRegistry.Load(); snap != nil {
		if heritageID != "" {
			if hWeights, okH := snap.heritage[code+":"+heritageID]; okH && len(hWeights) > 0 {
				aff = hWeights
			} else if cityDefID != "" {
				if cWeights, okC := snap.city[cityDefID]; okC && len(cWeights) > 0 {
					aff = cWeights
				}
			}
		} else if cityDefID != "" {
			if cWeights, okC := snap.city[cityDefID]; okC && len(cWeights) > 0 {
				aff = cWeights
			}
		}
	}

	rel := drawReligionWeight(rng, aff)
	unafShare := 0.0
	for _, w := range aff {
		if w.ID == ReligionUnaffiliated {
			unafShare += float64(w.Bps) / 10000.0
		}
	}
	relDist := prof.Religiosity
	if code == "ISR" && heritageID == "israeli_jewish" {
		relDist = ReligiosityDist{SecularBps: 4500, CulturalBps: 3300, ObservantBps: 1200, DevoutBps: 1000}
	}
	lvl := conditionalReligiosity(rng, rel, unafShare, relDist)
	if rel == ReligionUnaffiliated && (lvl == ReligiosityObservant || lvl == ReligiosityDevout) {
		lvl = ReligiosityCultural
	}
	return rel, lvl
}

func stepReligiosityLevel(lvl ReligiosityLevel, delta int) ReligiosityLevel {
	order := []ReligiosityLevel{ReligiositySecular, ReligiosityCultural, ReligiosityObservant, ReligiosityDevout}
	idx := 0
	for i, v := range order {
		if v == lvl {
			idx = i
			break
		}
	}
	idx += delta
	if idx < 0 {
		idx = 0
	}
	if idx >= len(order) {
		idx = len(order) - 1
	}
	return order[idx]
}

// SampleParentPairReligions generates correlated parent faith and observance pairs (§3.1A).
func SampleParentPairReligions(rng *kernel.RNG, iso3, cityDefID, motherHeritageID string) (r1, r2 ReligionID, o1, o2 ReligiosityLevel) {
	r1, o1 = SampleBirthReligion(rng, iso3, cityDefID, motherHeritageID)
	prof, ok := CountryReligionProfileFor(iso3)
	interfaithBase := 0.08
	if ok {
		interfaithBase = float64(prof.InterfaithRateBps) / 10000.0
	}
	mObs := 1.0
	switch o1 {
	case ReligiosityDevout:
		mObs = 0.35
	case ReligiosityObservant:
		mObs = 0.65
	case ReligiosityCultural:
		mObs = 1.20
	case ReligiositySecular:
		mObs = 1.50
	}
	pInter := clampApt(interfaithBase*mObs, 0.005, 0.65)
	if rng.Float64() >= pInter {
		r2 = r1
		roll := rng.Float64()
		switch {
		case roll < 0.60:
			o2 = o1
		case roll < 0.85:
			step := 1
			if rng.IntN(2) == 0 {
				step = -1
			}
			o2 = stepReligiosityLevel(o1, step)
		default:
			_, o2 = SampleBirthReligion(rng, iso3, cityDefID, motherHeritageID)
		}
	} else {
		for attempt := 0; attempt < 4; attempt++ {
			candR, candO := SampleBirthReligion(rng, iso3, cityDefID, "")
			if candR != r1 || attempt == 3 {
				r2, o2 = candR, candO
				break
			}
		}
	}
	if r1 == ReligionUnaffiliated && (o1 == ReligiosityObservant || o1 == ReligiosityDevout) {
		o1 = ReligiosityCultural
	}
	if r2 == ReligionUnaffiliated && (o2 == ReligiosityObservant || o2 == ReligiosityDevout) {
		o2 = ReligiosityCultural
	}
	return r1, r2, o1, o2
}

// InheritChildReligion deterministically derives childhood ReligionID & Religiosity from two parents.
func InheritChildReligion(rng *kernel.RNG, r1, r2 ReligionID, o1, o2 ReligiosityLevel) (ReligionID, ReligiosityLevel) {
	levelOrd := func(l ReligiosityLevel) int {
		switch l {
		case ReligiositySecular:
			return 0
		case ReligiosityCultural:
			return 1
		case ReligiosityObservant:
			return 2
		case ReligiosityDevout:
			return 3
		default:
			return 0
		}
	}
	avgLvl := []ReligiosityLevel{ReligiositySecular, ReligiosityCultural, ReligiosityObservant, ReligiosityDevout}[(levelOrd(o1)+levelOrd(o2)+1)/2]
	var childRel ReligionID
	if r1 == r2 {
		childRel = r1
	} else if levelOrd(o1) != levelOrd(o2) {
		domRel := r1
		if levelOrd(o2) > levelOrd(o1) {
			domRel = r2
		}
		if o1 == ReligiosityDevout || o2 == ReligiosityDevout || rng.Float64() < 0.75 {
			childRel = domRel
		} else {
			childRel = ReligionUnaffiliated
			avgLvl = ReligiositySecular
		}
	} else {
		if o1 == ReligiositySecular && o2 == ReligiositySecular {
			childRel = ReligionUnaffiliated
		} else if rng.IntN(2) == 0 {
			childRel = r1
		} else {
			childRel = r2
		}
	}
	if childRel == ReligionUnaffiliated && (avgLvl == ReligiosityObservant || avgLvl == ReligiosityDevout) {
		avgLvl = ReligiosityCultural
	}
	return childRel, avgLvl
}

// EvaluateBeliefCompatibility implements Factor 7 ([-18, +12]) in ComputeCompatibility (§3.2).
// Unset fields (legacy pre-v0.13.1 fixtures) return 0 so prior baselines stay intact.
func EvaluateBeliefCompatibility(aRel, bRel ReligionID, aObs, bObs ReligiosityLevel) int {
	if aRel == "" || bRel == "" {
		return 0
	}
	high := func(l ReligiosityLevel) bool {
		return l == ReligiosityObservant || l == ReligiosityDevout
	}
	if aRel == bRel {
		if high(aObs) && high(bObs) {
			return 12
		}
		if high(aObs) || high(bObs) {
			return 6
		}
		return 2
	}
	if !high(aObs) && !high(bObs) {
		return 0
	}
	if (aObs == ReligiosityDevout && bRel == ReligionUnaffiliated && bObs == ReligiositySecular) ||
		(bObs == ReligiosityDevout && aRel == ReligionUnaffiliated && aObs == ReligiositySecular) {
		return -16
	}
	if aObs == ReligiosityDevout && bObs == ReligiosityDevout {
		return -18
	}
	if high(aObs) && high(bObs) || (aObs == ReligiosityDevout || bObs == ReligiosityDevout) {
		return -12
	}
	return -4
}

// CongregationStressBuffer returns BW cost, monthly main drain, and stress attenuation within locked caps (§3.3A).
func CongregationStressBuffer(rel ReligionID, obs ReligiosityLevel) (bwCost int, mainDrain float64, bufferAtten float64) {
	if rel == "" || rel == ReligionUnaffiliated {
		return 0, 0, 0
	}
	switch obs {
	case ReligiosityObservant:
		return 3, 0.15, 0.05
	case ReligiosityDevout:
		return 3, 0.22, 0.08
	default:
		return 0, 0, 0
	}
}

// HabitAbstinenceLogOdds returns calibrated initiation log-odds deltas for smoking/alcohol/substance (§3.3B).
func HabitAbstinenceLogOdds(habitKind string, rel ReligionID, obs ReligiosityLevel) float64 {
	if rel == "" || obs == "" {
		return 0
	}
	idx := 0
	switch obs {
	case ReligiositySecular:
		return 0
	case ReligiosityCultural:
		idx = 1
	case ReligiosityObservant:
		idx = 2
	case ReligiosityDevout:
		idx = 3
	}
	if idx == 0 {
		return 0
	}
	type triad [4]float64
	alc := map[ReligionID]triad{
		ReligionSunniIslam:     {0, -0.45, -1.35, -2.40},
		ReligionShiaIslam:      {0, -0.45, -1.35, -2.40},
		ReligionSikh:           {0, -0.35, -1.35, -2.40},
		ReligionHindu:          {0, -0.25, -0.90, -1.50},
		ReligionBuddhist:       {0, -0.25, -0.90, -1.50},
		ReligionProtestant:     {0, -0.10, -0.55, -1.15},
		ReligionCatholic:       {0, 0, -0.35, -0.65},
		ReligionOrthodox:       {0, 0, -0.35, -0.65},
		ReligionJewish:         {0, 0, -0.35, -0.65},
		ReligionShintoFolk:     {0, 0, -0.15, -0.30},
		ReligionIndigenousTrad: {0, 0, -0.15, -0.30},
		ReligionUnaffiliated:   {0, 0, -0.15, -0.30},
	}
	smk := map[ReligionID]triad{
		ReligionSunniIslam:     {0, 0, -0.25, -0.50},
		ReligionShiaIslam:      {0, 0, -0.25, -0.50},
		ReligionSikh:           {0, -0.60, -1.80, -2.60},
		ReligionHindu:          {0, 0, -0.25, -0.50},
		ReligionBuddhist:       {0, 0, -0.25, -0.50},
		ReligionProtestant:     {0, 0, -0.30, -0.55},
		ReligionCatholic:       {0, 0, -0.25, -0.45},
		ReligionOrthodox:       {0, 0, -0.25, -0.45},
		ReligionJewish:         {0, 0, -0.25, -0.45},
		ReligionShintoFolk:     {0, 0, -0.15, -0.30},
		ReligionIndigenousTrad: {0, 0, -0.15, -0.30},
		ReligionUnaffiliated:   {0, 0, -0.15, -0.30},
	}
	sub := map[ReligionID]triad{
		ReligionSunniIslam:     {0, -0.20, -0.65, -1.10},
		ReligionShiaIslam:      {0, -0.20, -0.65, -1.10},
		ReligionSikh:           {0, -0.25, -0.70, -1.20},
		ReligionHindu:          {0, -0.15, -0.55, -1.00},
		ReligionBuddhist:       {0, -0.15, -0.55, -1.00},
		ReligionProtestant:     {0, -0.10, -0.55, -1.00},
		ReligionCatholic:       {0, -0.10, -0.55, -1.00},
		ReligionOrthodox:       {0, -0.10, -0.55, -1.00},
		ReligionJewish:         {0, -0.10, -0.55, -1.00},
		ReligionShintoFolk:     {0, 0, -0.35, -0.65},
		ReligionIndigenousTrad: {0, 0, -0.35, -0.65},
		ReligionUnaffiliated:   {0, 0, -0.35, -0.65},
	}
	switch habitKind {
	case HabitAlcohol:
		return alc[rel][idx]
	case HabitSmoking:
		return smk[rel][idx]
	case HabitSubstance:
		return sub[rel][idx]
	default:
		return 0
	}
}

// ComputeMonthlyChurchTax computes statutory church tax (100% 128-bit MulDiv, 0 if optOut or unset) (§3.4A).
func ComputeMonthlyChurchTax(iso3, cityDefID string, rel ReligionID, optOut bool, grossLocal, pitLocal kernel.Amount) kernel.Amount {
	if optOut || rel == "" || rel == ReligionUnaffiliated {
		return 0
	}
	code := strings.ToUpper(strings.TrimSpace(iso3))
	snap := religionRegistry.Load()
	if snap == nil {
		return 0
	}
	rule := snap.churchTax[code]
	if rule == nil || rule.Base == ChurchTaxNone || rule.Base == ChurchTaxAllocatedOnly {
		return 0
	}
	if !slices.Contains(rule.TaxedReligions, rel) {
		return 0
	}
	rateBps := rule.RateBps
	cityLower := strings.ToLower(strings.TrimSpace(cityDefID))
	for _, slug := range rule.AltCitySlugs {
		if strings.Contains(cityLower, slug) {
			rateBps = rule.AltRateBps
			break
		}
	}
	if rateBps == 0 {
		return 0
	}
	baseAmt := grossLocal
	if rule.Base == ChurchTaxOfPIT {
		baseAmt = pitLocal
	}
	if baseAmt <= 0 {
		return 0
	}
	tax, err := kernel.MulDiv(baseAmt, int64(rateBps), 10_000)
	if err != nil || tax <= 0 {
		return 0
	}
	return tax
}

// EffectiveForcedHeirshipForPerson applies pluralist personal-status & Gulf opt-out rules (§3.4C).
func EffectiveForcedHeirshipForPerson(iso3, baseHeirship string, civilWillOptOut bool, rel ReligionID) string {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	isMuslim := rel == ReligionSunniIslam || rel == ReligionShiaIslam
	switch code {
	case "ARE", "BHR", "QAT":
		if civilWillOptOut && !isMuslim {
			return "common_law_free"
		}
		if isMuslim {
			return "islamic_faraid"
		}
	case "SGP", "MYS", "IND":
		if isMuslim {
			return "islamic_faraid"
		}
		return "common_law_free"
	case "IDN":
		if isMuslim {
			return "islamic_faraid"
		}
		return "civil_law_forced"
	}
	return baseHeirship
}

// HasPersonalStatusDivorceException returns true for Muslim personal-law divorce access in PHL (PD 1083).
func HasPersonalStatusDivorceException(iso3 string, rel ReligionID) bool {
	return strings.ToUpper(strings.TrimSpace(iso3)) == "PHL" && (rel == ReligionSunniIslam || rel == ReligionShiaIslam)
}

// EnsurePersonReligion deterministically backfills ReligionID & Religiosity on legacy snapshots without mutating initialized actors.
func EnsurePersonReligion(seed uint64, pid kernel.EntityID, pc *PersonComponent, iso3, cityDefID string) bool {
	if pc == nil {
		return false
	}
	if pc.ReligionID != "" && pc.Religiosity != "" {
		return false
	}
	rng := kernel.SplitRNG(seed, "legacy_religion", pid, 0)
	r, l := SampleBirthReligion(rng, iso3, cityDefID, PrimaryEthnicity(pc.Heritage))
	if pc.ReligionID == "" {
		pc.ReligionID = string(r)
	}
	if pc.UpbringingReligionID == "" {
		pc.UpbringingReligionID = pc.ReligionID
	}
	if pc.Religiosity == "" {
		pc.Religiosity = string(l)
	}
	if pc.ReligionID == string(ReligionUnaffiliated) &&
		(pc.Religiosity == string(ReligiosityObservant) || pc.Religiosity == string(ReligiosityDevout)) {
		pc.Religiosity = string(ReligiosityCultural)
	}
	return true
}

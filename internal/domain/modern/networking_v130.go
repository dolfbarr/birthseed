package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Closed 5 Social Circle keys and 4 Priority Tiers.
const (
	CircleFamily  = "family"
	CirclePartner = "partner"
	CircleFriends = "friends"
	CircleWork    = "work"
	CircleUseful  = "useful"

	PrioOff  = "off"
	PrioLow  = "low"
	PrioNorm = "norm"
	PrioHigh = "high"

	PinHigh   = "pin_high"
	PinNormal = "pin_normal"
	PinLow    = "pin_low"

	MaxVIPPins                 = 16
	VIPPinBWCost               = 3
	MaxNonFamilyLivingContacts = 32
	MaxUnderworldB6aContacts   = 4
	MaxFixerContacts           = 2
	MaxSyndicateContacts       = 2

	CityHubGlobal     = 1
	CityHubMajorMetro = 2
	CityHubRegional   = 3
	CityHubLocal      = 4
)

// AllCircles lists canonical social circles in fixed display order.
var AllCircles = []string{CircleFamily, CirclePartner, CircleFriends, CircleWork, CircleUseful}

// Additional canonical Relation.Meta keys for v0.13.0 networking & social capital.
const (
	MetaFavor          = "favor"
	MetaInfluence      = "influence"
	MetaCityTier       = "city_tier"
	MetaInstTier       = "inst_tier"
	MetaNpcRung        = "npc_rung"
	MetaCoauthorCount  = "coauthor_count"
	MetaRivalry        = "rivalry"
	MetaEmployerID     = "employer_id"
	MetaMentoredMonths = "mentored_months"
	MetaLastActionTick = "last_action_tick"
)

// Storylet IDs for workplace rivalry events (v0.13.0).
const (
	StoryletRivalCreditTheft   = "rival_credit_theft"
	StoryletRivalPromotionRace = "rival_promotion_race"
	StoryletRivalReconcile     = "rival_reconcile_crossroads"
)

// Trade specialization constants for Age 16-20 dual-system apprenticeships.
const (
	TradeElecHVAC      = "elec_hvac"
	TradeIndustrialCNC = "industrial_cnc"
	TradeITFieldOps    = "it_field_ops"
)

// Recommendation letter categories (strict cap 1 active per category).
const (
	LetterUndergrad = "undergrad"
	LetterGradPhD   = "grad_phd"
	LetterCareer    = "career"
)

// NetworkGive kinds for CmdNetworkGive.
const (
	GiveHelpProject    = "help_project"
	GiveWriteReference = "write_reference"
	GiveOfferIntro     = "offer_intro"
	GiveMentorGuidance = "mentor_guidance"
	GiveGiftSupport    = "gift_support"
)

// NormalizePriorityTier validates priority strings into one of off|low|norm|high.
func NormalizePriorityTier(p string) string {
	switch p {
	case PrioOff, PrioLow, PrioNorm, PrioHigh:
		return p
	default:
		return PrioLow
	}
}

// CircleBWCost returns monthly BW cost for one circle tier (0/2/5/10).
func CircleBWCost(prio string) int {
	switch NormalizePriorityTier(prio) {
	case PrioOff:
		return 0
	case PrioLow:
		return 2
	case PrioNorm:
		return 5
	case PrioHigh:
		return 10
	default:
		return 2
	}
}

// NormalizePinLevel clamps a pin string to pin_high|pin_normal|pin_low.
func NormalizePinLevel(p string) string {
	switch p {
	case PinHigh, PinNormal, PinLow:
		return p
	default:
		return PinNormal
	}
}

// NormalizeCirclePriorities fills defaults preserving v0.10.2 BW balance envelopes.
// Single default = 6 BW (9 base + 6 = 15 BW); partnered default = 8 BW (7 shared base + 8 = 15 BW).
func NormalizeCirclePriorities(in map[string]string, hasPartner bool) map[string]string {
	partnerDef := PrioOff
	if hasPartner {
		partnerDef = PrioLow
	}
	out := map[string]string{
		CircleFamily:  PrioLow,
		CirclePartner: partnerDef,
		CircleFriends: PrioLow,
		CircleWork:    PrioLow,
		CircleUseful:  PrioOff,
	}
	for _, c := range AllCircles {
		if in != nil {
			if v, ok := in[c]; ok && v != "" {
				out[c] = NormalizePriorityTier(v)
			}
		}
	}
	return out
}

// ComputeSocialCirclesBW calculates adult social circle BW + VIP pin BW + VIP count.
func ComputeSocialCirclesBW(soc SocialProfileComponent, ageYears int, hasPartner bool) (circleBW, vipBW, vipCount int) {
	if ageYears < 18 {
		return 0, 0, 0
	}
	prios := NormalizeCirclePriorities(soc.CirclePriorities, hasPartner)
	for _, c := range AllCircles {
		circleBW += CircleBWCost(prios[c])
	}
	if soc.ContactPins != nil {
		keys := make([]kernel.EntityID, 0, len(soc.ContactPins))
		for id := range soc.ContactPins {
			keys = append(keys, id)
		}
		slices.Sort(keys)
		for _, id := range keys {
			if NormalizePinLevel(soc.ContactPins[id]) == PinHigh {
				vipCount++
				if vipCount > MaxVIPPins {
					vipCount = MaxVIPPins
					break
				}
			}
		}
	}
	vipBW = VIPPinConvexBandwidth(vipCount)
	return circleBW, vipBW, vipCount
}

// CircleForRelation deterministically maps every kernel relation to one of the 5 social circles.
func CircleForRelation(rel *kernel.Relation) string {
	if rel == nil {
		return CircleFriends
	}
	if IsBloodRelativeKind(rel.Kind) || rel.Kind == kernel.RelInLaw {
		return CircleFamily
	}
	switch rel.Kind {
	case kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch:
		return CirclePartner
	case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelColleague, kernel.RelMentor, kernel.RelProtege:
		return CircleWork
	case kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro, kernel.RelGuardian, kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial:
		return CircleUseful
	case kernel.RelRival:
		return "" // Excluded from positive circle maintenance
	}
	if RelationOrigin(rel) == OriginHobby {
		return CircleUseful
	}
	for _, t := range rel.Tags {
		if strings.HasPrefix(t, "hobby_") {
			return CircleUseful
		}
	}
	return CircleFriends
}

// IsEligibleProjectAssistTarget reports whether a contact is a working-age active professional/career
// contact eligible for "Assist on Project" (excludes minors, retirees, and non-professional kin; QA-24).
func IsEligibleProjectAssistTarget(rel *kernel.Relation, targetPC PersonComponent, targetCar CareerComponent, targetOwnsBiz bool) bool {
	if rel == nil || targetPC.AgeYears < 18 || targetPC.Retired {
		return false
	}
	switch rel.Kind {
	case kernel.RelColleague, kernel.RelBoss, kernel.RelMentor, kernel.RelProtege,
		kernel.RelClient, kernel.RelInvestor, kernel.RelProfessor:
		return targetPC.AgeYears < 75
	case kernel.RelFriend, kernel.RelAcquaintance, kernel.RelServicePro, kernel.RelCoach:
		return targetPC.AgeYears < 70 && (targetCar.EmployerID != 0 || targetOwnsBiz)
	default:
		// Kin (parents, grandparents, aunts/uncles, children, siblings, etc.) and romantic/rival edges
		// are not default professional project-assist targets unless they hold an active work/business role
		// AND are not minors/retirees — block non-professional kin completely from project assist.
		return false
	}
}

func stepPriorityTier(base string, delta int) string {
	order := []string{PrioOff, PrioLow, PrioNorm, PrioHigh}
	idx := 1
	norm := NormalizePriorityTier(base)
	for i, v := range order {
		if v == norm {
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

// EffectiveCircleTier applies FocusMode synergies (+1 / -1 tier pressure) at zero extra BW.
func EffectiveCircleTier(base string, focus kernel.FocusMode, circle string) string {
	switch focus {
	case kernel.FocusNetwork:
		if circle == CircleFriends || circle == CirclePartner || circle == CircleUseful {
			return stepPriorityTier(base, 1)
		}
	case kernel.FocusGrindCareer:
		if circle == CircleWork {
			return stepPriorityTier(base, 1)
		}
		if circle == CirclePartner || circle == CircleFriends {
			return stepPriorityTier(base, -1)
		}
	case kernel.FocusRecover:
		if circle == CircleFamily || circle == CirclePartner {
			return stepPriorityTier(base, 1)
		}
	case kernel.FocusScoutDeals:
		if circle == CircleUseful || circle == CircleWork {
			return stepPriorityTier(base, 1)
		}
	case kernel.FocusUpskill:
		if circle == CircleWork {
			return stepPriorityTier(base, 1)
		}
	}
	return NormalizePriorityTier(base)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ComputeCityHubScore computes Glaeser & Resseger (2010) skill-city score & Tier (1..4).
func ComputeCityHubScore(city CityComponent, fxRate float64, isCapital bool) (float64, int) {
	if fxRate <= 1e-6 {
		fxRate = 1.0
	}
	wageUSD := float64(city.MedianFormalWage) / fxRate / 100.0
	if wageUSD < 100 {
		wageUSD = 100
	}
	wageScore := clamp01((math.Log10(wageUSD) - 2.30) / 1.60)
	pop := float64(city.Population)
	if pop < 50_000 {
		pop = 50_000
	}
	popScore := clamp01((math.Log10(pop) - 4.70) / 2.50)
	depth := float64(city.MonthlyDepthUSD)
	if depth < 25_000_000 {
		depth = 25_000_000
	}
	depthScore := clamp01((math.Log10(depth) - 7.40) / 3.30)

	sectorPeak := 0.0
	if len(city.SectorBonuses) > 0 {
		for _, b := range city.SectorBonuses {
			if b > sectorPeak {
				sectorPeak = b
			}
		}
		sectorPeak = clamp01(sectorPeak / 0.25)
	} else {
		mult := 0.45
		if isCapital {
			mult = 0.65
		}
		sectorPeak = clamp01(wageScore * mult)
	}

	score := clamp01(0.42*wageScore + 0.23*(wageScore*popScore) + 0.20*depthScore + 0.15*sectorPeak)
	switch {
	case score >= 0.70:
		return score, CityHubGlobal
	case score >= 0.52:
		return score, CityHubMajorMetro
	case score >= 0.30:
		return score, CityHubRegional
	default:
		return score, CityHubLocal
	}
}

// InstTierRank converts InstitutionTier to numeric 1..4 (defaulting legacy/unknown to 2).
func InstTierRank(tier InstitutionTier) int {
	switch tier {
	case UniTier1GlobalElite:
		return 1
	case UniTier2NationalFlagship:
		return 2
	case UniTier3StandardRegional:
		return 3
	case UniTier4OpenUnderresourced:
		return 4
	default:
		return 2
	}
}

// InfluenceRangeForInstTier returns ContactInfluence [min, max] for university tier rank 1..4.
func InfluenceRangeForInstTier(rank int) (minInf, maxInf float64) {
	switch rank {
	case 1:
		return 0.82, 0.98
	case 2:
		return 0.62, 0.80
	case 3:
		return 0.42, 0.60
	default:
		return 0.25, 0.42
	}
}

// InfluenceRangeForCityTier returns spawned adult contact influence bounds by CityHubTier 1..4.
func InfluenceRangeForCityTier(tier int) (minInf, maxInf float64) {
	switch tier {
	case CityHubGlobal:
		return 0.72, 0.98
	case CityHubMajorMetro:
		return 0.55, 0.78
	case CityHubRegional:
		return 0.38, 0.60
	default:
		return 0.25, 0.44
	}
}

// ReachTierKeyForInfluence maps scalar ContactInfluence [0.25..1.00] to local|regional|national|global.
func ReachTierKeyForInfluence(inf float64) string {
	switch {
	case inf >= 0.80:
		return "global"
	case inf >= 0.60:
		return "national"
	case inf >= 0.42:
		return "regional"
	default:
		return "local"
	}
}

// IsDigitalSector reports whether Rajkumar (2022) weak-tie peak applies rather than strong-tie traditional preference.
func IsDigitalSector(sectorID string) bool {
	switch sectorID {
	case "tech", "finance", "legal", "science", "media", "strategy":
		return true
	default:
		return false
	}
}

// TieStrengthWeight applies Rajkumar et al. (2022) Science 20M-user weak-tie vs strong-tie gradient.
func TieStrengthWeight(rel *kernel.Relation, digital bool) float64 {
	if rel == nil {
		return 0.5
	}
	trust := rel.Strength
	isWeakSource := rel.Kind == kernel.RelFriend || rel.Kind == kernel.RelColleague ||
		(rel.Kind == kernel.RelClient && HasRelationTag(rel, "role:recruiter")) ||
		HasRelationTag(rel, "former_colleague")
	if digital {
		if trust >= 45 && trust <= 75 && isWeakSource {
			return 1.20
		}
		if trust >= 75 {
			return 0.95
		}
		return 0.75
	}
	// Non-digital / traditional sectors favor strong ties (former_boss, RelMentor, Trust >= 70).
	if trust >= 70 && (rel.Kind == kernel.RelBoss || rel.Kind == kernel.RelMentor || HasRelationTag(rel, "former_boss")) {
		return 1.25
	}
	if trust >= 65 {
		return 1.00
	}
	return 0.65
}

// ComputeDomainNetworkScore aggregates bounded [0.0, 1.0] social capital for a downstream domain.
// Uses deterministic ascending RelationID traversal via ws.Graph.Outgoing.
func ComputeDomainNetworkScore(ws *kernel.WorldState, pid kernel.EntityID, domain, sectorID string, cityID kernel.EntityID) float64 {
	if ws == nil || pid == 0 {
		return 0
	}
	digital := IsDigitalSector(sectorID)
	var kinds []string
	switch domain {
	case "career":
		kinds = []string{kernel.RelBoss, kernel.RelMentor, kernel.RelColleague, kernel.RelFriend, kernel.RelClient}
	case "education", "research":
		kinds = []string{kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelMentor}
	case "business":
		kinds = []string{kernel.RelInvestor, kernel.RelColleague, kernel.RelFriend, kernel.RelClient, kernel.RelMentor}
	case "civic":
		kinds = []string{kernel.RelClient, kernel.RelMentor, kernel.RelInvestor}
	default:
		return 0
	}
	sum := 0.0
	for _, kind := range kinds {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			other := ws.Entities.Get(e.OtherEnd(pid))
			if other == nil || !other.Alive || e.Strength < 60 {
				continue
			}
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			inf := 0.45
			if rel.Meta != nil && rel.Meta[MetaInfluence] > 0 {
				inf = rel.Meta[MetaInfluence]
			}
			strFactor := math.Max(0, math.Min(1.0, (rel.Strength-45.0)/55.0))
			w := 0.25
			switch domain {
			case "career":
				if kind == kernel.RelFriend && !HasRelationTag(rel, "alumni:uni") {
					continue
				}
				if cityID != 0 {
					// City match bonus applies implicitly; cross-city strong ties keep full value too
					_ = cityID
				}
				w = 0.35 * TieStrengthWeight(rel, digital)
			case "education", "research":
				w = 0.45
			case "business":
				if kind == kernel.RelFriend && !HasRelationTag(rel, "founder") {
					continue
				}
				w = 0.40
			case "civic":
				if kind == kernel.RelClient && !HasRelationTag(rel, "role:civic_official") && !HasRelationTag(rel, "role:union_rep") {
					continue
				}
				w = 0.40
			}
			sum += w * inf * strFactor
		}
	}
	return clamp01(sum)
}

// ComputeRecommendationIssueOdds evaluates academic/career letter issuance odds via ComputeLogOdds.
func ComputeRecommendationIssueOdds(trust, favor, meritScore, charismaBias float64, scandalOrIndicted bool) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 60.0) * 0.045},
		{LabelKey: "modern.rel.favor", LogOddsDelta: favor * 0.35},
		{LabelKey: "modern.odds.merit", LogOddsDelta: meritScore * 0.25},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias},
	}
	if scandalOrIndicted {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -0.80})
	}
	return ComputeLogOdds(0.60, factors, 0.10, 0.96)
}

// ComputeWarmIntroOdds evaluates 2nd-degree brokered introduction acceptance.
func ComputeWarmIntroOdds(brokerTrust, favor, rep, charismaBias, domainCredibility float64) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.trust", LogOddsDelta: (brokerTrust - 65.0) * 0.04},
		{LabelKey: "modern.rel.favor", LogOddsDelta: favor * 0.28},
		{LabelKey: "modern.odds.rep", LogOddsDelta: (rep - 20.0) * 0.015},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias},
		{LabelKey: "modern.odds.merit", LogOddsDelta: domainCredibility * 0.30},
	}
	return ComputeLogOdds(0.55, factors, 0.15, 0.94)
}

// ComputeInvestorPitchOdds evaluates Angel/VC pre-seed & spinout investment odds.
func ComputeInvestorPitchOdds(trust, charismaBias, rep float64, hasPatentOrSpinout, positiveEBITDA, activeTechWave, burnoutOrIndicted bool) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 60.0) * 0.035},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias},
		{LabelKey: "modern.odds.rep", LogOddsDelta: rep * 0.01},
	}
	if hasPatentOrSpinout {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.patent", LogOddsDelta: 0.35})
	}
	if positiveEBITDA {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ebitda", LogOddsDelta: 0.30})
	}
	if activeTechWave {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.tech_wave", LogOddsDelta: 0.25})
	}
	if burnoutOrIndicted {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -0.60})
	}
	return ComputeLogOdds(0.42, factors, 0.10, 0.90)
}

// CoauthorTaper enforces Ma, Mukherjee & Uzzi (2020) independence taper (1.0 -> 0.5 -> 0.25).
func CoauthorTaper(priorCoauthoredCount int) float64 {
	switch {
	case priorCoauthoredCount <= 1:
		return 1.0
	case priorCoauthoredCount == 2:
		return 0.5
	default:
		return 0.25
	}
}

// ApprenticeshipDurationMonths returns 36m in dual-system countries vs 24m standard.
func ApprenticeshipDurationMonths(iso3 string) int {
	switch iso3 {
	case "DEU", "AUT", "CHE", "DNK", "NLD":
		return 36
	default:
		return 24
	}
}

// CanGiveGiftToRelation enforces PM4 anti-bribery block on teachers, professors, bosses, investors & civic officials.
func CanGiveGiftToRelation(rel *kernel.Relation) bool {
	if rel == nil {
		return false
	}
	switch rel.Kind {
	case kernel.RelTeacher, kernel.RelProfessor, kernel.RelBoss, kernel.RelInvestor, kernel.RelRival:
		return false
	case kernel.RelClient:
		if HasRelationTag(rel, "role:civic_official") {
			return false
		}
	}
	return true
}

// CountNonFamilyLivingContacts counts living contacts excluding B0 family/partners & peers/transient matches.
func CountNonFamilyLivingContacts(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || pid == 0 {
		return 0
	}
	kinds := []string{
		kernel.RelAcquaintance, kernel.RelFriend,
		kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor,
		kernel.RelBoss, kernel.RelColleague, kernel.RelMentor, kernel.RelProtege, kernel.RelRival,
		kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro,
		kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial,
	}
	seen := make(map[kernel.EntityID]bool)
	for _, k := range kinds {
		for _, e := range ws.Graph.Outgoing(pid, k) {
			oid := e.OtherEnd(pid)
			if other := ws.Entities.Get(oid); other != nil && other.Alive {
				seen[oid] = true
			}
		}
	}
	return len(seen)
}

// CountUnderworldB6aContacts counts living underworld B6a contacts (fixers + syndicate contacts).
func CountUnderworldB6aContacts(ws *kernel.WorldState, pid kernel.EntityID) (total, fixers, syndicate int) {
	if ws == nil || pid == 0 {
		return 0, 0, 0
	}
	seen := make(map[kernel.EntityID]bool)
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelFixer) {
		oid := e.OtherEnd(pid)
		if other := ws.Entities.Get(oid); other != nil && other.Alive {
			fixers++
			seen[oid] = true
		}
	}
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelSyndicateContact) {
		oid := e.OtherEnd(pid)
		if other := ws.Entities.Get(oid); other != nil && other.Alive {
			syndicate++
			seen[oid] = true
		}
	}
	return len(seen), fixers, syndicate
}

// CountCorruptOfficials returns living outgoing RelCorruptOfficial edges for pid.
func CountCorruptOfficials(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || ws.Graph == nil || pid == 0 {
		return 0
	}
	count := 0
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelCorruptOfficial) {
		if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive {
			count++
		}
	}
	return count
}

package modern

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Closed relationship mode constants stored in Relation.Tags as "rel_mode:<mode>".
const (
	RelModeMonogamous   = "monogamous"
	RelModeOpen         = "open"
	RelModePolyPrimary  = "poly_primary"
	RelModePolyPartner  = "poly_partner"
	RelModeAffairSecret = "affair_secret"
)

// Closed relationship stages added in v0.12.2 (stored in Relation.Tags as "stage:<stage>").
const (
	StageCasual           = "stage:casual"
	StageSteadyNonMarital = "stage:steady_nonmarital"
	StageCohabitingCommon = "stage:cohabiting_common_law"
)

// Closed contraception stances (v0.12.2 + v0.13.2).
const (
	ContraceptionNone        = "none"
	ContraceptionBarrierPill = "barrier_pill"
	ContraceptionLARC        = "larc"
)

// Additional Relation.Meta keys for v0.12.2 affairs, polyamory, and trust recovery caps.
const (
	MetaPolyComfort     = "poly_comfort"
	MetaLastQualityTick = "last_quality_tick"
	MetaSuspicionActive = "suspicion_active"
	MetaTrustCap        = "trust_cap"
)

// Storylet IDs introduced in v0.12.2.
const (
	StoryletAffairDiscovery              = "affair_discovery_confrontation"
	StoryletCivicAffairScandal           = "civic_affair_scandal"
	StoryletCasualPregnancyCrossroads    = "casual_pregnancy_crossroads"
	StoryletPolyJealousyCheckin          = "poly_jealousy_checkin"
	StoryletRomanceEarlyMarriageFriction = "romance_early_marriage_friction"
	StoryletCommonLawRecognition         = "common_law_recognition_note"
)

// Trait constants used across v0.12.2 log-odds.
const (
	TraitCurious    = "curious"
	TraitGregarious = "gregarious"
	TraitContent    = "content"
	TraitCautious   = "cautious"
	TraitHighStrung = "high_strung"
)

// RelationMode returns the canonical "rel_mode:*" suffix (defaulting to RelModeMonogamous).
func RelationMode(rel *kernel.Relation) string {
	if rel == nil {
		return RelModeMonogamous
	}
	for _, t := range rel.Tags {
		if after, ok := strings.CutPrefix(t, "rel_mode:"); ok {
			return after
		}
	}
	return RelModeMonogamous
}

// SetRelationMode sets the normalized "rel_mode:<mode>" tag atomically.
func SetRelationMode(rel *kernel.Relation, mode string) {
	if rel == nil {
		return
	}
	if mode == "" {
		mode = RelModeMonogamous
	}
	ReplaceTagPrefix(rel, "rel_mode:", "rel_mode:"+mode)
}

// NormalizeContraceptionStance clamps empty or unknown values to ContraceptionNone.
func NormalizeContraceptionStance(s string) string {
	switch s {
	case ContraceptionBarrierPill, ContraceptionLARC:
		return s
	default:
		return ContraceptionNone
	}
}

// HasActiveLegalMarriage enforces zero-bigamy regardless of open or polyamorous rel_mode.
func HasActiveLegalMarriage(ws *kernel.WorldState, pid kernel.EntityID) (bool, kernel.EntityID) {
	if ws == nil || pid == 0 {
		return false, 0
	}
	var spouseID kernel.EntityID
	check := func(edge *kernel.Relation) bool {
		other := ws.Entities.Get(edge.OtherEnd(pid))
		if other == nil || !other.Alive {
			return true
		}
		st := RelationStage(edge)
		if st != StageDivorced && st != StageWidowed {
			spouseID = other.ID
			return false
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelSpouse, check)
	if spouseID != 0 {
		return true, spouseID
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelCivilPartner, check)
	return spouseID != 0, spouseID
}

// FindActiveAffairEdge returns any active secret-affair edge connected to pid.
func FindActiveAffairEdge(ws *kernel.WorldState, pid kernel.EntityID) *kernel.Relation {
	if ws == nil || pid == 0 {
		return nil
	}
	var found *kernel.Relation
	check := func(edge *kernel.Relation) bool {
		if RelationMode(edge) != RelModeAffairSecret {
			return true
		}
		if other := ws.Entities.Get(edge.OtherEnd(pid)); other != nil && other.Alive {
			found = edge
			return false
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelFling, check)
	if found != nil {
		return found
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, check)
	return found
}

// HasActiveAffairEdge reports whether pid has an active secret affair edge.
func HasActiveAffairEdge(ws *kernel.WorldState, pid kernel.EntityID) bool {
	return FindActiveAffairEdge(ws, pid) != nil
}

// CountCommittedPartners returns the count of active living committed partners (<= 3 cap for polyamory).
func CountCommittedPartners(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || pid == 0 {
		return 0
	}
	count := 0
	checkLegal := func(edge *kernel.Relation) bool {
		st := RelationStage(edge)
		if st == StageDivorced || st == StageWidowed {
			return true
		}
		if other := ws.Entities.Get(edge.OtherEnd(pid)); other != nil && other.Alive {
			count++
		}
		return true
	}
	ws.Graph.ForEachOutgoing(pid, kernel.RelSpouse, checkLegal)
	ws.Graph.ForEachOutgoing(pid, kernel.RelCivilPartner, checkLegal)
	ws.Graph.ForEachOutgoing(pid, kernel.RelPartner, func(edge *kernel.Relation) bool {
		st := RelationStage(edge)
		if st == StageBrokenUp || st == StageDivorced || st == StageWidowed || st == StageDating {
			return true
		}
		if other := ws.Entities.Get(edge.OtherEnd(pid)); other != nil && other.Alive {
			count++
		}
		return true
	})
	return count
}

// CountActiveFlings returns the number of living RelFling edges for pid.
func CountActiveFlings(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || pid == 0 {
		return 0
	}
	count := 0
	ws.Graph.ForEachOutgoing(pid, kernel.RelFling, func(edge *kernel.Relation) bool {
		if other := ws.Entities.Get(edge.OtherEnd(pid)); other != nil && other.Alive {
			count++
		}
		return true
	})
	return count
}

// ValidateNoBigamyInvariant verifies at most 1 living legal marriage or civil union exists for actorID.
func ValidateNoBigamyInvariant(ws *kernel.WorldState, actorID kernel.EntityID) error {
	if ws == nil || actorID == 0 {
		return nil
	}
	count := 0
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			st := RelationStage(edge)
			if st == StageDivorced || st == StageWidowed {
				continue
			}
			if other := ws.Entities.Get(edge.OtherEnd(actorID)); other != nil && other.Alive {
				count++
			}
		}
	}
	if count > 1 {
		return fmt.Errorf("bigamy invariant violated for %d (%d active spouses/civil partners)", actorID, count)
	}
	return nil
}

// ValidateSingleRomanticEdgePerPair enforces at most one active romantic edge between (a, b).
func ValidateSingleRomanticEdgePerPair(ws *kernel.WorldState, a, b kernel.EntityID) error {
	if ws == nil || a == 0 || b == 0 {
		return nil
	}
	count := 0
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling} {
		for _, edge := range ws.Graph.Outgoing(a, kind) {
			if edge.OtherEnd(a) == b {
				count++
			}
		}
	}
	if count > 1 {
		return fmt.Errorf("duplicate romantic edge invariant violated between %d and %d (%d edges)", a, b, count)
	}
	return nil
}

// SocialAcceptanceBandForISO returns clean-room social acceptance band (1=most restrictive .. 5=most open) across all 186 sovereigns.
func SocialAcceptanceBandForISO(iso3 string) int {
	if law, ok := IdentityFamilyLawFor(strings.ToUpper(strings.TrimSpace(iso3))); ok && law.SocialAcceptanceBand >= 1 && law.SocialAcceptanceBand <= 5 {
		return int(law.SocialAcceptanceBand)
	}
	return 3
}

// IsCommonLawRecognizedISO reports whether long-term >=24m cohabitation carries statutory property norms.
func IsCommonLawRecognizedISO(iso3 string) bool {
	switch iso3 {
	case "SWE", "FRA", "NOR", "CAN", "AUS", "NLD", "NZL":
		return true
	default:
		return false
	}
}

// CanConceive enforces the shared v0.12.2 + v0.13.2 biological eligibility and max-1 pregnancy lock.
func CanConceive(gestPC, otherPC PersonComponent, gestAlive, otherAlive bool, currentTick kernel.Tick) (bool, string) {
	if !gestAlive || !otherAlive {
		return false, "not_alive"
	}
	if gestPC.AgeYears < 18 || otherPC.AgeYears < 18 {
		return false, "underage"
	}
	if gestPC.BiologicalSex != BioSexFemale || otherPC.BiologicalSex != BioSexMale {
		return false, "biological_sex"
	}
	if gestPC.TransitionState == TransitionMedical || gestPC.HadMedicalTransition ||
		otherPC.TransitionState == TransitionMedical || otherPC.HadMedicalTransition {
		return false, "medical_transition"
	}
	if gestPC.MenopauseOccurred || gestPC.SurgicalMenopause {
		return false, "menopause"
	}
	if gestPC.MenopauseAgeMonths > 0 {
		if gestPC.AgeYears*12 >= gestPC.MenopauseAgeMonths {
			return false, "menopause"
		}
	} else if gestPC.AgeYears >= 49 {
		return false, "age_limit"
	}
	if gestPC.PregnancyMonthsLeft > 0 {
		return false, "already_pregnant"
	}
	if gestPC.PostpartumCooldownUntilTick > currentTick {
		return false, "postpartum_cooldown"
	}
	return true, ""
}

func ageFecundabilityFactor(ageYears int) float64 {
	switch {
	case ageYears < 18 || ageYears >= 49:
		return 0
	case ageYears <= 29:
		return 1.000
	case ageYears <= 34:
		return 0.773
	case ageYears <= 39:
		return 0.500
	case ageYears <= 44:
		return 0.227
	default: // 45..48
		return 0.045
	}
}

// CasualEncounterConceptionProb computes Wilcox (2001) + Trussell (2011) single-encounter pregnancy probability.
func CasualEncounterConceptionProb(ageYears int, stance string, health, stress float64) float64 {
	fAge := ageFecundabilityFactor(ageYears)
	if fAge <= 0 {
		return 0
	}
	var base float64
	switch NormalizeContraceptionStance(stance) {
	case ContraceptionBarrierPill:
		base = 0.0049
	case ContraceptionLARC:
		base = 0.00033
	default:
		base = 0.0350
	}
	p := base * fAge
	if health < 50 || stress >= 80 {
		p *= 0.65
	}
	return math.Max(0, math.Min(0.5, p))
}

// MonthlyUnplannedConceptionProb computes monthly pregnancy probability across non-TTC fertile partners
// using CDC/Trussell Pearl Index failure rates converted via AnnualToTickHazard.
func MonthlyUnplannedConceptionProb(ageYears int, stance string, health, stress float64) float64 {
	return MonthlyUnplannedConceptionProbWithAdherence(ageYears, stance, health, stress, 10)
}

// MonthlyUnplannedConceptionProbWithAdherence models CDC/Trussell Pearl Index failure with
// typical-vs-perfect adherence variance (stress/low willpower increases typical-use failure on
// barrier/pill methods while LARC remains near-perfect 0.1%-0.4%/yr).
func MonthlyUnplannedConceptionProbWithAdherence(ageYears int, stance string, health, stress float64, willpower int) float64 {
	fAge := ageFecundabilityFactor(ageYears)
	if fAge <= 0 {
		return 0
	}
	var pAnnual float64
	switch NormalizeContraceptionStance(stance) {
	case ContraceptionBarrierPill:
		// Pearl Index typical use (~11% blended pill 7-9% / condom 13-18%) modulated by adherence.
		var factors []LogOddsFactor
		if stress >= 70 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.stress", LogOddsDelta: 0.35})
		}
		if willpower > 0 && willpower != 10 {
			factors = append(factors, LogOddsFactor{LabelKey: "modern.factor.willpower", LogOddsDelta: clampApt(float64(10-willpower)*0.08, -0.55, 0.55)})
		}
		pAnnual = ComputeLogOddsProb(0.11, factors, 0.02, 0.24)
	case ContraceptionLARC:
		// Hormonal/copper IUD: 0.2%-0.8%/yr nearly independent of daily adherence.
		pAnnual = 0.005
	default:
		// Unprotected typical 1-year conception rate (~85% at peak fertility).
		pAnnual = 0.85
	}
	p := AnnualToTickHazard(pAnnual, 12) * fAge
	if health < 50 || stress >= 80 {
		p *= 0.65
	}
	return math.Max(0, math.Min(0.65, p))
}

// EffectiveEncounterContraception picks the safer contraceptive barrier across partner & actor.
func EffectiveEncounterContraception(actorStance, partnerStance string, actorForceUnprotected bool) string {
	a := NormalizeContraceptionStance(actorStance)
	p := NormalizeContraceptionStance(partnerStance)
	if p == ContraceptionLARC || a == ContraceptionLARC {
		return ContraceptionLARC
	}
	if actorForceUnprotected {
		return ContraceptionNone
	}
	if a == ContraceptionBarrierPill || p == ContraceptionBarrierPill {
		return ContraceptionBarrierPill
	}
	return ContraceptionNone
}

// SpontaneousTwinProb returns CDC NVSS spontaneous twin rate evaluated strictly at initial conception.
func SpontaneousTwinProb(ageYears int) float64 {
	switch {
	case ageYears < 35:
		return 0.014
	case ageYears <= 42:
		return 0.021
	default:
		return 0.012
	}
}

// PregnancyTrimesterLoad returns progressive BW and ambient stress load across T1/T2/T3 gestation.
func PregnancyTrimesterLoad(monthsLeft int, twins bool) (bw int, ambientStress float64) {
	switch {
	case monthsLeft >= 7: // T1 (9..7)
		if twins {
			return 5, 2.5
		}
		return 4, 2.5
	case monthsLeft >= 4: // T2 (6..4)
		if twins {
			return 8, 3.5
		}
		return 6, 3.5
	case monthsLeft >= 1: // T3 (3..1)
		if twins {
			return 14, 5.5
		}
		return 10, 5.5
	default:
		return 0, 0
	}
}

// ComputeStartAffairOdds evaluates mutual acceptance for CmdStartAffair.
func ComputeStartAffairOdds(compat, charismaBias float64, targetTraits []string, actorMarried, targetPartnered bool) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 50.0) * 0.028},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.5},
	}
	if HasTrait(targetTraits, TraitRiskTaker) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.risk_taker", LogOddsDelta: 0.45})
	}
	if HasTrait(targetTraits, TraitCalculating) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.calculating", LogOddsDelta: 0.30})
	}
	if HasTrait(targetTraits, TraitLoyal) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: -1.25})
	}
	if HasTrait(targetTraits, TraitEmpathetic) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.empathetic", LogOddsDelta: -0.45})
	}
	if HasTrait(targetTraits, TraitCautious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.cautious", LogOddsDelta: -0.55})
	}
	if targetPartnered {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.40})
	}
	if actorMarried && (HasTrait(targetTraits, TraitLoyal) || HasTrait(targetTraits, TraitEmpathetic)) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: -0.55})
	}
	return ComputeLogOdds(0.28, factors, 0.06, 0.85)
}

// ComputeMonthlyAffairDiscoveryHazard computes monthly suspicion/discovery probability via AnnualToTickHazard.
func ComputeMonthlyAffairDiscoveryHazard(
	actorTraits, primaryTraits, loverTraits []string,
	cityPop int64, sameWorkplace bool, stress float64, bwOverloaded bool,
	primaryStrain float64, lifestyle string, jointPool bool, reputation float64,
	affairPregnant, suspicionActive bool, ticksPerYear int64,
) float64 {
	if ticksPerYear <= 0 {
		ticksPerYear = 12
	}
	var factors []LogOddsFactor
	if HasTrait(actorTraits, TraitCautious) || HasTrait(actorTraits, TraitCalculating) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.cautious", LogOddsDelta: -0.45})
	}
	if HasTrait(actorTraits, TraitRiskTaker) || HasTrait(actorTraits, TraitGregarious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.risk_taker", LogOddsDelta: 0.35})
	}
	if HasTrait(primaryTraits, TraitCurious) || HasTrait(primaryTraits, TraitCalculating) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.calculating", LogOddsDelta: 0.30})
	}
	if HasTrait(loverTraits, TraitHighStrung) || HasTrait(loverTraits, TraitAmbitious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.ambitious", LogOddsDelta: 0.25})
	}
	if cityPop > 0 && cityPop < 250_000 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: 0.55})
	} else if cityPop >= 3_000_000 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.35})
	}
	if sameWorkplace {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: 0.50})
	}
	if stress >= 85 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 0.75})
	} else if stress >= 65 || bwOverloaded {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 0.45})
	}
	if primaryStrain >= 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 0.30})
	}
	if jointPool {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: 0.45})
	} else if lifestyle == LifestyleLuxury {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.45})
	} else if lifestyle == LifestyleComfortable {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.25})
	}
	if reputation >= 60 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ambition", LogOddsDelta: 0.60})
	}
	if affairPregnant {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 1.25})
	}
	if suspicionActive {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: 0.50})
	}
	res := ComputeLogOdds(0.24, factors, 0.06, 0.95)
	return AnnualToTickHazard(res.FinalOdds, ticksPerYear)
}

// ComputeAffairStayOdds evaluates whether the betrayed primary partner agrees to stay and repair after confession.
func ComputeAffairStayOdds(partnerTraits []string, marriedOrHasChildren bool, strain float64, withCounseling bool) LogOddsResult {
	var factors []LogOddsFactor
	if HasTrait(partnerTraits, TraitLoyal) || HasTrait(partnerTraits, TraitEmpathetic) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: 0.55})
	}
	if marriedOrHasChildren {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: 0.45})
	}
	if strain >= 60 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -0.60})
	}
	if withCounseling {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: 0.40})
	}
	return ComputeLogOdds(0.45, factors, 0.08, 0.90)
}

// ComputeAffairDenyOdds evaluates whether denying an exposed affair briefly convinces the primary partner.
func ComputeAffairDenyOdds(charisma int, actorTraits []string, jointPool bool, reputation float64) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.charisma", LogOddsDelta: float64(charisma-10) * 0.06},
	}
	if HasTrait(actorTraits, TraitCalculating) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.calculating", LogOddsDelta: 0.45})
	}
	if jointPool {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.55})
	}
	if reputation >= 60 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.ambition", LogOddsDelta: -0.40})
	}
	return ComputeLogOdds(0.35, factors, 0.05, 0.78)
}

// ComputeOpenPolyConsentOdds evaluates partner consent for Open Relationships or Polyamory.
func ComputeOpenPolyConsentOdds(
	requestedMode string, trust, strain, charismaBias float64,
	partnerTraits []string, partnerOrient string, acceptanceBand int, hasBetrayalScar bool,
) LogOddsResult {
	base := 0.22
	if requestedMode == RelModePolyPrimary {
		base = 0.16
	}
	var factors []LogOddsFactor
	if HasTrait(partnerTraits, TraitCurious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.curious", LogOddsDelta: 0.55})
	}
	if HasTrait(partnerTraits, TraitRiskTaker) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.risk_taker", LogOddsDelta: 0.45})
	}
	if HasTrait(partnerTraits, TraitGregarious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.gregarious", LogOddsDelta: 0.35})
	}
	if HasTrait(partnerTraits, TraitContent) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.content", LogOddsDelta: -0.25})
	}
	if HasTrait(partnerTraits, TraitCautious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.cautious", LogOddsDelta: -0.65})
	}
	if HasTrait(partnerTraits, TraitLoyal) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.loyal", LogOddsDelta: -0.85})
	}
	if partnerOrient == OrientBi {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.intent", LogOddsDelta: 0.35})
	}
	if trust >= 70 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: 0.35})
	} else if trust < 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.trust", LogOddsDelta: -0.70})
	}
	factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0})
	if strain >= 45 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -0.80})
	}
	if hasBetrayalScar {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.strain", LogOddsDelta: -1.20})
	}
	switch acceptanceBand {
	case 5:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: 0.30})
	case 4:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: 0.10})
	case 3:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.25})
	case 2:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -0.75})
	case 1:
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: -1.35})
	}
	return ComputeLogOdds(base, factors, 0.03, 0.88)
}

// ComputePostPregnancyProposalOdds evaluates acceptance for mid-pregnancy marriage proposals.
func ComputePostPregnancyProposalOdds(compat, trust, charismaBias float64, partnerTraits []string, acceptanceBand int) LogOddsResult {
	factors := []LogOddsFactor{
		{LabelKey: "modern.odds.compat", LogOddsDelta: (compat - 50.0) * 0.028},
		{LabelKey: "modern.odds.trust", LogOddsDelta: (trust - 45.0) * 0.022},
		{LabelKey: "modern.odds.charisma", LogOddsDelta: charismaBias * 4.0},
	}
	if acceptanceBand <= 2 {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.odds.lifestyle", LogOddsDelta: 0.55})
	}
	if HasTrait(partnerTraits, TraitCautious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.cautious", LogOddsDelta: -0.20})
	}
	if HasTrait(partnerTraits, TraitAmbitious) {
		factors = append(factors, LogOddsFactor{LabelKey: "modern.trait.ambitious", LogOddsDelta: -0.25})
	}
	return ComputeLogOdds(0.42, factors, 0.08, 0.90)
}

package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Childhood extracurricular activity IDs (ages 6-17, v2.4.0 G3).
const (
	ChildActNone      = ""
	ChildActSports    = "sports"
	ChildActOlympiad  = "olympiad"
	ChildActArts      = "arts"
	ChildActCoding    = "coding"
	ChildActVolunteer = "volunteer"
)

// Youth pocket money standing policies (ages 6-17, UP-16).
const (
	YouthAllowanceSave         = "save"          // 10% spend, 90% save
	YouthAllowanceBalanced     = "balanced"      // 50% spend, 50% save (default)
	YouthAllowanceFunFriends   = "fun_friends"   // 85% spend on social warmth & mood
	YouthAllowanceBooksHobbies = "books_hobbies" // 75% spend on books, study & hobbies
)

// ValidYouthAllowancePolicies returns the canonical list of youth pocket money policy IDs.
func ValidYouthAllowancePolicies() []string {
	return []string{YouthAllowanceSave, YouthAllowanceBalanced, YouthAllowanceFunFriends, YouthAllowanceBooksHobbies}
}

// IsValidYouthAllowancePolicy reports whether id is a valid youth pocket money policy.
func IsValidYouthAllowancePolicy(id string) bool {
	return slices.Contains(ValidYouthAllowancePolicies(), id)
}

// NormalizeYouthAllowancePolicy defaults empty/unrecognized policies to YouthAllowanceBalanced.
func NormalizeYouthAllowancePolicy(id string) string {
	if IsValidYouthAllowancePolicy(id) {
		return id
	}
	return YouthAllowanceBalanced
}

// YouthAllowanceAgeBandMult returns the age-banded multiplier for pocket money (6-11: 0.35x, 12-14: 0.75x, 15-17: 1.15x).
func YouthAllowanceAgeBandMult(ageYears int) float64 {
	switch {
	case ageYears >= 6 && ageYears <= 11:
		return 0.35
	case ageYears >= 12 && ageYears <= 14:
		return 0.75
	case ageYears >= 15 && ageYears <= 17:
		return 1.15
	default:
		return 0
	}
}

// YouthAllowanceSpendFraction returns the monthly fraction of pocket money spent under policy.
func YouthAllowanceSpendFraction(policy string) float64 {
	switch NormalizeYouthAllowancePolicy(policy) {
	case YouthAllowanceSave:
		return 0.10
	case YouthAllowanceFunFriends:
		return 0.85
	case YouthAllowanceBooksHobbies:
		return 0.75
	default: // balanced
		return 0.50
	}
}

// ComputeYouthAllowanceTarget computes age-banded monthly pocket money target for ages 6-17.
func ComputeYouthAllowanceTarget(scaledWage kernel.Amount, wealthClass string, ageYears int) kernel.Amount {
	bandMult := YouthAllowanceAgeBandMult(ageYears)
	if scaledWage <= 0 || bandMult <= 0 {
		return 0
	}
	var baseFrac float64
	switch wealthClass {
	case FamilyClassWorkingClass:
		baseFrac = 0.005
	case FamilyClassMiddleClass:
		baseFrac = 0.015
	case FamilyClassAffluent:
		baseFrac = 0.035
	case FamilyClassUltraWealthy:
		baseFrac = 0.060
	default:
		return 0
	}
	bps := int64(math.Round(baseFrac * bandMult * 100_000))
	if bps <= 0 {
		return 0
	}
	target, err := kernel.MulDiv(scaledWage, bps, 100_000)
	if err != nil || target < 50 {
		return 0
	}
	return target
}

// ComputeYouthPocketSpend computes the planned monthly pocket spend amount for a given allowance and policy.
func ComputeYouthPocketSpend(allowanceLocal kernel.Amount, policy string) kernel.Amount {
	if allowanceLocal <= 0 {
		return 0
	}
	frac := YouthAllowanceSpendFraction(policy)
	bps := int64(math.Round(frac * 10_000))
	spend, err := kernel.MulDiv(allowanceLocal, bps, 10_000)
	if err != nil || spend < 0 {
		return 0
	}
	if spend > allowanceLocal {
		return allowanceLocal
	}
	return spend
}

// Canonical financial reporting horizons (UP-22, UP-23).
const (
	HorizonMonth       = "month"       // 1M run-rate
	HorizonYTD         = "ytd"         // Year-to-date
	HorizonYear        = "year"        // 1Y (12 months)
	Horizon5Y          = "5y"          // 5 Years (60 months)
	HorizonBirth       = "birth"       // Since Birth
	HorizonInheritance = "inheritance" // Since Inheritance (heirs)
)

// NormalizeCashflowHorizon maps user/wire horizon aliases onto a canonical horizon ID.
func NormalizeCashflowHorizon(h string) string {
	switch h {
	case HorizonYTD:
		return HorizonYTD
	case HorizonYear, "annual", "1y":
		return HorizonYear
	case Horizon5Y, "5_years":
		return Horizon5Y
	case HorizonBirth, "lifetime", "all":
		return HorizonBirth
	case HorizonInheritance, "since_inheritance":
		return HorizonInheritance
	default:
		return HorizonMonth
	}
}

// FilterJournalByHorizon filters JournalHistory strictly by actual tick window (fixing 3-month vs 1-month cadence slicing, UP-23).
func FilterJournalByHorizon(pts []JournalPoint, currentTick, birthTick, inheritedTick kernel.Tick, horizon string) []JournalPoint {
	if len(pts) == 0 {
		return nil
	}
	var cutoff kernel.Tick
	switch horizon {
	case "1y", HorizonYear:
		if currentTick > 12 {
			cutoff = currentTick - 12
		}
	case "2y", "24m":
		if currentTick > 24 {
			cutoff = currentTick - 24
		}
	case Horizon5Y, "5_years":
		if currentTick > 60 {
			cutoff = currentTick - 60
		}
	case HorizonBirth, "lifetime":
		cutoff = birthTick
	case HorizonInheritance, "since_inheritance":
		if inheritedTick > 0 {
			cutoff = inheritedTick
		} else {
			cutoff = birthTick
		}
	default: // "all" or empty: return all points
		out := make([]JournalPoint, len(pts))
		copy(out, pts)
		return out
	}
	out := make([]JournalPoint, 0, len(pts))
	for _, pt := range pts {
		if pt.Tick >= cutoff {
			out = append(out, pt)
		}
	}
	if len(out) == 0 {
		out = append(out, pts[len(pts)-1])
	}
	return out
}

// Active retirement pursuit IDs (retired or age 65+, v2.4.0 G3).
const (
	RetPursuitNone      = ""
	RetPursuitBoard     = "board_advisory"
	RetPursuitMentoring = "mentoring"
	RetPursuitVolunteer = "volunteer_civic"
	RetPursuitMemoir    = "memoir_craft"
	RetPursuitWellness  = "active_wellness"
)

// ValidChildhoodActivities returns the canonical sorted list of childhood activity IDs.
func ValidChildhoodActivities() []string {
	return []string{ChildActNone, ChildActSports, ChildActOlympiad, ChildActArts, ChildActCoding, ChildActVolunteer}
}

// IsValidChildhoodActivity reports whether id is a recognized childhood activity option.
func IsValidChildhoodActivity(id string) bool {
	return slices.Contains(ValidChildhoodActivities(), id)
}

// ValidRetirementPursuits returns the canonical sorted list of active retirement pursuit IDs.
func ValidRetirementPursuits() []string {
	return []string{RetPursuitNone, RetPursuitBoard, RetPursuitMentoring, RetPursuitVolunteer, RetPursuitMemoir, RetPursuitWellness}
}

// IsValidRetirementPursuit reports whether id is a recognized retirement pursuit option.
func IsValidRetirementPursuit(id string) bool {
	return slices.Contains(ValidRetirementPursuits(), id)
}

// ProxyFightTerms describes deterministic advisory costs and voting-bloc win odds for CmdLaunchProxyFight (v2.4.0 G4).
type ProxyFightTerms struct {
	AdvisoryFeeLocal kernel.Amount
	WinOdds          float64
	FounderVotingBps int64
}

// ComputeProxyFightTerms computes deterministic proxy fight legal/advisory costs and win odds.
func ComputeProxyFightTerms(fc FirmComponent, ownerID kernel.EntityID, reputation float64, valuationLocal kernel.Amount) ProxyFightTerms {
	bc := ComputeBoardComposition(fc, ownerID)
	fee, _ := kernel.MulDiv(max(valuationLocal, 5_000_000), 250, 10_000) // 2.5% of valuation
	if fee < 250_000 {
		fee = 250_000
	}
	voteRatio := float64(bc.FounderVotingBps) / 10_000.0
	repBonus := kernel.Clamp((reputation-35.0)/200.0, -0.15, 0.25)
	pressureDrag := kernel.Clamp(fc.BoardPressure/250.0, 0, 0.30)
	odds := kernel.Clamp(0.25+0.65*voteRatio+repBonus-pressureDrag, 0.15, 0.90)
	return ProxyFightTerms{
		AdvisoryFeeLocal: fee,
		WinOdds:          odds,
		FounderVotingBps: bc.FounderVotingBps,
	}
}

// TakePrivateLBOQuote describes deterministic buyout valuation, debt financing, and cash equity for CmdTakePrivateLBO (v2.4.0 G4).
type TakePrivateLBOQuote struct {
	FloatBps       int64
	BuyoutTotal    kernel.Amount
	DebtPrincipal  kernel.Amount
	CashEquity     kernel.Amount
	AnnualDebtRate float64
	ControlPremBps int64
}

// ComputeTakePrivateLBOQuote calculates buyout terms for retiring the public float at a 20% control premium.
func ComputeTakePrivateLBOQuote(fc FirmComponent, ownerID kernel.EntityID, enterpriseVal kernel.Amount, leveragePct int, policyRate float64) TakePrivateLBOQuote {
	norm := fc
	NormalizeCapTable(&norm, ownerID)
	var floatBps int64
	for _, h := range norm.CapTable {
		if h.Active && h.Role == EquityRolePublicFloat {
			floatBps += h.EquityBps
		}
	}
	if floatBps <= 0 {
		return TakePrivateLBOQuote{}
	}
	const premBps int64 = 12_000 // 1.20x (20% take-private control premium)
	floatVal, _ := kernel.MulDiv(enterpriseVal, floatBps, 10_000)
	totalBuyout, _ := kernel.MulDiv(floatVal, premBps, 10_000)
	if totalBuyout < 100_000 {
		totalBuyout = 100_000
	}
	lev := kernel.ClampInt(leveragePct, 0, MaxAcquisitionLeveragePct)
	debt, _ := kernel.MulDiv(totalBuyout, int64(lev), 100)
	cashEq := totalBuyout - debt
	rate := kernel.Clamp(policyRate+0.045, 0.055, 0.18)
	return TakePrivateLBOQuote{
		FloatBps:       floatBps,
		BuyoutTotal:    totalBuyout,
		DebtPrincipal:  debt,
		CashEquity:     cashEq,
		AnnualDebtRate: rate,
		ControlPremBps: 2_000,
	}
}

// Bidirectional NPC-initiated interrupt storylet IDs (v2.4.0 G5).
const (
	StoryletNPCKinBailout     = "npc_kin_bailout_request"
	StoryletNPCVentureInvite  = "npc_venture_coinvest_invite"
	StoryletNPCReconciliation = "npc_estranged_reconciliation"
)

// NPCOrientationMarriageOutcome deterministically resolves an autonomous NPC's marriage/union
// partner sex, gender, orientation, and legal relationship edge kind in accordance with the NPC's
// romantic orientation and host country's CountryIdentityFamilyLaw (v2.4.0 G5).
func NPCOrientationMarriageOutcome(
	orient, actorSex, actorGender string,
	law CountryIdentityFamilyLaw,
	rng *kernel.RNG,
) (canUnion bool, spouseSex, spouseGender, spouseOrient, relKind string) {
	if orient == OrientAro {
		return false, "", "", "", ""
	}
	if orient == "" {
		orient = OrientHetero
	}
	if actorSex == "" {
		actorSex = BioSexMale
	}
	if actorGender == "" {
		if actorSex == BioSexFemale {
			actorGender = GenderWoman
		} else {
			actorGender = GenderMan
		}
	}
	sameSex := false
	switch orient {
	case OrientHomo:
		sameSex = true
	case OrientBi:
		if rng != nil {
			sameSex = rng.Float64() < 0.35
		}
	default:
		sameSex = false
	}

	if sameSex {
		spouseSex = actorSex
		spouseGender = actorGender
		spouseOrient = OrientHomo
		if rng != nil && rng.Float64() < 0.35 {
			spouseOrient = OrientBi
		}
		switch law.UnionTier {
		case UnionMarriageEqual:
			return true, spouseSex, spouseGender, spouseOrient, kernel.RelSpouse
		case UnionCivilUnion:
			return true, spouseSex, spouseGender, spouseOrient, kernel.RelCivilPartner
		case UnionUnrecognizedLegal:
			return true, spouseSex, spouseGender, spouseOrient, kernel.RelPartner
		default:
			if rng != nil && rng.Float64() < 0.25 {
				return true, spouseSex, spouseGender, spouseOrient, kernel.RelPartner
			}
			return false, "", "", "", ""
		}
	}

	if actorSex == BioSexFemale {
		spouseSex = BioSexMale
		spouseGender = GenderMan
	} else {
		spouseSex = BioSexFemale
		spouseGender = GenderWoman
	}
	spouseOrient = OrientHetero
	if rng != nil && rng.Float64() < 0.12 {
		spouseOrient = OrientBi
	}
	return true, spouseSex, spouseGender, spouseOrient, kernel.RelSpouse
}

// NPCCanReproduce reports whether an autonomous NPC couple can have a child via biological birth
// (opposite biological sex) or legal joint adoption/ART (same biological sex under ParentingJointAdoptionART).
func NPCCanReproduce(aSex, bSex string, law CountryIdentityFamilyLaw) (canReproduce bool, viaAdoptionOrART bool) {
	if aSex != "" && bSex != "" && aSex != bSex {
		return true, false
	}
	if law.ParentingTier == ParentingJointAdoptionART {
		return true, true
	}
	return false, false
}

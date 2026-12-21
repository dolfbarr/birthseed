package modern

import (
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

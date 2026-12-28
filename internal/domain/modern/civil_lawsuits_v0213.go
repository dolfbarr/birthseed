package modern

import (
	"slices"

	"birthseed/internal/kernel"
)

// Non-criminal Civil Lawsuit constants, choices, roles, and bounds (v0.21.3).
// Deliberately isolated from PersonComponent.LegalStatus (which governs criminal/tax enforcement only).
const (
	StoryletCivilLawsuit = "civil_lawsuit_served"

	CivilChoiceSettle   = "settle_civil"
	CivilChoiceLitigate = "litigate_civil"
	CivilChoiceProSe    = "pro_se_or_plan"

	CivilRolePlaintiff = "plaintiff"
	CivilRoleDefendant = "defendant"

	CivilOutcomeWon     = "won"
	CivilOutcomeLost    = "lost"
	CivilOutcomeSettled = "settled"

	CivilKindWrongfulTerm   = "wrongful_termination"
	CivilKindMalpractice    = "medical_malpractice"
	CivilKindLandlordTenant = "landlord_tenant_breach"
	CivilKindIPPatent       = "ip_patent_infringement"
	CivilKindDefamationNDA  = "defamation_nda"
	CivilKindDiscrimination = "discrimination_claim"

	MaxActiveCivilCases    = 8
	CivilCaseDurationTicks = 3
)

var allCivilLawsuitKinds = []string{
	CivilKindWrongfulTerm,
	CivilKindMalpractice,
	CivilKindLandlordTenant,
	CivilKindIPPatent,
	CivilKindDefamationNDA,
}

var allCivilLawsuitKindsV5 = []string{
	CivilKindWrongfulTerm,
	CivilKindMalpractice,
	CivilKindLandlordTenant,
	CivilKindIPPatent,
	CivilKindDefamationNDA,
	CivilKindDiscrimination,
}

// AllCivilLawsuitKinds returns the 5 legacy canonical non-criminal civil dispute kinds in deterministic order.
func AllCivilLawsuitKinds() []string {
	return slices.Clone(allCivilLawsuitKinds)
}

// AllCivilLawsuitKindsV5 returns all 6 canonical non-criminal civil dispute kinds (including v5.0.0 CivilKindDiscrimination).
func AllCivilLawsuitKindsV5() []string {
	return slices.Clone(allCivilLawsuitKindsV5)
}

// IsValidCivilLawsuitKind reports whether kind is a canonical civil lawsuit category.
func IsValidCivilLawsuitKind(kind string) bool {
	return slices.Contains(allCivilLawsuitKindsV5, kind)
}

// CivilLawsuitBaseClaimUSD computes GDP-scaled real-2026 USD claim exposure/damages so civil suits
// stay proportional across low-, middle-, and high-income jurisdictions.
func CivilLawsuitBaseClaimUSD(kind string, gdpPerCapUSD float64, refMonthlyIncomeUSD kernel.Amount) kernel.Amount {
	var baseUSD kernel.Amount
	switch kind {
	case CivilKindWrongfulTerm:
		baseUSD = 1_800_000 // $18,000
	case CivilKindMalpractice:
		baseUSD = 4_200_000 // $42,000
	case CivilKindLandlordTenant:
		baseUSD = 1_200_000 // $12,000
	case CivilKindIPPatent:
		baseUSD = 3_500_000 // $35,000
	case CivilKindDefamationNDA:
		baseUSD = 2_200_000 // $22,000
	case CivilKindDiscrimination:
		baseUSD = 2_800_000 // $28,000
	default:
		baseUSD = 1_500_000
	}

	gdpScale := 1.0
	if gdpPerCapUSD > 0 {
		gdpScale = clampApt(gdpPerCapUSD/60_000.0, 0.20, 1.40)
	}
	incScale := 1.0
	if refMonthlyIncomeUSD > 0 {
		annUSD := float64(refMonthlyIncomeUSD) * 12.0 / 100.0
		if annUSD > 40_000.0 {
			incScale = 1.0 + clampApt((annUSD-40_000.0)/200_000.0, 0.0, 0.50)
		}
	}
	bps := int64(gdpScale * incScale * 10_000.0)
	if bps < 2_000 {
		bps = 2_000
	}
	claim, err := kernel.MulDiv(baseUSD, bps, 10_000)
	if err != nil || claim < 250_000 {
		return 250_000
	}
	return claim
}

// CivilLawsuitSettlementUSD returns the pretrial settlement figure (45% of face claim).
func CivilLawsuitSettlementUSD(claimUSD kernel.Amount) kernel.Amount {
	if claimUSD <= 0 {
		return 0
	}
	out, err := kernel.MulDiv(claimUSD, 4_500, 10_000)
	if err != nil || out < 100_000 {
		return 100_000
	}
	return out
}

// CivilLawsuitCourtCostUSD returns court/filing cost on adverse civil judgment (12% of claim, min $300).
func CivilLawsuitCourtCostUSD(claimUSD kernel.Amount) kernel.Amount {
	if claimUSD <= 0 {
		return 30_000
	}
	out, err := kernel.MulDiv(claimUSD, 1_200, 10_000)
	if err != nil || out < 30_000 {
		return 30_000
	}
	return out
}

// CivilLawsuitCounselFeeUSD returns upfront civil representation fee ($0 when covered by Legal Retainer).
func CivilLawsuitCounselFeeUSD(claimUSD kernel.Amount, retainerActive bool) kernel.Amount {
	if retainerActive {
		return 0
	}
	if claimUSD <= 0 {
		return 120_000
	}
	fee, err := kernel.MulDiv(claimUSD, 1_000, 10_000)
	if err != nil || fee < 120_000 {
		return 120_000
	}
	if fee > 1_500_000 {
		return 1_500_000
	}
	return fee
}

// ComputeCivilWinOdds computes calibrated win probability in [0.20, 0.88] factoring EPL strength,
// legal counsel tier, active retainer, and personal reputation.
func ComputeCivilWinOdds(
	kind, role string,
	eplMult float64,
	legalDefTier int,
	retainerActive, retainedCounsel bool,
	rep float64,
) float64 {
	base := 0.46
	switch kind {
	case CivilKindWrongfulTerm:
		if role == CivilRolePlaintiff {
			base = 0.42 + clampApt(eplMult-0.5, 0.0, 1.5)*0.14
		} else {
			base = 0.50
		}
	case CivilKindMalpractice:
		base = 0.48
	case CivilKindLandlordTenant:
		base = 0.50
	case CivilKindIPPatent:
		base = 0.45
	case CivilKindDefamationNDA:
		base = 0.44
	case CivilKindDiscrimination:
		if role == CivilRolePlaintiff {
			base = 0.40 + clampApt(eplMult-0.5, 0.0, 1.5)*0.16
		} else {
			base = 0.48
		}
	}

	if retainedCounsel {
		base += 0.14
	}
	switch legalDefTier {
	case 1:
		base += 0.06
	case 2:
		base += 0.12
	}
	if retainerActive {
		base += 0.06
	}
	base += clampApt(rep/500.0, -0.06, 0.08)
	return clampApt(base, 0.20, 0.88)
}

// ComputeDiscriminationClaimWinOdds computes equality-tribunal / civil discrimination claim win odds
// grounded in ADR-0008 §4.3: scales with RuleOfLaw [0..100], WBL workplace/pay score [0..100],
// documented evidence streak, trade union legal representation, and retained counsel.
func ComputeDiscriminationClaimWinOdds(
	ruleOfLaw, wblWorkplaceScore float64,
	evidenceStreak int,
	inUnion, retainedCounsel bool,
) float64 {
	rol := clampApt(ruleOfLaw, 0, 100) / 100.0
	wbl := clampApt(wblWorkplaceScore, 0, 100) / 100.0
	base := 0.18 + rol*0.26 + wbl*0.18
	if evidenceStreak > 0 {
		base += clampApt(float64(evidenceStreak)*0.045, 0, 0.18)
	}
	if inUnion {
		base += 0.09
	}
	if retainedCounsel {
		base += 0.10
	}
	return clampApt(base, 0.15, 0.90)
}

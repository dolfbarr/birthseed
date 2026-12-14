package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
)

func TestCivilLawsuitsScalingFeesAndOdds(t *testing.T) {
	t.Parallel()

	kinds := modern.AllCivilLawsuitKinds()
	if len(kinds) != 5 {
		t.Fatalf("expected 5 canonical civil lawsuit kinds, got %d", len(kinds))
	}
	for _, k := range kinds {
		if !modern.IsValidCivilLawsuitKind(k) {
			t.Fatalf("expected valid civil kind %q", k)
		}
	}
	if modern.IsValidCivilLawsuitKind("unknown_tort") {
		t.Fatal("expected unknown civil kind invalid")
	}

	usClaim := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindMalpractice, 78_000, 600_000)
	lowClaim := modern.CivilLawsuitBaseClaimUSD(modern.CivilKindMalpractice, 2_500, 40_000)
	if usClaim <= lowClaim {
		t.Fatalf("expected GDP-scaled US claim (%d) > low-GDP claim (%d)", usClaim, lowClaim)
	}
	if settle := modern.CivilLawsuitSettlementUSD(usClaim); settle <= 0 || settle >= usClaim {
		t.Fatalf("unexpected settlement %d vs claim %d", settle, usClaim)
	}
	if feeRet := modern.CivilLawsuitCounselFeeUSD(usClaim, true); feeRet != 0 {
		t.Fatalf("expected $0 upfront counsel fee when TaxRetainerActive, got %d", feeRet)
	}
	if feeNoRet := modern.CivilLawsuitCounselFeeUSD(usClaim, false); feeNoRet < 120_000 {
		t.Fatalf("expected >= $1,200 non-retainer counsel fee, got %d", feeNoRet)
	}

	usOdds := modern.ComputeCivilWinOdds(modern.CivilKindWrongfulTerm, modern.CivilRolePlaintiff, 0.45, 0, false, false, 0)
	deuOdds := modern.ComputeCivilWinOdds(modern.CivilKindWrongfulTerm, modern.CivilRolePlaintiff, 1.60, 2, true, true, 75)
	if deuOdds <= usOdds || deuOdds > 0.88 || usOdds < 0.20 {
		t.Fatalf("expected EPL + counsel + retainer to increase win odds inside [0.20, 0.88]: us=%.3f deu=%.3f", usOdds, deuOdds)
	}
	for _, k := range kinds {
		_ = modern.CivilLawsuitBaseClaimUSD(k, 50_000, 300_000)
		_ = modern.ComputeCivilWinOdds(k, modern.CivilRoleDefendant, 1.0, 1, false, false, 10)
	}
	if cc := modern.CivilLawsuitCourtCostUSD(usClaim); cc <= 30_000 {
		t.Fatalf("expected proportional court cost > $300, got %d", cc)
	}
	if cc0 := modern.CivilLawsuitCourtCostUSD(0); cc0 != 30_000 {
		t.Fatalf("expected min court cost 30000, got %d", cc0)
	}
}

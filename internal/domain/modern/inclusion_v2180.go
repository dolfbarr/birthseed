package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical BankingTier values (v2.18.0 H1).
// Empty string "" defaults to BankingTierFormalBank for backward compatibility with pre-v2.18.0 saves.
const (
	BankingTierUnbanked    = "unbanked"
	BankingTierMobileMoney = "mobile_money"
	BankingTierFormalBank  = "formal_bank"
)

// Regional instant/mobile payment rail tags (World Bank Global Findex).
const (
	RailMPesa        = "mpesa"
	RailPIX          = "pix"
	RailUPI          = "upi"
	RailGCash        = "gcash"
	RailWave         = "wave"
	RailAlipayWeChat = "alipay_wechat"
	RailStandard     = "standard"
)

// MobileMicroSavingsCapUSD is the 2026 real USD cap for mobile-money micro-savings wallets ($2,500).
const MobileMicroSavingsCapUSD kernel.Amount = 250_000

// RetailFXMaxHoldUSD is the 2026 real USD retail FX cash cap per currency ($25,000) without private banking.
const RetailFXMaxHoldUSD kernel.Amount = 2_500_000

// EffectiveBankingTier returns the person's canonical banking tier, defaulting "" to formal_bank
// so legacy v1.0.0/v2.0.0 saves preserve full market & banking access.
func EffectiveBankingTier(pc PersonComponent) string {
	switch strings.ToLower(strings.TrimSpace(pc.BankingTier)) {
	case BankingTierUnbanked:
		return BankingTierUnbanked
	case BankingTierMobileMoney:
		return BankingTierMobileMoney
	default:
		return BankingTierFormalBank
	}
}

// NormalizeBankingTier canonicalizes an explicit banking tier override string; returns "" if unset/auto.
func NormalizeBankingTier(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case BankingTierUnbanked:
		return BankingTierUnbanked
	case BankingTierMobileMoney, "mobile":
		return BankingTierMobileMoney
	case BankingTierFormalBank, "formal", "banked":
		return BankingTierFormalBank
	default:
		return ""
	}
}

// CanAccessFormalBanking reports whether the person has formal bank KYC access (brokerage, CDs, HYSA, mortgages, bank credit).
func CanAccessFormalBanking(pc PersonComponent) bool {
	return EffectiveBankingTier(pc) == BankingTierFormalBank
}

// CanAccessMobileWallet reports whether the person has at least mobile_money rail access.
func CanAccessMobileWallet(pc PersonComponent) bool {
	tier := EffectiveBankingTier(pc)
	return tier == BankingTierMobileMoney || tier == BankingTierFormalBank
}

// RemittanceFeeMultForBankingTier returns the remittance transfer fee multiplier by banking tier.
// Unbanked cash-agent transfers cost 1.85x; mobile money rails save ~25%; formal banks use baseline 1.0x.
func RemittanceFeeMultForBankingTier(tier string) float64 {
	switch tier {
	case BankingTierUnbanked:
		return 1.85
	case BankingTierMobileMoney:
		return 0.75
	default:
		return 1.00
	}
}

// CountryInclusionProfile describes World Bank Global Findex mobile-money adoption and regional payment rails.
type CountryInclusionProfile struct {
	MobileMoneyRate float64
	PaymentRailTag  string
}

// CountryFinancialInclusionProfile returns deterministic Global Findex mobile-money rate and payment rail tag per ISO3.
func CountryFinancialInclusionProfile(iso3, region string, accountOwnershipRate float64) CountryInclusionProfile {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "KEN":
		return CountryInclusionProfile{MobileMoneyRate: 0.69, PaymentRailTag: RailMPesa}
	case "TZA":
		return CountryInclusionProfile{MobileMoneyRate: 0.45, PaymentRailTag: RailMPesa}
	case "UGA":
		return CountryInclusionProfile{MobileMoneyRate: 0.54, PaymentRailTag: RailMPesa}
	case "GHA":
		return CountryInclusionProfile{MobileMoneyRate: 0.60, PaymentRailTag: RailMPesa}
	case "RWA":
		return CountryInclusionProfile{MobileMoneyRate: 0.56, PaymentRailTag: RailMPesa}
	case "ZMB", "ZWE", "MWI", "MOZ", "ETH", "SOM":
		return CountryInclusionProfile{MobileMoneyRate: 0.36, PaymentRailTag: RailMPesa}
	case "SEN", "CIV", "MLI", "BFA", "BEN", "TGO", "CMR", "GAB":
		return CountryInclusionProfile{MobileMoneyRate: 0.48, PaymentRailTag: RailWave}
	case "NGA":
		return CountryInclusionProfile{MobileMoneyRate: 0.24, PaymentRailTag: RailStandard}
	case "ZAF":
		return CountryInclusionProfile{MobileMoneyRate: 0.37, PaymentRailTag: RailStandard}
	case "BRA":
		return CountryInclusionProfile{MobileMoneyRate: 0.52, PaymentRailTag: RailPIX}
	case "IND":
		return CountryInclusionProfile{MobileMoneyRate: 0.42, PaymentRailTag: RailUPI}
	case "PHL":
		return CountryInclusionProfile{MobileMoneyRate: 0.34, PaymentRailTag: RailGCash}
	case "CHN":
		return CountryInclusionProfile{MobileMoneyRate: 0.72, PaymentRailTag: RailAlipayWeChat}
	case "BGD":
		return CountryInclusionProfile{MobileMoneyRate: 0.38, PaymentRailTag: RailStandard}
	case "PAK":
		return CountryInclusionProfile{MobileMoneyRate: 0.16, PaymentRailTag: RailStandard}
	case "IDN", "VNM", "THA", "MYS":
		return CountryInclusionProfile{MobileMoneyRate: 0.28, PaymentRailTag: RailStandard}
	case "MEX", "COL", "PER", "ARG", "CHL":
		return CountryInclusionProfile{MobileMoneyRate: 0.24, PaymentRailTag: RailStandard}
	case "EGY", "MAR", "JOR", "TUR":
		return CountryInclusionProfile{MobileMoneyRate: 0.14, PaymentRailTag: RailStandard}
	}
	// Regional empirical fallback when not specifically overridden.
	switch strings.ToLower(strings.TrimSpace(region)) {
	case "sub_saharan_africa":
		return CountryInclusionProfile{MobileMoneyRate: 0.33, PaymentRailTag: RailMPesa}
	case "south_southeast_asia":
		return CountryInclusionProfile{MobileMoneyRate: 0.22, PaymentRailTag: RailStandard}
	case "latin_america":
		return CountryInclusionProfile{MobileMoneyRate: 0.20, PaymentRailTag: RailStandard}
	case "mena_central_asia":
		return CountryInclusionProfile{MobileMoneyRate: 0.12, PaymentRailTag: RailStandard}
	default:
		// High-income OECD / Europe / North America / East Asia: formal banking dominates.
		mm := 0.08
		if accountOwnershipRate > 0 && accountOwnershipRate < 0.70 {
			mm = 0.18
		}
		return CountryInclusionProfile{MobileMoneyRate: mm, PaymentRailTag: RailStandard}
	}
}

// SeedInitialBankingTier deterministically assigns BankingTier at bootstrap/adulthood from
// Global Findex AccountOwnershipRate, MobileMoneyRate, settlement tier, wealth stratum, and birth registration.
func SeedInitialBankingTier(
	rng *kernel.RNG,
	accountOwnershipRate, mobileMoneyRate float64,
	settlementTier, socialStratum string,
	birthRegistered bool,
) string {
	// Unregistered births cannot hold a formal bank account at birth/adulthood without ID registration.
	if accountOwnershipRate <= 0 {
		accountOwnershipRate = 0.75
	}
	if mobileMoneyRate < 0 {
		mobileMoneyRate = 0
	}
	formalProb := accountOwnershipRate
	switch strings.ToLower(strings.TrimSpace(settlementTier)) {
	case "rural":
		formalProb *= 0.78
	case "peri_urban":
		formalProb *= 0.90
	case "metro":
		formalProb = math.Min(0.99, formalProb*1.08)
	}
	switch strings.ToLower(strings.TrimSpace(socialStratum)) {
	case "elite", "upper", "affluent":
		formalProb = math.Min(0.995, formalProb+0.20)
	case "upper_middle":
		formalProb = math.Min(0.98, formalProb+0.10)
	case "poor", "working_poor", "destitute", "scheduled_marginalized",
		StratumINDSC, StratumINDST, StratumNPLDalit,
		StratumBRAPreta, StratumBRAIndigena, StratumBRAQuilombola,
		StratumZAFBlackAfrican, "muslim_minority", "indigenous", DiasporaRoma:
		formalProb *= 0.70
	}
	if !birthRegistered {
		formalProb = 0.0
	}
	if formalProb < 0 {
		formalProb = 0
	}
	if formalProb > 0.995 {
		formalProb = 0.995
	}
	r := 0.5
	if rng != nil {
		r = rng.Float64()
	}
	if r < formalProb {
		return BankingTierFormalBank
	}
	// Remaining unbanked population can still hold mobile_money accounts.
	mobileShare := math.Min(0.85, math.Max(0.0, mobileMoneyRate))
	if !birthRegistered {
		mobileShare *= 0.65
	}
	if rng != nil && rng.Float64() < mobileShare {
		return BankingTierMobileMoney
	}
	return BankingTierUnbanked
}

// ComputeHYSASpread returns the bank net-interest spread deducted from sovereign policy rate for HYSA/micro-savings.
func ComputeHYSASpread(isMobileMicro bool, accountOwnershipRate float64) float64 {
	spread := 0.008 // 80 bps competitive HYSA spread
	if accountOwnershipRate > 0 && accountOwnershipRate < 0.70 {
		spread += (0.70 - accountOwnershipRate) * 0.015
	}
	if isMobileMicro {
		spread += 0.012
	}
	return kernel.Clamp(spread, 0.005, 0.035)
}

// ComputeHYSAAccrualRate computes live annual HYSA yield = max(0, PolicyRate - spread), capped for balance safety.
func ComputeHYSAAccrualRate(policyRate float64, isMobileMicro bool, accountOwnershipRate float64) float64 {
	spread := ComputeHYSASpread(isMobileMicro, accountOwnershipRate)
	rate := policyRate - spread
	if rate < 0 {
		return 0
	}
	// Cap real-world savings yield at 22% nominal (hyperinflationary central banks cap deposit pass-through).
	if rate > 0.22 {
		return 0.22
	}
	return rate
}

// ComputeMoneylenderAPR returns punitive informal moneylender APR in [0.24, 1.20] (24%–120% APR).
func ComputeMoneylenderAPR(countryInflation float64, creditScore float64, bankingTier string) float64 {
	base := 0.36 + math.Max(0, countryInflation)*1.4
	if creditScore > 0 && creditScore < 620 {
		base += ((620.0 - creditScore) / 320.0) * 0.40
	}
	if bankingTier == BankingTierUnbanked {
		base += 0.14
	}
	return kernel.Clamp(base, 0.24, 1.20)
}

// ComputeMoneylenderMaxPrincipal returns the maximum informal moneylender advance (3x monthly median wage).
func ComputeMoneylenderMaxPrincipal(scaledMedianWage kernel.Amount) kernel.Amount {
	if scaledMedianWage <= 0 {
		return 150_000
	}
	return scaledMedianWage * 3
}

// ComputeRetailFXSpreadBps returns bank retail FX spread in basis points (120–380 bps), widening under inflation/low inclusion.
func ComputeRetailFXSpreadBps(countryInflation, accountOwnershipRate float64) int64 {
	bps := 120.0 + math.Max(0, countryInflation-0.03)*600.0
	if accountOwnershipRate > 0 && accountOwnershipRate < 0.75 {
		bps += (0.75 - accountOwnershipRate) * 180.0
	}
	return int64(math.Round(kernel.Clamp(bps, 100.0, 380.0)))
}

// IsRetailFXCapitalControlled reports whether sovereign capital controls or currency crisis block retail FX buying.
func IsRetailFXCapitalControlled(cc CountryComponent, regime MacroRegimeComponent, countryID kernel.EntityID) bool {
	if cc.CapitalControlRate >= 0.15 {
		return true
	}
	if _, hasCC := HasActiveShock(regime, ShockCurrencyCrisis, countryID); hasCC {
		return true
	}
	if _, hasHC := HasActiveShock(regime, ShockSovereignHaircut, countryID); hasHC {
		return true
	}
	return false
}

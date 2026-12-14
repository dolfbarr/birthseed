package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV0202CapTableDilutionVestingWaterfallAndIPO(t *testing.T) {
	t.Parallel()

	const ownerID = kernel.EntityID(10)
	const cofID = kernel.EntityID(20)
	const poolID = kernel.EntityID(4)

	// 1. Normalize nil guard, legacy solo firm, and legacy investor upgrade.
	modern.NormalizeCapTable(nil, ownerID)
	modern.ApplyDilution(nil, ownerID, modern.EquityHolder{})
	modern.ReassignCapTableFounder(nil, ownerID)

	var fc modern.FirmComponent
	modern.NormalizeCapTable(&fc, ownerID)
	if modern.FounderEquityBps(fc, ownerID) != 10_000 || fc.FundingStage != modern.FundingStageBootstrapped {
		t.Fatalf("unexpected solo CapTable normalization: stage=%q bps=%d cap=%+v", fc.FundingStage, modern.FounderEquityBps(fc, ownerID), fc.CapTable)
	}

	fcLeg := modern.FirmComponent{InvestorID: poolID, InvestorEquityBps: 2000, InvestorPrincipal: 400_000, InvestorLockUntil: 25}
	modern.NormalizeCapTable(&fcLeg, ownerID)
	if modern.FounderEquityBps(fcLeg, ownerID) != 8000 || fcLeg.FundingStage != modern.FundingStageSeed {
		t.Fatalf("unexpected legacy investor normalization: %+v", fcLeg)
	}
	if fcNoCap := (modern.FirmComponent{InvestorEquityBps: 1500}); modern.FounderEquityBps(fcNoCap, ownerID) != 8500 {
		t.Fatalf("expected 8500 bps without explicit CapTable, got %d", modern.FounderEquityBps(fcNoCap, ownerID))
	}

	// 2. Add co-founder with 25% equity (48m linear vest, 12m cliff).
	modern.ApplyDilution(&fc, ownerID, modern.EquityHolder{
		HolderID:        cofID,
		Role:            modern.EquityRoleCofounder,
		EquityBps:       2500,
		VestStartTick:   0,
		VestCliffMonths: modern.CofounderVestCliffMonths,
		VestTotalMonths: modern.CofounderVestTotalMonths,
		JoinedAt:        0,
		Active:          true,
	})
	if bps := modern.FounderEquityBps(fc, ownerID); bps != 7500 {
		t.Fatalf("expected 7500 founder bps after 25%% co-founder grant, got %d", bps)
	}
	if _, payoutsZero := modern.ComputeExitWaterfall(fc, ownerID, 0, 10); payoutsZero != nil {
		t.Fatal("expected zero waterfall for zero proceeds")
	}

	// Before 12m cliff: co-founder vested bps = 0 -> exit waterfall credits 100% to founder!
	fShare0, payouts0 := modern.ComputeExitWaterfall(fc, ownerID, 1_000_000, 6)
	if fShare0 != 1_000_000 || len(payouts0) != 1 || payouts0[0].Amount != 0 {
		t.Fatalf("expected 0 pre-cliff payout to unvested co-founder, founder=%d payouts=%+v", fShare0, payouts0)
	}
	// At 24m (half vested = 1250 bps -> 12.5%): co-founder gets 125_000, founder gets 875_000!
	fShare24, payouts24 := modern.ComputeExitWaterfall(fc, ownerID, 1_000_000, 24)
	if fShare24 != 875_000 || payouts24[0].Amount != 125_000 {
		t.Fatalf("expected 875k/125k at 24m linear vest, got founder=%d cof=%d", fShare24, payouts24[0].Amount)
	}
	// Past 48m: full vest.
	if modern.VestedEquityBps(fc.CapTable[1], 60) != 2500 {
		t.Fatalf("expected full vest after 48m")
	}

	// 3. Seed dilution (1500 bps) + 1x liquidation preference.
	modern.ApplyDilution(&fc, ownerID, modern.EquityHolder{
		HolderID:          poolID,
		Role:              modern.EquityRoleAngel,
		RoundStage:        modern.FundingStageSeed,
		EquityBps:         1500,
		InvestedPrincipal: 300_000,
		LiqPrefMultBps:    10_000,
		LockupUntil:       42,
		Active:            true,
	})
	var totalBps int64
	for _, h := range fc.CapTable {
		totalBps += h.EquityBps
	}
	if totalBps != 10_000 {
		t.Fatalf("CapTable sum mismatch: %d != 10000", totalBps)
	}
	if locked, left := modern.HasActiveLockup(fc, 30); !locked || left != 12 {
		t.Fatalf("expected 12m remaining lockup at tick 30, got locked=%v left=%d", locked, left)
	}
	if locked, _ := modern.HasActiveLockup(fc, 50); locked {
		t.Fatal("expected lockup expired at tick 50")
	}
	// At low 500_000 exit: angel takes 300_000 liq pref first (pro-rata 75_000 < 300_000), leaving 200_000 to insiders.
	fLow, payoutsLow := modern.ComputeExitWaterfall(fc, ownerID, 500_000, 48)
	if fLow != 150_000 || len(payoutsLow) != 2 || payoutsLow[0].Amount != 300_000 || payoutsLow[1].Amount != 50_000 {
		t.Fatalf("expected 300k liq pref + 150k founder + 50k cof split, got founder=%d payouts=%+v", fLow, payoutsLow)
	}
	// Oversubscribed preference: proceeds 200_000 < 300_000 -> residual 0 to founder.
	fUnderwater, _ := modern.ComputeExitWaterfall(fc, ownerID, 200_000, 48)
	if fUnderwater != 0 {
		t.Fatalf("expected 0 founder recovery under oversubscribed preference, got %d", fUnderwater)
	}

	// 4. ReassignCapTableFounder updates founder ID cleanly on succession.
	modern.ReassignCapTableFounder(&fc, 99)
	if modern.FounderEquityBps(fc, 99) <= 0 || fc.CapTable[0].HolderID != 99 {
		t.Fatalf("expected reassigned founder ID 99, cap=%+v", fc.CapTable)
	}

	// 5. Publicly listed company returns 0 private EV to prevent EstimateNetWorthUSD double-counting.
	fcPub := fc
	fcPub.PublicMarketID = 555
	fcPub.TrailingEBITDA = []kernel.Amount{200_000_000}
	if ev := modern.ComputeOwnerFirmEquityValue(fcPub, 5_000_000, 99, 60); ev != 0 {
		t.Fatalf("expected 0 private owner EV post-IPO, got %d", ev)
	}
	if evPriv := modern.ComputeOwnerFirmEquityValue(fc, 0, 99, 48); evPriv != 0 {
		t.Fatalf("expected 0 EV with zero cash/EBITDA, got %d", evPriv)
	}

	// 6. Full funding round sequence Seed -> Series A -> Series B -> Max Stage + block reasons.
	if _, r := modern.NextFundingRoundSpec(modern.FirmComponent{DistressStreak: 1}, 0, 500_000, 10); r != "funding_prereqs_unmet" {
		t.Fatalf("expected distress block, got %q", r)
	}
	if _, r := modern.NextFundingRoundSpec(modern.FirmComponent{FundingStage: modern.FundingStagePublic}, 0, 500_000, 10); r != "funding_max_stage" {
		t.Fatalf("expected max stage block on public co, got %q", r)
	}
	specSeed, reason := modern.NextFundingRoundSpec(modern.FirmComponent{
		MonthlyRevenue: 500_000,
		TrailingEBITDA: []kernel.Amount{50_000, 60_000, 70_000},
	}, 2_000_000, 500_000, 10)
	if reason != "" || specSeed.Stage != modern.FundingStageSeed || specSeed.DilutionBps != 1500 {
		t.Fatalf("expected seed round, got spec=%+v reason=%q", specSeed, reason)
	}
	fcRounds := modern.FirmComponent{
		FundingStage:         modern.FundingStageSeed,
		LastRoundTick:        10,
		LastValuation:        specSeed.PreMoney,
		PositiveEBITDAStreak: 4,
		TrailingEBITDA:       []kernel.Amount{1, 1, 1, 1, 1, 1},
	}
	if _, r := modern.NextFundingRoundSpec(fcRounds, 20_000_000, 500_000, 15); r != "funding_cooldown" {
		t.Fatalf("expected cooldown block, got %q", r)
	}
	specA, reasonA := modern.NextFundingRoundSpec(fcRounds, 50_000_000, 500_000, 24)
	if reasonA != "" || specA.Stage != modern.FundingStageSeriesA || !specA.BoardSeat || specA.MaxSecondaryPct != 10 {
		t.Fatalf("expected series A with board seat, got spec=%+v reason=%q", specA, reasonA)
	}
	fcRounds.FundingStage = modern.FundingStageSeriesA
	fcRounds.LastRoundTick = 24
	fcRounds.PositiveEBITDAStreak = 8
	specB, reasonB := modern.NextFundingRoundSpec(fcRounds, 200_000_000, 500_000, 38)
	if reasonB != "" || specB.Stage != modern.FundingStageSeriesB || specB.MaxSecondaryPct != 15 {
		t.Fatalf("expected series B, got spec=%+v reason=%q", specB, reasonB)
	}
	fcRounds.FundingStage = modern.FundingStageSeriesB
	if _, r := modern.NextFundingRoundSpec(fcRounds, 200_000_000, 500_000, 60); r != "funding_max_stage" {
		t.Fatalf("expected max stage after series B, got %q", r)
	}

	// Founder equity floor enforcement on over-diluted company.
	overDiluted := modern.FirmComponent{
		MonthlyRevenue: 500_000,
		TrailingEBITDA: []kernel.Amount{1, 1, 1},
		CapTable: []modern.EquityHolder{
			{HolderID: ownerID, Role: modern.EquityRoleFounder, EquityBps: 2100, Active: true},
			{HolderID: cofID, Role: modern.EquityRoleCofounder, EquityBps: 7900, Active: true},
		},
	}
	if _, r := modern.NextFundingRoundSpec(overDiluted, 10_000_000, 500_000, 10); r != "funding_founder_floor" {
		t.Fatalf("expected founder equity floor block, got %q", r)
	}

	// 7. M&A quote clamping, IPO check, and all sector tickers.
	quote := modern.ComputeAcquisitionQuote(modern.FirmComponent{Headcount: 20, MonthlyPayroll: 10_000_000}, 20_000_000, 500_000, 85)
	if quote.TotalPrice <= 20_000_000 || quote.DebtAmount+quote.CashRequired != quote.TotalPrice || quote.DebtAmount != (quote.TotalPrice*modern.MaxAcquisitionLeveragePct)/100 {
		t.Fatalf("invalid M&A quote: %+v", quote)
	}
	okIPO, _ := modern.CheckIPOEligibility(modern.FirmComponent{PositiveEBITDAStreak: 24}, modern.IPOMinValuationUSD)
	if !okIPO {
		t.Fatal("expected IPO eligibility at $50M EV & 24m positive EBITDA")
	}
	if okBad, r := modern.CheckIPOEligibility(modern.FirmComponent{PositiveEBITDAStreak: 12}, modern.IPOMinValuationUSD); okBad || r != "ipo_prereqs_unmet" {
		t.Fatalf("expected ipo_prereqs_unmet with < 24m positive EBITDA, got %v %q", okBad, r)
	}
	if okPub, r := modern.CheckIPOEligibility(modern.FirmComponent{PublicMarketID: 123}, modern.IPOMinValuationUSD); okPub || r != "ipo_already_public" {
		t.Fatalf("expected ipo_already_public, got %v %q", okPub, r)
	}
	for sec, want := range map[string]string{
		"tech": "TCH07", "finance": "FIN07", "healthcare": "HLT07", "energy": "NRG07",
		"consumer": "CON07", "real_estate": "EST07", "defense": "DEF07", "legal": "LGL07", "other": "WLD07",
	} {
		if got := modern.GenerateCompanyTicker(sec, 7); got != want {
			t.Fatalf("ticker(%q)=%s want %s", sec, got, want)
		}
	}
}

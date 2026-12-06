package modern

import (
	"slices"
	"testing"

	"worldline/internal/kernel"
)

func TestForcedHeirshipMatchesAll186Sovereigns(t *testing.T) {
	laws := AllIdentityFamilyLawISO3s()
	heirs := AllForcedHeirshipISO3s()
	if len(laws) != 186 {
		t.Fatalf("expected 186 identity family law nations, got %d", len(laws))
	}
	if len(heirs) != 186 {
		t.Fatalf("expected 186 forced heirship nations, got %d", len(heirs))
	}
	if !slices.Equal(laws, heirs) {
		for _, iso := range laws {
			if _, ok := ForcedHeirshipForISO(iso); !ok {
				t.Errorf("missing forced heirship mapping for %s", iso)
			}
		}
		for _, iso := range heirs {
			if _, ok := IdentityFamilyLawFor(iso); !ok {
				t.Errorf("extra forced heirship mapping for %s", iso)
			}
		}
	}

	// Pluralist & Gulf Civil Will Opt-Out resolution checks.
	if got := EffectiveForcedHeirship("ARE", false, ReligionCatholic); got != HeirshipIslamicFaraid {
		t.Fatalf("expected ARE default Islamic Faraid, got %s", got)
	}
	if got := EffectiveForcedHeirship("ARE", true, ReligionCatholic); got != HeirshipCommonLawFree {
		t.Fatalf("expected ARE non-Muslim CivilWillOptOut -> common_law_free, got %s", got)
	}
	if got := EffectiveForcedHeirship("ARE", true, ReligionSunniIslam); got != HeirshipIslamicFaraid {
		t.Fatalf("expected ARE Muslim citizen remains islamic_faraid even with opt-out flag, got %s", got)
	}
	if got := EffectiveForcedHeirship("SGP", false, ReligionSunniIslam); got != HeirshipIslamicFaraid {
		t.Fatalf("expected SGP Muslim -> islamic_faraid, got %s", got)
	}
	if got := EffectiveForcedHeirship("SGP", false, ReligionBuddhist); got != HeirshipCommonLawFree {
		t.Fatalf("expected SGP non-Muslim -> common_law_free, got %s", got)
	}
	if got := EffectiveForcedHeirship("RUS", false, ReligionOrthodox); got != HeirshipCISDependentReserve {
		t.Fatalf("expected RUS -> cis_dependent_reserve, got %s", got)
	}
	if !SupportsCivilWillOptOut("BHR") || SupportsCivilWillOptOut("SAU") {
		t.Fatal("unexpected SupportsCivilWillOptOut result")
	}
}

func TestComputeEstateDistributionConservedAndTraditionCompliant(t *testing.T) {
	total := kernel.Amount(1_000_000)

	// 1. Germany (civil_law_forced): 50% reserved split equally (spouse 250k, child 250k), 50% free to primary child -> 750k/250k.
	deuShares := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "DEU",
		Tradition:        HeirshipCivilLawForced,
		Will:             WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 20},
		SpouseID:         10,
		Children:         []EstateChildInfo{{ID: 20}},
	})
	assertShareTotal(t, deuShares, total)
	if findShare(deuShares, 10) != 250_000 || findShare(deuShares, 20) != 750_000 {
		t.Fatalf("unexpected DEU Pflichtteil shares: %+v", deuShares)
	}

	// 2. France (Napoleonic 2-child rule): 67% forced reserve!
	fraShares := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "FRA",
		Tradition:        HeirshipCivilLawForced,
		Will:             WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 20},
		SpouseID:         10,
		Children:         []EstateChildInfo{{ID: 20}, {ID: 30}},
	})
	assertShareTotal(t, fraShares, total)
	// Reserved 670k -> Spouse 335k, Child20 167.5k, Child30 167.5k + 330k free to Child20 = 497.5k
	if findShare(fraShares, 30) != 167_500 || findShare(fraShares, 10) != 335_000 || findShare(fraShares, 20) != 497_500 {
		t.Fatalf("unexpected FRA 2-child reserve shares: %+v", fraShares)
	}

	// 3. Russia (CIS Art. 1149): adult child gets 0 forced reserve; minor child gets 50% of intestate 1/3 (~166,666).
	rusAdult := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "RUS",
		Tradition:        HeirshipCISDependentReserve,
		Will:             WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 20},
		SpouseID:         10,
		Children:         []EstateChildInfo{{ID: 20, IsMinor: false}, {ID: 30, IsMinor: false}},
	})
	assertShareTotal(t, rusAdult, total)
	if findShare(rusAdult, 20) != total || findShare(rusAdult, 30) != 0 {
		t.Fatalf("expected healthy adult children get 0 forced reserve in CIS, got %+v", rusAdult)
	}
	rusMinor := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "RUS",
		Tradition:        HeirshipCISDependentReserve,
		Will:             WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 20},
		SpouseID:         10,
		Children:         []EstateChildInfo{{ID: 20, IsMinor: false}, {ID: 30, IsMinor: true}},
	})
	assertShareTotal(t, rusMinor, total)
	if findShare(rusMinor, 30) != 166_666 {
		t.Fatalf("expected minor child 50%% of 1/3 intestate share (166666), got %d", findShare(rusMinor, 30))
	}

	// 4. Islamic Faraid: 33% max Wasiyyah.
	sauShares := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "SAU",
		Tradition:        HeirshipIslamicFaraid,
		Will:             WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 99},
		SpouseID:         10,
		Children:         []EstateChildInfo{{ID: 20}},
	})
	assertShareTotal(t, sauShares, total)
	if findShare(sauShares, 99) != 330_000 {
		t.Fatalf("expected Wasiyyah capped at 330,000, got %+v", sauShares)
	}

	// 5. Fallback when no family exists + ProbateRateBps.
	noFam := ComputeEstateDistribution(EstateDistInput{
		NetDistributable: total,
		ISO3:             "USA",
		Will:             WillConfig{Preset: WillPresetEqualFamily},
		FallbackHeirID:   77,
	})
	assertShareTotal(t, noFam, total)
	if findShare(noFam, 77) != total {
		t.Fatalf("expected fallback heir 77 to receive full estate, got %+v", noFam)
	}
	if ProbateRateBps(WillPresetIntestate) != 500 || ProbateRateBps(WillPresetPrimaryHeir) != 200 {
		t.Fatal("unexpected ProbateRateBps")
	}
}

func TestEstateTaxCustodyAndTermLifeMath(t *testing.T) {
	if got := ComputeEstateTaxLocal(500_000_000, 0.35, "USA", 1.0); got != 0 {
		t.Fatalf("expected USA estate below $15M exemption to pay 0 tax, got %d", got)
	}
	if got := ComputeEstateTaxLocal(1_700_000_000, 0.35, "USA", 1.0); got != 70_000_000 {
		t.Fatalf("expected $2M excess above $15M @ 35%% -> $700k (70M), got %d", got)
	}
	if got := ComputeEstateTaxLocal(100_000_000, 0.15, "DEU", 1.0); got == 0 {
		t.Fatal("expected positive DEU estate tax above $435k")
	}

	incOdds := ComputeContestedCustodyOdds(0, 500_000, 80, 20, true, true, true)
	if incOdds != 0.12 {
		t.Fatalf("expected incarcerated custody odds floored at 0.12, got %.3f", incOdds)
	}
	favOdds := ComputeContestedCustodyOdds(600_000, 400_000, 90, 15, true, false, true)
	if favOdds <= 0.65 || favOdds > 0.88 {
		t.Fatalf("expected strong custodial odds in (0.65, 0.88], got %.3f", favOdds)
	}

	if cs := ComputeChildSupportMonthly(500_000, 2, CustodyPrimaryOther); cs != 120_000 {
		t.Fatalf("expected 24%% of 500k = 120k, got %d", cs)
	}
	if cs := ComputeChildSupportMonthly(500_000, 2, CustodyPrimaryActor); cs != 0 {
		t.Fatalf("expected 0 child support when primary_actor, got %d", cs)
	}
	if cs := ComputeChildSupportMonthly(500_000, 2, CustodyShared); cs != 60_000 {
		t.Fatalf("expected 12%% of 500k = 60k shared, got %d", cs)
	}

	rel := &kernel.Relation{Tags: []string{"origin:natural", TagCustodyPrimaryOther}}
	if RelationCustody(rel) != CustodyPrimaryOther {
		t.Fatalf("expected custody:primary_other, got %s", RelationCustody(rel))
	}

	face := TermLifeFaceAmount(TermLifeTier5x, 500_000)
	if face != 30_000_000 {
		t.Fatalf("expected 5x * 12 * 500k = 30M face, got %d", face)
	}
	if TermLifeTierMultiplier(TermLifeTier2x) != 2 || TermLifeTierMultiplier(TermLifeTier10x) != 10 || TermLifeTierMultiplier("invalid") != 0 {
		t.Fatal("unexpected TermLifeTierMultiplier")
	}
	if TermLifeFaceAmount("invalid", 500_000) != 0 || TermLifeFaceAmount(TermLifeTier2x, 0) != 0 {
		t.Fatal("expected zero face for invalid tier or zero wage")
	}
	premYoung := ComputeTermLifeMonthlyPremium(face, 28, false, false)
	premMid30 := ComputeTermLifeMonthlyPremium(face, 35, false, false)
	premMid40 := ComputeTermLifeMonthlyPremium(face, 45, false, false)
	premOld62 := ComputeTermLifeMonthlyPremium(face, 62, true, true)
	if premYoung <= 0 || premMid30 <= premYoung || premMid40 <= premMid30 || premOld62 <= premMid40 {
		t.Fatalf("expected monotonic actuarial premium scaling, got %d < %d < %d < %d", premYoung, premMid30, premMid40, premOld62)
	}
	if ComputeTermLifeMonthlyPremium(0, 30, false, false) != 0 || ComputeTermLifeMonthlyPremium(100, 20, false, false) != 100 {
		t.Fatal("unexpected zero/floor premium edge behavior")
	}

	unfavOdds := ComputeContestedCustodyOdds(100_000, 500_000, 30, 90, false, false, false)
	if unfavOdds >= 0.45 || unfavOdds < 0.12 {
		t.Fatalf("expected low custody odds under stress/poor health, got %.3f", unfavOdds)
	}
	if ComputeChildSupportMonthly(500_000, 5, CustodyPrimaryOther) != 180_000 {
		t.Fatal("expected child support capped at 36% of payer income")
	}
	if ComputeChildSupportMonthly(0, 2, CustodyShared) != 0 || ComputeChildSupportMonthly(500_000, 1, "unknown") != 0 {
		t.Fatal("expected zero child support on invalid/zero input")
	}
	if RelationCustody(nil) != CustodyShared || RelationCustody(&kernel.Relation{Tags: []string{TagCustodyPrimaryActor}}) != CustodyPrimaryActor || RelationCustody(&kernel.Relation{}) != CustodyShared {
		t.Fatal("unexpected RelationCustody resolution")
	}
	if EstateExemptionUSDForISO("ZZZ") != 5_000_000 {
		t.Fatal("expected default $50k estate exemption for unmapped ISO")
	}
	if ComputeEstateTaxLocal(0, 0.35, "USA", 1.0) != 0 || ComputeEstateTaxLocal(2_000_000_000, 0, "USA", 1.0) != 0 || ComputeEstateTaxLocal(1_700_000_000, 0.35, "USA", 0) != 70_000_000 {
		t.Fatal("unexpected ComputeEstateTaxLocal edge case")
	}

	// Additional ComputeEstateDistribution branches: children-only, spouse-only, unknown tradition, empty/zero.
	if ComputeEstateDistribution(EstateDistInput{NetDistributable: 0, FallbackHeirID: 1}) != nil {
		t.Fatal("expected nil on zero distributable")
	}
	spOnly := ComputeEstateDistribution(EstateDistInput{NetDistributable: 1000, ISO3: "DEU", Will: WillConfig{Preset: WillPresetEqualFamily}, SpouseID: 10})
	assertShareTotal(t, spOnly, 1000)
	chOnly := ComputeEstateDistribution(EstateDistInput{NetDistributable: 1000, ISO3: "DEU", Will: WillConfig{Preset: WillPresetIntestate}, Children: []EstateChildInfo{{ID: 20}, {ID: 30}}})
	assertShareTotal(t, chOnly, 1000)
	unkTrad := ComputeEstateDistribution(EstateDistInput{NetDistributable: 1000, ISO3: "DEU", Tradition: "custom", Will: WillConfig{Preset: WillPresetPrimaryHeir}, SpouseID: 10, Children: []EstateChildInfo{{ID: 20}}})
	assertShareTotal(t, unkTrad, 1000)
	commonFree := ComputeEstateDistribution(EstateDistInput{NetDistributable: 1000, ISO3: "USA", Tradition: HeirshipCommonLawFree, Will: WillConfig{Preset: WillPresetPrimaryHeir, PrimaryHeirID: 20}, SpouseID: 10, Children: []EstateChildInfo{{ID: 20}}})
	assertShareTotal(t, commonFree, 1000)
	if findShare(commonFree, 20) != 1000 {
		t.Fatalf("expected common_law_free primary heir to get 100%%, got %+v", commonFree)
	}
}

func assertShareTotal(t *testing.T, shares []EstateShare, want kernel.Amount) {
	t.Helper()
	var sum kernel.Amount
	for _, s := range shares {
		if s.Amount < 0 {
			t.Fatalf("negative estate share: %+v", s)
		}
		sum += s.Amount
	}
	if sum != want {
		t.Fatalf("expected conserved share sum %d, got %d (%+v)", want, sum, shares)
	}
}

func findShare(shares []EstateShare, id kernel.EntityID) kernel.Amount {
	for _, s := range shares {
		if s.RecipientID == id {
			return s.Amount
		}
	}
	return 0
}

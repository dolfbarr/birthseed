package modern_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV220ProgressivePITAndRegimes(t *testing.T) {
	t.Parallel()

	med := kernel.Amount(500_000) // 5,000.00 local/mo
	baseRate := 0.25

	// Low earner (<= 0.5x median) should pay a much lower effective rate than a high earner (5x median).
	lowTax, lowEff := modern.ComputeProgressivePIT(kernel.Amount(200_000), med, baseRate, "progressive_oecd")
	midTax, midEff := modern.ComputeProgressivePIT(med, med, baseRate, "progressive_oecd")
	highTax, highEff := modern.ComputeProgressivePIT(kernel.Amount(3_000_000), med, baseRate, "progressive_oecd")
	if lowTax <= 0 || midTax <= lowTax || highTax <= midTax {
		t.Fatalf("expected strictly increasing progressive taxes: low=%d mid=%d high=%d", lowTax, midTax, highTax)
	}
	if !(lowEff < midEff && midEff < highEff) {
		t.Fatalf("expected strictly increasing effective rates: low=%.4f mid=%.4f high=%.4f", lowEff, midEff, highEff)
	}

	// Zero-PIT regime returns 0.
	zeroTax, zeroEff := modern.ComputeProgressivePIT(kernel.Amount(1_000_000), med, baseRate, "zero_pit")
	if zeroTax != 0 || zeroEff != 0 {
		t.Fatalf("expected zero_pit tax=0, got %d / %.4f", zeroTax, zeroEff)
	}

	// Flat-tax regime applies baseRate directly; boundary clamps.
	flatTax, flatEff := modern.ComputeProgressivePIT(kernel.Amount(1_000_000), med, baseRate, "flat_tax")
	if flatTax != 250_000 || math.Abs(flatEff-0.25) > 1e-6 {
		t.Fatalf("expected flat_tax 250000 (0.25), got %d (%.4f)", flatTax, flatEff)
	}
	if tx, ef := modern.ComputeProgressivePIT(0, med, baseRate, "progressive_oecd"); tx != 0 || ef != 0 {
		t.Fatalf("expected zero gross tax=0, got %d/%.4f", tx, ef)
	}
	if tx, _ := modern.ComputeProgressivePIT(1_000_000, 0, 0.90, ""); tx != 650_000 {
		t.Fatalf("expected clamped 65%% fallback tax 650000, got %d", tx)
	}
}

func TestV220WithholdCapitalDividendTaxAndHealthProfiles(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	ccEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ccEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", TreasuryID: tr.ID, IncomeTaxRate: 0.28, CapGainsTaxRate: 0.20, MedianWageLocal: 500_000,
	})
	sgpTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	sgpEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sgpEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "SGP", Currency: "usd", TreasuryID: sgpTr.ID, IncomeTaxRate: 0.15, CapGainsTaxRate: 0.10, MedianWageLocal: 500_000, TaxRegime: "territorial",
	})
	areTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	areEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(areEnt, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ARE", Currency: "usd", TreasuryID: areTr.ID, IncomeTaxRate: 0.0, CapGainsTaxRate: 0.0, MedianWageLocal: 500_000, TaxRegime: "zero_pit",
	})

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	pc := modern.PersonComponent{ResidenceCountryID: ccEnt.ID, TaxResidencyCountryID: ccEnt.ID, CitizenshipCountryID: ccEnt.ID}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "init")

	netDiv := modern.WithholdCapitalDividendTax(ws, reg, actor.ID, pc, "usd", 100_000, ccEnt.ID)
	if netDiv != 80_000 {
		t.Fatalf("expected 80_000 net dividend after 20%% withholding, got %d", netDiv)
	}
	netInc := modern.WithholdIncomeTaxWithReason(ws, reg, actor.ID, pc, "usd", 100_000, false, ccEnt.ID, "tax:bond_coupon")
	if netInc >= 100_000 || netInc <= 0 {
		t.Fatalf("expected taxed net coupon in (0, 100000), got %d", netInc)
	}
	// US citizen living in zero-PIT ARE still owes US CBT residual on dividends.
	pcARE := modern.PersonComponent{ResidenceCountryID: areEnt.ID, TaxResidencyCountryID: areEnt.ID, CitizenshipCountryID: ccEnt.ID}
	if netARE := modern.WithholdCapitalDividendTax(ws, reg, actor.ID, pcARE, "usd", 100_000, ccEnt.ID); netARE >= 100_000 {
		t.Fatalf("expected US CBT residual withholding on dividend in ARE, got %d", netARE)
	}
	// Non-US citizen in territorial SGP exempt on foreign-source dividends.
	pcSGP := modern.PersonComponent{ResidenceCountryID: sgpEnt.ID, TaxResidencyCountryID: sgpEnt.ID, CitizenshipCountryID: sgpEnt.ID}
	if netSGP := modern.WithholdCapitalDividendTax(ws, reg, actor.ID, pcSGP, "usd", 100_000, ccEnt.ID); netSGP != 100_000 {
		t.Fatalf("expected territorial foreign dividend exemption in SGP, got %d", netSGP)
	}
	// Expat flat-tax visa cap on dividend withholding.
	pcExpat := modern.PersonComponent{
		ResidenceCountryID: ccEnt.ID, TaxResidencyCountryID: ccEnt.ID, CitizenshipCountryID: sgpEnt.ID,
		ActiveVisas: []modern.VisaRecord{{CountryISO3: "USA", ExpatTaxActiveUntil: 100, ExpatFlatTaxRate: 0.10}},
	}
	if netExp := modern.WithholdCapitalDividendTax(ws, reg, actor.ID, pcExpat, "usd", 100_000, ccEnt.ID); netExp != 90_000 {
		t.Fatalf("expected 10%% expat dividend withholding (90000), got %d", netExp)
	}
	// Nil/zero edge guards.
	if modern.WithholdCapitalDividendTax(nil, reg, actor.ID, pc, "usd", 100_000, ccEnt.ID) != 100_000 {
		t.Fatal("expected nil ws guard to return gross")
	}
	if modern.WithholdIncomeTaxWithReason(nil, reg, actor.ID, pc, "usd", 100_000, false, 0, "") != 100_000 {
		t.Fatal("expected nil ws income guard to return gross")
	}

	// Verify expanded CountryHealthProfile CMNN/NCD multipliers and DefaultSovereignFiscalForISO breadth.
	for _, iso := range []string{"USA", "DEU", "JPN", "NGA", "IND", "BRA", "SGP", "TUR", "GBR", "FRA", "CAN", "AUS", "ZAF", "MEX", "IDN", "EGY", "ARG", "ETH", "KEN", "VNM", "POL", "SWE", "NOR", "KOR", "SAU", "ARE", "ITA", "ESP", "NLD", "CHE", "BEL", "AUT", "DNK", "FIN", "IRL", "PRT", "GRC", "CZE", "HUN", "ROU", "UKR", "RUS", "CHN", "TWN", "HKG", "THA", "MYS", "PHL", "PAK", "BGD", "COL", "CHL", "PER", "NZL", "ISR", "QAT", "KWT", "MAR", "GHA", "TZA", "UGA", "SEN", "CIV", "ZZZ"} {
		hp := modern.HealthProfileForISO(iso, "europe", 25000, 75)
		if hp.CMNNHazardMult <= 0 || hp.NCDHazardMult <= 0 {
			t.Fatalf("expected positive CMNN/NCD multipliers for %s, got %+v", iso, hp)
		}
		debt, _, _ := modern.DefaultSovereignFiscalForISO(iso)
		if debt <= 0 {
			t.Fatalf("expected positive Debt/GDP for %s, got %.2f", iso, debt)
		}
	}
	hpOverride := modern.HealthProfileFor(modern.CountryComponent{
		ISO3: "NGA", Region: "sub_saharan_africa", CMNNHazardMult: 2.1, NCDHazardMult: 0.75,
	})
	if hpOverride.CMNNHazardMult != 2.1 || hpOverride.NCDHazardMult != 0.75 {
		t.Fatalf("expected HealthProfileFor to honor explicit CMNN/NCD overrides, got %+v", hpOverride)
	}
}

func TestV220AssetClassERPAndRemoteGeoLocalization(t *testing.T) {
	t.Parallel()

	if modern.AssetClassAnnualERP(modern.AssetClassIndexETF) <= modern.AssetClassAnnualERP(modern.AssetClassGold) {
		t.Fatal("expected IndexETF ERP > Gold ERP")
	}
	if cryptoERP := modern.AssetClassAnnualERP(modern.AssetClassCrypto); cryptoERP < 0.03 || cryptoERP > 0.06 {
		t.Fatalf("expected calibrated realistic Crypto ERP in [0.03, 0.06], got %.4f", cryptoERP)
	}
	if modern.AssetClassAnnualERP(modern.AssetClassSectorEquity) <= 0 || modern.AssetClassAnnualERP(modern.AssetClassCommodity) <= 0 {
		t.Fatal("expected positive ERP for sector equity and commodities")
	}

	// Remote geo localization clamps cleanly between 0.15 and 0.90 via geometric wage blend; on-site stays 1.0.
	if loc := modern.RemoteGeoLocalizationMult("onsite", 300, 5000); loc != 1.0 {
		t.Fatalf("expected onsite remote mult 1.0, got %.3f", loc)
	}
	low := modern.RemoteGeoLocalizationMult(modern.RemoteGlobal, 300, 5000)
	mid := modern.RemoteGeoLocalizationMult(modern.RemoteGlobal, 2500, 5000)
	high := modern.RemoteGeoLocalizationMult(modern.RemoteGlobal, 6000, 5000)
	if low < 0.15 || low > 0.25 {
		t.Fatalf("expected low remote localization near 0.16, got %.3f", low)
	}
	if !(low < mid && mid < high) || high > 0.9001 {
		t.Fatalf("expected monotonic remote localization <= 0.90: low=%.3f mid=%.3f high=%.3f", low, mid, high)
	}
}

func TestV220FinancialInclusionSecondaryAndRDMoatCaps(t *testing.T) {
	t.Parallel()

	// Financial inclusion credit adjustment penalizes underbanked markets and is neutral for >= 0.80.
	downLow, spreadLow, limLow := modern.FinancialInclusionCreditAdjustment(0.20)
	if downLow <= 0 || spreadLow <= 0 || limLow >= 1.0 {
		t.Fatalf("expected underwriting friction for 20%% account ownership, got down=%d spread=%.4f lim=%.3f", downLow, spreadLow, limLow)
	}
	downHigh, spreadHigh, limHigh := modern.FinancialInclusionCreditAdjustment(0.95)
	if downHigh != 0 || spreadHigh != 0 || limHigh != 1.0 {
		t.Fatalf("expected neutral underwriting for 95%% account ownership, got down=%d spread=%.4f lim=%.3f", downHigh, spreadHigh, limHigh)
	}

	// Secondary completion chance stays bounded in (0, 1] and increases with national completion rate.
	pLow := modern.SecondaryCompletionChance(0.30, 0.70, modern.FamilyClassExtremePoverty, 0.30, modern.ChildSchoolPublic, 20.0)
	pHigh := modern.SecondaryCompletionChance(0.95, 0.98, modern.FamilyClassAffluent, 0.0, modern.ChildSchoolPrivate, 40.0)
	if !(pLow > 0 && pLow < pHigh && pHigh <= 1.0) {
		t.Fatalf("unexpected secondary completion gradient: low=%.3f high=%.3f", pLow, pHigh)
	}

	// R&D moat caps remain strictly bounded even with many completed programs.
	fc := modern.FirmComponent{}
	for range 12 {
		fc.RDPrograms = append(fc.RDPrograms,
			modern.RDProgram{Kind: modern.RDKindAdjacentSKU, Completed: true, StartTick: 10},
			modern.RDProgram{Kind: modern.RDKindBreakthrough, Completed: true, StartTick: 10},
		)
	}
	_, revAdd, shareAdd, _, hasPatent := modern.ComputeRDMoatEffects(fc, 20)
	if !hasPatent || revAdd > 0.4501 || shareAdd > 0.3001 {
		t.Fatalf("expected R&D moat caps <= (0.45, 0.30) & hasPatent=true, got (%.3f, %.3f, %v)", revAdd, shareAdd, hasPatent)
	}

	// Expanded sovereign fiscal table covers 85+ sovereigns with distinct Debt/GDP ratios.
	jpnDebt, _, _ := modern.DefaultSovereignFiscalForISO("JPN")
	cheDebt, _, _ := modern.DefaultSovereignFiscalForISO("CHE")
	braDebt, _, _ := modern.DefaultSovereignFiscalForISO("BRA")
	if !(jpnDebt > braDebt && braDebt > cheDebt) {
		t.Fatalf("expected JPN > BRA > CHE Debt/GDP, got JPN=%.2f BRA=%.2f CHE=%.2f", jpnDebt, braDebt, cheDebt)
	}
}

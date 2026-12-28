package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"

	"birthseed/internal/storage"
)

func buildV4SampleBundle(t *testing.T) (storage.WorldDataBundleV3, storage.WorldDataV4Tables) {
	t.Helper()
	countries := []storage.WorldCountryRecord{
		{
			ISO3: "DEU", NameEN: "Germany", NameRU: "Германия", Region: "europe",
			CurrencyCode: "EUR", CurrencySymbol: "€", BaseFX: 0.92, Population: 84_000_000,
			AnnualBirths: 700_000, GDPPerCapitaUSD: 54_000, LifeExpectancy: 81.2,
			IncomeGini: 0.31, WealthGini: 0.72, Tier: "active",
		},
		{
			ISO3: "USA", NameEN: "United States", NameRU: "США", Region: "north_america",
			CurrencyCode: "USD", CurrencySymbol: "$", BaseFX: 1.0, Population: 335_000_000,
			AnnualBirths: 3_600_000, GDPPerCapitaUSD: 82_000, LifeExpectancy: 78.4,
			IncomeGini: 0.41, WealthGini: 0.85, Tier: "active",
		},
	}
	cities := []storage.WorldCityRecord{
		{
			ID: "modern:city:berlin", CountryISO3: "DEU", NameEN: "Berlin", NameRU: "Берлин",
			Population: 3_700_000, Latitude: 52.52, Longitude: 13.405, TZOffset: 1,
			MedianFormalWage: 360_000, CostOfLivingMult: 1.0, PropertyIndex: 1.0, RentIndex: 1.0,
			MonthlyDepthUSD: 1_000_000_000, IsCapital: true, BuildingCodeResilience: 0.85, Tier: "active",
		},
		{
			ID: "modern:city:nyc", CountryISO3: "USA", NameEN: "New York", NameRU: "Нью-Йорк",
			Population: 8_500_000, Latitude: 40.71, Longitude: -74.01, TZOffset: -5,
			MedianFormalWage: 550_000, CostOfLivingMult: 1.4, PropertyIndex: 1.6, RentIndex: 1.5,
			MonthlyDepthUSD: 5_000_000_000, IsCapital: false, BuildingCodeResilience: 0.82, Tier: "active",
		},
	}
	bundleV3 := storage.WorldDataBundleV3{
		Countries: countries,
		Cities:    cities,
		Historical: []storage.HistoricalSeriesPoint{
			{CountryISO3: "DEU", Year: 2026, GDPPerCapitaUSD: 54_000, LifeExpectancy: 81.2, EnergyCleanShare: 0.48},
		},
		Attributions: []storage.DataAttribution{
			{SourceID: "worldbank_v2", Name: "World Bank", License: "CC BY 4.0", URL: "https://data.worldbank.org", Citation: "World Bank"},
		},
	}
	v4 := storage.WorldDataV4Tables{
		AgeSexPopulation: []storage.CountryAgeSexPopulationRow{
			{CountryISO3: "USA", Sex: "male", AgeBin: 5, PopCount: 11_200_000, CohortEduMean: 13.5, CohortLaborPartRate: 0.84, UrbanShare: 0.83},
			{CountryISO3: "DEU", Sex: "female", AgeBin: 0, PopCount: 340_000, CohortEduMean: 0.0, CohortLaborPartRate: 0.0, UrbanShare: 0.78},
			{CountryISO3: "DEU", Sex: "male", AgeBin: 0, PopCount: 355_000, CohortEduMean: 0.0, CohortLaborPartRate: 0.0, UrbanShare: 0.78},
		},
		SexLifeTables: []storage.CountrySexLifeTableRow{
			{CountryISO3: "USA", Sex: "male", LifeExpectancy: 75.8, BrassAlpha: 0.08, BrassBeta: 1.02, ResidualScalar: 0.94, QXJSON: `[0.006,0.001]`, InfantQ0: 0.006, Under5Q4: 0.007, MMRPer100K: 0, CMNNShare: 0.05, NCDShare: 0.84, InjuryShare: 0.11, SuicideRatePer100K: 22.8},
			{CountryISO3: "USA", Sex: "female", LifeExpectancy: 81.1, BrassAlpha: -0.02, BrassBeta: 0.99, ResidualScalar: 0.96, QXJSON: `[0.004,0.001]`, InfantQ0: 0.004, Under5Q4: 0.005, MMRPer100K: 22.0, CMNNShare: 0.04, NCDShare: 0.89, InjuryShare: 0.07, SuicideRatePer100K: 6.1},
			{CountryISO3: "DEU", Sex: "male", LifeExpectancy: 78.9, BrassAlpha: 0.01, BrassBeta: 1.00, ResidualScalar: 0.95, QXJSON: `[0.003,0.001]`, InfantQ0: 0.003, Under5Q4: 0.004, MMRPer100K: 0, CMNNShare: 0.04, NCDShare: 0.88, InjuryShare: 0.08, SuicideRatePer100K: 15.2},
			{CountryISO3: "DEU", Sex: "female", LifeExpectancy: 83.4, BrassAlpha: -0.12, BrassBeta: 0.98, ResidualScalar: 0.97, QXJSON: "", InfantQ0: 0.003, Under5Q4: 0.004, MMRPer100K: 4.0, CMNNShare: 0.04, NCDShare: 0.91, InjuryShare: 0.05, SuicideRatePer100K: 5.1},
		},
		FertilityUnion: []storage.CountryFertilityUnionRow{
			{CountryISO3: "USA", ASFR1549JSON: `[0.014,0.056,0.094,0.098,0.054,0.012,0.001]`, HadwigerA: 1.62, HadwigerB: 2.8, HadwigerC: 29.4, SMAMMale: 30.2, SMAMFemale: 28.4, ChildMarriageU18: 0.005, ConsensualUnionShare: 0.14, AgeLeaveHomeMale: 23.1, AgeLeaveHomeFemale: 22.0, MultigenHHShare: 0.07, SingleHHShare: 0.29},
			{CountryISO3: "DEU", ASFR1549JSON: "", HadwigerA: 1.46, HadwigerB: 3.1, HadwigerC: 31.2, SMAMMale: 34.1, SMAMFemale: 31.7, ChildMarriageU18: 0.0, ConsensualUnionShare: 0.18, AgeLeaveHomeMale: 24.4, AgeLeaveHomeFemale: 23.1, MultigenHHShare: 0.03, SingleHHShare: 0.41},
		},
		GenderLawNorms: []storage.CountryGenderLawNormRow{
			{CountryISO3: "USA", Year: 2026, WBLMobility: 100, WBLWorkplace: 100, WBLPay: 75, WBLMarriage: 100, WBLParenthood: 80, WBLAssets: 100, WBLPension: 100, SIGIFamilyCode: 0.12, SIGIPhysicalIntegrity: 0.18, GenderWageGap: 0.16, PaidMaternityWks: 0, PaidPaternityWks: 0},
			{CountryISO3: "DEU", Year: 2026, WBLMobility: 100, WBLWorkplace: 100, WBLPay: 100, WBLMarriage: 100, WBLParenthood: 100, WBLAssets: 100, WBLPension: 100, SIGIFamilyCode: 0.08, SIGIPhysicalIntegrity: 0.11, GenderWageGap: 0.14, PaidMaternityWks: 14, PaidPaternityWks: 8},
		},
		SectorStructure: []storage.CountrySectorStructureRow{
			{CountryISO3: "DEU", SectorID: "tech", GDPShare: 0.08, EmpShare: 0.05, InformalShare: 0.03, LaborShareOfVA: 0.62, TFPLevel: 1.15, CapitalIntensity: 0.44, ExportShare: 0.35, ImportEnergyDep: 0.12, IORowJSON: `[0.1,0.05]`},
			{CountryISO3: "DEU", SectorID: "finance", GDPShare: 0.05, EmpShare: 0.04, InformalShare: 0.01, LaborShareOfVA: 0.54, TFPLevel: 1.10, CapitalIntensity: 0.40, ExportShare: 0.22, ImportEnergyDep: 0.04, IORowJSON: ""},
		},
		OccupationWages: []storage.CountryOccupationWageRow{
			{CountryISO3: "USA", SectorID: "tech", SkillTier: "15-1252", P10WageMult: 1.25, P50WageMult: 2.15, P90WageMult: 3.35, WeeklyHoursMean: 41.2, AutomationTaskExposure: 0.42, RemoteFeasibility: 0.88, UnionDensity: 0.03},
			{CountryISO3: "USA", SectorID: "finance", SkillTier: "15-1252", P10WageMult: 1.15, P50WageMult: 1.95, P90WageMult: 3.10, WeeklyHoursMean: 42.0, AutomationTaskExposure: 0.48, RemoteFeasibility: 0.78, UnionDensity: 0.02},
			{CountryISO3: "USA", SectorID: "consumer", SkillTier: "41-2031", P10WageMult: 0.42, P50WageMult: 0.56, P90WageMult: 0.84, WeeklyHoursMean: 34.5, AutomationTaskExposure: 0.31, RemoteFeasibility: 0.05, UnionDensity: 0.04},
			{CountryISO3: "DEU", SectorID: "tech", SkillTier: "15-1252", P10WageMult: 1.10, P50WageMult: 1.85, P90WageMult: 2.70, WeeklyHoursMean: 39.0, AutomationTaskExposure: 0.40, RemoteFeasibility: 0.82, UnionDensity: 0.14},
		},
		IncomeWealthDecile: []storage.CountryIncomeWealthDecileRow{
			{CountryISO3: "DEU", IncomeSharesD1D10JSON: `[0.035,0.052,0.064,0.075,0.086,0.097,0.110,0.126,0.149,0.206]`, Poverty215: 0.002, Poverty365: 0.003, Poverty685: 0.006, Bottom50WealthShare: 0.04, Top10WealthShare: 0.59, Top1WealthShare: 0.28, IntergenMobilityIGE: 0.32, HomeownershipRate: 0.49, HHDebtToGDP: 0.55},
			{CountryISO3: "USA", IncomeSharesD1D10JSON: "", Poverty215: 0.010, Poverty365: 0.012, Poverty685: 0.018, Bottom50WealthShare: 0.02, Top10WealthShare: 0.71, Top1WealthShare: 0.35, IntergenMobilityIGE: 0.47, HomeownershipRate: 0.66, HHDebtToGDP: 0.74},
		},
		HistoricalPanel: []storage.CountryHistoricalPanelRow{
			{CountryISO3: "DEU", Year: 1990, RealGDPPC2011GK: 25_400, CPIAnnual: 0.027, LifeExpE0: 75.3, TFR: 1.45, PopTotal: 79_400_000, UrbanPct: 0.73, SchoolingYrs: 10.6, PolityWGIProxy: 0.92, EnergyCleanShare: 0.06},
			{CountryISO3: "DEU", Year: 1960, RealGDPPC2011GK: 12_300, CPIAnnual: 0.015, LifeExpE0: 69.5, TFR: 2.37, PopTotal: 72_800_000, UrbanPct: 0.71, SchoolingYrs: 8.4, PolityWGIProxy: 0.88, EnergyCleanShare: 0.02},
		},
		GovernanceConflict: []storage.CountryGovernanceConflictRow{
			{CountryISO3: "USA", Year: 2026, WGIVA: 0.87, WGIPV: 0.04, WGIGE: 1.24, WGIRQ: 1.38, WGIRL: 1.35, WGICC: 1.12, CPIScore: 69, UCDPBattleDeaths: 0, ConflictState: 0, CoupHazardPrior: 0.001, PrisonRate100K: 531, LPILogisticsScore: 3.8},
			{CountryISO3: "DEU", Year: 2026, WGIVA: 1.44, WGIPV: 0.62, WGIGE: 1.21, WGIRQ: 1.52, WGIRL: 1.55, WGICC: 1.82, CPIScore: 78, UCDPBattleDeaths: 0, ConflictState: 0, CoupHazardPrior: 0.0, PrisonRate100K: 67, LPILogisticsScore: 4.1},
		},
		BilateralCorridors: []storage.BilateralCorridorRow{
			{OriginISO3: "USA", DestISO3: "DEU", MigrantStock: 155_000, RefugeeStock: 100, AsylumRecogRate: 0.05, RemittanceUSD: 620_000_000, RemitCostPct: 0.032, VisaTier: 1, TradeIntensity: 0.045, BorderShared: false, DistKm: 6385, CorridorMortalityRate: 0.0},
			{OriginISO3: "DEU", DestISO3: "USA", MigrantStock: 560_000, RefugeeStock: 50, AsylumRecogRate: 0.02, RemittanceUSD: 1_100_000_000, RemitCostPct: 0.028, VisaTier: 1, TradeIntensity: 0.062, BorderShared: false, DistKm: 6385, CorridorMortalityRate: 0.0},
			{OriginISO3: "DEU", DestISO3: "DEU", MigrantStock: 0, RefugeeStock: 0, AsylumRecogRate: 0.0, RemittanceUSD: 0, RemitCostPct: 0.0, VisaTier: 0, TradeIntensity: 0.0, BorderShared: true, DistKm: 0, CorridorMortalityRate: 0.0},
		},
		CityClimateInfra: []storage.CityClimateInfraRow{
			{CityID: "modern:city:berlin", HorizonYear: 2050, TempMeanC: 11.4, WetbulbDaysGT30: 1.2, PrecipAnom: 0.04, WaterStressIndex: 0.35, Flood100YrDepthM: 0.42, CoastalSLRRisk: 0.0, PopDensityKm2: 4200, UrbanDegGHSL: 30, AirportConnectivity: 0.86, BroadbandMbps: 240, RTTMs: 14, InternetPenetration: 0.96},
			{CityID: "modern:city:berlin", HorizonYear: 2026, TempMeanC: 9.8, WetbulbDaysGT30: 0.3, PrecipAnom: 0.0, WaterStressIndex: 0.28, Flood100YrDepthM: 0.35, CoastalSLRRisk: 0.0, PopDensityKm2: 4100, UrbanDegGHSL: 30, AirportConnectivity: 0.84, BroadbandMbps: 165, RTTMs: 16, InternetPenetration: 0.93},
			{CityID: "modern:city:nyc", HorizonYear: 2026, TempMeanC: 13.1, WetbulbDaysGT30: 2.1, PrecipAnom: 0.02, WaterStressIndex: 0.22, Flood100YrDepthM: 1.15, CoastalSLRRisk: 0.42, PopDensityKm2: 11_300, UrbanDegGHSL: 30, AirportConnectivity: 0.98, BroadbandMbps: 260, RTTMs: 12, InternetPenetration: 0.94},
		},
		WellbeingTimeuse: []storage.CountryWellbeingTimeuseRow{
			{CountryISO3: "DEU", Sex: "male", AgeBand: "25_54", CantrilLadder: 6.72, SocialSupportIdx: 0.90, LonelinessPrev: 0.14, DepressionPrev: 0.08, PaidWorkMinDay: 345, UnpaidCareMinDay: 115, LeisureMinDay: 280, SleepMinDay: 490, CommuteMinDay: 42},
			{CountryISO3: "DEU", Sex: "female", AgeBand: "25_54", CantrilLadder: 6.84, SocialSupportIdx: 0.92, LonelinessPrev: 0.15, DepressionPrev: 0.10, PaidWorkMinDay: 245, UnpaidCareMinDay: 215, LeisureMinDay: 270, SleepMinDay: 495, CommuteMinDay: 35},
		},
	}
	return bundleV3, v4
}

func TestV500WorldDataV4RoundTripAll12TablesAndDigestDeterminism(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	bundleV3, v4 := buildV4SampleBundle(t)

	// Digest determinism: reversing input slices must produce the exact same SHA-256 digest.
	d1 := storage.ComputeWorldDataV4Digest(v4)
	if len(d1) != 64 {
		t.Fatalf("ComputeWorldDataV4Digest len=%d, want 64", len(d1))
	}
	v4Rev := v4
	v4Rev.AgeSexPopulation = []storage.CountryAgeSexPopulationRow{v4.AgeSexPopulation[2], v4.AgeSexPopulation[1], v4.AgeSexPopulation[0]}
	v4Rev.SexLifeTables = []storage.CountrySexLifeTableRow{v4.SexLifeTables[3], v4.SexLifeTables[2], v4.SexLifeTables[1], v4.SexLifeTables[0]}
	v4Rev.FertilityUnion = []storage.CountryFertilityUnionRow{v4.FertilityUnion[1], v4.FertilityUnion[0]}
	v4Rev.GenderLawNorms = []storage.CountryGenderLawNormRow{v4.GenderLawNorms[1], v4.GenderLawNorms[0]}
	v4Rev.SectorStructure = []storage.CountrySectorStructureRow{v4.SectorStructure[1], v4.SectorStructure[0]}
	v4Rev.OccupationWages = []storage.CountryOccupationWageRow{v4.OccupationWages[3], v4.OccupationWages[2], v4.OccupationWages[1], v4.OccupationWages[0]}
	v4Rev.IncomeWealthDecile = []storage.CountryIncomeWealthDecileRow{v4.IncomeWealthDecile[1], v4.IncomeWealthDecile[0]}
	v4Rev.HistoricalPanel = []storage.CountryHistoricalPanelRow{v4.HistoricalPanel[1], v4.HistoricalPanel[0]}
	v4Rev.GovernanceConflict = []storage.CountryGovernanceConflictRow{v4.GovernanceConflict[1], v4.GovernanceConflict[0]}
	v4Rev.BilateralCorridors = []storage.BilateralCorridorRow{v4.BilateralCorridors[2], v4.BilateralCorridors[1], v4.BilateralCorridors[0]}
	v4Rev.CityClimateInfra = []storage.CityClimateInfraRow{v4.CityClimateInfra[2], v4.CityClimateInfra[1], v4.CityClimateInfra[0]}
	v4Rev.WellbeingTimeuse = []storage.CountryWellbeingTimeuseRow{v4.WellbeingTimeuse[1], v4.WellbeingTimeuse[0]}
	if d2 := storage.ComputeWorldDataV4Digest(v4Rev); d2 != d1 {
		t.Fatalf("ComputeWorldDataV4Digest not order-invariant: %s vs %s", d1, d2)
	}

	// Nil vs empty slice equivalence in digest.
	dEmpty1 := storage.ComputeWorldDataV4Digest(storage.WorldDataV4Tables{})
	dEmpty2 := storage.ComputeWorldDataV4Digest(storage.WorldDataV4Tables{
		OccupationWages: []storage.CountryOccupationWageRow{},
		SexLifeTables:   []storage.CountrySexLifeTableRow{},
	})
	if dEmpty1 != dEmpty2 || dEmpty1 == d1 {
		t.Fatalf("empty v4 digest mismatch: %q vs %q (non-empty=%q)", dEmpty1, dEmpty2, d1)
	}

	// JSON and YAML omitempty round-trip check on WorldDataV4Tables.
	rawJSON, err := json.Marshal(storage.WorldDataV4Tables{})
	if err != nil || string(rawJSON) != "{}" {
		t.Fatalf("empty WorldDataV4Tables JSON=%q err=%v, want {}", string(rawJSON), err)
	}
	rawYAML, err := yaml.Marshal(storage.WorldDataV4Tables{})
	if err != nil || string(rawYAML) != "{}\n" {
		t.Fatalf("empty WorldDataV4Tables YAML=%q err=%v, want {}\\n", string(rawYAML), err)
	}

	dbPath := filepath.Join(t.TempDir(), "worlddata_v4.sqlite")
	if err := storage.WriteWorldDataSQLiteV4(ctx, dbPath, bundleV3, v4); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV4: %v", err)
	}

	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore(v4): %v", err)
	}
	defer func() { _ = store.Close() }()

	if !store.HasSchemaV4Tables(ctx) {
		t.Fatal("expected HasSchemaV4Tables=true on Schema v4 DB")
	}
	if storage.WorldDataSchemaVersion != 3 || storage.WorldDataSchemaVersionV4 != 4 {
		t.Fatalf("schema constants drifted: v3=%d v4=%d", storage.WorldDataSchemaVersion, storage.WorldDataSchemaVersionV4)
	}
	gotV3Digest, err := store.SchemaDigest(ctx)
	wantV3Digest := storage.ComputeWorldDataDigest(bundleV3)
	if err != nil || gotV3Digest != wantV3Digest {
		t.Fatalf("SchemaDigest = (%q, %v), want %q", gotV3Digest, err, wantV3Digest)
	}
	gotV4Digest, err := store.SchemaV4Digest(ctx)
	if err != nil || gotV4Digest != d1 {
		t.Fatalf("SchemaV4Digest = (%q, %v), want %q", gotV4Digest, err, d1)
	}

	// Verify filtered queries across all 12 tables (case-insensitive ISO3 normalization + exact cityID).
	ageSex, err := store.AgeSexPopulation(ctx, "deu")
	if err != nil || len(ageSex) != 2 || ageSex[0].Sex != "female" || ageSex[1].Sex != "male" {
		t.Fatalf("AgeSexPopulation(deu): %+v err=%v", ageSex, err)
	}
	sexLT, err := store.SexLifeTables(ctx, "DEU")
	if err != nil || len(sexLT) != 2 || sexLT[0].Sex != "female" || sexLT[0].QXJSON != "[]" || sexLT[0].ResidualScalar != 0.97 || sexLT[1].Sex != "male" {
		t.Fatalf("SexLifeTables(DEU): %+v err=%v", sexLT, err)
	}
	fert, err := store.FertilityUnion(ctx, "USA")
	if err != nil || len(fert) != 1 || fert[0].HadwigerA != 1.62 || fert[0].SMAMFemale != 28.4 {
		t.Fatalf("FertilityUnion(USA): %+v err=%v", fert, err)
	}
	law, err := store.GenderLawNorm(ctx, "DEU")
	if err != nil || len(law) != 1 || law[0].WBLPay != 100 || law[0].PaidPaternityWks != 8 {
		t.Fatalf("GenderLawNorm(DEU): %+v err=%v", law, err)
	}
	sec, err := store.SectorStructure(ctx, "DEU")
	if err != nil || len(sec) != 2 || sec[0].SectorID != "finance" || sec[0].IORowJSON != "[]" || sec[1].SectorID != "tech" {
		t.Fatalf("SectorStructure(DEU): %+v err=%v", sec, err)
	}
	occ, err := store.OccupationWages(ctx, "usa")
	if err != nil || len(occ) != 3 || occ[0].SectorID != "consumer" || occ[1].SectorID != "finance" || occ[2].SkillTier != "15-1252" || occ[2].P90WageMult != 3.35 {
		t.Fatalf("OccupationWages(usa): %+v err=%v", occ, err)
	}
	dec, err := store.IncomeWealthDeciles(ctx, "DEU")
	if err != nil || len(dec) != 1 || dec[0].Top1WealthShare != 0.28 || dec[0].IntergenMobilityIGE != 0.32 {
		t.Fatalf("IncomeWealthDeciles(DEU): %+v err=%v", dec, err)
	}
	histP, err := store.HistoricalPanel(ctx, "DEU")
	if err != nil || len(histP) != 2 || histP[0].Year != 1960 || histP[1].Year != 1990 {
		t.Fatalf("HistoricalPanel(DEU): %+v err=%v", histP, err)
	}
	gov, err := store.GovernanceConflict(ctx, "DEU")
	if err != nil || len(gov) != 1 || gov[0].CPIScore != 78 || gov[0].LPILogisticsScore != 4.1 {
		t.Fatalf("GovernanceConflict(DEU): %+v err=%v", gov, err)
	}
	corr, err := store.BilateralCorridors(ctx, "DEU")
	if err != nil || len(corr) != 2 || corr[0].DestISO3 != "DEU" || !corr[0].BorderShared || corr[1].DestISO3 != "USA" || corr[1].MigrantStock != 560_000 || corr[1].BorderShared {
		t.Fatalf("BilateralCorridors(DEU): %+v err=%v", corr, err)
	}
	clim, err := store.CityClimateInfra(ctx, "modern:city:berlin")
	if err != nil || len(clim) != 2 || clim[0].HorizonYear != 2026 || clim[1].HorizonYear != 2050 || clim[1].BroadbandMbps != 240 {
		t.Fatalf("CityClimateInfra(berlin): %+v err=%v", clim, err)
	}
	wb, err := store.WellbeingTimeuse(ctx, "DEU")
	if err != nil || len(wb) != 2 || wb[0].Sex != "female" || wb[0].UnpaidCareMinDay != 215 {
		t.Fatalf("WellbeingTimeuse(DEU): %+v err=%v", wb, err)
	}

	// ReadV4Tables whole-graph round-trip must reproduce identical digest and exact rows.
	readAll, err := store.ReadV4Tables(ctx)
	if err != nil {
		t.Fatalf("ReadV4Tables: %v", err)
	}
	if got := storage.ComputeWorldDataV4Digest(readAll); got != d1 {
		t.Fatalf("ReadV4Tables digest mismatch: %q vs %q", got, d1)
	}
	// Second round-trip through WriteWorldDataSQLiteV4 with explicit preset v3 digest is a byte-stable fixed point.
	dbPath2 := filepath.Join(t.TempDir(), "worlddata_v4_rt.sqlite")
	bundleWithPresetDigest := bundleV3
	bundleWithPresetDigest.SchemaDigest = wantV3Digest
	if err := storage.WriteWorldDataSQLiteV4(ctx, dbPath2, bundleWithPresetDigest, readAll); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV4 round2: %v", err)
	}
	store2, err := storage.OpenWorldDataStore(ctx, dbPath2)
	if err != nil {
		t.Fatalf("OpenWorldDataStore round2: %v", err)
	}
	defer func() { _ = store2.Close() }()
	if d, err := store2.SchemaDigest(ctx); err != nil || d != wantV3Digest {
		t.Fatalf("round2 SchemaDigest = (%q, %v), want %q", d, err, wantV3Digest)
	}
	readAll2, err := store2.ReadV4Tables(ctx)
	if err != nil || !reflect.DeepEqual(readAll, readAll2) {
		t.Fatalf("ReadV4Tables second round-trip mismatch: err=%v", err)
	}
}

func TestV500WorldDataV3DBReturnsEmptyV4SlicesCleanly(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	bundleV3, _ := buildV4SampleBundle(t)
	dbV3 := filepath.Join(t.TempDir(), "worlddata_v3.sqlite")
	if err := storage.WriteWorldDataSQLiteV3(ctx, dbV3, bundleV3); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3: %v", err)
	}
	store, err := storage.OpenWorldDataStore(ctx, dbV3)
	if err != nil {
		t.Fatalf("OpenWorldDataStore(v3): %v", err)
	}
	defer func() { _ = store.Close() }()

	if store.HasSchemaV4Tables(ctx) {
		t.Fatal("expected HasSchemaV4Tables=false on Schema v3 DB")
	}
	if dig, err := store.SchemaV4Digest(ctx); err != nil || dig != "" {
		t.Fatalf("SchemaV4Digest on v3 DB = (%q, %v), want (\"\", nil)", dig, err)
	}
	if all, err := store.ReadV4Tables(ctx); err != nil || len(all.OccupationWages) != 0 {
		t.Fatalf("ReadV4Tables on v3 DB = (%+v, %v), want empty nil err", all, err)
	}
	if rows, err := store.AgeSexPopulation(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("AgeSexPopulation v3: %v %v", rows, err)
	}
	if rows, err := store.SexLifeTables(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("SexLifeTables v3: %v %v", rows, err)
	}
	if rows, err := store.FertilityUnion(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("FertilityUnion v3: %v %v", rows, err)
	}
	if rows, err := store.GenderLawNorm(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("GenderLawNorm v3: %v %v", rows, err)
	}
	if rows, err := store.SectorStructure(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("SectorStructure v3: %v %v", rows, err)
	}
	if rows, err := store.OccupationWages(ctx, "USA"); err != nil || len(rows) != 0 {
		t.Fatalf("OccupationWages v3: %v %v", rows, err)
	}
	if rows, err := store.IncomeWealthDeciles(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("IncomeWealthDeciles v3: %v %v", rows, err)
	}
	if rows, err := store.HistoricalPanel(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("HistoricalPanel v3: %v %v", rows, err)
	}
	if rows, err := store.GovernanceConflict(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("GovernanceConflict v3: %v %v", rows, err)
	}
	if rows, err := store.BilateralCorridors(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("BilateralCorridors v3: %v %v", rows, err)
	}
	if rows, err := store.CityClimateInfra(ctx, "modern:city:berlin"); err != nil || len(rows) != 0 {
		t.Fatalf("CityClimateInfra v3: %v %v", rows, err)
	}
	if rows, err := store.WellbeingTimeuse(ctx, "DEU"); err != nil || len(rows) != 0 {
		t.Fatalf("WellbeingTimeuse v3: %v %v", rows, err)
	}
}

func TestV500WorldDataV4ErrorAndConstraintPaths(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	bundleV3, v4 := buildV4SampleBundle(t)
	tmp := t.TempDir()

	// Empty path & unwritable parent directory.
	if err := storage.WriteWorldDataSQLiteV4(ctx, "", bundleV3, v4); err == nil {
		t.Fatal("expected error for empty dbPath")
	}
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := storage.WriteWorldDataSQLiteV4(ctx, filepath.Join(blocker, "sub", "db.sqlite"), bundleV3, v4); err == nil {
		t.Fatal("expected mkdir error for unwritable dir")
	}

	// Cancelled context fails cleanly.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := storage.WriteWorldDataSQLiteV4(cancelCtx, filepath.Join(tmp, "cancel.sqlite"), bundleV3, v4); err == nil {
		t.Fatal("expected cancelled context failure")
	}

	// FK and CHECK constraint errors across v4 tables.
	badCases := []struct {
		name string
		mod  func(*storage.WorldDataV4Tables)
	}{
		{"age_sex_bad_sex", func(t *storage.WorldDataV4Tables) {
			t.AgeSexPopulation = []storage.CountryAgeSexPopulationRow{{CountryISO3: "DEU", Sex: "other", AgeBin: 0}}
		}},
		{"sex_life_fk", func(t *storage.WorldDataV4Tables) {
			t.SexLifeTables = []storage.CountrySexLifeTableRow{{CountryISO3: "ZZZ", Sex: "male"}}
		}},
		{"fertility_fk", func(t *storage.WorldDataV4Tables) {
			t.FertilityUnion = []storage.CountryFertilityUnionRow{{CountryISO3: "ZZZ"}}
		}},
		{"gender_law_fk", func(t *storage.WorldDataV4Tables) {
			t.GenderLawNorms = []storage.CountryGenderLawNormRow{{CountryISO3: "ZZZ"}}
		}},
		{"sector_fk", func(t *storage.WorldDataV4Tables) {
			t.SectorStructure = []storage.CountrySectorStructureRow{{CountryISO3: "ZZZ", SectorID: "tech"}}
		}},
		{"occ_fk", func(t *storage.WorldDataV4Tables) {
			t.OccupationWages = []storage.CountryOccupationWageRow{{CountryISO3: "ZZZ", SectorID: "tech", SkillTier: "15-1252"}}
		}},
		{"deciles_fk", func(t *storage.WorldDataV4Tables) {
			t.IncomeWealthDecile = []storage.CountryIncomeWealthDecileRow{{CountryISO3: "ZZZ"}}
		}},
		{"hist_fk", func(t *storage.WorldDataV4Tables) {
			t.HistoricalPanel = []storage.CountryHistoricalPanelRow{{CountryISO3: "ZZZ", Year: 1990}}
		}},
		{"gov_check", func(t *storage.WorldDataV4Tables) {
			t.GovernanceConflict = []storage.CountryGovernanceConflictRow{{CountryISO3: "DEU", ConflictState: 9}}
		}},
		{"corridor_fk", func(t *storage.WorldDataV4Tables) {
			t.BilateralCorridors = []storage.BilateralCorridorRow{{OriginISO3: "DEU", DestISO3: "ZZZ"}}
		}},
		{"climate_fk", func(t *storage.WorldDataV4Tables) {
			t.CityClimateInfra = []storage.CityClimateInfraRow{{CityID: "modern:city:nope", HorizonYear: 2026}}
		}},
		{"wellbeing_check", func(t *storage.WorldDataV4Tables) {
			t.WellbeingTimeuse = []storage.CountryWellbeingTimeuseRow{{CountryISO3: "DEU", Sex: "invalid", AgeBand: "25_54"}}
		}},
	}
	for _, tc := range badCases {
		var badV4 storage.WorldDataV4Tables
		tc.mod(&badV4)
		badPath := filepath.Join(tmp, tc.name+".sqlite")
		if err := storage.WriteWorldDataSQLiteV4(ctx, badPath, bundleV3, badV4); err == nil {
			t.Errorf("expected constraint error for %s", tc.name)
		}
		if _, err := os.Stat(badPath + ".tmp"); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("expected failed WriteWorldDataSQLiteV4(%s) to clean up .tmp file, stat err=%v", tc.name, err)
		}
	}

	// Empty v4 tables are valid in Schema v4.
	emptyV4Path := filepath.Join(tmp, "empty_v4.sqlite")
	if err := storage.WriteWorldDataSQLiteV4(ctx, emptyV4Path, bundleV3, storage.WorldDataV4Tables{}); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV4(empty): %v", err)
	}
	store, err := storage.OpenWorldDataStore(ctx, emptyV4Path)
	if err != nil {
		t.Fatalf("OpenWorldDataStore(empty v4): %v", err)
	}
	if !store.HasSchemaV4Tables(ctx) {
		t.Fatal("expected HasSchemaV4Tables=true for empty v4 DB")
	}
	_ = store.Close()

	// Closed store propagates query errors cleanly rather than silently succeeding.
	if store.HasSchemaV4Tables(ctx) {
		t.Fatal("expected HasSchemaV4Tables=false on closed store")
	}
	if _, err := store.SchemaV4Digest(ctx); err == nil {
		t.Fatal("expected SchemaV4Digest error on closed store")
	}
	if _, err := store.OccupationWages(ctx, "USA"); err == nil {
		t.Fatal("expected OccupationWages error on closed store")
	}
	if _, err := store.ReadV4Tables(ctx); err == nil {
		t.Fatal("expected ReadV4Tables error on closed store")
	}

	// Nil store defensive guard.
	var nilStore *storage.WorldDataStore
	if nilStore.HasSchemaV4Tables(ctx) {
		t.Fatal("expected nil store HasSchemaV4Tables=false")
	}
	if dig, err := nilStore.SchemaV4Digest(ctx); err != nil || dig != "" {
		t.Fatalf("nil store SchemaV4Digest = (%q, %v)", dig, err)
	}

	// Unsupported version still rejected with ErrWorldDataSchema.
	badFile := filepath.Join(tmp, "corrupt.sqlite")
	_ = os.WriteFile(badFile, []byte("not sqlite"), 0o600)
	if _, err := storage.OpenWorldDataStore(ctx, badFile); !errors.Is(err, storage.ErrWorldDataSchema) {
		t.Fatalf("expected ErrWorldDataSchema for corrupt file, got %v", err)
	}
}

package modern

import "birthseed/internal/kernel"

type curatedMobilityRule struct {
	prYears       int
	natYears      int
	skilledFeeUSD kernel.Amount
	prFeeUSD      kernel.Amount
	natFeeUSD     kernel.Amount
	graceMo       int
}

// curatedMobilityTop60 encodes statutory Permanent Residency years, naturalization residency years,
// filing fees (USD cents), and work-visa job-loss grace periods for the top-60 global economies & migration hubs (v2.4.0 D5).
var curatedMobilityTop60 = map[string]curatedMobilityRule{
	// North America
	"USA": {prYears: 5, natYears: 5, skilledFeeUSD: 50_000, prFeeUSD: 144_000, natFeeUSD: 76_000, graceMo: 2},
	"CAN": {prYears: 3, natYears: 3, skilledFeeUSD: 20_000, prFeeUSD: 115_000, natFeeUSD: 47_000, graceMo: 3},
	"MEX": {prYears: 4, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 35_000, natFeeUSD: 45_000, graceMo: 3},
	// Western & Northern Europe
	"DEU": {prYears: 5, natYears: 5, skilledFeeUSD: 11_000, prFeeUSD: 12_500, natFeeUSD: 28_000, graceMo: 3},
	"GBR": {prYears: 5, natYears: 5, skilledFeeUSD: 95_000, prFeeUSD: 280_000, natFeeUSD: 190_000, graceMo: 2},
	"FRA": {prYears: 5, natYears: 5, skilledFeeUSD: 11_000, prFeeUSD: 25_000, natFeeUSD: 6_000, graceMo: 3},
	"ITA": {prYears: 5, natYears: 10, skilledFeeUSD: 11_000, prFeeUSD: 20_000, natFeeUSD: 27_000, graceMo: 3},
	"ESP": {prYears: 5, natYears: 10, skilledFeeUSD: 11_000, prFeeUSD: 15_000, natFeeUSD: 11_500, graceMo: 3},
	"NLD": {prYears: 5, natYears: 5, skilledFeeUSD: 11_000, prFeeUSD: 25_000, natFeeUSD: 115_000, graceMo: 3},
	"CHE": {prYears: 5, natYears: 10, skilledFeeUSD: 35_000, prFeeUSD: 45_000, natFeeUSD: 120_000, graceMo: 3},
	"BEL": {prYears: 5, natYears: 5, skilledFeeUSD: 20_000, prFeeUSD: 25_000, natFeeUSD: 16_500, graceMo: 3},
	"SWE": {prYears: 4, natYears: 5, skilledFeeUSD: 11_000, prFeeUSD: 20_000, natFeeUSD: 15_000, graceMo: 3},
	"IRL": {prYears: 5, natYears: 5, skilledFeeUSD: 108_000, prFeeUSD: 55_000, natFeeUSD: 125_000, graceMo: 6},
	"AUT": {prYears: 5, natYears: 10, skilledFeeUSD: 18_000, prFeeUSD: 22_000, natFeeUSD: 140_000, graceMo: 3},
	"NOR": {prYears: 3, natYears: 8, skilledFeeUSD: 60_000, prFeeUSD: 38_000, natFeeUSD: 62_000, graceMo: 6},
	"DNK": {prYears: 8, natYears: 9, skilledFeeUSD: 65_000, prFeeUSD: 68_000, natFeeUSD: 58_000, graceMo: 6},
	"FIN": {prYears: 4, natYears: 8, skilledFeeUSD: 55_000, prFeeUSD: 26_000, natFeeUSD: 54_000, graceMo: 3},
	"PRT": {prYears: 5, natYears: 5, skilledFeeUSD: 11_000, prFeeUSD: 25_000, natFeeUSD: 27_500, graceMo: 4},
	"GRC": {prYears: 5, natYears: 7, skilledFeeUSD: 18_000, prFeeUSD: 20_000, natFeeUSD: 60_000, graceMo: 3},
	// Central & Eastern Europe / Eurasia
	"POL": {prYears: 5, natYears: 8, skilledFeeUSD: 11_000, prFeeUSD: 16_000, natFeeUSD: 25_000, graceMo: 3},
	"CZE": {prYears: 5, natYears: 10, skilledFeeUSD: 12_000, prFeeUSD: 15_000, natFeeUSD: 15_000, graceMo: 2},
	"ROU": {prYears: 5, natYears: 8, skilledFeeUSD: 12_000, prFeeUSD: 15_000, natFeeUSD: 20_000, graceMo: 3},
	"HUN": {prYears: 3, natYears: 8, skilledFeeUSD: 12_000, prFeeUSD: 15_000, natFeeUSD: 15_000, graceMo: 3},
	"TUR": {prYears: 8, natYears: 5, skilledFeeUSD: 15_000, prFeeUSD: 20_000, natFeeUSD: 25_000, graceMo: 3},
	"RUS": {prYears: 3, natYears: 5, skilledFeeUSD: 10_000, prFeeUSD: 10_000, natFeeUSD: 10_000, graceMo: 3},
	"UKR": {prYears: 5, natYears: 5, skilledFeeUSD: 8_000, prFeeUSD: 12_000, natFeeUSD: 15_000, graceMo: 3},
	"KAZ": {prYears: 5, natYears: 5, skilledFeeUSD: 10_000, prFeeUSD: 12_000, natFeeUSD: 15_000, graceMo: 3},
	// Asia-Pacific
	"CHN": {prYears: 5, natYears: 10, skilledFeeUSD: 15_000, prFeeUSD: 25_000, natFeeUSD: 50_000, graceMo: 2},
	"JPN": {prYears: 5, natYears: 5, skilledFeeUSD: 10_000, prFeeUSD: 12_000, natFeeUSD: 15_000, graceMo: 3},
	"IND": {prYears: 5, natYears: 10, skilledFeeUSD: 10_000, prFeeUSD: 15_000, natFeeUSD: 20_000, graceMo: 2},
	"KOR": {prYears: 5, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 20_000, natFeeUSD: 25_000, graceMo: 3},
	"TWN": {prYears: 5, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 32_000, natFeeUSD: 25_000, graceMo: 6},
	"HKG": {prYears: 7, natYears: 7, skilledFeeUSD: 10_000, prFeeUSD: 15_000, natFeeUSD: 45_000, graceMo: 3},
	"SGP": {prYears: 3, natYears: 5, skilledFeeUSD: 25_000, prFeeUSD: 20_000, natFeeUSD: 20_000, graceMo: 1},
	"AUS": {prYears: 3, natYears: 4, skilledFeeUSD: 110_000, prFeeUSD: 310_000, natFeeUSD: 37_000, graceMo: 6},
	"NZL": {prYears: 3, natYears: 5, skilledFeeUSD: 48_000, prFeeUSD: 270_000, natFeeUSD: 30_000, graceMo: 3},
	"IDN": {prYears: 5, natYears: 5, skilledFeeUSD: 15_000, prFeeUSD: 30_000, natFeeUSD: 35_000, graceMo: 2},
	"THA": {prYears: 3, natYears: 5, skilledFeeUSD: 15_000, prFeeUSD: 55_000, natFeeUSD: 30_000, graceMo: 2},
	"MYS": {prYears: 5, natYears: 10, skilledFeeUSD: 15_000, prFeeUSD: 35_000, natFeeUSD: 30_000, graceMo: 2},
	"VNM": {prYears: 3, natYears: 5, skilledFeeUSD: 10_000, prFeeUSD: 15_000, natFeeUSD: 20_000, graceMo: 2},
	"PHL": {prYears: 5, natYears: 10, skilledFeeUSD: 10_000, prFeeUSD: 18_000, natFeeUSD: 20_000, graceMo: 2},
	"BGD": {prYears: 5, natYears: 5, skilledFeeUSD: 7_500, prFeeUSD: 12_000, natFeeUSD: 15_000, graceMo: 2},
	// MENA
	"ARE": {prYears: 5, natYears: 10, skilledFeeUSD: 25_000, prFeeUSD: 45_000, natFeeUSD: 50_000, graceMo: 2},
	"SAU": {prYears: 5, natYears: 10, skilledFeeUSD: 25_000, prFeeUSD: 50_000, natFeeUSD: 50_000, graceMo: 2},
	"QAT": {prYears: 5, natYears: 10, skilledFeeUSD: 20_000, prFeeUSD: 45_000, natFeeUSD: 50_000, graceMo: 3},
	"KWT": {prYears: 5, natYears: 10, skilledFeeUSD: 18_000, prFeeUSD: 40_000, natFeeUSD: 50_000, graceMo: 2},
	"ISR": {prYears: 5, natYears: 5, skilledFeeUSD: 25_000, prFeeUSD: 40_000, natFeeUSD: 35_000, graceMo: 3},
	"EGY": {prYears: 5, natYears: 10, skilledFeeUSD: 8_000, prFeeUSD: 15_000, natFeeUSD: 20_000, graceMo: 2},
	"MAR": {prYears: 5, natYears: 5, skilledFeeUSD: 8_000, prFeeUSD: 15_000, natFeeUSD: 18_000, graceMo: 3},
	// Latin America
	"BRA": {prYears: 4, natYears: 4, skilledFeeUSD: 10_000, prFeeUSD: 18_000, natFeeUSD: 20_000, graceMo: 3},
	"ARG": {prYears: 3, natYears: 3, skilledFeeUSD: 8_000, prFeeUSD: 15_000, natFeeUSD: 15_000, graceMo: 3},
	"COL": {prYears: 5, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 25_000, natFeeUSD: 25_000, graceMo: 3},
	"CHL": {prYears: 3, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 20_000, natFeeUSD: 25_000, graceMo: 3},
	"PER": {prYears: 3, natYears: 3, skilledFeeUSD: 10_000, prFeeUSD: 15_000, natFeeUSD: 20_000, graceMo: 3},
	"URY": {prYears: 3, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 18_000, natFeeUSD: 20_000, graceMo: 3},
	"CRI": {prYears: 3, natYears: 7, skilledFeeUSD: 12_000, prFeeUSD: 25_000, natFeeUSD: 25_000, graceMo: 3},
	"PAN": {prYears: 3, natYears: 5, skilledFeeUSD: 15_000, prFeeUSD: 30_000, natFeeUSD: 35_000, graceMo: 3},
	// Sub-Saharan Africa
	"ZAF": {prYears: 5, natYears: 5, skilledFeeUSD: 12_000, prFeeUSD: 18_000, natFeeUSD: 20_000, graceMo: 3},
	"NGA": {prYears: 5, natYears: 15, skilledFeeUSD: 10_000, prFeeUSD: 20_000, natFeeUSD: 25_000, graceMo: 2},
	"KEN": {prYears: 7, natYears: 7, skilledFeeUSD: 10_000, prFeeUSD: 20_000, natFeeUSD: 25_000, graceMo: 2},
}

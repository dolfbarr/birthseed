package modern

// Canonical 4 national healthcare financing regimes (OECD Health / Eurostat / World Bank WDI).
const (
	HealthRegimeUTF = "utf" // Universal Tax-Funded (Beveridge / NHS)
	HealthRegimeUSI = "usi" // Universal Social Insurance (Bismarck / NHI)
	HealthRegimeMEP = "mep" // Mixed Employer / Public
	HealthRegimeHOP = "hop" // High Out-of-Pocket
)

// Canonical 3 ILO WSPR / U.S. SSA SSPTW / OECD statutory paid sick leave protection tiers.
const (
	PaidSickComprehensive = "comprehensive"
	PaidSickModerate      = "moderate"
	PaidSickMinimal       = "minimal"
)

// CountryHealthProfile stores empirical country healthcare, morbidity, and habit baselines.
type CountryHealthProfile struct {
	Regime          string
	OOPShare        float64
	PaidSickTier    string
	Region          string
	IllnessRiskMult float64
	TobaccoPrev     float64
	AUDPrev         float64
	CMNNHazardMult  float64
	NCDHazardMult   float64
}

type countryHealthSeed struct {
	Regime          string
	OOPShare        float64
	PaidSickTier    string
	Region          string
	IllnessRiskMult float64
	TobaccoPrev     float64
	AUDPrev         float64
}

var countryHealthTable = map[string]countryHealthSeed{
	// North America
	"CAN": {HealthRegimeUTF, 0.15, PaidSickModerate, "north_america", 0.72, 0.12, 0.09},
	"MEX": {HealthRegimeMEP, 0.38, PaidSickModerate, "latin_america_oceania", 1.02, 0.14, 0.05},
	"PRI": {HealthRegimeMEP, 0.12, PaidSickMinimal, "latin_america_oceania", 0.90, 0.11, 0.06},
	"USA": {HealthRegimeMEP, 0.11, PaidSickMinimal, "north_america", 0.92, 0.19, 0.14},

	// Europe
	"ALB": {HealthRegimeHOP, 0.56, PaidSickModerate, "europe", 0.95, 0.22, 0.05},
	"AND": {HealthRegimeUSI, 0.16, PaidSickModerate, "europe", 0.72, 0.21, 0.06},
	"ARM": {HealthRegimeHOP, 0.75, PaidSickModerate, "europe", 0.98, 0.26, 0.05},
	"AUT": {HealthRegimeUSI, 0.19, PaidSickComprehensive, "europe", 0.76, 0.24, 0.12},
	"AZE": {HealthRegimeHOP, 0.62, PaidSickModerate, "europe", 1.04, 0.22, 0.04},
	"BEL": {HealthRegimeUSI, 0.18, PaidSickComprehensive, "europe", 0.76, 0.22, 0.08},
	"BGR": {HealthRegimeUSI, 0.34, PaidSickComprehensive, "europe", 1.05, 0.36, 0.09},
	"BIH": {HealthRegimeUSI, 0.29, PaidSickModerate, "europe", 0.94, 0.35, 0.06},
	"BLR": {HealthRegimeUTF, 0.28, PaidSickComprehensive, "europe", 1.02, 0.29, 0.15},
	"CHE": {HealthRegimeUSI, 0.26, PaidSickComprehensive, "europe", 0.68, 0.23, 0.08},
	"CYP": {HealthRegimeUTF, 0.14, PaidSickModerate, "europe", 0.76, 0.29, 0.05},
	"CZE": {HealthRegimeUSI, 0.14, PaidSickComprehensive, "europe", 0.85, 0.29, 0.11},
	"DEU": {HealthRegimeUSI, 0.13, PaidSickComprehensive, "europe", 0.78, 0.22, 0.08},
	"DNK": {HealthRegimeUTF, 0.14, PaidSickComprehensive, "europe", 0.76, 0.17, 0.09},
	"ESP": {HealthRegimeUTF, 0.21, PaidSickComprehensive, "europe", 0.72, 0.25, 0.07},
	"EST": {HealthRegimeUSI, 0.22, PaidSickComprehensive, "europe", 0.88, 0.25, 0.11},
	"FIN": {HealthRegimeUTF, 0.17, PaidSickComprehensive, "europe", 0.76, 0.19, 0.09},
	"FRA": {HealthRegimeUSI, 0.09, PaidSickComprehensive, "europe", 0.74, 0.30, 0.07},
	"GBR": {HealthRegimeUTF, 0.16, PaidSickModerate, "europe", 0.78, 0.14, 0.09},
	"GEO": {HealthRegimeHOP, 0.45, PaidSickModerate, "europe", 1.00, 0.30, 0.06},
	"GRC": {HealthRegimeUSI, 0.34, PaidSickComprehensive, "europe", 0.78, 0.34, 0.06},
	"HRV": {HealthRegimeUSI, 0.12, PaidSickComprehensive, "europe", 0.88, 0.34, 0.08},
	"HUN": {HealthRegimeUSI, 0.23, PaidSickComprehensive, "europe", 0.98, 0.30, 0.14},
	"IRL": {HealthRegimeUTF, 0.11, PaidSickModerate, "europe", 0.75, 0.18, 0.09},
	"ISL": {HealthRegimeUTF, 0.15, PaidSickComprehensive, "europe", 0.70, 0.12, 0.07},
	"ITA": {HealthRegimeUTF, 0.22, PaidSickComprehensive, "europe", 0.71, 0.22, 0.05},
	"LIE": {HealthRegimeUSI, 0.20, PaidSickModerate, "europe", 0.70, 0.21, 0.07},
	"LTU": {HealthRegimeUSI, 0.31, PaidSickComprehensive, "europe", 0.98, 0.31, 0.12},
	"LUX": {HealthRegimeUSI, 0.09, PaidSickComprehensive, "europe", 0.72, 0.21, 0.09},
	"LVA": {HealthRegimeUSI, 0.32, PaidSickComprehensive, "europe", 0.99, 0.33, 0.12},
	"MCO": {HealthRegimeUSI, 0.14, PaidSickModerate, "europe", 0.68, 0.20, 0.07},
	"MDA": {HealthRegimeHOP, 0.38, PaidSickModerate, "europe", 1.12, 0.28, 0.10},
	"MKD": {HealthRegimeUSI, 0.34, PaidSickModerate, "europe", 0.96, 0.35, 0.05},
	"MLT": {HealthRegimeUTF, 0.28, PaidSickModerate, "europe", 0.74, 0.22, 0.05},
	"MNE": {HealthRegimeUSI, 0.32, PaidSickModerate, "europe", 0.92, 0.34, 0.06},
	"NLD": {HealthRegimeUSI, 0.10, PaidSickComprehensive, "europe", 0.75, 0.20, 0.06},
	"NOR": {HealthRegimeUTF, 0.14, PaidSickComprehensive, "europe", 0.71, 0.14, 0.08},
	"POL": {HealthRegimeUSI, 0.16, PaidSickComprehensive, "europe", 0.90, 0.24, 0.12},
	"PRT": {HealthRegimeUTF, 0.28, PaidSickComprehensive, "europe", 0.76, 0.24, 0.06},
	"ROU": {HealthRegimeUSI, 0.21, PaidSickComprehensive, "europe", 0.98, 0.28, 0.08},
	"RUS": {HealthRegimeUTF, 0.31, PaidSickComprehensive, "europe", 1.08, 0.27, 0.15},
	"SMR": {HealthRegimeUTF, 0.15, PaidSickModerate, "europe", 0.70, 0.20, 0.05},
	"SRB": {HealthRegimeUSI, 0.33, PaidSickModerate, "europe", 0.98, 0.36, 0.07},
	"SVK": {HealthRegimeUSI, 0.19, PaidSickComprehensive, "europe", 0.90, 0.29, 0.10},
	"SVN": {HealthRegimeUSI, 0.12, PaidSickComprehensive, "europe", 0.78, 0.21, 0.09},
	"SWE": {HealthRegimeUTF, 0.13, PaidSickComprehensive, "europe", 0.71, 0.12, 0.08},
	"UKR": {HealthRegimeHOP, 0.48, PaidSickModerate, "europe", 1.15, 0.26, 0.10},

	// East & Central Asia
	"CHN": {HealthRegimeUSI, 0.34, PaidSickModerate, "east_asia", 0.88, 0.24, 0.04},
	"HKG": {HealthRegimeUTF, 0.32, PaidSickModerate, "east_asia", 0.68, 0.10, 0.04},
	"JPN": {HealthRegimeUSI, 0.12, PaidSickModerate, "east_asia", 0.68, 0.18, 0.05},
	"KAZ": {HealthRegimeUSI, 0.30, PaidSickModerate, "east_asia", 1.05, 0.22, 0.06},
	"KGZ": {HealthRegimeHOP, 0.46, PaidSickModerate, "east_asia", 1.12, 0.24, 0.05},
	"KOR": {HealthRegimeUSI, 0.31, PaidSickModerate, "east_asia", 0.70, 0.20, 0.10},
	"MAC": {HealthRegimeUTF, 0.20, PaidSickModerate, "east_asia", 0.68, 0.12, 0.04},
	"MNG": {HealthRegimeMEP, 0.35, PaidSickModerate, "east_asia", 1.16, 0.28, 0.07},
	"PRK": {HealthRegimeUTF, 0.25, PaidSickMinimal, "east_asia", 1.20, 0.24, 0.04},
	"TJK": {HealthRegimeHOP, 0.68, PaidSickMinimal, "east_asia", 1.18, 0.12, 0.03},
	"TKM": {HealthRegimeHOP, 0.74, PaidSickMinimal, "east_asia", 1.22, 0.08, 0.03},
	"TWN": {HealthRegimeUSI, 0.32, PaidSickModerate, "east_asia", 0.74, 0.16, 0.05},
	"UZB": {HealthRegimeHOP, 0.58, PaidSickModerate, "east_asia", 1.12, 0.14, 0.03},

	// South & Southeast Asia
	"AFG": {HealthRegimeHOP, 0.75, PaidSickMinimal, "south_southeast_asia", 1.55, 0.20, 0.01},
	"BGD": {HealthRegimeHOP, 0.75, PaidSickMinimal, "south_southeast_asia", 1.24, 0.32, 0.01},
	"BRN": {HealthRegimeUTF, 0.08, PaidSickModerate, "south_southeast_asia", 0.90, 0.16, 0.01},
	"BTN": {HealthRegimeUTF, 0.18, PaidSickModerate, "south_southeast_asia", 1.18, 0.16, 0.03},
	"IDN": {HealthRegimeHOP, 0.35, PaidSickModerate, "south_southeast_asia", 1.22, 0.35, 0.01},
	"IND": {HealthRegimeHOP, 0.48, PaidSickMinimal, "south_southeast_asia", 1.28, 0.24, 0.04},
	"KHM": {HealthRegimeHOP, 0.55, PaidSickMinimal, "south_southeast_asia", 1.28, 0.18, 0.05},
	"LAO": {HealthRegimeHOP, 0.42, PaidSickMinimal, "south_southeast_asia", 1.32, 0.26, 0.05},
	"LKA": {HealthRegimeMEP, 0.44, PaidSickMinimal, "south_southeast_asia", 0.96, 0.18, 0.04},
	"MDV": {HealthRegimeUTF, 0.15, PaidSickModerate, "south_southeast_asia", 0.85, 0.24, 0.01},
	"MMR": {HealthRegimeHOP, 0.70, PaidSickMinimal, "south_southeast_asia", 1.36, 0.36, 0.04},
	"MYS": {HealthRegimeMEP, 0.37, PaidSickModerate, "south_southeast_asia", 0.98, 0.21, 0.02},
	"NPL": {HealthRegimeHOP, 0.51, PaidSickMinimal, "south_southeast_asia", 1.26, 0.26, 0.03},
	"PAK": {HealthRegimeHOP, 0.57, PaidSickMinimal, "south_southeast_asia", 1.40, 0.18, 0.01},
	"PHL": {HealthRegimeHOP, 0.44, PaidSickMinimal, "south_southeast_asia", 1.22, 0.22, 0.05},
	"SGP": {HealthRegimeUSI, 0.29, PaidSickComprehensive, "south_southeast_asia", 0.70, 0.16, 0.02},
	"THA": {HealthRegimeUTF, 0.10, PaidSickModerate, "south_southeast_asia", 0.96, 0.20, 0.06},
	"TLS": {HealthRegimeUTF, 0.08, PaidSickMinimal, "south_southeast_asia", 1.32, 0.34, 0.03},
	"VNM": {HealthRegimeHOP, 0.39, PaidSickModerate, "south_southeast_asia", 1.04, 0.23, 0.05},

	// MENA
	"ARE": {HealthRegimeMEP, 0.10, PaidSickModerate, "mena", 0.80, 0.15, 0.01},
	"BHR": {HealthRegimeUTF, 0.26, PaidSickModerate, "mena", 0.86, 0.16, 0.01},
	"DZA": {HealthRegimeUTF, 0.31, PaidSickModerate, "mena", 1.00, 0.20, 0.01},
	"EGY": {HealthRegimeHOP, 0.58, PaidSickModerate, "mena", 1.18, 0.24, 0.01},
	"IRN": {HealthRegimeMEP, 0.38, PaidSickModerate, "mena", 0.98, 0.13, 0.01},
	"IRQ": {HealthRegimeHOP, 0.45, PaidSickMinimal, "mena", 1.22, 0.20, 0.01},
	"ISR": {HealthRegimeUSI, 0.20, PaidSickComprehensive, "mena", 0.72, 0.20, 0.05},
	"JOR": {HealthRegimeMEP, 0.29, PaidSickModerate, "mena", 1.02, 0.34, 0.01},
	"KWT": {HealthRegimeUTF, 0.12, PaidSickModerate, "mena", 0.85, 0.19, 0.01},
	"LBN": {HealthRegimeHOP, 0.52, PaidSickMinimal, "mena", 0.98, 0.34, 0.02},
	"LBY": {HealthRegimeHOP, 0.40, PaidSickMinimal, "mena", 1.16, 0.18, 0.01},
	"MAR": {HealthRegimeMEP, 0.38, PaidSickModerate, "mena", 1.04, 0.14, 0.01},
	"MRT": {HealthRegimeHOP, 0.48, PaidSickMinimal, "mena", 1.45, 0.14, 0.01},
	"OMN": {HealthRegimeUTF, 0.10, PaidSickModerate, "mena", 0.92, 0.09, 0.01},
	"PSE": {HealthRegimeHOP, 0.42, PaidSickMinimal, "mena", 1.12, 0.22, 0.01},
	"QAT": {HealthRegimeUTF, 0.12, PaidSickModerate, "mena", 0.78, 0.12, 0.01},
	"SAU": {HealthRegimeUTF, 0.14, PaidSickModerate, "mena", 0.88, 0.15, 0.01},
	"SDN": {HealthRegimeHOP, 0.55, PaidSickMinimal, "mena", 1.48, 0.12, 0.01},
	"SYR": {HealthRegimeHOP, 0.54, PaidSickMinimal, "mena", 1.24, 0.24, 0.01},
	"TUN": {HealthRegimeMEP, 0.36, PaidSickModerate, "mena", 0.98, 0.24, 0.01},
	"TUR": {HealthRegimeMEP, 0.17, PaidSickModerate, "mena", 0.98, 0.29, 0.04},
	"YEM": {HealthRegimeHOP, 0.75, PaidSickMinimal, "mena", 1.50, 0.18, 0.01},

	// Latin America, Caribbean & Oceania (all 40)
	"ARG": {HealthRegimeMEP, 0.25, PaidSickModerate, "latin_america_oceania", 0.96, 0.22, 0.07},
	"ATG": {HealthRegimeUTF, 0.25, PaidSickModerate, "latin_america_oceania", 0.85, 0.08, 0.04},
	"AUS": {HealthRegimeUTF, 0.16, PaidSickComprehensive, "latin_america_oceania", 0.72, 0.12, 0.08},
	"BHS": {HealthRegimeMEP, 0.27, PaidSickModerate, "latin_america_oceania", 0.96, 0.11, 0.05},
	"BLZ": {HealthRegimeUTF, 0.22, PaidSickModerate, "latin_america_oceania", 1.02, 0.10, 0.05},
	"BOL": {HealthRegimeMEP, 0.25, PaidSickMinimal, "latin_america_oceania", 1.25, 0.14, 0.05},
	"BRA": {HealthRegimeUTF, 0.27, PaidSickComprehensive, "latin_america_oceania", 1.00, 0.12, 0.06},
	"BRB": {HealthRegimeUTF, 0.32, PaidSickModerate, "latin_america_oceania", 0.88, 0.08, 0.05},
	"CHL": {HealthRegimeMEP, 0.31, PaidSickModerate, "latin_america_oceania", 0.82, 0.28, 0.06},
	"COL": {HealthRegimeMEP, 0.15, PaidSickModerate, "latin_america_oceania", 0.98, 0.09, 0.06},
	"CRI": {HealthRegimeUSI, 0.22, PaidSickComprehensive, "latin_america_oceania", 0.82, 0.09, 0.05},
	"CUB": {HealthRegimeUTF, 0.10, PaidSickComprehensive, "latin_america_oceania", 0.90, 0.20, 0.05},
	"DMA": {HealthRegimeUTF, 0.29, PaidSickModerate, "latin_america_oceania", 1.05, 0.09, 0.04},
	"DOM": {HealthRegimeMEP, 0.25, PaidSickModerate, "latin_america_oceania", 1.06, 0.10, 0.05},
	"ECU": {HealthRegimeMEP, 0.32, PaidSickModerate, "latin_america_oceania", 0.98, 0.10, 0.05},
	"FJI": {HealthRegimeUTF, 0.15, PaidSickModerate, "latin_america_oceania", 1.24, 0.22, 0.04},
	"GRD": {HealthRegimeUTF, 0.30, PaidSickModerate, "latin_america_oceania", 0.98, 0.10, 0.04},
	"GTM": {HealthRegimeHOP, 0.56, PaidSickMinimal, "latin_america_oceania", 1.18, 0.12, 0.05},
	"GUY": {HealthRegimeMEP, 0.32, PaidSickModerate, "latin_america_oceania", 1.18, 0.12, 0.05},
	"HND": {HealthRegimeHOP, 0.52, PaidSickMinimal, "latin_america_oceania", 1.16, 0.12, 0.05},
	"HTI": {HealthRegimeHOP, 0.45, PaidSickMinimal, "latin_america_oceania", 1.62, 0.08, 0.04},
	"JAM": {HealthRegimeMEP, 0.18, PaidSickModerate, "latin_america_oceania", 1.12, 0.10, 0.04},
	"KNA": {HealthRegimeUTF, 0.30, PaidSickModerate, "latin_america_oceania", 1.08, 0.10, 0.04},
	"LCA": {HealthRegimeUTF, 0.32, PaidSickModerate, "latin_america_oceania", 1.05, 0.11, 0.05},
	"NIC": {HealthRegimeHOP, 0.36, PaidSickMinimal, "latin_america_oceania", 1.04, 0.12, 0.05},
	"NZL": {HealthRegimeUTF, 0.12, PaidSickComprehensive, "latin_america_oceania", 0.74, 0.11, 0.08},
	"PAN": {HealthRegimeMEP, 0.28, PaidSickModerate, "latin_america_oceania", 0.90, 0.06, 0.05},
	"PER": {HealthRegimeMEP, 0.29, PaidSickModerate, "latin_america_oceania", 0.98, 0.08, 0.05},
	"PNG": {HealthRegimeUTF, 0.09, PaidSickMinimal, "latin_america_oceania", 1.48, 0.32, 0.03},
	"PRY": {HealthRegimeMEP, 0.38, PaidSickMinimal, "latin_america_oceania", 1.08, 0.12, 0.05},
	"SLB": {HealthRegimeUTF, 0.08, PaidSickMinimal, "latin_america_oceania", 1.22, 0.34, 0.03},
	"SLV": {HealthRegimeMEP, 0.27, PaidSickMinimal, "latin_america_oceania", 1.08, 0.09, 0.05},
	"SUR": {HealthRegimeMEP, 0.22, PaidSickModerate, "latin_america_oceania", 1.08, 0.16, 0.05},
	"TON": {HealthRegimeUTF, 0.11, PaidSickMinimal, "latin_america_oceania", 1.18, 0.30, 0.03},
	"TTO": {HealthRegimeMEP, 0.36, PaidSickModerate, "latin_america_oceania", 1.02, 0.18, 0.05},
	"URY": {HealthRegimeUSI, 0.16, PaidSickComprehensive, "latin_america_oceania", 0.88, 0.20, 0.06},
	"VCT": {HealthRegimeUTF, 0.28, PaidSickModerate, "latin_america_oceania", 1.14, 0.11, 0.05},
	"VEN": {HealthRegimeHOP, 0.45, PaidSickMinimal, "latin_america_oceania", 1.14, 0.14, 0.05},
	"VUT": {HealthRegimeUTF, 0.08, PaidSickMinimal, "latin_america_oceania", 1.20, 0.22, 0.03},
	"WSM": {HealthRegimeUTF, 0.10, PaidSickMinimal, "latin_america_oceania", 1.16, 0.26, 0.03},

	// Sub-Saharan Africa (all 41)
	"AGO": {HealthRegimeHOP, 0.38, PaidSickMinimal, "sub_saharan_africa", 1.65, 0.09, 0.04},
	"BDI": {HealthRegimeHOP, 0.35, PaidSickMinimal, "sub_saharan_africa", 1.68, 0.09, 0.04},
	"BEN": {HealthRegimeHOP, 0.48, PaidSickMinimal, "sub_saharan_africa", 1.66, 0.07, 0.03},
	"BFA": {HealthRegimeHOP, 0.36, PaidSickMinimal, "sub_saharan_africa", 1.68, 0.11, 0.04},
	"BWA": {HealthRegimeUTF, 0.08, PaidSickModerate, "sub_saharan_africa", 1.45, 0.18, 0.05},
	"CIV": {HealthRegimeHOP, 0.40, PaidSickMinimal, "sub_saharan_africa", 1.75, 0.11, 0.04},
	"CMR": {HealthRegimeHOP, 0.68, PaidSickMinimal, "sub_saharan_africa", 1.68, 0.08, 0.05},
	"COD": {HealthRegimeHOP, 0.42, PaidSickMinimal, "sub_saharan_africa", 1.75, 0.12, 0.04},
	"COG": {HealthRegimeHOP, 0.46, PaidSickMinimal, "sub_saharan_africa", 1.56, 0.14, 0.05},
	"CPV": {HealthRegimeMEP, 0.24, PaidSickModerate, "sub_saharan_africa", 1.02, 0.10, 0.04},
	"DJI": {HealthRegimeHOP, 0.35, PaidSickMinimal, "sub_saharan_africa", 1.52, 0.12, 0.02},
	"ETH": {HealthRegimeHOP, 0.37, PaidSickMinimal, "sub_saharan_africa", 1.48, 0.05, 0.03},
	"GAB": {HealthRegimeMEP, 0.22, PaidSickModerate, "sub_saharan_africa", 1.42, 0.14, 0.06},
	"GHA": {HealthRegimeHOP, 0.36, PaidSickMinimal, "sub_saharan_africa", 1.56, 0.04, 0.04},
	"GIN": {HealthRegimeHOP, 0.58, PaidSickMinimal, "sub_saharan_africa", 1.72, 0.09, 0.03},
	"GMB": {HealthRegimeHOP, 0.38, PaidSickMinimal, "sub_saharan_africa", 1.56, 0.12, 0.03},
	"KEN": {HealthRegimeMEP, 0.24, PaidSickMinimal, "sub_saharan_africa", 1.54, 0.10, 0.05},
	"LBR": {HealthRegimeHOP, 0.48, PaidSickMinimal, "sub_saharan_africa", 1.64, 0.09, 0.04},
	"LSO": {HealthRegimeMEP, 0.15, PaidSickMinimal, "sub_saharan_africa", 1.88, 0.16, 0.06},
	"MDG": {HealthRegimeHOP, 0.38, PaidSickMinimal, "sub_saharan_africa", 1.48, 0.18, 0.03},
	"MLI": {HealthRegimeHOP, 0.42, PaidSickMinimal, "sub_saharan_africa", 1.72, 0.10, 0.03},
	"MOZ": {HealthRegimeHOP, 0.35, PaidSickMinimal, "sub_saharan_africa", 1.66, 0.14, 0.04},
	"MUS": {HealthRegimeMEP, 0.42, PaidSickModerate, "sub_saharan_africa", 1.02, 0.18, 0.04},
	"MWI": {HealthRegimeHOP, 0.35, PaidSickMinimal, "sub_saharan_africa", 1.56, 0.10, 0.04},
	"NAM": {HealthRegimeMEP, 0.09, PaidSickModerate, "sub_saharan_africa", 1.50, 0.14, 0.06},
	"NER": {HealthRegimeHOP, 0.48, PaidSickMinimal, "sub_saharan_africa", 1.62, 0.07, 0.02},
	"NGA": {HealthRegimeHOP, 0.72, PaidSickMinimal, "sub_saharan_africa", 1.85, 0.05, 0.03},
	"RWA": {HealthRegimeUSI, 0.12, PaidSickMinimal, "sub_saharan_africa", 1.42, 0.12, 0.05},
	"SEN": {HealthRegimeHOP, 0.44, PaidSickMinimal, "sub_saharan_africa", 1.42, 0.07, 0.02},
	"SLE": {HealthRegimeHOP, 0.55, PaidSickMinimal, "sub_saharan_africa", 1.68, 0.14, 0.04},
	"SOM": {HealthRegimeHOP, 0.65, PaidSickMinimal, "sub_saharan_africa", 1.82, 0.08, 0.01},
	"SSD": {HealthRegimeHOP, 0.60, PaidSickMinimal, "sub_saharan_africa", 1.86, 0.09, 0.02},
	"SWZ": {HealthRegimeMEP, 0.10, PaidSickMinimal, "sub_saharan_africa", 1.68, 0.09, 0.05},
	"SYC": {HealthRegimeUTF, 0.08, PaidSickModerate, "sub_saharan_africa", 1.05, 0.18, 0.06},
	"TCD": {HealthRegimeHOP, 0.58, PaidSickMinimal, "sub_saharan_africa", 1.92, 0.08, 0.02},
	"TGO": {HealthRegimeHOP, 0.62, PaidSickMinimal, "sub_saharan_africa", 1.62, 0.08, 0.03},
	"TZA": {HealthRegimeHOP, 0.35, PaidSickMinimal, "sub_saharan_africa", 1.48, 0.09, 0.05},
	"UGA": {HealthRegimeHOP, 0.38, PaidSickMinimal, "sub_saharan_africa", 1.58, 0.08, 0.06},
	"ZAF": {HealthRegimeMEP, 0.08, PaidSickModerate, "sub_saharan_africa", 1.46, 0.20, 0.08},
	"ZMB": {HealthRegimeMEP, 0.12, PaidSickMinimal, "sub_saharan_africa", 1.54, 0.12, 0.05},
	"ZWE": {HealthRegimeHOP, 0.36, PaidSickMinimal, "sub_saharan_africa", 1.62, 0.12, 0.04},
}

// HealthProfileFor resolves a country's 4-regime health profile, zero-value safe for legacy saves.
func HealthProfileFor(cc CountryComponent) CountryHealthProfile {
	prof := HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
	if cc.HealthcareRegime != "" {
		prof.Regime = cc.HealthcareRegime
	}
	if cc.HealthcareOOPShare > 0 {
		prof.OOPShare = clampApt(cc.HealthcareOOPShare, 0.08, 0.75)
	}
	if cc.PaidSickTier != "" {
		prof.PaidSickTier = cc.PaidSickTier
	}
	if cc.Region != "" {
		prof.Region = cc.Region
	}
	if cc.IllnessRiskMult > 0 {
		prof.IllnessRiskMult = clampApt(cc.IllnessRiskMult, 0.65, 2.30)
	}
	if cc.CMNNHazardMult > 0 {
		prof.CMNNHazardMult = clampApt(cc.CMNNHazardMult, 0.45, 3.00)
	} else {
		prof.CMNNHazardMult = prof.IllnessRiskMult
	}
	if cc.NCDHazardMult > 0 {
		prof.NCDHazardMult = clampApt(cc.NCDHazardMult, 0.50, 2.20)
	} else {
		prof.NCDHazardMult = prof.IllnessRiskMult
	}
	if cc.TobaccoPrev > 0 {
		prof.TobaccoPrev = clampApt(cc.TobaccoPrev, 0.02, 0.45)
	}
	if cc.AUDPrev > 0 {
		prof.AUDPrev = clampApt(cc.AUDPrev, 0.01, 0.20)
	}
	return prof
}

// HealthProfileForISO returns deterministic health baselines (OECD Health / Eurostat / U.S. CDC / UN WPP 2024) for any ISO3 sovereign.
func HealthProfileForISO(iso3, region string, gdpPerCapita, lifeExp float64) CountryHealthProfile {
	if base, ok := countryHealthTable[iso3]; ok {
		reg := base.Region
		if region != "" {
			reg = region
		}
		return CountryHealthProfile{
			Regime:          base.Regime,
			OOPShare:        base.OOPShare,
			PaidSickTier:    base.PaidSickTier,
			Region:          reg,
			IllnessRiskMult: base.IllnessRiskMult,
			TobaccoPrev:     base.TobaccoPrev,
			AUDPrev:         base.AUDPrev,
			CMNNHazardMult:  base.IllnessRiskMult,
			NCDHazardMult:   base.IllnessRiskMult,
		}
	}
	if lifeExp <= 40 {
		lifeExp = 72.0
	}
	illness := clampApt(1.0+(76.0-lifeExp)*0.045, 0.65, 2.30)
	var regime, sick string
	var oop float64
	switch {
	case gdpPerCapita >= 28_000:
		regime = HealthRegimeUTF
		oop = 0.16
		sick = PaidSickComprehensive
	case gdpPerCapita >= 10_000:
		regime = HealthRegimeMEP
		oop = 0.28
		sick = PaidSickModerate
	default:
		regime = HealthRegimeHOP
		oop = 0.48
		sick = PaidSickMinimal
	}
	return CountryHealthProfile{
		Regime:          regime,
		OOPShare:        oop,
		PaidSickTier:    sick,
		Region:          region,
		IllnessRiskMult: illness,
		TobaccoPrev:     0.18,
		AUDPrev:         0.05,
		CMNNHazardMult:  illness,
		NCDHazardMult:   illness,
	}
}

// HealthRegimePricingTier adapts the 4 healthcare regimes to the 3 v0.10.5 insurance pricing tiers.
func HealthRegimePricingTier(regime string) string {
	switch regime {
	case HealthRegimeUTF, HealthRegimeUSI:
		return HealthcareRegimeUniversal
	case HealthRegimeMEP:
		return HealthcareRegimeMixedEmployer
	case HealthRegimeHOP:
		return HealthcareRegimeOutOfPocket
	default:
		return HealthcareRegimeUniversal
	}
}

// PaidSickRatio returns monthly salary replacement [0..1] for monthIdx (1-indexed) on medical leave.
func PaidSickRatio(tier string, monthIdx int, isFormal, hasInsurance bool) float64 {
	if monthIdx <= 0 {
		monthIdx = 1
	}
	switch tier {
	case PaidSickComprehensive:
		if monthIdx == 1 {
			return 1.00
		}
		if monthIdx <= 12 {
			return 0.75
		}
		return 0.0
	case PaidSickModerate:
		if monthIdx == 1 {
			return 0.70
		}
		if monthIdx <= 6 {
			return 0.55
		}
		return 0.0
	default: // PaidSickMinimal
		if monthIdx == 1 && (isFormal || hasInsurance) {
			return 0.50
		}
		return 0.0
	}
}

// EffectiveMedicalOOPFraction returns net patient out-of-pocket multiplier [0.05..1.00]
// factoring country HealthcareRegime, OOPShare, formal coverage, and active insurance items.
func EffectiveMedicalOOPFraction(prof CountryHealthProfile, agg ItemAggregateEffects, hasFormalJob, privateCare bool) float64 {
	if privateCare {
		frac := 1.0
		if agg.MedicalCostDiscount > 0 {
			frac *= 1.0 - agg.MedicalCostDiscount
		} else if prof.Regime == HealthRegimeUTF || prof.Regime == HealthRegimeUSI {
			frac = 0.45
		}
		return clampApt(frac, 0.05, 1.00)
	}
	base := clampApt(prof.OOPShare, 0.08, 0.75)
	if prof.Regime == HealthRegimeMEP && !hasFormalJob && agg.MedicalCostDiscount <= 0 {
		base = clampApt(base*2.2, 0.35, 0.85)
	}
	if agg.MedicalCostDiscount > 0 {
		base *= 1.0 - agg.MedicalCostDiscount
	}
	return clampApt(base, 0.05, 0.85)
}

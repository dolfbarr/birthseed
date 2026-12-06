package modern

import (
	"slices"
	"strings"
)

// SameSexUnionTier classifies statutory same-sex partnership recognition (GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC §2.1).
type SameSexUnionTier string

const (
	UnionMarriageEqual       SameSexUnionTier = "marriage_equal"       // ME (40)
	UnionCivilUnion          SameSexUnionTier = "civil_union"          // CU (13)
	UnionUnrecognizedLegal   SameSexUnionTier = "unrecognized_legal"   // UL (74)
	UnionCriminalizedPrison  SameSexUnionTier = "criminalized_prison"  // CP (49)
	UnionCriminalizedCapital SameSexUnionTier = "criminalized_capital" // CC (10)
)

// SameSexParentingTier classifies domestic same-sex adoption and ART access (§2.2).
type SameSexParentingTier string

const (
	ParentingJointAdoptionART SameSexParentingTier = "joint_adoption_art"   // JA (40)
	ParentingStepchildLimited SameSexParentingTier = "stepchild_or_limited" // SL (13)
	ParentingProhibited       SameSexParentingTier = "prohibited"           // PR (133)
)

// SurrogacyRegime classifies statutory domestic/extraterritorial surrogacy regulation (§2.3).
type SurrogacyRegime string

const (
	SurrogacyCommercialPermitted SurrogacyRegime = "commercial_permitted" // COM (4)
	SurrogacyAltruisticOnly      SurrogacyRegime = "altruistic_only"      // ALT (15)
	SurrogacyHeteroOnly          SurrogacyRegime = "hetero_only"          // HET (16)
	SurrogacyBanned              SurrogacyRegime = "banned"               // BAN (151)
)

// GenderLGRTier classifies legal gender marker change access (§2.4A).
type GenderLGRTier string

const (
	GenderLGRSelfID     GenderLGRTier = "self_id"              // S (27)
	GenderLGRMedGated   GenderLGRTier = "medical_gated"        // M (49)
	GenderLGRRestricted GenderLGRTier = "restricted_or_banned" // R (110)
)

// GenderMedTier classifies adult clinical gender-affirming medical access (§2.4B).
type GenderMedTier string

const (
	GenderMedAccessible    GenderMedTier = "accessible"     // A (34)
	GenderMedClinicalGated GenderMedTier = "clinical_gated" // G (68)
	GenderMedBanned        GenderMedTier = "banned"         // B (84)
)

// ForeignUnionRecognition classifies host treatment of foreign same-sex marriages/unions (§2.1B).
type ForeignUnionRecognition string

const (
	ForeignUnionFullMarriage      ForeignUnionRecognition = "full_marriage"       // FM (41)
	ForeignUnionConvertCivilUnion ForeignUnionRecognition = "convert_civil_union" // CU (11)
	ForeignUnionResidencyOnly     ForeignUnionRecognition = "residency_only"      // RO (7)
	ForeignUnionUnrecognized      ForeignUnionRecognition = "unrecognized"        // UN (127)
)

// CountryIdentityFamilyLaw encodes the neutral 5-axis family, partnership, parenting, and gender law record for 186 sovereigns.
type CountryIdentityFamilyLaw struct {
	ISO3                       string                      `json:"iso3"`
	UnionTier                  SameSexUnionTier            `json:"union_tier"`
	PublicExpressionRestricted bool                        `json:"public_expression_restricted,omitempty"`
	ForeignUnionRec            ForeignUnionRecognition     `json:"foreign_union_rec"`
	ParentingTier              SameSexParentingTier        `json:"parenting_tier"`
	Surrogacy                  SurrogacyRegime             `json:"surrogacy"`
	ExtraterritorialSurrBan    bool                        `json:"extraterritorial_surr_ban,omitempty"`
	GenderLGR                  GenderLGRTier               `json:"gender_lgr"`
	GenderMed                  GenderMedTier               `json:"gender_med"`
	SocialAcceptanceBand       uint8                       `json:"social_acceptance_band"` // 1..5 (Williams GAI)
	CityUnionOverrides         map[string]SameSexUnionTier `json:"city_union_overrides,omitempty"`
}

func makeLaw(
	iso3 string,
	u SameSexUnionTier,
	exprRestr bool,
	p SameSexParentingTier,
	s SurrogacyRegime,
	lgr GenderLGRTier,
	med GenderMedTier,
	gai uint8,
	frec ForeignUnionRecognition,
) CountryIdentityFamilyLaw {
	rec := CountryIdentityFamilyLaw{
		ISO3:                       iso3,
		UnionTier:                  u,
		PublicExpressionRestricted: exprRestr || u == UnionCriminalizedPrison || u == UnionCriminalizedCapital,
		ForeignUnionRec:            frec,
		ParentingTier:              p,
		Surrogacy:                  s,
		GenderLGR:                  lgr,
		GenderMed:                  med,
		SocialAcceptanceBand:       gai,
	}
	if iso3 == "ITA" {
		rec.ExtraterritorialSurrBan = true
	}
	if iso3 == "NGA" {
		rec.CityUnionOverrides = map[string]SameSexUnionTier{
			"world:city:nga_kano": UnionCriminalizedCapital,
		}
	}
	return rec
}

const (
	me = UnionMarriageEqual
	cu = UnionCivilUnion
	ul = UnionUnrecognizedLegal
	cp = UnionCriminalizedPrison
	cc = UnionCriminalizedCapital

	ja = ParentingJointAdoptionART
	sl = ParentingStepchildLimited
	pr = ParentingProhibited

	surCom = SurrogacyCommercialPermitted
	surAlt = SurrogacyAltruisticOnly
	surHet = SurrogacyHeteroOnly
	surBan = SurrogacyBanned

	lgrS = GenderLGRSelfID
	lgrM = GenderLGRMedGated
	lgrR = GenderLGRRestricted

	medA = GenderMedAccessible
	medG = GenderMedClinicalGated
	medB = GenderMedBanned

	recFM = ForeignUnionFullMarriage
	recCU = ForeignUnionConvertCivilUnion
	recRO = ForeignUnionResidencyOnly
	recUN = ForeignUnionUnrecognized
)

var identityFamilyLawByISO3 = map[string]CountryIdentityFamilyLaw{
	// North America (4)
	"CAN": makeLaw("CAN", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"MEX": makeLaw("MEX", me, false, ja, surCom, lgrS, medA, 4, recFM),
	"PRI": makeLaw("PRI", me, false, ja, surCom, lgrM, medA, 4, recFM),
	"USA": makeLaw("USA", me, false, ja, surCom, lgrM, medA, 4, recFM),

	// Europe (47)
	"ALB": makeLaw("ALB", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"AND": makeLaw("AND", me, false, ja, surBan, lgrM, medG, 5, recFM),
	"ARM": makeLaw("ARM", ul, false, pr, surHet, lgrR, medB, 1, recUN),
	"AUT": makeLaw("AUT", me, false, ja, surBan, lgrS, medA, 4, recFM),
	"AZE": makeLaw("AZE", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"BEL": makeLaw("BEL", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"BGR": makeLaw("BGR", ul, true, pr, surBan, lgrR, medG, 3, recRO),
	"BIH": makeLaw("BIH", ul, false, pr, surBan, lgrM, medG, 2, recUN),
	"BLR": makeLaw("BLR", ul, true, pr, surHet, lgrM, medG, 2, recUN),
	"CHE": makeLaw("CHE", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"CYP": makeLaw("CYP", cu, false, sl, surHet, lgrR, medG, 3, recCU),
	"CZE": makeLaw("CZE", cu, false, sl, surHet, lgrM, medG, 4, recCU),
	"DEU": makeLaw("DEU", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"DNK": makeLaw("DNK", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"ESP": makeLaw("ESP", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"EST": makeLaw("EST", me, false, ja, surBan, lgrM, medG, 4, recFM),
	"FIN": makeLaw("FIN", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"FRA": makeLaw("FRA", me, false, ja, surBan, lgrM, medA, 5, recFM),
	"GBR": makeLaw("GBR", me, false, ja, surAlt, lgrM, medG, 5, recFM),
	"GEO": makeLaw("GEO", ul, true, pr, surHet, lgrR, medB, 2, recUN),
	"GRC": makeLaw("GRC", me, false, ja, surHet, lgrM, medG, 4, recFM),
	"HRV": makeLaw("HRV", cu, false, ja, surBan, lgrM, medG, 3, recCU),
	"HUN": makeLaw("HUN", cu, true, pr, surBan, lgrR, medG, 3, recCU),
	"IRL": makeLaw("IRL", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"ISL": makeLaw("ISL", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"ITA": makeLaw("ITA", cu, false, sl, surBan, lgrM, medG, 4, recCU),
	"LIE": makeLaw("LIE", me, false, ja, surBan, lgrM, medG, 5, recFM),
	"LTU": makeLaw("LTU", cu, false, sl, surBan, lgrM, medG, 3, recCU),
	"LUX": makeLaw("LUX", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"LVA": makeLaw("LVA", cu, false, sl, surBan, lgrM, medG, 3, recCU),
	"MCO": makeLaw("MCO", cu, false, sl, surBan, lgrM, medG, 4, recCU),
	"MDA": makeLaw("MDA", ul, false, pr, surBan, lgrM, medG, 1, recUN),
	"MKD": makeLaw("MKD", ul, false, pr, surHet, lgrR, medG, 2, recUN),
	"MLT": makeLaw("MLT", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"MNE": makeLaw("MNE", cu, false, sl, surBan, lgrM, medG, 3, recCU),
	"NLD": makeLaw("NLD", me, false, ja, surAlt, lgrM, medA, 5, recFM),
	"NOR": makeLaw("NOR", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"POL": makeLaw("POL", ul, false, pr, surBan, lgrM, medG, 3, recRO),
	"PRT": makeLaw("PRT", me, false, ja, surAlt, lgrS, medA, 4, recFM),
	"ROU": makeLaw("ROU", ul, false, pr, surBan, lgrM, medG, 3, recRO),
	"RUS": makeLaw("RUS", ul, true, pr, surHet, lgrR, medB, 2, recUN),
	"SMR": makeLaw("SMR", cu, false, sl, surBan, lgrM, medG, 4, recCU),
	"SRB": makeLaw("SRB", ul, false, pr, surBan, lgrM, medG, 3, recUN),
	"SVK": makeLaw("SVK", ul, false, pr, surBan, lgrM, medG, 3, recRO),
	"SVN": makeLaw("SVN", me, false, ja, surBan, lgrM, medG, 4, recFM),
	"SWE": makeLaw("SWE", me, false, ja, surBan, lgrS, medA, 5, recFM),
	"UKR": makeLaw("UKR", ul, false, pr, surHet, lgrM, medG, 3, recUN),

	// East & Central Asia (13)
	"CHN": makeLaw("CHN", ul, true, pr, surBan, lgrM, medG, 3, recUN),
	"HKG": makeLaw("HKG", ul, false, sl, surHet, lgrM, medG, 4, recRO),
	"JPN": makeLaw("JPN", cu, false, sl, surBan, lgrM, medG, 4, recRO),
	"KAZ": makeLaw("KAZ", ul, false, pr, surHet, lgrM, medG, 2, recUN),
	"KGZ": makeLaw("KGZ", ul, true, pr, surHet, lgrR, medB, 1, recUN),
	"KOR": makeLaw("KOR", ul, false, pr, surBan, lgrM, medG, 3, recUN),
	"MAC": makeLaw("MAC", ul, false, pr, surBan, lgrM, medG, 4, recUN),
	"MNG": makeLaw("MNG", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"PRK": makeLaw("PRK", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"TJK": makeLaw("TJK", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"TKM": makeLaw("TKM", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"TWN": makeLaw("TWN", me, false, ja, surBan, lgrM, medA, 4, recFM),
	"UZB": makeLaw("UZB", cp, true, pr, surBan, lgrR, medB, 1, recUN),

	// South & Southeast Asia (19)
	"AFG": makeLaw("AFG", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"BGD": makeLaw("BGD", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"BRN": makeLaw("BRN", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"BTN": makeLaw("BTN", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"IDN": makeLaw("IDN", ul, true, pr, surBan, lgrM, medG, 2, recUN),
	"IND": makeLaw("IND", ul, false, pr, surHet, lgrM, medG, 3, recUN),
	"KHM": makeLaw("KHM", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"LAO": makeLaw("LAO", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"LKA": makeLaw("LKA", cp, true, pr, surBan, lgrM, medG, 2, recUN),
	"MDV": makeLaw("MDV", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"MMR": makeLaw("MMR", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"MYS": makeLaw("MYS", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"NPL": makeLaw("NPL", me, false, sl, surBan, lgrM, medG, 3, recFM),
	"PAK": makeLaw("PAK", cp, true, pr, surBan, lgrM, medB, 1, recUN),
	"PHL": makeLaw("PHL", ul, false, pr, surBan, lgrR, medG, 4, recUN),
	"SGP": makeLaw("SGP", ul, false, pr, surBan, lgrM, medG, 3, recUN),
	"THA": makeLaw("THA", me, false, ja, surHet, lgrR, medA, 4, recFM),
	"TLS": makeLaw("TLS", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"VNM": makeLaw("VNM", ul, false, pr, surHet, lgrM, medG, 3, recUN),

	// Middle East & North Africa (22)
	"ARE": makeLaw("ARE", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"BHR": makeLaw("BHR", ul, true, pr, surBan, lgrR, medB, 2, recUN),
	"DZA": makeLaw("DZA", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"EGY": makeLaw("EGY", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"IRN": makeLaw("IRN", cc, true, pr, surHet, lgrM, medG, 1, recUN),
	"IRQ": makeLaw("IRQ", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"ISR": makeLaw("ISR", cu, false, ja, surAlt, lgrM, medA, 4, recFM),
	"JOR": makeLaw("JOR", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"KWT": makeLaw("KWT", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"LBN": makeLaw("LBN", cp, true, pr, surBan, lgrM, medG, 2, recUN),
	"LBY": makeLaw("LBY", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"MAR": makeLaw("MAR", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"MRT": makeLaw("MRT", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"OMN": makeLaw("OMN", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"PSE": makeLaw("PSE", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"QAT": makeLaw("QAT", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"SAU": makeLaw("SAU", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"SDN": makeLaw("SDN", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"SYR": makeLaw("SYR", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"TUN": makeLaw("TUN", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"TUR": makeLaw("TUR", ul, true, pr, surBan, lgrM, medG, 2, recUN),
	"YEM": makeLaw("YEM", cc, true, pr, surBan, lgrR, medB, 1, recUN),

	// Latin America, Caribbean & Oceania (40)
	"ARG": makeLaw("ARG", me, false, ja, surAlt, lgrS, medA, 4, recFM),
	"ATG": makeLaw("ATG", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"AUS": makeLaw("AUS", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"BHS": makeLaw("BHS", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"BLZ": makeLaw("BLZ", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"BOL": makeLaw("BOL", cu, false, sl, surBan, lgrM, medG, 3, recCU),
	"BRA": makeLaw("BRA", me, false, ja, surAlt, lgrS, medA, 4, recFM),
	"BRB": makeLaw("BRB", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"CHL": makeLaw("CHL", me, false, ja, surBan, lgrS, medA, 4, recFM),
	"COL": makeLaw("COL", me, false, ja, surCom, lgrS, medA, 4, recFM),
	"CRI": makeLaw("CRI", me, false, ja, surBan, lgrS, medA, 4, recFM),
	"CUB": makeLaw("CUB", me, false, ja, surAlt, lgrS, medA, 3, recFM),
	"DMA": makeLaw("DMA", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"DOM": makeLaw("DOM", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"ECU": makeLaw("ECU", me, false, sl, surBan, lgrS, medA, 3, recFM),
	"FJI": makeLaw("FJI", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"GRD": makeLaw("GRD", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"GTM": makeLaw("GTM", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"GUY": makeLaw("GUY", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"HND": makeLaw("HND", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"HTI": makeLaw("HTI", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"JAM": makeLaw("JAM", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"KNA": makeLaw("KNA", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"LCA": makeLaw("LCA", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"NIC": makeLaw("NIC", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"NZL": makeLaw("NZL", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"PAN": makeLaw("PAN", ul, false, pr, surBan, lgrM, medG, 3, recUN),
	"PER": makeLaw("PER", ul, false, pr, surBan, lgrM, medG, 3, recUN),
	"PNG": makeLaw("PNG", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"PRY": makeLaw("PRY", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"SLB": makeLaw("SLB", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"SLV": makeLaw("SLV", ul, false, pr, surBan, lgrR, medG, 2, recUN),
	"SUR": makeLaw("SUR", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"TON": makeLaw("TON", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"TTO": makeLaw("TTO", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"URY": makeLaw("URY", me, false, ja, surAlt, lgrS, medA, 5, recFM),
	"VCT": makeLaw("VCT", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"VEN": makeLaw("VEN", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"VUT": makeLaw("VUT", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"WSM": makeLaw("WSM", cp, true, pr, surBan, lgrR, medB, 2, recUN),

	// Sub-Saharan Africa (41)
	"AGO": makeLaw("AGO", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"BDI": makeLaw("BDI", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"BEN": makeLaw("BEN", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"BFA": makeLaw("BFA", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"BWA": makeLaw("BWA", ul, false, pr, surBan, lgrS, medG, 3, recUN),
	"CIV": makeLaw("CIV", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"CMR": makeLaw("CMR", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"COD": makeLaw("COD", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"COG": makeLaw("COG", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"CPV": makeLaw("CPV", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"DJI": makeLaw("DJI", ul, true, pr, surBan, lgrR, medB, 1, recUN),
	"ETH": makeLaw("ETH", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"GAB": makeLaw("GAB", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"GHA": makeLaw("GHA", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"GIN": makeLaw("GIN", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"GMB": makeLaw("GMB", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"KEN": makeLaw("KEN", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"LBR": makeLaw("LBR", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"LSO": makeLaw("LSO", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"MDG": makeLaw("MDG", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"MLI": makeLaw("MLI", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"MOZ": makeLaw("MOZ", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"MUS": makeLaw("MUS", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"MWI": makeLaw("MWI", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"NAM": makeLaw("NAM", ul, false, pr, surBan, lgrM, medG, 3, recRO),
	"NER": makeLaw("NER", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"NGA": makeLaw("NGA", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"RWA": makeLaw("RWA", ul, false, pr, surBan, lgrR, medB, 2, recUN),
	"SEN": makeLaw("SEN", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"SLE": makeLaw("SLE", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"SOM": makeLaw("SOM", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"SSD": makeLaw("SSD", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"SWZ": makeLaw("SWZ", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"SYC": makeLaw("SYC", ul, false, pr, surBan, lgrR, medG, 3, recUN),
	"TCD": makeLaw("TCD", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"TGO": makeLaw("TGO", cp, true, pr, surBan, lgrR, medB, 2, recUN),
	"TZA": makeLaw("TZA", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"UGA": makeLaw("UGA", cc, true, pr, surBan, lgrR, medB, 1, recUN),
	"ZAF": makeLaw("ZAF", me, false, ja, surAlt, lgrM, medA, 3, recFM),
	"ZMB": makeLaw("ZMB", cp, true, pr, surBan, lgrR, medB, 1, recUN),
	"ZWE": makeLaw("ZWE", cp, true, pr, surBan, lgrR, medB, 1, recUN),
}

// IdentityFamilyLawFor returns the exact 5-axis family and identity law profile for iso3.
func IdentityFamilyLawFor(iso3 string) (CountryIdentityFamilyLaw, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	rec, ok := identityFamilyLawByISO3[code]
	return rec, ok
}

// AllIdentityFamilyLawISO3s returns all mapped sovereign ISO3 codes in ascending order.
func AllIdentityFamilyLawISO3s() []string {
	out := make([]string, 0, len(identityFamilyLawByISO3))
	for k := range identityFamilyLawByISO3 {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// EffectiveUnionTierForCity resolves national or sub-national override union tiers (e.g. nga_kano -> CC).
func EffectiveUnionTierForCity(iso3, cityDefID string) SameSexUnionTier {
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return UnionUnrecognizedLegal
	}
	if cityDefID != "" && law.CityUnionOverrides != nil {
		if ov, has := law.CityUnionOverrides[cityDefID]; has {
			return ov
		}
	}
	return law.UnionTier
}

// CanEnterSameSexUnion reports whether domestic marriage or civil union is open to same-sex couples in iso3.
func CanEnterSameSexUnion(iso3 string) (marry bool, civilUnion bool) {
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return false, false
	}
	switch law.UnionTier {
	case UnionMarriageEqual:
		return true, false
	case UnionCivilUnion:
		return false, true
	default:
		return false, false
	}
}

// NormalizedGender returns a character's canonical gender identity ("woman", "man", or "non_binary").
func NormalizedGender(pc PersonComponent) string {
	switch pc.GenderIdentity {
	case GenderWoman, GenderMan, GenderNonBinary:
		return pc.GenderIdentity
	}
	if pc.BiologicalSex == BioSexFemale {
		return GenderWoman
	}
	return GenderMan
}

// IsSameSexCouple reports whether two persons form a same-sex / non-binary union for statutory law gating.
func IsSameSexCouple(a, b PersonComponent) bool {
	ga := NormalizedGender(a)
	gb := NormalizedGender(b)
	if ga == GenderNonBinary || gb == GenderNonBinary {
		return true
	}
	return ga == gb
}

// EvaluateForeignUnionOnRelocation evaluates foreign same-sex union recognition upon relocating to destISO3.
func EvaluateForeignUnionOnRelocation(destISO3 string, isSameSex bool, isMarriage bool) (localStatus string, spouseVisaEligible bool) {
	if !isSameSex {
		return "full_marriage", true
	}
	law, ok := IdentityFamilyLawFor(destISO3)
	if !ok {
		return "unrecognized", false
	}
	switch law.ForeignUnionRec {
	case ForeignUnionFullMarriage:
		return "full_marriage", true
	case ForeignUnionConvertCivilUnion:
		return "civil_union", true
	case ForeignUnionResidencyOnly:
		if isMarriage {
			return "unrecognized", true
		}
		return "unrecognized", false
	default:
		return "unrecognized", false
	}
}

// CanAccessSurrogacy checks domestic surrogacy eligibility and cross-border legal risk in iso3.
func CanAccessSurrogacy(iso3 string, isSameSex, isMarried, isCitizen bool) (allowed bool, crossBorderRisk bool, reasonKey string) {
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return false, false, "modern.err.surrogacy_banned"
	}
	switch law.Surrogacy {
	case SurrogacyCommercialPermitted:
		return true, false, ""
	case SurrogacyAltruisticOnly:
		return true, false, ""
	case SurrogacyHeteroOnly:
		if isSameSex {
			return false, false, "modern.err.surrogacy_hetero_only"
		}
		if !isMarried {
			return false, false, "modern.err.surrogacy_married_required"
		}
		code := strings.ToUpper(strings.TrimSpace(iso3))
		if (code == "RUS" || code == "IND" || code == "THA" || code == "GRC") && !isCitizen {
			return false, false, "modern.err.surrogacy_citizen_required"
		}
		return true, false, ""
	default:
		return false, law.ExtraterritorialSurrBan, "modern.err.surrogacy_banned"
	}
}

// EligibleForSOGIESCAsylum determines empirical SOGIESC asylum eligibility and calibrated recognition log-odds boost.
func EligibleForSOGIESCAsylum(originISO3, cityDefID, bioSex, genderID, orientation string, documentedPersecution bool) (eligible bool, logOddsBoost float64) {
	law, ok := IdentityFamilyLawFor(originISO3)
	if !ok {
		return false, 0
	}
	tier := EffectiveUnionTierForCity(originISO3, cityDefID)
	defGender := GenderMan
	if bioSex == BioSexFemale {
		defGender = GenderWoman
	}
	trans := genderID != "" && genderID != defGender
	nonHetero := orientation == OrientHomo || orientation == OrientBi

	lgrRestricted := law.GenderLGR == GenderLGRRestricted && law.GenderMed == GenderMedBanned && trans
	unionPersecuted := nonHetero && (tier == UnionCriminalizedPrison || tier == UnionCriminalizedCapital || (law.PublicExpressionRestricted && law.SocialAcceptanceBand <= 2))
	if !lgrRestricted && !unionPersecuted {
		return false, 0
	}

	switch {
	case tier == UnionCriminalizedCapital:
		logOddsBoost += 1.65
	case tier == UnionCriminalizedPrison:
		logOddsBoost += 0.85
	case law.PublicExpressionRestricted && law.GenderMed == GenderMedBanned:
		if lgrRestricted {
			logOddsBoost += 0.90
		} else {
			logOddsBoost += 0.55
		}
	}
	if lgrRestricted && tier != UnionCriminalizedCapital && tier != UnionCriminalizedPrison && !law.PublicExpressionRestricted {
		logOddsBoost += 0.65
	}
	if documentedPersecution {
		logOddsBoost += 1.15
	}
	if law.SocialAcceptanceBand == 1 {
		logOddsBoost += 0.45
	} else if law.SocialAcceptanceBand == 2 {
		logOddsBoost += 0.15
	}
	return true, logOddsBoost
}

// IdentitySocialStressDelta computes sociological host-climate stress delta for GAI bands 1..5 (§2.5 / §4.3).
func IdentitySocialStressDelta(iso3, cityDefID string, hasSameSexPartner, discreetMode, transitionedNonCis bool) float64 {
	if !hasSameSexPartner && !transitionedNonCis {
		return 0
	}
	law, ok := IdentityFamilyLawFor(iso3)
	if !ok {
		return 0
	}
	if discreetMode && hasSameSexPartner && !transitionedNonCis {
		switch law.SocialAcceptanceBand {
		case 1:
			return 0.55
		case 2:
			return 0.35
		case 3:
			return 0.20
		default:
			return 0
		}
	}
	switch law.SocialAcceptanceBand {
	case 5:
		return 0
	case 4:
		if isGlobalHubOrMetro(cityDefID) {
			return 0
		}
		return 0.10
	case 3:
		return 0.40
	case 2:
		return 0.90
	default:
		return 1.60
	}
}

func isGlobalHubOrMetro(cityDefID string) bool {
	return strings.HasPrefix(cityDefID, "modern:city:") ||
		strings.Contains(cityDefID, "london") ||
		strings.Contains(cityDefID, "tokyo") ||
		strings.Contains(cityDefID, "paris") ||
		strings.Contains(cityDefID, "seoul") ||
		strings.Contains(cityDefID, "toronto")
}

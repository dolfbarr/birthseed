package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical retirement wrapper archetypes and tax treatments (v0.16.2).
const (
	WrapperMandatoryProvident    = "mandatory_provident"
	WrapperVoluntaryTaxDeferred  = "voluntary_tax_deferred"
	WrapperPAYGStateOnly         = "payg_state_only"
	WrapperInformalFamilySupport = "informal_family_support"

	RetirementTaxEET = "eet" // Deductible/tax-deferred contributions; taxed upon withdrawal
	RetirementTaxTEE = "tee" // After-tax or provident contributions; tax-free compounding & withdrawal
)

// PensionPolicy defines 186-country calibrated statutory pension & tax-advantaged wrapper rules.
type PensionPolicy struct {
	StatRetireAge       int
	EmpRate             float64
	ErRate              float64
	VestYears           int
	FullYears           int
	NetReplRate         float64
	SocialFloorMult     float64
	WrapperArch         string
	WrapperKey          string
	TaxTreatment        string
	WrapperAnnualCapUSD kernel.Amount
	WrapperMatchRate    float64
	StateMatch          bool
	UnlockAge           int
	EarlyPenaltyRate    float64
}

var curatedPensionPolicies = map[string]PensionPolicy{
	"USA": {StatRetireAge: 67, EmpRate: 0.0620, ErRate: 0.0620, VestYears: 10, FullYears: 35, NetReplRate: 0.51, SocialFloorMult: 0.14, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.usa_401k_ira", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 3_200_000, WrapperMatchRate: 0.04, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"DEU": {StatRetireAge: 67, EmpRate: 0.0930, ErRate: 0.0930, VestYears: 5, FullYears: 45, NetReplRate: 0.53, SocialFloorMult: 0.22, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.deu_riester", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 3_350_000, WrapperMatchRate: 0.15, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	"JPN": {StatRetireAge: 65, EmpRate: 0.0915, ErRate: 0.0915, VestYears: 10, FullYears: 40, NetReplRate: 0.42, SocialFloorMult: 0.18, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.jpn_ideco_nisa", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 2_400_000, WrapperMatchRate: 0.03, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"SGP": {StatRetireAge: 65, EmpRate: 0.2000, ErRate: 0.1700, VestYears: 0, FullYears: 35, NetReplRate: 0.58, SocialFloorMult: 0.14, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.sgp_cpf", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 2_500_000, WrapperMatchRate: 0.00, UnlockAge: 55, EarlyPenaltyRate: 0.15},
	"TUR": {StatRetireAge: 62, EmpRate: 0.0900, ErRate: 0.1100, VestYears: 15, FullYears: 25, NetReplRate: 0.72, SocialFloorMult: 0.10, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.tur_bes", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 800_000, WrapperMatchRate: 0.30, StateMatch: true, UnlockAge: 56, EarlyPenaltyRate: 0.10},
	"NGA": {StatRetireAge: 60, EmpRate: 0.0800, ErRate: 0.1000, VestYears: 0, FullYears: 30, NetReplRate: 0.35, SocialFloorMult: 0.02, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.nga_pencom", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 300_000, WrapperMatchRate: 0.00, UnlockAge: 55, EarlyPenaltyRate: 0.15},
	"GBR": {StatRetireAge: 67, EmpRate: 0.0800, ErRate: 0.0500, VestYears: 10, FullYears: 35, NetReplRate: 0.54, SocialFloorMult: 0.20, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.gbr_isa_sipp", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 3_500_000, WrapperMatchRate: 0.03, UnlockAge: 57, EarlyPenaltyRate: 0.10},
	"FRA": {StatRetireAge: 64, EmpRate: 0.1130, ErRate: 0.1650, VestYears: 10, FullYears: 43, NetReplRate: 0.70, SocialFloorMult: 0.24, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.fra_per", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 2_500_000, WrapperMatchRate: 0.03, UnlockAge: 64, EarlyPenaltyRate: 0.10},
	"CAN": {StatRetireAge: 65, EmpRate: 0.0595, ErRate: 0.0595, VestYears: 1, FullYears: 40, NetReplRate: 0.45, SocialFloorMult: 0.20, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.can_rrsp_tfsa", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 2_960_000, WrapperMatchRate: 0.04, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"AUS": {StatRetireAge: 67, EmpRate: 0.0000, ErRate: 0.1200, VestYears: 0, FullYears: 35, NetReplRate: 0.53, SocialFloorMult: 0.22, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.aus_super", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 2_150_000, WrapperMatchRate: 0.03, UnlockAge: 60, EarlyPenaltyRate: 0.15},
	"CHE": {StatRetireAge: 65, EmpRate: 0.0530, ErRate: 0.0530, VestYears: 1, FullYears: 44, NetReplRate: 0.58, SocialFloorMult: 0.22, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.che_bvg_3a", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 1_600_000, WrapperMatchRate: 0.04, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"NLD": {StatRetireAge: 67, EmpRate: 0.0850, ErRate: 0.1550, VestYears: 1, FullYears: 50, NetReplRate: 0.96, SocialFloorMult: 0.28, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.nld_aow_fund", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 2_200_000, WrapperMatchRate: 0.05, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	"SWE": {StatRetireAge: 67, EmpRate: 0.0700, ErRate: 0.1020, VestYears: 3, FullYears: 40, NetReplRate: 0.62, SocialFloorMult: 0.26, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.swe_isk", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 2_000_000, WrapperMatchRate: 0.04, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	"NOR": {StatRetireAge: 67, EmpRate: 0.0770, ErRate: 0.1410, VestYears: 5, FullYears: 40, NetReplRate: 0.56, SocialFloorMult: 0.28, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.nor_otp_ips", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 1_800_000, WrapperMatchRate: 0.04, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	"RUS": {StatRetireAge: 63, EmpRate: 0.0000, ErRate: 0.2200, VestYears: 15, FullYears: 30, NetReplRate: 0.35, SocialFloorMult: 0.12, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.rus_pds_iis3", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 500_000, WrapperMatchRate: 0.20, StateMatch: true, UnlockAge: 58, EarlyPenaltyRate: 0.10},
	"CHN": {StatRetireAge: 62, EmpRate: 0.0800, ErRate: 0.1600, VestYears: 15, FullYears: 35, NetReplRate: 0.55, SocialFloorMult: 0.08, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.chn_personal", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 200_000, WrapperMatchRate: 0.03, UnlockAge: 58, EarlyPenaltyRate: 0.10},
	"IND": {StatRetireAge: 60, EmpRate: 0.1200, ErRate: 0.1200, VestYears: 10, FullYears: 30, NetReplRate: 0.42, SocialFloorMult: 0.04, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.ind_epf_nps", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 300_000, WrapperMatchRate: 0.02, UnlockAge: 58, EarlyPenaltyRate: 0.15},
	"MYS": {StatRetireAge: 60, EmpRate: 0.1100, ErRate: 0.1200, VestYears: 0, FullYears: 30, NetReplRate: 0.55, SocialFloorMult: 0.08, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.mys_epf", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 800_000, WrapperMatchRate: 0.00, UnlockAge: 55, EarlyPenaltyRate: 0.15},
	"MEX": {StatRetireAge: 65, EmpRate: 0.0200, ErRate: 0.0950, VestYears: 15, FullYears: 25, NetReplRate: 0.58, SocialFloorMult: 0.10, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.mex_afore", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 600_000, WrapperMatchRate: 0.02, UnlockAge: 60, EarlyPenaltyRate: 0.15},
	"BRA": {StatRetireAge: 64, EmpRate: 0.0900, ErRate: 0.2000, VestYears: 15, FullYears: 35, NetReplRate: 0.68, SocialFloorMult: 0.12, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.bra_pgbl_vgbl", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 700_000, WrapperMatchRate: 0.03, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"KOR": {StatRetireAge: 65, EmpRate: 0.0450, ErRate: 0.0450, VestYears: 10, FullYears: 40, NetReplRate: 0.38, SocialFloorMult: 0.14, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.kor_irp_isa", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 1_500_000, WrapperMatchRate: 0.04, UnlockAge: 55, EarlyPenaltyRate: 0.10},
	"ZAF": {StatRetireAge: 60, EmpRate: 0.0750, ErRate: 0.0750, VestYears: 0, FullYears: 30, NetReplRate: 0.45, SocialFloorMult: 0.12, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.zaf_twopot", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 600_000, WrapperMatchRate: 0.03, UnlockAge: 55, EarlyPenaltyRate: 0.15},
	"ARE": {StatRetireAge: 60, EmpRate: 0.0000, ErRate: 0.0580, VestYears: 0, FullYears: 20, NetReplRate: 0.25, SocialFloorMult: 0.10, WrapperArch: WrapperPAYGStateOnly, WrapperKey: "modern.ret.are_dews", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 0, WrapperMatchRate: 0.00, UnlockAge: 60, EarlyPenaltyRate: 0.00},
	"EST": {StatRetireAge: 65, EmpRate: 0.0200, ErRate: 0.2000, VestYears: 15, FullYears: 40, NetReplRate: 0.48, SocialFloorMult: 0.18, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.est_pillar", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 900_000, WrapperMatchRate: 0.04, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"HUN": {StatRetireAge: 65, EmpRate: 0.1000, ErRate: 0.1300, VestYears: 20, FullYears: 40, NetReplRate: 0.66, SocialFloorMult: 0.14, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.hun_nyesz", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 700_000, WrapperMatchRate: 0.20, StateMatch: true, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"BGR": {StatRetireAge: 65, EmpRate: 0.0880, ErRate: 0.1100, VestYears: 15, FullYears: 37, NetReplRate: 0.55, SocialFloorMult: 0.12, WrapperArch: WrapperPAYGStateOnly, WrapperKey: "modern.ret.bgr_upf", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 0, WrapperMatchRate: 0.00, UnlockAge: 65, EarlyPenaltyRate: 0.00},
	"ROU": {StatRetireAge: 65, EmpRate: 0.2500, ErRate: 0.0000, VestYears: 15, FullYears: 35, NetReplRate: 0.58, SocialFloorMult: 0.12, WrapperArch: WrapperPAYGStateOnly, WrapperKey: "modern.ret.rou_pilon", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 0, WrapperMatchRate: 0.00, UnlockAge: 65, EarlyPenaltyRate: 0.00},
	"KAZ": {StatRetireAge: 63, EmpRate: 0.1000, ErRate: 0.0350, VestYears: 0, FullYears: 33, NetReplRate: 0.48, SocialFloorMult: 0.10, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.kaz_enpf", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 400_000, WrapperMatchRate: 0.02, UnlockAge: 58, EarlyPenaltyRate: 0.15},
	"ESP": {StatRetireAge: 66, EmpRate: 0.0480, ErRate: 0.2360, VestYears: 15, FullYears: 37, NetReplRate: 0.80, SocialFloorMult: 0.22, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.esp_plan", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 1_000_000, WrapperMatchRate: 0.03, UnlockAge: 61, EarlyPenaltyRate: 0.10},
	"ITA": {StatRetireAge: 67, EmpRate: 0.0920, ErRate: 0.2380, VestYears: 20, FullYears: 42, NetReplRate: 0.76, SocialFloorMult: 0.22, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.ita_fondo", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 900_000, WrapperMatchRate: 0.04, UnlockAge: 62, EarlyPenaltyRate: 0.10},
	"PRT": {StatRetireAge: 66, EmpRate: 0.1100, ErRate: 0.2375, VestYears: 15, FullYears: 40, NetReplRate: 0.78, SocialFloorMult: 0.20, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.prt_ppr", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 800_000, WrapperMatchRate: 0.03, UnlockAge: 60, EarlyPenaltyRate: 0.10},
	"GRC": {StatRetireAge: 67, EmpRate: 0.0667, ErRate: 0.1333, VestYears: 15, FullYears: 40, NetReplRate: 0.74, SocialFloorMult: 0.18, WrapperArch: WrapperPAYGStateOnly, WrapperKey: "modern.ret.grc_teka", TaxTreatment: RetirementTaxEET, WrapperAnnualCapUSD: 0, WrapperMatchRate: 0.00, UnlockAge: 67, EarlyPenaltyRate: 0.00},
	"NZL": {StatRetireAge: 65, EmpRate: 0.0300, ErRate: 0.0300, VestYears: 10, FullYears: 10, NetReplRate: 0.43, SocialFloorMult: 0.28, WrapperArch: WrapperVoluntaryTaxDeferred, WrapperKey: "modern.ret.nzl_kiwisaver", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 1_800_000, WrapperMatchRate: 0.03, StateMatch: true, UnlockAge: 65, EarlyPenaltyRate: 0.10},
	"HKG": {StatRetireAge: 65, EmpRate: 0.0500, ErRate: 0.0500, VestYears: 0, FullYears: 35, NetReplRate: 0.38, SocialFloorMult: 0.16, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.hkg_mpf", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 1_200_000, WrapperMatchRate: 0.03, UnlockAge: 60, EarlyPenaltyRate: 0.15},
	"CHL": {StatRetireAge: 65, EmpRate: 0.1000, ErRate: 0.0400, VestYears: 0, FullYears: 35, NetReplRate: 0.48, SocialFloorMult: 0.16, WrapperArch: WrapperMandatoryProvident, WrapperKey: "modern.ret.chl_afp", TaxTreatment: RetirementTaxTEE, WrapperAnnualCapUSD: 800_000, WrapperMatchRate: 0.02, UnlockAge: 60, EarlyPenaltyRate: 0.15},
}

var countryWrapperArchMap = map[string]string{
	// Mandatory Provident non-curated members (GLOBAL_186_TAX_PENSION_SPEC §2.2)
	"PER": WrapperMandatoryProvident, "COL": WrapperMandatoryProvident, "IDN": WrapperMandatoryProvident,
	"KEN": WrapperMandatoryProvident, "BRN": WrapperMandatoryProvident, "ISR": WrapperMandatoryProvident,
	"FJI": WrapperMandatoryProvident, "PNG": WrapperMandatoryProvident, "SLB": WrapperMandatoryProvident,
	"WSM": WrapperMandatoryProvident, "VUT": WrapperMandatoryProvident, "LKA": WrapperMandatoryProvident,
	"NPL": WrapperMandatoryProvident, "GHA": WrapperMandatoryProvident, "UGA": WrapperMandatoryProvident,
	"TZA": WrapperMandatoryProvident, "ZMB": WrapperMandatoryProvident, "RWA": WrapperMandatoryProvident,
	"SWZ": WrapperMandatoryProvident, "GMB": WrapperMandatoryProvident,

	// Voluntary Tax-Deferred non-curated members
	"DNK": WrapperVoluntaryTaxDeferred, "FIN": WrapperVoluntaryTaxDeferred, "ISL": WrapperVoluntaryTaxDeferred,
	"AUT": WrapperVoluntaryTaxDeferred, "BEL": WrapperVoluntaryTaxDeferred, "LUX": WrapperVoluntaryTaxDeferred,
	"IRL": WrapperVoluntaryTaxDeferred, "POL": WrapperVoluntaryTaxDeferred, "CZE": WrapperVoluntaryTaxDeferred,
	"SVK": WrapperVoluntaryTaxDeferred, "SVN": WrapperVoluntaryTaxDeferred, "HRV": WrapperVoluntaryTaxDeferred,
	"LVA": WrapperVoluntaryTaxDeferred, "LTU": WrapperVoluntaryTaxDeferred, "CYP": WrapperVoluntaryTaxDeferred,
	"MLT": WrapperVoluntaryTaxDeferred, "LIE": WrapperVoluntaryTaxDeferred, "AND": WrapperVoluntaryTaxDeferred,
	"SMR": WrapperVoluntaryTaxDeferred, "MCO": WrapperVoluntaryTaxDeferred, "TWN": WrapperVoluntaryTaxDeferred,
	"PRI": WrapperVoluntaryTaxDeferred,

	// PAYG State Only non-curated members
	"SAU": WrapperPAYGStateOnly, "QAT": WrapperPAYGStateOnly, "KWT": WrapperPAYGStateOnly,
	"BHR": WrapperPAYGStateOnly, "OMN": WrapperPAYGStateOnly, "SRB": WrapperPAYGStateOnly,
	"ALB": WrapperPAYGStateOnly, "MNE": WrapperPAYGStateOnly, "BIH": WrapperPAYGStateOnly,
	"MKD": WrapperPAYGStateOnly, "MDA": WrapperPAYGStateOnly, "UKR": WrapperPAYGStateOnly,
	"BLR": WrapperPAYGStateOnly, "GEO": WrapperPAYGStateOnly, "ARM": WrapperPAYGStateOnly,
	"AZE": WrapperPAYGStateOnly, "UZB": WrapperPAYGStateOnly, "KGZ": WrapperPAYGStateOnly,
	"TJK": WrapperPAYGStateOnly, "TKM": WrapperPAYGStateOnly, "ARG": WrapperPAYGStateOnly,
	"URY": WrapperPAYGStateOnly, "PAN": WrapperPAYGStateOnly, "CRI": WrapperPAYGStateOnly,
	"ECU": WrapperPAYGStateOnly, "BOL": WrapperPAYGStateOnly, "PRY": WrapperPAYGStateOnly,
	"DOM": WrapperPAYGStateOnly, "VEN": WrapperPAYGStateOnly, "CUB": WrapperPAYGStateOnly,
	"JAM": WrapperPAYGStateOnly, "TTO": WrapperPAYGStateOnly, "BRB": WrapperPAYGStateOnly,
	"BHS": WrapperPAYGStateOnly, "BLZ": WrapperPAYGStateOnly, "GUY": WrapperPAYGStateOnly,
	"SUR": WrapperPAYGStateOnly, "LCA": WrapperPAYGStateOnly, "GRD": WrapperPAYGStateOnly,
	"ATG": WrapperPAYGStateOnly, "VCT": WrapperPAYGStateOnly, "DMA": WrapperPAYGStateOnly,
	"KNA": WrapperPAYGStateOnly, "EGY": WrapperPAYGStateOnly, "MAR": WrapperPAYGStateOnly,
	"TUN": WrapperPAYGStateOnly, "DZA": WrapperPAYGStateOnly, "JOR": WrapperPAYGStateOnly,
	"IRN": WrapperPAYGStateOnly, "LBY": WrapperPAYGStateOnly, "IRQ": WrapperPAYGStateOnly,
	"LBN": WrapperPAYGStateOnly, "THA": WrapperPAYGStateOnly, "VNM": WrapperPAYGStateOnly,
	"PHL": WrapperPAYGStateOnly, "MNG": WrapperPAYGStateOnly, "MAC": WrapperPAYGStateOnly,
	"MDV": WrapperPAYGStateOnly, "BTN": WrapperPAYGStateOnly, "BWA": WrapperPAYGStateOnly,
	"NAM": WrapperPAYGStateOnly, "MUS": WrapperPAYGStateOnly, "SYC": WrapperPAYGStateOnly,
	"CPV": WrapperPAYGStateOnly, "GAB": WrapperPAYGStateOnly, "TON": WrapperPAYGStateOnly,

	// Informal / Narrow Family Support
	"ETH": WrapperInformalFamilySupport, "AGO": WrapperInformalFamilySupport, "CIV": WrapperInformalFamilySupport,
	"CMR": WrapperInformalFamilySupport, "SEN": WrapperInformalFamilySupport, "ZWE": WrapperInformalFamilySupport,
	"MOZ": WrapperInformalFamilySupport, "COD": WrapperInformalFamilySupport, "COG": WrapperInformalFamilySupport,
	"MDG": WrapperInformalFamilySupport, "MWI": WrapperInformalFamilySupport, "MLI": WrapperInformalFamilySupport,
	"BFA": WrapperInformalFamilySupport, "NER": WrapperInformalFamilySupport, "TCD": WrapperInformalFamilySupport,
	"BEN": WrapperInformalFamilySupport, "TGO": WrapperInformalFamilySupport, "GIN": WrapperInformalFamilySupport,
	"SLE": WrapperInformalFamilySupport, "LBR": WrapperInformalFamilySupport, "BDI": WrapperInformalFamilySupport,
	"SOM": WrapperInformalFamilySupport, "SSD": WrapperInformalFamilySupport, "DJI": WrapperInformalFamilySupport,
	"LSO": WrapperInformalFamilySupport, "PAK": WrapperInformalFamilySupport, "BGD": WrapperInformalFamilySupport,
	"MMR": WrapperInformalFamilySupport, "KHM": WrapperInformalFamilySupport, "LAO": WrapperInformalFamilySupport,
	"AFG": WrapperInformalFamilySupport, "TLS": WrapperInformalFamilySupport, "YEM": WrapperInformalFamilySupport,
	"SDN": WrapperInformalFamilySupport, "SYR": WrapperInformalFamilySupport, "MRT": WrapperInformalFamilySupport,
	"PSE": WrapperInformalFamilySupport, "HTI": WrapperInformalFamilySupport, "GTM": WrapperInformalFamilySupport,
	"HND": WrapperInformalFamilySupport, "SLV": WrapperInformalFamilySupport, "NIC": WrapperInformalFamilySupport,
	"PRK": WrapperInformalFamilySupport,
}

var totalizationBlocISOs = map[string]bool{
	"AUT": true, "BEL": true, "BGR": true, "HRV": true, "CYP": true, "CZE": true,
	"DNK": true, "EST": true, "FIN": true, "FRA": true, "DEU": true, "GRC": true,
	"HUN": true, "IRL": true, "ITA": true, "LVA": true, "LTU": true, "LUX": true,
	"MLT": true, "NLD": true, "POL": true, "PRT": true, "ROU": true, "SVK": true,
	"SVN": true, "ESP": true, "SWE": true, "CHE": true, "NOR": true, "ISL": true,
	"LIE": true, "USA": true, "GBR": true, "CAN": true, "AUS": true, "JPN": true,
	"KOR": true, "NZL": true, "CHL": true, "ISR": true, "TUR": true,
}

// DefaultArchetypePolicy returns calibrated fallback parameters for arch and gdpPerCapitaUSD.
func DefaultArchetypePolicy(arch string, gdpPerCapitaUSD float64) PensionPolicy {
	capUSD := kernel.Amount(500_000)
	if gdpPerCapitaUSD > 0 {
		raw := math.Round(0.25 * gdpPerCapitaUSD * 100)
		raw = clampApt(raw, 200_000, 3_500_000)
		capUSD = kernel.Amount(raw)
	}
	switch arch {
	case WrapperMandatoryProvident:
		retAge := 62
		if gdpPerCapitaUSD >= 20_000 {
			retAge = 65
		}
		return PensionPolicy{
			StatRetireAge:       retAge,
			EmpRate:             0.09,
			ErRate:              0.11,
			VestYears:           0,
			FullYears:           35,
			NetReplRate:         0.48,
			SocialFloorMult:     0.08,
			WrapperArch:         WrapperMandatoryProvident,
			WrapperKey:          "modern.ret.arch_provident",
			TaxTreatment:        RetirementTaxTEE,
			WrapperAnnualCapUSD: capUSD,
			WrapperMatchRate:    0.02,
			UnlockAge:           retAge - 5,
			EarlyPenaltyRate:    0.15,
		}
	case WrapperVoluntaryTaxDeferred:
		return PensionPolicy{
			StatRetireAge:       65,
			EmpRate:             0.075,
			ErRate:              0.12,
			VestYears:           10,
			FullYears:           40,
			NetReplRate:         0.60,
			SocialFloorMult:     0.20,
			WrapperArch:         WrapperVoluntaryTaxDeferred,
			WrapperKey:          "modern.ret.arch_voluntary",
			TaxTreatment:        RetirementTaxEET,
			WrapperAnnualCapUSD: capUSD,
			WrapperMatchRate:    0.04,
			UnlockAge:           60,
			EarlyPenaltyRate:    0.10,
		}
	case WrapperInformalFamilySupport:
		return PensionPolicy{
			StatRetireAge:       60,
			EmpRate:             0.04,
			ErRate:              0.06,
			VestYears:           15,
			FullYears:           35,
			NetReplRate:         0.22,
			SocialFloorMult:     0.02,
			WrapperArch:         WrapperInformalFamilySupport,
			WrapperKey:          "modern.ret.arch_informal",
			TaxTreatment:        RetirementTaxTEE,
			WrapperAnnualCapUSD: 0,
			UnlockAge:           60,
			EarlyPenaltyRate:    0.00,
		}
	default:
		return PensionPolicy{
			StatRetireAge:       63,
			EmpRate:             0.07,
			ErRate:              0.12,
			VestYears:           15,
			FullYears:           35,
			NetReplRate:         0.52,
			SocialFloorMult:     0.08,
			WrapperArch:         WrapperPAYGStateOnly,
			WrapperKey:          "modern.ret.arch_payg",
			TaxTreatment:        RetirementTaxEET,
			WrapperAnnualCapUSD: 0,
			UnlockAge:           63,
			EarlyPenaltyRate:    0.00,
		}
	}
}

// PensionPolicyForISO returns the calibrated national pension policy for iso3 (with GDP fallback).
func PensionPolicyForISO(iso3 string, gdpPerCapitaUSD float64) PensionPolicy {
	iso := strings.ToUpper(strings.TrimSpace(iso3))
	if pol, ok := curatedPensionPolicies[iso]; ok {
		return pol
	}
	if arch, ok := countryWrapperArchMap[iso]; ok {
		return DefaultArchetypePolicy(arch, gdpPerCapitaUSD)
	}
	switch {
	case gdpPerCapitaUSD >= 20_000:
		return DefaultArchetypePolicy(WrapperVoluntaryTaxDeferred, gdpPerCapitaUSD)
	case gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 3_500:
		return DefaultArchetypePolicy(WrapperInformalFamilySupport, gdpPerCapitaUSD)
	default:
		return DefaultArchetypePolicy(WrapperPAYGStateOnly, gdpPerCapitaUSD)
	}
}

// HasHydratedPension reports whether cc carries populated v0.16.2 pension configuration.
func HasHydratedPension(cc CountryComponent) bool {
	return cc.StatRetireAge > 0 && cc.WrapperArch != ""
}

// HydrateCountryPension populates zero-valued pension fields on cc from PensionPolicyForISO.
func HydrateCountryPension(cc *CountryComponent) {
	if cc == nil || HasHydratedPension(*cc) {
		return
	}
	pol := PensionPolicyForISO(cc.ISO3, cc.GDPPerCapitaUSD)
	cc.StatRetireAge = pol.StatRetireAge
	cc.PensionEmpRate = pol.EmpRate
	cc.PensionErRate = pol.ErRate
	cc.PensionVestYears = pol.VestYears
	cc.PensionFullYears = pol.FullYears
	cc.PensionNetReplRate = pol.NetReplRate
	cc.PensionSocialFloor = pol.SocialFloorMult
	cc.WrapperArch = pol.WrapperArch
	cc.WrapperKey = pol.WrapperKey
	cc.WrapperAnnualCapUSD = pol.WrapperAnnualCapUSD
	cc.WrapperMatchRate = pol.WrapperMatchRate
}

// HydrateSimLODPension populates zero-valued pension fields on lc from PensionPolicyForISO.
func HydrateSimLODPension(lc *SimLODCountry) {
	if lc == nil || (lc.StatRetireAge > 0 && lc.WrapperArch != "") {
		return
	}
	pol := PensionPolicyForISO(lc.ISO3, lc.GDPPerCapitaUSD)
	lc.StatRetireAge = pol.StatRetireAge
	lc.PensionEmpRate = pol.EmpRate
	lc.PensionErRate = pol.ErRate
	lc.PensionVestYears = pol.VestYears
	lc.PensionFullYears = pol.FullYears
	lc.PensionNetReplRate = pol.NetReplRate
	lc.PensionSocialFloor = pol.SocialFloorMult
	lc.WrapperArch = pol.WrapperArch
	lc.WrapperKey = pol.WrapperKey
	lc.WrapperAnnualCapUSD = pol.WrapperAnnualCapUSD
	lc.WrapperMatchRate = pol.WrapperMatchRate
}

// EffectiveCountryPensionPolicy returns the active policy combining hydrated CountryComponent fields and curated/meta attributes.
func EffectiveCountryPensionPolicy(cc CountryComponent) PensionPolicy {
	pol := PensionPolicyForISO(cc.ISO3, cc.GDPPerCapitaUSD)
	if cc.StatRetireAge > 0 {
		pol.StatRetireAge = cc.StatRetireAge
		pol.EmpRate = cc.PensionEmpRate
		pol.ErRate = cc.PensionErRate
		pol.VestYears = cc.PensionVestYears
		pol.FullYears = cc.PensionFullYears
		pol.NetReplRate = cc.PensionNetReplRate
		pol.SocialFloorMult = cc.PensionSocialFloor
	}
	if cc.WrapperArch != "" {
		pol.WrapperArch = cc.WrapperArch
	}
	if cc.WrapperKey != "" {
		pol.WrapperKey = cc.WrapperKey
	}
	if cc.WrapperAnnualCapUSD > 0 {
		pol.WrapperAnnualCapUSD = cc.WrapperAnnualCapUSD
	}
	if cc.WrapperMatchRate > 0 {
		pol.WrapperMatchRate = cc.WrapperMatchRate
	}
	return pol
}

// IsPensionTotalizationISO reports whether iso3 participates in EU/EFTA/OECD pension totalization treaties.
func IsPensionTotalizationISO(iso3 string) bool {
	return totalizationBlocISOs[strings.ToUpper(strings.TrimSpace(iso3))]
}

// PensionActuarialMultiplier returns the early (-0.5%/mo, floor 0.70) or delayed (+0.6%/mo up to age 70, cap 1.24) factor.
func PensionActuarialMultiplier(claimAge, statRetireAge int) float64 {
	if statRetireAge <= 0 {
		return 1.0
	}
	if claimAge <= 0 {
		claimAge = statRetireAge
	}
	diffMonths := (claimAge - statRetireAge) * 12
	if diffMonths < 0 {
		adj := 1.0 + float64(diffMonths)*0.005
		if adj < 0.70 {
			return 0.70
		}
		return adj
	}
	if diffMonths > 0 {
		maxGainMonths := (70 - statRetireAge) * 12
		if maxGainMonths < 0 {
			maxGainMonths = 0
		}
		if diffMonths > maxGainMonths {
			diffMonths = maxGainMonths
		}
		adj := 1.0 + float64(diffMonths)*0.006
		if adj > 1.24 {
			return 1.24
		}
		return adj
	}
	return 1.0
}

// FindCapitalMarketsPoolID locates the deterministic global capital markets custody pool entity ID.
func FindCapitalMarketsPoolID(ws *kernel.WorldState) kernel.EntityID {
	if ws == nil || ws.Entities == nil {
		return 0
	}
	poolIDs := ws.Entities.ByKind(kernel.KindPool)
	for _, id := range poolIDs {
		p := ws.Entities.Get(id)
		if p != nil && p.Alive && IsCanonicalPoolDefID(p.DefID, "capital_markets") {
			return p.ID
		}
	}
	for _, id := range poolIDs {
		p := ws.Entities.Get(id)
		if p != nil && p.Alive {
			return p.ID
		}
	}
	return 0
}

// AnnualWrapperCapLocal computes the annual tax-advantaged contribution ceiling in cc.Currency scaled by CPI/redenomination.
func AnnualWrapperCapLocal(ws *kernel.WorldState, cc CountryComponent, pol PensionPolicy) kernel.Amount {
	return AnnualWrapperCapLocalWithCPI(ws, cc, pol, 1.0)
}

// AnnualWrapperCapLocalWithCPI computes the annual tax-advantaged contribution ceiling in cc.Currency.
// USD accounts scale directly by US CPI/redenomination; non-USD accounts use ScaleUSDReal2026ToLocal(capUSD, usCPI, spotFX)
// to avoid double-scaling by both FX depreciation and local CPI/redenomination.
func AnnualWrapperCapLocalWithCPI(ws *kernel.WorldState, cc CountryComponent, pol PensionPolicy, usCPI float64) kernel.Amount {
	if pol.WrapperAnnualCapUSD <= 0 {
		return 0
	}
	if cc.Currency == "" || cc.Currency == ws.ReserveCurrency() {
		var redenom float64
		if ws != nil && ws.RedenomFactor != nil {
			redenom = ws.RedenomFactor[cc.Currency]
		}
		return ScaleLocalReal2026(pol.WrapperAnnualCapUSD, cc.CPIIndex, redenom)
	}
	fx := 1.0
	if ws != nil && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
		fx = ws.Ledger.FXRates[cc.Currency]
	}
	return ScaleUSDReal2026ToLocal(pol.WrapperAnnualCapUSD, usCPI, fx)
}

// ComputeRetirementMonthlyReturnRate computes the deterministic monthly nominal yield rate for a retirement wrapper account.
func ComputeRetirementMonthlyReturnRate(ws *kernel.WorldState, comps *kernel.ComponentRegistry, acct RetirementAccount) float64 {
	annualYield := 0.068 // baseline balanced equity/bond portfolio nominal yield
	var inf, rate float64
	if ws != nil && comps != nil {
		if ctyID, ctyCC, ok := ResolveCountryByISO(ws, comps, acct.CountryISO3); ok {
			if ctyEnt := ws.Entities.Get(ctyID); ctyEnt != nil {
				rate = ctyEnt.BaseStats["modern:stat:policy_rate"]
				inf = ctyEnt.BaseStats["modern:stat:inflation"]
				if rate > 0 || inf > 0 {
					// Blended long-term retirement allocation: risk-free policy rate + equity risk premium.
					annualYield = 0.042 + 0.55*math.Max(0, rate) + 0.45*math.Max(0, inf)
				} else if ctyCC.TargetInflation > 0 {
					inf = ctyCC.TargetInflation
					annualYield = 0.045 + ctyCC.TargetInflation
				}
			}
		}
	}
	monthly := annualYield / 12.0
	if acct.TaxTreatment == RetirementTaxTEE && acct.EarlyPenaltyRate >= 0.14 {
		// Mandatory provident statutory return floor (e.g. CPF OA/SA 2.5-4.0% equivalent).
		if monthly < 0.0025 {
			monthly = 0.0025
		}
	}
	maxMonthly := math.Min(0.055, math.Max(0.0075, (math.Max(inf, rate)+0.045)/12.0))
	return clampApt(monthly, 0.0020, maxMonthly)
}

// EstimateTotalRetirementBalanceUSD returns the FX-converted USD sum across all retirement wrapper accounts.
func EstimateTotalRetirementBalanceUSD(ws *kernel.WorldState, pc PersonComponent) kernel.Amount {
	if ws == nil || ws.Ledger == nil || len(pc.RetirementAccounts) == 0 {
		return 0
	}
	var total kernel.Amount
	for _, acct := range pc.RetirementAccounts {
		if acct.Balance <= 0 {
			continue
		}
		usd := ConvertCurrencyFX(ws, acct.Balance, acct.Currency, "usd")
		if s, err := kernel.SafeAdd(total, usd); err == nil {
			total = s
		}
	}
	return total
}

// CountryCityScaledMedianWage returns the CPI/redenomination-adjusted median formal wage for ctyID's primary city.
func CountryCityScaledMedianWage(ws *kernel.WorldState, comps *kernel.ComponentRegistry, ctyID kernel.EntityID, cc CountryComponent) kernel.Amount {
	if ws == nil || comps == nil || ws.Entities == nil {
		return 0
	}
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		city := ws.Entities.Get(cid)
		if city == nil || !city.Alive {
			continue
		}
		cityC, okC, _ := kernel.GetComponent[CityComponent](city, comps, CompCity)
		if okC && cityC.CountryID == ctyID && cityC.MedianFormalWage > 0 {
			return ScaledNominalAmount(cityC.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		}
	}
	// Fallback from GDPPerCapitaUSD when no promoted city exists.
	if cc.GDPPerCapitaUSD > 0 {
		realUSD := kernel.Amount(math.Round((cc.GDPPerCapitaUSD / 12.0) * 100))
		fx := 1.0
		if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
			fx = ws.Ledger.FXRates[cc.Currency]
		}
		return ScaleUSDReal2026ToLocal(realUSD, USCPIIndex(ws, comps), fx)
	}
	return 0
}

// StatePensionEntitlement describes one country's monthly accrued state pension projection or payout.
type StatePensionEntitlement struct {
	CountryISO3           string
	Currency              kernel.ResourceID
	PayerTreasuryID       kernel.EntityID
	ContribMonths         int
	VestMonths            int
	Vested                bool
	IsProvident           bool
	StatRetireAge         int
	NominalLocal          kernel.Amount
	MonthlyResidenceLocal kernel.Amount
}

// EstimateMonthlyStatePensionBreakdown computes sorted per-country PAYG payouts, non-contributory old-age floor,
// mandatory provident drawdown annuity, and total monthly residence-currency pension benefit for claimAge.
func EstimateMonthlyStatePensionBreakdown(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	pc PersonComponent,
	claimAge int,
) (entries []StatePensionEntitlement, socialFloorLocal kernel.Amount, providentAnnuityLocal kernel.Amount, totalResidenceLocal kernel.Amount) {
	if ws == nil || comps == nil {
		return nil, 0, 0, 0
	}
	resEnt := ws.Entities.Get(pc.ResidenceCountryID)
	var resCC CountryComponent
	if resEnt != nil {
		resCC, _, _ = kernel.GetComponent[CountryComponent](resEnt, comps, CompCountry)
	}
	resCcy := resCC.Currency
	if resCcy == "" {
		resCcy = "usd"
	}

	isos := make([]string, 0, len(pc.PensionContribMonthsByISO))
	totalizedMonths := 0
	for iso, months := range pc.PensionContribMonthsByISO {
		if months <= 0 {
			continue
		}
		norm := strings.ToUpper(strings.TrimSpace(iso))
		isos = append(isos, norm)
		if IsPensionTotalizationISO(norm) {
			totalizedMonths += months
		}
	}
	slices.Sort(isos)

	hasVestedResPAYG := false
	effAge := claimAge
	if effAge <= 0 {
		effAge = pc.PensionClaimAge
	}
	if effAge <= 0 {
		effAge = pc.RetiredAtAge
	}
	if effAge <= 0 {
		effAge = pc.AgeYears
	}

	for _, iso := range isos {
		months := pc.PensionContribMonthsByISO[iso]
		if months <= 0 {
			months = pc.PensionContribMonthsByISO[strings.ToLower(iso)]
		}
		if months <= 0 {
			continue
		}
		ctyID, ctyCC, hasCty := ResolveCountryByISO(ws, comps, iso)
		var pol PensionPolicy
		var payerID kernel.EntityID
		var ccy kernel.ResourceID
		var cpi, redenom float64
		var medWageScaled kernel.Amount
		if hasCty {
			pol = EffectiveCountryPensionPolicy(ctyCC)
			payerID = ctyCC.TreasuryID
			ccy = ctyCC.Currency
			cpi = ctyCC.CPIIndex
			if ws.RedenomFactor != nil {
				redenom = ws.RedenomFactor[ccy]
			}
			medWageScaled = CountryCityScaledMedianWage(ws, comps, ctyID, ctyCC)
		} else {
			pol = PensionPolicyForISO(iso, 0)
			ccy = resCcy
			cpi = 1.0
		}
		vestMonths := pol.VestYears * 12
		isProvident := pol.WrapperArch == WrapperMandatoryProvident
		vested := months >= vestMonths || (IsPensionTotalizationISO(iso) && totalizedMonths >= vestMonths)

		var nomLocal, resLocal kernel.Amount
		if !isProvident && vested && pol.NetReplRate > 0 {
			avgReal := pc.PensionAvgRealWageByISO[iso]
			if avgReal <= 0 && medWageScaled > 0 {
				scale := cpi
				if scale <= 0 {
					scale = 1.0
				}
				if redenom > 0 {
					scale /= redenom
				}
				avgReal = kernel.Amount(math.Round(float64(medWageScaled) / scale))
			}
			if avgReal > 0 {
				fullMonths := max(pol.FullYears*12, 1)
				vestFrac := clampApt(float64(months)/float64(fullMonths), 0.25, 1.0)
				actMult := PensionActuarialMultiplier(effAge, pol.StatRetireAge)
				realMonthly := kernel.Amount(math.Round(float64(avgReal) * pol.NetReplRate * vestFrac * actMult))
				nomLocal = ScaledNominalAmount(realMonthly, cpi, redenom)
				if medWageScaled > 0 {
					ceil := medWageScaled * 5 / 2
					if nomLocal > ceil {
						nomLocal = ceil
					}
				}
				if nomLocal < 0 {
					nomLocal = 0
				}
				resLocal = ConvertCurrencyFX(ws, nomLocal, ccy, resCcy)
				if iso == strings.ToUpper(strings.TrimSpace(resCC.ISO3)) && resLocal > 0 {
					hasVestedResPAYG = true
				}
			}
		}

		entries = append(entries, StatePensionEntitlement{
			CountryISO3:           iso,
			Currency:              ccy,
			PayerTreasuryID:       payerID,
			ContribMonths:         months,
			VestMonths:            vestMonths,
			Vested:                vested,
			IsProvident:           isProvident,
			StatRetireAge:         pol.StatRetireAge,
			NominalLocal:          nomLocal,
			MonthlyResidenceLocal: resLocal,
		})
		if s, err := kernel.SafeAdd(totalResidenceLocal, resLocal); err == nil {
			totalResidenceLocal = s
		}
	}

	// Non-contributory social old-age floor when unvested in current country and liquid + retirement < 12x median wage.
	if resEnt != nil && resCC.ISO3 != "" {
		resPol := EffectiveCountryPensionPolicy(resCC)
		medScaled := CountryCityScaledMedianWage(ws, comps, resEnt.ID, resCC)
		if !hasVestedResPAYG && resPol.SocialFloorMult > 0 && medScaled > 0 {
			citOrPR := IsCitizenOrPermanentResident(pc, resCC.ISO3, ws.Clock.Tick)
			tier := EffectiveWelfareTier(resCC)
			if citOrPR || tier == WelfareStrongNordicEU {
				medUSD := ConvertCurrencyFX(ws, medScaled, resCcy, "usd")
				combinedLiquidRetUSD := ComputeLiquidUSD(ws, actorID) + EstimateTotalRetirementBalanceUSD(ws, pc)
				if medUSD > 0 && combinedLiquidRetUSD < medUSD*12 {
					floor := kernel.Amount(math.Round(float64(medScaled) * resPol.SocialFloorMult))
					if floor > 0 {
						socialFloorLocal = floor
						if s, err := kernel.SafeAdd(totalResidenceLocal, floor); err == nil {
							totalResidenceLocal = s
						}
					}
				}
			}
		}
	}

	// Mandatory provident accounts draw an actuarial annuity (~0.5%/month) once unlocked.
	for _, acct := range pc.RetirementAccounts {
		if acct.Balance <= 0 || effAge < acct.UnlockAge {
			continue
		}
		pol := PensionPolicyForISO(acct.CountryISO3, 0)
		if pol.WrapperArch != WrapperMandatoryProvident {
			continue
		}
		draw := acct.Balance / 200
		if ctyID, ctyCC, ok := ResolveCountryByISO(ws, comps, acct.CountryISO3); ok {
			if med := CountryCityScaledMedianWage(ws, comps, ctyID, ctyCC); med > 0 {
				minDraw := med * 15 / 100
				if draw < minDraw {
					draw = minDraw
				}
			}
		}
		if draw > acct.Balance {
			draw = acct.Balance
		}
		if draw > 0 {
			resDraw := ConvertCurrencyFX(ws, draw, acct.Currency, resCcy)
			if s, err := kernel.SafeAdd(providentAnnuityLocal, resDraw); err == nil {
				providentAnnuityLocal = s
			}
			if s, err := kernel.SafeAdd(totalResidenceLocal, resDraw); err == nil {
				totalResidenceLocal = s
			}
		}
	}

	return entries, socialFloorLocal, providentAnnuityLocal, totalResidenceLocal
}

// AllCuratedPensionISOs returns sorted ISO3 country codes covered by curated 2026 national pension tables.
func AllCuratedPensionISOs() []string {
	out := make([]string, 0, len(curatedPensionPolicies))
	for iso := range curatedPensionPolicies {
		out = append(out, iso)
	}
	slices.Sort(out)
	return out
}

// AllMappedPensionISOs returns all curated + archetype-mapped ISO3 codes in sorted order.
func AllMappedPensionISOs() []string {
	seen := make(map[string]bool, len(curatedPensionPolicies)+len(countryWrapperArchMap))
	for iso := range curatedPensionPolicies {
		seen[iso] = true
	}
	for iso := range countryWrapperArchMap {
		seen[iso] = true
	}
	out := make([]string, 0, len(seen))
	for iso := range seen {
		out = append(out, iso)
	}
	slices.Sort(out)
	return out
}

// AllWrapperKeys returns all distinct national & archetype wrapper i18n keys in sorted order.
func AllWrapperKeys() []string {
	seen := map[string]bool{
		"modern.ret.arch_provident": true,
		"modern.ret.arch_voluntary": true,
		"modern.ret.arch_payg":      true,
		"modern.ret.arch_informal":  true,
	}
	for _, pol := range curatedPensionPolicies {
		if pol.WrapperKey != "" {
			seen[pol.WrapperKey] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

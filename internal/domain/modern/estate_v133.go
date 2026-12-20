package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical v0.13.3 will presets, forced heirship regimes, custody tags, term-life constants, and storylet IDs.
const (
	WillPresetIntestate     = "intestate"
	WillPresetEqualFamily   = "equal_family"
	WillPresetPrimaryHeir   = "primary_heir"
	WillPresetCharityLegacy = "charity_legacy"

	HeirshipCommonLawFree       = "common_law_free"
	HeirshipCivilLawForced      = "civil_law_forced"
	HeirshipCISDependentReserve = "cis_dependent_reserve"
	HeirshipIslamicFaraid       = "islamic_faraid"

	CustodyShared       = "shared"
	CustodyPrimaryActor = "primary_actor"
	CustodyPrimaryOther = "primary_other"

	TagCustodyShared       = "custody:shared"
	TagCustodyPrimaryActor = "custody:primary_actor"
	TagCustodyPrimaryOther = "custody:primary_other"

	TermLifeTier2x          = "2x"
	TermLifeTier5x          = "5x"
	TermLifeTier10x         = "10x"
	TermLifeMinAge          = 18
	TermLifeMaxEntryAge     = 60
	TermLifeExpireAge       = 65
	TermLifeShopFallbackKey = "term_life_policy"

	StoryletFamilyBereavementEstate = "family_bereavement_estate"
	StoryletFamilyBusinessHandover  = "family_business_handover"
)

// WillConfig stores formal testamentary instructions and optional UAE/GCC civil-will opt-out on SocialProfileComponent.
type WillConfig struct {
	Preset           string          `json:"preset,omitempty"`
	PrimaryHeirID    kernel.EntityID `json:"primary_heir_id,omitempty"`
	GuardianID       kernel.EntityID `json:"guardian_id,omitempty"`
	CivilWillOptOut  bool            `json:"civil_will_opt_out,omitempty"`
	CharityShareBps  int64           `json:"charity_share_bps,omitempty"`
	PetCustodyPolicy string          `json:"pet_custody_policy,omitempty"`
}

// NormalizeWillPreset canonicalizes will preset values to one of intestate/equal_family/primary_heir/charity_legacy.
func NormalizeWillPreset(preset string) string {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case WillPresetEqualFamily:
		return WillPresetEqualFamily
	case WillPresetPrimaryHeir:
		return WillPresetPrimaryHeir
	case WillPresetCharityLegacy:
		return WillPresetCharityLegacy
	default:
		return WillPresetIntestate
	}
}

// ComputeEstateCharityShareBps returns normalized charitable bequest share in [2500, 10000] bps (default 5000 = 50%).
func ComputeEstateCharityShareBps(w WillConfig) int64 {
	if w.CharityShareBps <= 0 {
		return 5_000
	}
	if w.CharityShareBps < 2_500 {
		return 2_500
	}
	if w.CharityShareBps > 10_000 {
		return 10_000
	}
	return w.CharityShareBps
}

// ProbateRateBps returns probate administrative friction in basis points (2% with formal will, 5% intestate).
func ProbateRateBps(preset string) int64 {
	switch NormalizeWillPreset(preset) {
	case WillPresetEqualFamily, WillPresetPrimaryHeir, WillPresetCharityLegacy:
		return 200
	default:
		return 500
	}
}

var forcedHeirshipByISO3 = map[string]string{
	// common_law_free (44 sovereigns)
	"USA": HeirshipCommonLawFree, "GBR": HeirshipCommonLawFree, "CAN": HeirshipCommonLawFree, "AUS": HeirshipCommonLawFree,
	"NZL": HeirshipCommonLawFree, "SGP": HeirshipCommonLawFree, "HKG": HeirshipCommonLawFree, "IRL": HeirshipCommonLawFree,
	"ISR": HeirshipCommonLawFree, "CYP": HeirshipCommonLawFree, "ZAF": HeirshipCommonLawFree, "NGA": HeirshipCommonLawFree,
	"KEN": HeirshipCommonLawFree, "GHA": HeirshipCommonLawFree, "UGA": HeirshipCommonLawFree, "TZA": HeirshipCommonLawFree,
	"ZMB": HeirshipCommonLawFree, "ZWE": HeirshipCommonLawFree, "BWA": HeirshipCommonLawFree, "NAM": HeirshipCommonLawFree,
	"MWI": HeirshipCommonLawFree, "SLE": HeirshipCommonLawFree, "LBR": HeirshipCommonLawFree, "GMB": HeirshipCommonLawFree,
	"JAM": HeirshipCommonLawFree, "TTO": HeirshipCommonLawFree, "BHS": HeirshipCommonLawFree, "BRB": HeirshipCommonLawFree,
	"BLZ": HeirshipCommonLawFree, "GUY": HeirshipCommonLawFree, "LCA": HeirshipCommonLawFree, "GRD": HeirshipCommonLawFree,
	"ATG": HeirshipCommonLawFree, "VCT": HeirshipCommonLawFree, "DMA": HeirshipCommonLawFree, "KNA": HeirshipCommonLawFree,
	"FJI": HeirshipCommonLawFree, "PNG": HeirshipCommonLawFree, "SLB": HeirshipCommonLawFree, "VUT": HeirshipCommonLawFree,
	"WSM": HeirshipCommonLawFree, "TON": HeirshipCommonLawFree, "IND": HeirshipCommonLawFree, "MYS": HeirshipCommonLawFree,

	// cis_dependent_reserve (12 sovereigns)
	"RUS": HeirshipCISDependentReserve, "UKR": HeirshipCISDependentReserve, "BLR": HeirshipCISDependentReserve,
	"KAZ": HeirshipCISDependentReserve, "UZB": HeirshipCISDependentReserve, "GEO": HeirshipCISDependentReserve,
	"ARM": HeirshipCISDependentReserve, "AZE": HeirshipCISDependentReserve, "MDA": HeirshipCISDependentReserve,
	"KGZ": HeirshipCISDependentReserve, "TJK": HeirshipCISDependentReserve, "TKM": HeirshipCISDependentReserve,

	// islamic_faraid (27 sovereigns)
	"SAU": HeirshipIslamicFaraid, "ARE": HeirshipIslamicFaraid, "QAT": HeirshipIslamicFaraid, "KWT": HeirshipIslamicFaraid,
	"OMN": HeirshipIslamicFaraid, "BHR": HeirshipIslamicFaraid, "EGY": HeirshipIslamicFaraid, "MAR": HeirshipIslamicFaraid,
	"DZA": HeirshipIslamicFaraid, "TUN": HeirshipIslamicFaraid, "LBY": HeirshipIslamicFaraid, "JOR": HeirshipIslamicFaraid,
	"LBN": HeirshipIslamicFaraid, "IRQ": HeirshipIslamicFaraid, "IRN": HeirshipIslamicFaraid, "SYR": HeirshipIslamicFaraid,
	"YEM": HeirshipIslamicFaraid, "SDN": HeirshipIslamicFaraid, "MRT": HeirshipIslamicFaraid, "PSE": HeirshipIslamicFaraid,
	"PAK": HeirshipIslamicFaraid, "BGD": HeirshipIslamicFaraid, "IDN": HeirshipIslamicFaraid, "BRN": HeirshipIslamicFaraid,
	"AFG": HeirshipIslamicFaraid, "MDV": HeirshipIslamicFaraid, "SOM": HeirshipIslamicFaraid,

	// civil_law_forced (103 sovereigns)
	"DEU": HeirshipCivilLawForced, "FRA": HeirshipCivilLawForced, "ITA": HeirshipCivilLawForced, "ESP": HeirshipCivilLawForced,
	"PRT": HeirshipCivilLawForced, "NLD": HeirshipCivilLawForced, "BEL": HeirshipCivilLawForced, "LUX": HeirshipCivilLawForced,
	"AUT": HeirshipCivilLawForced, "CHE": HeirshipCivilLawForced, "SWE": HeirshipCivilLawForced, "NOR": HeirshipCivilLawForced,
	"DNK": HeirshipCivilLawForced, "FIN": HeirshipCivilLawForced, "ISL": HeirshipCivilLawForced, "POL": HeirshipCivilLawForced,
	"CZE": HeirshipCivilLawForced, "SVK": HeirshipCivilLawForced, "HUN": HeirshipCivilLawForced, "ROU": HeirshipCivilLawForced,
	"BGR": HeirshipCivilLawForced, "GRC": HeirshipCivilLawForced, "HRV": HeirshipCivilLawForced, "SVN": HeirshipCivilLawForced,
	"EST": HeirshipCivilLawForced, "LVA": HeirshipCivilLawForced, "LTU": HeirshipCivilLawForced, "SRB": HeirshipCivilLawForced,
	"ALB": HeirshipCivilLawForced, "MNE": HeirshipCivilLawForced, "BIH": HeirshipCivilLawForced, "MKD": HeirshipCivilLawForced,
	"MLT": HeirshipCivilLawForced, "AND": HeirshipCivilLawForced, "LIE": HeirshipCivilLawForced, "MCO": HeirshipCivilLawForced,
	"SMR": HeirshipCivilLawForced, "TUR": HeirshipCivilLawForced,
	"JPN": HeirshipCivilLawForced, "KOR": HeirshipCivilLawForced, "TWN": HeirshipCivilLawForced, "CHN": HeirshipCivilLawForced,
	"VNM": HeirshipCivilLawForced, "THA": HeirshipCivilLawForced, "PHL": HeirshipCivilLawForced, "KHM": HeirshipCivilLawForced,
	"LAO": HeirshipCivilLawForced, "MAC": HeirshipCivilLawForced, "MNG": HeirshipCivilLawForced, "PRK": HeirshipCivilLawForced,
	"TLS": HeirshipCivilLawForced, "LKA": HeirshipCivilLawForced, "NPL": HeirshipCivilLawForced, "BTN": HeirshipCivilLawForced,
	"MMR": HeirshipCivilLawForced,
	"BRA": HeirshipCivilLawForced, "MEX": HeirshipCivilLawForced, "ARG": HeirshipCivilLawForced, "CHL": HeirshipCivilLawForced,
	"COL": HeirshipCivilLawForced, "PER": HeirshipCivilLawForced, "VEN": HeirshipCivilLawForced, "ECU": HeirshipCivilLawForced,
	"BOL": HeirshipCivilLawForced, "PRY": HeirshipCivilLawForced, "URY": HeirshipCivilLawForced, "PAN": HeirshipCivilLawForced,
	"CRI": HeirshipCivilLawForced, "GTM": HeirshipCivilLawForced, "HND": HeirshipCivilLawForced, "SLV": HeirshipCivilLawForced,
	"NIC": HeirshipCivilLawForced, "DOM": HeirshipCivilLawForced, "CUB": HeirshipCivilLawForced, "HTI": HeirshipCivilLawForced,
	"SUR": HeirshipCivilLawForced, "PRI": HeirshipCivilLawForced,
	"CIV": HeirshipCivilLawForced, "CMR": HeirshipCivilLawForced, "SEN": HeirshipCivilLawForced, "RWA": HeirshipCivilLawForced,
	"AGO": HeirshipCivilLawForced, "MOZ": HeirshipCivilLawForced, "COD": HeirshipCivilLawForced, "COG": HeirshipCivilLawForced,
	"GAB": HeirshipCivilLawForced, "MDG": HeirshipCivilLawForced, "MLI": HeirshipCivilLawForced, "BFA": HeirshipCivilLawForced,
	"NER": HeirshipCivilLawForced, "TCD": HeirshipCivilLawForced, "BEN": HeirshipCivilLawForced, "TGO": HeirshipCivilLawForced,
	"GIN": HeirshipCivilLawForced, "CPV": HeirshipCivilLawForced, "BDI": HeirshipCivilLawForced, "DJI": HeirshipCivilLawForced,
	"MUS": HeirshipCivilLawForced, "SYC": HeirshipCivilLawForced, "ETH": HeirshipCivilLawForced, "SWZ": HeirshipCivilLawForced,
	"LSO": HeirshipCivilLawForced, "SSD": HeirshipCivilLawForced,
}

// ForcedHeirshipForISO returns the base statutory succession tradition for iso3 across all 186 nations.
func ForcedHeirshipForISO(iso3 string) (string, bool) {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	v, ok := forcedHeirshipByISO3[code]
	return v, ok
}

// AllForcedHeirshipISO3s returns all mapped ISO3 codes sorted alphabetically.
func AllForcedHeirshipISO3s() []string {
	out := make([]string, 0, len(forcedHeirshipByISO3))
	for k := range forcedHeirshipByISO3 {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// EffectiveForcedHeirship resolves statutory succession tradition accounting for personal status & Gulf opt-out.
func EffectiveForcedHeirship(iso3 string, civilWillOptOut bool, rel ReligionID) string {
	base, ok := ForcedHeirshipForISO(iso3)
	if !ok {
		base = HeirshipCivilLawForced
	}
	return EffectiveForcedHeirshipForPerson(iso3, base, civilWillOptOut, rel)
}

// SupportsCivilWillOptOut returns true for GCC states permitting non-Muslim expat civil wills (ARE/BHR/QAT).
func SupportsCivilWillOptOut(iso3 string) bool {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "ARE", "BHR", "QAT":
		return true
	default:
		return false
	}
}

// NapoleonicTwoChildReserve returns true for Napoleonic Civil Code states whose forced reserve increases to 2/3 for >=2 children.
func NapoleonicTwoChildReserve(iso3 string) bool {
	switch strings.ToUpper(strings.TrimSpace(iso3)) {
	case "FRA", "BEL", "ESP", "ITA":
		return true
	default:
		return false
	}
}

var estateExemptionUSDByISO3 = map[string]kernel.Amount{
	"USA": 1_500_000_000, // $15.0M federal OBBBA estate exemption
	"ITA": 108_000_000,   // $1.08M (~EUR 1M direct heir allowance)
	"GBR": 63_500_000,    // $635k (£500k combined NRB+RNRB proxy)
	"DEU": 43_500_000,    // $435k (€400k child Freibetrag)
	"KOR": 40_000_000,    // $400k (₩500M lump-sum deduction)
	"JPN": 27_500_000,    // $275k (¥36M–¥42M basic exemption)
	"ZAF": 19_000_000,    // $190k (R3.5M abatement)
	"GRC": 16_500_000,    // $165k (€150k bracket I)
	"FRA": 11_000_000,    // $110k (€100k per child allowance)
	"ESP": 11_000_000,    // $110k
	"CHL": 8_000_000,     // $80k
	"TUR": 7_000_000,     // $70k
	"BRA": 5_000_000,     // $50k
	"NLD": 3_000_000,     // $30k (€25.5k child exemption)
}

// EstateExemptionUSDForISO returns the statutory estate tax threshold in 2026 real USD minor units.
func EstateExemptionUSDForISO(iso3 string) kernel.Amount {
	code := strings.ToUpper(strings.TrimSpace(iso3))
	if amt, ok := estateExemptionUSDByISO3[code]; ok {
		return amt
	}
	return 5_000_000 // $50k default threshold for other positive-estate-tax nations
}

// ComputeEstateTaxLocal calculates inheritance/estate tax strictly on the portion exceeding EstateExemptionUSDForISO.
func ComputeEstateTaxLocal(grossLocal kernel.Amount, taxRate float64, iso3 string, fxPerUSD float64) kernel.Amount {
	if grossLocal <= 0 || taxRate <= 0 {
		return 0
	}
	if fxPerUSD <= 0 {
		fxPerUSD = 1.0
	}
	exemptUSD := EstateExemptionUSDForISO(iso3)
	fxBps := int64(math.Round(fxPerUSD * 10_000))
	if fxBps <= 0 {
		fxBps = 10_000
	}
	exemptLocal, err := kernel.MulDiv(exemptUSD, fxBps, 10_000)
	if err != nil {
		exemptLocal = exemptUSD
	}
	if grossLocal <= exemptLocal {
		return 0
	}
	taxable := grossLocal - exemptLocal
	rate := math.Max(0, math.Min(0.60, taxRate))
	rateBps := int64(math.Round(rate * 10_000))
	if rateBps <= 0 {
		return 0
	}
	tax, err := kernel.MulDiv(taxable, rateBps, 10_000)
	if err != nil || tax <= 0 {
		return 0
	}
	if tax > grossLocal {
		return grossLocal
	}
	return tax
}

// EstateChildInfo describes a living child for deterministic statutory reserve and estate split math.
type EstateChildInfo struct {
	ID          kernel.EntityID
	IsMinor     bool
	IsDependent bool
}

// EstateDistInput parameterizes deterministic forced-heirship and testamentary estate allocation.
type EstateDistInput struct {
	NetDistributable kernel.Amount
	ISO3             string
	Tradition        string
	Will             WillConfig
	SpouseID         kernel.EntityID
	Children         []EstateChildInfo
	FallbackHeirID   kernel.EntityID
	CharityPoolID    kernel.EntityID
}

// EstateShare represents one conserved payout tranche produced by ComputeEstateDistribution.
type EstateShare struct {
	RecipientID kernel.EntityID
	Amount      kernel.Amount
	Role        string // "spouse" | "child" | "reserved" | "designated" | "charity" | "fallback"
}

// ComputeEstateDistribution computes deterministic forced-heirship + formal will splits summing strictly to NetDistributable.
func ComputeEstateDistribution(in EstateDistInput) []EstateShare {
	total := in.NetDistributable
	if total <= 0 {
		return nil
	}

	children := slices.Clone(in.Children)
	slices.SortFunc(children, func(a, b EstateChildInfo) int {
		return cmp.Compare(a.ID, b.ID)
	})
	hasSpouse := in.SpouseID != 0
	nChildren := len(children)

	fallback := in.FallbackHeirID
	if fallback == 0 {
		if in.Will.PrimaryHeirID != 0 {
			fallback = in.Will.PrimaryHeirID
		} else if hasSpouse {
			fallback = in.SpouseID
		} else if nChildren > 0 {
			fallback = children[0].ID
		}
	}

	if !hasSpouse && nChildren == 0 {
		if NormalizeWillPreset(in.Will.Preset) == WillPresetCharityLegacy && in.CharityPoolID != 0 {
			shareBps := ComputeEstateCharityShareBps(in.Will)
			charityAmt, err := kernel.MulDiv(total, shareBps, 10_000)
			if err != nil {
				charityAmt = total
			}
			var out []EstateShare
			if charityAmt > 0 {
				out = append(out, EstateShare{RecipientID: in.CharityPoolID, Amount: charityAmt, Role: "charity"})
			}
			rem := total - charityAmt
			if rem > 0 {
				dest := fallback
				if dest == 0 {
					dest = in.CharityPoolID
				}
				if len(out) > 0 && out[0].RecipientID == dest {
					out[0].Amount += rem
				} else {
					out = append(out, EstateShare{RecipientID: dest, Amount: rem, Role: "fallback"})
				}
			}
			slices.SortFunc(out, func(a, b EstateShare) int {
				return cmp.Compare(a.RecipientID, b.RecipientID)
			})
			return out
		}
		if fallback == 0 {
			return nil
		}
		return []EstateShare{{RecipientID: fallback, Amount: total, Role: "fallback"}}
	}

	preset := NormalizeWillPreset(in.Will.Preset)
	tradition := in.Tradition
	if tradition == "" {
		tradition, _ = ForcedHeirshipForISO(in.ISO3)
	}

	primaryTarget := in.Will.PrimaryHeirID
	if primaryTarget == 0 {
		primaryTarget = fallback
	}

	alloc := map[kernel.EntityID]kernel.Amount{}
	roles := map[kernel.EntityID]string{}
	add := func(id kernel.EntityID, amt kernel.Amount, role string) {
		if id == 0 || amt <= 0 {
			return
		}
		alloc[id] += amt
		if roles[id] == "" {
			roles[id] = role
		}
	}

	distributeFamilyPool := func(pool kernel.Amount, spouseBpsIfChildren int64, roleOverride string) {
		if pool <= 0 {
			return
		}
		switch {
		case hasSpouse && nChildren == 0:
			r := "spouse"
			if roleOverride != "" {
				r = roleOverride
			}
			add(in.SpouseID, pool, r)
		case !hasSpouse && nChildren > 0:
			each := pool / kernel.Amount(nChildren)
			rem := pool - each*kernel.Amount(nChildren)
			for i, c := range children {
				amt := each
				if i == 0 {
					amt += rem
				}
				r := "child"
				if roleOverride != "" {
					r = roleOverride
				}
				add(c.ID, amt, r)
			}
		case hasSpouse && nChildren > 0:
			spAmt, err := kernel.MulDiv(pool, spouseBpsIfChildren, 10_000)
			if err != nil {
				spAmt = pool / 2
			}
			childPool := pool - spAmt
			sr := "spouse"
			cr := "child"
			if roleOverride != "" {
				sr = roleOverride
				cr = roleOverride
			}
			add(in.SpouseID, spAmt, sr)
			each := childPool / kernel.Amount(nChildren)
			rem := childPool - each*kernel.Amount(nChildren)
			for i, c := range children {
				amt := each
				if i == 0 {
					amt += rem
				}
				add(c.ID, amt, cr)
			}
		}
	}

	switch preset {
	case WillPresetIntestate, WillPresetEqualFamily:
		spouseBps := int64(5_000)
		if tradition == HeirshipIslamicFaraid {
			spouseBps = 1_250 // 1/8 with children
		}
		distributeFamilyPool(total, spouseBps, "")

	case WillPresetPrimaryHeir:
		switch tradition {
		case HeirshipCommonLawFree:
			add(primaryTarget, total, "designated")

		case HeirshipCivilLawForced:
			reserveBps := int64(5_000)
			if NapoleonicTwoChildReserve(in.ISO3) && nChildren >= 2 {
				reserveBps = 6_700
			}
			reservedPool, err := kernel.MulDiv(total, reserveBps, 10_000)
			if err != nil {
				reservedPool = total / 2
			}
			distributeFamilyPool(reservedPool, 5_000, "reserved")
			freePool := total - reservedPool
			if freePool > 0 {
				add(primaryTarget, freePool, "designated")
			}

		case HeirshipCISDependentReserve:
			// Russian Civil Code Art. 1149: 50% of intestate share strictly for minor (<18) or disabled dependent heirs.
			totalHeirs := nChildren
			if hasSpouse {
				totalHeirs++
			}
			var reservedSum kernel.Amount
			if totalHeirs > 0 {
				intestatePerHeir := total / kernel.Amount(totalHeirs)
				depReserveEach := intestatePerHeir / 2
				for _, c := range children {
					if c.IsMinor || c.IsDependent {
						add(c.ID, depReserveEach, "reserved")
						reservedSum += depReserveEach
					}
				}
			}
			freePool := total - reservedSum
			if freePool > 0 {
				add(primaryTarget, freePool, "designated")
			}

		case HeirshipIslamicFaraid:
			// 2/3 (67%) statutory Faraid pool; up to 1/3 (33%) Wasiyyah free bequest.
			faraidPool, err := kernel.MulDiv(total, 6_700, 10_000)
			if err != nil {
				faraidPool = (total * 2) / 3
			}
			distributeFamilyPool(faraidPool, 1_250, "reserved")
			wasiyyah := total - faraidPool
			if wasiyyah > 0 {
				add(primaryTarget, wasiyyah, "designated")
			}

		default:
			distributeFamilyPool(total, 5_000, "")
		}

	case WillPresetCharityLegacy:
		var reservedPool kernel.Amount
		switch tradition {
		case HeirshipCommonLawFree:
			reservedPool = 0
		case HeirshipCivilLawForced:
			reserveBps := int64(5_000)
			if NapoleonicTwoChildReserve(in.ISO3) && nChildren >= 2 {
				reserveBps = 6_700
			}
			var err error
			reservedPool, err = kernel.MulDiv(total, reserveBps, 10_000)
			if err != nil {
				reservedPool = total / 2
			}
			distributeFamilyPool(reservedPool, 5_000, "reserved")
		case HeirshipCISDependentReserve:
			totalHeirs := nChildren
			if hasSpouse {
				totalHeirs++
			}
			if totalHeirs > 0 {
				intestatePerHeir := total / kernel.Amount(totalHeirs)
				depReserveEach := intestatePerHeir / 2
				for _, c := range children {
					if c.IsMinor || c.IsDependent {
						add(c.ID, depReserveEach, "reserved")
						reservedPool += depReserveEach
					}
				}
			}
		case HeirshipIslamicFaraid:
			var err error
			reservedPool, err = kernel.MulDiv(total, 6_700, 10_000)
			if err != nil {
				reservedPool = (total * 2) / 3
			}
			distributeFamilyPool(reservedPool, 1_250, "reserved")
		default:
			reservedPool = 0
		}
		freePool := total - reservedPool
		if freePool > 0 {
			shareBps := ComputeEstateCharityShareBps(in.Will)
			var charityAmt kernel.Amount
			if in.CharityPoolID != 0 {
				var err error
				charityAmt, err = kernel.MulDiv(freePool, shareBps, 10_000)
				if err != nil {
					charityAmt = freePool
				}
				if charityAmt > freePool {
					charityAmt = freePool
				}
				if charityAmt > 0 {
					add(in.CharityPoolID, charityAmt, "charity")
				}
			}
			if remFree := freePool - charityAmt; remFree > 0 {
				distributeFamilyPool(remFree, 5_000, "")
			}
		}
	}

	out := make([]EstateShare, 0, len(alloc))
	var sumCheck kernel.Amount
	for id, amt := range alloc {
		sumCheck += amt
		out = append(out, EstateShare{RecipientID: id, Amount: amt, Role: roles[id]})
	}
	slices.SortFunc(out, func(a, b EstateShare) int {
		return cmp.Compare(a.RecipientID, b.RecipientID)
	})
	if len(out) > 0 && sumCheck != total {
		out[0].Amount += total - sumCheck
	}
	return out
}

// ComputeContestedCustodyOdds computes deterministic log-odds custody win probability in [0.12, 0.88].
func ComputeContestedCustodyOdds(
	actorIncome, spouseIncome kernel.Amount,
	actorHealth, actorStress float64,
	actorHasPrimaryHome, actorIncarcerated, actorCaregiver bool,
) float64 {
	if actorIncarcerated {
		return 0.12
	}
	logOdds := 0.0 // 50% base prior
	if actorIncome > spouseIncome {
		logOdds += 0.35
	} else if actorIncome < spouseIncome {
		logOdds -= 0.15
	}
	if actorHasPrimaryHome {
		logOdds += 0.45
	}
	if actorCaregiver {
		logOdds += 0.55
	}
	if actorHealth >= 70 {
		logOdds += 0.20
	} else if actorHealth < 45 {
		logOdds -= 0.45
	}
	if actorStress >= 80 {
		logOdds -= 0.55
	}
	p := 1.0 / (1.0 + math.Exp(-logOdds))
	if p < 0.12 {
		return 0.12
	}
	if p > 0.88 {
		return 0.88
	}
	return p
}

// ComputeChildSupportMonthly computes binding monthly child support per custody award & minor child count.
func ComputeChildSupportMonthly(payerMonthlyIncome kernel.Amount, minorCount int, custody string) kernel.Amount {
	if payerMonthlyIncome <= 0 || minorCount <= 0 || custody == CustodyPrimaryActor {
		return 0
	}
	var perChildBps, capBps int64
	switch custody {
	case CustodyPrimaryOther:
		perChildBps, capBps = 1_200, 3_600
	case CustodyShared:
		perChildBps, capBps = 600, 1_800
	default:
		return 0
	}
	totalBps := int64(minorCount) * perChildBps
	if totalBps > capBps {
		totalBps = capBps
	}
	amt, err := kernel.MulDiv(payerMonthlyIncome, totalBps, 10_000)
	if err != nil || amt < 0 {
		return 0
	}
	return amt
}

// RelationCustody extracts custody status from a RelChild relation's tags (defaults to CustodyShared).
func RelationCustody(rel *kernel.Relation) string {
	if rel == nil {
		return CustodyShared
	}
	if HasRelationTag(rel, TagCustodyPrimaryActor) {
		return CustodyPrimaryActor
	}
	if HasRelationTag(rel, TagCustodyPrimaryOther) {
		return CustodyPrimaryOther
	}
	return CustodyShared
}

// TermLifeTierMultiplier translates tier enum strings ("2x", "5x", "10x") into annual income multiples.
func TermLifeTierMultiplier(tier string) int64 {
	switch strings.ToLower(strings.TrimSpace(tier)) {
	case TermLifeTier2x:
		return 2
	case TermLifeTier5x:
		return 5
	case TermLifeTier10x:
		return 10
	default:
		return 0
	}
}

// TermLifeFaceAmount computes local-currency face value as tierMult * 12 * scaledMonthlyMedianWage.
func TermLifeFaceAmount(tier string, scaledMonthlyMedianWage kernel.Amount) kernel.Amount {
	mult := TermLifeTierMultiplier(tier)
	if mult <= 0 || scaledMonthlyMedianWage <= 0 {
		return 0
	}
	amt, err := kernel.MulDiv(scaledMonthlyMedianWage, mult*12, 1)
	if err != nil || amt < 0 {
		return 0
	}
	return amt
}

// ComputeTermLifeMonthlyPremium returns actuarial monthly term-life premium calibrated to UN WPP / SOA mortality bands.
func ComputeTermLifeMonthlyPremium(faceLocal kernel.Amount, ageYears int, smoker, chronicUncontrolled bool) kernel.Amount {
	if faceLocal <= 0 {
		return 0
	}
	// Rate per 100,000 units of face per month (1 unit = 0.1 bps/mo; scaled by 1_000_000 denominator for exact precision).
	var ratePerMil int64
	switch {
	case ageYears < 30:
		ratePerMil = 45 // 0.45 bps/mo (~$22/mo on $500k)
	case ageYears <= 39:
		ratePerMil = 65
	case ageYears <= 49:
		ratePerMil = 125
	case ageYears <= 59:
		ratePerMil = 280
	default:
		ratePerMil = 550
	}
	multBps := int64(10_000)
	if smoker {
		multBps = (multBps * 185) / 100
	}
	if chronicUncontrolled {
		multBps = (multBps * 145) / 100
	}
	prem, err := kernel.MulDiv(faceLocal, ratePerMil*multBps, 10_000*1_000_000)
	if err != nil || prem < 100 {
		return 100
	}
	return prem
}

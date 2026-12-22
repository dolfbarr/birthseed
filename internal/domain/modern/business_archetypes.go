package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Canonical business operating archetypes (v0.20.1).
// Empty Archetype ("") normalizes to BizArchetypeStandard to preserve legacy/CI behavior.
const (
	BizArchetypeStandard            = "standard"
	BizArchetypePrivatePractice     = "private_practice"
	BizArchetypeSaaSDigital         = "saas_digital"
	BizArchetypeAgencyConsultancy   = "agency_consultancy"
	BizArchetypeHospitalityVenue    = "hospitality_venue"
	BizArchetypeTradesContractor    = "trades_contractor"
	BizArchetypeFranchiseUnit       = "franchise_unit"
	BizArchetypeSmallRetailShop     = "small_retail_shop"
	BizArchetypeConvenienceMiniMart = "convenience_mini_mart"
	BizArchetypeSpecialtyCafeChain  = "specialty_cafe_chain"
	BizArchetypeCasino              = "casino_venue"

	// FranchiseRoyaltyDefaultBps defines the canonical 7.00% gross revenue royalty paid by franchisees.
	FranchiseRoyaltyDefaultBps int64 = 700

	// Franchisor expansion minimum operational thresholds.
	FranchisorMinHeadcount    = 30
	FranchisorMinProductivity = 1.50
	FranchisorMaxUnits        = 50
)

// BusinessArchetypeSpec defines deterministic launch, operating, CRE, risk, and exit parameters
// for a business archetype.
type BusinessArchetypeSpec struct {
	ID                 string
	AllowedSectors     []string
	MinSeedMult        float64 // multiplier on city scaled median wage
	InitHeadcount      int
	MaxHeadcount       int
	FailureHazardMult  float64
	PricingLocked      bool
	RoyaltyBps         int64
	PremisesMarketMult float64
	OwnedCRECarryPct   int64 // percentage (e.g. 25 for 0.25x, 35 for 0.35x)
	ExitMultipleMin    float64
	ExitMultipleMax    float64
	AutoDNV            bool
	Franchisable       bool
}

var canonicalBusinessArchetypes = []BusinessArchetypeSpec{
	{
		ID:                 BizArchetypeStandard,
		AllowedSectors:     []string{"tech", "energy", "finance", "real_estate", "consumer", "defense", "healthcare", "legal"},
		MinSeedMult:        2.0,
		InitHeadcount:      4,
		MaxHeadcount:       250,
		FailureHazardMult:  1.00,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 1.00,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    4.0,
		ExitMultipleMax:    4.0,
		AutoDNV:            false,
		Franchisable:       true,
	},
	{
		ID:                 BizArchetypePrivatePractice,
		AllowedSectors:     []string{"healthcare", "legal", "finance", "real_estate", "consumer"},
		MinSeedMult:        1.0, // 0.5x standard seed
		InitHeadcount:      1,
		MaxHeadcount:       2, // boutique 1-2 person practice
		FailureHazardMult:  0.78,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 0.80,
		OwnedCRECarryPct:   25, // 0.25x CRE discount
		ExitMultipleMin:    3.5,
		ExitMultipleMax:    4.5,
		AutoDNV:            false,
		Franchisable:       false,
	},
	{
		ID:                 BizArchetypeSaaSDigital,
		AllowedSectors:     []string{"tech", "finance", "consumer", "healthcare", "legal"},
		MinSeedMult:        1.5,
		InitHeadcount:      3,
		MaxHeadcount:       250,
		FailureHazardMult:  1.12,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 0.35,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    6.0,
		ExitMultipleMax:    8.0,
		AutoDNV:            true,
		Franchisable:       true,
	},
	{
		ID:                 BizArchetypeAgencyConsultancy,
		AllowedSectors:     []string{"tech", "finance", "legal", "consumer", "real_estate", "healthcare"},
		MinSeedMult:        1.2,
		InitHeadcount:      3,
		MaxHeadcount:       250,
		FailureHazardMult:  0.90,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 0.75,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    3.8,
		ExitMultipleMax:    4.8,
		AutoDNV:            false,
		Franchisable:       true,
	},
	{
		ID:                 BizArchetypeHospitalityVenue,
		AllowedSectors:     []string{"consumer", "real_estate"},
		MinSeedMult:        2.5,
		InitHeadcount:      6,
		MaxHeadcount:       250,
		FailureHazardMult:  1.15,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 1.35,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    3.2,
		ExitMultipleMax:    4.0,
		AutoDNV:            false,
		Franchisable:       true,
	},
	{
		ID:                 BizArchetypeTradesContractor,
		AllowedSectors:     []string{"real_estate", "consumer", "energy", "defense"},
		MinSeedMult:        1.6,
		InitHeadcount:      4,
		MaxHeadcount:       250,
		FailureHazardMult:  0.82,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 0.85,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    4.0,
		ExitMultipleMax:    5.0,
		AutoDNV:            false,
		Franchisable:       true,
	},
	{
		ID:                 BizArchetypeFranchiseUnit,
		AllowedSectors:     []string{"consumer", "healthcare", "real_estate", "tech"},
		MinSeedMult:        2.2,
		InitHeadcount:      6,
		MaxHeadcount:       250,
		FailureHazardMult:  0.60, // -40% failure hazard
		PricingLocked:      true,
		RoyaltyBps:         FranchiseRoyaltyDefaultBps, // 7% gross revenue royalty
		PremisesMarketMult: 1.10,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    4.0,
		ExitMultipleMax:    4.5,
		AutoDNV:            false,
		Franchisable:       false,
	},
	{
		ID:                 BizArchetypeSmallRetailShop,
		AllowedSectors:     []string{"consumer", "real_estate"},
		MinSeedMult:        1.4,
		InitHeadcount:      3,
		MaxHeadcount:       28,
		FailureHazardMult:  0.92,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 0.95,
		OwnedCRECarryPct:   30,
		ExitMultipleMin:    3.0,
		ExitMultipleMax:    3.8,
		AutoDNV:            false,
		Franchisable:       false,
	},
	{
		ID:                 BizArchetypeConvenienceMiniMart,
		AllowedSectors:     []string{"consumer", "real_estate"},
		MinSeedMult:        1.8,
		InitHeadcount:      5,
		MaxHeadcount:       28,
		FailureHazardMult:  0.68,
		PricingLocked:      true,
		RoyaltyBps:         850, // 8.5% gross revenue franchise royalty
		PremisesMarketMult: 1.15,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    3.4,
		ExitMultipleMax:    4.1,
		AutoDNV:            false,
		Franchisable:       false,
	},
	{
		ID:                 BizArchetypeSpecialtyCafeChain,
		AllowedSectors:     []string{"consumer", "real_estate"},
		MinSeedMult:        2.0,
		InitHeadcount:      5,
		MaxHeadcount:       28,
		FailureHazardMult:  0.76,
		PricingLocked:      true,
		RoyaltyBps:         750, // 7.5% gross revenue franchise royalty
		PremisesMarketMult: 1.25,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    3.5,
		ExitMultipleMax:    4.3,
		AutoDNV:            false,
		Franchisable:       false,
	},
	{
		ID:                 BizArchetypeCasino,
		AllowedSectors:     []string{"consumer", "real_estate"},
		MinSeedMult:        6.0,
		InitHeadcount:      14,
		MaxHeadcount:       250,
		FailureHazardMult:  1.05,
		PricingLocked:      false,
		RoyaltyBps:         0,
		PremisesMarketMult: 1.60,
		OwnedCRECarryPct:   35,
		ExitMultipleMin:    3.5,
		ExitMultipleMax:    4.5,
		AutoDNV:            false,
		Franchisable:       false,
	},
}

// IsFranchiseArchetype reports whether archID operates under a franchisor royalty & pricing lock.
func IsFranchiseArchetype(archID string) bool {
	switch NormalizeBusinessArchetype(archID) {
	case BizArchetypeFranchiseUnit, BizArchetypeConvenienceMiniMart, BizArchetypeSpecialtyCafeChain:
		return true
	default:
		return false
	}
}

// IsHospitalityArchetype reports whether archID supports hands-on hospitality & menu/hygiene ops.
func IsHospitalityArchetype(archID string) bool {
	switch NormalizeBusinessArchetype(archID) {
	case BizArchetypeHospitalityVenue, BizArchetypeSpecialtyCafeChain:
		return true
	default:
		return false
	}
}

// IsCasinoArchetype reports whether archID is a regulated casino gaming venue.
func IsCasinoArchetype(archID string) bool {
	return NormalizeBusinessArchetype(archID) == BizArchetypeCasino
}

// IsVenueExpandableArchetype reports whether a small/mid-size (<30 staff) business can open additional venues.
func IsVenueExpandableArchetype(archID string) bool {
	switch NormalizeBusinessArchetype(archID) {
	case BizArchetypeHospitalityVenue, BizArchetypeSmallRetailShop, BizArchetypeFranchiseUnit,
		BizArchetypeConvenienceMiniMart, BizArchetypeSpecialtyCafeChain:
		return true
	default:
		return false
	}
}

// RegionalFranchiseSaturationFactor models empirical high-saturation convenience & specialty-cafe
// competition and franchisor royalty squeeze in East Asian dense urban markets (e.g., KOR/JPN/TWN/HKG/SGP).
func RegionalFranchiseSaturationFactor(iso3, archID string) (marginMult float64, extraRoyaltyBps int64) {
	norm := NormalizeBusinessArchetype(archID)
	if norm != BizArchetypeConvenienceMiniMart && norm != BizArchetypeSpecialtyCafeChain {
		return 1.0, 0
	}
	switch iso3 {
	case "KOR":
		if norm == BizArchetypeConvenienceMiniMart {
			return 0.88, 250 // intense convenience store density & elevated brand royalty share
		}
		return 0.86, 200 // extreme specialty cafe saturation
	case "JPN", "TWN", "HKG", "SGP":
		if norm == BizArchetypeConvenienceMiniMart {
			return 0.91, 150
		}
		return 0.92, 120
	default:
		return 1.0, 0
	}
}

// CanonicalBusinessArchetypes returns a defensive copy of all supported archetypes in display order.
func CanonicalBusinessArchetypes() []BusinessArchetypeSpec {
	out := make([]BusinessArchetypeSpec, len(canonicalBusinessArchetypes))
	for i, s := range canonicalBusinessArchetypes {
		s.AllowedSectors = append([]string(nil), s.AllowedSectors...)
		out[i] = s
	}
	return out
}

// NormalizeBusinessArchetype maps "" to BizArchetypeStandard.
func NormalizeBusinessArchetype(id string) string {
	if id == "" {
		return BizArchetypeStandard
	}
	return id
}

// LookupBusinessArchetype returns the canonical spec for id ("" maps to standard).
func LookupBusinessArchetype(id string) (BusinessArchetypeSpec, bool) {
	norm := NormalizeBusinessArchetype(id)
	for _, s := range canonicalBusinessArchetypes {
		if s.ID == norm {
			s.AllowedSectors = append([]string(nil), s.AllowedSectors...)
			return s, true
		}
	}
	return BusinessArchetypeSpec{}, false
}

// ArchetypeSupportsSector reports whether archID allows operating in sectorID.
func ArchetypeSupportsSector(archID, sectorID string) bool {
	spec, ok := LookupBusinessArchetype(archID)
	if !ok {
		return false
	}
	return slices.Contains(spec.AllowedSectors, sectorID)
}

// DefaultSectorForArchetype returns the primary default sector for archID.
func DefaultSectorForArchetype(archID string) string {
	spec, ok := LookupBusinessArchetype(archID)
	if !ok || len(spec.AllowedSectors) == 0 {
		return "tech"
	}
	return spec.AllowedSectors[0]
}

// PrivatePracticeLicenseSpec binds an active professional credential tag to its private practice sector,
// fee margin premium, and baseline monthly malpractice/regulatory claim hazard.
type PrivatePracticeLicenseSpec struct {
	Tag              string
	ItemID           string
	SectorID         string
	RevMultBonus     float64
	MalpracticeMonth float64
}

var canonicalPrivatePracticeLicenses = []PrivatePracticeLicenseSpec{
	{Tag: "licensed_md", ItemID: "medical_board_license", SectorID: "healthcare", RevMultBonus: 0.55, MalpracticeMonth: 0.014},
	{Tag: "bar_admitted", ItemID: "bar_exam_license", SectorID: "legal", RevMultBonus: 0.52, MalpracticeMonth: 0.011},
	{Tag: "cpa_certified", ItemID: "cpa_charter", SectorID: "finance", RevMultBonus: 0.44, MalpracticeMonth: 0.009},
	{Tag: "licensed_architect", ItemID: "architect_license", SectorID: "real_estate", RevMultBonus: 0.42, MalpracticeMonth: 0.008},
	{Tag: "clinical_psych_licensed", ItemID: "clinical_psych_license", SectorID: "healthcare", RevMultBonus: 0.38, MalpracticeMonth: 0.006},
	{Tag: "vet_licensed", ItemID: "vet_board_license", SectorID: "healthcare", RevMultBonus: 0.40, MalpracticeMonth: 0.007},
	{Tag: "allied_health_licensed", ItemID: "allied_health_license", SectorID: "healthcare", RevMultBonus: 0.35, MalpracticeMonth: 0.008},
	{Tag: "trade_certified", ItemID: "trade_master_cert", SectorID: "consumer", RevMultBonus: 0.34, MalpracticeMonth: 0.006},
}

// NormalizeLicenseTag normalizes legacy or item aliases ("trade_master_cert" -> "trade_certified").
func NormalizeLicenseTag(tag string) string {
	for _, spec := range canonicalPrivatePracticeLicenses {
		if tag == spec.Tag || tag == spec.ItemID {
			return spec.Tag
		}
	}
	return tag
}

// PrivatePracticeLicenses returns all 8 active private-practice licenses in canonical priority order.
func PrivatePracticeLicenses() []PrivatePracticeLicenseSpec {
	out := make([]PrivatePracticeLicenseSpec, len(canonicalPrivatePracticeLicenses))
	copy(out, canonicalPrivatePracticeLicenses)
	return out
}

// LookupPrivatePracticeLicense resolves either granted tag or item ID into its canonical license spec.
func LookupPrivatePracticeLicense(tagOrItem string) (PrivatePracticeLicenseSpec, bool) {
	norm := NormalizeLicenseTag(tagOrItem)
	for _, spec := range canonicalPrivatePracticeLicenses {
		if spec.Tag == norm {
			return spec, true
		}
	}
	return PrivatePracticeLicenseSpec{}, false
}

// FirstActivePrivatePracticeLicense returns the highest-priority active private-practice license
// present in activeTags.
func FirstActivePrivatePracticeLicense(activeTags []string) (PrivatePracticeLicenseSpec, bool) {
	for _, spec := range canonicalPrivatePracticeLicenses {
		for _, t := range activeTags {
			if NormalizeLicenseTag(t) == spec.Tag {
				return spec, true
			}
		}
	}
	return PrivatePracticeLicenseSpec{}, false
}

// MatchActivePrivatePracticeLicense resolves either a requested tag (if active in activeTags), or an
// active license matching sectorID, or the first active license when sectorID == "".
func MatchActivePrivatePracticeLicense(activeTags []string, requestedTag, sectorID string) (PrivatePracticeLicenseSpec, bool) {
	hasTag := func(want string) bool {
		for _, t := range activeTags {
			if NormalizeLicenseTag(t) == want {
				return true
			}
		}
		return false
	}
	if requestedTag != "" {
		spec, ok := LookupPrivatePracticeLicense(requestedTag)
		if !ok || !hasTag(spec.Tag) {
			return PrivatePracticeLicenseSpec{}, false
		}
		if sectorID != "" && spec.SectorID != sectorID {
			return PrivatePracticeLicenseSpec{}, false
		}
		return spec, true
	}
	if sectorID != "" {
		for _, spec := range canonicalPrivatePracticeLicenses {
			if spec.SectorID == sectorID && hasTag(spec.Tag) {
				return spec, true
			}
		}
		return PrivatePracticeLicenseSpec{}, false
	}
	return FirstActivePrivatePracticeLicense(activeTags)
}

// MonthlyBusinessFailureHazardForArchetype layers archetype survival multipliers (e.g. -40% for
// franchise_unit) onto the empirical BLS BED MonthlyBusinessFailureHazard baseline without altering
// baseline CI calibration outputs.
func MonthlyBusinessFailureHazardForArchetype(
	archetype string,
	ageMonths int,
	sectorID string,
	gdpGrowth float64,
	hasGM bool,
	productivity, ownerEdu float64,
	inn InnateAttributes,
	cong []string,
	distressStreak int,
	hasCreditShock bool,
	cashRunwayMonths float64,
) float64 {
	base := MonthlyBusinessFailureHazard(
		ageMonths, sectorID, gdpGrowth, hasGM, productivity, ownerEdu,
		inn, cong, distressStreak, hasCreditShock, cashRunwayMonths,
	)
	spec, ok := LookupBusinessArchetype(archetype)
	if !ok || spec.FailureHazardMult == 1.0 {
		return base
	}
	return clampApt(base*spec.FailureHazardMult, 0.0005, 0.25)
}

// ActiveTechWaveBoostForSector inspects canonical CompTechWaves pools and returns a deterministic
// margin/productivity alignment modifier for sectorID.
func ActiveTechWaveBoostForSector(ws *kernel.WorldState, comps *kernel.ComponentRegistry, sectorID string) float64 {
	if ws == nil || comps == nil {
		return 0
	}
	var bestBoost float64
	var disruptPenalty float64
	for _, id := range ws.Entities.ByKind(kernel.KindPool) {
		ent := ws.Entities.Get(id)
		if ent == nil || !ent.Alive || !IsCanonicalPoolDefID(ent.DefID, "techwaves") {
			continue
		}
		tw, ok, _ := kernel.GetComponent[TechWavesComponent](ent, comps, CompTechWaves)
		if !ok {
			continue
		}
		for _, w := range tw.Waves {
			if w.Phase == WavePhaseDormant {
				continue
			}
			phaseWeight := 0.12
			if w.Phase == WavePhaseBoom {
				phaseWeight = 0.25
			}
			weight := phaseWeight * (0.60 + 0.40*clampApt(w.Maturity, 0, 1))
			if w.BoostSectorID == sectorID || (w.ID == "biotech_longevity" && sectorID == "healthcare") {
				if weight > bestBoost {
					bestBoost = weight
				}
			} else if w.DisruptSectorID == sectorID {
				pen := weight * 0.35
				if pen > disruptPenalty {
					disruptPenalty = pen
				}
			}
		}
	}
	if bestBoost > 0 {
		return bestBoost
	}
	return -disruptPenalty
}

// IncorporationTargetForHustle resolves an adult side-hustle into its canonical upgrade Firm archetype,
// sector, and optional private-practice license tag.
func IncorporationTargetForHustle(hustleID string, activeTags []string) (archetype, sectorID, licenseTag string, ok bool) {
	switch hustleID {
	case SideHustleIndieAppSideproject:
		return BizArchetypeSaaSDigital, "tech", "", true
	case SideHustleFreelanceConsulting:
		return BizArchetypeAgencyConsultancy, "tech", "", true
	case SideHustleCreatorChannel:
		return BizArchetypeAgencyConsultancy, "consumer", "", true
	case SideHustleAcademicTutoring:
		return BizArchetypeAgencyConsultancy, "consumer", "", true
	case SideHustleSkilledHandyman:
		return BizArchetypeTradesContractor, "real_estate", "", true
	case SideHustleLicensedAdvisory:
		lic, hasLic := FirstActivePrivatePracticeLicense(activeTags)
		if !hasLic {
			return BizArchetypePrivatePractice, "legal", "", false
		}
		return BizArchetypePrivatePractice, lic.SectorID, lic.Tag, true
	case SideHustleGigDelivery, SideHustleRideshareDriver, SideHustleDigitalMicroshop:
		return BizArchetypeStandard, "consumer", "", true
	default:
		return "", "", "", false
	}
}

// SideHustleRequiresRemoteReady returns true when the hustle requires a home workstation/laptop.
func SideHustleRequiresRemoteReady(hustleID string) bool {
	return hustleID == SideHustleFreelanceConsulting ||
		hustleID == SideHustleDigitalMicroshop ||
		hustleID == SideHustleCreatorChannel ||
		hustleID == SideHustleIndieAppSideproject
}

// SideHustleRequiresVehicle returns true when the hustle requires an owned motor vehicle.
func SideHustleRequiresVehicle(hustleID string) bool {
	return hustleID == SideHustleRideshareDriver
}

// SideHustleRequiresLicense returns true when the hustle requires an active private-practice license.
func SideHustleRequiresLicense(hustleID string) bool {
	return hustleID == SideHustleLicensedAdvisory
}

// ArchetypeExitMultipleBps computes deterministic EBITDA valuation multiple in basis points (10_000 = 1.0x)
// using productivity and market share, while preserving exact 4.0x (40_000) for standard firms.
func ArchetypeExitMultipleBps(fc FirmComponent) int64 {
	spec, ok := LookupBusinessArchetype(fc.Archetype)
	if !ok || spec.ID == BizArchetypeStandard {
		return 40_000
	}
	if spec.ExitMultipleMax <= spec.ExitMultipleMin {
		return int64(math.Round(spec.ExitMultipleMin * 10_000))
	}
	t := clampApt((fc.Productivity-1.0)/1.4, 0, 1)
	if spec.ID == BizArchetypeSaaSDigital && fc.MarketShare > 0.05 {
		t = clampApt(0.70*t+0.30*clampApt((fc.MarketShare-0.05)/0.20, 0, 1), 0, 1)
	}
	mult := spec.ExitMultipleMin + t*(spec.ExitMultipleMax-spec.ExitMultipleMin)
	return int64(math.Round(mult * 10_000))
}

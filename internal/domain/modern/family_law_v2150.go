package modern

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Canonical gender-symmetric SurnameChoice values for marriage, civil union, divorce, and childbirth (v2.15.0 E4).
const (
	SurnameKeep             = "keep"
	SurnameTakePartner      = "take_partner"
	SurnamePartnerTakesSelf = "partner_takes_actor"
	SurnameBothHyphenate    = "both_hyphenate"
	SurnameRevertBirth      = "revert_birth"
	SurnameMatrilineal      = "matrilineal"
)

// Relationship tags for v2.15.0 estrangement, kinship guardianship, foster care, and kafala.
const (
	TagEstranged    = "estranged"
	TagKinshipWard  = "kinship_ward"
	TagFosterWard   = "foster_ward"
	TagKafalaWard   = "kafala_ward"
	TagPolygynyWife = "polygyny_marriage"
)

// Divorce modes extended with wife-initiated Islamic Khula.
const (
	DivorceModeAmicable  = "amicable"
	DivorceModeContested = "contested"
	DivorceModeAnnulment = "annulment"
	DivorceModeKhula     = "khula"
)

// NormalizeSurnameChoice canonicalizes marital/divorce/birth surname choices.
func NormalizeSurnameChoice(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case SurnameKeep:
		return SurnameKeep
	case SurnameTakePartner:
		return SurnameTakePartner
	case SurnamePartnerTakesSelf:
		return SurnamePartnerTakesSelf
	case SurnameBothHyphenate:
		return SurnameBothHyphenate
	case SurnameRevertBirth:
		return SurnameRevertBirth
	case SurnameMatrilineal:
		return SurnameMatrilineal
	default:
		return ""
	}
}

// Statutory polygyny jurisdictions permitting up to 4 living wives under Islamic personal status or customary law.
var statutoryPolygynyISOs = map[string]bool{
	"SAU": true, "ARE": true, "QAT": true, "KWT": true, "OMN": true, "BHR": true,
	"EGY": true, "IDN": true, "MYS": true, "NGA": true, "SEN": true, "KEN": true,
	"ZAF": true, "PAK": true, "BGD": true, "MAR": true, "DZA": true, "JOR": true,
	"IRQ": true, "IRN": true, "YEM": true, "SDN": true, "SOM": true, "TZA": true,
	"UGA": true, "GHA": true, "CMR": true, "MLI": true, "NER": true, "BFA": true,
	"TCD": true, "AFG": true, "LBY": true, "SYR": true, "BRN": true, "MDV": true,
}

// Jurisdictions requiring explicit first-wife notification / court maintenance consent for subsequent marriages.
var polygynyConsentNoticeISOs = map[string]bool{
	"IDN": true, "MYS": true, "MAR": true, "DZA": true, "PAK": true, "BGD": true, "EGY": true, "ZAF": true, "KEN": true,
}

// LegalMarriageLimitFor returns the statutory maximum simultaneous legal spouses for actorPC in iso3.
// Monogamous jurisdictions strictly return 1; statutory Islamic/customary polygyny jurisdictions allow up to 4 wives for male actors.
func LegalMarriageLimitFor(iso3 string, actorPC PersonComponent) int {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if !statutoryPolygynyISOs[u] {
		return 1
	}
	if actorPC.BiologicalSex != BioSexMale {
		return 1
	}
	// In mixed-law countries (e.g. IDN, MYS, EGY, JOR), non-Muslim civil marriages remain monogamous unless customary law applies.
	if (u == "EGY" || u == "JOR" || u == "MYS" || u == "IDN") &&
		actorPC.ReligionID != "" &&
		!strings.HasPrefix(strings.ToLower(actorPC.ReligionID), "islam") {
		return 1
	}
	return 4
}

// RequiresFirstWifeNotice reports whether iso3 requires judicial maintenance proof / first-wife notice for polygyny.
func RequiresFirstWifeNotice(iso3 string) bool {
	return polygynyConsentNoticeISOs[strings.ToUpper(strings.TrimSpace(iso3))]
}

// PolygynyMaintenanceMinMonthly returns the minimum monthly household maintenance capacity required per additional wife.
func PolygynyMaintenanceMinMonthly(medianWageLocal kernel.Amount, existingSpouses int) kernel.Amount {
	if medianWageLocal <= 0 {
		medianWageLocal = 100_000
	}
	mult := int64(100 + 65*existingSpouses) // 1.65x for 2nd wife, 2.30x for 3rd, 2.95x for 4th
	amt, err := kernel.MulDiv(medianWageLocal, mult, 100)
	if err != nil {
		return medianWageLocal
	}
	return amt
}

// PolygynyHouseholdStrainDelta returns added monthly household strain from multi-spouse maintenance obligations.
func PolygynyHouseholdStrainDelta(activeSpouses int) float64 {
	if activeSpouses <= 1 {
		return 0
	}
	return float64(activeSpouses-1) * 3.5
}

// CountActiveLegalSpouses counts living non-divorced, non-widowed RelSpouse + RelCivilPartner edges for actorID.
func CountActiveLegalSpouses(ws *kernel.WorldState, actorID kernel.EntityID) int {
	if ws == nil || actorID == 0 {
		return 0
	}
	count := 0
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(actorID, kind) {
			st := RelationStage(edge)
			if st == StageDivorced || st == StageWidowed {
				continue
			}
			if other := ws.Entities.Get(edge.OtherEnd(actorID)); other != nil && other.Alive {
				count++
			}
		}
	}
	return count
}

// ValidateLegalMarriageLimit generalizes ValidateNoBigamyInvariant: enforces strict <= 1 in monogamous states
// and <= 4 wives where statutory Islamic/customary law allows.
func ValidateLegalMarriageLimit(ws *kernel.WorldState, actorID kernel.EntityID, iso3 string, actorPC PersonComponent) error {
	if ws == nil || actorID == 0 {
		return nil
	}
	limit := LegalMarriageLimitFor(iso3, actorPC)
	count := CountActiveLegalSpouses(ws, actorID)
	if count > limit {
		return fmt.Errorf("legal marriage limit violated for %d (%d active spouses > limit %d in %s)", actorID, count, limit, iso3)
	}
	return nil
}

// CulturalMarriageTransferSpec describes optional culturally gated Bride Price / Dowry / Mahr norms.
type CulturalMarriageTransferSpec struct {
	CustomKey       string // "lobola" | "mahari" | "caili" | "dowry" | "mahr"
	DefaultWageMult float64
	HasDeferredMahr bool
}

// LookupCulturalMarriageTransfer returns culturally gated bride price, dowry, or Islamic mahr transfer norms.
func LookupCulturalMarriageTransfer(iso3, religionID string) (CulturalMarriageTransferSpec, bool) {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	rel := strings.ToLower(strings.TrimSpace(religionID))
	if strings.HasPrefix(rel, "islam") || (ForcedHeirshipForISOValue(u) == HeirshipIslamicFaraid && rel != "christian_catholic" && rel != "christian_protestant" && rel != "christian_orthodox") {
		return CulturalMarriageTransferSpec{
			CustomKey:       "mahr",
			DefaultWageMult: 2.0,
			HasDeferredMahr: true,
		}, true
	}
	switch u {
	case "ZAF", "ZWE", "BWA", "NAM", "SWZ", "LSO":
		return CulturalMarriageTransferSpec{CustomKey: "lobola", DefaultWageMult: 3.0}, true
	case "KEN", "TZA", "UGA", "NGA", "GHA", "SEN", "CIV", "ETH":
		return CulturalMarriageTransferSpec{CustomKey: "mahari", DefaultWageMult: 2.5}, true
	case "CHN", "TWN":
		return CulturalMarriageTransferSpec{CustomKey: "caili", DefaultWageMult: 3.5}, true
	case "IND", "PAK", "BGD", "NPL", "LKA":
		return CulturalMarriageTransferSpec{CustomKey: "dowry", DefaultWageMult: 2.5}, true
	}
	return CulturalMarriageTransferSpec{}, false
}

// ForcedHeirshipForISOValue is a safe helper returning the forced heirship string or empty string.
func ForcedHeirshipForISOValue(iso3 string) string {
	v, _ := ForcedHeirshipForISO(iso3)
	return v
}

// SupportsIslamicMahr reports whether Islamic prompt + deferred Mahr contracts apply for this marriage.
func SupportsIslamicMahr(iso3, religionID string) bool {
	spec, ok := LookupCulturalMarriageTransfer(iso3, religionID)
	return ok && spec.HasDeferredMahr
}

// SupportsKhulaDivorce reports whether wife-initiated Khula divorce (waiving/returning deferred mahr) is available.
func SupportsKhulaDivorce(iso3, religionID, actorSex string) bool {
	if actorSex != BioSexFemale {
		return false
	}
	return SupportsIslamicMahr(iso3, religionID)
}

// Plenary adoption prohibited jurisdictions where Islamic Kafala guardianship is used instead of plenary adoption.
var kafalaOnlyISOs = map[string]bool{
	"SAU": true, "ARE": true, "QAT": true, "KWT": true, "OMN": true, "BHR": true,
	"EGY": true, "MAR": true, "DZA": true, "LBY": true, "JOR": true, "IRQ": true,
	"IRN": true, "SYR": true, "YEM": true, "SDN": true, "MRT": true, "PSE": true,
	"PAK": true, "BGD": true, "AFG": true, "MDV": true, "SOM": true, "BRN": true,
}

// UsesKafalaInsteadOfAdoption reports whether plenary adoption is prohibited and Kafala guardianship applies
// (preserving child birth lineage/surname and allowing voluntary wasiyya bequest <= 1/3 under Faraid).
func UsesKafalaInsteadOfAdoption(iso3, religionID string) bool {
	u := strings.ToUpper(strings.TrimSpace(iso3))
	if !kafalaOnlyISOs[u] {
		return false
	}
	// Non-Muslim expats in GCC civil-opt-out states may still use home-country civil frameworks.
	if SupportsCivilWillOptOut(u) && religionID != "" && !strings.HasPrefix(strings.ToLower(religionID), "islam") {
		return false
	}
	return true
}

// KafalaMaxWasiyyaShareBps caps voluntary testamentary bequests to a Kafala ward at 1/3 (3333 bps) compatible with Faraid.
const KafalaMaxWasiyyaShareBps int64 = 3333

// IsMatrilinealCommunity identifies documented matrilineal communities (Minangkabau, Khasi, Akan)
// fixing the previously dead "matrilineal" childbirth surname branch.
func IsMatrilinealCommunity(heritage []HeritageShare, iso3 string) bool {
	for _, h := range heritage {
		el := strings.ToLower(strings.TrimSpace(h.EthnicityID))
		if h.WeightBPS < 2500 {
			continue
		}
		if strings.Contains(el, "minangkabau") || strings.Contains(el, "khasi") || strings.Contains(el, "akan") || strings.Contains(el, "ashanti") || strings.Contains(el, "navajo") {
			return true
		}
	}
	_ = iso3
	return false
}

// FosterMonthlyStipendLocal computes the state foster-care monthly support stipend for a non-kin foster child.
func FosterMonthlyStipendLocal(medianWageLocal kernel.Amount, gdpPerCapitaUSD float64) kernel.Amount {
	if medianWageLocal <= 0 {
		medianWageLocal = 100_000
	}
	bps := int64(2200) // ~22% of local median monthly formal wage
	if gdpPerCapitaUSD > 0 && gdpPerCapitaUSD < 5_000 {
		bps = 1500
	} else if gdpPerCapitaUSD >= 35_000 {
		bps = 2500
	}
	amt, err := kernel.MulDiv(medianWageLocal, bps, 10000)
	if err != nil {
		return 0
	}
	return amt
}

// FindOrphanKinGuardian searches living adult kin in statutory kinship priority order:
// grandparents -> aunts/uncles -> adult siblings (all >= 21, alive, not incarcerated, not estranged).
func FindOrphanKinGuardian(ws *kernel.WorldState, comps *kernel.ComponentRegistry, minorID kernel.EntityID) kernel.EntityID {
	if ws == nil || ws.Graph == nil || minorID == 0 {
		return 0
	}
	priorityKinds := []string{kernel.RelGrandparent, kernel.RelAuntUncle, kernel.RelSibling}
	for _, kind := range priorityKinds {
		var cands []kernel.EntityID
		for _, edge := range ws.Graph.Outgoing(minorID, kind) {
			if IsEstrangedEdge(edge) {
				continue
			}
			otherID := edge.OtherEnd(minorID)
			other := ws.Entities.Get(otherID)
			if other == nil || !other.Alive || other.Kind != kernel.KindPerson {
				continue
			}
			opc, ok, _ := kernel.BorrowComponent[PersonComponent](other, comps, CompPerson)
			if !ok || opc.AgeYears < 21 || opc.LegalStatus == LegalStatusIncarcerated {
				continue
			}
			cands = append(cands, otherID)
		}
		if len(cands) > 0 {
			slices.Sort(cands)
			return cands[0]
		}
	}
	return 0
}

// IsEstrangedEdge reports whether a family relation carries the explicit TagEstranged marker.
func IsEstrangedEdge(rel *kernel.Relation) bool {
	return rel != nil && HasRelationTag(rel, TagEstranged)
}

// IsEstrangedFrom reports whether any family edge between a and b is explicitly marked estranged.
func IsEstrangedFrom(ws *kernel.WorldState, a, b kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil || a == 0 || b == 0 {
		return false
	}
	for _, kind := range []string{kernel.RelParent, kernel.RelChild, kernel.RelSibling, kernel.RelInLaw, kernel.RelGuardian} {
		for _, rid := range ws.Graph.FindBetween(a, b, kind) {
			if e := ws.Graph.Get(rid); IsEstrangedEdge(e) {
				return true
			}
		}
	}
	return false
}

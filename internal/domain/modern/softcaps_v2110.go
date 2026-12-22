package modern

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// v2.11.0 Organic Soft-Caps Overhaul (N1) safety ceilings & diminishing-return invariants.
// Gameplay freedom is governed by Bandwidth (BW), Monthly Money Upkeep, Convex BandwidthOverloadStress,
// and Diminishing Returns (DR) rather than arbitrary small hard caps.
const (
	MaxBandwidthOverloadCeiling = 75 // Physical ceiling at BandwidthCap + 75
	MaxCompanionPets            = 16
	MaxOwnedBusinesses          = 32
	MaxActiveSideHustles        = 8
	MaxEnrolledDegrees          = 4
	MaxActiveLanguageCourses    = 8
	MaxActiveCreativeProjects   = 8
	MaxPinnedOpportunities      = 12
	MaxActiveRDPrograms         = 12
	MaxOwnedStoreDurables       = 32
	BucketListFocusCount        = 5
)

// ActiveSideHustleRecord tracks one concurrent side hustle (v2.11.0 scalar->slice upgrade, omitempty).
type ActiveSideHustleRecord struct {
	HustleID           string  `json:"hustle_id"`
	MonthsActive       int     `json:"months_active,omitempty"`
	TeenWorkRemitShare float64 `json:"teen_work_remit_share,omitempty"`
}

// EnrolledDegree tracks one concurrent enrolled academic program (v2.11.0 scalar->slice upgrade, omitempty).
type EnrolledDegree struct {
	Tier             string          `json:"tier"`
	MonthsLeft       int             `json:"months_left"`
	TotalMonths      int             `json:"total_months,omitempty"`
	MajorID          string          `json:"major_id,omitempty"`
	SpecializationID string          `json:"specialization_id,omitempty"`
	MinorMajorID     string          `json:"minor_major_id,omitempty"`
	CountryISO3      string          `json:"country_iso3,omitempty"`
	InstitutionTier  InstitutionTier `json:"institution_tier,omitempty"`
	SeatTrack        SeatTrack       `json:"seat_track,omitempty"`
	LanguageTrack    string          `json:"lang_track,omitempty"`
	FellowshipID     string          `json:"fellowship_id,omitempty"`
	StipendMonthly   kernel.Amount   `json:"stipend_monthly,omitempty"`
	StudyMode        string          `json:"study_mode,omitempty"`   // "" | "full_time" | "part_time_evening" | "open_university"
	ThesisTopic      string          `json:"thesis_topic,omitempty"` // optional Master's/PhD thesis topic
}

// ExceedsPhysicalBWCeiling reports whether adding delta BW breaches the physical ceiling (BandwidthCap + 75).
func ExceedsPhysicalBWCeiling(bwUsed, bwCap, delta int) bool {
	if bwCap <= 0 || delta <= 0 {
		return false
	}
	return bwUsed+delta > bwCap+MaxBandwidthOverloadCeiling
}

// HobbyRankBandwidth returns rank-indexed monthly bandwidth for the k-th (1-indexed) active hobby:
// baseBW * (1 + 0.25*(k-1)), matching 6*(1+0.25*(k-1)) for casual hobbies.
func HobbyRankBandwidth(baseBW, rank1Indexed int) int {
	if baseBW <= 0 {
		baseBW = 6
	}
	if rank1Indexed <= 1 {
		return baseBW
	}
	return int(math.Round(float64(baseBW) * (1.0 + 0.25*float64(rank1Indexed-1))))
}

// HobbyRankSkillDR returns diminishing skill progression multiplier 1 / (1 + 0.35*(k-1)) for the k-th active hobby.
func HobbyRankSkillDR(rank1Indexed int) float64 {
	if rank1Indexed <= 1 {
		return 1.0
	}
	return 1.0 / (1.0 + 0.35*float64(rank1Indexed-1))
}

// SideHustleEarningsDR returns diminishing earnings multiplier 1 / (1 + 0.25*(k-1)) for the k-th active side hustle.
func SideHustleEarningsDR(rank1Indexed int) float64 {
	if rank1Indexed <= 1 {
		return 1.0
	}
	return 1.0 / (1.0 + 0.25*float64(rank1Indexed-1))
}

// EnrolledDegreeVelocityDR returns study speed multiplier for the k-th concurrent enrolled degree.
func EnrolledDegreeVelocityDR(rank1Indexed int) float64 {
	if rank1Indexed <= 1 {
		return 1.0
	}
	return 1.0 / (1.0 + 0.25*float64(rank1Indexed-1))
}

// LanguageCourseInterferenceDR returns interference diminishing returns 0.80^(k-1) for the k-th concurrent language course.
func LanguageCourseInterferenceDR(rank1Indexed int) float64 {
	if rank1Indexed <= 1 {
		return 1.0
	}
	return math.Pow(0.80, float64(rank1Indexed-1))
}

// LanguageCoursesBandwidth returns total monthly BW across n concurrent language courses:
// 0 when none, 6 for 1 course (legacy parity), +3 BW per additional concurrent course.
func LanguageCoursesBandwidth(count int) int {
	if count <= 0 {
		return 0
	}
	return 6 + 3*(count-1)
}

// CreativeProjectQualityDR returns concurrent creative project quality drag (-8% per extra active project, floor 0.40).
func CreativeProjectQualityDR(activeCount int) float64 {
	if activeCount <= 1 {
		return 1.0
	}
	return math.Max(0.40, 1.0-0.08*float64(activeCount-1))
}

// VIPPinConvexBandwidth computes convex VIP pin bandwidth: sum_{k=1..n} (3 + max(0, k-3)).
func VIPPinConvexBandwidth(vipCount int) int {
	if vipCount <= 0 {
		return 0
	}
	total := 0
	for k := 1; k <= vipCount; k++ {
		cost := VIPPinBWCost
		if k > 3 {
			cost += k - 3
		}
		total += cost
	}
	return total
}

// DatingQueueExcessBW returns +2 BW per active dating app match above 3.
func DatingQueueExcessBW(activeMatches int) int {
	if activeMatches <= 3 {
		return 0
	}
	return (activeMatches - 3) * 2
}

// PinnedOpportunitiesExcessBW returns +2 BW per pinned opportunity above 2.
func PinnedOpportunitiesExcessBW(pinnedCount int) int {
	if pinnedCount <= 2 {
		return 0
	}
	return (pinnedCount - 2) * 2
}

// AngelLPOversightBW returns +1 BW portfolio oversight per active Angel/LP position above 4.
func AngelLPOversightBW(activeAngel, activeLP int) int {
	total := activeAngel + activeLP
	if total <= 4 {
		return 0
	}
	return total - 4
}

// CivilCasesExcessBW returns +4 BW per active civil lawsuit above 2.
func CivilCasesExcessBW(activeCases int) int {
	if activeCases <= 2 {
		return 0
	}
	return (activeCases - 2) * 4
}

// CovertOpsExposureHeatMult returns exponential exposure heat multiplier 1.25^(k-1) for k concurrent covert ops.
func CovertOpsExposureHeatMult(activeOps int) float64 {
	if activeOps <= 1 {
		return 1.0
	}
	return math.Pow(1.25, float64(activeOps-1))
}

// SyndicateQuadraticWiretapRisk returns extra monthly wiretap evidence drift when crew > 12 or corrupt officials > 2.
func SyndicateQuadraticWiretapRisk(crewCount, corruptOfficials int) float64 {
	var risk float64
	if crewCount > 12 {
		ex := float64(crewCount - 12)
		risk += 0.15 * ex * ex
	}
	if corruptOfficials > 2 {
		ex := float64(corruptOfficials - 2)
		risk += 0.85 * ex * ex
	}
	return math.Min(risk, 25.0)
}

// BoolPtr allocates a pointer to v (used for omitempty default-true Autopilot domain toggles).
func BoolPtr(v bool) *bool { return &v }

// EffectiveSideHustles returns active side hustles, seamlessly promoting legacy scalar ActiveSideHustle on old saves.
func (pc PersonComponent) EffectiveSideHustles() []ActiveSideHustleRecord {
	if len(pc.ActiveSideHustles) > 0 {
		out := make([]ActiveSideHustleRecord, 0, len(pc.ActiveSideHustles))
		for _, r := range pc.ActiveSideHustles {
			if r.HustleID != "" {
				out = append(out, r)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if pc.ActiveSideHustle != "" {
		return []ActiveSideHustleRecord{{
			HustleID:           pc.ActiveSideHustle,
			MonthsActive:       pc.SideHustleMonths,
			TeenWorkRemitShare: pc.TeenWorkRemitShare,
		}}
	}
	return nil
}

// HasActiveSideHustle reports whether hustleID is currently active on pc.
func (pc PersonComponent) HasActiveSideHustle(hustleID string) bool {
	if hustleID == "" {
		return false
	}
	for _, r := range pc.EffectiveSideHustles() {
		if r.HustleID == hustleID {
			return true
		}
	}
	return false
}

// SyncSideHustles updates ActiveSideHustles and mirrors index 0 onto legacy scalar fields for full backward compat.
func (pc *PersonComponent) SyncSideHustles(recs []ActiveSideHustleRecord) {
	if pc == nil {
		return
	}
	clean := make([]ActiveSideHustleRecord, 0, len(recs))
	seen := make(map[string]bool, len(recs))
	for _, r := range recs {
		if r.HustleID == "" || seen[r.HustleID] {
			continue
		}
		seen[r.HustleID] = true
		clean = append(clean, r)
	}
	if len(clean) == 0 {
		pc.ActiveSideHustles = nil
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
		pc.TeenWorkRemitShare = 0
		return
	}
	pc.ActiveSideHustles = clean
	pc.ActiveSideHustle = clean[0].HustleID
	pc.SideHustleMonths = clean[0].MonthsActive
	pc.TeenWorkRemitShare = clean[0].TeenWorkRemitShare
}

// EffectiveEnrolledDegrees returns concurrent enrolled degrees, seamlessly promoting legacy scalar fields on old saves.
func (pc PersonComponent) EffectiveEnrolledDegrees() []EnrolledDegree {
	if len(pc.EnrolledDegrees) > 0 {
		out := make([]EnrolledDegree, 0, len(pc.EnrolledDegrees))
		for i, d := range pc.EnrolledDegrees {
			if i == 0 && pc.EnrolledDegree == d.Tier && pc.DegreeMonthsLeft > 0 && pc.DegreeMonthsLeft != d.MonthsLeft {
				d.MonthsLeft = pc.DegreeMonthsLeft
			}
			if d.Tier != "" && d.MonthsLeft > 0 {
				out = append(out, d)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
		return []EnrolledDegree{{
			Tier:             pc.EnrolledDegree,
			MonthsLeft:       pc.DegreeMonthsLeft,
			MajorID:          pc.EnrolledMajor,
			SpecializationID: pc.EnrolledSpecialization,
			MinorMajorID:     pc.EnrolledMinorMajor,
			CountryISO3:      pc.EnrolledCountryISO3,
			InstitutionTier:  pc.EnrolledUniTier,
			SeatTrack:        pc.EnrolledSeatTrack,
			LanguageTrack:    pc.EnrolledLanguageTrack,
			FellowshipID:     pc.EnrolledFellowshipID,
			StipendMonthly:   pc.EnrolledStipendMonthly,
			StudyMode:        pc.EnrolledStudyMode,
		}}
	}
	return nil
}

// HasAnyEnrolledDegree reports whether pc has at least one active enrolled degree program.
func (pc PersonComponent) HasAnyEnrolledDegree() bool {
	return len(pc.EffectiveEnrolledDegrees()) > 0
}

// SyncEnrolledDegrees updates EnrolledDegrees and mirrors index 0 onto legacy scalar fields for full backward compat.
func (pc *PersonComponent) SyncEnrolledDegrees(list []EnrolledDegree) {
	if pc == nil {
		return
	}
	clean := make([]EnrolledDegree, 0, len(list))
	for _, d := range list {
		if d.Tier != "" && d.MonthsLeft > 0 {
			clean = append(clean, d)
		}
	}
	if len(clean) == 0 {
		pc.EnrolledDegrees = nil
		pc.EnrolledDegree = ""
		pc.EnrolledMajor = ""
		pc.EnrolledSpecialization = ""
		pc.EnrolledMinorMajor = ""
		pc.EnrolledCountryISO3 = ""
		pc.DegreeMonthsLeft = 0
		pc.EnrolledUniTier = ""
		pc.EnrolledSeatTrack = ""
		pc.EnrolledLanguageTrack = ""
		pc.EnrolledFellowshipID = ""
		pc.EnrolledStipendMonthly = 0
		pc.EnrolledStudyMode = ""
		return
	}
	pc.EnrolledDegrees = clean
	p0 := clean[0]
	pc.EnrolledDegree = p0.Tier
	pc.DegreeMonthsLeft = p0.MonthsLeft
	pc.EnrolledMajor = p0.MajorID
	pc.EnrolledSpecialization = p0.SpecializationID
	pc.EnrolledMinorMajor = p0.MinorMajorID
	pc.EnrolledCountryISO3 = p0.CountryISO3
	pc.EnrolledUniTier = p0.InstitutionTier
	pc.EnrolledSeatTrack = p0.SeatTrack
	pc.EnrolledLanguageTrack = p0.LanguageTrack
	pc.EnrolledFellowshipID = p0.FellowshipID
	pc.EnrolledStipendMonthly = p0.StipendMonthly
	pc.EnrolledStudyMode = p0.StudyMode
}

// EffectiveLanguageCourses returns active language courses, seamlessly promoting legacy scalar ActiveLanguageCourse.
func (pc PersonComponent) EffectiveLanguageCourses() []string {
	if len(pc.ActiveLanguageCourses) > 0 {
		out := make([]string, 0, len(pc.ActiveLanguageCourses))
		for _, l := range pc.ActiveLanguageCourses {
			t := strings.TrimSpace(l)
			if t != "" && !slices.Contains(out, t) {
				out = append(out, t)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if t := strings.TrimSpace(pc.ActiveLanguageCourse); t != "" {
		return []string{t}
	}
	return nil
}

// HasActiveLanguageCourse reports whether langID is currently active on pc.
func (pc PersonComponent) HasActiveLanguageCourse(langID string) bool {
	if langID == "" {
		return false
	}
	return slices.Contains(pc.EffectiveLanguageCourses(), langID)
}

// SyncLanguageCourses updates ActiveLanguageCourses and mirrors index 0 onto legacy scalar ActiveLanguageCourse.
func (pc *PersonComponent) SyncLanguageCourses(langs []string) {
	if pc == nil {
		return
	}
	clean := make([]string, 0, len(langs))
	for _, l := range langs {
		t := strings.TrimSpace(l)
		if t != "" && !slices.Contains(clean, t) {
			clean = append(clean, t)
		}
	}
	if len(clean) == 0 {
		pc.ActiveLanguageCourses = nil
		pc.ActiveLanguageCourse = ""
		return
	}
	pc.ActiveLanguageCourses = clean
	pc.ActiveLanguageCourse = clean[0]
}

// EffectiveActiveProjects returns concurrent active creative projects, promoting legacy ActiveProject pointer on old saves.
func (cs CreativeStudioComponent) EffectiveActiveProjects() []CreativeProject {
	if len(cs.ActiveProjects) > 0 {
		out := make([]CreativeProject, len(cs.ActiveProjects))
		copy(out, cs.ActiveProjects)
		return out
	}
	if cs.ActiveProject != nil {
		return []CreativeProject{*cs.ActiveProject}
	}
	return nil
}

// SyncActiveProjects updates ActiveProjects and mirrors index 0 onto legacy ActiveProject pointer.
func (cs *CreativeStudioComponent) SyncActiveProjects(projs []CreativeProject) {
	if cs == nil {
		return
	}
	if len(projs) == 0 {
		cs.ActiveProjects = nil
		cs.ActiveProject = nil
		return
	}
	cp := make([]CreativeProject, len(projs))
	copy(cp, projs)
	cs.ActiveProjects = cp
	first := cp[0]
	cs.ActiveProject = &first
}

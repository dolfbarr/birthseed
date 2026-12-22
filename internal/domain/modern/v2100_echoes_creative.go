package modern

import (
	"cmp"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// MaxMemoryAnchors bounds serialized long-arc MemoryAnchors per person (<= 2 KiB overhead).
const MaxMemoryAnchors = 24

// MaxCreativeCatalog bounds archived released works per person.
const MaxCreativeCatalog = 32

// Canonical MemoryAnchor categories recorded on pivotal early/midlife choices.
const (
	AnchorKindChildhood  = "childhood"
	AnchorKindMentor     = "mentor"
	AnchorKindUniversity = "university"
	AnchorKindCareer     = "career"
	AnchorKindMigration  = "migration"
	AnchorKindFamily     = "family"
	AnchorKindBusiness   = "business"
	AnchorKindCreative   = "creative"
	AnchorKindCrisis     = "crisis"
	AnchorKindCivic      = "civic"
	AnchorKindPinned     = "pinned"
)

// MemoryAnchor records a compact pivotal life moment for stateful 15-35y callbacks & Chronicle echoes.
type MemoryAnchor struct {
	ID       string          `json:"id"`
	Kind     string          `json:"kind"`
	Tick     kernel.Tick     `json:"tick"`
	AgeYears int             `json:"age_years,omitempty"`
	TargetID kernel.EntityID `json:"target_id,omitempty"`
	CityID   kernel.EntityID `json:"city_id,omitempty"`
	Tag      string          `json:"tag,omitempty"`
	Caption  string          `json:"caption,omitempty"`
	Weight   int             `json:"weight,omitempty"` // 1..10 significance
	Echoed   bool            `json:"echoed,omitempty"`
}

// RecordMemoryAnchor appends or updates a bounded MemoryAnchor on pc deterministically.
func RecordMemoryAnchor(pc *PersonComponent, anchor MemoryAnchor) {
	if pc == nil || anchor.Kind == "" {
		return
	}
	if anchor.Weight <= 0 {
		anchor.Weight = 5
	}
	if anchor.Weight > 10 {
		anchor.Weight = 10
	}
	for i := range pc.MemoryAnchors {
		cur := pc.MemoryAnchors[i]
		if (anchor.ID != "" && cur.ID == anchor.ID) ||
			(cur.Kind == anchor.Kind && cur.TargetID == anchor.TargetID && cur.Tag == anchor.Tag && anchor.Tag != "") {
			if anchor.Weight >= cur.Weight {
				pc.MemoryAnchors[i] = anchor
			}
			return
		}
	}
	pc.MemoryAnchors = append(pc.MemoryAnchors, anchor)
	if len(pc.MemoryAnchors) <= MaxMemoryAnchors {
		return
	}
	// Evict lowest-weight oldest anchor deterministically (prefer keeping unechoed high-weight anchors).
	evictIdx := 0
	for i := 1; i < len(pc.MemoryAnchors); i++ {
		a := pc.MemoryAnchors[i]
		b := pc.MemoryAnchors[evictIdx]
		if a.Echoed != b.Echoed {
			if a.Echoed {
				evictIdx = i
			}
			continue
		}
		if a.Weight != b.Weight {
			if a.Weight < b.Weight {
				evictIdx = i
			}
			continue
		}
		if a.Tick < b.Tick {
			evictIdx = i
		}
	}
	pc.MemoryAnchors = slices.Delete(pc.MemoryAnchors, evictIdx, evictIdx+1)
}

// FindMatureAnchor returns the highest-weight unechoed MemoryAnchor of kind that is at least minYears old.
func FindMatureAnchor(pc PersonComponent, kind string, curTick kernel.Tick, minYears int) (*MemoryAnchor, bool) {
	minTicks := kernel.Tick(max(0, minYears) * 12)
	var best *MemoryAnchor
	for i := range pc.MemoryAnchors {
		a := pc.MemoryAnchors[i]
		if a.Echoed {
			continue
		}
		if kind != "" && a.Kind != kind {
			continue
		}
		if curTick < a.Tick || curTick-a.Tick < minTicks {
			continue
		}
		if best == nil || a.Weight > best.Weight || (a.Weight == best.Weight && a.Tick < best.Tick) {
			cp := a
			best = &cp
		}
	}
	return best, best != nil
}

// MarkMemoryAnchorEchoed flags an anchor ID as echoed so callbacks do not repeat.
func MarkMemoryAnchorEchoed(pc *PersonComponent, anchorID string) {
	if pc == nil || anchorID == "" {
		return
	}
	for i := range pc.MemoryAnchors {
		if pc.MemoryAnchors[i].ID == anchorID {
			pc.MemoryAnchors[i].Echoed = true
			return
		}
	}
}

// --- Active Creative & Media Production Studio (v2.10.0) ---

const (
	CreativeMediumFilm       = "film"
	CreativeMediumMusicAlbum = "music_album"
	CreativeMediumBookDoc    = "book_doc"

	CreatorNicheTechEssays   = "tech_essays"
	CreatorNicheDocumentary  = "documentary"
	CreatorNicheMusicAudio   = "music_audio"
	CreatorNicheLifestyle    = "lifestyle_vlog"
	CreatorNicheFinanceMacro = "finance_macro"

	CreatorPolicyPaused     = "paused"
	CreatorPolicyCasual     = "casual"
	CreatorPolicyConsistent = "consistent"
	CreatorPolicyAggressive = "aggressive"

	AwardTierNone        = "none"
	AwardTierNominee     = "nominee"
	AwardTierWinner      = "winner"
	AwardTierCultClassic = "cult_classic"
)

// CreatorChannelState tracks a standing media/video channel with realistic Pareto audience & decay.
type CreatorChannelState struct {
	Active            bool          `json:"active"`
	Niche             string        `json:"niche"`
	Policy            string        `json:"policy"` // paused | casual | consistent | aggressive
	Subscribers       int64         `json:"subscribers"`
	Momentum          float64       `json:"momentum"` // 0..100
	TotalReleases     int           `json:"total_releases"`
	MonthlyAdRevUSD   kernel.Amount `json:"monthly_ad_rev_usd,omitempty"`
	MonthlySponsorUSD kernel.Amount `json:"monthly_sponsor_usd,omitempty"`
	BurnoutStreak     int           `json:"burnout_streak,omitempty"`
	StartedTick       kernel.Tick   `json:"started_tick,omitempty"`
}

// CreativeProject tracks one in-progress Film, Music Album, or Book/Documentary production.
type CreativeProject struct {
	ID                   string          `json:"id"`
	Medium               string          `json:"medium"` // film | music_album | book_doc
	BudgetUSD            kernel.Amount   `json:"budget_usd"`
	MonthsTotal          int             `json:"months_total"`
	MonthsDone           int             `json:"months_done"`
	QualityScore         float64         `json:"quality_score"` // 0..100
	StartedTick          kernel.Tick     `json:"started_tick"`
	CollaboratorID       kernel.EntityID `json:"collaborator_id,omitempty"`
	CollaboratorShareBps int64           `json:"collaborator_share_bps,omitempty"`
}

// CreativeWorkRecord archives a released creative work generating decaying back-catalog royalties.
type CreativeWorkRecord struct {
	ID                   string          `json:"id"`
	Medium               string          `json:"medium"`
	ReleasedTick         kernel.Tick     `json:"released_tick"`
	ReleaseAge           int             `json:"release_age"`
	QualityScore         float64         `json:"quality_score"`
	AwardTier            string          `json:"award_tier"`
	MonthlyRoyaltyUSD    kernel.Amount   `json:"monthly_royalty_usd"`
	LifetimeRevenueUSD   kernel.Amount   `json:"lifetime_revenue_usd"`
	RightsSold           bool            `json:"rights_sold,omitempty"`
	CollaboratorID       kernel.EntityID `json:"collaborator_id,omitempty"`
	CollaboratorShareBps int64           `json:"collaborator_share_bps,omitempty"`
}

// CreativeStudioComponent stores a character's independent media channel, active productions, and IP catalog (v2.10.0/v2.11.0).
type CreativeStudioComponent struct {
	Channel           *CreatorChannelState `json:"channel,omitempty"`
	ActiveProject     *CreativeProject     `json:"active_project,omitempty"`
	ActiveProjects    []CreativeProject    `json:"active_projects,omitempty"`
	Catalog           []CreativeWorkRecord `json:"catalog,omitempty"`
	TotalRoyaltiesUSD kernel.Amount        `json:"total_royalties_usd,omitempty"`
	TotalAwards       int                  `json:"total_awards,omitempty"`
}

// CreativeProjectSpec defines upfront production budget (USD minor units) and production duration (months).
type CreativeProjectSpec struct {
	Medium         string
	MinBudgetUSD   kernel.Amount
	MaxBudgetUSD   kernel.Amount
	Months         int
	BandwidthCost  int
	BaseRoyaltyCap kernel.Amount
}

// LookupCreativeProjectSpec returns canonical specs for film, music_album, or book_doc.
func LookupCreativeProjectSpec(medium string) (CreativeProjectSpec, bool) {
	switch medium {
	case CreativeMediumFilm:
		return CreativeProjectSpec{
			Medium:         CreativeMediumFilm,
			MinBudgetUSD:   800_000,    // $8,000 indie short/doc
			MaxBudgetUSD:   25_000_000, // $250,000 indie feature
			Months:         9,
			BandwidthCost:  12,
			BaseRoyaltyCap: 4_500_000, // $45k/mo ceiling before rare breakout
		}, true
	case CreativeMediumMusicAlbum:
		return CreativeProjectSpec{
			Medium:         CreativeMediumMusicAlbum,
			MinBudgetUSD:   250_000,   // $2,500 indie studio album
			MaxBudgetUSD:   8_000_000, // $80,000 full production
			Months:         6,
			BandwidthCost:  10,
			BaseRoyaltyCap: 2_800_000, // $28k/mo ceiling before rare breakout
		}, true
	case CreativeMediumBookDoc:
		return CreativeProjectSpec{
			Medium:         CreativeMediumBookDoc,
			MinBudgetUSD:   100_000,   // $1,000 editing/publishing
			MaxBudgetUSD:   2_500_000, // $25,000 full print/research run
			Months:         6,
			BandwidthCost:  8,
			BaseRoyaltyCap: 1_800_000, // $18k/mo ceiling before rare breakout
		}, true
	default:
		return CreativeProjectSpec{}, false
	}
}

// IsValidCreatorNiche reports whether niche is a canonical creator channel niche.
func IsValidCreatorNiche(niche string) bool {
	switch niche {
	case CreatorNicheTechEssays, CreatorNicheDocumentary, CreatorNicheMusicAudio, CreatorNicheLifestyle, CreatorNicheFinanceMacro:
		return true
	default:
		return false
	}
}

// IsValidCreatorPolicy reports whether policy is a canonical standing channel cadence.
func IsValidCreatorPolicy(policy string) bool {
	switch policy {
	case CreatorPolicyPaused, CreatorPolicyCasual, CreatorPolicyConsistent, CreatorPolicyAggressive:
		return true
	default:
		return false
	}
}

// CreatorPolicyBandwidth returns monthly bandwidth consumed by a standing creator channel policy.
func CreatorPolicyBandwidth(policy string) int {
	switch policy {
	case CreatorPolicyCasual:
		return 6
	case CreatorPolicyConsistent:
		return 10
	case CreatorPolicyAggressive:
		return 14
	default:
		return 0
	}
}

// ActiveCreativeBandwidth returns total monthly bandwidth used by an active creative studio.
func ActiveCreativeBandwidth(cs CreativeStudioComponent) int {
	bw := 0
	if cs.Channel != nil && cs.Channel.Active {
		bw += CreatorPolicyBandwidth(cs.Channel.Policy)
	}
	for _, proj := range cs.EffectiveActiveProjects() {
		if spec, ok := LookupCreativeProjectSpec(proj.Medium); ok {
			bw += spec.BandwidthCost
		}
	}
	return bw
}

// EvaluateCreativeRelease computes Pareto (winner-take-most) opening box-office/sales, monthly catalog royalty,
// and festival/award tier upon completing a CreativeProject. Median outcomes remain modest; top 1-3% break out.
func EvaluateCreativeRelease(rng *kernel.RNG, proj CreativeProject, skill, rep, aestheticApt float64) (launchRevUSD, monthlyRoyaltyUSD kernel.Amount, award string, repDelta float64) {
	spec, ok := LookupCreativeProjectSpec(proj.Medium)
	if !ok {
		return 0, 0, AwardTierNone, 0
	}
	// Quality combines production progress, skill, aesthetic predisposition, and bounded budget lift.
	budgetRatio := 0.0
	if spec.MaxBudgetUSD > spec.MinBudgetUSD {
		budgetRatio = kernel.Clamp(float64(proj.BudgetUSD-spec.MinBudgetUSD)/float64(spec.MaxBudgetUSD-spec.MinBudgetUSD), 0, 1)
	}
	effQual := kernel.Clamp(proj.QualityScore*0.55+skill*0.25+aestheticApt*0.8+budgetRatio*12.0, 10, 100)

	// Pareto heavy-tail draw: uniform u in (0,1) -> 1 / (1-u)^alpha capped to prevent ArchOptimizerBot exploits.
	u := 0.5
	if rng != nil {
		u = rng.Float64()
	}
	mult := 0.25 + (effQual/100.0)*0.85
	award = AwardTierNone
	repDelta = 1.0
	switch {
	case u > 0.985 && effQual >= 72: // Top 1.5% breakout hit
		mult *= 6.5
		award = AwardTierWinner
		repDelta = 9.0
	case u > 0.94 && effQual >= 60: // Top 6% critical favorite / nominee
		mult *= 2.8
		award = AwardTierNominee
		repDelta = 5.0
	case u > 0.85 && effQual >= 55: // Cult classic niche hit
		mult *= 1.65
		award = AwardTierCultClassic
		repDelta = 3.0
	case u < 0.35: // Modest / quiet release (real-world median skew)
		mult *= 0.45
		repDelta = 0.5
	}
	// Rep lift adds up to +25% commercial reach
	mult *= 1.0 + kernel.Clamp(rep, 0, 100)*0.0025

	baseLaunch := float64(proj.BudgetUSD) * mult
	// Hard cap per release so single indie project cannot break macro conservation or P90 wealth envelopes
	maxLaunch := float64(spec.MaxBudgetUSD) * 8.0
	if baseLaunch > maxLaunch {
		baseLaunch = maxLaunch
	}
	launchRevUSD = kernel.Amount(math.Round(baseLaunch))

	monthly := float64(launchRevUSD) * 0.035
	if monthly > float64(spec.BaseRoyaltyCap) {
		monthly = float64(spec.BaseRoyaltyCap)
	}
	if monthly < 2_500 { // $25 minimum viable royalty floor
		monthly = 2_500
	}
	monthlyRoyaltyUSD = kernel.Amount(math.Round(monthly))
	return launchRevUSD, monthlyRoyaltyUSD, award, repDelta
}

// ComputeCatalogBuyoutValue estimates lump-sum buyout value (~24x active monthly royalties) for unsold works.
func ComputeCatalogBuyoutValue(catalog []CreativeWorkRecord) kernel.Amount {
	var totalMonthly kernel.Amount
	for _, w := range catalog {
		if !w.RightsSold && w.MonthlyRoyaltyUSD > 0 {
			totalMonthly += w.MonthlyRoyaltyUSD
		}
	}
	if totalMonthly <= 0 {
		return 0
	}
	val, err := kernel.MulDiv(totalMonthly, 24, 1)
	if err != nil {
		return totalMonthly * 24
	}
	return val
}

// SortCreativeCatalog keeps archived catalog deterministically ordered newest-first and capped at MaxCreativeCatalog.
func SortCreativeCatalog(catalog []CreativeWorkRecord) []CreativeWorkRecord {
	slices.SortFunc(catalog, func(a, b CreativeWorkRecord) int {
		if n := cmp.Compare(b.ReleasedTick, a.ReleasedTick); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
	if len(catalog) > MaxCreativeCatalog {
		catalog = catalog[:MaxCreativeCatalog]
	}
	return catalog
}

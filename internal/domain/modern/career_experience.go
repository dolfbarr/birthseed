package modern

import (
	"cmp"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// CanonicalCareerTracks returns the 24 canonical modern-2026 career tracks in deterministic display order.
func CanonicalCareerTracks() []string {
	return []string{
		"tech",
		"finance",
		"medicine",
		"allied_health",
		"law",
		"science",
		"energy",
		"consumer",
		"real_estate",
		"defense",
		"education",
		"transport",
		"policy",
		"hospitality",
		"trades",
		"media",
		"public_safety",
		"military",
		"agritech",
		"mining",
		"sports",
		"coaching",
		"creative",
		"strategy",
		"esports",
	}
}

// AdjacentTracks returns the symmetric, lexicographically sorted list of adjacent career tracks
// eligible for lateral experience transfer.
func AdjacentTracks(trackID string) []string {
	switch trackID {
	case "tech":
		return []string{"defense", "energy", "esports", "science", "strategy", "trades"}
	case "energy":
		return []string{"agritech", "defense", "mining", "real_estate", "tech", "trades", "transport"}
	case "finance":
		return []string{"consumer", "law", "policy", "real_estate"}
	case "law":
		return []string{"finance", "policy", "public_safety", "real_estate"}
	case "medicine":
		return []string{"allied_health", "public_safety", "science"}
	case "allied_health":
		return []string{"medicine", "public_safety", "science"}
	case "science":
		return []string{"agritech", "allied_health", "education", "medicine", "tech"}
	case "defense":
		return []string{"energy", "military", "policy", "public_safety", "tech", "transport"}
	case "real_estate":
		return []string{"energy", "finance", "hospitality", "law", "trades"}
	case "consumer":
		return []string{"agritech", "creative", "education", "finance", "hospitality", "media", "transport"}
	case "education":
		return []string{"coaching", "consumer", "policy", "science"}
	case "transport":
		return []string{"consumer", "defense", "energy", "military", "mining"}
	case "policy":
		return []string{"defense", "education", "finance", "law", "media", "military", "public_safety"}
	case "hospitality":
		return []string{"consumer", "media", "real_estate"}
	case "trades":
		return []string{"agritech", "energy", "mining", "real_estate", "tech"}
	case "media":
		return []string{"consumer", "creative", "hospitality", "policy"}
	case "public_safety":
		return []string{"allied_health", "defense", "law", "medicine", "military", "policy"}
	case "military":
		return []string{"defense", "policy", "public_safety", "transport"}
	case "agritech":
		return []string{"consumer", "energy", "mining", "science", "trades"}
	case "mining":
		return []string{"agritech", "energy", "trades", "transport"}
	case "sports":
		return []string{"coaching"}
	case "coaching":
		return []string{"education", "esports", "sports"}
	case "creative":
		return []string{"consumer", "esports", "media"}
	case "strategy":
		return []string{"esports", "tech"}
	case "esports":
		return []string{"coaching", "creative", "strategy", "tech"}
	default:
		return nil
	}
}

func careerTrackOf(c CareerDef) string {
	if c.TrackID != "" {
		return c.TrackID
	}
	return c.SectorID
}

func activeTrackOf(car CareerComponent) string {
	if car.TrackID != "" {
		return car.TrackID
	}
	return car.SectorID
}

// CareerCredentialBonus computes the additive interview/hiring bonus from owned professional certifications.
func CareerCredentialBonus(cdef CareerDef, activeTags []string) float64 {
	bonus := 0.0
	if (cdef.SectorID == "tech" || cdef.SectorID == "defense") && cdef.Branch != BranchManagement && slices.Contains(activeTags, "certified_tech") {
		bonus += 0.10
	}
	if cdef.Branch == BranchManagement && slices.Contains(activeTags, "leadership") {
		bonus += 0.12
	}
	if cdef.SectorID == "finance" && slices.Contains(activeTags, "finance_certified") {
		bonus += 0.12
	}
	if (cdef.SectorID == "finance" || cdef.SectorID == "real_estate") && slices.Contains(activeTags, "cpa_certified") {
		bonus += 0.10
	}
	if (cdef.Branch == BranchManagement || ((cdef.SectorID == "tech" || cdef.SectorID == "energy" || cdef.SectorID == "real_estate") && cdef.Rung >= 2 && cdef.Rung <= 4)) && slices.Contains(activeTags, "pmp_certified") {
		bonus += 0.08
	}
	if (cdef.TrackID == "trades" || cdef.ID == "field_technician" || cdef.ID == "plant_engineer" || cdef.ID == "property_manager" || cdef.ID == "it_support_tech") && slices.Contains(activeTags, "trade_certified") {
		bonus += 0.10
	}
	if cdef.SectorID == "healthcare" && cdef.Rung >= 4 && slices.Contains(activeTags, "board_specialist") {
		bonus += 0.12
	}
	if (cdef.SectorID == "finance" || cdef.SectorID == "legal" || (cdef.Branch == BranchManagement && cdef.Rung >= 3)) && slices.Contains(activeTags, "executive_polish") {
		bonus += 0.04
	}
	if (cdef.SectorID == "energy" || cdef.SectorID == "defense" || cdef.SectorID == "real_estate") && slices.Contains(activeTags, "licensed_engineer") {
		bonus += 0.12
	}
	return bonus
}

// ActiveCredTags returns all active credential tags for actor in workISO3,
// filtering out jurisdiction-scoped licenses issued in another country as well as
// revoked or currently suspended credentials.
func ActiveCredTags(ws *kernel.WorldState, comps *kernel.ComponentRegistry, catalog kernel.WorldCatalog, actor *kernel.Entity, workISO3 string) []string {
	if actor == nil {
		return nil
	}
	var pc PersonComponent
	var hasPC bool
	var nowTick kernel.Tick
	if ws != nil {
		nowTick = ws.Clock.Tick
	}
	if comps != nil {
		pc, hasPC, _ = kernel.GetComponent[PersonComponent](actor, comps, CompPerson)
	}
	isBlockedTag := func(tag string) bool {
		if !hasPC {
			return false
		}
		if pc.RevokedCredTags != nil && pc.RevokedCredTags[tag] {
			return true
		}
		if pc.SuspendedCredUntil != nil && pc.SuspendedCredUntil[tag] > nowTick {
			return true
		}
		return false
	}

	tags := make([]string, 0, len(actor.Tags))
	for t, on := range actor.Tags {
		if on && !isBlockedTag(t) {
			tags = append(tags, t)
		}
	}
	slices.Sort(tags)
	if ws == nil || comps == nil || catalog == nil {
		return tags
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		itEnt := ws.Entities.Get(edge.To)
		if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[ItemComponent](itEnt, comps, CompItem)
		if !ok || !ic.IsActivePaid() {
			continue
		}
		def, hasDef := catalog.ItemDef(ic.DefID)
		if !hasDef {
			continue
		}
		if def.JurisdictionScoped && ic.JurisdictionISO3 != "" && workISO3 != "" && !EvaluateLicenseReciprocity(ic.JurisdictionISO3, workISO3, def.ID).AutomaticRecognition {
			continue
		}
		for _, t := range def.GrantedTags {
			if isBlockedTag(t) {
				continue
			}
			if !slices.Contains(tags, t) {
				tags = append(tags, t)
			}
		}
	}
	return tags
}

// RecordCareerHistoryTick upserts employment progress into a TrackID-sorted CareerHistory slice.
// Ignores unemployed states (EmployerID == 0) and synthetic peer_role placeholders.
// Returning at a lower rung refreshes PeakRungTick only once TenureMonths >= 12 (anti-1m-reentry-reset guard).
func RecordCareerHistoryTick(history []TrackExperience, car CareerComponent, tick kernel.Tick, addMonths int) []TrackExperience {
	if car.EmployerID == 0 || car.CareerDefID == "peer_role" {
		return history
	}
	trackID := activeTrackOf(car)
	if trackID == "" {
		return history
	}
	out := slices.Clone(history)
	idx := -1
	for i := range out {
		if out[i].TrackID == trackID {
			idx = i
			break
		}
	}
	rung := car.Rung
	if rung < 1 {
		rung = 1
	}
	if idx < 0 {
		out = append(out, TrackExperience{
			TrackID:         trackID,
			SectorID:        car.SectorID,
			TotalMonths:     max(0, addMonths),
			PeakRung:        rung,
			PeakBranch:      car.Branch,
			PeakRoleDefID:   car.CareerDefID,
			PeakRungTick:    tick,
			LastWorkedTick:  tick,
			LastCareerDefID: car.CareerDefID,
			LastGradeKey:    car.GradeKey,
		})
	} else {
		entry := &out[idx]
		if addMonths > 0 {
			entry.TotalMonths += addMonths
		}
		if car.SectorID != "" {
			entry.SectorID = car.SectorID
		}
		entry.LastWorkedTick = tick
		if car.CareerDefID != "" {
			entry.LastCareerDefID = car.CareerDefID
		}
		if car.GradeKey != "" {
			entry.LastGradeKey = car.GradeKey
		}
		switch {
		case rung > entry.PeakRung || (rung == entry.PeakRung && entry.PeakRoleDefID == ""):
			entry.PeakRung = rung
			entry.PeakBranch = car.Branch
			entry.PeakRoleDefID = car.CareerDefID
			entry.PeakRungTick = tick
		case rung == entry.PeakRung:
			entry.PeakRungTick = tick
			if car.Branch != "" && car.Branch != BranchCore {
				entry.PeakBranch = car.Branch
			}
		default:
			// Re-entry currency restoration: only after >= 12 months back in the track at a lower rung.
			if car.TenureMonths >= 12 {
				entry.PeakRungTick = tick
			}
		}
	}
	slices.SortFunc(out, func(a, b TrackExperience) int {
		return cmp.Compare(a.TrackID, b.TrackID)
	})
	return out
}

// EffectiveCareerHistory merges history with a live CareerComponent without mutating either input,
// providing zero-migration compatibility for v0.8.0/v0.8.1 saves.
func EffectiveCareerHistory(history []TrackExperience, active CareerComponent, currentTick kernel.Tick) []TrackExperience {
	out := slices.Clone(history)
	if active.EmployerID != 0 && active.CareerDefID != "peer_role" {
		trackID := activeTrackOf(active)
		if trackID != "" {
			rung := active.Rung
			if rung < 1 {
				rung = 1
			}
			idx := -1
			for i := range out {
				if out[i].TrackID == trackID {
					idx = i
					break
				}
			}
			if idx < 0 {
				out = append(out, TrackExperience{
					TrackID:         trackID,
					SectorID:        active.SectorID,
					TotalMonths:     max(0, active.TenureMonths),
					PeakRung:        rung,
					PeakBranch:      active.Branch,
					PeakRoleDefID:   active.CareerDefID,
					PeakRungTick:    currentTick,
					LastWorkedTick:  currentTick,
					LastCareerDefID: active.CareerDefID,
					LastGradeKey:    active.GradeKey,
				})
			} else {
				entry := &out[idx]
				if active.TenureMonths > entry.TotalMonths {
					entry.TotalMonths = active.TenureMonths
				}
				if entry.SectorID == "" && active.SectorID != "" {
					entry.SectorID = active.SectorID
				}
				if currentTick > entry.LastWorkedTick {
					entry.LastWorkedTick = currentTick
				}
				if active.CareerDefID != "" {
					entry.LastCareerDefID = active.CareerDefID
				}
				if active.GradeKey != "" {
					entry.LastGradeKey = active.GradeKey
				}
				switch {
				case rung > entry.PeakRung || (rung == entry.PeakRung && entry.PeakRoleDefID == ""):
					entry.PeakRung = rung
					entry.PeakBranch = active.Branch
					entry.PeakRoleDefID = active.CareerDefID
					entry.PeakRungTick = currentTick
				case rung == entry.PeakRung:
					entry.PeakRungTick = currentTick
					if active.Branch != "" && active.Branch != BranchCore {
						entry.PeakBranch = active.Branch
					}
				default:
					if active.TenureMonths >= 12 {
						entry.PeakRungTick = currentTick
					}
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b TrackExperience) int {
		return cmp.Compare(a.TrackID, b.TrackID)
	})
	return out
}

// TotalCareerMonths returns the sum of cumulative months worked across all tracks in history.
func TotalCareerMonths(history []TrackExperience) int {
	total := 0
	for _, h := range history {
		if h.TotalMonths > 0 {
			total += h.TotalMonths
		}
	}
	return total
}

// DecayedTrackExperience holds skill-decay adjusted metrics for one career track.
type DecayedTrackExperience struct {
	Entry     TrackExperience
	GapMonths int
	EffRung   int
	EffMonths int
	RustDelta float64
	IsStale   bool
}

// DecayTrackExperience applies long-gap skill decay (0..36m none, 37..84m -1 rung / 75% / -0.04, >84m -2 rungs floor 1 / 50% / -0.08).
func DecayTrackExperience(entry TrackExperience, active CareerComponent, currentTick kernel.Tick) DecayedTrackExperience {
	refTick := entry.PeakRungTick
	if refTick == 0 {
		refTick = entry.LastWorkedTick
	}
	gapMonths := 0
	if active.EmployerID != 0 && activeTrackOf(active) == entry.TrackID && active.Rung >= entry.PeakRung {
		gapMonths = 0
	} else if currentTick > refTick {
		gapMonths = int(currentTick - refTick)
	}

	effRung := entry.PeakRung
	effMonths := entry.TotalMonths
	rustDelta := 0.0
	isStale := false

	switch {
	case gapMonths > 84:
		if effRung > 0 {
			effRung = max(1, effRung-2)
		}
		effMonths = effMonths * 50 / 100
		rustDelta = -0.08
		isStale = true
	case gapMonths > 36:
		if effRung > 0 {
			effRung = max(1, effRung-1)
		}
		effMonths = effMonths * 75 / 100
		rustDelta = -0.04
		isStale = true
	}

	return DecayedTrackExperience{
		Entry:     entry,
		GapMonths: gapMonths,
		EffRung:   effRung,
		EffMonths: effMonths,
		RustDelta: rustDelta,
		IsStale:   isStale,
	}
}

func isLicensedOrPhDDirectEntryRung(
	c CareerDef,
	effHist []TrackExperience,
	earned []EarnedDegree,
	legacy []string,
	activeCredTags []string,
	workISO3 string,
	hasMeister bool,
) int {
	if c.Rung < 3 {
		return 0
	}
	cTrack := careerTrackOf(c)
	sameTrackMonths := 0
	hasTrackEntry := false
	for _, entry := range effHist {
		if entry.TrackID == cTrack {
			sameTrackMonths = entry.TotalMonths
			hasTrackEntry = true
			break
		}
	}
	hasLicensed := c.RequiredCredTag != "" && slices.Contains(activeCredTags, c.RequiredCredTag)
	hasPhD := SatisfiesDegree(earned, legacy, DegreePhD, "", workISO3, hasMeister)
	mm := EvaluateCareerMajorMatch(c, earned, legacy, workISO3, hasMeister)

	if c.Rung == 3 {
		if hasLicensed {
			return 3
		}
		if hasPhD && !mm.HardBlocked && (c.RequiredDegree == DegreePhD || mm.ExactMajor || mm.MinorMatch) {
			return 3
		}
		return 0
	}

	// Rung 4 licensed leadership/specialist entry (e.g., school_principal): requires matching degree,
	// non-hard-blocked major, active credential tag, and >=24m same-track experience or Master's + track entry.
	if c.Rung == 4 && hasLicensed && !mm.HardBlocked &&
		(c.RequiredDegree == "" || SatisfiesDegree(earned, legacy, c.RequiredDegree, "", workISO3, hasMeister)) &&
		(sameTrackMonths >= 24 || (hasTrackEntry && SatisfiesDegree(earned, legacy, DegreeMasters, "", workISO3, hasMeister))) {
		return 4
	}

	// Rung 4-5 PhD direct entry (e.g., university_professor R4, university_dean R5):
	// requires earned PhD satisfying role majors without hard block. R5 executive academic leadership
	// requires prior experience in the same or adjacent track.
	if (c.Rung == 4 || c.Rung == 5) && hasPhD && c.RequiredDegree == DegreePhD && !mm.HardBlocked {
		if c.Rung == 4 {
			return 4
		}
		if hasTrackEntry {
			return 5
		}
		adjList := AdjacentTracks(cTrack)
		for _, entry := range effHist {
			if slices.Contains(adjList, entry.TrackID) && entry.TotalMonths >= 12 {
				return 5
			}
		}
	}
	return 0
}

// EffectiveMaxRungForRole computes the highest career rung unlocked for candidate role c
// using same-track resume, transferable management, adjacent tracks, and Rung-3..5 license/PhD entry unlocks.
func EffectiveMaxRungForRole(
	c CareerDef,
	history []TrackExperience,
	active CareerComponent,
	earned []EarnedDegree,
	legacy []string,
	activeCredTags []string,
	workISO3 string,
	hasMeister bool,
	currentTick kernel.Tick,
) int {
	effHist := EffectiveCareerHistory(history, active, currentTick)
	cTrack := careerTrackOf(c)
	maxAllowed := 2

	adjList := AdjacentTracks(cTrack)
	allowMgmtTransfer := c.Branch == BranchManagement && c.MajorGateMode != MajorGateHard && c.RequiredCredTag == ""
	allowAdjTransfer := c.MajorGateMode != MajorGateHard

	for _, entry := range effHist {
		dec := DecayTrackExperience(entry, active, currentTick)
		if entry.TrackID == cTrack {
			if entry.TotalMonths >= 12 {
				maxAllowed = max(maxAllowed, min(dec.EffRung+1, 7))
			} else {
				maxAllowed = max(maxAllowed, max(dec.EffRung, 2))
			}
		}
		if allowMgmtTransfer && entry.PeakBranch == BranchManagement && dec.EffRung >= 4 {
			maxAllowed = max(maxAllowed, min(dec.EffRung-1, 5))
		}
		if allowAdjTransfer && slices.Contains(adjList, entry.TrackID) && dec.EffRung >= 3 && entry.TotalMonths >= 24 {
			maxAllowed = max(maxAllowed, max(2, min(dec.EffRung-1, 4)))
		}
	}

	if directRung := isLicensedOrPhDDirectEntryRung(c, effHist, earned, legacy, activeCredTags, workISO3, hasMeister); directRung > maxAllowed {
		maxAllowed = directRung
	}

	return maxAllowed
}

// CareerExperienceMatch summarizes deterministic resume alignment and odds deltas for one role.
type CareerExperienceMatch struct {
	TrackMatch          bool
	MgmtTransfer        bool
	AdjacentMatch       bool
	RecentGradBoost     bool
	SameTrackRung       int
	SameTrackMonths     int
	SameTrackPeakBranch string
	GapMonths           int
	IsStale             bool
	InviteDelta         float64 // clamped [-0.10, +0.20]
	InterviewDelta      float64 // clamped [-0.12, +0.20]
	ExperienceOnlyDelta float64 // interview experience delta excluding RecentGradDelta
	RecentGradDelta     float64 // +0.04 when RecentGradBoost applies
}

func hasRecentExactMajorGrad(c CareerDef, earned []EarnedDegree, currentTick kernel.Tick) bool {
	if len(c.RequiredMajors) == 0 {
		return false
	}
	for _, d := range earned {
		if slices.Contains(c.RequiredMajors, d.MajorID) {
			if currentTick >= d.GradTick && int(currentTick-d.GradTick) <= 24 {
				return true
			}
		}
	}
	return false
}

// EvaluateCareerExperienceMatch evaluates same-track experience, transferable management, adjacent tracks,
// long-gap rustiness, recent-graduate boost, and zero-experience senior penalties for candidate role c.
func EvaluateCareerExperienceMatch(
	c CareerDef,
	history []TrackExperience,
	active CareerComponent,
	earned []EarnedDegree,
	legacy []string,
	activeCredTags []string,
	workISO3 string,
	hasMeister bool,
	currentTick kernel.Tick,
) CareerExperienceMatch {
	effHist := EffectiveCareerHistory(history, active, currentTick)
	cTrack := careerTrackOf(c)
	mm := EvaluateCareerMajorMatch(c, earned, legacy, workISO3, hasMeister)
	licensedOrPhDR3 := isLicensedOrPhDDirectEntryRung(c, effHist, earned, legacy, activeCredTags, workISO3, hasMeister) >= c.Rung

	var res CareerExperienceMatch
	var sameDec *DecayedTrackExperience
	for i := range effHist {
		if effHist[i].TrackID == cTrack {
			d := DecayTrackExperience(effHist[i], active, currentTick)
			sameDec = &d
			break
		}
	}

	rawExp := 0.0
	if sameDec != nil {
		res.TrackMatch = true
		res.SameTrackRung = sameDec.EffRung
		res.SameTrackMonths = sameDec.EffMonths
		res.SameTrackPeakBranch = sameDec.Entry.PeakBranch
		res.GapMonths = sameDec.GapMonths
		res.IsStale = sameDec.IsStale

		// Same-track years: +0.025 * min(effMonths/12, 6), up to +0.15.
		rawExp += 0.025 * math.Min(float64(sameDec.EffMonths)/12.0, 6.0)

		// Same-track seniority fit.
		switch {
		case sameDec.EffRung >= c.Rung:
			rawExp += 0.05
		case sameDec.EffRung == c.Rung-1:
			// Neutral stretch step.
		case c.Rung-sameDec.EffRung >= 2 && !licensedOrPhDR3:
			rawExp -= 0.08 * float64(c.Rung-sameDec.EffRung-1)
		}

		// Same-track management continuity.
		if c.Branch == BranchManagement && sameDec.Entry.PeakBranch == BranchManagement && sameDec.EffRung >= 4 {
			rawExp += 0.03
		}

		// Long-gap rustiness penalty.
		rawExp += sameDec.RustDelta
	} else {
		// Transferable management (no same-track).
		bestMgmt := 0.0
		var bestMgmtDec DecayedTrackExperience
		if c.Branch == BranchManagement && c.MajorGateMode != MajorGateHard && c.RequiredCredTag == "" {
			for _, entry := range effHist {
				dec := DecayTrackExperience(entry, active, currentTick)
				if entry.PeakBranch == BranchManagement && dec.EffRung >= 4 {
					d := 0.025 * math.Min(float64(dec.EffMonths)/24.0, 3.0)
					if dec.EffRung >= c.Rung {
						d += 0.025
					}
					if d > 0.10 {
						d = 0.10
					}
					if d > bestMgmt {
						bestMgmt = d
						bestMgmtDec = dec
					}
				}
			}
		}

		// Adjacent track transfer (no same-track).
		bestAdj := 0.0
		var bestAdjDec DecayedTrackExperience
		if c.MajorGateMode != MajorGateHard {
			adjList := AdjacentTracks(cTrack)
			for _, entry := range effHist {
				if !slices.Contains(adjList, entry.TrackID) {
					continue
				}
				dec := DecayTrackExperience(entry, active, currentTick)
				if dec.EffMonths <= 0 {
					continue
				}
				d := math.Min(0.02*math.Min(float64(dec.EffMonths)/24.0, 4.0), 0.08)
				if d > bestAdj {
					bestAdj = d
					bestAdjDec = dec
				}
			}
		}

		switch {
		case bestMgmt > 0 && bestMgmt >= bestAdj:
			res.MgmtTransfer = true
			res.GapMonths = bestMgmtDec.GapMonths
			res.IsStale = bestMgmtDec.IsStale
			rawExp = bestMgmt
		case bestAdj > 0:
			res.AdjacentMatch = true
			res.GapMonths = bestAdjDec.GapMonths
			res.IsStale = bestAdjDec.IsStale
			rawExp = bestAdj
		case c.Rung >= 3 && !licensedOrPhDR3:
			// Zero relevant experience on senior non-licensed/non-PhD role.
			rawExp = -math.Min(0.06*float64(c.Rung-2), 0.12)
		}
	}

	// Fresh graduate pipeline boost.
	if mm.ExactMajor && hasRecentExactMajorGrad(c, earned, currentTick) && (c.Rung <= 2 || licensedOrPhDR3) {
		res.RecentGradBoost = true
	}

	inviteGrad := 0.0
	interviewGrad := 0.0
	if res.RecentGradBoost {
		inviteGrad = 0.06
		interviewGrad = 0.04
	}

	res.InviteDelta = clampApt(rawExp+inviteGrad, -0.10, 0.20)
	res.InterviewDelta = clampApt(rawExp+interviewGrad, -0.12, 0.20)
	res.RecentGradDelta = interviewGrad
	res.ExperienceOnlyDelta = res.InterviewDelta - res.RecentGradDelta
	if math.Abs(res.ExperienceOnlyDelta) < 1e-9 {
		res.ExperienceOnlyDelta = 0
	}
	return res
}

// InterviewOddsFactor represents one additive odds component for unified interview evaluation.
type InterviewOddsFactor struct {
	LabelKey string
	Delta    float64
}

// InterviewOddsInput captures all read-only inputs for unified job application Preview & Stage 2 Panel odds.
type InterviewOddsInput struct {
	Edu                   float64
	Rep                   float64
	Unemp                 float64
	Career                CareerDef
	RemoteTier            string
	ChronicBurnout        bool
	Innate                InnateAttributes
	CongenitalTraits      []string
	EarnedTraits          []string
	MajorMatch            CareerMajorMatch
	ExpMatch              CareerExperienceMatch
	CredBonus             float64
	PublicationsCount     int
	UniTierHiringDelta    float64
	VeteranHiringBonus    float64
	PrepBonus             float64 // 0 on apply_job Preview; iv.PrepBonus on Stage 2 Panel
	PitchDelta            float64 // 0 on apply_job Preview; pitch alignment on Stage 2 Panel
	CriminalLogDelta      float64 // log-odds shift from EvaluateCriminalCareerImpact
	LanguageLogDelta      float64 // log-odds penalty (< 0) from ForeignJobLanguageLogDelta
	UnionBonus            float64 // additive bonus (> 0) from UnionInterviewBonus
	CrossBorderNoWorkAuth bool    // true when applying cross-border remote without employer-country work authorization
	UnemployedMonths      int     // months unemployed for duration-dependence callback scarring (Kroft et al. QJE)
	AgeYears              int     // applicant age for 50+ ageism spline (Neumark et al. JPE)
}

// RemoteGeoLocalizationMult computes realistic Employer-of-Record / geographic pay localization
// for cross-border remote offers (v2.2.0 B4 / AUD-11): geometric wage blend within [0.15, 0.90]
// so high-CoL pairs (e.g. Berlin->NYC ~0.79x) remain viable while extreme geo-arbitrage
// (e.g. Lagos->NYC) is grounded at 0.15x rather than 0.45x.
func RemoteGeoLocalizationMult(remoteTier string, resWageUSD, empWageUSD float64) float64 {
	if remoteTier != RemoteRegional && remoteTier != RemoteGlobal {
		return 1.0
	}
	if empWageUSD <= 0 {
		return 0.85
	}
	ratio := math.Max(resWageUSD/empWageUSD, 0.001)
	return clampApt(math.Pow(ratio, 0.65), 0.15, 0.90)
}

// InterviewOddsResult holds the unified transparent probability breakdown clamped to [0.03, 0.95].
type InterviewOddsResult struct {
	BaseRate  float64
	Factors   []InterviewOddsFactor
	FinalOdds float64
}

// ComputeInterviewOdds is the single source of truth shared by apply_job.Plan (Preview) and Stage 2 Panel resolution.
// Base hiring rate (0.42) and piecewise cyclical unemployment slope track BLS CPS / Shimer U->E job-finding bounds
// (~40%–45% in expansions near 4%–5% unemployment, ~10%–25% in 10%+ unemployment recessions).
func ComputeInterviewOdds(in InterviewOddsInput) InterviewOddsResult {
	const baseRate = 0.42
	var macroDelta float64
	if in.Unemp <= 0.05 {
		macroDelta = clampApt(-(in.Unemp-0.05)*2.0, 0.0, 0.06)
	} else {
		macroDelta = clampApt(-(in.Unemp-0.05)*3.8, -0.34, 0.0)
	}
	factors := []InterviewOddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampApt((in.Edu-in.Career.MinEducation)*0.011, -0.30, 0.26)},
		{LabelKey: "modern.odds.reputation", Delta: clampApt(in.Rep*0.004, -0.15, 0.20)},
		{LabelKey: "modern.odds.macro_unemp", Delta: macroDelta},
	}
	switch in.RemoteTier {
	case RemoteRegional:
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.remote_gate", Delta: -0.10})
	case RemoteGlobal:
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.remote_gate", Delta: -0.20})
	}
	if in.CrossBorderNoWorkAuth {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.remote_gate", Delta: -0.10})
	}
	if in.ChronicBurnout {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.15})
	}
	if chaBias := CharismaOddsBias(in.Innate, in.CongenitalTraits); chaBias != 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.charisma", Delta: chaBias})
	}
	if luckBias := LuckOddsBias(in.Innate, in.CongenitalTraits); luckBias != 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.luck", Delta: luckBias})
	}
	if overPen := OverCapOddsPenalty(in.Career.MinEducation, SoftCapFor(in.Innate.Normalized().Intellect)); overPen < 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.over_cap", Delta: overPen})
	}
	if earnedBias := EarnedTraitOddsBias(in.EarnedTraits, "job"); earnedBias != 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
	}
	if in.MajorMatch.OddsDelta != 0 {
		key := "modern.odds.major_match"
		if in.MajorMatch.MinorMatch {
			key = "modern.odds.minor_match"
		}
		factors = append(factors, InterviewOddsFactor{LabelKey: key, Delta: in.MajorMatch.OddsDelta})
	}
	if in.MajorMatch.SpecBonusDelta > 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.spec_match", Delta: in.MajorMatch.SpecBonusDelta})
	}
	if in.CredBonus > 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.cred_match", Delta: in.CredBonus})
	}
	if in.PublicationsCount > 0 {
		tr := careerTrackOf(in.Career)
		if tr == "science" || tr == "education" {
			factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.publications", Delta: 0.05})
		}
	}
	if in.UniTierHiringDelta != 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.uni_tier", Delta: in.UniTierHiringDelta})
	}
	if in.VeteranHiringBonus > 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.veteran_service", Delta: in.VeteranHiringBonus})
	}
	if in.ExpMatch.ExperienceOnlyDelta != 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.experience", Delta: in.ExpMatch.ExperienceOnlyDelta})
	}
	if in.ExpMatch.RecentGradDelta > 0 {
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.recent_grad", Delta: in.ExpMatch.RecentGradDelta})
	}

	// Tier 1 Probability Repair: Kroft-Lange-Notowidigdo unemployment duration scarring (months 3-10 decay, plateauing after).
	if in.UnemployedMonths >= 3 {
		scarMo := float64(min(in.UnemployedMonths, 12))
		scarDelta := -clampApt(0.015*(scarMo-2.0), 0, 0.11)
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.unemp_duration", Delta: scarDelta})
	}
	// Tier 1 Probability Repair: Neumark et al. age 50+ hiring callback ageism spline.
	if in.AgeYears >= 50 {
		agePen := -clampApt(float64(in.AgeYears-49)*0.005, 0, 0.08)
		factors = append(factors, InterviewOddsFactor{LabelKey: "modern.odds.age_bias", Delta: agePen})
	}

	// Pure log-odds composition (retiring the legacy linear + logit hybrid).
	maxCeiling := 0.88
	switch {
	case in.Career.Rung >= 5:
		maxCeiling = 0.76
	case in.Career.Rung == 4:
		maxCeiling = 0.80
	case in.Career.Rung == 3:
		maxCeiling = 0.85
	}
	logFactors := make([]LogOddsFactor, 0, len(factors)+5)
	for _, f := range factors {
		if !math.IsNaN(f.Delta) && !math.IsInf(f.Delta, 0) {
			logFactors = append(logFactors, LogOddsFactor{LabelKey: f.LabelKey, LogOddsDelta: f.Delta * 4.0})
		}
	}
	if in.PrepBonus != 0 {
		logFactors = append(logFactors, LogOddsFactor{LabelKey: "modern.odds.exam_prep", LogOddsDelta: in.PrepBonus * 3.2})
	}
	if in.PitchDelta != 0 {
		logFactors = append(logFactors, LogOddsFactor{LabelKey: "modern.odds.pitch_style", LogOddsDelta: in.PitchDelta * 3.0})
	}
	if in.CriminalLogDelta != 0 {
		logFactors = append(logFactors, LogOddsFactor{LabelKey: "modern.odds.criminal_record", LogOddsDelta: in.CriminalLogDelta})
	}
	if in.LanguageLogDelta < 0 {
		logFactors = append(logFactors, LogOddsFactor{LabelKey: "modern.odds.lang_barrier", LogOddsDelta: in.LanguageLogDelta})
	}
	if in.UnionBonus > 0 {
		logFactors = append(logFactors, LogOddsFactor{LabelKey: "modern.odds.union_member", LogOddsDelta: in.UnionBonus * 4.0})
	}
	effCap := maxCeiling
	if in.PrepBonus == 0 && in.PitchDelta == 0 {
		effCap = maxCeiling - 0.03
	}
	logRes := ComputeLogOdds(baseRate, logFactors, 0.03, effCap)
	outFactors := make([]InterviewOddsFactor, len(logRes.Factors))
	for i, c := range logRes.Factors {
		outFactors[i] = InterviewOddsFactor(c)
	}
	return InterviewOddsResult{
		BaseRate:  baseRate,
		Factors:   outFactors,
		FinalOdds: logRes.FinalOdds,
	}
}

// ComputeOfferNegotiationOdds computes balanced win / hold / rescind probabilities for asking +12% pay (UP-79).
// Unemployment slack and lack of current employment meaningfully raise rescind risk so counteroffering is a genuine trade-off.
func ComputeOfferNegotiationOdds(employed bool, unempRate float64, rung int, rep, chaBias, luckBias float64) (pWin, pHold, pRescind float64) {
	unempSlack := clampApt((unempRate-0.04)*2.2, -0.04, 0.20)
	employedWin := 0.0
	employedRescind := 0.0
	if employed {
		employedWin = 0.12
		employedRescind = -0.09
	}
	rungRescind := 0.0
	switch {
	case rung <= 1:
		rungRescind = 0.08
	case rung >= 4:
		rungRescind = -0.03
	}
	pWin = clampApt(0.38+employedWin+rep*0.0025+chaBias*0.80+luckBias*0.60-unempSlack*0.60, 0.12, 0.72)
	pRescind = clampApt(0.24+employedRescind+rungRescind+unempSlack-chaBias*0.45, 0.08, 0.48)
	if pWin+pRescind > 0.90 {
		excess := (pWin + pRescind) - 0.90
		pWin = math.Max(0.10, pWin-excess*0.5)
		pRescind = math.Max(0.08, 0.90-pWin)
	}
	pHold = math.Max(0.0, 1.0-pWin-pRescind)
	return pWin, pHold, pRescind
}

func degreeTierRank(tier string) int {
	switch tier {
	case DegreeVocational:
		return 1
	case DegreeBachelors:
		return 2
	case DegreeMasters, DegreeMBA, DegreeProfessional:
		return 3
	case DegreePhD:
		return 4
	default:
		return 0
	}
}

// ScoreCareerRelevance computes deterministic candidate-role relevance (without jitter)
// combining career history, seniority fit, lateral pivot fit, degree/major/faculty affinity,
// active credentials, peer-reviewed publications, and education band alignment.
func ScoreCareerRelevance(
	c CareerDef,
	faculties []FacultyDef,
	edu float64,
	earned []EarnedDegree,
	legacy []string,
	activeCredTags []string,
	workISO3 string,
	hasMeister bool,
	history []TrackExperience,
	active CareerComponent,
	currentTick kernel.Tick,
	publicationsCount ...int,
) float64 {
	effHist := EffectiveCareerHistory(history, active, currentTick)
	cTrack := careerTrackOf(c)
	mm := EvaluateCareerMajorMatch(c, earned, legacy, workISO3, hasMeister)
	exp := EvaluateCareerExperienceMatch(c, effHist, active, earned, legacy, activeCredTags, workISO3, hasMeister, currentTick)

	score := 0.0

	// 1. Same-track experience & seniority fit.
	if exp.TrackMatch {
		score += 40.0 + math.Min(float64(exp.SameTrackMonths)/6.0, 15.0)
		switch {
		case c.Rung == exp.SameTrackRung+1:
			if exp.SameTrackMonths >= 18 {
				score += 28.0
			} else {
				score += 20.0
			}
		case c.Rung == exp.SameTrackRung:
			score += 25.0
		case c.Rung == exp.SameTrackRung-1:
			score += 10.0
		case c.Rung <= exp.SameTrackRung-2:
			score -= 15.0
		}
		if c.Branch != "" && c.Branch != BranchCore && c.Branch == exp.SameTrackPeakBranch {
			score += 8.0
		}
	} else if exp.MgmtTransfer {
		score += 22.0
	} else if exp.AdjacentMatch {
		score += 18.0
	}

	// 2. Academic major, recent-grad surge, minor, and faculty affinity.
	if mm.ExactMajor {
		score += 35.0
		if c.MajorGateMode == MajorGateHard {
			score += 15.0
		}
		if mm.SpecMatch {
			score += 8.0
		}
		if hasRecentExactMajorGrad(c, earned, currentTick) {
			otherMonths := 0
			for _, h := range effHist {
				if h.TrackID != cTrack {
					otherMonths += h.TotalMonths
				}
			}
			if otherMonths < 24 {
				score += 25.0
			}
		}
	} else if mm.MinorMatch {
		score += 16.0
	} else if len(faculties) > 0 {
		degs := EffectiveEarnedDegrees(earned, legacy)
		favored := false
		for _, d := range degs {
			for _, fac := range faculties {
				if fac.ID == d.MajorID && slices.Contains(fac.FavoredTracks, cTrack) {
					favored = true
					break
				}
			}
			if favored {
				break
			}
		}
		if favored {
			score += 12.0
		}
	}

	// 3. Degree tier utilization.
	if c.RequiredDegree != "" {
		highestRank := 0
		highestTier := ""
		for _, d := range EffectiveEarnedDegrees(earned, legacy) {
			if r := degreeTierRank(d.Tier); r > highestRank {
				highestRank = r
				highestTier = d.Tier
			}
		}
		reqRank := degreeTierRank(c.RequiredDegree)
		if highestRank > 0 && reqRank > 0 {
			if c.RequiredDegree == highestTier || reqRank == highestRank {
				score += 12.0
			} else if reqRank == highestRank-1 {
				score += 6.0
			}
		}
	}

	// 4. Active license / certification match.
	if c.RequiredCredTag != "" && slices.Contains(activeCredTags, c.RequiredCredTag) {
		score += 20.0
	}
	if CareerCredentialBonus(c, activeCredTags) > 0 {
		score += 10.0
	}

	// 5. Academic publishing synergy (+8..+14 relevance on science/education tracks).
	if len(publicationsCount) > 0 && publicationsCount[0] > 0 && (cTrack == "science" || cTrack == "education") {
		score += 8.0 + math.Min(float64(publicationsCount[0]-1)*2.0, 6.0)
	}

	// 6. Education band fit.
	eduDiff := edu - c.MinEducation
	switch {
	case eduDiff >= 0 && eduDiff <= 18:
		score += 10.0
	case eduDiff > 30:
		score -= 8.0
	}

	return score
}

// PickCareerForOpportunity selects a concrete pack CareerDef ID for Desk job_offer / headhunter_pitch cards,
// honoring CareerHistory, EarnedDegrees, regulated licenses, and Opportunity tier (Likely vs Stretch).
func PickCareerForOpportunity(
	careers []CareerDef,
	faculties []FacultyDef,
	edu float64,
	earned []EarnedDegree,
	legacy []string,
	activeCredTags []string,
	congenital []string,
	workISO3 string,
	hasMeister bool,
	history []TrackExperience,
	active CareerComponent,
	currentTick kernel.Tick,
	tier string,
	roll int,
	targetTrack string,
	targetBranch string,
) string {
	if len(careers) == 0 {
		if targetTrack != "" {
			return ""
		}
		peakRung := active.Rung
		for _, h := range EffectiveCareerHistory(history, active, currentTick) {
			dec := DecayTrackExperience(h, active, currentTick)
			if dec.EffRung > peakRung {
				peakRung = dec.EffRung
			}
		}
		return PickRoleForProgression(edu, legacy, peakRung, tier, roll)
	}
	sorted := slices.Clone(careers)
	slices.SortFunc(sorted, func(a, b CareerDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	effHist := EffectiveCareerHistory(history, active, currentTick)
	lame := HasTrait(congenital, CongLame)
	eduSlack := 14.0
	if tier == OppTierStretch || tier == OppTierDream {
		eduSlack = 20.0
	}

	type scoredRole struct {
		def   CareerDef
		score float64
	}
	var eligible []scoredRole
	currentWageMult := 0.0
	if active.CareerDefID != "" {
		for _, c := range sorted {
			if c.ID == active.CareerDefID {
				currentWageMult = c.WageMult
				break
			}
		}
	}
	for _, c := range sorted {
		if IsSpecialHobbyCareer(c.ID) && (targetTrack == "" || careerTrackOf(c) != targetTrack) {
			continue
		}
		if lame && c.ID == "field_technician" {
			continue
		}
		if targetTrack != "" && careerTrackOf(c) != targetTrack {
			continue
		}
		if targetBranch != "" && c.Branch != "" && c.Branch != BranchCore && c.Branch != targetBranch {
			continue
		}
		maxAllowed := EffectiveMaxRungForRole(c, effHist, active, earned, legacy, activeCredTags, workISO3, hasMeister, currentTick)
		if c.Rung > maxAllowed {
			continue
		}
		if c.RequiredDegree != "" && !SatisfiesDegree(earned, legacy, c.RequiredDegree, "", workISO3, hasMeister) {
			continue
		}
		mm := EvaluateCareerMajorMatch(c, earned, legacy, workISO3, hasMeister)
		if mm.HardBlocked {
			continue
		}
		if c.RequiredCredTag != "" && !slices.Contains(activeCredTags, c.RequiredCredTag) {
			continue
		}
		if c.MinEducation > edu+eduSlack {
			continue
		}
		sc := ScoreCareerRelevance(c, faculties, edu, earned, legacy, activeCredTags, workISO3, hasMeister, effHist, active, currentTick)
		if tier == OppTierStretch || tier == OppTierDream {
			sc += float64(c.Rung) * 6.0
		}
		eligible = append(eligible, scoredRole{def: c, score: sc})
	}
	// Exclude the actor's exact currently held role so employed actors never receive offers
	// for the identical role they already hold (QA-22).
	if active.EmployerID != 0 && active.CareerDefID != "" && len(eligible) > 0 {
		filtered := make([]scoredRole, 0, len(eligible))
		for _, item := range eligible {
			if item.def.ID != active.CareerDefID {
				filtered = append(filtered, item)
			}
		}
		eligible = filtered
	}
	// Prevent employed players (especially headhunter pitches) from being offered entry/downgrade roles
	// whenever equal-or-higher seniority roles exist in their eligible pool.
	if active.EmployerID != 0 && active.Rung > 0 && len(eligible) > 0 {
		var senior []scoredRole
		if tier == OppTierStretch || tier == OppTierDream {
			for _, item := range eligible {
				if item.def.Rung > active.Rung && (currentWageMult <= 0 || item.def.WageMult > currentWageMult*0.95) {
					senior = append(senior, item)
				}
			}
		}
		if len(senior) == 0 {
			for _, item := range eligible {
				if item.def.Rung >= active.Rung && item.def.ID != active.CareerDefID {
					senior = append(senior, item)
				}
			}
		}
		if len(senior) > 0 {
			eligible = senior
		}
	}
	if len(eligible) == 0 {
		if targetTrack != "" || (active.EmployerID != 0 && active.CareerDefID != "") {
			return ""
		}
		return PickRoleForProgression(edu, legacy, active.Rung, tier, roll)
	}
	slices.SortFunc(eligible, func(a, b scoredRole) int {
		if n := cmp.Compare(b.score, a.score); n != 0 {
			return n
		}
		if n := cmp.Compare(b.def.Rung, a.def.Rung); n != 0 {
			return n
		}
		return cmp.Compare(a.def.ID, b.def.ID)
	})
	topN := min(len(eligible), 4)
	if roll < 0 {
		roll = -roll
	}
	return eligible[roll%topN].def.ID
}

// SideHustleSpec describes deterministic parameters for youth and adult side hustles.
type SideHustleSpec struct {
	ID            string
	MinAge        int
	MaxAge        int
	BaseWageMult  float64
	BWCost        int
	AmbientStress float64
	AdultTaxed    bool
	MinEdu        float64
	SchoolEduMult float64
}

var sideHustleCatalog = map[string]SideHustleSpec{
	SideHustleTeenPartTime: {
		ID:            SideHustleTeenPartTime,
		MinAge:        12,
		MaxAge:        17,
		BaseWageMult:  0.18,
		BWCost:        14,
		AmbientStress: 6.0,
		AdultTaxed:    false,
		MinEdu:        0,
		SchoolEduMult: 0.65,
	},
	SideHustleGigDelivery: {
		ID:            SideHustleGigDelivery,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.32,
		BWCost:        14,
		AmbientStress: 7.0,
		AdultTaxed:    true,
		MinEdu:        0,
		SchoolEduMult: 1.0,
	},
	SideHustleFreelanceConsulting: {
		ID:            SideHustleFreelanceConsulting,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.50,
		BWCost:        14,
		AmbientStress: 7.0,
		AdultTaxed:    true,
		MinEdu:        55,
		SchoolEduMult: 1.0,
	},
	SideHustleDigitalMicroshop: {
		ID:            SideHustleDigitalMicroshop,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.45,
		BWCost:        14,
		AmbientStress: 7.0,
		AdultTaxed:    true,
		MinEdu:        40,
		SchoolEduMult: 1.0,
	},
	SideHustleAcademicTutoring: {
		ID:            SideHustleAcademicTutoring,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.42,
		BWCost:        12,
		AmbientStress: 5.5,
		AdultTaxed:    true,
		MinEdu:        65,
		SchoolEduMult: 1.0,
	},
	SideHustleRideshareDriver: {
		ID:            SideHustleRideshareDriver,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.38,
		BWCost:        15,
		AmbientStress: 7.5,
		AdultTaxed:    true,
		MinEdu:        0,
		SchoolEduMult: 1.0,
	},
	SideHustleSkilledHandyman: {
		ID:            SideHustleSkilledHandyman,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.46,
		BWCost:        15,
		AmbientStress: 6.5,
		AdultTaxed:    true,
		MinEdu:        25,
		SchoolEduMult: 1.0,
	},
	SideHustleCreatorChannel: {
		ID:            SideHustleCreatorChannel,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.36,
		BWCost:        13,
		AmbientStress: 6.5,
		AdultTaxed:    true,
		MinEdu:        35,
		SchoolEduMult: 1.0,
	},
	SideHustleLicensedAdvisory: {
		ID:            SideHustleLicensedAdvisory,
		MinAge:        22,
		MaxAge:        75,
		BaseWageMult:  0.72,
		BWCost:        13,
		AmbientStress: 8.0,
		AdultTaxed:    true,
		MinEdu:        70,
		SchoolEduMult: 1.0,
	},
	SideHustleIndieAppSideproject: {
		ID:            SideHustleIndieAppSideproject,
		MinAge:        18,
		MaxAge:        75,
		BaseWageMult:  0.48,
		BWCost:        14,
		AmbientStress: 7.5,
		AdultTaxed:    true,
		MinEdu:        50,
		SchoolEduMult: 1.0,
	},
}

// AllSideHustleIDs returns all canonical side-hustle IDs in deterministic UI order.
func AllSideHustleIDs() []string {
	return []string{
		SideHustleTeenPartTime,
		SideHustleGigDelivery,
		SideHustleFreelanceConsulting,
		SideHustleDigitalMicroshop,
		SideHustleAcademicTutoring,
		SideHustleRideshareDriver,
		SideHustleSkilledHandyman,
		SideHustleCreatorChannel,
		SideHustleLicensedAdvisory,
		SideHustleIndieAppSideproject,
	}
}

// AllAdultSideHustleIDs returns canonical adult side-hustle IDs in deterministic cycle order.
func AllAdultSideHustleIDs() []string {
	return []string{
		SideHustleGigDelivery,
		SideHustleFreelanceConsulting,
		SideHustleDigitalMicroshop,
		SideHustleAcademicTutoring,
		SideHustleRideshareDriver,
		SideHustleSkilledHandyman,
		SideHustleCreatorChannel,
		SideHustleLicensedAdvisory,
		SideHustleIndieAppSideproject,
	}
}

// LookupSideHustle returns the canonical SideHustleSpec for id.
func LookupSideHustle(id string) (SideHustleSpec, bool) {
	spec, ok := sideHustleCatalog[id]
	return spec, ok
}

// ComputeSideHustleMonthlyGross computes exact deterministic monthly gross side-hustle earnings using 128-bit math.
func ComputeSideHustleMonthlyGross(spec SideHustleSpec, scaledMedianWage kernel.Amount, edu float64) kernel.Amount {
	if scaledMedianWage <= 0 || spec.BaseWageMult <= 0 {
		return 0
	}
	mult := spec.BaseWageMult
	switch spec.ID {
	case SideHustleFreelanceConsulting:
		mult *= 1.0 + clampApt((edu-55.0)/100.0, 0, 0.45)
	case SideHustleAcademicTutoring:
		mult *= 1.0 + clampApt((edu-60.0)/100.0, 0, 0.35)
	case SideHustleLicensedAdvisory:
		mult *= 1.0 + clampApt((edu-70.0)/100.0, 0, 0.30)
	case SideHustleIndieAppSideproject:
		mult *= 1.0 + clampApt((edu-50.0)/100.0, 0, 0.30)
	}
	bps := int64(math.Round(mult * 10_000.0))
	if bps <= 0 {
		return 0
	}
	gross, err := kernel.MulDiv(scaledMedianWage, bps, 10_000)
	if err != nil || gross <= 0 {
		return 0
	}
	return gross
}

// IsEquityEligibleRole reports whether a salaried career definition qualifies for RSU grants.
func IsEquityEligibleRole(cdef CareerDef) bool {
	if cdef.Rung < 3 || IsSpecialHobbyCareer(cdef.ID) || IsJudicialRole(cdef.ID) {
		return false
	}
	track := careerTrackOf(cdef)
	switch track {
	case "policy", "education", "public_safety", "military":
		return false
	case "medicine", "allied_health":
		return cdef.Rung >= 5
	default:
		return true
	}
}

// ComputeRSUGrantMillis computes initial 4-year RSU grant units in milli-shares using 128-bit arithmetic.
func ComputeRSUGrantMillis(cdef CareerDef, monthlySalary, marketPrice kernel.Amount) int64 {
	if !IsEquityEligibleRole(cdef) || monthlySalary <= 0 || marketPrice <= 0 {
		return 0
	}
	var annualFrac float64
	switch cdef.Rung {
	case 3:
		annualFrac = 0.15
	case 4:
		annualFrac = 0.25
	case 5:
		annualFrac = 0.38
	case 6:
		annualFrac = 0.55
	default:
		annualFrac = 0.75
	}
	totalGrant, err := kernel.MulDiv(monthlySalary, int64(math.Round(annualFrac*48.0*10_000.0)), 10_000)
	if err != nil || totalGrant <= 0 {
		return 0
	}
	millisAmt, err := kernel.MulDiv(totalGrant, 1000, int64(marketPrice))
	if err != nil || millisAmt <= 0 {
		return 0
	}
	millis := int64(millisAmt)
	if millis < 1_000 {
		return 1_000
	}
	if millis > 100_000_000 {
		return 100_000_000
	}
	return millis
}

// ComputeRSUVestedUnitsForTick returns newly vested milli-shares for sched at tick (25% cliff, linear remainder).
func ComputeRSUVestedUnitsForTick(sched kernel.VestingSchedule, tick kernel.Tick) int64 {
	if !sched.Active || sched.TotalUnits <= 0 || tick < sched.CliffTick {
		return 0
	}
	var target int64
	if tick >= sched.EndTick || sched.EndTick <= sched.CliffTick {
		target = sched.TotalUnits
	} else {
		cliffUnits := sched.TotalUnits / 4
		rem := sched.TotalUnits - cliffUnits
		elapsed := int64(tick - sched.CliffTick)
		span := int64(sched.EndTick - sched.CliffTick)
		extraAmt, err := kernel.MulDiv(kernel.Amount(rem), elapsed, span)
		if err != nil {
			extraAmt = 0
		}
		target = cliffUnits + int64(extraAmt)
		if target > sched.TotalUnits {
			target = sched.TotalUnits
		}
	}
	if target <= sched.VestedUnits {
		return 0
	}
	return target - sched.VestedUnits
}

package sim

import (
	"context"
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// TrophyItem describes one derived cross-life feat on the Hall of Fame Trophy Wall (zero save bloat, v2.14.0 D2).
type TrophyItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"` // longevity | wealth | dynasty | mobility | impact | mastery
	Unlocked    bool   `json:"unlocked"`
	Progress    string `json:"progress"`
	Current     int    `json:"current"`
	Target      int    `json:"target"`
	ProgressPct int    `json:"progress_pct"`
}

// TrophyWallView aggregates all derived cross-life achievements.
type TrophyWallView struct {
	UnlockedCount int          `json:"unlocked_count"`
	TotalCount    int          `json:"total_count"`
	Trophies      []TrophyItem `json:"trophies"`
}

// QueryTrophyWall derives ~20 rare cross-life feats purely from archived []HallOfFameRecord + active WorldState.
func (e *Engine) QueryTrophyWall(lang string) TrophyWallView {
	if e == nil {
		return TrophyWallView{}
	}
	if lang != "ru" {
		lang = "en"
	}
	var rows []storage.HallOfFameRecord
	if e.timelineStore != nil {
		if r, err := e.timelineStore.QueryHallOfFame(context.Background(), storage.HallOfFameFilter{
			FilterMode: "all", SortBy: "recent", Limit: 5000,
		}); err == nil {
			rows = r
		}
	}

	var (
		maxAge        int
		maxNWUSD      kernel.Amount
		maxGen        int
		maxCountries  int
		maxChildren   int
		maxBusinesses int
		maxCharityUSD kernel.Amount
		maxCivicRung  int
		goldMedals    int
		ironmanCount  int
		totalLives    = len(rows)
		birthISOs     = make(map[string]struct{})
		starredCount  int
		notesCount    int
		giftsFound    int
		dreamDone     bool
		hasGreatGrand bool
		hasPetsLoved  int
		workYears     int
		creativeWorks int
	)

	for _, r := range rows {
		if r.AgeYears > maxAge {
			maxAge = r.AgeYears
		}
		if r.PeakNetWorthUSD > maxNWUSD {
			maxNWUSD = r.PeakNetWorthUSD
		}
		if r.DynastyGeneration > maxGen {
			maxGen = r.DynastyGeneration
		}
		if r.CountriesLived > maxCountries {
			maxCountries = r.CountriesLived
		}
		if r.ChildrenCount > maxChildren {
			maxChildren = r.ChildrenCount
		}
		if r.BusinessesFounded > maxBusinesses {
			maxBusinesses = r.BusinessesFounded
		}
		if r.TotalCharityUSD > maxCharityUSD {
			maxCharityUSD = r.TotalCharityUSD
		}
		if r.PeakCivicRung > maxCivicRung {
			maxCivicRung = r.PeakCivicRung
		}
		if r.ScenarioMedal == "gold" {
			goldMedals++
		}
		if r.IsIronman {
			ironmanCount++
		}
		if r.BirthCountryISO3 != "" {
			birthISOs[r.BirthCountryISO3] = struct{}{}
		}
		if r.TotalWorkMonths/12 > workYears {
			workYears = r.TotalWorkMonths / 12
		}
	}

	// Merge active life metrics so trophies unlock immediately in-run as well.
	if e != nil && e.State != nil && e.State.ActiveActorID != 0 {
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				if pc.AgeYears > maxAge {
					maxAge = pc.AgeYears
				}
				if nw := e.NetWorthUSD(actor.ID); nw > maxNWUSD {
					maxNWUSD = nw
				}
				if g := modern.EffectiveDynastyGeneration(pc); g > maxGen {
					maxGen = g
				}
				if len(pc.VisitedISO3s) > maxCountries {
					maxCountries = len(pc.VisitedISO3s)
				}
				if ch := len(e.State.Graph.Outgoing(actor.ID, kernel.RelChild)); ch > maxChildren {
					maxChildren = ch
				}
				if pc.TotalCharityDonatedUSD > maxCharityUSD {
					maxCharityUSD = pc.TotalCharityDonatedUSD
				}
				if pc.CivicOffice != nil && pc.CivicOffice.PeakRung > maxCivicRung {
					maxCivicRung = pc.CivicOffice.PeakRung
				}
				starredCount = len(pc.StarredChronicleSeqs)
				notesCount = len(pc.PlayerNotes)
				giftsFound = len(pc.DiscoveredGifts)
				dreamDone = pc.ChildhoodDreamFulfilled
				if len(e.State.Graph.Outgoing(actor.ID, kernel.RelGreatGrandchild)) > 0 || len(e.State.Graph.Outgoing(actor.ID, kernel.RelGreatGrandparent)) > 0 {
					hasGreatGrand = true
				}
				if pc.LifetimeMetrics != nil {
					hasPetsLoved = pc.LifetimeMetrics.PetsLoved
					if pc.LifetimeMetrics.YearsWorked > workYears {
						workYears = pc.LifetimeMetrics.YearsWorked
					}
				}
			}
			if cs, okC, _ := kernel.GetComponent[modern.CreativeStudioComponent](actor, e.Components, modern.CompCreative); okC {
				creativeWorks = len(cs.Catalog)
			}
		}
	}

	mk := func(id, cat string, unlocked bool, cur, target int, prog string) TrophyItem {
		if cur < 0 {
			cur = 0
		}
		pct := 0
		if unlocked {
			pct = 100
			if target > 0 && cur < target {
				cur = target
			}
		} else if target > 0 && cur > 0 {
			pct = (cur * 100) / target
			if pct > 100 {
				pct = 100
			}
		}
		return TrophyItem{
			ID:          id,
			Title:       e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy."+id+".title", nil)),
			Description: e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy."+id+".desc", nil)),
			Category:    cat,
			Unlocked:    unlocked,
			Progress:    prog,
			Current:     cur,
			Target:      target,
			ProgressPct: pct,
		}
	}

	dreamProg := e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_dream_active", nil))
	if dreamDone {
		dreamProg = e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_dream_done", nil))
	}
	yearsProg := func(cur, target int) string {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_years", map[string]kernel.ParamValue{
			"Current": kernel.IntParam(int64(cur)),
			"Target":  kernel.IntParam(int64(target)),
		}))
	}
	genProg := func(cur, target int) string {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_gen", map[string]kernel.ParamValue{
			"Current": kernel.IntParam(int64(cur)),
			"Target":  kernel.IntParam(int64(target)),
		}))
	}
	rungProg := func(cur, target int) string {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_rung", map[string]kernel.ParamValue{
			"Current": kernel.IntParam(int64(cur)),
			"Target":  kernel.IntParam(int64(target)),
		}))
	}
	livesProg := e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.prog_lives", map[string]kernel.ParamValue{
		"Count": kernel.IntParam(int64(totalLives)),
	}))

	chroniclerCur := max(starredCount, notesCount)
	chroniclerProg := e.RenderTextRef(lang, kernel.NewTextRef("modern.trophy.chronicler_prog", map[string]kernel.ParamValue{
		"Stars": kernel.IntParam(int64(starredCount)),
		"Notes": kernel.IntParam(int64(notesCount)),
	}))
	nwUSDK := int(maxNWUSD / 100_000)
	if nwUSDK < 0 {
		nwUSDK = 0
	}
	charityUSDK := int(maxCharityUSD / 100_000)
	if charityUSDK < 0 {
		charityUSDK = 0
	}
	dreamCur := 0
	if dreamDone {
		dreamCur = 1
	}
	archiveCur := totalLives
	if creativeWorks*10/3 > archiveCur {
		archiveCur = creativeWorks * 10 / 3
	}
	if workYears/4 > archiveCur {
		archiveCur = workYears / 4
	}
	trophies := []TrophyItem{
		mk("centenarian", "longevity", maxAge >= 100, maxAge, 100, yearsProg(maxAge, 100)),
		mk("octogenarian", "longevity", maxAge >= 80, maxAge, 80, yearsProg(maxAge, 80)),
		mk("first_million", "wealth", maxNWUSD >= 100_000_000, nwUSDK, 1000, fmt.Sprintf("$%.0fK/$1M", float64(maxNWUSD)/100_000.0)),
		mk("decamillionaire", "wealth", maxNWUSD >= 1_000_000_000, nwUSDK, 10_000, fmt.Sprintf("$%.1fM/$10M", float64(maxNWUSD)/100_000_000.0)),
		mk("billionaire", "wealth", maxNWUSD >= 100_000_000_000, nwUSDK, 1_000_000, fmt.Sprintf("$%.1fM/$1B", float64(maxNWUSD)/100_000_000.0)),
		mk("three_gen_dynasty", "dynasty", maxGen >= 3, maxGen, 3, genProg(maxGen, 3)),
		mk("four_gen_patriarch", "dynasty", hasGreatGrand || maxGen >= 4, maxGen, 4, genProg(maxGen, 4)),
		mk("big_family", "dynasty", maxChildren >= 4, maxChildren, 4, fmt.Sprintf("%d/4", maxChildren)),
		mk("global_nomad", "mobility", maxCountries >= 10, maxCountries, 10, fmt.Sprintf("%d/10", maxCountries)),
		mk("atlas_explorer", "mobility", len(birthISOs) >= 15, len(birthISOs), 15, fmt.Sprintf("%d/15", len(birthISOs))),
		mk("serial_founder", "wealth", maxBusinesses >= 3, maxBusinesses, 3, fmt.Sprintf("%d/3", maxBusinesses)),
		mk("philanthropist", "impact", maxCharityUSD >= 10_000_000, charityUSDK, 100, fmt.Sprintf("$%.0fK/$100K", float64(maxCharityUSD)/100_000.0)),
		mk("statesperson", "impact", maxCivicRung >= 3, maxCivicRung, 3, rungProg(maxCivicRung, 3)),
		mk("gold_medalist", "mastery", goldMedals >= 1, goldMedals, 1, fmt.Sprintf("%d/1", goldMedals)),
		mk("ironman_veteran", "mastery", ironmanCount >= 3, ironmanCount, 3, fmt.Sprintf("%d/3", ironmanCount)),
		mk("chronicler", "mastery", starredCount >= 3 || notesCount >= 3, chroniclerCur, 3, chroniclerProg),
		mk("childhood_dreamer", "mastery", dreamDone, dreamCur, 1, dreamProg),
		mk("gifted_spark", "mastery", giftsFound >= 2, giftsFound, 2, fmt.Sprintf("%d/2", giftsFound)),
		mk("animal_friend", "impact", hasPetsLoved >= 3, hasPetsLoved, 3, fmt.Sprintf("%d/3", hasPetsLoved)),
		mk("archive_keeper", "mastery", totalLives >= 10 || creativeWorks >= 3 || workYears >= 40, archiveCur, 10, livesProg),
	}

	unlocked := 0
	for _, tr := range trophies {
		if tr.Unlocked {
			unlocked++
		}
	}
	return TrophyWallView{
		UnlockedCount: unlocked,
		TotalCount:    len(trophies),
		Trophies:      trophies,
	}
}

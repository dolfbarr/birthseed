package modern

import (
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Lifetime Bucket-List categories and player selection constraints (v0.21.3).
const (
	BucketCatTravel       = "travel"
	BucketCatMastery      = "mastery"
	BucketCatFamilyLegacy = "family_legacy"
	BucketCatCareerCivic  = "career_civic"

	BucketListMinSelection = 3
	BucketListMaxSelection = 5
)

// BucketGoalDef defines a canonical milestone target evaluable against live character state.
type BucketGoalDef struct {
	ID          string
	Category    string
	Target      int
	IsMoneyUSDK bool
}

var bucketGoalCatalog = []BucketGoalDef{
	// Travel & Global Mobility
	{ID: "visit_5_countries", Category: BucketCatTravel, Target: 5},
	{ID: "visit_12_countries", Category: BucketCatTravel, Target: 12},
	{ID: "master_second_language", Category: BucketCatTravel, Target: 1},
	{ID: "dual_citizenship", Category: BucketCatTravel, Target: 2},

	// Mastery, Education, Hobbies & Pets
	{ID: "earn_graduate_degree", Category: BucketCatMastery, Target: 1},
	{ID: "publish_or_patent", Category: BucketCatMastery, Target: 1},
	{ID: "hobby_mastery", Category: BucketCatMastery, Target: 1},
	{ID: "train_therapy_pet", Category: BucketCatMastery, Target: 1},

	// Family, Dynasty & Philanthropy
	{ID: "own_primary_home", Category: BucketCatFamilyLegacy, Target: 1},
	{ID: "build_family_home", Category: BucketCatFamilyLegacy, Target: 2},
	{ID: "multi_gen_heirloom", Category: BucketCatFamilyLegacy, Target: 1},
	{ID: "philanthropy_legacy", Category: BucketCatFamilyLegacy, Target: 25, IsMoneyUSDK: true},

	// Career, Entrepreneurship & Civic Leadership
	{ID: "reach_executive", Category: BucketCatCareerCivic, Target: 6},
	{ID: "found_profitable_firm", Category: BucketCatCareerCivic, Target: 3},
	{ID: "millionaire_net_worth", Category: BucketCatCareerCivic, Target: 1000, IsMoneyUSDK: true},
	{ID: "serve_civic_office", Category: BucketCatCareerCivic, Target: 1},
}

// BucketGoalCatalog returns all 16 canonical lifetime aspirations in deterministic display order.
func BucketGoalCatalog() []BucketGoalDef {
	return slices.Clone(bucketGoalCatalog)
}

// AllBucketCategories returns the 4 bucket-list categories in canonical UI order.
func AllBucketCategories() []string {
	return []string{BucketCatTravel, BucketCatMastery, BucketCatFamilyLegacy, BucketCatCareerCivic}
}

// LookupBucketGoal resolves a canonical aspiration definition by ID.
func LookupBucketGoal(id string) (BucketGoalDef, bool) {
	for _, g := range bucketGoalCatalog {
		if g.ID == id {
			return g, true
		}
	}
	return BucketGoalDef{}, false
}

// DefaultBucketListForPerson deterministically assigns 3 starter aspirations aligned with
// the character's innate strengths and personality traits without consuming PRNG state.
func DefaultBucketListForPerson(pc PersonComponent, tick kernel.Tick) []BucketGoalRecord {
	norm := pc.Innate.Normalized()
	picks := make([]string, 0, BucketListMinSelection)
	addPick := func(id string) {
		if slices.Contains(picks, id) {
			return
		}
		if _, ok := LookupBucketGoal(id); ok {
			picks = append(picks, id)
		}
	}

	// Pick 1: intellect / creativity vs wealth / executive ambition.
	switch {
	case HasTrait(pc.Traits, "ambitious") || norm.Willpower >= 13:
		addPick("reach_executive")
	case norm.Intellect >= 13 || HasTrait(pc.Traits, "curious"):
		addPick("earn_graduate_degree")
	case norm.Charisma >= 13 || HasTrait(pc.Traits, "empathetic"):
		addPick("visit_5_countries")
	default:
		addPick("own_primary_home")
	}

	// Pick 2: secondary facet emphasizing travel, legacy, or enterprise.
	switch {
	case HasTrait(pc.Traits, "risk_taker") || norm.Luck >= 13:
		addPick("found_profitable_firm")
	case norm.Physique >= 13:
		addPick("hobby_mastery")
	case HasTrait(pc.Traits, "loyal") || HasTrait(pc.Traits, "empathetic"):
		addPick("build_family_home")
	default:
		addPick("visit_5_countries")
	}

	// Pick 3: fill deterministically to BucketListMinSelection (3) across complementary pillars.
	for _, fallback := range []string{"own_primary_home", "millionaire_net_worth", "earn_graduate_degree", "visit_5_countries"} {
		if len(picks) >= BucketListMinSelection {
			break
		}
		addPick(fallback)
	}

	out := make([]BucketGoalRecord, 0, len(picks))
	for _, id := range picks {
		out = append(out, BucketGoalRecord{GoalID: id, SelectedTick: tick})
	}
	return out
}

// CountBucketProgress returns (completed, total) across a character's active bucket list.
func CountBucketProgress(list []BucketGoalRecord) (completed, total int) {
	total = len(list)
	for _, g := range list {
		if g.Completed {
			completed++
		}
	}
	return completed, total
}

// BucketFulfillmentRating maps completion counts to a canonical End-of-Life fulfillment key.
func BucketFulfillmentRating(completed, total int) string {
	if total <= 0 || completed <= 0 {
		return "unfulfilled"
	}
	if completed >= total {
		if completed >= BucketListMaxSelection {
			return "legendary"
		}
		return "fulfilled"
	}
	return "partial"
}

func countMasterLanguages(pc PersonComponent) int {
	langs := make([]string, 0, len(pc.B2AchievedLangs)+len(pc.LanguageFluencies))
	for _, l := range pc.B2AchievedLangs {
		norm := strings.ToLower(strings.TrimSpace(l))
		if norm != "" && !slices.Contains(langs, norm) {
			langs = append(langs, norm)
		}
	}
	for l, fl := range pc.LanguageFluencies {
		if fl < 65.0 {
			continue
		}
		norm := strings.ToLower(strings.TrimSpace(l))
		if norm != "" && !slices.Contains(langs, norm) {
			langs = append(langs, norm)
		}
	}
	return len(langs)
}

func hasGraduateDegree(pc PersonComponent) bool {
	for _, d := range pc.EarnedDegrees {
		switch d.Tier {
		case DegreeMasters, DegreeMBA, DegreeProfessional, DegreePhD:
			return true
		}
	}
	for _, d := range pc.Degrees {
		switch d {
		case DegreeMasters, DegreeMBA, DegreeProfessional, DegreePhD:
			return true
		}
	}
	return false
}

// EvaluateBucketGoalProgress inspects live ECS/graph state to determine objective progress
// toward goalID without side effects or PRNG consumption.
func EvaluateBucketGoalProgress(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	goalID string,
) (done bool, cur, target int) {
	def, ok := LookupBucketGoal(goalID)
	if !ok || ws == nil || comps == nil || actorID == 0 {
		return false, 0, 0
	}
	target = def.Target
	actor := ws.Entities.Get(actorID)
	if actor == nil {
		return false, 0, target
	}
	pc, hasPC, _ := kernel.GetComponent[PersonComponent](actor, comps, CompPerson)
	if !hasPC {
		return false, 0, target
	}

	switch goalID {
	case "visit_5_countries", "visit_12_countries":
		cur = len(pc.VisitedISO3s)
	case "master_second_language":
		if countMasterLanguages(pc) >= 1 {
			cur = 1
		}
	case "dual_citizenship":
		cur = len(pc.CitizenshipISO3s)
		if cur == 0 && pc.CitizenshipCountryID != 0 {
			cur = 1
		}
	case "earn_graduate_degree":
		if hasGraduateDegree(pc) {
			cur = 1
		}
	case "publish_or_patent":
		hobWorks := 0
		if hob, hasH, _ := kernel.GetComponent[HobbiesComponent](actor, comps, CompHobbies); hasH {
			hobWorks = hob.PublishedWorks
		}
		if pc.PublicationsCount+len(pc.Patents)+hobWorks >= 1 {
			cur = 1
		}
	case "hobby_mastery":
		if hob, hasH, _ := kernel.GetComponent[HobbiesComponent](actor, comps, CompHobbies); hasH {
			mastered := hob.CompetitionMedals > 0 || hob.ProAthletePeakRung >= 2 || hob.ProEsportsPeakRung >= 2
			if !mastered {
				for _, h := range hob.Hobbies {
					if h.Tier == HobbyTierElite || h.PeakTier == HobbyTierElite {
						mastered = true
						break
					}
				}
			}
			if mastered {
				cur = 1
			}
		}
	case "train_therapy_pet":
		if hc, hasHC, _ := kernel.GetComponent[HealthComponent](actor, comps, CompHealth); hasHC {
			for _, pet := range hc.Pets {
				if pet.TherapyCertified || pet.ShowAwards >= 1 {
					cur = 1
					break
				}
			}
		}
	case "own_primary_home":
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			if targetEnt := ws.Entities.Get(edge.To); targetEnt != nil && targetEnt.Alive && targetEnt.Kind == kernel.KindProperty {
				if prop, okP, _ := kernel.GetComponent[PropertyComponent](targetEnt, comps, CompProperty); okP &&
					(prop.IsPrimary || NormalizePropertyUseMode(prop) == PropUsePrimary) {
					cur = 1
					break
				}
			}
		}
	case "build_family_home":
		hasSpouse := false
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			for _, e := range ws.Graph.Outgoing(actorID, rk) {
				if rel := ws.Graph.Get(e.ID); rel != nil {
					st := RelationStage(rel)
					if st == StageDivorced || st == StageWidowed || st == StageSeparated {
						continue
					}
					if sp := ws.Entities.Get(e.OtherEnd(actorID)); sp != nil && sp.Alive {
						hasSpouse = true
						break
					}
				}
			}
		}
		hasDescendant := false
		for _, rk := range []string{kernel.RelChild, kernel.RelGrandchild} {
			for _, e := range ws.Graph.Outgoing(actorID, rk) {
				if c := ws.Entities.Get(e.To); c != nil && c.Alive {
					hasDescendant = true
					break
				}
			}
		}
		if hasSpouse {
			cur++
		}
		if hasDescendant {
			cur++
		}
	case "multi_gen_heirloom":
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			if it := ws.Entities.Get(edge.To); it != nil && it.Alive && it.Kind == kernel.KindItem {
				if ic, okI, _ := kernel.GetComponent[ItemComponent](it, comps, CompItem); okI && ic.IsHeirloom &&
					(ic.HeirloomGenCount >= 2 || EffectiveDynastyGeneration(pc) >= 2 || len(pc.DynastyLineage) >= 1) {
					cur = 1
					break
				}
			}
		}
	case "philanthropy_legacy":
		if pc.Foundation != nil {
			cur = target
		} else {
			cur = int(pc.TotalCharityDonatedUSD / 100_000)
		}
	case "reach_executive":
		maxRung := 0
		if car, hasCar, _ := kernel.GetComponent[CareerComponent](actor, comps, CompCareer); hasCar && car.Rung > maxRung {
			maxRung = car.Rung
		}
		for _, hist := range pc.CareerHistory {
			if hist.PeakRung > maxRung {
				maxRung = hist.PeakRung
			}
		}
		cur = maxRung
	case "found_profitable_firm":
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && bEnt.Kind == kernel.KindBusiness {
				if fc, okF, _ := kernel.GetComponent[FirmComponent](bEnt, comps, CompFirm); okF && fc.PlayerOwned {
					if fc.ProfitMilestoneAwarded || fc.PublicMarketID != 0 {
						cur = target
						break
					}
					if fc.PositiveEBITDAStreak > cur {
						cur = fc.PositiveEBITDAStreak
					}
				}
			}
		}
	case "millionaire_net_worth":
		nwUSD := EstimateNetWorthUSD(ws, comps, actorID)
		if nwUSD > 0 {
			cur = int(nwUSD / 100_000)
		}
	case "serve_civic_office":
		if pc.CivicOffice != nil && (pc.CivicOffice.PeakRung >= 1 || pc.CivicOffice.Rung >= 1 || pc.CivicOffice.ExecTermsServed >= 1) {
			cur = 1
		}
	}

	if cur < 0 {
		cur = 0
	}
	if cur >= target {
		return true, target, target
	}
	return false, cur, target
}

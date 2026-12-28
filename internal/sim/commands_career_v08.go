package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// CmdResignJob voluntarily ends the active actor's salaried employment without severance while preserving CareerHistory.
const CmdResignJob = "resign_job"

// CmdToggleSideHustle toggles or stops a youth or adult side hustle cleanly.
const CmdToggleSideHustle = "toggle_side_hustle"

// actorActiveCredTags returns all active credential tags for actor in workISO3,
// filtering out jurisdiction-scoped licenses issued in a different country.
func (e *Engine) actorActiveCredTags(state *kernel.WorldState, actor *kernel.Entity, workISO3 string) []string {
	return modern.ActiveCredTags(state, e.Components, e.Bundle, actor, workISO3)
}

// findOwnedItemByDef returns the first alive owned item entity matching defID.
func (e *Engine) findOwnedItemByDef(state *kernel.WorldState, actorID kernel.EntityID, defID string) (*kernel.Entity, modern.ItemComponent, bool) {
	for _, edge := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := state.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](ent, e.Components, modern.CompItem)
		if ok && ic.DefID == defID {
			return ent, ic, true
		}
	}
	return nil, modern.ItemComponent{}, false
}

// actorOwnsBusiness reports whether actor owns at least one alive business entity.
func (e *Engine) actorOwnsBusiness(state *kernel.WorldState, actorID kernel.EntityID) bool {
	for _, edge := range state.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := state.Entities.Get(edge.To)
		if ent != nil && ent.Alive && (ent.Kind == kernel.KindBusiness || ent.Kind == kernel.KindFirm) {
			return true
		}
	}
	return false
}

type itemEligibilityResult struct {
	Eligible        bool
	AlreadyOwned    bool
	NeedsRecert     bool
	MinAge          int
	MaxAge          int
	CooldownMonths  int
	ReasonEN        string
	ReasonRU        string
	RawErr          string
	RecertFeeMult   float64
	RecertOddsDelta float64
	RecertLabelKey  string
}

// evaluateItemEligibility checks ownership, jurisdiction recertification, retake cooldown,
// and all v0.8.0 ItemDef credential eligibility rules cleanly (read-only, zero RNG).
func (e *Engine) evaluateItemEligibility(
	state *kernel.WorldState,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	cc modern.CountryComponent,
	def kernel.ItemDef,
) itemEligibilityResult {
	res := itemEligibilityResult{Eligible: true}

	// 0. Feature-gate and healthcare-regime availability checks.
	if def.FeatureGate != "" {
		res.Eligible = false
		res.ReasonEN = fmt.Sprintf("Unlocks in %s", def.FeatureGate)
		res.ReasonRU = fmt.Sprintf("Откроется в %s", def.FeatureGate)
		res.RawErr = fmt.Sprintf("feature %q gated until %s", def.ID, def.FeatureGate)
		return res
	}
	if def.ID == "basic_health_plan" && modern.CountryHealthcareRegime(cc.ISO3, int64(cc.GDPPerCapitaUSD)) == modern.HealthcareRegimeUniversal {
		res.Eligible = false
		res.ReasonEN = "Covered by universal healthcare"
		res.ReasonRU = "Покрывается всеобщей медициной"
		res.RawErr = fmt.Sprintf("basic_health_plan not offered in universal healthcare regime %q", cc.ISO3)
		return res
	}
	if def.ID == "motor_yacht" || def.ID == "superyacht" {
		var cityDefID, cityNameEN string
		var tsunamiRisk bool
		if cityEnt := state.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			cityDefID = cityEnt.DefID
			cityNameEN = e.RenderTextRef("en", cityEnt.NameRef)
			if ci, hasCI, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); hasCI {
				tsunamiRisk = ci.CoastalTsunamiRisk
			}
		}
		if !modern.IsCoastalCity(cityDefID, cityNameEN, cc.ISO3, tsunamiRisk) {
			res.Eligible = false
			res.ReasonEN = e.RenderTextRef("en", kernel.NewTextRef("modern.v2230.prereq.coastal_city", nil))
			res.ReasonRU = e.RenderTextRef("ru", kernel.NewTextRef("modern.v2230.prereq.coastal_city", nil))
			res.RawErr = "requires_coastal_city"
			return res
		}
	}

	// 1. Retake cooldown check for stochastic exams.
	if pc.LicenseRetakeCooldown != nil {
		if until, ok := pc.LicenseRetakeCooldown[def.ID]; ok && state.Clock.Tick < until {
			left := int(until - state.Clock.Tick)
			res.Eligible = false
			res.CooldownMonths = left
			res.ReasonEN = fmt.Sprintf("Retake in %dm", left)
			res.ReasonRU = fmt.Sprintf("Пересдача через %d мес.", left)
			res.RawErr = fmt.Sprintf("exam retake cooldown active (%d months left)", left)
			return res
		}
	}

	// 1b. Credential revocation / temporary suspension check (v1.1.0).
	for _, gTag := range def.GrantedTags {
		if pc.RevokedCredTags != nil && pc.RevokedCredTags[gTag] {
			res.Eligible = false
			res.ReasonEN = "Permanently revoked by board"
			res.ReasonRU = "Лицензия бессрочно аннулирована"
			res.RawErr = fmt.Sprintf("credential tag %q permanently revoked", gTag)
			return res
		}
		if pc.SuspendedCredUntil != nil && pc.SuspendedCredUntil[gTag] > state.Clock.Tick {
			left := int(pc.SuspendedCredUntil[gTag] - state.Clock.Tick)
			res.Eligible = false
			res.CooldownMonths = left
			res.ReasonEN = fmt.Sprintf("Suspended (%dm left)", left)
			res.ReasonRU = fmt.Sprintf("Приостановлена (%d мес.)", left)
			res.RawErr = fmt.Sprintf("credential tag %q suspended for %d more months", gTag, left)
			return res
		}
	}

	// 2. Duplicate ownership vs cross-border license recertification vs slot exclusivity.
	surface := def.EffectiveSurface()
	if _, ownedIC, hasOwned := e.findOwnedItemByDef(state, actor.ID, def.ID); hasOwned {
		if surface == kernel.SurfaceSubscription {
			if ownedIC.IsActivePaid() {
				res.Eligible = false
				res.AlreadyOwned = true
				res.ReasonEN = "Active"
				res.ReasonRU = "Активна"
				res.RawErr = fmt.Sprintf("already subscribed to %q", def.ID)
				return res
			}
			// Cancelled or lapsed subscription can be re-activated below.
		} else {
			if def.JurisdictionScoped && ownedIC.JurisdictionISO3 != "" && cc.ISO3 != "" {
				rec := modern.EvaluateLicenseReciprocity(ownedIC.JurisdictionISO3, cc.ISO3, def.ID)
				if !rec.AutomaticRecognition {
					res.NeedsRecert = true
					res.RecertFeeMult = rec.FeeMult
					res.RecertOddsDelta = rec.OddsDelta
					res.RecertLabelKey = rec.LabelKey
					// v2.17.0 G3: Cross-system medical/legal relicensing requires host-language >= B2
					// and prevents duplicate applications while an adaptation bridge is in progress.
					for _, ad := range pc.LicenseAdaptations {
						if ad.ItemDefID == def.ID && strings.EqualFold(ad.TargetISO3, cc.ISO3) && ad.MonthsLeft > 0 {
							res.Eligible = false
							res.CooldownMonths = ad.MonthsLeft
							res.ReasonEN = fmt.Sprintf("Adaptation (%dm left)", ad.MonthsLeft)
							res.RawErr = "foreign_relicensing_adaptation_in_progress"
							return res
						}
					}
					reqB2, _ := modern.ForeignRelicensingAdaptationPolicy(ownedIC.JurisdictionISO3, cc.ISO3, def.ID)
					if reqB2 && !modern.HasHostLanguageB2(pc.LanguageFluencies, cc.ISO3) {
						res.Eligible = false
						res.ReasonEN = "Host Language B2+"
						res.RawErr = "modern.err.foreign_relicensing_b2"
					}
					return res
				}
			}
			res.Eligible = false
			res.AlreadyOwned = true
			if surface == kernel.SurfaceCredential {
				res.ReasonEN = "Already earned"
				res.ReasonRU = "Уже получено"
				res.RawErr = fmt.Sprintf("already own credential %q", def.ID)
			} else {
				res.ReasonEN = "Already owned"
				res.ReasonRU = "Уже в собственности"
				res.RawErr = fmt.Sprintf("already own item %q", def.ID)
			}
			return res
		}
	} else if def.Slot != "" && surface == kernel.SurfaceSubscription {
		for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			otherEnt := state.Entities.Get(edge.To)
			if otherEnt == nil || !otherEnt.Alive || otherEnt.Kind != kernel.KindItem {
				continue
			}
			otherIC, okO, _ := kernel.GetComponent[modern.ItemComponent](otherEnt, e.Components, modern.CompItem)
			if !okO || otherIC.DefID == def.ID || !otherIC.IsActivePaid() {
				continue
			}
			otherSlot := otherIC.Slot
			if otherSlot == "" && e.Bundle != nil {
				if oDef, hasO := e.Bundle.ItemDef(otherIC.DefID); hasO {
					otherSlot = oDef.Slot
				}
			}
			if otherSlot == def.Slot {
				res.Eligible = false
				res.AlreadyOwned = true
				res.ReasonEN = "Cancel active plan first"
				res.ReasonRU = "Сначала отмените текущий план"
				res.RawErr = fmt.Sprintf("slot %q already occupied by %q", def.Slot, otherIC.DefID)
				return res
			}
		}
	} else if surface == kernel.SurfaceStore {
		ownedDurables := 0
		for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			otherEnt := state.Entities.Get(edge.To)
			if otherEnt == nil || !otherEnt.Alive || otherEnt.Kind != kernel.KindItem {
				continue
			}
			otherIC, okO, _ := kernel.GetComponent[modern.ItemComponent](otherEnt, e.Components, modern.CompItem)
			if okO && otherIC.Surface == string(kernel.SurfaceStore) {
				ownedDurables++
			}
		}
		if ownedDurables >= modern.MaxOwnedStoreDurables {
			res.Eligible = false
			res.ReasonEN = fmt.Sprintf("Max %d items owned", modern.MaxOwnedStoreDurables)
			res.RawErr = fmt.Sprintf("owned store durables cap reached (%d/%d)", ownedDurables, modern.MaxOwnedStoreDurables)
			return res
		}
	}

	// 2b. Minimum and maximum age gates (with v2.13.0 country-varied driving & moped minimum ages).
	minAge := def.EffectiveMinAge()
	switch {
	case def.ID == "drivers_license":
		minAge = modern.MinCarLicenseAge(cc.ISO3)
	case def.ID == "commuter_scooter_moto":
		minAge = modern.MinMopedLicenseAge(cc.ISO3)
	case slices.Contains(def.RequiredCredTags, "drivers_license"):
		minAge = modern.MinCarLicenseAge(cc.ISO3)
	}
	if pc.AgeYears < minAge {
		res.Eligible = false
		res.MinAge = minAge
		res.ReasonEN = fmt.Sprintf("Age %d+ required", minAge)
		res.ReasonRU = fmt.Sprintf("Требуется возраст %d+", minAge)
		res.RawErr = fmt.Sprintf("age %d+ required for %q", minAge, def.ID)
		return res
	}
	if def.MaxAge > 0 && pc.AgeYears > def.MaxAge {
		res.Eligible = false
		res.MaxAge = def.MaxAge
		res.ReasonEN = fmt.Sprintf("Max age %d", def.MaxAge)
		res.ReasonRU = fmt.Sprintf("До %d лет", def.MaxAge)
		res.RawErr = fmt.Sprintf("max age %d exceeded for %q", def.MaxAge, def.ID)
		return res
	}

	// 2c. Tax & Legal Counsel high-capital/business/offshore threshold gate.
	if def.ID == "tax_legal_retainer" {
		nwUSD := modern.EstimateNetWorthUSD(state, e.Components, actor.ID)
		if nwUSD < 25_000_000 && !e.actorOwnsBusiness(state, actor.ID) && pc.OffshoreBalanceUSD <= 0 {
			res.Eligible = false
			res.ReasonEN = "Requires $250K NW, business, or offshore"
			res.ReasonRU = "Нужен капитал $250K+, бизнес или офшор"
			res.RawErr = "requires $250K net worth, an active business, or offshore account"
			return res
		}
	}

	// 3. Health & mobility medical gate.
	if def.RequiredMinHealth > 0 {
		hp := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:health", actor.BaseStats["core:stat:health"], 0, 100, true)
		if hp < def.RequiredMinHealth {
			res.Eligible = false
			res.ReasonEN = fmt.Sprintf("Health %.0f+ required", def.RequiredMinHealth)
			res.ReasonRU = fmt.Sprintf("Нужно здоровье %.0f+", def.RequiredMinHealth)
			res.RawErr = fmt.Sprintf("credential eligibility: requires health >= %.0f", def.RequiredMinHealth)
			return res
		}
	}
	hcAct, hasHCAct, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	var hcPtr *modern.HealthComponent
	if hasHCAct {
		hcPtr = &hcAct
	}
	if (def.BlocksMobilityImpaired || def.ID == "atpl_pilot_license") && modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr) {
		res.Eligible = false
		res.ReasonEN = "Mobility medical restriction"
		res.ReasonRU = "Мед. ограничение по подвижности"
		res.RawErr = "credential eligibility: mobility condition incompatible with requirement"
		return res
	}

	activeTags := e.actorActiveCredTags(state, actor, cc.ISO3)
	for _, reqTag := range def.RequiredCredTags {
		if !slices.Contains(activeTags, reqTag) {
			res.Eligible = false
			switch reqTag {
			case "drivers_license":
				res.ReasonEN = "Needs Driver's License"
				res.ReasonRU = "Нужны водительские права"
			case "atpl_pilot":
				res.ReasonEN = "Needs Pilot License (ATPL)"
				res.ReasonRU = "Нужна лицензия пилота (ATPL)"
			default:
				res.ReasonEN = "Needs required license"
				res.ReasonRU = "Требуется лицензия"
			}
			res.RawErr = fmt.Sprintf("requires license tag %q for %q", reqTag, def.ID)
			return res
		}
	}
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, cc.ISO3)

	// 4. Required degrees (AND condition). When combined purely with RequiredMajors (no sector/rung OR),
	//    require the degree tier and faculty to match together (e.g., Medicine MD, Law JD, PE Engineering).
	if len(def.RequiredDegrees) > 0 {
		pureDegreeMajor := len(def.RequiredMajors) > 0 && !def.RequireAllPathways && len(def.RequiredSectors) == 0 &&
			def.RequiredMinRung == 0 && def.RequiredBranch == "" && !def.AllowBusinessOwner && def.RequiredMinEdu == 0
		degOK := false
		for _, reqDeg := range def.RequiredDegrees {
			if pureDegreeMajor {
				if modern.SatisfiesAnyRequiredMajor(pc.EarnedDegrees, pc.Degrees, reqDeg, def.RequiredMajors, cc.ISO3, hasMeister) {
					degOK = true
					break
				}
			} else {
				if modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, reqDeg, "", cc.ISO3, hasMeister) {
					degOK = true
					break
				}
			}
		}
		if !degOK {
			res.Eligible = false
			degEN := e.RenderTextRef("en", kernel.NewTextRef("modern.degree."+def.RequiredDegrees[0], nil))
			degRU := e.RenderTextRef("ru", kernel.NewTextRef("modern.degree."+def.RequiredDegrees[0], nil))
			if pureDegreeMajor && len(def.RequiredMajors) > 0 && e.Bundle != nil {
				if fac, ok := e.Bundle.Faculties[def.RequiredMajors[0]]; ok {
					fEN := e.RenderTextRef("en", kernel.NewTextRef(fac.ShortKey, nil))
					fRU := e.RenderTextRef("ru", kernel.NewTextRef(fac.ShortKey, nil))
					res.ReasonEN = fmt.Sprintf("Needs %s (%s)", degEN, fEN)
					res.ReasonRU = fmt.Sprintf("Нужен диплом: %s (%s)", degRU, fRU)
					res.RawErr = fmt.Sprintf("credential eligibility: requires degree %q in %q", def.RequiredDegrees[0], def.RequiredMajors[0])
					return res
				}
			}
			res.ReasonEN = "Needs " + degEN
			res.ReasonRU = "Нужен диплом: " + degRU
			res.RawErr = fmt.Sprintf("credential eligibility: requires degree %q", def.RequiredDegrees[0])
			return res
		}
		if pureDegreeMajor {
			// v1.1.0 Country-aware regulated legal exam prerequisites (clerkship, age, clean record).
			if def.ID == "bar_exam_license" || def.ID == "judicial_exam_license" || def.ID == "notary_license" {
				carLaw, _, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
				effHistLaw := modern.EffectiveCareerHistory(pc.CareerHistory, carLaw, state.Clock.Tick)
				lawMonths := 0
				for _, th := range effHistLaw {
					if th.TrackID == "law" {
						lawMonths += th.TotalMonths
					}
				}
				if pc.LegalTraining != nil && pc.LegalTraining.CompletedMonths > lawMonths {
					lawMonths = pc.LegalTraining.CompletedMonths
				}
				switch def.ID {
				case "bar_exam_license":
					reqMo := modern.LegalClerkshipDurationMonthsForCountry(cc.ISO3)
					clerkDone := pc.LegalTraining != nil && pc.LegalTraining.Completed
					if reqMo > 0 && !clerkDone && lawMonths < reqMo {
						res.Eligible = false
						res.ReasonEN = fmt.Sprintf("Needs %dm legal clerkship/practice (%d/%dm)", reqMo, lawMonths, reqMo)
						res.ReasonRU = fmt.Sprintf("Нужна юр. стажировка %d мес. (%d/%d)", reqMo, lawMonths, reqMo)
						res.RawErr = fmt.Sprintf("bar exam in %s requires %dm legal clerkship or practice (%dm)", cc.ISO3, reqMo, lawMonths)
						return res
					}
				case "judicial_exam_license":
					if len(pc.CriminalRecord) > 0 {
						res.Eligible = false
						res.ReasonEN = "Requires clean criminal record"
						res.ReasonRU = "Требуется отсутствие судимости"
						res.RawErr = "judicial qualification requires clean criminal record"
						return res
					}
					minAge := modern.JudicialMinAgeForCountry(cc.ISO3)
					if pc.AgeYears < minAge {
						res.Eligible = false
						res.MinAge = minAge
						res.ReasonEN = fmt.Sprintf("Age %d+ required", minAge)
						res.ReasonRU = fmt.Sprintf("Требуется возраст %d+", minAge)
						res.RawErr = fmt.Sprintf("judicial qualification in %s requires age %d+", cc.ISO3, minAge)
						return res
					}
					reqExp := modern.JudicialMinExperienceMonthsForCountry(cc.ISO3)
					clerkDone := pc.LegalTraining != nil && pc.LegalTraining.Completed &&
						modern.LegalQualificationProfileForCountry(cc.ISO3) == modern.LegalProfileCivilLawReferendariat
					if !clerkDone && lawMonths < reqExp {
						res.Eligible = false
						res.ReasonEN = fmt.Sprintf("Needs %dm legal experience (%d/%dm)", reqExp, lawMonths, reqExp)
						res.ReasonRU = fmt.Sprintf("Нужен юр. стаж %d мес. (%d/%d)", reqExp, lawMonths, reqExp)
						res.RawErr = fmt.Sprintf("judicial qualification in %s requires %dm legal experience (%dm)", cc.ISO3, reqExp, lawMonths)
						return res
					}
				case "notary_license":
					if len(pc.CriminalRecord) > 0 {
						res.Eligible = false
						res.ReasonEN = "Requires clean criminal record"
						res.ReasonRU = "Требуется отсутствие судимости"
						res.RawErr = "notary license requires clean criminal record"
						return res
					}
					if lawMonths < 12 && !slices.Contains(activeTags, "bar_admitted") {
						res.Eligible = false
						res.ReasonEN = fmt.Sprintf("Needs 12m legal practice (%d/12m)", lawMonths)
						res.ReasonRU = fmt.Sprintf("Нужен юр. стаж 12 мес. (%d/12)", lawMonths)
						res.RawErr = "notary license requires 12m legal practice or bar admission"
						return res
					}
				}
			}
			return res
		}
	}

	// 5. Pathway OR gates (Major OR Sector OR Rung OR Branch OR BusinessOwner OR MinEdu).
	hasPathways := len(def.RequiredMajors) > 0 || len(def.RequiredSectors) > 0 ||
		def.RequiredMinRung > 0 || def.RequiredBranch != "" || def.AllowBusinessOwner || def.RequiredMinEdu > 0
	if !hasPathways {
		return res
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, car, state.Clock.Tick)
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)

	majorOK := false
	if len(def.RequiredMajors) > 0 {
		for _, d := range modern.EffectiveEarnedDegrees(pc.EarnedDegrees, pc.Degrees) {
			if slices.Contains(def.RequiredMajors, d.MajorID) {
				majorOK = true
				break
			}
		}
	}
	sectorOK := false
	if len(def.RequiredSectors) > 0 {
		if employed && slices.Contains(def.RequiredSectors, car.SectorID) {
			sectorOK = true
		} else {
			for _, h := range effHist {
				if slices.Contains(def.RequiredSectors, h.SectorID) {
					sectorOK = true
					break
				}
			}
		}
	}
	anyMaxRung := 0
	mgmtMaxRung := 0
	if employed {
		anyMaxRung = car.Rung
		if car.Branch == modern.BranchManagement {
			mgmtMaxRung = car.Rung
		}
	}
	for _, h := range effHist {
		if h.PeakRung > anyMaxRung {
			anyMaxRung = h.PeakRung
		}
		if h.PeakBranch == modern.BranchManagement && h.PeakRung > mgmtMaxRung {
			mgmtMaxRung = h.PeakRung
		}
	}
	rungOK := def.RequiredMinRung > 0 && anyMaxRung >= def.RequiredMinRung
	branchOK := false
	if def.RequiredBranch != "" {
		if employed && car.Branch == def.RequiredBranch {
			branchOK = true
		} else {
			for _, h := range effHist {
				if h.PeakBranch == def.RequiredBranch {
					branchOK = true
					break
				}
			}
		}
	}
	maxBizHC := 0
	ownsBiz := false
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		bEnt := state.Entities.Get(edge.To)
		if bEnt == nil || !bEnt.Alive || (bEnt.Kind != kernel.KindBusiness && bEnt.Kind != kernel.KindFirm) {
			continue
		}
		ownsBiz = true
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); hasF {
			hc := fc.Headcount
			if hc <= 0 {
				hc = 1
			}
			if hc > maxBizHC {
				maxBizHC = hc
			}
		}
	}
	bizOK := def.AllowBusinessOwner && ownsBiz && (def.MinBusinessHeadcount == 0 || maxBizHC >= def.MinBusinessHeadcount)
	eduOK := def.RequiredMinEdu > 0 && edu >= def.RequiredMinEdu

	var pathwayOK bool
	switch {
	case def.ID == "exec_coaching":
		// Executive coaching unlocks for Management Rung 3+, any track Rung 4+, or founders with Headcount >= 3.
		pathwayOK = mgmtMaxRung >= 3 || anyMaxRung >= 4 || bizOK
	case def.RequireAllPathways:
		pathwayOK = true
		if len(def.RequiredMajors) > 0 && !majorOK {
			pathwayOK = false
		}
		if len(def.RequiredSectors) > 0 && !sectorOK {
			pathwayOK = false
		}
		if def.RequiredMinRung > 0 && !rungOK {
			pathwayOK = false
		}
		if def.RequiredBranch != "" && !branchOK {
			pathwayOK = false
		}
		if def.AllowBusinessOwner && !bizOK {
			pathwayOK = false
		}
		if def.RequiredMinEdu > 0 && !eduOK {
			pathwayOK = false
		}
	default:
		pathwayOK = majorOK || sectorOK || rungOK || branchOK || bizOK || eduOK
	}

	if !pathwayOK {
		res.Eligible = false
		switch def.ID {
		case "cyber_cert":
			res.ReasonEN = "Needs CS/EE major or Tech/Defense work"
			res.ReasonRU = "Нужен ИТ/ЭЭ факультет или опыт в Тех/Обороне"
		case "exec_coaching":
			res.ReasonEN = "Needs Rung 4+, Mgmt R3+, or Biz (3+ staff)"
			res.ReasonRU = "Нужен ранг 4+, упр. 3+ или бизнес (3+ сотр.)"
		case "cfa_charter":
			res.ReasonEN = "Needs Finance/Sci major or Finance job"
			res.ReasonRU = "Нужен факультет финансов/наук или работа в финансах"
		case "cpa_charter":
			res.ReasonEN = "Needs Finance/Law major or Finance/RE job"
			res.ReasonRU = "Нужен факультет финансов/права или опыт"
		case "pmp_cert":
			res.ReasonEN = "Needs BA+ & Rung 2+ or Eng/Mgmt major"
			res.ReasonRU = "Нужен бакалавр и опыт от Rung 2 / инж."
		case "trade_master_cert":
			res.ReasonEN = "Needs Trades/Eng major or Energy/RE job"
			res.ReasonRU = "Нужен тех./инж. факультет или опыт"
		case "clinical_specialty_cert":
			res.ReasonEN = "Needs Medical License & Rung 3+ Medicine"
			res.ReasonRU = "Нужна врачебная лицензия и ранг 3+"
		default:
			res.ReasonEN = "Prerequisites not met"
			res.ReasonRU = "Не выполнены требования"
		}
		res.RawErr = fmt.Sprintf("credential eligibility: prerequisites not met for %q", def.ID)
	}
	return res
}

// computeLogOddsAdapter evaluates probability factors in pure log-odds space (modern.ComputeLogOdds)
// converting linear first-order deltas around p=0.50 via beta = 4*delta so probability bounds are respected smoothly.
func computeLogOddsAdapter(baseRate float64, factors []statsdb.OddsFactor, minP, maxP float64) statsdb.OddsResult {
	lf := make([]modern.LogOddsFactor, 0, len(factors))
	for _, f := range factors {
		if math.IsNaN(f.Delta) || math.IsInf(f.Delta, 0) {
			continue
		}
		lf = append(lf, modern.LogOddsFactor{LabelKey: f.LabelKey, LogOddsDelta: f.Delta * 4.0})
	}
	res := modern.ComputeLogOdds(baseRate, lf, minP, maxP)
	outFacs := make([]statsdb.OddsFactor, len(res.Factors))
	for i, c := range res.Factors {
		outFacs[i] = statsdb.OddsFactor{LabelKey: c.LabelKey, Delta: c.Delta}
	}
	return statsdb.OddsResult{
		BaseRate:  res.BaseRate,
		Factors:   outFacs,
		FinalOdds: res.FinalOdds,
	}
}

func (e *Engine) computeCredentialExamOddsWithRecert(state *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent, def kernel.ItemDef, elig itemEligibilityResult) statsdb.OddsResult {
	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	n := pc.Innate.Normalized()
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-55)*0.006, -0.18, 0.20)},
		{LabelKey: "modern.odds.aptitude", Delta: clampFloat(float64(n.Intellect-10)*0.012, -0.10, 0.12)},
	}
	if luck := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); luck != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luck})
	}
	if pc.ChronicBurnout {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.12})
	}
	if earned := modern.EarnedTraitOddsBias(pc.EarnedTraits, "education"); earned != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earned})
	}
	if elig.NeedsRecert && elig.RecertOddsDelta != 0 && elig.RecertLabelKey != "" {
		factors = append(factors, statsdb.OddsFactor{LabelKey: elig.RecertLabelKey, Delta: elig.RecertOddsDelta})
	}
	if def.ID == "atpl_pilot_license" && modern.HasMilitaryAviatorATPLCredit(pc.Military) {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.experience", Delta: 0.30})
	}
	return computeLogOddsAdapter(def.ExamBaseOdds, factors, 0.05, 0.95)
}

func (e *Engine) findBestHiringFirm(state *kernel.WorldState, targetCityID kernel.EntityID, sectorID string) (firmID kernel.EntityID, sponsorTier int, isMNC bool) {
	if state == nil || targetCityID == 0 {
		return 0, 0, false
	}
	bestDistress := 1 << 30
	for _, fid := range state.Entities.ByKind(kernel.KindFirm) {
		fEnt := state.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm)
		if hasF && fc.CityID == targetCityID && fc.SectorID == sectorID {
			if firmID == 0 || fc.DistressStreak < bestDistress || (fc.DistressStreak == bestDistress && fc.VisaSponsorshipTier > sponsorTier) {
				firmID = fid
				sponsorTier = fc.VisaSponsorshipTier
				isMNC = fc.MNCGroupID != ""
				bestDistress = fc.DistressStreak
				if bestDistress == 0 && sponsorTier >= 1 {
					break
				}
			}
		}
	}
	return firmID, sponsorTier, isMNC
}

func (e *Engine) computeInterviewOdds(in modern.InterviewOddsInput) statsdb.OddsResult {
	return e.computeInterviewOddsForTarget(in, 0, 0)
}

func (e *Engine) computeInterviewOddsForTarget(in modern.InterviewOddsInput, targetCityID, firmID kernel.EntityID) statsdb.OddsResult {
	res := modern.ComputeInterviewOdds(in)
	factors := make([]statsdb.OddsFactor, 0, len(res.Factors)+8)
	for _, f := range res.Factors {
		factors = append(factors, statsdb.OddsFactor{LabelKey: f.LabelKey, Delta: f.Delta})
	}
	finalOdds := res.FinalOdds
	if e != nil && e.State != nil {
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
				cityID := targetCityID
				if cityID == 0 {
					cityID = pc.ResidenceCityID
				}
				if cityEnt := e.State.Entities.Get(cityID); cityEnt != nil {
					if tCity, okC, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity); okC {
						if ctyEnt := e.State.Entities.Get(tCity.CountryID); ctyEnt != nil {
							if tCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctyEnt, e.Components, modern.CompCountry); okCC {
								firmIsMNC := false
								if firmID != 0 {
									if fEnt := e.State.Entities.Get(firmID); fEnt != nil && fEnt.Alive {
										if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm); okF {
											firmIsMNC = fc.MNCGroupID != ""
										}
									}
								} else {
									_, _, firmIsMNC = e.findBestHiringFirm(e.State, cityID, in.Career.SectorID)
								}
								biasIn := modern.BuildBiasContext(e.State, e.Components, actor, pc, tCity, tCC, in.Career.SectorID, in.Career.Rung, firmIsMNC, e.contentFilter, e.leaveOutFrightening)
								biasOut := modern.EvaluateStructuralBias(biasIn)
								if math.Abs(biasOut.HiringLogOdds) > 1e-4 {
									finalOdds = modern.ComputeLogOddsProb(finalOdds, []modern.LogOddsFactor{{LogOddsDelta: biasOut.HiringLogOdds}}, 0.05, 0.95)
								}
								for _, bf := range biasOut.Factors {
									factors = append(factors, statsdb.OddsFactor{LabelKey: bf.Key, Delta: bf.Delta})
								}
								if in.Career.TrackID == "policy" {
									if aaBonus := modern.AffirmativeActionQuotaLogBonus(tCC.ISO3, pc.SocialStratum, "civil_service"); aaBonus > 0 {
										finalOdds = modern.ComputeLogOddsProb(finalOdds, []modern.LogOddsFactor{{LogOddsDelta: aaBonus}}, 0.05, 0.95)
										factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.affirmative_action_quota", Delta: aaBonus})
									}
								}
								if biasOut.DocumentaryFramingNote != "" {
									factors = append(factors, statsdb.OddsFactor{LabelKey: biasOut.DocumentaryFramingNote, Delta: 0})
								}
							}
						}
					}
				}
			}
		}
	}
	return statsdb.OddsResult{
		BaseRate:  res.BaseRate,
		Factors:   factors,
		FinalOdds: finalOdds,
	}
}

func (e *Engine) refreshJobBoard(ws *kernel.WorldState, actor *kernel.Entity, pc *modern.PersonComponent, activeCar modern.CareerComponent, rngTag string) {
	if e.Bundle == nil || actor == nil || pc == nil {
		return
	}
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	rep := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	workISO3 := e.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID)
	activeTags := e.actorActiveCredTags(ws, actor, workISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
	hobPtr := e.actorHobbies(ws, actor)
	hcAct, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	var hcPtr *modern.HealthComponent
	if hasHC {
		hcPtr = &hcAct
	}
	effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, ws.Clock.Tick)
	// PT-41: Include monotonic event seq + active search months so restarting job search on the same tick produces fresh openings.
	searchSeq := ws.NextEventSeq()
	searchRNG := kernel.SplitRNG(ws.Seed, fmt.Sprintf("%s:%d:%d", rngTag, pc.JobSearchMonthsActive, searchSeq), actor.ID, ws.Clock.Tick)
	pc.JobBoardDefIDs = modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
		Careers:           e.Bundle.CareerList(),
		Faculties:         e.Bundle.FacultyList(),
		Edu:               edu,
		Earned:            pc.EarnedDegrees,
		Legacy:            pc.Degrees,
		ActiveCredTags:    activeTags,
		Congenital:        pc.CongenitalTraits,
		WorkISO3:          workISO3,
		HasMeister:        hasMeister,
		History:           pc.CareerHistory,
		ActiveCareer:      activeCar,
		CurrentTick:       ws.Clock.Tick,
		TargetTrack:       pc.JobSearchTargetTrack,
		TargetBranch:      pc.JobSearchTargetBranch,
		PublicationsCount: pc.PublicationsCount,
		Hobbies:           hobPtr,
		AgeYears:          pc.AgeYears,
		Reputation:        rep,
		Charisma:          pc.Innate.Normalized().Charisma,
		MobilityImpaired:  modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr),
		CoachMonths:       modern.CoachingMonthsFromHistory(effHist),
		PrevBoardIDs:      pc.JobBoardDefIDs,
		RNG:               searchRNG,
	})
}

func (e *Engine) hireActorIntoCareer(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	cdef modern.CareerDef,
	firmID, targetCityID, targetCountryID kernel.EntityID,
	ccy kernel.ResourceID,
	remoteTier string,
	salary kernel.Amount,
) {
	ws := ctx.State
	// Snapshot prior employment into CareerHistory before overwriting CompCareer.
	oldCar, hasOld, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	hadPrior := len(pc.CareerHistory) > 0 || (hasOld && oldCar.EmployerID != 0)
	if hasOld && oldCar.EmployerID != 0 {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, oldCar, ws.Clock.Tick, 0)
		if oldCar.EmployerID != firmID {
			if prevEnt := ws.Entities.Get(oldCar.EmployerID); prevEnt != nil && prevEnt.Alive {
				if prevFC, hasPrev, _ := kernel.GetComponent[modern.FirmComponent](prevEnt, e.Components, modern.CompFirm); hasPrev && prevFC.Headcount > 1 {
					prevFC.Headcount--
					_ = kernel.SetComponent(prevEnt, e.Components, modern.CompFirm, prevFC)
				}
			}
			forfeitActiveRSUs(ws, actor.ID, oldCar.EmployerID)
			for _, be := range ws.Graph.Outgoing(actor.ID, kernel.RelBoss) {
				if be.Meta != nil && kernel.EntityID(be.Meta[modern.MetaEmployerID]) == oldCar.EmployerID {
					if br := ws.Graph.Get(be.ID); br != nil {
						modern.SetRelationTag(br, "former_boss")
					}
				}
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
		ws.Graph.Remove(edge.ID)
	}
	if firmID != 0 {
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
		if !hasOld || oldCar.EmployerID != firmID {
			if newEmpEnt := ws.Entities.Get(firmID); newEmpEnt != nil && newEmpEnt.Alive {
				if newFC, hasNew, _ := kernel.GetComponent[modern.FirmComponent](newEmpEnt, e.Components, modern.CompFirm); hasNew {
					newFC.Headcount++
					_ = kernel.SetComponent(newEmpEnt, e.Components, modern.CompFirm, newFC)
				}
			}
		}
	}
	bwCost := cdef.BandwidthCost
	if (remoteTier == modern.RemoteOnsite || remoteTier == modern.RemoteDomestic) && targetCountryID != 0 {
		citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
		tgtISO := resolveCountryISO3(ws, e.Components, targetCountryID)
		if okR, _, bwMult, _ := modern.CheckVisaJobRestrictions(*pc, citISO, tgtISO, cdef.SectorID, cdef.TrackID, cdef.Rung, firmID, ws.Clock.Tick); okR && bwMult > 0 && bwMult < 1.0 {
			scaledBW := int(math.Round(float64(bwCost) * bwMult))
			if scaledBW < 12 {
				scaledBW = 12
			}
			bwCost = scaledBW
		}
	}
	colaCPI := 1.0
	if empCtry := ws.Entities.Get(targetCountryID); empCtry != nil {
		if ecc, okEC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, e.Components, modern.CompCountry); okEC && ecc.CPIIndex > 0 {
			colaCPI = ecc.CPIIndex
		}
	}
	newCar := modern.CareerComponent{
		EmployerID:        firmID,
		EmployerCityID:    targetCityID,
		EmployerCountryID: targetCountryID,
		CareerDefID:       cdef.ID,
		SectorID:          cdef.SectorID,
		TrackID:           cdef.TrackID,
		Branch:            cdef.Branch,
		GradeKey:          cdef.GradeKey,
		Rung:              cdef.Rung,
		RemoteTier:        remoteTier,
		Currency:          ccy,
		MonthlySalary:     salary,
		BaseMonthlySalary: salary,
		BandwidthCost:     bwCost,
		TenureMonths:      0,
		Performance:       55,
		LastCOLACPIIndex:  colaCPI,
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, newCar)
	pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, newCar, ws.Clock.Tick, 0)
	// v1.1.0 Initialize residency/clerkship progress, enforce judicial Separation of Powers, and BigLaw partner buy-in.
	if modern.IsResidencyRole(cdef.ID) {
		workISO := resolveCountryISO3(ws, e.Components, targetCountryID)
		if workISO == "" {
			workISO = resolveCountryISO3(ws, e.Components, pc.ResidenceCountryID)
		}
		resTrack := "general"
		if cdef.ID == "surgical_resident" {
			resTrack = "surgery"
		}
		reqMo := modern.ResidencyDurationMonthsForCountry(workISO, resTrack)
		if pc.ClinicalTraining == nil {
			pc.ClinicalTraining = &modern.ClinicalTrainingProgress{
				Track:          resTrack,
				CountryISO3:    workISO,
				RequiredMonths: reqMo,
				StartedTick:    ws.Clock.Tick,
			}
		} else if resTrack == "surgery" && pc.ClinicalTraining.Track != "surgery" {
			pc.ClinicalTraining.Track = "surgery"
			pc.ClinicalTraining.RequiredMonths = reqMo
			pc.ClinicalTraining.Completed = pc.ClinicalTraining.SurgicalCompleted
		}
	}
	if modern.IsLegalClerkshipRole(cdef.ID) {
		workISO := resolveCountryISO3(ws, e.Components, targetCountryID)
		if workISO == "" {
			workISO = resolveCountryISO3(ws, e.Components, pc.ResidenceCountryID)
		}
		reqMo := modern.LegalClerkshipDurationMonthsForCountry(workISO)
		if reqMo <= 0 {
			reqMo = 12
		}
		if pc.LegalTraining == nil {
			pc.LegalTraining = &modern.LegalTrainingProgress{
				Profile:        modern.LegalQualificationProfileForCountry(workISO),
				CountryISO3:    workISO,
				RequiredMonths: reqMo,
				StartedTick:    ws.Clock.Tick,
			}
		}
	}
	if modern.IsJudicialRole(cdef.ID) {
		pc.ActiveSideHustle = ""
		pc.SideHustleMonths = 0
	}
	if cdef.ID == "managing_law_partner" && firmID != 0 && salary > 0 {
		buyIn := salary * 3
		bal := ws.Ledger.Balance(actor.ID, ccy)
		if buyIn > bal {
			buyIn = bal
		}
		if buyIn > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, firmID, ccy, buyIn, "law:equity_partner_buyin", false); err == nil {
				ctx.RecordChronicle("career", kernel.NewTextRef("modern.chronicle.equity_partner_buyin", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(buyIn, ccy),
				}), nil)
			}
		}
	}
	e.grantEmployerRSU(ws, actor.ID, firmID, targetCountryID, cdef, salary)
	if firmID != 0 && modern.CountNonFamilyLivingContacts(ws, actor.ID) < modern.MaxNonFamilyLivingContacts {
		hasNewBoss := false
		for _, be := range ws.Graph.Outgoing(actor.ID, kernel.RelBoss) {
			if be.Meta != nil && kernel.EntityID(be.Meta[modern.MetaEmployerID]) == firmID {
				if bEnt := ws.Entities.Get(be.OtherEnd(actor.ID)); bEnt != nil && bEnt.Alive {
					hasNewBoss = true
					break
				}
			}
		}
		if !hasNewBoss {
			bossISO := "USA"
			if tcEnt := ws.Entities.Get(targetCountryID); tcEnt != nil {
				if tcc, okTCC, _ := kernel.GetComponent[modern.CountryComponent](tcEnt, e.Components, modern.CompCountry); okTCC && tcc.ISO3 != "" {
					bossISO = tcc.ISO3
				}
			}
			rngB := kernel.SplitRNG(ws.Seed, "hire_boss", actor.ID, ws.Clock.Tick)
			identB := statsdb.GenerateIdentity(rngB, bossISO)
			bossAge := 34 + rngB.IntN(20)
			bossEnt := ws.Entities.Add(kernel.Entity{
				Kind: kernel.KindPerson,
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(identB.FullNameEN),
					"ru": kernel.StrParam(identB.FullNameRU),
				}),
				BaseStats: map[kernel.StatID]float64{"core:stat:health": 86, "core:stat:stress": 20, "core:stat:education": 72},
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(bossEnt, e.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN: identB.FullNameEN, FullNameRU: identB.FullNameRU,
				NationalityEN: identB.NationalityEN, NationalityRU: identB.NationalityRU,
				AgeYears: bossAge, BirthTick: ws.Clock.Tick - kernel.Tick(bossAge*12),
				ResidenceCountryID: targetCountryID, ResidenceCityID: targetCityID,
				LifestyleTier: modern.LifestyleModest,
			})
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: bossEnt.ID, Kind: kernel.RelBoss,
				Strength: 55, Tags: []string{"sector:" + cdef.SectorID},
				Meta: map[string]float64{
					modern.MetaInfluence:  0.58,
					modern.MetaEmployerID: float64(firmID),
					modern.MetaNpcRung:    float64(min(7, max(2, cdef.Rung+1))),
				},
				CreatedAt: ws.Clock.Tick,
			})
		}
	}
	// Clear layoff traumas and trigger positive re-employment shock if returning after unemployment/layoff.
	if len(pc.ActiveTraumas) > 0 {
		kept := make([]modern.StressTrauma, 0, len(pc.ActiveTraumas))
		for _, tr := range pc.ActiveTraumas {
			if tr.Kind != "layoff" && tr.Kind != "bankruptcy_layoff" {
				kept = append(kept, tr)
			}
		}
		pc.ActiveTraumas = kept
	}
	if pc.UnemployedMonths > 0 || hadPrior {
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "re_employment",
				Shock:    modern.ReliefShockReEmployment(pc.UnemployedMonths, hadPrior),
			},
		})
	}
	pc.UnemployedMonths = 0
	// Anti-Double-Dip: signing any new employment contract immediately ends Garden Leave / Severance and UI benefits.
	pc.SeveranceMonthsLeft = 0
	pc.SeveranceMonthlyAmt = 0
	pc.SeverancePayerID = 0
	pc.SeveranceEmployerCountryID = 0
	pc.SeveranceCurrency = ""
	if pc.WelfareProgram == modern.WelfareProgramUnemployment {
		pc.WelfareProgram = ""
		pc.WelfareMonthsLeft = 0
		pc.WelfareMonthlyLocal = 0
		pc.WelfareCurrency = ""
		pc.WelfareCountryID = 0
	}
	pc.JobSearchActive = false
	pc.NotSeekingJob = false
	pc.JobSearchMonthsActive = 0
	pc.JobBoardDefIDs = nil
	pc.ActiveInterview = nil
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, *pc)
}

// --- Dynamic v0.8.0 Interactive Storylet Interrupt Resolvers ---

func (e *Engine) resolveJobInterviewScreen(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || pc.ActiveInterview == nil {
		return
	}
	iv := pc.ActiveInterview
	roleKey := "modern.career." + iv.CareerDefID
	if e.Bundle != nil {
		if cdef, has := e.Bundle.Careers[iv.CareerDefID]; has {
			roleKey = cdef.NameKey
		}
	}

	switch choiceID {
	case "prepare_thoroughly":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		iv.PrepBonus = 0.12
		iv.Stage = "panel_queued"
		iv.ScheduledTick = ws.Clock.Tick
	case "wing_it":
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
		iv.PrepBonus = 0.0
		iv.Stage = "panel_queued"
		iv.ScheduledTick = ws.Clock.Tick
	default: // decline_invite
		pc.ActiveInterview = nil
		pc.JobSearchCooldownTick = ws.Clock.Tick + 2
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.interview_declined", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
		}), nil)
	}
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

func (e *Engine) resolveJobInterviewPanel(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || pc.ActiveInterview == nil {
		return
	}
	iv := *pc.ActiveInterview
	cdef, hasDef := e.Bundle.Careers[iv.CareerDefID]
	if !hasDef {
		pc.ActiveInterview = nil
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		return
	}

	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	rep := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	unemp := 0.05
	if tCtryEnt := ws.Entities.Get(iv.TargetCountryID); tCtryEnt != nil {
		unemp = tCtryEnt.BaseStats["modern:stat:unemployment"]
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	workISO3 := e.countryISO3For(ws, iv.TargetCountryID, pc.ResidenceCountryID)
	activeTags := e.actorActiveCredTags(ws, actor, workISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
	mm := modern.EvaluateCareerMajorMatchWithFaculties(cdef, pc.EarnedDegrees, pc.Degrees, workISO3, hasMeister, e.Bundle.FacultyList())
	expMatch := modern.EvaluateCareerExperienceMatch(cdef, pc.CareerHistory, activeCar, pc.EarnedDegrees, pc.Degrees, activeTags, workISO3, hasMeister, ws.Clock.Tick)
	n := pc.Innate.Normalized()

	pitchDelta := 0.0
	var stressDelta float64
	switch choiceID {
	case "deep_dive_pitch":
		stressDelta = 5.0
		if cdef.Branch == modern.BranchIC || n.Intellect >= 13 {
			pitchDelta = 0.08
		} else if cdef.Branch == modern.BranchManagement {
			pitchDelta = -0.04
		}
	case "leadership_pitch":
		stressDelta = 4.0
		if cdef.Branch == modern.BranchManagement || n.Charisma >= 13 {
			pitchDelta = 0.08
		} else if cdef.Branch == modern.BranchIC {
			pitchDelta = -0.04
		}
	default: // steady_textbook
		stressDelta = 2.0
		pitchDelta = -0.03
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+stressDelta, 0, 100)

	agg := e.itemAggregateEffects(ws, actor.ID)
	extraCred := agg.NetworkingBonus
	if iv.RemoteTier != modern.RemoteOnsite {
		extraCred += agg.RemoteInterviewAdd
	}
	if iv.ReferralLogDelta > 0 {
		extraCred += clampFloat(iv.ReferralLogDelta*0.12, 0.02, 0.08)
	}
	hobAct := e.actorHobbies(ws, actor)
	extraCred += modern.HobbyCareerExtraCredBonus(hobAct, cdef)
	if cdef.ID == "commissioned_officer" && actor.Tags[modern.TagVeteranService] && expMatch.ExperienceOnlyDelta < 0.04 {
		extraCred += 0.04
	}
	ivTrack := cdef.TrackID
	if ivTrack == "" {
		ivTrack = cdef.SectorID
	}
	prisonEdu := actor.Tags["prison_ged"] || (pc.PrisonState != nil && pc.PrisonState.PrisonEduCompleted)
	_, crimDelta := modern.EvaluateCriminalCareerImpactForTrack(pc.CriminalRecord, cdef.SectorID, cdef.TrackID, cdef.Rung, prisonEdu)
	langDelta := modern.ForeignJobLanguageLogDelta(pc.LanguageFluencies, workISO3, cdef.SectorID)
	unionBonus := modern.UnionInterviewBonus(pc.UnionActive, pc.UnionSectorID, cdef.SectorID)
	odds := e.computeInterviewOddsForTarget(modern.InterviewOddsInput{
		Edu:                edu,
		Rep:                rep,
		Unemp:              unemp,
		Career:             cdef,
		RemoteTier:         iv.RemoteTier,
		ChronicBurnout:     pc.ChronicBurnout,
		Innate:             pc.Innate,
		CongenitalTraits:   pc.CongenitalTraits,
		EarnedTraits:       pc.EarnedTraits,
		MajorMatch:         mm,
		ExpMatch:           expMatch,
		CredBonus:          e.careerCredentialBonus(cdef, activeTags) + extraCred,
		PublicationsCount:  pc.PublicationsCount,
		UniTierHiringDelta: modern.UniTierHiringDeltaForWorkISO(pc.EarnedDegrees, cdef.Rung, workISO3),
		VeteranHiringBonus: modern.VeteranInterviewBonus(actor.Tags, workISO3, ivTrack),
		PrepBonus:          iv.PrepBonus,
		PitchDelta:         pitchDelta,
		CriminalLogDelta:   crimDelta,
		LanguageLogDelta:   langDelta,
		UnionBonus:         unionBonus,
		UnemployedMonths:   pc.UnemployedMonths,
		AgeYears:           pc.AgeYears,
	}, iv.TargetCityID, iv.FirmID)

	if ws.RNG.Float64() >= odds.FinalOdds {
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+1, 0, 100)
		pc.ActiveInterview = nil
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.interview_failed", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
		}), nil)
		return
	}

	// Pass -> immediately enqueue Stage 3 Formal Offer on the same tick boundary!
	if iv.OfferBumpPct > 0 {
		if bumped, bErr := kernel.MulDiv(iv.EstSalary, 100+int64(iv.OfferBumpPct), 100); bErr == nil && bumped > iv.EstSalary {
			iv.EstSalary = bumped
		}
	}
	iv.Stage = "offer"
	pc.ActiveInterview = &iv
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.interview_passed", map[string]kernel.ParamValue{
		"Role": kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
	}), nil)

	gradeKey := cdef.GradeKey
	if gradeKey == "" {
		gradeKey = "middle"
	}
	params := map[string]kernel.ParamValue{
		"Role":   kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
		"Badge":  kernel.RefParam(kernel.NewTextRef("modern.grade."+gradeKey, nil)),
		"City":   kernel.EntityParam(iv.TargetCityID),
		"Remote": kernel.RefParam(kernel.NewTextRef("modern.remote."+iv.RemoteTier, nil)),
		"Salary": kernel.MoneyValParam(iv.EstSalary, iv.Currency),
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletJobInterviewOffer, actor.ID, ws.Clock.Tick),
		StoryletID: modern.StoryletJobInterviewOffer,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.interview_offer.title", params),
		Body:       kernel.NewTextRef("modern.story.interview_offer.body", params),
		Resource:   iv.Currency,
		Amount:     iv.EstSalary,
		Choices: []kernel.InterruptChoice{
			{ID: "accept_offer", Label: kernel.NewTextRef("modern.story.interview_offer.choice_accept", params)},
			{ID: "negotiate_comp", Label: kernel.NewTextRef("modern.story.interview_offer.choice_negotiate", nil)},
			{ID: "decline_offer", Label: kernel.NewTextRef("modern.story.interview_offer.choice_decline", nil)},
		},
	})
}

func (e *Engine) resolveJobInterviewOffer(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !ok || pc.ActiveInterview == nil {
		return
	}
	iv := *pc.ActiveInterview
	cdef, hasDef := e.Bundle.Careers[iv.CareerDefID]
	if !hasDef {
		pc.ActiveInterview = nil
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		return
	}

	switch choiceID {
	case "accept_offer":
		e.hireActorIntoCareer(ctx, actor, &pc, cdef, iv.FirmID, iv.TargetCityID, iv.TargetCountryID, iv.Currency, iv.RemoteTier, iv.EstSalary)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{
			"Role":   kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
			"Remote": kernel.RefParam(kernel.NewTextRef("modern.remote."+iv.RemoteTier, nil)),
		}), nil)

	case "negotiate_comp":
		employed := false
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			employed = true
		}
		unemp := 0.05
		if tCtryEnt := ws.Entities.Get(iv.TargetCountryID); tCtryEnt != nil {
			unemp = tCtryEnt.BaseStats["modern:stat:unemployment"]
		}
		rep := actor.BaseStats["core:stat:reputation"]
		cha := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits)
		luck := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits)
		pWin, _, pRescind := modern.ComputeOfferNegotiationOdds(employed, unemp, cdef.Rung, rep, cha, luck)
		r := ws.RNG.Float64()
		switch {
		case r < pWin:
			boosted, err := kernel.MulDiv(iv.EstSalary, 112, 100)
			if err != nil || boosted <= iv.EstSalary {
				boosted = iv.EstSalary
			}
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			e.hireActorIntoCareer(ctx, actor, &pc, cdef, iv.FirmID, iv.TargetCityID, iv.TargetCountryID, iv.Currency, iv.RemoteTier, boosted)
			ref := kernel.NewTextRef("modern.chron.offer_negotiated_win", map[string]kernel.ParamValue{
				"Role":   kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
				"Remote": kernel.RefParam(kernel.NewTextRef("modern.remote."+iv.RemoteTier, nil)),
			})
			ctx.RecordChronicle("career", ref, nil)
			e.SetNotice(ref)
		case r < 1.0-pRescind:
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			e.hireActorIntoCareer(ctx, actor, &pc, cdef, iv.FirmID, iv.TargetCityID, iv.TargetCountryID, iv.Currency, iv.RemoteTier, iv.EstSalary)
			ref := kernel.NewTextRef("modern.chron.offer_negotiated_hold", map[string]kernel.ParamValue{
				"Role":   kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
				"Remote": kernel.RefParam(kernel.NewTextRef("modern.remote."+iv.RemoteTier, nil)),
			})
			ctx.RecordChronicle("career", ref, nil)
			e.SetNotice(ref)
		default:
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
			pc.ActiveInterview = nil
			pc.JobSearchCooldownTick = ws.Clock.Tick + 1
			_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
			ref := kernel.NewTextRef("modern.chron.offer_rescinded", map[string]kernel.ParamValue{
				"Role": kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
			})
			ctx.RecordChronicle("career", ref, nil)
			e.SetNotice(ref)
		}

	default: // decline_offer
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+1, -100, 100)
		pc.ActiveInterview = nil
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.interview_declined", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
		}), nil)
	}
}

func (e *Engine) resolveCareerPromoFork(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC || pc.PendingPromotionFork == nil {
		return
	}
	fork := *pc.PendingPromotionFork
	pc.PendingPromotionFork = nil
	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)

	car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	if !okCar || car.EmployerID == 0 {
		return
	}

	applyTrack := func(targetID string, targetSal kernel.Amount) {
		cdef, has := e.Bundle.Careers[targetID]
		if !has {
			return
		}
		car.CareerDefID = cdef.ID
		car.Rung = cdef.Rung
		car.Branch = cdef.Branch
		car.GradeKey = cdef.GradeKey
		if cdef.BandwidthCost > 0 {
			car.BandwidthCost = cdef.BandwidthCost
		}
		if targetSal > car.MonthlySalary {
			car.MonthlySalary = targetSal
		}
		car.BaseMonthlySalary = car.MonthlySalary
		car.TenureMonths = 0
		car.Performance = 55
		if empCtry := ws.Entities.Get(car.EmployerCountryID); empCtry != nil {
			if ecc, okEC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, e.Components, modern.CompCountry); okEC && ecc.CPIIndex > 0 {
				car.LastCOLACPIIndex = ecc.CPIIndex
			}
		}
		_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
		if cdef.Rung >= 3 {
			e.grantEmployerRSU(ws, actor.ID, car.EmployerID, car.EmployerCountryID, cdef, car.MonthlySalary)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventReliefShock,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload: modern.ReliefShockPayload{
				PersonID: actor.ID,
				Key:      "promotion",
				Shock:    modern.ReliefShockPromotion(),
			},
		})
		_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.rung_promoted", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(cdef.NameKey, nil)),
		}), nil)
	}

	switch choiceID {
	case "choose_ic":
		applyTrack(fork.ICCareerID, fork.ICSalary)
	case "choose_mgmt":
		applyTrack(fork.MgmtCareerID, fork.MgmtSalary)
	default: // stay_raise
		if raised, err := kernel.MulDiv(car.MonthlySalary, 107, 100); err == nil && raised > car.MonthlySalary {
			car.MonthlySalary = raised
		}
		car.Performance = 55
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
		_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.promo_fork_stay", nil), nil)
	}
}

func (e *Engine) resolveCareerLayoffNotice(ctx *kernel.TickContext, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okPC || pc.PendingLayoff == nil {
		return
	}
	lay := *pc.PendingLayoff
	pc.PendingLayoff = nil

	roleKey := "modern.career." + lay.CareerDefID
	if lay.CareerDefID == "" || lay.CareerDefID == "direct_offer" {
		roleKey = "modern.career.direct_offer"
	}

	terminateEmployment := func() {
		pc.LastLayoffTick = ws.Clock.Tick
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
			car.EmployerID = 0
			car.MonthlySalary = 0
			car.BaseMonthlySalary = 0
			car.BandwidthCost = 0
			car.TenureMonths = 0
			car.Rung = 0
			_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		forfeitActiveRSUs(ws, actor.ID, lay.FirmID)
		tKind := "layoff"
		tLoad := 10.0
		if lay.IsBankruptcy {
			tKind = "bankruptcy_layoff"
			tLoad = 12.0
		}
		pc.ActiveTraumas = modern.UpsertTrauma(pc.ActiveTraumas, modern.StressTrauma{
			ID:          fmt.Sprintf("%s:%d", tKind, lay.FirmID),
			Kind:        tKind,
			SourceKey:   "modern.cause.distress",
			TargetID:    lay.FirmID,
			InitialLoad: tLoad,
			HalfLifeMo:  3.0,
			StartTick:   ws.Clock.Tick,
			ExpiresTick: ws.Clock.Tick + 9,
		}, ws.Clock.Tick)
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventJobLost,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload:  modern.JobLostPayload{PersonID: actor.ID, FirmID: lay.FirmID},
		})
	}

	startGardenLeave := func(months int) {
		pc.SeveranceMonthsLeft = months
		pc.SeveranceMonthlyAmt = lay.SeveranceMonthly
		pc.SeveranceCurrency = lay.Currency
		pc.SeverancePayerID = lay.PayerID
		pc.SeveranceEmployerCountryID = lay.EmployerCountryID
	}

	switch choiceID {
	case "take_lump_sum":
		terminateEmployment()
		total, err := kernel.MulDiv(lay.SeveranceMonthly, int64(lay.SeveranceMonths)*85, 100)
		if err == nil && total > 0 && lay.Currency != "" {
			payerID, allowOD := modern.ResolveSeverancePayer(ws, e.Components, lay.PayerID, lay.EmployerCountryID, pc, lay.Currency, total)
			if payerID != 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, payerID, actor.ID, lay.Currency, total, "career:severance_lump", allowOD); err == nil {
					_ = modern.WithholdIncomeTax(ws, e.Components, actor.ID, pc, lay.Currency, total)
				}
			}
		}
		pc.JobSearchActive = true
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+9, 0, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_lump_sum", map[string]kernel.ParamValue{
			"Role": kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
		}), nil)

	case "negotiate_transfer":
		cha := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits)
		rep := actor.BaseStats["core:stat:reputation"]
		pSave := clampFloat(0.25+(lay.Performance-60)*0.008+float64(lay.TenureMonths)*0.004+cha+rep*0.003-float64(lay.FirmDistress)*0.06, 0.08, 0.72)
		pExtra := 0.22
		r := ws.RNG.Float64()
		switch {
		case !lay.IsBankruptcy && r < pSave:
			// Saved job via internal transfer at -10% pay!
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				if reduced, err := kernel.MulDiv(car.MonthlySalary, 90, 100); err == nil && reduced > 0 {
					car.MonthlySalary = reduced
				}
				_ = kernel.SetComponent(actor, e.Components, modern.CompCareer, car)
			}
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_transfer_saved", map[string]kernel.ParamValue{
				"Role": kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
			}), nil)
		case r < pSave+pExtra:
			terminateEmployment()
			startGardenLeave(lay.SeveranceMonths + 2)
			pc.JobSearchActive = true
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_transfer_extra", nil), nil)
		default:
			terminateEmployment()
			startGardenLeave(lay.SeveranceMonths)
			pc.JobSearchActive = true
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+12, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-2, -100, 100)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_severance", map[string]kernel.ParamValue{
				"Role":   kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
				"Months": kernel.IntParam(int64(lay.SeveranceMonths)),
			}), nil)
		}

	case "paid_recovery_break":
		terminateEmployment()
		startGardenLeave(lay.SeveranceMonths)
		ws.Focus = kernel.FocusRecover
		pc.JobSearchActive = false
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_recovery", map[string]kernel.ParamValue{
			"Role":   kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
			"Months": kernel.IntParam(int64(lay.SeveranceMonths)),
		}), nil)

	default: // accept_severance_hunt
		terminateEmployment()
		startGardenLeave(lay.SeveranceMonths)
		pc.JobSearchActive = true
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+8, 0, 100)
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.layoff_severance", map[string]kernel.ParamValue{
			"Role":   kernel.RefParam(kernel.NewTextRef(roleKey, nil)),
			"Months": kernel.IntParam(int64(lay.SeveranceMonths)),
		}), nil)
	}

	if pc.JobSearchActive {
		pc.NotSeekingJob = false
	}
	if pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0 {
		curCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		e.refreshJobBoard(ws, actor, &pc, curCar, "job_search_layoff")
	}

	_ = kernel.SetComponent(actor, e.Components, modern.CompPerson, pc)
}

// --- Voluntary Resignation Command (v0.8.2 Locked Option B) ---

type resignJobPlan struct {
	ActorID       kernel.EntityID
	EmployerID    kernel.EntityID
	RoleKey       string
	BWCost        int
	StressRelief  float64
	BuyoutLocal   kernel.Amount
	BuyoutCcy     kernel.ResourceID
	BuyoutTreasID kernel.EntityID
}

type resignJobHandler struct{ eng *Engine }

func (h *resignJobHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	if len(state.PendingInterrupts) > 0 {
		return ActionPlan{}, ErrPendingInterrupt
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot resign while incarcerated", ErrInvalidCommand)
	}
	if pc.PendingLayoff != nil {
		return ActionPlan{}, fmt.Errorf("%w: resolve pending layoff notice first", ErrInvalidCommand)
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	if !hasCar || car.EmployerID == 0 {
		return ActionPlan{}, fmt.Errorf("%w: not currently employed", ErrInvalidCommand)
	}
	roleKey := "modern.career." + car.CareerDefID
	if car.CareerDefID == "" || car.CareerDefID == "direct_offer" {
		roleKey = "modern.career.direct_offer"
	} else if h.eng.Bundle != nil {
		if cdef, ok := h.eng.Bundle.Careers[car.CareerDefID]; ok && cdef.NameKey != "" {
			roleKey = cdef.NameKey
		}
	}
	roleRef := kernel.NewTextRef(roleKey, nil)
	afterRef := kernel.NewTextRef("modern.cmd.resign_job.after", nil)
	deltaRef := kernel.NewTextRef("modern.cmd.resign_job.delta", nil)
	curStress := actor.BaseStats["core:stat:stress"]
	stressRelief := 0.0
	if car.TenureMonths >= 6 && curStress >= 40.0 {
		stressRelief = -4.0
	}
	deltas := []PlanDelta{
		{
			Label:     kernel.NewTextRef("modern.cmd.resign_job.label", nil),
			Before:    h.eng.RenderTextRef("en", roleRef),
			BeforeRef: &roleRef,
			After:     h.eng.RenderTextRef("en", afterRef),
			AfterRef:  &afterRef,
			Delta:     h.eng.RenderTextRef("en", deltaRef),
			DeltaRef:  &deltaRef,
		},
	}
	if stressRelief != 0 || car.BandwidthCost == 0 {
		stressDeltaStr := "0"
		if stressRelief != 0 {
			stressDeltaStr = fmt.Sprintf("%.0f", stressRelief)
		}
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", curStress),
			After:  fmt.Sprintf("%.0f", clampFloat(curStress+stressRelief, 0, 100)),
			Delta:  stressDeltaStr,
		})
	}
	if car.BandwidthCost > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.bandwidth", nil),
			Before: fmt.Sprintf("%d", pc.BandwidthUsed),
			After:  fmt.Sprintf("%d", maxIntSim(pc.BandwidthUsed-car.BandwidthCost, 0)),
			Delta:  fmt.Sprintf("-%d", car.BandwidthCost),
		})
	}
	var buyoutLocal kernel.Amount
	if car.TrackID == "military" && pc.Military != nil && pc.Military.ObligationMonthsLeft > 0 {
		scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		buyoutLocal = modern.MilitaryAcademyBuyoutLocal(pc.Military.ObligationMonthsLeft, scaledW)
		if buyoutLocal > 0 {
			deltas = append(deltas, PlanDelta{
				Label:    kernel.NewTextRef("modern.delta.military_buyout", nil),
				After:    h.eng.FormatDisplayMoney(buyoutLocal, cc.Currency),
				Delta:    "-" + h.eng.FormatDisplayMoney(buyoutLocal, cc.Currency),
				DeltaRef: signedMoneyBilingualRef(h.eng, -buyoutLocal, cc.Currency),
			})
		}
	}
	return ActionPlan{
		CommandType:      CmdResignJob,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: resignJobPlan{
			ActorID:       actor.ID,
			EmployerID:    car.EmployerID,
			RoleKey:       roleKey,
			BWCost:        car.BandwidthCost,
			StressRelief:  stressRelief,
			BuyoutLocal:   buyoutLocal,
			BuyoutCcy:     cc.Currency,
			BuyoutTreasID: cc.TreasuryID,
		},
	}, nil
}

func (h *resignJobHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(resignJobPlan)
	if !ok {
		return fmt.Errorf("%w: invalid resign_job plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return fmt.Errorf("%w: cannot resign while incarcerated", ErrInvalidCommand)
	}
	if pc.PendingLayoff != nil {
		return fmt.Errorf("%w: resolve pending layoff notice first", ErrInvalidCommand)
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	if !hasCar || car.EmployerID == 0 {
		return fmt.Errorf("%w: not currently employed", ErrInvalidCommand)
	}

	// 1. Preserve full track tenure & peak rung on CareerHistory BEFORE zeroing active employment.
	pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
	// v2.17.0 G4: Settle early-resignation buyout penalty if breaking an active military academy obligation.
	if p.BuyoutLocal > 0 && p.BuyoutTreasID != 0 && p.BuyoutCcy != "" {
		bal := ws.Ledger.Balance(actor.ID, p.BuyoutCcy)
		pay := p.BuyoutLocal
		if pay > bal {
			pay = bal
		}
		if pay > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, p.BuyoutTreasID, p.BuyoutCcy, pay, "military:academy_buyout", false)
		}
		if pc.Military != nil {
			pc.Military.ObligationMonthsLeft = 0
		}
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.military_buyout_paid", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(pay, p.BuyoutCcy),
		}), nil)
	}

	// 2. Decrement employer firm headcount cleanly (floor 1).
	if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil && empEnt.Alive {
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, ctx.Components, modern.CompFirm); hasF {
			if fc.Headcount > 1 {
				fc.Headcount--
				_ = kernel.SetComponent(empEnt, ctx.Components, modern.CompFirm, fc)
			}
		}
	}

	// 3. Sever employment cleanly, forfeit unvested employer RSUs, and apply planned relief.
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelEmployedBy) {
		ws.Graph.Remove(edge.ID)
	}
	forfeitActiveRSUs(ws, actor.ID, car.EmployerID)
	pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed-car.BandwidthCost, 0)
	car.EmployerID = 0
	car.MonthlySalary = 0
	car.BaseMonthlySalary = 0
	car.BandwidthCost = 0
	car.TenureMonths = 0
	car.Rung = 0
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car); err != nil {
		return err
	}
	if p.StressRelief != 0 {
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+p.StressRelief, 0, 100)
	}

	// 4. Refresh Job Board immediately after voluntary resignation unless opted out.
	if pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0 || !pc.NotSeekingJob {
		h.eng.refreshJobBoard(ws, actor, &pc, car, "job_search_resign")
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	if ctx.Bus != nil {
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventJobLost,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: actor.ID,
			Payload:  modern.JobLostPayload{PersonID: actor.ID, FirmID: p.EmployerID},
		})
	}

	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.resigned_job", map[string]kernel.ParamValue{
		"Role": kernel.RefParam(kernel.NewTextRef(p.RoleKey, nil)),
	}), nil)
	return nil
}

func (e *Engine) countryISO3For(ws *kernel.WorldState, primary, fallback kernel.EntityID) string {
	for _, id := range []kernel.EntityID{primary, fallback} {
		if id == 0 {
			continue
		}
		if ent := ws.Entities.Get(id); ent != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, e.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				return cc.ISO3
			}
		}
	}
	return "USA"
}

func (*Engine) careerCredentialBonus(cdef modern.CareerDef, activeTags []string) float64 {
	return modern.CareerCredentialBonus(cdef, activeTags)
}

// --- Side-Hustle Command & RSU Lifecycle Helpers (v0.10.2) ---

type ToggleSideHustlePayload struct {
	HustleID string `json:"hustle_id"` // "" stops active side hustle
}

type toggleSideHustlePlan struct {
	ActorID  kernel.EntityID
	HustleID string
	BWDelta  int
}

type toggleSideHustleHandler struct{ eng *Engine }

func (h *toggleSideHustleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleSideHustlePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, hustleCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "cannot manage side hustle while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if p.HustleID != "" && pc.Retired {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot start a side hustle while retired",
		}
	}
	activeHustles := pc.EffectiveSideHustles()
	if p.HustleID == "" && len(activeHustles) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: side hustle %q is already in that state", ErrInvalidCommand, p.HustleID)
	}
	alreadyActive := p.HustleID != "" && pc.HasActiveSideHustle(p.HustleID)

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	employed := hasCar && car.EmployerID != 0
	if p.HustleID != "" && !alreadyActive && employed && modern.IsJudicialRole(car.CareerDefID) {
		return ActionPlan{}, &ActionBlockedError{
			Status:       wire.ActionStatusBlocked,
			PrereqTextEN: "Judicial Separation of Powers",
			PrereqTextRU: "Ограничение статуса судьи",
			Detail:       "sitting judges cannot operate paid side hustles",
		}
	}
	hustleBW := func(id string) int {
		if id == "" {
			return 0
		}
		spec, ok := modern.LookupSideHustle(id)
		if !ok {
			return 0
		}
		bw := spec.BWCost
		if employed {
			bw += 4
		}
		return bw
	}

	if p.HustleID != "" && !alreadyActive {
		if len(activeHustles) >= modern.MaxActiveSideHustles {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.max_hustles",
				PrereqParams: map[string]kernel.ParamValue{"Max": kernel.IntParam(modern.MaxActiveSideHustles)},
				PrereqTextEN: fmt.Sprintf("Max %d hustles", modern.MaxActiveSideHustles),
				Detail:       fmt.Sprintf("maximum %d active side hustles reached", modern.MaxActiveSideHustles),
			}
		}
		spec, ok := modern.LookupSideHustle(p.HustleID)
		if !ok {
			return ActionPlan{}, fmt.Errorf("%w: unknown side hustle %q", ErrInvalidCommand, p.HustleID)
		}
		if p.HustleID == modern.SideHustleTeenPartTime {
			if pc.AgeYears > 17 || (pc.AgeYears < 14 && (pc.AgeYears < 12 || (pc.FamilyWealthClass != modern.FamilyClassExtremePoverty && pc.SchoolStatus != modern.SchoolStatusNotEnrolled))) {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusAgeLocked,
					MinAge: 14,
					MaxAge: 17,
					Detail: "teen_part_time available for ages 14-17 (or 12-17 under household hardship)",
				}
			}
		} else {
			effectiveMinAge := spec.MinAge
			if spec.MinAge == 18 && pc.AgeYears >= 17 && (pc.HasAnyEnrolledDegree() || pc.SecondaryCompleted) {
				effectiveMinAge = 17
			}
			if pc.AgeYears < effectiveMinAge || pc.AgeYears > spec.MaxAge {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusAgeLocked,
					MinAge: spec.MinAge,
					MaxAge: spec.MaxAge,
					Detail: fmt.Sprintf("side hustle %q requires age %d..%d", p.HustleID, spec.MinAge, spec.MaxAge),
				}
			}
			edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
			if spec.MinEdu > 0 && edu < spec.MinEdu {
				return ActionPlan{}, &ActionBlockedError{
					Status:       wire.ActionStatusPrereq,
					PrereqTextEN: fmt.Sprintf("Edu %.0f+", spec.MinEdu),
					PrereqTextRU: fmt.Sprintf("Обр. %.0f+", spec.MinEdu),
					Detail:       fmt.Sprintf("requires education >= %.0f", spec.MinEdu),
				}
			}
			if modern.SideHustleRequiresRemoteReady(spec.ID) {
				agg := h.eng.itemAggregateEffects(state, actor.ID)
				hasCreatorHobby := false
				if spec.ID == modern.SideHustleCreatorChannel {
					if hc, okH, _ := kernel.GetComponent[modern.HobbiesComponent](actor, h.eng.Components, modern.CompHobbies); okH {
						for _, hr := range hc.Hobbies {
							if hr.Discipline == modern.HobbyFilmmaking {
								hasCreatorHobby = true
								break
							}
						}
					}
				}
				if !agg.HasRemoteReady && !hasCreatorHobby {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: "Need Computer",
						PrereqTextRU: "Нужен компьютер",
						Detail:       "digital side hustle requires a remote-ready computer",
					}
				}
			}
			if modern.SideHustleRequiresVehicle(spec.ID) {
				agg := h.eng.itemAggregateEffects(state, actor.ID)
				if !agg.HasVehicle {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: "Need Vehicle",
						PrereqTextRU: "Нужен автомобиль",
						Detail:       "rideshare driving requires an owned vehicle",
					}
				}
			}
			if modern.SideHustleRequiresLicense(spec.ID) {
				credTags := h.eng.actorActiveCredTags(state, actor, hustleCC.ISO3)
				if _, okLic := modern.FirstActivePrivatePracticeLicense(credTags); !okLic {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: "Active License",
						PrereqTextRU: "Лицензия",
						Detail:       "licensed advisory requires an active local professional license",
					}
				}
			}
		}
	}

	var bwDelta int
	if p.HustleID == "" {
		for _, r := range activeHustles {
			bwDelta -= hustleBW(r.HustleID)
		}
	} else if alreadyActive {
		bwDelta = -hustleBW(p.HustleID)
	} else {
		bwDelta = hustleBW(p.HustleID)
		if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, bwDelta) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.bw_ceiling",
				PrereqTextEN: "Mental Bandwidth Ceiling",
				Detail:       "exceeds physical bandwidth ceiling (cap + 75)",
			}
		}
	}
	beforeText := "None"
	var beforeRef *kernel.TextRef
	if len(activeHustles) > 0 {
		ref := kernel.NewTextRef("modern.hustle."+activeHustles[0].HustleID, nil)
		beforeRef = &ref
		beforeText = h.eng.RenderTextRef("en", ref)
	}
	afterText := "None"
	afterRef := textRefPtr("modern.preview.none", nil)
	deltaText := "Stop"
	deltaRef := textRefPtr("modern.preview.stop", nil)
	if p.HustleID != "" && !alreadyActive {
		ref := kernel.NewTextRef("modern.hustle."+p.HustleID, nil)
		afterRef = &ref
		afterText = h.eng.RenderTextRef("en", ref)
		deltaText = "Start"
		deltaRef = textRefPtr("modern.preview.start", nil)
	}
	bwDeltaStr := "0"
	if bwDelta != 0 {
		bwDeltaStr = fmt.Sprintf("%+d", bwDelta)
	}

	return ActionPlan{
		CommandType: CmdToggleSideHustle,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.side_hustle", nil),
				Before:    beforeText,
				BeforeRef: beforeRef,
				After:     afterText,
				AfterRef:  afterRef,
				Delta:     deltaText,
				DeltaRef:  deltaRef,
			},
			{
				Label:  kernel.NewTextRef("modern.delta.bandwidth", nil),
				Before: fmt.Sprintf("%d", pc.BandwidthUsed),
				After:  fmt.Sprintf("%d", maxIntSim(pc.BandwidthUsed+bwDelta, 0)),
				Delta:  bwDeltaStr,
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleSideHustlePlan{
			ActorID:  actor.ID,
			HustleID: p.HustleID,
			BWDelta:  bwDelta,
		},
	}, nil
}

func (h *toggleSideHustleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleSideHustlePlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_side_hustle plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	cur := pc.EffectiveSideHustles()
	stopped := false
	if p.HustleID == "" {
		pc.SyncSideHustles(nil)
		stopped = true
	} else if pc.HasActiveSideHustle(p.HustleID) {
		kept := make([]modern.ActiveSideHustleRecord, 0, len(cur))
		for _, r := range cur {
			if r.HustleID != p.HustleID {
				kept = append(kept, r)
			}
		}
		pc.SyncSideHustles(kept)
		stopped = true
	} else {
		remit := 0.0
		if p.HustleID == modern.SideHustleTeenPartTime && pc.FamilyWealthClass == modern.FamilyClassExtremePoverty {
			remit = 0.50
		}
		cur = append(cur, modern.ActiveSideHustleRecord{
			HustleID:           p.HustleID,
			MonthsActive:       0,
			TeenWorkRemitShare: remit,
		})
		pc.SyncSideHustles(cur)
	}
	pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed+p.BWDelta, 0)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if stopped {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.side_hustle_stopped", nil), nil)
	} else {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.side_hustle_changed", map[string]kernel.ParamValue{
			"Hustle": kernel.RefParam(kernel.NewTextRef("modern.hustle."+p.HustleID, nil)),
		}), nil)
	}
	return nil
}

func (e *Engine) grantEmployerRSU(ws *kernel.WorldState, actorID, firmID, countryID kernel.EntityID, cdef modern.CareerDef, salary kernel.Amount) {
	if !modern.IsEquityEligibleRole(cdef) || firmID == 0 || salary <= 0 || countryID == 0 {
		return
	}
	var mktID kernel.EntityID
	var mktPrice kernel.Amount
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt == nil || !mEnt.Alive {
			continue
		}
		mc, ok, _ := kernel.GetComponent[modern.MarketComponent](mEnt, e.Components, modern.CompMarket)
		if !ok || modern.NormalizeMarketAssetClass(mc) != modern.AssetClassSectorEquity || mc.CountryID != countryID || mc.Price <= 0 {
			continue
		}
		if mc.SectorID == cdef.SectorID {
			mktID = mid
			mktPrice = mc.Price
			break
		}
		if mktID == 0 {
			mktID = mid
			mktPrice = mc.Price
		}
	}
	if mktID == 0 || mktPrice <= 0 {
		return
	}
	totalMillis := modern.ComputeRSUGrantMillis(cdef, salary, mktPrice)
	if totalMillis <= 0 {
		return
	}
	if ws.Contracts.NextID <= 0 {
		ws.Contracts.NextID = 1
	}
	schedID := ws.Contracts.NextID
	ws.Contracts.NextID++
	ws.Contracts.Vesting = append(ws.Contracts.Vesting, kernel.VestingSchedule{
		ID:             schedID,
		Grantor:        firmID,
		Recipient:      actorID,
		TargetEntityID: mktID,
		TotalUnits:     totalMillis,
		CliffTick:      ws.Clock.Tick + 12,
		EndTick:        ws.Clock.Tick + 48,
		Active:         true,
	})
	ws.Contracts.RebuildIndexes()
}

func forfeitActiveRSUs(ws *kernel.WorldState, actorID, employerID kernel.EntityID) {
	if ws == nil || ws.Contracts == nil {
		return
	}
	for i := range ws.Contracts.Vesting {
		v := &ws.Contracts.Vesting[i]
		if v.Active && v.Recipient == actorID && (employerID == 0 || v.Grantor == employerID) {
			v.Active = false
		}
	}
}

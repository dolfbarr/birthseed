package modern

import (
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Canonical indices into PersonComponent.Typology ([4]int8 in [-100, +100]).
const (
	AxisHorizon  = 0 // R (Rooted, -100) <-> G (Global, +100)
	AxisVenture  = 1 // S (Steadfast, -100) <-> B (Bold, +100)
	AxisDevotion = 2 // K (Kinship, -100) <-> A (Ambition, +100)
	AxisPurpose  = 3 // M (Material, -100) <-> C (Civic-Creative, +100)
)

// ArchetypeDef describes one of the 16 cleanroom behavioral typology archetypes (v2.22.0 L2).
type ArchetypeDef struct {
	Code        string
	NameKey     string
	DescKey     string
	FarewellKey string
}

var archetypeCatalog = []ArchetypeDef{
	{Code: "RSKM", NameKey: "modern.typology.arch.RSKM.name", DescKey: "modern.typology.arch.RSKM.desc", FarewellKey: "modern.typology.arch.RSKM.farewell"},
	{Code: "RSKC", NameKey: "modern.typology.arch.RSKC.name", DescKey: "modern.typology.arch.RSKC.desc", FarewellKey: "modern.typology.arch.RSKC.farewell"},
	{Code: "RSAM", NameKey: "modern.typology.arch.RSAM.name", DescKey: "modern.typology.arch.RSAM.desc", FarewellKey: "modern.typology.arch.RSAM.farewell"},
	{Code: "RSAC", NameKey: "modern.typology.arch.RSAC.name", DescKey: "modern.typology.arch.RSAC.desc", FarewellKey: "modern.typology.arch.RSAC.farewell"},
	{Code: "RBKM", NameKey: "modern.typology.arch.RBKM.name", DescKey: "modern.typology.arch.RBKM.desc", FarewellKey: "modern.typology.arch.RBKM.farewell"},
	{Code: "RBKC", NameKey: "modern.typology.arch.RBKC.name", DescKey: "modern.typology.arch.RBKC.desc", FarewellKey: "modern.typology.arch.RBKC.farewell"},
	{Code: "RBAM", NameKey: "modern.typology.arch.RBAM.name", DescKey: "modern.typology.arch.RBAM.desc", FarewellKey: "modern.typology.arch.RBAM.farewell"},
	{Code: "RBAC", NameKey: "modern.typology.arch.RBAC.name", DescKey: "modern.typology.arch.RBAC.desc", FarewellKey: "modern.typology.arch.RBAC.farewell"},
	{Code: "GSKM", NameKey: "modern.typology.arch.GSKM.name", DescKey: "modern.typology.arch.GSKM.desc", FarewellKey: "modern.typology.arch.GSKM.farewell"},
	{Code: "GSKC", NameKey: "modern.typology.arch.GSKC.name", DescKey: "modern.typology.arch.GSKC.desc", FarewellKey: "modern.typology.arch.GSKC.farewell"},
	{Code: "GSAM", NameKey: "modern.typology.arch.GSAM.name", DescKey: "modern.typology.arch.GSAM.desc", FarewellKey: "modern.typology.arch.GSAM.farewell"},
	{Code: "GSAC", NameKey: "modern.typology.arch.GSAC.name", DescKey: "modern.typology.arch.GSAC.desc", FarewellKey: "modern.typology.arch.GSAC.farewell"},
	{Code: "GBKM", NameKey: "modern.typology.arch.GBKM.name", DescKey: "modern.typology.arch.GBKM.desc", FarewellKey: "modern.typology.arch.GBKM.farewell"},
	{Code: "GBKC", NameKey: "modern.typology.arch.GBKC.name", DescKey: "modern.typology.arch.GBKC.desc", FarewellKey: "modern.typology.arch.GBKC.farewell"},
	{Code: "GBAM", NameKey: "modern.typology.arch.GBAM.name", DescKey: "modern.typology.arch.GBAM.desc", FarewellKey: "modern.typology.arch.GBAM.farewell"},
	{Code: "GBAC", NameKey: "modern.typology.arch.GBAC.name", DescKey: "modern.typology.arch.GBAC.desc", FarewellKey: "modern.typology.arch.GBAC.farewell"},
}

// AllArchetypes returns a defensive copy of all 16 cleanroom behavioral archetypes.
func AllArchetypes() []ArchetypeDef {
	return slices.Clone(archetypeCatalog)
}

// ArchetypeCode maps a 4-axis typology vector [-100,+100]^4 to its 4-letter archetype code.
// Negative values map to R/S/K/M; non-negative values map to G/B/A/C.
func ArchetypeCode(v [4]int8) string {
	var buf [4]byte
	if v[AxisHorizon] < 0 {
		buf[0] = 'R'
	} else {
		buf[0] = 'G'
	}
	if v[AxisVenture] < 0 {
		buf[1] = 'S'
	} else {
		buf[1] = 'B'
	}
	if v[AxisDevotion] < 0 {
		buf[2] = 'K'
	} else {
		buf[2] = 'A'
	}
	if v[AxisPurpose] < 0 {
		buf[3] = 'M'
	} else {
		buf[3] = 'C'
	}
	return string(buf[:])
}

// ArchetypeIndex returns the canonical 0..15 index for a 4-axis typology vector.
func ArchetypeIndex(v [4]int8) int {
	idx := 0
	if v[AxisHorizon] >= 0 {
		idx |= 8
	}
	if v[AxisVenture] >= 0 {
		idx |= 4
	}
	if v[AxisDevotion] >= 0 {
		idx |= 2
	}
	if v[AxisPurpose] >= 0 {
		idx |= 1
	}
	return idx
}

// ArchetypeFor returns the full ArchetypeDef for a 4-axis typology vector.
func ArchetypeFor(v [4]int8) ArchetypeDef {
	return archetypeCatalog[ArchetypeIndex(v)]
}

// ArchetypeByCode resolves an ArchetypeDef by its 4-letter code (defaults to RSKM if unknown).
func ArchetypeByCode(code string) ArchetypeDef {
	for _, def := range archetypeCatalog {
		if def.Code == code {
			return def
		}
	}
	return archetypeCatalog[0]
}

func clampTypologyInt8(v float64) int8 {
	r := math.Round(v)
	if r < -100 {
		return -100
	}
	if r > 100 {
		return 100
	}
	return int8(r)
}

func clampTypologyPrior(v float64) float64 {
	if v < -35 {
		return -35
	}
	if v > 35 {
		return 35
	}
	return v
}

// ComputeTemperamentPrior derives a pure deterministic temperament prior p_i in [-35, +35]
// from Innate attributes, LatentAptitudes, ChildhoodTemperament, Traits, and Heritage.
// Strictly zero RNG calls.
func ComputeTemperamentPrior(pc PersonComponent) [4]float64 {
	inn := pc.Innate.Normalized()
	// Center innate stats around 10.5 (range 1..20 -> [-9.5, +9.5]).
	dInt := float64(inn.Intellect) - 10.5
	dPhy := float64(inn.Physique) - 10.5
	dCha := float64(inn.Charisma) - 10.5
	dWil := float64(inn.Willpower) - 10.5
	dLuc := float64(inn.Luck) - 10.5

	la := pc.LatentAptitudes
	// LatentAptitudes are centered around 10 (range 0..20). Zero values default to 10.
	latDelta := func(v int) float64 {
		if v == 0 {
			return 0
		}
		return float64(v - 10)
	}
	// Horizon (Rooted <-> Global): verbal/aesthetic/strategic lean, multi-heritage.
	p0 := dInt*0.9 + dCha*0.6 + latDelta(la.Verbal)*0.8 + latDelta(la.Aesthetic)*0.6
	if len(pc.Heritage) >= 2 {
		p0 += 12.0
	}
	if len(pc.CitizenshipISO3s) >= 2 {
		p0 += 10.0
	}
	if pc.EmigratedUnderAge12 {
		p0 += 10.0
	}

	// Venture (Steadfast <-> Bold): willpower, luck, physique, strategic/kinesthetic lean vs practical caution.
	p1 := dLuc*1.1 + dPhy*0.7 + dWil*0.5 + latDelta(la.Strategic)*0.9 + latDelta(la.Kinesthetic)*0.6 - latDelta(la.Practical)*0.6

	// Devotion (Kinship <-> Ambition): willpower + intellect + analytical vs empathic/charisma.
	p2 := dWil*1.4 + dInt*0.9 - dCha*0.6 + latDelta(la.Analytical)*0.8 - latDelta(la.Empathic)*1.0

	// Purpose (Material <-> Civic-Creative): aesthetic/empathic lean vs strategic/material drive.
	p3 := dCha*0.8 + latDelta(la.Aesthetic)*1.1 + latDelta(la.Empathic)*0.9 - dLuc*0.4

	if pc.Temperament != nil {
		// Temperament axes are 1..100 (centered at 50).
		p0 += (float64(pc.Temperament.Surgency) - 50.0) * 0.28
		p1 += (float64(pc.Temperament.Surgency)-50.0)*0.28 - (float64(pc.Temperament.NegativeAffectivity)-50.0)*0.32
		p2 += (float64(pc.Temperament.EffortfulControl)-50.0)*0.30 - (float64(pc.Temperament.Surgency)-50.0)*0.12
		p3 += (float64(pc.Temperament.EffortfulControl)-50.0)*0.12 + (float64(pc.Temperament.NegativeAffectivity)-50.0)*0.10
	}

	for _, tr := range pc.Traits {
		switch tr {
		case "curious", "open_minded":
			p0 += 10
			p1 += 6
			p3 += 6
		case "traditional", "homebody":
			p0 -= 12
			p1 -= 6
			p2 -= 6
		case "ambitious":
			p1 += 10
			p2 += 16
			p3 -= 6
		case "frugal", "cautious", "practical":
			p1 -= 12
			p3 -= 4
		case "diligent":
			p1 -= 6
			p2 += 10
		case "empathetic", "generous", "altruistic":
			p2 -= 12
			p3 += 14
		case "creative", "artistic":
			p0 += 5
			p1 += 8
			p3 += 16
		case "calculating", "materialistic":
			p2 += 8
			p3 -= 16
		case "reckless", "bold", "risk_taker":
			p1 += 16
		}
	}

	return [4]float64{
		clampTypologyPrior(p0),
		clampTypologyPrior(p1),
		clampTypologyPrior(p2),
		clampTypologyPrior(p3),
	}
}

// TypologyAgeAlpha returns the monotonic age ramp alpha(age) = clamp((age-12)/30, 0, 0.85).
func TypologyAgeAlpha(ageYears int) float64 {
	a := (float64(ageYears) - 12.0) / 30.0
	if a < 0 {
		return 0
	}
	if a > 0.85 {
		return 0.85
	}
	return a
}

// EnsurePersonTypology lazily backfills PersonComponent.Typology for legacy or newly spawned
// NPCs without touching any RNG stream. Returns true iff pc.Typology was mutated.
func EnsurePersonTypology(pc *PersonComponent) bool {
	if pc == nil {
		return false
	}
	if pc.Typology != ([4]int8{}) {
		return false
	}
	prior := ComputeTemperamentPrior(*pc)
	var out [4]int8
	for i := 0; i < 4; i++ {
		out[i] = clampTypologyInt8(100.0 * math.Tanh(prior[i]/45.0))
	}
	// Guarantee non-zero sentinel so subsequent calls are strictly idempotent no-ops.
	if out == ([4]int8{}) {
		out[AxisHorizon] = 1
	}
	pc.Typology = out
	return true
}

// InheritChildTypology computes a child's initial typology as 0.45 * parental_midpoint + 0.55 * prior(childPC).
// Strictly deterministic and zero RNG.
func InheritChildTypology(parentA, parentB *PersonComponent, childPC PersonComponent) [4]int8 {
	prior := ComputeTemperamentPrior(childPC)
	var mid [4]float64
	hasA := parentA != nil
	hasB := parentB != nil
	var tA, tB [4]int8
	if hasA {
		cpA := *parentA
		EnsurePersonTypology(&cpA)
		tA = cpA.Typology
	}
	if hasB {
		cpB := *parentB
		EnsurePersonTypology(&cpB)
		tB = cpB.Typology
	}
	for i := 0; i < 4; i++ {
		switch {
		case hasA && hasB:
			mid[i] = 0.5 * (float64(tA[i]) + float64(tB[i]))
		case hasA:
			mid[i] = float64(tA[i])
		case hasB:
			mid[i] = float64(tB[i])
		default:
			mid[i] = prior[i]
		}
	}
	var out [4]int8
	for i := 0; i < 4; i++ {
		// Scale prior from [-35,+35] onto [-70,+70] before 45/55 blend, then saturate softly.
		blended := 0.45*mid[i] + 0.55*(prior[i]*1.8)
		out[i] = clampTypologyInt8(100.0 * math.Tanh(blended/75.0))
	}
	if out == ([4]int8{}) {
		out[AxisHorizon] = 1
	}
	return out
}

// ComputeLiveTypology evaluates the deterministic 4-axis behavioral typology vector for personID
// by blending temperament prior p_i in [-35,+35] and lived telemetry l_i via
// alpha(age) = clamp((age-12)/30, 0, 0.85) and s_i = round(100 * tanh(z_i / tau_i)).
// Strictly read-only, zero RNG, zero unsorted map iteration.
func ComputeLiveTypology(ws *kernel.WorldState, comps *kernel.ComponentRegistry, personID kernel.EntityID) [4]int8 {
	if ws == nil || comps == nil || personID == 0 {
		return [4]int8{1, 0, 0, 0}
	}
	ent := ws.Entities.Get(personID)
	if ent == nil {
		return [4]int8{1, 0, 0, 0}
	}
	pc, okP, _ := kernel.GetComponent[PersonComponent](ent, comps, CompPerson)
	if !okP {
		return [4]int8{1, 0, 0, 0}
	}

	prior := ComputeTemperamentPrior(pc)
	alpha := TypologyAgeAlpha(pc.AgeYears)

	// --- Collect lived telemetry signals (all deterministic, zero unsorted map traversal) ---
	var (
		ownedBusinesses  int
		ownedBondsOrCDs  int
		ownedHometownPrp int
		ownedTotalProps  int
		ownedLuxuryItems int
		equityHoldings   int
		totalFinancial   int
	)
	if ws.Graph != nil {
		for _, edge := range ws.Graph.Outgoing(personID, kernel.RelOwns) {
			oEnt := ws.Entities.Get(edge.To)
			if oEnt == nil || !oEnt.Alive {
				continue
			}
			switch oEnt.Kind {
			case kernel.KindBusiness:
				ownedBusinesses++
			case kernel.KindMarket:
				equityHoldings++
				totalFinancial++
			case kernel.KindProperty:
				ownedTotalProps++
				if pr, okPr, _ := kernel.GetComponent[PropertyComponent](oEnt, comps, CompProperty); okPr {
					if pr.CityID != 0 && pr.CityID == pc.BirthCityID {
						ownedHometownPrp++
					}
				}
			case kernel.KindItem:
				if _, okB, _ := kernel.GetComponent[BondHoldingComponent](oEnt, comps, CompBond); okB {
					ownedBondsOrCDs++
					totalFinancial++
				} else if _, okD, _ := kernel.GetComponent[DepositComponent](oEnt, comps, CompDeposit); okD {
					ownedBondsOrCDs++
					totalFinancial++
				} else if it, okI, _ := kernel.GetComponent[ItemComponent](oEnt, comps, CompItem); okI {
					if it.Slot == "art_collection" || it.Slot == "yacht" || it.Slot == "watch" || it.Slot == "jewelry" || it.Slot == "supercar" || it.Slot == "private_jet" {
						ownedLuxuryItems++
					}
				}
			default:
			}
		}
	}

	// Axis 0: Horizon (Rooted <-> Global).
	var l0 float64
	if len(pc.VisitedISO3s) > 1 {
		l0 += math.Min(float64(len(pc.VisitedISO3s)-1)*5.5, 44.0)
	}
	if len(pc.CitizenshipISO3s) > 1 {
		l0 += float64(len(pc.CitizenshipISO3s)-1) * 18.0
	}
	l0 += math.Min(float64(len(pc.B2AchievedLangs))*9.0, 27.0)
	if pc.WHVMonthsAbroad > 0 {
		l0 += 14.0
	}
	if pc.SemesterExchange != nil {
		l0 += 10.0
	}
	for _, deg := range pc.EarnedDegrees {
		if deg.StudyAbroad {
			l0 += 16.0
		}
	}
	l0 += math.Min(float64(len(pc.RecentMoveTicks))*8.0, 24.0)
	if len(pc.CountryStayMonths) > 1 {
		l0 += math.Min(float64(len(pc.CountryStayMonths)-1)*16.0, 48.0)
	}
	if pc.BirthCityID != 0 && pc.ResidenceCityID != 0 && pc.BirthCityID != pc.ResidenceCityID {
		l0 += 14.0
	} else if pc.AgeYears >= 22 && pc.BirthCityID != 0 && pc.ResidenceCityID == pc.BirthCityID {
		l0 -= 14.0
	}
	// Rooted anchors.
	l0 -= math.Min(float64(pc.SettledMonthsInCity)/12.0*2.4, 38.0)
	l0 -= float64(ownedHometownPrp) * 16.0
	if len(pc.HeritageLangIDs) > 0 || pc.HeritageLangPlan != "" {
		l0 -= 8.0
	}
	for _, pcp := range pc.ParentCarePlans {
		if pcp.Mode == ParentCareHandsOn || pcp.Mode == ParentCareSiblingSplit {
			l0 -= 10.0
		}
	}
	if pc.ParentCareMode == ParentCareHandsOn || pc.ParentCareMode == ParentCareSiblingSplit {
		l0 -= 10.0
	}

	// Axis 1: Venture (Steadfast <-> Bold).
	var l1 float64
	l1 += math.Min(float64(ownedBusinesses)*22.0, 55.0)
	l1 += math.Min(float64(len(pc.AngelInvestments))*10.0, 30.0)
	l1 += math.Min(float64(len(pc.LPFundCommitments))*8.0, 24.0)
	l1 += math.Min(float64(len(pc.ActiveSideHustles))*10.0+float64(pc.SideHustleMonths)*0.6, 26.0)
	l1 += math.Min(float64(len(pc.Patents))*12.0+float64(len(pc.Prototypes))*6.0, 32.0)
	if totalFinancial > 0 {
		eqShare := float64(equityHoldings) / float64(totalFinancial)
		l1 += (eqShare - 0.5) * 32.0
	}
	if pc.UnderworldRep > 10 {
		l1 += math.Min(pc.UnderworldRep*0.35, 22.0)
	}
	// Steadfast anchors.
	l1 -= math.Min(float64(ownedBondsOrCDs)*10.0, 32.0)
	l1 -= math.Min(float64(len(pc.RetirementAccounts))*9.0, 27.0)
	if pc.UnionActive {
		l1 -= 14.0
	}
	if car, okC, _ := kernel.GetComponent[CareerComponent](ent, comps, CompCareer); okC {
		if car.TenureMonths >= 36 {
			l1 -= math.Min(float64(car.TenureMonths-24)/12.0*3.5, 28.0)
		}
	}
	if pc.LifestyleTier == LifestyleFrugal || pc.LifestyleTier == LifestyleModest {
		l1 -= 6.0
	}

	// Axis 2: Devotion (Kinship <-> Ambition).
	var l2 float64
	peakRung := 0
	totalWorkMo := 0
	if car, okC, _ := kernel.GetComponent[CareerComponent](ent, comps, CompCareer); okC {
		if car.Rung > peakRung {
			peakRung = car.Rung
		}
		totalWorkMo += car.TenureMonths
	}
	for _, exp := range pc.CareerHistory {
		if exp.PeakRung > peakRung {
			peakRung = exp.PeakRung
		}
		totalWorkMo += exp.TotalMonths
	}
	l2 += float64(peakRung) * 9.5
	if pc.CivicOffice != nil {
		l2 += float64(pc.CivicOffice.Rung+1) * 11.0
	}
	if pc.SportsProfile != nil && (pc.SportsProfile.Active || pc.SportsProfile.ChampionshipTitles > 0) {
		l2 += 14.0 + math.Min(float64(pc.SportsProfile.ChampionshipTitles)*6.0, 18.0)
	}
	if pc.IdolCareer != nil && pc.IdolCareer.Active {
		l2 += 14.0
	}
	if pc.Symphony != nil && pc.Symphony.Active {
		l2 += 14.0
	}
	degCount := len(pc.EarnedDegrees)
	if len(pc.Degrees) > degCount {
		degCount = len(pc.Degrees)
	}
	l2 += math.Min(float64(degCount)*10.0, 30.0)
	l2 += math.Min(float64(pc.PublicationsCount)*4.0+float64(len(pc.Patents))*8.0+float64(pc.HIndex)*2.5, 28.0)
	if pc.BandwidthUsed >= 85 {
		l2 += 10.0
	}
	l2 += math.Min(float64(totalWorkMo)/12.0*1.4, 24.0)
	// Kinship anchors.
	if ws.Graph != nil {
		kinScore := 0.0
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelChild, kernel.RelParent, kernel.RelSibling} {
			for _, edge := range ws.Graph.Outgoing(personID, rk) {
				if o := ws.Entities.Get(edge.OtherEnd(personID)); o != nil && o.Alive && edge.Strength >= 40 {
					w := 0.14
					if rk == kernel.RelChild || rk == kernel.RelSpouse || rk == kernel.RelCivilPartner {
						w = 0.24
					}
					kinScore += (edge.Strength - 30.0) * w
				}
			}
		}
		l2 -= math.Min(kinScore, 62.0)
	}
	if pc.ChildDev != nil || pc.ParentalLeaveUntilTick > 0 {
		l2 -= 14.0
	}
	if len(pc.ParentCarePlans) > 0 || pc.ParentCareMode != "" {
		l2 -= 12.0
	}
	l2 -= math.Min(float64(len(pc.Remittances))*10.0+float64(len(pc.SponsoredRelatives))*10.0, 28.0)
	for _, tf := range pc.TrustFunds {
		if tf.Kind == TrustKindChildTrust {
			l2 -= 8.0
		}
	}

	// Axis 3: Purpose (Material <-> Civic-Creative).
	var l3 float64
	if pc.TotalCharityDonatedUSD > 0 {
		// Log-scaled charity contribution so late-game billionaires don't explode or dominate linearly.
		l3 += math.Min(math.Log10(1.0+float64(pc.TotalCharityDonatedUSD)/100.0)*8.0, 36.0)
	}
	l3 += math.Min(float64(pc.CharityDonationCount)*3.5, 18.0)
	if pc.Foundation != nil {
		l3 += 20.0
	}
	if pc.FoundationChairRole {
		l3 += 10.0
	}
	if cr, okCr, _ := kernel.GetComponent[CreativeStudioComponent](ent, comps, CompCreative); okCr {
		l3 += math.Min(float64(len(cr.Catalog))*9.0, 36.0)
		awards := 0
		for _, w := range cr.Catalog {
			if w.AwardTier != "" && w.AwardTier != "none" {
				awards++
			}
		}
		l3 += math.Min(float64(awards)*10.0, 24.0)
	}
	if pc.CivicOffice != nil {
		l3 += 18.0
	}
	l3 += math.Min(float64(pc.VotesCastCount)*2.5+float64(pc.BloodDonationsCount)*3.0, 18.0)
	if hob, okH, _ := kernel.GetComponent[HobbiesComponent](ent, comps, CompHobbies); okH {
		for _, hr := range hob.Hobbies {
			if hr.Active && (hr.Domain == HobbyDomainArts || hr.Discipline == HobbyVolunteering || hr.Discipline == HobbyGardening) {
				l3 += 8.0
			}
		}
	}
	if pc.ChildhoodActivity == "volunteer" || pc.ChildhoodActivity == "arts" {
		l3 += 8.0
	}
	if pc.RetirementPursuit == "civic_volunteering" || pc.RetirementPursuit == "mentoring" || pc.RetirementPursuit == "memoir_craft" {
		l3 += 12.0
	}
	// Material anchors (log-scaled NW/PPP so ultra-wealth saturates smoothly).
	switch pc.LifestyleTier {
	case LifestyleComfortable:
		l3 -= 6.0
	case LifestyleLuxury:
		l3 -= 22.0
	case LifestyleUltra:
		l3 -= 36.0
	}
	nwUSD := EstimateNetWorthUSD(ws, comps, personID)
	if nwUSD > 5_000_000 { // > $50k
		nwDollars := float64(nwUSD) / 100.0
		l3 -= math.Min(math.Log10(nwDollars/50_000.0)*11.0, 34.0)
	}
	if pc.FamilyOfficeID != 0 {
		l3 -= 18.0
	}
	if pc.OffshoreBalanceUSD > 0 {
		l3 -= 18.0
	}
	l3 -= math.Min(float64(ownedLuxuryItems)*7.0+float64(max(ownedTotalProps-1, 0))*5.0, 26.0)

	lived := [4]float64{l0, l1, l2, l3}
	tau := [4]float64{48.0, 48.0, 52.0, 50.0}

	var out [4]int8
	for i := 0; i < 4; i++ {
		z := (1.0-alpha)*prior[i] + alpha*lived[i]
		out[i] = clampTypologyInt8(100.0 * math.Tanh(z/tau[i]))
	}
	if out == ([4]int8{}) {
		out[AxisHorizon] = 1
	}
	return out
}

// ApplyAnnualNPCTypologyDrift applies bounded deterministic annual ±1..3 drift to an NPC's typology
// based on their life trajectory (relocation, career rung, family, lifestyle, retirement).
func ApplyAnnualNPCTypologyDrift(ws *kernel.WorldState, ent *kernel.Entity, pc *PersonComponent, car CareerComponent, hasCar bool) {
	if ws == nil || ent == nil || pc == nil {
		return
	}
	EnsurePersonTypology(pc)
	var delta [4]int

	// Horizon drift: living away from birth city tilts Global; settled tenure tilts Rooted.
	if pc.BirthCityID != 0 && pc.ResidenceCityID != 0 && pc.BirthCityID != pc.ResidenceCityID {
		delta[AxisHorizon] += 2
	} else if pc.AgeYears >= 24 {
		delta[AxisHorizon] -= 1
	}

	// Venture drift: high career mobility/youth/ambitious traits vs retirement/long tenure.
	if pc.Retired || (hasCar && car.TenureMonths >= 72) {
		delta[AxisVenture] -= 2
	} else if slices.Contains(pc.Traits, "ambitious") || slices.Contains(pc.Traits, "curious") {
		delta[AxisVenture] += 2
	} else if slices.Contains(pc.Traits, "frugal") || slices.Contains(pc.Traits, "practical") {
		delta[AxisVenture] -= 1
	}

	// Devotion drift: high career rung tilts Ambition; living children/spouse tilt Kinship.
	kids := 0
	hasSpouse := false
	if ws.Graph != nil {
		for _, e := range ws.Graph.Outgoing(ent.ID, kernel.RelChild) {
			if c := ws.Entities.Get(e.To); c != nil && c.Alive {
				kids++
			}
		}
		for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
			if len(ws.Graph.Outgoing(ent.ID, rk)) > 0 {
				hasSpouse = true
			}
		}
	}
	if hasCar && car.Rung >= 3 && kids == 0 {
		delta[AxisDevotion] += 2
	} else if kids >= 1 || hasSpouse {
		delta[AxisDevotion] -= min(kids+1, 3)
	}

	// Purpose drift: luxury lifestyle tilts Material; empathetic/creative/retired tilts Civic-Creative.
	if pc.LifestyleTier == LifestyleLuxury || pc.LifestyleTier == LifestyleUltra {
		delta[AxisPurpose] -= 2
	} else if slices.Contains(pc.Traits, "empathetic") || slices.Contains(pc.Traits, "creative") || pc.Retired {
		delta[AxisPurpose] += 1
	}

	for i := 0; i < 4; i++ {
		d := delta[i]
		if d > 3 {
			d = 3
		} else if d < -3 {
			d = -3
		}
		next := int(pc.Typology[i]) + d
		if next > 100 {
			next = 100
		} else if next < -100 {
			next = -100
		}
		pc.Typology[i] = int8(next)
	}
	if pc.Typology == ([4]int8{}) {
		pc.Typology[AxisHorizon] = 1
	}
}

// TypologyCompatibilityDelta implements Factor 8 of ComputeCompatibility, strictly bounded in [-12, +12]:
// alignment across Horizon, Devotion, and Purpose + mild Venture complementarity
// (|Δs_1| in [15,45] -> +4, extremes >75 -> -6).
func TypologyCompatibilityDelta(a, b [4]int8) float64 {
	alignAxes := [3]int{AxisHorizon, AxisDevotion, AxisPurpose}
	alignSum := 0.0
	for _, idx := range alignAxes {
		diff := math.Abs(float64(a[idx]) - float64(b[idx])) // 0..200
		// diff=0 -> +2.67, diff=100 -> 0, diff=200 -> -2.67 => sum in [-8, +8].
		alignSum += ((100.0 - diff) / 100.0) * (8.0 / 3.0)
	}
	vDiff := math.Abs(float64(a[AxisVenture]) - float64(b[AxisVenture]))
	var ventureDelta float64
	switch {
	case vDiff >= 15 && vDiff <= 45:
		ventureDelta = 4.0
	case vDiff > 75:
		ventureDelta = -6.0
	case vDiff < 15:
		ventureDelta = 1.5
	default:
		// Smooth linear bridge over (45, 75]: +2.0 down to -4.0.
		t := (vDiff - 45.0) / 30.0
		ventureDelta = 2.0 - 6.0*t
	}
	total := math.Round((alignSum+ventureDelta)*10.0) / 10.0
	if total > 12.0 {
		return 12.0
	}
	if total < -12.0 {
		return -12.0
	}
	return total
}

// NPCDecisionModulators exposes bounded behavioral typology multipliers for autonomous NPC choices.
type NPCDecisionModulators struct {
	DomesticRelocSplit float64 // [0.35, 0.92]: share of relocations staying domestic vs moving abroad
	RelocHazardMult    float64 // [0.60, 1.55]: overall relocation probability multiplier
	VentureInviteMult  float64 // [0.55, 1.65]: startup/co-invest invite probability multiplier
	BondConservatism   float64 // [0.60, 1.50]: bond/savings preference multiplier
	CoResidenceBias    float64 // [-0.25, +0.30]: adult-child elder co-residence vs paid-aide bias
	PurposeCivicBias   float64 // [0.0, 1.0]: civic/philanthropic/creative NPC chronicle tendency
}

// ComputeNPCDecisionModulators derives bounded autonomous decision parameters from an NPC's typology.
func ComputeNPCDecisionModulators(typ [4]int8) NPCDecisionModulators {
	h := float64(typ[AxisHorizon]) / 100.0  // [-1, +1]
	v := float64(typ[AxisVenture]) / 100.0  // [-1, +1]
	d := float64(typ[AxisDevotion]) / 100.0 // [-1, +1]
	p := float64(typ[AxisPurpose]) / 100.0  // [-1, +1]

	// Horizon: Rooted (-1) -> 0.92 domestic split, Global (+1) -> 0.35 domestic split.
	domSplit := 0.635 - 0.285*h
	if domSplit < 0.35 {
		domSplit = 0.35
	} else if domSplit > 0.92 {
		domSplit = 0.92
	}
	relocMult := 1.075 + 0.475*h
	if relocMult < 0.60 {
		relocMult = 0.60
	} else if relocMult > 1.55 {
		relocMult = 1.55
	}

	// Venture: Bold (+1) -> 1.65x venture invite, Steadfast (-1) -> 0.55x.
	ventMult := 1.10 + 0.55*v
	if ventMult < 0.55 {
		ventMult = 0.55
	} else if ventMult > 1.65 {
		ventMult = 1.65
	}
	bondCons := 1.05 - 0.45*v

	// Devotion (Kinship < 0) + Horizon (Rooted < 0) boost elder co-residence preference.
	coRes := (-d)*0.18 + (-h)*0.12
	if coRes < -0.25 {
		coRes = -0.25
	} else if coRes > 0.30 {
		coRes = 0.30
	}

	// Purpose (Civic-Creative > 0) drives civic/philanthropic/creative chronicles.
	civicBias := (p + 1.0) * 0.5
	if civicBias < 0 {
		civicBias = 0
	} else if civicBias > 1 {
		civicBias = 1
	}

	return NPCDecisionModulators{
		DomesticRelocSplit: domSplit,
		RelocHazardMult:    relocMult,
		VentureInviteMult:  ventMult,
		BondConservatism:   bondCons,
		CoResidenceBias:    coRes,
		PurposeCivicBias:   civicBias,
	}
}

// TypologyFogTier returns the progressive Fog-of-Discovery tier (0..3) for surfacing an NPC's typology:
//
//	0: hidden (<25 strength)
//	1: 1 dominant axis hint (strength >= 25)
//	2: 2 strongest axes + compact badge/silhouette (strength >= 50)
//	3: full 4 axes, archetype name, and generative emblem (strength >= 70 or active actor)
func TypologyFogTier(relStrength float64, isActiveActor, isImmediateFamily bool) int {
	if isActiveActor {
		return 3
	}
	if relStrength >= 70 {
		return 3
	}
	if relStrength >= 50 || (isImmediateFamily && relStrength >= 40) {
		return 2
	}
	if relStrength >= 25 || isImmediateFamily {
		return 1
	}
	return 0
}

// DominantAxisIndex returns the axis index (0..3) with maximum absolute magnitude (tie-broken by index).
func DominantAxisIndex(v [4]int8) int {
	bestIdx := 0
	bestMag := -1
	for i := 0; i < 4; i++ {
		m := int(v[i])
		if m < 0 {
			m = -m
		}
		if m > bestMag {
			bestMag = m
			bestIdx = i
		}
	}
	return bestIdx
}

// GenerationalContrastAxis returns the first axis index (0..3) where |parent[i] - child[i]| >= 85
// (the "Apple & Tree" generational contrast threshold at ages 16..28), or -1 if none.
func GenerationalContrastAxis(parentTyp, childTyp [4]int8) int {
	bestIdx := -1
	bestDiff := 84
	for i := 0; i < 4; i++ {
		d := int(parentTyp[i]) - int(childTyp[i])
		if d < 0 {
			d = -d
		}
		if d >= 85 && d > bestDiff {
			bestDiff = d
			bestIdx = i
		}
	}
	return bestIdx
}

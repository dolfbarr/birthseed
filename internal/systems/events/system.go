package events

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statHealth      kernel.StatID = "core:stat:health"
	statStress      kernel.StatID = "core:stat:stress"
	statEducation   kernel.StatID = "core:stat:education"
	statReputation  kernel.StatID = "core:stat:reputation"
	statCreditScore kernel.StatID = "core:stat:credit_score"

	autoPilotGuardStoryletID = "autopilot_guardrail"

	globalNarrativeCooldownKey = "__global_narrative"
)

// System is the Focus-only QBN Storylet Director and 12m Auto-Pilot Guardrail watcher.
// It evaluates pack storylets exclusively for ActiveActorID, emitting at most one blocking
// critical PendingInterrupt per tick (always with >= 1 free unblocked choice) or ambient chronicle notes.
type System struct {
	storylets []modern.StoryletDef
}

func New(storylets []modern.StoryletDef) *System {
	cp := slices.Clone(storylets)
	slices.SortFunc(cp, func(a, b modern.StoryletDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return &System{storylets: cp}
}

func (*System) Name() string        { return "events" }
func (*System) Phase() kernel.Phase { return kernel.PhaseEvents }

type storyletEvalCtx struct {
	age                 int
	stress              float64
	health              float64
	education           float64
	reputation          float64
	residencyMonths     int
	nwUSD               kernel.Amount
	isBankrupt          bool
	isEmployed          bool
	careerRung          int
	isBusinessOwner     bool
	isStudent           bool
	enrolledSchool      bool
	enrolledDegree      bool
	retired             bool
	incarcerated        bool
	married             bool
	firedOneShots       []string
	ownedItems          map[string]bool
	actorTags           map[string]bool
	activeCredTags      []string
	congenital          []string
	badCompanyLevel     int
	truancyScore        float64
	partnerStages       map[string]bool
	maxRelStrain        float64
	hasLDR              bool
	petCount            int
	activeHobbyCount    int
	hasPartnerOrDating  bool
	ownsPrimaryHome     bool
	hasVehicleOrTransit bool
	housingMode         string
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !ok {
		return nil
	}

	stress := actor.BaseStats[statStress]
	health := actor.BaseStats[statHealth]
	nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, actor.ID)

	// 1. 12m Auto-Pilot Guardrail: pause cleanly before burnout, medical collapse, or debt spiral
	// when legacy manual guardrails are armed without full Whole-Character Autopilot active.
	if ws.Clock.Cadence == kernel.CadenceYearly && pc.AutoPilotGuardrails && !pc.Autopilot.Enabled {
		if ws.StoryletCooldowns[autoPilotGuardStoryletID] <= ws.Clock.Tick {
			cashUSD := modern.ComputeLiquidUSD(ws, actor.ID)
			hasArrears := false
			for _, c := range ws.Contracts.ActiveOutflows() {
				if c.Payer == actor.ID && c.ArrearsAmount > 0 {
					hasArrears = true
					break
				}
			}
			if stress >= 85 || health <= 30 || (cashUSD == 0 && hasArrears) {
				ws.StoryletCooldowns[autoPilotGuardStoryletID] = ws.Clock.Tick + 6
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", autoPilotGuardStoryletID, ws.Clock.Tick),
					StoryletID: autoPilotGuardStoryletID,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhaseEvents),
					EventSeq:   ws.NextEventSeq(),
					Title:      kernel.NewTextRef("modern.story.autopilot_guard.title", nil),
					Body:       kernel.NewTextRef("modern.story.autopilot_guard.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "ack", Label: kernel.NewTextRef("modern.story.autopilot_guard.choice_resume", nil)},
					},
				})
				return nil
			}
		}
	}

	// 2. Focus-only QBN evaluation in sorted ID order (at most 1 critical interrupt per tick,
	// with preset-modulated wave pacing gap between non-crisis/non-health narrative modals).
	sc := modern.StorytellerConfigFor(ws.StorytellerPreset)
	evalCtx := buildEvalCtx(ctx, actor, pc, stress, health, nwUSD)

	criticalFired := false
	for _, st := range s.storylets {
		if st.ManualTrigger {
			continue
		}
		if st.ID == "tax_audit_notice" && (pc.TaxRetainerActive || actor.Tags["retained_counsel"]) {
			continue
		}
		if ws.StoryletCooldowns[st.ID] > ws.Clock.Tick {
			continue
		}
		if !matchesStorylet(st, evalCtx) {
			continue
		}
		if st.Critical && criticalFired {
			continue
		}
		if st.Critical && !isCrisisOrHealthStorylet(st) && ws.StoryletCooldowns[globalNarrativeCooldownKey] > ws.Clock.Tick {
			continue
		}
		weight := st.Weight
		if weight <= 0 {
			weight = 0.25
		}
		weight *= sc.StoryletWeightMult
		if st.ID == "youth_peer_smoke_drink" && evalCtx.badCompanyLevel >= 1 {
			weight *= 2.5
		}
		if !st.Critical && ws.RNG.Float64() >= weight*0.12 {
			continue
		}
		if st.Critical && ws.RNG.Float64() >= weight {
			continue
		}

		cooldown := st.CooldownTicks
		if cooldown <= 0 {
			cooldown = 12
		}
		scaledCD := kernel.Tick(math.Round(float64(cooldown) * sc.StoryletCooldownMult))
		if scaledCD < 1 {
			scaledCD = 1
		}
		ws.StoryletCooldowns[st.ID] = ws.Clock.Tick + scaledCD

		if st.OneShot && !slices.Contains(pc.FiredOneShotStorylets, st.ID) {
			pc.FiredOneShotStorylets = append(pc.FiredOneShotStorylets, st.ID)
			evalCtx.firedOneShots = pc.FiredOneShotStorylets
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}

		if st.Critical {
			if !isCrisisOrHealthStorylet(st) {
				ws.StoryletCooldowns[globalNarrativeCooldownKey] = ws.Clock.Tick + sc.NarrativeGapTicks
			}
			choices := make([]kernel.InterruptChoice, 0, len(st.Choices))
			for _, ch := range st.Choices {
				choices = append(choices, kernel.InterruptChoice{
					ID:    ch.ID,
					Label: kernel.NewTextRef(ch.LabelKey, nil),
				})
			}
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", st.ID, ws.Clock.Tick),
				StoryletID: st.ID,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhaseEvents),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef(st.TitleKey, nil),
				Body:       kernel.NewTextRef(st.BodyKey, nil),
				Choices:    choices,
			})
			criticalFired = true
		} else {
			// Ambient storylet resolves immediately via its first choice and logs to Chronicle.
			if len(st.Choices) > 0 {
				ch := st.Choices[0]
				applyAmbientChoice(ctx, actor, &pc, ch)
			}
			ctx.RecordChronicle(st.Category, kernel.NewTextRef("modern.chron.storylet", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(st.TitleKey, nil)),
			}), nil)
		}
	}

	// 3. World-reflects-character reactive events tied directly to the protagonist's home country, city, and sector.
	emitCharacterWorldEvents(ctx, actor, pc)
	return nil
}

func buildEvalCtx(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, stress, health float64, nwUSD kernel.Amount) storyletEvalCtx {
	ws := ctx.State
	isBizOwner := false
	ownsPrimaryHome := false
	ownedItems := make(map[string]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindBusiness, kernel.KindFirm:
			isBizOwner = true
		case kernel.KindProperty:
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); okP && prop.IsPrimary {
				ownsPrimaryHome = true
			}
		case kernel.KindItem:
			if ic, hasIC, _ := kernel.GetComponent[modern.ItemComponent](target, ctx.Components, modern.CompItem); hasIC && ic.DefID != "" && ic.IsActivePaid() {
				ownedItems[ic.DefID] = true
			}
		default:
		}
	}
	hasCareer := false
	careerRung := 0
	var carPtr *modern.CareerComponent
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		hasCareer = true
		careerRung = car.Rung
		carPtr = &car
	}
	married := false
	hasPartnerOrDating := false
	partnerStages := make(map[string]bool)
	maxStrain := 0.0
	hasLDR := false
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			if sp := ws.Entities.Get(edge.OtherEnd(actor.ID)); sp != nil && sp.Alive {
				st := modern.RelationStage(edge)
				if st != "" {
					partnerStages[st] = true
				}
				if st != modern.StageDivorced && st != modern.StageWidowed && st != modern.StageBrokenUp {
					hasPartnerOrDating = true
				}
				if (k == kernel.RelSpouse || k == kernel.RelCivilPartner) && st != modern.StageDivorced && st != modern.StageWidowed {
					married = true
				}
				if edge.Meta[modern.MetaStrain] > maxStrain {
					maxStrain = edge.Meta[modern.MetaStrain]
				}
				if spc, okSP, _ := kernel.GetComponent[modern.PersonComponent](sp, ctx.Components, modern.CompPerson); okSP && spc.ResidenceCityID != pc.ResidenceCityID {
					hasLDR = true
				}
			}
		}
	}
	if socProf, okSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial); okSoc && socProf.DatingProfile.Active {
		hasPartnerOrDating = true
	}
	enrolledSchool := pc.AgeYears >= 6 && pc.AgeYears < 18 &&
		(pc.SchoolStatus == modern.SchoolStatusEnrolled || pc.SchoolStatus == modern.SchoolStatusNightSchool)
	enrolledDegree := pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0
	var iso3 string
	var cityPtr *modern.CityComponent
	var ccPtr *modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
			iso3 = cc.ISO3
			ccPtr = &cc
		}
	}
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
			cityPtr = &ci
		}
	}
	agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, cityPtr, ccPtr, &pc, carPtr)
	var badCo, petCount int
	var truancy float64
	if hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth); hasHC {
		badCo = hc.YouthConduct.BadCompanyLevel
		truancy = hc.YouthConduct.TruancyScore
		petCount = len(hc.Pets)
	}
	activeHobbyCount := 0
	if hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies); hasHob {
		for _, hr := range hob.Hobbies {
			if hr.Active {
				activeHobbyCount++
			}
		}
	}
	return storyletEvalCtx{
		age:                 pc.AgeYears,
		stress:              stress,
		health:              health,
		education:           actor.BaseStats[statEducation],
		reputation:          actor.BaseStats[statReputation],
		residencyMonths:     pc.ResidencyMonths,
		nwUSD:               nwUSD,
		isBankrupt:          ws.Clock.Tick < pc.BankruptUntilTick,
		isEmployed:          hasCareer || isBizOwner,
		careerRung:          careerRung,
		isBusinessOwner:     isBizOwner,
		enrolledSchool:      enrolledSchool,
		enrolledDegree:      enrolledDegree,
		isStudent:           enrolledSchool || enrolledDegree,
		retired:             pc.Retired,
		incarcerated:        pc.LegalStatus == modern.LegalStatusIncarcerated,
		married:             married,
		firedOneShots:       pc.FiredOneShotStorylets,
		ownedItems:          ownedItems,
		actorTags:           actor.Tags,
		activeCredTags:      modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, actor, iso3),
		congenital:          pc.CongenitalTraits,
		badCompanyLevel:     badCo,
		truancyScore:        truancy,
		partnerStages:       partnerStages,
		maxRelStrain:        maxStrain,
		hasLDR:              hasLDR,
		petCount:            petCount,
		activeHobbyCount:    activeHobbyCount,
		hasPartnerOrDating:  hasPartnerOrDating,
		ownsPrimaryHome:     ownsPrimaryHome,
		hasVehicleOrTransit: agg.HasVehicle || agg.HasActiveCommute || agg.HasTransitPass,
		housingMode:         pc.HousingMode,
	}
}

func emitCharacterWorldEvents(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent) {
	ws := ctx.State
	if ws.Clock.Tick == 0 || ws.Clock.Tick%3 != 0 || pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return
	}
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if countryEnt == nil {
		return
	}
	gdp := countryEnt.BaseStats["modern:stat:gdp_growth"]
	cpi := countryEnt.BaseStats["modern:stat:inflation"]

	// A. Home-country inflation squeeze felt directly in your city.
	if cpi >= 0.075 && ws.StoryletCooldowns["world_inflation_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_inflation_hit"] = ws.Clock.Tick + 18
		actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+2.0, 0, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_inflation_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
			"Pct":     kernel.StrParam(fmt.Sprintf("%.1f", cpi*100)),
		}), nil)
		return
	}

	// B. Home-country economic boom (active workers/owners) or slowdown affecting your city.
	isWorkerOrOwner := isActorEmployedOrBusinessOwner(ctx, actor)
	if gdp >= 0.038 && !pc.Retired && isWorkerOrOwner && ws.StoryletCooldowns["world_boom_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_boom_hit"] = ws.Clock.Tick + 24
		repGain := modern.ApplySoftCapGain(
			actor.BaseStats[statReputation],
			2.0,
			modern.SocialRateMult(pc.Innate, pc.CongenitalTraits),
			modern.SoftCapFor(pc.Innate.Normalized().Charisma),
		)
		actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+repGain, -100, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_boom_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
		}), nil)
		return
	}
	if gdp <= -0.005 && ws.StoryletCooldowns["world_recession_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_recession_hit"] = ws.Clock.Tick + 24
		actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+2.5, 0, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_recession_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
		}), nil)
		return
	}

	// C. Structural tech wave matching your job's or owned business's sector.
	if ws.StoryletCooldowns["world_tech_hit"] > ws.Clock.Tick || pc.Retired {
		return
	}
	var actorSector string
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		actorSector = car.SectorID
	}
	if actorSector == "" {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if target := ws.Entities.Get(edge.To); target != nil && target.Alive && target.Kind == kernel.KindBusiness {
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); ok && fc.SectorID != "" {
					actorSector = fc.SectorID
					break
				}
			}
		}
	}
	if actorSector == "" {
		return
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](pEnt, ctx.Components, modern.CompTechWaves)
		if !ok {
			continue
		}
		for _, w := range tw.Waves {
			if w.Phase != modern.WavePhaseBoom {
				continue
			}
			if w.BoostSectorID == actorSector {
				ws.StoryletCooldowns["world_tech_hit"] = ws.Clock.Tick + 24
				repGain := modern.ApplySoftCapGain(
					actor.BaseStats[statReputation],
					3.0,
					modern.SocialRateMult(pc.Innate, pc.CongenitalTraits),
					modern.SoftCapFor(pc.Innate.Normalized().Charisma),
				)
				actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+repGain, -100, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_tech_tailwind", map[string]kernel.ParamValue{
					"Wave":   kernel.RefParam(kernel.NewTextRef("modern.techwave."+w.ID, nil)),
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+actorSector, nil)),
					"City":   kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
				return
			}
			if w.DisruptSectorID == actorSector {
				ws.StoryletCooldowns["world_tech_hit"] = ws.Clock.Tick + 24
				eduGain := modern.ApplySoftCapGain(
					actor.BaseStats[statEducation],
					2.0,
					modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
					modern.SoftCapFor(pc.Innate.Normalized().Intellect),
				)
				actor.BaseStats[statEducation] = clamp(actor.BaseStats[statEducation]+eduGain, 0, 100)
				actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+1.5, 0, 100)
				ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_tech_disrupt", map[string]kernel.ParamValue{
					"Wave":   kernel.RefParam(kernel.NewTextRef("modern.techwave."+w.ID, nil)),
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+actorSector, nil)),
					"City":   kernel.EntityParam(pc.ResidenceCityID),
				}), nil)
				return
			}
		}
	}
}

func isCrisisOrHealthStorylet(st modern.StoryletDef) bool {
	if strings.HasPrefix(st.ID, "desire_") {
		return false
	}
	return st.Category == "health" || st.RequireBankrupt || st.MinStress > 0 || st.MaxHealth > 0 || st.MinNetWorthUSD > 0
}

func isActorEmployedOrBusinessOwner(ctx *kernel.TickContext, actor *kernel.Entity) bool {
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		return true
	}
	for _, edge := range ctx.State.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if target := ctx.State.Entities.Get(edge.To); target != nil && target.Alive &&
			(target.Kind == kernel.KindBusiness || target.Kind == kernel.KindFirm) {
			return true
		}
	}
	return false
}

func matchesStorylet(st modern.StoryletDef, c storyletEvalCtx) bool {
	if st.ManualTrigger {
		return false
	}
	if st.OneShot && slices.Contains(c.firedOneShots, st.ID) {
		return false
	}
	if st.ID == "youth_shoplift_dare" && c.badCompanyLevel < 1 && c.truancyScore < 35 {
		return false
	}
	if !st.AllowIncarcerated && c.incarcerated {
		return false
	}
	if !st.AllowRetired && c.retired {
		return false
	}
	if st.MinAge > 0 && c.age < st.MinAge {
		return false
	}
	if st.MaxAge > 0 && c.age > st.MaxAge {
		return false
	}
	if st.MinStress > 0 && c.stress < st.MinStress {
		return false
	}
	if st.MaxHealth > 0 && c.health > st.MaxHealth {
		return false
	}
	if st.MinEducation > 0 && c.education < st.MinEducation {
		return false
	}
	if st.MaxEducation > 0 && c.education > st.MaxEducation {
		return false
	}
	if st.MinReputation != 0 && c.reputation < st.MinReputation {
		return false
	}
	if st.MinResidencyMonths > 0 && c.residencyMonths < st.MinResidencyMonths {
		return false
	}
	if st.MinNetWorthUSD > 0 && c.nwUSD < st.MinNetWorthUSD {
		return false
	}
	if st.RequireBankrupt && !c.isBankrupt {
		return false
	}
	if st.RequireNotBankrupt && c.isBankrupt {
		return false
	}
	if st.RequireNoPets && c.petCount > 0 {
		return false
	}
	if st.RequireNoHobbies && c.activeHobbyCount > 0 {
		return false
	}
	if st.RequireNoPartner && c.hasPartnerOrDating {
		return false
	}
	if st.RequireNotOwnsPrimaryHome && c.ownsPrimaryHome {
		return false
	}
	if st.RequireNoVehicle && c.hasVehicleOrTransit {
		return false
	}
	if len(st.RequireHousingModes) > 0 && !slices.Contains(st.RequireHousingModes, c.housingMode) {
		return false
	}
	if st.RequireEmployed && !c.isEmployed {
		return false
	}
	if st.RequireBusinessOwner && !c.isBusinessOwner {
		return false
	}
	if st.MinCareerRung > 0 && c.careerRung < st.MinCareerRung {
		return false
	}
	if st.MaxCareerRung > 0 && c.careerRung > st.MaxCareerRung {
		return false
	}
	if st.RequireNotStudent && c.isStudent {
		return false
	}
	if st.RequireEnrolledSchool && !c.enrolledSchool {
		return false
	}
	if st.RequireEnrolledDegree && !c.enrolledDegree {
		return false
	}
	switch st.RequireMaritalStatus {
	case "single":
		if c.married {
			return false
		}
	case "married":
		if !c.married {
			return false
		}
	}
	if st.RequirePartnerStage != "" && !c.partnerStages[st.RequirePartnerStage] {
		return false
	}
	if st.MinRelStrain > 0 && c.maxRelStrain < st.MinRelStrain {
		return false
	}
	if st.RequireLDR && !c.hasLDR {
		return false
	}
	for _, blocked := range st.BlocksCongenitalTraits {
		if modern.HasTrait(c.congenital, blocked) {
			return false
		}
	}
	if len(st.RequiredOwnedItems) > 0 {
		matchedItem := false
		for _, req := range st.RequiredOwnedItems {
			if c.ownedItems[req] || slices.Contains(c.activeCredTags, req) {
				matchedItem = true
				break
			}
		}
		if !matchedItem {
			return false
		}
	}
	for _, reqTag := range st.RequiredTags {
		hasTag := (c.actorTags != nil && c.actorTags[reqTag]) || slices.Contains(c.activeCredTags, reqTag)
		if !hasTag {
			return false
		}
	}
	return true
}

func applyAmbientChoice(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, ch modern.StoryletChoiceDef) {
	ws := ctx.State
	stressDelta := modern.EffectiveChoiceStressDelta(ch.StressDelta, pc.Traits, ch.TraitAffinity, ch.TraitConflict)
	eduDelta := ch.EducationDelta
	if eduDelta > 0 {
		eduDelta = modern.ApplySoftCapGain(
			actor.BaseStats[statEducation],
			eduDelta,
			modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
			modern.SoftCapFor(pc.Innate.Normalized().Intellect),
		)
	}
	repDelta := ch.ReputationDelta
	if repDelta > 0 {
		repDelta = modern.ApplySoftCapGain(
			actor.BaseStats[statReputation],
			repDelta,
			modern.SocialRateMult(pc.Innate, pc.CongenitalTraits),
			modern.SoftCapFor(pc.Innate.Normalized().Charisma),
		)
	}

	actor.BaseStats[statStress] = clamp(actor.BaseStats[statStress]+stressDelta, 0, 100)
	actor.BaseStats[statHealth] = clamp(actor.BaseStats[statHealth]+ch.HealthDelta, 0, 100)
	actor.BaseStats[statEducation] = clamp(actor.BaseStats[statEducation]+eduDelta, 0, 100)
	actor.BaseStats[statReputation] = clamp(actor.BaseStats[statReputation]+repDelta, -100, 100)
	actor.BaseStats[statCreditScore] = clamp(actor.BaseStats[statCreditScore]+ch.CreditDelta, 300, 850)

	if ch.GrantTrait != "" && !modern.HasTrait(pc.Traits, ch.GrantTrait) {
		if chance := ch.EffectiveTraitGrantChance(); chance > 0 && ws.RNG.Float64() < chance {
			updated := modern.AddPersonalityTrait(pc.Traits, ch.GrantTrait, 4)
			if modern.HasTrait(updated, ch.GrantTrait) {
				pc.Traits = updated
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *pc)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.trait_gained", map[string]kernel.ParamValue{
					"Trait": kernel.RefParam(kernel.NewTextRef("modern.trait."+ch.GrantTrait, nil)),
				}), nil)
			}
		}
	}

	if ch.CashDeltaUSD > 0 {
		if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
			if cc, ok, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); err == nil && ok && cc.HouseholdPoolID != 0 {
				fx := ws.Ledger.FXRates[cc.Currency]
				if fx <= 0 {
					fx = 1.0
				}
				cpi := cc.CPIIndex
				if cpi <= 0 {
					cpi = 1.0
				}
				amtUSD := modern.ScaledNominalAmount(ch.CashDeltaUSD, cpi, ws.RedenomFactor[cc.Currency])
				amt := kernel.Amount(math.Round(float64(amtUSD) * fx))
				if amt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, amt, "storylet:windfall", true)
				}
			}
		}
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

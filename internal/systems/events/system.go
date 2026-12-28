package events

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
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
	storylets           []modern.StoryletDef
	byID                map[string]modern.StoryletDef
	leaveOutFrightening bool
	contentFilter       string
	seenStorylets       map[string]bool
	ironmanStrictReplay bool
}

// SetContentFilter configures non-serialized classroom-mode suppression of sensitive storylets.
func (s *System) SetContentFilter(mode string) {
	if s != nil {
		if strings.EqualFold(strings.TrimSpace(mode), "classroom") {
			s.contentFilter = "classroom"
		} else {
			s.contentFilter = "standard"
		}
	}
}

// SetLeaveOutFrightening configures non-serialized suppression of distressing storylets independently of classroom mode.
func (s *System) SetLeaveOutFrightening(v bool) {
	if s != nil {
		s.leaveOutFrightening = v
	}
}

// SetSeenStorylets supplies per-device cross-life storylet IDs softly down-weighted outside Ironman/Challenge runs.
func (s *System) SetSeenStorylets(ids []string, ironmanStrict bool) {
	if s == nil {
		return
	}
	s.ironmanStrictReplay = ironmanStrict
	if len(ids) == 0 {
		s.seenStorylets = nil
		return
	}
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" {
			m[id] = true
		}
	}
	s.seenStorylets = m
}

func New(storylets []modern.StoryletDef) *System {
	cp := slices.Clone(storylets)
	slices.SortFunc(cp, func(a, b modern.StoryletDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	byID := make(map[string]modern.StoryletDef, len(cp))
	for _, st := range cp {
		byID[st.ID] = st
	}
	return &System{storylets: cp, byID: byID}
}

func (*System) Name() string        { return "events" }
func (*System) Phase() kernel.Phase { return kernel.PhaseEvents }

type storyletEvalCtx struct {
	age                      int
	stress                   float64
	health                   float64
	education                float64
	reputation               float64
	residencyMonths          int
	nwUSD                    kernel.Amount
	isBankrupt               bool
	isEmployed               bool
	careerRung               int
	careerDefID              string
	trackID                  string
	isBusinessOwner          bool
	isStudent                bool
	enrolledSchool           bool
	enrolledDegree           bool
	retired                  bool
	incarcerated             bool
	conscripted              bool
	married                  bool
	firedOneShots            []string
	ownedItems               map[string]bool
	actorTags                map[string]bool
	activeCredTags           []string
	congenital               []string
	badCompanyLevel          int
	truancyScore             float64
	partnerStages            map[string]bool
	maxRelStrain             float64
	hasLDR                   bool
	petCount                 int
	activeHobbyCount         int
	hasPartnerOrDating       bool
	ownsPrimaryHome          bool
	hasVehicleOrTransit      bool
	housingMode              string
	region                   string
	iso3                     string
	month                    int
	activeMacroShocks        map[string]bool
	inflation                float64
	gdpGrowth                float64
	hasLivingParents         bool
	maxParentAge             int
	hasChildren              bool
	hasMinorChild            bool
	childAges                []int
	elderCareNeed            string
	ownsRentalProperty       bool
	sectorID                 string
	publications             int
	hasCivicOffice           bool
	hasOwnSecret             bool
	ownSecretKinds           map[string]bool
	maxOwnSecretSeverity     float64
	holdsLeverage            bool
	hasActiveNDA             bool
	syndicateRank            int
	activeHobbies            map[string]float64
	acquiredMobilityImpaired bool
	dynastyGen               int
	hasFamilyOffice          bool
	curTick                  kernel.Tick
	memoryAnchors            []modern.MemoryAnchor
	isExpat                  bool
	religionID               string
	heritage                 []modern.HeritageShare
	diasporaNetworks         []string
	stateless                bool
	unregisteredBirth        bool
	isReturningDay           bool
	contentFilter            string
	hasTraditionalLivelihood bool
	hasBilateralFriction     bool
	isMultipleBirth          bool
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
		return err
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
			for _, c := range ws.Contracts.OutflowsForPayer(actor.ID) {
				if c.ArrearsAmount > 0 {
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

	// 1b. Process due delayed storylet chains scheduled by ChainStoryletID (v2.4.0 F5).
	if len(pc.PendingStoryletChains) > 0 && len(ws.PendingInterrupts) == 0 {
		chainEvalCtx := buildEvalCtx(ctx, actor, pc, stress, health, nwUSD)
		chainEvalCtx.contentFilter = s.contentFilter
		remaining := make([]modern.ScheduledStoryletChain, 0, len(pc.PendingStoryletChains))
		var dueSt modern.StoryletDef
		firedDue := false
		changedChains := false
		for _, ch := range pc.PendingStoryletChains {
			if ch.TriggerTick <= ws.Clock.Tick {
				nextSt, ok := s.byID[ch.StoryletID]
				if !ok || !matchesStoryletForChain(nextSt, chainEvalCtx) {
					changedChains = true
					continue
				}
				if !firedDue {
					dueSt = nextSt
					firedDue = true
					changedChains = true
					continue
				}
			}
			remaining = append(remaining, ch)
		}
		if changedChains {
			pc.PendingStoryletChains = remaining
			if firedDue {
				if dueSt.Critical {
					enqueueStoryletDefInterrupt(ws, dueSt)
				} else if len(dueSt.Choices) > 0 {
					applyAmbientChoice(ctx, actor, &pc, dueSt.Choices[0], s.byID)
					ctx.RecordChronicle(dueSt.Category, kernel.NewTextRef(dueSt.BodyKey, nil), nil)
				}
			}
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			if len(ws.PendingInterrupts) > 0 {
				return nil
			}
		}
	}

	// 1c. Capture deterministic passive memory anchors (zero RNG touch).
	if capturePassiveMemoryAnchors(ws, ctx.Components, actor, &pc) {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}

	// 1d. v2.15.0 E5: Environmental haze/outage ticks & deterministic Offline Cohort Peer check-ins (Ages 18/35/60).
	if tickV2150EnvironmentalAndCohortEvents(ctx, actor, &pc) {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}

	// 2. Focus-only QBN evaluation in sorted ID order:
	// - Ambient storylets resolve independently;
	// - Eligible critical storylets compete via weighted probability (preventing alphabetical shadowing),
	//   prioritizing acute crises/health over general narrative beats which respect the global pacing gap.
	sc := modern.StorytellerConfigFor(ws.StorytellerPreset)
	evalCtx := buildEvalCtx(ctx, actor, pc, stress, health, nwUSD)
	evalCtx.contentFilter = s.contentFilter

	type weightedCandidate struct {
		st     modern.StoryletDef
		weight float64
	}
	var emergencyHealthCandidates, crisisCandidates, narrativeCandidates []weightedCandidate
	narrativeGapClear := ws.StoryletCooldowns[globalNarrativeCooldownKey] <= ws.Clock.Tick

	for _, st := range s.storylets {
		if st.ManualTrigger {
			continue
		}
		if s.leaveOutFrightening && st.Frightening {
			continue
		}
		if st.SuppressInClassroom && s.contentFilter == "classroom" {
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
		weight := st.Weight
		if weight <= 0 {
			weight = 0.25
		}
		weight *= sc.StoryletWeightMult
		if !s.ironmanStrictReplay && !st.Critical && len(s.seenStorylets) > 0 && s.seenStorylets[st.ID] {
			weight *= 0.35
		}
		if st.ID == "youth_peer_smoke_drink" && evalCtx.badCompanyLevel >= 1 {
			weight *= 2.5
		}

		tpyEv := ws.Clock.Calendar.TicksPerYear
		if tpyEv <= 0 {
			tpyEv = 12
		}
		isComingOfAgeTick := pc.AgeYears == 18 && int64(ws.Clock.Tick-pc.BirthTick) == 18*tpyEv
		if st.Critical {
			if st.MaxHealth > 0 && !strings.HasPrefix(st.ID, "desire_") {
				emergencyHealthCandidates = append(emergencyHealthCandidates, weightedCandidate{st: st, weight: weight})
			} else if isCrisisOrHealthStorylet(st) {
				crisisCandidates = append(crisisCandidates, weightedCandidate{st: st, weight: weight})
			} else if narrativeGapClear && !isComingOfAgeTick && ws.Clock.Tick > 0 && len(ws.PendingInterrupts) == 0 && pc.PendingCase == nil && pc.LegalStatus != modern.LegalStatusIndicted {
				narrativeCandidates = append(narrativeCandidates, weightedCandidate{st: st, weight: weight})
			}
			continue
		}

		pAmbient := 1.0
		if weight*0.12 < 1.0 {
			pAmbient = modern.AnnualToTickHazard(kernel.Clamp(weight*1.44, 0.01, 0.99), 12)
		}
		if ws.RNG.Float64() >= pAmbient {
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

		// Ambient storylet resolves immediately via its first choice and logs to Chronicle.
		if len(st.Choices) > 0 {
			ch := st.Choices[0]
			applyAmbientChoice(ctx, actor, &pc, ch, s.byID)
		}
		ctx.RecordChronicle(st.Category, kernel.NewTextRef("modern.chron.storylet", map[string]kernel.ParamValue{
			"Title": kernel.RefParam(kernel.NewTextRef(st.TitleKey, nil)),
		}), nil)
	}

	pool := emergencyHealthCandidates
	if len(pool) == 0 {
		pool = crisisCandidates
	}
	if len(pool) == 0 {
		pool = narrativeCandidates
	}
	if len(pool) > 0 {
		// Tier 1 Probability Repair: Competing-risks union pFire = 1 - prod(1 - p_i) using tick-converted hazards
		// so firing scales smoothly with candidate pool size without saturating to ~100%/mo on large pools.
		surv := 1.0
		totalW := 0.0
		for _, c := range pool {
			pTick := 1.0
			if c.weight < 1.0 {
				pTick = modern.AnnualToTickHazard(kernel.Clamp(c.weight*2.0, 0.02, 0.98), 12)
			}
			surv *= (1.0 - pTick)
			totalW += c.weight
		}
		pFire := kernel.Clamp(1.0-surv, 0, 1.0)
		if totalW > 0 && ws.RNG.Float64() < pFire {
			target := ws.RNG.Float64() * totalW
			winner := pool[len(pool)-1]
			acc := 0.0
			for _, c := range pool {
				acc += c.weight
				if acc >= target {
					winner = c
					break
				}
			}
			st := winner.st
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
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			}
			var echoTargetID kernel.EntityID
			if st.RequireAnchorKind != "" {
				var okAnc bool
				echoTargetID, okAnc = consumeMatchedAnchor(ws, &pc, st)
				if okAnc {
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
				}
			}
			if !isCrisisOrHealthStorylet(st) {
				ws.StoryletCooldowns[globalNarrativeCooldownKey] = ws.Clock.Tick + sc.NarrativeGapTicks
			}
			// Ensure Choices[0] is always a free/safe option (CostUSD <= 0, CashDeltaUSD >= 0, CashDeltaWageMult >= 0) when one exists so
			// broke characters and deterministic bots never softlock on paid first choices (AUD-13).
			orderedChoices := orderFreeStoryletChoiceFirst(st.Choices)
			choices := make([]kernel.InterruptChoice, 0, len(orderedChoices))
			for _, ch := range orderedChoices {
				choices = append(choices, kernel.InterruptChoice{
					ID:    ch.ID,
					Label: kernel.NewTextRef(ch.LabelKey, nil),
				})
			}
			var bodyParams map[string]kernel.ParamValue
			if echoTargetID != 0 {
				bodyParams = map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(echoTargetID),
				}
			}
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", st.ID, ws.Clock.Tick),
				StoryletID: st.ID,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhaseEvents),
				EventSeq:   ws.NextEventSeq(),
				Title:      kernel.NewTextRef(st.TitleKey, nil),
				Body:       kernel.NewTextRef(st.BodyKey, bodyParams),
				Choices:    choices,
			})
		}
	}

	// 3. World-reflects-character reactive events tied directly to the protagonist's home country, city, and sector.
	emitCharacterWorldEvents(ctx, actor, pc)
	// 4. Schema v3 multi-channel natural disasters across residence, owned properties, and owned firms.
	s.tickSchemaV3Disasters(ctx)
	return nil
}

func buildEvalCtx(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, stress, health float64, nwUSD kernel.Amount) storyletEvalCtx {
	ws := ctx.State
	isBizOwner := false
	ownsPrimaryHome := false
	ownsRentalProperty := false
	ownedBizSector := ""
	ownedItems := make(map[string]bool)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindBusiness, kernel.KindFirm:
			isBizOwner = true
			if ownedBizSector == "" {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); okF && fc.SectorID != "" {
					ownedBizSector = fc.SectorID
				}
			}
		case kernel.KindProperty:
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); okP {
				if prop.IsPrimary {
					ownsPrimaryHome = true
				} else if prop.UseMode == modern.PropUseRental || prop.UseMode == modern.PropUseCommercialRent || prop.UseMode == "" {
					ownsRentalProperty = true
				}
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
	careerDefID := ""
	sectorID := ""
	trackID := ""
	var carPtr *modern.CareerComponent
	if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); ok && car.EmployerID != 0 {
		hasCareer = true
		careerRung = car.Rung
		careerDefID = car.CareerDefID
		sectorID = car.SectorID
		trackID = car.TrackID
		carPtr = &car
	}
	if sectorID == "" {
		sectorID = ownedBizSector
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
	hasLivingParents := false
	maxParentAge := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
			hasLivingParents = true
			if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP && ppc.AgeYears > maxParentAge {
				maxParentAge = ppc.AgeYears
			}
		}
	}
	hasChildren := false
	hasMinorChild := false
	hasDisabledMinorChild := false
	hasEnrolledMinorChild := false
	var childAges []int
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if cEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); cEnt != nil && cEnt.Alive {
			hasChildren = true
			if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson); okC {
				childAges = append(childAges, cpc.AgeYears)
				if cpc.AgeYears < 18 {
					hasMinorChild = true
					if (cpc.Disability != nil && cpc.Disability.HasAnyCondition()) || len(cpc.CongenitalTraits) > 0 {
						hasDisabledMinorChild = true
					}
					if cpc.AgeYears >= 6 && (cpc.SchoolStatus == modern.SchoolStatusEnrolled || cpc.PrimaryEnrolled || cpc.SecondaryEnrolled) {
						hasEnrolledMinorChild = true
					}
				}
			}
		}
	}
	enrolledDegree := pc.HasAnyEnrolledDegree()
	enrolledSchool := pc.AgeYears >= 6 && pc.AgeYears < 18 && !enrolledDegree &&
		(pc.SchoolStatus == modern.SchoolStatusEnrolled || pc.SchoolStatus == modern.SchoolStatusNightSchool)
	enrolledCampusDegree := false
	if enrolledDegree {
		for _, d := range pc.EffectiveEnrolledDegrees() {
			if d.MonthsLeft > 0 && d.StudyMode != modern.StudyModeOpenUniversity {
				enrolledCampusDegree = true
				break
			}
		}
	}
	var iso3, region string
	var inflation, gdpGrowth float64
	var cityPtr *modern.CityComponent
	var cityDefID string
	var ccPtr *modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		inflation = cEnt.BaseStats["modern:stat:inflation"]
		gdpGrowth = cEnt.BaseStats["modern:stat:gdp_growth"]
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
			iso3 = strings.ToUpper(strings.TrimSpace(cc.ISO3))
			region = modern.HealthProfileFor(cc).Region
			ccPtr = &cc
		}
	}
	if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
		cityDefID = cityEnt.DefID
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
			cityPtr = &ci
		}
	}
	agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, cityPtr, ccPtr, &pc, carPtr)
	var badCo, petCount int
	var truancy float64
	var acquiredMobilityImpaired bool
	elderCareNeed := modern.CareNeedNone
	if hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth); hasHC {
		badCo = hc.YouthConduct.BadCompanyLevel
		truancy = hc.YouthConduct.TruancyScore
		petCount = len(hc.Pets)
		acquiredMobilityImpaired = hc.AcquiredMobilityImpaired
		elderCareNeed = modern.CareNeedTier(hc.ElderAutonomy)
	}
	activeHobbyCount := 0
	activeHobbies := make(map[string]float64)
	if hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies); hasHob {
		for _, hr := range hob.Hobbies {
			if hr.Active {
				activeHobbyCount++
				if hr.Discipline != "" {
					activeHobbies[hr.Discipline] = hr.Skill
				}
			}
		}
	}
	activeMacroShocks := make(map[string]bool)
	if _, mr, hasMR := modern.FindMacroRegime(ws, ctx.Components); hasMR {
		for _, sh := range []string{
			modern.ShockEnergy,
			modern.ShockCreditCrisis,
			modern.ShockTradeWar,
			modern.ShockSovereignHaircut,
			modern.ShockHousingBoom,
			modern.ShockHousingBust,
		} {
			if _, okS := modern.HasActiveShock(mr, sh, pc.ResidenceCountryID); okS {
				activeMacroShocks[sh] = true
			}
		}
	}
	syndicateRank := 0
	if syn, okSyn, _ := kernel.GetComponent[modern.SyndicateProfileComponent](actor, ctx.Components, modern.CompSyndicate); okSyn {
		syndicateRank = syn.Rank
	}
	var hasOwnSecret, holdsLeverage, hasActiveNDA bool
	var maxOwnSecretSev float64
	ownSecretKinds := make(map[string]bool)
	if _, scSec, okSec := modern.FindSecretsStore(ws, ctx.Components); okSec {
		for i := range scSec.Secrets {
			sec := scSec.Secrets[i]
			if sec.ExposedTick > 0 {
				continue
			}
			if sec.SubjectID == actor.ID {
				hasOwnSecret = true
				ownSecretKinds[sec.Kind] = true
				if sec.Severity > maxOwnSecretSev {
					maxOwnSecretSev = sec.Severity
				}
				if sec.NDAContractID != 0 {
					hasActiveNDA = true
				}
			} else if slices.Contains(sec.HolderIDs, actor.ID) {
				holdsLeverage = true
			}
		}
	}
	evalTags := make(map[string]bool, len(actor.Tags)+4)
	for k, v := range actor.Tags {
		if v {
			evalTags[k] = true
		}
	}
	// v2.22.0 L4: "Apple & Tree" generational contrast tags at ages 16..28 when |parent.Typology[i] - child.Typology[i]| >= 85.
	if pc.AgeYears >= 16 && pc.AgeYears <= 28 && hasLivingParents {
		actorTyp := modern.ComputeLiveTypology(ws, ctx.Components, actor.ID)
		contrastTagFor := [4]string{
			"typology_contrast_horizon",
			"typology_contrast_venture",
			"typology_contrast_devotion",
			"typology_contrast_purpose",
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
			if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
				if ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
					modern.EnsurePersonTypology(&ppc)
					if ax := modern.GenerationalContrastAxis(ppc.Typology, actorTyp); ax >= 0 && ax < 4 {
						evalTags[contrastTagFor[ax]] = true
					}
				}
			}
		}
	}
	// v2.23.0 Wave N: Sanctuary, Homestead, Passion Project & Alternative Dwelling storylet tags.
	if pc.HousingMode == modern.HousingIntentionalCohousing {
		evalTags["housing_cohousing"] = true
	}
	if pc.HousingMode == modern.HousingLiveaboardSailboat {
		evalTags["housing_liveaboard"] = true
	}
	if pc.Homestead != nil {
		evalTags["has_homestead"] = true
	}
	for _, pp := range pc.PassionProjects {
		if !pp.Completed {
			evalTags["has_passion_project"] = true
			break
		}
	}
	// AUD-13: Geographic climate & career/activity precondition tags for contextual storylets.
	curMonth := ws.Clock.SubUnit(ws.Clock.Tick)
	if cityPtr != nil {
		absLat := math.Abs(cityPtr.Latitude)
		if absLat >= 30.0 {
			evalTags["climate_temperate_cold"] = true
		}
		if absLat < 34.0 {
			evalTags["climate_arid_belt"] = true
		}
		if modern.IsCoastalCity(cityDefID, "", iso3, cityPtr.CoastalTsunamiRisk) {
			evalTags["is_coastal_city"] = true
		}
		if (cityPtr.Latitude >= 28.0 && (curMonth >= 10 || curMonth <= 2)) ||
			(cityPtr.Latitude <= -28.0 && curMonth >= 4 && curMonth <= 8) {
			evalTags["season_autumn_frost"] = true
		}
	}
	if pc.HousingMode == modern.HousingEmergency {
		evalTags["housing_emergency"] = true
	}
	if enrolledCampusDegree {
		evalTags["enrolled_campus_degree"] = true
	}
	if hasDisabledMinorChild {
		evalTags["has_disabled_minor_child"] = true
	}
	if hasEnrolledMinorChild {
		evalTags["has_enrolled_minor_child"] = true
	}
	for _, c := range ws.Contracts.OutflowsForPayer(actor.ID) {
		if c.Active && c.Kind == "moneylender" {
			evalTags["has_moneylender_debt"] = true
			break
		}
	}
	if (pc.IdolCareer != nil && pc.IdolCareer.Active) || modern.IsIdolCareer(careerDefID) {
		evalTags["has_idol_career"] = true
		evalTags["has_idol_or_celeb"] = true
	} else if actor.BaseStats[statReputation] >= 60.0 {
		evalTags["has_idol_or_celeb"] = true
	}
	if pc.Symphony != nil || activeHobbies[modern.HobbyMusic] >= 35.0 || trackID == "creative" || trackID == "media" {
		evalTags["has_music_or_symphony"] = true
	}
	if modern.IsProAthleteCareer(careerDefID) {
		evalTags["has_pro_sports"] = true
		evalTags["has_sports_interest"] = true
	}
	if activeHobbies[modern.HobbyBasketball] >= 40.0 ||
		activeHobbies[modern.HobbyFootball] >= 40.0 ||
		activeHobbies[modern.HobbyTennis] >= 40.0 ||
		activeHobbies[modern.HobbySwimming] >= 40.0 ||
		activeHobbies[modern.HobbyMartialArts] >= 40.0 ||
		activeHobbies[modern.HobbyParaAthletics] >= 40.0 ||
		activeHobbies[modern.HobbyWheelchairBasketball] >= 40.0 ||
		activeHobbies[modern.HobbyParaSwimming] >= 40.0 {
		evalTags["has_sports_interest"] = true
	}
	// QA-23: Domain precondition tags for family, housing, political, neurodivergence & creative storylets.
	hasLivingMultipleSibling := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSibling) {
		if sib := ws.Entities.Get(edge.OtherEnd(actor.ID)); sib != nil && sib.Alive {
			evalTags["has_living_sibling"] = true
			if pc.MultipleBirthGroupID != 0 {
				if spc, okS, _ := kernel.GetComponent[modern.PersonComponent](sib, ctx.Components, modern.CompPerson); okS && spc.MultipleBirthGroupID == pc.MultipleBirthGroupID {
					hasLivingMultipleSibling = true
				}
			}
		}
	}
	if hasLivingMultipleSibling {
		evalTags["has_living_multiple_sibling"] = true
	}
	hasLivingGrandchild := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelGrandchild) {
		if gc := ws.Entities.Get(edge.OtherEnd(actor.ID)); gc != nil && gc.Alive {
			hasLivingGrandchild = true
			break
		}
	}
	if !hasLivingGrandchild {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
			childEnt := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if childEnt == nil || !childEnt.Alive {
				continue
			}
			for _, gEdge := range ws.Graph.Outgoing(childEnt.ID, kernel.RelChild) {
				if gc := ws.Entities.Get(gEdge.OtherEnd(childEnt.ID)); gc != nil && gc.Alive {
					hasLivingGrandchild = true
					break
				}
			}
			if hasLivingGrandchild {
				break
			}
		}
	}
	if hasLivingGrandchild {
		evalTags["has_living_grandchild"] = true
	}
	if len(childAges) >= 2 {
		evalTags["has_multiple_children"] = true
	}
	if ownsPrimaryHome {
		evalTags["owns_primary_home"] = true
	}
	if pc.CivicOffice != nil && (pc.CivicOffice.Rung > 0 || pc.CivicOffice.PartyID != "" || pc.CivicOffice.CampaignActive) {
		evalTags["has_political_affiliation"] = true
	}
	if pc.Disability != nil && pc.Disability.HasAnyNeurodivergence() && !pc.Disability.AccommodationsGranted && !pc.Disability.IEPActive {
		evalTags["has_undiagnosed_neuro"] = true
	}
	// Tier 1: Gate v217_teen_learners_permit by country minimum driving-license age & household vehicle access.
	minCarAge := modern.MinCarLicenseAge(iso3)
	if pc.AgeYears >= minCarAge-1 && pc.AgeYears <= minCarAge &&
		(ccPtr == nil || ccPtr.GDPPerCapitaUSD >= 8_000 || pc.FamilyWealthClass != modern.FamilyClassExtremePoverty) {
		evalTags["eligible_learners_permit"] = true
	}
	if cs, okCS, _ := kernel.BorrowComponent[modern.CreativeStudioComponent](actor, ctx.Components, modern.CompCreative); okCS {
		if cs.Channel != nil && cs.Channel.Active {
			evalTags["has_creator_channel"] = true
			evalTags["has_creative_studio"] = true
		}
		if cs.ActiveProject != nil || len(cs.ActiveProjects) > 0 || len(cs.Catalog) > 0 {
			evalTags["has_creative_studio"] = true
		}
	}
	if pc.ActiveSideHustle == modern.SideHustleCreatorChannel {
		evalTags["has_creator_channel"] = true
		evalTags["has_creative_studio"] = true
	}
	switch trackID {
	case "media", "creative":
		evalTags["has_creative_studio"] = true
	}
	if activeHobbies[modern.HobbyWriting] >= 35.0 ||
		activeHobbies[modern.HobbyPhotography] >= 35.0 ||
		activeHobbies[modern.HobbyDesign] >= 35.0 ||
		activeHobbies[modern.HobbyFilmmaking] >= 35.0 ||
		activeHobbies[modern.HobbyCalligraphy] >= 35.0 ||
		activeHobbies[modern.HobbyMangaComics] >= 35.0 {
		evalTags["has_creative_studio"] = true
	}

	return storyletEvalCtx{
		age:                      pc.AgeYears,
		stress:                   stress,
		health:                   health,
		education:                actor.BaseStats[statEducation],
		reputation:               actor.BaseStats[statReputation],
		residencyMonths:          pc.ResidencyMonths,
		nwUSD:                    nwUSD,
		isBankrupt:               ws.Clock.Tick < pc.BankruptUntilTick,
		isEmployed:               hasCareer || isBizOwner,
		careerRung:               careerRung,
		careerDefID:              careerDefID,
		trackID:                  trackID,
		isBusinessOwner:          isBizOwner,
		enrolledSchool:           enrolledSchool,
		enrolledDegree:           enrolledDegree,
		isStudent:                enrolledSchool || enrolledDegree,
		retired:                  pc.Retired,
		incarcerated:             modern.IsInCustody(pc),
		conscripted:              modern.IsInFullTimeConscription(pc.Conscription),
		married:                  married,
		firedOneShots:            pc.FiredOneShotStorylets,
		ownedItems:               ownedItems,
		actorTags:                evalTags,
		activeCredTags:           modern.ActiveCredTags(ws, ctx.Components, ctx.Catalog, actor, iso3),
		congenital:               pc.CongenitalTraits,
		badCompanyLevel:          badCo,
		truancyScore:             truancy,
		partnerStages:            partnerStages,
		maxRelStrain:             maxStrain,
		hasLDR:                   hasLDR,
		petCount:                 petCount,
		activeHobbyCount:         activeHobbyCount,
		hasPartnerOrDating:       hasPartnerOrDating,
		ownsPrimaryHome:          ownsPrimaryHome,
		hasVehicleOrTransit:      agg.HasVehicle || agg.HasActiveCommute || agg.HasTransitPass,
		housingMode:              pc.HousingMode,
		region:                   region,
		iso3:                     iso3,
		month:                    ws.Clock.SubUnit(ws.Clock.Tick),
		activeMacroShocks:        activeMacroShocks,
		inflation:                inflation,
		gdpGrowth:                gdpGrowth,
		hasLivingParents:         hasLivingParents,
		maxParentAge:             maxParentAge,
		hasChildren:              hasChildren,
		hasMinorChild:            hasMinorChild,
		childAges:                childAges,
		elderCareNeed:            elderCareNeed,
		ownsRentalProperty:       ownsRentalProperty,
		sectorID:                 sectorID,
		publications:             pc.PublicationsCount,
		hasCivicOffice:           pc.CivicOffice != nil && pc.CivicOffice.Rung > 0,
		syndicateRank:            syndicateRank,
		activeHobbies:            activeHobbies,
		acquiredMobilityImpaired: acquiredMobilityImpaired,
		hasOwnSecret:             hasOwnSecret,
		ownSecretKinds:           ownSecretKinds,
		maxOwnSecretSeverity:     maxOwnSecretSev,
		holdsLeverage:            holdsLeverage,
		hasActiveNDA:             hasActiveNDA,
		dynastyGen:               pc.DynastyGeneration,
		hasFamilyOffice:          pc.FamilyOfficeID != 0,
		curTick:                  ws.Clock.Tick,
		memoryAnchors:            pc.MemoryAnchors,
		isExpat:                  pc.ResidenceCountryID != 0 && pc.CitizenshipCountryID != 0 && pc.ResidenceCountryID != pc.CitizenshipCountryID,
		religionID:               pc.ReligionID,
		heritage:                 pc.Heritage,
		diasporaNetworks:         modern.MatchingDiasporaNetworks(pc.Heritage),
		stateless:                pc.StatelessCohortID != "",
		unregisteredBirth:        !pc.IsBirthRegistered(),
		isReturningDay:           health >= 55 && stress < 78 && !modern.IsInCustody(pc) && (ccPtr == nil || ccPtr.ActiveWarKind == "") && (cityPtr == nil || cityPtr.ActiveDisasterKind == ""),
		contentFilter:            "",
		hasTraditionalLivelihood: pc.TraditionalLivelihoodID != "",
		hasBilateralFriction:     pc.CitizenshipCountryID != 0 && pc.ResidenceCountryID != 0 && modern.LookupRuntimeHistoricalScar(ws, pc.CitizenshipCountryID, pc.ResidenceCountryID) <= -0.30,
		isMultipleBirth:          hasLivingMultipleSibling,
	}
}

func emitCharacterWorldEvents(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent) {
	ws := ctx.State
	if ws.Clock.Tick == 0 || ws.Clock.Tick%3 != 0 || pc.AgeYears < 18 || modern.IsInCustody(pc) {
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
		actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+2.0, 0, 100)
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
		actor.BaseStats[statReputation] = kernel.Clamp(actor.BaseStats[statReputation]+repGain, -100, 100)
		ctx.RecordChronicle("world", kernel.NewTextRef("modern.chron.world_boom_hit", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
			"City":    kernel.EntityParam(pc.ResidenceCityID),
		}), nil)
		return
	}
	if gdp <= -0.005 && ws.StoryletCooldowns["world_recession_hit"] <= ws.Clock.Tick {
		ws.StoryletCooldowns["world_recession_hit"] = ws.Clock.Tick + 24
		actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+2.5, 0, 100)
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
				actor.BaseStats[statReputation] = kernel.Clamp(actor.BaseStats[statReputation]+repGain, -100, 100)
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
				actor.BaseStats[statEducation] = kernel.Clamp(actor.BaseStats[statEducation]+eduGain, 0, 100)
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+1.5, 0, 100)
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
	return st.RequireBankrupt || st.MinStress > 0 || st.MaxHealth > 0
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
	return matchesStoryletForChain(st, c)
}

func matchesStoryletForChain(st modern.StoryletDef, c storyletEvalCtx) bool {
	if st.OneShot && slices.Contains(c.firedOneShots, st.ID) {
		return false
	}
	if st.ID == "youth_shoplift_dare" && c.badCompanyLevel < 1 && c.truancyScore < 35 {
		return false
	}
	if st.RequireIncarcerated {
		if !c.incarcerated {
			return false
		}
	} else if !st.AllowIncarcerated && c.incarcerated {
		return false
	}
	if st.RequireConscripted {
		if !c.conscripted {
			return false
		}
	} else if !st.AllowConscripted && c.conscripted {
		return false
	}
	if st.RequireRetired {
		if !c.retired {
			return false
		}
	} else if !st.AllowRetired && c.retired {
		return false
	}
	if len(st.RequireRegions) > 0 && !slices.Contains(st.RequireRegions, c.region) {
		return false
	}
	if len(st.RequireISO3s) > 0 {
		matchedISO := false
		for _, iso := range st.RequireISO3s {
			if strings.EqualFold(iso, c.iso3) {
				matchedISO = true
				break
			}
		}
		if !matchedISO {
			return false
		}
	}
	if len(st.RequireMonthIn) > 0 && !slices.Contains(st.RequireMonthIn, c.month) {
		return false
	}
	if len(st.RequireMacroShocks) > 0 {
		matchedShock := false
		for _, sh := range st.RequireMacroShocks {
			if c.activeMacroShocks[sh] {
				matchedShock = true
				break
			}
		}
		if !matchedShock {
			return false
		}
	}
	if st.MinInflation > 0 && c.inflation < st.MinInflation {
		return false
	}
	if st.MaxGDPGrowth != nil && c.gdpGrowth > *st.MaxGDPGrowth {
		return false
	}
	if st.RequireLivingParents && !c.hasLivingParents {
		return false
	}
	if st.MinParentAge > 0 && (!c.hasLivingParents || c.maxParentAge < st.MinParentAge) {
		return false
	}
	if st.RequireHasChildren && !c.hasChildren {
		return false
	}
	if st.RequireMinorChild && !c.hasMinorChild {
		return false
	}
	if st.MinChildAge > 0 || st.MaxChildAge > 0 {
		matchedChildAge := false
		for _, ca := range c.childAges {
			if st.MinChildAge > 0 && ca < st.MinChildAge {
				continue
			}
			if st.MaxChildAge > 0 && ca > st.MaxChildAge {
				continue
			}
			matchedChildAge = true
			break
		}
		if !matchedChildAge {
			return false
		}
	}
	if st.MinElderCareNeed != "" && modern.CareNeedRank(c.elderCareNeed) < modern.CareNeedRank(st.MinElderCareNeed) {
		return false
	}
	if st.RequireOwnsRentalProperty && !c.ownsRentalProperty {
		return false
	}
	if len(st.RequireSectorIDs) > 0 && !slices.Contains(st.RequireSectorIDs, c.sectorID) {
		return false
	}
	if len(st.RequireTrackIDs) > 0 && !slices.Contains(st.RequireTrackIDs, c.trackID) {
		return false
	}
	if st.TargetRole != "" && c.careerDefID != st.TargetRole {
		return false
	}
	if st.MinPublications > 0 && c.publications < st.MinPublications {
		return false
	}
	if st.RequireCivicOffice && !c.hasCivicOffice {
		return false
	}
	if st.MinSyndicateRank > 0 && c.syndicateRank < st.MinSyndicateRank {
		return false
	}
	if st.RequireActiveHobby != "" {
		sk, ok := c.activeHobbies[st.RequireActiveHobby]
		if !ok {
			return false
		}
		if st.MinHobbySkill > 0 && sk < st.MinHobbySkill {
			return false
		}
	} else if st.MinHobbySkill > 0 {
		matchedHobby := false
		for _, sk := range c.activeHobbies {
			if sk >= st.MinHobbySkill {
				matchedHobby = true
				break
			}
		}
		if !matchedHobby {
			return false
		}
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
	if st.MaxNetWorthUSD > 0 && c.nwUSD > st.MaxNetWorthUSD {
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
	if st.RequireHasPets && c.petCount == 0 {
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
	if modern.HasCongenitalOrMobilityBlock(st.BlocksCongenitalTraits, c.congenital, c.acquiredMobilityImpaired) {
		return false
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
	for _, forbTag := range st.ForbiddenTags {
		hasTag := (c.actorTags != nil && c.actorTags[forbTag]) || slices.Contains(c.activeCredTags, forbTag)
		if hasTag {
			return false
		}
	}
	if st.MinDynastyGeneration > 0 && c.dynastyGen < st.MinDynastyGeneration {
		return false
	}
	if st.RequireFamilyOffice && !c.hasFamilyOffice {
		return false
	}
	if st.RequireHasOwnSecret && !c.hasOwnSecret {
		return false
	}
	if len(st.RequireSecretKinds) > 0 {
		matchedKind := false
		for _, rk := range st.RequireSecretKinds {
			if c.ownSecretKinds[rk] {
				matchedKind = true
				break
			}
		}
		if !matchedKind {
			return false
		}
	}
	if st.MinSecretSeverity > 0 && c.maxOwnSecretSeverity < st.MinSecretSeverity {
		return false
	}
	if st.RequireHoldsLeverage && !c.holdsLeverage {
		return false
	}
	if st.RequireActiveNDA && !c.hasActiveNDA {
		return false
	}
	if st.RequireAnchorKind != "" {
		minYears := st.MinAnchorAgeYears
		if minYears <= 0 {
			minYears = 15
		}
		tmp := modern.PersonComponent{MemoryAnchors: c.memoryAnchors}
		if _, ok := modern.FindMatureAnchor(tmp, st.RequireAnchorKind, c.curTick, minYears); !ok {
			return false
		}
	}
	if st.SuppressInClassroom && c.contentFilter == "classroom" {
		return false
	}
	if st.RequireExpat && !c.isExpat {
		return false
	}
	if len(st.RequireReligions) > 0 {
		matchedRel := false
		for _, r := range st.RequireReligions {
			if matchesReligionReq(r, c.religionID) {
				matchedRel = true
				break
			}
		}
		if !matchedRel {
			return false
		}
	}
	if len(st.RequireHeritageIDs) > 0 {
		matchedHer := false
		for _, hid := range st.RequireHeritageIDs {
			if modern.HeritageOverlap(c.heritage, hid) >= 0.25 {
				matchedHer = true
				break
			}
		}
		if !matchedHer {
			return false
		}
	}
	if st.RequireDiasporaNetwork != "" && !slices.Contains(c.diasporaNetworks, st.RequireDiasporaNetwork) {
		return false
	}
	if st.RequireStateless && !c.stateless {
		return false
	}
	if st.RequireUnregisteredBirth && !c.unregisteredBirth {
		return false
	}
	if st.RequireReturningDay && !c.isReturningDay {
		return false
	}
	if st.RequireTraditionalLivelihood && !c.hasTraditionalLivelihood {
		return false
	}
	if st.RequireBilateralFriction && !c.hasBilateralFriction {
		return false
	}
	if st.RequireMultipleBirth && !c.isMultipleBirth {
		return false
	}
	return true
}

func matchesReligionReq(req, actorReligion string) bool {
	r := strings.ToLower(strings.TrimSpace(req))
	a := strings.ToLower(strings.TrimSpace(actorReligion))
	if r == "" || a == "" {
		return false
	}
	if r == a || strings.HasPrefix(a, r) {
		return true
	}
	switch r {
	case "islam":
		return a == string(modern.ReligionSunniIslam) || a == string(modern.ReligionShiaIslam) || strings.Contains(a, "islam")
	case "christian", "christianity":
		return a == string(modern.ReligionCatholic) || a == string(modern.ReligionProtestant) || a == string(modern.ReligionOrthodox)
	case "judaism":
		return a == string(modern.ReligionJewish)
	case "buddhism":
		return a == string(modern.ReligionBuddhist)
	case "hinduism":
		return a == string(modern.ReligionHindu)
	}
	return false
}

func applyAmbientChoice(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, ch modern.StoryletChoiceDef, byID map[string]modern.StoryletDef) {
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

	actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+stressDelta, 0, 100)
	actor.BaseStats[statHealth] = kernel.Clamp(actor.BaseStats[statHealth]+ch.HealthDelta, 0, 100)
	actor.BaseStats[statEducation] = kernel.Clamp(actor.BaseStats[statEducation]+eduDelta, 0, 100)
	actor.BaseStats[statReputation] = kernel.Clamp(actor.BaseStats[statReputation]+repDelta, -100, 100)
	actor.BaseStats[statCreditScore] = kernel.Clamp(actor.BaseStats[statCreditScore]+ch.CreditDelta, 300, 850)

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
				amt := modern.ScaleUSDReal2026ToLocal(ch.CashDeltaUSD, modern.USCPIIndex(ws, ctx.Components), fx)
				if amt > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, amt, "storylet:windfall", true)
				}
			}
		}
	}
	if ch.CashDeltaWageMult != 0 {
		if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
			if cc, ok, err := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); err == nil && ok && cc.HouseholdPoolID != 0 {
				var baseWage kernel.Amount
				if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
					if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi && city.MedianFormalWage > 0 {
						baseWage = city.MedianFormalWage
					}
				}
				if baseWage > 0 {
					bps := int64(math.Round(math.Abs(ch.CashDeltaWageMult) * 10_000))
					if amt, mErr := kernel.MulDiv(baseWage, bps, 10_000); mErr == nil && amt > 0 {
						if ch.CashDeltaWageMult > 0 {
							_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, amt, "storylet:windfall", true)
						} else {
							_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, amt, 1_000_000_000, "storylet:choice_cost")
						}
					}
				}
			}
		}
	}
	applyAmbientExtendedHooks(ctx, actor, pc, ch, byID)
}

func applyAmbientExtendedHooks(ctx *kernel.TickContext, actor *kernel.Entity, pc *modern.PersonComponent, ch modern.StoryletChoiceDef, byID map[string]modern.StoryletDef) {
	ws := ctx.State
	if ch.RelStrengthDelta != 0 && ws.Graph != nil {
		for _, rk := range []string{
			kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner,
			kernel.RelParent, kernel.RelChild, kernel.RelFriend,
		} {
			for _, rel := range ws.Graph.Outgoing(actor.ID, rk) {
				if target := ws.Entities.Get(rel.OtherEnd(actor.ID)); target != nil && target.Alive {
					rel.Strength = kernel.Clamp(rel.Strength+ch.RelStrengthDelta, 0, 100)
				}
			}
		}
	}
	if ch.EmitReliefShock != "" && ctx.Bus != nil {
		if shock, ok := modern.ReliefShockForStoryletPreset(ch.EmitReliefShock); ok {
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: actor.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: actor.ID,
					Key:      "storylet:" + ch.EmitReliefShock,
					Shock:    shock,
				},
			})
		}
	}
	if ch.PropertyConditionDelta != 0 || ch.BusinessProdDelta != 0 {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			target := ws.Entities.Get(edge.To)
			if target == nil || !target.Alive {
				continue
			}
			if ch.PropertyConditionDelta != 0 && target.Kind == kernel.KindProperty {
				if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); ok {
					if prop.Condition <= 0 {
						prop.Condition = 100
					}
					prop.Condition = kernel.Clamp(prop.Condition+ch.PropertyConditionDelta, 20, 100)
					_ = kernel.SetComponent(target, ctx.Components, modern.CompProperty, prop)
				}
			}
			if ch.BusinessProdDelta != 0 && (target.Kind == kernel.KindBusiness || target.Kind == kernel.KindFirm) {
				if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); ok {
					if fc.Productivity <= 0 {
						fc.Productivity = 1.0
					}
					fc.Productivity = kernel.Clamp(fc.Productivity+ch.BusinessProdDelta, 0.25, 2.50)
					_ = kernel.SetComponent(target, ctx.Components, modern.CompFirm, fc)
				}
			}
		}
	}
	if ch.SeedSecretKind != "" || ch.SecretEvidenceDelta != 0 {
		storeEnt, sc := modern.FindOrCreateSecretsStore(ws, ctx.Components)
		if ch.SeedSecretKind != "" {
			modern.UpsertSecret(&sc, modern.SecretRecord{
				SubjectID:        actor.ID,
				Kind:             ch.SeedSecretKind,
				Severity:         55,
				EvidenceStrength: kernel.Clamp(40+ch.SecretEvidenceDelta, 10, 100),
				CreatedTick:      ws.Clock.Tick,
			})
		} else if ch.SecretEvidenceDelta != 0 {
			for i := range sc.Secrets {
				if sc.Secrets[i].ExposedTick == 0 && sc.Secrets[i].SubjectID == actor.ID {
					sc.Secrets[i].EvidenceStrength = kernel.Clamp(sc.Secrets[i].EvidenceStrength+ch.SecretEvidenceDelta, 0, 100)
					break
				}
			}
		}
		_ = kernel.SetComponent(storeEnt, ctx.Components, modern.CompSecrets, sc)
	}
	if len(ch.AddTags) > 0 {
		if actor.Tags == nil {
			actor.Tags = make(map[string]bool, len(ch.AddTags))
		}
		for _, tag := range ch.AddTags {
			if t := strings.TrimSpace(tag); t != "" {
				actor.Tags[t] = true
			}
		}
	}
	if len(ch.RemoveTags) > 0 && actor.Tags != nil {
		for _, tag := range ch.RemoveTags {
			if t := strings.TrimSpace(tag); t != "" {
				delete(actor.Tags, t)
			}
		}
	}
	if ch.GrantChronicKind != "" {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
		if _, exists := modern.HasChronic(&hc, ch.GrantChronicKind); !exists {
			hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
				Kind:      ch.GrantChronicKind,
				Stage:     "undiagnosed",
				Severity:  0.50,
				OnsetTick: ws.Clock.Tick,
			})
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
		}
	}
	if ch.ChainStoryletID != "" && byID != nil {
		if nextSt, ok := byID[ch.ChainStoryletID]; ok {
			if ch.ChainDelayTicks > 0 && pc != nil {
				pc.PendingStoryletChains = append(pc.PendingStoryletChains, modern.ScheduledStoryletChain{
					StoryletID:  nextSt.ID,
					TriggerTick: ws.Clock.Tick + kernel.Tick(ch.ChainDelayTicks),
				})
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *pc)
			} else if nextSt.Critical {
				enqueueStoryletDefInterrupt(ws, nextSt)
			}
		}
	}
}

func orderFreeStoryletChoiceFirst(src []modern.StoryletChoiceDef) []modern.StoryletChoiceDef {
	isFree := func(c modern.StoryletChoiceDef) bool {
		return c.CostUSD <= 0 && c.CashDeltaUSD >= 0 && c.CashDeltaWageMult >= 0
	}
	if len(src) <= 1 || isFree(src[0]) {
		return src
	}
	for idx := 1; idx < len(src); idx++ {
		if isFree(src[idx]) {
			reordered := make([]modern.StoryletChoiceDef, 0, len(src))
			reordered = append(reordered, src[idx])
			reordered = append(reordered, src[:idx]...)
			reordered = append(reordered, src[idx+1:]...)
			return reordered
		}
	}
	return src
}

func enqueueStoryletDefInterrupt(ws *kernel.WorldState, st modern.StoryletDef) {
	ordered := orderFreeStoryletChoiceFirst(st.Choices)
	choices := make([]kernel.InterruptChoice, 0, len(ordered))
	for _, opt := range ordered {
		choices = append(choices, kernel.InterruptChoice{
			ID:    opt.ID,
			Label: kernel.NewTextRef(opt.LabelKey, nil),
		})
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", st.ID, ws.Clock.Tick, ws.NextEventSeq()),
		StoryletID: st.ID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef(st.TitleKey, nil),
		Body:       kernel.NewTextRef(st.BodyKey, nil),
		Choices:    choices,
	})
}

package social

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

const (
	maxWorkMentorContacts = 4
	maxAcqContacts        = 4
)

func (s *System) tickOnlineDatingAndRomance(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC || pc.AgeYears < 18 || pc.LegalStatus == modern.LegalStatusIncarcerated {
		return err
	}
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &pc)

	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	modern.NormalizeDatingProfile(&soc.DatingProfile, pc.AgeYears)
	socDirty := false

	// 1. Sync BoostActive against live dating_subscription contract (in case accounting canceled on arrears).
	hasLiveBoostContract := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && c.Kind == "dating_subscription" {
			hasLiveBoostContract = true
			break
		}
	}
	if soc.DatingProfile.BoostActive && !hasLiveBoostContract {
		soc.DatingProfile.BoostActive = false
		socDirty = true
	}

	isExcl, _ := modern.HasActiveExclusiveOrMarried(ws, actor.ID)
	if isExcl && soc.DatingProfile.Active {
		soc.DatingProfile.Active = false
		soc.DatingProfile.PausedForExclusive = true
		soc.DatingProfile.BoostActive = false
		deactivateDatingSubscription(ws, actor.ID)
		socDirty = true
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_profile_paused", nil), nil)
	}
	if socDirty {
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc); err != nil {
			return err
		}
	}

	// 2. Evaluate ghosting & catfishing on active app matches and early app dates.
	appMatches := slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelAppMatch))
	queueGhostMult := 1.0
	if len(appMatches) > 3 {
		queueGhostMult = 1.0 + 0.18*float64(len(appMatches)-3)
	}
	activeMatches := 0
	for _, edge := range appMatches {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if other == nil || !other.Alive {
			ws.Graph.Remove(edge.ID)
			continue
		}
		if rel.ExpiresAt > 0 && ws.Clock.Tick >= rel.ExpiresAt {
			ws.Graph.Remove(edge.ID)
			continue
		}
		if ws.Clock.Tick > rel.CreatedAt && !modern.HasRelationTag(rel, "verified_video") {
			compat := rel.Meta[modern.MetaCompatibility]
			intentMatch := modern.RelationIntent(rel) == soc.DatingProfile.Intent
			ghostProb := modern.ComputeDatingGhostOdds(
				soc.DatingProfile.PlatformStyle,
				compat,
				intentMatch,
				soc.DatingProfile.BioPresentation,
				soc.DatingProfile.BoostActive,
			).FinalOdds
			if kernel.SplitRNG(ws.Seed, "dating_ghost", other.ID, ws.Clock.Tick).Float64() < math.Min(0.85, ghostProb*0.5*queueGhostMult) {
				ws.Graph.Remove(edge.ID)
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+2.0, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_ghosted", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(other.ID),
				}), nil)
				continue
			}
		}
		if maybeEnqueueCatfishInterrupt(ctx, actor, pc, soc.DatingProfile, rel, other) {
			activeMatches++
			continue
		}
		activeMatches++
	}

	// 3. Also evaluate early app-origin dating ghosting (< 3m) & cohabiting/spark interrupts.
	for _, edge := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelPartner)) {
		rel := ws.Graph.Get(edge.ID)
		if rel == nil {
			continue
		}
		other := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if other == nil || !other.Alive {
			continue
		}
		stage := modern.RelationStage(rel)
		stageSince := kernel.Tick(rel.Meta[modern.MetaStageSince])
		if stage == modern.StageDating && modern.RelationOrigin(rel) == modern.OriginApp && ws.Clock.Tick > stageSince && ws.Clock.Tick-stageSince <= 2 {
			if !modern.HasRelationTag(rel, "verified_video") {
				ghostProb := modern.ComputeDatingGhostOdds(
					soc.DatingProfile.PlatformStyle,
					rel.Meta[modern.MetaCompatibility],
					modern.RelationIntent(rel) == soc.DatingProfile.Intent,
					soc.DatingProfile.BioPresentation,
					soc.DatingProfile.BoostActive,
				).FinalOdds
				if kernel.SplitRNG(ws.Seed, "dating_ghost_early", other.ID, ws.Clock.Tick).Float64() < ghostProb*0.35 {
					ws.Graph.Remove(edge.ID)
					ws.Graph.Add(kernel.Relation{
						From: actor.ID, To: other.ID, Kind: kernel.RelExPartner, Symmetric: true,
						Strength: max(15.0, rel.Strength-15), Tags: []string{modern.StageBrokenUp, "origin:app"},
						CreatedAt: ws.Clock.Tick,
					})
					actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+3.0, 0, 100)
					ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_ghosted", map[string]kernel.ParamValue{
						"Target": kernel.EntityParam(other.ID),
					}), nil)
					continue
				}
			}
			_ = maybeEnqueueCatfishInterrupt(ctx, actor, pc, soc.DatingProfile, rel, other)
		}
	}

	// 4. Generate up to MaxDatingQueue (3) active Online Dating matches when enabled (pure log-odds + OECD age curve).
	if soc.DatingProfile.Active && !isExcl && pc.RomanticOrientation != modern.OrientAro && activeMatches < modern.MaxDatingQueue {
		var matchFactors []modern.LogOddsFactor
		switch soc.DatingProfile.PlatformStyle {
		case modern.DatingPlatformCasual:
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "platform", LogOddsDelta: 0.30})
		case modern.DatingPlatformMatchmaker:
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "platform", LogOddsDelta: 0.14})
		default:
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "platform", LogOddsDelta: -0.20})
		}
		switch soc.DatingProfile.BioPresentation {
		case modern.DatingBioPolished:
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "bio", LogOddsDelta: 0.22})
		case modern.DatingBioExaggerated:
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "bio", LogOddsDelta: 0.42})
		}
		if soc.DatingProfile.BoostActive {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "boost", LogOddsDelta: 0.50})
		}
		if ws.Focus == kernel.FocusNetwork {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "focus", LogOddsDelta: 0.20})
		}
		if wm := whvSocialMult(ctx, pc); wm > 0 && wm != 1.0 {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "whv", LogOddsDelta: math.Log(wm)})
		}
		// OECD age-dependent partner arrival intensity: peak 24-33, tapering after 45+.
		if pc.AgeYears >= 24 && pc.AgeYears <= 33 {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "age_peak", LogOddsDelta: 0.22})
		} else if pc.AgeYears >= 45 {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "age_decline", LogOddsDelta: -kernel.Clamp(float64(pc.AgeYears-44)*0.045, 0, 1.05)})
		}
		var cityPtr *modern.CityComponent
		var ccPtr *modern.CountryComponent
		var carPtr *modern.CareerComponent
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
				cityPtr = &ci
			}
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
				ccPtr = &cc
			}
		}
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			carPtr = &car
		}
		agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, cityPtr, ccPtr, &pc, carPtr)
		if agg.HasConnectedMobile {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "mobile", LogOddsDelta: 0.16})
		}
		if agg.HasStatus {
			matchFactors = append(matchFactors, modern.LogOddsFactor{LabelKey: "status", LogOddsDelta: 0.14})
		}
		spawnOdds := modern.ComputeLogOddsProb(0.24, matchFactors, 0.06, 0.70)
		dRNG := kernel.SplitRNG(ws.Seed, "dating_match", actor.ID, ws.Clock.Tick)
		if dRNG.Float64() < spawnOdds {
			s.spawnDatingAppMatch(ctx, actor, pc, soc.DatingProfile, dRNG)
		}
	}

	// 5. Person-bound romance storylets (spark or cohabit habits).
	maybeEnqueuePersonRomanceStorylet(ctx, actor, pc, isExcl)
	return nil
}

func deactivateDatingSubscription(ws *kernel.WorldState, actorID kernel.EntityID) {
	changed := false
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actorID && c.Kind == "dating_subscription" {
			c.Active = false
			changed = true
		}
	}
	if changed {
		ws.Contracts.RebuildIndexes()
	}
}

func maybeEnqueueCatfishInterrupt(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	cfg modern.DatingProfileConfig,
	rel *kernel.Relation,
	other *kernel.Entity,
) bool {
	ws := ctx.State
	if modern.RelationOrigin(rel) != modern.OriginApp || modern.HasRelationTag(rel, "catfish_checked") {
		return false
	}
	if ws.Clock.Tick <= rel.CreatedAt || len(ws.PendingInterrupts) > 0 {
		return false
	}
	if ws.StoryletCooldowns[modern.StoryletRomanceDatingCatfish] > ws.Clock.Tick {
		return false
	}
	var catFactors []modern.LogOddsFactor
	switch cfg.PlatformStyle {
	case modern.DatingPlatformCasual:
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "platform", LogOddsDelta: 0.25})
	case modern.DatingPlatformMatchmaker:
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "platform", LogOddsDelta: -1.95})
	}
	if cfg.SearchRadius == modern.DatingRadiusCrossBorder {
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "cross_border", LogOddsDelta: 0.30})
	}
	if modern.HasRelationTag(rel, "values_checked") {
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "values_checked", LogOddsDelta: -0.95})
	}
	if modern.HasRelationTag(rel, "verified_video") {
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "verified_video", LogOddsDelta: -1.65})
	}
	if cfg.BoostActive {
		catFactors = append(catFactors, modern.LogOddsFactor{LabelKey: "boost", LogOddsDelta: -0.70})
	}
	risk := modern.ComputeLogOddsProb(0.05, catFactors, 0.002, 0.25)
	modern.SetRelationTag(rel, "catfish_checked")
	cRNG := kernel.SplitRNG(ws.Seed, "dating_catfish", other.ID, ws.Clock.Tick)
	if cRNG.Float64() >= risk {
		return false
	}

	ws.StoryletCooldowns[modern.StoryletRomanceDatingCatfish] = ws.Clock.Tick + 24
	// AUD-13: FTC-calibrated online romance scam share (~3% domestic, ~6% cross-border) replacing ungrounded 40% magic float.
	scamProb := 0.03
	if cfg.SearchRadius == modern.DatingRadiusCrossBorder {
		scamProb = 0.06
	}
	isScam := !modern.HasRelationTag(rel, "verified_video") && cRNG.Float64() < scamProb
	if isScam {
		ccy := ws.ReserveCurrency()
		var amt kernel.Amount = 50_000
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			if city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
				if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
						ccy = cc.Currency
						scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
						amt, _ = kernel.MulDiv(scaledWage, 20, 100)
						if amt < 5_000 {
							amt = 5_000
						}
					}
				}
			}
		}
		amtParam := kernel.MoneyValParam(amt, ccy)
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceDatingCatfish, ws.Clock.Tick),
			StoryletID: modern.StoryletRomanceDatingCatfish,
			Tick:       ws.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws.NextEventSeq(),
			TargetID:   other.ID,
			Resource:   ccy,
			Amount:     amt,
			Title:      kernel.NewTextRef("modern.story.romance_dating_catfish.scam_title", nil),
			Body: kernel.NewTextRef("modern.story.romance_dating_catfish.scam_body", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(other.ID),
				"Amount": amtParam,
			}),
			Choices: []kernel.InterruptChoice{
				{ID: "report_block", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_report_block", nil)},
				{ID: "confront_walk", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_confront", nil)},
				{ID: "wire_funds", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_wire_funds", map[string]kernel.ParamValue{"Amount": amtParam})},
			},
		})
		return true
	}

	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceDatingCatfish, ws.Clock.Tick),
		StoryletID: modern.StoryletRomanceDatingCatfish,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   other.ID,
		Title:      kernel.NewTextRef("modern.story.romance_dating_catfish.title", nil),
		Body: kernel.NewTextRef("modern.story.romance_dating_catfish.body", map[string]kernel.ParamValue{
			"Target": kernel.EntityParam(other.ID),
		}),
		Choices: []kernel.InterruptChoice{
			{ID: "report_block", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_report_block", nil)},
			{ID: "confront_walk", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_confront", nil)},
			{ID: "give_chance", Label: kernel.NewTextRef("modern.story.romance_dating_catfish.choice_give_chance", nil)},
		},
	})
	return true
}

func maybeEnqueuePersonRomanceStorylet(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, isExcl bool) {
	ws := ctx.State
	if len(ws.PendingInterrupts) > 0 {
		return
	}
	if cohabCD := ws.StoryletCooldowns[modern.StoryletRomanceCohabitHabits]; cohabCD <= ws.Clock.Tick {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelPartner) {
			if modern.RelationStage(edge) != modern.StageCohabiting {
				continue
			}
			other := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				continue
			}
			months := ws.Clock.Tick - kernel.Tick(edge.Meta[modern.MetaStageSince])
			compat := edge.Meta[modern.MetaCompatibility]
			if months >= 3 && months <= 9 && compat > 0 && compat < 65 {
				if kernel.SplitRNG(ws.Seed, "cohabit_habits", other.ID, ws.Clock.Tick).Float64() < 0.08 {
					ws.StoryletCooldowns[modern.StoryletRomanceCohabitHabits] = ws.Clock.Tick + 36
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceCohabitHabits, ws.Clock.Tick),
						StoryletID: modern.StoryletRomanceCohabitHabits,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						TargetID:   other.ID,
						Title:      kernel.NewTextRef("modern.story.romance_cohabit_habits.title", nil),
						Body:       kernel.NewTextRef("modern.story.romance_cohabit_habits.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
						Choices: []kernel.InterruptChoice{
							{ID: "compromise", Label: kernel.NewTextRef("modern.story.romance_cohabit_habits.choice_compromise", nil)},
							{ID: "hire_cleaner", Label: kernel.NewTextRef("modern.story.romance_cohabit_habits.choice_hire_cleaner", nil)},
							{ID: "defend_routine", Label: kernel.NewTextRef("modern.story.romance_cohabit_habits.choice_defend", nil)},
						},
					})
					return
				}
			}
		}
	}

	if !isExcl && pc.RomanticOrientation != modern.OrientAro &&
		ws.StoryletCooldowns[modern.StoryletRomanceFirstSpark] <= ws.Clock.Tick &&
		ws.StoryletCooldowns["__global_narrative"] <= ws.Clock.Tick {
		sc := modern.StorytellerConfigFor(ws.StorytellerPreset)
		for _, kind := range []string{kernel.RelFriend, kernel.RelAcquaintance, kernel.RelColleague} {
			for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
				other := ws.Entities.Get(edge.OtherEnd(actor.ID))
				if other == nil || !other.Alive {
					continue
				}
				opc, okOPC, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson)
				if !okOPC || opc.AgeYears < 18 || !modern.AreRomanticallyCompatible(pc, opc) {
					continue
				}
				if edge.Strength >= 58 && edge.Meta[modern.MetaCompatibility] >= 64 {
					if kernel.SplitRNG(ws.Seed, "romance_first_spark", actor.ID, ws.Clock.Tick).Float64() < 0.05*sc.StoryletWeightMult {
						ws.StoryletCooldowns[modern.StoryletRomanceFirstSpark] = ws.Clock.Tick + 36
						ws.StoryletCooldowns["__global_narrative"] = ws.Clock.Tick + sc.NarrativeGapTicks
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceFirstSpark, ws.Clock.Tick),
							StoryletID: modern.StoryletRomanceFirstSpark,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   other.ID,
							Title:      kernel.NewTextRef("modern.story.romance_first_spark.title", nil),
							Body:       kernel.NewTextRef("modern.story.romance_first_spark.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(other.ID)}),
							Choices: []kernel.InterruptChoice{
								{ID: "ask_date", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_ask_date", nil)},
								{ID: "keep_platonic", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_platonic", nil)},
								{ID: "stay_focused", Label: kernel.NewTextRef("modern.story.romance_first_spark.choice_focused", nil)},
							},
						})
						return
					}
				}
			}
		}
	}
}

func (s *System) spawnDatingAppMatch(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC modern.PersonComponent,
	cfg modern.DatingProfileConfig,
	rng *kernel.RNG,
) {
	ws := ctx.State
	targetCityID := actorPC.ResidenceCityID
	targetCountryID := actorPC.ResidenceCountryID
	targetISO := "USA"
	if cfg.SearchRadius == modern.DatingRadiusCrossBorder {
		cityIDs := ws.Entities.ByKind(kernel.KindCity)
		var foreignCities []kernel.EntityID
		for _, cid := range cityIDs {
			cEnt := ws.Entities.Get(cid)
			if cEnt == nil {
				continue
			}
			if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); okCi && ci.CountryID != actorPC.ResidenceCountryID {
				foreignCities = append(foreignCities, cid)
			}
		}
		if len(foreignCities) > 0 {
			targetCityID = foreignCities[rng.IntN(len(foreignCities))]
			if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(targetCityID), ctx.Components, modern.CompCity); okCi {
				targetCountryID = ci.CountryID
			}
		}
	}
	if cEnt := ws.Entities.Get(targetCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.ISO3 != "" {
			targetISO = cc.ISO3
		}
	}

	targetGender := modern.PreferredTargetGender(rng, actorPC)
	targetBioSex := modern.BioSexMale
	if targetGender == modern.GenderWoman {
		targetBioSex = modern.BioSexFemale
	} else if targetGender == modern.GenderNonBinary && rng.IntN(2) == 0 {
		targetBioSex = modern.BioSexFemale
	}
	targetOrient := actorPC.RomanticOrientation
	if targetOrient == "" {
		targetOrient = modern.OrientHetero
	}

	targetCityDefID := cityDefIDForEntity(ws, targetCityID)
	ident, matchHer, matchPool, matchRel, matchObs := sampleContactHeritageAndBelief(rng, targetISO, targetCityDefID, targetBioSex, actorPC, true)
	span := maxInt(1, cfg.MaxAge-cfg.MinAge+1)
	candAge := maxInt(18, cfg.MinAge+rng.IntN(span))

	intentPool := []string{modern.DatingIntentLongTerm, modern.DatingIntentCasual, modern.DatingIntentMarriage}
	candIntent := cfg.Intent
	if !cfg.BoostActive && rng.Float64() < 0.45 {
		candIntent = intentPool[rng.IntN(len(intentPool))]
	}

	traitsPool := [][]string{
		{"empathetic", "curious"},
		{"diligent", "loyal"},
		{"gregarious", "ambitious"},
		{"cautious", "practical"},
		{"curious", "relaxed"},
	}
	candTraits := traitsPool[rng.IntN(len(traitsPool))]
	if cfg.BoostActive && len(actorPC.Traits) > 0 {
		candTraits = []string{actorPC.Traits[0], "empathetic"}
	}

	apt := statsdb.SampleBirthAptitude(rng)
	var candHobbies modern.HobbiesComponent
	actorHob, hasActorHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies)
	if cfg.FilterSharedHobby && hasActorHob {
		for _, h := range actorHob.Hobbies {
			if h.Active {
				candHobbies.Hobbies = append(candHobbies.Hobbies, modern.HobbyRecord{
					Discipline: h.Discipline, Domain: h.Domain, Tier: modern.HobbyTierCasual, Skill: 35, Active: true,
				})
				break
			}
		}
	}
	if len(candHobbies.Hobbies) == 0 && rng.Float64() < 0.60 {
		allHobs := modern.AllHobbyDisciplines()
		pickDisc := allHobs[rng.IntN(len(allHobs))]
		if sp, okSp := modern.HobbySpecFor(pickDisc); okSp {
			candHobbies.Hobbies = []modern.HobbyRecord{{
				Discipline: sp.Discipline, Domain: sp.Domain, Tier: modern.HobbyTierCasual, Skill: 25, Active: true,
			}}
		}
	}

	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	matchEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:app_match:%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       12,
			"core:stat:education":    kernel.Clamp(actor.BaseStats[statEducation]+float64(rng.IntN(16)-8), 25, 88),
			"core:stat:credit_score": 680,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	matchPC := modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BiologicalSex:         targetBioSex,
		GenderIdentity:        targetGender,
		RomanticOrientation:   targetOrient,
		TransitionState:       modern.TransitionNone,
		Heritage:              matchHer,
		CulturePoolID:         matchPool,
		ReligionID:            string(matchRel),
		UpbringingReligionID:  string(matchRel),
		Religiosity:           string(matchObs),
		BirthCityID:           targetCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(candAge*int(tpy)),
		AgeYears:              candAge,
		CitizenshipCountryID:  targetCountryID,
		ResidenceCountryID:    targetCountryID,
		ResidenceCityID:       targetCityID,
		TaxResidencyCountryID: targetCountryID,
		LifestyleTier:         actorPC.LifestyleTier,
		BandwidthCap:          100,
		Innate:                apt.Innate,
		CongenitalTraits:      apt.CongenitalTraits,
		Traits:                candTraits,
	}
	if matchPC.LifestyleTier == "" {
		matchPC.LifestyleTier = modern.LifestyleModest
	}
	_ = kernel.SetComponent(matchEnt, ctx.Components, modern.CompPerson, matchPC)
	if len(candHobbies.Hobbies) > 0 {
		_ = kernel.SetComponent(matchEnt, ctx.Components, modern.CompHobbies, candHobbies)
	}
	sectors := []string{"tech", "finance", "healthcare", "consumer", "real_estate"}
	secID := sectors[rng.IntN(len(sectors))]
	actorCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	_ = kernel.SetComponent(matchEnt, ctx.Components, modern.CompCareer, modern.CareerComponent{
		SectorID:    secID,
		CareerDefID: modern.DefaultCareerIDForSector(secID),
	})

	compRes := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: ws.Seed, ActorID: actor.ID, TargetID: matchEnt.ID,
		Actor: actorPC, Target: matchPC,
		ActorCareer: actorCar, ActorHobbies: actorHob, TargetHobbies: candHobbies,
		ActorIntent: cfg.Intent, TargetIntent: candIntent, CurrentTick: ws.Clock.Tick,
	})
	if cfg.BoostActive && compRes.Score < 58 {
		compRes.Score = 58
	}

	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        matchEnt.ID,
		Kind:      kernel.RelAppMatch,
		Symmetric: true,
		Strength:  32 + float64(rng.IntN(10)),
		Tags:      []string{modern.StageAppMatch, "origin:" + modern.OriginApp, "intent:" + candIntent},
		Meta: map[string]float64{
			modern.MetaCompatibility:     compRes.Score,
			modern.MetaChemistry:         compRes.BaseSpark,
			modern.MetaCompatUncertainty: 12.0,
			modern.MetaRomance:           26.0,
			modern.MetaStageSince:        float64(ws.Clock.Tick),
			modern.MetaLastInteractTick:  float64(ws.Clock.Tick),
		},
		CreatedAt: ws.Clock.Tick,
		ExpiresAt: ws.Clock.Tick + 3,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.dating_match_new", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(matchEnt.ID),
		"Intent": kernel.RefParam(kernel.NewTextRef("modern.dating.intent."+candIntent, nil)),
	}), nil)
}

func (s *System) growOrganicContacts(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !has || pc.AgeYears < 6 {
		return err
	}
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &pc)

	livingFriends := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			livingFriends++
		}
	}
	livingWork := 0
	for _, k := range []string{kernel.RelColleague, kernel.RelBoss, kernel.RelMentor} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
				livingWork++
			}
		}
	}
	livingAcq := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelAcquaintance) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			livingAcq++
		}
	}

	// Minor school friendship funnel preserved directly.
	if pc.AgeYears < 18 {
		if livingFriends >= maxLivingFriends {
			return nil
		}
		var chance float64
		var contextKey string
		if pc.SchoolStatus != modern.SchoolStatusNotEnrolled {
			contextKey = "school"
			chance = 0.18
		}
		var hobbyTag string
		if hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies); hasHob {
			bestSk := -1.0
			for _, r := range hob.Hobbies {
				if r.Active && r.Skill > bestSk {
					bestSk = r.Skill
					hobbyTag = "hobby_" + r.Domain
				}
			}
		}
		if hobbyTag != "" {
			if contextKey == "" {
				contextKey = hobbyTag
				chance = 0.16
			} else if kernel.SplitRNG(ws.Seed, "organic_friend_hobby", actor.ID, ws.Clock.Tick).Float64() < 0.35 {
				contextKey = hobbyTag
				chance += 0.10
			}
		}
		if contextKey == "" {
			return nil
		}
		if ws.Focus == kernel.FocusNetwork {
			chance += 0.08
		}
		chance = kernel.Clamp(chance*modern.SocialRateMult(pc.Innate, pc.CongenitalTraits)*hostLangFriendMult(ctx, pc), 0.03, 0.45)
		fRNG := kernel.SplitRNG(ws.Seed, "organic_friend", actor.ID, ws.Clock.Tick)
		if fRNG.Float64() >= chance {
			return nil
		}
		return spawnMinorSchoolFriend(ctx, actor, pc, contextKey, hobbyTag, fRNG)
	}

	// Adult 5 non-app organic contact funnels: university, workplace, hobby_club, mutual_intro, nightlife (+ community network).
	type funnelCand struct {
		key        string
		origin     string
		relKind    string
		chance     float64
		ageDeltaLo int
		ageDeltaHi int
		hobbyTag   string
		sharedHob  *modern.HobbyRecord
	}
	var cands []funnelCand

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	ownsBiz := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if bEnt := ws.Entities.Get(edge.To); bEnt != nil && bEnt.Alive && (bEnt.Kind == kernel.KindBusiness || bEnt.Kind == kernel.KindFirm) {
			ownsBiz = true
			break
		}
	}
	if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 && (livingAcq < maxAcqContacts || livingFriends < maxLivingFriends) {
		ch := 0.24
		if ws.Focus == kernel.FocusUpskill {
			ch += 0.08
		}
		rk := kernel.RelAcquaintance
		if livingFriends < 3 || (livingAcq >= maxAcqContacts && livingFriends < maxLivingFriends) {
			rk = kernel.RelFriend
		}
		cands = append(cands, funnelCand{key: "university", origin: modern.OriginUniversity, relKind: rk, chance: ch, ageDeltaLo: -3, ageDeltaHi: 6})
	}
	if ((hasCar && car.EmployerID != 0) || ownsBiz) && livingWork < maxWorkMentorContacts {
		ch := 0.18
		if ws.Focus == kernel.FocusGrindCareer {
			ch += 0.06
		}
		rk := kernel.RelColleague
		if kernel.SplitRNG(ws.Seed, "work_role", actor.ID, ws.Clock.Tick).Float64() < 0.22 {
			rk = kernel.RelBoss
		}
		cands = append(cands, funnelCand{key: "workplace", origin: modern.OriginWorkplace, relKind: rk, chance: ch, ageDeltaLo: -6, ageDeltaHi: 12})
	}
	if hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies); hasHob {
		bestSk := -1.0
		var topRec modern.HobbyRecord
		for _, r := range hob.Hobbies {
			if r.Active && r.Skill > bestSk {
				bestSk = r.Skill
				topRec = r
			}
		}
		if bestSk >= 0 && (livingFriends < maxLivingFriends || livingAcq < maxAcqContacts) {
			ch := 0.20
			if ws.Focus == kernel.FocusNetwork {
				ch += 0.06
			}
			rk := kernel.RelAcquaintance
			if livingFriends < maxLivingFriends && (livingFriends < 4 || livingAcq >= maxAcqContacts || kernel.SplitRNG(ws.Seed, "hobby_rel", actor.ID, ws.Clock.Tick).IntN(2) == 0) {
				rk = kernel.RelFriend
			}
			cpRec := topRec
			cands = append(cands, funnelCand{
				key: "hobby_" + topRec.Domain, origin: modern.OriginHobby, relKind: rk, chance: ch,
				ageDeltaLo: -7, ageDeltaHi: 8, hobbyTag: "hobby_" + topRec.Domain, sharedHob: &cpRec,
			})
		}
	}
	hasWarmFriend := false
	for _, k := range []string{kernel.RelFriend, kernel.RelSibling, kernel.RelPeer} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			if o := ws.Entities.Get(edge.OtherEnd(actor.ID)); o != nil && o.Alive && edge.Strength >= 55 {
				if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](o, ctx.Components, modern.CompPerson); okO && opc.ResidenceCityID == pc.ResidenceCityID {
					hasWarmFriend = true
					break
				}
			}
		}
	}
	if hasWarmFriend && livingAcq < maxAcqContacts {
		cands = append(cands, funnelCand{key: "mutual_intro", origin: modern.OriginMutual, relKind: kernel.RelAcquaintance, chance: 0.14, ageDeltaLo: -5, ageDeltaHi: 5})
	}
	var pop int64
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); okCi {
			pop = ci.Population
		}
	}
	canNightlife := pop >= 250_000 && (pc.LifestyleTier != modern.LifestyleFrugal || slices.Contains(pc.Traits, "gregarious") || slices.Contains(pc.Traits, "risk_taker"))
	if canNightlife && livingAcq < maxAcqContacts {
		ch := 0.12
		if pop >= 3_000_000 {
			ch *= 1.35
		}
		cands = append(cands, funnelCand{key: "nightlife", origin: modern.OriginNightlife, relKind: kernel.RelAcquaintance, chance: ch, ageDeltaLo: -5, ageDeltaHi: 7})
	}
	resISO := "USA"
	if pc.ResidenceCountryID != 0 {
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && cc.ISO3 != "" {
				resISO = cc.ISO3
			}
		}
	}
	_, hostLangScore := modern.HostLanguageFluency(pc.LanguageFluencies, resISO)
	if (pc.ActiveLanguageCourse != "" || hostLangScore < 85.0) && livingAcq < maxAcqContacts {
		cands = append(cands, funnelCand{key: "language_exchange", origin: modern.OriginMutual, relKind: kernel.RelAcquaintance, chance: 0.14, ageDeltaLo: -6, ageDeltaHi: 8})
	}
	if len(cands) == 0 && ws.Focus == kernel.FocusNetwork && livingFriends < maxLivingFriends {
		cands = append(cands, funnelCand{key: "community", origin: modern.OriginMutual, relKind: kernel.RelFriend, chance: 0.15, ageDeltaLo: -4, ageDeltaHi: 7})
	}
	if len(cands) == 0 {
		return nil
	}

	fRNG := kernel.SplitRNG(ws.Seed, "organic_friend", actor.ID, ws.Clock.Tick)
	// Evaluate selected funnel (preferring hobby if FocusNetwork/high weight, rotating deterministically by RNG).
	picked := cands[fRNG.IntN(len(cands))]
	chance := picked.chance
	if ws.Focus == kernel.FocusNetwork {
		chance += 0.08
	}
	chance = kernel.Clamp(chance*modern.SocialRateMult(pc.Innate, pc.CongenitalTraits)*hostLangFriendMult(ctx, pc)*whvSocialMult(ctx, pc), 0.03, 0.70)
	if pc.NomadBurnoutActive {
		chance *= 0.70
	}
	if fRNG.Float64() >= chance {
		return nil
	}

	iso := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.ISO3 != "" {
			iso = cc.ISO3
		}
	}
	bioSex, gender, orient := modern.SampleIdentity(fRNG)
	if (picked.origin == modern.OriginMutual || picked.origin == modern.OriginNightlife) && pc.RomanticOrientation != modern.OrientAro {
		gender = modern.PreferredTargetGender(fRNG, pc)
		if gender == modern.GenderWoman {
			bioSex = modern.BioSexFemale
		} else {
			bioSex = modern.BioSexMale
		}
		orient = pc.RomanticOrientation
	}
	contactCityDefID := cityDefIDForEntity(ws, pc.ResidenceCityID)
	ident, contactHer, contactPool, contactRel, contactObs := sampleContactHeritageAndBelief(fRNG, iso, contactCityDefID, bioSex, pc, true)
	span := maxInt(1, picked.ageDeltaHi-picked.ageDeltaLo+1)
	contactAge := maxInt(18, pc.AgeYears+picked.ageDeltaLo+fRNG.IntN(span))
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	traitPool := [][]string{{"loyal"}, {"curious"}, {"gregarious"}, {"empathetic"}, {"diligent"}}
	if picked.origin == modern.OriginMutual && len(pc.Traits) > 0 {
		traitPool = [][]string{{pc.Traits[0], "empathetic"}, {"loyal", "curious"}}
	}
	contact := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:contact:%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       10,
			"core:stat:education":    kernel.Clamp(actor.BaseStats[statEducation], 25, 82),
			"core:stat:credit_score": 670,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	apt := statsdb.SampleBirthAptitude(fRNG)
	contactPC := modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BiologicalSex:         bioSex,
		GenderIdentity:        gender,
		RomanticOrientation:   orient,
		TransitionState:       modern.TransitionNone,
		Heritage:              contactHer,
		CulturePoolID:         contactPool,
		ReligionID:            string(contactRel),
		UpbringingReligionID:  string(contactRel),
		Religiosity:           string(contactObs),
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(contactAge*int(tpy)),
		AgeYears:              contactAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Innate:                apt.Innate,
		CongenitalTraits:      apt.CongenitalTraits,
		Traits:                traitPool[fRNG.IntN(len(traitPool))],
		EnrolledMajor:         pc.EnrolledMajor,
	}
	if err := kernel.SetComponent(contact, ctx.Components, modern.CompPerson, contactPC); err != nil {
		return err
	}
	var contactHob modern.HobbiesComponent
	if picked.sharedHob != nil {
		contactHob.Hobbies = []modern.HobbyRecord{{
			Discipline: picked.sharedHob.Discipline, Domain: picked.sharedHob.Domain,
			Tier: modern.HobbyTierCasual, Skill: 30, Active: true,
		}}
		_ = kernel.SetComponent(contact, ctx.Components, modern.CompHobbies, contactHob)
	}
	var contactCar modern.CareerComponent
	if picked.origin == modern.OriginWorkplace {
		secID := car.SectorID
		if secID == "" {
			secID = "tech"
		}
		contactCar = modern.CareerComponent{
			EmployerID:  car.EmployerID,
			SectorID:    secID,
			CareerDefID: modern.DefaultCareerIDForSector(secID),
		}
		_ = kernel.SetComponent(contact, ctx.Components, modern.CompCareer, contactCar)
	}
	tags := []string{modern.StageAcquaintance, "origin:" + picked.origin}
	if picked.hobbyTag != "" {
		tags = append(tags, picked.hobbyTag)
	}
	baseStrength := 42 + float64(fRNG.IntN(14))
	if picked.relKind == kernel.RelFriend {
		baseStrength = 54 + float64(fRNG.IntN(15))
	} else if picked.origin == modern.OriginNightlife {
		baseStrength = 28 + float64(fRNG.IntN(14))
	}
	actorHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies)
	compRes := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: ws.Seed, ActorID: actor.ID, TargetID: contact.ID,
		Actor: pc, Target: contactPC,
		ActorCareer: car, TargetCareer: contactCar,
		ActorHobbies: actorHob, TargetHobbies: contactHob,
		CurrentTick: ws.Clock.Tick,
	})
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        contact.ID,
		Kind:      picked.relKind,
		Symmetric: true,
		Strength:  baseStrength,
		Tags:      tags,
		Meta: map[string]float64{
			modern.MetaCompatibility:    compRes.Score,
			modern.MetaChemistry:        compRes.BaseSpark,
			modern.MetaLastInteractTick: float64(ws.Clock.Tick),
		},
		CreatedAt: ws.Clock.Tick,
	})
	if picked.key == "language_exchange" {
		targetLang := pc.ActiveLanguageCourse
		if targetLang == "" {
			hostLangID, _ := modern.HostLanguageFluency(pc.LanguageFluencies, iso)
			targetLang = hostLangID
		}
		if targetLang != "" {
			if pc.LanguageFluencies == nil {
				pc.LanguageFluencies = make(map[string]float64, 4)
			}
			nextScore := kernel.Clamp(pc.LanguageFluencies[targetLang]+1.5, 0, 100)
			pc.LanguageFluencies[targetLang] = nextScore
			modern.RecordB2Achieved(&pc, targetLang, nextScore)
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		}
	}
	if picked.relKind == kernel.RelFriend {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.new_friend", map[string]kernel.ParamValue{
			"Context": kernel.RefParam(kernel.NewTextRef("modern.friend_ctx."+picked.key, nil)),
			"Target":  kernel.EntityParam(contact.ID),
		}), nil)
	} else {
		ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.organic_contact", map[string]kernel.ParamValue{
			"Origin": kernel.RefParam(kernel.NewTextRef("modern.origin."+picked.origin, nil)),
			"Target": kernel.EntityParam(contact.ID),
		}), nil)
	}
	return nil
}

func hostLangFriendMult(ctx *kernel.TickContext, pc modern.PersonComponent) float64 {
	if len(pc.LanguageFluencies) == 0 || pc.ResidenceCountryID == 0 {
		return 1.0
	}
	if cEnt := ctx.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok && cc.ISO3 != "" {
			return modern.SocialLanguageFriendMult(pc.LanguageFluencies, cc.ISO3)
		}
	}
	return 1.0
}

func whvSocialMult(ctx *kernel.TickContext, pc modern.PersonComponent) float64 {
	if pc.ResidenceCountryID == 0 {
		return 1.0
	}
	if cEnt := ctx.State.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok && cc.ISO3 != "" {
			if av := modern.FindActiveVisa(pc.ActiveVisas, cc.ISO3, ctx.State.Clock.Tick); av != nil && av.Kind == modern.VisaWorkingHoliday {
				return 2.2
			}
		}
	}
	return 1.0
}

func spawnMinorSchoolFriend(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	contextKey, hobbyTag string,
	fRNG *kernel.RNG,
) error {
	ws := ctx.State
	iso := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.ISO3 != "" {
			iso = cc.ISO3
		}
	}
	bioSex, gender, orient := modern.SampleIdentity(fRNG)
	friendCityDefID := cityDefIDForEntity(ws, pc.ResidenceCityID)
	ident, friendHer, friendPool, friendRel, friendObs := sampleContactHeritageAndBelief(fRNG, iso, friendCityDefID, bioSex, pc, false)
	friendAge := maxInt(6, pc.AgeYears+fRNG.IntN(3)-1)
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	traitPool := [][]string{{"loyal"}, {"curious"}, {"gregarious"}, {"empathetic"}, {"diligent"}}
	friend := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:friend:%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       10,
			"core:stat:education":    kernel.Clamp(actor.BaseStats[statEducation], 20, 75),
			"core:stat:credit_score": 660,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(friend, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BiologicalSex:         bioSex,
		GenderIdentity:        gender,
		RomanticOrientation:   orient,
		TransitionState:       modern.TransitionNone,
		Heritage:              friendHer,
		CulturePoolID:         friendPool,
		ReligionID:            string(friendRel),
		UpbringingReligionID:  string(friendRel),
		Religiosity:           string(friendObs),
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(friendAge*int(tpy)),
		AgeYears:              friendAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Traits:                traitPool[fRNG.IntN(len(traitPool))],
	}); err != nil {
		return err
	}
	var friendTags []string
	if hobbyTag != "" && contextKey == hobbyTag {
		friendTags = []string{hobbyTag}
	}
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        friend.ID,
		Kind:      kernel.RelFriend,
		Symmetric: true,
		Strength:  54 + float64(fRNG.IntN(15)),
		Tags:      friendTags,
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.new_friend", map[string]kernel.ParamValue{
		"Context": kernel.RefParam(kernel.NewTextRef("modern.friend_ctx."+contextKey, nil)),
		"Target":  kernel.EntityParam(friend.ID),
	}), nil)
	return nil
}

// ComputePairCompatOnGraph refreshes compatibility and chemistry metadata on an edge safely.
func ComputePairCompatOnGraph(ws *kernel.WorldState, comps *kernel.ComponentRegistry, actorID, targetID kernel.EntityID, actorIntent string, rel *kernel.Relation) {
	if ws == nil || comps == nil || rel == nil {
		return
	}
	aEnt := ws.Entities.Get(actorID)
	tEnt := ws.Entities.Get(targetID)
	if aEnt == nil || tEnt == nil {
		return
	}
	aPC, okA, _ := kernel.GetComponent[modern.PersonComponent](aEnt, comps, modern.CompPerson)
	tPC, okT, _ := kernel.GetComponent[modern.PersonComponent](tEnt, comps, modern.CompPerson)
	if !okA || !okT {
		return
	}
	aCar, _, _ := kernel.GetComponent[modern.CareerComponent](aEnt, comps, modern.CompCareer)
	tCar, _, _ := kernel.GetComponent[modern.CareerComponent](tEnt, comps, modern.CompCareer)
	aHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](aEnt, comps, modern.CompHobbies)
	tHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](tEnt, comps, modern.CompHobbies)
	res := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: ws.Seed, ActorID: actorID, TargetID: targetID,
		Actor: aPC, Target: tPC,
		ActorCareer: aCar, TargetCareer: tCar,
		ActorHobbies: aHob, TargetHobbies: tHob,
		ActorIntent: actorIntent, TargetIntent: modern.RelationIntent(rel),
		CurrentTick: ws.Clock.Tick,
	})
	if rel.Meta == nil {
		rel.Meta = make(map[string]float64)
	}
	rel.Meta[modern.MetaCompatibility] = res.Score
	rel.Meta[modern.MetaChemistry] = res.BaseSpark
	_ = math.Round(res.Score)
}

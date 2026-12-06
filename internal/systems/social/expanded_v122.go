package social

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

func (s *System) tickExpandedRelationships(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	actorPC, hasAPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasAPC || actorPC.AgeYears < 18 || actorPC.LegalStatus == modern.LegalStatusIncarcerated {
		return nil
	}
	if modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC) {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, actorPC)
	}
	// Clear expired LARC after 36 months cleanly.
	if actorPC.ContraceptionStance == modern.ContraceptionLARC &&
		actorPC.ContraceptionExpiresTick > 0 && ws.Clock.Tick >= actorPC.ContraceptionExpiresTick {
		actorPC.ContraceptionStance = modern.ContraceptionNone
		actorPC.ContraceptionExpiresTick = 0
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, actorPC)
	}

	city, cc, hasGeo := s.personCountryCity(ctx, actorPC)
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}

	// 1. Secret Affair Discovery & Civic Scandal Hook.
	if affEdge := modern.FindActiveAffairEdge(ws, actor.ID); affEdge != nil {
		s.tickAffairDiscovery(ctx, actor, actorPC, soc, affEdge, city, tpy)
	}

	// 2. Polyamory Attention Disparity & Jealousy Check-In.
	s.tickPolyJealousyAndCommonLaw(ctx, actor, cc, hasGeo)

	// 3. Monthly Gestation Countdown, Month-2 Crossroads & Newborn Delivery.
	if err := s.tickPregnancyAndDelivery(ctx, actor, &actorPC, city, cc, hasGeo); err != nil {
		return err
	}

	// 4. Monthly Unplanned Conception across active fertile flings / non-marital / affair edges.
	if err := s.tickMonthlyUnplannedConception(ctx, actor, &actorPC); err != nil {
		return err
	}

	// 5. Early-Marriage Friction & Quarterly Flings Fade Cleanup.
	s.tickEarlyMarriageFrictionAndFlingPruning(ctx, actor, actorPC)

	return nil
}

func (*System) personCountryCity(ctx *kernel.TickContext, pc modern.PersonComponent) (modern.CityComponent, modern.CountryComponent, bool) {
	ws := ctx.State
	cEnt := ws.Entities.Get(pc.ResidenceCityID)
	coEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cEnt == nil || coEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	city, ok1, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity)
	cc, ok2, _ := kernel.GetComponent[modern.CountryComponent](coEnt, ctx.Components, modern.CompCountry)
	return city, cc, ok1 && ok2
}

func (s *System) tickAffairDiscovery(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC modern.PersonComponent,
	soc modern.SocialProfileComponent,
	affEdge *kernel.Relation,
	city modern.CityComponent,
	tpy int64,
) {
	ws := ctx.State
	lover := ws.Entities.Get(affEdge.OtherEnd(actor.ID))
	if lover == nil || !lover.Alive {
		return
	}
	loverPC, _, _ := kernel.GetComponent[modern.PersonComponent](lover, ctx.Components, modern.CompPerson)
	var primaryRel *kernel.Relation
	var primaryEnt *kernel.Entity
	for _, kind := range []string{kernel.RelSpouse, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
			if e.ID == affEdge.ID {
				continue
			}
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if other := ws.Entities.Get(rel.OtherEnd(actor.ID)); other != nil && other.Alive {
				primaryRel = rel
				primaryEnt = other
				break
			}
		}
		if primaryRel != nil {
			break
		}
	}
	if primaryRel == nil || primaryEnt == nil {
		return
	}
	primPC, _, _ := kernel.GetComponent[modern.PersonComponent](primaryEnt, ctx.Components, modern.CompPerson)
	origin := modern.RelationOrigin(affEdge)
	sameWorkplace := origin == modern.OriginWorkplace || origin == modern.OriginMutual
	affPregnant := loverPC.PregnancyPartnerID == actor.ID && loverPC.PregnancyMonthsLeft > 0 && loverPC.PregnancyMonthsLeft <= 6
	if actorPC.PregnancyPartnerID == lover.ID && actorPC.PregnancyMonthsLeft > 0 && actorPC.PregnancyMonthsLeft <= 6 {
		affPregnant = true
	}
	pDisc := modern.ComputeMonthlyAffairDiscoveryHazard(
		actorPC.Traits, primPC.Traits, loverPC.Traits,
		city.Population, sameWorkplace, actor.BaseStats[statStress],
		actorPC.BandwidthUsed > actorPC.BandwidthCap,
		primaryRel.Meta[modern.MetaStrain], actorPC.LifestyleTier,
		modern.NormalizeFinanceMode(soc.HouseholdFinanceMode) == modern.FinanceModeJointPool,
		actor.BaseStats["core:stat:reputation"], affPregnant, affEdge.Meta[modern.MetaSuspicionActive] > 0, tpy,
	)
	if len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletAffairDiscovery] <= ws.Clock.Tick {
		if kernel.SplitRNG(ws.Seed, "affair_discovery", lover.ID, ws.Clock.Tick).Float64() < pDisc {
			ws.StoryletCooldowns[modern.StoryletAffairDiscovery] = ws.Clock.Tick + 24
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:                fmt.Sprintf("intr_%s_%d", modern.StoryletAffairDiscovery, ws.Clock.Tick),
				StoryletID:        modern.StoryletAffairDiscovery,
				Tick:              ws.Clock.Tick,
				PhaseOrder:        int(kernel.PhasePlayer),
				EventSeq:          ws.NextEventSeq(),
				TargetID:          primaryEnt.ID,
				SecondaryTargetID: lover.ID,
				Title:             kernel.NewTextRef("modern.story.affair_discovery.title", nil),
				Body: kernel.NewTextRef("modern.story.affair_discovery.body", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(primaryEnt.ID),
					"Lover":  kernel.EntityParam(lover.ID),
				}),
				Choices: []kernel.InterruptChoice{
					{ID: "confess_apologize", Label: kernel.NewTextRef("modern.story.affair_discovery.choice_confess", nil)},
					{ID: "deny_cover_up", Label: kernel.NewTextRef("modern.story.affair_discovery.choice_deny", nil)},
					{ID: "leave_for_lover", Label: kernel.NewTextRef("modern.story.affair_discovery.choice_leave", nil)},
				},
			})
			if actor.BaseStats["core:stat:reputation"] >= 60 && ws.StoryletCooldowns[modern.StoryletCivicAffairScandal] <= ws.Clock.Tick {
				ws.StoryletCooldowns[modern.StoryletCivicAffairScandal] = ws.Clock.Tick + 36
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletCivicAffairScandal, ws.Clock.Tick),
					StoryletID: modern.StoryletCivicAffairScandal,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   lover.ID,
					Title:      kernel.NewTextRef("modern.story.civic_scandal.title", nil),
					Body:       kernel.NewTextRef("modern.story.civic_scandal.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "hold_press_apology", Label: kernel.NewTextRef("modern.story.civic_scandal.choice_apology", nil)},
						{ID: "step_down_publicly", Label: kernel.NewTextRef("modern.story.civic_scandal.choice_resign", nil)},
						{ID: "deny_media_claims", Label: kernel.NewTextRef("modern.story.civic_scandal.choice_deny", nil)},
					},
				})
			}
		}
	}
}

func (s *System) tickPolyJealousyAndCommonLaw(ctx *kernel.TickContext, actor *kernel.Entity, cc modern.CountryComponent, hasGeo bool) {
	ws := ctx.State
	var committed []*kernel.Relation
	for _, kind := range []string{kernel.RelSpouse, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp || st == modern.StageDating || st == modern.StageCasual {
				continue
			}
			if other := ws.Entities.Get(rel.OtherEnd(actor.ID)); other == nil || !other.Alive {
				continue
			}
			if rel.Meta == nil {
				rel.Meta = make(map[string]float64)
			}
			committed = append(committed, rel)
		}
	}
	slices.SortFunc(committed, func(a, b *kernel.Relation) int {
		oa, ob := a.OtherEnd(actor.ID), b.OtherEnd(actor.ID)
		if oa < ob {
			return -1
		}
		if oa > ob {
			return 1
		}
		return 0
	})

	// Common-law recognition upgrade after >= 24m cohabitation in recognizing jurisdictions.
	for _, rel := range committed {
		st := modern.RelationStage(rel)
		if rel.Kind == kernel.RelPartner && (st == modern.StageCohabiting || st == modern.StageCohabitingCommon) && hasGeo && modern.IsCommonLawRecognizedISO(cc.ISO3) {
			since := kernel.Tick(rel.Meta[modern.MetaStageSince])
			if since == 0 {
				since = rel.CreatedAt
			}
			if ws.Clock.Tick >= since+24 && !modern.HasRelationTag(rel, "common_law_recognized") {
				modern.SetRelationTag(rel, "common_law_recognized")
				if st == modern.StageCohabitingCommon {
					// Preserve stage timestamp when already cohabiting_common_law; tag milestone only.
				} else {
					modern.SetRelationStage(rel, modern.StageCohabitingCommon, since)
				}
				if len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletCommonLawRecognition] <= ws.Clock.Tick {
					ws.StoryletCooldowns[modern.StoryletCommonLawRecognition] = ws.Clock.Tick + 120
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletCommonLawRecognition, ws.Clock.Tick),
						StoryletID: modern.StoryletCommonLawRecognition,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhasePlayer),
						EventSeq:   ws.NextEventSeq(),
						TargetID:   rel.OtherEnd(actor.ID),
						Title:      kernel.NewTextRef("modern.story.common_law_note.title", nil),
						Body:       kernel.NewTextRef("modern.story.common_law_note.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rel.OtherEnd(actor.ID))}),
						Choices: []kernel.InterruptChoice{
							{ID: "affirm_partnership", Label: kernel.NewTextRef("modern.story.common_law_note.choice_affirm", nil)},
							{ID: "draft_cohab_agreement", Label: kernel.NewTextRef("modern.story.common_law_note.choice_agreement", nil)},
						},
					})
				}
			}
		}
	}

	if len(committed) < 2 {
		return
	}
	maxQ := 0.0
	for _, rel := range committed {
		q := rel.Meta[modern.MetaLastQualityTick]
		if q == 0 {
			q = rel.Meta[modern.MetaLastInteractTick]
		}
		if q == 0 {
			q = float64(rel.CreatedAt)
		}
		if q > maxQ {
			maxQ = q
		}
	}
	for _, rel := range committed {
		q := rel.Meta[modern.MetaLastQualityTick]
		if q == 0 {
			q = rel.Meta[modern.MetaLastInteractTick]
		}
		if q == 0 {
			q = float64(rel.CreatedAt)
		}
		comfort := rel.Meta[modern.MetaPolyComfort]
		if maxQ-q >= 4 || (comfort > 0 && comfort < 55) {
			gain := 2.2
			if comfort > 0 && comfort < 50 {
				gain *= 1.4
			}
			rel.Meta[modern.MetaStrain] = clampVal(rel.Meta[modern.MetaStrain]+gain, 0, 100)
			if rel.Meta[modern.MetaStrain] >= 45 && len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletPolyJealousyCheckin] <= ws.Clock.Tick {
				ws.StoryletCooldowns[modern.StoryletPolyJealousyCheckin] = ws.Clock.Tick + 12
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletPolyJealousyCheckin, ws.Clock.Tick),
					StoryletID: modern.StoryletPolyJealousyCheckin,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   rel.OtherEnd(actor.ID),
					Title:      kernel.NewTextRef("modern.story.poly_jealousy.title", nil),
					Body:       kernel.NewTextRef("modern.story.poly_jealousy.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rel.OtherEnd(actor.ID))}),
					Choices: []kernel.InterruptChoice{
						{ID: "dedicated_quality_time", Label: kernel.NewTextRef("modern.story.poly_jealousy.choice_time", nil)},
						{ID: "joint_checkin_reassure", Label: kernel.NewTextRef("modern.story.poly_jealousy.choice_checkin", nil)},
						{ID: "deescalate_exclusive", Label: kernel.NewTextRef("modern.story.poly_jealousy.choice_deescalate", nil)},
					},
				})
				return
			}
		}
	}
}

func (s *System) tickMonthlyUnplannedConception(ctx *kernel.TickContext, actor *kernel.Entity, actorPC *modern.PersonComponent) error {
	ws := ctx.State
	var candEdges []*kernel.Relation
	for _, kind := range []string{kernel.RelFling, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			mode := modern.RelationMode(rel)
			if st == modern.StageBrokenUp || st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			if kind == kernel.RelPartner && st != modern.StageCasual &&
				st != modern.StageSteadyNonMarital && st != modern.StageCohabitingCommon && mode != modern.RelModeAffairSecret {
				continue
			}
			candEdges = append(candEdges, rel)
		}
	}
	slices.SortFunc(candEdges, func(a, b *kernel.Relation) int {
		oa, ob := a.OtherEnd(actor.ID), b.OtherEnd(actor.ID)
		if oa < ob {
			return -1
		}
		if oa > ob {
			return 1
		}
		return 0
	})

	for _, rel := range candEdges {
		partner := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if partner == nil || !partner.Alive {
			continue
		}
		partnerPC, hasP, _ := kernel.GetComponent[modern.PersonComponent](partner, ctx.Components, modern.CompPerson)
		if !hasP {
			continue
		}
		if modern.EnsurePersonIdentity(ws.Seed, partner.ID, &partnerPC) {
			_ = kernel.SetComponent(partner, ctx.Components, modern.CompPerson, partnerPC)
		}
		gestEnt, otherEnt := actor, partner
		gestPC, otherPC := *actorPC, partnerPC
		if actorPC.BiologicalSex == modern.BioSexMale && partnerPC.BiologicalSex == modern.BioSexFemale {
			gestEnt, otherEnt = partner, actor
			gestPC, otherPC = partnerPC, *actorPC
		}
		if okC, _ := modern.CanConceive(gestPC, otherPC, gestEnt.Alive, otherEnt.Alive, ws.Clock.Tick); !okC {
			continue
		}
		stance := modern.EffectiveEncounterContraception(actorPC.ContraceptionStance, partnerPC.ContraceptionStance, false)
		// Default casual partners without explicit stance to BarrierPill (consistent with spec §4.1 urban baseline) unless actor opted into unprotected.
		if actorPC.ContraceptionStance == "" && partnerPC.ContraceptionStance == "" {
			stance = modern.ContraceptionBarrierPill
		}
		pCon := modern.MonthlyUnplannedConceptionProb(gestPC.AgeYears, stance, gestEnt.BaseStats["core:stat:health"], gestEnt.BaseStats[statStress])
		if pCon <= 0 {
			continue
		}
		if kernel.SplitRNG(ws.Seed, "monthly_conception", partner.ID, ws.Clock.Tick).Float64() < pCon {
			twins := 1
			if kernel.SplitRNG(ws.Seed, "twin_roll", gestEnt.ID, ws.Clock.Tick).Float64() < modern.SpontaneousTwinProb(gestPC.AgeYears) {
				twins = 2
			}
			gestPC.PregnancyMonthsLeft = 9
			gestPC.PregnancyPartnerID = otherEnt.ID
			gestPC.PregnancyFetusCount = twins
			gestPC.PregnancyConfirmed = false
			if gestEnt.ID == actor.ID {
				*actorPC = gestPC
			}
			if err := kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC); err != nil {
				return err
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.pregnancy_conceived", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(partner.ID),
			}), nil)
		}
	}
	return nil
}

func (s *System) tickPregnancyAndDelivery(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) error {
	ws := ctx.State
	pregnantIDs := make([]kernel.EntityID, 0, 2)
	if actorPC.PregnancyMonthsLeft > 0 {
		pregnantIDs = append(pregnantIDs, actor.ID)
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if pid == actor.ID {
			continue
		}
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
		if okP && ppc.PregnancyMonthsLeft > 0 && ppc.PregnancyPartnerID == actor.ID {
			pregnantIDs = append(pregnantIDs, pid)
		}
	}

	for _, gid := range pregnantIDs {
		gEnt := ws.Entities.Get(gid)
		if gEnt == nil || !gEnt.Alive {
			continue
		}
		gPC, okG, _ := kernel.GetComponent[modern.PersonComponent](gEnt, ctx.Components, modern.CompPerson)
		if !okG || gPC.PregnancyMonthsLeft <= 0 {
			continue
		}
		gPC.PregnancyMonthsLeft--
		var otherParentID kernel.EntityID
		if gid == actor.ID {
			otherParentID = gPC.PregnancyPartnerID
		} else {
			otherParentID = actor.ID
		}
		otherDisplayID := otherParentID
		if gid != actor.ID {
			otherDisplayID = gid
		}
		fetusCount := max(1, gPC.PregnancyFetusCount)

		// Month 2 Clinical Confirmation -> casual_pregnancy_crossroads if unmarried.
		if gPC.PregnancyMonthsLeft == 8 && !gPC.PregnancyConfirmed {
			gPC.PregnancyConfirmed = true
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.pregnancy_confirmed", map[string]kernel.ParamValue{
				"Months": kernel.IntParam(int64(gPC.PregnancyMonthsLeft)),
				"Count":  kernel.IntParam(int64(fetusCount)),
			}), nil)
			isMarriedToOther := false
			for _, e := range ws.Graph.FindBetween(actor.ID, otherDisplayID, kernel.RelSpouse) {
				if rel := ws.Graph.Get(e); rel != nil && modern.RelationStage(rel) != modern.StageDivorced && modern.RelationStage(rel) != modern.StageWidowed {
					isMarriedToOther = true
					break
				}
			}
			if !isMarriedToOther && otherDisplayID != 0 && len(ws.PendingInterrupts) == 0 {
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletCasualPregnancyCrossroads, otherDisplayID, ws.Clock.Tick),
					StoryletID: modern.StoryletCasualPregnancyCrossroads,
					Tick:       ws.Clock.Tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					TargetID:   otherDisplayID,
					Title:      kernel.NewTextRef("modern.story.casual_pregnancy.title", nil),
					Body:       kernel.NewTextRef("modern.story.casual_pregnancy.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(otherDisplayID)}),
					Choices: []kernel.InterruptChoice{
						{ID: "propose_family_marriage", Label: kernel.NewTextRef("modern.story.casual_pregnancy.choice_propose", nil)},
						{ID: "committed_coparenting", Label: kernel.NewTextRef("modern.story.casual_pregnancy.choice_coparent", nil)},
						{ID: "single_parent_support", Label: kernel.NewTextRef("modern.story.casual_pregnancy.choice_single", nil)},
					},
				})
			}
		}

		// Live Birth at 0 months remaining!
		if gPC.PregnancyMonthsLeft <= 0 {
			s.deliverNewbornV122(ctx, actor, actorPC, gEnt, &gPC, otherParentID, otherDisplayID, fetusCount, city, cc, hasGeo)
		}

		if gid == actor.ID {
			*actorPC = gPC
		}
		if err := kernel.SetComponent(gEnt, ctx.Components, modern.CompPerson, gPC); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) deliverNewbornV122(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC *modern.PersonComponent,
	gEnt *kernel.Entity,
	gPC *modern.PersonComponent,
	otherParentID kernel.EntityID,
	otherDisplayID kernel.EntityID,
	count int,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	childISO := "USA"
	if hasGeo && cc.ISO3 != "" {
		childISO = cc.ISO3
	}
	parentBInnate := modern.DefaultInnateAttributes()
	var parentBCong []string
	var parentBPC modern.PersonComponent
	var hasOtherP bool
	if oEnt := ws.Entities.Get(otherParentID); oEnt != nil {
		if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); okO {
			parentBInnate = opc.Innate
			parentBCong = opc.CongenitalTraits
			parentBPC = opc
			hasOtherP = true
		}
	}

	var edgeWithOther *kernel.Relation
	for _, k := range []string{kernel.RelSpouse, kernel.RelPartner, kernel.RelFling, kernel.RelExPartner} {
		for _, eid := range ws.Graph.FindBetween(actor.ID, otherDisplayID, k) {
			edgeWithOther = ws.Graph.Get(eid)
			break
		}
		if edgeWithOther != nil {
			break
		}
	}
	jointCustody := edgeWithOther != nil && modern.HasRelationTag(edgeWithOther, "custody:joint")
	pendingSupport := edgeWithOther != nil && modern.HasRelationTag(edgeWithOther, "pending_child_support")

	chHeritage := modern.BlendParentHeritage(gPC.Heritage, parentBPC.Heritage)
	chPool := gPC.CulturePoolID
	chDecl := ""
	if domEth := modern.PrimaryEthnicity(chHeritage); domEth != "" {
		if spec, okSpec := statsdb.LookupEthnicity(domEth); okSpec {
			if spec.NamingPoolID != "" {
				chPool = spec.NamingPoolID
			}
			chDecl = spec.DeclensionClass
		}
	}
	surnameEN := statsdb.ExtractSurname(gPC.FullNameEN)
	surnameRU := statsdb.ExtractSurname(gPC.FullNameRU)
	if hasOtherP && modern.CountrySurnameNorm(childISO) != "matrilineal" {
		if gPC.BiologicalSex != modern.BioSexMale && parentBPC.BiologicalSex == modern.BioSexMale {
			if sEN := statsdb.ExtractSurname(parentBPC.FullNameEN); sEN != "" {
				surnameEN = sEN
			}
			if sRU := statsdb.ExtractSurname(parentBPC.FullNameRU); sRU != "" {
				surnameRU = sRU
			}
		}
	}

	for i := 0; i < count; i++ {
		chRNG := kernel.SplitRNG(ws.Seed, "child_name_v122", gEnt.ID, ws.Clock.Tick+kernel.Tick(i+1))
		chSex, chGender, chOrient := modern.SampleIdentity(chRNG)
		femaleChild := chSex == modern.BioSexFemale
		var chIdent statsdb.GeneratedIdentity
		if chPool != "" && surnameEN != "" {
			chIdent = statsdb.GenerateRelativeIdentityForPool(chRNG, childISO, chPool, surnameEN, surnameRU, chDecl, &femaleChild)
		} else if chPool != "" {
			chIdent = statsdb.GenerateIdentityForPool(chRNG, childISO, chPool, chSex, chDecl)
		} else if surnameEN != "" {
			chIdent = statsdb.GenerateRelativeIdentity(chRNG, childISO, surnameEN, surnameRU, &femaleChild)
		} else {
			chIdent = statsdb.GenerateIdentityForSex(chRNG, childISO, chSex)
		}
		chRel, chObs := modern.InheritChildReligion(
			kernel.SplitRNG(ws.Seed, "child_rel_v131", gEnt.ID, ws.Clock.Tick+kernel.Tick(i+1)),
			modern.ReligionID(gPC.ReligionID), modern.ReligionID(parentBPC.ReligionID),
			modern.ReligiosityLevel(gPC.Religiosity), modern.ReligiosityLevel(parentBPC.Religiosity),
		)
		chApt := statsdb.InheritBirthAptitude(kernel.SplitRNG(ws.Seed, "child_apt_v122", gEnt.ID, ws.Clock.Tick+kernel.Tick(i+1)), gPC.Innate, parentBInnate, gPC.CongenitalTraits, parentBCong)
		child := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:person:child",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(chIdent.FullNameEN),
				"ru": kernel.StrParam(chIdent.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 94, "core:stat:stress": 4, "core:stat:education": 5, "core:stat:credit_score": 650},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(child, ctx.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: chIdent.FullNameEN, FullNameRU: chIdent.FullNameRU,
			NationalityEN: chIdent.NationalityEN, NationalityRU: chIdent.NationalityRU,
			BiologicalSex: chSex, GenderIdentity: chGender, RomanticOrientation: chOrient, TransitionState: modern.TransitionNone,
			Heritage: chHeritage, CulturePoolID: chPool,
			ReligionID: string(chRel), UpbringingReligionID: string(chRel), Religiosity: string(chObs),
			BirthCityID: actorPC.ResidenceCityID, BirthTick: ws.Clock.Tick, AgeYears: 0,
			CitizenshipCountryID: actorPC.ResidenceCountryID, ResidenceCountryID: actorPC.ResidenceCountryID,
			ResidenceCityID: actorPC.ResidenceCityID, TaxResidencyCountryID: actorPC.ResidenceCountryID,
			LifestyleTier: modern.LifestyleModest,
			BandwidthCap:  modern.PersonalBandwidthCap(chApt.Innate, chApt.CongenitalTraits),
			Innate:        chApt.Innate, CongenitalTraits: chApt.CongenitalTraits, RevealedCongenital: chApt.RevealedCongenital,
			Traits: []string{"curious"},
		})
		tags := []string(nil)
		if jointCustody {
			tags = []string{"custody:joint"}
		}
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90, Tags: tags, CreatedAt: ws.Clock.Tick})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 90, Tags: tags, CreatedAt: ws.Clock.Tick})
		if otherDisplayID != 0 && otherDisplayID != actor.ID {
			if oEnt := ws.Entities.Get(otherDisplayID); oEnt != nil && oEnt.Alive {
				ws.Graph.Add(kernel.Relation{From: otherDisplayID, To: child.ID, Kind: kernel.RelChild, Strength: 85, Tags: tags, CreatedAt: ws.Clock.Tick})
				ws.Graph.Add(kernel.Relation{From: child.ID, To: otherDisplayID, Kind: kernel.RelParent, Strength: 85, Tags: tags, CreatedAt: ws.Clock.Tick})
			}
		}
	}

	gPC.PregnancyMonthsLeft = 0
	gPC.PregnancyPartnerID = 0
	gPC.PregnancyFetusCount = 0
	gPC.PregnancyConfirmed = false
	gPC.PostpartumCooldownUntilTick = ws.Clock.Tick + 3

	// Hospital delivery OOP cost via SFC PayWithAutoFX.
	if hasGeo && cc.HouseholdPoolID != 0 {
		hp := modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy)
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		hasFormal := hasCar && car.EmployerID != 0
		agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, nil, nil, nil, nil)
		oop := modern.EffectiveMedicalOOPFraction(hp, agg, hasFormal, false)
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		rawDelivery, _ := kernel.MulDiv(scaledWage, 40, 100)
		deliveryFee := kernel.Amount(math.Round(float64(rawDelivery) * oop))
		if deliveryFee > 0 {
			depth := city.MonthlyDepthUSD
			if depth <= 0 {
				depth = 1_000_000_000
			}
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, deliveryFee, depth, "health:delivery")
		}
	}

	// Activate formal child_support contract if single_parent_support was selected.
	if pendingSupport && hasGeo && otherDisplayID != 0 {
		modern.RemoveRelationTag(edgeWithOther, "pending_child_support")
		payerID, payeeID := actor.ID, otherDisplayID
		if gEnt.ID == actor.ID {
			payerID, payeeID = otherDisplayID, actor.ID
		}
		payerEnt := ws.Entities.Get(payerID)
		var inc kernel.Amount
		if payerEnt != nil {
			if car, okC, _ := kernel.GetComponent[modern.CareerComponent](payerEnt, ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 {
				inc = car.MonthlySalary
			}
		}
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		minSup, _ := kernel.MulDiv(scaledWage, 10, 100)
		supAmt, _ := kernel.MulDiv(inc, 14*int64(count), 100)
		if supAmt < minSup {
			supAmt = minSup
		}
		if supAmt > 0 && payeeID != 0 {
			ws.Contracts.Add(kernel.Contract{
				Kind:      "child_support",
				Direction: kernel.DirectionOutflow,
				Priority:  kernel.PriorityEssential,
				Payer:     payerID,
				Payee:     payeeID,
				Resource:  cc.Currency,
				Amount:    supAmt,
				OnDefault: kernel.DefaultAccrueArrears,
				Source:    kernel.NewTextRef("modern.delta.child_support", nil),
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + 216,
				Active:    true,
			})
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.child_support_started", map[string]kernel.ParamValue{
				"Amount": kernel.MoneyValParam(supAmt, cc.Currency),
			}), nil)
		}
	}

	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_born_v122", map[string]kernel.ParamValue{
		"Target": kernel.EntityParam(otherDisplayID),
		"Count":  kernel.IntParam(int64(count)),
	}), nil)
}

func (s *System) tickEarlyMarriageFrictionAndFlingPruning(ctx *kernel.TickContext, actor *kernel.Entity, actorPC modern.PersonComponent) {
	ws := ctx.State
	// Early mid-pregnancy marriage friction interrupt (within first 18 months).
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		rel := ws.Graph.Get(e.ID)
		if rel == nil || !modern.HasRelationTag(rel, "origin:mid_pregnancy") || modern.HasRelationTag(rel, "mid_preg_friction_fired") {
			continue
		}
		since := kernel.Tick(rel.Meta[modern.MetaStageSince])
		if since == 0 {
			since = rel.CreatedAt
		}
		if ws.Clock.Tick <= since+18 && rel.Meta[modern.MetaStrain] >= 25 && len(ws.PendingInterrupts) == 0 {
			modern.SetRelationTag(rel, "mid_preg_friction_fired")
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRomanceEarlyMarriageFriction, ws.Clock.Tick),
				StoryletID: modern.StoryletRomanceEarlyMarriageFriction,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   rel.OtherEnd(actor.ID),
				Title:      kernel.NewTextRef("modern.story.early_marriage_friction.title", nil),
				Body:       kernel.NewTextRef("modern.story.early_marriage_friction.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rel.OtherEnd(actor.ID))}),
				Choices: []kernel.InterruptChoice{
					{ID: "embrace_counseling", Label: kernel.NewTextRef("modern.story.early_marriage_friction.choice_counsel", nil)},
					{ID: "set_patient_boundaries", Label: kernel.NewTextRef("modern.story.early_marriage_friction.choice_boundaries", nil)},
					{ID: "withdraw_emotionally", Label: kernel.NewTextRef("modern.story.early_marriage_friction.choice_withdraw", nil)},
				},
			})
			break
		}
	}

	// Quarterly fade of childless non-affair RelFling idle >= 6m.
	if ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		actorChildren := make(map[kernel.EntityID]bool)
		for _, ce := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
			actorChildren[ce.To] = true
		}
		for _, e := range slices.Clone(ws.Graph.Outgoing(actor.ID, kernel.RelFling)) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil || modern.RelationMode(rel) == modern.RelModeAffairSecret {
				continue
			}
			otherID := rel.OtherEnd(actor.ID)
			if actorPC.PregnancyPartnerID == otherID {
				continue
			}
			other := ws.Entities.Get(otherID)
			if other != nil {
				if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); okO && opc.PregnancyPartnerID == actor.ID {
					continue
				}
				sharedChild := false
				for _, oce := range ws.Graph.Outgoing(otherID, kernel.RelChild) {
					if actorChildren[oce.To] {
						sharedChild = true
						break
					}
				}
				if sharedChild {
					continue
				}
			}
			lastTick := kernel.Tick(rel.Meta[modern.MetaLastInteractTick])
			if lastTick == 0 {
				lastTick = rel.CreatedAt
			}
			if ws.Clock.Tick >= lastTick+6 {
				ws.Graph.Remove(rel.ID)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.fling_faded", map[string]kernel.ParamValue{
					"Target": kernel.EntityParam(otherID),
				}), nil)
			}
		}
	}
}

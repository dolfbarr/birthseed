package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// QuerySocial returns the active actor's categorized social graph, compatibility details, dating state, and 3 cohort peers.
func (e *Engine) QuerySocial(lang string) SocialView {
	ws := e.State
	v := SocialView{}
	if ws.ActiveActorID == 0 {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	var actorPC modern.PersonComponent
	var actorCar modern.CareerComponent
	var actorHob modern.HobbiesComponent
	var socProf modern.SocialProfileComponent
	if actor != nil {
		actorPC, _, _ = kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC)
		actorCar, _, _ = kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		actorHob, _, _ = kernel.GetComponent[modern.HobbiesComponent](actor, e.Components, modern.CompHobbies)
		socProf, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
	}
	modern.NormalizeDatingProfile(&socProf.DatingProfile, actorPC.AgeYears)

	seen := make(map[kernel.EntityID]bool)
	appMatchCount := 0
	alimonyTargets := make(map[kernel.EntityID]bool)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ws.ActiveActorID && c.Kind == "alimony" {
			alimonyTargets[c.Payee] = true
		}
	}
	addRel := func(rel *kernel.Relation, isPeer bool) {
		otherID := rel.OtherEnd(ws.ActiveActorID)
		if seen[otherID] {
			return
		}
		ent := ws.Entities.Get(otherID)
		if ent == nil || ent.Kind != kernel.KindPerson {
			return
		}
		seen[otherID] = true
		if rel.Kind == kernel.RelAppMatch && ent.Alive {
			appMatchCount++
		}
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
		modern.EnsurePersonIdentity(ws.Seed, otherID, &pc)
		cityName := ""
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		nat := e.resolveDisplayNationality(lang, ws, pc)
		traitsText := make([]string, 0, len(pc.Traits))
		for _, tr := range pc.Traits {
			traitsText = append(traitsText, e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.trait."+tr, nil), otherID, 0))
		}
		relKind := rel.Kind
		if pc.IsPeer || isPeer {
			relKind = "peer"
		} else if rel.Kind == kernel.RelParent {
			if slices.Contains(rel.Tags, "mother") {
				relKind = "mother"
			} else if slices.Contains(rel.Tags, "father") {
				relKind = "father"
			}
		}
		schoolKey := pc.SchoolStatus
		if schoolKey == "" {
			if pc.AgeYears < 6 {
				schoolKey = modern.SchoolStatusNotYet
			} else if pc.AgeYears < 18 {
				schoolKey = modern.SchoolStatusEnrolled
			} else {
				schoolKey = modern.SchoolStatusCompleted
			}
		}
		childPlan := pc.ChildSchoolPlan
		if childPlan == "" {
			childPlan = modern.ChildSchoolPublic
		}
		tCar, _, _ := kernel.GetComponent[modern.CareerComponent](ent, e.Components, modern.CompCareer)
		tHob, _, _ := kernel.GetComponent[modern.HobbiesComponent](ent, e.Components, modern.CompHobbies)
		occupationText := ""
		if pc.Retired {
			if lang == "ru" {
				occupationText = "На пенсии"
			} else {
				occupationText = "Retired"
			}
		} else if tCar.EmployerID != 0 && tCar.CareerDefID != "" {
			occupationText = e.ResolveCareerRoleLabelForEntity(lang, tCar.CareerDefID, tCar.SectorID, otherID)
		} else {
			switch rel.Kind {
			case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor, kernel.RelProtege, kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro, kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial:
				occupationText = e.ResolveRelationLabel(lang, rel.Kind, ws.ActiveActorID, otherID)
			}
		}
		nwUSD := e.NetWorthUSD(otherID)
		exactFin := modern.IsBloodRelativeKind(rel.Kind) || rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner ||
			(rel.Kind == kernel.RelPartner && (modern.RelationStage(rel) == modern.StageCohabiting || modern.RelationStage(rel) == modern.StageCohabitingCommon || modern.RelationStage(rel) == modern.StageEngaged)) ||
			rel.Strength >= 75
		finText := ""
		if exactFin {
			finText = e.FormatDisplayMoney(nwUSD, kernel.ReserveCurrency)
		} else {
			tierKey := "ui.wealth_tier.modest"
			switch {
			case nwUSD >= 200_000_000:
				tierKey = "ui.wealth_tier.wealthy"
			case nwUSD >= 35_000_000:
				tierKey = "ui.wealth_tier.affluent"
			case nwUSD >= 5_000_000:
				tierKey = "ui.wealth_tier.comfortable"
			}
			finText = e.RenderTextRef(lang, kernel.NewTextRef(tierKey, nil))
		}
		pin := modern.PinNormal
		if socProf.ContactPins != nil {
			pin = modern.NormalizePinLevel(socProf.ContactPins[otherID])
		}
		inf := 0.45
		if rel.Meta != nil && rel.Meta[modern.MetaInfluence] > 0 {
			inf = rel.Meta[modern.MetaInfluence]
		}
		reachKey := modern.ReachTierKeyForInfluence(inf)
		favor := 0.0
		rivScore := 0.0
		if rel.Meta != nil {
			favor = rel.Meta[modern.MetaFavor]
			rivScore = rel.Meta[modern.MetaRivalry]
		}

		cat := modern.ClassifyContactCategory(rel, ent.Alive)
		stage := modern.RelationStage(rel)
		stageText := ""
		if stage != "" {
			stageText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern."+strings.ReplaceAll(stage, ":", "."), nil), otherID, 0)
		}
		origin := modern.RelationOrigin(rel)
		originText := ""
		if origin != "" {
			originText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.origin."+origin, nil), otherID, 0)
		}
		intent := modern.RelationIntent(rel)
		intentText := ""
		if intent != "" {
			intentText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.dating.intent."+intent, nil), otherID, 0)
		}
		genderText := ""
		if pc.GenderIdentity != "" {
			genderText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.gender."+pc.GenderIdentity, nil), otherID, 0)
		}
		orientText := ""
		if pc.RomanticOrientation != "" {
			orientText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.orient."+pc.RomanticOrientation, nil), otherID, 0)
		}

		// PT-22/PT-45: Compatibility is not applicable for deceased NPCs or blood relatives (never emit fake "0% Low").
		compatApplicable := ent.Alive && !modern.IsBloodRelativeKind(rel.Kind)
		var compatScore float64
		var compatTier string
		var compatTierText string
		var compatEligible bool
		var factorViews []CompatFactorView
		if compatApplicable && pc.AgeYears >= 18 && actorPC.AgeYears >= 18 {
			compRes := modern.ComputeCompatibility(modern.CompatibilityInput{
				Seed: ws.Seed, ActorID: ws.ActiveActorID, TargetID: otherID,
				Actor: actorPC, Target: pc,
				ActorCareer: actorCar, TargetCareer: tCar,
				ActorHobbies: actorHob, TargetHobbies: tHob,
				ActorIntent: socProf.DatingProfile.Intent, TargetIntent: intent,
				CurrentTick: ws.Clock.Tick,
			})
			// V32-SIM-25: Suppress fake "0% Low" compatibility on platonic incompatible-orientation or minor contacts.
			if compRes.Eligible {
				compatScore = compRes.Score
				compatEligible = true
				if rel.Meta[modern.MetaCompatibility] > 0 && rel.Kind == kernel.RelAppMatch {
					compatScore = rel.Meta[modern.MetaCompatibility]
				}
				compatTier = modern.CompatTierForScore(compatScore)
				compatTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.compat_tier."+compatTier, nil))
				for _, f := range compRes.Factors {
					sign := "+"
					if f.Delta < 0 {
						sign = ""
					}
					factorViews = append(factorViews, CompatFactorView{
						Key:       f.Key,
						Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.compat_factor."+f.Key, nil)),
						Delta:     f.Delta,
						DeltaText: fmt.Sprintf("%s%.0f", sign, f.Delta),
					})
				}
			}
		}
		isSameCity := actorPC.ResidenceCityID != 0 && pc.ResidenceCityID == actorPC.ResidenceCityID
		isLDR := !isSameCity && pc.ResidenceCityID != 0 && actorPC.ResidenceCityID != 0 &&
			(rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner || rel.Kind == kernel.RelPartner) &&
			stage != modern.StageDivorced && stage != modern.StageWidowed && stage != modern.StageBrokenUp

		monthsStage := 0
		if ws.Clock.Tick > kernel.Tick(rel.Meta[modern.MetaStageSince]) {
			monthsStage = int(ws.Clock.Tick - kernel.Tick(rel.Meta[modern.MetaStageSince]))
		}
		monthsRom := monthsStage
		if rel.Meta[modern.MetaRomanceSince] > 0 && ws.Clock.Tick > kernel.Tick(rel.Meta[modern.MetaRomanceSince]) {
			monthsRom = int(ws.Clock.Tick - kernel.Tick(rel.Meta[modern.MetaRomanceSince]))
		}
		hasMar, _ := modern.HasActiveLegalMarriage(ws, ws.ActiveActorID)
		canMarryDirect := !hasMar && ent.Alive && pc.AgeYears >= 18 && actorPC.AgeYears >= 18 &&
			rel.Kind == kernel.RelPartner &&
			(stage == modern.StageEngaged || ((stage == modern.StageCohabiting || stage == modern.StageCohabitingCommon || stage == modern.StageExclusive) && rel.Strength >= 75))
		relMode := modern.RelationMode(rel)
		relModeText := e.RenderTextRef(lang, kernel.NewTextRef("modern.rel.mode."+relMode, nil))
		disp, hasDisp := modern.GetDisputeForPartner(socProf.ActiveDisputes, otherID)
		dispTopicText := ""
		if hasDisp && disp.Topic != "" {
			dispTopicText = e.RenderTextRef(lang, kernel.NewTextRef("modern.dispute.topic."+disp.Topic, nil))
		}

		cResISO := e.countryISO3For(ws, actorPC.ResidenceCountryID, actorPC.CitizenshipCountryID)
		cCityDefID := ""
		if cEnt := ws.Entities.Get(actorPC.ResidenceCityID); cEnt != nil {
			cCityDefID = cEnt.DefID
		}
		herInline, _ := e.formatHeritageSummary(lang, pc.Heritage)
		_, _, beliefSum := e.formatBeliefSummary(lang, pc.ReligionID, pc.Religiosity)
		lawChip := partnerHostLawChip(e, lang, ws, actor, rel, actorPC, pc, cResISO, cCityDefID)
		coParentName := ""
		if rel.Kind == kernel.RelChild {
			var cpID kernel.EntityID
			if rel.Meta != nil && rel.Meta["coparent_id"] > 0 {
				cpID = kernel.EntityID(rel.Meta["coparent_id"])
			}
			if cpID == 0 {
				for _, pe := range ws.Graph.Outgoing(otherID, kernel.RelParent) {
					if pe.To != 0 && pe.To != actor.ID {
						cpID = pe.To
						break
					}
				}
			}
			if cpID != 0 {
				if cpEnt := ws.Entities.Get(cpID); cpEnt != nil {
					coParentName = e.RenderTextRef(lang, cpEnt.NameRef)
				}
			}
		}

		var deathCauseKey, deathCauseText string
		var deathYear int
		if !ent.Alive {
			deathCauseKey = pc.DeathCauseKey
			if deathCauseKey == "" {
				deathCauseKey = modern.DeathCauseUnknown
			}
			deathCauseText = e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.death_cause."+deathCauseKey, nil), otherID, 0)
			if pc.DeathTick > 0 {
				deathYear = ws.Clock.Year(pc.DeathTick)
			}
		}

		isImmediateFam := modern.IsBloodRelativeKind(rel.Kind) || rel.Kind == kernel.RelSpouse || rel.Kind == kernel.RelCivilPartner
		typProj := e.ProjectNPCTypology(lang, pc, rel.Strength, false, isImmediateFam)

		row := SocialContactRow{
			PersonID:              otherID,
			Name:                  e.RenderTextRef(lang, ent.NameRef),
			Nationality:           nat,
			Relation:              rel.Kind,
			RelationText:          e.ResolveRelationLabel(lang, relKind, ws.ActiveActorID, otherID),
			Category:              cat,
			CategoryText:          e.RenderTextRef(lang, kernel.NewTextRef("modern.contact_cat."+cat, nil)),
			Stage:                 stage,
			StageText:             stageText,
			Origin:                origin,
			OriginText:            originText,
			Gender:                pc.GenderIdentity,
			GenderText:            genderText,
			Orientation:           pc.RomanticOrientation,
			OrientationText:       orientText,
			AgeYears:              pc.AgeYears,
			CityName:              cityName,
			Strength:              rel.Strength,
			Romance:               rel.Meta[modern.MetaRomance],
			Strain:                rel.Meta[modern.MetaStrain],
			Compatibility:         compatScore,
			CompatUncertainty:     rel.Meta[modern.MetaCompatUncertainty],
			CompatTier:            compatTier,
			CompatTierText:        compatTierText,
			CompatFactors:         factorViews,
			IsRomanticEligible:    ent.Alive && pc.AgeYears >= 18 && !modern.HasForbiddenRomanticEdgeInCountry(ws.Graph, ws.ActiveActorID, otherID, resolveCountryISO3(ws, e.Components, actorPC.ResidenceCountryID)) && compatEligible,
			IsSameCity:            isSameCity,
			IsLDR:                 isLDR,
			VerifiedVideo:         modern.HasRelationTag(rel, "verified_video"),
			ValuesChecked:         modern.HasRelationTag(rel, "values_checked"),
			StatedIntent:          intent,
			StatedIntentText:      intentText,
			MonthsInStage:         monthsStage,
			MonthsInRomance:       monthsRom,
			CanMarryDirect:        canMarryDirect,
			HasPrenup:             modern.HasRelationTag(rel, "prenup"),
			InCounseling:          kernel.Tick(rel.Meta[modern.MetaCounselingUntil]) > ws.Clock.Tick,
			LDRTravelActive:       rel.Meta[modern.MetaLDRTravelActive] > 0,
			HasActiveDispute:      hasDisp,
			DisputeTopic:          disp.Topic,
			DisputeTopicText:      dispTopicText,
			DisputeSeverity:       disp.Severity,
			AlimonyActive:         alimonyTargets[otherID],
			RelMode:               relMode,
			RelModeText:           relModeText,
			IsSecretAffair:        relMode == modern.RelModeAffairSecret,
			IsPregnant:            pc.PregnancyMonthsLeft > 0,
			PregnancyMonthsLeft:   pc.PregnancyMonthsLeft,
			NetWorthUSD:           nwUSD,
			IsPeer:                pc.IsPeer || isPeer,
			Alive:                 ent.Alive,
			Traits:                slices.Clone(pc.Traits),
			TraitsText:            traitsText,
			SchoolStatusText:      e.RenderTextRefForEntity(lang, kernel.NewTextRef("modern.school."+schoolKey, nil), otherID, 0),
			ChildSchoolPlan:       childPlan,
			ChildSchoolPlanText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.child_school."+childPlan, nil)),
			OccupationText:        occupationText,
			Circle:                modern.CircleForRelation(rel),
			PinLevel:              pin,
			PinLevelText:          e.RenderTextRef(lang, kernel.NewTextRef("modern.pin."+pin, nil)),
			ReachTierKey:          reachKey,
			ReachTierText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.reach."+reachKey, nil)),
			Influence:             inf,
			FavorBalance:          favor,
			RivalryScore:          rivScore,
			FinancesText:          finText,
			ExactFinancesKnown:    exactFin,
			HeritageInline:        herInline,
			BeliefSummary:         beliefSum,
			DiscreetActive:        slices.Contains(rel.Tags, "discreet_mode"),
			IsCivilUnion:          rel.Kind == kernel.RelCivilPartner,
			HostLawChip:           lawChip,
			CoParentName:          coParentName,
			DeathCauseKey:         deathCauseKey,
			DeathCauseText:        deathCauseText,
			DeathYear:             deathYear,
			TypologyFogTier:       typProj.FogTier,
			TypologyBadge:         typProj.Badge,
			TypologyColorHex:      typProj.ColorHex,
			TypologyArchetype:     typProj.ArchetypeCode,
			TypologyArchetypeName: typProj.ArchetypeName,
			TypologyAxes:          typProj.Axes,
		}
		if ent.Alive && !row.IsPeer {
			row.AvailableActions = e.buildContactActionHints(lang, rel, actorPC, row)
		}
		if !row.Alive {
			v.Memorial = append(v.Memorial, row)
		} else if row.IsPeer {
			v.Peers = append(v.Peers, row)
		} else {
			v.Contacts = append(v.Contacts, row)
		}
	}
	for _, kind := range []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch, kernel.RelExSpouse, kernel.RelExPartner,
		kernel.RelChild, kernel.RelFriend, kernel.RelAcquaintance,
		kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor,
		kernel.RelBoss, kernel.RelColleague, kernel.RelMentor, kernel.RelProtege,
		kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro,
		kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial,
		kernel.RelGuardian, kernel.RelRival,
	} {
		for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kind) {
			addRel(edge, false)
		}
	}
	// SA-54: Random stranger RelPeer (cohort peers) mechanic retired — never surface unprompted stranger peers in Social/Contacts.
	// Preserve canonical categorized order (Family [Mother, Father first!], Partner & Dating, Friends, Work & Boss, Useful & Hobby).
	catOrder := func(r SocialContactRow) int {
		switch r.Category {
		case modern.ContactCatFamily:
			if r.Relation == kernel.RelParent {
				return 0
			}
			return 1
		case modern.ContactCatPartnerDating:
			return 2
		case modern.ContactCatFriends:
			return 3
		case modern.ContactCatWorkBoss:
			return 4
		case modern.ContactCatUsefulHobby:
			return 5
		default:
			return 6
		}
	}
	slices.SortStableFunc(v.Contacts, func(a, b SocialContactRow) int {
		return cmp.Compare(catOrder(a), catOrder(b))
	})

	if actor, pc, city, cc, err := e.activeActorContext(ws); err == nil {
		gift := e.giftSupportCost(ws, city, cc)
		v.GiftCostLocal = gift
		v.GiftCurrency = cc.Currency
		v.GiftCostText = e.FormatDisplayMoney(gift, cc.Currency)
		v.CanAffordGift = pc.AgeYears >= 18 && canAffordWithAutoFX(ws, actor.ID, cc.Currency, cc.Currency, gift)

		boostFee := datingBoostMonthlyFee(ws, city, cc)
		v.DatingProfile = DatingProfileView{
			Active:             socProf.DatingProfile.Active,
			PausedForExclusive: socProf.DatingProfile.PausedForExclusive,
			PlatformStyle:      socProf.DatingProfile.PlatformStyle,
			PlatformText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.platform."+socProf.DatingProfile.PlatformStyle, nil)),
			Intent:             socProf.DatingProfile.Intent,
			IntentText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.intent."+socProf.DatingProfile.Intent, nil)),
			MinAge:             socProf.DatingProfile.MinAge,
			MaxAge:             socProf.DatingProfile.MaxAge,
			SearchRadius:       socProf.DatingProfile.SearchRadius,
			SearchRadiusText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.radius."+socProf.DatingProfile.SearchRadius, nil)),
			BioPresentation:    socProf.DatingProfile.BioPresentation,
			BioText:            e.RenderTextRef(lang, kernel.NewTextRef("modern.dating.bio."+socProf.DatingProfile.BioPresentation, nil)),
			BoostActive:        socProf.DatingProfile.BoostActive,
			BoostFeeLocal:      boostFee,
			BoostCurrency:      cc.Currency,
			BoostFeeText:       e.FormatDisplayMoney(boostFee, cc.Currency),
			FilterSharedHobby:  socProf.DatingProfile.FilterSharedHobby,
			FilterEducation:    socProf.DatingProfile.FilterEducation,
			FilterFamilyPlans:  socProf.DatingProfile.FilterFamilyPlans,
			ActiveMatchCount:   appMatchCount,
			MaxMatchCount:      modern.MaxDatingQueue,
			BandwidthCost:      modern.DatingProfileBWCost,
		}
		togRaw, _ := MarshalPayload(ManageDatingProfilePayload{Action: "toggle"})
		prevTog := e.Preview(lang, kernel.CommandEnvelope{Type: CmdManageDatingProfile, Payload: togRaw})
		v.DatingProfile.Eligible = prevTog.Valid || socProf.DatingProfile.Active
		if !v.DatingProfile.Eligible {
			v.DatingProfile.BlockReason = prevTog.ErrorText
		}
		finMode := modern.NormalizeFinanceMode(socProf.HouseholdFinanceMode)
		v.HouseholdFinanceMode = finMode
		v.HouseholdFinanceModeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.finance_mode."+finMode, nil))
		v.FinanceSupporterID = socProf.FinanceSupporterID
		v.DependentAllowanceFrac = socProf.DependentAllowanceFrac
		v.ActiveDisputes = slices.Clone(socProf.ActiveDisputes)
		law := modern.MaritalLawProfileForISO(cc.ISO3)
		v.MaritalPropText = e.RenderTextRef(lang, kernel.NewTextRef("modern.marital_prop."+law.MaritalProp, nil))
		v.DivorceAccess = law.DivorceAccess
		v.DivorceAccessText = e.RenderTextRef(lang, kernel.NewTextRef("modern.divorce_access."+law.DivorceAccess, nil))
		stance := modern.NormalizeContraceptionStance(pc.ContraceptionStance)
		v.ContraceptionStance = stance
		v.ContraceptionText = e.RenderTextRef(lang, kernel.NewTextRef("modern.contraception."+stance, nil))
		v.ActorPregnancyMonths = pc.PregnancyMonthsLeft
		v.ActorPregnancyFetuses = pc.PregnancyFetusCount
		v.ActorTryingToConceive = pc.TryingToConceive
		v.ActorPrenatalPrepTier = modern.NormalizePrenatalPrepTier(pc.PrenatalPrepTier)
		if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
			v.ParentalLeaveMonthsLeft = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
			v.ParentalLeavePayPct = int(math.Round(pc.ParentalLeavePayRatio * 100))
		}
		if socProf.ActiveIVF != nil {
			v.ActiveIVFMonthsLeft = socProf.ActiveIVF.MonthsLeft
		}
		if socProf.ActiveSurrogacy != nil {
			v.ActiveSurrogacyMonthsLeft = socProf.ActiveSurrogacy.MonthsLeft
		}
		if socProf.ActiveAdoption != nil {
			v.ActiveAdoptionMonthsLeft = socProf.ActiveAdoption.MonthsLeft
		}
		v.HasActiveAffair = modern.HasActiveAffairEdge(ws, actor.ID)
		v.CommittedPartnerCount = modern.CountCommittedPartners(ws, actor.ID)
		hasPartner := hasLivingPartnerInState(ws, actor.ID)
		v.CirclePriorities = modern.NormalizeCirclePriorities(socProf.CirclePriorities, hasPartner)
		v.CircleBW, v.VIPPinBW, v.VIPPinCount = modern.ComputeSocialCirclesBW(socProf, pc.AgeYears, hasPartner)
		fxRate := ws.Ledger.FXRates[cc.Currency]
		if fxRate <= 0 {
			fxRate = 1.0
		}
		_, hubTier := modern.ComputeCityHubScore(city, fxRate, false)
		v.CityHubTier = hubTier
		v.CityHubText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.city_hub.tier%d", hubTier), nil))
		v.ActiveLetters = slices.Clone(socProf.ActiveLetters)
		v.ActiveInvestorOffer = socProf.ActiveInvestorOffer
		v.Apprenticeship = socProf.Apprenticeship
	}
	return v
}

func (e *Engine) buildContactActionHints(lang string, rel *kernel.Relation, actorPC modern.PersonComponent, row SocialContactRow) []ContactActionHint {
	if actorPC.AgeYears < 18 {
		return nil
	}
	var hints []ContactActionHint
	addHint := func(kind, cmdType, title string, payload any) {
		raw, _ := MarshalPayload(payload)
		prev := e.Preview(lang, kernel.CommandEnvelope{Type: cmdType, Payload: raw})
		hints = append(hints, ContactActionHint{
			Kind:           kind,
			CommandType:    cmdType,
			Title:          title,
			BadgeText:      prev.BadgeText,
			Enabled:        prev.Valid,
			DurationMonths: prev.DurationMonths,
			Payload:        raw,
		})
	}
	if row.AgeYears < 18 {
		if rel.Kind == kernel.RelChild {
			nextPlan := modern.ChildSchoolTutored
			switch row.ChildSchoolPlan {
			case modern.ChildSchoolTutored:
				nextPlan = modern.ChildSchoolPrivate
			case modern.ChildSchoolPrivate:
				nextPlan = modern.ChildSchoolPublic
			}
			addHint("child_school", CmdSetChildSchool, e.RenderTextRef(lang, kernel.NewTextRef("modern.child_school."+nextPlan, nil)), SetChildSchoolPayload{ChildID: row.PersonID, Plan: nextPlan})
			addHint("mentor_child", CmdMentorChild, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.mentor_child", nil)), MentorChildPayload{ChildID: row.PersonID, Kind: modern.ParentMentorHomework})
			addHint("child_focus", CmdSetChildFocus, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.set_child_focus", nil)), SetChildFocusPayload{ChildID: row.PersonID, Focus: modern.ChildFocusAcademics})
		}
		return hints
	}
	if rel.Kind == kernel.RelParent && !modern.IsEstrangedEdge(rel) {
		if pEnt := e.State.Entities.Get(row.PersonID); pEnt != nil && pEnt.Alive {
			ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
			phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, e.Components, modern.CompHealth)
			curMode := modern.GetParentCareMode(actorPC, row.PersonID)
			if okP && modern.IsParentElderCareEligible(ppc, phc, curMode) {
				nextMode := modern.ParentCareInHomeAide
				if curMode == modern.ParentCareInHomeAide {
					nextMode = modern.ParentCareFacility
				}
				addHint("parent_care", CmdSetParentCare, e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+nextMode, nil)), SetParentCarePayload{ParentID: row.PersonID, Mode: nextMode})
			}
		}
	}

	switch rel.Kind {
	case kernel.RelAppMatch:
		addHint("casual_chat", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.casual_chat", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "casual_chat"})
		addHint("values_check", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.values_check", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "values_check"})
		if !row.VerifiedVideo {
			addHint("verify_video", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.verify_video", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "verify_video"})
		}
		addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
		addHint("unmatch", CmdDatingMessage, e.RenderTextRef(lang, kernel.NewTextRef("modern.dating_msg.unmatch", nil)), DatingMessagePayload{TargetID: row.PersonID, Kind: "unmatch"})
	case kernel.RelFling:
		addHint("fling_encounter", CmdFlingEncounter, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.fling_encounter", nil)), FlingEncounterPayload{TargetID: row.PersonID})
		addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
		if row.IsRomanticEligible {
			if primRel, primMode := v0122ActivePrimaryEdge(e.State, e.State.ActiveActorID); primRel != nil && primMode == modern.RelModeMonogamous && !modern.HasActiveAffairEdge(e.State, e.State.ActiveActorID) {
				addHint("start_affair", CmdStartAffair, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.start_affair", nil)), StartAffairPayload{TargetID: row.PersonID})
			} else if primRel != nil && (primMode == modern.RelModeOpen || primMode == modern.RelModePolyPrimary) && modern.CountCommittedPartners(e.State, e.State.ActiveActorID) < 3 {
				addHint("add_poly_partner", CmdAddPolyPartner, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.add_poly_partner", nil)), AddPolyPartnerPayload{TargetID: row.PersonID})
			}
		}
		addHint("break_up", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.break_up", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "break_up"})
	case kernel.RelPartner:
		addHint("date_night", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.date_night", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "date_night"})
		switch row.Stage {
		case modern.StageDating, modern.StageCasual:
			addHint("become_exclusive", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.become_exclusive", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "become_exclusive"})
		case modern.StageExclusive, modern.StageSteadyNonMarital:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			addHint("cohabit", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.cohabit", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "cohabit"})
			if !row.IsSecretAffair {
				addHint("propose", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.propose", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "propose"})
			}
		case modern.StageCohabiting, modern.StageCohabitingCommon:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			addHint("propose", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.propose", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "propose"})
		case modern.StageEngaged:
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			if !row.HasPrenup {
				addHint("draft_prenup", CmdDraftPrenup, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.draft_prenup", nil)), DraftPrenupPayload{TargetID: row.PersonID})
			}
			addHint("marry", CmdMarry, e.ResolveRelationLabel(lang, kernel.RelSpouse, e.State.ActiveActorID, row.PersonID), MarryPayload{TargetID: row.PersonID})
		}
		if row.RelMode == modern.RelModeMonogamous && !row.IsSecretAffair && row.Stage != modern.StageDating && row.Stage != modern.StageCasual {
			addHint("propose_open_rel", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_open_rel", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModeOpen})
			addHint("propose_poly_primary", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_poly_primary", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModePolyPrimary})
		} else if row.RelMode == modern.RelModeOpen || row.RelMode == modern.RelModePolyPrimary {
			addHint("close_relationship", CmdCloseRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.close_relationship", nil)), CloseRelationshipPayload{TargetID: row.PersonID})
		}
		if row.HasActiveDispute {
			addHint("resolve_dispute", CmdResolveDispute, e.RenderTextRef(lang, kernel.NewTextRef("ui.dispute.title", nil)), ResolveDisputePayload{PartnerID: row.PersonID, ActionKind: modern.DisputeActCompromise})
		}
		if row.Strain >= 25 && !row.InCounseling {
			addHint("counseling", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.counseling", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "counseling"})
		}
		if row.IsLDR || row.LDRTravelActive {
			addHint("toggle_ldr_travel", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.toggle_ldr_travel", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "toggle_ldr_travel"})
		}
		if row.Stage != modern.StageEngaged && row.CanMarryDirect {
			addHint("marry", CmdMarry, e.ResolveRelationLabel(lang, kernel.RelSpouse, e.State.ActiveActorID, row.PersonID), MarryPayload{TargetID: row.PersonID})
		}
		if row.CanMarryDirect && (row.Stage == modern.StageEngaged || row.Stage == modern.StageCohabiting || row.Stage == modern.StageExclusive) {
			rawCU, _ := MarshalPayload(EnterCivilUnionPayload{TargetID: row.PersonID})
			if prevCU := e.Preview(lang, kernel.CommandEnvelope{Type: CmdEnterCivilUnion, Payload: rawCU}); prevCU.Valid {
				addHint("enter_civil_union", CmdEnterCivilUnion, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.enter_civil_union", nil)), EnterCivilUnionPayload{TargetID: row.PersonID})
			}
		}
		rawDM, _ := MarshalPayload(ToggleDiscreetModePayload{TargetID: row.PersonID})
		if prevDM := e.Preview(lang, kernel.CommandEnvelope{Type: CmdToggleDiscreetMode, Payload: rawDM}); prevDM.Valid {
			addHint("toggle_discreet_mode", CmdToggleDiscreetMode, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil)), ToggleDiscreetModePayload{TargetID: row.PersonID})
		}
		addHint("break_up", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.break_up", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "break_up"})
	case kernel.RelSpouse, kernel.RelCivilPartner:
		if row.Stage != modern.StageSeparated && row.Stage != modern.StageDivorced && row.Stage != modern.StageWidowed {
			if tEnt := e.State.Entities.Get(row.PersonID); tEnt != nil && tEnt.Alive {
				if tpc, okT, _ := kernel.GetComponent[modern.PersonComponent](tEnt, e.Components, modern.CompPerson); okT {
					if tpc.ResidenceCountryID != 0 && actorPC.ResidenceCountryID != 0 && tpc.ResidenceCountryID != actorPC.ResidenceCountryID {
						addHint("sponsor_relative_visa", CmdSponsorRelativeVisa, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.sponsor_relative_visa", nil)), SponsorRelativeVisaPayload{RelativeID: row.PersonID})
					} else if tpc.ResidenceCountryID == actorPC.ResidenceCountryID && tpc.ResidenceCityID != actorPC.ResidenceCityID {
						addHint("move_in", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.cohabit", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "move_in"})
					}
				}
			}
		}
		rawDM2, _ := MarshalPayload(ToggleDiscreetModePayload{TargetID: row.PersonID})
		if prevDM := e.Preview(lang, kernel.CommandEnvelope{Type: CmdToggleDiscreetMode, Payload: rawDM2}); prevDM.Valid {
			addHint("toggle_discreet_mode", CmdToggleDiscreetMode, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil)), ToggleDiscreetModePayload{TargetID: row.PersonID})
		}
		if row.HasActiveDispute {
			addHint("resolve_dispute", CmdResolveDispute, e.RenderTextRef(lang, kernel.NewTextRef("ui.dispute.title", nil)), ResolveDisputePayload{PartnerID: row.PersonID, ActionKind: modern.DisputeActCompromise})
		}
		if row.Stage == modern.StageSeparated {
			addHint("reconcile", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.reconcile", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "reconcile"})
			addHint("divorce", CmdDivorce, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.divorce", nil)), DivorcePayload{SpouseID: row.PersonID})
		} else if row.Stage != modern.StageDivorced && row.Stage != modern.StageWidowed {
			addHint("date_night", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.date_night", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "date_night"})
			addHint("shared_trip", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.shared_trip", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "shared_trip"})
			if row.Strain >= 25 && !row.InCounseling {
				addHint("counseling", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.counseling", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "counseling"})
			}
			if row.IsLDR || row.LDRTravelActive {
				addHint("toggle_ldr_travel", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.toggle_ldr_travel", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "toggle_ldr_travel"})
			}
			switch row.RelMode {
			case modern.RelModeMonogamous:
				addHint("propose_open_rel", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_open_rel", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModeOpen})
				addHint("propose_poly_primary", CmdProposeOpenRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.propose_poly_primary", nil)), ProposeOpenRelPayload{TargetID: row.PersonID, TargetMode: modern.RelModePolyPrimary})
			case modern.RelModeOpen, modern.RelModePolyPrimary:
				addHint("close_relationship", CmdCloseRelationship, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.close_relationship", nil)), CloseRelationshipPayload{TargetID: row.PersonID})
			}
			addHint("separate", CmdSeparate, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.separate", nil)), SeparatePayload{SpouseID: row.PersonID})
		}
	case kernel.RelExPartner:
		addHint("rekindle", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.rekindle", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "rekindle"})
	default:
		if row.IsRomanticEligible {
			addHint("ask_out", CmdRomanceAction, e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.ask_out", nil)), RomanceActionPayload{TargetID: row.PersonID, Kind: "ask_out"})
			addHint("fling_encounter", CmdFlingEncounter, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.fling_encounter", nil)), FlingEncounterPayload{TargetID: row.PersonID})
			if primRel, primMode := v0122ActivePrimaryEdge(e.State, e.State.ActiveActorID); primRel != nil && primMode == modern.RelModeMonogamous && !modern.HasActiveAffairEdge(e.State, e.State.ActiveActorID) && modern.RelationStage(primRel) != modern.StageDating && modern.RelationStage(primRel) != modern.StageCasual {
				addHint("start_affair", CmdStartAffair, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.start_affair", nil)), StartAffairPayload{TargetID: row.PersonID})
			} else if primRel != nil && (primMode == modern.RelModeOpen || primMode == modern.RelModePolyPrimary) && modern.CountCommittedPartners(e.State, e.State.ActiveActorID) < 3 {
				addHint("add_poly_partner", CmdAddPolyPartner, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.add_poly_partner", nil)), AddPolyPartnerPayload{TargetID: row.PersonID})
			}
		}
	}

	// v0.13.0 Reciprocal Networking, Letters, Warm Intros, & Investor Pitch hints.
	if rel.Kind != kernel.RelRival && rel.Kind != kernel.RelAppMatch && rel.Kind != kernel.RelFling {
		giveKind := modern.GiveHelpProject
		switch rel.Kind {
		case kernel.RelProtege:
			giveKind = modern.GiveMentorGuidance
		case kernel.RelClient, kernel.RelMentor, kernel.RelInvestor:
			giveKind = modern.GiveOfferIntro
		case kernel.RelFriend, kernel.RelCoach, kernel.RelServicePro:
			giveKind = modern.GiveWriteReference
		}
		allowGive := true
		if giveKind == modern.GiveHelpProject {
			// QA-24: Filter "Assist on Project" strictly to working-age active professional/career contacts.
			allowGive = false
			if tEnt := e.State.Entities.Get(row.PersonID); tEnt != nil && tEnt.Alive {
				tPC, _, _ := kernel.GetComponent[modern.PersonComponent](tEnt, e.Components, modern.CompPerson)
				tCar, _, _ := kernel.GetComponent[modern.CareerComponent](tEnt, e.Components, modern.CompCareer)
				allowGive = modern.IsEligibleProjectAssistTarget(rel, tPC, tCar, e.actorOwnsBusiness(e.State, row.PersonID))
			}
		}
		if allowGive {
			addHint("network_give", CmdNetworkGive, e.RenderTextRef(lang, kernel.NewTextRef("modern.give."+giveKind, nil)), NetworkGivePayload{TargetID: row.PersonID, Kind: giveKind})
		}
	}
	switch rel.Kind {
	case kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor:
		cat := modern.LetterCareer
		switch rel.Kind {
		case kernel.RelTeacher, kernel.RelCoach:
			cat = modern.LetterUndergrad
		case kernel.RelProfessor:
			cat = modern.LetterGradPhD
		}
		addHint("ask_recommendation", CmdAskRecommendation, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.ask_recommendation", nil)), AskRecommendationPayload{TargetID: row.PersonID, Category: cat})
	}
	switch rel.Kind {
	case kernel.RelProfessor, kernel.RelBoss, kernel.RelMentor, kernel.RelColleague, kernel.RelInvestor, kernel.RelClient, kernel.RelFriend:
		addHint("request_intro", CmdRequestIntro, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.request_intro", nil)), RequestIntroPayload{BrokerID: row.PersonID, TargetKind: kernel.RelMentor})
	}
	if rel.Kind == kernel.RelInvestor {
		addHint("pitch_investor", CmdPitchInvestor, e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.pitch_investor", nil)), PitchInvestorPayload{InvestorID: row.PersonID})
	}
	return hints
}

// QueryBusinesses returns all alive player-owned businesses for the Businesses tab.

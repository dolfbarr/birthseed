package social

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func (s *System) tickPlannedTTCV132(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC *modern.PersonComponent,
) (kernel.EntityID, error) {
	ws := ctx.State
	if !actorPC.TryingToConceive || actorPC.PregnancyMonthsLeft > 0 {
		return 0, nil
	}

	seen := make(map[kernel.EntityID]bool)
	candidates := make([]*kernel.Entity, 0, 4)
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp || st == modern.StageSeparated {
				continue
			}
			other := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if other == nil || !other.Alive || seen[other.ID] {
				continue
			}
			seen[other.ID] = true
			candidates = append(candidates, other)
		}
	}
	slices.SortFunc(candidates, func(a, b *kernel.Entity) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})

	for _, partner := range candidates {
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

		p := modern.MonthlyTTCConceptionProbForPerson(gestPC, gestEnt.BaseStats["core:stat:health"], gestEnt.BaseStats[statStress])
		if gestHC, okGHC, _ := kernel.BorrowComponent[modern.HealthComponent](gestEnt, ctx.Components, modern.CompHealth); okGHC {
			p *= modern.EndoPCOSFertilityMult(gestHC)
		}
		if p > 0 && kernel.SplitRNG(ws.Seed, "ttc_conception_v132", partner.ID, ws.Clock.Tick).Float64() < p {
			iso, reg := "USA", ""
			if cEnt := ws.Entities.Get(gestPC.ResidenceCountryID); cEnt != nil {
				if gcc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC {
					iso, reg = gcc.ISO3, gcc.Region
				}
			}
			fetusCount, zyg := modern.SampleMultipleDelivery(iso, reg, gestPC.AgeYears, false, kernel.SplitRNG(ws.Seed, "ttc_twin_v132", gestEnt.ID, ws.Clock.Tick))
			gestPC.PregnancyMonthsLeft = 9
			gestPC.PregnancyPartnerID = otherEnt.ID
			gestPC.PregnancyFetusCount = fetusCount
			gestPC.PregnancyZygosity = zyg
			gestPC.PregnancyConfirmed = false
			gestPC.PregnancyOrigin = modern.PregnancyOriginNatural
			gestPC.TryingToConceive = false
			otherPC.TryingToConceive = false
			if gestEnt.ID == actor.ID {
				*actorPC = gestPC
			} else {
				*actorPC = otherPC
			}
			if err := kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC); err != nil {
				return partner.ID, err
			}
			if err := kernel.SetComponent(otherEnt, ctx.Components, modern.CompPerson, otherPC); err != nil {
				return partner.ID, err
			}
			ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ttc_conceived", map[string]kernel.ParamValue{
				"Target": kernel.EntityParam(partner.ID),
			}), nil)
		}
		return partner.ID, nil
	}
	return 0, nil
}

func (s *System) tickFamilyBuildingQueuesV132(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC *modern.PersonComponent,
	soc *modern.SocialProfileComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) error {
	ws := ctx.State
	socChanged := false

	// 1. Active IVF 3-month clinic cycle resolution.
	if soc.ActiveIVF != nil {
		ivf := soc.ActiveIVF
		ivf.MonthsLeft--
		socChanged = true
		if ivf.MonthsLeft <= 0 {
			gestEnt := actor
			gestPC := *actorPC
			if ivf.PartnerID != 0 && actorPC.BiologicalSex != modern.BioSexFemale {
				if pEnt := ws.Entities.Get(ivf.PartnerID); pEnt != nil && pEnt.Alive {
					if pPC, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson); okP {
						gestEnt = pEnt
						gestPC = pPC
					}
				}
			}
			okCarry, _ := modern.CanCarryIVF(gestPC, gestEnt.Alive, ws.Clock.Tick, ivf.DonorEgg)
			pIVF := modern.IVFCycleSuccessProb(ivf.EggAgeYears, ivf.DonorEgg, gestEnt.BaseStats["core:stat:health"], gestEnt.BaseStats[statStress])
			if okCarry && kernel.SplitRNG(ws.Seed, "ivf_cycle_v132", gestEnt.ID, ws.Clock.Tick).Float64() < pIVF {
				fetusCount, zyg := modern.SampleMultipleDelivery(cc.ISO3, cc.Region, gestPC.AgeYears, true, kernel.SplitRNG(ws.Seed, "ivf_twin_v132", gestEnt.ID, ws.Clock.Tick))
				gestPC.PregnancyMonthsLeft = 9
				gestPC.PregnancyPartnerID = ivf.PartnerID
				if gestEnt.ID != actor.ID {
					gestPC.PregnancyPartnerID = actor.ID
				}
				gestPC.PregnancyFetusCount = fetusCount
				gestPC.PregnancyZygosity = zyg
				gestPC.PregnancyConfirmed = true
				gestPC.PregnancyOrigin = modern.PregnancyOriginIVF
				gestPC.TryingToConceive = false
				if gestEnt.ID == actor.ID {
					*actorPC = gestPC
				} else if actorPC.TryingToConceive {
					actorPC.TryingToConceive = false
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *actorPC)
				}
				_ = kernel.SetComponent(gestEnt, ctx.Components, modern.CompPerson, gestPC)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ivf_success", map[string]kernel.ParamValue{
					"Count": kernel.IntParam(int64(fetusCount)),
				}), nil)
			} else {
				soc.IVFCyclesAttempted++
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+6, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.ivf_failed", nil), nil)
			}
			soc.ActiveIVF = nil
		}
	}

	// 2. Active Gestational Surrogacy (12-15m match+gestation + 85% first attempt / 4m retry).
	if soc.ActiveSurrogacy != nil {
		surr := soc.ActiveSurrogacy
		surr.MonthsLeft--
		socChanged = true
		if surr.MonthsLeft <= 0 {
			roll := kernel.SplitRNG(ws.Seed, "surr_complete_v132", actor.ID, ws.Clock.Tick).Float64()
			if surr.RetryCount == 0 && roll >= 0.85 {
				surr.RetryCount++
				surr.MonthsLeft = 4
				surr.TotalMonths += 4
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+5, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surrogacy_retry", nil), nil)
			} else {
				childIDs, _ := s.spawnDeliveredChildren(ctx, actor, actorPC, actor, actorPC, surr.PartnerID, surr.PartnerID, 1, "surrogacy", city, cc, hasGeo)
				if surr.ExtraterritorialRisk && hasGeo && cc.TreasuryID != 0 {
					scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					if fine, err := kernel.MulDiv(scaledWage, 50, 100); err == nil && fine > 0 && ws.Ledger.Balance(actor.ID, cc.Currency) >= fine {
						depth := max(city.MonthlyDepthUSD, 1_000_000_000)
						_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, fine, depth, "legal:surrogacy_penalty")
					}
					actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+6, 0, 100)
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.surrogacy_extraterritorial_fine", nil), nil)
				}
				initialLoad := 6.0
				switch modern.NormalizePrenatalPrepTier(actorPC.PrenatalPrepTier) {
				case modern.PrenatalPrepComprehensive:
					initialLoad *= 0.65
				case modern.PrenatalPrepStandard:
					initialLoad *= 0.80
				}
				var firstChildID kernel.EntityID
				if len(childIDs) > 0 {
					firstChildID = childIDs[0]
				}
				actorPC.ActiveTraumas = modern.UpsertTrauma(actorPC.ActiveTraumas, modern.StressTrauma{
					ID:          fmt.Sprintf("newborn_surr_%d", ws.Clock.Tick),
					Kind:        "newborn",
					SourceKey:   "modern.delta.family",
					TargetID:    firstChildID,
					InitialLoad: initialLoad,
					HalfLifeMo:  2.0,
					StartTick:   ws.Clock.Tick,
					ExpiresTick: ws.Clock.Tick + 4,
				}, ws.Clock.Tick)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *actorPC)
				childOrd := len(ws.Graph.Outgoing(actor.ID, kernel.RelChild))
				ctx.Bus.Emit(kernel.Event{
					Type:     modern.EventReliefShock,
					Tick:     ws.Clock.Tick,
					Seq:      ws.NextEventSeq(),
					SourceID: actor.ID,
					Payload: modern.ReliefShockPayload{
						PersonID: actor.ID,
						Key:      "child_birth",
						Shock:    modern.ReliefShockChildBirth(childOrd),
					},
				})
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.surrogacy_completed", map[string]kernel.ParamValue{
					"Count": kernel.IntParam(1),
				}), nil)
				soc.ActiveSurrogacy = nil
				s.enqueueParentalLeaveIfEmployed(ctx, actor, *actorPC)
			}
		}
	}

	// 3. Active Adoption Queue (Month 2 home study -> Waitlist match interrupt).
	if soc.ActiveAdoption != nil && !soc.ActiveAdoption.MatchPending {
		ad := soc.ActiveAdoption
		if ad.MonthsLeft > 0 {
			ad.MonthsLeft--
			socChanged = true
		}
		elapsed := ad.TotalMonths - ad.MonthsLeft
		if elapsed == 2 && !ad.HomeStudyPassed {
			factors := []statsdb.LogOddsFactor{
				{LabelKey: "modern.factor.baseline", LogOddsDelta: kernel.Clamp((actor.BaseStats["core:stat:reputation"]-20)*0.025, -0.4, 0.8)},
			}
			if actor.BaseStats[statStress] >= 75 {
				factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.high_stress", LogOddsDelta: -0.70})
			}
			if actorPC.LegalStatus != modern.LegalStatusClean {
				factors = append(factors, statsdb.LogOddsFactor{LabelKey: "modern.factor.legal_record", LogOddsDelta: -2.0})
			}
			pHomeStudy := statsdb.ComputeLogOddsProb(0.90, factors, 0.45, 0.98)
			if kernel.SplitRNG(ws.Seed, "adopt_homestudy_v132", actor.ID, ws.Clock.Tick).Float64() < pHomeStudy {
				ad.HomeStudyPassed = true
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_homestudy_passed", nil), nil)
			} else {
				if ad.CostPaid > 0 && hasGeo && cc.HouseholdPoolID != 0 {
					if refund, err := kernel.MulDiv(ad.CostPaid, 70, 100); err == nil && refund > 0 {
						cur := ad.Currency
						if cur == "" {
							cur = cc.Currency
						}
						_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cur, refund, "social:adoption_refund", true)
					}
				}
				actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]+5, 0, 100)
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.adoption_homestudy_failed", nil), nil)
				soc.ActiveAdoption = nil
			}
			socChanged = true
		} else if soc.ActiveAdoption != nil && ad.MonthsLeft <= 0 && !ad.MatchPending && len(ws.PendingInterrupts) == 0 {
			ad.MatchPending = true
			socChanged = true
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletFamilyAdoptionMatch, ws.Clock.Tick),
				StoryletID: modern.StoryletFamilyAdoptionMatch,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   ad.PartnerID,
				Title:      kernel.NewTextRef("modern.story.adoption_match.title", nil),
				Body:       kernel.NewTextRef("modern.story.adoption_match.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "welcome_child_home", Label: kernel.NewTextRef("modern.story.adoption_match.choice_welcome", nil)},
					{ID: "request_prep_time", Label: kernel.NewTextRef("modern.story.adoption_match.choice_prep", nil)},
					{ID: "withdraw_match", Label: kernel.NewTextRef("modern.story.adoption_match.choice_withdraw", nil)},
				},
			})
		}
	}

	if socChanged {
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompSocial, *soc); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) spawnDeliveredChildren(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	actorPC *modern.PersonComponent,
	parentAEnt *kernel.Entity,
	parentAPC *modern.PersonComponent,
	otherParentID kernel.EntityID,
	otherDisplayID kernel.EntityID,
	count int,
	birthOrigin string,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) ([]kernel.EntityID, bool) {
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
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelExPartner} {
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

	resolvedOrigin := birthOrigin
	switch resolvedOrigin {
	case modern.PregnancyOriginIVF, modern.PregnancyOriginCasual, "surrogacy":
	default:
		if otherDisplayID != 0 {
			if edgeWithOther != nil && (edgeWithOther.Kind == kernel.RelSpouse || edgeWithOther.Kind == kernel.RelCivilPartner) {
				resolvedOrigin = "marital"
			} else {
				resolvedOrigin = "partner"
			}
		} else {
			resolvedOrigin = "solo"
		}
	}

	chHeritage := modern.BlendParentHeritage(parentAPC.Heritage, parentBPC.Heritage)
	domEth := modern.PrimaryEthnicity(chHeritage)
	chPool := parentAPC.CulturePoolID
	if domEth != "" {
		if spec, okSpec := statsdb.LookupEthnicity(domEth); okSpec && spec.NamingPoolID != "" {
			chPool = spec.NamingPoolID
		}
	}
	birthCityDefID := ""
	if birthCityEnt := ws.Entities.Get(actorPC.ResidenceCityID); birthCityEnt != nil {
		birthCityDefID = birthCityEnt.DefID
	}
	birthYear := ws.Clock.Year(ws.Clock.Tick)
	chRelSample, _ := modern.InheritChildReligion(
		kernel.SplitRNG(ws.Seed, "child_rel_route_v2160", parentAEnt.ID, ws.Clock.Tick),
		modern.ReligionID(parentAPC.ReligionID), modern.ReligionID(parentBPC.ReligionID),
		modern.ReligiosityLevel(parentAPC.Religiosity), modern.ReligiosityLevel(parentBPC.Religiosity),
	)
	route := statsdb.ResolveOnomasticsRoute(childISO, domEth, string(chRelSample), birthCityDefID, birthYear)
	if chPool == "" || (route.PoolID != "" && route.PoolID != "anglo") {
		chPool = route.PoolID
	}

	// Build deterministic full-graph NameGuard (ID-sorted entities + pets + ascendant/sibling Sinosphere tags).
	guard := statsdb.NewNameGuard()
	personIDs := ws.Entities.ByKind(kernel.KindPerson)
	slices.Sort(personIDs)
	for _, pid := range personIDs {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil {
			continue
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, ctx.Components, modern.CompPerson)
		if !okP {
			continue
		}
		if !pEnt.Alive && pid != parentAEnt.ID && pid != otherParentID {
			continue
		}
		given := ppc.GivenNameEN
		if given == "" {
			if flds := strings.Fields(ppc.FullNameEN); len(flds) > 0 {
				given = flds[0]
			}
		}
		isAsc := pid == parentAEnt.ID || pid == otherParentID ||
			len(ws.Graph.FindBetween(actor.ID, pid, kernel.RelParent)) > 0
		isSib := len(ws.Graph.FindBetween(actor.ID, pid, kernel.RelChild)) > 0
		if isAsc || isSib || pid == actor.ID || ppc.ResidenceCityID == actorPC.ResidenceCityID {
			py, hz, syl := statsdb.LookupEntryTags(chPool, given)
			guard.RecordPerson(given, ppc.FullNameEN, py, hz, syl, isAsc, isSib)
		}
	}
	if hcActor, okHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth); okHC {
		for _, pet := range hcActor.Pets {
			if pet.CustomName != "" {
				guard.RecordPerson(pet.CustomName, pet.CustomName, nil, "", nil, false, false)
			}
		}
	}

	// Resolve parental surnames (including Spanish/Portuguese dual surnames, matrilineal communities, and China MPS urban maternal uptake).
	motherPC, fatherPC := parentAPC, &parentBPC
	if hasOtherP && parentAPC.BiologicalSex == modern.BioSexMale && parentBPC.BiologicalSex == modern.BioSexFemale {
		motherPC, fatherPC = &parentBPC, parentAPC
	} else if !hasOtherP {
		if parentAPC.BiologicalSex == modern.BioSexMale {
			motherPC, fatherPC = nil, parentAPC
		} else {
			motherPC, fatherPC = parentAPC, nil
		}
	}
	extractSur := func(pc *modern.PersonComponent, ru bool) string {
		if pc == nil {
			return ""
		}
		if ru {
			if pc.Surname1RU != "" {
				return pc.Surname1RU
			}
			return statsdb.ExtractSurname(pc.FullNameRU)
		}
		if pc.Surname1EN != "" {
			return pc.Surname1EN
		}
		return statsdb.ExtractSurname(pc.FullNameEN)
	}
	var surname1EN, surname1RU, surname2EN, surname2RU string
	isMatrilineal := modern.IsMatrilinealCommunity(chHeritage, childISO)
	if !isMatrilineal && (chPool == "chinese" || childISO == "CHN") && motherPC != nil && fatherPC != nil {
		if kernel.SplitRNG(ws.Seed, "cn_matrilineal_v2160", parentAEnt.ID, ws.Clock.Tick).Float64() < statsdb.UrbanMatrilinealRateChina() {
			isMatrilineal = true
		}
	}
	switch route.DualSurname {
	case statsdb.DualSurnameSpanish:
		surname1EN, surname2EN = statsdb.ComposeSpanishDualSurname(extractSur(fatherPC, false), extractSur(motherPC, false))
		surname1RU, surname2RU = statsdb.ComposeSpanishDualSurname(extractSur(fatherPC, true), extractSur(motherPC, true))
	case statsdb.DualSurnamePortuguese:
		surname1EN, surname2EN = statsdb.ComposePortugueseDualSurname(extractSur(motherPC, false), extractSur(fatherPC, false))
		surname1RU, surname2RU = statsdb.ComposePortugueseDualSurname(extractSur(motherPC, true), extractSur(fatherPC, true))
	default:
		surParent := fatherPC
		if isMatrilineal && motherPC != nil {
			surParent = motherPC
		} else if surParent == nil {
			surParent = motherPC
		}
		surname1EN = extractSur(surParent, false)
		surname1RU = extractSur(surParent, true)
	}

	var fatherGivenEN, fatherGivenRU string
	if fatherPC != nil {
		if flds := strings.Fields(fatherPC.FullNameEN); len(flds) > 0 && fatherPC.NameOrder != statsdb.NameOrderSurnameFirst {
			fatherGivenEN = flds[0]
		} else if fatherPC.GivenNameEN != "" {
			fatherGivenEN = fatherPC.GivenNameEN
		}
		if flds := strings.Fields(fatherPC.FullNameRU); len(flds) > 0 && fatherPC.NameOrder != statsdb.NameOrderSurnameFirst {
			fatherGivenRU = flds[0]
		} else if fatherPC.GivenNameRU != "" {
			fatherGivenRU = fatherPC.GivenNameRU
		}
	}

	// Multiple birth zygosity & group metadata (v2.16.0 F3).
	zygosity := parentAPC.PregnancyZygosity
	var multGroupID uint64
	if count >= 2 {
		if zygosity == "" {
			if count >= 3 {
				zygosity = modern.ZygosityTZ
			} else {
				zygosity = modern.ZygosityDZ
			}
		}
		multGroupID = (uint64(max(ws.Clock.Tick, 0)) << 32) | uint64(parentAEnt.ID) // #nosec G115 -- non-negative tick
	}
	existingChildren := len(ws.Graph.Outgoing(actor.ID, kernel.RelChild))

	// For MZ multiples, sample the shared biological template once from the first twin/triplet.
	var mzSex, mzGender, mzOrient string
	var mzApt statsdb.BirthAptitudeResult
	var mzLatent modern.LatentAptitudes
	mzInitialized := false

	childIDs := make([]kernel.EntityID, 0, count)
	for i := 0; i < count; i++ {
		chRNG := kernel.SplitRNG(ws.Seed, "child_name_v122", parentAEnt.ID, ws.Clock.Tick+kernel.Tick(i+1))
		var chSex, chGender, chOrient string
		var chApt statsdb.BirthAptitudeResult
		var childLat modern.LatentAptitudes
		pALat := modern.EffectiveLatentAptitudes(*parentAPC, ws.Seed, actor.ID)
		pBLat := pALat
		if hasOtherP {
			pBLat = modern.EffectiveLatentAptitudes(parentBPC, ws.Seed, otherDisplayID)
		}
		if count >= 2 && zygosity == modern.ZygosityMZ {
			if !mzInitialized {
				mzSex, mzGender, mzOrient = modern.SampleIdentity(chRNG)
				mzApt = statsdb.InheritBirthAptitude(kernel.SplitRNG(ws.Seed, "child_apt_v122", parentAEnt.ID, ws.Clock.Tick+1), parentAPC.Innate, parentBInnate, parentAPC.CongenitalTraits, parentBCong)
				mzLatent = modern.InheritLatentAptitudes(pALat, pBLat, kernel.SplitRNG(ws.Seed, "child_latent_apt", parentAEnt.ID, ws.Clock.Tick+1))
				mzInitialized = true
				chSex, chGender, chOrient = mzSex, mzGender, mzOrient
				chApt = mzApt
				childLat = mzLatent
			} else {
				// Identical (MZ) twin/triplet shares biological sex, heritage, congenital traits, and r ≈ 0.85 innate/latent traits.
				chSex, chGender, chOrient = mzSex, mzGender, mzOrient
				corrRNG := kernel.SplitRNG(ws.Seed, "mz_corr_v2160", parentAEnt.ID, ws.Clock.Tick+kernel.Tick(i+1))
				chApt = statsdb.BirthAptitudeResult{
					Innate:             modern.CorrelatedMZInnate(mzApt.Innate, corrRNG),
					CongenitalTraits:   slices.Clone(mzApt.CongenitalTraits),
					RevealedCongenital: slices.Clone(mzApt.RevealedCongenital),
				}
				childLat = modern.CorrelatedMZLatent(mzLatent, corrRNG)
			}
		} else {
			chSex, chGender, chOrient = modern.SampleIdentity(chRNG)
			chApt = statsdb.InheritBirthAptitude(kernel.SplitRNG(ws.Seed, "child_apt_v122", parentAEnt.ID, ws.Clock.Tick+kernel.Tick(i+1)), parentAPC.Innate, parentBInnate, parentAPC.CongenitalTraits, parentBCong)
		}

		chRel, chObs := modern.InheritChildReligion(
			kernel.SplitRNG(ws.Seed, "child_rel_v131", parentAEnt.ID, ws.Clock.Tick+kernel.Tick(i+1)),
			modern.ReligionID(parentAPC.ReligionID), modern.ReligionID(parentBPC.ReligionID),
			modern.ReligiosityLevel(parentAPC.Religiosity), modern.ReligiosityLevel(parentBPC.Religiosity),
		)
		birthOrdMult := 0
		if count >= 2 {
			birthOrdMult = i + 1
		}
		chIdent := statsdb.GenerateIdentityV2160(chRNG, statsdb.NameGenRequest{
			ISO3:                 childISO,
			HeritageID:           domEth,
			ReligionID:           string(chRel),
			CityDefID:            birthCityDefID,
			PoolOverride:         chPool,
			Sex:                  chSex,
			BirthYear:            birthYear,
			SurnameEN:            surname1EN,
			SurnameRU:            surname1RU,
			Surname2EN:           surname2EN,
			Surname2RU:           surname2RU,
			FatherGivenEN:        fatherGivenEN,
			FatherGivenRU:        fatherGivenRU,
			BirthOrderInMultiple: birthOrdMult,
			BirthOrderInFamily:   existingChildren + i + 1,
			AgeYears:             0,
		}, guard)
		// Also mark this newborn's Sinosphere syllables as sibling-used for twin/triplet #2/#3.
		if chIdent.PyCSV != "" {
			guard.RecordPerson(chIdent.FirstNameEN, chIdent.FullNameEN, strings.Split(chIdent.PyCSV, ","), chIdent.Hz, nil, false, true)
		}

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
		if count < 2 || zygosity != modern.ZygosityMZ {
			childLat = modern.InheritLatentAptitudes(pALat, pBLat, kernel.SplitRNG(ws.Seed, "child_latent_apt", child.ID, ws.Clock.Tick))
		}
		patronymicRU := chIdent.PatronymicRU
		if patronymicRU == "" && chPool == "east_slavic" && fatherGivenRU != "" {
			patronymicRU = statsdb.PatronymicFromFather(fatherGivenRU, chSex == modern.BioSexFemale)
		}
		// v1.4.0 Seed newborn heritage languages from both parents whenever distinct from birth country's PrimaryLangs.
		var birthPrimaryLangs []string
		if birthCtryEnt := ws.Entities.Get(actorPC.ResidenceCountryID); birthCtryEnt != nil {
			if bcc, okBC, _ := kernel.GetComponent[modern.CountryComponent](birthCtryEnt, ctx.Components, modern.CompCountry); okBC {
				birthPrimaryLangs = modern.CountryLanguageProfileForISO(bcc.ISO3).PrimaryLangs
			}
		}
		var heritageLangs []string
		var initLangFluency map[string]float64
		addHeritageFromParent := func(ppc modern.PersonComponent) {
			var langs []string
			for l, score := range ppc.LanguageFluencies {
				if score >= 95.0 {
					langs = append(langs, l)
				}
			}
			if pCtryEnt := ws.Entities.Get(ppc.CitizenshipCountryID); pCtryEnt != nil {
				if pcc, okPC, _ := kernel.GetComponent[modern.CountryComponent](pCtryEnt, ctx.Components, modern.CompCountry); okPC {
					langs = append(langs, modern.CountryLanguageProfileForISO(pcc.ISO3).PrimaryLangs...)
				}
			}
			slices.Sort(langs)
			for _, l := range langs {
				if l == "" || slices.Contains(birthPrimaryLangs, l) || slices.Contains(heritageLangs, l) {
					continue
				}
				heritageLangs = append(heritageLangs, l)
				if initLangFluency == nil {
					initLangFluency = make(map[string]float64)
				}
				initLangFluency[l] = 25.0
			}
		}
		addHeritageFromParent(*parentAPC)
		if hasOtherP {
			addHeritageFromParent(parentBPC)
		}
		heritagePlan := ""
		if len(heritageLangs) > 0 {
			heritagePlan = modern.HeritagePlanHomeOnly
		}
		// v2.15.0 E3: Country citizenship acquisition rules (jus soli vs jus sanguinis vs GCC citizen-only) & UNICEF 2024 birth registration.
		var birthRegion string
		var birthGDP float64
		var birthTier string
		if birthCtryEnt := ws.Entities.Get(actorPC.ResidenceCountryID); birthCtryEnt != nil {
			if bcc, okBC, _ := kernel.GetComponent[modern.CountryComponent](birthCtryEnt, ctx.Components, modern.CompCountry); okBC {
				birthRegion = bcc.Region
				birthGDP = bcc.GDPPerCapitaUSD
			}
		}
		if birthCityEnt := ws.Entities.Get(actorPC.ResidenceCityID); birthCityEnt != nil {
			if bci, okCi, _ := kernel.GetComponent[modern.CityComponent](birthCityEnt, ctx.Components, modern.CompCity); okCi {
				birthTier = bci.SettlementTier
			}
		}
		var parentACits, parentBCits []string
		if pACtry := ws.Entities.Get(parentAPC.CitizenshipCountryID); pACtry != nil {
			if pcc, okPC, _ := kernel.GetComponent[modern.CountryComponent](pACtry, ctx.Components, modern.CompCountry); okPC {
				parentACits = modern.EffectiveCitizenships(*parentAPC, pcc.ISO3)
			}
		}
		if hasOtherP {
			if pBCtry := ws.Entities.Get(parentBPC.CitizenshipCountryID); pBCtry != nil {
				if pcc, okPC, _ := kernel.GetComponent[modern.CountryComponent](pBCtry, ctx.Components, modern.CompCountry); okPC {
					parentBCits = modern.EffectiveCitizenships(parentBPC, pcc.ISO3)
				}
			}
		}
		citOutcome := modern.ResolveNewbornCitizenship(
			childISO, birthRegion, birthGDP, birthTier, parentACits, parentBCits,
			kernel.SplitRNG(ws.Seed, "child_cit_v2150", child.ID, ws.Clock.Tick),
		)
		childCitCountryID := actorPC.ResidenceCountryID
		if len(citOutcome.CitizenshipISO3s) > 0 && !strings.EqualFold(citOutcome.CitizenshipISO3s[0], childISO) {
			for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
				if cEnt := ws.Entities.Get(cid); cEnt != nil {
					if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC && strings.EqualFold(cc.ISO3, citOutcome.CitizenshipISO3s[0]) {
						childCitCountryID = cid
						break
					}
				}
			}
		}
		childPC := modern.PersonComponent{
			FullNameEN: chIdent.FullNameEN, FullNameRU: chIdent.FullNameRU,
			GivenNameEN: chIdent.FirstNameEN, GivenNameRU: chIdent.FirstNameRU,
			Surname1EN: chIdent.Surname1EN, Surname1RU: chIdent.Surname1RU,
			Surname2EN: chIdent.Surname2EN, Surname2RU: chIdent.Surname2RU,
			PatronymicEN: chIdent.PatronymicEN, PatronymicRU: patronymicRU,
			HonorificEN: chIdent.HonorificEN, HonorificRU: chIdent.HonorificRU,
			NameOrder:     chIdent.NameOrder,
			NationalityEN: chIdent.NationalityEN, NationalityRU: chIdent.NationalityRU,
			BiologicalSex: chSex, GenderIdentity: chGender, RomanticOrientation: chOrient, TransitionState: modern.TransitionNone,
			Heritage: chHeritage, CulturePoolID: chPool,
			ReligionID: string(chRel), UpbringingReligionID: string(chRel), Religiosity: string(chObs),
			BirthCityID: actorPC.ResidenceCityID, BirthTick: ws.Clock.Tick, AgeYears: 0,
			BirthMonth:           ws.Clock.SubUnit(ws.Clock.Tick),
			MultipleBirthGroupID: multGroupID,
			Zygosity:             zygosity,
			BirthOrderInMultiple: birthOrdMult,
			CitizenshipCountryID: childCitCountryID, CitizenshipISO3s: citOutcome.CitizenshipISO3s,
			ResidenceCountryID: actorPC.ResidenceCountryID,
			ResidenceCityID:    actorPC.ResidenceCityID, TaxResidencyCountryID: actorPC.ResidenceCountryID,
			LifestyleTier:    modern.LifestyleModest,
			BandwidthCap:     modern.PersonalBandwidthCap(chApt.Innate, chApt.CongenitalTraits),
			Innate:           chApt.Innate,
			LatentAptitudes:  childLat,
			CongenitalTraits: chApt.CongenitalTraits, RevealedCongenital: chApt.RevealedCongenital,
			LanguageFluencies: initLangFluency,
			HeritageLangIDs:   heritageLangs,
			HeritageLangPlan:  heritagePlan,
			ChildhoodGifts:    modern.SampleChildhoodGifts(childLat, kernel.SplitRNG(ws.Seed, "child_gifts", child.ID, ws.Clock.Tick)),
			StatelessCohortID: citOutcome.StatelessCohortID,
		}
		childPC.SetBirthRegistered(citOutcome.BirthRegistered)
		var otherParentPCPtr *modern.PersonComponent
		if otherDisplayID != 0 && otherDisplayID != actor.ID {
			if oEnt := ws.Entities.Get(otherDisplayID); oEnt != nil {
				if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](oEnt, ctx.Components, modern.CompPerson); okO {
					otherParentPCPtr = &opc
				}
			}
		}
		childPC.Typology = modern.InheritChildTypology(actorPC, otherParentPCPtr, childPC)
		_ = kernel.SetComponent(child, ctx.Components, modern.CompPerson, childPC)
		tags := []string{"origin:" + resolvedOrigin}
		if jointCustody {
			tags = append(tags, "custody:joint")
		}
		var actorMeta map[string]float64
		var otherMeta map[string]float64
		if otherDisplayID != 0 && otherDisplayID != actor.ID {
			actorMeta = map[string]float64{"coparent_id": float64(otherDisplayID)}
			otherMeta = map[string]float64{"coparent_id": float64(actor.ID)}
		}
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90, Tags: tags, Meta: actorMeta, CreatedAt: ws.Clock.Tick})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 90, Tags: tags, Meta: actorMeta, CreatedAt: ws.Clock.Tick})
		if otherDisplayID != 0 && otherDisplayID != actor.ID {
			if oEnt := ws.Entities.Get(otherDisplayID); oEnt != nil && oEnt.Alive {
				ws.Graph.Add(kernel.Relation{From: otherDisplayID, To: child.ID, Kind: kernel.RelChild, Strength: 85, Tags: tags, Meta: otherMeta, CreatedAt: ws.Clock.Tick})
				ws.Graph.Add(kernel.Relation{From: child.ID, To: otherDisplayID, Kind: kernel.RelParent, Strength: 85, Tags: tags, Meta: otherMeta, CreatedAt: ws.Clock.Tick})
			}
		}
		modern.WireExtendedKinEdges(ws, actor.ID, otherDisplayID, child.ID)
		childIDs = append(childIDs, child.ID)
	}
	// Elevate baseline twin/triplet sibling bond strength (88 MZ / 82 DZ-TZ).
	if len(childIDs) >= 2 {
		bond := 82.0
		if zygosity == modern.ZygosityMZ {
			bond = 88.0
		}
		for i := 0; i < len(childIDs); i++ {
			for j := i + 1; j < len(childIDs); j++ {
				for _, eid := range ws.Graph.FindBetween(childIDs[i], childIDs[j], kernel.RelSibling) {
					if rel := ws.Graph.Get(eid); rel != nil && rel.Strength < bond {
						rel.Strength = bond
					}
				}
			}
		}
	}
	if pendingSupport && edgeWithOther != nil {
		modern.RemoveRelationTag(edgeWithOther, "pending_child_support")
	}
	return childIDs, pendingSupport
}

func (s *System) enqueueParentalLeaveIfEmployed(ctx *kernel.TickContext, actor *kernel.Entity, actorPC modern.PersonComponent) {
	ws := ctx.State
	if actor == nil || !actor.Alive || len(ws.PendingInterrupts) > 0 {
		return
	}
	if ws.StoryletCooldowns[modern.StoryletBirthParentalLeave] > ws.Clock.Tick {
		return
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	if !hasCar || car.EmployerID == 0 {
		return
	}
	hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	if (hasHC && (hc.SabbaticalUntilTick > ws.Clock.Tick || hc.MedicalLeaveUntilTick > ws.Clock.Tick)) ||
		actorPC.ParentalLeaveUntilTick > ws.Clock.Tick {
		return
	}
	ws.StoryletCooldowns[modern.StoryletBirthParentalLeave] = ws.Clock.Tick + 6
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletBirthParentalLeave, ws.Clock.Tick),
		StoryletID: modern.StoryletBirthParentalLeave,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.parental_leave.title", nil),
		Body:       kernel.NewTextRef("modern.story.parental_leave.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "take_full_leave", Label: kernel.NewTextRef("modern.story.parental_leave.choice_full", nil)},
			{ID: "take_short_leave", Label: kernel.NewTextRef("modern.story.parental_leave.choice_short", nil)},
			{ID: "keep_working", Label: kernel.NewTextRef("modern.story.parental_leave.choice_work", nil)},
		},
	})
}

package social

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (s *System) tickNetworkingV130(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return err
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)
	city, cc, hasGeo := s.personCountryCity(ctx, pc)
	car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies)

	// 1. Social circles monthly drift, VIP pin overrides, cooling, favor drip, letter expiry, & apprenticeship ticks.
	s.tickSocialCirclesAndVIPs(ctx, actor, &pc, &soc, car, city, cc, hasGeo)

	// 2. Quarterly life-stage contact spawning, annual alumni career drift, & deterministic O(1) <=28 pruning.
	if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		s.tickLifeStageSpawningAndAlumni(ctx, actor, pc, soc, car, hob, city, cc, hasGeo)
	}

	// 3. Workplace rivalry storylets.
	s.tickRivalryEvents(ctx, actor, pc, car)

	return kernel.SetComponent(actor, ctx.Components, modern.CompSocial, soc)
}

func hasActivePartnerOrSpouse(ws *kernel.WorldState, pid kernel.EntityID) bool {
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			st := modern.RelationStage(e)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive {
				return true
			}
		}
	}
	return false
}

func (s *System) tickSocialCirclesAndVIPs(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	soc *modern.SocialProfileComponent,
	car modern.CareerComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	hasPartner := hasActivePartnerOrSpouse(ws, actor.ID)
	prios := modern.NormalizeCirclePriorities(soc.CirclePriorities, hasPartner)
	isQuarter := ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick)

	if pc.AgeYears >= 16 {
		allKinds := []string{
			kernel.RelParent, kernel.RelSibling, kernel.RelChild, kernel.RelGrandparent, kernel.RelGrandchild,
			kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
			kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFriend, kernel.RelPeer,
			kernel.RelTeacher, kernel.RelCoach, kernel.RelProfessor, kernel.RelBoss, kernel.RelColleague,
			kernel.RelMentor, kernel.RelProtege, kernel.RelInvestor, kernel.RelClient, kernel.RelServicePro,
			kernel.RelFixer, kernel.RelSyndicateContact, kernel.RelCorruptOfficial,
		}
		for _, kind := range allKinds {
			for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
				rel := ws.Graph.Get(e.ID)
				if rel == nil {
					continue
				}
				other := ws.Entities.Get(rel.OtherEnd(actor.ID))
				if other == nil || !other.Alive {
					continue
				}
				if rel.Meta == nil {
					rel.Meta = make(map[string]float64)
				}
				pin := modern.PinNormal
				if soc.ContactPins != nil {
					pin = modern.NormalizePinLevel(soc.ContactPins[other.ID])
				}
				circle := modern.CircleForRelation(rel)
				effTier := modern.EffectiveCircleTier(prios[circle], ws.Focus, circle)

				switch pin {
				case modern.PinHigh:
					rel.Strength = kernel.Clamp(rel.Strength+2.0, 0, 100)
					if kind == kernel.RelSpouse || kind == kernel.RelCivilPartner || kind == kernel.RelPartner {
						rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]+1.5, 0, 100)
					}
					if isQuarter {
						rel.Meta[modern.MetaFavor] = kernel.Clamp(math.Min(rel.Meta[modern.MetaFavor]+0.15, 2.0), -10, 10)
					}
				case modern.PinLow:
					floor := 10.0
					if modern.IsBloodRelativeKind(rel.Kind) {
						floor = 25.0
					}
					if rel.Strength > floor {
						rel.Strength = kernel.Clamp(math.Max(floor, rel.Strength-1.5), 0, 100)
					}
				default:
					switch effTier {
					case modern.PrioHigh:
						switch circle {
						case modern.CircleFamily:
							if rel.Strength < 95 {
								rel.Strength = kernel.Clamp(math.Min(95, rel.Strength+1.2), 0, 100)
							}
						case modern.CirclePartner:
							rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]+0.6, 0, 100)
							rel.Meta[modern.MetaStrain] = kernel.Clamp(rel.Meta[modern.MetaStrain]-0.5, 0, 100)
						default:
							if rel.Strength < 92 {
								rel.Strength = kernel.Clamp(math.Min(92, rel.Strength+1.0), 0, 100)
							}
						}
						if isQuarter && circle != modern.CircleFamily {
							if rel.Meta[modern.MetaFavor] < 2.0 {
								rel.Meta[modern.MetaFavor] = kernel.Clamp(math.Min(2.0, rel.Meta[modern.MetaFavor]+0.15), -10, 10)
							}
						}
					case modern.PrioNorm:
						if circle == modern.CirclePartner {
							rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]+0.2, 0, 100)
						} else if rel.Strength < 78 {
							rel.Strength = kernel.Clamp(math.Min(78, rel.Strength+0.5), 0, 100)
						}
					case modern.PrioOff:
						if circle != modern.CirclePartner && !modern.IsBloodRelativeKind(rel.Kind) {
							rel.Strength = kernel.Clamp(rel.Strength-0.4, 0, 100)
						}
					}
				}
				if isQuarter && kind == kernel.RelBoss && car.EmployerID != 0 && car.Performance >= 75 {
					if rel.Meta[modern.MetaFavor] < 3.0 {
						rel.Meta[modern.MetaFavor] = kernel.Clamp(math.Min(3.0, rel.Meta[modern.MetaFavor]+0.25), -10, 10)
					}
				}
				if isQuarter && (kind == kernel.RelFixer || kind == kernel.RelSyndicateContact) &&
					pc.LegalStatus != modern.LegalStatusIncarcerated &&
					pin != modern.PinHigh &&
					slices.Contains(rel.Tags, "origin:prison") &&
					rel.Strength < 25 &&
					int64(ws.Clock.Tick)-int64(rel.Meta[modern.MetaLastActionTick]) >= 24 {
					ws.Graph.Remove(rel.ID)
				}
			}
		}
	}

	// Expire active recommendation letters cleanly.
	if len(soc.ActiveLetters) > 0 {
		kept := make([]modern.RecommendationLetter, 0, len(soc.ActiveLetters))
		for _, ltr := range soc.ActiveLetters {
			if ltr.ExpiresAt > ws.Clock.Tick {
				kept = append(kept, ltr)
			}
		}
		soc.ActiveLetters = kept
	}
	if soc.ActiveInvestorOffer != nil && soc.ActiveInvestorOffer.ExpiresAt <= ws.Clock.Tick {
		soc.ActiveInvestorOffer = nil
	}

	// Advance active paid dual-system Apprenticeship stipend & graduation.
	if soc.Apprenticeship != nil {
		app := soc.Apprenticeship
		if hasGeo && cc.HouseholdPoolID != 0 && app.MonthlyStipend > 0 {
			multBps := int64(10_000)
			if app.MonthsCompleted >= 12 {
				multBps = 13_800 // steps 0.42x -> ~0.58x Year-2+
			}
			stipend, _ := kernel.MulDiv(app.MonthlyStipend, multBps, 10_000)
			if stipend > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, stipend, "career:apprenticeship_stipend", true)
				if cc.TreasuryID != 0 && cc.IncomeTaxRate > 0 {
					tax, _ := kernel.MulDiv(stipend, int64(math.Round(cc.IncomeTaxRate*5000)), 10_000)
					if tax > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, tax, "tax:apprenticeship_withhold", false)
					}
				}
			}
		}
		app.MonthsCompleted++
		app.MonthsRemaining--
		actor.BaseStats[statEducation] = kernel.Clamp(actor.BaseStats[statEducation]+0.5, 0, 100)
		if app.MonthsRemaining <= 0 {
			deg := modern.EarnedDegree{
				Tier:             "vocational",
				MajorID:          "applied_trades",
				SpecializationID: app.TradeSpec,
				CountryISO3:      app.CountryISO3,
				GradTick:         ws.Clock.Tick,
			}
			pc.EarnedDegrees = append(pc.EarnedDegrees, deg)
			if !slices.Contains(pc.Degrees, "vocational") {
				pc.Degrees = append(pc.Degrees, "vocational")
			}
			if mEnt := ws.Entities.Get(app.MasterID); mEnt != nil && mEnt.Alive {
				for _, eid := range ws.Graph.FindBetween(actor.ID, app.MasterID, kernel.RelMentor) {
					if mRel := ws.Graph.Get(eid); mRel != nil {
						mRel.Strength = kernel.Clamp(mRel.Strength+12, 0, 100)
						if mRel.Meta == nil {
							mRel.Meta = make(map[string]float64)
						}
						mRel.Meta[modern.MetaFavor] = kernel.Clamp(mRel.Meta[modern.MetaFavor]+2.0, -10, 10)
						modern.SetRelationTag(mRel, "former_boss")
					}
				}
			}
			soc.Apprenticeship = nil
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, *pc)
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.apprenticeship_graduated", nil), nil)
		}
		_ = city
	}
}

func countKindOut(ws *kernel.WorldState, pid kernel.EntityID, kind string) int {
	cnt := 0
	for _, e := range ws.Graph.Outgoing(pid, kind) {
		if other := ws.Entities.Get(e.OtherEnd(pid)); other != nil && other.Alive {
			cnt++
		}
	}
	return cnt
}

func (s *System) tickLifeStageSpawningAndAlumni(
	ctx *kernel.TickContext,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	soc modern.SocialProfileComponent,
	car modern.CareerComponent,
	hob modern.HobbiesComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	if !hasGeo {
		return
	}
	fxRate := ws.Ledger.FXRates[cc.Currency]
	if fxRate <= 0 {
		fxRate = 1.0
	}
	_, cityTier := modern.ComputeCityHubScore(city, fxRate, false)
	cMinInf, cMaxInf := modern.InfluenceRangeForCityTier(cityTier)

	spawnStyledNPC := func(tag string, ageOffsetMin, ageOffsetMax int, kind string, initTrust float64, inf float64, tags []string, npcRung int) {
		if modern.CountNonFamilyLivingContacts(ws, actor.ID) >= modern.MaxNonFamilyLivingContacts {
			return
		}
		rng := kernel.SplitRNG(ws.Seed, tag, actor.ID, ws.Clock.Tick)
		npcSex, npcGender, npcOrient := modern.SampleIdentity(rng)
		cityDefID := cityDefIDForEntity(ws, pc.ResidenceCityID)
		ident, npcHer, npcPool, npcRel, npcObs := sampleContactHeritageAndBelief(rng, cc.ISO3, cityDefID, npcSex, pc, false)
		npcAge := kernel.ClampInt(pc.AgeYears+ageOffsetMin+rng.IntN(max(ageOffsetMax-ageOffsetMin+1, 1)), 14, 74)
		npcEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(ident.FullNameEN),
				"ru": kernel.StrParam(ident.FullNameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 18, "core:stat:education": 62 + float64(npcRung*5)},
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(npcEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: ident.FullNameEN, FullNameRU: ident.FullNameRU,
			NationalityEN: ident.NationalityEN, NationalityRU: ident.NationalityRU,
			BiologicalSex: npcSex, GenderIdentity: npcGender, RomanticOrientation: npcOrient,
			TransitionState: modern.TransitionNone,
			Heritage:        npcHer, CulturePoolID: npcPool,
			ReligionID: string(npcRel), UpbringingReligionID: string(npcRel), Religiosity: string(npcObs),
			AgeYears: npcAge, BirthTick: ws.Clock.Tick - kernel.Tick(npcAge*12),
			ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			LifestyleTier: modern.LifestyleModest,
			Traits:        sampleV130NPCTraits(rng),
		})
		meta := map[string]float64{
			modern.MetaInfluence:      inf,
			modern.MetaCityTier:       float64(cityTier),
			modern.MetaNpcRung:        float64(npcRung),
			modern.MetaLastActionTick: float64(ws.Clock.Tick),
		}
		// v2.11.0 N2 Real-Sim Plumbing: assign real KindFirm employer, CareerComponent, and seeded ledger balance
		// to spawned working-age social contacts instead of hollow zero-cash MetaNpcRung shells.
		empFirmID := kernel.EntityID(0)
		empSector := "tech"
		if car.EmployerID != 0 && (kind == kernel.RelBoss || kind == kernel.RelColleague || kind == kernel.RelRival || kind == kernel.RelProtege) {
			empFirmID = car.EmployerID
			if fEnt := ws.Entities.Get(empFirmID); fEnt != nil && fEnt.Alive {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF && fc.SectorID != "" {
					empSector = fc.SectorID
				}
			}
		} else if npcAge >= 20 {
			for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
				fEnt := ws.Entities.Get(fid)
				if fEnt == nil || !fEnt.Alive {
					continue
				}
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF && fc.CityID == pc.ResidenceCityID {
					empFirmID = fid
					if fc.SectorID != "" {
						empSector = fc.SectorID
					}
					break
				}
			}
		}
		if empFirmID != 0 {
			meta[modern.MetaEmployerID] = float64(empFirmID)
			scaledMed := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			if scaledMed < 10_000 {
				scaledMed = 100_000
			}
			rungMultBps := int64(8_000 + kernel.ClampInt(npcRung, 0, 5)*3_500)
			if kind == kernel.RelInvestor {
				rungMultBps = 28_000
			}
			npcSalary, _ := kernel.MulDiv(scaledMed, rungMultBps, 10_000)
			if npcSalary < 10_000 {
				npcSalary = scaledMed
			}
			_ = kernel.SetComponent(npcEnt, ctx.Components, modern.CompCareer, modern.CareerComponent{
				EmployerID:        empFirmID,
				EmployerCityID:    pc.ResidenceCityID,
				EmployerCountryID: pc.ResidenceCountryID,
				SectorID:          empSector,
				TrackID:           empSector,
				Rung:              kernel.ClampInt(npcRung, 0, 5),
				Currency:          cc.Currency,
				MonthlySalary:     npcSalary,
				BaseMonthlySalary: npcSalary,
				BandwidthCost:     40,
				Performance:       65,
			})
			ws.Graph.Add(kernel.Relation{
				From:      npcEnt.ID,
				To:        empFirmID,
				Kind:      kernel.RelEmployedBy,
				CreatedAt: ws.Clock.Tick,
			})
			if cc.HouseholdPoolID != 0 && cc.Currency != "" {
				monthsReserve := int64(2 + kernel.ClampInt(npcRung, 0, 5))
				if kind == kernel.RelInvestor {
					monthsReserve = 18
				}
				if seedBal, sErr := kernel.MulDiv(npcSalary, monthsReserve, 1); sErr == nil && seedBal > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, npcEnt.ID, cc.Currency, seedBal, "social:npc_contact_seed", true)
				}
			}
		}
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: npcEnt.ID, Kind: kind, Symmetric: kind == kernel.RelColleague || kind == kernel.RelFriend || kind == kernel.RelRival,
			Strength: kernel.Clamp(initTrust, 15, 95), Tags: tags,
			Meta:      meta,
			CreatedAt: ws.Clock.Tick,
		})
	}

	// B3. School Teacher (Age 6-17), Coach (hobbies >= youth_team), University Professor (enrolled uni).
	if pc.AgeYears >= 6 && pc.AgeYears <= 17 && (pc.PrimaryEnrolled || pc.SecondaryEnrolled) && countKindOut(ws, actor.ID, kernel.RelTeacher) < 1 {
		trust := 52.0
		inf := cMinInf + 0.05
		if pc.ChildSchoolPlan == modern.ChildSchoolPrivate || pc.ChildSchoolPlan == modern.ChildSchoolTutored {
			trust += 8
			inf = math.Min(0.95, inf+0.18)
		}
		stageTag := "stage:primary"
		if pc.AgeYears >= 12 {
			stageTag = "stage:secondary"
		}
		spawnStyledNPC("spawn_teacher", 14, 30, kernel.RelTeacher, trust, inf, []string{stageTag}, 3)
	}
	if activeHobDisc := firstActiveHobbyDiscipline(hob); activeHobDisc != "" && countKindOut(ws, actor.ID, kernel.RelCoach) < 1 && kernel.SplitRNG(ws.Seed, "spawn_coach", actor.ID, ws.Clock.Tick).Float64() < 0.35 {
		spawnStyledNPC("spawn_coach", 10, 28, kernel.RelCoach, 58, (cMinInf+cMaxInf)*0.5, []string{"hobby:" + activeHobDisc}, 4)
	}
	if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 && countKindOut(ws, actor.ID, kernel.RelProfessor) < 1 {
		rank := modern.InstTierRank(pc.EnrolledUniTier)
		pMin, pMax := modern.InfluenceRangeForInstTier(rank)
		roleTag := "role:faculty_advisor"
		if pc.EnrolledDegree == modern.DegreeMasters || pc.EnrolledDegree == modern.DegreePhD || pc.EnrolledMajor == "natural_sciences" || pc.EnrolledMajor == "engineering" || pc.EnrolledMajor == "medicine_clinical" {
			roleTag = "role:lab_pi"
		}
		tags := []string{roleTag, fmt.Sprintf("inst_tier:%d", rank)}
		if pc.EnrolledMajor != "" {
			tags = append(tags, "faculty:"+pc.EnrolledMajor)
		}
		spawnStyledNPC("spawn_prof", 15, 35, kernel.RelProfessor, 55, (pMin+pMax)*0.5, tags, 5)
	}

	// B4. Career Boss, Organic Mentor, Rivals, Protege.
	if car.EmployerID != 0 {
		hasCurrentBoss := false
		for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelBoss) {
			if e.Meta != nil && kernel.EntityID(e.Meta[modern.MetaEmployerID]) == car.EmployerID {
				hasCurrentBoss = true
				break
			}
		}
		if !hasCurrentBoss && countKindOut(ws, actor.ID, kernel.RelBoss) < 2 {
			bossRung := min(7, max(2, car.Rung+1))
			spawnStyledNPC("spawn_boss", 5, 18, kernel.RelBoss, 56, cMinInf+0.5*(cMaxInf-cMinInf), []string{"sector:" + car.SectorID}, bossRung)
		}
		if car.TenureMonths >= 12 && car.Performance >= 72 && countKindOut(ws, actor.ID, kernel.RelMentor) < 2 &&
			kernel.SplitRNG(ws.Seed, "spawn_mentor", actor.ID, ws.Clock.Tick).Float64() < 0.08 {
			spawnStyledNPC("spawn_mentor", 8, 22, kernel.RelMentor, 64, cMaxInf*0.9, []string{"role:industry_mentor", "sector:" + car.SectorID}, min(7, car.Rung+2))
		}
		if car.Rung >= 2 && car.TenureMonths >= 6 && countKindOut(ws, actor.ID, kernel.RelRival) < 1 &&
			kernel.SplitRNG(ws.Seed, "spawn_rival", actor.ID, ws.Clock.Tick).Float64() < 0.05 {
			spawnStyledNPC("spawn_rival", -3, 6, kernel.RelRival, 32, cMinInf+0.3*(cMaxInf-cMinInf), []string{"domain:workplace", "sector:" + car.SectorID}, car.Rung)
			for _, re := range ws.Graph.Outgoing(actor.ID, kernel.RelRival) {
				if rRel := ws.Graph.Get(re.ID); rRel != nil && rRel.Meta != nil {
					rRel.Meta[modern.MetaRivalry] = 55
				}
			}
		}
		if car.Rung >= 4 && countKindOut(ws, actor.ID, kernel.RelProtege) < 1 &&
			kernel.SplitRNG(ws.Seed, "spawn_protege", actor.ID, ws.Clock.Tick).Float64() < 0.06 {
			spawnStyledNPC("spawn_protege", -10, -4, kernel.RelProtege, 62, cMinInf, []string{"sector:" + car.SectorID}, max(1, car.Rung-2))
		}
	}

	// B5. Investor & Key Client / Civic contacts (governed by Tier 1-2 hub, Startup/Patent/Rung>=5).
	hasBizOrPatent := len(pc.Patents) > 0
	if !hasBizOrPatent {
		for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if b := ws.Entities.Get(pe.To); b != nil && b.Alive && b.Kind == kernel.KindBusiness {
				hasBizOrPatent = true
				break
			}
		}
	}
	wealthInvestorQualified := pc.Foundation != nil || modern.EstimateNetWorthUSD(ws, ctx.Components, actor.ID) >= modern.ActiveRuleset(ctx.Catalog).EffectiveAngelMinNetWorth()
	if pc.AgeYears >= 21 && (hasBizOrPatent || car.Rung >= 5 || modern.InstTierRank(pc.EnrolledUniTier) == 1 || wealthInvestorQualified) && countKindOut(ws, actor.ID, kernel.RelInvestor) < 1 {
		if cityTier <= modern.CityHubMajorMetro && kernel.SplitRNG(ws.Seed, "spawn_inv", actor.ID, ws.Clock.Tick).Float64() < 0.10 {
			tierTag := "tier:angel"
			if cityTier == modern.CityHubGlobal {
				tierTag = "tier:vc"
			}
			spawnStyledNPC("spawn_inv", 10, 25, kernel.RelInvestor, 52, cMaxInf, []string{tierTag, "sector:tech"}, 6)
		}
	}
	if (hasBizOrPatent || car.Rung >= 4) && countKindOut(ws, actor.ID, kernel.RelClient) < 1 &&
		kernel.SplitRNG(ws.Seed, "spawn_client", actor.ID, ws.Clock.Tick).Float64() < 0.08 {
		spawnStyledNPC("spawn_client", 4, 18, kernel.RelClient, 55, (cMinInf+cMaxInf)*0.5, []string{"role:key_client", "sector:" + maxStr(car.SectorID, "tech")}, 5)
	}

	// Annual O(1) Alumni & Protege Career Drift (once every 12 ticks).
	if ws.Clock.Tick%12 == 0 {
		drifted := 0
		for _, kind := range []string{kernel.RelFriend, kernel.RelProtege} {
			for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
				if kind == kernel.RelFriend && !modern.HasRelationTag(e, "alumni:uni") && !modern.HasRelationTag(e, "alumni:school") {
					continue
				}
				if drifted >= 5 {
					break
				}
				rel := ws.Graph.Get(e.ID)
				if rel == nil || rel.Meta == nil {
					continue
				}
				if rel.Meta[modern.MetaNpcRung] < 7 && kernel.SplitRNG(ws.Seed, "alumni_drift", rel.OtherEnd(actor.ID), ws.Clock.Tick).Float64() < 0.25 {
					rel.Meta[modern.MetaNpcRung]++
					rel.Meta[modern.MetaInfluence] = math.Min(0.98, rel.Meta[modern.MetaInfluence]+0.03)
				}
				drifted++
			}
		}
	}

	// Hard O(1) ceiling pruning if > MaxNonFamilyLivingContacts (<= 28).
	if modern.CountNonFamilyLivingContacts(ws, actor.ID) > modern.MaxNonFamilyLivingContacts {
		type pruneCand struct {
			rel *kernel.Relation
			oid kernel.EntityID
		}
		var cands []pruneCand
		for _, kind := range []string{kernel.RelAcquaintance, kernel.RelFriend, kernel.RelColleague, kernel.RelClient} {
			for _, e := range ws.Graph.Outgoing(actor.ID, kind) {
				oid := e.OtherEnd(actor.ID)
				if soc.ContactPins != nil && soc.ContactPins[oid] == modern.PinHigh {
					continue
				}
				if modern.HasRelationTag(e, "cofounder") {
					continue
				}
				if other := ws.Entities.Get(oid); other != nil && other.Alive {
					cands = append(cands, pruneCand{rel: ws.Graph.Get(e.ID), oid: oid})
				}
			}
		}
		slices.SortFunc(cands, func(a, b pruneCand) int {
			if a.rel.Strength < b.rel.Strength {
				return -1
			}
			if a.rel.Strength > b.rel.Strength {
				return 1
			}
			if a.rel.ID < b.rel.ID {
				return -1
			}
			return 1
		})
		excess := modern.CountNonFamilyLivingContacts(ws, actor.ID) - modern.MaxNonFamilyLivingContacts
		for i := 0; i < len(cands) && i < excess; i++ {
			ws.Graph.Remove(cands[i].rel.ID)
		}
	}
}

func (s *System) tickRivalryEvents(ctx *kernel.TickContext, actor *kernel.Entity, pc modern.PersonComponent, car modern.CareerComponent) {
	ws := ctx.State
	if pc.AgeYears < 18 || len(ws.PendingInterrupts) > 0 || car.EmployerID == 0 {
		return
	}
	for _, e := range ws.Graph.Outgoing(actor.ID, kernel.RelRival) {
		rel := ws.Graph.Get(e.ID)
		if rel == nil {
			continue
		}
		rival := ws.Entities.Get(rel.OtherEnd(actor.ID))
		if rival == nil || !rival.Alive {
			continue
		}
		if rel.Meta == nil {
			rel.Meta = make(map[string]float64)
		}
		rivScore := rel.Meta[modern.MetaRivalry]
		if rivScore >= 50 && ws.StoryletCooldowns[modern.StoryletRivalCreditTheft] <= ws.Clock.Tick &&
			kernel.SplitRNG(ws.Seed, "rival_credit", rival.ID, ws.Clock.Tick).Float64() < 0.04 {
			ws.StoryletCooldowns[modern.StoryletRivalCreditTheft] = ws.Clock.Tick + 12
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRivalCreditTheft, ws.Clock.Tick),
				StoryletID: modern.StoryletRivalCreditTheft,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   rival.ID,
				Title:      kernel.NewTextRef("modern.story.rival_credit.title", nil),
				Body:       kernel.NewTextRef("modern.story.rival_credit.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rival.ID)}),
				Choices: []kernel.InterruptChoice{
					{ID: "document_to_boss", Label: kernel.NewTextRef("modern.story.rival_credit.choice_document", nil)},
					{ID: "confront_privately", Label: kernel.NewTextRef("modern.story.rival_credit.choice_confront", nil)},
					{ID: "absorb_quietly", Label: kernel.NewTextRef("modern.story.rival_credit.choice_absorb", nil)},
				},
			})
			return
		}
		if rivScore >= 40 && car.TenureMonths >= 12 && car.Performance >= 70 && ws.StoryletCooldowns[modern.StoryletRivalPromotionRace] <= ws.Clock.Tick &&
			kernel.SplitRNG(ws.Seed, "rival_promo", rival.ID, ws.Clock.Tick).Float64() < 0.05 {
			ws.StoryletCooldowns[modern.StoryletRivalPromotionRace] = ws.Clock.Tick + 12
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRivalPromotionRace, ws.Clock.Tick),
				StoryletID: modern.StoryletRivalPromotionRace,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   rival.ID,
				Title:      kernel.NewTextRef("modern.story.rival_promo.title", nil),
				Body:       kernel.NewTextRef("modern.story.rival_promo.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rival.ID)}),
				Choices: []kernel.InterruptChoice{
					{ID: "outcompete_sprint", Label: kernel.NewTextRef("modern.story.rival_promo.choice_sprint", nil)},
					{ID: "joint_pitch_truce", Label: kernel.NewTextRef("modern.story.rival_promo.choice_truce", nil)},
					{ID: "call_in_sponsor", Label: kernel.NewTextRef("modern.story.rival_promo.choice_sponsor", nil)},
				},
			})
			return
		}
		if rivScore < 30 && ws.StoryletCooldowns[modern.StoryletRivalReconcile] <= ws.Clock.Tick &&
			kernel.SplitRNG(ws.Seed, "rival_reconcile", rival.ID, ws.Clock.Tick).Float64() < 0.15 {
			ws.StoryletCooldowns[modern.StoryletRivalReconcile] = ws.Clock.Tick + 18
			ws.EnqueueInterrupt(kernel.PendingInterrupt{
				ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletRivalReconcile, ws.Clock.Tick),
				StoryletID: modern.StoryletRivalReconcile,
				Tick:       ws.Clock.Tick,
				PhaseOrder: int(kernel.PhasePlayer),
				EventSeq:   ws.NextEventSeq(),
				TargetID:   rival.ID,
				Title:      kernel.NewTextRef("modern.story.rival_reconcile.title", nil),
				Body:       kernel.NewTextRef("modern.story.rival_reconcile.body", map[string]kernel.ParamValue{"Target": kernel.EntityParam(rival.ID)}),
				Choices: []kernel.InterruptChoice{
					{ID: "bury_the_hatchet", Label: kernel.NewTextRef("modern.story.rival_reconcile.choice_bury", nil)},
					{ID: "keep_distance", Label: kernel.NewTextRef("modern.story.rival_reconcile.choice_distance", nil)},
					{ID: "hold_grudge", Label: kernel.NewTextRef("modern.story.rival_reconcile.choice_ignore", nil)},
				},
			})
			return
		}
	}
}

func maxStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func firstActiveHobbyDiscipline(hob modern.HobbiesComponent) string {
	for _, h := range hob.Hobbies {
		if h.Active && h.Discipline != "" {
			return h.Discipline
		}
	}
	return ""
}

func sampleV130NPCTraits(rng *kernel.RNG) []string {
	pool := []string{
		modern.TraitAmbitious, modern.TraitCurious, modern.TraitFrugal,
		modern.TraitEmpathetic, modern.TraitLoyal,
	}
	i1 := rng.IntN(len(pool))
	i2 := (i1 + 1 + rng.IntN(len(pool)-1)) % len(pool)
	return []string{pool[i1], pool[i2]}
}

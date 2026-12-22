package social

import (
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const (
	statStress    kernel.StatID = "core:stat:stress"
	statEducation kernel.StatID = "core:stat:education"

	maxLivingFriends = 8
)

var milestoneAges = [...]int{25, 40, 60, 75}

// System maintains the asymmetric social graph, runs the lightweight ~150-LOC SimpleActorPolicy
// for autonomous cohort peers & grown children, and emits range-crossing Age 25/40/60/75
// milestone comparison cards that never miss under 3m or 12m cadences.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
}

func New(capitalMarketsPoolID kernel.EntityID) *System {
	return &System{CapitalMarketsPoolID: capitalMarketsPoolID}
}

func (*System) Name() string        { return "social" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State

	// 1. Maintain social graph strength decay & active actor support-network stress buffer.
	s.tickRelationships(ctx)

	// 2. Maintain online dating match queue, ghosting/catfishing, and romance storylets.
	if err := s.tickOnlineDatingAndRomance(ctx); err != nil {
		return err
	}

	// 2b. Monthly relationship strain drivers, LDR tracking, active disputes, and alimony lifecycle.
	if err := s.tickRelationshipConflicts(ctx); err != nil {
		return err
	}

	// 2c. v0.12.2 Secret affairs discovery, poly jealousy, unplanned conception & pregnancy lifecycle.
	if err := s.tickExpandedRelationships(ctx); err != nil {
		return err
	}

	// 2d. v0.13.0 Priority social circles, VIP pins, life-stage networking & workplace rivalries.
	if err := s.tickNetworkingV130(ctx); err != nil {
		return err
	}

	// 2e. v0.13.1 Identity discreet mode, law exposure, protagonist worldview & youth belief switching.
	if err := s.tickIdentityBeliefAndDiscreetV131(ctx); err != nil {
		return err
	}

	// 3. Range-crossing Age 25/40/60/75 milestone cards for active actor.
	if err := s.checkMilestones(ctx); err != nil {
		return err
	}

	// 4. Quarterly organic contacts growth & autonomous SimpleActorPolicy for alive non-active peers & grown family/cohabiting partners.
	if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		if err := s.growOrganicContacts(ctx); err != nil {
			return err
		}
		livingPersons := countLivingPersons(ws)
		familyOfActive := collectActiveFamilyIDs(ws)
		var firstFirmByCity map[kernel.EntityID]cityFirmSeed
		for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
			if pid == ws.ActiveActorID {
				continue
			}
			ent := ws.Entities.Get(pid)
			if ent == nil || !ent.Alive {
				continue
			}
			pcPtr, hasPC, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
			if err != nil || !hasPC || pcPtr.AgeYears < 18 {
				continue
			}
			if !pcPtr.IsPeer && !familyOfActive[pid] {
				if ws.ActiveActorID != 0 && len(ws.Graph.FindBetween(ws.ActiveActorID, pid, "")) > 0 {
					carC, hasCarC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
					pcCopy := *pcPtr
					s.maybeFormNPCMiniGraphEdge(ctx, ws, ent, &pcCopy, carC, hasCarC)
				}
				continue
			}
			if firstFirmByCity == nil {
				firstFirmByCity = indexFirstFirmByCity(ws, ctx.Components)
			}
			if err := s.runSimpleActorPolicy(ctx, ent, *pcPtr, &livingPersons, firstFirmByCity); err != nil {
				return err
			}
		}
	}
	return nil
}

type cityFirmSeed struct {
	id       kernel.EntityID
	sectorID string
}

func indexFirstFirmByCity(ws *kernel.WorldState, reg *kernel.ComponentRegistry) map[kernel.EntityID]cityFirmSeed {
	fids := ws.Entities.ByKind(kernel.KindFirm)
	out := make(map[kernel.EntityID]cityFirmSeed, min(len(fids), 128))
	for _, fid := range fids {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, hasF, _ := kernel.BorrowComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm); hasF && fc.CityID != 0 {
			if _, exists := out[fc.CityID]; !exists {
				out[fc.CityID] = cityFirmSeed{id: fid, sectorID: fc.SectorID}
			}
		}
	}
	return out
}

func collectActiveFamilyIDs(ws *kernel.WorldState) map[kernel.EntityID]bool {
	aid := ws.ActiveActorID
	if aid == 0 || ws.Graph == nil {
		return nil
	}
	fam := make(map[kernel.EntityID]bool, 16)
	for _, k := range modern.AllKinRelKinds() {
		ws.Graph.ForEachOutgoing(aid, k, func(edge *kernel.Relation) bool {
			if edge.To != aid {
				fam[edge.To] = true
			}
			return true
		})
		for _, edge := range ws.Graph.Incoming(aid, k) {
			if edge.From != aid {
				fam[edge.From] = true
			}
		}
	}
	for _, k := range [2]string{kernel.RelSpouse, kernel.RelCivilPartner} {
		ws.Graph.ForEachOutgoing(aid, k, func(edge *kernel.Relation) bool {
			if edge.To != aid {
				fam[edge.To] = true
			}
			return true
		})
	}
	ws.Graph.ForEachOutgoing(aid, kernel.RelPartner, func(edge *kernel.Relation) bool {
		if edge.To == aid {
			return true
		}
		st := modern.RelationStage(edge)
		if st == modern.StageCohabiting || st == modern.StageCohabitingCommon || st == modern.StageEngaged {
			fam[edge.To] = true
		}
		return true
	})
	return fam
}

func (*System) tickRelationships(ctx *kernel.TickContext) {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	actorPC, hasAPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if hasAPC && modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC) {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, actorPC)
	}
	socProf, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial)

	agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, nil, nil, nil, nil)
	friendDecay := 0.25 * (1.0 - agg.FriendDecayDiscount)
	hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	if hasHC {
		if dep, okDep := modern.HasChronic(&hc, modern.MHKindDepression); okDep && dep.Stage != "managed" {
			friendDecay += 0.15 // Unmanaged depression accelerates friend/acquaintance social withdrawal
		}
	}
	audFamilyDecay := 0.0
	if hasHC && modern.HasActiveHabitStage(&hc, modern.HabitAlcohol, modern.HabitStageDependent) {
		audFamilyDecay = 0.5
	}
	support := 0.0
	var pruneIDs []kernel.RelationID
	allRelKinds := []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild, kernel.RelFriend, kernel.RelMentor,
		kernel.RelColleague, kernel.RelBoss, kernel.RelAcquaintance, kernel.RelPartner,
		kernel.RelExPartner, kernel.RelExSpouse, kernel.RelAppMatch,
	}
	for _, kind := range allRelKinds {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			rel := ws.Graph.Get(edge.ID)
			if rel == nil {
				continue
			}
			other := ws.Entities.Get(rel.OtherEnd(actor.ID))
			if other == nil {
				continue
			}
			if !other.Alive {
				if (kind == kernel.RelSpouse && modern.RelationStage(rel) == modern.StageMarried) ||
					(kind == kernel.RelCivilPartner && modern.RelationStage(rel) == modern.StageCivilUnion) {
					modern.SetRelationStage(rel, modern.StageWidowed, ws.Clock.Tick)
				}
				continue
			}
			if kind == kernel.RelChild {
				if childPC, hasCPC, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); hasCPC && childPC.AgeYears < 18 {
					dev := modern.EnsureChildDev(&childPC)
					invDelta := 0.3
					if hasAPC {
						switch {
						case actorPC.LegalStatus == modern.LegalStatusIncarcerated || (actorPC.ResidenceCityID != childPC.ResidenceCityID && ws.Clock.Tick > dev.LastMentoredTick+6):
							invDelta = -1.0
						case actorPC.ChildCareTier == modern.ChildCareFamily || actorPC.BandwidthCap-actorPC.BandwidthUsed >= 15:
							invDelta = 1.2
						case actorPC.ChildCareTier == modern.ChildCareNanny:
							invDelta = 0.6
						}
					}
					invDelta += 0.6 * float64(len(dev.Extracurriculars))
					dev.ParentInvolvement = kernel.Clamp(dev.ParentInvolvement+invDelta*0.18, 0, 100)
					if dev.ParentInvolvement >= 60 {
						rel.Strength = kernel.Clamp(rel.Strength+0.35-audFamilyDecay, 25, 100)
					} else if dev.ParentInvolvement < 30 && childPC.AgeYears >= 6 {
						floor := 25.0
						if hasAPC && actorPC.LegalStatus == modern.LegalStatusIncarcerated {
							floor = 5.0
						}
						rel.Strength = kernel.Clamp(rel.Strength-0.45-audFamilyDecay, floor, 100)
					} else if audFamilyDecay > 0 {
						rel.Strength = kernel.Clamp(rel.Strength-audFamilyDecay, 25, 100)
					}
					for _, rev := range ws.Graph.FindBetween(other.ID, actor.ID, kernel.RelParent) {
						if rRel := ws.Graph.Get(rev); rRel != nil {
							rRel.Strength = rel.Strength
						}
					}
					_ = kernel.SetComponent(other, ctx.Components, modern.CompPerson, childPC)
					continue
				}
			}
			switch kind {
			case kernel.RelFriend, kernel.RelMentor, kernel.RelColleague, kernel.RelBoss, kernel.RelAcquaintance:
				// v2.19.0 I5: Dunbar silence-duration friendship decay replacing constant 0.25/mo decay.
				lastActionTick := rel.CreatedAt
				if rel.Meta != nil && rel.Meta[modern.MetaLastActionTick] > 0 {
					lastActionTick = kernel.Tick(rel.Meta[modern.MetaLastActionTick])
				}
				monthsSilent := int(ws.Clock.Tick - lastActionTick)
				if monthsSilent < 0 {
					monthsSilent = 0
				}
				dec := modern.DunbarSilenceDecay(monthsSilent, friendDecay)
				if hasAPC {
					if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); okO {
						if opc.ResidenceCountryID != 0 && actorPC.ResidenceCountryID != 0 && opc.ResidenceCountryID != actorPC.ResidenceCountryID {
							if kind == kernel.RelFriend || kind == kernel.RelMentor || kind == kernel.RelColleague || kind == kernel.RelAcquaintance {
								dec *= 2.0
							}
						} else if opc.ResidenceCityID != 0 && actorPC.ResidenceCityID != 0 && opc.ResidenceCityID != actorPC.ResidenceCityID {
							// v1.4.0 Domestic inter-city distance social decay (1.45x).
							if kind == kernel.RelFriend || kind == kernel.RelMentor || kind == kernel.RelColleague || kind == kernel.RelAcquaintance {
								dec *= 1.45
							}
						}
					}
				}
				rel.Strength = kernel.Clamp(rel.Strength-dec-audFamilyDecay, 0, 100)
			case kernel.RelParent:
				// v1.4.0 Diaspora filial pressure & elderly parent remittance health resilience.
				if hasAPC {
					if opc, okO, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); okO {
						lastRemit := kernel.Tick(rel.Meta["last_remit_tick"])
						lastRatio := rel.Meta["last_remit_ratio"]
						if lastRemit > 0 && ws.Clock.Tick <= lastRemit+2 && lastRatio >= 0.25 && opc.AgeYears >= 65 {
							other.BaseStats["core:stat:health"] = kernel.Clamp(other.BaseStats["core:stat:health"]+0.15, 0, 100)
						}
						if opc.ResidenceCountryID != 0 && actorPC.ResidenceCountryID != 0 && opc.ResidenceCountryID != actorPC.ResidenceCountryID {
							var parentWage kernel.Amount = 200_000
							parentCcy := kernel.ReserveCurrency
							if pCityEnt := ws.Entities.Get(opc.ResidenceCityID); pCityEnt != nil {
								if pCity, okC, _ := kernel.GetComponent[modern.CityComponent](pCityEnt, ctx.Components, modern.CompCity); okC && pCity.MedianFormalWage > 0 {
									if pCtryEnt := ws.Entities.Get(pCity.CountryID); pCtryEnt != nil {
										if pCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](pCtryEnt, ctx.Components, modern.CompCountry); okCC {
											parentCcy = pCC.Currency
											parentWage = modern.ScaledNominalAmount(pCity.MedianFormalWage, pCC.CPIIndex, ws.RedenomFactor[parentCcy])
										}
									}
								}
							}
							var actorIncomeUSD kernel.Amount
							if aCar, okAC, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); okAC && aCar.MonthlySalary > 0 {
								actorIncomeUSD = modern.ConvertCurrencyFX(ws, aCar.MonthlySalary, aCar.Currency, kernel.ReserveCurrency)
							}
							parentWageUSD := modern.ConvertCurrencyFX(ws, parentWage, parentCcy, kernel.ReserveCurrency)
							parentCash := ws.Ledger.Balance(other.ID, parentCcy)
							parentNeedsHelp := opc.AgeYears >= 65 && parentCash < parentWage*2
							noRecentRemit := lastRemit == 0 || ws.Clock.Tick > lastRemit+6 || lastRatio < 0.10
							if parentNeedsHelp && noRecentRemit && actorIncomeUSD >= parentWageUSD*2 {
								actor.BaseStats["core:stat:stress"] = kernel.Clamp(actor.BaseStats["core:stat:stress"]+0.5, 0, 100)
								rel.Strength = kernel.Clamp(rel.Strength-0.25, 10, 100)
							}
						}
					}
				}
				if audFamilyDecay > 0 {
					rel.Strength = kernel.Clamp(rel.Strength-audFamilyDecay, 0, 100)
				}
			case kernel.RelPartner:
				lastTick := kernel.Tick(rel.Meta[modern.MetaLastInteractTick])
				if ws.Clock.Tick >= lastTick+3 {
					rel.Strength = kernel.Clamp(rel.Strength-0.10-audFamilyDecay, 0, 100)
					rel.Meta[modern.MetaRomance] = kernel.Clamp(rel.Meta[modern.MetaRomance]-0.15, 0, 100)
				} else if audFamilyDecay > 0 {
					rel.Strength = kernel.Clamp(rel.Strength-audFamilyDecay, 0, 100)
				}
			case kernel.RelAppMatch, kernel.RelExPartner, kernel.RelExSpouse:
				// Managed explicitly by dating/relationship actions.
			default:
				if audFamilyDecay > 0 {
					rel.Strength = kernel.Clamp(rel.Strength-audFamilyDecay, 0, 100)
				}
			}
			if (ws.Clock.Tick%12 == 0 || rel.Meta[modern.MetaCompatibility] == 0) &&
				(kind == kernel.RelPartner || kind == kernel.RelAppMatch || kind == kernel.RelAcquaintance || kind == kernel.RelFriend || kind == kernel.RelColleague || kind == kernel.RelBoss) {
				ComputePairCompatOnGraph(ws, ctx.Components, actor.ID, other.ID, socProf.DatingProfile.Intent, rel)
			}
			if kind != kernel.RelAppMatch && kind != kernel.RelExPartner && kind != kernel.RelExSpouse && kind != kernel.RelPartner &&
				kind != kernel.RelBoss && kind != kernel.RelRival && kind != kernel.RelTeacher && kind != kernel.RelProfessor &&
				kind != kernel.RelInvestor && kind != kernel.RelClient && kind != kernel.RelServicePro && rel.Strength >= 60 {
				support += 0.15
			}
			if (kind == kernel.RelAcquaintance || kind == kernel.RelColleague || kind == kernel.RelBoss) &&
				rel.Strength < 15 && modern.RelationStage(rel) == modern.StageAcquaintance {
				lastTick := kernel.Tick(rel.Meta[modern.MetaLastInteractTick])
				if lastTick == 0 {
					lastTick = rel.CreatedAt
				}
				if ws.Clock.Tick >= lastTick+24 {
					pruneIDs = append(pruneIDs, rel.ID)
				}
			}
		}
	}
	for _, pid := range pruneIDs {
		ws.Graph.Remove(pid)
	}
	if support > 0 {
		actor.BaseStats[statStress] = kernel.Clamp(actor.BaseStats[statStress]-minFloat(support, 0.6), 0, 100)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (*System) checkMilestones(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !has {
		return err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return nil
	}
	for _, targetAge := range milestoneAges {
		if pc.LastMilestoneAge < targetAge && pc.AgeYears >= targetAge {
			pc.LastMilestoneAge = targetAge
			alivePeers := 0
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelPeer) {
				if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
					alivePeers++
				}
			}
			if alivePeers > 0 {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.milestone_peers", map[string]kernel.ParamValue{
					"Age":   kernel.IntParam(int64(targetAge)),
					"Peers": kernel.IntParam(int64(alivePeers)),
				}), nil)
			}
		}
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// runSimpleActorPolicy executes a compact deterministic autonomous policy for cohort peers
// and grown children: employment, lifestyle discipline, education growth, and SFC savings/investing.
func (s *System) runSimpleActorPolicy(ctx *kernel.TickContext, ent *kernel.Entity, pc modern.PersonComponent, livingPersons *int, firstFirmByCity map[kernel.EntityID]cityFirmSeed) error {
	ws := ctx.State
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if !okCi || !okCC {
		return nil
	}

	ambitious := slices.Contains(pc.Traits, "ambitious")
	frugal := slices.Contains(pc.Traits, "frugal")
	riskTaker := slices.Contains(pc.Traits, "risk_taker")

	// 1. Education drift.
	eduGain := 0.4
	if ambitious {
		eduGain = 0.8
	}
	ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+eduGain, 0, 100)

	// 2. Employment search if unemployed (skipping retirees and extreme_poverty homemakers).
	car, _, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	if car.EmployerID == 0 && !pc.Retired && pc.FamilyWealthClass != modern.FamilyClassExtremePoverty {
		isActiveChild := ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID && len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild)) > 0
		if isActiveChild {
			choice := modern.SelectAdultChildCareer(pc, ent.BaseStats[statEducation], ws.Seed, ent.ID, ws.Clock.Tick)
			firmID := kernel.EntityID(0)
			sectorID := choice.SectorID
			for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
				fEnt := ws.Entities.Get(fid)
				if fEnt == nil || !fEnt.Alive {
					continue
				}
				fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
				if okF && fc.CityID == pc.ResidenceCityID && fc.SectorID == choice.SectorID {
					firmID = fid
					break
				}
			}
			if firmID == 0 {
				if seed, ok := firstFirmByCity[pc.ResidenceCityID]; ok {
					firmID = seed.id
					if sectorID == "" {
						sectorID = seed.sectorID
					}
				}
			}
			if firmID != 0 {
				salMult := choice.WageMult
				if salMult <= 0 {
					salMult = 0.95
				}
				if ambitious {
					salMult *= 1.12
				}
				scaledMedWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				sal := kernel.Amount(math.Round(float64(scaledMedWage) * salMult))
				if sal < 100 {
					sal = 100
				}
				ws.Graph.Add(kernel.Relation{From: ent.ID, To: firmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
				car = modern.CareerComponent{
					EmployerID:        firmID,
					EmployerCityID:    pc.ResidenceCityID,
					EmployerCountryID: pc.ResidenceCountryID,
					CareerDefID:       choice.CareerDefID,
					SectorID:          sectorID,
					TrackID:           choice.TrackID,
					Rung:              choice.Rung,
					RemoteTier:        modern.RemoteOnsite,
					Currency:          cc.Currency,
					MonthlySalary:     sal,
					BandwidthCost:     44,
					Performance:       62,
					LastCOLACPIIndex:  cc.CPIIndex,
				}
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car); err != nil {
					return err
				}
			}
		} else if seed, ok := firstFirmByCity[pc.ResidenceCityID]; ok {
			salMult := 0.95
			if ambitious {
				salMult = 1.25
			}
			scaledMedWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
			sal := kernel.Amount(math.Round(float64(scaledMedWage) * salMult))
			if sal < 100 {
				sal = 100
			}
			ws.Graph.Add(kernel.Relation{From: ent.ID, To: seed.id, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
			car = modern.CareerComponent{
				EmployerID:        seed.id,
				EmployerCityID:    pc.ResidenceCityID,
				EmployerCountryID: pc.ResidenceCountryID,
				CareerDefID:       modern.DefaultCareerIDForSector(seed.sectorID),
				SectorID:          seed.sectorID,
				RemoteTier:        modern.RemoteOnsite,
				Currency:          cc.Currency,
				MonthlySalary:     sal,
				BandwidthCost:     44,
				Performance:       60,
				LastCOLACPIIndex:  cc.CPIIndex,
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car); err != nil {
				return err
			}
		}
	}

	if err := s.tickAutonomousNPCLife(ctx, ent, &pc, city, cc, livingPersons); err != nil {
		return err
	}

	// 3. Solvency-aware lifestyle adjustment.
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	cash := ws.Ledger.Balance(ent.ID, cc.Currency)
	if frugal || cash < scaledWage*2 {
		pc.LifestyleTier = modern.LifestyleFrugal
	} else if cash > scaledWage*18 && !frugal {
		pc.LifestyleTier = modern.LifestyleComfortable
	} else {
		pc.LifestyleTier = modern.LifestyleModest
	}
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	// Reload cc/city if relocated by autonomous policy before surplus investing.
	if pc.ResidenceCityID != cityEnt.ID {
		if ncEnt := ws.Entities.Get(pc.ResidenceCityID); ncEnt != nil {
			if nci, okNCi, _ := kernel.GetComponent[modern.CityComponent](ncEnt, ctx.Components, modern.CompCity); okNCi {
				cityEnt = ncEnt
				city = nci
			}
		}
		if ncoEnt := ws.Entities.Get(pc.ResidenceCountryID); ncoEnt != nil {
			if ncc, okNCC, _ := kernel.GetComponent[modern.CountryComponent](ncoEnt, ctx.Components, modern.CompCountry); okNCC {
				countryEnt = ncoEnt
				cc = ncc
			}
		}
		scaledWage = modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		cash = ws.Ledger.Balance(ent.ID, cc.Currency)
	}

	// 4. Surplus investing (25% of excess cash > 6x median wage into equities or sovereign bonds, 100% SFC).
	reserve := scaledWage * 6
	if cash <= reserve {
		return nil
	}
	investAmt := (cash - reserve) / 4
	if investAmt < 1_000 {
		return nil
	}

	if (riskTaker || ambitious) && s.CapitalMarketsPoolID != 0 {
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			mEnt := ws.Entities.Get(mid)
			if mEnt == nil || !mEnt.Alive {
				continue
			}
			mc, hasM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
			if !hasM || mc.IsCompanyListing || modern.NormalizeMarketAssetClass(mc) == modern.AssetClassCrypto || mc.CountryID != pc.ResidenceCountryID || mc.Price <= 0 {
				continue
			}
			shares := int64(investAmt / mc.Price)
			if shares < 1 {
				break
			}
			cost, err := kernel.MulDiv(mc.Price, shares, 1)
			if err != nil || cost <= 0 || cost > cash {
				break
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, s.CapitalMarketsPoolID, mc.Currency, cost, "peer:equity_buy", false); err == nil {
				existing := ws.Graph.FindBetween(ent.ID, mid, kernel.RelOwns)
				if len(existing) > 0 {
					rel := ws.Graph.Get(existing[0])
					rel.Meta["qty_millis"] += float64(shares * 1000)
					rel.Meta["qty"] += float64(shares)
				} else {
					ws.Graph.Add(kernel.Relation{
						From: ent.ID, To: mid, Kind: kernel.RelOwns,
						Meta:      map[string]float64{"qty": float64(shares), "qty_millis": float64(shares * 1000)},
						CreatedAt: ws.Clock.Tick,
					})
				}
			}
			return nil
		}
	}

	// Conservative peers buy domestic Sovereign Bond (capped per NPC to prevent 100y entity bloat).
	if cc.TreasuryID != 0 && countOwnedBonds(ws, ctx.Components, ent.ID) < modern.MaxAutonomousNPCBonds {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, investAmt, "peer:bond_buy", false); err == nil {
			bondEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindItem,
				DefID:     "modern:bond:sovereign",
				NameRef:   kernel.NewTextRef("modern.bond.name", map[string]kernel.ParamValue{"Country": kernel.EntityParam(pc.ResidenceCountryID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			bondCoupon := modern.SovereignBondYield(
				countryEnt.BaseStats["modern:stat:policy_rate"],
				countryEnt.BaseStats["modern:stat:stability"],
				countryEnt.BaseStats["modern:stat:inflation"],
				60,
			)
			_ = kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
				CountryID:    pc.ResidenceCountryID,
				Currency:     cc.Currency,
				Principal:    investAmt,
				YieldRate:    bondCoupon,
				TenorMonths:  60,
				CouponRate:   bondCoupon,
				IssuedTick:   ws.Clock.Tick,
				MaturityTick: ws.Clock.Tick + 60,
				PurchaseCost: investAmt,
			})
			ws.Graph.Add(kernel.Relation{From: ent.ID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
	}
	return nil
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// Subscribe wires EventCurrencyRedenominated to rescale local currency commitments inside SocialProfileComponent.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
	bus.Subscribe(modern.EventSecretExposed, s.onSecretExposed)
}

func (s *System) onRedenominate(ctx *kernel.TickContext, evt kernel.Event) error {
	p, ok := evt.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 || p.Currency == "" {
		return nil
	}
	ws := ctx.State
	if ws == nil || ws.Entities == nil {
		return nil
	}
	rescaleSocialAmt := func(amt kernel.Amount) kernel.Amount {
		if amt <= 0 {
			return amt
		}
		scaled, err := kernel.MulDiv(amt, 1, p.Factor)
		if err != nil {
			return amt
		}
		if scaled < 1 {
			return 1
		}
		return scaled
	}

	countryCcy := make(map[kernel.EntityID]kernel.ResourceID, 8)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC {
				countryCcy[cid] = cc.Currency
			}
		}
	}

	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil {
			continue
		}
		soc, hasSoc, err := kernel.GetComponent[modern.SocialProfileComponent](ent, ctx.Components, modern.CompSocial)
		if err != nil || !hasSoc {
			continue
		}
		var resCcy kernel.ResourceID
		if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); hasPC {
			resCcy = countryCcy[pc.ResidenceCountryID]
		}
		matchesCcy := func(ccy kernel.ResourceID) bool {
			if ccy != "" {
				return ccy == p.Currency
			}
			return resCcy == p.Currency
		}

		dirty := false
		if soc.TermLifeFaceLocal > 0 && matchesCcy(soc.TermLifeCurrency) {
			soc.TermLifeFaceLocal = rescaleSocialAmt(soc.TermLifeFaceLocal)
			dirty = true
		}
		if soc.Apprenticeship != nil && soc.Apprenticeship.MonthlyStipend > 0 && matchesCcy(soc.Apprenticeship.Currency) {
			soc.Apprenticeship.MonthlyStipend = rescaleSocialAmt(soc.Apprenticeship.MonthlyStipend)
			dirty = true
		}
		if soc.ActiveInvestorOffer != nil && soc.ActiveInvestorOffer.MaxCheckLocal > 0 && matchesCcy(soc.ActiveInvestorOffer.Currency) {
			soc.ActiveInvestorOffer.MaxCheckLocal = rescaleSocialAmt(soc.ActiveInvestorOffer.MaxCheckLocal)
			dirty = true
		}
		if soc.ActiveIVF != nil && soc.ActiveIVF.CostPaid > 0 && matchesCcy(soc.ActiveIVF.Currency) {
			soc.ActiveIVF.CostPaid = rescaleSocialAmt(soc.ActiveIVF.CostPaid)
			dirty = true
		}
		if soc.ActiveSurrogacy != nil && soc.ActiveSurrogacy.CostPaid > 0 && matchesCcy(soc.ActiveSurrogacy.Currency) {
			soc.ActiveSurrogacy.CostPaid = rescaleSocialAmt(soc.ActiveSurrogacy.CostPaid)
			dirty = true
		}
		if soc.ActiveAdoption != nil && soc.ActiveAdoption.CostPaid > 0 && matchesCcy(soc.ActiveAdoption.Currency) {
			soc.ActiveAdoption.CostPaid = rescaleSocialAmt(soc.ActiveAdoption.CostPaid)
			dirty = true
		}
		if dirty {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompSocial, soc); err != nil {
				return err
			}
		}
	}
	return nil
}

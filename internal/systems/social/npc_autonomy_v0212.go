package social

import (
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

func countLivingPersons(ws *kernel.WorldState) int {
	if ws == nil || ws.Entities == nil {
		return 0
	}
	count := 0
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		if p := ws.Entities.Get(pid); p != nil && p.Alive {
			count++
		}
	}
	return count
}

func countOwnedBonds(ws *kernel.WorldState, comps *kernel.ComponentRegistry, ownerID kernel.EntityID) int {
	if ws == nil || ws.Graph == nil || comps == nil || ownerID == 0 {
		return 0
	}
	n := 0
	for _, e := range ws.Graph.Outgoing(ownerID, kernel.RelOwns) {
		if item := ws.Entities.Get(e.To); item != nil && item.Alive && item.Kind == kernel.KindItem {
			if _, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](item, comps, modern.CompBond); okB {
				n++
			}
		}
	}
	return n
}

func npcHasRomanticEdgeWith(ws *kernel.WorldState, a, b kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil || a == 0 || b == 0 {
		return false
	}
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFling, kernel.RelAppMatch} {
		if len(ws.Graph.FindBetween(a, b, rk)) > 0 || len(ws.Graph.FindBetween(b, a, rk)) > 0 {
			return true
		}
	}
	return false
}

func npcLivingSpouseID(ws *kernel.WorldState, pid kernel.EntityID) (kernel.EntityID, bool) {
	if ws == nil || ws.Graph == nil || pid == 0 {
		return 0, false
	}
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, e := range ws.Graph.Outgoing(pid, rk) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			other := ws.Entities.Get(e.To)
			if other != nil && other.Alive {
				return other.ID, true
			}
		}
	}
	return 0, false
}

func npcCountLivingChildren(ws *kernel.WorldState, pid kernel.EntityID) int {
	if ws == nil || ws.Graph == nil || pid == 0 {
		return 0
	}
	n := 0
	for _, e := range ws.Graph.Outgoing(pid, kernel.RelChild) {
		if c := ws.Entities.Get(e.To); c != nil && c.Alive {
			n++
		}
	}
	return n
}

func isKinOfActiveActor(ws *kernel.WorldState, pid kernel.EntityID) string {
	if ws == nil || ws.Graph == nil || ws.ActiveActorID == 0 || pid == 0 || pid == ws.ActiveActorID {
		return ""
	}
	kinds := append(modern.AllKinRelKinds(), kernel.RelSpouse, kernel.RelCivilPartner)
	// AUD-12: Inspect directed outgoing edge (active -> pid) FIRST so asymmetric kinship
	// (e.g. active -> sibling's newborn = RelNieceNephew) is never inverted by the reverse edge (baby -> active = RelAuntUncle).
	for _, rk := range kinds {
		if len(ws.Graph.FindBetween(ws.ActiveActorID, pid, rk)) > 0 {
			return rk
		}
	}
	for _, rk := range kinds {
		if len(ws.Graph.FindBetween(pid, ws.ActiveActorID, rk)) > 0 {
			switch rk {
			case kernel.RelAuntUncle:
				return kernel.RelNieceNephew
			case kernel.RelNieceNephew:
				return kernel.RelAuntUncle
			case kernel.RelParent:
				return kernel.RelChild
			case kernel.RelChild:
				return kernel.RelParent
			case kernel.RelGrandparent:
				return kernel.RelGrandchild
			case kernel.RelGrandchild:
				return kernel.RelGrandparent
			default:
				return rk
			}
		}
	}
	return ""
}

func isFamilyOrPartnerOfActiveActor(ws *kernel.WorldState, pid kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil || ws.ActiveActorID == 0 || pid == 0 || pid == ws.ActiveActorID {
		return false
	}
	if isKinOfActiveActor(ws, pid) != "" {
		return true
	}
	return len(ws.Graph.FindBetween(ws.ActiveActorID, pid, kernel.RelPartner)) > 0 ||
		len(ws.Graph.FindBetween(pid, ws.ActiveActorID, kernel.RelPartner)) > 0
}

func isParentOfActiveActor(ws *kernel.WorldState, pid kernel.EntityID) bool {
	return ws != nil && ws.Graph != nil && ws.ActiveActorID != 0 && pid != 0 &&
		len(ws.Graph.FindBetween(ws.ActiveActorID, pid, kernel.RelParent)) > 0
}

func setEntityLocatedCity(ws *kernel.WorldState, entID, cityID kernel.EntityID) {
	if ws == nil || ws.Graph == nil || entID == 0 || cityID == 0 {
		return
	}
	for _, le := range slices.Clone(ws.Graph.Outgoing(entID, kernel.RelLocatedIn)) {
		ws.Graph.Remove(le.ID)
	}
	ws.Graph.Add(kernel.Relation{
		From:      entID,
		To:        cityID,
		Kind:      kernel.RelLocatedIn,
		CreatedAt: ws.Clock.Tick,
	})
}

func pickAutonomousRelocCity(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	curCityID, curCountryID kernel.EntityID,
	domesticSplit float64,
	rng *kernel.RNG,
) (kernel.EntityID, kernel.EntityID) {
	if domesticSplit <= 0 {
		domesticSplit = 0.72
	}
	var domestic, abroad [][2]kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if cid == curCityID {
			continue
		}
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, comps, modern.CompCity)
		if !okCi || ci.CountryID == 0 {
			continue
		}
		coEnt := ws.Entities.Get(ci.CountryID)
		if coEnt == nil || !coEnt.Alive {
			continue
		}
		if _, okCC, _ := kernel.GetComponent[modern.CountryComponent](coEnt, comps, modern.CompCountry); !okCC {
			continue
		}
		pair := [2]kernel.EntityID{cid, ci.CountryID}
		if ci.CountryID == curCountryID {
			domestic = append(domestic, pair)
		} else {
			abroad = append(abroad, pair)
		}
	}
	if len(domestic) > 0 && (len(abroad) == 0 || rng.Float64() < domesticSplit) {
		pick := domestic[rng.IntN(len(domestic))]
		return pick[0], pick[1]
	}
	if len(abroad) > 0 {
		pick := abroad[rng.IntN(len(abroad))]
		return pick[0], pick[1]
	}
	return 0, 0
}

// tickAutonomousNPCLife executes deterministic quarterly lifecycle transitions (widowhood sync,
// career promotion/retirement, marriage, reproduction, and relocation) for non-active NPCs
// under strict population caps and 100% Stock-Flow Consistency.
func (s *System) tickAutonomousNPCLife(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	livingPersons *int,
) error {
	ws := ctx.State
	if ws == nil || ws.ActiveActorID == 0 || ent == nil || ent.ID == ws.ActiveActorID || !ent.Alive {
		return nil
	}
	rng := kernel.SplitRNG(ws.Seed, "npc_autonomy", ent.ID, ws.Clock.Tick)
	modern.EnsurePersonTypology(pc)
	typMod := modern.ComputeNPCDecisionModulators(pc.Typology)

	// A. Sync widowhood on NPC spouse/civil-partner edges when a partner has passed away.
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, e := range ws.Graph.Outgoing(ent.ID, rk) {
			rel := ws.Graph.Get(e.ID)
			if rel == nil {
				continue
			}
			st := modern.RelationStage(rel)
			if st == modern.StageDivorced || st == modern.StageWidowed {
				continue
			}
			if other := ws.Entities.Get(e.To); other != nil && !other.Alive {
				modern.SetRelationStage(rel, modern.StageWidowed, ws.Clock.Tick)
			}
		}
	}

	// B. Autonomous career progression (rungs 0..5) and Age 65+ retirement.
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	if ws.Clock.Tick%12 == 0 {
		modern.ApplyAnnualNPCTypologyDrift(ws, ent, pc, car, hasCar)
		typMod = modern.ComputeNPCDecisionModulators(pc.Typology)
	}
	scaledMedWage := modern.ScaleLocalReal2026(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if pc.AgeYears >= 65 && !pc.Retired && !isParentOfActiveActor(ws, ent.ID) {
		pc.Retired = true
		if hasCar && car.EmployerID != 0 {
			for _, ee := range slices.Clone(ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy)) {
				ws.Graph.Remove(ee.ID)
			}
			car.EmployerID = 0
			car.MonthlySalary = 0
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car)
		}
	} else if hasCar && car.EmployerID != 0 && pc.AgeYears < 65 && car.Rung < 5 {
		// v2.19.0 I5: Demographic & skill-derived NPC promotion curve replacing flat 12%/18% rolls.
		promoProb := modern.NPCPromotionHazard(pc.AgeYears, car.Rung, float64(pc.Innate.Normalized().Intellect))
		if slices.Contains(pc.Traits, "ambitious") || ent.BaseStats[statEducation] >= 70 {
			promoProb *= 1.25
		}
		if rng.Float64() < promoProb {
			car.Rung++
			if next, okNext := modern.NextCareerRung(car.CareerDefID); okNext && next.NextCareerID != "" {
				car.CareerDefID = next.NextCareerID
			}
			if nextSal, mErr := kernel.MulDiv(car.MonthlySalary, 108, 100); mErr == nil && nextSal > car.MonthlySalary {
				salCap := scaledMedWage * 35 / 10
				if salCap > 0 && nextSal > salCap {
					nextSal = salCap
				}
				car.MonthlySalary = nextSal
			}
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car)
		}
	}

	// B2. Reciprocal adult-child elder care offer when aging protagonist (68+) needs support.
	if ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID && pc.AgeYears >= 25 && !pc.Retired {
		if edges := ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild); len(edges) > 0 {
			if childRel := ws.Graph.Get(edges[0]); childRel != nil && childRel.Strength >= 60 {
				if actEnt := ws.Entities.Get(ws.ActiveActorID); actEnt != nil && actEnt.Alive {
					actPC, okAct, _ := kernel.GetComponent[modern.PersonComponent](actEnt, ctx.Components, modern.CompPerson)
					actHC, _, _ := kernel.GetComponent[modern.HealthComponent](actEnt, ctx.Components, modern.CompHealth)
					careNeed := modern.CareNeedTier(actHC.ElderAutonomy)
					if okAct && actPC.AgeYears >= 68 && actPC.ReciprocalCare == nil &&
						(careNeed != modern.CareNeedNone || actEnt.BaseStats["core:stat:health"] < 55) &&
						len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletElderReciprocalCare] <= ws.Clock.Tick {
						offerMode := ""
						sharePct := 0
						coResThreshold := 75.0 - typMod.CoResidenceBias*35.0
						if childRel.Strength >= coResThreshold && pc.ResidenceCityID == actPC.ResidenceCityID && typMod.CoResidenceBias > -0.15 {
							offerMode = modern.ReciprocalModeCoResidence
						} else {
							aideCost := modern.SelfElderCareMonthlyCostLocal(modern.SelfElderCareInHomeAide, actHC.ElderAutonomy, scaledMedWage)
							if aideCost > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) >= aideCost*6 {
								offerMode = modern.ReciprocalModeCostAide
								sharePct = 40
								if careNeed == modern.CareNeedFullTime {
									offerMode = modern.ReciprocalModeCostFac
									sharePct = 35
								}
							}
						}
						if offerMode != "" && kernel.SplitRNG(ws.Seed, "social.reciprocal_care_offer", ent.ID, ws.Clock.Tick).Float64() < 0.35 {
							actPC.ReciprocalCare = &modern.ReciprocalCareOffer{
								ChildID:       ent.ID,
								Mode:          offerMode,
								CostSharePct:  sharePct,
								OfferedAtTick: ws.Clock.Tick,
								Accepted:      false,
							}
							_ = kernel.SetComponent(actEnt, ctx.Components, modern.CompPerson, actPC)
							if ws.StoryletCooldowns == nil {
								ws.StoryletCooldowns = make(map[string]kernel.Tick)
							}
							ws.StoryletCooldowns[modern.StoryletElderReciprocalCare] = ws.Clock.Tick + 36
							ws.EnqueueInterrupt(kernel.PendingInterrupt{
								ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletElderReciprocalCare, ent.ID, ws.Clock.Tick),
								StoryletID: modern.StoryletElderReciprocalCare,
								Tick:       ws.Clock.Tick,
								PhaseOrder: int(kernel.PhasePlayer),
								EventSeq:   ws.NextEventSeq(),
								Title:      kernel.NewTextRef("modern.story.elder_reciprocal_care.title", map[string]kernel.ParamValue{"Child": kernel.EntityParam(ent.ID)}),
								Body:       kernel.NewTextRef("modern.story.elder_reciprocal_care.body", map[string]kernel.ParamValue{"Child": kernel.EntityParam(ent.ID)}),
								Choices: []kernel.InterruptChoice{
									{ID: "accept_care", Label: kernel.NewTextRef("modern.story.elder_reciprocal_care.choice_accept", nil)},
									{ID: "decline_care", Label: kernel.NewTextRef("modern.story.elder_reciprocal_care.choice_decline", nil)},
								},
							})
						}
					}
				}
			}
		}
	}

	// B3. Bidirectional NPC-initiated interrupts (v2.4.0 G5): kin bailout, venture co-invest invite, estranged reconciliation.
	if ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID && len(ws.PendingInterrupts) == 0 && ws.Clock.Tick%6 == 0 {
		if actEnt := ws.Entities.Get(ws.ActiveActorID); actEnt != nil && actEnt.Alive {
			if actPC, okAct, _ := kernel.GetComponent[modern.PersonComponent](actEnt, ctx.Components, modern.CompPerson); okAct && actPC.AgeYears >= 20 && actPC.LegalStatus != modern.LegalStatusIncarcerated {
				actCash := ws.Ledger.Balance(actEnt.ID, cc.Currency)
				kinRel := isKinOfActiveActor(ws, ent.ID)
				bestStrength := 0.0
				hasRel := false
				for _, relKindCheck := range []string{kernel.RelSibling, kernel.RelParent, kernel.RelChild, kernel.RelFriend, kernel.RelColleague, kernel.RelCousin} {
					for _, rid := range ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, relKindCheck) {
						if r := ws.Graph.Get(rid); r != nil {
							hasRel = true
							if r.Strength > bestStrength {
								bestStrength = r.Strength
							}
						}
					}
				}
				if hasRel && scaledMedWage > 0 {
					npcCash := ws.Ledger.Balance(ent.ID, cc.Currency)
					biRNG := kernel.SplitRNG(ws.Seed, "social.npc_bidirectional", ent.ID, ws.Clock.Tick)
					if ws.StoryletCooldowns == nil {
						ws.StoryletCooldowns = make(map[string]kernel.Tick)
					}
					switch {
					case kinRel != "" && bestStrength >= 45 && npcCash < scaledMedWage/2 && actCash >= scaledMedWage*3 &&
						ws.StoryletCooldowns[modern.StoryletNPCKinBailout] <= ws.Clock.Tick && biRNG.Float64() < 0.08:
						askAmt := scaledMedWage
						ws.StoryletCooldowns[modern.StoryletNPCKinBailout] = ws.Clock.Tick + 48
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletNPCKinBailout, ent.ID, ws.Clock.Tick),
							StoryletID: modern.StoryletNPCKinBailout,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   ent.ID,
							Amount:     askAmt,
							Resource:   cc.Currency,
							Title:      kernel.NewTextRef("modern.story.npc_kin_bailout.title", map[string]kernel.ParamValue{"Relative": kernel.EntityParam(ent.ID)}),
							Body:       kernel.NewTextRef("modern.story.npc_kin_bailout.body", map[string]kernel.ParamValue{"Relative": kernel.EntityParam(ent.ID), "Amount": kernel.MoneyValParam(askAmt, cc.Currency)}),
							Choices: []kernel.InterruptChoice{
								{ID: "decline_politely", Label: kernel.NewTextRef("modern.story.npc_kin_bailout.choice_decline", nil)},
								{ID: "offer_partial", Label: kernel.NewTextRef("modern.story.npc_kin_bailout.choice_partial", nil)},
								{ID: "send_bailout", Label: kernel.NewTextRef("modern.story.npc_kin_bailout.choice_full", nil)},
							},
						})
					case pc.AgeYears >= 24 && pc.AgeYears <= 55 && bestStrength >= 55 && actCash >= scaledMedWage*5 &&
						ws.StoryletCooldowns[modern.StoryletNPCVentureInvite] <= ws.Clock.Tick && biRNG.Float64() < 0.05*typMod.VentureInviteMult:
						stakeAmt := scaledMedWage * 2
						ws.StoryletCooldowns[modern.StoryletNPCVentureInvite] = ws.Clock.Tick + 60
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletNPCVentureInvite, ent.ID, ws.Clock.Tick),
							StoryletID: modern.StoryletNPCVentureInvite,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   ent.ID,
							Amount:     stakeAmt,
							Resource:   cc.Currency,
							Title:      kernel.NewTextRef("modern.story.npc_venture_invite.title", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(ent.ID)}),
							Body:       kernel.NewTextRef("modern.story.npc_venture_invite.body", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(ent.ID), "Amount": kernel.MoneyValParam(stakeAmt, cc.Currency)}),
							Choices: []kernel.InterruptChoice{
								{ID: "advise_only", Label: kernel.NewTextRef("modern.story.npc_venture_invite.choice_advise", nil)},
								{ID: "coinvest_full", Label: kernel.NewTextRef("modern.story.npc_venture_invite.choice_invest", nil)},
								{ID: "pass_invite", Label: kernel.NewTextRef("modern.story.npc_venture_invite.choice_pass", nil)},
							},
						})
					case bestStrength >= 5 && bestStrength <= 35 &&
						ws.StoryletCooldowns[modern.StoryletNPCReconciliation] <= ws.Clock.Tick && biRNG.Float64() < 0.07:
						dinnerAmt := scaledMedWage / 10
						ws.StoryletCooldowns[modern.StoryletNPCReconciliation] = ws.Clock.Tick + 48
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletNPCReconciliation, ent.ID, ws.Clock.Tick),
							StoryletID: modern.StoryletNPCReconciliation,
							Tick:       ws.Clock.Tick,
							PhaseOrder: int(kernel.PhasePlayer),
							EventSeq:   ws.NextEventSeq(),
							TargetID:   ent.ID,
							Amount:     dinnerAmt,
							Resource:   cc.Currency,
							Title:      kernel.NewTextRef("modern.story.npc_reconciliation.title", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(ent.ID)}),
							Body:       kernel.NewTextRef("modern.story.npc_reconciliation.body", map[string]kernel.ParamValue{"Contact": kernel.EntityParam(ent.ID)}),
							Choices: []kernel.InterruptChoice{
								{ID: "meet_coffee", Label: kernel.NewTextRef("modern.story.npc_reconciliation.choice_coffee", nil)},
								{ID: "host_dinner", Label: kernel.NewTextRef("modern.story.npc_reconciliation.choice_dinner", nil)},
								{ID: "keep_distance", Label: kernel.NewTextRef("modern.story.npc_reconciliation.choice_distance", nil)},
							},
						})
					}
				}
			}
		}
	}

	// C. Orientation-Aware Autonomous NPC Marriage / Union (ages 22..52, unmarried, strictly under global person cap, v2.4.0 G5).
	modern.EnsurePersonIdentity(ws.Seed, ent.ID, pc)
	famLaw, _ := modern.IdentityFamilyLawFor(cc.ISO3)
	hasExcl, _ := modern.HasActiveExclusiveOrMarried(ws, ent.ID)
	hasPart := false
	for _, pe := range ws.Graph.Outgoing(ent.ID, kernel.RelPartner) {
		if rel := ws.Graph.Get(pe.ID); rel != nil && modern.IsExclusiveOrMarriedStage(modern.RelationStage(rel)) {
			if o := ws.Entities.Get(pe.To); o != nil && o.Alive {
				hasPart = true
				break
			}
		}
	}
	marriageMult, _ := modern.DeriveMarriageDivorceRateMults(cc.CrudeMarriageRate, cc.CrudeDivorceRate)
	// v2.19.0 I5: Demographic NPC marriage curve replacing flat 6% roll.
	marProb := modern.NPCMarriageHazard(pc.AgeYears, 65.0) * marriageMult
	if !pc.Retired && pc.AgeYears >= 22 && pc.AgeYears <= 52 && !hasExcl && !hasPart &&
		!npcHasRomanticEdgeWith(ws, ent.ID, ws.ActiveActorID) &&
		*livingPersons < modern.MaxAutonomousLivingPersons && rng.Float64() < marProb {
		canUnion, spSex, spGender, spOrient, unionKind := modern.NPCOrientationMarriageOutcome(pc.RomanticOrientation, pc.BiologicalSex, pc.GenderIdentity, famLaw, rng)
		if canUnion {
			spIdent := statsdb.GenerateIdentityForSex(rng, cc.ISO3, spSex)
			spAge := pc.AgeYears + rng.IntN(7) - 3
			if spAge < 21 {
				spAge = 21
			}
			if spAge > 55 {
				spAge = 55
			}
			spApt := statsdb.SampleBirthAptitude(rng)
			spEnt := ws.Entities.Add(kernel.Entity{
				Kind: kernel.KindPerson,
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(spIdent.FullNameEN),
					"ru": kernel.StrParam(spIdent.FullNameRU),
				}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
				BaseStats: map[kernel.StatID]float64{
					"core:stat:health":       float64(76 + rng.IntN(18)),
					"core:stat:stress":       float64(18 + rng.IntN(20)),
					statEducation:            float64(45 + rng.IntN(42)),
					"core:stat:credit_score": 650,
				},
			})
			_ = kernel.SetComponent(spEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN:            spIdent.FullNameEN,
				FullNameRU:            spIdent.FullNameRU,
				NationalityEN:         spIdent.NationalityEN,
				NationalityRU:         spIdent.NationalityRU,
				BirthCityID:           pc.ResidenceCityID,
				BirthTick:             ws.Clock.Tick - kernel.Tick(spAge*12),
				AgeYears:              spAge,
				BiologicalSex:         spSex,
				GenderIdentity:        spGender,
				RomanticOrientation:   spOrient,
				ResidenceCityID:       pc.ResidenceCityID,
				ResidenceCountryID:    pc.ResidenceCountryID,
				TaxResidencyCountryID: pc.ResidenceCountryID,
				CitizenshipCountryID:  pc.ResidenceCountryID,
				HousingMode:           modern.HousingRent,
				HousingTier:           modern.TierStudio,
				LifestyleTier:         modern.LifestyleModest,
				BandwidthCap:          modern.PersonalBandwidthCap(spApt.Innate, spApt.CongenitalTraits),
				Innate:                spApt.Innate,
				CongenitalTraits:      spApt.CongenitalTraits,
				RevealedCongenital:    spApt.RevealedCongenital,
				Traits:                []string{"diligent"},
			})
			setEntityLocatedCity(ws, spEnt.ID, pc.ResidenceCityID)
			if cc.HouseholdPoolID != 0 {
				seedCash := scaledMedWage * 3
				if seedCash > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, spEnt.ID, cc.Currency, seedCash, "npc:autonomy_seed", true)
				}
			}
			spRel := kernel.Relation{
				From: ent.ID, To: spEnt.ID, Kind: unionKind, Symmetric: true, Strength: 80, CreatedAt: ws.Clock.Tick,
			}
			if unionKind == kernel.RelPartner {
				modern.SetRelationStage(&spRel, modern.StageCohabiting, ws.Clock.Tick)
			} else {
				modern.SetRelationStage(&spRel, modern.StageMarried, ws.Clock.Tick)
			}
			ws.Graph.Add(spRel)
			if unionKind == kernel.RelSpouse || unionKind == kernel.RelCivilPartner {
				modern.WireInLawEdges(ws, ent.ID, spEnt.ID)
			}
			*livingPersons++

			if isKinOfActiveActor(ws, ent.ID) != "" {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_married", map[string]kernel.ParamValue{
					"Relative": kernel.EntityParam(ent.ID),
					"Spouse":   kernel.EntityParam(spEnt.ID),
				}), nil)
			}
		}
	}

	// D. Orientation-Aware Autonomous NPC Reproduction (married/civil-partner ages 23..42, max 2 children, v2.4.0 G5).
	if spID, hasSp := npcLivingSpouseID(ws, ent.ID); hasSp && ent.ID < spID &&
		pc.AgeYears >= 23 && pc.AgeYears <= 42 && *livingPersons < modern.MaxAutonomousLivingPersons {
		spEnt := ws.Entities.Get(spID)
		if spEnt != nil && spEnt.Alive {
			if spPC, okSP, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson); okSP && spPC.AgeYears <= 48 {
				canRepro, viaAdopt := modern.NPCCanReproduce(pc.BiologicalSex, spPC.BiologicalSex, famLaw)
				existingKids := npcCountLivingChildren(ws, ent.ID)
				if canRepro && existingKids < modern.MaxAutonomousNPCChildren {
					// v2.19.0 I5: Demographic age-fecundability & parity NPC birth curve replacing flat 5.5%/3.5% rolls.
					birthProb := modern.NPCBirthHazard(pc.AgeYears, existingKids, true)
					if viaAdopt {
						birthProb *= 0.45
					}
					if rng.Float64() < birthProb {
						chSex, chGender, chOrient := modern.SampleIdentity(rng)
						femaleChild := chSex == modern.BioSexFemale
						surEN := statsdb.ExtractSurname(pc.FullNameEN)
						surRU := statsdb.ExtractSurname(pc.FullNameRU)
						if spPC.BiologicalSex == modern.BioSexMale && statsdb.ExtractSurname(spPC.FullNameEN) != "" {
							surEN = statsdb.ExtractSurname(spPC.FullNameEN)
							surRU = statsdb.ExtractSurname(spPC.FullNameRU)
						}
						chIdent := statsdb.GenerateRelativeIdentity(rng, cc.ISO3, surEN, surRU, &femaleChild)
						chApt := statsdb.InheritBirthAptitude(rng, pc.Innate, spPC.Innate, pc.CongenitalTraits, spPC.CongenitalTraits)
						babyEnt := ws.Entities.Add(kernel.Entity{
							Kind: kernel.KindPerson,
							NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
								"en": kernel.StrParam(chIdent.FullNameEN),
								"ru": kernel.StrParam(chIdent.FullNameRU),
							}),
							CreatedAt: ws.Clock.Tick,
							Alive:     true,
							BaseStats: map[kernel.StatID]float64{
								"core:stat:health": 94,
								"core:stat:stress": 4,
								statEducation:      8,
							},
						})
						babyPC := modern.PersonComponent{
							FullNameEN:            chIdent.FullNameEN,
							FullNameRU:            chIdent.FullNameRU,
							NationalityEN:         chIdent.NationalityEN,
							NationalityRU:         chIdent.NationalityRU,
							BirthCityID:           pc.ResidenceCityID,
							BirthTick:             ws.Clock.Tick,
							AgeYears:              0,
							BiologicalSex:         chSex,
							GenderIdentity:        chGender,
							RomanticOrientation:   chOrient,
							ResidenceCityID:       pc.ResidenceCityID,
							ResidenceCountryID:    pc.ResidenceCountryID,
							TaxResidencyCountryID: pc.ResidenceCountryID,
							CitizenshipCountryID:  pc.CitizenshipCountryID,
							HousingMode:           modern.HousingParents,
							LifestyleTier:         modern.LifestyleModest,
							BandwidthCap:          modern.PersonalBandwidthCap(chApt.Innate, chApt.CongenitalTraits),
							Innate:                chApt.Innate,
							CongenitalTraits:      chApt.CongenitalTraits,
							RevealedCongenital:    chApt.RevealedCongenital,
							ChildhoodGifts:        modern.SampleChildhoodGifts(modern.LatentAptitudes{}, kernel.SplitRNG(ws.Seed, "npc_child_gifts", babyEnt.ID, ws.Clock.Tick)),
						}
						babyPC.Typology = modern.InheritChildTypology(pc, &spPC, babyPC)
						_ = kernel.SetComponent(babyEnt, ctx.Components, modern.CompPerson, babyPC)
						setEntityLocatedCity(ws, babyEnt.ID, pc.ResidenceCityID)
						modern.WireExtendedKinEdges(ws, ent.ID, spID, babyEnt.ID)
						*livingPersons++

						if relToPlayer := isKinOfActiveActor(ws, babyEnt.ID); relToPlayer != "" {
							ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_child_born", map[string]kernel.ParamValue{
								"Parent": kernel.EntityParam(ent.ID),
								"Child":  kernel.EntityParam(babyEnt.ID),
								"Relation": kernel.RefParam(kernel.NewTextRef("modern.rel."+relToPlayer, map[string]kernel.ParamValue{
									"__target_id": kernel.IntParam(int64(babyEnt.ID)), // #nosec G115 -- EntityID fits in int64
								})),
							}), nil)
						}
					}
				}
			}
		}
	}

	// E. Autonomous NPC Relocation (adult 24..50, skipping active actor's romantic partners, active parents & spouses, and minor dependents).
	isActiveChildMinor := pc.AgeYears < 18 && len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelChild)) > 0
	isActiveParent := isParentOfActiveActor(ws, ent.ID)
	relocSpID, hasRelocSp := npcLivingSpouseID(ws, ent.ID)
	spouseIsActiveParent := hasRelocSp && isParentOfActiveActor(ws, relocSpID)
	if !pc.Retired && pc.AgeYears >= 24 && pc.AgeYears <= 50 && !isActiveChildMinor &&
		!isActiveParent && !spouseIsActiveParent &&
		!npcHasRomanticEdgeWith(ws, ent.ID, ws.ActiveActorID) && rng.Float64() < 0.015*typMod.RelocHazardMult {
		destCityID, destCountryID := pickAutonomousRelocCity(ws, ctx.Components, pc.ResidenceCityID, pc.ResidenceCountryID, typMod.DomesticRelocSplit, rng)
		if destCityID != 0 && destCountryID != 0 {
			moveOne := func(targetID kernel.EntityID, tPC *modern.PersonComponent) {
				tPC.ResidenceCityID = destCityID
				tPC.ResidenceCountryID = destCountryID
				tPC.TaxResidencyCountryID = destCountryID
				setEntityLocatedCity(ws, targetID, destCityID)
				for _, ee := range slices.Clone(ws.Graph.Outgoing(targetID, kernel.RelEmployedBy)) {
					ws.Graph.Remove(ee.ID)
				}
				if tCar, okC, _ := kernel.GetComponent[modern.CareerComponent](ws.Entities.Get(targetID), ctx.Components, modern.CompCareer); okC && tCar.EmployerID != 0 {
					tCar.EmployerID = 0
					tCar.MonthlySalary = 0
					_ = kernel.SetComponent(ws.Entities.Get(targetID), ctx.Components, modern.CompCareer, tCar)
				}
			}
			moveOne(ent.ID, pc)
			if spID, hasSp := npcLivingSpouseID(ws, ent.ID); hasSp && spID != ws.ActiveActorID {
				if spEnt := ws.Entities.Get(spID); spEnt != nil && spEnt.Alive {
					if spPC, okS, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson); okS {
						moveOne(spID, &spPC)
						_ = kernel.SetComponent(spEnt, ctx.Components, modern.CompPerson, spPC)
					}
				}
			}
			for _, ce := range ws.Graph.Outgoing(ent.ID, kernel.RelChild) {
				if ce.To == ws.ActiveActorID {
					continue
				}
				if cEnt := ws.Entities.Get(ce.To); cEnt != nil && cEnt.Alive {
					if cPC, okK, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson); okK && cPC.AgeYears < 18 {
						cPC.ResidenceCityID = destCityID
						cPC.ResidenceCountryID = destCountryID
						cPC.TaxResidencyCountryID = destCountryID
						setEntityLocatedCity(ws, cEnt.ID, destCityID)
						_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompPerson, cPC)
					}
				}
			}
			if rk := isKinOfActiveActor(ws, ent.ID); rk == kernel.RelChild || rk == kernel.RelSibling || rk == kernel.RelGrandchild {
				ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.npc_relocated", map[string]kernel.ParamValue{
					"Relative": kernel.EntityParam(ent.ID),
					"City":     kernel.EntityParam(destCityID),
				}), nil)
			}
		}
	}

	// F. Lightweight NPC-to-NPC Mini-Graph Edges (v2.11.0 N2): close living contacts in the player's circle
	// occasionally form real bilateral friendships, dating, business partnerships, or rivalries deterministically.
	if pc.AgeYears >= 16 && ws.ActiveActorID != 0 && ent.ID != ws.ActiveActorID {
		s.maybeFormNPCMiniGraphEdge(ctx, ws, ent, pc, car, hasCar)
	}

	// G. Purpose-shaped civic/creative NPC chronicles (v2.22.0 L4): close contacts with strong Civic-Creative
	// purpose occasionally surface civic mutual-aid or independent creative milestones.
	if pc.AgeYears >= 20 && ws.Clock.Tick%12 == 6 && pc.Typology[modern.AxisPurpose] >= 45 && isKinOfActiveActor(ws, ent.ID) != "" {
		purpRNG := kernel.SplitRNG(ws.Seed, "npc_purpose_chron", ent.ID, ws.Clock.Tick)
		if purpRNG.Float64() < 0.035*typMod.PurposeCivicBias {
			key := "modern.chron.npc_purpose_civic"
			if pc.Typology[modern.AxisVenture] >= 0 {
				key = "modern.chron.npc_purpose_creative"
			}
			ctx.RecordChronicle("social", kernel.NewTextRef(key, map[string]kernel.ParamValue{
				"Contact": kernel.EntityParam(ent.ID),
			}), nil)
		}
	}

	return nil
}

func (*System) maybeFormNPCMiniGraphEdge(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	car modern.CareerComponent,
	hasCar bool,
) {
	// Only run for direct living contacts of the active actor to keep graph sparse and O(circle).
	if len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, "")) == 0 {
		return
	}
	// Cap NPC-to-NPC non-family edges per contact at 3 to guarantee zero graph explosion.
	existingPeerEdges := 0
	for _, k := range []string{kernel.RelFriend, kernel.RelColleague, kernel.RelPartner, kernel.RelRival} {
		for _, e := range ws.Graph.Outgoing(ent.ID, k) {
			otherID := e.OtherEnd(ent.ID)
			if otherID != ws.ActiveActorID {
				existingPeerEdges++
			}
		}
	}
	if existingPeerEdges >= 3 {
		return
	}
	rng := kernel.SplitRNG(ws.Seed, "npc_minigraph", ent.ID, ws.Clock.Tick)
	if rng.Float64() >= 0.08 {
		return
	}
	// Collect deterministic ID-sorted candidates from active actor's living circle in the same city.
	seen := make(map[kernel.EntityID]bool, 16)
	var candidates []kernel.EntityID
	for _, e := range ws.Graph.Outgoing(ws.ActiveActorID, "") {
		cid := e.OtherEnd(ws.ActiveActorID)
		if cid == 0 || cid == ent.ID || cid == ws.ActiveActorID || seen[cid] {
			continue
		}
		seen[cid] = true
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive || cEnt.Kind != kernel.KindPerson {
			continue
		}
		if len(ws.Graph.FindBetween(ent.ID, cid, "")) > 0 {
			continue
		}
		cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson)
		if !okC || cpc.AgeYears < 16 || cpc.ResidenceCityID != pc.ResidenceCityID {
			continue
		}
		candidates = append(candidates, cid)
	}
	if len(candidates) == 0 {
		return
	}
	slices.Sort(candidates)
	// v2.19.0 I5: Jackson-Rogers (2007) Triadic Closure (45% 2-hop friend-of-friend / shared-alumni preference).
	var triadicCands []kernel.EntityID
	for _, cid := range candidates {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](cEnt, ctx.Components, modern.CompPerson)
		sharedAlumni := okC && pc.AlumniInstitutionID != "" && cpc.AlumniInstitutionID == pc.AlumniInstitutionID
		twoHop := false
		for _, pe := range ws.Graph.Outgoing(ent.ID, kernel.RelFriend) {
			if len(ws.Graph.FindBetween(pe.OtherEnd(ent.ID), cid, kernel.RelFriend)) > 0 {
				twoHop = true
				break
			}
		}
		if sharedAlumni || twoHop {
			triadicCands = append(triadicCands, cid)
		}
	}
	targetID := candidates[rng.IntN(len(candidates))]
	if len(triadicCands) > 0 && rng.Float64() < modern.JacksonRogersTriadicClosureProb {
		targetID = triadicCands[rng.IntN(len(triadicCands))]
	}
	tEnt := ws.Entities.Get(targetID)
	tPC, okT, _ := kernel.GetComponent[modern.PersonComponent](tEnt, ctx.Components, modern.CompPerson)
	if !okT {
		return
	}
	tCar, hasTCar, _ := kernel.GetComponent[modern.CareerComponent](tEnt, ctx.Components, modern.CompCareer)

	relKind := kernel.RelFriend
	tags := []string{"origin:npc_circle"}
	initStrength := 48.0 + float64(rng.IntN(20))
	ageGap := pc.AgeYears - tPC.AgeYears
	if ageGap < 0 {
		ageGap = -ageGap
	}
	_, entHasSpouse := npcLivingSpouseID(ws, ent.ID)
	_, tgtHasSpouse := npcLivingSpouseID(ws, targetID)
	bothActiveFamily := isFamilyOrPartnerOfActiveActor(ws, ent.ID) && isFamilyOrPartnerOfActiveActor(ws, targetID)
	roll := rng.Float64()
	switch {
	case hasCar && hasTCar && car.EmployerID != 0 && car.EmployerID == tCar.EmployerID && roll < 0.45:
		relKind = kernel.RelColleague
		tags = []string{"origin:npc_business_partner"}
	case pc.AgeYears >= 18 && tPC.AgeYears >= 18 && ageGap <= 10 && !entHasSpouse && !tgtHasSpouse &&
		!bothActiveFamily && !modern.HasForbiddenRomanticEdge(ws.Graph, ent.ID, targetID) &&
		pc.RomanticOrientation != modern.OrientAro && tPC.RomanticOrientation != modern.OrientAro && roll < 0.25:
		relKind = kernel.RelPartner
		tags = []string{modern.StageDating, "origin:npc_circle"}
		initStrength = 58.0 + float64(rng.IntN(18))
	case roll >= 0.85:
		relKind = kernel.RelRival
		tags = []string{"origin:npc_rivalry"}
		initStrength = 25.0 + float64(rng.IntN(15))
	}
	ws.Graph.Add(kernel.Relation{
		From:      ent.ID,
		To:        targetID,
		Kind:      relKind,
		Symmetric: true,
		Strength:  initStrength,
		Tags:      tags,
		CreatedAt: ws.Clock.Tick,
	})
}

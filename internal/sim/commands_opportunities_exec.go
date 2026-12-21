package sim

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (h *acceptOpportunityHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acceptOppPlan)
	if !ok {
		return fmt.Errorf("%w: invalid accept_opportunity plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	// Remove consumed opportunity.
	ws.Opportunities = append(ws.Opportunities[:p.Index], ws.Opportunities[p.Index+1:]...)

	pcStat, hasPCStat, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	kindRef := kernel.RefParam(kernel.NewTextRef("modern.opp_kind."+p.Opp.Kind, nil))
	if p.ChoiceID == "pass" {
		if p.Opp.Kind == "expat_posting" && hasPCStat {
			pcStat.ExpatCooldownUntil = ws.Clock.Tick + 24
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
		}
		ctx.RecordChronicle("event", kernel.NewTextRef("modern.chron.opportunity_passed", map[string]kernel.ParamValue{
			"Kind": kindRef,
		}), nil)
		return nil
	}

	isFullDirectBiz := (p.Opp.Kind == "franchise_buyout" || p.Opp.Kind == "cofounder_pitch") && p.ChoiceID == "full"
	if p.EffectivePrice > 0 && !isFullDirectBiz {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cost"); err != nil {
			return err
		}
	}

	switch p.Opp.Kind {
	case "micro_venture":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+2, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 3)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 1)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+4, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				reward := p.EffectivePrice*2 + p.MedianWage/2
				if reward < 100 {
					reward = 100
				}
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, reward, "opp:micro_venture_payout", true)
				addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			}
		}
	case "skill_grant":
		eduGain := 5.0
		if p.ChoiceID == "light" {
			eduGain = 2.5
		}
		if hasPCStat && pcStat.AgeYears < 18 {
			eduGain = 3.0
			if p.ChoiceID == "light" {
				eduGain = 1.5
			}
		}
		addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", eduGain)
	case "uni_scholarship":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 6)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); okPC {
				if pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
					var stipend kernel.Amount
					if p.HHPoolID != 0 && p.MedianWage > 0 {
						if amt, err := kernel.MulDiv(p.MedianWage, 40, 100); err == nil && amt > 0 {
							stipend = amt
							_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:scholarship_stipend", true)
						}
					}
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scholarship_stipend", map[string]kernel.ParamValue{
						"Amount": kernel.MoneyValParam(stipend, p.Opp.Resource),
					}), nil)
				} else {
					pc.ScholarshipVoucherPct = 1.0
					pc.ScholarshipVoucherExpires = ws.Clock.Tick + 24
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.scholarship_awarded", nil), nil)
				}
			}
		}
	case "lab_exchange":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 10)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 8)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-2, 0, 100)
		}
	case "headhunter_pitch":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				if fee := p.MedianWage * 2 / 5; fee > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:headhunter_advisory", true)
				}
			}
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				roleID := p.Opp.CareerDefID
				if roleID == "" {
					roleID = "software_engineer"
				}
				cdef, hasDef := h.eng.Bundle.Careers[roleID]
				for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
					fEnt := ws.Entities.Get(fid)
					if fEnt == nil || !fEnt.Alive {
						continue
					}
					fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
					if hasF && fc.CityID == p.Opp.TargetID && (!hasDef || fc.SectorID == cdef.SectorID) {
						pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
						hireDef := modern.CareerDef{
							ID:            roleID,
							SectorID:      fc.SectorID,
							TrackID:       fc.SectorID,
							Branch:        modern.BranchCore,
							GradeKey:      "middle",
							Rung:          3,
							BandwidthCost: 46,
							RemoteTier:    modern.RemoteRegional,
						}
						wageMult := 1.35
						if hasDef {
							hireDef = cdef
							wageMult = math.Max(cdef.WageMult, 1.25)
						}
						sal, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(wageMult*100)), 100)
						h.eng.hireActorIntoCareer(ctx, actor, &pc, hireDef, fid, p.Opp.TargetID, p.TargetCountryID, p.Opp.Resource, hireDef.RemoteTier, sal)
						if hiredCar, hasHired, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasHired {
							hiredCar.Performance = 62
							_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, hiredCar)
						}
						break
					}
				}
			}
		}
	case "research_fellowship":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
		} else if ws.RNG.Float64() < p.FinalOdds {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 10)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				if stipend, _ := kernel.MulDiv(p.MedianWage, 80, 100); stipend > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:fellowship_stipend", true)
				}
			}
		}
	case "cofounder_pitch":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
		} else {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)
			if ws.RNG.Float64() < p.FinalOdds {
				// Spawn a persistent Co-Founder Partnership business on CapTable!
				cityID := pcStat.ResidenceCityID
				var cofID kernel.EntityID
				if p.Opp.TargetID != 0 {
					if te := ws.Entities.Get(p.Opp.TargetID); te != nil && te.Alive {
						if te.Kind == kernel.KindPerson && te.ID != p.ActorID {
							cofID = te.ID
						} else if te.Kind == kernel.KindCity {
							cityID = te.ID
						}
					}
				}
				if cofID == 0 {
					rows := h.eng.QueryEligibleCofounders("en", 0)
					if len(rows) > 0 {
						cofID = rows[0].PersonID
					}
				}
				if cofID == 0 {
					cofEnt := ws.Entities.Add(kernel.Entity{
						Kind:      kernel.KindPerson,
						DefID:     "modern:person:cofounder",
						NameRef:   kernel.NewTextRef("modern.npc.cofounder_default", nil),
						CreatedAt: ws.Clock.Tick,
						Alive:     true,
					})
					_ = kernel.SetComponent(cofEnt, ctx.Components, modern.CompPerson, modern.PersonComponent{
						FullNameEN: "Alex Mercer", FullNameRU: "Алексей Мерсер", AgeYears: max(pcStat.AgeYears, 24),
						ResidenceCountryID: p.TargetCountryID, ResidenceCityID: cityID,
					})
					ws.Graph.Add(kernel.Relation{
						From: p.ActorID, To: cofEnt.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 72,
						Tags: []string{"cofounder"}, CreatedAt: ws.Clock.Tick,
					})
					cofID = cofEnt.ID
				} else {
					for _, kind := range []string{kernel.RelColleague, kernel.RelFriend, kernel.RelMentor, kernel.RelSpouse} {
						for _, rid := range ws.Graph.FindBetween(p.ActorID, cofID, kind) {
							if r := ws.Graph.Get(rid); r != nil {
								modern.SetRelationTag(r, "cofounder")
							}
						}
					}
				}
				selfManagedCnt := 0
				for _, oe := range ws.Graph.Outgoing(p.ActorID, kernel.RelOwns) {
					if be := ws.Entities.Get(oe.To); be != nil && be.Alive && be.Kind == kernel.KindBusiness {
						if bfc, okB, _ := kernel.GetComponent[modern.FirmComponent](be, ctx.Components, modern.CompFirm); okB && !bfc.HasGM {
							selfManagedCnt++
						}
					}
				}
				biz := ws.Entities.Add(kernel.Entity{
					Kind:  kernel.KindBusiness,
					DefID: "modern:business:tech",
					NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
						"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.tech", nil)),
						"City":   kernel.EntityParam(cityID),
					}),
					CreatedAt: ws.Clock.Tick,
					Alive:     true,
				})
				if p.EffectivePrice > 0 {
					if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, biz.ID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cofounder_seed"); err != nil {
						return err
					}
				}
				coSeed := max(p.EffectivePrice, p.MedianWage)
				poolID := h.eng.CapPoolID
				if poolID == 0 {
					poolID = p.HHPoolID
				}
				if coSeed > 0 && poolID != 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, poolID, biz.ID, p.Opp.Resource, coSeed, "business:cofounder_buyin", true)
				}
				fcCof := modern.FirmComponent{
					CityID:       cityID,
					SectorID:     "tech",
					Currency:     p.Opp.Resource,
					Headcount:    5,
					PlayerOwned:  true,
					HasGM:        selfManagedCnt >= 2,
					SeedCapital:  p.EffectivePrice,
					Productivity: 1.15,
					MarketShare:  0.06,
				}
				modern.NormalizeCapTable(&fcCof, p.ActorID)
				modern.ApplyDilution(&fcCof, p.ActorID, modern.EquityHolder{
					HolderID:          cofID,
					Role:              modern.EquityRoleCofounder,
					EquityBps:         4000,
					InvestedPrincipal: coSeed,
					VestStartTick:     ws.Clock.Tick,
					VestCliffMonths:   modern.CofounderVestCliffMonths,
					VestTotalMonths:   modern.CofounderVestTotalMonths,
					JoinedAt:          ws.Clock.Tick,
					Active:            true,
				})
				_ = kernel.SetComponent(biz, ctx.Components, modern.CompFirm, fcCof)
				ws.Graph.Add(kernel.Relation{From: p.ActorID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
				ws.Graph.Add(kernel.Relation{From: biz.ID, To: cityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
				addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6)
			} else if p.EffectivePrice > 0 && p.HHPoolID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:cost"); err != nil {
					return err
				}
			}
		}
	case "franchise_buyout":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 3)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			pct := int64(70)
			if ws.RNG.Float64() < p.FinalOdds {
				pct = 120
			}
			if retAmt, _ := kernel.MulDiv(p.EffectivePrice, pct, 100); retAmt > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, retAmt, "opp:franchise_yield", true)
			}
		} else {
			biz := ws.Entities.Add(kernel.Entity{
				Kind:  kernel.KindBusiness,
				DefID: "modern:business:consumer",
				NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.consumer", nil)),
					"City":   kernel.EntityParam(p.Opp.TargetID),
				}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			fcFr := modern.FirmComponent{
				CityID:       p.Opp.TargetID,
				SectorID:     "consumer",
				Currency:     p.Opp.Resource,
				Headcount:    6,
				PlayerOwned:  true,
				HasGM:        true,
				SeedCapital:  p.EffectivePrice,
				Productivity: 1.2,
			}
			modern.NormalizeCapTable(&fcFr, p.ActorID)
			_ = kernel.SetComponent(biz, ctx.Components, modern.CompFirm, fcFr)
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
			ws.Graph.Add(kernel.Relation{From: biz.ID, To: p.Opp.TargetID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})
			if p.EffectivePrice > 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, biz.ID, p.Opp.Resource, p.ResCcy, p.EffectivePrice, depth, "opp:franchise_seed"); err != nil {
					return err
				}
			}
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 5)
		}
	case "expat_posting":
		humMult := 1.0
		if hasPCStat && hasEarnedFaculty(pcStat.EarnedDegrees, "humanities_languages") {
			humMult = 1.12
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 5*humMult)
			if fee, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(40*humMult)), 100); fee > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:expat_remote", true)
			}
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 10*humMult)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 5*humMult)
			if stipend, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(120*humMult)), 100); stipend > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:expat_stipend", true)
			}
			if hasPCStat && p.Opp.TargetID != 0 && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				citISO := resolveCountryISO3(ws, ctx.Components, pcStat.CitizenshipCountryID)
				pcStat.ResidenceCountryID = p.TargetCountryID
				pcStat.ResidenceCityID = p.Opp.TargetID
				pcStat.ResidencyMonths = 0
				pcStat.SettledMonthsInCity = 0
				modern.RecordRecentMove(&pcStat, ws.Clock.Tick)
				clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, p.Opp.TargetID)

				vKind := modern.VisaSkilledWork
				var sectorID string
				var mncGroupID string
				var sponsorFirmID kernel.EntityID
				car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
				if hasCar && car.EmployerID != 0 {
					sectorID = car.SectorID
					if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
						if empFC, okF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, ctx.Components, modern.CompFirm); okF && empFC.MNCGroupID != "" {
							vKind = modern.VisaICT
							mncGroupID = empFC.MNCGroupID
						}
					}
					var sisterFallback kernel.EntityID
					for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
						fEnt := ws.Entities.Get(fid)
						if fEnt == nil || !fEnt.Alive {
							continue
						}
						fFC, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
						if !okF || fFC.CityID != p.Opp.TargetID {
							continue
						}
						if mncGroupID != "" && fFC.MNCGroupID == mncGroupID {
							sponsorFirmID = fid
							break
						}
						if fFC.SectorID == car.SectorID && sponsorFirmID == 0 {
							sponsorFirmID = fid
						}
						if sisterFallback == 0 {
							sisterFallback = fid
						}
					}
					if sponsorFirmID == 0 {
						sponsorFirmID = sisterFallback
					}
					if sponsorFirmID != 0 {
						for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
							ws.Graph.Remove(edge.ID)
						}
						ws.Graph.Add(kernel.Relation{From: p.ActorID, To: sponsorFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
						oldFX := ws.Ledger.FXRates[car.Currency]
						newCcy := p.ResCcy
						if newCcy == "" {
							newCcy = p.Opp.Resource
						}
						oldSalBase := car.BaseMonthlySalary
						if oldSalBase <= 0 {
							oldSalBase = car.MonthlySalary
						}
						var oldSalFX kernel.Amount
						if oldFX > 0 {
							oldSalFX = modern.ConvertCurrencyFX(ws, oldSalBase, car.Currency, newCcy)
						}
						roleSal := p.MedianWage
						if cdef, okDef := h.eng.Bundle.Careers[car.CareerDefID]; okDef && cdef.WageMult > 0 {
							roleSal, _ = kernel.MulDiv(p.MedianWage, int64(math.Round(cdef.WageMult*100)), 100)
						}
						newSal, moStipend := modern.ComputeExpatSalary(roleSal, oldSalFX, p.MedianWage)
						if newSal < 100 {
							newSal = 100
						}
						car.CumulativeMNCMonths += car.TenureMonths
						car.TenureMonths = 0
						car.EmployerID = sponsorFirmID
						car.EmployerCityID = p.Opp.TargetID
						car.EmployerCountryID = p.TargetCountryID
						car.Currency = newCcy
						car.MonthlySalary = newSal
						car.BaseMonthlySalary = newSal
						car.ExpatStipendMonthly = moStipend
						car.ExpatStipendMonthsLeft = 24
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
					}
				}

				if !modern.HasCitizenship(pcStat, citISO, tgtISO) {
					hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pcStat, citISO), tgtISO)
					if !hasBloc {
						edu := actor.BaseStats["core:stat:education"]
						_, flatRate, taxDurMo, _ := modern.AutoExpatTaxRegimeForArrival(tgtISO, sectorID, edu, vKind)
						var taxUntil kernel.Tick
						if taxDurMo > 0 {
							taxUntil = ws.Clock.Tick + kernel.Tick(taxDurMo)
						}
						var depIDs []kernel.EntityID
						if p.AccompanyFamily {
							depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
						}
						modern.UpsertVisaRecord(&pcStat, modern.VisaRecord{
							CountryISO3:         tgtISO,
							CountryID:           p.TargetCountryID,
							Kind:                vKind,
							SponsorFirmID:       sponsorFirmID,
							DependentIDs:        depIDs,
							GrantedAtTick:       ws.Clock.Tick,
							ExpiresAtTick:       ws.Clock.Tick + 36,
							RenewableLeft:       1,
							WorkRight:           modern.WorkRightEmployerBound,
							ExpatTaxActiveUntil: taxUntil,
							ExpatFlatTaxRate:    flatRate,
						})
					}
				}
				if p.AccompanyFamily {
					moveAccompanyingFamily(ctx, p.ActorID, &pcStat, tgtISO, p.TargetCountryID, p.Opp.TargetID)
				}
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.expat_posting_relocated", map[string]kernel.ParamValue{
					"City":    kernel.EntityParam(p.Opp.TargetID),
					"Country": kernel.EntityParam(p.TargetCountryID),
				}), nil)
			}
		}
	case "business_trip":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 2)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
				car.Performance = clampFloat(car.Performance+3, 0, 100)
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, car)
			}
			if perDiem, _ := kernel.MulDiv(p.MedianWage, 20, 100); perDiem > 0 && p.HHPoolID != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, perDiem, "opp:business_trip", true)
			}
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.business_trip_completed", map[string]kernel.ParamValue{
				"City": kernel.EntityParam(p.Opp.TargetID),
			}), nil)
		}
	case "cultural_exchange":
		humMult := 1.0
		if hasPCStat && hasEarnedFaculty(pcStat.EarnedDegrees, "humanities_languages") {
			humMult = 1.12
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3*humMult)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3, 0, 100)
			if hasPCStat && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				if lp := modern.CountryLanguageProfileForISO(tgtISO); len(lp.PrimaryLangs) > 0 {
					if pcStat.LanguageFluencies == nil {
						pcStat.LanguageFluencies = make(map[string]float64, 4)
					}
					hostL := lp.PrimaryLangs[0]
					nextL := math.Min(100.0, pcStat.LanguageFluencies[hostL]+4.0)
					pcStat.LanguageFluencies[hostL] = nextL
					modern.RecordB2Achieved(&pcStat, hostL, nextL)
					_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				}
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.cultural_exchange_local", nil), nil)
			}
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 5*humMult)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 6*humMult)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-6, 0, 100)
			if hasPCStat && p.Opp.TargetID != 0 && p.TargetCountryID != 0 && p.TargetCountryID != pcStat.ResidenceCountryID {
				tgtISO := resolveCountryISO3(ws, ctx.Components, p.TargetCountryID)
				durMo := 12
				if pcStat.EnrolledDegree != "" && pcStat.AgeYears <= 29 {
					durMo = 4
				} else if !slices.Contains(pcStat.UsedWorkingHolidays, tgtISO) {
					pcStat.UsedWorkingHolidays = append(pcStat.UsedWorkingHolidays, tgtISO)
				}
				pcStat.ResidenceCountryID = p.TargetCountryID
				pcStat.ResidenceCityID = p.Opp.TargetID
				pcStat.ResidencyMonths = 0
				pcStat.SettledMonthsInCity = 0
				pcStat.WHVMonthsAbroad = 0
				pcStat.WHVCurrentEmployerID = 0
				pcStat.WHVCurrentEmployerMonths = 0
				modern.RecordRecentMove(&pcStat, ws.Clock.Tick)
				clearOtherPrimaryResidences(ws, ctx.Components, p.ActorID, 0, p.Opp.TargetID)
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					if car.RemoteTier == modern.RemoteOnsite || car.RemoteTier == modern.RemoteDomestic {
						pcStat.CareerHistory = modern.RecordCareerHistoryTick(pcStat.CareerHistory, car, ws.Clock.Tick, 0)
						for _, edge := range ws.Graph.Outgoing(p.ActorID, kernel.RelEmployedBy) {
							ws.Graph.Remove(edge.ID)
						}
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, modern.CareerComponent{})
					}
				}
				modern.UpsertVisaRecord(&pcStat, modern.VisaRecord{
					CountryISO3:   tgtISO,
					CountryID:     p.TargetCountryID,
					Kind:          modern.VisaWorkingHoliday,
					GrantedAtTick: ws.Clock.Tick,
					ExpiresAtTick: ws.Clock.Tick + kernel.Tick(durMo),
					WorkRight:     modern.WorkRightSeasonal,
				})
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pcStat)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.cultural_exchange_abroad", map[string]kernel.ParamValue{
					"City":   kernel.EntityParam(p.Opp.TargetID),
					"Months": kernel.IntParam(int64(durMo)),
				}), nil)
			}
		}
	case "community_project":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 8)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)
		}
	case "school_club":
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 2)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		} else {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		}
	case "board_advisory":
		addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 3)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+1, 0, 100)
		if p.HHPoolID != 0 && p.MedianWage > 0 {
			stipend := p.MedianWage / 2
			if p.ChoiceID == "light" {
				stipend = p.MedianWage / 4
			}
			if stipend > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, stipend, "opp:board_advisory", true)
			}
		}
	case "senior_mentorship":
		addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 2.5)
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-3.0, 0, 100)
		actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+1.0, 0, 100)
	case "job_offer":
		if p.ChoiceID == "light" {
			actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]-1, 0, 100)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			if p.HHPoolID != 0 && p.MedianWage > 0 {
				fee := p.MedianWage / 3
				if fee > 0 {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, p.HHPoolID, p.ActorID, p.Opp.Resource, fee, "opp:advisory_fee", true)
				}
			}
		} else {
			roleID := p.Opp.CareerDefID
			cdef, hasDef := h.eng.Bundle.Careers[roleID]
			for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
				fEnt := ws.Entities.Get(fid)
				if fEnt == nil || !fEnt.Alive {
					continue
				}
				fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
				if hasF && fc.CityID == p.Opp.TargetID && (!hasDef || fc.SectorID == cdef.SectorID) {
					pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
					hireDef := modern.CareerDef{
						ID:            "direct_offer",
						SectorID:      fc.SectorID,
						TrackID:       fc.SectorID,
						Branch:        modern.BranchCore,
						GradeKey:      "middle",
						Rung:          1,
						BandwidthCost: 44,
						RemoteTier:    modern.RemoteOnsite,
					}
					wageMult := 1.10
					if hasDef {
						hireDef = cdef
						wageMult = cdef.WageMult
					}
					sal, _ := kernel.MulDiv(p.MedianWage, int64(math.Round(wageMult*100)), 100)
					h.eng.hireActorIntoCareer(ctx, actor, &pc, hireDef, fid, p.Opp.TargetID, p.TargetCountryID, p.Opp.Resource, hireDef.RemoteTier, sal)
					if hiredCar, hasHired, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasHired {
						hiredCar.Performance = 60
						_ = kernel.SetComponent(actor, ctx.Components, modern.CompCareer, hiredCar)
					}
					break
				}
			}
		}
	case "discount_property":
		oppPropIdx := 1.0
		oppCPI := 1.0
		if cEnt := ws.Entities.Get(p.Opp.TargetID); cEnt != nil {
			if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); okC && ci.PropertyIndex > 0 {
				oppPropIdx = ci.PropertyIndex
			}
		}
		if ctEnt := ws.Entities.Get(p.TargetCountryID); ctEnt != nil {
			if tCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, ctx.Components, modern.CompCountry); okCC && tCC.CPIIndex > 0 {
				oppCPI = tCC.CPIIndex
			}
		}
		if p.ChoiceID == "light" {
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:reputation", 4)
			addSoftCapStatDelta(actor, pcStat, hasPCStat, "core:stat:education", 2)
			propEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:residential",
				NameRef:   kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(p.Opp.TargetID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			val := p.EffectivePrice * 2
			if val < 10_000 {
				val = 10_000
			}
			_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                p.Opp.TargetID,
				Currency:              p.Opp.Resource,
				PurchasePrice:         val,
				CurrentValue:          val,
				IsPrimary:             false,
				ManagedByAgency:       true,
				BaselinePropertyIndex: oppPropIdx,
				BaselineCPIIndex:      oppCPI,
				AcquiredTick:          ws.Clock.Tick,
			})
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		} else {
			propEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindProperty,
				DefID:     "modern:property:residential",
				NameRef:   kernel.NewTextRef("modern.property.name", map[string]kernel.ParamValue{"City": kernel.EntityParam(p.Opp.TargetID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			val := p.EffectivePrice * 5
			if val < 10_000 {
				val = 10_000
			}
			alreadyPrimary := hasPCStat && h.eng.actorOwnsPrimaryHome(p.ActorID, pcStat.ResidenceCityID)
			isPrim := hasPCStat && p.Opp.TargetID == pcStat.ResidenceCityID && !alreadyPrimary
			_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, modern.PropertyComponent{
				CityID:                p.Opp.TargetID,
				Currency:              p.Opp.Resource,
				PurchasePrice:         val,
				CurrentValue:          val,
				IsPrimary:             isPrim,
				ManagedByAgency:       !isPrim,
				BaselinePropertyIndex: oppPropIdx,
				BaselineCPIIndex:      oppCPI,
				AcquiredTick:          ws.Clock.Tick,
			})
			ws.Graph.Add(kernel.Relation{From: p.ActorID, To: propEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
	}
	ctx.RecordChronicle("event", kernel.NewTextRef("modern.chron.opportunity", map[string]kernel.ParamValue{
		"Kind": kindRef,
	}), nil)
	return nil
}

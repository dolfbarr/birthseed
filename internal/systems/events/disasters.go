package events

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

var disasterChannels = []string{
	modern.HazardSeismic,
	modern.HazardCyclone,
	modern.HazardFlood,
	modern.HazardDroughtHeat,
	modern.HazardWildfire,
}

func (s *System) tickSchemaV3Disasters(ctx *kernel.TickContext) {
	if ctx == nil || ctx.State == nil || ctx.State.ActiveActorID == 0 {
		return
	}
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return
	}

	propsByCity := make(map[kernel.EntityID][]*kernel.Entity)
	firmsByCity := make(map[kernel.EntityID][]*kernel.Entity)
	citySet := make(map[kernel.EntityID]bool)
	if pc.ResidenceCityID != 0 {
		citySet[pc.ResidenceCityID] = true
	}

	hasSolar := false
	hasHVAC := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindProperty:
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); okP && prop.CityID != 0 {
				citySet[prop.CityID] = true
				propsByCity[prop.CityID] = append(propsByCity[prop.CityID], target)
			}
		case kernel.KindBusiness, kernel.KindFirm:
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); okF && fc.CityID != 0 {
				citySet[fc.CityID] = true
				firmsByCity[fc.CityID] = append(firmsByCity[fc.CityID], target)
			}
		case kernel.KindItem:
			if ic, hasIC, _ := kernel.GetComponent[modern.ItemComponent](target, ctx.Components, modern.CompItem); hasIC && ic.IsActivePaid() {
				switch ic.DefID {
				case "solar_backup":
					hasSolar = true
				case "smart_hvac_kit":
					hasHVAC = true
				}
			}
		default:
		}
	}

	if len(citySet) == 0 {
		return
	}
	cityIDs := make([]kernel.EntityID, 0, len(citySet))
	for cid := range citySet {
		cityIDs = append(cityIDs, cid)
		if len(propsByCity[cid]) > 1 {
			slices.SortFunc(propsByCity[cid], func(a, b *kernel.Entity) int {
				if a.ID < b.ID {
					return -1
				}
				if a.ID > b.ID {
					return 1
				}
				return 0
			})
		}
		if len(firmsByCity[cid]) > 1 {
			slices.SortFunc(firmsByCity[cid], func(a, b *kernel.Entity) int {
				if a.ID < b.ID {
					return -1
				}
				if a.ID > b.ID {
					return 1
				}
				return 0
			})
		}
	}
	slices.Sort(cityIDs)

	var resCC modern.CountryComponent
	hasResCC := false
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okCC {
			resCC = cc
			hasResCC = true
		}
	}

	month := ws.Clock.SubUnit(ws.Clock.Tick)
	pcDirty := false
	disasterInterruptEnqueued := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletDisasterStrike || intr.StoryletID == modern.StoryletDisasterTsunamiEvac {
			disasterInterruptEnqueued = true
			break
		}
	}

	for _, cityID := range cityIDs {
		cityEnt := ws.Entities.Get(cityID)
		if cityEnt == nil || !cityEnt.Alive || cityEnt.Kind != kernel.KindCity {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !okCi {
			continue
		}
		ciDirty := false
		if ci.ActiveDisasterKind != "" && ws.Clock.Tick >= ci.ActiveDisasterUntilTick {
			ci.ActiveDisasterKind = ""
			ci.ActiveDisasterUntilTick = 0
			ciDirty = true
		}

		for _, ch := range disasterChannels {
			pYr := cityHazardAnnualProb(ci, ch)
			if pYr <= 0 {
				continue
			}
			cdKey := fmt.Sprintf("hazard:%d:%s", cityID, ch)
			if ws.StoryletCooldowns[cdKey] > ws.Clock.Tick {
				continue
			}
			rng := kernel.SplitRNG(ws.Seed, "hazard_v0210_"+ch, cityID, ws.Clock.Tick)
			pTick := modern.SeasonalDisasterTickProb(pYr, ch, month, ci.Latitude)
			if rng.Float64() >= pTick {
				continue
			}

			ws.StoryletCooldowns[cdKey] = ws.Clock.Tick + modern.HazardCooldownTicks(ch)
			sev := modern.RollHazardSeverity(rng.Float64())
			tsunami := ch == modern.HazardSeismic && ci.CoastalTsunamiRisk &&
				(sev == modern.HazardSeverityMajor || sev == modern.HazardSeverityCatastrophic)

			dur := kernel.Tick(2)
			propDipBase := 0.02
			bizDipBase := 0.04
			if ch == modern.HazardDroughtHeat {
				propDipBase = 0.0
			}
			switch sev {
			case modern.HazardSeverityMajor:
				dur = 4
				propDipBase = 0.05
				bizDipBase = 0.10
				if ch == modern.HazardDroughtHeat {
					propDipBase = 0.01
				}
			case modern.HazardSeverityCatastrophic:
				dur = 6
				propDipBase = 0.10
				bizDipBase = 0.18
				if ch == modern.HazardDroughtHeat {
					propDipBase = 0.02
				}
			}

			ci.ActiveDisasterKind = ch
			ci.ActiveDisasterUntilTick = ws.Clock.Tick + dur
			resilience := ci.BuildingCodeResilience
			if resilience < 0 {
				resilience = 0
			} else if resilience > 0.95 {
				resilience = 0.95
			}
			propDip := propDipBase * (1.0 - 0.50*resilience)
			if tsunami {
				propDip *= 1.35
			}
			if ci.PropertyIndex > 0 && propDip > 0 {
				ci.PropertyIndex = math.Max(0.45, ci.PropertyIndex*(1.0-propDip))
			}
			if (ch == modern.HazardCyclone || ch == modern.HazardFlood) && ci.RentIndex > 0 && sev != modern.HazardSeverityModerate {
				ci.RentIndex += 0.04
			}
			ciDirty = true

			ownsInCity := false
			ownerInsLapsed := false
			var totalDmgResCcy kernel.Amount
			for _, propEnt := range propsByCity[cityID] {
				prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](propEnt, ctx.Components, modern.CompProperty)
				if !okP {
					continue
				}
				ownsInCity = true
				if prop.InsuranceLapsed {
					ownerInsLapsed = true
				}
				// v2.19.0 I5: Continuous Pareto disaster intensity coupled to PropertyComponent.Condition.
				if prop.Condition <= 0 {
					prop.Condition = 100
				}
				paretoIntensity := modern.SampleParetoDisasterIntensity(2.4, rng)
				drop := modern.ParetoDisasterConditionDrop(paretoIntensity, prop.Condition, ci.BuildingCodeResilience)
				ratio := modern.DisasterRepairCostRatio(ch, sev, ci.BuildingCodeResilience)
				if tsunami {
					drop *= 1.35
					ratio *= 1.35
				}
				if drop > 0 {
					prop.Condition = math.Max(20.0, prop.Condition-drop)
				}
				if ch == modern.HazardFlood && sev != modern.HazardSeverityModerate && !prop.IsPrimary {
					prop.VacantMonths += 2
				}
				_ = kernel.SetComponent(propEnt, ctx.Components, modern.CompProperty, prop)

				if hasResCC && prop.CurrentValue > 0 && ratio > 0 {
					dmgProp, errM := kernel.MulDiv(prop.CurrentValue, int64(math.Round(ratio*10000)), 10000)
					if errM == nil && dmgProp > 0 {
						totalDmgResCcy += modern.ConvertCurrencyFX(ws, dmgProp, prop.Currency, resCC.Currency)
					}
				}
			}

			for _, firmEnt := range firmsByCity[cityID] {
				fc, okF, _ := kernel.GetComponent[modern.FirmComponent](firmEnt, ctx.Components, modern.CompFirm)
				if !okF {
					continue
				}
				dip := bizDipBase
				if fc.SectorID == "tech" && ch != modern.HazardDroughtHeat {
					dip *= 0.40
				}
				if fc.Productivity <= 0 {
					fc.Productivity = 1.0
				}
				fc.Productivity = math.Max(0.35, fc.Productivity-dip)
				_ = kernel.SetComponent(firmEnt, ctx.Components, modern.CompFirm, fc)
			}

			if cityID == pc.ResidenceCityID && pc.AgeYears >= 16 && pc.LegalStatus != modern.LegalStatusIncarcerated && actor.Alive {
				preHealth := actor.BaseStats[statHealth]
				loss, fatal := modern.ComputeDisasterHealthLoss(ch, sev, ci.BuildingCodeResilience, preHealth, pc.AgeYears, pc.LifestyleTier, hasSolar, hasHVAC)
				if tsunami && !fatal {
					loss *= 1.20
					if preHealth > 30.0 && loss > preHealth-8.0 {
						loss = preHealth - 8.0
						if loss < 0 {
							loss = 0
						}
					}
				}
				if fatal {
					actor.BaseStats[statHealth] = 0
					actor.Alive = false
					pc.DeathCauseKey = modern.DeathCauseNaturalDisaster
					pc.DeathTick = ws.Clock.Tick
					pcDirty = true
					ws.Modifiers.RemoveByID(fmt.Sprintf("acute_eff:%d", actor.ID))
					ws.Modifiers.RemoveByID(fmt.Sprintf("injury_eff:%d", actor.ID))
					ws.Modifiers.RemoveByID(fmt.Sprintf("habit_eff:%d", actor.ID))
					cause := kernel.NewTextRef("modern.death_cause."+pc.DeathCauseKey, nil)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
						"Age": kernel.IntParam(int64(pc.AgeYears)),
					}), &cause)
					ctx.Bus.Emit(kernel.Event{
						Type:     modern.EventPersonDied,
						Tick:     ws.Clock.Tick,
						Seq:      ws.NextEventSeq(),
						SourceID: actor.ID,
						Payload: modern.PersonDiedPayload{
							PersonID:      actor.ID,
							AgeYears:      pc.AgeYears,
							DeathCauseKey: pc.DeathCauseKey,
						},
					})
				} else {
					actor.BaseStats[statHealth] = kernel.Clamp(preHealth-loss, 0, 100)
				}

				if actor.Alive && hasResCC {
					dmgForInsurance := totalDmgResCcy
					if !ownsInCity {
						redenom := ws.RedenomFactor[resCC.Currency]
						if redenom <= 0 {
							redenom = 1.0
						}
						scaledWage := modern.ScaledNominalAmount(ci.MedianFormalWage, resCC.CPIIndex, redenom)
						var multBps int64 = 2500
						switch sev {
						case modern.HazardSeverityMajor:
							multBps = 6500
						case modern.HazardSeverityCatastrophic:
							multBps = 12500
						}
						renterLoss, _ := kernel.MulDiv(scaledWage, multBps, 10000)
						dmgForInsurance = renterLoss
					}
					hasSub := actor.Tags != nil && actor.Tags["property_insured"]
					payout := modern.ComputeDisasterInsurancePayout(dmgForInsurance, hasSub, ownerInsLapsed, ownsInCity)
					if payout > 0 && resCC.HouseholdPoolID != 0 && resCC.Currency != "" && ws.Ledger != nil {
						if trErr := ws.Ledger.Transfer(ws.Clock.Tick, resCC.HouseholdPoolID, actor.ID, resCC.Currency, payout, "disaster:insurance_payout", true); trErr == nil {
							ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.disaster_insurance_payout", map[string]kernel.ParamValue{
								"City":   kernel.EntityParam(cityID),
								"Amount": kernel.MoneyValParam(payout, resCC.Currency),
							}), nil)
						}
					}

					if sev == modern.HazardSeverityMajor || sev == modern.HazardSeverityCatastrophic {
						pc.ClimateTPSUntilTick = ws.Clock.Tick + modern.ClimateTPSWindowTicks
						pc.ClimateTPSOriginISO3 = resCC.ISO3
						pcDirty = true
						ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.climate_tps_granted", map[string]kernel.ParamValue{
							"Country": kernel.EntityParam(pc.ResidenceCountryID),
							"Months":  kernel.IntParam(int64(modern.ClimateTPSWindowTicks)),
						}), nil)
					}
				}

				switch {
				case tsunami:
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.disaster_tsunami", map[string]kernel.ParamValue{
						"City": kernel.EntityParam(cityID),
					}), nil)
				case sev == modern.HazardSeverityMajor || sev == modern.HazardSeverityCatastrophic:
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.disaster_major", map[string]kernel.ParamValue{
						"City":     kernel.EntityParam(cityID),
						"Kind":     kernel.RefParam(kernel.NewTextRef("modern.hazard."+ch, nil)),
						"Severity": kernel.RefParam(kernel.NewTextRef("modern.hazard_sev."+sev, nil)),
					}), nil)
				default:
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.disaster_moderate", map[string]kernel.ParamValue{
						"City": kernel.EntityParam(cityID),
						"Kind": kernel.RefParam(kernel.NewTextRef("modern.hazard."+ch, nil)),
					}), nil)
				}

				if actor.Alive && !s.leaveOutFrightening && !disasterInterruptEnqueued && (sev == modern.HazardSeverityMajor || sev == modern.HazardSeverityCatastrophic) {
					storyID := modern.StoryletDisasterStrike
					titleKey := "modern.story.disaster_strike.title"
					bodyRef := kernel.NewTextRef("modern.story.disaster_strike.body", map[string]kernel.ParamValue{
						"City":     kernel.EntityParam(cityID),
						"Kind":     kernel.RefParam(kernel.NewTextRef("modern.hazard."+ch, nil)),
						"Severity": kernel.RefParam(kernel.NewTextRef("modern.hazard_sev."+sev, nil)),
					})
					cEvac := "modern.story.disaster.choice_evacuate"
					cShelter := "modern.story.disaster.choice_shelter"
					cAid := "modern.story.disaster.choice_aid"
					if tsunami {
						storyID = modern.StoryletDisasterTsunamiEvac
						titleKey = "modern.story.disaster_tsunami_evac.title"
						bodyRef = kernel.NewTextRef("modern.story.disaster_tsunami_evac.body", map[string]kernel.ParamValue{
							"City": kernel.EntityParam(cityID),
						})
						cEvac = "modern.story.disaster.choice_evacuate_highground"
						cShelter = "modern.story.disaster.choice_foot_evac"
						cAid = "modern.story.disaster.choice_aid_neighbors"
					}
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d", storyID, ws.Clock.Tick),
						StoryletID: storyID,
						Tick:       ws.Clock.Tick,
						PhaseOrder: int(kernel.PhaseEvents),
						EventSeq:   ws.NextEventSeq(),
						Title:      kernel.NewTextRef(titleKey, nil),
						Body:       bodyRef,
						Choices: []kernel.InterruptChoice{
							{ID: "shelter_rebuild", Label: kernel.NewTextRef(cShelter, nil)},
							{ID: "evacuate", Label: kernel.NewTextRef(cEvac, nil)},
							{ID: "mutual_aid", Label: kernel.NewTextRef(cAid, nil)},
						},
					})
					disasterInterruptEnqueued = true
				}
			}
		}

		if ciDirty {
			_ = kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, ci)
		}
	}

	if pcDirty {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
	}

	// Periodic World News disaster headline for a remote high-risk city (outside player's residence country).
	if ws.Clock.Tick > 0 && ws.Clock.Tick%6 == 0 {
		emitWorldDisasterHeadline(ctx, pc.ResidenceCountryID)
	}
}

func emitWorldDisasterHeadline(ctx *kernel.TickContext, resCountryID kernel.EntityID) {
	ws := ctx.State
	if ws == nil || ws.Clock.Tick == 0 {
		return
	}
	wRng := kernel.SplitRNG(ws.Seed, "hazard_world_headline", 0, ws.Clock.Tick)
	if wRng.Float64() >= 0.22 {
		return
	}
	rawCities := ws.Entities.ByKind(kernel.KindCity)
	slices.Sort(rawCities)
	type candidate struct {
		cityID    kernel.EntityID
		countryID kernel.EntityID
		channel   string
	}
	var cands []candidate
	for _, cid := range rawCities {
		ent := ws.Entities.Get(cid)
		if ent == nil || !ent.Alive {
			continue
		}
		ci, okCi, _ := kernel.GetComponent[modern.CityComponent](ent, ctx.Components, modern.CompCity)
		if !okCi || ci.CountryID == resCountryID || ci.CountryID == 0 {
			continue
		}
		bestCh := ""
		bestP := 0.0
		for _, ch := range disasterChannels {
			p := cityHazardAnnualProb(ci, ch)
			if p > bestP {
				bestP = p
				bestCh = ch
			}
		}
		if bestP >= 0.08 && bestCh != "" {
			cands = append(cands, candidate{cityID: cid, countryID: ci.CountryID, channel: bestCh})
		}
	}
	if len(cands) == 0 {
		return
	}
	pick := cands[wRng.IntN(len(cands))]
	ctx.RecordWorldChronicle("world", kernel.NewTextRef("modern.chron.world_disaster", map[string]kernel.ParamValue{
		"Country": kernel.EntityParam(pick.countryID),
		"City":    kernel.EntityParam(pick.cityID),
		"Kind":    kernel.RefParam(kernel.NewTextRef("modern.hazard."+pick.channel, nil)),
	}), nil)
}

func cityHazardAnnualProb(ci modern.CityComponent, ch string) float64 {
	switch ch {
	case modern.HazardSeismic:
		return ci.SeismicAnnualProb
	case modern.HazardCyclone:
		return ci.CycloneAnnualProb
	case modern.HazardFlood:
		return ci.FloodAnnualProb
	case modern.HazardDroughtHeat:
		return ci.DroughtHeatAnnualProb
	case modern.HazardWildfire:
		return ci.WildfireAnnualProb
	default:
		return 0
	}
}

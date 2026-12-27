package household

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// WithRituals injects pack-loaded RitualDef definitions into household.System without violating the package DAG.
func (s *System) WithRituals(rituals []modern.RitualDef) *System {
	s.rituals = slices.Clone(rituals)
	slices.SortFunc(s.rituals, func(a, b modern.RitualDef) int {
		return cmp.Compare(a.ID, b.ID)
	})
	s.ritualsByID = make(map[string]modern.RitualDef, len(s.rituals))
	for _, r := range s.rituals {
		s.ritualsByID[r.ID] = r
	}
	return s
}

// HandleMoodletTriggered consumes EventMoodletTriggered events emitted by non-household systems.
func HandleMoodletTriggered(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.MoodletTriggeredPayload)
	if !ok || p.PersonID == 0 || p.Kind == "" {
		return nil
	}
	ent := ctx.State.Entities.Get(p.PersonID)
	if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if err != nil || !has {
		return err
	}
	dur := p.DurationMonths
	if dur < 1 {
		dur = 2
	}
	if dur > 6 {
		dur = 6
	}
	pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
		Kind:        p.Kind,
		Valence:     p.Valence,
		StressNudge: p.StressNudge,
		HealthNudge: p.HealthNudge,
		CreatedTick: ctx.State.Clock.Tick,
		ExpiresTick: ctx.State.Clock.Tick + kernel.Tick(dur),
	}, ctx.State.Clock.Tick)
	return kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
}

func (s *System) v2230ExtraBandwidth(pc *modern.PersonComponent, employedOnsite bool) int {
	if pc == nil {
		return 0
	}
	bw := modern.ComputeRitualsBandwidth(pc.Rituals, s.ritualsByID)
	for _, pp := range pc.PassionProjects {
		if !pp.Completed && pp.BandwidthCost > 0 {
			bw += pp.BandwidthCost
		}
	}
	if pc.Homestead != nil {
		if hspec, ok := modern.LookupHomesteadSpec(pc.Homestead.Kind); ok {
			bw += hspec.BandwidthCost
		}
	}
	if employedOnsite {
		if dspec, ok := modern.LookupAlternativeDwellingSpec(pc.HousingMode); ok {
			bw += dspec.CommuteFrictionBW
		}
	}
	return bw
}

func ownsEntityEdge(ws *kernel.WorldState, ownerID, targetID kernel.EntityID) bool {
	for _, edge := range ws.Graph.Outgoing(ownerID, kernel.RelOwns) {
		if edge.OtherEnd(ownerID) == targetID {
			return true
		}
	}
	return false
}

func (s *System) v2230StressBufferExtras(
	ws *kernel.WorldState,
	ctx *kernel.TickContext,
	pid kernel.EntityID,
	pc *modern.PersonComponent,
) (housingExtraAtten, ritualAtten, moodletStress float64) {
	if pc == nil {
		return 0, 0, 0
	}
	// Primary owned property sanctuary rooms & decor (strictly clamped <= 0.06 inside PassiveStressBuffer).
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		pEnt := ws.Entities.Get(propID)
		if pEnt == nil || !pEnt.Alive || !ownsEntityEdge(ws, pid, propID) {
			continue
		}
		if prop, okP, _ := kernel.BorrowComponent[modern.PropertyComponent](pEnt, ctx.Components, modern.CompProperty); okP && prop.IsPrimary {
			housingExtraAtten = modern.PropertySanctuaryStressAtten(prop.Rooms, prop.DecorStyle)
			break
		}
	}
	if dspec, ok := modern.LookupAlternativeDwellingSpec(pc.HousingMode); ok {
		housingExtraAtten = math.Min(0.06, housingExtraAtten+dspec.StressAtten)
	}
	// Active personal rituals (capped <= 0.06 total attenuation routed through PassiveStressBuffer).
	for _, rid := range pc.Rituals {
		if def, ok := s.ritualsByID[rid]; ok {
			ritualAtten += def.StressAtten
		}
	}
	if ritualAtten > 0.06 {
		ritualAtten = 0.06
	}
	// Pruned active moodlets stress nudge (positive relief strictly clamped >= MaxMoodletStressRelief).
	_, moodletStress, _ = modern.PruneAndSumMoodlets(pc.Moodlets, ws.Clock.Tick)
	// Tier 1: Active unconfronted Fear realization stress penalty.
	if len(pc.Whims) > 0 {
		var fearIn modern.FearRealizationInput
		if car, okC, _ := kernel.BorrowComponent[modern.CareerComponent](ws.Entities.Get(pid), ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 {
			fearIn.Employed = true
			fearIn.CareerTenureMonths = car.TenureMonths
		}
		fearIn.UnemployedMonths = pc.UnemployedMonths
		if hc, okHC, _ := kernel.BorrowComponent[modern.HealthComponent](ws.Entities.Get(pid), ctx.Components, modern.CompHealth); okHC {
			fearIn.SocialIsolationMonths = hc.SocialIsolationMonths
		}
		hasContacts, _ := firstLivingContact(ws, pid)
		fearIn.HasLivingContacts = hasContacts
		if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ws.Entities.Get(pid), ctx.Components, modern.CompHobbies); okH {
			for _, hr := range hob.Hobbies {
				if hr.Active {
					fearIn.HasActiveCraftOrHobby = true
					break
				}
			}
		}
		if !fearIn.HasActiveCraftOrHobby && len(pc.PassionProjects) > 0 {
			fearIn.HasActiveCraftOrHobby = true
		}
		if pc.CitizenshipCountryID != 0 && pc.ResidenceCountryID != 0 && pc.CitizenshipCountryID != pc.ResidenceCountryID {
			fearIn.AbroadMonths = pc.ResidencyMonths
		}
		fearIn.HasHeritageRitual = len(pc.Rituals) > 0
		fearIn.UpkeepShortfall = pc.UpkeepShortfallStreak > 0
		fearIn.LiquidRunwayMonths = 6.0
		if pc.UpkeepShortfallStreak > 0 {
			fearIn.LiquidRunwayMonths = 0.5
		}
		if fearPen := modern.EvaluateFearRealizationStress(pc.Whims, ws.Clock.Tick, fearIn); fearPen > 0 {
			moodletStress += fearPen
		}
	}
	return housingExtraAtten, ritualAtten, moodletStress
}

// tickV2230AgencyRhythmSanctuary advances v2.23.0 O1/O2/O3 systems deterministically on the active protagonist.
func (s *System) tickV2230AgencyRhythmSanctuary(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) error {
	ws := ctx.State
	if ent.ID != ws.ActiveActorID {
		return nil
	}
	tick := ws.Clock.Tick
	month0 := int(tick % 12)

	// 1. Prune expired moodlets & apply bounded health nudge.
	var moodHealth float64
	pc.Moodlets, _, moodHealth = modern.PruneAndSumMoodlets(pc.Moodlets, tick)
	if moodHealth != 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+moodHealth, 0, 100)
	}

	// 2. 40-Block Life Rhythm gentle health nudge when RoutineAlloc != nil (nil = 100% legacy FocusMode).
	if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) && pc.LegalStatus != modern.LegalStatusIncarcerated {
		hd := modern.RoutineAllocHealthDelta(pc.RoutineAlloc)
		if hd != 0 {
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+hd, 0, 100)
		}
	}

	// 3. Seasonal Weather Atmosphere (hemisphere/latitude heating/AC spikes + emotional weather chips).
	seasonKey := "spring"
	if hasGeo {
		lat := city.Latitude
		if lat == 0 {
			lat = 40.0
		}
		atm := modern.ComputeSeasonalWeatherAtmosphere(lat, month0, city.ActiveDisasterKind, ws.Seed, pc.ResidenceCityID, tick)
		seasonKey = atm.SeasonKey
		if atm.MoodletKind != "" && pc.AgeYears >= 12 {
			pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
				Kind:        atm.MoodletKind,
				Valence:     atm.MoodletValence,
				StressNudge: atm.MoodletStress,
				CreatedTick: tick,
				ExpiresTick: tick + kernel.Tick(max(1, atm.MoodletDuration)),
			}, tick)
		}
		// Modest SFC seasonal heating/AC utility bill (waived for solar off-grid cabin; adult non-emergency only).
		if atm.UtilitySpikeBps > 0 && pc.AgeYears >= 18 && pc.HousingMode != modern.HousingEmergency &&
			pc.HousingMode != modern.HousingParents && cc.HouseholdPoolID != 0 {
			spikeBps := atm.UtilitySpikeBps
			if pc.HousingMode == modern.HousingOffGridCabin && pc.DwellingMeta != nil && pc.DwellingMeta.SolarOffGrid {
				spikeBps = 0
			}
			if spikeBps > 0 {
				scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				baseLiving := modern.ComputeBaseLivingCostForCountry(scaledWage, city.CostOfLivingMult, cc.GDPPerCapitaUSD, pc.LifestyleTier)
				// Utility slice ~12% of base living, scaled by seasonal spikeBps (0..18% -> ~0..2.2% of base living).
				if utilSlice, errU := kernel.MulDiv(baseLiving, 1200, 10_000); errU == nil && utilSlice > 0 {
					if extraUtil, errE := kernel.MulDiv(utilSlice, spikeBps, 10_000); errE == nil && extraUtil > 0 {
						if ws.Ledger.Balance(ent.ID, cc.Currency) >= extraUtil {
							_ = ws.Ledger.Transfer(tick, ent.ID, cc.HouseholdPoolID, cc.Currency, extraUtil, "housing:seasonal_utility", false)
						}
					}
				}
			}
		}
	}

	// 4. Rolling Whims & Active Fear (O1) + automatic fulfillment checks (strictly zero cash minting).
	if pc.AgeYears >= 12 {
		hasContacts, primaryContactID := firstLivingContact(ws, ent.ID)
		// Check automatic fulfillment of active whims before refreshing.
		for i := range pc.Whims {
			w := &pc.Whims[i]
			if w.Fulfilled || w.Confronted || w.Kind != modern.WhimKindWish {
				continue
			}
			if s.isWhimFulfilled(ws, ctx, ent, pc, *w) {
				w.Fulfilled = true
				pc.TotalWhimsFulfilled++
				mKind := modern.MoodletWhimFulfilled
				if tpl, ok := modern.LookupWhimTemplate(w.TemplateID); ok && tpl.MoodletOnDone != "" {
					mKind = tpl.MoodletOnDone
				}
				pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
					Kind:        mKind,
					Valence:     1,
					StressNudge: -1.5,
					CreatedTick: tick,
					ExpiresTick: tick + 3,
				}, tick)
				modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
					ID:       fmt.Sprintf("whim_%s_%d", w.TemplateID, tick),
					Kind:     "whim_fulfilled",
					Tick:     tick,
					AgeYears: pc.AgeYears,
					CityID:   pc.ResidenceCityID,
					Tag:      w.TemplateID,
					Weight:   1,
				})
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_whim_fulfilled", map[string]kernel.ParamValue{
					"Whim": kernel.RefParam(kernel.NewTextRef("modern.v2230.whim."+w.TemplateID, nil)),
				}), nil)
			}
		}
		employed := false
		if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
			employed = true
		}
		typ := modern.ComputeLiveTypology(ws, ctx.Components, ent.ID)
		pc.Whims = modern.RollWhimsAndFear(pc.Whims, pc.AgeYears, employed, hasContacts, primaryContactID, typ, ws.Seed, pc.ResidenceCityID, tick)
		// AUD-12: Stamp baseline progress on newly spawned whims so metric-based whims require fresh progress since spawn.
		var curBooks int64
		if pc.LifetimeMetrics != nil {
			curBooks = int64(pc.LifetimeMetrics.BooksRead)
		}
		for i := range pc.Whims {
			if pc.Whims[i].CreatedTick == tick && pc.Whims[i].BaselineValue == 0 {
				switch pc.Whims[i].TemplateID {
				case "read_classic_novel":
					pc.Whims[i].BaselineValue = curBooks
				case "explore_neighbor_town":
					pc.Whims[i].BaselineValue = int64(pc.TripsTaken)
				}
			}
		}
	}

	// 5. Self-Authored Custom Goals evaluation (O1, zero cash minting).
	if len(pc.CustomGoals) > 0 {
		for i := range pc.CustomGoals {
			g := &pc.CustomGoals[i]
			if g.Completed {
				continue
			}
			if g.DeadlineTick > 0 && tick > g.DeadlineTick {
				continue
			}
			if s.evaluateCustomGoalValue(ws, ctx, ent, pc, g.MetricKind) >= g.TargetValue {
				g.Completed = true
				g.CompletedAt = tick
				pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
					Kind:        modern.MoodletGoalAchieved,
					Valence:     1,
					StressNudge: -2.0,
					CreatedTick: tick,
					ExpiresTick: tick + 4,
				}, tick)
				modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
					ID:       fmt.Sprintf("goal_%s_%d", g.ID, tick),
					Kind:     "custom_goal",
					Tick:     tick,
					AgeYears: pc.AgeYears,
					CityID:   pc.ResidenceCityID,
					Tag:      g.MetricKind,
					Weight:   2,
				})
				titleTxt := g.Title
				if titleTxt == "" {
					titleTxt = g.MetricKind
				}
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_custom_goal_done", map[string]kernel.ParamValue{
					"Title": kernel.StrParam(titleTxt),
				}), nil)
			}
		}
	}

	// 6. Personal Life Vows deterministic tick check (O1).
	for i := range pc.LifeVows {
		v := &pc.LifeVows[i]
		if v.PendingCrossroads {
			continue
		}
		if s.isLifeVowBreached(ws, ctx, ent, pc, *v, month0) {
			v.Breached = true
			v.BreachCount++
			v.PendingCrossroads = true
			pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
				Kind:        modern.MoodletVowGuilt,
				Valence:     -1,
				StressNudge: 2.0,
				CreatedTick: tick,
				ExpiresTick: tick + 3,
			}, tick)
			if len(ws.PendingInterrupts) == 0 {
				vowRef := kernel.NewTextRef("modern.v2230.vow."+v.ID+".name", nil)
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_vow_crossroads_%s_%d", v.ID, tick),
					StoryletID: "v2230_vow_crossroads:" + v.ID,
					Tick:       tick,
					PhaseOrder: int(kernel.PhasePlayer),
					EventSeq:   ws.NextEventSeq(),
					Title:      kernel.NewTextRef("modern.v2230.vow_crossroads.title", map[string]kernel.ParamValue{"Vow": kernel.RefParam(vowRef)}),
					Body:       kernel.NewTextRef("modern.v2230.vow_crossroads.body", map[string]kernel.ParamValue{"Vow": kernel.RefParam(vowRef)}),
					Choices: []kernel.InterruptChoice{
						{ID: "make_amends", Label: kernel.NewTextRef("modern.v2230.vow_crossroads.amends", nil)},
						{ID: "renounce", Label: kernel.NewTextRef("modern.v2230.vow_crossroads.renounce", nil)},
					},
				})
			}
		} else {
			v.SustainedMonths++
			pc.TotalVowMonthsSustained++
			if v.SustainedMonths == 24 {
				modern.GrantEarnedTrait(pc, modern.EarnedResilient)
				pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
					Kind:        modern.MoodletVowSteadfast,
					Valence:     1,
					StressNudge: -1.8,
					CreatedTick: tick,
					ExpiresTick: tick + 6,
				}, tick)
				vowRef := kernel.NewTextRef("modern.v2230.vow."+v.ID+".name", nil)
				titleRef := kernel.NewTextRef(modern.VowMemoirTitleKey(v.ID), nil)
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_vow_sustained", map[string]kernel.ParamValue{
					"Vow":   kernel.RefParam(vowRef),
					"Title": kernel.RefParam(titleRef),
				}), nil)
			}
		}
	}

	// 7. Signature Personal Rituals monthly SFC upkeep & subtle effects (O2).
	if len(pc.Rituals) > 0 && hasGeo && cc.HouseholdPoolID != 0 {
		for _, rid := range pc.Rituals {
			def, ok := s.ritualsByID[rid]
			if !ok {
				continue
			}
			if def.MonthlyCostUSD > 0 {
				localCost := modern.ScaleUSD2026LocalPPP(ws, ctx.Components, &city, &cc, def.MonthlyCostUSD)
				if localCost > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) >= localCost {
					_ = ws.Ledger.Transfer(tick, ent.ID, cc.HouseholdPoolID, cc.Currency, localCost, "ritual:upkeep:"+rid, false)
				}
			}
			if def.HealthDelta > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated && !pc.ChronicBurnout && ent.BaseStats[statStress] < 75.0 && ent.BaseStats[statHealth] < 88.0 {
				ent.BaseStats[statHealth] = math.Min(88.0, kernel.Clamp(ent.BaseStats[statHealth]+def.HealthDelta, 0, 100))
			}
			if def.SocialDelta > 0 {
				ent.BaseStats["core:stat:social_capital"] = kernel.Clamp(ent.BaseStats["core:stat:social_capital"]+def.SocialDelta, 0, 100)
			}
			if def.EnrichesMemoir {
				pc.JournalRitualEntries++
				if pc.LifetimeMetrics == nil {
					pc.LifetimeMetrics = &modern.LifetimeMetrics{}
				}
				if rid == "letter_writing_kin" {
					pc.LifetimeMetrics.LettersWritten++
				} else if rid == "evening_journaling" && tick%3 == 0 {
					pc.LifetimeMetrics.BooksRead++
				}
			}
			if def.SpawnsContact && tick%6 == 0 {
				if pc.LifetimeMetrics == nil {
					pc.LifetimeMetrics = &modern.LifetimeMetrics{}
				}
				pc.LifetimeMetrics.CoffeesOrTeas += 12
			}
		}
	}

	// 8. Magnum Opus Passion Projects passive monthly progression & material SFC outlay (O3).
	for i := range pc.PassionProjects {
		pp := &pc.PassionProjects[i]
		if pp.Completed {
			continue
		}
		spec, ok := modern.LookupPassionProjectSpec(pp.Kind)
		if !ok {
			continue
		}
		canAdvance := true
		if hasGeo && cc.HouseholdPoolID != 0 && spec.MonthlyMaterialUSD > 0 {
			matLocal := modern.ConvertCurrencyFX(ws, spec.MonthlyMaterialUSD, ws.ReserveCurrency(), cc.Currency)
			if matLocal > 0 {
				if ws.Ledger.Balance(ent.ID, cc.Currency) >= matLocal {
					_ = ws.Ledger.Transfer(tick, ent.ID, cc.HouseholdPoolID, cc.Currency, matLocal, "passion_project:materials", false)
					pp.TotalSpentUSD += spec.MonthlyMaterialUSD
				} else {
					canAdvance = false
				}
			}
		}
		if canAdvance {
			pp.ProgressMonths++
			if pp.CoBuilderID != 0 {
				if coEnt := ws.Entities.Get(pp.CoBuilderID); coEnt != nil && coEnt.Alive {
					if tick%3 == 0 {
						pp.ProgressMonths++
					}
					for _, edge := range ws.Graph.Outgoing(ent.ID, "") {
						if edge.OtherEnd(ent.ID) == pp.CoBuilderID {
							edge.Strength = kernel.Clamp(edge.Strength+0.5, 0, 100)
							break
						}
					}
				}
			}
			if pp.ProgressMonths >= pp.TargetMonths {
				pp.ProgressMonths = pp.TargetMonths
				pp.Completed = true
				pp.CompletedTick = tick
				if pp.ArtifactTitle == "" {
					pp.ArtifactTitle = pp.Title
				}
				pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
					Kind:        modern.MoodletMagnumOpusPride,
					Valence:     1,
					StressNudge: -2.2,
					CreatedTick: tick,
					ExpiresTick: tick + 6,
				}, tick)
				modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
					ID:       fmt.Sprintf("magnum_opus_%s_%d", pp.Kind, tick),
					Kind:     "magnum_opus",
					Tick:     tick,
					AgeYears: pc.AgeYears,
					CityID:   pc.ResidenceCityID,
					Tag:      pp.Kind,
					Weight:   3,
				})
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_passion_completed", map[string]kernel.ParamValue{
					"Project": kernel.RefParam(kernel.NewTextRef("modern.v2230.passion."+pp.Kind+".name", nil)),
				}), nil)
			}
		}
	}

	// 9. Homesteading & Smallholding seasonal planting/harvest cycle (O3, SFC via HouseholdPoolID).
	if pc.Homestead != nil && hasGeo {
		hs := pc.Homestead
		// Ensure property is still owned and alive; otherwise deactivate cleanly.
		pEnt := ws.Entities.Get(hs.PropertyID)
		if pEnt == nil || !pEnt.Alive || !ownsEntityEdge(ws, ent.ID, hs.PropertyID) {
			pc.Homestead = nil
		} else {
			hs.MaturityMonths++
			if hs.LastSeasonTended != "" && hs.LastSeasonTended != seasonKey {
				hs.TendedThisSeason = false
			}
			hazardActive := city.ActiveDisasterKind == "drought_heatwave" || city.ActiveDisasterKind == "flood" || city.ActiveDisasterKind == "wildfire"
			if hazardActive {
				hs.SoilHealth = kernel.Clamp(hs.SoilHealth-4.0, 20, 100)
			} else if hs.TendedThisSeason {
				hs.SoilHealth = kernel.Clamp(hs.SoilHealth+1.5, 20, 100)
			} else {
				hs.SoilHealth = kernel.Clamp(hs.SoilHealth-0.5, 20, 100)
			}
			// Seasonal harvest (once per autumn / late summer cycle >= 6 months after last harvest).
			if (seasonKey == "autumn" || seasonKey == "summer") && (hs.LastHarvestTick == 0 || tick >= hs.LastHarvestTick+6) {
				scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				saleLocal := modern.HomesteadHarvestMicroSaleLocal(hs, scaledWage, seasonKey, hazardActive)
				if saleLocal > 0 && cc.HouseholdPoolID != 0 {
					_ = ws.Ledger.Transfer(tick, cc.HouseholdPoolID, ent.ID, cc.Currency, saleLocal, "homestead:farmers_market", true)
					saleUSD := modern.ConvertCurrencyFX(ws, saleLocal, cc.Currency, ws.ReserveCurrency())
					hs.LastMarketRevenueUSD = saleUSD
					hs.LifetimeMarketRevUSD += saleUSD
				}
				hs.TotalHarvests++
				hs.LastHarvestTick = tick
				if hs.TotalHarvests == 1 {
					pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
						Kind:        modern.MoodletFirstHarvestJoy,
						Valence:     1,
						StressNudge: -1.8,
						CreatedTick: tick,
						ExpiresTick: tick + 4,
					}, tick)
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.v2230_homestead_harvest", map[string]kernel.ParamValue{
						"Homestead": kernel.RefParam(kernel.NewTextRef("modern.v2230.homestead."+hs.Kind+".name", nil)),
					}), nil)
				}
			}
		}
	}

	// 10. Alternative dwellings upkeep/storm condition checks (O3).
	if pc.DwellingMeta != nil && modern.IsAlternativeHousingMode(pc.HousingMode) {
		if pc.DwellingMeta.Condition <= 0 {
			pc.DwellingMeta.Condition = 90.0
		}
		wear := 0.25
		if pc.HousingMode == modern.HousingLiveaboardSailboat && city.ActiveDisasterKind == "cyclone" {
			wear = 6.0
		}
		pc.DwellingMeta.Condition = kernel.Clamp(pc.DwellingMeta.Condition-wear, 20, 100)
	}

	return nil
}

func firstLivingContact(ws *kernel.WorldState, pid kernel.EntityID) (bool, kernel.EntityID) {
	for _, rk := range []string{kernel.RelParent, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelFriend, kernel.RelRival} {
		for _, edge := range ws.Graph.Outgoing(pid, rk) {
			oid := edge.OtherEnd(pid)
			if oEnt := ws.Entities.Get(oid); oEnt != nil && oEnt.Alive {
				return true, oid
			}
		}
	}
	return false, 0
}

func (s *System) isWhimFulfilled(ws *kernel.WorldState, ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, w modern.ActiveWhim) bool {
	switch w.TemplateID {
	case "host_sunday_table":
		return slices.Contains(pc.Rituals, "sunday_family_dinner")
	case "handwrite_letter":
		return slices.Contains(pc.Rituals, "letter_writing_kin")
	case "read_classic_novel":
		// AUD-12: Require reading at least 1 new book since the whim spawned (prevents infinite completion loop once BooksRead >= 3).
		if ws.Clock.Tick <= w.CreatedTick {
			return false
		}
		if pc.LifetimeMetrics == nil {
			return false
		}
		return int64(pc.LifetimeMetrics.BooksRead) >= w.BaselineValue+1
	case "stargaze_night":
		for _, pp := range pc.PassionProjects {
			if pp.Kind == modern.PassionBackyardObserv {
				return true
			}
		}
		if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			for _, h := range hob.Hobbies {
				if h.Discipline == "stargazing" && h.Active {
					return true
				}
			}
		}
	case "explore_neighbor_town":
		return pc.HousingMode == modern.HousingCamperVan || int64(pc.TripsTaken) >= w.BaselineValue+1
	case "visit_botanical_garden":
		return pc.Homestead != nil || slices.Contains(pc.Rituals, "weekly_farmers_market")
	case "learn_a_song":
		if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			for _, h := range hob.Hobbies {
				if h.Discipline == modern.HobbyMusic && h.Active {
					return true
				}
			}
		}
	case "bake_sourdough":
		if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			for _, h := range hob.Hobbies {
				if h.Discipline == modern.HobbyCulinary && h.Active {
					return true
				}
			}
		}
		for _, pp := range pc.PassionProjects {
			if pp.Kind == modern.PassionFamilyCookbook {
				return true
			}
		}
	}
	return false
}

func (s *System) evaluateCustomGoalValue(ws *kernel.WorldState, ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, metricKind string) int64 {
	resCcy := ws.ReserveCurrency()
	switch metricKind {
	case modern.GoalMetricNetWorthUSD, modern.GoalMetricSavingsUSD:
		var nw kernel.Amount
		if acct, ok := ws.Ledger.Accounts[ent.ID]; ok {
			ccys := make([]kernel.ResourceID, 0, len(acct))
			for cur := range acct {
				ccys = append(ccys, cur)
			}
			slices.Sort(ccys)
			for _, cur := range ccys {
				bal := acct[cur]
				if bal <= 0 {
					continue
				}
				if cur == resCcy {
					nw += bal
				} else {
					nw += modern.ConvertCurrencyFX(ws, bal, cur, resCcy)
				}
			}
		}
		return int64(nw / 100) // whole USD
	case modern.GoalMetricEducation:
		return int64(math.Round(ent.BaseStats[statEducation]))
	case modern.GoalMetricHealth:
		return int64(math.Round(ent.BaseStats[statHealth]))
	case modern.GoalMetricReputation:
		return int64(math.Round(ent.BaseStats[statReputation]))
	case modern.GoalMetricCountriesVisit:
		return int64(len(pc.VisitedISO3s))
	case modern.GoalMetricBooksRead:
		if pc.LifetimeMetrics != nil {
			return int64(pc.LifetimeMetrics.BooksRead)
		}
		return 0
	case modern.GoalMetricHobbySkill:
		var peak float64
		if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			for _, h := range hob.Hobbies {
				if h.Skill > peak {
					peak = h.Skill
				}
			}
		}
		return int64(math.Round(peak))
	case modern.GoalMetricWhimsFulfilled:
		return int64(pc.TotalWhimsFulfilled)
	case modern.GoalMetricVowMonthsSust:
		return int64(pc.TotalVowMonthsSustained)
	default:
		return 0
	}
}

func (s *System) isLifeVowBreached(ws *kernel.WorldState, ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, v modern.ActiveVow, month0 int) bool {
	switch v.ID {
	case modern.VowZeroDebt:
		for _, lid := range modern.SortedLoanIDsForActor(ws, ent.ID) {
			lEnt := ws.Entities.Get(lid)
			if lEnt == nil || !lEnt.Alive {
				continue
			}
			if lc, okL, _ := kernel.BorrowComponent[modern.LoanComponent](lEnt, ctx.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
				return true
			}
		}
		return false
	case modern.VowMinimalist4Items:
		durableCnt := 0
		for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.OtherEnd(ent.ID))
			if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
				continue
			}
			if ic, okIC, _ := kernel.BorrowComponent[modern.ItemComponent](itEnt, ctx.Components, modern.CompItem); okIC && ic.Surface == string(kernel.SurfaceStore) {
				durableCnt++
			}
		}
		return durableCnt > 4
	case modern.VowZeroFlight:
		return pc.LifetimeMetrics != nil && pc.LifetimeMetrics.FlightsTaken > 0 && ws.Clock.Tick > v.StartedTick
	case modern.VowRadicalGenerous:
		if month0 == 11 && v.SustainedMonths >= 11 && pc.YTDInflowLocal > 0 {
			return pc.YTDCharitableGivingLocal*10 < pc.YTDInflowLocal
		}
		return false
	case modern.VowLifelongLearner:
		if month0 == 11 && v.SustainedMonths >= 11 {
			studying := pc.DegreeMonthsLeft > 0 || len(pc.EnrolledDegrees) > 0 || pc.ActiveLanguageCourse != "" || len(pc.ActiveLanguageCourses) > 0
			hasCraft := slices.Contains(pc.Rituals, "evening_journaling") || len(pc.PassionProjects) > 0
			if !studying && !hasCraft {
				if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); !okH || len(hob.Hobbies) == 0 {
					return true
				}
			}
		}
		return false
	default:
		return false
	}
}

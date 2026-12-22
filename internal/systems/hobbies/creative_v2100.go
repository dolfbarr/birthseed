package hobbies

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickCreativeStudios advances active Creative & Media Production Studios (v2.10.0)
// with realistic Pareto audience dynamics, algorithm decay, and 100% SFC-conserved payouts.
func (s *System) tickCreativeStudios(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		cs, hasCS, err := kernel.GetComponent[modern.CreativeStudioComponent](ent, ctx.Components, modern.CompCreative)
		if err != nil || !hasCS {
			continue
		}
		pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if !hasPC || pc.LegalStatus == modern.LegalStatusIncarcerated {
			continue
		}
		cEnt := ws.Entities.Get(pc.ResidenceCountryID)
		if cEnt == nil {
			continue
		}
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
		if !hasCC || cc.Currency == "" || cc.HouseholdPoolID == 0 {
			continue
		}
		isActive := pid == ws.ActiveActorID
		lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, pid)
		rng := kernel.SplitRNG(ws.Seed, "creative_studio", pid, ws.Clock.Tick)
		changed := false
		pcChanged := false

		// Average creative skill from arts/filmmaking/writing hobbies or education baseline.
		creativeSkill := ent.BaseStats["core:stat:education"] * 0.45
		if hob, okH, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH {
			for _, h := range hob.Hobbies {
				if h.Domain == modern.HobbyDomainArts || h.Discipline == modern.HobbyFilmmaking {
					if h.Skill > creativeSkill {
						creativeSkill = h.Skill
					}
				}
			}
		}

		// 1. Standing Creator / Media Channel tick
		if cs.Channel != nil && cs.Channel.Active {
			ch := cs.Channel
			changed = true
			if ch.Policy == modern.CreatorPolicyPaused {
				// Algorithm decay when paused
				ch.Momentum = math.Max(0, ch.Momentum-6.0)
				ch.Subscribers = int64(math.Round(float64(ch.Subscribers) * 0.97))
				ch.MonthlyAdRevUSD = 0
				ch.MonthlySponsorUSD = 0
				if ch.BurnoutStreak > 0 {
					ch.BurnoutStreak--
				}
			} else {
				ch.TotalReleases++
				var effort float64
				switch ch.Policy {
				case modern.CreatorPolicyCasual:
					effort = 0.65
				case modern.CreatorPolicyAggressive:
					effort = 1.45
					ch.BurnoutStreak++
				default:
					effort = 1.0
					if ch.BurnoutStreak > 0 {
						ch.BurnoutStreak--
					}
				}
				// Diminishing returns + realistic Pareto viral hit (top ~2% breakout)
				u := rng.Float64()
				viralMult := 1.0
				if u > 0.985 && creativeSkill >= 55 {
					viralMult = 5.5
				} else if u > 0.92 {
					viralMult = 2.0
				} else if u < 0.30 {
					viralMult = 0.45
				}
				burnoutPenalty := 1.0
				if ch.BurnoutStreak >= 6 {
					burnoutPenalty = 0.65
					if curSt, ok := ent.BaseStats["core:stat:stress"]; ok {
						ent.BaseStats["core:stat:stress"] = kernel.Clamp(curSt+2.5, 0, 100)
					}
				}
				// Organic growth with realistic logistic saturation around 2.5M subs
				sat := 1.0 - kernel.Clamp(float64(ch.Subscribers)/2_500_000.0, 0, 0.95)
				baseAdd := (120.0 + creativeSkill*18.0 + float64(lat.Aesthetic)*35.0 + float64(ch.Subscribers)*0.025) * effort * viralMult * burnoutPenalty * sat
				decay := float64(ch.Subscribers) * 0.03
				nextSubs := float64(ch.Subscribers) + baseAdd - decay
				if nextSubs < 0 {
					nextSubs = 0
				}
				ch.Subscribers = int64(math.Round(nextSubs))
				ch.Momentum = kernel.Clamp(ch.Momentum*0.85+effort*14.0*math.Min(viralMult, 2.5)*burnoutPenalty, 0, 100)

				// Ad revenue (~$2.20 RPM per active viewer slice, capped realistically at $18k/mo)
				adUSD := kernel.Amount(math.Round(math.Min(1_800_000, float64(ch.Subscribers)*0.55*(0.5+ch.Momentum/100.0))))
				// Sponsorships unlock above 10,000 subscribers (capped at $25k/mo)
				sponUSD := kernel.Amount(0)
				if ch.Subscribers >= 10_000 {
					sponUSD = kernel.Amount(math.Round(math.Min(2_500_000, float64(ch.Subscribers)*0.95*(0.4+ch.Momentum/120.0))))
				}
				ch.MonthlyAdRevUSD = adUSD
				ch.MonthlySponsorUSD = sponUSD
				totalUSD := adUSD + sponUSD
				if totalUSD >= 500 {
					if paidLocal, okPay := transferUSDRevenueToActor(ws, pid, cc, totalUSD, "creative:channel_revenue"); okPay && paidLocal > 0 {
						cs.TotalRoyaltiesUSD += totalUSD
					}
				}
			}
		}

		// 2. Concurrent Film / Music Album / Book production tick (v2.11.0 N1/N3: multi-project DR + collaborator split)
		activeProjs := cs.EffectiveActiveProjects()
		if len(activeProjs) > 0 {
			qualDR := modern.CreativeProjectQualityDR(len(activeProjs))
			remaining := make([]modern.CreativeProject, 0, len(activeProjs))
			for i := range activeProjs {
				proj := activeProjs[i]
				proj.MonthsDone++
				collabBoost := 0.0
				var collabAlive bool
				if proj.CollaboratorID != 0 {
					if cEnt := ws.Entities.Get(proj.CollaboratorID); cEnt != nil && cEnt.Alive {
						collabAlive = true
						cEdu := cEnt.BaseStats["core:stat:education"]
						if cEdu > 40 {
							collabBoost = kernel.Clamp((cEdu-40.0)*0.18, 0, 10.0)
						}
					}
				}
				stepQuality := ((creativeSkill*0.5 + float64(lat.Aesthetic)*2.2 + 25.0 + collabBoost) / float64(max(1, proj.MonthsTotal))) * qualDR
				if st, ok := ent.BaseStats["core:stat:stress"]; ok && st > 75 {
					stepQuality *= 0.72
				}
				proj.QualityScore = kernel.Clamp(proj.QualityScore+stepQuality, 0, 100)
				changed = true

				if proj.MonthsDone >= proj.MonthsTotal {
					launchUSD, monthlyRoy, award, repDelta := modern.EvaluateCreativeRelease(rng, proj, creativeSkill, ent.BaseStats[statReputation], float64(lat.Aesthetic))
					actorLaunch := launchUSD
					shareBps := proj.CollaboratorShareBps
					if proj.CollaboratorID != 0 && shareBps <= 0 {
						shareBps = 3500
					}
					if collabAlive && proj.CollaboratorID != 0 && shareBps > 0 && launchUSD > 0 {
						if cShare, cErr := kernel.MulDiv(launchUSD, shareBps, 10_000); cErr == nil && cShare > 0 && cShare < launchUSD {
							if _, okC := transferUSDRevenueToActor(ws, proj.CollaboratorID, cc, cShare, "creative:collab_release_share"); okC {
								actorLaunch = launchUSD - cShare
							}
						}
					}
					_, _ = transferUSDRevenueToActor(ws, pid, cc, actorLaunch, "creative:project_release")
					cs.TotalRoyaltiesUSD += actorLaunch
					if award == modern.AwardTierWinner || award == modern.AwardTierNominee {
						cs.TotalAwards++
					}
					if curRep, ok := ent.BaseStats[statReputation]; ok {
						ent.BaseStats[statReputation] = kernel.Clamp(curRep+repDelta, -100, 100)
					}
					rec := modern.CreativeWorkRecord{
						ID:                   proj.ID,
						Medium:               proj.Medium,
						ReleasedTick:         ws.Clock.Tick,
						ReleaseAge:           pc.AgeYears,
						QualityScore:         math.Round(proj.QualityScore*10) / 10,
						AwardTier:            award,
						MonthlyRoyaltyUSD:    monthlyRoy,
						LifetimeRevenueUSD:   launchUSD,
						CollaboratorID:       proj.CollaboratorID,
						CollaboratorShareBps: shareBps,
					}
					cs.Catalog = modern.SortCreativeCatalog(append(cs.Catalog, rec))
					modern.RecordMemoryAnchor(&pc, modern.MemoryAnchor{
						ID:       "anchor:creative:" + rec.ID,
						Kind:     modern.AnchorKindCreative,
						Tick:     ws.Clock.Tick,
						AgeYears: pc.AgeYears,
						CityID:   pc.ResidenceCityID,
						Tag:      rec.Medium,
						Weight:   8,
					})
					pcChanged = true
					if isActive {
						ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.creative_work_released", map[string]kernel.ParamValue{
							"Medium": kernel.RefParam(kernel.NewTextRef("modern.creative.medium."+rec.Medium, nil)),
							"Award":  kernel.RefParam(kernel.NewTextRef("modern.creative.award."+rec.AwardTier, nil)),
							"Amount": kernel.MoneyValParam(actorLaunch, kernel.ReserveCurrency),
						}), nil)
					}
				} else {
					remaining = append(remaining, proj)
				}
			}
			cs.SyncActiveProjects(remaining)
		}

		// 3. Back-catalog royalty stream with 4% monthly long-tail decay (100% SFC cleared, collaborator royalty split)
		var catUSD kernel.Amount
		for i := range cs.Catalog {
			w := &cs.Catalog[i]
			if w.RightsSold || w.MonthlyRoyaltyUSD <= 0 {
				continue
			}
			actorRoy := w.MonthlyRoyaltyUSD
			if w.CollaboratorID != 0 && w.CollaboratorShareBps > 0 {
				if cEnt := ws.Entities.Get(w.CollaboratorID); cEnt != nil && cEnt.Alive {
					if cShare, cErr := kernel.MulDiv(w.MonthlyRoyaltyUSD, w.CollaboratorShareBps, 10_000); cErr == nil && cShare > 0 && cShare < w.MonthlyRoyaltyUSD {
						if _, okC := transferUSDRevenueToActor(ws, w.CollaboratorID, cc, cShare, "creative:collab_royalty_share"); okC {
							actorRoy = w.MonthlyRoyaltyUSD - cShare
						}
					}
				}
			}
			catUSD += actorRoy
			w.LifetimeRevenueUSD += w.MonthlyRoyaltyUSD
			nextRoy, rErr := kernel.MulDiv(w.MonthlyRoyaltyUSD, 96, 100)
			if rErr != nil || nextRoy < 500 {
				w.MonthlyRoyaltyUSD = 0
			} else {
				w.MonthlyRoyaltyUSD = nextRoy
			}
			changed = true
		}
		if catUSD >= 500 {
			if _, okPay := transferUSDRevenueToActor(ws, pid, cc, catUSD, "creative:catalog_royalty"); okPay {
				cs.TotalRoyaltiesUSD += catUSD
			}
		}

		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCreative, cs); err != nil {
				return fmt.Errorf("update creative studio: %w", err)
			}
		}
		if pcChanged {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return fmt.Errorf("update creative anchor: %w", err)
			}
		}
	}
	return nil
}

func transferUSDRevenueToActor(ws *kernel.WorldState, actorID kernel.EntityID, cc modern.CountryComponent, amountUSD kernel.Amount, reason string) (kernel.Amount, bool) {
	if ws == nil || amountUSD <= 0 || cc.HouseholdPoolID == 0 || cc.Currency == "" {
		return 0, false
	}
	localAmt := amountUSD
	if cc.Currency != kernel.ReserveCurrency {
		rate := ws.Ledger.FXRates[cc.Currency]
		if rate <= 0 {
			rate = 1.0
		}
		localAmt = kernel.Amount(math.Round(float64(amountUSD) * rate))
	}
	if localAmt <= 0 {
		return 0, false
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actorID, cc.Currency, localAmt, reason, true); err != nil {
		return 0, false
	}
	return localAmt, true
}

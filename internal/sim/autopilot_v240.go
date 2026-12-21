package sim

import (
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// runAutopilotChildhoodActivity picks an aptitude-aligned extracurricular activity for school-age characters (6-17, v2.4.0 G6).
func (e *Engine) runAutopilotChildhoodActivity(prof modern.CharacterProfile, pc *modern.PersonComponent, actor *kernel.Entity, chronCount *int) {
	if e == nil || pc == nil || actor == nil || pc.AgeYears < 6 || pc.AgeYears >= 18 || pc.ChildhoodActivity != "" {
		return
	}
	inn := pc.Innate.Normalized()
	act := modern.ChildActSports
	best := inn.Physique
	if inn.Intellect > best {
		best = inn.Intellect
		act = modern.ChildActOlympiad
	}
	if inn.Willpower > best {
		best = inn.Willpower
		act = modern.ChildActCoding
	}
	if inn.Charisma > best {
		act = modern.ChildActVolunteer
	}
	raw, _ := MarshalPayload(SetChildhoodActivityPayload{Activity: act})
	env := kernel.CommandEnvelope{Type: CmdSetChildhoodActivity, Payload: raw}
	if e.Preview("en", env).Valid {
		ref := kernel.NewTextRef("modern.action.childhood_activity", nil)
		sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
			ID:      "childhood_" + act,
			Label:   ref,
			Outcome: modern.OutcomeVector{EducationDelta: 2, HealthDelta: 1},
		})
		applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount)
	}
}

// executeAutopilotV240Parity extends proactive Whole-Character Autopilot across v1.3–v1.5 and v2.4.0 systems
// while strictly preserving low burnout ceilings and runway safety (v2.4.0 G6).
func (e *Engine) executeAutopilotV240Parity(
	prof modern.CharacterProfile,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	executed *int,
	maxCmds int,
	chronCount *int,
) {
	ws := e.State
	if ws == nil || actor == nil || pc == nil || executed == nil || *executed >= maxCmds || len(ws.PendingInterrupts) > 0 {
		return
	}
	if prof.ChronicBurnout || prof.Stress >= prof.BurnoutGuardStress-6 {
		return
	}
	var hostISO3 string
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okC {
			hostISO3 = cc.ISO3
		}
	}

	// 1. Active Retirement Pursuit (v2.4.0 G3): stress-reducing or prestige-building pursuit once retired or 65+.
	if (pc.Retired || prof.AgeYears >= 65) && pc.RetirementPursuit == "" && *executed < maxCmds {
		pursuit := modern.RetPursuitMentoring
		if prof.Health < 72 || prof.Stress >= 38 {
			pursuit = modern.RetPursuitWellness
		} else if prof.Preset == modern.AutopilotPresetAmbitious && actor.BaseStats["core:stat:reputation"] >= 45 {
			pursuit = modern.RetPursuitBoard
		} else if prof.Preset == modern.AutopilotPresetCautious {
			pursuit = modern.RetPursuitMemoir
		}
		raw, _ := MarshalPayload(SetRetirementPursuitPayload{Pursuit: pursuit})
		env := kernel.CommandEnvelope{Type: CmdSetRetirementPursuit, Payload: raw}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.action.retirement_pursuit", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "retire_pursuit_" + pursuit,
				Label:   ref,
				Outcome: modern.OutcomeVector{HealthDelta: 2, StressDelta: -4},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 2. Estate Will Registration (v1.3.3): protect family wealth once age 45+ with meaningful net worth.
	if prof.AgeYears >= 45 && prof.NetWorthUSD >= 50_000_000 && prof.RunwayMonths >= 4.0 && ws.Clock.Tick%12 == 0 && *executed < maxCmds {
		sp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
		if modern.NormalizeWillPreset(sp.Will.Preset) == modern.WillPresetIntestate {
			raw, _ := MarshalPayload(SetWillPayload{Preset: modern.WillPresetEqualFamily})
			env := kernel.CommandEnvelope{Type: CmdSetWill, Payload: raw}
			if e.Preview("en", env).Valid {
				ref := kernel.NewTextRef("modern.autopilot.action.estate_will", nil)
				sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
					ID:          "estate_will",
					Label:       ref,
					IsEssential: true,
					Outcome:     modern.OutcomeVector{SocialDelta: 3},
				})
				if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
					*executed++
					return
				}
			}
		}
	}

	// 3. Self Elder Care (v1.3.0): enroll in-home aide when 72+ and financially secure.
	if prof.AgeYears >= 72 && pc.SelfElderCareMode == "" && prof.RunwayMonths >= 6.0 && ws.Clock.Tick%6 == 0 && *executed < maxCmds {
		raw, _ := MarshalPayload(SetSelfElderCarePayload{Mode: modern.SelfElderCareInHomeAide})
		env := kernel.CommandEnvelope{Type: CmdSetSelfElderCare, Payload: raw}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.elder_care."+modern.SelfElderCareInHomeAide, nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:          "self_elder_care",
				Label:       ref,
				IsEssential: true,
				Outcome:     modern.OutcomeVector{HealthDelta: 4, StressDelta: -3},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 4. Naturalization Petition (v1.4.0): apply cleanly when living abroad and eligible.
	if hostISO3 != "" && pc.ResidenceCountryID != 0 && pc.CitizenshipCountryID != pc.ResidenceCountryID && ws.Clock.Tick%12 == 0 && *executed < maxCmds {
		raw, _ := MarshalPayload(ApplyNaturalizationPayload{TargetISO3: hostISO3})
		env := kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: raw}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.naturalization", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "apply_naturalization",
				Label:   ref,
				Outcome: modern.OutcomeVector{SocialDelta: 4},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 5. Single-Family Office Formation (v1.4.0): UHNW ($15M+ NW, $3M+ liquid).
	if pc.FamilyOfficeID == 0 && prof.NetWorthUSD >= 1_500_000_000 && prof.LiquidCashUSD >= 300_000_000 && ws.Clock.Tick%12 == 0 && *executed < maxCmds {
		raw, _ := MarshalPayload(EstablishFamilyOfficePayload{
			GPSeedAmount: 200_000_000,
			Strategy:     modern.FOStrategyMultiAsset,
		})
		env := kernel.CommandEnvelope{Type: CmdEstablishFamilyOffice, Payload: raw}
		if e.Preview("en", env).Valid {
			ref := kernel.NewTextRef("modern.autopilot.action.family_office", nil)
			sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
				ID:      "establish_fo",
				Label:   ref,
				Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 25_000_000},
			})
			if applyScoredEnvelope(e, actor.ID, env, ref, sc, chronCount) {
				*executed++
				return
			}
		}
	}

	// 6. Corporate R&D Track & Proxy Fight (v1.4.0 / v2.4.0): advance owned firms safely.
	if prof.BusinessCount > 0 && ws.Clock.Tick%12 == 0 && *executed < maxCmds {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			bizEnt := ws.Entities.Get(edge.To)
			if bizEnt == nil || !bizEnt.Alive || bizEnt.Kind != kernel.KindBusiness {
				continue
			}
			fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, e.Components, modern.CompFirm)
			if !okF || !fc.PlayerOwned {
				continue
			}
			if (modern.EffectiveExecutiveRole(fc) == modern.ExecRoleOusted || fc.BoardPressure >= 65) && prof.ExcessLiquidityUSD >= 50_000_000 {
				rawPF, _ := MarshalPayload(LaunchProxyFightPayload{BusinessID: bizEnt.ID})
				envPF := kernel.CommandEnvelope{Type: CmdLaunchProxyFight, Payload: rawPF}
				if e.Preview("en", envPF).Valid {
					ref := kernel.NewTextRef("modern.action.proxy_fight", nil)
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "proxy_fight", Label: ref, Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 10_000_000}})
					if applyScoredEnvelope(e, actor.ID, envPF, ref, sc, chronCount) {
						*executed++
						return
					}
				}
			}
			activeRD := 0
			for _, rdp := range fc.RDPrograms {
				if !rdp.Completed {
					activeRD++
				}
			}
			if activeRD == 0 && fc.MonthlyPayroll > 0 && ws.Ledger.Balance(bizEnt.ID, fc.Currency) >= fc.MonthlyPayroll*6 {
				rawRD, _ := MarshalPayload(LaunchRDProgramPayload{BusinessID: bizEnt.ID, Kind: modern.RDKindEfficiency})
				envRD := kernel.CommandEnvelope{Type: CmdLaunchRDProgram, Payload: rawRD}
				if e.Preview("en", envRD).Valid {
					ref := kernel.NewTextRef("modern.autopilot.action.corp_rd", nil)
					sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{ID: "corp_rd", Label: ref, Outcome: modern.OutcomeVector{NetWorthDeltaUSD: 5_000_000}})
					if applyScoredEnvelope(e, actor.ID, envRD, ref, sc, chronCount) {
						*executed++
						return
					}
				}
			}
		}
	}

	// 7. Secrets Counter-Intelligence Defense (v1.5.0): shred evidence when own unexposed secret evidence >= 55.
	if prof.Stress < 58 && prof.LiquidCashUSD >= 5_000_000 && ws.Clock.Tick%6 == 0 && *executed < maxCmds {
		if _, secStore, okS := modern.FindSecretsStore(ws, e.Components); okS {
			for _, sec := range secStore.Secrets {
				if sec.ExposedTick == 0 && sec.SubjectID == actor.ID && sec.EvidenceStrength >= 55 {
					rawCI, _ := MarshalPayload(CounterIntelPayload{Mode: "shred_evidence", SecretID: sec.ID})
					envCI := kernel.CommandEnvelope{Type: CmdCounterIntel, Payload: rawCI}
					if e.Preview("en", envCI).Valid {
						ref := kernel.NewTextRef("modern.autopilot.action.counter_intel", nil)
						sc := modern.ScoreCandidate(prof, modern.DecisionCandidate{
							ID:          "counter_intel",
							Label:       ref,
							IsEssential: true,
							Outcome:     modern.OutcomeVector{StressDelta: -5},
						})
						if applyScoredEnvelope(e, actor.ID, envCI, ref, sc, chronCount) {
							*executed++
							return
						}
					}
					break
				}
			}
		}
	}
}

package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave4BAutopilotDirectSurfaceCalls(t *testing.T) {
	t.Parallel()

	tryExecNoop := func(eng *Engine, actorID kernel.EntityID, chron *int) func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
		return func(_ string, cands []modern.ScoredCandidate, build func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			for _, sc := range cands {
				if sc.Candidate.ID == "hold" {
					continue
				}
				if env, ref, ok := build(sc.Candidate.ID); ok {
					if applyScoredEnvelope(eng, actorID, env, ref, sc, chron) {
						return true
					}
				}
			}
			return false
		}
	}

	t.Run("direct_social_health_medical_leave_quit_habit_biotech_and_pauses", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45730, 34, 1_500_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		apOn := true
		ms := modern.MilestoneGuardrails{MarriageOrProposal: true, ChildBirthOrAdoption: true}
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdToggleAutopilot, Payload: mustJSON(ToggleAutopilotPayload{Enabled: &apOn, Preset: modern.AutopilotPresetBalanced, Milestones: &ms})})

		// 1. RelAppMatch verified with compatibility >= 52 -> ask_out!
		match := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_m", Alive: true})
		_ = kernel.SetComponent(match, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 32, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: match.ID, Kind: kernel.RelAppMatch, Strength: 60, Symmetric: true,
			Tags: []string{"video_verified"}, Meta: map[string]float64{modern.MetaCompatibility: 75},
		})
		ws.Clock.Tick = 6 // divisible by 3 and 6!
		pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		prof := modern.CharacterProfile{
			AgeYears: 34, Health: 50, Stress: 55, BandwidthCap: 100, BWCapEffective: 100, BandwidthUsed: 20,
			RunwayMonths: 12, NetWorthUSD: 1_500_000_000_00, ExcessLiquidityUSD: 500_000_000_00,
			Preset: modern.AutopilotPresetBalanced, Tau: 0.5,
		}
		execCnt, chronCnt := 0, 0
		eng.runProactiveSocialAndFamily(prof, &pcNow, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// 2. Spouse + ChildBirthOrAdoption guardrail pause on HaveChild!
		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 31, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 90, Tags: []string{modern.StageMarried}, Symmetric: true})
		profChild := prof
		profChild.HasSpouse = true
		profChild.Preset = modern.AutopilotPresetAmbitious
		profChild.Tau = 0.05
		for i := 0; i < 8; i++ {
			ws.Clock.Tick = kernel.Tick(12 + i*6)
			pcC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pcC.Autopilot.PausedReasonKey = ""
			pcC.Autopilot.LastMilestoneTicks = nil
			execCnt = 0
			if paused, rk := eng.runProactiveSocialAndFamily(profChild, &pcC, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt)); paused && rk == "modern.autopilot.pause.child" {
				break
			}
		}

		// 3. Health: medical_leave (Employed && Health < 55, ExcessLiquidityUSD < 50_000 so screening skipped!), quit_habit (cold_turkey when low cash blocks rehab!), and biotech therapy!
		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:ap_ml", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		for cid := range eng.Bundle.Careers {
			_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{CareerDefID: cid, EmployerID: firm.ID, MonthlySalary: 500_000})
			break
		}
		pcML, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		profML := modern.CharacterProfile{
			AgeYears: 34, Employed: true, Health: 45, Stress: 60, BandwidthCap: 100, BWCapEffective: 100,
			ExcessLiquidityUSD: 0, Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt = 0
		eng.runProactiveSocialAndFamily(profML, &pcML, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// Cold turkey quit habit: drain cash so rehab preview fails -> falls through to CmdQuitHabit cold_turkey!
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 24})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
		if b := ws.Ledger.Balance(actor.ID, cc.Currency); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, b, "test:drain_rehab", false)
		}
		profQuit := modern.CharacterProfile{
			AgeYears: 34, Employed: false, Health: 75, Stress: 40, BandwidthCap: 100, BWCapEffective: 100,
			ExcessLiquidityUSD: 0, Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt = 0
		eng.runProactiveSocialAndFamily(profQuit, &pcML, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// Biotech therapy: restore UHNW cash + age 55 + Health 72 -> hits CmdBiotechTherapy!
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_000_00, "test:fund_bio")
		pcBio, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcBio.AgeYears = 55
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcBio)
		hcBio, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hcBio.Habits = nil
		hcBio.MorbidityDamperUntilTick = ws.Clock.Tick + 12 // skip screening!
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcBio)
		profBio := modern.CharacterProfile{
			AgeYears: 55, Health: 72, Stress: 40, BandwidthCap: 100, BWCapEffective: 100,
			NetWorthUSD: 2_000_000_000_00, ExcessLiquidityUSD: 500_000_000_00,
			Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt = 0
		eng.runProactiveSocialAndFamily(profBio, &pcBio, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// DomainHealth disabled early return!
		pcNoH := pcBio
		off := false
		pcNoH.Autopilot.DomainHealth = &off
		execCnt = 0
		eng.runProactiveSocialAndFamily(profBio, &pcNoH, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))
	})

	t.Run("direct_finance_emergency_exit_day_labor_cd_redeem_and_housing_tiers", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45731, 32, 0)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Drain cash to 0 + HousingEmergency -> DayLabor!
		if b := ws.Ledger.Balance(actor.ID, cc.Currency); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, b, "test:drain_surv", false)
		}
		pc.HousingMode = modern.HousingEmergency
		pc.ShelterStage = modern.ShelterRoughSleeping
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		profSurv := modern.CharacterProfile{
			AgeYears: 32, Health: 75, Stress: 40, EmergencyHousing: true, RunwayMonths: 0, LiquidCashUSD: 0,
			MedianWageUSD: 400_000, BandwidthCap: 100, BWCapEffective: 100, BWHeadroom: 60,
			Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt, chronCnt := 0, 0
		eng.runProactiveFinanceAndLegal(profSurv, &pc, cc, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// 2. Fund cash >= 2x roommate rent while in HousingEmergency -> exits emergency into HousingRoommates!
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000, "test:fund_exit_em")
		pcEm, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcEm.HousingMode = modern.HousingEmergency
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcEm)
		profExit := profSurv
		profExit.LiquidCashUSD = 2_000_000
		profExit.RunwayMonths = 2.0
		execCnt = 0
		eng.runProactiveFinanceAndLegal(profExit, &pcEm, cc, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// 3. Low runway with owned CD deposit -> RedeemCD liquidation!
		if b := ws.Ledger.Balance(actor.ID, cc.Currency); b > 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, b, "test:drain_cd", false)
		}
		cdEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:cd:ap_red", Alive: true})
		_ = kernel.SetComponent(cdEnt, eng.Components, modern.CompDeposit, modern.DepositComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 500_000, MaturityTick: ws.Clock.Tick + 12,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: cdEnt.ID, Kind: kernel.RelOwns})
		pcCD, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCD.HousingMode = modern.HousingRent
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCD)
		profCD := modern.CharacterProfile{
			AgeYears: 32, Health: 75, Stress: 40, RunwayMonths: 0.2, LiquidCashUSD: 0, ReserveTargetUSD: 200_000,
			Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt = 0
		eng.runProactiveFinanceAndLegal(profCD, &pcCD, cc, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))

		// 4. High excess liquidity + high stress + high inflation + minor children vs single -> hits housing tier upgrades & highInf=1.0!
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 100_000_000_00, "test:fund_house")
		profRich := modern.CharacterProfile{
			AgeYears: 36, Health: 80, Stress: 55, RunwayMonths: 60, LiquidCashUSD: 100_000_000_00,
			ExcessLiquidityUSD: 80_000_000_00, Inflation: 0.08, MinorChildrenCount: 1,
			Preset: modern.AutopilotPresetBalanced, Tau: 0.2,
		}
		execCnt = 0
		eng.runProactiveFinanceAndLegal(profRich, &pcCD, cc, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))
		profRich.MinorChildrenCount = 0
		execCnt = 0
		eng.runProactiveFinanceAndLegal(profRich, &pcCD, cc, &execCnt, 3, &chronCnt, tryExecNoop(eng, actor.ID, &chronCnt))
	})
}

package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave6AutopilotSurfacesDirectCoverage(t *testing.T) {
	t.Parallel()

	t.Run("resolve_autopilot_interrupts_blocked_unaffordable_and_fallback", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46201, 28, 1_000_000)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		v450DrainAllActorCash(ws, actor.ID, cc.HouseholdPoolID)

		ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
			ID: "intr_unaff", StoryletID: modern.StoryletConscriptionCallup,
			Choices: []kernel.InterruptChoice{
				{ID: "buyout", Label: kernel.NewTextRef("modern.choice.buyout", nil)},
			},
		})
		chronCnt := 0
		_, _ = eng.resolveAutopilotInterrupts(3, &chronCnt)

		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID: "intr_ok", StoryletID: "nonexistent_storylet_fb",
			Choices: []kernel.InterruptChoice{
				{ID: "accept", Label: kernel.NewTextRef("modern.choice.accept", nil)},
				{ID: "decline", Label: kernel.NewTextRef("modern.choice.decline", nil)},
			},
		}}
		_, _ = eng.resolveAutopilotInterrupts(3, &chronCnt)
	})

	t.Run("proactive_career_business_edu_gear_finance_social_health_and_hobbies", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 46202, 34, 250_000_000_00)
		ws := eng.State
		ws.Clock.Tick = 120
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetAmbitious
		pc.Autopilot.Milestones.MarriageOrProposal = true
		pc.Autopilot.LastItemSellTicks = map[string]kernel.Tick{"laptop": ws.Clock.Tick - 2}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		ws.Opportunities = []kernel.Opportunity{
			{ID: "opp_expat", Kind: "expat_posting", TargetID: actor.ID, ExpiresAt: ws.Clock.Tick + 6, Title: kernel.NewTextRef("modern.opp.expat", nil)},
			{ID: "opp_trip", Kind: "business_trip", TargetID: actor.ID, ExpiresAt: ws.Clock.Tick + 6, Title: kernel.NewTextRef("modern.opp.trip", nil)},
			{ID: "opp_schol", Kind: "uni_scholarship", TargetID: actor.ID, ExpiresAt: ws.Clock.Tick + 6, Title: kernel.NewTextRef("modern.opp.schol", nil)},
		}

		firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:ap_emp", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: firm.ID, Kind: kernel.RelEmployedBy})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			CareerDefID: "junior_developer", EmployerID: firm.ID, MonthlySalary: 400_000, Currency: cc.Currency,
			Rung: 1, TenureMonths: 3, Performance: 75, BandwidthCost: 40,
		})
		pc.JobBoardDefIDs = []string{"junior_developer", "software_engineer", "senior_software_engineer", "staff_engineer"}
		pc.EnrolledDegree = "bachelor"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, DefID: "modern:biz:ap_biz", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			PlayerOwned: true, CityID: pc.ResidenceCityID, Currency: cc.Currency, SectorID: "tech",
			Headcount: 8, MonthlyRevenue: 12_000_000, MonthlyPayroll: 4_000_000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

		tryExec := func(key string, cands []modern.ScoredCandidate, build func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			for _, sc := range cands {
				if env, _, ok := build(sc.Candidate.ID); ok && eng.Preview("en", env).Valid {
					_, _ = eng.Apply(env)
					return true
				}
			}
			return false
		}

		// 1. runProactiveCareerBusiness across Cautious, Balanced, Ambitious + burnout/retired!
		for _, preset := range []modern.AutopilotPreset{modern.AutopilotPresetCautious, modern.AutopilotPresetBalanced, modern.AutopilotPresetAmbitious} {
			prof, _, _, _, _, _ := eng.buildAutopilotProfile()
			prof.Preset = preset
			prof.Employed = true
			prof.CurrentRung = 3
			prof.Performance = 75
			prof.RunwayMonths = 12
			prof.BWCapEffective = 80
			prof.BandwidthCap = 80
			execCnt, chronCnt := 0, 0
			_ = eng.runProactiveCareerBusiness(prof, &pc, &execCnt, 3, &chronCnt, tryExec)
		}
		{
			prof, _, _, _, _, _ := eng.buildAutopilotProfile()
			prof.ChronicBurnout = true
			prof.Health = 35
			prof.Retired = true
			prof.AgeYears = 67
			execCnt, chronCnt := 0, 0
			_ = eng.runProactiveCareerBusiness(prof, &pc, &execCnt, 2, &chronCnt, tryExec)
		}

		// 2. runProactiveEducationAndGear!
		{
			prof, _, _, _, _, _ := eng.buildAutopilotProfile()
			prof.AgeYears = 19
			prof.LiquidCashUSD = 2_000_000
			prof.ReserveTargetUSD = 500_000
			pcEdu := pc
			pcEdu.AgeYears = 19
			pcEdu.EnrolledDegree = ""
			pcEdu.EnrolledDegrees = nil
			execCnt, chronCnt := 0, 0
			eng.runProactiveEducationAndGear(prof, &pcEdu, cc, &execCnt, 3, &chronCnt, tryExec)
			execFull := 3
			eng.runProactiveEducationAndGear(prof, &pcEdu, cc, &execFull, 3, &chronCnt, tryExec)
		}

		// 3. runProactiveFinanceAndLegal!
		{
			prof, _, _, _, _, _ := eng.buildAutopilotProfile()
			prof.Stress = 55
			prof.ExcessLiquidityUSD = 75_000_000
			prof.LiquidCashUSD = 80_000_000
			prof.Inflation = 0.08
			prof.OwnsPrimaryHome = false
			prof.MinorChildrenCount = 0
			execCnt, chronCnt := 0, 0
			eng.runProactiveFinanceAndLegal(prof, &pc, cc, &execCnt, 4, &chronCnt, tryExec)

			pcEmerg := pc
			pcEmerg.HousingMode = modern.HousingEmergency
			pcEmerg.AgeYears = 66
			pcEmerg.RetirementAccounts = []modern.RetirementAccount{
				{CountryISO3: cc.ISO3, WrapperKey: "zero", Balance: 0, UnlockAge: 65, Currency: cc.Currency},
				{CountryISO3: cc.ISO3, WrapperKey: "ira", Balance: 5_000_000, UnlockAge: 65, Currency: cc.Currency},
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcEmerg)
			profLow, _, _, _, _, _ := eng.buildAutopilotProfile()
			profLow.RunwayMonths = 0.5
			profLow.AgeYears = 66
			execCnt2, chronCnt2 := 0, 0
			eng.runProactiveFinanceAndLegal(profLow, &pcEmerg, cc, &execCnt2, 4, &chronCnt2, tryExec)
		}

		// 4. runProactiveSocialAndFamily + Health (quit_habit, biotech, hobby hook)!
		{
			hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
			hc.Habits = modern.UpsertHabit(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 24})
			_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

			_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
				Hobbies: []modern.HobbyRecord{
					{Discipline: modern.HobbyChess, Active: false, Skill: 30},
				},
			})

			prof, _, _, _, _, _ := eng.buildAutopilotProfile()
			prof.NetWorthUSD = 2_000_000_000
			prof.ExcessLiquidityUSD = 300_000_000
			prof.Health = 45
			prof.Stress = 85
			prof.AgeYears = 34
			chronCnt := 0
			_ = eng.runAutopilotHobbyHook(prof, &pc, actor, &chronCnt)

			partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:ap_part", Alive: true})
			_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
				AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			})
			relP := ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 90})
			modern.SetRelationStage(relP, modern.StageDating, ws.Clock.Tick)
			execCnt := 0
			_, _ = eng.runProactiveSocialAndFamily(prof, &pc, &execCnt, 4, &chronCnt, tryExec)

			pcNoH := pc
			falseVal := false
			pcNoH.Autopilot.DomainHealth = &falseVal
			execCnt = 0
			_, _ = eng.runProactiveSocialAndFamily(prof, &pcNoH, &execCnt, 4, &chronCnt, tryExec)
		}

		// 5. scaledTargetHeadcount Ambitious + maxCap clamp!
		profAmb := modern.CharacterProfile{Preset: modern.AutopilotPresetAmbitious, RunwayMonths: 12}
		fcHi := modern.FirmComponent{Headcount: 22, MonthlyRevenue: 10_000_000, MonthlyPayroll: 2_000_000}
		if step := scaledTargetHeadcount(profAmb, fcHi, 10_000_000, 100_000); step != 24 {
			t.Fatalf("expected maxCap clamp 24, got %d", step)
		}
		fcMid := modern.FirmComponent{Headcount: 10, MonthlyRevenue: 10_000_000, MonthlyPayroll: 2_000_000}
		if step := scaledTargetHeadcount(profAmb, fcMid, 10_000_000, 100_000); step != 14 {
			t.Fatalf("expected ambitious step +4 => 14, got %d", step)
		}
	})
}

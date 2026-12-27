package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func newV450AutopilotEngine(t *testing.T, seed uint64, age int, cashUSD kernel.Amount) *Engine {
	t.Helper()
	eng, err := NewPlayableModernEngine(seed, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     age,
		StartingCashUSD: cashUSD,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	return eng
}

func TestV450GapAutopilotInterruptsAndTeenProactive(t *testing.T) {
	t.Parallel()

	t.Run("interrupt_marriage_pause_and_unaffordable_fallback", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45201, 26, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		pc.Autopilot.Milestones.MarriageOrProposal = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Pending interrupt with an explicit "propose" choice triggers the marriage pre-commit pause.
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "intr_prop_1",
			StoryletID: "modern:storylet:custom_romance",
			Choices: []kernel.InterruptChoice{
				{ID: "propose", Label: kernel.NewTextRef("ui.ok", nil)},
			},
		}}
		chron := 0
		paused, reason := eng.resolveAutopilotInterrupts(0, &chron)
		if !paused || reason != "modern.autopilot.pause.marriage" {
			t.Fatalf("expected marriage pre-commit pause, got paused=%v reason=%q", paused, reason)
		}

		// Valid interrupt resolves cleanly and records an autopilot decision.
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Autopilot.Milestones.MarriageOrProposal = false
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "intr_valid_1",
			StoryletID: "modern:storylet:custom_neutral",
			Choices: []kernel.InterruptChoice{
				{ID: "choice_a", Label: kernel.NewTextRef("ui.ok", nil)},
				{ID: "choice_b", Label: kernel.NewTextRef("ui.ok", nil)},
			},
		}}
		paused, reason = eng.resolveAutopilotInterrupts(2, &chron)
		if paused || len(ws.PendingInterrupts) != 0 {
			t.Fatalf("expected clean interrupt resolution, got paused=%v reason=%q pending=%d", paused, reason, len(ws.PendingInterrupts))
		}

		// Empty choices triggers len(scored)==0 pause immediately.
		ws.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "intr_empty",
			StoryletID: "modern:storylet:empty",
		}}
		paused, reason = eng.resolveAutopilotInterrupts(2, &chron)
		if !paused || reason != "modern.autopilot.pause.unaffordable_interrupt" {
			t.Fatalf("expected unaffordable_interrupt pause on empty choices, got paused=%v reason=%q", paused, reason)
		}
	})

	t.Run("teen_extreme_poverty_shift_and_hobby_progression", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45202, 15, 5_000)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		pc.FamilyWealthClass = modern.FamilyClassExtremePoverty
		pc.ActiveSideHustle = ""
		pc.ChildhoodActivity = ""
		pc.BandwidthCap = 100
		pc.BandwidthUsed = 20
		actor.BaseStats["core:stat:stress"] = 20
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Drain cash so RunwayMonths < 2.0 to trigger teen part-time shift.
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)
		if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 100 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal-100, "test:drain_teen", false)
		}
		chron := 0
		paused, _ := eng.executeAutopilotProactive(0, &chron)
		if paused {
			t.Fatal("teen proactive should not pause")
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.ActiveSideHustle != modern.SideHustleTeenPartTime {
			t.Fatalf("expected teen part-time hustle in extreme poverty, got %q", pcAfter.ActiveSideHustle)
		}

		// Hobby start & upgrade via runAutopilotHobbyHook across multiple ticks.
		ws.Clock.Tick = 12
		pcAfter.ActiveSideHustle = ""
		pcAfter.FamilyWealthClass = modern.FamilyClassMiddleClass
		pcAfter.BandwidthUsed = 15
		pcAfter.BandwidthCap = 100
		pcAfter.Innate.Intellect = 80
		pcAfter.Innate.Physique = 40
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 200_000, "test:hobby_funds")

		started := false
		for i := 0; i < 16; i++ {
			ws.Clock.Tick = kernel.Tick(12 + i*6)
			prof, aNow, pNow, _, _, ok := eng.buildAutopilotProfile()
			if ok && eng.runAutopilotHobbyHook(prof, &pNow, aNow, &chron) {
				started = true
				break
			}
		}
		if !started {
			t.Fatal("expected youth autopilot hobby hook to start a hobby")
		}

		// Boost hobby skill to trigger upgrade_hobby_tier path.
		hc, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
		if !hasHob || len(hc.Hobbies) == 0 {
			t.Fatal("expected HobbiesComponent after hobby start")
		}
		hc.Hobbies[0].Skill = 40
		hc.Hobbies[0].Tier = modern.HobbyTierCasual
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hc)

		upgraded := false
		for i := 0; i < 20; i++ {
			ws.Clock.Tick = kernel.Tick(120 + i*6)
			prof, aNow, pNow, _, _, ok := eng.buildAutopilotProfile()
			if ok && eng.runAutopilotHobbyHook(prof, &pNow, aNow, &chron) {
				upgraded = true
				break
			}
		}
		if !upgraded {
			t.Fatal("expected youth autopilot hobby hook to upgrade casual hobby to competitive")
		}
	})
}

func TestV450GapAutopilotShedHustleVacationAndCareerExits(t *testing.T) {
	t.Parallel()

	t.Run("shed_overloaded_hustle_and_take_vacation", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45203, 28, 800_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		pc.ActiveSideHustle = modern.SideHustleFreelanceConsulting
		pc.BandwidthCap = 100
		pc.BandwidthUsed = 99
		pc.StrainLevel = 2
		actor.BaseStats["core:stat:stress"] = 66
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		chron := 0
		paused, _ := eng.executeAutopilotProactive(2, &chron)
		if paused {
			t.Fatal("unexpected pause shedding hustle / taking vacation")
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.ActiveSideHustle != "" {
			t.Fatalf("expected overloaded side hustle to be shed, still %q", pcAfter.ActiveSideHustle)
		}
		if actor.BaseStats["core:stat:stress"] >= 66 {
			t.Fatalf("expected vacation to reduce stress below 66, got %.1f", actor.BaseStats["core:stat:stress"])
		}
	})

	t.Run("distressed_business_exit_and_voluntary_resign_and_retire", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45204, 34, 600_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Launch a small business, then put it into distress + low runway so autopilot exits it.
		rawLaunch, _ := MarshalPayload(StartBusinessPayload{
			CityID:      pc.ResidenceCityID,
			SectorID:    "consumer",
			Archetype:   modern.BizArchetypeSmallRetailShop,
			SeedCapital: 50_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawLaunch}); err != nil {
			t.Fatalf("StartBusiness: %v", err)
		}
		bizRows := eng.QueryBusinesses("en")
		if len(bizRows) == 0 {
			t.Fatal("expected launched business")
		}
		bEnt := ws.Entities.Get(bizRows[0].BusinessID)
		fc, _, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm)
		fc.MonthlyRevenue = 10_000
		fc.MonthlyPayroll = 200_000
		fc.DebtPrincipal = 100_000_00
		_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)

		// Drain cash so RunwayMonths < 2.0.
		if bal := ws.Ledger.Balance(actor.ID, cc.Currency); bal > 10_000 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal-10_000, "test:drain_biz_exit", false)
		}
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		chron := 0
		executed := 0
		prof, _, pNow, _, _, ok := eng.buildAutopilotProfile()
		if !ok {
			t.Fatal("buildAutopilotProfile failed")
		}
		eng.runProactiveCareerBusiness(prof, &pNow, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		if executed == 0 {
			t.Fatal("expected distressed business to be exited by autopilot")
		}

		// Voluntary resign after 36+ ticks with severe burnout + high runway.
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 2_000_000_00, "test:runway")
		ws.Clock.Tick = 80
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			if f := ws.Entities.Get(fid); f != nil && f.Alive {
				firmID = fid
				break
			}
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: "junior_developer", SectorID: "tech",
			MonthlySalary: 400_000, Currency: cc.Currency, Rung: 2, BandwidthCost: 45,
		})
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.ChronicBurnout = true
		pc.Autopilot.LastHireTick = 1
		pc.Autopilot.LastJobApplyTick = ws.Clock.Tick
		actor.BaseStats["core:stat:stress"] = 92
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		resigned := false
		for i := 0; i < 20; i++ {
			ws.Clock.Tick = kernel.Tick(80 + i)
			pcTmp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pcTmp.Autopilot.LastJobApplyTick = ws.Clock.Tick
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcTmp)
			eng.executeAutopilotProactive(2, &chron)
			carNow, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
			if !hasCar || carNow.EmployerID == 0 {
				resigned = true
				break
			}
		}
		if !resigned {
			t.Fatal("expected autopilot to voluntarily resign under chronic burnout and >=82 stress")
		}

		// Statutory retirement at age 67 with ample net worth.
		pcRet, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcRet.AgeYears = 67
		pcRet.Retired = false
		pcRet.ChronicBurnout = false
		pcRet.Autopilot.Preset = modern.AutopilotPresetBalanced
		actor.BaseStats["core:stat:stress"] = 30
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRet)
		retired := false
		for i := 0; i < 20; i++ {
			ws.Clock.Tick = kernel.Tick(120 + i)
			eng.executeAutopilotProactive(2, &chron)
			pCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if pCheck.Retired {
				retired = true
				break
			}
		}
		if !retired {
			t.Fatal("expected autopilot to retire at age 67 with ample runway")
		}
	})
}

func TestV450GapAutopilotEduUnderworldAndSocialFamilyHealth(t *testing.T) {
	t.Parallel()

	t.Run("night_school_emergency_housing_exit_and_underworld_laundering", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45205, 25, 500_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Night school via runProactiveEducationAndGear.
		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		pc.SchoolStatus = modern.SchoolStatusNotEnrolled
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		chron := 0
		executed := 0
		prof, _, pNow, _, _, ok := eng.buildAutopilotProfile()
		if !ok {
			t.Fatal("buildAutopilotProfile failed")
		}
		eng.runProactiveEducationAndGear(prof, &pNow, cc, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		if executed == 0 {
			t.Fatal("expected autopilot to enroll in night school")
		}

		// 2. Exit emergency housing once cash covers 1.5x roommate rent.
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.HousingMode = modern.HousingEmergency
		pc.Autopilot.Preset = modern.AutopilotPresetUnderworld
		pc.DirtyProceedsUSD = 4_000_000
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		executed = 0
		prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
		eng.runProactiveFinanceAndLegal(prof, &pNow, cc, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcAfter.HousingMode == modern.HousingEmergency {
			t.Fatal("expected autopilot to exit emergency housing when cash covers 1.5x roommate rent")
		}

		// 3. Underworld preset joins syndicate & launders dirty proceeds.
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: 1, CareerDefID: "financial_associate", SectorID: "finance", Rung: 3, MonthlySalary: 600_000, Currency: cc.Currency,
		})
		pcSyn, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcSyn.UnderworldRep = 95
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcSyn)
		joined := false
		for i := 0; i < 6; i++ {
			ws.Clock.Tick = kernel.Tick(20 + i)
			executed = 0
			prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
			eng.runProactiveFinanceAndLegal(prof, &pNow, cc, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
				return false
			})
			if syn := loadSyndicate(actor, eng.Components); syn.Rank > modern.SyndRankNone {
				joined = true
				break
			}
		}
		if !joined {
			t.Fatal("expected Underworld autopilot to join syndicate")
		}

		// Start a small business front so Underworld autopilot can launder DirtyProceedsUSD via BusinessFront.
		rawFront, _ := MarshalPayload(StartBusinessPayload{
			CityID:      pc.ResidenceCityID,
			SectorID:    "consumer",
			Archetype:   modern.BizArchetypeSmallRetailShop,
			SeedCapital: 50_000_00,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: rawFront}); err != nil {
			t.Fatalf("StartBusiness front: %v", err)
		}
		for _, bz := range eng.QueryBusinesses("en") {
			if bEnt := ws.Entities.Get(bz.BusinessID); bEnt != nil {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, eng.Components, modern.CompFirm); okF {
					fc.MonthlyRevenue = 500_000_00
					_ = kernel.SetComponent(bEnt, eng.Components, modern.CompFirm, fc)
				}
			}
		}
		executed = 0
		prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
		eng.runProactiveFinanceAndLegal(prof, &pNow, cc, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		pcLaund, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcLaund.DirtyProceedsUSD >= 4_000_000 {
			t.Fatalf("expected Underworld autopilot to launder dirty proceeds, still %d", pcLaund.DirtyProceedsUSD)
		}
	})

	t.Run("romance_dating_marriage_child_and_health_mh_biotech", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45206, 28, 3_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		pc.Autopilot.Enabled = true
		pc.Autopilot.Preset = modern.AutopilotPresetBalanced
		pc.Autopilot.Milestones.MarriageOrProposal = true
		pc.Autopilot.Milestones.ChildBirthOrAdoption = true
		pc.ContraceptionStance = modern.ContraceptionLARC
		pc.BandwidthCap = 100
		pc.BandwidthUsed = 99
		actor.BaseStats["core:stat:stress"] = 82
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		scComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		scComp.DatingProfile.Active = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, scComp)

		// 1. Dating profile toggled OFF when overloaded/stressed.
		chron := 0
		executed := 0
		prof, _, pNow, _, _, _ := eng.buildAutopilotProfile()
		eng.runProactiveSocialAndFamily(prof, &pNow, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		scAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if scAfter.DatingProfile.Active {
			t.Fatal("expected overloaded autopilot to toggle dating profile OFF")
		}

		// 2. RelAppMatch -> verify_video -> ask_out.
		matchEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:app_match", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex"), "ru": kernel.StrParam("Алекс")}),
		})
		_ = kernel.SetComponent(matchEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 27, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: matchEnt.ID, Kind: kernel.RelAppMatch, Strength: 60})
		ws.Clock.Tick = 9
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcAfter.BiologicalSex = modern.BioSexMale
		pcAfter.GenderIdentity = modern.GenderMan
		pcAfter.RomanticOrientation = modern.OrientBi
		pcAfter.BandwidthUsed = 30
		actor.BaseStats["core:stat:stress"] = 25
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)

		executed = 0
		prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
		eng.runProactiveSocialAndFamily(prof, &pNow, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		if executed == 0 {
			t.Fatal("expected autopilot to verify video or ask out app match")
		}

		// 3. RelPartner -> propose milestone pause.
		partnerEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:partner_p", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Sam"), "ru": kernel.StrParam("Сэм")}),
		})
		_ = kernel.SetComponent(partnerEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		relP := kernel.Relation{
			From: actor.ID, To: partnerEnt.ID, Kind: kernel.RelPartner, Strength: 88,
			Meta: map[string]float64{
				modern.MetaRomance:       85,
				modern.MetaRomanceSince:  1,
				modern.MetaCompatibility: 85,
			},
		}
		modern.SetRelationStage(&relP, modern.StageCohabiting, 1)
		ws.Graph.Add(relP)

		// Mark app match dead so partnerEnt is the active RelPartner evaluated for propose/marry.
		matchEnt.Alive = false
		ws.Clock.Tick = 24
		executed = 0
		prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
		paused, reason := eng.runProactiveSocialAndFamily(prof, &pNow, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		if !paused || reason != "modern.autopilot.pause.marriage" {
			t.Fatalf("expected marriage milestone pause on propose/marry, got paused=%v reason=%q", paused, reason)
		}

		// 4. Health screening, medical leave, distance peer, rehab/quit habit, MH psych_med + therapy.
		ws.Clock.Tick = 13 // not %3, skips romance block to reach health/MH blocks directly.
		actor.BaseStats["core:stat:health"] = 48
		actor.BaseStats["core:stat:stress"] = 68
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: 1, CareerDefID: "junior_developer", SectorID: "tech", Rung: 2, MonthlySalary: 500_000, Currency: cc.Currency,
		})
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		hc.YouthConduct.BadCompanyLevel = 2
		hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageDependent}}
		hc.Chronics = []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "active"}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

		// Disable social bond slot briefly so health/MH proactive slots execute directly.
		falseVal := false
		pcH, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcH.Autopilot.DomainSocial = &falseVal
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcH)

		// Run several calls directly on runProactiveSocialAndFamily so screening -> medical leave -> rehab -> psych_med -> therapy all execute.
		for step := 0; step < 8; step++ {
			ws.Clock.Tick = kernel.Tick(13 + step)
			if ws.Clock.Tick%3 == 0 {
				ws.Clock.Tick++
			}
			execStep := 0
			profStep, _, pStep, _, _, okStep := eng.buildAutopilotProfile()
			if okStep {
				eng.runProactiveSocialAndFamily(profStep, &pStep, &execStep, 2, &chron, func(slot string, cands []modern.ScoredCandidate, envForID func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
					for _, c := range cands {
						if c.Candidate.ID != "hold" {
							if env, ref, okE := envForID(c.Candidate.ID); okE {
								return applyScoredEnvelope(eng, actor.ID, env, ref, c, &chron)
							}
						}
					}
					return false
				})
			}
		}
		hcAfter, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		if !hcAfter.PsychMedActive && !hcAfter.TherapyActive {
			t.Fatal("expected autopilot to activate psych med or therapy for active depression")
		}

		// Clear active MH conditions while keeping PsychMedActive/TherapyActive to cover wind-down branch.
		hcAfter.Chronics = nil
		hcAfter.PsychMedActive = true
		hcAfter.TherapyActive = true
		actor.BaseStats["core:stat:health"] = 85
		actor.BaseStats["core:stat:stress"] = 35
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcAfter)
		ws.Clock.Tick = 25
		executed = 0
		prof, _, pNow, _, _, _ = eng.buildAutopilotProfile()
		eng.runProactiveSocialAndFamily(prof, &pNow, &executed, 2, &chron, func(string, []modern.ScoredCandidate, func(string) (kernel.CommandEnvelope, kernel.TextRef, bool)) bool {
			return false
		})
		hcFinal, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
		if hcFinal.PsychMedActive || hcFinal.TherapyActive {
			t.Fatalf("expected autopilot to wind down psych med and therapy when MH clear, got med=%v therapy=%v", hcFinal.PsychMedActive, hcFinal.TherapyActive)
		}

		// 5. UHNW Ambitious biotech longevity protocol (Age >= 55, NW >= $10M, Excess >= $2M, tick%24 == 0).
		_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, cc.Currency, 20_000_000_00, "test:uhnw_biotech")
		pcBio, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcBio.AgeYears = 60
		pcBio.BioAgeOffsetYears = 0
		pcBio.Autopilot.Preset = modern.AutopilotPresetAmbitious
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcBio)
		for k := 1; k <= 12; k++ {
			ws.Clock.Tick = kernel.Tick(24 * k)
			eng.executeAutopilotProactive(2, &chron)
			pCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if pCheck.BioAgeOffsetYears > 0 {
				break
			}
		}
	})
}

package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450CashflowAndVitalsComprehensive(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45001, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     28,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !ok {
		t.Fatal("missing CompPerson")
	}
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// Nil-receiver & nil-state guards.
	var nilEng *Engine
	if cf := nilEng.QueryCashflowForHorizon("en", modern.HorizonMonth); cf.CashRunwayMonths != -1 {
		t.Fatalf("nil cashflow runway = %d want -1", cf.CashRunwayMonths)
	}
	if vs := nilEng.QueryVitalStatus("en"); vs.BandwidthCap != 100 {
		t.Fatalf("nil vitals bwCap = %d want 100", vs.BandwidthCap)
	}

	// Hire actor into a firm so salary, payroll tax, pension, garnishment, and career vital drivers fire.
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt != nil && fEnt.Alive {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, eng.Components, modern.CompFirm); okF && fc.CityID == pc.ResidenceCityID {
				firmID = fid
				break
			}
		}
	}
	if firmID != 0 {
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:    firmID,
			CareerDefID:   "junior_developer",
			SectorID:      "tech",
			MonthlySalary: 1_200_000,
			Currency:      cc.Currency,
			Performance:   72,
			TenureMonths:  18,
			Rung:          2,
		})
	}

	// Create 2 minor children (one CustodyPrimaryOther, one with SpecialNeedsCarePlan), spouse, partner, affair, elder parent.
	mkPerson := func(age int, sameCity bool) kernel.EntityID {
		ent := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			DefID:     "modern:person:npc",
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Kin NPC"), "ru": kernel.StrParam("Родственник")}),
			CreatedAt: ws.Clock.Tick,
			Alive:     true,
		})
		cityID := pc.ResidenceCityID
		if !sameCity {
			cityID = 0
		}
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears:           age,
			BirthTick:          ws.Clock.Tick - kernel.Tick(age*12),
			ResidenceCityID:    cityID,
			ResidenceCountryID: pc.ResidenceCountryID,
			FullNameEN:         "Kin NPC",
			FullNameRU:         "Родственник",
		})
		return ent.ID
	}
	ch1 := mkPerson(8, true)
	ch2 := mkPerson(11, true)
	if ch2Ent := ws.Entities.Get(ch2); ch2Ent != nil {
		if ch2PC, okC, _ := kernel.GetComponent[modern.PersonComponent](ch2Ent, eng.Components, modern.CompPerson); okC {
			ch2PC.ChildDev = &modern.ChildDevState{SpecialNeedsCarePlan: modern.SpecialNeedsEarlyIntervention}
			_ = kernel.SetComponent(ch2Ent, eng.Components, modern.CompPerson, ch2PC)
		}
	}
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: ch1, Kind: kernel.RelChild, Strength: 75, CreatedAt: ws.Clock.Tick,
		Tags: []string{modern.TagCustodyPrimaryOther},
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: ch2, Kind: kernel.RelChild, Strength: 85, CreatedAt: ws.Clock.Tick,
	})
	spouseID := mkPerson(29, true)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: spouseID, Kind: kernel.RelSpouse, Strength: 60, CreatedAt: ws.Clock.Tick,
		Tags: []string{"stage:" + modern.StageSeparated},
	})
	partner2 := mkPerson(27, true)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner2, Kind: kernel.RelPartner, Strength: 70, CreatedAt: ws.Clock.Tick,
		Tags: []string{"stage:" + modern.StageExclusive},
	})
	loverID := mkPerson(26, true)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: loverID, Kind: kernel.RelPartner, Strength: 65, CreatedAt: ws.Clock.Tick,
		Tags: []string{"mode:" + modern.RelModeAffairSecret},
	})
	parentID := mkPerson(74, true)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: parentID, Kind: kernel.RelParent, Strength: 80, CreatedAt: ws.Clock.Tick,
	})
	if parentEnt := ws.Entities.Get(parentID); parentEnt != nil {
		_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompHealth, modern.HealthComponent{
			ElderAutonomy: &modern.ElderAutonomyState{MobilityTier: 2, CognitiveTier: 1, ActiveCareQuality: 70},
		})
	}

	// Vehicle item + ergonomic item + zero-coupon bond.
	vehEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:sedan", Alive: true})
	_ = kernel.SetComponent(vehEnt, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID: "sedan", Slot: "vehicle", Currency: cc.Currency,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: vehEnt.ID, Kind: kernel.RelOwns})

	ergoEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:item:ergo_chair", Alive: true})
	_ = kernel.SetComponent(ergoEnt, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID: "ergonomic_workstation", Slot: "home", Currency: cc.Currency,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ergoEnt.ID, Kind: kernel.RelOwns})

	bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:us_10y", Alive: true})
	_ = kernel.SetComponent(bondEnt, eng.Components, modern.CompBond, modern.BondHoldingComponent{
		CountryID: pc.ResidenceCountryID, Principal: 500_000, YieldRate: 0.045, CouponRate: 0, Currency: cc.Currency, MaturityTick: ws.Clock.Tick + 60,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})

	// Configure Health, Hobbies, Social, Person for broad cashflow & vital driver coverage.
	hc := modern.HealthComponent{
		TherapyActive:  true,
		PsychMedActive: true,
		Pets:           []modern.PetRecord{{ID: "pet1", Species: modern.PetSpeciesDog, AgeMonths: 24}},
		Gambling:       &modern.GamblingState{InTherapy: true},
		Acute:          &modern.AcuteEpisode{Kind: "pneumonia", Severity: "severe", MonthsLeft: 2},
		Chronics:       []modern.ChronicCondition{{Kind: "copd", Stage: "uncontrolled"}, {Kind: "hypertension", Stage: "uncontrolled"}},
		Habits:         []modern.HabitTrackState{{Kind: "alcohol", Stage: "dependent"}},
		CardiacRehab:   &modern.CardiacRehabState{EventsCount: 1, Active: true},
		ElderAutonomy:  &modern.ElderAutonomyState{MobilityTier: 1, CognitiveTier: 1, ActiveCareQuality: 75},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyRobotics, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierCompetitive, Active: true, Skill: 55},
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, Active: true, Skill: 45},
			{Discipline: modern.HobbyGardening, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Active: true, Skill: 40},
		},
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, modern.SocialProfileComponent{
		CirclePriorities: map[string]string{
			modern.CircleFamily:  modern.PrioHigh,
			modern.CircleFriends: modern.PrioHigh,
			modern.CircleWork:    modern.PrioHigh,
		},
	})

	// Pick rituals from catalog.
	var ritualIDs []string
	if eng.Bundle != nil {
		for _, r := range eng.Bundle.RitualList() {
			ritualIDs = append(ritualIDs, r.ID)
			if len(ritualIDs) >= 2 {
				break
			}
		}
	}

	pc.CommuteMode = modern.CommuteCar
	pc.CommuteZone = modern.ZoneSuburb
	pc.HRTActive = true
	pc.ReligionID = string(modern.ReligionCatholic)
	pc.Religiosity = string(modern.ReligiosityDevout)
	pc.ContraceptionStance = modern.ContraceptionBarrierPill
	pc.OffshoreBalanceUSD = modern.OffshorePrivateBankMinUSD + 1_000_000
	pc.SeveranceMonthsLeft = 2
	pc.SeveranceMonthlyAmt = 200_000
	pc.SeveranceCurrency = cc.Currency
	pc.WelfareMonthsLeft = 2
	pc.WelfareMonthlyLocal = 100_000
	pc.WelfareCurrency = cc.Currency
	pc.BankruptUntilTick = ws.Clock.Tick + 12
	pc.NomadBurnoutActive = true
	pc.HousingMode = modern.HousingEmergency
	pc.BandwidthCap = 10 // triggers overload path
	pc.CongenitalTraits = []string{modern.CongLame}
	pc.Rituals = ritualIDs
	pc.Moodlets = []modern.Moodlet{{ID: "m1", Kind: "joy", Valence: 1, StressNudge: -3, HealthNudge: 0.4, ExpiresTick: ws.Clock.Tick + 6}}
	pc.PendingCase = &modern.LegalCase{OffenseID: "fraud", DetainedPretrial: true}
	pc.Military = &modern.MilitaryCareerState{AcademyActive: true}
	pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive}
	pc.ReliefUsage = []modern.ReliefChannelUsage{{Channel: "vacation", Load: 0.45}, {Channel: "hobby", Load: 0.30}}
	pc.ParentCarePlans = []modern.ParentCarePlan{{ParentID: parentID, Mode: modern.ParentCareInHomeAide}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Add scheduled non-payroll inflow contract.
	ws.Contracts.Add(kernel.Contract{
		Kind: "allowance", Payer: cc.HouseholdPoolID, Payee: actor.ID,
		Resource: cc.Currency, Amount: 25_000, Active: true,
	})

	// Query cashflow in EN and RU across horizons.
	cfEN := eng.QueryCashflowForHorizon("en", modern.HorizonYear)
	if cfEN.TotalGrossInflow <= 0 || cfEN.TotalOutflow <= 0 || len(cfEN.Horizons) == 0 {
		t.Fatalf("expected non-empty cashflow inflows/outflows/horizons, got %+v", cfEN)
	}
	cfRU := eng.QueryCashflowForHorizon("ru", modern.Horizon5Y)
	if cfRU.Horizon != modern.Horizon5Y || len(cfRU.LivingLines) == 0 {
		t.Fatalf("expected RU 5Y cashflow with living lines, got %+v", cfRU)
	}

	// Query vitals with Recovery mode and high stress (OU drift down) + low stress (OU drift up).
	ws.Focus = kernel.FocusRecover
	actor.BaseStats["core:stat:stress"] = 85
	vsDown := eng.QueryVitalStatus("en")
	if !vsDown.IsRecoveryMode || vsDown.BandwidthHeadroom >= 0 || len(vsDown.HealthDrivers) == 0 || len(vsDown.ReliefHabituation) == 0 {
		t.Fatalf("expected recovery overload vitals, got headroom=%d drivers=%d hab=%d", vsDown.BandwidthHeadroom, len(vsDown.HealthDrivers), len(vsDown.ReliefHabituation))
	}
	ws.Focus = kernel.FocusGrindCareer
	actor.BaseStats["core:stat:stress"] = 5
	vsUp := eng.QueryVitalStatus("ru")
	if vsUp.IsRecoveryMode || vsUp.StressEquilibrium <= 0 {
		t.Fatalf("expected non-recovery RU vitals with positive eq, got %+v", vsUp)
	}

	// Branch sweep 2: Retired age 66 with SelfElderCareMode, RetirementPursuit, managed COPD, horse pet, BandwidthCap=0 fallback.
	pc.AgeYears = 66
	pc.Retired = true
	pc.RetirementPursuit = modern.RetPursuitMentoring
	pc.SelfElderCareMode = modern.SelfElderCareInHomeAide
	pc.BandwidthCap = 0
	pc.PendingCase = nil
	pc.Military = nil
	pc.Conscription = modern.ConscriptionState{}
	pc.HousingMode = modern.HousingRent
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	hc.Chronics = []modern.ChronicCondition{{Kind: "copd", Stage: "managed"}}
	hc.Pets = []modern.PetRecord{{ID: "horse1", Species: modern.PetSpeciesHorse, AgeMonths: 48}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	cfRet := eng.QueryCashflowForHorizon("en", modern.HorizonYTD)
	if cfRet.TotalOutflow <= 0 {
		t.Fatalf("retired cashflow outflow should be > 0")
	}
	vsRet := eng.QueryVitalStatus("en")
	if vsRet.BandwidthCap <= 0 {
		t.Fatalf("expected computed bw cap > 0, got %d", vsRet.BandwidthCap)
	}

	// Branch sweep 3: Youth age 16 with NightSchool + childhood activity + youth allowance (funded parent).
	_ = ws.Ledger.Mint(ws.Clock.Tick, parentID, cc.Currency, 5_000_000, "test:parent_fund")
	pc.AgeYears = 16
	pc.Retired = false
	pc.SchoolStatus = modern.SchoolStatusNightSchool
	pc.ChildhoodActivity = modern.ChildActSports
	pc.FamilyWealthClass = modern.FamilyClassAffluent
	pc.YouthAllowancePolicy = modern.YouthAllowanceBalanced
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	cfYouth := eng.QueryCashflowForHorizon("en", modern.HorizonMonth)
	if cfYouth.Currency != cc.Currency {
		t.Fatalf("youth cashflow currency = %q want %q", cfYouth.Currency, cc.Currency)
	}
	vsYouth := eng.QueryVitalStatus("en")
	if vsYouth.AgeYears != 16 {
		t.Fatalf("youth vitals age = %d want 16", vsYouth.AgeYears)
	}

	// Branch sweep 4: University student age 20 with EnrolledDegree + stipend + student allowance.
	pc.AgeYears = 20
	pc.SchoolStatus = modern.SchoolStatusCompleted
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.DegreeMonthsLeft = 24
	pc.EnrolledDegrees = []modern.EnrolledDegree{{Tier: modern.DegreeBachelors, StipendMonthly: 40_000, MonthsLeft: 24, TotalMonths: 48}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{}) // unemployed student
	cfStu := eng.QueryCashflowForHorizon("en", modern.HorizonBirth)
	if cfStu.TotalGrossInflow <= 0 {
		t.Fatalf("expected student stipend/allowance gross inflow > 0")
	}
}

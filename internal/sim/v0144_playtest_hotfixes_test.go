package sim_test

import (
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/statsdb"
	"worldline/internal/systems/household"
)

func TestV0144PlaytestHotfixesSimContracts(t *testing.T) {
	t.Parallel()

	// 1. PT-003: explicit Standard prenatal prep while already Standard blocks instead of silently upgrading to Comprehensive.
	engPrenatal, err := sim.NewPlayableModernEngine(14401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 20_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine prenatal: %v", err)
	}
	wsP := engPrenatal.State
	actP := wsP.Entities.Get(wsP.ActiveActorID)
	pcP, _, _ := kernel.GetComponent[modern.PersonComponent](actP, engPrenatal.Components, modern.CompPerson)
	pcP.PregnancyMonthsLeft = 6
	pcP.PregnancyFetusCount = 1
	pcP.PrenatalPrepTier = modern.PrenatalPrepStandard
	_ = kernel.SetComponent(actP, engPrenatal.Components, modern.CompPerson, pcP)

	rawStd, _ := sim.MarshalPayload(sim.FamilyPlanPayload{Kind: "set_prenatal_prep", PrepTier: modern.PrenatalPrepStandard})
	if prevSame := engPrenatal.Preview("en", kernel.CommandEnvelope{Type: sim.CmdFamilyPlan, Payload: rawStd}); prevSame.Valid {
		t.Fatalf("expected explicit set_prenatal_prep=standard while already Standard to be blocked, got valid preview %+v", prevSame)
	}
	fpOv := engPrenatal.QueryFamilyPlanOverview("en")
	if !fpOv.CanUpgradePrenatal || fpOv.PrenatalCostText == "" {
		t.Fatalf("expected CanUpgradePrenatal=true with upgrade cost from Standard -> Comprehensive, got %+v", fpOv)
	}

	// 2. PT-004: unknown/peer CareerDefID renders sector/specialist role instead of raw internal ID.
	wsP.Graph.Add(kernel.Relation{
		From: actP.ID, To: actP.ID, Kind: kernel.RelColleague, Strength: 60, CreatedAt: wsP.Clock.Tick,
	})
	peer := wsP.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:peer", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Kim"), "ru": kernel.StrParam("Алекс Ким")}),
	})
	firm := wsP.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(peer, engPrenatal.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Alex Kim", FullNameRU: "Алекс Ким", AgeYears: 29, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
	})
	_ = kernel.SetComponent(peer, engPrenatal.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firm.ID, CareerDefID: "peer_role", SectorID: "finance", Rung: 2,
	})
	wsP.Graph.Add(kernel.Relation{From: actP.ID, To: peer.ID, Kind: kernel.RelColleague, Symmetric: true, Strength: 60, CreatedAt: wsP.Clock.Tick})
	socP := engPrenatal.QuerySocial("en")
	for _, c := range socP.Contacts {
		if c.PersonID == peer.ID && (strings.Contains(c.OccupationText, "peer_role") || c.OccupationText == "") {
			t.Fatalf("expected localized fallback occupation instead of peer_role, got %q", c.OccupationText)
		}
	}

	// 3. PT-005 & PT-009: opposite-sex marriage in shared_family (USA) aligns surname; adoption inherits adoptive surname + coparent_id.
	spouse := wsP.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Daniel Mercer"), "ru": kernel.StrParam("Дэниел Мерсер")}),
	})
	_ = kernel.SetComponent(spouse, engPrenatal.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Daniel Mercer", FullNameRU: "Дэниел Мерсер", AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		ResidenceCountryID: pcP.ResidenceCountryID, ResidenceCityID: pcP.ResidenceCityID,
	})
	wsP.Graph.Add(kernel.Relation{
		From: actP.ID, To: spouse.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 88,
		Tags: []string{modern.StageEngaged}, CreatedAt: wsP.Clock.Tick,
	})
	marryRaw, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: spouse.ID})
	if _, err := engPrenatal.Apply(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: marryRaw}); err != nil {
		t.Fatalf("CmdMarry: %v", err)
	}
	actAfterM, _, _ := kernel.GetComponent[modern.PersonComponent](actP, engPrenatal.Components, modern.CompPerson)
	if statsdb.ExtractSurname(actAfterM.FullNameEN) != "Mercer" {
		t.Fatalf("expected female spouse in USA shared_family norm to adopt surname Mercer, got %q", actAfterM.FullNameEN)
	}

	// Joint adoption welcome_child_home inherits surname + coparent_id -> QuerySocial exposes CoParentName.
	socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actP, engPrenatal.Components, modern.CompSocial)
	socComp.ActiveAdoption = &modern.AdoptionState{
		Bracket: modern.AdoptBracketInfant, MatchPending: true, PartnerID: spouse.ID, Currency: "usd",
	}
	_ = kernel.SetComponent(actP, engPrenatal.Components, modern.CompSocial, socComp)
	wsP.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_adopt_test", StoryletID: modern.StoryletFamilyAdoptionMatch, Tick: wsP.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer),
		Choices: []kernel.InterruptChoice{{ID: "welcome_child_home"}},
	})
	adoptRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_adopt_test", ChoiceID: "welcome_child_home"})
	if _, err := engPrenatal.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: adoptRaw}); err != nil {
		t.Fatalf("resolve adoption: %v", err)
	}
	socAfterAdopt := engPrenatal.QuerySocial("en")
	foundAdopted := false
	for _, c := range socAfterAdopt.Contacts {
		if c.Relation == kernel.RelChild {
			foundAdopted = true
			if statsdb.ExtractSurname(c.Name) != "Mercer" {
				t.Fatalf("expected adopted child to inherit Mercer surname, got %q", c.Name)
			}
			if c.CoParentName != "Daniel Mercer" {
				t.Fatalf("expected CoParentName=Daniel Mercer on adopted child, got %q", c.CoParentName)
			}
		}
	}
	if !foundAdopted {
		t.Fatal("expected adopted child contact in QuerySocial")
	}

	// 4. PT-010: non-romantic sibling/peer same-sex-free guard: sibling never displays Partner HostLawChip even if same-sex.
	sib := wsP.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Nina Mercer")})})
	_ = kernel.SetComponent(sib, engPrenatal.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Nina Mercer", AgeYears: 24, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	wsP.Graph.Add(kernel.Relation{From: actP.ID, To: sib.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 70, CreatedAt: wsP.Clock.Tick})
	for _, c := range engPrenatal.QuerySocial("en").Contacts {
		if c.PersonID == sib.ID && c.HostLawChip != "" {
			t.Fatalf("expected empty HostLawChip on RelSibling, got %q", c.HostLawChip)
		}
	}

	// 5. PT-014 & PT-020 & PT-021: Clean-living character hides quit/rehab actions; CmdApplyJob base=0; retired passive income shows in MonthlyPassiveIncomeLocal.
	hub := engPrenatal.QueryActionsHub("en", sim.ActionHubContext{})
	for _, cat := range hub.Categories {
		for _, a := range cat.Actions {
			if strings.HasPrefix(a.ID, "wellness:quit_") || a.ID == "wellness:rehab_outpatient" {
				t.Fatalf("expected clean-living actor to hide %q in ActionsHub", a.ID)
			}
		}
	}
	jobRaw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "retail_associate", TargetCityID: pcP.ResidenceCityID, RemoteTier: modern.RemoteOnsite})
	if dur := engPrenatal.CommandDurationMonths(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: jobRaw}); dur != 0 {
		t.Fatalf("expected standard CmdApplyJob to have 0m duration (immediate), got %d", dur)
	}

	// Add an investment rental property -> retired/unemployed actor sees non-zero MonthlyPassiveIncomeLocal on HUD & Character.
	rentProp := wsP.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(rentProp, engPrenatal.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pcP.ResidenceCityID, Currency: "usd", PurchasePrice: 40_000_000, CurrentValue: 40_000_000, IsPrimary: false, ManagedByAgency: true,
	})
	wsP.Graph.Add(kernel.Relation{From: actP.ID, To: rentProp.ID, Kind: kernel.RelOwns, CreatedAt: wsP.Clock.Tick})
	if hud := engPrenatal.QueryHUD("en", "main"); hud.MonthlyPassiveIncomeLocal <= 0 {
		t.Fatalf("expected non-zero MonthlyPassiveIncomeLocal from rental property, got %d", hud.MonthlyPassiveIncomeLocal)
	}
	if ch := engPrenatal.QueryCharacter("en"); ch.MonthlyPassiveIncomeLocal <= 0 {
		t.Fatalf("expected non-zero CharacterView.MonthlyPassiveIncomeLocal, got %d", ch.MonthlyPassiveIncomeLocal)
	}

	// 6. PT-006: Bereavement interrupt populates TargetID, Name, Relation, Age.
	parent := wsP.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Mercer"), "ru": kernel.StrParam("Елена Мерсер")})})
	_ = kernel.SetComponent(parent, engPrenatal.Components, modern.CompPerson, modern.PersonComponent{FullNameEN: "Elena Mercer", FullNameRU: "Елена Мерсер", AgeYears: 68})
	wsP.Graph.Add(kernel.Relation{From: actP.ID, To: parent.ID, Kind: kernel.RelParent, Tags: []string{"mother"}, Strength: 85, CreatedAt: wsP.Clock.Tick})
	wsP.PendingInterrupts = nil
	if hErr := household.HandlePersonDied(&kernel.TickContext{State: wsP, Bus: kernel.NewEventBus(), Components: engPrenatal.Components}, kernel.Event{
		Type: modern.EventPersonDied, Payload: modern.PersonDiedPayload{PersonID: parent.ID, AgeYears: 68},
	}); hErr != nil {
		t.Fatalf("HandlePersonDied: %v", hErr)
	}
	if len(wsP.PendingInterrupts) == 0 || wsP.PendingInterrupts[0].TargetID != parent.ID {
		t.Fatalf("expected bereavement interrupt with TargetID=%d, got %+v", parent.ID, wsP.PendingInterrupts)
	}
	if _, okName := wsP.PendingInterrupts[0].Body.Params["Name"]; !okName {
		t.Fatalf("expected Name param on bereavement Body, got %+v", wsP.PendingInterrupts[0].Body.Params)
	}

	// 7. PT-017: Failed resist_craving sets non-empty ConsumeNotice(lang).
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actP, engPrenatal.Components, modern.CompHealth)
	hc.Habits = []modern.HabitTrackState{{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 1, ExposureMonths: 30}}
	_ = kernel.SetComponent(actP, engPrenatal.Components, modern.CompHealth, hc)
	actP.BaseStats["core:stat:stress"] = 95
	wsP.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "intr_crav_notice", StoryletID: modern.StoryletHabitCravingAlcohol, Tick: wsP.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "resist_craving"}, {ID: "give_in_lapse"}},
	}}
	cravRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_crav_notice", ChoiceID: "resist_craving"})
	if _, err := engPrenatal.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: cravRaw}); err != nil {
		t.Fatalf("resolve craving: %v", err)
	}
	if notice := engPrenatal.ConsumeNotice("en"); notice == "" {
		t.Fatal("expected non-empty ConsumeNotice after resolving resist_craving")
	}
	if second := engPrenatal.ConsumeNotice("en"); second != "" {
		t.Fatalf("expected ConsumeNotice cleared after read, got %q", second)
	}
}

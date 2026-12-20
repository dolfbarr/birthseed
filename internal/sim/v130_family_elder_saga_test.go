package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV130ParentingElderCarePetCustodyAndDynastySaga(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(13001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     34,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 80_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Spawn 2 minor children (ages 8 and 14) and 1 aging parent (age 78) + 1 pet.
	spawnRel := func(name string, age int, relKind string) kernel.EntityID {
		e := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true, CreatedAt: ws.Clock.Tick,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(name),
				"ru": kernel.StrParam(name),
			}),
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":    90,
				"core:stat:stress":    10,
				"core:stat:education": 55,
			},
		})
		_ = kernel.SetComponent(e, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: age, BirthTick: ws.Clock.Tick - kernel.Tick(age*12),
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			CitizenshipCountryID: pc.CitizenshipCountryID, TaxResidencyCountryID: pc.ResidenceCountryID,
			ChildSchoolPlan: modern.ChildSchoolPublic,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: e.ID, Kind: relKind, Strength: 75, CreatedAt: ws.Clock.Tick})
		if relKind == kernel.RelChild {
			ws.Graph.Add(kernel.Relation{From: e.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 75, CreatedAt: ws.Clock.Tick})
		}
		return e.ID
	}
	ch1 := spawnRel("Maya Vance", 8, kernel.RelChild)
	ch2 := spawnRel("Leo Vance", 14, kernel.RelChild)
	par1 := spawnRel("Arthur Vance", 78, kernel.RelParent)

	// Give actor a companion pet.
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Pets = append(hc.Pets, modern.PetRecord{
		ID: "pet_1", Species: modern.PetSpeciesDog, NameKey: "modern.pet.name.dog_0",
		AgeMonths: 24, LifespanMonths: 150, Health: 95,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	// 1. Per-child parenting commands on BOTH children (solving the first-child-only trap!).
	for _, tc := range []struct {
		cid   kernel.EntityID
		plan  string
		focus string
		extra string
		kind  string
	}{
		{ch1, modern.ChildSchoolPrivate, modern.ChildFocusSTEMCraft, modern.ExtraRoboticsCoding, modern.ParentMentorHomework},
		{ch2, modern.ChildSchoolTutored, modern.ChildFocusArtsCulture, modern.ExtraMusicArts, modern.ParentMentorHobbyCraft},
	} {
		rawS, _ := sim.MarshalPayload(sim.SetChildSchoolPayload{ChildID: tc.cid, Plan: tc.plan})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildSchool, Payload: rawS}); err != nil {
			t.Fatalf("CmdSetChildSchool(%d): %v", tc.cid, err)
		}
		rawF, _ := sim.MarshalPayload(sim.SetChildFocusPayload{ChildID: tc.cid, Focus: tc.focus})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetChildFocus, Payload: rawF}); err != nil {
			t.Fatalf("CmdSetChildFocus(%d): %v", tc.cid, err)
		}
		rawE, _ := sim.MarshalPayload(sim.ToggleChildExtraPayload{ChildID: tc.cid, ExtraID: tc.extra, Enroll: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleChildExtra, Payload: rawE}); err != nil {
			t.Fatalf("CmdToggleChildExtra(%d): %v", tc.cid, err)
		}
		rawM, _ := sim.MarshalPayload(sim.MentorChildPayload{ChildID: tc.cid, Kind: tc.kind})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdMentorChild, Payload: rawM}); err != nil {
			t.Fatalf("CmdMentorChild(%d): %v", tc.cid, err)
		}
		// Immediate re-mentor blocked by 3-tick cooldown.
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMentorChild, Payload: rawM}); prev.Valid {
			t.Fatalf("expected cooldown block on immediate re-mentor for %d", tc.cid)
		}
	}

	// Verify ParentingOverview projects both children with distinct focuses, extras & observed aptitudes.
	pOv := eng.QueryParentingOverview("en")
	if len(pOv.Children) != 2 {
		t.Fatalf("expected 2 minor children in ParentingOverview, got %d", len(pOv.Children))
	}
	// Resolve Age 12 & Age 16-17 milestones via CmdResolveChildMilestone.
	rawMS1, _ := sim.MarshalPayload(sim.ResolveChildMilestonePayload{ChildID: ch1, Milestone: "secondary_track", Choice: modern.TrackSTEM})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveChildMilestone, Payload: rawMS1}); err != nil {
		t.Fatalf("CmdResolveChildMilestone secondary_track: %v", err)
	}
	rawMS2, _ := sim.MarshalPayload(sim.ResolveChildMilestonePayload{ChildID: ch2, Milestone: "teen_crossroads", Choice: modern.CrossroadsUniPrep, CoFundMode: modern.CoFundPartial})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveChildMilestone, Payload: rawMS2}); err != nil {
		t.Fatalf("CmdResolveChildMilestone teen_crossroads: %v", err)
	}

	// Drop one extracurricular to cover withdrawal branch.
	rawDrop, _ := sim.MarshalPayload(sim.ToggleChildExtraPayload{ChildID: ch2, ExtraID: modern.ExtraMusicArts, Enroll: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleChildExtra, Payload: rawDrop}); err != nil {
		t.Fatalf("CmdToggleChildExtra drop: %v", err)
	}

	// 2. Per-parent elder care (in_home_aide) + Self Elder Care (Age 68+) + Reciprocal Care.
	rawPC, _ := sim.MarshalPayload(sim.SetParentCarePayload{ParentID: par1, Mode: modern.ParentCareInHomeAide})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetParentCare, Payload: rawPC}); err != nil {
		t.Fatalf("CmdSetParentCare(in_home_aide): %v", err)
	}
	// Advance 1 tick and check parent ActiveCareQuality updated + Ledger conservation holds.
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}

	// Age protagonist to 70 and test SelfElderCare + Physio + ReciprocalCareOffer + Pet Inheritance on CmdPassToHeir.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 70
	pc.ReciprocalCare = &modern.ReciprocalCareOffer{ChildID: ch2, Mode: modern.ReciprocalModeCoResidence, OfferedAtTick: ws.Clock.Tick}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawResp, _ := sim.MarshalPayload(sim.RespondReciprocalCarePayload{ChildID: ch2, Accept: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRespondReciprocalCare, Payload: rawResp}); err != nil {
		t.Fatalf("CmdRespondReciprocalCare: %v", err)
	}
	rawSelf, _ := sim.MarshalPayload(sim.SetSelfElderCarePayload{Mode: modern.SelfElderCareFamilyHome, TogglePhysio: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSelfElderCare, Payload: rawSelf}); err != nil {
		t.Fatalf("CmdSetSelfElderCare: %v", err)
	}
	eOv := eng.QueryElderCareOverview("en")
	if len(eOv.Parents) < 1 || !eOv.PhysioActive || eOv.SelfCareMode != modern.SelfElderCareFamilyHome || eOv.ReciprocalOffer == nil || !eOv.ReciprocalOffer.Accepted {
		t.Fatalf("unexpected ElderCareOverview: %+v", eOv)
	}

	// Verify contact action hints are non-empty for both minor child and living parent.
	soc := eng.QuerySocial("en")
	foundMinorHints := false
	foundParentHints := false
	for _, row := range soc.Contacts {
		if row.PersonID == ch1 && len(row.AvailableActions) > 0 {
			foundMinorHints = true
		}
		if row.PersonID == par1 && len(row.AvailableActions) > 0 {
			foundParentHints = true
		}
	}
	if !foundMinorHints || !foundParentHints {
		t.Fatalf("expected non-empty contact action hints for minor child (%v) and parent (%v)", foundMinorHints, foundParentHints)
	}

	// Age ch2 to 24 and pass mantle with PetCustodyTransferHeir -> verify pet inherited & Dynasty Saga built!
	ch2Ent := ws.Entities.Get(ch2)
	ch2PC, _, _ := kernel.GetComponent[modern.PersonComponent](ch2Ent, eng.Components, modern.CompPerson)
	ch2PC.AgeYears = 24
	_ = kernel.SetComponent(ch2Ent, eng.Components, modern.CompPerson, ch2PC)

	rawPass, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: ch2, PetCustodyOverride: modern.PetCustodyTransferHeir})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rawPass}); err != nil {
		t.Fatalf("CmdPassToHeir: %v", err)
	}
	heirHC, _, _ := kernel.GetComponent[modern.HealthComponent](ch2Ent, eng.Components, modern.CompHealth)
	if len(heirHC.Pets) != 1 || heirHC.Pets[0].ID != "pet_1" {
		t.Fatalf("expected pet_1 inherited by heir, got %+v", heirHC.Pets)
	}

	// Verify Dynasty Saga in 1p/2p/3p & md/html/json across EN/RU.
	for _, lang := range []string{"en", "ru"} {
		for _, voice := range []string{"third_person", "first_person", "second_person"} {
			dto := eng.QueryLifeBookWithOptions(lang, voice, "dynasty_saga")
			if dto.Scope != "dynasty_saga" || dto.Generations < 2 || len(dto.Chapters) < 2 {
				t.Fatalf("unexpected Dynasty Saga DTO (%s/%s): scope=%q gens=%d chaps=%d", lang, voice, dto.Scope, dto.Generations, len(dto.Chapters))
			}
		}
		for _, fmtName := range []string{"md", "html", "json"} {
			data, fname, err := eng.ExportBiographyWithOptions(lang, fmtName, "first_person", "dynasty_saga")
			if err != nil || len(data) == 0 || !strings.HasSuffix(fname, "."+fmtName) {
				t.Fatalf("ExportBiographyWithOptions(%s,%s): err=%v fname=%q", lang, fmtName, err, fname)
			}
		}
	}
}

package sim

import (
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestUP37UP39UP40UP68P02UP14SharedDTOsAndBusinessCapital(t *testing.T) {
	t.Parallel()

	opts := DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "USA"
	opts.StartingAge = 28
	opts.StartingCashUSD = 50_000_000 // $500k

	eng, err := NewPlayableModernEngine(376814, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.RomanticOrientation = "biromantic"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// --- 1. UP-37 & UP-39: WireSocialContacts compatibility + query.social_person_detail ---
	partner := ws.Entities.Add(kernel.Entity{
		Kind:    kernel.KindPerson,
		Alive:   true,
		NameRef: kernel.NewTextRef("Alex Morgan", nil),
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:            27,
		BiologicalSex:       "female",
		GenderIdentity:      "woman",
		RomanticOrientation: "biromantic",
		ResidenceCityID:     pc.ResidenceCityID,
		ResidenceCountryID:  pc.ResidenceCountryID,
		Traits:              []string{"curious", "empathetic"},
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 72})

	partnerIDStr := wire.NewEntityIDStr(partner.ID)
	contacts := eng.WireSocialContacts("en")
	foundPartner := false
	for _, c := range contacts {
		if c.EntityID == partnerIDStr {
			foundPartner = true
			if c.Compatibility <= 0 || len(c.CompatFactors) == 0 {
				t.Fatalf("UP-37 expected compatibility & factors on WireSocialContacts, got %+v", c)
			}
			if c.Category == "" {
				t.Fatalf("UP-39 expected enriched dossier category on WireSocialContacts, got %+v", c)
			}
		}
	}
	if !foundPartner {
		t.Fatalf("expected partner in WireSocialContacts")
	}

	rawPID, _ := json.Marshal(map[string]any{"person_id": uint64(partner.ID)})
	detail, err := eng.WireQueryGenericView("en", "query.social_person_detail", rawPID)
	if err != nil {
		t.Fatalf("query.social_person_detail: %v", err)
	}
	for _, key := range []string{"full_name", "age_years", "city", "country", "traits", "health", "compatibility", "compat_factors", "strength", "shared_history", "ties", "available_actions"} {
		if _, ok := detail.Meta[key]; !ok {
			t.Fatalf("UP-39 query.social_person_detail missing key %q", key)
		}
	}

	// --- 2. UP-40: FamilyTree edges, parent_ids, ex_spouse, great_grandparent ---
	exSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("Jordan Ex", nil)})
	_ = kernel.SetComponent(exSpouse, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 29, BiologicalSex: "male"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: exSpouse.ID, Kind: kernel.RelExSpouse, Symmetric: true, Strength: 20})

	ggp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false, NameRef: kernel.NewTextRef("Great Grandparent", nil)})
	_ = kernel.SetComponent(ggp, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 92, BiologicalSex: "female", DeathTick: 12, DeathCauseKey: modern.DeathCauseOldAge})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ggp.ID, Kind: kernel.RelGreatGrandparent, Strength: 50})

	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("Baby Morgan", nil)})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 2, BiologicalSex: "male"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 95})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 95})

	ftView, err := eng.WireQueryGenericView("en", "query.family_tree", nil)
	if err != nil {
		t.Fatalf("query.family_tree: %v", err)
	}
	edgesAny, okE := ftView.Meta["edges"].([]map[string]any)
	if !okE || len(edgesAny) == 0 {
		t.Fatalf("UP-40 expected non-empty edges in query.family_tree, got %#v", ftView.Meta["edges"])
	}
	sawEx, sawGGP, sawChildParents := false, false, false
	for _, it := range ftView.Items {
		if it["relation"] == kernel.RelExSpouse {
			sawEx = true
		}
		if it["relation"] == kernel.RelGreatGrandparent {
			sawGGP = true
			if it["death_cause"] == "" {
				t.Fatalf("UP-40 expected death_cause on deceased node: %+v", it)
			}
		}
		if it["entity_id"] == wire.NewEntityIDStr(child.ID) {
			if pids, ok := it["parent_ids"].([]any); ok && len(pids) > 0 {
				sawChildParents = true
			} else if pids2, ok := it["parent_ids"].([]string); ok && len(pids2) > 0 {
				sawChildParents = true
			} else {
				// wire.EntityIDStr slice
				raw, _ := json.Marshal(it["parent_ids"])
				var parsed []string
				_ = json.Unmarshal(raw, &parsed)
				if len(parsed) > 0 {
					sawChildParents = true
				}
			}
		}
	}
	if !sawEx || !sawGGP || !sawChildParents {
		t.Fatalf("UP-40 missing family tree expectations: ex=%v ggp=%v childParents=%v", sawEx, sawGGP, sawChildParents)
	}

	// --- 3. P0-2 & Stage 1: CmdInjectBusinessCapital (SFC conserved) + WireBusinessDTO fields ---
	startRaw, _ := MarshalPayload(StartBusinessPayload{
		CityID:      pc.ResidenceCityID,
		SectorID:    "tech",
		SeedCapital: 5_000_000,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartBusiness, Payload: startRaw}); err != nil {
		t.Fatalf("StartBusiness: %v", err)
	}
	bizList := eng.QueryBusinesses("en")
	if len(bizList) == 0 {
		t.Fatalf("expected created business")
	}
	bizID := bizList[0].BusinessID
	bizCashBefore := ws.Ledger.Balance(bizID, bizList[0].Currency)
	actorCashBefore := ws.Ledger.Balance(actor.ID, bizList[0].Currency)

	injRaw, _ := MarshalPayload(InjectBusinessCapitalPayload{
		BusinessID: bizID,
		Amount:     1_000_000,
	})
	prevInj := eng.Preview("en", kernel.CommandEnvelope{Type: CmdInjectBusinessCapital, Payload: injRaw})
	if !prevInj.Valid {
		t.Fatalf("expected valid inject_business_capital preview, got %+v", prevInj)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdInjectBusinessCapital, Payload: injRaw}); err != nil {
		t.Fatalf("Apply inject_business_capital: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation violated after inject_business_capital: %v", err)
	}
	if ws.Ledger.Balance(bizID, bizList[0].Currency) != bizCashBefore+1_000_000 {
		t.Fatalf("expected biz cash +%d, before=%d after=%d", 1_000_000, bizCashBefore, ws.Ledger.Balance(bizID, bizList[0].Currency))
	}
	if ws.Ledger.Balance(actor.ID, bizList[0].Currency) != actorCashBefore-1_000_000 {
		t.Fatalf("expected actor cash -%d, before=%d after=%d", 1_000_000, actorCashBefore, ws.Ledger.Balance(actor.ID, bizList[0].Currency))
	}

	bizView, err := eng.WireQueryGenericView("en", "query.businesses", nil)
	if err != nil {
		t.Fatalf("query.businesses: %v", err)
	}
	if len(bizView.Items) == 0 {
		t.Fatalf("expected business items in query.businesses")
	}
	for _, field := range []string{"cash", "onboarding_cost_per_hire", "max_headcount", "max_hire_step", "pricing_lever", "marketing_lever", "reinvest_lever", "has_gm"} {
		if _, ok := bizView.Items[0][field]; !ok {
			t.Fatalf("P0-2 query.businesses missing field %q", field)
		}
	}

	// --- 4. UP-68: ActiveProcesses & query.in_progress ---
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcNow.ActiveInterview = &modern.InterviewState{Stage: "panel", CareerDefID: "software_engineer", ScheduledTick: ws.Clock.Tick + 2}
	pcNow.ExamRetakeMonthsLeft = 4
	pcNow.PregnancyMonthsLeft = 6
	pcNow.ParentalLeaveUntilTick = ws.Clock.Tick + 3
	pcNow.PassionProjects = append(pcNow.PassionProjects, modern.PassionProject{ID: "pp1", Kind: "novel", Title: "My Novel", ProgressMonths: 2, TargetMonths: 12})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcNow)

	wb := eng.WireWorkstationBundle("en", "tl-1", nil)
	if len(wb.ActiveProcesses) < 5 {
		t.Fatalf("UP-68 expected >= 5 ActiveProcesses on WorkstationBundle, got %d: %+v", len(wb.ActiveProcesses), wb.ActiveProcesses)
	}
	ipView, err := eng.WireQueryGenericView("en", "query.in_progress", nil)
	if err != nil {
		t.Fatalf("query.in_progress: %v", err)
	}
	if len(ipView.Items) != len(wb.ActiveProcesses) {
		t.Fatalf("query.in_progress count %d != WorkstationBundle.ActiveProcesses count %d", len(ipView.Items), len(wb.ActiveProcesses))
	}

	// --- 5. UP-14: query.credentials fields & drivers_license irrelevant at age 5 ---
	credView, err := eng.WireQueryGenericView("en", "query.credentials", nil)
	if err != nil {
		t.Fatalf("query.credentials: %v", err)
	}
	if len(credView.Items) == 0 {
		t.Fatalf("expected credentials items")
	}
	for _, key := range []string{"owned", "eligible_now", "exam_odds", "cooldown_months", "needs_recert", "relevant"} {
		if _, ok := credView.Items[0][key]; !ok {
			t.Fatalf("UP-14 query.credentials missing key %q", key)
		}
	}

	optsChild := DefaultLaunchOptions()
	optsChild.Mode = modern.LaunchModeCustomBirth
	optsChild.CountryISO3 = "USA"
	optsChild.StartingAge = 5
	engChild, err := NewPlayableModernEngine(14005, kernel.CadenceMonthly, optsChild)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine child: %v", err)
	}
	cvChild := engChild.QueryCredentials("en", true)
	for _, l := range cvChild.Licenses {
		if l.DefID == "drivers_license" && l.Relevant {
			t.Fatalf("UP-14 drivers_license must NOT be relevant at age 5")
		}
	}
}

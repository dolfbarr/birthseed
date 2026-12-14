package sim_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func v0212AdvanceMonths(t *testing.T, eng *sim.Engine, months int64) {
	t.Helper()
	rem := months
	for rem > 0 {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				t.Fatalf("interrupt %q has no choices", intr.ID)
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    intr.Choices[0].ID,
			})
		}
		res, err := eng.Advance(rem)
		rem -= res.TicksExecuted
		if err != nil {
			if len(eng.State.PendingInterrupts) > 0 {
				continue
			}
			t.Fatalf("Advance(%d): %v", rem, err)
		}
		if res.TicksExecuted == 0 && len(eng.State.PendingInterrupts) == 0 {
			break
		}
	}
}

func TestV0212BirthFamilyReciprocalGraphAndDeterminism(t *testing.T) {
	t.Parallel()

	opts := sim.LaunchOptions{
		Mode: modern.LaunchModeRandomBirth,
	}
	engA, err := sim.NewPlayableModernEngine(21201, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(A): %v", err)
	}
	engB, err := sim.NewPlayableModernEngine(21201, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(B): %v", err)
	}

	ws := engA.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, engA.Components, modern.CompPerson)
	if !ok {
		t.Fatal("missing actor PersonComponent")
	}
	if pc.DynastyGeneration != 1 || pc.DynastyFounderID != actor.ID || pc.DynastySurnameEN == "" {
		t.Fatalf("unexpected protagonist dynasty seed fields: gen=%d founder=%d surEN=%q",
			pc.DynastyGeneration, pc.DynastyFounderID, pc.DynastySurnameEN)
	}

	// Verify reciprocal birth family edges: parents -> actor (RelChild), gp -> actor (RelGrandchild),
	// au -> actor (RelNieceNephew) + au <-> parent (RelSibling), siblings <-> parents.
	parents := ws.Graph.Outgoing(actor.ID, kernel.RelParent)
	if len(parents) != 2 {
		t.Fatalf("expected 2 parents, got %d", len(parents))
	}
	for _, pe := range parents {
		if len(ws.Graph.FindBetween(pe.To, actor.ID, kernel.RelChild)) == 0 {
			t.Fatalf("expected reciprocal RelChild from parent %d to actor %d", pe.To, actor.ID)
		}
	}
	for _, se := range ws.Graph.Outgoing(actor.ID, kernel.RelSibling) {
		sibID := se.OtherEnd(actor.ID)
		if len(ws.Graph.Outgoing(sibID, kernel.RelParent)) == 0 {
			t.Fatalf("expected sibling %d wired to parents", sibID)
		}
	}
	for _, ge := range ws.Graph.Outgoing(actor.ID, kernel.RelGrandparent) {
		if len(ws.Graph.FindBetween(ge.To, actor.ID, kernel.RelGrandchild)) == 0 {
			t.Fatalf("expected reciprocal RelGrandchild from grandparent %d to actor %d", ge.To, actor.ID)
		}
	}
	for _, ae := range ws.Graph.Outgoing(actor.ID, kernel.RelAuntUncle) {
		if len(ws.Graph.FindBetween(ae.To, actor.ID, kernel.RelNieceNephew)) == 0 {
			t.Fatalf("expected reciprocal RelNieceNephew from aunt/uncle %d to actor %d", ae.To, actor.ID)
		}
	}

	for _, n := range engA.QueryFamilyTree("en").Nodes {
		if n.SpouseName != "" && n.SpouseName == n.Name {
			t.Fatalf("FamilyTree node %q showed self as spouse", n.Name)
		}
		if modern.IsBloodRelativeKind(n.Relation) && n.StageText == "Acquaintance" {
			t.Fatalf("FamilyTree blood kin node %q (%s) showed noisy Acquaintance stage", n.Name, n.Relation)
		}
	}

	if _, err := engA.Advance(36); err != nil {
		t.Fatalf("engA.Advance(36): %v", err)
	}
	if _, err := engB.Advance(36); err != nil {
		t.Fatalf("engB.Advance(36): %v", err)
	}
	snapA, err := engA.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot(A): %v", err)
	}
	snapB, err := engB.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot(B): %v", err)
	}
	if !slices.Equal(snapA, snapB) {
		t.Fatal("deterministic multi-year simulation diverged between identical seeds")
	}
}

func TestV0212AutonomousNPCLifeAndCapsAndSFC(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000_000, StartingEducation: 75,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Attach 3 young adult siblings + 1 married child + spouse so nieces/nephews/grandchildren/relocations can develop.
	for i := 0; i < 3; i++ {
		sib := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:person:sib",
			Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(fmt.Sprintf("Alex Sib%d", i)),
				"ru": kernel.StrParam(fmt.Sprintf("Алекс Сиб%d", i)),
			}),
		})
		_ = kernel.SetComponent(sib, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: fmt.Sprintf("Alex Sib%d", i), FullNameRU: fmt.Sprintf("Алекс Сиб%d", i),
			AgeYears: 24 + i, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			RomanticOrientation: modern.OrientHetero, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			BirthCityID: pc.BirthCityID, BandwidthCap: 100,
		})
		_ = kernel.SetComponent(sib, eng.Components, modern.CompCareer, modern.CareerComponent{})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: sib.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 75, CreatedAt: 1})
	}

	for yr := 0; yr < 20; yr++ {
		v0212AdvanceMonths(t, eng, 12)
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("SFC conservation failed year %d: %v", yr, err)
		}
		livingPersons := 0
		for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
			if ent := ws.Entities.Get(pid); ent != nil && ent.Alive {
				livingPersons++
			}
		}
		if livingPersons > modern.MaxAutonomousLivingPersons {
			t.Fatalf("living persons %d exceeded cap %d at year %d", livingPersons, modern.MaxAutonomousLivingPersons, yr)
		}
	}

	ft := eng.QueryFamilyTree("en")
	if len(ft.Nodes) < 2 {
		t.Fatalf("expected FamilyTree nodes after 20 years, got %d", len(ft.Nodes))
	}
}

func TestV0212Heirlooms3GenerationSuccessionAndIncestGuards(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 56, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 85,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	gen1 := ws.Entities.Get(ws.ActiveActorID)
	gen1PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen1, eng.Components, modern.CompPerson)
	gen1PC.AutoPilotGuardrails = true
	_ = kernel.SetComponent(gen1, eng.Components, modern.CompPerson, gen1PC)

	// Record a peak career on Gen 1 so AncestorRecord preserves PeakCareerDefID.
	careerID := ""
	for k := range eng.Bundle.Careers {
		if careerID == "" || k < careerID {
			careerID = k
		}
	}
	if careerID != "" {
		_ = kernel.SetComponent(gen1, eng.Components, modern.CompCareer, modern.CareerComponent{CareerDefID: careerID})
	}

	// 1. Buy store items ("luxury_watch", "used_laptop") and subscription ("gym_recovery_club"), attach credential ("drivers_license").
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "luxury_watch"})
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "gym_recovery_club"})

	credEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindItem, DefID: "drivers_license", Alive: true,
		NameRef: kernel.NewTextRef("modern.item.drivers_license", nil),
	})
	_ = kernel.SetComponent(credEnt, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID: "drivers_license", Surface: string(kernel.SurfaceCredential), Currency: kernel.ReserveCurrency,
		JurisdictionISO3: "USA", AcquiredTick: ws.Clock.Tick,
	})
	ws.Graph.Add(kernel.Relation{From: gen1.ID, To: credEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	modern.RebuildActorItemTags(ws, eng.Components, eng.Bundle, gen1)

	var watchID, laptopID, subID kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(gen1.ID, kernel.RelOwns) {
		it := ws.Entities.Get(edge.To)
		if it == nil || it.Kind != kernel.KindItem {
			continue
		}
		ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, eng.Components, modern.CompItem)
		if !ok {
			continue
		}
		switch ic.DefID {
		case "luxury_watch":
			watchID = it.ID
		case "used_laptop":
			laptopID = it.ID
		case "gym_recovery_club":
			subID = it.ID
		}
	}
	if watchID == 0 || laptopID == 0 || subID == 0 {
		t.Fatalf("missing purchased items: watch=%d laptop=%d sub=%d", watchID, laptopID, subID)
	}

	// Reject credential and subscription from heirloom designation.
	for _, badID := range []kernel.EntityID{credEnt.ID, subID} {
		rawBad, _ := sim.MarshalPayload(sim.DesignateHeirloomPayload{ItemEntityID: badID})
		prevBad := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDesignateHeirloom, Payload: rawBad})
		if prevBad.Valid {
			t.Fatalf("expected non-store item %d blocked from heirloom designation", badID)
		}
	}

	// Designate luxury_watch as heirloom; verify sell lock -> toggle on/off laptop & sell laptop.
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdDesignateHeirloom, sim.DesignateHeirloomPayload{ItemEntityID: watchID})
	wIC, _, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(watchID), eng.Components, modern.CompItem)
	if !wIC.IsHeirloom || wIC.HeirloomOriginID != gen1.ID || wIC.HeirloomGenCount != 1 {
		t.Fatalf("unexpected heirloom watch state: %+v", wIC)
	}
	rawSellWatch, _ := sim.MarshalPayload(sim.SellItemPayload{ItemID: watchID})
	prevSell := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSellItem, Payload: rawSellWatch})
	if prevSell.Valid || !strings.Contains(strings.ToLower(eng.FormatCommandErrorText("en", "item_is_protected_heirloom")), "heirloom") {
		t.Fatalf("expected heirloom sell lock, got prev=%+v", prevSell)
	}

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdDesignateHeirloom, sim.DesignateHeirloomPayload{ItemEntityID: laptopID})
	toggledFalse := false
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdDesignateHeirloom, sim.DesignateHeirloomPayload{ItemEntityID: laptopID, Designate: &toggledFalse})
	mustApply(t, eng, sim.CmdSellItem, sim.SellItemPayload{ItemID: laptopID})

	// 2. Wire Gen 2 adult child, Gen 3 minor grandchild, sibling, niece, cousin, in-law & check forbidden romance/marriage.
	gen2 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:gen2", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Mercer"), "ru": kernel.StrParam("Елена Мерсер")}),
	})
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Elena Mercer", FullNameRU: "Елена Мерсер", AgeYears: 32, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID,
		IsPeer: true, BirthTick: ws.Clock.Tick - 32*12,
	})
	ws.Graph.Add(kernel.Relation{From: gen1.ID, To: gen2.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: 1})
	ws.Graph.Add(kernel.Relation{From: gen2.ID, To: gen1.ID, Kind: kernel.RelParent, Strength: 90, CreatedAt: 1})

	gen2Spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:gen2_spouse", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("David Hall"), "ru": kernel.StrParam("Дэвид Холл")}),
	})
	_ = kernel.SetComponent(gen2Spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "David Hall", FullNameRU: "Дэвид Холл", AgeYears: 33, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: gen2.ID, To: gen2Spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, CreatedAt: 1})
	modern.WireInLawEdges(ws, gen2.ID, gen2Spouse.ID)
	if !modern.HasForbiddenRomanticEdge(ws.Graph, gen1.ID, gen2Spouse.ID) {
		t.Fatal("expected Gen 1 <-> child's spouse RelInLaw to block romance")
	}

	gen3 := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:gen3", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lucas Hall"), "ru": kernel.StrParam("Лукас Холл")}),
	})
	_ = kernel.SetComponent(gen3, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Lucas Hall", FullNameRU: "Лукас Холл", AgeYears: 10, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID,
		BirthTick: ws.Clock.Tick - 10*12,
	})
	modern.WireExtendedKinEdges(ws, gen2.ID, gen2Spouse.ID, gen3.ID)
	if len(ws.Graph.FindBetween(gen1.ID, gen3.ID, kernel.RelGrandchild)) == 0 {
		t.Fatal("expected WireExtendedKinEdges to connect Gen 1 -> RelGrandchild -> Gen 3")
	}

	adultCousin := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:cousin", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Nora Vance"), "ru": kernel.StrParam("Нора Вэнс")}),
	})
	_ = kernel.SetComponent(adultCousin, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Nora Vance", FullNameRU: "Нора Вэнс", AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero, ResidenceCountryID: gen1PC.ResidenceCountryID, ResidenceCityID: gen1PC.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: gen1.ID, To: adultCousin.ID, Kind: kernel.RelCousin, Symmetric: true, Strength: 60, CreatedAt: 1})
	rawAskOut, _ := sim.MarshalPayload(sim.RomanceActionPayload{TargetID: adultCousin.ID, Kind: "ask_out"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRomanceAction, Payload: rawAskOut}); prev.Valid {
		t.Fatal("expected ask_out rejected against RelCousin")
	}
	rawMarry, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: gen2Spouse.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry}); prev.Valid {
		t.Fatal("expected CmdMarry rejected against RelInLaw")
	}

	// Check Actions Hub exposes people:family_tree [Y], housing:toggle_heirloom [D], and skips watch in sell_item.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{SelectedOwnedItemID: watchID})
	var foundTree, foundToggle, foundSell bool
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			switch act.ID {
			case "people:family_tree":
				foundTree = act.IntentID == "open_family_tree" && act.Shortcut == "[Y]"
			case "housing:toggle_heirloom":
				foundToggle = act.Status == wire.ActionStatusReady && act.Command != nil && act.Command.Type == sim.CmdDesignateHeirloom
			case "housing:sell_item":
				foundSell = act.Status != wire.ActionStatusReady // luxury_watch is heirloom and laptop was sold
			}
		}
	}
	if !foundTree || !foundToggle || !foundSell {
		t.Fatalf("unexpected Actions Hub dynasty specs: tree=%v toggle=%v sellBlocked=%v", foundTree, foundToggle, foundSell)
	}

	// 3. Gen 1 -> Gen 2 Succession.
	gen2RepBefore := gen2.BaseStats["core:stat:reputation"]
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen2.ID})
	if ws.ActiveActorID != gen2.ID {
		t.Fatalf("expected ActiveActorID=%d after Gen 1->2, got %d", gen2.ID, ws.ActiveActorID)
	}
	gen2PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen2, eng.Components, modern.CompPerson)
	if gen2PC.DynastyGeneration != 2 || len(gen2PC.DynastyLineage) != 1 {
		t.Fatalf("expected Gen 2 with 1 ancestor, got gen=%d len=%d", gen2PC.DynastyGeneration, len(gen2PC.DynastyLineage))
	}
	anc1 := gen2PC.DynastyLineage[0]
	if anc1.FinalNetWorthUSD <= 0 || anc1.PeakCareerDefID != careerID {
		t.Fatalf("unexpected AncestorRecord[0]: %+v (want non-zero NW & career %q)", anc1, careerID)
	}
	if gen2PC.Mode != modern.LaunchModeCustomBirth || !gen2PC.AutoPilotGuardrails || gen2PC.IsPeer {
		t.Fatalf("expected Mode/Guardrails preserved and IsPeer cleared on Gen 2: mode=%q guard=%v peer=%v",
			gen2PC.Mode, gen2PC.AutoPilotGuardrails, gen2PC.IsPeer)
	}
	if len(ws.Graph.FindBetween(gen2.ID, watchID, kernel.RelOwns)) == 0 {
		t.Fatal("expected luxury_watch transferred to Gen 2")
	}
	if len(ws.Graph.FindBetween(gen2.ID, credEnt.ID, kernel.RelOwns)) > 0 || len(ws.Graph.FindBetween(gen2.ID, subID, kernel.RelOwns)) > 0 {
		t.Fatal("personal credentials and subscriptions must NOT transfer to heir")
	}
	wIC2, _, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(watchID), eng.Components, modern.CompItem)
	if wIC2.HeirloomGenCount != 2 {
		t.Fatalf("expected luxury_watch HeirloomGenCount=2, got %d", wIC2.HeirloomGenCount)
	}
	if !gen2.Tags["status"] {
		t.Fatalf("expected status tag rebuilt on Gen 2 tags=%v", gen2.Tags)
	}
	watchModMoved := false
	for _, mod := range ws.Modifiers.Items {
		if mod.SourceTag == fmt.Sprintf("item:%d", watchID) && mod.EntityID == gen2.ID {
			watchModMoved = true
		}
	}
	if !watchModMoved {
		t.Fatal("expected item:<watchID> modifier migrated to Gen 2")
	}
	if gen2.BaseStats["core:stat:reputation"] <= gen2RepBefore {
		t.Fatalf("expected heirloom prestige bonus to increase reputation: before=%.1f after=%.1f", gen2RepBefore, gen2.BaseStats["core:stat:reputation"])
	}

	// 4. Simulate Gen 2 death -> Gen 3 minor grandchild succession!
	gen2.Alive = false
	gen2PC.DeathCauseKey = modern.DeathCauseOldAge
	_ = kernel.SetComponent(gen2, eng.Components, modern.CompPerson, gen2PC)

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: gen3.ID})
	gen3PC, _, _ := kernel.GetComponent[modern.PersonComponent](gen3, eng.Components, modern.CompPerson)
	if gen3PC.DynastyGeneration != 3 || len(gen3PC.DynastyLineage) != 2 {
		t.Fatalf("expected Gen 3 with 2 ancestors, got gen=%d len=%d", gen3PC.DynastyGeneration, len(gen3PC.DynastyLineage))
	}
	if len(ws.Graph.Incoming(gen3.ID, kernel.RelGuardian)) == 0 {
		t.Fatal("expected living guardian assigned for minor grandchild heir Gen 3")
	}
	wIC3, _, _ := kernel.GetComponent[modern.ItemComponent](ws.Entities.Get(watchID), eng.Components, modern.CompItem)
	if wIC3.HeirloomGenCount != 3 || modern.HeirloomResaleBonusBps(wIC3.HeirloomGenCount) != 1600 {
		t.Fatalf("expected Gen 3 heirloom count=3 & +16%% resale bps, got count=%d bps=%d",
			wIC3.HeirloomGenCount, modern.HeirloomResaleBonusBps(wIC3.HeirloomGenCount))
	}
	baseNoHeirloom := modern.EstimateItemResaleValue(modern.ItemComponent{
		Surface: string(kernel.SurfaceStore), PurchasePrice: wIC3.PurchasePrice,
		Liquidity: wIC3.Liquidity, AcquiredTick: wIC3.AcquiredTick,
	}, ws.Clock.Tick)
	withHeirloom := modern.EstimateItemResaleValue(wIC3, ws.Clock.Tick)
	if withHeirloom <= baseNoHeirloom {
		t.Fatalf("expected heirloom provenance resale bonus (%d > %d)", withHeirloom, baseNoHeirloom)
	}

	foundDynChron := false
	for _, ce := range ws.Chronicle {
		if ce.Text.Key == "modern.chron.dynasty_succeeded" {
			foundDynChron = true
			for _, lang := range []string{"en", "ru"} {
				rendered := eng.RenderTextRef(lang, ce.Text)
				if rendered == "" || strings.Contains(rendered, "{{") || strings.Contains(rendered, "[missing:") {
					t.Fatalf("broken chronicle render (%s): %q", lang, rendered)
				}
			}
		}
	}
	if !foundDynChron {
		t.Fatal("expected modern.chron.dynasty_succeeded chronicle entry")
	}

	// 5. Verify QueryFamilyTree EN & RU views across tiers & ancestors.
	for _, lang := range []string{"en", "ru"} {
		ft := eng.QueryFamilyTree(lang)
		if ft.DynastyGeneration != 3 || len(ft.Ancestors) != 2 || ft.HeirloomCount != 1 || ft.MaxHeirloomGen != 3 || ft.HeirloomResaleText != "+16%" {
			t.Fatalf("unexpected QueryFamilyTree(%s): %+v", lang, ft)
		}
		if len(ft.Nodes) < 2 {
			t.Fatalf("expected multiple nodes in QueryFamilyTree(%s), got %d", lang, len(ft.Nodes))
		}
		prevTier := -999
		for _, n := range ft.Nodes {
			if n.Tier < prevTier {
				t.Fatalf("FamilyTree nodes out of tier order: %d < %d", n.Tier, prevTier)
			}
			prevTier = n.Tier
			if n.TierLabel == "" || n.RelationText == "" || strings.Contains(n.RelationText, "modern.") {
				t.Fatalf("unlocalized node (%s): %+v", lang, n)
			}
		}
	}
}

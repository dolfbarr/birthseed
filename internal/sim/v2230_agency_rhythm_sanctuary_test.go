package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2230FullAgencyRhythmSanctuaryCommandsParityAndInheritance(t *testing.T) {
	t.Parallel()

	if sim.SimVersion != "2.23.0" && sim.SimVersion != "2.23.1" && sim.SimVersion != "2.23.2" && sim.SimVersion != "3.0.0" && sim.SimVersion != "3.1.0" && sim.SimVersion != "3.1.1" && sim.SimVersion != "3.2.0" && sim.SimVersion != "3.2.2" && sim.SimVersion != "4.0.0" && sim.SimVersion != "4.1.0" && sim.SimVersion != "4.2.0" && sim.SimVersion != "4.3.0" && sim.SimVersion != "4.4.0" && sim.SimVersion != "4.5.0" && sim.SimVersion != "4.6.0" && sim.SimVersion != "4.7.0" && sim.SimVersion != "4.8.0" && sim.SimVersion != "4.8.1" && sim.SimVersion != "5.0.0" {
		t.Fatalf("SimVersion = %q, want 2.23.0..5.0.0", sim.SimVersion)
	}

	eng, err := sim.NewModernEngine(223011, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	actorID, err := eng.SpawnCharacter(sim.LaunchOptions{
		Mode:             "custom_birth",
		CountryISO3:      "USA",
		QuickStartPreset: "age25",
	})
	if err != nil {
		t.Fatalf("SpawnCharacter: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.BirthTick = ws.Clock.Tick - 30*12
	pc.AgeYears = 30
	pc.VisitedISO3s = []string{"JPN", "FRA"}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Fund actor generously via genesis mint so every O1-O3 command exercises Preview == Execute cleanly.
	_ = ws.Ledger.Mint(ws.Clock.Tick, actorID, "usd", 50_000_000, "test:seed_v2230")

	// Advance 1 tick so rolling Whims + Fear spawn cleanly.
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}

	// 1. O1: Whims, Fear Confrontation, Custom Goals, Life Vows & Crossroads
	ar := eng.QueryAgencyRhythm("en")
	if len(ar.Whims) < 2 {
		t.Fatalf("expected rolling whims+fear after tick, got %+v", ar.Whims)
	}
	var wishID, fearID string
	for _, w := range ar.Whims {
		if w.Kind == modern.WhimKindWish && wishID == "" {
			wishID = w.ID
		}
		if w.Kind == modern.WhimKindFear && fearID == "" {
			fearID = w.ID
		}
	}
	if wishID != "" {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdDismissWhim, sim.DismissWhimPayload{WhimID: wishID})
	}
	if fearID != "" {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdConfrontFear, sim.ConfrontFearPayload{WhimID: fearID})
	}
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdAddCustomGoal, sim.AddCustomGoalPayload{
		Title: "Visit 2 Countries", MetricKind: modern.GoalMetricCountriesVisit, TargetValue: 2, DeadlineMonths: 24,
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTakeLifeVow, sim.TakeLifeVowPayload{VowID: modern.VowZeroDebt})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdResolveVowCrossroads, sim.ResolveVowCrossroadsPayload{
		VowID: modern.VowZeroDebt, Resolution: "make_amends",
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTakeLifeVow, sim.TakeLifeVowPayload{VowID: modern.VowMinimalist4Items})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdResolveVowCrossroads, sim.ResolveVowCrossroadsPayload{
		VowID: modern.VowMinimalist4Items, Resolution: "renounce",
	})

	// 2. O2: 40-Block Life Rhythm & Signature Personal Rituals
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSetLifeRhythm, sim.SetLifeRhythmPayload{
		Blocks: [6]uint8{10, 12, 6, 5, 5, 2},
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSetLifeRhythm, sim.SetLifeRhythmPayload{
		PresetFocus: string(kernel.FocusUpskill),
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSetLifeRhythm, sim.SetLifeRhythmPayload{
		ResetLegacy: true,
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdToggleRitual, sim.ToggleRitualPayload{RitualID: "evening_journaling"})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdToggleRitual, sim.ToggleRitualPayload{RitualID: "dawn_5k_run"})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdToggleRitual, sim.ToggleRitualPayload{RitualID: "dawn_5k_run"})

	// 3. O3: Magnum Opus Passion Project (start -> advance to completion), Collections (5/5 -> Museum Loan)
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdStartPassionProject, sim.StartPassionProjectPayload{
		Kind: modern.PassionFamilyCookbook, Title: "Grandma's Hearth Book", Inscription: "For every Sunday table",
	})
	sv := eng.QuerySanctuary("en")
	if len(sv.PassionProjects) != 1 {
		t.Fatalf("expected 1 passion project, got %d", len(sv.PassionProjects))
	}
	ppID := sv.PassionProjects[0].ID
	for i := 0; i < 6; i++ {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdAdvancePassionProject, sim.AdvancePassionProjectPayload{
			ProjectID: ppID, Inscription: "Hand-bound with care",
		})
	}
	svDone := eng.QuerySanctuary("en")
	if !svDone.PassionProjects[0].Completed {
		t.Fatalf("expected passion project completed after 6 sprints, got %+v", svDone.PassionProjects[0])
	}

	// Acquire all 5 pieces of vinyl_records & loan to museum
	col := eng.Bundle.Collections["vinyl_records"]
	for _, piece := range col.Pieces {
		v0200CheckPreviewParityAndApply(t, eng, sim.CmdAcquireCollectionPiece, sim.AcquireCollectionPiecePayload{
			CollectionID: col.ID, PieceID: piece.ID,
		})
	}
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdLoanCollectionToMuseum, sim.LoanCollectionToMuseumPayload{
		CollectionID: col.ID,
	})

	// 4. O3: Owned Suburban Property -> Sanctuary Room + Decor + Homestead + Tend + Alternative Dwellings
	pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "prop:suburb_test", NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Maple House")}), Alive: true})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pcNow.ResidenceCityID, Currency: "usd", PurchasePrice: 35_000_000, CurrentValue: 35_000_000,
		IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierSuburban,
		Condition: 100, BaselinePropertyIndex: 1.0, BaselineCPIIndex: 1.0,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: propEnt.ID, Kind: kernel.RelOwns, Strength: 100})

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdRenovatePropertyRoom, sim.RenovatePropertyRoomPayload{
		PropertyID: propEnt.ID, RoomKind: modern.RoomHomeLibrary,
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSetPropertyDecor, sim.SetPropertyDecorPayload{
		PropertyID: propEnt.ID, DecorStyle: modern.DecorWarmRustic,
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdEstablishHomestead, sim.EstablishHomesteadPayload{
		PropertyID: propEnt.ID, Kind: modern.HomesteadPermaculture,
	})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdTendHomestead, sim.TendHomesteadPayload{})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdSwitchAlternativeDwelling, sim.SwitchAlternativeDwellingPayload{
		Mode: modern.HousingOffGridCabin, Name: "Pine Ridge Cabin",
	})

	// 5. Verify Memoir "How They Lived" prose in both EN and RU, Wire queries, and SFC conservation
	bookEN := eng.QueryLifeBook("en")
	bookRU := eng.QueryLifeBook("ru")
	if bookEN.Epilogue == "" || bookRU.Epilogue == "" {
		t.Fatalf("expected How They Lived memoir passage in EN & RU epilogue")
	}
	if _, err := eng.WireQueryGenericView("en", "query.agency_rhythm", nil); err != nil {
		t.Fatalf("WireQueryGenericView query.agency_rhythm: %v", err)
	}
	if _, err := eng.WireQueryGenericView("ru", "query.sanctuary", nil); err != nil {
		t.Fatalf("WireQueryGenericView query.sanctuary: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation failed: %v", err)
	}

	// 6. Verify Dynasty Heirloom Inheritance on CmdPassToHeir (Crafted Artifact + Collection Pieces)
	pcAge, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcAge.BirthTick = ws.Clock.Tick - 60*12
	pcAge.AgeYears = 60
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAge)
	heirEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "npc:heir_v2230", NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Alex Heir")}), Alive: true})
	_ = kernel.SetComponent(heirEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Alex Heir", FullNameRU: "Алекс Наследник", AgeYears: 20,
		ResidenceCityID: pcNow.ResidenceCityID, ResidenceCountryID: pcNow.ResidenceCountryID,
		CitizenshipCountryID: pcNow.CitizenshipCountryID, TaxResidencyCountryID: pcNow.TaxResidencyCountryID,
		HousingMode: modern.HousingRent, HousingTier: modern.Tier1BR, LifestyleTier: modern.LifestyleModest,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: heirEnt.ID, Kind: kernel.RelChild, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: heirEnt.ID, To: actorID, Kind: kernel.RelParent, Strength: 85})

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: heirEnt.ID})
	heirPC, _, _ := kernel.GetComponent[modern.PersonComponent](ws.Entities.Get(heirEnt.ID), eng.Components, modern.CompPerson)
	if len(heirPC.PassionProjects) == 0 || heirPC.PassionProjects[0].InheritedGen < 2 {
		t.Fatalf("expected completed Magnum Opus Crafted Artifact inherited by heir with InheritedGen>=2, got %+v", heirPC.PassionProjects)
	}
	if len(heirPC.CollectionPieces) != 5 || len(heirPC.LoanedCollections) != 1 {
		t.Fatalf("expected 5 collection pieces + museum loan inherited by heir, got pieces=%d loans=%d", len(heirPC.CollectionPieces), len(heirPC.LoanedCollections))
	}
}

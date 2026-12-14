package sim_test

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/systems/household"
)

func TestV104VitalStatusInspectorParityAndZeroPersistence(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10401, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 33, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 60_000_000, StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Attach acute illness + chronic Asthma + Dependent habit + Trauma + Afterglow + home_medical_monitor + BW overload.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LifestyleTier = modern.LifestyleComfortable
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.DegreeMonthsLeft = 24
	pc.ActiveSideHustle = modern.SideHustleAcademicTutoring
	pc.ActiveTraumas = []modern.StressTrauma{{
		ID: "t_death", Kind: "death", SourceKey: "modern.chron.relative_died", InitialLoad: 12, HalfLifeMo: 6, StartTick: ws.Clock.Tick, ExpiresTick: ws.Clock.Tick + 12,
	}}
	pc.ActiveAfterglows = []modern.ActiveAfterglow{{
		ID: "ag_vac", CurrentOffset: -6.0, HalfLifeMonths: 3, ExpiresAt: ws.Clock.Tick + 6,
	}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Acute = &modern.AcuteEpisode{Kind: "flu", Severity: "moderate", MonthsLeft: 2, TreatedTier: "private"}
	hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: "asthma", Stage: "uncontrolled"})
	hc.Habits = append(hc.Habits, modern.HabitTrackState{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent})
	hc.SocialIsolationMonths = 8
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	// Grant Home Medical Monitor so item ambient effects + ModifierStack provenance trigger.
	itemEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "home_medical_monitor", Alive: true, NameRef: kernel.NewTextRef("modern.item.home_medical_monitor", nil)})
	_ = kernel.SetComponent(itemEnt, eng.Components, modern.CompItem, modern.ItemComponent{
		DefID: "home_medical_monitor", Surface: string(kernel.SurfaceStore), Slot: "wellness_monitor", Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: itemEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance(1): %v", err)
	}
	// Ensure SocialIsolationMonths >= 6 threshold is exercised directly even when NYC birth spawned kin.
	hcPost, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcPost.SocialIsolationMonths = 8
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcPost)

	// Capture snapshot BEFORE calling QueryVitalStatus to prove zero persistence/mutation.
	snapBefore, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before: %v", err)
	}
	vEN := eng.QueryVitalStatus("en")
	vRU := eng.QueryVitalStatus("ru")
	snapAfter, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatal("QueryVitalStatus mutated serialized WorldState snapshot")
	}

	// Verify 55 / 78 / 95 canonical Stress Break thresholds (never Stitch's hardcoded 65).
	if len(vEN.StressBreakTiers) != 3 ||
		vEN.StressBreakTiers[0].Threshold != 55 ||
		vEN.StressBreakTiers[1].Threshold != 78 ||
		vEN.StressBreakTiers[2].Threshold != 95 {
		t.Fatalf("expected 55/78/95 stress break thresholds, got %+v", vEN.StressBreakTiers)
	}

	// Verify QueryHUD Health & Stress match ModifierStack-evaluated effective vitals.
	hud := eng.QueryHUD("en", "main")
	if math.Abs(hud.Health-vEN.HealthEffective) > 1e-6 || math.Abs(hud.Stress-vEN.StressEffective) > 1e-6 {
		t.Fatalf("QueryHUD mismatch with QueryVitalStatus: hud=(%.2f,%.2f) vital=(%.2f,%.2f)",
			hud.Health, hud.Stress, vEN.HealthEffective, vEN.StressEffective)
	}

	// Verify Home Medical Monitor & non-empty causal drivers / conditions / RU parity.
	if !vEN.HasHomeMedicalMonitor {
		t.Fatal("expected HasHomeMedicalMonitor == true")
	}
	if len(vEN.HealthDrivers) == 0 || len(vEN.StressDrivers) == 0 || len(vEN.BWDrivers) == 0 || len(vEN.Conditions) == 0 {
		t.Fatalf("expected populated Health/Stress/BW/Conditions in QueryVitalStatus, got hp=%d st=%d bw=%d cond=%d",
			len(vEN.HealthDrivers), len(vEN.StressDrivers), len(vEN.BWDrivers), len(vEN.Conditions))
	}
	if vEN.IsolationWarningText == "" || vRU.IsolationWarningText == "" {
		t.Fatal("expected IsolationWarningText when SocialIsolationMonths >= 6")
	}

	// Verify explicit afterglow Modifier.Source key (not legacy modern.delta.stress).
	foundAfterglowMod := false
	for _, m := range vEN.StressModifiers {
		if strings.Contains(strings.ToLower(m.SourceText), "afterglow") {
			foundAfterglowMod = true
		}
	}
	if !foundAfterglowMod || len(vEN.ActiveAfterglows) == 0 {
		t.Fatalf("expected afterglow modifier and ActiveAfterglows row, mods=%+v rows=%+v", vEN.StressModifiers, vEN.ActiveAfterglows)
	}

	// Cross-check OngoingStressLoadWithBreakdown formula parity directly.
	actorAfter := ws.Entities.Get(ws.ActiveActorID)
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actorAfter, eng.Components, modern.CompPerson)
	hcAfter, _, _ := kernel.GetComponent[modern.HealthComponent](actorAfter, eng.Components, modern.CompHealth)
	cityEnt := ws.Entities.Get(pcAfter.ResidenceCityID)
	coEnt := ws.Entities.Get(pcAfter.ResidenceCountryID)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](coEnt, eng.Components, modern.CompCountry)
	inspect := household.InspectStressContext(ws, eng.Components, eng.Bundle, actorAfter, &pcAfter, &hcAfter, city, cc, true)
	bd := modern.OngoingStressLoadWithBreakdown(inspect.StressInput)
	if math.Abs(vEN.StressEquilibrium-bd.Output.EffectiveTarget) > 1e-6 ||
		math.Abs(vEN.WorkLifeAmbient-bd.Output.WorkLifeAmbient) > 1e-6 ||
		math.Abs(vEN.NonSuppressibleFloor-bd.Output.NonSuppressibleFloor) > 1e-6 {
		t.Fatalf("equilibrium breakdown mismatch: view=(%.2f,%.2f,%.2f) formula=(%.2f,%.2f,%.2f)",
			vEN.StressEquilibrium, vEN.WorkLifeAmbient, vEN.NonSuppressibleFloor,
			bd.Output.EffectiveTarget, bd.Output.WorkLifeAmbient, bd.Output.NonSuppressibleFloor)
	}
}

func TestV104PortfolioLiquidationLockupSBLOCAndSellAll(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10402, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 80_000_000, StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Regular equity holding (~$120,000 >= $50k SBLOC min collateral).
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	mcBase, _, _ := kernel.GetComponent[modern.MarketComponent](ws.Entities.Get(mktID), eng.Components, modern.CompMarket)
	buyQty := max(int64(kernel.Amount(12_000_000)/max(mcBase.Price, 100)), 100)
	mustApplyV0205(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: buyQty})

	// 2. Founder-locked IPO listing -> MaxSellable == 0 and LockReason == "ipo_lockup".
	ipoEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindMarket, DefID: "modern:market:ipo:v104", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("NovaCore AI"), "ru": kernel.StrParam("НоваКор ИИ"),
		}),
	})
	_ = kernel.SetComponent(ipoEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: pc.ResidenceCountryID, Currency: "usd", Price: 500_000,
		IsCompanyListing: true, FounderID: actor.ID, FounderLockupUntil: ws.Clock.Tick + 6, Ticker: "NVCR",
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ipoEnt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 10_000}})

	maxIPO, reasonIPO, monthsIPO := sim.ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, ipoEnt.ID)
	if maxIPO != 0 || reasonIPO != "ipo_lockup" || monthsIPO != 6 {
		t.Fatalf("expected IPO lockup 0/ipo_lockup/6, got %d/%s/%d", maxIPO, reasonIPO, monthsIPO)
	}
	optIPO := eng.QueryAssetLiquidationOptions("en", ipoEnt.ID)
	if optIPO.LockReason != "ipo_lockup" || optIPO.LockMonthsLeft != 6 {
		t.Fatalf("expected QueryAssetLiquidationOptions IPO lockup badge, got %+v", optIPO)
	}

	// 3. Draw SBLOC against equity collateral (~90% of limit) -> MaxSellable clamps cleanly & RU never leaks "SBLOC".
	ch := eng.QueryCharacter("en")
	drawAmt := (ch.SBLOCLimitLocal * 90) / 100
	if drawAmt <= 0 {
		t.Fatalf("expected positive SBLOC limit, got %d", ch.SBLOCLimitLocal)
	}
	mustApplyV0205(t, eng, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: drawAmt})

	optEN := eng.QueryAssetLiquidationOptions("en", mktID)
	optRU := eng.QueryAssetLiquidationOptions("ru", mktID)
	if optEN.LockReason != "sbloc_collateral" || optEN.MaxSellableMillis >= optEN.OwnedSharesMillis || optEN.MaxSellableMillis <= 0 {
		t.Fatalf("expected SBLOC-clamped MaxSellable (0 < %d < %d), reason=%q",
			optEN.MaxSellableMillis, optEN.OwnedSharesMillis, optEN.LockReason)
	}
	if strings.Contains(optRU.LockBadgeText, "SBLOC") || optRU.LockBadgeText == "" {
		t.Fatalf("RU LockBadgeText must be localized without raw 'SBLOC', got %q", optRU.LockBadgeText)
	}

	// 4. Max Sellable preset must Preview cleanly; CmdSellAllAssets leaves SBLOC headroom & locked IPO untouched.
	prevMax := previewV0205(t, eng, "en", sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Millis: optEN.MaxSellableMillis})
	if !prevMax.Valid {
		t.Fatalf("expected clamped Max Sellable preview valid, got %+v", prevMax)
	}
	mustApplyV0205(t, eng, sim.CmdSellAllAssets, sim.SellAllAssetsPayload{})
	if len(ws.Graph.FindBetween(actor.ID, ipoEnt.ID, kernel.RelOwns)) == 0 {
		t.Fatal("founder-locked IPO equity should remain owned after CmdSellAllAssets")
	}
}

func TestV104PartnerRelocateParentCareHobbiesPetsAndMemorial(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10403, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 40_000_000, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Ensure 0 living siblings first (Custom Birth may spawn siblings) -> ParentCareSiblingSplit must fail with no_living_sibling, and Actions Hub skips sibling_split.
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSibling) {
		if sEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); sEnt != nil {
			sEnt.Alive = false
		}
	}
	parent := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:parent", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Victor Vance"), "ru": kernel.StrParam("Виктор Вэнс")}),
	})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Victor Vance", FullNameRU: "Виктор Вэнс", AgeYears: 64, BiologicalSex: modern.BioSexMale,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 85, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: parent.ID, To: actor.ID, Kind: kernel.RelChild, Strength: 85, CreatedAt: ws.Clock.Tick})

	if prevFail := previewV0205(t, eng, "en", sim.CmdSetParentCare, sim.SetParentCarePayload{Mode: modern.ParentCareSiblingSplit}); prevFail.Valid {
		t.Fatal("expected CmdSetParentCare(sibling_split) blocked without living sibling")
	}
	hubNoSib := eng.QueryActionsHub("en", sim.ActionHubContext{})
	for _, cat := range hubNoSib.Categories {
		for _, act := range cat.Actions {
			if act.ID == "people:parent_care" && act.Command != nil && strings.Contains(string(act.Command.Payload), modern.ParentCareSiblingSplit) {
				t.Fatalf("expected people:parent_care to skip sibling_split when actor has no living siblings, got %s", string(act.Command.Payload))
			}
		}
	}

	// Add a living sibling -> sibling_split now succeeds cleanly.
	sibling := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:sibling", Alive: true})
	_ = kernel.SetComponent(sibling, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 27, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: sibling.ID, Kind: kernel.RelSibling, Symmetric: true, Strength: 75, CreatedAt: ws.Clock.Tick})
	mustApplyV0205(t, eng, sim.CmdSetParentCare, sim.SetParentCarePayload{Mode: modern.ParentCareSiblingSplit})

	// 2. Advance 1 tick so Clock.Tick >= 1, then trigger EventPersonDied + DeathTick/DeathCauseKey propagation.
	drainInterrupts := func() {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			choice := ""
			if len(intr.Choices) > 0 {
				choice = intr.Choices[0].ID
			}
			mustApplyV0205(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
		}
	}
	drainInterrupts()
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance pre-death: %v", err)
	}
	drainInterrupts()
	deathTick := ws.Clock.Tick
	eng.Bus.Emit(kernel.Event{
		Tick: deathTick,
		Type: modern.EventPersonDied,
		Payload: modern.PersonDiedPayload{
			PersonID: parent.ID, AgeYears: 64, DeathCauseKey: modern.DeathCauseCardiovascular,
		},
	})
	parent.Alive = false
	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](parent, eng.Components, modern.CompPerson)
	ppc.DeathCauseKey = modern.DeathCauseCardiovascular
	ppc.DeathTick = deathTick
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, ppc)
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance after EventPersonDied: %v", err)
	}
	foundBereavementCause := false
	for _, intr := range ws.PendingInterrupts {
		if intr.StoryletID == modern.StoryletBereavementMourning {
			bodyEN := eng.RenderTextRef("en", intr.Body)
			bodyRU := eng.RenderTextRef("ru", intr.Body)
			if strings.Contains(bodyEN, "{{") || strings.Contains(bodyRU, "{{") ||
				!strings.Contains(strings.ToLower(bodyEN), "cardiovascular") ||
				!strings.Contains(strings.ToLower(bodyRU), "сердечно") {
				t.Fatalf("unexpected bereavement cause rendering: en=%q ru=%q", bodyEN, bodyRU)
			}
			foundBereavementCause = true
		}
	}
	if !foundBereavementCause {
		t.Fatalf("expected bereavement interrupt with resolved DeathCauseCardiovascular")
	}
	drainInterrupts()
	socEN := eng.QuerySocial("en")
	socRU := eng.QuerySocial("ru")
	var parentMemEN, parentMemRU *sim.SocialContactRow
	for i := range socEN.Memorial {
		if socEN.Memorial[i].PersonID == parent.ID {
			parentMemEN = &socEN.Memorial[i]
		}
	}
	for i := range socRU.Memorial {
		if socRU.Memorial[i].PersonID == parent.ID {
			parentMemRU = &socRU.Memorial[i]
		}
	}
	if parentMemEN == nil || parentMemRU == nil ||
		parentMemEN.DeathCauseKey != modern.DeathCauseCardiovascular ||
		parentMemEN.DeathCauseText == "" || parentMemEN.DeathYear != ws.Clock.Year(deathTick) ||
		parentMemRU.DeathCauseText == "" {
		t.Fatalf("expected populated Memorial death cause & year in EN/RU for parent %d, got en=%+v ru=%+v", parent.ID, parentMemEN, parentMemRU)
	}

	// Verify ChroniclePage categories & pagination.
	chronAll := eng.QueryChroniclePage("en", "all", 0, 50)
	chronLife := eng.QueryChroniclePage("en", "family", 0, 50)
	if chronAll.TotalCount == 0 || chronLife.TotalCount == 0 {
		t.Fatalf("expected non-empty QueryChroniclePage, all=%d family=%d", chronAll.TotalCount, chronLife.TotalCount)
	}

	// 3. Spouse PartnerPlan + ComputePartnerRelocateOdds across domestic city relocate & cross-border promotion.
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:spouse", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Claire Vance"), "ru": kernel.StrParam("Клэр Вэнс")}),
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90, Tags: []string{modern.StageMarried}, CreatedAt: ws.Clock.Tick})

	var altDomCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if cid != pc.ResidenceCityID {
			if ciEnt := ws.Entities.Get(cid); ciEnt != nil {
				if ci, okC, _ := kernel.GetComponent[modern.CityComponent](ciEnt, eng.Components, modern.CompCity); okC && ci.CountryID == pc.ResidenceCountryID {
					altDomCityID = cid
					break
				}
			}
		}
	}
	if altDomCityID == 0 {
		t.Fatal("expected second active USA city")
	}
	prevMove := previewV0205(t, eng, "en", sim.CmdRelocate, sim.RelocatePayload{TargetCityID: altDomCityID, PartnerPlan: "move_together"})
	if !prevMove.Valid || prevMove.Odds == nil || prevMove.Odds.Deterministic {
		t.Fatalf("expected domestic move_together preview to surface stochastic ComputePartnerRelocateOdds, got %+v", prevMove.Odds)
	}
	prevCB := previewV0205(t, eng, "en", sim.CmdPromoteAndRelocate, sim.PromoteAndRelocatePayload{GlobalCityID: "world:city:deu_berlin", PartnerPlan: "long_distance"})
	_ = prevCB // verify Plan handles PartnerPlan cleanly without error (visa status depends on permits)

	// 4. Non-competitive hobby blocked from cash competition; Gardening 5% living cost discount; Therapy Dog completes Bucket List.
	mustApplyV0205(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyGardening})
	if prevNonComp := previewV0205(t, eng, "en", sim.CmdEnterCompetition, sim.EnterCompetitionPayload{Discipline: modern.HobbyGardening}); prevNonComp.Valid {
		t.Fatal("expected non-competitive hobby blocked in CmdEnterCompetition")
	}
	lifeNoDisc := eng.QueryLifestyleOptions("en")
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	hob.Hobbies[0].Skill = 40
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)
	lifeWithGarden := eng.QueryLifestyleOptions("en")
	if len(lifeNoDisc) != 5 || len(lifeWithGarden) != 5 || lifeWithGarden[2].MonthlyCostLocal >= lifeNoDisc[2].MonthlyCostLocal {
		t.Fatalf("expected 5 LifestyleOptions & Gardening >=25 5%% discount, before=%d after=%d", lifeNoDisc[2].MonthlyCostLocal, lifeWithGarden[2].MonthlyCostLocal)
	}

	// Select train_therapy_pet Bucket List goal if not selected, certify therapy dog, and verify completion.
	blBefore := eng.QueryBucketList("en")
	needSelect := true
	for _, g := range blBefore.Goals {
		if g.GoalID == "train_therapy_pet" && g.Selected {
			needSelect = false
			break
		}
	}
	if needSelect {
		mustApplyV0205(t, eng, sim.CmdToggleBucketGoal, sim.ToggleBucketGoalPayload{GoalID: "train_therapy_pet"})
	}
	mustApplyV0205(t, eng, sim.CmdAdoptPet, sim.AdoptPetPayload{Species: modern.PetSpeciesDog, Origin: modern.PetOriginShelter})
	hcDog, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hcDog.Pets[0].TrainingSkill = 65
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hcDog)
	mustApplyV0205(t, eng, sim.CmdTrainPet, sim.TrainPetPayload{PetID: hcDog.Pets[0].ID, Mode: "therapy_cert"})
	drainInterrupts()
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance after therapy cert: %v", err)
	}
	drainInterrupts()
	bl := eng.QueryBucketList("en")
	therapyGoalDone := false
	for _, g := range bl.Goals {
		if g.GoalID == "train_therapy_pet" && g.Completed && g.Current == 1 {
			therapyGoalDone = true
		}
	}
	if !therapyGoalDone {
		t.Fatal("expected train_therapy_pet Bucket List goal completed after therapy_cert")
	}

	// 5. QueryCountryEthnicities returns deterministic sorted rows; JournalPoint.EffectiveNetWorthUSD falls back cleanly.
	ethEN := sim.QueryCountryEthnicities("en", "DEU", "modern:city:berlin")
	ethRU := sim.QueryCountryEthnicities("ru", "DEU", "modern:city:berlin")
	if len(ethEN) == 0 || len(ethEN) != len(ethRU) || ethEN[0].Label == "" || ethRU[0].Label == "" {
		t.Fatalf("expected localized DEU Berlin ethnicities, en=%+v ru=%+v", ethEN, ethRU)
	}
	legacyPt := modern.JournalPoint{CashUSD: 123_400}
	modernPt := modern.JournalPoint{CashUSD: 100_000, NetWorthUSD: 450_000}
	if legacyPt.EffectiveNetWorthUSD() != 123_400 || modernPt.EffectiveNetWorthUSD() != 450_000 {
		t.Fatalf("EffectiveNetWorthUSD mismatch: legacy=%d modern=%d", legacyPt.EffectiveNetWorthUSD(), modernPt.EffectiveNetWorthUSD())
	}
}

func TestV104VitalStatusInspectorCoverageBranches(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10409, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 52, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 100, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Attach timed & ongoing modifiers across health, stress, efficiency.
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "v104:hp_mod", EntityID: actor.ID, Stat: "core:stat:health", Op: kernel.ModAdd, Value: -2.0,
		ExpiresAt: ws.Clock.Tick + 4, Source: kernel.NewTextRef("modern.mod.item_stress_ambient", nil),
	})
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "v104:eff_neg", EntityID: actor.ID, Stat: "modern:stat:efficiency", Op: kernel.ModAdd, Value: -0.25,
		Source: kernel.NewTextRef("modern.mod.afterglow", nil),
	})
	_ = ws.Modifiers.Add(kernel.Modifier{
		ID: "v104:eff_pos", EntityID: actor.ID, Stat: "modern:stat:efficiency", Op: kernel.ModAdd, Value: 0.05,
		ExpiresAt: ws.Clock.Tick + 2, Source: kernel.NewTextRef("modern.mod.item_stress_ambient", nil),
	})

	// Attach all coping traits, traumas, overload/housing/burnout/incarceration/conscription flags, injury, MH, pets & hobbies.
	kinTarget := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Sam Lee"), "ru": kernel.StrParam("Сэм Ли")}),
	})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LifestyleTier = modern.LifestyleUltra
	pc.HousingMode = modern.HousingEmergency
	pc.ChronicBurnout = true
	pc.StrainLevel = 3
	pc.HealthNeglectUntilTick = ws.Clock.Tick + 10
	pc.BioAgeOffsetYears = 4
	pc.NomadBurnoutActive = true
	pc.LastStressBreakTick = max(ws.Clock.Tick-2, 1)
	pc.LastStressBreakTier = 3
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineYardPT}
	pc.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusActive, CountryISO3: "USA", MonthsLeft: 6}
	pc.CopingTraits = []string{
		modern.CopingJournaling, modern.CopingExerciseOutlet, modern.CopingConfidant,
		modern.CopingComfortSpending, modern.CopingWorkaholicNumbing, modern.CopingSubstanceUse,
		modern.CopingCynicalDetachment, "custom_coping",
	}
	pc.ActiveTraumas = []modern.StressTrauma{
		{ID: "t1", SourceKey: "modern.chron.relative_died", TargetID: kinTarget.ID, InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t2", SourceKey: "modern.chron.pet_died", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t3", SourceKey: "modern.chron.bankruptcy_filed", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t4", SourceKey: "modern.chron.business_failed", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t5", SourceKey: "modern.chron.contract_default", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t6", SourceKey: "modern.chron.released_prison", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t7", SourceKey: "modern.delta.family", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t8", SourceKey: "modern.cause.distress", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t9", SourceKey: "modern.delta.stress", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t10", SourceKey: "", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
		{ID: "t11", SourceKey: "unknown.key.fallback", InitialLoad: 4, HalfLifeMo: 4, ExpiresTick: ws.Clock.Tick + 5},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Injury = &modern.InjuryCondition{Kind: "sprain", Severity: "moderate", MonthsLeft: 2, BandwidthPen: 8}
	hc.Chronics = append(hc.Chronics, modern.ChronicCondition{Kind: modern.MHKindDepression, Stage: "uncontrolled"})
	hc.Pets = append(hc.Pets, modern.PetRecord{ID: "horse1", Species: modern.PetSpeciesHorse, Health: 90})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports, Active: true, Skill: 30},
			{Discipline: modern.HobbyHikingOutdoors, Domain: modern.HobbyDomainCivicLifestyle, Active: true, Skill: 30},
		},
	})

	pcPub, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcPub.PublicationsCount = 2
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcPub)

	// Test employed promotion summaries across tenure < 24, perf < 72, eligible, science+publications, and top rung.
	firmID := ws.Entities.ByKind(kernel.KindFirm)[0]
	for _, caseSpec := range []struct {
		defID  string
		tenure int
		perf   float64
	}{
		{"software_engineer", 6, 80},
		{"software_engineer", 30, 50},
		{"software_engineer", 30, 88},
		{"research_assistant", 30, 88},
		{"principal_architect", 40, 90},
	} {
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, EmployerCountryID: pc.ResidenceCountryID, CareerDefID: caseSpec.defID,
			Rung: 3, BandwidthCost: 40, TenureMonths: caseSpec.tenure, Performance: caseSpec.perf,
		})
		for _, stressLvl := range []float64{96, 86, 72, 40} {
			actor.BaseStats["core:stat:stress"] = stressLvl
			vEN := eng.QueryVitalStatus("en")
			vRU := eng.QueryVitalStatus("ru")
			if len(vEN.CopingTraitsText) != 8 || len(vRU.ActiveTraumas) != 11 || vEN.PromotionStatusText == "" || vRU.PromotionStatusText == "" {
				t.Fatalf("unexpected vital breakdown coverage results: coping=%d traumas=%d prom=%q/%q",
					len(vEN.CopingTraitsText), len(vRU.ActiveTraumas), vEN.PromotionStatusText, vRU.PromotionStatusText)
			}
		}
	}

	// Unaffordable lifestyle & fractional remainder liquidation & Chronicle category coverage.
	pcRent, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcRent.HousingMode = modern.HousingRent
	pcRent.HousingTier = modern.Tier1BR
	pcRent.LegalStatus = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcRent)
	ws.Focus = kernel.FocusRecover
	actor.BaseStats["core:stat:stress"] = 40
	actor.BaseStats["core:stat:health"] = 70
	_ = eng.QueryVitalStatus("en")
	lifeOpts := eng.QueryLifestyleOptions("ru")
	if len(lifeOpts) != 5 || !lifeOpts[4].Unaffordable {
		t.Fatalf("expected Ultra lifestyle unaffordable with $1 cash, got %+v", lifeOpts)
	}
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: mktID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 450}})
	fracEN := eng.QueryAssetLiquidationOptions("en", mktID)
	fracRU := eng.QueryAssetLiquidationOptions("ru", mktID)
	if len(fracEN.Presets) != 1 || fracEN.Presets[0].PresetKey != "remainder" || fracRU.Presets[0].Label == "" {
		t.Fatalf("expected fractional remainder preset EN/RU, got en=%+v ru=%+v", fracEN.Presets, fracRU.Presets)
	}
	_ = eng.QueryAssetLiquidationOptions("en", 0)
	for _, cat := range []string{"", "all", "everything", "career", "finance", "family", "health", "world", "custom_other"} {
		_ = eng.QueryChroniclePage("ru", cat, 0, 10)
	}
	_ = eng.QueryChroniclePage("en", "all", 999999, 10)
	if unk := sim.QueryCountryEthnicities("en", "ZZZ", ""); len(unk) != 0 {
		t.Fatalf("expected nil ethnicities for unknown ISO3, got %+v", unk)
	}
}

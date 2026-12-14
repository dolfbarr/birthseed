package sim_test

import (
	"math"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0151RemoteReadyProGearStatusHooksAndQueryCatalog(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(15101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   50_000_000, // $500,000
		StartingEducation: 85,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Verify QueryItems / QueryCredentials / QuerySubscriptions expose 44 store items across 6 aisles, 16 credentials, and 13 subscriptions.
	for _, lang := range []string{"en", "ru"} {
		iv := eng.QueryItems(lang)
		if len(iv.Catalog) != 44 {
			t.Fatalf("[%s] expected 44 store catalog items, got %d", lang, len(iv.Catalog))
		}
		cv := eng.QueryCredentials(lang, true)
		if len(cv.Licenses)+len(cv.Certifications) != 16 {
			t.Fatalf("[%s] expected 16 credential catalog items, got %d", lang, len(cv.Licenses)+len(cv.Certifications))
		}
		sv := eng.QuerySubscriptions(lang)
		if len(sv.Catalog) != 13 {
			t.Fatalf("[%s] expected 13 subscription catalog items, got %d", lang, len(sv.Catalog))
		}
		aisles := make(map[string]int)
		for _, it := range iv.Catalog {
			aisles[it.StoreAisle]++
			if strings.TrimSpace(it.BonusesText) == "" {
				t.Fatalf("[%s] empty BonusesText on store item %q", lang, it.DefID)
			}
			for _, rawTag := range []string{"fitness_gear", "arts_gear", "maker_gear", "transit_pass"} {
				if strings.Contains(it.BonusesText, rawTag) {
					t.Fatalf("[%s] raw tag %q leaked in %q BonusesText: %q", lang, rawTag, it.DefID, it.BonusesText)
				}
			}
		}
		for _, wantAisle := range []string{"tech_office", "mobility", "home_appliances", "personal_luxury", "hobby_fitness", "ultra_luxury"} {
			if aisles[wantAisle] == 0 {
				t.Fatalf("[%s] missing items for store aisle %q", lang, wantAisle)
			}
		}
		var sawTransit bool
		for _, sub := range sv.Catalog {
			if sub.DefID == "transit_pass" {
				sawTransit = true
				if strings.Contains(sub.BonusesText, "transit_pass") || strings.TrimSpace(sub.BonusesText) == "" {
					t.Fatalf("[%s] bad transit_pass BonusesText: %q", lang, sub.BonusesText)
				}
			}
		}
		if !sawTransit {
			t.Fatalf("[%s] expected transit_pass in subscription catalog", lang)
		}
	}

	findOwnedID := func(defID string) kernel.EntityID {
		t.Helper()
		for _, it := range eng.QueryItems("en").OwnedItems {
			if it.DefID == defID {
				return it.EntityID
			}
		}
		t.Fatalf("expected owned item %q", defID)
		return 0
	}

	// 2. HasRemoteReady gates adult coding hobby & digital side hustles cleanly in EN & RU.
	rawCoding, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyCoding})
	rawConsult, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting})
	rawMicro, _ := sim.MarshalPayload(sim.ToggleSideHustlePayload{HustleID: modern.SideHustleDigitalMicroshop})
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdStartHobby, Payload: rawCoding},
		{Type: sim.CmdToggleSideHustle, Payload: rawConsult},
		{Type: sim.CmdToggleSideHustle, Payload: rawMicro},
	} {
		if prevEN := eng.Preview("en", env); prevEN.Valid || !strings.Contains(prevEN.ErrorText, "laptop") && !strings.Contains(prevEN.ErrorText, "computer") {
			t.Fatalf("expected EN HasRemoteReady block for %s, got valid=%v err=%q", env.Type, prevEN.Valid, prevEN.ErrorText)
		}
		if prevRU := eng.Preview("ru", env); prevRU.Valid || !strings.Contains(prevRU.ErrorText, "ноутбук") && !strings.Contains(prevRU.ErrorText, "компьютер") {
			t.Fatalf("expected RU HasRemoteReady block for %s, got valid=%v err=%q", env.Type, prevRU.Valid, prevRU.ErrorText)
		}
	}

	// home_pc satisfies HasRemoteReady -> unblocks digital side hustles & adult coding.
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "home_pc"})
	mustApplyOK(t, eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleDigitalMicroshop})
	mustApplyOK(t, eng, sim.CmdToggleSideHustle, sim.ToggleSideHustlePayload{HustleID: modern.SideHustleFreelanceConsulting})
	mustApplyOK(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyCoding})
	mustApplyOK(t, eng, sim.CmdSellItem, sim.SellItemPayload{ItemID: findOwnedID("home_pc")})

	// 3. HasProGear boosts CmdPublishWork preview odds (+0.08) and royalties (+15%).
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	hob.Hobbies = append(hob.Hobbies, modern.HobbyRecord{
		Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCompetitive, Skill: 50, Active: true,
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)

	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	rawPub, _ := sim.MarshalPayload(sim.PublishWorkPayload{Discipline: modern.HobbyWriting})
	prevPubBase := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork, Payload: rawPub})
	if !prevPubBase.Valid || prevPubBase.Odds == nil {
		t.Fatalf("expected valid publish_work preview, got valid=%v err=%q", prevPubBase.Valid, prevPubBase.ErrorText)
	}
	baseRoyalty := prevPubBase.OnSuccess[0].After

	mustApplyOK(t, eng, sim.CmdSellItem, sim.SellItemPayload{ItemID: findOwnedID("used_laptop")})
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	prevPubProEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishWork, Payload: rawPub})
	prevPubProRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdPublishWork, Payload: rawPub})
	if !prevPubProEN.Valid || !prevPubProRU.Valid || prevPubProEN.Odds == nil {
		t.Fatalf("expected valid pro publish_work preview: en=%v ru=%v", prevPubProEN.ErrorText, prevPubProRU.ErrorText)
	}
	if prevPubProEN.Odds.FinalOdds-prevPubBase.Odds.FinalOdds < 0.08-1e-6 {
		t.Fatalf("expected >= +0.08 HasProGear publish odds delta, base=%.4f pro=%.4f", prevPubBase.Odds.FinalOdds, prevPubProEN.Odds.FinalOdds)
	}
	if prevPubProEN.OnSuccess[0].After == baseRoyalty {
		t.Fatalf("expected +15%% royalty delta on pro publish_work, stayed %q", baseRoyalty)
	}
	var sawProEN, sawProRU bool
	for _, f := range prevPubProEN.Odds.Factors {
		if f.Source.Key == "modern.odds.pro_gear" && math.Abs(f.Delta-0.08) <= 1e-6 && strings.TrimSpace(f.Source.Text) != "" && f.Source.Text != f.Source.Key {
			sawProEN = true
		}
	}
	for _, f := range prevPubProRU.Odds.Factors {
		if f.Source.Key == "modern.odds.pro_gear" && strings.TrimSpace(f.Source.Text) != "" && f.Source.Text != f.Source.Key {
			sawProRU = true
		}
	}
	if !sawProEN || !sawProRU {
		t.Fatalf("expected localized modern.odds.pro_gear in EN (%v) and RU (%v)", sawProEN, sawProRU)
	}

	// 4. HasStatus boosts CmdStartBusiness preview odds (+0.04 factor).
	actor.BaseStats["core:stat:education"] = 45
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000})
	prevBizBase := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	if !prevBizBase.Valid || prevBizBase.Odds == nil {
		t.Fatalf("expected valid start_business base preview: %v", prevBizBase.ErrorText)
	}
	mustApplyOK(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "luxury_watch"})
	prevBizStatEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	prevBizStatRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	if prevBizStatEN.Odds.FinalOdds-prevBizBase.Odds.FinalOdds < 0.04-1e-6 {
		t.Fatalf("expected >= +0.04 HasStatus startup odds delta, base=%.4f status=%.4f", prevBizBase.Odds.FinalOdds, prevBizStatEN.Odds.FinalOdds)
	}
	var sawStatEN, sawStatRU bool
	for _, f := range prevBizStatEN.Odds.Factors {
		if f.Source.Key == "modern.odds.status" && math.Abs(f.Delta-0.04) <= 1e-6 && strings.TrimSpace(f.Source.Text) != "" && f.Source.Text != f.Source.Key {
			sawStatEN = true
		}
	}
	for _, f := range prevBizStatRU.Odds.Factors {
		if f.Source.Key == "modern.odds.status" && strings.TrimSpace(f.Source.Text) != "" && f.Source.Text != f.Source.Key {
			sawStatRU = true
		}
	}
	if !sawStatEN || !sawStatRU {
		t.Fatalf("expected localized modern.odds.status in EN (%v) and RU (%v)", sawStatEN, sawStatRU)
	}
}

func TestV0151DesireStoryletCanAffordAndActionDelegation(t *testing.T) {
	t.Parallel()

	// 1. Verify CanAffordInterruptChoice blocks paid/lease desires when cash is $0.
	engBroke, err := sim.NewPlayableModernEngine(15102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(broke): %v", err)
	}
	if engBroke.CanAffordInterruptChoice("desire_adopt_pet", "adopt_dog") {
		t.Fatal("expected adopt_dog unaffordable at $0 cash")
	}
	if engBroke.CanAffordInterruptChoice("desire_move_out", "lease_1br") {
		t.Fatal("expected lease_1br unaffordable at $0 cash")
	}
	if engBroke.CanAffordInterruptChoice("desire_commute_upgrade", "buy_city_bicycle") {
		t.Fatal("expected buy_city_bicycle unaffordable at $0 cash")
	}
	if !engBroke.CanAffordInterruptChoice("desire_adopt_pet", "pass_pet") {
		t.Fatal("expected free pass_pet choice affordable at $0 cash")
	}

	// 2. Execute all 6 desire delegation types through real CmdResolveInterrupt end-to-end.
	eng, err := sim.NewPlayableModernEngine(15103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     50_000_000, // $500,000
		StartingEducation:   80,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(rich): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	resolveDesire := func(seq uint64, stID, choiceID string) {
		t.Helper()
		if !eng.CanAffordInterruptChoice(stID, choiceID) {
			t.Fatalf("expected CanAffordInterruptChoice(%q, %q) == true", stID, choiceID)
		}
		iid := "desire_" + stID + "_" + choiceID
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: iid, StoryletID: stID, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer), EventSeq: seq,
			Title: kernel.NewTextRef("modern.story."+stID+".title", nil),
			Body:  kernel.NewTextRef("modern.story."+stID+".body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: choiceID, Label: kernel.NewTextRef("modern.story."+stID+".choice_dog", nil)},
			},
		})
		mustApplyOK(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: iid, ChoiceID: choiceID})
	}

	// a) AdoptPetSpecies ("dog")
	resolveDesire(901, "desire_adopt_pet", "adopt_dog")
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	if len(hc.Pets) != 1 || hc.Pets[0].Species != "dog" {
		t.Fatalf("expected adopted dog pet, got %+v", hc.Pets)
	}

	// b) StartHobbyDiscipline ("basketball")
	resolveDesire(902, "desire_pick_hobby", "start_basketball")
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	if len(hob.Hobbies) != 1 || hob.Hobbies[0].Discipline != modern.HobbyBasketball {
		t.Fatalf("expected started basketball hobby, got %+v", hob.Hobbies)
	}

	// c) ActivateDatingApp (first turns on; second firing stays active and does NOT toggle off!)
	resolveDesire(903, "desire_try_dating", "activate_dating")
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if !soc.DatingProfile.Active {
		t.Fatal("expected desire_try_dating -> activate_dating to activate dating profile")
	}
	resolveDesire(904, "desire_try_dating", "activate_dating")
	soc2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if !soc2.DatingProfile.Active {
		t.Fatal("expected repeated ActivateDatingApp to be idempotent and keep dating profile active")
	}

	// d) UpgradeHousingRentTier ("studio")
	resolveDesire(905, "desire_move_out", "lease_studio")
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.HousingMode != modern.HousingRent || pc.HousingTier != modern.TierStudio {
		t.Fatalf("expected rent studio housing after desire_move_out, got mode=%q tier=%q", pc.HousingMode, pc.HousingTier)
	}

	// e) EnrollSubscriptionID ("transit_pass")
	resolveDesire(906, "desire_commute_upgrade", "enroll_transit_pass")
	// f) BuyItemDefID ("athletic_training_kit")
	resolveDesire(907, "desire_fitness_kick", "buy_fitness_kit")

	sv := eng.QuerySubscriptions("en")
	iv := eng.QueryItems("en")
	var hasTransit, hasFitness bool
	for _, s := range sv.ActivePlans {
		if s.DefID == "transit_pass" {
			hasTransit = true
		}
	}
	for _, it := range iv.OwnedItems {
		if it.DefID == "athletic_training_kit" {
			hasFitness = true
		}
	}
	if !hasTransit || !hasFitness {
		t.Fatalf("expected transit_pass (%v) and athletic_training_kit (%v) owned after desire resolution", hasTransit, hasFitness)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("Ledger conservation failed after desire resolutions: %v", err)
	}
}

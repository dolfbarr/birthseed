package sim_test

import (
	"slices"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func stepTicksResolvingV0101(t *testing.T, eng *sim.Engine, steps int) {
	t.Helper()
	for i := 0; i < steps; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			choiceID := intr.Choices[0].ID
			for _, ch := range intr.Choices {
				if eng.CanAffordInterruptChoice(intr.StoryletID, ch.ID) && !eng.IsInterruptChoiceBlocked(intr.StoryletID, ch.ID) {
					choiceID = ch.ID
					break
				}
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt %s/%s: %v", intr.StoryletID, choiceID, err)
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick (%d): %v", i, err)
		}
	}
}

func TestV0101AffordabilityCongenitalBlockingAndOneShot(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202601, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     200_000, // $2,000 -> affordable at CPI 1.0, unaffordable at CPI 2.0 ($3,000 clinic)
		StartingEducation:   60,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	var deuID, usaID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCountry); ok {
			switch cc.ISO3 {
			case "DEU":
				deuID = cid
			case "USA":
				usaID = cid
			}
		}
	}
	if deuID == 0 || usaID == 0 {
		t.Fatalf("expected DEU and USA entities, got deu=%d usa=%d", deuID, usaID)
	}
	// Raising ONLY host DEU CPI without US CPI or FX move must NOT double-scale USD-denominated clinic cost.
	deuEnt := eng.State.Entities.Get(deuID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](deuEnt, eng.Components, modern.CompCountry)
	cc.CPIIndex = 2.0
	_ = kernel.SetComponent(deuEnt, eng.Components, modern.CompCountry, cc)
	if !eng.CanAffordInterruptChoice("burnout_warning", "clinic_retreat") {
		t.Fatal("expected $1,500 clinic_retreat to remain affordable when only DEU CPIIndex=2.0 and US CPI=1.0")
	}

	// Raising USA CPIIndex=2.0 scales the 2026-real USD $1,500 clinic cost to $3,000, exceeding $2,000 liquidity.
	usaEnt := eng.State.Entities.Get(usaID)
	usCC, _, _ := kernel.GetComponent[modern.CountryComponent](usaEnt, eng.Components, modern.CompCountry)
	usCC.CPIIndex = 2.0
	_ = kernel.SetComponent(usaEnt, eng.Components, modern.CompCountry, usCC)

	if eng.CanAffordInterruptChoice("burnout_warning", "clinic_retreat") {
		t.Fatal("expected US CPI 2.0 clinic_retreat ($3,000) to exceed $2,000 liquidity")
	}
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_burnout_cpi",
		StoryletID: "burnout_warning",
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
			{ID: "clinic_retreat", Label: kernel.NewTextRef("modern.story.burnout.choice_clinic", nil)},
			{ID: "ignore_push_on", Label: kernel.NewTextRef("modern.story.burnout.choice_push", nil)},
		},
	}}
	rawClinic, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_burnout_cpi", ChoiceID: "clinic_retreat"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawClinic}); err == nil {
		t.Fatal("expected resolveInterruptHandler.Plan to reject unaffordable CPI-scaled clinic_retreat")
	}
	rawRest, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_burnout_cpi", ChoiceID: "rest_unpaid"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRest}); err != nil {
		t.Fatalf("resolve burnout_warning.rest_unpaid: %v", err)
	}
	if eng.State.Focus != kernel.FocusRecover {
		t.Fatalf("expected burnout_warning.rest_unpaid to switch Focus to recover, got %q", eng.State.Focus)
	}

	// Congenital CongLame blocks child_talent.sports_team and OneShot suppresses replay; spoilers stay hidden.
	engChild, err := sim.NewPlayableModernEngine(202602, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         8,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     1_000_000,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine child: %v", err)
	}
	child := engChild.State.Entities.Get(engChild.State.ActiveActorID)
	pcChild, _, _ := kernel.GetComponent[modern.PersonComponent](child, engChild.Components, modern.CompPerson)
	pcChild.CongenitalTraits = []string{modern.CongLame}
	_ = kernel.SetComponent(child, engChild.Components, modern.CompPerson, pcChild)

	if !engChild.IsInterruptChoiceBlocked("child_talent", "sports_team") {
		t.Fatal("expected CongLame to block child_talent.sports_team")
	}
	if engChild.IsInterruptChoiceBlocked("child_talent", "science_club") {
		t.Fatal("expected child_talent.science_club to remain open under CongLame")
	}
	for _, cid := range []string{"science_club", "sports_team", "skip_clubs"} {
		for _, lang := range []string{"en", "ru"} {
			fx := engChild.FormatInterruptChoiceEffects(lang, "child_talent", cid)
			if strings.Contains(fx, "Trait:") || strings.Contains(fx, "Черта:") {
				t.Fatalf("trait spoiler leaked in %s effects for %s: %q", lang, cid, fx)
			}
		}
	}
	engChild.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_child_talent",
		StoryletID: "child_talent",
		Title:      kernel.NewTextRef("modern.story.child_talent.title", nil),
		Body:       kernel.NewTextRef("modern.story.child_talent.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "science_club", Label: kernel.NewTextRef("modern.story.child_talent.choice_science", nil)},
			{ID: "sports_team", Label: kernel.NewTextRef("modern.story.child_talent.choice_sports", nil)},
			{ID: "skip_clubs", Label: kernel.NewTextRef("modern.story.child_talent.choice_skip", nil)},
		},
	}}
	rawSports, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_child_talent", ChoiceID: "sports_team"})
	if _, err := engChild.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSports}); err == nil {
		t.Fatal("expected congenital-blocked sports_team resolution to fail Plan")
	}
	rawScience, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_child_talent", ChoiceID: "science_club"})
	if _, err := engChild.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawScience}); err != nil {
		t.Fatalf("resolve child_talent.science_club: %v", err)
	}
	pcChildAfter, _, _ := kernel.GetComponent[modern.PersonComponent](child, engChild.Components, modern.CompPerson)
	if !slices.Contains(pcChildAfter.FiredOneShotStorylets, "child_talent") {
		t.Fatalf("expected child_talent recorded in FiredOneShotStorylets, got %+v", pcChildAfter.FiredOneShotStorylets)
	}
	_ = actor
}

func TestV0101ComingOfAgeGiftSurvivesTeenProjectIncome(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202603, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         17,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     0,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	// Simulate positive teen_project earnings BEFORE 18th birthday.
	_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, eng.CapPoolID, actor.ID, "eur", 85_000, "story:teen_project", true)

	balBefore18 := eng.State.Ledger.Balance(actor.ID, "eur")
	paidOn18 := false
	for m := 0; m < 14; m++ {
		prevBal := eng.State.Ledger.Balance(actor.ID, "eur")
		stepTicksResolvingV0101(t, eng, 1)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pc.AgeYears >= 18 {
			curBal := eng.State.Ledger.Balance(actor.ID, "eur")
			paidOn18 = pc.ComingOfAgeGiftPaid && curBal > prevBal
			break
		}
	}
	if !paidOn18 {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		t.Fatalf("expected ComingOfAgeGiftPaid with positive post-teen-income grant at Age 18 (pre=%d now=%d paid=%v age=%d)",
			balBefore18, eng.State.Ledger.Balance(actor.ID, "eur"), pc.ComingOfAgeGiftPaid, pc.AgeYears)
	}
	// Verify second birthday at Age 19 never re-fires coming-of-age grant.
	giftEvents := 0
	for _, ev := range eng.State.Chronicle {
		if ev.Text.Key == "modern.chron.came_of_age" {
			giftEvents++
		}
	}
	stepTicksResolvingV0101(t, eng, 12)
	giftEventsAfter := 0
	for _, ev := range eng.State.Chronicle {
		if ev.Text.Key == "modern.chron.came_of_age" {
			giftEventsAfter++
		}
	}
	if giftEvents != 1 || giftEventsAfter != 1 {
		t.Fatalf("expected exact 1 coming_of_age chronicle across 18->19, got before=%d after=%d", giftEvents, giftEventsAfter)
	}
}

func TestV0101DriversLicenseCarGateAndTrafficCitation(t *testing.T) {
	t.Parallel()

	engMinor, err := sim.NewPlayableModernEngine(202604, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         16,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:new_york",
		StartingCashUSD:     500_000,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine minor: %v", err)
	}
	rawDL, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	if prev := engMinor.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); prev.Valid || !strings.Contains(prev.ErrorText, "18") {
		t.Fatalf("expected age 16 drivers_license blocked with age 18 message, got valid=%v err=%q", prev.Valid, prev.ErrorText)
	}

	engAdult, err := sim.NewPlayableModernEngine(202605, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     5_000_000,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car"})
	if prev := engAdult.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); prev.Valid || !strings.Contains(prev.ErrorText, "водительские права") {
		t.Fatalf("expected commuter_car blocked in RU without drivers_license, got valid=%v err=%q", prev.Valid, prev.ErrorText)
	}
	acquired := false
	for attempt := 0; attempt < 5 && !acquired; attempt++ {
		if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawDL}); err == nil {
			for _, it := range engAdult.QueryCredentials("en", false).OwnedCredentials {
				if it.DefID == "drivers_license" {
					acquired = true
					break
				}
			}
		}
		if !acquired {
			stepTicksResolvingV0101(t, engAdult, 4)
		}
	}
	if !acquired {
		t.Fatal("expected adult to earn drivers_license")
	}
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); err != nil {
		t.Fatalf("expected commuter_car to succeed after drivers_license, err=%v", err)
	}

	// Verify traffic_citation storylet resolution.
	actor := engAdult.State.Entities.Get(engAdult.State.ActiveActorID)
	balBefore := engAdult.State.Ledger.Balance(actor.ID, "eur")
	engAdult.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_traffic",
		StoryletID: "traffic_citation",
		Title:      kernel.NewTextRef("modern.story.traffic.title", nil),
		Body:       kernel.NewTextRef("modern.story.traffic.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "traffic_school", Label: kernel.NewTextRef("modern.story.traffic.choice_school", nil)},
			{ID: "pay_ticket", Label: kernel.NewTextRef("modern.story.traffic.choice_pay", nil)},
			{ID: "ignore_summons", Label: kernel.NewTextRef("modern.story.traffic.choice_ignore", nil)},
		},
	}}
	rawPayTicket, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_traffic", ChoiceID: "pay_ticket"})
	if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPayTicket}); err != nil {
		t.Fatalf("resolve traffic_citation.pay_ticket: %v", err)
	}
	if balAfter := engAdult.State.Ledger.Balance(actor.ID, "eur"); balAfter >= balBefore {
		t.Fatalf("expected traffic_citation.pay_ticket to deduct cash (%d -> %d)", balBefore, balAfter)
	}
}

func TestV0101SocialSparkFranchisePropertyCooldownAndPresets(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202606, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     80_000_000, // $800k — wealthy & financially independent
		StartingEducation:   70,
		StorytellerPreset:   "calm",
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if eng.State.StorytellerPreset != "calm" {
		t.Fatalf("expected LaunchOptions StorytellerPreset=calm, got %q", eng.State.StorytellerPreset)
	}
	snap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	engReload, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	if _, err := engReload.LoadSnapshot(snap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if engReload.State.StorytellerPreset != "calm" {
		t.Fatalf("expected StorytellerPreset=calm preserved across snapshot reload, got %q", engReload.State.StorytellerPreset)
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	friendsBefore := len(eng.State.Graph.Outgoing(actor.ID, kernel.RelFriend))
	eng.State.PendingInterrupts = []kernel.PendingInterrupt{{
		ID:         "intr_spark",
		StoryletID: "personal_relationship_spark",
		Title:      kernel.NewTextRef("modern.story.connection.title", nil),
		Body:       kernel.NewTextRef("modern.story.connection.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "invest_time", Label: kernel.NewTextRef("modern.story.connection.choice_invest", nil)},
			{ID: "host_outing", Label: kernel.NewTextRef("modern.story.connection.choice_outing", nil)},
			{ID: "stay_independent", Label: kernel.NewTextRef("modern.story.connection.choice_solo", nil)},
		},
	}}
	rawSpark, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_spark", ChoiceID: "invest_time"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawSpark}); err != nil {
		t.Fatalf("resolve personal_relationship_spark.invest_time: %v", err)
	}
	if friendsAfter := len(eng.State.Graph.Outgoing(actor.ID, kernel.RelFriend)); friendsAfter != friendsBefore+1 {
		t.Fatalf("expected personal_relationship_spark.invest_time to add 1 RelFriend edge (%d -> %d)", friendsBefore, friendsAfter)
	}

	// Franchise buyout full creates RelLocatedIn + seeded business pool.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cityID := pc.ResidenceCityID
	eng.State.Opportunities = append(eng.State.Opportunities,
		kernel.Opportunity{ID: "opp_fran_full", Kind: "franchise_buyout", TargetID: cityID, Resource: "eur", Price: 2_500_000, ExpiresAt: eng.State.Clock.Tick + 10},
		kernel.Opportunity{ID: "opp_disc_prop", Kind: "discount_property", TargetID: cityID, Resource: "eur", Price: 12_000_000, ExpiresAt: eng.State.Clock.Tick + 10},
	)
	rawFran, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_fran_full", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawFran}); err != nil {
		t.Fatalf("accept franchise_buyout.full: %v", err)
	}
	foundBizLoc, foundBizCash := false, false
	for _, rel := range eng.State.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		e := eng.State.Entities.Get(rel.To)
		if e != nil && e.Kind == kernel.KindBusiness {
			if len(eng.State.Graph.Outgoing(e.ID, kernel.RelLocatedIn)) > 0 {
				foundBizLoc = true
			}
			if eng.State.Ledger.Balance(e.ID, "eur") > 0 {
				foundBizCash = true
			}
		}
	}
	if !foundBizLoc || !foundBizCash {
		t.Fatalf("expected franchise_buyout.full RelLocatedIn=%v and funded firm pool=%v", foundBizLoc, foundBizCash)
	}

	// Existing primary residence forces discount_property to set IsPrimary == false.
	primaryProp := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(primaryProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: cityID, Currency: "eur", PurchasePrice: 20_000_000, CurrentValue: 20_000_000, IsPrimary: true,
	})
	eng.State.Graph.Add(kernel.Relation{From: actor.ID, To: primaryProp.ID, Kind: kernel.RelOwns})
	rawProp, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_disc_prop", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawProp}); err != nil {
		t.Fatalf("accept discount_property.full: %v", err)
	}
	primaryCount, rentalCount := 0, 0
	for _, rel := range eng.State.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](eng.State.Entities.Get(rel.To), eng.Components, modern.CompProperty); ok {
			if prop.IsPrimary {
				primaryCount++
			} else {
				rentalCount++
			}
		}
	}
	if primaryCount != 1 || rentalCount != 1 {
		t.Fatalf("expected 1 primary + 1 rental property after discount_property, got primary=%d rental=%d", primaryCount, rentalCount)
	}

	// Campaign cooldown (6 ticks) & Retired guard + CharacterView flags.
	rawCamp, _ := sim.MarshalPayload(sim.RunCampaignPayload{Kind: "job_hunt"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawCamp}); err != nil {
		t.Fatalf("first run_campaign: %v", err)
	}
	if ch := eng.QueryCharacter("en"); ch.CampaignCooldownMonths != 6 || !ch.FinanciallyIndependent || ch.Retired || ch.Incarcerated {
		t.Fatalf("unexpected CharacterView post-campaign: cd=%d indep=%v ret=%v jail=%v", ch.CampaignCooldownMonths, ch.FinanciallyIndependent, ch.Retired, ch.Incarcerated)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawCamp}); err == nil {
		t.Fatal("expected immediate second run_campaign to fail with cooldown")
	}
	pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcCur.CampaignCooldownUntil = 0
	pcCur.Retired = true
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
	if ch := eng.QueryCharacter("en"); !ch.Retired {
		t.Fatal("expected CharacterView.Retired=true")
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRunCampaign, Payload: rawCamp}); err == nil {
		t.Fatal("expected Retired character to be blocked from run_campaign")
	}
}

func TestV0101ForeignExpatPostingCrossCurrencyPayout(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(202607, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     2_000_000,
		StartingEducation:   70,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Find promoted foreign city Tokyo (JPN, jpy) or New York (USA, usd) — completely distinct currency from Berlin (DEU, eur).
	var foreignCityID kernel.EntityID
	var foreignCity modern.CityComponent
	var foreignCC modern.CountryComponent
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		cityEnt := eng.State.Entities.Get(cid)
		if cityEnt == nil || !cityEnt.Alive {
			continue
		}
		ci, hasCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)
		if !hasCi || ci.CountryID == 0 {
			continue
		}
		cEnt := eng.State.Entities.Get(ci.CountryID)
		cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
		if hasCC && (cc.ISO3 == "JPN" || cc.ISO3 == "USA") && cc.Currency != "eur" {
			foreignCityID = cid
			foreignCity = ci
			foreignCC = cc
			break
		}
	}
	if foreignCityID == 0 {
		t.Fatal("expected promoted non-EUR foreign city (JPN or USA) in starter world")
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.ResidenceCountryID == foreignCity.CountryID {
		t.Fatal("expected foreign target city to differ from DEU residence")
	}
	deuEnt := eng.State.Entities.Get(pc.ResidenceCountryID)
	deuCC, _, _ := kernel.GetComponent[modern.CountryComponent](deuEnt, eng.Components, modern.CompCountry)

	scaledTargetWage := modern.ScaledNominalAmount(foreignCity.MedianFormalWage, foreignCC.CPIIndex, eng.State.RedenomFactor[foreignCC.Currency])
	wantPayout, _ := kernel.MulDiv(scaledTargetWage, 120, 100)

	actorTargetBalBefore := eng.State.Ledger.Balance(actor.ID, foreignCC.Currency)
	actorEURBefore := eng.State.Ledger.Balance(actor.ID, deuCC.Currency)
	foreignPoolBefore := eng.State.Ledger.Balance(foreignCC.HouseholdPoolID, foreignCC.Currency)
	homePoolBefore := eng.State.Ledger.Balance(deuCC.HouseholdPoolID, deuCC.Currency)

	eng.State.Opportunities = append(eng.State.Opportunities, kernel.Opportunity{
		ID:        "opp_foreign_expat",
		Kind:      "expat_posting",
		Category:  modern.OppCatLife,
		Tier:      modern.OppTierDream,
		Title:     kernel.NewTextRef("modern.opp.expat_posting.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}),
		Detail:    kernel.NewTextRef("modern.opp.expat_posting.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}),
		TargetID:  foreignCityID,
		Resource:  foreignCC.Currency,
		CreatedAt: eng.State.Clock.Tick,
		ExpiresAt: eng.State.Clock.Tick + 6,
	})
	rawAcc, _ := sim.MarshalPayload(sim.OpportunityPayload{OpportunityID: "opp_foreign_expat", ChoiceID: "full"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAcceptOpportunity, Payload: rawAcc}); err != nil {
		t.Fatalf("accept foreign expat_posting: %v", err)
	}

	gotDelta := eng.State.Ledger.Balance(actor.ID, foreignCC.Currency) - actorTargetBalBefore
	poolDelta := foreignPoolBefore - eng.State.Ledger.Balance(foreignCC.HouseholdPoolID, foreignCC.Currency)
	if gotDelta != wantPayout || poolDelta != wantPayout {
		t.Fatalf("expected foreign expat_posting payout %d %s from target pool %d, got actorDelta=%d poolDelta=%d",
			wantPayout, foreignCC.Currency, foreignCC.HouseholdPoolID, gotDelta, poolDelta)
	}
	if eng.State.Ledger.Balance(actor.ID, deuCC.Currency) != actorEURBefore || eng.State.Ledger.Balance(deuCC.HouseholdPoolID, deuCC.Currency) != homePoolBefore {
		t.Fatalf("expected DEU home EUR balances untouched during %s expat_posting payout", foreignCC.Currency)
	}
}

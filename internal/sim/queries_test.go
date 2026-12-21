package sim_test

import (
	"math"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestPaginatedViewModelQueriesBilingualAndCompactMoney(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(808, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     20_000_000,
		StartingEducation:   75,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Buy an equity, bond, item, and advance 1 tick to populate opportunities and chronicle.
	mktID := eng.State.Entities.ByKind(kernel.KindMarket)[0]
	deuID := eng.State.Entities.ByKind(kernel.KindCountry)[0]
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 2})
	mustApply(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: deuID, Principal: 500_000})
	mustApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}

	for _, lang := range []string{"en", "ru"} {
		hud := eng.QueryHUD(lang, "main")
		if hud.AgeYears != 18 || hud.CityName == "" || hud.CountryISO3 != "DEU" {
			t.Fatalf("unexpected HUD (%s): %+v", lang, hud)
		}
		desk := eng.QueryDesk(lang, 10)
		if len(desk.Opportunities) == 0 || len(desk.Chronicle) == 0 {
			t.Fatalf("expected non-empty desk (%s): opps=%d chron=%d", lang, len(desk.Opportunities), len(desk.Chronicle))
		}
		mkts := eng.QueryMarkets(lang, 0, 12)
		if len(mkts.Equities) != 12 || len(mkts.Bonds) != 6 {
			t.Fatalf("unexpected paginated markets (%s): eq=%d bonds=%d", lang, len(mkts.Equities), len(mkts.Bonds))
		}
		ch := eng.QueryCharacter(lang)
		if len(ch.Careers) < 4 || len(ch.OwnedItems) != 1 {
			t.Fatalf("unexpected character query (%s): careers=%d items=%d", lang, len(ch.Careers), len(ch.OwnedItems))
		}
		world := eng.QueryWorld(lang)
		if len(world.Countries) != 6 || len(world.Cities) != 8 {
			t.Fatalf("unexpected world query (%s): c=%d ci=%d", lang, len(world.Countries), len(world.Cities))
		}
	}

	if got := sim.FormatCompactMoney(250_000_000, "$"); got != "$2.50M" {
		t.Fatalf("expected $2.50M, got %q", got)
	}
	if got := sim.FormatCompactMoney(-1_500_000, "€"); got != "-€15,000" {
		t.Fatalf("expected -€15,000, got %q", got)
	}
	if got := sim.FormatCompactMoney(300_000_000_000, "$"); got != "$3.00B" {
		t.Fatalf("expected $3.00B, got %q", got)
	}
	if got := sim.FormatHumanDuration(26, "en"); got != "2y 2m" {
		t.Fatalf("expected 2y 2m, got %q", got)
	}
	if got := sim.FormatHumanDuration(26, "ru"); got != "2 г. 2 мес." {
		t.Fatalf("expected 2 г. 2 мес., got %q", got)
	}

	// Verify QueryLifeSummary reports biography and eligible heirs on death in both EN and RU.
	eng.State.Entities.Get(eng.State.ActiveActorID).Alive = false
	sumEN := eng.QueryLifeSummary("en")
	sumRU := eng.QueryLifeSummary("ru")
	if sumEN.Alive || sumEN.FullName == "" || len(sumEN.Heirs) == 0 || !sumEN.Heirs[0].Eligible || len(sumEN.Milestones) == 0 {
		t.Fatalf("unexpected EN life summary: %+v", sumEN)
	}
	if sumRU.Alive || sumRU.FullName == "" || len(sumRU.Heirs) == 0 {
		t.Fatalf("unexpected RU life summary: %+v", sumRU)
	}
}

func TestLifeStorySeparatedFromWorldNewsAndHumanReadableEvents(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(919, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		StartingAge: 4,
		CountryISO3: "DEU",
		CityDefID:   "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Inject home-country news (Germany), unrelated foreign news (Nigeria), and a global tech wave.
	var deuID, ngaID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cEnt := eng.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
			switch cc.ISO3 {
			case "DEU":
				deuID = cid
			case "NGA":
				ngaID = cid
			}
		}
	}
	eng.State.Chronicle = append(eng.State.Chronicle,
		kernel.ChronicleEntry{
			Tick:      1,
			Category:  "politics",
			WorldNews: true,
			Text: kernel.NewTextRef("modern.chron.capital_controls", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(ngaID),
				"Rate":    kernel.IntParam(10),
			}),
		},
		kernel.ChronicleEntry{
			Tick:      2,
			Category:  "macro",
			WorldNews: true,
			Text: kernel.NewTextRef("modern.chron.policy_rate", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(deuID),
				"NewRate": kernel.StrParam("3.25"),
			}),
		},
		kernel.ChronicleEntry{
			Tick:      3,
			Category:  "tech",
			WorldNews: true,
			Text: kernel.NewTextRef("modern.chron.tech_wave_phase", map[string]kernel.ParamValue{
				"Wave":  kernel.RefParam(kernel.NewTextRef("modern.techwave.ai_automation", nil)),
				"Phase": kernel.RefParam(kernel.NewTextRef("modern.wavephase.boom", nil)),
			}),
		},
	)
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_child_curiosity_test",
		StoryletID: "child_curiosity",
		Tick:       3,
		Title:      kernel.NewTextRef("modern.story.child_curiosity.title", nil),
		Body:       kernel.NewTextRef("modern.story.child_curiosity.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "explore_books", Label: kernel.NewTextRef("modern.story.child_curiosity.choice_books", nil)},
			{ID: "outdoor_play", Label: kernel.NewTextRef("modern.story.child_curiosity.choice_play", nil)},
		},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: "intr_child_curiosity_test",
		ChoiceID:    "outdoor_play",
	})

	deskEN := eng.QueryDesk("en", 20)
	// Minor (Age 4) Desk WorldNews MUST hide macro policy_rate and unrelated foreign/tech headlines.
	for _, wn := range deskEN.WorldNews {
		if strings.Contains(wn.Text, "Nigeria") || strings.Contains(wn.Text, "Germany") {
			t.Fatalf("expected minor Desk WorldNews to hide policy_rate and unrelated foreign news, got %+v", wn)
		}
	}
	// Full World tab chronicle must retain ALL global headlines including Germany policy_rate, Nigeria, and Tech Waves.
	worldEN := eng.QueryWorld("en")
	hasWorldDEU, hasWorldNGA, hasWorldTech := false, false, false
	for _, wn := range worldEN.WorldChronicle {
		if strings.Contains(wn.Text, "Germany") {
			hasWorldDEU = true
		}
		if strings.Contains(wn.Text, "Nigeria") {
			hasWorldNGA = true
		}
		if strings.Contains(wn.Text, "AI & Autonomous Agents") {
			hasWorldTech = true
		}
	}
	if !hasWorldDEU || !hasWorldNGA || !hasWorldTech {
		t.Fatalf("expected full global news (Germany + Nigeria + Tech Wave) on World tab, got %+v", worldEN.WorldChronicle)
	}
	// Adult WITH financial exposure (sovereign bond in DEU) MUST see home-country Germany policy_rate on Desk!
	actorEnt := eng.State.Entities.Get(eng.State.ActiveActorID)
	pcAdult, _, _ := kernel.GetComponent[modern.PersonComponent](actorEnt, eng.Components, modern.CompPerson)
	pcAdult.AgeYears = 25
	_ = kernel.SetComponent(actorEnt, eng.Components, modern.CompPerson, pcAdult)
	bondEnt := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(bondEnt, eng.Components, modern.CompBond, modern.BondHoldingComponent{CountryID: deuID, Currency: "eur", Principal: 500_000})
	eng.State.Graph.Add(kernel.Relation{From: actorEnt.ID, To: bondEnt.ID, Kind: kernel.RelOwns})
	deskExposed := eng.QueryDesk("en", 20)
	hasExposedDEU := false
	for _, wn := range deskExposed.WorldNews {
		if strings.Contains(wn.Text, "Germany") {
			hasExposedDEU = true
		}
	}
	if !hasExposedDEU {
		t.Fatalf("expected financially exposed adult to see home-country Germany policy_rate news on Desk, got %+v", deskExposed.WorldNews)
	}
	foundChoice := false
	for _, row := range deskEN.Chronicle {
		if strings.Contains(row.Text, "Nigeria") || strings.Contains(row.Text, "AI & Autonomous Agents") {
			t.Fatalf("World News leaked into personal Life Story: %+v", row)
		}
		if strings.Contains(row.Text, "child_curiosity") || strings.Contains(row.Text, "Resolved event:") {
			t.Fatalf("non-human-readable raw event leaked into Life Story: %+v", row)
		}
		if strings.Contains(row.Text, "Early Curiosity") && strings.Contains(row.Text, "Play outside with neighborhood kids") {
			foundChoice = true
		}
	}
	if !foundChoice {
		t.Fatalf("expected storytelling 'Early Curiosity — Play outside with neighborhood kids' in Life Story, got %+v", deskEN.Chronicle)
	}

	// Verify FormatInterruptChoiceEffects accurately reflects real pack effects (trait grant hidden to avoid spoilers).
	fxEN := eng.FormatInterruptChoiceEffects("en", "child_curiosity", "outdoor_play")
	if !strings.Contains(fxEN, "Health +5") || !strings.Contains(fxEN, "Stress -3") || strings.Contains(fxEN, "Trait:") {
		t.Fatalf("unexpected EN choice effects (trait spoilers must stay hidden): %q", fxEN)
	}
	fxRU := eng.FormatInterruptChoiceEffects("ru", "burnout_warning", "clinic_retreat")
	if !strings.Contains(fxRU, "Стоимость $") || !strings.Contains(fxRU, "Стресс -24") {
		t.Fatalf("unexpected RU choice effects: %q", fxRU)
	}
	fxPush := eng.FormatInterruptChoiceEffects("ru", "burnout_warning", "ignore_push_on")
	if !strings.Contains(fxPush, "Стресс +") {
		t.Fatalf("expected burnout push-through option to increase stress, got %q", fxPush)
	}
	if fxTax := eng.FormatInterruptChoiceEffects("en", "tax_enforcement_hearing", "settle_fine"); !strings.Contains(fxTax, "$15,000") {
		t.Fatalf("unexpected tax hearing effects: %q", fxTax)
	}
	if fxDef := eng.FormatInterruptChoiceEffects("en", "tax_enforcement_hearing", "deferred_plan"); !strings.Contains(fxDef, "Compliance Risk +15") {
		t.Fatalf("unexpected tax hearing deferred_plan effects: %q", fxDef)
	}
	if fxGuard := eng.FormatInterruptChoiceEffects("ru", "autopilot_guardrail", "ack"); fxGuard == "" {
		t.Fatal("expected non-empty autopilot guardrail description")
	}

	// Verify QueryItems (owned items, owned homes, and full bilingual shop catalog) + Good/Bad Chronicle Tone!
	engAdult, err := sim.NewPlayableModernEngine(929, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   30_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("engAdult: %v", err)
	}
	mustApply(t, engAdult, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	// Verify commuter_car requires drivers_license first, then acquire license and car cleanly.
	rawCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car"})
	if prevCar := engAdult.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCar}); prevCar.Valid || !strings.Contains(prevCar.ErrorText, "Driver's License") {
		t.Fatalf("expected commuter_car blocked without drivers_license, got valid=%v err=%q", prevCar.Valid, prevCar.ErrorText)
	}
	// Earn drivers_license exam (if failed on 82% roll, advance cooldown & retake deterministically).
	dlOwned := false
	for attempt := 0; attempt < 5 && !dlOwned; attempt++ {
		if _, err := engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: func() []byte { b, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"}); return b }()}); err == nil {
			for _, it := range engAdult.QueryCredentials("en", false).OwnedCredentials {
				if it.DefID == "drivers_license" {
					dlOwned = true
					break
				}
			}
		}
		if !dlOwned {
			for step := 0; step < 6; step++ {
				for len(engAdult.State.PendingInterrupts) > 0 {
					intr := engAdult.State.PendingInterrupts[0]
					r, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
					_, _ = engAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: r})
				}
				_, _ = engAdult.StepOneTick()
			}
		}
	}
	if !dlOwned {
		t.Fatal("expected drivers_license acquired after exam")
	}
	mustApply(t, engAdult, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "commuter_car"})
	mustApply(t, engAdult, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "health_plan_plus"})
	// Add a residential property via mortgage (hire via v0.8.0 interview loop so underwriting passes).
	grantDegreeForTest(engAdult, modern.DegreeBachelors, "cs_ict", "DEU")
	if !hireViaInterviewLoop(t, engAdult, "software_engineer", 0, modern.RemoteOnsite) {
		t.Fatal("expected software_engineer hire via interview loop")
	}
	mustApply(t, engAdult, sim.CmdTakeMortgage, sim.TakeMortgagePayload{
		PurchasePrice: 12_000_000, DownPayment: 4_000_000, IsPrimary: true,
	})
	for _, lang := range []string{"en", "ru"} {
		iv := engAdult.QueryItems(lang)
		if len(iv.OwnedItems) != 2 || len(iv.OwnedProperties) != 1 || len(iv.Catalog) < 10 || iv.ActivePlansCount != 1 {
			t.Fatalf("unexpected QueryItems(%s): owned=%d props=%d cat=%d plans=%d", lang, len(iv.OwnedItems), len(iv.OwnedProperties), len(iv.Catalog), iv.ActivePlansCount)
		}
		if iv.OwnedItems[0].BonusesText == "" || iv.OwnedItems[0].CategoryText == "" {
			t.Fatalf("expected non-empty bonuses & category on OwnedItems(%s): %+v", lang, iv.OwnedItems[0])
		}
		cv := engAdult.QueryCredentials(lang, false)
		if len(cv.OwnedCredentials) != 1 || cv.OwnedCredentials[0].DefID != "drivers_license" {
			t.Fatalf("unexpected QueryCredentials(%s): %+v", lang, cv.OwnedCredentials)
		}
		sv := engAdult.QuerySubscriptions(lang)
		if len(sv.ActivePlans) != 1 || sv.ActivePlans[0].DefID != "health_plan_plus" {
			t.Fatalf("unexpected QuerySubscriptions(%s): %+v", lang, sv.ActivePlans)
		}
	}
	// Verify Good/Bad sentiment Tone tagging on personal Life Story entries.
	engAdult.State.Chronicle = append(engAdult.State.Chronicle,
		kernel.ChronicleEntry{Tick: 1, Category: "career", Text: kernel.NewTextRef("modern.chron.promoted", map[string]kernel.ParamValue{"Pct": kernel.IntParam(10)})},
		kernel.ChronicleEntry{Tick: 2, Category: "health", Text: kernel.NewTextRef("modern.chron.burnout", nil)},
	)
	deskTone := engAdult.QueryDesk("en", 10)
	sawGood, sawBad := false, false
	for _, row := range deskTone.Chronicle {
		if row.Tone == "good" {
			sawGood = true
		}
		if row.Tone == "bad" {
			sawBad = true
		}
	}
	if !sawGood || !sawBad {
		t.Fatalf("expected both good and bad chronicle tones, good=%v bad=%v", sawGood, sawBad)
	}
}

func TestFormatCommandErrorLocalized(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(741, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     22,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 50_000, // $500 — cannot afford exec_coach ($5,000)
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawBuy, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "workstation_pro"})
	prevRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy})
	if prevRU.Valid {
		t.Fatal("expected unaffordable workstation_pro preview to be invalid")
	}
	if strings.Contains(prevRU.ErrorText, "sim: invalid command payload") || strings.Contains(prevRU.ErrorText, "workstation_pro") {
		t.Fatalf("expected clean localized RU error without raw prefix or internal ID, got %q", prevRU.ErrorText)
	}
	if !strings.Contains(prevRU.ErrorText, "Недостаточно средств") {
		t.Fatalf("expected Russian insufficient funds copy, got %q", prevRU.ErrorText)
	}

	prevEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuy})
	if strings.Contains(prevEN.ErrorText, "sim: invalid command payload") || !strings.Contains(prevEN.ErrorText, "Not enough cash") {
		t.Fatalf("expected clean EN error without raw prefix, got %q", prevEN.ErrorText)
	}

	// Verify v0.8.0 credential eligibility gating on exec_coaching is cleanly localized in EN & RU!
	rawCoach, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "exec_coaching"})
	prevCoachRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawCoach})
	if prevCoachRU.Valid || !strings.Contains(prevCoachRU.ErrorText, "Требования") {
		t.Fatalf("expected eligibility rejection on exec_coaching, got valid=%v err=%q", prevCoachRU.Valid, prevCoachRU.ErrorText)
	}

	// Verify CanAffordInterruptChoice gates unaffordable paid storylet choice (clinic_retreat costs $1,500, actor has $500).
	if eng.CanAffordInterruptChoice("burnout_warning", "clinic_retreat") {
		t.Fatal("expected $1,500 clinic_retreat unaffordable for $500 actor")
	}
	if !eng.CanAffordInterruptChoice("burnout_warning", "rest_unpaid") {
		t.Fatal("expected free rest_unpaid choice affordable")
	}
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_paid_gate",
		StoryletID: "burnout_warning",
		Tick:       1,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
			{ID: "clinic_retreat", Label: kernel.NewTextRef("modern.story.burnout.choice_clinic", nil)},
		},
	})
	rawPaid, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_paid_gate", ChoiceID: "clinic_retreat"})
	prevPaidEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPaid})
	prevPaidRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPaid})
	if prevPaidEN.Valid || !strings.Contains(prevPaidEN.ErrorText, "Not enough cash") || !strings.Contains(prevPaidRU.ErrorText, "Недостаточно средств") {
		t.Fatalf("expected unaffordable paid storylet choice rejected with localized EN/RU error: EN=%q RU=%q", prevPaidEN.ErrorText, prevPaidRU.ErrorText)
	}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_paid_gate", ChoiceID: "rest_unpaid"})

	// Verify rebalanced community_project (+6/+1/-4 stress) and new school_club (+4 edu/+3 rep/+3 stress) opportunity execution.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	cityID := eng.State.Entities.ByKind(kernel.KindCity)[0]
	eng.State.Opportunities = append(eng.State.Opportunities,
		kernel.Opportunity{ID: "opp_comm_full", Kind: "community_project", TargetID: cityID, Resource: "eur", ExpiresAt: 10},
		kernel.Opportunity{ID: "opp_comm_pass", Kind: "community_project", TargetID: cityID, Resource: "eur", ExpiresAt: 10},
		kernel.Opportunity{ID: "opp_club_full", Kind: "school_club", TargetID: cityID, Resource: "eur", ExpiresAt: 10},
		kernel.Opportunity{ID: "opp_club_light", Kind: "school_club", TargetID: cityID, Resource: "eur", ExpiresAt: 10},
	)
	_ = eng.QueryDesk("en", 5)
	_ = eng.QueryDesk("ru", 5)
	actor.BaseStats["core:stat:stress"] = 20
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_comm_full", ChoiceID: "full"})
	if actor.BaseStats["core:stat:stress"] != 26 {
		t.Fatalf("expected community_project full to add +6 stress (20 -> 26), got %.1f", actor.BaseStats["core:stat:stress"])
	}
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_comm_pass", ChoiceID: "pass"})
	if actor.BaseStats["core:stat:stress"] != 26 {
		t.Fatalf("expected community_project pass to cause zero free stress relief (26 -> 26), got %.1f", actor.BaseStats["core:stat:stress"])
	}
	pcActor, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	eduBefore := actor.BaseStats["core:stat:education"]
	wantEdu := eduBefore + modern.ApplySoftCapGain(eduBefore, 4, modern.EduRateMult(pcActor.Innate, pcActor.CongenitalTraits), modern.SoftCapFor(pcActor.Innate.Normalized().Intellect))
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_club_full", ChoiceID: "full"})
	if math.Abs(actor.BaseStats["core:stat:education"]-wantEdu) > 0.001 || actor.BaseStats["core:stat:stress"] != 29 {
		t.Fatalf("expected school_club full +4 soft-capped edu (%.1f) / +3 stress (26->29), got edu=%.1f stress=%.1f", wantEdu, actor.BaseStats["core:stat:education"], actor.BaseStats["core:stat:stress"])
	}
	mustApply(t, eng, sim.CmdAcceptOpportunity, sim.OpportunityPayload{OpportunityID: "opp_club_light", ChoiceID: "light"})
	if actor.BaseStats["core:stat:stress"] != 30 {
		t.Fatalf("expected school_club light +1 stress (29->30), got %.1f", actor.BaseStats["core:stat:stress"])
	}
}

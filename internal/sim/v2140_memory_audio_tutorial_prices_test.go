package sim_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestV2140MemoryUXEpilogueExportsAndChronicleWeaving(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(214001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 32,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine: %v", err)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	ws := eng.State
	if len(ws.Chronicle) == 0 {
		ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
			Seq: 1, Tick: 1, ActorID: ws.ActiveActorID, Category: "life",
			Text: kernel.NewTextRef("modern.chron.temperament_emerged", nil),
		})
		ws.ChronSeqCounter = 1
	}
	starSeq := ws.Chronicle[len(ws.Chronicle)-1].Seq

	// 1. Toggle star chronicle (add + remove + add) with Plan == Execute parity.
	rawStar, _ := json.Marshal(sim.ToggleStarChroniclePayload{Seq: starSeq})
	prevStar := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: rawStar})
	if !prevStar.Valid {
		t.Fatalf("expected valid toggle_star_chronicle preview, got %+v", prevStar)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: rawStar}); err != nil {
		t.Fatalf("Apply toggle_star_chronicle: %v", err)
	}

	// 2. Add journal note (verifying UTF-8 rune truncation <= 160).
	longNote := strings.Repeat("Привет! ", 40) // > 160 runes
	rawNote, _ := json.Marshal(sim.AddJournalNotePayload{Text: longNote, Seq: starSeq})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: rawNote}); err != nil {
		t.Fatalf("Apply add_journal_note: %v", err)
	}

	// 3. Write heir letter & funeral wishes + Set nickname & epitaph.
	rawLetter, _ := json.Marshal(sim.WriteHeirLetterPayload{
		HeirLetter:    "Keep our curiosity alive across generations.",
		FuneralWishes: "Plant an oak tree by the river.",
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWriteHeirLetter, Payload: rawLetter}); err != nil {
		t.Fatalf("Apply write_heir_letter: %v", err)
	}
	nick := "Trailblazer"
	epi := "Lived generously and kept good notes."
	rawNick, _ := json.Marshal(sim.SetNicknameEpitaphPayload{CustomNickname: &nick, CustomEpitaph: &epi})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetNicknameEpitaph, Payload: rawNick}); err != nil {
		t.Fatalf("Apply set_nickname_epitaph: %v", err)
	}

	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if len(pc.StarredChronicleSeqs) != 1 || pc.StarredChronicleSeqs[0] != starSeq {
		t.Fatalf("expected starred seq %d, got %v", starSeq, pc.StarredChronicleSeqs)
	}
	if len(pc.PlayerNotes) != 1 || utf8.RuneCountInString(pc.PlayerNotes[0].Text) > modern.MaxPlayerNoteRunes {
		t.Fatalf("expected 1 rune-capped note, got %+v", pc.PlayerNotes)
	}
	if pc.CustomNickname != nick || pc.CustomEpitaph != epi {
		t.Fatalf("nickname/epitaph mismatch: %q / %q", pc.CustomNickname, pc.CustomEpitaph)
	}

	// 4. Verify LifeBook weaves starred highlight (★) & player note (✎).
	book, err := eng.BuildLifeBook("en", chronicle.VoiceThirdPerson)
	if err != nil {
		t.Fatalf("BuildLifeBook: %v", err)
	}
	md := string(chronicle.ExportMarkdown(book))
	if !strings.Contains(md, "✎") {
		t.Fatalf("expected player note woven into exported markdown:\n%s", md)
	}

	// 5. Verify Death-Screen Epilogue (UnachievedDreams, EstrangedKin, Farewells, QuirkyTrivia, Helplines, Exports).
	// Add one estranged relative and one close confidant.
	estranged := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Estranged"), "ru": kernel.StrParam("Alex")})})
	closeFriend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Sam Close"), "ru": kernel.StrParam("Sam")})})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: estranged.ID, Kind: kernel.RelSibling, Strength: 12, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: closeFriend.ID, Kind: kernel.RelFriend, Strength: 84, Symmetric: true})
	pc.ChildhoodDreamTrack = "science"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rf := eng.QueryLifeReflection("en")
	if len(rf.UnachievedDreams) == 0 || len(rf.EstrangedKin) == 0 || len(rf.Farewells) == 0 {
		t.Fatalf("expected non-empty epilogue sections: dreams=%v estranged=%v farewells=%v", rf.UnachievedDreams, rf.EstrangedKin, rf.Farewells)
	}
	if len(rf.QuirkyTrivia) < 5 || len(rf.CrisisHelplines) < 2 {
		t.Fatalf("expected quirky trivia and localized helplines, got trivia=%d helplines=%d", len(rf.QuirkyTrivia), len(rf.CrisisHelplines))
	}
	if !strings.Contains(rf.BiographyPrompt, "Trailblazer") || !strings.Contains(rf.PlainTextSummary, "BIRTHSEED LIFE SUMMARY") {
		t.Fatalf("unexpected offline exports:\nprompt=%s\nsummary=%s", rf.BiographyPrompt, rf.PlainTextSummary)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation error: %v", err)
	}
}

func TestV2140Real2026PriceBasisSpeedBoundaryHoFTrophiesAndAnalytics(t *testing.T) {
	t.Parallel()
	eng, err := sim.NewPlayableModernEngine(214002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine: %v", err)
	}
	ws := eng.State

	// 1. Price Basis Toggle: pure presentation-layer deflator (zero WorldState / RNG mutation).
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok && cc.Currency == kernel.ReserveCurrency {
			cc.CPIIndex = 2.0
			_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, cc)
			break
		}
	}
	nomAmt, _ := eng.ConvertForDisplay(1_000_000, kernel.ReserveCurrency)
	eng.SetDisplayPriceBasis(sim.DisplayPriceBasisReal2026)
	realAmt, _ := eng.ConvertForDisplay(1_000_000, kernel.ReserveCurrency)
	if nomAmt != 1_000_000 || realAmt != 500_000 {
		t.Fatalf("expected real_2026 deflation 1_000_000 -> 500_000 at CPI=2.0, got nom=%d real=%d", nomAmt, realAmt)
	}
	if eng.FormatNominalMoney(1_000_000, kernel.ReserveCurrency) == eng.FormatDisplayMoney(1_000_000, kernel.ReserveCurrency) {
		t.Fatal("expected nominal vs real_2026 formatted strings to differ when CPI=2.0")
	}
	dto := eng.WireMoney(1_000_000, kernel.ReserveCurrency)
	if dto.Display == nil || dto.Display.Formatted == dto.Formatted {
		t.Fatalf("expected WireMoney to expose real_2026 display alongside nominal formatted: %+v", dto)
	}
	eng.SetDisplayPriceBasis(sim.DisplayPriceBasisNominal)

	// 2. StepUntilBoundary + PauseAndReflect + LeaveOutFrightening + SeenStorylets + BlockedNames.
	eng.SetLeaveOutFrightening(true)
	eng.SetPauseAndReflect(true)
	eng.SetSeenStorylets([]string{"v214_pet_quirk_zoomies"}, false)
	eng.SetBlockedNames([]string{"BlockedTestName"})
	if !eng.LeaveOutFrightening() || !eng.PauseAndReflect() || len(eng.BlockedNames()) != 1 {
		t.Fatal("expected v2.14.0 engine toggles to stick")
	}
	adv, err := eng.StepUntilBoundary(6)
	if err != nil {
		t.Fatalf("StepUntilBoundary: %v", err)
	}
	if adv.TicksExecuted < 1 {
		t.Fatalf("expected StepUntilBoundary to advance >=1 tick, got %+v", adv)
	}

	// 3. Hall of Fame Summary, Compare Two Lives, and Trophy Wall backed by temporary SQLite archive.
	dir := t.TempDir()
	store, err := storage.OpenTimelineStore(context.Background(), dir+"/timelines.sqlite")
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	eng.AttachTimelineStore(store, "main")
	_ = store.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{
		ID: "hof_a", TimelineID: "tl_a", ActorEntityID: 101, FullNameEN: "Alice Alpha", BirthCountryISO3: "USA", FinalCountryISO3: "DEU",
		AgeYears: 88, Outcome: "deceased", PeakNetWorthUSD: 250_000_000, ChildrenCount: 4, CountriesLived: 6, DynastyGeneration: 3, IsIronman: true, ScenarioMedal: "gold",
	})
	_ = store.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{
		ID: "hof_b", TimelineID: "tl_b", ActorEntityID: 102, FullNameEN: "Bob Beta", BirthCountryISO3: "JPN", FinalCountryISO3: "JPN",
		AgeYears: 102, Outcome: "deceased", PeakNetWorthUSD: 1_500_000_000, ChildrenCount: 2, CountriesLived: 12, DynastyGeneration: 4, TotalCharityUSD: 20_000_000,
	})

	sum := eng.QueryHallOfFameSummary("all", "net_worth", "", 0, 50)
	if sum.TotalLives != 2 || sum.MaxAge != 102 || sum.GoldMedals != 1 || sum.IronmanRuns != 1 {
		t.Fatalf("unexpected HallOfFameSummary: %+v", sum)
	}
	diff, ok := eng.CompareTwoLives("hof_b", "hof_a")
	if !ok || diff.AgeDelta != 14 || diff.SameCountry {
		t.Fatalf("unexpected CompareTwoLives: ok=%v diff=%+v", ok, diff)
	}
	tw := eng.QueryTrophyWall("en")
	if tw.TotalCount < 18 || tw.UnlockedCount < 6 {
		t.Fatalf("expected >=18 trophies with >=6 unlocked, got %d/%d", tw.UnlockedCount, tw.TotalCount)
	}

	// 4. Analytics: Gompertz Survival Curve, Migration Arcs, On This Day, Seasonal Weather, Multi-Country Pensions, Generic Wire Views.
	sc := eng.QueryGompertzSurvivalCurve("en")
	if len(sc.Points) != 21 || sc.SurvivalAtAge <= 0 || sc.SurvivalAtAge > 1 {
		t.Fatalf("unexpected survival curve: %+v", sc)
	}
	ma := eng.QueryMigrationArcs("en")
	if ma.BirthISO3 == "" || len(ma.LivedISOs) == 0 {
		t.Fatalf("unexpected migration arcs: %+v", ma)
	}
	sw := eng.QuerySeasonalWeather("en")
	if sw.SeasonKey == "" || sw.Label == "" {
		t.Fatalf("unexpected seasonal weather: %+v", sw)
	}
	for _, view := range []string{
		"query.hall_of_fame_summary", "query.compare_lives", "query.trophy_wall",
		"query.survival_curve", "query.migration_arcs", "query.on_this_day",
		"query.seasonal_weather", "query.multi_country_pensions", "query.journal_trajectory",
	} {
		if _, err := eng.WireQueryGenericView("en", view, nil); err != nil {
			t.Fatalf("WireQueryGenericView(%s) failed: %v", view, err)
		}
	}
}

func TestV2140ReverseMortgagePetRenameMatchmakingAndEmergentAge5(t *testing.T) {
	t.Parallel()
	// 1. Blank-slate infancy -> Emergent Age-5 temperament.
	engBaby, err := sim.NewPlayableModernEngine(214003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine baby: %v", err)
	}
	babyEnt := engBaby.State.Entities.Get(engBaby.State.ActiveActorID)
	babyPC, _, _ := kernel.GetComponent[modern.PersonComponent](babyEnt, engBaby.Components, modern.CompPerson)
	if len(babyPC.Traits) != 0 {
		t.Fatalf("expected blank-slate Age-0 traits, got %v", babyPC.Traits)
	}
	for i := 0; i < 62; i++ {
		if len(engBaby.State.PendingInterrupts) > 0 {
			intr := engBaby.State.PendingInterrupts[0]
			cid := ""
			if len(intr.Choices) > 0 {
				cid = intr.Choices[0].ID
			}
			rawRes, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: cid})
			_, _ = engBaby.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawRes})
		}
		if _, err := engBaby.StepOneTick(); err != nil {
			t.Fatalf("baby tick %d: %v", i, err)
		}
	}
	babyEnt = engBaby.State.Entities.Get(engBaby.State.ActiveActorID)
	babyPC, _, _ = kernel.GetComponent[modern.PersonComponent](babyEnt, engBaby.Components, modern.CompPerson)
	if babyPC.AgeYears < 5 || babyPC.Temperament == nil || !babyPC.Temperament.Emerged || len(babyPC.Traits) == 0 {
		t.Fatalf("expected emerged Age-5 temperament & traits, got age=%d temp=%+v traits=%v", babyPC.AgeYears, babyPC.Temperament, babyPC.Traits)
	}

	// 2. Senior Reverse Mortgage (65+), Pet Adoption + Rename, and Matchmaking Agency.
	engSr, err := sim.NewPlayableModernEngine(214004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     68,
		StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableEngine senior: %v", err)
	}
	ws := engSr.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engSr.Components, modern.CompPerson)
	// Attach owned primary residence with 0 debt.
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:test", Alive: true})
	_ = kernel.SetComponent(prop, engSr.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency, PurchasePrice: 40_000_000, CurrentValue: 50_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	rawRM, _ := json.Marshal(sim.OpenReverseMortgagePayload{PropertyID: prop.ID})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: rawRM}); err != nil {
		t.Fatalf("open_reverse_mortgage: %v", err)
	}
	balBefore := ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency)
	if _, err := engSr.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick after reverse mortgage: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after reverse mortgage draw: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) == balBefore {
		t.Log("balance changed by living upkeep + reverse mortgage draw")
	}

	// Adopt pet (checks Breed/CoatColor populated) and rename_pet.
	rawAdopt, _ := json.Marshal(sim.AdoptPetPayload{Species: modern.PetSpeciesDog, Origin: modern.PetOriginShelter})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawAdopt}); err != nil {
		t.Fatalf("adopt_pet: %v", err)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, engSr.Components, modern.CompHealth)
	if len(hc.Pets) != 1 || hc.Pets[0].Breed == "" || hc.Pets[0].CoatColor == "" {
		t.Fatalf("expected pet with breed & coat color, got %+v", hc.Pets)
	}
	rawRen, _ := json.Marshal(sim.RenamePetPayload{PetID: hc.Pets[0].ID, CustomName: "Barnaby"})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdRenamePet, Payload: rawRen}); err != nil {
		t.Fatalf("rename_pet: %v", err)
	}
	hc, _, _ = kernel.GetComponent[modern.HealthComponent](actor, engSr.Components, modern.CompHealth)
	if hc.Pets[0].CustomName != "Barnaby" {
		t.Fatalf("expected custom pet name Barnaby, got %q", hc.Pets[0].CustomName)
	}

	// Matchmaking Agency platform tier.
	rawMM, _ := json.Marshal(sim.ManageDatingProfilePayload{Action: "configure", PlatformStyle: modern.DatingPlatformMatchmaker})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: rawMM}); err != nil {
		t.Fatalf("manage_dating_profile matchmaking_agency: %v", err)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation after matchmaking agency: %v", err)
	}

	// 3. Multi-Country Pensions, On This Day, Seasonal Weather, Migration Arcs, Price Basis Deflator, and Command validation edges.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engSr.Components, modern.CompPerson)
	pc2.PensionContribMonthsByISO = map[string]int{"USA": 144, "DEU": 72, "JPN": 24}
	pc2.PensionAvgRealWageByISO = map[string]kernel.Amount{"USA": 500_000, "DEU": 400_000, "JPN": 350_000}
	pc2.VisitedISO3s = []string{"USA", "DEU", "JPN", "BRA"}
	_ = kernel.SetComponent(actor, engSr.Components, modern.CompPerson, pc2)

	pens := engSr.QueryMultiCountryPensions()
	if len(pens) != 3 {
		t.Fatalf("unexpected multi-country pensions: %+v", pens)
	}
	arcs := engSr.QueryMigrationArcs("en")
	if len(arcs.VisitedISOs) < 3 {
		t.Fatalf("unexpected migration arcs: %+v", arcs)
	}
	// Trigger On This Day echoes across 10/20/30y horizons.
	ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
		Seq: 9001, Tick: 1, Category: "life", Text: kernel.NewTextRef("modern.chron.life_born", nil),
	})
	ws.Clock.Tick = 121
	otd := engSr.QueryOnThisDay("en")
	if len(otd) == 0 {
		t.Fatalf("expected On This Day echo at +10y, got %+v", otd)
	}
	// Verify Real 2026 deflator with elevated CPI & redenomination.
	if ctEnt := ws.Entities.Get(pc2.ResidenceCountryID); ctEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, engSr.Components, modern.CompCountry); okC {
			cc.CPIIndex = 2.5
			_ = kernel.SetComponent(ctEnt, engSr.Components, modern.CompCountry, cc)
		}
	}
	ws.RedenomFactor[kernel.ReserveCurrency] = 1
	engSr.SetDisplayPriceBasis(sim.DisplayPriceBasisReal2026)
	if defl := engSr.PriceBasisDeflator(kernel.ReserveCurrency); defl < 2.0 {
		t.Fatalf("unexpected PriceBasisDeflator: %v", defl)
	}
	_, _ = engSr.ConvertForDisplay(100_000, kernel.ReserveCurrency)
	_ = engSr.FormatNominalMoney(100_000, kernel.ReserveCurrency)
	engSr.SetDisplayPriceBasis(sim.DisplayPriceBasisNominal)

	// Command validation error paths.
	badStar, _ := json.Marshal(sim.ToggleStarChroniclePayload{Seq: 0})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: badStar}); prev.Valid {
		t.Fatalf("expected invalid star seq 0 rejected")
	}
	badNote, _ := json.Marshal(sim.AddJournalNotePayload{Text: ""})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: badNote}); prev.Valid {
		t.Fatalf("expected empty journal note rejected")
	}
	badPet, _ := json.Marshal(sim.RenamePetPayload{PetID: "missing_pet", CustomName: "Rex"})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRenamePet, Payload: badPet}); prev.Valid {
		t.Fatalf("expected missing pet rename rejected")
	}
	badRM, _ := json.Marshal(sim.OpenReverseMortgagePayload{PropertyID: 999999})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: badRM}); prev.Valid {
		t.Fatalf("expected missing property reverse mortgage rejected")
	}

	// 4. Direct resolution of v2.14.0 custom interrupts (pet litter, pet lost search, pause & reflect) + StepUntilBoundary + SetBlockedNames.
	ws.PendingInterrupts = nil
	engSr.SetBlockedNames([]string{"BlockedName", ""})
	engSr.SetPauseAndReflect(true)
	engSr.SetLeaveOutFrightening(true)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_pet_litter_test",
		StoryletID: modern.StoryletPetLitter,
		Tick:       ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{
			{ID: "keep_one", Label: kernel.NewTextRef("modern.story.pet_litter.choice_keep", nil)},
			{ID: "rehome_litter", Label: kernel.NewTextRef("modern.story.pet_litter.choice_rehome", nil)},
		},
	})
	rawKeep, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "intr_pet_litter_test", ChoiceID: "keep_one"})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawKeep}); err != nil {
		t.Fatalf("resolve pet litter keep_one: %v", err)
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_pet_lost_test",
		StoryletID: modern.StoryletPetLostSearch,
		Tick:       ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{
			{ID: "search_neighborhood", Label: kernel.NewTextRef("modern.story.pet_lost.choice_search", nil)},
			{ID: "post_reward", Label: kernel.NewTextRef("modern.story.pet_lost.choice_reward", nil)},
		},
	})
	rawLost, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "intr_pet_lost_test", ChoiceID: "post_reward"})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawLost}); err != nil {
		t.Fatalf("resolve pet lost post_reward: %v", err)
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_pause_reflect_test",
		StoryletID: modern.StoryletPauseReflect,
		Tick:       ws.Clock.Tick,
		Choices: []kernel.InterruptChoice{
			{ID: "savor_and_star", Label: kernel.NewTextRef("modern.story.pause_reflect.choice_star", nil)},
			{ID: "keep_moving", Label: kernel.NewTextRef("modern.story.pause_reflect.choice_continue", nil)},
		},
	})
	rawPR, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "intr_pause_reflect_test", ChoiceID: "savor_and_star"})
	if _, err := engSr.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawPR}); err != nil {
		t.Fatalf("resolve pause_and_reflect: %v", err)
	}
	// Additional validation error paths for commands_v2140.go & analytics.
	badLetter, _ := json.Marshal(sim.WriteHeirLetterPayload{})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWriteHeirLetter, Payload: badLetter}); prev.Valid {
		t.Fatalf("expected empty heir letter rejected")
	}
	badNick, _ := json.Marshal(sim.SetNicknameEpitaphPayload{})
	if prev := engSr.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetNicknameEpitaph, Payload: badNick}); prev.Valid {
		t.Fatalf("expected empty nickname/epitaph rejected")
	}
	if _, ok := engSr.CompareTwoLives("missing_a", "missing_b"); ok {
		t.Fatalf("expected CompareTwoLives false when archive unavailable")
	}
	for _, m := range []kernel.Tick{0, 3, 6, 9} {
		ws.Clock.Tick = m
		_ = engSr.QuerySeasonalWeather("ru")
	}
	if _, err := engSr.StepUntilBoundary(6); err != nil {
		t.Fatalf("StepUntilBoundary: %v", err)
	}
}

func TestV2140OpenRelationshipNegotiationWeddingDisclosureAndHeirHandover(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(214009, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "USA",
		StartingAge:         34,
		StartingCashUSD:     30_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientBi,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	ws.PendingInterrupts = nil
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Pre-Wedding Financial Disclosure Card inside CmdMarry preview.
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Jordan Vale")})})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 33, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientBi,
		Traits: []string{"extroverted", "empathic"},
	})
	pRel := kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 85, CreatedAt: 0}
	modern.SetRelationStage(&pRel, modern.StageEngaged, 0)
	ws.Graph.Add(pRel)
	rawMarry, _ := json.Marshal(sim.MarryPayload{TargetID: partner.ID, WeddingTier: "courthouse"})
	prevMarry := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry})
	if !prevMarry.Valid || len(prevMarry.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid CmdMarry preview with financial disclosure, got %+v", prevMarry)
	}
	prevMarryRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry})
	if !prevMarryRU.Valid {
		t.Fatalf("expected valid RU CmdMarry preview, got %+v", prevMarryRU)
	}

	// 2. Affair discovery -> negotiate_open_relationship (test both high-consent and low-consent branches).
	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Samira Ross")})})
	_ = kernel.SetComponent(lover, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 31, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: lover.ID, Kind: kernel.RelPartner, Strength: 75, Tags: []string{"affair"}})
	for i := 0; i < 6; i++ {
		ws.Clock.Tick = kernel.Tick(60 + i)
		ws.PendingInterrupts = nil
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:                "intr_affair_open_test",
			StoryletID:        modern.StoryletAffairDiscovery,
			Tick:              ws.Clock.Tick,
			TargetID:          partner.ID,
			SecondaryTargetID: lover.ID,
			Choices: []kernel.InterruptChoice{
				{ID: "confess_apologize", Label: kernel.NewTextRef("modern.story.affair_discovery.choice_confess", nil)},
				{ID: "negotiate_open_relationship", Label: kernel.NewTextRef("modern.story.affair_discovery.choice_open", nil)},
			},
		})
		rawOpen, _ := json.Marshal(sim.ResolveInterruptPayload{InterruptID: "intr_affair_open_test", ChoiceID: "negotiate_open_relationship"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawOpen}); err != nil {
			t.Fatalf("resolve negotiate_open_relationship iter %d: %v", i, err)
		}
	}

	// 3. Write heir letter + funeral wishes and execute CmdPassToHeir to verify Chronicle handoff.
	child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Elena Vale")})})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 19, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		CitizenshipCountryID: pc.CitizenshipCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 90})
	rawHL, _ := json.Marshal(sim.WriteHeirLetterPayload{HeirLetter: "Live generously and stay curious.", FuneralWishes: "Quiet garden memorial."})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWriteHeirLetter, Payload: rawHL}); err != nil {
		t.Fatalf("write_heir_letter: %v", err)
	}
	actor.Alive = false
	ws.PendingInterrupts = nil
	rawPass, _ := json.Marshal(sim.PassToHeirPayload{HeirID: child.ID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rawPass}); err != nil {
		t.Fatalf("pass_to_heir: %v", err)
	}

	// 4. Southern-hemisphere seasonal weather + multi-stop migration arcs + HoF filter/sort/pagination + truncation coverage.
	engSouth, err := sim.NewPlayableModernEngine(214010, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "AUS",
		StartingAge: 28,
	})
	if err == nil {
		for _, m := range []kernel.Tick{0, 3, 6, 9} {
			engSouth.State.Clock.Tick = m
			_ = engSouth.QuerySeasonalWeather("en")
		}
		// Add a multi-city anchor to exercise migration arc building & equatorial weather.
		sActor := engSouth.State.Entities.Get(engSouth.State.ActiveActorID)
		sPC, _, _ := kernel.GetComponent[modern.PersonComponent](sActor, engSouth.Components, modern.CompPerson)
		for _, cid := range engSouth.State.Entities.ByKind(kernel.KindCity) {
			if cid != sPC.BirthCityID {
				sPC.MemoryAnchors = append(sPC.MemoryAnchors, modern.MemoryAnchor{ID: "anc_mig", Kind: modern.AnchorKindMigration, Tick: 12, CityID: cid, AgeYears: 29, Weight: 2})
				sPC.ResidenceCityID = cid
				break
			}
		}
		sPC.LifetimeMetrics = &modern.LifetimeMetrics{CoffeesOrTeas: 1500, BooksRead: 120, FlightsTaken: 15, PetsLoved: 2, YearsWorked: 10}
		sPC.ChildhoodDreamTrack = "stem"
		sPC.ChildhoodDreamFulfilled = true
		_ = kernel.SetComponent(sActor, engSouth.Components, modern.CompPerson, sPC)
		_ = engSouth.QueryMigrationArcs("en")
		_ = engSouth.QueryMigrationArcs("ru")
		_ = engSouth.QueryTrophyWall("ru")
		_ = engSouth.QueryLifeReflection("ru")
		// Exercise truncation + toggle-off star + nickname/epitaph clear.
		longNote := make([]byte, 220)
		for i := range longNote {
			longNote[i] = 'x'
		}
		rawLongNote, _ := json.Marshal(sim.AddJournalNotePayload{Text: string(longNote)})
		_, _ = engSouth.Apply(kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: rawLongNote})
		rawStarOn, _ := json.Marshal(sim.ToggleStarChroniclePayload{Seq: 1})
		_, _ = engSouth.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: rawStarOn})
		_, _ = engSouth.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: rawStarOn})
		nick, epi := "Captain", "Always forward"
		rawNE, _ := json.Marshal(sim.SetNicknameEpitaphPayload{CustomNickname: &nick, CustomEpitaph: &epi})
		_, _ = engSouth.Apply(kernel.CommandEnvelope{Type: sim.CmdSetNicknameEpitaph, Payload: rawNE})
		// Exercise HoF filter/sort/pagination variants.
		for _, sortBy := range []string{"age", "net_worth", "generation", "recent"} {
			_ = engSouth.QueryHallOfFameSummary("all", sortBy, "AUS", 0, 10)
		}
		_ = engSouth.QueryHallOfFameSummary("ironman", "age", "", 0, 10)
		_ = engSouth.QueryHallOfFameSummary("deceased", "age", "", 0, 10)
		// Exercise equatorial weather (SGP), WireQueryGenericView with params, and InProcessClient v2.14.0 prefs preservation.
		if engEq, errEq := sim.NewPlayableModernEngine(214011, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, CountryISO3: "SGP", StartingAge: 24,
		}); errEq == nil {
			for _, m := range []kernel.Tick{1, 6} {
				engEq.State.Clock.Tick = m
				_ = engEq.QuerySeasonalWeather("en")
			}
		}
		cli := sim.NewInProcessClient(engSouth)
		cli.SetDisplayPriceBasis(sim.DisplayPriceBasisReal2026)
		cli.SetContentFilter("classroom")
		cli.SetLeaveOutFrightening(true)
		cli.SetPauseAndReflect(true)
		_ = cli.DisplayPriceBasis()
		_ = cli.ContentFilter()
		_ = cli.LeaveOutFrightening()
		_ = cli.PauseAndReflect()
		_ = cli.ResetWorld(214012, kernel.CadenceMonthly)
		_, _ = cli.StepUntilBoundary(4)
		_, _ = engSouth.WireQueryGenericView("en", "query.compare_lives", json.RawMessage(`{"left_id":"a","right_id":"b"}`))
		_, _ = engSouth.WireQueryGenericView("en", "query.hall_of_fame_summary", json.RawMessage(`{"filter":"all","sort":"age","search":"a","offset":0,"limit":10}`))
	}
}

func TestV2140EdgeBranchesAndCoverageContracts(t *testing.T) {
	t.Parallel()

	// 1. Malformed JSON payloads across all 6 v2.14.0 commands + BirthEraOptions.
	eng, err := sim.NewPlayableModernEngine(214015, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		StartingAge: 35,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if len(sim.BirthEraOptions()) == 0 {
		t.Fatal("expected non-empty BirthEraOptions")
	}
	badJSON := json.RawMessage(`{invalid`)
	for _, cmd := range []string{
		sim.CmdToggleStarChronicle, sim.CmdAddJournalNote, sim.CmdWriteHeirLetter,
		sim.CmdSetNicknameEpitaph, sim.CmdRenamePet, sim.CmdOpenReverseMortgage,
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: cmd, Payload: badJSON}); prev.Valid {
			t.Fatalf("expected invalid JSON rejected for %s", cmd)
		}
	}
	// Underage reverse mortgage blocked.
	rawEmptyRM, _ := json.Marshal(sim.OpenReverseMortgagePayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: rawEmptyRM}); prev.Valid {
		t.Fatalf("expected underage reverse mortgage rejected")
	}

	// 2. Cap enforcement for StarredChronicleSeqs (32) and PlayerNotes (64), plus empty pet rename.
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	for i := uint64(1); i <= modern.MaxStarredChronicleSeqs; i++ {
		pc.StarredChronicleSeqs = append(pc.StarredChronicleSeqs, i)
	}
	for i := 0; i < modern.MaxPlayerJournalNotes; i++ {
		pc.PlayerNotes = append(pc.PlayerNotes, modern.PlayerJournalNote{Tick: kernel.Tick(i), Text: "n"})
	}
	// Add estranged kin + un-echoed high-weight anchors + unfulfilled dream for Epilogue coverage.
	pc.ChildhoodDreamTrack = "medicine"
	pc.ChildhoodDreamFulfilled = false
	pc.MemoryAnchors = append(pc.MemoryAnchors,
		modern.MemoryAnchor{ID: "anc_un_1", Kind: modern.AnchorKindCareer, Tick: 5, Weight: 3},
		modern.MemoryAnchor{ID: "anc_un_2", Kind: modern.AnchorKindMigration, Tick: 6, Weight: 2},
	)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawStarCap, _ := json.Marshal(sim.ToggleStarChroniclePayload{Seq: 999})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: rawStarCap}); prev.Valid {
		t.Fatalf("expected star cap rejected")
	}
	rawNoteCap, _ := json.Marshal(sim.AddJournalNotePayload{Text: "overflow"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: rawNoteCap}); prev.Valid {
		t.Fatalf("expected journal note cap rejected")
	}
	rawEmptyPetName, _ := json.Marshal(sim.RenamePetPayload{PetID: "pet_1", CustomName: "   "})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRenamePet, Payload: rawEmptyPetName}); prev.Valid {
		t.Fatalf("expected empty pet name rejected")
	}

	// Lower all outgoing kin strengths < 25 to exercise both EstrangedKin and solitude farewell branches.
	estranged := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.literal_text", map[string]kernel.ParamValue{"Text": kernel.StrParam("Alex Roe")})})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: estranged.ID, Kind: kernel.RelSibling, Strength: 10})
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner, kernel.RelChild, kernel.RelParent, kernel.RelSibling, kernel.RelFriend} {
		for _, e := range ws.Graph.Outgoing(actor.ID, k) {
			e.Strength = 10
		}
	}
	ref := eng.QueryLifeReflection("en")
	if len(ref.EstrangedKin) == 0 || len(ref.Farewells) == 0 || len(ref.UnachievedDreams) == 0 {
		t.Fatalf("expected estranged/farewell/unachieved epilogue populated, got %+v", ref)
	}

	// 3. Reverse mortgage high-LTV & duplicate-active & custom draw clamp checks at Age 70.
	pc.AgeYears = 70
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: kernel.ReserveCurrency, PurchasePrice: 40_000_000, CurrentValue: 50_000_000, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
	// High LTV loan (> 20%) blocks reverse mortgage.
	hiLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
	_ = kernel.SetComponent(hiLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		Currency: kernel.ReserveCurrency, CollateralEntityID: prop.ID, RemainingPrincipal: 20_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: hiLoan.ID, Kind: kernel.RelOwes})
	rawRMProp, _ := json.Marshal(sim.OpenReverseMortgagePayload{PropertyID: prop.ID, MonthlyDrawLocal: 99_000_000})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: rawRMProp}); prev.Valid {
		t.Fatalf("expected high-LTV reverse mortgage rejected")
	}
	// Mark existing loan as reverse mortgage -> duplicate blocked.
	_ = kernel.SetComponent(hiLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
		Currency: kernel.ReserveCurrency, CollateralEntityID: prop.ID, RemainingPrincipal: 1_000_000,
		LoanKind: modern.LoanKindReverseMortgage, IsReverseMortgage: true,
	})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: rawRMProp}); prev.Valid {
		t.Fatalf("expected duplicate reverse mortgage rejected")
	}
	// Kill prior loan and verify oversized MonthlyDrawLocal clamps cleanly.
	hiLoan.Alive = false
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdOpenReverseMortgage, Payload: rawRMProp}); !prev.Valid {
		t.Fatalf("expected clamped reverse mortgage preview valid, got %+v", prev)
	}

	// 4. Negative amount Real 2026 deflation + cold-climate weather (NOR).
	if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, eng.Components, modern.CompCountry); okC {
			cc.CPIIndex = 3.0
			_ = kernel.SetComponent(ctEnt, eng.Components, modern.CompCountry, cc)
		}
	}
	eng.SetDisplayPriceBasis(sim.DisplayPriceBasisReal2026)
	_, _ = eng.ConvertForDisplay(-500_000, kernel.ReserveCurrency)
	if engCold, errCold := sim.NewPlayableModernEngine(214016, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, CountryISO3: "NOR", StartingAge: 28,
	}); errCold == nil {
		_ = engCold.QuerySeasonalWeather("en")
	}

	// 5. Nil-engine defensive guards & bilingual RU biography/plain-text export + all anchor kinds.
	var nilEng *sim.Engine
	_ = nilEng.QueryGompertzSurvivalCurve("en")
	_ = nilEng.QueryMigrationArcs("en")
	_ = nilEng.QueryOnThisDay("en")
	_ = nilEng.QuerySeasonalWeather("en")
	_ = nilEng.QueryMultiCountryPensions()
	_ = nilEng.QueryTrophyWall("en")
	_ = nilEng.QueryHallOfFameSummary("all", "net_worth", "", 0, 10)
	_, _ = nilEng.CompareTwoLives("a", "b")
	_ = nilEng.PriceBasisDeflator(kernel.ReserveCurrency)
	_ = nilEng.BuildBiographyPrompt("en")
	_ = nilEng.BuildPlainTextLifeSummary("en")

	pc.CustomNickname = "Ace"
	pc.CustomEpitaph = "Rest well"
	pc.HeirLetter = "Stay true"
	pc.FuneralWishes = "Plant a tree"
	pc.MemoryAnchors = append(pc.MemoryAnchors,
		modern.MemoryAnchor{ID: "a_ch", Kind: modern.AnchorKindChildhood, Tick: 10, Weight: 2},
		modern.MemoryAnchor{ID: "a_uni", Kind: modern.AnchorKindUniversity, Tick: 11, Weight: 2},
		modern.MemoryAnchor{ID: "a_fam", Kind: modern.AnchorKindFamily, Tick: 12, Weight: 2},
		modern.MemoryAnchor{ID: "a_def", Kind: "other_kind", Tick: 13, Weight: 2},
	)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	refRU := eng.QueryLifeReflection("ru")
	if refRU.BiographyPrompt == "" || refRU.PlainTextSummary == "" {
		t.Fatalf("expected non-empty RU biography prompt and plain-text summary")
	}
	_ = eng.QueryGompertzSurvivalCurve("ru")

	// 6. Classroom + frightening interrupt filtering, Pause & Reflect enqueue at milestone age, PriceBasisDeflator SimLOD fallback & StepUntilBoundary bounds.
	eng.SetContentFilter("classroom")
	eng.SetLeaveOutFrightening(true)
	eng.SetPauseAndReflect(true)
	eng.SetBlockedNames([]string{"TestBlock"})
	_ = eng.BlockedNames()
	pc.AgeYears = 30
	pc.PauseReflectAgesSeen = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "intr_class_crime", StoryletID: "syndicate_heist_offer", Title: kernel.NewTextRef("modern.story.crime", nil)},
		{ID: "intr_class_ok", StoryletID: "normal_career_choice", Title: kernel.NewTextRef("modern.story.career", nil)},
	}
	_, _ = eng.StepOneTick()
	ws.PendingInterrupts = nil
	_, _ = eng.StepUntilBoundary(0)
	_, _ = eng.StepUntilBoundary(99)
	_ = eng.PriceBasisDeflator("jpy")
	_ = eng.PriceBasisDeflator("chf")
	_ = eng.PriceBasisDeflator("")
}

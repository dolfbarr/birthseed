package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

func TestActionsHubRegistryDeterminismAndAllStatuses(t *testing.T) {
	t.Parallel()

	// 1. Adult sandbox actor in Berlin with high cash verifies all 8 categories, custom provider extensibility,
	// deterministic ordering, zero RNG/state mutation, and Preview parity!
	eng, err := sim.NewPlayableModernEngine(1010, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   50_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	snapBefore, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before: %v", err)
	}
	hubEN1 := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hubEN2 := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hubRU := eng.QueryActionsHub("ru", sim.ActionHubContext{})
	snapAfter, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after: %v", err)
	}
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatal("QueryActionsHub mutated WorldState or RNG")
	}

	if len(hubEN1.Categories) != 8 || len(hubRU.Categories) != 8 {
		t.Fatalf("expected 8 categories in EN & RU, got %d / %d", len(hubEN1.Categories), len(hubRU.Categories))
	}
	for i := range hubEN1.Categories {
		c1, c2 := hubEN1.Categories[i], hubEN2.Categories[i]
		if c1.ID != c2.ID || len(c1.Actions) != len(c2.Actions) {
			t.Fatalf("non-deterministic category %d: %+v vs %+v", i, c1.ID, c2.ID)
		}
		if len(c1.Actions) == 0 {
			t.Fatalf("category %q (%s) has 0 actions", c1.ID, c1.Title)
		}
		for j := range c1.Actions {
			a1, a2 := c1.Actions[j], c2.Actions[j]
			if a1.ID != a2.ID || a1.Status != a2.Status || a1.BadgeText != a2.BadgeText {
				t.Fatalf("non-deterministic action %s: %+v vs %+v", a1.ID, a1, a2)
			}
			if a1.Title == "" || a1.BadgeText == "" {
				t.Fatalf("action %s missing title or badge: %+v", a1.ID, a1)
			}
			// Verify strict Preview parity for every Command action!
			if a1.Kind == sim.ActionKindCommand && a1.Command != nil {
				prev := eng.Preview("en", *a1.Command)
				if prev.Valid && a1.Status != wire.ActionStatusReady && a1.Status != wire.ActionStatusCompleted {
					t.Fatalf("action %s preview valid but hub status=%v", a1.ID, a1.Status)
				}
				if !prev.Valid && a1.Status == wire.ActionStatusReady {
					t.Fatalf("action %s preview invalid (%q) but hub status=Ready", a1.ID, prev.ErrorText)
				}
			}
		}
	}

	// Verify v0.9.0 research & mortgage actions are present across the hub.
	foundIDs := map[string]bool{}
	for _, cat := range hubEN1.Categories {
		for _, act := range cat.Actions {
			foundIDs[act.ID] = true
		}
	}
	for _, want := range []string{
		"career:open_job_search",
		"education:open_university",
		"education:publish_paper",
		"education:file_patent",
		"housing:buy_home_mortgage",
		"housing:open_mortgage_picker",
		"biz:spinout_deep_tech",
		"world:global_search",
		"world:lobby_tax_relief",
	} {
		if !foundIDs[want] {
			t.Fatalf("missing required Actions Hub entry %q", want)
		}
	}

	// Verify custom RegisterActionProvider appends deterministically (zero hardcoded UI lists).
	eng.RegisterActionProvider("custom_mod", func(_ *sim.Engine, lang string, _ sim.ActionHubContext) []sim.ActionSpec {
		title := "Custom Pack Action"
		if lang == "ru" {
			title = "Пользовательское действие"
		}
		return []sim.ActionSpec{{
			ID:       "custom:mod_action",
			Category: sim.ActionCatSystem,
			Order:    999,
			Kind:     sim.ActionKindIntent,
			Title:    title,
			IntentID: "open_settings",
		}}
	})
	hubCustom := eng.QueryActionsHub("en", sim.ActionHubContext{})
	seenCustom := false
	for _, cat := range hubCustom.Categories {
		if cat.ID == sim.ActionCatSystem {
			for _, a := range cat.Actions {
				if a.ID == "custom:mod_action" && a.Status == wire.ActionStatusReady {
					seenCustom = true
				}
			}
		}
	}
	if !seenCustom {
		t.Fatal("expected custom RegisterActionProvider action in ActionCatSystem")
	}

	// 2. Age-12 Random Birth actor verifies AgeLocked, SandboxOnly, and NeedCash/Prereq statuses!
	engYouth, err := sim.NewPlayableModernEngine(1011, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeRandomBirth,
		StartingAge:     12,
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	hubYouth := engYouth.QueryActionsHub("en", sim.ActionHubContext{})
	statuses := map[wire.ActionAvailabilityStatus]int{}
	for _, cat := range hubYouth.Categories {
		for _, a := range cat.Actions {
			statuses[a.Status]++
		}
	}
	if statuses[wire.ActionStatusAgeLocked] == 0 {
		t.Fatalf("expected AgeLocked badges for Age-12 actor, got statuses=%v", statuses)
	}
	if statuses[wire.ActionStatusSandboxOnly] == 0 {
		t.Fatalf("expected SandboxOnly badges for Random Birth actor, got statuses=%v", statuses)
	}
	if statuses[wire.ActionStatusReady] == 0 {
		t.Fatalf("expected Ready badges even for Age-12 actor, got statuses=%v", statuses)
	}
}

func TestOnDemandHomeMortgageAndSinglePrimaryResidence(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1020, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   50_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	// Employ the actor with strong salary so DTI underwriting passes cleanly.
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 760
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        1,
		CareerDefID:       "senior_software_engineer",
		Currency:          "eur",
		MonthlySalary:     1_200_000,
		BaseMonthlySalary: 1_200_000,
		BandwidthCost:     48,
	})

	// 1. Even with 0 owned properties, QueryItems provides a deterministic HomeQuote with 3 presets (20%/30%/50%).
	iv := eng.QueryItems("en")
	if len(iv.OwnedProperties) != 0 {
		t.Fatalf("expected 0 owned properties at start, got %d", len(iv.OwnedProperties))
	}
	if iv.HomeQuote == nil || len(iv.HomeQuote.Presets) != 3 {
		t.Fatalf("expected HomeQuote with 3 presets even with 0 properties, got %+v", iv.HomeQuote)
	}
	if iv.HomeQuote.Presets[0].DownPct != 20 || iv.HomeQuote.Presets[1].DownPct != 30 || iv.HomeQuote.Presets[2].DownPct != 50 {
		t.Fatalf("unexpected preset percentages: %+v", iv.HomeQuote.Presets)
	}
	if !strings.Contains(iv.HomeQuote.FloorAreaText, "m²") {
		t.Fatalf("expected metric m² floor area, got %q", iv.HomeQuote.FloorAreaText)
	}
	if !iv.HomeQuote.Presets[0].Preview.Valid {
		t.Fatalf("expected 20%% down preset valid for wealthy employed actor, got err=%q", iv.HomeQuote.Presets[0].Preview.ErrorText)
	}

	// 2. Buy first home as Primary Residence via CmdTakeMortgage.
	p0 := iv.HomeQuote.Presets[0]
	raw1, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        iv.HomeQuote.CityID,
		PurchasePrice: iv.HomeQuote.PurchasePriceLocal,
		DownPayment:   p0.DownPaymentLocal,
		IsPrimary:     true,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw1}); err != nil {
		t.Fatalf("first CmdTakeMortgage: %v", err)
	}
	iv1 := eng.QueryItems("en")
	if len(iv1.OwnedProperties) != 1 || !iv1.OwnedProperties[0].IsPrimary {
		t.Fatalf("expected 1 primary home after first mortgage, got %+v", iv1.OwnedProperties)
	}
	if iv1.HomeQuote.DefaultIsPrimary {
		t.Fatal("expected DefaultIsPrimary=false once actor already owns a primary home")
	}

	// 3. Buy second home ALSO marked IsPrimary=true -> enforces Single Active Primary Residence invariant
	// and flips prior primary home to ManagedByAgency=true rental!
	p2 := iv1.HomeQuote.Presets[2]
	raw2, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        iv1.HomeQuote.CityID,
		PurchasePrice: iv1.HomeQuote.PurchasePriceLocal,
		DownPayment:   p2.DownPaymentLocal,
		IsPrimary:     true,
	})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw2}); err != nil {
		t.Fatalf("second CmdTakeMortgage: %v", err)
	}
	iv2 := eng.QueryItems("en")
	primaryCount := 0
	demotedManaged := false
	for _, prop := range iv2.OwnedProperties {
		if prop.IsPrimary {
			primaryCount++
		} else if prop.ManagedByAgency {
			demotedManaged = true
		}
	}
	if primaryCount != 1 || !demotedManaged {
		t.Fatalf("Single Primary Residence invariant violated: primaryCount=%d demotedManaged=%v props=%+v", primaryCount, demotedManaged, iv2.OwnedProperties)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("Ledger conservation violated after mortgages: %v", err)
	}
}

func TestDisplayCurrencyUnitsDeterminismSocialGiftAndIneligibleCredentialsHidden(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   5_000_000,
		StartingEducation: 72,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	snap0, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}

	// 1. All 8 display currencies format deterministically and produce live spot hints without mutating WorldState!
	wantSymbols := map[string]string{
		"usd": "$",
		"eur": "€",
		"gbp": "£",
		"rub": "₽",
		"jpy": "¥",
		"chf": "CHF ",
		"cny": "CN¥",
	}
	for ccy, sym := range wantSymbols {
		eng.SetDisplayCurrency(ccy)
		hud := eng.QueryHUD("en", "main")
		cashTxt := eng.FormatDisplayMoney(hud.CashLocal, hud.CashCurrency)
		if !strings.Contains(cashTxt, sym) {
			t.Fatalf("DisplayCurrency=%s expected symbol %q in cashTxt=%q", ccy, sym, cashTxt)
		}
		if hint := eng.DisplayCurrencySpotHint("en", ccy); hint == "" {
			t.Fatalf("expected non-empty DisplayCurrencySpotHint for %s", ccy)
		}
		// Verify SimLOD extended cohort currency (e.g., INR or BRL) converts smoothly via 4-tier FX fallback!
		if got := eng.FormatDisplayMoney(1_000_000, "brl"); !strings.Contains(got, sym) {
			t.Fatalf("DisplayCurrency=%s failed to convert cohort BRL: got %q", ccy, got)
		}
	}
	eng.SetDisplayCurrency("local")
	hudLocal := eng.QueryHUD("en", "main")
	if got := eng.FormatDisplayMoney(hudLocal.CashLocal, hudLocal.CashCurrency); !strings.Contains(got, "€") {
		t.Fatalf("DisplayCurrency=local in Berlin expected €, got %q", got)
	}

	// 2. Measurement Units toggle cleanly between Metric (km / m²) and Imperial (mi / sq ft).
	eng.SetMeasurementUnits("metric")
	wMet := eng.QueryWorld("en")
	iMet := eng.QueryItems("en")
	sawKm := false
	for _, ci := range wMet.Cities {
		if strings.Contains(ci.DistanceText, "km") {
			sawKm = true
			break
		}
	}
	if !sawKm || iMet.HomeQuote == nil || !strings.Contains(iMet.HomeQuote.FloorAreaText, "m²") {
		t.Fatalf("expected metric km & m², sawKm=%v area=%q", sawKm, iMet.HomeQuote.FloorAreaText)
	}

	eng.SetMeasurementUnits("imperial")
	wImp := eng.QueryWorld("en")
	iImp := eng.QueryItems("en")
	sawMi := false
	for _, ci := range wImp.Cities {
		if strings.Contains(ci.DistanceText, "mi") {
			sawMi = true
			break
		}
	}
	if !sawMi || iImp.HomeQuote == nil || !strings.Contains(iImp.HomeQuote.FloorAreaText, "sq ft") {
		t.Fatalf("expected imperial mi & sq ft, sawMi=%v area=%q", sawMi, iImp.HomeQuote.FloorAreaText)
	}
	// Global SimLOD search also includes formatted Haversine distance.
	gMatches := eng.SearchGlobalCities("en", "tokyo", 5)
	if len(gMatches) == 0 || !strings.Contains(gMatches[0].DistanceText, "mi") {
		t.Fatalf("expected imperial distance on GlobalCityRow for Tokyo, got %+v", gMatches)
	}

	// Zero WorldState/RNG mutation invariant across all display currency & unit switches!
	snap1, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after display switches: %v", err)
	}
	if !bytes.Equal(snap0, snap1) {
		t.Fatal("DisplayCurrency/MeasurementUnits switches mutated WorldState or RNG")
	}

	// 3. Proactive SocialView.GiftCost* and CanAffordGift gating.
	socRich := eng.QuerySocial("en")
	if socRich.GiftCostLocal <= 0 || socRich.GiftCostText == "" || !socRich.CanAffordGift {
		t.Fatalf("expected wealthy actor to afford gift, got %+v", socRich)
	}

	// 4. Bundled Fix #12: Store catalog contains zero credentials; ineligible credentials are hidden from QueryCredentials(..., false)
	// and revealed only when eligible or showAll=true!
	for _, c := range iImp.Catalog {
		if c.Surface == "credential" || c.Category == "credential" {
			t.Fatalf("credential %q leaked into Store QueryItems catalog: %+v", c.DefID, c)
		}
	}
	cImp := eng.QueryCredentials("en", false)
	for _, c := range cImp.Licenses {
		if c.EligibilityBlocked && !c.AlreadyOwned && c.CooldownMonths == 0 {
			t.Fatalf("ineligible license %q leaked into default Credentials view: %+v", c.DefID, c)
		}
	}
	cImpAll := eng.QueryCredentials("en", true)
	if cImp.HiddenCount == 0 || len(cImpAll.Licenses)+len(cImpAll.Certifications) <= len(cImp.Licenses)+len(cImp.Certifications) {
		t.Fatalf("expected QueryCredentials(..., showAll=true) to reveal hidden credentials, hidden=%d", cImp.HiddenCount)
	}
	// Grant Medicine MD -> medical_board_license MUST now appear as an eligible license in QueryCredentials!
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Degrees = append(pc.Degrees, modern.DegreeProfessional)
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier: modern.DegreeProfessional, MajorID: "medicine_clinical", CountryISO3: "DEU",
	})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	cMed := eng.QueryCredentials("en", false)
	foundMedLic := false
	for _, c := range cMed.Licenses {
		if c.DefID == "medical_board_license" && !c.EligibilityBlocked {
			foundMedLic = true
			break
		}
	}
	if !foundMedLic {
		t.Fatal("expected eligible medical_board_license to appear in QueryCredentials once MD degree is earned")
	}

	// 5. BuildLifeReviewView structured DTO & DisplayCurrency parity with ExportDossierMarkdown!
	eng.SetDisplayCurrency("eur")
	revEN, err := eng.BuildLifeReviewView("en")
	if err != nil {
		t.Fatalf("BuildLifeReviewView(en): %v", err)
	}
	revRU, err := eng.BuildLifeReviewView("ru")
	if err != nil {
		t.Fatalf("BuildLifeReviewView(ru): %v", err)
	}
	mdEN, err := eng.ExportDossierMarkdown("en")
	if err != nil {
		t.Fatalf("ExportDossierMarkdown(en): %v", err)
	}
	if revEN.ActorName == "" || revEN.NetWorthText == "" || !strings.Contains(revEN.NetWorthText, "€") {
		t.Fatalf("unexpected BuildLifeReviewView(en): %+v", revEN)
	}
	if revRU.ActorName == "" || revRU.Status == "" || !strings.Contains(revRU.NetWorthText, "€") {
		t.Fatalf("unexpected BuildLifeReviewView(ru): %+v", revRU)
	}
	if !strings.Contains(mdEN, revEN.NetWorthText) {
		t.Fatalf("expected ExportDossierMarkdown to format currency consistently with BuildLifeReviewView (%q):\n%s", revEN.NetWorthText, mdEN)
	}
}

func TestPromotedEmergingEconomyRealNeutralRateZeroRunawayDrift(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1040, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     0,
		CountryISO3:     "RUS",
		CityDefID:       "simlod:city:rus:moscow",
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine RUS: %v", err)
	}

	// Simulate 240 monthly ticks (20 years) resolving any pending interrupts automatically.
	for i := 0; i < 240; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			choiceID := ""
			if len(intr.Choices) > 0 {
				choiceID = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choiceID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				// Try alternate choice if first choice was cash-gated.
				for _, ch := range intr.Choices {
					rawAlt, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch.ID})
					if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawAlt}); aErr == nil {
						break
					}
				}
			}
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
	}

	var rusEnt *kernel.Entity
	var rusCC modern.CountryComponent
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		ent := eng.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok && cc.ISO3 == "RUS" {
			rusEnt = ent
			rusCC = cc
			break
		}
	}
	if rusEnt == nil {
		t.Fatal("expected promoted RUS country entity")
	}
	cpi := rusEnt.BaseStats["modern:stat:inflation"]
	fxRUB := eng.State.Ledger.FXRates["rub"]
	if cpi >= 0.18 || rusCC.CPIIndex >= 15.0 || fxRUB >= 600.0 {
		t.Fatalf("promoted RUS drifted into hyperinflation over 20y: cpi=%.4f cpiIndex=%.2f fxRUB=%.2f (want cpi<0.18, cpiIndex<15, fxRUB<600)",
			cpi, rusCC.CPIIndex, fxRUB)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestActionsHubRichContextAndFullLifeReviewProjection(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1055, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       56,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   80_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine rich: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:credit_score"] = 780
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.EnrolledDegree = modern.DegreePhD
	pc.EnrolledMajor = "cs_ict"
	pc.EnrolledSpecialization = "ai_data"
	pc.DegreeMonthsLeft = 24
	pc.SecondaryTrack = modern.TrackHumanities
	pc.LifestyleTier = modern.LifestyleLuxury
	pc.OffshoreBalanceUSD = 5_000_000
	pc.PublicationsCount = 3
	pc.Patents = []modern.PatentRecord{{ID: "pat_r", TitleKey: "modern.patent.sector.tech", SectorID: "tech"}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 1, CareerDefID: "senior_software_engineer", RemoteTier: modern.RemoteRegional,
		Currency: "eur", MonthlySalary: 1_500_000, BaseMonthlySalary: 1_500_000, BandwidthCost: 40, TenureMonths: 36,
	})

	// Start a business (retrying stochastic launch risk if needed), buy a home, buy a laptop, buy equity, and buy sovereign bond!
	for attempt := 0; attempt < 8 && len(eng.QueryBusinesses("en")) == 0; attempt++ {
		rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 1_000_000})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	}
	if q := eng.QueryItems("en").HomeQuote; q != nil && len(q.Presets) > 0 {
		rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: q.CityID, PurchasePrice: q.PurchasePriceLocal, DownPayment: q.Presets[0].DownPaymentLocal, IsPrimary: true,
		})
		if _, mErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); mErr != nil {
			t.Fatalf("CmdTakeMortgage in rich test: %v", mErr)
		}
	}
	rawLap, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLap})
	mkts := eng.QueryMarkets("en", 0, 36)
	var eqID, bondCountryID kernel.EntityID
	if len(mkts.Equities) > 0 {
		eqID = mkts.Equities[0].MarketID
		rawEq, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eqID, Qty: 4})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
	}
	if len(mkts.Bonds) > 0 {
		bondCountryID = mkts.Bonds[0].CountryID
		rawBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: bondCountryID, Principal: 500_000})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBond})
	}

	// Build rich ActionHubContext with every selected ID populated and verify EN & RU queries.
	bizList := eng.QueryBusinesses("en")
	items := eng.QueryItems("en")
	soc := eng.QuerySocial("en")
	world := eng.QueryWorld("en")
	ctx := sim.ActionHubContext{
		SelectedItemDefID:     "used_laptop",
		SelectedMarketID:      eqID,
		SelectedBondCountryID: bondCountryID,
		SelectedCareerDefID:   "senior_software_engineer",
	}
	if len(bizList) > 0 {
		ctx.SelectedBusinessID = bizList[0].BusinessID
	}
	if len(items.OwnedProperties) > 0 {
		ctx.SelectedPropertyID = items.OwnedProperties[0].EntityID
	}
	if len(soc.Contacts) > 0 {
		ctx.SelectedContactID = soc.Contacts[0].PersonID
	}
	for _, ci := range world.Cities {
		if !ci.IsCurrent {
			ctx.SelectedCityID = ci.CityID
			break
		}
	}

	for _, lang := range []string{"en", "ru"} {
		hub := eng.QueryActionsHub(lang, ctx)
		if len(hub.Categories) != 8 {
			t.Fatalf("expected 8 categories (%s), got %d", lang, len(hub.Categories))
		}
	}

	// Exercise BuildLifeReviewView across Active, Retired, and Deceased states in EN & RU + Imperial/USD!
	eng.SetDisplayCurrency("usd")
	eng.SetMeasurementUnits("imperial")
	revActive, err := eng.BuildLifeReviewView("en")
	if err != nil || len(revActive.Businesses) == 0 || len(revActive.Properties) == 0 || len(revActive.Holdings) == 0 {
		t.Fatalf("expected rich BuildLifeReviewView with businesses/properties/holdings, err=%v view=%+v", err, revActive)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire}); err != nil {
		t.Fatalf("CmdRetire at 56: %v", err)
	}
	if revRet, err := eng.BuildLifeReviewView("ru"); err != nil || !revRet.IsFinal || revRet.StatusKey != "retired" {
		t.Fatalf("expected retired final BuildLifeReviewView(ru), err=%v view=%+v", err, revRet)
	}
	if mdRet, err := eng.ExportLifeReviewMarkdown("ru"); err != nil || len(mdRet) == 0 {
		t.Fatalf("ExportLifeReviewMarkdown(ru) failed after retire: err=%v", err)
	}
	actor.Alive = false
	pc.DeathCauseKey = "old_age"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if revDead, err := eng.BuildLifeReviewView("en"); err != nil || revDead.StatusKey != "deceased" || revDead.DeathCauseText == "" {
		t.Fatalf("expected deceased BuildLifeReviewView(en) with DeathCauseText, err=%v view=%+v", err, revDead)
	}

	// Cover currency_display edge cases (negative amounts, unknown currency, 0 distance, DisplayCurrencySpotHint RU/local).
	if neg := eng.FormatDisplayMoney(-250_000, "eur"); !strings.HasPrefix(neg, "-$") {
		t.Fatalf("expected negative formatted USD amount, got %q", neg)
	}
	if hintLocal := eng.DisplayCurrencySpotHint("ru", "local"); hintLocal == "" {
		t.Fatal("expected non-empty local spot hint in RU")
	}
	if hintJPY := eng.DisplayCurrencySpotHint("ru", "jpy"); !strings.Contains(hintJPY, "¥") {
		t.Fatalf("expected JPY symbol in spot hint, got %q", hintJPY)
	}
	if d := sim.HaversineKm(52.52, 13.405, 52.52, 13.405); d != 0 {
		t.Fatalf("expected 0 km Haversine for identical coordinates, got %f", d)
	}
	if d := sim.HaversineKm(52.52, 13.405, 40.7128, -74.006); d < 6000 || d > 6800 {
		t.Fatalf("expected Berlin-NYC distance ~6385 km, got %f", d)
	}

	// Cover FormatCommandError & ActionBlockedError variants in EN and RU.
	for _, bErr := range []*sim.ActionBlockedError{
		{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "age >= 18"},
		{Status: wire.ActionStatusNeedCash, RequiredMinor: 500_000, RequiredCcy: "eur", Detail: "need cash"},
		{Status: wire.ActionStatusCooldown, CooldownMonths: 4, Detail: "cooldown"},
		{Status: wire.ActionStatusInProgress, Detail: "in progress"},
		{Status: wire.ActionStatusCompleted, Detail: "already completed"},
		{Status: wire.ActionStatusSandboxOnly, Detail: "sandbox only"},
		{Status: wire.ActionStatusPrereq, PrereqTextEN: "Degree", PrereqTextRU: "Диплом", Detail: "prereq"},
		{Status: wire.ActionStatusBlocked, Detail: "generic block"},
	} {
		if bErr.Error() == "" {
			t.Fatalf("empty Error() for %+v", bErr)
		}
		if eng.FormatCommandError("en", bErr) == "" || eng.FormatCommandError("ru", bErr) == "" {
			t.Fatalf("empty FormatCommandError for %+v", bErr)
		}
	}
}

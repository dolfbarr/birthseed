package sim

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
)

func TestV450WireBridgeAndV270Views(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45002, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingAge:     32,
		StartingCashUSD: 8_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// 1. StripEventChoiceStatSpoilers & LocaleCatalogWithMorphology.
	if got := StripEventChoiceStatSpoilers("Take offer (+10% salary) ($500)"); got != "Take offer ($500)" {
		t.Fatalf("StripEventChoiceStatSpoilers = %q", got)
	}
	if got := StripEventChoiceStatSpoilers("Plain choice"); got != "Plain choice" {
		t.Fatalf("StripEventChoiceStatSpoilers plain = %q", got)
	}
	if got := StripEventChoiceStatSpoilers("()"); got != "()" {
		t.Fatalf("StripEventChoiceStatSpoilers empty parens = %q", got)
	}
	cat := eng.LocaleCatalogWithMorphology("ru")
	if cat.Lang != "ru" || len(cat.Entries) == 0 {
		t.Fatalf("LocaleCatalogWithMorphology(ru) returned %d entries", len(cat.Entries))
	}
	var nilEng *Engine
	if nc := nilEng.LocaleCatalogWithMorphology("en"); nc.Lang != "en" {
		t.Fatalf("nil LocaleCatalogWithMorphology lang = %q", nc.Lang)
	}

	// 2. WireCommandCatalogLocalized (en, ru, newborn, dead actor).
	cmdCatEN := eng.WireCommandCatalogLocalized("en")
	if len(cmdCatEN.Commands) == 0 {
		t.Fatal("expected commands in WireCommandCatalogLocalized")
	}
	cmdCatRU := eng.WireCommandCatalogLocalized("ru")
	if len(cmdCatRU.Commands) != len(cmdCatEN.Commands) {
		t.Fatalf("RU catalog size %d != EN %d", len(cmdCatRU.Commands), len(cmdCatEN.Commands))
	}

	// 3. Populate rich state for generic wire views:
	// - Owned property + active loan (query.housing, query.loans, query.balance_sheet)
	// - Frozen escrow (query.geopolitics)
	// - Abroad relative (query.remittances)
	// - Own + leverage secrets (query.secrets)
	// - Creative studio with channel + active project + catalog (query.creative_studio)
	// - JournalHistory + equity holding (WirePortfolio, query.journal_trajectory)
	// - Chronicle entry 12 ticks ago (query.on_this_day)
	// - Multi-country pensions (query.multi_country_pensions)
	// - SQLite TimelineStore with 2 HallOfFame records (query.compare_lives, query.life_reflection)
	propEnt := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindProperty, DefID: "modern:prop:condo", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("NYC Condo"), "ru": kernel.StrParam("Квартира в Нью-Йорке")}),
	})
	_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
		CityID: pc.ResidenceCityID, Currency: cc.Currency, PropertyClass: modern.PropClassResidential,
		PropertyTier: modern.TierFamily, PurchasePrice: 40_000_000, CurrentValue: 45_000_000, Condition: 92, IsPrimary: true,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})

	loanEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:mtg", Alive: true})
	_ = kernel.SetComponent(loanEnt, eng.Components, modern.CompLoan, modern.LoanComponent{
		LoanKind: modern.LoanKindMortgage, CollateralEntityID: propEnt.ID, Currency: cc.Currency,
		OriginalPrincipal: 30_000_000, RemainingPrincipal: 25_000_000, AnnualRate: 0.055, RemainingMonths: 300,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: loanEnt.ID, Kind: kernel.RelOwes})

	// Equity holding for WirePortfolio.
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mEnt := ws.Entities.Get(mid)
		if mEnt != nil && mEnt.Alive {
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: mid, Kind: kernel.RelOwns,
				Meta: map[string]float64{"qty_millis": 10000, "cost_basis": 1_000_000},
			})
			break
		}
	}

	// Abroad relative for query.remittances.
	var foreignCountryID, foreignCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); okC && ci.CountryID != pc.ResidenceCountryID {
			foreignCityID = cid
			foreignCountryID = ci.CountryID
			break
		}
	}
	if foreignCityID != 0 {
		relEnt := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:abroad", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Abroad Sibling"), "ru": kernel.StrParam("Брат за рубежом")}),
		})
		_ = kernel.SetComponent(relEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, ResidenceCityID: foreignCityID, ResidenceCountryID: foreignCountryID,
			FullNameEN: "Abroad Sibling", FullNameRU: "Брат за рубежом",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: relEnt.ID, Kind: kernel.RelSibling, Strength: 75})
	}

	// Secrets store (own + leverage).
	secPool := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: modern.SecretsPoolDefID, Alive: true})
	_ = kernel.SetComponent(secPool, eng.Components, modern.CompSecrets, modern.SecretsStoreComponent{
		Secrets: []modern.SecretRecord{
			{ID: "sec_own", Kind: modern.SecretKindUndeclaredOffshore, SubjectID: actor.ID, Severity: 70, HolderIDs: []kernel.EntityID{actor.ID}},
			{ID: "sec_lev", Kind: modern.SecretKindHiddenAffair, SubjectID: foreignCityID, Severity: 60, HolderIDs: []kernel.EntityID{actor.ID}},
		},
	})

	// Creative studio component.
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCreative, modern.CreativeStudioComponent{
		Channel: &modern.CreatorChannelState{
			Subscribers: 125_000, Active: true,
		},
		ActiveProject: &modern.CreativeProject{
			ID: "proj_1", Medium: modern.CreativeMediumFilm, BudgetUSD: 500_000, MonthsDone: 3, MonthsTotal: 8, QualityScore: 78,
		},
		Catalog: []modern.CreativeWorkRecord{
			{ID: "work_1", Medium: modern.CreativeMediumMusicAlbum, QualityScore: 88, LifetimeRevenueUSD: 1_500_000},
		},
		TotalAwards: 2,
	})

	// Frozen escrow + journal history + pensions + planned action + chronicle 12 ticks ago.
	ws.Clock.Tick = 24
	pc.FrozenEscrowByCcy = map[kernel.ResourceID]kernel.Amount{"eur": 250_000}
	pc.JournalHistory = []modern.JournalPoint{
		{Tick: 12, AgeYears: 31, Health: 88, Stress: 24, NetWorthUSD: 4_000_000_00},
		{Tick: 24, AgeYears: 32, Health: 86, Stress: 28, NetWorthUSD: 8_000_000_00},
	}
	pc.PensionContribMonthsByISO = map[string]int{"USA": 48, "DEU": 36}
	pc.VisitedISO3s = []string{"USA", "DEU", "JPN"}
	pc.MemoryAnchors = []modern.MemoryAnchor{
		{ID: "anc_1", Kind: "career", Tag: "first_job", Tick: 12, AgeYears: 31, CityID: pc.ResidenceCityID, Echoed: true},
	}
	pc.Autopilot.PausedReasonKey = "modern.autopilot.pause.interrupt"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	ws.Chronicle = append(ws.Chronicle, kernel.ChronicleEntry{
		Tick: 12, Category: "life", Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Memorable day"), "ru": kernel.StrParam("Памятный день")}),
	})

	// Attach SQLite TimelineStore with 2 HallOfFame records for query.compare_lives & query.life_reflection.
	storeDir := t.TempDir()
	ts, err := storage.OpenTimelineStore(context.Background(), filepath.Join(storeDir, "timelines.sqlite"))
	if err != nil {
		t.Fatalf("OpenTimelineStore: %v", err)
	}
	defer func() { _ = ts.Close() }()
	for i, name := range []string{"Run Alpha", "Run Beta"} {
		if err := ts.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{
			TimelineID:      "tl_" + name,
			ActorEntityID:   kernel.EntityID(i + 1),
			Seed:            uint64(100 + i),
			FullNameEN:      name,
			FullNameRU:      name,
			AgeYears:        70 + i*5,
			PeakNetWorthUSD: kernel.Amount((i + 1) * 2_000_000_00),
		}); err != nil {
			t.Fatalf("UpsertHallOfFame(%s): %v", name, err)
		}
	}
	eng.timelineStore = ts

	// Exercise all target WireQueryGenericView views in EN and RU.
	views := []struct {
		name   string
		params json.RawMessage
	}{
		{"query.property_quote", json.RawMessage(`{"property_class":"residential","property_tier":"condo"}`)},
		{"query.sfc_ledger", nil},
		{"query.geopolitics", nil},
		{"query.remittances", nil},
		{"query.secrets", nil},
		{"query.housing", nil},
		{"query.life_reflection", nil},
		{"query.compare_lives", nil},
		{"query.planned_actions", nil},
		{"query.creative_studio", nil},
		{"query.credentials", nil},
		{"query.migration_arcs", nil},
		{"query.on_this_day", nil},
		{"query.multi_country_pensions", nil},
		{"query.journal_trajectory", json.RawMessage(`{"horizon":"all"}`)},
		{"query.inventor_lab", nil},
		{"query.sports_career", nil},
		{"query.garage", nil},
		{"query.gambling", nil},
		{"query.agency_rhythm", nil},
		{"query.sanctuary", nil},
		{"query.autopilot", nil},
		{"query.global_cities", json.RawMessage(`{"region_filter":"core","limit":5}`)},
		{"query.global_cities", json.RawMessage(`{"region_filter":"world","limit":5}`)},
		{"query.balance_sheet", nil},
		{"query.tax_breakdown", nil},
		{"query.loans", nil},
		{"query.identity", nil},
		{"query.education", nil},
		{"query.character", nil},
		{"query.actions_hub", nil},
		{"query.life_summary", nil},
	}
	for _, vc := range views {
		dto, err := eng.WireQueryGenericView("en", vc.name, vc.params)
		if err != nil {
			t.Fatalf("WireQueryGenericView(en, %s): %v", vc.name, err)
		}
		if dto.View != vc.name {
			t.Fatalf("view name mismatch: got %q want %q", dto.View, vc.name)
		}
	}
	if _, err := eng.WireQueryGenericView("ru", "query.life_reflection", nil); err != nil {
		t.Fatalf("WireQueryGenericView(ru, query.life_reflection): %v", err)
	}
	if _, err := eng.WireQueryGenericView("en", "query.nonexistent_view", nil); err == nil {
		t.Fatal("expected error for unknown generic view")
	}

	// 4. WireInterrupts: empty StoryletID notice + bundle storylet + cash=0 disabled + autopilot paused.
	var anyStoryletID string
	for id, st := range eng.Bundle.Storylets {
		if len(st.Choices) > 0 {
			anyStoryletID = id
			break
		}
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{
		{ID: "intr_notice", StoryletID: "", Title: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Notice"), "ru": kernel.StrParam("Уведомление")})},
		{ID: "intr_bundle", StoryletID: anyStoryletID, Amount: 999_999_999_999, Resource: cc.Currency},
	}
	intrs := eng.WireInterrupts("en")
	if len(intrs) != 2 {
		t.Fatalf("WireInterrupts len = %d want 2", len(intrs))
	}

	// 5. WireScenarios, WireOpportunities, WirePortfolio, WireExportBiography.
	if sc := eng.WireScenarios("en"); len(sc) == 0 {
		t.Fatal("expected non-empty WireScenarios")
	}
	_ = eng.WireOpportunities("en")
	pf := eng.WirePortfolio("en")
	if len(pf.Holdings) == 0 {
		t.Fatal("expected equity holding in WirePortfolio")
	}
	bioMD, err := eng.WireExportBiography(wire.ExportBiographyRequestDTO{Lang: "en", Format: ""})
	if err != nil || bioMD.Markdown == "" {
		t.Fatalf("WireExportBiography markdown: err=%v len=%d", err, len(bioMD.Markdown))
	}
	bioJSON, err := eng.WireExportBiography(wire.ExportBiographyRequestDTO{Lang: "ru", Format: "json"})
	if err != nil || bioJSON.Book == nil {
		t.Fatalf("WireExportBiography json: err=%v book=%v", err, bioJSON.Book)
	}

	// 6. WireCommandCatalogLocalized on dead actor & newborn paths.
	pc.AgeYears = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	catBaby := eng.WireCommandCatalogLocalized("en")
	foundAgeLocked := false
	for _, c := range catBaby.Commands {
		if c.Status == wire.ActionStatusAgeLocked {
			foundAgeLocked = true
			break
		}
	}
	if !foundAgeLocked {
		t.Fatal("expected age-locked commands for newborn")
	}
	actor.Alive = false
	catDead := eng.WireCommandCatalogLocalized("en")
	if len(catDead.Commands) == 0 {
		t.Fatal("expected commands for dead actor")
	}
}

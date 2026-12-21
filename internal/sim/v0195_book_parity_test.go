package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV0195RecordWorldChronicleRetentionAndDeskSeparation(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19521, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID

	var deuCountryID, otherCountryID, berlinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok {
			switch cc.ISO3 {
			case "DEU":
				deuCountryID = cid
			case "USA":
				otherCountryID = cid
			}
		}
	}
	if otherCountryID == 0 {
		otherCountryID = deuCountryID
	}
	for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
		if cEnt := ws.Entities.Get(cityID); cEnt != nil && cEnt.DefID == "modern:city:berlin" {
			berlinID = cityID
			break
		}
	}

	ctx := kernel.TickContext{
		State:      ws,
		Components: eng.Components,
	}

	// 1. Append personal beats across categories previously dropped by coarse category filtering.
	personalEntries := []struct {
		cat string
		ref kernel.TextRef
	}{
		{"tech", kernel.NewTextRef("modern.chron.biotech_therapy", map[string]kernel.ParamValue{"Years": kernel.IntParam(3)})},
		{"market", kernel.NewTextRef("modern.chron.bond_bought", map[string]kernel.ParamValue{"Country": kernel.EntityParam(deuCountryID)})},
		{"world", kernel.NewTextRef("modern.chron.world_inflation_hit", map[string]kernel.ParamValue{"Country": kernel.EntityParam(deuCountryID), "Pct": kernel.IntParam(7), "City": kernel.EntityParam(berlinID)})},
		{"politics", kernel.NewTextRef("modern.chron.civic_elected", map[string]kernel.ParamValue{"Title": kernel.StrParam("Senator"), "Country": kernel.EntityParam(deuCountryID)})},
		{"business", kernel.NewTextRef("modern.chron.firm_bankrupt", map[string]kernel.ParamValue{"Firm": kernel.StrParam("TestCo GmbH")})},
		{"social", kernel.NewTextRef("modern.chron.divorced_settlement", map[string]kernel.ParamValue{"Target": kernel.StrParam("Julia Becker"), "Mode": kernel.RefParam(kernel.NewTextRef("modern.divorce.mode.amicable", nil)), "Settlement": kernel.MoneyValParam(150_000, "eur")})},
		{"social", kernel.NewTextRef("modern.chron.child_born_v122", map[string]kernel.ParamValue{"Target": kernel.StrParam("Julia Becker"), "Count": kernel.IntParam(1)})},
		{"legal", kernel.NewTextRef("modern.chron.witness_protection_active", map[string]kernel.ParamValue{"Alias": kernel.StrParam("Mark Vance"), "City": kernel.EntityParam(berlinID)})},
	}
	for _, pe := range personalEntries {
		ctx.RecordChronicle(pe.cat, pe.ref, nil)
	}

	// 2. Flood 250 global world news entries (including politics election/capital_controls and market firm_bankrupt).
	for i := 0; i < 250; i++ {
		key := "modern.chron.election"
		cat := "politics"
		params := map[string]kernel.ParamValue{
			"Country":   kernel.EntityParam(otherCountryID),
			"Coalition": kernel.RefParam(kernel.NewTextRef("modern.coalition.centrist", nil)),
		}
		switch i % 3 {
		case 1:
			key = "modern.chron.capital_controls"
			params = map[string]kernel.ParamValue{"Country": kernel.EntityParam(otherCountryID), "Rate": kernel.IntParam(10)}
		case 2:
			key = "modern.chron.policy_rate"
			cat = "macro"
			params = map[string]kernel.ParamValue{"Country": kernel.EntityParam(otherCountryID), "NewRate": kernel.StrParam("4.50")}
		}
		rec := ctx.RecordWorldChronicle(cat, kernel.NewTextRef(key, params), nil)
		if rec.ActorID != 0 {
			t.Fatalf("expected RecordWorldChronicle ActorID == 0, got %d", rec.ActorID)
		}
	}

	worldCount := 0
	personalSeen := make(map[string]bool)
	for _, entry := range ws.Chronicle {
		if kernel.IsWorldNewsEntry(entry) {
			worldCount++
		} else if entry.ActorID == actorID {
			personalSeen[entry.Text.Key] = true
		}
	}
	limit := ws.MaxWorldNews
	if limit <= 0 {
		limit = 200
	}
	if worldCount > limit+16 {
		t.Fatalf("expected WorldNews count <= %d (limit+hysteresis), got %d", limit+16, worldCount)
	}
	for _, pe := range personalEntries {
		if !personalSeen[pe.ref.Key] {
			t.Fatalf("personal entry %q was evicted or misclassified as world news", pe.ref.Key)
		}
	}

	// 3. QueryDesk Life Story includes personal civic/business/biotech/world beats and excludes foreign elections.
	desk := eng.QueryDesk("en", 50)
	deskKeys := make(map[string]bool)
	var deskTexts strings.Builder
	for _, row := range desk.Chronicle {
		deskKeys[row.Text] = true
		deskTexts.WriteString(row.Text + "\n")
	}
	dStr := deskTexts.String()
	if !strings.Contains(dStr, "TestCo GmbH") || !strings.Contains(dStr, "Senator") || !strings.Contains(dStr, "longevity therapy") {
		t.Fatalf("Desk Life Story dropped personal business/civic/biotech entries:\n%s", dStr)
	}
	if strings.Contains(dStr, "capital controls") || strings.Contains(dStr, "general election") {
		t.Fatalf("Desk Life Story leaked global world news:\n%s", dStr)
	}

	// 4. BuildLifeBook (RU 2p) excludes foreign election/capital_controls while rendering WITSEC, divorce settlement & child_born_v122 cleanly.
	bookRU, err := eng.BuildLifeBook("ru", chronicle.VoiceSecondPerson)
	if err != nil {
		t.Fatalf("BuildLifeBook: %v", err)
	}
	mdRU := string(chronicle.ExportMarkdown(bookRU))
	if i18n.HasUnresolvedMarkers(mdRU) {
		t.Fatalf("unresolved marker in RU LifeBook:\n%s", mdRU)
	}
	if strings.Contains(mdRU, "выборы") || strings.Contains(mdRU, "валютный контроль") {
		t.Fatalf("foreign election / capital_controls leaked into RU LifeBook:\n%s", mdRU)
	}
	if !strings.Contains(mdRU, "Mark Vance") || !strings.Contains(mdRU, "Julia Becker") || !strings.Contains(mdRU, "TestCo GmbH") {
		t.Fatalf("expected WITSEC / divorce / player firm_bankrupt in RU LifeBook:\n%s", mdRU)
	}
	for _, bad := range []string{"Вы родился", "Вы окончил", "Вы подошёл", "Весной 2026 года,"} {
		if strings.Contains(mdRU, bad) {
			t.Fatalf("RU 2p book contains prohibited %q:\n%s", bad, mdRU)
		}
	}
}

func TestV0195StatePensionStartedOneShotEmission(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19522, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         67,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     2_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	mustApply(t, eng, sim.CmdRetire, struct{}{})

	// Advance 2 monthly ticks (clearing random interrupts so tick progression completes cleanly).
	for step := 0; step < 2; step++ {
		eng.State.PendingInterrupts = nil
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance step %d: %v", step, err)
		}
	}

	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !okPC || !pc.StatePensionStarted {
		t.Fatalf("expected pc.StatePensionStarted == true after positive state pension payout at age 67, got ok=%v flag=%v", okPC, pc.StatePensionStarted)
	}

	count := 0
	for _, entry := range eng.State.Chronicle {
		if entry.Text.Key == "modern.chron.state_pension_started" {
			count++
			for _, lang := range []string{"en", "ru"} {
				txt := eng.RenderTextRefAtTick(lang, entry.Text, entry.Tick)
				if txt == "" || strings.Contains(txt, "[missing:") || i18n.HasUnresolvedMarkers(txt) {
					t.Fatalf("state_pension_started rendered poorly in %s: %q", lang, txt)
				}
			}
		}
	}
	if count != 1 {
		t.Fatalf("expected exact one-shot state_pension_started emission across 2 ticks, got count=%d", count)
	}
}

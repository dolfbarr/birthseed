package sim_test

import (
	"errors"
	"path/filepath"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/storage"
)

func TestV200SciFiStarterPack120TickSoakDeterminismAndZeroUSDLeakage(t *testing.T) {
	t.Parallel()

	sciDir := filepath.Join("..", "..", "examples", "packs", "scifi-sol-starter")
	cfg := sim.PackLoadConfig{PackDirs: []string{sciDir}}

	rep, err := sim.RunPackCheck(cfg, sim.PackCheckOptions{})
	if err != nil {
		t.Fatalf("RunPackCheck(scifi-sol-starter): %v", err)
	}
	if !rep.OK || rep.ReserveCurrency != "credits" {
		t.Fatalf("unexpected packcheck report: %+v", rep)
	}

	runOnce := func() ([]byte, *sim.Engine) {
		opts := sim.DefaultLaunchOptions()
		opts.StartingAge = 20
		eng, err := sim.NewPlayableEngineFromPackConfig(cfg, 224001, kernel.TurnCadence(2), opts)
		if err != nil {
			t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
		}
		if eng.State.ReserveCurrency() != "credits" {
			t.Fatalf("expected reserve currency credits, got %s", eng.State.ReserveCurrency())
		}
		if _, hasUSD := eng.State.Ledger.Defs["usd"]; hasUSD {
			t.Fatalf("usd leaked into standalone scifi ledger defs")
		}
		for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
			if cEnt := eng.State.Entities.Get(cid); cEnt != nil && cEnt.DefID == "modern:country:usa" {
				t.Fatalf("modern USA leaked into standalone scifi world")
			}
		}

		for i := 0; i < 120; i++ {
			for len(eng.State.PendingInterrupts) > 0 {
				intr := eng.State.PendingInterrupts[0]
				choiceID := ""
				if len(intr.Choices) > 0 {
					choiceID = intr.Choices[0].ID
				}
				payload, _ := sim.MarshalPayload(map[string]any{"interrupt_id": intr.ID, "choice_id": choiceID})
				if _, err := eng.Apply(kernel.CommandEnvelope{
					SeqNo:   eng.NextCommandSeq(),
					Tick:    eng.State.Clock.Tick,
					Type:    "resolve_interrupt",
					Payload: payload,
				}); err != nil {
					t.Fatalf("resolve_interrupt %s failed at tick %d: %v", intr.ID, i, err)
				}
			}
			if _, err := eng.StepOneTick(); err != nil {
				t.Fatalf("tick %d failed: %v", i, err)
			}
			if err := eng.State.Ledger.VerifyConservation(); err != nil {
				t.Fatalf("conservation failed at tick %d: %v", i, err)
			}
		}
		snap, err := eng.EncodeSnapshot()
		if err != nil {
			t.Fatalf("EncodeSnapshot: %v", err)
		}
		return snap, eng
	}

	snapA, engA := runOnce()
	snapB, _ := runOnce()
	if string(snapA) != string(snapB) {
		t.Fatalf("standalone scifi 120-tick soak is non-deterministic")
	}

	// Reload snapshot and verify conservation + wire workstation projection.
	engReload, err := sim.NewEngineFromPackConfig(cfg, 1, kernel.TurnCadence(2))
	if err != nil {
		t.Fatalf("NewEngineFromPackConfig(reload): %v", err)
	}
	if _, err := engReload.LoadSnapshot(snapA); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if err := engReload.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("post-reload conservation failed: %v", err)
	}
	if engReload.State.ReserveCurrency() != "credits" {
		t.Fatalf("expected reloaded reserve currency credits, got %s", engReload.State.ReserveCurrency())
	}

	// Verify wire bridge projections on both scifi and modern bundles.
	wb := engA.WireWorkstationBundle("en", "tl-scifi", nil)
	if wb.Overview.ReserveCurrency != "credits" || len(wb.Countries) != 2 {
		t.Fatalf("unexpected scifi workstation bundle: reserve=%s countries=%d", wb.Overview.ReserveCurrency, len(wb.Countries))
	}
	loc := engA.LocaleCatalogWithMorphology("en")
	if len(loc.Entries) == 0 || loc.LocaleHash == "" {
		t.Fatalf("expected non-empty LocaleCatalogWithMorphology")
	}
	cat := engA.WireCommandCatalog()
	if cat.WireVersion != wire.WireVersion || len(cat.Commands) < 20 {
		t.Fatalf("unexpected command catalog size: %d", len(cat.Commands))
	}
	bio, err := engA.WireExportBiography(wire.ExportBiographyRequestDTO{Lang: "en", Format: "json"})
	if err != nil || bio.Book == nil {
		t.Fatalf("WireExportBiography json failed: %v", err)
	}
	for _, view := range []string{"query.cashflow", "query.housing", "query.businesses", "query.education", "query.family_office", "query.geopolitics", "query.remittances", "query.secrets", "query.crime_legal", "query.civic", "query.retirement", "query.items", "query.bucket_list", "query.planner_visa", "query.planner_city_compare", "query.planner_tax_fire"} {
		if _, err := engA.WireQueryGenericView("en", view, nil); err != nil {
			t.Fatalf("WireQueryGenericView(%s) failed: %v", view, err)
		}
	}
	if _, err := engA.WireQueryGenericView("en", "query.unknown_xyz", nil); err == nil {
		t.Fatalf("expected error for unknown generic view")
	}
	// Verify v2.3.0 F3 multi-era WorldRuleset parity on scifi-sol-starter:
	// custom display currencies (credits, luna_marks), offshore jurisdiction (LUN),
	// energy exporters (SOL), trade-war poles ([SOL, LUN]), sanctioned hard ban (XEN),
	// citizenship tax (SOL), and angel/LP thresholds.
	availCcy := engA.AvailableDisplayCurrencies()
	if len(availCcy) < 3 || availCcy[1].Code != "credits" || availCcy[2].Code != "luna_marks" {
		t.Fatalf("expected scifi ruleset display currencies [local, credits, luna_marks], got %+v", availCcy)
	}
	engA.SetDisplayCurrency("luna_marks")
	if engA.DisplayCurrency() != "luna_marks" {
		t.Fatalf("expected ruleset display currency luna_marks, got %q", engA.DisplayCurrency())
	}
	rs := engA.Bundle.RulesetDef
	if rs == nil || !rs.IsOffshoreJurisdiction("LUN") || rs.IsOffshoreJurisdiction("CHE") {
		t.Fatalf("expected only LUN offshore jurisdiction in scifi ruleset, got %+v", rs)
	}
	if !rs.IsEnergyExporter("SOL") || rs.IsEnergyExporter("USA") {
		t.Fatalf("expected only SOL energy exporter in scifi ruleset")
	}
	if !rs.IsSanctionedHardBan("XEN") || rs.IsSanctionedHardBan("PRK") {
		t.Fatalf("expected only XEN sanctioned hard ban in scifi ruleset")
	}
	if rs.EffectiveAngelMinNetWorth() != 15_000_000 || rs.EffectiveLPMinNetWorth() != 60_000_000 {
		t.Fatalf("expected scifi angel/LP thresholds 15M/60M, got %d/%d", rs.EffectiveAngelMinNetWorth(), rs.EffectiveLPMinNetWorth())
	}
	if _, hasSOLCBT := rs.CitizenshipTaxRuleForISO("SOL"); !hasSOLCBT {
		t.Fatalf("expected SOL citizenship tax rule in scifi ruleset")
	}
	if _, hasUSCBT := rs.CitizenshipTaxRuleForISO("USA"); hasUSCBT {
		t.Fatalf("modern USA citizenship tax leaked into standalone scifi ruleset")
	}
	if engA.State.Clock.TicksPerYearInt() != 10 {
		t.Fatalf("expected 10-decacycle calendar, got %d ticks/yr", engA.State.Clock.TicksPerYearInt())
	}

	engA.SetDisplayCurrency("eur")
	mWithDisp := engA.WireMoney(500_000, "credits")
	if mWithDisp.Display == nil || mWithDisp.Display.Resource != "eur" {
		t.Fatalf("expected display money conversion to eur, got %+v", mWithDisp)
	}
	if _, err := sim.ParseLaunchOptionsDTO(wire.LaunchOptionsDTO{
		Mode: "custom_birth", BirthRegion: "europe", StartingAge: 22, StartingCashMinor: "123456", Ironman: true,
	}); err != nil {
		t.Fatalf("ParseLaunchOptionsDTO valid failed: %v", err)
	}
	if _, err := sim.ParseLaunchOptionsDTO(wire.LaunchOptionsDTO{StartingCashMinor: "bad"}); err == nil {
		t.Fatalf("expected ParseLaunchOptionsDTO bad cash error")
	}
	tmDTO := sim.TimelineMetaToWire(storage.TimelineMeta{ID: "tl1", Name: "Main", Seed: 77})
	if tmDTO.ID != "tl1" || tmDTO.Seed != "77" {
		t.Fatalf("unexpected TimelineMetaToWire: %+v", tmDTO)
	}
	if sim.MapErrorToWireCode(nil) != 0 ||
		sim.MapErrorToWireCode(sim.ErrPendingInterrupt) != wire.CodeInterruptPending ||
		sim.MapErrorToWireCode(sim.ErrUnknownCommand) != wire.CodeMethodNotFound ||
		sim.MapErrorToWireCode(sim.ErrInvalidCommand) != wire.CodeInvalidParams ||
		sim.MapErrorToWireCode(storage.ErrTimelineNotFound) != wire.CodeTimelineNotFound ||
		sim.MapErrorToWireCode(storage.ErrPackHashMismatch) != wire.CodePackHashMismatch ||
		sim.MapErrorToWireCode(storage.ErrIronmanForkForbidden) != wire.CodeIronmanForbidden ||
		sim.MapErrorToWireCode(errors.New("other")) != wire.CodeSimBlocked {
		t.Fatalf("MapErrorToWireCode returned unexpected wire code")
	}
	if _, err := sim.RunPackCheck(sim.PackLoadConfig{PackDirs: []string{filepath.Join(t.TempDir(), "missing")}}, sim.PackCheckOptions{}); err == nil {
		t.Fatalf("expected RunPackCheck error on missing dir")
	}
	if _, err := engA.WireExportBiography(wire.ExportBiographyRequestDTO{Lang: "en", Format: "md"}); err != nil {
		t.Fatalf("WireExportBiography md failed: %v", err)
	}
}

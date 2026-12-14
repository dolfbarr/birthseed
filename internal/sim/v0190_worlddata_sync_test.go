package sim_test

import (
	"context"
	"path/filepath"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
	"birthseed/packs"
)

func TestV0190ZeroDriftSyncGuardAndSQLiteV3RoundTrip(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(19001, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}
	bundle := sim.BuildFullWorldDataBundleV3()
	snap := sim.BuildPackSyncSnapshot(bundle, bundle.SchemaDigest)
	if err := packs.CheckWithWorldData(eng.Bundle, snap); err != nil {
		t.Fatalf("CheckWithWorldData failed (drift between packs/ and worlddata v3): %v", err)
	}

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "worlddata_v3.sqlite")
	if err := storage.WriteWorldDataSQLiteV3(ctx, dbPath, bundle); err != nil {
		t.Fatalf("WriteWorldDataSQLiteV3: %v", err)
	}
	store, err := storage.OpenWorldDataStore(ctx, dbPath)
	if err != nil {
		t.Fatalf("OpenWorldDataStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	gotDigest, err := store.SchemaDigest(ctx)
	if err != nil || gotDigest != bundle.SchemaDigest {
		t.Fatalf("SQLite SchemaDigest = (%q, %v), want %q", gotDigest, err, bundle.SchemaDigest)
	}
	counts, err := store.ReadV3RefCounts(ctx)
	if err != nil {
		t.Fatalf("ReadV3RefCounts: %v", err)
	}
	for tbl, cnt := range counts {
		if cnt <= 0 {
			t.Fatalf("expected non-empty v3 ref table %s, got %d rows", tbl, cnt)
		}
	}
	if counts["country_religion_profiles"] != 186 || counts["country_education_tuition"] != 186 ||
		counts["country_conscription"] != 186 || counts["country_mobility"] != 186 {
		t.Fatalf("expected 186-country exact ref table rows, got %+v", counts)
	}

	engStore, err := sim.NewPlayableModernEngine(19002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     22,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(store): %v", err)
	}
	if err := engStore.InitSimLODFromStore(ctx, store); err != nil {
		t.Fatalf("InitSimLODFromStore: %v", err)
	}

	// Promote Brazil via PromoteAndRelocatePayload and verify non-synthesized macro targets & v3 scalars/hazards.
	if err := engStore.State.Ledger.Mint(0, engStore.State.ActiveActorID, "usd", 2_000_000, "test_seed"); err != nil {
		t.Fatalf("Mint: %v", err)
	}
	grantTestWorkVisas(t, engStore, "BRA")
	cmd := kernel.CommandEnvelope{
		Type:    sim.CmdPromoteAndRelocate,
		Payload: simMustMarshal(t, sim.PromoteAndRelocatePayload{GlobalCityID: "world:city:bra_sao_paulo"}),
	}
	if _, err := engStore.Apply(cmd); err != nil {
		t.Fatalf("CmdPromoteAndRelocate BRA failed: %v", err)
	}
	var braCC modern.CountryComponent
	var foundBRA bool
	for _, cid := range engStore.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](engStore.State.Entities.Get(cid), engStore.Components, modern.CompCountry)
		if ok && cc.ISO3 == "BRA" {
			braCC = cc
			foundBRA = true
			break
		}
	}
	if !foundBRA || braCC.InformalEmpRate < 0.30 || braCC.HomicideRatePer100K < 15.0 || braCC.ExitTaxThreshold != 0 || braCC.UpperSecCompletionRate <= 0 {
		t.Fatalf("promoted BRA missing v3 fields: found=%v %+v", foundBRA, braCC)
	}
	if braCC.RegimeType == "" || braCC.CivicTrack == "" || braCC.SentencingTier == "" || braCC.CorruptionIndex <= 0 {
		t.Fatalf("promoted BRA missing governance/regime fields: %+v", braCC)
	}
	// Promote secondary city inside active country and verify all 7 v3 city hazard/sector fields hydrate cleanly.
	_, munichID, err := engStore.PromoteCityToActive("world:city:deu_munich")
	if err != nil || munichID == 0 {
		t.Fatalf("PromoteCityToActive deu_munich: id=%d err=%v", munichID, err)
	}
	munCity, okMun, _ := kernel.GetComponent[modern.CityComponent](engStore.State.Entities.Get(munichID), engStore.Components, modern.CompCity)
	if !okMun || munCity.BuildingCodeResilience <= 0 || munCity.FloodAnnualProb <= 0 || munCity.SeismicAnnualProb <= 0 {
		t.Fatalf("promoted deu_munich missing v3 hazard/resilience fields: %+v", munCity)
	}

	// Snapshot WorldDataHash populated on EncodeSnapshot & legacy backfill on LoadSnapshot.
	rawSnap, err := engStore.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	reloaded, err := sim.NewModernEngine(19003, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine(reload): %v", err)
	}
	env, err := reloaded.LoadSnapshot(rawSnap)
	if err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if env.WorldDataHash != storage.DefaultWorldDataDigest() || env.SimVersion != sim.SimVersion {
		t.Fatalf("Snapshot meta mismatch: hash=%q vs %q ver=%q", env.WorldDataHash, storage.DefaultWorldDataDigest(), env.SimVersion)
	}

	// Zero out v3 fields on active country & city and re-verify reconcileWorldDataV3OnLoad.
	for _, cid := range engStore.State.Entities.ByKind(kernel.KindCountry) {
		ent := engStore.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, engStore.Components, modern.CompCountry); ok && cc.ISO3 == "USA" {
			cc.InformalEmpRate = 0
			cc.HomicideRatePer100K = 0
			cc.UpperSecCompletionRate = 0
			_ = kernel.SetComponent(ent, engStore.Components, modern.CompCountry, cc)
		}
	}
	for _, cityID := range engStore.State.Entities.ByKind(kernel.KindCity) {
		ent := engStore.State.Entities.Get(cityID)
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, engStore.Components, modern.CompCity); ok && ent.DefID == "modern:city:nyc" {
			ci.BuildingCodeResilience = 0
			_ = kernel.SetComponent(ent, engStore.Components, modern.CompCity, ci)
		}
	}
	for _, pid := range engStore.State.Entities.ByKind(kernel.KindPool) {
		ent := engStore.State.Entities.Get(pid)
		if comp, ok, _ := kernel.GetComponent[modern.SimLODComponent](ent, engStore.Components, modern.CompSimLOD); ok {
			comp.Countries[0].InformalEmpRate = 0
			comp.Cities[0].BuildingCodeResilience = 0
			_ = kernel.SetComponent(ent, engStore.Components, modern.CompSimLOD, comp)
		}
	}
	legacyBytes, err := kernel.EncodeSnapshot(engStore.State, kernel.SnapshotMeta{
		SimVersion:  "0.18.1",
		PackSimHash: engStore.Bundle.SimPackHash(),
	}, engStore.Components)
	if err != nil {
		t.Fatalf("EncodeSnapshot legacy: %v", err)
	}
	if _, err := reloaded.LoadSnapshot(legacyBytes); err != nil {
		t.Fatalf("LoadSnapshot legacy: %v", err)
	}
	for _, cid := range reloaded.State.Entities.ByKind(kernel.KindCountry) {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](reloaded.State.Entities.Get(cid), reloaded.Components, modern.CompCountry); ok && cc.ISO3 == "USA" {
			if cc.InformalEmpRate <= 0 || cc.HomicideRatePer100K <= 0 || cc.UpperSecCompletionRate <= 0 {
				t.Fatalf("reconcileWorldDataV3OnLoad missed USA country v3 backfill: %+v", cc)
			}
		}
	}
	for _, cityID := range reloaded.State.Entities.ByKind(kernel.KindCity) {
		ent := reloaded.State.Entities.Get(cityID)
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, reloaded.Components, modern.CompCity); ok && ent.DefID == "modern:city:nyc" {
			if ci.BuildingCodeResilience <= 0 {
				t.Fatalf("reconcileWorldDataV3OnLoad missed NYC hazard backfill: %+v", ci)
			}
		}
	}
}

func simMustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := sim.MarshalPayload(v)
	if err != nil {
		t.Fatalf("MarshalPayload: %v", err)
	}
	return b
}

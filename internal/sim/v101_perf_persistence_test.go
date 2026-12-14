package sim_test

import (
	"encoding/json"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV101SimLODV2SnapshotSizeReduction(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10101, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	for tick := 0; tick < 12; tick++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			choice := ""
			if len(intr.Choices) > 0 {
				choice = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
			if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); aErr != nil {
				t.Fatalf("resolve interrupt: %v", aErr)
			}
		}
		if _, sErr := eng.StepOneTick(); sErr != nil {
			t.Fatalf("StepOneTick %d: %v", tick, sErr)
		}
	}

	var sl modern.SimLODComponent
	found := false
	for _, pid := range ws.Entities.ByKind(kernel.KindPool) {
		if c, ok, _ := kernel.GetComponent[modern.SimLODComponent](ws.Entities.Get(pid), eng.Components, modern.CompSimLOD); ok && len(c.Countries) > 0 {
			sl = c
			found = true
			break
		}
	}
	if !found {
		t.Fatal("SimLODComponent not found on pool entity")
	}

	type legacySimLODV1 struct {
		Countries []modern.SimLODCountry `json:"countries,omitempty"`
		Cities    []modern.SimLODCity    `json:"cities,omitempty"`
	}
	v1Bytes, err := json.Marshal(legacySimLODV1{Countries: sl.Countries, Cities: sl.Cities})
	if err != nil {
		t.Fatalf("marshal v1: %v", err)
	}
	v2Bytes, err := json.Marshal(sl)
	if err != nil {
		t.Fatalf("marshal v2: %v", err)
	}
	reduction := 1.0 - float64(len(v2Bytes))/float64(len(v1Bytes))
	if reduction < 0.70 {
		t.Fatalf("SimLOD v2 reduction %.2f%% < 70%% (v1=%d bytes v2=%d bytes)", reduction*100, len(v1Bytes), len(v2Bytes))
	}

	snapRaw, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	eng2, err := sim.NewPlayableModernEngine(10101, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine2: %v", err)
	}
	if _, err := eng2.LoadSnapshot(snapRaw); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	var sl2 modern.SimLODComponent
	for _, pid := range eng2.State.Entities.ByKind(kernel.KindPool) {
		if c, ok, _ := kernel.GetComponent[modern.SimLODComponent](eng2.State.Entities.Get(pid), eng2.Components, modern.CompSimLOD); ok && len(c.Countries) > 0 {
			sl2 = c
			break
		}
	}
	if len(sl2.Countries) != len(sl.Countries) || len(sl2.Cities) != len(sl.Cities) {
		t.Fatalf("SimLOD round-trip count mismatch: got %d/%d want %d/%d",
			len(sl2.Countries), len(sl2.Cities), len(sl.Countries), len(sl.Cities))
	}
	if sl2.Cities[0].NameEN != sl.Cities[0].NameEN || sl2.Countries[0].ISO3 != sl.Countries[0].ISO3 {
		t.Fatalf("SimLOD static restoration mismatch: got %q/%q want %q/%q",
			sl2.Cities[0].NameEN, sl2.Countries[0].ISO3, sl.Cities[0].NameEN, sl.Countries[0].ISO3)
	}
}

func TestV101StateMutationSeqTracking(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10102, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	s0 := eng.StateMutationSeq()
	eng.SetDisplayCurrency("EUR")
	s1 := eng.StateMutationSeq()
	if s1 <= s0 {
		t.Fatalf("SetDisplayCurrency did not bump StateMutationSeq: %d -> %d", s0, s1)
	}
	eng.SetMeasurementUnits("imperial")
	s2 := eng.StateMutationSeq()
	if s2 <= s1 {
		t.Fatalf("SetMeasurementUnits did not bump StateMutationSeq: %d -> %d", s1, s2)
	}
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick: %v", err)
	}
	s3 := eng.StateMutationSeq()
	if s3 <= s2 {
		t.Fatalf("StepOneTick did not bump StateMutationSeq: %d -> %d", s2, s3)
	}
}

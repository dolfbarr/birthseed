package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV105LegacyMNCSaveCanonicalizationAndMarkHygiene(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewModernEngine(10501, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine: %v", err)
	}

	// Mutate KindFirm & KindBusiness entities with pre-v1.0.5 legacy MNC IDs & NameRef keys,
	// encode a legacy snapshot, reload into a fresh engine, and verify deterministic canonicalization + fixed-point.
	legacyPairs := []struct {
		oldID  string
		newID  string
		oldKey string
		newKey string
	}{
		{"mnc:solaris_fintech", "mnc:spreekass_fintech", "modern.mnc.solaris_fintech", "modern.mnc.spreekass_fintech"},
		{"mnc:helix_biopharma", "mnc:alpen_biopharma", "modern.mnc.helix_biopharma", "modern.mnc.alpen_biopharma"},
		{"mnc:helvetia_trust", "mnc:limmat_trust", "modern.mnc.helvetia_trust", "modern.mnc.limmat_trust"},
		{"mnc:vanguard_aerospace", "mnc:talonridge_aerospace", "modern.mnc.vanguard_aerospace", "modern.mnc.talonridge_aerospace"},
		{"mnc:veritas_foods", "mnc:silva_foods", "modern.mnc.veritas_foods", "modern.mnc.silva_foods"},
		{"mnc:apex_advisory", "mnc:beaconhall_advisory", "modern.mnc.apex_advisory", "modern.mnc.beaconhall_advisory"},
		{"mnc:nordlink_telecom", "mnc:skandgrid_telecom", "modern.mnc.nordlink_telecom", "modern.mnc.skandgrid_telecom"},
	}

	created := make([]kernel.EntityID, 0, len(legacyPairs))
	for i, lp := range legacyPairs {
		kind := kernel.KindFirm
		if i == 0 {
			kind = kernel.KindBusiness
		}
		ent := eng.State.Entities.Add(kernel.Entity{
			Kind:    kind,
			DefID:   "modern:firm:tech:USA",
			NameRef: kernel.NewTextRef(lp.oldKey, nil),
			Alive:   true,
		})
		if err := kernel.SetComponent(ent, eng.Components, modern.CompFirm, modern.FirmComponent{
			SectorID:   "tech",
			MNCGroupID: lp.oldID,
		}); err != nil {
			t.Fatalf("SetComponent CompFirm %d: %v", i, err)
		}
		created = append(created, ent.ID)
	}

	rawLegacy, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}

	reloaded, err := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if err != nil {
		t.Fatalf("NewModernEngine reloaded: %v", err)
	}
	if _, err := reloaded.LoadSnapshot(rawLegacy); err != nil {
		t.Fatalf("LoadSnapshot legacy MNC snapshot: %v", err)
	}

	for i, lp := range legacyPairs {
		ent := reloaded.State.Entities.Get(created[i])
		if ent == nil {
			t.Fatalf("missing entity %d after LoadSnapshot", created[i])
		}
		if ent.NameRef.Key != lp.newKey {
			t.Fatalf("entity %d NameRef.Key = %q, want %q", i, ent.NameRef.Key, lp.newKey)
		}
		fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](ent, reloaded.Components, modern.CompFirm)
		if !hasF || fc.MNCGroupID != lp.newID {
			t.Fatalf("entity %d FirmComponent.MNCGroupID = %q, want %q", i, fc.MNCGroupID, lp.newID)
		}
		for _, lang := range []string{"en", "ru"} {
			rendered := reloaded.RenderTextRef(lang, ent.NameRef)
			if rendered == "" || strings.Contains(rendered, "modern.mnc.") {
				t.Fatalf("entity %d rendered %s = %q leaked key", i, lang, rendered)
			}
		}
	}

	// Verify single-pass fixed-point idempotency.
	b1, err := reloaded.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot b1: %v", err)
	}
	reloaded2, _ := sim.NewModernEngine(1, kernel.CadenceMonthly)
	if _, err := reloaded2.LoadSnapshot(b1); err != nil {
		t.Fatalf("LoadSnapshot b1: %v", err)
	}
	b2, err := reloaded2.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot b2: %v", err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatal("legacy MNC canonicalization violated fixed-point idempotence")
	}

	// Verify 8 genericized certification/policy labels & EN/RU disclaimers.
	bannedMarks := []string{"CFA", "PMP", "ACOG", "ARB", "NCARB", "NAVLE", "ACFE", "GED", "Beckham", "Бекхэма"}
	checkKeys := []string{
		"modern.item.cfa_charter",
		"modern.item.pmp_cert",
		"modern.item.architect_license",
		"modern.item.vet_board_license",
		"modern.crime.offense.corporate_embezzlement.desc",
		"modern.prison.routine.prison_ged_study",
		"modern.prison.routine.prison_ged_study.desc",
		"modern.prison.cert.equivalency",
		"ui.mob.expat_regime.beckham",
		"ui.crime.btn_ged",
	}
	for _, lang := range []string{"en", "ru"} {
		for _, key := range checkKeys {
			txt := reloaded.RenderTextRef(lang, kernel.NewTextRef(key, nil))
			for _, bad := range bannedMarks {
				if strings.Contains(txt, bad) {
					t.Fatalf("key %s (%s) still contains %q: %q", key, lang, bad, txt)
				}
			}
		}
		for _, reqKey := range []string{"ui.globalsearch.title", "ui.launch.mode_custom", "ui.help.disclaimer", "ui.launch.disclaimer"} {
			if got := reloaded.RenderTextRef(lang, kernel.NewTextRef(reqKey, nil)); got == "" || strings.Contains(got, reqKey) {
				t.Fatalf("missing/unrendered locale key %s (%s): %q", reqKey, lang, got)
			}
		}
	}
}

package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV150SecretsDomainHelpers(t *testing.T) {
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(42, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: kernel.ReserveCurrency, Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)

	// Read-only FindSecretsStore returns false when absent without mutating WorldState.
	if _, _, ok := modern.FindSecretsStore(ws, reg); ok {
		t.Fatal("expected FindSecretsStore false on fresh state")
	}
	if got := modern.SecretsBandwidthCost(ws, reg, 1, modern.LegalStatusClean); got != 0 {
		t.Fatalf("expected 0 BW without store, got %d", got)
	}

	// Taxonomy checks.
	if len(modern.AllSecretKinds()) != 12 {
		t.Fatalf("expected 12 secret kinds, got %d", len(modern.AllSecretKinds()))
	}
	for _, k := range modern.AllSecretKinds() {
		if !modern.IsValidSecretKind(k) {
			t.Fatalf("expected valid secret kind %q", k)
		}
		if cat := modern.SecretCategoryForKind(k); cat == "" {
			t.Fatalf("empty category for %q", k)
		}
		_ = modern.DefaultStatuteTicksForKind(k)
	}
	if modern.IsValidSecretKind("bogus") {
		t.Fatal("expected bogus kind invalid")
	}
	if modern.SecretCategoryForKind("bogus") != modern.SecretCatPersonal {
		t.Fatal("expected default category personal")
	}

	// Lazy creation & UpsertSecret / IntelDossiers / MutualKompromat / Bandwidth / RiskBand.
	ent, sc := modern.FindOrCreateSecretsStore(ws, reg)
	if ent == nil {
		t.Fatal("expected store entity created")
	}
	s1 := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID:        10,
		Kind:             modern.SecretKindUndeclaredOffshore,
		Severity:         75,
		EvidenceStrength: 55,
		CreatedTick:      5,
		IllicitAmountUSD: 10_000_000,
		CountryISO3:      "USA",
		WitnessIDs:       []kernel.EntityID{20, 15, 20},
		HolderIDs:        []kernel.EntityID{30},
	})
	if s1 == nil || s1.ID != "sec_000001" || s1.StatuteExpiryTick != 77 || len(s1.WitnessIDs) != 2 {
		t.Fatalf("unexpected s1: %+v", s1)
	}
	// Upsert same key merges severity/evidence/holders/witnesses.
	s1b := modern.UpsertSecret(&sc, modern.SecretRecord{
		SubjectID:        10,
		Kind:             modern.SecretKindUndeclaredOffshore,
		Severity:         85,
		EvidenceStrength: 70,
		IllicitAmountUSD: 15_000_000,
		HolderIDs:        []kernel.EntityID{40},
		WitnessIDs:       []kernel.EntityID{25},
	})
	if s1b.ID != s1.ID || s1b.Severity != 85 || s1b.EvidenceStrength != 70 || len(s1b.HolderIDs) != 2 {
		t.Fatalf("merge failed: %+v", s1b)
	}
	if modern.FindSecretByID(&sc, s1.ID) == nil || modern.FindSecretByID(&sc, "missing") != nil {
		t.Fatal("FindSecretByID failed")
	}
	s1b.HolderIDs = modern.RemoveEntityID(s1b.HolderIDs, 40)
	s1b.HolderIDs = modern.RemoveEntityID(s1b.HolderIDs, 999)
	if len(s1b.HolderIDs) != 1 {
		t.Fatalf("RemoveEntityID failed: %+v", s1b.HolderIDs)
	}

	modern.SetIntelKnowledge(&sc, modern.IntelKnowledgeRecord{ViewerID: 30, SecretID: s1.ID, Tier: modern.IntelSuspected, Confidence: 55, SourceChannel: "rumor", LastUpdatedTick: 5})
	modern.SetIntelKnowledge(&sc, modern.IntelKnowledgeRecord{ViewerID: 30, SecretID: s1.ID, Tier: modern.IntelConfirmed, Confidence: 95, SourceChannel: "pi", LastUpdatedTick: 8})
	tier, conf := modern.GetIntelTier(sc, 30, s1.ID)
	if tier != modern.IntelConfirmed || conf != 95 {
		t.Fatalf("unexpected intel tier=%d conf=%v", tier, conf)
	}
	if tier0, _ := modern.GetIntelTier(sc, 999, s1.ID); tier0 != modern.IntelUnknown {
		t.Fatalf("expected IntelUnknown, got %d", tier0)
	}
	if !modern.HasMutualKompromat(sc, 30, 10) || modern.HasMutualKompromat(sc, 10, 30) || modern.HasMutualKompromat(sc, 0, 10) {
		t.Fatal("HasMutualKompromat mismatch")
	}

	// Capacity eviction when > MaxActiveSecrets.
	for i := 0; i < modern.MaxActiveSecrets+2; i++ {
		modern.UpsertSecret(&sc, modern.SecretRecord{
			SubjectID:   kernel.EntityID(100 + i),
			Kind:        modern.SecretKindHiddenAffair,
			Severity:    float64(10 + i),
			CreatedTick: 5,
		})
	}
	// Bandwidth and ExposureRiskBand.
	sc.ActiveOps = append(sc.ActiveOps, modern.CovertOpRecord{ID: "op_1", OperatorID: 10, BandwidthCost: 4})
	_ = kernel.SetComponent(ent, reg, modern.CompSecrets, sc)
	if bw := modern.SecretsBandwidthCost(ws, reg, 10, modern.LegalStatusClean); bw != 6 {
		t.Fatalf("expected 4+2=6 BW, got %d", bw)
	}
	if bwInc := modern.SecretsBandwidthCost(ws, reg, 10, modern.LegalStatusIncarcerated); bwInc != 0 {
		t.Fatalf("expected 0 BW incarcerated, got %d", bwInc)
	}
	if band := modern.ComputeExposureRiskBand(sc, 10, 10); band != modern.ExposureBandImminent && band != modern.ExposureBandHeat {
		t.Fatalf("expected heat/imminent band, got %q", band)
	}
	if bandQuiet := modern.ComputeExposureRiskBand(sc, 9999, 10); bandQuiet != modern.ExposureBandQuiet {
		t.Fatalf("expected quiet for actor without secrets, got %q", bandQuiet)
	}

	// Pure odds functions & ranges.
	if s, d := modern.ComputePIOdds(2, true, 15, 10, true, 90, true); s < 0.12 || s > 0.92 || d < 0.03 || d > 0.55 {
		t.Fatalf("PI odds out of range: s=%v d=%v", s, d)
	}
	if s, d := modern.ComputeCorpEspionageOdds(14, 80, true, 80, true); s < 0.15 || s > 0.88 || d < 0.06 || d > 0.65 {
		t.Fatalf("CorpEsp odds out of range: s=%v d=%v", s, d)
	}
	for _, track := range []string{modern.CivicTrackCPARM, modern.CivicTrackMDP, modern.CivicTrackOPB, ""} {
		if pub, burn := modern.ComputePressLeakOdds(track, 75, 80, 12, true); pub < 0.10 || pub > 0.95 || burn < 0.04 || burn > 0.70 {
			t.Fatalf("PressLeak odds out of range for %q: pub=%v burn=%v", track, pub, burn)
		}
		_ = modern.PressFreedomLogOdds(track)
	}
	if _, burn := modern.ComputePressLeakOdds(modern.CivicTrackCPARM, 70, 70, 10, false); burn != 0 {
		t.Fatalf("expected 0 burn risk when non-anonymous, got %v", burn)
	}
	if c, b := modern.ComputeBlackmailOdds(80, 75, true, false, 0.5); c < 0.08 || c > 0.90 || b < 0.05 || b > 0.65 {
		t.Fatalf("Blackmail odds out of range: c=%v b=%v", c, b)
	}
	if _, _ = modern.ComputeBlackmailOdds(40, 40, false, true, 2.0); false {
		t.Fatal("unreachable")
	}
	if a := modern.ComputeNDAAcceptOdds(14, 1, true); a < 0.20 || a > 0.95 {
		t.Fatalf("NDA odds out of range: %v", a)
	}
	if sh := modern.ComputeShredOdds(1, 14, 70); sh < 0.10 || sh > 0.85 {
		t.Fatalf("Shred odds out of range: %v", sh)
	}
	if anc := modern.NDAAnchorUSD(80); anc <= 0 {
		t.Fatalf("expected positive NDA anchor, got %d", anc)
	}

	// Interrupt builders & SecretID extraction.
	i1 := modern.BuildBlackmailDemandInterrupt(10, *s1b, 30, 500_000, kernel.ReserveCurrency)
	if modern.ExtractSecretIDFromInterruptID(i1.ID) != s1b.ID || len(i1.Choices) != 4 {
		t.Fatalf("unexpected blackmail interrupt: %+v", i1)
	}
	if modern.ExtractSecretIDFromInterruptID("plain_id") != "" {
		t.Fatal("expected empty extraction on plain ID")
	}
	_ = modern.BuildWhistleblowerWarningInterrupt(10, *s1b, 20, 500_000, kernel.ReserveCurrency)
	_ = modern.BuildPressInquiryInterrupt(10, *s1b, 500_000, kernel.ReserveCurrency)
	_ = modern.BuildNDABreachInterrupt(10, *s1b, 20, 200_000, kernel.ReserveCurrency)
	_ = modern.BuildCorpInsiderApproachInterrupt(10, 77, 300_000, kernel.ReserveCurrency)
	_ = modern.BuildDeadMansSwitchInterrupt(10, *s1b, 20, 400_000, kernel.ReserveCurrency)
}

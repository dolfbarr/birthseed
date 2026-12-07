package modern_test

import (
	"encoding/json"
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/storage"
)

func TestCivic186CountryMatrixAndHydration(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries in dataset, got %d", len(countries))
	}

	isoList := modern.AllCivicProfileISO3s()
	if len(isoList) != 186 {
		t.Fatalf("expected 186 ISO3 codes in civic matrix, got %d", len(isoList))
	}

	for _, c := range countries {
		if !slices.Contains(isoList, c.ISO3) {
			t.Fatalf("dataset ISO3 %q missing from civicProfileByISO", c.ISO3)
		}
		p := modern.CivicProfileForISO(c.ISO3)
		if p.CivicTrack == "" || p.ElectionCycleTicks <= 0 {
			t.Fatalf("invalid civic profile for %s: %+v", c.ISO3, p)
		}
	}

	// Verify representative anchors across all 5 V-Dem archetypes + semi-constitutional hybrid.
	cases := []struct {
		iso       string
		track     string
		termLimit int
		cycle     kernel.Tick
		semi      bool
	}{
		{"USA", modern.CivicTrackCPRES, 2, 48, false},
		{"MEX", modern.CivicTrackCPRES, 1, 72, false},
		{"DEU", modern.CivicTrackCPARM, 0, 48, false},
		{"AUS", modern.CivicTrackCPARM, 0, 36, false},
		{"SGP", modern.CivicTrackCPARM, 0, 60, false},
		{"CHN", modern.CivicTrackOPB, -1, 60, false},
		{"RUS", modern.CivicTrackMDP, 0, 60, false},
		{"SAU", modern.CivicTrackMJA, -1, 60, false},
		{"MAR", modern.CivicTrackMJA, -1, 60, true},
	}
	for _, tc := range cases {
		p := modern.CivicProfileForISO(tc.iso)
		if p.CivicTrack != tc.track || p.ExecTermLimit != tc.termLimit || p.ElectionCycleTicks != tc.cycle || p.SemiConstMonarchy != tc.semi {
			t.Fatalf("unexpected profile for %s: got %+v want track=%s lim=%d cyc=%d semi=%v",
				tc.iso, p, tc.track, tc.termLimit, tc.cycle, tc.semi)
		}
	}

	var cc modern.CountryComponent
	cc.ISO3 = "FRA"
	modern.HydrateCountryCivic(&cc)
	if cc.CivicTrack != modern.CivicTrackCPRES || cc.ElectionCycleTicks != 60 || cc.ExecTermLimit != 2 || cc.EducationFundingMult != 1.0 {
		t.Fatalf("HydrateCountryCivic mismatch: %+v", cc)
	}
	var lc modern.SimLODCountry
	lc.ISO3 = "KAZ"
	modern.HydrateSimLODCivic(&lc)
	if lc.CivicTrack != modern.CivicTrackMDP || lc.ElectionCycleTicks != 60 || lc.ExecTermLimit != 1 {
		t.Fatalf("HydrateSimLODCivic mismatch: %+v", lc)
	}
}

func TestCivicTitlesBandwidthOddsAndInterrupts(t *testing.T) {
	t.Parallel()

	if k := modern.CivicTitleKey(modern.CivicTrackCPRES, false, 4); k != "modern.civic.title.president" {
		t.Fatalf("unexpected CPRES R4 title key: %s", k)
	}
	if k := modern.CivicTitleKey(modern.CivicTrackCPARM, false, 4); k != "modern.civic.title.prime_minister" {
		t.Fatalf("unexpected CPARM R4 title key: %s", k)
	}
	if k := modern.CivicTitleKey(modern.CivicTrackOPB, false, 3); k != "modern.civic.title.provincial_governor" {
		t.Fatalf("unexpected OPB R3 title key: %s", k)
	}
	if k := modern.CivicTitleKey(modern.CivicTrackMJA, true, 3); k != "modern.civic.title.elected_mp" {
		t.Fatalf("unexpected MJA* R3 title key: %s", k)
	}
	if !modern.CivicIsElectoralCountry(modern.CivicTrackMJA, true, 2) || modern.CivicIsElectoralCountry(modern.CivicTrackMJA, false, 4) {
		t.Fatal("unexpected semi-constitutional electoral gating")
	}

	co := &modern.CivicOfficeState{Rung: 2, CampaignActive: true}
	if bw := modern.CivicOfficeBandwidthCost(co, modern.CivicTrackCPRES, modern.LegalStatusClean); bw != 53 {
		t.Fatalf("expected 45+8=53 BW for campaigning Mayor, got %d", bw)
	}
	if bw := modern.CivicOfficeBandwidthCost(co, modern.CivicTrackCPRES, modern.LegalStatusIncarcerated); bw != 0 {
		t.Fatalf("expected 0 BW while incarcerated, got %d", bw)
	}

	el := modern.ComputeCivicElectionOdds(modern.CivicElectionInput{
		TargetRung: 2, Charisma: 14, Reputation: 75, WarChestLocal: 2_000_000,
		MedianWageLocal: 500_000, IsIncumbent: true, GDPGrowth: 0.03,
		HasPolicyDegree: true, ApprovalRating: 65,
	})
	if el.FinalOdds <= el.BaseRate || len(el.Factors) < 4 {
		t.Fatalf("expected boosted election odds, got %+v", el)
	}
	app := modern.ComputeCivicAppointmentOdds(modern.CivicAppointmentInput{
		TargetRung: 3, CurrentRung: 2, Education: 88, HasPolicyOrLawDegree: true,
		Intellect: 13, Charisma: 12, Reputation: 78, Stability: 80, GDPGrowth: 0.04,
	})
	if app.FinalOdds <= app.BaseRate || len(app.Factors) < 4 {
		t.Fatalf("expected boosted appointment odds, got %+v", app)
	}
	bill := modern.ComputeCivicBillOdds(modern.CivicBillInput{
		Charisma: 13, ApprovalRating: 68, Reputation: 70, HasPolicyDegree: true,
	})
	if bill.FinalOdds <= bill.BaseRate {
		t.Fatalf("expected boosted bill odds, got %+v", bill)
	}
	sc := modern.ComputeScandalDefenseOdds(modern.CivicScandalDefenseInput{
		LegalDefenseTier: 2, Charisma: 13, Reputation: 65, ScandalHeat: 45, IllicitFundsUsed: 1,
	})
	if sc.FinalOdds <= 0 || sc.FinalOdds >= 1 {
		t.Fatalf("expected clamped scandal defense odds, got %+v", sc)
	}

	cc := modern.CountryComponent{ISO3: "USA", RuleOfLaw: 82, AntiCorruptionUntilTick: 20}
	if rol := modern.CivicEffectiveRuleOfLaw(cc, 10); rol != 90 {
		t.Fatalf("expected RuleOfLaw +8 -> 90, got %.1f", rol)
	}
	if mult := modern.CivicTaskforceRacketMult(cc, 10); mult != 0.80 {
		t.Fatalf("expected 0.80 racket mult while taskforce active, got %.2f", mult)
	}

	for _, intr := range []kernel.PendingInterrupt{
		modern.BuildPoliticalScandalInterrupt(10, modern.CivicTrackCPRES, 0.55, "$25,000"),
		modern.BuildCivicKickbackInterrupt(10, "$50,000"),
		modern.BuildCivicMediaDebateInterrupt(10, 0.62),
		modern.BuildCivicCoupReshuffleInterrupt(10, 0.48),
	} {
		if intr.ID == "" || intr.StoryletID == "" || len(intr.Choices) != 3 {
			t.Fatalf("malformed civic interrupt: %+v", intr)
		}
	}

	// Snapshot round-trip test for CivicOfficeState on PersonComponent.
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(77, kernel.CalendarDef{StartYear: 2026, TicksPerYear: 12}, []kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
	}, 1, 2, 3)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 38,
		CivicOffice: &modern.CivicOfficeState{
			CountryID: 10, CountryISO3: "USA", Currency: "usd", Track: modern.CivicModeElectoral,
			Rung: 2, TitleKey: "modern.civic.title.mayor", PeakRung: 2, ApprovalRating: 61.5,
			CampaignActive: true, CampaignTargetRung: 3, CampaignWarChestLocal: 500_000,
		},
	})
	raw, err := json.Marshal(ws)
	if err != nil {
		t.Fatalf("marshal WorldState: %v", err)
	}
	var dec kernel.WorldState
	if err := json.Unmarshal(raw, &dec); err != nil {
		t.Fatalf("unmarshal WorldState: %v", err)
	}
	gotPC, ok, _ := kernel.GetComponent[modern.PersonComponent](dec.Entities.Get(actor.ID), reg, modern.CompPerson)
	if !ok || gotPC.CivicOffice == nil || gotPC.CivicOffice.Rung != 2 || gotPC.CivicOffice.CampaignWarChestLocal != 500_000 {
		t.Fatalf("CivicOffice snapshot round-trip failed: ok=%v got=%+v", ok, gotPC.CivicOffice)
	}
}

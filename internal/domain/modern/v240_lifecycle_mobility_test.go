package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV240LifecycleCorporateAndOrientationHelpers(t *testing.T) {
	t.Parallel()

	for _, a := range modern.ValidChildhoodActivities() {
		if !modern.IsValidChildhoodActivity(a) {
			t.Fatalf("expected valid childhood activity %q", a)
		}
	}
	if modern.IsValidChildhoodActivity("invalid_act") {
		t.Fatal("expected invalid childhood activity rejected")
	}

	for _, p := range modern.ValidRetirementPursuits() {
		if !modern.IsValidRetirementPursuit(p) {
			t.Fatalf("expected valid retirement pursuit %q", p)
		}
	}
	if modern.IsValidRetirementPursuit("invalid_pursuit") {
		t.Fatal("expected invalid retirement pursuit rejected")
	}

	fc := modern.FirmComponent{
		BoardPressure: 60,
		CapTable: []modern.EquityHolder{
			{HolderID: 1, Role: modern.EquityRoleFounder, EquityBps: 5500, Active: true, BoardSeat: true},
			{HolderID: 0, Role: modern.EquityRolePublicFloat, EquityBps: 4500, Active: true},
		},
	}
	pf := modern.ComputeProxyFightTerms(fc, 1, 70, 200_000_000)
	if pf.AdvisoryFeeLocal <= 0 || pf.WinOdds < 0.15 || pf.WinOdds > 0.90 {
		t.Fatalf("unexpected proxy fight terms: %+v", pf)
	}
	lbo := modern.ComputeTakePrivateLBOQuote(fc, 1, 200_000_000, 50, 0.045)
	if lbo.FloatBps != 4500 || lbo.BuyoutTotal <= 0 || lbo.CashEquity <= 0 || lbo.DebtPrincipal <= 0 {
		t.Fatalf("unexpected LBO quote: %+v", lbo)
	}

	rng := kernel.SplitRNG(240, "test.orient", 1, 1)
	sweLaw, _ := modern.IdentityFamilyLawFor("SWE")
	itaLaw, _ := modern.IdentityFamilyLawFor("ITA")
	rusLaw, _ := modern.IdentityFamilyLawFor("RUS")
	ngaLaw, _ := modern.IdentityFamilyLawFor("NGA")

	if ok, _, _, _, _ := modern.NPCOrientationMarriageOutcome(modern.OrientAro, modern.BioSexFemale, modern.GenderWoman, sweLaw, rng); ok {
		t.Fatal("aromantic NPC should not autonomously marry")
	}
	if ok, sx, _, _, rk := modern.NPCOrientationMarriageOutcome(modern.OrientHomo, modern.BioSexFemale, modern.GenderWoman, sweLaw, rng); !ok || sx != modern.BioSexFemale || rk != kernel.RelSpouse {
		t.Fatalf("expected same-sex RelSpouse in SWE, got ok=%v sex=%s rk=%s", ok, sx, rk)
	}
	if ok, sx, _, _, rk := modern.NPCOrientationMarriageOutcome(modern.OrientHomo, modern.BioSexMale, modern.GenderMan, itaLaw, rng); !ok || sx != modern.BioSexMale || rk != kernel.RelCivilPartner {
		t.Fatalf("expected same-sex RelCivilPartner in ITA, got ok=%v sex=%s rk=%s", ok, sx, rk)
	}
	if ok, _, _, _, rk := modern.NPCOrientationMarriageOutcome(modern.OrientHomo, modern.BioSexMale, modern.GenderMan, rusLaw, rng); !ok || rk != kernel.RelPartner {
		t.Fatalf("expected same-sex RelPartner in RUS, got ok=%v rk=%s", ok, rk)
	}
	if _, _, _, _, rk := modern.NPCOrientationMarriageOutcome(modern.OrientHomo, modern.BioSexMale, modern.GenderMan, ngaLaw, rng); rk == kernel.RelSpouse || rk == kernel.RelCivilPartner {
		t.Fatalf("same-sex formal marriage/civil union must not occur in criminalized NGA: %s", rk)
	}

	if can, adopt := modern.NPCCanReproduce(modern.BioSexFemale, modern.BioSexMale, ngaLaw); !can || adopt {
		t.Fatalf("opposite-sex biological reproduction expected: can=%v adopt=%v", can, adopt)
	}
	if can, adopt := modern.NPCCanReproduce(modern.BioSexFemale, modern.BioSexFemale, sweLaw); !can || !adopt {
		t.Fatalf("same-sex adoption/ART expected in SWE: can=%v adopt=%v", can, adopt)
	}
	if can, _ := modern.NPCCanReproduce(modern.BioSexFemale, modern.BioSexFemale, ngaLaw); can {
		t.Fatal("same-sex reproduction should not occur where prohibited")
	}
}

func TestV240Top60MobilityAndExpandedScenarioKinds(t *testing.T) {
	t.Parallel()

	sampleTop60 := []struct {
		iso     string
		wantPR  int
		wantNat int
	}{
		{"USA", 5, 5},
		{"CAN", 3, 3},
		{"GBR", 5, 5},
		{"DEU", 5, 5},
		{"SGP", 3, 5},
		{"ARG", 3, 3},
		{"BRA", 4, 4},
		{"NGA", 5, 15},
		{"NOR", 3, 8},
		{"DNK", 8, 9},
		{"POL", 5, 8},
		{"CZE", 5, 10},
		{"KAZ", 5, 5},
		{"KEN", 7, 7},
		{"PAN", 3, 5},
	}
	for _, tc := range sampleTop60 {
		prof := modern.CountryMobilityProfileForISO(tc.iso, 20_000)
		if prof.PRYears != tc.wantPR || prof.NaturalizationYears != tc.wantNat {
			t.Fatalf("%s mobility profile = (PR:%d, Nat:%d), want (%d, %d)", tc.iso, prof.PRYears, prof.NaturalizationYears, tc.wantPR, tc.wantNat)
		}
	}
	for _, dnvISO := range []string{"ARG", "CRI", "ECU", "PAN", "URY", "ZAF", "TWN", "PHL"} {
		if pol := modern.DigitalNomadPolicyForISO(dnvISO, 150_000); !pol.Eligible {
			t.Fatalf("expected expanded DNV hub %s to be eligible", dnvISO)
		}
	}
	for _, k := range []string{
		modern.ScenarioObjFamilyOffice, modern.ScenarioObjSyndicateRank, modern.ScenarioObjCareerRung,
		modern.ScenarioObjPropertiesOwned, modern.ScenarioObjLanguagesFluent, modern.ScenarioObjBucketCompleted,
	} {
		if !modern.IsValidScenarioObjectiveKind(k) {
			t.Fatalf("expected valid scenario objective kind %q", k)
		}
	}
	for _, c := range []string{modern.ScenarioCatUnderworld, modern.ScenarioCatAcademic} {
		if !modern.IsValidScenarioCategory(c) {
			t.Fatalf("expected valid scenario category %q", c)
		}
	}
}

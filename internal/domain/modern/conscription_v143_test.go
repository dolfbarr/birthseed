package modern_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestAllConscriptionPoliciesTierCountsAndBounds(t *testing.T) {
	isos := modern.AllConscriptionPolicyISO3s()
	if len(isos) != 186 {
		t.Fatalf("expected 186 cataloged ISO3 conscription policies, got %d", len(isos))
	}

	var t1, t2, t3, t4, t3Reg, noArmy int
	for _, iso := range isos {
		p, ok := modern.LookupCountryConscriptionPolicy(iso)
		if !ok {
			t.Fatalf("LookupCountryConscriptionPolicy(%q) returned false", iso)
		}
		switch p.Tier {
		case modern.ConscriptionTierUniversalActive:
			t1++
			if p.CallUpRate <= 0 || p.ServiceMonths < 1 || p.ServiceMonths > modern.MaxConscriptionGameplayMonths {
				t.Fatalf("invalid Tier 1 bounds for %s: %+v", iso, p)
			}
		case modern.ConscriptionTierSelectiveLottery:
			t2++
			if p.CallUpRate <= 0 || p.CallUpRate > 0.35 || p.ServiceMonths < 1 || p.ServiceMonths > modern.MaxConscriptionGameplayMonths {
				t.Fatalf("invalid Tier 2 bounds for %s: %+v", iso, p)
			}
		case modern.ConscriptionTierDeJureSuspended:
			t3++
			if p.CallUpRate != 0 {
				t.Fatalf("Tier 3 country %s must have CallUpRate=0, got %v", iso, p.CallUpRate)
			}
			if p.HasPeacetimeRegistration {
				t3Reg++
			}
		case modern.ConscriptionTierVolunteerOrNone:
			t4++
			if p.CallUpRate != 0 || p.Gender != modern.ConscriptNone {
				t.Fatalf("Tier 4 country %s must have zero obligation, got %+v", iso, p)
			}
			if p.NoStandingArmy {
				noArmy++
			}
		}
	}
	if t1 != 40 || t2 != 21 || t3 != 26 || t4 != 99 {
		t.Fatalf("unexpected tier counts: T1=%d T2=%d T3=%d T4=%d (want 40/21/26/99)", t1, t2, t3, t4)
	}
	if t3Reg != 9 || noArmy != 16 {
		t.Fatalf("unexpected subcounts: t3Reg=%d (want 9) noArmy=%d (want 16)", t3Reg, noArmy)
	}
	if fb := modern.CountryConscriptionPolicyFor("ZZZ"); fb.Tier != modern.ConscriptionTierVolunteerOrNone {
		t.Fatalf("expected volunteer fallback for unknown ISO3, got %+v", fb)
	}
}

func TestConscriptionEligibilityDurationAndBuyouts(t *testing.T) {
	kor := modern.CountryConscriptionPolicyFor("KOR")
	if !modern.IsConscriptionEligibleGender(kor, modern.BioSexMale) || !modern.IsConscriptionEligibleGender(kor, "") {
		t.Fatal("expected KOR to draft biological males and empty legacy sex")
	}
	if modern.IsConscriptionEligibleGender(kor, modern.BioSexFemale) {
		t.Fatal("expected KOR not to conscript biological females")
	}
	isr := modern.CountryConscriptionPolicyFor("ISR")
	if !modern.IsConscriptionEligibleGender(isr, modern.BioSexFemale) {
		t.Fatal("expected ISR to conscript both sexes")
	}
	if m := modern.EffectiveConscriptionMonths(isr, modern.BioSexMale, false); m != 32 {
		t.Fatalf("expected ISR male term 32m, got %d", m)
	}
	if f := modern.EffectiveConscriptionMonths(isr, modern.BioSexFemale, false); f != 24 {
		t.Fatalf("expected ISR female term 24m, got %d", f)
	}
	egy := modern.CountryConscriptionPolicyFor("EGY")
	if g0 := modern.EffectiveConscriptionMonths(egy, modern.BioSexMale, false); g0 != 36 {
		t.Fatalf("expected EGY non-grad term 36m, got %d", g0)
	}
	if g1 := modern.EffectiveConscriptionMonths(egy, modern.BioSexMale, true); g1 != 12 {
		t.Fatalf("expected EGY BA grad term 12m, got %d", g1)
	}
	prk := modern.CountryConscriptionPolicyFor("PRK")
	if m := modern.EffectiveConscriptionMonths(prk, modern.BioSexMale, false); m != 36 {
		t.Fatalf("expected PRK gameplay cap 36m, got %d", m)
	}
	if modern.IsConscriptionEligibleGender(modern.CountryConscriptionPolicyFor("ISL"), modern.BioSexMale) {
		t.Fatal("expected NoStandingArmy ISL to be ineligible")
	}
	tur := modern.CountryConscriptionPolicyFor("TUR")
	if tur.BuyoutUSD != 1_250_000 || tur.BuyoutShortMonths != 1 {
		t.Fatalf("unexpected TUR buyout config: %+v", tur)
	}
	arm := modern.CountryConscriptionPolicyFor("ARM")
	if arm.BuyoutUSD != 2_500_000 || arm.BuyoutShortMonths != 0 {
		t.Fatalf("unexpected ARM buyout config: %+v", arm)
	}
	geo := modern.CountryConscriptionPolicyFor("GEO")
	if !geo.BuyoutIsDeferOnly || geo.BuyoutUSD != 370_000 {
		t.Fatalf("unexpected GEO defer buyout config: %+v", geo)
	}
}

func TestMedicalExemptionWarrantsFinesAndStressPause(t *testing.T) {
	if !modern.IsMedicallyExemptFromConscription([]string{modern.CongFrail}, nil, 80) {
		t.Fatal("expected CongFrail medical exemption")
	}
	if !modern.IsMedicallyExemptFromConscription(nil, &modern.HealthComponent{AcquiredMobilityImpaired: true}, 80) {
		t.Fatal("expected mobility impairment medical exemption")
	}
	if !modern.IsMedicallyExemptFromConscription(nil, nil, 40) {
		t.Fatal("expected low health <45 medical exemption")
	}
	if modern.IsMedicallyExemptFromConscription(nil, nil, 70) {
		t.Fatal("healthy actor should not be medically exempt")
	}

	var cs modern.ConscriptionState
	modern.AddDraftEvaderISO3(&cs, "tur")
	modern.AddDraftEvaderISO3(&cs, "RUS")
	modern.AddDraftEvaderISO3(&cs, "RUS")
	if !slices.Equal(cs.EvaderISO3, []string{"RUS", "TUR"}) {
		t.Fatalf("unexpected sorted EvaderISO3: %v", cs.EvaderISO3)
	}
	if !modern.HasDraftEvasionWarrant(cs, "RUS", 30) || modern.HasDraftEvasionWarrant(cs, "RUS", 45) {
		t.Fatal("expected RUS warrant active at 30 and expired past MaxAge+10 (40)")
	}
	modern.RemoveDraftEvaderISO3(&cs, "RUS")
	modern.RemoveDraftEvaderISO3(&cs, "TUR")
	if cs.EvaderISO3 != nil {
		t.Fatalf("expected nil EvaderISO3 after clearing all entries, got %v", cs.EvaderISO3)
	}

	fineLow := modern.ConscriptionEvasionFineLocal(100_000, 0.6)
	fineHigh := modern.ConscriptionEvasionFineLocal(100_000, 1.8)
	if fineLow != 300_000 || fineHigh != 1_200_000 {
		t.Fatalf("unexpected fine scaling: low=%d high=%d", fineLow, fineHigh)
	}
	if s := modern.ConscriptionEvasionSentenceMonths(0.6); s != 3 {
		t.Fatalf("expected 3m sentence for 0.6 harshness, got %d", s)
	}
	if s := modern.ConscriptionEvasionSentenceMonths(1.8); s != 24 {
		t.Fatalf("expected 24m sentence for 1.8 harshness, got %d", s)
	}

	// Verify active status helpers & stress pause waives employment/study overload while adding calibrated service stress.
	activeCS := modern.ConscriptionState{Status: modern.ConscriptionStatusActive, MonthsLeft: 6}
	if !modern.IsInFullTimeConscription(activeCS) || !modern.IsInAnyActiveConscription(activeCS) {
		t.Fatal("expected active non-weekend conscription to report full-time and active")
	}
	wkndCS := modern.ConscriptionState{Status: modern.ConscriptionStatusActive, MonthsLeft: 6, WeekendOnlyActive: true}
	if modern.IsInFullTimeConscription(wkndCS) || !modern.IsInAnyActiveConscription(wkndCS) {
		t.Fatal("expected MEX weekend-only conscription not to report full-time pause")
	}

	working := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears: 20, Employed: true, CareerRung: 4, EnrolledDegree: "bachelors",
		SelfManagedBizCount: 1, UnemployedMonths: 12,
	})
	paused := modern.OngoingStressLoad(modern.OngoingStressInput{
		AgeYears: 20, Employed: true, CareerRung: 4, EnrolledDegree: "bachelors",
		SelfManagedBizCount: 1, UnemployedMonths: 12,
		Conscripted: true, OnServicePause: true, ConscriptionHarshness: 1.0,
	})
	if paused.ConcurrentSwitchBW != 0 || paused.WorkLifeAmbient >= working.WorkLifeAmbient {
		t.Fatalf("expected OnServicePause to waive employed+study strain: working=%+v paused=%+v", working, paused)
	}
	legacyCon := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 20, Conscripted: true})
	wkndStress := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 20, Conscripted: true, ConscriptionWeekend: true})
	civStress := modern.OngoingStressLoad(modern.OngoingStressInput{AgeYears: 20, Conscripted: true, ConscriptionCivilian: true})
	if !(wkndStress.WorkLifeAmbient < civStress.WorkLifeAmbient && civStress.WorkLifeAmbient < legacyCon.WorkLifeAmbient) {
		t.Fatalf("unexpected service stress ordering: wknd=%.1f civ=%.1f legacy=%.1f", wkndStress.WorkLifeAmbient, civStress.WorkLifeAmbient, legacyCon.WorkLifeAmbient)
	}

	// Verify VeteranInterviewBonus + ComputeInterviewOdds factor.
	tags := map[string]bool{modern.TagVeteranService: true}
	bonus := modern.VeteranInterviewBonus(tags, "ISR", "defense")
	if bonus != 0.05 {
		t.Fatalf("expected +0.05 ISR defense veteran bonus, got %v", bonus)
	}
	if modern.VeteranInterviewBonus(tags, "BRA", "defense") != 0 {
		t.Fatal("expected zero veteran bonus in non-prestige country BRA")
	}
	if modern.VeteranInterviewBonus(tags, "ISR", "arts") != 0 {
		t.Fatal("expected zero veteran bonus on unrelated arts track")
	}
	oddsWithVet := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 50, Unemp: 0.05,
		Career:             modern.CareerDef{MinEducation: 40, SectorID: "defense", TrackID: "defense"},
		VeteranHiringBonus: bonus,
	})
	oddsNoVet := modern.ComputeInterviewOdds(modern.InterviewOddsInput{
		Edu: 50, Unemp: 0.05,
		Career: modern.CareerDef{MinEducation: 40, SectorID: "defense", TrackID: "defense"},
	})
	if oddsWithVet.FinalOdds <= oddsNoVet.FinalOdds {
		t.Fatalf("expected VeteranHiringBonus to boost ComputeInterviewOdds: with=%v no=%v", oddsWithVet, oddsNoVet)
	}
	_ = kernel.Amount(0)
}

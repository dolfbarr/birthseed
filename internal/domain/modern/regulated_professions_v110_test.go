package modern_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV110RegulatedProfessionsDomainHelpers(t *testing.T) {
	t.Parallel()

	// 1. Civil-law Master's in law_jurisprudence satisfies DegreeProfessional in CIS/DEU/FRA/BRA, not USA.
	lawMA := []modern.EarnedDegree{{Tier: modern.DegreeMasters, MajorID: "law_jurisprudence", CountryISO3: "RUS"}}
	for _, iso := range []string{"RUS", "DEU", "FRA", "BRA", "EGY"} {
		if !modern.SatisfiesDegree(lawMA, nil, modern.DegreeProfessional, "law_jurisprudence", iso, false) {
			t.Fatalf("expected law MA to satisfy DegreeProfessional in %s", iso)
		}
	}
	if modern.SatisfiesDegree(lawMA, nil, modern.DegreeProfessional, "law_jurisprudence", "USA", false) {
		t.Fatal("expected law MA NOT to satisfy US JD DegreeProfessional")
	}

	// 2. Medical Master's & GEM 48m eligibility: allowed for STEM/nursing/legacy-med BAs, blocked for CS/Econ.
	stemBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "natural_sciences", CountryISO3: "DEU"}}
	nursBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "pharmacy_nursing", CountryISO3: "RUS"}}
	econBA := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "economics_finance", CountryISO3: "USA"}}
	for _, good := range [][]modern.EarnedDegree{stemBA, nursBA} {
		if !modern.CanEnrollMedicalMasters(good, nil) || !modern.ConversionMastersEligible(good, nil, "medicine_clinical") {
			t.Fatalf("expected CanEnrollMedicalMasters/ConversionMastersEligible true for %+v", good)
		}
		if !modern.GraduateEntryMedicineEligible(good, nil) {
			t.Fatalf("expected GraduateEntryMedicineEligible true for %+v", good)
		}
		if dur := modern.EffectiveDegreeDurationMonths("DEU", modern.DegreeProfessional, "medicine_clinical", good, nil); dur != 48 {
			t.Fatalf("expected 48m GEM duration in DEU, got %d", dur)
		}
		if dur := modern.EffectiveDegreeDurationMonths("RUS", modern.DegreeProfessional, "medicine_clinical", good, nil); dur != 48 {
			t.Fatalf("expected 48m GEM duration in RUS, got %d", dur)
		}
	}
	if modern.CanEnrollMedicalMasters(econBA, nil) || modern.ConversionMastersEligible(econBA, nil, "medicine_clinical") {
		t.Fatal("expected Econ BA rejected for medicine_clinical Master's")
	}
	if dur := modern.EffectiveDegreeDurationMonths("DEU", modern.DegreeProfessional, "medicine_clinical", econBA, nil); dur != 72 {
		t.Fatalf("expected non-GEM 72m in DEU for Econ BA, got %d", dur)
	}

	// 3. Country profiles, residency/clerkship/judicial durations, and role predicates.
	if p := modern.LegalQualificationProfileForCountry("USA"); p != modern.LegalProfileNorthAmericaBar {
		t.Fatalf("USA legal profile=%q", p)
	}
	if p := modern.LegalQualificationProfileForCountry("GBR"); p != modern.LegalProfileCommonwealthSplit {
		t.Fatalf("GBR legal profile=%q", p)
	}
	if p := modern.LegalQualificationProfileForCountry("DEU"); p != modern.LegalProfileCivilLawReferendariat {
		t.Fatalf("DEU legal profile=%q", p)
	}
	if p := modern.LegalQualificationProfileForCountry("RUS"); p != modern.LegalProfileCISJuristAdvocate {
		t.Fatalf("RUS legal profile=%q", p)
	}
	if p := modern.LegalQualificationProfileForCountry("BRA"); p != modern.LegalProfileCivilLawReferendariat {
		t.Fatalf("BRA legal profile=%q", p)
	}
	if modern.ResidencyDurationMonthsForCountry("RUS", "general") != 24 || modern.ResidencyDurationMonthsForCountry("RUS", "surgery") != 36 {
		t.Fatal("unexpected RUS residency durations")
	}
	if modern.ResidencyDurationMonthsForCountry("USA", "general") != 36 || modern.ResidencyDurationMonthsForCountry("USA", "surgery") != 60 {
		t.Fatal("unexpected USA residency durations")
	}
	if modern.LegalClerkshipDurationMonthsForCountry("USA") != 0 || modern.LegalClerkshipDurationMonthsForCountry("DEU") != 24 || modern.LegalClerkshipDurationMonthsForCountry("RUS") != 24 || modern.LegalClerkshipDurationMonthsForCountry("CAN") != 12 {
		t.Fatal("unexpected legal clerkship durations")
	}
	if modern.JudicialMinExperienceMonthsForCountry("RUS") != 60 || modern.JudicialMinExperienceMonthsForCountry("DEU") != 24 || modern.JudicialMinExperienceMonthsForCountry("GBR") != 60 || modern.JudicialMinExperienceMonthsForCountry("USA") != 48 {
		t.Fatal("unexpected judicial experience minimums")
	}
	if modern.JudicialMinAgeForCountry("RUS") != 25 || modern.JudicialMinAgeForCountry("USA") != 28 {
		t.Fatal("unexpected judicial age minimums")
	}
	for _, r := range []string{"trial_judge", "appellate_judge", "supreme_court_justice"} {
		if !modern.IsJudicialRole(r) {
			t.Fatalf("expected IsJudicialRole(%q)=true", r)
		}
	}
	if modern.IsJudicialRole("legal_associate") || !modern.IsResidencyRole("surgical_resident") || !modern.IsSurgicalRole("chief_of_surgery") || !modern.IsLegalClerkshipRole("judicial_clerk") {
		t.Fatal("unexpected role predicate result")
	}
	if modern.PrimaryMajorForTrack("law") != "law_jurisprudence" || modern.PrimaryMajorForTrack("medicine") != "medicine_clinical" || modern.PrimaryMajorForTrack("allied_health") != "pharmacy_nursing" {
		t.Fatal("unexpected PrimaryMajorForTrack mappings")
	}
	for _, iso := range []string{"USA", "JPN", "DEU", "RUS", "GBR", "BRA"} {
		for _, lang := range []string{"en", "ru"} {
			if strings.TrimSpace(modern.ProfessionalStep1Subtitle(iso, lang)) == "" {
				t.Fatalf("empty ProfessionalStep1Subtitle(%s, %s)", iso, lang)
			}
		}
	}

	// 4. NextCareerRung covers all new v1.1.0 surgical, allied health, prosecution & judicial chains.
	for from, want := range map[string]string{
		"surgical_resident":           "attending_surgeon",
		"attending_surgeon":           "senior_surgeon",
		"senior_surgeon":              "chief_of_surgery",
		"attending_physician":         "senior_consultant_physician",
		"senior_consultant_physician": "chief_clinical_specialist",
		"general_dentist":             "dental_surgeon",
		"legal_trainee_clerk":         "legal_associate",
		"judicial_clerk":              "trial_judge",
		"trial_judge":                 "appellate_judge",
		"appellate_judge":             "supreme_court_justice",
		"assistant_prosecutor":        "senior_prosecutor",
		"senior_prosecutor":           "attorney_general",
		"in_house_counsel":            "general_counsel_clo",
	} {
		step, ok := modern.NextCareerRung(from)
		if !ok || step.NextCareerID != want {
			t.Fatalf("NextCareerRung(%q) = (%+v, %v), want %q", from, step, ok, want)
		}
	}

	// 5. ActiveCredTags filters suspended and permanently revoked tags.
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	ws.Clock.Tick = 10
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	actor := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		Tags: map[string]bool{"licensed_md": true, "bar_admitted": true, "judicial_qualified": true},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		RevokedCredTags:    map[string]bool{"bar_admitted": true},
		SuspendedCredUntil: map[string]kernel.Tick{"licensed_md": 16},
	})
	tags := modern.ActiveCredTags(ws, reg, nil, actor, "USA")
	if slices.Contains(tags, "bar_admitted") || slices.Contains(tags, "licensed_md") || !slices.Contains(tags, "judicial_qualified") {
		t.Fatalf("expected only judicial_qualified active, got %v", tags)
	}
	ws.Clock.Tick = 16
	tagsAfter := modern.ActiveCredTags(ws, reg, nil, actor, "USA")
	if !slices.Contains(tagsAfter, "licensed_md") || slices.Contains(tagsAfter, "bar_admitted") {
		t.Fatalf("expected licensed_md restored after suspension expiry and bar_admitted still revoked, got %v", tagsAfter)
	}
}

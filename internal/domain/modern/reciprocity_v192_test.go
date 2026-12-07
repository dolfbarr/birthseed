package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
)

func TestLicenseReciprocityMatrixAndBlocsMask(t *testing.T) {
	t.Parallel()

	// 1. EU/EEA Directive 2005/36/EC automatic recognition vs Bar/Engineering APT.
	euMed := modern.EvaluateLicenseReciprocity("DEU", "FRA", "medical_board_license")
	if !euMed.AutomaticRecognition || euMed.FeeMult != 0 || euMed.BlocKey != "eu_eea_ch" {
		t.Fatalf("expected DEU->FRA MD automatic recognition, got %+v", euMed)
	}
	euBar := modern.EvaluateLicenseReciprocity("DEU", "FRA", "bar_exam_license")
	if euBar.AutomaticRecognition || euBar.FeeMult != 0.20 || euBar.OddsDelta != 0.10 {
		t.Fatalf("expected DEU->FRA bar 20%% / +10%%, got %+v", euBar)
	}

	// 2. Trans-Tasman TTMRA (AUS <-> NZL): automatic across professions, 5% bar filing.
	ttmraEng := modern.EvaluateLicenseReciprocity("AUS", "NZL", "pe_engineering_license")
	if !ttmraEng.AutomaticRecognition || ttmraEng.FeeMult != 0 || ttmraEng.BlocKey != "ttmra" {
		t.Fatalf("expected AUS->NZL pe_engineering automatic, got %+v", ttmraEng)
	}
	ttmraBar := modern.EvaluateLicenseReciprocity("AUS", "NZL", "bar_exam_license")
	if ttmraBar.AutomaticRecognition || ttmraBar.FeeMult != 0.05 || ttmraBar.OddsDelta != 0.25 {
		t.Fatalf("expected AUS->NZL bar 5%% / +25%%, got %+v", ttmraBar)
	}

	// 3. Washington Accord engineering (GBR -> USA = 10% / +20%), while cross-system bar USA -> DEU = 50% / -12%.
	waEng := modern.EvaluateLicenseReciprocity("GBR", "USA", "licensed_engineer")
	if waEng.AutomaticRecognition || waEng.FeeMult != 0.10 || waEng.OddsDelta != 0.20 || waEng.BlocKey != "washington_accord" {
		t.Fatalf("expected GBR->USA engineering Washington Accord, got %+v", waEng)
	}
	crossBar := modern.EvaluateLicenseReciprocity("USA", "DEU", "bar_exam_license")
	if crossBar.AutomaticRecognition || crossBar.FeeMult != 0.50 || crossBar.OddsDelta != -0.12 || crossBar.BlocKey != "cross_system" {
		t.Fatalf("expected USA->DEU bar cross_system 50%% / -12%%, got %+v", crossBar)
	}
	crossTeach := modern.EvaluateLicenseReciprocity("USA", "DEU", "teaching_license")
	if crossTeach.AutomaticRecognition || crossTeach.FeeMult != 0.45 {
		t.Fatalf("expected USA->DEU teaching_license non-auto, got %+v", crossTeach)
	}

	// 4. GCC, ASEAN, EAEU, CAMES, US-PRI, US-CA, SameFamily checks.
	gccMed := modern.EvaluateLicenseReciprocity("SAU", "ARE", "medical_board_license")
	if gccMed.AutomaticRecognition || gccMed.FeeMult != 0.10 || gccMed.BlocKey != "gcc" {
		t.Fatalf("expected SAU->ARE medical gcc 10%%, got %+v", gccMed)
	}
	eaeuMed := modern.EvaluateLicenseReciprocity("RUS", "KAZ", "medical_board_license")
	if eaeuMed.AutomaticRecognition || eaeuMed.FeeMult != 0.15 || eaeuMed.BlocKey != "eaeu" {
		t.Fatalf("expected RUS->KAZ medical eaeu 15%%, got %+v", eaeuMed)
	}
	camesBar := modern.EvaluateLicenseReciprocity("SEN", "CIV", "bar_exam_license")
	if camesBar.AutomaticRecognition || camesBar.FeeMult != 0.20 || camesBar.BlocKey != "cames" {
		t.Fatalf("expected SEN->CIV bar cames 20%%, got %+v", camesBar)
	}
	priMed := modern.EvaluateLicenseReciprocity("USA", "PRI", "medical_board_license")
	if !priMed.AutomaticRecognition || priMed.FeeMult != 0 {
		t.Fatalf("expected USA->PRI medical auto, got %+v", priMed)
	}
	if modern.ReciprocityBlocsMaskForISO("DEU")&modern.ReciprocityBlocEU_EEA_CH == 0 {
		t.Fatal("expected DEU to have ReciprocityBlocEU_EEA_CH bit")
	}
	if modern.ReciprocityBlocsMaskForISO("AUS")&modern.ReciprocityBlocTTMRA == 0 {
		t.Fatal("expected AUS to have ReciprocityBlocTTMRA bit")
	}

	// 5. Additional blocs & license classes to cover full reciprocity matrix.
	for _, tc := range []struct {
		orig, work, item string
		wantAuto         bool
		wantFee          float64
		wantBloc         string
	}{
		{"", "DEU", "medical_board_license", true, 0.0, "same_country"},
		{"DEU", "DEU", "unknown_item_id", true, 0.0, "same_country"},
		{"DEU", "FRA", "unknown_item_id", true, 0.0, "same_country"},
		{"DEU", "FRA", "clinical_psych_license", false, 0.15, "eu_eea_ch"},
		{"AUS", "NZL", "atpl_pilot_license", true, 0.0, "ttmra"},
		{"USA", "PRI", "bar_exam_license", false, 0.15, "us_territory"},
		{"USA", "CAN", "drivers_license", true, 0.0, "us_ca"},
		{"USA", "CAN", "medical_board_license", false, 0.15, "us_ca"},
		{"USA", "CAN", "atpl_pilot_license", false, 0.10, "us_ca"},
		{"USA", "CAN", "bar_exam_license", false, 0.25, "us_ca"},
		{"USA", "CAN", "teaching_license", false, 0.20, "us_ca"},
		{"SAU", "ARE", "bar_exam_license", false, 0.25, "gcc"},
		{"SAU", "ARE", "teaching_license", false, 0.15, "gcc"},
		{"SAU", "ARE", "atpl_pilot_license", false, 0.10, "gcc"},
		{"SGP", "MYS", "medical_board_license", false, 0.15, "asean_mra"},
		{"THA", "MYS", "pe_engineering_license", false, 0.15, "asean_mra"},
		{"SGP", "MYS", "bar_exam_license", false, 0.35, "asean_mra"},
		{"SGP", "MYS", "teaching_license", false, 0.25, "asean_mra"},
		{"RUS", "KAZ", "pe_engineering_license", false, 0.10, "eaeu"},
		{"RUS", "KAZ", "bar_exam_license", false, 0.25, "eaeu"},
		{"RUS", "KAZ", "atpl_pilot_license", false, 0.10, "eaeu"},
		{"SEN", "CIV", "atpl_pilot_license", false, 0.15, "cames"},
		{"DEU", "GBR", "medical_board_license", false, 0.25, "same_family"},
		{"DEU", "GBR", "bar_exam_license", false, 0.35, "same_family"},
		{"DEU", "GBR", "atpl_pilot_license", false, 0.15, "same_family"},
		{"DEU", "GBR", "drivers_license", false, 0.25, "same_family"},
		{"JPN", "BRA", "medical_board_license", false, 0.50, "cross_system"},
		{"JPN", "BRA", "pe_engineering_license", false, 0.40, "cross_system"},
		{"JPN", "BRA", "atpl_pilot_license", false, 0.15, "cross_system"},
		{"JPN", "BRA", "drivers_license", false, 0.35, "cross_system"},
	} {
		got := modern.EvaluateLicenseReciprocity(tc.orig, tc.work, tc.item)
		if got.AutomaticRecognition != tc.wantAuto || got.FeeMult != tc.wantFee || got.BlocKey != tc.wantBloc {
			t.Fatalf("EvaluateLicenseReciprocity(%s,%s,%s) = %+v, want auto=%v fee=%.2f bloc=%s",
				tc.orig, tc.work, tc.item, got, tc.wantAuto, tc.wantFee, tc.wantBloc)
		}
	}
	if modern.ReciprocityBlocsMaskForISO("") != 0 {
		t.Fatal("expected empty ISO reciprocity mask = 0")
	}
	if modern.ReciprocityBlocsMaskForISO("BRA")&modern.ReciprocityBlocMercosur == 0 {
		t.Fatal("expected BRA to carry ReciprocityBlocMercosur")
	}
}

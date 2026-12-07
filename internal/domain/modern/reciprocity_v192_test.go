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
}

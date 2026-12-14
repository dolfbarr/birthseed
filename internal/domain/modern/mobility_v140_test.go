package modern

import (
	"slices"
	"testing"

	"birthseed/internal/kernel"
)

func TestV0140LanguageAndMobility186Parity(t *testing.T) {
	t.Parallel()

	langISOs := AllLanguageProfileISO3s()
	lawISOs := AllIdentityFamilyLawISO3s()
	if len(langISOs) != 186 {
		t.Fatalf("expected 186 countries in language table, got %d", len(langISOs))
	}
	if !slices.Equal(langISOs, lawISOs) {
		t.Fatalf("language ISO3 table diverged from 186 identity law ISO3s: len(lang)=%d len(law)=%d", len(langISOs), len(lawISOs))
	}

	for _, iso := range langISOs {
		lp := CountryLanguageProfileForISO(iso)
		if len(lp.PrimaryLangs) == 0 {
			t.Fatalf("%s missing primary languages", iso)
		}
		if lp.EnglishTier != EnglishTierHigh && lp.EnglishTier != EnglishTierModerate && lp.EnglishTier != EnglishTierLow {
			t.Fatalf("%s invalid EnglishTier %q", iso, lp.EnglishTier)
		}
		if lp.VisaCriminalStrictness != VisaCrimStrict && lp.VisaCriminalStrictness != VisaCrimModerate && lp.VisaCriminalStrictness != VisaCrimLenient {
			t.Fatalf("%s invalid VisaCriminalStrictness %q", iso, lp.VisaCriminalStrictness)
		}
		mp := CountryMobilityProfileForISO(iso, 20_000)
		if mp.PassportTier < 1 || mp.PassportTier > 4 || mp.NaturalizationYears < 3 || mp.PRYears < 3 {
			t.Fatalf("%s invalid mobility profile: %+v", iso, mp)
		}
		if mp.SkilledVisaFeeUSD <= 0 || mp.PRFeeUSD <= 0 || mp.NaturalizationFeeUSD <= 0 {
			t.Fatalf("%s missing positive visa/residency fee: %+v", iso, mp)
		}
	}

	// Verify ESP Golden Visa abolished Apr 2025, PRT non-RE Golden Visa active, Dual Citizenship flags.
	if esp := CountryMobilityProfileForISO("ESP", 35_000); esp.GoldenVisaMinUSD != 0 {
		t.Fatalf("expected ESP Golden Visa closed (0), got %d", esp.GoldenVisaMinUSD)
	}
	if prt := CountryMobilityProfileForISO("PRT", 30_000); prt.GoldenVisaMinUSD != 55_000_000 || prt.GoldenVisaAllowRealEstate {
		t.Fatalf("unexpected PRT Golden Visa spec: %+v", prt)
	}
	if !GoldenVisaGrantsInstantPR("MLT") || !GoldenVisaGrantsInstantPR("USA") || GoldenVisaGrantsInstantPR("GRC") {
		t.Fatal("instant PR flag mismatch across MLT/USA/GRC")
	}
	for _, noDual := range []string{"JPN", "SGP", "AUT", "NLD", "CHN", "IND"} {
		if CountryMobilityProfileForISO(noDual, 30_000).DualCitizenshipAllowed {
			t.Fatalf("expected %s to disallow dual citizenship", noDual)
		}
	}
	for _, yesDual := range []string{"DEU", "USA", "GBR", "CAN", "AUS", "FRA", "RUS", "BRA"} {
		if !CountryMobilityProfileForISO(yesDual, 30_000).DualCitizenshipAllowed {
			t.Fatalf("expected %s to allow dual citizenship", yesDual)
		}
	}
}

func TestV0140LanguagesFluencyFamilyAndModifers(t *testing.T) {
	t.Parallel()

	// Seed age-18 GER vs JPN vs USA English baselines.
	deu18 := SeedInitialLanguages("DEU", 18, 12, "private")
	jpn18 := SeedInitialLanguages("JPN", 18, 10, "public")
	usa18 := SeedInitialLanguages("USA", 18, 10, "public")
	if deu18[LangGerman] != 100 || deu18[LangEnglish] <= jpn18[LangEnglish] || usa18[LangEnglish] != 100 {
		t.Fatalf("unexpected seeded languages: deu=%v jpn=%v usa=%v", deu18, jpn18, usa18)
	}
	child12 := SeedInitialLanguages("DEU", 12, 10, "public")
	if child12[LangEnglish] >= deu18[LangEnglish] || child12[LangEnglish] <= 0 {
		t.Fatalf("expected mid-schooling partial English at age 12, got %v", child12)
	}

	// Mutual intelligibility matching (ROU<->MDA, SRB<->HRV<->BIH<->MNE).
	if _, sc := HostLanguageFluency(map[string]float64{"local_national:MDA": 90}, "ROU"); sc != 90 {
		t.Fatalf("expected ROU<->MDA mutual intelligibility match 90, got %.1f", sc)
	}
	if _, sc := HostLanguageFluency(map[string]float64{"local_national:HRV": 85}, "SRB"); sc != 85 {
		t.Fatalf("expected SRB<->HRV mutual intelligibility match 85, got %.1f", sc)
	}
	if _, sc := HostLanguageFluency(map[string]float64{"local_national:THA": 82}, "LAO"); sc != 82 {
		t.Fatalf("expected THA<->LAO mutual intelligibility match 82, got %.1f", sc)
	}
	if _, sc := HostLanguageFluency(map[string]float64{"local_national:LAO": 79}, "THA"); sc != 79 {
		t.Fatalf("expected LAO<->THA mutual intelligibility match 79, got %.1f", sc)
	}

	// Same-family 35% faster learning (Spanish fluent -> Portuguese vs Japanese).
	esKnown := map[string]float64{LangSpanish: 100}
	ptGain := LanguageCourseMonthlyGain(LangPortuguese, esKnown, 10)
	itGain := LanguageCourseMonthlyGain(LangItalian, map[string]float64{}, 10)
	jaGain := LanguageCourseMonthlyGain(LangJapanese, esKnown, 10)
	if ptGain <= itGain || ptGain <= jaGain {
		t.Fatalf("expected Spanish->Portuguese family bonus > unassisted Romance/Japanese: pt=%.2f it=%.2f ja=%.2f", ptGain, itGain, jaGain)
	}
	if ImmersionMonthlyGain(LangSpanish, true) <= ImmersionMonthlyGain(LangSpanish, false) {
		t.Fatal("expected onsite work/study immersion > passive residence immersion")
	}

	// Job & social modifiers + CEFR + B2 floor tracking.
	if d := ForeignJobLanguageLogDelta(map[string]float64{LangEnglish: 80}, "NLD", "tech"); d != -0.25 {
		t.Fatalf("expected high-English NLD tech waiver -0.25, got %.2f", d)
	}
	if d := ForeignJobLanguageLogDelta(map[string]float64{LangEnglish: 80}, "DEU", "legal"); d != -1.45 {
		t.Fatalf("expected legal -1.45 penalty without B2 German, got %.2f", d)
	}
	if m := SocialLanguageFriendMult(map[string]float64{LangJapanese: 20}, "JPN"); m != 0.85 {
		t.Fatalf("expected 0.85 social speed multiplier when <40 A2, got %.2f", m)
	}
	for _, pair := range []struct {
		s float64
		w string
	}{{10, "A1"}, {25, "A2"}, {45, "B1"}, {65, "B2"}, {85, "C1"}, {96, "C2"}} {
		if got := CEFRBand(pair.s); got != pair.w {
			t.Fatalf("CEFRBand(%.0f) = %s, want %s", pair.s, got, pair.w)
		}
	}
	var pc PersonComponent
	RecordB2Achieved(&pc, LangFrench, 62)
	RecordB2Achieved(&pc, LangFrench, 75)
	if !HasB2Achieved(pc, LangFrench) || len(pc.B2AchievedLangs) != 1 {
		t.Fatalf("unexpected B2 tracking: %+v", pc.B2AchievedLangs)
	}
	if list := LearnableLanguagesForTarget("JPN"); len(list) < 20 || list[0] != LangJapanese {
		t.Fatalf("expected Japanese prioritized first in LearnableLanguagesForTarget(JPN), got %v", list[:4])
	}
}

func TestV0140BlocsEntryAuthorizationWorkAndOdds(t *testing.T) {
	t.Parallel()

	// All 7 blocs work bidirectionally, and IRL bridges EU + CTA UK/IE.
	blocs := [][3]string{
		{"DEU", "FRA", BlocEUEEA},
		{"GBR", "IRL", BlocCTAUKIE},
		{"IRL", "SWE", BlocEUEEA},
		{"AUS", "NZL", BlocTransTasman},
		{"BRA", "ARG", BlocMercosur},
		{"RUS", "KAZ", BlocEAEU},
		{"ARE", "SAU", BlocGCC},
		{"NGA", "GHA", BlocECOWAS},
	}
	for _, b := range blocs {
		ok, name := SharesMobilityBloc([]string{b[0]}, b[1])
		if !ok || name != b[2] {
			t.Fatalf("expected %s->%s bloc %s, got ok=%v name=%q", b[0], b[1], b[2], ok, name)
		}
	}

	pc := PersonComponent{
		CitizenshipISO3s: []string{"DEU"},
		VisaBanUntil:     map[string]kernel.Tick{"TUR": 50},
	}
	// Free movement in FRA, visa required in USA, sanctioned/banned in TUR and PRK.
	if st, _, _ := EvaluateEntryAuthorization(pc, "DEU", "DEU", "FRA", 0, 10); st != VisaStatusFreeMove {
		t.Fatalf("expected free_move DEU->FRA, got %s", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pc, "DEU", "DEU", "USA", 0, 10); st != VisaStatusVisaRequired {
		t.Fatalf("expected visa_required DEU->USA, got %s", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pc, "DEU", "DEU", "TUR", 0, 10); st != VisaStatusSanctioned {
		t.Fatalf("expected sanctioned_blocked while TUR ban active, got %s", st)
	}
	if st, _, _ := EvaluateEntryAuthorization(pc, "DEU", "DEU", "PRK", 0, 10); st != VisaStatusSanctioned {
		t.Fatalf("expected PRK sanctioned_blocked, got %s", st)
	}

	// Skilled work visa grants entry and employer-bound / transferable work rights; remote-only & pending asylum blocked locally.
	UpsertVisaRecord(&pc, VisaRecord{
		CountryISO3: "USA", Kind: VisaSkilledWork, SponsorFirmID: 99, GrantedAtTick: 10, ExpiresAtTick: 46, WorkRight: WorkRightEmployerBound,
	})
	if st, av, _ := EvaluateEntryAuthorization(pc, "DEU", "DEU", "USA", 0, 12); st != VisaStatusActiveVisa || av == nil {
		t.Fatalf("expected active_visa for USA, got %s %+v", st, av)
	}
	if okW, _ := CanWorkLocally(pc, "DEU", "USA", 99, 0, 12); !okW {
		t.Fatal("expected sponsor firm 99 allowed")
	}
	if okW, _ := CanWorkLocally(pc, "DEU", "USA", 100, 0, 12); okW {
		t.Fatal("expected non-sponsoring firm 100 blocked on employer-bound visa")
	}
	if okW, _ := CanWorkLocally(pc, "DEU", "USA", 100, 1, 12); !okW {
		t.Fatal("expected tier-1 sponsoring firm allowed for transfer")
	}

	UpsertVisaRecord(&pc, VisaRecord{CountryISO3: "JPN", Kind: VisaDigitalNomad, WorkRight: WorkRightRemoteOnly, GrantedAtTick: 10, ExpiresAtTick: 22})
	if okW, _ := CanWorkLocally(pc, "DEU", "JPN", 200, 1, 12); okW {
		t.Fatal("expected digital nomad remote-only visa to block local domestic job")
	}
	RemoveVisaRecord(&pc, "JPN", VisaDigitalNomad)
	if FindActiveVisa(pc.ActiveVisas, "JPN", 12) != nil {
		t.Fatal("expected removed visa absent")
	}

	// Asylum eligibility & odds monotonicity (crisis + SOGIESC).
	eligSafe, _, _ := EligibleForAsylumPathway("DEU", "", 85, 0.0, PersonComponent{BiologicalSex: BioSexMale, GenderIdentity: GenderMan, RomanticOrientation: OrientHetero})
	if eligSafe {
		t.Fatal("expected safe DEU citizen ineligible for asylum")
	}
	eligCrisis, _, _ := EligibleForAsylumPathway("SDN", "", 15, 0.85, PersonComponent{BiologicalSex: BioSexMale, GenderIdentity: GenderMan, RomanticOrientation: OrientHetero})
	if !eligCrisis {
		t.Fatal("expected low-stability crisis origin eligible for asylum")
	}
	eligSogiesc, sogFlag, boost := EligibleForAsylumPathway("UGA", "", 65, 0.1, PersonComponent{BiologicalSex: BioSexMale, GenderIdentity: GenderMan, RomanticOrientation: OrientHomo, DocumentedStatePersecution: true})
	if !eligSogiesc || !sogFlag || boost <= 0 {
		t.Fatalf("expected v0.13.1 SOGIESC asylum eligibility in UGA, got %v/%v/%.2f", eligSogiesc, sogFlag, boost)
	}
	eligKano, sogKano, boostKano := EligibleForAsylumPathway("NGA", "world:city:nga_kano", 65, 0.0, PersonComponent{BiologicalSex: BioSexMale, GenderIdentity: GenderMan, RomanticOrientation: OrientHomo})
	if !eligKano || !sogKano || boostKano <= 0 {
		t.Fatalf("expected city-level SOGIESC asylum eligibility in NGA Kano CC override, got %v/%v/%.2f", eligKano, sogKano, boostKano)
	}
	oAsyLow := ComputeAsylumRecognitionOdds(34, 0.0, false, 0)
	oAsyHigh := ComputeAsylumRecognitionOdds(12, 0.90, true, boost)
	if oAsyHigh.FinalOdds <= oAsyLow.FinalOdds {
		t.Fatalf("expected severe crisis + SOGIESC asylum odds > mild crisis: %.3f vs %.3f", oAsyHigh.FinalOdds, oAsyLow.FinalOdds)
	}

	// US O-1 / science vs lottery-capped tech odds; PR & naturalization odds; presence/move windows.
	oLottery := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{TargetISO3: "USA", PassportTier: 2, QualTier: 1, SectorID: "tech"})
	oO1 := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{TargetISO3: "USA", PassportTier: 1, QualTier: 3, Rep: 75, PeakRung: 5, HostLangFluency: 90, HasLocalDegree: true, SectorID: "tech"})
	if oO1.FinalOdds <= oLottery.FinalOdds {
		t.Fatalf("expected US O-1 + local degree + Tier 1 odds > H-1B lottery: %.3f vs %.3f", oO1.FinalOdds, oLottery.FinalOdds)
	}
	if ComputeInvestorVisaOdds(LegalStatusClean, 0, VisaCrimStrict).FinalOdds <= ComputeInvestorVisaOdds(LegalStatusIndicted, 80, VisaCrimStrict).FinalOdds {
		t.Fatal("expected indicted criminal status to lower investor visa odds")
	}
	if ComputePermanentResidencyOdds(84, 60, 80, true, LegalStatusClean).FinalOdds <= ComputePermanentResidencyOdds(60, 60, 20, false, LegalStatusClean).FinalOdds {
		t.Fatal("expected fluent employed long-resident PR odds > unemployed A1")
	}
	if ComputeNaturalizationOdds(96, 60, 90, LegalStatusClean).FinalOdds <= ComputeNaturalizationOdds(60, 60, 52, LegalStatusUnderAudit).FinalOdds {
		t.Fatal("expected clean C1 naturalization odds > under_audit B1")
	}

	for i := 0; i < 15; i++ {
		UpsertPresenceWindow(&pc, "DEU")
		RecordRecentMove(&pc, kernel.Tick(i*3))
	}
	if len(pc.PresenceWindow) != 12 {
		t.Fatalf("expected PresenceWindow capped at 12, got %d", len(pc.PresenceWindow))
	}
	if USDToLocalRounded(10_000, 1.5) != 15_000 {
		t.Fatalf("unexpected USDToLocalRounded output: %d", USDToLocalRounded(10_000, 1.5))
	}
}

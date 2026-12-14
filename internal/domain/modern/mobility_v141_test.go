package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestStudentWorkPolicyAndPostStudyWork(t *testing.T) {
	t.Parallel()

	usaPol := StudentWorkPolicyForISO("USA", DegreeMasters)
	if usaPol.PartTimeFraction != 0.50 || !usaPol.CampusOnly || usaPol.AllowBusiness {
		t.Fatalf("unexpected USA student policy: %+v", usaPol)
	}
	if got := PostStudyWorkMonthsFor("USA", DegreeMasters, "cs_ict"); got != 36 {
		t.Fatalf("expected 36m STEM OPT in USA, got %d", got)
	}
	if got := PostStudyWorkMonthsFor("USA", DegreeMasters, "economics_finance"); got != 12 {
		t.Fatalf("expected 12m non-STEM OPT in USA, got %d", got)
	}

	gbrVoc := StudentWorkPolicyForISO("GBR", DegreeVocational)
	if gbrVoc.PartTimeFraction != 0.25 || gbrVoc.AllowBusiness {
		t.Fatalf("unexpected GBR vocational policy: %+v", gbrVoc)
	}
	if got := PostStudyWorkMonthsFor("GBR", DegreePhD, "humanities_languages"); got != 36 {
		t.Fatalf("expected 36m GBR PhD graduate route, got %d", got)
	}

	ausPhD := StudentWorkPolicyForISO("AUS", DegreePhD)
	if ausPhD.PartTimeFraction != 1.0 || !ausPhD.AllowBusiness {
		t.Fatalf("expected AUS PhD full-time work and business allowed, got %+v", ausPhD)
	}

	deuPol := StudentWorkPolicyForISO("DEU", DegreeBachelors)
	if deuPol.PartTimeFraction != 0.55 || PostStudyWorkMonthsFor("DEU", DegreeBachelors, "arts_media_journalism") != 18 {
		t.Fatalf("unexpected DEU student policy: %+v", deuPol)
	}
	if got := StudentWorkPolicyForISO("UGA", DegreeBachelors); got.PostStudyWorkMonths != 6 {
		t.Fatalf("expected 6m developing fallback PSW, got %+v", got)
	}
}

func TestIntlTuitionAndLanguageGateAndStudentOdds(t *testing.T) {
	t.Parallel()

	if m := IntlTuitionMultForISO("DEU", "USA"); m != 1.0 {
		t.Fatalf("expected 1.0x Germany tuition even for non-EU, got %v", m)
	}
	if m := IntlTuitionMultForISO("SWE", "DEU"); m != 1.0 {
		t.Fatalf("expected 1.0x intra-EU/EEA tuition SWE<-DEU, got %v", m)
	}
	if m := IntlTuitionMultForISO("NOR", "USA"); m != 2.2 {
		t.Fatalf("expected 2.2x NOR non-EEA tuition, got %v", m)
	}
	if m := IntlTuitionMultForISO("USA", "DEU"); m != 3.0 {
		t.Fatalf("expected 3.0x USA international tuition, got %v", m)
	}

	if ok, lang := MeetsStudyAbroadLanguageGate(map[string]float64{LangGerman: 62}, "DEU"); !ok || lang != LangGerman {
		t.Fatalf("expected German B2 >= 60 to pass DEU gate, got ok=%v lang=%q", ok, lang)
	}
	if ok, lang := MeetsStudyAbroadLanguageGate(map[string]float64{LangEnglish: 72}, "DEU"); !ok || lang != LangEnglish {
		t.Fatalf("expected English >= 70 to pass DEU English-taught track, got ok=%v lang=%q", ok, lang)
	}
	if ok, _ := MeetsStudyAbroadLanguageGate(map[string]float64{LangEnglish: 75, LangJapanese: 30}, "JPN"); ok {
		t.Fatalf("expected JPN (low English tier) with Japanese 30 to fail language gate")
	}

	good := ComputeStudentVisaOdds(StudentVisaOddsInput{TargetISO3: "DEU", PassportTier: 1, FundsRatio: 1.6, Edu: 78, LegalStatus: LegalStatusClean})
	poor := ComputeStudentVisaOdds(StudentVisaOddsInput{TargetISO3: "USA", PassportTier: 4, FundsRatio: 1.0, Edu: 40, LegalStatus: LegalStatusIndicted, SanctionRisk: 0.4})
	if good.FinalOdds <= poor.FinalOdds {
		t.Fatalf("expected strong student profile (%v) > risky profile (%v)", good.FinalOdds, poor.FinalOdds)
	}
}

func TestWHVEligibilityAndVisaJobRestrictions(t *testing.T) {
	t.Parallel()

	// Bilateral Australia <- Germany age 33 (AUS extends to 35).
	el := WHVEligibilityFor("DEU", "AUS", 33, "", 1, nil)
	if !el.Eligible || el.IsStudentSWT || el.DurationMonths != 12 {
		t.Fatalf("expected 12m AUS bilateral WHV for age 33 DEU citizen, got %+v", el)
	}
	// Already used once -> blocked.
	elUsed := WHVEligibilityFor("DEU", "AUS", 24, "", 1, []string{"AUS"})
	if elUsed.Eligible || elUsed.ReasonCode != "whv_already_used" {
		t.Fatalf("expected second AUS WHV blocked, got %+v", elUsed)
	}
	// Japan <- Germany age 33 -> age cap 30 exceeded.
	if eJ := WHVEligibilityFor("DEU", "JPN", 33, "", 1, nil); eJ.Eligible || eJ.ReasonCode != "whv_age_exceeded" {
		t.Fatalf("expected JPN WHV blocked at age 33, got %+v", eJ)
	}
	// Student J-1 SWT: non-WHV citizenship (IND) enrolled BA student age 21 applying in month 5 (May) -> USA 4m.
	swt := WHVEligibilityFor("IND", "USA", 21, DegreeBachelors, 5, nil)
	if !swt.Eligible || !swt.IsStudentSWT || swt.DurationMonths != 4 {
		t.Fatalf("expected 4m Student J-1 SWT in May, got %+v", swt)
	}
	// Outside summer window in Nov -> blocked.
	if swtNov := WHVEligibilityFor("IND", "USA", 21, DegreeBachelors, 11, nil); swtNov.Eligible {
		t.Fatalf("expected J-1 SWT blocked outside spring/summer window")
	}

	// VisaStudent restrictions: USA campus-only blocks finance Rung 1, allows consumer Rung 1 & science at 0.50x.
	pcStu := PersonComponent{
		EnrolledDegree: DegreeBachelors,
		ActiveVisas:    []VisaRecord{{CountryISO3: "USA", Kind: VisaStudent, WorkRight: WorkRightPartTime, ExpiresAtTick: 100}},
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcStu, "DEU", "USA", "finance", "finance", 1, 55, 10); ok || code != "student_visa_campus_only" {
		t.Fatalf("expected USA F-1 to block off-campus finance job, got ok=%v code=%q", ok, code)
	}
	if ok, sm, bm, _ := CheckVisaJobRestrictions(pcStu, "DEU", "USA", "tech", "science", 1, 55, 10); !ok || sm != 0.50 || bm != 0.50 {
		t.Fatalf("expected USA F-1 to allow science research assistant at 0.50x, got ok=%v sm=%v bm=%v", ok, sm, bm)
	}

	// VisaWorkingHoliday restrictions: seasonal sector Rung <= 2 allowed until 6m same employer.
	pcWHV := PersonComponent{
		ActiveVisas:              []VisaRecord{{CountryISO3: "AUS", Kind: VisaWorkingHoliday, WorkRight: WorkRightSeasonal, ExpiresAtTick: 100}},
		WHVCurrentEmployerID:     kernel.EntityID(77),
		WHVCurrentEmployerMonths: 6,
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcWHV, "DEU", "AUS", "finance", "finance", 1, 78, 10); ok || code != "whv_seasonal_role_limit" {
		t.Fatalf("expected WHV to block corporate finance sector, got ok=%v code=%q", ok, code)
	}
	if ok, _, _, code := CheckVisaJobRestrictions(pcWHV, "DEU", "AUS", "consumer", "consumer", 1, 77, 10); ok || code != "whv_employer_6m_cap" {
		t.Fatalf("expected WHV 6m single-employer cap on firm 77, got ok=%v code=%q", ok, code)
	}
	if ok, _, _, _ := CheckVisaJobRestrictions(pcWHV, "DEU", "AUS", "consumer", "consumer", 1, 79, 10); !ok {
		t.Fatalf("expected WHV employer change to firm 79 to be allowed")
	}
}

func TestSpouseVisaOddsPSWBridgeAndFamilyMult(t *testing.T) {
	t.Parallel()

	shamRisk := ComputeSpouseVisaOdds(85, 8, 1, false, LegalStatusClean, 0, 0)
	longMarriage := ComputeSpouseVisaOdds(85, 28, 14, false, LegalStatusClean, 0, 0)
	if longMarriage.FinalOdds <= shamRisk.FinalOdds {
		t.Fatalf("expected established marriage (%v) to score higher than <3m sham scrutiny (%v)", longMarriage.FinalOdds, shamRisk.FinalOdds)
	}

	whvOdds := ComputeWHVVisaOdds(1, LegalStatusClean, 0, 0)
	if whvOdds.FinalOdds < 0.70 {
		t.Fatalf("expected high WHV approval odds for clean Tier-1 passport, got %v", whvOdds.FinalOdds)
	}

	baseSkilled := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{TargetISO3: "GBR", PassportTier: 2, QualTier: 1, HostLangFluency: 75, SectorID: "tech"})
	pswSkilled := ComputeSkilledWorkVisaOdds(SkilledVisaOddsInput{TargetISO3: "GBR", PassportTier: 2, QualTier: 1, HostLangFluency: 75, SectorID: "tech", HasPostStudyWork: true})
	if pswSkilled.FinalOdds <= baseSkilled.FinalOdds {
		t.Fatalf("expected HasPostStudyWork bridge to boost Skilled Work odds (%v vs %v)", pswSkilled.FinalOdds, baseSkilled.FinalOdds)
	}

	if FamilyFinancialMultiplier(true) != 1.35 || FamilyFinancialMultiplier(false) != 1.0 {
		t.Fatalf("unexpected family multipliers")
	}
}

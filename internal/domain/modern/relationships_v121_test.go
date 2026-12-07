package modern

import (
	"testing"
)

func TestMaritalLawProfileForISO(t *testing.T) {
	t.Parallel()

	phl := MaritalLawProfileForISO("PHL")
	if phl.DivorceAccess != DivorceCivilBanned || phl.MaritalProp != MaritalPropCommunity {
		t.Fatalf("expected PHL civil_banned + community, got %+v", phl)
	}
	usa := MaritalLawProfileForISO("USA")
	if usa.MaritalProp != MaritalPropEquitable || usa.DivorceAccess != DivorceNoFault {
		t.Fatalf("expected USA equitable + no_fault, got %+v", usa)
	}
	sau := MaritalLawProfileForISO("SAU")
	if sau.MaritalProp != MaritalPropSeparation || sau.DivorceAccess != DivorceFaultOrWait {
		t.Fatalf("expected SAU separation + fault_or_wait, got %+v", sau)
	}
	deu := MaritalLawProfileForISO("DEU")
	if deu.MaritalProp != MaritalPropCommunity || deu.DivorceAccess != DivorceNoFault {
		t.Fatalf("expected DEU community + no_fault, got %+v", deu)
	}
	for _, tc := range []struct {
		iso  string
		prop string
		div  string
	}{
		{"ZAF", MaritalPropCommunity, DivorceNoFault},
		{"MYS", MaritalPropEquitable, DivorceFaultOrWait},
		{"IDN", MaritalPropCommunity, DivorceFaultOrWait},
		{"TUR", MaritalPropCommunity, DivorceNoFault},
	} {
		got := MaritalLawProfileForISO(tc.iso)
		if got.MaritalProp != tc.prop || got.DivorceAccess != tc.div {
			t.Fatalf("MaritalLawProfileForISO(%s) = %+v, want (%s,%s)", tc.iso, got, tc.prop, tc.div)
		}
	}
	for _, iso := range AllIdentityFamilyLawISO3s() {
		prof := MaritalLawProfileForISO(iso)
		if prof.MaritalProp == "" || prof.DivorceAccess == "" {
			t.Fatalf("empty marital law regime for %s: %+v", iso, prof)
		}
	}
}

func TestDisputeStateAndResolutionOdds(t *testing.T) {
	t.Parallel()

	var list []DisputeState
	list = UpsertDispute(list, DisputeState{ID: "d2", PartnerID: 20, Topic: DisputeTopicNeglect, Severity: 1, CreatedTick: 5})
	list = UpsertDispute(list, DisputeState{ID: "d1", PartnerID: 10, Topic: DisputeTopicFinances, Severity: 2, CreatedTick: 3})
	if !HasDisputeForPartner(list, 10) || HasDisputeForPartner(list, 99) {
		t.Fatal("unexpected HasDisputeForPartner result")
	}
	if len(list) != 2 || list[0].PartnerID != 10 {
		t.Fatalf("expected sorted disputes by PartnerID, got %+v", list)
	}
	list = UpsertDispute(list, DisputeState{ID: "d1", PartnerID: 10, Topic: DisputeTopicFinances, Severity: 3, CreatedTick: 3})
	if got, ok := GetDisputeForPartner(list, 10); !ok || got.Severity != 3 {
		t.Fatalf("expected severity upsert to 3, got %+v", got)
	}
	list = RemoveDispute(list, 10)
	if len(list) != 1 || list[0].PartnerID != 20 {
		t.Fatalf("expected dispute 10 removed cleanly, got %+v", list)
	}

	talkHigh := ComputeDisputeResolutionOdds(DisputeActTalkItOut, 80, 30, 0.08, []string{TraitEmpathetic}, false)
	talkLow := ComputeDisputeResolutionOdds(DisputeActTalkItOut, 20, 80, -0.05, []string{TraitCalculating}, true)
	if talkHigh.FinalOdds <= talkLow.FinalOdds {
		t.Fatalf("expected high trust empathetic talk odds (%v) > strained calculating odds (%v)", talkHigh.FinalOdds, talkLow.FinalOdds)
	}
	apolFresh := ComputeDisputeResolutionOdds(DisputeActApologize, 70, 40, 0.02, nil, false)
	apolRepeat := ComputeDisputeResolutionOdds(DisputeActApologize, 45, 40, 0.02, nil, true)
	if apolFresh.FinalOdds <= apolRepeat.FinalOdds {
		t.Fatalf("expected fresh apologize odds (%v) > repeated topic (%v)", apolFresh.FinalOdds, apolRepeat.FinalOdds)
	}
	ultHigh := ComputeDisputeResolutionOdds(DisputeActUltimatum, 85, 25, 0.05, nil, false)
	if ultHigh.FinalOdds <= 0 || ultHigh.FinalOdds >= 1 {
		t.Fatalf("unexpected ultimatum odds bounds: %v", ultHigh.FinalOdds)
	}
}

func TestPartnerFinancesInfidelityDivorceAndAlimony(t *testing.T) {
	t.Parallel()

	needConsent := ComputePartnerSupportedConsentOdds(75, []string{TraitEmpathetic}, true)
	idleConsent := ComputePartnerSupportedConsentOdds(55, []string{TraitFrugal}, false)
	if needConsent.FinalOdds <= idleConsent.FinalOdds {
		t.Fatalf("expected justified empathetic consent (%v) > idle frugal (%v)", needConsent.FinalOdds, idleConsent.FinalOdds)
	}

	relocMarried := ComputePartnerRelocateOdds(StageMarried, 80, 1.35, 1, []string{TraitLoyal})
	relocExec := ComputePartnerRelocateOdds(StageDating, 45, 0.80, 5, []string{TraitAmbitious})
	if relocMarried.FinalOdds <= relocExec.FinalOdds {
		t.Fatalf("expected loyal married relocate odds (%v) > junior-rung ambitious (%v)", relocMarried.FinalOdds, relocExec.FinalOdds)
	}

	// Infidelity strictly 0 when healthy!
	if h := ComputeMonthlyInfidelityHazard(30, 65, 80, 0, []string{TraitRiskTaker}, 12); h != 0 {
		t.Fatalf("expected zero infidelity hazard when healthy, got %v", h)
	}
	hRisk := ComputeMonthlyInfidelityHazard(78, 25, 30, 12, []string{TraitRiskTaker}, 12)
	hLoyal := ComputeMonthlyInfidelityHazard(78, 25, 30, 12, []string{TraitLoyal}, 12)
	if hRisk <= hLoyal || hLoyal <= 0 {
		t.Fatalf("expected risk_taker hazard (%v) > loyal damper hazard (%v) > 0", hRisk, hLoyal)
	}

	// Prenup caps split at 25%; voluntary idle reduces equitable split; SA separation is 15%.
	if s := ComputeDivorceAssetShareFrac(MaritalLawProfileForISO("DEU"), true, false); s != 0.25 {
		t.Fatalf("expected 0.25 prenup split, got %v", s)
	}
	if s := ComputeDivorceAssetShareFrac(MaritalLawProfileForISO("USA"), false, true); s != 0.35 {
		t.Fatalf("expected 0.35 idle equitable split, got %v", s)
	}
	if s := ComputeDivorceAssetShareFrac(MaritalLawProfileForISO("SAU"), false, false); s != 0.15 {
		t.Fatalf("expected 0.15 religious separation split, got %v", s)
	}

	// Legal fees scale safely and mitigate cleanly with LegalDefenseTier.
	feeAmic := ComputeDivorceLegalFee("amicable", 10_000_000, 400_000, 0)
	feeCont0 := ComputeDivorceLegalFee("contested", 100_000_000, 400_000, 0)
	feeCont3 := ComputeDivorceLegalFee("contested", 100_000_000, 400_000, 3)
	if feeAmic >= feeCont0 || feeCont3 >= feeCont0 {
		t.Fatalf("expected amicable (%d) < contested_t3 (%d) < contested_t0 (%d)", feeAmic, feeCont3, feeCont0)
	}

	// Alimony requires >=60m and (>2.5x gap or caregiving pause).
	if a, d := ComputeAlimonyMonthly(48, 1_000_000, 100_000, false); a != 0 || d != 0 {
		t.Fatalf("expected 0 alimony for <5y marriage, got amt=%d dur=%d", a, d)
	}
	if a, _ := ComputeAlimonyMonthly(72, 200_000, 100_000, false); a != 0 {
		t.Fatalf("expected 0 alimony for 2x gap without childcare pause, got %d", a)
	}
	a, d := ComputeAlimonyMonthly(120, 1_000_000, 200_000, false)
	if a != 144_000 || d != 40 {
		t.Fatalf("expected alimony=144000 dur=40, got amt=%d dur=%d", a, d)
	}
	if aLong, dLong := ComputeAlimonyMonthly(240, 1_000_000, 0, true); aLong <= 0 || dLong != 60 {
		t.Fatalf("expected alimony capped at 60m duration, got amt=%d dur=%d", aLong, dLong)
	}

	if NormalizeFinanceMode(FinanceModeJointPool) != FinanceModeJointPool || NormalizeFinanceMode("unknown") != FinanceModeSeparate {
		t.Fatal("unexpected NormalizeFinanceMode behavior")
	}
	if SeparationStressLoad(StageSeparated) != 0.80 || SeparationStressLoad(StageMarried) != 0.0 {
		t.Fatal("unexpected SeparationStressLoad behavior")
	}
	if def := ComputeDisputeResolutionOdds(DisputeActCompromise, 50, 50, 0, nil, false); def.FinalOdds != 1.0 {
		t.Fatalf("expected default deterministic odds=1.0, got %v", def.FinalOdds)
	}
	if feeAnnul := ComputeDivorceLegalFee("annulment", 0, 400_000, 2); feeAnnul != 560_000 {
		t.Fatalf("expected annulment t2 fee=560000, got %d", feeAnnul)
	}
	_ = ComputeDivorceLegalFee("contested", 50_000_000, 300, 1)
}

package sim_test

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV322QA01RetirementRebateArbitrageAndCPFCarveOut(t *testing.T) {
	t.Parallel()

	// Part A1: Unemployed age-65 USA actor ($0 taxable income) cannot print Treasury cash via contribute+withdraw.
	eng, err := sim.NewPlayableModernEngine(322011, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 65, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("engine USA unemployed 65: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	cashBefore := ws.Ledger.Balance(actor.ID, "usd")
	cRaw, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 2_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: cRaw}); err != nil {
		t.Fatalf("contribute unemployed 65: %v", err)
	}
	cashMid := ws.Ledger.Balance(actor.ID, "usd")
	if cashMid != cashBefore-2_000_000 {
		t.Fatalf("QA-01: expected 0 EET cash rebate with $0 taxable income, got cash delta %d", cashMid-cashBefore)
	}
	wRaw, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "USA", Amount: 2_000_000})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wRaw}); err != nil {
		t.Fatalf("withdraw unemployed 65: %v", err)
	}
	if cashAfter := ws.Ledger.Balance(actor.ID, "usd"); cashAfter > cashBefore {
		t.Fatalf("QA-01: Treasury arbitrage! cashAfter=%d > cashBefore=%d", cashAfter, cashBefore)
	}

	// Part A2: Employed age-65 USA actor gets blocked on same-tick EET withdrawal, and tick+1 withdrawal pays full marginal rate (net <= 0).
	engEmp, err := sim.NewPlayableModernEngine(322012, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 65, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000_000,
	})
	if err != nil {
		t.Fatalf("engine USA employed 65: %v", err)
	}
	wsE := engEmp.State
	actE := wsE.Entities.Get(wsE.ActiveActorID)
	pcE, _, _ := kernel.GetComponent[modern.PersonComponent](actE, engEmp.Components, modern.CompPerson)
	firm := wsE.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = wsE.Ledger.Mint(wsE.Clock.Tick, firm.ID, "usd", 50_000_000, "test:payroll")
	_ = kernel.SetComponent(actE, engEmp.Components, modern.CompCareer, modern.CareerComponent{
		CareerDefID: "engineer", SectorID: "tech", EmployerID: firm.ID,
		EmployerCountryID: pcE.ResidenceCountryID, EmployerCityID: pcE.ResidenceCityID,
		MonthlySalary: 1_000_000, Currency: "usd",
	})
	cashEmpBefore := wsE.Ledger.Balance(actE.ID, "usd")
	if _, err := engEmp.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: cRaw}); err != nil {
		t.Fatalf("contribute employed 65: %v", err)
	}
	prevSameTick := engEmp.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wRaw})
	if prevSameTick.Valid {
		t.Fatal("QA-01: expected same-tick EET withdrawal at unlock age to be blocked")
	}
	wsE.Clock.Tick++
	cashPreNextW := wsE.Ledger.Balance(actE.ID, "usd")
	if _, err := engEmp.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wRaw}); err != nil {
		t.Fatalf("withdraw next tick employed 65: %v", err)
	}
	// Net cash across contrib + immediate next-tick withdrawal must not exceed starting cash.
	cashPostNextW := wsE.Ledger.Balance(actE.ID, "usd")
	if cashPostNextW > cashEmpBefore {
		t.Fatalf("QA-01: next-tick EET arbitrage! before=%d mid=%d after=%d", cashEmpBefore, cashPreNextW, cashPostNextW)
	}

	// Part B: SGP CPF (WrapperMandatoryProvident) housing/medical carve-out requires verified qualifying obligation.
	sgpEng, err := sim.NewPlayableModernEngine(322013, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "SGP", CityDefID: "modern:city:singapore",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("engine SGP 25: %v", err)
	}
	sgpWS := sgpEng.State
	sgpAct := sgpWS.Entities.Get(sgpWS.ActiveActorID)
	sgpAct.BaseStats["core:stat:health"] = 95.0
	_ = kernel.SetComponent(sgpAct, sgpEng.Components, modern.CompHealth, modern.HealthComponent{})
	cSGP, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 500_000})
	if _, err := sgpEng.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: cSGP}); err != nil {
		t.Fatalf("SGP contribute: %v", err)
	}
	wHouse, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "SGP", Amount: 200_000, Reason: "housing"})
	if prev := sgpEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wHouse}); prev.Valid {
		t.Fatal("QA-01: expected SGP CPF housing carve-out blocked without property/mortgage/self-build")
	}
	wMed, _ := sim.MarshalPayload(sim.WithdrawRetirementPayload{CountryISO3: "SGP", Amount: 200_000, Reason: "medical"})
	if prev := sgpEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wMed}); prev.Valid {
		t.Fatal("QA-01: expected SGP CPF medical carve-out blocked for healthy actor without medical need")
	}
	// Grant verified residential property -> housing carve-out now passes at 0% penalty.
	prop := sgpWS.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, sgpEng.Components, modern.CompProperty, modern.PropertyComponent{
		Currency: "sgd", CurrentValue: 50_000_000, IsPrimary: true, PropertyClass: modern.PropClassResidential,
	})
	sgpWS.Graph.Add(kernel.Relation{From: sgpAct.ID, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: sgpWS.Clock.Tick})
	cashSGPPre := sgpWS.Ledger.Balance(sgpAct.ID, "sgd")
	if _, err := sgpEng.Apply(kernel.CommandEnvelope{Type: sim.CmdWithdrawRetirement, Payload: wHouse}); err != nil {
		t.Fatalf("SGP verified housing carve-out failed: %v", err)
	}
	if got := sgpWS.Ledger.Balance(sgpAct.ID, "sgd") - cashSGPPre; got != 200_000 {
		t.Fatalf("expected 0%% penalty CPF housing payout 200_000, got %d", got)
	}
}

func TestV322QA02AndQA04ClinicWorkupAndPalliativeGuards(t *testing.T) {
	t.Parallel()

	// QA-02: Age-0 infant blocked from independent clinic workup.
	infEng, err := sim.NewPlayableModernEngine(322021, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 0, CountryISO3: "USA", StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("infant engine: %v", err)
	}
	rawSym, _ := sim.MarshalPayload(sim.VisitClinicWorkupPayload{Mode: "symptom_workup"})
	if prev := infEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawSym}); prev.Valid {
		t.Fatal("QA-02: expected age-0 infant blocked from visit_clinic_workup")
	}

	// QA-02: Healthy adult with HP=5 and zero unworked symptoms gains 0 HP and cannot spam in 0 ticks.
	eng, err := sim.NewPlayableModernEngine(322022, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("adult engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actor.BaseStats["core:stat:health"] = 5.0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, modern.HealthComponent{})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawSym}); err != nil {
		t.Fatalf("first symptom_workup: %v", err)
	}
	if hp := actor.BaseStats["core:stat:health"]; hp != 5.0 {
		t.Fatalf("QA-02: expected 0 HP gain without unworked symptom/chronic, got HP=%.1f", hp)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawSym}); prev.Valid {
		t.Fatal("QA-02: expected repeat same-tick symptom_workup blocked by cooldown")
	}

	// Dental spam blocked & 0 HP gain without dental neglect.
	rawDental, _ := sim.MarshalPayload(sim.VisitClinicWorkupPayload{Mode: "dental_checkup"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawDental}); err != nil {
		t.Fatalf("first dental_checkup: %v", err)
	}
	if hp := actor.BaseStats["core:stat:health"]; hp != 5.0 {
		t.Fatalf("QA-02: expected 0 HP gain on dental_checkup without neglect, got HP=%.1f", hp)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawDental}); prev.Valid {
		t.Fatal("QA-02: expected repeat same-tick dental_checkup blocked by cooldown")
	}

	// Incarcerated blocked from clinic workup.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawLasik, _ := sim.MarshalPayload(sim.VisitClinicWorkupPayload{Mode: "lasik"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdVisitClinicWorkup, Payload: rawLasik}); prev.Valid {
		t.Fatal("QA-02: expected incarcerated actor blocked from visit_clinic_workup")
	}

	// QA-04: elect_palliative_care repeat guard & single-transition stress relief.
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Oncology = &modern.OncologyState{Active: true, Site: modern.ScreenColonoscopy, Stage: modern.OncologyStage4}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)
	actor.BaseStats["core:stat:stress"] = 80.0

	rawPal, _ := sim.MarshalPayload(sim.ElectPalliativeCarePayload{ElectHospice: true, AdvanceDirectiveDNR: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdElectPalliativeCare, Payload: rawPal}); err != nil {
		t.Fatalf("first elect_palliative_care: %v", err)
	}
	if st := actor.BaseStats["core:stat:stress"]; math.Abs(st-68.0) > 1e-6 {
		t.Fatalf("expected stress 80->68 after first hospice election, got %.2f", st)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdElectPalliativeCare, Payload: rawPal}); prev.Valid {
		t.Fatal("QA-04: expected identical repeat elect_palliative_care to be blocked")
	}
	// Changing only DNR while already in hospice must NOT grant another -12 stress wipe.
	rawPalNoDNR, _ := sim.MarshalPayload(sim.ElectPalliativeCarePayload{ElectHospice: true, AdvanceDirectiveDNR: false})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdElectPalliativeCare, Payload: rawPalNoDNR}); err != nil {
		t.Fatalf("toggle DNR while already in hospice: %v", err)
	}
	if st := actor.BaseStats["core:stat:stress"]; math.Abs(st-68.0) > 1e-6 {
		t.Fatalf("QA-04: expected stress unchanged (68.0) on DNR toggle while already in hospice, got %.2f", st)
	}
}

func TestV322QA05CustodyBypassesAndDefectionCooldown(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(322051, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// Setup partner, market, property, business for testing outside-world gates.
	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 29, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Strength: 70, CreatedAt: ws.Clock.Tick})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{Currency: "usd", CurrentValue: 10_000_000, Condition: 70})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	var mktID kernel.EntityID
	for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
		mktID = mid
		break
	}

	// Test both sentenced incarceration and pretrial detention.
	for _, tc := range []struct {
		name     string
		status   string
		detained bool
	}{
		{"incarcerated", modern.LegalStatusIncarcerated, false},
		{"pretrial_detained", modern.LegalStatusArrested, true},
	} {
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.LegalStatus = tc.status
		if tc.detained {
			pc.PendingCase = &modern.LegalCase{CaseID: "c_qa05", OffenseID: modern.OffenseBurglary, DetainedPretrial: true, TrialTick: ws.Clock.Tick + 6}
		} else {
			pc.PendingCase = nil
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		blockedCmds := []struct {
			cmd     string
			payload any
		}{
			{sim.CmdAttemptIrregularCrossing, sim.AttemptIrregularCrossingPayload{TargetISO3: "DEU"}},
			{sim.CmdDonateBlood, sim.DonateBloodPayload{}},
			{sim.CmdRomanceAction, sim.RomanceActionPayload{TargetID: partner.ID, Kind: "date"}},
			{sim.CmdStartPassionProject, sim.StartPassionProjectPayload{Kind: modern.PassionWoodenSailboat}},
			{sim.CmdStartSelfBuild, sim.StartSelfBuildPayload{}},
			{sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 1}},
			{sim.CmdBuyBond, sim.BuyBondPayload{Principal: 100_000}},
			{sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: prop.ID}},
			{sim.CmdRepairProperty, sim.RepairPropertyPayload{PropertyID: prop.ID}},
			{sim.CmdRenovateProperty, sim.RenovatePropertyPayload{PropertyID: prop.ID, TargetLevel: 1}},
		}
		for _, bc := range blockedCmds {
			raw, _ := sim.MarshalPayload(bc.payload)
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: bc.cmd, Payload: raw}); prev.Valid {
				t.Errorf("QA-05 (%s): expected %s to be blocked in custody", tc.name, bc.cmd)
			}
		}
	}

	// PRK defection: blocked in custody, and non-custody repeat within same tick blocked by cooldown.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	pc.PendingCase = nil
	pc.PRKDefectionStage = 1
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawDef, _ := sim.MarshalPayload(sim.AttemptDefectionPayload{})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); prev.Valid {
		t.Fatal("QA-05: expected incarcerated actor blocked from attempt_defection")
	}
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); err != nil {
		t.Fatalf("first non-custody attempt_defection: %v", err)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAttemptDefection, Payload: rawDef}); prev.Valid {
		t.Fatal("QA-05: expected same-tick repeat attempt_defection blocked by cooldown")
	}
}

func TestV322QA06AndQA09MinorCapacityGatesAndPostMortemZombies(t *testing.T) {
	t.Parallel()

	// QA-06: Age-0 infant & Age-8 child blocked from adult financial/covert/legal/career/property/business commands.
	for _, age := range []int{0, 8} {
		eng, err := sim.NewPlayableModernEngine(uint64(322060+age), kernel.CadenceMonthly, sim.LaunchOptions{
			Mode: modern.LaunchModeCustomBirth, StartingAge: age, CountryISO3: "USA", CityDefID: "modern:city:nyc",
			StartingCashUSD: 20_000_000,
		})
		if err != nil {
			t.Fatalf("engine age %d: %v", age, err)
		}
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		// Give inherited property, business, and living parent for remittance/co-own tests.
		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
		_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{Currency: "usd", CurrentValue: 10_000_000, Condition: 80})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{Currency: "usd", SectorID: "tech", Headcount: 2})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

		relParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		pcA, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		_ = kernel.SetComponent(relParent, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 38, ResidenceCountryID: pcA.ResidenceCountryID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: relParent.ID, Kind: kernel.RelParent, Strength: 80, CreatedAt: ws.Clock.Tick})

		var mktID kernel.EntityID
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			mktID = mid
			break
		}

		minorBlocked := []struct {
			cmd     string
			payload any
		}{
			{sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 1}},
			{sim.CmdBuyBond, sim.BuyBondPayload{Principal: 100_000}},
			{sim.CmdCounterIntel, sim.CounterIntelPayload{Mode: "sweep_leaks"}},
			{sim.CmdSetRemittance, sim.SetRemittancePayload{RecipientID: relParent.ID, MonthlyAmount: 50_000}},
			{sim.CmdSendRemittanceOneOff, sim.SendRemittanceOneOffPayload{RecipientID: relParent.ID, Amount: 50_000}},
			{sim.CmdToggleGamblingSelfExclusion, sim.ToggleGamblingSelfExclusionPayload{Months: 12}},
			{sim.CmdWriteHeirLetter, sim.WriteHeirLetterPayload{HeirLetter: "Dear heirs"}},
			{sim.CmdCoOwnProperty, sim.CoOwnPropertyPayload{PropertyID: prop.ID, CoOwnerID: relParent.ID, ShareBps: 2500}},
			{sim.CmdLegalDefense, sim.LegalDefensePayload{Tier: 1}},
			{sim.CmdSetFocus, sim.SetFocusPayload{Focus: kernel.FocusGrindCareer}},
			{sim.CmdSetBusinessLevers, sim.SetBusinessLeversPayload{BusinessID: biz.ID, Headcount: 4}},
			{sim.CmdSellProperty, sim.SellPropertyPayload{PropertyID: prop.ID}},
		}
		for _, tc := range minorBlocked {
			raw, _ := sim.MarshalPayload(tc.payload)
			if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: raw}); prev.Valid {
				t.Errorf("QA-06 (age=%d): expected %s to be blocked for minor", age, tc.cmd)
			}
		}
	}

	// QA-09: Deceased adult blocked from write_heir_letter and set_focus.
	deadEng, err := sim.NewPlayableModernEngine(322091, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 72, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("dead engine: %v", err)
	}
	deadActor := deadEng.State.Entities.Get(deadEng.State.ActiveActorID)
	deadActor.Alive = false

	rawHeir, _ := sim.MarshalPayload(sim.WriteHeirLetterPayload{HeirLetter: "From beyond the grave"})
	if prev := deadEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdWriteHeirLetter, Payload: rawHeir}); prev.Valid {
		t.Fatal("QA-09: expected deceased actor blocked from write_heir_letter")
	}
	rawFocus, _ := sim.MarshalPayload(sim.SetFocusPayload{Focus: kernel.FocusRecover})
	if prev := deadEng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetFocus, Payload: rawFocus}); prev.Valid {
		t.Fatal("QA-09: expected deceased actor blocked from set_focus")
	}
}

func TestV322QA07QA14QA16QA17VitalsLocaleAndFormulas(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(322071, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 0, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("infant engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// QA-07: modern.stage.primary & relief habituation channels render cleanly in EN & RU with zero [missing:].
	for _, lang := range []string{"en", "ru"} {
		for _, k := range []string{"modern.stage.primary", "modern.stage.secondary"} {
			txt := eng.RenderTextRef(lang, kernel.NewTextRef(k, nil))
			if txt == "" || strings.Contains(txt, "[missing:") {
				t.Fatalf("QA-07: key %s leaked missing in %s: %q", k, lang, txt)
			}
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ReliefUsage = []modern.ReliefChannelUsage{
		{Channel: "nature_retreat", Load: 1.5},
		{Channel: "community_bond", Load: 1.2},
		{Channel: "festival", Load: 1.0},
		{Channel: "deepen_bond", Load: 1.0},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, lang := range []string{"en", "ru"} {
		vs := eng.QueryVitalStatus(lang)
		if len(vs.ReliefHabituation) < 4 {
			t.Fatalf("QA-07: expected 4 relief habituation rows, got %d", len(vs.ReliefHabituation))
		}
		for _, row := range vs.ReliefHabituation {
			if row.Label == "" || strings.Contains(row.Label, "[missing:") {
				t.Fatalf("QA-07: relief channel %q leaked missing in %s: %q", row.Channel, lang, row.Label)
			}
		}
	}

	// QA-16: Newborn never has RecoveryFloor > StressEquilibrium (Target < Minimum contradiction).
	vsInf := eng.QueryVitalStatus("en")
	if vsInf.RecoveryFloor > vsInf.StressEquilibrium+1e-6 {
		t.Fatalf("QA-16: newborn RecoveryFloor=%.2f > StressEquilibrium=%.2f", vsInf.RecoveryFloor, vsInf.StressEquilibrium)
	}

	// QA-14: WireVitalStatus Stress bar contributors use stress/mo (not stress_eq) and sum to StressNetMonthly.
	actor.BaseStats["core:stat:stress"] = vsInf.StressEquilibrium
	wvsEq := eng.WireVitalStatus("en")
	stressBar := wvsEq.Bars[1]
	if stressBar.ID != "stress" {
		t.Fatalf("expected Bars[1] == stress, got %s", stressBar.ID)
	}
	contribSum := 0.0
	for _, c := range stressBar.Contributors {
		if c.Unit == "stress_eq" {
			t.Fatalf("QA-14: Stress bar contributor %q leaked equilibrium unit stress_eq", c.Label.Key)
		}
		contribSum += c.Delta
	}
	if math.Abs(contribSum-stressBar.NetMonthly) > 1e-6 {
		t.Fatalf("QA-14: sum(stressBar.Contributors)=%.4f != stressBar.NetMonthly=%.4f", contribSum, stressBar.NetMonthly)
	}

	// QA-17: Shared stress wear (25 HP floor) & emergency housing wear (shelter stage mult + 12 HP floor) parity.
	if wearAt25 := modern.ComputeStressHealthWear(25.0, 98.0, true, 1.0); wearAt25 != 0 {
		t.Fatalf("QA-17: expected 0 stress wear at 25 HP floor, got %.3f", wearAt25)
	}
	if wearRough := modern.ComputeEmergencyHousingHealthWear(60.0, modern.ShelterRoughSleeping, modern.WelfareMinimalInformal); wearRough >= modern.ComputeEmergencyHousingHealthWear(60.0, modern.ShelterPublic, modern.WelfareMinimalInformal) {
		t.Fatalf("QA-17: expected rough sleeping health wear to exceed public shelter wear")
	}
	engAdult, err := sim.NewPlayableModernEngine(322171, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("adult engine: %v", err)
	}
	aWS := engAdult.State
	aEnt := aWS.Entities.Get(aWS.ActiveActorID)
	aPC, _, _ := kernel.GetComponent[modern.PersonComponent](aEnt, engAdult.Components, modern.CompPerson)
	aPC.HousingMode = modern.HousingEmergency
	aPC.ShelterStage = modern.ShelterRoughSleeping
	_ = kernel.SetComponent(aEnt, engAdult.Components, modern.CompPerson, aPC)
	aEnt.BaseStats["core:stat:health"] = 24.0
	aEnt.BaseStats["core:stat:stress"] = 97.0
	vs17 := engAdult.QueryVitalStatus("en")
	for _, d := range vs17.HealthDrivers {
		if d.DriverKey == "hp_stress_burnout" {
			t.Fatalf("QA-17: expected 0 stress burnout wear at HP=24 (25 HP floor), got driver %+v", d)
		}
	}
}

func TestV322QA18QA20QA56UXP07BalanceSheetLocalCurrencyAndUnits(t *testing.T) {
	t.Parallel()

	// Tokyo (JPY) actor in local display currency mode.
	eng, err := sim.NewPlayableModernEngine(322181, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "JPN", CityDefID: "modern:city:tokyo",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("tokyo engine: %v", err)
	}
	eng.SetDisplayCurrency(sim.DisplayCurrencyLocal)
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Add all 4 previously omitted balance sheet asset classes: Savings, Offshore, Family Office GP Equity, Co-owned Property.
	pc.OffshoreBalanceUSD = 2_500_000
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, Alive: true})
	_ = kernel.SetComponent(savEnt, eng.Components, modern.CompSavings, modern.SavingsAccountComponent{
		Currency: "jpy", Balance: 30_000_000,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: savEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	foEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFamilyOffice, Alive: true})
	_ = kernel.SetComponent(foEnt, eng.Components, modern.CompFamilyOffice, modern.FamilyOfficeComponent{
		OwnerID: actor.ID, Currency: "usd", Tier: "sfo", GPCapital: 2_000_000,
	})
	_ = ws.Ledger.Mint(ws.Clock.Tick, foEnt.ID, "usd", 4_000_000, "test:fo_nav")
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: foEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	coProp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(coProp, eng.Components, modern.CompProperty, modern.PropertyComponent{
		Currency: "jpy", CurrentValue: 100_000_000, CoOwnerID: actor.ID, CoOwnerShareBps: 3000,
	})

	// QA-18: Verify Total Assets - Total Debt == Net Worth AND Sidebar Cash == Asset Donut Cash.
	pf := eng.WirePortfolio("en")
	bs, err := eng.WireQueryGenericView("en", "query.balance_sheet", nil)
	if err != nil {
		t.Fatalf("query.balance_sheet: %v", err)
	}
	totAssetsDTO := bs.Meta["total_assets"].(wire.MoneyDTO)
	totDebtDTO := bs.Meta["total_debt"].(wire.MoneyDTO)
	nwDTO := bs.Meta["net_worth"].(wire.MoneyDTO)
	var totAssets, totDebt, nw, pfCash, donutCash int64
	_, _ = json.Number(totAssetsDTO.MinorUnits).Int64()
	totAssets, _ = json.Number(totAssetsDTO.MinorUnits).Int64()
	totDebt, _ = json.Number(totDebtDTO.MinorUnits).Int64()
	nw, _ = json.Number(nwDTO.MinorUnits).Int64()
	pfCash, _ = json.Number(pf.TotalCashReserve.MinorUnits).Int64()

	var bucketSum int64
	var altAmt, reAmt, bondSavAmt int64
	for _, it := range bs.Items {
		amtDTO := it["amount"].(wire.MoneyDTO)
		v, _ := json.Number(amtDTO.MinorUnits).Int64()
		bucketSum += v
		switch it["id"].(string) {
		case "cash":
			donutCash = v
		case "alternatives":
			altAmt = v
		case "real_estate":
			reAmt = v
		case "bonds_cds":
			bondSavAmt = v
		}
	}
	if totAssets-totDebt != nw {
		t.Fatalf("QA-18: TotalAssets(%d) - TotalDebt(%d) != NetWorth(%d)", totAssets, totDebt, nw)
	}
	if bucketSum != totAssets {
		t.Fatalf("QA-18: sum(buckets)=%d != TotalAssets=%d", bucketSum, totAssets)
	}
	if donutCash != pfCash {
		t.Fatalf("QA-18: Asset Donut Cash(%d) != Sidebar Cash(%d)", donutCash, pfCash)
	}
	if altAmt < 4_500_000 || reAmt <= 0 || bondSavAmt <= 0 {
		t.Fatalf("QA-18: expected Offshore+FO GP (%d), Co-owned RE (%d), and CompSavings (%d) in balance sheet", altAmt, reAmt, bondSavAmt)
	}

	// QA-20: ExtractActiveTimelinePreview & Life Book format in JPY (¥), not USD ($), under display_currency=local.
	prev := eng.ExtractActiveTimelinePreview("en", sim.TimelineMeta{ID: "main"})
	if !strings.Contains(prev.NetWorthDisplay, "¥") || strings.Contains(prev.NetWorthDisplay, "$") {
		t.Fatalf("QA-20: expected timeline preview in JPY (¥), got %q", prev.NetWorthDisplay)
	}
	if formatted := eng.FormatDisplayMoneyPreferLocal(1_000_000, "usd"); !strings.Contains(formatted, "¥") || strings.Contains(formatted, "$") {
		t.Fatalf("QA-20: expected FormatDisplayMoneyPreferLocal in JPY (¥), got %q", formatted)
	}

	// QA-56: Weather label respects metric (°C) vs imperial (°F).
	eng.SetMeasurementUnits("metric")
	wMetric := eng.QuerySeasonalWeather("en")
	if !strings.Contains(wMetric.Label, "°C") {
		t.Fatalf("QA-56: expected °C in metric mode, got %q", wMetric.Label)
	}
	eng.SetMeasurementUnits("imperial")
	wImp := eng.QuerySeasonalWeather("en")
	if !strings.Contains(wImp.Label, "°F") || strings.Contains(wImp.Label, "°C") {
		t.Fatalf("QA-56: expected °F in imperial mode, got %q", wImp.Label)
	}

	// UX-P0-7: query.creative_studio & query.inventor_lab populate local JPY Display under display_currency=local.
	csView, err := eng.WireQueryGenericView("en", "query.creative_studio", nil)
	if err != nil {
		t.Fatalf("query.creative_studio: %v", err)
	}
	royDTO := csView.Meta["total_royalties"].(wire.MoneyDTO)
	if royDTO.Display == nil || royDTO.Display.Resource != "jpy" {
		t.Fatalf("UX-P0-7: expected creative_studio total_royalties Display in jpy, got %+v", royDTO)
	}
	ilView, err := eng.WireQueryGenericView("en", "query.inventor_lab", nil)
	if err != nil {
		t.Fatalf("query.inventor_lab: %v", err)
	}
	revDTO := ilView.Meta["total_revenue"].(wire.MoneyDTO)
	if revDTO.Display == nil || revDTO.Display.Resource != "jpy" {
		t.Fatalf("UX-P0-7: expected inventor_lab total_revenue Display in jpy, got %+v", revDTO)
	}
}

func TestV322QA21QA22QA23QA24QA25QA26AndUXP08AndStderrSpam(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(322211, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 32, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 5_000_000, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// QA-26: Bootstrapped country has scheduled future NextElectionTick (>= 24), in_election_window=false, voting blocked.
	cv := eng.QueryCivicOffice("en")
	if cv.NextCycleMonths < 24 {
		t.Fatalf("QA-26: expected NextCycleMonths >= 24 at tick 0, got %d (%q)", cv.NextCycleMonths, cv.NextCycleText)
	}
	civicView, err := eng.WireQueryGenericView("en", "query.civic", nil)
	if err != nil {
		t.Fatalf("query.civic: %v", err)
	}
	if inWin, _ := civicView.Meta["in_election_window"].(bool); inWin {
		t.Fatal("QA-26: expected in_election_window=false at tick 0")
	}
	rawVote, _ := sim.MarshalPayload(sim.CastElectionVotePayload{PartyID: cv.Parties[0].ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCastElectionVote, Payload: rawVote}); prev.Valid {
		t.Fatal("QA-26: expected cast_election_vote blocked outside election window at tick 0")
	}
	// Even if a legacy snapshot has NextElectionTick == 0, voting must remain blocked and NextCycleMonths > 0.
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc0.ResidenceCountryID)
	ccZero, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	ccZero.NextElectionTick = 0
	_ = kernel.SetComponent(cEnt, eng.Components, modern.CompCountry, ccZero)
	if cvZ := eng.QueryCivicOffice("en"); cvZ.NextCycleMonths < 24 {
		t.Fatalf("QA-26: expected NextElectionTick=0 fallback NextCycleMonths >= 24, got %d", cvZ.NextCycleMonths)
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCastElectionVote, Payload: rawVote}); prev.Valid {
		t.Fatal("QA-26: expected cast_election_vote blocked when NextElectionTick == 0")
	}

	// QA-21: Pretrial detained actor (even if LegalStatus is indicted) blocked from political career & lobby.
	pcDet, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcDet.LegalStatus = modern.LegalStatusIndicted
	pcDet.PendingCase = &modern.LegalCase{CaseID: "c_qa21", OffenseID: modern.OffenseBurglary, DetainedPretrial: true, TrialTick: ws.Clock.Tick + 6}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcDet)
	rawCand, _ := sim.MarshalPayload(sim.DeclareCandidacyPayload{TargetRung: 1})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDeclareCandidacy, Payload: rawCand}); prev.Valid {
		t.Fatal("QA-21: expected pretrial-detained actor blocked from declare_candidacy")
	}
	rawLobby, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: rawLobby}); prev.Valid {
		t.Fatal("QA-21: expected pretrial-detained actor blocked from lobby_policy")
	}
	// Restore clean status.
	pcDet.LegalStatus = modern.LegalStatusClean
	pcDet.PendingCase = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcDet)

	// QA-22: PickCareerForOpportunity never returns the actor's exact currently held CareerDefID.
	if len(eng.Bundle.Careers) > 0 {
		careers := make([]modern.CareerDef, 0, len(eng.Bundle.Careers))
		for _, c := range eng.Bundle.Careers {
			careers = append(careers, c)
		}
		faculties := make([]modern.FacultyDef, 0, len(eng.Bundle.Faculties))
		for _, f := range eng.Bundle.Faculties {
			faculties = append(faculties, f)
		}
		held := careers[0]
		activeCar := modern.CareerComponent{
			EmployerID: 999, CareerDefID: held.ID, SectorID: held.SectorID, Rung: held.Rung, MonthlySalary: 500_000,
		}
		for roll := 0; roll < 16; roll++ {
			got := modern.PickCareerForOpportunity(careers, faculties, 80, nil, nil, nil, nil, "USA", false, nil, activeCar, 0, modern.OppTierLikely, roll, "", "")
			if got == held.ID {
				t.Fatalf("QA-22: PickCareerForOpportunity returned exact currently held role %q", held.ID)
			}
		}
	}

	// QA-23: Verify storylets_v290.yaml & storylets_v2120.yaml use cents (not 100x-too-small dollars) and domain preconditions exist.
	byID := make(map[string]modern.StoryletDef, len(eng.Bundle.Storylets))
	for _, st := range eng.Bundle.Storylets {
		byID[st.ID] = st
	}
	if st, ok := byID["v212_neighborhood_food_festival"]; !ok || st.Choices[0].CostUSD < 50_000 {
		t.Fatalf("QA-23: expected v212_neighborhood_food_festival cost in cents (>=50000), got %+v", st.Choices)
	}
	if st, ok := byID["v29_music_album_royalty_deal"]; !ok || st.Choices[1].CashDeltaUSD < 1_000_000 || len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected v29_music_album_royalty_deal cash in cents & required_tags, got %+v", st)
	}
	if st := byID["v2180_moneylender_debt_trap"]; st.MaxNetWorthUSD <= 0 {
		t.Fatalf("QA-23: expected v2180_moneylender_debt_trap to define max_net_worth_usd")
	}
	if st := byID["v217_sibling_rivalry_alliance"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected v217_sibling_rivalry_alliance to require living sibling tag")
	}
	if st := byID["v217_childhood_learn_bike_swim"]; !st.RequireLivingParents {
		t.Fatalf("QA-23: expected v217_childhood_learn_bike_swim to require living parents")
	}
	if st := byID["v2200_party_convention_speech"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected v2200_party_convention_speech to require political affiliation")
	}
	if st := byID["v2200_constitutional_court_ruling"]; !st.RequireCivicOffice {
		t.Fatalf("QA-23: expected v2200_constitutional_court_ruling to require civic office")
	}
	if st := byID["elder_downsize_family_home"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected elder_downsize_family_home to require owns_primary_home")
	}
	if st := byID["elder_grandchild_mentorship"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected elder_grandchild_mentorship to require living grandchild")
	}
	if st := byID["parent_sibling_rivalry"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected parent_sibling_rivalry to require multiple children")
	}
	if st := byID["v2190_neuro_late_diagnosis"]; len(st.RequiredTags) == 0 {
		t.Fatalf("QA-23: expected v2190_neuro_late_diagnosis to require undiagnosed neurodivergence")
	}

	// QA-24: Assist on Project excludes 90yo retired grandmother, toddler, and retail aunt; allows working colleague.
	grandma := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(grandma, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 90, Retired: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: grandma.ID, Kind: kernel.RelGrandparent, Strength: 85, CreatedAt: ws.Clock.Tick})

	toddler := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(toddler, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 3})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: toddler.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: ws.Clock.Tick})

	colleague := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(colleague, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 34})
	_ = kernel.SetComponent(colleague, eng.Components, modern.CompCareer, modern.CareerComponent{EmployerID: 100, CareerDefID: "engineer"})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: colleague.ID, Kind: kernel.RelColleague, Strength: 60, CreatedAt: ws.Clock.Tick})

	for _, badID := range []kernel.EntityID{grandma.ID, toddler.ID} {
		rawG, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: badID, Kind: modern.GiveHelpProject})
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawG}); prev.Valid {
			t.Fatalf("QA-24: expected GiveHelpProject blocked on ineligible contact %d", badID)
		}
	}
	rawGood, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: colleague.ID, Kind: modern.GiveHelpProject})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawGood}); !prev.Valid {
		t.Fatalf("QA-24: expected GiveHelpProject valid on working colleague, got %+v", prev)
	}

	// QA-25: CanCarryIVF blocks SurgicalMenopause (even with donor egg) and MenopauseOccurred.
	surgPC := modern.PersonComponent{AgeYears: 34, BiologicalSex: modern.BioSexFemale, SurgicalMenopause: true, MenopauseOccurred: true}
	if ok, reason := modern.CanCarryIVF(surgPC, true, 10, true); ok || reason != "surgical_menopause" {
		t.Fatalf("QA-25: expected SurgicalMenopause blocked even with donor egg, got ok=%v reason=%q", ok, reason)
	}
	menoPC := modern.PersonComponent{AgeYears: 43, BiologicalSex: modern.BioSexFemale, MenopauseOccurred: true}
	if ok, reason := modern.CanCarryIVF(menoPC, true, 10, false); ok || reason != "menopause" {
		t.Fatalf("QA-25: expected MenopauseOccurred blocked in CanCarryIVF, got ok=%v reason=%q", ok, reason)
	}

	// UX-P0-8: Cisgender heteroromantic character in RUS has DiscreetRecommended == false; non-hetero has true.
	rusEng, err := sim.NewPlayableModernEngine(322081, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "RUS",
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("RUS cis-het engine: %v", err)
	}
	idCisHet := rusEng.QueryIdentityOverview("en")
	if idCisHet.HostLaw.DiscreetRecommended {
		t.Fatalf("UX-P0-8: expected DiscreetRecommended=false for cisgender heteroromantic actor in RUS, got chip=%q", idCisHet.HostLaw.SummaryChip)
	}
	rusAct := rusEng.State.Entities.Get(rusEng.State.ActiveActorID)
	rusPC, _, _ := kernel.GetComponent[modern.PersonComponent](rusAct, rusEng.Components, modern.CompPerson)
	rusPC.RomanticOrientation = modern.OrientHomo
	_ = kernel.SetComponent(rusAct, rusEng.Components, modern.CompPerson, rusPC)
	idHomo := rusEng.QueryIdentityOverview("en")
	if !idHomo.HostLaw.DiscreetRecommended {
		t.Fatalf("UX-P0-8: expected DiscreetRecommended=true for non-hetero actor in RUS")
	}
}

func TestV322QueryWorldZeroStderrSpamWithoutActiveActor(t *testing.T) {
	// Not parallel because we temporarily redirect os.Stderr to assert zero error_contract spam.
	eng, err := sim.NewPlayableModernEngine(322991, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA",
	})
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	eng.State.ActiveActorID = 0

	origStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	_ = eng.QueryWorld("en")
	_ = eng.QueryWorld("ru")
	_ = w.Close()
	os.Stderr = origStderr

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	_ = r.Close()
	if strings.Contains(buf.String(), "[birthseed:error_contract:") {
		t.Fatalf("expected 0 bytes of [birthseed:error_contract: spam on QueryWorld without active actor, got: %q", buf.String())
	}
}

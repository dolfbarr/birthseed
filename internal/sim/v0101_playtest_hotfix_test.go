package sim_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func findCountryEntityByISO(eng *sim.Engine, iso string) (kernel.EntityID, modern.CountryComponent) {
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		ent := eng.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok && cc.ISO3 == iso {
			return cid, cc
		}
	}
	return 0, modern.CountryComponent{}
}

func TestV0101PlaytestCurrencyDisplayAndSeveranceParity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   50_000_000, // $500,000
		StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. RenderTextRef formats ParamMoney dynamically across local / usd / eur and handles all 4 retroactive copy keys.
	refs := []struct {
		name string
		ref  kernel.TextRef
	}{
		{"student_loan", kernel.NewTextRef("modern.chron.student_loan_started", map[string]kernel.ParamValue{
			"Degree":  kernel.RefParam(kernel.NewTextRef("modern.degree.bachelors", nil)),
			"Monthly": kernel.MoneyValParam(50_000, "eur"),
		})},
		{"patent", kernel.NewTextRef("modern.chron.patent_granted", map[string]kernel.ParamValue{
			"Patent":  kernel.RefParam(kernel.NewTextRef("modern.career.direct_offer", nil)),
			"Royalty": kernel.MoneyValParam(120_000, "eur"),
			"Years":   kernel.IntParam(10),
		})},
		{"stipend", kernel.NewTextRef("modern.chron.scholarship_stipend", map[string]kernel.ParamValue{
			"Amount": kernel.MoneyValParam(100_000, "eur"),
		})},
		{"offer", kernel.NewTextRef("modern.story.interview_offer.choice_accept", map[string]kernel.ParamValue{
			"Salary": kernel.MoneyValParam(350_000, "eur"),
		})},
	}
	for _, tc := range refs {
		eng.SetDisplayCurrency("local")
		gotLocal := eng.RenderTextRef("en", tc.ref)
		eng.SetDisplayCurrency("usd")
		gotUSD := eng.RenderTextRef("en", tc.ref)
		eng.SetDisplayCurrency("eur")
		gotEUR := eng.RenderTextRef("en", tc.ref)
		if !strings.Contains(gotLocal, "€") || !strings.Contains(gotUSD, "$") || !strings.Contains(gotEUR, "€") {
			t.Fatalf("%s retroactive currency switch mismatch: local=%q usd=%q eur=%q", tc.name, gotLocal, gotUSD, gotEUR)
		}
	}
	eng.SetDisplayCurrency("local")
	grantTestWorkVisas(t, eng, "BRA", "IND", "KOR")

	// 2. 186-country currency symbols (BRA R$, IND ₹, KOR ₩) & promote_and_relocate Preview CostText/Plan/Execute parity.
	type countryProbe struct {
		query   string
		iso3    string
		wantSym string
	}
	for _, cp := range []countryProbe{
		{query: "Sao Paulo", iso3: "BRA", wantSym: "R$"},
		{query: "Mumbai", iso3: "IND", wantSym: "₹"},
		{query: "Seoul", iso3: "KOR", wantSym: "₩"},
	} {
		rows := eng.QueryLaunchSandboxCities("en", cp.query, 10)
		var target sim.GlobalCityRow
		found := false
		for _, r := range rows {
			if r.CountryISO3 == cp.iso3 {
				target = r
				found = true
				break
			}
		}
		if !found || target.CurrencySymbol != cp.wantSym {
			t.Fatalf("QueryLaunchSandboxCities(%q) expected %s symbol %q, found=%v row=%+v", cp.query, cp.iso3, cp.wantSym, found, target)
		}
		rawProm, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: target.CityID})
		prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: rawProm})
		if !prev.Valid || !strings.Contains(prev.CostText, cp.wantSym) || len(prev.GuaranteedDeltas) == 0 || !strings.Contains(prev.GuaranteedDeltas[0].Delta, cp.wantSym) {
			t.Fatalf("promote_and_relocate(%s) preview missing %q: valid=%v cost=%q deltas=%+v err=%q",
				cp.iso3, cp.wantSym, prev.Valid, prev.CostText, prev.GuaranteedDeltas, prev.ErrorText)
		}
	}
	// Execute promote_and_relocate to Seoul and verify actor relocated + ledger conserved.
	seoulRows := eng.QueryLaunchSandboxCities("en", "Seoul", 5)
	var seoulID string
	for _, r := range seoulRows {
		if r.CountryISO3 == "KOR" {
			seoulID = r.CityID
			break
		}
	}
	rawSeoul, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: seoulID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: rawSeoul}); err != nil {
		t.Fatalf("Apply promote_and_relocate Seoul: %v", err)
	}
	if hudKor := eng.QueryHUD("en", "main"); hudKor.CashCurrency != "krw" {
		t.Fatalf("expected KRW residence after Seoul relocation, got %+v", hudKor)
	}

	// Relocate back to Berlin (DEU) for cross-currency FX + TaxResidency + Mortgage checks.
	var berlinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:berlin" {
			berlinID = cid
			break
		}
	}
	rawBer, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: berlinID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawBer}); err != nil {
		t.Fatalf("relocate back to Berlin: %v", err)
	}
	usaID, usaCC := findCountryEntityByISO(eng, "USA")
	deuID, deuCC := findCountryEntityByISO(eng, "DEU")
	if usaID == 0 || deuID == 0 {
		t.Fatal("expected USA and DEU entities in modern engine")
	}

	// 3. Cross-currency QueryHUD vs QueryCharacter monthly income/tax parity + TaxResidencyCountryID + CmdResignJob CostText="".
	firm := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.TaxResidencyCountryID = usaID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firm.ID,
		EmployerCountryID: usaID,
		CareerDefID:       "software_engineer",
		TrackID:           "tech",
		Rung:              3,
		Currency:          "usd",
		MonthlySalary:     1_000_000, // $10,000/mo in USD while living in Berlin (EUR)
		BaseMonthlySalary: 1_000_000,
		BandwidthCost:     42,
		Performance:       75,
	})
	hudUSATax := eng.QueryHUD("en", "main")
	chUSATax := eng.QueryCharacter("en")
	wantEURInc := modern.ConvertCurrencyFX(ws, 1_000_000, "usd", deuCC.Currency)
	if hudUSATax.MonthlyIncomeLocal != wantEURInc || chUSATax.MonthlyIncomeLocal != wantEURInc {
		t.Fatalf("HUD/Character cross-currency income mismatch: hud=%d char=%d wantEUR=%d",
			hudUSATax.MonthlyIncomeLocal, chUSATax.MonthlyIncomeLocal, wantEURInc)
	}
	if hudUSATax.MonthlyTaxLocal != chUSATax.MonthlyTaxLocal {
		t.Fatalf("HUD vs Character tax mismatch: hud=%d char=%d", hudUSATax.MonthlyTaxLocal, chUSATax.MonthlyTaxLocal)
	}
	// Flipping TaxResidencyCountryID to DEU updates tax to DEU's higher rate in BOTH HUD and Character.
	pc.TaxResidencyCountryID = deuID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	hudDEUTax := eng.QueryHUD("en", "main")
	chDEUTax := eng.QueryCharacter("en")
	if usaCC.IncomeTaxRate != deuCC.IncomeTaxRate && hudDEUTax.MonthlyTaxLocal == hudUSATax.MonthlyTaxLocal {
		t.Fatalf("expected HUD tax to respond to TaxResidencyCountryID flip (usaRate=%.2f deuRate=%.2f): %d vs %d",
			usaCC.IncomeTaxRate, deuCC.IncomeTaxRate, hudUSATax.MonthlyTaxLocal, hudDEUTax.MonthlyTaxLocal)
	}
	if hudDEUTax.MonthlyTaxLocal != chDEUTax.MonthlyTaxLocal {
		t.Fatalf("HUD vs Character DEU tax mismatch: hud=%d char=%d", hudDEUTax.MonthlyTaxLocal, chDEUTax.MonthlyTaxLocal)
	}

	// Negative stat deltas in CmdResignJob ("-4" stress, "-42" bandwidth) must NOT populate Preview.CostText.
	if prevResign := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdResignJob}); !prevResign.Valid || prevResign.CostText != "" {
		t.Fatalf("expected CmdResignJob Preview.CostText empty (ignore digit stat deltas), got valid=%v cost=%q deltas=%+v",
			prevResign.Valid, prevResign.CostText, prevResign.GuaranteedDeltas)
	}

	// 4. Mortgage foreign-debt FX DTI conversion: active USD debt converts by FX to EUR in TakeMortgage DTI gate.
	actor.BaseStats["core:stat:credit_score"] = 760
	ws.Ledger.FXRates["usd"] = 1.0
	ws.Ledger.FXRates["eur"] = 0.50 // 1 USD = 0.50 EUR -> 400,000 USD debt = 200,000 EUR debt
	_ = ws.Ledger.Mint(ws.Clock.Tick, actor.ID, "eur", 20_000_000, "down_payment_seed")
	fxDebt := ws.Contracts.Add(kernel.Contract{
		Kind:      "loan",
		Direction: kernel.DirectionOutflow,
		Priority:  kernel.PriorityUnsecuredDebt,
		Payer:     actor.ID,
		Payee:     deuCC.TreasuryID,
		Resource:  "usd",
		Amount:    400_000, // $4,000 USD -> €2,000 EUR (20% of €10,000 salary) vs €4,000 if un-converted!
		Active:    true,
		CreatedAt: ws.Clock.Tick,
	})
	// Local salary in EUR for clean deterministic DTI check:
	car, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	car.Currency = "eur"
	car.MonthlySalary = 1_000_000 // €10,000/mo -> max 45% DTI = €4,500 (450,000)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, car)
	rawMort, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        berlinID,
		PurchasePrice: 40_000_000, // loan 32,000,000 -> ~2,000 EUR/mo pmt => ~200k + 200k = 400k <= 450k
		DownPayment:   8_000_000,
		IsPrimary:     true,
	})
	if prevMortOK := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); !prevMortOK.Valid {
		t.Fatalf("expected mortgage DTI valid when $4k USD converts to €2k EUR (total < 45%%), got %q", prevMortOK.ErrorText)
	}
	ws.Ledger.FXRates["eur"] = 2.0 // 1 USD = 2.0 EUR -> $4k USD converts to €8k EUR (> 45% DTI!)
	if prevMortHighFX := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: rawMort}); prevMortHighFX.Valid {
		t.Fatal("expected mortgage DTI blocked when foreign USD debt FX-converts above 45% of EUR salary")
	}
	ws.Ledger.FXRates["eur"] = 0.92

	// 5. take_lump_sum vs employer pool fallback + AdvanceTurn NetWorthUSD parity + bankruptcy EN/RU copy.
	pc2, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc2.PendingLayoff = &modern.LayoffContext{
		CareerDefID:       "software_engineer",
		FirmID:            firm.ID,
		PayerID:           firm.ID, // 0 cash -> must fall back to EmployerCountryID pool (USA)
		EmployerCountryID: usaID,
		Currency:          "usd",
		MonthlySalary:     1_000_000,
		SeveranceMonthly:  800_000,
		SeveranceMonths:   3,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc2)
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "intr_hotfix_lump",
		StoryletID: modern.StoryletCareerLayoffNotice,
		Tick:       ws.Clock.Tick,
		Title:      kernel.NewTextRef("modern.story.layoff_notice.title", nil),
		Body:       kernel.NewTextRef("modern.story.layoff_notice.body", nil),
		Resource:   "usd",
		Amount:     800_000,
		Choices:    []kernel.InterruptChoice{{ID: "take_lump_sum", Label: kernel.NewTextRef("modern.story.layoff_notice.choice_lump_sum", nil)}},
	})
	usdBefore := ws.Ledger.Balance(actor.ID, "usd")
	rawLump, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_hotfix_lump", ChoiceID: "take_lump_sum"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawLump}); err != nil {
		t.Fatalf("resolve take_lump_sum: %v", err)
	}
	if ws.Ledger.Balance(actor.ID, "usd") <= usdBefore {
		t.Fatalf("expected net USD lump-sum payout from employer USA pool fallback, before=%d after=%d", usdBefore, ws.Ledger.Balance(actor.ID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after lump sum: %v", err)
	}

	// Verify bankruptcy benefit % and salary rendering in EN & RU across USA (35%), SGP (45%), DEU (60%).
	for _, bk := range []struct {
		iso     string
		wantPct string
	}{{"USA", "35%"}, {"SGP", "45%"}, {"DEU", "60%"}} {
		ref := kernel.NewTextRef("modern.story.layoff_notice.body_bankrupt", map[string]kernel.ParamValue{
			"Role":    kernel.RefParam(kernel.NewTextRef("modern.career.software_engineer", nil)),
			"Months":  kernel.IntParam(2),
			"Monthly": kernel.MoneyValParam(350_000, "usd"),
			"Pct":     kernel.IntParam(modern.BankruptcyBenefitPct(bk.iso)),
			"Salary":  kernel.MoneyValParam(1_000_000, "usd"),
		})
		for _, lang := range []string{"en", "ru"} {
			rendered := eng.RenderTextRef(lang, ref)
			if !strings.Contains(rendered, bk.wantPct) || !strings.Contains(rendered, "10,000") {
				t.Fatalf("bankrupt body %s (%s) missing %s or salary: %q", bk.iso, lang, bk.wantPct, rendered)
			}
		}
	}

	// Verify AdvanceTurn NetWorthUSD DTO matches Engine.NetWorthUSD.
	// Clear debt contract & remaining interrupts first.
	if fxDebt != nil {
		ws.Contracts.Remove(fxDebt.ID)
	}
	ws.PendingInterrupts = nil
	dto, err := eng.AdvanceTurn("en")
	if err != nil {
		t.Fatalf("AdvanceTurn: %v", err)
	}
	wantNW := eng.NetWorthUSD(ws.ActiveActorID)
	if dto.NetWorthUSD.MinorUnits != strconv.FormatInt(int64(wantNW), 10) || !strings.Contains(dto.NetWorthUSD.Formatted, "$") {
		t.Fatalf("AdvanceTurn NetWorthUSD mismatch: dto=%+v want=%d", dto.NetWorthUSD, wantNW)
	}
}

func TestV0101PlaytestTeachingLicenseUniversityRolesAndRecert(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       26,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   30_000_000,
		StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	// 1. Hold BA+MA+PhD in education_pedagogy + R1 education history, filter strict track "education":
	// before teaching_license, university_lecturer (R3), university_professor (R4), and university_dean (R5) all unlock cleanly on board.
	grantDegreeForTest(eng, modern.DegreeBachelors, "education_pedagogy", "USA")
	grantDegreeForTest(eng, modern.DegreeMasters, "education_pedagogy", "USA")
	grantDegreeForTest(eng, modern.DegreePhD, "education_pedagogy", "USA")
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CareerHistory = []modern.TrackExperience{{TrackID: "education", TotalMonths: 12, PeakRung: 1, PeakBranch: modern.BranchCore, PeakRungTick: ws.Clock.Tick}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawFilterEdu, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true, TargetTrack: "education"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawFilterEdu}); err != nil {
		t.Fatalf("toggle education filter: %v", err)
	}
	chPhDNoLic := eng.QueryCharacter("en")
	idsPhDNoLic := make([]string, len(chPhDNoLic.Careers))
	for i, c := range chPhDNoLic.Careers {
		idsPhDNoLic[i] = c.DefID
		if c.TrackID != "education" {
			t.Fatalf("non-education role %q leaked into strict education board: %+v", c.DefID, chPhDNoLic.Careers)
		}
	}
	for _, want := range []string{"university_lecturer", "university_professor", "university_dean"} {
		if !slices.Contains(idsPhDNoLic, want) {
			t.Fatalf("expected %q unlocked on education board with PhD in pedagogy, got %v", want, idsPhDNoLic)
		}
	}

	// 2. Pass teaching_license exam -> BuyItem immediately refreshes JobBoardDefIDs with licensed roles (school_teacher, senior_educator, school_principal).
	rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "teaching_license"})
	passed := false
	for attempt := 0; attempt < 25; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); err != nil {
			t.Fatalf("apply BuyItem teaching_license: %v", err)
		}
		if slices.Contains(modern.ActiveCredTags(ws, eng.Components, eng.Bundle, actor, "USA"), "teaching_licensed") {
			passed = true
			break
		}
		for k := 0; k < 3; k++ {
			resolveAllInterrupts(eng)
			_, _ = eng.StepOneTick()
		}
	}
	if !passed {
		t.Fatal("expected teaching_license exam to pass within 25 attempts")
	}

	chAfterLic := eng.QueryCharacter("en")
	idsAfterLic := make([]string, len(chAfterLic.Careers))
	for i, c := range chAfterLic.Careers {
		idsAfterLic[i] = c.DefID
		if c.TrackID != "education" {
			t.Fatalf("non-education role %q leaked into strict education board: %+v", c.DefID, chAfterLic.Careers)
		}
	}
	for _, want := range []string{"school_teacher", "senior_educator", "school_principal"} {
		if !slices.Contains(idsAfterLic, want) {
			t.Fatalf("expected immediate JobBoardDefIDs refresh with %q after teaching_license, got %v", want, idsAfterLic)
		}
	}

	// Also verify PickCareerForOpportunity matches strict track vs empty unmatched track cleanly.
	pcPhD, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	careers := eng.Bundle.CareerList()
	faculties := eng.Bundle.FacultyList()
	if none := modern.PickCareerForOpportunity(careers, faculties, 92, pcPhD.EarnedDegrees, pcPhD.Degrees, []string{"teaching_licensed"}, nil, "USA", false, pcPhD.CareerHistory, modern.CareerComponent{}, ws.Clock.Tick, modern.OppTierLikely, 0, "medicine", ""); none != "" {
		t.Fatalf("expected PickCareerForOpportunity strict unmatched 'medicine' -> \"\", got %q", none)
	}
	pickedEdu := modern.PickCareerForOpportunity(careers, faculties, 92, pcPhD.EarnedDegrees, pcPhD.Degrees, []string{"teaching_licensed"}, nil, "USA", false, pcPhD.CareerHistory, modern.CareerComponent{}, ws.Clock.Tick, modern.OppTierStretch, 0, "education", "")
	if pickedEdu == "" || eng.Bundle.Careers[pickedEdu].TrackID != "education" {
		t.Fatalf("expected PickCareerForOpportunity strict 'education' track match, got %q", pickedEdu)
	}

	// 3. Relocate to Berlin (DEU) -> hint_recert surfaces in EN & RU ("Recertify" / "переаттестуйте"), and recertifying refreshes JobBoardDefIDs!
	var berlinID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:berlin" {
			berlinID = cid
			break
		}
	}
	grantTestWorkVisas(t, eng, "DEU")
	rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: berlinID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc}); err != nil {
		t.Fatalf("relocate to Berlin: %v", err)
	}
	hintEN := eng.QueryCharacter("en").JobSearchFilterHint
	hintRU := eng.QueryCharacter("ru").JobSearchFilterHint
	if !strings.Contains(strings.ToLower(hintEN), "recertif") || !strings.Contains(strings.ToLower(hintRU), "переаттест") {
		t.Fatalf("expected hint_recert in EN/RU after moving USA->DEU with teaching_license, got en=%q ru=%q", hintEN, hintRU)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic}); err != nil {
		t.Fatalf("recertify teaching_license in DEU: %v", err)
	}
	chRecert := eng.QueryCharacter("en")
	idsRecert := make([]string, len(chRecert.Careers))
	for i, c := range chRecert.Careers {
		idsRecert[i] = c.DefID
	}
	if !slices.Contains(idsRecert, "school_teacher") || !slices.Contains(idsRecert, "school_principal") {
		t.Fatalf("expected JobBoardDefIDs immediate refresh in DEU after recertifying teaching_license, got %v", idsRecert)
	}
}

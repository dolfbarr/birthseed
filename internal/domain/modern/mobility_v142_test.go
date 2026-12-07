package modern_test

import (
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestV142MNCDurationOddsAndExpatSalary(t *testing.T) {
	t.Parallel()

	initUSM, maxUSM, coolUSM := modern.ICTDurationForISO("USA", true)
	if initUSM != 36 || maxUSM != 84 || coolUSM != 12 {
		t.Fatalf("expected USA L-1A 36/84/12, got %d/%d/%d", initUSM, maxUSM, coolUSM)
	}
	_, maxUSS, _ := modern.ICTDurationForISO("USA", false)
	if maxUSS != 60 {
		t.Fatalf("expected USA L-1B max 60m, got %d", maxUSS)
	}
	_, maxEU, coolEU := modern.ICTDurationForISO("DEU", true)
	if maxEU != 36 || coolEU != 6 {
		t.Fatalf("expected EU ICT 36/6, got max=%d cool=%d", maxEU, coolEU)
	}
	_, maxSG, _ := modern.ICTDurationForISO("SGP", false)
	if maxSG != 60 {
		t.Fatalf("expected SGP ICT 60m, got %d", maxSG)
	}

	lowOdds := modern.ComputeICTOdds(68, 2, 40, 8, 0.75, 0)
	highOdds := modern.ComputeICTOdds(95, 5, 90, 18, 0.0, 10)
	if highOdds.FinalOdds <= lowOdds.FinalOdds {
		t.Fatalf("expected high perf/mgr/profitable odds (%v) > low sanctioned odds (%v)", highOdds.FinalOdds, lowOdds.FinalOdds)
	}

	newSal, stipend := modern.ComputeExpatSalary(400_000, 600_000, 500_000)
	if newSal != 540_000 || stipend != 75_000 {
		t.Fatalf("expected 90%% salary floor 540000 and 15%% stipend 75000, got %d / %d", newSal, stipend)
	}
	higherRole, _ := modern.ComputeExpatSalary(700_000, 600_000, 500_000)
	if higherRole != 700_000 {
		t.Fatalf("expected higher host role salary 700000 preserved, got %d", higherRole)
	}
}

func TestV142DNVPoliciesOddsTimezoneAndNomadRent(t *testing.T) {
	t.Parallel()

	for _, iso := range []string{"ESP", "PRT", "EST", "HRV", "THA", "ARE", "JPN", "KOR", "GRC", "COL"} {
		pol := modern.DigitalNomadPolicyForISO(iso, 200_000)
		if !pol.Eligible || pol.DurationMonths <= 0 {
			t.Fatalf("expected %s to have eligible DNV policy, got %+v", iso, pol)
		}
	}
	if hrv := modern.DigitalNomadPolicyForISO("HRV", 0); !hrv.TaxExemptDNV || hrv.CoolingOffMonths != 6 {
		t.Fatalf("expected HRV DNV tax-exempt & 6m cooling off, got %+v", hrv)
	}
	if tha := modern.DigitalNomadPolicyForISO("THA", 0); !tha.RequiresSavingsOnly || tha.DurationMonths != 60 {
		t.Fatalf("expected THA DTV 60m savings-only, got %+v", tha)
	}
	if usa := modern.DigitalNomadPolicyForISO("USA", 600_000); usa.Eligible {
		t.Fatalf("expected USA to have no Digital Nomad Visa, got %+v", usa)
	}
	if regLow := modern.DigitalNomadPolicyForISO("TUR", 30_000); regLow.MinMonthlyIncomeUSD != 150_000 {
		t.Fatalf("expected regional DNV floor $1,500, got %d", regLow.MinMonthlyIncomeUSD)
	}
	if regHi := modern.DigitalNomadPolicyForISO("ITA", 300_000); regHi.MinMonthlyIncomeUSD != 450_000 {
		t.Fatalf("expected regional DNV ceiling $4,500, got %d", regHi.MinMonthlyIncomeUSD)
	}

	goodDNV := modern.ComputeDNVVisaOdds(1, modern.LegalStatusClean, 0, 0, 2.2)
	poorDNV := modern.ComputeDNVVisaOdds(4, modern.LegalStatusUnderAudit, 60, 0.5, 1.0)
	if goodDNV.FinalOdds <= poorDNV.FinalOdds {
		t.Fatalf("expected strong DNV odds (%v) > hindered (%v)", goodDNV.FinalOdds, poorDNV.FinalOdds)
	}

	if s, pCap, pr, lf := modern.TimezoneDesyncPenalty(-3); s != 0 || pCap != 100 || pr != 0 || lf != 0 {
		t.Fatalf("expected <=4h TZ diff free, got %v %v %v %v", s, pCap, pr, lf)
	}
	if s, pCap, _, _ := modern.TimezoneDesyncPenalty(6); s != 1.0 || pCap != 100 {
		t.Fatalf("expected 5-6h TZ diff 1.0 stress, got %v %v", s, pCap)
	}
	if s, pCap, _, _ := modern.TimezoneDesyncPenalty(8); s != 2.2 || pCap != 75 {
		t.Fatalf("expected 7-9h TZ diff 2.2 stress & 75 cap, got %v %v", s, pCap)
	}
	if s, pCap, _, lf := modern.TimezoneDesyncPenalty(11); s != 3.5 || pCap != 75 || lf != 0.025 {
		t.Fatalf("expected >9h TZ diff 3.5 stress & 0.025 layoff, got %v %v %v", s, pCap, lf)
	}

	if cnt := modern.CountMovesInWindow([]kernel.Tick{2, 10, 20, 35}, 40, 24); cnt != 2 {
		t.Fatalf("expected 2 moves inside [16, 40], got %d", cnt)
	}
	pc := modern.PersonComponent{
		ResidenceCountryID: 5,
		ActiveVisas: []modern.VisaRecord{
			{CountryID: 5, CountryISO3: "ESP", Kind: modern.VisaDigitalNomad, GrantedAtTick: 1, ExpiresAtTick: 24},
		},
	}
	if !modern.IsShortStayNomadRent(pc, 10) {
		t.Fatal("expected DNV holder to incur short-stay nomad rent surcharge")
	}
	pc.ActiveVisas = nil
	pc.NomadBurnoutActive = true
	if !modern.IsShortStayNomadRent(pc, 10) {
		t.Fatal("expected NomadBurnoutActive to trigger short-stay surcharge")
	}
	pc.NomadBurnoutActive = false
	if modern.IsShortStayNomadRent(pc, 10) {
		t.Fatal("expected settled non-DNV resident not to trigger short-stay surcharge")
	}
}

func TestV142ExpatTaxAutoRegimesAndUSCitizenshipFEIEFTC(t *testing.T) {
	t.Parallel()

	if reg, rate, dur, exempt := modern.AutoExpatTaxRegimeForArrival("ESP", "tech", 80, modern.VisaICT); reg != modern.TaxRegimeSpecialExpat || rate != 0.24 || dur != 72 || !exempt {
		t.Fatalf("unexpected ESP Beckham regime: %s rate=%v dur=%d exempt=%v", reg, rate, dur, exempt)
	}
	if reg, rate, dur, _ := modern.AutoExpatTaxRegimeForArrival("PRT", "tech", 75, modern.VisaDigitalNomad); reg != modern.TaxRegimeSpecialExpat || rate != 0.20 || dur != 120 {
		t.Fatalf("unexpected PRT IFICI regime: %s rate=%v dur=%d", reg, rate, dur)
	}
	if reg, _, _, _ := modern.AutoExpatTaxRegimeForArrival("PRT", "consumer", 50, modern.VisaDigitalNomad); reg != modern.TaxRegimeWorldwide {
		t.Fatalf("expected non-STEM low-edu PRT arrival to fall back to worldwide_standard, got %s", reg)
	}
	if reg, rate, _, _ := modern.AutoExpatTaxRegimeForArrival("NLD", "finance", 80, modern.VisaSkilledWork); reg != modern.TaxRegimeSpecialExpat || rate != 0.26 {
		t.Fatalf("unexpected NLD regime: %s %v", reg, rate)
	}
	if reg, rate, _, _ := modern.AutoExpatTaxRegimeForArrival("ITA", "consumer", 70, modern.VisaICT); reg != modern.TaxRegimeSpecialExpat || rate != 0.22 {
		t.Fatalf("unexpected ITA regime: %s %v", reg, rate)
	}
	if reg, rate, dur, exempt := modern.AutoExpatTaxRegimeForArrival("HRV", "tech", 80, modern.VisaDigitalNomad); reg != modern.TaxRegimeExemptDNV || rate != 0 || dur != 18 || !exempt {
		t.Fatalf("unexpected HRV DNV tax exemption: %s %v %d %v", reg, rate, dur, exempt)
	}
	if reg, _, _, exempt := modern.AutoExpatTaxRegimeForArrival("ARE", "tech", 80, modern.VisaDigitalNomad); reg != modern.TaxRegimeTerritorial || !exempt {
		t.Fatalf("unexpected ARE territorial regime: %s exempt=%v", reg, exempt)
	}
	if capUSD := modern.FEIEAnnualCapUSD(1.10); capUSD != 14_619_000 {
		t.Fatalf("expected CPI-indexed FEIE 14300000, got %d", capUSD)
	}

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(1420, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
		{ID: "eur", Symbol: "€", BaseFX: 1.0},
		{ID: "aed", Symbol: "AED", BaseFX: 1.0},
	}, 1, 2, 3)

	usTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	us := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(us, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "USA", Currency: "usd", CPIIndex: 1.0, IncomeTaxRate: 0.24, CapGainsTaxRate: 0.20, TreasuryID: usTr.ID,
	})

	esTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	es := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(es, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ESP", Currency: "eur", CPIIndex: 1.0, IncomeTaxRate: 0.42, CapGainsTaxRate: 0.26, TreasuryID: esTr.ID,
	})

	aeTr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	ae := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(ae, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "ARE", Currency: "aed", CPIIndex: 1.0, IncomeTaxRate: 0.05, CapGainsTaxRate: 0.00, TreasuryID: aeTr.ID,
	})

	// 1. Spanish Beckham flat 24% vs normal 42%, with US FEIE excluding <= $10,833/mo (and passive dividend paying 24% US FTC residual!).
	ws.Clock.Tick = 10
	alice := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(10, alice.ID, "eur", 2_000_000, "salary")
	pcAlice := modern.PersonComponent{
		CitizenshipCountryID:  us.ID,
		CitizenshipISO3s:      []string{"USA"},
		ResidenceCountryID:    es.ID,
		TaxResidencyCountryID: es.ID,
		ActiveVisas: []modern.VisaRecord{
			{
				CountryISO3: "ESP", CountryID: es.ID, Kind: modern.VisaDigitalNomad,
				GrantedAtTick: 1, ExpiresAtTick: 36, WorkRight: modern.WorkRightRemoteOnly,
				ExpatTaxActiveUntil: 72, ExpatFlatTaxRate: 0.24,
			},
		},
	}
	netEarned := modern.WithholdIncomeTaxForIncome(ws, reg, alice.ID, pcAlice, "eur", 1_000_000, true, us.ID) // $10,000 <= $10,833 FEIE cap
	if netEarned != 760_000 || ws.Ledger.Balance(esTr.ID, "eur") != 240_000 || ws.Ledger.Balance(usTr.ID, "eur") != 0 {
		t.Fatalf("expected 24%% Beckham tax & 0 US residual inside FEIE cap, got net=%d esTr=%d usTr=%d",
			netEarned, ws.Ledger.Balance(esTr.ID, "eur"), ws.Ledger.Balance(usTr.ID, "eur"))
	}

	// 2. US citizen in UAE (0% territorial foreign remote earned wage):
	// Earned $18,000/mo ($1,800,000 cents): FEIE excludes $10,833.33 -> $7,166.67 taxed by USA at 24% -> ~$1,720 to US Treasury!
	bob := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(10, bob.ID, "usd", 5_000_000, "init")
	pcBob := modern.PersonComponent{
		CitizenshipCountryID:  us.ID,
		CitizenshipISO3s:      []string{"USA"},
		ResidenceCountryID:    ae.ID,
		TaxResidencyCountryID: ae.ID,
	}
	netAE := modern.WithholdIncomeTaxForIncome(ws, reg, bob.ID, pcBob, "usd", 1_800_000, true, es.ID)
	usCollected := ws.Ledger.Balance(usTr.ID, "usd")
	if ws.Ledger.Balance(aeTr.ID, "usd") != 0 || usCollected <= 150_000 || usCollected >= 200_000 || netAE != 1_800_000-usCollected {
		t.Fatalf("expected 0 UAE tax on foreign wage & US FEIE/FTC residual (~$1,720), got net=%d usTr=%d aeTr=%d", netAE, usCollected, ws.Ledger.Balance(aeTr.ID, "usd"))
	}

	// 3. Capital Gains Split: Spanish Beckham shields foreign equity gains from Spain, yet US citizen still owes US 20% CapGains!
	hostCG, _, usCG, usCGTr := modern.ComputeCapitalGainsTaxSplit(ws, reg, pcAlice, us.ID, 500_000)
	if hostCG != 0 || usCG != 100_000 || usCGTr != usTr.ID {
		t.Fatalf("expected 0 host CG on Beckham foreign equity & 100000 US residual, got host=%d usRes=%d tr=%d", hostCG, usCG, usCGTr)
	}
	// Domestic Spanish equity triggers 26% ESP CG (>20% US CG) -> FTC zeroes US residual!
	hostDomCG, _, usDomCG, _ := modern.ComputeCapitalGainsTaxSplit(ws, reg, pcAlice, es.ID, 500_000)
	if hostDomCG != 130_000 || usDomCG != 0 {
		t.Fatalf("expected 130000 ESP domestic CG and 0 US FTC residual, got host=%d us=%d", hostDomCG, usDomCG)
	}
}

func TestV192ExpatRegimesZeroPITAndFEIE(t *testing.T) {
	t.Parallel()

	for _, iso := range []string{"ARE", "ATG", "BHR", "BHS", "BRN", "KNA", "KWT", "MCO", "OMN", "QAT", "SAU", "VUT"} {
		if !modern.IsZeroPITISO(iso) {
			t.Fatalf("expected IsZeroPITISO(%s)=true", iso)
		}
	}
	if modern.IsZeroPITISO("USA") {
		t.Fatal("expected IsZeroPITISO(USA)=false")
	}
	for _, iso := range []string{"CYP", "MLT", "THA"} {
		if !modern.IsRemittanceTaxedISO(iso) {
			t.Fatalf("expected IsRemittanceTaxedISO(%s)=true", iso)
		}
	}
	if modern.IsRemittanceTaxedISO("SGP") {
		t.Fatal("expected IsRemittanceTaxedISO(SGP)=false")
	}

	for _, tc := range []struct {
		iso, key string
	}{
		{"ESP", "beckham"},
		{"PRT", "ifici"},
		{"NLD", "thirty_pct"},
		{"ITA", "impatriati"},
		{"HRV", "dnv_exempt"},
		{"GRC", "nondom_7pct"},
		{"GBR", "fig_4yr"},
		{"CHE", "forfait_fiscal"},
		{"CYP", "nondom_50pct"},
		{"MLT", "remittance_non_dom"},
		{"URY", "tax_holiday_11yr"},
		{"PRI", "act60_resident"},
		{"THA", "ltr_exempt"},
		{"DEU", ""},
	} {
		if got := modern.ExpatRegimeKeyForISO(tc.iso); got != tc.key {
			t.Fatalf("ExpatRegimeKeyForISO(%s) = %q, want %q", tc.iso, got, tc.key)
		}
	}

	for _, tc := range []struct {
		iso, sec string
		edu      float64
		visa     string
		wantReg  string
	}{
		{"PRT", "tech", 70, modern.VisaSkilledWork, modern.TaxRegimeSpecialExpat},
		{"NLD", "finance", 65, modern.VisaICT, modern.TaxRegimeSpecialExpat},
		{"ITA", "finance", 65, modern.VisaSkilledWork, modern.TaxRegimeSpecialExpat},
		{"HRV", "tech", 60, modern.VisaDigitalNomad, modern.TaxRegimeExemptDNV},
		{"GRC", "tech", 60, modern.VisaSkilledWork, modern.TaxRegimeSpecialExpat},
		{"GRC", "finance", 50, modern.VisaInvestor, modern.TaxRegimeSpecialExpat},
		{"GBR", "finance", 65, modern.VisaSkilledWork, modern.TaxRegimeSpecialExpat},
		{"CHE", "finance", 65, modern.VisaInvestor, modern.TaxRegimeSpecialExpat},
		{"CYP", "tech", 65, modern.VisaSkilledWork, modern.TaxRegimeSpecialExpat},
		{"MLT", "tech", 65, modern.VisaInvestor, modern.TaxRegimeSpecialExpat},
		{"PRI", "finance", 65, modern.VisaDigitalNomad, modern.TaxRegimeSpecialExpat},
		{"THA", "tech", 65, modern.VisaDigitalNomad, modern.TaxRegimeSpecialExpat},
		{"URY", "tech", 65, modern.VisaSkilledWork, modern.TaxRegimeTerritorial},
		{"SGP", "finance", 65, modern.VisaSkilledWork, modern.TaxRegimeTerritorial},
		{"DEU", "tech", 65, modern.VisaSkilledWork, modern.TaxRegimeWorldwide},
	} {
		reg, _, _, _ := modern.AutoExpatTaxRegimeForArrival(tc.iso, tc.sec, tc.edu, tc.visa)
		if reg != tc.wantReg {
			t.Fatalf("AutoExpatTaxRegimeForArrival(%s,%s,%s) = %q, want %q", tc.iso, tc.sec, tc.visa, reg, tc.wantReg)
		}
	}

	// Physical presence (>=11/12 ticks abroad) satisfies QualifiesForUSFEIE.
	var presence []string
	for i := 0; i < 11; i++ {
		presence = append(presence, "ESP")
	}
	presence = append(presence, "USA")
	if !modern.QualifiesForUSFEIE(modern.PersonComponent{PresenceWindow: presence}, 99) {
		t.Fatal("expected 11/12 presence ticks abroad to qualify for FEIE")
	}
	if modern.QualifiesForUSFEIE(modern.PersonComponent{PresenceWindow: []string{"USA"}}, 99) {
		t.Fatal("expected 1 USA tick not to qualify for FEIE")
	}
}

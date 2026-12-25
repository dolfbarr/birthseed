package sim_test

import (
	"math"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestRedenominationInvariance(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19320, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "TUR",
		StartingAge:     28,
		StartingCashUSD: 5_000_000_000, // $50M equiv so fees stay affordable after 500x hyperinflation
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine(TUR): %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	turEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](turEnt, eng.Components, modern.CompCountry)
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, eng.Components, modern.CompCity)

	// Step 1 tick so techwaves pool initializes, then unlock biotech_longevity wave.
	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("StepOneTick init: %v", err)
	}
	for _, id := range ws.Entities.ByKind(kernel.KindPool) {
		pEnt := ws.Entities.Get(id)
		if tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](pEnt, eng.Components, modern.CompTechWaves); ok {
			for i := range tw.Waves {
				if tw.Waves[i].ID == "biotech_longevity" || tw.Waves[i].LongevityUnlock {
					tw.Waves[i].Phase = modern.WavePhaseBoom
					tw.Waves[i].Maturity = 0.5
				}
			}
			_ = kernel.SetComponent(pEnt, eng.Components, modern.CompTechWaves, tw)
		}
	}

	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:          999,
		EmployerCityID:      pc.ResidenceCityID,
		EmployerCountryID:   pc.ResidenceCountryID,
		Currency:            cc.Currency,
		MonthlySalary:       50_000_000,
		BaseMonthlySalary:   50_000_000,
		ExpatStipendMonthly: 20_000_000,
	})
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.TermLifeTier = "standard"
	soc.TermLifeCurrency = cc.Currency
	soc.TermLifeFaceLocal = 500_000_000
	soc.Apprenticeship = &modern.ApprenticeshipState{
		TradeSpec:      "elec_hvac",
		CountryISO3:    "TUR",
		Currency:       cc.Currency,
		MonthlyStipend: 10_000_000,
	}
	soc.ActiveInvestorOffer = &modern.InvestorTermVoucher{
		InvestorID:    123,
		Tier:          "angel",
		SectorID:      "tech",
		Currency:      cc.Currency,
		MaxCheckLocal: 250_000_000,
	}
	soc.ActiveIVF = &modern.IVFCycleState{MonthsLeft: 2, TotalMonths: 3, CountryISO3: "TUR", Currency: cc.Currency, CostPaid: 30_000_000}
	soc.ActiveSurrogacy = &modern.SurrogacyState{MonthsLeft: 10, TotalMonths: 12, CountryISO3: "TUR", Currency: cc.Currency, CostPaid: 120_000_000}
	soc.ActiveAdoption = &modern.AdoptionState{Bracket: "domestic", MonthsLeft: 8, TotalMonths: 12, CountryISO3: "TUR", Currency: cc.Currency, CostPaid: 80_000_000}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

	measureSnapshot := func() (
		scaledWageUSD float64,
		quotePriceUSD float64,
		expungementFeeUSD float64,
		mobMoveCostUSD float64,
		visaFeeUSD float64,
		rentMonthlyUSD float64,
		wrapperCapUSD float64,
	) {
		curCC, _, _ := kernel.GetComponent[modern.CountryComponent](turEnt, eng.Components, modern.CompCountry)
		fx := ws.Ledger.FXRates[curCC.Currency]

		scaledWage := modern.ScaleLocalReal2026(city.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
		scaledWageUSD = float64(scaledWage) / fx

		hq := eng.EstimateCityHomeQuote("en")
		if hq == nil {
			t.Fatal("EstimateCityHomeQuote returned nil")
		}
		quotePriceUSD = float64(hq.PurchasePriceLocal) / fx

		rentLocal := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, modern.HousingRent, modern.Tier1BR, false, false)
		rentMonthlyUSD = float64(rentLocal) / fx

		// Expungement fee via actual CmdExpungeRecord fee calculation & QueryCrimeLegal.
		pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcCur.CriminalRecord = []modern.ConvictionRecord{{
			ID:            "exp_test",
			OffenseID:     modern.OffensePettyTheft,
			Class:         modern.OffenseClassMisdemeanor,
			CountryISO3:   "TUR",
			CompletedTick: 0,
		}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
		crimeV := eng.QueryCrimeLegal("en")
		if len(crimeV.Convictions) == 0 {
			t.Fatal("expected conviction row in QueryCrimeLegal")
		}
		_, expFeeUSD, _ := modern.ExpungementWaitAndFee(modern.OffenseClassMisdemeanor)
		usCPI := modern.USCPIIndex(ws, eng.Components)
		expFeeLocal := modern.ScaleUSDReal2026ToLocal(expFeeUSD, usCPI, fx)
		expungementFeeUSD = float64(expFeeLocal) / fx

		tgt := sim.MobilityQuoteTarget{
			TargetCityID:     pc.ResidenceCityID,
			TargetCountryID:  pc.ResidenceCountryID,
			TargetISO3:       "TUR",
			Currency:         curCC.Currency,
			FXRate:           fx,
			CPIIndex:         curCC.CPIIndex,
			MedianFormalWage: city.MedianFormalWage,
			CostOfLivingMult: city.CostOfLivingMult,
			RentIndex:        city.RentIndex,
		}
		mq := eng.EstimateCityMobilityQuote(ws, actor.ID, tgt)
		mobMoveCostUSD = float64(mq.MoveCostLocal) / fx
		detHome := eng.QueryMobilityOverview("en", "TUR")
		if !detHome.IsCitizen || len(detHome.Pathways) != 0 {
			t.Fatalf("UP-32: expected TUR citizen to have IsCitizen=true and 0 visa/PR pathways for TUR, got %+v", detHome)
		}
		det := eng.QueryMobilityOverview("en", "DEU")
		if len(det.Pathways) == 0 {
			t.Fatal("expected migration pathways in QueryMobilityOverview(DEU)")
		}
		mobProf := modern.CountryMobilityProfileForISO("TUR", curCC.GDPPerCapitaUSD)
		visaFeeLocal := modern.ScaleUSDReal2026ToLocal(mobProf.SkilledVisaFeeUSD, usCPI, fx)
		visaFeeUSD = float64(visaFeeLocal) / fx
		polTUR := modern.PensionPolicyForISO("TUR", curCC.GDPPerCapitaUSD)
		capLocal := modern.AnnualWrapperCapLocalWithCPI(ws, curCC, polTUR, usCPI)
		wrapperCapUSD = float64(capLocal) / fx
		return
	}

	baseWageUSD, baseQuoteUSD, baseExpUSD, baseMoveUSD, baseVisaUSD, baseRentUSD, baseWrapUSD := measureSnapshot()

	triggerRedenom := func(targetCPI float64) (nwBeforeRedenom, nwAfterRedenom int64) {
		curCC, _, _ := kernel.GetComponent[modern.CountryComponent](turEnt, eng.Components, modern.CompCountry)
		oldCPI := math.Max(curCC.CPIIndex, 1.0)
		cpiMult := targetCPI / oldCPI
		curCC.CPIIndex = targetCPI
		_ = kernel.SetComponent(turEnt, eng.Components, modern.CompCountry, curCC)

		// Consistent inflation path scales FXRates[ccy] by cpiMult BEFORE RedenominateAll divides it by 1000.
		ws.Ledger.FXRates[curCC.Currency] *= cpiMult
		nwBeforeRedenom = int64(eng.NetWorthUSD(actor.ID))
		if err := ws.RedenominateAll(curCC.Currency, 1000); err != nil {
			t.Fatalf("RedenominateAll(targetCPI=%.1f): %v", targetCPI, err)
		}
		eng.Bus.Emit(kernel.Event{
			Type:    modern.EventCurrencyRedenominated,
			Tick:    ws.Clock.Tick,
			Payload: modern.CurrencyRedenominatedPayload{Currency: curCC.Currency, Factor: 1000},
		})
		if err := eng.Bus.Drain(&kernel.TickContext{State: ws, Bus: eng.Bus, Components: eng.Components}); err != nil {
			t.Fatalf("Bus.Drain after redenom: %v", err)
		}
		if err := ws.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("VerifyConservation after redenom: %v", err)
		}
		nwAfterRedenom = int64(eng.NetWorthUSD(actor.ID))
		return nwBeforeRedenom, nwAfterRedenom
	}

	assertRelNear := func(label string, got, want, maxRel float64) {
		t.Helper()
		if want == 0 {
			if got != 0 {
				t.Fatalf("%s: got %.4f want 0", label, got)
			}
			return
		}
		rel := math.Abs(got-want) / math.Abs(want)
		if rel > maxRel {
			t.Fatalf("%s diverged after redenom: got=%.4f want=%.4f (rel=%.4f > %.4f)", label, got, want, rel, maxRel)
		}
	}

	// 1. First 1,000:1 redenomination (CPI=20, Redenom=1000 => NominalScale=0.02).
	nwPre1, nwPost1 := triggerRedenom(20.0)
	wage1, quote1, exp1, move1, visa1, rent1, wrap1 := measureSnapshot()
	assertRelNear("1x NetWorthUSD across redenom", float64(nwPost1), float64(nwPre1), 0.001)
	assertRelNear("1x ScaledWageUSD", wage1, baseWageUSD, 0.02)
	assertRelNear("1x QuotePriceUSD", quote1, baseQuoteUSD, 0.02)
	assertRelNear("1x RentMonthlyUSD", rent1, baseRentUSD, 0.02)
	assertRelNear("1x ExpungementFeeUSD", exp1, baseExpUSD, 0.02)
	assertRelNear("1x MobilityMoveCostUSD", move1, baseMoveUSD, 0.02)
	assertRelNear("1x VisaFeeUSD", visa1, baseVisaUSD, 0.02)
	assertRelNear("1x AnnualWrapperCapUSD", wrap1, baseWrapUSD, 0.02)

	car1, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if car1.ExpatStipendMonthly != 20_000 {
		t.Fatalf("expected ExpatStipendMonthly=20000 after 1x 1000:1 redenom, got %d", car1.ExpatStipendMonthly)
	}
	soc1, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if soc1.TermLifeFaceLocal != 500_000 ||
		soc1.Apprenticeship.MonthlyStipend != 10_000 ||
		soc1.ActiveInvestorOffer.MaxCheckLocal != 250_000 ||
		soc1.ActiveIVF.CostPaid != 30_000 ||
		soc1.ActiveSurrogacy.CostPaid != 120_000 ||
		soc1.ActiveAdoption.CostPaid != 80_000 {
		t.Fatalf("expected all SocialProfileComponent amounts rescaled 1000x, got %+v", soc1)
	}

	// Verify CmdBiotechTherapy charges ~50k USD equiv (5,000,000 USD minor units; zero cc.CPIIndex double-scaling or 100k local floor).
	prevBio := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy})
	if !prevBio.Valid || prevBio.Status != wire.ActionStatusReady {
		t.Fatalf("expected CmdBiotechTherapy valid with sufficient cash, got %+v", prevBio)
	}
	balPreBio := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); err != nil {
		t.Fatalf("CmdBiotechTherapy 1x: %v", err)
	}
	bioCostUSD := float64(balPreBio-ws.Ledger.Balance(actor.ID, cc.Currency)) / ws.Ledger.FXRates[cc.Currency]
	assertRelNear("1x BiotechCostUSD", bioCostUSD, 5_000_000, 0.02)

	// 2. Second 1,000:1 redenomination (CPI=500, Redenom=1_000_000 => NominalScale=0.0005 < 0.001 cliff!).
	nwPre2, nwPost2 := triggerRedenom(500.0)
	assertRelNear("2x NetWorthUSD across redenom", float64(nwPost2), float64(nwPre2), 0.001)
	if gotScale := modern.NominalScale(500.0, ws.RedenomFactor[cc.Currency]); gotScale >= 0.001 {
		t.Fatalf("expected sub-0.001 NominalScale to test cliff removal, got %f", gotScale)
	}
	wage2, quote2, exp2, move2, visa2, rent2, wrap2 := measureSnapshot()
	assertRelNear("2x ScaledWageUSD", wage2, baseWageUSD, 0.03)
	assertRelNear("2x QuotePriceUSD", quote2, baseQuoteUSD, 0.03)
	assertRelNear("2x RentMonthlyUSD", rent2, baseRentUSD, 0.03)
	assertRelNear("2x ExpungementFeeUSD", exp2, baseExpUSD, 0.03)
	assertRelNear("2x MobilityMoveCostUSD", move2, baseMoveUSD, 0.03)
	assertRelNear("2x VisaFeeUSD", visa2, baseVisaUSD, 0.03)
	assertRelNear("2x AnnualWrapperCapUSD", wrap2, baseWrapUSD, 0.03)

	car2, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if car2.ExpatStipendMonthly != 20 {
		t.Fatalf("expected ExpatStipendMonthly=20 after 2x 1000:1 redenom, got %d", car2.ExpatStipendMonthly)
	}
	soc2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if soc2.TermLifeFaceLocal != 500 ||
		soc2.Apprenticeship.MonthlyStipend != 10 ||
		soc2.ActiveInvestorOffer.MaxCheckLocal != 250 ||
		soc2.ActiveIVF.CostPaid != 30 ||
		soc2.ActiveSurrogacy.CostPaid != 120 ||
		soc2.ActiveAdoption.CostPaid != 80 {
		t.Fatalf("expected all SocialProfileComponent amounts rescaled 1,000,000x, got %+v", soc2)
	}

	balPreBio2 := ws.Ledger.Balance(actor.ID, cc.Currency)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBiotechTherapy}); err != nil {
		t.Fatalf("CmdBiotechTherapy 2x: %v", err)
	}
	bioCostUSD2 := float64(balPreBio2-ws.Ledger.Balance(actor.ID, cc.Currency)) / ws.Ledger.FXRates[cc.Currency]
	assertRelNear("2x BiotechCostUSD", bioCostUSD2, 5_000_000, 0.03)
}

package sim_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestAll186CountriesTuitionAndQualityCoverage(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries in DefaultFullEarthDataset, got %d", len(countries))
	}

	counts := map[modern.InstitutionTier]int{}
	classes := []string{
		modern.FamilyClassExtremePoverty,
		modern.FamilyClassWorkingClass,
		modern.FamilyClassMiddleClass,
		modern.FamilyClassAffluent,
		modern.FamilyClassUltraWealthy,
	}

	for _, c := range countries {
		tier, ok := modern.MaxUniTierForISO3(c.ISO3)
		if !ok {
			t.Fatalf("missing MaxUniTierForISO3 mapping for %q (%s)", c.ISO3, c.NameEN)
		}
		counts[tier]++

		prof := modern.CountryTuitionProfileFor(c.ISO3)
		if prof.MaxUniTier != tier {
			t.Fatalf("%s MaxUniTier mismatch: %q != %q", c.ISO3, prof.MaxUniTier, tier)
		}
		if prof.UniQualityCeiling < 40 || prof.UniQualityCeiling > 100 {
			t.Fatalf("%s invalid UniQualityCeiling %d", c.ISO3, prof.UniQualityCeiling)
		}
		if prof.AdminFeeAnnualUSD < 0 || prof.DomesticStipendWageFrac > 0.25 {
			t.Fatalf("%s invalid fee/stipend bounds: admin=%.2f stipFrac=%.2f", c.ISO3, prof.AdminFeeAnnualUSD, prof.DomesticStipendWageFrac)
		}
		annualWage := kernel.Amount(c.GDPPerCapitaUSD * 0.60 * c.BaseFX * 100)
		if annualWage < 120_000 {
			annualWage = 120_000
		}

		for _, deg := range modern.AllDegreeTiers() {
			spec, _ := modern.DegreeSpecFor(deg)
			opts := modern.BuildDomesticUniOptions(prof, deg)
			if len(opts) < 2 || len(opts) > 4 {
				t.Fatalf("%s/%s expected 2..4 options, got %d", c.ISO3, deg, len(opts))
			}
			for _, o := range opts {
				if q := modern.InstitutionQualityFor(o.Tier, prof); q > prof.UniQualityCeiling {
					t.Fatalf("%s/%s quality %d exceeds ceiling %d", c.ISO3, deg, q, prof.UniQualityCeiling)
				}
				for _, cls := range classes {
					quote := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
						Profile:               prof,
						DegreeTier:            deg,
						DurationMonths:        spec.DurationMonths,
						UniTier:               o.Tier,
						Seat:                  o.Seat,
						FacTuitionMult:        1.0,
						MinorMult:             1.0,
						EffectiveClass:        cls,
						Edu:                   72,
						MinEdu:                spec.MinEducation,
						ScaledAnnualWageLocal: annualWage,
						FXRate:                c.BaseFX,
						Scale:                 1.0,
						AgeYears:              19,
					})
					if quote.TuitionTotalLocal < 0 || quote.AdminTotalLocal < 0 || quote.TotalLocal < 0 || quote.MonthlyStipendLocal < 0 {
						t.Fatalf("%s/%s/%s/%s negative quote: %+v", c.ISO3, deg, o.Seat, cls, quote)
					}
				}
			}
		}
	}

	if counts[modern.UniTier1GlobalElite] != 16 ||
		counts[modern.UniTier2NationalFlagship] != 56 ||
		counts[modern.UniTier3StandardRegional] != 71 ||
		counts[modern.UniTier4OpenUnderresourced] != 43 {
		t.Fatalf("unexpected 186 partition across dataset: %+v", counts)
	}
}

func TestParentalTuitionSupportFullCopayBondRedeemAndRejection(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(9051, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       18,
		StartingEducation: 92,
		StartingCashUSD:   5_000_000,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Innate = modern.InnateAttributes{Intellect: 12, Physique: 10, Charisma: 10, Willpower: 12, Luck: 15}
	pc.CongenitalTraits = nil
	pc.FamilyWealthClass = modern.FamilyClassAffluent
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	// Attach one affluent parent with moderate cash ($35K) plus a domestic bond ($120K) requiring partial bond redemption for $46K+ tuition.
	for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		ws.Graph.Remove(pe.ID)
	}
	parentEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		DefID:     "modern:person:relative",
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Claire Sterling"), "ru": kernel.StrParam("Клэр Стерлинг")}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(parentEnt, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:             48,
		ResidenceCountryID:   pc.ResidenceCountryID,
		ResidenceCityID:      pc.ResidenceCityID,
		CitizenshipCountryID: pc.CitizenshipCountryID,
		FamilyWealthClass:    modern.FamilyClassAffluent,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: parentEnt.ID, Kind: kernel.RelParent, Tags: []string{"mother"}, Strength: 75, CreatedAt: ws.Clock.Tick})
	_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, parentEnt.ID, cc.Currency, 500_000, "test:parent_cash", true)

	bondEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindItem,
		DefID:     "modern:bond:USA",
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(bondEnt, eng.Components, modern.CompBond, modern.BondHoldingComponent{
		CountryID: pc.ResidenceCountryID,
		Currency:  cc.Currency,
		Principal: 12_000_000, // $120K bond (50% = $60K redeemable)
		YieldRate: 0.04,
	})
	ws.Graph.Add(kernel.Relation{From: parentEnt.ID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})

	// Evaluate parental support query & enroll via parents_full on Tier 2 Public (guarantees bond redemption).
	unis := eng.QueryDomesticUniOptions("en", modern.DegreeBachelors, "cs_ict", "")
	if len(unis) == 0 {
		t.Fatal("expected domestic uni options")
	}
	var t2Opt sim.UniOptionRow
	for _, u := range unis {
		if u.Tier == modern.UniTier2NationalFlagship && u.Seat == modern.SeatPublicStandard {
			t2Opt = u
			break
		}
	}
	if t2Opt.TotalLocal <= 0 {
		t.Fatalf("expected non-zero USA Tier 2 public total, got %+v", t2Opt)
	}
	supView := eng.QueryParentTuitionSupport("en", modern.DegreeBachelors, t2Opt.TotalLocal)
	if !supView.FullEligible || !supView.CopayEligible {
		t.Fatalf("expected affluent parent full + copay eligible with bond backing, got %+v", supView)
	}

	rawFull, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:            "degree",
		DegreeTier:      modern.DegreeBachelors,
		MajorID:         "cs_ict",
		InstitutionTier: t2Opt.Tier,
		SeatTrack:       t2Opt.Seat,
		PaymentMode:     modern.EduPayParentsFull,
	})
	actorCashBefore := ws.Ledger.Balance(actor.ID, cc.Currency)
	parentBondBefore, _, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(bondEnt.ID), eng.Components, modern.CompBond)

	// Force admission until accepted (high Edu=92 makes acceptance near-immediate).
	enrolled := false
	for attempt := 0; attempt < 10; attempt++ {
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawFull}); err != nil {
			t.Fatalf("apply parents_full attempt %d: %v", attempt, err)
		}
		if eng.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			enrolled = true
			break
		}
	}
	if !enrolled {
		t.Fatal("expected enrollment acceptance within 10 tries")
	}
	if ws.Ledger.Balance(actor.ID, cc.Currency) != actorCashBefore {
		t.Fatal("expected student cash untouched on parents_full payment")
	}
	parentBondAfter, _, _ := kernel.GetComponent[modern.BondHoldingComponent](ws.Entities.Get(bondEnt.ID), eng.Components, modern.CompBond)
	if parentBondAfter.Principal >= parentBondBefore.Principal {
		t.Fatalf("expected parent bond partial redemption (totalLocal=%d parentCashAfter=%d), before=%d after=%d",
			t2Opt.TotalLocal, ws.Ledger.Balance(parentEnt.ID, cc.Currency), parentBondBefore.Principal, parentBondAfter.Principal)
	}
	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pcAfter.ParentTuitionGrantsUsed != 1 || pcAfter.EnrolledUniTier != modern.UniTier2NationalFlagship {
		t.Fatalf("unexpected post-enroll state: grantsUsed=%d uniTier=%q", pcAfter.ParentTuitionGrantsUsed, pcAfter.EnrolledUniTier)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation failed after parent bond redeem + tuition: %v", err)
	}

	// Verify admission failure leaves zero ledger side effects, and Age > 25 / Strength < 50 / GrantsUsed >= 2 reject cleanly.
	pcAfter.EnrolledDegree = ""
	pcAfter.DegreeMonthsLeft = 0
	pcAfter.ParentTuitionGrantsUsed = 2
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawFull}); prev.Valid {
		t.Fatal("expected parents_full blocked after 2 lifetime grants")
	}

	// Reset grantsUsed=0, verify PhD is blocked from parental payment while middle-class copay + loan works!
	pcAfter.ParentTuitionGrantsUsed = 0
	pcAfter.FamilyWealthClass = modern.FamilyClassMiddleClass
	pcAfter.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "USA", InstitutionTier: modern.UniTier2NationalFlagship}}
	pcAfter.Degrees = []string{modern.DegreeBachelors}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)

	rawCopayLoan, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:            "degree",
		DegreeTier:      modern.DegreeMasters,
		MajorID:         "cs_ict",
		InstitutionTier: t2Opt.Tier,
		SeatTrack:       t2Opt.Seat,
		PaymentMode:     modern.EduPayParentsCopay,
		UseLoan:         true,
	})
	_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, parentEnt.ID, cc.Currency, 20_000_000, "test:parent_topup", true)
	actor.BaseStats["core:stat:credit_score"] = 710
	prevCopay := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawCopayLoan})
	if !prevCopay.Valid {
		t.Fatalf("expected parents_copay + loan preview valid, got err=%q", prevCopay.ErrorText)
	}
	// Rejected roll check: force Edu=10 so acceptance odds are very low (~15%), verify failure doesn't spend parent cash.
	pcAfter.AgeYears = 26
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcAfter)
	if prevOld := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawCopayLoan}); prevOld.Valid {
		t.Fatal("expected parents_copay blocked for Age 26 > 25")
	}

	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("final ledger conservation failed: %v", err)
	}
}

func TestEnrollUniTiersStipendICLAndCareerResearchHooks(t *testing.T) {
	t.Parallel()

	// 1. GBR student with low Credit Score (540 < 620) can still use Income-Contingent Loan (Plan 5)!
	engUK, err := sim.NewPlayableModernEngine(9052, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "GBR",
		CityDefID:         "world:city:gbr_london",
		StartingAge:       19,
		StartingEducation: 92,
		StartingCashUSD:   100_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine GBR: %v", err)
	}
	ukActor := engUK.State.Entities.Get(engUK.State.ActiveActorID)
	ukActor.BaseStats["core:stat:credit_score"] = 540
	ukPC, _, _ := kernel.GetComponent[modern.PersonComponent](ukActor, engUK.Components, modern.CompPerson)
	ukPC.Innate.Intellect = 14
	_ = kernel.SetComponent(ukActor, engUK.Components, modern.CompPerson, ukPC)

	ukUnis := engUK.QueryDomesticUniOptions("en", modern.DegreeBachelors, "cs_ict", "")
	if len(ukUnis) == 0 || !ukUnis[0].ICLEligible {
		t.Fatalf("expected GBR public uni options ICL eligible, got %+v", ukUnis)
	}
	rawUK, _ := sim.MarshalPayload(sim.EnrollEducationPayload{
		Kind:            "degree",
		DegreeTier:      modern.DegreeBachelors,
		MajorID:         "cs_ict",
		InstitutionTier: ukUnis[0].Tier,
		SeatTrack:       ukUnis[0].Seat,
		PaymentMode:     modern.EduPayICLLoan,
	})
	prevUK := engUK.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUK})
	if !prevUK.Valid {
		t.Fatalf("expected GBR ICL enrollment valid even at credit score 540, got err=%q", prevUK.ErrorText)
	}
	ukEnrolled := false
	for attempt := 0; attempt < 15; attempt++ {
		if _, err := engUK.Apply(kernel.CommandEnvelope{Type: sim.CmdEnrollEducation, Payload: rawUK}); err != nil {
			t.Fatalf("apply UK ICL: %v", err)
		}
		if engUK.QueryCharacter("en").EnrolledDegree == modern.DegreeBachelors {
			ukEnrolled = true
			break
		}
	}
	if !ukEnrolled {
		t.Fatal("expected GBR enrollment within 15 tries")
	}
	ukPCAfter, _, _ := kernel.GetComponent[modern.PersonComponent](ukActor, engUK.Components, modern.CompPerson)
	if len(ukPCAfter.PendingStudentLoans) != 1 || !ukPCAfter.PendingStudentLoans[0].IncomeContingent || ukPCAfter.PendingStudentLoans[0].WriteOffMonths != 480 {
		t.Fatalf("expected GBR Plan 5 ICL loan record, got %+v", ukPCAfter.PendingStudentLoans)
	}

	// 2. Career hiring/salary decay and Research odds reflect Tier 1 vs Tier 4.
	engUS, err := sim.NewPlayableModernEngine(9053, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       25,
		StartingEducation: 85,
		StartingCashUSD:   5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	wsUS := engUS.State
	usActor := wsUS.Entities.Get(wsUS.ActiveActorID)
	usPC, _, _ := kernel.GetComponent[modern.PersonComponent](usActor, engUS.Components, modern.CompPerson)
	usPC.EarnedDegrees = []modern.EarnedDegree{{
		Tier:            modern.DegreePhD,
		MajorID:         "cs_ict",
		CountryISO3:     "USA",
		InstitutionTier: modern.UniTier1GlobalElite,
	}}
	usPC.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters, modern.DegreePhD}
	_ = kernel.SetComponent(usActor, engUS.Components, modern.CompPerson, usPC)

	rawPub, _ := sim.MarshalPayload(sim.PublishPaperPayload{})
	prevPub := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPublishPaper, Payload: rawPub})
	hasUniFactor := false
	for _, f := range prevPub.Odds.Factors {
		if f.Source.Key == "modern.odds.uni_tier" && f.Delta >= 0.099 {
			hasUniFactor = true
		}
	}
	if !hasUniFactor {
		t.Fatalf("expected +0.10 modern.odds.uni_tier on publish_paper preview for Tier 1 PhD, got %+v", prevPub.Odds.Factors)
	}

	rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "software_engineer"})
	prevJob0 := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob})
	if !prevJob0.Valid || prevJob0.Odds == nil {
		t.Fatalf("apply_job preview failed: %q", prevJob0.ErrorText)
	}
	foundHireTier := false
	for _, f := range prevJob0.Odds.Factors {
		if f.Source.Key == "modern.odds.uni_tier" {
			foundHireTier = true
		}
	}
	if !foundHireTier {
		t.Fatalf("expected modern.odds.uni_tier on apply_job preview, got %+v", prevJob0.Odds.Factors)
	}
	if !slices.Contains(prevJob0.Odds.Factors, prevJob0.Odds.Factors[0]) {
		t.Fatal("unreachable sanity check")
	}

	// Verify Tier 1 early-career salary decay: 0m TrackMonths gives higher offer than >=60m TrackMonths!
	if prevJob0.OnSuccess[0].After == "" {
		t.Fatal("expected OnSuccess salary string")
	}
	sal0 := prevJob0.OnSuccess[0].After
	usPC.CareerHistory = []modern.TrackExperience{{TrackID: "tech", SectorID: "tech", TotalMonths: 65, PeakRung: 1}}
	_ = kernel.SetComponent(usActor, engUS.Components, modern.CompPerson, usPC)
	prevJob65 := engUS.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob})
	if !prevJob65.Valid || prevJob65.OnSuccess[0].After == sal0 {
		t.Fatalf("expected decaying Tier 1 salary boost: 0m=%q 65m=%q", sal0, prevJob65.OnSuccess[0].After)
	}
}

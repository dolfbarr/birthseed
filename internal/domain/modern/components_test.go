package modern_test

import (
	"encoding/json"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

func TestRegisterAllAndRoundTripComponents(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	// Second RegisterAll must fail cleanly on duplicate registration.
	if err := modern.RegisterAll(reg); err == nil {
		t.Fatal("expected error on duplicate RegisterAll")
	}

	ent := &kernel.Entity{ID: 1, Kind: kernel.KindPerson, Alive: true}
	if err := kernel.SetComponent(ent, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:      18,
		BandwidthCap:  100,
		LifestyleTier: modern.LifestyleModest,
		Mode:          modern.LaunchModeRandomBirth,
	}); err != nil {
		t.Fatalf("SetComponent person: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompCareer, modern.CareerComponent{
		CareerDefID:   "software_engineer",
		SectorID:      "tech",
		RemoteTier:    modern.RemoteRegional,
		MonthlySalary: 450_000,
	}); err != nil {
		t.Fatalf("SetComponent career: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompItem, modern.ItemComponent{
		DefID:         "workstation_pro",
		Currency:      "usd",
		PurchasePrice: 250_000,
		Liquidity:     0.65,
	}); err != nil {
		t.Fatalf("SetComponent item: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompProperty, modern.PropertyComponent{
		CityID: 10, Currency: "usd", PurchasePrice: 30_000_000, CurrentValue: 30_000_000,
	}); err != nil {
		t.Fatalf("SetComponent property: %v", err)
	}
	if err := kernel.SetComponent(ent, reg, modern.CompBond, modern.BondHoldingComponent{
		CountryID: 5, Currency: "usd", Principal: 500_000, YieldRate: 0.045,
	}); err != nil {
		t.Fatalf("SetComponent bond: %v", err)
	}

	pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, reg, modern.CompPerson)
	if err != nil || !ok || pc.AgeYears != 18 || pc.BandwidthCap != 100 {
		t.Fatalf("GetComponent person mismatch: %+v ok=%v err=%v", pc, ok, err)
	}
	cc, ok, err := kernel.GetComponent[modern.CareerComponent](ent, reg, modern.CompCareer)
	if err != nil || !ok || cc.RemoteTier != modern.RemoteRegional {
		t.Fatalf("GetComponent career mismatch: %+v ok=%v err=%v", cc, ok, err)
	}
	ic, ok, err := kernel.GetComponent[modern.ItemComponent](ent, reg, modern.CompItem)
	if err != nil || !ok || ic.DefID != "workstation_pro" {
		t.Fatalf("GetComponent item mismatch: %+v ok=%v err=%v", ic, ok, err)
	}
}

func TestV0102SchemaRoundTripAndLegacyCompat(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}

	countryEnt := &kernel.Entity{ID: 10, Kind: kernel.KindCountry, Alive: true}
	wantCountry := modern.CountryComponent{
		ISO3:              "USA",
		Currency:          "usd",
		GDPPerCapitaUSD:   82000,
		WealthParetoAlpha: 1.50,
	}
	if err := kernel.SetComponent(countryEnt, reg, modern.CompCountry, wantCountry); err != nil {
		t.Fatalf("SetComponent country: %v", err)
	}
	gotCountry, ok, err := kernel.GetComponent[modern.CountryComponent](countryEnt, reg, modern.CompCountry)
	if err != nil || !ok || gotCountry.GDPPerCapitaUSD != 82000 || gotCountry.WealthParetoAlpha != 1.50 {
		t.Fatalf("country round-trip mismatch: %+v ok=%v err=%v", gotCountry, ok, err)
	}

	firmEnt := &kernel.Entity{ID: 11, Kind: kernel.KindBusiness, Alive: true}
	if err := kernel.SetComponent(firmEnt, reg, modern.CompFirm, modern.FirmComponent{
		CityID:                 2,
		SectorID:               "tech",
		Currency:               "usd",
		ProfitMilestoneAwarded: true,
	}); err != nil {
		t.Fatalf("SetComponent firm: %v", err)
	}
	gotFirm, ok, err := kernel.GetComponent[modern.FirmComponent](firmEnt, reg, modern.CompFirm)
	if err != nil || !ok || !gotFirm.ProfitMilestoneAwarded {
		t.Fatalf("firm round-trip mismatch: %+v ok=%v err=%v", gotFirm, ok, err)
	}

	personEnt := &kernel.Entity{ID: 12, Kind: kernel.KindPerson, Alive: true}
	wantPerson := modern.PersonComponent{
		AgeYears:                    19,
		BandwidthCap:                100,
		LifestyleTier:               modern.LifestyleModest,
		Mode:                        modern.LaunchModeRandomBirth,
		FamilyWealthClass:           modern.FamilyClassAffluent,
		ChildCareTier:               modern.ChildCareDaycare,
		ActiveSideHustle:            modern.SideHustleFreelanceConsulting,
		TeenWorkRemitShare:          0.60,
		TaxRetainerActive:           true,
		PovertyWorkPressureCount:    1,
		ParentTuitionGrantsUsed:     1,
		StudentAllowancePaused:      true,
		EnrolledUniTier:             modern.UniTier1GlobalElite,
		EnrolledSeatTrack:           modern.SeatPublicFree,
		EnrolledLanguageTrack:       "english",
		EnrolledFellowshipID:        "nat_academic_exchange",
		EnrolledStipendMonthly:      120_000,
		LifetimeStipendMonthsUsed:   12,
		CrisisAdaptation:            0.25,
		LastStressBreakTick:         48,
		LastStressBreakTier:         1,
		CopingTraits:                []string{modern.CopingJournaling},
		UnemployedMonths:            3,
		CommandCooldowns:            map[string]kernel.Tick{"social:deepen:5": 49},
		MonthlyRepeatableReliefUsed: 4.5,
		MonthlyTotalReliefUsed:      8.0,
		TherapyBufferUntilTick:      60,
		UpkeepShortfallStreak:       2,
		PeakNetWorth6mUSD:           500_000_00,
		ActiveTraumas: []modern.StressTrauma{
			{
				ID:            "grief:parent:2",
				Kind:          "bereavement",
				SourceKey:     "modern.chron.relative_died",
				TargetID:      2,
				InitialLoad:   14.0,
				HalfLifeMo:    4.0,
				StartTick:     24,
				ExpiresTick:   36,
				BWPenalty:     6,
				BWExpiresTick: 26,
			},
		},
		ActiveAfterglows: []modern.ActiveAfterglow{
			{
				ID:             "edu:grad:1",
				CurrentOffset:  -6.0,
				HalfLifeMonths: 4.0,
				ExpiresAt:      40,
				Source:         kernel.NewTextRef("modern.chron.degree_parent_funded", nil),
			},
		},
		ReliefUsage: []modern.ReliefChannelUsage{
			{Channel: "social_bond", Load: 1.5},
		},
		TrustFunds: []modern.TrustFundAccount{
			{
				ID:               "trust:12:0",
				Kind:             modern.TrustKindFamilyEndowment,
				EscrowEntityID:   99,
				GrantorID:        2,
				Currency:         "usd",
				InitialPrincipal: 25_000_000,
				UnlockAge:        21,
				Stipulation:      modern.TrustStipBachelorsDegree,
				Status:           modern.TrustStatusLocked,
				CreatedTick:      0,
			},
		},
		EarnedDegrees: []modern.EarnedDegree{
			{
				Tier:               modern.DegreeBachelors,
				MajorID:            "cs_ict",
				CountryISO3:        "USA",
				GradTick:           48,
				InstitutionTier:    modern.UniTier1GlobalElite,
				InstitutionQuality: 96,
				SeatTrack:          modern.SeatElitePrivate,
				StudyAbroad:        true,
			},
		},
		PendingStudentLoans: []modern.DeferredStudentLoan{
			{
				Principal:               2_000_000,
				Currency:                "gbp",
				AnnualRate:              0.04,
				PayeeID:                 10,
				TermMonths:              480,
				DegreeTier:              modern.DegreeBachelors,
				IncomeContingent:        true,
				RepaymentThresholdLocal: 2_500_000,
				RepaymentRate:           0.09,
				WriteOffMonths:          480,
			},
		},
	}
	if err := kernel.SetComponent(personEnt, reg, modern.CompPerson, wantPerson); err != nil {
		t.Fatalf("SetComponent person v0.10.2: %v", err)
	}
	gotPerson, ok, err := kernel.GetComponent[modern.PersonComponent](personEnt, reg, modern.CompPerson)
	if err != nil || !ok {
		t.Fatalf("GetComponent person v0.10.2 failed: ok=%v err=%v", ok, err)
	}
	if gotPerson.FamilyWealthClass != modern.FamilyClassAffluent ||
		gotPerson.EnrolledUniTier != modern.UniTier1GlobalElite ||
		gotPerson.EnrolledSeatTrack != modern.SeatPublicFree ||
		len(gotPerson.TrustFunds) != 1 || gotPerson.TrustFunds[0].EscrowEntityID != 99 ||
		len(gotPerson.ActiveTraumas) != 1 || len(gotPerson.ActiveAfterglows) != 1 ||
		len(gotPerson.ReliefUsage) != 1 || len(gotPerson.EarnedDegrees) != 1 ||
		gotPerson.EarnedDegrees[0].InstitutionQuality != 96 ||
		len(gotPerson.PendingStudentLoans) != 1 || !gotPerson.PendingStudentLoans[0].IncomeContingent ||
		!gotPerson.TaxRetainerActive || gotPerson.CommandCooldowns["social:deepen:5"] != 49 {
		t.Fatalf("v0.10.2 person fields lost during round-trip: %+v", gotPerson)
	}

	// Verify legacy pre-v0.10.2 JSON payloads decode cleanly with zero defaults.
	var legacyCountry modern.CountryComponent
	if err := json.Unmarshal([]byte(`{"iso3":"DEU","currency":"eur"}`), &legacyCountry); err != nil {
		t.Fatalf("legacy CountryComponent unmarshal: %v", err)
	}
	if legacyCountry.GDPPerCapitaUSD != 0 || legacyCountry.WealthParetoAlpha != 0 {
		t.Fatalf("unexpected non-zero legacy country fields: %+v", legacyCountry)
	}

	var legacyFirm modern.FirmComponent
	if err := json.Unmarshal([]byte(`{"city_id":1,"sector_id":"tech","currency":"usd"}`), &legacyFirm); err != nil {
		t.Fatalf("legacy FirmComponent unmarshal: %v", err)
	}
	if legacyFirm.ProfitMilestoneAwarded {
		t.Fatal("expected ProfitMilestoneAwarded=false for legacy firm")
	}

	var legacyPerson modern.PersonComponent
	if err := json.Unmarshal([]byte(`{"age_years":25,"lifestyle_tier":"modest","mode":"random_birth"}`), &legacyPerson); err != nil {
		t.Fatalf("legacy PersonComponent unmarshal: %v", err)
	}
	if legacyPerson.FamilyWealthClass != "" || len(legacyPerson.TrustFunds) != 0 || legacyPerson.CrisisAdaptation != 0 {
		t.Fatalf("unexpected non-zero legacy person fields: %+v", legacyPerson)
	}

	// Verify EventBus payload round-trips and constants.
	if modern.EventPersonDied != "modern:person_died" || modern.EventContractPaidOff != "modern:contract_paid_off" || modern.EventReliefShock != "modern:relief_shock" {
		t.Fatal("unexpected v0.10.2 event constant string")
	}
	diedRaw, err := json.Marshal(modern.PersonDiedPayload{PersonID: 42, AgeYears: 77, DeathCauseKey: modern.DeathCauseOldAge})
	if err != nil {
		t.Fatalf("marshal PersonDiedPayload: %v", err)
	}
	var gotDied modern.PersonDiedPayload
	if err := json.Unmarshal(diedRaw, &gotDied); err != nil || gotDied.PersonID != 42 || gotDied.AgeYears != 77 {
		t.Fatalf("unmarshal PersonDiedPayload: %+v err=%v", gotDied, err)
	}

	paidRaw, err := json.Marshal(modern.ContractPaidOffPayload{ContractID: 88, PayerID: 12, PayeeID: 10, Kind: "mortgage", Resource: "usd"})
	if err != nil {
		t.Fatalf("marshal ContractPaidOffPayload: %v", err)
	}
	var gotPaid modern.ContractPaidOffPayload
	if err := json.Unmarshal(paidRaw, &gotPaid); err != nil || gotPaid.ContractID != 88 || gotPaid.Kind != "mortgage" {
		t.Fatalf("unmarshal ContractPaidOffPayload: %+v err=%v", gotPaid, err)
	}

	shockRaw, err := json.Marshal(modern.ReliefShockPayload{
		PersonID: 12,
		Key:      "marriage",
		Tier:     1,
		Shock: modern.ReliefEventShock{
			ID:             "rel_marriage",
			Channel:        "marriage",
			ImmediateDelta: -6,
			AfterglowPeak:  -8,
			HalfLifeMonths: 12,
			MaxMonths:      24,
			Source:         kernel.NewTextRef("modern.chron.trust_unlocked", nil),
		},
	})
	if err != nil {
		t.Fatalf("marshal ReliefShockPayload: %v", err)
	}
	var gotShock modern.ReliefShockPayload
	if err := json.Unmarshal(shockRaw, &gotShock); err != nil || gotShock.PersonID != 12 || gotShock.Shock.ID != "rel_marriage" {
		t.Fatalf("unmarshal ReliefShockPayload: %+v err=%v", gotShock, err)
	}
}

func TestUpcastItemV1ToV2DirectlyOnRawV1Envelope(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	v1Raw := json.RawMessage(`{"def_id":"used_laptop","currency":"usd","purchase_price":45000,"upkeep_monthly":0,"liquidity":0.55}`)
	up, err := reg.ValidateEnvelope(modern.CompItem, kernel.ComponentEnvelope{
		SchemaVersion: 1,
		Payload:       v1Raw,
	})
	if err != nil {
		t.Fatalf("ValidateEnvelope v1->v2 item upcast failed: %v", err)
	}
	if up.SchemaVersion != 2 {
		t.Fatalf("expected upcast SchemaVersion=2, got %d", up.SchemaVersion)
	}
	var item modern.ItemComponent
	if err := json.Unmarshal(up.Payload, &item); err != nil {
		t.Fatalf("unmarshal upcast item: %v", err)
	}
	if item.DefID != "used_laptop" || item.PurchasePrice != 45_000 || item.Liquidity != 0.55 {
		t.Fatalf("unexpected upcast item payload: %+v", item)
	}
}

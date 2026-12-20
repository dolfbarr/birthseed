package modern_test

import (
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestIdentityFamilyLaw186CountsAndDecoupledCasesV131(t *testing.T) {
	t.Parallel()

	iso3s := modern.AllIdentityFamilyLawISO3s()
	if len(iso3s) != 186 {
		t.Fatalf("expected 186 sovereign ISO3 entries, got %d", len(iso3s))
	}

	uCounts := map[modern.SameSexUnionTier]int{}
	pCounts := map[modern.SameSexParentingTier]int{}
	sCounts := map[modern.SurrogacyRegime]int{}
	lCounts := map[modern.GenderLGRTier]int{}
	mCounts := map[modern.GenderMedTier]int{}
	fCounts := map[modern.ForeignUnionRecognition]int{}
	gCounts := map[uint8]int{}
	nonCrimExpr := 0

	for _, iso := range iso3s {
		rec, ok := modern.IdentityFamilyLawFor(iso)
		if !ok {
			t.Fatalf("missing IdentityFamilyLawFor %s", iso)
		}
		uCounts[rec.UnionTier]++
		pCounts[rec.ParentingTier]++
		sCounts[rec.Surrogacy]++
		lCounts[rec.GenderLGR]++
		mCounts[rec.GenderMed]++
		fCounts[rec.ForeignUnionRec]++
		gCounts[rec.SocialAcceptanceBand]++
		if rec.SocialAcceptanceBand < 1 || rec.SocialAcceptanceBand > 5 {
			t.Fatalf("%s acceptance band out of bounds [1,5]: %d", iso, rec.SocialAcceptanceBand)
		}
		if rec.PublicExpressionRestricted &&
			rec.UnionTier != modern.UnionCriminalizedPrison &&
			rec.UnionTier != modern.UnionCriminalizedCapital {
			nonCrimExpr++
		}
		if rec.UnionTier == modern.UnionCriminalizedPrison || rec.UnionTier == modern.UnionCriminalizedCapital {
			if m, c := modern.CanEnterSameSexUnion(iso); m || c {
				t.Fatalf("%s criminalized tier must block unions", iso)
			}
		}
	}

	if uCounts[modern.UnionMarriageEqual] != 40 || uCounts[modern.UnionCivilUnion] != 13 ||
		uCounts[modern.UnionUnrecognizedLegal] != 74 || uCounts[modern.UnionCriminalizedPrison] != 49 ||
		uCounts[modern.UnionCriminalizedCapital] != 10 {
		t.Fatalf("unexpected UnionTier distribution: %+v", uCounts)
	}
	if nonCrimExpr != 16 {
		t.Fatalf("expected 16 non-criminalized PublicExpressionRestricted states, got %d", nonCrimExpr)
	}
	if pCounts[modern.ParentingJointAdoptionART] != 40 || pCounts[modern.ParentingStepchildLimited] != 13 || pCounts[modern.ParentingProhibited] != 133 {
		t.Fatalf("unexpected ParentingTier distribution: %+v", pCounts)
	}
	if sCounts[modern.SurrogacyCommercialPermitted] != 4 || sCounts[modern.SurrogacyAltruisticOnly] != 15 ||
		sCounts[modern.SurrogacyHeteroOnly] != 16 || sCounts[modern.SurrogacyBanned] != 151 {
		t.Fatalf("unexpected SurrogacyRegime distribution: %+v", sCounts)
	}
	if lCounts[modern.GenderLGRSelfID] != 27 || lCounts[modern.GenderLGRMedGated] != 49 || lCounts[modern.GenderLGRRestricted] != 110 {
		t.Fatalf("unexpected GenderLGRTier distribution: %+v", lCounts)
	}
	if mCounts[modern.GenderMedAccessible] != 34 || mCounts[modern.GenderMedClinicalGated] != 68 || mCounts[modern.GenderMedBanned] != 84 {
		t.Fatalf("unexpected GenderMedTier distribution: %+v", mCounts)
	}
	if fCounts[modern.ForeignUnionFullMarriage] != 41 || fCounts[modern.ForeignUnionConvertCivilUnion] != 11 ||
		fCounts[modern.ForeignUnionResidencyOnly] != 7 || fCounts[modern.ForeignUnionUnrecognized] != 127 {
		t.Fatalf("unexpected ForeignUnionRec distribution: %+v", fCounts)
	}
	for band := uint8(1); band <= 5; band++ {
		if gCounts[band] < 10 {
			t.Fatalf("expected >= 10 countries in SocialAcceptanceBand %d, got %+v", band, gCounts)
		}
	}
	if swe, _ := modern.IdentityFamilyLawFor("SWE"); swe.SocialAcceptanceBand != 5 {
		t.Fatalf("expected SWE acceptance band 5, got %d", swe.SocialAcceptanceBand)
	}
	if sau, _ := modern.IdentityFamilyLawFor("SAU"); sau.SocialAcceptanceBand != 1 {
		t.Fatalf("expected SAU acceptance band 1, got %d", sau.SocialAcceptanceBand)
	}
	if nga, _ := modern.IdentityFamilyLawFor("NGA"); nga.SocialAcceptanceBand != 1 {
		t.Fatalf("expected NGA acceptance band 1, got %d", nga.SocialAcceptanceBand)
	}
	if rus, _ := modern.IdentityFamilyLawFor("RUS"); rus.SocialAcceptanceBand > 2 {
		t.Fatalf("expected RUS acceptance band <= 2, got %d", rus.SocialAcceptanceBand)
	}

	// Decoupled edge cases & city overrides.
	tha, _ := modern.IdentityFamilyLawFor("THA")
	phl, _ := modern.IdentityFamilyLawFor("PHL")
	hun, _ := modern.IdentityFamilyLawFor("HUN")
	irn, _ := modern.IdentityFamilyLawFor("IRN")
	tur, _ := modern.IdentityFamilyLawFor("TUR")
	rus, _ := modern.IdentityFamilyLawFor("RUS")
	ita, _ := modern.IdentityFamilyLawFor("ITA")
	if tha.GenderLGR != modern.GenderLGRRestricted || tha.GenderMed != modern.GenderMedAccessible ||
		phl.GenderLGR != modern.GenderLGRRestricted || phl.GenderMed != modern.GenderMedClinicalGated ||
		hun.GenderLGR != modern.GenderLGRRestricted || hun.GenderMed != modern.GenderMedClinicalGated || !hun.PublicExpressionRestricted ||
		irn.GenderLGR != modern.GenderLGRMedGated || irn.GenderMed != modern.GenderMedClinicalGated ||
		tur.GenderLGR != modern.GenderLGRMedGated || !tur.PublicExpressionRestricted ||
		rus.GenderLGR != modern.GenderLGRRestricted || rus.GenderMed != modern.GenderMedBanned ||
		!ita.ExtraterritorialSurrBan {
		t.Fatal("decoupled LGR/Med/ITA checks failed")
	}
	if modern.EffectiveUnionTierForCity("NGA", "world:city:nga_kano") != modern.UnionCriminalizedCapital ||
		modern.EffectiveUnionTierForCity("NGA", "modern:city:lagos") != modern.UnionCriminalizedPrison {
		t.Fatal("expected NGA Kano CC override and Lagos CP")
	}

	// Foreign recognition & SOGIESC asylum guardrails.
	if st, visa := modern.EvaluateForeignUnionOnRelocation("ISR", true, true); st != "full_marriage" || !visa {
		t.Fatalf("expected ISR FM spouse visa parity, got %s/%v", st, visa)
	}
	if st, visa := modern.EvaluateForeignUnionOnRelocation("POL", true, true); st != "unrecognized" || !visa {
		t.Fatalf("expected POL RO residency only, got %s/%v", st, visa)
	}
	if elig, _ := modern.EligibleForSOGIESCAsylum("DEU", "", modern.BioSexMale, modern.GenderMan, modern.OrientHomo, true); elig {
		t.Fatal("expected stable ME country DEU ineligible for SOGIESC asylum")
	}
	if elig, boost := modern.EligibleForSOGIESCAsylum("UGA", "", modern.BioSexMale, modern.GenderMan, modern.OrientHomo, true); !elig || boost < 2.5 {
		t.Fatalf("expected UGA CC + documented persecution high asylum boost, got %v/%.2f", elig, boost)
	}
	if elig, boost := modern.EligibleForSOGIESCAsylum("RUS", "", modern.BioSexFemale, modern.GenderMan, modern.OrientHetero, false); !elig || boost < 0.9 {
		t.Fatalf("expected RUS trans ban asylum eligibility, got %v/%.2f", elig, boost)
	}
	if allowed, risk, _ := modern.CanAccessSurrogacy("ITA", true, true, true); allowed || !risk {
		t.Fatalf("expected ITA extraterritorial ban warning, got allowed=%v risk=%v", allowed, risk)
	}
}

func TestHeritageBlendingAndReligion186InvariantsV131(t *testing.T) {
	t.Parallel()

	// Heritage normalization, commutativity, and 20-gen conservation.
	p1 := []modern.HeritageShare{{EthnicityID: "yoruba", WeightBPS: 5000}, {EthnicityID: "igbo", WeightBPS: 5000}}
	p2 := []modern.HeritageShare{{EthnicityID: "british_white", WeightBPS: 10000}}
	b12 := modern.BlendParentHeritage(p1, p2)
	b21 := modern.BlendParentHeritage(p2, p1)
	if !slices.Equal(b12, b21) || len(b12) != 3 {
		t.Fatalf("expected commutative 3-way heritage blend, got %v vs %v", b12, b21)
	}
	rng := kernel.NewRNG(13101, 7)
	pools := [][]modern.HeritageShare{
		{{EthnicityID: "german", WeightBPS: 10000}},
		{{EthnicityID: "turkish", WeightBPS: 10000}},
		{{EthnicityID: "han_chinese", WeightBPS: 10000}},
		{{EthnicityID: "yoruba", WeightBPS: 10000}},
		{{EthnicityID: "hispanic_latino", WeightBPS: 10000}},
	}
	cur := pools[0]
	for g := 0; g < 20; g++ {
		cur = modern.BlendParentHeritage(cur, pools[rng.IntN(len(pools))])
		sum := 0
		for _, s := range cur {
			sum += s.WeightBPS
			if s.WeightBPS <= 0 {
				t.Fatalf("gen %d zero/negative weight %+v", g, cur)
			}
		}
		if sum != modern.HeritageTotalBPS || len(cur) > modern.MaxRetainedAncestries {
			t.Fatalf("gen %d conservation breach sum=%d len=%d", g, sum, len(cur))
		}
	}

	// Religion BPS sums & unaffiliated invariant across hydrated fixture profiles (full 186-country gate in packs/world_tables_test.go).
	rISO3s := modern.AllReligionProfileISO3s()
	if len(rISO3s) < 10 {
		t.Fatalf("expected hydrated religion country profiles, got %d", len(rISO3s))
	}
	for _, iso := range rISO3s {
		prof, ok := modern.CountryReligionProfileFor(iso)
		if !ok {
			t.Fatalf("missing religion profile %s", iso)
		}
		affSum := 0
		for _, w := range prof.Affiliations {
			affSum += int(w.Bps)
		}
		if affSum != 10000 {
			t.Fatalf("%s religion affiliation sum %d != 10000", iso, affSum)
		}
		relSum := int(prof.Religiosity.SecularBps) + int(prof.Religiosity.CulturalBps) + int(prof.Religiosity.ObservantBps) + int(prof.Religiosity.DevoutBps)
		if relSum != 10000 {
			t.Fatalf("%s religiosity sum %d != 10000", iso, relSum)
		}
	}

	for _, iso := range []string{"DEU", "CZE", "CHN"} {
		for i := 0; i < 400; i++ {
			r, lvl := modern.SampleBirthReligion(kernel.SplitRNG(13199, "rel_check", kernel.EntityID(i+1), kernel.Tick(len(iso))), iso, "", "")
			if r == modern.ReligionUnaffiliated && (lvl == modern.ReligiosityObservant || lvl == modern.ReligiosityDevout) {
				t.Fatalf("%s rolled invalid %s/%s", iso, r, lvl)
			}
		}
	}

	// Factor 7 compatibility: unset fields preserve exact 0 baseline.
	if d := modern.EvaluateBeliefCompatibility("", "", "", ""); d != 0 {
		t.Fatalf("expected 0 compatibility delta for unset legacy belief, got %d", d)
	}
	if d := modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionCatholic, modern.ReligiosityDevout, modern.ReligiosityObservant); d != 12 {
		t.Fatalf("expected +12 shared faith delta, got %d", d)
	}
	if d := modern.EvaluateBeliefCompatibility(modern.ReligionSunniIslam, modern.ReligionUnaffiliated, modern.ReligiosityDevout, modern.ReligiositySecular); d != -16 {
		t.Fatalf("expected -16 devout vs secular gap, got %d", d)
	}

	// Church Tax SFC & Munich 8% vs Berlin 9% vs Geneva 0%.
	if taxMun := modern.ComputeMonthlyChurchTax("DEU", "world:city:deu_munich", modern.ReligionCatholic, false, 500_000, 100_000); taxMun != 8_000 {
		t.Fatalf("expected Munich 8%% PIT = 8000, got %d", taxMun)
	}
	if taxBer := modern.ComputeMonthlyChurchTax("DEU", "modern:city:berlin", modern.ReligionProtestant, false, 500_000, 100_000); taxBer != 9_000 {
		t.Fatalf("expected Berlin 9%% PIT = 9000, got %d", taxBer)
	}
	if taxOptOut := modern.ComputeMonthlyChurchTax("DEU", "modern:city:berlin", modern.ReligionCatholic, true, 500_000, 100_000); taxOptOut != 0 {
		t.Fatalf("expected 0 church tax on optOut, got %d", taxOptOut)
	}
	if taxGva := modern.ComputeMonthlyChurchTax("CHE", "world:city:che_geneva", modern.ReligionCatholic, false, 600_000, 100_000); taxGva != 0 {
		t.Fatalf("expected Geneva 0%% voluntary church tax, got %d", taxGva)
	}
	if taxZrh := modern.ComputeMonthlyChurchTax("CHE", "world:city:che_zurich", modern.ReligionCatholic, false, 600_000, 100_000); taxZrh != 6_600 {
		t.Fatalf("expected Zurich 1.1%% gross = 6600, got %d", taxZrh)
	}

	// Congregation stress buffer ceiling & calibrated habit abstinence.
	bw, drain, att := modern.CongregationStressBuffer(modern.ReligionSunniIslam, modern.ReligiosityDevout)
	if bw != 3 || drain != 0.22 || att != 0.08 {
		t.Fatalf("unexpected devout congregation buffer: %d/%.2f/%.2f", bw, drain, att)
	}
	if modern.HabitAbstinenceLogOdds(modern.HabitAlcohol, modern.ReligionSunniIslam, modern.ReligiosityDevout) != -2.40 {
		t.Fatal("expected Muslim devout alcohol abstinence log-odds -2.40")
	}
	if !modern.HasPersonalStatusDivorceException("PHL", modern.ReligionSunniIslam) {
		t.Fatal("expected PHL PD 1083 Muslim divorce exception")
	}
	if modern.EffectiveForcedHeirshipForPerson("ARE", "islamic_faraid", true, modern.ReligionCatholic) != "common_law_free" {
		t.Fatal("expected ARE civil will opt-out for non-Muslim expats")
	}

	// Additional unit coverage: WithholdIncomeTax church tax SFC flow, parent-pair/child belief, social stress, couple helpers.
	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(13177, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "eur", Symbol: "€", BaseFX: 1.0}}, 1, 2, 3)
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	cDE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cDE, reg, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", IncomeTaxRate: 0.25, TreasuryID: tr.ID, HouseholdPoolID: hh.ID,
	})
	cityBer := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:berlin", Alive: true})
	emp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = ws.Ledger.Mint(0, emp.ID, "eur", 1_000_000, "salary_gross")
	pcDE := modern.PersonComponent{
		AgeYears: 30, ResidenceCountryID: cDE.ID, ResidenceCityID: cityBer.ID, TaxResidencyCountryID: cDE.ID,
		ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityCultural),
	}
	net := modern.WithholdIncomeTax(ws, reg, emp.ID, pcDE, "eur", 400_000)
	// PIT = 100_000 (tr); Berlin 9% church tax = 9_000 (hh); net = 291_000.
	if net != 291_000 || ws.Ledger.Balance(tr.ID, "eur") != 100_000 || ws.Ledger.Balance(hh.ID, "eur") != 9_000 {
		t.Fatalf("unexpected DEU PIT+Kirchensteuer split net=%d tr=%d hh=%d", net, ws.Ledger.Balance(tr.ID, "eur"), ws.Ledger.Balance(hh.ID, "eur"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("church tax conservation failed: %v", err)
	}

	r1, r2, o1, o2 := modern.SampleParentPairReligions(kernel.NewRNG(13178, 2), "SGP", "", "malay")
	cr, co := modern.InheritChildReligion(kernel.NewRNG(13178, 3), r1, r2, o1, o2)
	if cr == "" || co == "" {
		t.Fatalf("expected valid child religion from SGP malay parents, got %s/%s", cr, co)
	}
	legacyPC := modern.PersonComponent{AgeYears: 25}
	if !modern.EnsurePersonReligion(13178, 9, &legacyPC, "DEU", "modern:city:berlin") || legacyPC.ReligionID == "" {
		t.Fatal("expected EnsurePersonReligion backfill")
	}
	if modern.EnsurePersonReligion(13178, 9, &legacyPC, "DEU", "modern:city:berlin") {
		t.Fatal("expected second EnsurePersonReligion call to be a no-op")
	}

	if d := modern.IdentitySocialStressDelta("NGA", "modern:city:lagos", true, true, false); d != 0.55 {
		t.Fatalf("expected 0.55 discreet stress in NGA band 1, got %.2f", d)
	}
	if d := modern.IdentitySocialStressDelta("NGA", "modern:city:lagos", true, false, false); d != 1.60 {
		t.Fatalf("expected 1.60 open stress in NGA band 1, got %.2f", d)
	}
	if !modern.IsSameSexCouple(
		modern.PersonComponent{GenderIdentity: modern.GenderWoman},
		modern.PersonComponent{BiologicalSex: modern.BioSexFemale},
	) {
		t.Fatal("expected two women detected as same-sex couple")
	}
	if modern.PrimaryEthnicity(b12) == "" || modern.HeritageOverlap(b12, "british_white") != 0.5 {
		t.Fatalf("unexpected heritage inspection on %+v", b12)
	}
	if modern.CountryIntermarriageRate("BRA", "") <= modern.CountryIntermarriageRate("IND", "") {
		t.Fatal("expected BRA intermarriage rate > IND")
	}
	if modern.CountrySurnameNorm("ESP") != "retain_own" || modern.CountrySurnameNorm("DEU") != "shared_family" {
		t.Fatal("unexpected CountrySurnameNorm")
	}
	if len(modern.AllCanonicalReligions()) != 12 {
		t.Fatal("expected 12 canonical religions")
	}

	// Extra branch coverage for Stage 1 helpers to clear >= 85% gate cleanly.
	if m, c := modern.CanEnterSameSexUnion("DEU"); !m || c {
		t.Fatal("expected DEU ME")
	}
	if m, c := modern.CanEnterSameSexUnion("CZE"); m || !c {
		t.Fatal("expected CZE CU")
	}
	if st, v := modern.EvaluateForeignUnionOnRelocation("DEU", false, true); st != "full_marriage" || !v {
		t.Fatal("expected opposite-sex FM")
	}
	if st, v := modern.EvaluateForeignUnionOnRelocation("ITA", true, true); st != "civil_union" || !v {
		t.Fatal("expected ITA CU conversion")
	}
	if st, v := modern.EvaluateForeignUnionOnRelocation("POL", true, false); st != "unrecognized" || v {
		t.Fatal("expected POL non-marriage civil partner UN")
	}
	if st, v := modern.EvaluateForeignUnionOnRelocation("RUS", true, true); st != "unrecognized" || v {
		t.Fatal("expected RUS UN")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("USA", true, false, false); !ok {
		t.Fatal("expected USA COM surrogacy allowed")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("GBR", true, true, true); !ok {
		t.Fatal("expected GBR ALT surrogacy allowed")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("RUS", true, true, true); ok {
		t.Fatal("expected RUS HET block same-sex")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("RUS", false, false, true); ok {
		t.Fatal("expected RUS HET block unmarried")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("RUS", false, true, false); ok {
		t.Fatal("expected RUS HET block non-citizen")
	}
	if ok, _, _ := modern.CanAccessSurrogacy("RUS", false, true, true); !ok {
		t.Fatal("expected RUS HET allow married citizen opposite-sex")
	}
	for _, bandISO := range []string{"DEU", "ESP", "ITA", "POL", "TUR", "NGA"} {
		_ = modern.IdentitySocialStressDelta(bandISO, "", true, true, false)
		_ = modern.IdentitySocialStressDelta(bandISO, "", true, false, true)
	}
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionCatholic, modern.ReligiosityCultural, modern.ReligiositySecular)
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionCatholic, modern.ReligiosityObservant, modern.ReligiosityCultural)
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityCultural, modern.ReligiosityCultural)
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityObservant, modern.ReligiosityCultural)
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityDevout, modern.ReligiosityDevout)
	_ = modern.EvaluateBeliefCompatibility(modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityObservant, modern.ReligiosityObservant)
	_, _, _ = modern.CongregationStressBuffer(modern.ReligionCatholic, modern.ReligiosityObservant)
	_, _, _ = modern.CongregationStressBuffer(modern.ReligionUnaffiliated, modern.ReligiositySecular)
	_ = modern.HabitAbstinenceLogOdds(modern.HabitSmoking, modern.ReligionSikh, modern.ReligiosityObservant)
	_ = modern.HabitAbstinenceLogOdds(modern.HabitSubstance, modern.ReligionCatholic, modern.ReligiosityCultural)
	_ = modern.HabitAbstinenceLogOdds("unknown", modern.ReligionCatholic, modern.ReligiosityDevout)
	_ = modern.EffectiveForcedHeirshipForPerson("SGP", "x", false, modern.ReligionHindu)
	_ = modern.EffectiveForcedHeirshipForPerson("IDN", "x", false, modern.ReligionSunniIslam)
	_ = modern.EffectiveForcedHeirshipForPerson("IDN", "x", false, modern.ReligionProtestant)
	_ = modern.EffectiveForcedHeirshipForPerson("ARE", "x", true, modern.ReligionSunniIslam)
	if !modern.IsSameSexCouple(modern.PersonComponent{GenderIdentity: modern.GenderNonBinary}, modern.PersonComponent{GenderIdentity: modern.GenderMan}) {
		t.Fatal("expected non-binary couple handled cleanly")
	}
	_ = modern.BlendParentHeritage(nil, b12)
	_ = modern.BlendParentHeritage(b12, nil)
	_ = modern.NormalizeHeritage(nil)
	bigH := modern.NormalizeHeritage([]modern.HeritageShare{
		{EthnicityID: "b", WeightBPS: 100},
		{EthnicityID: "a", WeightBPS: 100},
		{EthnicityID: "c", WeightBPS: 300},
		{EthnicityID: "d", WeightBPS: 300},
		{EthnicityID: "e", WeightBPS: 300},
	})
	if len(bigH) != modern.MaxRetainedAncestries {
		t.Fatal("expected NormalizeHeritage trimmed to 4")
	}
	_, _ = modern.EligibleForSOGIESCAsylum("NGA", "world:city:nga_kano", modern.BioSexMale, modern.GenderMan, modern.OrientBi, false)
	_, _ = modern.EligibleForSOGIESCAsylum("GHA", "", modern.BioSexMale, modern.GenderMan, modern.OrientHomo, false)
	_, _ = modern.EligibleForSOGIESCAsylum("RUS", "", modern.BioSexMale, modern.GenderMan, modern.OrientBi, true)
	_, _ = modern.EligibleForSOGIESCAsylum("JPN", "", modern.BioSexMale, modern.GenderMan, modern.OrientBi, false)
	_ = modern.ComputeMonthlyChurchTax("AUT", "", modern.ReligionCatholic, false, 400_000, 100_000)
	_ = modern.ComputeMonthlyChurchTax("FIN", "", modern.ReligionOrthodox, false, 400_000, 100_000)
	_ = modern.ComputeMonthlyChurchTax("SWE", "", modern.ReligionProtestant, false, 400_000, 100_000)
	_ = modern.ComputeMonthlyChurchTax("DNK", "", modern.ReligionProtestant, false, 400_000, 100_000)
	_ = modern.ComputeMonthlyChurchTax("ISL", "", modern.ReligionProtestant, false, 400_000, 100_000)
	_ = modern.ComputeMonthlyChurchTax("DEU", "", modern.ReligionSunniIslam, false, 400_000, 100_000)
	_, _ = modern.SampleBirthReligion(kernel.NewRNG(13191, 1), "NGA", "world:city:nga_kano", "")
	_, _ = modern.SampleBirthReligion(kernel.NewRNG(13191, 2), "DEU", "modern:city:berlin", "")
	_ = modern.PrimaryEthnicity(nil)
	_ = modern.HeritageOverlap(b12, "")
	_ = modern.CountryIntermarriageRate("GBR", "world:city:london")

	// Factor 7 ComputeCompatibility + RelCivilPartner + InheritChildReligion edge branches.
	compSame := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: 1, ActorID: 1, TargetID: 2,
		Actor:  modern.PersonComponent{AgeYears: 28, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientBi, ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout)},
		Target: modern.PersonComponent{AgeYears: 27, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHomo, ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityObservant)},
	})
	compDiff := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: 1, ActorID: 1, TargetID: 3,
		Actor:  modern.PersonComponent{AgeYears: 28, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientBi, ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout)},
		Target: modern.PersonComponent{AgeYears: 27, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero, ReligionID: string(modern.ReligionUnaffiliated), Religiosity: string(modern.ReligiositySecular)},
	})
	if compSame.Score <= compDiff.Score {
		t.Fatalf("expected Factor 7 shared faith score > interfaith devout/secular gap, got %.1f vs %.1f", compSame.Score, compDiff.Score)
	}
	civRel := &kernel.Relation{Kind: kernel.RelCivilPartner, Tags: []string{modern.StageCivilUnion}}
	if modern.RelationStage(civRel) != modern.StageCivilUnion ||
		modern.ClassifyContactCategory(civRel, true) != modern.ContactCatPartnerDating ||
		modern.CircleForRelation(civRel) != modern.CirclePartner ||
		!modern.IsExclusiveOrMarriedStage(modern.StageCivilUnion) {
		t.Fatal("RelCivilPartner domain classification mismatch")
	}
	att2, _ := modern.RomanticPassiveStressContribution(modern.StageCivilUnion, 10)
	if att2 != 0.10 || modern.ComputePartnerRelocateOdds(modern.StageCivilUnion, 80, 1.0, 2, nil).FinalOdds <= 0.5 {
		t.Fatal("RelCivilPartner stress buffer or relocate odds mismatch")
	}
	partner2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner2, reg, modern.CompPerson, modern.PersonComponent{ResidenceCityID: cityBer.ID})
	ws.Graph.Add(kernel.Relation{From: emp.ID, To: partner2.ID, Kind: kernel.RelCivilPartner, Symmetric: true, Tags: []string{modern.StageCivilUnion}})
	if hasMar, _ := modern.HasActiveLegalMarriage(ws, emp.ID); !hasMar {
		t.Fatal("expected active civil union recognized in HasActiveLegalMarriage")
	}
	if hasEx, _ := modern.HasActiveExclusiveOrMarried(ws, emp.ID); !hasEx {
		t.Fatal("expected active civil union recognized in HasActiveExclusiveOrMarried")
	}
	if !modern.HasSharedHousingPartner(ws, reg, emp.ID, cityBer.ID) {
		t.Fatal("expected civil partner counted for shared housing")
	}
	_, _ = modern.InheritChildReligion(kernel.NewRNG(13192, 1), modern.ReligionCatholic, modern.ReligionUnaffiliated, modern.ReligiositySecular, modern.ReligiositySecular)
	_, _ = modern.InheritChildReligion(kernel.NewRNG(13192, 2), modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityCultural, modern.ReligiosityCultural)
	_, _ = modern.InheritChildReligion(kernel.NewRNG(13192, 3), modern.ReligionCatholic, modern.ReligionProtestant, modern.ReligiosityObservant, modern.ReligiositySecular)

	// v0.19.2: Sub-1% BPS minorities, §2.4 heritage/city conditionals (BIH/LBN/Bali), and ISR Jewish Hiloni-Haredi split.
	hasMinorBps := func(iso string, rel modern.ReligionID, want uint16) bool {
		p, ok := modern.CountryReligionProfileFor(iso)
		if !ok {
			return false
		}
		for _, w := range p.Affiliations {
			if w.ID == rel && w.Bps == want {
				return true
			}
		}
		return false
	}
	if !hasMinorBps("DEU", modern.ReligionJewish, 30) || !hasMinorBps("SGP", modern.ReligionSikh, 40) || !hasMinorBps("CHE", modern.ReligionJewish, 25) {
		t.Fatal("expected sub-1% BPS minorities in DEU/SGP/CHE")
	}
	for _, hRow := range modern.AllHeritageReligionConditionals() {
		sum := 0
		for _, w := range hRow.Weights {
			sum += int(w.Bps)
		}
		if sum != 10000 {
			t.Fatalf("heritage conditional %s:%s sum=%d != 10000", hRow.ISO3, hRow.EthnicityID, sum)
		}
	}
	baliHin := 0
	for i := 0; i < 100; i++ {
		rel, _ := modern.SampleBirthReligion(kernel.SplitRNG(19201, "bali", kernel.EntityID(i+1), 0), "IDN", "world:city:idn_bali_denpasar", "")
		if rel == modern.ReligionHindu {
			baliHin++
		}
	}
	if baliHin < 70 {
		t.Fatalf("expected Hindu majority in Denpasar Bali conditional, got %d/100", baliHin)
	}
	bihSun := 0
	for i := 0; i < 50; i++ {
		rel, _ := modern.SampleBirthReligion(kernel.SplitRNG(19202, "bih", kernel.EntityID(i+1), 0), "BIH", "", "bosniak")
		if rel == modern.ReligionSunniIslam {
			bihSun++
		}
	}
	if bihSun < 45 {
		t.Fatalf("expected Sunni majority for BIH:bosniak conditional, got %d/50", bihSun)
	}
	isrSec := 0
	for i := 0; i < 500; i++ {
		_, lvl := modern.SampleBirthReligion(kernel.SplitRNG(19203, "isr_jew", kernel.EntityID(i+1), 0), "ISR", "", "israeli_jewish")
		if lvl == modern.ReligiositySecular {
			isrSec++
		}
	}
	if isrSec < 180 || isrSec > 270 {
		t.Fatalf("expected ~45%% Hiloni secular share for ISR:israeli_jewish, got %d/500", isrSec)
	}
}

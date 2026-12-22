package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2150BilateralHistoryAndAncestryRepatriation(t *testing.T) {
	t.Parallel()

	// Data-driven sanction coalition initiators replace hardcoded 8-ISO map.
	if !modern.IsSanctionBlocInitiator("USA") || !modern.IsSanctionBlocInitiator("POL") || !modern.IsSanctionBlocInitiator("SAU") {
		t.Fatalf("expected USA, POL, SAU as sanction bloc initiators")
	}
	if modern.IsSanctionBlocInitiator("PRK") {
		t.Fatalf("PRK should not be a sanction coalition initiator")
	}
	if !modern.CanInitiateSanctionsAgainst("USA", "PRK", modern.CoalitionCentrist, 75) {
		t.Fatalf("USA should be able to initiate sanctions against PRK")
	}
	if modern.CanInitiateSanctionsAgainst("USA", "DEU", modern.CoalitionCentrist, 75) {
		t.Fatalf("same-coalition core allies should not sanction each other by default")
	}
	if modern.CanInitiateSanctionsAgainst("USA", "PRK", modern.CoalitionStateCap, 75) {
		t.Fatalf("transatlantic bloc requires non-state-cap coalition")
	}
	if modern.CanInitiateSanctionsAgainst("USA", "PRK", modern.CoalitionCentrist, 40) {
		t.Fatalf("low stability state should not initiate sanctions")
	}

	// Curated diplomatic frictions & ISR non-recognition.
	tie, ok := modern.LookupBilateralHistory("IND", "PAK")
	if !ok || tie.BaseAffinity >= 0 || !tie.VisaBarrier {
		t.Fatalf("expected IND-PAK friction tie, got %+v ok=%v", tie, ok)
	}
	tieISR, okISR := modern.LookupBilateralHistory("ISR", "IRN")
	if !okISR || !tieISR.NonRecognition || !tieISR.VisaBarrier {
		t.Fatalf("expected ISR-IRN non-recognition tie, got %+v ok=%v", tieISR, okISR)
	}
	tieESP, okESP := modern.LookupBilateralHistory("ESP", "MEX")
	if !okESP || tieESP.FastTrackNaturalizationYrs != 2 || tieESP.LinguaFranca != "spa" {
		t.Fatalf("expected ESP-MEX Ibero-American fast-track tie, got %+v", tieESP)
	}
	for _, pair := range [][2]string{
		{"NOR", "SWE"},
		{"DEU", "FRA"},
		{"SAU", "ARE"},
		{"PRT", "BRA"},
		{"RUS", "KAZ"},
		{"SRB", "MNE"},
		{"SGP", "THA"},
		{"GBR", "AUS"},
		{"FRA", "SEN"},
	} {
		if _, has := modern.LookupBilateralHistory(pair[0], pair[1]); !has {
			t.Fatalf("expected shared bloc tie for %s-%s", pair[0], pair[1])
		}
	}

	// BirthEra scaling for historical scars.
	s1960, ok60 := modern.SeedBilateralScarStrength("ARM", "AZE", 1960)
	s2026, ok26 := modern.SeedBilateralScarStrength("ARM", "AZE", 2026)
	if !ok60 || !ok26 || s2026 >= s1960 {
		t.Fatalf("expected deeper ARM-AZE scar in 2026 (%v) than 1960 (%v)", s2026, s1960)
	}
	if _, ok80 := modern.SeedBilateralScarStrength("RUS", "USA", 1980); !ok80 {
		t.Fatalf("expected 1980 RUS-USA scar")
	}
	if _, ok00 := modern.SeedBilateralScarStrength("SRB", "HRV", 2000); !ok00 {
		t.Fatalf("expected 2000 SRB-HRV scar")
	}

	// Runtime RelHistoricalScar evaluation & clearance penalty.
	ws := kernel.NewWorldState(1, kernel.DefaultMonthlyCalendar(), nil, 0, 0, 0)
	cISR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cIRN := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cUSA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	cNOR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	ws.Graph.Add(kernel.Relation{From: cISR.ID, To: cIRN.ID, Kind: kernel.RelHistoricalScar, Strength: -0.85, Symmetric: true})
	ws.Graph.Add(kernel.Relation{From: cUSA.ID, To: cNOR.ID, Kind: kernel.RelHistoricalScar, Strength: 0.60, Symmetric: true})
	if scar := modern.LookupRuntimeHistoricalScar(ws, cISR.ID, cIRN.ID); scar > -0.80 {
		t.Fatalf("expected -0.85 scar, got %v", scar)
	}
	blocked, delta := modern.EvaluateBilateralVisaBarrier(ws, cISR.ID, cIRN.ID, "ISR", "IRN")
	if !blocked || delta >= 0 {
		t.Fatalf("expected ISR-IRN blocked barrier, got blocked=%v delta=%v", blocked, delta)
	}
	blocked2, delta2 := modern.EvaluateBilateralVisaBarrier(ws, cUSA.ID, cNOR.ID, "USA", "NOR")
	if blocked2 || delta2 <= 0 {
		t.Fatalf("expected positive affinity boost for USA-NOR, got blocked=%v delta=%v", blocked2, delta2)
	}
	pen := modern.EvaluateDefenseClearancePenalty(ws, cUSA.ID, "USA", []string{"IRN", "USA"}, map[string]kernel.EntityID{"IRN": cIRN.ID})
	if pen < 0.70 {
		t.Fatalf("expected elevated clearance friction, got %v", pen)
	}

	// Jus Sanguinis Ancestry Repatriation (>= 25% HeritageShare across 10 countries).
	if len(modern.AllAncestryRepatriationISO3s()) != 10 {
		t.Fatalf("expected 10 Jus Sanguinis countries, got %d", len(modern.AllAncestryRepatriationISO3s()))
	}
	pc := modern.PersonComponent{
		Heritage: []modern.HeritageShare{
			{EthnicityID: "ashkenazi_jewish", WeightBPS: 2500},
			{EthnicityID: "ita_south", WeightBPS: 5000},
			{EthnicityID: "polish", WeightBPS: 2500},
		},
	}
	for _, iso := range []string{"ISR", "ITA", "POL"} {
		if _, share, elig := modern.EligibleForAncestryRepatriation(pc, iso); !elig || share < 0.25 {
			t.Fatalf("expected %s ancestry repatriation eligible, got elig=%v share=%v", iso, elig, share)
		}
	}
	if _, _, elig := modern.EligibleForAncestryRepatriation(pc, "GRC"); elig {
		t.Fatalf("expected GRC ineligible without Greek heritage")
	}
}

func TestV2150SubnationalStratumLivelihoodsAndDiaspora(t *testing.T) {
	t.Parallel()

	kerala := modern.ResolveSubnationalCityProfile("modern:city:kochi", "IND", 2_000_000)
	bihar := modern.ResolveSubnationalCityProfile("modern:city:patna", "IND", 2_000_000)
	if kerala.LEDeltaYears <= bihar.LEDeltaYears || kerala.LiteracyMult <= bihar.LiteracyMult {
		t.Fatalf("expected Kerala > Bihar structural scalars: kerala=%+v bihar=%+v", kerala, bihar)
	}
	shanghai := modern.ResolveSubnationalCityProfile("modern:city:shanghai", "CHN", 25_000_000)
	lhasa := modern.ResolveSubnationalCityProfile("modern:city:lhasa", "CHN", 600_000)
	if shanghai.LEDeltaYears <= lhasa.LEDeltaYears {
		t.Fatalf("expected Shanghai > Lhasa LE delta")
	}
	fallbackRural := modern.ResolveSubnationalCityProfile("modern:city:small_town", "KEN", 45_000)
	if fallbackRural.SettlementTier != modern.SettlementRural {
		t.Fatalf("expected rural tier fallback, got %+v", fallbackRural)
	}

	ausIndig := modern.PersonComponent{Heritage: []modern.HeritageShare{{EthnicityID: "aboriginal_australian", WeightBPS: 10000}}}
	if d := modern.SubnationalStructuralLEDelta(modern.CityComponent{}, ausIndig, "AUS"); d > -8.0 {
		t.Fatalf("expected AUS Indigenous structural LE gap <= -8.0y, got %v", d)
	}

	rng := kernel.SplitRNG(42, "stratum", 1, 0)
	for _, tc := range []struct {
		iso, reg string
	}{
		{"IND", "Kerala"},
		{"IND", "Bihar"},
		{"NPL", "Bagmati"},
		{"ZAF", "Western Cape"},
		{"ZAF", "Gauteng"},
		{"BRA", "Sao Paulo"},
		{"BRA", "Bahia"},
	} {
		if st := modern.SampleSocialStratum(tc.iso, tc.reg, rng); st == "" {
			t.Fatalf("expected non-empty SocialStratum for %s/%s", tc.iso, tc.reg)
		}
	}
	if st := modern.SampleSocialStratum("NOR", "Oslo", rng); st != "" {
		t.Fatalf("expected empty SocialStratum for NOR, got %q", st)
	}
	if b := modern.AffirmativeActionQuotaLogBonus("IND", modern.StratumINDST, "public_uni"); b <= 0 {
		t.Fatalf("expected positive India ST reservation bonus, got %v", b)
	}
	if b := modern.AffirmativeActionQuotaLogBonus("BRA", modern.StratumBRAPreta, "public_uni"); b <= 0 {
		t.Fatalf("expected positive Brazil Lei de Cotas bonus, got %v", b)
	}
	if b := modern.AffirmativeActionQuotaLogBonus("ZAF", modern.StratumZAFBlackAfrican, "civil_service"); b <= 0 {
		t.Fatalf("expected positive ZAF BEE bonus, got %v", b)
	}

	// Traditional livelihood & diaspora network matching via HeritageOverlap.
	var gotMalchin string
	for i := 0; i < 20; i++ {
		r := kernel.SplitRNG(100, "liv", kernel.EntityID(i+1), 0)
		if l := modern.SampleTraditionalLivelihood("MNG", modern.SettlementRural, "", []modern.HeritageShare{{EthnicityID: "mongol", WeightBPS: 10000}}, r); l != "" {
			gotMalchin = l
			break
		}
	}
	if gotMalchin != modern.LivelihoodMongolMalchin {
		t.Fatalf("expected mongolian_malchin livelihood sample, got %q", gotMalchin)
	}
	if def, ok := modern.LookupTraditionalLivelihood(modern.LivelihoodMongolMalchin); !ok || def.ClimateRiskKind != "dzud" {
		t.Fatalf("expected dzud climate risk for mongolian_malchin, got %+v", def)
	}
	nets := modern.MatchingDiasporaNetworks([]modern.HeritageShare{
		{EthnicityID: "roma", WeightBPS: 5000},
		{EthnicityID: "armenian", WeightBPS: 2500},
		{EthnicityID: "kurdish", WeightBPS: 2500},
	})
	if len(nets) != 3 {
		t.Fatalf("expected 3 diaspora networks, got %v", nets)
	}
}

func TestV2150StatelessnessAndCitizenshipRules(t *testing.T) {
	t.Parallel()

	// GCC citizen-only rule: expat newborn in ARE does NOT acquire ARE citizenship.
	outGCC := modern.ResolveNewbornCitizenship("ARE", "mena", 50_000, modern.SettlementMetro, []string{"IND"}, []string{"IND"}, nil)
	if len(outGCC.CitizenshipISO3s) != 1 || outGCC.CitizenshipISO3s[0] != "IND" {
		t.Fatalf("expected GCC expat newborn to inherit IND only, got %+v", outGCC)
	}
	// Unconditional jus soli in USA: expat newborn gets USA + parent citizenship.
	outUSA := modern.ResolveNewbornCitizenship("USA", "north_america", 80_000, modern.SettlementMetro, []string{"IND"}, []string{"IND"}, nil)
	if len(outUSA.CitizenshipISO3s) < 2 || outUSA.CitizenshipISO3s[0] != "USA" {
		t.Fatalf("expected USA jus soli citizenship, got %+v", outUSA)
	}
	// Rural birth registration rate is lower than urban in SSA.
	profETH := modern.CountryBirthRegistrationProfile("ETH", "sub_saharan_africa", 1_100)
	if modern.EffectiveBirthRegistrationProb(profETH, modern.SettlementRural) >= modern.EffectiveBirthRegistrationProb(profETH, modern.SettlementUrban) {
		t.Fatalf("expected rural birth reg prob < urban in ETH")
	}

	// Pre-v2.15.0 zero-value PersonComponent defaults to BirthRegistered == true.
	var legacyPC modern.PersonComponent
	if !legacyPC.IsBirthRegistered() || modern.BlocksPassportAndForeignTravel(legacyPC) {
		t.Fatalf("expected pre-v2.15.0 zero-value PersonComponent to be registered")
	}
	legacyPC.SetBirthRegistered(false)
	if legacyPC.IsBirthRegistered() || !modern.BlocksPassportAndForeignTravel(legacyPC) || !modern.BlocksStrictStateExam(legacyPC, "IND") {
		t.Fatalf("expected unregistered birth to block passport & strict state exams")
	}
	if fee := modern.BirthRegistrationFeeUSD("THA", modern.StatelessThailandHillTribe, false); fee <= 0 {
		t.Fatalf("expected positive reg fee, got %d", fee)
	}
	if fee := modern.BirthRegistrationFeeUSD("THA", modern.StatelessThailandHillTribe, true); fee != 0 {
		t.Fatalf("expected zero reg fee with legal aid, got %d", fee)
	}
}

func TestV2150FamilyLawHazardsCohortAndNGOs(t *testing.T) {
	t.Parallel()

	// Polygyny limit: 1 in USA, 4 for Muslim male in SAU/EGY, 1 for female in SAU.
	maleSAU := modern.PersonComponent{BiologicalSex: modern.BioSexMale, ReligionID: "islam_sunni"}
	femSAU := modern.PersonComponent{BiologicalSex: modern.BioSexFemale, ReligionID: "islam_sunni"}
	if modern.LegalMarriageLimitFor("USA", maleSAU) != 1 || modern.LegalMarriageLimitFor("SAU", maleSAU) != 4 || modern.LegalMarriageLimitFor("SAU", femSAU) != 1 {
		t.Fatalf("unexpected legal marriage limits")
	}
	if !modern.RequiresFirstWifeNotice("IDN") || !modern.SupportsIslamicMahr("EGY", "islam_sunni") || !modern.SupportsKhulaDivorce("EGY", "islam_sunni", modern.BioSexFemale) {
		t.Fatalf("expected IDN first-wife notice & EGY mahr/khula support")
	}
	if !modern.UsesKafalaInsteadOfAdoption("SAU", "islam_sunni") || modern.UsesKafalaInsteadOfAdoption("USA", "christian_protestant") {
		t.Fatalf("expected Kafala in SAU and plenary adoption in USA")
	}
	if !modern.IsMatrilinealCommunity([]modern.HeritageShare{{EthnicityID: "minangkabau", WeightBPS: 5000}}, "IDN") {
		t.Fatalf("expected Minangkabau to be recognized as matrilineal")
	}

	// ValidateLegalMarriageLimit allows 2 living wives in SAU, rejects 2 in USA.
	ws := kernel.NewWorldState(7, kernel.DefaultMonthlyCalendar(), nil, 0, 0, 0)
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	w1 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	w2 := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: w1.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{modern.StageMarried}})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: w2.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{modern.StageMarried}})
	if err := modern.ValidateLegalMarriageLimit(ws, actor.ID, "SAU", maleSAU); err != nil {
		t.Fatalf("expected 2 wives legal in SAU: %v", err)
	}
	if err := modern.ValidateLegalMarriageLimit(ws, actor.ID, "USA", maleSAU); err == nil {
		t.Fatalf("expected 2 wives rejected in USA")
	}

	// Hazards, WDI PM2.5, outages, WASH, wars, and safe MH crisis tail.
	envIND := modern.ResolveCityEnvironmentalProfile("IND", "south_asia", modern.SettlementRural, 0.08, 2_600)
	if envIND.WildfireAnnualProb <= 0 || envIND.PM25AnnualUgM3 < 40 || envIND.CleanCookingAccessPct >= 75 {
		t.Fatalf("unexpected IND rural environmental profile: %+v", envIND)
	}
	ci := modern.CityComponent{
		PM25AnnualUgM3:        envIND.PM25AnnualUgM3,
		CleanCookingAccessPct: envIND.CleanCookingAccessPct,
		PowerOutageMonthlyAvg: 12.0,
		WASHSafeWaterPct:      60.0,
		WASHSanitationPct:     40.0,
	}
	if modern.RespiratoryNCDRiskMult(ci, true, modern.LifestyleModest) >= modern.RespiratoryNCDRiskMult(ci, false, modern.LifestyleModest) {
		t.Fatalf("expected air/water filter to reduce respiratory NCD risk")
	}
	if modern.WASHWaterborneCMNNMult(ci, true, modern.LifestyleModest) >= modern.WASHWaterborneCMNNMult(ci, false, modern.LifestyleModest) {
		t.Fatalf("expected filter to reduce WASH waterborne risk")
	}
	if modern.PowerOutageProductivityPenalty(ci, true) != 0 || modern.PowerOutageProductivityPenalty(ci, false) <= 0 {
		t.Fatalf("expected solar_backup to mitigate power outage penalty")
	}
	if tier := modern.ResolveSeismicIntensityTier(modern.HazardSeverityCatastrophic, 0.2); tier.Code != "mmi_ix_plus" {
		t.Fatalf("expected mmi_ix_plus for catastrophic low-resilience seismic, got %+v", tier)
	}
	if w, ok := modern.ActiveHistoricalWarFor("UKR", 2024); !ok || w.ID != "rus_ukr_war" {
		t.Fatalf("expected rus_ukr_war in 2024, got %+v ok=%v", w, ok)
	}

	// Safe MH crisis tail strictly disabled in classroom mode.
	hcCris := modern.HealthComponent{
		SocialIsolationMonths: 8,
		Chronics:              []modern.ChronicCondition{{Kind: modern.MHKindDepression, Stage: "undiagnosed", Severity: 0.7}},
	}
	pcCris := modern.PersonComponent{MHCrisisWarnings: 2, UntreatedSevereMHMonths: 6}
	if modern.SafeMHCrisisMortalityEligible("classroom", 30, 95, hcCris, pcCris) {
		t.Fatalf("MH crisis mortality tail must be 100%% disabled in classroom mode")
	}
	if !modern.SafeMHCrisisMortalityEligible("standard", 30, 95, hcCris, pcCris) {
		t.Fatalf("expected MH crisis mortality eligible under extreme prolonged untreated depression after 2 warnings")
	}

	// 3 deterministic offline cohort peers & offline NGO directory.
	peers1 := modern.GenerateCohortPeers(12345, 7, 35, "en")
	peers2 := modern.GenerateCohortPeers(12345, 7, 35, "en")
	if len(peers1) != 3 || peers1[0].Name != peers2[0].Name || peers1[2].IncomeTier != "high_income" {
		t.Fatalf("expected 3 deterministic cohort peers, got %+v", peers1)
	}
	for _, age := range []int{18, 35, 60, 82} {
		_ = modern.GenerateCohortPeers(12345, 7, age, "ru")
	}
	ngos := modern.MatchHumanitarianNGOs(modern.NGOMatchContext{HadStatelessness: true, HadUnregisteredBirth: true, HadWarOrDisaster: true})
	if len(ngos) < 3 || ngos[0].ID != "unhcr" {
		t.Fatalf("expected UNHCR/UNICEF/IRC matched NGOs, got %+v", ngos)
	}
	_ = modern.MatchHumanitarianNGOs(modern.NGOMatchContext{HadSevereHealth: true, HadWASHOrPoverty: true})
	_ = modern.MatchHumanitarianNGOs(modern.NGOMatchContext{})

	// Cover additional family law, subnational, environmental, and statelessness branches.
	for _, sc := range []string{"keep", "take_partner", "partner_takes_actor", "both_hyphenate", "revert_birth", "matrilineal", "unknown"} {
		_ = modern.NormalizeSurnameChoice(sc)
	}
	for _, iso := range []string{"ZAF", "KEN", "CHN", "IND", "SAU", "USA"} {
		_, _ = modern.LookupCulturalMarriageTransfer(iso, "")
	}
	if modern.PolygynyMaintenanceMinMonthly(0, 1) <= 0 || modern.PolygynyHouseholdStrainDelta(3) <= 0 || modern.PolygynyHouseholdStrainDelta(1) != 0 {
		t.Fatalf("unexpected polygyny maintenance/strain values")
	}
	if modern.FosterMonthlyStipendLocal(0, 2000) <= 0 || modern.FosterMonthlyStipendLocal(400_000, 50_000) <= 0 {
		t.Fatalf("unexpected foster stipend values")
	}
	// Orphan kin guardian lookup (grandparent -> aunt/uncle -> adult sibling).
	comps := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(comps)
	minor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	gp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(gp, comps, modern.CompPerson, modern.PersonComponent{AgeYears: 65})
	ws.Graph.Add(kernel.Relation{From: minor.ID, To: gp.ID, Kind: kernel.RelGrandparent, Strength: 80})
	if gID := modern.FindOrphanKinGuardian(ws, comps, minor.ID); gID != gp.ID {
		t.Fatalf("expected grandparent guardian %d, got %d", gp.ID, gID)
	}
	// Estranged check.
	estEdge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: gp.ID, Kind: kernel.RelParent, Tags: []string{modern.TagEstranged}})
	if !modern.IsEstrangedEdge(estEdge) || !modern.IsEstrangedFrom(ws, actor.ID, gp.ID) {
		t.Fatalf("expected estranged edge detected")
	}
	// Additional environmental profiles across all curated ISOs & regional/GDP fallbacks.
	for _, tc := range []struct {
		iso, reg, tier string
		gdp            float64
	}{
		{"PAK", "south_asia", modern.SettlementMetro, 1600},
		{"BGD", "south_asia", modern.SettlementPeriUrban, 2500},
		{"NPL", "south_asia", modern.SettlementRural, 1400},
		{"CHN", "east_asia_pacific", modern.SettlementMetro, 13000},
		{"EGY", "mena", modern.SettlementUrban, 3500},
		{"SAU", "mena", modern.SettlementMetro, 32000},
		{"NGA", "sub_saharan_africa", modern.SettlementRural, 2000},
		{"ZAF", "sub_saharan_africa", modern.SettlementUrban, 6000},
		{"KEN", "sub_saharan_africa", modern.SettlementRural, 2100},
		{"ETH", "sub_saharan_africa", modern.SettlementRural, 1100},
		{"GHA", "sub_saharan_africa", modern.SettlementUrban, 2200},
		{"IDN", "east_se_asia", modern.SettlementUrban, 5000},
		{"THA", "east_se_asia", modern.SettlementUrban, 7500},
		{"VNM", "east_se_asia", modern.SettlementUrban, 4500},
		{"KOR", "east_se_asia", modern.SettlementMetro, 34000},
		{"MNG", "east_se_asia", modern.SettlementRural, 5500},
		{"POL", "europe", modern.SettlementUrban, 22000},
		{"MEX", "latam", modern.SettlementMetro, 14000},
		{"BRA", "latam", modern.SettlementUrban, 11000},
		{"PER", "latam", modern.SettlementRural, 7500},
		{"UKR", "europe", modern.SettlementUrban, 5000},
		{"LBN", "mena", modern.SettlementUrban, 4000},
		{"USA", "north_america", modern.SettlementMetro, 80000},
		{"ZZZ", "sub_saharan_africa", modern.SettlementRural, 1200},
		{"ZZZ", "south_asia", modern.SettlementUrban, 2000},
		{"ZZZ", "mena", modern.SettlementUrban, 6000},
		{"ZZZ", "latam", modern.SettlementUrban, 9000},
		{"ZZZ", "other", modern.SettlementUrban, 3000},
		{"ZZZ", "other", modern.SettlementUrban, 12000},
	} {
		_ = modern.ResolveCityEnvironmentalProfile(tc.iso, tc.reg, tc.tier, 0.05, tc.gdp)
	}
	_ = modern.ResolveSeismicIntensityTier(modern.HazardSeverityCatastrophic, 0.90)
	_ = modern.ResolveSeismicIntensityTier(modern.HazardSeverityMajor, 0.50)
	_ = modern.ResolveSeismicIntensityTier(modern.HazardSeverityModerate, 0.50)
	_ = modern.HazardCooldownTicks(modern.HazardWildfire)
	_ = modern.SeasonalDisasterMultiplier(modern.HazardWildfire, 8, 35.0)
	_, _ = modern.ComputeDisasterHealthLoss(modern.HazardWildfire, modern.HazardSeverityMajor, 0.3, 80, 30, modern.LifestyleModest, false, false)
	_ = modern.ComputeDisasterConditionDrop(modern.HazardWildfire, modern.HazardSeverityMajor, 0.3)

	// Additional birth registration profiles & stateless cohorts.
	for _, iso := range []string{"SOM", "TCD", "COD", "NGA", "PAK", "BGD", "IND", "NPL", "KEN", "TZA", "UGA", "GHA", "SEN", "CIV", "ZAF", "IDN", "PHL", "MMR", "THA", "DOM", "BRA", "MEX", "AFG", "YEM", "GBR", "DEU"} {
		pr := modern.CountryBirthRegistrationProfile(iso, "", 5000)
		_ = modern.EffectiveBirthRegistrationProb(pr, modern.SettlementPeriUrban)
	}
	for _, reg := range []string{"sub_saharan_africa", "south_asia", "east_se_asia", "latin_america", "mena", "other"} {
		_ = modern.CountryBirthRegistrationProfile("ZZZ", reg, 2000)
		_ = modern.CountryBirthRegistrationProfile("ZZZ", reg, 7000)
		_ = modern.CountryBirthRegistrationProfile("ZZZ", reg, 30000)
	}
	for i := 0; i < 60; i++ {
		r := kernel.SplitRNG(99, "stateless_roll", kernel.EntityID(i+1), 0)
		_ = modern.ResolveNewbornCitizenship("LVA", "europe", 22000, modern.SettlementUrban, []string{"LVA"}, nil, r)
		_ = modern.ResolveNewbornCitizenship("GBR", "europe", 48000, modern.SettlementMetro, []string{"IND"}, nil, r)
		_ = modern.ResolveNewbornCitizenship("DEU", "europe", 52000, modern.SettlementMetro, []string{"IND"}, nil, r)
	}
	if _, ok := modern.LookupStatelessCohort(modern.StatelessRohingya); !ok {
		t.Fatalf("expected rohingya cohort")
	}
	if _, ok := modern.LookupStatelessCohort("none"); ok {
		t.Fatalf("unexpected unknown cohort")
	}
	_ = modern.BirthRegistrationFeeUSD("USA", "", false)
	_ = modern.ResolveSubnationalCityProfile("modern:city:big", "USA", 5_000_000)
	_ = modern.ResolveSubnationalCityProfile("modern:city:mid", "USA", 800_000)
	_ = modern.ResolveSubnationalCityProfile("modern:city:peri", "USA", 200_000)
	_ = modern.SubnationalStructuralLEDelta(modern.CityComponent{}, modern.PersonComponent{Heritage: []modern.HeritageShare{{EthnicityID: "taiwanese_indigenous", WeightBPS: 5000}}}, "TWN")
}

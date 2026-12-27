package sim_test

import (
	"bytes"
	"math"
	"slices"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n/rumorph"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0200CheckPreviewParityAndApply(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	var raw []byte
	if payload != nil {
		var err error
		raw, err = sim.MarshalPayload(payload)
		if err != nil {
			t.Fatalf("MarshalPayload(%s): %v", cmdType, err)
		}
	}
	env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
	snapBefore, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot before %s: %v", cmdType, err)
	}
	prev := eng.Preview("en", env)
	snapAfter, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot after %s: %v", cmdType, err)
	}
	if !bytes.Equal(snapBefore, snapAfter) {
		t.Fatalf("Preview(%s) mutated world state or RNG", cmdType)
	}
	if !prev.Valid {
		t.Fatalf("Preview(%s) invalid: %s", cmdType, prev.ErrorText)
	}
	plan, err := eng.Apply(env)
	if err != nil {
		t.Fatalf("Apply(%s): %v", cmdType, err)
	}
	return plan
}

func v0200StepTicks(t *testing.T, eng *sim.Engine, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawCh, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID,
			})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCh})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawCh, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
				InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID,
			})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCh})
		}
	}
}

func TestV0200CareersTracksPreferredSpecsMedicineSplitAndProHobbies(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       20,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   12_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if len(eng.Bundle.Faculties) != 19 || len(eng.Bundle.Careers) != 241 {
		t.Fatalf("expected 19 faculties and 241 careers, got fac=%d car=%d", len(eng.Bundle.Faculties), len(eng.Bundle.Careers))
	}
	if got := len(modern.CanonicalCareerTracks()); got != 25 {
		t.Fatalf("expected 25 canonical career tracks, got %d", got)
	}
	if got := len(modern.AllHobbyDisciplines()); got != 35 {
		t.Fatalf("expected 35 canonical hobby disciplines, got %d", got)
	}

	// 1. Hospitality faculty (19th) enrollment & real PreferredSpecs specialization matching.
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{
		Kind: "degree", DegreeTier: modern.DegreeBachelors, MajorID: "hospitality_culinary", SpecializationID: "culinary_arts",
	})
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.EnrolledMajor != "hospitality_culinary" || pc.EnrolledSpecialization != "culinary_arts" {
		t.Fatalf("expected hospitality_culinary/culinary_arts enrollment, got major=%q spec=%q", pc.EnrolledMajor, pc.EnrolledSpecialization)
	}
	chefDef := eng.Bundle.Careers["executive_chef"]
	gmDef := eng.Bundle.Careers["hotel_general_manager"]
	degCul := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "hospitality_culinary", SpecializationID: "culinary_arts"}}
	degHot := []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "hospitality_culinary", SpecializationID: "hotel_tourism"}}
	if mm := modern.EvaluateCareerMajorMatch(chefDef, degCul, nil, "USA", false); math.Abs(mm.SpecBonusDelta-0.05) > 1e-9 {
		t.Fatalf("expected +0.05 PreferredSpecs match for executive_chef + culinary_arts, got %+v", mm)
	}
	if mm := modern.EvaluateCareerMajorMatch(chefDef, degHot, nil, "USA", false); mm.SpecBonusDelta != 0 {
		t.Fatalf("expected 0 SpecBonusDelta for executive_chef + hotel_tourism, got %+v", mm)
	}
	if mm := modern.EvaluateCareerMajorMatch(gmDef, degHot, nil, "USA", false); math.Abs(mm.SpecBonusDelta-0.05) > 1e-9 {
		t.Fatalf("expected +0.05 PreferredSpecs match for hotel_general_manager + hotel_tourism, got %+v", mm)
	}
	// Clear active enrollment for subsequent career/hobby steps.
	pc.EnrolledDegree = ""
	pc.EnrolledMajor = ""
	pc.EnrolledSpecialization = ""
	pc.DegreeMonthsLeft = 0
	pc.EarnedDegrees = []modern.EarnedDegree{
		{Tier: modern.DegreeMasters, MajorID: "pharmacy_nursing", SpecializationID: "clinical_nursing", CountryISO3: "USA"},
	}
	pc.Degrees = []string{modern.DegreeBachelors, modern.DegreeMasters}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// 2. Real-TrackID IsEquityEligibleRole verification on loaded YAML definitions.
	for _, excluded := range []string{"commissioned_officer", "criminal_detective", "esports_world_finalist", "nurse_practitioner"} {
		cdef, ok := eng.Bundle.Careers[excluded]
		if !ok {
			t.Fatalf("missing career %q", excluded)
		}
		if modern.IsEquityEligibleRole(cdef) {
			t.Fatalf("expected IsEquityEligibleRole(%s) == false (track=%s rung=%d)", excluded, cdef.TrackID, cdef.Rung)
		}
	}
	for _, eligible := range []string{"site_reliability_engineer", "hotel_general_manager", "behavioral_health_director", "grid_chief_engineer"} {
		cdef, ok := eng.Bundle.Careers[eligible]
		if !ok {
			t.Fatalf("missing career %q", eligible)
		}
		if !modern.IsEquityEligibleRole(cdef) {
			t.Fatalf("expected IsEquityEligibleRole(%s) == true (track=%s rung=%d)", eligible, cdef.TrackID, cdef.Rung)
		}
	}

	// 3. Split medicine ladder links + real annual promotion senior_clinical_nurse -> nurse_practitioner.
	wantLinks := map[string]string{
		"senior_clinical_nurse":        "nurse_practitioner",
		"nurse_practitioner":           "director_of_nursing",
		"licensed_pharmacist":          "pharmacy_director",
		"dental_surgeon":               "dental_practice_director",
		"clinical_psychologist":        "senior_clinical_psychologist",
		"senior_clinical_psychologist": "behavioral_health_director",
		"senior_grid_engineer":         "grid_chief_engineer",
		"energy_operations_director":   "vp_energy_transition",
		"regional_ops_vp":              "chief_commercial_officer",
	}
	for fromID, toID := range wantLinks {
		if got := eng.Bundle.Careers[fromID].NextCareerID; got != toID {
			t.Fatalf("career %q NextCareerID = %q, want %q", fromID, got, toID)
		}
	}

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "allied_health_license"})
	hasAlliedLic := func() bool {
		for _, it := range eng.QueryCredentials("en", false).OwnedCredentials {
			if it.DefID == "allied_health_license" {
				return true
			}
		}
		return false
	}
	for attempt := 0; attempt < 8 && !hasAlliedLic(); attempt++ {
		pcLic, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcLic.LicenseRetakeCooldown = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcLic)
		v0200StepTicks(t, eng, 1)
		rawLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "allied_health_license"})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLic})
	}
	if !hasAlliedLic() {
		t.Fatal("expected allied_health_license exam to pass within 8 attempts")
	}
	var healthFirmID, defenseFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm)
		if !okF {
			continue
		}
		if fc.SectorID == "healthcare" && healthFirmID == 0 {
			healthFirmID = fid
		}
		if fc.SectorID == "defense" && defenseFirmID == 0 {
			defenseFirmID = fid
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmID, CareerDefID: "senior_clinical_nurse", SectorID: "healthcare", TrackID: "allied_health",
		Rung: 2, TenureMonths: 23, CumulativeMNCMonths: 24, Performance: 98, MonthlySalary: 520_000, Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: ws.ActiveActorID, To: healthFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
	var carRN modern.CareerComponent
	for attempt := 0; attempt < 8; attempt++ {
		v0200StepTicks(t, eng, 1)
		carRN, _, _ = kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
		if carRN.CareerDefID == "nurse_practitioner" {
			break
		}
		carRN.TenureMonths += 11
		carRN.Performance = 98
		_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, carRN)
	}
	if carRN.CareerDefID != "nurse_practitioner" {
		t.Fatalf("expected split medicine promotion to nurse_practitioner, got %q", carRN.CareerDefID)
	}

	// 4. 12m military tenure grants TagVeteranService automatically + universal BRA veteran bonus.
	delete(actor.Tags, modern.TagVeteranService)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: defenseFirmID, CareerDefID: "enlisted_specialist", SectorID: "defense", TrackID: "military",
		Rung: 1, TenureMonths: 11, Performance: 75, MonthlySalary: 350_000, Currency: "usd",
	})
	v0200StepTicks(t, eng, 1)
	if !actor.Tags[modern.TagVeteranService] {
		t.Fatal("expected 12m military career tenure to grant TagVeteranService")
	}
	if b := modern.VeteranInterviewBonus(map[string]bool{modern.TagVeteranService: true}, "BRA", "military"); math.Abs(b-0.10) > 1e-9 {
		t.Fatalf("expected +0.10 military veteran bonus in BRA, got %v", b)
	}
	if b := modern.VeteranInterviewBonus(map[string]bool{modern.TagVeteranService: true}, "BRA", "public_safety"); math.Abs(b-0.06) > 1e-9 {
		t.Fatalf("expected +0.06 public_safety veteran bonus in BRA, got %v", b)
	}
}

func TestV0200EsportsAgingCutOSSAndAll79NewRURolesRumorph(t *testing.T) {
	t.Parallel()

	// 1. Age-16 Pro Esports rookie unlock + laptop/kitchen hobby starts + Age-29 senescence aging cut & Life Book beat.
	eng, err := sim.NewPlayableModernEngine(20002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       16,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   6_000_000,
		StartingEducation: 45,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)

	v0200CheckPreviewParityAndApply(t, eng, sim.CmdBuyItem, sim.BuyItemPayload{ItemDefID: "used_laptop"})
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyEsports})
	hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	for i := range hob.Hobbies {
		if hob.Hobbies[i].Discipline == modern.HobbyEsports {
			hob.Hobbies[i].Skill = 88
			hob.Hobbies[i].Tier = modern.HobbyTierCompetitive
			hob.Hobbies[i].PeakTier = modern.HobbyTierCompetitive
		}
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)

	rawEsports, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "esports_rookie"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawEsports}); !prev.Valid {
		t.Fatalf("expected age-16 esports_rookie preview valid with esports 88, got %q", prev.ErrorText)
	}
	rawOffice, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "line_cook_barista"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawOffice}); prev.Valid {
		t.Fatal("expected age-16 regular role line_cook_barista rejected")
	}

	// Verify culinary & filmmaking_streaming hobbies + OSS tech pro-hobby gates.
	v0200StepTicks(t, eng, 3)
	v0200CheckPreviewParityAndApply(t, eng, sim.CmdStartHobby, sim.StartHobbyPayload{Discipline: modern.HobbyCulinary})
	hob, _, _ = kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
	for i := range hob.Hobbies {
		if hob.Hobbies[i].Discipline == modern.HobbyCulinary {
			hob.Hobbies[i].Skill = 72
		}
	}
	hob.Hobbies = modern.UpsertHobby(hob.Hobbies, modern.HobbyRecord{
		Discipline: modern.HobbyFilmmaking, Domain: modern.HobbyDomainArts,
		Tier: modern.HobbyTierCasual, Skill: 68, Active: false, BandwidthCost: 6,
	})
	hob.Hobbies = modern.UpsertHobby(hob.Hobbies, modern.HobbyRecord{
		Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech,
		Tier: modern.HobbyTierCompetitive, Skill: 95, Active: false, BandwidthCost: 12,
	})
	hob.PublishedWorks = 2
	hob.CompetitionMedals = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)
	if !modern.HasCulinaryHobbySynergy(&hob) || !modern.HasFilmmakingHobbySynergy(&hob) {
		t.Fatal("expected active culinary & archived filmmaking synergies >= 65")
	}
	if b := modern.HobbyCareerExtraCredBonus(&hob, eng.Bundle.Careers["executive_chef"]); math.Abs(b-0.10) > 1e-9 {
		t.Fatalf("expected +0.10 culinary hiring bonus, got %v", b)
	}
	if b := modern.HobbyCareerExtraCredBonus(&hob, eng.Bundle.Careers["film_showrunner"]); math.Abs(b-0.08) > 1e-9 {
		t.Fatalf("expected +0.08 filmmaking media bonus, got %v", b)
	}
	if ok, rsn := modern.MeetsHobbyCareerGate("bug_bounty_specialist", 22, 20, 10, false, false, 0, &hob); !ok {
		t.Fatalf("expected bug_bounty_specialist unlocked, got %q", rsn)
	}
	if ok, rsn := modern.MeetsHobbyCareerGate("indie_tech_fellow", 22, 62, 10, false, false, 0, &hob); !ok {
		t.Fatalf("expected indie_tech_fellow unlocked, got %q", rsn)
	}

	// Simulate esports senescence drag at 28 and mandatory retirement cut at 29 -> chronicle + LifeBook beat.
	var consumerFirmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](ws.Entities.Get(fid), eng.Components, modern.CompFirm); okF && fc.SectorID == "consumer" {
			consumerFirmID = fid
			break
		}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 36
	pc.BirthTick = ws.Clock.Tick - 36*12
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: consumerFirmID, CareerDefID: "esports_world_finalist", SectorID: "consumer", TrackID: "esports",
		Rung: 3, Performance: 80, MonthlySalary: 900_000, Currency: "usd",
	})
	ws.Graph.Add(kernel.Relation{From: ws.ActiveActorID, To: consumerFirmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
	v0200StepTicks(t, eng, 1)

	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](actor, eng.Components, modern.CompCareer)
	if carAfter.EmployerID != 0 {
		t.Fatalf("expected age-29 esports aging cut to clear EmployerID, got %d", carAfter.EmployerID)
	}
	foundChron := false
	for _, ev := range ws.Chronicle {
		if ev.Text.Key == "modern.chron.esports_aging_cut" {
			foundChron = true
			break
		}
	}
	if !foundChron {
		t.Fatal("expected modern.chron.esports_aging_cut in WorldState.Chronicle")
	}
	for _, lang := range []string{"en", "ru"} {
		book := eng.QueryLifeBook(lang)
		if len(book.Chapters) == 0 {
			t.Fatalf("[%s] expected non-empty LifeBook chapters", lang)
		}
		for _, ch := range book.Chapters {
			for _, p := range ch.Paragraphs {
				if strings.Contains(p.Text, "{{") || strings.Contains(p.Text, "esports_aging_cut") {
					t.Fatalf("[%s] unresolved template or raw key in memoir paragraph: %q", lang, p.Text)
				}
			}
		}
	}

	// 2. Full 6-case rumorph declension audit across all 79 new v0.20.0 RU career titles.
	newRoleIDs := []string{
		"nurse_practitioner", "director_of_nursing", "pharmacy_director", "dental_practice_director",
		"senior_clinical_psychologist", "behavioral_health_director",
		"deck_cadet", "ship_navigation_officer", "merchant_marine_captain",
		"rail_operations_dispatcher", "air_traffic_controller", "senior_atc_supervisor", "national_transit_director",
		"security_analyst", "security_architect", "chief_info_security_officer",
		"data_analyst", "data_scientist", "ml_engineer", "ai_research_lead",
		"ux_product_designer", "product_manager", "principal_product_designer",
		"site_reliability_engineer", "cloud_platform_architect",
		"staff_accountant", "senior_cpa_auditor", "cpa_audit_partner",
		"business_analyst_consultant", "management_consultant", "consulting_partner",
		"leasing_coordinator", "civic_policy_coordinator", "defense_systems_tech", "aerospace_systems_director",
		"grid_chief_engineer", "vp_energy_transition", "chief_commercial_officer",
		"line_cook_barista", "sous_chef", "executive_chef", "hotel_front_desk_lead",
		"event_operations_manager", "hotel_general_manager", "hospitality_group_vp",
		"apprentice_tradesperson", "licensed_electrician", "cnc_machinist", "master_tradesperson",
		"industrial_plant_superintendent", "construction_site_director",
		"junior_reporter", "journalist_correspondent", "video_broadcast_producer",
		"senior_managing_editor", "film_showrunner", "chief_media_officer",
		"paramedic_responder", "firefighter_rescue", "police_patrol_officer",
		"criminal_detective", "emergency_battalion_chief", "police_commissioner",
		"enlisted_specialist", "non_commissioned_officer", "commissioned_officer", "senior_command_officer",
		"farm_operations_tech", "precision_agronomist", "environmental_engineer", "biotech_crop_scientist", "agritech_director",
		"esports_rookie", "esports_pro_starter", "esports_world_finalist", "esports_hall_of_famer",
		"open_source_maintainer", "bug_bounty_specialist", "indie_tech_fellow",
	}
	if len(newRoleIDs) != 79 {
		t.Fatalf("expected 79 new role IDs in list, got %d", len(newRoleIDs))
	}
	sort.Strings(newRoleIDs)
	morph := rumorph.New()
	allTracks := modern.CanonicalCareerTracks()
	cases := []uint8{rumorph.CaseNom, rumorph.CaseGen, rumorph.CaseDat, rumorph.CaseAcc, rumorph.CaseIns, rumorph.CasePre}
	for _, cid := range newRoleIDs {
		cdef, ok := eng.Bundle.Careers[cid]
		if !ok {
			t.Fatalf("missing v0.20.0 career %q in loaded bundle", cid)
		}
		if !slices.Contains(allTracks, cdef.TrackID) {
			t.Fatalf("career %q uses unknown track %q", cid, cdef.TrackID)
		}
		ruTitle := eng.Bundle.Catalog.Render("ru", cdef.NameKey, nil, nil)
		if ruTitle == "" || ruTitle == cdef.NameKey || !utf8.ValidString(ruTitle) {
			t.Fatalf("invalid RU title for %s: %q", cid, ruTitle)
		}
		for _, g := range []uint8{rumorph.GenderMasc, rumorph.GenderFem} {
			genOut := morph.Inflect(ruTitle, rumorph.CaseGen, g, rumorph.ClassRole, "", "", true)
			insOut := morph.Inflect(ruTitle, rumorph.CaseIns, g, rumorph.ClassRole, "", "", true)
			if genOut == ruTitle || insOut == ruTitle {
				t.Errorf("RU role %q (%s) gender=%d failed to inflect: Gen=%q Ins=%q", ruTitle, cid, g, genOut, insOut)
			}
			for _, c := range cases {
				out := morph.Inflect(ruTitle, c, g, rumorph.ClassRole, "", "", true)
				if out == "" || !utf8.ValidString(out) {
					t.Errorf("empty/invalid UTF-8 inflection for %q (case=%d g=%d): %q", ruTitle, c, g, out)
				}
			}
		}
	}
}

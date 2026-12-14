package modern_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestSampleIdentityAndOrientationGates(t *testing.T) {
	t.Parallel()

	rng := kernel.NewRNG(12345, 1)
	maleCount, femaleCount := 0, 0
	orients := make(map[string]int)
	for i := 0; i < 400; i++ {
		sex, gender, orient := modern.SampleIdentity(rng)
		if sex == modern.BioSexMale {
			maleCount++
			if gender != modern.GenderMan {
				t.Fatalf("expected male->man, got %q", gender)
			}
		} else {
			femaleCount++
			if gender != modern.GenderWoman {
				t.Fatalf("expected female->woman, got %q", gender)
			}
		}
		orients[orient]++
	}
	if maleCount == 0 || femaleCount == 0 {
		t.Fatalf("expected balanced birth sex counts, got M=%d F=%d", maleCount, femaleCount)
	}
	if orients[modern.OrientHetero] < 300 {
		t.Fatalf("expected dominant heteroromantic weight, got %+v", orients)
	}

	pc := modern.PersonComponent{FullNameEN: "Legacy"}
	if !modern.EnsurePersonIdentity(999, 77, &pc) {
		t.Fatal("expected EnsurePersonIdentity to populate unset identity")
	}
	if modern.EnsurePersonIdentity(999, 77, &pc) {
		t.Fatal("expected second EnsurePersonIdentity call to be a no-op")
	}
	pcNB := modern.PersonComponent{BiologicalSex: modern.BioSexFemale}
	_ = modern.EnsurePersonIdentity(999, 78, &pcNB)
	if pcNB.GenderIdentity != modern.GenderWoman {
		t.Fatalf("expected female fallback gender woman, got %q", pcNB.GenderIdentity)
	}

	manHetero := modern.PersonComponent{GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero}
	womanHetero := modern.PersonComponent{GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero}
	manHomo := modern.PersonComponent{GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo}
	manBi := modern.PersonComponent{GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientBi}
	womanAro := modern.PersonComponent{GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientAro}
	nonBin := modern.PersonComponent{GenderIdentity: modern.GenderNonBinary, RomanticOrientation: modern.OrientBi}

	if !modern.AreRomanticallyCompatible(manHetero, womanHetero) {
		t.Fatal("expected hetero man and woman compatible")
	}
	if modern.AreRomanticallyCompatible(manHetero, manHomo) {
		t.Fatal("expected hetero man and homo man incompatible")
	}
	if !modern.AreRomanticallyCompatible(manBi, manHomo) {
		t.Fatal("expected bi man and homo man compatible")
	}
	if modern.AreRomanticallyCompatible(manHetero, womanAro) {
		t.Fatal("expected aromantic person incompatible for romance")
	}
	if !modern.AreRomanticallyCompatible(manBi, nonBin) {
		t.Fatal("expected bi and non-binary compatible")
	}
	pref := modern.PreferredTargetGender(kernel.NewRNG(7, 1), womanHetero)
	if pref != modern.GenderMan {
		t.Fatalf("expected hetero woman preferred gender man, got %q", pref)
	}
	if pHomo := modern.PreferredTargetGender(kernel.NewRNG(7, 1), manHomo); pHomo != modern.GenderMan {
		t.Fatalf("expected homo man preferred gender man, got %q", pHomo)
	}
}

func TestCompatibility6FactorsAndOdds(t *testing.T) {
	t.Parallel()

	baseA := modern.PersonComponent{
		AgeYears:            26,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		LifestyleTier:       modern.LifestyleModest,
		Traits:              []string{"curious", "empathetic"},
		Innate:              modern.InnateAttributes{Charisma: 14},
	}
	baseB := modern.PersonComponent{
		AgeYears:            25,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
		LifestyleTier:       modern.LifestyleModest,
		Traits:              []string{"curious", "practical"},
		Innate:              modern.InnateAttributes{Charisma: 12},
	}
	hobA := modern.HobbiesComponent{Hobbies: []modern.HobbyRecord{
		{Discipline: modern.HobbyTennis, Domain: modern.HobbyDomainSports, Active: true},
		{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Active: true},
	}}
	hobB := modern.HobbiesComponent{Hobbies: []modern.HobbyRecord{
		{Discipline: modern.HobbyTennis, Domain: modern.HobbyDomainSports, Active: true},
		{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Active: true},
	}}

	hi := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: 42, ActorID: 10, TargetID: 20,
		Actor: baseA, Target: baseB,
		ActorHobbies: hobA, TargetHobbies: hobB,
		ActorIntent: modern.DatingIntentLongTerm, TargetIntent: modern.DatingIntentLongTerm,
	})
	if !hi.Eligible || hi.Score < 75 || (hi.Tier != "strong" && hi.Tier != "magnetic") {
		t.Fatalf("expected strong/magnetic shared-hobby compatibility, got %+v", hi)
	}

	clashB := baseB
	clashB.AgeYears = 48
	clashB.LifestyleTier = modern.LifestyleLuxury
	clashB.Traits = []string{"practical", "calculating"}
	baseA.Traits = append(baseA.Traits, "frugal")
	lo := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: 42, ActorID: 10, TargetID: 21,
		Actor: baseA, Target: clashB,
		ActorIntent: modern.DatingIntentMarriage, TargetIntent: modern.DatingIntentCasual,
	})
	if !lo.Eligible || lo.Score >= hi.Score {
		t.Fatalf("expected clashing age/lifestyle/intent compatibility < hi (%v vs %v)", lo.Score, hi.Score)
	}

	incompat := baseB
	incompat.RomanticOrientation = modern.OrientAro
	incompRes := modern.ComputeCompatibility(modern.CompatibilityInput{Seed: 42, ActorID: 10, TargetID: 22, Actor: baseA, Target: incompat})
	if incompRes.Eligible || incompRes.Score != 0 {
		t.Fatalf("expected aromantic target ineligible, got %+v", incompRes)
	}

	// Fallback sector/major +8 bonus when neither has hobbies.
	secRes := modern.ComputeCompatibility(modern.CompatibilityInput{
		Seed: 42, ActorID: 10, TargetID: 20,
		Actor: baseA, Target: baseB,
		ActorCareer:  modern.CareerComponent{SectorID: "tech"},
		TargetCareer: modern.CareerComponent{SectorID: "tech"},
	})
	hasSectorFactor := false
	for _, f := range secRes.Factors {
		if f.Key == "sector_major" && f.Delta == 8 {
			hasSectorFactor = true
		}
	}
	if !hasSectorFactor {
		t.Fatalf("expected sector_major +8 fallback factor, got %+v", secRes.Factors)
	}

	// Logistic courtship and ghosting odds sanity.
	ask := modern.ComputeAskOutOdds(80, 60, 0.05, 10, modern.DatingBioExaggerated, true)
	excl := modern.ComputeExclusiveOdds(75, 65, 65, 0.04, 10)
	prop := modern.ComputeProposeOdds(78, 82, 80, 0.04, true)
	rek := modern.ComputeRekindleOdds(70, 55, 0.03)
	ghostLow := modern.ComputeDatingGhostOdds(modern.DatingPlatformSerious, 78, true, modern.DatingBioAuthentic, true)
	ghostHigh := modern.ComputeDatingGhostOdds(modern.DatingPlatformCasual, 32, false, modern.DatingBioExaggerated, false)
	if ask.FinalOdds <= 0 || excl.FinalOdds <= 0 || prop.FinalOdds <= 0 || rek.FinalOdds <= 0 || ghostLow.FinalOdds >= ghostHigh.FinalOdds {
		t.Fatalf("unexpected courtship/ghosting odds: ask=%v excl=%v prop=%v rek=%v gLo=%v gHi=%v",
			ask.FinalOdds, excl.FinalOdds, prop.FinalOdds, rek.FinalOdds, ghostLow.FinalOdds, ghostHigh.FinalOdds)
	}

	// Passive stress buffers per stage.
	for _, tc := range []struct {
		stage  string
		strain float64
		wantM  float64
	}{
		{modern.StageDating, 0, 0.15},
		{modern.StageExclusive, 0, 0.30},
		{modern.StageCohabiting, 0, 0.45},
		{modern.StageEngaged, 0, 0.50},
		{modern.StageMarried, 10, 0.60},
		{modern.StageMarried, 40, 0.0},
	} {
		_, mainEff := modern.RomanticPassiveStressContribution(tc.stage, tc.strain)
		if mainEff != tc.wantM {
			t.Fatalf("stage %s strain %.0f: got main %v, want %v", tc.stage, tc.strain, mainEff, tc.wantM)
		}
	}
}

func TestRelationTagsCategoriesAndNormalize(t *testing.T) {
	t.Parallel()

	cfg := modern.DatingProfileConfig{MinAge: 12, MaxAge: 15}
	modern.NormalizeDatingProfile(&cfg, 25)
	if cfg.PlatformStyle != modern.DatingPlatformSerious || cfg.MinAge != 18 || cfg.MaxAge != 18 {
		t.Fatalf("unexpected normalized dating profile: %+v", cfg)
	}
	cfgDef := modern.DatingProfileConfig{}
	modern.NormalizeDatingProfile(&cfgDef, 30)
	if cfgDef.MinAge != 24 || cfgDef.MaxAge != 36 || cfgDef.SearchRadius != modern.DatingRadiusLocal {
		t.Fatalf("unexpected default dating profile bracket: %+v", cfgDef)
	}
	cfgHi := modern.DatingProfileConfig{MinAge: 95, MaxAge: 110, PlatformStyle: modern.DatingPlatformCasual, Intent: modern.DatingIntentMarriage, SearchRadius: modern.DatingRadiusCrossBorder, BioPresentation: modern.DatingBioPolished}
	modern.NormalizeDatingProfile(&cfgHi, 16)
	if cfgHi.MinAge != 80 || cfgHi.MaxAge != 85 {
		t.Fatalf("unexpected clamped high bracket: %+v", cfgHi)
	}

	rel := &kernel.Relation{From: 1, To: 2, Kind: kernel.RelAcquaintance}
	modern.SetRelationStage(rel, modern.StageDating, 14)
	modern.SetRelationTag(rel, "origin:hobby")
	modern.SetRelationTag(rel, "origin:hobby")
	modern.SetRelationTag(rel, "intent:long_term")
	if got := modern.RelationStage(rel); got != modern.StageDating || len(rel.Tags) != 3 {
		t.Fatalf("unexpected stage/tags: stage=%q tags=%+v", got, rel.Tags)
	}
	if orig := modern.RelationOrigin(rel); orig != modern.OriginHobby {
		t.Fatalf("expected RelationOrigin hobby, got %q", orig)
	}
	if intnt := modern.RelationIntent(rel); intnt != modern.DatingIntentLongTerm {
		t.Fatalf("expected RelationIntent long_term, got %q", intnt)
	}
	if cat := modern.ClassifyContactCategory(rel, true); cat != modern.ContactCatPartnerDating {
		t.Fatalf("expected partner_dating category for dating stage, got %q", cat)
	}
	if catDead := modern.ClassifyContactCategory(rel, false); catDead != modern.ContactCatMemorial {
		t.Fatalf("expected memorial category for dead contact, got %q", catDead)
	}
	modern.RemoveRelationTag(rel, "stage:dating")
	rel.Kind = kernel.RelAcquaintance
	if catHobby := modern.ClassifyContactCategory(rel, true); catHobby != modern.ContactCatUsefulHobby {
		t.Fatalf("expected useful_hobby for origin:hobby acquaintance, got %q", catHobby)
	}
	relFriendHobby := &kernel.Relation{Kind: kernel.RelFriend, Tags: []string{"hobby_tech"}}
	if catFH := modern.ClassifyContactCategory(relFriendHobby, true); catFH != modern.ContactCatUsefulHobby {
		t.Fatalf("expected useful_hobby for hobby_tech friend, got %q", catFH)
	}
	if origFH := modern.RelationOrigin(relFriendHobby); origFH != modern.OriginHobby {
		t.Fatalf("expected hobby_ tag origin fallback hobby, got %q", origFH)
	}
	relPlainFriend := &kernel.Relation{Kind: kernel.RelFriend}
	if catPF := modern.ClassifyContactCategory(relPlainFriend, true); catPF != modern.ContactCatFriends {
		t.Fatalf("expected friends category, got %q", catPF)
	}
	if stPlain := modern.RelationStage(relPlainFriend); stPlain != modern.StageAcquaintance {
		t.Fatalf("expected StageAcquaintance default, got %q", stPlain)
	}
	relBoss := &kernel.Relation{Kind: kernel.RelBoss}
	if catWork := modern.ClassifyContactCategory(relBoss, true); catWork != modern.ContactCatWorkBoss {
		t.Fatalf("expected work_boss for RelBoss, got %q", catWork)
	}
	relMom := &kernel.Relation{Kind: kernel.RelParent}
	if catFam := modern.ClassifyContactCategory(relMom, true); catFam != modern.ContactCatFamily {
		t.Fatalf("expected family for RelParent, got %q", catFam)
	}
	if !modern.IsBloodRelativeKind(kernel.RelSibling) || !modern.IsExclusiveOrMarriedStage(modern.StageEngaged) {
		t.Fatal("expected blood relative and exclusive/engaged helpers true")
	}

	// Verify HasActiveExclusiveOrMarried and HasSharedHousingPartner on a minimal WorldState.
	reg := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(reg); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(1, kernel.CalendarDef{TicksPerYear: 12}, []kernel.ResourceDef{{ID: "usd"}}, 1, 2, 3)
	a := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	b := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(b, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 28, ResidenceCityID: 99})
	ePartner := ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelPartner, Symmetric: true, Tags: []string{modern.StageCohabiting}})
	if ok, pid := modern.HasActiveExclusiveOrMarried(ws, a.ID); !ok || pid != b.ID {
		t.Fatalf("expected active exclusive/cohabiting partner %d, got ok=%v pid=%d", b.ID, ok, pid)
	}
	if !modern.HasSharedHousingPartner(ws, reg, a.ID, 99) {
		t.Fatal("expected shared housing true for same-city cohabiting partner")
	}
	if modern.HasSharedHousingPartner(ws, reg, a.ID, 100) {
		t.Fatal("expected shared housing false for different city")
	}
	ws.Graph.Remove(ePartner.ID)
	ws.Graph.Add(kernel.Relation{From: a.ID, To: b.ID, Kind: kernel.RelSpouse, Symmetric: true, Tags: []string{modern.StageMarried}})
	if ok, pid := modern.HasActiveExclusiveOrMarried(ws, a.ID); !ok || pid != b.ID {
		t.Fatalf("expected active spouse %d, got ok=%v pid=%d", b.ID, ok, pid)
	}
	if !modern.HasSharedHousingPartner(ws, reg, a.ID, 99) {
		t.Fatal("expected shared housing true for same-city married spouse")
	}
}

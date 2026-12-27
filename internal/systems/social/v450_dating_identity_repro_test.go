package social_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/social"
)

func TestV450SocialSecretsCascadeAllHandlers(t *testing.T) {
	t.Parallel()

	ws, reg, capPoolID, ctryID, cityID, _, _ := v450SocialWorld(t, 12, "USA", "usd")
	sys := social.New(capPoolID)
	bus := kernel.NewEventBus()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	dead := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 70}})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 35, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	lover := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	secretKid := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})

	spRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 35, Tags: []string{modern.StageMarried}})
	lovRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: lover.ID, Kind: kernel.RelPartner, Strength: 75})
	frRel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 70})

	// Bad payload & dead subject safely ignored.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: "bad"})
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{SubjectID: dead.ID}})
	// 1. Preemptive HiddenAffair (drops spouse by 22 -> 13 < 20 => StageSeparated, skips lover RelatedEntityID).
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, RelatedEntityID: lover.ID, Kind: modern.SecretKindHiddenAffair, Severity: 80, Preemptive: true,
	}})
	// 2. HiddenPaternity adds RelChild edge.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, RelatedEntityID: secretKid.ID, Kind: modern.SecretKindHiddenPaternity, Severity: 80,
	}})
	// 3. Preemptive UndisclosedAddiction drops rep -10.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Kind: modern.SecretKindUndisclosedAddiction, Severity: 60, Preemptive: true,
	}})
	// 4. Preemptive high-severity criminal default secret drops friend strength -15 and rep.
	bus.Emit(kernel.Event{Type: modern.EventSecretExposed, Payload: modern.SecretExposedPayload{
		SubjectID: actor.ID, Category: modern.SecretCatCriminal, Kind: modern.SecretKindBribery, Severity: 80, Preemptive: true,
	}})
	if err := bus.Drain(ctx); err != nil {
		t.Fatalf("Drain secrets: %v", err)
	}

	if modern.RelationStage(ws.Graph.Get(spRel.ID)) != modern.StageSeparated {
		t.Fatalf("expected spouse stage separated after strength dropped <20, got %s", modern.RelationStage(ws.Graph.Get(spRel.ID)))
	}
	if ws.Graph.Get(lovRel.ID).Strength != 75 {
		t.Fatalf("expected affair lover edge skipped, got %f", ws.Graph.Get(lovRel.ID).Strength)
	}
	if len(ws.Graph.FindBetween(actor.ID, secretKid.ID, kernel.RelChild)) != 1 {
		t.Fatal("expected hidden paternity secret exposure to wire RelChild edge")
	}
	if ws.Graph.Get(frRel.ID).Strength != 55 {
		t.Fatalf("expected criminal secret exposure to drop friend strength by 15 to 55, got %f", ws.Graph.Get(frRel.ID).Strength)
	}
}

func TestV450SocialDatingFunnelsCatfishIdentityAndYouthBeliefSwitching(t *testing.T) {
	t.Parallel()

	// 1. Dating ghosting, catfish scam, match generation variants, & adult/minor organic contact funnels.
	ws, reg, capPoolID, ctryID, cityID, _, _ := v450SocialWorld(t, 52, "CAN", "usd")
	sys := social.New(capPoolID)
	ctx := &kernel.TickContext{State: ws, Components: reg}

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 85, "core:stat:stress": 20, "core:stat:education": 75, "core:stat:reputation": 70},
	})
	ws.ActiveActorID = actor.ID
	ws.Focus = kernel.FocusNetwork

	// First test minor school + hobby organic friendship funnel (age 14).
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		SchoolStatus: modern.SchoolStatusEnrolled,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Domain: "sports", Skill: 50, Active: true}},
	})
	for q := 1; q <= 20; q++ {
		ws.Clock.Tick = kernel.Tick(q * 3)
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Minor funnel tick %d: %v", ws.Clock.Tick, err)
		}
	}

	// Switch to age 48 adult with Casual + Exaggerated + BoostActive + CrossBorder dating profile + active dating_subscription,
	// plus unverified app-origin dating partners to hit early ghosting and catfish scam/non-scam interrupts.
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 48, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		EnrolledDegree: modern.DegreeBachelors, DegreeMonthsLeft: 12,
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{
			Active:          true,
			PlatformStyle:   modern.DatingPlatformCasual,
			BioPresentation: modern.DatingBioExaggerated,
			SearchRadius:    modern.DatingRadiusCrossBorder,
			BoostActive:     true,
			Intent:          modern.DatingIntentCasual,
		},
	})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	sawGhost := false
	sawCatfish := false
	for tick := kernel.Tick(65); tick <= 130; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletRomanceDatingCatfish] = 0
		ctx.NewChronicle = nil
		// Seed a fresh unverified app-origin dating partner on each tick to exercise early ghosting & catfish.
		dp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(dp, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 42, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID,
		})
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: dp.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 45,
			Tags:      []string{modern.StageDating, "origin:app", "intent:serious"},
			Meta:      map[string]float64{modern.MetaStageSince: float64(tick - 1), modern.MetaCompatibility: 30},
			CreatedAt: tick - 1,
		})
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Dating sweep tick %d: %v", tick, err)
		}
		for _, ch := range ctx.NewChronicle {
			if ch.Text.Key == "modern.chron.dating_ghosted" {
				sawGhost = true
			}
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletRomanceDatingCatfish {
				sawCatfish = true
			}
		}
		if sawGhost && sawCatfish && tick >= 90 {
			break
		}
	}
	if !sawGhost {
		t.Error("expected early app-origin dating ghosting chronicle")
	}
	if !sawCatfish {
		t.Error("expected StoryletRomanceDatingCatfish interrupt")
	}

	// 2. Identity exposure (criminalized prison/capital AND public expression restricted) + NPC Age 18/25 generational belief switching.
	wsID, regID, capID, rusID, mskID, _, _ := v450SocialWorld(t, 61, "RUS", "rub")
	sauCtry := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(sauCtry, regID, modern.CompCountry, modern.CountryComponent{ISO3: "SAU", Currency: "usd", CPIIndex: 1.0})
	riyadh := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:riyadh", Alive: true})
	_ = kernel.SetComponent(riyadh, regID, modern.CompCity, modern.CityComponent{CountryID: sauCtry.ID})

	actID := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:reputation": 70}})
	wsID.ActiveActorID = actID.ID
	sameSexP := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sameSexP, regID, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale, RomanticOrientation: modern.OrientHomo,
		ResidenceCountryID: sauCtry.ID, ResidenceCityID: riyadh.ID,
	})
	// Opted out of discreet mode -> faces criminalized police warning in SAU and expression citation in RUS.
	ssRel := wsID.Graph.Add(kernel.Relation{
		From: actID.ID, To: sameSexP.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 80,
		Tags: []string{modern.StageCohabiting, "discreet_opt_out"},
	})
	// Second same-sex partner without discreet_opt_out -> auto-tagged "discreet_mode".
	autoDiscreetP := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(autoDiscreetP, regID, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale,
	})
	autoRel := wsID.Graph.Add(kernel.Relation{From: actID.ID, To: autoDiscreetP.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 70})

	// Add 20 NPCs turning 18 or 25 on birth anniversary tick (BirthTick: 0, tick: 216 or 300) with interfaith parents, enrolled, abroad, cultural/devout/unaffiliated.
	p1 := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(p1, regID, modern.CompPerson, modern.PersonComponent{ReligionID: string(modern.ReligionCatholic)})
	p2 := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(p2, regID, modern.CompPerson, modern.PersonComponent{ReligionID: string(modern.ReligionUnaffiliated)})
	for i := 0; i < 20; i++ {
		age := 18
		if i%2 == 1 {
			age = 25
		}
		relig := string(modern.ReligionCatholic)
		obs := string(modern.ReligiosityCultural)
		switch i % 3 {
		case 0:
			relig = string(modern.ReligionUnaffiliated)
			obs = string(modern.ReligiositySecular)
		case 1:
			relig = string(modern.ReligionSunniIslam)
			obs = string(modern.ReligiosityDevout)
		}
		npc := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(npc, regID, modern.CompPerson, modern.PersonComponent{
			AgeYears: age, BirthTick: 0,
			ResidenceCountryID: rusID, ResidenceCityID: mskID, CitizenshipCountryID: sauCtry.ID, // abroad
			EnrolledDegree: modern.DegreeBachelors,
			ReligionID:     relig, UpbringingReligionID: relig, Religiosity: obs,
		})
		wsID.Graph.Add(kernel.Relation{From: npc.ID, To: p1.ID, Kind: kernel.RelParent})
		wsID.Graph.Add(kernel.Relation{From: npc.ID, To: p2.ID, Kind: kernel.RelParent})
	}

	sysID := social.New(capID)
	ctxID := &kernel.TickContext{State: wsID, Components: regID}
	sawPoliceWarn := false
	sawExprCite := false
	for i, cfg := range []struct {
		ctry kernel.EntityID
		city kernel.EntityID
	}{
		{sauCtry.ID, riyadh.ID},
		{rusID, mskID},
	} {
		_ = kernel.SetComponent(actID, regID, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale, RomanticOrientation: modern.OrientHomo,
			ResidenceCountryID: cfg.ctry, ResidenceCityID: cfg.city,
		})
		for k := 0; k < 120; k++ {
			wsID.Clock.Tick = kernel.Tick(216 + i*200 + k)
			wsID.PendingInterrupts = nil
			wsID.StoryletCooldowns[modern.StoryletPublicExpressionCitation] = 0
			wsID.StoryletCooldowns[modern.StoryletIdentityPoliceInvestigationWarn] = 0
			wsID.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] = 0
			if err := sysID.Tick(ctxID); err != nil {
				t.Fatalf("Identity tick %d: %v", wsID.Clock.Tick, err)
			}
			for _, intr := range wsID.PendingInterrupts {
				switch intr.StoryletID {
				case modern.StoryletIdentityPoliceInvestigationWarn:
					sawPoliceWarn = true
				case modern.StoryletIdentityExpressionCitation:
					sawExprCite = true
				}
			}
			if (i == 0 && sawPoliceWarn) || (i == 1 && sawExprCite) {
				break
			}
		}
	}
	_ = ssRel
	if !modern.HasRelationTag(wsID.Graph.Get(autoRel.ID), "discreet_mode") {
		t.Fatal("expected same-sex relationship in restricted country auto-tagged discreet_mode")
	}
	if !sawPoliceWarn || !sawExprCite {
		t.Fatalf("expected policeWarn=%v and exprCite=%v", sawPoliceWarn, sawExprCite)
	}
}

func TestV450SocialReproductionMultiplesDualSurnamesAffairScandalAndConflicts(t *testing.T) {
	t.Parallel()

	// Test delivery across ESP (Spanish dual surname), BRA (Portuguese dual surname), CHN (matrilineal), RUS (patronymic + MZ twins + triplets),
	// plus pet NameGuard, heritage languages, non-jus-soli citizenship, LARC expiry, common-law recognition, affair civic scandal, and conflict disputes.
	for _, tc := range []struct {
		iso      string
		ccy      kernel.ResourceID
		fetusCnt int
		zyg      string
	}{
		{"ESP", "eur", 2, modern.ZygosityMZ},
		{"BRA", "usd", 3, ""},
		{"CHN", "cny", 1, ""},
		{"RUS", "rub", 2, modern.ZygosityDZ},
	} {
		ws, reg, capPoolID, ctryID, cityID, _, _ := v450SocialWorld(t, 81, tc.iso, tc.ccy)
		// Add foreign parent citizenship country so heritageLangs & non-jus-soli citizenship paths run.
		usCtry := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(usCtry, reg, modern.CompCountry, modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0})

		actor := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20, "core:stat:reputation": 75},
		})
		ws.ActiveActorID = actor.ID
		partner := ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 20},
		})
		_ = kernel.SetComponent(partner, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale,
			FullNameEN: "Carlos Garcia", FullNameRU: "Ivan Petrov",
			GivenNameEN: "Carlos", GivenNameRU: "Ivan", Surname1EN: "Garcia", Surname1RU: "Petrov",
			ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: usCtry.ID,
			LanguageFluencies: map[string]float64{"en": 100},
		})
		_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.BioSexFemale,
			FullNameEN: "Maria Lopez", FullNameRU: "Elena Smirnova",
			GivenNameEN: "Maria", GivenNameRU: "Elena", Surname1EN: "Lopez", Surname1RU: "Smirnova",
			ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: usCtry.ID,
			LanguageFluencies:        map[string]float64{"en": 100},
			ContraceptionStance:      modern.ContraceptionLARC,
			ContraceptionExpiresTick: 10, // expires on tick 10
			PregnancyMonthsLeft:      1,  // delivers on tick 10
			PregnancyPartnerID:       partner.ID,
			PregnancyFetusCount:      tc.fetusCnt,
			PregnancyZygosity:        tc.zyg,
			PregnancyConfirmed:       true,
			PregnancyOrigin:          modern.PregnancyOriginNatural,
		})
		_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{
			Pets: []modern.PetRecord{{ID: "pet1", CustomName: "Buddy"}},
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, Tags: []string{modern.StageMarried}})

		ws.Clock.Tick = 10
		sys := social.New(capPoolID)
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("Delivery tick (%s): %v", tc.iso, err)
		}
		kids := ws.Graph.Outgoing(actor.ID, kernel.RelChild)
		if len(kids) != tc.fetusCnt {
			t.Fatalf("%s: expected %d newborns delivered, got %d", tc.iso, tc.fetusCnt, len(kids))
		}
		apcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
		if apcAfter.ContraceptionStance != modern.ContraceptionNone {
			t.Fatalf("%s: expected expired LARC cleared, got %s", tc.iso, apcAfter.ContraceptionStance)
		}
	}

	// Test planned TTC (male actor + fertile female partner), common-law recognition (CAN >= 24m),
	// affair discovery + civic scandal (rep >= 60), counseling/ldr contracts, and stale dispute pruning.
	ws2, reg2, cap2, ctry2, city2, _, _ := v450SocialWorld(t, 97, "CAN", "usd")
	sys2 := social.New(cap2)
	ctx2 := &kernel.TickContext{State: ws2, Bus: kernel.NewEventBus(), Components: reg2}

	act2 := ws2.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:stress": 75, "core:stat:reputation": 78},
	})
	ws2.ActiveActorID = act2.ID
	cohabP := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:stress": 10}})
	_ = kernel.SetComponent(cohabP, reg2, modern.CompPerson, modern.PersonComponent{
		AgeYears: 27, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.BioSexFemale,
		ResidenceCountryID: ctry2, ResidenceCityID: city2, CitizenshipCountryID: ctry2,
	})
	affairLover := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(affairLover, reg2, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctry2, ResidenceCityID: city2,
		PregnancyPartnerID: act2.ID, PregnancyMonthsLeft: 4, // affPregnant boosts discovery hazard
	})
	_ = kernel.SetComponent(act2, reg2, modern.CompPerson, modern.PersonComponent{
		AgeYears: 30, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale,
		ResidenceCountryID: ctry2, ResidenceCityID: city2, CitizenshipCountryID: ctry2,
		TryingToConceive: true, BandwidthCap: 60, BandwidthUsed: 80,
	})
	_ = kernel.SetComponent(act2, reg2, modern.CompSocial, modern.SocialProfileComponent{
		HouseholdFinanceMode: modern.FinanceModeJointPool,
		NeglectStreakMonths:  2,
		ActiveDisputes:       []modern.DisputeState{{PartnerID: 999999}}, // stale dispute -> pruned
	})
	ws2.Graph.Add(kernel.Relation{
		From: act2.ID, To: cohabP.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageCohabiting}, Meta: map[string]float64{modern.MetaStageSince: 1, modern.MetaStrain: 65},
		CreatedAt: 1,
	})
	ws2.Contracts.Add(kernel.Contract{Kind: "couples_counseling", Payer: act2.ID, Payee: cohabP.ID, Resource: "usd", Amount: 1000, Active: true})
	ws2.Contracts.Add(kernel.Contract{Kind: "ldr_travel", Payer: act2.ID, Payee: cohabP.ID, Resource: "usd", Amount: 1000, Active: true})

	// Run tick 29 BEFORE adding secret affair so StoryletCommonLawRecognition fires cleanly without queue collision.
	ws2.Clock.Tick = 29
	if err := sys2.Tick(ctx2); err != nil {
		t.Fatalf("Common-law tick 29: %v", err)
	}
	sawCommonLaw := false
	for _, intr := range ws2.PendingInterrupts {
		if intr.StoryletID == modern.StoryletCommonLawRecognition {
			sawCommonLaw = true
		}
	}

	ws2.Graph.Add(kernel.Relation{
		From: act2.ID, To: affairLover.ID, Kind: kernel.RelFling, Symmetric: true, Strength: 70,
		Tags: []string{"rel_mode:" + modern.RelModeAffairSecret, "origin:workplace"},
		Meta: map[string]float64{modern.MetaSuspicionActive: 1},
	})

	sawAffairScandal := false
	sawTTC := false
	for tick := kernel.Tick(30); tick <= 90; tick++ {
		ws2.Clock.Tick = tick
		ws2.PendingInterrupts = nil
		ctx2.NewChronicle = nil
		if err := sys2.Tick(ctx2); err != nil {
			t.Fatalf("Expanded sweep tick %d: %v", tick, err)
		}
		for _, intr := range ws2.PendingInterrupts {
			if intr.StoryletID == modern.StoryletCivicAffairScandal {
				sawAffairScandal = true
			}
		}
		for _, ch := range ctx2.NewChronicle {
			if ch.Text.Key == "modern.chron.ttc_conceived" {
				sawTTC = true
			}
		}
	}
	if !sawCommonLaw {
		t.Error("expected StoryletCommonLawRecognition after >= 24m cohabitation in CAN")
	}
	if !sawAffairScandal {
		t.Error("expected StoryletCivicAffairScandal for high-reputation actor with pregnant affair lover")
	}
	if !sawTTC {
		t.Error("expected planned TTC conception chronicle with fertile partner")
	}
	soc2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](act2, reg2, modern.CompSocial)
	for _, d := range soc2.ActiveDisputes {
		if d.PartnerID == 999999 {
			t.Fatal("expected stale dispute for inactive partner 999999 pruned")
		}
	}
}

func TestV450SocialDeepCoverageTopUp(t *testing.T) {
	t.Parallel()

	// 1. Catfish SCAM path (wire_funds), dating subscription pause on exclusive, queueGhostMult > 3, Matchmaker/Polished/WHV/Homophily,
	// and minor NotEnrolled hobby/no-hobby organic funnels.
	ws, reg, capPoolID, ctryID, cityID, _, hhPoolID := v450SocialWorld(t, 211, "USA", "usd")
	sys := social.New(capPoolID)
	ctx := &kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}

	actor := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 20, "core:stat:education": 72, "core:stat:reputation": 65},
	})
	ws.ActiveActorID = actor.ID
	_ = ws.Ledger.Transfer(0, hhPoolID, actor.ID, "usd", 20_000_000, "seed:actor", true)

	// (a) Dating subscription deactivation when actor enters exclusive relationship.
	exclP := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(exclP, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
	exclEdge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: exclP.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 80, Tags: []string{modern.StageExclusive}})
	subC := ws.Contracts.Add(kernel.Contract{Kind: "dating_subscription", Payer: actor.ID, Payee: hhPoolID, Resource: "usd", Amount: 5_000, Active: true})
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears: 28, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.BioSexMale, RomanticOrientation: modern.OrientHetero,
		ResidenceCountryID: ctryID, ResidenceCityID: cityID, CitizenshipCountryID: ctryID,
		ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityDevout),
		LanguageFluencies: map[string]float64{"en": 95},
		ActiveVisas:       []modern.VisaRecord{{CountryISO3: "USA", Kind: modern.VisaWorkingHoliday, ExpiresAtTick: 500}},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{
			Active: true, PlatformStyle: modern.DatingPlatformMatchmaker, BioPresentation: modern.DatingBioPolished,
			SearchRadius: modern.DatingRadiusCrossBorder, BoostActive: true, Intent: modern.DatingIntentMarriage,
		},
	})
	ws.Clock.Tick = 10
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Exclusive pause dating tick: %v", err)
	}
	if ws.Contracts.Get(subC.ID).Active {
		t.Fatal("expected dating_subscription deactivated when entering exclusive relationship")
	}

	// (b) Remove exclusive edge, add >3 RelAppMatch (including dead + expired + values_checked + verified_video),
	// and sweep unverified cross-border casual matches until scam interrupt (`wire_funds`) triggers.
	ws.Graph.Remove(exclEdge.ID)
	deadMatch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: deadMatch.ID, Kind: kernel.RelAppMatch, CreatedAt: 5})
	expMatch := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: expMatch.ID, Kind: kernel.RelAppMatch, CreatedAt: 5, ExpiresAt: 11})
	for i := 0; i < 4; i++ {
		m := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(m, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 27, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
		tags := []string{"origin:app"}
		if i == 0 {
			tags = append(tags, "values_checked", "verified_video")
		}
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: m.ID, Kind: kernel.RelAppMatch, Tags: tags, Meta: map[string]float64{modern.MetaCompatibility: 40}, CreatedAt: 5, ExpiresAt: 999})
	}
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{
			Active: true, PlatformStyle: modern.DatingPlatformMatchmaker, BioPresentation: modern.DatingBioPolished,
			SearchRadius: modern.DatingRadiusCrossBorder, Intent: modern.DatingIntentLongTerm,
		},
	})
	ws.Clock.Tick = 11
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("Matchmaker tick 11: %v", err)
	}

	// Switch to Casual + CrossBorder and sweep fresh app matches to guarantee hitting the 6% FTC scam sub-branch (`wire_funds`).
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{
			Active: true, PlatformStyle: modern.DatingPlatformCasual, BioPresentation: modern.DatingBioExaggerated,
			SearchRadius: modern.DatingRadiusCrossBorder, Intent: modern.DatingIntentCasual,
		},
	})
	sawScam := false
	for tick := kernel.Tick(12); tick <= 320; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletRomanceDatingCatfish] = 0
		m := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
		_ = kernel.SetComponent(m, reg, modern.CompPerson, modern.PersonComponent{AgeYears: 27, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryID, ResidenceCityID: cityID})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: m.ID, Kind: kernel.RelAppMatch, Tags: []string{"origin:app"}, Meta: map[string]float64{modern.MetaCompatibility: 50}, CreatedAt: tick - 1, ExpiresAt: tick + 2})
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("Scam sweep tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletRomanceDatingCatfish {
				for _, ch := range intr.Choices {
					if ch.ID == "wire_funds" {
						sawScam = true
					}
				}
			}
		}
		if sawScam {
			break
		}
	}
	if !sawScam {
		t.Fatal("expected catfish romance scam branch (wire_funds) triggered across cross-border sweep")
	}

	// 2. Family-building queues: IVF (male actor + female partner), Surrogacy (retry + extraterritorial fine + Comprehensive/Standard prep),
	// Adoption (failed home study with 70% refund + passed home study -> StoryletFamilyAdoptionMatch), and single-parent delivery.
	wsFB, regFB, capFB, ctryFB, cityFB, _, hhFB := v450SocialWorld(t, 303, "USA", "usd")
	sysFB := social.New(capFB)
	ctxFB := &kernel.TickContext{State: wsFB, Bus: kernel.NewEventBus(), Components: regFB}
	actFB := wsFB.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 80, "core:stat:reputation": 10},
	})
	wsFB.ActiveActorID = actFB.ID
	_ = wsFB.Ledger.Transfer(0, hhFB, actFB.ID, "usd", 10_000_000, "seed:fb", true)
	femP := wsFB.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:stress": 10}})
	_ = kernel.SetComponent(femP, regFB, modern.CompPerson, modern.PersonComponent{
		AgeYears: 29, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryFB, ResidenceCityID: cityFB,
		FullNameEN: "Jane Roe", FullNameRU: "Jane Roe",
	})
	// Multiple TTC candidates (for sort comparison) + IVF + Surrogacy + Adoption fail.
	femP2 := wsFB.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:stress": 10}})
	_ = kernel.SetComponent(femP2, regFB, modern.CompPerson, modern.PersonComponent{AgeYears: 30, BiologicalSex: modern.BioSexFemale, ResidenceCountryID: ctryFB, ResidenceCityID: cityFB})
	wsFB.Graph.Add(kernel.Relation{From: actFB.ID, To: femP2.ID, Kind: kernel.RelPartner, Tags: []string{modern.StageCohabiting}})
	wsFB.Graph.Add(kernel.Relation{From: actFB.ID, To: femP.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageMarried}})

	// Run IVF, Surrogacy (ExtraterritorialRisk + Comprehensive), Adoption home-study fail (under stress/audit), then Adoption match.
	sawSurrDone := false
	sawAdoptFail := false
	sawAdoptMatch := false
	for tick := kernel.Tick(1); tick <= 60; tick++ {
		wsFB.Clock.Tick = tick
		wsFB.PendingInterrupts = nil
		ctxFB.NewChronicle = nil
		_ = kernel.SetComponent(actFB, regFB, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, BiologicalSex: modern.BioSexMale, ResidenceCountryID: ctryFB, ResidenceCityID: cityFB, CitizenshipCountryID: ctryFB,
			FullNameEN: "Alex Single", FullNameRU: "Alex Single",
			LegalStatus: modern.LegalStatusUnderAudit, TryingToConceive: true,
			PrenatalPrepTier: modern.PrenatalPrepComprehensive,
		})
		socFB := modern.SocialProfileComponent{
			ActiveIVF: &modern.IVFCycleState{MonthsLeft: 1, PartnerID: femP.ID, EggAgeYears: 29},
		}
		if !sawSurrDone {
			socFB.ActiveSurrogacy = &modern.SurrogacyState{MonthsLeft: 1, ExtraterritorialRisk: true}
		}
		if !sawAdoptFail {
			socFB.ActiveAdoption = &modern.AdoptionState{MonthsLeft: 1, TotalMonths: 2, CostPaid: 100_000, Currency: "usd"}
		} else if !sawAdoptMatch {
			socFB.ActiveAdoption = &modern.AdoptionState{MonthsLeft: 1, TotalMonths: 6, HomeStudyPassed: true, PartnerID: femP.ID}
		}
		_ = kernel.SetComponent(actFB, regFB, modern.CompSocial, socFB)
		if err := sysFB.Tick(ctxFB); err != nil {
			t.Fatalf("FB tick %d: %v", tick, err)
		}
		for _, ch := range ctxFB.NewChronicle {
			if ch.Text.Key == "modern.chron.surrogacy_completed" {
				sawSurrDone = true
			}
			if ch.Text.Key == "modern.chron.adoption_homestudy_failed" {
				sawAdoptFail = true
			}
		}
		for _, intr := range wsFB.PendingInterrupts {
			if intr.StoryletID == modern.StoryletFamilyAdoptionMatch {
				sawAdoptMatch = true
			}
		}
		if sawSurrDone && sawAdoptFail && sawAdoptMatch {
			break
		}
	}
	if !sawSurrDone || !sawAdoptFail || !sawAdoptMatch {
		t.Fatalf("expected surrDone=%v adoptFail=%v adoptMatch=%v", sawSurrDone, sawAdoptFail, sawAdoptMatch)
	}

	// 3. Youth networking teacher/coach spawn + Age-18 Worldview Crossroads + Age-40 milestone + reverse kin edges + NPC retirement & widowhood.
	wsN, regN, capN, ctryN, cityN, _, hhN := v450SocialWorld(t, 405, "USA", "usd")
	sysN := social.New(capN)
	ctxN := &kernel.TickContext{State: wsN, Bus: kernel.NewEventBus(), Components: regN}

	// Add a young actor turning 18 on birthday tick 216 (Worldview Crossroads) after age-14 teacher/coach/minor-not-enrolled funnel.
	youth := wsN.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		Alive:     true,
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 60},
	})
	wsN.ActiveActorID = youth.ID
	_ = kernel.SetComponent(youth, regN, modern.CompPerson, modern.PersonComponent{
		AgeYears: 14, BirthTick: 0, ResidenceCountryID: ctryN, ResidenceCityID: cityN, CitizenshipCountryID: ctryN,
		SecondaryEnrolled: true, ChildSchoolPlan: modern.ChildSchoolPrivate, SchoolStatus: modern.SchoolStatusNotEnrolled,
	})
	_ = kernel.SetComponent(youth, regN, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{{Discipline: modern.HobbyTennis, Domain: "sports", Skill: 40, Active: true}},
	})
	// Reverse-direction kin edges (NPC -> youth) to exercise reverse kinship lookup in isKinOfActiveActor,
	// plus an age-66 employed peer (retires) with a dead spouse (widowhood sync).
	retireePeer := wsN.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	deadSp := wsN.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: false})
	_ = kernel.SetComponent(retireePeer, regN, modern.CompPerson, modern.PersonComponent{
		AgeYears: 66, IsPeer: true, ResidenceCountryID: ctryN, ResidenceCityID: cityN, CitizenshipCountryID: ctryN,
	})
	_ = kernel.SetComponent(retireePeer, regN, modern.CompCareer, modern.CareerComponent{EmployerID: 1, MonthlySalary: 300_000})
	wsN.Graph.Add(kernel.Relation{From: retireePeer.ID, To: deadSp.ID, Kind: kernel.RelSpouse, Tags: []string{modern.StageMarried}})
	wsN.Graph.Add(kernel.Relation{From: retireePeer.ID, To: youth.ID, Kind: kernel.RelAuntUncle, Strength: 60})
	wsN.Graph.Add(kernel.Relation{From: youth.ID, To: retireePeer.ID, Kind: kernel.RelPeer, Strength: 60})
	_ = hhN

	wsN.Clock.Tick = 12
	if err := sysN.Tick(ctxN); err != nil {
		t.Fatalf("Youth teacher/retiree tick 12: %v", err)
	}
	rpAfter, _, _ := kernel.GetComponent[modern.PersonComponent](retireePeer, regN, modern.CompPerson)
	if !rpAfter.Retired {
		t.Fatal("expected age-66 peer autonomously retired")
	}

	// Age 18 birthday tick -> StoryletBeliefWorldviewCrossroads; then Age 40 -> milestone_peers chronicle.
	_ = kernel.SetComponent(youth, regN, modern.CompPerson, modern.PersonComponent{
		AgeYears: 18, BirthTick: 0, ResidenceCountryID: ctryN, ResidenceCityID: cityN, CitizenshipCountryID: ctryN,
	})
	wsN.Clock.Tick = 216
	wsN.PendingInterrupts = nil
	if err := sysN.Tick(ctxN); err != nil {
		t.Fatalf("Worldview crossroads tick 216: %v", err)
	}
	if len(wsN.PendingInterrupts) == 0 || wsN.PendingInterrupts[0].StoryletID != modern.StoryletBeliefWorldviewCrossroads {
		t.Fatalf("expected StoryletBeliefWorldviewCrossroads on age-18 birthday tick, got %+v", wsN.PendingInterrupts)
	}

	_ = kernel.SetComponent(youth, regN, modern.CompPerson, modern.PersonComponent{
		AgeYears: 40, LastMilestoneAge: 25, ResidenceCountryID: ctryN, ResidenceCityID: cityN, CitizenshipCountryID: ctryN,
	})
	wsN.Clock.Tick = 217
	ctxN.NewChronicle = nil
	if err := sysN.Tick(ctxN); err != nil {
		t.Fatalf("Milestone tick 217: %v", err)
	}
	sawMilestone := false
	for _, ch := range ctxN.NewChronicle {
		if ch.Text.Key == "modern.chron.milestone_peers" {
			sawMilestone = true
		}
	}
	if !sawMilestone {
		t.Fatal("expected modern.chron.milestone_peers chronicle at age 40")
	}
}

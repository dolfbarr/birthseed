package sim_test

import (
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/statsdb"
)

func TestSocialGraphFamilyDivorcePeersSwitchActorAndPassToHeir(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(1111, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     40_000_000,
		StartingEducation:   70,
		AutoPilotGuardrails: false,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	origActorID := ws.ActiveActorID

	// Verify ZERO random-stranger cohort peers (SA-54), living birth family tree (Mother, Father, siblings/grandparents/aunts-uncles sharing surname),
	// 1 adult starter friend, and ZERO legacy starter RelMentor edges at launch.
	soc := eng.QuerySocial("en")
	socRU := eng.QuerySocial("ru")
	chEN := eng.QueryCharacter("en")
	chRU := eng.QueryCharacter("ru")
	surnameEN := statsdb.ExtractSurname(chEN.FullName)
	surnameRU := statsdb.ExtractSurname(chRU.FullName)
	if len(soc.Peers) != 0 || len(soc.Contacts) < 5 {
		t.Fatalf("expected 0 stranger peers (SA-54) and >=5 family+friend contacts on adult launch, got peers=%d contacts=%d", len(soc.Peers), len(soc.Contacts))
	}
	if gotMentors := len(ws.Graph.Outgoing(origActorID, kernel.RelMentor)); gotMentors != 0 {
		t.Fatalf("expected 0 legacy starter RelMentor edges on adult launch, got %d", gotMentors)
	}
	if gotFriends := len(ws.Graph.Outgoing(origActorID, kernel.RelFriend)); gotFriends != 1 {
		t.Fatalf("expected 1 adult starter RelFriend edge on Age-18 launch, got %d", gotFriends)
	}
	if soc.Contacts[0].Relation != kernel.RelParent || soc.Contacts[0].RelationText != "Mother" ||
		soc.Contacts[1].Relation != kernel.RelParent || soc.Contacts[1].RelationText != "Father" {
		t.Fatalf("expected Mother and Father ordered first in QuerySocial, got [0]=%s(%s) [1]=%s(%s)",
			soc.Contacts[0].Relation, soc.Contacts[0].RelationText, soc.Contacts[1].Relation, soc.Contacts[1].RelationText)
	}
	if !strings.HasSuffix(soc.Contacts[0].Name, surnameEN) || !strings.HasSuffix(socRU.Contacts[0].Name, surnameRU) {
		t.Fatalf("expected birth family to share protagonist surname EN=%q RU=%q, got %q / %q",
			surnameEN, surnameRU, soc.Contacts[0].Name, socRU.Contacts[0].Name)
	}
	// Blood relatives MUST be rejected by CmdMarry with localized EN/RU errors!
	rawMarryMom, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: soc.Contacts[0].PersonID})
	prevMarryMomEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryMom})
	prevMarryMomRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryMom})
	if prevMarryMomEN.Valid || !strings.Contains(prevMarryMomEN.ErrorText, "family member") || !strings.Contains(prevMarryMomRU.ErrorText, "родственником") {
		t.Fatalf("expected blood-relative marriage rejected with localized error, EN=%q RU=%q", prevMarryMomEN.ErrorText, prevMarryMomRU.ErrorText)
	}

	// 1. Exercise all 3 Give-side social actions on Mother (must boost RelParent rather than creating duplicate RelFriend!).
	contactID := soc.Contacts[0].PersonID
	friendsBefore := len(ws.Graph.Outgoing(origActorID, kernel.RelFriend))
	mustApply(t, eng, sim.CmdSocialAction, sim.SocialActionPayload{TargetID: contactID, Kind: "gift_support"})
	mustApply(t, eng, sim.CmdSocialAction, sim.SocialActionPayload{TargetID: contactID, Kind: "mentor_intro"})
	mustApply(t, eng, sim.CmdSocialAction, sim.SocialActionPayload{TargetID: contactID, Kind: "deepen_bond"})
	if len(ws.Graph.Outgoing(origActorID, kernel.RelFriend)) != friendsBefore {
		t.Fatal("expected social_action on RelParent to boost existing family edge without duplicating RelFriend")
	}

	// Hard removal of stranger marriage (TargetID == 0) MUST be rejected with localized EN/RU errors!
	rawMarryZero, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: 0})
	prevZeroEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryZero})
	prevZeroRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryZero})
	if prevZeroEN.Valid || !strings.Contains(prevZeroEN.ErrorText, "stranger") || !strings.Contains(prevZeroRU.ErrorText, "незнаком") {
		t.Fatalf("expected stranger TargetID=0 marriage rejected in EN/RU, got EN=%q RU=%q", prevZeroEN.ErrorText, prevZeroRU.ErrorText)
	}

	// 2. Marriage via engaged partner + Child Delivery + Divorce (v0.12.1 legal fee + marital-gain split).
	_ = marryEligiblePartnerForTest(t, eng)
	_ = deliverChildForTest(t, eng)
	usdBeforeDivorce := ws.Ledger.Balance(origActorID, "usd")
	mustApply(t, eng, sim.CmdDivorce, sim.DivorcePayload{SpouseID: 0})
	if ws.Ledger.Balance(origActorID, "usd") >= usdBeforeDivorce {
		t.Fatalf("expected divorce fee/settlement debit, before=%d after=%d", usdBeforeDivorce, ws.Ledger.Balance(origActorID, "usd"))
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after divorce: %v", err)
	}
	if len(ws.Graph.Outgoing(origActorID, kernel.RelExSpouse)) == 0 {
		t.Fatalf("expected RelExSpouse edge preserved after divorce")
	}

	// 3. Advance 1 year so cohort peers autonomously get hired and start investing.
	for i := 0; i < 12; i++ {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("social step %d: %v", i, err)
		}
	}

	// 4. SwitchActor to an adult contact (starter friend) and back to origActorID!
	var peerID kernel.EntityID
	for _, c := range soc.Contacts {
		if c.Alive && c.AgeYears >= 18 && c.Relation == kernel.RelFriend {
			peerID = c.PersonID
			break
		}
	}
	if peerID == 0 {
		peerID = soc.Contacts[0].PersonID
	}
	mustApply(t, eng, sim.CmdSwitchActor, sim.SwitchActorPayload{TargetPersonID: peerID})
	if ws.ActiveActorID != peerID {
		t.Fatalf("expected ActiveActorID=%d after SwitchActor, got %d", peerID, ws.ActiveActorID)
	}
	mustApply(t, eng, sim.CmdSwitchActor, sim.SwitchActorPayload{TargetPersonID: origActorID})

	// 5. PassToHeir: rejected before age 55 while alive; succeeds at age >= 55 with InheritanceTax + 5% probate friction!
	rawEarlyHeir, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: peerID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: rawEarlyHeir}); err == nil {
		t.Fatal("expected pass_to_heir rejected when alive and age < 55")
	}

	// Age protagonist to 60 and buy an equity share so both cash and RelOwns transfer to heir.
	origEnt := ws.Entities.Get(origActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](origEnt, eng.Components, modern.CompPerson)
	pc.AgeYears = 60
	_ = kernel.SetComponent(origEnt, eng.Components, modern.CompPerson, pc)
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	mustApply(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: 2})

	mustApply(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: peerID})
	if ws.ActiveActorID != peerID {
		t.Fatalf("expected ActiveActorID switched to heir %d, got %d", peerID, ws.ActiveActorID)
	}
	if len(ws.Graph.FindBetween(peerID, mktID, kernel.RelOwns)) == 0 {
		t.Fatal("expected equity ownership transferred to heir")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation violation after social & succession: %v", err)
	}

	// Exercise QueryBusinesses + validation error branches for social commands.
	var nycID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		if ws.Entities.Get(cid).DefID == "modern:city:nyc" {
			nycID = cid
			break
		}
	}
	for attempt := 0; attempt < 12 && len(eng.QueryBusinesses("ru")) == 0; attempt++ {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{CityID: nycID, SectorID: "tech", SeedCapital: 6_000_000})
	}
	if bRows := eng.QueryBusinesses("ru"); len(bRows) != 1 || bRows[0].SectorID != "tech" {
		t.Fatalf("unexpected QueryBusinesses: %+v", bRows)
	}
	for _, bad := range []struct {
		cmd string
		p   any
	}{
		{sim.CmdSocialAction, sim.SocialActionPayload{TargetID: 99999, Kind: "deepen_bond"}},
		{sim.CmdSocialAction, sim.SocialActionPayload{TargetID: contactID, Kind: "unknown_kind"}},
		{sim.CmdDivorce, sim.DivorcePayload{SpouseID: 99999}},
		{sim.CmdSwitchActor, sim.SwitchActorPayload{TargetPersonID: ws.ActiveActorID}},
		{sim.CmdSwitchActor, sim.SwitchActorPayload{TargetPersonID: 99999}},
		{sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: 99999}},
	} {
		raw, _ := sim.MarshalPayload(bad.p)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: bad.cmd, Payload: raw}); err == nil {
			t.Fatalf("expected error on invalid %s", bad.cmd)
		}
	}

	// Regression gates: minors (age 12) CANNOT marry or have children; SwitchActor is strictly Sandbox-only!
	minorEng, err := sim.NewPlayableModernEngine(2222, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeRandomBirth,
		StartingAge: 12,
	})
	if err != nil {
		t.Fatalf("minor engine: %v", err)
	}
	rawMarryMinor, _ := sim.MarshalPayload(sim.MarryPayload{})
	if _, err := minorEng.Apply(kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarryMinor}); err == nil {
		t.Fatal("expected age-12 marriage to be rejected")
	}
	if _, err := minorEng.Apply(kernel.CommandEnvelope{Type: sim.CmdHaveChild}); err == nil {
		t.Fatal("expected age-12 parenting to be rejected")
	}
	// Random Birth adult CANNOT switch characters (Sandbox only!).
	randAdult, err := sim.NewPlayableModernEngine(3333, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeRandomBirth,
		StartingAge: 20,
	})
	if err != nil {
		t.Fatalf("randAdult engine: %v", err)
	}
	randSoc := randAdult.QuerySocial("en")
	if len(randSoc.Contacts) > 0 {
		rawSw, _ := sim.MarshalPayload(sim.SwitchActorPayload{TargetPersonID: randSoc.Contacts[0].PersonID})
		if _, err := randAdult.Apply(kernel.CommandEnvelope{Type: sim.CmdSwitchActor, Payload: rawSw}); err == nil {
			t.Fatal("expected switch_actor to be rejected outside Sandbox mode")
		}
	}
}

// marryEligiblePartnerForTest creates a romantically compatible living adult partner in stage:engaged
// and executes CmdMarry cleanly for tests exercising post-marriage mechanics (childbirth, divorce, inheritance).
func marryEligiblePartnerForTest(t *testing.T, eng *sim.Engine) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &actorPC)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, actorPC)

	tGen := modern.GenderWoman
	tSex := modern.BioSexFemale
	if actorPC.GenderIdentity == modern.GenderWoman {
		tGen = modern.GenderMan
		tSex = modern.BioSexMale
	}
	if actorPC.RomanticOrientation == modern.OrientHomo {
		tGen = actorPC.GenderIdentity
		tSex = actorPC.BiologicalSex
	}
	partner := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: "modern:test:engaged_partner",
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Jordan Taylor"),
			"ru": kernel.StrParam("Джордан Тейлор"),
		}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 60, "core:stat:credit_score": 700},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            "Jordan Taylor",
		FullNameRU:            "Джордан Тейлор",
		NationalityEN:         actorPC.NationalityEN,
		NationalityRU:         actorPC.NationalityRU,
		BiologicalSex:         tSex,
		GenderIdentity:        tGen,
		RomanticOrientation:   actorPC.RomanticOrientation,
		BirthCityID:           actorPC.ResidenceCityID,
		BirthTick:             actorPC.BirthTick,
		AgeYears:              actorPC.AgeYears,
		CitizenshipCountryID:  actorPC.ResidenceCountryID,
		ResidenceCountryID:    actorPC.ResidenceCountryID,
		ResidenceCityID:       actorPC.ResidenceCityID,
		TaxResidencyCountryID: actorPC.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Innate:                modern.InnateAttributes{Intellect: 12, Charisma: 12, Willpower: 12, Physique: 12, Luck: 12},
		Traits:                []string{"loyal", "empathetic"},
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85,
		Tags:      []string{modern.StageEngaged},
		Meta:      map[string]float64{modern.MetaRomance: 85, modern.MetaCompatibility: 78, modern.MetaStageSince: float64(ws.Clock.Tick), modern.MetaLastInteractTick: float64(ws.Clock.Tick)},
		CreatedAt: ws.Clock.Tick,
	})
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: partner.ID})
	return partner.ID
}

func deliverChildForTest(t *testing.T, eng *sim.Engine) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	modern.EnsurePersonIdentity(ws.Seed, actor.ID, &apc)

	var spouseEnt *kernel.Entity
	var spousePC modern.PersonComponent
	for _, k := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelPartner} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, k) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageBrokenUp {
				continue
			}
			if sp := ws.Entities.Get(edge.OtherEnd(actor.ID)); sp != nil && sp.Alive {
				if spc, ok, _ := kernel.GetComponent[modern.PersonComponent](sp, eng.Components, modern.CompPerson); ok {
					spouseEnt = sp
					spousePC = spc
					break
				}
			}
		}
		if spouseEnt != nil {
			break
		}
	}
	if spouseEnt != nil {
		if spouseEnt.BaseStats == nil {
			spouseEnt.BaseStats = map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 12, "core:stat:education": 60, "core:stat:credit_score": 680}
		} else if spouseEnt.BaseStats["core:stat:health"] <= 0 {
			spouseEnt.BaseStats["core:stat:health"] = 88
		}
	}
	prevKids := make(map[kernel.EntityID]bool)
	for _, ce := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		prevKids[ce.To] = true
	}
	clearInterrupts := func() {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			chID := intr.Choices[0].ID
			if intr.StoryletID == modern.StoryletBirthParentalLeave {
				chID = "keep_working"
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: chID})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("resolve interrupt %s: %v", intr.StoryletID, err)
			}
		}
	}
	clearInterrupts()

	if spouseEnt != nil && (apc.BiologicalSex == modern.BioSexFemale || spousePC.BiologicalSex == modern.BioSexFemale) &&
		apc.BiologicalSex != spousePC.BiologicalSex {
		if apc.BiologicalSex == modern.BioSexFemale {
			apc.PregnancyMonthsLeft = 1
			apc.PregnancyPartnerID = spouseEnt.ID
			apc.PregnancyFetusCount = 1
			apc.PregnancyConfirmed = true
			apc.PregnancyOrigin = modern.PregnancyOriginNatural
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)
		} else {
			spousePC.PregnancyMonthsLeft = 1
			spousePC.PregnancyPartnerID = actor.ID
			spousePC.PregnancyFetusCount = 1
			spousePC.PregnancyConfirmed = true
			spousePC.PregnancyOrigin = modern.PregnancyOriginNatural
			_ = kernel.SetComponent(spouseEnt, eng.Components, modern.CompPerson, spousePC)
		}
	} else {
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		var partnerID kernel.EntityID
		if spouseEnt != nil {
			partnerID = spouseEnt.ID
		}
		soc.ActiveSurrogacy = &modern.SurrogacyState{
			MonthsLeft: 1, TotalMonths: 12, PartnerID: partnerID, CrossBorder: true, RetryCount: 1,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
	}

	if _, err := eng.StepOneTick(); err != nil {
		t.Fatalf("deliverChildForTest StepOneTick: %v", err)
	}
	clearInterrupts()
	for _, ce := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if !prevKids[ce.To] {
			return ce.To
		}
	}
	t.Fatalf("deliverChildForTest failed to deliver child after 1 tick")
	return 0
}

func TestAge0BirthSpawnsNoLegacyMentorOrFriend(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(7777, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	if mentors := ws.Graph.Outgoing(actorID, kernel.RelMentor); len(mentors) != 0 {
		t.Fatalf("expected 0 starter RelMentor edges on Age-0 birth, got %d", len(mentors))
	}
	if friends := ws.Graph.Outgoing(actorID, kernel.RelFriend); len(friends) != 0 {
		t.Fatalf("expected 0 starter RelFriend edges on Age-0 birth, got %d", len(friends))
	}
	soc := eng.QuerySocial("en")
	if len(soc.Peers) != 0 {
		t.Fatalf("SA-54: expected 0 stranger cohort peers on Age-0 birth, got %d", len(soc.Peers))
	}
	if len(soc.Contacts) < 2 {
		t.Fatalf("expected birth family contacts on Age-0 birth, got %d", len(soc.Contacts))
	}
	for _, c := range soc.Contacts {
		if c.Relation == kernel.RelMentor || c.Relation == kernel.RelFriend {
			t.Fatalf("unexpected non-family starter relation %q (%s) on Age-0 birth", c.Relation, c.Name)
		}
	}
}

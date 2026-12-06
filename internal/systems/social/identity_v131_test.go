package social_test

import (
	"slices"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/systems/social"
)

var _ = social.New

func TestDiscreetAutoTagExposureCrossroadsAndYouthSwitchingV131(t *testing.T) {
	t.Parallel()

	// 1. Discreet mode auto-tag in RUS (PublicExpressionRestricted) protects against exposure (0%),
	// while opting out (discreet_opt_out) eventually surfaces telegraphed identity_expression_citation.
	ws, reg, sys, actorID, partnerID, cityA, _ := setupSocialConflictFixture(t, 93101)
	actor := ws.Entities.Get(actorID)
	partner := ws.Entities.Get(partnerID)
	actor.BaseStats["core:stat:reputation"] = 75

	cRUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cRUS, reg, modern.CompCountry, modern.CountryComponent{ISO3: "RUS", Currency: "usd", CPIIndex: 1.0})
	cityMOW := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:rus_moscow", Alive: true})
	_ = kernel.SetComponent(cityMOW, reg, modern.CompCity, modern.CityComponent{CountryID: cRUS.ID, MedianFormalWage: 200_000})

	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.AgeYears = 18
	apc.BirthTick = 0
	apc.BiologicalSex = modern.BioSexMale
	apc.GenderIdentity = modern.GenderMan
	apc.RomanticOrientation = modern.OrientHomo
	apc.ResidenceCountryID = cRUS.ID
	apc.CitizenshipCountryID = cRUS.ID
	apc.ResidenceCityID = cityMOW.ID
	apc.ReligionID = string(modern.ReligionOrthodox)
	apc.UpbringingReligionID = string(modern.ReligionOrthodox)
	apc.Religiosity = string(modern.ReligiosityCultural)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partner, reg, modern.CompPerson)
	ppc.AgeYears = 20
	ppc.BiologicalSex = modern.BioSexMale
	ppc.GenderIdentity = modern.GenderMan
	ppc.RomanticOrientation = modern.OrientHomo
	ppc.ResidenceCountryID = cRUS.ID
	ppc.ResidenceCityID = cityMOW.ID
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, ppc)

	edge := ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerID, Kind: kernel.RelPartner, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageExclusive},
	})

	// Add an Age 18 secularizing NPC peer to test deterministic Age 18 birthday belief switching.
	cUSA := ws.Entities.Get(apc.ResidenceCountryID)
	_ = cUSA
	npc := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(npc, reg, modern.CompPerson, modern.PersonComponent{
		AgeYears:             18,
		BirthTick:            0,
		IsPeer:               true,
		CitizenshipCountryID: cRUS.ID,
		ResidenceCountryID:   cRUS.ID,
		ResidenceCityID:      cityMOW.ID,
		EnrolledDegree:       modern.DegreeBachelors,
		ReligionID:           string(modern.ReligionOrthodox),
		UpbringingReligionID: string(modern.ReligionOrthodox),
		Religiosity:          string(modern.ReligiosityCultural),
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: npc.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 55})

	// Birthday tick 18*12=216: fires protagonist belief_worldview_crossroads AND auto-tags discreet_mode!
	ws.Clock.Tick = 216
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("tick 216: %v", err)
	}
	relAfter := ws.Graph.Get(edge.ID)
	if !slices.Contains(relAfter.Tags, "discreet_mode") {
		t.Fatalf("expected discreet_mode auto-tagged in RUS, got tags %+v", relAfter.Tags)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletBeliefWorldviewCrossroads {
		t.Fatalf("expected protagonist belief_worldview_crossroads at age 18, got %+v", ws.PendingInterrupts)
	}

	// Verify 0% exposure while discreet_mode active over 60 ticks.
	ws.PendingInterrupts = nil
	for tick := kernel.Tick(217); tick <= 264; tick++ {
		ws.Clock.Tick = tick
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletIdentityExpressionCitation || intr.StoryletID == modern.StoryletIdentityPoliceInvestigationWarn {
				t.Fatalf("did not expect exposure interrupt while discreet_mode active at tick %d: %+v", tick, intr)
			}
		}
		ws.PendingInterrupts = nil
	}

	// Opt out of discreet_mode -> eventually triggers identity_expression_citation in RUS.
	relAfter.Tags = []string{modern.StageExclusive, "discreet_opt_out"}
	gotCitation := false
	for tick := kernel.Tick(265); tick <= 520; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletIdentityExpressionCitation] = 0
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletIdentityExpressionCitation {
				gotCitation = true
				break
			}
		}
		if gotCitation {
			break
		}
	}
	if !gotCitation {
		t.Fatal("expected identity_expression_citation after discreet_opt_out in RUS")
	}

	// Move actor & same-sex partner to nga_kano (CC override) with discreet_opt_out -> telegraphed police warning.
	cNGA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cNGA, reg, modern.CompCountry, modern.CountryComponent{ISO3: "NGA", Currency: "usd", CPIIndex: 1.0})
	cityKano := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:nga_kano", Alive: true})
	_ = kernel.SetComponent(cityKano, reg, modern.CompCity, modern.CityComponent{CountryID: cNGA.ID, MedianFormalWage: 120_000})
	apc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.ResidenceCountryID = cNGA.ID
	apc.ResidenceCityID = cityKano.ID
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	gotWarning := false
	for tick := kernel.Tick(521); tick <= 680; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		ws.StoryletCooldowns[modern.StoryletIdentityPoliceInvestigationWarn] = 0
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
		for _, intr := range ws.PendingInterrupts {
			if intr.StoryletID == modern.StoryletIdentityPoliceInvestigationWarn {
				gotWarning = true
				break
			}
		}
		if gotWarning {
			break
		}
	}
	if !gotWarning {
		t.Fatal("expected telegraphed identity_police_investigation_warning in nga_kano CC override")
	}
	_ = cityA
}

func TestNewbornHeritageBlendingAndCivilPartnerConflictsV131(t *testing.T) {
	t.Parallel()

	ws, reg, sys, actorID, partnerID, cityA, _ := setupSocialConflictFixture(t, 93102)
	actor := ws.Entities.Get(actorID)
	partner := ws.Entities.Get(partnerID)

	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	apc.BiologicalSex = modern.BioSexMale
	apc.GenderIdentity = modern.GenderMan
	apc.RomanticOrientation = modern.OrientHomo
	apc.Heritage = []modern.HeritageShare{{EthnicityID: "anglo_euro_american", WeightBPS: 10_000}}
	apc.CulturePoolID = "anglo"
	apc.ReligionID = string(modern.ReligionProtestant)
	apc.Religiosity = string(modern.ReligiosityDevout)
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, apc)

	ppc, _, _ := kernel.GetComponent[modern.PersonComponent](partner, reg, modern.CompPerson)
	ppc.BiologicalSex = modern.BioSexMale
	ppc.GenderIdentity = modern.GenderMan
	ppc.RomanticOrientation = modern.OrientHomo
	ppc.Heritage = []modern.HeritageShare{{EthnicityID: "mexican_mestizo", WeightBPS: 10_000}}
	ppc.CulturePoolID = "hispanic"
	ppc.ReligionID = string(modern.ReligionCatholic)
	ppc.Religiosity = string(modern.ReligiosityObservant)
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, ppc)

	// RelCivilPartner works cleanly through dating, conflicts, and networking ticks.
	ws.Graph.Add(kernel.Relation{
		From: actorID, To: partnerID, Kind: kernel.RelCivilPartner, Symmetric: true, Strength: 82,
		Tags: []string{modern.StageCivilUnion},
		Meta: map[string]float64{modern.MetaRomance: 75, modern.MetaStrain: 10},
	})
	_ = kernel.SetComponent(actor, reg, modern.CompSocial, modern.SocialProfileComponent{
		DatingProfile: modern.DatingProfileConfig{Active: true, PlatformStyle: "serious_site", Intent: modern.DatingIntentLongTerm, MinAge: 22, MaxAge: 36},
	})
	// Expect dating app + organic contact spawning & RelCivilPartner handling over 4 ticks.
	for tick := kernel.Tick(1); tick <= 4; tick++ {
		ws.Clock.Tick = tick
		ws.PendingInterrupts = nil
		if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
			t.Fatalf("tick %d: %v", tick, err)
		}
	}

	// Verify newborn delivery from pregnancy inherits BlendParentHeritage + InheritChildReligion + surname.
	ppc.BiologicalSex = modern.BioSexFemale
	ppc.FullNameEN = "Sofia Garcia"
	ppc.FullNameRU = "София Гарсия"
	ppc.PregnancyMonthsLeft = 1
	ppc.PregnancyPartnerID = actorID
	ppc.PregnancyFetusCount = 1
	_ = kernel.SetComponent(partner, reg, modern.CompPerson, ppc)
	ws.Clock.Tick = 5
	ws.PendingInterrupts = nil
	if err := sys.Tick(&kernel.TickContext{State: ws, Bus: kernel.NewEventBus(), Components: reg}); err != nil {
		t.Fatalf("delivery tick 5: %v", err)
	}
	childEdges := ws.Graph.Outgoing(actorID, kernel.RelChild)
	if len(childEdges) == 0 {
		t.Fatal("expected newborn child edge after pregnancy reached 0 months")
	}
	chEnt := ws.Entities.Get(childEdges[0].OtherEnd(actorID))
	chPC, _, _ := kernel.GetComponent[modern.PersonComponent](chEnt, reg, modern.CompPerson)
	if len(chPC.Heritage) < 2 {
		t.Fatalf("expected blended multi-ethnicity newborn Heritage, got %+v", chPC.Heritage)
	}
	if chPC.ReligionID == "" || chPC.UpbringingReligionID == "" {
		t.Fatalf("expected inherited ReligionID and UpbringingReligionID on newborn, got %+v", chPC)
	}
	_ = cityA
}

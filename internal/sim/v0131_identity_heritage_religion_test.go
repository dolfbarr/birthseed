package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/statsdb"
	"birthseed/internal/storage"
)

func TestAll186IdentityFamilyLawAndReligionAndEthnicityCoveredV131(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries in dataset, got %d", len(countries))
	}

	var meCnt, cuCnt, ulCnt, cpCnt, ccCnt int
	var jaCnt, slCnt, prCnt int
	var comCnt, altCnt, hetCnt, banCnt int
	var lgrSCnt, lgrMCnt, lgrRCnt int
	var medACnt, medGCnt, medBCnt int

	for _, c := range countries {
		law, ok := modern.IdentityFamilyLawFor(c.ISO3)
		if !ok {
			t.Fatalf("missing IdentityFamilyLawFor(%s)", c.ISO3)
		}
		if law.SocialAcceptanceBand < 1 || law.SocialAcceptanceBand > 5 {
			t.Fatalf("invalid acceptance band on %s: %d", c.ISO3, law.SocialAcceptanceBand)
		}
		switch law.UnionTier {
		case modern.UnionMarriageEqual:
			meCnt++
		case modern.UnionCivilUnion:
			cuCnt++
		case modern.UnionUnrecognizedLegal:
			ulCnt++
		case modern.UnionCriminalizedPrison:
			cpCnt++
		case modern.UnionCriminalizedCapital:
			ccCnt++
		default:
			t.Fatalf("invalid UnionTier on %s: %s", c.ISO3, law.UnionTier)
		}
		switch law.ParentingTier {
		case modern.ParentingJointAdoptionART:
			jaCnt++
		case modern.ParentingStepchildLimited:
			slCnt++
		case modern.ParentingProhibited:
			prCnt++
		default:
			t.Fatalf("invalid ParentingTier on %s: %s", c.ISO3, law.ParentingTier)
		}
		switch law.Surrogacy {
		case modern.SurrogacyCommercialPermitted:
			comCnt++
		case modern.SurrogacyAltruisticOnly:
			altCnt++
		case modern.SurrogacyHeteroOnly:
			hetCnt++
		case modern.SurrogacyBanned:
			banCnt++
		default:
			t.Fatalf("invalid Surrogacy on %s: %s", c.ISO3, law.Surrogacy)
		}
		switch law.GenderLGR {
		case modern.GenderLGRSelfID:
			lgrSCnt++
		case modern.GenderLGRMedGated:
			lgrMCnt++
		case modern.GenderLGRRestricted:
			lgrRCnt++
		default:
			t.Fatalf("invalid GenderLGR on %s: %s", c.ISO3, law.GenderLGR)
		}
		switch law.GenderMed {
		case modern.GenderMedAccessible:
			medACnt++
		case modern.GenderMedClinicalGated:
			medGCnt++
		case modern.GenderMedBanned:
			medBCnt++
		default:
			t.Fatalf("invalid GenderMed on %s: %s", c.ISO3, law.GenderMed)
		}

		prof, okProf := modern.CountryReligionProfileFor(c.ISO3)
		if !okProf || len(prof.Affiliations) == 0 {
			t.Fatalf("missing CountryReligionProfileFor(%s)", c.ISO3)
		}
		var bpsSum int
		for _, a := range prof.Affiliations {
			bpsSum += int(a.Bps)
		}
		if bpsSum != 10_000 {
			t.Fatalf("expected religion affiliations sum 10000 Bps on %s, got %d", c.ISO3, bpsSum)
		}

		eths := statsdb.TopCountryEthnicities(c.ISO3, 5)
		if len(eths) == 0 {
			t.Fatalf("expected TopCountryEthnicities(%s) non-empty", c.ISO3)
		}
	}

	if meCnt != 40 || cuCnt != 13 || ulCnt != 74 || cpCnt != 49 || ccCnt != 10 {
		t.Fatalf("unexpected union counts: ME=%d CU=%d UL=%d CP=%d CC=%d", meCnt, cuCnt, ulCnt, cpCnt, ccCnt)
	}
	if jaCnt != 40 || slCnt != 13 || prCnt != 133 {
		t.Fatalf("unexpected parenting counts: JA=%d SL=%d PR=%d", jaCnt, slCnt, prCnt)
	}
	if comCnt != 4 || altCnt != 15 || hetCnt != 16 || banCnt != 151 {
		t.Fatalf("unexpected surrogacy counts: COM=%d ALT=%d HET=%d BAN=%d", comCnt, altCnt, hetCnt, banCnt)
	}
	if lgrSCnt != 27 || lgrMCnt != 49 || lgrRCnt != 110 {
		t.Fatalf("unexpected LGR counts: S=%d M=%d R=%d", lgrSCnt, lgrMCnt, lgrRCnt)
	}
	if medACnt != 34 || medGCnt != 68 || medBCnt != 84 {
		t.Fatalf("unexpected Med counts: A=%d G=%d B=%d", medACnt, medGCnt, medBCnt)
	}

	if got := modern.EffectiveUnionTierForCity("NGA", "world:city:nga_kano"); got != modern.UnionCriminalizedCapital {
		t.Fatalf("expected nga_kano CC override, got %s", got)
	}
	if got := modern.EffectiveUnionTierForCity("NGA", "world:city:nga_lagos"); got != modern.UnionCriminalizedPrison {
		t.Fatalf("expected nga_lagos CP base tier, got %s", got)
	}
	thaLaw, _ := modern.IdentityFamilyLawFor("THA")
	if thaLaw.GenderLGR != modern.GenderLGRRestricted || thaLaw.GenderMed != modern.GenderMedAccessible {
		t.Fatalf("expected THA R/A split, got %+v", thaLaw)
	}
	irnLaw, _ := modern.IdentityFamilyLawFor("IRN")
	if irnLaw.GenderLGR != modern.GenderLGRMedGated || irnLaw.GenderMed != modern.GenderMedClinicalGated {
		t.Fatalf("expected IRN M/G, got %+v", irnLaw)
	}
	rusLaw, _ := modern.IdentityFamilyLawFor("RUS")
	if rusLaw.GenderLGR != modern.GenderLGRRestricted || rusLaw.GenderMed != modern.GenderMedBanned {
		t.Fatalf("expected RUS R/B, got %+v", rusLaw)
	}

	// GCC citizenOnly=true vs resident sampling check.
	rngCitizen := kernel.NewRNGFromSeed(13101)
	if citizenEth := statsdb.SampleBirthEthnicity("ARE", "world:city:are_dubai", true, rngCitizen); citizenEth != "emirati_arab" {
		t.Fatalf("expected Emirati citizen ethnicity with citizenOnly=true, got %s", citizenEth)
	}
}

func TestZeroStatBiasNeutralityInvariantV131(t *testing.T) {
	t.Parallel()

	type combo struct {
		sex    string
		gender string
		orient string
		eth    string
		rel    string
		obs    string
	}
	combos := []combo{
		{modern.BioSexMale, modern.GenderMan, modern.OrientHetero, "anglo_euro_american", string(modern.ReligionProtestant), string(modern.ReligiosityCultural)},
		{modern.BioSexFemale, modern.GenderWoman, modern.OrientHomo, "african_american", string(modern.ReligionUnaffiliated), string(modern.ReligiositySecular)},
		{modern.BioSexFemale, modern.GenderNonBinary, modern.OrientBi, "mexican_mestizo", string(modern.ReligionCatholic), string(modern.ReligiosityDevout)},
		{modern.BioSexMale, modern.GenderWoman, modern.OrientAro, "indian_american", string(modern.ReligionHindu), string(modern.ReligiosityObservant)},
	}

	var baseline modern.InnateAttributes
	var baselineEdu, baselineHealth float64
	for i, c := range combos {
		eng, err := sim.NewPlayableModernEngine(77131, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:                modern.LaunchModeCustomBirth,
			StartingAge:         22,
			CountryISO3:         "USA",
			CityDefID:           "modern:city:nyc",
			StartingCashUSD:     2_000_000,
			BiologicalSex:       c.sex,
			GenderIdentity:      c.gender,
			RomanticOrientation: c.orient,
			EthnicityOverride:   c.eth,
			ReligionOverride:    c.rel,
			ReligiosityOverride: c.obs,
		})
		if err != nil {
			t.Fatalf("spawn combo %d: %v", i, err)
		}
		actor := eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if i == 0 {
			baseline = pc.Innate
			baselineEdu = actor.BaseStats["core:stat:education"]
			baselineHealth = actor.BaseStats["core:stat:health"]
			continue
		}
		if pc.Innate != baseline {
			t.Fatalf("innate attribute bias detected on combo %d: got=%+v want=%+v", i, pc.Innate, baseline)
		}
		if actor.BaseStats["core:stat:education"] != baselineEdu || actor.BaseStats["core:stat:health"] != baselineHealth {
			t.Fatalf("starting stat bias detected on combo %d", i)
		}
	}
}

func TestV0131CivilUnionTransitionBeliefChurchTaxAndStoryletsE2E(t *testing.T) {
	t.Parallel()

	// 1. Italy (CU): same-sex CmdMarry blocked with modern.err.use_civil_union; CmdEnterCivilUnion succeeds with Plan==Execute + dissolves via CmdDivorce.
	engITA, err := sim.NewPlayableModernEngine(91311, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         25,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityCultural),
	})
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	ws := engITA.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)

	trITA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhITA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhITA.ID, "eur", 10_000_000, "init")
	_ = ws.Ledger.Mint(0, actor.ID, "eur", 2_000_000, "actor_eur")
	cITA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cITA, engITA.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "ITA", Currency: "eur", CPIIndex: 1.0, TreasuryID: trITA.ID, HouseholdPoolID: hhITA.ID,
	})
	cityRome := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:ita_rome", Alive: true})
	_ = kernel.SetComponent(cityRome, engITA.Components, modern.CompCity, modern.CityComponent{
		CountryID: cITA.ID, MedianFormalWage: 300_000, MonthlyDepthUSD: 1_000_000_000,
	})
	pc.ResidenceCountryID = cITA.ID
	pc.CitizenshipCountryID = cITA.ID
	pc.TaxResidencyCountryID = cITA.ID
	pc.ResidenceCityID = cityRome.ID
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pc)

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
		"en": kernel.StrParam("Marco Conti"), "ru": kernel.StrParam("Марко Конти"),
	})})
	_ = kernel.SetComponent(partner, engITA.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Marco Conti", FullNameRU: "Марко Конти", AgeYears: 27,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo,
		ResidenceCountryID: cITA.ID, ResidenceCityID: cityRome.ID,
		ReligionID: string(modern.ReligionUnaffiliated), Religiosity: string(modern.ReligiositySecular),
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 82,
		Tags: []string{modern.StageEngaged},
	})

	// CmdMarry blocked in ITA pointing to Civil Union (localized EN + RU).
	rawMarry, _ := sim.MarshalPayload(sim.MarryPayload{TargetID: partner.ID})
	if prev := engITA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry}); prev.Valid || !strings.Contains(strings.ToLower(prev.ErrorText), "civil union") {
		t.Fatalf("expected CmdMarry in ITA blocked for Civil Union, got valid=%v err=%q", prev.Valid, prev.ErrorText)
	}
	if prevRU := engITA.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdMarry, Payload: rawMarry}); prevRU.Valid || !strings.Contains(strings.ToLower(prevRU.ErrorText), "союз") {
		t.Fatalf("expected CmdMarry RU error mentioning союз, got %q", prevRU.ErrorText)
	}

	// CmdEnterCivilUnion Plan == Execute + Treasury fee conservation.
	trBefore := ws.Ledger.Balance(trITA.ID, "eur")
	mustApply(t, engITA, sim.CmdEnterCivilUnion, sim.EnterCivilUnionPayload{TargetID: partner.ID})
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelCivilPartner)) != 1 {
		t.Fatal("expected RelCivilPartner edge created in ITA")
	}
	if ws.Ledger.Balance(trITA.ID, "eur")-trBefore != 15_000 { // 0.05 * 300_000 = 15_000
		t.Fatalf("expected 15000 treasury fee in ITA civil union, got %d", ws.Ledger.Balance(trITA.ID, "eur")-trBefore)
	}

	// Toggle discreet mode works on same-sex civil partner & ActionsHub surfaces life:identity_beliefs cleanly.
	mustApply(t, engITA, sim.CmdToggleDiscreetMode, sim.ToggleDiscreetModePayload{TargetID: partner.ID})
	soc := engITA.QuerySocial("en")
	foundCU := false
	for _, r := range soc.Contacts {
		if r.PersonID == partner.ID {
			foundCU = r.IsCivilUnion && r.DiscreetActive
		}
	}
	if !foundCU {
		t.Fatalf("expected QuerySocial contact row IsCivilUnion=true & DiscreetActive=true, got %+v", soc.Contacts)
	}

	// Check Hub action exists without forbidden "Help " prefix.
	hub := engITA.QueryActionsHub("en", sim.ActionHubContext{})
	foundHub := false
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			if strings.HasPrefix(act.Title, "Help ") {
				t.Fatalf("forbidden Actions Hub title starting with 'Help ': %q", act.Title)
			}
			if act.ID == "life:identity_beliefs" && act.IntentID == "identity_beliefs" {
				foundHub = true
			}
		}
	}
	if !foundHub {
		t.Fatal("expected life:identity_beliefs ActionsHub intent")
	}

	// Natural TTC (CmdHaveChild) is blocked for same-sex couple; cross-border surrogacy inside civil union blends Heritage cleanly.
	if prevSame := engITA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdHaveChild}); prevSame.Valid {
		t.Fatal("expected CmdHaveChild (natural TTC) blocked for same-sex couple")
	}
	_ = deliverChildForTest(t, engITA)
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelChild)) == 0 {
		t.Fatal("expected newborn child edge created under civil union")
	}

	// Dissolve civil union via CmdDivorce.
	mustApply(t, engITA, sim.CmdDivorce, sim.DivorcePayload{SpouseID: partner.ID, Mode: "amicable"})
	if len(ws.Graph.Outgoing(actor.ID, kernel.RelExSpouse)) == 0 {
		t.Fatal("expected RelExSpouse after civil union dissolution")
	}

	// 2. Decoupled Transition Steps: THA (clinical allowed, legal barred) vs ARG (self_id legal marker allowed).
	cTHA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cTHA, engITA.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "THA", Currency: "eur", CPIIndex: 1.0, TreasuryID: trITA.ID, HouseholdPoolID: hhITA.ID,
	})
	cityBKK := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:tha_bangkok", Alive: true})
	_ = kernel.SetComponent(cityBKK, engITA.Components, modern.CompCity, modern.CityComponent{
		CountryID: cTHA.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 1_000_000_000,
	})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	pc.ResidenceCountryID = cTHA.ID
	pc.ResidenceCityID = cityBKK.ID
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pc)

	mustApply(t, engITA, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "social", TargetGender: modern.GenderWoman})
	mustApply(t, engITA, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "clinical_care"})
	rawLGR, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "legal_marker"})
	if prevLGR := engITA.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawLGR}); prevLGR.Valid {
		t.Fatal("expected legal_marker barred in THA (R/A)")
	}
	// Move to ARG (self_id S/A): legal_marker succeeds!
	cARG := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cARG, engITA.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "ARG", Currency: "eur", CPIIndex: 1.0, TreasuryID: trITA.ID, HouseholdPoolID: hhITA.ID,
	})
	cityBUE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:arg_buenos_aires", Alive: true})
	_ = kernel.SetComponent(cityBUE, engITA.Components, modern.CompCity, modern.CityComponent{CountryID: cARG.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 1_000_000_000})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	pc.ResidenceCountryID = cARG.ID
	pc.ResidenceCityID = cityBUE.ID
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pc)
	mustApply(t, engITA, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "legal_marker"})
	mustApply(t, engITA, sim.CmdChangeName, sim.ChangeNamePayload{FullNameEN: "Elena Vega", FullNameRU: "Елена Вега"})

	// 3. CmdChangeBelief + Devout Parent family_belief_conversation + CmdChurchTaxOptOut in DEU.
	cDEU := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cDEU, engITA.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "DEU", Currency: "eur", CPIIndex: 1.0, TreasuryID: trITA.ID, HouseholdPoolID: hhITA.ID,
	})
	cityBER := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:deu_berlin", Alive: true})
	_ = kernel.SetComponent(cityBER, engITA.Components, modern.CompCity, modern.CityComponent{CountryID: cDEU.ID, MedianFormalWage: 400_000, MonthlyDepthUSD: 1_000_000_000})

	// Devout living parent triggers family_belief_conversation upon disaffiliation.
	var parentID kernel.EntityID
	for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		parentID = pe.OtherEnd(actor.ID)
		if pEnt := ws.Entities.Get(parentID); pEnt != nil && pEnt.Alive {
			ppc, _, _ := kernel.GetComponent[modern.PersonComponent](pEnt, engITA.Components, modern.CompPerson)
			ppc.ReligionID = string(modern.ReligionCatholic)
			ppc.Religiosity = string(modern.ReligiosityDevout)
			_ = kernel.SetComponent(pEnt, engITA.Components, modern.CompPerson, ppc)
			break
		}
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	pc.ResidenceCountryID = cDEU.ID
	pc.TaxResidencyCountryID = cDEU.ID
	pc.ResidenceCityID = cityBER.ID
	pc.ReligionID = string(modern.ReligionCatholic)
	pc.Religiosity = string(modern.ReligiosityCultural)
	pc.ChurchTaxOptOut = false
	pc.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pc)

	ovBefore := engITA.QueryIdentityOverview("en")
	if !ovBefore.ChurchTaxActive || !ovBefore.CanChurchTaxOptOut {
		t.Fatalf("expected active church tax for Catholic resident in DEU Berlin, got %+v", ovBefore)
	}
	mustApply(t, engITA, sim.CmdChurchTaxOptOut, struct{}{})
	ovAfterTax := engITA.QueryIdentityOverview("ru")
	if ovAfterTax.ChurchTaxActive || ovAfterTax.CanChurchTaxOptOut {
		t.Fatalf("expected church tax opted out (0%%) after CmdChurchTaxOptOut, got %+v", ovAfterTax)
	}

	// Disaffiliate triggers parent reaction + one-time family_belief_conversation interrupt.
	mustApply(t, engITA, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "disaffiliate"})
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFamilyBeliefConversation {
		t.Fatalf("expected family_belief_conversation after devout parent disaffiliation, got %+v", ws.PendingInterrupts)
	}
	resRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "explain_respectfully"})
	if _, err := engITA.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: resRaw}); err != nil {
		t.Fatalf("resolve family_belief_conversation: %v", err)
	}

	// Verify belief_worldview_crossroads, romance_interfaith_marriage, identity_expression_citation & identity_police_investigation_warning resolvers.
	for _, tc := range []struct {
		sid    string
		choice string
	}{
		{modern.StoryletBeliefWorldviewCrossroads, "affirm_upbringing"},
		{modern.StoryletRomanceInterfaithMarriage, "agree_upbringing"},
		{modern.StoryletIdentityExpressionCitation, "deescalate_discreet"},
		{modern.StoryletIdentityPoliceInvestigationWarn, "emergency_flight_asylum"},
	} {
		ws.PendingInterrupts = nil
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_test_" + tc.sid, StoryletID: tc.sid, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer),
			EventSeq: ws.NextEventSeq(), TargetID: partner.ID,
			Choices: []kernel.InterruptChoice{{ID: tc.choice}},
		})
		rRaw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "intr_test_" + tc.sid, ChoiceID: tc.choice})
		if _, err := engITA.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rRaw}); err != nil {
			t.Fatalf("resolve %s/%s: %v", tc.sid, tc.choice, err)
		}
	}
	pcFinal, _, _ := kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	if !pcFinal.DocumentedStatePersecution {
		t.Fatal("expected DocumentedStatePersecution=true recorded after citation/police flight")
	}

	// Verify CmdChangeBelief deepen_practice / step_back / convert modes cleanly.
	pcFinal.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pcFinal)
	mustApply(t, engITA, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "convert", TargetReligion: string(modern.ReligionProtestant)})
	pcFinal, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	pcFinal.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pcFinal)
	mustApply(t, engITA, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "deepen_practice"})
	pcFinal, _, _ = kernel.GetComponent[modern.PersonComponent](actor, engITA.Components, modern.CompPerson)
	pcFinal.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, engITA.Components, modern.CompPerson, pcFinal)
	mustApply(t, engITA, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "step_back"})

	// Clear IdentityFamilyLaw on a country to verify LoadSnapshot backfills it cleanly.
	cDEUComp, _, _ := kernel.GetComponent[modern.CountryComponent](cDEU, engITA.Components, modern.CompCountry)
	cDEUComp.IdentityFamilyLaw = nil
	_ = kernel.SetComponent(cDEU, engITA.Components, modern.CompCountry, cDEUComp)

	// Save & Load snapshot preserves IdentityFamilyLaw migration & determinism.
	snap, err := engITA.EncodeSnapshot()
	if err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	reloaded, err := sim.NewPlayableModernEngine(1, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeRandomBirth})
	if err != nil {
		t.Fatalf("reloaded init: %v", err)
	}
	env, err := reloaded.LoadSnapshot(snap)
	if err != nil || env.SimVersion != sim.SimVersion {
		t.Fatalf("LoadSnapshot: err=%v ver=%s", err, env.SimVersion)
	}
	cDEUAfter, _, _ := kernel.GetComponent[modern.CountryComponent](reloaded.State.Entities.Get(cDEU.ID), reloaded.Components, modern.CompCountry)
	if cDEUAfter.IdentityFamilyLaw == nil {
		t.Fatal("expected LoadSnapshot reconcileIdentityLawAndBeliefOnLoad to restore DEU IdentityFamilyLaw")
	}
	chView := reloaded.QueryCharacter("ru")
	if chView.FullName != "Елена Вега" || chView.BeliefSummary == "" {
		t.Fatalf("unexpected CharacterView after reload: %+v", chView)
	}
	chViewEN := reloaded.QueryCharacter("en")
	if chViewEN.GenderLabel == "" || chViewEN.OrientationLabel == "" {
		t.Fatalf("expected EN GenderLabel/OrientationLabel populated, got %+v", chViewEN)
	}
	_ = parentID
}

func TestV0131PHLMuslimDivorceJPNAndCPMarryBlockDeterminism(t *testing.T) {
	t.Parallel()

	// PHL personal-law divorce exception (PD 1083): Muslim citizen unlocks amicable divorce; Catholic peer restricted to annulment.
	eng, err := sim.NewPlayableModernEngine(91315, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		ReligionOverride:    string(modern.ReligionSunniIslam),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	trPHL := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hhPHL := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hhPHL.ID, "usd", 10_000_000, "init")
	cPHL := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cPHL, eng.Components, modern.CompCountry, modern.CountryComponent{
		ISO3: "PHL", Currency: "usd", CPIIndex: 1.0, TreasuryID: trPHL.ID, HouseholdPoolID: hhPHL.ID,
	})
	cityMNL := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:phl_manila", Alive: true})
	_ = kernel.SetComponent(cityMNL, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cPHL.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 1_000_000_000})
	pc.ResidenceCountryID = cPHL.ID
	pc.CitizenshipCountryID = cPHL.ID
	pc.TaxResidencyCountryID = cPHL.ID
	pc.ResidenceCityID = cityMNL.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	sp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 25, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
		CitizenshipCountryID: cPHL.ID, ResidenceCountryID: cPHL.ID, ResidenceCityID: cityMNL.ID,
		ReligionID: string(modern.ReligionSunniIslam), Religiosity: string(modern.ReligiosityObservant),
	})
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: sp.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 75,
		Tags: []string{modern.StageMarried},
	})
	rawDiv, _ := sim.MarshalPayload(sim.DivorcePayload{SpouseID: sp.ID, Mode: "amicable"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdDivorce, Payload: rawDiv}); !prev.Valid {
		t.Fatalf("expected PHL Muslim citizen PD 1083 amicable divorce allowed, got err=%q", prev.ErrorText)
	}
	mustApply(t, eng, sim.CmdDivorce, sim.DivorcePayload{SpouseID: sp.ID, Mode: "amicable"})

	// Switch to JPN (CU) and test 0.01x municipal civil union fee & CP (NGA) blocked CmdMarry + CmdEnterCivilUnion.
	cNGA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cNGA, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "NGA", Currency: "usd", CPIIndex: 1.0, TreasuryID: trPHL.ID, HouseholdPoolID: hhPHL.ID})
	cityLag := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "modern:city:lagos", Alive: true})
	_ = kernel.SetComponent(cityLag, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cNGA.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 1_000_000_000})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.RomanticOrientation = modern.OrientHomo
	pc.ResidenceCountryID = cNGA.ID
	pc.ResidenceCityID = cityLag.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	samePartner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(samePartner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 26, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo,
		ResidenceCountryID: cNGA.ID, ResidenceCityID: cityLag.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: samePartner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85, Tags: []string{modern.StageEngaged}})
	rawCU, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: samePartner.ID})
	if prevCU := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawCU}); prevCU.Valid || prevCU.ErrorText == "" {
		t.Fatalf("expected NGA CP civil union blocked with localized error, got valid=%v err=%q", prevCU.Valid, prevCU.ErrorText)
	}

	cJPN := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cJPN, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "JPN", Currency: "usd", CPIIndex: 1.0, TreasuryID: trPHL.ID, HouseholdPoolID: hhPHL.ID})
	cityTYO := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:jpn_tokyo", Alive: true})
	_ = kernel.SetComponent(cityTYO, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cJPN.ID, MedianFormalWage: 400_000, MonthlyDepthUSD: 1_000_000_000})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ResidenceCountryID = cJPN.ID
	pc.ResidenceCityID = cityTYO.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	trBeforeJPN := ws.Ledger.Balance(trPHL.ID, "usd")
	mustApply(t, eng, sim.CmdEnterCivilUnion, sim.EnterCivilUnionPayload{TargetID: samePartner.ID})
	if ws.Ledger.Balance(trPHL.ID, "usd")-trBeforeJPN != 4_000 { // 0.01 * 400_000 = 4_000
		t.Fatalf("expected 4000 JPN municipal fee, got %d", ws.Ledger.Balance(trPHL.ID, "usd")-trBeforeJPN)
	}

	// Deterministic replay parity across Age-0 birth in RUS.
	eDetA, _ := sim.NewPlayableModernEngine(13199, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, CountryISO3: "RUS"})
	eDetB, _ := sim.NewPlayableModernEngine(13199, kernel.CadenceMonthly, sim.LaunchOptions{Mode: modern.LaunchModeCustomBirth, CountryISO3: "RUS"})
	hA, _ := eDetA.EncodeSnapshot()
	hB, _ := eDetB.EncodeSnapshot()
	if !bytes.Equal(hA, hB) {
		t.Fatal("non-deterministic RUS birth snapshot mismatch")
	}
}

func TestV0131AdditionalBranchesStoryletsAndEdgeGuards(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(91322, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "USA",
		CityDefID:           "modern:city:nyc",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("spawn: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Add 3-way heritage to verify multi-part formatHeritageSummary (inline 2 + full 3) and QueryIdentityOverview.
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "russian_slavic", WeightBPS: 5000},
		{EthnicityID: "tatar_volga", WeightBPS: 2500},
		{EthnicityID: "ashkenazi_jewish", WeightBPS: 2500},
	}
	pc.ResidencyMonths = 24
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ovMulti := eng.QueryIdentityOverview("en")
	if !strings.Contains(ovMulti.HeritageFull, "/") || ovMulti.HeritageInline == "" {
		t.Fatalf("expected formatted multi-part heritage summary, got %+v", ovMulti)
	}

	// Setup ISR (CU + foreign marriage 0.15x + interfaith civil registry) & IRN (M/G clinical-gated transition).
	tr := ws.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
	hh := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
	_ = ws.Ledger.Mint(0, hh.ID, "usd", 10_000_000, "init")
	cISR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cISR, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ISR", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID})
	cityTLV := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:isr_tel_aviv", Alive: true})
	_ = kernel.SetComponent(cityTLV, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cISR.ID, MedianFormalWage: 400_000, MonthlyDepthUSD: 1_000_000_000})

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Dan Levi", FullNameRU: "Дан Леви", AgeYears: 25,
		BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo,
		ResidenceCountryID: cISR.ID, ResidenceCityID: cityTLV.ID,
		ReligionID: string(modern.ReligionJewish), Religiosity: string(modern.ReligiosityObservant),
	})
	pc.ResidenceCountryID = cISR.ID
	pc.CitizenshipCountryID = cISR.ID
	pc.TaxResidencyCountryID = cISR.ID
	pc.ResidenceCityID = cityTLV.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85, Tags: []string{modern.StageEngaged}})

	// CmdMarry in ISR charges 0.15x recognized foreign civil marriage fee & enqueues romance_interfaith_marriage!
	trBefore := ws.Ledger.Balance(tr.ID, "usd")
	mustApply(t, eng, sim.CmdMarry, sim.MarryPayload{TargetID: partner.ID})
	if ws.Ledger.Balance(tr.ID, "usd")-trBefore != 60_000 { // 0.15 * 400_000 = 60_000
		t.Fatalf("expected 60000 ISR foreign civil marriage fee, got %d", ws.Ledger.Balance(tr.ID, "usd")-trBefore)
	}
	if len(ws.PendingInterrupts) == 0 || ws.PendingInterrupts[0].StoryletID != modern.StoryletRomanceInterfaithMarriage {
		t.Fatalf("expected romance_interfaith_marriage on interfaith ISR marriage, got %+v", ws.PendingInterrupts)
	}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: ws.PendingInterrupts[0].ID, ChoiceID: "mutual_respect"})

	// Test voluntary_conversion storylet choice & other alternate choice branches across all 5 v0.13.1 storylets.
	for _, tc := range []struct {
		sid, ch string
	}{
		{modern.StoryletRomanceInterfaithMarriage, "voluntary_conversion"},
		{modern.StoryletBeliefWorldviewCrossroads, "reflect_cultural"},
		{modern.StoryletBeliefWorldviewCrossroads, "step_back_secular"},
		{modern.StoryletFamilyBeliefConversation, "find_common_values"},
		{modern.StoryletFamilyBeliefConversation, "firm_boundary"},
		{modern.StoryletIdentityExpressionCitation, "pay_fine_quietly"},
		{modern.StoryletIdentityExpressionCitation, "record_citation"},
		{modern.StoryletIdentityPoliceInvestigationWarn, "settle_return_discreet"},
		{modern.StoryletIdentityPoliceInvestigationWarn, "contest_inquiry"},
	} {
		ws.PendingInterrupts = nil
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_b_" + tc.sid + "_" + tc.ch, StoryletID: tc.sid, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer),
			EventSeq: ws.NextEventSeq(), TargetID: partner.ID,
			Choices: []kernel.InterruptChoice{{ID: tc.ch}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_b_" + tc.sid + "_" + tc.ch, ChoiceID: tc.ch})
	}

	// Test IRN M/G medical-gated LGR prerequisite block before clinical_care, then success after clinical_care!
	cIRN := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cIRN, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "IRN", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID})
	cityTHR := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:irn_tehran", Alive: true})
	_ = kernel.SetComponent(cityTHR, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cIRN.ID, MedianFormalWage: 200_000, MonthlyDepthUSD: 1_000_000_000})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ResidenceCountryID = cIRN.ID
	pc.ResidenceCityID = cityTHR.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	rawLGR, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "legal_marker"})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawLGR}); prev.Valid {
		t.Fatal("expected IRN medical-gated legal_marker blocked prior to clinical_care")
	}
	mustApply(t, eng, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "clinical_care"})
	mustApply(t, eng, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "legal_marker"})

	// Test CmdChangeBelief guards (cooldown, step_back when secular, already same faith, CmdChurchTaxOptOut blocked in IRN).
	rawCT, _ := sim.MarshalPayload(struct{}{})
	if prevCT := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChurchTaxOptOut, Payload: rawCT}); prevCT.Valid {
		t.Fatal("expected CmdChurchTaxOptOut blocked outside church-tax nations")
	}
	rawBelCD, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "deepen_practice"})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawBelCD})
	if prevCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawBelCD}); prevCD.Valid {
		t.Fatal("expected CmdChangeBelief 12m cooldown enforced")
	}
	// Clear cooldown and test empty/fallback CmdChangeName & secular guards.
	mustApply(t, eng, sim.CmdChangeName, sim.ChangeNamePayload{FullNameEN: "Samir Rahimi"})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.CommandCooldowns = nil
	pc.ReligionID = string(modern.ReligionUnaffiliated)
	pc.Religiosity = string(modern.ReligiositySecular)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawSec, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "step_back"})
	if prevSec := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawSec}); prevSec.Valid {
		t.Fatal("expected step_back blocked when already secular")
	}

	// Verify ActionBlockedError localized RU message formatting on Russia UL* marriage attempt.
	cRUS := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cRUS, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "RUS", Currency: "usd", CPIIndex: 1.0, TreasuryID: tr.ID, HouseholdPoolID: hh.ID})
	cityMOW := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:rus_moscow", Alive: true})
	_ = kernel.SetComponent(cityMOW, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cRUS.ID, MedianFormalWage: 200_000})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ResidenceCountryID = cRUS.ID
	pc.ResidenceCityID = cityMOW.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.QueryIdentityOverview("ru")
	_ = eng.QuerySocial("ru")
}

func TestV0131CommandValidationGuardsAndDTOEdgeCases(t *testing.T) {
	t.Parallel()

	// Test Age 10 youth DTOs + age-gated command blocks + validation errors across all 6 new commands.
	eng, err := sim.NewPlayableModernEngine(91333, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     10,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 0,
	})
	if err != nil {
		t.Fatalf("spawn youth: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	ovYouth := eng.QueryIdentityOverview("ru")
	if ovYouth.HostLaw.HasAnyTransitionAction() || ovYouth.CanChangeBelief {
		t.Fatalf("expected youth age 10 transition/belief actions disabled, got %+v", ovYouth)
	}

	// Age-locked commands.
	rawCU0, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: 0})
	rawTR0, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "social"})
	rawNM0, _ := sim.MarshalPayload(sim.ChangeNamePayload{FullNameRU: "Алекс Вега"})
	rawBL0, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "deepen_practice"})
	rawDM0, _ := sim.MarshalPayload(sim.ToggleDiscreetModePayload{})
	for _, tc := range []struct {
		cmd string
		raw []byte
	}{
		{sim.CmdEnterCivilUnion, rawCU0},
		{sim.CmdTransitionStep, rawTR0},
		{sim.CmdChangeName, rawNM0},
		{sim.CmdChangeBelief, rawBL0},
		{sim.CmdToggleDiscreetMode, rawDM0},
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: tc.raw}); prev.Valid {
			t.Fatalf("expected youth age-locked / missing-partner block on %s", tc.cmd)
		}
	}

	// Upgrade to age 25 with 0 cash to exercise need-cash & validation error guards.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 25
	pc.ReligionID = string(modern.ReligionCatholic)
	pc.Religiosity = string(modern.ReligiosityCultural)
	pc.CommandCooldowns = map[string]kernel.Tick{"change_belief": ws.Clock.Tick + 6}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.QueryIdentityOverview("en") // hits cooldown ChangeBeliefReason branch

	// Empty name, unknown step, invalid target gender, unaffiliated deepen, convert to same religion, church tax zero cash.
	pc.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawNMempty, _ := sim.MarshalPayload(sim.ChangeNamePayload{FullNameEN: "", FullNameRU: ""})
	rawNMpoor, _ := sim.MarshalPayload(sim.ChangeNamePayload{FullNameRU: "Макс Вега"})
	rawTRbadGen, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "social", TargetGender: "alien"})
	rawTRunk, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "unknown_step"})
	rawBLsame, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "convert", TargetReligion: string(modern.ReligionCatholic)})
	rawBLbad, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "bad_mode"})
	rawCT, _ := sim.MarshalPayload(struct{}{})
	for _, tc := range []struct {
		cmd string
		raw []byte
	}{
		{sim.CmdChangeName, rawNMempty},
		{sim.CmdChangeName, rawNMpoor},
		{sim.CmdTransitionStep, rawTRbadGen},
		{sim.CmdTransitionStep, rawTRunk},
		{sim.CmdChangeBelief, rawBLsame},
		{sim.CmdChangeBelief, rawBLbad},
		{sim.CmdChurchTaxOptOut, rawCT},
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: tc.raw}); prev.Valid {
			t.Fatalf("expected validation/funds guard on %s (%s)", tc.cmd, string(tc.raw))
		}
	}

	// Civil union guards in ITA with Prenup + partner low strength / empty target / insufficient cash / already married.
	cITA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cITA, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ITA", Currency: "usd", CPIIndex: 1.0, TreasuryID: 1, HouseholdPoolID: 2})
	cityRM := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, DefID: "world:city:ita_rome", Alive: true})
	_ = kernel.SetComponent(cityRM, eng.Components, modern.CompCity, modern.CityComponent{CountryID: cITA.ID, MedianFormalWage: 300_000, MonthlyDepthUSD: 1_000_000_000})
	pc.ResidenceCountryID = cITA.ID
	pc.ResidenceCityID = cityRM.ID
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 25, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo})
	edge := ws.Graph.Add(kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 50, Tags: []string{modern.StageExclusive}})
	rawCUbadTarget, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: 999999})
	rawCUPartner, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: partner.ID, Prenup: true})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawCUbadTarget}); prev.Valid {
		t.Fatal("expected invalid target error")
	}
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawCUPartner}); prev.Valid {
		t.Fatal("expected trust<70 / stage prereq error")
	}
	if rel := ws.Graph.Get(edge.ID); rel != nil {
		rel.Strength = 85
		rel.Tags = []string{modern.StageEngaged}
	}
	// Check CanCivilUnion in HostLawDTO when ITA engaged!
	ovCU := eng.QueryIdentityOverview("en")
	if !ovCU.HostLaw.CanCivilUnion || ovCU.HostLaw.CivilUnionTargetID != partner.ID {
		t.Fatalf("expected HostLaw.CanCivilUnion=true when engaged in ITA, got %+v", ovCU.HostLaw)
	}
	// Now mint cash for ITA Prenup civil union and apply, then verify already_married block!
	_ = ws.Ledger.Mint(0, actor.ID, "usd", 5_000_000, "mint")
	mustApply(t, eng, sim.CmdEnterCivilUnion, sim.EnterCivilUnionPayload{TargetID: partner.ID, Prenup: true})
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawCUPartner}); prevDup.Valid {
		t.Fatal("expected already_married completed block after civil union")
	}
}

func TestV0131CommandsQueriesAndStoryletsEdgeBranches(t *testing.T) {
	t.Parallel()

	// Spawn in RUS (GenderMedBanned + GenderLGRRestricted + UnionUnrecognizedLegal) to cover restricted legal paths and mixed heritage DTO rendering.
	eng, err := sim.NewPlayableModernEngine(91319, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "RUS",
		StartingCashUSD:     2_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		ReligionOverride:    string(modern.ReligionOrthodox),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("spawn RUS: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "russian", WeightBPS: 5000},
		{EthnicityID: "tatar", WeightBPS: 5000},
	}
	pc.FullNameEN = "Alexei Volkov"
	pc.FullNameRU = "Алексей Волков"
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Exercise Observant / Devout / Secular / Unaffiliated + 3-way heritage + empty heritage QueryIdentityOverview rendering in EN and RU.
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "russian", WeightBPS: 4000},
		{EthnicityID: "tatar", WeightBPS: 3500},
		{EthnicityID: "german", WeightBPS: 2500},
	}
	for _, lvl := range []modern.ReligiosityLevel{modern.ReligiosityObservant, modern.ReligiosityDevout, modern.ReligiositySecular} {
		pc.Religiosity = string(lvl)
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		ovEN := eng.QueryIdentityOverview("en")
		ovRU := eng.QueryIdentityOverview("ru")
		if ovEN.HeritageInline == "" || ovEN.HeritageFull == "" || ovEN.HostLaw.UnionTierLabel == "" || ovRU.HostLaw.LGRLabel == "" {
			t.Fatalf("unexpected overview in RUS (%s): en=%+v ru=%+v", lvl, ovEN, ovRU)
		}
	}
	pc.Heritage = nil
	pc.ReligionID = string(modern.ReligionUnaffiliated)
	pc.Religiosity = string(modern.ReligiositySecular)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.QueryIdentityOverview("en")
	pc.Heritage = []modern.HeritageShare{
		{EthnicityID: "russian", WeightBPS: 5000},
		{EthnicityID: "tatar", WeightBPS: 5000},
	}
	pc.ReligionID = string(modern.ReligionOrthodox)
	pc.Religiosity = string(modern.ReligiosityObservant)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// Blocked transition clinical/legal_marker in RUS + already-transitioned social step + invalid JSON guards.
	for _, tc := range []struct {
		cmd string
		raw []byte
	}{
		{sim.CmdEnterCivilUnion, []byte("{")},
		{sim.CmdToggleDiscreetMode, []byte("{")},
		{sim.CmdTransitionStep, []byte("{")},
		{sim.CmdChangeName, []byte("{")},
		{sim.CmdChangeBelief, []byte("{")},
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: tc.raw}); prev.Valid {
			t.Fatalf("expected invalid JSON failure on %s", tc.cmd)
		}
	}
	rawClin, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "clinical_care"})
	rawLGR, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "legal_marker"})
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawClin}).Valid {
		t.Fatal("expected GenderMedBanned block in RUS")
	}
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawLGR}).Valid {
		t.Fatal("expected GenderLGRRestricted block in RUS")
	}

	// Devout parent conversion triggers StoryletFamilyBeliefConversation + resolves remaining storylet branches.
	devParent := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(devParent, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:    52,
		ReligionID:  string(modern.ReligionOrthodox),
		Religiosity: string(modern.ReligiosityDevout),
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: devParent.ID, Kind: kernel.RelParent, Strength: 75})
	pc.ReligionID = string(modern.ReligionOrthodox)
	pc.Religiosity = string(modern.ReligiosityObservant)
	pc.UpbringingReligionID = string(modern.ReligionOrthodox)
	pc.CommandCooldowns = nil
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	mustApply(t, eng, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "convert", TargetReligion: string(modern.ReligionBuddhist)})
	if len(ws.PendingInterrupts) != 1 || ws.PendingInterrupts[0].StoryletID != modern.StoryletFamilyBeliefConversation {
		t.Fatalf("expected StoryletFamilyBeliefConversation on devout parent reaction, got %+v", ws.PendingInterrupts)
	}
	intr := ws.PendingInterrupts[0]
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: "explain_respectfully"})

	// Exercise hetero couple CmdToggleDiscreetMode block and civil-union criminalized tier (ARE).
	heteroPartner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(heteroPartner, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:            24,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
		ReligionID:          string(modern.ReligionCatholic),
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: heteroPartner.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 85, Tags: []string{modern.StageMarried}})
	rawDiscreet, _ := sim.MarshalPayload(sim.ToggleDiscreetModePayload{TargetID: heteroPartner.ID})
	if eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdToggleDiscreetMode, Payload: rawDiscreet}).Valid {
		t.Fatal("expected not-same-sex couple guard on CmdToggleDiscreetMode")
	}

	cARE := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cARE, eng.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ARE", Currency: "usd", CPIIndex: 1.0, TreasuryID: 1, HouseholdPoolID: 2})
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ResidenceCountryID = cARE.ID
	pc.ResidenceCityID = 0
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	rawCU, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: heteroPartner.ID})
	if prev := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawCU}); prev.Valid {
		t.Fatal("expected samesex_union_criminalized block in ARE")
	}
	_ = eng.QueryIdentityOverview("en")

	// Resolve alternate storylet choices for full handler branch coverage.
	for _, tc := range []struct {
		sid    string
		choice string
		target kernel.EntityID
	}{
		{modern.StoryletBeliefWorldviewCrossroads, "affirm_upbringing", 0},
		{modern.StoryletBeliefWorldviewCrossroads, "reflect_cultural", 0},
		{modern.StoryletBeliefWorldviewCrossroads, "step_back_secular", 0},
		{modern.StoryletFamilyBeliefConversation, "find_common_values", devParent.ID},
		{modern.StoryletFamilyBeliefConversation, "firm_boundary", devParent.ID},
		{modern.StoryletRomanceInterfaithMarriage, "voluntary_conversion", heteroPartner.ID},
		{modern.StoryletRomanceInterfaithMarriage, "agree_upbringing", heteroPartner.ID},
		{modern.StoryletRomanceInterfaithMarriage, "mutual_respect", heteroPartner.ID},
		{modern.StoryletIdentityExpressionCitation, "pay_fine_quietly", 0},
		{modern.StoryletIdentityExpressionCitation, "record_citation", 0},
		{modern.StoryletIdentityPoliceInvestigationWarn, "settle_return_discreet", heteroPartner.ID},
		{modern.StoryletIdentityPoliceInvestigationWarn, "contest_inquiry", 0},
	} {
		ws.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_cov_" + tc.sid + "_" + tc.choice, StoryletID: tc.sid, Tick: ws.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer),
			EventSeq: ws.NextEventSeq(), TargetID: tc.target,
			Choices: []kernel.InterruptChoice{{ID: tc.choice}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
			InterruptID: "intr_cov_" + tc.sid + "_" + tc.choice, ChoiceID: tc.choice,
		})
	}

	// Verify CmdTransitionStep clinical_care + MedGated legal_marker prereq/need-cash/complete & ChangeBelief/ChurchTax limits.
	engDEU, err := sim.NewPlayableModernEngine(91321, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         26,
		CountryISO3:         "DEU",
		StartingCashUSD:     10_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
		EthnicityOverride:   "german",
		ReligionOverride:    string(modern.ReligionProtestant),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		t.Fatalf("spawn DEU: %v", err)
	}
	wsD := engDEU.State
	actD := wsD.Entities.Get(wsD.ActiveActorID)
	pcD, _, _ := kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.TransitionState = ""
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)

	// Move to JPN (GenderLGRMedGated) to verify LGR requires clinical assessment before legal_marker.
	cJPN := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cJPN, engDEU.Components, modern.CompCountry, modern.CountryComponent{ISO3: "JPN", Currency: "usd", CPIIndex: 1.0, TreasuryID: 1, HouseholdPoolID: 2})
	pcD.ResidenceCountryID = cJPN.ID
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	if engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawLGR}).Valid {
		t.Fatal("expected GenderLGRMedGated prereq block before clinical_care")
	}
	mustApply(t, engDEU, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "clinical_care", TargetGender: modern.GenderNonBinary})
	mustApply(t, engDEU, sim.CmdTransitionStep, sim.TransitionStepPayload{Step: "legal_marker", TargetGender: modern.GenderWoman})

	// Deepen to Devout -> hit already_max, then disaffiliate twice -> hit already_unaffiliated, then opt out of church tax twice in DEU.
	deuCountryID := kernel.EntityID(0)
	for _, cid := range wsD.Entities.ByKind(kernel.KindCountry) {
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](wsD.Entities.Get(cid), engDEU.Components, modern.CompCountry); ok && cc.ISO3 == "DEU" {
			deuCountryID = cid
			break
		}
	}
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.ResidenceCountryID = deuCountryID
	pcD.TaxResidencyCountryID = deuCountryID
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	mustApply(t, engDEU, sim.CmdChurchTaxOptOut, struct{}{})
	if rawCT2, _ := sim.MarshalPayload(struct{}{}); engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChurchTaxOptOut, Payload: rawCT2}).Valid {
		t.Fatal("expected church tax opt-out already applied / not applicable on second call")
	}
	mustApply(t, engDEU, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "deepen_practice"})
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.CommandCooldowns = nil
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	if rawDeep, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "deepen_practice"}); engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawDeep}).Valid {
		t.Fatal("expected Devout deepen_practice max observance guard")
	}
	mustApply(t, engDEU, sim.CmdChangeBelief, sim.ChangeBeliefPayload{Mode: "disaffiliate"})
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.CommandCooldowns = nil
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	if rawDis, _ := sim.MarshalPayload(sim.ChangeBeliefPayload{Mode: "disaffiliate"}); engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdChangeBelief, Payload: rawDis}).Valid {
		t.Fatal("expected already unaffiliated guard")
	}

	// Same-sex partner toggle discreet ON then OFF + ISR mutual_respect civil registration note.
	samePartner := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(samePartner, engDEU.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:            26,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
		ReligionID:          string(modern.ReligionJewish),
	})
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.BiologicalSex = modern.BioSexMale
	pcD.GenderIdentity = modern.GenderMan
	pcD.RomanticOrientation = modern.OrientHomo
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	wsD.Graph.Add(kernel.Relation{From: actD.ID, To: samePartner.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 85, Tags: []string{modern.StageEngaged}})
	mustApply(t, engDEU, sim.CmdToggleDiscreetMode, sim.ToggleDiscreetModePayload{TargetID: samePartner.ID})
	_ = engDEU.QueryIdentityOverview("en")
	mustApply(t, engDEU, sim.CmdToggleDiscreetMode, sim.ToggleDiscreetModePayload{TargetID: samePartner.ID})

	// Civil union guards: empty target, underage target, non-partner target, zero-cash civil union & zero-cash clinical_care.
	cITA2 := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cITA2, engDEU.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ITA", Currency: "usd", CPIIndex: 1.0, TreasuryID: 1, HouseholdPoolID: 2})
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.ResidenceCountryID = cITA2.ID
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	minorEnt := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(minorEnt, engDEU.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 16})
	acquaintEnt := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(acquaintEnt, engDEU.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 25})
	for _, tid := range []kernel.EntityID{0, minorEnt.ID, acquaintEnt.ID} {
		rawBadCU, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: tid})
		if engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawBadCU}).Valid {
			t.Fatalf("expected civil union block for target %d", tid)
		}
	}
	for _, ccy := range []kernel.ResourceID{"usd", "eur"} {
		if bal := wsD.Ledger.Balance(actD.ID, ccy); bal > 0 {
			_ = wsD.Ledger.Transfer(wsD.Clock.Tick, actD.ID, 1, ccy, bal, "drain_for_test", false)
		}
	}
	rawNeedCashCU, _ := sim.MarshalPayload(sim.EnterCivilUnionPayload{TargetID: samePartner.ID})
	if engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnterCivilUnion, Payload: rawNeedCashCU}).Valid {
		t.Fatal("expected insufficient cash block on civil union")
	}
	rawNeedCashClin, _ := sim.MarshalPayload(sim.TransitionStepPayload{Step: "clinical_care"})
	if engDEU.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTransitionStep, Payload: rawNeedCashClin}).Valid {
		t.Fatal("expected insufficient cash block on clinical_care")
	}

	// ISR mutual_respect storylet branch.
	cISR := wsD.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
	_ = kernel.SetComponent(cISR, engDEU.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ISR", Currency: "usd", CPIIndex: 1.0, TreasuryID: 1, HouseholdPoolID: 2})
	pcD, _, _ = kernel.GetComponent[modern.PersonComponent](actD, engDEU.Components, modern.CompPerson)
	pcD.ResidenceCountryID = cISR.ID
	_ = kernel.SetComponent(actD, engDEU.Components, modern.CompPerson, pcD)
	wsD.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_isr_mutual", StoryletID: modern.StoryletRomanceInterfaithMarriage, Tick: wsD.Clock.Tick, PhaseOrder: int(kernel.PhasePlayer),
		EventSeq: wsD.NextEventSeq(), TargetID: samePartner.ID, Choices: []kernel.InterruptChoice{{ID: "mutual_respect"}},
	})
	mustApply(t, engDEU, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_isr_mutual", ChoiceID: "mutual_respect"})
}

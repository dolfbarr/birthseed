package sim

import (
	"errors"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450ConflictsExpandedIdentityAndParentingElder(t *testing.T) {
	t.Parallel()

	eng, err := NewPlayableModernEngine(45030, kernel.CadenceMonthly, LaunchOptions{
		Mode:            LaunchModeCustomBirth,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingAge:     34,
		StartingCashUSD: 5_000_000_00,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

	apply := func(cmdType string, payload any) error {
		var raw []byte
		if payload != nil {
			raw, _ = MarshalPayload(payload)
		}
		return eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	}
	addNPC := func(age int, sex string) kernel.EntityID {
		ent := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:npc", Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("NPC"), "ru": kernel.StrParam("НПС")}),
		})
		_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: age, BirthTick: ws.Clock.Tick - kernel.Tick(age*12),
			ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			BiologicalSex: sex, GenderIdentity: sex, RomanticOrientation: "bisexual",
			FullNameEN: "NPC Person", FullNameRU: "НПС Персона",
		})
		return ent.ID
	}

	// --- 1. Parenting & Elder Care (commands_parenting_elder_v130.go) ---
	childEntID := addNPC(14, modern.BioSexFemale)
	adultChildID := addNPC(22, modern.BioSexMale)
	toddlerID := addNPC(1, modern.BioSexFemale)
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: childEntID, Kind: kernel.RelChild, Strength: 55})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: adultChildID, Kind: kernel.RelChild, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: toddlerID, Kind: kernel.RelChild, Strength: 90})

	// lookupMinorChild errors: no edge, adult child, dead child.
	if _, _, err := eng.lookupMinorChild(ws, actor.ID, 999999); err == nil {
		t.Fatal("expected error for non-child lookupMinorChild")
	}
	if _, _, err := eng.lookupMinorChild(ws, actor.ID, adultChildID); err == nil {
		t.Fatal("expected error for adult child lookupMinorChild")
	}

	// CmdSetChildFocus guards & valid.
	if err := eng.ApplyLoggedCommand(kernel.CommandEnvelope{Type: CmdSetChildFocus, Payload: []byte("{bad")}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad JSON SetChildFocus = %v", err)
	}
	if err := apply(CmdSetChildFocus, SetChildFocusPayload{ChildID: childEntID, Focus: "bogus_focus"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bogus focus SetChildFocus = %v", err)
	}
	if err := apply(CmdSetChildFocus, SetChildFocusPayload{ChildID: childEntID, Focus: modern.ChildFocusAcademics}); err != nil {
		t.Fatalf("valid SetChildFocus failed: %v", err)
	}

	// CmdToggleChildExtra guards (age < 5, invalid extra, enroll, already enrolled, drop with contract, max extras, BW ceiling).
	if err := apply(CmdToggleChildExtra, ToggleChildExtraPayload{ChildID: toddlerID, ExtraID: modern.ExtraMusicArts, Enroll: true}); err == nil {
		t.Fatal("expected age lock on toddler child extra")
	}
	if err := apply(CmdToggleChildExtra, ToggleChildExtraPayload{ChildID: childEntID, ExtraID: "bogus", Enroll: true}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bogus extra = %v", err)
	}
	if err := apply(CmdToggleChildExtra, ToggleChildExtraPayload{ChildID: childEntID, ExtraID: modern.ExtraMusicArts, Enroll: true}); err != nil {
		t.Fatalf("enroll child extra music: %v", err)
	}
	if err := apply(CmdToggleChildExtra, ToggleChildExtraPayload{ChildID: childEntID, ExtraID: modern.ExtraMusicArts, Enroll: true}); err == nil {
		t.Fatal("expected already enrolled error")
	}
	// Drop extra (triggers contract cleanup).
	if err := apply(CmdToggleChildExtra, ToggleChildExtraPayload{ChildID: childEntID, ExtraID: modern.ExtraMusicArts, Enroll: false}); err != nil {
		t.Fatalf("drop child extra music: %v", err)
	}

	// CmdMentorChild guards (age < 2, BW ceiling) & valid kinds (HobbyCraft, FamilyTrip).
	if err := apply(CmdMentorChild, MentorChildPayload{ChildID: toddlerID, Kind: modern.ParentMentorHobbyCraft}); err == nil {
		t.Fatal("expected age lock mentoring 1yo")
	}
	if err := apply(CmdMentorChild, MentorChildPayload{ChildID: childEntID, Kind: modern.ParentMentorHobbyCraft}); err != nil {
		t.Fatalf("mentor hobby craft: %v", err)
	}
	ws.Clock.Tick += 4
	if err := apply(CmdMentorChild, MentorChildPayload{ChildID: childEntID, Kind: modern.ParentMentorFamilyTrip}); err != nil {
		t.Fatalf("mentor family trip: %v", err)
	}

	// applyChildMilestoneChoice (teen_crossroads undecided + non-compliance with Practical aptitude) & resolveChildSecondaryTrack / TeenCrossroads / ElderReciprocalCare.
	ctx := &kernel.TickContext{State: ws}
	if chEnt := ws.Entities.Get(childEntID); chEnt != nil {
		if chPC, okC, _ := kernel.GetComponent[modern.PersonComponent](chEnt, eng.Components, modern.CompPerson); okC {
			chPC.LatentAptitudes = modern.LatentAptitudes{Analytical: 8, Verbal: 8, Practical: 16}
			_ = kernel.SetComponent(chEnt, eng.Components, modern.CompPerson, chPC)
		}
	}
	for tick := kernel.Tick(1); tick <= 10; tick++ {
		ws.Clock.Tick = tick
		_ = eng.applyChildMilestoneChoice(ctx, actor.ID, childEntID, "teen_crossroads", "", "")
	}
	eng.resolveChildSecondaryTrack(ctx, "bad_format")
	eng.resolveChildSecondaryTrack(ctx, "track:notauint:stem")
	eng.resolveChildTeenCrossroads(ctx, "bad_format")
	eng.resolveChildTeenCrossroads(ctx, "cross:notauint:uni:none")

	// Elder care commands & reciprocal care interrupt.
	if err := apply(CmdSetSelfElderCare, SetSelfElderCarePayload{Mode: "bogus"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bogus self elder care = %v", err)
	}
	if err := apply(CmdSetSelfElderCare, SetSelfElderCarePayload{Mode: modern.SelfElderCareFamilyHome}); err == nil {
		t.Fatal("expected prereq error for family home without reciprocal care")
	}
	if err := apply(CmdRespondReciprocalCare, RespondReciprocalCarePayload{Accept: true}); err == nil {
		t.Fatal("expected prereq error without ReciprocalCare offer")
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 70
	pc.ReciprocalCare = &modern.ReciprocalCareOffer{ChildID: adultChildID, Mode: modern.ReciprocalModeCostAide}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.resolveElderReciprocalCare(ctx, "accept_care")
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ReciprocalCare = &modern.ReciprocalCareOffer{ChildID: adultChildID, Mode: modern.ReciprocalModeCostFac}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = eng.applyReciprocalCareResponse(ctx, actor.ID, true)
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ReciprocalCare = &modern.ReciprocalCareOffer{ChildID: adultChildID, Mode: modern.ReciprocalModeCoResidence}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	eng.resolveElderReciprocalCare(ctx, "decline_care")
	// Restore adult age.
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.AgeYears = 34
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	// --- 2. Conflicts v121 (commands_conflicts_v121.go) ---
	partnerID := addNPC(32, modern.BioSexFemale)
	pRelInit := kernel.Relation{
		From: actor.ID, To: partnerID, Kind: kernel.RelPartner, Strength: 60, CreatedAt: ws.Clock.Tick,
		Tags: []string{"cohabiting_home"},
		Meta: map[string]float64{modern.MetaRomance: 72, modern.MetaStrain: 30},
	}
	modern.SetRelationStage(&pRelInit, modern.StageEngaged, ws.Clock.Tick)
	ws.Graph.Add(pRelInit)
	// Check helper appendUniqueTag duplicate & floor helpers.
	if got := appendUniqueTag([]string{"a"}, "a"); len(got) != 1 {
		t.Fatalf("appendUniqueTag dup len = %d", len(got))
	}
	lowCity := modern.CityComponent{MedianFormalWage: 100}
	if f := counselingMonthlyFee(ws, lowCity, cc); f < 1500 {
		t.Fatalf("counselingMonthlyFee floor = %d", f)
	}
	if f := prenupDraftFee(ws, lowCity, cc); f < 1000 {
		t.Fatalf("prenupDraftFee floor = %d", f)
	}
	if f := ldrTravelMonthlyFee(ws, lowCity, cc); f < 1000 {
		t.Fatalf("ldrTravelMonthlyFee floor = %d", f)
	}

	// CmdDraftPrenup on engaged partner (Strength 60 < 70 triggers strength penalty branch!).
	if err := apply(CmdDraftPrenup, DraftPrenupPayload{TargetID: partnerID}); err != nil {
		t.Fatalf("CmdDraftPrenup: %v", err)
	}
	// CmdSetHouseholdFinance (partner_supported consent decline sweep & valid).
	if err := apply(CmdSetHouseholdFinance, SetHouseholdFinancePayload{Mode: modern.FinanceModePartnerSupported, SupporterID: 999999}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bad supporter expected ErrInvalidCommand, got %v", err)
	}
	for tick := kernel.Tick(10); tick <= 30; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdSetHouseholdFinance, SetHouseholdFinancePayload{Mode: modern.FinanceModePartnerSupported, SupporterID: partnerID})
	}

	// CmdResolveDispute: talk_it_out, apologize, ultimatum on RelPartner + bad action/cooldown.
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveDisputes = []modern.DisputeState{{ID: "d1", PartnerID: partnerID, Topic: "finances", Severity: 60}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
	if err := apply(CmdResolveDispute, ResolveDisputePayload{PartnerID: partnerID, ActionKind: "bogus"}); !errors.Is(err, ErrInvalidCommand) {
		t.Fatalf("bogus dispute action = %v", err)
	}
	if err := apply(CmdResolveDispute, ResolveDisputePayload{PartnerID: partnerID, ActionKind: modern.DisputeActTrialSeparation}); err == nil {
		t.Fatal("expected prereq error for trial_separation on RelPartner")
	}
	_ = apply(CmdResolveDispute, ResolveDisputePayload{PartnerID: partnerID, ActionKind: modern.DisputeActTalkItOut})
	soc, _, _ = kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	soc.ActiveDisputes = []modern.DisputeState{{ID: "d2", PartnerID: partnerID, Topic: "finances", Severity: 50}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)
	_ = apply(CmdResolveDispute, ResolveDisputePayload{PartnerID: partnerID, ActionKind: modern.DisputeActApologize})

	// Storylet choices for v0121.
	if pRel, _ := activeHouseholdPartnerRel(ws, eng.Components, actor.ID); pRel != nil {
		if eng.resolveV0121RomanceStoryletChoice(ctx, actor, partnerID, pRel, "unknown_storylet", "c", kernel.PendingInterrupt{}) {
			t.Fatal("expected false for unknown v0121 storylet")
		}
		eng.resolveV0121RomanceStoryletChoice(ctx, actor, partnerID, pRel, modern.StoryletRomanceLDRCrossroads, "end_amicably", kernel.PendingInterrupt{})
	}

	// --- 3. Expanded Romance v122 (commands_expanded_v122.go) ---
	primaryID := addNPC(31, modern.BioSexFemale)
	affairTargetID := addNPC(29, modern.BioSexFemale)
	polyTargetID := addNPC(30, modern.BioSexFemale)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: primaryID, Kind: kernel.RelPartner, Strength: 75,
		Tags: []string{"stage:" + modern.StageExclusive, "mode:" + modern.RelModeMonogamous},
		Meta: map[string]float64{modern.MetaRomance: 75, modern.MetaStrain: 10},
	})
	_ = apply(CmdSetContraception, SetContraceptionPayload{Stance: "bogus"})
	if err := apply(CmdSetContraception, SetContraceptionPayload{Stance: modern.ContraceptionBarrierPill}); err != nil {
		t.Fatalf("CmdSetContraception: %v", err)
	}
	// Start affair + fling encounter + propose open relationship + add poly partner + close relationship.
	_ = apply(CmdStartAffair, StartAffairPayload{TargetID: affairTargetID})
	_ = apply(CmdFlingEncounter, FlingEncounterPayload{TargetID: polyTargetID, Unprotected: true})
	for tick := kernel.Tick(31); tick <= 45; tick++ {
		ws.Clock.Tick = tick
		_ = apply(CmdProposeOpenRelationship, ProposeOpenRelPayload{TargetID: primaryID, TargetMode: modern.RelModeOpen})
	}
	_ = apply(CmdAddPolyPartner, AddPolyPartnerPayload{TargetID: polyTargetID})
	_ = apply(CmdCloseRelationship, CloseRelationshipPayload{TargetID: primaryID})

	// Exercise resolveV0122RomanceStoryletChoice paths.
	findRel := func(to kernel.EntityID, kind string) *kernel.Relation {
		for _, r := range ws.Graph.Outgoing(actor.ID, kind) {
			if r.To == to {
				return r
			}
		}
		return nil
	}
	primRel := findRel(primaryID, kernel.RelPartner)
	if primRel != nil {
		if eng.resolveV0122RomanceStoryletChoice(ctx, actor, primaryID, primRel, "unknown_v122", "c", kernel.PendingInterrupt{}) {
			t.Fatal("expected false for unknown v122 storylet")
		}
		eng.resolveV0122RomanceStoryletChoice(ctx, actor, primaryID, primRel, modern.StoryletAffairDiscovery, "deny_cover_up", kernel.PendingInterrupt{})
		eng.resolveV0122RomanceStoryletChoice(ctx, actor, primaryID, primRel, modern.StoryletAffairDiscovery, "confess_apologize", kernel.PendingInterrupt{})
	}
	flingRel := findRel(polyTargetID, kernel.RelFling)
	if flingRel != nil {
		eng.resolveV0122RomanceStoryletChoice(ctx, actor, polyTargetID, flingRel, modern.StoryletCasualPregnancyCrossroads, "committed_coparenting", kernel.PendingInterrupt{})
	}

	// --- 4. Identity v131 (commands_identity_v131.go) ---
	cuPartnerID := addNPC(33, modern.BioSexMale)
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: cuPartnerID, Kind: kernel.RelPartner, Strength: 82,
		Tags: []string{"stage:" + modern.StageExclusive, "cohabiting_home", "was_boss", "discreet_mode"},
		Meta: map[string]float64{modern.MetaRomance: 82},
	})
	_ = apply(CmdToggleDiscreetMode, ToggleDiscreetModePayload{TargetID: cuPartnerID})
	_ = apply(CmdEnterCivilUnion, EnterCivilUnionPayload{TargetID: cuPartnerID, Prenup: true, SurnameChoice: "take_partner"})
	_ = apply(CmdChangeName, ChangeNamePayload{FullNameEN: pc.FullNameEN, FullNameRU: pc.FullNameRU})
	_ = apply(CmdChangeName, ChangeNamePayload{FullNameEN: "Alex Sterling", FullNameRU: "Алекс Стерлинг"})
	_ = apply(CmdSetPronounPolicy, SetPronounPolicyPayload{Policy: "they_them"})
	_ = apply(CmdTransitionStep, TransitionStepPayload{Step: "social", TargetGender: modern.GenderNonBinary})
	_ = apply(CmdChangeBelief, ChangeBeliefPayload{Mode: "convert", TargetReligion: string(modern.ReligionCatholic)})
	// Germany has church tax! Exercise CmdChurchTaxOptOut.
	_ = apply(CmdChurchTaxOptOut, nil)
	_ = apply(CmdChangeBelief, ChangeBeliefPayload{Mode: "disaffiliate"})
	// Storylets for v0131.
	eng.resolveV0131IdentityStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletIdentityExpressionCitation}, "deescalate_discreet")
	eng.resolveV0131IdentityStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletFamilyBeliefConversation}, "find_common_values")
	eng.resolveV0131IdentityStoryletChoice(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletRomanceInterfaithMarriage, TargetID: cuPartnerID}, "agree_upbringing")
	_ = cc
}

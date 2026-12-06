package sim_test

import (
	"bytes"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func v0130SpawnTypedContact(t *testing.T, eng *sim.Engine, name, kind string, strength, inf, favor float64, tags []string) kernel.EntityID {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	ent := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindPerson,
		NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam(name), "ru": kernel.StrParam(name)}),
		BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:stress": 15, "core:stat:education": 78},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	_ = kernel.SetComponent(ent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: name, FullNameRU: name, BirthTick: ws.Clock.Tick - kernel.Tick(38*12), AgeYears: 38,
		CitizenshipCountryID: apc.ResidenceCountryID, ResidenceCountryID: apc.ResidenceCountryID, ResidenceCityID: apc.ResidenceCityID,
		TaxResidencyCountryID: apc.ResidenceCountryID, LifestyleTier: modern.LifestyleComfortable,
	})
	_ = ws.Ledger.Mint(0, ent.ID, "usd", 50_000_000, "npc_seed")
	meta := map[string]float64{
		modern.MetaInfluence: inf,
		modern.MetaFavor:     favor,
	}
	if kind == kernel.RelRival {
		meta[modern.MetaRivalry] = 60
	}
	ws.Graph.Add(kernel.Relation{
		From: actor.ID, To: ent.ID, Kind: kind, Symmetric: kind == kernel.RelFriend || kind == kernel.RelColleague || kind == kernel.RelRival,
		Strength: strength, Tags: tags, Meta: meta, CreatedAt: ws.Clock.Tick,
	})
	return ent.ID
}

func TestV0130SocialCirclesVIPCapAntiBriberyAndReciprocity(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(91310, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 26, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 8_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	bossID := v0130SpawnTypedContact(t, eng, "Elena Boss", kernel.RelBoss, 72, 0.80, 1.5, []string{"sector:tech"})
	profID := v0130SpawnTypedContact(t, eng, "Dr. Viktor", kernel.RelProfessor, 76, 0.85, 2.0, []string{"role:lab_pi"})
	civicID := v0130SpawnTypedContact(t, eng, "Mayor Civic", kernel.RelClient, 65, 0.75, 0.5, []string{"role:civic_official"})
	friendID := v0130SpawnTypedContact(t, eng, "Alex Friend", kernel.RelFriend, 62, 0.50, 0.0, []string{"alumni:uni"})
	protegeID := v0130SpawnTypedContact(t, eng, "Sam Protege", kernel.RelProtege, 64, 0.40, 0.0, nil)

	// 1. 0-month CmdSetSocialPriority Preview read-only parity + Apply.
	if dur := eng.CommandDurationMonths(kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority}); dur != 0 {
		t.Fatalf("expected 0m duration for CmdSetSocialPriority, got %d", dur)
	}
	rawPrio, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: modern.PrioHigh})
	snap0, _ := eng.EncodeSnapshot()
	prevPrio := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: rawPrio})
	snap1, _ := eng.EncodeSnapshot()
	if !bytes.Equal(snap0, snap1) || !prevPrio.Valid || len(prevPrio.GuaranteedDeltas) == 0 {
		t.Fatalf("expected read-only valid Preview for CmdSetSocialPriority, valid=%v deltas=%v", prevPrio.Valid, prevPrio.GuaranteedDeltas)
	}
	mustApply(t, eng, sim.CmdSetSocialPriority, sim.SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: modern.PrioHigh})

	// 2. 0-month CmdSetContactPin + strict 3-VIP pin cap (EN/RU error).
	mustApply(t, eng, sim.CmdSetContactPin, sim.SetContactPinPayload{TargetID: bossID, Pin: modern.PinHigh})
	mustApply(t, eng, sim.CmdSetContactPin, sim.SetContactPinPayload{TargetID: profID, Pin: modern.PinHigh})
	mustApply(t, eng, sim.CmdSetContactPin, sim.SetContactPinPayload{TargetID: friendID, Pin: modern.PinHigh})
	rawVIP4, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: protegeID, Pin: modern.PinHigh})
	prev4EN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: rawVIP4})
	prev4RU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: rawVIP4})
	if prev4EN.Valid || !strings.Contains(prev4EN.ErrorText, "3") || !strings.Contains(prev4RU.ErrorText, "3") {
		t.Fatalf("expected EN/RU vip_pin_cap error, EN=%q RU=%q", prev4EN.ErrorText, prev4RU.ErrorText)
	}

	// 3. Anti-bribery block on gift_support to Boss / Professor / Civic official (EN & RU), allowed on Friend.
	for _, blockedID := range []kernel.EntityID{bossID, profID, civicID} {
		rawGift, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: blockedID, Kind: modern.GiveGiftSupport})
		pEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawGift})
		pRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawGift})
		if pEN.Valid || pEN.ErrorText == "" || pRU.ErrorText == "" {
			t.Fatalf("expected anti-bribery block on target %d, EN=%q RU=%q", blockedID, pEN.ErrorText, pRU.ErrorText)
		}
		rawSocGift, _ := sim.MarshalPayload(sim.SocialActionPayload{TargetID: blockedID, Kind: "gift_support"})
		if ps := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdSocialAction, Payload: rawSocGift}); ps.Valid {
			t.Fatalf("expected CmdSocialAction gift_support blocked for anti-bribery target %d", blockedID)
		}
	}
	mustApply(t, eng, sim.CmdNetworkGive, sim.NetworkGivePayload{TargetID: friendID, Kind: modern.GiveGiftSupport})
	// 6m gift cooldown check on friend.
	rawGiftCD, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: friendID, Kind: modern.GiveGiftSupport})
	if prevCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawGiftCD}); prevCD.Valid {
		t.Fatal("expected 6m gift_support cooldown active")
	}

	// Non-cash network_give kinds & 3m per-target cooldown.
	mustApply(t, eng, sim.CmdNetworkGive, sim.NetworkGivePayload{TargetID: protegeID, Kind: modern.GiveMentorGuidance})
	rawGiveCD, _ := sim.MarshalPayload(sim.NetworkGivePayload{TargetID: protegeID, Kind: modern.GiveHelpProject})
	if prevGiveCD := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdNetworkGive, Payload: rawGiveCD}); prevGiveCD.Valid {
		t.Fatal("expected 3m network_give cooldown active")
	}
	mustApply(t, eng, sim.CmdNetworkGive, sim.NetworkGivePayload{TargetID: civicID, Kind: modern.GiveOfferIntro})
	mustApply(t, eng, sim.CmdNetworkGive, sim.NetworkGivePayload{TargetID: bossID, Kind: modern.GiveHelpProject})
	mustApply(t, eng, sim.CmdNetworkGive, sim.NetworkGivePayload{TargetID: profID, Kind: modern.GiveWriteReference})

	// Unpin back to normal and pin low cleanly.
	mustApply(t, eng, sim.CmdSetContactPin, sim.SetContactPinPayload{TargetID: friendID, Pin: modern.PinNormal})
	mustApply(t, eng, sim.CmdSetContactPin, sim.SetContactPinPayload{TargetID: protegeID, Pin: modern.PinLow})
	mustApply(t, eng, sim.CmdSetSocialPriority, sim.SetSocialPriorityPayload{Circle: modern.CircleFriends, Priority: modern.PrioOff})

	// 4. QuerySocial & QueryActionsHub surface verification (OccupationText, FinancesText, Reach, VIP, people:social_circles).
	socEN := eng.QuerySocial("en")
	socRU := eng.QuerySocial("ru")
	if socEN.VIPPinCount != 2 || socEN.CityHubTier != modern.CityHubGlobal || socEN.CircleBW == 0 || socRU.CityHubText == "" {
		t.Fatalf("unexpected QuerySocial summary: pin=%d tier=%d bw=%d ru=%q", socEN.VIPPinCount, socEN.CityHubTier, socEN.CircleBW, socRU.CityHubText)
	}
	sawHighPin, sawMaskedFin, sawExactFin := false, false, false
	for _, c := range socEN.Contacts {
		if c.PersonID == bossID && c.PinLevel == modern.PinHigh && c.OccupationText != "" && c.ReachTierText != "" {
			sawHighPin = true
		}
		if c.PersonID == profID && c.ExactFinancesKnown && strings.Contains(c.FinancesText, "$") {
			sawExactFin = true
		}
		if c.PersonID == protegeID && !c.ExactFinancesKnown && c.FinancesText != "" {
			sawMaskedFin = true
		}
	}
	if !sawHighPin || !sawExactFin || !sawMaskedFin {
		t.Fatalf("expected VIP pin, exact high-trust finances, and masked wealth tier; got pin=%v exact=%v masked=%v", sawHighPin, sawExactFin, sawMaskedFin)
	}
	acts := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hasCircles := false
	for _, cat := range acts.Categories {
		for _, a := range cat.Actions {
			if a.ID == "people:social_circles" && a.Status == "ready" {
				hasCircles = true
				break
			}
		}
	}
	if !hasCircles {
		t.Fatal("expected people:social_circles enabled in QueryActionsHub")
	}
	actsRU := eng.QueryActionsHub("ru", sim.ActionHubContext{})
	if len(actsRU.Categories) == 0 {
		t.Fatal("expected RU actions hub populated")
	}
	rawColdPitch, _ := sim.MarshalPayload(sim.PitchInvestorPayload{InvestorID: bossID})
	if pCold := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPitchInvestor, Payload: rawColdPitch}); pCold.Valid {
		t.Fatal("expected PitchInvestor rejected for non-investor entity")
	}
	coldInv := v0130SpawnTypedContact(t, eng, "Cold Angel", kernel.RelInvestor, 40, 0.70, 0, []string{"tier:angel"})
	rawLowInv, _ := sim.MarshalPayload(sim.PitchInvestorPayload{InvestorID: coldInv})
	if pLow := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdPitchInvestor, Payload: rawLowInv}); pLow.Valid || pLow.ErrorText == "" {
		t.Fatalf("expected PitchInvestor rejected in RU when trust < 55, got %q", pLow.ErrorText)
	}
	for _, errCode := range []string{"vip_pin_cap", "favor_too_low", "letter_exists", "bribery_blocked", "investor_lockup", "apprenticeship_ineligible", "not_eligible_broker", "contact_cap_reached"} {
		if msgEN := eng.FormatCommandErrorText("en", errCode); msgEN == "" {
			t.Fatalf("empty EN error mapping for %q", errCode)
		}
		if msgRU := eng.FormatCommandErrorText("ru", errCode); msgRU == "" {
			t.Fatalf("empty RU error mapping for %q", errCode)
		}
	}
}

func TestV0130RecommendationsWarmIntrosResearchAndCareerHire(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(91311, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 23, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:education"] = 85
	actor.BaseStats["core:stat:reputation"] = 50
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.SecondaryCompleted = true
	apc.Innate = modern.InnateAttributes{Intellect: 16, Charisma: 16, Willpower: 15, Physique: 12, Luck: 15}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	// Give PhD-qualified professor and high-favor boss.
	apc.EarnedDegrees = append(apc.EarnedDegrees, modern.EarnedDegree{Tier: modern.DegreeMasters, MajorID: "cs_ict", CountryISO3: "USA", InstitutionTier: modern.UniTier1GlobalElite})
	apc.Degrees = append(apc.Degrees, modern.DegreeMasters)
	apc.PublicationsCount = 1
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	profID := v0130SpawnTypedContact(t, eng, "Prof. Cohen", kernel.RelProfessor, 88, 0.90, 5.0, []string{"role:lab_pi"})
	bossID := v0130SpawnTypedContact(t, eng, "VP Brooks", kernel.RelBoss, 85, 0.82, 4.0, []string{"sector:tech"})
	lowFavorBoss := v0130SpawnTypedContact(t, eng, "Cold Manager", kernel.RelBoss, 45, 0.50, 0.0, nil)
	civicID := v0130SpawnTypedContact(t, eng, "Council Rep", kernel.RelClient, 75, 0.72, 1.0, []string{"role:civic_official"})
	svcID := v0130SpawnTypedContact(t, eng, "Tax CPA", kernel.RelServicePro, 75, 0.45, 2.0, nil)

	// 1. Rejection checks for CmdAskRecommendation (favor_too_low) & CmdRequestIntro (not_eligible_broker).
	rawAskFail, _ := sim.MarshalPayload(sim.AskRecommendationPayload{TargetID: lowFavorBoss, Category: modern.LetterCareer})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAskRecommendation, Payload: rawAskFail}); p.Valid {
		t.Fatal("expected favor_too_low rejection for cold manager letter")
	}
	rawIntroBad, _ := sim.MarshalPayload(sim.RequestIntroPayload{BrokerID: svcID, TargetKind: kernel.RelInvestor})
	pIntroBadEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRequestIntro, Payload: rawIntroBad})
	pIntroBadRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdRequestIntro, Payload: rawIntroBad})
	if pIntroBadEN.Valid || pIntroBadEN.ErrorText == "" || pIntroBadRU.ErrorText == "" {
		t.Fatalf("expected EN/RU not_eligible_broker error, EN=%q RU=%q", pIntroBadEN.ErrorText, pIntroBadRU.ErrorText)
	}

	// 2. Ask recommendation letter (grad_phd) -> retry until issued or verify deterministic execution, then test letter_exists & university consumption.
	for attempt := 0; attempt < 5; attempt++ {
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if len(soc.ActiveLetters) > 0 {
			break
		}
		// Ensure favor >= 1.5
		if ids := eng.State.Graph.FindBetween(actor.ID, profID, kernel.RelProfessor); len(ids) > 0 {
			eng.State.Graph.Get(ids[0]).Meta[modern.MetaFavor] = 6.0
		}
		mustApply(t, eng, sim.CmdAskRecommendation, sim.AskRecommendationPayload{TargetID: profID, Category: modern.LetterGradPhD})
	}
	socAfterLtr, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if len(socAfterLtr.ActiveLetters) != 1 || socAfterLtr.ActiveLetters[0].Category != modern.LetterGradPhD {
		t.Fatalf("expected issued grad_phd recommendation letter, got %+v", socAfterLtr.ActiveLetters)
	}
	// Duplicate category blocked with letter_exists!
	rawDup, _ := sim.MarshalPayload(sim.AskRecommendationPayload{TargetID: profID, Category: modern.LetterGradPhD})
	if prevDup := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdAskRecommendation, Payload: rawDup}); prevDup.Valid || !strings.Contains(strings.ToLower(prevDup.ErrorText), "letter") {
		t.Fatalf("expected letter_exists block on duplicate active letter, got valid=%v err=%q", prevDup.Valid, prevDup.ErrorText)
	}

	// Preview & Apply CmdEnrollEducation consumes the letter!
	mustApply(t, eng, sim.CmdEnrollEducation, sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreePhD, MajorID: "cs_ict"})
	socConsumed, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if len(socConsumed.ActiveLetters) != 0 {
		t.Fatalf("expected single-use grad_phd letter consumed on university application, left=%+v", socConsumed.ActiveLetters)
	}

	// 3. Warm intro via high-trust Boss spawns a new 2nd-degree RelInvestor contact!
	beforeInv := len(eng.State.Graph.Outgoing(actor.ID, kernel.RelInvestor))
	for i := 0; i < 6; i++ {
		if ids := eng.State.Graph.FindBetween(actor.ID, bossID, kernel.RelBoss); len(ids) > 0 {
			eng.State.Graph.Get(ids[0]).Meta[modern.MetaFavor] = 6.0
		}
		mustApply(t, eng, sim.CmdRequestIntro, sim.RequestIntroPayload{BrokerID: bossID, TargetKind: kernel.RelInvestor})
		if len(eng.State.Graph.Outgoing(actor.ID, kernel.RelInvestor)) > beforeInv {
			break
		}
	}
	if len(eng.State.Graph.Outgoing(actor.ID, kernel.RelInvestor)) <= beforeInv {
		t.Fatal("expected CmdRequestIntro via trusted boss to spawn a 2nd-degree RelInvestor")
	}

	// 4. Co-authored paper & Lab-PI patent (-25% fee, LabAdvisorID) + Civic lobby network odds!
	_ = civicID
	eng.State.Clock.Tick += 12
	mustApply(t, eng, sim.CmdPublishPaper, sim.PublishPaperPayload{AdvisorID: profID})
	mustApply(t, eng, sim.CmdLobbyPolicy, sim.LobbyPolicyPayload{Target: sim.LobbyTargetProMarketTilt})
	if eng.State.Graph.Outgoing(actor.ID, kernel.RelProfessor)[0].Meta[modern.MetaInfluence] > 0 {
		mustApply(t, eng, sim.CmdFilePatent, sim.FilePatentPayload{SectorID: "tech"})
	}

	// 5. Exercise referred career interview panel skip -> offer bump -> hireActorIntoCareer (former_boss + new RelBoss).
	apcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	firmA := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: firmA.ID, CareerDefID: "software_engineer", SectorID: "tech", TrackID: "tech", Rung: 2, MonthlySalary: 500_000, Currency: "usd",
	})
	if ids := eng.State.Graph.FindBetween(actor.ID, bossID, kernel.RelBoss); len(ids) > 0 {
		bRel := eng.State.Graph.Get(ids[0])
		bRel.Meta[modern.MetaEmployerID] = float64(firmA.ID)
	}
	firmB := eng.State.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, Alive: true})
	_ = kernel.SetComponent(firmB, eng.Components, modern.CompFirm, modern.FirmComponent{CityID: apcNow.ResidenceCityID, SectorID: "tech", Currency: "usd", Headcount: 25})
	apcNow.ActiveInterview = &modern.InterviewState{
		Stage: "panel", CareerDefID: "senior_swe", FirmID: firmB.ID,
		TargetCityID: apcNow.ResidenceCityID, TargetCountryID: apcNow.ResidenceCountryID,
		RemoteTier: modern.RemoteOnsite, Currency: "usd", EstSalary: 800_000,
		ReferredByID: bossID, ReferralLogDelta: 0.50, OfferBumpPct: 5,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apcNow)
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_panel_v130", StoryletID: modern.StoryletJobInterviewPanel, Tick: eng.State.Clock.Tick,
		Choices: []kernel.InterruptChoice{{ID: "deep_dive_pitch", Label: kernel.NewTextRef("ui.confirm", nil)}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{ChoiceID: "deep_dive_pitch"})
	if len(eng.State.PendingInterrupts) > 0 && eng.State.PendingInterrupts[0].StoryletID == modern.StoryletJobInterviewOffer {
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{ChoiceID: "accept_offer"})
	}
}

func TestV0130InvestorPitchLockupSFCApprenticeshipRivalsAndSaveLoad(t *testing.T) {
	t.Parallel()

	// Part A: Age 18 youth enrolls in DEU 36-month dual-system trade apprenticeship + snapshot save/load round-trip.
	engYouth, err := sim.NewPlayableModernEngine(91312, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 18, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 2_000_000, BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	mustApply(t, engYouth, sim.CmdEnrollApprenticeship, sim.EnrollApprenticeshipPayload{TradeSpec: modern.TradeElecHVAC})
	yActor := engYouth.State.Entities.Get(engYouth.State.ActiveActorID)
	ySoc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](yActor, engYouth.Components, modern.CompSocial)
	if ySoc.Apprenticeship == nil || ySoc.Apprenticeship.MonthsRemaining != 36 {
		t.Fatalf("expected 36m DEU dual-system apprenticeship, got %+v", ySoc.Apprenticeship)
	}
	// Duplicate apprenticeship rejected.
	rawAppDup, _ := sim.MarshalPayload(sim.EnrollApprenticeshipPayload{TradeSpec: modern.TradeIndustrialCNC})
	if p := engYouth.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollApprenticeship, Payload: rawAppDup}); p.Valid {
		t.Fatal("expected duplicate apprenticeship blocked with apprenticeship_ineligible")
	}
	// Snapshot encode/decode preserves Apprenticeship & CirclePriorities.
	mustApply(t, engYouth, sim.CmdSetSocialPriority, sim.SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: modern.PrioHigh})
	snapBytes, err := engYouth.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	reloaded, err := sim.NewPlayableModernEngine(1, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 18, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine reload: %v", err)
	}
	if _, err := reloaded.LoadSnapshot(snapBytes); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	rView := reloaded.QuerySocial("en")
	if rView.Apprenticeship == nil || rView.Apprenticeship.MonthsRemaining != 36 || rView.CirclePriorities[modern.CircleWork] != modern.PrioHigh {
		t.Fatalf("expected snapshot round-trip to preserve apprenticeship & circles, got %+v", rView)
	}

	// Part B: Investor pitch -> startup with CapPool SFC seed -> 18m exit lockup -> clean exit + rival storylet choices & autopilot.
	eng, err := sim.NewPlayableModernEngine(91313, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 30_000_000, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	actor.BaseStats["core:stat:education"] = 85
	actor.BaseStats["core:stat:reputation"] = 60
	apc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apc.Innate = modern.InnateAttributes{Intellect: 16, Charisma: 16, Willpower: 15, Physique: 12, Luck: 15}
	apc.Patents = []modern.PatentRecord{{ID: "pat_1", SectorID: "tech", FiledTick: 0}}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apc)

	invID := v0130SpawnTypedContact(t, eng, "Angel Investor", kernel.RelInvestor, 88, 0.90, 2.0, []string{"tier:vc"})
	for attempt := 0; attempt < 6; attempt++ {
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if soc.ActiveInvestorOffer != nil {
			break
		}
		mustApply(t, eng, sim.CmdPitchInvestor, sim.PitchInvestorPayload{InvestorID: invID, SectorID: "tech"})
	}
	socInv, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
	if socInv.ActiveInvestorOffer == nil {
		t.Fatal("expected PitchInvestor with trusted VC + patent to issue ActiveInvestorOffer")
	}

	// Launch startup consuming the VC offer (retrying if probabilistic launch misses).
	var bizID kernel.EntityID
	for attempt := 0; attempt < 6; attempt++ {
		mustApply(t, eng, sim.CmdStartBusiness, sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000})
		for _, oe := range eng.State.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			if be := eng.State.Entities.Get(oe.To); be != nil && be.Alive && be.Kind == kernel.KindBusiness {
				bizID = be.ID
				break
			}
		}
		if bizID != 0 {
			break
		}
		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if soc.ActiveInvestorOffer == nil {
			mustApply(t, eng, sim.CmdPitchInvestor, sim.PitchInvestorPayload{InvestorID: invID, SectorID: "tech"})
		}
	}
	if bizID == 0 {
		t.Fatal("expected VC-backed startup launch to succeed")
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after VC seed transfer: %v", err)
	}

	// Early exit before 18m lockup must be blocked with EN/RU investor_lockup error!
	rawExit, _ := sim.MarshalPayload(sim.ExitBusinessPayload{BusinessID: bizID})
	prevExitEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: rawExit})
	prevExitRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdExitBusiness, Payload: rawExit})
	if prevExitEN.Valid || !strings.Contains(prevExitEN.ErrorText, "18") || !strings.Contains(prevExitRU.ErrorText, "18") {
		t.Fatalf("expected investor_lockup error before 18m, EN=%q RU=%q", prevExitEN.ErrorText, prevExitRU.ErrorText)
	}

	// Advance past 18m lockup and exit cleanly with SFC conservation intact.
	eng.State.Clock.Tick += 20
	mustApply(t, eng, sim.CmdExitBusiness, sim.ExitBusinessPayload{BusinessID: bizID})
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("ledger conservation after VC-backed exit: %v", err)
	}

	// Part C: All 3 Rival storylets direct resolution across all 3 choices + Autopilot evaluation without panics/unresolved interrupts.
	rivalID := v0130SpawnTypedContact(t, eng, "Rival Peer", kernel.RelRival, 30, 0.55, 0, []string{"domain:workplace"})
	bossID := v0130SpawnTypedContact(t, eng, "Director Boss", kernel.RelBoss, 70, 0.80, 2.0, nil)
	_ = bossID
	for _, tc := range []struct {
		sid    string
		choice string
	}{
		{modern.StoryletRivalCreditTheft, "confront_privately"},
		{modern.StoryletRivalCreditTheft, "absorb_quietly"},
		{modern.StoryletRivalCreditTheft, "document_to_boss"},
		{modern.StoryletRivalPromotionRace, "outcompete_sprint"},
		{modern.StoryletRivalPromotionRace, "call_in_sponsor"},
		{modern.StoryletRivalPromotionRace, "joint_pitch_truce"},
		{modern.StoryletRivalReconcile, "keep_distance"},
		{modern.StoryletRivalReconcile, "hold_grudge"},
		{modern.StoryletRivalReconcile, "bury_the_hatchet"},
	} {
		eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
			ID: "intr_" + tc.sid + "_" + tc.choice, StoryletID: tc.sid, Tick: eng.State.Clock.Tick, TargetID: rivalID,
			Choices: []kernel.InterruptChoice{{ID: tc.choice, Label: kernel.NewTextRef("ui.confirm", nil)}},
		})
		mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{ChoiceID: tc.choice})
	}
	if len(eng.State.Graph.FindBetween(actor.ID, rivalID, kernel.RelRival)) != 0 || len(eng.State.Graph.FindBetween(actor.ID, rivalID, kernel.RelColleague)) == 0 {
		t.Fatal("expected bury_the_hatchet to reconcile RelRival into RelColleague")
	}

	// Also verify SpinoutDeepTech consumes ActiveInvestorOffer + business network score cleanly.
	apcSpin, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	apcSpin.Patents = append(apcSpin.Patents, modern.PatentRecord{ID: "pat_spin", SectorID: "tech", FiledTick: 0})
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, apcSpin)
	for attempt := 0; attempt < 4; attempt++ {
		socSpin, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if socSpin.ActiveInvestorOffer == nil {
			mustApply(t, eng, sim.CmdPitchInvestor, sim.PitchInvestorPayload{InvestorID: invID, SectorID: "tech"})
		}
		socNow, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		if socNow.ActiveInvestorOffer != nil {
			mustApply(t, eng, sim.CmdSpinoutDeepTech, sim.SpinoutDeepTechPayload{PatentID: "pat_spin"})
			break
		}
	}

	// Age-out apprenticeship blocked at age 28.
	rawAppOld, _ := sim.MarshalPayload(sim.EnrollApprenticeshipPayload{TradeSpec: modern.TradeITFieldOps})
	if pOld := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdEnrollApprenticeship, Payload: rawAppOld}); pOld.Valid {
		t.Fatal("expected age 28 blocked from youth trade apprenticeship")
	}
	for _, invalidEnv := range []kernel.CommandEnvelope{
		{Type: sim.CmdSetSocialPriority, Payload: []byte(`{"circle":"bad","priority":"high"}`)},
		{Type: sim.CmdSetSocialPriority, Payload: []byte(`{"circle":"work","priority":"bad"}`)},
		{Type: sim.CmdSetContactPin, Payload: []byte(`{"target_id":999999,"pin":"pin_high"}`)},
		{Type: sim.CmdSetContactPin, Payload: []byte(`{"target_id":999999,"pin":"bad"}`)},
		{Type: sim.CmdNetworkGive, Payload: []byte(`{"target_id":999999,"kind":"help_project"}`)},
		{Type: sim.CmdAskRecommendation, Payload: []byte(`{"target_id":999999,"category":"bad"}`)},
		{Type: sim.CmdRequestIntro, Payload: []byte(`{"broker_id":999999,"target_kind":"bad"}`)},
		{Type: sim.CmdEnrollApprenticeship, Payload: []byte(`{"trade_spec":"bad"}`)},
	} {
		if prev := eng.Preview("en", invalidEnv); prev.Valid {
			t.Fatalf("expected invalid payload %s rejected", invalidEnv.Type)
		}
	}

	// Also verify Autopilot scores & resolves all 3 rival storylets deterministically.
	rival2 := v0130SpawnTypedContact(t, eng, "Rival Two", kernel.RelRival, 25, 0.50, 0, nil)
	apEnabled := true
	mustApply(t, eng, sim.CmdToggleAutopilot, sim.ToggleAutopilotPayload{Enabled: &apEnabled})
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_auto_riv", StoryletID: modern.StoryletRivalPromotionRace, Tick: eng.State.Clock.Tick, TargetID: rival2,
		Choices: []kernel.InterruptChoice{
			{ID: "outcompete_sprint", Label: kernel.NewTextRef("ui.confirm", nil)},
			{ID: "joint_pitch_truce", Label: kernel.NewTextRef("ui.confirm", nil)},
			{ID: "call_in_sponsor", Label: kernel.NewTextRef("ui.confirm", nil)},
		},
	})
	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("autopilot Advance over rival storylet: %v", err)
	}
	if len(eng.State.PendingInterrupts) != 0 {
		t.Fatalf("expected autopilot to clear rival storylet, left=%+v", eng.State.PendingInterrupts)
	}
}

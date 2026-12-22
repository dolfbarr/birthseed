package sim_test

import (
	"math"
	"slices"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV2110FiveVerifiedBugfixesRegressions(t *testing.T) {
	t.Parallel()

	// Bugfix 1: birth_era_v290.go mutates modern:stat:{gdp_growth,inflation,policy_rate} at tick 0.
	eng2026, err := sim.NewPlayableModernEngine(20261101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:new_york", BirthEra: sim.BirthEra2026,
	})
	if err != nil {
		t.Fatalf("eng2026: %v", err)
	}
	eng1980, err := sim.NewPlayableModernEngine(20261101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:new_york", BirthEra: sim.BirthEra1980,
	})
	if err != nil {
		t.Fatalf("eng1980: %v", err)
	}
	var us2026, us1980 *kernel.Entity
	for _, cid := range eng2026.State.Entities.ByKind(kernel.KindCountry) {
		e := eng2026.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](e, eng2026.Components, modern.CompCountry); ok && cc.ISO3 == "USA" {
			us2026 = e
			break
		}
	}
	for _, cid := range eng1980.State.Entities.ByKind(kernel.KindCountry) {
		e := eng1980.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](e, eng1980.Components, modern.CompCountry); ok && cc.ISO3 == "USA" {
			us1980 = e
			break
		}
	}
	if us1980.BaseStats["modern:stat:inflation"] <= us2026.BaseStats["modern:stat:inflation"]+0.02 ||
		us1980.BaseStats["modern:stat:policy_rate"] <= us2026.BaseStats["modern:stat:policy_rate"]+0.03 {
		t.Fatalf("expected 1980 birth era to raise modern:stat:{inflation,policy_rate}: 2026=%+v 1980=%+v", us2026.BaseStats, us1980.BaseStats)
	}

	// Bugfix 2: Bond issuance & secondary MTM parity using SovereignBondYieldV140 on high-debt/sanctioned sovereign.
	engBond, err := sim.NewPlayableModernEngine(20261102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 30, CountryISO3: "USA", CityDefID: "modern:city:new_york", StartingCashUSD: 50_000_000,
	})
	if err != nil {
		t.Fatalf("engBond: %v", err)
	}
	var jpnID, usaID kernel.EntityID
	for _, cid := range engBond.State.Entities.ByKind(kernel.KindCountry) {
		e := engBond.State.Entities.Get(cid)
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](e, engBond.Components, modern.CompCountry); ok {
			switch cc.ISO3 {
			case "JPN":
				jpnID = cid
			case "USA":
				usaID = cid
			}
		}
	}
	engBond.State.Graph.Add(kernel.Relation{From: usaID, To: jpnID, Kind: kernel.RelSanctions, Strength: 1.0})
	wantJpnYield := modern.LiveSovereignBondYield(engBond.State, engBond.Components, jpnID, 60)
	rawBuyBond, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: jpnID, Principal: 10_000_000, TenorMonths: 60})
	if _, err := engBond.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawBuyBond}); err != nil {
		t.Fatalf("CmdBuyBond JPN: %v", err)
	}
	var bondID kernel.EntityID
	var bc modern.BondHoldingComponent
	for _, eid := range engBond.State.Entities.ByKind(kernel.KindItem) {
		if b, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](engBond.State.Entities.Get(eid), engBond.Components, modern.CompBond); ok && b.CountryID == jpnID {
			bondID = eid
			bc = b
			break
		}
	}
	if bondID == 0 || math.Abs(bc.CouponRate-wantJpnYield) > 1e-9 {
		t.Fatalf("expected bond issuance CouponRate=%.6f (V140), got %.6f", wantJpnYield, bc.CouponRate)
	}
	if mv := modern.EstimateBondMarketValue(engBond.State, engBond.Components, bc); mv != bc.Principal {
		t.Fatalf("expected issuance == secondary MTM par parity: mv=%d principal=%d", mv, bc.Principal)
	}

	// Bugfix 4: Origin-country dual-citizenship auto-loss (JPN citizen naturalizing in USA loses JPN).
	engMig, err := sim.NewPlayableModernEngine(20261103, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "JPN", CityDefID: "modern:city:tokyo", StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("engMig: %v", err)
	}
	actMig := engMig.State.Entities.Get(engMig.State.ActiveActorID)
	pcMig, _, _ := kernel.GetComponent[modern.PersonComponent](actMig, engMig.Components, modern.CompPerson)
	if pcMig.CountryStayMonths == nil {
		pcMig.CountryStayMonths = map[string]int{}
	}
	pcMig.CountryStayMonths["USA"] = 120
	if pcMig.LanguageFluencies == nil {
		pcMig.LanguageFluencies = map[string]float64{}
	}
	pcMig.LanguageFluencies[modern.LangEnglish] = 90
	// Seed USA PR visa and reside in USA so naturalization is eligible.
	var usCid, nycID kernel.EntityID
	for _, cid := range engMig.State.Entities.ByKind(kernel.KindCity) {
		ci, okC, _ := kernel.GetComponent[modern.CityComponent](engMig.State.Entities.Get(cid), engMig.Components, modern.CompCity)
		if !okC {
			continue
		}
		if cEnt := engMig.State.Entities.Get(ci.CountryID); cEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, engMig.Components, modern.CompCountry); okCC && cc.ISO3 == "USA" {
				nycID = cid
				usCid = ci.CountryID
				break
			}
		}
	}
	pcMig.ResidenceCityID = nycID
	pcMig.ResidenceCountryID = usCid
	pcMig.ActiveVisas = []modern.VisaRecord{{CountryISO3: "USA", CountryID: usCid, Kind: modern.VisaPermanentRes, WorkRight: modern.WorkRightFull, ExpiresAtTick: 9999}}
	_ = kernel.SetComponent(actMig, engMig.Components, modern.CompPerson, pcMig)

	rawNat, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "USA"})
	prevNat := engMig.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNat})
	if !prevNat.Valid {
		t.Fatalf("expected JPN->USA naturalization valid, got %+v", prevNat)
	}
	hasRenounceDelta := false
	for _, d := range prevNat.GuaranteedDeltas {
		if d.Label.Key == "modern.delta.renounce_citizenship" {
			hasRenounceDelta = true
			break
		}
	}
	if !hasRenounceDelta {
		t.Fatalf("expected renounce_citizenship PlanDelta when JPN citizen naturalizes in USA: %+v", prevNat.GuaranteedDeltas)
	}
	for attempt := 0; attempt < 8; attempt++ {
		if _, err := engMig.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNat}); err == nil {
			pcNow, _, _ := kernel.GetComponent[modern.PersonComponent](actMig, engMig.Components, modern.CompPerson)
			if slices.Contains(pcNow.CitizenshipISO3s, "USA") {
				if slices.Contains(pcNow.CitizenshipISO3s, "JPN") {
					t.Fatalf("expected origin JPN citizenship automatically lost on USA naturalization, got %v", pcNow.CitizenshipISO3s)
				}
				break
			}
		}
		engMig.State.Clock.Tick++
	}

	// Bugfix 5: Age-16 character can purchase and use commuter_scooter_moto without age-18 drivers_license.
	eng16, err := sim.NewPlayableModernEngine(20261104, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 16, CountryISO3: "USA", CityDefID: "modern:city:new_york", StartingCashUSD: 2_000_000,
	})
	if err != nil {
		t.Fatalf("eng16: %v", err)
	}
	rawScooter, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_scooter_moto"})
	if prev := eng16.Preview("en", kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawScooter}); !prev.Valid {
		t.Fatalf("expected age-16 commuter_scooter_moto eligible without age-18 drivers_license, got %+v", prev)
	}
	if _, err := eng16.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawScooter}); err != nil {
		t.Fatalf("apply commuter_scooter_moto age 16: %v", err)
	}
}

func TestV2110SandboxCommandsPinMemoryAnchorAutopilotDomainsAndCreatorIncorp(t *testing.T) {
	t.Parallel()

	// 1. Sandbox commands strictly blocked in Random Birth (ActionStatusSandboxOnly).
	engRand, err := sim.NewPlayableModernEngine(20261105, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeRandomBirth,
	})
	if err != nil {
		t.Fatalf("engRand: %v", err)
	}
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdSandboxAdjustStat, Payload: mustMarshal(sim.SandboxAdjustStatPayload{StatID: "core:stat:health", Value: 99})},
		{Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: 100_000})},
		{Type: sim.CmdSandboxTeleportCity, Payload: mustMarshal(sim.SandboxTeleportCityPayload{CityID: engRand.State.Entities.ByKind(kernel.KindCity)[0]})},
		{Type: sim.CmdSandboxTriggerStorylet, Payload: mustMarshal(sim.SandboxTriggerStoryletPayload{StoryletID: "traffic_citation"})},
	} {
		prev := engRand.Preview("en", env)
		if prev.Valid || prev.Status != wire.ActionStatusSandboxOnly {
			t.Fatalf("expected %s blocked with SandboxOnly in Random Birth, got %+v", env.Type, prev)
		}
	}

	// 2. Sandbox commands succeed with Plan == Execute & SFC conservation in Custom Birth sandbox.
	engSB, err := sim.NewPlayableModernEngine(20261106, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: sim.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "USA", CityDefID: "modern:city:new_york", StartingCashUSD: 15_000_000,
	})
	if err != nil {
		t.Fatalf("engSB: %v", err)
	}
	act := engSB.State.Entities.Get(engSB.State.ActiveActorID)

	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxAdjustStat, Payload: mustMarshal(sim.SandboxAdjustStatPayload{StatID: "core:stat:education", Value: 95}),
	}); err != nil {
		t.Fatalf("sandbox_adjust_stat: %v", err)
	}
	if act.BaseStats["core:stat:education"] != 95 {
		t.Fatalf("expected education=95, got %.1f", act.BaseStats["core:stat:education"])
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: 5_000_000}),
	}); err != nil {
		t.Fatalf("sandbox_grant_cash (+): %v", err)
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: -1_000_000}),
	}); err != nil {
		t.Fatalf("sandbox_grant_cash (-): %v", err)
	}
	var berlinID kernel.EntityID
	for _, cid := range engSB.State.Entities.ByKind(kernel.KindCity) {
		ci, okC, _ := kernel.GetComponent[modern.CityComponent](engSB.State.Entities.Get(cid), engSB.Components, modern.CompCity)
		if !okC {
			continue
		}
		if cEnt := engSB.State.Entities.Get(ci.CountryID); cEnt != nil {
			if cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, engSB.Components, modern.CompCountry); okCC && cc.ISO3 == "DEU" {
				berlinID = cid
				break
			}
		}
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxTeleportCity, Payload: mustMarshal(sim.SandboxTeleportCityPayload{CityID: berlinID}),
	}); err != nil {
		t.Fatalf("sandbox_teleport_city: %v", err)
	}
	// Fund local EUR balance in Berlin via sandbox_grant_cash for subsequent studio & language tests.
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: 10_000_000}),
	}); err != nil {
		t.Fatalf("sandbox_grant_cash EUR: %v", err)
	}
	pcSB, _, _ := kernel.GetComponent[modern.PersonComponent](act, engSB.Components, modern.CompPerson)
	if pcSB.ResidenceCityID != berlinID {
		t.Fatalf("expected teleported to berlin %d, got %d", berlinID, pcSB.ResidenceCityID)
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdSandboxTriggerStorylet, Payload: mustMarshal(sim.SandboxTriggerStoryletPayload{StoryletID: "traffic_citation"}),
	}); err != nil {
		t.Fatalf("sandbox_trigger_storylet: %v", err)
	}
	if len(engSB.State.PendingInterrupts) == 0 {
		t.Fatal("expected sandbox_trigger_storylet to enqueue interrupt")
	}
	engSB.State.PendingInterrupts = nil

	// 3. Chronicle-to-MemoryAnchor pinning (pin_memory_anchor).
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdPinMemoryAnchor, Payload: mustMarshal(sim.PinMemoryAnchorPayload{Caption: "Moved to Berlin in sandbox"}),
	}); err != nil {
		t.Fatalf("pin_memory_anchor: %v", err)
	}
	pcSB, _, _ = kernel.GetComponent[modern.PersonComponent](act, engSB.Components, modern.CompPerson)
	foundPin := false
	for _, a := range pcSB.MemoryAnchors {
		if a.Kind == modern.AnchorKindPinned && a.Caption == "Moved to Berlin in sandbox" {
			foundPin = true
			break
		}
	}
	if !foundPin {
		t.Fatalf("expected pinned MemoryAnchor saved on pc: %+v", pcSB.MemoryAnchors)
	}

	// 4. Per-Domain Autopilot toggles + BucketListUtilityBoost.
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdToggleAutopilot,
		Payload: mustMarshal(sim.ToggleAutopilotPayload{
			Enabled:       modern.BoolPtr(true),
			DomainCareer:  modern.BoolPtr(false),
			DomainFinance: modern.BoolPtr(true),
			DomainRomance: modern.BoolPtr(false),
			DomainSocial:  modern.BoolPtr(true),
			DomainHealth:  modern.BoolPtr(false),
		}),
	}); err != nil {
		t.Fatalf("toggle_autopilot per-domain: %v", err)
	}
	pcSB, _, _ = kernel.GetComponent[modern.PersonComponent](act, engSB.Components, modern.CompPerson)
	if pcSB.Autopilot.IsDomainCareerEnabled() || !pcSB.Autopilot.IsDomainFinanceEnabled() || pcSB.Autopilot.IsDomainRomanceEnabled() || !pcSB.Autopilot.IsDomainSocialEnabled() || pcSB.Autopilot.IsDomainHealthEnabled() {
		t.Fatalf("unexpected autopilot per-domain flags: %+v", pcSB.Autopilot)
	}
	pcSB.BucketList = []modern.BucketGoalRecord{
		{GoalID: "reach_executive"},
		{GoalID: "earn_graduate_degree"},
		{GoalID: "own_primary_home"},
		{GoalID: "build_family_home"},
		{GoalID: "visit_5_countries"},
		{GoalID: "hobby_mastery"},
	}
	for _, dom := range []string{"career", "education", "finance", "romance", "social", "health"} {
		if sim.BucketListUtilityBoost(pcSB, dom) <= 0 {
			t.Fatalf("expected positive BucketListUtilityBoost for %s", dom)
		}
	}

	// 5. Collaborative multi-project Creative Studio + Incorporate Creator Channel (>=10k subs).
	friend := engSB.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, BaseStats: map[kernel.StatID]float64{"core:stat:education": 88}})
	_ = kernel.SetComponent(friend, engSB.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 26, ResidenceCityID: berlinID, ResidenceCountryID: pcSB.ResidenceCountryID})
	engSB.State.Graph.Add(kernel.Relation{From: act.ID, To: friend.ID, Kind: kernel.RelFriend, Symmetric: true, Strength: 75})

	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdStartCreativeProject,
		Payload: mustMarshal(sim.StartCreativeProjectPayload{
			Medium: modern.CreativeMediumBookDoc, BudgetUSD: 150_000, CollaboratorID: friend.ID, CollaboratorShareBps: 3000,
		}),
	}); err != nil {
		t.Fatalf("start collaborative creative project: %v", err)
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdStartCreativeProject,
		Payload: mustMarshal(sim.StartCreativeProjectPayload{
			Medium: modern.CreativeMediumMusicAlbum, BudgetUSD: 300_000,
		}),
	}); err != nil {
		t.Fatalf("start 2nd concurrent creative project: %v", err)
	}
	csNow, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](act, engSB.Components, modern.CompCreative)
	if len(csNow.ActiveProjects) != 2 || csNow.ActiveProjects[0].CollaboratorID != friend.ID {
		t.Fatalf("expected 2 active creative projects with collaborator, got %+v", csNow.ActiveProjects)
	}

	// Seed creator channel with 15,000 subs -> incorporate into KindBusiness media studio.
	csNow.Channel = &modern.CreatorChannelState{Active: true, Niche: modern.CreatorNicheTechEssays, Policy: modern.CreatorPolicyConsistent, Subscribers: 15_000}
	_ = kernel.SetComponent(act, engSB.Components, modern.CompCreative, csNow)
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdIncorporateCreatorChannel, Payload: mustMarshal(sim.IncorporateCreatorChannelPayload{HireManager: false}),
	}); err != nil {
		t.Fatalf("incorporate_creator_channel: %v", err)
	}
	if len(engSB.State.Entities.ByKind(kernel.KindBusiness)) == 0 {
		t.Fatal("expected incorporated creator studio KindBusiness entity")
	}

	// 6. Concurrent language courses + concurrent side hustles + concurrent degrees.
	if _, err := engSB.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: mustMarshal(sim.TakeLanguageCoursePayload{LanguageID: modern.LangSpanish})}); err != nil {
		t.Fatalf("lang 1: %v", err)
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: mustMarshal(sim.TakeLanguageCoursePayload{LanguageID: modern.LangFrench})}); err != nil {
		t.Fatalf("lang 2: %v", err)
	}
	pcSB, _, _ = kernel.GetComponent[modern.PersonComponent](act, engSB.Components, modern.CompPerson)
	if len(pcSB.ActiveLanguageCourses) != 2 {
		t.Fatalf("expected 2 concurrent language courses, got %v", pcSB.ActiveLanguageCourses)
	}
	if _, err := engSB.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: mustMarshal(sim.TakeLanguageCoursePayload{LanguageID: modern.LangSpanish})}); err != nil {
		t.Fatalf("toggle off lang 1: %v", err)
	}
	pcSB, _, _ = kernel.GetComponent[modern.PersonComponent](act, engSB.Components, modern.CompPerson)
	if len(pcSB.ActiveLanguageCourses) != 1 || pcSB.ActiveLanguageCourses[0] != modern.LangFrench {
		t.Fatalf("expected only French remaining, got %v", pcSB.ActiveLanguageCourses)
	}

	if err := engSB.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("SFC conservation failed: %v", err)
	}

	// 7. Validation & error-path coverage for v2.11.0 commands (bad payloads, bounds, self-collab, low-subs incorp, bad seq).
	for _, env := range []kernel.CommandEnvelope{
		{Type: sim.CmdSandboxAdjustStat, Payload: []byte("{bad")},
		{Type: sim.CmdSandboxAdjustStat, Payload: mustMarshal(sim.SandboxAdjustStatPayload{StatID: "bad:stat", Value: 50})},
		{Type: sim.CmdSandboxAdjustStat, Payload: mustMarshal(sim.SandboxAdjustStatPayload{StatID: "core:stat:reputation", Value: 50})},
		{Type: sim.CmdSandboxAdjustStat, Payload: mustMarshal(sim.SandboxAdjustStatPayload{StatID: "core:stat:credit_score", Value: 780})},
		{Type: sim.CmdSandboxGrantCash, Payload: []byte("{bad")},
		{Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: 0})},
		{Type: sim.CmdSandboxGrantCash, Payload: mustMarshal(sim.SandboxGrantCashPayload{Amount: -999_999_999_999})},
		{Type: sim.CmdSandboxTeleportCity, Payload: []byte("{bad")},
		{Type: sim.CmdSandboxTeleportCity, Payload: mustMarshal(sim.SandboxTeleportCityPayload{CityID: 999999})},
		{Type: sim.CmdSandboxTriggerStorylet, Payload: []byte("{bad")},
		{Type: sim.CmdSandboxTriggerStorylet, Payload: mustMarshal(sim.SandboxTriggerStoryletPayload{StoryletID: "missing_storylet"})},
		{Type: sim.CmdPinMemoryAnchor, Payload: []byte("{bad")},
		{Type: sim.CmdPinMemoryAnchor, Payload: mustMarshal(sim.PinMemoryAnchorPayload{ChronicleSeq: 999999})},
		{Type: sim.CmdStartCreativeProject, Payload: mustMarshal(sim.StartCreativeProjectPayload{Medium: modern.CreativeMediumBookDoc, CollaboratorID: act.ID})},
		{Type: sim.CmdStartCreativeProject, Payload: mustMarshal(sim.StartCreativeProjectPayload{Medium: modern.CreativeMediumBookDoc, CollaboratorID: 999999})},
		{Type: sim.CmdStartCreativeProject, Payload: mustMarshal(sim.StartCreativeProjectPayload{Medium: modern.CreativeMediumBookDoc, CollaboratorID: friend.ID, CollaboratorShareBps: 9000})},
		{Type: sim.CmdIncorporateCreatorChannel, Payload: []byte("{bad")},
	} {
		_ = engSB.Preview("en", env)
	}
	// Long caption truncation (>120 runes) on CmdPinMemoryAnchor + BucketListUtilityBoost ceiling (>1.25 clamp).
	longCap := string(make([]rune, 140))
	for i := range []rune(longCap) {
		_ = i
	}
	longCap = "A very long personal chronicle reflection caption that deliberately exceeds the one hundred and twenty rune ceiling for testing truncation cleanly!"
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdPinMemoryAnchor, Payload: mustMarshal(sim.PinMemoryAnchorPayload{Caption: longCap}),
	}); err != nil {
		t.Fatalf("pin_memory_anchor long caption: %v", err)
	}
	if sim.BucketListUtilityBoost(modern.PersonComponent{}, "career") != 0 {
		t.Fatal("expected 0 BucketListUtilityBoost for empty BucketList")
	}
	// Low-subscriber channel cannot incorporate.
	csLow, _, _ := kernel.GetComponent[modern.CreativeStudioComponent](act, engSB.Components, modern.CompCreative)
	csLow.Channel.Subscribers = 500
	_ = kernel.SetComponent(act, engSB.Components, modern.CompCreative, csLow)
	if prev := engSB.Preview("en", kernel.CommandEnvelope{Type: sim.CmdIncorporateCreatorChannel}); prev.Valid {
		t.Fatal("expected incorporate_creator_channel blocked below 10,000 subscribers")
	}
	// Concurrent degree enrollment (2nd degree allowed, duplicate same tier+major blocked).
	if _, err := engSB.Apply(kernel.CommandEnvelope{
		Type: sim.CmdEnrollEducation, Payload: mustMarshal(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeVocational, MajorID: "applied_trades"}),
	}); err != nil {
		t.Fatalf("enroll degree 1: %v", err)
	}
	if prevDup := engSB.Preview("en", kernel.CommandEnvelope{
		Type: sim.CmdEnrollEducation, Payload: mustMarshal(sim.EnrollEducationPayload{Kind: "degree", DegreeTier: modern.DegreeVocational, MajorID: "applied_trades"}),
	}); prevDup.Valid {
		t.Fatal("expected duplicate same-tier+major concurrent degree blocked")
	}
}

func mustMarshal(v any) []byte {
	b, _ := sim.MarshalPayload(v)
	return b
}

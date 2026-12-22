package sim_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/storage"
)

func TestAll186CountriesConscriptionCoverage(t *testing.T) {
	t.Parallel()

	countries, _, _, _ := storage.DefaultFullEarthDataset()
	if len(countries) != 186 {
		t.Fatalf("expected 186 countries in DefaultFullEarthDataset, got %d", len(countries))
	}
	var t1, t2, t3, t4 int
	for _, rec := range countries {
		pol, ok := modern.LookupCountryConscriptionPolicy(rec.ISO3)
		if !ok {
			t.Fatalf("missing explicit conscription policy for FullEarth country %s (%s)", rec.ISO3, rec.NameEN)
		}
		switch pol.Tier {
		case modern.ConscriptionTierUniversalActive:
			t1++
		case modern.ConscriptionTierSelectiveLottery:
			t2++
		case modern.ConscriptionTierDeJureSuspended:
			t3++
			if pol.CallUpRate != 0 {
				t.Fatalf("Tier 3 %s has non-zero CallUpRate %v", rec.ISO3, pol.CallUpRate)
			}
		case modern.ConscriptionTierVolunteerOrNone:
			t4++
			if pol.CallUpRate != 0 {
				t.Fatalf("Tier 4 %s has non-zero CallUpRate %v", rec.ISO3, pol.CallUpRate)
			}
		}
		if pol.Tier == modern.ConscriptionTierUniversalActive || pol.Tier == modern.ConscriptionTierSelectiveLottery {
			if pol.ServiceMonths < 1 || pol.ServiceMonths > modern.MaxConscriptionGameplayMonths {
				t.Fatalf("invalid ServiceMonths %d for %s", pol.ServiceMonths, rec.ISO3)
			}
		}
	}
	if t1 != 40 || t2 != 21 || t3 != 26 || t4 != 99 {
		t.Fatalf("expected FullEarth tier distribution 40/21/26/99, got %d/%d/%d/%d", t1, t2, t3, t4)
	}
}

func v0143Marshal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := sim.MarshalPayload(v)
	if err != nil {
		t.Fatalf("MarshalPayload: %v", err)
	}
	return b
}

func v0143FindCityByDef(t *testing.T, eng *sim.Engine, defID string) kernel.EntityID {
	t.Helper()
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		ent := eng.State.Entities.Get(cid)
		if ent != nil && ent.DefID == defID {
			return cid
		}
	}
	t.Fatalf("city def %q not found", defID)
	return 0
}

func v0143AdvanceUntilCallupOrAge(t *testing.T, eng *sim.Engine, maxMonths int) kernel.PendingInterrupt {
	t.Helper()
	for i := 0; i < maxMonths; i++ {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if intr.StoryletID == modern.StoryletConscriptionCallup {
				return intr
			}
			choice := ""
			if len(intr.Choices) > 0 {
				choice = intr.Choices[0].ID
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    choice,
			})
		}
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d failed: %v", i, err)
		}
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			if intr.StoryletID == modern.StoryletConscriptionCallup {
				return intr
			}
			choice := ""
			if len(intr.Choices) > 0 {
				choice = intr.Choices[0].ID
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    choice,
			})
		}
	}
	t.Fatalf("expected %s within %d months", modern.StoryletConscriptionCallup, maxMonths)
	return kernel.PendingInterrupt{}
}

func v0143StepDrainingNonConscript(t *testing.T, eng *sim.Engine, months int) {
	t.Helper()
	drain := func() {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			choice := ""
			for _, ch := range intr.Choices {
				if !eng.IsInterruptChoiceBlocked(intr.StoryletID, ch.ID) && eng.CanAffordInterruptChoice(intr.StoryletID, ch.ID) {
					choice = ch.ID
					break
				}
			}
			if choice == "" && len(intr.Choices) > 0 {
				choice = intr.Choices[len(intr.Choices)-1].ID
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: intr.ID,
				ChoiceID:    choice,
			})
		}
	}
	for i := 0; i < months; i++ {
		drain()
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d failed: %v", i, err)
		}
		drain()
	}
}

func TestV0143ConscriptionActiveServicePauseVeteranBonusAndSFC(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		BiologicalSex:     modern.BioSexMale,
		CountryISO3:       "SGP",
		CityDefID:         "modern:city:singapore",
		StartingCashUSD:   5_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	act, pc := v0140ActorPC(t, eng)
	// Give actor an active job and university degree in progress so both pauses are tested simultaneously.
	pc.EnrolledDegree = modern.DegreeBachelors
	pc.EnrolledMajor = "computer_science"
	pc.DegreeMonthsLeft = 24
	pc.SecondaryCompleted = true
	act.BaseStats["core:stat:education"] = 75
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	v0142EmployActorAtCitySector(t, eng, pc.ResidenceCityID, "tech", "software_engineer", modern.RemoteOnsite, 2, 10, 80)

	intr := v0143AdvanceUntilCallupOrAge(t, eng, 36)
	// Ensure actor still holds an active job at callup time in case an unrelated market layoff occurred while waiting.
	if carNow, okCar, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer); !okCar || carNow.EmployerID == 0 {
		v0142EmployActorAtCitySector(t, eng, pc.ResidenceCityID, "tech", "software_engineer", modern.RemoteOnsite, 2, 10, 80)
	}

	// Verify EN/RU effect summaries cleanly render with zero missing keys.
	for _, lang := range []string{"en", "ru"} {
		for _, cid := range []string{"serve_active", "evade_draft"} {
			fx := eng.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionCallup, cid)
			if fx == "" || strings.Contains(fx, "[missing:") {
				t.Fatalf("invalid FormatInterruptChoiceEffects(%s, %s) = %q", lang, cid, fx)
			}
		}
	}
	if !eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, "pay_buyout") {
		t.Fatal("expected pay_buyout blocked for SGP (zero statutory buyout)")
	}
	if eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, "serve_active") {
		t.Fatal("serve_active must never be blocked")
	}

	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: intr.ID,
		ChoiceID:    "serve_active",
	})

	_, pcActive := v0140ActorPC(t, eng)
	if !modern.IsInFullTimeConscription(pcActive.Conscription) || pcActive.Conscription.MonthsLeft != 24 || !pcActive.Conscription.JobPausedForService {
		t.Fatalf("expected 24m active SGP service with paused job, got %+v", pcActive.Conscription)
	}

	// Verify active-service blocks on ApplyJob, EnrollEducation, Relocate, RequestICT, PromoteAndRelocate, and MobilityQuote.
	prevJob := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdApplyJob,
		Payload: v0143Marshal(t, sim.ApplyJobPayload{CareerDefID: "junior_defense_analyst", TargetCityID: pcActive.ResidenceCityID}),
	})
	if prevJob.Valid {
		t.Fatalf("expected ApplyJob blocked during full-time conscription, got %+v", prevJob)
	}
	prevEdu := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdEnrollEducation,
		Payload: v0143Marshal(t, sim.EnrollEducationPayload{Kind: "night_school"}),
	})
	if prevEdu.Valid {
		t.Fatalf("expected EnrollEducation blocked during full-time conscription, got %+v", prevEdu)
	}
	nycID := v0143FindCityByDef(t, eng, "modern:city:nyc")
	prevReloc := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdRelocate,
		Payload: v0143Marshal(t, sim.RelocatePayload{TargetCityID: nycID}),
	})
	if prevReloc.Valid {
		t.Fatalf("expected Relocate blocked during full-time conscription, got %+v", prevReloc)
	}
	prevICT := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdRequestICT,
		Payload: v0143Marshal(t, sim.RequestICTPayload{TargetCityID: nycID}),
	})
	if prevICT.Valid {
		t.Fatalf("expected RequestICT blocked during full-time conscription, got %+v", prevICT)
	}
	prevSimLOD := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdPromoteAndRelocate,
		Payload: v0143Marshal(t, sim.PromoteAndRelocatePayload{GlobalCityID: "world:city:fra_paris"}),
	})
	if prevSimLOD.Valid {
		t.Fatalf("expected PromoteAndRelocate blocked during full-time conscription, got %+v", prevSimLOD)
	}
	if _, errRel := eng.Apply(kernel.CommandEnvelope{
		Type:    sim.CmdApplyJob,
		Payload: v0143Marshal(t, sim.ApplyJobPayload{CareerDefID: "software_engineer", TargetCityID: pcActive.ResidenceCityID}),
	}); errRel != nil {
		_ = eng.FormatCommandError("en", errRel)
		_ = eng.FormatCommandError("ru", errRel)
	}

	cvActive := eng.QueryCharacter("en")
	if cvActive.ConscriptionMonthsLeft != 24 || cvActive.ConscriptionBadge == "" || cvActive.ConscriptionStatusText == "" {
		t.Fatalf("expected QueryCharacter active service projection, got %+v", cvActive)
	}
	// Check EstimateCityMobilityQuote reports full-time conscription block.
	qM := eng.QueryWorld("en")
	for _, ci := range qM.Cities {
		if ci.CityID == nycID && ci.EligibleNow {
			t.Fatalf("expected EligibleNow=false during full-time conscription, got %+v", ci)
		}
	}

	// Keep paused job and degree intact through the 24m tour.
	degBeforeService := pcActive.DegreeMonthsLeft
	_, sgCC, _ := v0143FindCountryAndCity(eng, "SGP")
	carBefore, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)

	v0143StepDrainingNonConscript(t, eng, 24)

	actDone, pcDone := v0140ActorPC(t, eng)
	if pcDone.Conscription.Status != modern.ConscriptionStatusCompleted || pcDone.Conscription.MonthsLeft != 0 || pcDone.Conscription.JobPausedForService {
		t.Fatalf("expected completed service after 24m, got %+v", pcDone.Conscription)
	}
	if !actDone.Tags[modern.TagVeteranService] || actDone.Tags[modern.TagConscripted] {
		t.Fatalf("expected veteran_service tag set on completion, tags=%+v", actDone.Tags)
	}
	if pcDone.DegreeMonthsLeft != degBeforeService {
		t.Fatalf("expected university DegreeMonthsLeft preserved at %d during 24m service, got %d", degBeforeService, pcDone.DegreeMonthsLeft)
	}
	carAfter, _, _ := kernel.GetComponent[modern.CareerComponent](actDone, eng.Components, modern.CompCareer)
	if carAfter.EmployerID != carBefore.EmployerID || carAfter.TenureMonths != carBefore.TenureMonths || carAfter.Performance != carBefore.Performance {
		t.Fatalf("expected employer/tenure/perf preserved across military pause: before=%+v after=%+v", carBefore, carAfter)
	}

	// Grant Bachelor's degree so junior_defense_analyst is unlocked and verify VeteranBadge + +5% VeteranInterviewBonus!
	pcDone.Degrees = []string{modern.DegreeBachelors}
	pcDone.EarnedDegrees = []modern.EarnedDegree{{
		Tier: modern.DegreeBachelors, MajorID: "computer_science", CountryISO3: "SGP",
	}}
	// Vacate active career briefly so ApplyJob does not count already-employed penalty or block.
	carAfter.EmployerID = 0
	for _, ed := range eng.State.Graph.Outgoing(actDone.ID, kernel.RelEmployedBy) {
		eng.State.Graph.Remove(ed.ID)
	}
	_ = kernel.SetComponent(actDone, eng.Components, modern.CompCareer, carAfter)
	_ = kernel.SetComponent(actDone, eng.Components, modern.CompPerson, pcDone)

	cvDone := eng.QueryCharacter("ru")
	if cvDone.VeteranBadge == "" || strings.Contains(cvDone.VeteranBadge, "[missing:") {
		t.Fatalf("expected valid RU VeteranBadge after completion, got %q", cvDone.VeteranBadge)
	}
	prevDef := eng.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdApplyJob,
		Payload: v0143Marshal(t, sim.ApplyJobPayload{CareerDefID: "junior_defense_analyst", TargetCityID: pcDone.ResidenceCityID}),
	})
	if !prevDef.Valid || prevDef.Odds == nil {
		t.Fatalf("expected valid defense interview preview after service, got %+v", prevDef)
	}
	foundVetFactor := false
	for _, f := range prevDef.Odds.Factors {
		if f.Source.Key == "modern.odds.veteran_service" && f.Delta == 0.05 {
			foundVetFactor = true
		}
	}
	if !foundVetFactor {
		t.Fatalf("expected modern.odds.veteran_service +0.05 factor in preview, got %+v", prevDef.Odds.Factors)
	}
	// Apply and resolve Stage 1 + Stage 2 interview panel to exercise VeteranHiringBonus in Stage 2!
	mustApply(t, eng, sim.CmdApplyJob, sim.ApplyJobPayload{CareerDefID: "junior_defense_analyst", TargetCityID: pcDone.ResidenceCityID})
	for step := 0; step < 5; step++ {
		if len(eng.State.PendingInterrupts) > 0 {
			h := eng.State.PendingInterrupts[0]
			cID := h.Choices[0].ID
			if h.StoryletID == modern.StoryletJobInterviewPanel && len(h.Choices) > 1 {
				cID = h.Choices[0].ID
			}
			mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cID})
			continue
		}
		_, _ = eng.StepOneTick()
	}
	if !eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, "serve_civilian") {
		t.Fatal("expected serve_civilian blocked in SGP (0m civilian alt)")
	}
	if !eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, "defer_university") {
		t.Fatal("expected defer_university blocked when DeferAge/enrollment not active")
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
	_ = sgCC
}

func TestV0143ConscriptionDefermentCivilianBuyoutAndTier3(t *testing.T) {
	// 1. TUR university deferment -> university clears -> re-trigger -> pay_buyout (1m basic + SFC Treasury payment).
	engTur, err := sim.NewPlayableModernEngine(14302, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     19,
		BiologicalSex:   modern.BioSexMale,
		CountryISO3:     "TUR",
		CityDefID:       "modern:city:istanbul",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("TUR engine: %v", err)
	}
	actT, pcT := v0140ActorPC(t, engTur)
	pcT.EnrolledDegree = modern.DegreeBachelors
	pcT.DegreeMonthsLeft = 14
	_ = kernel.SetComponent(actT, engTur.Components, modern.CompPerson, pcT)

	intrT := v0143AdvanceUntilCallupOrAge(t, engTur, 36)
	if engTur.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, "defer_university") {
		t.Fatal("expected defer_university unblocked while enrolled in TUR")
	}
	for _, lang := range []string{"en", "ru"} {
		for _, cid := range []string{"serve_active", "defer_university", "serve_civilian", "pay_buyout", "evade_draft"} {
			if fx := engTur.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionCallup, cid); fx == "" {
				t.Fatalf("empty callup effects %s/%s", lang, cid)
			}
		}
	}
	mustApply(t, engTur, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: intrT.ID,
		ChoiceID:    "defer_university",
	})
	_, pcDef := v0140ActorPC(t, engTur)
	if pcDef.Conscription.Status != modern.ConscriptionStatusDeferred {
		t.Fatalf("expected Deferred status, got %v", pcDef.Conscription.Status)
	}

	// Wait for degree completion (4m) + timeout re-trigger!
	var reCallup kernel.PendingInterrupt
	for i := 0; i < 12; i++ {
		if len(engTur.State.PendingInterrupts) > 0 {
			if engTur.State.PendingInterrupts[0].StoryletID == modern.StoryletConscriptionCallup {
				reCallup = engTur.State.PendingInterrupts[0]
				break
			}
			mustApply(t, engTur, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: engTur.State.PendingInterrupts[0].ID,
				ChoiceID:    engTur.State.PendingInterrupts[0].Choices[0].ID,
			})
			continue
		}
		if _, err := engTur.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick %d: %v", i, err)
		}
		if len(engTur.State.PendingInterrupts) > 0 && engTur.State.PendingInterrupts[0].StoryletID == modern.StoryletConscriptionCallup {
			reCallup = engTur.State.PendingInterrupts[0]
			break
		}
		for len(engTur.State.PendingInterrupts) > 0 {
			mustApply(t, engTur, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
				InterruptID: engTur.State.PendingInterrupts[0].ID,
				ChoiceID:    engTur.State.PendingInterrupts[0].Choices[0].ID,
			})
		}
	}
	if reCallup.StoryletID != modern.StoryletConscriptionCallup {
		t.Fatalf("expected deferred TUR conscript to be re-summoned after graduation")
	}
	if !engTur.CanAffordInterruptChoice(modern.StoryletConscriptionCallup, "pay_buyout") {
		t.Fatal("expected wealthy actor in TUR to afford bedelli buyout")
	}
	fxBuy := engTur.FormatInterruptChoiceEffects("en", modern.StoryletConscriptionCallup, "pay_buyout")
	if !strings.Contains(fxBuy, "1m") {
		t.Fatalf("expected TUR buyout effects summary to mention 1m short term, got %q", fxBuy)
	}
	turID, turCC, _ := v0143FindCountryAndCity(engTur, "TUR")
	trBalBefore := engTur.State.Ledger.Balance(turCC.TreasuryID, turCC.Currency)
	mustApply(t, engTur, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: reCallup.ID,
		ChoiceID:    "pay_buyout",
	})
	trBalAfter := engTur.State.Ledger.Balance(turCC.TreasuryID, turCC.Currency)
	_, pcBuy := v0140ActorPC(t, engTur)
	if trBalAfter <= trBalBefore || pcBuy.Conscription.Status != modern.ConscriptionStatusActive || pcBuy.Conscription.MonthsLeft != 1 {
		t.Fatalf("expected SFC bedelli payment to treasury %d->%d & 1m basic service, state=%+v", trBalBefore, trBalAfter, pcBuy.Conscription)
	}
	if err := engTur.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}
	_ = turID

	// 2. AUT civilian alternative (promoted SimLOD or core via Citizenships? Use RU + DEU Tier-3 check + AUT Zivildienst).
	engUSA, err := sim.NewPlayableModernEngine(14303, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:          modern.LaunchModeCustomBirth,
		StartingAge:   17,
		BiologicalSex: modern.BioSexMale,
		CountryISO3:   "USA",
		CityDefID:     "modern:city:nyc",
	})
	if err != nil {
		t.Fatalf("USA engine: %v", err)
	}
	v0143StepDrainingNonConscript(t, engUSA, 18)
	_, pcUSA := v0140ActorPC(t, engUSA)
	if !pcUSA.Conscription.Tier3Registered || pcUSA.Conscription.Status != modern.ConscriptionStatusNone {
		t.Fatalf("expected USA Tier-3 peacetime registration beat without active status, got %+v", pcUSA.Conscription)
	}

	// 3. Direct AUT serve_civilian + MEX weekend SMN via promoted SimLOD cities.
	actU, pcU := v0140ActorPC(t, engUSA)
	if _, _, err := engUSA.PromoteCityToActive("world:city:aut_vienna"); err != nil {
		t.Fatalf("Promote Vienna: %v", err)
	}
	autID, _, _ := v0143FindCountryAndCity(engUSA, "AUT")
	pcU.CitizenshipCountryID = autID
	pcU.CitizenshipISO3s = []string{"AUT"}
	_ = kernel.SetComponent(actU, engUSA.Components, modern.CompPerson, pcU)
	engUSA.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_aut", StoryletID: modern.StoryletConscriptionCallup, Tick: engUSA.State.Clock.Tick, TargetID: autID,
		Choices: []kernel.InterruptChoice{{ID: "serve_active"}, {ID: "serve_civilian"}, {ID: "evade_draft"}},
	})
	mustApply(t, engUSA, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_aut", ChoiceID: "serve_civilian"})
	_, pcAut := v0140ActorPC(t, engUSA)
	if pcAut.Conscription.Status != modern.ConscriptionStatusCivilian || pcAut.Conscription.MonthsLeft != 9 {
		t.Fatalf("expected AUT Zivildienst 9m civilian service, got %+v", pcAut.Conscription)
	}

	if _, _, err := engUSA.PromoteCityToActive("world:city:mex_mexico_city"); err != nil {
		t.Fatalf("Promote Mexico City: %v", err)
	}
	mexID, _, _ := v0143FindCountryAndCity(engUSA, "MEX")
	pcAut.Conscription = modern.ConscriptionState{}
	_ = kernel.SetComponent(actU, engUSA.Components, modern.CompPerson, pcAut)
	engUSA.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_mex", StoryletID: modern.StoryletConscriptionCallup, Tick: engUSA.State.Clock.Tick, TargetID: mexID,
		Choices: []kernel.InterruptChoice{{ID: "serve_active"}, {ID: "evade_draft"}},
	})
	mustApply(t, engUSA, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_mex", ChoiceID: "serve_active"})
	_, pcMex := v0140ActorPC(t, engUSA)
	if !pcMex.Conscription.WeekendOnlyActive || modern.IsInFullTimeConscription(pcMex.Conscription) {
		t.Fatalf("expected MEX SMN weekend-only without full-time pause, got %+v", pcMex.Conscription)
	}
	if prevEduMex := engUSA.Preview("en", kernel.CommandEnvelope{
		Type:    sim.CmdEnrollEducation,
		Payload: v0143Marshal(t, sim.EnrollEducationPayload{Kind: "night_school"}),
	}); !prevEduMex.Valid {
		t.Fatalf("expected weekend SMN not to block night_school, got %+v", prevEduMex)
	}
	for _, lang := range []string{"en", "ru"} {
		wantTok := "Load"
		if lang == "ru" {
			wantTok = "нагр."
		}
		if fx := engUSA.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionCallup, "serve_active"); !strings.Contains(fx, wantTok) {
			t.Fatalf("unexpected MEX weekend effects (%s): %q", lang, fx)
		}
	}

	// Verify ARM instant buyout (0m) and GEO 12m deferment buyout.
	actM, pcM := v0140ActorPC(t, engUSA)
	if _, _, err := engUSA.PromoteCityToActive("world:city:arm_yerevan"); err != nil {
		t.Fatalf("Promote Yerevan: %v", err)
	}
	armID, _, _ := v0143FindCountryAndCity(engUSA, "ARM")
	pcM.Conscription = modern.ConscriptionState{}
	_ = engUSA.State.Ledger.Mint(0, actM.ID, "usd", 5_000_000, "test_arm")
	_ = kernel.SetComponent(actM, engUSA.Components, modern.CompPerson, pcM)
	engUSA.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_arm", StoryletID: modern.StoryletConscriptionCallup, Tick: engUSA.State.Clock.Tick, TargetID: armID,
		Choices: []kernel.InterruptChoice{{ID: "serve_active"}, {ID: "pay_buyout"}, {ID: "evade_draft"}},
	})
	for _, lang := range []string{"en", "ru"} {
		_ = engUSA.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionCallup, "pay_buyout")
	}
	mustApply(t, engUSA, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_arm", ChoiceID: "pay_buyout"})
	_, pcArm := v0140ActorPC(t, engUSA)
	if pcArm.Conscription.Status != modern.ConscriptionStatusCompleted {
		t.Fatalf("expected ARM buyout instant Completed, got %+v", pcArm.Conscription)
	}

	if _, _, errG := engUSA.PromoteCityToActive("world:city:geo_tbilisi"); errG != nil {
		t.Fatalf("Promote Tbilisi: %v", errG)
	}
	geoID, _, _ := v0143FindCountryAndCity(engUSA, "GEO")
	_, pcG := v0140ActorPC(t, engUSA)
	pcG.Conscription = modern.ConscriptionState{}
	_ = kernel.SetComponent(actM, engUSA.Components, modern.CompPerson, pcG)
	engUSA.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_geo", StoryletID: modern.StoryletConscriptionCallup, Tick: engUSA.State.Clock.Tick, TargetID: geoID,
		Choices: []kernel.InterruptChoice{{ID: "serve_active"}, {ID: "pay_buyout"}, {ID: "evade_draft"}},
	})
	for _, lang := range []string{"en", "ru"} {
		_ = engUSA.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionCallup, "pay_buyout")
	}
	mustApply(t, engUSA, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{InterruptID: "intr_geo", ChoiceID: "pay_buyout"})
	_, pcGeo := v0140ActorPC(t, engUSA)
	if pcGeo.Conscription.Status != modern.ConscriptionStatusDeferred || pcGeo.Conscription.BuyoutDeferCount != 1 {
		t.Fatalf("expected GEO buyout 12m deferment, got %+v", pcGeo.Conscription)
	}
}

func TestV0143ConscriptionEvasionBorderArrestAndRenounce(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14304, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     18,
		BiologicalSex:   modern.BioSexMale,
		CountryISO3:     "RUS",
		CityDefID:       "modern:city:moscow",
		StartingCashUSD: 25_000_000,
	})
	if err != nil {
		t.Fatalf("RUS engine: %v", err)
	}
	intr := v0143AdvanceUntilCallupOrAge(t, eng, 36)
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: intr.ID,
		ChoiceID:    "evade_draft",
	})
	act, pc := v0140ActorPC(t, eng)
	if !slices.Contains(pc.Conscription.EvaderISO3, "RUS") || pc.Conscription.Status != modern.ConscriptionStatusEvaded {
		t.Fatalf("expected active RUS evasion warrant, got %+v", pc.Conscription)
	}

	// Move legally to Berlin (grant German PR first), then return to Moscow -> deterministic border arrest!
	deuID, _, berCity := v0143FindCountryAndCity(eng, "DEU")
	rusID, _, mscCity := v0143FindCountryAndCity(eng, "RUS")
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "DEU", CountryID: deuID, Kind: modern.VisaPermanentRes, WorkRight: modern.WorkRightFull, GrantedAtTick: eng.State.Clock.Tick,
	})
	// Suppress random domestic catch for deterministic move test via high cash + immediate relocate.
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: berCity})
	// Clear any pending domestic arrest interrupt if enqueued, then fly back into Russia -> border arrest!
	eng.State.PendingInterrupts = nil
	mustApply(t, eng, sim.CmdRelocate, sim.RelocatePayload{TargetCityID: mscCity})
	if len(eng.State.PendingInterrupts) != 1 || eng.State.PendingInterrupts[0].StoryletID != modern.StoryletConscriptionEvasionArrest {
		t.Fatalf("expected deterministic border evasion arrest returning to RUS, got %+v", eng.State.PendingInterrupts)
	}
	for _, lang := range []string{"en", "ru"} {
		for _, chID := range []string{"pay_fine_serve", "forced_service", "contest_indictment"} {
			if fx := eng.FormatInterruptChoiceEffects(lang, modern.StoryletConscriptionEvasionArrest, chID); fx == "" {
				t.Fatalf("empty effect summary %s/%s", lang, chID)
			}
		}
	}
	if !eng.CanAffordInterruptChoice(modern.StoryletConscriptionEvasionArrest, "pay_fine_serve") {
		t.Fatal("expected wealthy actor to afford evasion fine")
	}
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: eng.State.PendingInterrupts[0].ID,
		ChoiceID:    "pay_fine_serve",
	})
	_, pcServed := v0140ActorPC(t, eng)
	if slices.Contains(pcServed.Conscription.EvaderISO3, "RUS") || pcServed.Conscription.Status != modern.ConscriptionStatusActive {
		t.Fatalf("expected pay_fine_serve to clear RUS warrant and start service, got %+v", pcServed.Conscription)
	}

	// Verify forced_service choice path too.
	pcServed.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusEvaded, CountryISO3: "RUS", EvaderISO3: []string{"RUS"}}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcServed)
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_arrest_forced", StoryletID: modern.StoryletConscriptionEvasionArrest, Tick: eng.State.Clock.Tick, TargetID: rusID,
		Choices: []kernel.InterruptChoice{{ID: "pay_fine_serve"}, {ID: "forced_service"}, {ID: "contest_indictment"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: "intr_arrest_forced",
		ChoiceID:    "forced_service",
	})
	_, pcServed = v0140ActorPC(t, eng)
	if slices.Contains(pcServed.Conscription.EvaderISO3, "RUS") || pcServed.Conscription.Status != modern.ConscriptionStatusActive {
		t.Fatalf("expected forced_service to start service and clear warrant, got %+v", pcServed.Conscription)
	}

	// Verify contest_indictment sets LegalStatusIncarcerated + clears EvaderISO3.
	pcServed.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusEvaded, CountryISO3: "RUS", EvaderISO3: []string{"RUS"}}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcServed)
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID: "intr_arrest_indict", StoryletID: modern.StoryletConscriptionEvasionArrest, Tick: eng.State.Clock.Tick, TargetID: rusID,
		Choices: []kernel.InterruptChoice{{ID: "pay_fine_serve"}, {ID: "forced_service"}, {ID: "contest_indictment"}},
	})
	mustApply(t, eng, sim.CmdResolveInterrupt, sim.ResolveInterruptPayload{
		InterruptID: "intr_arrest_indict",
		ChoiceID:    "contest_indictment",
	})
	_, pcJail := v0140ActorPC(t, eng)
	if pcJail.LegalStatus != modern.LegalStatusIncarcerated || slices.Contains(pcJail.Conscription.EvaderISO3, "RUS") {
		t.Fatalf("expected contest_indictment to incarcerate & clear EvaderISO3, status=%s ev=%v", pcJail.LegalStatus, pcJail.Conscription.EvaderISO3)
	}

	// Verify dual-disallowed JPN naturalization renouncing prior citizenship clears EvaderISO3.
	pcJail.LegalStatus = modern.LegalStatusClean
	pcJail.IncarceratedUntilTick = 0
	pcJail.Conscription = modern.ConscriptionState{Status: modern.ConscriptionStatusEvaded, CountryISO3: "RUS", EvaderISO3: []string{"RUS"}}
	jpnID, _, tokCity := v0143FindCountryAndCity(eng, "JPN")
	pcJail.ResidenceCountryID = jpnID
	pcJail.ResidenceCityID = tokCity
	pcJail.ResidencyMonths = 120
	pcJail.CountryStayMonths = map[string]int{"JPN": 120}
	pcJail.LanguageFluencies = map[string]float64{"japanese": 90, "russian": 100}
	modern.UpsertVisaRecord(&pcJail, modern.VisaRecord{
		CountryISO3: "JPN", CountryID: jpnID, Kind: modern.VisaPermanentRes, WorkRight: modern.WorkRightFull, GrantedAtTick: 1,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcJail)
	for tick := 1; tick <= 30; tick++ {
		eng.State.Clock.Tick++
		res := mustApply(t, eng, sim.CmdApplyNaturalization, sim.ApplyNaturalizationPayload{TargetISO3: "JPN"})
		_, pcNat := v0140ActorPC(t, eng)
		if modern.HasCitizenship(pcNat, "", "JPN") {
			if slices.Contains(pcNat.Conscription.EvaderISO3, "RUS") {
				t.Fatalf("expected JPN renunciation to clear RUS evasion warrant, got %v", pcNat.Conscription.EvaderISO3)
			}
			_ = res
			break
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("conservation check failed: %v", err)
	}

	// Cover fallback lookup branches (PendingNoticeCountryISO3, ResidenceCountryID fallback, broke CanAfford=false, unknown choice).
	pcFallback := modern.PersonComponent{
		AgeYears: 21, ResidenceCountryID: rusID, ResidenceCityID: mscCity, BiologicalSex: modern.BioSexMale,
		Conscription: modern.ConscriptionState{PendingNoticeCountryISO3: "RUS"},
	}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcFallback)
	eng.State.PendingInterrupts = nil
	for _, cid := range []string{"serve_active", "defer_university", "serve_civilian", "pay_buyout", "evade_draft", "unknown"} {
		_ = eng.FormatInterruptChoiceEffects("en", modern.StoryletConscriptionCallup, cid)
		_ = eng.FormatInterruptChoiceEffects("ru", modern.StoryletConscriptionCallup, cid)
		_ = eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionCallup, cid)
	}
	_ = eng.FormatInterruptChoiceEffects("en", modern.StoryletConscriptionEvasionArrest, "unknown")
	_ = eng.CanAffordInterruptChoice(modern.StoryletConscriptionCallup, "serve_active")
	pcFallback.Conscription.PendingNoticeCountryISO3 = ""
	pcFallback.ResidenceCountryID = eng.State.Entities.Get(act.ID).ID // non-country fallback
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pcFallback)
	_ = eng.FormatInterruptChoiceEffects("en", modern.StoryletConscriptionCallup, "serve_active")
	if eng.IsInterruptChoiceBlocked(modern.StoryletConscriptionEvasionArrest, "forced_service") {
		t.Fatal("arrest choices should never be reported blocked")
	}
}

func v0143FindCountryAndCity(eng *sim.Engine, iso3 string) (kernel.EntityID, modern.CountryComponent, kernel.EntityID) {
	var cID kernel.EntityID
	var ccOut modern.CountryComponent
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		ent := eng.State.Entities.Get(cid)
		if ent == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso3) {
			cID = cid
			ccOut = cc
			break
		}
	}
	var cityID kernel.EntityID
	for _, kcid := range eng.State.Entities.ByKind(kernel.KindCity) {
		ent := eng.State.Entities.Get(kcid)
		if ent == nil {
			continue
		}
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ent, eng.Components, modern.CompCity); ok && ci.CountryID == cID {
			cityID = kcid
			break
		}
	}
	return cID, ccOut, cityID
}

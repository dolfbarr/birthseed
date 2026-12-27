package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapWave3ALegalSubsHobbiesSurvivalSecretsConflictsV2190(t *testing.T) {
	t.Parallel()

	t.Run("legal_retainer_reactivate_lifestyle_subs_reconcile_and_cancel", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45601, 34, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Legacy tax_retainer contract + pc.TaxRetainerActive=true with NO retainer item -> reconcileOwnedItemsOnLoad creates retainer entity (commands_lifestyle_subs.go:180-225)!
		ws.Contracts.Add(kernel.Contract{
			Kind: "tax_retainer", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 50_000, Active: true,
		})
		pc.TaxRetainerActive = true
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		eng.reconcileOwnedItemsOnLoad("0.1.0")
		retEnt, retIC, found := eng.findOwnedItemByDef(ws, actor.ID, "tax_legal_retainer")
		if !found || !retIC.SubscriptionActive {
			t.Fatalf("expected reconciled tax_legal_retainer item active, found=%v ic=%+v", found, retIC)
		}

		// 2. Cancel subscription -> deactivates item & contract, then re-enable via CmdSetTaxRetainer -> exercises existingIC reactivation (commands_legal.go:481-492, 12 stmts)!
		rawCan, _ := MarshalPayload(CancelSubscriptionPayload{ItemID: retEnt.ID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCancelSubscription, Payload: rawCan}); err != nil {
			t.Fatalf("CancelSubscription failed: %v", err)
		}
		rawEnable, _ := MarshalPayload(SetTaxRetainerPayload{Enable: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: rawEnable}); err != nil {
			t.Fatalf("SetTaxRetainer re-enable failed: %v", err)
		}
		_, retICAfter, foundAfter := eng.findOwnedItemByDef(ws, actor.ID, "tax_legal_retainer")
		if !foundAfter || !retICAfter.SubscriptionActive {
			t.Fatalf("expected reactivated tax_legal_retainer subscription, found=%v ic=%+v", foundAfter, retICAfter)
		}

		// Also add active legacy tax_retainer contract and disable via CmdSetTaxRetainer -> covers commands_legal.go:551-553!
		legC := ws.Contracts.Add(kernel.Contract{
			Kind: "tax_retainer", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 50_000, Active: true,
		})
		rawDisable, _ := MarshalPayload(SetTaxRetainerPayload{Enable: false})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetTaxRetainer, Payload: rawDisable}); err != nil {
			t.Fatalf("SetTaxRetainer disable failed: %v", err)
		}
		if lc := ws.Contracts.Get(legC.ID); lc != nil && lc.Active {
			t.Fatal("expected legacy tax_retainer contract deactivated on disable")
		}
	})

	t.Run("sports_antidoping_and_hobbies_competitive_bestseller_cooldowns", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45602, 31, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.SportsProfile = &modern.SportsCareerState{Active: true, DisciplineID: "boxing", DivisionRank: 5}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// Loop ScheduleBoutOrSeason across ticks until anti-doping suspension triggers (commands_v2120.go:970-976)!
		hitAntiDoping := false
		for i := 1; i <= 160; i++ {
			ws.Clock.Tick = kernel.Tick(i * 2)
			pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			pcCur.SportsProfile.SuspendedUntilTick = 0
			pcCur.SportsProfile.PeakWear = 0
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
			rawB, _ := MarshalPayload(ScheduleBoutOrSeasonPayload{DisciplineID: "boxing"})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdScheduleBoutOrSeason, Payload: rawB}); err == nil {
				pcAft, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if pcAft.SportsProfile != nil && pcAft.SportsProfile.SuspensionReason == modern.SportSuspendAntiDoping {
					hitAntiDoping = true
					break
				}
			}
		}
		if !hitAntiDoping {
			t.Log("anti-doping random branch did not trigger within 160 seeds (non-fatal)")
		}

		// Hobbies: competitive tier (Skill=62 in tech -> STEM 0.50!), publish bestseller loop, cooldown guards!
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech, Active: true, Skill: 62},
				{Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts, Active: true, Skill: 92},
			},
		})
		rawComp, _ := MarshalPayload(EnterCompetitionPayload{Discipline: modern.HobbyCoding})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnterCompetition, Payload: rawComp}); err != nil {
			t.Fatalf("EnterCompetition competitive tier failed: %v", err)
		}
		// Immediate retry hits HobbyCmdCooldownMonths guard!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdEnterCompetition, Payload: rawComp}); err == nil {
			t.Fatal("expected hobby cooldown error on immediate retry")
		}
		// Loop PublishWork across ticks to hit bestseller & reputation+1 branches!
		for i := 1; i <= 30; i++ {
			ws.Clock.Tick = kernel.Tick(400 + i*10)
			hob, _, _ := kernel.GetComponent[modern.HobbiesComponent](actor, eng.Components, modern.CompHobbies)
			hob.LastHobbyCmdTick = 0
			_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, hob)
			rawPub, _ := MarshalPayload(PublishWorkPayload{Discipline: modern.HobbyWriting})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdPublishWork, Payload: rawPub})
		}
	})

	t.Run("conflicts_trial_separation_ultimatum_breakup_and_secrets_shred_fallout", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45603, 33, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// 1. Spouse trial separation (commands_conflicts_v121.go:526-531)!
		spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:c_sp", Alive: true})
		_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 32, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 40, Tags: []string{modern.StageMarried}, Symmetric: true, Meta: map[string]float64{modern.MetaStrain: 65}})

		soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
		soc.ActiveDisputes = []modern.DisputeState{{ID: "d1", PartnerID: spouse.ID, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: ws.Clock.Tick}}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc)

		rawSep, _ := MarshalPayload(ResolveDisputePayload{PartnerID: spouse.ID, ActionKind: modern.DisputeActTrialSeparation})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawSep}); err != nil {
			t.Fatalf("ResolveDispute trial_separation failed: %v", err)
		}

		// 2. Unmarried partner with origin tag -> ultimatum failure breaks up into RelExPartner (commands_conflicts_v121.go:532-543)!
		for i := 1; i <= 25; i++ {
			ws.Clock.Tick = kernel.Tick(i * 3)
			gf := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:c_gf", Alive: true})
			_ = kernel.SetComponent(gf, eng.Components, modern.CompPerson, modern.PersonComponent{
				AgeYears: 29, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
			})
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: gf.ID, Kind: kernel.RelPartner, Strength: 20,
				Tags: []string{modern.StageExclusive, "origin:work"}, Symmetric: true,
				Meta: map[string]float64{modern.MetaStrain: 85},
			})
			soc2, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, eng.Components, modern.CompSocial)
			soc2.ActiveDisputes = []modern.DisputeState{{ID: "d2", PartnerID: gf.ID, Topic: modern.DisputeTopicValuesTraits, Severity: 3, CreatedTick: ws.Clock.Tick}}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompSocial, soc2)
			rawUlt, _ := MarshalPayload(ResolveDisputePayload{PartnerID: gf.ID, ActionKind: modern.DisputeActUltimatum})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdResolveDispute, Payload: rawUlt})
			if len(ws.Graph.FindBetween(actor.ID, gf.ID, kernel.RelExPartner)) > 0 {
				break
			}
		}

		// 3. Secrets: shred_evidence obstruction fallout (commands_secrets.go:993-1000) across ticks!
		secEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPool, DefID: "modern:pool:secrets", Alive: true})
		if ids := ws.Entities.ByDef("modern:pool:secrets"); len(ids) > 0 {
			secEnt = ws.Entities.Get(ids[0])
		}
		sc, _, _ := kernel.GetComponent[modern.SecretsStoreComponent](secEnt, eng.Components, modern.CompSecrets)
		sc.Secrets = append(sc.Secrets, modern.SecretRecord{
			ID: "sec_shred_1", SubjectID: actor.ID, Kind: modern.SecretKindUndeclaredOffshore,
			EvidenceStrength: 60, CreatedTick: 1,
		})
		_ = kernel.SetComponent(secEnt, eng.Components, modern.CompSecrets, sc)
		for i := 1; i <= 20; i++ {
			ws.Clock.Tick = kernel.Tick(100 + i*14)
			scNow, _, _ := kernel.GetComponent[modern.SecretsStoreComponent](secEnt, eng.Components, modern.CompSecrets)
			if s := modern.FindSecretByID(&scNow, "sec_shred_1"); s != nil {
				s.ExposedTick = 0
				s.EvidenceStrength = 80
			}
			_ = kernel.SetComponent(secEnt, eng.Components, modern.CompSecrets, scNow)
			rawCI, _ := MarshalPayload(CounterIntelPayload{Mode: "shred_evidence", SecretID: "sec_shred_1"})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdCounterIntel, Payload: rawCI})
		}
	})

	t.Run("v2190_irregular_crossing_regularization_acute_mi_and_survival_shelter_lease", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45604, 30, 500_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Irregular crossing with active primary lease -> releases lease & sets IrregularOverstayISO3 (commands_v2190.go:1034-1040)!
		lease := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 120_000, Active: true,
		})
		pc.PrimaryLeaseContractID = lease.ID
		pc.HousingMode = modern.HousingParents
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		var otherISO string
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cid != pc.ResidenceCountryID {
				if occ, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); ok {
					otherISO = occ.ISO3
					break
				}
			}
		}
		if otherISO != "" {
			for i := 1; i <= 15; i++ {
				ws.Clock.Tick = kernel.Tick(i * 2)
				pcCur, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				pcCur.VisaBanUntil = nil
				pcCur.PrimaryLeaseContractID = lease.ID
				if lc := ws.Contracts.Get(lease.ID); lc != nil {
					lc.Active = true
				}
				_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcCur)
				rawIC, _ := MarshalPayload(AttemptIrregularCrossingPayload{TargetISO3: otherISO})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdAttemptIrregularCrossing, Payload: rawIC})
				pcAft, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if pcAft.IrregularOverstayISO3 == otherISO {
					break
				}
			}
		}

		// 2. ApplyRegularization with long residency & family ties -> clears IrregularOverstayISO3 & grants PR (commands_v2190.go:1112-1123)!
		pcReg, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcReg.IrregularOverstayISO3 = cc.ISO3
		pcReg.ResidencyMonths = 120
		pcReg.CriminalRecord = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcReg)
		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:reg_ch", Alive: true})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild})
		for i := 1; i <= 15; i++ {
			ws.Clock.Tick = kernel.Tick(50 + i)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdApplyRegularization}); err == nil {
				pcCheck, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
				if pcCheck.IrregularOverstayISO3 == "" {
					break
				}
			}
		}

		// 3. Survival: EnterShelter with active lease breaks lease (commands_survival.go:489-530)!
		lease2 := ws.Contracts.Add(kernel.Contract{
			Kind: "rent", Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: cc.Currency, Amount: 120_000, Active: true,
		})
		pcSh, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcSh.PrimaryLeaseContractID = lease2.ID
		pcSh.HousingMode = modern.HousingEmergency
		pcSh.ShelterStage = modern.ShelterRoughSleeping
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcSh)
		rawSh, _ := MarshalPayload(EnterShelterPayload{TargetStage: modern.ShelterPublic})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdEnterShelter, Payload: rawSh})

		// 4. Health: stop HRT (commands_health.go:1616-1619) & Acute MI fatal outcome (commands_v2190.go:1382-1386)!
		pcHRT, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcHRT.BiologicalSex = modern.BioSexFemale
		pcHRT.MenopauseOccurred = true
		pcHRT.HRTActive = true
		pcHRT.AgeYears = 88
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcHRT)
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdToggleHRT}); err != nil {
			t.Fatalf("CmdToggleHRT failed: %v", err)
		}
		pcHRTAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if pcHRTAfter.HRTActive {
			t.Fatal("expected HRTActive=false after CmdToggleHRT")
		}

		// Trigger Acute MI storylet delay_care across ticks until fatal path executes!
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		for i := 1; i <= 25; i++ {
			ws.Clock.Tick = kernel.Tick(200 + i)
			actor.Alive = true
			eng.resolveV2190ProgrammaticInterrupt(ctx, kernel.PendingInterrupt{StoryletID: modern.StoryletClinicalAcuteMI}, "delay_care")
			if !actor.Alive {
				break
			}
		}
	})
}

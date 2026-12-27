package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapV2210V2120AndV2180Verticals(t *testing.T) {
	t.Parallel()

	t.Run("v2210_idol_symphony_pro_sports_paralympics_board_and_fandom", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45310, 21, 2_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Idol: audition -> already enrolled guard -> debut_eval prereq -> comeback cooldown -> renew/solo guards!
		pc.IdolCareer = &modern.IdolCareerState{Active: true, Stage: modern.IdolStageTrainee, TraineeMonths: 1, VocalSkill: 20, DanceSkill: 20}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawAud, _ := MarshalPayload(AuditionIdolPayload{AgencyTier: "big_agency"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAuditionIdol, Payload: rawAud}); err == nil {
			t.Fatal("expected already enrolled in active idol track error")
		}
		rawDebut, _ := MarshalPayload(IdolLifecycleActionPayload{Mode: "debut_eval"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdIdolLifecycleAction, Payload: rawDebut}); err == nil {
			t.Fatal("expected debut_eval trainee months/skill prereq error")
		}
		// Promote to debuted idol -> debut_eval rejected, comeback cooldown, renew_contract too early, solo_pivot prereq!
		ws.Clock.Tick = 20
		pc.IdolCareer.Stage = modern.IdolStageGroupActive
		pc.IdolCareer.LastActionTick = ws.Clock.Tick
		pc.IdolCareer.ContractMonthsLeft = 60
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		for _, mode := range []string{"debut_eval", "comeback_tour", "renew_contract", "solo_pivot"} {
			rawM, _ := MarshalPayload(IdolLifecycleActionPayload{Mode: mode})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdIdolLifecycleAction, Payload: rawM}); err == nil {
				t.Fatalf("expected idol lifecycle guard error for mode %q", mode)
			}
		}

		// 2. Symphony audition cooldown & BW cap guard.
		pc.Symphony = &modern.SymphonyCareerState{Instrument: "violin", LastAuditionTick: ws.Clock.Tick}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawSym, _ := MarshalPayload(AuditionSymphonyPayload{Instrument: ""})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAuditionSymphony, Payload: rawSym}); err == nil {
			t.Fatal("expected symphony audition cooldown error")
		}

		// 3. Pro sports contract negotiation (unknown league, cooldown, rookie/max salary clamp) + Paralympics competition!
		pc.SportsProfile = &modern.SportsCareerState{
			Active: true, DisciplineID: "track_sprint", ProTeamLeagueID: "bogus_league", DivisionRank: 1,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawBadLg, _ := MarshalPayload(NegotiateSportsContractPayload{Mode: ""})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateSportsContract, Payload: rawBadLg}); err == nil {
			t.Fatal("expected unknown league error")
		}
		pc.SportsProfile.ProTeamLeagueID = "nba"
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdNegotiateSportsContract, Payload: rawBadLg})

		// CompeteOlympics Paralympic=true across multiple ticks to cover Paralympic medal award & chronicle!
		pc.Disability = &modern.DisabilityProfile{MobilityGMFCS: 2}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		for i := 0; i < 6; i++ {
			ws.Clock.Tick = kernel.Tick(48 * (i + 1))
			rawPara, _ := MarshalPayload(CompeteOlympicsPayload{DisciplineID: "track_sprint", Paralympic: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdCompeteOlympics, Payload: rawPara})
		}

		// 4. Board tournament & club match insufficient cash guards + favorite club adoption.
		rawClub, _ := MarshalPayload(AdoptFavoriteClubPayload{Sport: "football"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAdoptFavoriteClub, Payload: rawClub}); err != nil {
			t.Fatalf("AdoptFavoriteClub failed: %v", err)
		}
		bal := ws.Ledger.Balance(actor.ID, cc.Currency)
		_ = ws.Ledger.Transfer(ws.Clock.Tick, actor.ID, cc.HouseholdPoolID, cc.Currency, bal, "test:drain_v2210", false)
		rawBoard, _ := MarshalPayload(CompeteBoardTournamentPayload{Game: "chess", Tier: "international"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCompeteBoardTournament, Payload: rawBoard}); err == nil {
			t.Fatal("expected insufficient cash for tournament entry fee")
		}
		rawMatch, _ := MarshalPayload(AttendClubMatchPayload{MatchKind: "championship", WithFriends: true})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdAttendClubMatch, Payload: rawMatch}); err == nil {
			t.Fatal("expected insufficient cash for match ticket")
		}
	})

	t.Run("v2120_restaurant_inventor_and_sports_career_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45311, 34, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// Unowned business guards on SetRestaurantOps & ExpandVenueLocation.
		rawBadRest, _ := MarshalPayload(SetRestaurantOpsPayload{BusinessID: 999999, MenuTier: "bistro"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSetRestaurantOps, Payload: rawBadRest}); err == nil {
			t.Fatal("expected unowned business error on SetRestaurantOps")
		}
		rawBadExp, _ := MarshalPayload(ExpandVenueLocationPayload{BusinessID: 999999})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdExpandVenueLocation, Payload: rawBadExp}); err == nil {
			t.Fatal("expected unowned business error on ExpandVenueLocation")
		}

		// StartPrototype underage guard + CommercializePrototype missing prototype guard.
		pc.AgeYears = 15
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawProto, _ := MarshalPayload(StartPrototypePayload{Domain: "consumer_tech"})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdStartPrototype, Payload: rawProto}); err == nil {
			t.Fatal("expected age 18 guard on StartPrototype")
		}
		pc.AgeYears = 34
		pc.SportsProfile = &modern.SportsCareerState{Active: true, DisciplineID: "boxing", DivisionRank: 80}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		// SignSportsEndorsement low rank guard, ScheduleBoutOrSeason (age > 29 wear multiplier!), RetireFromSport default role -> coach!
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSignSportsEndorsement}); err == nil {
			t.Fatal("expected endorsement rank prereq error")
		}
		rawBout, _ := MarshalPayload(ScheduleBoutOrSeasonPayload{DisciplineID: ""})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdScheduleBoutOrSeason, Payload: rawBout})
		rawRet, _ := MarshalPayload(RetireFromSportPayload{TransitionRole: ""})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRetireFromSport, Payload: rawRet}); err != nil {
			t.Fatalf("RetireFromSport default role failed: %v", err)
		}
	})

	t.Run("v2180_savings_fx_moneylender_foundation_grant_and_coown_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45312, 32, 10_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// 1. Frozen savings account withdrawal blocked + over-withdrawal clamped to balance!
		savEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:savings:v2180", Alive: true})
		_ = kernel.SetComponent(savEnt, eng.Components, modern.CompSavings, modern.SavingsAccountComponent{
			Currency: cc.Currency, Balance: 500_000, FrozenByCountryID: pc.ResidenceCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: savEnt.ID, Kind: kernel.RelOwns})
		_ = ws.Ledger.Mint(ws.Clock.Tick, savEnt.ID, cc.Currency, 500_000, "test:sav_bal")

		rawWith, _ := MarshalPayload(WithdrawSavingsPayload{SavingsEntityID: savEnt.ID, AmountLocal: 999_999})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdWithdrawSavings, Payload: rawWith}); err == nil {
			t.Fatal("expected savings account frozen under sanctions error")
		}
		// Unfreeze -> over-withdrawal clamps to Balance!
		_ = kernel.SetComponent(savEnt, eng.Components, modern.CompSavings, modern.SavingsAccountComponent{
			Currency: cc.Currency, Balance: 500_000,
		})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdWithdrawSavings, Payload: rawWith}); err != nil {
			t.Fatalf("WithdrawSavings clamp failed: %v", err)
		}

		// 2. SwapRetailFX zero amount guard.
		rawBadFX, _ := MarshalPayload(SwapRetailFXPayload{TargetCurrency: "eur", Direction: "buy", AmountLocal: 0})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSwapRetailFX, Payload: rawBadFX}); err == nil {
			t.Fatal("expected amount must be > 0 on SwapRetailFX")
		}

		// 3. DirectFoundationGrant with 25 prior grants -> trims GrantHistory to 24!
		escrow := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:fnd:v2180", Alive: true})
		_ = ws.Ledger.Mint(ws.Clock.Tick, escrow.ID, cc.Currency, 5_000_000_00, "test:fnd_escrow")
		hist := make([]modern.FoundationGrantRecord, 25)
		pc.Foundation = &modern.PrivateFoundationAccount{
			Currency: cc.Currency, EscrowEntityID: escrow.ID, InitialCorpus: 5_000_000_00, GrantHistory: hist,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		rawGrant, _ := MarshalPayload(DirectFoundationGrantPayload{Kind: "scholarship", AmountLocal: 100_000_00})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdDirectFoundationGrant, Payload: rawGrant}); err != nil {
			t.Fatalf("DirectFoundationGrant failed: %v", err)
		}
		pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		if len(pcAfter.Foundation.GrantHistory) > 24 {
			t.Fatalf("expected GrantHistory capped at 24, got %d", len(pcAfter.Foundation.GrantHistory))
		}

		// 4. CoOwnProperty guards: unowned property, already has co-owner, invalid co-owner, untrusted stranger!
		propEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:coown", Alive: true})
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 1_000_000_00, CoOwnerID: 123, CoOwnerShareBps: 5000,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: propEnt.ID, Kind: kernel.RelOwns})
		stranger := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:co_str", Alive: true})
		_ = kernel.SetComponent(stranger, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 30})

		for _, pl := range []CoOwnPropertyPayload{
			{PropertyID: 999999, CoOwnerID: stranger.ID, ShareBps: 2500},
			{PropertyID: propEnt.ID, CoOwnerID: stranger.ID, ShareBps: 2500}, // already has co-owner
		} {
			raw, _ := MarshalPayload(pl)
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCoOwnProperty, Payload: raw}); err == nil {
				t.Fatalf("expected CoOwnProperty error for %+v", pl)
			}
		}
		// Clear co-owner -> test invalid co-owner & untrusted stranger!
		_ = kernel.SetComponent(propEnt, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 1_000_000_00,
		})
		for _, badCo := range []kernel.EntityID{999999, stranger.ID} {
			raw, _ := MarshalPayload(CoOwnPropertyPayload{PropertyID: propEnt.ID, CoOwnerID: badCo, ShareBps: 2500})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdCoOwnProperty, Payload: raw}); err == nil {
				t.Fatalf("expected CoOwnProperty co-owner error for %d", badCo)
			}
		}
	})
}

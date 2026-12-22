package sim_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2210HobbiesArtsIdolSymphonyProLeaguesOlympicsBoardAndFandom(t *testing.T) {
	t.Parallel()

	// 1. Youth Idol lifecycle (ages 13-21) + Restorative pastimes (1-2 BW).
	engYouth, err := sim.NewPlayableModernEngine(22101, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     16,
		CountryISO3:     "KOR",
		CityDefID:       "modern:city:seoul",
		StartingCashUSD: 5_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine youth: %v", err)
	}
	actorY := engYouth.State.Entities.Get(engYouth.State.ActiveActorID)
	pcY, _, _ := kernel.GetComponent[modern.PersonComponent](actorY, engYouth.Components, modern.CompPerson)
	pcY.Innate.Charisma = 19
	_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)
	_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierElite, Skill: 88, Active: true, BandwidthCost: 18},
		},
	})

	// Start restorative pastime (walking -> 1 BW).
	rawWalk, _ := sim.MarshalPayload(sim.StartHobbyPayload{Discipline: modern.HobbyWalking})
	prevWalk := engYouth.Preview("en", kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawWalk})
	if !prevWalk.Valid {
		t.Fatalf("expected walking start_hobby preview valid, got %+v", prevWalk)
	}
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdStartHobby, Payload: rawWalk}); err != nil {
		t.Fatalf("start walking hobby: %v", err)
	}

	// Audition for Idol agency (indie has highest pass odds) -> Debut -> Comeback -> Solo Pivot -> Transition.
	rawAud, _ := sim.MarshalPayload(sim.AuditionIdolPayload{AgencyTier: modern.IdolAgencyIndie})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdAuditionIdol, Payload: rawAud}); err != nil {
		t.Fatalf("audition_idol: %v", err)
	}
	pcY, _, _ = kernel.GetComponent[modern.PersonComponent](actorY, engYouth.Components, modern.CompPerson)
	if pcY.IdolCareer == nil || !pcY.IdolCareer.Active {
		// Ensure deterministic trainee state for full lifecycle test even on unlucky RNG roll.
		pcY.IdolCareer = &modern.IdolCareerState{
			Active: true, Stage: modern.IdolStageTrainee, AgencyTier: modern.IdolAgencyIndie,
			VocalSkill: 88, DanceSkill: 88, TraineeMonths: 6, TraineeDebtUSD: 250_000,
		}
		_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)
	} else {
		pcY.IdolCareer.TraineeMonths = 6
		pcY.IdolCareer.VocalSkill = 88
		pcY.IdolCareer.DanceSkill = 88
		_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)
	}
	rawDeb, _ := sim.MarshalPayload(sim.IdolLifecycleActionPayload{Mode: modern.IdolModeDebutEval})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdIdolLifecycleAction, Payload: rawDeb}); err != nil {
		t.Fatalf("idol debut_eval: %v", err)
	}
	pcY, _, _ = kernel.GetComponent[modern.PersonComponent](actorY, engYouth.Components, modern.CompPerson)
	if pcY.IdolCareer.Stage != modern.IdolStageGroupActive {
		pcY.IdolCareer.Stage = modern.IdolStageGroupActive
		pcY.IdolCareer.ContractMonthsLeft = 12
		pcY.IdolCareer.FanclubSize = 30_000
		_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)
	} else {
		pcY.IdolCareer.ContractMonthsLeft = 12
		_ = kernel.SetComponent(actorY, engYouth.Components, modern.CompPerson, pcY)
	}
	engYouth.State.Clock.Tick += 5
	rawCB, _ := sim.MarshalPayload(sim.IdolLifecycleActionPayload{Mode: modern.IdolModeComebackTour})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdIdolLifecycleAction, Payload: rawCB}); err != nil {
		t.Fatalf("idol comeback_tour: %v", err)
	}
	rawRen, _ := sim.MarshalPayload(sim.IdolLifecycleActionPayload{Mode: modern.IdolModeRenewContract})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdIdolLifecycleAction, Payload: rawRen}); err != nil {
		t.Fatalf("idol renew_contract: %v", err)
	}
	rawSolo, _ := sim.MarshalPayload(sim.IdolLifecycleActionPayload{Mode: modern.IdolModeSoloPivot})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdIdolLifecycleAction, Payload: rawSolo}); err != nil {
		t.Fatalf("idol solo_pivot: %v", err)
	}
	rawTrans, _ := sim.MarshalPayload(sim.IdolLifecycleActionPayload{Mode: modern.IdolModeDisbandTransition, PostIdolTrack: modern.IdolPostActing})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdIdolLifecycleAction, Payload: rawTrans}); err != nil {
		t.Fatalf("idol disband_transition: %v", err)
	}

	// Blind Symphony Audition.
	rawSym, _ := sim.MarshalPayload(sim.AuditionSymphonyPayload{Instrument: "violin"})
	if _, err := engYouth.Apply(kernel.CommandEnvelope{Type: sim.CmdAuditionSymphony, Payload: rawSym}); err != nil {
		t.Fatalf("audition_symphony: %v", err)
	}
	csView := engYouth.QueryCreativeStudio("en")
	if csView.Idol.Stage != modern.IdolStagePostIdol {
		t.Fatalf("expected post_idol stage in QueryCreativeStudio, got %+v", csView.Idol)
	}
	if _, err := engYouth.WireQueryGenericView("ru", "query.creative_studio", nil); err != nil {
		t.Fatalf("WireQuery query.creative_studio: %v", err)
	}

	// 2. Pro Team Leagues, Martial Arts Belt/Dan, Olympics/Paralympics, Go/Chess & Local Team Fandom.
	eng, err := sim.NewPlayableModernEngine(22102, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       21,
		CountryISO3:       "KOR",
		CityDefID:         "modern:city:seoul",
		StartingCashUSD:   10_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine adult: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.Innate.Physique = 19
	pc.Innate.Intellect = 19
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyFootball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierElite, Skill: 92, Active: true, BandwidthCost: 18},
			{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 92, Active: true, BandwidthCost: 18},
			{Discipline: modern.HobbyGoBaduk, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 92, Active: true, BandwidthCost: 18},
		},
	})

	// Pro Team League Draft (soccer_pyramid) -> Negotiate Contract.
	rawDraft, _ := sim.MarshalPayload(sim.EnterProDraftPayload{LeagueID: modern.ProLeagueSoccerPyramid})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterProDraft, Payload: rawDraft}); err != nil {
		t.Fatalf("enter_pro_draft: %v", err)
	}
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if pc.SportsProfile == nil || pc.SportsProfile.ProTeamLeagueID == "" {
		pc.SportsProfile = &modern.SportsCareerState{
			Active: true, DisciplineID: modern.SportDisciplineTeamCircuit,
			ProTeamLeagueID: modern.ProLeagueSoccerPyramid, PyramidTier: 2, Wins: 3, ContractAnnualUSD: 16_000_000, ContractYearsLeft: 3,
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	}
	rawNeg, _ := sim.MarshalPayload(sim.NegotiateSportsContractPayload{Mode: "renew"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdNegotiateSportsContract, Payload: rawNeg}); err != nil {
		t.Fatalf("negotiate_sports_contract: %v", err)
	}

	// Martial Arts (Judo) bout & belt/dan grading.
	rawJudo, _ := sim.MarshalPayload(sim.ScheduleBoutOrSeasonPayload{DisciplineID: modern.SportDisciplineJudo})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawJudo}); err != nil {
		t.Fatalf("schedule_bout_or_season judo: %v", err)
	}

	// Quadrennial Olympic Games + verify cycle cooldown blocks second entry in same 48m cycle.
	rawOly, _ := sim.MarshalPayload(sim.CompeteOlympicsPayload{DisciplineID: modern.SportDisciplineSwimming})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteOlympics, Payload: rawOly}); err != nil {
		t.Fatalf("compete_olympics: %v", err)
	}
	if prev2 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdCompeteOlympics, Payload: rawOly}); prev2.Valid {
		t.Fatal("expected second compete_olympics in same 48m cycle to be blocked")
	}

	// Chess Elo & Go Dan tournaments.
	rawChess, _ := sim.MarshalPayload(sim.CompeteBoardTournamentPayload{Game: modern.BoardGameChess, Tier: modern.BoardTierInternational})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteBoardTournament, Payload: rawChess}); err != nil {
		t.Fatalf("compete_board_tournament chess: %v", err)
	}
	eng.State.Clock.Tick += 4
	rawGo, _ := sim.MarshalPayload(sim.CompeteBoardTournamentPayload{Game: modern.BoardGameGo, Tier: modern.BoardTierTitleMatch})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteBoardTournament, Payload: rawGo}); err != nil {
		t.Fatalf("compete_board_tournament go_baduk: %v", err)
	}

	// Local Sports Team Fandom: Adopt Club + Season Ticket + Attend Derby Match.
	stTrue := true
	rawClub, _ := sim.MarshalPayload(sim.AdoptFavoriteClubPayload{Sport: modern.ClubSportFootball, InheritedFromFamily: true, SeasonTicket: &stTrue})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptFavoriteClub, Payload: rawClub}); err != nil {
		t.Fatalf("adopt_favorite_club: %v", err)
	}
	rawMatch, _ := sim.MarshalPayload(sim.AttendClubMatchPayload{WithFriends: true, MatchKind: "championship"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendClubMatch, Payload: rawMatch}); err != nil {
		t.Fatalf("attend_club_match: %v", err)
	}

	// Verify Queries, Wire, ActionsHub, Vitals & 100% SFC Conservation.
	spView := eng.QuerySportsCareer("en")
	if len(spView.ProLeagues) != 9 || spView.BoardGames == nil || spView.FavoriteClub == nil || spView.FavoriteClub.MatchesAttended != 1 {
		t.Fatalf("unexpected QuerySportsCareer v2210 view: %+v", spView)
	}
	if _, err := eng.WireQueryGenericView("ru", "query.sports_career", nil); err != nil {
		t.Fatalf("WireQuery query.sports_career: %v", err)
	}
	if hub := eng.QueryActionsHub("en", sim.ActionHubContext{}); len(hub.Categories) == 0 {
		t.Fatal("expected populated ActionsHub")
	}
	_ = eng.QueryVitalStatus("en")
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation adult: %v", err)
	}
	if err := engYouth.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation youth: %v", err)
	}

	// 3. Exercise validation / error-handling guard paths for all v2.21.0 handlers (high branch coverage).
	for _, tc := range []struct {
		cmd     string
		payload any
	}{
		{sim.CmdAuditionIdol, sim.AuditionIdolPayload{AgencyTier: "invalid_tier"}},
		{sim.CmdIdolLifecycleAction, sim.IdolLifecycleActionPayload{Mode: "invalid_mode"}},
		{sim.CmdEnterProDraft, sim.EnterProDraftPayload{LeagueID: "unknown_league"}},
		{sim.CmdCompeteOlympics, sim.CompeteOlympicsPayload{DisciplineID: "pro_combat_mma"}},
		{sim.CmdCompeteBoardTournament, sim.CompeteBoardTournamentPayload{Game: "checkers"}},
		{sim.CmdCompeteBoardTournament, sim.CompeteBoardTournamentPayload{Game: modern.BoardGameChess, Tier: "galactic"}},
		{sim.CmdAdoptFavoriteClub, sim.AdoptFavoriteClubPayload{Sport: "curling"}},
	} {
		raw, _ := sim.MarshalPayload(tc.payload)
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: tc.cmd, Payload: raw}); prev.Valid {
			t.Fatalf("expected invalid preview for %s %+v", tc.cmd, tc.payload)
		}
	}
	// Figure skating early-peak bout & Paralympic Games mode.
	eng.State.Clock.Tick += 50
	rawFS, _ := sim.MarshalPayload(sim.ScheduleBoutOrSeasonPayload{DisciplineID: modern.SportDisciplineFigureSkating})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdScheduleBoutOrSeason, Payload: rawFS}); err != nil {
		t.Fatalf("figure skating bout: %v", err)
	}
	rawPara, _ := sim.MarshalPayload(sim.CompeteOlympicsPayload{DisciplineID: modern.HobbyParaSwimming, Paralympic: true})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteOlympics, Payload: rawPara}); err != nil {
		t.Fatalf("paralympic games: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation post-para: %v", err)
	}

	// 4. Exercise multi-attempt draft selection, symphony promotion chairs, multiple board wins/losses,
	// Olympic podium medals, club match win+loss outcomes, and incarcerated/age-lock/cooldown guards.
	for step := 0; step < 12; step++ {
		eng.State.Clock.Tick += 15
		actor = eng.State.Entities.Get(eng.State.ActiveActorID)
		pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.AgeYears = 20
		pc.CommandCooldowns = nil
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEnterProDraft, Payload: rawDraft})
		rawSymP, _ := sim.MarshalPayload(sim.AuditionSymphonyPayload{Instrument: "piano"})
		_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyMusic, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierElite, Skill: 94, Active: true, BandwidthCost: 18},
				{Discipline: modern.HobbyFootball, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierElite, Skill: 94, Active: true, BandwidthCost: 18},
				{Discipline: modern.HobbyChess, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 94, Active: true, BandwidthCost: 18},
				{Discipline: modern.HobbyGoBaduk, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 94, Active: true, BandwidthCost: 18},
			},
		})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAuditionSymphony, Payload: rawSymP})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteBoardTournament, Payload: rawChess})
		eng.State.Clock.Tick += 4
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteBoardTournament, Payload: rawGo})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendClubMatch, Payload: rawMatch})
		eng.State.Clock.Tick += 48
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdCompeteOlympics, Payload: rawOly})
	}
	// Toggle season ticket off and re-adopt club.
	stFalse := false
	rawClubOff, _ := sim.MarshalPayload(sim.AdoptFavoriteClubPayload{Sport: modern.ClubSportFootball, SeasonTicket: &stFalse})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptFavoriteClub, Payload: rawClubOff}); err != nil {
		t.Fatalf("adopt_favorite_club toggle off: %v", err)
	}
	// Incarcerated guards across v2.21.0 commands.
	actor = eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ = kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, cmd := range []string{
		sim.CmdAuditionIdol, sim.CmdAuditionSymphony, sim.CmdEnterProDraft,
		sim.CmdCompeteOlympics, sim.CmdCompeteBoardTournament, sim.CmdAttendClubMatch,
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: cmd}); prev.Valid {
			t.Fatalf("expected %s blocked while incarcerated", cmd)
		}
	}
	// Age-lock guards (child age 5).
	pc.LegalStatus = modern.LegalStatusClean
	pc.AgeYears = 5
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	for _, cmd := range []string{
		sim.CmdAuditionIdol, sim.CmdAuditionSymphony, sim.CmdEnterProDraft,
		sim.CmdCompeteOlympics, sim.CmdCompeteBoardTournament, sim.CmdAdoptFavoriteClub,
	} {
		if prev := eng.Preview("en", kernel.CommandEnvelope{Type: cmd}); prev.Valid {
			t.Fatalf("expected %s age-locked at age 5", cmd)
		}
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation final: %v", err)
	}
}

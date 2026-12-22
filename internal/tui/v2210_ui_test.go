package tui_test

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV2210HobbiesArtsSportsOlympicsBoardAndFandomUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(22109, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       23,
		CountryISO3:       "JPN",
		CityDefID:         "modern:city:tokyo",
		StartingCashUSD:   8_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.IdolCareer = &modern.IdolCareerState{
		Active: true, Stage: modern.IdolStageGroupActive, AgencyTier: modern.IdolAgencyBig,
		VocalSkill: 82, DanceSkill: 86, FanclubSize: 120_000, ContractMonthsLeft: 48,
	}
	pc.Symphony = &modern.SymphonyCareerState{
		Active: true, ChairRank: modern.SymphonyChairConcertmaster, OrchestraTier: modern.SymphonyTierWorld,
		Instrument: "violin", ConcertsPlayed: 24, MonthlyStipendUSD: 1_500_000,
	}
	pc.SportsProfile = &modern.SportsCareerState{
		Active: true, DisciplineID: modern.SportDisciplineJudo, LeagueID: modern.SportLeagueWorld,
		DivisionRank: 2, Wins: 14, Losses: 1, ChampionshipTitles: 2,
		ProTeamLeagueID: modern.ProLeagueNPB, MartialArtDiscipline: modern.SportDisciplineJudo, BeltDanGrade: 5,
		OlympicGold: 1, OlympicSilver: 1, OlympicPensionMonthlyUSD: 65_000,
	}
	pc.BoardGames = &modern.BoardGameRatingState{
		ChessElo: 2540, ChessPeakElo: 2540, ChessTitle: "GM",
		GoRank: "7-dan", GoDan: 7,
	}
	pc.FavoriteClub = &modern.FavoriteClubState{
		ClubID: "fc_tokyo", Sport: modern.ClubSportFootball, MatchesAttended: 18, SeasonTicketActive: true,
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyWalking, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, Skill: 40, Active: true, BandwidthCost: 1},
			{Discipline: modern.HobbyCalligraphy, Domain: modern.HobbyDomainArts, Tier: modern.HobbyTierCasual, Skill: 62, Active: true, BandwidthCost: 2},
			{Discipline: modern.HobbyGoBaduk, Domain: modern.HobbyDomainTech, Tier: modern.HobbyTierElite, Skill: 88, Active: true, BandwidthCost: 18},
		},
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabCareer
	m.ShowDrawer = true

	for _, vp := range []struct{ w, h int }{{120, 36}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.RenderFrame()
			assertFrameGeometry(t, "v2210_career_"+lang, frame, vp.w, vp.h)
		}
	}
}

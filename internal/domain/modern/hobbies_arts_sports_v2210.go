package modern

import (
	"math"
	"strings"

	"birthseed/internal/kernel"
)

// --- v2.21.0 Wave L: Performing Arts (Idol / Symphony), Pro Team Leagues, Martial Arts,
// Olympics / Paralympics, Go (1-9 Dan) & Chess (Elo/Titles), and Local Team Fandom ---

// Performing arts & Idol constants.
const (
	IdolStageTrainee     = "trainee"
	IdolStageGroupActive = "group_active"
	IdolStageSoloActive  = "solo_active"
	IdolStagePostIdol    = "post_idol"

	IdolAgencyIndie   = "indie"
	IdolAgencyMidTier = "mid_tier"
	IdolAgencyBig     = "big_agency"

	IdolModeDebutEval         = "debut_eval"
	IdolModeComebackTour      = "comeback_tour"
	IdolModeRenewContract     = "renew_contract"
	IdolModeSoloPivot         = "solo_pivot"
	IdolModeDisbandTransition = "disband_transition"

	IdolPostActing    = "acting"
	IdolPostProducing = "producing"
	IdolPostBusiness  = "business"

	IdolTraineeBWCost = 14
	IdolActiveBWCost  = 12
	IdolContractTermM = 84 // standard 7-year idol contract

	SymphonyChairSection       = "section_musician"
	SymphonyChairPrincipal     = "principal_chair"
	SymphonyChairConcertmaster = "concertmaster"
	SymphonyChairSoloist       = "touring_soloist"
	SymphonyChairConductor     = "conductor"

	SymphonyTierRegional = "regional"
	SymphonyTierNational = "national"
	SymphonyTierWorld    = "world_philharmonic"

	SymphonyActiveBWCost = 8
)

// New v2.21.0 sports disciplines, 5 distinct martial arts, and major regional pro team leagues.
const (
	SportDisciplineSwimming      = "swimming"
	SportDisciplineFigureSkating = "figure_skating"
	SportDisciplineTrackAndField = "track_and_field"

	// 5 distinct martial arts disciplines (split from umbrella martial_arts).
	SportDisciplineJudo      = "judo"
	SportDisciplineKarate    = "karate"
	SportDisciplineTaekwondo = "taekwondo"
	SportDisciplineKendo     = "kendo"
	SportDisciplineSambo     = "sambo"

	// Major regional pro team league archetypes.
	ProLeagueMLB           = "mlb"
	ProLeagueNPB           = "npb"
	ProLeagueKBO           = "kbo"
	ProLeagueNFL           = "nfl"
	ProLeagueNBA           = "nba"
	ProLeagueEuroLeague    = "euroleague"
	ProLeagueNHL           = "nhl"
	ProLeagueKHL           = "khl"
	ProLeagueSoccerPyramid = "soccer_pyramid"

	// Board game tournament modes.
	BoardGameChess = "chess"
	BoardGameGo    = "go_baduk"

	BoardTierLocal         = "local"
	BoardTierNational      = "national"
	BoardTierInternational = "international"
	BoardTierTitleMatch    = "title_match"

	// Local fandom sports.
	ClubSportFootball   = "football"
	ClubSportBasketball = "basketball"
	ClubSportBaseball   = "baseball"
	ClubSportIceHockey  = "ice_hockey"

	OlympicsCycleMonths = 48
)

// IdolCareerState tracks the K-Pop / Pop Idol trainee -> group debut -> 7-year contract -> post-idol lifecycle.
type IdolCareerState struct {
	Active             bool          `json:"active"`
	Stage              string        `json:"stage,omitempty"`       // trainee | group_active | solo_active | post_idol
	AgencyTier         string        `json:"agency_tier,omitempty"` // indie | mid_tier | big_agency
	VocalSkill         float64       `json:"vocal_skill,omitempty"`
	DanceSkill         float64       `json:"dance_skill,omitempty"`
	TraineeDebtUSD     kernel.Amount `json:"trainee_debt_usd,omitempty"`
	TraineeMonths      int           `json:"trainee_months,omitempty"`
	ContractMonthsLeft int           `json:"contract_months_left,omitempty"`
	FanclubSize        int64         `json:"fanclub_size,omitempty"`
	ComebacksCount     int           `json:"comebacks_count,omitempty"`
	TouringRevenueUSD  kernel.Amount `json:"touring_revenue_usd,omitempty"`
	ScrutinyHeat       float64       `json:"scrutiny_heat,omitempty"`
	PostIdolTrack      string        `json:"post_idol_track,omitempty"` // acting | producing | business
	LastActionTick     kernel.Tick   `json:"last_action_tick,omitempty"`
}

// SymphonyCareerState tracks the blind orchestral audition & conservatory symphony chair progression.
type SymphonyCareerState struct {
	Active              bool          `json:"active"`
	ChairRank           string        `json:"chair_rank,omitempty"`     // section_musician | principal_chair | concertmaster | touring_soloist | conductor
	Instrument          string        `json:"instrument,omitempty"`     // violin | cello | piano | flute | horn | conducting
	OrchestraTier       string        `json:"orchestra_tier,omitempty"` // regional | national | world_philharmonic
	AuditionsPassed     int           `json:"auditions_passed,omitempty"`
	ConcertsPlayed      int           `json:"concerts_played,omitempty"`
	ConservatoryBonus   bool          `json:"conservatory_bonus,omitempty"`
	MonthlyStipendUSD   kernel.Amount `json:"monthly_stipend_usd,omitempty"`
	LifetimeEarningsUSD kernel.Amount `json:"lifetime_earnings_usd,omitempty"`
	LastAuditionTick    kernel.Tick   `json:"last_audition_tick,omitempty"`
}

// BoardGameRatingState tracks explicit Chess Elo / FIDE titles (FM..Super-GM) and Go (Baduk/Weiqi) 1-Dan..9-Dan ranks.
type BoardGameRatingState struct {
	ChessElo          int           `json:"chess_elo,omitempty"`
	ChessPeakElo      int           `json:"chess_peak_elo,omitempty"`
	ChessTitle        string        `json:"chess_title,omitempty"` // "" | CM | FM | IM | GM | Super-GM
	ChessTournaments  int           `json:"chess_tournaments,omitempty"`
	ChessTitlesWon    int           `json:"chess_titles_won,omitempty"`
	GoRank            string        `json:"go_rank,omitempty"` // "" | kyu | insei | 1-dan .. 9-dan
	GoDan             int           `json:"go_dan,omitempty"`  // 0..9
	GoTournaments     int           `json:"go_tournaments,omitempty"`
	GoTitleMatchesWon int           `json:"go_title_matches_won,omitempty"`
	LifetimePrizeUSD  kernel.Amount `json:"lifetime_prize_usd,omitempty"`
	LastBoardCompTick kernel.Tick   `json:"last_board_comp_tick,omitempty"`
}

// FavoriteClubState tracks local hometown sports team fandom, season tickets, and decades of shared beats.
type FavoriteClubState struct {
	ClubID                 string      `json:"club_id,omitempty"`
	Sport                  string      `json:"sport,omitempty"` // football | basketball | baseball | ice_hockey
	CityDefID              string      `json:"city_def_id,omitempty"`
	CountryISO3            string      `json:"country_iso3,omitempty"`
	InheritedFromFamily    bool        `json:"inherited_from_family,omitempty"`
	SeasonTicketActive     bool        `json:"season_ticket_active,omitempty"`
	MatchesAttended        int         `json:"matches_attended,omitempty"`
	ChampionshipsWitnessed int         `json:"championships_witnessed,omitempty"`
	HeartbreaksWitnessed   int         `json:"heartbreaks_witnessed,omitempty"`
	LoyaltyMonths          int         `json:"loyalty_months,omitempty"`
	LastMatchTick          kernel.Tick `json:"last_match_tick,omitempty"`
}

// ProTeamLeagueSpec defines regional pro team leagues (MLB/NPB/KBO, NFL, NBA/EuroLeague, NHL/KHL, Soccer Pyramid).
type ProTeamLeagueSpec struct {
	ID                 string
	Sport              string
	PrimaryCountries   []string
	HasPromoRelegation bool
	RookieAnnualUSD    kernel.Amount
	MaxAnnualUSD       kernel.Amount
	MinDraftAge        int
	MaxDraftAge        int
}

var canonicalProTeamLeagues = []ProTeamLeagueSpec{
	{ID: ProLeagueMLB, Sport: ClubSportBaseball, PrimaryCountries: []string{"USA", "CAN", "DOM", "VEN", "JPN"}, RookieAnnualUSD: 74_000_000, MaxAnnualUSD: 420_000_000, MinDraftAge: 18, MaxDraftAge: 26},
	{ID: ProLeagueNPB, Sport: ClubSportBaseball, PrimaryCountries: []string{"JPN"}, RookieAnnualUSD: 14_000_000, MaxAnnualUSD: 240_000_000, MinDraftAge: 18, MaxDraftAge: 27},
	{ID: ProLeagueKBO, Sport: ClubSportBaseball, PrimaryCountries: []string{"KOR"}, RookieAnnualUSD: 8_000_000, MaxAnnualUSD: 160_000_000, MinDraftAge: 18, MaxDraftAge: 27},
	{ID: ProLeagueNFL, Sport: ClubSportFootball, PrimaryCountries: []string{"USA"}, RookieAnnualUSD: 79_500_000, MaxAnnualUSD: 450_000_000, MinDraftAge: 20, MaxDraftAge: 26},
	{ID: ProLeagueNBA, Sport: ClubSportBasketball, PrimaryCountries: []string{"USA", "CAN"}, RookieAnnualUSD: 110_000_000, MaxAnnualUSD: 480_000_000, MinDraftAge: 19, MaxDraftAge: 26},
	{ID: ProLeagueEuroLeague, Sport: ClubSportBasketball, PrimaryCountries: []string{"ESP", "FRA", "DEU", "ITA", "GRC", "TUR", "SRB", "LTU"}, RookieAnnualUSD: 18_000_000, MaxAnnualUSD: 220_000_000, MinDraftAge: 18, MaxDraftAge: 28},
	{ID: ProLeagueNHL, Sport: ClubSportIceHockey, PrimaryCountries: []string{"USA", "CAN", "SWE", "FIN", "CZE", "RUS"}, RookieAnnualUSD: 77_500_000, MaxAnnualUSD: 360_000_000, MinDraftAge: 18, MaxDraftAge: 26},
	{ID: ProLeagueKHL, Sport: ClubSportIceHockey, PrimaryCountries: []string{"RUS", "KAZ", "BLR"}, RookieAnnualUSD: 12_000_000, MaxAnnualUSD: 180_000_000, MinDraftAge: 18, MaxDraftAge: 28},
	{ID: ProLeagueSoccerPyramid, Sport: ClubSportFootball, PrimaryCountries: []string{"GBR", "ESP", "DEU", "ITA", "FRA", "BRA", "ARG", "NLD", "PRT"}, HasPromoRelegation: true, RookieAnnualUSD: 16_000_000, MaxAnnualUSD: 440_000_000, MinDraftAge: 17, MaxDraftAge: 28},
}

// CanonicalProTeamLeagues returns a defensive copy of all regional pro team leagues.
func CanonicalProTeamLeagues() []ProTeamLeagueSpec {
	out := make([]ProTeamLeagueSpec, len(canonicalProTeamLeagues))
	copy(out, canonicalProTeamLeagues)
	return out
}

// LookupProTeamLeague returns metadata for a regional pro team league.
func LookupProTeamLeague(id string) (ProTeamLeagueSpec, bool) {
	for _, s := range canonicalProTeamLeagues {
		if s.ID == id {
			return s, true
		}
	}
	return ProTeamLeagueSpec{}, false
}

// ActiveIdolBandwidth returns monthly bandwidth for an active Idol trainee or performing group/solo artist.
func ActiveIdolBandwidth(ic *IdolCareerState) int {
	if ic == nil || !ic.Active {
		return 0
	}
	switch ic.Stage {
	case IdolStageTrainee:
		return IdolTraineeBWCost
	case IdolStageGroupActive, IdolStageSoloActive:
		return IdolActiveBWCost
	default:
		return 0
	}
}

// ActiveSymphonyBandwidth returns monthly bandwidth for an active Symphony Orchestra musician/conductor.
func ActiveSymphonyBandwidth(sym *SymphonyCareerState) int {
	if sym == nil || !sym.Active {
		return 0
	}
	return SymphonyActiveBWCost
}

// ComputeIdolAuditionOdds computes deterministic idol agency audition odds (ages 13..21).
func ComputeIdolAuditionOdds(ageYears int, charisma int, musicSkill float64, agencyTier string) float64 {
	base := 0.56
	switch agencyTier {
	case IdolAgencyBig:
		base = 0.28
	case IdolAgencyMidTier:
		base = 0.42
	}
	chaDelta := clampApt(float64(charisma-10)*0.025, -0.14, 0.22)
	musDelta := clampApt((musicSkill-20.0)*0.0045, -0.05, 0.24)
	ageDelta := 0.0
	if ageYears >= 14 && ageYears <= 18 {
		ageDelta = 0.06
	} else if ageYears >= 20 {
		ageDelta = -0.06
	}
	return clampApt(base+chaDelta+musDelta+ageDelta, 0.12, 0.90)
}

// ComputeIdolDebutOdds computes debut evaluation check odds for an active Idol trainee.
func ComputeIdolDebutOdds(ic *IdolCareerState, charisma int) float64 {
	if ic == nil || ic.Stage != IdolStageTrainee {
		return 0
	}
	avgSkill := 0.5 * (ic.VocalSkill + ic.DanceSkill)
	tenureBoost := math.Min(0.18, float64(ic.TraineeMonths)*0.01)
	chaBoost := clampApt(float64(charisma-10)*0.02, -0.10, 0.16)
	odds := 0.30 + clampApt((avgSkill-40.0)*0.01, -0.15, 0.38) + tenureBoost + chaBoost
	return clampApt(odds, 0.15, 0.92)
}

// ComputeIdolComebackRevenueUSD computes bounded Pareto comeback & touring payout (USD minor units)
// and net artist payout after agency trainee-debt recoupment.
func ComputeIdolComebackRevenueUSD(ic *IdolCareerState, reputation float64, u float64) (grossUSD, artistShareUSD, debtPaidUSD kernel.Amount, fanGain int64) {
	if ic == nil || (ic.Stage != IdolStageGroupActive && ic.Stage != IdolStageSoloActive) {
		return 0, 0, 0, 0
	}
	u = clampApt(u, 0, 1)
	agencyMult := 1.0
	switch ic.AgencyTier {
	case IdolAgencyBig:
		agencyMult = 1.65
	case IdolAgencyMidTier:
		agencyMult = 1.25
	}
	pareto := 0.75
	switch {
	case u > 0.96:
		pareto = 2.80
	case u > 0.80:
		pareto = 1.55
	case u < 0.20:
		pareto = 0.45
	}
	avgSk := 0.5 * (ic.VocalSkill + ic.DanceSkill)
	fanMult := 1.0 + math.Log10(float64(max(int64(100), ic.FanclubSize)))*0.35
	repMult := 1.0 + clampApt(reputation, 0, 100)*0.004
	scrutinyDrag := 1.0 - clampApt(ic.ScrutinyHeat/250.0, 0, 0.30)
	gross := kernel.Amount(math.Round(1_200_000 * agencyMult * pareto * fanMult * repMult * scrutinyDrag * (0.65 + avgSk/150.0)))
	// Cap single comeback realistically below Pareto exploit threshold ($350k gross).
	if gross > 35_000_000 {
		gross = 35_000_000
	}
	splitBps := int64(3000) // 30% group artist share
	if ic.Stage == IdolStageSoloActive {
		splitBps = 5500 // 55% solo artist share
	}
	if ic.ComebacksCount >= 4 {
		splitBps += 1000 // renewed contract bump
	}
	artistGross, _ := kernel.MulDiv(gross, splitBps, 10_000)
	if ic.TraineeDebtUSD > 0 && artistGross > 0 {
		recoup, _ := kernel.MulDiv(artistGross, 5000, 10_000)
		if recoup > ic.TraineeDebtUSD {
			recoup = ic.TraineeDebtUSD
		}
		debtPaidUSD = recoup
		artistShareUSD = artistGross - recoup
	} else {
		artistShareUSD = artistGross
	}
	fanGain = int64(math.Round((4_000 + float64(ic.FanclubSize)*0.08 + avgSk*65.0) * agencyMult * pareto * scrutinyDrag))
	if fanGain < 500 {
		fanGain = 500
	}
	if fanGain > 600_000 {
		fanGain = 600_000
	}
	return gross, artistShareUSD, debtPaidUSD, fanGain
}

// SymphonyNextChair returns the next orchestral chair promotion step.
func SymphonyNextChair(cur string) string {
	switch cur {
	case "":
		return SymphonyChairSection
	case SymphonyChairSection:
		return SymphonyChairPrincipal
	case SymphonyChairPrincipal:
		return SymphonyChairConcertmaster
	case SymphonyChairConcertmaster:
		return SymphonyChairSoloist
	case SymphonyChairSoloist:
		return SymphonyChairConductor
	default:
		return SymphonyChairConductor
	}
}

// SymphonyMonthlyStipendFor returns monthly USD minor units for chair & orchestra tier.
func SymphonyMonthlyStipendFor(chair, tier string) kernel.Amount {
	var base kernel.Amount
	switch chair {
	case SymphonyChairPrincipal:
		base = 750_000 // $7,500/mo
	case SymphonyChairConcertmaster:
		base = 1_150_000 // $11,500/mo
	case SymphonyChairSoloist:
		base = 1_550_000 // $15,500/mo
	case SymphonyChairConductor:
		base = 2_100_000 // $21,000/mo
	default:
		base = 480_000 // $4,800/mo
	}
	switch tier {
	case SymphonyTierNational:
		if v, err := kernel.MulDiv(base, 130, 100); err == nil {
			return v
		}
	case SymphonyTierWorld:
		if v, err := kernel.MulDiv(base, 175, 100); err == nil {
			return v
		}
	}
	return base
}

// ComputeSymphonyAuditionOdds computes blind orchestral audition success odds behind a screen
// (strictly skill/conservatory/aesthetic driven — blind audition eliminates demographic bias).
func ComputeSymphonyAuditionOdds(musicSkill float64, hasConservatory bool, aesthetic int, curChair string) float64 {
	req := 45.0
	switch curChair {
	case SymphonyChairSection:
		req = 62.0
	case SymphonyChairPrincipal:
		req = 74.0
	case SymphonyChairConcertmaster:
		req = 82.0
	case SymphonyChairSoloist:
		req = 88.0
	}
	base := 0.34 + clampApt((musicSkill-req)*0.014, -0.22, 0.36)
	if hasConservatory {
		base += 0.14
	}
	base += clampApt(float64(aesthetic-10)*0.015, -0.08, 0.14)
	return clampApt(base, 0.10, 0.90)
}

// IsMartialArtDiscipline reports whether id is one of the 5 distinct v2.21.0 martial arts disciplines.
func IsMartialArtDiscipline(id string) bool {
	switch id {
	case SportDisciplineJudo, SportDisciplineKarate, SportDisciplineTaekwondo, SportDisciplineKendo, SportDisciplineSambo:
		return true
	default:
		return false
	}
}

// MartialArtRegionalPrestigeMult returns country-calibrated prestige & purse multiplier for a martial art.
func MartialArtRegionalPrestigeMult(disciplineID, countryISO3 string) float64 {
	iso := strings.ToUpper(strings.TrimSpace(countryISO3))
	switch disciplineID {
	case SportDisciplineJudo:
		switch iso {
		case "JPN", "FRA", "KOR", "RUS", "GEO", "BRA":
			return 1.25
		}
	case SportDisciplineKarate:
		switch iso {
		case "JPN", "FRA", "ITA", "ESP", "USA", "IRN":
			return 1.20
		}
	case SportDisciplineTaekwondo:
		switch iso {
		case "KOR", "CHN", "USA", "GBR", "TUR", "MEX":
			return 1.25
		}
	case SportDisciplineKendo:
		switch iso {
		case "JPN", "KOR", "BRA", "USA":
			return 1.22
		}
	case SportDisciplineSambo:
		switch iso {
		case "RUS", "KAZ", "BLR", "UZB", "GEO", "BUL":
			return 1.28
		}
	}
	return 1.00
}

// BeltDanLabelKey returns the localization key for a martial arts belt/dan grade (0..10).
func BeltDanLabelKey(dan int) string {
	if dan <= 0 {
		return "modern.sports.belt.kyu"
	}
	if dan >= 10 {
		return "modern.sports.belt.dan_10"
	}
	return "modern.sports.belt.dan_" + string(rune('0'+dan))
}

// IsOlympicDiscipline reports whether a sports discipline or hobby qualifies for Olympic/Paralympic Games.
func IsOlympicDiscipline(id string) bool {
	switch id {
	case SportDisciplineSwimming, SportDisciplineFigureSkating, SportDisciplineTrackAndField,
		SportDisciplineTrackField, SportDisciplineBoxing, SportDisciplineJudo, SportDisciplineTaekwondo,
		SportDisciplineTeamCircuit, HobbyBasketball, HobbyFootball, HobbyTennis,
		HobbySailing, HobbyParaAthletics, HobbyWheelchairBasketball, HobbyParaSwimming, HobbyGoalball:
		return true
	default:
		return false
	}
}

// OlympicMedalReward describes country-authentic Olympic/Paralympic medallist one-time bonus,
// Korea-style pension points, and lifetime monthly state stipend (USD minor units, 100% SFC via TreasuryID).
type OlympicMedalReward struct {
	OneTimeBonusUSD   kernel.Amount
	PensionPointsAdd  int
	MonthlyStipendUSD kernel.Amount
}

// ComputeOlympicMedalReward returns empirical country-authentic national Olympic/Paralympic medallist
// bonuses & lifetime pensions (USA USOPC Operation Gold, KOR KSPO pension points, RUS/CHN/EU/JPN stipends).
func ComputeOlympicMedalReward(countryISO3 string, medal string, prevPoints int) OlympicMedalReward {
	iso := strings.ToUpper(strings.TrimSpace(countryISO3))
	var out OlympicMedalReward
	switch medal {
	case "gold":
		out.PensionPointsAdd = 90
	case "silver":
		out.PensionPointsAdd = 70
	case "bronze":
		out.PensionPointsAdd = 40
	default:
		return out
	}

	switch iso {
	case "USA":
		// USOPC Operation Gold: $37,500 Gold / $22,500 Silver / $15,000 Bronze (no lifetime state pension).
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 3_750_000
		case "silver":
			out.OneTimeBonusUSD = 2_250_000
		case "bronze":
			out.OneTimeBonusUSD = 1_500_000
		}
	case "KOR":
		// KSPO: ~KRW 63M/35M/25M lump-sum (~$46k/$25k/$18k) + lifetime pension points capped at ~$1,000/mo.
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 4_600_000
		case "silver":
			out.OneTimeBonusUSD = 2_500_000
		case "bronze":
			out.OneTimeBonusUSD = 1_800_000
		}
		totalPts := prevPoints + out.PensionPointsAdd
		if totalPts >= 20 {
			monthly := kernel.Amount(min(100_000, (totalPts/10)*9_500)) // up to $1,000/mo
			out.MonthlyStipendUSD = monthly
		}
	case "RUS":
		// Federal medal bonuses (~$45k/$28k/$19k) + Presidential Olympic champion lifetime stipend (~$650/mo).
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 4_500_000
			out.MonthlyStipendUSD = 65_000
		case "silver":
			out.OneTimeBonusUSD = 2_800_000
			out.MonthlyStipendUSD = 40_000
		case "bronze":
			out.OneTimeBonusUSD = 1_900_000
			out.MonthlyStipendUSD = 25_000
		}
	case "CHN":
		// National sports commission bonus + lifetime athlete annuity.
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 5_000_000
			out.MonthlyStipendUSD = 55_000
		case "silver":
			out.OneTimeBonusUSD = 3_000_000
			out.MonthlyStipendUSD = 35_000
		case "bronze":
			out.OneTimeBonusUSD = 1_800_000
			out.MonthlyStipendUSD = 20_000
		}
	case "FRA", "DEU", "ITA", "ESP", "POL", "NLD", "HUN", "GRC":
		// European national committee medal bonus + Olympic champion lifelong pension stipend.
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 6_500_000
			out.MonthlyStipendUSD = 75_000
		case "silver":
			out.OneTimeBonusUSD = 3_500_000
			out.MonthlyStipendUSD = 45_000
		case "bronze":
			out.OneTimeBonusUSD = 2_000_000
			out.MonthlyStipendUSD = 25_000
		}
	case "JPN":
		// JOC medal bonuses (~¥5M/¥2M/¥1M => ~$35k/$14k/$7k).
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 3_500_000
			out.MonthlyStipendUSD = 30_000
		case "silver":
			out.OneTimeBonusUSD = 1_400_000
		case "bronze":
			out.OneTimeBonusUSD = 700_000
		}
	default:
		// Global baseline NOC bonus + modest champion stipend.
		switch medal {
		case "gold":
			out.OneTimeBonusUSD = 3_000_000
			out.MonthlyStipendUSD = 40_000
		case "silver":
			out.OneTimeBonusUSD = 1_800_000
			out.MonthlyStipendUSD = 20_000
		case "bronze":
			out.OneTimeBonusUSD = 1_000_000
		}
	}
	return out
}

// ComputeAthleticPeakFactorForDiscipline models discipline-specific peak curves, including
// Figure Skating's realistic early technical peak (16..24) vs standard athletic peak (22..29).
func ComputeAthleticPeakFactorForDiscipline(disciplineID string, ageYears int, physique float64, peakWear float64) float64 {
	if disciplineID == SportDisciplineFigureSkating {
		var ageCurve float64
		switch {
		case ageYears < 16:
			ageCurve = 0.85
		case ageYears <= 24:
			ageCurve = 1.04
		case ageYears <= 28:
			ageCurve = 1.04 - float64(ageYears-24)*0.075
		default:
			ageCurve = 0.74 - float64(ageYears-28)*0.09
		}
		physMult := 0.82 + clampApt(physique, 1, 20)*0.018
		wearDrag := 1.0 - clampApt(peakWear, 0, 100)*0.0065
		return clampApt(ageCurve*physMult*wearDrag, 0.18, 1.32)
	}
	return ComputeAthleticPeakFactor(ageYears, physique, peakWear)
}

// ChessTitleForElo maps FIDE-calibrated Chess Elo to canonical titles (CM/FM/IM/GM/Super-GM).
func ChessTitleForElo(elo int) string {
	switch {
	case elo >= 2700:
		return "Super-GM"
	case elo >= 2500:
		return "GM"
	case elo >= 2400:
		return "IM"
	case elo >= 2300:
		return "FM"
	case elo >= 2200:
		return "CM"
	default:
		return ""
	}
}

// GoRankForDan returns the canonical Go rank label ("kyu", "insei", "1-dan".."9-dan").
func GoRankForDan(dan int, hasInsei bool) string {
	if dan >= 1 && dan <= 9 {
		return string(rune('0'+dan)) + "-dan"
	}
	if dan > 9 {
		return "9-dan"
	}
	if hasInsei {
		return "insei"
	}
	return "kyu"
}

// BoardTournamentSpec describes entry fees, skill thresholds, and bounded prizes for Chess/Go events.
type BoardTournamentSpec struct {
	Tier         string
	MinSkill     float64
	EntryFeeUSD  kernel.Amount
	BasePrizeUSD kernel.Amount
	TargetElo    int
	TargetGoDan  int
}

// LookupBoardTournamentSpec returns tier metadata for local/national/international/title_match board events.
func LookupBoardTournamentSpec(tier string) (BoardTournamentSpec, bool) {
	switch tier {
	case BoardTierLocal:
		return BoardTournamentSpec{Tier: BoardTierLocal, MinSkill: 25, EntryFeeUSD: 15_000, BasePrizeUSD: 120_000, TargetElo: 1850, TargetGoDan: 2}, true
	case BoardTierNational:
		return BoardTournamentSpec{Tier: BoardTierNational, MinSkill: 55, EntryFeeUSD: 45_000, BasePrizeUSD: 650_000, TargetElo: 2350, TargetGoDan: 5}, true
	case BoardTierInternational:
		return BoardTournamentSpec{Tier: BoardTierInternational, MinSkill: 75, EntryFeeUSD: 120_000, BasePrizeUSD: 2_800_000, TargetElo: 2580, TargetGoDan: 8}, true
	case BoardTierTitleMatch:
		return BoardTournamentSpec{Tier: BoardTierTitleMatch, MinSkill: 88, EntryFeeUSD: 250_000, BasePrizeUSD: 9_500_000, TargetElo: 2740, TargetGoDan: 9}, true
	default:
		return BoardTournamentSpec{}, false
	}
}

// ComputeEloDelta updates Chess Elo deterministically with standard FIDE K-factor scaling.
func ComputeEloDelta(curElo, oppElo int, score float64) int {
	if curElo < 1000 {
		curElo = 1200
	}
	expected := 1.0 / (1.0 + math.Pow(10.0, float64(oppElo-curElo)/400.0))
	k := 40.0
	if curElo >= 2400 {
		k = 20.0
	} else if curElo >= 2000 {
		k = 30.0
	}
	delta := int(math.Round(k * (score - expected)))
	if score >= 0.9 && delta < 8 {
		delta = 8
	}
	return delta
}

// DefaultLocalClubID derives a deterministic hometown club ID from cityDefID and sport.
func DefaultLocalClubID(cityDefID, sport string) string {
	c := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(cityDefID)), "modern:city:")
	if c == "" {
		c = "metro"
	}
	switch sport {
	case ClubSportBasketball:
		return "bc_" + c
	case ClubSportBaseball:
		return "bbc_" + c
	case ClubSportIceHockey:
		return "hc_" + c
	default:
		return "fc_" + c
	}
}

// SeasonTicketMonthlyUSD returns modest monthly season-ticket dues in USD minor units.
func SeasonTicketMonthlyUSD(sport string) kernel.Amount {
	switch sport {
	case ClubSportBasketball, ClubSportIceHockey:
		return 12_000 // $120/mo
	case ClubSportBaseball:
		return 10_000 // $100/mo
	default:
		return 9_000 // $90/mo
	}
}

package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func provideWellnessPursuitActions(e *Engine, lang string) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	specs := []ActionSpec{
		{
			ID:       "wellness:hobby_upgrade",
			Category: ActionCatWellness,
			Order:    210,
			Kind:     ActionKindCommand,
			Title:    pick("Advance Hobby Commitment Tier", "Повысить уровень хобби"),
			Subtitle: pick("Casual 6 Load -> Youth/Comp 12 Load -> National/Elite 18 Load", "Любительский 6 нагр. -> Соревноват. 12 нагр. -> Элитный 18 нагр."),
			Keywords: "upgrade advance hobby team academy squad уровень хобби секция сборная",
			Command:  hubCmd(CmdUpgradeHobbyTier, nil),
			MinAge:   10,
		},
		{
			ID:       "wellness:hobby_drop",
			Category: ActionCatWellness,
			Order:    220,
			Kind:     ActionKindCommand,
			Title:    pick("Pause / Drop Active Hobby", "Приостановить / бросить хобби"),
			Subtitle: pick("Instant (0m cooldown) · frees bandwidth while preserving earned skill", "Мгновенно (0 мес.) · освобождает ресурс, сохраняя навык и награды"),
			Keywords: "drop pause hobby bandwidth хобби пауза бросить",
			Command:  hubCmd(CmdDropHobby, nil),
			MinAge:   6,
		},
		{
			ID:       "wellness:hobby_publish",
			Category: ActionCatWellness,
			Order:    230,
			Kind:     ActionKindCommand,
			Title:    pick("Publish Creative Work", "Опубликовать творческую работу"),
			Subtitle: pick("Requires Arts skill 35+ (6m cooldown) · 24-36m royalty contracts", "Нужен навык творчества 35+ (перерыв 6 мес.) · роялти на 24-36 мес."),
			Keywords: "publish work book music royalties creative публикация работа роялти книга музыка",
			Command:  hubCmd(CmdPublishWork, nil),
			MinAge:   16,
		},
		{
			ID:       "wellness:hobby_compete",
			Category: ActionCatWellness,
			Order:    240,
			Kind:     ActionKindCommand,
			Title:    pick("Enter Competition / Olympiad", "Выступить на турнире / олимпиаде"),
			Subtitle: pick("Requires skill 30+ (6m cooldown) · cash prize, Edu, Rep & STEM waiver", "Нужен навык 30+ (перерыв 6 мес.) · приз, знания, репутация и льготы"),
			Keywords: "competition tournament olympiad medal prize турнир олимпиада соревнование медаль",
			Command:  hubCmd(CmdEnterCompetition, nil),
			MinAge:   10,
		},
		{
			ID:       "hobby:attend_club",
			Category: ActionCatWellness,
			Order:    245,
			Kind:     ActionKindCommand,
			Title:    pick("Attend Local Hobby Club / Meetup", "Посетить клуб по интересам"),
			Subtitle: pick("3m cooldown · builds skill, lowers stress & deepens local bonds", "Раз в 3 мес. · качает навык, снимает стресс и сближает с друзьями"),
			Keywords: "hobby club meetup community volunteer клуб хобби встреча",
			Command:  hubCmd(CmdAttendHobbyClub, AttendHobbyClubPayload{}),
			MinAge:   12,
		},
	}
	for i, disc := range modern.AllHobbyDisciplines() {
		spec, _ := modern.HobbySpecFor(disc)
		discName := e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.discipline."+disc, nil))
		domName := e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.domain."+spec.Domain, nil))
		subEN := "6 Load/mo · builds skill toward mastery & career/scholarship hooks"
		subRU := "6 нагр./мес. · развивает навык, стипендии и карьерные бонусы"
		switch disc {
		case modern.HobbyBasketball, modern.HobbyFootball, modern.HobbyTennis, modern.HobbySwimming:
			subEN = "6 Load/mo · builds sports skill toward Athletic Scholarship & Pro"
			subRU = "6 нагр./мес. · качает спорт к стипендии и про-карьере"
		case modern.HobbyWriting, modern.HobbyMusic, modern.HobbyDesign:
			subEN = "6 Load/mo · unlocks published works, royalties & Creative careers"
			subRU = "6 нагр./мес. · открывает публикации, роялти и творческую карьеру"
		case modern.HobbyCoding, modern.HobbyRobotics:
			subEN = "6 Load/mo · STEM olympiad scholarships, tech waiver & +15% startup prod"
			subRU = "6 нагр./мес. · STEM-олимпиады, доступ к IT и +15% прод. стартапа"
		case modern.HobbyChess:
			subEN = "6 Load/mo · unlocks Grandmaster career ladder & +5% Quant/Finance odds"
			subRU = "6 нагр./мес. · путь гроссмейстера и +5% к финансам/теху"
		case modern.HobbyEsports:
			subEN = "6 Load/mo · reflexes + intellect toward Pro Esports roster (Age 16+)"
			subRU = "6 нагр./мес. · реакция и интеллект к про-ростеру киберспорта (16+)"
		case modern.HobbyFilmmaking:
			subEN = "6 Load/mo · unlocks published reels, Creative roles & +8% Media hiring"
			subRU = "6 нагр./мес. · публикации, творческий путь и +8% к найму в медиа"
		case modern.HobbyCulinary:
			subEN = "6 Load/mo · culinary craft, works & +10% Hospitality Chef/GM hiring"
			subRU = "6 нагр./мес. · кулинария, публикации и +10% к найму в гостеприимстве"
		case modern.HobbyMartialArts:
			subEN = "6 Load/mo · +0.15/mo Health, sports discipline & personal resilience"
			subRU = "6 нагр./мес. · +0.15/мес. к здоровью, дисциплина и боевые искусства"
		case modern.HobbySailing:
			subEN = "6 Load/mo · offshore seamanship, coastal races & sports prestige"
			subRU = "6 нагр./мес. · парусный спорт, регаты и морской престиж"
		case modern.HobbyPhotography:
			subEN = "6 Load/mo · creative exhibitions, royalties & artistic portfolio"
			subRU = "6 нагр./мес. · фотовыставки, публикации и творческое портфолио"
		case modern.HobbyGardening, modern.HobbyVolunteering, modern.HobbyHikingOutdoors:
			subEN = "6 Load/mo · civic & outdoor balance, social goodwill & stress buffer"
			subRU = "6 нагр./мес. · сад, волонтёрство или походы для баланса и репутации"
		case modern.HobbyCalligraphy, modern.HobbyDIYWoodworking, modern.HobbyCamping,
			modern.HobbyStargazing, modern.HobbyBirdwatching, modern.HobbySauna,
			modern.HobbyBowling, modern.HobbyGolf, modern.HobbyTeaCeremony,
			modern.HobbyMangaComics, modern.HobbyWalking, modern.HobbyGoBaduk:
			subLoc := e.RenderTextRef(lang, kernel.NewTextRef("modern.action.hobby_sub."+disc, nil))
			subEN = subLoc
			subRU = subLoc
		}
		specs = append(specs, ActionSpec{
			ID:       "wellness:hobby_" + disc,
			Category: ActionCatWellness,
			Order:    170 + i,
			Kind:     ActionKindCommand,
			Title:    pick(fmt.Sprintf("Start Hobby: %s (%s)", discName, domName), fmt.Sprintf("Начать хобби: %s (%s)", discName, domName)),
			Subtitle: pick(subEN, subRU),
			Keywords: "hobby хобби " + disc + " " + discName + " " + domName,
			Command:  hubCmd(CmdStartHobby, StartHobbyPayload{Discipline: disc}),
			MinAge:   6,
		})
	}
	cs := e.QueryCreativeStudio(lang)
	if cs.Unlocked {
		if cs.ActiveProject == nil {
			for i, opt := range cs.ProjectOptions {
				budgetTxt := e.FormatDisplayMoney(opt.MinBudgetUSD, kernel.ReserveCurrency)
				specs = append(specs, ActionSpec{
					ID:       "wellness:creative_proj_" + opt.Medium,
					Category: ActionCatWellness,
					Order:    210 + i,
					Kind:     ActionKindCommand,
					Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creative_proj_title", map[string]kernel.ParamValue{
						"Label": kernel.StrParam(opt.Label),
					})),
					Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creative_proj_sub", map[string]kernel.ParamValue{
						"Months": kernel.IntParam(int64(opt.Months)),
						"BW":     kernel.IntParam(int64(opt.BandwidthCost)),
						"Budget": kernel.StrParam(budgetTxt),
					})),
					Keywords: "creative studio film music album book media " + opt.Medium + " " + opt.Label,
					Command:  hubCmd(CmdStartCreativeProject, StartCreativeProjectPayload{Medium: opt.Medium, BudgetUSD: opt.MinBudgetUSD}),
					MinAge:   16,
				})
			}
		}
		nextPol := modern.CreatorPolicyConsistent
		if cs.Channel != nil && cs.Channel.Active && cs.Channel.Policy == modern.CreatorPolicyConsistent {
			nextPol = modern.CreatorPolicyPaused
		}
		polTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.creative.policy."+nextPol, nil))
		specs = append(specs, ActionSpec{
			ID:       "wellness:creator_channel_policy",
			Category: ActionCatWellness,
			Order:    220,
			Kind:     ActionKindCommand,
			Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creator_channel_title", map[string]kernel.ParamValue{
				"Policy": kernel.StrParam(polTxt),
			})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creator_channel_sub", nil)),
			Keywords: "creator channel youtube media stream " + polTxt,
			Command:  hubCmd(CmdSetCreatorChannelPolicy, SetCreatorChannelPolicyPayload{Policy: nextPol}),
			MinAge:   16,
		})
		if cs.BuyoutValueUSD > 0 {
			buyoutTxt := e.FormatDisplayMoney(cs.BuyoutValueUSD, kernel.ReserveCurrency)
			specs = append(specs, ActionSpec{
				ID:       "wellness:creative_sell_catalog",
				Category: ActionCatWellness,
				Order:    225,
				Kind:     ActionKindCommand,
				Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creative_sell_title", map[string]kernel.ParamValue{
					"Amount": kernel.StrParam(buyoutTxt),
				})),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.creative_sell_sub", nil)),
				Keywords: "catalog ip rights buyout royalties " + buyoutTxt,
				Command:  hubCmd(CmdSellCatalogRights, SellCatalogRightsPayload{}),
				MinAge:   16,
			})
		}
	}
	if cs.Idol.CanAudition {
		specs = append(specs, ActionSpec{
			ID:       "wellness:idol_audition",
			Category: ActionCatWellness,
			Order:    226,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.audition_idol", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.idol_audition_sub", nil)),
			Keywords: "kpop pop idol trainee audition debut vocal dance",
			Command:  hubCmd(CmdAuditionIdol, AuditionIdolPayload{AgencyTier: modern.IdolAgencyMidTier}),
			MinAge:   13,
		})
	}
	if cs.Idol.Active {
		mode := modern.IdolModeComebackTour
		if cs.Idol.Stage == modern.IdolStageTrainee {
			mode = modern.IdolModeDebutEval
		}
		specs = append(specs, ActionSpec{
			ID:       "wellness:idol_lifecycle",
			Category: ActionCatWellness,
			Order:    227,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.idol_lifecycle_action", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.idol_lifecycle_sub", nil)),
			Keywords: "idol debut comeback tour contract solo kpop",
			Command:  hubCmd(CmdIdolLifecycleAction, IdolLifecycleActionPayload{Mode: mode}),
			MinAge:   13,
		})
	}
	if cs.Symphony.CanAudition {
		specs = append(specs, ActionSpec{
			ID:       "wellness:symphony_audition",
			Category: ActionCatWellness,
			Order:    228,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.audition_symphony", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.symphony_audition_sub", nil)),
			Keywords: "symphony orchestra conservatory blind audition conductor",
			Command:  hubCmd(CmdAuditionSymphony, AuditionSymphonyPayload{Instrument: "violin"}),
			MinAge:   16,
		})
	}
	inv := e.QueryInventorLab(lang)
	if inv.Unlocked {
		for i, opt := range inv.Options {
			budgetTxt := e.FormatDisplayMoney(opt.MinBudgetUSD, kernel.ReserveCurrency)
			specs = append(specs, ActionSpec{
				ID:       "wellness:inventor_proto_" + opt.Domain,
				Category: ActionCatWellness,
				Order:    230 + i,
				Kind:     ActionKindCommand,
				Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.inventor_proto_title", map[string]kernel.ParamValue{
					"Domain": kernel.StrParam(opt.Label),
				})),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.inventor_proto_sub", map[string]kernel.ParamValue{
					"Months": kernel.IntParam(int64(opt.Months)),
					"Budget": kernel.StrParam(budgetTxt),
				})),
				Keywords: "inventor lab prototype rd patent product " + opt.Domain + " " + opt.Label,
				Command:  hubCmd(CmdStartPrototype, StartPrototypePayload{Domain: opt.Domain, BudgetUSD: opt.MinBudgetUSD}),
				MinAge:   18,
			})
		}
		for _, pr := range inv.Prototypes {
			if pr.CanCommercialize {
				specs = append(specs, ActionSpec{
					ID:       "wellness:inventor_comm_" + pr.ID,
					Category: ActionCatWellness,
					Order:    238,
					Kind:     ActionKindCommand,
					Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.inventor_comm_title", map[string]kernel.ParamValue{
						"Domain": kernel.StrParam(pr.DomainLabel),
					})),
					Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.inventor_comm_sub", nil)),
					Keywords: "commercialize prototype license product royalties " + pr.Domain,
					Command:  hubCmd(CmdCommercializePrototype, CommercializePrototypePayload{PrototypeID: pr.ID, Mode: modern.ProtoCommercialLicense}),
					MinAge:   18,
				})
				break
			}
		}
	}
	sp := e.QuerySportsCareer(lang)
	if sp.Unlocked && !sp.Retired {
		disc := sp.DisciplineID
		if disc == "" {
			disc = modern.SportDisciplineCombatMMA
		}
		discLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.sports.discipline."+disc, nil))
		specs = append(specs, ActionSpec{
			ID:       "wellness:sports_schedule_bout",
			Category: ActionCatWellness,
			Order:    242,
			Kind:     ActionKindCommand,
			Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_bout_title", map[string]kernel.ParamValue{
				"Discipline": kernel.StrParam(discLbl),
			})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_bout_sub", nil)),
			Keywords: "pro sports combat mma boxing bout season purse ranking " + disc,
			Command:  hubCmd(CmdScheduleBoutOrSeason, ScheduleBoutOrSeasonPayload{DisciplineID: disc, TitleBout: sp.CanTitleBout}),
			MinAge:   18,
		})
		if sp.CanSignEndorsement {
			specs = append(specs, ActionSpec{
				ID:       "wellness:sports_endorsement",
				Category: ActionCatWellness,
				Order:    245,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_endorse_title", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_endorse_sub", nil)),
				Keywords: "sports endorsement sponsor contract athlete",
				Command:  hubCmd(CmdSignSportsEndorsement, SignSportsEndorsementPayload{}),
				MinAge:   18,
			})
		}
		if sp.Active {
			specs = append(specs, ActionSpec{
				ID:       "wellness:sports_retire",
				Category: ActionCatWellness,
				Order:    248,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_retire_title", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.sports_retire_sub", nil)),
				Keywords: "retire sport coach commentator athlete transition",
				Command:  hubCmd(CmdRetireFromSport, RetireFromSportPayload{TransitionRole: modern.SportPostRoleCoach}),
				MinAge:   18,
			})
		}
	}
	if sp.CanCompeteOlympics {
		specs = append(specs, ActionSpec{
			ID:       "wellness:sports_olympics",
			Category: ActionCatWellness,
			Order:    249,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.compete_olympics", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.olympics_sub", nil)),
			Keywords: "olympics paralympics gold silver bronze medal pension",
			Command:  hubCmd(CmdCompeteOlympics, CompeteOlympicsPayload{}),
			MinAge:   15,
		})
	}
	specs = append(specs,
		ActionSpec{
			ID:       "wellness:sports_pro_draft",
			Category: ActionCatWellness,
			Order:    250,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.enter_pro_draft", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.pro_draft_sub", nil)),
			Keywords: "pro league draft mlb npb kbo nfl nba nhl khl soccer football",
			Command:  hubCmd(CmdEnterProDraft, EnterProDraftPayload{LeagueID: modern.ProLeagueSoccerPyramid}),
			MinAge:   17,
		},
		ActionSpec{
			ID:       "wellness:board_tournament",
			Category: ActionCatWellness,
			Order:    251,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.compete_board_tournament", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.board_tournament_sub", nil)),
			Keywords: "chess elo grandmaster go baduk weiqi dan tournament",
			Command:  hubCmd(CmdCompeteBoardTournament, CompeteBoardTournamentPayload{Game: modern.BoardGameChess, Tier: modern.BoardTierLocal}),
			MinAge:   10,
		},
		ActionSpec{
			ID:       "wellness:favorite_club",
			Category: ActionCatWellness,
			Order:    251,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.adopt_favorite_club", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.favorite_club_sub", nil)),
			Keywords: "fandom favorite club stadium season ticket derby",
			Command:  hubCmd(CmdAdoptFavoriteClub, AdoptFavoriteClubPayload{Sport: modern.ClubSportFootball}),
			MinAge:   6,
		},
	)
	if sp.FavoriteClub != nil && sp.FavoriteClub.ClubID != "" {
		specs = append(specs, ActionSpec{
			ID:       "wellness:attend_club_match",
			Category: ActionCatWellness,
			Order:    251,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.attend_club_match", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.attend_match_sub", nil)),
			Keywords: "match stadium derby championship club friends",
			Command:  hubCmd(CmdAttendClubMatch, AttendClubMatchPayload{WithFriends: true, MatchKind: "derby"}),
			MinAge:   6,
		})
	}
	gv := e.QueryGarage(lang)
	if len(gv.Vehicles) > 0 {
		v0 := gv.Vehicles[0]
		if v0.CanMaintain {
			specs = append(specs, ActionSpec{
				ID:       "wellness:garage_maintain",
				Category: ActionCatWellness,
				Order:    252,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.maintain_vehicle", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.garage_maintain_sub", map[string]kernel.ParamValue{"Vehicle": kernel.StrParam(v0.Name)})),
				Keywords: "garage car motorbike maintain service repair vehicle",
				Command:  hubCmd(CmdMaintainVehicle, MaintainVehiclePayload{VehicleID: v0.ID}),
			})
		}
		if v0.CanTune {
			specs = append(specs, ActionSpec{
				ID:       "wellness:garage_tune",
				Category: ActionCatWellness,
				Order:    254,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.tune_vehicle", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.garage_tune_sub", map[string]kernel.ParamValue{"Vehicle": kernel.StrParam(v0.Name)})),
				Keywords: "garage car motorbike tune upgrade motorsport",
				Command:  hubCmd(CmdTuneVehicle, TuneVehiclePayload{VehicleID: v0.ID}),
			})
		}
		if v0.CanCircuitRace {
			specs = append(specs, ActionSpec{
				ID:       "wellness:garage_circuit_race",
				Category: ActionCatWellness,
				Order:    256,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_circuit_race", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.garage_circuit_sub", map[string]kernel.ParamValue{"Vehicle": kernel.StrParam(v0.Name)})),
				Keywords: "circuit race motorsport track car motorbike",
				Command:  hubCmd(CmdEnterCircuitRace, EnterCircuitRacePayload{VehicleID: v0.ID, Tier: modern.RaceTierAmateur}),
				MinAge:   gv.MinCarLicenseAge,
			})
		}
		if !gv.ClassroomSuppressed && v0.CanStreetRace {
			specs = append(specs, ActionSpec{
				ID:       "wellness:garage_street_race",
				Category: ActionCatWellness,
				Order:    258,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_street_race", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.garage_street_sub", map[string]kernel.ParamValue{"Vehicle": kernel.StrParam(v0.Name)})),
				Keywords: "street race underground motorsport heat wager",
				Command:  hubCmd(CmdEnterStreetRace, EnterStreetRacePayload{VehicleID: v0.ID, WagerUSD: 100_000}),
				MinAge:   18,
			})
		}
	}
	gm := e.QueryGambling(lang)
	if !gm.ClassroomSuppressed && gm.JurisdictionLegal {
		if gm.Eligible {
			specs = append(specs, ActionSpec{
				ID:       "wellness:gamble_table",
				Category: ActionCatWellness,
				Order:    260,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.gamble_session", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.gamble_session_sub", nil)),
				Keywords: "gamble casino table slots negative ev wager",
				Command:  hubCmd(CmdGambleSession, GambleSessionPayload{StakeUSD: 10_000, GameProfile: modern.GambleProfileTableLowEdge}),
				MinAge:   gm.MinGamblingAge,
			})
		}
		if gm.CompulsionRisk > 0 || gm.TotalWageredUSD > 0 {
			specs = append(specs, ActionSpec{
				ID:       "wellness:gamble_self_exclude",
				Category: ActionCatWellness,
				Order:    262,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.toggle_gambling_self_exclusion", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.gamble_exclude_sub", nil)),
				Keywords: "gambling self exclusion therapy recovery cooling off",
				Command:  hubCmd(CmdToggleGamblingSelfExclusion, ToggleGamblingSelfExclusionPayload{Months: 12, StartTherapy: true}),
			})
		}
	}
	return specs
}

package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func provideWorldCivicActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	world := e.QueryWorld(lang)

	var targetCity *CityRow
	for i := range world.Cities {
		if ctx.SelectedCityID != 0 && world.Cities[i].CityID == ctx.SelectedCityID {
			targetCity = &world.Cities[i]
			break
		}
	}
	if targetCity == nil {
		for i := range world.Cities {
			if !world.Cities[i].IsCurrent && world.Cities[i].EligibleNow {
				targetCity = &world.Cities[i]
				break
			}
		}
	}
	if targetCity == nil {
		for i := range world.Cities {
			if !world.Cities[i].IsCurrent {
				targetCity = &world.Cities[i]
				break
			}
		}
	}

	var specs []ActionSpec

	// 1. Relocate to Selected / Next Active City
	if targetCity != nil {
		sub := targetCity.CountryISO3
		if targetCity.DistanceText != "" {
			sub += " · " + targetCity.DistanceText
		}
		specs = append(specs, ActionSpec{
			ID:       "world:relocate",
			Category: ActionCatWorldCivic,
			Order:    10,
			Kind:     ActionKindCommand,
			Title:    pick("Move to "+targetCity.Name, "Переехать в "+targetCity.Name),
			Subtitle: sub,
			Keywords: "relocate move city country migration переезд город страна",
			Shortcut: "[R]",
			Command:  hubCmd(CmdRelocate, RelocatePayload{TargetCityID: targetCity.CityID}),
		})
	}

	// 2. Search 1,116 Global Cities [G]
	specs = append(specs, ActionSpec{
		ID:       "world:global_search",
		Category: ActionCatWorldCivic,
		Order:    20,
		Kind:     ActionKindIntent,
		Title:    pick("Search 1,116 World Cities & Move", "Поиск среди 1 116 городов мира"),
		Subtitle: pick("Promote any nation on Earth to live simulation", "Переезд в любой город и страну мира"),
		Keywords: "global search world cities map earth relocate мир города поиск карта",
		Shortcut: "[G]",
		IntentID: "open_global_search",
	})

	// 2b. Visas, Languages & Citizenship [V]
	specs = append(specs, ActionSpec{
		ID:       "world:mobility_modal",
		Category: ActionCatWorldCivic,
		Order:    22,
		Kind:     ActionKindIntent,
		Title:    pick("Visas, Languages & Citizenship", "Визы, языки и гражданство"),
		Subtitle: pick("Apply for visas, study languages, track PR & naturalization", "Оформление виз, языковые курсы, стаж ПМЖ и гражданство"),
		Keywords: "visa passport citizenship language immigration asylum golden work виза паспорт язык гражданство",
		Shortcut: "[V]",
		IntentID: "open_mobility_modal",
	})
	specs = append(specs, ActionSpec{
		ID:       "world:visa_matrix",
		Category: ActionCatWorldCivic,
		Order:    23,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.visa_matrix.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.visa_matrix.desc", nil)),
		Keywords: "visa matrix 186 countries mobility nomad golden tax матрица визы страны переезд",
		Shortcut: "[X]",
		IntentID: "open_visa_matrix",
	})
	specs = append(specs, ActionSpec{
		ID:       "world:donate_blood",
		Category: ActionCatWorldCivic,
		Order:    235,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.donate_blood", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.donate_blood_sub", nil)),
		Keywords: "blood donation civic volunteer health",
		Command:  hubCmd(CmdDonateBlood, DonateBloodPayload{}),
	})
	specs = append(specs, ActionSpec{
		ID:       "world:apply_regularization",
		Category: ActionCatWorldCivic,
		Order:    236,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.apply_regularization", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.apply_regularization_sub", nil)),
		Keywords: "regularization amnesty immigration visa status",
		Command:  hubCmd(CmdApplyRegularization, ApplyRegularizationPayload{}),
	})
	specs = append(specs, ActionSpec{
		ID:       "world:appeal_wrongful_conviction",
		Category: ActionCatWorldCivic,
		Order:    237,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.appeal_wrongful_conviction", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.appeal_wrongful_conviction_sub", nil)),
		Keywords: "wrongful conviction exoneration appeal innocence justice",
		Command:  hubCmd(CmdAppealWrongfulConviction, AppealWrongfulConvictionPayload{}),
	})
	specs = append(specs, ActionSpec{
		ID:       "world:appeal_deportation",
		Category: ActionCatWorldCivic,
		Order:    238,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.appeal_deportation", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.appeal_deportation_sub", nil)),
		Keywords: "deportation hardship appeal removal immigration",
		Command:  hubCmd(CmdAppealDeportation, AppealDeportationPayload{}),
	})
	hagueTarget := ""
	if targetCity != nil {
		hagueTarget = targetCity.CountryISO3
	}
	specs = append(specs,
		ActionSpec{
			ID:       "world:apply_hukou_points",
			Category: ActionCatWorldCivic,
			Order:    240,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.apply_hukou_points", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.apply_hukou_points_sub", nil)),
			Keywords: "hukou urban registration points china rural прописка хукоу баллы",
			MinAge:   18,
			Command:  hubCmd(CmdApplyHukouPoints, ApplyHukouPointsPayload{}),
		},
		ActionSpec{
			ID:       "world:request_spouse_ead",
			Category: ActionCatWorldCivic,
			Order:    241,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.request_spouse_ead", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.request_spouse_ead_sub", nil)),
			Keywords: "spouse ead work authorization dependent visa супруг разрешение работа виза",
			MinAge:   18,
			Command:  hubCmd(CmdRequestSpouseEAD, RequestSpouseEADPayload{}),
		},
		ActionSpec{
			ID:       "world:request_hague_consent",
			Category: ActionCatWorldCivic,
			Order:    242,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.request_hague_consent", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.request_hague_consent_sub", nil)),
			Keywords: "hague convention child relocation coparent consent гаагская конвенция переезд ребёнок согласие",
			MinAge:   18,
			Command:  hubCmd(CmdRequestHagueConsent, RequestHagueConsentPayload{TargetISO3: hagueTarget}),
		},
	)
	if e.ContentFilter() != "classroom" && !e.LeaveOutFrightening() {
		specs = append(specs, ActionSpec{
			ID:       "world:attempt_defection",
			Category: ActionCatWorldCivic,
			Order:    239,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.attempt_defection", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.attempt_defection_sub", nil)),
			Keywords: "prk defection resettlement hanawon kor",
			Command:  hubCmd(CmdAttemptDefection, AttemptDefectionPayload{}),
		})
	}
	specs = append(specs, ActionSpec{
		ID:       "world:city_compare",
		Category: ActionCatWorldCivic,
		Order:    24,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.city_compare.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.city_compare.desc", nil)),
		Keywords: "city compare side by side rent tax living cost сравнить города аренда налог",
		Shortcut: "[C]",
		IntentID: "open_city_compare",
	})

	// 2c. Direct Language Course / Naturalization shortcuts
	targetISO := ""
	if targetCity != nil {
		targetISO = targetCity.CountryISO3
	}
	mob := e.QueryMobilityOverview(lang, targetISO)
	nextLangID := ""
	nextLangName := ""
	for _, lr := range mob.Languages {
		if lr.IsHostPrimary && lr.Fluency < 85.0 {
			nextLangID = lr.LangID
			nextLangName = lr.Name
			break
		}
	}
	if nextLangID == "" && len(mob.Languages) > 0 {
		for _, lr := range mob.Languages {
			if lr.Fluency < 85.0 {
				nextLangID = lr.LangID
				nextLangName = lr.Name
				break
			}
		}
	}
	if mob.ActiveCourseLangID != "" {
		specs = append(specs, ActionSpec{
			ID:       "world:language_course",
			Category: ActionCatWorldCivic,
			Order:    24,
			Kind:     ActionKindCommand,
			Title:    pick("Pause Fluency Course: "+mob.ActiveCourseLangName, "Остановить курс: "+mob.ActiveCourseLangName),
			Subtitle: pick("Stop active 6 Load/mo course", "Остановить активное обучение (6 нагр./мес.)"),
			Keywords: "fluency course study pause foreign курс обучение беглость язык",
			Command:  hubCmd(CmdTakeLanguageCourse, TakeLanguageCoursePayload{LanguageID: ""}),
		})
	} else if nextLangID != "" {
		specs = append(specs, ActionSpec{
			ID:       "world:language_course",
			Category: ActionCatWorldCivic,
			Order:    24,
			Kind:     ActionKindCommand,
			Title:    pick("Study "+nextLangName+" (Course)", "Изучать "+nextLangName+" (Курс)"),
			Subtitle: pick("6 Load/mo · reaches C1 (85%)", "6 нагр./мес. · до уровня C1 (85%)"),
			Keywords: "fluency course study english spanish german mandarin foreign speak курс обучение беглость язык",
			Command:  hubCmd(CmdTakeLanguageCourse, TakeLanguageCoursePayload{LanguageID: nextLangID}),
		})
	}
	if targetISO != "" && !mob.IsSameOrBloc {
		specs = append(specs, ActionSpec{
			ID:       "world:naturalization",
			Category: ActionCatWorldCivic,
			Order:    26,
			Kind:     ActionKindCommand,
			Title:    pick("Apply for Citizenship ("+targetISO+")", "Подать на гражданство ("+targetISO+")"),
			Subtitle: pick("Requires statutory stay & B1 language", "Требуется ценз оседлости и язык B1"),
			Keywords: "citizenship naturalization passport second паспорт гражданство натурализация",
			Command:  hubCmd(CmdApplyNaturalization, ApplyNaturalizationPayload{TargetISO3: targetISO}),
		})
	}

	// 3. Lobby: Tax Relief
	specs = append(specs, ActionSpec{
		ID:       "world:lobby_tax_relief",
		Category: ActionCatWorldCivic,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Lobby Policy: Tax Relief", "Лоббировать: Снижение налогов"),
		Subtitle: pick("Campaign for lower local tax rates", "Кампания за снижение налоговых ставок"),
		Keywords: "lobby politics tax relief reform лобби политика налоги",
		Command:  hubCmd(CmdLobbyPolicy, LobbyPolicyPayload{Target: LobbyTargetTaxRelief}),
	})

	// 4. Lobby: Ease Capital Controls
	specs = append(specs, ActionSpec{
		ID:       "world:lobby_ease_controls",
		Category: ActionCatWorldCivic,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Lobby Policy: Ease Capital Controls", "Лоббировать: Смягчение валютных ограничений"),
		Subtitle: pick("Lower cross-border outflow levy", "Снижение сбора на вывод капитала"),
		Keywords: "lobby capital controls currency politics лобби валютный контроль",
		Command:  hubCmd(CmdLobbyPolicy, LobbyPolicyPayload{Target: LobbyTargetEaseControls}),
	})

	// 5. Lobby: Pro-Market Reform
	specs = append(specs, ActionSpec{
		ID:       "world:lobby_pro_market",
		Category: ActionCatWorldCivic,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("Lobby Policy: Pro-Market Coalition Tilt", "Лоббировать: Рыночный курс выборов"),
		Subtitle: pick("Influence upcoming national election", "Влияние на исход ближайших выборов"),
		Keywords: "lobby election pro market coalition politics лобби выборы коалиция",
		Command:  hubCmd(CmdLobbyPolicy, LobbyPolicyPayload{Target: LobbyTargetProMarketTilt}),
	})

	// 6. Legal Defense Tier 1
	specs = append(specs, ActionSpec{
		ID:       "world:legal_defense_t1",
		Category: ActionCatWorldCivic,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Retain Legal Counsel (Tier 1 Boutique)", "Нанять адвоката (Уровень 1)"),
		Subtitle: pick("-10% compliance risk · court defense", "-10% риска проверки · защита в суде"),
		Keywords: "legal lawyer defense counsel compliance адвокат защита суд",
		Command:  hubCmd(CmdLegalDefense, LegalDefensePayload{Tier: 1}),
	})

	// 7. Legal Defense Tier 2
	specs = append(specs, ActionSpec{
		ID:       "world:legal_defense_t2",
		Category: ActionCatWorldCivic,
		Order:    70,
		Kind:     ActionKindCommand,
		Title:    pick("Retain Elite Legal Counsel (Tier 2)", "Нанять элитных адвокатов (Уровень 2)"),
		Subtitle: pick("-20% compliance risk · maximum defense", "-20% риска проверки · макс. защита"),
		Keywords: "legal elite defense counsel court адвокат элитная защита суд",
		Command:  hubCmd(CmdLegalDefense, LegalDefensePayload{Tier: 2}),
	})

	// 8. Crime, Prison & Legal Desk Hub
	specs = append(specs, ActionSpec{
		ID:       "world:open_crime_modal",
		Category: ActionCatWorldCivic,
		Order:    75,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.crime_hub", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.crime_hub.desc", nil)),
		Keywords: "crime underworld launder prison parole expunge syndicate mafia racket bribe rico witsec криминал тень тюрьма удо судимость синдикат мафия рэкет взятка опс защита свидетелей",
		Shortcut: "[K]",
		IntentID: "open_crime_modal",
	})
	civCount := e.QueryCharacter(lang).ActiveCivilCasesCount
	specs = append(specs, ActionSpec{
		ID:       "world:open_civil_court",
		Category: ActionCatWorldCivic,
		Order:    77,
		Kind:     ActionKindIntent,
		Title:    pick("Civil Litigation & Plaintiff Docket", "Гражданские иски и судебный реестр"),
		Subtitle: pick(fmt.Sprintf("Active civil suits: %d/%d · Wrongful termination, lease, IP, NDA", civCount, modern.MaxActiveCivilCases), fmt.Sprintf("Активных гражданских исков: %d/%d · Трудовые, аренда, патенты, репутация", civCount, modern.MaxActiveCivilCases)),
		Keywords: "civil court lawsuit plaintiff defendant settle wrongful termination lease ip nda суд гражданский иск",
		Shortcut: "[K]",
		IntentID: "open_civil_modal",
		MinAge:   18,
	})

	// 9. Civic Office & Electoral Politics Modal
	specs = append(specs, ActionSpec{
		ID:       "world:open_civic_modal",
		Category: ActionCatWorldCivic,
		Order:    78,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.civic_hub", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.civic_hub.desc", nil)),
		Keywords: "politics civic election vote mayor senator president minister parliament campaign policy taskforce выборы политика мэр сенатор президент министр кампания закон",
		Shortcut: "[O]",
		IntentID: "open_civic_modal",
	})

	// 9b. v2.20.0 J3/J1/J4 Quick Civic Actions (Citizen Vote, Found Party, Post-Presidency Memoir/Envoy).
	specs = append(specs, ActionSpec{
		ID:       "world:cast_election_vote",
		Category: ActionCatWorldCivic,
		Order:    78,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.cast_election_vote", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.cast_election_vote_sub", nil)),
		Keywords: "vote ballot election citizen democracy party",
		Command:  hubCmd(CmdCastElectionVote, CastElectionVotePayload{}),
		MinAge:   18,
	})
	specs = append(specs, ActionSpec{
		ID:       "world:found_political_party",
		Category: ActionCatWorldCivic,
		Order:    78,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.found_political_party", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.found_political_party_sub", nil)),
		Keywords: "party politics found leader manifesto parliament",
		Command:  hubCmd(CmdFoundPoliticalParty, FoundPoliticalPartyPayload{Name: "Civic Renewal Movement", EconAxis: 0.15, InstAxis: 0.65}),
		MinAge:   21,
	})
	if cv := e.QueryCivicOffice(lang); cv.PostOffice != nil && cv.PostOffice.Eligible {
		if cv.PostOffice.CanPublishMemoir {
			specs = append(specs, ActionSpec{
				ID:       "world:publish_political_memoir",
				Category: ActionCatWorldCivic,
				Order:    78,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.publish_political_memoir", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.publish_political_memoir_sub", nil)),
				Keywords: "memoir book post presidency leader royalty",
				Command:  hubCmd(CmdPublishPoliticalMemoir, PublishPoliticalMemoirPayload{Title: "Memoirs of Public Service"}),
			})
		}
		if cv.PostOffice.CanAcceptEnvoy {
			specs = append(specs, ActionSpec{
				ID:       "world:accept_envoy_mission",
				Category: ActionCatWorldCivic,
				Order:    78,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.accept_envoy_mission", nil)),
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.accept_envoy_mission_sub", nil)),
				Keywords: "diplomat envoy mediation summit post presidency",
				Command:  hubCmd(CmdAcceptEnvoyMission, AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionScarMediation}),
			})
		}
	}

	// 10. Secrets, Fog-of-War & Espionage Hub (v1.5.0)
	specs = append(specs, ActionSpec{
		ID:       "world:open_secrets_modal",
		Category: ActionCatWorldCivic,
		Order:    79,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.secrets_hub", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.secrets_hub.desc", nil)),
		Keywords: "secrets espionage kompromat blackmail nda private investigator insider leak counter intel тайны разведка компромат шантаж детектив утечка инсайд",
		Shortcut: "[Z]",
		IntentID: "open_secrets_modal",
		MinAge:   18,
	})

	return specs
}

func provideSystemActions(e *Engine, lang string, _ ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}

	var switchTarget kernel.EntityID
	soc := e.QuerySocial(lang)
	for _, p := range soc.Peers {
		if p.Alive && p.AgeYears >= 18 {
			switchTarget = p.PersonID
			break
		}
	}
	if switchTarget == 0 {
		for _, c := range soc.Contacts {
			if c.Alive && c.AgeYears >= 18 {
				switchTarget = c.PersonID
				break
			}
		}
	}

	apEnabled := false
	if ws := e.State; ws != nil && ws.ActiveActorID != 0 {
		if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				apEnabled = pc.Autopilot.Enabled
			}
		}
	}
	nextAP := !apEnabled

	return []ActionSpec{
		{
			ID:       "sys:toggle_play",
			Category: ActionCatSystem,
			Order:    10,
			Kind:     ActionKindIntent,
			Title:    pick("Play / Pause Time", "Пуск / Пауза времени"),
			Subtitle: pick("Resume or pause auto-tick progression", "Запустить или остановить ход времени"),
			Keywords: "play pause time clock пуск пауза время",
			Shortcut: "[Space]",
			IntentID: "toggle_play",
		},
		{
			ID:       "sys:step_month",
			Category: ActionCatSystem,
			Order:    20,
			Kind:     ActionKindIntent,
			Title:    pick("Advance +1 Month", "Шаг вперёд (+1 месяц)"),
			Subtitle: pick("Execute exactly one monthly tick", "Продвинуть симуляцию на 1 месяц"),
			Keywords: "step tick month next advance шаг месяц ход",
			Shortcut: "[.]",
			IntentID: "step_month",
		},
		{
			ID:       "sys:toggle_autopilot",
			Category: ActionCatSystem,
			Order:    25,
			Kind:     ActionKindCommand,
			Title:    pick("Toggle Autopilot Mode", "Переключить автопилот"),
			Subtitle: pick("Let character traits & situation drive decisions", "Персонаж сам принимает решения по характеру и ситуации"),
			Keywords: "autopilot auto bot idle policy preset personality автопилот авто ии режим",
			Shortcut: "[Ctrl+A]",
			Command:  hubCmd(CmdToggleAutopilot, ToggleAutopilotPayload{Enabled: &nextAP}),
		},
		{
			ID:       "sys:autopilot_config",
			Category: ActionCatSystem,
			Order:    26,
			Kind:     ActionKindIntent,
			Title:    pick("Autopilot Temperament & Guardrails", "Характер и паузы автопилота"),
			Subtitle: pick("Preset (Personality / Cautious / Ambitious / Balanced) & Pause triggers", "Пресет поведения и остановки на важных вехах"),
			Keywords: "autopilot preset cautious ambitious balanced guardrails milestones вехи пресет паузы",
			IntentID: "open_autopilot_modal",
		},
		{
			ID:       "sys:open_settings",
			Category: ActionCatSystem,
			Order:    30,
			Kind:     ActionKindIntent,
			Title:    pick("Settings (Currency, Units, Config)", "Настройки (валюта, единицы, конфиг)"),
			Subtitle: pick("Display currency, Metric/Imperial, persistent save", "Валюта, метрика/имперские, сохранение настроек"),
			Keywords: "settings config currency units metric imperial language настройки валюта единицы конфиг",
			Shortcut: "[F2]",
			IntentID: "open_settings",
		},
		{
			ID:       "sys:journal_graph",
			Category: ActionCatSystem,
			Order:    40,
			Kind:     ActionKindIntent,
			Title:    pick("Life Progress Graph", "График прогресса жизни"),
			Subtitle: pick("Historical cash, health, stress & education charts", "Динамика капитала, здоровья, стресса и образования"),
			Keywords: "graph chart history journal progress график история прогресс",
			Shortcut: "[J]",
			IntentID: "open_journal_graph",
		},
		{
			ID:       "sys:life_review",
			Category: ActionCatSystem,
			Order:    50,
			Kind:     ActionKindIntent,
			Title:    pick("Open Life Dossier", "Открыть досье жизни"),
			Subtitle: pick("Styled biography, net worth, resume & chronicle", "Итоги жизни, капитал, резюме и хроника"),
			Keywords: "dossier life review biography export report досье итоги отчёт",
			Shortcut: "[E]",
			IntentID: "open_life_review",
		},
		{
			ID:       "sys:memoir_reader",
			Category: ActionCatSystem,
			Order:    55,
			Kind:     ActionKindIntent,
			Title:    pick("Open Life Book & Memoirs", "Открыть книгу жизни (мемуары)"),
			Subtitle: pick("Read generated book chapters & save Markdown biography", "Читать литературные главы и сохранить биографию в файл"),
			Keywords: "book memoir chronicle biography книга мемуары хроника биография",
			Shortcut: "[B]",
			IntentID: "open_memoir_reader",
		},
		{
			ID:       "sys:inspector",
			Category: ActionCatSystem,
			Order:    60,
			Kind:     ActionKindIntent,
			Title:    pick("Toggle Details Inspector", "Панель подробностей (инспектор)"),
			Subtitle: pick("Inspect selected person, asset, city or stat", "Детали выбранного персонажа, актива или города"),
			Keywords: "inspect drawer details stats инспектор детали статистика",
			Shortcut: "[i]",
			IntentID: "toggle_inspector",
		},
		{
			ID:       "sys:toggle_lang",
			Category: ActionCatSystem,
			Order:    70,
			Kind:     ActionKindIntent,
			Title:    pick("Switch Language (EN / RU)", "Переключить язык (RU / EN)"),
			Subtitle: e.lookupLocaleFirst(lang, "modern.action.session_toggle_sub"),
			Keywords: "language english russian locale язык русский английский",
			Shortcut: "[L]",
			IntentID: "toggle_lang",
		},
		{
			ID:       "sys:icon_mode",
			Category: ActionCatSystem,
			Order:    80,
			Kind:     ActionKindIntent,
			Title:    pick("Cycle Visual Style (Unicode / ASCII / Nerd)", "Сменить стиль иконок (стандарт / ASCII / значки)"),
			Subtitle: e.lookupLocaleFirst(lang, "modern.action.session_toggle_sub"),
			Keywords: "icons visual style ascii unicode nerd borders стиль иконки графика",
			Shortcut: "[V]",
			IntentID: "cycle_icon_mode",
		},
		{
			ID:       "sys:help",
			Category: ActionCatSystem,
			Order:    90,
			Kind:     ActionKindIntent,
			Title:    pick("Controls & Guide", "Управление и справка"),
			Subtitle: pick("Full keyboard & mouse reference", "Полный список клавиш и подсказок"),
			Keywords: "help controls keys guide manual справка управление клавиши",
			Shortcut: "[?]",
			IntentID: "open_help",
		},
		{
			ID:       "sys:hall_of_fame",
			Category: ActionCatSystem,
			Order:    95,
			Kind:     ActionKindIntent,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.hall_of_fame.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.hall_of_fame.desc", nil)),
			Keywords: "hall of fame legacy history medals ironman зал славы наследие история медали",
			Shortcut: "[H]",
			IntentID: "open_hall_of_fame",
		},
		{
			ID:       "sys:switch_actor",
			Category: ActionCatSystem,
			Order:    100,
			Kind:     ActionKindCommand,
			Title:    pick("Switch Active Character (Sandbox)", "Переключить персонажа (Песочница)"),
			Subtitle: pick("Take control of an adult peer or contact", "Перейти к управлению сверстником или контактом"),
			Keywords: "switch character actor sandbox peer переключить персонаж песочница",
			Command:  hubCmd(CmdSwitchActor, SwitchActorPayload{TargetPersonID: switchTarget}),
		},
		{
			ID:          "sys:fork_timeline",
			Category:    ActionCatSystem,
			Order:       110,
			Kind:        ActionKindIntent,
			Title:       pick("Fork Alternate Timeline (Sandbox)", "Создать ветку времени (Песочница)"),
			Subtitle:    pick("Branch history to test alternate life choices", "Разветвить историю для проверки другого пути"),
			Keywords:    "fork branch timeline multiverse sandbox ветка время развилка песочница",
			Shortcut:    "[K]",
			IntentID:    "fork_timeline",
			SandboxOnly: true,
		},
		{
			ID:          "sys:compare_timelines",
			Category:    ActionCatSystem,
			Order:       120,
			Kind:        ActionKindIntent,
			Title:       pick("Compare Timelines (Sandbox)", "Сравнить ветки времени (Песочница)"),
			Subtitle:    pick("Side-by-side wealth, career & macro diff", "Сравнение капитала, карьеры и экономики веток"),
			Keywords:    "compare diff timelines branch sandbox сравнить ветки отличия",
			Shortcut:    "[D]",
			IntentID:    "compare_timelines",
			SandboxOnly: true,
		},
	}
}

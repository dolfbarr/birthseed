package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func provideWellnessActions(e *Engine, lang string, _ ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	hud := e.QueryHUD(lang, "")
	ch := e.QueryCharacter(lang)

	hasHabitTrack := func(kind string) bool {
		for _, h := range ch.Health.Habits {
			if h.Kind == kind && h.Stage != "" && h.Stage != modern.HabitStageNone {
				return true
			}
		}
		return false
	}

	specs := []ActionSpec{
		{
			ID:       "wellness:cycle_focus",
			Category: ActionCatWellness,
			Order:    10,
			Kind:     ActionKindIntent,
			Title:    pick("Cycle Life Focus", "Сменить жизненный фокус"),
			Subtitle: pick("Current: "+hud.FocusText, "Текущий: "+hud.FocusText),
			Keywords: "focus grind upskill network recover lifestyle фокус отдых карьера",
			Shortcut: "[F]",
			IntentID: "cycle_focus",
		},
		{
			ID:       "wellness:set_lifestyle",
			Category: ActionCatWellness,
			Order:    20,
			Kind:     ActionKindIntent,
			Title:    pick("Choose Lifestyle Tier...", "Выбрать уровень жизни..."),
			Subtitle: pick("Current: "+ch.LifestyleText+" · Compare all 5 tiers [S]", "Текущий: "+ch.LifestyleText+" · Все 5 уровней [S]"),
			Keywords: "lifestyle frugal modest comfortable luxury ultra spending уровень жизни быт",
			Shortcut: "[S]",
			IntentID: "open_lifestyle_modal",
			MinAge:   18,
		},
		{
			ID:       "wellness:biotech_therapy",
			Category: ActionCatWellness,
			Order:    30,
			Kind:     ActionKindCommand,
			Title:    pick("Biotech Longevity Therapy (+4y Lifespan)", "Биотех-терапия долголетия (+4 г. жизни)"),
			Subtitle: pick(fmt.Sprintf("Current bonus: +%.0fy · +8 Health", ch.BioAgeOffsetYears), fmt.Sprintf("Текущий бонус: +%.0f г. · +8 здоровья", ch.BioAgeOffsetYears)),
			Keywords: "biotech longevity health therapy lifespan биотех долголетие здоровье терапия",
			Command:  hubCmd(CmdBiotechTherapy, nil),
		},
		{
			ID:       "wellness:clinic_workup",
			Category: ActionCatWellness,
			Order:    32,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.visit_clinic_workup", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.visit_clinic_workup_sub", nil)),
			Keywords: "clinic doctor symptom dental glasses lasik workup",
			Command:  hubCmd(CmdVisitClinicWorkup, VisitClinicWorkupPayload{Mode: "symptom_workup"}),
		},
		{
			ID:       "wellness:cancer_screening",
			Category: ActionCatWellness,
			Order:    33,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.cancer_screening", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.cancer_screening_sub", nil)),
			Keywords: "cancer screening mammography pap colonoscopy psa ldct oncology",
			Command:  hubCmd(CmdCancerScreening, CancerScreeningPayload{}),
		},
		{
			ID:       "wellness:organ_donor",
			Category: ActionCatWellness,
			Order:    34,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_organ_donor_status", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_organ_donor_status_sub", nil)),
			Keywords: "organ donor registry transplant",
			Command:  hubCmd(CmdSetOrganDonorStatus, SetOrganDonorStatusPayload{Status: modern.OrganDonorOptIn}),
		},
		{
			ID:       "wellness:routine_habits",
			Category: ActionCatWellness,
			Order:    35,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.update_routine_habits", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.update_routine_habits_sub", nil)),
			Keywords: "sleep diet dental vision habits wellness",
			Command:  hubCmd(CmdUpdateRoutineHabits, UpdateRoutineHabitsPayload{SleepQuality: 84, DietQuality: 82}),
		},
		{
			ID:       "wellness:request_accommodation",
			Category: ActionCatWellness,
			Order:    36,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.request_accommodation", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.request_accommodation_sub", nil)),
			Keywords: "accommodation iep neurodivergence autism adhd dyslexia disability",
			Command:  hubCmd(CmdRequestAccommodation, RequestAccommodationPayload{Mode: "workplace_iep"}),
		},
		{
			ID:       "wellness:elect_palliative",
			Category: ActionCatWellness,
			Order:    37,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.elect_palliative_care", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.elect_palliative_care_sub", nil)),
			Keywords: "hospice palliative dnr advance directive",
			Command:  hubCmd(CmdElectPalliativeCare, ElectPalliativeCarePayload{ElectHospice: true, AdvanceDirectiveDNR: true}),
		},
		func() ActionSpec {
			nextPlan := modern.HealthCoverageACAMarketplace
			if actor, pc, _, _, errAct := e.activeActorContext(e.State); errAct == nil && actor != nil {
				recentLayoff := pc.LastLayoffTick > 0 && e.State.Clock.Tick >= pc.LastLayoffTick && e.State.Clock.Tick-pc.LastLayoffTick <= 6
				switch {
				case pc.COBRACoverageKind != modern.HealthCoverageCOBRA && (pc.COBRAMonthsLeft > 0 || recentLayoff):
					nextPlan = modern.HealthCoverageCOBRA
				case pc.COBRACoverageKind == modern.HealthCoverageACAMarketplace:
					nextPlan = modern.HealthCoverageUninsured
				}
			}
			planLabel := e.RenderTextRef(lang, kernel.NewTextRef("modern.v500.coverage."+nextPlan, nil))
			return ActionSpec{
				ID:       "wellness:manage_health_coverage",
				Category: ActionCatWellness,
				Order:    38,
				Kind:     ActionKindCommand,
				Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.manage_health_coverage", nil)) + ": " + planLabel,
				Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.manage_health_coverage_sub", nil)),
				Keywords: "cobra aca marketplace health coverage insurance uninsured страховка медицина покрытие",
				MinAge:   18,
				Command:  hubCmd(CmdManageHealthCoverage, ManageHealthCoveragePayload{PlanKind: nextPlan}),
			}
		}(),
		{
			ID:       "wellness:open_plans",
			Category: ActionCatWellness,
			Order:    40,
			Kind:     ActionKindIntent,
			Title:    pick("Insurance Plans & Recurring Retainers", "Медицинские полисы и подписки"),
			Subtitle: pick("Health insurance, coaching & legal plans [P]", "ДМС, коучинг и налоговый юрист [P]"),
			Keywords: "insurance health plan subscription coaching retainer страховка дмс полис подписка",
			Shortcut: "[P]",
			IntentID: "open_plans_modal",
			MinAge:   18,
		},
		{
			ID:       "wellness:screening",
			Category: ActionCatWellness,
			Order:    50,
			Kind:     ActionKindCommand,
			Title:    pick("Preventive Health Check-Up (12m Shield)", "Профилактический чек-ап (щит 12 мес.)"),
			Subtitle: pick("Diagnose chronic markers & lower acute odds", "Ранняя диагностика и снижение риска болезней"),
			Keywords: "screening checkup medical doctor preventive чекап врач обследование",
			Command:  hubCmd(CmdPreventiveScreening, nil),
			MinAge:   18,
		},
		{
			ID:       "wellness:therapy",
			Category: ActionCatWellness,
			Order:    60,
			Kind:     ActionKindCommand,
			Title:    pick("Toggle Psychotherapy Sessions (4 Load)", "Психотерапия (вкл/выкл · 4 нагр.)"),
			Subtitle: pick("Stress attenuation & mental health remission", "Буфер стресса и ремиссия тревоги/депрессии"),
			Keywords: "therapy psychotherapy counseling mental stress психотерапия психолог",
			Command:  hubCmd(CmdAttendTherapy, nil),
			MinAge:   16,
		},
		{
			ID:       "wellness:vacation_dom",
			Category: ActionCatWellness,
			Order:    70,
			Kind:     ActionKindCommand,
			Title:    pick("Restorative Break (Domestic)", "Восстановительный отпуск (внутри страны)"),
			Subtitle: pick("Immediate stress relief + 4m afterglow", "Мгновенное снятие стресса + 4 мес. шлейф"),
			Keywords: "vacation holiday rest break отпуск отдых",
			Command:  hubCmd(CmdTakeVacation, VacationPayload{Mode: "domestic"}),
			MinAge:   18,
		},
		{
			ID:       "wellness:vacation_abroad",
			Category: ActionCatWellness,
			Order:    75,
			Kind:     ActionKindCommand,
			Title:    pick("International Vacation Retreat", "Зарубежный восстановительный отпуск"),
			Subtitle: pick("Deep recovery & 4m afterglow", "Глубокое восстановление + 4 мес. шлейф"),
			Keywords: "vacation abroad travel retreat отпуск заграница",
			Command:  hubCmd(CmdTakeVacation, VacationPayload{Mode: "abroad"}),
			MinAge:   18,
		},
		{
			ID:       "wellness:travel_planner",
			Category: ActionCatWellness,
			Order:    77,
			Kind:     ActionKindIntent,
			Title:    pick("Destination Travel & Passport Planner", "Туризм и планировщик поездок по миру"),
			Subtitle: pick("Choose destination, budget/luxury style & companions for passport stamps", "Выбор страны, класса поездки и компании для штампов в загранпаспорте"),
			Keywords: "travel destination tourism passport stamps trip туризм путешествие паспорт виза",
			IntentID: "open_travel_modal",
			MinAge:   18,
		},
		{
			ID:       "wellness:sabbatical_start",
			Category: ActionCatWellness,
			Order:    80,
			Kind:     ActionKindCommand,
			Title:    pick("Start Career Sabbatical (3/6/12m)", "Оформить саббатикал (3/6/12 мес.)"),
			Subtitle: pick(e.FormatDisplayMoney(0, hud.CashCurrency)+" salary · Duration & abroad options in Preview", e.FormatDisplayMoney(0, hud.CashCurrency)+" оклад · Срок и поездка в просмотре"),
			Keywords: "sabbatical unpaid leave burnout саббатикал отпуск работа",
			Command:  hubCmd(CmdStartSabbatical, SabbaticalPayload{Months: 3}),
			MinAge:   18,
		},
		{
			ID:       "wellness:sabbatical_end",
			Category: ActionCatWellness,
			Order:    85,
			Kind:     ActionKindCommand,
			Title:    pick("Return Early from Sabbatical (0m)", "Досрочно выйти из саббатикала (0 мес.)"),
			Subtitle: pick("Resume salary & regular workplace schedule", "Возобновить оклад и рабочий график"),
			Keywords: "sabbatical end resume work вернуться работа саббатикал",
			Command:  hubCmd(CmdEndSabbaticalEarly, nil),
			MinAge:   18,
		},
		{
			ID:       "wellness:medical_leave",
			Category: ActionCatWellness,
			Order:    90,
			Kind:     ActionKindCommand,
			Title:    pick("Take Protected Medical Leave", "Взять оплачиваемый больничный"),
			Subtitle: pick("Paid sick pay replacement while ill/injured", "Больничное пособие и защита от увольнения"),
			Keywords: "medical leave sick pay illness injury больничный",
			Command:  hubCmd(CmdTakeMedicalLeave, MedicalLeavePayload{Months: 2}),
			MinAge:   18,
		},
		{
			ID:       "wellness:adopt_dog",
			Category: ActionCatWellness,
			Order:    100,
			Kind:     ActionKindCommand,
			Title:    pick("Adopt a Dog (+3 Load · Stress Buffer)", "Завести собаку (+3 нагр. · буфер стресса)"),
			Subtitle: pick("Warmth & resilience against severe stress spikes", "Тепло и защита от тяжёлых скачков стресса"),
			Keywords: "adopt pet dog companion собака питомец",
			Command:  hubCmd(CmdAdoptPet, AdoptPetPayload{Species: "dog"}),
			MinAge:   16,
		},
		{
			ID:       "wellness:adopt_cat",
			Category: ActionCatWellness,
			Order:    110,
			Kind:     ActionKindCommand,
			Title:    pick("Adopt a Cat (+2 Load · Stress Buffer)", "Завести кошку (+2 нагр. · буфер стресса)"),
			Subtitle: pick("Lower monthly upkeep · Calm companion support", "Ниже расходы в месяц · Спокойная поддержка"),
			Keywords: "adopt pet cat companion кошка питомец",
			Command:  hubCmd(CmdAdoptPet, AdoptPetPayload{Species: "cat"}),
			MinAge:   16,
		},
		{
			ID:       "wellness:adopt_bird",
			Category: ActionCatWellness,
			Order:    112,
			Kind:     ActionKindCommand,
			Title:    pick("Adopt a Companion Bird (+1 Load)", "Завести птицу (+1 нагр.)"),
			Subtitle: pick("Low monthly cost & long lifespan companion", "Низкие траты в месяц и долгая жизнь питомца"),
			Keywords: "adopt pet bird parrot companion птица попугай питомец",
			Command:  hubCmd(CmdAdoptPet, AdoptPetPayload{Species: modern.PetSpeciesBird}),
			MinAge:   16,
		},
		{
			ID:       "wellness:adopt_small_pet",
			Category: ActionCatWellness,
			Order:    114,
			Kind:     ActionKindCommand,
			Title:    pick("Adopt a Small Pet (+1 Load)", "Завести мелкого питомца (+1 нагр.)"),
			Subtitle: pick("Budget friendly rabbit or guinea pig companion", "Бюджетный кролик или морская свинка"),
			Keywords: "adopt pet rabbit hamster small питомец кролик хомяк",
			Command:  hubCmd(CmdAdoptPet, AdoptPetPayload{Species: modern.PetSpeciesSmallPet}),
			MinAge:   16,
		},
		{
			ID:       "wellness:adopt_horse",
			Category: ActionCatWellness,
			Order:    116,
			Kind:     ActionKindCommand,
			Title:    pick("Adopt / Board a Riding Horse (+6 Load)", "Завести лошадь (+6 нагр.)"),
			Subtitle: pick("Luxury equestrian care · +0.25/mo Health wellness boost", "Престижная верховая езда · +0.25/мес. к здоровью"),
			Keywords: "adopt horse equestrian pet riding лошадь конный питомец",
			Command:  hubCmd(CmdAdoptPet, AdoptPetPayload{Species: modern.PetSpeciesHorse}),
			MinAge:   16,
		},
		{
			ID:       "wellness:train_pet",
			Category: ActionCatWellness,
			Order:    117,
			Kind:     ActionKindCommand,
			Title:    pick("Train Companion Pet (Obedience)", "Тренировать питомца (послушание)"),
			Subtitle: pick("+18 Training skill (3m cooldown) · Unlocks therapy cert & shows", "+18 к дрессировке (раз в 3 мес.) · открывает выставки и терапию"),
			Keywords: "train pet obedience therapy show дрессировка питомец выставка",
			Command:  hubCmd(CmdTrainPet, TrainPetPayload{Mode: "obedience"}),
			MinAge:   16,
		},
		{
			ID:       "wellness:train_pet_therapy",
			Category: ActionCatWellness,
			Order:    118,
			Kind:     ActionKindCommand,
			Title:    pick("Certify Therapy Companion Pet", "Сертификат питомца-терапевта"),
			Subtitle: pick("Requires Training >= 60 · +2 Rep & Bucket List goal", "Нужен навык >= 60 · +2 реп. и цель жизни"),
			Keywords: "train pet therapy certificate dog cat horse терапия питомец сертификат",
			Command:  hubCmd(CmdTrainPet, TrainPetPayload{Mode: "therapy_cert"}),
			MinAge:   16,
		},
		{
			ID:       "wellness:train_pet_show",
			Category: ActionCatWellness,
			Order:    119,
			Kind:     ActionKindCommand,
			Title:    pick("Enter Pet in Competition Show", "Заявить питомца на выставку"),
			Subtitle: pick("Requires Training >= 45 · +4 Rep & show awards", "Нужен навык >= 45 · +4 реп. и награды"),
			Keywords: "pet show competition award dog cat horse выставка питомец конкурс",
			Command:  hubCmd(CmdTrainPet, TrainPetPayload{Mode: "enter_show"}),
			MinAge:   16,
		},
	}
	if hasHabitTrack(modern.HabitSmoking) {
		specs = append(specs, ActionSpec{
			ID:       "wellness:quit_smoking",
			Category: ActionCatWellness,
			Order:    120,
			Kind:     ActionKindCommand,
			Title:    pick("Quit Smoking (Med-Assisted)", "Бросить курить (мед. поддержка)"),
			Subtitle: pick("Enter remission & halve acute withdrawal stress", "Войти в ремиссию и вдвое снизить абстиненцию"),
			Keywords: "quit smoking nicotine habit курение бросить",
			Command:  hubCmd(CmdQuitHabit, QuitHabitPayload{Kind: modern.HabitSmoking, Mode: "med_assisted"}),
		})
	}
	if hasHabitTrack(modern.HabitAlcohol) {
		specs = append(specs, ActionSpec{
			ID:       "wellness:quit_alcohol",
			Category: ActionCatWellness,
			Order:    130,
			Kind:     ActionKindCommand,
			Title:    pick("Quit Alcohol (Cold Turkey)", "Бросить алкоголь (без препаратов)"),
			Subtitle: pick(e.FormatDisplayMoney(0, hud.CashCurrency)+" transition to sobriety (3m cooldown)", "Переход к трезвости за "+e.FormatDisplayMoney(0, hud.CashCurrency)+" (перерыв 3 мес.)"),
			Keywords: "quit alcohol drink habit алкоголь бросить",
			Command:  hubCmd(CmdQuitHabit, QuitHabitPayload{Kind: modern.HabitAlcohol, Mode: "cold_turkey"}),
		})
	}
	if hasHabitTrack(modern.HabitSubstance) {
		specs = append(specs, ActionSpec{
			ID:       "wellness:quit_substance",
			Category: ActionCatWellness,
			Order:    140,
			Kind:     ActionKindCommand,
			Title:    pick("Quit Substance Use (Med-Assisted)", "Отказ от веществ (мед. поддержка)"),
			Subtitle: pick("Start remission with withdrawal mitigation", "Начать ремиссию со снижением ломки"),
			Keywords: "quit substance detox drug habit вещества детокс",
			Command:  hubCmd(CmdQuitHabit, QuitHabitPayload{Kind: modern.HabitSubstance, Mode: "med_assisted"}),
		})
	}
	if len(ch.Health.Habits) > 0 {
		rehabKind := modern.HabitAlcohol
		for _, h := range ch.Health.Habits {
			if h.Stage != "" && h.Stage != modern.HabitStageNone {
				rehabKind = h.Kind
				if h.Stage == modern.HabitStageDependent {
					break
				}
			}
		}
		specs = append(specs, ActionSpec{
			ID:       "wellness:rehab_outpatient",
			Category: ActionCatWellness,
			Order:    150,
			Kind:     ActionKindCommand,
			Title:    pick("Outpatient Rehab Program (12m Boost)", "Амбулаторный рехаб (защита 12 мес.)"),
			Subtitle: pick("Halves craving relapse risk while keeping job", "Резко снижает риск срыва без увольнения"),
			Keywords: "rehab recovery outpatient alcohol substance рехаб",
			Command:  hubCmd(CmdRehabProgram, RehabProgramPayload{Kind: rehabKind, Mode: "outpatient"}),
			MinAge:   14,
		}, ActionSpec{
			ID:       "wellness:rehab_inpatient",
			Category: ActionCatWellness,
			Order:    155,
			Kind:     ActionKindCommand,
			Title:    pick("Inpatient Rehab Clinic (3m · Intensive)", "Стационарный рехаб (3 мес. · интенсив)"),
			Subtitle: pick("Stronger craving reset (+40 Load during stay)", "Макс. сброс тяги (+40 нагр. на время курса)"),
			Keywords: "rehab inpatient clinic recovery addiction alcohol substance стационар рехаб",
			Command:  hubCmd(CmdRehabProgram, RehabProgramPayload{Kind: rehabKind, Mode: "inpatient"}),
			MinAge:   14,
		})
	}
	specs = append(specs, []ActionSpec{
		{
			ID:       "wellness:distance_peer",
			Category: ActionCatWellness,
			Order:    160,
			Kind:     ActionKindCommand,
			Title:    pick("Distance Bad-Influence Peers", "Отойти от плохой компании"),
			Subtitle: pick("Drop risky peer ties and lower truancy pressure", "Убрать токсичные связи и снизить прогулы"),
			Keywords: "distance peers truancy bad company компания прогулы",
			Command:  hubCmd(CmdDistancePeer, nil),
			MinAge:   12,
		},
	}...)
	specs = append(specs, provideWellnessPursuitActions(e, lang)...)
	return specs
}

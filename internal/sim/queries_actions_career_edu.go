package sim

import (
	"fmt"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func provideCareerActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	ch := e.QueryCharacter(lang)

	var specs []ActionSpec

	// 1. Open dedicated Job Search Modal.
	jobSub := pick("Browse & filter open vacancies", "Поиск и фильтры открытых вакансий")
	if len(ch.Careers) > 0 {
		jobSub = pick(fmt.Sprintf("%d open roles in %s", len(ch.Careers), ch.ResidenceCityName), fmt.Sprintf("Открыто вакансий: %d (%s)", len(ch.Careers), ch.ResidenceCityName))
	}
	specs = append(specs, ActionSpec{
		ID:       "career:open_job_search",
		Category: ActionCatCareer,
		Order:    10,
		Kind:     ActionKindIntent,
		Title:    pick("Browse Open Jobs / Job Hunt", "Поиск работы и вакансии"),
		Subtitle: jobSub,
		Keywords: "jobs career vacancies apply interview работа вакансии поиск резюме",
		Shortcut: "[H/B]",
		IntentID: "open_job_search",
		MinAge:   18,
	})

	// 2. Apply Selected / Top Role.
	targetCareerID := ctx.SelectedCareerDefID
	targetCareerName := ""
	if targetCareerID != "" {
		for _, c := range ch.Careers {
			if c.DefID == targetCareerID {
				targetCareerName = c.Name
				break
			}
		}
	}
	if targetCareerID == "" && len(ch.Careers) > 0 {
		targetCareerID = ch.Careers[0].DefID
		targetCareerName = ch.Careers[0].Name
	}
	applySpec := ActionSpec{
		ID:       "career:apply_role",
		Category: ActionCatCareer,
		Order:    20,
		Kind:     ActionKindCommand,
		Title:    pick("Apply for Role (3-Stage Interview)", "Податься на вакансию (интервью)"),
		Subtitle: targetCareerName,
		Keywords: "apply job interview role salary вакансия собеседование работа",
	}
	if targetCareerID != "" {
		applySpec.Command = hubCmd(CmdApplyJob, ApplyJobPayload{CareerDefID: targetCareerID})
	} else {
		applySpec.Subtitle = pick("Run Job Hunt first to discover vacancies", "Сначала запустите поиск вакансий")
		applySpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Vacancy",
			PrereqTextRU: "Вакансия",
			Detail:       "open job search first to discover available roles",
		}
	}
	specs = append(specs, applySpec)

	// 3. Toggle Job Search Mode (3-state, preserving target filters).
	searchSub := pick("Mode: Off", "Режим: Выкл.")
	nextSearchActive := true
	nextNotSeeking := false
	switch {
	case ch.JobSearchActive:
		searchSub = pick("Mode: Active", "Режим: Активный")
		nextSearchActive = false
		nextNotSeeking = true
	case ch.NotSeekingJob:
		searchSub = pick("Mode: Not Looking", "Режим: Не ищу")
		nextSearchActive = false
		nextNotSeeking = false
	}
	specs = append(specs, ActionSpec{
		ID:       "career:toggle_job_search",
		Category: ActionCatCareer,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Cycle Job Search Mode (Active/Off/Not Looking)", "Сменить статус поиска работы"),
		Subtitle: searchSub,
		Keywords: "toggle job search mode hunt поиск работы статус",
		Shortcut: "[H]",
		Command: hubCmd(CmdToggleJobSearch, ToggleJobSearchPayload{
			Active:        nextSearchActive,
			NotSeekingJob: &nextNotSeeking,
			TargetTrack:   ch.JobSearchTargetTrack,
			TargetBranch:  ch.JobSearchTargetBranch,
		}),
	})

	// 4. Job Hunt Campaign.
	jobCampSpec := ActionSpec{
		ID:       "career:job_hunt_campaign",
		Category: ActionCatCareer,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Launch Job Hunt Campaign (3m)", "Запустить кампанию поиска работы (3м)"),
		Subtitle: pick("Boosts interviews & headhunter offers", "Ускоряет интервью и офферы от рекрутеров"),
		Keywords: "campaign job hunt headhunter кампания поиск работы",
		Command:  hubCmd(CmdRunCampaign, RunCampaignPayload{Kind: "job_hunt"}),
	}
	if ch.CampaignCooldownMonths > 0 {
		jobCampSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: ch.CampaignCooldownMonths}
	}
	specs = append(specs, jobCampSpec)

	// 5. Voluntary Resign (v0.8.2).
	resignSub := pick("Not currently employed", "Нет текущей работы")
	if ch.Employed {
		resignSub = fmt.Sprintf("%s · %s", ch.RoleName, ch.EmployerName)
	}
	specs = append(specs, ActionSpec{
		ID:       "career:resign",
		Category: ActionCatCareer,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("Resign from Current Job", "Уволиться с текущей работы"),
		Subtitle: resignSub,
		Keywords: "resign quit job leave уволиться работа",
		Shortcut: "[R]",
		Command:  hubCmd(CmdResignJob, nil),
	})

	// 5b. Side Hustle toggle/cycle (v0.10.2, expanded v0.20.1).
	nextHustle := modern.SideHustleGigDelivery
	adultHustleUnlocked := ch.AgeYears >= 18
	if !adultHustleUnlocked && ch.AgeYears >= 17 {
		if _, pcAct, _, _, errAct := e.activeActorContext(e.State); errAct == nil && (pcAct.HasAnyEnrolledDegree() || pcAct.SecondaryCompleted) {
			adultHustleUnlocked = true
		}
	}
	if !adultHustleUnlocked {
		nextHustle = modern.SideHustleTeenPartTime
		if ch.ActiveSideHustle == modern.SideHustleTeenPartTime {
			nextHustle = ""
		}
	} else {
		adults := modern.AllAdultSideHustleIDs()
		eligible := make([]string, 0, len(adults))
		for _, id := range adults {
			rawSH, _ := MarshalPayload(ToggleSideHustlePayload{HustleID: id})
			if id == ch.ActiveSideHustle || e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdToggleSideHustle, Payload: rawSH}, true).Valid {
				eligible = append(eligible, id)
			}
		}
		if len(eligible) > 0 {
			nextHustle = eligible[0]
			for idx, id := range eligible {
				if id == ch.ActiveSideHustle {
					if idx+1 < len(eligible) {
						nextHustle = eligible[idx+1]
					} else {
						nextHustle = ""
					}
					break
				}
			}
		} else if ch.ActiveSideHustle != "" {
			nextHustle = ""
		}
	}
	hustleTitle := pick("Stop Active Side Hustle", "Завершить подработку")
	if nextHustle != "" {
		nextHustleText := e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+nextHustle, nil))
		if nextHustle == modern.SideHustleTeenPartTime {
			hustleTitle = nextHustleText
		} else {
			hustleTitle = pick("Side Hustle -> "+nextHustleText, "Подработка -> "+nextHustleText)
		}
	}
	hustleSub := pick("Extra income & bandwidth trade-off", "Доп. доход за счёт личного времени")
	if ch.ActiveSideHustleText != "" {
		hustleSub = pick(fmt.Sprintf("Current: %s (%dm)", ch.ActiveSideHustleText, ch.SideHustleMonths), fmt.Sprintf("Текущая: %s (%d мес.)", ch.ActiveSideHustleText, ch.SideHustleMonths))
	}
	specs = append(specs, ActionSpec{
		ID:       "career:side_hustle",
		Category: ActionCatCareer,
		Order:    55,
		Kind:     ActionKindCommand,
		Title:    hustleTitle,
		Subtitle: hustleSub,
		Keywords: "side hustle gig freelance tutoring rideshare handyman creator indie app подработка курьер фриланс репетитор",
		Command:  hubCmd(CmdToggleSideHustle, ToggleSideHustlePayload{HustleID: nextHustle}),
	})

	// 5b-2. Incorporate 12m+ Side Hustle at -50% seed capital (v0.20.1).
	incSub := pick(fmt.Sprintf("Requires 12+ months in adult hustle (%d/12)", ch.SideHustleMonths), fmt.Sprintf("Требуется 12+ мес. подработки (%d/12)", ch.SideHustleMonths))
	if ch.CanIncorporateSideHustle {
		incSub = pick("Convert seasoned hustle into company (-50% seed)", "Преобразовать подработку в бизнес (-50% капитал)")
	}
	specs = append(specs, ActionSpec{
		ID:       "career:incorporate_hustle",
		Category: ActionCatCareer,
		Order:    56,
		Kind:     ActionKindCommand,
		Title:    pick("Incorporate Side Hustle (-50% Seed)", "Оформить подработку как бизнес (-50%)"),
		Subtitle: incSub,
		Keywords: "incorporate side hustle company llc venture оформить подработку бизнес регистрация",
		MinAge:   18,
		Command:  hubCmd(CmdIncorporateSideHustle, IncorporateSideHustlePayload{}),
	})

	// 5b. Negotiate Inflation COLA Raise.
	colaSub := pick("Requires CPI lag >=3% while employed", "Требуется отставание ИПЦ >=3% на работе")
	if ch.Employed {
		if ch.COLACooldownMonths > 0 {
			colaSub = pick(fmt.Sprintf("Cooldown: %dm left", ch.COLACooldownMonths), fmt.Sprintf("Пауза: ещё %dм", ch.COLACooldownMonths))
		} else if ch.COLAGapPct >= 3.0 {
			colaSub = pick(fmt.Sprintf("CPI lag +%.1f%%", ch.COLAGapPct), fmt.Sprintf("Отставание ИПЦ +%.1f%%", ch.COLAGapPct))
		} else {
			colaSub = pick(fmt.Sprintf("CPI lag %.1f%% (<3%%)", ch.COLAGapPct), fmt.Sprintf("Инфл. лаг %.1f%% (<3%%)", ch.COLAGapPct))
		}
	}
	specs = append(specs, ActionSpec{
		ID:       "career:negotiate_cola",
		Category: ActionCatCareer,
		Order:    56,
		Kind:     ActionKindCommand,
		Title:    pick("Negotiate Inflation COLA Raise", "Добиться индексации зарплаты"),
		Subtitle: colaSub,
		Keywords: "cola inflation raise salary negotiate wage индексация инфляция зарплата прибавка",
		Command:  hubCmd(CmdNegotiateCOLARaise, NegotiateCOLARaisePayload{}),
	})

	// 5c. Trade Union / Professional Association Membership.
	unionTitle := pick("Join Trade Union", "Вступить в профсоюз")
	unionSub := pick("-30% layoff risk, +15% COLA & +4% interview", "-30% риск увольнения, +15% индексация и +4% найм")
	if ch.UnionActive {
		unionTitle = pick("Leave Trade Union ("+ch.UnionSectorLabel+")", "Выйти из профсоюза ("+ch.UnionSectorLabel+")")
		unionSub = pick("Active dues: ", "Взнос: ") + ch.UnionDuesText + pick("/mo", "/мес.")
	} else if ch.UnionDuesText != "" {
		unionSub += pick(" · Dues ", " · Взнос ") + ch.UnionDuesText + pick("/mo", "/мес.")
	}
	specs = append(specs, ActionSpec{
		ID:       "career:manage_union",
		Category: ActionCatCareer,
		Order:    57,
		Kind:     ActionKindCommand,
		Title:    unionTitle,
		Subtitle: unionSub,
		Keywords: "trade union association dues layoff bargaining профсоюз взнос увольнение",
		MinAge:   18,
		Command:  hubCmd(CmdManageUnion, ManageUnionPayload{Join: !ch.UnionActive}),
	})

	// 5d. v5.0.0 Work Schedule FTE cycle (100% -> 80% -> 60% -> 50% -> 100%).
	curFTE := 100
	if actor, pc, _, _, errAct := e.activeActorContext(e.State); errAct == nil && actor != nil {
		curFTE = modern.EffectiveWorkFTEBps(pc) / 100
	}
	nextFTE := 80
	switch curFTE {
	case 80:
		nextFTE = 60
	case 60:
		nextFTE = 50
	case 50:
		nextFTE = 100
	}
	specs = append(specs, ActionSpec{
		ID:       "career:set_work_schedule",
		Category: ActionCatCareer,
		Order:    58,
		Kind:     ActionKindCommand,
		Title:    fmt.Sprintf("%s (%d%% -> %d%%)", e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.set_work_schedule", nil)), curFTE, nextFTE),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_work_schedule_sub", nil)),
		Keywords: "work schedule fte part time hours 50 60 80 100 график ставка занятость часы",
		MinAge:   18,
		Command:  hubCmd(CmdSetWorkSchedule, SetWorkSchedulePayload{FTEPct: nextFTE}),
	})

	// 5e. v5.0.0 Discrimination Claim (EEOC / Equality Tribunal).
	specs = append(specs, ActionSpec{
		ID:       "career:file_discrimination_claim",
		Category: ActionCatCareer,
		Order:    59,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.file_discrimination_claim", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.file_discrimination_claim_sub", nil)),
		Keywords: "discrimination claim equality tribunal eeoc sexism ageism racism bias lawsuit дискриминация иск суд права",
		MinAge:   18,
		Command:  hubCmd(CmdFileDiscriminationClaim, FileDiscriminationClaimPayload{Axis: modern.BiasAxisSexism, TargetDomain: "employment"}),
	})

	// 6. Voluntary Retirement (55+).
	specs = append(specs, ActionSpec{
		ID:       "career:retire",
		Category: ActionCatCareer,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Voluntary Retirement (Age 55+)", "Выйти на пенсию (с 55 лет)"),
		Subtitle: pick("Unlocks final Life Dossier & succession", "Открывает итоги жизни и передачу династии"),
		Keywords: "retire retirement pension пенсия уход",
		Command:  hubCmd(CmdRetire, nil),
	})

	return specs
}

func provideEducationActions(e *Engine, lang string, _ ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	ch := e.QueryCharacter(lang)

	var specs []ActionSpec

	// 1. University & 19 Faculties Modal.
	uniSub := pick("6 degree tiers · 19 faculties · student loans", "6 ступеней · 19 факультетов · гранты и кредиты")
	if ch.EnrolledDegree != "" && ch.DegreeMonthsLeft > 0 {
		uniSub = pick(fmt.Sprintf("Enrolled: %s (%dm left)", ch.EnrolledDegreeText, ch.DegreeMonthsLeft),
			fmt.Sprintf("Обучение: %s (осталось %dм)", ch.EnrolledDegreeText, ch.DegreeMonthsLeft))
	}
	specs = append(specs, ActionSpec{
		ID:       "education:open_university",
		Category: ActionCatEducation,
		Order:    10,
		Kind:     ActionKindIntent,
		Title:    pick("University & 19 Faculties Enrollment", "Поступление в вуз и 19 факультетов"),
		Subtitle: uniSub,
		Keywords: "university degree college faculty bachelors masters mba phd вуз диплом факультет учёба",
		Shortcut: "[U]",
		IntentID: "open_education_modal",
		MinAge:   17,
	})

	// 2. Night School.
	specs = append(specs, ActionSpec{
		ID:       "education:night_school",
		Category: ActionCatEducation,
		Order:    20,
		Kind:     ActionKindCommand,
		Title:    pick("Enroll in Night School", "Записаться в вечернюю школу"),
		Subtitle: pick("Build core literacy & secondary readiness", "Повысить базовое образование без отрыва"),
		Keywords: "night school education study вечерняя школа учёба",
		Command:  hubCmd(CmdEnrollEducation, EnrollEducationPayload{Kind: "night_school"}),
	})

	// 3. Secondary Focus Track (Ages 12-17).
	nextTrack := modern.TrackSTEM
	switch ch.SecondaryTrackText {
	case e.RenderTextRef(lang, kernel.NewTextRef("modern.track.stem", nil)):
		nextTrack = modern.TrackHumanities
	case e.RenderTextRef(lang, kernel.NewTextRef("modern.track.humanities", nil)):
		nextTrack = modern.TrackTrades
	}
	trackName := e.RenderTextRef(lang, kernel.NewTextRef("modern.track."+nextTrack, nil))
	specs = append(specs, ActionSpec{
		ID:       "education:secondary_track",
		Category: ActionCatEducation,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Choose Secondary Track ("+trackName+")", "Выбрать школьный профиль ("+trackName+")"),
		Subtitle: pick("Ages 12-17 · boosts matching faculties", "12-17 лет · бонус к поступлению на профиль"),
		Keywords: "secondary high school track stem humanities trades профиль школа",
		Command:  hubCmd(CmdEnrollEducation, EnrollEducationPayload{Kind: "secondary_track", Track: nextTrack}),
	})

	// 4. Publish Academic Paper (v0.9.0).
	specs = append(specs, ActionSpec{
		ID:       "education:publish_paper",
		Category: ActionCatEducation,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Publish Academic Paper", "Опубликовать научную статью"),
		Subtitle: pick(fmt.Sprintf("%d published · +Reputation & PhD/patent track", ch.PublicationsCount), fmt.Sprintf("Публикаций: %d · +репутация и путь к патентам", ch.PublicationsCount)),
		Keywords: "publish paper research science academic journal статья публикация наука",
		Command:  hubCmd(CmdPublishPaper, PublishPaperPayload{}),
	})

	// 5. File Patent (v0.9.0).
	specs = append(specs, ActionSpec{
		ID:       "education:file_patent",
		Category: ActionCatEducation,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("File Innovation Patent (IP Royalties)", "Подать заявку на патент (роялти)"),
		Subtitle: pick(fmt.Sprintf("%d granted · 5-10y passive IP royalties", ch.PatentsCount), fmt.Sprintf("Патентов: %d · пассивные роялти на 5-10 лет", ch.PatentsCount)),
		Keywords: "patent ip royalty innovation science stem патент роялти изобретение",
		Command:  hubCmd(CmdFilePatent, FilePatentPayload{}),
	})

	// 6. Licenses & Exams Modal [L] on Career.
	specs = append(specs, ActionSpec{
		ID:       "education:open_licenses",
		Category: ActionCatEducation,
		Order:    60,
		Kind:     ActionKindIntent,
		Title:    pick("Licenses, Bar/Medical Exams & Credentials", "Лицензии, экзамены и сертификаты"),
		Subtitle: e.lookupLocaleFirst(lang, "modern.action.open_licenses_sub"),
		Keywords: "license exam bar medical cpa pilot credential лицензия экзамен сертификат",
		Shortcut: "[L]",
		IntentID: "open_credentials_modal",
		MinAge:   18,
	})

	// 6b. v2.17.0 G1-G4 Education, Gap Year, Civil Service & Military Academy commands.
	homeISO3 := ""
	if _, _, _, ccAct, errAct := e.activeActorContext(e.State); errAct == nil {
		homeISO3 = ccAct.ISO3
	}
	exchangePartnerISO := "FRA"
	if strings.EqualFold(homeISO3, "FRA") {
		exchangePartnerISO = "DEU"
	}
	gapYearPartnerISO := "AUS"
	if strings.EqualFold(homeISO3, "AUS") {
		gapYearPartnerISO = "CAN"
	}
	specs = append(specs,
		ActionSpec{
			ID:       "education:exam_retake_year",
			Category: ActionCatEducation,
			Order:    62,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdEnterExamRetakeYear),
			Keywords: "exam retake ronin jaesu fudu gaokao suneung ege cram",
			Command:  hubCmd(CmdEnterExamRetakeYear, EnterExamRetakeYearPayload{}),
			MinAge:   17,
		},
		ActionSpec{
			ID:       "education:semester_exchange",
			Category: ActionCatEducation,
			Order:    64,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdApplySemesterExchange),
			Keywords: "erasmus exchange semester study abroad bilateral",
			Command:  hubCmd(CmdApplySemesterExchange, ApplySemesterExchangePayload{TargetISO3: exchangePartnerISO, Months: 6}),
			MinAge:   17,
		},
		ActionSpec{
			ID:       "education:start_gap_year",
			Category: ActionCatEducation,
			Order:    66,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdStartGapYear),
			Keywords: "gap year working holiday travel youth",
			Command:  hubCmd(CmdStartGapYear, StartGapYearPayload{TargetISO3: gapYearPartnerISO}),
			MinAge:   17,
		},
		ActionSpec{
			ID:       "career:civil_service_exam",
			Category: ActionCatCareer,
			Order:    68,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdTakeCivilServiceExam),
			Keywords: "civil service exam guokao upsc insp fso diplomat policy",
			Command:  hubCmd(CmdTakeCivilServiceExam, TakeCivilServiceExamPayload{}),
			MinAge:   20,
		},
		ActionSpec{
			ID:       "career:military_academy",
			Category: ActionCatCareer,
			Order:    70,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdApplyMilitaryAcademy),
			Keywords: "military academy officer aviator sandhurst west point",
			Command:  hubCmd(CmdApplyMilitaryAcademy, ApplyMilitaryAcademyPayload{Branch: "officer"}),
			MinAge:   17,
		},
	)

	// 7. Dual-System Trade Apprenticeships (Ages 16-20, all 3 tracks).
	for idx, tradeID := range []string{modern.TradeElecHVAC, modern.TradeIndustrialCNC, modern.TradeITFieldOps} {
		specID := "education:apprenticeship"
		if idx > 0 {
			specID = "education:apprenticeship_" + tradeID
		}
		tradeName := e.RenderTextRef(lang, kernel.NewTextRef("modern.trade."+tradeID, nil))
		appSpec := ActionSpec{
			ID:       specID,
			Category: ActionCatEducation,
			Order:    70 + idx,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.enroll_apprenticeship", nil)) + ": " + tradeName,
			Subtitle: tradeName + " · " + pick("Ages 16-20 · Paid trade stipend", "16-20 лет · Оплачиваемое обучение"),
			Keywords: "apprenticeship trade vocational elec hvac cnc it field ops стажировка ремесло профессия " + tradeName,
			Command:  hubCmd(CmdEnrollApprenticeship, EnrollApprenticeshipPayload{TradeSpec: tradeID}),
			MinAge:   16,
		}
		if ch.AgeYears > 20 {
			appSpec.OverrideBlocked = &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: 16,
				MaxAge: 20,
				Detail: "apprenticeship_ineligible",
			}
		}
		specs = append(specs, appSpec)
	}

	// 8. v5.0.0 Underground Study & Student Loan Repayment Plan (Standard / IDR 10% / PSLF).
	curLoanPlan := modern.StudentLoanPlanStandard
	if actor, pc, _, _, errAct := e.activeActorContext(e.State); errAct == nil && actor != nil && pc.StudentLoanRepaymentPlan != "" {
		curLoanPlan = pc.StudentLoanRepaymentPlan
	}
	nextLoanPlan := modern.StudentLoanPlanIDR10Pct
	switch curLoanPlan {
	case modern.StudentLoanPlanIDR10Pct:
		nextLoanPlan = modern.StudentLoanPlanPSLF
	case modern.StudentLoanPlanPSLF:
		nextLoanPlan = modern.StudentLoanPlanStandard
	}
	nextLoanLabel := e.RenderTextRef(lang, kernel.NewTextRef("modern.v500.loan_plan."+nextLoanPlan, nil))
	specs = append(specs,
		ActionSpec{
			ID:       "education:underground_study",
			Category: ActionCatEducation,
			Order:    75,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.underground_study", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.underground_study_sub", nil)),
			Keywords: "underground study home circle radio correspondence ban education подпольное обучение кружок заочное",
			MinAge:   12,
			Command:  hubCmd(CmdUndergroundStudy, UndergroundStudyPayload{Channel: modern.UndergroundChannelHomeCircle}),
		},
		ActionSpec{
			ID:       "education:set_student_loan_plan",
			Category: ActionCatEducation,
			Order:    76,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.set_student_loan_plan", nil)) + ": " + nextLoanLabel,
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_student_loan_plan_sub", nil)),
			Keywords: "student loan plan idr pslf repayment standard forgiveness студенческий займ кредит план погашения",
			MinAge:   18,
			Command:  hubCmd(CmdSetStudentLoanPlan, SetStudentLoanPlanPayload{Plan: nextLoanPlan}),
		},
	)

	return specs
}

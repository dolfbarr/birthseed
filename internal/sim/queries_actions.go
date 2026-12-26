package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// ActionCategoryID identifies one of the 8 canonical Actions Hub domain categories.
type ActionCategoryID string

const (
	ActionCatCareer        ActionCategoryID = "career"
	ActionCatEducation     ActionCategoryID = "education"
	ActionCatWellness      ActionCategoryID = "wellness"
	ActionCatPeople        ActionCategoryID = "people"
	ActionCatHousingCredit ActionCategoryID = "housing_credit"
	ActionCatBusinessMoney ActionCategoryID = "business_money"
	ActionCatWorldCivic    ActionCategoryID = "world_civic"
	ActionCatSystem        ActionCategoryID = "system"
)

// ActionKind distinguishes simulation commands evaluated via Engine.Preview() from UI intents.
type ActionKind string

const (
	ActionKindCommand ActionKind = "command"
	ActionKindIntent  ActionKind = "intent"
)

// ActionHubContext supplies client selection cursors and active queue status without importing TUI packages.
type ActionHubContext struct {
	SelectedCareerDefID   string
	SelectedBusinessID    kernel.EntityID
	SelectedSectorID      string
	SelectedArchetype     string
	SelectedMarketID      kernel.EntityID
	SelectedBondCountryID kernel.EntityID
	SelectedContactID     kernel.EntityID
	SelectedCityID        kernel.EntityID
	SelectedItemDefID     string
	SelectedOwnedItemID   kernel.EntityID
	SelectedPropertyID    kernel.EntityID
	IsSandbox             bool
	QueuedCommandTypes    map[string]int
}

// ActionSpec defines one registered Actions Hub entry emitted by an ActionProvider.
type ActionSpec struct {
	ID              string
	Category        ActionCategoryID
	Order           int
	Kind            ActionKind
	Title           string
	Subtitle        string
	Keywords        string
	Shortcut        string
	Command         *kernel.CommandEnvelope
	IntentID        string
	SandboxOnly     bool
	MinAge          int
	OverrideBlocked *ActionBlockedError
}

// ActionProvider emits domain action specs for QueryActionsHub.
type ActionProvider func(e *Engine, lang string, ctx ActionHubContext) []ActionSpec

type registeredActionProvider struct {
	id       string
	order    int
	provider ActionProvider
}

// ActionRowView is a fully evaluated, localized row ready for rendering in the Actions Hub.
type ActionRowView struct {
	ID             string
	Category       ActionCategoryID
	Kind           ActionKind
	Title          string
	Subtitle       string
	Keywords       string
	Shortcut       string
	Status         wire.ActionAvailabilityStatus
	BadgeText      string
	BlockReason    string
	CostText       string
	MinAge         int
	DurationMonths int
	Command        *kernel.CommandEnvelope
	IntentID       string
}

// ActionCategoryView represents one Actions Hub category with its evaluated action rows.
type ActionCategoryView struct {
	ID           ActionCategoryID
	Index        int // 1..8
	Title        string
	CompactTitle string
	ReadyCount   int
	Actions      []ActionRowView
}

// ActionsHubView is the complete read-only projection of all 8 categories and evaluated actions.
type ActionsHubView struct {
	Categories []ActionCategoryView
}

type actionCatMeta struct {
	id        ActionCategoryID
	titleEN   string
	titleRU   string
	compactEN string
	compactRU string
}

var canonicalActionCategories = []actionCatMeta{
	{ActionCatCareer, "Career & Hustles", "Карьера и работа", "Career", "Карьера"},
	{ActionCatEducation, "Education & Skills", "Учёба и навыки", "Edu", "Учёба"},
	{ActionCatWellness, "Wellness & Life", "Здоровье и быт", "Well", "Быт"},
	{ActionCatPeople, "People & Family", "Люди и семья", "People", "Люди"},
	{ActionCatHousingCredit, "Housing, Credit & Shop", "Жильё, кредиты и магазин", "Housing", "Жильё"},
	{ActionCatBusinessMoney, "Business & Money", "Бизнес и деньги", "Biz", "Бизнес"},
	{ActionCatWorldCivic, "World & Civic", "Мир и право", "World", "Мир"},
	{ActionCatSystem, "System & Tools", "Система", "System", "Система"},
}

// RegisterActionProvider registers (or replaces by id) an Actions Hub provider in deterministic order.
func (e *Engine) RegisterActionProvider(id string, p ActionProvider) {
	if e == nil || id == "" || p == nil {
		return
	}
	for i := range e.actionProviders {
		if e.actionProviders[i].id == id {
			e.actionProviders[i].provider = p
			return
		}
	}
	e.actionProviders = append(e.actionProviders, registeredActionProvider{
		id:       id,
		order:    len(e.actionProviders),
		provider: p,
	})
}

// QueryActionsHub evaluates all registered ActionProviders strictly read-only via Engine.Preview() (zero RNG touch).
func (e *Engine) QueryActionsHub(lang string, ctx ActionHubContext) ActionsHubView {
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}

	var actorAge int
	var isSandbox bool
	if e != nil && e.State != nil {
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				actorAge = pc.AgeYears
				isSandbox = pc.Mode == modern.LaunchModeCustomBirth && !e.IsIronman()
			}
		}
	}
	if ctx.IsSandbox {
		isSandbox = true
	}

	cats := make([]ActionCategoryView, len(canonicalActionCategories))
	catIdx := make(map[ActionCategoryID]int, len(canonicalActionCategories))
	for i, cm := range canonicalActionCategories {
		catIdx[cm.id] = i
		cats[i] = ActionCategoryView{
			ID:           cm.id,
			Index:        i + 1,
			Title:        pick(cm.titleEN, cm.titleRU),
			CompactTitle: pick(cm.compactEN, cm.compactRU),
		}
	}

	var allSpecs []ActionSpec
	for _, rp := range e.actionProviders {
		allSpecs = append(allSpecs, rp.provider(e, lang, ctx)...)
	}

	byCat := make([][]ActionSpec, len(cats))
	for _, sp := range allSpecs {
		idx, ok := catIdx[sp.Category]
		if !ok {
			continue
		}
		byCat[idx] = append(byCat[idx], sp)
	}

	for i := range byCat {
		slices.SortFunc(byCat[i], func(a, b ActionSpec) int {
			if n := cmp.Compare(a.Order, b.Order); n != 0 {
				return n
			}
			return cmp.Compare(a.ID, b.ID)
		})
		rows := make([]ActionRowView, 0, len(byCat[i]))
		for _, sp := range byCat[i] {
			row := e.evaluateActionSpec(lang, sp, ctx, actorAge, isSandbox)
			if row.Status == wire.ActionStatusReady {
				cats[i].ReadyCount++
			}
			rows = append(rows, row)
		}
		cats[i].Actions = rows
	}
	return ActionsHubView{Categories: cats}
}

func (e *Engine) evaluateActionSpec(lang string, sp ActionSpec, ctx ActionHubContext, actorAge int, isSandbox bool) ActionRowView {
	ru := lang == "ru"
	row := ActionRowView{
		ID:       sp.ID,
		Category: sp.Category,
		Kind:     sp.Kind,
		Title:    sp.Title,
		Subtitle: sp.Subtitle,
		Keywords: sp.Keywords,
		Shortcut: sp.Shortcut,
		MinAge:   sp.MinAge,
		Command:  sp.Command,
		IntentID: sp.IntentID,
	}

	if sp.OverrideBlocked != nil {
		st, badge, cost := e.formatActionBlockedMeta(lang, sp.OverrideBlocked)
		row.Status = st
		row.BadgeText = badge
		row.CostText = cost
		if sp.OverrideBlocked.MinAge > 0 {
			row.MinAge = sp.OverrideBlocked.MinAge
		}
		row.BlockReason = e.FormatCommandError(lang, sp.OverrideBlocked)
		return row
	}

	if sp.Kind == ActionKindCommand && sp.Command != nil {
		if rem, queued := ctx.QueuedCommandTypes[sp.Command.Type]; queued && rem > 0 {
			row.Status = wire.ActionStatusInProgress
			if ru {
				row.BadgeText = fmt.Sprintf("[В очереди %dм]", rem)
				row.BlockReason = fmt.Sprintf("Действие уже запланировано (осталось %d мес.).", rem)
			} else {
				row.BadgeText = fmt.Sprintf("[Queued %dm]", rem)
				row.BlockReason = fmt.Sprintf("Action is already queued (%d months remaining).", rem)
			}
			row.DurationMonths = rem
			return row
		}
		prev := e.previewInternal(lang, *sp.Command, true)
		row.Status = prev.Status
		row.BadgeText = prev.BadgeText
		row.CostText = prev.CostText
		if prev.MinAge > 0 {
			row.MinAge = prev.MinAge
		}
		row.DurationMonths = prev.DurationMonths
		if !prev.Valid {
			row.BlockReason = prev.ErrorText
		}
		return row
	}

	// Intent-kind gating (Sandbox-only / Age-locked / Ready).
	if sp.SandboxOnly && !isSandbox {
		st, badge, _ := e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusSandboxOnly})
		row.Status = st
		row.BadgeText = badge
		if ru {
			row.BlockReason = "Доступно только в режиме Песочницы."
		} else {
			row.BlockReason = "Available in Sandbox mode only."
		}
		return row
	}
	if sp.MinAge > 0 && actorAge < sp.MinAge {
		blk := &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: sp.MinAge, Detail: fmt.Sprintf("available from age %d", sp.MinAge)}
		st, badge, _ := e.formatActionBlockedMeta(lang, blk)
		row.Status = st
		row.BadgeText = badge
		if ru {
			row.BlockReason = fmt.Sprintf("Доступно с %d лет.", sp.MinAge)
		} else {
			row.BlockReason = fmt.Sprintf("Available from age %d.", sp.MinAge)
		}
		return row
	}
	row.Status = wire.ActionStatusReady
	if ru {
		row.BadgeText = "[Готово]"
	} else {
		row.BadgeText = "[Ready]"
	}
	return row
}

func (e *Engine) registerModernActionProviders() {
	e.RegisterActionProvider("modern:career", provideCareerActions)
	e.RegisterActionProvider("modern:education", provideEducationActions)
	e.RegisterActionProvider("modern:wellness", provideWellnessActions)
	e.RegisterActionProvider("modern:people", providePeopleActions)
	e.RegisterActionProvider("modern:housing_credit", provideHousingCreditActions)
	e.RegisterActionProvider("modern:business_money", provideBusinessMoneyActions)
	e.RegisterActionProvider("modern:world_civic", provideWorldCivicActions)
	e.RegisterActionProvider("modern:system", provideSystemActions)
}

func hubCmd(cmdType string, payload any) *kernel.CommandEnvelope {
	var raw []byte
	if payload != nil {
		raw, _ = MarshalPayload(payload)
	}
	return &kernel.CommandEnvelope{Type: cmdType, Payload: raw}
}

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
	if ch.AgeYears < 18 {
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
		Subtitle: pick("Opens Licenses & Certs [L] on Career", "Открывает «Лицензии и серт.» [L] в Карьере"),
		Keywords: "license exam bar medical cpa pilot credential лицензия экзамен сертификат",
		Shortcut: "[L]",
		IntentID: "open_credentials_modal",
		MinAge:   18,
	})

	// 6b. v2.17.0 G1-G4 Education, Gap Year, Civil Service & Military Academy commands.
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
			Command:  hubCmd(CmdApplySemesterExchange, ApplySemesterExchangePayload{TargetISO3: "FRA", Months: 6}),
			MinAge:   18,
		},
		ActionSpec{
			ID:       "education:start_gap_year",
			Category: ActionCatEducation,
			Order:    66,
			Kind:     ActionKindCommand,
			Title:    LookupCommandTitle(lang, CmdStartGapYear),
			Keywords: "gap year working holiday travel youth",
			Command:  hubCmd(CmdStartGapYear, StartGapYearPayload{TargetISO3: "AUS"}),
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

	return specs
}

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
	}...)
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

func providePeopleActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	soc := e.QuerySocial(lang)

	var targetID kernel.EntityID
	targetName := ""
	var spouseID kernel.EntityID
	spouseName := ""
	var minorChildID kernel.EntityID
	minorChildName := ""
	minorChildPlan := modern.ChildSchoolPublic
	var heirID kernel.EntityID
	heirName := ""
	bestHeirRank := 999
	heirRankFor := func(rel string) int {
		switch rel {
		case kernel.RelChild:
			return 1
		case kernel.RelGrandchild:
			return 2
		case kernel.RelSpouse, kernel.RelCivilPartner:
			return 3
		case kernel.RelSibling:
			return 4
		case kernel.RelNieceNephew:
			return 5
		case kernel.RelCousin:
			return 6
		default:
			return 7
		}
	}

	var marryTargetID kernel.EntityID
	var marryTargetName string
	var engagedID kernel.EntityID
	var engagedName string
	var engagedHasPrenup bool
	var spouseStage string
	var selRow *SocialContactRow
	allLiving := make([]SocialContactRow, 0, len(soc.Contacts)+len(soc.Peers))
	allLiving = append(allLiving, soc.Contacts...)
	allLiving = append(allLiving, soc.Peers...)
	for i := range allLiving {
		c := &allLiving[i]
		if !c.Alive {
			continue
		}
		if ctx.SelectedContactID != 0 && c.PersonID == ctx.SelectedContactID {
			targetID = c.PersonID
			targetName = c.Name
			selRow = c
		}
		if c.CanMarryDirect && marryTargetID == 0 {
			marryTargetID = c.PersonID
			marryTargetName = c.Name
		}
		if c.Relation == kernel.RelPartner && c.Stage == modern.StageEngaged && engagedID == 0 {
			engagedID = c.PersonID
			engagedName = c.Name
			engagedHasPrenup = c.HasPrenup
		}
		if (c.Relation == kernel.RelSpouse || c.Relation == kernel.RelCivilPartner) && spouseID == 0 && c.Stage != modern.StageDivorced && c.Stage != modern.StageWidowed {
			spouseID = c.PersonID
			spouseName = c.Name
			spouseStage = c.Stage
		}
		if c.Relation == kernel.RelChild && c.AgeYears < 18 && minorChildID == 0 {
			minorChildID = c.PersonID
			minorChildName = c.Name
			minorChildPlan = c.ChildSchoolPlan
		}
		if c.AgeYears >= 18 {
			if r := heirRankFor(c.Relation); r < bestHeirRank {
				bestHeirRank = r
				heirID = c.PersonID
				heirName = c.Name
			}
		}
	}
	if targetID == 0 && len(allLiving) > 0 {
		targetID = allLiving[0].PersonID
		targetName = allLiving[0].Name
		selRow = &allLiving[0]
	}

	var specs []ActionSpec

	// 1. Spend Time [G]
	spendSpec := ActionSpec{
		ID:       "people:spend_time",
		Category: ActionCatPeople,
		Order:    10,
		Kind:     ActionKindCommand,
		Title:    pick("Spend Time Together (+Trust, -Stress)", "Провести время вместе (+Доверие, -Стресс)"),
		Subtitle: targetName,
		Keywords: "spend time deepen bond family friend trust провести время семья друг",
		Shortcut: "[G]",
	}
	if targetID != 0 {
		spendSpec.Command = hubCmd(CmdSocialAction, SocialActionPayload{TargetID: targetID, Kind: "deepen_bond"})
	} else {
		spendSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contact", PrereqTextRU: "Контакт", Detail: "no living social contact available"}
	}
	specs = append(specs, spendSpec)

	// 2. Send Gift [V]
	giftTitle := pick("Send Gift / Financial Support", "Подарить подарок / поддержать")
	if soc.GiftCostText != "" {
		giftTitle = fmt.Sprintf("%s (%s)", giftTitle, soc.GiftCostText)
	}
	giftSpec := ActionSpec{
		ID:       "people:send_gift",
		Category: ActionCatPeople,
		Order:    20,
		Kind:     ActionKindCommand,
		Title:    giftTitle,
		Subtitle: targetName,
		Keywords: "gift support money trust family friend подарок поддержка деньги",
		Shortcut: "[V]",
	}
	if targetID != 0 {
		giftSpec.Command = hubCmd(CmdSocialAction, SocialActionPayload{TargetID: targetID, Kind: "gift_support"})
	} else {
		giftSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contact", PrereqTextRU: "Контакт", Detail: "no living social contact available"}
	}
	specs = append(specs, giftSpec)

	// 3. Mentor / Warm Intro
	introSpec := ActionSpec{
		ID:       "people:mentor_intro",
		Category: ActionCatPeople,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Make Warm Intro (+Trust, +Reputation)", "Сделать знакомство (+Доверие, +Репутация)"),
		Subtitle: targetName,
		Keywords: "mentor intro network reputation знакомство нетворк репутация",
	}
	if targetID != 0 {
		introSpec.Command = hubCmd(CmdSocialAction, SocialActionPayload{TargetID: targetID, Kind: "mentor_intro"})
	} else {
		introSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Contact", PrereqTextRU: "Контакт", Detail: "no living social contact available"}
	}
	specs = append(specs, introSpec)

	// 3b. Online Dating Profile & Filters [D] + Toggle + Subscription Boost.
	datingSub := fmt.Sprintf("%s · %s · %d/%d", soc.DatingProfile.PlatformText, soc.DatingProfile.IntentText, soc.DatingProfile.ActiveMatchCount, soc.DatingProfile.MaxMatchCount)
	specs = append(specs, ActionSpec{
		ID:       "people:dating_modal",
		Category: ActionCatPeople,
		Order:    32,
		Kind:     ActionKindIntent,
		Title:    pick("Online Dating Profile & Filters", "Анкета и фильтры онлайн-знакомств"),
		Subtitle: datingSub,
		Keywords: "dating app site profile match romance анкета знакомства дейтинг",
		Shortcut: "[D]",
		IntentID: "dating_profile",
		MinAge:   18,
	})
	togTitle := pick("Activate Online Dating Profile (4 Load)", "Включить анкету знакомств (4 нагр.)")
	if soc.DatingProfile.Active {
		togTitle = pick("Pause Online Dating Profile", "Поставить анкету на паузу")
	}
	specs = append(specs, ActionSpec{
		ID:       "people:dating_toggle",
		Category: ActionCatPeople,
		Order:    33,
		Kind:     ActionKindCommand,
		Title:    togTitle,
		Subtitle: datingSub,
		Keywords: "dating toggle profile active знакомства анкета",
		Command:  hubCmd(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle"}),
	})
	boostTitle := pick("Subscribe Dating Boost", "Подключить буст знакомств")
	if soc.DatingProfile.BoostActive {
		boostTitle = pick("Cancel Dating Boost Subscription", "Отменить подписку буста знакомств")
	} else if soc.DatingProfile.BoostFeeText != "" {
		boostTitle += " (" + soc.DatingProfile.BoostFeeText + pick("/mo", "/мес.") + ")"
	}
	specs = append(specs, ActionSpec{
		ID:       "people:dating_boost",
		Category: ActionCatPeople,
		Order:    34,
		Kind:     ActionKindCommand,
		Title:    boostTitle,
		Subtitle: pick("+45% match flow & verified screening filters", "+45% анкет и фильтры совместимости"),
		Keywords: "dating boost subscription filter буст подписка знакомства",
		Command:  hubCmd(CmdManageDatingProfile, ManageDatingProfilePayload{Action: "toggle_boost"}),
	})

	// 3c. Romance & Courtship actions for selected contact.
	romanceTargetID := targetID
	romanceTargetName := targetName
	romanceHints := []ContactActionHint(nil)
	if selRow != nil {
		romanceHints = selRow.AvailableActions
	}
	for idxH, ah := range romanceHints {
		if ah.CommandType == CmdMarry || ah.Kind == "break_up" || ah.Kind == "unmatch" {
			continue
		}
		specs = append(specs, ActionSpec{
			ID:       "people:romance_" + ah.Kind,
			Category: ActionCatPeople,
			Order:    35 + idxH,
			Kind:     ActionKindCommand,
			Title:    ah.Title,
			Subtitle: romanceTargetName,
			Keywords: "romance date exclusive cohabit propose chat video свидание пара предложение",
			Command:  &kernel.CommandEnvelope{Type: ah.CommandType, Payload: ah.Payload},
		})
	}
	_ = romanceTargetID

	// 3d. Household Finances [U] & Dispute Resolution [R].
	finTitle := e.RenderTextRef(lang, kernel.NewTextRef("ui.finance.title", nil))
	specs = append(specs, ActionSpec{
		ID:       "people:household_finance",
		Category: ActionCatPeople,
		Order:    36,
		Kind:     ActionKindIntent,
		Title:    finTitle,
		Subtitle: soc.HouseholdFinanceModeText,
		Keywords: "household finance budget split joint pool dependent семейный бюджет",
		Shortcut: "[U]",
		IntentID: "household_finance",
		MinAge:   18,
	})

	dispTitle := e.RenderTextRef(lang, kernel.NewTextRef("ui.dispute.title", nil))
	dispSpec := ActionSpec{
		ID:       "people:resolve_dispute",
		Category: ActionCatPeople,
		Order:    37,
		Kind:     ActionKindIntent,
		Title:    dispTitle,
		Subtitle: pick("Resolve partner conflicts & counseling", "Урегулировать конфликт и психотерапия"),
		Keywords: "dispute conflict reconcile counseling apology конфликт ссора перемирие",
		Shortcut: "[R]",
		IntentID: "resolve_dispute",
		MinAge:   18,
	}
	if len(soc.ActiveDisputes) == 0 {
		dispSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "No active dispute",
			PrereqTextRU: "Нет споров",
			Detail:       "no_active_dispute",
		}
	}
	specs = append(specs, dispSpec)

	contraTitle := e.RenderTextRef(lang, kernel.NewTextRef("ui.contraception.title", nil))
	specs = append(specs, ActionSpec{
		ID:       "people:contraception",
		Category: ActionCatPeople,
		Order:    38,
		Kind:     ActionKindIntent,
		Title:    contraTitle,
		Subtitle: soc.ContraceptionText,
		Keywords: "contraception birth control larc condom pill контрацепция защита",
		Shortcut: "[K]",
		IntentID: "contraception",
		MinAge:   18,
	})

	circlesTitle := e.RenderTextRef(lang, kernel.NewTextRef("ui.social_circles.title", nil))
	specs = append(specs, ActionSpec{
		ID:       "people:social_circles",
		Category: ActionCatPeople,
		Order:    35,
		Kind:     ActionKindIntent,
		Title:    circlesTitle,
		Subtitle: fmt.Sprintf("%d %s · VIP %d/%d", soc.CircleBW+soc.VIPPinBW, pick("Load", "нагр."), soc.VIPPinCount, modern.MaxVIPPins),
		Keywords: "social circles bandwidth vip pin priority круги общения приоритеты",
		Shortcut: "[O]",
		IntentID: "social_circles",
		MinAge:   18,
	})

	idOv := e.QueryIdentityOverview(lang)
	idSub := idOv.BeliefSummary
	if idOv.HeritageInline != "" {
		idSub = idOv.HeritageInline + " · " + idSub
	}
	specs = append(specs, ActionSpec{
		ID:       "life:identity_beliefs",
		Category: ActionCatPeople,
		Order:    36,
		Kind:     ActionKindIntent,
		Title:    pick("Identity & Beliefs", "Идентичность и убеждения"),
		Subtitle: idSub,
		Keywords: "identity heritage religion belief faith transition discreet civil union gender sex orientation гендер пол ориентация транс переход идентичность наследие религия убеждения закон",
		IntentID: "identity_beliefs",
	})
	nameSub := idOv.FullNameEN
	if ru && idOv.FullNameRU != "" {
		nameSub = idOv.FullNameRU
	}
	specs = append(specs, ActionSpec{
		ID:       "life:change_name",
		Category: ActionCatPeople,
		Order:    36,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.change_name", nil)),
		Subtitle: nameSub,
		Keywords: "rename change legal name identity имя сменить переименовать фио паспорт",
		IntentID: "change_name",
		MinAge:   18,
	})

	fpOv := e.QueryFamilyPlanOverview(lang)
	specs = append(specs, ActionSpec{
		ID:       "people:family_planning",
		Category: ActionCatPeople,
		Order:    37,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.family_plan.title", nil)),
		Subtitle: fpOv.StatusSummaryText,
		Keywords: "family planning ttc fertility pregnancy prenatal ivf surrogacy adoption parental leave планирование семьи зачатие беременность эко усыновление декрет",
		Shortcut: "[H]",
		IntentID: "family_planning",
		MinAge:   18,
	})
	if fpOv.OnParentalLeave {
		specs = append(specs, ActionSpec{
			ID:       "people:end_parental_leave",
			Category: ActionCatPeople,
			Order:    38,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.end_parental_leave_early", nil)),
			Subtitle: fmt.Sprintf("%s · %d%%", FormatHumanDuration(fpOv.ParentalLeaveMonthsLeft, lang), fpOv.ParentalLeavePayPct),
			Keywords: "parental leave return work декрет работа отпуск",
			Command:  hubCmd(CmdEndParentalLeaveEarly, EndParentalLeaveEarlyPayload{}),
		})
	}
	if idOv.HostLaw.CanCivilUnion && idOv.HostLaw.CivilUnionTargetID != 0 {
		specs = append(specs, ActionSpec{
			ID:       "people:enter_civil_union",
			Category: ActionCatPeople,
			Order:    41,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.enter_civil_union", nil)),
			Subtitle: idOv.HostLaw.CivilUnionTargetName,
			Keywords: "civil union partnership гражданский союз партнёрство",
			Command:  hubCmd(CmdEnterCivilUnion, EnterCivilUnionPayload{TargetID: idOv.HostLaw.CivilUnionTargetID}),
		})
	}
	if idOv.HostLaw.CanDiscreetToggle && idOv.HostLaw.DiscreetTargetID != 0 {
		specs = append(specs, ActionSpec{
			ID:       "people:toggle_discreet_mode",
			Category: ActionCatPeople,
			Order:    42,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.toggle_discreet_mode", nil)),
			Subtitle: idOv.HostLaw.DiscreetTargetName,
			Keywords: "discreet privacy safety приватный режим",
			Command:  hubCmd(CmdToggleDiscreetMode, ToggleDiscreetModePayload{TargetID: idOv.HostLaw.DiscreetTargetID}),
		})
	}
	if idOv.CanChurchTaxOptOut {
		specs = append(specs, ActionSpec{
			ID:       "people:church_tax_opt_out",
			Category: ActionCatPeople,
			Order:    43,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.church_tax_opt_out", nil)),
			Subtitle: idOv.ChurchTaxNotice,
			Keywords: "church tax opt out kirchenaustritt церковный налог отказ",
			Command:  hubCmd(CmdChurchTaxOptOut, struct{}{}),
		})
	}
	// PT-36: Expose change_belief (change / renounce religion or secular stance) in Actions Hub.
	{
		beliefMode := "disaffiliate"
		if idOv.ReligionID == string(modern.ReligionUnaffiliated) || idOv.ReligionID == "" {
			beliefMode = "deepen_practice"
		}
		specs = append(specs, ActionSpec{
			ID:       "people:change_belief",
			Category: ActionCatPeople,
			Order:    44,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.change_belief", nil)),
			Subtitle: idOv.BeliefSummary,
			Keywords: "religion belief faith secular atheist renounce convert",
			Command:  hubCmd(CmdChangeBelief, ChangeBeliefPayload{Mode: beliefMode}),
		})
	}

	if engagedID != 0 && !engagedHasPrenup {
		specs = append(specs, ActionSpec{
			ID:       "people:draft_prenup",
			Category: ActionCatPeople,
			Order:    39,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.draft_prenup", nil)),
			Subtitle: engagedName,
			Keywords: "prenup prenuptial contract marriage брачный договор",
			Command:  hubCmd(CmdDraftPrenup, DraftPrenupPayload{TargetID: engagedID}),
		})
	}

	// 4. Marry [M] (Strictly requires engaged/long-term partner; never spawns stranger!)
	marrySub := pick("Requires engaged or long-term close partner", "Нужна помолвка или близкий партнёр")
	if marryTargetName != "" {
		marrySub = marryTargetName + " · " + pick("Shared household & family milestones", "Создание семьи и совместный быт")
	}
	marrySpec := ActionSpec{
		ID:       "people:marry",
		Category: ActionCatPeople,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Get Married", "Вступить в брак"),
		Subtitle: marrySub,
		Keywords: "marry marriage spouse partner wedding брак свадьба супруг",
		Shortcut: "[M]",
	}
	if marryTargetID != 0 {
		marrySpec.Command = hubCmd(CmdMarry, MarryPayload{TargetID: marryTargetID})
	} else {
		marrySpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Engagement",
			PrereqTextRU: "Помолвка",
			Detail:       "marry_requires_engagement",
		}
	}
	specs = append(specs, marrySpec)

	weddingPlanSpec := ActionSpec{
		ID:       "people:wedding_planner",
		Category: ActionCatPeople,
		Order:    42,
		Kind:     ActionKindIntent,
		Title:    pick("Wedding Ceremony & Honeymoon Planner", "Планировщик свадьбы и медового месяца"),
		Subtitle: pick("Choose Courthouse, Modest or Lavish tier & honeymoon destination", "Выбор формата церемонии (ЗАГС, скромная, пышная) и медового месяца"),
		Keywords: "wedding planner ceremony honeymoon tier свадьба церемония медовый месяц",
		IntentID: "open_wedding_modal",
		MinAge:   18,
	}
	if marryTargetID == 0 {
		weddingPlanSpec.OverrideBlocked = marrySpec.OverrideBlocked
	}
	specs = append(specs, weddingPlanSpec)

	if spouseID != 0 && spouseStage != modern.StageSeparated {
		specs = append(specs, ActionSpec{
			ID:       "people:separate",
			Category: ActionCatPeople,
			Order:    48,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.romance_kind.separate", nil)),
			Subtitle: spouseName,
			Keywords: "separate separation spouse пауза расставание",
			Command:  hubCmd(CmdSeparate, SeparatePayload{SpouseID: spouseID}),
		})
	}

	// 5. Divorce
	divSub := pick("Marital asset & alimony division", "Раздел совместных активов и алименты")
	if soc.MaritalPropText != "" && soc.DivorceAccessText != "" {
		divSub = soc.MaritalPropText + " · " + soc.DivorceAccessText
	}
	if spouseName != "" {
		divSub = spouseName + " · " + divSub
	}
	specs = append(specs, ActionSpec{
		ID:       "people:divorce",
		Category: ActionCatPeople,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("File for Divorce", "Подать на развод"),
		Subtitle: divSub,
		Keywords: "divorce split spouse annulment развод брак аннулирование",
		Command:  hubCmd(CmdDivorce, DivorcePayload{SpouseID: spouseID}),
	})

	// 6. Try to Conceive (Natural TTC)
	specs = append(specs, ActionSpec{
		ID:       "people:have_child",
		Category: ActionCatPeople,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Try to Conceive (Natural TTC)", "Планировать зачатие (Естественно)"),
		Subtitle: pick("Ages 18-58 · Age-calibrated monthly odds · unlocks 9m pregnancy", "18-58 лет · Возрастные ежемесячные шансы · 9 мес. беременность"),
		Keywords: "child baby ttc conceive family parent heir ребёнок зачатие семья дети",
		Command:  hubCmd(CmdHaveChild, HaveChildPayload{}),
	})

	// 7. Child Schooling Plan
	nextPlan := modern.ChildSchoolTutored
	switch minorChildPlan {
	case modern.ChildSchoolTutored:
		nextPlan = modern.ChildSchoolPrivate
	case modern.ChildSchoolPrivate:
		nextPlan = modern.ChildSchoolPublic
	}
	nextPlanText := e.RenderTextRef(lang, kernel.NewTextRef("modern.child_school."+nextPlan, nil))
	childSpec := ActionSpec{
		ID:       "people:child_school",
		Category: ActionCatPeople,
		Order:    70,
		Kind:     ActionKindCommand,
		Title:    pick("Set Child Schooling -> "+nextPlanText, "Школа ребёнка -> "+nextPlanText),
		Subtitle: minorChildName,
		Keywords: "child school private tutored education ребёнок школа обучение",
	}
	if minorChildID != 0 {
		childSpec.Command = hubCmd(CmdSetChildSchool, SetChildSchoolPayload{ChildID: minorChildID, Plan: nextPlan})
	} else {
		childSpec.Subtitle = pick("Requires a minor child (< 18)", "Требуется несовершеннолетний ребёнок (< 18)")
		childSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Minor child",
			PrereqTextRU: "Ребёнок",
			Detail:       "requires a minor child (< 18)",
		}
	}
	specs = append(specs, childSpec)

	// 7a-v130. Active Parenting Hub (supports ALL minor children, focuses, extras & mentoring).
	parentingSpec := ActionSpec{
		ID:       "people:parenting_hub",
		Category: ActionCatPeople,
		Order:    71,
		Kind:     ActionKindIntent,
		IntentID: "parenting",
		Title:    pick("Active Parenting & Children Hub", "Воспитание и развитие детей"),
		Subtitle: pick("Per-child schooling, developmental focus, clubs & mentoring", "Школа, уклон развития, кружки и наставничество для каждого ребёнка"),
		Keywords: "parenting children school focus extracurricular mentor воспитание дети школа кружки наставничество",
		MinAge:   18,
	}
	if minorChildID == 0 {
		parentingSpec.OverrideBlocked = &ActionBlockedError{
			Status: wire.ActionStatusPrereq, PrereqTextEN: "Minor child", PrereqTextRU: "Ребёнок",
			Detail: "requires a minor child (< 18)",
		}
	}
	specs = append(specs, parentingSpec)

	// 7b. Childcare Tier Arrangement (v0.10.2)
	chCare := e.QueryCharacter(lang)
	nextCare := modern.ChildCareDaycare
	switch chCare.ChildCareTier {
	case modern.ChildCareDaycare:
		nextCare = modern.ChildCareNanny
	case modern.ChildCareNanny:
		nextCare = modern.ChildCareFamily
	}
	nextCareText := e.RenderTextRef(lang, kernel.NewTextRef("modern.childcare."+nextCare, nil))
	careSpec := ActionSpec{
		ID:       "people:child_care",
		Category: ActionCatPeople,
		Order:    75,
		Kind:     ActionKindCommand,
		Title:    pick("Childcare -> "+nextCareText, "Уход за детьми -> "+nextCareText),
		Subtitle: pick("Current: "+chCare.ChildCareTierText, "Текущий: "+chCare.ChildCareTierText),
		Keywords: "childcare daycare nanny family kids уход дети няня детский сад",
	}
	if minorChildID != 0 {
		careSpec.Command = hubCmd(CmdSetChildCare, SetChildCarePayload{Tier: nextCare})
	} else {
		careSpec.Subtitle = pick("Requires a minor child (< 18)", "Требуется несовершеннолетний ребёнок (< 18)")
		careSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Minor child",
			PrereqTextRU: "Ребёнок",
			Detail:       "requires at least one living minor child (< 18)",
		}
	}
	specs = append(specs, careSpec)

	hasEligibleParent := false
	hasLivingSibling := false
	if e.State != nil && e.State.ActiveActorID != 0 {
		var actorPC modern.PersonComponent
		if actorEnt := e.State.Entities.Get(e.State.ActiveActorID); actorEnt != nil {
			actorPC, _, _ = kernel.GetComponent[modern.PersonComponent](actorEnt, e.Components, modern.CompPerson)
		}
		for _, edge := range e.State.Graph.Outgoing(e.State.ActiveActorID, kernel.RelParent) {
			if modern.IsEstrangedEdge(edge) {
				continue
			}
			if pEnt := e.State.Entities.Get(edge.OtherEnd(e.State.ActiveActorID)); pEnt != nil && pEnt.Alive {
				ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
				phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, e.Components, modern.CompHealth)
				if okP && modern.IsParentElderCareEligible(ppc, phc, modern.GetParentCareMode(actorPC, pEnt.ID)) {
					hasEligibleParent = true
					break
				}
			}
		}
		for _, edge := range e.State.Graph.Outgoing(e.State.ActiveActorID, kernel.RelSibling) {
			if sEnt := e.State.Entities.Get(edge.OtherEnd(e.State.ActiveActorID)); sEnt != nil && sEnt.Alive {
				hasLivingSibling = true
				break
			}
		}
	}
	nextParentCare := modern.ParentCareHandsOn
	switch chCare.ParentCareMode {
	case modern.ParentCareHandsOn:
		if hasLivingSibling {
			nextParentCare = modern.ParentCareSiblingSplit
		} else {
			nextParentCare = modern.ParentCareInHomeAide
		}
	case modern.ParentCareSiblingSplit:
		nextParentCare = modern.ParentCareInHomeAide
	case modern.ParentCareInHomeAide:
		nextParentCare = modern.ParentCareFacility
	case modern.ParentCareFacility:
		nextParentCare = modern.ParentCareNone
	}
	nextParentText := e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+nextParentCare, nil))
	parentCareSpec := ActionSpec{
		ID:       "people:parent_care",
		Category: ActionCatPeople,
		Order:    77,
		Kind:     ActionKindCommand,
		Title:    pick("Aging Parent Care -> "+nextParentText, "Уход за родителями -> "+nextParentText),
		Subtitle: pick("Current: "+chCare.ParentCareText, "Текущий: "+chCare.ParentCareText),
		Keywords: "parent care elderly sandwich caregiving facility уход родители пожилые пансионат",
		Command:  hubCmd(CmdSetParentCare, SetParentCarePayload{Mode: nextParentCare}),
		MinAge:   18,
	}
	if !hasEligibleParent {
		parentCareSpec.Subtitle = pick("Requires an aging parent (65+ or care need)", "Требуется пожилой родитель (65+ или потребность в уходе)")
		parentCareSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			Code:         "modern.err.parent_not_elder_eligible",
			PrereqTextEN: "Aging parent (65+)",
			PrereqTextRU: "Пожилой родитель (65+)",
			Detail:       "parent_not_elder_eligible",
		}
	}
	specs = append(specs, parentCareSpec)

	// 7c-v130. Elder Care & Senior Autonomy Hub (per-parent care + Age 65+ self care & reciprocal offers).
	elderSpec := ActionSpec{
		ID:       "people:elder_care_hub",
		Category: ActionCatPeople,
		Order:    78,
		Kind:     ActionKindIntent,
		IntentID: "elder_care",
		Title:    pick("Elder Care & Senior Autonomy", "Уход за старшими и зрелые годы"),
		Subtitle: pick("Per-parent caregiving, mobility/cognitive autonomy & family support", "Уход за каждым родителем, автономия 65+ и помощь детей"),
		Keywords: "elder care parents senior autonomy aide assisted living уход пожилые родители сиделка пансионат",
		MinAge:   18,
	}
	if !hasEligibleParent && chCare.AgeYears < 65 {
		elderSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			Code:         "modern.err.parent_not_elder_eligible",
			PrereqTextEN: "Aging parent (65+) or Age 65+",
			PrereqTextRU: "Пожилой родитель (65+) или возраст 65+",
			Detail:       "parent_not_elder_eligible",
		}
	}
	specs = append(specs, elderSpec)

	// 7b. Family Tree & 3-Generation Dynasty Lineage (v0.21.2)
	ftView := e.QueryFamilyTree(lang)
	ftSub := fmt.Sprintf("Gen %d · %d living kin", ftView.DynastyGeneration, ftView.LivingCount)
	if ru {
		ftSub = fmt.Sprintf("Пок. %d · живых в роду: %d", ftView.DynastyGeneration, ftView.LivingCount)
	}
	specs = append(specs, ActionSpec{
		ID:       "people:family_tree",
		Category: ActionCatPeople,
		Order:    76,
		Kind:     ActionKindIntent,
		Title:    pick("Family Tree & Dynasty Lineage", "Семейное древо и династия"),
		Subtitle: ftSub,
		Keywords: "family tree dynasty genealogy ancestors lineage heirlooms grandchildren древо династия предки реликвии внуки",
		Shortcut: "[Y]",
		IntentID: "open_family_tree",
		MinAge:   0,
	})

	// 8. Wills, Estate, Guardianship & Term Life (v0.13.3)
	estOv := e.QueryEstateOverview(lang)
	estSub := fmt.Sprintf("%s · %s", estOv.WillPresetLabel, estOv.HeirshipLabel)
	if estOv.TermLifeActive {
		estSub = fmt.Sprintf("%s · %s %s", estOv.WillPresetLabel, e.RenderTextRef(lang, kernel.NewTextRef("modern.delta.term_life", nil)), e.FormatDisplayMoney(estOv.TermLifeFaceLocal, estOv.Currency))
	}
	specs = append(specs, ActionSpec{
		ID:       "people:estate_wills",
		Category: ActionCatPeople,
		Order:    78,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.actions.item.estate_wills", nil)),
		Subtitle: estSub,
		Keywords: "will estate testament forced heirship guardian custody term life insurance завещание наследство опекун опека страховка",
		Shortcut: "[B]",
		IntentID: "estate_wills",
		MinAge:   18,
	})

	// 9. Diaspora Remittances & Family Reunification (v1.4.0)
	specs = append(specs, ActionSpec{
		ID:       "people:remittances",
		Category: ActionCatPeople,
		Order:    79,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.tui.action.remittances.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.tui.action.remittances.desc", nil)),
		Keywords: "remittance diaspora transfer family reunification visa sponsor перевод диаспора воссоединение виза",
		IntentID: "open_remittance",
		MinAge:   18,
	})

	// 9b. Family Office (SFO / 2-20 MFO) (v1.4.0)
	specs = append(specs, ActionSpec{
		ID:       "finance:family_office",
		Category: ActionCatBusinessMoney,
		Order:    79,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.tui.action.family_office.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.tui.action.family_office.desc", nil)),
		Keywords: "family office sfo mfo carried interest lp capital wealth семейный офис капитал фонд",
		IntentID: "open_family_office",
		MinAge:   18,
	})

	// 10. Pass to Heir (55+)
	heirSpec := ActionSpec{
		ID:       "people:pass_to_heir",
		Category: ActionCatPeople,
		Order:    80,
		Kind:     ActionKindCommand,
		Title:    pick("Pass Dynasty to Heir (Age 55+)", "Передать династию наследнику (55+)"),
		Subtitle: heirName,
		Keywords: "pass heir succession legacy dynasty inheritance наследник династия",
		Command:  hubCmd(CmdPassToHeir, PassToHeirPayload{HeirID: heirID}),
	}
	specs = append(specs, heirSpec)

	return specs
}

func provideHousingCreditActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	items := e.QueryItems(lang)
	quote := items.HomeQuote

	var specs []ActionSpec

	// 1. On-Demand Buy Home with Mortgage (20% down).
	mortSpec := ActionSpec{
		ID:       "housing:buy_home_mortgage",
		Category: ActionCatHousingCredit,
		Order:    10,
		Kind:     ActionKindCommand,
		Title:    pick("Buy Home with Mortgage (20% Down)", "Купить жильё в ипотеку (взнос 20%)"),
		Keywords: "buy home house apartment mortgage property real estate купить жильё квартира дом ипотека недвижимость",
	}
	if quote != nil && len(quote.Presets) > 0 {
		p0 := quote.Presets[0]
		mortSpec.Subtitle = fmt.Sprintf("%s · %s (%s · %s %s)",
			quote.CityName, quote.PurchasePriceText, quote.FloorAreaText,
			pick("down", "взнос"), p0.DownPaymentText)
		mortSpec.Command = hubCmd(CmdTakeMortgage, TakeMortgagePayload{
			CityID:        quote.CityID,
			PurchasePrice: quote.PurchasePriceLocal,
			DownPayment:   p0.DownPaymentLocal,
			IsPrimary:     quote.DefaultIsPrimary,
		})
	} else {
		mortSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "no residential market quote available"}
	}
	specs = append(specs, mortSpec)

	// 1b. Change Housing / Lease & Tier Modal ([H]).
	ch := e.QueryCharacter(lang)
	specs = append(specs, ActionSpec{
		ID:       "housing:open_housing_modal",
		Category: ActionCatHousingCredit,
		Order:    12,
		Kind:     ActionKindIntent,
		Title:    pick("Change Housing & Residential Lease", "Сменить жильё или аренду (5 классов)"),
		Subtitle: fmt.Sprintf("%s · %s", ch.HousingModeText, ch.HousingTierText),
		Keywords: "housing rent studio apartment penthouse roommates parents жильё аренда съём квартира",
		Shortcut: "[H]",
		IntentID: "open_housing_modal",
		MinAge:   18,
	})

	// 1c. Credit Line, Auto Loans & Mortgage Refinancing Modal ([C]).
	clSub := pick("Draw credit line, prepay loans or refinance mortgages", "Кредитная линия, досрочное погашение и рефинансирование")
	if ch.CreditLineLimitLocal > 0 {
		clSub = fmt.Sprintf("%s: %s / %s", pick("Credit Line", "Кредитная линия"),
			e.FormatDisplayMoney(ch.CreditLineUsedLocal, items.CashCurrency),
			e.FormatDisplayMoney(ch.CreditLineLimitLocal, items.CashCurrency))
	}
	specs = append(specs, ActionSpec{
		ID:       "housing:open_credit_modal",
		Category: ActionCatHousingCredit,
		Order:    15,
		Kind:     ActionKindIntent,
		Title:    pick("Credit Line, Refinancing & Active Loans", "Кредитная линия, рефинансирование и долги"),
		Subtitle: clSub,
		Keywords: "credit line refinance prepay loan auto debt кредит линия рефинансирование долг",
		Shortcut: "[C]",
		IntentID: "open_credit_modal",
		MinAge:   18,
	})

	// 2. Configure Home & Commercial Mortgage Modal (Residential 5 tiers / CRE / Cash / Fixed vs ARM).
	cfgSub := pick("Compare 20% / 30% / 50% down & Primary vs Rental", "Выбор взноса 20% / 30% / 50% и типа владения")
	if quote != nil {
		cfgSub = fmt.Sprintf("%s · %s · %.1f%% %s", quote.CityName, quote.PurchasePriceText, quote.AnnualRate*100, pick("APR", "годовых"))
	}
	specs = append(specs, ActionSpec{
		ID:       "housing:open_mortgage_picker",
		Category: ActionCatHousingCredit,
		Order:    20,
		Kind:     ActionKindIntent,
		Title:    pick("Configure Home Mortgage (20%/30%/50%)", "Калькулятор ипотеки (20%/30%/50%)"),
		Subtitle: cfgSub,
		Keywords: "mortgage calculator home buy rental primary ипотека жильё квартира калькулятор",
		Shortcut: "[M]",
		IntentID: "open_mortgage_modal",
		MinAge:   18,
	})

	// 3. Toggle Property Primary/Rental.
	var propRow *PropertyRow
	for i := range items.OwnedProperties {
		if ctx.SelectedPropertyID != 0 && items.OwnedProperties[i].EntityID == ctx.SelectedPropertyID {
			propRow = &items.OwnedProperties[i]
			break
		}
	}
	if propRow == nil && len(items.OwnedProperties) > 0 {
		propRow = &items.OwnedProperties[0]
	}
	togglePropSpec := ActionSpec{
		ID:       "housing:toggle_property",
		Category: ActionCatHousingCredit,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Switch Property Primary / Rental", "Переключить статус жилья (Основное / Аренда)"),
		Keywords: "property rental primary home lease недвижимость аренда жильё",
		Shortcut: "[R]",
	}
	if propRow != nil {
		togglePropSpec.Subtitle = fmt.Sprintf("%s · %s", propRow.Name, propRow.ValueText)
		togglePropSpec.Command = hubCmd(CmdTogglePropertyRental, TogglePropertyRentalPayload{
			PropertyID:      propRow.EntityID,
			IsPrimary:       !propRow.IsPrimary,
			ManagedByAgency: propRow.IsPrimary,
		})
	} else {
		togglePropSpec.Subtitle = pick("Own a property first", "Сначала приобретите недвижимость")
		togglePropSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Property",
			PrereqTextRU: "Жильё",
			Detail:       "no owned property to toggle",
		}
	}
	specs = append(specs, togglePropSpec)

	// 4. Open Items & Shop [5].
	specs = append(specs, ActionSpec{
		ID:       "housing:open_shop",
		Category: ActionCatHousingCredit,
		Order:    40,
		Kind:     ActionKindIntent,
		Title:    pick("Open Items, Shop & Real Estate", "Открыть магазин, вещи и недвижимость"),
		Subtitle: pick(fmt.Sprintf("%d catalog items · %d properties", len(items.Catalog), len(items.OwnedProperties)),
			fmt.Sprintf("Товаров: %d · объектов жилья: %d", len(items.Catalog), len(items.OwnedProperties))),
		Keywords: "shop store items gear buy real estate магазин вещи покупки недвижимость",
		IntentID: "open_items_shop",
	})

	// 5. Buy Selected Shop Item.
	var selCat *CatalogItemRow
	for i := range items.Catalog {
		if ctx.SelectedItemDefID != "" && items.Catalog[i].DefID == ctx.SelectedItemDefID {
			selCat = &items.Catalog[i]
			break
		}
	}
	if selCat == nil {
		for i := range items.Catalog {
			if !items.Catalog[i].AlreadyOwned && !items.Catalog[i].EligibilityBlocked {
				selCat = &items.Catalog[i]
				break
			}
		}
	}
	if selCat == nil && len(items.Catalog) > 0 {
		selCat = &items.Catalog[0]
	}
	if selCat != nil {
		specs = append(specs, ActionSpec{
			ID:       "housing:buy_item",
			Category: ActionCatHousingCredit,
			Order:    50,
			Kind:     ActionKindCommand,
			Title:    pick("Buy Item: "+selCat.Name, "Купить: "+selCat.Name),
			Subtitle: selCat.PriceText,
			Keywords: "buy item gear laptop phone car купить товар вещь",
			Command:  hubCmd(CmdBuyItem, BuyItemPayload{ItemDefID: selCat.DefID}),
		})
	}

	// 6. Sell Owned Item (skip designated family heirlooms).
	var sellItem *OwnedItemRow
	for i := range items.OwnedItems {
		if items.OwnedItems[i].IsHeirloom {
			continue
		}
		if e.Bundle != nil {
			if def, ok := e.Bundle.Items[items.OwnedItems[i].DefID]; ok && def.Liquidity <= 0 {
				continue
			}
		}
		sellItem = &items.OwnedItems[i]
		break
	}
	sellSpec := ActionSpec{
		ID:       "housing:sell_item",
		Category: ActionCatHousingCredit,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Sell Owned Gear", "Продать имеющуюся вещь"),
		Keywords: "sell item gear cash продать вещь предмет",
	}
	if sellItem != nil {
		sellSpec.Title = pick("Sell Item: "+sellItem.Name, "Продать: "+sellItem.Name)
		if sellItem.ResaleText != "" {
			sellSpec.Subtitle = pick("Resale ", "Выкуп ") + sellItem.ResaleText
		} else {
			sellSpec.Subtitle = sellItem.PriceText
		}
		sellSpec.Command = hubCmd(CmdSellItem, SellItemPayload{ItemID: sellItem.EntityID})
	} else {
		sellSpec.Subtitle = pick("No resellable gear owned", "Нет вещей для продажи")
		sellSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Item",
			PrereqTextRU: "Вещь",
			Detail:       "no resellable owned gear",
		}
	}
	specs = append(specs, sellSpec)

	// 6b. Designate / Unmark Family Heirloom [D].
	var heirloomTarget *OwnedItemRow
	for i := range items.OwnedItems {
		if ctx.SelectedOwnedItemID != 0 && items.OwnedItems[i].EntityID == ctx.SelectedOwnedItemID {
			heirloomTarget = &items.OwnedItems[i]
			break
		}
	}
	if heirloomTarget == nil && len(items.OwnedItems) > 0 {
		heirloomTarget = &items.OwnedItems[0]
	}
	heirloomSpec := ActionSpec{
		ID:       "housing:toggle_heirloom",
		Category: ActionCatHousingCredit,
		Order:    62,
		Kind:     ActionKindCommand,
		Title:    pick("Designate / Unmark Family Heirloom", "Статус семейной реликвии"),
		Keywords: "heirloom family legacy dynasty relic protect реликвия семья династия",
		Shortcut: "[D]",
	}
	if heirloomTarget != nil {
		if heirloomTarget.IsHeirloom {
			heirloomSpec.Title = pick("Unmark Heirloom: "+heirloomTarget.Name, "Снять статус реликвии: "+heirloomTarget.Name)
			heirloomSpec.Subtitle = pick(
				fmt.Sprintf("Gen %d heirloom (protected from sale)", max(heirloomTarget.HeirloomGenCount, 1)),
				fmt.Sprintf("Реликвия (Пок. %d) — защита от продажи", max(heirloomTarget.HeirloomGenCount, 1)),
			)
		} else {
			heirloomSpec.Title = pick("Designate Heirloom: "+heirloomTarget.Name, "Сделать реликвией: "+heirloomTarget.Name)
			heirloomSpec.Subtitle = pick("Protect from sale & pass down (+8%/gen resale & prestige)", "Защита от продажи и передача потомкам (+8% за пок.)")
		}
		heirloomSpec.Command = hubCmd(CmdDesignateHeirloom, DesignateHeirloomPayload{ItemEntityID: heirloomTarget.EntityID})
	} else {
		heirloomSpec.Subtitle = pick("Buy a store item first", "Сначала купите вещь в магазине")
		heirloomSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Owned item",
			PrereqTextRU: "Вещь в собственности",
			Detail:       "no owned store item",
		}
	}
	specs = append(specs, heirloomSpec)

	// 5. Survival, Welfare & Bankruptcy actions (instant, 0 BW).
	specs = append(specs,
		ActionSpec{
			ID:       "survival:apply_welfare_ui",
			Category: ActionCatHousingCredit,
			Order:    70,
			Kind:     ActionKindCommand,
			Title:    pick("Claim Unemployment Insurance", "Подать на пособие по безработице"),
			Subtitle: pick("Statutory income replacement after recent involuntary layoff", "Компенсация дохода после вынужденного увольнения"),
			Keywords: "welfare unemployment benefit ui пособие безработица выплата",
			MinAge:   18,
			Command:  hubCmd(CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment}),
		},
		ActionSpec{
			ID:       "survival:apply_welfare_aid",
			Category: ActionCatHousingCredit,
			Order:    72,
			Kind:     ActionKindCommand,
			Title:    pick("Apply for Social Assistance", "Оформить социальную помощь"),
			Subtitle: pick("Means-tested public subsistence stipend", "Базовое адресное пособие при низком доходе"),
			Keywords: "welfare social aid assistance subsistence соцпомощь пособие проживание",
			MinAge:   18,
			Command:  hubCmd(CmdApplyWelfare, ApplyWelfarePayload{Program: modern.WelfareProgramBasicAid}),
		},
		ActionSpec{
			ID:       "survival:day_labor",
			Category: ActionCatHousingCredit,
			Order:    74,
			Kind:     ActionKindCommand,
			Title:    pick("Work Temporary Day Labor Shift", "Выйти на подработку (подёнщина)"),
			Subtitle: pick("Immediate cash shift (+cash, +stress, slight health wear)", "Быстрая смена за наличные (+доход, +стресс, -здоровье)"),
			Keywords: "day labor gig survival emergency cash подработка смена наличные выживание",
			MinAge:   18,
			Command:  hubCmd(CmdDayLabor, DayLaborPayload{}),
		},
		ActionSpec{
			ID:       "survival:request_family_shelter",
			Category: ActionCatHousingCredit,
			Order:    76,
			Kind:     ActionKindCommand,
			Title:    pick("Request Emergency Shelter with Parents", "Переехать к родителям в кризис"),
			Subtitle: pick("Exit emergency shelter to local parental household", "Выход из ЧП-жилья к проживающим рядом родителям"),
			Keywords: "family shelter parents emergency housing родители приют жильё",
			MinAge:   18,
			Command:  hubCmd(CmdRequestFamilyShelter, RequestFamilyShelterPayload{}),
		},
		ActionSpec{
			ID:       "survival:file_bankruptcy",
			Category: ActionCatHousingCredit,
			Order:    78,
			Kind:     ActionKindCommand,
			Title:    pick("File Personal Bankruptcy", "Объявить личное банкротство"),
			Subtitle: pick("Liquidate non-exempt assets & discharge unsecured debt/arrears", "Ликвидация активов и списание необеспеченных долгов"),
			Keywords: "bankruptcy insolvency debt discharge банкротство долг списание",
			MinAge:   18,
			Command:  hubCmd(CmdFileBankruptcy, FileBankruptcyPayload{}),
		},
		ActionSpec{
			ID:       "housing:start_self_build",
			Category: ActionCatHousingCredit,
			Order:    80,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.start_self_build.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.start_self_build.sub", nil)),
			Keywords: "self build rural house plot mortgage free stage",
			MinAge:   18,
			Command:  hubCmd(CmdStartSelfBuild, StartSelfBuildPayload{}),
		},
		ActionSpec{
			ID:       "housing:advance_self_build_stage",
			Category: ActionCatHousingCredit,
			Order:    82,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.advance_self_build_stage.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.advance_self_build_stage.sub", nil)),
			Keywords: "self build stage shell roof interior home",
			MinAge:   18,
			Command:  hubCmd(CmdAdvanceSelfBuildStage, AdvanceSelfBuildStagePayload{}),
		},
		ActionSpec{
			ID:       "housing:enter_shelter",
			Category: ActionCatHousingCredit,
			Order:    84,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_shelter.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.enter_shelter.sub", nil)),
			Keywords: "shelter homeless transitional emergency housing",
			MinAge:   18,
			Command:  hubCmd(CmdEnterShelter, EnterShelterPayload{TargetStage: modern.ShelterPublic}),
		},
		ActionSpec{
			ID:       "housing:set_commute_mode",
			Category: ActionCatHousingCredit,
			Order:    86,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_commute_mode.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.set_commute_mode.sub", nil)),
			Keywords: "commute walk transit car remote suburb downtown",
			MinAge:   18,
			Command:  hubCmd(CmdSetCommuteMode, SetCommuteModePayload{Mode: modern.CommuteTransit, Zone: modern.ZoneDowntown}),
		},
	)

	return specs
}

func provideBusinessMoneyActions(e *Engine, lang string, ctx ActionHubContext) []ActionSpec {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	ws := e.State
	bizList := e.QueryBusinesses(lang)
	mkts := e.QueryMarkets(lang, 0, 0)

	sectorID := ctx.SelectedSectorID
	if sectorID == "" {
		sectorID = "tech"
		if e.Bundle != nil {
			if _, ok := e.Bundle.Sectors[sectorID]; !ok {
				secs := e.Bundle.SectorList()
				if len(secs) > 0 {
					sectorID = secs[0].ID
				}
			}
		}
	}
	archID := modern.NormalizeBusinessArchetype(ctx.SelectedArchetype)
	if !modern.ArchetypeSupportsSector(archID, sectorID) {
		sectorID = modern.DefaultSectorForArchetype(archID)
	}
	secName := e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+sectorID, nil))
	var minSeed kernel.Amount = 100_000
	resCcy := kernel.ReserveCurrency
	if _, _, city, cc, err := e.activeActorContext(ws); err == nil {
		resCcy = cc.Currency
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		multBps := int64(20_000)
		if specArch, okA := modern.LookupBusinessArchetype(archID); okA && specArch.MinSeedMult > 0 {
			multBps = int64(math.Round(specArch.MinSeedMult * 10_000))
		}
		if s, errM := kernel.MulDiv(scaledWage, multBps, 10_000); errM == nil && s > 0 {
			minSeed = s
		}
	}

	var selBiz *BusinessRow
	for i := range bizList {
		if ctx.SelectedBusinessID != 0 && bizList[i].BusinessID == ctx.SelectedBusinessID {
			selBiz = &bizList[i]
			break
		}
	}
	if selBiz == nil && len(bizList) > 0 {
		selBiz = &bizList[0]
	}

	var selEq *EquityRow
	var ownedEq *EquityRow
	for i := range mkts.Equities {
		if ctx.SelectedMarketID != 0 && mkts.Equities[i].MarketID == ctx.SelectedMarketID {
			selEq = &mkts.Equities[i]
		}
		if mkts.Equities[i].OwnedMillis > 0 && ownedEq == nil {
			ownedEq = &mkts.Equities[i]
		}
	}
	if selEq == nil && len(mkts.Equities) > 0 {
		selEq = &mkts.Equities[0]
	}

	var selBond *BondRow
	var ownedBond *BondRow
	for i := range mkts.Bonds {
		if ctx.SelectedBondCountryID != 0 && mkts.Bonds[i].CountryID == ctx.SelectedBondCountryID {
			selBond = &mkts.Bonds[i]
		}
		if mkts.Bonds[i].OwnedPrincipal > 0 && ownedBond == nil {
			ownedBond = &mkts.Bonds[i]
		}
	}
	if selBond == nil && len(mkts.Bonds) > 0 {
		selBond = &mkts.Bonds[0]
	}

	var specs []ActionSpec

	// 1. Start Business (Self-Managed)
	specs = append(specs, ActionSpec{
		ID:       "biz:start_self",
		Category: ActionCatBusinessMoney,
		Order:    10,
		Kind:     ActionKindCommand,
		Title:    pick("Start Business ("+secName+" · Self-Run)", "Открыть бизнес ("+secName+" · Самому)"),
		Subtitle: pick("Min seed ", "Мин. капитал ") + e.FormatDisplayMoney(minSeed, resCcy),
		Keywords: "start business company startup venture private practice saas franchise открыть бизнес стартап практика",
		Command:  hubCmd(CmdStartBusiness, StartBusinessPayload{SectorID: sectorID, SeedCapital: minSeed, HireManager: false, Archetype: archID}),
	})

	// 2. Start Business with Manager
	specs = append(specs, ActionSpec{
		ID:       "biz:start_gm",
		Category: ActionCatBusinessMoney,
		Order:    20,
		Kind:     ActionKindCommand,
		Title:    pick("Start Business ("+secName+" · With Manager)", "Открыть бизнес ("+secName+" · С директором)"),
		Subtitle: pick("Zero personal bandwidth cost", "Не тратит личную нагрузку"),
		Keywords: "start business manager delegated venture бизнес директор",
		Command:  hubCmd(CmdStartBusiness, StartBusinessPayload{SectorID: sectorID, SeedCapital: minSeed, HireManager: true, Archetype: archID}),
	})

	// 3. Deep-Tech Patent Spinout (v0.9.0)
	specs = append(specs, ActionSpec{
		ID:       "biz:spinout_deep_tech",
		Category: ActionCatBusinessMoney,
		Order:    30,
		Kind:     ActionKindCommand,
		Title:    pick("Deep-Tech Patent Spinout (1.35x Prod)", "Наукоёмкий спин-аут по патенту (1.35x)"),
		Subtitle: pick("Commercialize granted patent (-35% seed)", "Коммерциализация патента (-35% капитала)"),
		Keywords: "spinout deep tech patent startup venture спин-аут патент стартап",
		Command:  hubCmd(CmdSpinoutDeepTech, SpinoutDeepTechPayload{}),
	})
	if selBiz != nil && selBiz.IsHospitality {
		nextTier := modern.MenuTierBistro
		switch selBiz.MenuTier {
		case modern.MenuTierBistro:
			nextTier = modern.MenuTierFineDining
		case modern.MenuTierFineDining:
			nextTier = modern.MenuTierCasual
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:set_restaurant_ops",
			Category: ActionCatBusinessMoney,
			Order:    32,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.restaurant_ops_title", map[string]kernel.ParamValue{"Firm": kernel.StrParam(selBiz.Name)})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.restaurant_ops_sub", nil)),
			Keywords: "restaurant hospitality menu cuisine hygiene kitchen",
			Command:  hubCmd(CmdSetRestaurantOps, SetRestaurantOpsPayload{BusinessID: selBiz.BusinessID, MenuTier: nextTier, HygieneBudgetTier: modern.HygieneBudgetStrict}),
		})
	}
	if selBiz != nil && selBiz.CanExpandVenue {
		specs = append(specs, ActionSpec{
			ID:       "biz:expand_venue_location",
			Category: ActionCatBusinessMoney,
			Order:    34,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.expand_venue_title", map[string]kernel.ParamValue{"Firm": kernel.StrParam(selBiz.Name)})),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("modern.action.expand_venue_sub", map[string]kernel.ParamValue{"Cost": kernel.StrParam(e.FormatDisplayMoney(selBiz.ExpandVenueCost, selBiz.Currency))})),
			Keywords: "expand venue location multi-unit retail cafe restaurant franchise",
			Command:  hubCmd(CmdExpandVenueLocation, ExpandVenueLocationPayload{BusinessID: selBiz.BusinessID}),
		})
	}

	// 3b. Pitch Angel / VC Investor (v0.13.0)
	var invID kernel.EntityID
	socBizHub := e.QuerySocial(lang)
	for _, c := range socBizHub.Contacts {
		if c.Alive && c.Relation == kernel.RelInvestor {
			invID = c.PersonID
			break
		}
	}
	pitchSpec := ActionSpec{
		ID:       "business:pitch_investor",
		Category: ActionCatBusinessMoney,
		Order:    35,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.pitch_investor", nil)),
		Subtitle: pick("6m equity matching term sheet for launches", "Инвестиционное предложение на 6 мес. для стартапа"),
		Keywords: "pitch angel vc investor seed funding term sheet инвестор венчур стартап",
		Command:  hubCmd(CmdPitchInvestor, PitchInvestorPayload{InvestorID: invID}),
		MinAge:   18,
	}
	if invID == 0 {
		pitchSpec.OverrideBlocked = &ActionBlockedError{
			Status:       wire.ActionStatusPrereq,
			PrereqTextEN: "Angel/VC contact",
			PrereqTextRU: "Нужен инвестор",
			Detail:       "not_eligible_broker",
		}
	}
	specs = append(specs, pitchSpec)

	// 4. Venture Pitch Campaign
	ventureCampSpec := ActionSpec{
		ID:       "biz:venture_pitch",
		Category: ActionCatBusinessMoney,
		Order:    40,
		Kind:     ActionKindCommand,
		Title:    pick("Launch Venture Pitch Campaign (3m)", "Запустить бизнес-кампанию (3м)"),
		Subtitle: pick("Attracts cofounder & deal opportunities", "Привлекает сделки и партнёров"),
		Keywords: "venture pitch campaign deals бизнес кампания сделки",
		Command:  hubCmd(CmdRunCampaign, RunCampaignPayload{Kind: "venture_pitch"}),
	}
	if cd := e.QueryCharacter(lang).CampaignCooldownMonths; cd > 0 {
		ventureCampSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: cd}
	}
	specs = append(specs, ventureCampSpec)

	// 5. Toggle Business GM
	gmSpec := ActionSpec{
		ID:       "biz:toggle_gm",
		Category: ActionCatBusinessMoney,
		Order:    50,
		Kind:     ActionKindCommand,
		Title:    pick("Hire / Release Business Manager", "Нанять / убрать директора бизнеса"),
		Keywords: "manager gm delegate business директор менеджер бизнес",
	}
	if selBiz != nil {
		gmSpec.Subtitle = selBiz.Name
		gmSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          !selBiz.HasGM,
		})
	} else {
		gmSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, gmSpec)

	// 5b. Owned Business Levers (Headcount, Marketing/Reinvest, Pricing) & Foreign Subsidiary (MNC).
	hcSpec := ActionSpec{
		ID:       "biz:levers_expand",
		Category: ActionCatBusinessMoney,
		Order:    52,
		Kind:     ActionKindCommand,
		Title:    pick("Scale Business Staff (+1 Headcount)", "Увеличить штат бизнеса (+1 сотр.)"),
		Keywords: "business headcount hire staff scale бизнес штат найм масштаб",
	}
	mktSpec := ActionSpec{
		ID:       "biz:levers_growth",
		Category: ActionCatBusinessMoney,
		Order:    53,
		Kind:     ActionKindCommand,
		Title:    pick("Boost Business Marketing & Reinvestment (+5%)", "Усилить маркетинг и реинвест бизнеса (+5%)"),
		Keywords: "business marketing reinvest growth lever бизнес маркетинг реинвестирование",
	}
	prcSpec := ActionSpec{
		ID:       "biz:levers_pricing",
		Category: ActionCatBusinessMoney,
		Order:    54,
		Kind:     ActionKindCommand,
		Title:    pick("Raise Business Pricing Margin (+5%)", "Повысить ценовую маржу бизнеса (+5%)"),
		Keywords: "business pricing margin lever цена маржа бизнес",
	}
	subSpec := ActionSpec{
		ID:       "biz:open_foreign_subsidiary",
		Category: ActionCatBusinessMoney,
		Order:    56,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.cmd.open_foreign_subsidiary", nil)),
		Keywords: "mnc foreign subsidiary expand global филиал экспансия зарубежный бизнес",
		MinAge:   18,
	}
	if selBiz != nil {
		nextHC := min(250, selBiz.Headcount+1)
		hcSpec.Subtitle = fmt.Sprintf("%s · %d -> %d", selBiz.Name, selBiz.Headcount, nextHC)
		hcSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      nextHC,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          selBiz.HasGM,
		})
		nextMkt := math.Min(0.30, selBiz.MarketingLever+0.05)
		nextReinv := math.Min(0.50, selBiz.ReinvestLever+0.05)
		mktSpec.Subtitle = fmt.Sprintf("%s · Mkt %.0f%% · Reinv %.0f%%", selBiz.Name, nextMkt*100, nextReinv*100)
		mktSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   selBiz.PricingLever,
			MarketingLever: nextMkt,
			ReinvestLever:  nextReinv,
			HasGM:          selBiz.HasGM,
		})
		nextPrice := math.Min(0.25, selBiz.PricingLever+0.05)
		prcSpec.Subtitle = fmt.Sprintf("%s · Price %+.0f%%", selBiz.Name, nextPrice*100)
		prcSpec.Command = hubCmd(CmdSetBusinessLevers, SetBusinessLeversPayload{
			BusinessID:     selBiz.BusinessID,
			Headcount:      selBiz.Headcount,
			PricingLever:   nextPrice,
			MarketingLever: selBiz.MarketingLever,
			ReinvestLever:  selBiz.ReinvestLever,
			HasGM:          selBiz.HasGM,
		})

		originISO := ""
		if bEnt := ws.Entities.Get(selBiz.BusinessID); bEnt != nil {
			if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm); okF {
				if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
					if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okC {
						originISO = resolveCountryISO3(ws, e.Components, ci.CountryID)
					}
				}
			}
		}
		worldCities := e.QueryWorld(lang).Cities
		var tgtCity CityRow
		for _, wc := range worldCities {
			if ctx.SelectedCityID != 0 && wc.CityID == ctx.SelectedCityID && !strings.EqualFold(wc.CountryISO3, originISO) {
				tgtCity = wc
				break
			}
		}
		if tgtCity.CityID == 0 {
			for _, wc := range worldCities {
				if wc.CityID != 0 && !strings.EqualFold(wc.CountryISO3, originISO) {
					tgtCity = wc
					break
				}
			}
		}
		if tgtCity.CityID != 0 {
			subSpec.Subtitle = fmt.Sprintf("%s -> %s (%s)", selBiz.Name, tgtCity.Name, tgtCity.CountryISO3)
			subSpec.Command = hubCmd(CmdOpenForeignSubsidiary, OpenForeignSubsidiaryPayload{
				BusinessID:   selBiz.BusinessID,
				TargetCityID: tgtCity.CityID,
				TargetISO3:   tgtCity.CountryISO3,
			})
		} else {
			subSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Foreign Market", PrereqTextRU: "Иностранный рынок", Detail: "no foreign market"}
		}
	} else {
		noBiz := &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
		hcSpec.OverrideBlocked = noBiz
		mktSpec.OverrideBlocked = noBiz
		prcSpec.OverrideBlocked = noBiz
		subSpec.OverrideBlocked = noBiz
	}
	specs = append(specs, hcSpec, mktSpec, prcSpec, subSpec)

	// 5b-1. Recruit Co-Founder (v0.20.2 CapTable partnership)
	cofSpec := ActionSpec{
		ID:       "biz:recruit_cofounder",
		Category: ActionCatBusinessMoney,
		Order:    55,
		Kind:     ActionKindCommand,
		Title:    pick("Recruit Co-Founder (25%)", "Пригласить сооснователя (25%)"),
		Keywords: "cofounder partner cap table equity vesting сооснователь партнёр доля капитал",
		MinAge:   18,
	}
	if selBiz != nil {
		eligCofs := e.QueryEligibleCofounders(lang, selBiz.BusinessID)
		if len(eligCofs) > 0 {
			cofSpec.Subtitle = fmt.Sprintf("%s · %s", selBiz.Name, eligCofs[0].Name)
			cofSpec.Command = hubCmd(CmdRecruitCofounder, RecruitCofounderPayload{
				BusinessID: selBiz.BusinessID,
				PersonID:   eligCofs[0].PersonID,
				EquityBps:  2500,
			})
		} else {
			cofSpec.Subtitle = selBiz.Name
			cofSpec.Command = hubCmd(CmdRecruitCofounder, RecruitCofounderPayload{BusinessID: selBiz.BusinessID})
		}
	} else {
		cofSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, cofSpec)

	// 5b-2. Raise Venture Round (Seed -> Series A -> Series B)
	roundSpec := ActionSpec{
		ID:       "biz:raise_funding_round",
		Category: ActionCatBusinessMoney,
		Order:    57,
		Kind:     ActionKindCommand,
		Title:    pick("Raise Venture Funding Round", "Привлечь венчурный раунд"),
		Keywords: "raise funding seed series a b venture cap table раунд инвестиции посевной венчур",
		MinAge:   18,
	}
	if selBiz != nil {
		roundSub := selBiz.Name
		if selBiz.NextRoundText != "" {
			roundSub = fmt.Sprintf("%s · %s", selBiz.Name, selBiz.NextRoundText)
		}
		roundSpec.Subtitle = roundSub
		secPct := 0
		if selBiz.NextRoundStage == modern.FundingStageSeriesA || selBiz.NextRoundStage == modern.FundingStageSeriesB {
			secPct = 10
		}
		roundSpec.Command = hubCmd(CmdRaiseFundingRound, RaiseFundingRoundPayload{
			BusinessID:   selBiz.BusinessID,
			SecondaryPct: secPct,
		})
	} else {
		roundSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, roundSpec)

	// 5c. Launch Franchise Network (v0.20.1, HC >= 30 & Prod >= 1.50)
	franSpec := ActionSpec{
		ID:       "biz:launch_franchise_network",
		Category: ActionCatBusinessMoney,
		Order:    58,
		Kind:     ActionKindCommand,
		Title:    pick("Launch Franchise Network", "Запустить сеть франшиз"),
		Keywords: "franchise network royalties franchisor expand бизнес франшиза сеть роялти",
		MinAge:   18,
	}
	if selBiz != nil {
		franSpec.Subtitle = fmt.Sprintf("%s · %d/%d", selBiz.Name, selBiz.Headcount, modern.FranchisorMinHeadcount)
		franSpec.Command = hubCmd(CmdLaunchFranchiseNetwork, LaunchFranchiseNetworkPayload{BusinessID: selBiz.BusinessID})
	} else {
		franSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, franSpec)

	// 6. Business Credit Line
	debtSpec := ActionSpec{
		ID:       "biz:take_debt",
		Category: ActionCatBusinessMoney,
		Order:    60,
		Kind:     ActionKindCommand,
		Title:    pick("Draw Business Credit Line", "Взять корпоративный кредит"),
		Keywords: "business debt loan credit line бизнес кредит заём",
	}
	if selBiz != nil {
		amt := selBiz.MonthlyRevenue * 2
		if amt < 100_000 {
			amt = 100_000
		}
		debtSpec.Subtitle = fmt.Sprintf("%s · %s", selBiz.Name, e.FormatDisplayMoney(amt, selBiz.Currency))
		debtSpec.Command = hubCmd(CmdTakeBusinessDebt, TakeBusinessDebtPayload{BusinessID: selBiz.BusinessID, Amount: amt})
	} else {
		debtSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, debtSpec)

	// 6b. Acquire Rival Firm (M&A / 50% LBO)
	acqSpec := ActionSpec{
		ID:       "biz:acquire_firm",
		Category: ActionCatBusinessMoney,
		Order:    62,
		Kind:     ActionKindCommand,
		Title:    pick("Acquire Rival Firm (M&A)", "Поглотить конкурента"),
		Keywords: "acquire merger lbo buyout market share firm поглощение слияние выкуп доля рынка",
		MinAge:   18,
	}
	if selBiz != nil {
		targets := e.QueryAcquirableFirms(lang, selBiz.BusinessID)
		if len(targets) > 0 {
			t0 := targets[0]
			acqSpec.Subtitle = fmt.Sprintf("%s -> %s (%s)", selBiz.Name, t0.Name, e.FormatDisplayMoney(t0.CashRequired, t0.Currency))
			acqSpec.Command = hubCmd(CmdAcquireFirm, AcquireFirmPayload{
				BuyerBusinessID: selBiz.BusinessID,
				TargetFirmID:    t0.FirmID,
				LeveragePct:     50,
			})
		} else {
			acqSpec.Subtitle = selBiz.Name
			acqSpec.Command = hubCmd(CmdAcquireFirm, AcquireFirmPayload{BuyerBusinessID: selBiz.BusinessID, LeveragePct: 50})
		}
	} else {
		acqSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, acqSpec)

	// 7. Exit / Sell Business
	exitSpec := ActionSpec{
		ID:       "biz:exit",
		Category: ActionCatBusinessMoney,
		Order:    70,
		Kind:     ActionKindCommand,
		Title:    pick("Sell / Exit Business", "Продать бизнес (выход)"),
		Keywords: "exit sell business company продать бизнес выход",
	}
	if selBiz != nil {
		exitSpec.Subtitle = selBiz.Name
		exitSpec.Command = hubCmd(CmdExitBusiness, ExitBusinessPayload{BusinessID: selBiz.BusinessID})
	} else {
		exitSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, exitSpec)

	// 7b. Take Company Public (IPO >= $50M EV & 24m Profit)
	ipoSpec := ActionSpec{
		ID:       "biz:take_public_ipo",
		Category: ActionCatBusinessMoney,
		Order:    75,
		Kind:     ActionKindCommand,
		Title:    pick("Take Company Public (IPO)", "Вывести компанию на биржу (IPO)"),
		Keywords: "ipo public stock listing exchange shares размещение биржа акции публичная",
		MinAge:   18,
	}
	if selBiz != nil {
		ipoSpec.Subtitle = fmt.Sprintf("%s · %s (%d/24m)", selBiz.Name, e.FormatDisplayMoney(selBiz.EstimatedEquityValue, selBiz.Currency), selBiz.PositiveEBITDAStreak)
		ipoSpec.Command = hubCmd(CmdTakeCompanyPublic, TakeCompanyPublicPayload{
			BusinessID:       selBiz.BusinessID,
			SecondarySellPct: 10,
		})
	} else {
		ipoSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Business", PrereqTextRU: "Бизнес", Detail: "no owned business"}
	}
	specs = append(specs, ipoSpec)

	// 7c. Shareholder Proxy Fight & Take-Private LBO (v2.4.0 G4)
	proxySpec := ActionSpec{
		ID:       "biz:proxy_fight",
		Category: ActionCatBusinessMoney,
		Order:    76,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.proxy_fight", nil)),
		Keywords: "proxy fight board shareholder activist governance",
		MinAge:   18,
	}
	lboSpec := ActionSpec{
		ID:       "biz:take_private_lbo",
		Category: ActionCatBusinessMoney,
		Order:    77,
		Kind:     ActionKindCommand,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.take_private_lbo", nil)),
		Keywords: "take private lbo buyout delist public float",
		MinAge:   18,
	}
	if selBiz != nil {
		proxySpec.Subtitle = selBiz.Name
		proxySpec.Command = hubCmd(CmdLaunchProxyFight, LaunchProxyFightPayload{BusinessID: selBiz.BusinessID})
		lboSpec.Subtitle = selBiz.Name
		lboSpec.Command = hubCmd(CmdTakePrivateLBO, TakePrivateLBOPayload{BusinessID: selBiz.BusinessID, LeveragePct: 40})
	} else {
		noBiz := &ActionBlockedError{Status: wire.ActionStatusPrereq, Code: "modern.err.cmd.no_external_board", Detail: "no owned business"}
		proxySpec.OverrideBlocked = noBiz
		lboSpec.OverrideBlocked = noBiz
	}
	specs = append(specs, proxySpec, lboSpec)

	// 7d. Childhood After-School Activity & Active Retirement Pursuit (v2.4.0 G3)
	specs = append(specs,
		ActionSpec{
			ID:       "edu:childhood_activity",
			Category: ActionCatEducation,
			Order:    12,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.childhood_activity", nil)),
			Keywords: "childhood school club sports olympiad arts coding volunteer",
			Command:  hubCmd(CmdSetChildhoodActivity, SetChildhoodActivityPayload{Activity: modern.ChildActOlympiad}),
		},
		ActionSpec{
			ID:       "biz:youth_allowance_policy",
			Category: ActionCatBusinessMoney,
			Order:    13,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.youth_allowance_policy", nil)),
			Keywords: "youth pocket money allowance save spend friends books hobbies",
			Command:  hubCmd(CmdSetYouthAllowancePolicy, SetYouthAllowancePolicyPayload{Policy: modern.YouthAllowanceBalanced}),
		},
		ActionSpec{
			ID:       "wellness:retirement_pursuit",
			Category: ActionCatWellness,
			Order:    92,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_pursuit", nil)),
			Keywords: "retirement senior pursuit board advisory mentoring volunteer memoir",
			Command:  hubCmd(CmdSetRetirementPursuit, SetRetirementPursuitPayload{Pursuit: modern.RetPursuitMentoring}),
		},
	)

	// 8. Buy Equity Shares
	if selEq != nil {
		specs = append(specs, ActionSpec{
			ID:       "biz:buy_equity",
			Category: ActionCatBusinessMoney,
			Order:    80,
			Kind:     ActionKindCommand,
			Title:    pick("Buy 1 Share: "+selEq.Name, "Купить 1 акцию: "+selEq.Name),
			Subtitle: fmt.Sprintf("%s · %s", selEq.CountryISO3, e.FormatDisplayMoney(selEq.Price, selEq.Currency)),
			Keywords: "buy stock equity shares invest market купить акции биржа инвестиции",
			Command:  hubCmd(CmdBuyAsset, BuyAssetPayload{MarketID: selEq.MarketID, Qty: 1}),
		})
	}

	// 9. Sell Equity Shares
	sellEqSpec := ActionSpec{
		ID:       "biz:sell_equity",
		Category: ActionCatBusinessMoney,
		Order:    90,
		Kind:     ActionKindCommand,
		Title:    pick("Sell 1 Share of Holdings", "Продать 1 акцию из портфеля"),
		Keywords: "sell stock equity shares market продать акции биржа",
	}
	sellEqTarget := selEq
	if sellEqTarget == nil || sellEqTarget.OwnedMillis <= 0 {
		sellEqTarget = ownedEq
	}
	if sellEqTarget != nil && sellEqTarget.OwnedMillis > 0 {
		sellMillis := int64(1000)
		if sellEqTarget.OwnedMillis < sellMillis {
			sellMillis = sellEqTarget.OwnedMillis
		}
		sellEqSpec.Title = pick("Sell Share: "+sellEqTarget.Name, "Продать акцию: "+sellEqTarget.Name)
		sellEqSpec.Subtitle = fmt.Sprintf("%.2f %s", float64(sellEqTarget.OwnedMillis)/1000.0, pick("sh", "шт"))
		sellEqSpec.Command = hubCmd(CmdSellAsset, SellAssetPayload{MarketID: sellEqTarget.MarketID, Millis: sellMillis})
	} else {
		sellEqSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Holding", PrereqTextRU: "Актив", Detail: "no holdings in market"}
	}
	specs = append(specs, sellEqSpec)

	// 10. Buy Sovereign Bonds (1Y / 5Y / 10Y)
	if selBond != nil {
		bondAmt := kernel.Amount(500_000)
		if fx, _ := e.LiveFXRatePerUSD(selBond.Currency); fx > 0 {
			bondAmt = kernel.Amount(math.Round(500_000.0 * fx))
		}
		if bondAmt < 10_000 {
			bondAmt = 10_000
		}
		for _, bt := range []struct {
			id    string
			order int
			tenor int
			tagEN string
			tagRU string
			yld   float64
		}{
			{"biz:buy_bond_1y", 100, 12, "1Y", "1г", selBond.LiveYield1Y},
			{"biz:buy_bond", 101, 60, "5Y", "5л", selBond.LiveYield5Y},
			{"biz:buy_bond_10y", 102, 120, "10Y", "10л", selBond.LiveYield10Y},
		} {
			specs = append(specs, ActionSpec{
				ID:       bt.id,
				Category: ActionCatBusinessMoney,
				Order:    bt.order,
				Kind:     ActionKindCommand,
				Title:    pick(fmt.Sprintf("Buy Sovereign Bond (%s · %s)", selBond.CountryName, bt.tagEN), fmt.Sprintf("Купить гособлигации (%s · %s)", selBond.CountryName, bt.tagRU)),
				Subtitle: fmt.Sprintf("%s @ %.1f%%", e.FormatDisplayMoney(bondAmt, selBond.Currency), bt.yld*100),
				Keywords: fmt.Sprintf("buy sovereign bond treasury yield duration %s %s купить облигации доходность", bt.tagEN, bt.tagRU),
				Command:  hubCmd(CmdBuyBond, BuyBondPayload{CountryID: selBond.CountryID, Principal: bondAmt, TenorMonths: bt.tenor}),
			})
		}
	}

	// 11. Sell Sovereign Bond
	sellBondSpec := ActionSpec{
		ID:       "biz:sell_bond",
		Category: ActionCatBusinessMoney,
		Order:    110,
		Kind:     ActionKindCommand,
		Title:    pick("Redeem / Sell Sovereign Bond", "Продать гособлигацию"),
		Keywords: "sell redeem sovereign bond продать облигации",
	}
	if ownedBond != nil && ownedBond.BondEntityID != 0 {
		dispVal := ownedBond.OwnedPrincipal
		if ownedBond.OwnedMarketValue > 0 {
			dispVal = ownedBond.OwnedMarketValue
		}
		sellBondSpec.Subtitle = fmt.Sprintf("%s · %s", ownedBond.CountryName, e.FormatDisplayMoney(dispVal, ownedBond.Currency))
		sellBondSpec.Command = hubCmd(CmdSellBond, SellBondPayload{BondID: ownedBond.BondEntityID})
	} else {
		sellBondSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Bond", PrereqTextRU: "Облигация", Detail: "no bond holding to sell"}
	}
	specs = append(specs, sellBondSpec)

	// 11b. Open & Redeem Fixed-Term Deposit (CD)
	if selBond != nil {
		cdAmt := kernel.Amount(500_000)
		if fx, _ := e.LiveFXRatePerUSD(selBond.Currency); fx > 0 {
			cdAmt = kernel.Amount(math.Round(500_000.0 * fx))
		}
		if cdAmt < 10_000 {
			cdAmt = 10_000
		}
		cdRate12 := modern.ComputeCDAnnualRate(selBond.PolicyRate, 12, 0)
		if len(mkts.CDQuotes) > 1 && mkts.CDQuotes[1].TenorMonths == 12 {
			cdRate12 = mkts.CDQuotes[1].AnnualRate
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:open_cd",
			Category: ActionCatBusinessMoney,
			Order:    112,
			Kind:     ActionKindCommand,
			Title:    pick(fmt.Sprintf("Open 12m Fixed Deposit (%s)", selBond.CountryName), fmt.Sprintf("Открыть срочный вклад 12 мес. (%s)", selBond.CountryName)),
			Subtitle: fmt.Sprintf("%s @ %.2f%%", e.FormatDisplayMoney(cdAmt, selBond.Currency), cdRate12*100),
			Keywords: "open fixed deposit cd savings yield interest открыть вклад депозит проценты",
			Command:  hubCmd(CmdOpenCD, OpenCDPayload{CountryID: selBond.CountryID, Principal: cdAmt, TenorMonths: 12}),
		})
	}
	redeemCDSpec := ActionSpec{
		ID:       "biz:redeem_cd",
		Category: ActionCatBusinessMoney,
		Order:    114,
		Kind:     ActionKindCommand,
		Title:    pick("Redeem Fixed Deposit", "Закрыть срочный вклад"),
		Keywords: "redeem break fixed deposit cd закрыть вклад депозит",
	}
	if len(mkts.Deposits) > 0 {
		dep := mkts.Deposits[0]
		redeemCDSpec.Subtitle = fmt.Sprintf("%s · %dm @ %.2f%%", e.FormatDisplayMoney(dep.Principal, dep.Currency), dep.TenorMonths, dep.AnnualRate*100)
		redeemCDSpec.Command = hubCmd(CmdRedeemCD, RedeemCDPayload{DepositID: dep.DepositID})
	} else {
		redeemCDSpec.OverrideBlocked = &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Deposit", PrereqTextRU: "Вклад", Detail: "no active fixed deposit to redeem"}
	}
	specs = append(specs, redeemCDSpec)

	// 12. Offshore Deposit
	specs = append(specs, ActionSpec{
		ID:       "biz:offshore_deposit",
		Category: ActionCatBusinessMoney,
		Order:    120,
		Kind:     ActionKindCommand,
		Title:    pick("Offshore Custody Deposit (CHE)", "Перевести в офшор (Швейцария)"),
		Subtitle: pick("Min ", "Мин. ") + e.FormatDisplayMoney(minOffshoreTransferUSD, kernel.ReserveCurrency) + pick(" · raises compliance risk", " · повышает риск проверки"),
		Keywords: "offshore deposit switzerland tax custody офшор перевод швейцария",
		Command:  hubCmd(CmdOffshoreTransfer, OffshoreTransferPayload{Direction: OffshoreDeposit, AmountUSD: minOffshoreTransferUSD, Jurisdiction: "CHE"}),
	})

	// 13. Offshore Repatriate
	specs = append(specs, ActionSpec{
		ID:       "biz:offshore_repatriate",
		Category: ActionCatBusinessMoney,
		Order:    130,
		Kind:     ActionKindCommand,
		Title:    pick("Repatriate Offshore Funds", "Репатриировать средства из офшора"),
		Subtitle: pick("Lowers compliance risk (-8%)", "Снижает риск проверки (-8%)"),
		Keywords: "offshore repatriate return tax compliance офшор возврат репатриация",
		Command:  hubCmd(CmdOffshoreTransfer, OffshoreTransferPayload{Direction: OffshoreRepatriate, AmountUSD: minOffshoreTransferUSD, Jurisdiction: "CHE"}),
	})

	// 14. Tax Legal Retainer (v0.10.2)
	chBiz := e.QueryCharacter(lang)
	retEnable := !chBiz.TaxRetainerActive
	retTitle := pick("Retain Tax Legal Counsel (Audit Shield)", "Нанять налогового адвоката (защита от аудита)")
	retSub := pick("Auto-settles IRS audits (-35% fee) & +10% trial odds", "Авто-закрытие проверок (-35% штраф) и +10% шанс в суде")
	if !retEnable {
		retTitle = pick("Cancel Tax Legal Retainer", "Отказаться от налогового адвоката")
		retSub = pick("Stops monthly retainer billing", "Отменяет ежемесячный платёж адвокату")
	}
	specs = append(specs, ActionSpec{
		ID:       "biz:tax_retainer",
		Category: ActionCatBusinessMoney,
		Order:    135,
		Kind:     ActionKindCommand,
		Title:    retTitle,
		Subtitle: retSub,
		Keywords: "tax retainer counsel audit shield irs lawyer налог адвокат аудит защита",
		Command:  hubCmd(CmdSetTaxRetainer, SetTaxRetainerPayload{Enable: retEnable}),
	})

	// 15. Family Business Heir / Succession Handover (v0.13.3)
	if estBiz := e.QueryEstateOverview(lang); len(estBiz.BusinessHandoverRows) > 0 {
		bizSub := pick("Assign adult child 18+ or initiate continuity handover", "Назначить взрослого ребёнка 18+ или передать управление")
		for _, br := range estBiz.BusinessHandoverRows {
			if br.HeirGMName != "" {
				bizSub = fmt.Sprintf("%s -> %s", br.Name, br.HeirGMName)
				break
			}
		}
		specs = append(specs, ActionSpec{
			ID:       "biz:handover_heir",
			Category: ActionCatBusinessMoney,
			Order:    140,
			Kind:     ActionKindIntent,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.actions.item.biz_handover", nil)),
			Subtitle: bizSub,
			Keywords: "business heir succession handover continuity family firm бизнес преемник наследование передача",
			Shortcut: "[B]",
			IntentID: "estate_wills",
			MinAge:   18,
		})
	}

	// 16. State Pension & Tax-Advantaged Retirement Hub (v0.16.2)
	retSummary := e.QueryRetirement(lang)
	retSub = e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_hub.desc", nil))
	if retSummary.HasWrapper && retSummary.TotalRetBalanceUSD > 0 {
		retSub = fmt.Sprintf("%s · %s", retSummary.WrapperName, retSummary.TotalRetBalanceText)
	}
	specs = append(specs, ActionSpec{
		ID:       "money:retirement",
		Category: ActionCatBusinessMoney,
		Order:    145,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("modern.action.retirement_hub", nil)),
		Subtitle: retSub,
		Keywords: "pension retirement 401k ira isa cpf riester superannuation пенсия госпенсия иис пдс",
		Shortcut: "[P]",
		IntentID: "retirement",
		MinAge:   18,
	})
	specs = append(specs, ActionSpec{
		ID:       "money:tax_fire_sim",
		Category: ActionCatBusinessMoney,
		Order:    146,
		Kind:     ActionKindIntent,
		Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.tax_fire_sim.title", nil)),
		Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.hub.tax_fire_sim.desc", nil)),
		Keywords: "fire tax retirement planner simulator compound wrapper exit налог пенсия планировщик капитал",
		Shortcut: "[F]",
		IntentID: "open_tax_fire_sim",
		MinAge:   18,
	})

	// 17. Philanthropy, Private Foundations, Angel/VC LP & SBLOC (v0.20.5)
	estWealth := e.QueryEstateOverview(lang)
	donAmt := max(estWealth.SuggestedDonationLocal, 10_000)
	specs = append(specs, ActionSpec{
		ID:       "money:donate_charity",
		Category: ActionCatBusinessMoney,
		Order:    150,
		Kind:     ActionKindCommand,
		Title:    pick("Donate to Charity (Tax Deduction)", "Пожертвовать на благотворительность"),
		Subtitle: pick("Tax rebate ", "Вычет ") + fmt.Sprintf("%.0f%%", estWealth.CharityRebateRatePct) + pick(" · builds reputation", " · повышает репутацию"),
		Keywords: "charity donate philanthropy tax deduction благотворительность пожертвование филантроп",
		Command:  hubCmd(CmdDonateCharity, DonateCharityPayload{Amount: donAmt, Cause: modern.FoundationFocusEducation}),
	})
	specs = append(specs, ActionSpec{
		ID:       "money:create_foundation",
		Category: ActionCatBusinessMoney,
		Order:    152,
		Kind:     ActionKindCommand,
		Title:    pick("Endow Private Family Foundation", "Учредить частный семейный фонд"),
		Subtitle: estWealth.FoundationMinText + pick(" min · 5%/yr grants", " мин. · гранты 5%/год"),
		Keywords: "foundation endowment charity legacy grants частный фонд эндаумент гранты",
		Command:  hubCmd(CmdCreateFoundation, CreateFoundationPayload{Amount: estWealth.FoundationMinLocal, Focus: modern.FoundationFocusEducation}),
	})
	specs = append(specs,
		ActionSpec{
			ID:       "money:open_mobile_wallet",
			Category: ActionCatBusinessMoney,
			Order:    153,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_mobile_wallet.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_mobile_wallet.sub", nil)),
			Keywords: "mobile wallet mpesa pix upi gcash wave banking",
			MinAge:   16,
			Command:  hubCmd(CmdOpenMobileWallet, OpenMobileWalletPayload{}),
		},
		ActionSpec{
			ID:       "money:open_bank_account",
			Category: ActionCatBusinessMoney,
			Order:    154,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_bank_account.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.open_bank_account.sub", nil)),
			Keywords: "bank account formal kyc banking brokerage",
			MinAge:   18,
			Command:  hubCmd(CmdOpenBankAccount, OpenBankAccountPayload{}),
		},
		ActionSpec{
			ID:       "money:deposit_savings",
			Category: ActionCatBusinessMoney,
			Order:    155,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.deposit_savings.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.deposit_savings.sub", nil)),
			Keywords: "hysa savings deposit interest liquid cash",
			MinAge:   16,
			Command:  hubCmd(CmdDepositSavings, DepositSavingsPayload{AmountLocal: max(donAmt, 25_000)}),
		},
		ActionSpec{
			ID:       "money:withdraw_savings",
			Category: ActionCatBusinessMoney,
			Order:    156,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.withdraw_savings.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.withdraw_savings.sub", nil)),
			Keywords: "hysa savings withdraw liquid cash",
			MinAge:   16,
			Command:  hubCmd(CmdWithdrawSavings, WithdrawSavingsPayload{AmountLocal: 0}),
		},
		ActionSpec{
			ID:       "money:swap_retail_fx",
			Category: ActionCatBusinessMoney,
			Order:    157,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.swap_retail_fx.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.swap_retail_fx.sub", nil)),
			Keywords: "retail fx usd eur dollarization inflation hedge currency",
			MinAge:   18,
			Command:  hubCmd(CmdSwapRetailFX, SwapRetailFXPayload{TargetCurrency: "usd", Direction: "buy", AmountLocal: max(donAmt, 50_000)}),
		},
		ActionSpec{
			ID:       "money:borrow_moneylender",
			Category: ActionCatBusinessMoney,
			Order:    158,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.borrow_moneylender.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.borrow_moneylender.sub", nil)),
			Keywords: "moneylender informal loan unbanked emergency credit",
			MinAge:   18,
			Command:  hubCmd(CmdBorrowMoneylender, BorrowMoneylenderPayload{AmountLocal: max(donAmt, 50_000), TermMonths: 12}),
		},
		ActionSpec{
			ID:       "money:direct_foundation_grant",
			Category: ActionCatBusinessMoney,
			Order:    159,
			Kind:     ActionKindCommand,
			Title:    e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.direct_foundation_grant.title", nil)),
			Subtitle: e.RenderTextRef(lang, kernel.NewTextRef("ui.cmd.direct_foundation_grant.sub", nil)),
			Keywords: "foundation grant scholarship clinic civic legacy",
			MinAge:   18,
			Command:  hubCmd(CmdDirectFoundationGrant, DirectFoundationGrantPayload{Kind: modern.FoundationGrantScholarship}),
		},
	)
	if len(estWealth.ChildTrusts) > 0 {
		ch0 := estWealth.ChildTrusts[0]
		specs = append(specs, ActionSpec{
			ID:       "money:create_child_trust",
			Category: ActionCatBusinessMoney,
			Order:    154,
			Kind:     ActionKindCommand,
			Title:    pick("Create Child Family Trust", "Открыть детский семейный траст"),
			Subtitle: fmt.Sprintf("%s · %s", ch0.ChildName, estWealth.ChildTrustMinText),
			Keywords: "child trust escrow inheritance clawback детский траст наследство",
			Command:  hubCmd(CmdCreateChildTrust, CreateChildTrustPayload{ChildID: ch0.ChildID, Amount: estWealth.ChildTrustMinLocal, UnlockAge: 21, Stipulation: modern.TrustStipNone}),
		})
	}
	if len(mkts.AngelOffers) > 0 {
		ang0 := mkts.AngelOffers[0]
		specs = append(specs, ActionSpec{
			ID:       "money:invest_angel",
			Category: ActionCatBusinessMoney,
			Order:    156,
			Kind:     ActionKindCommand,
			Title:    pick("Invest Angel Deal: ", "Ангельская сделка: ") + ang0.DealName,
			Subtitle: fmt.Sprintf("%s · %dm", ang0.MinTicketText, ang0.MaturityMonths),
			Keywords: "angel startup venture seed deal ангел стартап венчур",
			Command:  hubCmd(CmdInvestAngel, InvestAngelPayload{OfferSlot: ang0.Slot, TicketUSD: ang0.MinTicketUSD}),
		})
	}
	if len(mkts.LPOffers) > 0 {
		lp0 := mkts.LPOffers[0]
		specs = append(specs, ActionSpec{
			ID:       "money:commit_lp_fund",
			Category: ActionCatBusinessMoney,
			Order:    158,
			Kind:     ActionKindCommand,
			Title:    pick("Commit VC/PE Fund: ", "Войти в фонд: ") + lp0.FundName,
			Subtitle: fmt.Sprintf("%s (%d%% call) · %dm", lp0.MinCommitText, lp0.InitialCallPct, lp0.LockupMonths),
			Keywords: "vc pe fund private equity capital call венчурный фонд частный капитал",
			Command:  hubCmd(CmdCommitLPFund, CommitLPFundPayload{OfferSlot: lp0.Slot, CommitmentUSD: lp0.MinCommitUSD}),
		})
	}
	if chBiz.SBLOCLimitLocal > chBiz.SBLOCUsedLocal {
		drawS := max((chBiz.SBLOCLimitLocal-chBiz.SBLOCUsedLocal)/4, 10_000)
		specs = append(specs, ActionSpec{
			ID:       "money:draw_sbloc",
			Category: ActionCatBusinessMoney,
			Order:    160,
			Kind:     ActionKindCommand,
			Title:    pick("Draw Portfolio Credit (SBLOC 50% LTV)", "Взять кредит под портфель (до 50%)"),
			Subtitle: fmt.Sprintf("%s @ %.2f%%", e.FormatDisplayMoney(drawS, estWealth.Currency), chBiz.SBLOCAnnualRate*100),
			Keywords: "sbloc margin securities backed loan кредит портфель залог",
			Command:  hubCmd(CmdDrawSBLOC, DrawSBLOCPayload{Amount: drawS}),
		})
	}
	if chBiz.SBLOCUsedLocal > 0 && chBiz.SBLOCLoanID != 0 {
		repS := max(chBiz.SBLOCUsedLocal/2, min(chBiz.SBLOCUsedLocal, 10_000))
		specs = append(specs, ActionSpec{
			ID:       "money:repay_sbloc",
			Category: ActionCatBusinessMoney,
			Order:    162,
			Kind:     ActionKindCommand,
			Title:    pick("Repay SBLOC Portfolio Credit", "Погасить кредит под портфель"),
			Subtitle: chBiz.SBLOCUsedText,
			Keywords: "repay sbloc margin portfolio loan погасить кредит портфель",
			Command:  hubCmd(CmdRepaySBLOC, RepaySBLOCPayload{LoanID: chBiz.SBLOCLoanID, Amount: repS}),
		})
	}

	return specs
}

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
			Subtitle: pick("Session toggle (save permanently in [F2])", "Для текущей сессии (сохранение в [F2])"),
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
			Subtitle: pick("Session toggle (save permanently in [F2])", "Для текущей сессии (сохранение в [F2])"),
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

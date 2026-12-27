package sim

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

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

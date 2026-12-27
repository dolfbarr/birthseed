package tui

import (
	"fmt"

	"birthseed/internal/kernel"
	"birthseed/internal/tui/kit"
)

func (m *Model) removeMinimized(kind MinimizedModalKind, refID string) {
	kept := m.MinimizedModals[:0]
	for _, mm := range m.MinimizedModals {
		if mm.Kind == kind && (refID == "" || mm.RefID == refID) {
			continue
		}
		kept = append(kept, mm)
	}
	m.MinimizedModals = kept
}

func (m *Model) pushMinimized(mm MinimizedModal) {
	m.removeMinimized(mm.Kind, mm.RefID)
	m.MinimizedModals = append([]MinimizedModal{mm}, m.MinimizedModals...)
}

func minimizedModalID(kind MinimizedModalKind) string {
	switch kind {
	case MinimizedInterrupt:
		return "interrupt"
	case MinimizedOpportunity:
		return "opportunity"
	case MinimizedPreview:
		return "preview"
	case MinimizedEducation:
		return "education"
	case MinimizedMortgage:
		return "mortgage"
	case MinimizedHousing:
		return "housing"
	case MinimizedCredit:
		return "credit"
	case MinimizedRetirement:
		return "retirement"
	case MinimizedCrime:
		return "crime"
	case MinimizedCivic:
		return "civic"
	case MinimizedJobSearch:
		return "job_search"
	case MinimizedCredentials:
		return "credentials"
	case MinimizedPlans:
		return "plans"
	case MinimizedDating:
		return "dating"
	case MinimizedFinance:
		return "finance"
	case MinimizedDispute:
		return "dispute"
	case MinimizedContraception:
		return "contraception"
	case MinimizedSocialCircles:
		return "social_circles"
	case MinimizedIdentity:
		return "identity"
	case MinimizedFamilyPlan:
		return "family_plan"
	case MinimizedEstateWills:
		return "estate"
	case MinimizedMobility:
		return "mobility"
	case MinimizedWedding:
		return "wedding"
	case MinimizedTravel:
		return "travel"
	case MinimizedFamilyTree:
		return "family_tree"
	case MinimizedBucketList:
		return "bucket_list"
	case MinimizedAutoInvest:
		return "autoinvest"
	case MinimizedLiquidation:
		return "liquidation"
	case MinimizedLifestyle:
		return "lifestyle"
	case MinimizedStatusInspector:
		return "status_inspector"
	case MinimizedParenting:
		return "parenting"
	case MinimizedElderCare:
		return "elder_care"
	case MinimizedFamilyOffice:
		return "family_office"
	case MinimizedRemittance:
		return "remittance"
	case MinimizedSecrets:
		return "secrets"
	case MinimizedVisaMatrix:
		return "visa_matrix"
	case MinimizedCityCompare:
		return "city_compare"
	case MinimizedTaxFIRESim:
		return "tax_fire_sim"
	case MinimizedBusinessLevers:
		return "business_levers"
	default:
		return ""
	}
}

// MinimizeActiveModal parks the topmost active blocking decision modal into the [1] Life Opportunities Dock
// while keeping simulation time strictly paused so the player can inspect any tab freely.
func (m *Model) MinimizeActiveModal() {
	if m.Playing {
		m.ResumeAfterModal = true
	}
	m.Playing = false
	ru := m.Lang == "ru"
	minID := ""

	switch m.ActiveModalID() {
	case "preview":
		minID = "preview"
		var cmdCopy *kernel.CommandEnvelope
		cmdType := ""
		if m.PendingCmd != nil {
			cp := *m.PendingCmd
			cmdCopy = &cp
			cmdType = cp.Type
		} else if m.ActivePreview != nil {
			cmdType = m.ActivePreview.CommandType
		}
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedPreview,
			RefID:   cmdType,
			TitleEN: "Action: " + humanCommandTitle(cmdType, false),
			TitleRU: "Действие: " + humanCommandTitle(cmdType, true),
			Cmd:     cmdCopy,
		})
		m.PendingCmd = nil
		m.ActivePreview = nil
	case "mortgage":
		minID = "mortgage"
		cls, tier, rt, term, useMode := m.mortgageConfig()
		cityNameEN, cityNameRU := "", ""
		if q := m.client().EstimatePropertyQuoteForCity("en", m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			cityNameEN = q.CityName
		}
		if q := m.client().EstimatePropertyQuoteForCity("ru", m.MortCityID, m.MortCityDefID, cls, tier, rt, term, useMode, m.MortJointSpouse, m.MortDistressed); q != nil {
			cityNameRU = q.CityName
		}
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedMortgage,
			RefID:            "mortgage",
			TitleEN:          "Buy Property (" + cityNameEN + ")",
			TitleRU:          "Недвижимость (" + cityNameRU + ")",
			MortPresetCursor: m.MortPresetCursor,
			MortIsPrimary:    m.MortIsPrimary,
			MortPropClass:    m.MortPropClass,
			MortPropTier:     m.MortPropTier,
			MortRateType:     m.MortRateType,
			MortTermMonths:   m.MortTermMonths,
			MortCityID:       m.MortCityID,
			MortCityDefID:    m.MortCityDefID,
			MortCityCursor:   m.MortCityCursor,
			MortUseMode:      m.MortUseMode,
			MortJointSpouse:  m.MortJointSpouse,
			MortDistressed:   m.MortDistressed,
		})
	case "housing":
		minID = "housing"
		m.pushMinimized(MinimizedModal{
			Kind:          MinimizedHousing,
			RefID:         "housing",
			TitleEN:       "Housing & Lease",
			TitleRU:       "Жильё и аренда",
			HousingCursor: m.HousingCursor,
		})
	case "credit":
		minID = "credit"
		m.pushMinimized(MinimizedModal{
			Kind:                 MinimizedCredit,
			RefID:                "credit",
			TitleEN:              "Credit & Loans",
			TitleRU:              "Кредиты и долг",
			CreditCursor:         m.CreditCursor,
			CreditRefiRateType:   m.CreditRefiRateType,
			CreditRefiTermMonths: m.CreditRefiTermMonths,
		})
	case "retirement":
		minID = "retirement"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedRetirement,
			RefID:            "retirement",
			TitleEN:          "Pension & Retirement",
			TitleRU:          "Пенсия и накопления",
			RetirementCursor: m.RetirementCursor,
		})
	case "crime":
		minID = "crime"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedCrime,
			RefID:              "crime",
			TitleEN:            "Justice & Operations",
			TitleRU:            "Правосудие и операции",
			CrimeCursor:        m.CrimeCursor,
			CrimeTab:           m.CrimeTab,
			CrimeLaunderMode:   m.CrimeLaunderMode,
			CrimeConvCursor:    m.CrimeConvCursor,
			CrimeCrewRoleIdx:   m.CrimeCrewRoleIdx,
			CrimeBribeRoleIdx:  m.CrimeBribeRoleIdx,
			CivilRetainCounsel: m.CivilRetainCounsel,
		})
	case "civic":
		minID = "civic"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedCivic,
			RefID:       "civic",
			TitleEN:     "Civic Office & Elections",
			TitleRU:     "Выборы и госслужба",
			CivicCursor: m.CivicCursor,
			CivicTab:    m.CivicTab,
		})
	case "job_search":
		minID = "job_search"
		m.pushMinimized(MinimizedModal{
			Kind:         MinimizedJobSearch,
			RefID:        "job_search",
			TitleEN:      "Job Search & Vacancies",
			TitleRU:      "Поиск работы и вакансии",
			CareerCursor: m.CareerCursor,
		})
	case "credentials":
		minID = "credentials"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedCredentials,
			RefID:       "credentials",
			TitleEN:     "Licenses & Certifications",
			TitleRU:     "Лицензии и сертификаты",
			CredCursor:  m.CredCursor,
			CredShowAll: m.CredShowAll,
		})
	case "plans":
		minID = "plans"
		m.pushMinimized(MinimizedModal{
			Kind:        MinimizedPlans,
			RefID:       "plans",
			TitleEN:     "Plans & Insurance",
			TitleRU:     "Полисы и подписки",
			PlansCursor: m.PlansCursor,
		})
	case "dating":
		minID = "dating"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedDating,
			RefID:              "dating",
			TitleEN:            "Online Dating Profile",
			TitleRU:            "Анкета знакомств",
			DatingCursor:       m.DatingModalCursor,
			DatingEditPlatform: m.DatingEditPlatform,
			DatingEditIntent:   m.DatingEditIntent,
			DatingEditMinAge:   m.DatingEditMinAge,
			DatingEditMaxAge:   m.DatingEditMaxAge,
			DatingEditRadius:   m.DatingEditRadius,
			DatingEditBio:      m.DatingEditBio,
			DatingFilterHobby:  m.DatingFilterHobby,
			DatingFilterEdu:    m.DatingFilterEdu,
			DatingFilterFamily: m.DatingFilterFamily,
		})
	case "finance":
		minID = "finance"
		m.pushMinimized(MinimizedModal{
			Kind:                    MinimizedFinance,
			RefID:                   "household_finance",
			TitleEN:                 "Household Finances",
			TitleRU:                 "Семейный бюджет",
			FinanceCursor:           m.FinanceModalCursor,
			FinanceEditMode:         m.FinanceEditMode,
			FinanceEditSupporterID:  m.FinanceEditSupporterID,
			FinanceEditAllowancePct: m.FinanceEditAllowancePct,
		})
	case "dispute":
		minID = "dispute"
		m.pushMinimized(MinimizedModal{
			Kind:          MinimizedDispute,
			RefID:         "resolve_dispute",
			TitleEN:       "Active Dispute & Reconciliation",
			TitleRU:       "Конфликт и примирение",
			DisputeCursor: m.DisputeModalCursor,
		})
	case "contraception":
		minID = "contraception"
		m.pushMinimized(MinimizedModal{
			Kind:                    MinimizedContraception,
			RefID:                   "contraception",
			TitleEN:                 "Contraception & Family Planning",
			TitleRU:                 "Контрацепция и планирование",
			ContraceptionCursor:     m.ContraceptionModalCursor,
			ContraceptionEditStance: m.ContraceptionEditStance,
		})
	case "social_circles":
		minID = "social_circles"
		m.pushMinimized(MinimizedModal{
			Kind:                  MinimizedSocialCircles,
			RefID:                 "social_circles",
			TitleEN:               "Social Circles & Priorities",
			TitleRU:               "Круги общения и приоритеты",
			SocialCirclesCursor:   m.SocialCirclesCursor,
			SocialCirclesEditPrio: m.SocialCirclesEditPrio,
		})
	case "identity":
		minID = "identity"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedIdentity,
			RefID:             "identity_beliefs",
			TitleEN:           "Identity & Beliefs",
			TitleRU:           "Идентичность и убеждения",
			IdentityCursor:    m.IdentityModalCursor,
			IdentityRelIdx:    m.IdentityModalRelIdx,
			IdentityTransIdx:  m.IdentityModalTransIdx,
			IdentityGenderIdx: m.IdentityModalGenderIdx,
			IdentityNameIdx:   m.IdentityModalNameIdx,
		})
	case "family_plan":
		minID = "family_plan"
		m.pushMinimized(MinimizedModal{
			Kind:               MinimizedFamilyPlan,
			RefID:              "family_planning",
			TitleEN:            "Family Planning & Reproduction",
			TitleRU:            "Планирование семьи и репродукция",
			FamilyPlanCursor:   m.FamilyPlanModalCursor,
			FamilyPlanPrepIdx:  m.FamilyPlanPrepIdx,
			FamilyPlanIVFIdx:   m.FamilyPlanIVFIdx,
			FamilyPlanSurrIdx:  m.FamilyPlanSurrIdx,
			FamilyPlanAdoptIdx: m.FamilyPlanAdoptIdx,
		})
	case "estate":
		minID = "estate"
		m.pushMinimized(MinimizedModal{
			Kind:                     MinimizedEstateWills,
			RefID:                    "estate_wills",
			TitleEN:                  "Wills, Estate & Term Life",
			TitleRU:                  "Завещание, наследство и страховка",
			EstateCursor:             m.EstateModalCursor,
			EstatePresetIdx:          m.EstatePresetIdx,
			EstateHeirIdx:            m.EstateHeirIdx,
			EstateGuardIdx:           m.EstateGuardIdx,
			EstateTermTierIdx:        m.EstateTermTierIdx,
			EstateBizIdx:             m.EstateBizIdx,
			EstateBizHeirIdx:         m.EstateBizHeirIdx,
			EstateChildTrustIdx:      m.EstateChildTrustIdx,
			EstateCharityCauseIdx:    m.EstateCharityCauseIdx,
			EstateFoundationFocusIdx: m.EstateFoundationFocusIdx,
		})
	case "mobility":
		minID = "mobility"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedMobility,
			RefID:             "mobility_modal",
			TitleEN:           "Visas, Languages & Citizenship",
			TitleRU:           "Визы, языки и гражданство",
			MobilityTargetISO: m.MobilityTargetISO,
			MobilitySection:   m.MobilitySection,
			MobilityCursor:    m.MobilityCursor,
		})
	case "wedding":
		minID = "wedding"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedWedding,
			RefID:            "wedding_modal",
			TitleEN:          "Wedding & Ceremony Planner",
			TitleRU:          "Планировщик свадьбы",
			WeddingTargetID:  m.WeddingTargetID,
			WeddingCursor:    m.WeddingCursor,
			WeddingTierIdx:   m.WeddingTierIdx,
			WeddingHoneymoon: m.WeddingHoneymoon,
			WeddingPrenup:    m.WeddingPrenup,
		})
	case "travel":
		minID = "travel"
		m.pushMinimized(MinimizedModal{
			Kind:           MinimizedTravel,
			RefID:          "travel_modal",
			TitleEN:        "Global Travel & Passport Planner",
			TitleRU:        "Туризм и штампы в паспорте",
			TravelCursor:   m.TravelCursor,
			TravelStyleIdx: m.TravelStyleIdx,
			TravelCompIdx:  m.TravelCompIdx,
		})
	case "family_tree":
		minID = "family_tree"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedFamilyTree,
			RefID:            "family_tree_modal",
			TitleEN:          "Family Tree & Dynasty Lineage",
			TitleRU:          "Семейное древо и династия",
			FamilyTreeTab:    m.FamilyTreeTab,
			FamilyTreeCursor: m.FamilyTreeCursor,
		})
	case "bucket_list":
		minID = "bucket_list"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedBucketList,
			RefID:            "bucket_list_modal",
			TitleEN:          "Lifetime Bucket List",
			TitleRU:          "Список целей жизни",
			BucketListCursor: m.BucketListCursor,
		})
	case "autoinvest":
		minID = "autoinvest"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedAutoInvest,
			RefID:   "autoinvest_modal",
			TitleEN: "Auto-Invest Settings",
			TitleRU: "Настройка автоинвеста",
		})
	case "liquidation":
		minID = "liquidation"
		m.pushMinimized(MinimizedModal{
			Kind:                MinimizedLiquidation,
			RefID:               "liquidation_modal",
			TitleEN:             "Liquidate Shares",
			TitleRU:             "Продажа акций",
			LiquidationMarketID: m.LiquidationMarketID,
		})
	case "lifestyle":
		minID = "lifestyle"
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedLifestyle,
			RefID:           "lifestyle_modal",
			TitleEN:         "Lifestyle Tier",
			TitleRU:         "Уровень жизни",
			LifestyleCursor: m.LifestyleCursor,
		})
	case "status_inspector":
		minID = "status_inspector"
		m.pushMinimized(MinimizedModal{
			Kind:              MinimizedStatusInspector,
			RefID:             "status_inspector_modal",
			TitleEN:           "Vital & Status Inspector",
			TitleRU:           "Инспектор состояния",
			StatusModalTab:    m.StatusModalTab,
			StatusModalCursor: m.StatusModalCursor,
		})
	case "parenting":
		minID = "parenting"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedParenting,
			RefID:   "parenting_modal",
			TitleEN: "Active Parenting Hub",
			TitleRU: "Воспитание детей",
		})
	case "elder_care":
		minID = "elder_care"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedElderCare,
			RefID:   "elder_care_modal",
			TitleEN: "Elder Care Hub",
			TitleRU: "Уход за старшими",
		})
	case "education":
		minID = "education"
		m.pushMinimized(MinimizedModal{
			Kind:             MinimizedEducation,
			RefID:            "education",
			TitleEN:          fmt.Sprintf("University Enrollment (Step %d/4)", m.EduStep+1),
			TitleRU:          fmt.Sprintf("Поступление в вуз (Шаг %d/4)", m.EduStep+1),
			EduStep:          m.EduStep,
			EduTargetISO:     m.EduTargetISO,
			EduTierCursor:    m.EduTierCursor,
			EduFacultyCursor: m.EduFacultyCursor,
			EduUniCursor:     m.EduUniCursor,
			EduSpecCursor:    m.EduSpecCursor,
			EduMinorCursor:   m.EduMinorCursor,
			EduUseLoan:       m.EduUseLoan,
			EduPayMode:       m.EduPayMode,
		})
	case "opportunity":
		minID = "opportunity"
		oppID := m.ActiveOppID
		titleEN, titleRU := "Opportunity", "Возможность"
		if c := m.client(); c != nil {
			for _, o := range m.stateSummary().Opportunities {
				if o.ID == oppID {
					titleEN = c.RenderTextRef("en", o.Title)
					titleRU = c.RenderTextRef("ru", o.Title)
					break
				}
			}
		}
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedOpportunity,
			RefID:           oppID,
			TitleEN:         titleEN,
			TitleRU:         titleRU,
			OppChoiceCursor: m.OppChoiceCursor,
		})
		m.ActiveOppID = ""
	case "interrupt":
		intrs := m.stateSummary().PendingInterrupts
		if len(intrs) == 0 {
			return
		}
		minID = "interrupt"
		intr := intrs[0]
		titleEN, titleRU := "Event", "Событие"
		if c := m.client(); c != nil {
			titleEN = c.RenderTextRef("en", intr.Title)
			titleRU = c.RenderTextRef("ru", intr.Title)
		}
		m.pushMinimized(MinimizedModal{
			Kind:            MinimizedInterrupt,
			RefID:           intr.ID,
			TitleEN:         titleEN,
			TitleRU:         titleRU,
			InterruptCursor: m.InterruptCursor,
		})
	case "family_office":
		minID = "family_office"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedFamilyOffice,
			RefID:   "family_office",
			TitleEN: "Family Office",
			TitleRU: "Семейный офис",
		})
	case "remittance":
		minID = "remittance"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedRemittance,
			RefID:   "remittance",
			TitleEN: "Diaspora Remittances",
			TitleRU: "Переводы диаспоры",
		})
	case "secrets":
		minID = "secrets"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedSecrets,
			RefID:   "secrets",
			TitleEN: "Secrets & Espionage",
			TitleRU: "Тайны и разведка",
		})
	case "visa_matrix":
		minID = "visa_matrix"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedVisaMatrix,
			RefID:   "visa_matrix",
			TitleEN: "Visa & Mobility Matrix",
			TitleRU: "Матрица виз и мобильности",
		})
	case "city_compare":
		minID = "city_compare"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedCityCompare,
			RefID:   "city_compare",
			TitleEN: "City Comparison",
			TitleRU: "Сравнение городов",
		})
	case "tax_fire_sim":
		minID = "tax_fire_sim"
		m.pushMinimized(MinimizedModal{
			Kind:    MinimizedTaxFIRESim,
			RefID:   "tax_fire_sim",
			TitleEN: "Tax & FIRE Planner",
			TitleRU: "Налоговый планировщик",
		})
	case "business_levers":
		minID = "business_levers"
		titleEN := m.trLang("en", "ui.tui.biz_levers.title_short")
		if titleEN == "" {
			titleEN = "Business Levers"
		}
		titleRU := m.trLang("ru", "ui.tui.biz_levers.title_short")
		if titleRU == "" {
			titleRU = titleEN
		}
		m.pushMinimized(MinimizedModal{
			Kind:                MinimizedBusinessLevers,
			RefID:               "business_levers",
			TitleEN:             titleEN,
			TitleRU:             titleRU,
			BizLeversBizID:      m.BizLeversBizID,
			BizLeversCursor:     m.BizLeversCursor,
			BizLeversHeadcount:  m.BizLeversHeadcount,
			BizLeversHasGM:      m.BizLeversHasGM,
			BizLeversPricing:    m.BizLeversPricing,
			BizLeversMarketing:  m.BizLeversMarketing,
			BizLeversReinvest:   m.BizLeversReinvest,
			BizCapitalPresetIdx: m.BizCapitalPresetIdx,
		})
	default:
		return
	}
	if minID != "" {
		if mod := m.modalAdapter(minID); mod != nil {
			m.ensureDock().Park(mod)
		}
		m.ensureStack().PopByID(minID)
	}
	m.resetModalPaneScrolls()
	m.clearHits()
	m.SetToast(kit.PickLang(ru,
		"Decision paused — inspect any tab, then resume from [1] Life Dock or HUD.",
		"Решение свернуто — можно осмотреть вкладки, затем вернуться из [1] Жизнь или HUD."),

		ToastInfo)
}

// ReopenMinimizedModal restores the minimized decision modal at index idx with exact prior step/cursor.
func (m *Model) ReopenMinimizedModal(idx int) {
	if len(m.MinimizedModals) == 0 {
		return
	}
	idx = kit.ClampInt(idx, 0, len(m.MinimizedModals)-1)
	mm := m.MinimizedModals[idx]
	m.MinimizedModals = append(m.MinimizedModals[:idx], m.MinimizedModals[idx+1:]...)
	if modID := minimizedModalID(mm.Kind); modID != "" {
		m.ensureDock().TakeByID(modID)
	}
	m.Playing = false
	m.ClearToast()
	m.resetModalPaneScrolls()
	m.clearHits()

	switch mm.Kind {
	case MinimizedInterrupt:
		st := m.stateSummary()
		if len(st.PendingInterrupts) > 0 {
			m.InterruptCursor = kit.ClampInt(mm.InterruptCursor, 0, max(len(st.PendingInterrupts[0].Choices)-1, 0))
			m.openModal("interrupt")
		}
	case MinimizedOpportunity:
		exists := false
		for _, o := range m.stateSummary().Opportunities {
			if o.ID == mm.RefID {
				exists = true
				break
			}
		}
		if exists {
			m.ActiveOppID = mm.RefID
			m.OppChoiceCursor = mm.OppChoiceCursor
			m.openModal("opportunity")
		}
	case MinimizedPreview:
		if mm.Cmd != nil {
			cp := *mm.Cmd
			m.PendingCmd = &cp
			prev := m.client().Preview(m.Lang, cp)
			m.ActivePreview = &prev
			m.openModal("preview")
		}
	case MinimizedEducation:
		m.EduStep = mm.EduStep
		m.EduTargetISO = mm.EduTargetISO
		m.EduTierCursor = mm.EduTierCursor
		m.EduFacultyCursor = mm.EduFacultyCursor
		m.EduUniCursor = mm.EduUniCursor
		m.EduSpecCursor = mm.EduSpecCursor
		m.EduMinorCursor = mm.EduMinorCursor
		m.EduUseLoan = mm.EduUseLoan
		m.EduPayMode = mm.EduPayMode
		m.openModal("education")
	case MinimizedMortgage:
		m.MortPresetCursor = mm.MortPresetCursor
		m.MortIsPrimary = mm.MortIsPrimary
		m.MortPropClass = mm.MortPropClass
		m.MortPropTier = mm.MortPropTier
		m.MortRateType = mm.MortRateType
		m.MortTermMonths = mm.MortTermMonths
		m.MortCityID = mm.MortCityID
		m.MortCityDefID = mm.MortCityDefID
		m.MortCityCursor = mm.MortCityCursor
		m.MortUseMode = mm.MortUseMode
		m.MortJointSpouse = mm.MortJointSpouse
		m.MortDistressed = mm.MortDistressed
		m.MortNotice = ""
		m.openModal("mortgage")
	case MinimizedHousing:
		m.HousingCursor = mm.HousingCursor
		m.HousingNotice = ""
		m.openModal("housing")
	case MinimizedCredit:
		m.CreditCursor = mm.CreditCursor
		m.CreditRefiRateType = mm.CreditRefiRateType
		m.CreditRefiTermMonths = mm.CreditRefiTermMonths
		m.CreditNotice = ""
		m.openModal("credit")
	case MinimizedRetirement:
		m.RetirementCursor = mm.RetirementCursor
		m.RetirementNotice = ""
		m.openModal("retirement")
	case MinimizedCrime:
		m.CrimeCursor = mm.CrimeCursor
		m.CrimeTab = mm.CrimeTab
		m.CrimeLaunderMode = mm.CrimeLaunderMode
		m.CrimeConvCursor = mm.CrimeConvCursor
		m.CrimeCrewRoleIdx = mm.CrimeCrewRoleIdx
		m.CrimeBribeRoleIdx = mm.CrimeBribeRoleIdx
		m.CivilRetainCounsel = mm.CivilRetainCounsel
		m.CrimeNotice = ""
		m.openModal("crime")
	case MinimizedCivic:
		m.CivicCursor = mm.CivicCursor
		m.CivicTab = mm.CivicTab
		m.CivicNotice = ""
		m.openModal("civic")
	case MinimizedJobSearch:
		m.CareerCursor = mm.CareerCursor
		m.JobModalNotice = ""
		m.openModal("job_search")
	case MinimizedCredentials:
		m.CredCursor = mm.CredCursor
		m.CredShowAll = mm.CredShowAll
		m.CredModalNotice = ""
		m.openModal("credentials")
	case MinimizedPlans:
		m.PlansCursor = mm.PlansCursor
		m.PlansModalNotice = ""
		m.openModal("plans")
	case MinimizedDating:
		m.DatingModalCursor = mm.DatingCursor
		m.DatingEditPlatform = mm.DatingEditPlatform
		m.DatingEditIntent = mm.DatingEditIntent
		m.DatingEditMinAge = mm.DatingEditMinAge
		m.DatingEditMaxAge = mm.DatingEditMaxAge
		m.DatingEditRadius = mm.DatingEditRadius
		m.DatingEditBio = mm.DatingEditBio
		m.DatingFilterHobby = mm.DatingFilterHobby
		m.DatingFilterEdu = mm.DatingFilterEdu
		m.DatingFilterFamily = mm.DatingFilterFamily
		m.DatingModalNotice = ""
		m.openModal("dating")
	case MinimizedFinance:
		m.FinanceModalCursor = mm.FinanceCursor
		m.FinanceEditMode = mm.FinanceEditMode
		m.FinanceEditSupporterID = mm.FinanceEditSupporterID
		m.FinanceEditAllowancePct = mm.FinanceEditAllowancePct
		m.FinanceModalNotice = ""
		m.openModal("finance")
	case MinimizedDispute:
		m.DisputeModalCursor = mm.DisputeCursor
		m.DisputeModalNotice = ""
		m.openModal("dispute")
	case MinimizedContraception:
		m.ContraceptionModalCursor = mm.ContraceptionCursor
		m.ContraceptionEditStance = mm.ContraceptionEditStance
		m.ContraceptionModalNotice = ""
		m.openModal("contraception")
	case MinimizedSocialCircles:
		m.SocialCirclesCursor = mm.SocialCirclesCursor
		m.SocialCirclesEditPrio = mm.SocialCirclesEditPrio
		m.SocialCirclesNotice = ""
		m.openModal("social_circles")
	case MinimizedIdentity:
		m.IdentityModalCursor = mm.IdentityCursor
		m.IdentityModalRelIdx = mm.IdentityRelIdx
		m.IdentityModalTransIdx = mm.IdentityTransIdx
		m.IdentityModalGenderIdx = mm.IdentityGenderIdx
		m.IdentityModalNameIdx = mm.IdentityNameIdx
		m.IdentityModalNotice = ""
		m.openModal("identity")
	case MinimizedFamilyPlan:
		m.FamilyPlanModalCursor = mm.FamilyPlanCursor
		m.FamilyPlanPrepIdx = mm.FamilyPlanPrepIdx
		m.FamilyPlanIVFIdx = mm.FamilyPlanIVFIdx
		m.FamilyPlanSurrIdx = mm.FamilyPlanSurrIdx
		m.FamilyPlanAdoptIdx = mm.FamilyPlanAdoptIdx
		m.FamilyPlanNotice = ""
		m.openModal("family_plan")
	case MinimizedEstateWills:
		m.EstateModalCursor = mm.EstateCursor
		m.EstatePresetIdx = mm.EstatePresetIdx
		m.EstateHeirIdx = mm.EstateHeirIdx
		m.EstateGuardIdx = mm.EstateGuardIdx
		m.EstateTermTierIdx = mm.EstateTermTierIdx
		m.EstateBizIdx = mm.EstateBizIdx
		m.EstateBizHeirIdx = mm.EstateBizHeirIdx
		m.EstateChildTrustIdx = mm.EstateChildTrustIdx
		m.EstateCharityCauseIdx = mm.EstateCharityCauseIdx
		m.EstateFoundationFocusIdx = mm.EstateFoundationFocusIdx
		m.EstateNotice = ""
		m.openModal("estate")
	case MinimizedMobility:
		m.MobilityTargetISO = mm.MobilityTargetISO
		m.MobilitySection = mm.MobilitySection
		m.MobilityCursor = mm.MobilityCursor
		m.MobilityNotice = ""
		m.openModal("mobility")
	case MinimizedWedding:
		m.WeddingTargetID = mm.WeddingTargetID
		m.WeddingCursor = mm.WeddingCursor
		m.WeddingTierIdx = mm.WeddingTierIdx
		m.WeddingHoneymoon = mm.WeddingHoneymoon
		m.WeddingPrenup = mm.WeddingPrenup
		m.WeddingNotice = ""
		m.openModal("wedding")
	case MinimizedTravel:
		m.TravelCursor = mm.TravelCursor
		m.TravelStyleIdx = mm.TravelStyleIdx
		m.TravelCompIdx = mm.TravelCompIdx
		m.TravelNotice = ""
		m.openModal("travel")
	case MinimizedFamilyTree:
		m.FamilyTreeTab = mm.FamilyTreeTab
		m.FamilyTreeCursor = mm.FamilyTreeCursor
		m.FamilyTreeReturnToEnd = false
		m.openModal("family_tree")
	case MinimizedBucketList:
		m.BucketListCursor = mm.BucketListCursor
		m.BucketListReturnToEnd = false
		m.openModal("bucket_list")
	case MinimizedAutoInvest:
		m.openModal("autoinvest")
	case MinimizedLiquidation:
		m.LiquidationMarketID = mm.LiquidationMarketID
		m.LiquidationCursor = 0
		m.openModal("liquidation")
	case MinimizedLifestyle:
		m.LifestyleCursor = mm.LifestyleCursor
		m.openModal("lifestyle")
	case MinimizedStatusInspector:
		m.StatusModalTab = mm.StatusModalTab
		m.StatusModalCursor = mm.StatusModalCursor
		m.openModal("status_inspector")
	case MinimizedParenting:
		m.openModal("parenting")
	case MinimizedElderCare:
		m.openModal("elder_care")
	case MinimizedFamilyOffice:
		m.openModal("family_office")
	case MinimizedRemittance:
		m.openModal("remittance")
	case MinimizedSecrets:
		m.openModal("secrets")
	case MinimizedVisaMatrix:
		m.openModal("visa_matrix")
	case MinimizedCityCompare:
		m.openModal("city_compare")
	case MinimizedTaxFIRESim:
		m.openModal("tax_fire_sim")
	case MinimizedBusinessLevers:
		m.BizLeversBizID = mm.BizLeversBizID
		m.BizLeversCursor = mm.BizLeversCursor
		m.BizLeversHeadcount = mm.BizLeversHeadcount
		m.BizLeversHasGM = mm.BizLeversHasGM
		m.BizLeversPricing = mm.BizLeversPricing
		m.BizLeversMarketing = mm.BizLeversMarketing
		m.BizLeversReinvest = mm.BizLeversReinvest
		m.BizCapitalPresetIdx = mm.BizCapitalPresetIdx
		m.BizLeversNotice = ""
		m.openModal("business_levers")
	}
}

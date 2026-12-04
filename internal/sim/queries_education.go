package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// SpecializationOptionRow describes one selectable narrow sub-specialization inside a Faculty.
type SpecializationOptionRow struct {
	ID   string
	Name string
}

// FacultyOptionRow describes one selectable ISCED-F academic faculty for the Education Enrollment picker.
type FacultyOptionRow struct {
	ID              string
	ISCEDFCode      string
	Name            string
	ShortName       string
	AllowedTiers    []string
	TuitionMult     float64
	DurationMult    float64
	Specializations []SpecializationOptionRow
}

// DegreeOptionRow describes one country-localized degree tier for the Education Enrollment picker.
type DegreeOptionRow struct {
	Tier             string
	FullName         string
	ShortName        string
	DurationMonths   int
	DurationText     string
	EstTuitionLocal  kernel.Amount
	EstTuitionText   string
	CanUseLoan       bool
	LoanMonthlyText  string
	AlreadyEnrolled  bool
	Eligible         bool
	PrerequisiteText string
}

// EducationCatalogView projects all country-localized degree tiers, faculties, specializations,
// scholarship grants, and student loan eligibility for the interactive TUI Education Enrollment modal.
type EducationCatalogView struct {
	CountryISO3           string
	Currency              kernel.ResourceID
	CurrencySymbol        string
	CreditScore           float64
	CanUseLoan            bool
	EnrolledDegree        string
	HasScholarshipVoucher bool
	ScholarshipVoucherPct float64
	Degrees               []DegreeOptionRow
	Faculties             []FacultyOptionRow
}

// FormatCareerGradeBadge returns the clean localized human-readable seniority/branch badge (ZERO [L1..L5] tokens!).
// Examples: "[IC · Staff]", "[Mgmt · Director]", "[Entry]", "[Спец. · Ведущий]", "[Упр. · Директор]".
func (e *Engine) FormatCareerGradeBadge(lang, branch, gradeKey string) string {
	if gradeKey == "" {
		gradeKey = "middle"
	}
	gradeTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.grade."+gradeKey, nil))
	switch branch {
	case modern.BranchIC:
		brTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.branch.ic", nil))
		return fmt.Sprintf("[%s · %s]", brTxt, gradeTxt)
	case modern.BranchManagement:
		brTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.branch.management", nil))
		return fmt.Sprintf("[%s · %s]", brTxt, gradeTxt)
	default:
		return "[" + gradeTxt + "]"
	}
}

// FormatEarnedDegreeLabel renders an EarnedDegree with its authentic awarding-country title,
// faculty short label, specialization (when selected), and optional minor.
func (e *Engine) FormatEarnedDegreeLabel(lang string, deg modern.EarnedDegree, hasMeister bool) string {
	iso := deg.CountryISO3
	if iso == "" {
		iso = "USA"
	}
	if hasMeister && deg.Tier == modern.DegreeVocational && iso == "DEU" &&
		(deg.MajorID == "applied_trades" || deg.MajorID == "elec_energy_eng" || deg.MajorID == "civil_mech_eng") {
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.natdeg.deu.meister.short", nil))
	}
	_, shortKey := modern.DegreeLocaleKeys(iso, deg.Tier, deg.MajorID)
	title := e.RenderTextRef(lang, kernel.NewTextRef(shortKey, nil))
	if deg.MajorID != "" && deg.MajorID != "general" && e.Bundle != nil {
		if fac, ok := e.Bundle.Faculties[deg.MajorID]; ok {
			detail := e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil))
			if deg.SpecializationID != "" {
				for _, sp := range fac.Specializations {
					if sp.ID == deg.SpecializationID {
						detail += " · " + e.RenderTextRef(lang, kernel.NewTextRef(sp.NameKey, nil))
						break
					}
				}
			}
			if deg.MinorMajorID != "" {
				if mFac, okM := e.Bundle.Faculties[deg.MinorMajorID]; okM {
					detail += " + " + e.RenderTextRef(lang, kernel.NewTextRef(mFac.ShortKey, nil))
				}
			}
			return fmt.Sprintf("%s (%s)", title, detail)
		}
	}
	return title
}

// QueryEducationCatalog builds the country-localized higher-education picker catalog for the active actor.
func (e *Engine) QueryEducationCatalog(lang string) EducationCatalogView {
	v := EducationCatalogView{CountryISO3: "USA", Currency: kernel.ReserveCurrency, CurrencySymbol: "$"}
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 || e.Bundle == nil {
		return v
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return v
	}
	v.CreditScore = actor.BaseStats["core:stat:credit_score"]
	v.CanUseLoan = v.CreditScore >= 620
	v.EnrolledDegree = pc.EnrolledDegree
	if pc.ScholarshipVoucherPct > 0 && ws.Clock.Tick <= pc.ScholarshipVoucherExpires {
		v.HasScholarshipVoucher = true
		v.ScholarshipVoucherPct = pc.ScholarshipVoucherPct
	}

	var cc modern.CountryComponent
	hasCC := false
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		cc, hasCC, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	}
	if !hasCC {
		cc = modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, NeutralRate: 0.03}
	}
	v.CountryISO3 = cc.ISO3
	v.Currency = cc.Currency
	v.CurrencySymbol = e.currencySymbol(cc.Currency)

	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	redenom := ws.RedenomFactor[cc.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scale := cc.CPIIndex / redenom
	if scale < 0.001 {
		scale = 1.0
	}
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	loanRate := cc.NeutralRate + 0.02
	if loanRate < 0.02 {
		loanRate = 0.04
	}
	ru := lang == "ru"
	perMo := "/mo"
	if ru {
		perMo = "/мес."
	}

	activeTags := e.actorActiveCredTags(ws, actor, cc.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, cc.ISO3)
	hasBachelors := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", cc.ISO3, hasMeister)
	hasMastersOrProf := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeMasters, "", cc.ISO3, hasMeister) ||
		modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", cc.ISO3, hasMeister)

	for _, tier := range modern.AllDegreeTiers() {
		spec, ok := modern.DegreeSpecFor(tier)
		if !ok {
			continue
		}
		sampleMajor := "cs_ict"
		switch tier {
		case modern.DegreeProfessional:
			sampleMajor = "medicine_clinical"
		case modern.DegreeMBA:
			sampleMajor = "economics_finance"
		}
		eligible := true
		prereqTxt := ""
		switch tier {
		case modern.DegreeMasters, modern.DegreeMBA:
			if !hasBachelors {
				eligible = false
				if ru {
					prereqTxt = "Нужен диплом: Бакалавр"
				} else {
					prereqTxt = "Requires: Bachelor's"
				}
			}
		case modern.DegreeProfessional:
			if modern.ProfessionalRequiresBachelors(cc.ISO3, sampleMajor) && !hasBachelors {
				eligible = false
				if ru {
					prereqTxt = "Нужен диплом: Бакалавр"
				} else {
					prereqTxt = "Requires: Bachelor's"
				}
			}
		case modern.DegreePhD:
			if !hasMastersOrProf {
				eligible = false
				if ru {
					prereqTxt = "Нужен диплом: Магистр / Специалист"
				} else {
					prereqTxt = "Requires: Master's"
				}
			}
		}
		fullKey, shortKey := modern.DegreeLocaleKeys(cc.ISO3, tier, sampleMajor)
		durMo := modern.CountryDegreeDurationMonths(cc.ISO3, tier, sampleMajor)
		ctryMult := modern.CountryTuitionMultiplier(cc.ISO3, tier)
		disc := modern.ScholarshipDiscount(pc.Innate, pc.CongenitalTraits, edu, spec.MinEducation)
		if v.HasScholarshipVoucher && v.ScholarshipVoucherPct > disc {
			disc = v.ScholarshipVoucherPct
			if disc > 1.0 {
				disc = 1.0
			}
		}
		tuition := kernel.Amount(math.Round(float64(spec.TuitionUSD) * ctryMult * fx * scale * (1.0 - disc)))
		if tuition < 0 {
			tuition = 0
		}
		pmt := modern.ComputeMonthlyLoanPayment(tuition, loanRate, 120)
		tTxt := e.FormatDisplayMoney(tuition, cc.Currency)
		if tuition == 0 {
			zeroTxt := e.FormatDisplayMoney(0, cc.Currency)
			if v.HasScholarshipVoucher {
				if ru {
					tTxt = "Грант -100% (" + zeroTxt + ")"
				} else {
					tTxt = "Grant -100% (" + zeroTxt + ")"
				}
			} else if ru {
				tTxt = "Грант (" + zeroTxt + ")"
			} else {
				tTxt = "Scholarship (" + zeroTxt + ")"
			}
		}
		v.Degrees = append(v.Degrees, DegreeOptionRow{
			Tier:             tier,
			FullName:         e.RenderTextRef(lang, kernel.NewTextRef(fullKey, nil)),
			ShortName:        e.RenderTextRef(lang, kernel.NewTextRef(shortKey, nil)),
			DurationMonths:   durMo,
			DurationText:     FormatHumanDuration(durMo, lang),
			EstTuitionLocal:  tuition,
			EstTuitionText:   tTxt,
			CanUseLoan:       v.CanUseLoan && tuition > 0,
			LoanMonthlyText:  e.FormatDisplayMoney(pmt, cc.Currency) + perMo,
			AlreadyEnrolled:  pc.EnrolledDegree == tier,
			Eligible:         eligible,
			PrerequisiteText: prereqTxt,
		})
	}

	facList := slices.Clone(e.Bundle.FacultyList())
	slices.SortFunc(facList, func(a, b modern.FacultyDef) int {
		aCore := 1
		if a.PackTier == "core" {
			aCore = 0
		}
		bCore := 1
		if b.PackTier == "core" {
			bCore = 0
		}
		if n := cmp.Compare(aCore, bCore); n != 0 {
			return n
		}
		return cmp.Compare(a.ID, b.ID)
	})
	for _, fac := range facList {
		specs := make([]SpecializationOptionRow, 0, len(fac.Specializations))
		for _, sp := range fac.Specializations {
			specs = append(specs, SpecializationOptionRow{
				ID:   sp.ID,
				Name: e.RenderTextRef(lang, kernel.NewTextRef(sp.NameKey, nil)),
			})
		}
		v.Faculties = append(v.Faculties, FacultyOptionRow{
			ID:              fac.ID,
			ISCEDFCode:      fac.ISCEDFCode,
			Name:            e.RenderTextRef(lang, kernel.NewTextRef(fac.NameKey, nil)),
			ShortName:       e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil)),
			AllowedTiers:    slices.Clone(fac.AllowedTiers),
			TuitionMult:     fac.TuitionMult,
			DurationMult:    fac.DurationMult,
			Specializations: specs,
		})
	}
	return v
}

func (*Engine) formatDynamicCareerInterruptEffects(lang, storyletID, choiceID string) string {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	switch storyletID {
	case modern.StoryletJobInterviewScreen:
		switch choiceID {
		case "prepare_thoroughly":
			return pick("+12% panel odds next month · +6 Stress", "+12% шанс на интервью в след. мес. · +6 Стресс")
		case "wing_it":
			return pick("Proceed to panel next month · +2 Stress", "Перейти к интервью в след. мес. · +2 Стресс")
		case "decline_invite":
			return pick("Decline invite · Stay searching (2m cooldown)", "Отказаться · Поиск продолжится (пауза 2 мес.)")
		}
	case modern.StoryletJobInterviewPanel:
		switch choiceID {
		case "deep_dive_pitch":
			return pick("+8% for IC/high-INT · +5 Stress · Pass -> Offer", "+8% для Спец./ИНТ · +5 Стресс · Успех -> Оффер")
		case "leadership_pitch":
			return pick("+8% for Mgmt/high-CHA · +4 Stress · Pass -> Offer", "+8% для Упр./ХАР · +4 Стресс · Успех -> Оффер")
		case "steady_textbook":
			return pick("Steady low-strain walkthrough · +2 Stress", "Спокойный разбор с низкой нагрузкой · +2 Стресс")
		}
	case modern.StoryletJobInterviewOffer:
		switch choiceID {
		case "accept_offer":
			return pick("Sign immediately at offered salary · Ends Job Search", "Подписать контракт сразу · Завершит поиск работы")
		case "negotiate_comp":
			return pick("Roll for +12% pay & +2 Rep (small rescind risk)", "Шанс на +12% оклада и +2 Реп. (риск отзыва)")
		case "decline_offer":
			return pick("+1 Reputation · Keep searching", "+1 Репутация · Продолжить поиск")
		}
	case modern.StoryletCareerPromoFork:
		switch choiceID {
		case "choose_ic":
			return pick("Promote along Individual Contributor (IC) track", "Повышение по ветке специалиста (Спец.)")
		case "choose_mgmt":
			return pick("Promote along Management & Leadership track", "Повышение по управленческой ветке (Упр.)")
		case "stay_raise":
			return pick("+7% retention raise in current role · -3 Stress", "Прибавка +7% на текущей роли · -3 Стресс")
		}
	case modern.StoryletCareerLayoffNotice:
		switch choiceID {
		case "accept_severance_hunt":
			return pick("Monthly severance/garden leave · Job Search ON · +8 Stress", "Ежемесячное пособие · Поиск работы ВКЛ · +8 Стресс")
		case "take_lump_sum":
			return pick("85% upfront lump-sum cash · Job Search ON · +9 Stress", "85% компенсации сразу · Поиск работы ВКЛ · +9 Стресс")
		case "negotiate_transfer":
			return pick("Roll: keep job (-10% pay) or +2m extra severance", "Шанс сохранить работу (-10% оклада) или +2 мес. выплат")
		case "paid_recovery_break":
			return pick("Monthly severance · Focus: Rest & Recharge · +3 Stress", "Ежемесячное пособие · Фокус: Отдых · +3 Стресс")
		}
	}
	return ""
}

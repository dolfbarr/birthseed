package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func (e *Engine) monthlyIncomeAndTaxLocal(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	residenceCC modern.CountryComponent,
) (incomeLocal, taxLocal kernel.Amount) {
	incomeLocal, taxLocal, _ = e.monthlyIncomeAndTaxBreakdownLocal(ws, ws.ActiveActorID, pc, car, residenceCC)
	return incomeLocal, taxLocal
}

func (e *Engine) monthlyIncomeAndTaxBreakdownLocal(
	ws *kernel.WorldState,
	actorID kernel.EntityID,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	residenceCC modern.CountryComponent,
) (incomeLocal, taxLocal, churchTaxLocal kernel.Amount) {
	incomeLocal = modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, residenceCC.Currency)
	if ws == nil || incomeLocal <= 0 {
		return incomeLocal, 0, 0
	}
	taxPC := pc
	if taxPC.TaxResidencyCountryID == 0 {
		taxPC.TaxResidencyCountryID = pc.ResidenceCountryID
	}
	bd := modern.EstimateIncomeTaxBreakdown(ws, e.Components, actorID, taxPC, car.Currency, car.MonthlySalary, true, car.EmployerCountryID)
	pitCcy := bd.HostPITLocal + bd.USResidualLocal
	taxLocal = modern.ConvertCurrencyFX(ws, pitCcy, car.Currency, residenceCC.Currency)
	churchTaxLocal = modern.ConvertCurrencyFX(ws, bd.ChurchTaxLocal, car.Currency, residenceCC.Currency)
	return incomeLocal, taxLocal, churchTaxLocal
}

func (e *Engine) monthlyPayrollPensionLocal(
	ws *kernel.WorldState,
	pc modern.PersonComponent,
	car modern.CareerComponent,
	residenceCC modern.CountryComponent,
) kernel.Amount {
	if ws == nil || car.EmployerID == 0 || car.MonthlySalary <= 0 {
		return 0
	}
	taxCC := residenceCC
	taxCtyID := pc.ResidenceCountryID
	if pc.TaxResidencyCountryID != 0 {
		if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](taxEnt, e.Components, modern.CompCountry); ok {
				taxCC = cc
				taxCtyID = pc.TaxResidencyCountryID
			}
		}
	}
	if !modern.HasHydratedPension(taxCC) || taxCC.PensionEmpRate <= 0 {
		return 0
	}
	contribBase := modern.ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, taxCC.Currency)
	if med := modern.CountryCityScaledMedianWage(ws, e.Components, taxCtyID, taxCC); med > 0 && contribBase > med*3 {
		contribBase = med * 3
	}
	bps := int64(math.Round(taxCC.PensionEmpRate * 10_000))
	amtTaxCcy, _ := kernel.MulDiv(contribBase, bps, 10_000)
	return modern.ConvertCurrencyFX(ws, amtTaxCcy, taxCC.Currency, residenceCC.Currency)
}

func (e *Engine) trackHasUnrecertifiedLicense(actor *kernel.Entity, trackID string, activeTags []string, workISO3 string) bool {
	if e == nil || e.Bundle == nil || e.State == nil || actor == nil || trackID == "" {
		return false
	}
	itemIDs := make([]string, 0, len(e.Bundle.Items))
	for id := range e.Bundle.Items {
		itemIDs = append(itemIDs, id)
	}
	slices.Sort(itemIDs)
	for _, c := range e.Bundle.CareerList() {
		if c.TrackID != trackID || c.RequiredCredTag == "" || slices.Contains(activeTags, c.RequiredCredTag) {
			continue
		}
		for _, id := range itemIDs {
			it := e.Bundle.Items[id]
			if !it.JurisdictionScoped || !slices.Contains(it.GrantedTags, c.RequiredCredTag) {
				continue
			}
			if _, ic, has := e.findOwnedItemByDef(e.State, actor.ID, it.ID); has && ic.JurisdictionISO3 != "" &&
				!modern.EvaluateLicenseReciprocity(ic.JurisdictionISO3, workISO3, it.ID).AutomaticRecognition {
				return true
			}
		}
	}
	return false
}

func (e *Engine) buildJobSearchFilterHint(
	lang string,
	actor *kernel.Entity,
	trackID, trackText string,
	earned []modern.EarnedDegree,
	legacy []string,
	activeTags []string,
	workISO3 string,
	hasMeister bool,
) string {
	if e.Bundle == nil {
		return ""
	}
	missingLicTag := ""
	missingDegTier := ""
	missingDegMajor := ""
	for _, c := range e.Bundle.CareerList() {
		if c.TrackID != trackID {
			continue
		}
		if c.RequiredCredTag != "" && !slices.Contains(activeTags, c.RequiredCredTag) && missingLicTag == "" {
			missingLicTag = c.RequiredCredTag
		}
		if c.RequiredDegree != "" && !modern.SatisfiesAnyRequiredMajor(earned, legacy, c.RequiredDegree, c.RequiredMajors, workISO3, hasMeister) && missingDegTier == "" {
			missingDegTier = c.RequiredDegree
			if len(c.RequiredMajors) > 0 {
				missingDegMajor = c.RequiredMajors[0]
			} else {
				missingDegMajor = modern.PrimaryMajorForTrack(trackID)
			}
		}
	}
	if missingLicTag != "" {
		licName := missingLicTag
		needsRecert := false
		itemIDs := make([]string, 0, len(e.Bundle.Items))
		for id := range e.Bundle.Items {
			itemIDs = append(itemIDs, id)
		}
		slices.Sort(itemIDs)
		for _, id := range itemIDs {
			it := e.Bundle.Items[id]
			if slices.Contains(it.GrantedTags, missingLicTag) {
				licName = e.RenderTextRef(lang, kernel.NewTextRef(it.NameKey, nil))
				if actor != nil && e.State != nil && it.JurisdictionScoped {
					if _, ic, has := e.findOwnedItemByDef(e.State, actor.ID, id); has && ic.JurisdictionISO3 != "" && !modern.EvaluateLicenseReciprocity(ic.JurisdictionISO3, workISO3, id).AutomaticRecognition {
						needsRecert = true
					}
				}
				break
			}
		}
		if needsRecert {
			return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_recert", map[string]kernel.ParamValue{
				"License": kernel.StrParam(licName),
				"Country": kernel.StrParam(e.countryDisplayNameByISO3(lang, workISO3)),
				"Track":   kernel.StrParam(trackText),
			}))
		}
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_license", map[string]kernel.ParamValue{
			"License": kernel.StrParam(licName),
			"Track":   kernel.StrParam(trackText),
		}))
	}
	if missingDegTier != "" {
		if missingDegMajor == "" {
			missingDegMajor = modern.PrimaryMajorForTrack(trackID)
		}
		_, degShort := modern.DegreeLocaleKeys(workISO3, missingDegTier, missingDegMajor)
		degName := e.RenderTextRef(lang, kernel.NewTextRef(degShort, nil))
		return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_degree", map[string]kernel.ParamValue{
			"Degree": kernel.StrParam(degName),
			"Track":  kernel.StrParam(trackText),
		}))
	}
	return e.RenderTextRef(lang, kernel.NewTextRef("modern.job_filter.hint_experience", map[string]kernel.ParamValue{
		"Track": kernel.StrParam(trackText),
	}))
}

// QueryWorld projects Tab 4 (Macro Economies & Cities).
func (e *Engine) monthlyPassiveIncomeLocal(ws *kernel.WorldState, actor *kernel.Entity, residenceCC modern.CountryComponent) kernel.Amount {
	if e == nil || ws == nil || actor == nil {
		return 0
	}
	targetCcy := residenceCC.Currency
	if targetCcy == "" {
		targetCcy = kernel.ReserveCurrency
	}
	var total kernel.Amount
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindProperty:
			prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
			if !ok {
				continue
			}
			useMode := modern.NormalizePropertyUseMode(prop)
			if useMode == modern.PropUsePrimary || useMode == modern.PropUseRenovating || prop.OccupiedByBusinessID != 0 || prop.VacantMonths > 0 || prop.TenantEvictionActive {
				continue
			}
			if useMode == modern.PropUseVacation && !prop.ManagedByAgency {
				continue
			}
			rentIdx := 1.0
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				if city, hasCity, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); hasCity && city.RentIndex > 0 {
					rentIdx = city.RentIndex
				}
			}
			total += e.estimatePropertyNetRentLocal(ws, prop, rentIdx, targetCcy)
		case kernel.KindMarket:
			millis := int64(math.Round(edge.Meta["qty_millis"]))
			if millis <= 0 {
				millis = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if millis <= 0 {
				continue
			}
			mc, ok, _ := kernel.GetComponent[modern.MarketComponent](ent, e.Components, modern.CompMarket)
			if !ok || mc.QuarterlyDividend <= 0 || modern.IsNonDividendAssetClass(modern.NormalizeMarketAssetClass(mc)) {
				continue
			}
			div := mc.QuarterlyDividend
			if mc.Price > 0 && div > mc.Price/10 {
				div = mc.Price / 10
			}
			if qPay, err := kernel.MulDiv(div, millis, 3000); err == nil && qPay > 0 {
				total += modern.ConvertCurrencyFX(ws, qPay, mc.Currency, targetCcy)
			}
		default:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 && dep.AnnualRate > 0 {
				monthlyBps := int64(math.Round((dep.AnnualRate / 12.0) * 100_000.0))
				if cpn, err := kernel.MulDiv(dep.Principal, monthlyBps, 100_000); err == nil && cpn > 0 {
					total += modern.ConvertCurrencyFX(ws, cpn, dep.Currency, targetCcy)
				}
				continue
			}
			bond, ok, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond)
			if !ok || bond.Principal <= 0 || bond.MoratoriumUntilTick > ws.Clock.Tick {
				continue
			}
			rate := bond.CouponRate
			if rate <= 0 {
				rate = bond.YieldRate
			}
			if rate <= 0 {
				if cEnt := ws.Entities.Get(bond.CountryID); cEnt != nil {
					if r := cEnt.BaseStats["modern:stat:policy_rate"]; r > 0 {
						rate = r
					}
				}
			}
			if rate <= 0 {
				continue
			}
			monthlyBps := int64(math.Round((rate / 12.0) * 100_000.0))
			if coupon, err := kernel.MulDiv(bond.Principal, monthlyBps, 100_000); err == nil && coupon > 0 {
				total += modern.ConvertCurrencyFX(ws, coupon, bond.Currency, targetCcy)
			}
		}
	}
	if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
		if pc.Retired {
			_, _, _, penMonthly := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pc.PensionClaimAge)
			if penMonthly > 0 {
				total += penMonthly
			}
		}
		if pc.OffshoreBalanceUSD >= modern.OffshorePrivateBankMinUSD {
			agg := modern.AggregateActorItemEffects(ws, e.Components, e.Bundle, actor.ID, nil, &residenceCC, &pc, nil)
			offRate := modern.OffshorePrivateBankYieldRate(pc.OffshoreJurisdiction, agg.WealthYieldBonusBps)
			monthlyBps := int64(math.Round((offRate / 12.0) * 100_000.0))
			if offUSD, err := kernel.MulDiv(pc.OffshoreBalanceUSD, monthlyBps, 100_000); err == nil && offUSD > 0 {
				total += modern.ConvertCurrencyFX(ws, offUSD, kernel.ReserveCurrency, targetCcy)
			}
		}
	}
	return total
}

func debtKindLabel(lang, kind string) string {
	ru := lang == "ru"
	switch {
	case kind == "mortgage":
		if ru {
			return "Ипотека"
		}
		return "Mortgage"
	case kind == "auto_loan":
		if ru {
			return "Автокредит"
		}
		return "Auto Loan"
	case kind == "credit_line":
		if ru {
			return "Кредитная линия"
		}
		return "Credit Line"
	case kind == modern.LoanKindSBLOC:
		if ru {
			return "Залог портфеля"
		}
		return "SBLOC"
	case strings.HasPrefix(kind, "student_loan"):
		if ru {
			return "Студ. кредит"
		}
		return "Student Loan"
	case kind == "personal_loan":
		if ru {
			return "Потреб. кредит"
		}
		return "Personal Loan"
	case kind == "business_loan":
		if ru {
			return "Бизнес-кредит"
		}
		return "Business Loan"
	case kind == "debt":
		if ru {
			return "Долг"
		}
		return "Debt"
	default:
		if ru {
			return "Кредит"
		}
		return strings.ReplaceAll(kind, "_", " ")
	}
}

func localizeHobbyCareerGateReason(reason string, ru bool) string {
	if !ru {
		switch reason {
		case "age < 16":
			return "Requires age 16+"
		case "age < 17":
			return "Requires age 17+"
		case "requires age 18+":
			return "Requires age 18+"
		default:
			if strings.HasPrefix(reason, "requires ") {
				return "Requires " + strings.TrimPrefix(reason, "requires ")
			}
			return reason
		}
	}
	switch reason {
	case "age < 16":
		return "Доступно с 16 лет"
	case "age < 17":
		return "Доступно с 17 лет"
	case "pro athlete rookie window closes at age 26":
		return "Новичковый порог — до 26 лет"
	case "mobility impairment blocks active pro athlete career":
		return "Ограничение подвижности мешает про-спорту"
	case "requires sports hobby skill >= 78":
		return "Нужен спорт >= 78"
	case "requires prior pro athlete standing, sports skill >= 78, and physical eligibility":
		return "Нужен опыт про-атлета и спорт >= 78"
	case "requires age 18+":
		return "Доступно с 18 лет"
	case "requires former pro athlete history or elite youth squad + Bachelor's degree":
		return "Нужен про-опыт или элитная юн. сборная + диплом"
	case "requires Pro Starter+ career or 5y coaching experience":
		return "Нужен стаж тренера от 5 лет или про-опыт"
	case "requires senior coaching record, Reputation >= 55, and Charisma >= 12":
		return "Нужен стаж ст. тренера, реп. >= 55, хар. >= 12"
	case "requires age 18+ and arts hobby skill >= 72":
		return "От 18 лет и творчество >= 72"
	case "requires arts skill >= 72 and 1+ published work":
		return "Творчество >= 72 и 1+ публикация"
	case "requires arts skill >= 72 and 2+ published works":
		return "Творчество >= 72 и 2+ публикации"
	case "requires arts skill >= 72, 4+ published works, and Reputation >= 65":
		return "Творчество >= 72, 4+ публ., реп. >= 65"
	case "requires age 18+ and chess skill >= 78":
		return "От 18 лет и шахматы >= 78"
	case "requires chess skill >= 86":
		return "Нужны шахматы >= 86"
	case "requires chess skill >= 94 and competition medal":
		return "Нужны шахматы >= 94 и медаль"
	case "pro esports rookie window is ages 16-24":
		return "Окно новичка в киберспорте — 16–24 года"
	case "requires esports hobby skill >= 76":
		return "Нужен киберспорт >= 76"
	case "requires prior pro esports standing or medal and esports >= 80":
		return "Нужен про-статус киберспорта или медаль и навык >= 80"
	case "requires age < 29, esports skill >= 88, and 1+ medal":
		return "Нужен возраст < 29, киберспорт >= 88 и 1+ медаль"
	case "requires age < 30, esports skill >= 94, 2+ medals, and Reputation >= 55":
		return "Возраст < 30, киберспорт >= 94, 2+ медали, реп. >= 55"
	case "requires coding/robotics skill >= 74 and 1+ medal or published work":
		return "Код/робототехника >= 74 и 1+ медаль или работа"
	case "requires coding skill >= 82 and 1+ competition medal":
		return "Программирование >= 82 и 1+ медаль турнира"
	case "requires coding/robotics skill >= 90, 2+ medals, and Reputation >= 45":
		return "Код/робототехника >= 90, 2+ медали, реп. >= 45"
	default:
		return "Требования пути"
	}
}

func lifeStageKey(age int) string {
	switch {
	case age < 6:
		return "childhood"
	case age < 13:
		return "school"
	case age < 18:
		return "teen"
	case age < 60:
		return "adult"
	default:
		return "elder"
	}
}

func (e *Engine) actorOwnsPrimaryHome(actorID, cityID kernel.EntityID) bool {
	for _, edge := range e.State.Graph.Outgoing(actorID, kernel.RelOwns) {
		target := e.State.Entities.Get(edge.To)
		if target == nil || !target.Alive || target.Kind != kernel.KindProperty {
			continue
		}
		if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](target, e.Components, modern.CompProperty); ok && prop.IsPrimary && prop.CityID == cityID {
			return true
		}
	}
	return false
}

func (e *Engine) buildHealthSummary(lang string, actor *kernel.Entity, pc modern.PersonComponent, cc modern.CountryComponent) HealthSummaryView {
	ws := e.State
	prof := modern.HealthProfileFor(cc)
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	careMode := modern.NormalizeParentCareMode(pc.ParentCareMode)
	v := HealthSummaryView{
		HealthcareRegimeText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.regime."+prof.Regime, nil)),
		PaidSickTierText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.paid_sick."+prof.PaidSickTier, nil)),
		EffectiveBioAge:       modern.EffectiveBioAge(pc.AgeYears, pc, &hc),
		TherapyActive:         hc.TherapyActive,
		TherapyStreakMonths:   hc.TherapyStreakMonths,
		PsychMedActive:        hc.PsychMedActive,
		PsychMedStreakMonths:  hc.PsychMedStreakMonths,
		SocialIsolationMonths: hc.SocialIsolationMonths,
		AcquiredMobilityLimit: hc.AcquiredMobilityImpaired,
		ParentCareMode:        careMode,
		ParentCareText:        e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+careMode, nil)),
		VisitedISO3s:          slices.Clone(pc.VisitedISO3s),
		TripsTaken:            pc.TripsTaken,
	}
	if hc.MorbidityDamperUntilTick > ws.Clock.Tick {
		v.ScreeningDamperMonths = int(hc.MorbidityDamperUntilTick - ws.Clock.Tick)
	}
	if hc.SabbaticalUntilTick > ws.Clock.Tick {
		v.OnSabbatical = true
		v.SabbaticalMonthsLeft = int(hc.SabbaticalUntilTick - ws.Clock.Tick)
	}
	if hc.MedicalLeaveUntilTick > ws.Clock.Tick {
		v.OnMedicalLeave = true
		v.MedicalLeaveMonthsLeft = int(hc.MedicalLeaveUntilTick - ws.Clock.Tick)
		v.MedicalLeavePayPct = int(math.Round(hc.MedicalLeavePayRatio * 100))
	}
	if pc.ParentalLeaveUntilTick > ws.Clock.Tick {
		v.OnParentalLeave = true
		v.ParentalLeaveMonthsLeft = int(pc.ParentalLeaveUntilTick - ws.Clock.Tick)
		v.ParentalLeavePayPct = int(math.Round(pc.ParentalLeavePayRatio * 100))
	}
	if hc.Acute != nil {
		v.HasAcute = true
		v.AcuteMonthsLeft = hc.Acute.MonthsLeft
		v.AcuteText = fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.acute."+hc.Acute.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hc.Acute.Severity, nil)),
		)
	}
	if hc.Injury != nil {
		v.HasInjury = true
		v.InjuryMonthsLeft = hc.Injury.MonthsLeft
		v.InjuryText = fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.injury."+hc.Injury.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hc.Injury.Severity, nil)),
		)
	}
	for _, c := range hc.Chronics {
		v.ChronicsText = append(v.ChronicsText, fmt.Sprintf("%s (%s)",
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.chronic."+c.Kind, nil)),
			e.RenderTextRef(lang, kernel.NewTextRef("modern.health.stage."+c.Stage, nil)),
		))
	}
	for _, mh := range modern.ActiveMentalHealthConditions(&hc) {
		v.MentalHealthHints = append(v.MentalHealthHints, e.RenderTextRef(lang, kernel.NewTextRef(modern.MentalHealthTreatmentHintKey(mh.Kind), nil)))
	}
	for _, p := range hc.Pets {
		origin := modern.PetOriginShelter
		if p.Origin == modern.PetOriginBreeder {
			origin = modern.PetOriginBreeder
		}
		v.Pets = append(v.Pets, PetRow{
			ID:               p.ID,
			Species:          p.Species,
			SpeciesText:      e.RenderTextRef(lang, kernel.NewTextRef("modern.pet.species."+p.Species, nil)),
			Name:             e.RenderTextRef(lang, kernel.NewTextRef(p.NameKey, nil)),
			Origin:           origin,
			OriginText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.pet.origin."+origin, nil)),
			AgeMonths:        p.AgeMonths,
			Health:           p.Health,
			ShortfallMonths:  p.ShortfallMonths,
			TrainingSkill:    p.TrainingSkill,
			TherapyCertified: p.TherapyCertified,
			ShowAwards:       p.ShowAwards,
		})
	}
	if hc.RehabUntilTick > ws.Clock.Tick {
		v.InRehab = true
		v.RehabMonthsLeft = int(hc.RehabUntilTick - ws.Clock.Tick)
	}
	for _, h := range hc.Habits {
		if h.Stage == "" || h.Stage == modern.HabitStageNone {
			continue
		}
		v.Habits = append(v.Habits, HabitRow{
			Kind:        h.Kind,
			KindText:    e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.kind."+h.Kind, nil)),
			Stage:       h.Stage,
			StageText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.stage."+h.Stage, nil)),
			MonthsSober: h.MonthsSober,
			Withdrawal:  h.WithdrawalLeft,
			MedAssisted: h.MedAssistedUntilTick > ws.Clock.Tick,
			RehabBoost:  h.RehabBoostUntilTick > ws.Clock.Tick,
		})
	}
	v.YouthConduct = YouthConductView{
		TruancyScore:        hc.YouthConduct.TruancyScore,
		BadCompanyLevel:     hc.YouthConduct.BadCompanyLevel,
		DelinquencyCount:    hc.YouthConduct.DelinquencyCount,
		DisciplinaryStrikes: hc.YouthConduct.DisciplinaryStrikes,
	}
	return v
}

func (e *Engine) buildHobbiesSummary(lang string, actor *kernel.Entity, curCC modern.CountryComponent) HobbiesSummaryView {
	ws := e.State
	v := HobbiesSummaryView{}
	if actor == nil || ws == nil {
		return v
	}
	hob := e.actorHobbies(ws, actor)
	if hob != nil {
		v.PublishedWorks = hob.PublishedWorks
		v.CompetitionMedals = hob.CompetitionMedals
		v.ScholarshipPct = int(math.Round(modern.HobbyAthleticScholarshipFrac(hob) * 100))
		v.ProAthletePeakRung = hob.ProAthletePeakRung
		for _, h := range hob.Hobbies {
			row := HobbySummaryRow{
				Discipline:     h.Discipline,
				DisciplineText: e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.discipline."+h.Discipline, nil)),
				Domain:         h.Domain,
				DomainText:     e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.domain."+h.Domain, nil)),
				Tier:           h.Tier,
				TierText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.tier."+h.Tier, nil)),
				Skill:          h.Skill,
				Active:         h.Active,
				BandwidthCost:  h.BandwidthCost,
				MonthsActive:   h.MonthsActive,
				AwardsCount:    h.AwardsCount,
				InjuryPaused:   h.InjuryPaused,
			}
			if h.Active {
				v.Active = append(v.Active, row)
			} else {
				v.Archived = append(v.Archived, row)
			}
		}
	}
	ccy := curCC.Currency
	if ccy == "" {
		ccy = kernel.ReserveCurrency
	}
	if ws.Contracts != nil {
		localFX := ws.Ledger.FXRates[ccy]
		if localFX <= 0 {
			localFX = 1.0
		}
		var creativeRoy kernel.Amount
		for _, c := range ws.Contracts.ActiveInflows() {
			if c.Payee != actor.ID || c.Kind != "creative_royalty" || c.Amount <= 0 {
				continue
			}
			if c.Resource == ccy {
				creativeRoy += c.Amount
			} else {
				cFX := ws.Ledger.FXRates[c.Resource]
				if cFX <= 0 {
					cFX = 1.0
				}
				creativeRoy += kernel.Amount(math.Round(float64(c.Amount) / cFX * localFX))
			}
		}
		v.MonthlyCreativeRoyaltyLocal = creativeRoy
		if creativeRoy > 0 {
			v.MonthlyCreativeRoyaltyText = e.FormatDisplayMoney(creativeRoy, ccy)
		}
	}
	return v
}

// QueryLoans returns all active debt obligations and reusable credit lines owed by the active actor.

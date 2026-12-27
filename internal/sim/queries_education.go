package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/statsdb"
)

// SpecializationOptionRow describes one selectable narrow sub-specialization inside a Faculty.
type SpecializationOptionRow struct {
	ID   string
	Name string
}

// FacultyOptionRow describes one selectable ISCED-F academic faculty for the Education Enrollment picker.
type FacultyOptionRow struct {
	ID                       string
	ISCEDFCode               string
	Name                     string
	ShortName                string
	AllowedTiers             []string
	TuitionMult              float64
	DurationMult             float64
	Specializations          []SpecializationOptionRow
	RequiresBachelorsForProf bool
}

// DegreeOptionRow describes one country-localized degree tier for the Education Enrollment picker.
type DegreeOptionRow struct {
	Tier             string
	FullName         string
	ShortName        string
	Subtitle         string
	GEMEligible      bool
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

// UniOptionRow describes one selectable domestic university tier & seat track row in [U] Modal Step 3.
type UniOptionRow struct {
	Tier                modern.InstitutionTier
	Seat                modern.SeatTrack
	Title               string
	CostText            string
	OddsPct             int
	PayoffLine          string
	BreakdownLine       string
	TuitionAnnualLocal  kernel.Amount
	AdminAnnualLocal    kernel.Amount
	TuitionTotalLocal   kernel.Amount
	AdminTotalLocal     kernel.Amount
	TotalLocal          kernel.Amount
	MonthlyStipendLocal kernel.Amount
	LoanMonthlyText     string
	ICLEligible         bool
	WaiverTag           string
}

// ParentalTuitionSupportView exposes localized family tuition sponsorship status for Step 4 financing.
type ParentalTuitionSupportView struct {
	FullEligible    bool
	CopayEligible   bool
	ParentShareFull kernel.Amount
	ParentShareHalf kernel.Amount
	ParentNames     string
	StatusLine      string
	ReasonText      string
}

// EducationCatalogView projects all country-localized degree tiers, faculties, specializations,
// scholarship grants, and student loan eligibility for the interactive TUI Education Enrollment modal.
type EducationCatalogView struct {
	CountryISO3              string
	Currency                 kernel.ResourceID
	CurrencySymbol           string
	CountryMaxTier           modern.InstitutionTier
	TuitionRegime            modern.TuitionRegime
	FacultyDiffAppliesPublic bool
	CountryNote              string
	ActorCashLocal           kernel.Amount
	CreditScore              float64
	CanUseLoan               bool
	EnrolledDegree           string
	HasScholarshipVoucher    bool
	ScholarshipVoucherPct    float64
	HasBachelors             bool
	CanEnrollMedMasters      bool
	Degrees                  []DegreeOptionRow
	Faculties                []FacultyOptionRow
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

// StudyAbroadDestRow describes one home or foreign higher-education jurisdiction for the [U] Education modal.
type StudyAbroadDestRow struct {
	ISO3            string
	Name            string
	Currency        kernel.ResourceID
	IsHome          bool
	IntlTuitionMult float64
	LangGateOK      bool
	LangTrack       string
	NeedsVisa       bool
	VisaOddsPct     int
}

// QueryStudyAbroadDestinations returns Home first followed deterministically by core/top global study hubs.
func (e *Engine) QueryStudyAbroadDestinations(lang string) []StudyAbroadDestRow {
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return nil
	}
	resISO := resolveCountryISO3(ws, e.Components, pc.ResidenceCountryID)
	if resISO == "" {
		resISO = "USA"
	}
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	var resCC modern.CountryComponent
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		resCC, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	}
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)

	seen := make(map[string]bool, 16)
	order := []string{resISO, "USA", "GBR", "DEU", "CAN", "AUS", "FRA", "JPN", "NLD", "SGP", "CHE", "KOR", "SWE"}
	// Also append any other active KindCountry entities deterministically.
	var activeISOs []string
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok && cc.ISO3 != "" {
				activeISOs = append(activeISOs, strings.ToUpper(cc.ISO3))
			}
		}
	}
	slices.Sort(activeISOs)
	order = append(order, activeISOs...)

	ru := lang == "ru"
	cits := modern.EffectiveCitizenships(pc, citISO)
	passTier := modern.CountryMobilityProfileForISO(citISO, resCC.GDPPerCapitaUSD).PassportTier
	out := make([]StudyAbroadDestRow, 0, len(order))
	for _, rawISO := range order {
		iso := strings.ToUpper(strings.TrimSpace(rawISO))
		if iso == "" || seen[iso] {
			continue
		}
		tgt, ok := e.resolveTargetCountrySnapshot(ws, iso)
		if !ok {
			continue
		}
		seen[iso] = true
		name := tgt.NameEN
		if ru && tgt.NameRU != "" {
			name = tgt.NameRU
		}
		isHome := strings.EqualFold(iso, resISO)
		if isHome {
			out = append(out, StudyAbroadDestRow{
				ISO3:            iso,
				Name:            name,
				Currency:        tgt.Currency,
				IsHome:          true,
				IntlTuitionMult: 1.0,
				LangGateOK:      true,
				VisaOddsPct:     100,
			})
			continue
		}
		langOK, langTrack := modern.MeetsStudyAbroadLanguageGate(pc.LanguageFluencies, iso)
		hasCit := modern.HasCitizenship(pc, citISO, iso)
		hasBloc, _ := modern.SharesMobilityBloc(cits, iso)
		av := modern.FindActiveVisa(pc.ActiveVisas, iso, ws.Clock.Tick)
		needsVisa := !hasCit && !hasBloc && (av == nil || av.Kind != modern.VisaPermanentRes)
		visaOdds := 100
		if needsVisa {
			vRes := modern.ComputeStudentVisaOdds(modern.StudentVisaOddsInput{
				TargetISO3:     iso,
				PassportTier:   passTier,
				FundsRatio:     1.1,
				Edu:            edu,
				LegalStatus:    pc.LegalStatus,
				ComplianceRisk: pc.ComplianceRisk,
				SanctionRisk:   resCC.SanctionRisk,
				CriminalRecord: pc.CriminalRecord,
				NowTick:        ws.Clock.Tick,
			})
			visaOdds = int(math.Round(vRes.FinalOdds * 100))
		}
		out = append(out, StudyAbroadDestRow{
			ISO3:            iso,
			Name:            name,
			Currency:        tgt.Currency,
			IsHome:          false,
			IntlTuitionMult: modern.IntlTuitionMultForISO(iso, citISO),
			LangGateOK:      langOK,
			LangTrack:       langTrack,
			NeedsVisa:       needsVisa,
			VisaOddsPct:     visaOdds,
		})
	}
	return out
}

// QueryEducationCatalog builds the country-localized higher-education picker catalog for the active actor.
func (e *Engine) QueryEducationCatalog(lang string) EducationCatalogView {
	return e.QueryEducationCatalogForCountry(lang, "")
}

// QueryEducationCatalogForCountry builds the higher-education picker catalog for home or a Study Abroad target ISO3.
func (e *Engine) QueryEducationCatalogForCountry(lang, targetISO3 string) EducationCatalogView {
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

	var homeCC modern.CountryComponent
	hasCC := false
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		homeCC, hasCC, _ = kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	}
	if !hasCC {
		homeCC = modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, NeutralRate: 0.03}
	}
	cc := homeCC
	isAbroad := false
	targetISO := strings.ToUpper(strings.TrimSpace(targetISO3))
	var tgtSnap targetCountrySnapshot
	if targetISO != "" && !strings.EqualFold(targetISO, homeCC.ISO3) {
		if tgt, okT := e.resolveTargetCountrySnapshot(ws, targetISO); okT {
			tgtSnap = tgt
			isAbroad = true
			cc = modern.CountryComponent{
				ISO3:               tgt.ISO3,
				Currency:           tgt.Currency,
				CPIIndex:           max(tgt.CPIIndex, 1.0),
				NeutralRate:        tgt.NeutralRate,
				TertiaryEnrollRate: tgt.TertiaryEnrollRate,
				GDPPerCapitaUSD:    tgt.GDPPerCapitaUSD,
			}
		}
	}
	v.CountryISO3 = cc.ISO3
	v.Currency = cc.Currency
	v.CurrencySymbol = e.currencySymbol(cc.Currency)
	v.ActorCashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)

	profile := modern.CountryTuitionProfileFor(cc.ISO3)
	v.CountryMaxTier = profile.MaxUniTier
	v.TuitionRegime = profile.Regime
	v.FacultyDiffAppliesPublic = profile.FacultyDiffAppliesPublic
	v.CountryNote = countryTuitionNoteText(profile, lang)

	fx, scale, scaledWage := e.eduCurrencyScaling(ws, cc)
	if isAbroad {
		fx = tgtSnap.FXRate
		if fx <= 0 {
			fx = 1.0
		}
		r := ws.RedenomFactor[cc.Currency]
		scale = modern.NominalScale(cc.CPIIndex, r)
		scaledWage = modern.ScaleLocalReal2026(tgtSnap.MedianFormalWage, cc.CPIIndex, r)
	}
	annualWage := scaledWage * 12
	effClass := e.eduEffectiveClass(ws, actor, pc)
	isFullTime := e.eduIsFullTimeEmployed(actor, scaledWage)
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	sameBlocParity, hasLocalLangB2 := computeStudyParityAndLang(ws, pc, citISO, cc.ISO3, profile, isAbroad)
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
	v.HasBachelors = hasBachelors
	v.CanEnrollMedMasters = modern.CanEnrollMedicalMasters(pc.EarnedDegrees, pc.Degrees)

	_ = homeCC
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
		subtitle := ""
		gemEligible := false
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
			medNeedsBA := modern.ProfessionalRequiresBachelors(cc.ISO3, "medicine_clinical")
			lawNeedsBA := modern.ProfessionalRequiresBachelors(cc.ISO3, "law_jurisprudence")
			if medNeedsBA && lawNeedsBA && !hasBachelors {
				eligible = false
				if ru {
					prereqTxt = "Нужен диплом: Бакалавр"
				} else {
					prereqTxt = "Requires: Bachelor's"
				}
			}
			subtitle = e.RenderTextRef(lang, kernel.NewTextRef(modern.ProfessionalStep1SubtitleKey(cc.ISO3), nil))
			if modern.CountryDegreeDurationMonths(cc.ISO3, tier, "medicine_clinical") > 48 &&
				modern.GraduateEntryMedicineEligible(pc.EarnedDegrees, pc.Degrees) {
				gemEligible = true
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
		durMo := modern.EffectiveDegreeDurationMonths(cc.ISO3, tier, sampleMajor, pc.EarnedDegrees, pc.Degrees)
		defTier, defSeat := modern.DefaultDomesticOption(cc.ISO3, tier)
		meritDisc := modern.ScholarshipDiscountWithHobbies(pc.Innate, pc.CongenitalTraits, edu, spec.MinEducation, tier, e.actorHobbies(ws, actor))
		voucherPct := 0.0
		if v.HasScholarshipVoucher {
			voucherPct = math.Min(v.ScholarshipVoucherPct, 1.0)
		}
		q := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
			Profile:                   profile,
			DegreeTier:                tier,
			DurationMonths:            durMo,
			UniTier:                   defTier,
			Seat:                      defSeat,
			FacTuitionMult:            1.0,
			MinorMult:                 1.0,
			EffectiveClass:            effClass,
			Edu:                       edu,
			MinEdu:                    spec.MinEducation,
			MeritScholarshipPct:       meritDisc,
			VoucherPct:                voucherPct,
			HasSameOrHigherDegree:     modern.HasSameOrHigherEarnedDegree(pc.EarnedDegrees, pc.Degrees, tier),
			ScaledAnnualWageLocal:     annualWage,
			FXRate:                    fx,
			Scale:                     scale,
			AgeYears:                  pc.AgeYears,
			LifetimeStipendMonthsUsed: pc.LifetimeStipendMonthsUsed,
			IsEmployedFullTime:        isFullTime,
			IsInternational:           isAbroad,
			SameBlocParity:            sameBlocParity,
			HasLocalLangB2:            hasLocalLangB2,
		})
		applyCivicEduFundingMult(&q, cc, defSeat)
		tuition := q.TotalLocal
		pmt := modern.ComputeMonthlyLoanPayment(tuition, loanRate, 120)
		tTxt := e.FormatDisplayMoney(tuition, cc.Currency)
		if tuition == 0 {
			zeroTxt := e.FormatDisplayMoney(0, cc.Currency)
			switch {
			case v.HasScholarshipVoucher:
				if ru {
					tTxt = "Грант -100% (" + zeroTxt + ")"
				} else {
					tTxt = "Grant -100% (" + zeroTxt + ")"
				}
			case q.MonthlyStipendLocal > 0:
				stipTxt := e.FormatDisplayMoney(q.MonthlyStipendLocal, cc.Currency)
				if ru {
					tTxt = zeroTxt + " (+" + stipTxt + perMo + ")"
				} else {
					tTxt = zeroTxt + " (+" + stipTxt + perMo + ")"
				}
			case ru:
				tTxt = "Бесплатно (" + zeroTxt + ")"
			default:
				tTxt = "Tuition-Free (" + zeroTxt + ")"
			}
		}
		v.Degrees = append(v.Degrees, DegreeOptionRow{
			Tier:             tier,
			FullName:         e.RenderTextRef(lang, kernel.NewTextRef(fullKey, nil)),
			ShortName:        e.RenderTextRef(lang, kernel.NewTextRef(shortKey, nil)),
			Subtitle:         subtitle,
			GEMEligible:      gemEligible,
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
			ID:                       fac.ID,
			ISCEDFCode:               fac.ISCEDFCode,
			Name:                     e.RenderTextRef(lang, kernel.NewTextRef(fac.NameKey, nil)),
			ShortName:                e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil)),
			AllowedTiers:             slices.Clone(fac.AllowedTiers),
			TuitionMult:              fac.TuitionMult,
			DurationMult:             fac.DurationMult,
			Specializations:          specs,
			RequiresBachelorsForProf: modern.ProfessionalRequiresBachelors(cc.ISO3, fac.ID),
		})
	}
	return v
}

// QueryDomesticUniOptions returns 2 to 4 crisp university tier & seat track options with exact costs,
// stipends, admission odds, and localized payoff summaries for [U] Modal Step 3 & Step 4.
func (e *Engine) QueryDomesticUniOptions(lang, degreeTier, majorID, minorID string) []UniOptionRow {
	return e.QueryUniOptionsForCountry(lang, "", degreeTier, majorID, minorID)
}

// QueryUniOptionsForCountry returns university tier & seat track options localized for either Home or a Study Abroad target ISO3.
func (e *Engine) QueryUniOptionsForCountry(lang, targetISO3, degreeTier, majorID, minorID string) []UniOptionRow {
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 || e.Bundle == nil {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return nil
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return nil
	}
	spec, okSpec := modern.DegreeSpecFor(degreeTier)
	if !okSpec {
		return nil
	}
	homeCC := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, NeutralRate: 0.03}
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if gotCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okCC {
			homeCC = gotCC
		}
	}
	cc := homeCC
	isAbroad := false
	var tgtSnap targetCountrySnapshot
	targetISO := strings.ToUpper(strings.TrimSpace(targetISO3))
	if targetISO != "" && !strings.EqualFold(targetISO, homeCC.ISO3) {
		if tgt, okT := e.resolveTargetCountrySnapshot(ws, targetISO); okT {
			tgtSnap = tgt
			isAbroad = true
			cc = modern.CountryComponent{
				ISO3:               tgt.ISO3,
				Currency:           tgt.Currency,
				CPIIndex:           max(tgt.CPIIndex, 1.0),
				NeutralRate:        tgt.NeutralRate,
				TertiaryEnrollRate: tgt.TertiaryEnrollRate,
				GDPPerCapitaUSD:    tgt.GDPPerCapitaUSD,
			}
		}
	}
	profile := modern.CountryTuitionProfileFor(cc.ISO3)
	fx, scale, scaledWage := e.eduCurrencyScaling(ws, cc)
	if isAbroad {
		fx = tgtSnap.FXRate
		if fx <= 0 {
			fx = 1.0
		}
		r := ws.RedenomFactor[cc.Currency]
		scale = modern.NominalScale(cc.CPIIndex, r)
		scaledWage = modern.ScaleLocalReal2026(tgtSnap.MedianFormalWage, cc.CPIIndex, r)
	}
	annualWage := scaledWage * 12
	effClass := e.eduEffectiveClass(ws, actor, pc)
	isFullTime := e.eduIsFullTimeEmployed(actor, scaledWage)
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	sameBlocParity, hasLocalLangB2 := computeStudyParityAndLang(ws, pc, citISO, cc.ISO3, profile, isAbroad)
	edu := ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	loanRate := cc.NeutralRate + 0.02
	if loanRate < 0.02 {
		loanRate = 0.04
	}

	fac, hasFac := e.Bundle.Faculties[majorID]
	durMo := modern.EffectiveDegreeDurationMonths(cc.ISO3, spec.Tier, majorID, pc.EarnedDegrees, pc.Degrees)
	if hasFac && fac.DurationMult > 0 && spec.Tier != modern.DegreeProfessional {
		durMo = int(math.Round(float64(durMo) * fac.DurationMult))
		if durMo < 12 {
			durMo = 12
		}
	}
	facTuitionMult := 1.0
	if hasFac && fac.TuitionMult > 0 {
		facTuitionMult = fac.TuitionMult
	}
	minorMult := 1.0
	if minorID != "" && spec.Tier == modern.DegreeBachelors {
		minorMult = 1.15
	}
	usedVoucher := pc.ScholarshipVoucherPct > 0 && ws.Clock.Tick <= pc.ScholarshipVoucherExpires
	voucherPct := 0.0
	if usedVoucher {
		voucherPct = math.Min(pc.ScholarshipVoucherPct, 1.0)
	}
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	hasSameOrHigher := modern.HasSameOrHigherEarnedDegree(pc.EarnedDegrees, pc.Degrees, spec.Tier)

	ru := lang == "ru"
	perMo := "/mo"
	perYr := "/yr"
	if ru {
		perMo = "/мес."
		perYr = "/год"
	}

	rawOpts := modern.BuildDomesticUniOptions(profile, spec.Tier)
	rows := make([]UniOptionRow, 0, len(rawOpts))
	for _, opt := range rawOpts {
		facMinD := 0.0
		if hasFac {
			facMinD = fac.MinEduDelta
		}
		effMinEdu := clampFloat(spec.MinEducation+facMinD+opt.MinEduDelta, 15, 88)
		effSpec := spec
		effSpec.MinEducation = effMinEdu

		meritDisc := modern.ScholarshipDiscountWithHobbies(pc.Innate, pc.CongenitalTraits, edu, effMinEdu, spec.Tier, e.actorHobbies(ws, actor))
		q := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
			Profile:                   profile,
			DegreeTier:                spec.Tier,
			DurationMonths:            durMo,
			UniTier:                   opt.Tier,
			Seat:                      opt.Seat,
			FacTuitionMult:            facTuitionMult,
			MinorMult:                 minorMult,
			EffectiveClass:            effClass,
			Edu:                       edu,
			MinEdu:                    effMinEdu,
			MeritScholarshipPct:       meritDisc,
			VoucherPct:                voucherPct,
			HasSameOrHigherDegree:     hasSameOrHigher,
			ScaledAnnualWageLocal:     annualWage,
			FXRate:                    fx,
			Scale:                     scale,
			AgeYears:                  pc.AgeYears,
			LifetimeStipendMonthsUsed: pc.LifetimeStipendMonthsUsed,
			IsEmployedFullTime:        isFullTime,
			IsInternational:           isAbroad,
			SameBlocParity:            sameBlocParity,
			HasLocalLangB2:            hasLocalLangB2,
		})
		applyCivicEduFundingMult(&q, cc, opt.Seat)

		baseRate, eduD, aptD, tertD, luckD := modern.DegreeAdmissionOdds(effSpec, edu, pc.Innate, pc.CongenitalTraits, cc.TertiaryEnrollRate, pc.Degrees)
		factors := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.education", Delta: eduD},
			{LabelKey: "modern.odds.aptitude", Delta: aptD},
			{LabelKey: "modern.odds.tertiary_access", Delta: tertD},
		}
		if opt.SelectivityDelta != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.uni_tier", Delta: opt.SelectivityDelta})
		}
		if spec.Tier == modern.DegreePhD {
			if phdD := modern.UniTierResearchDelta(pc.EarnedDegrees, ""); phdD != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.uni_tier", Delta: phdD})
			}
		}
		if hasFac && pc.SecondaryTrack != "" {
			if trB := fac.SecondaryTracks[pc.SecondaryTrack]; trB != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.secondary_track", Delta: trB})
			}
		}
		if hasFac && fac.SelectivityDelta != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.selectivity", Delta: fac.SelectivityDelta})
		}
		if luckD != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckD})
		}
		if usedVoucher {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.scholarship", Delta: 0.15})
		}
		if overPen := modern.OverCapOddsPenalty(effMinEdu, modern.SoftCapFor(pc.Innate.Normalized().Intellect)); overPen < 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.over_cap", Delta: overPen})
		}
		if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "education"); earnedBias != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
		}
		if spec.Tier == modern.DegreeMBA {
			effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, ws.Clock.Tick)
			if totalMo := modern.TotalCareerMonths(effHist); totalMo > 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.experience", Delta: 0.02 * math.Min(float64(totalMo)/12.0, 5.0)})
			}
		}
		oddsRes := computeLogOddsAdapter(baseRate, factors, 0.05, 0.95)

		tierBadge := uniTierShortTag(opt.Tier, ru)
		seatBadge := e.RenderTextRef(lang, kernel.NewTextRef("modern.seat_track."+string(opt.Seat), nil))
		title := fmt.Sprintf("%s · %s", tierBadge, seatBadge)

		annAmt := q.TuitionAnnualLocal + q.AdminAnnualLocal
		var costText string
		switch {
		case q.TotalLocal == 0 && q.MonthlyStipendLocal > 0:
			costText = fmt.Sprintf("%s%s + %s%s",
				e.FormatDisplayMoney(0, cc.Currency), perYr,
				e.FormatDisplayMoney(q.MonthlyStipendLocal, cc.Currency), perMo)
		case q.TotalLocal == 0:
			if ru {
				costText = e.FormatDisplayMoney(0, cc.Currency) + " (Бесплатно)"
			} else {
				costText = e.FormatDisplayMoney(0, cc.Currency) + " (Free)"
			}
		default:
			if ru {
				costText = fmt.Sprintf("%s%s (всего %s)",
					e.FormatDisplayMoney(annAmt, cc.Currency), perYr,
					e.FormatDisplayMoney(q.TotalLocal, cc.Currency))
			} else {
				costText = fmt.Sprintf("%s%s (%s total)",
					e.FormatDisplayMoney(annAmt, cc.Currency), perYr,
					e.FormatDisplayMoney(q.TotalLocal, cc.Currency))
			}
			if q.MonthlyStipendLocal > 0 {
				costText += fmt.Sprintf(" +%s%s", e.FormatDisplayMoney(q.MonthlyStipendLocal, cc.Currency), perMo)
			}
		}

		pmt := modern.ComputeMonthlyLoanPayment(q.TotalLocal, loanRate, 120)
		rows = append(rows, UniOptionRow{
			Tier:                opt.Tier,
			Seat:                opt.Seat,
			Title:               title,
			CostText:            costText,
			OddsPct:             int(math.Round(oddsRes.FinalOdds * 100)),
			PayoffLine:          formatUniPayoffLine(opt, q, ru),
			BreakdownLine:       e.formatTuitionBreakdownLine(cc.Currency, q, durMo, ru),
			TuitionAnnualLocal:  q.TuitionAnnualLocal,
			AdminAnnualLocal:    q.AdminAnnualLocal,
			TuitionTotalLocal:   q.TuitionTotalLocal,
			AdminTotalLocal:     q.AdminTotalLocal,
			TotalLocal:          q.TotalLocal,
			MonthlyStipendLocal: q.MonthlyStipendLocal,
			LoanMonthlyText:     e.FormatDisplayMoney(pmt, cc.Currency) + perMo,
			ICLEligible:         q.ICLEligible,
			WaiverTag:           q.WaiverTag,
		})
	}
	return rows
}

// QueryParentTuitionSupport exposes EvaluateParentalTuitionSupport for Step 4 modal hints and [F] cycling.
func (e *Engine) QueryParentTuitionSupport(lang, degreeTier string, totalLocal kernel.Amount) ParentalTuitionSupportView {
	var out ParentalTuitionSupportView
	ws := e.State
	if ws == nil || ws.ActiveActorID == 0 {
		return out
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return out
	}
	cc := modern.CountryComponent{ISO3: "USA", Currency: "usd", CPIIndex: 1.0, NeutralRate: 0.03}
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if gotCC, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); okCC {
			cc = gotCC
		}
	}
	city := e.residenceCityComponent(ws, pc.ResidenceCityID)
	sup := EvaluateParentalTuitionSupport(ws, e.Components, actor, pc, city, cc, degreeTier, totalLocal)
	ru := lang == "ru"
	reason := sup.ReasonEN
	pNames := sup.ParentNamesEN
	if ru {
		reason = sup.ReasonRU
		pNames = sup.ParentNamesRU
	}
	prefix := "Parents: "
	if ru {
		prefix = "Родители: "
	}
	return ParentalTuitionSupportView{
		FullEligible:    sup.FullEligible,
		CopayEligible:   sup.CopayEligible,
		ParentShareFull: sup.ParentShareFull,
		ParentShareHalf: sup.ParentShareHalf,
		ParentNames:     pNames,
		StatusLine:      prefix + reason,
		ReasonText:      reason,
	}
}

func (e *Engine) residenceCityComponent(ws *kernel.WorldState, cityID kernel.EntityID) modern.CityComponent {
	if cEnt := ws.Entities.Get(cityID); cEnt != nil {
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); ok {
			return ci
		}
	}
	return modern.CityComponent{MedianFormalWage: 500_000}
}

func (e *Engine) eduCurrencyScaling(ws *kernel.WorldState, cc modern.CountryComponent) (fx, scale float64, scaledWage kernel.Amount) {
	fx = ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	scale = modern.NominalScale(cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	city := modern.CityComponent{MedianFormalWage: 500_000}
	if actor := ws.Entities.Get(ws.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
			city = e.residenceCityComponent(ws, pc.ResidenceCityID)
		}
	}
	scaledWage = modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	return fx, scale, scaledWage
}

func (e *Engine) eduEffectiveClass(ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent) string {
	livingParents := 0
	for _, pe := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		if entP := ws.Entities.Get(pe.To); entP != nil && entP.Alive {
			livingParents++
		}
	}
	married := false
	for _, se := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		if entS := ws.Entities.Get(se.To); entS != nil && entS.Alive {
			married = true
			break
		}
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	return modern.EffectiveHouseholdClass(pc.FamilyWealthClass, nwUSD, pc.AgeYears, married, livingParents)
}

func (e *Engine) eduIsFullTimeEmployed(actor *kernel.Entity, scaledWage kernel.Amount) bool {
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	return hasCar && car.EmployerID != 0 && scaledWage > 0 && car.MonthlySalary >= (scaledWage*55)/100
}

func uniTierShortTag(tier modern.InstitutionTier, ru bool) string {
	switch tier {
	case modern.UniTier1GlobalElite:
		if ru {
			return "Ур.1 Элита"
		}
		return "T1 Elite"
	case modern.UniTier2NationalFlagship:
		if ru {
			return "Ур.2 Флагман"
		}
		return "T2 Flagship"
	case modern.UniTier3StandardRegional:
		if ru {
			return "Ур.3 Регион"
		}
		return "T3 Regional"
	case modern.UniTier4OpenUnderresourced:
		if ru {
			return "Ур.4 Базовый"
		}
		return "T4 Open"
	default:
		return "T3 Regional"
	}
}

func formatUniPayoffLine(opt modern.DomesticUniOption, q modern.TuitionQuote, ru bool) string {
	var base string
	switch opt.Tier {
	case modern.UniTier1GlobalElite:
		if ru {
			base = "+25% к росту обр. · +12% найм/оклад · +10% наука"
		} else {
			base = "+25% Edu rate · +12% early pay/hiring · +10% research"
		}
	case modern.UniTier2NationalFlagship:
		if ru {
			base = "+12% к росту обр. · +5% наём и наука · +5% старт. оклад"
		} else {
			base = "+12% Edu rate · +5% hiring/research · +5% early pay"
		}
	case modern.UniTier3StandardRegional:
		if ru {
			base = "Базовый темп обучения и стандартный диплом"
		} else {
			base = "Baseline Edu rate & standard domestic recognition"
		}
	default:
		if ru {
			base = "-25% темп обр. · открытый набор · ниже оклад"
		} else {
			base = "-25% Edu rate · Open access · Slight pay penalty"
		}
	}
	if q.ICLEligible {
		if ru {
			base += " · Доступен ICL"
		} else {
			base += " · Income-Contingent Loan"
		}
	} else if opt.Seat == modern.SeatPublicBudget && q.TotalLocal == 0 {
		if ru {
			base += " · Строгий конкурс"
		} else {
			base += " · Competitive cutoff"
		}
	} else if opt.Seat == modern.SeatContract || opt.Seat == modern.SeatPrivateStandard {
		if ru {
			base += " · Мягкий конкурс"
		} else {
			base += " · Accessible seat"
		}
	}
	return base
}

func (e *Engine) formatTuitionBreakdownLine(ccy kernel.ResourceID, q modern.TuitionQuote, durMo int, ru bool) string {
	tuitAnn := e.FormatDisplayMoney(q.TuitionAnnualLocal, ccy)
	admAnn := e.FormatDisplayMoney(q.AdminAnnualLocal, ccy)
	tot := e.FormatDisplayMoney(q.TotalLocal, ccy)
	durTxt := FormatHumanDuration(durMo, "en")
	if ru {
		durTxt = FormatHumanDuration(durMo, "ru")
		return fmt.Sprintf("Учёба: %s/год + Взнос: %s/год = %s (%s)", tuitAnn, admAnn, tot, durTxt)
	}
	return fmt.Sprintf("Tuition: %s/yr + Admin: %s/yr = %s total (%s)", tuitAnn, admAnn, tot, durTxt)
}

func countryTuitionNoteText(p modern.CountryTuitionProfile, lang string) string {
	ru := lang == "ru"
	switch p.Regime {
	case modern.TuitionStatutoryFree:
		if ru {
			return "Бюджетная модель: государственные вузы без платы за обучение (+ фиксированный взнос)."
		}
		return "Public system: statutory tuition-free public university with fixed semester admin fee."
	case modern.TuitionIncomeWaiverTier:
		if ru {
			return "Шкала по доходу: малоимущие и рабочие семьи получают 100% льготу или стипендию."
		}
		return "Income-waived public scale: lower-income students receive automatic waivers/grants."
	case modern.TuitionMeritBudgetSplit:
		if ru {
			return "Конкурс: бюджетные места (₽0 + стипендия) имеют строгий балл, контракт — выше шанс."
		}
		return "Merit Budget seats charge 0 + stipend with stricter cutoff; Contract raises odds."
	case modern.TuitionICLDeferred:
		if ru {
			return "Модель ICL: возврат кредита на обучение зависит только от будущего дохода."
		}
		return "Income-Contingent Loan (ICL): no credit wall; repaid only above income threshold."
	case modern.TuitionHighFeeNeedAid:
		if ru {
			return "Гос. вузы и частная элита: высокая цена, но мощные гранты для малоимущих."
		}
		return "Selective private elites pair high sticker prices with deep need-based aid."
	case modern.TuitionCitizenStipend:
		if ru {
			return "Гос. поддержка граждан: бесплатное обучение и ежемесячная стипендия."
		}
		return "Citizen public entitlement: tuition-free state seats with monthly stipend."
	default:
		if ru {
			return "Смешанная система: субсидированные государственные и платные частные программы."
		}
		return "Subsidized public system alongside selective fee-bearing options."
	}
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
			return pick("Ask +12% pay & +2 Rep (real rescind risk when unemployed or weak market)", "Запросить +12% и +2 Реп. (риск отзыва оффера при безработице)")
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

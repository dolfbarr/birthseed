package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func (e *Engine) QueryCharacter(lang string) CharacterView {
	ws := e.State
	v := CharacterView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	var curCity modern.CityComponent
	var curCC modern.CountryComponent
	var hasCurGeo bool
	if actor != nil {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
		v.CreditScore = actor.BaseStats["core:stat:credit_score"]

		pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
		if okPC {
			v.AgeYears = pc.AgeYears
			v.LifeStage = lifeStageKey(pc.AgeYears)
			v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
			if pc.ChildhoodActivity != "" {
				v.ChildhoodActivityText = e.RenderTextRef(lang, kernel.NewTextRef("modern.child_act."+pc.ChildhoodActivity, nil))
			}
			if pc.AgeYears >= 6 && pc.AgeYears < 18 {
				yap := modern.NormalizeYouthAllowancePolicy(pc.YouthAllowancePolicy)
				v.YouthAllowancePolicy = yap
				v.YouthAllowancePolicyText = e.RenderTextRef(lang, kernel.NewTextRef("modern.youth_allowance_policy."+yap, nil))
			}
			if pc.RetirementPursuit != "" {
				v.RetirementPursuitText = e.RenderTextRef(lang, kernel.NewTextRef("modern.ret_pursuit."+pc.RetirementPursuit, nil))
			}
			v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
			idOv := e.QueryIdentityOverview(lang)
			v.BioSexLabel = idOv.BioSexLabel
			v.GenderLabel = idOv.GenderLabel
			v.OrientationLabel = idOv.OrientationLabel
			v.TransitionLabel = idOv.TransitionLabel
			v.HeritageInline = idOv.HeritageInline
			v.HeritageFull = idOv.HeritageFull
			v.ReligionLabel = idOv.ReligionLabel
			v.ReligiosityLabel = idOv.ReligiosityLabel
			v.UpbringingReligionLabel = idOv.UpbringingReligionLabel
			v.BeliefSummary = idOv.BeliefSummary
			v.CongregationSummary = idOv.CongregationSummary
			v.ChurchTaxActive = idOv.ChurchTaxActive
			v.ChurchTaxNotice = idOv.ChurchTaxNotice
			for _, tr := range pc.Traits {
				v.TraitsText = append(v.TraitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.trait."+tr, nil)))
			}
			v.EarnedTraits = slices.Clone(pc.EarnedTraits)
			for _, etr := range pc.EarnedTraits {
				v.EarnedTraitsText = append(v.EarnedTraitsText, e.RenderTextRef(lang, kernel.NewTextRef("modern.earned."+etr, nil)))
			}
			v.IsSandbox = pc.Mode == modern.LaunchModeCustomBirth
			v.Innate = pc.Innate.Normalized()
			v.EduSoftCap = modern.SoftCapFor(v.Innate.Intellect)
			v.AboveEduSoftCap = actor.BaseStats["core:stat:education"] > v.EduSoftCap
			v.SocialSoftCap = modern.SoftCapFor(v.Innate.Charisma)
			v.AboveSocialSoftCap = actor.BaseStats["core:stat:reputation"] > v.SocialSoftCap
			congList := pc.RevealedCongenital
			if v.IsSandbox {
				congList = pc.CongenitalTraits
			}
			for _, ctr := range congList {
				v.RevealedCongenitalText = append(v.RevealedCongenitalText, e.RenderTextRef(lang, kernel.NewTextRef("modern.congenital."+ctr, nil)))
			}
			schoolStatus := pc.SchoolStatus
			if schoolStatus == "" {
				switch {
				case pc.AgeYears < 6:
					schoolStatus = modern.SchoolStatusNotYet
				case pc.AgeYears < 18:
					schoolStatus = modern.SchoolStatusEnrolled
				default:
					schoolStatus = modern.SchoolStatusCompleted
				}
			}
			v.SchoolStatus = schoolStatus
			v.SchoolStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.school."+schoolStatus, nil))
			if pc.SecondaryTrack != "" {
				v.SecondaryTrackText = e.RenderTextRef(lang, kernel.NewTextRef("modern.track."+pc.SecondaryTrack, nil))
			}
			if pc.SecondaryTrackID != "" {
				v.SecondaryTrackIDText = e.RenderTextRef(lang, kernel.NewTextRef("modern.sec_track."+pc.SecondaryTrackID, nil))
			}
			if pc.MagnetSchool != "" {
				v.MagnetSchoolText = e.RenderTextRef(lang, kernel.NewTextRef("modern.magnet."+pc.MagnetSchool, nil))
			}
			if pc.NationalExamID != "" {
				ex := modern.NationalExamForISO(e.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID))
				v.NationalExamText = e.RenderTextRef(lang, kernel.NewTextRef(ex.LocaleKey, nil))
				v.NationalExamScore = pc.NationalExamScore
			}
			v.ExamRetakeMonthsLeft = pc.ExamRetakeMonthsLeft
			if pc.EnrolledStudyMode != "" && pc.EnrolledStudyMode != modern.StudyModeFullTime {
				v.EnrolledStudyModeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.study_mode."+pc.EnrolledStudyMode, nil))
			}
			if pc.SemesterExchange != nil && pc.SemesterExchange.MonthsLeft > 0 {
				prog := e.RenderTextRef(lang, kernel.NewTextRef("modern.exchange."+pc.SemesterExchange.ProgramKey, nil))
				v.SemesterExchangeText = fmt.Sprintf("%s (%s, %dm)", prog, pc.SemesterExchange.HostISO3, pc.SemesterExchange.MonthsLeft)
			}
			v.HIndex = pc.HIndex
			for _, q := range pc.PersonalQuirks {
				shortQ := strings.TrimPrefix(q, "quirk:")
				v.PersonalQuirksText = append(v.PersonalQuirksText, e.RenderTextRef(lang, kernel.NewTextRef("modern.quirk."+shortQ, nil)))
			}
			v.MilitaryServiceMonths = pc.MilitaryServiceMonths
			if pc.Military != nil {
				v.MilitaryOfficerGrade = pc.Military.OfficerGrade
				v.MilitaryPensionVested = pc.Military.PensionVested
				v.MilitaryGIBillEligible = pc.Military.GIBillEligible
				if pc.Military.AcademyActive {
					if acad, okA := modern.MilitaryAcademyForISO(pc.Military.AcademyCountryISO3); okA {
						v.MilitaryAcademyText = fmt.Sprintf("%s (%dm)", e.RenderTextRef(lang, kernel.NewTextRef(acad.LocaleKey, nil)), pc.Military.AcademyMonthsLeft)
					}
				}
			}
			v.EnrolledDegree = pc.EnrolledDegree
			v.DegreeMonthsLeft = pc.DegreeMonthsLeft
			resISO := e.countryISO3For(ws, pc.ResidenceCountryID, pc.CitizenshipCountryID)
			v.ResidenceCountryISO3 = resISO
			if pc.EnrolledDegree != "" {
				enrISO := pc.EnrolledCountryISO3
				if enrISO == "" {
					enrISO = resISO
				}
				enrFullKey, _ := modern.DegreeLocaleKeys(enrISO, pc.EnrolledDegree, pc.EnrolledMajor)
				v.EnrolledDegreeText = e.RenderTextRef(lang, kernel.NewTextRef(enrFullKey, nil))
				if pc.EnrolledMajor != "" && e.Bundle != nil {
					if fac, ok := e.Bundle.Faculties[pc.EnrolledMajor]; ok {
						v.EnrolledMajorText = e.RenderTextRef(lang, kernel.NewTextRef(fac.ShortKey, nil))
						if pc.EnrolledSpecialization != "" {
							for _, sp := range fac.Specializations {
								if sp.ID == pc.EnrolledSpecialization {
									v.EnrolledSpecText = e.RenderTextRef(lang, kernel.NewTextRef(sp.NameKey, nil))
									break
								}
							}
						}
					}
				}
				if pc.EnrolledMinorMajor != "" && e.Bundle != nil {
					if mFac, ok := e.Bundle.Faculties[pc.EnrolledMinorMajor]; ok {
						v.EnrolledMinorText = e.RenderTextRef(lang, kernel.NewTextRef(mFac.ShortKey, nil))
					}
				}
			}
			v.HasScholarshipVoucher = pc.ScholarshipVoucherPct > 0 && ws.Clock.Tick <= pc.ScholarshipVoucherExpires
			v.PublicationsCount = pc.PublicationsCount
			v.PatentsCount = len(pc.Patents)
			for _, pat := range pc.Patents {
				if !pat.SpinoutLaunched {
					v.UnlaunchedPatentID = pat.ID
					break
				}
			}
			v.Degrees = slices.Clone(pc.Degrees)
			activeCredTags := e.actorActiveCredTags(ws, actor, resISO)
			hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeCredTags, resISO)
			if len(pc.EarnedDegrees) > 0 {
				for _, ed := range pc.EarnedDegrees {
					v.DegreesText = append(v.DegreesText, e.FormatEarnedDegreeLabel(lang, ed, hasMeister))
				}
			} else {
				for _, deg := range pc.Degrees {
					_, shortKey := modern.DegreeLocaleKeys(resISO, deg, "")
					v.DegreesText = append(v.DegreesText, e.RenderTextRef(lang, kernel.NewTextRef(shortKey, nil)))
				}
			}
			v.JobSearchActive = pc.JobSearchActive
			v.NotSeekingJob = pc.NotSeekingJob
			v.JobSearchTargetTrack = pc.JobSearchTargetTrack
			trackKey := "modern.career_track.auto"
			if pc.JobSearchTargetTrack != "" {
				trackKey = "modern.career_track." + pc.JobSearchTargetTrack
			}
			v.JobSearchTargetTrackText = e.RenderTextRef(lang, kernel.NewTextRef(trackKey, nil))
			v.JobSearchTargetBranch = pc.JobSearchTargetBranch
			if pc.ActiveInterview != nil {
				v.ActiveInterviewStage = pc.ActiveInterview.Stage
				v.ActiveInterviewRole = e.ResolveCareerRoleLabelForEntity(lang, pc.ActiveInterview.CareerDefID, "", actor.ID)
			}
			v.SeveranceMonthsLeft = pc.SeveranceMonthsLeft
			if pc.SeveranceMonthsLeft > 0 && pc.SeveranceMonthlyAmt > 0 {
				v.SeveranceMonthlyText = e.FormatDisplayMoney(pc.SeveranceMonthlyAmt, pc.SeveranceCurrency)
			}
			// v1.1.0 Regulated Professions training gauges, judicial restriction & license status.
			ru := lang == "ru"
			var regParts []string
			if pc.ClinicalTraining != nil && pc.ClinicalTraining.RequiredMonths > 0 {
				trLbl := "General"
				if ru {
					trLbl = "Терапия"
				}
				if pc.ClinicalTraining.Track == "surgery" {
					trLbl = "Surgery"
					if ru {
						trLbl = "Хирургия"
					}
				}
				if pc.ClinicalTraining.Completed {
					if ru {
						regParts = append(regParts, fmt.Sprintf("Ординатура (%s): завершена", trLbl))
					} else {
						regParts = append(regParts, fmt.Sprintf("Residency (%s): Completed", trLbl))
					}
				} else {
					if ru {
						regParts = append(regParts, fmt.Sprintf("Ординатура (%s): %d/%d мес.", trLbl, pc.ClinicalTraining.CompletedMonths, pc.ClinicalTraining.RequiredMonths))
					} else {
						regParts = append(regParts, fmt.Sprintf("Residency (%s): %d/%dm", trLbl, pc.ClinicalTraining.CompletedMonths, pc.ClinicalTraining.RequiredMonths))
					}
				}
			}
			if pc.LegalTraining != nil && pc.LegalTraining.RequiredMonths > 0 {
				if pc.LegalTraining.Completed {
					if ru {
						regParts = append(regParts, "Юр. стажировка: завершена")
					} else {
						regParts = append(regParts, "Legal Clerkship: Completed")
					}
				} else {
					if ru {
						regParts = append(regParts, fmt.Sprintf("Юр. стажировка: %d/%d мес.", pc.LegalTraining.CompletedMonths, pc.LegalTraining.RequiredMonths))
					} else {
						regParts = append(regParts, fmt.Sprintf("Legal Clerkship: %d/%dm", pc.LegalTraining.CompletedMonths, pc.LegalTraining.RequiredMonths))
					}
				}
			}
			v.RegulatedTrainingSummary = strings.Join(regParts, " · ")
			var discParts []string
			if len(pc.RevokedCredTags) > 0 {
				revTags := make([]string, 0, len(pc.RevokedCredTags))
				for t, on := range pc.RevokedCredTags {
					if on {
						revTags = append(revTags, t)
					}
				}
				slices.Sort(revTags)
				if len(revTags) > 0 {
					if ru {
						discParts = append(discParts, "Аннулировано: "+strings.Join(revTags, ", "))
					} else {
						discParts = append(discParts, "Revoked: "+strings.Join(revTags, ", "))
					}
				}
			}
			if len(pc.SuspendedCredUntil) > 0 {
				susTags := make([]string, 0, len(pc.SuspendedCredUntil))
				for t, until := range pc.SuspendedCredUntil {
					if until > ws.Clock.Tick {
						left := int(until - ws.Clock.Tick)
						if ru {
							susTags = append(susTags, fmt.Sprintf("%s (%dм)", t, left))
						} else {
							susTags = append(susTags, fmt.Sprintf("%s (%dm)", t, left))
						}
					}
				}
				slices.Sort(susTags)
				if len(susTags) > 0 {
					if ru {
						discParts = append(discParts, "Приостановлено: "+strings.Join(susTags, ", "))
					} else {
						discParts = append(discParts, "Suspended: "+strings.Join(susTags, ", "))
					}
				}
			}
			v.SuspendedCredentialsNote = strings.Join(discParts, " · ")

			// v1.2.0 Latent Predispositions: Fog-of-Discovery qualitative clues in Play mode; exact 1..20 in Sandbox.
			lat := modern.EffectiveLatentAptitudes(pc, ws.Seed, actor.ID)
			for _, ax := range modern.AllAptitudeAxes() {
				st := ""
				if pc.AptitudeDiscovery != nil {
					st = pc.AptitudeDiscovery[ax]
				}
				if key := modern.AptitudeClueLocaleKey(ax, lat.Axis(ax), st); key != "" {
					v.AptitudeClues = append(v.AptitudeClues, e.RenderTextRef(lang, kernel.NewTextRef(key, nil)))
				}
			}
			if v.IsSandbox {
				if ru {
					v.SandboxAptitudeSummary = fmt.Sprintf("Ан %d · Речь %d · Эст %d · Кин %d · Эмп %d · Стр %d · Практ %d",
						lat.Analytical, lat.Verbal, lat.Aesthetic, lat.Kinesthetic, lat.Empathic, lat.Strategic, lat.Practical)
				} else {
					v.SandboxAptitudeSummary = fmt.Sprintf("ANA %d · VRB %d · AES %d · KIN %d · EMP %d · STR %d · PRC %d",
						lat.Analytical, lat.Verbal, lat.Aesthetic, lat.Kinesthetic, lat.Empathic, lat.Strategic, lat.Practical)
				}
			}
			bgKey := pc.StartingWealthTier
			if bgKey == "" {
				bgKey = "middle"
			}
			v.FamilyWealthClass = pc.FamilyWealthClass
			if pc.FamilyWealthClass != "" {
				v.FamilyWealthClassText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+pc.FamilyWealthClass, nil))
				bgKey = pc.FamilyWealthClass
			} else {
				v.FamilyWealthClassText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+bgKey, nil))
			}
			v.BackgroundText = e.RenderTextRef(lang, kernel.NewTextRef("modern.background."+bgKey, nil))
			v.TrustFundLockedUSD = modern.ComputeLockedTrustFundsUSD(ws, e.Components, actor.ID)
			for _, tf := range pc.TrustFunds {
				if tf.Status == modern.TrustStatusLocked || tf.Status == modern.TrustStatusStipulationPending {
					if v.TrustFundUnlockAge == 0 || (tf.UnlockAge > 0 && tf.UnlockAge < v.TrustFundUnlockAge) {
						v.TrustFundUnlockAge = tf.UnlockAge
					}
				}
			}
			v.TrustFundRevealed = pc.AgeYears >= 16 && v.TrustFundLockedUSD > 0
			v.ActiveSideHustle = pc.ActiveSideHustle
			v.SideHustleMonths = pc.SideHustleMonths
			v.CanIncorporateSideHustle = pc.ActiveSideHustle != "" &&
				pc.ActiveSideHustle != modern.SideHustleTeenPartTime &&
				pc.SideHustleMonths >= 12 && pc.AgeYears >= 18 && !pc.Retired
			if pc.ActiveSideHustle != "" {
				v.ActiveSideHustleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.hustle."+pc.ActiveSideHustle, nil))
			}
			careTier := pc.ChildCareTier
			if careTier == "" {
				careTier = modern.ChildCareFamily
			}
			v.ChildCareTier = careTier
			v.ChildCareTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.childcare."+careTier, nil))
			pcMode := modern.NormalizeParentCareMode(pc.ParentCareMode)
			v.ParentCareMode = pcMode
			v.ParentCareText = e.RenderTextRef(lang, kernel.NewTextRef("modern.parent_care."+pcMode, nil))
			v.VisitedISO3s = slices.Clone(pc.VisitedISO3s)
			v.TripsTaken = pc.TripsTaken
			v.DynastyGeneration = modern.EffectiveDynastyGeneration(pc)
			if lang == "ru" {
				v.DynastySurname = pc.DynastySurnameRU
			} else {
				v.DynastySurname = pc.DynastySurnameEN
			}
			v.AncestorsCount = len(pc.DynastyLineage)
			v.TaxRetainerActive = pc.TaxRetainerActive || actorHasTaxRetainerItem(ws, e.Components, actor.ID)
			v.ActiveCivilCasesCount = len(pc.ActiveCivilCases)
			v.BucketCompletedCount, v.BucketTotalCount = modern.CountBucketProgress(pc.BucketList)
			if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
				v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
				if v.BirthCityName != "" {
					if lang == "ru" {
						if e.Bundle != nil && e.Bundle.Catalog != nil {
							genCity := e.Bundle.Catalog.InflectText("ru", v.BirthCityName, i18n.CaseGen, i18n.GenderUnknown, i18n.ClassCity, bEnt.DefID, "", false)
							v.BirthOriginText = "Родом " + e.Bundle.Catalog.AgreePreposition("ru", "из", genCity, bEnt.DefID, v.BirthCityName)
						} else {
							v.BirthOriginText = "Родом из " + v.BirthCityName
						}
					} else {
						v.BirthOriginText = "Born in " + v.BirthCityName
					}
				}
			}
			if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
				v.ResidenceCityName = e.RenderTextRef(lang, cEnt.NameRef)
				curCity, hasCurGeo, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
			}
			if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
				v.ResidenceCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
				if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](ctEnt, e.Components, modern.CompCountry); hasCC {
					curCC = cc
					v.CashSymbol = e.currencySymbol(cc.Currency)
					v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
					if hasCurGeo {
						ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
						sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
						agg := e.itemAggregateEffects(ws, actor.ID)
						rentL, livL, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, curCity, curCC, pc, ownsPrimary, sharedHousing, agg)
						if pc.PrimaryLeaseContractID != 0 {
							if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
								rentL = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, curCC.Currency)
							}
						}
						v.MonthlyRentLocal = rentL
						v.MonthlyLivingLocal = livL
					}
					v.ActiveLoans = e.QueryLoans(lang)
					scaledW := modern.ScaledNominalAmount(curCity.MedianFormalWage, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
					qualI := e.qualifyingMonthlyIncomeLocal(ws, actor, pc, curCC)
					v.CreditLineLimitLocal = modern.ComputeCreditLineLimit(scaledW, actor.BaseStats["core:stat:credit_score"], qualI)
					if _, _, inclLimitMult := modern.FinancialInclusionCreditAdjustment(curCC.AccountOwnershipRate); inclLimitMult < 1.0 && v.CreditLineLimitLocal > 0 {
						v.CreditLineLimitLocal = kernel.Amount(math.Round(float64(v.CreditLineLimitLocal) * inclLimitMult))
					}
					if _, creditCrisis, _ := macroCreditHooks(ws, e.Components, pc.ResidenceCountryID); creditCrisis && v.CreditLineLimitLocal > 0 {
						v.CreditLineLimitLocal = (v.CreditLineLimitLocal * 50) / 100
					}
					v.UnionActive = pc.UnionActive
					v.UnionSectorID = pc.UnionSectorID
					if pc.UnionSectorID != "" {
						v.UnionSectorLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+pc.UnionSectorID, nil))
					}
					var unionSalLocal kernel.Amount
					if carTmp, okCT, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCT && carTmp.EmployerID != 0 && carTmp.MonthlySalary > 0 {
						unionSalLocal = modern.ConvertCurrencyFX(ws, carTmp.MonthlySalary, carTmp.Currency, curCC.Currency)
					}
					v.UnionDuesLocal = modern.ComputeUnionMonthlyDues(unionSalLocal, scaledW)
					v.UnionDuesText = e.FormatDisplayMoney(v.UnionDuesLocal, curCC.Currency)
					for _, ln := range v.ActiveLoans {
						switch ln.LoanKind {
						case modern.LoanKindCreditLine:
							v.CreditLineUsedLocal += modern.ConvertCurrencyFX(ws, ln.RemainingPrincipal, ln.Currency, curCC.Currency)
						case modern.LoanKindSBLOC:
							v.SBLOCLoanID = ln.LoanID
							v.SBLOCUsedLocal += modern.ConvertCurrencyFX(ws, ln.RemainingPrincipal, ln.Currency, curCC.Currency)
							v.SBLOCMarginCallCount += ln.MarginCallCount
						}
					}
					v.CreditLineLimitText = e.FormatDisplayMoney(v.CreditLineLimitLocal, curCC.Currency)
					v.CreditLineUsedText = e.FormatDisplayMoney(v.CreditLineUsedLocal, curCC.Currency)

					collatLocal, _, _ := modern.ComputeEligibleSBLOCCollateral(ws, e.Components, actor.ID, curCC.Currency)
					v.SBLOCCollateralLocal = collatLocal
					v.SBLOCCollateralText = e.FormatDisplayMoney(collatLocal, curCC.Currency)
					v.SBLOCLimitLocal = modern.ComputeSBLOCMaxLimit(collatLocal)
					v.SBLOCLimitText = e.FormatDisplayMoney(v.SBLOCLimitLocal, curCC.Currency)
					v.SBLOCUsedText = e.FormatDisplayMoney(v.SBLOCUsedLocal, curCC.Currency)
					v.SBLOCLTVPct = modern.ComputeSBLOCLTV(v.SBLOCUsedLocal, collatLocal) * 100.0
					spreadAdd, _, _ := macroCreditHooks(ws, e.Components, pc.ResidenceCountryID)
					pRate := 0.04
					if ct := ws.Entities.Get(pc.ResidenceCountryID); ct != nil {
						pRate = ct.BaseStats["modern:stat:policy_rate"]
					}
					v.SBLOCAnnualRate, _ = modern.ComputeSBLOCAnnualRate(pRate, spreadAdd)
					v.TotalCharityDonatedText = e.FormatDisplayMoney(pc.TotalCharityDonatedUSD, kernel.ReserveCurrency)
					v.HasPhilanthropistTrait = modern.HasTrait(pc.EarnedTraits, modern.EarnedPhilanthropist)
					v.ActiveAngelCount, v.ActiveLPCount = modern.SortedActiveAngelAndLPCounts(pc)
					if pc.Foundation != nil {
						v.FoundationActive = true
						v.FoundationFocus = modern.NormalizeFoundationFocus(pc.Foundation.Focus)
						v.FoundationFocusLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.foundation.focus."+v.FoundationFocus, nil))
						if pc.Foundation.EscrowEntityID != 0 {
							v.FoundationCorpusLocal = ws.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
							v.FoundationCorpusText = e.FormatDisplayMoney(v.FoundationCorpusLocal, pc.Foundation.Currency)
						}
						v.FoundationGrantsPaidText = e.FormatDisplayMoney(pc.Foundation.TotalGrantsPaid, pc.Foundation.Currency)
					}
				}
			}
			v.HousingMode = pc.HousingMode
			v.HousingTier = pc.HousingTier
			v.HousingModeText = housingModeLabel(lang, pc.HousingMode)
			v.HousingTierText = housingTierLabel(lang, pc.HousingTier)
			if pc.PrimaryLeaseContractID != 0 && ws.Clock.Tick < pc.LeaseLockUntilTick {
				v.LeaseLockMonths = int(pc.LeaseLockUntilTick - ws.Clock.Tick)
			}
			v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))
			v.LifestyleTier = pc.LifestyleTier
			v.LifestyleText = e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+pc.LifestyleTier, nil))
			v.ResidencyMonths = pc.ResidencyMonths
			v.ResidencyText = FormatHumanDuration(pc.ResidencyMonths, lang)
			v.BankruptUntilTick = pc.BankruptUntilTick
			v.BankruptcyCount = pc.BankruptcyCount
			v.EmergencyHousingMonths = pc.EmergencyHousingMonths
			if hasCurGeo {
				st := e.computeSurvivalStatus(lang, ws, actor, pc, curCity, curCC)
				v.BankruptMonthsLeft = st.BankruptMonthsLeft
				v.CanFileBankruptcy = st.CanFileBankruptcy
				v.WelfareTierText = st.WelfareTierText
				v.WelfareProgramText = st.WelfareProgramText
				v.WelfareMonthsLeft = pc.WelfareMonthsLeft
				v.WelfareMonthlyText = st.WelfareMonthlyText
				v.CanApplyUI = st.CanApplyUI
				v.CanApplyBasicAid = st.CanApplyBasicAid
				v.CanDayLabor = st.CanDayLabor
				v.CanFamilyShelter = st.CanFamilyShelter
			}
			v.Retired = pc.Retired
			if ws.Clock.Tick < pc.CampaignCooldownUntil {
				v.CampaignCooldownMonths = int(pc.CampaignCooldownUntil - ws.Clock.Tick)
			}
			legalStatus := pc.LegalStatus
			if legalStatus == "" {
				legalStatus = modern.LegalStatusClean
			}
			v.LegalStatus = legalStatus
			v.Incarcerated = legalStatus == modern.LegalStatusIncarcerated
			v.LegalStatusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.legal."+legalStatus, nil))
			v.ConscriptionStatus = string(pc.Conscription.Status)
			v.ConscriptionMonthsLeft = pc.Conscription.MonthsLeft
			if pc.Conscription.Status != modern.ConscriptionStatusNone {
				stText := e.RenderTextRef(lang, kernel.NewTextRef("modern.conscription.status."+string(pc.Conscription.Status), nil))
				if modern.IsInAnyActiveConscription(pc.Conscription) && pc.Conscription.MonthsLeft > 0 {
					dur := FormatHumanDuration(pc.Conscription.MonthsLeft, lang)
					stText = fmt.Sprintf("%s (%s)", stText, dur)
					v.ConscriptionBadge = stText
				} else if pc.Conscription.Status == modern.ConscriptionStatusDeferred || pc.Conscription.Status == modern.ConscriptionStatusEvaded {
					v.ConscriptionBadge = stText
				}
				v.ConscriptionStatusText = stText
			}
			if actor.Tags[modern.TagVeteranService] {
				v.VeteranBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.conscription.veteran_badge", nil))
			}
			nwUSD := e.NetWorthUSD(actor.ID)
			burnLocal := v.MonthlyRentLocal + v.MonthlyLivingLocal
			if hasCurGeo && burnLocal < curCity.MedianFormalWage/2 {
				scaledFloor := modern.ScaledNominalAmount(curCity.MedianFormalWage/2, curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
				if scaledFloor > burnLocal {
					burnLocal = scaledFloor
				}
			}
			if burnLocal <= 0 {
				burnLocal = 100_000
			}
			runwayMonths := float64(v.CashLocal) / float64(burnLocal)
			v.FinancialHardship = ws.Clock.Tick < pc.BankruptUntilTick || nwUSD <= 0 || runwayMonths < 2.0
			v.FinanciallyIndependent = !v.FinancialHardship && (nwUSD >= 50_000_000 || runwayMonths >= 24.0)
			v.ComplianceRisk = pc.ComplianceRisk
			v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
			v.OffshoreJurisdiction = pc.OffshoreJurisdiction
			v.LegalDefenseTier = pc.LegalDefenseTier
			v.IncarceratedUntilTick = pc.IncarceratedUntilTick
			v.IllicitHeat = pc.IllicitHeat
			v.DirtyProceedsUSD = pc.DirtyProceedsUSD
			v.UnderworldRep = pc.UnderworldRep
			v.ParoleMonthsLeft = pc.ParoleMonthsRemaining
			actConv, _ := modern.CountActiveConvictions(pc.CriminalRecord)
			v.ActiveConvictions = actConv
			v.RacketActive = pc.RacketActive
			chSyn := loadSyndicate(actor, e.Components)
			v.SyndicateRank = chSyn.Rank
			if chSyn.Rank > modern.SyndRankNone {
				v.SyndicateRankText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", chSyn.Rank), nil))
			}
			v.InWitnessProtection = chSyn.InWitnessProtection
			v.WiretapPct = int(chSyn.Investigation.WiretapEvidence + 0.5)
			v.BioAgeOffsetYears = pc.BioAgeOffsetYears
			v.JournalHistory = slices.Clone(pc.JournalHistory)
			if taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID); taxEnt != nil {
				v.TaxResidencyCountry = e.RenderTextRef(lang, taxEnt.NameRef)
			}
			var monthlyRoyalty kernel.Amount
			localFX := ws.Ledger.FXRates[curCC.Currency]
			if localFX <= 0 {
				localFX = 1.0
			}
			for _, c := range ws.Contracts.ActiveInflows() {
				if c.Payee != actor.ID || c.Kind != "ip_royalty" || c.Amount <= 0 {
					continue
				}
				if curCC.Currency == "" || c.Resource == curCC.Currency {
					monthlyRoyalty += c.Amount
				} else {
					cFX := ws.Ledger.FXRates[c.Resource]
					if cFX <= 0 {
						cFX = 1.0
					}
					monthlyRoyalty += kernel.Amount(math.Round(float64(c.Amount) / cFX * localFX))
				}
			}
			v.MonthlyRoyaltyLocal = monthlyRoyalty
			if monthlyRoyalty > 0 {
				v.MonthlyRoyaltyText = e.FormatDisplayMoney(monthlyRoyalty, curCC.Currency)
			}
		}
		if car, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); ok && car.EmployerID != 0 {
			v.Employed = true
			if empEnt := ws.Entities.Get(car.EmployerID); empEnt != nil {
				v.EmployerName = e.RenderTextRef(lang, empEnt.NameRef)
			}
			if def, hasDef := e.Bundle.Careers[car.CareerDefID]; hasDef {
				v.RoleName = e.ResolveCareerRoleLabelForEntity(lang, car.CareerDefID, car.SectorID, actor.ID)
				branch := car.Branch
				if branch == "" {
					branch = def.Branch
				}
				gradeKey := car.GradeKey
				if gradeKey == "" {
					gradeKey = def.GradeKey
				}
				v.RoleBranch = branch
				if branch != "" {
					v.RoleBranchText = e.RenderTextRef(lang, kernel.NewTextRef("modern.branch."+branch, nil))
				}
				if gradeKey != "" {
					v.RoleGradeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.grade."+gradeKey, nil))
				}
				v.RoleBadge = e.FormatCareerGradeBadge(lang, branch, gradeKey)
			} else {
				v.RoleName = e.ResolveCareerRoleLabelForEntity(lang, car.CareerDefID, car.SectorID, actor.ID)
				branch := car.Branch
				gradeKey := car.GradeKey
				if car.CareerDefID == "direct_offer" {
					if branch == "" {
						branch = modern.BranchCore
					}
					if gradeKey == "" {
						gradeKey = "middle"
					}
				}
				v.RoleBadge = e.FormatCareerGradeBadge(lang, branch, gradeKey)
			}
			remoteTier := car.RemoteTier
			if remoteTier == "" {
				remoteTier = modern.RemoteOnsite
			}
			v.RemoteTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+remoteTier, nil))
			if modern.IsJudicialRole(car.CareerDefID) {
				if lang == "ru" {
					v.JudicialRestrictionNote = "Разделение властей: бизнес, подработки и синдикаты запрещены"
				} else {
					v.JudicialRestrictionNote = "Separation of Powers: business, side-hustles & syndicates barred"
				}
			}
			v.CurrentRung = car.Rung
			v.SalaryText = e.FormatDisplayMoney(car.MonthlySalary, car.Currency)
			v.TenureMonths = car.TenureMonths
			v.TenureText = FormatHumanDuration(car.TenureMonths, lang)
			empCPI, baseCPI := curCC.CPIIndex, car.LastCOLACPIIndex
			if empCtry := ws.Entities.Get(car.EmployerCountryID); empCtry != nil {
				if ecc, hasEC, _ := kernel.GetComponent[modern.CountryComponent](empCtry, e.Components, modern.CompCountry); hasEC && ecc.CPIIndex > 0 {
					empCPI = ecc.CPIIndex
				}
			}
			if empCPI <= 0 {
				empCPI = 1.0
			}
			if baseCPI <= 0 {
				baseCPI = 1.0
			}
			colaGap := modern.ComputeCOLAGap(empCPI, baseCPI)
			v.COLAGapPct = colaGap * 100.0
			if pCur, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP && pCur.CommandCooldowns != nil {
				if until := pCur.CommandCooldowns[CmdNegotiateCOLARaise]; until > ws.Clock.Tick {
					v.COLACooldownMonths = int(until - ws.Clock.Tick)
				}
			}
			if v.COLACooldownMonths == 0 && car.LastCOLANegotiateTick > 0 && ws.Clock.Tick-car.LastCOLANegotiateTick < 12 {
				v.COLACooldownMonths = int(12 - (ws.Clock.Tick - car.LastCOLANegotiateTick))
			}
			v.COLAAvailable = colaGap >= 0.03 && v.COLACooldownMonths == 0
			if hasCurGeo {
				v.MonthlyIncomeLocal, v.MonthlyTaxLocal = e.monthlyIncomeAndTaxLocal(ws, pc, car, curCC)
				v.MonthlyPensionContribLocal = e.monthlyPayrollPensionLocal(ws, pc, car, curCC)
				v.MonthlyTaxLocal += v.MonthlyPensionContribLocal
			} else {
				v.MonthlyIncomeLocal = car.MonthlySalary
			}
		}
		if hasCurGeo {
			v.MonthlyPassiveIncomeLocal = e.monthlyPassiveIncomeLocal(ws, actor, curCC)
			cRung, cTitleKey, cSal, cCamp, cAppr := e.actorCivicSalaryLocal(ws, actor, pc, curCC)
			v.CivicRung = cRung
			v.CivicApproval = cAppr
			v.CivicCampaignActive = cCamp
			v.CivicSalaryLocal = cSal
			if cTitleKey != "" {
				v.CivicTitleText = e.RenderTextRef(lang, kernel.NewTextRef(cTitleKey, nil))
			}
			if !v.Employed && v.CivicTitleText != "" {
				v.RoleName = v.CivicTitleText
				if v.SalaryText == "" && cSal > 0 {
					v.SalaryText = e.FormatDisplayMoney(cSal, curCC.Currency)
				}
			}
			v.MonthlyIncomeLocal += cSal
		}
		if retUSD := modern.EstimateTotalRetirementBalanceUSD(ws, pc); retUSD > 0 {
			v.RetirementBalanceText = e.FormatDisplayMoney(retUSD, kernel.ReserveCurrency)
			v.HasRetirementInfo = true
		}
		if pc.Retired && hasCurGeo {
			_, _, _, penMonthly := modern.EstimateMonthlyStatePensionBreakdown(ws, e.Components, actor.ID, pc, pc.PensionClaimAge)
			if penMonthly > 0 {
				v.StatePensionText = e.FormatDisplayMoney(penMonthly, curCC.Currency)
				v.HasRetirementInfo = true
			}
		}
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
			itEnt := ws.Entities.Get(edge.To)
			if itEnt == nil || !itEnt.Alive {
				continue
			}
			if itEnt.Kind == kernel.KindBusiness {
				v.OwnedBusinessCount++
				continue
			}
			if itEnt.Kind == kernel.KindFirm {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](itEnt, e.Components, modern.CompFirm); okF && fc.PlayerOwned {
					v.OwnedBusinessCount++
				}
				continue
			}
			if itEnt.Kind != kernel.KindItem {
				continue
			}
			if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); ok {
				if ic.IsHeirloom {
					v.HeirloomCount++
				}
				originName := ic.HeirloomOriginNameEN
				if lang == "ru" && ic.HeirloomOriginNameRU != "" {
					originName = ic.HeirloomOriginNameRU
				}
				v.OwnedItems = append(v.OwnedItems, OwnedItemRow{
					EntityID:           itEnt.ID,
					DefID:              ic.DefID,
					Name:               e.RenderTextRef(lang, itEnt.NameRef),
					PriceText:          e.FormatDisplayMoney(ic.PurchasePrice, ic.Currency),
					IsHeirloom:         ic.IsHeirloom,
					HeirloomOriginName: originName,
					HeirloomGenCount:   ic.HeirloomGenCount,
				})
			}
		}
	}

	perMonth := "/month"
	if lang == "ru" {
		perMonth = "/мес."
	}
	// Active Job Search Board: display discovered vacancies (pc.JobBoardDefIDs) when populated;
	// stays empty until the player actively runs [H: Job Hunt] rather than dumping all global roles.
	var careerList []modern.CareerDef
	var actorDegrees []string
	var earnedDegrees []modern.EarnedDegree
	var activeTags []string
	var effHist []modern.TrackExperience
	var activeCar modern.CareerComponent
	hasMobilityLimit := false
	hasMeister := false
	var hobAct *modern.HobbiesComponent
	var ageYears, cha, coachMo int
	var hasBach bool
	workISO3 := v.ResidenceCountryISO3
	if workISO3 == "" {
		workISO3 = "USA"
	}
	if actor != nil {
		activeCar, _, _ = kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okPC {
			v.Health = e.buildHealthSummary(lang, actor, pc, curCC)
			v.Hobbies = e.buildHobbiesSummary(lang, actor, curCC)
			hobAct = e.actorHobbies(ws, actor)
			ageYears = pc.AgeYears
			cha = pc.Innate.Normalized().Charisma
			hcAct, hasHCAct, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
			var hcPtr *modern.HealthComponent
			if hasHCAct {
				hcPtr = &hcAct
			}
			hasMobilityLimit = modern.HasMobilityLimitation(pc.CongenitalTraits, hcPtr)
			actorDegrees = pc.Degrees
			earnedDegrees = pc.EarnedDegrees
			activeTags = e.actorActiveCredTags(ws, actor, workISO3)
			hasMeister = modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
			hasBach = modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", workISO3, hasMeister)
			effHist = modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, ws.Clock.Tick)
			coachMo = modern.CoachingMonthsFromHistory(effHist)
			v.TotalWorkMonths = modern.TotalCareerMonths(effHist)
			for _, h := range effHist {
				dec := modern.DecayTrackExperience(h, activeCar, ws.Clock.Tick)
				trackTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career_track."+h.TrackID, nil))
				peakRoleID := h.PeakRoleDefID
				if peakRoleID == "" {
					peakRoleID = h.LastCareerDefID
				}
				peakRoleName := e.ResolveCareerRoleLabelForEntity(lang, peakRoleID, h.TrackID, actor.ID)
				gradeKey := h.LastGradeKey
				if e.Bundle != nil {
					if cdef, hasDef := e.Bundle.Careers[peakRoleID]; hasDef && cdef.GradeKey != "" {
						gradeKey = cdef.GradeKey
					}
				}
				if gradeKey == "" {
					gradeKey = "entry"
				}
				v.Resume = append(v.Resume, ResumeTrackRow{
					TrackID:        h.TrackID,
					TrackText:      trackTxt,
					TotalMonths:    h.TotalMonths,
					DurationText:   FormatHumanDuration(h.TotalMonths, lang),
					PeakRung:       h.PeakRung,
					EffectiveRung:  dec.EffRung,
					PeakBranch:     h.PeakBranch,
					PeakGradeBadge: e.FormatCareerGradeBadge(lang, h.PeakBranch, gradeKey),
					PeakGradeText:  e.RenderTextRef(lang, kernel.NewTextRef("modern.grade."+gradeKey, nil)),
					PeakRoleName:   peakRoleName,
					GapMonths:      dec.GapMonths,
					IsStale:        dec.IsStale,
				})
			}
			slices.SortFunc(v.Resume, func(a, b ResumeTrackRow) int {
				if n := cmp.Compare(b.EffectiveRung, a.EffectiveRung); n != 0 {
					return n
				}
				if n := cmp.Compare(b.TotalMonths, a.TotalMonths); n != 0 {
					return n
				}
				return cmp.Compare(a.TrackID, b.TrackID)
			})

			// Build deterministic track cycle order: Auto -> Resume tracks -> Earned Degree favored tracks -> remaining canonical tracks.
			v.CandidateTracks = append(v.CandidateTracks, "")
			for _, r := range v.Resume {
				if r.TrackID != "" && !slices.Contains(v.CandidateTracks, r.TrackID) {
					v.CandidateTracks = append(v.CandidateTracks, r.TrackID)
				}
			}
			if e.Bundle != nil {
				for _, d := range pc.EarnedDegrees {
					if fac, ok := e.Bundle.Faculties[d.MajorID]; ok {
						for _, tr := range fac.FavoredTracks {
							if tr != "" && !slices.Contains(v.CandidateTracks, tr) {
								v.CandidateTracks = append(v.CandidateTracks, tr)
							}
						}
					}
				}
			}
			for _, tr := range modern.CanonicalCareerTracks() {
				if !slices.Contains(v.CandidateTracks, tr) {
					v.CandidateTracks = append(v.CandidateTracks, tr)
				}
			}

			boardIDs := pc.JobBoardDefIDs
			// PT-41: Dynamically hydrate empty job board when JobSearchActive is on (read-only projection).
			if len(boardIDs) == 0 && pc.JobSearchActive && e.Bundle != nil {
				dynRNG := kernel.SplitRNG(ws.Seed, fmt.Sprintf("job_board_hydrate:%d", pc.JobSearchMonthsActive), actor.ID, ws.Clock.Tick)
				boardIDs = modern.BuildJobSearchBoardCatalog(modern.JobSearchBoardInput{
					Careers:           e.Bundle.CareerList(),
					Faculties:         e.Bundle.FacultyList(),
					Edu:               v.Education,
					Earned:            pc.EarnedDegrees,
					Legacy:            pc.Degrees,
					ActiveCredTags:    activeTags,
					Congenital:        pc.CongenitalTraits,
					WorkISO3:          workISO3,
					HasMeister:        hasMeister,
					History:           pc.CareerHistory,
					ActiveCareer:      activeCar,
					CurrentTick:       ws.Clock.Tick,
					TargetTrack:       pc.JobSearchTargetTrack,
					TargetBranch:      pc.JobSearchTargetBranch,
					PublicationsCount: pc.PublicationsCount,
					Hobbies:           hobAct,
					AgeYears:          ageYears,
					Reputation:        v.Reputation,
					Charisma:          cha,
					MobilityImpaired:  hasMobilityLimit,
					CoachMonths:       coachMo,
					RNG:               dynRNG,
				})
			}
			for _, id := range boardIDs {
				if cdef, has := e.Bundle.Careers[id]; has {
					careerList = append(careerList, cdef)
				}
			}
		}
	}
	for _, cdef := range careerList {
		estSal := ""
		if hasCurGeo && curCity.MedianFormalWage > 0 {
			scale := modern.NominalScale(curCC.CPIIndex, ws.RedenomFactor[curCC.Currency])
			secBonus := 0.0
			if curCity.SectorBonuses != nil {
				secBonus = curCity.SectorBonuses[cdef.SectorID]
			}
			sal := modern.ComputeJobOfferSalary(modern.JobOfferSalaryInput{
				MedianFormalWage: curCity.MedianFormalWage,
				GDPPerCapUSD:     curCC.GDPPerCapitaUSD,
				SectorID:         cdef.SectorID,
				Rung:             cdef.Rung,
				WageMult:         cdef.WageMult,
				SectorBonus:      secBonus,
				Scale:            scale,
			})
			estSal = e.FormatDisplayMoney(sal, curCC.Currency) + perMonth
		}
		wlKey := "standard"
		if cdef.BandwidthCost <= 44 {
			wlKey = "light"
		} else if cdef.BandwidthCost >= 50 {
			wlKey = "demanding"
		}
		reqDegText := ""
		if cdef.RequiredDegree != "" {
			reqDegMajor := modern.PrimaryMajorForTrack(cdef.TrackID)
			if len(cdef.RequiredMajors) > 0 {
				reqDegMajor = cdef.RequiredMajors[0]
			}
			_, degShort := modern.DegreeLocaleKeys(workISO3, cdef.RequiredDegree, reqDegMajor)
			reqDegText = e.RenderTextRef(lang, kernel.NewTextRef(degShort, nil))
		}
		techWaiver := modern.HasTechHobbySynergy(hobAct) && (cdef.ID == "it_support_tech" || cdef.ID == "junior_developer")
		degBlocked := cdef.RequiredDegree != "" && !techWaiver && !modern.SatisfiesDegree(earnedDegrees, actorDegrees, cdef.RequiredDegree, "", workISO3, hasMeister)
		mm := modern.EvaluateCareerMajorMatchWithFaculties(cdef, earnedDegrees, actorDegrees, workISO3, hasMeister, e.Bundle.FacultyList())
		expMatch := modern.EvaluateCareerExperienceMatch(cdef, effHist, activeCar, earnedDegrees, actorDegrees, activeTags, workISO3, hasMeister, ws.Clock.Tick)
		majorBlocked := mm.HardBlocked
		licBlocked := cdef.RequiredCredTag != "" && !slices.Contains(activeTags, cdef.RequiredCredTag)
		hobGateBlocked := false
		hobGateReason := ""
		if modern.IsSpecialHobbyCareer(cdef.ID) {
			if okHob, reasonHob := modern.MeetsHobbyCareerGate(cdef.ID, ageYears, v.Reputation, cha, hasBach, hasMobilityLimit, coachMo, hobAct); !okHob {
				hobGateBlocked = true
				hobGateReason = reasonHob
			}
		}
		civicOfficeBlocked := v.CivicRung >= 2
		gateReason := ""
		if civicOfficeBlocked {
			gateReason = e.RenderTextRef(lang, kernel.NewTextRef("modern.err.cmd.civic_office_prereq", nil))
		} else if lang == "ru" {
			switch {
			case degBlocked:
				gateReason = "Нет диплома"
			case majorBlocked:
				gateReason = "Нужен профиль"
			case licBlocked:
				gateReason = "Нужна лицензия"
			case hobGateBlocked:
				gateReason = localizeHobbyCareerGateReason(hobGateReason, true)
			}
		} else {
			switch {
			case degBlocked:
				gateReason = "No degree"
			case majorBlocked:
				gateReason = "Needs major"
			case licBlocked:
				gateReason = "Needs license"
			case hobGateBlocked:
				gateReason = localizeHobbyCareerGateReason(hobGateReason, false)
			}
		}
		matchBadge := ""
		switch {
		case cdef.RequiredCredTag != "" && slices.Contains(activeTags, cdef.RequiredCredTag):
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.licensed", nil))
		case expMatch.TrackMatch:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.track", nil))
		case mm.ExactMajor:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.degree", nil))
		case expMatch.MgmtTransfer || expMatch.AdjacentMatch || mm.MinorMatch:
			matchBadge = e.RenderTextRef(lang, kernel.NewTextRef("modern.match.pivot", nil))
		}
		trackID := cdef.TrackID
		trackText := e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+cdef.SectorID, nil))
		if trackID != "" {
			trackText = e.RenderTextRef(lang, kernel.NewTextRef("modern.career_track."+trackID, nil))
		}
		v.Careers = append(v.Careers, CareerOptionRow{
			DefID:              cdef.ID,
			Name:               e.RenderTextRef(lang, kernel.NewTextRef(cdef.NameKey, nil)),
			SectorID:           cdef.SectorID,
			SectorText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.sector."+cdef.SectorID, nil)),
			TrackID:            cdef.TrackID,
			TrackText:          trackText,
			Branch:             cdef.Branch,
			GradeKey:           cdef.GradeKey,
			GradeBadge:         e.FormatCareerGradeBadge(lang, cdef.Branch, cdef.GradeKey),
			Rung:               cdef.Rung,
			RequiredDegree:     cdef.RequiredDegree,
			RequiredDegreeText: reqDegText,
			MinEducation:       cdef.MinEducation,
			WageMult:           cdef.WageMult,
			EstSalaryText:      estSal,
			BandwidthCost:      cdef.BandwidthCost,
			WorkloadText:       e.RenderTextRef(lang, kernel.NewTextRef("modern.workload."+wlKey, nil)),
			RemoteTier:         cdef.RemoteTier,
			RemoteText:         e.RenderTextRef(lang, kernel.NewTextRef("modern.remote."+cdef.RemoteTier, nil)),
			MobilityBlocked:    hasMobilityLimit && cdef.ID == "field_technician",
			DegreeBlocked:      degBlocked,
			MajorBlocked:       majorBlocked,
			LicenseBlocked:     licBlocked,
			CivicOfficeBlocked: civicOfficeBlocked,
			GateReason:         gateReason,
			MatchBadge:         matchBadge,
			ExpOddsDelta:       expMatch.InterviewDelta,
		})
	}
	if v.JobSearchTargetTrack != "" {
		matchCount := 0
		for _, row := range v.Careers {
			if row.TrackID == v.JobSearchTargetTrack {
				matchCount++
			}
		}
		if matchCount < 6 || e.trackHasUnrecertifiedLicense(actor, v.JobSearchTargetTrack, activeTags, workISO3) {
			v.JobSearchFilterHint = e.buildJobSearchFilterHint(lang, actor, v.JobSearchTargetTrack, v.JobSearchTargetTrackText, earnedDegrees, actorDegrees, activeTags, workISO3, hasMeister)
		}
	}
	return v
}

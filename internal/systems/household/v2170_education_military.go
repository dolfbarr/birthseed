package household

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickV2170Monthly runs v2.17.0 Wave H monthly lifecycle hooks for school tracking,
// exam retake years, clinical futoko school refusal, semester exchange, research citations,
// foreign license adaptation bridges, military academies, 20-year military pensions, and survivor stipends.
func (s *System) tickV2170Monthly(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	if ws == nil || ent == nil || !ent.Alive || pc == nil {
		return
	}

	// 1. G1: Personal taste & quirk tags emerge organically between ages 10 and 16.
	if ent.ID == ws.ActiveActorID && pc.AgeYears >= 10 && pc.AgeYears <= 16 && len(pc.PersonalQuirks) == 0 {
		qRNG := kernel.SplitRNG(ws.Seed, "youth_quirks", ent.ID, ws.Clock.Tick)
		pc.PersonalQuirks = modern.SampleYouthQuirkTags(cc.ISO3, pc.Traits, qRNG)
	}

	// 2. G1: Magnet high-school monthly aptitude & hobby XP velocity uplift (ages 12-17).
	if pc.AgeYears >= 12 && pc.AgeYears < 18 && pc.MagnetSchool != "" && pc.SchoolStatus == modern.SchoolStatusEnrolled && !pc.HasAnyEnrolledDegree() {
		eduMult, hobbyMult, _ := modern.MagnetMonthlyBonuses(pc.MagnetSchool)
		if eduMult > 1.0 {
			bonusEdu := (eduMult - 1.0) * 0.28
			ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+bonusEdu, 0, 100)
		}
		if hobbyMult > 1.0 {
			if hob, okH, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH && len(hob.Hobbies) > 0 {
				changed := false
				for i := range hob.Hobbies {
					if hob.Hobbies[i].Active && !hob.Hobbies[i].InjuryPaused {
						hob.Hobbies[i].Skill = kernel.Clamp(hob.Hobbies[i].Skill+(hobbyMult-1.0)*0.45, 0, 100)
						changed = true
					}
				}
				if changed {
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompHobbies, hob)
				}
			}
		}
	}

	// 3. G1: Clinical school refusal (futoko) monthly check for stressed youth ages 10-17.
	if ent.ID == ws.ActiveActorID && pc.AgeYears >= 10 && pc.AgeYears < 18 &&
		pc.SchoolStatus == modern.SchoolStatusEnrolled && !pc.HasAnyEnrolledDegree() && !pc.HomeschoolActive && !pc.FutokoActive {
		hasAnxDep := false
		if hc, okHC, _ := kernel.GetComponent[modern.HealthComponent](ent, ctx.Components, modern.CompHealth); okHC {
			if _, okA := modern.HasChronic(&hc, modern.MHKindAnxiety); okA {
				hasAnxDep = true
			}
			if _, okD := modern.HasChronic(&hc, modern.MHKindDepression); okD {
				hasAnxDep = true
			}
		}
		if haz := modern.FutokoTriggerHazard(ent.BaseStats[statStress], hasAnxDep, cc.ISO3); haz > 0 {
			if kernel.SplitRNG(ws.Seed, "futoko_onset", ent.ID, ws.Clock.Tick).Float64() < haz {
				pc.FutokoActive = true
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.futoko_onset", nil), nil)
			}
		}
	}

	// 4. G1: Cram-school retake year (ronin / jaesu / fudu) 12-month tick.
	if pc.ExamRetakeMonthsLeft > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		eduGain := modern.ApplySoftCapGain(
			ent.BaseStats[statEducation],
			0.65,
			modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
			modern.SoftCapFor(pc.Innate.Normalized().Intellect)+5.0,
		)
		ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+eduGain, 0, 100)
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.2*modern.StressGainMult(pc.Innate, pc.CongenitalTraits), 0, 100)
		pc.ExamRetakeMonthsLeft--
		if pc.ExamRetakeMonthsLeft <= 0 {
			pc.ExamRetakeCount++
			exam := modern.NationalExamForISO(cc.ISO3)
			pc.NationalExamID = exam.ID
			relAdv := modern.RelativeAgeAdvantage(cc.ISO3, pc.BirthMonth, pc.SchoolEntryChoice)
			noise := kernel.SplitRNG(ws.Seed, "nat_exam_retake", ent.ID, ws.Clock.Tick).Float64()*2.0 - 1.0
			newScore := modern.ComputeNationalExamScore(
				ent.BaseStats[statEducation],
				ent.BaseStats[statStress],
				pc.Innate,
				pc.CongenitalTraits,
				pc.MagnetSchool,
				pc.SecondaryTrackID,
				pc.ExamRetakeCount,
				relAdv,
				noise,
			)
			if newScore > pc.NationalExamScore {
				pc.NationalExamScore = newScore
			}
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.exam_retake_completed", map[string]kernel.ParamValue{
					"Exam":  kernel.RefParam(kernel.NewTextRef(exam.LocaleKey, nil)),
					"Score": kernel.StrParam(fmt.Sprintf("%.0f", pc.NationalExamScore)),
				}), nil)
			}
		}
	}

	// 5. G2: Semester Exchange (Erasmus / bilateral) monthly progression without resetting home degree.
	if pc.SemesterExchange != nil && pc.SemesterExchange.MonthsLeft > 0 {
		ex := pc.SemesterExchange
		if hasGeo && ex.MonthlyStipend > 0 {
			payerID := cc.TreasuryID
			if payerID == 0 {
				payerID = cc.HouseholdPoolID
			}
			payCcy := ex.Currency
			if payCcy == "" {
				payCcy = cc.Currency
			}
			if payerID != 0 && payCcy != "" {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, payerID, ent.ID, payCcy, ex.MonthlyStipend, "edu:exchange_stipend", true)
			}
		}
		// Host language & international networking lift.
		profLang := modern.CountryLanguageProfileForISO(ex.HostISO3)
		if len(profLang.PrimaryLangs) > 0 {
			hl := profLang.PrimaryLangs[0]
			if pc.LanguageFluencies == nil {
				pc.LanguageFluencies = make(map[string]float64)
			}
			nextF := kernel.Clamp(pc.LanguageFluencies[hl]+2.4, 0, 100)
			pc.LanguageFluencies[hl] = nextF
			modern.RecordB2Achieved(pc, hl, nextF)
		}
		ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+0.35, -100, 100)
		ex.MonthsLeft--
		if ex.MonthsLeft <= 0 {
			hostISO := ex.HostISO3
			if !slices.Contains(pc.VisitedISO3s, hostISO) && hostISO != "" {
				pc.VisitedISO3s = append(pc.VisitedISO3s, hostISO)
			}
			modern.RecordMemoryAnchor(pc, modern.MemoryAnchor{
				ID:       fmt.Sprintf("exchange_%s_%d", hostISO, ws.Clock.Tick),
				Kind:     modern.AnchorKindUniversity,
				Tick:     ws.Clock.Tick,
				AgeYears: pc.AgeYears,
				CityID:   pc.ResidenceCityID,
				Tag:      "semester_exchange:" + hostISO,
				Weight:   2,
			})
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.semester_exchange_completed", map[string]kernel.ParamValue{
					"Country": kernel.StrParam(hostISO),
				}), nil)
			}
			pc.SemesterExchange = nil
		}
	}

	// 6. G2: Annual research citation accrual & H-Index update.
	if len(pc.ResearchRecords) > 0 && ws.Clock.Tick > 0 && ws.Clock.Tick%12 == 0 {
		cRNG := kernel.SplitRNG(ws.Seed, "research_citations", ent.ID, ws.Clock.Tick)
		_, nextH := modern.TickResearchCitations(pc.ResearchRecords, ent.BaseStats[statReputation], cRNG)
		pc.HIndex = nextH
	}

	// 7. G3: Foreign medical/legal license supervised adaptation countdown.
	if len(pc.LicenseAdaptations) > 0 {
		kept := pc.LicenseAdaptations[:0]
		for _, ad := range pc.LicenseAdaptations {
			ad.MonthsLeft--
			if ad.MonthsLeft > 0 {
				kept = append(kept, ad)
				continue
			}
			// Complete supervised adaptation: update owned license item's JurisdictionISO3 to TargetISO3!
			for _, ow := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
				itEnt := ws.Entities.Get(ow.To)
				if itEnt == nil || !itEnt.Alive || itEnt.Kind != kernel.KindItem {
					continue
				}
				ic, okI, _ := kernel.GetComponent[modern.ItemComponent](itEnt, ctx.Components, modern.CompItem)
				if okI && ic.DefID == ad.ItemDefID {
					ic.JurisdictionISO3 = ad.TargetISO3
					_ = kernel.SetComponent(itEnt, ctx.Components, modern.CompItem, ic)
					break
				}
			}
			if ent.ID == ws.ActiveActorID {
				licKey := modern.LocalizedLicenseExamKey(ad.ItemDefID, ad.TargetISO3)
				ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.license_adaptation_completed", map[string]kernel.ParamValue{
					"License": kernel.RefParam(kernel.NewTextRef(licKey, nil)),
					"Country": kernel.StrParam(ad.TargetISO3),
				}), nil)
			}
		}
		if len(kept) == 0 {
			pc.LicenseAdaptations = nil
		} else {
			pc.LicenseAdaptations = kept
		}
	}

	// 8. G4: Military Academy cadet progression & graduation into commissioned officer / aviator.
	if pc.Military != nil && pc.Military.AcademyActive && pc.LegalStatus != modern.LegalStatusIncarcerated {
		ms := pc.Military
		if hasGeo && ms.AcademyStipendMonthly > 0 {
			payerID := cc.TreasuryID
			if payerID == 0 {
				payerID = cc.HouseholdPoolID
			}
			payCcy := ms.AcademyCurrency
			if payCcy == "" {
				payCcy = cc.Currency
			}
			if payerID != 0 && payCcy != "" {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, payerID, ent.ID, payCcy, ms.AcademyStipendMonthly, "military:cadet_stipend", true)
			}
		}
		ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+0.50, 0, 100)
		ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+0.15, 0, 100)
		pc.MilitaryServiceMonths++
		ms.AcademyMonthsLeft--
		if ms.AcademyMonthsLeft <= 0 {
			s.graduateMilitaryAcademy(ctx, ent, pc, city, cc, hasGeo)
		}
	}

	// 9. G4: GI-Bill / Veteran Education Housing Stipend while enrolled in a degree.
	if pc.Military != nil && pc.Military.GIBillEligible && pc.Military.GIBillMonthsRemaining > 0 &&
		pc.HasAnyEnrolledDegree() && hasGeo && cc.Currency != "" {
		scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		if housingGrant, err := kernel.MulDiv(scaledW, 35, 100); err == nil && housingGrant > 0 {
			payerID := cc.TreasuryID
			if payerID == 0 {
				payerID = cc.HouseholdPoolID
			}
			if payerID != 0 && ws.Ledger.Transfer(ws.Clock.Tick, payerID, ent.ID, cc.Currency, housingGrant, "military:gi_bill_stipend", true) == nil {
				pc.Military.GIBillMonthsRemaining--
			}
		}
	}

	// 10. G4: 20-Year Defined-Benefit Military Pension (payable immediately upon military separation regardless of civilian age).
	if pc.Military != nil && pc.Military.PensionVested {
		servingMilitary := false
		if car, okC, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); okC && car.EmployerID != 0 && car.TrackID == "military" {
			servingMilitary = true
		}
		if !servingMilitary && !pc.Military.AcademyActive {
			payCtyID := pc.Military.PensionCountryID
			if payCtyID == 0 {
				payCtyID = pc.ResidenceCountryID
			}
			var payCC modern.CountryComponent
			hasPayCC := false
			if payCtyID != 0 {
				if pEnt := ws.Entities.Get(payCtyID); pEnt != nil {
					payCC, hasPayCC, _ = kernel.GetComponent[modern.CountryComponent](pEnt, ctx.Components, modern.CompCountry)
				}
			}
			if !hasPayCC && hasGeo {
				payCC = cc
				hasPayCC = true
			}
			if hasPayCC && payCC.TreasuryID != 0 {
				payCcy := pc.Military.PensionCurrency
				if payCcy == "" {
					payCcy = payCC.Currency
				}
				amt := modern.MilitaryPensionMonthlyNominal(pc.Military, payCC.CPIIndex, ws.RedenomFactor[payCcy])
				if amt > 0 && ws.Ledger.Transfer(ws.Clock.Tick, payCC.TreasuryID, ent.ID, payCcy, amt, "pension:military_db", true) == nil {
					if !pc.Military.PensionStarted {
						pc.Military.PensionStarted = true
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.military_pension_started", map[string]kernel.ParamValue{
								"Monthly": kernel.MoneyValParam(amt, payCcy),
							}), nil)
						}
					}
				}
			}
		}
	}

	// 11. G4: Active Line-of-Duty Survivor Monthly Stipend for surviving family member.
	if pc.SurvivorStipend != nil && pc.SurvivorStipend.MonthsLeft > 0 {
		st := pc.SurvivorStipend
		var payCC modern.CountryComponent
		hasPayCC := false
		if st.CountryID != 0 {
			if cEnt := ws.Entities.Get(st.CountryID); cEnt != nil {
				payCC, hasPayCC, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
			}
		}
		if !hasPayCC && hasGeo {
			payCC = cc
			hasPayCC = true
		}
		if hasPayCC && payCC.TreasuryID != 0 {
			payCcy := st.Currency
			if payCcy == "" {
				payCcy = payCC.Currency
			}
			nom := modern.ScaledNominalAmount(st.MonthlyReal, payCC.CPIIndex, ws.RedenomFactor[payCcy])
			if nom > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, payCC.TreasuryID, ent.ID, payCcy, nom, "military:survivor_stipend", true)
			}
		}
		st.MonthsLeft--
		if st.MonthsLeft <= 0 {
			pc.SurvivorStipend = nil
		}
	}
}

func (s *System) graduateMilitaryAcademy(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	hasGeo bool,
) {
	ws := ctx.State
	ms := pc.Military
	if ms == nil {
		return
	}
	ms.AcademyActive = false
	acad, _ := modern.MilitaryAcademyForISO(ms.AcademyCountryISO3)
	if acad.ObligationMonths <= 0 {
		acad.ObligationMonths = 60
	}
	ms.ObligationMonthsLeft = acad.ObligationMonths
	ms.OfficerGrade = 1
	ms.BoardMonthsUntilReview = modern.OfficerBoardWindowMonths(1)
	ms.BoardNonSelections = 0

	majorID := "public_policy_diplomacy"
	roleID := "commissioned_officer"
	if ms.AcademyBranch == "aviator" {
		majorID = "aviation_maritime"
		roleID = "military_aviator"
	}
	if !modern.HasDegree(pc.Degrees, modern.DegreeBachelors) {
		pc.Degrees = append(pc.Degrees, modern.DegreeBachelors)
	}
	pc.EarnedDegrees = append(pc.EarnedDegrees, modern.EarnedDegree{
		Tier:               modern.DegreeBachelors,
		MajorID:            majorID,
		CountryISO3:        ms.AcademyCountryISO3,
		GradTick:           ws.Clock.Tick,
		InstitutionTier:    modern.UniTier2NationalFlagship,
		InstitutionQuality: 85,
		SeatTrack:          modern.SeatPublicFree,
	})
	if ent.Tags == nil {
		ent.Tags = make(map[string]bool)
	}
	ent.Tags[modern.TagVeteranService] = true
	ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+14.0, 0, 100)
	ent.BaseStats[statReputation] = kernel.Clamp(ent.BaseStats[statReputation]+8.0, -100, 100)

	// Commission directly into active military officer / aviator role at local defense employer.
	var firmID kernel.EntityID
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); okF {
			inCountry := fc.CityID == pc.ResidenceCityID
			if !inCountry && fc.CityID != 0 {
				if fcCityEnt := ws.Entities.Get(fc.CityID); fcCityEnt != nil {
					if fcCity, okC, _ := kernel.GetComponent[modern.CityComponent](fcCityEnt, ctx.Components, modern.CompCity); okC && fcCity.CountryID == pc.ResidenceCountryID {
						inCountry = true
					}
				}
			}
			if inCountry && (fc.SectorID == "defense" || firmID == 0) {
				firmID = fid
				if fc.SectorID == "defense" {
					break
				}
			}
		}
	}
	if firmID == 0 && cc.TreasuryID != 0 {
		firmID = cc.TreasuryID
	}
	if firmID != 0 && hasGeo {
		scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		wageMult := 1.68
		branch := modern.BranchManagement
		gradeKey := "manager"
		if roleID == "military_aviator" {
			wageMult = 1.84
			branch = modern.BranchIC
			gradeKey = "senior"
		}
		sal := kernel.Amount(math.Round(float64(scaledW) * wageMult))
		if sal < 10_000 {
			sal = 10_000
		}
		for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		ws.Graph.Add(kernel.Relation{
			Kind:     kernel.RelEmployedBy,
			From:     ent.ID,
			To:       firmID,
			Strength: 80,
		})
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID:        firmID,
			EmployerCityID:    pc.ResidenceCityID,
			EmployerCountryID: pc.ResidenceCountryID,
			CareerDefID:       roleID,
			SectorID:          "defense",
			TrackID:           "military",
			Branch:            branch,
			GradeKey:          gradeKey,
			Rung:              3,
			Currency:          cc.Currency,
			MonthlySalary:     sal,
			BaseMonthlySalary: sal,
			BandwidthCost:     52,
			RemoteTier:        modern.RemoteOnsite,
			Performance:       68,
			TenureMonths:      0,
			LastCOLACPIIndex:  cc.CPIIndex,
		})
	}
	if ent.ID == ws.ActiveActorID {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.academy_graduated", map[string]kernel.ParamValue{
			"Academy": kernel.RefParam(kernel.NewTextRef(acad.LocaleKey, nil)),
			"Role":    kernel.RefParam(kernel.NewTextRef("modern.career."+roleID, nil)),
		}), nil)
	}
}

// PayLineOfDutySurvivorGratuity disburses SFC line-of-duty death gratuity + monthly survivor stipend
// to the living spouse or minor child when an active-duty military member dies.
func PayLineOfDutySurvivorGratuity(
	ctx *kernel.TickContext,
	deceased *kernel.Entity,
	pc modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) {
	ws := ctx.State
	if ws == nil || deceased == nil || cc.TreasuryID == 0 || cc.Currency == "" {
		return
	}
	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](deceased, ctx.Components, modern.CompCareer)
	isActiveDuty := (hasCar && car.EmployerID != 0 && car.TrackID == "military") ||
		(pc.Military != nil && pc.Military.AcademyActive) ||
		modern.IsInFullTimeConscription(pc.Conscription)
	if !isActiveDuty {
		return
	}
	// Pick beneficiary deterministically: living spouse first, then youngest living minor child.
	var benID kernel.EntityID
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(deceased.ID, rk) {
			if other := ws.Entities.Get(edge.OtherEnd(deceased.ID)); other != nil && other.Alive {
				if benID == 0 || other.ID < benID {
					benID = other.ID
				}
			}
		}
		if benID != 0 {
			break
		}
	}
	if benID == 0 {
		for _, edge := range ws.Graph.Outgoing(deceased.ID, kernel.RelChild) {
			if child := ws.Entities.Get(edge.OtherEnd(deceased.ID)); child != nil && child.Alive {
				if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](child, ctx.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
					if benID == 0 || child.ID < benID {
						benID = child.ID
					}
				}
			}
		}
	}
	if benID == 0 {
		return
	}
	scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	lumpSum, monthlyStipend := modern.LineOfDutySurvivorGratuityLocal(car.MonthlySalary, scaledW)
	if lumpSum <= 0 {
		return
	}
	if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, benID, cc.Currency, lumpSum, "military:survivor_gratuity", true); err == nil {
		if benEnt := ws.Entities.Get(benID); benEnt != nil && benEnt.Alive {
			if bpc, okB, _ := kernel.GetComponent[modern.PersonComponent](benEnt, ctx.Components, modern.CompPerson); okB {
				scale := modern.NominalScale(cc.CPIIndex, ws.RedenomFactor[cc.Currency])
				if scale <= 0 {
					scale = 1.0
				}
				realStipend := kernel.Amount(math.Round(float64(monthlyStipend) / scale))
				if realStipend > 0 {
					bpc.SurvivorStipend = &modern.SurvivorStipendState{
						MonthlyReal: realStipend,
						Currency:    cc.Currency,
						CountryID:   pc.ResidenceCountryID,
						MonthsLeft:  120,
						DeceasedID:  deceased.ID,
					}
					_ = kernel.SetComponent(benEnt, ctx.Components, modern.CompPerson, bpc)
				}
			}
		}
		if deceased.ID == ws.ActiveActorID || benID == ws.ActiveActorID {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.survivor_gratuity_paid", map[string]kernel.ParamValue{
				"Amount": kernel.MoneyValParam(lumpSum, cc.Currency),
			}), nil)
		}
	}
}

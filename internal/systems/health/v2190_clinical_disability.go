package health

import (
	"strconv"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// tickCitySEIREpidemics advances active city SEIR epidemic waves via 4-weekly RK2 substeps
// and deterministically seeds occasional seasonal respiratory waves across living cities.
func tickCitySEIREpidemics(ctx *kernel.TickContext) {
	ws := ctx.State
	if ws == nil || ws.Entities == nil {
		return
	}
	monthOfYear := ws.Clock.Tick % 12
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cent := ws.Entities.Get(cid)
		if cent == nil || !cent.Alive {
			continue
		}
		city, ok, err := kernel.GetComponent[modern.CityComponent](cent, ctx.Components, modern.CompCity)
		if err != nil || !ok {
			continue
		}
		changed := false
		if city.EpidemicSEIR != nil && city.EpidemicSEIR.Active {
			next := modern.StepCitySEIRMonthlyRK2(*city.EpidemicSEIR)
			city.EpidemicSEIR = &next
			changed = true
		} else if monthOfYear == 10 || monthOfYear == 11 || monthOfYear == 0 {
			// Rare winter seasonal epidemic wave (~1.8%/yr per city, deterministic per city+tick).
			rng := kernel.SplitRNG(ws.Seed, "seir_wave_v2190", cid, ws.Clock.Tick)
			if rng.Float64() < 0.006 {
				r0 := 1.45 + 0.90*rng.Float64()
				st := modern.SeedCitySEIRWave("seasonal_respiratory", r0)
				city.EpidemicSEIR = &st
				changed = true
			}
		}
		if changed {
			_ = kernel.SetComponent(cent, ctx.Components, modern.CompCity, city)
		}
	}
}

// tickClinicalAndDisabilityV2190 advances v2.19.0 clinical medicine (I1), disability/neurodivergence/hikikomori (I2),
// and McEwen allostatic load (I5) for one living KindPerson entity.
func (s *System) tickClinicalAndDisabilityV2190(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	hc *modern.HealthComponent,
	city *modern.CityComponent,
	cc *modern.CountryComponent,
	agg modern.ItemAggregateEffects,
	oopFrac float64,
	hasGeo, isActive, employed bool,
) (pcChanged, hcChanged bool) {
	ws := ctx.State
	pid := ent.ID
	rng := kernel.SplitRNG(ws.Seed, "clinical_v2190", pid, ws.Clock.Tick)

	// 1. McEwen (1998) Allostatic Load continuous physiological wear integrator.
	stress := ent.BaseStats[statStress]
	sleepQ := hc.RoutineHabits.EffectiveSleepQuality()
	nextLoad := modern.StepAllostaticLoad(hc.AllostaticLoad, stress, sleepQ, len(pc.ActiveTraumas), pc.ChronicBurnout)
	if nextLoad != hc.AllostaticLoad {
		hc.AllostaticLoad = nextLoad
		hcChanged = true
	}

	// 2. Routine Dental, Vision, Sleep & Diet Habits (active actor + adults).
	if isActive && pc.AgeYears >= 12 {
		if hc.RoutineHabits == nil {
			hc.RoutineHabits = &modern.RoutineHealthHabits{
				SleepQuality: 72,
				DietQuality:  68,
			}
		}
		rh := hc.RoutineHabits
		rh.DentalNeglectMonths++
		hcChanged = true
		// Natural myopia (youth/young adult) & presbyopia (age 45+) onset.
		if rh.VisionKind == "" || rh.VisionKind == modern.VisionRefractionNone {
			if pc.AgeYears >= 12 && pc.AgeYears <= 28 && rng.Float64() < 0.0025 {
				rh.VisionKind = modern.VisionRefractionMyopia
				rh.VisionCorrected = modern.VisionCorrectionNone
				if !hasActiveSymptom(hc, modern.SymptomVisualBlur) {
					hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
						Kind: modern.SymptomVisualBlur, OnsetTick: ws.Clock.Tick, Severity: 25, UnderlyingKind: modern.VisionRefractionMyopia,
					})
				}
			} else if pc.AgeYears >= 45 && rng.Float64() < 0.008 {
				rh.VisionKind = modern.VisionRefractionPresbyopia
				rh.VisionCorrected = modern.VisionCorrectionNone
			}
		}
		// Surprise dental emergency from prolonged neglect.
		if len(ws.PendingInterrupts) == 0 && rng.Float64() < modern.DentalEmergencyMonthlyProb(rh) {
			ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
				ID:         "v2190_dental_" + strconv.FormatUint(uint64(pid), 10) + "_" + strconv.FormatInt(int64(ws.Clock.Tick), 10),
				StoryletID: modern.StoryletClinicalDentalEmergency,
				Title:      kernel.NewTextRef("modern.storylet.v2190_clinical_dental_emergency.title", nil),
				Body:       kernel.NewTextRef("modern.storylet.v2190_clinical_dental_emergency.body", nil),
				Choices: []kernel.InterruptChoice{
					{ID: "emergency_dentist", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_dental_emergency.c_treat", nil)},
					{ID: "public_extraction", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_dental_emergency.c_extract", nil)},
					{ID: "painkillers_delay", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_dental_emergency.c_delay", nil)},
				},
			})
		}
	}

	// 3. Endometriosis & PCOS (BioSexFemale, ages 16-44) & Sickle Cell vaso-occlusive crises.
	if pc.BiologicalSex == modern.BioSexFemale && pc.AgeYears >= 16 && pc.AgeYears <= 44 {
		if _, hasEndo := modern.HasChronic(hc, modern.ChronicEndometriosis); !hasEndo && rng.Float64() < 0.00045 {
			hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
				Kind: modern.ChronicEndometriosis, Stage: "undiagnosed", Severity: 38, OnsetTick: ws.Clock.Tick,
			})
			if isActive && !hasActiveSymptom(hc, modern.SymptomPelvicPain) {
				hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
					Kind: modern.SymptomPelvicPain, OnsetTick: ws.Clock.Tick, Severity: 45, UnderlyingKind: modern.ChronicEndometriosis,
				})
			}
			hcChanged = true
		}
		if _, hasPCOS := modern.HasChronic(hc, modern.ChronicPCOS); !hasPCOS && rng.Float64() < 0.00040 {
			hc.Chronics = modern.UpsertChronic(hc.Chronics, modern.ChronicCondition{
				Kind: modern.ChronicPCOS, Stage: "undiagnosed", Severity: 32, OnsetTick: ws.Clock.Tick,
			})
			if isActive && !hasActiveSymptom(hc, modern.SymptomFatigue) {
				hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
					Kind: modern.SymptomFatigue, OnsetTick: ws.Clock.Tick, Severity: 35, UnderlyingKind: modern.ChronicPCOS,
				})
			}
			hcChanged = true
		}
	}
	if hasGeo && cc != nil {
		if pCrisis := modern.SickleCellCrisisMonthlyProb(hc, cc.HealthcareRegime); pCrisis > 0 && rng.Float64() < pCrisis {
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]-4.5, 5, 100)
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+6.0, 0, 100)
			hcChanged = true
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_sickle_cell_crisis", nil), nil)
			}
		}
	}

	// 4. Cardiac Rehab countdown & Acute MI hazard for cardiovascular NCD actors.
	if hc.CardiacRehab != nil {
		if hc.CardiacRehab.Active && hc.CardiacRehab.MonthsLeft > 0 {
			hc.CardiacRehab.MonthsLeft--
			if hasGeo && cc != nil && cc.Currency != "" && cc.HouseholdPoolID != 0 {
				cost := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, modern.CardiacRehabMonthlyUSD, oopFrac)
				settleClinicalBillOrAccrueDebt(ctx, ent, *cc, cost, "health:cardiac_rehab")
			}
			ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]+1.2, 0, 100)
			if hc.CardiacRehab.MonthsLeft <= 0 {
				hc.CardiacRehab.Active = false
				if isActive {
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_cardiac_rehab_done", nil), nil)
				}
			}
			hcChanged = true
		}
	}
	if isActive && pc.AgeYears >= 40 && len(ws.PendingInterrupts) == 0 && ws.StoryletCooldowns[modern.StoryletClinicalAcuteMI] <= ws.Clock.Tick {
		if cvd, okCVD := modern.HasChronic(hc, "cardiovascular"); okCVD {
			miAnn := 0.026
			if cvd.Stage != "managed" {
				miAnn = 0.075
			}
			miAnn = kernel.Clamp(miAnn*modern.CardiacRecurrenceMult(hc.CardiacRehab), 0.008, 0.22)
			if rng.Float64() < modern.AnnualToTickHazard(miAnn, 12) {
				ws.StoryletCooldowns[modern.StoryletClinicalAcuteMI] = ws.Clock.Tick + 12
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         "v2190_mi_" + strconv.FormatUint(uint64(pid), 10) + "_" + strconv.FormatInt(int64(ws.Clock.Tick), 10),
					StoryletID: modern.StoryletClinicalAcuteMI,
					Title:      kernel.NewTextRef("modern.storylet.v2190_clinical_acute_mi.title", nil),
					Body:       kernel.NewTextRef("modern.storylet.v2190_clinical_acute_mi.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "emergency_pci_rehab", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_acute_mi.c_pci", nil)},
						{ID: "public_thrombolysis", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_acute_mi.c_public", nil)},
						{ID: "delay_care", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_acute_mi.c_delay", nil)},
					},
				})
			}
		}
	}

	// 5. Organic oncology onset (Tier 1) + treatment, remission & 5-year surveillance relapse.
	ncdMult := 1.0
	if hasGeo && cc != nil {
		ncdMult = modern.HealthProfileFor(*cc).NCDHazardMult
	}
	if hc.Oncology == nil && pc.AgeYears >= 30 {
		heavySmoker := false
		if smk, okS := modern.GetHabit(hc, modern.HabitSmoking); okS && smk.Stage == modern.HabitStageDependent {
			heavySmoker = true
		}
		if pOnc := modern.OrganicOncologyMonthlyHazard(pc.AgeYears, heavySmoker, hc.AllostaticLoad, ncdMult); pOnc > 0 && rng.Float64() < pOnc {
			stage := modern.OncologyStage2
			site := modern.ScreenColonoscopy
			if heavySmoker {
				site = modern.ScreenLDCT
			} else if pc.BiologicalSex == modern.BioSexFemale && pc.AgeYears >= 40 {
				site = modern.ScreenMammography
			} else if pc.BiologicalSex == modern.BioSexMale && pc.AgeYears >= 50 {
				site = modern.ScreenPSA
			}
			if rng.Float64() < 0.30 {
				stage = modern.OncologyStage3
			}
			hc.Oncology = &modern.OncologyState{
				Active:        true,
				Site:          site,
				Stage:         stage,
				DiagnosedTick: ws.Clock.Tick,
				RelapseRisk:   0.006,
			}
			if isActive && !hasActiveSymptom(hc, modern.SymptomUnexplainedWeightLoss) {
				hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
					Kind: modern.SymptomUnexplainedWeightLoss, OnsetTick: ws.Clock.Tick, Severity: 50, UnderlyingKind: "oncology",
				})
			}
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v400_oncology_organic_onset", nil), nil)
			}
			hcChanged = true
		}
	}
	if hc.Oncology != nil {
		onc := hc.Oncology
		if onc.Active && !onc.InRemission {
			onc.MonthsInTreatment++
			if hasGeo && cc != nil && cc.Currency != "" && cc.HouseholdPoolID != 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
				dnrMult := modern.AdvanceDirectiveDNRICUCostMult(hc.Palliative)
				rawOncUSD := kernel.Amount(float64(modern.OncologyTxMonthlyUSD) * dnrMult)
				cost := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, rawOncUSD, oopFrac)
				if !employed && cost > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) < cost*3 {
					// Indigent / Medicaid hospital charity-care catastrophic OOP relief (75% reduction, preserves collections arrears).
					cost = max(cost/4, 1)
				}
				settleClinicalBillOrAccrueDebt(ctx, ent, *cc, cost, "health:oncology_tx")
			}
			regime := modern.HealthRegimeMEP
			if cc != nil {
				regime = cc.HealthcareRegime
			}
			if rng.Float64() < modern.OncologyMonthlyRemissionProb(onc, regime) {
				onc.InRemission = true
				onc.Active = false
				onc.RemissionMonths = 0
				if isActive {
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_oncology_remission", nil), nil)
				}
			}
			hcChanged = true
		} else if onc.InRemission {
			onc.RemissionMonths++
			if onc.RemissionMonths == 60 && isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_oncology_5yr_survivor", nil), nil)
			} else if rng.Float64() < modern.OncologyRelapseMonthlyProb(onc) {
				onc.InRemission = false
				onc.Active = true
				onc.MonthsInTreatment = 0
				if isActive {
					ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_oncology_relapse", nil), nil)
				}
			}
			hcChanged = true
		}
	}

	// 6. Organic organ failure onset (Tier 1) + dialysis, transplant waitlist & immunosuppression upkeep.
	if hc.OrganFailure == nil && pc.AgeYears >= 35 {
		if orgKind, pOrg := modern.OrganicOrganFailureMonthlyHazard(pc.AgeYears, hc, ncdMult); orgKind != "" && pOrg > 0 && rng.Float64() < pOrg {
			hc.OrganFailure = &modern.OrganFailureState{
				Organ:      orgKind,
				OnDialysis: orgKind == modern.OrganKindKidney,
				OnWaitlist: true,
			}
			if isActive {
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v400_organ_failure_onset", nil), nil)
			}
			hcChanged = true
		}
	}
	if hc.OrganFailure != nil {
		of := hc.OrganFailure
		if of.OnDialysis && !of.Transplanted && hasGeo && cc != nil && cc.Currency != "" && cc.HouseholdPoolID != 0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
			dnrMult := modern.AdvanceDirectiveDNRICUCostMult(hc.Palliative)
			rawDialUSD := kernel.Amount(float64(modern.DialysisMonthlyUSD) * dnrMult)
			cost := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, rawDialUSD, oopFrac)
			if !employed && cost > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) < cost*3 {
				cost = max(cost/4, 1)
			}
			settleClinicalBillOrAccrueDebt(ctx, ent, *cc, cost, "health:dialysis")
		}
		if of.OnWaitlist && !of.Transplanted {
			of.WaitlistMonths++
			optOut := cc != nil && modern.CountryOrganOptOut(cc.ISO3)
			hasKin := hasLivingKinDonor(ws, pid)
			if isActive && len(ws.PendingInterrupts) == 0 && rng.Float64() < modern.TransplantMatchMonthlyProb(of, optOut, hasKin) {
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         "v2190_transplant_" + strconv.FormatUint(uint64(pid), 10) + "_" + strconv.FormatInt(int64(ws.Clock.Tick), 10),
					StoryletID: modern.StoryletClinicalTransplantOffer,
					Title:      kernel.NewTextRef("modern.storylet.v2190_clinical_transplant_offer.title", nil),
					Body:       kernel.NewTextRef("modern.storylet.v2190_clinical_transplant_offer.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "accept_transplant", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_transplant_offer.c_accept", nil)},
						{ID: "living_kin_donor", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_transplant_offer.c_kin", nil)},
						{ID: "decline_wait", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_transplant_offer.c_wait", nil)},
					},
				})
			}
			hcChanged = true
		}
		if of.Transplanted && of.ImmunosuppressActive && hasGeo && cc != nil && cc.Currency != "" && cc.HouseholdPoolID != 0 {
			cost := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, modern.ImmunosuppressMonthUSD, oopFrac)
			if _, unpaid := settleClinicalBillOrAccrueDebt(ctx, ent, *cc, cost, "health:immunosuppression"); unpaid > 0 {
				ent.BaseStats[statHealth] = kernel.Clamp(ent.BaseStats[statHealth]-1.5, 5, 100)
			}
		}
	}

	// 7. Terminal prognosis & Hospice / Palliative comfort relief.
	if modern.IsTerminalPrognosis(hc, ent.BaseStats[statHealth], pc.AgeYears) {
		if hc.Palliative == nil {
			hc.Palliative = &modern.PalliativeCareState{TerminalPrognosis: true}
			hcChanged = true
		} else if !hc.Palliative.TerminalPrognosis {
			hc.Palliative.TerminalPrognosis = true
			hcChanged = true
		}
	}
	if hc.Palliative != nil {
		if dnrRelief := modern.AdvanceDirectiveDNRStressRelief(hc.Palliative); dnrRelief < 0 {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+dnrRelief, 0, 100)
		}
		if hc.Palliative.ElectedHospice {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-4.0, 0, 100)
			if hasGeo && cc != nil && cc.Currency != "" && cc.HouseholdPoolID != 0 {
				cost := modern.ComputeHealthServiceCostLocal(ws, ctx.Components, city, cc, modern.HospiceMonthlyUSD, oopFrac)
				if cost > 0 && ws.Ledger.Balance(pid, cc.Currency) >= cost {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, pid, cc.HouseholdPoolID, cc.Currency, cost, "health:hospice", false)
				}
			}
		}
	}

	// 8. Symptom-first diagnostic triage cue for undiagnosed chronic conditions (AnnualToTickHazard + 6m refractory).
	if isActive && len(ws.PendingInterrupts) == 0 && pc.AgeYears >= 20 && ws.StoryletCooldowns[modern.StoryletClinicalSymptomTriage] <= ws.Clock.Tick {
		for _, c := range hc.Chronics {
			if c.Stage == "undiagnosed" && !modern.IsMentalHealthKind(c.Kind) && rng.Float64() < modern.AnnualToTickHazard(0.55, 12) {
				ws.StoryletCooldowns[modern.StoryletClinicalSymptomTriage] = ws.Clock.Tick + 6
				symKind := symptomKindForChronic(c.Kind)
				if !hasActiveSymptom(hc, symKind) {
					hc.ActiveSymptoms = append(hc.ActiveSymptoms, modern.SymptomCue{
						Kind: symKind, OnsetTick: ws.Clock.Tick, Severity: 40, UnderlyingKind: c.Kind,
					})
					hcChanged = true
				}
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         "v2190_sym_" + strconv.FormatUint(uint64(pid), 10) + "_" + strconv.FormatInt(int64(ws.Clock.Tick), 10),
					StoryletID: modern.StoryletClinicalSymptomTriage,
					Title:      kernel.NewTextRef("modern.storylet.v2190_clinical_symptom_triage.title", nil),
					Body: kernel.NewTextRef("modern.storylet.v2190_clinical_symptom_triage.body", map[string]kernel.ParamValue{
						"Symptom": kernel.RefParam(kernel.NewTextRef("modern.clinical.symptom."+symKind, nil)),
					}),
					Choices: []kernel.InterruptChoice{
						{ID: "visit_clinic_workup", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_symptom_triage.c_workup", nil)},
						{ID: "rest_monitor", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_symptom_triage.c_monitor", nil)},
						{ID: "ignore_symptoms", Label: kernel.NewTextRef("modern.storylet.v2190_clinical_symptom_triage.c_ignore", nil)},
					},
				})
				break
			}
		}
	}

	// 9. Neurodivergence masking burnout & Adult Hikikomori (KR/JP + global tail).
	if pc.Disability != nil {
		dp := pc.Disability
		if dp.HasAnyNeurodivergence() {
			if dp.AccommodationsGranted || dp.IEPActive {
				if dp.MaskingBurnout > 0 {
					dp.MaskingBurnout = kernel.Clamp(dp.MaskingBurnout-4.5, 0, 100)
					pcChanged = true
				}
			} else if stress >= 60 {
				dp.MaskingBurnout = kernel.Clamp(dp.MaskingBurnout+2.2, 0, 100)
				pcChanged = true
			}
		}
		if dp.HikikomoriActive {
			dp.HikikomoriMonths++
			pcChanged = true
			if isActive && dp.HikikomoriMonths%6 == 0 && len(ws.PendingInterrupts) == 0 {
				ws.PendingInterrupts = append(ws.PendingInterrupts, kernel.PendingInterrupt{
					ID:         "v2190_hiki_" + strconv.FormatUint(uint64(pid), 10) + "_" + strconv.FormatInt(int64(ws.Clock.Tick), 10),
					StoryletID: modern.StoryletHikikomoriOutreach,
					Title:      kernel.NewTextRef("modern.storylet.v2190_hikikomori_outreach.title", nil),
					Body:       kernel.NewTextRef("modern.storylet.v2190_hikikomori_outreach.body", nil),
					Choices: []kernel.InterruptChoice{
						{ID: "community_outreach", Label: kernel.NewTextRef("modern.storylet.v2190_hikikomori_outreach.c_outreach", nil)},
						{ID: "remote_step", Label: kernel.NewTextRef("modern.storylet.v2190_hikikomori_outreach.c_remote", nil)},
						{ID: "remain_home", Label: kernel.NewTextRef("modern.storylet.v2190_hikikomori_outreach.c_remain", nil)},
					},
				})
			}
		}
	}
	// Tier 1: FutokoActive -> adult HikikomoriActive bridge (unrecovered adolescent school refusal transitioning at age 18+).
	if isActive && !employed && pc.AgeYears >= 18 && pc.AgeYears <= 55 && (hc.SocialIsolationMonths >= 6 || pc.FutokoActive) {
		if pc.Disability == nil || !pc.Disability.HikikomoriActive {
			iso := ""
			if cc != nil {
				iso = cc.ISO3
			}
			haz := modern.HikikomoriOnsetHazard(iso, pc.AgeYears, max(hc.SocialIsolationMonths, 6), stress, true, modern.HasAnyMentalHealthCondition(hc))
			if pc.FutokoActive {
				// Unresolved futoko at adulthood carries sharp empirical risk of transitioning to adult hikikomori (~35%/yr).
				haz = max(haz, modern.AnnualToTickHazard(0.35, 12))
			}
			if rng.Float64() < haz {
				if pc.Disability == nil {
					pc.Disability = &modern.DisabilityProfile{}
				}
				pc.Disability.HikikomoriActive = true
				pc.Disability.HikikomoriMonths = 1
				pc.FutokoActive = false
				pcChanged = true
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.v2190_hikikomori_onset", nil), nil)
			}
		}
	}

	// Offset disability friction via assistive gear when computing subtle stress relief.
	if pc.Disability != nil && pc.Disability.HasAnyCondition() {
		friction := modern.DisabilityEffectiveBandwidthFriction(pc.Disability, agg)
		if friction == 0 && (agg.HasAssistiveMobility || agg.HasAssistiveHearing || agg.HasAssistiveVision || agg.HasAssistiveAAC) {
			ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-0.35, 0, 100)
		}
	}

	return pcChanged, hcChanged
}

func hasActiveSymptom(hc *modern.HealthComponent, kind string) bool {
	if hc == nil {
		return false
	}
	for _, s := range hc.ActiveSymptoms {
		if s.Kind == kind && !s.WorkedUp {
			return true
		}
	}
	return false
}

func symptomKindForChronic(chronicKind string) string {
	switch chronicKind {
	case "cardiovascular", "hypertension":
		return modern.SymptomChestTightness
	case modern.ChronicEndometriosis:
		return modern.SymptomPelvicPain
	case "diabetes_t2":
		return modern.SymptomVisualBlur
	case "copd":
		return modern.SymptomUnexplainedWeightLoss
	default:
		return modern.SymptomFatigue
	}
}

func hasLivingKinDonor(ws *kernel.WorldState, pid kernel.EntityID) bool {
	if ws == nil || ws.Graph == nil {
		return false
	}
	for _, kind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelChild} {
		for _, e := range ws.Graph.Outgoing(pid, kind) {
			if other := ws.Entities.Get(e.To); other != nil && other.Alive {
				return true
			}
		}
	}
	return false
}

// MedicalCollectionsContractKind identifies unpaid clinical treatment debt accrued into collections (PT-55).
const MedicalCollectionsContractKind = "medical_collections"

// settleClinicalBillOrAccrueDebt pays up to available local cash toward a clinical bill and accrues
// any unpaid shortfall into an unsecured medical_collections contract (preserving SFC conservation).
func settleClinicalBillOrAccrueDebt(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	cc modern.CountryComponent,
	cost kernel.Amount,
	category string,
) (paid, unpaid kernel.Amount) {
	ws := ctx.State
	if ws == nil || ent == nil || cost <= 0 || cc.Currency == "" || cc.HouseholdPoolID == 0 {
		return 0, 0
	}
	if bal := ws.Ledger.Balance(ent.ID, cc.Currency); bal > 0 {
		pay := bal
		if cost < pay {
			pay = cost
		}
		if pay > 0 {
			if err := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, pay, category, false); err == nil {
				paid = pay
			}
		}
	}
	unpaid = cost - paid
	if unpaid <= 0 {
		return paid, 0
	}
	var existing *kernel.Contract
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.OutflowsForPayer(ent.ID) {
			if c.Active && c.Kind == MedicalCollectionsContractKind && c.Resource == cc.Currency {
				existing = c
				break
			}
		}
	}
	if existing != nil {
		if next, err := kernel.SafeAdd(existing.ArrearsAmount, unpaid); err == nil {
			existing.ArrearsAmount = next
		}
		existing.MissedStreak++
	} else if ws.Contracts != nil {
		ws.Contracts.Add(kernel.Contract{
			Kind:          MedicalCollectionsContractKind,
			Direction:     kernel.DirectionOutflow,
			Priority:      kernel.PriorityUnsecuredDebt,
			Payer:         ent.ID,
			Payee:         cc.HouseholdPoolID,
			Resource:      cc.Currency,
			Amount:        0,
			ArrearsAmount: unpaid,
			MissedStreak:  1,
			OnDefault:     kernel.DefaultAccrueArrears,
			Source:        kernel.NewTextRef("modern.cause.insufficient_funds", nil),
			CreatedAt:     ws.Clock.Tick,
			Active:        true,
		})
	}
	if cs, ok := ent.BaseStats["core:stat:credit_score"]; ok && cs > 300 {
		ent.BaseStats["core:stat:credit_score"] = kernel.Clamp(cs-8.0, 300, 850)
	}
	return paid, unpaid
}

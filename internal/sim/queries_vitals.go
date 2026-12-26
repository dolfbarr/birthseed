package sim

import (
	"fmt"
	"math"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

// VitalDriverView represents one itemized causal contributor to Health, Stress, Bandwidth, or Efficiency.
type VitalDriverView struct {
	DriverKey string
	Label     string
	Delta     float64
	Category  string // "health" | "stress" | "bandwidth" | "efficiency" | "buffer"
	Unit      string // "hp/mo" | "stress_eq" | "stress/mo" | "bw" | "mult" | "pct"
	GroupKey  string // "monthly_hp" | "equilibrium" | "floor" | "monthly_drift" | "buffer" | "bandwidth" | "efficiency"
	Severity  string // "positive" | "warning" | "negative" | "neutral"
}

// VitalTraumaRow projects one active decaying psychological trauma into Pillar 2.
type VitalTraumaRow struct {
	Label           string
	RemainingLoad   float64
	RemainingMonths int
	BWPenalty       int
}

// VitalAfterglowRow projects one active positive hedonic afterglow into Pillar 2.
type VitalAfterglowRow struct {
	Label           string
	Delta           float64
	RemainingMonths int
}

// VitalConditionRow projects one active somatic or mental health condition into Pillar 4.
type VitalConditionRow struct {
	ConditionKind string
	Label         string
	Detail        string
	Managed       bool
}

// VitalModRow projects one live ModifierStack entry affecting a vital or efficiency stat.
type VitalModRow struct {
	SourceText  string
	Op          kernel.ModOp
	Value       float64
	ExpiresText string
}

// VitalShockRow projects one recent personal Health/Stress Chronicle shock into Pillar 4.
type VitalShockRow struct {
	Tick     kernel.Tick
	Date     string
	Category string
	Tone     string
	Text     string
	Cause    string
}

// VitalRemediationAction describes an interactive 1-click corrective command offered in [W] Vital Inspector.
type VitalRemediationAction struct {
	ActionID    string
	Label       string
	Subtitle    string
	CommandType string
	PayloadJSON string
	Available   bool
	Urgent      bool
	Reason      string
}

// VitalStressBreakTier describes one canonical stress-break threshold (55 / 78 / 95) and cooldown state.
type VitalStressBreakTier struct {
	Tier           int
	Threshold      float64
	Title          string
	ActiveOrNear   bool
	CooldownMonths int
}

// VitalHabituationRow summarizes diminishing-returns habituation for one active stress-relief channel (v2.3.0 S5).
type VitalHabituationRow struct {
	Channel   string
	Label     string
	Load      float64
	EffectPct float64
}

// VitalStatusBreakdownView is the zero-persistence, deterministic 5-pillar vital causality view for [W] & [i] Drawer.
type VitalStatusBreakdownView struct {
	FocusKey  string
	FocusText string

	// Pillar 1: Health & Effective Bio-Age
	HealthBase            float64
	HealthEffective       float64
	HealthNetMonthly      float64
	AgeYears              int
	EffectiveBioAge       float64
	BioAgeOffsetYears     float64
	BioAgeDelta           float64
	HabitBioAgeYears      float64
	ChronicBioAgeYears    float64
	PhysiqueWearMult      float64
	HasHomeMedicalMonitor bool
	HealthRegimeText      string
	HealthDrivers         []VitalDriverView
	HealthModifiers       []VitalModRow

	// Pillar 2: Stress, Equilibrium & Resilience
	StressBase           float64
	StressEffective      float64
	StressNetMonthly     float64
	StressEquilibrium    float64
	WorkLifeAmbient      float64
	NonSuppressibleFloor float64
	RecoveryFloor        float64
	IsRecoveryMode       bool
	SocialBuffer         float64
	ItemStressOffset     float64
	PassiveAttenPct      float64
	MainReliefPerMonth   float64
	StressGainMult       float64
	StressRecoverMult    float64
	CrisisAdaptation     float64
	CopingTraitsText     []string
	ActiveTraumas        []VitalTraumaRow
	ActiveAfterglows     []VitalAfterglowRow
	StressDrivers        []VitalDriverView
	FloorDrivers         []VitalDriverView
	StressMonthlyDrivers []VitalDriverView
	BufferSources        []VitalDriverView
	StressModifiers      []VitalModRow
	StressBreakTiers     []VitalStressBreakTier
	NextStressThreshold  float64

	// Pillar 3: Bandwidth & Burnout Strain
	BandwidthUsed          int
	BandwidthCap           int
	BandwidthHeadroom      int
	StrainLevel            int
	ChronicBurnout         bool
	ErgonomicReliefApplied bool
	OverloadStressMonthly  float64
	BWDrivers              []VitalDriverView

	// Pillar 4: Cognitive Efficiency, Conditions, Work/Promotion & Shocks
	EfficiencyMult        float64
	EfficiencyDrivers     []VitalDriverView
	BandwidthCapDrivers   []VitalDriverView
	EfficiencyModifiers   []VitalModRow
	Conditions            []VitalConditionRow
	SocialIsolationMonths int
	IsolationWarningText  string
	MentalHealthHints     []string
	Employed              bool
	CareerRoleText        string
	NextCareerText        string
	CareerPerformance     float64
	CareerTenureMonths    int
	PromotionOdds         float64
	PromotionEligible     bool
	PromotionStatusText   string
	RecentShocks          []VitalShockRow
	Remediations          []VitalRemediationAction

	// Pillar 5: Resilience, Relief Habituation & Recovery Outlook (v2.3.0 S5)
	ResilienceScore   float64
	CopingSummaryText string
	ReliefHabituation []VitalHabituationRow
}

// QueryVitalStatus deterministically reconstructs all 4 causality pillars from live WorldState
// with zero new serialized state and exact mathematical parity with ApplyV0102StressTick & HealthSystem.
func (e *Engine) QueryVitalStatus(lang string) VitalStatusBreakdownView {
	pick := func(en, ru string) string {
		if lang == "ru" {
			return ru
		}
		return en
	}
	v := VitalStatusBreakdownView{
		BandwidthCap:        100,
		PhysiqueWearMult:    1.0,
		StressGainMult:      1.0,
		StressRecoverMult:   1.0,
		EfficiencyMult:      1.0,
		NextStressThreshold: 55.0,
	}
	if e == nil || e.State == nil || e.State.Entities == nil {
		return v
	}
	ws := e.State
	v.FocusKey = string(ws.Focus)
	v.FocusText = e.RenderTextRef(lang, kernel.NewTextRef("core.focus."+string(ws.Focus), nil))

	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return v
	}
	hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth)
	var hcPtr *modern.HealthComponent
	if hasHC {
		hcPtr = &hc
	}

	var city modern.CityComponent
	var cc modern.CountryComponent
	hasGeo := false
	if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity)
	}
	if coEnt := ws.Entities.Get(pc.ResidenceCountryID); coEnt != nil {
		var okC bool
		cc, okC, _ = kernel.GetComponent[modern.CountryComponent](coEnt, e.Components, modern.CompCountry)
		hasGeo = okC
	}
	if !hasGeo {
		cc = modern.CountryComponent{ISO3: modern.ActiveRuleset(e.Bundle).EffectiveFallbackISO3(), Currency: ws.ReserveCurrency(), LifeExpectancy: 78.0}
	}
	prof := modern.HealthProfileFor(cc)
	v.HealthRegimeText = e.RenderTextRef(lang, kernel.NewTextRef("modern.healthcare.regime."+prof.Regime, nil))

	scopes := []kernel.EntityID{0}
	if pc.ResidenceCountryID != 0 {
		scopes = append(scopes, pc.ResidenceCountryID)
	}
	if pc.ResidenceCityID != 0 {
		scopes = append(scopes, pc.ResidenceCityID)
	}
	scopes = append(scopes, actor.ID)

	v.HealthBase = actor.BaseStats["core:stat:health"]
	v.HealthEffective = ws.Modifiers.EvalValue(scopes, "core:stat:health", v.HealthBase, 0, 100, true)
	v.StressBase = actor.BaseStats["core:stat:stress"]
	v.StressEffective = ws.Modifiers.EvalValue(scopes, "core:stat:stress", v.StressBase, 0, 100, true)
	v.AgeYears = pc.AgeYears
	v.EffectiveBioAge = modern.EffectiveBioAge(pc.AgeYears, pc, hcPtr)
	v.BioAgeOffsetYears = pc.BioAgeOffsetYears
	v.BioAgeDelta = v.EffectiveBioAge - float64(pc.AgeYears)
	v.HabitBioAgeYears = hc.HabitBioAgeYears
	v.ChronicBioAgeYears = hc.ChronicBioAgeYears
	v.PhysiqueWearMult = modern.HealthWearMult(pc.Innate, pc.CongenitalTraits)
	v.CrisisAdaptation = pc.CrisisAdaptation
	v.StrainLevel = pc.StrainLevel
	v.ChronicBurnout = pc.ChronicBurnout
	v.SocialIsolationMonths = hc.SocialIsolationMonths

	var catalogRituals []modern.RitualDef
	if e.Bundle != nil {
		catalogRituals = e.Bundle.RitualList()
	}
	inspect := household.InspectStressContextWithRituals(ws, e.Components, e.Bundle, catalogRituals, actor, &pc, hcPtr, city, cc, hasGeo)
	v.HasHomeMedicalMonitor = inspect.ItemAgg.HasHomeMedical
	v.BandwidthUsed = inspect.BandwidthUsed
	bwCap := pc.BandwidthCap
	if bwCap <= 0 {
		copdPen := 0
		if copd, okCOPD := modern.HasChronic(hcPtr, "copd"); okCOPD {
			if copd.Stage == "managed" {
				copdPen = 3
			} else {
				copdPen = 8
			}
		}
		if pc.Innate.Willpower > 0 {
			bwCap = max(40, modern.PersonalBandwidthCap(pc.Innate, pc.CongenitalTraits)-copdPen)
		} else {
			bwCap = max(40, 100-copdPen)
		}
	}
	v.BandwidthCap = bwCap
	v.BandwidthHeadroom = bwCap - v.BandwidthUsed
	// SA-57: Expose transparent additive breakdown of maximum mental load capacity to the player.
	normInnate := pc.Innate.Normalized()
	willDelta := int(math.Round(float64(normInnate.Willpower-10) * 1.5))
	v.BandwidthCapDrivers = append(v.BandwidthCapDrivers, VitalDriverView{
		DriverKey: "bw_cap_base",
		Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.bw_cap.base", nil)),
		Delta:     100,
		Category:  "bandwidth_cap",
		Unit:      "bw",
		Severity:  "neutral",
	})
	if willDelta != 0 {
		wSev := "positive"
		if willDelta < 0 {
			wSev = "negative"
		}
		v.BandwidthCapDrivers = append(v.BandwidthCapDrivers, VitalDriverView{
			DriverKey: "bw_cap_willpower",
			Label: e.RenderTextRef(lang, kernel.NewTextRef("modern.bw_cap.willpower", map[string]kernel.ParamValue{
				"Val": kernel.IntParam(int64(normInnate.Willpower)),
			})),
			Delta:    float64(willDelta),
			Category: "bandwidth_cap",
			Unit:     "bw",
			Severity: wSev,
		})
	}
	if modern.HasTrait(pc.CongenitalTraits, modern.CongLame) {
		v.BandwidthCapDrivers = append(v.BandwidthCapDrivers, VitalDriverView{
			DriverKey: "bw_cap_mobility",
			Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.bw_cap.mobility", nil)),
			Delta:     -5,
			Category:  "bandwidth_cap",
			Unit:      "bw",
			Severity:  "negative",
		})
	}
	if copd, okCOPD := modern.HasChronic(hcPtr, "copd"); okCOPD {
		cPen := -8.0
		if copd.Stage == "managed" {
			cPen = -3.0
		}
		v.BandwidthCapDrivers = append(v.BandwidthCapDrivers, VitalDriverView{
			DriverKey: "bw_cap_copd",
			Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.bw_cap.copd", nil)),
			Delta:     cPen,
			Category:  "bandwidth_cap",
			Unit:      "bw",
			Severity:  "negative",
		})
	}

	bd := modern.OngoingStressLoadWithBreakdown(inspect.StressInput)
	v.WorkLifeAmbient = bd.Output.WorkLifeAmbient
	v.NonSuppressibleFloor = bd.Output.NonSuppressibleFloor
	v.StressEquilibrium = bd.Output.EffectiveTarget
	v.SocialBuffer = bd.SocialBuffer
	v.ItemStressOffset = bd.ItemOffset
	v.PassiveAttenPct = (1.0 - inspect.Buffer.BufferMult()) * 100.0
	v.MainReliefPerMonth = inspect.Buffer.CappedMainEffect()
	v.StressGainMult = modern.StressGainMultWithEarned(pc.Innate, pc.CongenitalTraits, pc.EarnedTraits) * inspect.Buffer.BufferMult()
	v.StressRecoverMult = modern.EffectiveStressRecoverMult(pc.Innate, pc.CongenitalTraits, pc.EarnedTraits, pc.CopingTraits)
	v.ErgonomicReliefApplied = inspect.StressInput.ErgonomicOverloadRelief
	isRecovery := ws.Focus == kernel.FocusRecover
	if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
		isRecovery = modern.RoutineAllocIsRecoveryMode(pc.RoutineAlloc)
	}
	v.IsRecoveryMode = isRecovery
	v.RecoveryFloor = math.Min(28.0, math.Max(v.WorkLifeAmbient*0.60, 4.0)) + v.NonSuppressibleFloor

	// Layer 2: Stress Equilibrium Target Drivers (strictly unit="stress_eq", group="equilibrium"; decompose opaque health_ambient).
	v.StressDrivers = make([]VitalDriverView, 0, len(bd.StressDrivers)+8)
	appendEqDriver := func(key, labelKey string, delta float64) {
		if math.Abs(delta) < 1e-6 {
			return
		}
		sev := "positive"
		if delta > 0 {
			sev = "warning"
			if delta >= 10 {
				sev = "negative"
			}
		}
		v.StressDrivers = append(v.StressDrivers, VitalDriverView{
			DriverKey: key,
			Label:     e.RenderTextRef(lang, kernel.NewTextRef(labelKey, nil)),
			Delta:     delta,
			Category:  "stress",
			Unit:      "stress_eq",
			GroupKey:  "equilibrium",
			Severity:  sev,
		})
	}
	for _, d := range bd.StressDrivers {
		if d.Key == "health_ambient" {
			ap := inspect.HealthAmbientParts
			appendEqDriver("mh_ambient", "modern.vital.driver.mh_ambient", ap.MentalHealth)
			appendEqDriver("medical_leave_relief", "modern.vital.driver.medical_leave_relief", ap.MedicalLeave)
			appendEqDriver("parental_leave_relief", "modern.vital.driver.parental_leave_relief", ap.ParentalLeave)
			appendEqDriver("property_stress", "modern.vital.driver.property_stress", ap.PropertyAndVacation)
			appendEqDriver("relationship_stress", "modern.vital.driver.relationship_stress", ap.Relationships)
			appendEqDriver("rival_stress", "modern.vital.driver.rival_stress", ap.Rivals)
			appendEqDriver("identity_stress", "modern.vital.driver.identity_stress", ap.IdentitySocial)
			appendEqDriver("hobby_competition", "modern.vital.driver.hobby_competition", ap.HobbyCompetition)
			appendEqDriver("elder_care_stress", "modern.vital.driver.elder_care_stress", ap.ElderCare)
			appendEqDriver("moodlet_stress", "modern.vital.driver.moodlet_stress", ap.NegativeMoodlets)
			continue
		}
		dv := e.vitalDriverView(lang, d)
		dv.Unit = "stress_eq"
		dv.GroupKey = "equilibrium"
		v.StressDrivers = append(v.StressDrivers, dv)
	}

	v.FloorDrivers = make([]VitalDriverView, 0, len(bd.FloorDrivers))
	for _, d := range bd.FloorDrivers {
		dv := e.vitalDriverView(lang, d)
		dv.Unit = "stress_eq"
		dv.GroupKey = "floor"
		v.FloorDrivers = append(v.FloorDrivers, dv)
	}

	// Passive Buffer Sources for TUI [W] & Desktop Vital Inspector parity.
	addBuf := func(key, labelKey string, atten float64) {
		if atten <= 1e-6 {
			return
		}
		v.BufferSources = append(v.BufferSources, VitalDriverView{
			DriverKey: key,
			Label:     e.RenderTextRef(lang, kernel.NewTextRef(labelKey, nil)),
			Delta:     -atten * 100.0,
			Category:  "buffer",
			Unit:      "pct",
			GroupKey:  "buffer",
			Severity:  "positive",
		})
	}
	addBuf("buf_partner", "modern.vital.driver.buf_partner", inspect.Buffer.PartnerAtten)
	addBuf("buf_social", "modern.vital.driver.buf_social", inspect.Buffer.SocialAtten)
	addBuf("buf_hobby", "modern.vital.driver.buf_hobby", inspect.Buffer.HobbyAtten)
	addBuf("buf_pet", "modern.vital.driver.buf_pet", inspect.Buffer.PetAtten)
	addBuf("buf_housing", "modern.vital.driver.buf_housing", inspect.Buffer.HousingAtten)
	addBuf("buf_therapy", "modern.vital.driver.buf_therapy", inspect.Buffer.TherapyAtten)
	addBuf("buf_trait", "modern.vital.driver.buf_trait", inspect.Buffer.TraitAtten)
	addBuf("buf_congregation", "modern.vital.driver.buf_congregation", inspect.Buffer.CongregationAtten)

	// Layer 3 (BW): Single-source BWDrivers directly from bd.BWDrivers + inspect.BWBreakdown (remBW == 0 always!).
	v.BWDrivers = make([]VitalDriverView, 0, len(bd.BWDrivers)+12)
	for _, d := range bd.BWDrivers {
		dv := e.vitalDriverView(lang, d)
		dv.Unit = "bw"
		dv.GroupKey = "bandwidth"
		v.BWDrivers = append(v.BWDrivers, dv)
	}
	e.appendRemainingBWDrivers(lang, ws, actor, &pc, hcPtr, inspect, &v)

	// Layer 3 (Stress Monthly Drift): Exact 1-tick monthly stress projection (unit="stress/mo", sum == StressNetMonthly).
	postOUStress := v.computeStressMonthlyDrivers(e, lang, ws, actor, &pc, hcPtr, inspect)

	// Active traumas, decaying afterglows, coping traits, and 55/78/95 thresholds.
	for _, tr := range pc.ActiveTraumas {
		if tr.ExpiresTick > 0 && ws.Clock.Tick >= tr.ExpiresTick {
			continue
		}
		load, bwPen := modern.EffectiveTraumaLoad([]modern.StressTrauma{tr}, ws.Clock.Tick)
		if load <= 0.05 && bwPen == 0 {
			continue
		}
		remMo := 0
		if tr.ExpiresTick > ws.Clock.Tick {
			remMo = int(tr.ExpiresTick - ws.Clock.Tick)
		}
		v.ActiveTraumas = append(v.ActiveTraumas, VitalTraumaRow{
			Label:           e.localizeTraumaSource(lang, ws, tr),
			RemainingLoad:   load,
			RemainingMonths: remMo,
			BWPenalty:       bwPen,
		})
	}
	for _, g := range pc.ActiveAfterglows {
		if g.ExpiresAt > 0 && ws.Clock.Tick >= g.ExpiresAt {
			continue
		}
		if g.CurrentOffset >= -0.05 {
			continue
		}
		remMo := 0
		if g.ExpiresAt > ws.Clock.Tick {
			remMo = int(g.ExpiresAt - ws.Clock.Tick)
		}
		v.ActiveAfterglows = append(v.ActiveAfterglows, VitalAfterglowRow{
			Label:           e.RenderTextRef(lang, kernel.NewTextRef("modern.mod.afterglow", nil)),
			Delta:           g.CurrentOffset,
			RemainingMonths: remMo,
		})
	}
	for _, ct := range pc.CopingTraits {
		v.CopingTraitsText = append(v.CopingTraitsText, localizeCopingTrait(lang, ct))
	}
	v.computeStressBreakState(e, lang, ws.Clock.Tick, &pc)

	// Health & Stress ModifierStack provenance
	_, hpMods := ws.Modifiers.InspectStat(scopes, "core:stat:health", v.HealthBase, 0, 100, true)
	for _, it := range hpMods {
		v.HealthModifiers = append(v.HealthModifiers, VitalModRow{
			SourceText:  e.RenderTextRef(lang, it.Source),
			Op:          it.Op,
			Value:       it.Value,
			ExpiresText: formatModExpiry(lang, it.ExpiresAt, ws.Clock.Tick),
		})
	}
	_, stMods := ws.Modifiers.InspectStat(scopes, "core:stat:stress", v.StressBase, 0, 100, true)
	for _, it := range stMods {
		v.StressModifiers = append(v.StressModifiers, VitalModRow{
			SourceText:  e.RenderTextRef(lang, it.Source),
			Op:          it.Op,
			Value:       it.Value,
			ExpiresText: formatModExpiry(lang, it.ExpiresAt, ws.Clock.Tick),
		})
	}

	// Pillar 1: Itemized Monthly Net HP Drivers (matching HealthSystem & StressTick verbatim, sum == HealthNetMonthly)
	v.computeHealthDrivers(e, lang, ws, actor, &pc, hcPtr, cc, inspect, postOUStress)

	// Pillar 4: Cognitive Efficiency, Somatic & Mental Conditions, Work/Promotion Odds & Shocks
	v.computeEfficiencyAndConditions(e, lang, ws, scopes, actor, &pc, hcPtr, pick)
	v.computeCareerPromotionSummary(e, lang, ws, actor, &pc, pick)
	v.collectRecentVitalShocks(e, lang, ws)
	v.buildVitalRemediations(e, lang, ws, actor, &pc, hcPtr, pick)

	return v
}

func (e *Engine) vitalDriverView(lang string, d modern.VitalDriver) VitalDriverView {
	return VitalDriverView{
		DriverKey: d.Key,
		Label:     e.RenderTextRef(lang, d.Label),
		Delta:     d.Delta,
		Category:  d.Category,
		Unit:      d.Unit,
		Severity:  d.Severity,
	}
}

func (e *Engine) appendRemainingBWDrivers(
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	inspect household.StressInspectionContext,
	v *VitalStatusBreakdownView,
) {
	_ = ws
	_ = actor
	_ = hcPtr
	appendBW := func(key, labelKey string, delta int, sev string) {
		if delta == 0 {
			return
		}
		v.BWDrivers = append(v.BWDrivers, VitalDriverView{
			DriverKey: key,
			Label:     e.RenderTextRef(lang, kernel.NewTextRef(labelKey, nil)),
			Delta:     float64(delta),
			Category:  "bandwidth",
			Unit:      "bw",
			GroupKey:  "bandwidth",
			Severity:  sev,
		})
	}

	// Emit single-source BWBreakdown computed inside computeStressContext for BOTH <18 and >=18 (UP-31, remBW == 0 always).
	brk := inspect.BWBreakdown
	if brk.YouthBaseBW != 0 {
		appendBW("bw_youth_base", "modern.vital.driver.bw_youth_base", brk.YouthBaseBW, "neutral")
	}
	if brk.JobBW != 0 {
		appendBW("bw_job", "modern.vital.driver.bw_job", brk.JobBW, "warning")
	}
	if brk.DegreeBW != 0 {
		appendBW("bw_degree", "modern.vital.driver.bw_degree", brk.DegreeBW, "warning")
	}
	if brk.SideHustleBW != 0 {
		appendBW("bw_side_hustle", "modern.vital.driver.bw_side_hustle", brk.SideHustleBW, "warning")
	}
	if brk.HobbiesBW != 0 {
		appendBW("bw_hobbies", "modern.vital.driver.bw_hobbies", brk.HobbiesBW, "neutral")
	}
	if brk.CreativeBW != 0 {
		appendBW("bw_creative_studio", "modern.vital.driver.bw_creative_studio", brk.CreativeBW, "neutral")
	}
	if brk.InventorBW != 0 {
		appendBW("bw_inventor_lab", "modern.vital.driver.bw_inventor_lab", brk.InventorBW, "neutral")
	}
	if brk.SportsBW != 0 {
		appendBW("bw_sports_career", "modern.vital.driver.bw_sports_career", brk.SportsBW, "neutral")
	}
	if brk.IdolBW != 0 {
		appendBW("bw_idol_career", "modern.vital.driver.bw_idol_career", brk.IdolBW, "neutral")
	}
	if brk.SymphonyBW != 0 {
		appendBW("bw_symphony", "modern.vital.driver.bw_symphony", brk.SymphonyBW, "neutral")
	}
	if brk.InjuriesBW != 0 {
		appendBW("bw_injuries", "modern.vital.driver.bw_injuries", brk.InjuriesBW, "negative")
	}
	if brk.MentalHealthBW != 0 {
		appendBW("bw_mental_health", "modern.vital.driver.bw_mental_health", brk.MentalHealthBW, "negative")
	}
	if brk.LifestyleBW != 0 {
		appendBW("bw_lifestyle", "modern.vital.driver.bw_lifestyle", brk.LifestyleBW, "neutral")
	}
	if brk.CommuteSaveBW != 0 {
		appendBW("bw_commute_save", "modern.vital.driver.bw_commute_save", brk.CommuteSaveBW, "positive")
	}
	if brk.DomesticSaveBW != 0 {
		appendBW("bw_domestic_save", "modern.vital.driver.bw_domestic_save", brk.DomesticSaveBW, "positive")
	}
	if brk.FocusBW != 0 {
		sev := "neutral"
		if brk.FocusBW >= 20 {
			sev = "warning"
		}
		appendBW("bw_focus", "modern.vital.driver.bw_focus", brk.FocusBW, sev)
	}
	if brk.SocialCirclesBW != 0 {
		appendBW("bw_social_circles", "modern.vital.driver.bw_social_circles", brk.SocialCirclesBW, "neutral")
	}
	if brk.RelationshipsBW != 0 {
		appendBW("bw_relationships", "modern.vital.driver.bw_relationships", brk.RelationshipsBW, "neutral")
	}
	if brk.PetsBW != 0 {
		appendBW("bw_pets", "modern.vital.driver.bw_pets", brk.PetsBW, "neutral")
	}
	if brk.CaregivingBW != 0 {
		sev := "neutral"
		if brk.CaregivingBW >= 10 {
			sev = "warning"
		}
		appendBW("bw_caregiving", "modern.vital.driver.bw_caregiving", brk.CaregivingBW, sev)
	}
	if brk.CivicOpsBW != 0 {
		sev := "neutral"
		if brk.CivicOpsBW >= 12 {
			sev = "warning"
		}
		appendBW("bw_civic_ops", "modern.vital.driver.bw_civic_ops", brk.CivicOpsBW, sev)
	}
	if brk.BusinessPropertyBW != 0 {
		sev := "neutral"
		if brk.BusinessPropertyBW >= 12 {
			sev = "warning"
		}
		appendBW("bw_biz_property", "modern.vital.driver.bw_biz_property", brk.BusinessPropertyBW, sev)
	}
	if brk.RemoteItemSaveBW != 0 {
		appendBW("bw_remote_save", "modern.vital.driver.bw_remote_save", brk.RemoteItemSaveBW, "positive")
	}
	if brk.AdminBW != 0 {
		appendBW("bw_admin", "modern.vital.driver.bw_admin", brk.AdminBW, "neutral")
	}
	if brk.EmergencyHousingBW != 0 {
		appendBW("bw_emergency_housing", "modern.vital.driver.bw_emergency_housing", brk.EmergencyHousingBW, "negative")
	}
	if brk.CongregationBW != 0 {
		appendBW("bw_congregation", "modern.vital.driver.bw_congregation", brk.CongregationBW, "neutral")
	}
	if brk.FloorClampBW != 0 {
		appendBW("bw_floor_clamp", "modern.vital.driver.bw_floor_clamp", brk.FloorClampBW, "neutral")
	}

	// Populate Pillar 5: Relief habituation & resilience score (v2.3.0 S5).
	for _, ru := range pc.ReliefUsage {
		if ru.Load <= 0.01 {
			continue
		}
		eff := modern.DiminishingReturnsFactor(ru.Load, 0.45, 1.25, 0.15) * 100.0
		v.ReliefHabituation = append(v.ReliefHabituation, VitalHabituationRow{
			Channel:   ru.Channel,
			Label:     e.RenderCatalogKey(lang, "modern.vital.relief."+ru.Channel, nil),
			Load:      ru.Load,
			EffectPct: eff,
		})
	}
	v.ResilienceScore = kernel.Clamp(50.0+v.PassiveAttenPct*0.8+(v.StressRecoverMult-1.0)*40.0-(v.StressGainMult-1.0)*35.0-float64(v.StrainLevel)*10.0, 0, 100)
	v.CopingSummaryText = fmt.Sprintf("%.0f/100", v.ResilienceScore)
}

func (v *VitalStatusBreakdownView) computeStressMonthlyDrivers(
	e *Engine,
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	inspect household.StressInspectionContext,
) float64 {
	simStress := v.StressBase
	addStressStep := func(key, labelKey string, nextStress float64) {
		delta := nextStress - simStress
		simStress = nextStress
		if math.Abs(delta) < 1e-6 {
			return
		}
		sev := "positive"
		if delta > 0 {
			sev = "warning"
			if delta >= 2.0 {
				sev = "negative"
			}
		}
		v.StressMonthlyDrivers = append(v.StressMonthlyDrivers, VitalDriverView{
			DriverKey: key,
			Label:     e.RenderTextRef(lang, kernel.NewTextRef(labelKey, nil)),
			Delta:     delta,
			Category:  "stress",
			Unit:      "stress/mo",
			GroupKey:  "monthly_drift",
			Severity:  sev,
		})
		v.StressNetMonthly += delta
	}

	// 1. ApplyV0102StressTick: Overload vs Recovery Mode vs OU Homeostasis + NonSuppressibleFloor clamp.
	if v.BandwidthUsed > v.BandwidthCap {
		ov := modern.BandwidthOverloadStress(v.BandwidthUsed, v.BandwidthCap, pc.Innate, pc.CongenitalTraits, pc.CrisisAdaptation) * inspect.Buffer.BufferMult()
		if v.ErgonomicReliefApplied {
			ov *= 0.90
		}
		v.OverloadStressMonthly = ov
		addStressStep("overload_stress", "modern.vital.driver.overload_stress", kernel.Clamp(simStress+ov, 0, 100))
	} else if v.IsRecoveryMode {
		if simStress > v.RecoveryFloor {
			dec := math.Min(4.5, (1.8+0.025*(simStress-v.RecoveryFloor))*v.StressRecoverMult)
			next := math.Max(v.RecoveryFloor, simStress-dec)
			addStressStep("stress_ou_recovery", "modern.vital.driver.stress_ou_recovery", next)
		}
	} else {
		if simStress > v.StressEquilibrium {
			dec := (0.55 + 0.025*(simStress-v.StressEquilibrium)) * v.StressRecoverMult
			if simStress > math.Max(0, v.WorkLifeAmbient-10.0) {
				dec += v.MainReliefPerMonth
			}
			next := math.Max(v.StressEquilibrium, simStress-dec)
			addStressStep("stress_ou_drift", "modern.vital.driver.stress_ou_drift", next)
		} else if simStress < v.StressEquilibrium {
			inc := (0.75 + 0.02*(v.StressEquilibrium-simStress)) * v.StressGainMult
			next := math.Min(v.StressEquilibrium, simStress+inc)
			addStressStep("stress_ou_drift", "modern.vital.driver.stress_ou_drift", next)
		}
	}
	if clamped := kernel.Clamp(simStress, v.NonSuppressibleFloor, 100); math.Abs(clamped-simStress) > 1e-6 {
		addStressStep("stress_floor_clamp", "modern.vital.driver.stress_floor_clamp", clamped)
	}
	postOUStress := simStress

	// 2. Post-OU household direct writers (separation, nomad burnout, night school, childhood/retirement pursuits, commute).
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		stopped := false
		ws.Graph.ForEachOutgoing(actor.ID, kind, func(edge *kernel.Relation) bool {
			if spEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); spEnt != nil && spEnt.Alive {
				if sep := modern.SeparationStressLoad(modern.RelationStage(edge)); sep > 0 {
					addStressStep("separation_stress", "modern.vital.driver.separation_stress", kernel.Clamp(simStress+sep, 0, 100))
					stopped = true
					return false
				}
			}
			return true
		})
		if stopped {
			break
		}
	}
	if pc.NomadBurnoutActive && !inspect.ItemAgg.TravelLDRStressExempt {
		addStressStep("nomad_burnout", "modern.vital.driver.nomad_burnout", kernel.Clamp(simStress+1.0, 0, 100))
	}
	if pc.AgeYears >= 6 && pc.SchoolStatus == modern.SchoolStatusNightSchool {
		addStressStep("night_school", "modern.vital.driver.night_school", kernel.Clamp(simStress+0.6, 0, 100))
	}
	if pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.ChildhoodActivity != "" {
		var actDelta float64
		switch pc.ChildhoodActivity {
		case modern.ChildActSports:
			actDelta = -0.35
		case modern.ChildActOlympiad, modern.ChildActCoding:
			actDelta = 0.20
		case modern.ChildActArts:
			actDelta = -0.40
		case modern.ChildActVolunteer:
			actDelta = -0.20
		}
		if actDelta != 0 {
			addStressStep("stress_child_pursuit", "modern.vital.driver.stress_child_pursuit", kernel.Clamp(simStress+actDelta, 0, 100))
		}
	}
	if (pc.Retired || pc.AgeYears >= 65) && pc.RetirementPursuit != "" {
		var retDelta float64
		switch pc.RetirementPursuit {
		case modern.RetPursuitMentoring:
			retDelta = -0.45
		case modern.RetPursuitVolunteer:
			retDelta = -0.35
		case modern.RetPursuitMemoir:
			retDelta = -0.50
		case modern.RetPursuitWellness:
			retDelta = -0.60
		}
		if retDelta != 0 {
			addStressStep("stress_retire_pursuit", "modern.vital.driver.stress_retire_pursuit", kernel.Clamp(simStress+retDelta, 0, 100))
		}
	}
	if pc.CommuteMode != "" && pc.AgeYears >= 18 && !pc.Retired {
		if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.MonthlySalary > 0 {
			cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, false)
			if cEff.StressDelta != 0 {
				addStressStep("stress_commute", "modern.vital.driver.stress_commute", kernel.Clamp(simStress+cEff.StressDelta*0.35, 0, 100))
			}
		}
	}

	// 3. SocialSystem passive support network relief (mirrors social/system.go:346-368: -0.15 * qualifying, capped at -0.60/mo).
	support := 0.0
	supportKinds := []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild,
		kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelInLaw,
		kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild, kernel.RelFriend, kernel.RelMentor,
		kernel.RelColleague, kernel.RelAcquaintance,
	}
	for _, kind := range supportKinds {
		ws.Graph.ForEachOutgoing(actor.ID, kind, func(edge *kernel.Relation) bool {
			other := ws.Entities.Get(edge.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				return true
			}
			if kind == kernel.RelChild {
				if cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](other, e.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
					return true
				}
			}
			if edge.Strength >= 60 {
				support += 0.15
			}
			return true
		})
	}
	if support > 0 {
		relief := math.Min(support, 0.60)
		addStressStep("stress_social_network", "modern.vital.driver.stress_social_network", kernel.Clamp(simStress-relief, 0, 100))
	}

	// 4. HealthSystem habits & untreated gambling compulsion.
	if hcPtr != nil {
		var habStress float64
		for _, h := range hcPtr.Habits {
			if h.Stage == modern.HabitStageCasual || h.Stage == modern.HabitStageDependent {
				sDelta, _, _, _ := modern.HabitToleranceStressAndWear(h)
				habStress += sDelta
			}
		}
		if hcPtr.Gambling != nil && hcPtr.Gambling.CompulsionActive && !hcPtr.Gambling.InTherapy && !hcPtr.TherapyActive && hcPtr.Gambling.SelfExcludedUntilTick <= ws.Clock.Tick {
			habStress += 2.0
		}
		if habStress != 0 {
			addStressStep("stress_habits", "modern.vital.driver.stress_habits", kernel.Clamp(simStress+habStress, 0, 100))
		}
	}

	// 5. LegalSystem pretrial detention.
	if pc.PendingCase != nil && pc.PendingCase.DetainedPretrial {
		addStressStep("stress_pretrial_detention", "modern.vital.driver.stress_pretrial_detention", kernel.Clamp(simStress+2.0, 0, 100))
	}

	return postOUStress
}

func (v *VitalStatusBreakdownView) computeStressBreakState(e *Engine, lang string, tick kernel.Tick, pc *modern.PersonComponent) {
	pick := func(en, ru string) string {
		if lang == "ru" {
			return ru
		}
		return en
	}
	sinceLast := int(tick - pc.LastStressBreakTick)
	hasFired := pc.LastStressBreakTick > 0
	cd1, cd2, cd3 := 0, 0, 0
	if hasFired && sinceLast < 12 {
		cd1 = 12 - sinceLast
	}
	if hasFired && pc.LastStressBreakTier >= 2 && sinceLast < 15 {
		cd2 = 15 - sinceLast
	}
	if hasFired && pc.LastStressBreakTier >= 3 && sinceLast < 18 {
		cd3 = 18 - sinceLast
	}
	v.StressBreakTiers = []VitalStressBreakTier{
		{Tier: 1, Threshold: 55, Title: pick("Tier 1: Acute Coping Strain", "Ур. 1: Острое напряжение"), ActiveOrNear: v.StressEffective >= 45, CooldownMonths: cd1},
		{Tier: 2, Threshold: 78, Title: pick("Tier 2: Severe Burnout Crossroads", "Ур. 2: Истощение и развилка"), ActiveOrNear: v.StressEffective >= 68, CooldownMonths: cd2},
		{Tier: 3, Threshold: 95, Title: pick("Tier 3: Forced Recovery Breakdown", "Ур. 3: Критический нервный срыв"), ActiveOrNear: v.StressEffective >= 85, CooldownMonths: cd3},
	}
	switch {
	case v.StressEffective >= 95.0:
		v.NextStressThreshold = 95.0
	case v.StressEffective >= 78.0:
		v.NextStressThreshold = 95.0
	case v.StressEffective >= 55.0:
		v.NextStressThreshold = 78.0
	default:
		v.NextStressThreshold = 55.0
	}
}

func (v *VitalStatusBreakdownView) computeHealthDrivers(
	e *Engine,
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	cc modern.CountryComponent,
	inspect household.StressInspectionContext,
	postOUStress float64,
) {
	simHP := v.HealthBase
	addHPStep := func(key, labelKey string, nextHP float64) {
		delta := nextHP - simHP
		simHP = nextHP
		if math.Abs(delta) < 1e-6 {
			return
		}
		sev := "positive"
		if delta < 0 {
			sev = "warning"
			if delta <= -1.0 {
				sev = "negative"
			}
		}
		v.HealthDrivers = append(v.HealthDrivers, VitalDriverView{
			DriverKey: key,
			Label:     e.RenderTextRef(lang, kernel.NewTextRef(labelKey, nil)),
			Delta:     delta,
			Category:  "health",
			Unit:      "hp/mo",
			GroupKey:  "monthly_hp",
			Severity:  sev,
		})
		v.HealthNetMonthly += delta
	}

	// 1. ApplyV0102StressTick health mutations (exact execution order).
	wearMult := modern.HealthWearMult(pc.Innate, pc.CongenitalTraits)
	if pc.HealthNeglectUntilTick > ws.Clock.Tick {
		wearMult *= 1.50
		addHPStep("hp_health_neglect", "modern.vital.driver.hp_health_neglect", kernel.Clamp(simHP-0.35*wearMult, 0, 100))
	}
	if v.BandwidthUsed > v.BandwidthCap && v.StrainLevel >= 2 {
		addHPStep("hp_overload_strain", "modern.vital.driver.hp_overload_strain", kernel.Clamp(simHP-0.35*wearMult, 0, 100))
	} else if v.BandwidthUsed <= v.BandwidthCap && v.IsRecoveryMode && postOUStress < 70.0 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		addHPStep("hp_focus_recover", "modern.vital.driver.hp_focus_recover", kernel.Clamp(simHP+0.5, 0, 100))
	}
	stressWear := 0.0
	switch {
	case postOUStress >= 95:
		w := 2.6
		if pc.ChronicBurnout {
			w += 1.0
		}
		stressWear = -w * wearMult
	case postOUStress >= 85:
		w := 1.8
		if pc.ChronicBurnout {
			w += 0.8
		}
		stressWear = -w * wearMult
	case pc.ChronicBurnout:
		stressWear = -1.2 * wearMult
	case postOUStress >= 70:
		stressWear = -0.6 * wearMult
	}
	if stressWear != 0 {
		addHPStep("hp_stress_burnout", "modern.vital.driver.hp_stress_burnout", kernel.Clamp(simHP+stressWear, 0, 100))
	}

	// 2. tickV2230AgencyRhythmSanctuary (moodlets, 40-block routine, personal rituals).
	if pc.LegalStatus != modern.LegalStatusIncarcerated {
		if _, _, moodHP := modern.PruneAndSumMoodlets(pc.Moodlets, ws.Clock.Tick); moodHP != 0 {
			addHPStep("hp_moodlets", "modern.vital.driver.hp_moodlets", kernel.Clamp(simHP+moodHP, 0, 100))
		}
		if pc.RoutineAlloc != nil && modern.ValidateRoutineAlloc(*pc.RoutineAlloc) {
			if rHP := modern.RoutineAllocHealthDelta(pc.RoutineAlloc); rHP != 0 {
				addHPStep("hp_routine", "modern.vital.driver.hp_routine", kernel.Clamp(simHP+rHP, 0, 100))
			}
		}
		if len(pc.Rituals) > 0 && e.Bundle != nil {
			ritHP := 0.0
			for _, rid := range pc.Rituals {
				if rdef, okR := e.Bundle.Rituals[rid]; okR && rdef.HealthDelta > 0 {
					ritHP += rdef.HealthDelta
				}
			}
			if ritHP > 0 {
				addHPStep("hp_rituals", "modern.vital.driver.hp_rituals", kernel.Clamp(simHP+ritHP, 0, 100))
			}
		}
	}

	// 3. Owned item HealthRegenMonthly (capped at 95).
	if inspect.ItemAgg.HealthRegenMonthly > 0 && pc.LegalStatus != modern.LegalStatusIncarcerated && simHP < 95.0 {
		addHPStep("hp_item_regen", "modern.vital.driver.hp_item_regen", kernel.Clamp(simHP+inspect.ItemAgg.HealthRegenMonthly, 0, 95.0))
	}

	// 4. Childhood & Retirement Pursuits (sports +0.45, active_wellness +0.50).
	if pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.ChildhoodActivity == modern.ChildActSports {
		addHPStep("hp_child_pursuit", "modern.vital.driver.hp_child_pursuit", kernel.Clamp(simHP+0.45, 0, 100))
	}
	if (pc.Retired || pc.AgeYears >= 65) && pc.RetirementPursuit == modern.RetPursuitWellness {
		addHPStep("hp_retire_pursuit", "modern.vital.driver.hp_retire_pursuit", kernel.Clamp(simHP+0.50, 0, 100))
	}

	// 5. Emergency housing wear (floor 12.0).
	if pc.HousingMode == modern.HousingEmergency && pc.AgeYears >= 18 {
		pol := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc))
		wear := 0.8 * (1.0 - pol.HealthDecayCushion)
		if simHP > 12.0 && wear > 0 {
			addHPStep("hp_emergency_housing", "modern.vital.driver.hp_emergency_housing", math.Max(12.0, simHP-wear))
		}
	}

	// 6. Military academy & Conscription conditioning.
	if pc.Military != nil && pc.Military.AcademyActive && pc.LegalStatus != modern.LegalStatusIncarcerated {
		addHPStep("hp_military_academy", "modern.vital.driver.hp_military_academy", kernel.Clamp(simHP+0.15, 0, 100))
	}
	if modern.IsInAnyActiveConscription(pc.Conscription) && pc.Conscription.Status == modern.ConscriptionStatusActive && !pc.Conscription.WeekendOnlyActive && simHP < 95.0 {
		addHPStep("hp_conscription", "modern.vital.driver.hp_conscription", math.Min(95.0, simHP+0.5))
	}

	// 7. Active hobbies regen (capped at 92.0).
	if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](actor, e.Components, modern.CompHobbies); okH && simHP < 92.0 {
		sportsOrOutdoor := 0.0
		garden := 0.0
		for _, hr := range hob.Hobbies {
			if !hr.Active || hr.InjuryPaused || pc.AgeYears < 6 {
				continue
			}
			if hr.Domain == modern.HobbyDomainSports {
				sportsOrOutdoor = 0.20
			} else if (hr.Discipline == modern.HobbyHikingOutdoors || hr.Discipline == modern.HobbySauna || hr.Discipline == modern.HobbyWalking) && sportsOrOutdoor < 0.15 {
				sportsOrOutdoor = 0.15
			} else if (hr.Discipline == modern.HobbyBirdwatching || hr.Discipline == modern.HobbyCamping) && sportsOrOutdoor < 0.12 {
				sportsOrOutdoor = 0.12
			} else if hr.Discipline == modern.HobbyGardening && garden < 0.10 {
				garden = 0.10
			}
		}
		if sportsOrOutdoor >= garden && sportsOrOutdoor > 0 {
			addHPStep("hp_hobbies", "modern.vital.driver.hp_hobbies", math.Min(92.0, simHP+sportsOrOutdoor))
		} else if garden > 0 {
			addHPStep("hp_gardening", "modern.vital.driver.hp_gardening", math.Min(92.0, simHP+garden))
		}
	}

	// 8. HealthSystem: Horse regen (<92), Acute episode, Uncontrolled chronics, Habits (with hpFloor), Cardiac Rehab, Post-45 Aging (with ElderCare wear mult).
	if hcPtr != nil {
		for _, pet := range hcPtr.Pets {
			if pet.Species == modern.PetSpeciesHorse && pet.ShortfallMonths == 0 && pet.Health >= 40 && simHP < 92.0 {
				addHPStep("hp_horse", "modern.vital.driver.hp_horse", math.Min(92.0, simHP+0.25))
				break
			}
		}
		if hcPtr.Acute != nil {
			hpDelta := -0.2
			switch hcPtr.Acute.Severity {
			case "moderate":
				hpDelta = -0.6
			case "severe":
				hpDelta = -2.2
			}
			switch hcPtr.Acute.TreatedTier {
			case "private":
				hpDelta += 2.4
			case "public":
				hpDelta += 1.2
			}
			addHPStep("hp_acute", "modern.vital.driver.hp_acute", kernel.Clamp(simHP+hpDelta, 0, 100))
		}
		uncDelta := 0.0
		for _, c := range hcPtr.Chronics {
			if c.Stage == "uncontrolled" && !modern.IsMentalHealthKind(c.Kind) {
				uncDelta -= 0.30
			}
		}
		if uncDelta != 0 {
			addHPStep("hp_chronic_uncontrolled", "modern.vital.driver.hp_chronic_uncontrolled", kernel.Clamp(simHP+uncDelta, 0, 100))
		}
		habNext := simHP
		for _, h := range hcPtr.Habits {
			if h.Stage == modern.HabitStageCasual || h.Stage == modern.HabitStageDependent {
				_, hDelta, hpFloor, _ := modern.HabitToleranceStressAndWear(h)
				if hDelta < 0 && habNext > hpFloor {
					cand := habNext + hDelta
					if cand < hpFloor {
						cand = hpFloor
					}
					habNext = kernel.Clamp(cand, 0, 100)
				}
			}
		}
		if math.Abs(habNext-simHP) > 1e-6 {
			addHPStep("hp_habits", "modern.vital.driver.hp_habits", habNext)
		}
		if hcPtr.CardiacRehab != nil && hcPtr.CardiacRehab.Active && hcPtr.CardiacRehab.MonthsLeft > 0 {
			addHPStep("hp_cardiac_rehab", "modern.vital.driver.hp_cardiac_rehab", kernel.Clamp(simHP+1.2, 0, 100))
		}
	}
	if ageWear := modern.MonthlyAgingHealthWear(v.EffectiveBioAge, pc.Innate, pc.CongenitalTraits); ageWear > 0 {
		if pc.AgeYears >= 65 && hcPtr != nil && hcPtr.ElderAutonomy != nil {
			ageWear *= modern.ElderCareHealthWearMult(hcPtr.ElderAutonomy.ActiveCareQuality, modern.CareNeedTier(hcPtr.ElderAutonomy))
		}
		if ageWear > 0 {
			addHPStep("hp_aging", "modern.vital.driver.hp_aging", kernel.Clamp(simHP-ageWear, 0, 100))
		}
	}

	// 9. LegalSystem: Pretrial detention (-0.35 floor 5) & Prison custody wear.
	if pc.PendingCase != nil && pc.PendingCase.DetainedPretrial && simHP > 5.0 {
		addHPStep("hp_pretrial_detention", "modern.vital.driver.hp_pretrial_detention", math.Max(5.0, simHP-0.35))
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated && pc.PrisonState != nil {
		gov := modern.EffectiveCountryGovernance(cc)
		wear := modern.PrisonDailyWear(gov.RuleOfLaw)
		if modern.NormalizePrisonRoutine(pc.PrisonState.Routine) == modern.PrisonRoutineYardPT {
			wear += 0.65
		}
		addHPStep("hp_prison", "modern.vital.driver.hp_prison", kernel.Clamp(simHP+wear, 0, 100))
	}
	// Note: BioAgeDelta / BioAgeOffsetYears and PhysiqueWearMult stay in VitalStatusBreakdownView metadata
	// (NOT in HealthDrivers) so every HealthDriver is strictly hp/mo and sum(HealthDrivers) == HealthNetMonthly.
}

func (v *VitalStatusBreakdownView) computeEfficiencyAndConditions(
	e *Engine,
	lang string,
	ws *kernel.WorldState,
	scopes []kernel.EntityID,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	pick func(en, ru string) string,
) {
	eff, effMods := ws.Modifiers.InspectStat(scopes, "modern:stat:efficiency", 1.0, 0.5, 1.5, true)
	v.EfficiencyMult = eff
	v.EfficiencyDrivers = append(v.EfficiencyDrivers, VitalDriverView{
		DriverKey: "eff_base",
		Label:     e.RenderTextRef(lang, kernel.NewTextRef("modern.vital.driver.eff_base", nil)),
		Delta:     1.0,
		Category:  "efficiency",
		Unit:      "mult",
		Severity:  "neutral",
	})
	for _, it := range effMods {
		srcTxt := e.RenderTextRef(lang, it.Source)
		v.EfficiencyModifiers = append(v.EfficiencyModifiers, VitalModRow{
			SourceText:  srcTxt,
			Op:          it.Op,
			Value:       it.Value,
			ExpiresText: formatModExpiry(lang, it.ExpiresAt, ws.Clock.Tick),
		})
		sev := "warning"
		if it.Value > 0 {
			sev = "positive"
		} else if it.Value <= -0.20 {
			sev = "negative"
		}
		v.EfficiencyDrivers = append(v.EfficiencyDrivers, VitalDriverView{
			DriverKey: "eff_mod",
			Label:     srcTxt,
			Delta:     it.Value,
			Category:  "efficiency",
			Unit:      "mult",
			Severity:  sev,
		})
	}

	if hcPtr != nil {
		if hcPtr.Acute != nil {
			v.Conditions = append(v.Conditions, VitalConditionRow{
				ConditionKind: hcPtr.Acute.Kind,
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.health.acute."+hcPtr.Acute.Kind, nil)),
				Detail: fmt.Sprintf("%s · %d %s",
					e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hcPtr.Acute.Severity, nil)),
					hcPtr.Acute.MonthsLeft, pick("mo", "мес.")),
				Managed: hcPtr.Acute.TreatedTier != "none",
			})
		}
		if hcPtr.Injury != nil {
			v.Conditions = append(v.Conditions, VitalConditionRow{
				ConditionKind: hcPtr.Injury.Kind,
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.health.injury."+hcPtr.Injury.Kind, nil)),
				Detail: fmt.Sprintf("%s · %d %s",
					e.RenderTextRef(lang, kernel.NewTextRef("modern.health.severity."+hcPtr.Injury.Severity, nil)),
					hcPtr.Injury.MonthsLeft, pick("mo", "мес.")),
				Managed: false,
			})
		}
		for _, c := range hcPtr.Chronics {
			v.Conditions = append(v.Conditions, VitalConditionRow{
				ConditionKind: c.Kind,
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.health.chronic."+c.Kind, nil)),
				Detail:        e.RenderTextRef(lang, kernel.NewTextRef("modern.health.stage."+c.Stage, nil)),
				Managed:       c.Stage == "managed" || c.Stage == "remission",
			})
		}
		for _, h := range hcPtr.Habits {
			if h.Stage == "" || h.Stage == modern.HabitStageNone {
				continue
			}
			v.Conditions = append(v.Conditions, VitalConditionRow{
				ConditionKind: h.Kind,
				Label:         e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.kind."+h.Kind, nil)),
				Detail:        e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.stage."+h.Stage, nil)),
				Managed:       h.Stage == modern.HabitStageRemission || hcPtr.RehabUntilTick > ws.Clock.Tick,
			})
		}
		for _, mh := range modern.ActiveMentalHealthConditions(hcPtr) {
			v.MentalHealthHints = append(v.MentalHealthHints, e.RenderTextRef(lang, kernel.NewTextRef(modern.MentalHealthTreatmentHintKey(mh.Kind), nil)))
		}
	}
	if v.SocialIsolationMonths >= 6 {
		v.IsolationWarningText = pick(
			fmt.Sprintf("Social isolation %dm >= 6m (elevated depression risk)", v.SocialIsolationMonths),
			fmt.Sprintf("Изоляция %d мес. >= 6 мес. (риск депрессии)", v.SocialIsolationMonths),
		)
	}
	_ = actor
	_ = pc
}

func (v *VitalStatusBreakdownView) computeCareerPromotionSummary(
	e *Engine,
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	pick func(en, ru string) string,
) {
	car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer)
	if !okCar || car.EmployerID == 0 {
		v.PromotionStatusText = pick("Not currently employed", "Нет активной занятости")
		return
	}
	v.Employed = true
	v.CareerPerformance = car.Performance
	v.CareerTenureMonths = car.TenureMonths
	v.CareerRoleText = e.ResolveCareerRoleLabelForEntity(lang, car.CareerDefID, "", actor.ID)

	curDef, hasCur := e.Bundle.Careers[car.CareerDefID]
	if !hasCur {
		return
	}
	nextID := curDef.NextCareerID
	if nextID == "" {
		nextID = curDef.NextICCareerID
	}
	if nextID == "" {
		nextID = curDef.NextMgmtCareerID
	}
	if nextID == "" {
		v.PromotionStatusText = pick("Top rung reached in track", "Достигнут потолок карьерной лестницы")
		return
	}
	nextDef, hasNext := e.Bundle.Careers[nextID]
	if !hasNext {
		return
	}
	v.NextCareerText = e.ResolveCareerRoleLabelForEntity(lang, nextDef.ID, "", actor.ID)

	effTenure := car.TenureMonths + car.CumulativeMNCMonths
	firmDistress := 0
	if fEnt := ws.Entities.Get(car.EmployerID); fEnt != nil {
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, e.Components, modern.CompFirm); hasF {
			firmDistress = fc.DistressStreak
		}
	}
	workISO3 := e.countryISO3For(ws, car.EmployerCountryID, pc.ResidenceCountryID)
	activeTags := e.actorActiveCredTags(ws, actor, workISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, workISO3)
	degMatch := nextDef.RequiredDegree != "" && modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, nextDef.RequiredDegree, "", workISO3, hasMeister)
	prob := modern.PromotionChanceForRung(car.Rung, car.Performance, effTenure, pc.Innate, pc.CongenitalTraits, firmDistress, degMatch)
	if uniDelta := modern.UniTierPromotionDelta(pc.EarnedDegrees); uniDelta > 0 {
		prob = math.Min(prob+uniDelta, 0.90)
	}
	if pc.PublicationsCount > 0 && (curDef.TrackID == "science" || curDef.TrackID == "education") {
		prob = math.Min(prob+0.05, 0.95)
	}
	v.PromotionOdds = prob
	v.PromotionEligible = prob > 0 && effTenure >= 24 && car.Performance >= 72
	switch {
	case effTenure < 24:
		v.PromotionStatusText = pick(fmt.Sprintf("Needs %dm more tenure (24m min)", 24-effTenure), fmt.Sprintf("Нужен стаж ещё %d мес. (мин. 24)", 24-effTenure))
	case car.Performance < 72:
		v.PromotionStatusText = pick(fmt.Sprintf("Needs Perf >= 72 (cur %.0f)", car.Performance), fmt.Sprintf("Нужна эфф-сть >= 72 (сейчас %.0f)", car.Performance))
	default:
		v.PromotionStatusText = pick(fmt.Sprintf("Eligible at annual review (%.0f%%)", prob*100), fmt.Sprintf("Готов к повышению (%.0f%%)", prob*100))
	}
}

func (v *VitalStatusBreakdownView) collectRecentVitalShocks(e *Engine, lang string, ws *kernel.WorldState) {
	for i := len(ws.Chronicle) - 1; i >= 0 && len(v.RecentShocks) < 8; i-- {
		entry := ws.Chronicle[i]
		if entry.Category != "health" && entry.Category != "life" {
			continue
		}
		tone := chronicleTone(entry.Text.Key)
		cause := ""
		if entry.Cause != nil {
			cause = e.RenderTextRefAtTick(lang, *entry.Cause, entry.Tick)
		}
		v.RecentShocks = append(v.RecentShocks, VitalShockRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Tone:     tone,
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
			Cause:    cause,
		})
	}
}

func (v *VitalStatusBreakdownView) buildVitalRemediations(
	e *Engine,
	lang string,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	hcPtr *modern.HealthComponent,
	pick func(en, ru string) string,
) {
	addRem := func(id, label, sub, cmdType string, payload any, urgent bool) {
		raw, err := MarshalPayload(payload)
		if err != nil {
			return
		}
		env := kernel.CommandEnvelope{Type: cmdType, Payload: raw}
		prev := e.Preview(lang, env)
		reason := prev.ErrorText
		if !prev.Valid && reason == "" {
			reason = prev.BadgeText
		}
		v.Remediations = append(v.Remediations, VitalRemediationAction{
			ActionID:    id,
			Label:       label,
			Subtitle:    sub,
			CommandType: cmdType,
			PayloadJSON: string(raw),
			Available:   prev.Valid,
			Urgent:      urgent,
			Reason:      reason,
		})
	}

	hasMH := len(modern.ActiveMentalHealthConditions(hcPtr)) > 0
	if ws.Focus != kernel.FocusRecover {
		// UP-45: Keep focus_recover in DTO for TUI StatusInspectorModal parity while marking Urgent strictly on distress.
		addRem(
			"focus_recover",
			pick("Switch Focus -> Recover & Rest", "Сменить фокус -> Отдых и восстановление"),
			pick("-7/mo stress target, +0.5/mo HP while stress < 70", "-7/мес. к цели стресса, +0.5/мес. HP при стрессе < 70"),
			CmdSetFocus,
			SetFocusPayload{Focus: kernel.FocusRecover},
			v.StressEffective >= 65.0 || v.HealthEffective <= 45.0,
		)
	}
	if hcPtr != nil && !hcPtr.TherapyActive && pc.AgeYears >= 16 && (v.StressEffective >= 50.0 || hasMH || pc.ChronicBurnout) {
		addRem(
			"start_therapy",
			pick("Start Regular Psychotherapy", "Начать курс психотерапии"),
			pick("-12% incoming stress & remits depression/anxiety", "-12% входящего стресса и лечение тревоги/депрессии"),
			CmdAttendTherapy,
			struct{}{},
			v.StressEffective >= 65.0 || hasMH || pc.ChronicBurnout,
		)
	}
	if hcPtr != nil {
		for _, h := range hcPtr.Habits {
			if h.Stage == modern.HabitStageDependent || h.Stage == modern.HabitStageCasual {
				kindName := e.RenderTextRef(lang, kernel.NewTextRef("modern.habit.kind."+h.Kind, nil))
				addRem(
					"rehab_"+h.Kind,
					pick("Enter Outpatient Rehab: "+kindName, "Амбулаторный рехаб: "+kindName),
					pick("Stabilizes cravings for 12m while keeping employment", "Снижает риск срыва на 12 мес. без увольнения"),
					CmdRehabProgram,
					RehabProgramPayload{Kind: h.Kind, Mode: "outpatient"},
					h.Stage == modern.HabitStageDependent,
				)
				break
			}
		}
	}
	if car, okCar, _ := kernel.BorrowComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okCar && car.EmployerID != 0 {
		if hcPtr == nil || (hcPtr.SabbaticalUntilTick <= ws.Clock.Tick && hcPtr.MedicalLeaveUntilTick <= ws.Clock.Tick) {
			if hcPtr != nil && (hcPtr.Acute != nil || hcPtr.Injury != nil) {
				addRem(
					"medical_leave",
					pick("Take Protected Medical Leave (2m)", "Взять оплачиваемый больничный (2 мес.)"),
					pick("Pauses work stress & load while receiving paid sick pay", "Снимает рабочую нагрузку с сохранением пособия"),
					CmdTakeMedicalLeave,
					MedicalLeavePayload{Months: 2},
					true,
				)
			}
			if v.StressEffective >= 60.0 || v.BandwidthUsed > v.BandwidthCap || pc.ChronicBurnout {
				addRem(
					"sabbatical_3m",
					pick("Take 3-Month Career Sabbatical", "Взять саббатикал (3 мес.)"),
					pick("Zero work load/stress & shields career ladder role", "Обнуляет рабочую нагрузку и сохраняет должность"),
					CmdStartSabbatical,
					SabbaticalPayload{Months: 3},
					v.StressEffective >= 75.0 || pc.ChronicBurnout,
				)
			}
		}
	}
	if pc.ActiveSideHustle != "" && v.BandwidthUsed > v.BandwidthCap {
		addRem(
			"stop_side_hustle",
			pick("Pause Active Side Hustle", "Приостановить подработку"),
			pick("Frees bandwidth slots immediately without penalties", "Мгновенно освобождает ментальный ресурс"),
			CmdToggleSideHustle,
			ToggleSideHustlePayload{HustleID: ""},
			true,
		)
	}
	if hob, okH, _ := kernel.BorrowComponent[modern.HobbiesComponent](actor, e.Components, modern.CompHobbies); okH && v.BandwidthUsed > v.BandwidthCap {
		for _, hr := range hob.Hobbies {
			if hr.Active {
				discName := e.RenderTextRef(lang, kernel.NewTextRef("modern.hobby.discipline."+hr.Discipline, nil))
				addRem(
					"pause_hobby_"+hr.Discipline,
					pick("Pause Active Hobby: "+discName, "Поставить хобби на паузу: "+discName),
					pick("Frees hobby load slots while preserving skill", "Освобождает нагрузку с сохранением навыка"),
					CmdDropHobby,
					DropHobbyPayload{Discipline: hr.Discipline},
					true,
				)
				break
			}
		}
	}
}

func (e *Engine) localizeTraumaSource(lang string, ws *kernel.WorldState, tr modern.StressTrauma) string {
	pick := func(en, ru string) string {
		if lang == "ru" {
			return ru
		}
		return en
	}
	switch tr.SourceKey {
	case "modern.chron.relative_died":
		if tr.TargetID != 0 && ws != nil && ws.Entities != nil {
			if tEnt := ws.Entities.Get(tr.TargetID); tEnt != nil {
				name := e.RenderTextRef(lang, tEnt.NameRef)
				if name != "" {
					return pick("Bereavement: "+name, "Утрата: "+name)
				}
			}
		}
		return pick("Bereavement", "Утрата близкого")
	case "modern.chron.pet_died":
		return pick("Loss of companion pet", "Утрата питомца")
	case "modern.chron.bankruptcy_filed":
		return pick("Personal bankruptcy", "Личное банкротство")
	case "modern.chron.business_failed", "modern.chron.firm_bankrupt":
		return pick("Business insolvency", "Банкротство бизнеса")
	case "modern.chron.contract_default":
		return pick("Debt / contract default", "Дефолт по обязательствам")
	case "modern.chron.released_prison":
		return pick("Post-incarceration shock", "Посттюремный стресс")
	case "modern.delta.family":
		return pick("Family shock", "Семейное потрясение")
	case "modern.cause.distress":
		return pick("Involuntary job loss", "Потеря работы")
	case "modern.delta.stress":
		return pick("Acute stress shock", "Острый стрессовый шок")
	default:
		if tr.SourceKey == "" {
			return pick("Acute life trauma", "Жизненное потрясение")
		}
		s := e.RenderTextRef(lang, kernel.NewTextRef(tr.SourceKey, nil))
		if s == "" || strings.Contains(s, "{{") || strings.Contains(s, "[missing:") {
			return pick("Acute life trauma", "Жизненное потрясение")
		}
		return s
	}
}

func formatModExpiry(lang string, expiresAt, now kernel.Tick) string {
	if expiresAt <= 0 {
		if lang == "ru" {
			return "пост."
		}
		return "ongoing"
	}
	rem := int(expiresAt - now)
	if rem < 0 {
		rem = 0
	}
	if lang == "ru" {
		return fmt.Sprintf("%d мес.", rem)
	}
	return fmt.Sprintf("%dm left", rem)
}

func localizeCopingTrait(lang, id string) string {
	ru := lang == "ru"
	switch id {
	case modern.CopingJournaling:
		if ru {
			return "Рефлексия и дневник"
		}
		return "Reflective Journaling"
	case modern.CopingExerciseOutlet:
		if ru {
			return "Спортивная разрядка"
		}
		return "Physical Exercise Outlet"
	case modern.CopingConfidant:
		if ru {
			return "Близкий доверенный"
		}
		return "Trusted Confidant"
	case modern.CopingComfortSpending:
		if ru {
			return "Импульсивные траты"
		}
		return "Comfort Spending"
	case modern.CopingWorkaholicNumbing:
		if ru {
			return "Уход в трудоголизм"
		}
		return "Workaholic Numbing"
	case modern.CopingSubstanceUse:
		if ru {
			return "Злоупотребление стимуляторами"
		}
		return "Substance Avoidance"
	case modern.CopingCynicalDetachment:
		if ru {
			return "Циничное отстранение"
		}
		return "Cynical Detachment"
	default:
		return id
	}
}

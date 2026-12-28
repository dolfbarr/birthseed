package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
)

// v0.6/v0.8 Structured Education, Child Schooling, Active Job-Search & Tiered Campaign commands.
const (
	CmdEnrollEducation = "enroll_education"
	CmdSetChildSchool  = "set_child_school"
	CmdRunCampaign     = "run_campaign"
	CmdToggleJobSearch = "toggle_job_search"
)

func (e *Engine) registerEducationCommands() {
	e.RegisterCommand(CmdEnrollEducation, &enrollEducationHandler{eng: e})
	e.RegisterCommand(CmdSetChildSchool, &setChildSchoolHandler{eng: e})
	e.RegisterCommand(CmdRunCampaign, &runCampaignHandler{eng: e})
	e.RegisterCommand(CmdToggleJobSearch, &toggleJobSearchHandler{eng: e})
}

// --- 1. EnrollEducation (night_school | secondary_track | degree with ISCED-F faculty, specialization, minor & student loan) ---

type EnrollEducationPayload struct {
	Kind              string                 `json:"kind"`                          // "night_school", "secondary_track", "degree"
	Track             string                 `json:"track,omitempty"`               // for secondary_track: stem, economics, humanities, trades, athletics
	DegreeTier        string                 `json:"degree_tier,omitempty"`         // vocational, bachelors, masters, mba, professional, phd
	MajorID           string                 `json:"major_id,omitempty"`            // ISCED-F faculty ID (defaults if omitted)
	SpecializationID  string                 `json:"specialization_id,omitempty"`   // optional narrow sub-specialization
	MinorMajorID      string                 `json:"minor_major_id,omitempty"`      // optional interdisciplinary minor (bachelors only)
	InstitutionTier   modern.InstitutionTier `json:"institution_tier,omitempty"`    // tier_1_global_elite .. tier_4_open_underresourced
	SeatTrack         modern.SeatTrack       `json:"seat_track,omitempty"`          // public_free, public_budget, public_standard, contract, private_standard, elite_private
	PaymentMode       string                 `json:"payment_mode,omitempty"`        // cash, loan, parents_full, parents_copay, icl_loan
	UseLoan           bool                   `json:"use_loan,omitempty"`            // deferred student loan (CreditScore >= 620; also combines with parents_copay)
	TargetCountryISO3 string                 `json:"target_country_iso3,omitempty"` // optional foreign study hub (v0.14.1 Study Abroad)
	AccompanyFamily   bool                   `json:"accompany_family,omitempty"`    // G3 move spouse + minor children together (+35% subsistence proof)
	StudyMode         string                 `json:"study_mode,omitempty"`          // v2.17.0 G2: full_time | part_time_evening | open_university
	ThesisTopic       string                 `json:"thesis_topic,omitempty"`        // v2.17.0 G2: optional Master's/PhD thesis topic
}

type qualifyingParentShare struct {
	ParentID     kernel.EntityID
	Name         string
	CashBalance  kernel.Amount
	RedeemCap    kernel.Amount
	TotalCap     kernel.Amount
	PlannedShare kernel.Amount
}

// ParentalTuitionSupport summarizes deterministic family tuition eligibility, funding reserve, and localized status reasons.
type ParentalTuitionSupport struct {
	FullEligible    bool
	CopayEligible   bool
	ParentShareFull kernel.Amount
	ParentShareHalf kernel.Amount
	ReasonEN        string
	ReasonRU        string
	ParentNamesEN   string
	ParentNamesRU   string
	Parents         []qualifyingParentShare
}

// EvaluateParentalTuitionSupport deterministically evaluates whether qualifying living parents
// can fund 100% (parents_full) or 50% (parents_copay) of totalLocal without breaching household liquidity buffers.
func EvaluateParentalTuitionSupport(
	state *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actor *kernel.Entity,
	pc modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
	degreeTier string,
	totalLocal kernel.Amount,
) ParentalTuitionSupport {
	var out ParentalTuitionSupport
	if pc.AgeYears < 17 || pc.AgeYears > 25 {
		out.ReasonEN = "Age > 25 or < 17"
		out.ReasonRU = "Возраст > 25 или < 17"
		return out
	}
	if pc.ParentTuitionGrantsUsed >= 2 {
		out.ReasonEN = "Lifetime parental grant limit reached (2/2)"
		out.ReasonRU = "Исчерпан лимит помощи родителей (2/2)"
		return out
	}
	famClass := pc.FamilyWealthClass
	if famClass == "" {
		famClass = modern.FamilyClassMiddleClass
	}
	switch degreeTier {
	case modern.DegreeVocational, modern.DegreeBachelors, modern.DegreeMasters, modern.DegreeProfessional:
	case modern.DegreeMBA:
		if famClass != modern.FamilyClassUltraWealthy {
			out.ReasonEN = "MBA tuition not covered for non-ultra-wealthy families"
			out.ReasonRU = "MBA оплачивается семьёй только при ультра-высоком достатке"
			return out
		}
	case modern.DegreePhD:
		out.ReasonEN = "PhD funded via research stipend/grant"
		out.ReasonRU = "PhD/аспирантура финансируется стипендией или грантом"
		return out
	default:
		out.ReasonEN = "Program not eligible for parental funding"
		out.ReasonRU = "Ступень не подходит для родительской оплаты"
		return out
	}

	var parentIDs []kernel.EntityID
	parentLabelsEN := make(map[kernel.EntityID]string)
	parentLabelsRU := make(map[kernel.EntityID]string)
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelParent) {
		pEnt := state.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if edge.Strength < 50.0 {
			continue
		}
		parentIDs = append(parentIDs, pEnt.ID)
		lblEN, lblRU := "Parent", "Родитель"
		switch {
		case slices.Contains(edge.Tags, "mother"):
			lblEN, lblRU = "Mother", "Мать"
		case slices.Contains(edge.Tags, "father"):
			lblEN, lblRU = "Father", "Отец"
		}
		parentLabelsEN[pEnt.ID] = lblEN
		parentLabelsRU[pEnt.ID] = lblRU
	}
	if len(parentIDs) == 0 {
		out.ReasonEN = "Trust < 50% or no living parents"
		out.ReasonRU = "Доверие < 50% или нет живых родителей"
		return out
	}
	slices.Sort(parentIDs)

	canRedeemBonds := famClass == modern.FamilyClassAffluent || famClass == modern.FamilyClassUltraWealthy
	var totalCap kernel.Amount
	var namesEN, namesRU []string
	for _, pid := range parentIDs {
		cash := state.Ledger.Balance(pid, cc.Currency)
		var redeemCap kernel.Amount
		if canRedeemBonds {
			for _, ow := range state.Graph.Outgoing(pid, kernel.RelOwns) {
				bEnt := state.Entities.Get(ow.To)
				if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindItem {
					continue
				}
				if bond, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](bEnt, comps, modern.CompBond); okB &&
					bond.CountryID == pc.ResidenceCountryID && bond.Currency == cc.Currency && bond.Principal > 0 {
					redeemCap += bond.Principal / 2
				}
			}
		}
		capAmt := cash + redeemCap
		totalCap += capAmt
		pNameEN := parentLabelsEN[pid]
		namesEN = append(namesEN, pNameEN)
		namesRU = append(namesRU, parentLabelsRU[pid])
		out.Parents = append(out.Parents, qualifyingParentShare{
			ParentID:    pid,
			Name:        pNameEN,
			CashBalance: cash,
			RedeemCap:   redeemCap,
			TotalCap:    capAmt,
		})
	}
	out.ParentNamesEN = strings.Join(namesEN, " & ")
	out.ParentNamesRU = strings.Join(namesRU, " и ")

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	var reserveMult kernel.Amount = 6
	switch famClass {
	case modern.FamilyClassAffluent, modern.FamilyClassUltraWealthy:
		reserveMult = 2
	case modern.FamilyClassMiddleClass:
		reserveMult = 3
	}
	reserve := scaledWage * reserveMult
	avail := totalCap - reserve
	if avail < 0 {
		avail = 0
	}

	if totalLocal <= 0 {
		out.ReasonEN = "Statutory free / covered program"
		out.ReasonRU = "Бесплатная или покрытая грантом программа"
		return out
	}

	annualWage := scaledWage * 12
	reqFull := (totalLocal * 150) / 100
	halfShare := totalLocal / 2
	reqHalf := (halfShare * 150) / 100

	allowFullByClass := famClass == modern.FamilyClassAffluent || famClass == modern.FamilyClassUltraWealthy ||
		(famClass == modern.FamilyClassMiddleClass && annualWage > 0 && totalLocal <= (annualWage*65)/100)
	if allowFullByClass && avail >= reqFull {
		out.FullEligible = true
		out.ParentShareFull = totalLocal
	}
	if famClass != modern.FamilyClassExtremePoverty && avail >= reqHalf && halfShare > 0 {
		out.CopayEligible = true
		out.ParentShareHalf = halfShare
	}

	switch {
	case out.FullEligible:
		out.ReasonEN = fmt.Sprintf("Full coverage available (%s)", out.ParentNamesEN)
		out.ReasonRU = fmt.Sprintf("Доступна полная оплата (%s)", out.ParentNamesRU)
	case out.CopayEligible:
		out.ReasonEN = fmt.Sprintf("50%% co-pay available (%s)", out.ParentNamesEN)
		out.ReasonRU = fmt.Sprintf("Доступна сооплата 50%% (%s)", out.ParentNamesRU)
	default:
		out.ReasonEN = "Insufficient family reserve"
		out.ReasonRU = "Недостаточный семейный резерв"
	}
	return out
}

func distributeParentShares(parents []qualifyingParentShare, amount kernel.Amount) []kernel.Amount {
	shares := make([]kernel.Amount, len(parents))
	if amount <= 0 || len(parents) == 0 {
		return shares
	}
	var totalCap kernel.Amount
	maxIdx := 0
	maxCap := parents[0].TotalCap
	for i, p := range parents {
		totalCap += p.TotalCap
		if p.TotalCap > maxCap {
			maxIdx = i
			maxCap = p.TotalCap
		}
	}
	if totalCap <= 0 {
		return shares
	}
	var sum kernel.Amount
	for i, p := range parents {
		s, err := kernel.MulDiv(amount, int64(p.TotalCap), int64(totalCap))
		if err != nil {
			s = 0
		}
		if s > p.TotalCap {
			s = p.TotalCap
		}
		shares[i] = s
		sum += s
	}
	if rem := amount - sum; rem != 0 {
		shares[maxIdx] += rem
	}
	return shares
}

type enrollEducationPlan struct {
	ActorID             kernel.EntityID
	Kind                string
	Track               string
	DegreeTier          string
	MajorID             string
	SpecializationID    string
	MinorMajorID        string
	InstitutionTier     modern.InstitutionTier
	SeatTrack           modern.SeatTrack
	PaymentMode         string
	CountryISO3         string
	CityID              kernel.EntityID
	IsAbroad            bool
	NeedsPromote        bool
	NeedsStudentVisa    bool
	AccompanyFamily     bool
	FromCurrency        kernel.ResourceID
	VisaFeeLocal        kernel.Amount
	SubsistenceLocal    kernel.Amount
	DurationMo          int
	TotalLocal          kernel.Amount
	TuitionLocal        kernel.Amount
	AdminFeeLocal       kernel.Amount
	MonthlyStipendLocal kernel.Amount
	ParentShare         kernel.Amount
	StudentShare        kernel.Amount
	ParentIDs           []kernel.EntityID
	ParentShares        []kernel.Amount
	TreasuryID          kernel.EntityID
	HomeTreasuryID      kernel.EntityID
	UsedVoucher         bool
	ConsumedLetterID    string
	UseLoan             bool
	LoanAnnualRate      float64
	ICLThresholdLocal   kernel.Amount
	ICLRepaymentRate    float64
	ICLWriteOffMonths   int
	Currency            kernel.ResourceID
	HHPoolID            kernel.EntityID
	DepthUSD            kernel.Amount
	FinalOdds           float64
	Deterministic       bool
	StudyMode           string
	ThesisTopic         string
	UsedCreditFaculty   string
}

type enrollEducationHandler struct{ eng *Engine }

func (h *enrollEducationHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnrollEducationPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "cannot enroll in education while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot enroll in education during compulsory military service",
		}
	}

	switch p.Kind {
	case "night_school":
		if pc.AgeYears < 8 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 8, Detail: fmt.Sprintf("night school requires age 8+ (current age %d)", pc.AgeYears)}
		}
		if pc.SchoolStatus == modern.SchoolStatusNightSchool {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already enrolled in night school"}
		}
		if pc.SchoolStatus == modern.SchoolStatusEnrolled {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "already attending formal school"}
		}
		if pc.HasAnyEnrolledDegree() || len(pc.EarnedDegrees) > 0 {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.cmd.already_enrolled_degree", Status: wire.ActionStatusCompleted, Detail: "already enrolled in a university degree"}
		}
		beforeRef := kernel.NewTextRef("modern.school."+defaultSchoolKey(pc.SchoolStatus), nil)
		afterRef := kernel.NewTextRef("modern.school.night_school", nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:     kernel.NewTextRef("modern.delta.school", nil),
				Before:    h.eng.RenderTextRef("en", beforeRef),
				After:     h.eng.RenderTextRef("en", afterRef),
				Delta:     "+0.16-0.24 Edu/mo",
				BeforeRef: &beforeRef,
				AfterRef:  &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "secondary_track":
		if pc.AgeYears < 12 || pc.AgeYears >= 18 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 12, MaxAge: 17, Detail: fmt.Sprintf("secondary track selection is for ages 12-17 (current age %d)", pc.AgeYears)}
		}
		if pc.HasAnyEnrolledDegree() {
			return ActionPlan{}, &ActionBlockedError{Code: "modern.err.cmd.already_enrolled_degree", Status: wire.ActionStatusCompleted, Detail: "already enrolled in a university degree"}
		}
		// v5.0.0: Statutory female secondary/higher education ban (e.g., AFG post-2021).
		if prof := modern.GenderInstitutionProfileForISO3(cc.ISO3, state.Clock.Year(state.Clock.Tick)); prof.FemaleEduBanLevel == modern.FemaleEduBanSecondaryPlus &&
			(pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   ErrorCode(modern.ErrCodeFemaleEduBanned),
				Status: wire.ActionStatusPrereq,
				Detail: modern.ErrCodeFemaleEduBanned,
			}
		}
		if !modern.IsValidSecondaryTrack(p.Track) {
			return ActionPlan{}, fmt.Errorf("%w: unknown secondary track %q", ErrInvalidCommand, p.Track)
		}
		if pc.SchoolStatus == modern.SchoolStatusNotEnrolled {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "enroll in school or night school before selecting a track"}
		}
		prevTrack := pc.SecondaryTrack
		if prevTrack == "" {
			prevTrack = "none"
		}
		afterRef := kernel.NewTextRef("modern.track."+p.Track, nil)
		return ActionPlan{
			CommandType: CmdEnrollEducation,
			GuaranteedDeltas: []PlanDelta{{
				Label:    kernel.NewTextRef("modern.delta.school", nil),
				Before:   prevTrack,
				After:    h.eng.RenderTextRef("en", afterRef),
				Delta:    "+2",
				AfterRef: &afterRef,
			}},
			Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
			InternalData: enrollEducationPlan{
				ActorID:       actor.ID,
				Kind:          p.Kind,
				Track:         p.Track,
				Deterministic: true,
				FinalOdds:     1.0,
			},
		}, nil

	case "degree":
		if pc.AgeYears < 17 {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusAgeLocked,
				MinAge: 17,
				Detail: fmt.Sprintf("degree programs require age 17+ (current age %d)", pc.AgeYears),
			}
		}
		spec, ok := modern.DegreeSpecFor(p.DegreeTier)
		if !ok {
			return ActionPlan{}, fmt.Errorf("%w: unknown degree tier %q", ErrInvalidCommand, p.DegreeTier)
		}
		activeDegs := pc.EffectiveEnrolledDegrees()
		if len(activeDegs) >= modern.MaxEnrolledDegrees {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusInProgress,
				Detail: fmt.Sprintf("already enrolled in %d concurrent degrees (max %d)", len(activeDegs), modern.MaxEnrolledDegrees),
			}
		}

		// Resolve faculty (default cleanly when omitted for backward compatibility).
		majorID := p.MajorID
		if majorID == "" {
			switch spec.Tier {
			case modern.DegreeMBA:
				majorID = "economics_finance"
			case modern.DegreeProfessional:
				majorID = "medicine_clinical"
			case modern.DegreePhD:
				majorID = "natural_sciences"
			case modern.DegreeVocational:
				majorID = "applied_trades"
			default:
				majorID = "cs_ict"
			}
		}
		for _, ad := range activeDegs {
			if ad.Tier == spec.Tier && (ad.MajorID == majorID || (ad.MajorID == "" && majorID == "")) {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusInProgress,
					Detail: fmt.Sprintf("already enrolled in %s (%d months remaining)", ad.Tier, ad.MonthsLeft),
				}
			}
		}
		if !modern.IsValidStudyMode(p.StudyMode) {
			return ActionPlan{}, fmt.Errorf("%w: unknown study_mode %q", ErrInvalidCommand, p.StudyMode)
		}
		studyMode := modern.NormalizeStudyMode(p.StudyMode)
		effBWCost := modern.StudyModeBandwidthCost(spec.BandwidthCost, studyMode)
		if modern.ExceedsPhysicalBWCeiling(pc.BandwidthUsed, pc.BandwidthCap, effBWCost) {
			return ActionPlan{}, &ActionBlockedError{
				Status:       wire.ActionStatusBlocked,
				PrereqKey:    "modern.prereq.bw_ceiling",
				PrereqTextEN: "Mental Bandwidth Ceiling",
				Detail:       "exceeds physical bandwidth ceiling (cap + 75)",
			}
		}
		var fac modern.FacultyDef
		hasFac := false
		if h.eng.Bundle != nil && len(h.eng.Bundle.Faculties) > 0 {
			fac, hasFac = h.eng.Bundle.Faculties[majorID]
			if !hasFac {
				return ActionPlan{}, fmt.Errorf("%w: unknown faculty %q", ErrInvalidCommand, majorID)
			}
			// Check allowed tiers (allowing 24m Conversion Master's for non-medical fields if holding BA+).
			tierAllowed := false
			for _, at := range fac.AllowedTiers {
				if at == spec.Tier {
					tierAllowed = true
					break
				}
			}
			if !tierAllowed && spec.Tier == modern.DegreeMasters && modern.ConversionMastersEligible(pc.EarnedDegrees, pc.Degrees, majorID) {
				tierAllowed = true
			}
			if !tierAllowed {
				return ActionPlan{}, fmt.Errorf("%w: degree tier %q is not offered for faculty %q", ErrInvalidCommand, spec.Tier, majorID)
			}
		}

		// Check duplicate (Tier, MajorID) already earned (or legacy same tier if MajorID was omitted).
		alreadyEarned := false
		if len(pc.EarnedDegrees) > 0 {
			for _, ed := range pc.EarnedDegrees {
				if ed.Tier == spec.Tier && (ed.MajorID == majorID || p.MajorID == "") {
					alreadyEarned = true
					break
				}
			}
		} else if p.MajorID == "" && modern.HasDegree(pc.Degrees, spec.Tier) {
			alreadyEarned = true
		}
		if alreadyEarned {
			return ActionPlan{}, &ActionBlockedError{
				Status: wire.ActionStatusCompleted,
				Detail: fmt.Sprintf("already hold %s degree", spec.Tier),
			}
		}

		// Validate optional specialization and minor.
		specID := p.SpecializationID
		if specID != "" && hasFac {
			foundSpec := false
			for _, sp := range fac.Specializations {
				if sp.ID == specID {
					foundSpec = true
					break
				}
			}
			if !foundSpec {
				return ActionPlan{}, fmt.Errorf("%w: unknown specialization %q for faculty %q", ErrInvalidCommand, specID, majorID)
			}
		}
		minorID := p.MinorMajorID
		if minorID != "" {
			if spec.Tier != modern.DegreeBachelors {
				return ActionPlan{}, fmt.Errorf("%w: interdisciplinary minor is available only for bachelor's degrees", ErrInvalidCommand)
			}
			if minorID == majorID {
				return ActionPlan{}, fmt.Errorf("%w: minor faculty must differ from primary major", ErrInvalidCommand)
			}
			if h.eng.Bundle != nil && len(h.eng.Bundle.Faculties) > 0 {
				if _, okMinor := h.eng.Bundle.Faculties[minorID]; !okMinor {
					return ActionPlan{}, fmt.Errorf("%w: unknown minor faculty %q", ErrInvalidCommand, minorID)
				}
			}
		}

		// Resolve target study jurisdiction (domestic default vs v0.14.1 Study Abroad host country).
		citISO := resolveCountryISO3(state, h.eng.Components, pc.CitizenshipCountryID)
		if modern.BlocksStrictStateExam(pc, cc.ISO3) {
			return ActionPlan{}, &ActionBlockedError{
				Code:   "modern.err.exam_blocked_unregistered",
				Status: wire.ActionStatusPrereq,
				Detail: "modern.err.exam_blocked_unregistered",
			}
		}
		studyCC := cc
		studyCity := city
		studyCityID := pc.ResidenceCityID
		isAbroad := false
		needsPromote := false
		needsStudentVisa := false
		studyFXOverride := 0.0
		targetISO := strings.ToUpper(strings.TrimSpace(p.TargetCountryISO3))
		if targetISO != "" && !strings.EqualFold(targetISO, cc.ISO3) {
			if modern.BlocksPassportAndForeignTravel(pc) {
				return ActionPlan{}, &ActionBlockedError{
					Code:   "modern.err.passport_blocked_unregistered",
					Status: wire.ActionStatusPrereq,
					Detail: "modern.err.passport_blocked_unregistered",
				}
			}
			tgt, okTgt := h.eng.resolveTargetCountrySnapshot(state, targetISO)
			if !okTgt {
				return ActionPlan{}, fmt.Errorf("%w: unknown study destination %q", ErrInvalidCommand, p.TargetCountryISO3)
			}
			if modern.ActiveRuleset(h.eng.Bundle).IsSanctionedHardBan(targetISO) || tgt.SanctionRisk >= 0.85 || (pc.VisaBanUntil != nil && pc.VisaBanUntil[targetISO] > state.Clock.Tick) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: fmt.Sprintf("visa_banned_or_sanctioned %s", targetISO)}
			}
			if okLang, _ := modern.MeetsStudyAbroadLanguageGate(pc.LanguageFluencies, targetISO); !okLang {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusPrereq,
					PrereqKey: "modern.prereq.study_abroad_lang",
					Detail:    "study_abroad_language_gate",
				}
			}
			isAbroad = true
			needsPromote = !tgt.Promoted
			studyCityID = tgt.CapitalCityID
			studyFXOverride = tgt.FXRate
			studyCC = modern.CountryComponent{
				ISO3:               tgt.ISO3,
				Currency:           tgt.Currency,
				CPIIndex:           max(tgt.CPIIndex, 1.0),
				NeutralRate:        tgt.NeutralRate,
				TertiaryEnrollRate: tgt.TertiaryEnrollRate,
				SanctionRisk:       tgt.SanctionRisk,
				GDPPerCapitaUSD:    tgt.GDPPerCapitaUSD,
				TreasuryID:         tgt.TreasuryID,
				HouseholdPoolID:    tgt.HouseholdPoolID,
			}
			studyCity = modern.CityComponent{
				MedianFormalWage: tgt.MedianFormalWage,
				CostOfLivingMult: max(tgt.COLMult, 0.4),
				MonthlyDepthUSD:  1_000_000_000,
			}
			hasCit := modern.HasCitizenship(pc, citISO, targetISO)
			hasBloc, _ := modern.SharesMobilityBloc(modern.EffectiveCitizenships(pc, citISO), targetISO)
			avHost := modern.FindActiveVisa(pc.ActiveVisas, targetISO, state.Clock.Tick)
			hasPR := avHost != nil && avHost.Kind == modern.VisaPermanentRes
			if !hasCit && !hasBloc && !hasPR {
				needsStudentVisa = true
			}
		}

		// Country-authentic degree prerequisite checks (post-BA vs direct-entry professional, PhD entry).
		hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, h.eng.actorActiveCredTags(state, actor, studyCC.ISO3), studyCC.ISO3)
		switch spec.Tier {
		case modern.DegreeMasters:
			if !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", studyCC.ISO3, hasMeister) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("prerequisite degree %q required", modern.DegreeBachelors)}
			}
			if majorID == "medicine_clinical" && !modern.CanEnrollMedicalMasters(pc.EarnedDegrees, pc.Degrees) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "clinical health sciences master's requires a biomedical or healthcare bachelor's degree"}
			}
		case modern.DegreeMBA:
			if !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", studyCC.ISO3, hasMeister) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("prerequisite degree %q required", modern.DegreeBachelors)}
			}
		case modern.DegreeProfessional:
			// PT-26/PT-27: Restrict Professional Doctorate strictly to Medicine, Law, or Veterinary faculties (never cs_ict).
			if majorID != "medicine_clinical" && majorID != "law_jurisprudence" && majorID != "agri_biotech_vet" {
				return ActionPlan{}, &ActionBlockedError{
					Status:    wire.ActionStatusPrereq,
					PrereqKey: "modern.prereq.professional_med_law_only",
					Detail:    "professional degree requires medicine or law faculty",
				}
			}
			if modern.ProfessionalRequiresBachelors(studyCC.ISO3, majorID) &&
				!modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", studyCC.ISO3, hasMeister) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("prerequisite degree %q required", modern.DegreeBachelors)}
			}
		case modern.DegreePhD:
			if !modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeMasters, "", studyCC.ISO3, hasMeister) &&
				!modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", studyCC.ISO3, hasMeister) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: fmt.Sprintf("prerequisite degree %q required", modern.DegreeMasters)}
			}
		}

		// Resolve institutional tier & seat track (defaulting cleanly for backward-compatible callers).
		profile := modern.CountryTuitionProfileFor(studyCC.ISO3)
		instTier := p.InstitutionTier
		seatTrack := p.SeatTrack
		if instTier == "" && seatTrack == "" {
			instTier, seatTrack = modern.DefaultDomesticOption(studyCC.ISO3, spec.Tier)
		} else if seatTrack == "" {
			if opts := modern.BuildDomesticUniOptions(profile, spec.Tier); len(opts) > 0 {
				for _, o := range opts {
					if o.Tier == instTier {
						seatTrack = o.Seat
						break
					}
				}
			}
		}
		uniOpt, validOpt := modern.ValidateDomesticUniOption(profile, spec.Tier, instTier, seatTrack)
		if !validOpt {
			return ActionPlan{}, fmt.Errorf("%w: university tier/seat (%q, %q) unavailable in %s", ErrInvalidCommand, instTier, seatTrack, studyCC.ISO3)
		}

		// National duration & tuition multiplier with GEM credit, faculty, study mode (1.5x part-time/open), credit carryover (50-75%), university tier & minor scaling.
		durMo := modern.EffectiveDegreeDurationMonths(studyCC.ISO3, spec.Tier, majorID, pc.EarnedDegrees, pc.Degrees)
		if hasFac && fac.DurationMult > 0 && spec.Tier != modern.DegreeProfessional {
			durMo = int(math.Round(float64(durMo) * fac.DurationMult))
			if durMo < 12 {
				durMo = 12
			}
		}
		if modeMult := modern.StudyModeDurationMult(studyMode); modeMult > 1.0 {
			durMo = int(math.Round(float64(durMo) * modeMult))
		}
		savedCredits, usedCreditFac := modern.ComputeCreditCarryoverMonths(pc.CompletedCreditsByFaculty, majorID, durMo)
		if savedCredits > 0 && durMo-savedCredits >= 6 {
			durMo -= savedCredits
		}
		facTuitionMult := 1.0
		if hasFac && fac.TuitionMult > 0 {
			facTuitionMult = fac.TuitionMult
		}
		minorMult := 1.0
		if minorID != "" {
			minorMult = 1.15
		}
		facMinDelta := 0.0
		if hasFac {
			facMinDelta = fac.MinEduDelta
		}
		effMinEdu := clampFloat(spec.MinEducation+facMinDelta+uniOpt.MinEduDelta, 15, 88)
		effSpec := spec
		effSpec.MinEducation = effMinEdu

		edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
		meritDisc := modern.ScholarshipDiscountWithHobbies(pc.Innate, pc.CongenitalTraits, edu, effMinEdu, spec.Tier, h.eng.actorHobbies(state, actor))
		voucherPct := 0.0
		usedVoucher := false
		if pc.ScholarshipVoucherPct > 0 && state.Clock.Tick <= pc.ScholarshipVoucherExpires {
			usedVoucher = true
			voucherPct = math.Min(pc.ScholarshipVoucherPct, 1.0)
		}
		if modern.SeniorAuditorTuitionWaiver(studyCC.ISO3, pc.AgeYears, studyMode) {
			voucherPct = 1.0
		}
		if pc.Military != nil && pc.Military.GIBillEligible && pc.Military.GIBillMonthsRemaining > 0 {
			voucherPct = 1.0
		}
		var recLtr *modern.RecommendationLetter
		socEdu, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
		wantLtrCat := modern.LetterGradPhD
		if spec.Tier == modern.DegreeBachelors || spec.Tier == modern.DegreeVocational {
			wantLtrCat = modern.LetterUndergrad
		}
		for i := range socEdu.ActiveLetters {
			if socEdu.ActiveLetters[i].Category == wantLtrCat && socEdu.ActiveLetters[i].ExpiresAt > state.Clock.Tick {
				cp := socEdu.ActiveLetters[i]
				recLtr = &cp
				voucherPct = math.Min(voucherPct+cp.ScholarshipPt, 1.0)
				break
			}
		}
		fx := state.Ledger.FXRates[studyCC.Currency]
		if fx <= 0 {
			fx = studyFXOverride
		}
		if fx <= 0 {
			fx = 1.0
		}
		scale := modern.NominalScale(studyCC.CPIIndex, state.RedenomFactor[studyCC.Currency])
		scaledWage := modern.ScaleLocalReal2026(studyCity.MedianFormalWage, studyCC.CPIIndex, state.RedenomFactor[studyCC.Currency])
		annualWage := scaledWage * 12

		livingParents := 0
		for _, pe := range state.Graph.Outgoing(actor.ID, kernel.RelParent) {
			if entP := state.Entities.Get(pe.To); entP != nil && entP.Alive {
				livingParents++
			}
		}
		married := false
		for _, se := range state.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
			if entS := state.Entities.Get(se.To); entS != nil && entS.Alive {
				married = true
				break
			}
		}
		actorNW := modern.EstimateNetWorthUSD(state, h.eng.Components, actor.ID)
		effClass := modern.EffectiveHouseholdClass(pc.FamilyWealthClass, actorNW, pc.AgeYears, married, livingParents)

		activeCar, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
		isFullTime := hasCar && activeCar.EmployerID != 0 && scaledWage > 0 && activeCar.MonthlySalary >= (scaledWage*55)/100
		hasSameOrHigher := modern.HasSameOrHigherEarnedDegree(pc.EarnedDegrees, pc.Degrees, spec.Tier)

		sameBlocParity, hasLocalLangB2 := computeStudyParityAndLang(state, pc, citISO, studyCC.ISO3, profile, isAbroad)

		quote := modern.EvaluateTuitionQuote(modern.TuitionQuoteInput{
			Profile:                   profile,
			DegreeTier:                spec.Tier,
			DurationMonths:            durMo,
			UniTier:                   uniOpt.Tier,
			Seat:                      uniOpt.Seat,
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
		applyCivicEduFundingMult(&quote, studyCC, uniOpt.Seat)
		// v5.0.0: Statutory female higher-education ban (AFG) & China hukou_rural non-local metro tuition surcharge.
		if !isAbroad {
			if prof := modern.GenderInstitutionProfileForISO3(studyCC.ISO3, state.Clock.Year(state.Clock.Tick)); prof.FemaleEduBanLevel == modern.FemaleEduBanSecondaryPlus &&
				(pc.BiologicalSex == modern.BioSexFemale || pc.GenderIdentity == modern.GenderWoman) {
				return ActionPlan{}, &ActionBlockedError{
					Code:   ErrorCode(modern.ErrCodeFemaleEduBanned),
					Status: wire.ActionStatusPrereq,
					Detail: modern.ErrCodeFemaleEduBanned,
				}
			}
			if hukouMult := modern.HukouNonLocalSchoolSurchargeMult(studyCC.ISO3, pc.SocialStratum, city.SettlementTier); hukouMult > 1.0 && quote.TotalLocal > 0 {
				quote.TuitionTotalLocal = kernel.Amount(math.Round(float64(quote.TuitionTotalLocal) * hukouMult))
				quote.TotalLocal = kernel.Amount(math.Round(float64(quote.TotalLocal) * hukouMult))
			}
		}

		var visaFeeLocal, subsistenceLocal kernel.Amount
		if isAbroad && needsStudentVisa {
			pol := modern.StudentWorkPolicyForISO(studyCC.ISO3, spec.Tier)
			usCPI := modern.USCPIIndex(state, h.eng.Components)
			visaFeeLocal = modern.ScaleUSDReal2026ToLocal(pol.VisaFeeUSD, usCPI, fx)
			if !usedVoucher && quote.MonthlyStipendLocal == 0 {
				famMult := modern.FamilyFinancialMultiplier(p.AccompanyFamily)
				col := studyCity.CostOfLivingMult
				if col <= 0 {
					col = 1.0
				}
				moLiving := kernel.Amount(math.Round(0.55 * float64(scaledWage) * col))
				minMoLiving := modern.ScaleUSDReal2026ToLocal(60_000, usCPI, fx)
				if moLiving < minMoLiving {
					moLiving = minMoLiving
				}
				subsistenceLocal = kernel.Amount(math.Round(float64(moLiving*12) * famMult))
			}
		}

		payMode := p.PaymentMode
		if payMode == "" {
			if p.UseLoan {
				payMode = modern.EduPayLoan
			} else {
				payMode = modern.EduPayCash
			}
		}
		loanRate := studyCC.NeutralRate + 0.02
		if loanRate < 0.02 {
			loanRate = 0.04
		}

		homeFX := state.Ledger.FXRates[cc.Currency]
		if homeFX <= 0 {
			homeFX = 1.0
		}
		parentTotalHome := quote.TotalLocal
		if isAbroad && cc.Currency != studyCC.Currency {
			parentTotalHome = kernel.Amount(math.Round((float64(quote.TotalLocal) / fx) * homeFX))
		}
		parentSupport := EvaluateParentalTuitionSupport(state, h.eng.Components, actor, pc, city, cc, spec.Tier, parentTotalHome)
		var parentShare, studentShare kernel.Amount
		var parentIDs []kernel.EntityID
		var parentShares []kernel.Amount
		studentUseLoan := false

		if quote.TotalLocal > 0 {
			switch payMode {
			case modern.EduPayCash:
				studentShare = quote.TotalLocal
				cashNeeded := studentShare + visaFeeLocal + subsistenceLocal
				if !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, cashNeeded, fx) {
					detail := fmt.Sprintf("insufficient funds for tuition (%s)", h.eng.FormatDisplayMoney(studentShare, studyCC.Currency))
					if subsistenceLocal > 0 {
						detail = fmt.Sprintf("study_abroad_subsistence_proof (%s)", h.eng.FormatDisplayMoney(cashNeeded, studyCC.Currency))
					}
					return ActionPlan{}, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: cashNeeded,
						RequiredCcy:   studyCC.Currency,
						Detail:        detail,
					}
				}
			case modern.EduPayLoan:
				studentShare = quote.TotalLocal
				studentUseLoan = true
				cs := actor.BaseStats["core:stat:credit_score"]
				if cs < 620 {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: "Credit 620+",
						PrereqTextRU: "Рейтинг 620+",
						Detail:       fmt.Sprintf("student loan requires credit score >= 620 (current %.0f)", cs),
					}
				}
				if visaFeeLocal+subsistenceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, visaFeeLocal+subsistenceLocal, fx) {
					return ActionPlan{}, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: visaFeeLocal + subsistenceLocal,
						RequiredCcy:   studyCC.Currency,
						Detail:        fmt.Sprintf("study_abroad_subsistence_proof (%s)", h.eng.FormatDisplayMoney(visaFeeLocal+subsistenceLocal, studyCC.Currency)),
					}
				}
			case modern.EduPayICLLoan:
				if !quote.ICLEligible {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: "ICL unavailable",
						PrereqTextRU: "ICL недоступен",
						Detail:       "modern.err.icl_unavailable",
					}
				}
				studentShare = quote.TotalLocal
				studentUseLoan = true
				if visaFeeLocal+subsistenceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, visaFeeLocal+subsistenceLocal, fx) {
					return ActionPlan{}, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: visaFeeLocal + subsistenceLocal,
						RequiredCcy:   studyCC.Currency,
						Detail:        fmt.Sprintf("study_abroad_subsistence_proof (%s)", h.eng.FormatDisplayMoney(visaFeeLocal+subsistenceLocal, studyCC.Currency)),
					}
				}
			case modern.EduPayParentsFull:
				if !parentSupport.FullEligible {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: parentSupport.ReasonEN,
						PrereqTextRU: parentSupport.ReasonRU,
					}
				}
				parentShare = quote.TotalLocal
				parentShares = distributeParentShares(parentSupport.Parents, parentSupport.ParentShareFull)
				for _, ps := range parentSupport.Parents {
					parentIDs = append(parentIDs, ps.ParentID)
				}
				if visaFeeLocal > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, visaFeeLocal, fx) {
					return ActionPlan{}, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: visaFeeLocal,
						RequiredCcy:   studyCC.Currency,
						Detail:        "insufficient funds for visa fee",
					}
				}
			case modern.EduPayParentsCopay:
				if !parentSupport.CopayEligible {
					return ActionPlan{}, &ActionBlockedError{
						Status:       wire.ActionStatusPrereq,
						PrereqTextEN: parentSupport.ReasonEN,
						PrereqTextRU: parentSupport.ReasonRU,
					}
				}
				parentShare = quote.TotalLocal / 2
				studentShare = quote.TotalLocal - parentShare
				parentShares = distributeParentShares(parentSupport.Parents, parentSupport.ParentShareHalf)
				for _, ps := range parentSupport.Parents {
					parentIDs = append(parentIDs, ps.ParentID)
				}
				if p.UseLoan {
					studentUseLoan = true
					cs := actor.BaseStats["core:stat:credit_score"]
					if cs < 620 {
						return ActionPlan{}, &ActionBlockedError{
							Status:       wire.ActionStatusPrereq,
							PrereqTextEN: "Credit 620+",
							PrereqTextRU: "Рейтинг 620+",
							Detail:       fmt.Sprintf("student loan requires credit score >= 620 (current %.0f)", cs),
						}
					}
					if visaFeeLocal+subsistenceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, visaFeeLocal+subsistenceLocal, fx) {
						return ActionPlan{}, &ActionBlockedError{
							Status:        wire.ActionStatusNeedCash,
							RequiredMinor: visaFeeLocal + subsistenceLocal,
							RequiredCcy:   studyCC.Currency,
							Detail:        fmt.Sprintf("study_abroad_subsistence_proof (%s)", h.eng.FormatDisplayMoney(visaFeeLocal+subsistenceLocal, studyCC.Currency)),
						}
					}
				} else if cashNeeded := studentShare + visaFeeLocal + subsistenceLocal; cashNeeded > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, cashNeeded, fx) {
					return ActionPlan{}, &ActionBlockedError{
						Status:        wire.ActionStatusNeedCash,
						RequiredMinor: cashNeeded,
						RequiredCcy:   studyCC.Currency,
						Detail:        fmt.Sprintf("insufficient funds for 50%% student co-pay (%s)", h.eng.FormatDisplayMoney(cashNeeded, studyCC.Currency)),
					}
				}
			default:
				return ActionPlan{}, fmt.Errorf("%w: unknown payment_mode %q", ErrInvalidCommand, payMode)
			}
		} else if visaFeeLocal+subsistenceLocal > 0 && !canAffordWithAutoFX(state, actor.ID, studyCC.Currency, cc.Currency, visaFeeLocal+subsistenceLocal, fx) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: visaFeeLocal + subsistenceLocal,
				RequiredCcy:   studyCC.Currency,
				Detail:        fmt.Sprintf("study_abroad_subsistence_proof (%s)", h.eng.FormatDisplayMoney(visaFeeLocal+subsistenceLocal, studyCC.Currency)),
			}
		}

		iclThresholdLocal := kernel.Amount(0)
		if payMode == modern.EduPayICLLoan && profile.ICLThresholdWageFrac > 0 && annualWage > 0 {
			iclThresholdLocal = kernel.Amount(math.Round(float64(annualWage) * profile.ICLThresholdWageFrac))
		}

		baseRate, eduD, aptD, tertD, luckD := modern.DegreeAdmissionOdds(effSpec, edu, pc.Innate, pc.CongenitalTraits, studyCC.TertiaryEnrollRate, pc.Degrees)
		factors := []statsdb.OddsFactor{
			{LabelKey: "modern.odds.education", Delta: eduD},
			{LabelKey: "modern.odds.aptitude", Delta: aptD},
			{LabelKey: "modern.odds.tertiary_access", Delta: tertD},
		}
		if uniOpt.SelectivityDelta != 0 {
			lbl := "modern.odds.uni_tier"
			if uniOpt.Seat == modern.SeatPublicBudget || uniOpt.Seat == modern.SeatContract {
				lbl = "modern.odds.seat_track"
			}
			factors = append(factors, statsdb.OddsFactor{LabelKey: lbl, Delta: uniOpt.SelectivityDelta})
		}
		if spec.Tier == modern.DegreePhD {
			if phdUniD := modern.UniTierResearchDelta(pc.EarnedDegrees, ""); phdUniD != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.uni_tier", Delta: phdUniD})
			}
		}
		if hasFac && pc.SecondaryTrack != "" {
			if trBonus := fac.SecondaryTracks[pc.SecondaryTrack]; trBonus != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.secondary_track", Delta: trBonus})
			}
		}
		if secD := modern.SecondaryTrackUniOddsDelta(pc.SecondaryTrackID); secD != 0 && spec.Tier == modern.DegreeBachelors {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.secondary_track", Delta: secD})
		}
		if _, _, magD := modern.MagnetMonthlyBonuses(pc.MagnetSchool); magD > 0 && spec.Tier == modern.DegreeBachelors {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.aptitude", Delta: magD})
		}
		if pc.NationalExamScore > 0 && !isAbroad && spec.Tier == modern.DegreeBachelors {
			exDef := modern.NationalExamForISO(studyCC.ISO3)
			if exD := modern.ExamScoreUniOddsDelta(exDef, pc.NationalExamScore, uniOpt.Tier); exD != 0 {
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.education", Delta: exD})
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
		if recLtr != nil {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(recLtr.OddsLogDelta*0.15, 0.03, 0.12)})
		}
		if overPen := modern.OverCapOddsPenalty(effMinEdu, modern.SoftCapFor(pc.Innate.Normalized().Intellect)); overPen < 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.over_cap", Delta: overPen})
		}
		if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "education"); earnedBias != 0 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
		}
		if spec.Tier == modern.DegreeMBA {
			effHist := modern.EffectiveCareerHistory(pc.CareerHistory, activeCar, state.Clock.Tick)
			if totalMo := modern.TotalCareerMonths(effHist); totalMo > 0 {
				expBonus := 0.02 * math.Min(float64(totalMo)/12.0, 5.0)
				factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.experience", Delta: expBonus})
			}
		}
		// v5.0.0: Affirmative action public university quota (IND/BRA) & 6-axis structural bias admissions factor.
		if aaBonus := modern.AffirmativeActionQuotaLogBonus(studyCC.ISO3, pc.SocialStratum, "public_uni"); aaBonus > 0 &&
			(uniOpt.Seat == modern.SeatPublicFree || uniOpt.Seat == modern.SeatPublicBudget || uniOpt.Seat == modern.SeatPublicStandard) {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.affirmative_action_quota", Delta: aaBonus * 0.25})
		}
		eduBias := modern.EvaluateStructuralBias(modern.BuildBiasContext(state, h.eng.Components, actor, pc, studyCity, studyCC, "education", 1, false, h.eng.contentFilter, h.eng.leaveOutFrightening))
		if math.Abs(eduBias.HiringLogOdds) >= 0.05 {
			factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.bias.sexism.hiring", Delta: eduBias.HiringLogOdds * 0.12})
		}
		odds := computeLogOddsAdapter(baseRate, factors, 0.05, 0.95)
		if isAbroad && needsStudentVisa {
			fundsRatio := 1.2
			reqAmt := studentShare + visaFeeLocal + subsistenceLocal
			if reqAmt > 0 {
				liqUSD := float64(modern.ComputeLiquidUSD(state, actor.ID))
				reqUSD := float64(reqAmt) / max(fx, 0.0001)
				if reqUSD > 0 {
					fundsRatio = liqUSD / reqUSD
				}
			}
			vOdds := modern.ComputeStudentVisaOdds(modern.StudentVisaOddsInput{
				TargetISO3:     studyCC.ISO3,
				PassportTier:   modern.CountryMobilityProfileForISO(citISO, cc.GDPPerCapitaUSD).PassportTier,
				FundsRatio:     fundsRatio,
				Edu:            edu,
				LegalStatus:    pc.LegalStatus,
				ComplianceRisk: pc.ComplianceRisk,
				SanctionRisk:   cc.SanctionRisk,
				HasFullFunding: usedVoucher || quote.MonthlyStipendLocal > 0,
				CriminalRecord: pc.CriminalRecord,
				NowTick:        state.Clock.Tick,
			})
			odds.FinalOdds = clampFloat(odds.FinalOdds*vOdds.FinalOdds, 0.05, 0.96)
		}

		dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
		for _, f := range odds.Factors {
			dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
				Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
				Delta:  f.Delta,
			})
		}

		tuitionLabel := "Free / Grant (" + h.eng.FormatDisplayMoney(0, studyCC.Currency) + ")"
		switch {
		case quote.TotalLocal <= 0:
			if quote.MonthlyStipendLocal > 0 {
				tuitionLabel += fmt.Sprintf(" + %s/mo stipend", h.eng.FormatDisplayMoney(quote.MonthlyStipendLocal, studyCC.Currency))
			}
		case payMode == modern.EduPayICLLoan:
			tuitionLabel = fmt.Sprintf("Income-Contingent Loan %s (%.0f%% above threshold)",
				h.eng.FormatDisplayMoney(quote.TotalLocal, studyCC.Currency), profile.ICLRepaymentRate*100)
		case payMode == modern.EduPayParentsFull:
			tuitionLabel = fmt.Sprintf("Parents 100%% (%s)", h.eng.FormatDisplayMoney(parentShare, studyCC.Currency))
		case payMode == modern.EduPayParentsCopay:
			if studentUseLoan {
				pmt := modern.ComputeMonthlyLoanPayment(studentShare, loanRate, 120)
				tuitionLabel = fmt.Sprintf("Parents %s + Loan %s (%s/mo)",
					h.eng.FormatDisplayMoney(parentShare, studyCC.Currency),
					h.eng.FormatDisplayMoney(studentShare, studyCC.Currency),
					h.eng.FormatDisplayMoney(pmt, studyCC.Currency))
			} else {
				tuitionLabel = fmt.Sprintf("Parents %s + Cash %s",
					h.eng.FormatDisplayMoney(parentShare, studyCC.Currency),
					h.eng.FormatDisplayMoney(studentShare, studyCC.Currency))
			}
		case studentUseLoan:
			pmt := modern.ComputeMonthlyLoanPayment(studentShare, loanRate, 120)
			tuitionLabel = fmt.Sprintf("Student Loan %s (%s/mo after grad)",
				h.eng.FormatDisplayMoney(studentShare, studyCC.Currency),
				h.eng.FormatDisplayMoney(pmt, studyCC.Currency))
		default:
			tuitionLabel = "-" + h.eng.FormatDisplayMoney(quote.TotalLocal, studyCC.Currency)
			if quote.EffectiveDiscountPct > 0 {
				tuitionLabel += fmt.Sprintf(" (-%d%% aid)", int(math.Round(quote.EffectiveDiscountPct*100)))
			}
		}
		degFullKey, _ := modern.DegreeLocaleKeys(studyCC.ISO3, spec.Tier, majorID)
		degName := h.eng.RenderTextRef("en", kernel.NewTextRef(degFullKey, nil))
		if hasFac {
			degName += " · " + h.eng.RenderTextRef("en", kernel.NewTextRef(fac.ShortKey, nil))
		}
		stressBefore := actor.BaseStats["core:stat:stress"]
		gDeltas := []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", stressBefore),
			After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+3, 0, 100)),
			Delta:  "+3",
		}}
		if visaFeeLocal > 0 {
			gDeltas = append(gDeltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.visa_fee", nil),
				Before: h.eng.FormatDisplayMoney(visaFeeLocal, studyCC.Currency),
				After:  h.eng.FormatDisplayMoney(0, studyCC.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(visaFeeLocal, studyCC.Currency),
			})
		}
		if subsistenceLocal > 0 {
			gDeltas = append(gDeltas, PlanDelta{
				Label:  kernel.NewTextRef("modern.delta.subsistence_proof", nil),
				Before: "-",
				After:  h.eng.FormatDisplayMoney(subsistenceLocal, studyCC.Currency),
				Delta:  "Proof >= " + h.eng.FormatDisplayMoney(subsistenceLocal, studyCC.Currency),
			})
		}
		return ActionPlan{
			CommandType:      CmdEnrollEducation,
			GuaranteedDeltas: gDeltas,
			Odds: &wire.OddsBreakdownDTO{
				BaseRate:      odds.BaseRate,
				Factors:       dtoFactors,
				FinalOdds:     odds.FinalOdds,
				Deterministic: false,
			},
			OnSuccess: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  fmt.Sprintf("%s (%s)", degName, FormatHumanDuration(durMo, "en")),
				Delta:  tuitionLabel,
			}},
			OnFailure: []PlanDelta{{
				Label:  kernel.NewTextRef("modern.delta.degree", nil),
				Before: "-",
				After:  "Not admitted",
				Delta:  "Tuition refunded (try again next cycle)",
			}},
			InternalData: enrollEducationPlan{
				ActorID:             actor.ID,
				Kind:                p.Kind,
				DegreeTier:          spec.Tier,
				MajorID:             majorID,
				SpecializationID:    specID,
				MinorMajorID:        minorID,
				InstitutionTier:     uniOpt.Tier,
				SeatTrack:           uniOpt.Seat,
				PaymentMode:         payMode,
				CountryISO3:         studyCC.ISO3,
				CityID:              studyCityID,
				IsAbroad:            isAbroad,
				NeedsPromote:        needsPromote,
				NeedsStudentVisa:    needsStudentVisa,
				AccompanyFamily:     p.AccompanyFamily,
				FromCurrency:        cc.Currency,
				VisaFeeLocal:        visaFeeLocal,
				SubsistenceLocal:    subsistenceLocal,
				DurationMo:          durMo,
				TotalLocal:          quote.TotalLocal,
				TuitionLocal:        quote.TuitionTotalLocal,
				AdminFeeLocal:       quote.AdminTotalLocal,
				MonthlyStipendLocal: quote.MonthlyStipendLocal,
				ParentShare:         parentShare,
				StudentShare:        studentShare,
				ParentIDs:           parentIDs,
				ParentShares:        parentShares,
				TreasuryID:          studyCC.TreasuryID,
				HomeTreasuryID:      cc.TreasuryID,
				UsedVoucher:         usedVoucher,
				ConsumedLetterID: func() string {
					if recLtr != nil {
						return recLtr.ID
					}
					return ""
				}(),
				UseLoan:           studentUseLoan,
				LoanAnnualRate:    loanRate,
				ICLThresholdLocal: iclThresholdLocal,
				ICLRepaymentRate:  profile.ICLRepaymentRate,
				ICLWriteOffMonths: profile.ICLWriteOffMonths,
				Currency:          studyCC.Currency,
				HHPoolID:          studyCC.HouseholdPoolID,
				DepthUSD:          studyCity.MonthlyDepthUSD,
				FinalOdds:         odds.FinalOdds,
				Deterministic:     false,
				StudyMode:         studyMode,
				ThesisTopic:       strings.TrimSpace(p.ThesisTopic),
				UsedCreditFaculty: usedCreditFac,
			},
		}, nil

	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown enroll_education kind %q", ErrInvalidCommand, p.Kind)
	}
}

func (h *enrollEducationHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enrollEducationPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enroll_education plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	switch p.Kind {
	case "night_school":
		pc.SchoolStatus = modern.SchoolStatusNightSchool
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.night_school_enrolled", nil), nil)
		return nil

	case "secondary_track":
		pc.SecondaryTrack = p.Track
		switch p.Track {
		case modern.TrackAthletics:
			actor.BaseStats["core:stat:health"] = clampFloat(actor.BaseStats["core:stat:health"]+2, 0, 100)
		case modern.TrackTrades:
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+2, -100, 100)
		default:
			actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.secondary_track_set", map[string]kernel.ParamValue{
			"Track": kernel.RefParam(kernel.NewTextRef("modern.track."+p.Track, nil)),
		}), nil)
		return nil

	case "degree":
		if p.ConsumedLetterID != "" {
			if socEdu, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial); hasSoc && len(socEdu.ActiveLetters) > 0 {
				kept := socEdu.ActiveLetters[:0]
				for _, ltr := range socEdu.ActiveLetters {
					if ltr.ID != p.ConsumedLetterID {
						kept = append(kept, ltr)
					}
				}
				socEdu.ActiveLetters = kept
				_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, socEdu)
			}
		}
		actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)
		degFullKey, _ := modern.DegreeLocaleKeys(p.CountryISO3, p.DegreeTier, p.MajorID)
		if ws.RNG.Float64() >= p.FinalOdds {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_rejected", map[string]kernel.ParamValue{
				"Degree": kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
			}), nil)
			return nil
		}
		targetCityID := p.CityID
		targetCountryID := pc.ResidenceCountryID
		treasuryID := p.TreasuryID
		hhPoolID := p.HHPoolID
		if p.IsAbroad {
			if p.NeedsPromote {
				if _, err := h.eng.PromoteCountryToActive(p.CountryISO3); err != nil {
					return err
				}
			}
			if tgt, okT := h.eng.resolveTargetCountrySnapshot(ws, p.CountryISO3); okT && tgt.CountryID != 0 {
				targetCountryID = tgt.CountryID
				if tgt.CapitalCityID != 0 {
					targetCityID = tgt.CapitalCityID
				}
				treasuryID = tgt.TreasuryID
				hhPoolID = tgt.HouseholdPoolID
			}
		}
		if p.VisaFeeLocal > 0 && treasuryID != 0 {
			if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, treasuryID, p.Currency, p.FromCurrency, p.VisaFeeLocal, maxAmount(p.DepthUSD, 1_000_000_000), "edu:student_visa_fee"); err != nil {
				return err
			}
		}
		if p.TotalLocal > 0 && hhPoolID != 0 {
			depth := p.DepthUSD
			if depth <= 0 {
				depth = 1_000_000_000
			}
			// 1. Settle qualifying parent tuition share (redeeming domestic bonds up to 50% if asset-rich & cash-short).
			if p.ParentShare > 0 && len(p.ParentIDs) > 0 && len(p.ParentIDs) == len(p.ParentShares) {
				var totalPaidByParents kernel.Amount
				for i, pid := range p.ParentIDs {
					share := p.ParentShares[i]
					if share <= 0 {
						continue
					}
					if curCash := ws.Ledger.Balance(pid, p.FromCurrency); share > curCash && p.HomeTreasuryID != 0 {
						need := share - curCash
						for _, ow := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
							if need <= 0 {
								break
							}
							bEnt := ws.Entities.Get(ow.To)
							if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindItem {
								continue
							}
							bond, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](bEnt, ctx.Components, modern.CompBond)
							if !okB || bond.CountryID != pc.ResidenceCountryID || bond.Currency != p.FromCurrency || bond.Principal <= 0 {
								continue
							}
							take := bond.Principal / 2
							if take > need {
								take = need
							}
							if take <= 0 {
								continue
							}
							if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HomeTreasuryID, pid, p.FromCurrency, take, "bond:parent_tuition_redeem", true); err != nil {
								return err
							}
							oldPrincipal := bond.Principal
							bond.Principal -= take
							if bond.PurchaseCost > 0 && oldPrincipal > 0 {
								if nextCost, errC := kernel.MulDiv(bond.PurchaseCost, int64(bond.Principal), int64(oldPrincipal)); errC == nil {
									bond.PurchaseCost = nextCost
								}
							}
							_ = kernel.SetComponent(bEnt, ctx.Components, modern.CompBond, bond)
							need -= take
						}
					}
					// V32-SIM-17: Settle parental foreign tuition into host hhPoolID in study currency (p.Currency) via Auto-FX.
					payCcyAmt := share
					if p.Currency != p.FromCurrency {
						payCcyAmt = modern.ConvertCurrencyFX(ws, share, p.FromCurrency, p.Currency)
						if availCcy := maxAffordableInTargetCcy(ws, pid, p.Currency, payCcyAmt, 0); availCcy > 0 && payCcyAmt > availCcy {
							payCcyAmt = availCcy
						}
					}
					if payCcyAmt > 0 {
						if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, pid, hhPoolID, p.Currency, p.FromCurrency, payCcyAmt, depth, "edu:parent_tuition"); err != nil {
							return err
						}
					}
					totalPaidByParents += share
					if ids := ws.Graph.FindBetween(p.ActorID, pid, kernel.RelParent); len(ids) > 0 {
						if rel := ws.Graph.Get(ids[0]); rel != nil {
							rel.Strength = clampFloat(rel.Strength+3.0, 0, 100)
						}
					}
				}
				pc.ParentTuitionGrantsUsed++
				if totalPaidByParents > 0 {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.degree_parent_funded", map[string]kernel.ParamValue{
						"Degree": kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
						"Amount": kernel.MoneyValParam(totalPaidByParents, p.FromCurrency),
					}), nil)
				}
			}
			// 2. Settle student share (cash, deferred loan, or Income-Contingent Loan).
			if p.StudentShare > 0 {
				if p.UseLoan {
					if err := ws.Ledger.Transfer(ws.Clock.Tick, hhPoolID, p.ActorID, p.Currency, p.StudentShare, "edu:student_loan", true); err != nil {
						return err
					}
					if err := ws.Ledger.Transfer(ws.Clock.Tick, p.ActorID, hhPoolID, p.Currency, p.StudentShare, "edu:tuition", false); err != nil {
						return err
					}
					loan := modern.DeferredStudentLoan{
						Principal:  p.StudentShare,
						Currency:   p.Currency,
						AnnualRate: p.LoanAnnualRate,
						PayeeID:    hhPoolID,
						TermMonths: 120,
						DegreeTier: p.DegreeTier,
					}
					if p.PaymentMode == modern.EduPayICLLoan {
						profStudy := modern.CountryTuitionProfileFor(p.CountryISO3)
						loan.AnnualRate = profStudy.ICLRealInterestRate
						loan.TermMonths = p.ICLWriteOffMonths
						loan.IncomeContingent = true
						loan.RepaymentThresholdLocal = p.ICLThresholdLocal
						loan.RepaymentRate = p.ICLRepaymentRate
						loan.WriteOffMonths = p.ICLWriteOffMonths
					}
					pc.PendingStudentLoans = append(pc.PendingStudentLoans, loan)
				} else {
					if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, hhPoolID, p.Currency, p.FromCurrency, p.StudentShare, depth, "edu:tuition"); err != nil {
						return err
					}
				}
			}
		}
		if p.IsAbroad && targetCountryID != 0 && targetCityID != 0 {
			// V32-SIM-17: Clean up home lease, update HousingMode, sever incompatible domestic/onsite job, forfeit RSUs & decrement headcount.
			var oldLeaseID kernel.ContractID
			var leaseCloseNet kernel.Amount
			var fromHHPool kernel.EntityID
			if fromCEnt := ws.Entities.Get(pc.ResidenceCountryID); fromCEnt != nil {
				if fromCC, okFC, _ := kernel.GetComponent[modern.CountryComponent](fromCEnt, ctx.Components, modern.CompCountry); okFC {
					fromHHPool = fromCC.HouseholdPoolID
				}
			}
			if pc.PrimaryLeaseContractID != 0 {
				if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
					oldLeaseID = lc.ID
					var breakFee kernel.Amount
					if ws.Clock.Tick < pc.LeaseLockUntilTick {
						breakFee = lc.Amount * 2
					}
					leaseCloseNet = breakFee + lc.ArrearsAmount - pc.LeaseDepositHeld
				}
			}
			pc.ResidenceCountryID = targetCountryID
			pc.ResidenceCityID = targetCityID
			pc.ResidencyMonths = 0
			modern.RecordRecentMove(&pc, ws.Clock.Tick)
			cleanupActorCityRelocationHousingAndJob(ws, ctx.Components, h.eng, actor, &pc, targetCityID, targetCountryID, oldLeaseID, leaseCloseNet, fromHHPool, p.FromCurrency, maxAmount(p.DepthUSD, 1_000_000_000))
			if p.NeedsStudentVisa {
				var depIDs []kernel.EntityID
				if p.AccompanyFamily {
					depIDs = collectAccompanyingFamilyIDs(ws, ctx.Components, p.ActorID)
				}
				modern.UpsertVisaRecord(&pc, modern.VisaRecord{
					CountryISO3:   p.CountryISO3,
					CountryID:     targetCountryID,
					Kind:          modern.VisaStudent,
					DependentIDs:  depIDs,
					GrantedAtTick: ws.Clock.Tick,
					ExpiresAtTick: ws.Clock.Tick + kernel.Tick(p.DurationMo+2),
					WorkRight:     modern.WorkRightPartTime,
				})
			}
			if p.AccompanyFamily {
				moveAccompanyingFamily(ctx, p.ActorID, &pc, p.CountryISO3, targetCountryID, targetCityID)
			}
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.study_abroad_enrolled", map[string]kernel.ParamValue{
				"Degree":  kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
				"Country": kernel.EntityParam(targetCountryID),
			}), nil)
		}
		curDegs := pc.EffectiveEnrolledDegrees()
		curDegs = append(curDegs, modern.EnrolledDegree{
			Tier:             p.DegreeTier,
			MonthsLeft:       p.DurationMo,
			TotalMonths:      p.DurationMo,
			MajorID:          p.MajorID,
			SpecializationID: p.SpecializationID,
			MinorMajorID:     p.MinorMajorID,
			CountryISO3:      p.CountryISO3,
			InstitutionTier:  p.InstitutionTier,
			SeatTrack:        p.SeatTrack,
			StipendMonthly:   p.MonthlyStipendLocal,
			StudyMode:        p.StudyMode,
			ThesisTopic:      p.ThesisTopic,
		})
		pc.SyncEnrolledDegrees(curDegs)
		pc.SchoolStatus = modern.SchoolStatusCompleted
		pc.SecondaryCompleted = true
		pc.SecondaryEnrolled = false
		if p.UsedCreditFaculty != "" && pc.CompletedCreditsByFaculty != nil {
			delete(pc.CompletedCreditsByFaculty, p.UsedCreditFaculty)
		}
		if p.UsedVoucher {
			pc.ScholarshipVoucherPct = 0
			pc.ScholarshipVoucherExpires = 0
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		facKey := "modern.faculty." + p.MajorID
		specKey := ""
		if p.SpecializationID != "" {
			specKey = "modern.spec." + p.SpecializationID
		}
		if h.eng != nil && h.eng.Bundle != nil {
			if fac, ok := h.eng.Bundle.Faculties[p.MajorID]; ok {
				facKey = fac.NameKey
				for _, sp := range fac.Specializations {
					if sp.ID == p.SpecializationID {
						specKey = sp.NameKey
						break
					}
				}
			}
		}
		cityID := targetCityID
		if cityID == 0 {
			cityID = pc.ResidenceCityID
		}
		if specKey != "" {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.enrolled_university", map[string]kernel.ParamValue{
				"Degree":   kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
				"Faculty":  kernel.RefParam(kernel.NewTextRef(facKey, nil)),
				"Spec":     kernel.RefParam(kernel.NewTextRef(specKey, nil)),
				"City":     kernel.EntityParam(cityID),
				"Duration": kernel.RefParam(FormatHumanDurationRef(p.DurationMo)),
			}), nil)
		} else {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.enrolled_university_basic", map[string]kernel.ParamValue{
				"Degree":   kernel.RefParam(kernel.NewTextRef(degFullKey, nil)),
				"Faculty":  kernel.RefParam(kernel.NewTextRef(facKey, nil)),
				"City":     kernel.EntityParam(cityID),
				"Duration": kernel.RefParam(FormatHumanDurationRef(p.DurationMo)),
			}), nil)
		}
		return nil
	}
	return nil
}

func defaultSchoolKey(status string) string {
	if status == "" {
		return modern.SchoolStatusNotYet
	}
	return status
}

// --- 2. SetChildSchool (public | tutored | private schooling plan for a living minor child) ---

type SetChildSchoolPayload struct {
	ChildID kernel.EntityID `json:"child_id"`
	Plan    string          `json:"plan"` // "public", "tutored", "private"
}

type setChildSchoolPlan struct {
	ActorID     kernel.EntityID
	ChildID     kernel.EntityID
	Plan        string
	MonthlyCost kernel.Amount
	Currency    kernel.ResourceID
	HHPoolID    kernel.EntityID
	RemainingMo int
}

type setChildSchoolHandler struct{ eng *Engine }

func (h *setChildSchoolHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetChildSchoolPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if !modern.IsValidChildSchoolPlan(p.Plan) {
		return ActionPlan{}, fmt.Errorf("%w: unknown child school plan %q", ErrInvalidCommand, p.Plan)
	}
	actor, _, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if len(state.Graph.FindBetween(actor.ID, p.ChildID, kernel.RelChild)) == 0 {
		return ActionPlan{}, fmt.Errorf("%w: entity %d is not a child of active character", ErrInvalidCommand, p.ChildID)
	}
	childEnt := state.Entities.Get(p.ChildID)
	if childEnt == nil || !childEnt.Alive {
		return ActionPlan{}, fmt.Errorf("%w: child %d not alive", ErrInvalidCommand, p.ChildID)
	}
	cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](childEnt, h.eng.Components, modern.CompPerson)
	if !ok || cpc.AgeYears >= 18 {
		return ActionPlan{}, fmt.Errorf("%w: child school plan applies to minor children (< 18)", ErrInvalidCommand)
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costMult := modern.ChildSchoolPlanCostMult(p.Plan)
	monthlyCost := kernel.Amount(0)
	if costMult > 0 {
		monthlyCost, _ = kernel.MulDiv(scaledWage, int64(math.Round(costMult*10_000)), 10_000)
		if monthlyCost < 100 {
			monthlyCost = 100
		}
	}
	remMo := (18 - cpc.AgeYears) * 12
	if remMo < 12 {
		remMo = 12
	}
	prevPlan := cpc.ChildSchoolPlan
	if prevPlan == "" {
		prevPlan = modern.ChildSchoolPublic
	}
	costStr := "Free"
	if monthlyCost > 0 {
		costStr = "-" + h.eng.FormatDisplayMoney(monthlyCost, cc.Currency) + "/mo"
	}
	beforeRef := kernel.NewTextRef("modern.child_school."+prevPlan, nil)
	afterRef := kernel.NewTextRef("modern.child_school."+p.Plan, nil)
	return ActionPlan{
		CommandType: CmdSetChildSchool,
		GuaranteedDeltas: []PlanDelta{{
			Label:     kernel.NewTextRef("modern.delta.school", nil),
			Before:    h.eng.RenderTextRef("en", beforeRef),
			After:     h.eng.RenderTextRef("en", afterRef),
			Delta:     costStr,
			BeforeRef: &beforeRef,
			AfterRef:  &afterRef,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: setChildSchoolPlan{
			ActorID:     actor.ID,
			ChildID:     p.ChildID,
			Plan:        p.Plan,
			MonthlyCost: monthlyCost,
			Currency:    cc.Currency,
			HHPoolID:    cc.HouseholdPoolID,
			RemainingMo: remMo,
		},
	}, nil
}

func (*setChildSchoolHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setChildSchoolPlan)
	if !ok {
		return fmt.Errorf("%w: invalid set_child_school plan", ErrInvalidCommand)
	}
	ws := ctx.State
	childEnt := ws.Entities.Get(p.ChildID)
	cpc, _, _ := kernel.GetComponent[modern.PersonComponent](childEnt, ctx.Components, modern.CompPerson)
	cpc.ChildSchoolPlan = p.Plan
	if err := kernel.SetComponent(childEnt, ctx.Components, modern.CompPerson, cpc); err != nil {
		return err
	}

	// Replace any existing child_school tuition contract for this child cleanly.
	contractKind := fmt.Sprintf("child_school:%d", p.ChildID)
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == p.ActorID && c.Kind == contractKind {
			c.Active = false
		}
	}
	ws.Contracts.RebuildIndexes()
	if p.MonthlyCost > 0 && p.HHPoolID != 0 {
		ws.Contracts.Add(kernel.Contract{
			Kind:      contractKind,
			Direction: kernel.DirectionOutflow,
			Priority:  kernel.PriorityDiscretionary,
			Payer:     p.ActorID,
			Payee:     p.HHPoolID,
			Resource:  p.Currency,
			Amount:    p.MonthlyCost,
			OnDefault: kernel.DefaultCancel,
			CreatedAt: ws.Clock.Tick,
			ExpiresAt: ws.Clock.Tick + kernel.Tick(p.RemainingMo),
			Active:    true,
		})
	}
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.child_school_plan", map[string]kernel.ParamValue{
		"Child": kernel.EntityParam(p.ChildID),
		"Plan":  kernel.RefParam(kernel.NewTextRef("modern.child_school."+p.Plan, nil)),
	}), nil)
	return nil
}

// --- 3. RunCampaign (Job Hunt or Venture Pitch -> 3 tiered Likely / Stretch / Dream Opportunities) ---

type RunCampaignPayload struct {
	Kind string `json:"kind"` // "job_hunt" or "venture_pitch"
}

type runCampaignPlan struct {
	ActorID    kernel.EntityID
	CityID     kernel.EntityID
	Kind       string
	Currency   kernel.ResourceID
	HHPoolID   kernel.EntityID
	CostLocal  kernel.Amount
	DepthUSD   kernel.Amount
	ScaledWage kernel.Amount
}

const CampaignCooldownTicks kernel.Tick = 6

type runCampaignHandler struct{ eng *Engine }

func (h *runCampaignHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RunCampaignPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Kind != "job_hunt" && p.Kind != "venture_pitch" {
		return ActionPlan{}, fmt.Errorf("%w: unknown campaign kind %q", ErrInvalidCommand, p.Kind)
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "campaigns require age 18+"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "cannot run campaigns while incarcerated"}
	}
	if modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if pc.Retired {
		return ActionPlan{}, fmt.Errorf("%w: retired character cannot launch career or venture campaigns", ErrInvalidCommand)
	}
	if state.Clock.Tick < pc.CampaignCooldownUntil {
		rem := int(pc.CampaignCooldownUntil - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         fmt.Sprintf("campaign cooldown active (%d months left)", rem),
		}
	}
	if p.Kind == "venture_pitch" && state.Clock.Tick < pc.BankruptUntilTick {
		return ActionPlan{}, fmt.Errorf("%w: venture campaigns unavailable during bankruptcy", ErrInvalidCommand)
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	costLocal := kernel.Amount(0)
	if p.Kind == "venture_pitch" {
		costLocal, _ = kernel.MulDiv(scaledWage, 10, 100)
		if costLocal < 100 {
			costLocal = 100
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, costLocal) {
			return ActionPlan{}, fmt.Errorf("%w: insufficient funds for venture pitch campaign", ErrInvalidCommand)
		}
	}

	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdRunCampaign,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+5, 0, 100)),
				Delta:  "+5",
			},
			{
				Label:    kernel.NewTextRef("modern.delta.campaign", nil),
				Before:   fmt.Sprintf("%d", len(state.Opportunities)),
				After:    "3",
				Delta:    "Likely / Stretch / Dream",
				DeltaRef: textRefPtr("modern.campaign.tier_triad", nil),
			},
		},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: runCampaignPlan{
			ActorID:    actor.ID,
			CityID:     pc.ResidenceCityID,
			Kind:       p.Kind,
			Currency:   cc.Currency,
			HHPoolID:   cc.HouseholdPoolID,
			CostLocal:  costLocal,
			DepthUSD:   city.MonthlyDepthUSD,
			ScaledWage: scaledWage,
		},
	}, nil
}

func (h *runCampaignHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(runCampaignPlan)
	if !ok {
		return fmt.Errorf("%w: invalid run_campaign plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)

	if p.CostLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.CostLocal, depth, "campaign:outreach"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)

	// Keep pinned opportunities while replacing unpinned slots with fresh Likely / Stretch / Dream leads.
	var pinned []kernel.Opportunity
	for _, o := range ws.Opportunities {
		if o.Pinned {
			pinned = append(pinned, o)
		}
	}

	pc.CampaignCooldownUntil = ws.Clock.Tick + CampaignCooldownTicks
	params := map[string]kernel.ParamValue{"City": kernel.EntityParam(p.CityID)}
	expiry := ws.Clock.Tick + 5
	var generated []kernel.Opportunity
	if p.Kind == "job_hunt" {
		edu := actor.BaseStats["core:stat:education"]
		activeCar, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		currentRung := 0
		if hasCar && activeCar.EmployerID != 0 {
			currentRung = activeCar.Rung
		}
		// Refresh active Job Search Board with freshly discovered ISCED/major/license/experience-filtered vacancies & turn on JobSearchActive!
		pc.JobSearchActive = true
		pc.NotSeekingJob = false
		h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search")
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)

		likelyRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierLikely, int(ws.Clock.Tick))
		stretchRole := modern.PickRoleForProgression(edu, pc.Degrees, currentRung, modern.OppTierStretch, int(ws.Clock.Tick)+1)
		// QA-22: Exclude the actor's currently held exact role and already-pending opportunity roles.
		pendingRoles := make(map[string]bool, len(ws.Opportunities)+2)
		for _, opp := range ws.Opportunities {
			if opp.CareerDefID != "" {
				pendingRoles[opp.CareerDefID] = true
			}
		}
		heldRole := ""
		if hasCar && activeCar.EmployerID != 0 {
			heldRole = activeCar.CareerDefID
		}
		var availBoard []string
		for _, defID := range pc.JobBoardDefIDs {
			if defID == "" || defID == heldRole || pendingRoles[defID] {
				continue
			}
			availBoard = append(availBoard, defID)
		}
		if len(availBoard) >= 2 {
			likelyRole = availBoard[0]
			stretchIdx := min(3, len(availBoard)-1)
			stretchRole = availBoard[stretchIdx]
			if stretchRole == likelyRole && len(availBoard) > 1 {
				stretchRole = availBoard[1]
			}
		} else if len(availBoard) == 1 {
			likelyRole = availBoard[0]
			if stretchRole == heldRole || stretchRole == likelyRole || pendingRoles[stretchRole] {
				stretchRole = ""
			}
		} else {
			if likelyRole == heldRole || pendingRoles[likelyRole] {
				likelyRole = ""
			}
			if stretchRole == heldRole || stretchRole == likelyRole || pendingRoles[stretchRole] {
				stretchRole = ""
			}
		}
		likelyParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+likelyRole, nil)),
		}
		stretchParams := map[string]kernel.ParamValue{
			"City": kernel.EntityParam(p.CityID),
			"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+stretchRole, nil)),
		}

		enrolledUni := pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0
		dreamKind := "job_offer"
		dreamCat := modern.OppCatCareer
		dreamTarget := p.CityID
		dreamRes := p.Currency
		dreamParams := params
		dreamCareerDef := ""
		foreignCityID, foreignCountryID, hasForeign := modern.PickForeignExpatCity(ws, ctx.Components, pc.ResidenceCountryID, ws.RNG)
		if hasCar && activeCar.EmployerID != 0 {
			if empEnt := ws.Entities.Get(activeCar.EmployerID); empEnt != nil {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](empEnt, ctx.Components, modern.CompFirm); hasF && fc.MNCGroupID != "" && len(fc.MNCFootprintISO3s) > 0 {
					var mncPool [][2]kernel.EntityID
					for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
						cEnt := ws.Entities.Get(cid)
						if cEnt == nil || !cEnt.Alive {
							continue
						}
						if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC && ci.CountryID != 0 && ci.CountryID != pc.ResidenceCountryID {
							cISO := resolveCountryISO3(ws, ctx.Components, ci.CountryID)
							for _, fp := range fc.MNCFootprintISO3s {
								if strings.EqualFold(fp, cISO) {
									mncPool = append(mncPool, [2]kernel.EntityID{cid, ci.CountryID})
									break
								}
							}
						}
					}
					if len(mncPool) > 0 {
						picked := mncPool[ws.RNG.IntN(len(mncPool))]
						foreignCityID, foreignCountryID, hasForeign = picked[0], picked[1], true
					}
				}
			}
		}
		canExpat := hasForeign && hasCar && activeCar.EmployerID != 0 && activeCar.Rung >= 2 &&
			!enrolledUni && pc.AgeYears >= 23 && pc.AgeYears <= 60 &&
			pc.ExpatCooldownUntil <= ws.Clock.Tick &&
			(modern.HasTrait(pc.Traits, "gregarious") || modern.HasTrait(pc.CongenitalTraits, modern.CongCharming) || edu >= 65)
		canAcademic := edu >= 60 || len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0 || pc.PublicationsCount > 0
		switch {
		case canExpat:
			dreamKind = "expat_posting"
			dreamCat = modern.OppCatLife
			dreamTarget = foreignCityID
			dreamParams = map[string]kernel.ParamValue{"City": kernel.EntityParam(foreignCityID)}
			if fcEnt := ws.Entities.Get(foreignCountryID); fcEnt != nil {
				if fCC, okFCC, _ := kernel.GetComponent[modern.CountryComponent](fcEnt, ctx.Components, modern.CompCountry); okFCC && fCC.Currency != "" {
					dreamRes = fCC.Currency
				}
			}
		case canAcademic:
			dreamKind = "research_fellowship"
			dreamCat = modern.OppCatCareer
		default:
			if len(availBoard) >= 3 && availBoard[2] != likelyRole && availBoard[2] != stretchRole {
				dreamCareerDef = availBoard[2]
				dreamParams = map[string]kernel.ParamValue{
					"City": kernel.EntityParam(p.CityID),
					"Role": kernel.RefParam(kernel.NewTextRef("modern.career."+dreamCareerDef, nil)),
				}
			} else if stretchRole != "" && stretchRole != likelyRole {
				dreamCareerDef = stretchRole
				dreamParams = stretchParams
			}
		}
		generated = nil
		if likelyRole != "" {
			generated = append(generated, kernel.Opportunity{
				ID:          fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:        "job_offer",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierLikely,
				CareerDefID: likelyRole,
				Title:       kernel.NewTextRef("modern.opp.job_offer.title", likelyParams),
				Detail:      kernel.NewTextRef("modern.opp.job_offer.detail", likelyParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			})
		}
		if stretchRole != "" && stretchRole != likelyRole {
			generated = append(generated, kernel.Opportunity{
				ID:          fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:        "headhunter_pitch",
				Category:    modern.OppCatCareer,
				Tier:        modern.OppTierStretch,
				CareerDefID: stretchRole,
				Title:       kernel.NewTextRef("modern.opp.headhunter_pitch.title", stretchParams),
				Detail:      kernel.NewTextRef("modern.opp.headhunter_pitch.detail", stretchParams),
				TargetID:    p.CityID,
				Resource:    p.Currency,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			})
		}
		if dreamKind != "job_offer" || (dreamCareerDef != "" && dreamCareerDef != likelyRole && dreamCareerDef != stretchRole) {
			generated = append(generated, kernel.Opportunity{
				ID:          fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:        dreamKind,
				Category:    dreamCat,
				Tier:        modern.OppTierDream,
				CareerDefID: dreamCareerDef,
				Title:       kernel.NewTextRef("modern.opp."+dreamKind+".title", dreamParams),
				Detail:      kernel.NewTextRef("modern.opp."+dreamKind+".detail", dreamParams),
				TargetID:    dreamTarget,
				Resource:    dreamRes,
				Price:       0,
				CreatedAt:   ws.Clock.Tick,
				ExpiresAt:   expiry,
			})
		}
	} else {
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		edu := actor.BaseStats["core:stat:education"]
		rep := actor.BaseStats["core:stat:reputation"]
		cash := ws.Ledger.Balance(p.ActorID, p.Currency)
		microPrice, _ := kernel.MulDiv(p.ScaledWage, 20, 100)
		if microPrice > cash {
			microPrice = 0
		}
		coPrice, _ := kernel.MulDiv(p.ScaledWage, 75, 100)
		franPrice, _ := kernel.MulDiv(p.ScaledWage, 350, 100)

		stretchKind := "cofounder_pitch"
		stretchCat := modern.OppCatBusiness
		stretchPrice := coPrice
		if (edu < 40 && rep < 5) || cash < coPrice {
			stretchKind = "micro_venture"
			stretchPrice = microPrice
		}
		dreamKind := "franchise_buyout"
		dreamCat := modern.OppCatBusiness
		dreamPrice := franPrice
		if pc.AgeYears < 24 || cash < franPrice {
			dreamKind = "cofounder_pitch"
			dreamPrice = coPrice
			if (edu < 40 && rep < 5) || cash < coPrice {
				dreamKind = "cultural_exchange"
				dreamCat = modern.OppCatLife
				dreamPrice = 0
			}
		}
		generated = []kernel.Opportunity{
			{
				ID:        fmt.Sprintf("camp_%d_likely", ws.Clock.Tick),
				Kind:      "micro_venture",
				Category:  modern.OppCatBusiness,
				Tier:      modern.OppTierLikely,
				Title:     kernel.NewTextRef("modern.opp.micro_venture.title", params),
				Detail:    kernel.NewTextRef("modern.opp.micro_venture.detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     microPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_stretch", ws.Clock.Tick),
				Kind:      stretchKind,
				Category:  stretchCat,
				Tier:      modern.OppTierStretch,
				Title:     kernel.NewTextRef("modern.opp."+stretchKind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+stretchKind+".detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     stretchPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
			{
				ID:        fmt.Sprintf("camp_%d_dream", ws.Clock.Tick),
				Kind:      dreamKind,
				Category:  dreamCat,
				Tier:      modern.OppTierDream,
				Title:     kernel.NewTextRef("modern.opp."+dreamKind+".title", params),
				Detail:    kernel.NewTextRef("modern.opp."+dreamKind+".detail", params),
				TargetID:  p.CityID,
				Resource:  p.Currency,
				Price:     dreamPrice,
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: expiry,
			},
		}
	}

	ws.Opportunities = append(pinned, generated...)
	if len(ws.Opportunities) > 4 {
		ws.Opportunities = ws.Opportunities[:4]
	}
	campRef := kernel.NewTextRef("modern.campaign.job_hunt", nil)
	if p.Kind == "venture_pitch" {
		campRef = kernel.NewTextRef("modern.campaign.venture_pitch", nil)
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.campaign_launched", map[string]kernel.ParamValue{
		"Campaign": kernel.RefParam(campRef),
	}), nil)
	return nil
}

// --- 4. ToggleJobSearch (v0.8.0 Active Job-Search Toggle & Target Branch/Track Filter) ---

type ToggleJobSearchPayload struct {
	Active        bool   `json:"active"`
	NotSeekingJob *bool  `json:"not_seeking_job,omitempty"`
	TargetTrack   string `json:"target_track,omitempty"`
	TargetBranch  string `json:"target_branch,omitempty"` // "", "ic", "management"
	RemotePref    string `json:"remote_pref,omitempty"`
}

type toggleJobSearchPlan struct {
	ActorID       kernel.EntityID
	Active        bool
	NotSeekingJob bool
	TargetTrack   string
	TargetBranch  string
	RemotePref    string
}

type toggleJobSearchHandler struct{ eng *Engine }

func (h *toggleJobSearchHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleJobSearchPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: 18, Detail: "job search requires age 18+"}
	}
	if modern.IsInCustody(pc) {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeIncarcerated, Status: wire.ActionStatusBlocked, Detail: "cannot search for jobs while incarcerated"}
	}
	if p.Active && modern.IsInFullTimeConscription(pc.Conscription) {
		return ActionPlan{}, &ActionBlockedError{
			Code:   "modern.err.cmd.unavailable_custody_conscription",
			Status: wire.ActionStatusBlocked,
			Detail: "unavailable during incarceration or conscription",
		}
	}
	if p.Active && pc.Retired {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "cannot search for jobs while retired",
		}
	}
	if p.TargetBranch != "" && p.TargetBranch != modern.BranchIC && p.TargetBranch != modern.BranchManagement {
		return ActionPlan{}, fmt.Errorf("%w: invalid target_branch %q", ErrInvalidCommand, p.TargetBranch)
	}
	employed := false
	if car, has, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); has && car.EmployerID != 0 {
		employed = true
	}
	nextActive := p.Active
	nextNotSeeking := false
	if !nextActive && p.NotSeekingJob != nil {
		nextNotSeeking = *p.NotSeekingJob
	}
	bwDelta := "+8 Load/mo"
	if employed {
		bwDelta = "+12 Load/mo"
	}
	before := "Off"
	if pc.JobSearchActive {
		before = "Active"
	} else if pc.NotSeekingJob {
		before = "Not Looking"
	}
	after := "Off"
	delta := "0 Load"
	if nextActive {
		after = "Active"
		delta = bwDelta
	} else if nextNotSeeking {
		after = "Not Looking"
		delta = "0 Load (offers muted)"
	}
	return ActionPlan{
		CommandType: CmdToggleJobSearch,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.job_search", nil),
			Before: before,
			After:  after,
			Delta:  delta,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleJobSearchPlan{
			ActorID:       actor.ID,
			Active:        nextActive,
			NotSeekingJob: nextNotSeeking,
			TargetTrack:   p.TargetTrack,
			TargetBranch:  p.TargetBranch,
			RemotePref:    p.RemotePref,
		},
	}, nil
}

func (h *toggleJobSearchHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleJobSearchPlan)
	if !ok {
		return fmt.Errorf("%w: invalid toggle_job_search plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	wasActive := pc.JobSearchActive
	filterChanged := pc.JobSearchTargetTrack != p.TargetTrack || pc.JobSearchTargetBranch != p.TargetBranch || pc.JobSearchRemotePref != p.RemotePref
	pc.JobSearchActive = p.Active
	pc.NotSeekingJob = p.NotSeekingJob
	pc.JobSearchTargetTrack = p.TargetTrack
	pc.JobSearchTargetBranch = p.TargetBranch
	pc.JobSearchRemotePref = p.RemotePref
	if !p.Active {
		pc.JobSearchMonthsActive = 0
		if wasActive || p.NotSeekingJob {
			// Stopping an active search or opting out clears stale board listings.
			pc.JobBoardDefIDs = nil
		} else if filterChanged {
			// Browsing track/branch filters while inactive refreshes the filtered preview board.
			activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
			h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search_filter")
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		if p.NotSeekingJob {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_opt_out", nil), nil)
		} else {
			ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_off", nil), nil)
		}
		return nil
	}
	// Turning active job search ON immediately clears NotSeekingJob and refreshes the filtered vacancy board!
	activeCar, _, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
	h.eng.refreshJobBoard(ws, actor, &pc, activeCar, "job_search_toggle")
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.job_search_on", nil), nil)
	return nil
}

func computeStudyParityAndLang(state *kernel.WorldState, pc modern.PersonComponent, citISO, studyISO string, profile modern.CountryTuitionProfile, isAbroad bool) (sameBlocParity, hasLocalLangB2 bool) {
	if !isAbroad {
		sameBlocParity = true
	} else {
		av := modern.FindActiveVisa(pc.ActiveVisas, studyISO, state.Clock.Tick)
		hasPR := av != nil && av.Kind == modern.VisaPermanentRes
		cits := modern.EffectiveCitizenships(pc, citISO)
		sameBlocParity = modern.SameTuitionParity(studyISO, profile, cits, hasPR)
	}
	_, hostScore := modern.HostLanguageFluency(pc.LanguageFluencies, studyISO)
	hasLocalLangB2 = hostScore >= 60.0
	return sameBlocParity, hasLocalLangB2
}

func applyCivicEduFundingMult(quote *modern.TuitionQuote, studyCC modern.CountryComponent, seat modern.SeatTrack) {
	if quote == nil {
		return
	}
	if studyCC.EducationFundingMult > 0 && math.Abs(studyCC.EducationFundingMult-1.0) > 1e-6 &&
		quote.TuitionTotalLocal > 0 && seat != modern.SeatPrivateStandard && seat != modern.SeatElitePrivate {
		fundMult := clampFloat(studyCC.EducationFundingMult, 0.75, 1.30)
		quote.TuitionAnnualLocal = kernel.Amount(math.Round(float64(quote.TuitionAnnualLocal) / fundMult))
		quote.TuitionTotalLocal = kernel.Amount(math.Round(float64(quote.TuitionTotalLocal) / fundMult))
		quote.TotalLocal = quote.TuitionTotalLocal + quote.AdminTotalLocal
	}
}

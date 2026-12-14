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
)

// Canonical v0.17.2 civic office & electoral politics two-phase commands.
const (
	CmdDeclareCandidacy           = "declare_candidacy"
	CmdApplyCivicAppointment      = "apply_civic_appointment"
	CmdCampaignAction             = "campaign_action"
	CmdEnactCivicPolicy           = "enact_civic_policy"
	CmdAcceptIllicitCampaignFunds = "accept_illicit_campaign_funds"
	CmdResignCivicOffice          = "resign_civic_office"
)

// DeclareCandidacyPayload launches an electoral campaign for R1..R4 or an MDP opposition run.
type DeclareCandidacyPayload struct {
	TargetRung    int           `json:"target_rung"`
	SelfFundLocal kernel.Amount `json:"self_fund_local,omitempty"`
	Opposition    bool          `json:"opposition,omitempty"`
}

// ApplyCivicAppointmentPayload applies for an appointive/bureaucratic office in OPB, MDP, or MJA countries.
type ApplyCivicAppointmentPayload struct {
	TargetRung int `json:"target_rung"`
}

// CampaignActionPayload executes an active campaign or cadre advancement operation.
type CampaignActionPayload struct {
	Kind string `json:"kind"` // fundraise, media_blitz, town_hall, policy_brief, patronage_networking
}

// EnactCivicPolicyPayload enacts or sponsors a city/parliamentary/national executive policy lever.
type EnactCivicPolicyPayload struct {
	PolicyID string `json:"policy_id"`
}

// AcceptIllicitCampaignFundsPayload accepts covert syndicate campaign financing or personal kickbacks.
type AcceptIllicitCampaignFundsPayload struct {
	DirectKickback bool `json:"direct_kickback,omitempty"`
}

// ResignCivicOfficePayload cleanly steps down from active civic office or withdraws a candidacy.
type ResignCivicOfficePayload struct{}

func (e *Engine) registerCivicCommands() {
	e.RegisterCommand(CmdDeclareCandidacy, &declareCandidacyHandler{eng: e})
	e.RegisterCommand(CmdApplyCivicAppointment, &applyCivicAppointmentHandler{eng: e})
	e.RegisterCommand(CmdCampaignAction, &campaignActionHandler{eng: e})
	e.RegisterCommand(CmdEnactCivicPolicy, &enactCivicPolicyHandler{eng: e})
	e.RegisterCommand(CmdAcceptIllicitCampaignFunds, &acceptIllicitCampaignFundsHandler{eng: e})
	e.RegisterCommand(CmdResignCivicOffice, &resignCivicOfficeHandler{eng: e})
}

func actorHasCitizenshipIn(pc modern.PersonComponent, countryID kernel.EntityID, iso3 string) bool {
	if countryID != 0 && pc.CitizenshipCountryID == countryID {
		return true
	}
	if iso3 != "" && slices.Contains(pc.CitizenshipISO3s, iso3) {
		return true
	}
	return false
}

func actorCivicQualifications(ws *kernel.WorldState, reg *kernel.ComponentRegistry, actorID kernel.EntityID, pc modern.PersonComponent) (hasPolicyOrLaw, hasAnyDeg bool, clout float64) {
	hasAnyDeg = len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0
	for _, ed := range pc.EarnedDegrees {
		if ed.MajorID == "public_policy_diplomacy" || ed.MajorID == "law_jurisprudence" {
			hasPolicyOrLaw = true
			break
		}
	}
	if ws != nil && ws.Graph != nil && actorID != 0 {
		for _, k := range []string{kernel.RelMentor, kernel.RelFriend, kernel.RelColleague} {
			for _, e := range ws.Graph.Outgoing(actorID, k) {
				if e.Strength >= 60 {
					clout += 0.08
				}
			}
		}
		for _, oe := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			fEnt := ws.Entities.Get(oe.To)
			if fEnt != nil && fEnt.Alive {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, reg, modern.CompFirm); okF && fc.PlayerOwned {
					clout += 0.10
				}
			}
		}
	}
	if clout > 0.65 {
		clout = 0.65
	}
	return hasPolicyOrLaw, hasAnyDeg, clout
}

func scaledCivicWage(ws *kernel.WorldState, city modern.CityComponent, cc modern.CountryComponent) kernel.Amount {
	fx := 1.0
	if ws != nil && ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
		fx = ws.Ledger.FXRates[cc.Currency]
	}
	redenom := 1.0
	if ws != nil && ws.RedenomFactor[cc.Currency] > 0 {
		redenom = ws.RedenomFactor[cc.Currency]
	}
	w := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, redenom)
	if w <= 0 {
		w = kernel.Amount(math.Round(350_000 * fx / math.Max(redenom, 1)))
	}
	if w < 10_000 {
		w = 10_000
	}
	return w
}

func checkCivicBaselineEligibility(pc modern.PersonComponent, syn modern.SyndicateProfileComponent, countryID kernel.EntityID, cc modern.CountryComponent, rung int) error {
	if rung < 1 || rung > 4 {
		return fmt.Errorf("%w: target civic rung must be 1..4", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated || pc.LegalStatus == modern.LegalStatusArrested {
		return &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "crime_blocked_in_custody"}
	}
	if syn.InWitnessProtection {
		return &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_witsec_barred"}
	}
	if !actorHasCitizenshipIn(pc, countryID, cc.ISO3) {
		return &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Citizenship", PrereqTextRU: "Гражданство", Detail: "civic_requires_citizenship"}
	}
	minAge := modern.CivicRungMinAge(rung)
	if pc.AgeYears < minAge {
		return &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: minAge, Detail: fmt.Sprintf("civic_requires_min_age_%d", minAge)}
	}
	_, fel := modern.CountActiveConvictions(pc.CriminalRecord)
	if fel > 0 {
		return &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Clean Record", PrereqTextRU: "Без судимости", Detail: "civic_felony_barred"}
	}
	return nil
}

// -----------------------------------------------------------------------------
// 1. CmdDeclareCandidacy
// -----------------------------------------------------------------------------

type declareCandidacyPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	CityID        kernel.EntityID
	CountryISO3   string
	TreasuryID    kernel.EntityID
	HouseholdID   kernel.EntityID
	Currency      kernel.ResourceID
	DepthUSD      kernel.Amount
	TrackMode     string
	CivicTrack    string
	SemiConst     bool
	TargetRung    int
	FilingFee     kernel.Amount
	SelfFundLocal kernel.Amount
	ResolveTick   kernel.Tick
	Opposition    bool
}

type declareCandidacyHandler struct{ eng *Engine }

func (h *declareCandidacyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p DeclareCandidacyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	prof := modern.EffectiveCountryCivic(cc)
	syn := loadSyndicate(actor, h.eng.Components)
	if err := checkCivicBaselineEligibility(pc, syn, pc.ResidenceCountryID, cc, p.TargetRung); err != nil {
		return ActionPlan{}, err
	}
	if pc.CivicOffice != nil && pc.CivicOffice.CampaignActive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "civic_campaign_already_active"}
	}
	if !modern.CivicIsElectoralCountry(prof.CivicTrack, prof.SemiConstMonarchy, p.TargetRung) && (prof.CivicTrack != modern.CivicTrackMDP || !p.Opposition) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_country_not_electoral"}
	}
	if prof.CivicTrack == modern.CivicTrackCPRES && p.TargetRung == 4 && prof.ExecTermLimit > 0 && pc.CivicOffice != nil && pc.CivicOffice.ExecTermsServed >= prof.ExecTermLimit {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_term_limit_reached"}
	}

	wage := scaledCivicWage(state, city, cc)
	feeMult := 0.45
	if p.TargetRung >= 3 {
		feeMult = 1.00
	}
	filingFee := kernel.Amount(math.Round(float64(wage) * feeMult))
	if filingFee < 25_000 {
		filingFee = 25_000
	}
	selfFund := p.SelfFundLocal
	if selfFund < 0 {
		selfFund = 0
	}
	totalCost := filingFee + selfFund
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, totalCost) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: totalCost, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for civic candidacy filing",
		}
	}

	resolveTick := cc.NextElectionTick
	if resolveTick < state.Clock.Tick+3 || resolveTick > state.Clock.Tick+12 {
		resolveTick = state.Clock.Tick + 6
	}
	trackMode := modern.CivicModeElectoral
	oppMode := p.Opposition && prof.CivicTrack == modern.CivicTrackMDP
	if oppMode {
		trackMode = modern.CivicModeOpposition
	}

	gdp := state.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:gdp_growth"]
	infl := state.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:inflation"]
	unemp := state.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:unemployment"]
	hasPolicyOrLaw, _, clout := actorCivicQualifications(state, h.eng.Components, actor.ID, pc)
	isInc := pc.CivicOffice != nil && pc.CivicOffice.Rung == p.TargetRung
	existingApproval := 50.0
	if pc.CivicOffice != nil && pc.CivicOffice.ApprovalRating > 0 {
		existingApproval = pc.CivicOffice.ApprovalRating
	}
	oddsRes := modern.ComputeCivicElectionOdds(modern.CivicElectionInput{
		TargetRung:            p.TargetRung,
		Charisma:              float64(pc.Innate.Charisma),
		Reputation:            actor.BaseStats["core:stat:reputation"],
		WarChestLocal:         selfFund,
		MedianWageLocal:       wage,
		IsIncumbent:           isInc,
		CountryIncumbentBonus: prof.IncumbentBonus,
		GDPGrowth:             gdp,
		Inflation:             infl,
		Unemployment:          unemp,
		HasPolicyDegree:       hasPolicyOrLaw,
		EndorsementClout:      clout,
		OppositionChallenger:  oppMode,
		ApprovalRating:        existingApproval,
	})
	titleKey := modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, p.TargetRung)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)

	return ActionPlan{
		CommandType: CmdDeclareCandidacy,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.civic_campaign", nil),
				Before:    h.eng.RenderTextRef("en", kernel.NewTextRef("modern.civic.title.candidate", nil)),
				After:     h.eng.RenderTextRef("en", kernel.NewTextRef(titleKey, nil)),
				Delta:     fmt.Sprintf("%dm", resolveTick-state.Clock.Tick),
				BeforeRef: textRefPtr("modern.civic.title.candidate", nil),
				AfterRef:  textRefPtr(titleKey, nil),
				DeltaRef:  bilingualRef(fmt.Sprintf("%dm campaign", resolveTick-state.Clock.Tick), fmt.Sprintf("Кампания %d мес.", resolveTick-state.Clock.Tick)),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-totalCost, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(totalCost, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      oddsRes.BaseRate,
			FinalOdds:     oddsRes.FinalOdds,
			Factors:       toWireOdds(h.eng, oddsRes).Factors,
		},
		OnSuccess: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.civic_office", nil),
				Before:   "-",
				After:    h.eng.RenderTextRef("en", kernel.NewTextRef(titleKey, nil)),
				AfterRef: textRefPtr(titleKey, nil),
				Delta:    "Elected",
				DeltaRef: bilingualRef("Elected on ballot day", "Победа на выборах"),
			},
		},
		InternalData: declareCandidacyPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			CountryISO3: cc.ISO3, TreasuryID: cc.TreasuryID, HouseholdID: cc.HouseholdPoolID,
			Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD, TrackMode: trackMode,
			CivicTrack: prof.CivicTrack, SemiConst: prof.SemiConstMonarchy,
			TargetRung: p.TargetRung, FilingFee: filingFee, SelfFundLocal: selfFund,
			ResolveTick: resolveTick, Opposition: oppMode,
		},
	}, nil
}

func (h *declareCandidacyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(declareCandidacyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid declare_candidacy plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := maxAmountLocal(p.DepthUSD, 1_000_000_000)
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FilingFee, depth, "politics:filing_fee"); err != nil {
		return err
	}
	if p.SelfFundLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdID, p.Currency, p.Currency, p.SelfFundLocal, depth, "politics:campaign_self_fund"); err != nil {
			return err
		}
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdID, p.TreasuryID, p.Currency, p.SelfFundLocal, "politics:campaign_escrow", true); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	co := pc.CivicOffice
	if co == nil {
		co = &modern.CivicOfficeState{}
	}
	co.CountryID = p.CountryID
	co.CountryISO3 = p.CountryISO3
	co.CityID = p.CityID
	co.Currency = p.Currency
	co.Track = p.TrackMode
	co.CampaignActive = true
	co.CampaignTargetRung = p.TargetRung
	co.CampaignResolveTick = p.ResolveTick
	co.CampaignOpposition = p.Opposition
	co.CampaignWarChestLocal += p.SelfFundLocal
	co.CampaignActionsUsed = 0
	co.CampaignBoostLogOdds = 0
	if p.Opposition {
		pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+6.0, 0, 100)
	}
	pc.CivicOffice = co
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	titleKey := modern.CivicTitleKey(p.CivicTrack, p.SemiConst, p.TargetRung)
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_campaign_declared", map[string]kernel.ParamValue{
		"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
		"Country": kernel.EntityParam(p.CountryID),
		"Months":  kernel.IntParam(int64(p.ResolveTick - ws.Clock.Tick)),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 2. CmdApplyCivicAppointment
// -----------------------------------------------------------------------------

type applyCivicAppointmentPlan struct {
	ActorID     kernel.EntityID
	CountryID   kernel.EntityID
	CityID      kernel.EntityID
	CountryISO3 string
	TreasuryID  kernel.EntityID
	Currency    kernel.ResourceID
	DepthUSD    kernel.Amount
	CivicTrack  string
	SemiConst   bool
	TrackMode   string
	TargetRung  int
	FeeLocal    kernel.Amount
	ResolveTick kernel.Tick
}

type applyCivicAppointmentHandler struct{ eng *Engine }

func (h *applyCivicAppointmentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ApplyCivicAppointmentPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	prof := modern.EffectiveCountryCivic(cc)
	syn := loadSyndicate(actor, h.eng.Components)
	if err := checkCivicBaselineEligibility(pc, syn, pc.ResidenceCountryID, cc, p.TargetRung); err != nil {
		return ActionPlan{}, err
	}
	if pc.CivicOffice != nil && pc.CivicOffice.CampaignActive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusInProgress, Detail: "civic_campaign_already_active"}
	}
	if !modern.CivicSupportsAppointment(prof.CivicTrack, p.TargetRung) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_appointment_unsupported"}
	}
	hasPolicyOrLaw, hasAnyDeg, clout := actorCivicQualifications(state, h.eng.Components, actor.ID, pc)
	if prof.CivicTrack == modern.CivicTrackOPB && !hasAnyDeg {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_cadre_requires_degree"}
	}
	rep := actor.BaseStats["core:stat:reputation"]
	if prof.CivicTrack == modern.CivicTrackMJA && p.TargetRung >= 3 {
		if !hasAnyDeg {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_cadre_requires_degree"}
		}
		if p.TargetRung == 4 && rep < 55 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_cabinet_requires_rep_55"}
		}
	}
	wage := scaledCivicWage(state, city, cc)
	fee := kernel.Amount(math.Round(float64(wage) * 0.25))
	if fee < 15_000 {
		fee = 15_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, fee) {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusNeedCash, RequiredMinor: fee, RequiredCcy: cc.Currency,
			Detail: "insufficient cash for civil service application",
		}
	}

	curRung := 0
	if pc.CivicOffice != nil {
		curRung = pc.CivicOffice.Rung
	}
	gdp := state.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:gdp_growth"]
	stab := state.Entities.Get(pc.ResidenceCountryID).BaseStats["modern:stat:stability"]
	oddsRes := modern.ComputeCivicAppointmentOdds(modern.CivicAppointmentInput{
		TargetRung: p.TargetRung, CurrentRung: curRung,
		Education: actor.BaseStats["core:stat:education"], HasPolicyOrLawDegree: hasPolicyOrLaw,
		HasAnyDegree: hasAnyDeg, Intellect: float64(pc.Innate.Intellect), Charisma: float64(pc.Innate.Charisma),
		Reputation: rep, Stability: stab, GDPGrowth: gdp, EndorsementClout: clout,
	})
	trackMode := modern.CivicModeAppointive
	if prof.CivicTrack == modern.CivicTrackOPB {
		trackMode = modern.CivicModeBureaucratic
	}
	titleKey := modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, p.TargetRung)
	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)

	return ActionPlan{
		CommandType: CmdApplyCivicAppointment,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:    kernel.NewTextRef("modern.delta.civic_campaign", nil),
				Before:   "-",
				After:    h.eng.RenderTextRef("en", kernel.NewTextRef(titleKey, nil)),
				AfterRef: textRefPtr(titleKey, nil),
				Delta:    "4m review",
				DeltaRef: bilingualRef("4m selection review", "Конкурс 4 мес."),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-fee, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(fee, cc.Currency),
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			Deterministic: false,
			BaseRate:      oddsRes.BaseRate,
			FinalOdds:     oddsRes.FinalOdds,
			Factors:       toWireOdds(h.eng, oddsRes).Factors,
		},
		InternalData: applyCivicAppointmentPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			CountryISO3: cc.ISO3, TreasuryID: cc.TreasuryID, Currency: cc.Currency,
			DepthUSD: city.MonthlyDepthUSD, CivicTrack: prof.CivicTrack, SemiConst: prof.SemiConstMonarchy,
			TrackMode: trackMode, TargetRung: p.TargetRung, FeeLocal: fee, ResolveTick: state.Clock.Tick + 4,
		},
	}, nil
}

func (h *applyCivicAppointmentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(applyCivicAppointmentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid apply_civic_appointment plan", ErrInvalidCommand)
	}
	ws := ctx.State
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, maxAmountLocal(p.DepthUSD, 1_000_000_000), "politics:civil_service_fee"); err != nil {
		return err
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	co := pc.CivicOffice
	if co == nil {
		co = &modern.CivicOfficeState{}
	}
	co.CountryID = p.CountryID
	co.CountryISO3 = p.CountryISO3
	co.CityID = p.CityID
	co.Currency = p.Currency
	co.Track = p.TrackMode
	co.CampaignActive = true
	co.CampaignTargetRung = p.TargetRung
	co.CampaignResolveTick = p.ResolveTick
	co.CampaignOpposition = false
	co.CampaignActionsUsed = 0
	co.CampaignBoostLogOdds = 0
	pc.CivicOffice = co
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	titleKey := modern.CivicTitleKey(p.CivicTrack, p.SemiConst, p.TargetRung)
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_appointed_applied", map[string]kernel.ParamValue{
		"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 3. CmdCampaignAction
// -----------------------------------------------------------------------------

type campaignActionPlan struct {
	ActorID       kernel.EntityID
	CountryID     kernel.EntityID
	TreasuryID    kernel.EntityID
	HouseholdID   kernel.EntityID
	Currency      kernel.ResourceID
	DepthUSD      kernel.Amount
	Kind          string
	CashCostLocal kernel.Amount
	WarChestSpend kernel.Amount
	EscrowRaise   kernel.Amount
	OddsBoost     float64
	RepBump       float64
}

type campaignActionHandler struct{ eng *Engine }

func (h *campaignActionHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p CampaignActionPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	co := pc.CivicOffice
	if co == nil || !co.CampaignActive {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_no_active_campaign"}
	}
	if co.CampaignActionsUsed > 0 && state.Clock.Tick < co.LastCampaignActTick+3 {
		rem := int((co.LastCampaignActTick + 3) - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_campaign_action_cooldown"}
	}
	wage := scaledCivicWage(state, city, cc)
	rep := actor.BaseStats["core:stat:reputation"]
	var cashCost, warSpend, escrowRaise kernel.Amount
	var boost, repBump float64

	switch p.Kind {
	case modern.CivicActFundraise:
		if co.Track == modern.CivicModeBureaucratic {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_action_unavailable_in_track"}
		}
		mult := 1.20 + clampFloat(rep/100.0+float64(pc.Innate.Charisma-10)*0.05, 0, 1.30)
		escrowRaise = kernel.Amount(math.Round(float64(wage) * mult))
		boost = 0.08
	case modern.CivicActMediaBlitz:
		blitzAmt := kernel.Amount(math.Round(float64(wage) * 0.70))
		if co.CampaignWarChestLocal >= blitzAmt {
			warSpend = blitzAmt
		} else {
			cashCost = blitzAmt
			if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cashCost) {
				return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: cashCost, RequiredCcy: cc.Currency, Detail: "insufficient cash for civic media blitz"}
			}
		}
		boost = 0.22
	case modern.CivicActTownHall:
		cashCost = kernel.Amount(math.Round(float64(wage) * 0.15))
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cashCost) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: cashCost, RequiredCcy: cc.Currency, Detail: "insufficient cash for civic town hall"}
		}
		boost = 0.18
		repBump = 1.5
	case modern.CivicActPolicyBrief:
		if co.Rung == 0 && len(pc.EarnedDegrees) == 0 && len(pc.Degrees) == 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_cadre_requires_degree"}
		}
		boost = 0.22
		repBump = 1.5
	case modern.CivicActPatronageNet:
		cashCost = kernel.Amount(math.Round(float64(wage) * 0.40))
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, cashCost) {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusNeedCash, RequiredMinor: cashCost, RequiredCcy: cc.Currency, Detail: "insufficient cash for civic patronage networking"}
		}
		boost = 0.25
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown campaign action %q", ErrInvalidCommand, p.Kind)
	}

	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.civic_campaign", nil),
			Before: fmt.Sprintf("+%.0f%%", co.CampaignBoostLogOdds*100),
			After:  fmt.Sprintf("+%.0f%%", (co.CampaignBoostLogOdds+boost)*100),
			Delta:  fmt.Sprintf("+%.0f%% odds", boost*100),
		},
	}
	if escrowRaise > 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.civic_war_chest", nil),
			Before: h.eng.FormatDisplayMoney(co.CampaignWarChestLocal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(co.CampaignWarChestLocal+escrowRaise, cc.Currency),
			Delta:  "+" + h.eng.FormatDisplayMoney(escrowRaise, cc.Currency),
		})
	} else if cashCost > 0 {
		bal := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(strings.ToUpper(string(cc.Currency)))}),
			Before: h.eng.FormatDisplayMoney(bal, cc.Currency),
			After:  h.eng.FormatDisplayMoney(bal-cashCost, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(cashCost, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdCampaignAction,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: campaignActionPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, TreasuryID: cc.TreasuryID,
			HouseholdID: cc.HouseholdPoolID, Currency: cc.Currency, DepthUSD: city.MonthlyDepthUSD,
			Kind: p.Kind, CashCostLocal: cashCost, WarChestSpend: warSpend,
			EscrowRaise: escrowRaise, OddsBoost: boost, RepBump: repBump,
		},
	}, nil
}

func (h *campaignActionHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(campaignActionPlan)
	if !ok {
		return fmt.Errorf("%w: invalid campaign_action plan", ErrInvalidCommand)
	}
	ws := ctx.State
	depth := maxAmountLocal(p.DepthUSD, 1_000_000_000)
	if p.EscrowRaise > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdID, p.TreasuryID, p.Currency, p.EscrowRaise, "politics:campaign_escrow", true); err != nil {
			return err
		}
	}
	if p.WarChestSpend > 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.TreasuryID, p.HouseholdID, p.Currency, p.WarChestSpend, "politics:campaign_media_spend", true); err != nil {
			return err
		}
	}
	if p.CashCostLocal > 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HouseholdID, p.Currency, p.Currency, p.CashCostLocal, depth, "politics:campaign_op"); err != nil {
			return err
		}
	}
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	co := pc.CivicOffice
	if p.EscrowRaise > 0 {
		co.CampaignWarChestLocal += p.EscrowRaise
	}
	if p.WarChestSpend > 0 {
		co.CampaignWarChestLocal = maxAmountLocal(co.CampaignWarChestLocal-p.WarChestSpend, 0)
	}
	co.CampaignBoostLogOdds = clampFloat(co.CampaignBoostLogOdds+p.OddsBoost, 0, 1.0)
	co.CampaignActionsUsed++
	co.LastCampaignActTick = ws.Clock.Tick
	if p.RepBump != 0 {
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+p.RepBump, 0, 100)
	}
	pc.CivicOffice = co
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// -----------------------------------------------------------------------------
// 4. CmdEnactCivicPolicy
// -----------------------------------------------------------------------------

type enactCivicPolicyPlan struct {
	ActorID    kernel.EntityID
	CountryID  kernel.EntityID
	CityID     kernel.EntityID
	PolicyID   string
	Rung       int
	CivicTrack string
	Stochastic bool
	PassOdds   float64
	OddsWire   *wire.OddsBreakdownDTO
}

type enactCivicPolicyHandler struct{ eng *Engine }

func (h *enactCivicPolicyHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p EnactCivicPolicyPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	co := pc.CivicOffice
	if co == nil || co.Rung < 2 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Rung 2+", PrereqTextRU: "Пост 2+", Detail: "civic_policy_requires_rung_2"}
	}
	prof := modern.EffectiveCountryCivic(cc)
	syn := loadSyndicate(actor, h.eng.Components)

	switch p.PolicyID {
	case modern.CivicPolicyAntiCorruption:
		if co.Rung != 2 && co.Rung != 4 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Mayor / Exec", PrereqTextRU: "Мэр / Глава", Detail: "civic_taskforce_requires_mayor_or_exec"}
		}
		if syn.Rank > modern.SyndRankNone || len(syn.Bribes) > 0 || co.IllicitFundsTaken > 0 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusBlocked, Detail: "civic_taskforce_requires_clean_officeholder"}
		}
		if co.LastTaskforceTick > 0 && state.Clock.Tick < co.LastTaskforceTick+24 {
			rem := int((co.LastTaskforceTick + 24) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_taskforce_cooldown"}
		}
	case modern.CivicPolicyLocalPolicing, modern.CivicPolicyLocalCostRelief:
		if co.Rung < 2 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Rung 2+", PrereqTextRU: "Пост 2+", Detail: "civic_policy_requires_rung_2"}
		}
		if co.LastPolicyTick > 0 && state.Clock.Tick < co.LastPolicyTick+12 {
			rem := int((co.LastPolicyTick + 12) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_policy_cooldown"}
		}
	case modern.CivicPolicyTaxCut, modern.CivicPolicyTaxHike, modern.CivicPolicyEaseControls, modern.CivicPolicyEduFunding:
		if co.Rung < 3 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Rung 3+", PrereqTextRU: "Пост 3+", Detail: "civic_policy_requires_rung_3"}
		}
		if co.LastPolicyTick > 0 && state.Clock.Tick < co.LastPolicyTick+12 {
			rem := int((co.LastPolicyTick + 12) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_policy_cooldown"}
		}
	case modern.CivicPolicyHealthSubsidy:
		if co.Rung < 4 {
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, PrereqTextEN: "Rung 4", PrereqTextRU: "Пост 4", Detail: "civic_policy_requires_rung_4"}
		}
		if co.LastPolicyTick > 0 && state.Clock.Tick < co.LastPolicyTick+12 {
			rem := int((co.LastPolicyTick + 12) - state.Clock.Tick)
			return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_policy_cooldown"}
		}
	default:
		return ActionPlan{}, fmt.Errorf("%w: unknown civic policy %q", ErrInvalidCommand, p.PolicyID)
	}

	stochastic := co.Rung == 3 && p.PolicyID != modern.CivicPolicyLocalPolicing && p.PolicyID != modern.CivicPolicyLocalCostRelief && p.PolicyID != modern.CivicPolicyAntiCorruption
	passOdds := 1.0
	oddsDTO := &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0}
	if stochastic {
		hasPolicy, _, clout := actorCivicQualifications(state, h.eng.Components, actor.ID, pc)
		billRes := modern.ComputeCivicBillOdds(modern.CivicBillInput{
			Charisma:         float64(pc.Innate.Charisma),
			ApprovalRating:   co.ApprovalRating,
			Reputation:       actor.BaseStats["core:stat:reputation"],
			HasPolicyDegree:  hasPolicy,
			EndorsementClout: clout,
		})
		passOdds = billRes.FinalOdds
		oddsDTO = &wire.OddsBreakdownDTO{
			Deterministic: false, BaseRate: billRes.BaseRate, FinalOdds: billRes.FinalOdds,
			Factors: toWireOdds(h.eng, billRes).Factors,
		}
	}

	polKey := "modern.civic.policy." + p.PolicyID
	deltas := []PlanDelta{
		{
			Label:    kernel.NewTextRef("modern.delta.civic_policy", nil),
			Before:   "-",
			After:    h.eng.RenderTextRef("en", kernel.NewTextRef(polKey, nil)),
			AfterRef: textRefPtr(polKey, nil),
			Delta:    "Active",
			DeltaRef: bilingualRef("Policy active", "Вступает в силу"),
		},
	}

	return ActionPlan{
		CommandType:      CmdEnactCivicPolicy,
		GuaranteedDeltas: deltas,
		Odds:             oddsDTO,
		InternalData: enactCivicPolicyPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, CityID: pc.ResidenceCityID,
			PolicyID: p.PolicyID, Rung: co.Rung, CivicTrack: prof.CivicTrack,
			Stochastic: stochastic, PassOdds: passOdds,
		},
	}, nil
}

func (h *enactCivicPolicyHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(enactCivicPolicyPlan)
	if !ok {
		return fmt.Errorf("%w: invalid enact_civic_policy plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	cityEnt := ws.Entities.Get(p.CityID)
	if actor == nil || cEnt == nil || cityEnt == nil {
		return fmt.Errorf("%w: missing civic policy entities", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	city, _, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	co := pc.CivicOffice

	if p.PolicyID == modern.CivicPolicyAntiCorruption {
		co.LastTaskforceTick = ws.Clock.Tick
	} else {
		co.LastPolicyTick = ws.Clock.Tick
	}
	if p.Stochastic {
		rng := kernel.SplitRNG(ws.Seed, "civic_bill_vote", p.ActorID, ws.Clock.Tick)
		if rng.Float64() >= p.PassOdds {
			pc.CivicOffice = co
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_policy_rejected", map[string]kernel.ParamValue{
				"Policy": kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
			}), nil)
			return nil
		}
	}

	taxStep := 0.01
	ctrlStep := 0.02
	eduStep := 0.05
	if p.Rung >= 4 {
		taxStep = 0.02
		ctrlStep = 0.04
		eduStep = 0.08
	}
	switch p.PolicyID {
	case modern.CivicPolicyLocalPolicing:
		city.LocalPolicingBonusUntil = ws.Clock.Tick + 12
	case modern.CivicPolicyLocalCostRelief:
		city.CostOfLivingMult = clampFloat(city.CostOfLivingMult-0.03, 0.25, 2.00)
	case modern.CivicPolicyTaxCut:
		cc.IncomeTaxRate = clampFloat(cc.IncomeTaxRate-taxStep, 0.00, 0.50)
	case modern.CivicPolicyTaxHike:
		cc.IncomeTaxRate = clampFloat(cc.IncomeTaxRate+taxStep, 0.00, 0.50)
	case modern.CivicPolicyEaseControls:
		cc.CapitalControlRate = clampFloat(cc.CapitalControlRate-ctrlStep, 0.00, 0.25)
	case modern.CivicPolicyEduFunding:
		if cc.EducationFundingMult <= 0 {
			cc.EducationFundingMult = 1.0
		}
		cc.EducationFundingMult = clampFloat(cc.EducationFundingMult+eduStep, 0.75, 1.30)
	case modern.CivicPolicyHealthSubsidy:
		if cc.HealthcareOOPShare <= 0 {
			cc.HealthcareOOPShare = modern.HealthProfileForISO(cc.ISO3, cc.Region, cc.GDPPerCapitaUSD, cc.LifeExpectancy).OOPShare
		}
		cc.HealthcareOOPShare = clampFloat(cc.HealthcareOOPShare-0.03, 0.05, 0.75)
	case modern.CivicPolicyAntiCorruption:
		cc.AntiCorruptionUntilTick = ws.Clock.Tick + 12
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4.0, 0, 100)
		co.ApprovalRating = clampFloat(co.ApprovalRating+4.0, 5, 95)
		pc.CivicOffice = co
		_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
		_ = kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc)
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_taskforce_launched", nil), nil)
		return nil
	}

	co.ApprovalRating = clampFloat(co.ApprovalRating+2.5, 5, 95)
	pc.CivicOffice = co
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cityEnt, ctx.Components, modern.CompCity, city); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_policy_enacted", map[string]kernel.ParamValue{
		"Policy":  kernel.RefParam(kernel.NewTextRef("modern.civic.policy."+p.PolicyID, nil)),
		"Country": kernel.EntityParam(p.CountryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 5. CmdAcceptIllicitCampaignFunds
// -----------------------------------------------------------------------------

type acceptIllicitCampaignPlan struct {
	ActorID        kernel.EntityID
	CountryID      kernel.EntityID
	HouseholdID    kernel.EntityID
	TreasuryID     kernel.EntityID
	Currency       kernel.ResourceID
	AmountLocal    kernel.Amount
	AmountUSD      kernel.Amount
	DirectKickback bool
}

type acceptIllicitCampaignFundsHandler struct{ eng *Engine }

func (h *acceptIllicitCampaignFundsHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AcceptIllicitCampaignFundsPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %v", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	co := pc.CivicOffice
	if co == nil || (co.Rung == 0 && !co.CampaignActive) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_requires_office_or_campaign"}
	}
	syn := loadSyndicate(actor, h.eng.Components)
	if syn.Rank == modern.SyndRankNone && len(syn.Bribes) == 0 && pc.UnderworldRep < 35 {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_illicit_requires_underworld_tie"}
	}
	if (co.IllicitFundsTaken > 0 || co.LastIllicitFundsTick > 0) && state.Clock.Tick < co.LastIllicitFundsTick+12 {
		rem := int((co.LastIllicitFundsTick + 12) - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusCooldown, CooldownMonths: rem, Detail: "civic_illicit_funds_cooldown"}
	}
	wage := scaledCivicWage(state, city, cc)
	amtLocal := wage * 2
	fx := 1.0
	if state.Ledger != nil && state.Ledger.FXRates[cc.Currency] > 0 {
		fx = state.Ledger.FXRates[cc.Currency]
	}
	amtUSD := kernel.Amount(math.Round(float64(amtLocal) / fx))
	if amtUSD < 100_000 {
		amtUSD = 100_000
	}

	destLabel := h.eng.FormatDisplayMoney(amtLocal, cc.Currency)
	return ActionPlan{
		CommandType: CmdAcceptIllicitCampaignFunds,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.civic_illicit", nil),
				Before: h.eng.FormatDisplayMoney(co.CampaignWarChestLocal, cc.Currency),
				After:  destLabel,
				Delta:  "+" + destLabel,
			},
			{
				Label:  kernel.NewTextRef("modern.delta.illicit_heat", nil),
				Before: fmt.Sprintf("%.0f", pc.IllicitHeat),
				After:  fmt.Sprintf("%.0f", clampFloat(pc.IllicitHeat+18, 0, 100)),
				Delta:  "+18",
			},
		},
		Odds: &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: acceptIllicitCampaignPlan{
			ActorID: actor.ID, CountryID: pc.ResidenceCountryID, HouseholdID: cc.HouseholdPoolID,
			TreasuryID: cc.TreasuryID, Currency: cc.Currency, AmountLocal: amtLocal,
			AmountUSD: amtUSD, DirectKickback: p.DirectKickback || !co.CampaignActive,
		},
	}, nil
}

func (h *acceptIllicitCampaignFundsHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(acceptIllicitCampaignPlan)
	if !ok {
		return fmt.Errorf("%w: invalid accept_illicit_campaign_funds plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	cEnt := ws.Entities.Get(p.CountryID)
	if actor == nil || cEnt == nil {
		return fmt.Errorf("%w: missing illicit campaign entities", ErrInvalidCommand)
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	co := pc.CivicOffice

	if p.DirectKickback {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdID, p.ActorID, p.Currency, p.AmountLocal, "crime:illicit_kickback", true); err != nil {
			return err
		}
		pc.DirtyProceedsUSD += p.AmountUSD
	} else {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, p.HouseholdID, p.TreasuryID, p.Currency, p.AmountLocal, "crime:illicit_campaign_escrow", true); err != nil {
			return err
		}
		co.CampaignWarChestLocal += p.AmountLocal
	}
	co.IllicitFundsTaken++
	co.IllicitFundsUSD += p.AmountUSD
	co.LastIllicitFundsTick = ws.Clock.Tick
	co.ScandalHeat = clampFloat(co.ScandalHeat+18.0, 0, 100)
	pc.IllicitHeat = clampFloat(pc.IllicitHeat+18.0, 0, 100)
	pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+10.0, 0, 100)
	cc.LobbyInfluence = clampFloat(cc.LobbyInfluence+0.15, -1.0, 1.0)
	pc.CivicOffice = co

	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	if err := kernel.SetComponent(cEnt, ctx.Components, modern.CompCountry, cc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_illicit_taken", nil), nil)
	return nil
}

// -----------------------------------------------------------------------------
// 6. CmdResignCivicOffice
// -----------------------------------------------------------------------------

type resignCivicPlan struct {
	ActorID kernel.EntityID
}

type resignCivicOfficeHandler struct{ eng *Engine }

func (h *resignCivicOfficeHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	co := pc.CivicOffice
	if co == nil || (co.Rung == 0 && !co.CampaignActive) {
		return ActionPlan{}, &ActionBlockedError{Status: wire.ActionStatusPrereq, Detail: "civic_not_in_office"}
	}
	prof := modern.EffectiveCountryCivic(cc)
	titleKey := co.TitleKey
	if titleKey == "" {
		titleKey = modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, max(co.Rung, co.CampaignTargetRung))
	}
	return ActionPlan{
		CommandType: CmdResignCivicOffice,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:     kernel.NewTextRef("modern.delta.civic_office", nil),
				Before:    h.eng.RenderTextRef("en", kernel.NewTextRef(titleKey, nil)),
				BeforeRef: textRefPtr(titleKey, nil),
				After:     "-",
				Delta:     "Step Down",
				DeltaRef:  bilingualRef("Step Down cleanly", "Добровольная отставка"),
			},
		},
		Odds:         &wire.OddsBreakdownDTO{Deterministic: true, FinalOdds: 1.0},
		InternalData: resignCivicPlan{ActorID: actor.ID},
	}, nil
}

func (h *resignCivicOfficeHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(resignCivicPlan)
	if !ok {
		return fmt.Errorf("%w: invalid resign_civic_office plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	co := pc.CivicOffice
	if cEnt := ws.Entities.Get(co.CountryID); cEnt != nil {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okC &&
			co.CampaignWarChestLocal > 0 && cc.TreasuryID != 0 && cc.HouseholdPoolID != 0 {
			amt := co.CampaignWarChestLocal
			co.CampaignWarChestLocal = 0
			if err := ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, cc.Currency, amt, "politics:campaign_refund_pool", true); err != nil {
				return err
			}
		}
	}
	titleKey := co.TitleKey
	if titleKey == "" {
		titleKey = "modern.civic.title.candidate"
	}
	countryID := co.CountryID
	co.Rung = 0
	co.TitleKey = ""
	co.CampaignActive = false
	co.CampaignTargetRung = 0
	co.CampaignResolveTick = 0
	co.CampaignOpposition = false
	co.CampaignActionsUsed = 0
	co.CampaignBoostLogOdds = 0
	pc.CivicOffice = co
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_resigned", map[string]kernel.ParamValue{
		"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
		"Country": kernel.EntityParam(countryID),
	}), nil)
	return nil
}

// -----------------------------------------------------------------------------
// Programmatic Interrupt Resolvers (StoryletPoliticalScandal, Kickback, Debate, Coup)
// -----------------------------------------------------------------------------

func (e *Engine) resolveCivicStoryletChoice(ctx *kernel.TickContext, intr kernel.PendingInterrupt, choiceID string) {
	ws := ctx.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if !hasPC || pc.CivicOffice == nil {
		return
	}
	co := pc.CivicOffice
	cEnt := ws.Entities.Get(co.CountryID)
	var cc modern.CountryComponent
	var city modern.CityComponent
	if cEnt != nil {
		cc, _, _ = kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry)
	}
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity)
	}
	prof := modern.EffectiveCountryCivic(cc)
	gov := modern.EffectiveCountryGovernance(cc)
	titleKey := co.TitleKey
	if titleKey == "" {
		titleKey = modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, max(co.Rung, 1))
	}

	switch intr.StoryletID {
	case modern.StoryletPoliticalScandal:
		switch choiceID {
		case "resign_office":
			if co.CampaignWarChestLocal > 0 && cc.TreasuryID != 0 && cc.HouseholdPoolID != 0 {
				amt := co.CampaignWarChestLocal
				co.CampaignWarChestLocal = 0
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, cc.Currency, amt, "politics:campaign_refund_pool", true)
			}
			co.Rung = 0
			co.TitleKey = ""
			co.CampaignActive = false
			co.ScandalHeat = clampFloat(co.ScandalHeat-25.0, 0, 100)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-35.0, 0, 100)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_scandal_resigned", map[string]kernel.ParamValue{
				"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			}), nil)
		case "settle_discredit":
			feeUSD := intr.Amount
			if feeUSD <= 0 {
				feeUSD = 300_000
			}
			fx := 1.0
			if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
				fx = ws.Ledger.FXRates[cc.Currency]
			}
			feeLocal := kernel.Amount(math.Round(float64(feeUSD) * fx))
			if cc.TreasuryID != 0 && feeLocal > 0 && canAffordWithAutoFX(ws, actor.ID, cc.Currency, cc.Currency, feeLocal) {
				depth := maxAmountLocal(city.MonthlyDepthUSD, 1_000_000_000)
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, actor.ID, cc.TreasuryID, cc.Currency, cc.Currency, feeLocal, depth, "politics:scandal_settlement")
				co.ScandalHeat = clampFloat(co.ScandalHeat-30.0, 0, 100)
				pc.ComplianceRisk = clampFloat(pc.ComplianceRisk-18.0, 0, 100)
				co.ApprovalRating = clampFloat(co.ApprovalRating-8.0, 5, 95)
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-12.0, 0, 100)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_scandal_survived", map[string]kernel.ParamValue{
					"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				}), nil)
			} else {
				// Cannot cover settlement -> fallback to fighting inquiry.
				e.adjudicateScandalFight(ctx, ws, actor, &pc, co, cc, gov, titleKey)
			}
		default: // fight_inquiry
			e.adjudicateScandalFight(ctx, ws, actor, &pc, co, cc, gov, titleKey)
		}

	case modern.StoryletCivicKickback:
		switch choiceID {
		case "refuse_report":
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+4.0, 0, 100)
			co.ApprovalRating = clampFloat(co.ApprovalRating+3.0, 5, 95)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_kickback_refused", nil), nil)
		case "take_kickback":
			kickUSD := intr.Amount
			if kickUSD <= 0 {
				kickUSD = 250_000
			}
			fx := 1.0
			if ws.Ledger != nil && ws.Ledger.FXRates[cc.Currency] > 0 {
				fx = ws.Ledger.FXRates[cc.Currency]
			}
			kickLocal := kernel.Amount(math.Round(float64(kickUSD) * fx))
			if cc.HouseholdPoolID != 0 && kickLocal > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, actor.ID, cc.Currency, kickLocal, "crime:civic_kickback", true)
				pc.DirtyProceedsUSD += kickUSD
			}
			co.IllicitFundsTaken++
			co.IllicitFundsUSD += kickUSD
			co.ScandalHeat = clampFloat(co.ScandalHeat+22.0, 0, 100)
			pc.IllicitHeat = clampFloat(pc.IllicitHeat+25.0, 0, 100)
			pc.ComplianceRisk = clampFloat(pc.ComplianceRisk+14.0, 0, 100)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_kickback_taken", nil), nil)
		default: // accept_lobby_legal
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_kickback_legal", nil), nil)
		}

	case modern.StoryletCivicMediaDebate:
		switch choiceID {
		case "debate_policy":
			debOdds := clampFloat(0.35+(actor.BaseStats["core:stat:education"]-50.0)*0.005+float64(pc.Innate.Charisma-10)*0.025, 0.20, 0.85)
			if kernel.SplitRNG(ws.Seed, "civic_debate_choice", actor.ID, ws.Clock.Tick).Float64() < debOdds {
				co.CampaignBoostLogOdds = clampFloat(co.CampaignBoostLogOdds+0.25, 0, 1.0)
				co.ApprovalRating = clampFloat(co.ApprovalRating+6.0, 5, 95)
				actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+3.0, 0, 100)
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_debate_won", nil), nil)
			}
		case "debate_populist":
			co.CampaignBoostLogOdds = clampFloat(co.CampaignBoostLogOdds+0.15, 0, 1.0)
			co.ApprovalRating = clampFloat(co.ApprovalRating+10.0, 5, 95)
			actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-3.0, 0, 100)
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_debate_populist", nil), nil)
		default:
			co.CampaignBoostLogOdds = clampFloat(co.CampaignBoostLogOdds+0.04, 0, 1.0)
		}

	case modern.StoryletCivicCoupReshuffle:
		switch choiceID {
		case "step_aside_quietly":
			if co.CampaignWarChestLocal > 0 && cc.TreasuryID != 0 && cc.HouseholdPoolID != 0 {
				amt := co.CampaignWarChestLocal
				co.CampaignWarChestLocal = 0
				_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, cc.Currency, amt, "politics:campaign_refund_pool", true)
			}
			co.Rung = 0
			co.TitleKey = ""
			co.CampaignActive = false
			ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_resigned", map[string]kernel.ParamValue{
				"Title":   kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
				"Country": kernel.EntityParam(co.CountryID),
			}), nil)
		default:
			surv := clampFloat(0.35+(actor.BaseStats["core:stat:reputation"]-45.0)*0.008+(co.ApprovalRating-45.0)*0.005, 0.15, 0.85)
			if choiceID == "back_coalition" {
				surv = clampFloat(surv+0.10, 0.20, 0.90)
			}
			if kernel.SplitRNG(ws.Seed, "civic_reshuffle_resolve", actor.ID, ws.Clock.Tick).Float64() < surv {
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_reshuffle_retained", nil), nil)
			} else {
				co.Rung = 0
				co.TitleKey = ""
				co.CampaignActive = false
				ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_reshuffle_purged", nil), nil)
			}
		}
	}

	pc.CivicOffice = co
	_ = kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

func (e *Engine) adjudicateScandalFight(
	ctx *kernel.TickContext,
	ws *kernel.WorldState,
	actor *kernel.Entity,
	pc *modern.PersonComponent,
	co *modern.CivicOfficeState,
	cc modern.CountryComponent,
	gov modern.CountryGovernanceProfile,
	titleKey string,
) {
	syn := loadSyndicate(actor, ctx.Components)
	hasCivicBribe := modern.HasActiveBribeRole(syn, modern.BribeCivicPolitician)
	odds := modern.ComputeScandalDefenseOdds(modern.CivicScandalDefenseInput{
		LegalDefenseTier: pc.LegalDefenseTier,
		Charisma:         float64(pc.Innate.Charisma),
		Reputation:       actor.BaseStats["core:stat:reputation"],
		ScandalHeat:      co.ScandalHeat,
		ComplianceRisk:   pc.ComplianceRisk,
		IllicitFundsUsed: co.IllicitFundsTaken,
		RuleOfLaw:        modern.CivicEffectiveRuleOfLaw(cc, ws.Clock.Tick),
		HasCivicBribe:    hasCivicBribe,
	}).FinalOdds
	rng := kernel.SplitRNG(ws.Seed, "civic_scandal_verdict", actor.ID, ws.Clock.Tick)
	if rng.Float64() < odds {
		co.ScandalHeat = clampFloat(co.ScandalHeat-25.0, 0, 100)
		co.ApprovalRating = clampFloat(co.ApprovalRating+4.0, 5, 95)
		ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_scandal_survived", map[string]kernel.ParamValue{
			"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
		}), nil)
		return
	}
	if co.CampaignWarChestLocal > 0 && cc.TreasuryID != 0 && cc.HouseholdPoolID != 0 {
		amt := co.CampaignWarChestLocal
		co.CampaignWarChestLocal = 0
		_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.TreasuryID, cc.HouseholdPoolID, cc.Currency, amt, "politics:campaign_refund_pool", true)
	}
	co.Rung = 0
	co.TitleKey = ""
	co.CampaignActive = false
	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]-28.0, 0, 100)
	if pc.PendingCase == nil && (pc.LegalStatus == modern.LegalStatusClean || pc.LegalStatus == modern.LegalStatusUnderAudit) {
		illicitUSD := maxAmountLocal(co.IllicitFundsUSD, 300_000)
		_, priorFel := modern.CountActiveConvictions(pc.CriminalRecord)
		lc := modern.BuildLegalCase(rng, ws.Clock.Tick, modern.OffenseEmbezzlement, modern.OffenseClassFelWhiteCol, cc.ISO3, illicitUSD, priorFel, gov, true)
		pc.LegalStatus = modern.LegalStatusIndicted
		pc.PendingCase = &lc
		intrCase := modern.BuildArrestBookingInterrupt(ws.Clock.Tick, lc)
		intrCase.EventSeq = ws.NextEventSeq()
		ws.EnqueueInterrupt(intrCase)
	}
	ctx.RecordChronicle("politics", kernel.NewTextRef("modern.chron.civic_scandal_impeached", map[string]kernel.ParamValue{
		"Title": kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
	}), nil)
}

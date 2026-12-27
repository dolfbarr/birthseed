package sim

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CivicLadderRow projects one constitutional office tier with live Plan() eligibility and odds.
type CivicLadderRow struct {
	Rung        int
	Role        string
	Portfolio   string
	RoleBadge   string
	TitleText   string
	MinAge      int
	SalaryText  string
	BWCost      int
	TrackMode   string
	Current     bool
	Targeting   bool
	Eligible    bool
	StatusText  string
	OddsText    string
	BlockReason string
	Command     kernel.CommandEnvelope
}

// CivicPartyView projects one persistent national political party on the parliament / election screen (v2.20.0 J1).
type CivicPartyView struct {
	ID             string
	Name           string
	Tier           string
	EconAxis       float64
	InstAxis       float64
	SeatSharePct   float64
	VoteSharePct   float64
	ApprovalPct    float64
	LeaderName     string
	InCoalition    bool
	IsRuling       bool
	Banned         bool
	FoundedByActor bool
	CandidateCount int
	VoteCommand    kernel.CommandEnvelope
	PrimaryCommand kernel.CommandEnvelope
}

// CivicBillView projects an active 3-stage parliamentary bill (v2.20.0 J3).
type CivicBillView struct {
	ID             string
	PolicyID       string
	PolicyLabel    string
	Stage          string
	StageLabel     string
	SupportPct     float64
	AmendmentsUsed int
	VetoedByExec   bool
	CanAmend       bool
	CanVoteFloor   bool
	CanSignVeto    bool
	CanOverride    bool
}

// CivicBudgetView projects annual national budget allocations & fiscal balance (v2.20.0 J3).
type CivicBudgetView struct {
	TaxRatePct          float64
	HealthcareShare     float64
	EducationShare      float64
	WelfareShare        float64
	DefenseShare        float64
	InfraShare          float64
	FiscalBalancePct    float64
	CanEnact            bool
	EnactCooldownMonths int
}

// CivicPostOfficeView projects the J4 Post-Presidency & Elder Statesperson loop.
type CivicPostOfficeView struct {
	Eligible               bool
	PeakOfficeText         string
	PensionActive          bool
	MonthlyPensionLocal    kernel.Amount
	MonthlyPensionText     string
	SecurityDetailActive   bool
	MemoirPublished        bool
	MemoirTitle            string
	MemoirRemainingMonths  int
	FoundationEstablished  bool
	FoundationFocus        string
	EnvoyMissionsCompleted int
	CanPublishMemoir       bool
	CanEstablishFoundation bool
	CanAcceptEnvoy         bool
}

// CivicRivalView projects one real KindPerson rival candidate in an active campaign/primary (v2.20.0 J2).
type CivicRivalView struct {
	EntityID   kernel.EntityID
	Name       string
	Reputation float64
}

// CivicOperationRow projects one active campaign or cadre advancement operation.
type CivicOperationRow struct {
	ActionKind  string
	Label       string
	Detail      string
	Eligible    bool
	BlockReason string
	OddsText    string
	Command     kernel.CommandEnvelope
}

// CivicPolicyRow projects one executive or legislative policy lever gated by civic rung.
type CivicPolicyRow struct {
	PolicyID    string
	Label       string
	MinRung     int
	Eligible    bool
	BlockReason string
	OddsText    string
	Command     kernel.CommandEnvelope
}

// CivicOfficeView projects the full Civic Office, Parliament, Budget & Post-Presidency panel for HUD, Desk, EndScreen & Modal.
type CivicOfficeView struct {
	CountryISO3          string
	CountryName          string
	Currency             kernel.ResourceID
	Symbol               string
	CivicTrack           string
	CivicTrackText       string
	SemiConstMonarchy    bool
	IsElectoral          bool
	SupportsOpposition   bool
	SupportsAppointment  bool
	NextCycleMonths      int
	NextCycleText        string
	ExecTermLimit        int
	ExecTermsServed      int
	TermLimitText        string
	InOffice             bool
	Rung                 int
	OfficeRole           string
	CabinetPortfolio     string
	PeakRung             int
	TitleKey             string
	TitleText            string
	OfficeSalaryLocal    kernel.Amount
	OfficeSalaryText     string
	ApprovalRating       float64
	ScandalHeat          float64
	TermsRemainingMonths int
	CampaignActive       bool
	CampaignTargetRung   int
	CampaignTargetRole   string
	CampaignTargetText   string
	CampaignMonthsLeft   int
	CampaignWarChest     kernel.Amount
	CampaignWarChestText string
	CampaignBoostPct     int
	CanAcceptIllicit     bool
	TaskforceActive      bool
	TaskforceMonthsLeft  int
	PartyID              string
	PartyName            string
	NominationPath       string
	PrimaryWon           bool
	IsPartyLeader        bool
	CanVote              bool
	VotesCast            int
	CanFoundParty        bool
	ImpeachedCount       int
	CensuredCount        int
	CoalitionDiameter    float64
	RuleOfLaw            float64
	CorruptionIndex      float64
	DebtToGDP            float64
	SovereignRating      string
	Ladder               []CivicLadderRow
	Parties              []CivicPartyView
	Rivals               []CivicRivalView
	ActiveBill           *CivicBillView
	NationalBudget       *CivicBudgetView
	PostOffice           *CivicPostOfficeView
	CampaignActions      []CivicOperationRow
	Policies             []CivicPolicyRow
}

// QueryCivicOffice projects current civic officeholding, national parliament, spatial coalitions, legislation, budget, and post-presidency state.
func (e *Engine) QueryCivicOffice(lang string) CivicOfficeView {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	v := CivicOfficeView{}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return v
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return v
	}
	prof := modern.EffectiveCountryCivic(cc)
	gov := modern.EffectiveCountryGovernance(cc)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	v.CountryISO3 = cc.ISO3
	if cEnt != nil {
		v.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
	}
	v.Currency = cc.Currency
	v.Symbol = e.currencySymbol(cc.Currency)
	v.CivicTrack = prof.CivicTrack
	v.CivicTrackText = e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.track."+prof.CivicTrack, nil))
	v.SemiConstMonarchy = prof.SemiConstMonarchy
	v.IsElectoral = modern.CivicIsElectoralCountry(prof.CivicTrack, prof.SemiConstMonarchy, 2)
	v.SupportsOpposition = prof.CivicTrack == modern.CivicTrackMDP
	v.SupportsAppointment = modern.CivicSupportsAppointment(prof.CivicTrack, 2)
	v.ExecTermLimit = prof.ExecTermLimit
	v.CoalitionDiameter = cc.CoalitionDiameter
	v.RuleOfLaw = gov.RuleOfLaw
	v.CorruptionIndex = gov.CorruptionIndex
	v.DebtToGDP = cc.DebtToGDP
	v.SovereignRating = cc.SovereignRating
	v.VotesCast = pc.VotesCastCount

	if cc.NextElectionTick > ws.Clock.Tick {
		v.NextCycleMonths = int(cc.NextElectionTick - ws.Clock.Tick)
	} else {
		// QA-26: Uninitialized or newly promoted countries fall back to a scheduled future cycle,
		// never displaying "< 1 month" / 0 on tick 0.
		v.NextCycleMonths = int(modern.DefaultNextElectionTick(cc, ws.Clock.Tick) - ws.Clock.Tick)
	}
	v.NextCycleText = FormatHumanDuration(v.NextCycleMonths, lang)

	switch {
	case prof.ExecTermLimit < 0:
		v.TermLimitText = e.RenderTextRef(lang, kernel.NewTextRef("ui.civic.term_non_elected", nil))
	case prof.ExecTermLimit == 0:
		v.TermLimitText = e.RenderTextRef(lang, kernel.NewTextRef("ui.civic.term_none", nil))
	default:
		if ru {
			v.TermLimitText = fmt.Sprintf("Макс. %d срок(а)", prof.ExecTermLimit)
		} else {
			v.TermLimitText = fmt.Sprintf("Max %d term(s)", prof.ExecTermLimit)
		}
	}

	if cc.AntiCorruptionUntilTick > ws.Clock.Tick {
		v.TaskforceActive = true
		v.TaskforceMonthsLeft = int(cc.AntiCorruptionUntilTick - ws.Clock.Tick)
	}

	// Parties projection (zero-value safe for legacy unticked saves).
	parties := cc.Parties
	if len(parties) == 0 {
		parties = modern.SeedCountryParties(cc.ISO3, prof.CivicTrack, prof.SemiConstMonarchy, ws.Seed)
	}
	for _, pt := range parties {
		pName := pt.CustomName
		if pName == "" {
			pName = e.RenderTextRef(lang, pt.NameRef)
		}
		leaderName := e.RenderTextRef(lang, kernel.NewTextRef("modern.npc.party_exec_fallback", nil))
		if pt.LeaderID != 0 {
			if lEnt := ws.Entities.Get(pt.LeaderID); lEnt != nil {
				leaderName = e.RenderTextRef(lang, lEnt.NameRef)
			}
		}
		if pt.LeaderID == actor.ID || pt.FoundedByActor {
			v.IsPartyLeader = true
		}
		rawVote, _ := MarshalPayload(CastElectionVotePayload{PartyID: pt.ID})
		rawPrim, _ := MarshalPayload(ContestPrimaryPayload{PartyID: pt.ID, TargetRung: 3})
		v.Parties = append(v.Parties, CivicPartyView{
			ID:             pt.ID,
			Name:           pName,
			Tier:           pt.Tier,
			EconAxis:       pt.EconAxis,
			InstAxis:       pt.InstAxis,
			SeatSharePct:   float64(pt.SeatShareBps) / 100.0,
			VoteSharePct:   float64(pt.VoteShareBps) / 100.0,
			ApprovalPct:    pt.ApprovalPct,
			LeaderName:     leaderName,
			InCoalition:    pt.InCoalition,
			IsRuling:       pt.IsRuling,
			Banned:         pt.Banned,
			FoundedByActor: pt.FoundedByActor,
			CandidateCount: len(pt.CandidateIDs),
			VoteCommand:    kernel.CommandEnvelope{Type: CmdCastElectionVote, Payload: rawVote},
			PrimaryCommand: kernel.CommandEnvelope{Type: CmdContestPrimary, Payload: rawPrim},
		})
	}

	// Vote & Found Party eligibility checks via read-only Preview.
	votePartyID := ""
	for _, pt := range v.Parties {
		if !pt.Banned {
			votePartyID = pt.ID
			break
		}
	}
	rawVoteDef, _ := MarshalPayload(CastElectionVotePayload{PartyID: votePartyID})
	v.CanVote = votePartyID != "" && e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdCastElectionVote, Payload: rawVoteDef}, true).Valid
	rawFoundDef, _ := MarshalPayload(FoundPoliticalPartyPayload{Name: e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.default_party_name", nil))})
	v.CanFoundParty = e.previewInternal(lang, kernel.CommandEnvelope{Type: CmdFoundPoliticalParty, Payload: rawFoundDef}, true).Valid

	wage := scaledCivicWage(ws, city, cc)
	co := pc.CivicOffice
	syn := loadSyndicate(actor, e.Components)
	if co != nil {
		v.PeakRung = co.PeakRung
		v.ExecTermsServed = co.ExecTermsServed
		v.ApprovalRating = co.ApprovalRating
		v.ScandalHeat = co.ScandalHeat
		v.CampaignWarChest = co.CampaignWarChestLocal
		v.CampaignWarChestText = e.FormatDisplayMoney(co.CampaignWarChestLocal, cc.Currency)
		v.PartyID = co.PartyID
		v.NominationPath = co.NominationPath
		v.PrimaryWon = co.PrimaryWon
		v.ImpeachedCount = co.ImpeachedCount
		v.CensuredCount = co.CensuredCount
		for _, pv := range v.Parties {
			if pv.ID == co.PartyID {
				v.PartyName = pv.Name
				break
			}
		}
		if co.Rung >= 1 && co.CountryID == pc.ResidenceCountryID {
			v.InOffice = true
			v.Rung = co.Rung
			v.OfficeRole = co.OfficeRole
			v.CabinetPortfolio = co.CabinetPortfolio
			v.TitleKey = co.TitleKey
			if v.TitleKey == "" {
				v.TitleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
			}
			v.TitleText = e.RenderTextRef(lang, kernel.NewTextRef(v.TitleKey, nil))
			v.OfficeSalaryLocal = kernel.Amount(math.Round(float64(wage) * modern.CivicRoleSalaryMult(co.OfficeRole, co.Rung)))
			v.OfficeSalaryText = e.FormatDisplayMoney(v.OfficeSalaryLocal, cc.Currency)
			if co.TermEndTick > ws.Clock.Tick {
				v.TermsRemainingMonths = int(co.TermEndTick - ws.Clock.Tick)
			}
		}
		if co.CampaignActive {
			v.CampaignActive = true
			v.CampaignTargetRung = co.CampaignTargetRung
			v.CampaignTargetRole = co.CampaignTargetRole
			tKey := modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.CampaignTargetRung, co.CampaignTargetRole, co.CampaignTargetPortfolio)
			v.CampaignTargetText = e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil))
			if co.CampaignResolveTick > ws.Clock.Tick {
				v.CampaignMonthsLeft = int(co.CampaignResolveTick - ws.Clock.Tick)
			}
			v.CampaignBoostPct = int(math.Round(co.CampaignBoostLogOdds * 100))
			for _, rid := range co.CampaignRivalIDs {
				if rEnt := ws.Entities.Get(rid); rEnt != nil && rEnt.Alive {
					v.Rivals = append(v.Rivals, CivicRivalView{
						EntityID:   rid,
						Name:       e.RenderTextRef(lang, rEnt.NameRef),
						Reputation: rEnt.BaseStats["core:stat:reputation"],
					})
				}
			}
		}
		if (co.Rung >= 1 || co.CampaignActive) && (syn.Rank > 0 || len(syn.Bribes) > 0 || pc.UnderworldRep >= 35) {
			v.CanAcceptIllicit = true
		}
		if po := co.PostOffice; po != nil && po.Eligible {
			peakKey := modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, max(co.PeakRung, 4), po.PeakOfficeRole, "")
			rawMem, _ := MarshalPayload(PublishPoliticalMemoirPayload{Title: e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.default_memoir_title", nil))})
			rawFnd, _ := MarshalPayload(EstablishPresidentialFoundationPayload{Focus: modern.FoundationFocusScholarships})
			rawEnv, _ := MarshalPayload(AcceptEnvoyMissionPayload{MissionKind: modern.EnvoyMissionScarMediation})
			v.PostOffice = &CivicPostOfficeView{
				Eligible:               true,
				PeakOfficeText:         e.RenderTextRef(lang, kernel.NewTextRef(peakKey, nil)),
				PensionActive:          po.PensionActive,
				MonthlyPensionLocal:    po.MonthlyPensionLocal,
				MonthlyPensionText:     e.FormatDisplayMoney(po.MonthlyPensionLocal, cc.Currency),
				SecurityDetailActive:   po.SecurityDetailActive,
				MemoirPublished:        po.MemoirPublished,
				MemoirTitle:            po.MemoirTitle,
				MemoirRemainingMonths:  po.MemoirRemainingMonths,
				FoundationEstablished:  po.FoundationEstablished,
				FoundationFocus:        po.FoundationFocus,
				EnvoyMissionsCompleted: po.EnvoyMissionsCompleted,
				CanPublishMemoir:       e.Preview(lang, kernel.CommandEnvelope{Type: CmdPublishPoliticalMemoir, Payload: rawMem}).Valid,
				CanEstablishFoundation: e.Preview(lang, kernel.CommandEnvelope{Type: CmdEstablishPresidentialFoundation, Payload: rawFnd}).Valid,
				CanAcceptEnvoy:         e.Preview(lang, kernel.CommandEnvelope{Type: CmdAcceptEnvoyMission, Payload: rawEnv}).Valid,
			}
		}
	}

	// Active 3-stage Legislative Bill projection (v2.20.0 J3).
	if bill := cc.ActiveBill; bill != nil {
		stageLbl := e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.bill_stage."+bill.Stage, nil))
		isHead := modern.IsHeadOfGovernment(co, prof.CivicTrack)
		v.ActiveBill = &CivicBillView{
			ID:             bill.ID,
			PolicyID:       bill.PolicyID,
			PolicyLabel:    e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.policy."+bill.PolicyID, nil)),
			Stage:          bill.Stage,
			StageLabel:     stageLbl,
			SupportPct:     float64(bill.SupportBps) / 100.0,
			AmendmentsUsed: bill.AmendmentsUsed,
			VetoedByExec:   bill.VetoedByExec,
			CanAmend:       co != nil && co.Rung >= 3 && (bill.Stage == modern.BillStageCommitteeDraft || bill.Stage == modern.BillStageFloorAmendment) && bill.AmendmentsUsed < 3,
			CanVoteFloor:   co != nil && co.Rung >= 3 && (bill.Stage == modern.BillStageCommitteeDraft || bill.Stage == modern.BillStageFloorAmendment),
			CanSignVeto:    isHead && bill.Stage == modern.BillStageExecutiveDesk,
			CanOverride:    co != nil && co.Rung >= 3 && bill.Stage == modern.BillStageVetoed && !bill.OverrideAttempted,
		}
	}

	// National Budget projection (v2.20.0 J3).
	nb := modern.DefaultNationalBudget(cc)
	if cc.NationalBudget != nil {
		nb = *cc.NationalBudget
	}
	rawBud, _ := MarshalPayload(SetNationalBudgetPayload{
		TaxRatePct: nb.TaxRatePct, HealthcareShare: nb.HealthcareShare, EducationShare: nb.EducationShare,
		WelfareShare: nb.WelfareShare, DefenseShare: nb.DefenseShare, InfraShare: nb.InfraShare,
	})
	budPrev := e.Preview(lang, kernel.CommandEnvelope{Type: CmdSetNationalBudget, Payload: rawBud})
	cdBud := 0
	if cc.NationalBudget != nil && cc.NationalBudget.LastEnactedTick > 0 && ws.Clock.Tick < cc.NationalBudget.LastEnactedTick+12 {
		cdBud = int((cc.NationalBudget.LastEnactedTick + 12) - ws.Clock.Tick)
	}
	v.NationalBudget = &CivicBudgetView{
		TaxRatePct:          nb.TaxRatePct,
		HealthcareShare:     nb.HealthcareShare,
		EducationShare:      nb.EducationShare,
		WelfareShare:        nb.WelfareShare,
		DefenseShare:        nb.DefenseShare,
		InfraShare:          nb.InfraShare,
		FiscalBalancePct:    nb.FiscalBalancePct,
		CanEnact:            budPrev.Valid,
		EnactCooldownMonths: cdBud,
	}

	// Build expanded 8-role Constitutional Office Ladder (J2).
	type ladderSpec struct {
		rung      int
		role      string
		portfolio string
		badge     string
	}
	specs := []ladderSpec{
		{1, modern.OfficeRoleCouncilor, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r1", nil))},
		{2, modern.OfficeRoleMayor, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r2", nil))},
		{3, modern.OfficeRoleGovernor, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r3_e", nil))},
		{3, modern.OfficeRoleLegislator, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r3_l", nil))},
		{3, modern.OfficeRoleSpeakerLead, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r3_s", nil))},
		{4, modern.OfficeRoleCabinet, modern.CabinetFinance, e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r4_c", nil))},
		{4, modern.OfficeRoleVP, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r4_v", nil))},
		{5, modern.OfficeRoleHeadOfGov, "", e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.r5", nil))},
	}
	for _, sp := range specs {
		tKey := modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, sp.rung, sp.role, sp.portfolio)
		salLocal := kernel.Amount(math.Round(float64(wage) * modern.CivicRoleSalaryMult(sp.role, sp.rung)))
		bw := modern.CivicOfficeBandwidthCost(&modern.CivicOfficeState{Rung: sp.rung, OfficeRole: sp.role}, prof.CivicTrack, modern.LegalStatusClean)

		var cmd kernel.CommandEnvelope
		var mode string
		switch {
		case modern.CivicRoleIsElectoral(prof.CivicTrack, prof.SemiConstMonarchy, sp.role, sp.rung):
			raw, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: sp.rung, TargetRole: sp.role, Portfolio: sp.portfolio})
			cmd = kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: raw}
			mode = "electoral"
		case modern.CivicRoleSupportsAppointment(prof.CivicTrack, sp.role, sp.rung):
			raw, _ := MarshalPayload(ApplyCivicAppointmentPayload{TargetRung: sp.rung, TargetRole: sp.role, Portfolio: sp.portfolio})
			cmd = kernel.CommandEnvelope{Type: CmdApplyCivicAppointment, Payload: raw}
			mode = "appointment"
		default:
			raw, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: sp.rung, TargetRole: sp.role, Opposition: true})
			cmd = kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: raw}
			mode = "opposition"
		}

		prev := e.Preview(lang, cmd)
		isCur := co != nil && co.CountryID == pc.ResidenceCountryID &&
			((co.OfficeRole != "" && co.OfficeRole == sp.role) || (co.OfficeRole == "" && co.Rung == sp.rung && (sp.role == modern.DefaultRoleForRung(prof.CivicTrack, sp.rung))))
		isTgt := co != nil && co.CampaignActive &&
			((co.CampaignTargetRole != "" && co.CampaignTargetRole == sp.role) || (co.CampaignTargetRole == "" && co.CampaignTargetRung == sp.rung && sp.role == modern.DefaultRoleForRung(prof.CivicTrack, sp.rung)))
		status := prev.BadgeText
		oddsTxt := "-"
		if prev.Odds != nil {
			oddsTxt = fmt.Sprintf("%.0f%%", prev.Odds.FinalOdds*100)
		}
		if isCur {
			status = pick("[In Office]", "[На посту]")
		} else if isTgt {
			status = pick("[Running]", "[Выдвинут]")
		}
		v.Ladder = append(v.Ladder, CivicLadderRow{
			Rung:        sp.rung,
			Role:        sp.role,
			Portfolio:   sp.portfolio,
			RoleBadge:   sp.badge,
			TitleText:   e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil)),
			MinAge:      modern.CivicRoleMinAge(sp.role, sp.rung),
			SalaryText:  e.FormatDisplayMoney(salLocal, cc.Currency),
			BWCost:      bw,
			TrackMode:   mode,
			Current:     isCur,
			Targeting:   isTgt,
			Eligible:    prev.Valid,
			StatusText:  status,
			OddsText:    oddsTxt,
			BlockReason: prev.ErrorText,
			Command:     cmd,
		})
	}
	if prof.CivicTrack == modern.CivicTrackMDP {
		tKey := modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, 3, modern.OfficeRoleLegislator, "")
		salLocal := kernel.Amount(math.Round(float64(wage) * modern.CivicRoleSalaryMult(modern.OfficeRoleLegislator, 3)))
		rawOpp, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: 3, TargetRole: modern.OfficeRoleLegislator, Opposition: true})
		cmdOpp := kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: rawOpp}
		prevOpp := e.Preview(lang, cmdOpp)
		oddsTxt := "-"
		if prevOpp.Odds != nil {
			oddsTxt = fmt.Sprintf("%.0f%%", prevOpp.Odds.FinalOdds*100)
		}
		v.Ladder = append(v.Ladder, CivicLadderRow{
			Rung:        3,
			Role:        modern.OfficeRoleLegislator,
			RoleBadge:   e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.badge.opp", nil)),
			TitleText:   e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil)) + pick(" (Opposition)", " (Оппозиция)"),
			MinAge:      modern.CivicRoleMinAge(modern.OfficeRoleLegislator, 3),
			SalaryText:  e.FormatDisplayMoney(salLocal, cc.Currency),
			BWCost:      55,
			TrackMode:   "opposition",
			Eligible:    prevOpp.Valid,
			StatusText:  prevOpp.BadgeText,
			OddsText:    oddsTxt,
			BlockReason: prevOpp.ErrorText,
			Command:     cmdOpp,
		})
	}

	// Build Campaign / Cadre Action Rows.
	campKinds := []struct {
		kind   string
		detail string
	}{
		{modern.CivicActFundraise, pick("Raises external escrow war chest (+8% boost)", "Пополняет фонд из пожертвований (+8%)")},
		{modern.CivicActMediaBlitz, pick("Spends war chest / cash on ads (+22% boost)", "Медиа-реклама из фонда / наличных (+22%)")},
		{modern.CivicActTownHall, pick("Low-cost grassroots outreach (+18%, +1.5 Rep)", "Встречи в округе (+18%, +1.5 реп.)")},
		{modern.CivicActPolicyBrief, pick("Publish technocratic KPI record (+22%, +1.5 Rep)", "Отчёт о результатах (+22%, +1.5 реп.)")},
		{modern.CivicActPatronageNet, pick("Elite coalition & institutional push (+25%)", "Поддержка элит и фракций (+25%)")},
	}
	for _, ck := range campKinds {
		raw, _ := MarshalPayload(CampaignActionPayload{Kind: ck.kind})
		cmd := kernel.CommandEnvelope{Type: CmdCampaignAction, Payload: raw}
		prev := e.Preview(lang, cmd)
		v.CampaignActions = append(v.CampaignActions, CivicOperationRow{
			ActionKind:  ck.kind,
			Label:       e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.camp."+ck.kind, nil)),
			Detail:      ck.detail,
			Eligible:    prev.Valid,
			BlockReason: prev.ErrorText,
			Command:     cmd,
		})
	}

	// Build Official Policy Levers (including J2 Governor & Cabinet portfolio levers).
	polDefs := []struct {
		id      string
		minRung int
	}{
		{modern.CivicPolicyAntiCorruption, 2},
		{modern.CivicPolicyLocalPolicing, 2},
		{modern.CivicPolicyLocalCostRelief, 2},
		{modern.CivicPolicyRegionalZoning, 3},
		{modern.CivicPolicyRegionalInfra, 3},
		{modern.CivicPolicyDisasterPrep, 3},
		{modern.CivicPolicyTaxCut, 3},
		{modern.CivicPolicyTaxHike, 3},
		{modern.CivicPolicyEaseControls, 3},
		{modern.CivicPolicyEduFunding, 3},
		{modern.CivicPolicyHealthSubsidy, 4},
		{modern.CivicPolicyJudicialReform, 4},
		{modern.CivicPolicyDefenseAct, 4},
		{modern.CivicPolicyForeignTradeAct, 4},
	}
	for _, pd := range polDefs {
		raw, _ := MarshalPayload(EnactCivicPolicyPayload{PolicyID: pd.id})
		cmd := kernel.CommandEnvelope{Type: CmdEnactCivicPolicy, Payload: raw}
		prev := e.Preview(lang, cmd)
		oddsTxt := pick("Direct", "Указ")
		if prev.Odds != nil && !prev.Odds.Deterministic {
			oddsTxt = fmt.Sprintf("%.0f%%", prev.Odds.FinalOdds*100)
		}
		v.Policies = append(v.Policies, CivicPolicyRow{
			PolicyID:    pd.id,
			Label:       e.RenderTextRef(lang, kernel.NewTextRef("modern.civic.policy."+pd.id, nil)),
			MinRung:     pd.minRung,
			Eligible:    prev.Valid,
			BlockReason: prev.ErrorText,
			OddsText:    oddsTxt,
			Command:     cmd,
		})
	}

	return v
}

func (e *Engine) actorCivicSalaryLocal(ws *kernel.WorldState, actor *kernel.Entity, pc modern.PersonComponent, cc modern.CountryComponent) (rung int, titleKey string, salaryLocal kernel.Amount, campaignActive bool, approval float64) {
	if ws == nil || actor == nil || pc.CivicOffice == nil {
		return 0, "", 0, false, 0
	}
	co := pc.CivicOffice
	campaignActive = co.CampaignActive
	approval = co.ApprovalRating
	if co.Rung < 1 || co.CountryID != pc.ResidenceCountryID {
		return 0, "", 0, campaignActive, approval
	}
	prof := modern.EffectiveCountryCivic(cc)
	titleKey = co.TitleKey
	if titleKey == "" {
		titleKey = modern.CivicTitleKeyForRole(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung, co.OfficeRole, co.CabinetPortfolio)
	}
	var city modern.CityComponent
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity)
	}
	wage := scaledCivicWage(ws, city, cc)
	salaryLocal = kernel.Amount(math.Round(float64(wage) * modern.CivicRoleSalaryMult(co.OfficeRole, co.Rung)))
	return co.Rung, titleKey, salaryLocal, campaignActive, approval
}

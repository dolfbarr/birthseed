package sim

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// CivicLadderRow projects one Rung 1..4 public office tier with live Plan() eligibility and odds.
type CivicLadderRow struct {
	Rung        int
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

// CivicOfficeView projects the full Civic Office & Electoral Politics panel for HUD, Desk, EndScreen & Modal.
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
	CampaignTargetText   string
	CampaignMonthsLeft   int
	CampaignWarChest     kernel.Amount
	CampaignWarChestText string
	CampaignBoostPct     int
	CanAcceptIllicit     bool
	TaskforceActive      bool
	TaskforceMonthsLeft  int
	Ladder               []CivicLadderRow
	CampaignActions      []CivicOperationRow
	Policies             []CivicPolicyRow
}

// QueryCivicOffice projects current civic officeholding, active campaign, constitutional track, and policy levers.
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

	if cc.NextElectionTick > ws.Clock.Tick {
		v.NextCycleMonths = int(cc.NextElectionTick - ws.Clock.Tick)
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
		if co.Rung >= 1 && co.CountryID == pc.ResidenceCountryID {
			v.InOffice = true
			v.Rung = co.Rung
			v.TitleKey = co.TitleKey
			if v.TitleKey == "" {
				v.TitleKey = modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung)
			}
			v.TitleText = e.RenderTextRef(lang, kernel.NewTextRef(v.TitleKey, nil))
			v.OfficeSalaryLocal = kernel.Amount(math.Round(float64(wage) * modern.CivicSalaryWageMult(co.Rung)))
			v.OfficeSalaryText = e.FormatDisplayMoney(v.OfficeSalaryLocal, cc.Currency)
			if co.TermEndTick > ws.Clock.Tick {
				v.TermsRemainingMonths = int(co.TermEndTick - ws.Clock.Tick)
			}
		}
		if co.CampaignActive {
			v.CampaignActive = true
			v.CampaignTargetRung = co.CampaignTargetRung
			tKey := modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, co.CampaignTargetRung)
			v.CampaignTargetText = e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil))
			if co.CampaignResolveTick > ws.Clock.Tick {
				v.CampaignMonthsLeft = int(co.CampaignResolveTick - ws.Clock.Tick)
			}
			v.CampaignBoostPct = int(math.Round(co.CampaignBoostLogOdds * 100))
		}
		if (co.Rung >= 1 || co.CampaignActive) && (syn.Rank > 0 || len(syn.Bribes) > 0 || pc.UnderworldRep >= 35) {
			v.CanAcceptIllicit = true
		}
	}

	// Build Rung 1..4 Ladder options.
	for rung := 1; rung <= 4; rung++ {
		tKey := modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, rung)
		salLocal := kernel.Amount(math.Round(float64(wage) * modern.CivicSalaryWageMult(rung)))
		bw := modern.CivicOfficeBandwidthCost(&modern.CivicOfficeState{Rung: rung}, prof.CivicTrack, modern.LegalStatusClean)

		var cmd kernel.CommandEnvelope
		var mode string
		switch {
		case modern.CivicIsElectoralCountry(prof.CivicTrack, prof.SemiConstMonarchy, rung):
			raw, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: rung})
			cmd = kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: raw}
			mode = "electoral"
		case prof.CivicTrack == modern.CivicTrackMDP && rung >= 3:
			// Show Appointive Ruling-Bloc path on default row; opposition available when not high-rung.
			raw, _ := MarshalPayload(ApplyCivicAppointmentPayload{TargetRung: rung})
			cmd = kernel.CommandEnvelope{Type: CmdApplyCivicAppointment, Payload: raw}
			mode = "appointment"
		case modern.CivicSupportsAppointment(prof.CivicTrack, rung):
			raw, _ := MarshalPayload(ApplyCivicAppointmentPayload{TargetRung: rung})
			cmd = kernel.CommandEnvelope{Type: CmdApplyCivicAppointment, Payload: raw}
			mode = "appointment"
		default:
			raw, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: rung, Opposition: true})
			cmd = kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: raw}
			mode = "opposition"
		}

		prev := e.Preview(lang, cmd)
		isCur := co != nil && co.Rung == rung && co.CountryID == pc.ResidenceCountryID
		isTgt := co != nil && co.CampaignActive && co.CampaignTargetRung == rung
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
			Rung:        rung,
			TitleText:   e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil)),
			MinAge:      modern.CivicRungMinAge(rung),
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
		// Also offer explicit Opposition Challenger ballot race for MDP regimes.
		tKey := modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, 3)
		salLocal := kernel.Amount(math.Round(float64(wage) * modern.CivicSalaryWageMult(3)))
		rawOpp, _ := MarshalPayload(DeclareCandidacyPayload{TargetRung: 3, Opposition: true})
		cmdOpp := kernel.CommandEnvelope{Type: CmdDeclareCandidacy, Payload: rawOpp}
		prevOpp := e.Preview(lang, cmdOpp)
		oddsTxt := "-"
		if prevOpp.Odds != nil {
			oddsTxt = fmt.Sprintf("%.0f%%", prevOpp.Odds.FinalOdds*100)
		}
		v.Ladder = append(v.Ladder, CivicLadderRow{
			Rung:        3,
			TitleText:   e.RenderTextRef(lang, kernel.NewTextRef(tKey, nil)) + pick(" (Opposition)", " (Оппозиция)"),
			MinAge:      modern.CivicRungMinAge(3),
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

	// Build Official Policy Levers.
	polDefs := []struct {
		id      string
		minRung int
	}{
		{modern.CivicPolicyAntiCorruption, 2},
		{modern.CivicPolicyLocalPolicing, 2},
		{modern.CivicPolicyLocalCostRelief, 2},
		{modern.CivicPolicyTaxCut, 3},
		{modern.CivicPolicyTaxHike, 3},
		{modern.CivicPolicyEaseControls, 3},
		{modern.CivicPolicyEduFunding, 3},
		{modern.CivicPolicyHealthSubsidy, 4},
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
		titleKey = modern.CivicTitleKey(prof.CivicTrack, prof.SemiConstMonarchy, co.Rung)
	}
	var city modern.CityComponent
	if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
		city, _, _ = kernel.GetComponent[modern.CityComponent](ciEnt, e.Components, modern.CompCity)
	}
	wage := scaledCivicWage(ws, city, cc)
	salaryLocal = kernel.Amount(math.Round(float64(wage) * modern.CivicSalaryWageMult(co.Rung)))
	return co.Rung, titleKey, salaryLocal, campaignActive, approval
}

package sim

import (
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// SecretRowView is a transport-safe, Fog-of-War filtered projection of one SecretRecord.
type SecretRowView struct {
	ID                    string          `json:"id"`
	SubjectID             kernel.EntityID `json:"subject_id"`
	SubjectName           string          `json:"subject_name"`
	Category              string          `json:"category"`
	Kind                  string          `json:"kind"`
	KindLabel             string          `json:"kind_label"`
	Severity              float64         `json:"severity"`
	SeverityBand          string          `json:"severity_band"`
	EvidenceStrength      float64         `json:"evidence_strength,omitempty"` // 0 when masked in Play mode
	EvidenceBand          string          `json:"evidence_band"`
	IntelTier             uint8           `json:"intel_tier"` // 0=unknown(sandbox), 1=suspected, 2=confirmed
	WitnessCount          int             `json:"witness_count"`
	KnownHoldersCount     int             `json:"known_holders_count"`
	HasActiveNDA          bool            `json:"has_active_nda"`
	NDAMonthsLeft         int             `json:"nda_months_left,omitempty"`
	StatuteMonthsLeft     int             `json:"statute_months_left,omitempty"`
	Exposed               bool            `json:"exposed"`
	PreemptivelyConfessed bool            `json:"preemptively_confessed,omitempty"`
	LeverageDemandActive  bool            `json:"leverage_demand_active,omitempty"`
}

// CovertOpRowView projects an active multi-month covert operation for TUI/API display.
type CovertOpRowView struct {
	ID          string          `json:"id"`
	TargetID    kernel.EntityID `json:"target_id"`
	TargetName  string          `json:"target_name"`
	OpKind      string          `json:"op_kind"`
	OpKindLabel string          `json:"op_kind_label"`
	MonthsLeft  int             `json:"months_left"`
	Bandwidth   int             `json:"bandwidth"`
	SuccessPct  int             `json:"success_pct"`
	DetectPct   int             `json:"detect_pct"`
}

// InsiderTipRowView projects an active pre-earnings / idiosyncratic market tip.
type InsiderTipRowView struct {
	ID            string          `json:"id"`
	MarketID      kernel.EntityID `json:"market_id"`
	MarketName    string          `json:"market_name"`
	Direction     int             `json:"direction"` // +1 bullish | -1 bearish
	DirectionText string          `json:"direction_text"`
	MagnitudeBps  int64           `json:"magnitude_bps"`
	MonthsLeft    int             `json:"months_left"`
	Consumed      bool            `json:"consumed"`
}

// SecretsView is the complete Fog-of-War filtered projection for SecretsModal, Drawer & HUD.
type SecretsView struct {
	IsSandbox              bool                `json:"is_sandbox"`
	ExposureRiskBand       string              `json:"exposure_risk_band"`
	ExposureRiskText       string              `json:"exposure_risk_text"`
	CounterIntelMonthsLeft int                 `json:"counter_intel_months_left"`
	BandwidthUsed          int                 `json:"bandwidth_used"`
	OwnSecrets             []SecretRowView     `json:"own_secrets,omitempty"`
	LeverageSecrets        []SecretRowView     `json:"leverage_secrets,omitempty"`
	ActiveOps              []CovertOpRowView   `json:"active_ops,omitempty"`
	InsiderTips            []InsiderTipRowView `json:"insider_tips,omitempty"`
	SandboxHidden          []SecretRowView     `json:"sandbox_hidden,omitempty"` // strictly nil when !IsSandbox
}

// QuerySecrets returns a strictly read-only, Fog-of-War projected secrets & espionage view.
func (e *Engine) QuerySecrets(lang string) SecretsView {
	tr := func(key string) string {
		return e.RenderTextRef(lang, kernel.NewTextRef(key, nil))
	}
	ws := e.State
	actorID := ws.ActiveActorID
	if actorID == 0 {
		return SecretsView{ExposureRiskBand: modern.ExposureBandQuiet, ExposureRiskText: tr("modern.secret.band.quiet")}
	}
	actor := ws.Entities.Get(actorID)
	if actor == nil {
		return SecretsView{ExposureRiskBand: modern.ExposureBandQuiet, ExposureRiskText: tr("modern.secret.band.quiet")}
	}
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	isSandbox := pc.Mode == modern.LaunchModeCustomBirth
	now := ws.Clock.Tick

	_, sc, okS := modern.FindSecretsStore(ws, e.Components)
	if !okS {
		return SecretsView{
			IsSandbox:        isSandbox,
			ExposureRiskBand: modern.ExposureBandQuiet,
			ExposureRiskText: tr("modern.secret.band.quiet"),
		}
	}

	band := modern.ComputeExposureRiskBand(sc, actorID, now)
	ciLeft := 0
	if sc.CounterIntelActorID == actorID && sc.CounterIntelUntilTick > now {
		ciLeft = int(sc.CounterIntelUntilTick - now)
	}
	out := SecretsView{
		IsSandbox:              isSandbox,
		ExposureRiskBand:       band,
		ExposureRiskText:       tr("modern.secret.band." + band),
		CounterIntelMonthsLeft: ciLeft,
		BandwidthUsed:          modern.SecretsBandwidthCost(ws, e.Components, actorID, pc.LegalStatus),
	}

	entityLabel := func(id kernel.EntityID) string {
		if ent := ws.Entities.Get(id); ent != nil {
			if name := e.RenderTextRef(lang, ent.NameRef); name != "" {
				return name
			}
		}
		return tr("modern.secret.unknown_entity")
	}

	sevBand := func(sev float64) string {
		switch {
		case sev >= 75:
			return tr("modern.secret.sev.critical")
		case sev >= 50:
			return tr("modern.secret.sev.high")
		default:
			return tr("modern.secret.sev.low")
		}
	}

	evBand := func(ev float64) string {
		switch {
		case ev >= 70:
			return tr("modern.secret.ev.strong")
		case ev >= 35:
			return tr("modern.secret.ev.moderate")
		default:
			return tr("modern.secret.ev.weak")
		}
	}

	for i := range sc.Secrets {
		sec := sc.Secrets[i]
		ndaLeft := 0
		if sec.NDAExpiresTick > now {
			ndaLeft = int(sec.NDAExpiresTick - now)
		}
		statuteLeft := 0
		if sec.StatuteExpiryTick > now {
			statuteLeft = int(sec.StatuteExpiryTick - now)
		}
		if sec.SubjectID == actorID {
			tier, _ := modern.GetIntelTier(sc, actorID, sec.ID)
			knownHolders := 0
			if isSandbox || tier >= modern.IntelConfirmed {
				for _, hid := range sec.HolderIDs {
					if hid != actorID {
						knownHolders++
					}
				}
			}
			evShown := 0.0
			if isSandbox || sec.ExposedTick > 0 {
				evShown = sec.EvidenceStrength
			}
			out.OwnSecrets = append(out.OwnSecrets, SecretRowView{
				ID:                    sec.ID,
				SubjectID:             sec.SubjectID,
				SubjectName:           entityLabel(sec.SubjectID),
				Category:              sec.Category,
				Kind:                  sec.Kind,
				KindLabel:             tr("modern.secret.kind." + sec.Kind),
				Severity:              sec.Severity,
				SeverityBand:          sevBand(sec.Severity),
				EvidenceStrength:      evShown,
				EvidenceBand:          evBand(sec.EvidenceStrength),
				IntelTier:             modern.IntelConfirmed,
				WitnessCount:          len(sec.WitnessIDs),
				KnownHoldersCount:     knownHolders,
				HasActiveNDA:          sec.NDAContractID != 0 || sec.NDAExpiresTick > now,
				NDAMonthsLeft:         ndaLeft,
				StatuteMonthsLeft:     statuteLeft,
				Exposed:               sec.ExposedTick > 0,
				PreemptivelyConfessed: sec.PreemptivelyConfessed,
				LeverageDemandActive:  sec.LeverageDemandActive,
			})
			continue
		}

		// Other entity's secret: strictly respect Fog-of-War tiers!
		confirmed := slices.Contains(sec.HolderIDs, actorID)
		tier, _ := modern.GetIntelTier(sc, actorID, sec.ID)
		if confirmed && tier < modern.IntelConfirmed {
			tier = modern.IntelConfirmed
		}
		if tier == modern.IntelConfirmed || sec.ExposedTick > 0 {
			out.LeverageSecrets = append(out.LeverageSecrets, SecretRowView{
				ID:                sec.ID,
				SubjectID:         sec.SubjectID,
				SubjectName:       entityLabel(sec.SubjectID),
				Category:          sec.Category,
				Kind:              sec.Kind,
				KindLabel:         tr("modern.secret.kind." + sec.Kind),
				Severity:          sec.Severity,
				SeverityBand:      sevBand(sec.Severity),
				EvidenceStrength:  sec.EvidenceStrength,
				EvidenceBand:      evBand(sec.EvidenceStrength),
				IntelTier:         modern.IntelConfirmed,
				WitnessCount:      len(sec.WitnessIDs),
				KnownHoldersCount: len(sec.HolderIDs),
				HasActiveNDA:      sec.NDAContractID != 0 || sec.NDAExpiresTick > now,
				NDAMonthsLeft:     ndaLeft,
				StatuteMonthsLeft: statuteLeft,
				Exposed:           sec.ExposedTick > 0,
			})
		} else if tier == modern.IntelSuspected {
			kindLbl := tr("modern.secret.suspected." + sec.Category)
			if isSandbox {
				kindLbl = tr("modern.secret.kind." + sec.Kind)
			}
			out.LeverageSecrets = append(out.LeverageSecrets, SecretRowView{
				ID:                sec.ID,
				SubjectID:         sec.SubjectID,
				SubjectName:       entityLabel(sec.SubjectID),
				Category:          sec.Category,
				Kind:              sec.Kind,
				KindLabel:         kindLbl,
				Severity:          sec.Severity,
				SeverityBand:      sevBand(sec.Severity),
				EvidenceBand:      tr("modern.secret.ev.unverified"),
				IntelTier:         modern.IntelSuspected,
				WitnessCount:      min(1, len(sec.WitnessIDs)),
				StatuteMonthsLeft: statuteLeft,
			})
		} else if isSandbox {
			out.SandboxHidden = append(out.SandboxHidden, SecretRowView{
				ID:                sec.ID,
				SubjectID:         sec.SubjectID,
				SubjectName:       entityLabel(sec.SubjectID),
				Category:          sec.Category,
				Kind:              sec.Kind,
				KindLabel:         tr("modern.secret.kind." + sec.Kind),
				Severity:          sec.Severity,
				SeverityBand:      sevBand(sec.Severity),
				EvidenceStrength:  sec.EvidenceStrength,
				EvidenceBand:      evBand(sec.EvidenceStrength),
				IntelTier:         modern.IntelUnknown,
				WitnessCount:      len(sec.WitnessIDs),
				KnownHoldersCount: len(sec.HolderIDs),
				StatuteMonthsLeft: statuteLeft,
			})
		}
	}

	for i := range sc.ActiveOps {
		op := sc.ActiveOps[i]
		if op.OperatorID != actorID {
			continue
		}
		mLeft := 0
		if op.ResolveTick > now {
			mLeft = int(op.ResolveTick - now)
		}
		out.ActiveOps = append(out.ActiveOps, CovertOpRowView{
			ID:          op.ID,
			TargetID:    op.TargetID,
			TargetName:  entityLabel(op.TargetID),
			OpKind:      op.OpKind,
			OpKindLabel: tr("modern.secret.op." + op.OpKind),
			MonthsLeft:  mLeft,
			Bandwidth:   op.BandwidthCost,
			SuccessPct:  int(op.SuccessOdds * 100),
			DetectPct:   int(op.DetectionRisk * 100),
		})
	}

	for i := range sc.InsiderTips {
		tip := sc.InsiderTips[i]
		if tip.HolderID != actorID || now > tip.ExpiresTick {
			continue
		}
		dirKey := "modern.secret.tip.bullish"
		if tip.PredictedDirection < 0 {
			dirKey = "modern.secret.tip.bearish"
		}
		out.InsiderTips = append(out.InsiderTips, InsiderTipRowView{
			ID:            tip.ID,
			MarketID:      tip.MarketID,
			MarketName:    entityLabel(tip.MarketID),
			Direction:     tip.PredictedDirection,
			DirectionText: tr(dirKey),
			MagnitudeBps:  tip.MagnitudeBps,
			MonthsLeft:    max(1, int(tip.ExpiresTick-now)),
			Consumed:      tip.Consumed,
		})
	}

	return out
}

func (e *Engine) secretsHUDMetrics() (ownCount, leverageCount, activeOps int, riskBand string) {
	ws := e.State
	actorID := ws.ActiveActorID
	if actorID == 0 {
		return 0, 0, 0, modern.ExposureBandQuiet
	}
	_, sc, okS := modern.FindSecretsStore(ws, e.Components)
	if !okS {
		return 0, 0, 0, modern.ExposureBandQuiet
	}
	for i := range sc.Secrets {
		sec := sc.Secrets[i]
		if sec.ExposedTick > 0 {
			continue
		}
		if sec.SubjectID == actorID {
			ownCount++
		} else if slices.Contains(sec.HolderIDs, actorID) {
			leverageCount++
		} else if t, _ := modern.GetIntelTier(sc, actorID, sec.ID); t == modern.IntelSuspected {
			leverageCount++
		}
	}
	for i := range sc.ActiveOps {
		if sc.ActiveOps[i].OperatorID == actorID {
			activeOps++
		}
	}
	return ownCount, leverageCount, activeOps, modern.ComputeExposureRiskBand(sc, actorID, ws.Clock.Tick)
}

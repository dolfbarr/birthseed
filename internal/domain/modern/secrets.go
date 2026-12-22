package modern

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/kernel"
)

// Capacity bounds, epistemic tiers, categories, closed secret kinds, op kinds, and interrupt IDs.
const (
	MaxActiveSecrets   = 64
	MaxArchivedSecrets = 32
	MaxActiveCovertOps = 16
	MaxInsiderTips     = 6

	IntelUnknown   uint8 = 0
	IntelSuspected uint8 = 1
	IntelConfirmed uint8 = 2

	SecretCatPersonal  = "personal"
	SecretCatFinancial = "financial"
	SecretCatCivic     = "civic"
	SecretCatCriminal  = "criminal"

	SecretKindHiddenAffair         = "hidden_affair"
	SecretKindUndisclosedAddiction = "undisclosed_addiction"
	SecretKindHiddenPaternity      = "hidden_paternity"
	SecretKindUndeclaredOffshore   = "undeclared_offshore" //nolint:gosec // domain secret kind identifier, not a credential
	SecretKindInsiderTrading       = "insider_trading"
	SecretKindAccountingFraud      = "accounting_fraud"
	SecretKindTradeSecretTheft     = "trade_secret_theft"
	SecretKindBribery              = "bribery"
	SecretKindElectionInterference = "election_interference"
	SecretKindKompromat            = "kompromat"
	SecretKindUnsolvedOffense      = "unsolved_offense"
	SecretKindInformantIdentity    = "informant_identity"

	ExposureChannelWhistleblower  = "whistleblower"
	ExposureChannelPress          = "investigative_press"
	ExposureChannelBlackmailLeak  = "blackmail_leak"
	ExposureChannelPreemptive     = "preemptive_confession"
	ExposureChannelRegAudit       = "regulatory_audit"
	ExposureChannelRivalDump      = "rival_dump"
	ExposureChannelDeadMansSwitch = "dead_mans_switch"

	CovertOpPIBasic         = "pi_basic"
	CovertOpPICorporate     = "pi_corporate"
	CovertOpCorpInsiderTip  = "corp_insider_tip"
	CovertOpCorpTradeSecret = "corp_trade_secret" //nolint:gosec // domain covert op kind identifier, not a credential
	CovertOpCorpDirt        = "corp_dirt"
	CovertOpCounterSweep    = "counter_sweep"

	ExposureBandQuiet    = "quiet"
	ExposureBandWhispers = "whispers"
	ExposureBandHeat     = "heat"
	ExposureBandImminent = "imminent"

	ContractKindNDAHushMoney = "nda_hush_money"

	StoryletBlackmailDemand          = "secret_blackmail_demand"
	StoryletWhistleblowerWarning     = "secret_whistleblower_warning"
	StoryletPressInquiry             = "secret_press_inquiry"
	StoryletNDABreachNotice          = "secret_nda_breach"
	StoryletCorporateInsiderApproach = "secret_corp_insider_approach"
	StoryletDeadMansSwitch           = "secret_dead_mans_switch"
)

// SecretRecord stores one canonical concealed fact, its proof quality, holders, witnesses,
// active NDA containment link, and statutory expiration.
type SecretRecord struct {
	ID                    string            `json:"id"`
	SubjectID             kernel.EntityID   `json:"subject_id"`
	RelatedEntityID       kernel.EntityID   `json:"related_entity_id,omitempty"`
	Category              string            `json:"category"`
	Kind                  string            `json:"kind"`
	Severity              float64           `json:"severity"`
	EvidenceStrength      float64           `json:"evidence_strength"`
	HolderIDs             []kernel.EntityID `json:"holder_ids,omitempty"`
	WitnessIDs            []kernel.EntityID `json:"witness_ids,omitempty"`
	SilencedWitnessIDs    []kernel.EntityID `json:"silenced_witness_ids,omitempty"`
	CreatedTick           kernel.Tick       `json:"created_tick"`
	ExposedTick           kernel.Tick       `json:"exposed_tick,omitempty"`
	ExposureChannel       string            `json:"exposure_channel,omitempty"`
	NDAContractID         kernel.ContractID `json:"nda_contract_id,omitempty"`
	NDAExpiresTick        kernel.Tick       `json:"nda_expires_tick,omitempty"`
	StatuteExpiryTick     kernel.Tick       `json:"statute_expiry_tick,omitempty"`
	CountryISO3           string            `json:"country_iso3,omitempty"`
	IllicitAmountUSD      kernel.Amount     `json:"illicit_amount_usd,omitempty"`
	PreemptivelyConfessed bool              `json:"preemptively_confessed,omitempty"`
	ShredCount            int               `json:"shred_count,omitempty"`
	LeverageDemandActive  bool              `json:"leverage_demand_active,omitempty"`
	DemanderID            kernel.EntityID   `json:"demander_id,omitempty"`
	DemandAmountLocal     kernel.Amount     `json:"demand_amount_local,omitempty"`
	DemandCurrency        kernel.ResourceID `json:"demand_currency,omitempty"`

	// v2.19.0 I5: Discrete-time SIR rumor/secret diffusion state over WitnessIDs (omitempty).
	InfectedWitnessIDs  []kernel.EntityID `json:"infected_witness_ids,omitempty"`
	RecoveredWitnessIDs []kernel.EntityID `json:"recovered_witness_ids,omitempty"`
	SpreadCount         int               `json:"spread_count,omitempty"`
}

// IntelKnowledgeRecord tracks Fog-of-War discovery state per (ViewerID, SecretID).
type IntelKnowledgeRecord struct {
	ViewerID        kernel.EntityID `json:"viewer_id"`
	SecretID        string          `json:"secret_id"`
	Tier            uint8           `json:"tier"`
	Confidence      float64         `json:"confidence,omitempty"`
	SourceChannel   string          `json:"source_channel,omitempty"`
	LastUpdatedTick kernel.Tick     `json:"last_updated_tick,omitempty"`
}

// CovertOpRecord tracks a multi-month active PI, espionage, or counter-intelligence operation.
type CovertOpRecord struct {
	ID               string            `json:"id"`
	OperatorID       kernel.EntityID   `json:"operator_id"`
	TargetID         kernel.EntityID   `json:"target_id"`
	BeneficiaryBizID kernel.EntityID   `json:"beneficiary_biz_id,omitempty"`
	MarketID         kernel.EntityID   `json:"market_id,omitempty"`
	OpKind           string            `json:"op_kind"`
	Scope            string            `json:"scope,omitempty"`
	StartedTick      kernel.Tick       `json:"started_tick"`
	ResolveTick      kernel.Tick       `json:"resolve_tick"`
	EscrowCostLocal  kernel.Amount     `json:"escrow_cost_local,omitempty"`
	Currency         kernel.ResourceID `json:"currency,omitempty"`
	BandwidthCost    int               `json:"bandwidth_cost,omitempty"`
	SuccessOdds      float64           `json:"success_odds,omitempty"`
	DetectionRisk    float64           `json:"detection_risk,omitempty"`
}

// InsiderTipRecord stores a time-limited actionable pre-earnings/idiosyncratic market tip.
type InsiderTipRecord struct {
	ID                 string          `json:"id"`
	HolderID           kernel.EntityID `json:"holder_id"`
	MarketID           kernel.EntityID `json:"market_id"`
	TargetFirmID       kernel.EntityID `json:"target_firm_id,omitempty"`
	PredictedDirection int             `json:"predicted_direction"` // +1 bullish | -1 bearish
	MagnitudeBps       int64           `json:"magnitude_bps,omitempty"`
	ExpiresTick        kernel.Tick     `json:"expires_tick"`
	SourceSecretID     string          `json:"source_secret_id,omitempty"`
	Consumed           bool            `json:"consumed,omitempty"`
}

// SecretsStoreComponent (`modern:secrets`, SchemaVersion 1) persists on modern:pool:secrets.
type SecretsStoreComponent struct {
	NextSeq               uint64                 `json:"next_seq,omitempty"`
	Secrets               []SecretRecord         `json:"secrets,omitempty"`
	IntelDossiers         []IntelKnowledgeRecord `json:"intel_dossiers,omitempty"`
	ActiveOps             []CovertOpRecord       `json:"active_ops,omitempty"`
	InsiderTips           []InsiderTipRecord     `json:"insider_tips,omitempty"`
	CounterIntelUntilTick kernel.Tick            `json:"counter_intel_until_tick,omitempty"`
	CounterIntelActorID   kernel.EntityID        `json:"counter_intel_actor_id,omitempty"`
}

// AllSecretKinds returns the closed taxonomy of 12 canonical secret kinds.
func AllSecretKinds() []string {
	return []string{
		SecretKindHiddenAffair,
		SecretKindUndisclosedAddiction,
		SecretKindHiddenPaternity,
		SecretKindUndeclaredOffshore,
		SecretKindInsiderTrading,
		SecretKindAccountingFraud,
		SecretKindTradeSecretTheft,
		SecretKindBribery,
		SecretKindElectionInterference,
		SecretKindKompromat,
		SecretKindUnsolvedOffense,
		SecretKindInformantIdentity,
	}
}

// IsValidSecretKind reports whether kind is one of the 12 canonical SecretKind constants.
func IsValidSecretKind(kind string) bool {
	return slices.Contains(AllSecretKinds(), kind)
}

// SecretCategoryForKind maps a canonical SecretKind to its owning category.
func SecretCategoryForKind(kind string) string {
	switch kind {
	case SecretKindHiddenAffair, SecretKindUndisclosedAddiction, SecretKindHiddenPaternity:
		return SecretCatPersonal
	case SecretKindUndeclaredOffshore, SecretKindInsiderTrading, SecretKindAccountingFraud, SecretKindTradeSecretTheft:
		return SecretCatFinancial
	case SecretKindBribery, SecretKindElectionInterference, SecretKindKompromat:
		return SecretCatCivic
	case SecretKindUnsolvedOffense, SecretKindInformantIdentity:
		return SecretCatCriminal
	default:
		return SecretCatPersonal
	}
}

// DefaultStatuteTicksForKind returns the canonical statutory expiry in ticks (0 = no expiry).
func DefaultStatuteTicksForKind(kind string) kernel.Tick {
	switch kind {
	case SecretKindUndeclaredOffshore, SecretKindAccountingFraud:
		return 72
	case SecretKindInsiderTrading, SecretKindTradeSecretTheft, SecretKindBribery, SecretKindElectionInterference, SecretKindUnsolvedOffense:
		return 60
	default:
		return 0
	}
}

// FindSecretsStore locates the canonical modern:pool:secrets entity without mutating state.
func FindSecretsStore(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, SecretsStoreComponent, bool) {
	if ws == nil || reg == nil {
		return nil, SecretsStoreComponent{}, false
	}
	ids := ws.Entities.ByDef(SecretsPoolDefID)
	if len(ids) == 0 {
		return nil, SecretsStoreComponent{}, false
	}
	ent := ws.Entities.Get(ids[0])
	if ent == nil || !ent.Alive {
		return nil, SecretsStoreComponent{}, false
	}
	sc, ok, err := kernel.GetComponent[SecretsStoreComponent](ent, reg, CompSecrets)
	if err != nil || !ok {
		return ent, SecretsStoreComponent{}, false
	}
	return ent, sc, true
}

// FindOrCreateSecretsStore returns the canonical modern:pool:secrets entity, lazily creating
// a $0-balance KindPool entity when absent (e.g., on migrated v1.0.0 golden saves).
func FindOrCreateSecretsStore(ws *kernel.WorldState, reg *kernel.ComponentRegistry) (*kernel.Entity, SecretsStoreComponent) {
	ent, sc, ok := FindSecretsStore(ws, reg)
	if ok && ent != nil {
		return ent, sc
	}
	if ent == nil {
		ent = ws.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPool,
			DefID:     SecretsPoolDefID,
			Alive:     true,
			CreatedAt: ws.Clock.Tick,
		})
	}
	sc = SecretsStoreComponent{}
	_ = kernel.SetComponent(ent, reg, CompSecrets, sc)
	return ent, sc
}

// AddUniqueEntityID inserts id into a sorted unique slice.
func AddUniqueEntityID(ids []kernel.EntityID, id kernel.EntityID) []kernel.EntityID {
	if id == 0 {
		return ids
	}
	idx, found := slices.BinarySearch(ids, id)
	if found {
		return ids
	}
	return slices.Insert(ids, idx, id)
}

// RemoveEntityID removes id from a sorted unique slice.
func RemoveEntityID(ids []kernel.EntityID, id kernel.EntityID) []kernel.EntityID {
	idx, found := slices.BinarySearch(ids, id)
	if !found {
		return ids
	}
	return slices.Delete(ids, idx, idx+1)
}

// NextSecretID increments NextSeq and formats a canonical sortable ID with prefix.
func NextSecretID(sc *SecretsStoreComponent, prefix string) string {
	sc.NextSeq++
	return fmt.Sprintf("%s_%06d", prefix, sc.NextSeq)
}

// FindSecretByID returns a pointer to the matching SecretRecord inside sc.Secrets, or nil.
func FindSecretByID(sc *SecretsStoreComponent, id string) *SecretRecord {
	for i := range sc.Secrets {
		if sc.Secrets[i].ID == id {
			return &sc.Secrets[i]
		}
	}
	return nil
}

// FindActiveSecretByKey returns an unexposed SecretRecord matching (subjectID, kind, relatedID).
func FindActiveSecretByKey(sc *SecretsStoreComponent, subjectID kernel.EntityID, kind string, relatedID kernel.EntityID) *SecretRecord {
	for i := range sc.Secrets {
		s := &sc.Secrets[i]
		if s.ExposedTick == 0 && s.SubjectID == subjectID && s.Kind == kind && (relatedID == 0 || s.RelatedEntityID == relatedID) {
			return s
		}
	}
	return nil
}

// UpsertSecret updates an existing unexposed secret with the same (SubjectID, Kind, RelatedEntityID)
// or appends a new record while honoring MaxActiveSecrets capacity.
func UpsertSecret(sc *SecretsStoreComponent, rec SecretRecord) *SecretRecord {
	if rec.Category == "" {
		rec.Category = SecretCategoryForKind(rec.Kind)
	}
	rec.Severity = kernel.Clamp(rec.Severity, 1, 100)
	rec.EvidenceStrength = kernel.Clamp(rec.EvidenceStrength, 0, 100)
	if existing := FindActiveSecretByKey(sc, rec.SubjectID, rec.Kind, rec.RelatedEntityID); existing != nil {
		if rec.Severity > existing.Severity {
			existing.Severity = rec.Severity
		}
		if rec.EvidenceStrength > existing.EvidenceStrength {
			existing.EvidenceStrength = rec.EvidenceStrength
		}
		if rec.IllicitAmountUSD > existing.IllicitAmountUSD {
			existing.IllicitAmountUSD = rec.IllicitAmountUSD
		}
		if rec.CountryISO3 != "" && existing.CountryISO3 == "" {
			existing.CountryISO3 = rec.CountryISO3
		}
		for _, h := range rec.HolderIDs {
			existing.HolderIDs = AddUniqueEntityID(existing.HolderIDs, h)
		}
		for _, w := range rec.WitnessIDs {
			existing.WitnessIDs = AddUniqueEntityID(existing.WitnessIDs, w)
		}
		return existing
	}
	activeCount := 0
	for i := range sc.Secrets {
		if sc.Secrets[i].ExposedTick == 0 {
			activeCount++
		}
	}
	if activeCount >= MaxActiveSecrets {
		// Evict the lowest-severity non-actor active secret if full.
		evictIdx := -1
		minSev := 101.0
		for i := range sc.Secrets {
			if sc.Secrets[i].ExposedTick == 0 && sc.Secrets[i].Severity < minSev {
				minSev = sc.Secrets[i].Severity
				evictIdx = i
			}
		}
		if evictIdx >= 0 && rec.Severity > minSev {
			sc.Secrets = slices.Delete(sc.Secrets, evictIdx, evictIdx+1)
		} else {
			return nil
		}
	}
	if rec.ID == "" {
		rec.ID = NextSecretID(sc, "sec")
	}
	if rec.StatuteExpiryTick == 0 {
		if dur := DefaultStatuteTicksForKind(rec.Kind); dur > 0 {
			rec.StatuteExpiryTick = rec.CreatedTick + dur
		}
	}
	slices.Sort(rec.HolderIDs)
	rec.HolderIDs = slices.Compact(rec.HolderIDs)
	slices.Sort(rec.WitnessIDs)
	rec.WitnessIDs = slices.Compact(rec.WitnessIDs)
	slices.Sort(rec.SilencedWitnessIDs)
	rec.SilencedWitnessIDs = slices.Compact(rec.SilencedWitnessIDs)
	sc.Secrets = append(sc.Secrets, rec)
	return &sc.Secrets[len(sc.Secrets)-1]
}

// GetIntelTier returns the highest epistemic tier known by viewerID for secretID.
func GetIntelTier(sc SecretsStoreComponent, viewerID kernel.EntityID, secretID string) (uint8, float64) {
	for i := range sc.IntelDossiers {
		d := sc.IntelDossiers[i]
		if d.ViewerID == viewerID && d.SecretID == secretID {
			return d.Tier, d.Confidence
		}
	}
	return IntelUnknown, 0
}

// SetIntelKnowledge monotonically upgrades (or inserts) an epistemic dossier entry.
func SetIntelKnowledge(sc *SecretsStoreComponent, rec IntelKnowledgeRecord) {
	for i := range sc.IntelDossiers {
		d := &sc.IntelDossiers[i]
		if d.ViewerID == rec.ViewerID && d.SecretID == rec.SecretID {
			if rec.Tier > d.Tier {
				d.Tier = rec.Tier
			}
			if rec.Confidence > d.Confidence {
				d.Confidence = rec.Confidence
			}
			if rec.SourceChannel != "" {
				d.SourceChannel = rec.SourceChannel
			}
			d.LastUpdatedTick = rec.LastUpdatedTick
			return
		}
	}
	sc.IntelDossiers = append(sc.IntelDossiers, rec)
}

// HasMutualKompromat reports whether actorID holds a confirmed secret on targetID.
func HasMutualKompromat(sc SecretsStoreComponent, actorID, targetID kernel.EntityID) bool {
	if actorID == 0 || targetID == 0 {
		return false
	}
	for i := range sc.Secrets {
		s := sc.Secrets[i]
		if s.ExposedTick == 0 && s.SubjectID == targetID && slices.Contains(s.HolderIDs, actorID) {
			return true
		}
	}
	return false
}

// SecretsBandwidthCost computes the monthly cognitive bandwidth load of active covert operations
// and concealed high-severity secrets for pid (read-only, zero mutation).
func SecretsBandwidthCost(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid kernel.EntityID, legalStatus string) int {
	if legalStatus == LegalStatusIncarcerated {
		return 0
	}
	_, sc, ok := FindSecretsStore(ws, reg)
	if !ok {
		return 0
	}
	bw := 0
	for i := range sc.ActiveOps {
		op := sc.ActiveOps[i]
		if op.OperatorID == pid {
			bw += op.BandwidthCost
		}
	}
	doubleLife := 0
	for i := range sc.Secrets {
		s := sc.Secrets[i]
		if s.ExposedTick == 0 && s.SubjectID == pid && s.Severity >= 60 {
			doubleLife += 2
		}
	}
	if doubleLife > 10 {
		doubleLife = 10
	}
	return bw + doubleLife
}

// ComputeExposureRiskBand aggregates concealed own secrets into a coarse Fog-of-War risk band.
func ComputeExposureRiskBand(sc SecretsStoreComponent, actorID kernel.EntityID, now kernel.Tick) string {
	maxScore := 0.0
	ownCount := 0
	for i := range sc.Secrets {
		s := sc.Secrets[i]
		if s.ExposedTick != 0 || s.SubjectID != actorID {
			continue
		}
		ownCount++
		score := s.EvidenceStrength*0.6 + s.Severity*0.4
		if s.LeverageDemandActive {
			score += 25
		}
		if s.NDAContractID != 0 && (s.NDAExpiresTick == 0 || s.NDAExpiresTick > now) {
			score *= 0.65
		}
		if sc.CounterIntelActorID == actorID && sc.CounterIntelUntilTick > now {
			score *= 0.75
		}
		if score > maxScore {
			maxScore = score
		}
	}
	if ownCount == 0 {
		return ExposureBandQuiet
	}
	switch {
	case maxScore >= 75:
		return ExposureBandImminent
	case maxScore >= 52:
		return ExposureBandHeat
	case maxScore >= 28:
		return ExposureBandWhispers
	default:
		return ExposureBandQuiet
	}
}

// ComputePIOdds returns (successOdds, detectRisk) for CmdHirePI.
func ComputePIOdds(tier int, hasSuspectedLead bool, actorINT, targetINT float64, hasFixerOrCorrupt bool, ruleOfLaw float64, targetHasSecurity bool) (float64, float64) {
	base := 0.48
	detBase := 0.10
	if tier >= 2 {
		base = 0.72
		detBase = 0.06
	}
	var factors []LogOddsFactor
	if hasSuspectedLead {
		factors = append(factors, LogOddsFactor{LabelKey: "lead", LogOddsDelta: 0.45})
	}
	factors = append(factors, LogOddsFactor{LabelKey: "int", LogOddsDelta: 0.06 * (actorINT - 10.0)})
	if hasFixerOrCorrupt {
		factors = append(factors, LogOddsFactor{LabelKey: "fixer", LogOddsDelta: 0.30})
	}
	if ruleOfLaw >= 85 {
		factors = append(factors, LogOddsFactor{LabelKey: "rol", LogOddsDelta: -0.20})
	}
	success := ComputeLogOdds(base, factors, 0.12, 0.92).FinalOdds

	detFactors := []LogOddsFactor{{LabelKey: "target_int", LogOddsDelta: 0.05 * (targetINT - 10.0)}}
	if targetHasSecurity {
		detFactors = append(detFactors, LogOddsFactor{LabelKey: "security", LogOddsDelta: 0.55})
	}
	detect := ComputeLogOdds(detBase, detFactors, 0.03, 0.55).FinalOdds
	return success, detect
}

// ComputeCorpEspionageOdds returns (successOdds, detectRisk) for CmdCorporateEspionage.
func ComputeCorpEspionageOdds(actorINT, actorEdu float64, inTargetSector bool, ruleOfLaw float64, isPublicIPO bool) (float64, float64) {
	sFactors := []LogOddsFactor{
		{LabelKey: "int", LogOddsDelta: 0.08 * (actorINT - 10.0)},
		{LabelKey: "edu", LogOddsDelta: 0.012 * (actorEdu - 55.0)},
	}
	if inTargetSector {
		sFactors = append(sFactors, LogOddsFactor{LabelKey: "sector", LogOddsDelta: 0.35})
	}
	success := ComputeLogOdds(0.56, sFactors, 0.15, 0.88).FinalOdds

	dFactors := []LogOddsFactor{
		{LabelKey: "rol", LogOddsDelta: 0.015 * (ruleOfLaw - 60.0)},
		{LabelKey: "int", LogOddsDelta: -0.05 * (actorINT - 10.0)},
	}
	if isPublicIPO {
		dFactors = append(dFactors, LogOddsFactor{LabelKey: "ipo", LogOddsDelta: 0.25})
	}
	detect := ComputeLogOdds(0.18, dFactors, 0.06, 0.65).FinalOdds
	return success, detect
}

// ComputePressLeakOdds returns (publishOdds, sourceBurnRisk) for CmdLeakToPress.
func ComputePressLeakOdds(civicTrack string, evidence, severity, actorINT float64, anonymous bool) (float64, float64) {
	base := 0.45
	switch civicTrack {
	case CivicTrackCPARM, CivicTrackCPRES:
		base = 0.80
	case CivicTrackMDP:
		base = 0.45
	case CivicTrackOPB, CivicTrackMJA:
		base = 0.22
	}
	pub := ComputeLogOdds(base, []LogOddsFactor{
		{LabelKey: "evidence", LogOddsDelta: 0.025 * (evidence - 45.0)},
		{LabelKey: "severity", LogOddsDelta: 0.012 * (severity - 50.0)},
	}, 0.10, 0.95).FinalOdds
	if !anonymous {
		return pub, 0.0
	}
	burnFactors := []LogOddsFactor{{LabelKey: "int", LogOddsDelta: -0.05 * (actorINT - 10.0)}}
	if civicTrack == CivicTrackOPB || civicTrack == CivicTrackMJA {
		burnFactors = append(burnFactors, LogOddsFactor{LabelKey: "press", LogOddsDelta: 0.35})
	}
	burn := ComputeLogOdds(0.14, burnFactors, 0.04, 0.70).FinalOdds
	return pub, burn
}

// ComputeBlackmailOdds returns (complianceOdds, backfireRisk) for CmdDemandBlackmail.
func ComputeBlackmailOdds(severity, evidence float64, cautious, riskTaker bool, demandRatio float64) (float64, float64) {
	factors := []LogOddsFactor{
		{LabelKey: "severity", LogOddsDelta: 0.02 * (severity - 50.0)},
		{LabelKey: "evidence", LogOddsDelta: 0.018 * (evidence - 50.0)},
		{LabelKey: "demand", LogOddsDelta: -0.35 * math.Log1p(math.Max(0, demandRatio))},
	}
	if cautious {
		factors = append(factors, LogOddsFactor{LabelKey: "cautious", LogOddsDelta: 0.45})
	}
	if riskTaker {
		factors = append(factors, LogOddsFactor{LabelKey: "risk_taker", LogOddsDelta: -0.55})
	}
	comp := ComputeLogOdds(0.52, factors, 0.08, 0.90).FinalOdds
	backfire := kernel.Clamp((1.0-comp)*0.55, 0.05, 0.65)
	return comp, backfire
}

// ComputeNDAAcceptOdds returns counterparty NDA acceptance probability for CmdNegotiateNDA.
func ComputeNDAAcceptOdds(actorCHA float64, legalDefenseTier int, generousOffer bool) float64 {
	factors := []LogOddsFactor{{LabelKey: "cha", LogOddsDelta: 0.06 * (actorCHA - 10.0)}}
	if legalDefenseTier >= 1 {
		factors = append(factors, LogOddsFactor{LabelKey: "legal", LogOddsDelta: 0.25})
	}
	if generousOffer {
		factors = append(factors, LogOddsFactor{LabelKey: "offer", LogOddsDelta: 0.30})
	}
	return ComputeLogOdds(0.64, factors, 0.20, 0.95).FinalOdds
}

// ComputeShredOdds returns evidence-shredding success odds for CmdCounterIntel(shred_evidence).
func ComputeShredOdds(shredCount int, actorINT, ruleOfLaw float64) float64 {
	return ComputeLogOdds(0.68, []LogOddsFactor{
		{LabelKey: "shred_count", LogOddsDelta: -0.45 * float64(shredCount)},
		{LabelKey: "int", LogOddsDelta: 0.06 * (actorINT - 10.0)},
		{LabelKey: "rol", LogOddsDelta: -0.012 * (ruleOfLaw - 60.0)},
	}, 0.10, 0.85).FinalOdds
}

// PressFreedomLogOdds returns the investigative press exposure log-odds factor by CivicTrack.
func PressFreedomLogOdds(civicTrack string) float64 {
	switch civicTrack {
	case CivicTrackCPARM, CivicTrackCPRES:
		return 0.45
	case CivicTrackMDP:
		return 0.0
	case CivicTrackOPB, CivicTrackMJA:
		return -0.55
	default:
		return 0.0
	}
}

// NDAAnchorUSD returns the real-2026 USD anchor settlement for silencing a secret of given severity.
func NDAAnchorUSD(severity float64) kernel.Amount {
	mult := 0.5 + (kernel.Clamp(severity, 1, 100)/100.0)*2.5
	return kernel.Amount(math.Round(1_000_000.0 * mult)) // $5,000 - $30,000 real 2026 USD
}

// EmitSecretExposure stamps ExposedTick idempotently and emits EventSecretExposed over ctx.Bus.
// Returns false if sec is nil or was already exposed.
func EmitSecretExposure(ctx *kernel.TickContext, sec *SecretRecord, channel string, preemptive bool, exposedByID kernel.EntityID) bool {
	if ctx == nil || ctx.State == nil || sec == nil || sec.ExposedTick > 0 {
		return false
	}
	now := ctx.State.Clock.Tick
	sec.ExposedTick = now
	sec.ExposureChannel = channel
	sec.PreemptivelyConfessed = preemptive
	sec.LeverageDemandActive = false
	statuteExpired := sec.StatuteExpiryTick > 0 && now >= sec.StatuteExpiryTick
	if ctx.Bus != nil {
		ctx.Bus.Emit(kernel.Event{
			Type: EventSecretExposed,
			Tick: now,
			Payload: SecretExposedPayload{
				SecretID:         sec.ID,
				SubjectID:        sec.SubjectID,
				RelatedEntityID:  sec.RelatedEntityID,
				Category:         sec.Category,
				Kind:             sec.Kind,
				Severity:         sec.Severity,
				EvidenceStrength: sec.EvidenceStrength,
				ExposureChannel:  channel,
				Preemptive:       preemptive,
				StatuteExpired:   statuteExpired,
				CountryISO3:      sec.CountryISO3,
				IllicitAmountUSD: sec.IllicitAmountUSD,
				ExposedByID:      exposedByID,
			},
		})
	}
	return true
}

// ExtractSecretIDFromInterruptID extracts the embedded SecretRecord.ID from an interrupt ID
// formatted as "<storylet_id>|<secret_id>|<tick>".
func ExtractSecretIDFromInterruptID(intrID string) string {
	first := -1
	for i := 0; i < len(intrID); i++ {
		if intrID[i] == '|' {
			if first < 0 {
				first = i
			} else {
				return intrID[first+1 : i]
			}
		}
	}
	return ""
}

// BuildBlackmailDemandInterrupt builds the interactive blackmail containment dilemma.
func BuildBlackmailDemandInterrupt(now kernel.Tick, sec SecretRecord, demanderID kernel.EntityID, demandAmt kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%s|%d", StoryletBlackmailDemand, sec.ID, now),
		StoryletID: StoryletBlackmailDemand,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.secret.intr.blackmail.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.blackmail.body", map[string]kernel.ParamValue{
			"Person": kernel.EntityParam(demanderID),
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
			"Amount": kernel.MoneyValParam(demandAmt, ccy),
		}),
		TargetID: demanderID,
		Resource: ccy,
		Amount:   demandAmt,
		Choices: []kernel.InterruptChoice{
			{ID: "pay_blackmail", Label: kernel.NewTextRef("modern.secret.intr.blackmail.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(demandAmt, ccy)})},
			{ID: "counter_threaten", Label: kernel.NewTextRef("modern.secret.intr.blackmail.c2", nil)},
			{ID: "preemptive_confess", Label: kernel.NewTextRef("modern.secret.intr.blackmail.c3", nil)},
			{ID: "refuse_defy", Label: kernel.NewTextRef("modern.secret.intr.blackmail.c4", nil)},
		},
	}
}

// BuildWhistleblowerWarningInterrupt builds the interactive whistleblower containment dilemma.
func BuildWhistleblowerWarningInterrupt(now kernel.Tick, sec SecretRecord, witnessID kernel.EntityID, ndaAmt kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%s|%d", StoryletWhistleblowerWarning, sec.ID, now),
		StoryletID: StoryletWhistleblowerWarning,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.secret.intr.whistleblower.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.whistleblower.body", map[string]kernel.ParamValue{
			"Person": kernel.EntityParam(witnessID),
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}),
		TargetID: witnessID,
		Resource: ccy,
		Amount:   ndaAmt,
		Choices: []kernel.InterruptChoice{
			{ID: "offer_nda_severance", Label: kernel.NewTextRef("modern.secret.intr.whistleblower.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(ndaAmt, ccy)})},
			{ID: "discredit_counter_intel", Label: kernel.NewTextRef("modern.secret.intr.whistleblower.c2", nil)},
			{ID: "voluntary_disclose", Label: kernel.NewTextRef("modern.secret.intr.whistleblower.c3", nil)},
			{ID: "ignore_threat", Label: kernel.NewTextRef("modern.secret.intr.whistleblower.c4", nil)},
		},
	}
}

// BuildPressInquiryInterrupt builds the investigative press pre-publication inquiry dilemma.
func BuildPressInquiryInterrupt(now kernel.Tick, sec SecretRecord, injunctionAmt kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%s|%d", StoryletPressInquiry, sec.ID, now),
		StoryletID: StoryletPressInquiry,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.secret.intr.press.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.press.body", map[string]kernel.ParamValue{
			"Kind": kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}),
		TargetID: sec.SubjectID,
		Resource: ccy,
		Amount:   injunctionAmt,
		Choices: []kernel.InterruptChoice{
			{ID: "file_injunction", Label: kernel.NewTextRef("modern.secret.intr.press.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(injunctionAmt, ccy)})},
			{ID: "give_preemptive_interview", Label: kernel.NewTextRef("modern.secret.intr.press.c2", nil)},
			{ID: "no_comment_brace", Label: kernel.NewTextRef("modern.secret.intr.press.c3", nil)},
		},
	}
}

// BuildNDABreachInterrupt builds the NDA contract default / breach fallout dilemma.
func BuildNDABreachInterrupt(now kernel.Tick, sec SecretRecord, counterpartyID kernel.EntityID, catchupAmt kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%s|%d", StoryletNDABreachNotice, sec.ID, now),
		StoryletID: StoryletNDABreachNotice,
		Tick:       now,
		PhaseOrder: int(kernel.PhaseAccounting),
		Title:      kernel.NewTextRef("modern.secret.intr.nda_breach.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.nda_breach.body", map[string]kernel.ParamValue{
			"Person": kernel.EntityParam(counterpartyID),
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}),
		TargetID: counterpartyID,
		Resource: ccy,
		Amount:   catchupAmt,
		Choices: []kernel.InterruptChoice{
			{ID: "emergency_catchup_pay", Label: kernel.NewTextRef("modern.secret.intr.nda_breach.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(catchupAmt, ccy)})},
			{ID: "sue_nda_breach", Label: kernel.NewTextRef("modern.secret.intr.nda_breach.c2", nil)},
			{ID: "let_it_break", Label: kernel.NewTextRef("modern.secret.intr.nda_breach.c3", nil)},
		},
	}
}

// BuildCorpInsiderApproachInterrupt builds an unsolicited corporate insider tip offer dilemma.
func BuildCorpInsiderApproachInterrupt(now kernel.Tick, marketID kernel.EntityID, feeAmt kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%d|%d", StoryletCorporateInsiderApproach, marketID, now),
		StoryletID: StoryletCorporateInsiderApproach,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.secret.intr.insider.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.insider.body", map[string]kernel.ParamValue{
			"Market": kernel.EntityParam(marketID),
		}),
		TargetID: marketID,
		Resource: ccy,
		Amount:   feeAmt,
		Choices: []kernel.InterruptChoice{
			{ID: "buy_insider_intel", Label: kernel.NewTextRef("modern.secret.intr.insider.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(feeAmt, ccy)})},
			{ID: "report_to_regulators", Label: kernel.NewTextRef("modern.secret.intr.insider.c2", nil)},
			{ID: "decline_clean", Label: kernel.NewTextRef("modern.secret.intr.insider.c3", nil)},
		},
	}
}

// BuildDeadMansSwitchInterrupt builds the estate dead-man's switch vault dilemma after a holder dies.
func BuildDeadMansSwitchInterrupt(now kernel.Tick, sec SecretRecord, deceasedID kernel.EntityID, vaultCost kernel.Amount, ccy kernel.ResourceID) kernel.PendingInterrupt {
	return kernel.PendingInterrupt{
		ID:         fmt.Sprintf("%s|%s|%d", StoryletDeadMansSwitch, sec.ID, now),
		StoryletID: StoryletDeadMansSwitch,
		Tick:       now,
		PhaseOrder: int(kernel.PhasePlayer),
		Title:      kernel.NewTextRef("modern.secret.intr.deadman.title", nil),
		Body: kernel.NewTextRef("modern.secret.intr.deadman.body", map[string]kernel.ParamValue{
			"Person": kernel.EntityParam(deceasedID),
			"Kind":   kernel.RefParam(kernel.NewTextRef("modern.secret.kind."+sec.Kind, nil)),
		}),
		TargetID: deceasedID,
		Resource: ccy,
		Amount:   vaultCost,
		Choices: []kernel.InterruptChoice{
			{ID: "acquire_estate_vault", Label: kernel.NewTextRef("modern.secret.intr.deadman.c1", map[string]kernel.ParamValue{"Amount": kernel.MoneyValParam(vaultCost, ccy)})},
			{ID: "leave_sealed", Label: kernel.NewTextRef("modern.secret.intr.deadman.c2", nil)},
		},
	}
}

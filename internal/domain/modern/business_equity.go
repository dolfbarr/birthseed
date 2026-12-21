package modern

import (
	"fmt"
	"slices"

	"birthseed/internal/kernel"
)

// Equity holder roles, funding stages, and deterministic v0.20.2 entrepreneurship thresholds.
const (
	EquityRoleFounder     = "founder"
	EquityRoleCofounder   = "cofounder"
	EquityRoleAngel       = "angel"
	EquityRoleVC          = "vc"
	EquityRolePublicFloat = "public_float"

	FundingStageBootstrapped = "bootstrapped"
	FundingStageSeed         = "seed"
	FundingStageSeriesA      = "series_a"
	FundingStageSeriesB      = "series_b"
	FundingStagePublic       = "public"

	IPOMinValuationUSD         kernel.Amount = 5_000_000_000 // $50,000,000 in USD minor units (cents)
	IPOMinPositiveEBITDAMonths               = 24
	IPOLockupMonths                          = 6
	IPOUnderwritingFeeBps      int64         = 600 // 6.00%

	CofounderVestCliffMonths  = 12
	CofounderVestTotalMonths  = 48
	MaxActiveCofounders       = 2
	MinFounderFloorBps        = 2000 // >= 20.0% founder floor post venture round
	MinFounderPostGrantBps    = 3000 // >= 30.0% founder floor when recruiting a co-founder
	FundingRoundCooldownTicks = 12
	MaxAcquisitionLeveragePct = 60

	// v1.4.0 Corporate executive roles & R&D program kinds.
	ExecRoleFounderCEO   = "founder_ceo"
	ExecRoleExecChair    = "exec_chair"
	ExecRoleNonExecChair = "non_exec_chair"
	ExecRoleOusted       = "ousted"

	RDKindEfficiency   = "rd_efficiency"
	RDKindAdjacentSKU  = "rd_adjacent_sku"
	RDKindBreakthrough = "rd_breakthrough_ip"

	CorpDebtTermLoan    = "term_loan"
	CorpDebtSeniorNotes = "senior_notes"
	CorpDebtLBOFacility = "lbo_facility"

	HolderKindPerson       = "person"
	HolderKindFamilyOffice = "family_office"
	HolderKindPool         = "pool"
)

// BoardComposition summarizes deterministic corporate board seat allocation (v1.4.0).
type BoardComposition struct {
	TotalSeats       int
	FounderSeats     int
	IndependentSeats int
	InvestorSeats    int
	FounderVotingBps int64
}

// EquityHolder represents one entry on FirmComponent.CapTable in basis points (sum == 10_000).
type EquityHolder struct {
	HolderID          kernel.EntityID `json:"holder_id,omitempty"` // EntityID of person/founder/family_office or CapitalMarketsPoolID for institutional investors
	Role              string          `json:"role"`
	RoundStage        string          `json:"round_stage,omitempty"`
	EquityBps         int64           `json:"equity_bps"`
	InvestedPrincipal kernel.Amount   `json:"invested_principal,omitempty"`
	LiqPrefMultBps    int64           `json:"liq_pref_mult_bps,omitempty"` // 10_000 = 1.0x non-participating preference
	VestStartTick     kernel.Tick     `json:"vest_start_tick,omitempty"`
	VestCliffMonths   int             `json:"vest_cliff_months,omitempty"`
	VestTotalMonths   int             `json:"vest_total_months,omitempty"`
	JoinedAt          kernel.Tick     `json:"joined_at,omitempty"`
	LockupUntil       kernel.Tick     `json:"lockup_until,omitempty"`
	BoardSeat         bool            `json:"board_seat,omitempty"`
	Active            bool            `json:"active"`
	VotingMult        int             `json:"voting_mult,omitempty"`    // 0 treated as 1; optional 10 for Founder Class B
	SeniorityTier     int             `json:"seniority_tier,omitempty"` // 0=common, 1=seed, 2=series_a, 3=series_b
	HolderKind        string          `json:"holder_kind,omitempty"`    // person | family_office | pool
}

// EffectiveExecutiveRole normalizes FirmComponent.ExecutiveRole, defaulting to founder_ceo.
func EffectiveExecutiveRole(fc FirmComponent) string {
	switch fc.ExecutiveRole {
	case ExecRoleExecChair, ExecRoleNonExecChair, ExecRoleOusted:
		return fc.ExecutiveRole
	default:
		return ExecRoleFounderCEO
	}
}

// EffectiveDividendPayoutBps returns configured dividend payout ratio in bps [0..8000],
// defaulting to 5000 (50%) for private firms and 2500 (25%) for public firms unless explicitly set.
func EffectiveDividendPayoutBps(fc FirmComponent) int64 {
	if !fc.DividendPayoutSet && fc.DividendPayoutBps == 0 {
		if fc.PublicMarketID != 0 || fc.FundingStage == FundingStagePublic {
			return 2500
		}
		return 5000
	}
	if fc.DividendPayoutBps < 0 {
		return 0
	}
	if fc.DividendPayoutBps > 8000 {
		return 8000
	}
	return fc.DividendPayoutBps
}

// SyncFirmDebtPrincipal keeps FirmComponent.DebtPrincipal equal to the sum of active DebtTranches.
func SyncFirmDebtPrincipal(fc *FirmComponent) kernel.Amount {
	if fc == nil {
		return 0
	}
	if len(fc.DebtTranches) == 0 {
		if fc.DebtPrincipal < 0 {
			fc.DebtPrincipal = 0
		}
		return fc.DebtPrincipal
	}
	var sum kernel.Amount
	kept := fc.DebtTranches[:0]
	for _, tr := range fc.DebtTranches {
		if tr.Principal > 0 {
			sum += tr.Principal
			kept = append(kept, tr)
		}
	}
	fc.DebtTranches = kept
	fc.DebtPrincipal = sum
	return sum
}

// ComputeBoardComposition derives deterministic board seats and founder voting bps from CapTable.
func ComputeBoardComposition(fc FirmComponent, ownerID kernel.EntityID) BoardComposition {
	norm := fc
	NormalizeCapTable(&norm, ownerID)
	totalSeats := 5
	if norm.PublicMarketID != 0 || norm.FundingStage == FundingStagePublic {
		totalSeats = 7
	}
	var totalVote, founderVote int64
	var founderEq int64
	for _, h := range norm.CapTable {
		if !h.Active || h.EquityBps <= 0 {
			continue
		}
		mult := h.VotingMult
		if mult <= 0 {
			mult = 1
		}
		w := h.EquityBps * int64(mult)
		totalVote += w
		if h.Role == EquityRoleFounder || h.HolderID == ownerID {
			founderVote += w
			founderEq += h.EquityBps
		}
	}
	founderVoteBps := int64(10_000)
	if totalVote > 0 {
		founderVoteBps = (founderVote * 10_000) / totalVote
	}
	indep := 1
	if totalSeats == 7 {
		indep = 2
	}
	rawFounder := int((founderVoteBps*int64(totalSeats) + 5000) / 10_000)
	if founderEq >= 500 && rawFounder < 1 {
		rawFounder = 1
	}
	if rawFounder > totalSeats-indep {
		rawFounder = totalSeats - indep
	}
	if rawFounder < 0 {
		rawFounder = 0
	}
	invSeats := totalSeats - rawFounder - indep
	if invSeats < 0 {
		invSeats = 0
	}
	return BoardComposition{
		TotalSeats:       totalSeats,
		FounderSeats:     rawFounder,
		IndependentSeats: indep,
		InvestorSeats:    invSeats,
		FounderVotingBps: founderVoteBps,
	}
}

// ComputeRDMoatEffects aggregates active/completed R&D program effects for a firm at tick.
func ComputeRDMoatEffects(fc FirmComponent, tick kernel.Tick) (opexDisc float64, revMultAdd float64, shareCapAdd float64, evMultAdd float64, hasPatentMoat bool) {
	for _, p := range fc.RDPrograms {
		if !p.Completed {
			continue
		}
		switch p.Kind {
		case RDKindEfficiency:
			opexDisc += 0.06
		case RDKindAdjacentSKU:
			age := tick - p.StartTick
			decay := 0.0
			if age > 60 {
				decay = float64(age-60) / 12.0 * 0.015
			}
			add := 0.12 - decay
			if add > 0.02 {
				revMultAdd += add
				shareCapAdd += 0.08
				evMultAdd += 0.5
			}
		case RDKindBreakthrough:
			if p.MoatUntilTick == 0 || tick <= p.MoatUntilTick {
				hasPatentMoat = true
				revMultAdd += 0.25
				evMultAdd += 2.0
			}
		}
	}
	if opexDisc > 0.24 {
		opexDisc = 0.24
	}
	if revMultAdd > 0.45 {
		revMultAdd = 0.45
	}
	if shareCapAdd > 0.30 {
		shareCapAdd = 0.30
	}
	if evMultAdd > 3.0 {
		evMultAdd = 3.0
	}
	return opexDisc, revMultAdd, shareCapAdd, evMultAdd, hasPatentMoat
}

// ExitPayout captures one CapTable stakeholder's gross proceeds in local currency minor units.
type ExitPayout struct {
	HolderID          kernel.EntityID
	Role              string
	EquityBps         int64
	VestedBps         int64
	InvestedPrincipal kernel.Amount
	Amount            kernel.Amount
}

// FundingRoundSpec describes deterministic next-stage venture terms for a private firm.
type FundingRoundSpec struct {
	Stage           string
	PreMoney        kernel.Amount
	RaiseAmount     kernel.Amount
	DilutionBps     int64
	LockupMonths    int
	BoardSeat       bool
	MaxSecondaryPct int
}

// AcquisitionQuote captures M&A pricing, LBO leverage split, and market share absorption for a target KindFirm.
type AcquisitionQuote struct {
	TargetValuation kernel.Amount
	TotalPrice      kernel.Amount
	DebtAmount      kernel.Amount
	CashRequired    kernel.Amount
	ShareGain       float64
	HeadcountGain   int
}

func isOutsideInvestorRole(role string) bool {
	return role == EquityRoleAngel || role == EquityRoleVC || role == EquityRolePublicFloat
}

// NormalizeCapTable upgrades legacy solo/investor fields into a normalized CapTable summing to 10_000 bps
// and keeps legacy InvestorID / InvestorEquityBps / InvestorPrincipal / InvestorLockUntil synchronized.
func NormalizeCapTable(fc *FirmComponent, ownerID kernel.EntityID) {
	if fc == nil {
		return
	}
	if len(fc.CapTable) == 0 {
		invBps := fc.InvestorEquityBps
		if invBps < 0 {
			invBps = 0
		}
		if invBps > 8000 {
			invBps = 8000
		}
		hasLegacyInv := fc.InvestorID != 0 || invBps > 0 || fc.InvestorPrincipal > 0 || fc.InvestorLockUntil > 0
		if !hasLegacyInv {
			fc.CapTable = []EquityHolder{{
				HolderID:  ownerID,
				Role:      EquityRoleFounder,
				EquityBps: 10_000,
				Active:    true,
			}}
			if fc.FundingStage == "" {
				fc.FundingStage = FundingStageBootstrapped
			}
			return
		}
		founderBps := 10_000 - invBps
		fc.CapTable = []EquityHolder{
			{
				HolderID:  ownerID,
				Role:      EquityRoleFounder,
				EquityBps: founderBps,
				Active:    true,
			},
			{
				HolderID:          fc.InvestorID,
				Role:              EquityRoleAngel,
				RoundStage:        FundingStageSeed,
				EquityBps:         invBps,
				InvestedPrincipal: fc.InvestorPrincipal,
				LiqPrefMultBps:    10_000,
				LockupUntil:       fc.InvestorLockUntil,
				Active:            true,
			},
		}
		if fc.FundingStage == "" {
			fc.FundingStage = FundingStageSeed
		}
		return
	}

	founderIdx := -1
	var nonFounderSum int64
	for i := range fc.CapTable {
		h := &fc.CapTable[i]
		if !h.Active && h.Role != EquityRoleFounder {
			h.EquityBps = 0
			continue
		}
		if h.Role == EquityRoleFounder {
			if ownerID != 0 {
				h.HolderID = ownerID
			}
			h.Active = true
			if founderIdx < 0 {
				founderIdx = i
			}
			continue
		}
		if h.EquityBps < 0 {
			h.EquityBps = 0
		}
		if nonFounderSum+h.EquityBps > 10_000 {
			h.EquityBps = 10_000 - nonFounderSum
		}
		nonFounderSum += h.EquityBps
	}
	if founderIdx < 0 {
		fc.CapTable = slices.Insert(fc.CapTable, 0, EquityHolder{
			HolderID:  ownerID,
			Role:      EquityRoleFounder,
			EquityBps: 10_000 - nonFounderSum,
			Active:    true,
		})
	} else {
		fc.CapTable[founderIdx].EquityBps = 10_000 - nonFounderSum
	}
	syncLegacyInvestorFields(fc)
}

func syncLegacyInvestorFields(fc *FirmComponent) {
	if fc == nil {
		return
	}
	var firstInvID kernel.EntityID
	var invBps int64
	var invPrincipal kernel.Amount
	var maxLock kernel.Tick
	for _, h := range fc.CapTable {
		if !h.Active || !isOutsideInvestorRole(h.Role) {
			continue
		}
		if firstInvID == 0 && h.HolderID != 0 {
			firstInvID = h.HolderID
		}
		invBps += h.EquityBps
		if s, err := kernel.SafeAdd(invPrincipal, h.InvestedPrincipal); err == nil {
			invPrincipal = s
		}
		if h.LockupUntil > maxLock {
			maxLock = h.LockupUntil
		}
	}
	if fc.InvestorLockUntil > maxLock {
		maxLock = fc.InvestorLockUntil
	}
	fc.InvestorID = firstInvID
	fc.InvestorEquityBps = invBps
	fc.InvestorPrincipal = invPrincipal
	fc.InvestorLockUntil = maxLock
}

// ReassignCapTableFounder updates the founder HolderID on CapTable during business succession/handover.
func ReassignCapTableFounder(fc *FirmComponent, newOwnerID kernel.EntityID) {
	if fc == nil || newOwnerID == 0 {
		return
	}
	NormalizeCapTable(fc, newOwnerID)
	for i := range fc.CapTable {
		if fc.CapTable[i].Role == EquityRoleFounder {
			fc.CapTable[i].HolderID = newOwnerID
		}
	}
}

// FounderEquityBps returns the founder's current fully diluted equity basis points in [0, 10_000].
func FounderEquityBps(fc FirmComponent, ownerID kernel.EntityID) int64 {
	if len(fc.CapTable) == 0 {
		if fc.InvestorEquityBps > 0 && fc.InvestorEquityBps <= 10_000 {
			return 10_000 - fc.InvestorEquityBps
		}
		return 10_000
	}
	var sumFounder int64
	for _, h := range fc.CapTable {
		if h.Role == EquityRoleFounder || (ownerID != 0 && h.HolderID == ownerID) {
			sumFounder += h.EquityBps
		}
	}
	if sumFounder <= 0 {
		return 0
	}
	if sumFounder > 10_000 {
		return 10_000
	}
	return sumFounder
}

// HasBoardSeat reports whether an institutional investor currently holds a board seat.
func HasBoardSeat(fc FirmComponent) bool {
	for _, h := range fc.CapTable {
		if h.Active && h.BoardSeat {
			return true
		}
	}
	return false
}

// HasActiveLockup reports whether the venture is inside any exit lockup window and the remaining months.
func HasActiveLockup(fc FirmComponent, tick kernel.Tick) (bool, int) {
	maxUntil := kernel.Tick(0)
	if fc.InvestorID != 0 || fc.InvestorEquityBps > 0 || fc.InvestorPrincipal > 0 || fc.InvestorLockUntil > tick {
		if fc.InvestorLockUntil > maxUntil {
			maxUntil = fc.InvestorLockUntil
		}
	}
	for _, h := range fc.CapTable {
		if h.Active && h.LockupUntil > maxUntil {
			maxUntil = h.LockupUntil
		}
	}
	if tick < maxUntil {
		return true, int(maxUntil - tick)
	}
	return false, 0
}

// ActiveCofounderIDs returns ascending sorted EntityIDs of living active NPC co-founders on CapTable.
func ActiveCofounderIDs(ws *kernel.WorldState, fc FirmComponent) []kernel.EntityID {
	if len(fc.CapTable) == 0 {
		return nil
	}
	var ids []kernel.EntityID
	for _, h := range fc.CapTable {
		if !h.Active || h.Role != EquityRoleCofounder || h.HolderID == 0 || h.EquityBps <= 0 {
			continue
		}
		if ws != nil {
			ent := ws.Entities.Get(h.HolderID)
			if ent == nil || !ent.Alive {
				continue
			}
		}
		if !slices.Contains(ids, h.HolderID) {
			ids = append(ids, h.HolderID)
		}
	}
	slices.Sort(ids)
	return ids
}

// VestedEquityBps computes linear cliff vesting for an EquityHolder at tick.
func VestedEquityBps(h EquityHolder, tick kernel.Tick) int64 {
	if !h.Active || h.EquityBps <= 0 {
		return 0
	}
	if h.Role != EquityRoleCofounder || h.VestTotalMonths <= 0 {
		return h.EquityBps
	}
	elapsed := int(tick - h.VestStartTick)
	if elapsed < 0 {
		elapsed = 0
	}
	if h.VestCliffMonths > 0 && elapsed < h.VestCliffMonths {
		return 0
	}
	if elapsed >= h.VestTotalMonths {
		return h.EquityBps
	}
	return (h.EquityBps * int64(elapsed)) / int64(h.VestTotalMonths)
}

// ApplyDilution dilutes existing CapTable holders proportionally to accommodate newHolder,
// keeping the total exact at 10_000 bps and synchronizing legacy investor fields.
func ApplyDilution(fc *FirmComponent, ownerID kernel.EntityID, newHolder EquityHolder) {
	if fc == nil {
		return
	}
	NormalizeCapTable(fc, ownerID)
	grantBps := newHolder.EquityBps
	if grantBps < 1 {
		grantBps = 1
	}
	if grantBps > 8000 {
		grantBps = 8000
	}
	newHolder.EquityBps = grantBps
	newHolder.Active = true

	remainBps := int64(10_000) - grantBps
	var scaledNonFounder int64
	founderIdx := -1
	for i := range fc.CapTable {
		h := &fc.CapTable[i]
		if !h.Active {
			continue
		}
		if h.Role == EquityRoleFounder {
			if founderIdx < 0 {
				founderIdx = i
			}
			continue
		}
		h.EquityBps = (h.EquityBps * remainBps) / 10_000
		scaledNonFounder += h.EquityBps
	}
	if founderIdx >= 0 {
		fBps := remainBps - scaledNonFounder
		if fBps < 0 {
			fBps = 0
		}
		fc.CapTable[founderIdx].EquityBps = fBps
	}
	fc.CapTable = append(fc.CapTable, newHolder)
	syncLegacyInvestorFields(fc)
}

// ComputeExitWaterfall distributes grossProceeds across outside investors (honoring 1x non-participating
// liquidation preferences first) and divides residual equity among vested co-founders and the founder.
// Unvested co-founder shares revert to the founder.
func ComputeExitWaterfall(fc FirmComponent, ownerID kernel.EntityID, grossProceeds kernel.Amount, tick kernel.Tick) (kernel.Amount, []ExitPayout) {
	if grossProceeds <= 0 {
		return 0, nil
	}
	norm := fc
	NormalizeCapTable(&norm, ownerID)

	// Group outside investors by descending SeniorityTier (higher tier pays first; 0 = pari passu legacy).
	type claimItem struct {
		holder EquityHolder
		claim  kernel.Amount
		tier   int
	}
	var allClaims []claimItem
	tierSet := make(map[int]struct{})
	for _, h := range norm.CapTable {
		if !h.Active || !isOutsideInvestorRole(h.Role) || (h.EquityBps <= 0 && h.InvestedPrincipal <= 0) {
			continue
		}
		proRata, _ := kernel.MulDiv(grossProceeds, h.EquityBps, 10_000)
		prefMult := h.LiqPrefMultBps
		if prefMult <= 0 {
			prefMult = 10_000
		}
		prefAmt := h.InvestedPrincipal
		if prefMult != 10_000 && h.InvestedPrincipal > 0 {
			if p, err := kernel.MulDiv(h.InvestedPrincipal, prefMult, 10_000); err == nil {
				prefAmt = p
			}
		}
		claim := max(prefAmt, proRata)
		if claim > grossProceeds {
			claim = grossProceeds
		}
		allClaims = append(allClaims, claimItem{holder: h, claim: claim, tier: h.SeniorityTier})
		tierSet[h.SeniorityTier] = struct{}{}
	}
	tiers := make([]int, 0, len(tierSet))
	for t := range tierSet {
		tiers = append(tiers, t)
	}
	slices.SortFunc(tiers, func(a, b int) int { return b - a })

	var payouts []ExitPayout
	var paidInvestor kernel.Amount
	for _, tier := range tiers {
		avail := grossProceeds - paidInvestor
		if avail <= 0 {
			break
		}
		var tierItems []claimItem
		var tierTotal kernel.Amount
		for _, it := range allClaims {
			if it.tier != tier {
				continue
			}
			tierItems = append(tierItems, it)
			if sum, err := kernel.SafeAdd(tierTotal, it.claim); err == nil {
				tierTotal = sum
			} else {
				tierTotal = avail
			}
		}
		if tierTotal <= 0 {
			continue
		}
		var tierPaid kernel.Amount
		for _, it := range tierItems {
			amt := it.claim
			if tierTotal > avail {
				if scaled, err := kernel.MulDiv(amt, int64(avail), int64(tierTotal)); err == nil {
					amt = scaled
				}
			}
			if tierPaid+amt > avail {
				amt = avail - tierPaid
			}
			tierPaid += amt
			paidInvestor += amt
			payouts = append(payouts, ExitPayout{
				HolderID:          it.holder.HolderID,
				Role:              it.holder.Role,
				EquityBps:         it.holder.EquityBps,
				VestedBps:         it.holder.EquityBps,
				InvestedPrincipal: it.holder.InvestedPrincipal,
				Amount:            amt,
			})
		}
	}

	residual := grossProceeds - paidInvestor
	if residual <= 0 {
		return 0, payouts
	}

	var totalInsiderBps int64
	var cofounders []EquityHolder
	for _, h := range norm.CapTable {
		if !h.Active || isOutsideInvestorRole(h.Role) {
			continue
		}
		totalInsiderBps += h.EquityBps
		if h.Role == EquityRoleCofounder && h.HolderID != ownerID && h.EquityBps > 0 {
			cofounders = append(cofounders, h)
		}
	}
	if totalInsiderBps <= 0 {
		totalInsiderBps = 10_000
	}

	var cofPaid kernel.Amount
	for _, h := range cofounders {
		vested := VestedEquityBps(h, tick)
		amt := kernel.Amount(0)
		if vested > 0 {
			if p, err := kernel.MulDiv(residual, vested, totalInsiderBps); err == nil {
				amt = p
			}
			if cofPaid+amt > residual {
				amt = residual - cofPaid
			}
			cofPaid += amt
		}
		payouts = append(payouts, ExitPayout{
			HolderID:          h.HolderID,
			Role:              h.Role,
			EquityBps:         h.EquityBps,
			VestedBps:         vested,
			InvestedPrincipal: h.InvestedPrincipal,
			Amount:            amt,
		})
	}
	founderShare := residual - cofPaid
	if founderShare < 0 {
		founderShare = 0
	}
	return founderShare, payouts
}

// ComputeOwnerFirmEquityValue returns the owner's diluted & waterfall-adjusted equity claim in local minor units,
// returning 0 after an IPO so Net Worth never double-counts a business alongside its KindMarket stock position.
func ComputeOwnerFirmEquityValue(fc FirmComponent, cashBalance kernel.Amount, ownerID kernel.EntityID, tick kernel.Tick) kernel.Amount {
	if fc.PublicMarketID != 0 || fc.FundingStage == FundingStagePublic {
		return 0
	}
	ev := ComputeFirmEquityValue(fc, cashBalance)
	founderShare, _ := ComputeExitWaterfall(fc, ownerID, ev, tick)
	return founderShare
}

// NextFundingRoundSpec validates eligibility and computes deterministic Seed -> Series A -> Series B terms.
func NextFundingRoundSpec(fc FirmComponent, totalEVLocal, scaledWage kernel.Amount, tick kernel.Tick) (FundingRoundSpec, string) {
	if fc.PublicMarketID != 0 || fc.FundingStage == FundingStagePublic {
		return FundingRoundSpec{}, "funding_max_stage"
	}
	stage := fc.FundingStage
	if stage == "" {
		if fc.InvestorID != 0 || fc.InvestorEquityBps > 0 {
			stage = FundingStageSeed
		} else {
			stage = FundingStageBootstrapped
		}
	}
	if fc.DistressStreak > 0 {
		return FundingRoundSpec{}, "funding_prereqs_unmet"
	}
	if fc.LastRoundTick > 0 && tick < fc.LastRoundTick+FundingRoundCooldownTicks {
		return FundingRoundSpec{}, "funding_cooldown"
	}
	if scaledWage < 10_000 {
		scaledWage = 10_000
	}

	founderBps := FounderEquityBps(fc, 0)
	switch stage {
	case FundingStageBootstrapped:
		if len(fc.TrailingEBITDA) < 3 || fc.MonthlyRevenue <= 0 {
			return FundingRoundSpec{}, "funding_prereqs_unmet"
		}
		const dilution int64 = 1500
		if (founderBps*(10_000-dilution))/10_000 < MinFounderFloorBps {
			return FundingRoundSpec{}, "funding_founder_floor"
		}
		preMoney := max(totalEVLocal, scaledWage*80)
		raise, err := kernel.MulDiv(preMoney, 1800, 10_000)
		if err != nil || raise <= 0 {
			raise = scaledWage * 14
		}
		return FundingRoundSpec{
			Stage:           FundingStageSeed,
			PreMoney:        preMoney,
			RaiseAmount:     raise,
			DilutionBps:     dilution,
			LockupMonths:    18,
			BoardSeat:       false,
			MaxSecondaryPct: 0,
		}, ""

	case FundingStageSeed:
		if len(fc.TrailingEBITDA) < 6 || (fc.PositiveEBITDAStreak < 3 && fc.MarketShare < 0.08 && fc.Productivity < 1.25) {
			return FundingRoundSpec{}, "funding_prereqs_unmet"
		}
		const dilution int64 = 1800
		if (founderBps*(10_000-dilution))/10_000 < MinFounderFloorBps {
			return FundingRoundSpec{}, "funding_founder_floor"
		}
		evScaled, _ := kernel.MulDiv(totalEVLocal, 12_500, 10_000)
		prevBase := max(fc.LastValuation, scaledWage*100)
		stepUp, _ := kernel.MulDiv(prevBase, 17_500, 10_000)
		preMoney := max(evScaled, stepUp)
		raise, err := kernel.MulDiv(preMoney, 2200, 10_000)
		if err != nil || raise <= 0 {
			raise = scaledWage * 35
		}
		return FundingRoundSpec{
			Stage:           FundingStageSeriesA,
			PreMoney:        preMoney,
			RaiseAmount:     raise,
			DilutionBps:     dilution,
			LockupMonths:    18,
			BoardSeat:       true,
			MaxSecondaryPct: 10,
		}, ""

	case FundingStageSeriesA:
		if fc.PositiveEBITDAStreak < 6 && fc.MarketShare < 0.14 && fc.Headcount < 25 {
			return FundingRoundSpec{}, "funding_prereqs_unmet"
		}
		const dilution int64 = 1500
		if (founderBps*(10_000-dilution))/10_000 < MinFounderFloorBps {
			return FundingRoundSpec{}, "funding_founder_floor"
		}
		evScaled, _ := kernel.MulDiv(totalEVLocal, 14_000, 10_000)
		prevBase := max(fc.LastValuation, scaledWage*250)
		stepUp, _ := kernel.MulDiv(prevBase, 18_000, 10_000)
		preMoney := max(evScaled, stepUp)
		raise, err := kernel.MulDiv(preMoney, 2000, 10_000)
		if err != nil || raise <= 0 {
			raise = scaledWage * 80
		}
		return FundingRoundSpec{
			Stage:           FundingStageSeriesB,
			PreMoney:        preMoney,
			RaiseAmount:     raise,
			DilutionBps:     dilution,
			LockupMonths:    18,
			BoardSeat:       true,
			MaxSecondaryPct: 15,
		}, ""

	default:
		return FundingRoundSpec{}, "funding_max_stage"
	}
}

// ComputeAcquisitionQuote prices an M&A buyout strictly above target cash + payroll floor
// with a 1.30x control premium so cash-stripping is impossible.
func ComputeAcquisitionQuote(targetFC FirmComponent, targetCash, cityScaledWage kernel.Amount, leveragePct int) AcquisitionQuote {
	if leveragePct < 0 {
		leveragePct = 0
	}
	if leveragePct > MaxAcquisitionLeveragePct {
		leveragePct = MaxAcquisitionLeveragePct
	}
	ev := ComputeFirmEquityValue(targetFC, targetCash)
	floorVal := targetCash + targetFC.MonthlyPayroll*18 + cityScaledWage*24
	baseVal := max(ev, floorVal)
	if baseVal <= targetCash {
		baseVal = targetCash + max(cityScaledWage*12, 100_000)
	}
	totalPrice, err := kernel.MulDiv(baseVal, 13_000, 10_000)
	if err != nil || totalPrice <= targetCash {
		totalPrice = baseVal + max(targetCash/4, 100_000)
	}
	debtAmt := kernel.Amount(0)
	if leveragePct > 0 {
		if d, dErr := kernel.MulDiv(totalPrice, int64(leveragePct), 100); dErr == nil && d > 0 {
			debtAmt = d
		}
	}
	cashReq := totalPrice - debtAmt
	if cashReq < 0 {
		cashReq = 0
	}
	hcGain := targetFC.Headcount
	if hcGain < 1 {
		hcGain = 1
	}
	shareGain := clampApt(0.04+float64(hcGain)/120.0, 0.04, 0.18)
	return AcquisitionQuote{
		TargetValuation: baseVal,
		TotalPrice:      totalPrice,
		DebtAmount:      debtAmt,
		CashRequired:    cashReq,
		ShareGain:       shareGain,
		HeadcountGain:   hcGain,
	}
}

// CheckIPOEligibility enforces the >= $50M EV & >= 24m positive EBITDA public-listing gate.
func CheckIPOEligibility(fc FirmComponent, evUSD kernel.Amount) (bool, string) {
	if fc.PublicMarketID != 0 || fc.FundingStage == FundingStagePublic {
		return false, "ipo_already_public"
	}
	if fc.DistressStreak > 0 || fc.PositiveEBITDAStreak < IPOMinPositiveEBITDAMonths || evUSD < IPOMinValuationUSD {
		return false, "ipo_prereqs_unmet"
	}
	return true, ""
}

// GenerateCompanyTicker returns a compact deterministic ASCII ticker (no snake_case).
func GenerateCompanyTicker(sectorID string, bid kernel.EntityID) string {
	prefix := "WLD"
	switch sectorID {
	case "tech":
		prefix = "TCH"
	case "finance":
		prefix = "FIN"
	case "healthcare":
		prefix = "HLT"
	case "energy":
		prefix = "NRG"
	case "consumer":
		prefix = "CON"
	case "real_estate":
		prefix = "EST"
	case "defense":
		prefix = "DEF"
	case "legal":
		prefix = "LGL"
	}
	suffix := bid % 100
	return fmt.Sprintf("%s%02d", prefix, suffix)
}

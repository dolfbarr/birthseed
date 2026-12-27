package modern

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"birthseed/internal/kernel"
)

// Philanthropy, Private Foundations, Child Trusts, Angel Investing & VC/PE LP constants (v0.20.5).
const (
	// FoundationMinCorpusUSD is $100,000 in USD minor units to establish an endowed Private Foundation.
	FoundationMinCorpusUSD kernel.Amount = 10_000_000
	// FoundationAnnualGrantBps is the IRS IRC §4942 5.0% annual qualifying grant payout mandate.
	FoundationAnnualGrantBps int64 = 500
)

const (
	FoundationYieldFloor = 0.040
	FoundationYieldCap   = 0.055

	FoundationFocusEducation = "education"
	FoundationFocusHealth    = "health"
	FoundationFocusClimate   = "climate"
	FoundationFocusArts      = "arts"

	// PhilanthropistMinGifts is the minimum gift count required alongside PhilanthropistThresholdUSD.
	PhilanthropistMinGifts = 3
)

const (
	// PhilanthropistThresholdUSD is $25,000 USD cumulative lifetime charitable giving across >= 3 gifts.
	PhilanthropistThresholdUSD kernel.Amount = 2_500_000

	// CharityMaxDeductibleIncomeBps caps annual tax-deductible giving at 50% of annual taxable income (IRS §170 benchmark).
	CharityMaxDeductibleIncomeBps int64 = 5_000

	ChildTrustClawbackTicks kernel.Tick = 36
	ChildTrustCooldownTicks kernel.Tick = 12
	ChildTrustMaxPerChild               = 8

	// AngelMinNetWorthUSD ($250K) and LPMinNetWorthUSD ($1M) accredited / qualified-purchaser thresholds in USD minor units.
	AngelMinNetWorthUSD kernel.Amount = 25_000_000
	LPMinNetWorthUSD    kernel.Amount = 100_000_000

	LPStrategyVCGrowth = "vc_growth"
	LPStrategyPEBuyout = "pe_buyout"

	LPInitialCallBps          int64 = 2_500 // 25% upfront call + 3 annual 25% tranches
	LPCallShortfallDilution   int64 = 1_500 // -15% distribution dilution per missed call
	MaxActiveAngelInvestments       = 32
	MaxActiveLPCommitments          = 24

	PrivateWealthStatusActive     = "active"
	PrivateWealthStatusExited     = "exited"
	PrivateWealthStatusWrittenOff = "written_off"
	PrivateWealthStatusMatured    = "matured"
)

// PrivateFoundationAccount models an irrevocable endowed private charitable foundation steered by the family.
type PrivateFoundationAccount struct {
	ID                    string                  `json:"id"`
	EscrowEntityID        kernel.EntityID         `json:"escrow_entity_id"`
	Focus                 string                  `json:"focus"` // education | health | climate | arts
	Currency              kernel.ResourceID       `json:"currency"`
	InitialCorpus         kernel.Amount           `json:"initial_corpus"`
	TotalGrantsPaid       kernel.Amount           `json:"total_grants_paid,omitempty"`
	EstablishedTick       kernel.Tick             `json:"established_tick"`
	LastGrantTick         kernel.Tick             `json:"last_grant_tick,omitempty"`
	FounderNameEN         string                  `json:"founder_name_en,omitempty"`
	FounderNameRU         string                  `json:"founder_name_ru,omitempty"`
	ChairPersonID         kernel.EntityID         `json:"chair_person_id,omitempty"`
	GrantsDirectedCount   int                     `json:"grants_directed_count,omitempty"`
	LastDirectedGrantTick kernel.Tick             `json:"last_directed_grant_tick,omitempty"`
	LastTopUpBonusTick    kernel.Tick             `json:"last_top_up_bonus_tick,omitempty"`
	GrantHistory          []FoundationGrantRecord `json:"grant_history,omitempty"`
}

// AngelInvestment tracks one direct illiquid startup investment with 4-7y lockup and power-law payoff.
type AngelInvestment struct {
	ID              string            `json:"id"`
	DealNameKey     string            `json:"deal_name_key,omitempty"`
	DealNameEN      string            `json:"deal_name_en"`
	DealNameRU      string            `json:"deal_name_ru"`
	SectorID        string            `json:"sector_id"`
	Currency        kernel.ResourceID `json:"currency"`
	InvestedLocal   kernel.Amount     `json:"invested_local"`
	InvestedUSD     kernel.Amount     `json:"invested_usd"`
	EntryTick       kernel.Tick       `json:"entry_tick"`
	MaturityTick    kernel.Tick       `json:"maturity_tick"`
	TechWaveBonus   float64           `json:"tech_wave_bonus,omitempty"`
	InvestorEdge    float64           `json:"investor_edge,omitempty"`
	Status          string            `json:"status"` // active | exited | written_off
	ExitMultiple    float64           `json:"exit_multiple,omitempty"`
	ExitPayoutLocal kernel.Amount     `json:"exit_payout_local,omitempty"`
	SettledTick     kernel.Tick       `json:"settled_tick,omitempty"`
}

// LPFundCommitment tracks a multi-year VC growth or PE buyout fund LP stake with staggered capital calls.
type LPFundCommitment struct {
	ID                 string            `json:"id"`
	FundNameKey        string            `json:"fund_name_key,omitempty"`
	FundNameEN         string            `json:"fund_name_en"`
	FundNameRU         string            `json:"fund_name_ru"`
	Strategy           string            `json:"strategy"` // vc_growth | pe_buyout
	SectorID           string            `json:"sector_id"`
	Currency           kernel.ResourceID `json:"currency"`
	CommittedLocal     kernel.Amount     `json:"committed_local"`
	CalledLocal        kernel.Amount     `json:"called_local"`
	DistributedLocal   kernel.Amount     `json:"distributed_local,omitempty"`
	CurrentNAVLocal    kernel.Amount     `json:"current_nav_local"`
	EntryTick          kernel.Tick       `json:"entry_tick"`
	MaturityTick       kernel.Tick       `json:"maturity_tick"`
	NextCallTick       kernel.Tick       `json:"next_call_tick,omitempty"`
	RemainingCalls     int               `json:"remaining_calls,omitempty"`
	DilutionPenaltyBps int64             `json:"dilution_penalty_bps,omitempty"`
	TechWaveBonus      float64           `json:"tech_wave_bonus,omitempty"`
	InvestorEdge       float64           `json:"investor_edge,omitempty"`
	Status             string            `json:"status"` // active | matured
	SettledTick        kernel.Tick       `json:"settled_tick,omitempty"`
}

// AngelDealOffer represents a deterministic rotating seed/angel investment opportunity.
type AngelDealOffer struct {
	Slot           int
	DealNameKey    string
	DealNameEN     string
	DealNameRU     string
	SectorID       string
	MaturityMonths int
	MinTicketUSD   kernel.Amount
	MaxTicketUSD   kernel.Amount
	TechWaveBonus  float64
	InvestorEdge   float64
}

// LPFundOffer represents a deterministic rotating institutional VC/PE LP commitment opportunity.
type LPFundOffer struct {
	Slot          int
	FundNameKey   string
	FundNameEN    string
	FundNameRU    string
	Strategy      string
	SectorID      string
	LockupMonths  int
	MinCommitUSD  kernel.Amount
	MaxCommitUSD  kernel.Amount
	TechWaveBonus float64
	InvestorEdge  float64
}

// NormalizeFoundationFocus canonicalizes foundation philanthropic mission categories.
func NormalizeFoundationFocus(focus string) string {
	switch strings.ToLower(strings.TrimSpace(focus)) {
	case FoundationFocusHealth:
		return FoundationFocusHealth
	case FoundationFocusClimate:
		return FoundationFocusClimate
	case FoundationFocusArts:
		return FoundationFocusArts
	default:
		return FoundationFocusEducation
	}
}

// FoundationEndowmentYieldRate returns conservative annual endowment yield anchored to sovereign policy rate in [4.0%, 5.5%].
func FoundationEndowmentYieldRate(policyRate float64) float64 {
	r := math.Max(FoundationYieldFloor, math.Min(FoundationYieldCap, 0.030+policyRate*0.65))
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return FoundationYieldFloor
	}
	return r
}

// ComputeFoundationCorpusUSD returns the charitable corpus held in pc.Foundation (tracked separately from personal Net Worth).
func ComputeFoundationCorpusUSD(ws *kernel.WorldState, pc PersonComponent) kernel.Amount {
	if ws == nil || ws.Ledger == nil || pc.Foundation == nil || pc.Foundation.EscrowEntityID == 0 {
		return 0
	}
	bal := ws.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
	if bal <= 0 {
		return 0
	}
	return ConvertCurrencyFX(ws, bal, pc.Foundation.Currency, ws.ReserveCurrency())
}

// ComputePrivateWealthPortfolioUSD sums active unrealized Angel cost basis and active VC/PE LP NAV in USD minor units.
func ComputePrivateWealthPortfolioUSD(ws *kernel.WorldState, pc PersonComponent) kernel.Amount {
	if ws == nil || ws.Ledger == nil {
		return 0
	}
	var total kernel.Amount
	for _, a := range pc.AngelInvestments {
		if a.Status != PrivateWealthStatusActive || a.InvestedLocal <= 0 {
			continue
		}
		usd := ConvertCurrencyFX(ws, a.InvestedLocal, a.Currency, ws.ReserveCurrency())
		if usd > 0 {
			if s, err := kernel.SafeAdd(total, usd); err == nil {
				total = s
			}
		}
	}
	for _, lp := range pc.LPFundCommitments {
		if lp.Status != PrivateWealthStatusActive {
			continue
		}
		val := lp.CurrentNAVLocal
		if val <= 0 {
			val = lp.CalledLocal
		}
		if val <= 0 {
			continue
		}
		usd := ConvertCurrencyFX(ws, val, lp.Currency, ws.ReserveCurrency())
		if usd > 0 {
			if s, err := kernel.SafeAdd(total, usd); err == nil {
				total = s
			}
		}
	}
	return total
}

// ComputeEligibleSBLOCCollateral returns FX-converted total market value of unlocked equities/ETFs/commodities
// and non-moratorium sovereign bonds eligible as SBLOC collateral in targetCcy, plus sorted entity IDs.
// Founder-locked IPO shares (IsCompanyListing && FounderID == actorID && Tick < FounderLockupUntil) are strictly excluded.
func ComputeEligibleSBLOCCollateral(
	ws *kernel.WorldState,
	reg *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	targetCcy kernel.ResourceID,
) (collateralLocal kernel.Amount, equityIDs []kernel.EntityID, bondIDs []kernel.EntityID) {
	if ws == nil || ws.Ledger == nil || reg == nil || ws.Graph == nil || actorID == 0 {
		return 0, nil, nil
	}
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindMarket:
			mc, ok, _ := kernel.GetComponent[MarketComponent](target, reg, CompMarket)
			if !ok || mc.Price <= 0 {
				continue
			}
			if mc.IsCompanyListing && mc.FounderID == actorID && ws.Clock.Tick < mc.FounderLockupUntil {
				continue
			}
			millis := int64(math.Round(edge.Meta["qty_millis"]))
			if millis <= 0 {
				millis = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if millis <= 0 {
				continue
			}
			val, err := kernel.MulDiv(mc.Price, millis, 1000)
			if err != nil || val <= 0 {
				continue
			}
			eq := ConvertCurrencyFX(ws, val, mc.Currency, targetCcy)
			if eq > 0 {
				if sum, sErr := kernel.SafeAdd(collateralLocal, eq); sErr == nil {
					collateralLocal = sum
					equityIDs = append(equityIDs, target.ID)
				}
			}
		case kernel.KindItem:
			bond, okB, _ := kernel.GetComponent[BondHoldingComponent](target, reg, CompBond)
			if !okB || bond.Principal <= 0 || bond.MoratoriumUntilTick > ws.Clock.Tick {
				continue
			}
			mktVal := EstimateBondMarketValue(ws, reg, bond)
			if mktVal <= 0 {
				continue
			}
			eq := ConvertCurrencyFX(ws, mktVal, bond.Currency, targetCcy)
			if eq > 0 {
				if sum, sErr := kernel.SafeAdd(collateralLocal, eq); sErr == nil {
					collateralLocal = sum
					bondIDs = append(bondIDs, target.ID)
				}
			}
		default:
		}
	}
	slices.SortFunc(equityIDs, cmp.Compare)
	slices.SortFunc(bondIDs, cmp.Compare)
	return collateralLocal, equityIDs, bondIDs
}

// ComputeEffectiveTaxRateForCharity resolves the active income tax rate used for charitable deduction rebates
// (0% in zero-PIT / territorial offshore contexts, clamped expat flat rate when active).
func ComputeEffectiveTaxRateForCharity(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pc PersonComponent) (rate float64, treasuryID kernel.EntityID) {
	if ws == nil || comps == nil || pc.TaxResidencyCountryID == 0 {
		return 0, 0
	}
	taxEnt := ws.Entities.Get(pc.TaxResidencyCountryID)
	if taxEnt == nil {
		return 0, 0
	}
	taxCC, ok, _ := kernel.GetComponent[CountryComponent](taxEnt, comps, CompCountry)
	if !ok || taxCC.TreasuryID == 0 {
		return 0, 0
	}
	rate = taxCC.IncomeTaxRate
	if av := FindActiveVisa(pc.ActiveVisas, taxCC.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil > ws.Clock.Tick {
		rate = av.ExpatFlatTaxRate
	}
	if rate <= 0 {
		return 0, taxCC.TreasuryID
	}
	return clampApt(rate, 0, 0.55), taxCC.TreasuryID
}

// EstimateAnnualTaxableIncomeLocal estimates annual local-currency taxable income from employment,
// scheduled inflow contracts, and net non-vacant rental properties.
func EstimateAnnualTaxableIncomeLocal(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	localCcy kernel.ResourceID,
) kernel.Amount {
	if ws == nil || comps == nil || actorID == 0 {
		return 0
	}
	var monthly kernel.Amount
	if actor := ws.Entities.Get(actorID); actor != nil && actor.Alive {
		if car, okC, _ := kernel.GetComponent[CareerComponent](actor, comps, CompCareer); okC && car.EmployerID != 0 && car.MonthlySalary > 0 {
			monthly += ConvertCurrencyFX(ws, car.MonthlySalary, car.Currency, localCcy)
		}
	}
	if ws.Contracts != nil {
		for _, c := range ws.Contracts.ActiveInflows() {
			if c.Payee == actorID && c.Amount > 0 {
				monthly += ConvertCurrencyFX(ws, c.Amount, c.Resource, localCcy)
			}
		}
	}
	if ws.Graph != nil {
		for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
			ent := ws.Entities.Get(edge.To)
			if ent == nil || !ent.Alive || ent.Kind != kernel.KindProperty {
				continue
			}
			if prop, okP, _ := kernel.GetComponent[PropertyComponent](ent, comps, CompProperty); okP &&
				!prop.IsPrimary && prop.MonthlyRent > 0 && prop.VacantMonths == 0 {
				shareBps := PropertyOwnerShareBps(prop)
				rentShare, _ := kernel.MulDiv(prop.MonthlyRent, shareBps, 10_000)
				monthly += ConvertCurrencyFX(ws, rentShare, prop.Currency, localCcy)
			}
		}
	}
	if monthly <= 0 {
		return 0
	}
	ann, err := kernel.MulDiv(monthly, 12, 1)
	if err != nil || ann < 0 {
		return 0
	}
	return ann
}

// ComputeCharitableTaxRebate calculates tax-deductible portion (capped at 50% of annual taxable income)
// and immediate Treasury tax rebate at effectiveRate.
func ComputeCharitableTaxRebate(
	donationLocal, ytdGivingLocal, annualIncomeLocal kernel.Amount,
	effectiveRate float64,
) (deductibleLocal, rebateLocal kernel.Amount) {
	if donationLocal <= 0 || annualIncomeLocal <= 0 || effectiveRate <= 0 {
		return 0, 0
	}
	annualCap, err := kernel.MulDiv(annualIncomeLocal, CharityMaxDeductibleIncomeBps, 10_000)
	if err != nil || annualCap <= ytdGivingLocal {
		return 0, 0
	}
	headroom := annualCap - ytdGivingLocal
	deductibleLocal = min(donationLocal, headroom)
	if deductibleLocal <= 0 {
		return 0, 0
	}
	rateBps := int64(math.Round(clampApt(effectiveRate, 0, 0.55) * 10_000))
	if rateBps <= 0 {
		return deductibleLocal, 0
	}
	rebateLocal, err = kernel.MulDiv(deductibleLocal, rateBps, 10_000)
	if err != nil || rebateLocal <= 0 {
		return deductibleLocal, 0
	}
	return deductibleLocal, rebateLocal
}

// ComputeInvestorEdge returns the actor's strongest living RelInvestor influence factor in [0, 0.50]
// plus whether they have at least one RelInvestor or Tier-1 investor connection.
func ComputeInvestorEdge(ws *kernel.WorldState, actorID kernel.EntityID) (edgeBonus float64, hasAngelContact, hasVCContact bool, count int) {
	if ws == nil || ws.Graph == nil || actorID == 0 {
		return 0, false, false, 0
	}
	for _, relEdge := range ws.Graph.Outgoing(actorID, kernel.RelInvestor) {
		target := ws.Entities.Get(relEdge.To)
		if target == nil || !target.Alive {
			continue
		}
		count++
		hasAngelContact = true
		if HasRelationTag(relEdge, "tier:vc") {
			hasVCContact = true
		}
		inf := 0.50
		if relEdge.Meta != nil && relEdge.Meta[MetaInfluence] > 0 {
			inf = relEdge.Meta[MetaInfluence]
		}
		cand := clampApt((relEdge.Strength/100.0)*0.20+inf*0.25, 0.05, 0.45)
		if cand > edgeBonus {
			edgeBonus = cand
		}
	}
	return edgeBonus, hasAngelContact, hasVCContact, count
}

var angelOfferTemplates = []struct {
	sector  string
	nameKey string
	nameEN  string
	lockMo  int
	minUSD  kernel.Amount
	maxUSD  kernel.Amount
}{
	{"tech", "modern.angel_deal.neuralops", "NeuralOps Cloud Seed", 60, 2_500_000, 15_000_000},
	{"energy", "modern.angel_deal.solidgrid", "SolidGrid Storage Round", 72, 5_000_000, 25_000_000},
	{"healthcare", "modern.angel_deal.longevbio", "LongevBio Seed II", 66, 5_000_000, 20_000_000},
	{"defense", "modern.angel_deal.aeromesh", "AeroMesh Autonomy", 78, 5_000_000, 25_000_000},
	{"finance", "modern.angel_deal.clearsettle", "ClearSettle Ledger", 54, 2_500_000, 15_000_000},
	{"consumer", "modern.angel_deal.hyperlocal", "HyperLocal ColdChain", 48, 2_500_000, 10_000_000},
}

var lpOfferTemplates = []struct {
	strategy string
	sector   string
	nameKey  string
	nameEN   string
	lockMo   int
	minUSD   kernel.Amount
	maxUSD   kernel.Amount
}{
	{LPStrategyVCGrowth, "tech", "modern.lp_fund.apex_vc", "Apex Frontier VC Fund", 72, 25_000_000, 150_000_000},
	{LPStrategyVCGrowth, "energy", "modern.lp_fund.decarb_vc", "Decarb Venture Partners", 84, 25_000_000, 120_000_000},
	{LPStrategyPEBuyout, "finance", "modern.lp_fund.nordic_pe", "Nordic Industrial Buyout LP", 84, 50_000_000, 200_000_000},
	{LPStrategyPEBuyout, "healthcare", "modern.lp_fund.medscale_pe", "MedScale Private Equity", 96, 50_000_000, 200_000_000},
}

// GenerateDeterministicAngelOffers builds 3 deterministic quarterly angel deals anchored to TechWaves and investor network.
func GenerateDeterministicAngelOffers(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	tick kernel.Tick,
) []AngelDealOffer {
	if ws == nil {
		return nil
	}
	invEdge, _, _, _ := ComputeInvestorEdge(ws, actorID)
	bucket := tick / 3
	out := make([]AngelDealOffer, 0, 3)
	used := map[int]bool{}
	for slot := range 3 {
		rng := kernel.SplitRNG(ws.Seed, "angel_offer", kernel.EntityID(slot+1), bucket)
		idx := rng.IntN(len(angelOfferTemplates))
		for used[idx] {
			idx = (idx + 1) % len(angelOfferTemplates)
		}
		used[idx] = true
		tpl := angelOfferTemplates[idx]
		twBonus := ActiveTechWaveBoostForSector(ws, comps, tpl.sector)
		out = append(out, AngelDealOffer{
			Slot:           slot,
			DealNameKey:    tpl.nameKey,
			DealNameEN:     tpl.nameEN,
			SectorID:       tpl.sector,
			MaturityMonths: tpl.lockMo,
			MinTicketUSD:   tpl.minUSD,
			MaxTicketUSD:   tpl.maxUSD,
			TechWaveBonus:  twBonus,
			InvestorEdge:   invEdge,
		})
	}
	return out
}

// GenerateDeterministicLPOffers builds 2 deterministic semi-annual VC/PE LP fund offerings.
func GenerateDeterministicLPOffers(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	actorID kernel.EntityID,
	tick kernel.Tick,
) []LPFundOffer {
	if ws == nil {
		return nil
	}
	invEdge, _, _, _ := ComputeInvestorEdge(ws, actorID)
	bucket := tick / 6
	rng := kernel.SplitRNG(ws.Seed, "lp_offer", kernel.EntityID(1), bucket)
	first := rng.IntN(len(lpOfferTemplates))
	out := make([]LPFundOffer, 0, 2)
	for slot := range 2 {
		tpl := lpOfferTemplates[(first+slot*2)%len(lpOfferTemplates)]
		twBonus := ActiveTechWaveBoostForSector(ws, comps, tpl.sector)
		out = append(out, LPFundOffer{
			Slot:          slot,
			FundNameKey:   tpl.nameKey,
			FundNameEN:    tpl.nameEN,
			Strategy:      tpl.strategy,
			SectorID:      tpl.sector,
			LockupMonths:  tpl.lockMo,
			MinCommitUSD:  tpl.minUSD,
			MaxCommitUSD:  tpl.maxUSD,
			TechWaveBonus: twBonus,
			InvestorEdge:  invEdge,
		})
	}
	return out
}

// RollAngelExitMultiple samples empirical power-law angel payoff outcomes using rng:
// ~65% 0x write-offs, ~22% 1-2.5x, ~10% 4-7x, ~3% continuous Pareto upper tail (alpha=1.35, 12x..250x unicorn outlier).
func RollAngelExitMultiple(rng *kernel.RNG, techWaveBonus, investorEdge float64) (status string, mult float64) {
	if rng == nil {
		return PrivateWealthStatusExited, 1.5
	}
	// Empirical angel power-law distribution (AngelList / PitchBook / Carta benchmark):
	// continuous Pareto Type-I upper tail above 12x with alpha = 1.65 (finite mean, true unicorn outliers up to 250x).
	shift := clampApt(techWaveBonus*0.25+investorEdge*0.20, -0.05, 0.08)
	u := rng.Float64()
	writeOffCut := math.Max(0.48, 0.65-shift)
	modestCut := math.Max(writeOffCut+0.16, 0.87-shift*0.50)
	strongCut := math.Max(modestCut+0.07, 0.97-shift*0.25)
	switch {
	case u < writeOffCut:
		return PrivateWealthStatusWrittenOff, 0.0
	case u < modestCut:
		return PrivateWealthStatusExited, 1.0 + rng.Float64()*1.5
	case u < strongCut:
		return PrivateWealthStatusExited, 4.0 + rng.Float64()*3.0
	default:
		tailU := math.Max(rng.Float64(), 1e-4)
		paretoMult := 12.0 * math.Pow(tailU, -1.0/1.65)
		return PrivateWealthStatusExited, clampApt(paretoMult, 12.0, 250.0)
	}
}

// ComputeLPAnnualNAVAndDPI updates residual fund NAV along a VC/PE J-curve and calculates annual DPI distribution (years 4+).
// Total value subtracts prior distributedLocal so interim DPI is never double-counted at liquidation, and includes
// empirical sub-1.0x downside realization tails (Cambridge Associates / Preqin calibration, v2.2.0).
func ComputeLPAnnualNAVAndDPI(
	rng *kernel.RNG,
	strategy string,
	techWaveBonus float64,
	elapsedMo, totalMo int,
	calledLocal kernel.Amount,
	distributedLocal kernel.Amount,
	dilutionPenaltyBps int64,
) (nextNAVLocal, interimDistLocal kernel.Amount) {
	if calledLocal <= 0 {
		return 0, 0
	}
	u := 0.5
	if rng != nil {
		u = rng.Float64()
	}
	isVC := strategy == LPStrategyVCGrowth
	dilutionBps := max(2_000, 10_000-dilutionPenaltyBps)
	var growth float64
	switch {
	case elapsedMo <= 24:
		// Early fee drag J-curve trough (0.85x-0.96x).
		growth = 0.85 + u*0.11 + techWaveBonus*0.10
	case elapsedMo <= 42:
		// Mid-fund markup with downside variance.
		if isVC {
			growth = 0.82 + u*0.46 + techWaveBonus*0.22
		} else {
			growth = 0.92 + u*0.28 + techWaveBonus*0.14
		}
	default:
		// Mature realization tail with empirical sub-1.0x downside (VC 20%, PE 12%).
		if isVC {
			if u < 0.20 {
				growth = 0.35 + (u/0.20)*0.55
			} else {
				v := (u - 0.20) / 0.80
				growth = 0.95 + v*0.95 + techWaveBonus*0.35
			}
		} else {
			if u < 0.12 {
				growth = 0.65 + (u/0.12)*0.30
			} else {
				v := (u - 0.12) / 0.88
				growth = 1.00 + v*0.55 + techWaveBonus*0.18
			}
		}
	}
	totalVal := kernel.Amount(math.Round(float64(calledLocal) * growth))
	if adj, err := kernel.MulDiv(totalVal, dilutionBps, 10_000); err == nil && adj >= 0 {
		totalVal = adj
	}
	residual := totalVal - distributedLocal
	if residual <= 0 {
		return 0, 0
	}
	nextNAVLocal = residual
	if elapsedMo >= 48 && elapsedMo < totalMo && nextNAVLocal > 0 {
		distShare := 0.16 + u*0.14
		if !isVC {
			distShare = 0.14 + u*0.10
		}
		interimDistLocal = kernel.Amount(math.Round(float64(nextNAVLocal) * distShare))
		if interimDistLocal >= nextNAVLocal {
			interimDistLocal = nextNAVLocal / 2
		}
		nextNAVLocal -= interimDistLocal
	}
	return nextNAVLocal, interimDistLocal
}

// RollAngelExitMultipleWithMarket couples Angel exit odds to live sector MarketComponent trailing return
// and active ShockCreditCrisis regimes (v2.18.0 V2230 §2.4).
func RollAngelExitMultipleWithMarket(rng *kernel.RNG, techWaveBonus, investorEdge, sectorReturn12m float64, hasCreditCrisis bool) (status string, mult float64) {
	mktShift := clampApt(sectorReturn12m*0.22, -0.07, 0.07)
	if hasCreditCrisis {
		mktShift -= 0.06
	}
	status, mult = RollAngelExitMultiple(rng, techWaveBonus+mktShift, investorEdge)
	if status == PrivateWealthStatusExited && hasCreditCrisis {
		mult = math.Max(0.65, mult*0.78)
	}
	return status, mult
}

// ComputeLPAnnualNAVAndDPIWithMarket couples VC/PE LP J-curve NAV & DPI distributions to live sector market
// performance and ShockCreditCrisis regimes (v2.18.0 V2230 §2.4).
func ComputeLPAnnualNAVAndDPIWithMarket(
	rng *kernel.RNG,
	strategy string,
	techWaveBonus float64,
	sectorReturn12m float64,
	hasCreditCrisis bool,
	elapsedMo, totalMo int,
	calledLocal kernel.Amount,
	distributedLocal kernel.Amount,
	dilutionPenaltyBps int64,
) (nextNAVLocal, interimDistLocal kernel.Amount) {
	mktBoost := clampApt(sectorReturn12m*0.40, -0.22, 0.25)
	if hasCreditCrisis {
		mktBoost -= 0.16
	}
	nav, dpi := ComputeLPAnnualNAVAndDPI(rng, strategy, techWaveBonus+mktBoost, elapsedMo, totalMo, calledLocal, distributedLocal, dilutionPenaltyBps)
	if hasCreditCrisis && dpi > 0 {
		// Frozen exit markets halve interim DPI distributions during credit crises.
		dpi = dpi / 2
		nav += dpi
	}
	return nav, dpi
}

// SortedActiveAngelAndLPTotals counts active Angel and LP positions and summarizes active local exposure.
func SortedActiveAngelAndLPCounts(pc PersonComponent) (activeAngel, activeLP int) {
	for _, a := range pc.AngelInvestments {
		if a.Status == PrivateWealthStatusActive {
			activeAngel++
		}
	}
	for _, lp := range pc.LPFundCommitments {
		if lp.Status == PrivateWealthStatusActive {
			activeLP++
		}
	}
	return activeAngel, activeLP
}

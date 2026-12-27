package kernel

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
)

var (
	ErrInsufficientFunds = errors.New("kernel: insufficient funds")
	ErrNegativeAmount    = errors.New("kernel: negative ledger amount")
	ErrUnknownResource   = errors.New("kernel: unknown resource")
)

const (
	// DefaultBaseFXSpreadBps is the 0.50% (50 bps) base conversion spread booked to FXSpreadRevenue.
	DefaultBaseFXSpreadBps int64 = 50
	// fxRateScale represents 1.000000 in 6-decimal fixed-point for exact 128-bit FX conversion.
	fxRateScale int64 = 1_000_000
	// ReserveCurrency is the canonical reporting currency (USD).
	ReserveCurrency ResourceID = "usd"
)

// ResourceDef defines a fungible currency or commodity tracked by ResourceLedger.
type ResourceDef struct {
	ID      ResourceID `yaml:"id" json:"id"`
	Name    string     `yaml:"name" json:"name"`
	NameKey string     `yaml:"name_key,omitempty" json:"name_key,omitempty"`
	Symbol  string     `yaml:"symbol" json:"symbol"`
	Kind    string     `yaml:"kind" json:"kind"` // "currency", "commodity", "abstract"
	BaseFX  float64    `yaml:"base_fx" json:"base_fx"`
}

// LedgerEntry records one double-entry balance movement.
type LedgerEntry struct {
	Tick     Tick       `json:"tick"`
	From     EntityID   `json:"from"` // 0 = Mint
	To       EntityID   `json:"to"`   // 0 = Burn
	Resource ResourceID `json:"resource"`
	Amount   Amount     `json:"amount"`
	Category string     `json:"category"`
}

// FXFlowState tracks exponentially decayed net swap flow and per-tick cumulative depth volume
// so FX depreciation depends on real swap flow pressure rather than raw cumulative pool overdraft.
type FXFlowState struct {
	DecayedNetFlowUSD Amount `json:"decayed_net_flow_usd"` // positive = net selling of currency into USD
	TickVolumeUSD     Amount `json:"tick_volume_usd"`      // reset each tick; drives depth slippage
}

// ResourceLedger enforces strict double-entry conservation with 128-bit FX math,
// clearing-account swaps, atomic multi-currency settlement, and conservation-safe redenomination.
type ResourceLedger struct {
	ReserveCurrency ResourceID                         `json:"reserve_currency,omitempty"`
	Defs            map[ResourceID]ResourceDef         `json:"defs"`
	Accounts        map[EntityID]map[ResourceID]Amount `json:"-"`
	TotalMinted     map[ResourceID]Amount              `json:"total_minted"`
	TotalBurned     map[ResourceID]Amount              `json:"total_burned"`
	FXRates         map[ResourceID]float64             `json:"fx_rates"` // units of resource per 1.0 reserve unit
	FXFlows         map[ResourceID]*FXFlowState        `json:"fx_flows"`
	FXPoolID        EntityID                           `json:"fx_pool_id"`
	FXSpreadRevID   EntityID                           `json:"fx_spread_rev_id"`
	RedenomRoundID  EntityID                           `json:"redenom_round_id"`
	Recent          []LedgerEntry                      `json:"recent,omitempty"`
	MaxRecent       int                                `json:"max_recent"`
	recentHead      int
	recentWrapped   bool
}

// Reserve returns the ledger's active reserve currency (defaulting to ReserveCurrency "usd").
func (l *ResourceLedger) Reserve() ResourceID {
	if l != nil && l.ReserveCurrency != "" {
		return l.ReserveCurrency
	}
	return ReserveCurrency
}

// SetReserveCurrency configures a non-default reserve currency (e.g. "gbp", "credits") for custom era/scenario packs.
func (l *ResourceLedger) SetReserveCurrency(ccy ResourceID) {
	if l == nil {
		return
	}
	l.ReserveCurrency = ccy
	if ccy != "" {
		l.FXRates[ccy] = 1.0
	}
}

// NewResourceLedger constructs a conservation-enforcing ledger with explicit clearing entity IDs.
func NewResourceLedger(defs []ResourceDef, fxPoolID, fxSpreadRevID, redenomRoundID EntityID) *ResourceLedger {
	l := &ResourceLedger{
		Defs:           make(map[ResourceID]ResourceDef, len(defs)),
		Accounts:       make(map[EntityID]map[ResourceID]Amount),
		TotalMinted:    make(map[ResourceID]Amount),
		TotalBurned:    make(map[ResourceID]Amount),
		FXRates:        make(map[ResourceID]float64, len(defs)),
		FXFlows:        make(map[ResourceID]*FXFlowState, len(defs)),
		FXPoolID:       fxPoolID,
		FXSpreadRevID:  fxSpreadRevID,
		RedenomRoundID: redenomRoundID,
		MaxRecent:      200,
	}
	for _, d := range defs {
		l.Defs[d.ID] = d
		fx := d.BaseFX
		if fx <= 0 {
			fx = 1.0
		}
		l.FXRates[d.ID] = fx
		l.FXFlows[d.ID] = &FXFlowState{}
	}
	return l
}

func (l *ResourceLedger) ensureAccount(id EntityID) map[ResourceID]Amount {
	acc, ok := l.Accounts[id]
	if !ok {
		acc = make(map[ResourceID]Amount)
		l.Accounts[id] = acc
	}
	return acc
}

// Balance returns the exact minor-unit balance of resource r on entity id.
func (l *ResourceLedger) Balance(id EntityID, r ResourceID) Amount {
	acc, ok := l.Accounts[id]
	if !ok {
		return 0
	}
	return acc[r]
}

// Mint creates new supply and credits it to entity to.
func (l *ResourceLedger) Mint(tick Tick, to EntityID, r ResourceID, amount Amount, category string) error {
	if amount < 0 {
		return fmt.Errorf("%w: mint %d %s", ErrNegativeAmount, amount, r)
	}
	if amount == 0 {
		return nil
	}
	acc := l.ensureAccount(to)
	nextBal, err := SafeAdd(acc[r], amount)
	if err != nil {
		return fmt.Errorf("mint balance overflow for entity %d %s: %w", to, r, err)
	}
	nextMinted, err := SafeAdd(l.TotalMinted[r], amount)
	if err != nil {
		return fmt.Errorf("mint total overflow for %s: %w", r, err)
	}
	acc[r] = nextBal
	l.TotalMinted[r] = nextMinted
	l.appendRecent(LedgerEntry{Tick: tick, From: 0, To: to, Resource: r, Amount: amount, Category: category})
	return nil
}

// Burn destroys supply from entity from (allowOverdraft=true only for sovereign/clearing accounts).
func (l *ResourceLedger) Burn(tick Tick, from EntityID, r ResourceID, amount Amount, category string, allowOverdraft bool) error {
	if amount < 0 {
		return fmt.Errorf("%w: burn %d %s", ErrNegativeAmount, amount, r)
	}
	if amount == 0 {
		return nil
	}
	acc := l.ensureAccount(from)
	if !allowOverdraft && acc[r] < amount {
		return fmt.Errorf("%w: burn %s on entity %d (have %d, need %d)", ErrInsufficientFunds, r, from, acc[r], amount)
	}
	nextBal, err := SafeSub(acc[r], amount)
	if err != nil {
		return fmt.Errorf("burn balance overflow for entity %d %s: %w", from, r, err)
	}
	nextBurned, err := SafeAdd(l.TotalBurned[r], amount)
	if err != nil {
		return fmt.Errorf("burn total overflow for %s: %w", r, err)
	}
	acc[r] = nextBal
	l.TotalBurned[r] = nextBurned
	l.appendRecent(LedgerEntry{Tick: tick, From: from, To: 0, Resource: r, Amount: amount, Category: category})
	return nil
}

// Transfer moves an exact amount from -> to without altering total money supply.
func (l *ResourceLedger) Transfer(tick Tick, from, to EntityID, r ResourceID, amount Amount, category string, allowOverdraft bool) error {
	if amount < 0 {
		return fmt.Errorf("%w: transfer %d %s", ErrNegativeAmount, amount, r)
	}
	if amount == 0 || from == to {
		return nil
	}
	fromAcc := l.ensureAccount(from)
	if !allowOverdraft && fromAcc[r] < amount {
		return fmt.Errorf("%w: %s on entity %d (have %d, need %d)", ErrInsufficientFunds, r, from, fromAcc[r], amount)
	}
	toAcc := l.ensureAccount(to)
	nextFrom, err := SafeSub(fromAcc[r], amount)
	if err != nil {
		return fmt.Errorf("transfer debit overflow on entity %d %s: %w", from, r, err)
	}
	nextTo, err := SafeAdd(toAcc[r], amount)
	if err != nil {
		return fmt.Errorf("transfer credit overflow on entity %d %s: %w", to, r, err)
	}
	fromAcc[r] = nextFrom
	toAcc[r] = nextTo
	l.appendRecent(LedgerEntry{Tick: tick, From: from, To: to, Resource: r, Amount: amount, Category: category})
	return nil
}

// ConvertToReserve estimates the active reserve-currency value of amount in resource r using
// 128-bit round-half-up math so reserve conversions align across portfolio, net worth, and balance sheet.
func (l *ResourceLedger) ConvertToReserve(r ResourceID, amount Amount) (Amount, error) {
	if r == l.Reserve() || amount == 0 {
		return amount, nil
	}
	fx, ok := l.FXRates[r]
	if !ok || fx <= 0 {
		return 0, fmt.Errorf("%w: %s", ErrUnknownResource, r)
	}
	scaledFX := int64(math.Round(fx * float64(fxRateScale)))
	if scaledFX <= 0 {
		scaledFX = 1
	}
	return mulDivRoundHalfUp(amount, fxRateScale, scaledFX)
}

func mulDivRoundHalfUp(a Amount, num, den int64) (Amount, error) {
	if den == 0 {
		return 0, ErrDivisionByZero
	}
	if a == 0 || num == 0 {
		return 0, nil
	}
	neg := (a < 0) != (num < 0)
	if den < 0 {
		neg = !neg
	}
	ua := absUint64(int64(a))
	un := absUint64(num)
	ud := absUint64(den)

	hi, lo := bits.Mul64(ua, un)
	if hi >= ud {
		return 0, ErrAmountOverflow
	}
	q, rem := bits.Div64(hi, lo, ud)
	if rem >= (ud+1)/2 {
		q++
	}
	if !neg {
		if q > math.MaxInt64 {
			return 0, ErrAmountOverflow
		}
		return Amount(q), nil
	}
	maxNeg := uint64(math.MaxInt64) + 1
	if q > maxNeg {
		return 0, ErrAmountOverflow
	}
	if q == maxNeg {
		return Amount(math.MinInt64), nil
	}
	return -Amount(q), nil // #nosec G115 -- q < maxNeg == MaxInt64+1 so q fits strictly in int64
}

// ConvertToUSD estimates the reserve-currency value of amount in resource r using 128-bit math.
// Retained as a backward-compatible alias for ConvertToReserve.
func (l *ResourceLedger) ConvertToUSD(r ResourceID, amount Amount) (Amount, error) {
	return l.ConvertToReserve(r, amount)
}

// QuoteSwapFX computes the exact net output and spread fee for swapping fromAmt of fromCcy into toCcy,
// including base spread (50 bps) plus cumulative per-tick FX depth slippage (pure read-only).
func (l *ResourceLedger) QuoteSwapFX(fromCcy, toCcy ResourceID, fromAmt Amount, monthlyDepthUSD Amount) (netOut, spreadInFrom Amount, err error) {
	if fromAmt < 0 {
		return 0, 0, ErrNegativeAmount
	}
	if fromAmt == 0 || fromCcy == toCcy {
		return fromAmt, 0, nil
	}
	fromFX, okFrom := l.FXRates[fromCcy]
	toFX, okTo := l.FXRates[toCcy]
	if !okFrom || fromFX <= 0 {
		return 0, 0, fmt.Errorf("%w: %s", ErrUnknownResource, fromCcy)
	}
	if !okTo || toFX <= 0 {
		return 0, 0, fmt.Errorf("%w: %s", ErrUnknownResource, toCcy)
	}

	usdVal, err := l.ConvertToUSD(fromCcy, fromAmt)
	if err != nil {
		return 0, 0, err
	}
	spreadBps := DefaultBaseFXSpreadBps
	if monthlyDepthUSD > 0 {
		var priorVol Amount
		if st := l.FXFlows[fromCcy]; st != nil {
			priorVol = st.TickVolumeUSD
		}
		// Cumulative per-tick depth slippage prevents splitting orders to bypass slippage.
		cumVol, addErr := SafeAdd(priorVol, usdVal)
		if addErr == nil && cumVol > 0 {
			extraBps, mdErr := MulDiv(cumVol, 500, int64(monthlyDepthUSD)) // up to +500 bps per depth unit
			if mdErr == nil && extraBps > 0 {
				if extraBps > 2000 {
					extraBps = 2000 // cap slippage at 20%
				}
				spreadBps += int64(extraBps)
			}
		}
	}

	spreadInFrom, err = MulDiv(fromAmt, spreadBps, 10_000)
	if err != nil {
		return 0, 0, err
	}
	netInFrom, err := SafeSub(fromAmt, spreadInFrom)
	if err != nil {
		return 0, 0, err
	}

	// Convert netInFrom -> USD -> toCcy with 128-bit intermediate precision.
	fromScaled := int64(math.Round(fromFX * float64(fxRateScale)))
	toScaled := int64(math.Round(toFX * float64(fxRateScale)))
	if fromScaled <= 0 {
		fromScaled = 1
	}
	if toScaled <= 0 {
		toScaled = 1
	}
	netOut, err = MulDiv(netInFrom, toScaled, fromScaled)
	if err != nil {
		return 0, 0, err
	}
	return netOut, spreadInFrom, nil
}

// SwapFX executes a conservation-preserving cross-currency swap through the FXLiquidityPool clearing entity,
// booking spread revenue into FXSpreadRevID and updating decayed flow metrics.
func (l *ResourceLedger) SwapFX(tick Tick, actor EntityID, fromCcy, toCcy ResourceID, fromAmt, monthlyDepthUSD Amount) (Amount, error) {
	if fromAmt == 0 || fromCcy == toCcy {
		return fromAmt, nil
	}
	if l.FXPoolID == 0 || l.FXSpreadRevID == 0 {
		return 0, fmt.Errorf("fx clearing entities not configured")
	}
	netOut, spread, err := l.QuoteSwapFX(fromCcy, toCcy, fromAmt, monthlyDepthUSD)
	if err != nil {
		return 0, err
	}
	if l.Balance(actor, fromCcy) < fromAmt {
		return 0, fmt.Errorf("%w: swap %s on entity %d (have %d, need %d)", ErrInsufficientFunds, fromCcy, actor, l.Balance(actor, fromCcy), fromAmt)
	}
	principal, err := SafeSub(fromAmt, spread)
	if err != nil {
		return 0, err
	}
	if err := l.Transfer(tick, actor, l.FXSpreadRevID, fromCcy, spread, "fx:spread", false); err != nil {
		return 0, err
	}
	if err := l.Transfer(tick, actor, l.FXPoolID, fromCcy, principal, "fx:swap_in", false); err != nil {
		return 0, err
	}
	// FXLiquidityPool is a clearing account (allowOverdraft=true); (-X)+(+X)==0 preserves conservation.
	if err := l.Transfer(tick, l.FXPoolID, actor, toCcy, netOut, "fx:swap_out", true); err != nil {
		return 0, err
	}

	if usdVal, convErr := l.ConvertToUSD(fromCcy, principal); convErr == nil {
		l.recordFXFlow(fromCcy, usdVal, usdVal)
		l.recordFXFlow(toCcy, -usdVal, usdVal)
	}
	return netOut, nil
}

func (l *ResourceLedger) recordFXFlow(ccy ResourceID, signedUSD, absUSD Amount) {
	st, ok := l.FXFlows[ccy]
	if !ok {
		st = &FXFlowState{}
		l.FXFlows[ccy] = st
	}
	if next, err := SafeAdd(st.DecayedNetFlowUSD, signedUSD); err == nil {
		st.DecayedNetFlowUSD = next
	}
	if next, err := SafeAdd(st.TickVolumeUSD, absUSD); err == nil {
		st.TickVolumeUSD = next
	}
}

// DecayFXFlows applies exponential decay (half-life ~4 ticks: multiply by 0.84) and resets per-tick volume.
func (l *ResourceLedger) DecayFXFlows() {
	keys := make([]ResourceID, 0, len(l.FXFlows))
	for k := range l.FXFlows {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		st := l.FXFlows[k]
		if decayed, err := MulDiv(st.DecayedNetFlowUSD, 84, 100); err == nil {
			st.DecayedNetFlowUSD = decayed
		}
		st.TickVolumeUSD = 0
	}
}

// PayWithAutoFX atomically verifies that payer can cover amount in contractCcy using
// deterministic priority order (contractCcy -> residenceCcy -> USD -> remaining sorted currencies),
// swaps only the exact needed deficit via FXLiquidityPool, and transfers to payee.
// If total liquidity is insufficient, zero swaps are performed and ErrInsufficientFunds is returned.
func (l *ResourceLedger) PayWithAutoFX(
	tick Tick,
	payer, payee EntityID,
	contractCcy, residenceCcy ResourceID,
	amount, monthlyDepthUSD Amount,
	category string,
) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if amount == 0 || payer == payee {
		return nil
	}
	if l.Balance(payer, contractCcy) >= amount {
		return l.Transfer(tick, payer, payee, contractCcy, amount, category, false)
	}
	acc := l.Accounts[payer]
	if len(acc) == 0 {
		return ErrInsufficientFunds
	}
	if len(acc) == 1 {
		for ccy, bal := range acc {
			if ccy == contractCcy || bal <= 0 {
				return ErrInsufficientFunds
			}
		}
	}

	// Build deterministic candidate currency list.
	candidates := l.orderedCurrencies(payer, contractCcy, residenceCcy)
	deficit, err := SafeSub(amount, l.Balance(payer, contractCcy))
	if err != nil {
		return err
	}

	type plannedSwap struct {
		ccy     ResourceID
		fromAmt Amount
	}
	var swaps []plannedSwap
	remainingDeficit := deficit

	for _, ccy := range candidates {
		if remainingDeficit <= 0 {
			break
		}
		avail := l.Balance(payer, ccy)
		if avail <= 0 {
			continue
		}
		maxOut, _, qErr := l.QuoteSwapFX(ccy, contractCcy, avail, monthlyDepthUSD)
		if qErr != nil || maxOut <= 0 {
			continue
		}
		if maxOut <= remainingDeficit {
			swaps = append(swaps, plannedSwap{ccy: ccy, fromAmt: avail})
			remainingDeficit, err = SafeSub(remainingDeficit, maxOut)
			if err != nil {
				return err
			}
			continue
		}
		// Binary search the minimal fromAmt in [1, avail] producing >= remainingDeficit.
		lo, hi := Amount(1), avail
		best := avail
		for lo <= hi {
			mid := lo + (hi-lo)/2
			out, _, mErr := l.QuoteSwapFX(ccy, contractCcy, mid, monthlyDepthUSD)
			if mErr == nil && out >= remainingDeficit {
				best = mid
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		}
		swaps = append(swaps, plannedSwap{ccy: ccy, fromAmt: best})
		remainingDeficit = 0
	}

	if remainingDeficit > 0 {
		return ErrInsufficientFunds
	}

	// Execute planned swaps sequentially, then pay exact contract amount.
	for _, s := range swaps {
		if _, err := l.SwapFX(tick, payer, s.ccy, contractCcy, s.fromAmt, monthlyDepthUSD); err != nil {
			return err
		}
	}
	return l.Transfer(tick, payer, payee, contractCcy, amount, category, false)
}

func (l *ResourceLedger) orderedCurrencies(actor EntityID, contractCcy, residenceCcy ResourceID) []ResourceID {
	var order [2]ResourceID
	nOrder := 0
	hasPref := func(ccy ResourceID) bool {
		if ccy == contractCcy {
			return true
		}
		for i := 0; i < nOrder; i++ {
			if order[i] == ccy {
				return true
			}
		}
		return false
	}
	if residenceCcy != "" && !hasPref(residenceCcy) {
		order[nOrder] = residenceCcy
		nOrder++
	}
	resCcy := l.Reserve()
	if !hasPref(resCcy) {
		order[nOrder] = resCcy
		nOrder++
	}
	acc, ok := l.Accounts[actor]
	if !ok || len(acc) == 0 {
		return slices.Clone(order[:nOrder])
	}
	var rest []ResourceID
	for ccy := range acc {
		if !hasPref(ccy) {
			rest = append(rest, ccy)
		}
	}
	if len(rest) > 1 {
		slices.Sort(rest)
	}
	out := make([]ResourceID, 0, nOrder+len(rest))
	out = append(out, order[:nOrder]...)
	return append(out, rest...)
}

// Redenominate atomically divides all balances, totals, and FX rate of ccy by factor (e.g. 1000)
// and posts the exact integer truncation residual to RedenomRoundID so VerifyConservation() holds strictly.
func (l *ResourceLedger) Redenominate(ccy ResourceID, factor int64) error {
	if factor <= 1 {
		return fmt.Errorf("redenomination factor must be > 1, got %d", factor)
	}
	if l.RedenomRoundID == 0 {
		return fmt.Errorf("redenomination rounding entity id not configured")
	}

	entityIDs := make([]EntityID, 0, len(l.Accounts))
	for id := range l.Accounts {
		entityIDs = append(entityIDs, id)
	}
	slices.Sort(entityIDs)

	var actualSum Amount
	for _, id := range entityIDs {
		acc := l.Accounts[id]
		bal, ok := acc[ccy]
		if !ok || bal == 0 {
			continue
		}
		scaled, err := MulDiv(bal, 1, factor)
		if err != nil {
			return err
		}
		acc[ccy] = scaled
		actualSum, err = SafeAdd(actualSum, scaled)
		if err != nil {
			return err
		}
	}

	newMinted, err := MulDiv(l.TotalMinted[ccy], 1, factor)
	if err != nil {
		return err
	}
	newBurned, err := MulDiv(l.TotalBurned[ccy], 1, factor)
	if err != nil {
		return err
	}
	l.TotalMinted[ccy] = newMinted
	l.TotalBurned[ccy] = newBurned

	expected, err := SafeSub(newMinted, newBurned)
	if err != nil {
		return err
	}
	residual, err := SafeSub(expected, actualSum)
	if err != nil {
		return err
	}
	if residual != 0 {
		roundAcc := l.ensureAccount(l.RedenomRoundID)
		nextRound, err := SafeAdd(roundAcc[ccy], residual)
		if err != nil {
			return err
		}
		roundAcc[ccy] = nextRound
	}

	if fx, ok := l.FXRates[ccy]; ok && fx > 0 {
		l.FXRates[ccy] = fx / float64(factor)
	}
	return nil
}

// VerifyConservation asserts sum(all entity balances) == TotalMinted - TotalBurned for every resource.
func (l *ResourceLedger) VerifyConservation() error {
	sums := make(map[ResourceID]Amount, len(l.TotalMinted)+len(l.TotalBurned)+2)
	needsCanonical := false
	for _, acc := range l.Accounts {
		for r, bal := range acc {
			if bal == 0 {
				continue
			}
			next, err := SafeAdd(sums[r], bal)
			if err != nil {
				needsCanonical = true
				break
			}
			sums[r] = next
		}
		if needsCanonical {
			break
		}
	}
	if needsCanonical {
		// Fall back to canonical EntityID ordering only if partial sums overflow/underflow in arbitrary map order.
		sums = make(map[ResourceID]Amount, len(l.TotalMinted)+2)
		entityIDs := make([]EntityID, 0, len(l.Accounts))
		for id := range l.Accounts {
			entityIDs = append(entityIDs, id)
		}
		slices.Sort(entityIDs)
		for _, id := range entityIDs {
			for r, bal := range l.Accounts[id] {
				next, err := SafeAdd(sums[r], bal)
				if err != nil {
					return fmt.Errorf("conservation sum overflow for %s: %w", r, err)
				}
				sums[r] = next
			}
		}
	}
	for r, mintAmt := range l.TotalMinted {
		expected, err := SafeSub(mintAmt, l.TotalBurned[r])
		if err != nil || sums[r] != expected {
			return l.verifyConservationCanonical(sums)
		}
	}
	for r, burnAmt := range l.TotalBurned {
		if _, ok := l.TotalMinted[r]; ok {
			continue
		}
		expected, err := SafeSub(0, burnAmt)
		if err != nil || sums[r] != expected {
			return l.verifyConservationCanonical(sums)
		}
	}
	for r, sumAmt := range sums {
		if _, ok := l.TotalMinted[r]; ok {
			continue
		}
		if _, ok := l.TotalBurned[r]; ok {
			continue
		}
		if sumAmt != 0 {
			return l.verifyConservationCanonical(sums)
		}
	}
	return nil
}

func (l *ResourceLedger) verifyConservationCanonical(sums map[ResourceID]Amount) error {
	seen := make(map[ResourceID]struct{}, len(sums)+len(l.TotalMinted)+len(l.TotalBurned))
	for r := range sums {
		seen[r] = struct{}{}
	}
	for r := range l.TotalMinted {
		seen[r] = struct{}{}
	}
	for r := range l.TotalBurned {
		seen[r] = struct{}{}
	}
	resIDs := make([]ResourceID, 0, len(seen))
	for r := range seen {
		resIDs = append(resIDs, r)
	}
	slices.Sort(resIDs)
	for _, r := range resIDs {
		expected, err := SafeSub(l.TotalMinted[r], l.TotalBurned[r])
		if err != nil {
			return fmt.Errorf("conservation expected overflow for %s: %w", r, err)
		}
		if sums[r] != expected {
			return fmt.Errorf("conservation violated for %s: sum=%d expected=%d (minted=%d burned=%d)",
				r, sums[r], expected, l.TotalMinted[r], l.TotalBurned[r])
		}
	}
	return nil
}

// RecentEntries returns the ledger's bounded recent entries in chronological order.
func (l *ResourceLedger) RecentEntries() []LedgerEntry {
	if l == nil || len(l.Recent) == 0 {
		return nil
	}
	if !l.recentWrapped || l.recentHead <= 0 || l.recentHead >= len(l.Recent) {
		return l.Recent
	}
	out := make([]LedgerEntry, 0, len(l.Recent))
	out = append(out, l.Recent[l.recentHead:]...)
	out = append(out, l.Recent[:l.recentHead]...)
	return out
}

func (l *ResourceLedger) appendRecent(e LedgerEntry) {
	if l.MaxRecent <= 0 {
		return
	}
	if len(l.Recent) > l.MaxRecent {
		ordered := l.RecentEntries()
		trimmed := make([]LedgerEntry, l.MaxRecent)
		copy(trimmed, ordered[len(ordered)-l.MaxRecent+1:])
		trimmed[l.MaxRecent-1] = e
		l.Recent = trimmed
		l.recentHead = 0
		l.recentWrapped = false
		return
	}
	if len(l.Recent) < l.MaxRecent {
		l.Recent = append(l.Recent, e)
		return
	}
	l.Recent[l.recentHead] = e
	l.recentHead++
	if l.recentHead >= l.MaxRecent {
		l.recentHead = 0
	}
	l.recentWrapped = true
}

type accountJSON struct {
	EntityID EntityID              `json:"entity_id"`
	Balances map[ResourceID]Amount `json:"balances"`
}

type ledgerJSON struct {
	ReserveCurrency ResourceID                  `json:"reserve_currency,omitempty"`
	Defs            map[ResourceID]ResourceDef  `json:"defs"`
	Accounts        []accountJSON               `json:"accounts"`
	TotalMinted     map[ResourceID]Amount       `json:"total_minted"`
	TotalBurned     map[ResourceID]Amount       `json:"total_burned"`
	FXRates         map[ResourceID]float64      `json:"fx_rates"`
	FXFlows         map[ResourceID]*FXFlowState `json:"fx_flows"`
	FXPoolID        EntityID                    `json:"fx_pool_id"`
	FXSpreadRevID   EntityID                    `json:"fx_spread_rev_id"`
	RedenomRoundID  EntityID                    `json:"redenom_round_id"`
	Recent          []LedgerEntry               `json:"recent,omitempty"`
	MaxRecent       int                         `json:"max_recent"`
}

// MarshalJSON encodes ledger accounts in strict ascending EntityID order.
func (l *ResourceLedger) MarshalJSON() ([]byte, error) {
	ids := make([]EntityID, 0, len(l.Accounts))
	for id := range l.Accounts {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	accs := make([]accountJSON, 0, len(ids))
	for _, id := range ids {
		accs = append(accs, accountJSON{EntityID: id, Balances: l.Accounts[id]})
	}
	// Omit reserve_currency when default ("usd" or empty) to preserve byte-exact v1.0.0 snapshots.
	resCcy := l.ReserveCurrency
	if resCcy == ReserveCurrency {
		resCcy = ""
	}
	return json.Marshal(ledgerJSON{
		ReserveCurrency: resCcy,
		Defs:            l.Defs,
		Accounts:        accs,
		TotalMinted:     l.TotalMinted,
		TotalBurned:     l.TotalBurned,
		FXRates:         l.FXRates,
		FXFlows:         l.FXFlows,
		FXPoolID:        l.FXPoolID,
		FXSpreadRevID:   l.FXSpreadRevID,
		RedenomRoundID:  l.RedenomRoundID,
		Recent:          l.RecentEntries(),
		MaxRecent:       l.MaxRecent,
	})
}

// UnmarshalJSON decodes ledger accounts and maps deterministically.
func (l *ResourceLedger) UnmarshalJSON(data []byte) error {
	var raw ledgerJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal resource ledger: %w", err)
	}
	l.ReserveCurrency = raw.ReserveCurrency
	l.Defs = raw.Defs
	if l.Defs == nil {
		l.Defs = make(map[ResourceID]ResourceDef)
	}
	l.Accounts = make(map[EntityID]map[ResourceID]Amount, len(raw.Accounts))
	for _, a := range raw.Accounts {
		bal := a.Balances
		if bal == nil {
			bal = make(map[ResourceID]Amount)
		}
		l.Accounts[a.EntityID] = bal
	}
	l.TotalMinted = raw.TotalMinted
	if l.TotalMinted == nil {
		l.TotalMinted = make(map[ResourceID]Amount)
	}
	l.TotalBurned = raw.TotalBurned
	if l.TotalBurned == nil {
		l.TotalBurned = make(map[ResourceID]Amount)
	}
	l.FXRates = raw.FXRates
	if l.FXRates == nil {
		l.FXRates = make(map[ResourceID]float64)
	}
	l.FXFlows = raw.FXFlows
	if l.FXFlows == nil {
		l.FXFlows = make(map[ResourceID]*FXFlowState)
	}
	l.FXPoolID = raw.FXPoolID
	l.FXSpreadRevID = raw.FXSpreadRevID
	l.RedenomRoundID = raw.RedenomRoundID
	l.Recent = raw.Recent
	l.MaxRecent = raw.MaxRecent
	l.recentHead = 0
	l.recentWrapped = false
	return nil
}

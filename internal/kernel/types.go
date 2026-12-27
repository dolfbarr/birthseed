package kernel

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrAmountOverflow = errors.New("kernel: amount arithmetic overflow")
	ErrDivisionByZero = errors.New("kernel: division by zero")
)

// EntityID uniquely identifies any object in the simulation (person, org, country, city, item, market).
type EntityID uint64

// RelationID uniquely identifies a typed edge in the RelationGraph.
type RelationID uint64

// ContractID uniquely identifies a recurring settlement contract.
type ContractID uint64

// ResourceID identifies a fungible resource or currency (e.g., "usd", "eur", "energy").
type ResourceID string

// StatID identifies a data-driven numeric attribute (e.g., "core:stat:health", "modern:stat:inflation").
type StatID string

// Amount is a fixed-point quantity in minor units (100 == 1.00) to avoid floating-point ledger drift.
type Amount int64

// Tick is a monotonic simulation timestamp.
type Tick int64

// EntityKind categorizes entities coarsely while allowing arbitrary tags and typed components.
type EntityKind string

const (
	KindWorld        EntityKind = "world"
	KindBloc         EntityKind = "bloc"
	KindCountry      EntityKind = "country"
	KindCity         EntityKind = "city"
	KindPerson       EntityKind = "person"
	KindFirm         EntityKind = "firm"
	KindBank         EntityKind = "bank"
	KindTreasury     EntityKind = "treasury"
	KindPool         EntityKind = "pool"
	KindMarket       EntityKind = "market"
	KindItem         EntityKind = "item"
	KindProperty     EntityKind = "property"
	KindBusiness     EntityKind = "business"
	KindLoan         EntityKind = "loan"
	KindFamilyOffice EntityKind = "family_office"
)

// TurnCadence defines how many atomic ticks advance on a single player turn.
type TurnCadence int64

const (
	CadenceMonthly   TurnCadence = 1
	CadenceQuarterly TurnCadence = 3
	CadenceYearly    TurnCadence = 12
)

func (c TurnCadence) String() string {
	switch c {
	case CadenceMonthly:
		return "1m"
	case CadenceQuarterly:
		return "3m"
	case CadenceYearly:
		return "12m"
	default:
		return fmt.Sprintf("%dt", int64(c))
	}
}

// ParseCadence parses user input ("1m", "3m", "12m", "monthly", "quarterly", "yearly").
func ParseCadence(s string) (TurnCadence, error) {
	switch s {
	case "1m", "monthly", "month":
		return CadenceMonthly, nil
	case "3m", "quarterly", "quarter":
		return CadenceQuarterly, nil
	case "12m", "yearly", "year":
		return CadenceYearly, nil
	default:
		return 0, fmt.Errorf("invalid cadence %q (expected 1m, 3m, or 12m)", s)
	}
}

// ParseCadenceForCalendar parses both legacy cadences ("1m", "3m", "12m") and generic calendar
// cadences ("<N>t", "unit", "cycle", "quarter", "year"), validating against cal.AllowedCadences when set.
func ParseCadenceForCalendar(s string, cal CalendarDef) (TurnCadence, error) {
	raw := strings.ToLower(strings.TrimSpace(s))
	tpy := cal.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	tpq := cal.TicksPerQuarter
	if tpq <= 0 {
		tpq = max(1, tpy/4)
	}
	var cad TurnCadence
	switch raw {
	case "1m", "monthly", "month", "unit", "cycle":
		cad = 1
	case "3m", "quarterly", "quarter":
		cad = TurnCadence(tpq)
	case "12m", "yearly", "year":
		cad = TurnCadence(tpy)
	default:
		if strings.HasSuffix(raw, "t") && len(raw) > 1 {
			n, err := strconv.ParseInt(raw[:len(raw)-1], 10, 64)
			if err != nil || n <= 0 {
				return 0, fmt.Errorf("invalid cadence %q", s)
			}
			cad = TurnCadence(n)
		} else {
			return 0, fmt.Errorf("invalid cadence %q", s)
		}
	}
	if len(cal.AllowedCadences) > 0 && !slices.Contains(cal.AllowedCadences, int64(cad)) {
		return 0, fmt.Errorf("cadence %q (%dt) not allowed by calendar", s, int64(cad))
	}
	return cad, nil
}

// SafeAdd returns a+b or ErrAmountOverflow if the sum exceeds int64 bounds.
func SafeAdd(a, b Amount) (Amount, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, ErrAmountOverflow
	}
	return a + b, nil
}

// SafeSub returns a-b or ErrAmountOverflow if the difference exceeds int64 bounds.
func SafeSub(a, b Amount) (Amount, error) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, ErrAmountOverflow
	}
	return a - b, nil
}

func absUint64(v int64) uint64 {
	if v >= 0 {
		return uint64(v)
	}
	return uint64(-(v + 1)) + 1 // #nosec G115 -- v < 0 implies -(v+1) >= 0, exact magnitude for MinInt64
}

// MulDiv computes (a * num) / den using exact 128-bit intermediate precision,
// truncating toward zero and returning ErrAmountOverflow or ErrDivisionByZero on error.
func MulDiv(a Amount, num, den int64) (Amount, error) {
	return mulDiv128(a, num, den, false)
}

func mulDiv128(a Amount, num, den int64, roundHalfUp bool) (Amount, error) {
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
	if roundHalfUp && rem >= (ud+1)/2 {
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

// IsZeroDecimalCurrency reports whether r is a zero-decimal currency (JPY, IDR, KRW, VND)
// whose standard presentation omits fractional minor-unit decimals.
func IsZeroDecimalCurrency(r ResourceID) bool {
	switch strings.ToLower(strings.TrimSpace(string(r))) {
	case "jpy", "idr", "krw", "vnd":
		return true
	default:
		return false
	}
}

func isZeroDecimalSymbol(symbol string) bool {
	switch strings.TrimSpace(symbol) {
	case "¥", "₩", "Rp", "₫":
		return true
	default:
		return false
	}
}

// FormatMoneyForCurrency renders a fixed-point minor-unit amount honoring zero-decimal currencies (JPY, IDR, KRW, VND).
func FormatMoneyForCurrency(a Amount, r ResourceID, symbol string) string {
	return formatMoneyWithPrecision(a, symbol, IsZeroDecimalCurrency(r) || isZeroDecimalSymbol(symbol))
}

// FormatMoney renders a fixed-point minor-unit amount as a human-readable string (e.g. "$1,234.50" or "¥1,235").
func FormatMoney(a Amount, symbol string) string {
	return formatMoneyWithPrecision(a, symbol, isZeroDecimalSymbol(symbol))
}

func formatMoneyWithPrecision(a Amount, symbol string, zeroDecimal bool) string {
	neg := a < 0
	ua := absUint64(int64(a))
	var whole, cents uint64
	if zeroDecimal {
		whole = (ua + 50) / 100
		if whole == 0 {
			neg = false
		}
	} else {
		whole = ua / 100
		cents = ua % 100
	}

	s := fmt.Sprintf("%d", whole)
	n := len(s)
	out := make([]byte, 0, n+n/3)
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	prefix := ""
	if neg {
		prefix = "-"
	}
	if zeroDecimal {
		return fmt.Sprintf("%s%s%s", prefix, symbol, string(out))
	}
	return fmt.Sprintf("%s%s%s.%02d", prefix, symbol, string(out), cents)
}

// ParamKind discriminates the typed union stored inside TextRef.Params.
type ParamKind string

const (
	ParamString    ParamKind = "string"
	ParamInt64     ParamKind = "int64"
	ParamFloat64   ParamKind = "float64"
	ParamMoney     ParamKind = "money"
	ParamTextRef   ParamKind = "text_ref"
	ParamEntityRef ParamKind = "entity_ref"
)

// MoneyParam carries a fixed-point Amount and its ResourceID for locale-aware rendering.
type MoneyParam struct {
	Amount   Amount     `json:"amount"`
	Resource ResourceID `json:"resource"`
}

// ParamValue is a strongly typed recursive value avoiding untyped map[string]any float64 coercion.
type ParamValue struct {
	Kind     ParamKind   `json:"kind"`
	Str      string      `json:"str,omitempty"`
	Int      int64       `json:"int,omitempty"`
	Float    float64     `json:"float,omitempty"`
	Money    *MoneyParam `json:"money,omitempty"`
	Ref      *TextRef    `json:"ref,omitempty"`
	EntityID EntityID    `json:"entity_id,omitempty"`
}

func StrParam(s string) ParamValue {
	return ParamValue{Kind: ParamString, Str: s}
}

func IntParam(v int64) ParamValue {
	return ParamValue{Kind: ParamInt64, Int: v}
}

func FloatParam(v float64) ParamValue {
	return ParamValue{Kind: ParamFloat64, Float: v}
}

func MoneyValParam(a Amount, r ResourceID) ParamValue {
	return ParamValue{Kind: ParamMoney, Money: &MoneyParam{Amount: a, Resource: r}}
}

func RefParam(ref TextRef) ParamValue {
	cp := ref
	return ParamValue{Kind: ParamTextRef, Ref: &cp}
}

func EntityParam(id EntityID) ParamValue {
	return ParamValue{Kind: ParamEntityRef, EntityID: id}
}

// TextRef is a language-agnostic localization reference stored in simulation state.
// Human-readable text is rendered strictly at the UI / export boundary via internal/i18n.
type TextRef struct {
	Key    string                `json:"key"`
	Params map[string]ParamValue `json:"params,omitempty"`
}

// NewTextRef creates a TextRef with optional typed parameters.
func NewTextRef(key string, params map[string]ParamValue) TextRef {
	return TextRef{Key: key, Params: params}
}

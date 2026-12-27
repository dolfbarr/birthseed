package kernel

import (
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestPropertyMulDivInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		a := Amount(rapid.Int64().Draw(rt, "a"))
		num := rapid.Int64().Draw(rt, "num")
		den := rapid.Int64().Draw(rt, "den")

		got, err := MulDiv(a, num, den)
		if den == 0 {
			if !errors.Is(err, ErrDivisionByZero) {
				rt.Fatalf("MulDiv(%d, %d, 0) err = %v, want ErrDivisionByZero", a, num, err)
			}
			return
		}
		if a == 0 || num == 0 {
			if err != nil || got != 0 {
				rt.Fatalf("MulDiv(%d, %d, %d) = (%d, %v), want (0, nil)", a, num, den, got, err)
			}
			return
		}

		// Reference exact 128-bit arithmetic truncated toward zero via math/big.
		bigA := big.NewInt(int64(a))
		bigNum := big.NewInt(num)
		bigDen := big.NewInt(den)
		prod := new(big.Int).Mul(bigA, bigNum)
		want := new(big.Int).Quo(prod, bigDen)

		minI64 := big.NewInt(math.MinInt64)
		maxI64 := big.NewInt(math.MaxInt64)
		if want.Cmp(minI64) < 0 || want.Cmp(maxI64) > 0 {
			if !errors.Is(err, ErrAmountOverflow) {
				rt.Fatalf("MulDiv(%d, %d, %d) expected ErrAmountOverflow for %s, got (%d, %v)", a, num, den, want.String(), got, err)
			}
			return
		}
		if err != nil {
			rt.Fatalf("MulDiv(%d, %d, %d) unexpected error: %v (want %s)", a, num, den, err, want.String())
		}
		if int64(got) != want.Int64() {
			rt.Fatalf("MulDiv(%d, %d, %d) = %d, want %d", a, num, den, got, want.Int64())
		}

		// Identity invariant when num == den (and den != 0).
		if num == den && got != a {
			rt.Fatalf("MulDiv(%d, %d, %d) = %d, want identity %d", a, num, den, got, a)
		}
	})
}

func TestPropertyMulDivRoundHalfUpInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		a := Amount(rapid.Int64Range(-1_000_000_000_000, 1_000_000_000_000).Draw(rt, "a"))
		num := rapid.Int64Range(-1_000_000, 1_000_000).Draw(rt, "num")
		den := rapid.Int64Range(-1_000_000, 1_000_000).Draw(rt, "den")

		got, err := mulDivRoundHalfUp(a, num, den)
		if den == 0 {
			if !errors.Is(err, ErrDivisionByZero) {
				rt.Fatalf("mulDivRoundHalfUp(%d, %d, 0) err = %v, want ErrDivisionByZero", a, num, err)
			}
			return
		}
		if a == 0 || num == 0 {
			if err != nil || got != 0 {
				rt.Fatalf("mulDivRoundHalfUp(%d, %d, %d) = (%d, %v), want (0, nil)", a, num, den, got, err)
			}
			return
		}
		if err != nil {
			rt.Fatalf("mulDivRoundHalfUp(%d, %d, %d) unexpected error: %v", a, num, den, err)
		}

		// Verify exactness against math/big half-up away-from-zero rounding.
		neg := (a < 0) != (num < 0)
		if den < 0 {
			neg = !neg
		}
		absA := new(big.Int).Abs(big.NewInt(int64(a)))
		absN := new(big.Int).Abs(big.NewInt(num))
		absD := new(big.Int).Abs(big.NewInt(den))
		prod := new(big.Int).Mul(absA, absN)
		q, rem := new(big.Int).QuoRem(prod, absD, new(big.Int))
		// Half-up: rem >= ceil(absD/2) <=> 2*rem >= absD.
		twoRem := new(big.Int).Lsh(rem, 1)
		if twoRem.Cmp(absD) >= 0 {
			q.Add(q, big.NewInt(1))
		}
		if neg {
			q.Neg(q)
		}
		if int64(got) != q.Int64() {
			rt.Fatalf("mulDivRoundHalfUp(%d, %d, %d) = %d, want %d", a, num, den, got, q.Int64())
		}
	})
}

func TestPropertyLedgerDoubleEntryConservation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		defs := []ResourceDef{
			{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
			{ID: "eur", Name: "EUR", Symbol: "€", Kind: "currency", BaseFX: 0.92},
			{ID: "jpy", Name: "JPY", Symbol: "¥", Kind: "currency", BaseFX: 150.0},
		}
		const (
			fxPoolID       EntityID = 9001
			fxSpreadRevID  EntityID = 9002
			redenomRoundID EntityID = 9003
		)
		ledger := NewResourceLedger(defs, fxPoolID, fxSpreadRevID, redenomRoundID)
		accounts := []EntityID{1, 2, 3, 4, 5}
		ccys := []ResourceID{"usd", "eur", "jpy"}

		steps := rapid.IntRange(1, 40).Draw(rt, "steps")
		for step := 0; step < steps; step++ {
			op := rapid.IntRange(0, 3).Draw(rt, "op")
			ccy := ccys[rapid.IntRange(0, len(ccys)-1).Draw(rt, "ccy")]
			amt := Amount(rapid.Int64Range(1, 50_000_000).Draw(rt, "amt"))
			tick := Tick(step)

			switch op {
			case 0: // Mint
				to := accounts[rapid.IntRange(0, len(accounts)-1).Draw(rt, "to")]
				if err := ledger.Mint(tick, to, ccy, amt, "prop_mint"); err != nil {
					rt.Fatalf("step %d Mint: %v", step, err)
				}
			case 1: // Burn (allow overdraft randomly)
				from := accounts[rapid.IntRange(0, len(accounts)-1).Draw(rt, "from")]
				allowOD := rapid.Bool().Draw(rt, "allowOD")
				_ = ledger.Burn(tick, from, ccy, amt, "prop_burn", allowOD)
			case 2: // Transfer
				from := accounts[rapid.IntRange(0, len(accounts)-1).Draw(rt, "from")]
				to := accounts[rapid.IntRange(0, len(accounts)-1).Draw(rt, "to")]
				allowOD := rapid.Bool().Draw(rt, "allowOD")
				_ = ledger.Transfer(tick, from, to, ccy, amt, "prop_xfer", allowOD)
			case 3: // SwapFX
				actor := accounts[rapid.IntRange(0, len(accounts)-1).Draw(rt, "actor")]
				toCcy := ccys[rapid.IntRange(0, len(ccys)-1).Draw(rt, "toCcy")]
				if toCcy != ccy && ledger.Balance(actor, ccy) >= amt {
					_, _ = ledger.SwapFX(tick, actor, ccy, toCcy, amt, 10_000_000_00)
				}
			}

			if err := ledger.VerifyConservation(); err != nil {
				rt.Fatalf("conservation violated after step %d (op=%d): %v", step, op, err)
			}
		}

		// Independent balance-sum cross-check against TotalMinted - TotalBurned.
		for _, ccy := range ccys {
			var sum Amount
			for _, acct := range ledger.Accounts {
				sum += acct[ccy]
			}
			want := ledger.TotalMinted[ccy] - ledger.TotalBurned[ccy]
			if sum != want {
				rt.Fatalf("currency %s net sum %d != minted(%d) - burned(%d) = %d",
					ccy, sum, ledger.TotalMinted[ccy], ledger.TotalBurned[ccy], want)
			}
		}
	})
}

func TestPropertyFormatMoneyInvariants(t *testing.T) {
	t.Parallel()

	zeroDecSyms := map[string]bool{"¥": true, "₩": true, "Rp": true, "₫": true}

	rapid.Check(t, func(rt *rapid.T) {
		a := Amount(rapid.Int64().Draw(rt, "amount"))
		sym := rapid.SampledFrom([]string{"$", "€", "£", "¥", "₩", "Rp", "₫", "₽", "CHF ", ""}).Draw(rt, "symbol")

		out := FormatMoney(a, sym)
		if out == "" {
			rt.Fatalf("FormatMoney(%d, %q) returned empty string", a, sym)
		}
		if strings.Contains(out, "NaN") || strings.Contains(out, "Inf") {
			rt.Fatalf("FormatMoney(%d, %q) emitted non-finite token: %q", a, sym, out)
		}

		wantAbs := new(big.Int).Abs(big.NewInt(int64(a)))
		isZeroDec := zeroDecSyms[strings.TrimSpace(sym)]

		// Sign preservation (zero-decimal currencies suppress "-0" when rounded magnitude is 0).
		hasMinus := strings.HasPrefix(out, "-")
		if isZeroDec {
			wantWhole := new(big.Int).Add(wantAbs, big.NewInt(50))
			wantWhole.Div(wantWhole, big.NewInt(100))
			wantNeg := a < 0 && wantWhole.Sign() > 0
			if hasMinus != wantNeg {
				rt.Fatalf("FormatMoney(%d, %q) = %q sign mismatch (want neg=%v)", a, sym, out, wantNeg)
			}
			rest := strings.TrimPrefix(out, "-")
			if !strings.HasPrefix(rest, sym) {
				rt.Fatalf("FormatMoney(%d, %q) = %q missing symbol prefix %q", a, sym, out, sym)
			}
			numPart := strings.TrimPrefix(rest, sym)
			if strings.ContainsRune(numPart, '.') {
				rt.Fatalf("FormatMoney(%d, %q) = %q unexpected decimal point for zero-decimal currency", a, sym, out)
			}
			digits := strings.ReplaceAll(numPart, ",", "")
			parsed, ok := new(big.Int).SetString(digits, 10)
			if !ok {
				rt.Fatalf("FormatMoney(%d, %q) = %q unparseable digits %q", a, sym, out, digits)
			}
			if parsed.Cmp(wantWhole) != 0 {
				rt.Fatalf("FormatMoney(%d, %q) = %q parsed whole %s != %s", a, sym, out, parsed.String(), wantWhole.String())
			}
			return
		}

		if (a < 0) != hasMinus {
			rt.Fatalf("FormatMoney(%d, %q) = %q sign mismatch (want neg=%v)", a, sym, out, a < 0)
		}
		rest := out
		if hasMinus {
			rest = strings.TrimPrefix(rest, "-")
		}
		if !strings.HasPrefix(rest, sym) {
			rt.Fatalf("FormatMoney(%d, %q) = %q missing symbol prefix %q", a, sym, out, sym)
		}
		numPart := strings.TrimPrefix(rest, sym)

		// Exact .dd decimal format.
		dotIdx := strings.LastIndexByte(numPart, '.')
		if dotIdx < 1 || len(numPart)-dotIdx-1 != 2 {
			rt.Fatalf("FormatMoney(%d, %q) = %q invalid decimal format in %q", a, sym, out, numPart)
		}

		// Round-trip magnitude verification (works even for math.MinInt64).
		digits := strings.ReplaceAll(numPart[:dotIdx], ",", "") + numPart[dotIdx+1:]
		parsed, ok := new(big.Int).SetString(digits, 10)
		if !ok {
			rt.Fatalf("FormatMoney(%d, %q) = %q unparseable digits %q", a, sym, out, digits)
		}
		if parsed.Cmp(wantAbs) != 0 {
			rt.Fatalf("FormatMoney(%d, %q) = %q parsed magnitude %s != %s", a, sym, out, parsed.String(), wantAbs.String())
		}
	})
}

func TestPropertyRNGDeterminismAndSplitSeparation(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		seed := rapid.Uint64().Draw(rt, "seed")
		n := rapid.IntRange(1, 1_000_000).Draw(rt, "n")

		r1 := NewRNGFromSeed(seed)
		r2 := NewRNGFromSeed(seed)
		for i := 0; i < 8; i++ {
			u1, u2 := r1.Uint64(), r2.Uint64()
			if u1 != u2 {
				rt.Fatalf("seed %d Uint64 step %d diverged: %d vs %d", seed, i, u1, u2)
			}
			v1, v2 := r1.IntN(n), r2.IntN(n)
			if v1 != v2 || v1 < 0 || v1 >= n {
				rt.Fatalf("seed %d IntN(%d) invalid/diverged: %d vs %d", seed, n, v1, v2)
			}
			f1, f2 := r1.Float64(), r2.Float64()
			if f1 != f2 || math.IsNaN(f1) || f1 < 0 || f1 >= 1 {
				rt.Fatalf("seed %d Float64 invalid/diverged: %v vs %v", seed, f1, f2)
			}
		}

		// SplitRNG determinism and stream separation across distinct tags/entities/ticks.
		tagA := rapid.StringMatching(`[a-z_]{1,12}`).Draw(rt, "tagA")
		tagB := rapid.StringMatching(`[a-z_]{1,12}`).Draw(rt, "tagB")
		entA := EntityID(rapid.Uint64Range(1, 10_000).Draw(rt, "entA"))
		entB := EntityID(rapid.Uint64Range(1, 10_000).Draw(rt, "entB"))
		tickA := Tick(rapid.Int64Range(0, 2000).Draw(rt, "tickA"))
		tickB := Tick(rapid.Int64Range(0, 2000).Draw(rt, "tickB"))

		s1 := SplitRNG(seed, tagA, entA, tickA)
		s1Repeat := SplitRNG(seed, tagA, entA, tickA)
		a1, a2 := s1.Uint64(), s1.Uint64()
		r1a, r2a := s1Repeat.Uint64(), s1Repeat.Uint64()
		if a1 != r1a || a2 != r2a {
			rt.Fatalf("SplitRNG not deterministic for (%d, %q, %d, %d)", seed, tagA, entA, tickA)
		}

		if tagA != tagB || entA != entB || tickA != tickB {
			s2 := SplitRNG(seed, tagB, entB, tickB)
			b1, b2 := s2.Uint64(), s2.Uint64()
			if a1 == b1 && a2 == b2 {
				rt.Fatalf("SplitRNG stream collision between (%q,%d,%d) and (%q,%d,%d)",
					tagA, entA, tickA, tagB, entB, tickB)
			}
		}
	})
}

func TestPropertyClampInvariants(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		lo := rapid.Float64Range(-1e6, 1e6).Draw(rt, "lo")
		span := rapid.Float64Range(0, 1e6).Draw(rt, "span")
		hi := lo + span
		v := rapid.Float64().Draw(rt, "v")

		c := Clamp(v, lo, hi)
		if math.IsNaN(c) || c < lo || c > hi {
			rt.Fatalf("Clamp(%v, %v, %v) = %v out of bounds", v, lo, hi, c)
		}
		if Clamp(c, lo, hi) != c {
			rt.Fatalf("Clamp not idempotent on %v", c)
		}
		if Clamp(math.NaN(), lo, hi) != lo || Clamp(math.Inf(1), lo, hi) != lo || Clamp(math.Inf(-1), lo, hi) != lo {
			rt.Fatalf("Clamp non-finite fallback failed for [%v, %v]", lo, hi)
		}

		ilo := rapid.IntRange(-10_000, 10_000).Draw(rt, "ilo")
		ihi := ilo + rapid.IntRange(0, 10_000).Draw(rt, "ispan")
		iv := rapid.IntRange(-50_000, 50_000).Draw(rt, "iv")
		ic := ClampInt(iv, ilo, ihi)
		if ic < ilo || ic > ihi || ClampInt(ic, ilo, ihi) != ic {
			rt.Fatalf("ClampInt(%d, %d, %d) = %d invalid", iv, ilo, ihi, ic)
		}
	})
}

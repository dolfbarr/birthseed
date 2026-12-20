package kernel_test

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/kernel"
)

func TestV200KernelReserveCurrencyAndCalendarGeneralization(t *testing.T) {
	t.Parallel()

	// 1. Default USD reserve currency omits reserve_currency from JSON (byte-identical v1.0.0 snapshots).
	lUSD := kernel.NewResourceLedger([]kernel.ResourceDef{
		{ID: "usd", Name: "USD", Symbol: "$", Kind: "currency", BaseFX: 1.0},
		{ID: "eur", Name: "EUR", Symbol: "€", Kind: "currency", BaseFX: 0.92},
	}, 1, 2, 3)
	if lUSD.Reserve() != kernel.ReserveCurrency {
		t.Fatalf("expected default reserve usd, got %s", lUSD.Reserve())
	}
	rawUSD, err := json.Marshal(lUSD)
	if err != nil {
		t.Fatalf("marshal usd ledger: %v", err)
	}
	if strings.Contains(string(rawUSD), `"reserve_currency"`) {
		t.Fatalf("expected default usd ledger JSON to omit reserve_currency for v1.0.0 parity, got %s", string(rawUSD))
	}

	// 2. Non-USD reserve currency ("credits") serializes, round-trips, and converts accurately.
	ws := kernel.NewWorldState(42, kernel.CalendarDef{
		StartYear:       2240,
		TicksPerYear:    10,
		UnitName:        "cycle",
		TicksPerQuarter: 2,
		DefaultCadence:  2,
		EraSuffix:       " GSC",
		AllowedCadences: []int64{1, 2, 5, 10},
	}, []kernel.ResourceDef{
		{ID: "credits", Name: "Sol Credits", Symbol: "¤", Kind: "currency", BaseFX: 1.0},
		{ID: "scrip", Name: "Belt Scrip", Symbol: "฿", Kind: "currency", BaseFX: 4.0},
	}, 1, 2, 3)
	ws.Ledger.SetReserveCurrency("credits")
	if ws.ReserveCurrency() != "credits" {
		t.Fatalf("expected reserve currency credits, got %s", ws.ReserveCurrency())
	}
	var nilWS *kernel.WorldState
	if nilWS.ReserveCurrency() != kernel.ReserveCurrency {
		t.Fatalf("expected nil WorldState.ReserveCurrency to default to usd")
	}
	conv, err := ws.Ledger.ConvertToReserve("scrip", 400_000)
	if err != nil || conv != 100_000 {
		t.Fatalf("expected 400_000 scrip @ 4.0 -> 100_000 credits, got %d err=%v", conv, err)
	}
	rawCred, err := json.Marshal(ws.Ledger)
	if err != nil {
		t.Fatalf("marshal credits ledger: %v", err)
	}
	if !strings.Contains(string(rawCred), `"reserve_currency":"credits"`) {
		t.Fatalf("expected custom reserve_currency in JSON, got %s", string(rawCred))
	}
	var decoded kernel.ResourceLedger
	if err := json.Unmarshal(rawCred, &decoded); err != nil {
		t.Fatalf("unmarshal credits ledger: %v", err)
	}
	if decoded.Reserve() != "credits" {
		t.Fatalf("expected round-tripped reserve credits, got %s", decoded.Reserve())
	}

	// 3. Calendar helpers, FormatLang era prefix/suffix/sub-unit names & ParseCadenceForCalendar.
	if ws.Clock.TicksPerYearInt() != 10 || ws.Clock.TicksPerYearFloat() != 10.0 || ws.Clock.TicksPerQuarterInt() != 2 {
		t.Fatalf("unexpected clock helpers: tpy=%d tpq=%d", ws.Clock.TicksPerYearInt(), ws.Clock.TicksPerQuarterInt())
	}
	if got := ws.Clock.FormatLang(2, "en"); got != "2240 cycle 3 GSC" {
		t.Fatalf("unexpected sci-fi FormatLang: %q", got)
	}
	namedClock := kernel.NewClock(kernel.CalendarDef{
		StartYear:    1920,
		TicksPerYear: 4,
		EraPrefix:    "AD ",
		SubUnitNames: []string{"Spring", "Summer", "Autumn", "Winter"},
	})
	if got := namedClock.FormatLang(1, "en"); got != "AD 1920 Summer" {
		t.Fatalf("unexpected named sub-unit FormatLang: %q", got)
	}
	if namedClock.TicksPerQuarterInt() != 1 {
		t.Fatalf("expected default quarter=1 for 4-tick year, got %d", namedClock.TicksPerQuarterInt())
	}
	if c, err := kernel.ParseCadenceForCalendar("5t", ws.Clock.Calendar); err != nil || c != 5 {
		t.Fatalf("expected 5t -> 5, got %d err=%v", c, err)
	}
	if c, err := kernel.ParseCadenceForCalendar("year", ws.Clock.Calendar); err != nil || c != 10 {
		t.Fatalf("expected year -> 10, got %d err=%v", c, err)
	}
	if c, err := kernel.ParseCadenceForCalendar("quarter", ws.Clock.Calendar); err != nil || c != 2 {
		t.Fatalf("expected quarter -> 2, got %d err=%v", c, err)
	}
	if c, err := kernel.ParseCadenceForCalendar("cycle", ws.Clock.Calendar); err != nil || c != 1 {
		t.Fatalf("expected cycle -> 1, got %d err=%v", c, err)
	}
	if _, err := kernel.ParseCadenceForCalendar("3t", ws.Clock.Calendar); err == nil {
		t.Fatalf("expected 3t rejected by allowed_cadences [1,2,5,10]")
	}
	if _, err := kernel.ParseCadenceForCalendar("bogus", ws.Clock.Calendar); err == nil {
		t.Fatalf("expected bogus cadence rejected")
	}

	// 4. SemVer range constraint matcher.
	cases := []struct {
		ver, c string
		want   bool
		err    bool
	}{
		{"2.0.0", ">=2.0.0 <3.0.0", true, false},
		{"2.5.1", ">=2.0.0, <=2.5.1", true, false},
		{"3.0.0", ">=2.0.0 <3.0.0", false, false},
		{"1.9.9", ">=2.0.0", false, false},
		{"2.0.0", ">2.0.0", false, false},
		{"2.0.1", ">2.0.0", true, false},
		{"2.0.0", "=2.0.0", true, false},
		{"2.0.0", "2.0.0", true, false},
		{"2.0.1", "2.0.0", false, false},
		{"2.0.0", "*", true, false},
		{"2.0.0", "", true, false},
		{"bad", ">=1.0.0", false, true},
		{"2.0.0", ">=bad", false, true},
	}
	for _, tc := range cases {
		got, err := kernel.MatchSemVerConstraint(tc.ver, tc.c)
		if (err != nil) != tc.err {
			t.Fatalf("MatchSemVerConstraint(%q, %q) err=%v wantErr=%v", tc.ver, tc.c, err, tc.err)
		}
		if err == nil && got != tc.want {
			t.Fatalf("MatchSemVerConstraint(%q, %q) = %v want %v", tc.ver, tc.c, got, tc.want)
		}
	}
}

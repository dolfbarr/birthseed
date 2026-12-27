package kernel_test

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestV400ZeroDecimalCurrencyFormatting(t *testing.T) {
	t.Parallel()

	for _, ccy := range []kernel.ResourceID{"jpy", "JPY", "idr", "krw", "vnd"} {
		if !kernel.IsZeroDecimalCurrency(ccy) {
			t.Fatalf("expected IsZeroDecimalCurrency(%q) == true", ccy)
		}
	}
	for _, ccy := range []kernel.ResourceID{"usd", "eur", "gbp", "chf", ""} {
		if kernel.IsZeroDecimalCurrency(ccy) {
			t.Fatalf("expected IsZeroDecimalCurrency(%q) == false", ccy)
		}
	}

	if got := kernel.FormatMoneyForCurrency(123456, "jpy", "¥"); got != "¥1,235" {
		t.Fatalf("FormatMoneyForCurrency(jpy) = %q, want ¥1,235", got)
	}
	if got := kernel.FormatMoneyForCurrency(-123456, "idr", "Rp"); got != "-Rp1,235" {
		t.Fatalf("FormatMoneyForCurrency(idr) = %q, want -Rp1,235", got)
	}
	if got := kernel.FormatMoneyForCurrency(123456, "usd", "$"); got != "$1,234.56" {
		t.Fatalf("FormatMoneyForCurrency(usd) = %q, want $1,234.56", got)
	}
	if got := kernel.FormatMoneyForCurrency(0, "krw", "₩"); got != "₩0" {
		t.Fatalf("FormatMoneyForCurrency(krw zero) = %q, want ₩0", got)
	}
	if got := kernel.FormatMoneyForCurrency(-40, "jpy", "¥"); got != "¥0" {
		t.Fatalf("FormatMoneyForCurrency(jpy small neg) = %q, want ¥0", got)
	}
	if got := kernel.FormatMoney(50000, "₫"); got != "₫500" {
		t.Fatalf("FormatMoney(₫) = %q, want ₫500", got)
	}
	if got := kernel.FormatMoney(50000, "¥"); got != "¥500" {
		t.Fatalf("FormatMoney(¥) = %q, want ¥500", got)
	}
}

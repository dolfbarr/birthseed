package packs

import "testing"

func TestV400Tier03CommercialLicensesAndRedAttributionTokens(t *testing.T) {
	t.Parallel()

	for _, lic := range []string{"OGL v3.0", "CC0 1.0", "Unicode-3.0", "CC BY 4.0 / OGL v3.0"} {
		if !IsApprovedCommercialLicense(lic) {
			t.Fatalf("expected commercial license %q to be approved", lic)
		}
	}
	for _, badLic := range []string{"CC BY-NC 4.0", "CC BY-SA 4.0", "All Rights Reserved", "Proprietary"} {
		if IsApprovedCommercialLicense(badLic) {
			t.Fatalf("expected non-commercial/restricted license %q to be rejected", badLic)
		}
	}

	// All 15 RED banned attribution tokens (10 substring + 5 exact word-boundary).
	redSamples := []struct {
		text string
		want string
	}{
		{"Source: IPU Parline parliamentary database", "parline"},
		{"Derived from IHME estimates", "ihme"},
		{"UNICEF MICS household survey", "mics"},
		{"ACLED conflict dataset", "acled"},
		{"GSDB sanctions index", "gsdb"},
		{"UNU-WIDER WIID inequality", "wiid"},
		{"FAOLEX legal archive", "faolex"},
		{"BankOfEngland millennium dataset", "bankofengland"},
		{"Raw hmd_input mortality file", "hmd_input"},
		{"Raw hfd_input fertility file", "hfd_input"},
		{"Aggregated from IPU records", "ipu"},
		{"Source: IMF WEO", "imf"},
		{"GBD 2021 estimates", "gbd"},
		{"USAID DHS program", "dhs"},
		{"JST macrohistory database", "jst"},
	}
	for _, tc := range redSamples {
		if got := findBannedAttributionToken(tc.text); got != tc.want {
			t.Fatalf("findBannedAttributionToken(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}

	// Ensure word-boundary tokens do not false-positive on normal English substrings.
	for _, safe := range []string{
		"Simplified World Bank Open Data",
		"Manipulated sample calibration",
		"Equipped with Eurostat & OECD tables",
		"GGDC Maddison Project Database 2023 (CC BY 4.0)",
		"Federal Reserve Economic Data (FRED) Public Domain federal series",
	} {
		if got := findBannedAttributionToken(safe); got != "" {
			t.Fatalf("unexpected banned token %q on safe attribution %q", got, safe)
		}
	}
}

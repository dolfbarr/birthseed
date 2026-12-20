package sim_test

import (
	"errors"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV170Wave3TypedErrorCodesAndZeroContainsL10n(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(17001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     25,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:new_york",
		StartingCashUSD: 500_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Typed ActionBlockedError.Code + Params + PrereqKey rendering in EN & RU.
	typedErr := &sim.ActionBlockedError{
		Code:   sim.ErrCodeSanctionsAssetFrozen,
		Status: wire.ActionStatusBlocked,
	}
	if !errors.Is(typedErr, sim.ErrInvalidCommand) {
		t.Fatalf("expected ActionBlockedError to unwrap to ErrInvalidCommand")
	}
	if !strings.Contains(typedErr.Error(), string(sim.ErrCodeSanctionsAssetFrozen)) {
		t.Fatalf("expected Error() to include Code when Detail empty, got %q", typedErr.Error())
	}
	enTyped := eng.FormatCommandError("en", typedErr)
	ruTyped := eng.FormatCommandError("ru", typedErr)
	if enTyped == "" || ruTyped == "" || enTyped == ruTyped {
		t.Fatalf("expected distinct localized EN/RU for typed error code, en=%q ru=%q", enTyped, ruTyped)
	}

	prereqKeyErr := &sim.ActionBlockedError{
		Status:    wire.ActionStatusPrereq,
		PrereqKey: "modern.prereq.degree",
	}
	enPK := eng.FormatCommandError("en", prereqKeyErr)
	ruPK := eng.FormatCommandError("ru", prereqKeyErr)
	if !strings.Contains(enPK, "Degree") || !strings.Contains(ruPK, "Диплом") {
		t.Fatalf("expected PrereqKey localized output, en=%q ru=%q", enPK, ruPK)
	}

	emptyBlocked := &sim.ActionBlockedError{Status: wire.ActionStatusBlocked}
	if eng.FormatCommandError("en", emptyBlocked) == "" || eng.FormatCommandError("ru", emptyBlocked) == "" {
		t.Fatalf("expected non-empty fallback for empty ActionBlockedError")
	}
	if emptyBlocked.Error() != sim.ErrInvalidCommand.Error() {
		t.Fatalf("unexpected empty ActionBlockedError.Error(): %q", emptyBlocked.Error())
	}

	// 2. NeedCash structured errors across item & action categories.
	needCashDetails := []string{
		"insufficient funds for item \"workstation_pro\"",
		"insufficient funds for gift_support",
		"insufficient funds for down payment",
		"insufficient funds for tuition",
		"insufficient funds for franchise network launch",
		"insufficient funds for business seed capital",
		"insufficient funds for relocation",
		"insufficient funds for biotech",
		"insufficient funds for lobbying",
		"insufficient funds for offshore deposit",
		"insufficient funds for legal defense",
		"insufficient funds for dating_boost",
		"insufficient funds for date_night",
		"insufficient funds for shared_trip",
		"insufficient cash for prenatal prep",
		"insufficient cash for fertility preservation",
		"insufficient cash for ivf cycle",
		"insufficient cash for surrogacy",
		"insufficient cash for adoption",
		"insufficient funds for cohabit",
		"insufficient funds for underwater mortgage payoff",
		"insufficient funds for underwater auto loan payoff",
		"insufficient funds for housing deposit",
		"insufficient funds for property repair",
		"insufficient funds for property renovation",
		"insufficient funds for refinance closing fee",
		"insufficient funds to repay credit line",
		"insufficient funds for auto loan down payment",
		"insufficient funds for civic candidacy",
		"insufficient funds for civil service",
		"insufficient funds for civic media blitz",
		"insufficient funds for civic town hall",
		"insufficient funds for civic patronage",
		"generic cash deficit",
	}
	for _, det := range needCashDetails {
		bErr := &sim.ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: 250_000,
			RequiredCcy:   kernel.ReserveCurrency,
			Detail:        det,
		}
		en := eng.FormatCommandError("en", bErr)
		ru := eng.FormatCommandError("ru", bErr)
		if en == "" || ru == "" || en == ru || !strings.Contains(en, "$") || !strings.Contains(ru, "$") {
			t.Fatalf("needCash localization mismatch for %q: en=%q ru=%q", det, en, ru)
		}
	}

	// 3. Previously unmapped v1.4.0 & v1.5.0 domain codes now resolve cleanly in EN & RU.
	v14v15Codes := []string{
		"fo_exists", "fo_min_net_worth", "fo_min_seed", "no_family_office",
		"fo_fundraise_cooldown", "fo_mfo_prereq", "fo_lp_cap_reached",
		"fo_insufficient_gp_liquidity", "fo_insufficient_cash",
		"requires_raw_land", "already_developing", "sanctions_asset_frozen", "insufficient_permit_fee",
		"heloc_ineligible_actor", "heloc_credit_low", "heloc_property_ineligible", "heloc_cltv_capped",
		"tlh_not_underwater", "tlh_wash_sale_same",
		"remittance_not_family", "remittance_sanctions_embargo",
		"reunification_not_family", "already_in_country", "already_sponsored",
		"reunification_requires_citizen", "reunification_status_ineligible",
		"reunification_net_worth_low", "reunification_parent_age_65",
		"reunification_sanctions_embargo", "reunification_income_floor",
		"child_not_minor", "no_heritage_lang",
		"sanctions_license_cooldown", "no_frozen_assets", "sanctions_license_prereq",
		"pi_cooldown", "corp_esp_cooldown", "press_leak_cooldown", "blackmail_cooldown",
		"nda_cooldown", "counter_intel_cooldown", "max_covert_ops_reached",
		"secret_not_found", "secret_not_active", "secret_not_confirmed",
		"secret_not_leverage", "secret_not_own", "op_not_found",
	}
	for _, code := range v14v15Codes {
		en := eng.FormatCommandErrorText("en", code)
		ru := eng.FormatCommandErrorText("ru", code)
		if en == "" || en == code || ru == "" || strings.HasPrefix(ru, "Действие сейчас недоступно:") {
			t.Fatalf("expected mapped EN/RU for %q, got en=%q ru=%q", code, en, ru)
		}
	}
}

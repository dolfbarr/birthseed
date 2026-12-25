package sim

import (
	"strings"

	"birthseed/internal/kernel"
)

// LegacyClassifyWorldNewsEntry classifies pre-v2.1.2 ChronicleEntry records that lacked an explicit
// WorldNews boolean flag, preserving exact historical world-news vs personal-chronicle separation.
func LegacyClassifyWorldNewsEntry(entry kernel.ChronicleEntry) bool {
	if entry.WorldNews {
		return true
	}
	switch entry.Text.Key {
	case "modern.chron.biotech_therapy",
		"modern.chron.equity_trade",
		"modern.chron.bond_bought",
		"modern.chron.bond_sold",
		"modern.chron.bond_matured",
		"modern.chron.cd_opened",
		"modern.chron.cd_matured",
		"modern.chron.cd_redeemed_early",
		"modern.chron.offshore_yield",
		"modern.chron.angel_invested",
		"modern.chron.angel_exit_win",
		"modern.chron.angel_writeoff",
		"modern.chron.lp_committed",
		"modern.chron.lp_call_paid",
		"modern.chron.lp_call_shortfall",
		"modern.chron.lp_matured",
		"modern.chron.world_inflation_hit",
		"modern.chron.world_boom_hit",
		"modern.chron.world_recession_hit",
		"modern.chron.world_tech_tailwind",
		"modern.chron.world_tech_disrupt",
		"modern.chron.lobby_success",
		"modern.chron.lobby_failed":
		return false
	case "modern.chron.firm_bankrupt":
		return entry.Category != "business"
	case "modern.chron.election",
		"modern.chron.capital_controls",
		"modern.chron.policy_rate",
		"modern.chron.redenom",
		"modern.chron.tech_wave_phase",
		"modern.chron.country_promoted",
		"modern.chron.macro_shock_started",
		"modern.chron.macro_shock_ended",
		"modern.chron.sovereign_haircut",
		"modern.chron.world_disaster",
		"modern.chron.v2200_coalition_collapsed",
		"modern.chron.sanctions_imposed",
		"modern.chron.sanctions_lifted",
		"modern.chron.trade_pact_signed":
		return true
	}
	if strings.HasPrefix(entry.Text.Key, "modern.chron.civic_") {
		return false
	}
	return kernel.IsWorldNewsChronicle(entry.Category)
}

func (e *Engine) reconcileWorldNewsOnLoad(simVersion string) {
	if e == nil || e.State == nil || len(e.State.Chronicle) == 0 {
		return
	}
	needsLegacyUpcast := simVersion == ""
	if !needsLegacyUpcast {
		if sv, err := kernel.ParseSemVer(simVersion); err == nil {
			if sv.Major < 2 || (sv.Major == 2 && sv.Minor < 1) || (sv.Major == 2 && sv.Minor == 1 && sv.Patch < 2) {
				needsLegacyUpcast = true
			}
		}
	}
	if !needsLegacyUpcast {
		return
	}
	for i := range e.State.Chronicle {
		entry := &e.State.Chronicle[i]
		if !entry.WorldNews && LegacyClassifyWorldNewsEntry(*entry) {
			entry.WorldNews = true
		}
	}
}

package tui

import (
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

// V500TierACommands lists the 10 Tier-A core lifecycle commands added in v5.0.0
// exposed via the TUI Actions Hub (ADR-0010).
func V500TierACommands() []string {
	return []string{
		sim.CmdFileDiscriminationClaim,
		sim.CmdUndergroundStudy,
		sim.CmdSetWorkSchedule,
		sim.CmdManageHealthCoverage,
		sim.CmdSetStudentLoanPlan,
		sim.CmdApplyHukouPoints,
		sim.CmdApplyPublicHousingQueue,
		sim.CmdWithdrawFrozenDeposit,
		sim.CmdRequestSpouseEAD,
		sim.CmdRequestHagueConsent,
	}
}

// FindHubActionByCommand locates the first evaluated Actions Hub row backed by cmdType.
func (m *Model) FindHubActionByCommand(cmdType string) (sim.ActionRowView, bool) {
	if m == nil || m.client() == nil {
		return sim.ActionRowView{}, false
	}
	hub := m.client().QueryActionsHub(m.Lang, m.buildActionHubContext())
	for _, cat := range hub.Categories {
		for _, act := range cat.Actions {
			if act.Kind == sim.ActionKindCommand && act.Command != nil && act.Command.Type == cmdType {
				return act, true
			}
		}
	}
	return sim.ActionRowView{}, false
}

// TriggerV500HubAction executes the Tier-A Actions Hub row for cmdType via standard preview routing.
// Returns true when the command was ready and queued for preview.
func (m *Model) TriggerV500HubAction(cmdType string) bool {
	act, ok := m.FindHubActionByCommand(cmdType)
	if !ok {
		return false
	}
	m.executeHubAction(act)
	return act.Status == wire.ActionStatusReady && m.ActivePreview != nil && m.ActivePreview.CommandType == cmdType
}

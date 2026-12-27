package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

type civicActionRow struct {
	Label       string
	Detail      string
	Eligible    bool
	BlockReason string
	Command     kernel.CommandEnvelope
}

func (m *Model) civicTabRowCount(cv sim.CivicOfficeView) int {
	switch m.CivicTab {
	case 0:
		return len(cv.Ladder)
	case 1:
		return len(cv.CampaignActions) + len(cv.Policies)
	case 2:
		return len(cv.Parties)
	case 3:
		return len(m.buildCivicParliamentLegacyRows(cv))
	default:
		return len(cv.Ladder)
	}
}

func (m *Model) buildCivicParliamentLegacyRows(cv sim.CivicOfficeView) []civicActionRow {
	var rows []civicActionRow
	addCmd := func(label, detail string, cmd kernel.CommandEnvelope) {
		prev := m.client().Preview(m.Lang, cmd)
		rows = append(rows, civicActionRow{
			Label:       label,
			Detail:      detail,
			Eligible:    prev.Valid,
			BlockReason: prev.ErrorText,
			Command:     cmd,
		})
	}

	// 1. 3-Stage Legislation controls.
	if cv.ActiveBill == nil || cv.ActiveBill.Stage == "passed" || cv.ActiveBill.Stage == "overridden" || cv.ActiveBill.Stage == "failed" {
		rawDraft, _ := sim.MarshalPayload(sim.DraftLegislationPayload{PolicyID: "education_funding"})
		addCmd(
			m.tr("ui.civic.v2200_draft_edu"),
			m.tr("ui.civic.v2200_draft_edu_sub"),
			kernel.CommandEnvelope{Type: sim.CmdDraftLegislation, Payload: rawDraft},
		)
		rawJud, _ := sim.MarshalPayload(sim.DraftLegislationPayload{PolicyID: "judicial_reform"})
		addCmd(
			m.tr("ui.civic.v2200_draft_jud"),
			m.tr("ui.civic.v2200_draft_jud_sub"),
			kernel.CommandEnvelope{Type: sim.CmdDraftLegislation, Payload: rawJud},
		)
	} else {
		if cv.ActiveBill.CanAmend {
			rawBip, _ := sim.MarshalPayload(sim.NegotiateAmendmentPayload{Tactic: "bipartisan_compromise"})
			addCmd(
				m.tr("ui.civic.v2200_amend_bip"),
				cv.ActiveBill.PolicyLabel,
				kernel.CommandEnvelope{Type: sim.CmdNegotiateAmendment, Payload: rawBip},
			)
			rawWhip, _ := sim.MarshalPayload(sim.NegotiateAmendmentPayload{Tactic: "party_whip"})
			addCmd(
				m.tr("ui.civic.v2200_amend_whip"),
				cv.ActiveBill.PolicyLabel,
				kernel.CommandEnvelope{Type: sim.CmdNegotiateAmendment, Payload: rawWhip},
			)
		}
		if cv.ActiveBill.CanVoteFloor {
			rawFloor, _ := sim.MarshalPayload(sim.NegotiateAmendmentPayload{Tactic: "call_floor_vote", FinalizeVote: true})
			addCmd(
				m.tr("ui.civic.v2200_floor_vote"),
				fmt.Sprintf("%.1f%%", cv.ActiveBill.SupportPct),
				kernel.CommandEnvelope{Type: sim.CmdNegotiateAmendment, Payload: rawFloor},
			)
		}
		if cv.ActiveBill.CanSignVeto {
			rawSign, _ := sim.MarshalPayload(sim.VetoLegislationPayload{Action: "sign"})
			addCmd(
				m.tr("ui.civic.v2200_bill_sign"),
				cv.ActiveBill.PolicyLabel,
				kernel.CommandEnvelope{Type: sim.CmdVetoLegislation, Payload: rawSign},
			)
			rawVeto, _ := sim.MarshalPayload(sim.VetoLegislationPayload{Action: "veto"})
			addCmd(
				m.tr("ui.civic.v2200_bill_veto"),
				cv.ActiveBill.PolicyLabel,
				kernel.CommandEnvelope{Type: sim.CmdVetoLegislation, Payload: rawVeto},
			)
		}
		if cv.ActiveBill.CanOverride {
			rawOvr, _ := sim.MarshalPayload(sim.VetoLegislationPayload{Action: "override_veto"})
			addCmd(
				m.tr("ui.civic.v2200_bill_override"),
				fmt.Sprintf("%.1f%%", cv.ActiveBill.SupportPct),
				kernel.CommandEnvelope{Type: sim.CmdVetoLegislation, Payload: rawOvr},
			)
		}
	}

	// 2. Annual National Budget presets.
	rawBal, _ := sim.MarshalPayload(sim.SetNationalBudgetPayload{
		TaxRatePct: 0.24, HealthcareShare: 0.23, EducationShare: 0.20, WelfareShare: 0.27, DefenseShare: 0.13, InfraShare: 0.17,
	})
	addCmd(
		m.tr("ui.civic.v2200_bud_balanced"),
		m.tr("ui.civic.v2200_bud_balanced_sub"),
		kernel.CommandEnvelope{Type: sim.CmdSetNationalBudget, Payload: rawBal},
	)
	rawGrowth, _ := sim.MarshalPayload(sim.SetNationalBudgetPayload{
		TaxRatePct: 0.19, HealthcareShare: 0.18, EducationShare: 0.20, WelfareShare: 0.20, DefenseShare: 0.16, InfraShare: 0.26,
	})
	addCmd(
		m.tr("ui.civic.v2200_bud_growth"),
		m.tr("ui.civic.v2200_bud_growth_sub"),
		kernel.CommandEnvelope{Type: sim.CmdSetNationalBudget, Payload: rawGrowth},
	)

	// 3. J4 Post-Presidency & Elder Statesperson Loop.
	rawMem, _ := sim.MarshalPayload(sim.PublishPoliticalMemoirPayload{Title: m.tr("modern.civic.default_memoir_title")})
	addCmd(
		m.tr("ui.cmd.publish_political_memoir"),
		m.tr("ui.cmd.publish_political_memoir_sub"),
		kernel.CommandEnvelope{Type: sim.CmdPublishPoliticalMemoir, Payload: rawMem},
	)
	rawFnd, _ := sim.MarshalPayload(sim.EstablishPresidentialFoundationPayload{Focus: "scholarships"})
	addCmd(
		m.tr("ui.cmd.establish_presidential_foundation"),
		m.tr("ui.cmd.establish_presidential_foundation_sub"),
		kernel.CommandEnvelope{Type: sim.CmdEstablishPresidentialFoundation, Payload: rawFnd},
	)
	rawEnv, _ := sim.MarshalPayload(sim.AcceptEnvoyMissionPayload{MissionKind: "scar_mediation"})
	addCmd(
		m.tr("ui.cmd.accept_envoy_mission"),
		m.tr("ui.cmd.accept_envoy_mission_sub"),
		kernel.CommandEnvelope{Type: sim.CmdAcceptEnvoyMission, Payload: rawEnv},
	)
	return rows
}

// OpenCivicModal opens the Civic Office, Parliament, Parties, Budget & Post-Presidency modal.
func (m *Model) OpenCivicModal() {
	m.pauseForModal()
	m.CivicNotice = ""
	m.setPaneOffset("civic_body", 0)
	if m.client() != nil {
		cv := m.client().QueryCivicOffice(m.Lang)
		limit := m.civicTabRowCount(cv) - 1
		m.CivicCursor = kit.ClampInt(m.CivicCursor, 0, max(limit, 0))
	} else {
		m.CivicCursor = 0
	}
	m.openModal("civic")
}

func (m *Model) handleCivicModalKey(key string) (tea.Model, tea.Cmd) {
	cv := m.client().QueryCivicOffice(m.Lang)
	switch key {
	case "esc":
		return m, m.closeModal("civic")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "1":
		m.CivicTab = 0
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "2":
		m.CivicTab = 1
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "3":
		m.CivicTab = 2
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "4":
		m.CivicTab = 3
		m.CivicCursor = 0
		m.CivicNotice = ""
		return m, nil
	case "left", "h":
		if m.CivicTab > 0 {
			m.CivicTab--
			m.CivicCursor = 0
			m.CivicNotice = ""
		}
		return m, nil
	case "right", "l":
		if m.CivicTab < 3 {
			m.CivicTab++
			m.CivicCursor = 0
			m.CivicNotice = ""
		}
		return m, nil
	case "up", "k":
		if m.CivicCursor > 0 {
			m.CivicCursor--
		}
		m.CivicNotice = ""
		return m, nil
	case "down", "j":
		limit := m.civicTabRowCount(cv) - 1
		if m.CivicCursor < limit {
			m.CivicCursor++
		}
		m.CivicNotice = ""
		return m, nil
	case "e":
		var pid string
		if m.CivicTab == 2 && len(cv.Parties) > 0 {
			pid = cv.Parties[kit.ClampInt(m.CivicCursor, 0, len(cv.Parties)-1)].ID
		}
		raw, _ := sim.MarshalPayload(sim.CastElectionVotePayload{PartyID: pid})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCastElectionVote, Payload: raw})
	case "f":
		raw, _ := sim.MarshalPayload(sim.FoundPoliticalPartyPayload{Name: m.tr("modern.civic.default_party_name"), EconAxis: 0.15, InstAxis: 0.65})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdFoundPoliticalParty, Payload: raw})
	case "r":
		raw, _ := sim.MarshalPayload(sim.RecruitPartyCandidatePayload{})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdRecruitPartyCandidate, Payload: raw})
	case "x":
		raw, _ := sim.MarshalPayload(sim.ResignCivicOfficePayload{})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdResignCivicOffice, Payload: raw})
	case "i":
		raw, _ := sim.MarshalPayload(sim.AcceptIllicitCampaignFundsPayload{})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdAcceptIllicitCampaignFunds, Payload: raw})
	case "y":
		raw, _ := sim.MarshalPayload(sim.LobbyPolicyPayload{Target: sim.LobbyTargetTaxRelief})
		m.popModal("civic")
		m.CivicNotice = ""
		return m, m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLobbyPolicy, Payload: raw})
	case "enter":
		switch m.CivicTab {
		case 0:
			if len(cv.Ladder) == 0 {
				return m, nil
			}
			idx := kit.ClampInt(m.CivicCursor, 0, len(cv.Ladder)-1)
			m.popModal("civic")
			m.CivicNotice = ""
			return m, m.queuePreview(cv.Ladder[idx].Command)
		case 1:
			totalOps := len(cv.CampaignActions) + len(cv.Policies)
			if totalOps == 0 {
				return m, nil
			}
			idx := kit.ClampInt(m.CivicCursor, 0, totalOps-1)
			m.popModal("civic")
			m.CivicNotice = ""
			if idx < len(cv.CampaignActions) {
				return m, m.queuePreview(cv.CampaignActions[idx].Command)
			}
			return m, m.queuePreview(cv.Policies[idx-len(cv.CampaignActions)].Command)
		case 2:
			if len(cv.Parties) == 0 {
				return m, nil
			}
			idx := kit.ClampInt(m.CivicCursor, 0, len(cv.Parties)-1)
			m.popModal("civic")
			m.CivicNotice = ""
			return m, m.queuePreview(cv.Parties[idx].PrimaryCommand)
		case 3:
			rows := m.buildCivicParliamentLegacyRows(cv)
			if len(rows) == 0 {
				return m, nil
			}
			idx := kit.ClampInt(m.CivicCursor, 0, len(rows)-1)
			m.popModal("civic")
			m.CivicNotice = ""
			return m, m.queuePreview(rows[idx].Command)
		}
	}
	return m, nil
}

// RenderCivicModal renders the centered Civic Office, Parties, Parliament, Budget & Post-Presidency dialog.
func (m *Model) RenderCivicModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 92
	cv := m.client().QueryCivicOffice(m.Lang)

	fm := kit.ComputeModalFrame(width, height, 114, 76)
	innerW := fm.InnerW

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeaderRule(m.tr("ui.civic.title")+" · "+cv.CountryName, true, innerW, &lines, &hits)

	civicKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey(k); return cmd }
	}
	m.renderModalTabRow([]modalTabSpec{
		{label: "[" + m.tr("ui.civic.tab_ladder") + "]", cb: civicKeyCB("1")},
		{label: "[" + m.tr("ui.civic.tab_policy") + "]", cb: civicKeyCB("2")},
		{label: "[" + m.tr("ui.civic.tab_parties") + "]", cb: civicKeyCB("3")},
		{label: "[" + m.tr("ui.civic.tab_parliament") + "]", cb: civicKeyCB("4")},
	}, m.CivicTab, " ", innerW, &lines, &hits)

	// Country civic & governance overview banner.
	moUnit := kit.PickLang(ru, "mo", "мес.")
	hdrStats := fmt.Sprintf("%s: %s · %s: %.0f · %s: %.0f · %s: %s",
		kit.PickLang(ru, "Regime", "Строй"), cv.CivicTrackText,
		m.tr("ui.civic.v2200_rol"), cv.RuleOfLaw,
		m.tr("ui.civic.v2200_cpi"), cv.CorruptionIndex,
		m.tr("ui.civic.next_election"), cv.NextCycleText)
	lines = append(lines, m.Theme.Badge.Render(FitWidth(hdrStats, innerW)))

	if cv.InOffice {
		perMo := kit.PickLang(ru, "/mo", "/мес.")
		offLine := fmt.Sprintf("%s: %s · %s: %.0f%% · %s: %s%s · %s: %d %s · %s: %.0f",
			m.tr("ui.civic.current_office"), cv.TitleText,
			m.tr("ui.civic.approval"), cv.ApprovalRating,
			kit.PickLang(ru, "Salary", "Оклад"), cv.OfficeSalaryText, perMo,
			kit.PickLang(ru, "Term", "Срок"), cv.TermsRemainingMonths, moUnit,
			kit.PickLang(ru, "Scandal", "Скандал"), cv.ScandalHeat)
		lines = append(lines, m.Theme.Positive.Render(FitWidth(offLine, innerW)))
	} else if cv.PostOffice != nil && cv.PostOffice.Eligible {
		poLine := fmt.Sprintf("%s: %s · %s: %s · %s: %d",
			m.tr("ui.civic.v2200_former_leader"), cv.PostOffice.PeakOfficeText,
			m.tr("ui.civic.v2200_pension"), cv.PostOffice.MonthlyPensionText,
			m.tr("ui.civic.v2200_envoys"), cv.PostOffice.EnvoyMissionsCompleted)
		lines = append(lines, m.Theme.Positive.Render(FitWidth(poLine, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.out_of_office"), innerW)))
	}
	if cv.CampaignActive {
		campLine := fmt.Sprintf("%s: %s (%d %s) · %s: %s · +%d%% · %s: %d",
			m.tr("ui.civic.campaign_active"), cv.CampaignTargetText, cv.CampaignMonthsLeft, moUnit,
			m.tr("ui.civic.war_chest"), cv.CampaignWarChestText, cv.CampaignBoostPct,
			m.tr("ui.civic.v2200_rivals"), len(cv.Rivals))
		lines = append(lines, m.Theme.Warning.Render(FitWidth(campLine, innerW)))
	}
	if cv.TaskforceActive {
		tfLine := fmt.Sprintf("%s (%d %s)", m.tr("modern.civic.policy.anti_corruption_taskforce"), cv.TaskforceMonthsLeft, moUnit)
		lines = append(lines, m.Theme.Positive.Render(FitWidth(tfLine, innerW)))
	}

	var bLines []string
	var bHits []PaneHit
	var rowLines []int
	bodyW := max(innerW-1, 20)
	appendCivicActionRow := func(idx int, label, detail, blockReason string, eligible bool, lblW int) {
		rowLines = append(rowLines, len(bLines))
		prefix := "  "
		st := m.Theme.Value
		if !eligible {
			st = m.Theme.Muted
		}
		if idx == m.CivicCursor {
			prefix = "> "
			st = m.Theme.Selected
		}
		tail := detail
		if !eligible && blockReason != "" {
			tail = blockReason
		}
		line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(label, lblW, m.Theme.ASCII), lblW), tail)
		bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
		idxCopy := idx
		bHits = append(bHits, PaneHit{
			LineIdx: len(bLines) - 1, X1: 0, X2: max(bodyW-1, 0),
			Target: func(mod *Model) tea.Cmd {
				mod.CivicCursor = idxCopy
				_, cmd := mod.handleCivicModalKey("enter")
				return cmd
			},
		})
	}

	switch m.CivicTab {
	case 0:
		m.CivicCursor = kit.ClampInt(m.CivicCursor, 0, max(len(cv.Ladder)-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.ladder_section"), innerW, m.Theme.ASCII)))

		titleW := 26
		if compact {
			titleW = 17
		}
		bwLbl := kit.PickLang(ru, "BW", "нагр.")
		yrLbl := kit.PickLang(ru, "y+", "л+")
		perMo := kit.PickLang(ru, "/mo", "/м")
		for i, r := range cv.Ladder {
			rowLines = append(rowLines, len(bLines))
			badge := r.RoleBadge
			if badge == "" {
				badge = m.trParams("ui.tui.rung_short", map[string]kernel.ParamValue{"Rung": kernel.IntParam(int64(r.Rung))})
			}
			badgeCol := padRightCols(badge, 4)
			prefix := "  " + badgeCol + " "
			st := m.Theme.Value
			if r.Current || r.Targeting {
				prefix = "* " + badgeCol + " "
				st = m.Theme.Positive
			} else if !r.Eligible {
				st = m.Theme.Muted
			}
			if i == m.CivicCursor {
				prefix = "> " + badgeCol + " "
				st = m.Theme.Selected
			}
			tCol := FitWidth(TruncateTail(r.TitleText, titleW, m.Theme.ASCII), titleW)
			tail := fmt.Sprintf("%s %s%s · %d%s · %d %s · %s",
				r.OddsText, r.SalaryText, perMo, r.MinAge, yrLbl, r.BWCost, bwLbl, r.StatusText)
			line := prefix + tCol + " " + tail
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: max(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
		if len(cv.Ladder) > 0 {
			sel := cv.Ladder[kit.ClampInt(m.CivicCursor, 0, len(cv.Ladder)-1)]
			if !sel.Eligible && sel.BlockReason != "" {
				bLines = append(bLines, m.Theme.Warning.Render(FitWidth(sel.BlockReason, bodyW)))
			}
		}

	case 1:
		totalOps := len(cv.CampaignActions) + len(cv.Policies)
		m.CivicCursor = kit.ClampInt(m.CivicCursor, 0, max(totalOps-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.actions_section"), innerW, m.Theme.ASCII)))

		lblW := 34
		if compact {
			lblW = 20
		}
		for i, a := range cv.CampaignActions {
			appendCivicActionRow(i, a.Label, a.Detail, a.BlockReason, a.Eligible, lblW)
		}

		bLines = append(bLines, "", m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.policies_section"), bodyW, m.Theme.ASCII)))
		for j, pol := range cv.Policies {
			idx := len(cv.CampaignActions) + j
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if !pol.Eligible {
				st = m.Theme.Muted
			}
			if idx == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			rungPlus := m.trParams("ui.tui.rung_plus", map[string]kernel.ParamValue{"Rung": kernel.IntParam(int64(pol.MinRung))})
			tail := fmt.Sprintf("[%s · %s]", rungPlus, pol.OddsText)
			if !pol.Eligible && pol.BlockReason != "" {
				tail = fmt.Sprintf("[%s] %s", rungPlus, pol.BlockReason)
			}
			pLblW := 40
			if compact {
				pLblW = 22
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(pol.Label, pLblW, m.Theme.ASCII), pLblW), tail)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := idx
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: max(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}

	case 2:
		m.CivicCursor = kit.ClampInt(m.CivicCursor, 0, max(len(cv.Parties)-1, 0))
		hdrP := fmt.Sprintf("%s · %s: %.2f · %s: %d",
			m.tr("ui.civic.v2200_hdr_parties"),
			m.tr("ui.civic.v2200_coal_diam"), cv.CoalitionDiameter,
			m.tr("ui.civic.v2200_votes_cast"), cv.VotesCast)
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(hdrP, bodyW, m.Theme.ASCII)))
		nameW := 28
		if compact {
			nameW = 18
		}
		seatsLbl := m.tr("ui.civic.v2200_seats")
		for i, pt := range cv.Parties {
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if pt.Banned {
				st = m.Theme.Muted
			} else if pt.IsRuling || pt.InCoalition {
				st = m.Theme.Positive
			}
			if i == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			tag := ""
			if pt.Banned {
				tag = m.tr("ui.civic.v2200_tag_banned")
			} else if pt.IsRuling {
				tag = m.tr("ui.civic.v2200_tag_ruling")
			} else if pt.InCoalition {
				tag = m.tr("ui.civic.v2200_tag_coal")
			}
			line := fmt.Sprintf("%s%s %4.0f%% %s · E:%+.1f I:%+.1f · %.0f%% %s",
				prefix,
				FitWidth(TruncateTail(pt.Name, nameW, m.Theme.ASCII), nameW),
				pt.SeatSharePct, seatsLbl,
				pt.EconAxis, pt.InstAxis, pt.ApprovalPct, tag)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: max(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
		bLines = append(bLines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.v2200_parties_hint"), bodyW)))

	case 3:
		rows := m.buildCivicParliamentLegacyRows(cv)
		m.CivicCursor = kit.ClampInt(m.CivicCursor, 0, max(len(rows)-1, 0))
		hdrS := fmt.Sprintf("%s · %s: %.0f%% (%s)",
			m.tr("ui.civic.v2200_hdr_parliament"),
			m.tr("ui.civic.v2200_debt_gdp"), cv.DebtToGDP*100, cv.SovereignRating)
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(hdrS, bodyW, m.Theme.ASCII)))
		if cv.ActiveBill != nil {
			bLine := fmt.Sprintf("%s: %s · %s · %.1f%%",
				m.tr("ui.civic.v2200_active_bill"), cv.ActiveBill.PolicyLabel, cv.ActiveBill.StageLabel, cv.ActiveBill.SupportPct)
			bLines = append(bLines, m.Theme.Warning.Render(FitWidth(bLine, bodyW)))
		}
		if cv.NationalBudget != nil {
			nb := cv.NationalBudget
			nbLine := fmt.Sprintf("%s: %.0f%% · %s %.0f%% · %s %.0f%% · %s %.0f%% · %s %+.1f%%",
				m.tr("ui.civic.v2200_bud_tax"), nb.TaxRatePct*100,
				m.tr("ui.civic.v2200_bud_hlth"), nb.HealthcareShare*100,
				m.tr("ui.civic.v2200_bud_edu"), nb.EducationShare*100,
				m.tr("ui.civic.v2200_bud_welf"), nb.WelfareShare*100,
				m.tr("ui.civic.v2200_bud_bal"), nb.FiscalBalancePct*100)
			bLines = append(bLines, m.Theme.Badge.Render(FitWidth(nbLine, bodyW)))
		}
		lblW := 42
		if compact {
			lblW = 24
		}
		for i, row := range rows {
			appendCivicActionRow(i, row.Label, row.Detail, row.BlockReason, row.Eligible, lblW)
		}
	}

	paneH := kit.ClampInt(height-len(lines)-5-2*fm.PadV, 4, 15)
	selStart, selEnd := -1, -1
	if m.CivicCursor >= 0 && m.CivicCursor < len(rowLines) {
		selStart, selEnd = rowLines[m.CivicCursor], rowLines[m.CivicCursor]
	}
	pane := m.renderModalScrollBodyRange("civic_body", innerW, paneH, m.CivicTab*10000+m.CivicCursor, selStart, selEnd, bLines, bHits, &lines)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CivicNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CivicNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.hint"), innerW)))
	}

	leftBtns := []modalActionBtn{
		{label: "[" + m.tr("ui.civic.btn_apply") + "]", style: m.Theme.Positive, cb: civicKeyCB("enter")},
	}
	if !compact {
		leftBtns = append(leftBtns, modalActionBtn{label: m.tr("ui.civic.v2200_btn_vote"), style: m.Theme.Badge, cb: civicKeyCB("e")})
	}
	leftBtns = append(leftBtns, modalActionBtn{label: m.tr("ui.civic.v2200_btn_lobby"), style: m.Theme.Badge, cb: civicKeyCB("y")})
	illSt := m.Theme.Locked
	if cv.CanAcceptIllicit {
		illSt = m.Theme.Warning
	}
	leftBtns = append(leftBtns, modalActionBtn{label: "[" + m.tr("ui.civic.btn_illicit") + "]", style: illSt, cb: civicKeyCB("i")})
	resSt := m.Theme.Locked
	if cv.InOffice || cv.CampaignActive {
		resSt = m.Theme.Warning
	}
	leftBtns = append(leftBtns, modalActionBtn{label: "[" + m.tr("ui.civic.btn_resign") + "]", style: resSt, cb: civicKeyCB("x")})

	m.renderModalActionRowWithRight(
		leftBtns, " ",
		modalActionBtn{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: civicKeyCB("esc")},
		innerW, &lines, &hits,
	)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

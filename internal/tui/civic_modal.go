package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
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
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(limit, 0))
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
			pid = cv.Parties[clampInt(m.CivicCursor, 0, len(cv.Parties)-1)].ID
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
			idx := clampInt(m.CivicCursor, 0, len(cv.Ladder)-1)
			m.popModal("civic")
			m.CivicNotice = ""
			return m, m.queuePreview(cv.Ladder[idx].Command)
		case 1:
			totalOps := len(cv.CampaignActions) + len(cv.Policies)
			if totalOps == 0 {
				return m, nil
			}
			idx := clampInt(m.CivicCursor, 0, totalOps-1)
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
			idx := clampInt(m.CivicCursor, 0, len(cv.Parties)-1)
			m.popModal("civic")
			m.CivicNotice = ""
			return m, m.queuePreview(cv.Parties[idx].PrimaryCommand)
		case 3:
			rows := m.buildCivicParliamentLegacyRows(cv)
			if len(rows) == 0 {
				return m, nil
			}
			idx := clampInt(m.CivicCursor, 0, len(rows)-1)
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

	boxW := minInt(width-4, 114)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 42)

	minBtn := m.tr("ui.dock.minimize_btn")
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 20)
	title := TruncateTail(m.tr("ui.civic.title")+" · "+cv.CountryName, titleMax, m.Theme.ASCII)

	var hits []crimeHitSpec
	lines := []string{
		m.Theme.JoinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.RuleLine(innerW),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd { mod.MinimizeActiveModal(); return nil },
	})

	tabLabels := []string{
		"[" + m.tr("ui.civic.tab_ladder") + "]",
		"[" + m.tr("ui.civic.tab_policy") + "]",
		"[" + m.tr("ui.civic.tab_parties") + "]",
		"[" + m.tr("ui.civic.tab_parliament") + "]",
	}
	tabKeys := []string{"1", "2", "3", "4"}
	tabY := len(lines)
	var tabParts []string
	tx := 0
	for i, lbl := range tabLabels {
		st := m.Theme.Muted
		if m.CivicTab == i {
			st = m.Theme.Selected
		}
		tabParts = append(tabParts, st.Render(lbl))
		lw := ansi.StringWidth(lbl)
		kCopy := tabKeys[i]
		if tx < innerW {
			hits = append(hits, crimeHitSpec{
				relX: tx, relY: tabY, w: minInt(lw, innerW-tx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey(kCopy); return cmd },
			})
		}
		tx += lw + 1
	}
	lines = append(lines, FitWidth(strings.Join(tabParts, " "), innerW))

	// Country civic & governance overview banner.
	moUnit := pickLang(ru, "mo", "мес.")
	hdrStats := fmt.Sprintf("%s: %s · %s: %.0f · %s: %.0f · %s: %s",
		pickLang(ru, "Regime", "Строй"), cv.CivicTrackText,
		m.tr("ui.civic.v2200_rol"), cv.RuleOfLaw,
		m.tr("ui.civic.v2200_cpi"), cv.CorruptionIndex,
		m.tr("ui.civic.next_election"), cv.NextCycleText)
	lines = append(lines, m.Theme.Badge.Render(FitWidth(hdrStats, innerW)))

	if cv.InOffice {
		perMo := pickLang(ru, "/mo", "/мес.")
		offLine := fmt.Sprintf("%s: %s · %s: %.0f%% · %s: %s%s · %s: %d %s · %s: %.0f",
			m.tr("ui.civic.current_office"), cv.TitleText,
			m.tr("ui.civic.approval"), cv.ApprovalRating,
			pickLang(ru, "Salary", "Оклад"), cv.OfficeSalaryText, perMo,
			pickLang(ru, "Term", "Срок"), cv.TermsRemainingMonths, moUnit,
			pickLang(ru, "Scandal", "Скандал"), cv.ScandalHeat)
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
	bodyW := maxInt(innerW-1, 20)

	switch m.CivicTab {
	case 0:
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(len(cv.Ladder)-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.ladder_section"), innerW, m.Theme.ASCII)))

		titleW := 26
		if compact {
			titleW = 17
		}
		bwLbl := pickLang(ru, "BW", "нагр.")
		yrLbl := pickLang(ru, "y+", "л+")
		perMo := pickLang(ru, "/mo", "/м")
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
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
		if len(cv.Ladder) > 0 {
			sel := cv.Ladder[clampInt(m.CivicCursor, 0, len(cv.Ladder)-1)]
			if !sel.Eligible && sel.BlockReason != "" {
				bLines = append(bLines, m.Theme.Warning.Render(FitWidth(sel.BlockReason, bodyW)))
			}
		}

	case 1:
		totalOps := len(cv.CampaignActions) + len(cv.Policies)
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(totalOps-1, 0))
		bLines = append(bLines, m.Theme.SectionHeader.Render(TruncateTail(m.tr("ui.civic.actions_section"), innerW, m.Theme.ASCII)))

		lblW := 34
		if compact {
			lblW = 20
		}
		for i, a := range cv.CampaignActions {
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if !a.Eligible {
				st = m.Theme.Muted
			}
			if i == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			tail := a.Detail
			if !a.Eligible && a.BlockReason != "" {
				tail = a.BlockReason
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(a.Label, lblW, m.Theme.ASCII), lblW), tail)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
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
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}

	case 2:
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(len(cv.Parties)-1, 0))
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
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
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
		m.CivicCursor = clampInt(m.CivicCursor, 0, maxInt(len(rows)-1, 0))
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
			rowLines = append(rowLines, len(bLines))
			prefix := "  "
			st := m.Theme.Value
			if !row.Eligible {
				st = m.Theme.Muted
			}
			if i == m.CivicCursor {
				prefix = "> "
				st = m.Theme.Selected
			}
			tail := row.Detail
			if !row.Eligible && row.BlockReason != "" {
				tail = row.BlockReason
			}
			line := fmt.Sprintf("%s%s %s", prefix, FitWidth(TruncateTail(row.Label, lblW, m.Theme.ASCII), lblW), tail)
			bLines = append(bLines, st.Render(FitWidth(line, bodyW)))
			idxCopy := i
			bHits = append(bHits, PaneHit{
				LineIdx: len(bLines) - 1, X1: 0, X2: maxInt(bodyW-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.CivicCursor = idxCopy
					_, cmd := mod.handleCivicModalKey("enter")
					return cmd
				},
			})
		}
	}

	paneH := clampInt(height-len(lines)-5-2*padV, 4, 15)
	reqOff := m.paneOffset("civic_body")
	if m.CivicCursor >= 0 && m.CivicCursor < len(rowLines) {
		rl := rowLines[m.CivicCursor]
		if rl < reqOff {
			reqOff = rl
		} else if rl >= reqOff+paneH {
			reqOff = maxInt(rl+1-paneH, 0)
		}
	}
	paneRendered, relPaneHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "civic_body",
		Width:    innerW,
		Height:   paneH,
		Lines:    bLines,
		Hits:     bHits,
		Offset:   reqOff,
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("civic_body", actOff)

	paneRelY := len(lines)
	lines = append(lines, strings.Split(paneRendered, "\n")...)

	lines = append(lines, m.Theme.RuleLine(innerW))
	if m.CivicNotice != "" {
		lines = append(lines, m.Theme.Warning.Render(FitWidth(m.CivicNotice, innerW)))
	} else {
		lines = append(lines, m.Theme.Muted.Render(FitWidth(m.tr("ui.civic.hint"), innerW)))
	}

	btnY := len(lines)
	var barParts []string
	bx := 0
	addBtn := func(lbl string, st lipgloss.Style, k string) {
		barParts = append(barParts, st.Render(lbl))
		bw := ansi.StringWidth(lbl)
		kCopy := k
		if bx < innerW {
			hits = append(hits, crimeHitSpec{
				relX: bx, relY: btnY, w: minInt(bw, innerW-bx),
				cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey(kCopy); return cmd },
			})
		}
		bx += bw + 1
	}
	addBtn("["+m.tr("ui.civic.btn_apply")+"]", m.Theme.Positive, "enter")
	if !compact {
		addBtn(m.tr("ui.civic.v2200_btn_vote"), m.Theme.Badge, "e")
	}
	addBtn(m.tr("ui.civic.v2200_btn_lobby"), m.Theme.Badge, "y")
	illSt := m.Theme.Locked
	if cv.CanAcceptIllicit {
		illSt = m.Theme.Warning
	}
	addBtn("["+m.tr("ui.civic.btn_illicit")+"]", illSt, "i")
	resSt := m.Theme.Locked
	if cv.InOffice || cv.CampaignActive {
		resSt = m.Theme.Warning
	}
	addBtn("["+m.tr("ui.civic.btn_resign")+"]", resSt, "x")

	btnEsc := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	lines = append(lines, FitWidth(m.Theme.JoinLeftRight(strings.Join(barParts, " "), m.Theme.Muted.Render(btnEsc), innerW), innerW))
	xw := ansi.StringWidth(btnEsc)
	hits = append(hits, crimeHitSpec{
		relX: maxInt(innerW-xw, 0), relY: btnY, w: xw,
		cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleCivicModalKey("esc"); return cmd },
	})

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV
	m.registerPaneHits(startX, startY+paneRelY, relPaneHits)
	m.registerPaneRect("civic_body", startX, startY+paneRelY, startX+innerW-1, startY+paneRelY+paneH-1, maxOff)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

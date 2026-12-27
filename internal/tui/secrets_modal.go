package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// OpenSecretsModal opens the v1.5.0 Secrets, Fog-of-War & Espionage modal (3 tabs).
func (m *Model) OpenSecretsModal() {
	m.pauseForModal()
	m.openModal("secrets")
	m.setPaneOffset("secrets_body", 0)
}

func (m *Model) handleSecretsModalKey(key string) (tea.Model, tea.Cmd) {
	if m.client() == nil {
		m.popModal("secrets")
		return m, nil
	}
	sv := m.client().QuerySecrets(m.Lang)
	switch key {
	case "esc":
		m.popModal("secrets")
		return m, m.maybeResumeAutoPlay()
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "1":
		m.SecretsTab = 0
		m.SecretsCursor = 0
		m.setPaneOffset("secrets_body", 0)
	case "2":
		m.SecretsTab = 1
		m.SecretsCursor = 0
		m.setPaneOffset("secrets_body", 0)
	case "3":
		m.SecretsTab = 2
		m.SecretsCursor = 0
		m.setPaneOffset("secrets_body", 0)
	case "left", "h":
		m.SecretsTab = (m.SecretsTab + 2) % 3
		m.SecretsCursor = 0
		m.setPaneOffset("secrets_body", 0)
	case "right", "l":
		m.SecretsTab = (m.SecretsTab + 1) % 3
		m.SecretsCursor = 0
		m.setPaneOffset("secrets_body", 0)
	case "up":
		if m.SecretsCursor > 0 {
			m.SecretsCursor--
		}
		m.scrollPane("secrets_body", -1, m.maxOffsetForPane("secrets_body"))
	case "down":
		m.SecretsCursor++
		m.scrollPane("secrets_body", 1, m.maxOffsetForPane("secrets_body"))
	case "o":
		if sv.IsSandbox {
			m.SecretsShowSandbox = !m.SecretsShowSandbox
		}
	case "n":
		if m.SecretsTab == 0 && len(sv.OwnSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.OwnSecrets)-1)
			raw, _ := sim.MarshalPayload(sim.NegotiateNDAPayload{
				SecretID:       sv.OwnSecrets[idx].ID,
				PaymentMode:    "monthly_retainer",
				DurationMonths: 24,
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdNegotiateNDA, Payload: raw})
		}
	case "d":
		if m.SecretsTab == 0 && len(sv.OwnSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.OwnSecrets)-1)
			raw, _ := sim.MarshalPayload(sim.CounterIntelPayload{
				Mode:     "shred_evidence",
				SecretID: sv.OwnSecrets[idx].ID,
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCounterIntel, Payload: raw})
		}
	case "c":
		if m.SecretsTab == 0 && len(sv.OwnSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.OwnSecrets)-1)
			raw, _ := sim.MarshalPayload(sim.PreemptiveConfessPayload{SecretID: sv.OwnSecrets[idx].ID})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdPreemptiveConfess, Payload: raw})
		}
	case "b":
		if m.SecretsTab == 1 && len(sv.LeverageSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.LeverageSecrets)-1)
			raw, _ := sim.MarshalPayload(sim.DemandBlackmailPayload{
				SecretID:   sv.LeverageSecrets[idx].ID,
				DemandKind: "cash",
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdDemandBlackmail, Payload: raw})
		}
	case "k":
		if m.SecretsTab == 1 && len(sv.LeverageSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.LeverageSecrets)-1)
			raw, _ := sim.MarshalPayload(sim.LeakToPressPayload{
				SecretID:  sv.LeverageSecrets[idx].ID,
				Anonymous: true,
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdLeakToPress, Payload: raw})
		}
	case "s":
		raw, _ := sim.MarshalPayload(sim.CounterIntelPayload{Mode: "sweep_leaks"})
		m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCounterIntel, Payload: raw})
	case "p":
		var targetID kernel.EntityID
		if m.SecretsTab == 1 && len(sv.LeverageSecrets) > 0 {
			idx := min(m.SecretsCursor, len(sv.LeverageSecrets)-1)
			targetID = sv.LeverageSecrets[idx].SubjectID
		} else if soc := m.cachedSocial(); len(soc.Contacts) > 0 {
			for _, ct := range soc.Contacts {
				if ct.Alive {
					targetID = ct.PersonID
					break
				}
			}
		}
		if targetID != 0 {
			raw, _ := sim.MarshalPayload(sim.HirePIPayload{TargetID: targetID, Tier: 1})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdHirePI, Payload: raw})
		}
	case "e":
		if mk := m.cachedMarkets(); len(mk.Equities) > 0 {
			raw, _ := sim.MarshalPayload(sim.CorporateEspionagePayload{
				MarketID: mk.Equities[0].MarketID,
				Mode:     "insider_tip",
			})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCorporateEspionage, Payload: raw})
		}
	case "x":
		if m.SecretsTab == 2 && len(sv.ActiveOps) > 0 {
			idx := min(m.SecretsCursor, len(sv.ActiveOps)-1)
			raw, _ := sim.MarshalPayload(sim.CancelCovertOpPayload{OpID: sv.ActiveOps[idx].ID})
			m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdCancelCovertOp, Payload: raw})
		}
	}
	return m, nil
}

// RenderSecretsModal renders the 3-tab Secrets, Fog-of-War & Espionage UI-Kit modal.
func (m *Model) RenderSecretsModal(w, h int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(w, h, 98, 76)
	innerW := fm.InnerW
	rule := m.Theme.RuleLine(innerW)

	title := pickLang(ru, "Secrets, Fog-of-War & Espionage", "Тайны, разведка и компромат")
	hdr := joinLeftRightOpt(
		m.Theme.PanelTitle.Render(title),
		m.Theme.Muted.Render(pickLang(ru, "[Tab] Minimize · [Esc] Close", "[Tab] Свернуть · [Esc] Закрыть")),
		innerW,
		m.Theme.ASCII,
	)

	tabLabels := []string{
		pickLang(ru, "[1] Exposure & My Secrets", "[1] Мои тайны и риски"),
		pickLang(ru, "[2] Leverage & Intel", "[2] Компромат и инсайд"),
		pickLang(ru, "[3] Covert Ops", "[3] Операции"),
	}
	var tabParts []string
	for i, lbl := range tabLabels {
		if i == m.SecretsTab {
			tabParts = append(tabParts, m.Theme.Selected.Render(" "+lbl+" "))
		} else {
			tabParts = append(tabParts, m.Theme.Muted.Render(" "+lbl+" "))
		}
	}
	tabsBar := TruncateTail(strings.Join(tabParts, " "), innerW, m.Theme.ASCII)

	sv := m.client().QuerySecrets(m.Lang)
	var lines []string

	// Top summary ribbon
	ciTxt := pickLang(ru, "Inactive", "Неактивен")
	if sv.CounterIntelMonthsLeft > 0 {
		ciTxt = fmt.Sprintf("%d%s", sv.CounterIntelMonthsLeft, pickLang(ru, "m shield", " мес. щит"))
	}
	lines = append(lines,
		RenderWrappedKV(
			pickLang(ru, "Exposure Risk", "Риск утечки"),
			fmt.Sprintf("%s · %s: %s · %s +%d", sv.ExposureRiskText, pickLang(ru, "Counter-Intel", "Контрразведка"), ciTxt, m.tr("ui.tui.bw_unit"), sv.BandwidthUsed),
			innerW-2, m.Theme.Label, m.Theme.Warning,
		)...,
	)
	lines = append(lines, "")

	switch m.SecretsTab {
	case 0:
		if len(sv.OwnSecrets) == 0 {
			lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
				"No concealed personal, financial, or civic vulnerabilities recorded.",
				"Скрытых личных, финансовых или политических уязвимостей нет.")))
		} else {
			if m.SecretsCursor >= len(sv.OwnSecrets) {
				m.SecretsCursor = len(sv.OwnSecrets) - 1
			}
			for i, s := range sv.OwnSecrets {
				prefix := "  "
				st := m.Theme.Value
				if i == m.SecretsCursor {
					prefix = "> "
					st = m.Theme.Selected
				}
				status := pickLang(ru, "Concealed", "Скрыто")
				if s.Exposed {
					status = pickLang(ru, "Exposed", "Раскрыто")
				} else if s.HasActiveNDA {
					status = fmt.Sprintf("%s (%d%s)", pickLang(ru, "NDA", "Неразгл."), s.NDAMonthsLeft, pickLang(ru, "m", "м"))
				}
				row := fmt.Sprintf("%s%s · %s: %s · %s: %s · %s",
					prefix, s.KindLabel,
					pickLang(ru, "Sev", "Тяж"), s.SeverityBand,
					pickLang(ru, "Proof", "Улики"), s.EvidenceBand,
					status,
				)
				lines = append(lines, st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)))
			}
		}
	case 1:
		if len(sv.LeverageSecrets) == 0 {
			lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
				"No confirmed dossiers or suspected leads yet. Press [P] to hire a Private Investigator.",
				"Подтверждённых досье и наводок пока нет. Нажмите [P], чтобы нанять детектива.")))
		} else {
			if m.SecretsCursor >= len(sv.LeverageSecrets) {
				m.SecretsCursor = len(sv.LeverageSecrets) - 1
			}
			for i, s := range sv.LeverageSecrets {
				prefix := "  "
				st := m.Theme.Value
				if i == m.SecretsCursor {
					prefix = "> "
					st = m.Theme.Selected
				}
				tierLbl := pickLang(ru, "Confirmed", "Подтв.")
				if s.IntelTier < 2 {
					tierLbl = pickLang(ru, "Suspected", "Подозр.")
				}
				row := fmt.Sprintf("%s%s — %s [%s · %s]", prefix, s.SubjectName, s.KindLabel, tierLbl, s.SeverityBand)
				lines = append(lines, st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)))
			}
		}
		if len(sv.InsiderTips) > 0 {
			lines = append(lines, "", m.Theme.SectionHeader.Render(pickLang(ru, "Active Insider Tips", "Активные инсайды")))
			for _, tip := range sv.InsiderTips {
				row := fmt.Sprintf("  %s · %s (%+d %s · %d%s)",
					tip.MarketName, tip.DirectionText, tip.MagnitudeBps*int64(tip.Direction), m.tr("ui.tui.bps_unit"), tip.MonthsLeft, pickLang(ru, "m", "м"))
				lines = append(lines, m.Theme.Positive.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)))
			}
		}
	default:
		if len(sv.ActiveOps) == 0 {
			lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
				"No active covert operations. Press [P] PI Probe, [E] Corporate Espionage, or [S] Counter-Intel Sweep.",
				"Активных операций нет. Нажмите [P] Детектив, [E] Корп. разведка или [S] Контрразведка.")))
		} else {
			if m.SecretsCursor >= len(sv.ActiveOps) {
				m.SecretsCursor = len(sv.ActiveOps) - 1
			}
			for i, op := range sv.ActiveOps {
				prefix := "  "
				st := m.Theme.Value
				if i == m.SecretsCursor {
					prefix = "> "
					st = m.Theme.Selected
				}
				row := fmt.Sprintf("%s%s -> %s (%d%s · %d%% / %d%% · +%d %s)",
					prefix, op.OpKindLabel, op.TargetName, op.MonthsLeft, pickLang(ru, "m", "м"),
					op.SuccessPct, op.DetectPct, op.Bandwidth, m.tr("ui.tui.bw_unit"))
				lines = append(lines, st.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)))
			}
		}
		if sv.IsSandbox {
			lines = append(lines, "")
			if m.SecretsShowSandbox {
				lines = append(lines, m.Theme.SectionHeader.Render(pickLang(ru, "[Sandbox Omniscience — Hidden in Play]", "[Песочница — скрыто в обычной игре]")))
				if len(sv.SandboxHidden) == 0 {
					lines = append(lines, m.Theme.Muted.Render(pickLang(ru, "No hidden NPC secrets in world store.", "Скрытых тайн персонажей нет.")))
				}
				for _, hs := range sv.SandboxHidden {
					row := fmt.Sprintf("  [Hidden in Play] %s — %s (Sev %.0f / Proof %.0f)", hs.SubjectName, hs.KindLabel, hs.Severity, hs.EvidenceStrength)
					lines = append(lines, m.Theme.Muted.Render(TruncateTail(row, innerW-2, m.Theme.ASCII)))
				}
			} else {
				lines = append(lines, m.Theme.Muted.Render(pickLang(ru,
					"Sandbox mode: press [O] to inspect hidden world secrets.",
					"Песочница: нажмите [O], чтобы показать скрытые тайны мира.")))
			}
		}
	}

	bodyH := maxInt(fm.MaxBodyH-6, 6)
	bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
		ID:       "secrets_body",
		Width:    innerW,
		Height:   bodyH,
		Lines:    lines,
		Offset:   m.PaneScroll["secrets_body"],
		ShowRail: true,
	}, m.Theme)
	m.setPaneOffset("secrets_body", actOff)

	var footerTxt string
	switch m.SecretsTab {
	case 0:
		footerTxt = pickLang(ru, "[N] NDA · [D] Shred · [C] Confess · [S] Sweep · [1-3] Tabs", "[N] Неразгл. · [D] Зачистка · [C] Признаться · [S] Щит · [1-3] Вкладки")
	case 1:
		footerTxt = pickLang(ru, "[B] Blackmail · [K] Leak · [P] Hire PI · [1-3] Tabs", "[B] Шантаж · [K] Слив · [P] Детектив · [1-3] Вкладки")
	default:
		footerTxt = pickLang(ru, "[P] Hire PI · [E] Corp Espionage · [S] Sweep · [X] Cancel · [1-3] Tabs", "[P] Детектив · [E] Разведка · [S] Щит · [X] Отмена · [1-3] Вкладки")
	}
	footer := m.Theme.Muted.Render(TruncateTail(footerTxt, innerW, m.Theme.ASCII))
	content := strings.Join([]string{hdr, tabsBar, rule, bodyRendered, rule, footer}, "\n")
	placed, startX, startY, _, _ := kit.RenderModalBox(content, fm, w, h, false, m.Theme)
	m.registerPaneRect("secrets_body", startX, startY+3, minInt(startX+innerW-1, w-1), minInt(startY+3+bodyH-1, h-1), maxOff)
	return m.Theme.ClampFrame(placed, w, h)
}

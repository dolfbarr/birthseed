package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

func (m *Model) effectivePackDirs() []string {
	dirs := make([]string, 0, len(m.PackDirs)+1)
	seen := make(map[string]bool)
	for _, d := range m.PackDirs {
		t := strings.TrimSpace(d)
		if t != "" && !seen[t] {
			seen[t] = true
			dirs = append(dirs, t)
		}
	}
	if def := sim.DefaultPacksDir(); def != "" && !seen[def] {
		dirs = append(dirs, def)
	}
	return dirs
}

// OpenPackManagerModal opens the Launch Screen Mod & Locale Pack Manager modal ([P]).
func (m *Model) OpenPackManagerModal() {
	m.Playing = false
	m.PackManagerCursor = 0
	m.PackManagerNotice = ""
	m.PackManagerError = ""
	m.PackManagerItems = sim.DiscoverPacks(m.effectivePackDirs())
	m.PackManagerPending = make(map[string]bool, len(m.PackManagerItems))
	var active []string
	if m.client() != nil {
		active = m.client().ActivePackOrder()
	}
	for _, p := range m.PackManagerItems {
		if p.BuiltIn || slices.Contains(active, p.ID) {
			m.PackManagerPending[p.ID] = true
		}
	}
	m.openModal("pack_manager")
}

func (m *Model) buildPendingPackLoadConfig() sim.PackLoadConfig {
	var selected []string
	for _, p := range m.PackManagerItems {
		if p.BuiltIn {
			continue
		}
		if m.PackManagerPending[p.ID] && p.Valid {
			selected = append(selected, p.ID)
		}
	}
	return sim.PackLoadConfig{
		PackDirs: m.effectivePackDirs(),
		PackIDs:  selected,
	}
}

func (m *Model) handlePackManagerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		m.CloseModal("pack_manager")
		return m, nil
	case "up", "k":
		if m.PackManagerCursor > 0 {
			m.PackManagerCursor--
		}
	case "down", "j":
		if m.PackManagerCursor+1 < len(m.PackManagerItems) {
			m.PackManagerCursor++
		}
	case "space", " ":
		if m.PackManagerCursor >= 0 && m.PackManagerCursor < len(m.PackManagerItems) {
			p := m.PackManagerItems[m.PackManagerCursor]
			if !p.BuiltIn && p.Valid {
				m.PackManagerPending[p.ID] = !m.PackManagerPending[p.ID]
				m.PackManagerNotice = ""
				m.PackManagerError = ""
			}
		}
	case "v":
		cfg := m.buildPendingPackLoadConfig()
		rep, err := sim.RunPackCheck(cfg, sim.PackCheckOptions{})
		if err != nil {
			m.PackManagerError = m.formatPackError(err)
			m.PackManagerNotice = ""
		} else {
			m.PackManagerError = ""
			m.PackManagerNotice = fmt.Sprintf("%s: %s", m.tr("ui.packmgr.validated"), strings.Join(rep.Order, ", "))
		}
	case "enter":
		if m.client() == nil {
			return m, nil
		}
		cfg := m.buildPendingPackLoadConfig()
		cad := m.stateSummary().Cadence
		if cad <= 0 {
			cad = kernel.CadenceQuarterly
		}
		if err := m.client().ReloadWorldWithPacks(cfg, m.Seed, cad); err != nil {
			m.PackManagerError = m.formatPackError(err)
			m.PackManagerNotice = ""
			return m, nil
		}
		m.EnabledPackIDs = slices.Clone(cfg.PackIDs)
		m.viewCache = nil
		m.initRootTimelineBranch()
		m.savePrefs()
		m.CloseModal("pack_manager")
		m.SetToast(m.tr("ui.packmgr.applied"), ToastInfo)
	}
	return m, nil
}

// RenderPackManagerModal renders the Launch Screen Mod/Locale/Scenario Pack Manager modal.
func (m *Model) RenderPackManagerModal(width, height int) string {
	m.clearHits()
	fm := kit.ComputeModalFrame(width, height, 102, 78)
	innerW := fm.InnerW

	var lines []string
	var hits []modalHitSpec
	m.appendModalCloseHeader(m.tr("ui.packmgr.title"), func(mod *Model) tea.Cmd { return mod.closeModal("pack_manager") }, innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	buildBody := func(w int) ([]string, []PaneHit) {
		if len(m.PackManagerItems) == 0 {
			return []string{m.Theme.Muted.Render(ClampLine(m.tr("ui.packmgr.empty"), w))}, nil
		}
		idW := 20
		if w < 78 {
			idW = 15
		}
		b := make([]string, 0, len(m.PackManagerItems))
		hits := make([]PaneHit, 0, len(m.PackManagerItems))
		for i, p := range m.PackManagerItems {
			cur := "  "
			st := m.Theme.Value
			if i == m.PackManagerCursor {
				cur = "> "
				st = m.Theme.Selected
			}
			mark := "[ ]"
			if p.BuiltIn {
				mark = "[" + m.tr("ui.packmgr.builtin") + "]"
			} else if !p.Valid {
				mark = "[!]"
			} else if m.PackManagerPending[p.ID] {
				mark = "[x]"
			}
			kindLbl := m.tr("ui.packmgr.kind." + p.Kind)
			if kindLbl == "" || strings.HasPrefix(kindLbl, "[missing:") || kindLbl == "ui.packmgr.kind."+p.Kind {
				kindLbl = p.Kind
			}
			row := cur + padRightCols(mark, 8) + " " + padRightCols(p.ID, idW) + " " + padRightCols("v"+p.Version, 8) + " " + padRightCols(kindLbl, 9) + " " + p.Name
			idx := i
			hits = append(hits, PaneHit{
				LineIdx: len(b),
				X1:      0,
				X2:      max(w-1, 0),
				Target: func(mod *Model) tea.Cmd {
					mod.PackManagerCursor = idx
					return nil
				},
			})
			b = append(b, st.Render(ClampLine(row, w)))
		}
		return b, hits
	}

	var bottomLines []string
	if m.PackManagerCursor >= 0 && m.PackManagerCursor < len(m.PackManagerItems) {
		sel := m.PackManagerItems[m.PackManagerCursor]
		if !sel.Valid && sel.Error != "" {
			invLbl := m.tr("ui.packmgr.invalid")
			detail := m.formatPackErrorText(sel.Error)
			msg := detail
			if detail != invLbl {
				msg = invLbl + ": " + detail
			}
			bottomLines = append(bottomLines, m.Theme.Negative.Render(ClampLine(msg, innerW)))
		}
	}
	if m.PackManagerError != "" {
		bottomLines = append(bottomLines, m.Theme.Negative.Render(ClampLine(m.PackManagerError, innerW)))
	} else if m.PackManagerNotice != "" {
		bottomLines = append(bottomLines, m.Theme.Positive.Render(ClampLine(m.PackManagerNotice, innerW)))
	}
	bottomLines = append(bottomLines,
		m.Theme.RuleLine(innerW),
		m.Theme.Muted.Render(ClampLine(m.tr("ui.packmgr.hint"), innerW)),
	)

	maxBodyH := max(fm.MaxBodyH-len(lines)-len(bottomLines), 4)
	bodyLines, paneHits := buildBody(innerW)
	if len(bodyLines) > maxBodyH && innerW >= 8 {
		bodyLines, paneHits = buildBody(innerW - 1)
	}
	bodyH := kit.ClampInt(len(bodyLines), 1, maxBodyH)
	selStart, selEnd, cur := -1, -1, 0
	if len(m.PackManagerItems) > 0 {
		cur = kit.ClampInt(m.PackManagerCursor, 0, len(m.PackManagerItems)-1)
		selStart, selEnd = cur, cur
	}
	pane := m.renderModalScrollBodyRange("pack_mgr_body", innerW, bodyH, cur, selStart, selEnd, bodyLines, paneHits, &lines)
	lines = append(lines, bottomLines...)
	return m.placeModalFrame(lines, fm, width, height, false, hits, pane)
}

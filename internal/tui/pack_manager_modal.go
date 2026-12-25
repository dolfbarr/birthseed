package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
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
			m.PackManagerError = err.Error()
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
			m.PackManagerError = err.Error()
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
	innerW := clampInt(width-6, 56, 102)
	innerH := clampInt(height-8, 10, 24)

	var lines []string
	lines = append(lines, m.Theme.PanelTitle.Render(ClampLine(m.tr("ui.packmgr.title"), innerW)))
	lines = append(lines, m.Theme.RuleLine(innerW))

	listStartLine := -1
	var rowStart, rowEnd int
	if len(m.PackManagerItems) == 0 {
		lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.packmgr.empty"), innerW)))
	} else {
		listH := maxInt(innerH-7, 4)
		rowStart = clampInt(m.PackManagerCursor-listH/2, 0, maxInt(len(m.PackManagerItems)-listH, 0))
		rowEnd = minInt(rowStart+listH, len(m.PackManagerItems))
		listStartLine = len(lines)
		for i := rowStart; i < rowEnd; i++ {
			p := m.PackManagerItems[i]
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
			row := cur + padRightCols(mark, 8) + " " + padRightCols(p.ID, 20) + " " + padRightCols("v"+p.Version, 8) + " " + padRightCols(kindLbl, 9) + " " + p.Name
			lines = append(lines, st.Render(ClampLine(row, innerW)))
		}
	}

	if m.PackManagerCursor >= 0 && m.PackManagerCursor < len(m.PackManagerItems) {
		sel := m.PackManagerItems[m.PackManagerCursor]
		if !sel.Valid && sel.Error != "" {
			lines = append(lines, m.Theme.Negative.Render(ClampLine(m.tr("ui.packmgr.invalid")+": "+sel.Error, innerW)))
		}
	}
	if m.PackManagerError != "" {
		lines = append(lines, m.Theme.Negative.Render(ClampLine(m.PackManagerError, innerW)))
	} else if m.PackManagerNotice != "" {
		lines = append(lines, m.Theme.Positive.Render(ClampLine(m.PackManagerNotice, innerW)))
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	lines = append(lines, m.Theme.Muted.Render(ClampLine(m.tr("ui.packmgr.hint"), innerW)))
	boxW := minInt(innerW+6, width)
	box := m.Theme.RenderModalSurface(boxW, 1, 2, false, strings.Join(lines, "\n"))
	boxH := lipgloss.Height(box)
	ox := maxInt((width-lipgloss.Width(box))/2, 0)
	oy := maxInt((height-boxH)/2, 0)
	if listStartLine >= 0 {
		for i := rowStart; i < rowEnd; i++ {
			idx := i
			y := oy + 2 + listStartLine + (i - rowStart)
			m.addHit(ox+2, y, ox+boxW-3, y, func(mod *Model) tea.Cmd {
				mod.PackManagerCursor = idx
				return nil
			})
		}
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

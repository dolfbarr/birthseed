package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/tui/kit"
)

// OpenLiquidationModal opens the [S] Share Liquidation preset & batch Sell-All dialog.
func (m *Model) OpenLiquidationModal(marketID kernel.EntityID) {
	m.pauseForModal()
	m.LiquidationMarketID = marketID
	m.LiquidationCursor = 0
	m.ShowLiquidationModal = true
	m.clearHits()
}

func liquidationOptionCount(lv sim.AssetLiquidationView) int {
	n := len(lv.Presets)
	if lv.AllHoldingsSellableCount > 0 {
		n++
	}
	return n
}

func (m *Model) executeLiquidationChoice(lv sim.AssetLiquidationView, idx int) tea.Cmd {
	ru := m.Lang == "ru"
	if idx < len(lv.Presets) {
		p := lv.Presets[idx]
		if p.Millis <= 0 || lv.MarketID == 0 {
			msg := pickLang(ru, "No sellable shares available under active lockups.", "Нет доступных к продаже акций с учётом ограничений.")
			if lv.LockBadgeText != "" {
				msg = lv.LockBadgeText
			}
			m.SetToast(msg, ToastWarning)
			return nil
		}
		raw, _ := sim.MarshalPayload(sim.SellAssetPayload{
			MarketID: lv.MarketID,
			Millis:   p.Millis,
		})
		m.ShowLiquidationModal = false
		return m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellAsset, Payload: raw})
	}
	if lv.AllHoldingsSellableCount <= 0 {
		m.SetToast(pickLang(ru, "No sellable holdings across your portfolio.", "В портфеле нет доступных к продаже позиций."), ToastWarning)
		return nil
	}
	raw, _ := sim.MarshalPayload(sim.SellAllAssetsPayload{})
	m.ShowLiquidationModal = false
	return m.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSellAllAssets, Payload: raw})
}

func (m *Model) handleLiquidationModalKey(key string) (tea.Model, tea.Cmd) {
	lv := m.Engine.QueryAssetLiquidationOptions(m.Lang, m.LiquidationMarketID)
	total := liquidationOptionCount(lv)
	maxIdx := maxInt(total-1, 0)
	m.LiquidationCursor = clampInt(m.LiquidationCursor, 0, maxIdx)

	switch key {
	case "ctrl+c":
		m.Quitting = true
		return m, tea.Quit
	case "esc", "s":
		return m, m.closeModal("liquidation")
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "l":
		m.ToggleLang()
		return m, nil
	case "v":
		m.CycleIconMode()
		return m, nil
	case "up", "k":
		if m.LiquidationCursor > 0 {
			m.LiquidationCursor--
		}
		return m, nil
	case "down", "j":
		if m.LiquidationCursor < maxIdx {
			m.LiquidationCursor++
		}
		return m, nil
	case "enter":
		if total > 0 {
			return m, m.executeLiquidationChoice(lv, m.LiquidationCursor)
		}
		return m, nil
	case "1", "2", "3", "4", "5":
		idx := int(key[0] - '1')
		if idx >= 0 && idx < total {
			m.LiquidationCursor = idx
			return m, m.executeLiquidationChoice(lv, idx)
		}
	}
	return m, nil
}

// RenderLiquidationModal renders the [S] Share Liquidation preset & Sell-All selector.
func (m *Model) RenderLiquidationModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	fm := kit.ComputeModalFrame(width, height, 84, 72)
	innerW := fm.InnerW

	lv := m.Engine.QueryAssetLiquidationOptions(m.Lang, m.LiquidationMarketID)
	total := liquidationOptionCount(lv)
	m.LiquidationCursor = clampInt(m.LiquidationCursor, 0, maxInt(total-1, 0))

	minBtn := m.tr("ui.dock.minimize_btn")
	closeBtn := pickLang(ru, "[Esc: Cancel]", "[Esc: Отмена]")
	titleMax := maxInt(innerW-ansi.StringWidth(minBtn)-2, 16)
	title := TruncateTail(pickLang(ru, "Sell Shares & Liquidate Portfolio", "Продажа акций и ликвидация портфеля"), titleMax, m.Theme.ASCII)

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

	if lv.AssetName != "" {
		ownedSh := float64(lv.OwnedSharesMillis) / 1000.0
		sellableSh := float64(lv.MaxSellableMillis) / 1000.0
		nameDisp := lv.AssetName
		if lv.Ticker != "" && !strings.Contains(lv.AssetName, "("+lv.Ticker+")") {
			nameDisp += " (" + lv.Ticker + ")"
		}
		hdr := fmt.Sprintf("%s · %s: %.2f · %s: %.2f",
			nameDisp,
			pickLang(ru, "Owned", "Всего"), ownedSh,
			pickLang(ru, "Sellable", "Доступно"), sellableSh)
		lines = append(lines, m.Theme.Badge.Render(FitWidth(hdr, innerW)))
	}
	if lv.LockBadgeText != "" {
		lines = append(lines, RenderRailCard(
			pickLang(ru, "Liquidation Constraint", "Ограничение продажи"),
			[]string{lv.LockBadgeText},
			innerW,
			m.Theme.RailWarning,
			m.Theme.Warning,
			m.Theme.ASCII,
		)...)
	}
	lines = append(lines, m.Theme.SectionHeader.Render(TruncateTail(pickLang(ru, "Select Sale Preset", "Выберите объём продажи"), innerW, m.Theme.ASCII)))

	for i, p := range lv.Presets {
		prefix := "  "
		st := m.Theme.Value
		if i == m.LiquidationCursor {
			prefix = "> "
			st = m.Theme.Selected
		}
		if p.Millis <= 0 {
			st = m.Theme.Locked
		}
		left := fmt.Sprintf("%s[%d] %s", prefix, i+1, p.Label)
		right := p.GrossText
		if p.LockedClamp && p.Millis > 0 {
			right = pickLang(ru, "[Clamped] ", "[Огр.] ") + right
		} else if p.Millis <= 0 {
			right = pickLang(ru, "[Locked]", "[Заблок.]")
		}
		relY := len(lines)
		lines = append(lines, st.Render(FitWidth(joinLeftRightOpt(left, right, innerW, m.Theme.ASCII), innerW)))
		idxCopy := i
		hits = append(hits, crimeHitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.LiquidationCursor = idxCopy
				return mod.executeLiquidationChoice(lv, idxCopy)
			},
		})
	}

	if lv.AllHoldingsSellableCount > 0 {
		sellAllIdx := len(lv.Presets)
		prefix := "  "
		st := m.Theme.Warning
		if m.LiquidationCursor == sellAllIdx {
			prefix = "> "
			st = m.Theme.Selected
		}
		allLbl := fmt.Sprintf("%s[%d] %s (%d)",
			prefix, sellAllIdx+1,
			pickLang(ru, "Sell All Holdings", "Продать весь портфель"),
			lv.AllHoldingsSellableCount)
		allRight := lv.AllHoldingsGrossText
		relY := len(lines)
		lines = append(lines, m.Theme.RuleLine(innerW))
		relY++
		lines = append(lines, st.Render(FitWidth(joinLeftRightOpt(allLbl, allRight, innerW, m.Theme.ASCII), innerW)))
		hits = append(hits, crimeHitSpec{
			relX: 0, relY: relY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.LiquidationCursor = sellAllIdx
				return mod.executeLiquidationChoice(lv, sellAllIdx)
			},
		})
	} else if len(lv.Presets) == 0 {
		lines = append(lines, WrapStyledLines(pickLang(ru, "No holdings currently available to sell.", "Нет акций для продажи."), innerW, m.Theme.Muted)...)
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	footRelY := len(lines)
	confirmBtn := pickLang(ru, "[Enter: Preview Sale]", "[Enter: Предпросмотр]")
	cw := ansi.StringWidth(closeBtn)
	rightTxt := confirmBtn + " " + closeBtn
	rw := ansi.StringWidth(rightTxt)
	footLeft := pickLang(ru, "[1-5: Quick Pick] [Tab: Dock]", "[1-5: Выбор] [Tab: В док]")
	lines = append(lines, joinLeftRightOpt(
		m.Theme.Footer.Render(TruncateTail(footLeft, maxInt(innerW-rw-2, 10), m.Theme.ASCII)),
		m.Theme.Positive.Render(confirmBtn)+" "+m.Theme.Muted.Render(closeBtn),
		innerW,
		m.Theme.ASCII,
	))
	rightX := maxInt(innerW-rw, 0)
	cfW := ansi.StringWidth(confirmBtn)
	hits = append(hits,
		crimeHitSpec{
			relX: rightX, relY: footRelY, w: cfW,
			cb: func(mod *Model) tea.Cmd { _, cmd := mod.handleLiquidationModalKey("enter"); return cmd },
		},
		crimeHitSpec{
			relX: rightX + cfW + 1, relY: footRelY, w: cw,
			cb: func(mod *Model) tea.Cmd { return mod.closeModal("liquidation") },
		},
	)

	placed, startX, startY, _, _ := kit.RenderModalBox(strings.Join(lines, "\n"), fm, width, height, false, m.Theme)
	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return m.Theme.ClampFrame(placed, width, height)
}

package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/kernel"
	"worldline/internal/sim"
	"worldline/internal/sim/wire"
)

// OpenMortgageModal opens the on-demand Home Purchase & Residential Mortgage configurator modal.
func (m *Model) OpenMortgageModal() {
	m.Playing = false
	m.ShowMortgageModal = true
	m.MortPresetCursor = 0
	m.MortIsPrimary = true
	m.MortNotice = ""
	if m.Engine != nil {
		if q := m.Engine.EstimateCityHomeQuote(m.Lang); q != nil {
			m.MortIsPrimary = q.DefaultIsPrimary
			for i, p := range q.Presets {
				if p.Preview.Valid {
					m.MortPresetCursor = i
					break
				}
			}
		}
	}
}

func (m *Model) mortgagePresetCommand(q *sim.HomeMortgageQuoteView, presetIdx int, isPrimary bool) (kernel.CommandEnvelope, wire.ActionPreviewDTO) {
	if q == nil || len(q.Presets) == 0 || m.Engine == nil {
		return kernel.CommandEnvelope{}, wire.ActionPreviewDTO{}
	}
	idx := clampInt(presetIdx, 0, len(q.Presets)-1)
	pr := q.Presets[idx]
	raw, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
		CityID:        q.CityID,
		PurchasePrice: q.PurchasePriceLocal,
		DownPayment:   pr.DownPaymentLocal,
		IsPrimary:     isPrimary,
	})
	env := kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw}
	prev := m.Engine.Preview(m.Lang, env)
	return env, prev
}

func (m *Model) handleMortgageModalKey(key string) (tea.Model, tea.Cmd) {
	quote := m.Engine.EstimateCityHomeQuote(m.Lang)
	if quote == nil || len(quote.Presets) == 0 {
		m.ShowMortgageModal = false
		return m, m.maybeResumeAutoPlay()
	}
	m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowMortgageModal = false
		m.MortNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.MortPresetCursor > 0 {
			m.MortPresetCursor--
			m.MortNotice = ""
		}
		return m, nil
	case "down":
		if m.MortPresetCursor+1 < len(quote.Presets) {
			m.MortPresetCursor++
			m.MortNotice = ""
		}
		return m, nil
	case "t":
		m.MortIsPrimary = !m.MortIsPrimary
		m.MortNotice = ""
		return m, nil
	case "enter":
		env, prev := m.mortgagePresetCommand(quote, m.MortPresetCursor, m.MortIsPrimary)
		if !prev.Valid {
			m.MortNotice = prev.ErrorText
			return m, nil
		}
		m.ShowMortgageModal = false
		m.MortNotice = ""
		m.queuePreview(env)
		return m, nil
	default:
		return m, nil
	}
}

// RenderMortgageModal renders the on-demand residential mortgage configurator (20%/30%/50% presets, Primary/Rental toggle).
func (m *Model) RenderMortgageModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 90
	quote := m.Engine.EstimateCityHomeQuote(m.Lang)
	items := m.Engine.QueryItems(m.Lang)

	boxW := minInt(width-4, 84)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 76)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.mortgage.title")
	if quote != nil && quote.CityName != "" {
		title = fmt.Sprintf("%s (%s)", title, quote.CityName)
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRight(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW),
		m.Theme.Rule.Render(strings.Repeat("─", innerW)),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	if quote == nil || len(quote.Presets) == 0 {
		lines = append(lines,
			"",
			m.Theme.Muted.Render(FitWidth(pickLang(ru, "No residential home quote available right now.", "Предложения по ипотеке сейчас недоступны."), innerW)),
		)
	} else {
		m.MortPresetCursor = clampInt(m.MortPresetCursor, 0, len(quote.Presets)-1)
		perMo := pickLang(ru, "/mo", "/мес.")
		cashTxt := m.formatMoney(items.CashLocal, items.CashCurrency)

		summary1 := fmt.Sprintf("%s: %s · %s: ~%s · %.1f%% %s (%d%s / %d%s)",
			pickLang(ru, "Market Price", "Рыночная цена"), quote.PurchasePriceText,
			pickLang(ru, "Area", "Площадь"), quote.FloorAreaText,
			quote.AnnualRate*100, pickLang(ru, "APR", "год."),
			quote.TermMonths/12, pickLang(ru, "y", " л."),
			quote.TermMonths, pickLang(ru, "m", " м."))
		summary2 := fmt.Sprintf("%s: %s · %s: %.0f (%s 580) · %s: 45%%",
			pickLang(ru, "Your Cash", "Ваши средства"), cashTxt,
			pickLang(ru, "Credit", "Рейтинг"), quote.CreditScore,
			pickLang(ru, "min", "мин."),
			pickLang(ru, "Max DTI", "Макс. DTI"))
		lines = append(lines,
			m.Theme.Value.Render(FitWidth(summary1, innerW)),
			m.Theme.Muted.Render(FitWidth(summary2, innerW)),
		)
		if !compact {
			lines = append(lines, "")
		}
		lines = append(lines, m.Theme.Label.Render(FitWidth(pickLang(ru, "Choose Down Payment:", "Выберите первоначальный взнос:"), innerW)))

		var selPrev wire.ActionPreviewDTO
		for i, pr := range quote.Presets {
			_, prev := m.mortgagePresetCommand(quote, i, m.MortIsPrimary)
			if i == m.MortPresetCursor {
				selPrev = prev
			}
			prefix := "  "
			if i == m.MortPresetCursor {
				prefix = "> "
			}
			left := fmt.Sprintf("%s%d%% %s: %s  ·  %s: %s%s",
				prefix, pr.DownPct,
				pickLang(ru, "down", "взнос"), pr.DownPaymentText,
				pickLang(ru, "Monthly", "Платёж"), pr.MonthlyPaymentText, perMo)
			badge := prev.BadgeText
			badgeW := ansi.StringWidth(badge)
			leftFit := FitWidth(left, maxInt(innerW-badgeW-1, 20))
			var leftStyled string
			if i == m.MortPresetCursor {
				leftStyled = m.Theme.Selected.Render(leftFit)
			} else if prev.Valid {
				leftStyled = m.Theme.Value.Render(leftFit)
			} else {
				leftStyled = m.Theme.Locked.Render(leftFit)
			}
			relY := len(lines)
			lines = append(lines, FitWidth(leftStyled+" "+m.hubBadgeStyle(prev.Status).Render(badge), innerW))
			idxCopy := i
			hits = append(hits, hitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					mod.MortPresetCursor = idxCopy
					mod.MortNotice = ""
					return nil
				},
			})
		}

		if !compact {
			lines = append(lines, "")
		}
		occLabel := m.tr("ui.mortgage.primary")
		occNote := pickLang(ru, "Cuts monthly rent (-75% housing cost)", "Снижает расходы на проживание (-75%)")
		if !quote.DefaultIsPrimary && m.MortIsPrimary {
			occNote = pickLang(ru, "Replaces current ★ Primary (prior home -> Rental)", "Заменит текущее ★ Основное (прошлое -> Аренда)")
		}
		if !m.MortIsPrimary {
			occLabel = m.tr("ui.mortgage.rental")
			occNote = pickLang(ru, "Generates agency-managed rental yield", "Приносит доход от сдачи через агентство")
		}
		occBtn := fmt.Sprintf("[T: %s]", occLabel)
		occRelY := len(lines)
		lines = append(lines, FitWidth(m.Theme.Badge.Render(occBtn)+"  "+m.Theme.Muted.Render(occNote), innerW))
		hits = append(hits, hitSpec{
			relX: 0, relY: occRelY, w: innerW,
			cb: func(mod *Model) tea.Cmd {
				mod.MortIsPrimary = !mod.MortIsPrimary
				mod.MortNotice = ""
				return nil
			},
		})

		lines = append(lines, m.Theme.Rule.Render(strings.Repeat("─", innerW)))

		notice := m.MortNotice
		if notice == "" && !selPrev.Valid {
			notice = selPrev.ErrorText
		}
		if notice != "" {
			lines = append(lines, m.Theme.Warning.Render(FitWidth(notice, innerW)))
		} else {
			lines = append(lines, m.Theme.Positive.Render(FitWidth(
				pickLang(ru, "Underwriting passed — ready for Action Preview.", "Проверка пройдена — можно открыть предпросмотр."), innerW)))
		}

		confirmBtn := m.tr("ui.mortgage.preview_btn")
		cancelBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
		confirmStyle := m.Theme.Positive
		if !selPrev.Valid {
			confirmStyle = m.Theme.Locked
		}
		btnRelY := len(lines)
		lines = append(lines, joinLeftRight(confirmStyle.Render(confirmBtn), m.Theme.Muted.Render(cancelBtn), innerW))
		cw := ansi.StringWidth(confirmBtn)
		hits = append(hits, hitSpec{
			relX: 0, relY: btnRelY, w: cw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMortgageModalKey("enter")
				return cmd
			},
		})
		xw := ansi.StringWidth(cancelBtn)
		hits = append(hits, hitSpec{
			relX: maxInt(innerW-xw, 0), relY: btnRelY, w: xw,
			cb: func(mod *Model) tea.Cmd {
				_, cmd := mod.handleMortgageModalKey("esc")
				return cmd
			},
		})
	}

	modalStyle := m.Theme.ModalBox.Padding(padV, padX).Width(boxW)
	modal := modalStyle.Render(strings.Join(lines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalH := strings.Count(modal, "\n") + 1
	modalW := lipgloss.Width(modal)
	startX := maxInt((width-modalW)/2, 0) + 1 + padX
	startY := maxInt((height-modalH)/2, 0) + 1 + padV

	for _, h := range hits {
		y := startY + h.relY
		x1 := startX + h.relX
		x2 := minInt(x1+h.w-1, width-1)
		m.addHit(x1, y, x2, y, h.cb)
	}
	return ClampFrame(placed, width, height)
}

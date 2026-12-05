package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

// enrolledStudyLabel formats an active university enrollment with Degree · Faculty · Specialization (and optional Minor).
func enrolledStudyLabel(ch sim.CharacterView) string {
	detail := ch.EnrolledDegreeText
	if ch.EnrolledMajorText != "" {
		detail += " · " + ch.EnrolledMajorText
		if ch.EnrolledSpecText != "" {
			detail += " · " + ch.EnrolledSpecText
		}
		if ch.EnrolledMinorText != "" {
			detail += " + " + ch.EnrolledMinorText
		}
	}
	return detail
}

// TurnDelta tracks changes between the previous step and current state.
type TurnDelta struct {
	HasData      bool
	TicksStepped int64
	NetWorthDiff kernel.Amount
	HealthDiff   float64
	StressDiff   float64
	NewEvents    int
}

// RenderLifeView renders View 1 ([1] Life): Character Profile Frame + Focus on the left,
// and the centerpiece Storytelling Life Feed + clickable Opportunities on the right.
func (m *Model) RenderLifeView(hud sim.HUDView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	ch := m.Engine.QueryCharacter(m.Lang)
	desk := m.Engine.QueryDesk(m.Lang, 40)

	ruleChar := "─"
	if m.Theme.ASCII {
		ruleChar = "-"
	}

	occupationText := func() string {
		if ch.AgeYears < 6 {
			return pickLang(ru, "Growing up at home", "Растёт в семье")
		}
		if ch.AgeYears < 18 {
			if ch.SchoolStatus == "not_enrolled" {
				return pickLang(ru, "Out of school (Night School open)", "Вне школы (доступна вечерняя)")
			}
			if ch.SecondaryTrackText != "" {
				return fmt.Sprintf("%s (%s)", ch.SchoolStatusText, ch.SecondaryTrackText)
			}
			return ch.SchoolStatusText
		}
		if ch.Incarcerated {
			return pickLang(ru, "Incarcerated", "В заключении")
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			study := enrolledStudyLabel(ch)
			if ch.Employed {
				return fmt.Sprintf("%s + %s (%s)", ch.RoleName, study, dur)
			}
			return fmt.Sprintf("%s (%s)", study, dur)
		}
		if ch.Employed {
			if ch.RoleBranchText != "" && ch.RoleBranch != modern.BranchCore {
				return fmt.Sprintf("%s · %s (%s)", ch.RoleName, ch.RoleBranchText, ch.RemoteTierText)
			}
			return fmt.Sprintf("%s (%s)", ch.RoleName, ch.RemoteTierText)
		}
		if ch.Retired {
			return pickLang(ru, "Retired", "На пенсии")
		}
		if ch.OwnedBusinessCount > 0 {
			return pickLang(ru, "Business Owner", "Владелец бизнеса")
		}
		if ch.JobSearchActive {
			return pickLang(ru, "Actively Looking for Work", "Активный поиск работы")
		}
		if ch.FinancialHardship {
			return pickLang(ru, "Financial Hardship / Struggling", "Финансовые трудности")
		}
		if ch.FinanciallyIndependent {
			return pickLang(ru, "Financially Independent / Savings", "Финансово независим / На сбережениях")
		}
		return pickLang(ru, "Between Jobs / Not Seeking Work", "Без работы / Не ищет работу")
	}

	focusOptions := func() []kernel.FocusMode {
		if ch.AgeYears < 18 {
			return []kernel.FocusMode{
				kernel.FocusRecover,
				kernel.FocusUpskill,
				kernel.FocusNetwork,
			}
		}
		return []kernel.FocusMode{
			kernel.FocusRecover,
			kernel.FocusUpskill,
			kernel.FocusGrindCareer,
			kernel.FocusNetwork,
			kernel.FocusScoutDeals,
		}
	}

	educationLineText := func() string {
		degText := pickLang(ru, "None", "нет")
		if len(ch.DegreesText) > 0 {
			degText = strings.Join(ch.DegreesText, ", ")
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			return fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Studying", "Учёба"), enrolledStudyLabel(ch), dur)
		}
		if ch.AgeYears < 18 {
			return fmt.Sprintf("%s: %s", pickLang(ru, "School", "Школа"), ch.SchoolStatusText)
		}
		return fmt.Sprintf("%s · %s: %s",
			ch.SchoolStatusText,
			pickLang(ru, "Degrees", "Дипломы"), degText)
	}

	// Build Character Profile + Monthly Budget + Clickable Focus panel.
	type relHit struct {
		relY   int
		action func(*Model) tea.Cmd
	}
	var leftHits []relHit
	buildCharacterPanel := func(innerW, innerH int) []string {
		tight := innerH <= 20
		lines := []string{
			m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.life.about"), innerW)),
			m.Theme.CharName.Render(FitWidth(ch.FullName, innerW)),
			m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s · %s, %s", ch.Nationality, ch.ResidenceCityName, ch.ResidenceCountryName), innerW)),
			m.Theme.Muted.Render(FitWidth(fmt.Sprintf("%s · %s %s", ch.BackgroundText, pickLang(ru, "Born in", "Родом из"), ch.BirthCityName), innerW)),
			m.Theme.Positive.Render(FitWidth(occupationText(), innerW)),
		}
		if ch.EnrolledDegreeText != "" && ch.DegreeMonthsLeft > 0 && ch.EnrolledMajorText != "" {
			dur := sim.FormatHumanDuration(ch.DegreeMonthsLeft, m.Lang)
			lines = append(lines, m.Theme.Value.Render(FitWidth(
				fmt.Sprintf("%s: %s (%s)", pickLang(ru, "Studying", "Учёба"), ch.EnrolledDegreeText, dur), innerW)))
			facLine := ch.EnrolledMajorText
			if ch.EnrolledSpecText != "" {
				facLine += " · " + ch.EnrolledSpecText
			}
			if ch.EnrolledMinorText != "" {
				facLine += " + " + ch.EnrolledMinorText
			}
			lines = append(lines, m.Theme.Badge.Render(FitWidth("  "+facLine, innerW)))
		} else {
			lines = append(lines, m.Theme.Value.Render(FitWidth(educationLineText(), innerW)))
		}
		if ch.ActiveSideHustleText != "" && len(lines)+2 <= innerH {
			if ch.AgeYears < 18 {
				lines = append(lines, m.Theme.Badge.Render(FitWidth(fmt.Sprintf("%s %s", pickLang(ru, "[Youth Work]", "[Подработка]"), ch.ActiveSideHustleText), innerW)))
			} else if !tight {
				lines = append(lines, m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s", pickLang(ru, "Side Hustle", "Подработка"), ch.ActiveSideHustleText), innerW)))
			}
		}
		if ch.TrustFundRevealed && ch.TrustFundLockedUSD > 0 && len(lines)+2 <= innerH {
			trustLabel := pickLang(ru,
				fmt.Sprintf("Trust Fund: %s (Age %d)", m.formatMoney(ch.TrustFundLockedUSD, kernel.ReserveCurrency), ch.TrustFundUnlockAge),
				fmt.Sprintf("Траст-фонд: %s (%d л.)", m.formatMoney(ch.TrustFundLockedUSD, kernel.ReserveCurrency), ch.TrustFundUnlockAge),
			)
			lines = append(lines, m.Theme.Positive.Render(FitWidth(trustLabel, innerW)))
		}
		if len(ch.TraitsText) > 0 {
			traitStr := pickLang(ru, "Traits: ", "Черты: ") + strings.Join(ch.TraitsText, ", ")
			if tight && len(ch.EarnedTraitsText) > 0 {
				traitStr += " · " + strings.Join(ch.EarnedTraitsText, ", ")
			}
			lines = append(lines, m.Theme.Label.Render(FitWidth(traitStr, innerW)))
		}
		if !tight && len(ch.EarnedTraitsText) > 0 {
			lines = append(lines, m.Theme.Badge.Render(FitWidth(pickLang(ru, "Qualities: ", "Качества: ")+strings.Join(ch.EarnedTraitsText, ", "), innerW)))
		}
		if len(ch.RevealedCongenitalText) > 0 {
			lines = append(lines, m.Theme.Badge.Render(FitWidth(pickLang(ru, "Natural: ", "Природа: ")+strings.Join(ch.RevealedCongenitalText, ", "), innerW)))
		}

		// Monthly Budget transparency for adults (Age >= 18).
		if ch.AgeYears >= 18 && len(lines)+6 <= innerH {
			if !tight {
				lines = append(lines, "")
			}
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.life.budget"), innerW)))
			perMo := pickLang(ru, "/mo", "/мес.")
			inc := ch.MonthlyIncomeLocal
			tax := ch.MonthlyTaxLocal
			living := ch.MonthlyRentLocal + ch.MonthlyLivingLocal
			net := inc - tax - living
			lines = append(lines,
				m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: %s%s   %s: -%s",
					pickLang(ru, "Income", "Доход"), m.formatMoney(inc, hud.CashCurrency), perMo,
					pickLang(ru, "Tax", "Налог"), m.formatMoney(tax, hud.CashCurrency)), innerW)),
				m.Theme.Value.Render(FitWidth(fmt.Sprintf("%s: -%s%s (%s: %s)",
					pickLang(ru, "Rent & Food", "Жильё/быт"), m.formatMoney(living, hud.CashCurrency), perMo,
					pickLang(ru, "Rent", "Жильё"), m.formatMoney(ch.MonthlyRentLocal, hud.CashCurrency)), innerW)),
			)
			netStyle := m.Theme.Positive
			netSign := "+"
			if net < 0 {
				netStyle = m.Theme.Negative
				netSign = ""
			}
			lines = append(lines, ClampLine(
				m.Theme.Label.Render(pickLang(ru, "Monthly Net: ", "Итог/мес.: "))+netStyle.Render(netSign+m.formatMoney(net, hud.CashCurrency)),
				innerW,
			))
			lifeLine := ClampLine(
				m.Theme.Label.Render(pickLang(ru, "Lifestyle: ", "Уровень жизни: "))+m.Theme.Badge.Render(fmt.Sprintf("[%s]", ch.LifestyleText)),
				innerW,
			)
			leftHits = append(leftHits, relHit{
				relY: len(lines),
				action: func(mod *Model) tea.Cmd {
					cur := mod.Engine.QueryCharacter(mod.Lang).LifestyleTier
					raw, _ := sim.MarshalPayload(sim.SetLifestylePayload{Tier: nextLifestyle(cur)})
					return mod.queuePreview(kernel.CommandEnvelope{Type: sim.CmdSetLifestyle, Payload: raw})
				},
			})
			lines = append(lines, lifeLine)
		} else if ch.AgeYears < 18 && len(lines)+2 <= innerH {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "Supported by family until age 18.", "На обеспечении семьи до 18 лет."), innerW)))
		}

		// Clickable Focus list with active-focus effect hint.
		if len(lines)+4 <= innerH {
			if !tight {
				lines = append(lines, "")
			}
			lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(m.tr("ui.life.focus"), innerW)))
			for _, f := range focusOptions() {
				if len(lines) >= innerH {
					break
				}
				lbl := m.tr("core.focus." + string(f))
				mark := "  "
				style := m.Theme.Muted
				if m.Engine.State.Focus == f {
					mark = m.Icons.Bullet
					style = m.Theme.Selected
					if hint := focusEffectHint(f, ru); hint != "" {
						lbl += " " + hint
					}
				}
				focusVal := f
				leftHits = append(leftHits, relHit{
					relY: len(lines),
					action: func(mod *Model) tea.Cmd {
						mod.setFocusDirect(focusVal)
						return nil
					},
				})
				lines = append(lines, style.Render(FitWidth(mark+lbl, innerW)))
			}
		}
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	// Build separate World News panel (strictly separated from personal Life Story).
	buildWorldNewsPanel := func(innerW, innerH int) []string {
		lines := []string{m.Theme.PanelTitle.Render(FitWidth(m.Icons.News+m.tr("ui.life.world_news"), innerW))}
		if len(desk.WorldNews) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(pickLang(ru, "No news for your country or holdings yet (all news on [3] World).", "Новостей по вашей стране и активам пока нет (все — во вкладке [3] Мир)."), innerW)))
		} else {
			for _, n := range desk.WorldNews {
				if len(lines) >= innerH {
					break
				}
				dateShort := n.Date
				if idx := strings.Index(dateShort, " "); idx > 0 {
					dateShort = dateShort[:idx]
				}
				lines = append(lines, m.Theme.Muted.Render(FitWidth(dateShort+" · "+n.Text, innerW)))
			}
		}
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	// Build Centerpiece Storytelling Life Feed + Clickable Multi-Choice Opportunities panel.
	type rightHitRect struct {
		relY   int
		xStart int
		xEnd   int
		action func(*Model) tea.Cmd
	}
	var rightHits []rightHitRect
	buildStoryAndOpps := func(innerW, innerH int) []string {
		graphHint := "[" + m.tr("ui.hud.graph_btn") + " · J]"
		var hdr string
		if compact {
			storyTitle := m.tr("ui.life.journal")
			newsBtn := "[" + m.tr("ui.life.world_news") + "]"
			if m.CompactShowNews {
				storyTitle = m.tr("ui.life.world_news")
				newsBtn = "[" + m.tr("ui.life.journal") + "]"
			}
			rightTools := m.Theme.Muted.Render(newsBtn) + " " + m.Theme.Badge.Render(graphHint)
			hdr = joinLeftRight(m.Theme.PanelTitle.Render(storyTitle), rightTools, innerW)
			gw := ansi.StringWidth(graphHint)
			nw := ansi.StringWidth(newsBtn)
			rightHits = append(rightHits,
				rightHitRect{
					relY:   0,
					xStart: maxInt(innerW-gw-nw-1, 0),
					xEnd:   maxInt(innerW-gw-2, 0),
					action: func(mod *Model) tea.Cmd {
						mod.CompactShowNews = !mod.CompactShowNews
						mod.JournalScroll = 0
						return nil
					},
				},
				rightHitRect{
					relY:   0,
					xStart: maxInt(innerW-gw, 0),
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.OpenJournalGraph()
						return nil
					},
				},
			)
		} else {
			hdr = joinLeftRight(
				m.Theme.PanelTitle.Render(m.tr("ui.life.journal")),
				m.Theme.Badge.Render(graphHint),
				innerW,
			)
			rightHits = append(rightHits, rightHitRect{
				relY:   0,
				xStart: 0,
				xEnd:   innerW - 1,
				action: func(mod *Model) tea.Cmd {
					mod.OpenJournalGraph()
					return nil
				},
			})
		}

		// Build unified Opportunities Dock: Minimized Modals first, then non-duplicate active Opportunities.
		minOppIDs := make(map[string]bool, len(m.MinimizedModals))
		for _, mm := range m.MinimizedModals {
			if mm.Kind == MinimizedOpportunity && mm.RefID != "" {
				minOppIDs[mm.RefID] = true
			}
		}
		var dockOpps []sim.OpportunityRow
		for _, o := range desk.Opportunities {
			if !minOppIDs[o.ID] {
				dockOpps = append(dockOpps, o)
			}
		}
		totalDock := len(m.MinimizedModals) + len(dockOpps)

		// Reserve space at bottom for Planned Decision Queue (when non-empty) + Opportunities Dock (auto-hidden when 0 items!).
		queueReserve := 0
		if len(m.DecisionQueue) > 0 {
			queueReserve = minInt(len(m.DecisionQueue), 3) + 2
		}
		oppReserve := 0
		if totalDock > 0 {
			oppReserve = minInt(totalDock+2, 7)
			if compact {
				oppReserve = minInt(totalDock+2, 5)
			}
		}
		if compact && len(m.DecisionQueue) > 0 {
			queueReserve = minInt(len(m.DecisionQueue), 2) + 1
		}
		feedBudget := maxInt(innerH-oppReserve-queueReserve-1, 3)

		lines := []string{ClampLine(hdr, innerW)}
		if desk.LockedByIntr {
			lines = append(lines, m.Theme.Critical.Render(FitWidth(m.tr("ui.interrupt.locked_banner"), maxInt(innerW-2, 16))))
		}

		feedItems := desk.Chronicle
		emptyMsg := pickLang(ru, "Your story begins now — press [Space] to let time flow.", "Ваша история начинается — нажмите [Space], чтобы запустить время.")
		if compact && m.CompactShowNews {
			feedItems = desk.WorldNews
			emptyMsg = pickLang(ru, "No news for your country or holdings yet (all news on [3] World).", "Новостей по вашей стране и активам пока нет (все — во вкладке [3] Мир).")
		}

		// Storytelling Life Feed entries (scrollable via mouse wheel; strictly personal!).
		if len(feedItems) == 0 {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(emptyMsg, innerW)))
		} else {
			maxScroll := maxInt(len(feedItems)-feedBudget, 0)
			m.JournalScroll = clampInt(m.JournalScroll, 0, maxScroll)
			for idx := m.JournalScroll; idx < len(feedItems) && len(lines) < feedBudget+1; idx++ {
				c := feedItems[idx]
				tag := humanCategoryLabel(c.Category, ru)
				toneMark := ""
				style := m.Theme.Value
				switch {
				case c.Tone == "good":
					toneMark = m.Icons.Good
					style = m.Theme.Positive
				case c.Tone == "bad":
					toneMark = m.Icons.Bad
					style = m.Theme.Negative
				case c.Category == "world" || c.Category == "tech":
					style = m.Theme.Badge
				case c.Category == "health":
					style = m.Theme.Warning
				}
				prefix := fmt.Sprintf("%s%s · %s — ", toneMark, c.Date, tag)
				if compact {
					lines = append(lines, style.Render(FitWidth(prefix+c.Text, innerW)))
				} else {
					wrapped := WrapText(prefix+c.Text, innerW)
					for wi, wl := range wrapped {
						if wi >= 2 || len(lines) >= feedBudget+1 {
							break
						}
						if wi > 0 {
							wl = "  " + wl
						}
						lines = append(lines, style.Render(FitWidth(wl, innerW)))
					}
				}
				if !compact && c.Cause != "" && len(lines) < feedBudget+1 {
					lines = append(lines, m.Theme.Muted.Render(FitWidth("   "+c.Cause, innerW)))
				}
			}
		}

		// Pad down to queue/opportunities cleanly so they stay anchored at bottom.
		for len(lines) < innerH-oppReserve-queueReserve {
			lines = append(lines, "")
		}

		// Planned Decision Queue Strip (click any item to remove from queue; 1 action runs automatically per month).
		if len(m.DecisionQueue) > 0 && len(lines) < innerH-oppReserve {
			if !compact {
				lines = append(lines, m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)))
			}
			qTitle := fmt.Sprintf("%s%s (%d) — %s",
				m.Icons.Queue,
				pickLang(ru, "Planned Queue", "Очередь решений"),
				len(m.DecisionQueue),
				pickLang(ru, "click to cancel", "клик — отмена"))
			if len(lines) < innerH-oppReserve {
				lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(qTitle, innerW)))
			}
			maxShow := 3
			if compact {
				maxShow = 2
			}
			for qi := 0; qi < len(m.DecisionQueue) && qi < maxShow && len(lines) < innerH-oppReserve; qi++ {
				qd := m.DecisionQueue[qi]
				lbl := qd.TitleEN
				if ru && qd.TitleRU != "" {
					lbl = qd.TitleRU
				}
				durTxt := sim.FormatHumanDuration(qd.RemainingMonths, m.Lang)
				row := FitWidth(fmt.Sprintf("  %d. %s (%s)  [✕]", qi+1, lbl, durTxt), innerW)
				qID := qd.ID
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.RemoveQueuedDecision(qID)
						return nil
					},
				})
				lines = append(lines, m.Theme.Badge.Render(row))
			}
		}

		// Opportunities & Minimized Decisions Dock (strictly auto-hidden when 0 minimized modals AND 0 active opportunities!).
		if totalDock > 0 {
			if len(lines) < innerH {
				lines = append(lines, m.Theme.Rule.Render(strings.Repeat(ruleChar, innerW)))
			}
			if len(lines) < innerH {
				oppTitle := fmt.Sprintf("%s%s (%d)", m.Icons.Opp, m.tr("ui.life.opps"), totalDock)
				if len(m.MinimizedModals) > 0 {
					oppTitle += fmt.Sprintf(" · [%s: %d]", m.tr("ui.dock.paused_badge"), len(m.MinimizedModals))
				}
				lines = append(lines, m.Theme.PanelTitle.Render(FitWidth(oppTitle, innerW)))
			}
			m.DeskCursor = clampInt(m.DeskCursor, 0, totalDock-1)
			resumeTag := m.tr("ui.dock.resume_hint")
			pausedTag := m.tr("ui.dock.paused_badge")
			for mi, mm := range m.MinimizedModals {
				if len(lines) >= innerH {
					break
				}
				prefix := "  "
				if mi == m.DeskCursor {
					prefix = "> "
				}
				mTitle := mm.TitleEN
				if ru && mm.TitleRU != "" {
					mTitle = mm.TitleRU
				}
				leftPart := fmt.Sprintf("%s[%s] %s", prefix, pausedTag, mTitle)
				row := FitWidth(joinLeftRight(leftPart, resumeTag, innerW), innerW)
				idxCopy := mi
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.DeskCursor = idxCopy
						mod.ReopenMinimizedModal(idxCopy)
						return nil
					},
				})
				if mi == m.DeskCursor {
					lines = append(lines, m.Theme.Selected.Render(row))
				} else {
					lines = append(lines, m.Theme.Warning.Render(row))
				}
			}
			for oi, o := range dockOpps {
				if len(lines) >= innerH {
					break
				}
				dockIdx := len(m.MinimizedModals) + oi
				prefix := "  "
				if dockIdx == m.DeskCursor && !desk.LockedByIntr {
					prefix = "> "
				}
				pin := ""
				if o.Pinned {
					pin = m.Icons.Pin
				}
				tag := o.KindLabel
				if o.CategoryLabel != "" && o.TierLabel != "" {
					tag = o.CategoryLabel + " · " + o.TierLabel
				}
				leftPart := fmt.Sprintf("%s%s[%s] %s", prefix, pin, tag, o.Title)
				rightPart := fmt.Sprintf("%s · %s", o.PriceText, sim.FormatHumanDuration(int(o.ExpiresIn), m.Lang))
				row := FitWidth(joinLeftRight(leftPart, rightPart, innerW), innerW)

				oppID := o.ID
				idxCopy := dockIdx
				rightHits = append(rightHits, rightHitRect{
					relY:   len(lines),
					xStart: 0,
					xEnd:   innerW - 1,
					action: func(mod *Model) tea.Cmd {
						mod.DeskCursor = idxCopy
						if len(mod.Engine.State.PendingInterrupts) > 0 {
							mod.Playing = false
							mod.ShowInterrupt = true
							return nil
						}
						mod.OpenOpportunityModal(oppID)
						return nil
					},
				})
				switch {
				case desk.LockedByIntr:
					lines = append(lines, m.Theme.Locked.Render(row))
				case dockIdx == m.DeskCursor:
					lines = append(lines, m.Theme.Selected.Render(row))
				default:
					lines = append(lines, m.Theme.Value.Render(row))
				}
			}
		}
		if len(lines) > innerH {
			lines = lines[:innerH]
		}
		return lines
	}

	const bodyTopY = 3
	if compact {
		// Compact 80x24: concise 2-line Character Summary strip + Story & Opportunities box!
		summary1 := fmt.Sprintf("%s · %s · %s, %s · %s", ch.FullName, ch.Nationality, ch.ResidenceCityName, ch.ResidenceCountryName, occupationText())
		focusPill := fmt.Sprintf("[%s: %s]", pickLang(ru, "Focus", "Фокус"), hud.FocusText)
		m.addHit(width-ansi.StringWidth(focusPill)-1, bodyTopY+1, width-1, bodyTopY+1, func(mod *Model) tea.Cmd {
			mod.cycleFocus()
			return nil
		})
		budgetTxt := pickLang(ru, "Family support (under 18)", "На обеспечении семьи (до 18)")
		if ch.AgeYears >= 18 {
			net := ch.MonthlyIncomeLocal - ch.MonthlyTaxLocal - ch.MonthlyRentLocal - ch.MonthlyLivingLocal
			budgetTxt = fmt.Sprintf("%s %s · %s -%s · %s %s",
				pickLang(ru, "Income", "Доход"), m.formatMoney(ch.MonthlyIncomeLocal, hud.CashCurrency),
				pickLang(ru, "Living", "Быт"), m.formatMoney(ch.MonthlyRentLocal+ch.MonthlyLivingLocal, hud.CashCurrency),
				pickLang(ru, "Net", "Итог"), m.formatMoney(net, hud.CashCurrency))
		}
		topStrip := ClampLine(m.Theme.CharName.Render(FitWidth(summary1, width)), width) + "\n" +
			joinLeftRight(m.Theme.Muted.Render(budgetTxt), m.Theme.Badge.Render(focusPill), width)

		boxH := maxInt(bodyHeight-4, 6)
		innerW := maxInt(width-4, 24)
		storyLines := buildStoryAndOpps(innerW, boxH)
		for _, rh := range rightHits {
			y := bodyTopY + 3 + rh.relY // 2 strip lines + 1 box top border
			m.addHit(2+rh.xStart, y, minInt(2+rh.xEnd, width-3), y, rh.action)
		}
		storyBox := m.Theme.PanelBox.Width(width - 2).Height(boxH).Render(strings.Join(storyLines, "\n"))
		return topStrip + "\n" + storyBox
	}

	leftW := width * 37 / 100
	if leftW < 36 {
		leftW = 36
	}
	rightW := width - leftW - 1
	if rightW < 42 {
		rightW = 42
		leftW = width - rightW - 1
	}
	innerH := maxInt(bodyHeight-2, 6)

	// Split left column into Character Profile + Focus (top box) and separate World News (bottom box).
	charInnerH := 22
	if ch.AgeYears < 18 {
		charInnerH = 17
	}
	if charInnerH > innerH-5 {
		charInnerH = maxInt(innerH-5, 10)
	}
	newsInnerH := maxInt(bodyHeight-4-charInnerH, 3)

	charLines := buildCharacterPanel(leftW-4, charInnerH)
	newsLines := buildWorldNewsPanel(leftW-4, newsInnerH)
	rightLines := buildStoryAndOpps(rightW-4, innerH)

	for _, lh := range leftHits {
		y := bodyTopY + 1 + lh.relY
		m.addHit(2, y, leftW-3, y, lh.action)
	}
	for _, rh := range rightHits {
		y := bodyTopY + 1 + rh.relY
		m.addHit(leftW+3+rh.xStart, y, minInt(leftW+3+rh.xEnd, width-3), y, rh.action)
	}

	charBox := m.Theme.PanelBox.Width(leftW - 2).Height(charInnerH).Render(strings.Join(charLines, "\n"))
	newsBox := m.Theme.PanelBox.Width(leftW - 2).Height(newsInnerH).Render(strings.Join(newsLines, "\n"))
	leftCol := lipgloss.JoinVertical(lipgloss.Left, charBox, newsBox)
	rightBox := m.Theme.PanelBox.Width(rightW - 2).Height(innerH).Render(strings.Join(rightLines, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, leftCol, " ", rightBox)
}

func focusEffectHint(f kernel.FocusMode, ru bool) string {
	switch f {
	case kernel.FocusRecover:
		return pickLang(ru, "(-stress, +health)", "(-стресс, +здоровье)")
	case kernel.FocusUpskill:
		return pickLang(ru, "(+edu, +stress)", "(+обр., +стресс)")
	case kernel.FocusGrindCareer:
		return pickLang(ru, "(+career, +stress)", "(+карьера, +стресс)")
	case kernel.FocusNetwork:
		return pickLang(ru, "(+rep, +friends)", "(+реп., +друзья)")
	case kernel.FocusScoutDeals:
		return pickLang(ru, "(+offers, +stress)", "(+офферы, +стресс)")
	default:
		return ""
	}
}

func humanCategoryLabel(cat string, ru bool) string {
	switch cat {
	case "life":
		return pickLang(ru, "Life", "Жизнь")
	case "career":
		return pickLang(ru, "Career", "Карьера")
	case "business":
		return pickLang(ru, "Business", "Бизнес")
	case "social":
		return pickLang(ru, "People", "Люди")
	case "world":
		return pickLang(ru, "World", "Мир")
	case "tech":
		return pickLang(ru, "Technology", "Технологии")
	case "finance":
		return pickLang(ru, "Money", "Финансы")
	case "market":
		return pickLang(ru, "Markets", "Рынки")
	case "health":
		return pickLang(ru, "Health", "Здоровье")
	case "event":
		return pickLang(ru, "Choice", "Выбор")
	case "legal":
		return pickLang(ru, "Legal", "Право")
	case "politics":
		return pickLang(ru, "Politics", "Политика")
	case "item":
		return pickLang(ru, "Purchase", "Покупка")
	default:
		return pickLang(ru, "Story", "Событие")
	}
}

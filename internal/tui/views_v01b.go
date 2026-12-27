package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
)

// RenderPeopleWorldView renders View 3 ([3] People & World) with clickable sub-tabs:
// People & Family | World & Cities.
func (m *Model) RenderPeopleWorldView(_ sim.HUDView, width, bodyHeight int, compact bool) string {
	vis := m.queryUIVisibility()
	pplDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks,
		sim.PanelPeopleSocialDating, sim.PanelPeopleSocialJointBudget,
		sim.PanelPeopleKinshipParenting, sim.PanelPeopleKinshipElderCare,
		sim.PanelPeopleLegacyEstate, sim.PanelPeopleLegacyRetirement))
	wldDot := m.unlockDotPlain(hasAnyPanelKey(vis.NewUnlocks,
		sim.PanelWorldMobility, sim.PanelWorldGeo, sim.PanelWorldRemit, sim.PanelPeopleCivic))
	subBar := m.renderSubTabs(3, width, []subTabItem{
		{label: m.tr("ui.sub.people") + pplDot, active: m.ActiveTab == TabSocial, onClick: func(mod *Model) { mod.ActiveTab = TabSocial; mod.markActiveTabPanelsSeen() }},
		{label: m.tr("ui.sub.world") + wldDot, active: m.ActiveTab == TabWorld, onClick: func(mod *Model) { mod.ActiveTab = TabWorld; mod.markActiveTabPanelsSeen() }},
	})
	subBodyH := max(bodyHeight-1, 8)
	var content string
	if m.ActiveTab == TabWorld {
		content = m.RenderWorldTab(m.cachedWorld(), width, subBodyH, compact)
	} else {
		content = m.RenderSocialTab(m.cachedSocial(), width, subBodyH, compact)
	}
	return subBar + "\n" + content
}

// RenderBusinessTab renders Owned Businesses and the fixed Start New Business panel
// showing exact required Seed Capital (2x city median wage) with instant Enter/Click launch!
func (m *Model) RenderBusinessTab(bizList []sim.BusinessRow, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	hud := m.cachedHUD()
	seedCap := m.defaultSeedCapital()
	seedText := m.formatMoney(seedCap, hud.CashCurrency)
	canAffordSeed := hud.CashLocal >= seedCap
	selfManaged := 0
	for _, bz := range bizList {
		if !bz.HasGM {
			selfManaged++
		}
	}
	canSelfStart := canAffordSeed && selfManaged < 2

	startBtn := kit.PickLang(ru, "[Enter: Start Venture]", "[Enter: Открыть бизнес]")
	mgrStartBtn := kit.PickLang(ru, "[M: Start w/ Manager]", "[M: С директором]")
	leversBtn := m.tr("ui.tui.biz.levers_btn")
	capBtn := m.tr("ui.tui.biz.cap_btn")
	gmBtn := kit.PickLang(ru, "[G: Manager]", "[G: Директор]")
	premBtn := kit.PickLang(ru, "[P: Premises]", "[P: Помещение]")
	loanBtn := kit.PickLang(ru, "[T: Credit]", "[T: Кредит]")
	sellBtn := kit.PickLang(ru, "[X: Sell]", "[X: Продать]")
	sep := "  "
	if compact {
		sep = " "
		startBtn = kit.PickLang(ru, "[Enter:Start]", "[Enter:Старт]")
		mgrStartBtn = kit.PickLang(ru, "[M:+Mgr]", "[M:+Дир]")
		leversBtn = m.tr("ui.tui.biz.levers_btn_c")
		capBtn = m.tr("ui.tui.biz.cap_btn_c")
		gmBtn = kit.PickLang(ru, "[G:Mgr]", "[G:Дир]")
		premBtn = kit.PickLang(ru, "[P:Prem]", "[P:Пом]")
		loanBtn = kit.PickLang(ru, "[T:Debt]", "[T:Кред]")
		sellBtn = kit.PickLang(ru, "[X:Sell]", "[X:Прод]")
	}
	startStyle := m.Theme.Positive
	if !canSelfStart {
		startStyle = m.Theme.Locked
		startBtn = disabledBtnLabel(startBtn)
	}
	mgrStyle := m.Theme.Badge
	if !canAffordSeed {
		mgrStyle = m.Theme.Locked
		mgrStartBtn = disabledBtnLabel(mgrStartBtn)
	}
	if !compact {
		totalW := ansi.StringWidth(startBtn) + ansi.StringWidth(mgrStartBtn) + 2
		if len(bizList) > 0 {
			totalW += ansi.StringWidth(leversBtn) + ansi.StringWidth(capBtn) + ansi.StringWidth(gmBtn) + ansi.StringWidth(premBtn) + ansi.StringWidth(loanBtn) + ansi.StringWidth(sellBtn) + 12
		}
		if totalW > width {
			sep = " "
		}
	}
	bar := startStyle.Render(startBtn) + sep + mgrStyle.Render(mgrStartBtn)
	if len(bizList) > 0 {
		bar += sep + m.Theme.Positive.Render(leversBtn) + sep + m.Theme.Positive.Render(capBtn) + sep + m.Theme.Badge.Render(gmBtn) + sep + m.Theme.Badge.Render(premBtn) + sep + m.Theme.Badge.Render(loanBtn) + sep + m.Theme.Warning.Render(sellBtn)
	}
	hint := ClampLine(bar, width)

	sepW := ansi.StringWidth(sep)
	ax := 0
	sw := ansi.StringWidth(startBtn)
	if canSelfStart {
		m.addHit(ax, topY, ax+sw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("n"); return cmd })
	}
	ax += sw + sepW
	mw := ansi.StringWidth(mgrStartBtn)
	if canAffordSeed {
		m.addHit(ax, topY, ax+mw-1, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("m"); return cmd })
	}
	if len(bizList) > 0 {
		ax += mw + sepW
		levw := ansi.StringWidth(leversBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+levw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("s"); return cmd })
		}
		ax += levw + sepW
		capw := ansi.StringWidth(capBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+capw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("c"); return cmd })
		}
		ax += capw + sepW
		gw := ansi.StringWidth(gmBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+gw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("g"); return cmd })
		}
		ax += gw + sepW
		pw := ansi.StringWidth(premBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+pw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("p"); return cmd })
		}
		ax += pw + sepW
		lw := ansi.StringWidth(loanBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+lw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("t"); return cmd })
		}
		ax += lw + sepW
		xw := ansi.StringWidth(sellBtn)
		if ax < width {
			m.addHit(ax, topY, min(ax+xw-1, width-1), topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleBusinessKey("x"); return cmd })
		}
	}

	panelH := max(bodyHeight-1, 8)
	sectors := m.client().SectorList()
	if len(bizList) > 0 {
		m.BizCursor = kit.ClampInt(m.BizCursor, 0, len(bizList)-1)
	}
	if len(sectors) > 0 {
		m.BizSectorCursor = kit.ClampInt(m.BizSectorCursor, 0, len(sectors)-1)
	}

	buildOwnedLines := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.business.owned"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit) {
			var b []string
			var hits []PaneHit
			if len(bizList) == 0 {
				b = append(b, WrapStyledLines(m.tr("ui.business.empty"), w, m.Theme.Muted)...)
				b = append(b, "")
				statusTxt := fmt.Sprintf("%s: %s (%s: %s)",
					kit.PickLang(ru, "Required Seed Capital", "Стартовый капитал"), seedText,
					kit.PickLang(ru, "Your Cash", "Ваши деньги"), m.formatMoney(hud.CashLocal, hud.CashCurrency))
				stStyle := m.Theme.Warning
				if canAffordSeed {
					stStyle = m.Theme.Positive
				}
				b = append(b, WrapStyledLines(statusTxt, w, stStyle)...)
				return b, hits
			}
			perMo := kit.PickLang(ru, "/month", "/мес.")
			for i, bz := range bizList {
				prefix := ""
				selected := !m.BizFocusLaunch && i == m.BizCursor
				if selected {
					prefix = "> "
				}
				mgr := kit.PickLang(ru, "Self-Run", "Сам")
				if bz.HasGM {
					mgr = kit.PickLang(ru, "Manager Hired", "С директором")
				}
				cardTitle := fmt.Sprintf("%s%s · %s%s", prefix, bz.Name, m.formatMoney(bz.MonthlyRevenue, bz.Currency), perMo)
				maxHCTxt := fmt.Sprintf("%d", bz.Headcount)
				if bz.MaxHeadcount > 0 {
					maxHCTxt = fmt.Sprintf("%d/%d", bz.Headcount, bz.MaxHeadcount)
				}
				cardBody := []string{
					fmt.Sprintf("%s · %s %s · %s %s",
						bz.ArchetypeText,
						m.tr("ui.tui.biz.eq_lbl"), m.formatMoney(bz.EstimatedEquityValue, bz.Currency),
						m.tr("ui.tui.biz.cash_lbl"), m.formatMoney(bz.Cash, bz.Currency)),
					fmt.Sprintf("%s · %s %.0f%% · %s: %d",
						bz.FundingStageText,
						kit.PickLang(ru, "You", "Доля"), float64(bz.FounderEquityBps)/100.0,
						kit.PickLang(ru, "Co-Founders", "Соосн."), bz.CofounderCount),
					fmt.Sprintf("%s %s · %s · %s %.1f%%",
						kit.PickLang(ru, "Staff", "Штат"), maxHCTxt, mgr,
						kit.PickLang(ru, "Share", "Рынок"), bz.MarketShare*100),
					fmt.Sprintf("%s %+.0f%% · %s %.0f%% · %s %.0f%% · %s %s",
						kit.PickLang(ru, "Pricing", "Цена"), bz.PricingLever*100,
						m.tr("ui.tui.biz.mkt_lbl"), bz.MarketingLever*100,
						m.tr("ui.tui.biz.reinv_lbl"), bz.ReinvestLever*100,
						kit.PickLang(ru, "Debt", "Долг"), m.formatMoney(bz.DebtPrincipal, bz.Currency)),
				}
				if bz.OnboardingCostPerHire > 0 {
					cardBody = append(cardBody, fmt.Sprintf("%s: %s · %s: +%d",
						m.tr("ui.tui.biz.hire_cost_lbl"), m.formatMoney(bz.OnboardingCostPerHire, bz.Currency),
						m.tr("ui.tui.biz.max_step_lbl"), max(bz.MaxHireStep, 1)))
				}
				if bz.HasBoardSeat {
					cardBody = append(cardBody, fmt.Sprintf("%s: %.0f/100",
						kit.PickLang(ru, "VC Board Pressure", "Давление совета"), bz.BoardPressure))
				}
				if bz.LicenseText != "" {
					cardBody = append(cardBody, fmt.Sprintf("%s: %s", kit.PickLang(ru, "License", "Лицензия"), bz.LicenseText))
				}
				if bz.FranchiseRoyaltyBps > 0 {
					cardBody = append(cardBody, kit.PickLang(ru, "7% Royalty · Brand Pricing Lock", "Роялти 7% · Фикс. цена сети"))
				}
				if bz.FranchiseNetworkActive {
					cardBody = append(cardBody, kit.PickLang(ru,
						fmt.Sprintf("Franchise Network: %d units", bz.FranchiseNetworkUnits),
						fmt.Sprintf("Сеть франшиз: %d точ.", bz.FranchiseNetworkUnits)))
				} else if bz.CanLaunchFranchise {
					cardBody = append(cardBody, kit.PickLang(ru, "[R] Launch Franchise Network", "[R] Запустить сеть франшиз"))
				}
				if bz.UsingOwnCRE {
					carryPct := 35
					if archSpec, okArch := sim.LookupBusinessArchetype(bz.Archetype); okArch && archSpec.OwnedCRECarryPct > 0 {
						carryPct = int(archSpec.OwnedCRECarryPct)
					}
					cardBody = append(cardBody, fmt.Sprintf("%s: %s (%d%% CRE) · %s%s",
						kit.PickLang(ru, "Premises", "Помещение"), bz.PremisesName, carryPct,
						m.formatMoney(bz.MonthlyPremisesCost, bz.Currency), perMo))
				} else if bz.MonthlyPremisesCost > 0 {
					cardBody = append(cardBody, fmt.Sprintf("%s: %s · %s%s",
						kit.PickLang(ru, "Premises", "Помещение"), kit.PickLang(ru, "Market Lease", "Рыночная аренда"),
						m.formatMoney(bz.MonthlyPremisesCost, bz.Currency), perMo))
				}
				if bz.IsHospitality {
					cardBody = append(cardBody, fmt.Sprintf("%s · %s · %d/100 · %d★ · x%d",
						bz.MenuTierText, bz.OriginCuisineISO3, int(bz.HygieneScore), bz.StarRating, max(bz.VenueCount, 1)))
				} else if bz.IsCasino {
					line := m.trParams("ui.casino.compliance_short", map[string]kernel.ParamValue{
						"Score": kernel.IntParam(int64(bz.CasinoCompliance)),
					})
					if bz.CasinoSuspended {
						line += " · " + m.tr("ui.casino.suspended_badge")
					}
					cardBody = append(cardBody, line)
				} else if bz.VenueCount > 1 {
					cardBody = append(cardBody, fmt.Sprintf("x%d %s", bz.VenueCount, m.tr("ui.cmd.expand_venue_location")))
				}
				if bz.RivalReaction != "" {
					cardBody = append(cardBody, fmt.Sprintf("! %s: %s", kit.PickLang(ru, "Competitor", "Конкурент"), bz.RivalReactionText))
				}
				railSt := m.Theme.ScrollRail
				titleSt := m.Theme.Value
				if selected {
					railSt = m.Theme.RailPositive
					titleSt = m.Theme.Selected
				} else if bz.RivalReaction != "" {
					railSt = m.Theme.RailWarning
				}
				y1 := len(b)
				b = append(b, RenderRailCard(cardTitle, cardBody, w, railSt, titleSt, m.Theme.ASCII)...)
				y2 := len(b) - 1
				idxCopy := i
				for ly := y1; ly <= y2; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly, X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd { mod.BizFocusLaunch = false; mod.BizCursor = idxCopy; return nil },
					})
				}
				// Interactive corporate-finance & CapTable actions row beneath card.
				type bizActBtn struct {
					label  string
					key    string
					active bool
				}
				eligCofs := m.client().QueryEligibleCofounders(m.Lang, bz.BusinessID)
				btns := []bizActBtn{
					{label: kit.PickLang(ru, "[K:Co-Founder]", "[K:Соосн.]"), key: "k", active: len(eligCofs) > 0 && bz.CofounderCount < sim.MaxActiveCofounders},
					{label: kit.PickLang(ru, "[U:Round]", "[U:Раунд]"), key: "u", active: bz.CanRaiseRound},
					{label: kit.PickLang(ru, "[B:Acquire]", "[B:Выкуп]"), key: "b", active: bz.CanAcquireRival},
					{label: kit.PickLang(ru, "[O:IPO]", "[O:IPO]"), key: "o", active: bz.CanIPO},
					{label: kit.PickLang(ru, "[Y:Sub]", "[Y:Фил.]"), key: "y", active: true},
				}
				if bz.IsHospitality {
					btns = append(btns, bizActBtn{label: "[H:Ops]", key: "h", active: true})
				}
				if bz.CanExpandVenue {
					btns = append(btns, bizActBtn{label: "[V:+Loc]", key: "v", active: true})
				}
				actY := len(b)
				var actStyled []string
				actX := 0
				for _, bt := range btns {
					stBtn := m.Theme.Locked
					lbl := bt.label
					if bt.active {
						stBtn = m.Theme.Positive
						if bt.key == "o" || bt.key == "u" {
							stBtn = m.Theme.Badge
						}
					} else {
						lbl = disabledBtnLabel(lbl)
					}
					bw := ansi.StringWidth(lbl)
					if actX+bw <= w {
						keyCopy := bt.key
						hits = append(hits, PaneHit{
							LineIdx: actY, X1: actX, X2: actX + bw - 1,
							Target: func(mod *Model) tea.Cmd {
								mod.BizFocusLaunch = false
								mod.BizCursor = idxCopy
								_, cmd := mod.handleBusinessKey(keyCopy)
								return cmd
							},
						})
					}
					actStyled = append(actStyled, stBtn.Render(lbl))
					actX += bw + 1
				}
				b = append(b, ClampLine(strings.Join(actStyled, " "), w))
				if i+1 < len(bizList) {
					b = append(b, "")
				}
			}
			return b, hits
		}
		body, hits := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits = buildBody(innerW - 1)
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "biz_owned",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   m.paneOffset("biz_owned"),
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("biz_owned", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	buildLaunchLines := func(innerW, innerH int) ([]string, []clickRegion, int) {
		titleLine := m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.business.launch"), innerW, m.Theme.ASCII))
		bodyH := max(innerH-1, 1)
		buildBody := func(w int) ([]string, []PaneHit, []int) {
			archID := m.selectedBusinessArchetype()
			archLabel := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.business.archetype."+archID, nil))
			fmtLine := fmt.Sprintf("[A] %s: %s", kit.PickLang(ru, "Format", "Формат"), archLabel)
			var b []string
			var hits []PaneHit
			for _, wl := range WrapPlain(fmtLine, w) {
				hits = append(hits, PaneHit{
					LineIdx: len(b), X1: 0, X2: w - 1,
					Target: func(mod *Model) tea.Cmd {
						_, cmd := mod.handleBusinessKey("a")
						return cmd
					},
				})
				b = append(b, m.Theme.Badge.Render(wl))
			}
			b = append(b, WrapStyledLines(fmt.Sprintf("%s: %s", kit.PickLang(ru, "Minimum capital", "Мин. капитал"), seedText), w, m.Theme.Muted)...)
			rowLines := make([]int, len(sectors))
			for i, sec := range sectors {
				prefix := "  "
				selected := (m.BizFocusLaunch || len(bizList) == 0) && i == m.BizSectorCursor
				if selected {
					prefix = "> "
				}
				name := m.client().RenderTextRef(m.Lang, kernel.NewTextRef(sec.NameKey, nil))
				risk := kit.PickLang(ru, "Moderate risk", "Средний риск")
				if sec.Volatility >= 0.055 {
					risk = kit.PickLang(ru, "High growth", "Высокий рост")
				} else if sec.Volatility <= 0.035 {
					risk = kit.PickLang(ru, "Steady", "Стабильный")
				}
				compatible := sim.ArchetypeSupportsSector(archID, sec.ID)
				licMissing := archID == sim.BizArchetypePrivatePractice && compatible && m.activeActorLicenseForSector(sec.ID) == ""
				lockTag := ""
				switch {
				case !compatible:
					lockTag = kit.PickLang(ru, " [N/A]", " [Н/Д]")
				case licMissing:
					lockTag = kit.PickLang(ru, " [License]", " [Лицензия]")
				case !canAffordSeed:
					lockTag = kit.PickLang(ru, " [Need cash]", " [Нет средств]")
				}
				st := m.Theme.Value
				if !compatible || licMissing || !canAffordSeed {
					st = m.Theme.Locked
				} else if selected {
					st = m.Theme.Selected
				}
				y1 := len(b)
				rowLines[i] = y1
				wrapped := WrapPlain(fmt.Sprintf("%s%s · %s · %s%s", prefix, name, seedText, risk, lockTag), w)
				idxCopy := i
				for _, wl := range wrapped {
					hits = append(hits, PaneHit{
						LineIdx: len(b), X1: 0, X2: w - 1,
						Target: func(mod *Model) tea.Cmd {
							mod.BizFocusLaunch = true
							mod.BizSectorCursor = idxCopy
							_, cmd := mod.handleBusinessKey("n")
							return cmd
						},
					})
					b = append(b, st.Render(wl))
				}
			}
			return b, hits, rowLines
		}
		body, hits, rowLines := buildBody(innerW)
		if len(body) > bodyH && innerW >= 8 {
			body, hits, rowLines = buildBody(innerW - 1)
		}
		reqOff := m.paneOffset("biz_launch")
		if len(rowLines) > 0 && (m.BizFocusLaunch || len(bizList) == 0) {
			tl := rowLines[m.BizSectorCursor]
			if tl < reqOff {
				reqOff = tl
			} else if tl >= reqOff+bodyH {
				reqOff = tl - bodyH + 1
			}
		}
		rendered, relHits, maxOff, actOff := RenderScrollablePane(ScrollablePane{
			ID:       "biz_launch",
			Width:    innerW,
			Height:   bodyH,
			Lines:    body,
			Hits:     hits,
			Offset:   reqOff,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("biz_launch", actOff)
		return append([]string{titleLine}, strings.Split(rendered, "\n")...), relHits, maxOff
	}

	if compact {
		topH := max(panelH*52/100, 5)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		oH := max(topH-2, 3)
		sH := max(botH-2, 3)
		oLines, oRelHits, oMaxOff := buildOwnedLines(innerW, oH)
		sLines, sRelHits, sMaxOff := buildLaunchLines(innerW, sH)
		m.registerPaneHits(2, topY+3, oRelHits)
		m.registerPaneRect("biz_owned", 2, topY+3, width-3, topY+1+oH, oMaxOff)
		sOriginY := topY + 1 + topH + 2
		m.registerPaneHits(2, sOriginY, sRelHits)
		m.registerPaneRect("biz_launch", 2, sOriginY, width-3, topY+1+topH+sH, sMaxOff)
		topBox := m.Theme.RenderPanel(width-2, oH, strings.Join(oLines, "\n"))
		botBox := m.Theme.RenderPanel(width-2, sH, strings.Join(sLines, "\n"))
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	oLines, oRelHits, oMaxOff := buildOwnedLines(leftW-4, innerH)
	sLines, sRelHits, sMaxOff := buildLaunchLines(rightW-4, innerH)
	m.registerPaneHits(2, topY+3, oRelHits)
	m.registerPaneRect("biz_owned", 2, topY+3, leftW-3, topY+1+innerH, oMaxOff)
	m.registerPaneHits(leftW+3, topY+3, sRelHits)
	m.registerPaneRect("biz_launch", leftW+3, topY+3, width-3, topY+1+innerH, sMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, strings.Join(oLines, "\n"))
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, strings.Join(sLines, "\n"))
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func selectPrimarySocialAction(hints []sim.ContactActionHint) *sim.ContactActionHint {
	priority := []string{
		"propose", "cohabit", "become_exclusive", "ask_out",
		"rekindle", "date_night", "verify_video", "values_check",
		"casual_chat", "shared_trip", "marry",
	}
	for _, kind := range priority {
		for i := range hints {
			if hints[i].Kind == kind && hints[i].Enabled {
				return &hints[i]
			}
		}
	}
	for i := range hints {
		if hints[i].Kind != "break_up" && hints[i].Kind != "unmatch" && hints[i].Enabled {
			return &hints[i]
		}
	}
	for i := range hints {
		if hints[i].Kind != "break_up" && hints[i].Kind != "unmatch" {
			return &hints[i]
		}
	}
	return nil
}

// RenderSocialTab renders the 6-category Contacts Panel, Online Dating summary, Contact Detail &
// 6-factor Compatibility breakdown, and toggleable Cohort Peers pane.
func (m *Model) RenderSocialTab(soc sim.SocialView, width, bodyHeight int, compact bool) string {
	ru := m.Lang == "ru"
	const topY = 4

	hud := m.cachedHUD()
	isAdult := hud.AgeYears >= 18
	parentingAge := hud.AgeYears >= 18 && hud.AgeYears <= 58
	isSandbox := m.IsSandboxMode()

	visContacts, visPeers, visMemorial := m.visibleSocialGroups(soc)
	allPeople := m.visibleSocialContacts(soc)
	hasSpouse := false
	for _, c := range soc.Contacts {
		if c.Alive && c.Relation == "spouse" && c.Stage != sim.StageDivorced && c.Stage != sim.StageWidowed {
			hasSpouse = true
			break
		}
	}
	var selPerson *sim.SocialContactRow
	if len(allPeople) > 0 {
		m.SocialCursor = kit.ClampInt(m.SocialCursor, 0, len(allPeople)-1)
		selPerson = &allPeople[m.SocialCursor]
	}
	canInteract := selPerson != nil && selPerson.Alive && !selPerson.IsPeer
	if selPerson != nil && selPerson.Alive {
		canInteract = true
	}
	canMarry := isAdult && !hasSpouse && selPerson != nil && selPerson.Alive && selPerson.CanMarryDirect
	var primaryAct *sim.ContactActionHint
	if selPerson != nil && selPerson.Alive && !selPerson.IsPeer {
		primaryAct = selectPrimarySocialAction(selPerson.AvailableActions)
	}

	type socialBtn struct {
		txt     string
		key     string
		style   lipgloss.Style
		enabled bool
	}
	spendStyle := m.Theme.Positive
	if !canInteract {
		spendStyle = m.Theme.Locked
	}
	spendLabel := kit.PickLang(ru, "[G: Spend Time]", "[G: Общаться]")
	if compact {
		spendLabel = kit.PickLang(ru, "[G:Time]", "[G:Общ]")
	}
	btns := []socialBtn{
		{spendLabel, "g", spendStyle, canInteract},
	}
	if isAdult {
		dv := soc.DatingProfile
		datingStyle := m.Theme.Badge
		datingLbl := kit.PickLang(ru, "[D: Dating]", "[D: Знакомства]")
		if compact {
			datingLbl = kit.PickLang(ru, "[D:Date]", "[D:Сайт]")
		}
		if dv.Active {
			datingStyle = m.Theme.Positive
			if !compact {
				datingLbl = kit.PickLang(ru, "[D: Dating ON]", "[D: Сайт ВКЛ]")
			}
		} else if dv.PausedForExclusive || !dv.Eligible {
			datingStyle = m.Theme.Warning
		}

		canAct := primaryAct != nil
		actStyle := m.Theme.Locked
		if canAct {
			if primaryAct.Enabled {
				actStyle = m.Theme.Positive
			} else {
				actStyle = m.Theme.Badge
			}
		}
		actLbl := kit.PickLang(ru, "[A: Romance]", "[A: Роман]")
		if compact {
			actLbl = kit.PickLang(ru, "[A:Act]", "[A:Дейс]")
		}

		canGift := selPerson != nil && selPerson.Alive && soc.CanAffordGift
		giftStyle := m.Theme.Badge
		if !canGift {
			giftStyle = m.Theme.Locked
		}
		giftBtn := kit.PickLang(ru, "[V: Gift]", "[V: Дар]")
		if soc.GiftCostText != "" {
			if compact {
				giftBtn = fmt.Sprintf("[V:%s]", soc.GiftCostText)
			} else {
				giftBtn = fmt.Sprintf(kit.PickLang(ru, "[V: Gift · %s]", "[V: Дар · %s]"), soc.GiftCostText)
			}
		} else if compact {
			giftBtn = kit.PickLang(ru, "[V:Gift]", "[V:Дар]")
		}

		marryStyle := m.Theme.Badge
		if !canMarry {
			marryStyle = m.Theme.Locked
		}
		marryLbl := kit.PickLang(ru, "[M: Marry]", "[M: Брак]")
		if compact {
			marryLbl = kit.PickLang(ru, "[M:Marry]", "[M:Брак]")
		}

		canHaveChild := parentingAge
		childStyle := m.Theme.Badge
		if !canHaveChild {
			childStyle = m.Theme.Locked
		}
		childLbl := kit.PickLang(ru, "[H: Child]", "[H: Ребёнок]")
		if compact {
			childLbl = kit.PickLang(ru, "[H:Kid]", "[H:Дети]")
		}

		finLbl := kit.PickLang(ru, "[U: Budget]", "[U: Бюджет]")
		if compact {
			finLbl = kit.PickLang(ru, "[U:Bud]", "[U:Бюд]")
		}
		estLbl := kit.PickLang(ru, "[B: Wills]", "[B: Завещ.]")
		if compact {
			estLbl = kit.PickLang(ru, "[B:Will]", "[B:Зав]")
		}
		circLbl := kit.PickLang(ru, "[O: Circles]", "[O: Круги]")
		if compact {
			circLbl = kit.PickLang(ru, "[O:Circ]", "[O:Круг]")
		}
		pinLbl := kit.PickLang(ru, "[N: Pin]", "[N: Пин]")
		if compact {
			pinLbl = kit.PickLang(ru, "[N:Pin]", "[N:Пин]")
		}
		canPin := selPerson != nil && selPerson.Alive && !selPerson.IsPeer
		pinStyle := m.Theme.Badge
		if !canPin {
			pinStyle = m.Theme.Locked
		}

		btns = append(btns,
			socialBtn{datingLbl, "d", datingStyle, true},
			socialBtn{finLbl, "u", m.Theme.Badge, true},
			socialBtn{estLbl, "b", m.Theme.Badge, true},
			socialBtn{circLbl, "o", m.Theme.Badge, true},
			socialBtn{pinLbl, "n", pinStyle, canPin},
		)
		visSoc := m.queryUIVisibility()
		if visSoc.ShowParenting {
			parLbl := m.tr("ui.tui.social.kids_btn")
			btns = append(btns, socialBtn{parLbl, "c", m.Theme.Badge, true})
		}
		if visSoc.ShowElderCare {
			eldLbl := m.tr("ui.tui.social.elders_btn")
			btns = append(btns, socialBtn{eldLbl, "f", m.Theme.Badge, true})
		}
		if len(soc.ActiveDisputes) > 0 {
			dispLbl := kit.PickLang(ru, "[R: Dispute]", "[R: Спор]")
			if compact {
				dispLbl = kit.PickLang(ru, "[R:Disp]", "[R:Спор]")
			}
			btns = append(btns, socialBtn{dispLbl, "r", m.Theme.Warning, true})
		}
		btns = append(btns,
			socialBtn{actLbl, "a", actStyle, canAct},
			socialBtn{giftBtn, "v", giftStyle, canGift},
			socialBtn{marryLbl, "m", marryStyle, canMarry},
			socialBtn{childLbl, "h", childStyle, canHaveChild},
		)
	}
	peersLbl := kit.PickLang(ru, "[T: Peers]", "[T: Ровесники]")
	if m.SocialShowPeers {
		peersLbl = kit.PickLang(ru, "[T: Detail]", "[T: Детали]")
	}
	if compact {
		peersLbl = kit.PickLang(ru, "[T:Peers]", "[T:Ров]")
		if m.SocialShowPeers {
			peersLbl = kit.PickLang(ru, "[T:Det]", "[T:Дет]")
		}
	}
	btns = append(btns, socialBtn{peersLbl, "t", m.Theme.Badge, true})

	if isSandbox {
		canSwitch := selPerson != nil && selPerson.Alive && selPerson.AgeYears >= 18
		swStyle := m.Theme.Muted
		if !canSwitch {
			swStyle = m.Theme.Locked
		}
		swLbl := kit.PickLang(ru, "[Alt+W: Switch]", "[Alt+W: Перекл.]")
		if compact {
			swLbl = "[Alt+W]"
		}
		btns = append(btns, socialBtn{swLbl, "alt+w", swStyle, canSwitch})
	}

	totalWideW := 0
	for i, btn := range btns {
		if i > 0 {
			totalWideW += 2
		}
		totalWideW += ansi.StringWidth(btn.txt)
	}
	sep := "  "
	gap := 2
	if totalWideW > width {
		sep = " "
		gap = 1
	}
	var barParts []string
	ax := 0
	for _, btn := range btns {
		bw := ansi.StringWidth(btn.txt)
		if ax < width && btn.enabled {
			k := btn.key
			x2 := min(ax+bw-1, width-1)
			m.addHit(ax, topY, x2, topY, func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialKey(k); return cmd })
		}
		barParts = append(barParts, btn.style.Render(btn.txt))
		ax += bw + gap
	}
	hint := ClampLine(strings.Join(barParts, sep), width)

	panelH := max(bodyHeight-1, 8)
	totalContacts := len(visContacts)
	totalLiving := totalContacts + len(visPeers)
	langTag := 0
	if ru {
		langTag = 1
	}
	socialLayoutSig := (width << 2) | langTag
	prevCursor, hasPrevCursor := m.paneMaxOffsets["__cur_social"]
	prevLayoutSig, hasPrevLayout := m.paneMaxOffsets["__sig_social"]
	cursorChanged := !hasPrevCursor || prevCursor != m.SocialCursor || !hasPrevLayout || prevLayoutSig != socialLayoutSig

	type treeEntry struct {
		unifiedIdx int
		anchor     string
		lineCount  int
		bucket     int
	}
	renderContactPane := func(paneW, paneH int) (string, []clickRegion, int) {
		contentW := max(paneW-2, 18)
		leafW := max(contentW-8, 12)
		var paneLines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		ftTop := m.client().QueryFamilyTree(m.Lang)
		ftLine := fmt.Sprintf("%s [Y]: %s %d · %d %s",
			kit.PickLang(ru, "Family Tree", "Семейное древо"),
			kit.PickLang(ru, "Gen", "Пок."), ftTop.DynastyGeneration,
			ftTop.LivingCount, kit.PickLang(ru, "living", "живых"))
		if ftTop.HeirloomCount > 0 {
			ftLine += fmt.Sprintf(" · %s: %d", kit.PickLang(ru, "Heirlooms", "Реликвий"), ftTop.HeirloomCount)
		}
		yFT := len(paneLines)
		paneLines = append(paneLines, m.Theme.Badge.Render(TruncateTail(ftLine, contentW, m.Theme.ASCII)))
		hits = append(hits, PaneHit{
			LineIdx: yFT, X1: 0, X2: paneW - 1,
			Target: func(mod *Model) tea.Cmd { mod.OpenFamilyTreeModal(false); return nil },
		})

		if isAdult {
			dv := soc.DatingProfile
			dSt := m.Theme.Muted
			dSummary := kit.PickLang(ru, "Dating: Off [D: Setup]", "Знакомства: Выкл [D: Настроить]")
			if dv.Active {
				dSt = m.Theme.Positive
				dSummary = fmt.Sprintf(kit.PickLang(ru, "Dating: ON (%s · %d/%d) [D]", "Знакомства: ВКЛ (%s · %d/%d) [D]"),
					dv.PlatformText, dv.ActiveMatchCount, max(dv.MaxMatchCount, sim.MaxDatingQueue))
			} else if dv.PausedForExclusive {
				dSt = m.Theme.Warning
				dSummary = kit.PickLang(ru, "Dating: Paused (Exclusive) [D]", "Знакомства: Пауза (в паре) [D]")
			}
			y0 := len(paneLines)
			paneLines = append(paneLines, dSt.Render(TruncateTail(dSummary, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: y0, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenDatingModal(); return nil },
			})

			finModeTxt := soc.HouseholdFinanceModeText
			if finModeTxt == "" {
				finModeTxt = m.tr("modern.finance_mode.separate")
			}
			finLine := fmt.Sprintf("%s: %s [U]", kit.PickLang(ru, "Finances", "Бюджет"), finModeTxt)
			yFin := len(paneLines)
			paneLines = append(paneLines, m.Theme.Badge.Render(TruncateTail(finLine, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: yFin, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenFinanceModal(); return nil },
			})

			contraTxt := soc.ContraceptionText
			if contraTxt == "" {
				contraTxt = m.tr("modern.contraception.none")
			}
			contraLine := fmt.Sprintf("%s: %s [K]", kit.PickLang(ru, "Contraception", "Контрацепция"), contraTxt)
			if soc.ActorPregnancyMonths > 0 {
				contraLine += fmt.Sprintf(" · %s", fmt.Sprintf(kit.PickLang(ru, "Expecting (%dm)", "Ожидание (%dм)"), soc.ActorPregnancyMonths))
			}
			yContra := len(paneLines)
			paneLines = append(paneLines, m.Theme.Muted.Render(TruncateTail(contraLine, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: yContra, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenContraceptionModal(); return nil },
			})

			fpOv := m.client().QueryFamilyPlanOverview(m.Lang)
			fpLine := fmt.Sprintf("%s [H]: %s", kit.PickLang(ru, "Family Plan", "План семьи"), fpOv.StatusSummaryText)
			fpSt := m.Theme.Badge
			if fpOv.IsPregnant || fpOv.OnParentalLeave {
				fpSt = m.Theme.Positive
			}
			yFP := len(paneLines)
			paneLines = append(paneLines, fpSt.Render(TruncateTail(fpLine, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: yFP, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenFamilyPlanModal(); return nil },
			})

			estOv := m.client().QueryEstateOverview(m.Lang)
			estVal := fmt.Sprintf("%s · %s", estOv.WillPresetLabel, estOv.HeirshipLabel)
			if estOv.TermLifeActive {
				estVal = fmt.Sprintf("%s · %s", estOv.WillPresetLabel, m.formatMoney(estOv.TermLifeFaceLocal, estOv.Currency))
			}
			estLine := fmt.Sprintf("%s [B]: %s", kit.PickLang(ru, "Estate & Wills", "Завещание"), estVal)
			estSt := m.Theme.Muted
			if estOv.TermLifeActive || estOv.WillPreset != sim.WillPresetIntestate {
				estSt = m.Theme.Badge
			}
			yEst := len(paneLines)
			paneLines = append(paneLines, estSt.Render(TruncateTail(estLine, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: yEst, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenEstateModal(); return nil },
			})

			circTotalBW := soc.CircleBW + soc.VIPPinBW
			hubLbl := soc.CityHubText
			if hubLbl == "" {
				hubLbl = m.tr("modern.city_hub.tier3")
			}
			circLine := fmt.Sprintf("%s: %d %s · VIP %d/3 · %s [O]",
				kit.PickLang(ru, "Circles", "Круги"), circTotalBW, kit.PickLang(ru, "Load", "нагр."), soc.VIPPinCount, hubLbl)
			yCirc := len(paneLines)
			paneLines = append(paneLines, m.Theme.Badge.Render(TruncateTail(circLine, contentW, m.Theme.ASCII)))
			hits = append(hits, PaneHit{
				LineIdx: yCirc, X1: 0, X2: paneW - 1,
				Target: func(mod *Model) tea.Cmd { mod.OpenSocialCirclesModal(); return nil },
			})

			if len(soc.ActiveDisputes) > 0 {
				dTopic := m.client().RenderTextRef(m.Lang, kernel.NewTextRef("modern.dispute.topic."+soc.ActiveDisputes[0].Topic, nil))
				dispLine := fmt.Sprintf(kit.PickLang(ru, "ACTIVE DISPUTE (Lv.%d): %s [R: Resolve]", "АКТИВНЫЙ СПОР (Ур.%d): %s [R: Решить]"), soc.ActiveDisputes[0].Severity, dTopic)
				yDisp := len(paneLines)
				paneLines = append(paneLines, m.Theme.Warning.Render(TruncateTail(dispLine, contentW, m.Theme.ASCII)))
				hits = append(hits, PaneHit{
					LineIdx: yDisp, X1: 0, X2: paneW - 1,
					Target: func(mod *Model) tea.Cmd { mod.OpenDisputeModal(); return nil },
				})
			}
		}

		fltLbl := fmt.Sprintf("[Z: %s]", m.socialFilterLabel(ru))
		srtLbl := fmt.Sprintf("[S: %s]", m.socialSortLabel(ru))
		ctrlY := len(paneLines)
		paneLines = append(paneLines, ClampLine(m.Theme.Badge.Render(fltLbl)+"  "+m.Theme.Muted.Render(srtLbl), contentW))
		fzW := ansi.StringWidth(fltLbl)
		szW := ansi.StringWidth(srtLbl)
		hits = append(hits, PaneHit{
			LineIdx: ctrlY, X1: 0, X2: min(fzW-1, paneW-1),
			Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialKey("z"); return cmd },
		})
		if fzW+2 < paneW {
			hits = append(hits, PaneHit{
				LineIdx: ctrlY, X1: fzW + 2, X2: min(fzW+2+szW-1, paneW-1),
				Target: func(mod *Model) tea.Cmd { _, cmd := mod.handleSocialKey("s"); return cmd },
			})
		}

		if len(visContacts) == 0 && len(visMemorial) == 0 {
			paneLines = append(paneLines, m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.social.contacts"), contentW, m.Theme.ASCII)))
			emptyMsg := m.tr("ui.social.empty")
			if len(soc.Contacts) > 0 || len(soc.Memorial) > 0 {
				emptyMsg = kit.PickLang(ru, "No contacts match the active filter [Z].", "Нет контактов по выбранному фильтру [Z].")
			}
			paneLines = append(paneLines, WrapStyledLines(emptyMsg, contentW, m.Theme.Muted)...)
		} else {
			root := NewStyledTree(TruncateTail(m.tr("ui.social.contacts"), contentW, m.Theme.ASCII), m.Theme).
				RootStyle(m.Theme.PanelTitle).
				ItemStyle(lipgloss.NewStyle())

			bucketLabels := []string{
				m.tr("ui.social.cat.family"),
				m.tr("ui.social.cat.partner_dating"),
				m.tr("ui.social.cat.friends"),
				m.tr("ui.social.cat.work_boss"),
				m.tr("ui.social.cat.useful_hobby"),
			}
			grouped := make([][]string, 5)
			groupedMeta := make([][]treeEntry, 5)

			for i, c := range visContacts {
				prefix := "  "
				hdrSt := m.Theme.Value
				if i == m.SocialCursor {
					prefix = "> "
					hdrSt = m.Theme.Selected
				}
				roleLabel := c.RelationText
				if c.StageText != "" && (c.Category == sim.ContactCatPartnerDating || c.Stage != "") {
					if c.Category == sim.ContactCatPartnerDating {
						roleLabel = c.StageText
					}
				}
				ldrTag := ""
				if c.IsLDR {
					ldrTag += " [LDR]"
				}
				if c.HasPrenup {
					ldrTag += kit.PickLang(ru, " [Prenup]", " [БД]")
				}
				if c.InCounseling {
					ldrTag += kit.PickLang(ru, " [Counseling]", " [Терапия]")
				}
				if c.HasActiveDispute {
					ldrTag += kit.PickLang(ru, " [DISPUTE]", " [СПОР]")
				}
				if c.AlimonyActive {
					ldrTag += kit.PickLang(ru, " [Alimony]", " [Алименты]")
				}
				if c.IsSecretAffair {
					ldrTag += kit.PickLang(ru, " [SECRET]", " [ТАЙНО]")
				} else if c.RelMode != "" && c.RelMode != sim.RelModeMonogamous && c.RelModeText != "" {
					ldrTag += " [" + c.RelModeText + "]"
				}
				if c.IsPregnant {
					ldrTag += fmt.Sprintf(kit.PickLang(ru, " [Expecting %dm]", " [Берем. %dм]"), c.PregnancyMonthsLeft)
				}
				pinGlyph := ""
				switch c.PinLevel {
				case "pin_high":
					if m.Theme.ASCII {
						pinGlyph = "[*] "
					} else {
						pinGlyph = "★ "
					}
				case "pin_low":
					if m.Theme.ASCII {
						pinGlyph = "[v] "
					} else {
						pinGlyph = "▽ "
					}
				}
				if i != m.SocialCursor && c.PinLevel == "pin_high" {
					hdrSt = m.Theme.Positive
				}
				if c.ReachTierKey == "global" || c.ReachTierKey == "national" {
					ldrTag += " [" + c.ReachTierText + "]"
				}
				if c.FavorBalance != 0 {
					ldrTag += fmt.Sprintf(" [%s %+.1f]", kit.PickLang(ru, "Favor", "Усл."), c.FavorBalance)
				}
				if c.RivalryScore > 0 {
					ldrTag += fmt.Sprintf(" [%s %.0f]", kit.PickLang(ru, "Rival", "Соп."), c.RivalryScore)
				}
				trustPart := fmt.Sprintf("%s %.0f%%", kit.PickLang(ru, "Trust", "Дов."), c.Strength)
				if c.Romance > 0 || c.Category == sim.ContactCatPartnerDating {
					trustPart += fmt.Sprintf(" · %s %.0f%%", kit.PickLang(ru, "Rom", "Ром"), c.Romance)
				}
				rowRaw := fmt.Sprintf("%s%s%s · %s%s · %s",
					prefix, pinGlyph, c.Name, roleLabel, ldrTag, trustPart)
				hdrLines := WrapPlain(rowRaw, leafW)
				var styledItem []string
				for _, hl := range hdrLines {
					styledItem = append(styledItem, hdrSt.Render(hl))
				}
				subParts := []string{}
				if c.OriginText != "" {
					subParts = append(subParts, c.OriginText)
				}
				if c.CityName != "" {
					subParts = append(subParts, c.CityName)
				}
				subParts = append(subParts, fmt.Sprintf("%s %d", kit.PickLang(ru, "Age", "Возраст"), c.AgeYears))
				if c.OccupationText != "" {
					subParts = append(subParts, fmt.Sprintf("%s: %s", kit.PickLang(ru, "Job", "Работа"), c.OccupationText))
				}
				if c.TypologyFogTier >= 2 && c.TypologyBadge != "" {
					bTxt := c.TypologyBadge
					if m.Theme.ASCII {
						bTxt = c.TypologyArchetype
					}
					if c.TypologyFogTier >= 3 && c.TypologyArchetypeName != "" {
						subParts = append(subParts, strings.TrimSpace(bTxt+" "+c.TypologyArchetypeName))
					} else if bTxt != "" {
						subParts = append(subParts, bTxt)
					}
				}
				if c.Compatibility > 0 && (c.IsRomanticEligible || c.Category == sim.ContactCatPartnerDating) {
					if c.CompatUncertainty > 0.5 {
						pmSym := "±"
						if m.Theme.ASCII {
							pmSym = "+/-"
						}
						subParts = append(subParts, fmt.Sprintf("%s %.0f%s%.0f", kit.PickLang(ru, "Compat", "Совм."), c.Compatibility, pmSym, c.CompatUncertainty))
					} else {
						subParts = append(subParts, fmt.Sprintf("%s %.0f%%", kit.PickLang(ru, "Compat", "Совм."), c.Compatibility))
					}
				}
				finStr := c.FinancesText
				if finStr == "" {
					finStr = m.formatMoney(c.NetWorthUSD, kernel.ReserveCurrency)
				}
				subParts = append(subParts, fmt.Sprintf("%s: %s", kit.PickLang(ru, "Finances", "Финансы"), finStr))
				subIndentW := max(leafW-2, 10)
				curClause := ""
				flushClause := func(s string) {
					for _, sl := range WrapPlain(s, subIndentW) {
						styledItem = append(styledItem, m.Theme.Muted.Render("  "+sl))
					}
				}
				for _, part := range subParts {
					if curClause == "" {
						curClause = part
						continue
					}
					cand := curClause + " · " + part
					if ansi.StringWidth(cand) <= subIndentW {
						curClause = cand
					} else {
						flushClause(curClause)
						curClause = part
					}
				}
				if curClause != "" {
					flushClause(curClause)
				}
				b := socialContactBucket(c)
				grouped[b] = append(grouped[b], strings.Join(styledItem, "\n"))
				groupedMeta[b] = append(groupedMeta[b], treeEntry{
					unifiedIdx: i,
					anchor:     hdrLines[0],
					lineCount:  len(styledItem),
					bucket:     b,
				})
			}

			var orderedMeta []treeEntry
			for b := 0; b < 5; b++ {
				if len(grouped[b]) == 0 {
					continue
				}
				grpTree := NewStyledTree(bucketLabels[b], m.Theme).
					RootStyle(m.Theme.SectionHeader).
					ItemStyle(lipgloss.NewStyle())
				for _, leaf := range grouped[b] {
					grpTree.Child(leaf)
				}
				root.Child(grpTree)
				orderedMeta = append(orderedMeta, groupedMeta[b]...)
			}

			if len(visMemorial) > 0 {
				memHdrPrefix := "† "
				if m.Theme.ASCII {
					memHdrPrefix = "[+] "
				}
				memRootLabel := m.tr("ui.social.cat.memorial")
				if !strings.Contains(memRootLabel, "†") && !strings.Contains(memRootLabel, "[+]") {
					memRootLabel = memHdrPrefix + memRootLabel
				}
				memTree := NewStyledTree(memRootLabel, m.Theme).
					RootStyle(m.Theme.Negative).
					ItemStyle(lipgloss.NewStyle())
				mark := "† "
				if m.Theme.ASCII {
					mark = "+ "
				}
				for k, mem := range visMemorial {
					unifiedIdx := totalLiving + k
					prefix := "  "
					st := m.Theme.Muted
					if unifiedIdx == m.SocialCursor {
						prefix = "> "
						st = m.Theme.Selected
					}
					deceasedTag := "(Deceased)"
					if ru {
						deceasedTag = fmt.Sprintf("(%s)", livingStatusRU(mem.Gender, false))
					}
					deathMeta := ""
					if mem.DeathYear > 0 {
						deathMeta += fmt.Sprintf(" · %d", mem.DeathYear)
					}
					if mem.DeathCauseText != "" {
						deathMeta += " · " + mem.DeathCauseText
					}
					rowRaw := fmt.Sprintf("%s%s%s · %s · %s %d %s%s",
						prefix, mark, mem.Name, mem.RelationText,
						kit.PickLang(ru, "Age", "Возраст"), mem.AgeYears,
						deceasedTag, deathMeta)
					hdrLines := WrapPlain(rowRaw, leafW)
					var styledItem []string
					for _, hl := range hdrLines {
						styledItem = append(styledItem, st.Render(hl))
					}
					memTree.Child(strings.Join(styledItem, "\n"))
					orderedMeta = append(orderedMeta, treeEntry{
						unifiedIdx: unifiedIdx,
						anchor:     hdrLines[0],
						lineCount:  len(styledItem),
						bucket:     5,
					})
				}
				root.Child(memTree)
			}

			rawTree := strings.TrimRight(root.String(), "\n")
			paneLines = append(paneLines, strings.Split(rawTree, "\n")...)
			for i := range paneLines {
				if ansi.StringWidth(paneLines[i]) > contentW {
					paneLines[i] = TruncateTail(paneLines[i], contentW, m.Theme.ASCII)
				}
			}

			scan := 0
			for _, ent := range orderedMeta {
				found := -1
				for y := scan; y < len(paneLines); y++ {
					if strings.Contains(ansi.Strip(paneLines[y]), ent.anchor) {
						found = y
						break
					}
				}
				if found < 0 {
					continue
				}
				endY := min(found+ent.lineCount-1, len(paneLines)-1)
				idx := ent.unifiedIdx
				for ly := found; ly <= endY; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      paneW - 1,
						Target:  func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil },
					})
				}
				if idx == m.SocialCursor {
					selStartY, selEndY = found, endY
				}
				scan = endY + 1
			}
		}

		off := m.paneOffset("social_contacts")
		if cursorChanged && selStartY >= 0 {
			if selStartY < off {
				off = selStartY
			} else if selEndY >= off+paneH {
				off = max(selEndY-paneH+1, 0)
			}
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "social_contacts",
			Width:    paneW,
			Height:   paneH,
			Lines:    paneLines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("social_contacts", actualOff)
		return rendered, relHits, maxOff
	}

	renderDetailPane := func(paneW, paneH int) (string, string, []clickRegion, int, string) {
		toggleBtn := kit.PickLang(ru, "[T: Peers]", "[T: Ровесники]")
		titleTxt := kit.PickLang(ru, "Contact Detail", "Карточка контакта")
		titleLine := joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(titleTxt, max(paneW-ansi.StringWidth(toggleBtn)-2, 12), m.Theme.ASCII)),
			m.Theme.Badge.Render(toggleBtn),
			paneW,
			m.Theme.ASCII,
		)
		bodyH := max(paneH-1, 2)
		contentW := max(paneW-2, 16)
		var lines []string
		var hits []PaneHit

		if selPerson == nil {
			lines = append(lines, WrapStyledLines(kit.PickLang(ru, "Select a contact to inspect relationship details.", "Выберите контакт для просмотра деталей."), contentW, m.Theme.Muted)...)
		} else if !selPerson.Alive {
			p := *selPerson
			memSym := "† "
			if m.Theme.ASCII {
				memSym = "[+] "
			}
			deceasedTag := kit.PickLang(ru, "Deceased", livingStatusRU(p.Gender, false))
			lines = append(lines, m.Theme.Negative.Render(TruncateTail(memSym+p.Name, contentW, m.Theme.ASCII)))
			subLine := fmt.Sprintf("%s · %s %d (%s)", p.RelationText, kit.PickLang(ru, "Age", "Возраст"), p.AgeYears, deceasedTag)
			if p.DeathYear > 0 {
				subLine += fmt.Sprintf(" · %d", p.DeathYear)
			}
			for _, wl := range WrapPlain(subLine, contentW) {
				lines = append(lines, m.Theme.Muted.Render(wl))
			}
			ftMem := m.client().QueryFamilyTree(m.Lang)
			var memBody []string
			if p.DeathCauseText != "" {
				causeVal := p.DeathCauseText
				if p.DeathYear > 0 {
					causeVal += fmt.Sprintf(" (%d)", p.DeathYear)
				}
				memBody = append(memBody, fmt.Sprintf("%s: %s", kit.PickLang(ru, "Cause of Death", "Причина смерти"), causeVal))
			} else if p.DeathYear > 0 {
				memBody = append(memBody, fmt.Sprintf("%s: %d", kit.PickLang(ru, "Died", "Год смерти"), p.DeathYear))
			}
			var originParts []string
			if p.CityName != "" {
				originParts = append(originParts, p.CityName)
			}
			if p.Nationality != "" {
				originParts = append(originParts, p.Nationality)
			}
			if p.OriginText != "" {
				originParts = append(originParts, kit.PickLang(ru, "Via: ", "Через: ")+p.OriginText)
			}
			if len(originParts) > 0 {
				memBody = append(memBody, strings.Join(originParts, " · "))
			}
			if p.OccupationText != "" {
				memBody = append(memBody, fmt.Sprintf("%s: %s", kit.PickLang(ru, "Vocation", "Деятельность"), p.OccupationText))
			}
			memBody = append(memBody, fmt.Sprintf("%s %d · %s: %d",
				kit.PickLang(ru, "Dynasty Gen", "Поколение"), ftMem.DynastyGeneration,
				kit.PickLang(ru, "Heirlooms", "Реликвии"), ftMem.HeirloomCount))
			if p.NetWorthUSD != 0 {
				memBody = append(memBody, fmt.Sprintf("%s: %s", kit.PickLang(ru, "Estate Record", "Состояние"), m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency)))
			}
			lines = append(lines, m.Theme.RuleLine(contentW))
			lines = append(lines, RenderRailCard(
				kit.PickLang(ru, "Memorial Dossier", "Памятное досье"),
				memBody,
				contentW,
				m.Theme.RailAccent,
				m.Theme.Badge,
				m.Theme.ASCII,
			)...)
			lines = append(lines, "")
			lines = append(lines, WrapStyledLines(kit.PickLang(ru, "Honored in dynasty memory.", "В памяти семьи и династии."), contentW, m.Theme.Muted)...)
		} else {
			p := *selPerson
			showCourtship := p.Category != sim.ContactCatFamily && (p.Category == sim.ContactCatPartnerDating || p.IsRomanticEligible || p.OriginText != "")
			roleStr := p.RelationText
			if p.StageText != "" && (p.Category == sim.ContactCatPartnerDating || (showCourtship && p.Stage != sim.StageAcquaintance)) {
				roleStr += " · " + p.StageText
				if p.MonthsInStage > 0 {
					roleStr += fmt.Sprintf(" (%d%s)", p.MonthsInStage, kit.PickLang(ru, "m", "м"))
				}
			}
			if p.IsLDR {
				roleStr += " · [LDR]"
			}
			lines = append(lines, m.Theme.Selected.Render(TruncateTail(p.Name, contentW, m.Theme.ASCII)))
			roleSt := m.Theme.Badge
			if p.IsLDR || p.Strain >= 45 {
				roleSt = m.Theme.Warning
			}
			for _, wl := range WrapPlain(roleStr, contentW) {
				lines = append(lines, roleSt.Render(wl))
			}

			meta := []string{
				fmt.Sprintf("%s %d", kit.PickLang(ru, "Age", "Возраст"), p.AgeYears),
				p.CityName,
			}
			if p.Nationality != "" {
				meta = append(meta, p.Nationality)
			}
			if p.OriginText != "" {
				meta = append(meta, kit.PickLang(ru, "Via: ", "Через: ")+p.OriginText)
			}
			if p.CoParentName != "" {
				meta = append(meta, kit.PickLang(ru, "Co-parent: ", "Второй родит.: ")+p.CoParentName)
			}
			if p.GenderText != "" {
				meta = append(meta, p.GenderText)
			}
			if p.OccupationText != "" {
				meta = append(meta, p.OccupationText)
			}
			meta = append(meta, m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency))
			for _, wl := range WrapPlain(strings.Join(meta, " · "), contentW) {
				lines = append(lines, m.Theme.Muted.Render(wl))
			}
			if len(p.TraitsText) > 0 {
				tTxt := kit.PickLang(ru, "Traits: ", "Черты: ") + strings.Join(p.TraitsText, ", ")
				for _, wl := range WrapPlain(tTxt, contentW) {
					lines = append(lines, m.Theme.Muted.Render(wl))
				}
			}
			if p.HeritageInline != "" || p.BeliefSummary != "" {
				var hb []string
				if p.HeritageInline != "" {
					hb = append(hb, p.HeritageInline)
				}
				if p.BeliefSummary != "" {
					hb = append(hb, p.BeliefSummary)
				}
				for _, wl := range WrapPlain(strings.Join(hb, " · "), contentW) {
					lines = append(lines, m.Theme.Muted.Render(wl))
				}
			}
			if p.HostLawChip != "" {
				lawPrefix := kit.PickLang(ru, "Host Law: ", "Закон: ") + p.HostLawChip
				if p.DiscreetActive {
					lawPrefix += kit.PickLang(ru, " [Discreet]", " [Приватно]")
				}
				for _, wl := range WrapPlain(lawPrefix, contentW) {
					lines = append(lines, m.Theme.Badge.Render(wl))
				}
			}

			lines = append(lines, m.Theme.RuleLine(contentW))
			barW := kit.ClampInt(contentW-22, 8, 22)
			trustTone := "badge"
			if p.Strength >= 60 {
				trustTone = "positive"
			} else if p.Strength < 30 {
				trustTone = "warning"
			}
			trustBar := RenderMeter(p.Strength/100.0, barW, m.Theme, trustTone)
			lines = append(lines, ClampLine(joinLeftRightOpt(
				m.Theme.Value.Render(kit.PickLang(ru, "Trust", "Доверие")),
				trustBar+m.Theme.Value.Render(fmt.Sprintf(" %.0f%%", p.Strength)),
				contentW, m.Theme.ASCII), contentW))

			if p.Romance > 0 || p.Category == sim.ContactCatPartnerDating {
				romBar := RenderMeter(p.Romance/100.0, barW, m.Theme, "positive")
				lines = append(lines, ClampLine(joinLeftRightOpt(
					m.Theme.Value.Render(kit.PickLang(ru, "Romance", "Романтика")),
					romBar+m.Theme.Positive.Render(fmt.Sprintf(" %.0f%%", p.Romance)),
					contentW, m.Theme.ASCII), contentW))
			}
			if p.Strain > 0 {
				strainBar := RenderMeter(p.Strain/100.0, barW, m.Theme, "warning")
				lines = append(lines, ClampLine(joinLeftRightOpt(
					m.Theme.Warning.Render(kit.PickLang(ru, "Strain", "Напряж.")),
					strainBar+m.Theme.Warning.Render(fmt.Sprintf(" %.0f%%", p.Strain)),
					contentW, m.Theme.ASCII), contentW))
			}

			if p.Category != sim.ContactCatFamily && (p.IsRomanticEligible || p.Category == sim.ContactCatPartnerDating) {
				lines = append(lines, m.Theme.RuleLine(contentW))
				compVal := fmt.Sprintf("%.0f%%", p.Compatibility)
				if p.CompatUncertainty > 0.5 {
					pmSym := "±"
					if m.Theme.ASCII {
						pmSym = "+/-"
					}
					compVal = fmt.Sprintf("%.0f%% %s%.0f", p.Compatibility, pmSym, p.CompatUncertainty)
				}
				if p.CompatTierText != "" {
					compVal += " (" + p.CompatTierText + ")"
				}
				lines = append(lines, ClampLine(joinLeftRightOpt(
					m.Theme.SectionHeader.Render(kit.PickLang(ru, "Compatibility", "Совместимость")),
					m.Theme.Badge.Render(compVal),
					contentW, m.Theme.ASCII), contentW))

				var flags []string
				if p.StatedIntentText != "" {
					flags = append(flags, kit.PickLang(ru, "Intent: ", "Цель: ")+p.StatedIntentText)
				}
				if p.VerifiedVideo {
					flags = append(flags, kit.PickLang(ru, "[Video OK]", "[Видео OK]"))
				}
				if p.ValuesChecked {
					flags = append(flags, kit.PickLang(ru, "[Values OK]", "[Ценности OK]"))
				}
				if p.HasPrenup {
					flags = append(flags, kit.PickLang(ru, "[Prenup 25% cap]", "[Брачный дог. 25%]"))
				}
				if p.InCounseling {
					flags = append(flags, kit.PickLang(ru, "[Counseling 3m]", "[Терапия 3м]"))
				}
				if p.LDRTravelActive {
					flags = append(flags, kit.PickLang(ru, "[LDR Visits]", "[Поездки LDR]"))
				}
				if p.AlimonyActive {
					flags = append(flags, kit.PickLang(ru, "[Alimony]", "[Алименты]"))
				}
				if p.IsSecretAffair {
					flags = append(flags, kit.PickLang(ru, "[Secret Affair]", "[Тайный роман]"))
				} else if p.RelMode != "" && p.RelMode != sim.RelModeMonogamous && p.RelModeText != "" {
					flags = append(flags, "["+p.RelModeText+"]")
				}
				if p.IsPregnant {
					flags = append(flags, fmt.Sprintf(kit.PickLang(ru, "[Expecting %dm]", "[Берем. %dм]"), p.PregnancyMonthsLeft))
				}
				if len(flags) > 0 {
					for _, wl := range WrapPlain(strings.Join(flags, " · "), contentW) {
						lines = append(lines, m.Theme.Muted.Render(wl))
					}
				}
				if p.HasActiveDispute {
					dispNotice := fmt.Sprintf(kit.PickLang(ru, "Dispute (Lv.%d): %s — press [R]", "Конфликт (Ур.%d): %s — [R]"), p.DisputeSeverity, p.DisputeTopicText)
					for _, wl := range WrapPlain(dispNotice, contentW) {
						lines = append(lines, m.Theme.Warning.Render(wl))
					}
				}
				for _, cf := range p.CompatFactors {
					dSt := m.Theme.Muted
					if cf.Delta > 0.4 {
						dSt = m.Theme.Positive
					} else if cf.Delta < -0.4 {
						dSt = m.Theme.Warning
					}
					lines = append(lines, ClampLine(joinLeftRightOpt(
						m.Theme.Muted.Render(TruncateTail("  "+cf.Label, max(contentW-ansi.StringWidth(cf.DeltaText)-2, 10), m.Theme.ASCII)),
						dSt.Render(cf.DeltaText),
						contentW, m.Theme.ASCII), contentW))
				}
			}

			if len(p.AvailableActions) > 0 {
				lines = append(lines, m.Theme.RuleLine(contentW))
				lines = append(lines, m.Theme.SectionHeader.Render(kit.PickLang(ru, "Actions (Click / [A]/[X])", "Действия (Клик / [A]/[X])")))
				for _, act := range p.AvailableActions {
					aCopy := act
					btnSt := m.Theme.Locked
					mark := "[ ] "
					if aCopy.Enabled {
						btnSt = m.Theme.Positive
						mark = "[>] "
						if aCopy.Kind == "break_up" || aCopy.Kind == "unmatch" || aCopy.Kind == "separate" || aCopy.Kind == "divorce" {
							btnSt = m.Theme.Warning
						}
					}
					right := aCopy.BadgeText
					leftTxt := TruncateTail(mark+aCopy.Title, max(contentW-ansi.StringWidth(right)-2, 12), m.Theme.ASCII)
					rowStr := ClampLine(joinLeftRightOpt(btnSt.Render(leftTxt), m.Theme.Muted.Render(right), contentW, m.Theme.ASCII), contentW)
					y := len(lines)
					lines = append(lines, rowStr)
					hits = append(hits, PaneHit{
						LineIdx: y, X1: 0, X2: paneW - 1,
						Target: func(mod *Model) tea.Cmd {
							return mod.queuePreview(kernel.CommandEnvelope{Type: aCopy.CommandType, Payload: aCopy.Payload})
						},
					})
				}
			} else if p.IsPeer {
				lines = append(lines, m.Theme.RuleLine(contentW))
				lines = append(lines, WrapStyledLines(kit.PickLang(ru, "Cohort benchmark peer. Press [T] for peer list or [Alt+W] in Sandbox to switch.", "Ровесник для сравнения. Нажмите [T] для списка или [Alt+W] в Песочнице."), contentW, m.Theme.Muted)...)
			}
		}

		off := m.paneOffset("social_detail")
		if cursorChanged {
			off = 0
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "social_detail",
			Width:    paneW,
			Height:   bodyH,
			Lines:    lines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("social_detail", actualOff)
		return titleLine, rendered, relHits, maxOff, toggleBtn
	}

	renderPeerPane := func(paneW, paneH int) (string, string, []clickRegion, int, string) {
		toggleBtn := kit.PickLang(ru, "[T: Detail]", "[T: Детали]")
		titleLine := joinLeftRightOpt(
			m.Theme.PanelTitle.Render(TruncateTail(m.tr("ui.social.peers"), max(paneW-ansi.StringWidth(toggleBtn)-2, 12), m.Theme.ASCII)),
			m.Theme.Badge.Render(toggleBtn),
			paneW,
			m.Theme.ASCII,
		)
		bodyH := max(paneH-1, 2)
		contentW := max(paneW-2, 16)
		var lines []string
		var hits []PaneHit
		selStartY, selEndY := -1, -1

		if len(visPeers) == 0 {
			lines = append(lines, WrapStyledLines(kit.PickLang(ru, "No cohort peers found.", "Ровесники пока не найдены."), contentW, m.Theme.Muted)...)
		} else {
			for j, p := range visPeers {
				unifiedIdx := totalContacts + j
				prefix := "  "
				hdrSt := m.Theme.Value
				if unifiedIdx == m.SocialCursor {
					prefix = "> "
					hdrSt = m.Theme.Selected
				}
				ageLbl := fmt.Sprintf("%s %d", kit.PickLang(ru, "Age", "Возраст"), p.AgeYears)
				rowRaw := fmt.Sprintf("%s%s (%s) · %s · %s",
					prefix, p.Name, ageLbl, p.CityName, m.formatMoney(p.NetWorthUSD, kernel.ReserveCurrency))
				startY := len(lines)
				for _, hl := range WrapPlain(rowRaw, contentW) {
					lines = append(lines, hdrSt.Render(hl))
				}
				sub := p.Nationality
				if len(p.TraitsText) > 0 {
					if sub != "" {
						sub += " · "
					}
					sub += strings.Join(p.TraitsText, ", ")
				}
				if sub != "" {
					for _, sl := range WrapPlain(sub, max(contentW-4, 10)) {
						lines = append(lines, m.Theme.Muted.Render("    "+sl))
					}
				}
				endY := len(lines) - 1
				idx := unifiedIdx
				for ly := startY; ly <= endY; ly++ {
					hits = append(hits, PaneHit{
						LineIdx: ly,
						X1:      0,
						X2:      paneW - 1,
						Target:  func(mod *Model) tea.Cmd { mod.SocialCursor = idx; return nil },
					})
				}
				if idx == m.SocialCursor {
					selStartY, selEndY = startY, endY
				}
			}
		}

		off := m.paneOffset("social_peers")
		if cursorChanged && selStartY >= 0 {
			if selStartY < off {
				off = selStartY
			} else if selEndY >= off+bodyH {
				off = max(selEndY-bodyH+1, 0)
			}
		}
		rendered, relHits, maxOff, actualOff := RenderScrollablePane(ScrollablePane{
			ID:       "social_peers",
			Width:    paneW,
			Height:   bodyH,
			Lines:    lines,
			Hits:     hits,
			Offset:   off,
			ShowRail: true,
		}, m.Theme)
		m.setPaneOffset("social_peers", actualOff)
		return titleLine, rendered, relHits, maxOff, toggleBtn
	}

	if compact {
		topH := max(panelH*52/100, 5)
		botH := max(panelH-topH, 5)
		innerW := max(width-4, 20)
		cInnerH := max(topH-2, 3)
		pInnerH := max(botH-2, 3)
		cRendered, cRelHits, cMaxOff := renderContactPane(innerW, cInnerH)
		var rTitle, rRendered, togBtn string
		var rRelHits []clickRegion
		var rMaxOff int
		rightPaneID := "social_detail"
		if m.SocialShowPeers {
			rightPaneID = "social_peers"
			rTitle, rRendered, rRelHits, rMaxOff, togBtn = renderPeerPane(innerW, pInnerH)
		} else {
			rTitle, rRendered, rRelHits, rMaxOff, togBtn = renderDetailPane(innerW, pInnerH)
		}
		if m.paneMaxOffsets == nil {
			m.paneMaxOffsets = make(map[string]int)
		}
		m.paneMaxOffsets["__cur_social"] = m.SocialCursor
		m.paneMaxOffsets["__sig_social"] = socialLayoutSig
		m.registerPaneHits(2, topY+2, cRelHits)
		m.registerPaneRect("social_contacts", 2, topY+2, width-3, topY+1+cInnerH, cMaxOff)
		tbW := ansi.StringWidth(togBtn)
		tbX1 := max(2+innerW-tbW, 2)
		m.addHit(tbX1, topY+1+topH+1, min(tbX1+tbW-1, width-1), topY+1+topH+1, func(mod *Model) tea.Cmd { mod.SocialShowPeers = !mod.SocialShowPeers; return nil })
		m.registerPaneHits(2, topY+1+topH+2, rRelHits)
		m.registerPaneRect(rightPaneID, 2, topY+1+topH+2, width-3, topY+1+topH+pInnerH, rMaxOff)
		topBox := m.Theme.RenderPanel(width-2, cInnerH, cRendered)
		botBox := m.Theme.RenderPanel(width-2, pInnerH, rTitle+"\n"+rRendered)
		return hint + "\n" + topBox + "\n" + botBox
	}

	leftW := width * 54 / 100
	rightW := width - leftW - 1
	innerH := max(panelH-2, 4)
	cRendered, cRelHits, cMaxOff := renderContactPane(leftW-4, innerH)
	var rTitle, rRendered, togBtn string
	var rRelHits []clickRegion
	var rMaxOff int
	rightPaneID := "social_detail"
	if m.SocialShowPeers {
		rightPaneID = "social_peers"
		rTitle, rRendered, rRelHits, rMaxOff, togBtn = renderPeerPane(rightW-4, innerH)
	} else {
		rTitle, rRendered, rRelHits, rMaxOff, togBtn = renderDetailPane(rightW-4, innerH)
	}
	if m.paneMaxOffsets == nil {
		m.paneMaxOffsets = make(map[string]int)
	}
	m.paneMaxOffsets["__cur_social"] = m.SocialCursor
	m.paneMaxOffsets["__sig_social"] = socialLayoutSig
	m.registerPaneHits(2, topY+2, cRelHits)
	m.registerPaneRect("social_contacts", 2, topY+2, leftW-3, topY+1+innerH, cMaxOff)
	tbW := ansi.StringWidth(togBtn)
	tbX1 := max(leftW+3+(rightW-4)-tbW, leftW+3)
	m.addHit(tbX1, topY+2, min(tbX1+tbW-1, width-1), topY+2, func(mod *Model) tea.Cmd { mod.SocialShowPeers = !mod.SocialShowPeers; return nil })
	m.registerPaneHits(leftW+3, topY+3, rRelHits)
	m.registerPaneRect(rightPaneID, leftW+3, topY+3, width-3, topY+1+innerH, rMaxOff)
	leftBox := m.Theme.RenderPanel(leftW-2, innerH, cRendered)
	rightBox := m.Theme.RenderPanel(rightW-2, innerH, rTitle+"\n"+rRendered)
	return hint + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox)
}

func socialContactBucket(c sim.SocialContactRow) int {
	switch c.Category {
	case sim.ContactCatFamily:
		return 0
	case sim.ContactCatPartnerDating:
		return 1
	case sim.ContactCatFriends:
		return 2
	case sim.ContactCatWorkBoss:
		return 3
	case sim.ContactCatUsefulHobby:
		return 4
	default:
		switch socialRelationBucket(c.Relation) {
		case 0, 2:
			return 0
		default:
			return 2
		}
	}
}

func socialRelationBucket(rel string) int {
	switch rel {
	case "grandparent", "great_grandparent", "parent", "aunt_uncle":
		return 0
	case "child", "grandchild", "great_grandchild", "niece_nephew":
		return 2
	default:
		return 1
	}
}

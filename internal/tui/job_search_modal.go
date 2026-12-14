package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func (m *Model) filteredSortedJobCareers(rows []sim.CareerOptionRow) []sim.CareerOptionRow {
	if !m.JobSearchEligOnly && m.JobSearchSortMode == 0 {
		return rows
	}
	var out []sim.CareerOptionRow
	for _, r := range rows {
		blocked := r.MobilityBlocked || r.DegreeBlocked || r.MajorBlocked || r.LicenseBlocked
		if m.JobSearchEligOnly && blocked {
			continue
		}
		out = append(out, r)
	}
	switch m.JobSearchSortMode {
	case 1: // Salary desc
		slices.SortStableFunc(out, func(a, b sim.CareerOptionRow) int {
			return cmp.Compare(b.WageMult, a.WageMult)
		})
	case 2: // Eligible first, then Salary desc
		slices.SortStableFunc(out, func(a, b sim.CareerOptionRow) int {
			ab := a.MobilityBlocked || a.DegreeBlocked || a.MajorBlocked || a.LicenseBlocked
			bb := b.MobilityBlocked || b.DegreeBlocked || b.MajorBlocked || b.LicenseBlocked
			if ab != bb {
				if ab {
					return 1
				}
				return -1
			}
			return cmp.Compare(b.WageMult, a.WageMult)
		})
	}
	return out
}

// OpenJobSearchModal opens the on-demand Job Search & Open Vacancies modal (RTM #44).
func (m *Model) OpenJobSearchModal() {
	m.pauseForModal()
	m.ShowJobSearchModal = true
	m.JobModalNotice = ""
	if m.Engine != nil {
		ch := m.Engine.QueryCharacter(m.Lang)
		if len(ch.Careers) > 0 {
			m.CareerCursor = clampInt(m.CareerCursor, 0, len(ch.Careers)-1)
		} else {
			m.CareerCursor = 0
		}
	}
}

func (m *Model) handleJobSearchModalKey(key string) (tea.Model, tea.Cmd) {
	ch := m.Engine.QueryCharacter(m.Lang)
	ru := m.Lang == "ru"

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.ShowJobSearchModal = false
		m.JobModalNotice = ""
		return m, m.maybeResumeAutoPlay()
	case "up":
		if m.CareerCursor > 0 {
			m.CareerCursor--
			m.JobModalNotice = ""
		}
		return m, nil
	case "down":
		careers := m.filteredSortedJobCareers(ch.Careers)
		if m.CareerCursor+1 < len(careers) {
			m.CareerCursor++
			m.JobModalNotice = ""
		}
		return m, nil
	case "pgup":
		m.CareerCursor = maxInt(m.CareerCursor-5, 0)
		m.JobModalNotice = ""
		return m, nil
	case "pgdown":
		careers := m.filteredSortedJobCareers(ch.Careers)
		m.CareerCursor = minInt(m.CareerCursor+5, maxInt(len(careers)-1, 0))
		m.JobModalNotice = ""
		return m, nil
	case "home":
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "end":
		careers := m.filteredSortedJobCareers(ch.Careers)
		m.CareerCursor = maxInt(len(careers)-1, 0)
		m.JobModalNotice = ""
		return m, nil
	case "s":
		m.JobSearchSortMode = (m.JobSearchSortMode + 1) % 3
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "e":
		m.JobSearchEligOnly = !m.JobSearchEligOnly
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "h":
		// 3-state cycle: Off -> Active -> Not Looking -> Off (identical to v0.8.2 semantics).
		nextActive := false
		nextOptOut := false
		switch {
		case ch.JobSearchActive:
			nextActive = false
			nextOptOut = true
		case ch.NotSeekingJob:
			nextActive = false
			nextOptOut = false
		default:
			nextActive = true
			nextOptOut = false
		}
		raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
			Active:        nextActive,
			NotSeekingJob: &nextOptOut,
			TargetBranch:  ch.JobSearchTargetBranch,
			TargetTrack:   ch.JobSearchTargetTrack,
		})
		if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.Engine.FormatCommandError(m.Lang, err)
			return m, nil
		}
		m.CareerCursor = 0
		switch {
		case nextActive:
			m.JobModalNotice = pickLang(ru, "Job search ON — open vacancies updated.", "Поиск работы ВКЛ — список вакансий обновлён.")
		case nextOptOut:
			m.JobModalNotice = pickLang(ru, "Not looking for work — unsolicited offers muted.", "Режим «Не ищу» — сторонние офферы отключены.")
		default:
			m.JobModalNotice = pickLang(ru, "Job search paused (OFF).", "Поиск работы приостановлен (ВЫКЛ).")
		}
		return m, nil
	case "t":
		cands := ch.CandidateTracks
		if len(cands) == 0 {
			cands = []string{""}
		}
		curIdx := 0
		for i, tr := range cands {
			if tr == ch.JobSearchTargetTrack {
				curIdx = i
				break
			}
		}
		nextTrack := cands[(curIdx+1)%len(cands)]
		nextActive := ch.JobSearchActive
		notSeek := ch.NotSeekingJob
		raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
			Active:        nextActive,
			NotSeekingJob: &notSeek,
			TargetBranch:  ch.JobSearchTargetBranch,
			TargetTrack:   nextTrack,
		})
		if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.Engine.FormatCommandError(m.Lang, err)
			return m, nil
		}
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "k":
		nextBranch := modern.BranchIC
		switch ch.JobSearchTargetBranch {
		case modern.BranchIC:
			nextBranch = modern.BranchManagement
		case modern.BranchManagement:
			nextBranch = ""
		}
		notSeek := ch.NotSeekingJob
		raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
			Active:        ch.JobSearchActive,
			NotSeekingJob: &notSeek,
			TargetBranch:  nextBranch,
			TargetTrack:   ch.JobSearchTargetTrack,
		})
		if _, err := m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.Engine.FormatCommandError(m.Lang, err)
			return m, nil
		}
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "enter":
		careers := m.filteredSortedJobCareers(ch.Careers)
		if len(careers) == 0 {
			return m.handleJobSearchModalKey("h")
		}
		idx := clampInt(m.CareerCursor, 0, len(careers)-1)
		role := careers[idx]
		raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID})
		env := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw}
		prev := m.Engine.Preview(m.Lang, env)
		if !prev.Valid {
			m.JobModalNotice = prev.ErrorText
			return m, nil
		}
		m.ShowJobSearchModal = false
		m.JobModalNotice = ""
		return m, m.queuePreview(env)
	default:
		return m, nil
	}
}

// RenderJobSearchModal renders the dedicated on-demand Job Search & Vacancy Browser modal.
func (m *Model) RenderJobSearchModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	compact := height <= 25 || width < 96
	ch := m.Engine.QueryCharacter(m.Lang)
	careers := m.filteredSortedJobCareers(ch.Careers)
	if len(careers) > 0 {
		m.CareerCursor = clampInt(m.CareerCursor, 0, len(careers)-1)
	} else {
		m.CareerCursor = 0
	}

	boxW := minInt(width-4, 102)
	padV, padX := 1, 2
	if compact {
		boxW = minInt(width-2, 78)
		padV, padX = 0, 1
	}
	innerW := maxInt(boxW-2-2*padX, 40)

	minBtn := m.tr("ui.dock.minimize_btn")
	title := m.tr("ui.jobs_modal.title")
	if ch.ResidenceCityName != "" {
		title = fmt.Sprintf("%s (%s)", title, ch.ResidenceCityName)
	}

	type hitSpec struct {
		relX, relY, w int
		cb            func(*Model) tea.Cmd
	}
	var hits []hitSpec

	lines := []string{
		joinLeftRightOpt(m.Theme.PanelTitle.Render(title), m.Theme.Badge.Render(minBtn), innerW, m.Theme.ASCII),
	}
	minW := ansi.StringWidth(minBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-minW, 0), relY: 0, w: minW,
		cb: func(mod *Model) tea.Cmd {
			mod.MinimizeActiveModal()
			return nil
		},
	})

	// Filter bar row: [H: Search ...] [T: Field: ...] [K: Branch: ...]
	bwCost := 8
	if ch.Employed {
		bwCost = 12
	}
	trackLbl := ch.JobSearchTargetTrackText
	if trackLbl == "" {
		trackLbl = pickLang(ru, "Auto", "Авто")
	}
	branchLbl := pickLang(ru, "All", "Все")
	switch ch.JobSearchTargetBranch {
	case modern.BranchIC:
		branchLbl = pickLang(ru, "IC", "Спец.")
	case modern.BranchManagement:
		branchLbl = pickLang(ru, "Mgmt", "Упр.")
	}

	var huntBtn, fieldBtn, branchBtn string
	if compact {
		switch {
		case ch.JobSearchActive:
			huntBtn = pickLang(ru, "[H: Search ON]", "[H: Поиск ВКЛ]")
		case ch.NotSeekingJob:
			huntBtn = pickLang(ru, "[H: Not Looking]", "[H: Не ищу]")
		default:
			huntBtn = pickLang(ru, "[H: Search OFF]", "[H: Поиск ВЫКЛ]")
		}
		fieldBtn = fmt.Sprintf(pickLang(ru, "[T: Field: %s]", "[T: Сфера: %s]"), TruncateTail(trackLbl, 11, m.Theme.ASCII))
		branchBtn = fmt.Sprintf(pickLang(ru, "[K: Branch: %s]", "[K: Ветка: %s]"), branchLbl)
	} else {
		switch {
		case ch.JobSearchActive:
			huntBtn = fmt.Sprintf(pickLang(ru, "[H: Job Search ON +%d]", "[H: Поиск ВКЛ +%d]"), bwCost)
		case ch.NotSeekingJob:
			huntBtn = pickLang(ru, "[H: Not Looking]", "[H: Не ищу]")
		default:
			huntBtn = pickLang(ru, "[H: Job Search OFF]", "[H: Поиск ВЫКЛ]")
		}
		fieldBtn = fmt.Sprintf(pickLang(ru, "[T: Field: %s]", "[T: Сфера: %s]"), trackLbl)
		branchBtn = fmt.Sprintf(pickLang(ru, "[K: Branch: %s]", "[K: Ветка: %s]"), branchLbl)
	}

	huntStyle := m.Theme.Badge
	if ch.JobSearchActive {
		huntStyle = m.Theme.Positive
	} else if ch.NotSeekingJob {
		huntStyle = m.Theme.Muted
	}
	fieldStyle := m.Theme.Muted
	if ch.JobSearchTargetTrack != "" {
		fieldStyle = m.Theme.Badge
	}

	sortLbl := pickLang(ru, "Default", "Умолч.")
	switch m.JobSearchSortMode {
	case 1:
		sortLbl = pickLang(ru, "Salary", "Доход")
	case 2:
		sortLbl = pickLang(ru, "Elig.", "Дост.")
	}
	sortBtn := fmt.Sprintf(pickLang(ru, "[S: %s]", "[S: %s]"), sortLbl)
	eligBtn := pickLang(ru, "[E: All]", "[E: Все]")
	eligStyle := m.Theme.Muted
	if m.JobSearchEligOnly {
		eligBtn = pickLang(ru, "[E: Elig]", "[E: Дост]")
		eligStyle = m.Theme.Positive
	}

	filterRelY := len(lines)
	btnSep := "  "
	if compact {
		btnSep = " "
	}
	sepW := ansi.StringWidth(btnSep)
	fx := 0
	barBtns := []struct {
		text  string
		key   string
		style lipgloss.Style
	}{
		{huntBtn, "h", huntStyle},
		{fieldBtn, "t", fieldStyle},
		{branchBtn, "k", m.Theme.Muted},
		{sortBtn, "s", m.Theme.Badge},
		{eligBtn, "e", eligStyle},
	}
	var barRendered []string
	for _, b := range barBtns {
		bw := ansi.StringWidth(b.text)
		kCopy := b.key
		if fx < innerW {
			hits = append(hits, hitSpec{
				relX: fx, relY: filterRelY, w: minInt(bw, innerW-fx),
				cb: func(mod *Model) tea.Cmd {
					_, cmd := mod.handleJobSearchModalKey(kCopy)
					return cmd
				},
			})
		}
		barRendered = append(barRendered, b.style.Render(b.text))
		fx += bw + sepW
	}
	filterBar := strings.Join(barRendered, btnSep)
	lines = append(lines,
		FitWidth(filterBar, innerW),
		m.Theme.RuleLine(innerW),
	)

	maxRows := clampInt(height-14, 4, 11)
	if ch.JobSearchFilterHint != "" {
		maxRows = maxInt(maxRows-1, 3)
	}
	if len(careers) == 0 {
		maxRows = clampInt(height-10, 4, 12)
	}

	if len(careers) == 0 {
		ctaMsg := pickLang(ru,
			"No active vacancies listed — press [H] to start Job Search and discover open roles in your city.",
			"Список вакансий пуст — нажмите [H], чтобы запустить поиск работы и найти актуальные предложения.")
		if m.JobSearchEligOnly && len(ch.Careers) > 0 {
			ctaMsg = pickLang(ru,
				"No eligible vacancies under current filter — press [E] to show all roles.",
				"Нет подходящих вакансий по фильтру — нажмите [E], чтобы показать все.")
		} else if ch.JobSearchTargetTrack != "" {
			ctaMsg = pickLang(ru,
				fmt.Sprintf("No unlocked vacancies match %s — press [T] for Auto or [K] to change level.", ch.JobSearchTargetTrackText),
				fmt.Sprintf("В сфере «%s» пока нет открытых вакансий — нажмите [T] (Авто) или [K] для смены ветки.", ch.JobSearchTargetTrackText))
		}
		for _, wl := range WrapText(ctaMsg, innerW) {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(wl, innerW)))
		}
		lines = append(lines, "")
		if !ch.JobSearchActive || ch.JobSearchTargetTrack == "" {
			ctaRelY := len(lines)
			ctaBtn := pickLang(ru, "[H: Start Job Search]", "[H: Начать поиск работы]")
			lines = append(lines, m.Theme.Positive.Render(FitWidth(m.Icons.Bullet+ctaBtn, innerW)))
			hits = append(hits, hitSpec{
				relX: 0, relY: ctaRelY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					_, cmd := mod.handleJobSearchModalKey("h")
					return cmd
				},
			})
		} else {
			ctaRelY := len(lines)
			ctaBtn := pickLang(ru, "[T: Cycle Target Field]", "[T: Сменить сферу]")
			lines = append(lines, m.Theme.Positive.Render(FitWidth(m.Icons.Bullet+ctaBtn, innerW)))
			hits = append(hits, hitSpec{
				relX: 0, relY: ctaRelY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					_, cmd := mod.handleJobSearchModalKey("t")
					return cmd
				},
			})
		}
		for len(lines) < 3+maxRows {
			lines = append(lines, FitWidth("", innerW))
		}
	} else {
		startIdx := 0
		if m.CareerCursor >= maxRows {
			startIdx = m.CareerCursor - maxRows + 1
		}
		rendered := 0
		for i := startIdx; i < len(careers) && rendered < maxRows; i++ {
			role := careers[i]
			prefix := "  "
			if i == m.CareerCursor {
				prefix = "> "
			}
			sal := role.EstSalaryText
			if sal == "" {
				sal = fmt.Sprintf("%.1fx", role.WageMult)
			}
			gradeTag := ""
			if role.GradeBadge != "" {
				gradeTag = role.GradeBadge + " "
			}
			blocked := role.MobilityBlocked || role.DegreeBlocked || role.MajorBlocked || role.LicenseBlocked
			badgeTag := ""
			if role.MobilityBlocked {
				badgeTag = pickLang(ru, " [Unavail]", " [Недост.]")
			} else if role.GateReason != "" {
				badgeTag = " [" + role.GateReason + "]"
			} else if role.MatchBadge != "" {
				badgeTag = " [" + role.MatchBadge + "]"
			}
			rightCol := fmt.Sprintf("%s · %s", sal, role.RemoteText)
			rightW := ansi.StringWidth(rightCol)
			leftW := maxInt(innerW-rightW-2, 18)
			leftCol := TruncateTail(prefix+gradeTag+role.Name+badgeTag, leftW, m.Theme.ASCII)
			line := FitWidth(joinLeftRightOpt(leftCol, rightCol, innerW, m.Theme.ASCII), innerW)
			relY := len(lines)
			if blocked {
				if i == m.CareerCursor {
					lines = append(lines, m.Theme.Selected.Render(line))
				} else {
					lines = append(lines, m.Theme.Locked.Render(line))
				}
			} else if i == m.CareerCursor {
				lines = append(lines, m.Theme.Selected.Render(line))
			} else {
				lines = append(lines, m.Theme.Value.Render(line))
			}
			idxCopy := i
			hits = append(hits, hitSpec{
				relX: 0, relY: relY, w: innerW,
				cb: func(mod *Model) tea.Cmd {
					mod.CareerCursor = idxCopy
					_, cmd := mod.handleJobSearchModalKey("enter")
					return cmd
				},
			})
			rendered++
		}
		for rendered < maxRows {
			lines = append(lines, FitWidth("", innerW))
			rendered++
		}
		if m.CareerCursor >= 0 && m.CareerCursor < len(careers) {
			selRole := careers[m.CareerCursor]
			lines = append(lines, m.Theme.RuleLine(innerW))
			detailTitle := selRole.Name
			if selRole.GradeBadge != "" {
				detailTitle = selRole.GradeBadge + " " + detailTitle
			}
			sal := selRole.EstSalaryText
			if sal == "" {
				sal = fmt.Sprintf("%.1fx", selRole.WageMult)
			}
			degReq := pickLang(ru, "No degree req.", "Без диплома")
			if selRole.RequiredDegreeText != "" {
				degReq = selRole.RequiredDegreeText
			}
			meta1 := fmt.Sprintf("%s · %s · %s %.0f+ · %s",
				sal, selRole.RemoteText, pickLang(ru, "Edu", "Обр."), selRole.MinEducation, selRole.WorkloadText)
			meta2 := fmt.Sprintf("%s: %s", pickLang(ru, "Req", "Треб."), degReq)
			if selRole.GateReason != "" {
				meta2 += " · " + selRole.GateReason
			} else if selRole.MatchBadge != "" {
				meta2 += " · " + selRole.MatchBadge
			}
			railSt := m.Theme.RailPositive
			titleSt := m.Theme.PanelTitle
			if selRole.MobilityBlocked || selRole.DegreeBlocked || selRole.MajorBlocked || selRole.LicenseBlocked {
				railSt = m.Theme.RailWarning
				titleSt = m.Theme.Warning
			}
			lines = append(lines, RenderRailCard(detailTitle, []string{meta1, meta2}, innerW, railSt, titleSt, m.Theme.ASCII)...)
		}
	}

	if ch.JobSearchFilterHint != "" {
		lines = append(lines, WrapStyledLines(ch.JobSearchFilterHint, innerW, m.Theme.Muted)...)
	}

	lines = append(lines, m.Theme.RuleLine(innerW))
	if banner := m.renderNoticeBanner(m.JobModalNotice, innerW); banner != "" {
		lines = append(lines, banner)
	}
	closeBtn := pickLang(ru, "[Esc: Close]", "[Esc: Закрыть]")
	footRelY := len(lines)
	lines = append(lines, m.Theme.JoinLeftRight(m.Theme.Footer.Render(m.tr("ui.jobs_modal.footer")), m.Theme.Muted.Render(closeBtn), innerW))
	cw := ansi.StringWidth(closeBtn)
	hits = append(hits, hitSpec{
		relX: maxInt(innerW-cw, 0), relY: footRelY, w: cw,
		cb: func(mod *Model) tea.Cmd {
			_, cmd := mod.handleJobSearchModalKey("esc")
			return cmd
		},
	})

	modal := m.Theme.RenderModalSurface(boxW, padV, padX, false, strings.Join(lines, "\n"))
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

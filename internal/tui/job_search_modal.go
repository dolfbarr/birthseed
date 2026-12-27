package tui

import (
	"cmp"
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui/kit"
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
	m.openModal("job_search")
	m.JobModalNotice = ""
	if m.client() != nil {
		ch := m.client().QueryCharacter(m.Lang)
		if len(ch.Careers) > 0 {
			m.CareerCursor = kit.ClampInt(m.CareerCursor, 0, len(ch.Careers)-1)
		} else {
			m.CareerCursor = 0
		}
	}
}

func (m *Model) handleJobSearchModalKey(key string) (tea.Model, tea.Cmd) {
	ch := m.client().QueryCharacter(m.Lang)
	ru := m.Lang == "ru"

	switch key {
	case "tab":
		m.MinimizeActiveModal()
		return m, nil
	case "esc":
		m.popModal("job_search")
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
		m.CareerCursor = max(m.CareerCursor-5, 0)
		m.JobModalNotice = ""
		return m, nil
	case "pgdown":
		careers := m.filteredSortedJobCareers(ch.Careers)
		m.CareerCursor = min(m.CareerCursor+5, max(len(careers)-1, 0))
		m.JobModalNotice = ""
		return m, nil
	case "home":
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "end":
		careers := m.filteredSortedJobCareers(ch.Careers)
		m.CareerCursor = max(len(careers)-1, 0)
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
		if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.client().FormatCommandError(m.Lang, err)
			return m, nil
		}
		m.CareerCursor = 0
		switch {
		case nextActive:
			m.JobModalNotice = kit.PickLang(ru, "Job search ON — open vacancies updated.", "Поиск работы ВКЛ — список вакансий обновлён.")
		case nextOptOut:
			m.JobModalNotice = kit.PickLang(ru, "Not looking for work — unsolicited offers muted.", "Режим «Не ищу» — сторонние офферы отключены.")
		default:
			m.JobModalNotice = kit.PickLang(ru, "Job search paused (OFF).", "Поиск работы приостановлен (ВЫКЛ).")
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
		if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.client().FormatCommandError(m.Lang, err)
			return m, nil
		}
		m.CareerCursor = 0
		m.JobModalNotice = ""
		return m, nil
	case "k":
		nextBranch := sim.BranchIC
		switch ch.JobSearchTargetBranch {
		case sim.BranchIC:
			nextBranch = sim.BranchManagement
		case sim.BranchManagement:
			nextBranch = ""
		}
		notSeek := ch.NotSeekingJob
		raw, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{
			Active:        ch.JobSearchActive,
			NotSeekingJob: &notSeek,
			TargetBranch:  nextBranch,
			TargetTrack:   ch.JobSearchTargetTrack,
		})
		if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: raw}); err != nil {
			m.JobModalNotice = m.client().FormatCommandError(m.Lang, err)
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
		idx := kit.ClampInt(m.CareerCursor, 0, len(careers)-1)
		role := careers[idx]
		raw, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: role.DefID})
		env := kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: raw}
		prev := m.client().Preview(m.Lang, env)
		if !prev.Valid {
			m.JobModalNotice = prev.ErrorText
			return m, nil
		}
		m.popModal("job_search")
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
	ch := m.client().QueryCharacter(m.Lang)
	careers := m.filteredSortedJobCareers(ch.Careers)
	if len(careers) > 0 {
		m.CareerCursor = kit.ClampInt(m.CareerCursor, 0, len(careers)-1)
	} else {
		m.CareerCursor = 0
	}

	fm := kit.ComputeModalFrame(width, height, 102, 78)
	innerW := fm.InnerW

	title := m.tr("ui.jobs_modal.title")
	if ch.ResidenceCityName != "" {
		title = fmt.Sprintf("%s (%s)", title, ch.ResidenceCityName)
	}

	var hits []modalHitSpec
	var lines []string
	m.appendModalHeader(title, true, innerW, &lines, &hits)

	// Filter bar row: [H: Search ...] [T: Field: ...] [K: Branch: ...]
	bwCost := 8
	if ch.Employed {
		bwCost = 12
	}
	trackLbl := ch.JobSearchTargetTrackText
	if trackLbl == "" {
		trackLbl = kit.PickLang(ru, "Auto", "Авто")
	}
	branchLbl := kit.PickLang(ru, "All", "Все")
	switch ch.JobSearchTargetBranch {
	case sim.BranchIC:
		branchLbl = kit.PickLang(ru, "IC", "Спец.")
	case sim.BranchManagement:
		branchLbl = kit.PickLang(ru, "Mgmt", "Упр.")
	}

	var huntBtn, fieldBtn, branchBtn string
	if compact {
		switch {
		case ch.JobSearchActive:
			huntBtn = kit.PickLang(ru, "[H: Search ON]", "[H: Поиск ВКЛ]")
		case ch.NotSeekingJob:
			huntBtn = kit.PickLang(ru, "[H: Not Looking]", "[H: Не ищу]")
		default:
			huntBtn = kit.PickLang(ru, "[H: Search OFF]", "[H: Поиск ВЫКЛ]")
		}
		fieldBtn = fmt.Sprintf(kit.PickLang(ru, "[T: Field: %s]", "[T: Сфера: %s]"), TruncateTail(trackLbl, 11, m.Theme.ASCII))
		branchBtn = fmt.Sprintf(kit.PickLang(ru, "[K: Branch: %s]", "[K: Ветка: %s]"), branchLbl)
	} else {
		switch {
		case ch.JobSearchActive:
			huntBtn = fmt.Sprintf(kit.PickLang(ru, "[H: Job Search ON +%d]", "[H: Поиск ВКЛ +%d]"), bwCost)
		case ch.NotSeekingJob:
			huntBtn = kit.PickLang(ru, "[H: Not Looking]", "[H: Не ищу]")
		default:
			huntBtn = kit.PickLang(ru, "[H: Job Search OFF]", "[H: Поиск ВЫКЛ]")
		}
		fieldBtn = fmt.Sprintf(kit.PickLang(ru, "[T: Field: %s]", "[T: Сфера: %s]"), trackLbl)
		branchBtn = fmt.Sprintf(kit.PickLang(ru, "[K: Branch: %s]", "[K: Ветка: %s]"), branchLbl)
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

	sortLbl := kit.PickLang(ru, "Default", "Умолч.")
	switch m.JobSearchSortMode {
	case 1:
		sortLbl = kit.PickLang(ru, "Salary", "Доход")
	case 2:
		sortLbl = kit.PickLang(ru, "Elig.", "Дост.")
	}
	sortBtn := fmt.Sprintf(kit.PickLang(ru, "[S: %s]", "[S: %s]"), sortLbl)
	eligBtn := kit.PickLang(ru, "[E: All]", "[E: Все]")
	eligStyle := m.Theme.Muted
	if m.JobSearchEligOnly {
		eligBtn = kit.PickLang(ru, "[E: Elig]", "[E: Дост]")
		eligStyle = m.Theme.Positive
	}

	btnSep := "  "
	if compact {
		btnSep = " "
	}
	jobKeyCB := func(k string) func(*Model) tea.Cmd {
		return func(mod *Model) tea.Cmd { _, cmd := mod.handleJobSearchModalKey(k); return cmd }
	}
	m.renderModalActionRow([]modalActionBtn{
		{label: huntBtn, style: huntStyle, cb: jobKeyCB("h")},
		{label: fieldBtn, style: fieldStyle, cb: jobKeyCB("t")},
		{label: branchBtn, style: m.Theme.Muted, cb: jobKeyCB("k")},
		{label: sortBtn, style: m.Theme.Badge, cb: jobKeyCB("s")},
		{label: eligBtn, style: eligStyle, cb: jobKeyCB("e")},
	}, btnSep, innerW, &lines, &hits)
	lines = append(lines, m.Theme.RuleLine(innerW))

	maxRows := kit.ClampInt(height-14, 4, 11)
	if ch.JobSearchFilterHint != "" {
		maxRows = max(maxRows-1, 3)
	}
	if len(careers) == 0 {
		maxRows = kit.ClampInt(height-10, 4, 12)
	}

	if len(careers) == 0 {
		ctaMsg := kit.PickLang(ru,
			"No active vacancies listed — press [H] to start Job Search and discover open roles in your city.",
			"Список вакансий пуст — нажмите [H], чтобы запустить поиск работы и найти актуальные предложения.")

		if m.JobSearchEligOnly && len(ch.Careers) > 0 {
			ctaMsg = kit.PickLang(ru,
				"No eligible vacancies under current filter — press [E] to show all roles.",
				"Нет подходящих вакансий по фильтру — нажмите [E], чтобы показать все.")
		} else if ch.JobSearchTargetTrack != "" {
			ctaMsg = kit.PickLang(ru,
				fmt.Sprintf("No unlocked vacancies match %s — press [T] for Auto or [K] to change level.", ch.JobSearchTargetTrackText),
				fmt.Sprintf("В сфере «%s» пока нет открытых вакансий — нажмите [T] (Авто) или [K] для смены ветки.", ch.JobSearchTargetTrackText))
		}
		for _, wl := range WrapText(ctaMsg, innerW) {
			lines = append(lines, m.Theme.Muted.Render(FitWidth(wl, innerW)))
		}
		lines = append(lines, "")
		if !ch.JobSearchActive || ch.JobSearchTargetTrack == "" {
			ctaRelY := len(lines)
			ctaBtn := kit.PickLang(ru, "[H: Start Job Search]", "[H: Начать поиск работы]")
			lines = append(lines, m.Theme.Positive.Render(FitWidth(m.Icons.Bullet+ctaBtn, innerW)))
			hits = append(hits, modalHitSpec{
				relX: 0, relY: ctaRelY, w: innerW,
				cb: jobKeyCB("h"),
			})
		} else {
			ctaRelY := len(lines)
			ctaBtn := kit.PickLang(ru, "[T: Cycle Target Field]", "[T: Сменить сферу]")
			lines = append(lines, m.Theme.Positive.Render(FitWidth(m.Icons.Bullet+ctaBtn, innerW)))
			hits = append(hits, modalHitSpec{
				relX: 0, relY: ctaRelY, w: innerW,
				cb: jobKeyCB("t"),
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
				badgeTag = kit.PickLang(ru, " [Unavail]", " [Недост.]")
			} else if role.GateReason != "" {
				badgeTag = " [" + role.GateReason + "]"
			} else if role.MatchBadge != "" {
				badgeTag = " [" + role.MatchBadge + "]"
			}
			rightCol := fmt.Sprintf("%s · %s", sal, role.RemoteText)
			rightW := ansi.StringWidth(rightCol)
			leftW := max(innerW-rightW-2, 18)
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
			hits = append(hits, modalHitSpec{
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
			degReq := kit.PickLang(ru, "No degree req.", "Без диплома")
			if selRole.RequiredDegreeText != "" {
				degReq = selRole.RequiredDegreeText
			}
			meta1 := fmt.Sprintf("%s · %s · %s %.0f+ · %s",
				sal, selRole.RemoteText, kit.PickLang(ru, "Edu", "Обр."), selRole.MinEducation, selRole.WorkloadText)
			meta2 := fmt.Sprintf("%s: %s", kit.PickLang(ru, "Req", "Треб."), degReq)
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
	m.appendModalFooterActions(m.tr("ui.jobs_modal.footer"), []modalActionBtn{
		{label: kit.PickLang(ru, "[Esc: Close]", "[Esc: Закрыть]"), style: m.Theme.Muted, cb: jobKeyCB("esc")},
	}, innerW, &lines, &hits)
	return m.placeModalFrame(lines, fm, width, height, false, hits)
}

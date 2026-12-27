package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
	"birthseed/internal/tui/kit"
)

// ToggleBookMode switches the Desk Life Story pane between chronological Log and Book chapters.
func (m *Model) ToggleBookMode() {
	m.ShowBookMode = !m.ShowBookMode
	m.JournalScroll = 0
	m.setPaneOffset("desk_story", 0)
	if m.ShowBookMode && m.client() != nil {
		book := m.client().QueryLifeBook(m.Lang)
		if len(book.Chapters) > 0 {
			m.BookChapterIdx = len(book.Chapters) - 1
		} else {
			m.BookChapterIdx = 0
		}
	}
}

// OpenMemoirReader opens the full-screen Book-Style Memoir Reader modal overlay.
func (m *Model) OpenMemoirReader() {
	m.pauseForModal()
	m.openModal("memoir")
	m.MemoirScroll = 0
	m.setPaneOffset("memoir_body", 0)
	if m.client() != nil {
		book := m.client().QueryLifeBook(m.Lang)
		if len(book.Chapters) == 0 {
			m.BookChapterIdx = 0
		} else if m.BookChapterIdx < 0 || m.BookChapterIdx >= len(book.Chapters) {
			m.BookChapterIdx = len(book.Chapters) - 1
		}
	}
}

func (m *Model) resolveBiographySaveDir() string {
	if custom := strings.TrimSpace(m.BookSaveDir); custom != "" {
		return custom
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdg != "" {
		return filepath.Join(xdg, "birthseed", "biographies")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share", "birthseed", "biographies")
	}
	return filepath.Join(".", "biographies")
}

func (m *Model) memoirVoice() string {
	switch m.MemoirVoice {
	case "first_person", "second_person":
		return m.MemoirVoice
	default:
		return "third_person"
	}
}

func (m *Model) memoirScope() string {
	if m.MemoirScope == "dynasty_saga" {
		return "dynasty_saga"
	}
	return "current_life"
}

func (m *Model) memoirFormat() string {
	switch m.MemoirExportFormat {
	case "html", "json":
		return m.MemoirExportFormat
	default:
		return "md"
	}
}

// SaveBiographyToDisk atomically writes the active character's memoir in the selected voice, scope, and format under XDG biographies.
func (m *Model) SaveBiographyToDisk() (string, error) {
	if m.client() == nil {
		return "", fmt.Errorf("missing engine")
	}
	data, fname, err := m.client().ExportBiographyWithOptions(m.Lang, m.memoirFormat(), m.memoirVoice(), m.memoirScope())
	if err != nil {
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatUIError(err)})
		return "", err
	}
	dir := m.resolveBiographySaveDir()
	if mkErr := os.MkdirAll(dir, 0o750); mkErr != nil {
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(mkErr)})
		return "", mkErr
	}
	dest := filepath.Join(dir, fname)
	tmp, tmpErr := os.CreateTemp(dir, ".bio-*.tmp")
	if tmpErr != nil {
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(tmpErr)})
		return "", tmpErr
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, wErr := tmp.Write(data); wErr != nil {
		_ = tmp.Close()
		cleanup()
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(wErr)})
		return "", wErr
	}
	if cErr := tmp.Close(); cErr != nil {
		cleanup()
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(cErr)})
		return "", cErr
	}
	if chErr := os.Chmod(tmpName, 0o600); chErr != nil {
		cleanup()
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(chErr)})
		return "", chErr
	}
	if rErr := os.Rename(tmpName, dest); rErr != nil {
		cleanup()
		m.StatusMsg = m.renderCatalogStr("ui.book.save_failed", map[string]string{"Err": m.formatFileIOError(rErr)})
		return "", rErr
	}
	m.StatusMsg = m.renderCatalogStr("ui.book.saved", map[string]string{"Path": dest})
	return dest, nil
}

func (m *Model) renderCatalogStr(key string, params map[string]string) string {
	if c := m.client(); c != nil {
		return c.RenderCatalogKey(m.Lang, key, params)
	}
	return key
}

func matchesDeskChronicleCategory(entry kernel.ChronicleEntry, cat string) bool {
	switch cat {
	case "", "all":
		return !kernel.IsWorldNewsEntry(entry)
	case "everything":
		return true
	case "career":
		return !kernel.IsWorldNewsEntry(entry) && (entry.Category == "career" || entry.Category == "education" || entry.Category == "study" || entry.Category == "tech" || entry.Category == "creative")
	case "finance":
		return !kernel.IsWorldNewsEntry(entry) && (entry.Category == "finance" || entry.Category == "market" || entry.Category == "economy" || entry.Category == "business" || entry.Category == "item" || entry.Category == "autopilot" || entry.Category == "housing" || entry.Category == "wealth")
	case "family":
		return !kernel.IsWorldNewsEntry(entry) && (entry.Category == "family" || entry.Category == "social" || entry.Category == "life" || entry.Category == "hobby" || entry.Category == "culture")
	case "health":
		return !kernel.IsWorldNewsEntry(entry) && entry.Category == "health"
	case "world":
		return kernel.IsWorldNewsEntry(entry)
	default:
		return !kernel.IsWorldNewsEntry(entry) && entry.Category == cat
	}
}

func (m *Model) chroniclePageSeqs(category string, offset, limit int) []uint64 {
	if m.client() == nil {
		return nil
	}
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 25
	}
	all := m.client().StateChronicleSince(0)
	var matched []uint64
	for i := len(all) - 1; i >= 0; i-- {
		if matchesDeskChronicleCategory(all[i], category) {
			matched = append(matched, all[i].Seq)
		}
	}
	if offset >= len(matched) {
		return nil
	}
	end := min(offset+limit, len(matched))
	return matched[offset:end]
}

func (m *Model) selectedChronicleSeq() uint64 {
	seqs := m.chroniclePageSeqs(m.ChronicleCategory, m.ChroniclePageOffset, 25)
	if len(seqs) == 0 {
		return 0
	}
	idx := kit.ClampInt(m.ChronicleCursor, 0, len(seqs)-1)
	return seqs[idx]
}

type wireOverviewQuerier interface {
	WireOverview(lang, timelineID string) wire.OverviewDTO
}

func (m *Model) starredChronicleSeqs() []uint64 {
	if q, ok := m.client().(wireOverviewQuerier); ok {
		return q.WireOverview(m.Lang, m.ActiveTimelineID).StarredChronicleSeqs
	}
	if m.Engine != nil {
		return m.Engine.WireOverview(m.Lang, m.ActiveTimelineID).StarredChronicleSeqs
	}
	return nil
}

// ToggleStarSelectedChronicle stars or unstars the currently selected Chronicle entry via sim.CmdToggleStarChronicle.
func (m *Model) ToggleStarSelectedChronicle() bool {
	if m.client() == nil {
		return false
	}
	seq := m.selectedChronicleSeq()
	if seq == 0 {
		m.SetToast(m.tr("ui.v2232.chron_no_selection"), ToastWarning)
		return false
	}
	wasStarred := slices.Contains(m.starredChronicleSeqs(), seq)
	raw, err := sim.MarshalPayload(sim.ToggleStarChroniclePayload{Seq: seq})
	if err != nil {
		return false
	}
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdToggleStarChronicle, Payload: raw}); err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
		return false
	}
	if wasStarred {
		m.SetToast(m.tr("ui.v2232.chron_unstarred"), ToastInfo)
	} else {
		m.SetToast(m.tr("ui.v2232.chron_starred"), ToastSuccess)
	}
	return true
}

// OpenNotePrompt opens the inline Personal Memoir Note input bar.
func (m *Model) OpenNotePrompt() {
	m.pauseForModal()
	m.NotePromptActive = true
	m.NotePromptInput = ""
	m.NotePromptTargetSeq = m.selectedChronicleSeq()
}

// SubmitNotePrompt submits the inline Personal Memoir Note via sim.CmdAddJournalNote.
func (m *Model) SubmitNotePrompt() error {
	text := strings.TrimSpace(m.NotePromptInput)
	m.NotePromptActive = false
	m.NotePromptInput = ""
	if text == "" || m.client() == nil {
		return nil
	}
	raw, err := sim.MarshalPayload(sim.AddJournalNotePayload{
		Text: text,
		Seq:  m.NotePromptTargetSeq,
	})
	if err != nil {
		return err
	}
	if _, err := m.client().Apply(kernel.CommandEnvelope{Type: sim.CmdAddJournalNote, Payload: raw}); err != nil {
		m.SetToast(m.client().FormatCommandError(m.Lang, err), ToastWarning)
		return err
	}
	m.SetToast(m.tr("ui.v2232.memoir_note_saved"), ToastSuccess)
	return nil
}

func (m *Model) handleNotePromptKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		m.Quitting = true
		return m, tea.Quit
	case tea.KeyEsc:
		m.NotePromptActive = false
		m.NotePromptInput = ""
		return m, m.maybeResumeAutoPlay()
	case tea.KeyEnter:
		_ = m.SubmitNotePrompt()
		return m, m.maybeResumeAutoPlay()
	case tea.KeyBackspace, tea.KeyCtrlH:
		runes := []rune(m.NotePromptInput)
		if len(runes) > 0 {
			m.NotePromptInput = string(runes[:len(runes)-1])
		}
		return m, nil
	case tea.KeySpace:
		if len([]rune(m.NotePromptInput)) < 240 {
			m.NotePromptInput += " "
		}
		return m, nil
	case tea.KeyRunes:
		if msg.Alt || isMouseEscapeFragment(msg.Runes, msg.Paste) {
			return m, nil
		}
		if len(msg.Runes) > 0 && len([]rune(m.NotePromptInput))+len(msg.Runes) <= 240 {
			m.NotePromptInput += string(msg.Runes)
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) handleMemoirReaderKey(key string) (tea.Model, tea.Cmd) {
	book := m.cachedLifeBook()
	totalChapters := len(book.Chapters)
	switch key {
	case "esc":
		m.popModal("memoir")
		return m, m.maybeResumeAutoPlay()
	case "l":
		m.ToggleLang()
	case "v":
		switch m.memoirVoice() {
		case "third_person":
			m.MemoirVoice = "first_person"
		case "first_person":
			m.MemoirVoice = "second_person"
		default:
			m.MemoirVoice = "third_person"
		}
		m.MemoirScroll = 0
		m.setPaneOffset("memoir_body", 0)
	case "g":
		if m.memoirScope() == "dynasty_saga" {
			m.MemoirScope = "current_life"
		} else {
			m.MemoirScope = "dynasty_saga"
		}
		m.BookChapterIdx = 0
		m.MemoirScroll = 0
		m.setPaneOffset("memoir_body", 0)
	case "f":
		switch m.memoirFormat() {
		case "md":
			m.MemoirExportFormat = "html"
		case "html":
			m.MemoirExportFormat = "json"
		default:
			m.MemoirExportFormat = "md"
		}
	case "s", "e":
		_, _ = m.SaveBiographyToDisk()
	case "m":
		m.OpenNotePrompt()
		return m, nil
	case "up":
		m.scrollPane("memoir_body", -1, m.maxOffsetForPane("memoir_body"))
		m.MemoirScroll = m.PaneScroll["memoir_body"]
	case "down":
		m.scrollPane("memoir_body", 1, m.maxOffsetForPane("memoir_body"))
		m.MemoirScroll = m.PaneScroll["memoir_body"]
	case "pgup":
		m.scrollPane("memoir_body", -8, m.maxOffsetForPane("memoir_body"))
		m.MemoirScroll = m.PaneScroll["memoir_body"]
	case "pgdown", "pgdn":
		m.scrollPane("memoir_body", 8, m.maxOffsetForPane("memoir_body"))
		m.MemoirScroll = m.PaneScroll["memoir_body"]
	case "left", "shift+tab":
		if totalChapters > 0 {
			if m.BookChapterIdx > 0 {
				m.BookChapterIdx--
			} else {
				m.BookChapterIdx = totalChapters - 1
			}
			m.MemoirScroll = 0
			m.setPaneOffset("memoir_body", 0)
		}
	case "right", "tab":
		if totalChapters > 0 {
			m.BookChapterIdx = (m.BookChapterIdx + 1) % totalChapters
			m.MemoirScroll = 0
			m.setPaneOffset("memoir_body", 0)
		}
	}
	return m, nil
}

// RenderMemoirReaderModal renders the full-screen Book-Style Memoir Reader overlay with
// chapter TOC (on >=96w desktops), literary prose paragraphs, epilogue, and Save Biography action.
func (m *Model) RenderMemoirReaderModal(width, height int) string {
	m.clearHits()
	ru := m.Lang == "ru"
	boxW := kit.ClampInt(width-4, 52, 114)
	boxH := kit.ClampInt(height-2, 18, 42)
	compact := width < 96 || height < 28
	padX, padY := 2, 1
	if width < 88 || height < 26 {
		padX, padY = 1, 0
	}
	innerW := max(boxW-2-2*padX, 42)
	rule := m.Theme.RuleLine(innerW)

	book := wire.LifeBookDTO{}
	if m.client() != nil {
		book = m.cachedLifeBook()
	}

	saveBtn := m.tr("ui.book.btn_save")
	voiceLbl := kit.PickLang(ru, "3rd", "3-е л.")
	switch m.memoirVoice() {
	case "first_person":
		voiceLbl = kit.PickLang(ru, "1st", "1-е л.")
	case "second_person":
		voiceLbl = kit.PickLang(ru, "2nd", "2-е л.")
	}
	scopeLbl := kit.PickLang(ru, "This Life", "Эта жизнь")
	if m.memoirScope() == "dynasty_saga" {
		scopeLbl = kit.PickLang(ru, "Dynasty Saga", "Сага рода")
	}
	ctrlBadge := fmt.Sprintf("[V:%s] [G:%s] [F:%s] ", voiceLbl, scopeLbl, strings.ToUpper(m.memoirFormat()))
	hdrLeft := m.Theme.Brand.Render("BIRTHSEED") + "  " + m.Theme.PanelTitle.Render(TruncateTail(book.Title, max(innerW-28, 18), m.Theme.ASCII))
	if book.Title == "" {
		hdrLeft = m.Theme.Brand.Render("BIRTHSEED") + "  " + m.Theme.PanelTitle.Render(m.tr("ui.book.title"))
	}
	hdrLine := joinLeftRightOpt(hdrLeft, m.Theme.Positive.Render(saveBtn), innerW, m.Theme.ASCII)
	subText := book.Subtitle
	if subText != "" {
		subText = ctrlBadge + "· " + subText
	} else {
		subText = ctrlBadge
	}
	subLine := m.Theme.Muted.Render(TruncateTail(subText, innerW, m.Theme.ASCII))

	totalChap := len(book.Chapters)
	var bodyBlock string
	var tocPaneH, bodyPaneH, tocMaxOff, bodyMaxOff int
	var tocRelHits []clickRegion
	var tocW, rightW int
	var prevArrowW, nextArrowW int
	var hasHeaderNav bool

	availH := max(boxH-2-2*padY-6, 6)
	if totalChap == 0 {
		emptyLines := WrapStyledLines(m.tr("ui.book.empty"), innerW, m.Theme.Muted)
		bodyBlock = strings.Join(emptyLines, "\n")
	} else {
		m.BookChapterIdx = kit.ClampInt(m.BookChapterIdx, 0, totalChap-1)
		sel := book.Chapters[m.BookChapterIdx]

		buildChapterBody := func(w int) []string {
			var lines []string
			chapHdr := fmt.Sprintf("%s %d/%d · %s", kit.PickLang(ru, "Chapter", "Глава"), sel.Number, totalChap, sel.Title)
			if sel.Generation > 0 {
				tag := fmt.Sprintf("[G%d]", sel.Generation)
				if sel.IsPreHistory {
					tag = fmt.Sprintf("[G%d·%s]", sel.Generation, kit.PickLang(ru, "Pre", "До"))
				}
				chapHdr = tag + " " + chapHdr
			}
			lines = append(lines, ClampLine(m.Theme.PanelTitle.Render(TruncateTail(chapHdr, w, m.Theme.ASCII)), w))
			metaTxt := fmt.Sprintf("%d–%d · %s %d–%d", sel.StartYear, sel.EndYear, kit.PickLang(ru, "Ages", "Возраст"), sel.StartAge, sel.EndAge)
			if sel.City != "" {
				metaTxt += " · " + sel.City
			}
			lines = append(lines, ClampLine(m.Theme.Muted.Render(TruncateTail(metaTxt, w, m.Theme.ASCII)), w))
			if len(sel.Highlights) > 0 {
				var hlParts []string
				for _, h := range sel.Highlights {
					hlParts = append(hlParts, fmt.Sprintf("%s: %s", h.Label, h.Value))
				}
				lines = append(lines, WrapStyledLines(strings.Join(hlParts, " · "), w, m.Theme.Badge)...)
			}
			lines = append(lines, "")
			for _, p := range sel.Paragraphs {
				style := m.Theme.Value
				toneMark := ""
				switch {
				case p.IsBridge:
					style = m.Theme.Muted
				case p.Tone == "good" || p.Tone == "positive":
					style = m.Theme.Positive
					toneMark = m.Icons.Good
				case p.Tone == "bad" || p.Tone == "negative":
					style = m.Theme.Negative
					toneMark = m.Icons.Bad
				case p.Tone == "warning":
					style = m.Theme.Warning
					toneMark = "! "
				}
				if toneMark != "" {
					lines = append(lines, RenderWrappedBullet(toneMark, p.Text, w, style, style)...)
				} else {
					lines = append(lines, WrapStyledLines(p.Text, w, style)...)
				}
				lines = append(lines, "")
			}
			if m.BookChapterIdx == totalChap-1 && book.Epilogue != "" {
				lines = append(lines, m.Theme.RuleLine(min(w, 32)))
				epHdr := kit.PickLang(ru, "Epilogue", "Эпилог")
				lines = append(lines, ClampLine(m.Theme.SectionHeader.Render(epHdr), w))
				lines = append(lines, WrapStyledLines(book.Epilogue, w, m.Theme.Muted)...)
			}
			return lines
		}

		if compact {
			hasHeaderNav = true
			prevArrow := "[<]"
			nextArrow := "[>]"
			prevArrowW = ansi.StringWidth(prevArrow)
			nextArrowW = ansi.StringWidth(nextArrow)
			navMid := fmt.Sprintf(" %s %d/%d ", kit.PickLang(ru, "Chapter", "Глава"), m.BookChapterIdx+1, totalChap)
			navLine := joinLeftRightOpt(
				m.Theme.Badge.Render(prevArrow)+m.Theme.Muted.Render(navMid),
				m.Theme.Badge.Render(nextArrow),
				innerW,
				m.Theme.ASCII,
			)
			bodyPaneH = max(availH-2, 4)
			proseLines := buildChapterBody(innerW - 1)
			var actOff int
			bodyRendered, _, maxOff, actOff := RenderScrollablePane(ScrollablePane{
				ID:       "memoir_body",
				Width:    innerW,
				Height:   bodyPaneH,
				Lines:    proseLines,
				Offset:   m.MemoirScroll,
				ShowRail: true,
			}, m.Theme)
			m.MemoirScroll = actOff
			m.setPaneOffset("memoir_body", actOff)
			bodyMaxOff = maxOff
			bodyBlock = navLine + "\n" + bodyRendered
		} else {
			tocW = min(max(innerW*34/100, 26), 38)
			rightW = max(innerW-tocW-3, 28)
			tocPaneH = max(availH-1, 6)
			bodyPaneH = availH

			var tocLines []string
			var tocHits []PaneHit
			tocInnerW := max(tocW-1, 14)
			for i, ch := range book.Chapters {
				prefix := "  "
				style := m.Theme.Value
				if i == m.BookChapterIdx {
					prefix = "> "
					style = m.Theme.Selected
				}
				label := fmt.Sprintf("%s%d. %s", prefix, ch.Number, ch.Title)
				years := fmt.Sprintf("(%d–%d)", ch.StartYear, ch.EndYear)
				row := FitWidth(joinLeftRightOpt(label, years, tocInnerW, m.Theme.ASCII), tocInnerW)
				idxCopy := i
				tocHits = append(tocHits, PaneHit{
					LineIdx: len(tocLines),
					X1:      0,
					X2:      max(tocInnerW-1, 0),
					Target: func(mod *Model) tea.Cmd {
						mod.BookChapterIdx = idxCopy
						mod.MemoirScroll = 0
						mod.setPaneOffset("memoir_body", 0)
						return nil
					},
				})
				tocLines = append(tocLines, style.Render(row))
			}

			var tocActOff int
			var tocRendered string
			tocRendered, tocRelHits, tocMaxOff, tocActOff = RenderScrollablePane(ScrollablePane{
				ID:       "memoir_toc",
				Width:    tocW,
				Height:   tocPaneH,
				Lines:    tocLines,
				Hits:     tocHits,
				Offset:   m.PaneScroll["memoir_toc"],
				ShowRail: true,
			}, m.Theme)
			m.setPaneOffset("memoir_toc", tocActOff)

			tocHeader := ClampLine(m.Theme.SectionHeader.Render(m.tr("ui.book.toc")), tocW)
			leftCol := lipgloss.NewStyle().Width(tocW).Render(tocHeader + "\n" + tocRendered)

			proseLines := buildChapterBody(max(rightW-1, 18))
			var bodyActOff int
			var bodyRendered string
			bodyRendered, _, bodyMaxOff, bodyActOff = RenderScrollablePane(ScrollablePane{
				ID:       "memoir_body",
				Width:    rightW,
				Height:   bodyPaneH,
				Lines:    proseLines,
				Offset:   m.MemoirScroll,
				ShowRail: true,
			}, m.Theme)
			m.MemoirScroll = bodyActOff
			m.setPaneOffset("memoir_body", bodyActOff)

			colSep := " │ "
			if m.Theme.ASCII {
				colSep = " | "
			}
			rightCol := lipgloss.NewStyle().Width(rightW).Render(bodyRendered)
			bodyBlock = lipgloss.JoinHorizontal(lipgloss.Top, leftCol, colSep, rightCol)
		}
	}

	footerText := m.tr("ui.book.footer") + m.tr("ui.v2232.memoir_footer_note")
	footerLine := m.Theme.Footer.Render(TruncateTail(footerText, innerW, m.Theme.ASCII))
	if m.NotePromptActive {
		noteBar := fmt.Sprintf("%s %s_ %s",
			m.tr("ui.v2232.memoir_note_prefix"),
			m.NotePromptInput,
			m.tr("ui.v2232.memoir_note_hint"))
		footerLine = m.Theme.Selected.Render(FitWidth(TruncateTail(noteBar, innerW, m.Theme.ASCII), innerW))
	}
	allLines := []string{
		ClampLine(hdrLine, innerW),
		subLine,
		rule,
		bodyBlock,
		rule,
		footerLine,
	}
	if m.StatusMsg != "" {
		allLines = append(allLines, m.Theme.Positive.Render(TruncateTail(m.StatusMsg, innerW, m.Theme.ASCII)))
	}

	modal := m.Theme.RenderModalSurface(boxW, padY, padX, false, strings.Join(allLines, "\n"))
	placed := lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)

	modalW := lipgloss.Width(modal)
	modalH := lipgloss.Height(modal)
	startX := max((width-modalW)/2, 0)
	startY := max((height-modalH)/2, 0)
	contentX := startX + 1 + padX
	hdrY := startY + 1 + padY

	// Save Biography button hit rect in header top-right.
	saveW := ansi.StringWidth(saveBtn)
	m.addHit(contentX+max(innerW-saveW, 0), hdrY, contentX+innerW-1, hdrY, func(mod *Model) tea.Cmd {
		_, _ = mod.SaveBiographyToDisk()
		return nil
	})

	bodyStartY := hdrY + 3
	if totalChap > 0 {
		if compact {
			if hasHeaderNav {
				m.addHit(contentX, bodyStartY, contentX+max(prevArrowW-1, 0), bodyStartY, func(mod *Model) tea.Cmd {
					if mod.BookChapterIdx > 0 {
						mod.BookChapterIdx--
					} else {
						mod.BookChapterIdx = totalChap - 1
					}
					mod.MemoirScroll = 0
					mod.setPaneOffset("memoir_body", 0)
					return nil
				})
				m.addHit(contentX+max(innerW-nextArrowW, 0), bodyStartY, contentX+innerW-1, bodyStartY, func(mod *Model) tea.Cmd {
					mod.BookChapterIdx = (mod.BookChapterIdx + 1) % totalChap
					mod.MemoirScroll = 0
					mod.setPaneOffset("memoir_body", 0)
					return nil
				})
			}
			m.registerPaneRect("memoir_body", contentX, bodyStartY+1, contentX+innerW-1, bodyStartY+max(bodyPaneH, 1), bodyMaxOff)
		} else {
			tocY := bodyStartY + 1
			m.registerPaneHits(contentX, tocY, tocRelHits)
			m.registerPaneRect("memoir_toc", contentX, tocY, contentX+max(tocW-1, 0), tocY+max(tocPaneH-1, 0), tocMaxOff)
			rx := contentX + tocW + 3
			m.registerPaneRect("memoir_body", rx, bodyStartY, rx+max(rightW-1, 0), bodyStartY+max(bodyPaneH-1, 0), bodyMaxOff)
		}
	}

	return ClampFrame(placed, width, height)
}

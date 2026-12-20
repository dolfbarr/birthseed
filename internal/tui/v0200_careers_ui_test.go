package tui_test

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

func TestV0200FacultiesJobSearchTracksActionsAndHobbiesUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20010, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       22,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   10_000_000,
		StartingEducation: 70,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{
				Discipline: modern.HobbyEsports, Domain: modern.HobbyDomainTech,
				Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive,
				Skill: 88, Active: true, BandwidthCost: 12,
			},
			{
				Discipline: modern.HobbyFilmmaking, Domain: modern.HobbyDomainArts,
				Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual,
				Skill: 70, Active: true, BandwidthCost: 6,
			},
			{
				Discipline: modern.HobbyCulinary, Domain: modern.HobbyDomainArts,
				Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual,
				Skill: 68, Active: false, BandwidthCost: 6,
			},
		},
		PublishedWorks:    2,
		CompetitionMedals: 1,
	})

	m := tui.NewModel(eng, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	m.CloseModal("launch_fork")
	m.ActiveTab = tui.TabDesk
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	viewports := []struct{ w, h int }{{120, 36}, {80, 24}}

	// 1. EducationModal scrolled to last Bachelor's faculty (18/18; medicine_clinical is Masters/Professional/PhD only).
	m.OpenEducationModal()
	m.EduStep = 1
	m.EduFacultyCursor = 17
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			frame := m.RenderFrame()
			assertFrameGeometry(t, "v0200_edu_18_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			if !strings.Contains(plain, "18/18") {
				t.Fatalf("expected 18/18 counter in EducationModal (%s %dx%d):\n%s", lang, vp.w, vp.h, plain)
			}
			wantFac := "Hospitality"
			if lang == "ru" {
				wantFac = "Гостеприимство"
			}
			if !strings.Contains(plain, wantFac) {
				t.Fatalf("expected %q in EducationModal (%s %dx%d):\n%s", wantFac, lang, vp.w, vp.h, plain)
			}
		}
	}
	m.CloseModal("education")

	// 2. JobSearchModal [T] cycling across all 23 CanonicalCareerTracks + 7 new tracks visible.
	m.OpenJobSearchModal()
	m.Update(keyRune('h')) // enable JobSearchActive
	seenTracks := make(map[string]bool)
	ch0 := eng.QueryCharacter("en")
	if len(ch0.CandidateTracks) < 24 {
		t.Fatalf("expected >= 24 CandidateTracks (Auto + 23 tracks), got %d", len(ch0.CandidateTracks))
	}
	for i := 0; i < len(ch0.CandidateTracks); i++ {
		m.Update(keyRune('t'))
		chCur := eng.QueryCharacter("en")
		if chCur.JobSearchTargetTrack != "" {
			seenTracks[chCur.JobSearchTargetTrack] = true
		}
		if slices.Contains([]string{"hospitality", "trades", "media", "public_safety", "military", "agritech", "esports"}, chCur.JobSearchTargetTrack) {
			for _, vp := range viewports {
				m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
				for _, lang := range []string{"en", "ru"} {
					m.Lang = lang
					frame := m.RenderFrame()
					assertFrameGeometry(t, "v0200_jobs_"+chCur.JobSearchTargetTrack+"_"+lang, frame, vp.w, vp.h)
				}
			}
		}
	}
	for _, wantTrack := range []string{"hospitality", "trades", "media", "public_safety", "military", "agritech", "esports"} {
		if !seenTracks[wantTrack] {
			t.Fatalf("JobSearchModal [T] cycle never visited track %q (seen=%v)", wantTrack, seenTracks)
		}
	}
	m.CloseModal("job_search")

	// 3. ActionsHub shows 19 faculties and new hobby entries cleanly.
	m.Lang = "en"
	m.OpenActionsHub()
	hubEN := eng.QueryActionsHub("en", sim.ActionHubContext{})
	hubRU := eng.QueryActionsHub("ru", sim.ActionHubContext{})
	saw19EN, saw19RU := false, false
	hobbiesFound := 0
	for _, cat := range hubEN.Categories {
		for _, a := range cat.Actions {
			if a.ID == "education:open_university" && strings.Contains(a.Title, "19") && strings.Contains(a.Subtitle, "19") {
				saw19EN = true
			}
			if a.ID == "wellness:hobby_esports" || a.ID == "wellness:hobby_filmmaking_streaming" || a.ID == "wellness:hobby_culinary" {
				hobbiesFound++
			}
		}
	}
	for _, cat := range hubRU.Categories {
		for _, a := range cat.Actions {
			if a.ID == "education:open_university" && strings.Contains(a.Title, "19") && strings.Contains(a.Subtitle, "19") {
				saw19RU = true
			}
		}
	}
	if !saw19EN || !saw19RU || hobbiesFound != 3 {
		t.Fatalf("ActionsHub missing v0.20.0 updates: en19=%v ru19=%v newHobbies=%d", saw19EN, saw19RU, hobbiesFound)
	}
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			assertFrameGeometry(t, "v0200_hub_"+lang, m.RenderFrame(), vp.w, vp.h)
		}
	}
	m.CloseModal("actions_hub")

	// 4. Inspector Drawer displays esports, filmmaking_streaming, and culinary cleanly in EN/RU.
	m.ShowDrawer = true
	for _, vp := range viewports {
		m.Update(tea.WindowSizeMsg{Width: vp.w, Height: vp.h})
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			m.PaneScroll = map[string]int{"inspect_drawer": 15}
			frame := m.RenderFrame()
			assertFrameGeometry(t, "v0200_drawer_hobbies_"+lang, frame, vp.w, vp.h)
			plain := ansi.Strip(frame)
			wantTokens := []string{"Esports", "Filmmaking", "Culinary"}
			if lang == "ru" {
				wantTokens = []string{"Киберспорт", "Киносъёмка", "Кулинария"}
			}
			for _, wantTok := range wantTokens {
				if !strings.Contains(plain, wantTok) {
					t.Fatalf("expected %q in Inspector Drawer (%s %dx%d):\n%s", wantTok, lang, vp.w, vp.h, plain)
				}
			}
		}
	}
}

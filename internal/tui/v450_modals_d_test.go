package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV450ClusterDCrimeStatusAgencyCredentialsDatingEducation(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450301)

	// 1. Crime modal: Street (0), Syndicate (1), Civil (2), plus prison routine.
	m.OpenCrimeModal()
	for _, k := range []string{"down", "up", "r", "m", "n", "l", "e", "1", "2", "enter", "v", "v", "v"} {
		_, _ = m.handleCrimeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("crime") {
			m.OpenCrimeModal()
		}
	}
	// Syndicate tab (1).
	m.CrimeTab = 1
	for _, k := range []string{"down", "up", "j", "f", "p", "r", "t", "u", "d", "c", "b", "o", "w", "enter"} {
		_, _ = m.handleCrimeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("crime") {
			m.OpenCrimeModal()
			m.CrimeTab = 1
		}
	}
	// Civil tab (2).
	m.OpenCivilCourtModal()
	for _, k := range []string{"down", "up", "pgdown", "pgup", "c", "enter"} {
		_, _ = m.handleCrimeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("crime") {
			m.OpenCivilCourtModal()
		}
	}
	for _, tab := range []int{0, 1, 2} {
		m.CrimeTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderCrimeModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderCrimeModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.applyPrisonRoutineChoice("study")
	m.CloseModal("preview")
	m.OpenCrimeModal()
	_, _ = m.handleCrimeModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleCrimeModalKey("esc")

	// 2. Status modal: all 5 tabs (0..4) + keys + wide/compact + EN/RU.
	m.OpenStatusModal(0)
	for _, k := range []string{"1", "2", "3", "4", "5", "left", "right", "down", "up", "pgdown", "pgup", "end", "home", "a", "b", "c", "d", "e", "f", "enter", "v", "v", "v"} {
		_, _ = m.handleStatusModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("status_inspector") {
			m.OpenStatusModal(0)
		}
	}
	for tab := 0; tab < statusModalTabCount; tab++ {
		m.StatusModalTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderStatusModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderStatusModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleStatusModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleStatusModalKey("esc")

	// 3. Agency Rhythm modal: all 4 tabs (0..3) + GoalBuilder.
	m.OpenAgencyRhythmModal(0)
	for _, k := range []string{"down", "up", "c", "d", "a"} {
		_, _ = m.handleAgencyRhythmModalKey(k)
	}
	// Now in GoalBuilder mode (or force it).
	m.AgencyGoalBuilder = true
	for _, k := range []string{"down", "up", "right", "left", "d", "enter"} {
		_, _ = m.handleAgencyRhythmModalKey(k)
	}
	m.AgencyGoalBuilder = true
	_ = m.RenderAgencyRhythmModal(120, 36)
	_, _ = m.handleAgencyRhythmModalKey("esc") // exits builder
	// Tab 1 (Vows), Tab 2 (40-block rhythm), Tab 3 (Rituals).
	for _, k := range []string{"2", "down", "up", "r", "enter", "3", "down", "up", "right", "left", "0", "r", "enter", "4", "down", "up", "space", "enter"} {
		_, _ = m.handleAgencyRhythmModalKey(k)
	}
	for tab := 0; tab < 4; tab++ {
		m.AgencyTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderAgencyRhythmModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderAgencyRhythmModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleAgencyRhythmModalKey("esc")

	// 4. Credentials modal: all 3 tabs + keys + render EN/RU wide/compact.
	m.OpenCredentialsModal()
	for _, k := range []string{"1", "2", "3", "left", "right", "down", "up", "pgdown", "pgup", "end", "home", "a", "enter"} {
		_, _ = m.handleCredentialsModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("credentials") {
			m.OpenCredentialsModal()
		}
	}
	for tab := 0; tab < 3; tab++ {
		m.CredTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderCredentialsModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderCredentialsModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleCredentialsModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleCredentialsModalKey("esc")

	// 5. Dating modal: all 12 rows + toggle/boost/commit + render EN/RU wide/compact.
	m.OpenDatingModal()
	for row := 0; row < datingModalRowCount; row++ {
		m.DatingModalCursor = row
		_, _ = m.handleDatingModalKey("right")
		_, _ = m.handleDatingModalKey("left")
		_, _ = m.handleDatingModalKey("space")
	}
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "s", "b", "enter"} {
		_, _ = m.handleDatingModalKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderDatingModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderDatingModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleDatingModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleDatingModalKey("esc")

	// 6. Education modal: all 4 steps (0..3) + destination cycling + minor + paymode + render EN/RU wide/compact.
	m.OpenEducationModal()
	for _, k := range []string{"c", "]", "[", "down", "up", "pgdown", "pgup", "end", "home", "right", "down", "right", "down", "right", "m", "f", "f", "enter"} {
		_, _ = m.handleEducationModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("education") {
			m.OpenEducationModal()
		}
	}
	for step := 0; step < 4; step++ {
		m.EduStep = step
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderEducationModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderEducationModal step=%d %s %v", step, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleEducationModalKey("left")
	_, _ = m.handleEducationModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleEducationModalKey("esc")
	_ = eng
}

func TestV450ClusterDSecretsTravelWeddingMobilityFamilyPlanIdentityTree(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450302)

	// 1. Secrets modal: all 3 tabs + all action keys + EN/RU.
	m.OpenSecretsModal()
	for _, tabKey := range []string{"1", "2", "3"} {
		_, _ = m.handleSecretsModalKey(tabKey)
		for _, k := range []string{"down", "up", "o", "n", "d", "c", "b", "k", "s", "p", "e", "x"} {
			_, _ = m.handleSecretsModalKey(k)
			m.CloseModal("preview")
			if !m.HasModal("secrets") {
				m.OpenSecretsModal()
				_, _ = m.handleSecretsModalKey(tabKey)
			}
		}
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			if out := ansi.Strip(m.RenderSecretsModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty RenderSecretsModal tab=%s %s", tabKey, lang)
			}
		}
		m.Lang = "en"
	}
	_, _ = m.handleSecretsModalKey("left")
	_, _ = m.handleSecretsModalKey("right")
	_, _ = m.handleSecretsModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleSecretsModalKey("esc")

	// 2. Wedding & Travel modals.
	m.OpenWeddingModal(0)
	for row := 0; row < weddingModalRowCount; row++ {
		m.WeddingCursor = row
		_, _ = m.handleWeddingModalKey("right")
		_, _ = m.handleWeddingModalKey("left")
		_, _ = m.handleWeddingModalKey("space")
	}
	_, _ = m.handleWeddingModalKey("down")
	_, _ = m.handleWeddingModalKey("up")
	_, _ = m.handleWeddingModalKey("enter")
	m.CloseModal("preview")
	m.OpenWeddingModal(0)
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderWeddingModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderWeddingModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleWeddingModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleWeddingModalKey("esc")

	m.OpenTravelModal("")
	for _, k := range []string{"down", "up", "1", "2", "3", "left", "right", "[", "]", "c", "enter"} {
		_, _ = m.handleTravelModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("travel") {
			m.OpenTravelModal("")
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderTravelModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderTravelModal %s %v", lang, vp)
			}
		}
	}
	for _, c := range []string{"solo", "partner", "family", "other"} {
		_ = localizedTripCompanionsLabel(c, false)
		_ = localizedTripCompanionsLabel(c, true)
	}
	m.Lang = "en"
	_, _ = m.handleTravelModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleTravelModalKey("esc")

	// 3. Mobility modal: sections 0 & 1 + country cycling + enter.
	m.OpenMobilityModal("")
	for _, k := range []string{"1", "down", "up", "enter", "2", "down", "up", "enter", "]", "[", "left", "right"} {
		_, _ = m.handleMobilityModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("mobility") {
			m.OpenMobilityModal("")
		}
	}
	for sec := 0; sec < 2; sec++ {
		m.MobilitySection = sec
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderMobilityModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderMobilityModal sec=%d %s %v", sec, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleMobilityModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleMobilityModalKey("esc")

	// 4. Family Plan modal: all 7 rows (0..6).
	m.OpenFamilyPlanModal()
	for row := 0; row < familyPlanModalRowCount; row++ {
		m.FamilyPlanModalCursor = row
		_, _ = m.handleFamilyPlanModalKey("right")
		_, _ = m.handleFamilyPlanModalKey("left")
		_, _ = m.handleFamilyPlanModalKey("enter")
		m.CloseModal("preview")
		if !m.HasModal("family_plan") {
			m.OpenFamilyPlanModal()
		}
	}
	_, _ = m.handleFamilyPlanModalKey("down")
	_, _ = m.handleFamilyPlanModalKey("up")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderFamilyPlanModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderFamilyPlanModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleFamilyPlanModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleFamilyPlanModalKey("esc")

	// 5. Identity modal: all 11 rows (0..10).
	m.OpenIdentityModal()
	for row := 0; row < identityModalRowCount; row++ {
		m.IdentityModalCursor = row
		_, _ = m.handleIdentityModalKey("right")
		_, _ = m.handleIdentityModalKey("left")
		_, _ = m.handleIdentityModalKey("enter")
		m.CloseModal("preview")
		if !m.HasModal("identity") {
			m.OpenIdentityModal()
		}
	}
	_, _ = m.handleIdentityModalKey("down")
	_, _ = m.handleIdentityModalKey("up")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderIdentityModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderIdentityModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleIdentityModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleIdentityModalKey("esc")

	// 6. Family Tree modal: tabs 0 & 1, returnToEnd false/true.
	m.OpenFamilyTreeModal(false)
	for _, k := range []string{"down", "up", "pgdown", "pgup", "2", "1", "right", "left", "enter"} {
		_, _ = m.handleFamilyTreeModalKey(k)
		if !m.HasModal("family_tree") {
			m.OpenFamilyTreeModal(false)
		}
	}
	for tab := 0; tab < 2; tab++ {
		m.FamilyTreeTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderFamilyTreeModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderFamilyTreeModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleFamilyTreeModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleFamilyTreeModalKey("esc")
	_ = eng
}

func TestV450ClusterDJobVisaSocialCivicElderParentContraDisputeSanctuary(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450303)

	// Add a living parent + active partner dispute + property so ElderCare, Dispute, Sanctuary are richly populated.
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	parent := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health": 62,
		},
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Margaret Mercer"),
			"ru": kernel.StrParam("Маргарет Мерсер"),
		}),
	})
	_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:         "Margaret Mercer",
		FullNameRU:         "Маргарет Мерсер",
		AgeYears:           72,
		ResidenceCityID:    pc.ResidenceCityID,
		ResidenceCountryID: pc.ResidenceCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: act.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 78, CreatedAt: 1})

	// Trigger a partner dispute on the married relation if present.
	for _, rel := range ws.Graph.Outgoing(act.ID, kernel.RelPartner) {
		socComp, _, _ := kernel.GetComponent[modern.SocialProfileComponent](act, eng.Components, modern.CompSocial)
		socComp.ActiveDisputes = modern.UpsertDispute(socComp.ActiveDisputes, modern.DisputeState{
			ID: "d_v450", PartnerID: rel.To, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: 1,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompSocial, socComp)
		break
	}

	// 1. Job Search modal.
	m.OpenJobSearchModal()
	for _, k := range []string{"down", "up", "pgdown", "pgup", "end", "home", "s", "e", "h", "t", "k", "enter"} {
		_, _ = m.handleJobSearchModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("job_search") {
			m.OpenJobSearchModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderJobSearchModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderJobSearchModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleJobSearchModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleJobSearchModalKey("esc")

	// 2. Visa Matrix modal (including search typing via handleVisaMatrixKeyMsg).
	m.OpenVisaMatrixModal()
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u', 's'}})
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeySpace})
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyBackspace})
	_, _ = m.handleVisaMatrixKeyMsg(tea.KeyMsg{Type: tea.KeyEnter})
	for _, k := range []string{"1", "2", "3", "4", "5", "6", "7", "f", "s", "down", "up", "c", "enter"} {
		_, _ = m.handleVisaMatrixKey(k)
		m.CloseModal("mobility")
		m.CloseModal("city_compare")
		if !m.HasModal("visa_matrix") {
			m.OpenVisaMatrixModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderVisaMatrixModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderVisaMatrixModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleVisaMatrixKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleVisaMatrixKey("esc")

	// 3. Social Circles modal.
	m.OpenSocialCirclesModal()
	for _, k := range []string{"down", "up", "right", "left", "1", "2", "3", "4", "space", "enter", "s"} {
		_, _ = m.handleSocialCirclesModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("social_circles") {
			m.OpenSocialCirclesModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderSocialCirclesModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderSocialCirclesModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleSocialCirclesModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleSocialCirclesModalKey("esc")

	// 4. Civic modal: all 4 tabs (0..3).
	m.OpenCivicModal()
	for _, k := range []string{"1", "2", "3", "4", "left", "right", "down", "up", "e", "f", "r", "x", "i", "y", "enter", "v", "v", "v"} {
		_, _ = m.handleCivicModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("civic") {
			m.OpenCivicModal()
		}
	}
	for tab := 0; tab < 4; tab++ {
		m.CivicTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderCivicModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderCivicModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleCivicModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleCivicModalKey("esc")

	// 5. Elder Care modal: tabs 0 & 1.
	m.OpenElderCareModal()
	for _, k := range []string{"1", "down", "up", "right", "left", "enter", "2", "right", "left", "r", "a", "d", "enter"} {
		_, _ = m.handleElderCareModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("elder_care") {
			m.OpenElderCareModal()
		}
	}
	for tab := 0; tab < 2; tab++ {
		m.ElderCareTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			if out := ansi.Strip(m.RenderElderCareModal(120, 36)); len(out) == 0 {
				t.Fatalf("empty RenderElderCareModal tab=%d %s", tab, lang)
			}
		}
	}
	if boolText(true, "Y", "N") != "Y" || boolText(false, "Y", "N") != "N" {
		t.Fatal("boolText mismatch")
	}
	m.Lang = "en"
	_, _ = m.handleElderCareModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleElderCareModalKey("esc")

	// 6. Parenting modal.
	m.OpenParentingModal()
	for _, k := range []string{"down", "up", "right", "left", "]", "[", "s", "f", "x", "m", "t", "enter"} {
		_, _ = m.handleParentingModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("parenting") {
			m.OpenParentingModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderParentingModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderParentingModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleParentingModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleParentingModalKey("esc")

	// 7. Contraception modal.
	m.OpenContraceptionModal()
	for row := 0; row < contraceptionModalRowCount; row++ {
		m.ContraceptionModalCursor = row
		_, _ = m.handleContraceptionModalKey("space")
		_, _ = m.handleContraceptionModalKey("enter")
		m.CloseModal("preview")
		if !m.HasModal("contraception") {
			m.OpenContraceptionModal()
		}
	}
	_, _ = m.handleContraceptionModalKey("down")
	_, _ = m.handleContraceptionModalKey("up")
	_, _ = m.handleContraceptionModalKey("s")
	m.CloseModal("preview")
	m.OpenContraceptionModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderContraceptionModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderContraceptionModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleContraceptionModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleContraceptionModalKey("esc")

	// 8. Dispute modal.
	m.OpenDisputeModal()
	for row := 0; row < len(disputeActionOrder); row++ {
		m.DisputeModalCursor = row
		_, _ = m.handleDisputeModalKey("enter")
		m.CloseModal("preview")
		if !m.HasModal("dispute") {
			m.OpenDisputeModal()
		}
	}
	_, _ = m.handleDisputeModalKey("down")
	_, _ = m.handleDisputeModalKey("up")
	_, _ = m.handleDisputeModalKey("s")
	m.CloseModal("preview")
	m.OpenDisputeModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderDisputeModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderDisputeModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleDisputeModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleDisputeModalKey("esc")

	// 9. Sanctuary modal: all 3 tabs (0..2) + helpers.
	m.OpenSanctuaryModal(0)
	for _, k := range []string{"1", "2", "3", "right", "left", "p", "down", "up", "enter"} {
		_, _ = m.handleSanctuaryModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("sanctuary") {
			m.OpenSanctuaryModal(0)
		}
	}
	for tab := 0; tab < 3; tab++ {
		m.SanctuaryTab = tab
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			for _, vp := range [][2]int{{120, 36}, {84, 24}} {
				if out := ansi.Strip(m.RenderSanctuaryModal(vp[0], vp[1])); len(out) == 0 {
					t.Fatalf("empty RenderSanctuaryModal tab=%d %s %v", tab, lang, vp)
				}
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleSanctuaryModalKey("esc")
	if parseEntityIDStr(wire.NewEntityIDStr(42)) != 42 || parseEntityIDStr("bad") != 0 {
		t.Fatal("parseEntityIDStr mismatch")
	}
	if mapStr(map[string]any{"k": "v"}, "k") != "v" || mapStr(nil, "k") != "" {
		t.Fatal("mapStr mismatch")
	}
}

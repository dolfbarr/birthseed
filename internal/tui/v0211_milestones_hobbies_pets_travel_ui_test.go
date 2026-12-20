package tui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func attachTestEngagedPartnerTUI(t *testing.T, eng *sim.Engine) *kernel.Entity {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	partner := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Elena Vance"),
			"ru": kernel.StrParam("Елена Ванс"),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":    85,
			"core:stat:stress":    20,
			"core:stat:education": 78,
		},
	})
	_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:           "Elena Vance",
		FullNameRU:           "Елена Ванс",
		BirthTick:            pc.BirthTick,
		AgeYears:             pc.AgeYears,
		BiologicalSex:        modern.BioSexFemale,
		GenderIdentity:       modern.GenderWoman,
		ResidenceCountryID:   pc.ResidenceCountryID,
		ResidenceCityID:      pc.ResidenceCityID,
		CitizenshipCountryID: pc.CitizenshipCountryID,
		BandwidthCap:         100,
	})
	rel := kernel.Relation{
		From:      actor.ID,
		To:        partner.ID,
		Kind:      kernel.RelPartner,
		Symmetric: true,
		Strength:  86,
		CreatedAt: 1,
		Tags:      []string{modern.StageEngaged, "origin:" + modern.OriginMutual},
	}
	modern.SetRelationStage(&rel, modern.StageEngaged, 1)
	ws.Graph.Add(rel)
	relRev := rel
	relRev.From, relRev.To = partner.ID, actor.ID
	ws.Graph.Add(relRev)
	return partner
}

func TestV0211WeddingTravelHobbiesPetsAndPassportUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(21190, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:new_york",
		StartingAge:       29,
		StartingCashUSD:   12_000_000,
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. humanCommandTitle EN/RU parity for v0.21.1 commands.
	for _, cmd := range []string{sim.CmdSetParentCare, sim.CmdAttendHobbyClub, sim.CmdTrainPet} {
		enT := humanCommandTitle(cmd, false)
		ruT := humanCommandTitle(cmd, true)
		if enT == "" || enT == cmd || ruT == "" || ruT == cmd || ruT == enT {
			t.Fatalf("invalid humanCommandTitle for %q: en=%q ru=%q", cmd, enT, ruT)
		}
	}

	// 2. Desk empty-pets discovery hint still preserved before adopting a pet.
	mEmpty := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	_, _ = mEmpty.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	mEmpty.ActiveTab = TabDesk
	if plain := ansi.Strip(mEmpty.View()); !strings.Contains(plain, "Adopt Dog/Cat") {
		t.Fatalf("expected Desk empty-pets discovery hint preserved:\n%s", plain)
	}

	// 3. WeddingModal without eligible partner stays open with notice; with partner supports minimize/reopen, Cyrillic parity & CmdMarry payload.
	mEmpty.OpenWeddingModal(0)
	_, _ = mEmpty.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !mEmpty.HasModal("wedding") || mEmpty.WeddingNotice == "" {
		t.Fatalf("expected WeddingModal without eligible partner to show notice and remain open, show=%v notice=%q", mEmpty.HasModal("wedding"), mEmpty.WeddingNotice)
	}
	mEmpty.CloseModal("wedding")

	partner := attachTestEngagedPartnerTUI(t, eng)
	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.executeHubIntent("open_wedding_modal")
	if !m.HasModal("wedding") || m.WeddingTargetID != partner.ID {
		t.Fatalf("expected open_wedding_modal to open modal with partner %d, show=%v target=%d", partner.ID, m.HasModal("wedding"), m.WeddingTargetID)
	}
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			checkFrameBounds(t, lang, "WeddingModal", ansi.Strip(m.View()), vp)
		}
	}
	m.Lang = "en"
	_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	// Cycle tier via down -> right, honeymoon via down -> space, prenup via down -> Cyrillic 'д' (right).
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight}) // tier -> lavish (idx 2)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}}) // honeymoon = true
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'д'}}) // Cyrillic right -> prenup = true

	// Minimize & Reopen preserves WeddingModal settings.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("wedding") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != MinimizedWedding {
		t.Fatalf("expected Tab to minimize WeddingModal, show=%v dock=%+v", m.HasModal("wedding"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("wedding") || m.WeddingTierIdx != 2 || !m.WeddingHoneymoon || !m.WeddingPrenup {
		t.Fatalf("expected Reopen to restore WeddingModal state, got show=%v tier=%d hm=%v prenup=%v",
			m.HasModal("wedding"), m.WeddingTierIdx, m.WeddingHoneymoon, m.WeddingPrenup)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("wedding") || m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdMarry {
		t.Fatalf("expected WeddingModal Enter to queue CmdMarry preview, show=%v pending=%+v", m.HasModal("wedding"), m.PendingCmd)
	}
	var marryPayload sim.MarryPayload
	if err := json.Unmarshal(m.PendingCmd.Payload, &marryPayload); err != nil {
		t.Fatalf("unmarshal MarryPayload: %v", err)
	}
	if marryPayload.WeddingTier != modern.WeddingTierLavish || !marryPayload.Honeymoon || !marryPayload.Prenup || marryPayload.TargetID != partner.ID {
		t.Fatalf("unexpected MarryPayload from WeddingModal: %+v", marryPayload)
	}
	m.PendingCmd = nil
	m.ActivePreview = nil

	// 4. TravelModal renders across EN/RU 120x36 & 80x24, cycles style & companions, minimizes cleanly, and queues CmdTakeVacation.
	m.executeHubIntent("open_travel_modal")
	if !m.HasModal("travel") {
		t.Fatal("expected open_travel_modal to open TravelModal")
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})                     // style -> luxury (idx 2)
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}}) // comp -> partner (idx 1)
	for _, vp := range [][2]int{{120, 36}, {80, 24}} {
		for _, lang := range []string{"en", "ru"} {
			m.Lang = lang
			_, _ = m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			checkFrameBounds(t, lang, "TravelModal", ansi.Strip(m.View()), vp)
		}
	}
	m.Lang = "en"
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("travel") || len(m.MinimizedModals) != 1 || m.MinimizedModals[0].Kind != MinimizedTravel {
		t.Fatalf("expected Tab to minimize TravelModal, show=%v dock=%+v", m.HasModal("travel"), m.MinimizedModals)
	}
	m.ReopenMinimizedModal(0)
	if !m.HasModal("travel") || m.TravelStyleIdx != 2 || m.TravelCompIdx != 1 {
		t.Fatalf("expected Reopen TravelModal state preserved, got show=%v style=%d comp=%d",
			m.HasModal("travel"), m.TravelStyleIdx, m.TravelCompIdx)
	}
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.HasModal("travel") || m.PendingCmd == nil || m.PendingCmd.Type != sim.CmdTakeVacation {
		t.Fatalf("expected TravelModal Enter to queue CmdTakeVacation preview, show=%v pending=%+v", m.HasModal("travel"), m.PendingCmd)
	}
	var vacPayload sim.VacationPayload
	if err := json.Unmarshal(m.PendingCmd.Payload, &vacPayload); err != nil {
		t.Fatalf("unmarshal VacationPayload: %v", err)
	}
	if vacPayload.TripStyle != modern.TripStyleLuxury || vacPayload.Companions != modern.TripCompPartner || vacPayload.TargetISO3 == "" {
		t.Fatalf("unexpected VacationPayload from TravelModal: %+v", vacPayload)
	}
	m.PendingCmd = nil
	m.ActivePreview = nil

	// 5. Enriched Desk & Inspector Drawer: 5-species therapy pet + awards, ParentCareText, passport stamps & new hobbies.
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.ParentCareMode = modern.ParentCareHandsOn
	pc.VisitedISO3s = []string{"JPN", "FRA"}
	pc.TripsTaken = 3
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, eng.Components, modern.CompHealth)
	hc.Pets = []modern.PetRecord{
		{
			ID: "pet_1_0", Species: modern.PetSpeciesDog, NameKey: "modern.pet.name.dog.1",
			Origin: modern.PetOriginShelter, Health: 96, TrainingSkill: 88, TherapyCertified: true, ShowAwards: 2,
		},
		{
			ID: "pet_1_1", Species: modern.PetSpeciesHorse, NameKey: "modern.pet.name.horse.2",
			Origin: modern.PetOriginBreeder, Health: 92, TrainingSkill: 70, ShowAwards: 1,
		},
	}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompHealth, hc)

	_ = kernel.SetComponent(actor, eng.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{Discipline: modern.HobbyMartialArts, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive, Skill: 64, Active: true, BandwidthCost: 8},
			{Discipline: modern.HobbySailing, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual, Skill: 42, Active: true, BandwidthCost: 6},
		},
	})

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		_, _ = m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m.ActiveTab = TabDesk
		m.ShowDrawer = false
		m.setPaneOffset("life_card", 99)
		deskPlain := ansi.Strip(m.View())
		checkFrameBounds(t, lang, "Desk+v0211", deskPlain, [2]int{120, 36})
		m.ShowDrawer = true
		m.setPaneOffset("inspect_drawer", 99)
		drawerPlain := ansi.Strip(m.View())
		checkFrameBounds(t, lang, "Desk+Drawer+v0211", drawerPlain, [2]int{120, 36})
		wantTokens := map[string][]string{
			"en": {"Therapy", "Parent Care", "Travel Stamps:", "JPN, FRA"},
			"ru": {"Терапия", "Уход за род.", "Штампы в паспорте:", "JPN, FRA"},
		}[lang]
		combined := deskPlain + "\n" + drawerPlain
		for _, tok := range wantTokens {
			if !strings.Contains(combined, tok) {
				t.Fatalf("[%s] expected %q on Desk/Drawer:\n%s", lang, tok, combined)
			}
		}
	}
}

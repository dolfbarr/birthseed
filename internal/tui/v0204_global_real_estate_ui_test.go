package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0204KeyRune(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func assertV0204FrameGeometry(t *testing.T, label, frame string, width, height int) {
	t.Helper()
	if strings.Contains(frame, "{{") {
		t.Fatalf("%s contains unresolved template marker:\n%s", label, frame)
	}
	lines := strings.Split(frame, "\n")
	if len(lines) > height {
		t.Fatalf("%s height overflow: %d > %d", label, len(lines), height)
	}
	for i, ln := range lines {
		w := ansi.StringWidth(ln)
		if w > width {
			t.Fatalf("%s line %d width overflow: %d > %d (%q)", label, i+1, w, width, ansi.Strip(ln))
		}
	}
}

func attachTestSpouseTUI(t *testing.T, eng *sim.Engine) *kernel.Entity {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	sp := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Claire Mercer"),
			"ru": kernel.StrParam("Клэр Мерсер"),
		}),
		Alive: true,
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:credit_score": 770,
		},
	})
	_ = kernel.SetComponent(sp, eng.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears: 32, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, CitizenshipCountryID: pc.CitizenshipCountryID,
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
	})
	_ = kernel.SetComponent(sp, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
		SectorID: "tech", Rung: 3, MonthlySalary: 950_000, Currency: "usd",
	})
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	if cc.HouseholdPoolID != 0 {
		_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, sp.ID, cc.Currency, 200_000_000, "test:tui_spouse", false)
	}
	rel := kernel.Relation{From: actor.ID, To: sp.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 92, CreatedAt: 1}
	modern.SetRelationStage(&rel, modern.StageMarried, 1)
	ws.Graph.Add(rel)
	return sp
}

func TestV0204GlobalRealEstateMortgageModalAndWorldFlowUI(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20420, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     33,
		CountryISO3:     "USA",
		CityDefID:       "modern:city:nyc",
		StartingCashUSD: 800_000_000, // $8M
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	attachTestSpouseTUI(t, eng)
	if _, err := eng.PromoteCountryToActive("GRC"); err != nil {
		t.Fatalf("Promote GRC: %v", err)
	}

	m := NewModel(eng, Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})

	// 1. TabWorld [M] and Cyrillic 'ь' open MortgageModal targeted to selected foreign city, + InspectCity Foreign RE / Golden Visa drawer.
	m.ActiveTab = TabWorld
	world := eng.QueryWorld("en")
	for i, c := range world.Cities {
		if c.CountryISO3 == "GRC" {
			m.CityCursor = i
			break
		}
	}
	m.ShowDrawer = true
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {100, 30}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertV0204FrameGeometry(t, "v0204_world_re_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if vp[0] == 120 {
				wantBtn := "Buy RE"
				if lang == "ru" {
					wantBtn = "Недв."
				}
				if !strings.Contains(plain, wantBtn) && !strings.Contains(plain, "M:") {
					t.Fatalf("expected [M] RE buy button on TabWorld (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
				}
			}
			if !strings.Contains(plain, "Golden Visa") && !strings.Contains(plain, "Золотая виза") {
				t.Fatalf("expected Golden Visa city drawer row (%s %dx%d):\n%s", lang, vp[0], vp[1], plain)
			}
		}
	}
	m.ShowDrawer = false
	m.Lang = "en"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Test Cyrillic 'ь' (physical 'm') opening MortgageModal on Athens.
	m.Update(v0204KeyRune('ь'))
	if !m.HasModal("mortgage") || m.MortCityDefID == "" {
		t.Fatalf("expected Cyrillic 'ь' on TabWorld to open MortgageModal targeting selected city, show=%v def=%q", m.HasModal("mortgage"), m.MortCityDefID)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 2. MortgageModal QWERTY + Cyrillic ЙЦУКЕН parity, mouse wheel clamping, minimize/reopen preservation.
	m.OpenMortgageModalForCity(0, "world:city:grc_athens", "")
	if !m.HasModal("mortgage") || m.MortCityDefID != "world:city:grc_athens" {
		t.Fatalf("expected OpenMortgageModalForCity Athens, show=%v def=%q", m.HasModal("mortgage"), m.MortCityDefID)
	}
	// Joint [J] + Fixer-Upper [D] + Cyrillic parity ('о', 'в') + class/tier cycling + wheel.
	m.Update(v0204KeyRune('j'))
	if !m.MortJointSpouse {
		t.Fatal("expected [J] to toggle JointWithSpouse on")
	}
	m.Update(v0204KeyRune('d'))
	if !m.MortDistressed {
		t.Fatal("expected [D] to toggle Distressed on")
	}
	m.Update(v0204KeyRune('в')) // Cyrillic 'd' toggles back off
	if m.MortDistressed {
		t.Fatal("expected Cyrillic 'в' to toggle Distressed off")
	}
	m.Update(v0204KeyRune('о')) // Cyrillic 'j' toggles back off
	if m.MortJointSpouse {
		t.Fatal("expected Cyrillic 'о' to toggle JointWithSpouse off")
	}
	m.Update(v0204KeyRune('d')) // turn Fixer back on
	m.Update(v0204KeyRune('j')) // turn Joint back on
	m.Update(v0204KeyRune('c')) // cycle to Multifamily
	if modern.NormalizePropertyClass(m.MortPropClass) != modern.PropClassMultifamily {
		t.Fatalf("expected [C] to cycle into PropClassMultifamily, got %q", m.MortPropClass)
	}
	m.Update(v0204KeyRune('п')) // Cyrillic 'g' cycles Multifamily tier
	if m.MortPropTier != modern.MFGrade12Unit {
		t.Fatalf("expected Cyrillic 'п' to cycle Multifamily tier to 12-unit, got %q", m.MortPropTier)
	}
	m.Update(v0204KeyRune('с')) // Cyrillic 'c' -> Land/Agri
	if modern.NormalizePropertyClass(m.MortPropClass) != modern.PropClassLandAgri {
		t.Fatalf("expected Cyrillic 'с' to advance class to PropClassLandAgri, got %q", m.MortPropClass)
	}
	// Reset to residential Athens with joint + distressed for foreign modal view across viewports & EN/RU.
	m.OpenMortgageModalForCity(0, "world:city:grc_athens", modern.PropUseVacation)
	m.Update(v0204KeyRune('j'))
	m.Update(v0204KeyRune('d'))
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertV0204FrameGeometry(t, "v0204_mortgage_"+lang, frame, vp[0], vp[1])
			plain := ansi.Strip(frame)
			if lang == "ru" && (strings.Contains(plain, "Max DTI") || strings.Contains(plain, "5/1 ARM") || strings.Contains(plain, "PMI")) {
				t.Fatalf("Russian MortgageModal leaked English financing jargon:\n%s", plain)
			}
		}
	}

	// Minimize & Reopen preserves new Mort* fields!
	savedCity := m.MortCityDefID
	savedUse := m.MortUseMode
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.HasModal("mortgage") || len(m.MinimizedModals) == 0 {
		t.Fatalf("expected MortgageModal minimized on Tab")
	}
	m.ReopenMinimizedModal(len(m.MinimizedModals) - 1)
	if !m.HasModal("mortgage") || m.MortCityDefID != savedCity || m.MortUseMode != savedUse || !m.MortJointSpouse || !m.MortDistressed {
		t.Fatalf("expected ReopenMinimizedModal to preserve city/use/joint/distressed, got def=%q use=%q joint=%v dist=%v",
			m.MortCityDefID, m.MortUseMode, m.MortJointSpouse, m.MortDistressed)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	// 3. Buy local residential, foreign vacation, renovating fixer, and multifamily -> test TabItems [R] 3-way+STR cycle & Drawer!
	qLocal := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.Tier1BR, modern.RateTypeFixed, 240, modern.PropUsePrimary, true, false)
	if _, err := eng.Apply(func() kernel.CommandEnvelope {
		b, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: qLocal.CityID, PurchasePrice: qLocal.PurchasePriceLocal, DownPayment: qLocal.PurchasePriceLocal,
			UseMode: modern.PropUsePrimary, IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.Tier1BR,
			CashPurchase: true, JointWithSpouse: true,
		})
		return kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: b}
	}()); err != nil {
		t.Fatalf("buy local home: %v", err)
	}
	qMF := eng.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassMultifamily, modern.MFGrade4Plex, modern.RateTypeFixed, 240, modern.PropUseRental, false, true)
	if _, err := eng.Apply(func() kernel.CommandEnvelope {
		b, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: qMF.CityID, PurchasePrice: qMF.PurchasePriceLocal, DownPayment: qMF.PurchasePriceLocal,
			UseMode: modern.PropUseRental, PropertyClass: modern.PropClassMultifamily, PropertyTier: modern.MFGrade4Plex,
			CashPurchase: true, Distressed: true,
		})
		return kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: b}
	}()); err != nil {
		t.Fatalf("buy distressed 4plex: %v", err)
	}
	props := eng.QueryItems("en").OwnedProperties
	mfID := props[len(props)-1].EntityID
	if _, err := eng.Apply(func() kernel.CommandEnvelope {
		b, _ := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: mfID, TargetLevel: 1})
		return kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: b}
	}()); err != nil {
		t.Fatalf("renovate 4plex: %v", err)
	}

	m.ActiveTab = TabItems
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.ItemsFocusCatalog = false
	m.ItemOwnedCursor = len(eng.QueryItems("en").OwnedItems) // first home (Primary)
	m.ShowDrawer = true

	// [R] cycles Primary -> Rental, and Cyrillic 'к' continues cycling on owned property!
	m.Update(v0204KeyRune('r'))
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdTogglePropertyRental {
		t.Fatalf("expected [R] on TabItems property to queue CmdTogglePropertyRental, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(v0204KeyRune('к')) // Cyrillic 'r'
	if m.ActivePreview == nil || m.ActivePreview.CommandType != sim.CmdTogglePropertyRental {
		t.Fatalf("expected Cyrillic 'к' on TabItems property to queue CmdTogglePropertyRental, got %+v", m.ActivePreview)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})

	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			frame := m.View()
			assertV0204FrameGeometry(t, "v0204_items_drawer_"+lang, frame, vp[0], vp[1])
		}
	}
}

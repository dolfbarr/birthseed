package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/config"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV450ClusterCMortgageBusinessLeversAndCreditModals(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450201)

	// 1. Mortgage modal: cycle classes, tiers, rate type, term, use mode, joint spouse, distressed, city, presets.
	m.OpenMortgageModal()
	if !m.HasModal("mortgage") {
		t.Fatal("expected mortgage modal open")
	}
	for _, k := range []string{"down", "up", "v", "l", "t", "t", "t", "j", "d", "g", "right", "left", "o", "c", "c", "c", "c", "enter"} {
		_, _ = m.handleMortgageModalKey(k)
		if !m.HasModal("mortgage") {
			m.OpenMortgageModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			out := ansi.Strip(m.RenderMortgageModal(vp[0], vp[1]))
			if len(out) == 0 {
				t.Fatalf("empty RenderMortgageModal %s %v", lang, vp)
			}
		}
	}
	m.Theme.ASCII = true
	_ = m.RenderMortgageModal(120, 36)
	m.Theme.ASCII = false
	m.Lang = "en"
	_, _ = m.handleMortgageModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleMortgageModalKey("esc")

	// Standalone mortgage helpers.
	if !containsStr([]string{"a", "b"}, "b") || containsStr([]string{"a"}, "z") {
		t.Fatal("containsStr failed")
	}
	for _, cls := range []string{sim.PropClassResidential, sim.PropClassRetail, sim.PropClassOffice, sim.PropClassWarehouse, sim.PropClassMultifamily, sim.PropClassLandAgri, "other"} {
		for _, ru := range []bool{false, true} {
			if mortClassLabel(cls, true, ru) == "" || mortClassLabel(cls, false, ru) == "" {
				t.Errorf("mortClassLabel(%s) empty", cls)
			}
			for _, tier := range []string{"studio", "standard", "luxury", "retail_shop", "office_floor", "duplex", "farmland", "other"} {
				_ = mortTierLabel(cls, tier, true, ru)
				_ = mortTierLabel(cls, tier, false, ru)
			}
		}
	}

	// 2. Business Levers modal: all 6 rows (headcount, GM, pricing, marketing, reinvest, capital preset).
	m.OpenBusinessLeversModal(false)
	if !m.HasModal("business_levers") {
		t.Fatal("expected business_levers modal open")
	}
	for row := 0; row < 6; row++ {
		m.BizLeversCursor = row
		for _, k := range []string{"right", "left", "shift+right", "shift+left", "space"} {
			_, _ = m.handleBusinessLeversModalKey(k)
		}
		if row == 0 || row == 5 {
			_, _ = m.handleBusinessLeversModalKey("enter")
			m.CloseModal("preview")
			if !m.HasModal("business_levers") {
				m.OpenBusinessLeversModal(row == 5)
			}
		}
	}
	_, _ = m.handleBusinessLeversModalKey("up")
	_, _ = m.handleBusinessLeversModalKey("down")
	_, _ = m.handleBusinessLeversModalKey("i")
	m.CloseModal("preview")
	m.OpenBusinessLeversModal(true)
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		out := ansi.Strip(m.RenderBusinessLeversModal(120, 36))
		if len(out) == 0 {
			t.Fatalf("empty RenderBusinessLeversModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleBusinessLeversModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleBusinessLeversModalKey("esc")
	if roundLeverStep(0.1234) != 0.12 {
		t.Fatalf("roundLeverStep = %v", roundLeverStep(0.1234))
	}

	// 3. Credit modal: draw credit line, buy equity for SBLOC, exercise all keys & renders.
	for _, eq := range eng.QueryMarkets("en", 0, 10).Equities {
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Qty: 100})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy})
		break
	}
	rawDraw, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 50_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: rawDraw})
	rawSBLOC, _ := sim.MarshalPayload(sim.DrawSBLOCPayload{Amount: 50_000})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdDrawSBLOC, Payload: rawSBLOC})

	m.OpenCreditModal()
	for _, k := range []string{"down", "up", "v", "l", "z", "1", "2", "3", "4", "r", "p", "d", "y", "s", "w", "b"} {
		_, _ = m.handleCreditModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("credit") {
			m.OpenCreditModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			out := ansi.Strip(m.RenderCreditModal(vp[0], vp[1]))
			if len(out) == 0 {
				t.Fatalf("empty RenderCreditModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleCreditModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleCreditModalKey("esc")
}

func TestV450ClusterCEstateFinanceHousingAutopilotModals(t *testing.T) {
	t.Parallel()

	m, _ := v450NewRichModel(t, 450202)

	// 1. Estate modal: all 10 rows (0..9), left/right/z/enter/render.
	m.OpenEstateModal()
	for row := 0; row < 10; row++ {
		m.EstateModalCursor = row
		_, _ = m.handleEstateModalKey("right")
		_, _ = m.handleEstateModalKey("left")
		_, _ = m.handleEstateModalKey("z")
		_, _ = m.handleEstateModalKey("enter")
		m.CloseModal("preview")
		if !m.HasModal("estate") {
			m.OpenEstateModal()
		}
	}
	_, _ = m.handleEstateModalKey("up")
	_, _ = m.handleEstateModalKey("down")
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderEstateModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderEstateModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleEstateModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleEstateModalKey("esc")
	for _, preset := range []string{"equal", "spouse_first", "primogeniture", "charity_heavy", "other"} {
		_ = charityShareForPreset(preset)
	}

	// 2. Finance modal: all 7 rows (0..6), left/right/space/enter/s/render.
	m.OpenFinanceModal()
	for row := 0; row < 7; row++ {
		m.FinanceModalCursor = row
		_, _ = m.handleFinanceModalKey("left")
		_, _ = m.handleFinanceModalKey("right")
		_, _ = m.handleFinanceModalKey("space")
		if row == 6 {
			_, _ = m.handleFinanceModalKey("enter")
			m.CloseModal("preview")
			if !m.HasModal("finance") {
				m.OpenFinanceModal()
			}
		}
	}
	_, _ = m.handleFinanceModalKey("up")
	_, _ = m.handleFinanceModalKey("down")
	_, _ = m.handleFinanceModalKey("s")
	m.CloseModal("preview")
	m.OpenFinanceModal()
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderFinanceModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderFinanceModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleFinanceModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleFinanceModalKey("esc")

	// 3. Housing modal: up/down/enter/s/w/r/tab/esc + render EN/RU wide/compact.
	m.OpenHousingModal()
	for _, k := range []string{"down", "up", "s", "w", "enter", "r"} {
		_, _ = m.handleHousingModalKey(k)
		m.CloseModal("preview")
		m.CloseModal("sanctuary")
		if !m.HasModal("housing") {
			m.OpenHousingModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderHousingModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderHousingModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleHousingModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleHousingModalKey("esc")

	// 4. Autopilot modal: all 10 rows (0..9), quick modes 1..4, save, render EN/RU/ASCII/compact.
	m.ConfigPath = t.TempDir() + "/config.toml"
	m.OpenAutopilotModal()
	for row := 0; row < 10; row++ {
		m.AutopilotCursor = row
		_, _ = m.handleAutopilotModalKey("right")
		_, _ = m.handleAutopilotModalKey("left")
	}
	for _, k := range []string{"up", "down", "1", "2", "3", "4", "s"} {
		_, _ = m.handleAutopilotModalKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderAutopilotModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderAutopilotModal %s %v", lang, vp)
			}
		}
	}
	m.Theme.ASCII = true
	_ = m.RenderAutopilotModal(120, 36)
	m.Theme.ASCII = false
	m.Lang = "en"
	_, _ = m.handleAutopilotModalKey("esc")
	cm := config.AutopilotMilestones{MarriageOrProposal: true, DeathOrHeirSelection: true}
	if got := modernMilestonesToConfig(configMilestonesToModern(cm)); got != cm {
		t.Fatalf("milestone round-trip mismatch: %+v != %+v", got, cm)
	}
}

func TestV450ClusterCLiquidationRetirementAutoInvestRemitFOLifestyleModals(t *testing.T) {
	t.Parallel()

	m, eng := v450NewRichModel(t, 450203)

	// Buy equity so LiquidationModal has sellable presets.
	var eqID kernel.EntityID
	for _, eq := range eng.QueryMarkets("en", 0, 10).Equities {
		eqID = eq.MarketID
		rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eqID, Qty: 20})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy})
		break
	}

	// 1. Liquidation modal.
	m.OpenLiquidationModal(eqID)
	for _, k := range []string{"down", "up", "l", "l", "v", "v", "v", "1", "2", "3", "4", "5", "enter"} {
		_, _ = m.handleLiquidationModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("liquidation") {
			m.OpenLiquidationModal(eqID)
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderLiquidationModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderLiquidationModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleLiquidationModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleLiquidationModalKey("esc")

	// 2. Retirement modal.
	m.OpenRetirementModal()
	for _, k := range []string{"down", "up", "1", "2", "z", "w", "l", "l", "v", "v", "v"} {
		_, _ = m.handleRetirementModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("retirement") {
			m.OpenRetirementModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		for _, vp := range [][2]int{{120, 36}, {84, 24}} {
			if out := ansi.Strip(m.RenderRetirementModal(vp[0], vp[1])); len(out) == 0 {
				t.Fatalf("empty RenderRetirementModal %s %v", lang, vp)
			}
		}
	}
	m.Lang = "en"
	_, _ = m.handleRetirementModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleRetirementModalKey("esc")

	// 3. AutoInvest modal.
	m.OpenAutoInvestModal()
	for _, k := range []string{"down", "up", "left", "right", "enter", "1", "2", "3", "4", "l", "l", "v", "v", "v"} {
		_, _ = m.handleAutoInvestModalKey(k)
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderAutoInvestModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderAutoInvestModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleAutoInvestModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleAutoInvestModalKey("esc")

	// 4. Remittance modal: empty + with overseas parent recipient.
	m.OpenRemittanceModal()
	_ = m.RenderRemittanceModal(120, 36)
	// Add a living parent in another country so RemittanceModal renders recipients & handles r/o/c/s.
	ws := eng.State
	act := ws.Entities.Get(ws.ActiveActorID)
	var foreignCountryID, foreignCityID kernel.EntityID
	for _, ci := range eng.QueryWorld("en").Cities {
		if !ci.IsCurrent {
			foreignCityID = ci.CityID
			break
		}
	}
	if foreignCityID != 0 {
		if cEnt := ws.Entities.Get(foreignCityID); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); ok {
				foreignCountryID = cc.CountryID
			}
		}
	}
	if foreignCountryID != 0 {
		parent := ws.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Elena Abroad"),
				"ru": kernel.StrParam("Елена За рубежом"),
			}),
		})
		_ = kernel.SetComponent(parent, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:         "Elena Abroad",
			FullNameRU:         "Елена За рубежом",
			AgeYears:           58,
			ResidenceCityID:    foreignCityID,
			ResidenceCountryID: foreignCountryID,
		})
		ws.Graph.Add(kernel.Relation{From: act.ID, To: parent.ID, Kind: kernel.RelParent, Strength: 80, CreatedAt: 1})
	}
	for _, k := range []string{"down", "up", "r", "o", "c", "s"} {
		_, _ = m.handleRemittanceModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("remittance") {
			m.OpenRemittanceModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderRemittanceModal(120, 36)); !strings.Contains(out, "Remit") && !strings.Contains(out, "Перевод") && len(out) == 0 {
			t.Fatalf("empty RenderRemittanceModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleRemittanceModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleRemittanceModalKey("esc")

	// 5. Family Office modal: unestablished + established (grant huge cash and establish).
	m.OpenFamilyOfficeModal()
	for _, k := range []string{"down", "up", "e"} {
		_, _ = m.handleFamilyOfficeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("family_office") {
			m.OpenFamilyOfficeModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		_ = m.RenderFamilyOfficeModal(120, 36)
	}
	// Establish family office on engine via apply after giving massive wealth if possible.
	rawFO, _ := sim.MarshalPayload(sim.EstablishFamilyOfficePayload{})
	_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdEstablishFamilyOffice, Payload: rawFO})
	for _, k := range []string{"d", "w", "l"} {
		_, _ = m.handleFamilyOfficeModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("family_office") {
			m.OpenFamilyOfficeModal()
		}
	}
	m.Lang = "en"
	_ = m.RenderFamilyOfficeModal(120, 36)
	_, _ = m.handleFamilyOfficeModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleFamilyOfficeModalKey("esc")

	// 6. Lifestyle modal.
	m.OpenLifestyleModal()
	for _, k := range []string{"down", "up", "1", "2", "3", "4", "5", "enter", "l", "l", "v", "v", "v"} {
		_, _ = m.handleLifestyleModalKey(k)
		m.CloseModal("preview")
		if !m.HasModal("lifestyle") {
			m.OpenLifestyleModal()
		}
	}
	for _, lang := range []string{"en", "ru"} {
		m.Lang = lang
		if out := ansi.Strip(m.RenderLifestyleModal(120, 36)); len(out) == 0 {
			t.Fatalf("empty RenderLifestyleModal %s", lang)
		}
	}
	m.Lang = "en"
	_, _ = m.handleLifestyleModalKey("tab")
	m.ReopenMinimizedModal(0)
	_, _ = m.handleLifestyleModalKey("esc")
}

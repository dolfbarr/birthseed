package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/tui"
)

type shotSpec struct {
	Name    string
	Title   string
	Lang    string
	Width   int
	Height  int
	LightBG bool
	Frame   string
}

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("tuishot", flag.ContinueOnError)
	fs.SetOutput(out)
	outDir := fs.String("out", "docs/playthroughs/screenshots", "output directory for rendered PNG/SVG screenshots")
	svgOnly := fs.Bool("svg-only", false, "write SVG frames only without rasterizing PNGs")
	noChrome := fs.Bool("no-chrome", false, "omit synthetic window title bar and traffic-light chrome in PNG output")
	limit := fs.Int("limit", 0, "optional cap on number of shots written (0 writes all)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *limit < 0 {
		_, _ = fmt.Fprintf(out, "invalid --limit %d: must be >= 0\n", *limit)
		return 2
	}

	// Enforce deterministic TrueColor dark-mode profile regardless of CI/headless TERM.
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)

	shots, err := CaptureAllShots()
	if err != nil {
		_, _ = fmt.Fprintf(out, "capture error: %v\n", err)
		return 1
	}
	if *limit > 0 && *limit < len(shots) {
		shots = shots[:*limit]
	}

	if err := os.MkdirAll(*outDir, 0o750); err != nil {
		_, _ = fmt.Fprintf(out, "mkdir %s: %v\n", *outDir, err)
		return 1
	}

	msgs := make([]string, len(shots))
	errs := make([]error, len(shots))
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	if workers > len(shots) {
		workers = len(shots)
	}
	jobs := make(chan int, len(shots))
	for i := range shots {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				s := shots[idx]
				if *svgOnly {
					svg := RenderANSIToSVGWithPolarity(s.Frame, s.Title, s.Width, s.Height, s.LightBG)
					svgPath := filepath.Join(*outDir, s.Name+".svg")
					if wErr := os.WriteFile(svgPath, []byte(svg), 0o600); wErr != nil {
						errs[idx] = fmt.Errorf("write %s: %w", svgPath, wErr)
						return
					}
					msgs[idx] = fmt.Sprintf("captured %s (%dx%d %s)", svgPath, s.Width, s.Height, s.Lang)
					continue
				}
				pngBytes, pErr := RenderANSIToPNGWithOptions(s.Frame, s.Title, s.Width, s.Height, s.LightBG, *noChrome)
				if pErr != nil {
					errs[idx] = fmt.Errorf("render png %s: %w", s.Name, pErr)
					return
				}
				pngPath := filepath.Join(*outDir, s.Name+".png")
				if wErr := os.WriteFile(pngPath, pngBytes, 0o600); wErr != nil {
					errs[idx] = fmt.Errorf("write %s: %w", pngPath, wErr)
					return
				}
				msgs[idx] = fmt.Sprintf("captured %s (%dx%d %s)", pngPath, s.Width, s.Height, s.Lang)
			}
		}()
	}
	wg.Wait()

	for _, rErr := range errs {
		if rErr != nil {
			_, _ = fmt.Fprintf(out, "%v\n", rErr)
			return 1
		}
	}
	for _, msg := range msgs {
		_, _ = fmt.Fprintln(out, msg)
	}
	return 0
}

// CaptureAllShots drives the real internal/tui.Model through canonical v0.1a screens across en/ru and 120x36/100x30.
func CaptureAllShots() ([]shotSpec, error) {
	var shots []shotSpec

	// 1. Coming-of-Age Launch Dossier — Random Birth (7 Regions) + Sandbox 186-Country Picker (en + ru at 120x36 & 80x24).
	for _, lang := range []string{"en", "ru"} {
		eng, err := sim.NewModernEngine(2026, kernel.CadenceQuarterly)
		if err != nil {
			return nil, err
		}
		m := tui.NewModel(eng, tui.Options{
			Lang:              lang,
			ForceColorUnicode: true,
			Width:             120,
			Height:            36,
			StartOnFork:       true,
			Seed:              2026,
		})
		shots = append(shots, shotSpec{
			Name:   "01_dossier_" + lang + "_120x36",
			Title:  fmt.Sprintf("birthseed — 01 Launch Random Birth [%s 120x36]", lang),
			Lang:   lang,
			Width:  120,
			Height: 36,
			Frame:  m.RenderFrame(),
		})
		m.LaunchMode = modern.LaunchModeCustomBirth
		if lang == "ru" {
			m.LaunchSearchQuery = "мюнх"
		} else {
			m.LaunchSearchQuery = "munich"
		}
		shots = append(shots, shotSpec{
			Name:   "01b_launch_sandbox_" + lang + "_120x36",
			Title:  fmt.Sprintf("birthseed — 01b Launch Sandbox Picker [%s 120x36]", lang),
			Lang:   lang,
			Width:  120,
			Height: 36,
			Frame:  m.RenderFrame(),
		})
		m.LaunchSearchQuery = ""
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		shots = append(shots, shotSpec{
			Name:   "01c_launch_sandbox_" + lang + "_80x24",
			Title:  fmt.Sprintf("birthseed — 01c Launch Sandbox Compact [%s 80x24]", lang),
			Lang:   lang,
			Width:  80,
			Height: 24,
			Frame:  m.RenderFrame(),
		})
	}

	// Build a rich mid-run Berlin-NYC playthrough state (15 ticks elapsed -> dynamic 15-tick sparklines + equities + bonds + chronicle).
	eng, err := sim.NewPlayableModernEngine(2026, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         18,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     18_000_000,
		StartingEducation:   76,
		AutoPilotGuardrails: true,
	})
	if err != nil {
		return nil, err
	}
	// Acquire 3 equity positions & 1 sovereign bond, then step 5 quarters (15 months) for vibrant sparklines.
	mkts := eng.State.Entities.ByKind(kernel.KindMarket)
	if len(mkts) >= 3 {
		for _, mid := range mkts[:3] {
			raw, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mid, Qty: 4})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
		}
	}
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cc, ok, _ := kernel.GetComponent[modern.CountryComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCountry)
		if ok && cc.ISO3 == "DEU" {
			raw, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: cid, Principal: 1_500_000})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
			break
		}
	}

	m := tui.NewModel(eng, tui.Options{
		Lang:              "en",
		ForceColorUnicode: true,
		Width:             120,
		Height:            36,
	})
	drainInterrupts := func() {
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		m.CloseModal("interrupt")
		m.ActiveOppID = ""
	}
	drainInterrupts()
	for i := 0; i < 5; i++ {
		m.AdvanceTurn()
		drainInterrupts()
	}

	// 2. Desk Command Center (en 120x36, ru 120x36, ru 100x30).
	m.ActiveTab = tui.TabDesk
	shots = append(shots, shotSpec{
		Name: "02_desk_en_120x36", Title: "birthseed — 02 Desk [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "02_desk_ru_120x36", Title: "birthseed — 02 Desk [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	shots = append(shots, shotSpec{
		Name: "02_desk_ru_100x30", Title: "birthseed — 02 Desk [ru 100x30]",
		Lang: "ru", Width: 100, Height: 30, Frame: m.RenderFrame(),
	})

	// 3. Markets & 8-level Sparklines (en + ru at 120x36).
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.ActiveTab = tui.TabMarkets
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "03_markets_en_120x36", Title: "birthseed — 03 Markets [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "03_markets_ru_120x36", Title: "birthseed — 03 Markets [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})

	// 4. 3-Part Action Preview Modal with Transparent Odds Breakdown (en + ru) + Career Tab Resume, [T: Field], [R: Resign] & Match Badges.
	if actor := eng.State.Entities.Get(eng.State.ActiveActorID); actor != nil {
		if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson); ok {
			pc.Degrees = []string{modern.DegreeBachelors}
			pc.EarnedDegrees = []modern.EarnedDegree{{
				Tier:             modern.DegreeBachelors,
				MajorID:          "cs_ict",
				SpecializationID: "software_eng",
				CountryISO3:      "DEU",
				GradTick:         0,
			}}
			pc.CareerHistory = []modern.TrackExperience{
				{
					TrackID: "tech", SectorID: "tech", TotalMonths: 42, PeakRung: 4, PeakBranch: modern.BranchIC,
					PeakRoleDefID: "senior_software_engineer", LastCareerDefID: "senior_software_engineer",
					LastGradeKey: "senior", PeakRungTick: eng.State.Clock.Tick, LastWorkedTick: eng.State.Clock.Tick,
				},
				{
					TrackID: "finance", SectorID: "finance", TotalMonths: 12, PeakRung: 1, PeakBranch: modern.BranchCore,
					PeakRoleDefID: "bank_teller", LastCareerDefID: "bank_teller",
					LastGradeKey: "entry", PeakRungTick: eng.State.Clock.Tick, LastWorkedTick: eng.State.Clock.Tick,
				},
			}
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			// Seat actor in a Berlin tech firm so [R: Resign] renders cleanly alongside Resume & Job Board.
			for _, fid := range eng.State.Entities.ByKind(kernel.KindFirm) {
				if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](eng.State.Entities.Get(fid), eng.Components, modern.CompFirm); hasF && fc.CityID == pc.ResidenceCityID && fc.SectorID == "tech" {
					_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
						EmployerID: fid, EmployerCityID: pc.ResidenceCityID, EmployerCountryID: pc.ResidenceCountryID,
						CareerDefID: "senior_software_engineer", SectorID: "tech", TrackID: "tech",
						Branch: modern.BranchIC, GradeKey: "senior", Rung: 4, RemoteTier: modern.RemoteRegional,
						Currency: fc.Currency, MonthlySalary: 720_000, BaseMonthlySalary: 720_000, BandwidthCost: 48, TenureMonths: 18,
					})
					break
				}
			}
			rawJS, _ := sim.MarshalPayload(sim.ToggleJobSearchPayload{Active: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleJobSearch, Payload: rawJS})
		}
	}
	m.ActiveTab = tui.TabCareer
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "18_career_grades_en_120x36", Title: "birthseed — 18 Career Resume & Field Matching [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "18_career_grades_ru_120x36", Title: "birthseed — 18 Career Resume & Field Matching [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "18c_career_resume_en_80x24", Title: "birthseed — 18c Career Compact [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "18c_career_resume_ru_80x24", Title: "birthseed — 18c Career Compact [ru 80x24]",
		Lang: "ru", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.Lang = "en"
	rawApply, _ := sim.MarshalPayload(sim.ApplyJobPayload{CareerDefID: "staff_engineer", RemoteTier: modern.RemoteGlobal})
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	shots = append(shots, shotSpec{
		Name: "04_preview_modal_en_120x36", Title: "birthseed — 04 Action Preview [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	shots = append(shots, shotSpec{
		Name: "04_preview_modal_ru_120x36", Title: "birthseed — 04 Action Preview [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Lang = "en"
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	shots = append(shots, shotSpec{
		Name: "04b_preview_modal_en_80x24", Title: "birthseed — 04b Action Preview [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	m.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawApply})
	shots = append(shots, shotSpec{
		Name: "04b_preview_modal_ru_80x24", Title: "birthseed — 04b Action Preview [ru 80x24]",
		Lang: "ru", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.PendingCmd = nil
	m.ActivePreview = nil

	// 5. PendingInterrupt Lock + Blocking Modal (en 120x36).
	m.ActiveTab = tui.TabDesk
	m.Lang = "en"
	eng.State.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         "shot_intr",
		StoryletID: "burnout_warning",
		Tick:       eng.State.Clock.Tick,
		Title:      kernel.NewTextRef("modern.story.burnout.title", nil),
		Body:       kernel.NewTextRef("modern.story.burnout.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "rest_unpaid", Label: kernel.NewTextRef("modern.story.burnout.choice_rest", nil)},
			{ID: "clinic_retreat", Label: kernel.NewTextRef("modern.story.burnout.choice_clinic", nil)},
			{ID: "ignore_push_on", Label: kernel.NewTextRef("modern.story.burnout.choice_push", nil)},
		},
	})
	m.CloseModal("interrupt")
	shots = append(shots, shotSpec{
		Name: "05_interrupt_locked_desk_en_120x36", Title: "birthseed — 05 Interrupt Locked Desk [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.OpenModal("interrupt")
	shots = append(shots, shotSpec{
		Name: "05_interrupt_modal_en_120x36", Title: "birthseed — 05 Interrupt Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.CloseModal("interrupt")
	eng.State.PendingInterrupts = nil

	// 6. World Macro & Branching Timelines (fork-1 active, en + ru).
	m.ActiveTab = tui.TabWorld
	m.ForkTimeline()
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "06_world_timelines_en_120x36", Title: "birthseed — 06 World & Timelines [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "06_world_timelines_ru_120x36", Title: "birthseed — 06 World & Timelines [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})

	// 7. 2-Branch Visual Timeline Diff (Common-Tick USD default with real divergent business/relocation/items).
	// On fork-1 (currently active at t=15): start a tech business, relocate to NYC, step 3 quarters (to t=24).
	rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 3_000_000})
	for attempt := 0; attempt < 8 && len(m.Engine.State.Entities.ByKind(kernel.KindBusiness)) == 0; attempt++ {
		_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
	}
	if act := m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID); act != nil {
		if pc, okPC, _ := kernel.GetComponent[modern.PersonComponent](act, m.Engine.Components, modern.CompPerson); okPC {
			var usaCID kernel.EntityID
			for _, countryID := range m.Engine.State.Entities.ByKind(kernel.KindCountry) {
				if cEnt := m.Engine.State.Entities.Get(countryID); cEnt != nil {
					if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, m.Engine.Components, modern.CompCountry); hasCC && cc.ISO3 == "USA" {
						usaCID = countryID
						break
					}
				}
			}
			modern.UpsertVisaRecord(&pc, modern.VisaRecord{
				CountryISO3:   "USA",
				CountryID:     usaCID,
				Kind:          modern.VisaSkilledWork,
				GrantedAtTick: m.Engine.State.Clock.Tick,
				ExpiresAtTick: m.Engine.State.Clock.Tick + 1200,
				WorkRight:     modern.WorkRightFull,
			})
			_ = kernel.SetComponent(act, m.Engine.Components, modern.CompPerson, pc)
		}
	}
	for _, cityID := range m.Engine.State.Entities.ByKind(kernel.KindCity) {
		if m.Engine.State.Entities.Get(cityID).DefID == "modern:city:nyc" {
			rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: cityID})
			_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc})
			break
		}
	}
	for i := 0; i < 3; i++ {
		for len(m.Engine.State.PendingInterrupts) > 0 {
			intr := m.Engine.State.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		m.CloseModal("interrupt")
		m.ActiveOppID = ""
		m.AdvanceTurn()
	}
	m.ActiveOppID = ""
	// Switch back to main (at t=15), buy a laptop + additional equity, step 2 quarters (to t=21), then open Diff!
	m.SwitchNextTimeline()
	rawLaptop, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "used_laptop"})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLaptop})
	allMkts := m.Engine.State.Entities.ByKind(kernel.KindMarket)
	if len(allMkts) >= 5 {
		rawEq5, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: allMkts[4], Qty: 6})
		_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq5})
	}
	for i := 0; i < 2; i++ {
		for len(m.Engine.State.PendingInterrupts) > 0 {
			intr := m.Engine.State.PendingInterrupts[0]
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		}
		m.CloseModal("interrupt")
		m.ActiveOppID = ""
		m.AdvanceTurn()
	}
	m.CloseModal("interrupt")
	m.ActiveOppID = ""
	m.SwitchNextTimeline() // back to fork-1 (t=24) vs parent main (t=21) -> Common-Tick aligns at t=21!
	m.OpenTimelineDiff()
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "07_timeline_diff_en_120x36", Title: "birthseed — 07 Timeline Diff [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "07_timeline_diff_ru_120x36", Title: "birthseed — 07 Timeline Diff [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.CloseModal("diff")
	m.StatusMsg = ""

	// 8. Tab 4 Business + Docked [i] Inspect Drawer (en + ru at 120x36).
	m.CloseModal("interrupt")
	m.ActiveOppID = ""
	m.ActiveTab = tui.TabBusiness
	m.ShowDrawer = true
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "08_business_drawer_en_120x36", Title: "birthseed — 08 Business & Drawer [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "08_business_drawer_ru_120x36", Title: "birthseed — 08 Business & Drawer [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})

	// 9. Social, Memorial & Cohort Peers + Docked [i] Drawer (en + ru at 120x36).
	m.ActiveTab = tui.TabSocial
	var tempDeadID kernel.EntityID
	if socPre := m.Engine.QuerySocial("en"); len(socPre.Contacts) >= 2 {
		tempDeadID = socPre.Contacts[0].PersonID
		if ent := m.Engine.State.Entities.Get(tempDeadID); ent != nil {
			ent.Alive = false
		}
	}
	m.SocialCursor = 1 // Highlight a contact while Memorial renders cleanly at bottom of Family & Friends
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "09_social_peers_en_120x36", Title: "birthseed — 09 Social & Peers [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "09_social_peers_ru_120x36", Title: "birthseed — 09 Social & Peers [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	if tempDeadID != 0 {
		if ent := m.Engine.State.Entities.Get(tempDeadID); ent != nil {
			ent.Alive = true
		}
	}

	// 10. 80x24 Compact Single-Column Reflow (Desk en/ru + Markets en).
	m.ShowDrawer = false
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.ActiveTab = tui.TabDesk
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "10_compact_desk_en_80x24", Title: "birthseed — 10 Compact Desk [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "10_compact_desk_ru_80x24", Title: "birthseed — 10 Compact Desk [ru 80x24]",
		Lang: "ru", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.ActiveTab = tui.TabMarkets
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "11_compact_markets_en_80x24", Title: "birthseed — 11 Compact Markets [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})

	// 12. 8-Category Clickable Actions Hub (en + ru at 120x36 Wide 2-pane + 80x24 Compact 2x4).
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.ActiveTab = tui.TabDesk
	m.Lang = "en"
	m.OpenActionsHub()
	m.HubCategoryIdx = 0
	shots = append(shots, shotSpec{
		Name: "12_actions_hub_en_120x36", Title: "birthseed — 12 Actions Hub [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	m.HubCategoryIdx = 4 // Housing, Credit & Shop in Russian
	shots = append(shots, shotSpec{
		Name: "12_actions_hub_ru_120x36", Title: "birthseed — 12 Actions Hub [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Lang = "en"
	m.HubCategoryIdx = 0
	shots = append(shots, shotSpec{
		Name: "12b_actions_hub_compact_en_80x24", Title: "birthseed — 12b Actions Hub Compact [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "12b_actions_hub_compact_ru_80x24", Title: "birthseed — 12b Actions Hub Compact [ru 80x24]",
		Lang: "ru", Width: 80, Height: 24, Frame: m.RenderFrame(),
	})
	m.CloseModal("actions_hub")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 13. World Cities Search & Promotion overlay (en + ru at 120x36).
	m.ActiveTab = tui.TabWorld
	m.Lang = "en"
	m.OpenGlobalSearch()
	m.GlobalSearchQuery = "belg"
	shots = append(shots, shotSpec{
		Name: "13_global_search_en_120x36", Title: "birthseed — 13 World Cities Search [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	m.OpenGlobalSearch()
	m.GlobalSearchQuery = "белг"
	shots = append(shots, shotSpec{
		Name: "13_global_search_ru_120x36", Title: "birthseed — 13 World Cities Search [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.CloseModal("global_search")

	// 17. Dedicated My Stuff & Shop Tab (en + ru at 120x36) showing Homes & Real Estate live Mortgage quote, clean Shop catalog, and active Plans strip.
	m.CloseModal("interrupt")
	m.ActiveOppID = ""
	rawHP, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "health_plan_plus"})
	_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawHP})
	m.ActiveTab = tui.TabItems
	m.ItemsFocusCatalog = true
	m.ItemCatalogCursor = 0
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "17_items_shop_en_120x36", Title: "birthseed — 17 My Stuff & Shop [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "17_items_shop_ru_120x36", Title: "birthseed — 17 My Stuff & Shop [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})

	// 14. Multi-Choice Opportunity Modal Dialog (en + ru at 120x36).
	m.ActiveTab = tui.TabDesk
	actorPC, _, _ := kernel.GetComponent[modern.PersonComponent](m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID), m.Engine.Components, modern.CompPerson)
	m.Engine.State.Opportunities = append([]kernel.Opportunity{{
		ID:        "shot_opp_cultural",
		Kind:      "cultural_exchange",
		Title:     kernel.NewTextRef("modern.opp.cultural_exchange.title", map[string]kernel.ParamValue{"City": kernel.EntityParam(actorPC.ResidenceCityID)}),
		Detail:    kernel.NewTextRef("modern.opp.cultural_exchange.detail", map[string]kernel.ParamValue{"City": kernel.EntityParam(actorPC.ResidenceCityID)}),
		TargetID:  actorPC.ResidenceCityID,
		Resource:  "eur",
		Price:     105_000,
		ExpiresAt: m.Engine.State.Clock.Tick + 3,
	}}, m.Engine.State.Opportunities...)
	m.OpenOpportunityModal("shot_opp_cultural")
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "14_opportunity_modal_en_120x36", Title: "birthseed — 14 Opportunity Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "14_opportunity_modal_ru_120x36", Title: "birthseed — 14 Opportunity Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.ActiveOppID = ""

	// 15. Visual Life Journal & Progress Graph (en + ru at 120x36).
	m.OpenJournalGraph()
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "15_journal_graph_en_120x36", Title: "birthseed — 15 Journal Progress Graph [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "15_journal_graph_ru_120x36", Title: "birthseed — 15 Journal Progress Graph [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.CloseModal("journal_graph")

	// 16. Automatic End-of-Life & Dynastic Succession Screen (en + ru at 120x36).
	m.Engine.State.Entities.Get(m.Engine.State.ActiveActorID).Alive = false
	m.OpenModal("end_screen")
	m.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "16_end_succession_en_120x36", Title: "birthseed — 16 End of Life & Succession [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "16_end_succession_ru_120x36", Title: "birthseed — 16 End of Life & Succession [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: m.RenderFrame(),
	})
	m.CloseModal("end_screen")

	// 17. Education Enrollment Modal Step 1 with strict degree-tier progression locking (Age-18 USA HS grad, en + ru at 120x36).
	engHS, err := sim.NewPlayableModernEngine(2026, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       18,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000,
		StartingEducation: 72,
	})
	if err != nil {
		return nil, err
	}
	mEdu := tui.NewModel(engHS, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
	mEdu.OpenEducationModal()
	shots = append(shots, shotSpec{
		Name: "19_edu_modal_locked_en_120x36", Title: "birthseed — 19 Education Modal Step 1 [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mEdu.RenderFrame(),
	})
	mEdu.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "19_edu_modal_locked_ru_120x36", Title: "birthseed — 19 Education Modal Step 1 [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mEdu.RenderFrame(),
	})

	// 19b/19c. v0.9.0 Education Enrollment Modal Step 2 — all 18 ISCED-F faculties (en + ru at 120x36 & 80x24 scrolled).
	mEdu.EduStep = 1
	mEdu.EduFacultyCursor = 11 // highlight expanded faculty (#12) to show full 18-faculty list & compact scroll window
	mEdu.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "19b_edu_modal_faculties_en_120x36", Title: "birthseed — 19b 18 Faculties Picker [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mEdu.RenderFrame(),
	})
	mEdu.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "19b_edu_modal_faculties_ru_120x36", Title: "birthseed — 19b 18 Faculties Picker [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mEdu.RenderFrame(),
	})
	mEdu.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	mEdu.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "19c_edu_modal_faculties_en_80x24", Title: "birthseed — 19c 18 Faculties Compact [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: mEdu.RenderFrame(),
	})
	mEdu.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "19c_edu_modal_faculties_ru_80x24", Title: "birthseed — 19c 18 Faculties Compact [ru 80x24]",
		Lang: "ru", Width: 80, Height: 24, Frame: mEdu.RenderFrame(),
	})

	// 20-25. v0.10.0 New Screens: Settings [F2], On-Demand Mortgage Modal, Minimized Dock + Pause Lock,
	// On-Demand Job Search Modal (RTM #44), Styled Native TUI Life Dossier (RTM #52), and Auto-Hide Empty Life Desk + Nerd HUD!
	engV10, err := sim.NewPlayableModernEngine(2030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       28,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   30_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		return nil, err
	}
	wsV10 := engV10.State
	actorV10 := wsV10.Entities.Get(wsV10.ActiveActorID)
	actorV10.BaseStats["core:stat:credit_score"] = 760
	pcV10, _, _ := kernel.GetComponent[modern.PersonComponent](actorV10, engV10.Components, modern.CompPerson)
	pcV10.EnrolledDegree = modern.DegreeMasters
	pcV10.EnrolledMajor = "cs_ict"
	pcV10.EnrolledSpecialization = "ai_data"
	pcV10.DegreeMonthsLeft = 18
	pcV10.PublicationsCount = 2
	pcV10.Patents = []modern.PatentRecord{{ID: "pat_shot", TitleKey: "modern.patent.sector.tech", SectorID: "tech"}}
	_ = kernel.SetComponent(actorV10, engV10.Components, modern.CompPerson, pcV10)
	var berlinFirmID kernel.EntityID
	for _, fid := range wsV10.Entities.ByKind(kernel.KindFirm) {
		if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](wsV10.Entities.Get(fid), engV10.Components, modern.CompFirm); ok && fc.CityID == pcV10.ResidenceCityID {
			berlinFirmID = fid
			break
		}
	}
	_ = kernel.SetComponent(actorV10, engV10.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: berlinFirmID, CareerDefID: "senior_software_engineer", RemoteTier: modern.RemoteRegional, Currency: "eur",
		MonthlySalary: 1_200_000, BaseMonthlySalary: 1_200_000, BandwidthCost: 48, TenureMonths: 24,
	})
	mV10 := tui.NewModel(engV10, tui.Options{
		Lang:              "en",
		ForceColorUnicode: true,
		NerdFonts:         false,
		Width:             120,
		Height:            36,
		DisplayCurrency:   "eur",
		MeasurementUnits:  "metric",
	})
	mV10.CloseModal("launch_fork")

	// 20. [F2] Persistent Settings Modal (en + ru 120x36).
	mV10.OpenSettingsModal()
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "20_settings_en_120x36", Title: "birthseed — 20 Settings Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "20_settings_ru_120x36", Title: "birthseed — 20 Settings Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.CloseModal("settings")

	// 21. On-Demand Home Mortgage Modal (en + ru 120x36).
	mV10.OpenMortgageModal()
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "21_mortgage_modal_en_120x36", Title: "birthseed — 21 Mortgage Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "21_mortgage_modal_ru_120x36", Title: "birthseed — 21 Mortgage Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})

	// 22. Minimized Modal in Opportunities Dock + HUD [Paused: 1] badge (en + ru 120x36).
	mV10.Lang = "en"
	mV10.MinimizeActiveModal()
	mV10.ActiveTab = tui.TabDesk
	shots = append(shots, shotSpec{
		Name: "22_minimized_dock_en_120x36", Title: "birthseed — 22 Minimized Dock [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	mV10.StatusMsg = ""
	shots = append(shots, shotSpec{
		Name: "22_minimized_dock_ru_120x36", Title: "birthseed — 22 Minimized Dock [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.MinimizedModals = nil
	mV10.StatusMsg = ""

	// 23. On-Demand Job Search Modal (RTM #44, en + ru 120x36).
	mV10.ActiveTab = tui.TabCareer
	mV10.OpenJobSearchModal()
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "23_job_search_modal_en_120x36", Title: "birthseed — 23 Job Search Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "23_job_search_modal_ru_120x36", Title: "birthseed — 23 Job Search Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.CloseModal("job_search")

	// 24. Styled Native TUI Life Dossier (RTM #52, en + ru 120x36 + en 80x24).
	mV10.OpenLifeReview()
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "24_native_dossier_en_120x36", Title: "birthseed — 24 Native TUI Life Dossier [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "24_native_dossier_ru_120x36", Title: "birthseed — 24 Native TUI Life Dossier [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "24b_native_dossier_en_80x24", Title: "birthseed — 24b Native TUI Life Dossier [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: mV10.RenderFrame(),
	})
	mV10.CloseModal("life_review")
	mV10.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// 25. Auto-Hide Empty Opportunities on [1] Life + Enrolled Faculty/Spec + Full Nerd Reputation HUD (en + ru 120x36).
	wsV10.Opportunities = nil
	mV10.MinimizedModals = nil
	mV10.ActiveTab = tui.TabDesk
	mV10.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "25_autohide_life_en_120x36", Title: "birthseed — 25 Auto-Hide Life Desk [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})
	mV10.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "25_autohide_life_ru_120x36", Title: "birthseed — 25 Auto-Hide Life Desk [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mV10.RenderFrame(),
	})

	// 26. v0.10.2 4-Step Education Modal Step 3 (University Tiers 1-4 & Tuition Seat Tracks, en + ru 120x36).
	engEdu, err := sim.NewPlayableModernEngine(2028, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       18,
		StartingEducation: 78,
		StartingCashUSD:   1_500_000,
		FamilyWealthClass: modern.FamilyClassAffluent,
	})
	if err != nil {
		return nil, err
	}
	mEduTiers := tui.NewModel(engEdu, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mEduTiers.CloseModal("launch_fork")
	mEduTiers.OpenEducationModal()
	_, _ = mEduTiers.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_, _ = mEduTiers.Update(tea.KeyMsg{Type: tea.KeyEnter})
	shots = append(shots, shotSpec{
		Name: "26_v0102_edu_tiers_en_120x36", Title: "birthseed — 26 University Tiers & Seats [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mEduTiers.RenderFrame(),
	})
	mEduTiers.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "26_v0102_edu_tiers_ru_120x36", Title: "birthseed — 26 University Tiers & Seats [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mEduTiers.RenderFrame(),
	})

	// 27. v0.10.2 Sandbox Family Background Selector [Ctrl+B] (en + ru 120x36).
	engFam, err := sim.NewModernEngine(2029, kernel.CadenceMonthly)
	if err != nil {
		return nil, err
	}
	mFam := tui.NewModel(engFam, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36, StartOnFork: true, Seed: 2029})
	mFam.LaunchMode = modern.LaunchModeCustomBirth
	mFam.LaunchFamilyClass = modern.FamilyClassAffluent
	mFam.LaunchSearchQuery = "berlin"
	shots = append(shots, shotSpec{
		Name: "27_v0102_sandbox_family_en_120x36", Title: "birthseed — 27 Sandbox Family Selector [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mFam.RenderFrame(),
	})
	mFam.Lang = "ru"
	mFam.LaunchSearchQuery = "берлин"
	shots = append(shots, shotSpec{
		Name: "27_v0102_sandbox_family_ru_120x36", Title: "birthseed — 27 Sandbox Family Selector [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mFam.RenderFrame(),
	})

	// 28-29. v0.10.3 Whole-Character Autopilot Modal & Live Decision Trace HUD (en + ru 120x36).
	engAuto, err := sim.NewPlayableModernEngine(2030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       21,
		StartingEducation: 75,
		StartingCashUSD:   2_000_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		return nil, err
	}
	onAP := true
	msAP := modern.MilestoneGuardrailsForMode(modern.MilestoneModeStandard)
	apRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{
		Enabled:    &onAP,
		Preset:     modern.AutopilotPresetPersonality,
		Milestones: &msAP,
	})
	_, _ = engAuto.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: apRaw})
	for step := 0; step < 36; step++ {
		adv, advErr := engAuto.Advance(1)
		if advErr != nil {
			break
		}
		if adv.PausedByMilestone {
			resRaw, _ := sim.MarshalPayload(sim.ToggleAutopilotPayload{ResumeAfterPause: true})
			_, _ = engAuto.Apply(kernel.CommandEnvelope{Type: sim.CmdToggleAutopilot, Payload: resRaw})
		}
	}

	mAuto := tui.NewModel(engAuto, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mAuto.CloseModal("launch_fork")
	mAuto.OpenAutopilotModal()
	shots = append(shots, shotSpec{
		Name: "28_v0103_autopilot_modal_en_120x36", Title: "birthseed — 28 Autopilot Temperament & Guardrails [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mAuto.RenderFrame(),
	})
	mAuto.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "28_v0103_autopilot_modal_ru_120x36", Title: "birthseed — 28 Autopilot Temperament & Guardrails [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mAuto.RenderFrame(),
	})

	mAuto.CloseModal("autopilot")
	mAuto.ActiveTab = tui.TabDesk
	mAuto.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "29_v0103_autopilot_hud_trace_en_120x36", Title: "birthseed — 29 Autopilot HUD & Chronicle Trace [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mAuto.RenderFrame(),
	})
	mAuto.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "29_v0103_autopilot_hud_trace_ru_120x36", Title: "birthseed — 29 Autopilot HUD & Chronicle Trace [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mAuto.RenderFrame(),
	})

	// 30-31. v0.10.5 Credentials & Plans Modals (en + ru 120x36 + Credentials 80x24 compact).
	engShopV105, err := sim.NewPlayableModernEngine(2035, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       28,
		StartingEducation: 88,
		StartingCashUSD:   4_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		return nil, err
	}
	shopActor := engShopV105.State.Entities.Get(engShopV105.State.ActiveActorID)
	if shopPC, okShopPC, _ := kernel.GetComponent[modern.PersonComponent](shopActor, engShopV105.Components, modern.CompPerson); okShopPC {
		shopPC.Degrees = append(shopPC.Degrees, "bachelors")
		shopPC.EarnedDegrees = append(shopPC.EarnedDegrees,
			modern.EarnedDegree{Tier: "bachelors", MajorID: "cs_ict", CountryISO3: "DEU"},
			modern.EarnedDegree{Tier: "bachelors", MajorID: "medicine_clinical", CountryISO3: "DEU"},
		)
		_ = kernel.SetComponent(shopActor, engShopV105.Components, modern.CompPerson, shopPC)
	}
	rawPlanV105, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "health_plan_plus"})
	_, _ = engShopV105.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawPlanV105})
	rawLicV105, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
	_, _ = engShopV105.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawLicV105})

	mShopV105 := tui.NewModel(engShopV105, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mShopV105.CloseModal("launch_fork")
	mShopV105.OpenCredentialsModal()
	shots = append(shots, shotSpec{
		Name: "30_v0105_credentials_modal_en_120x36", Title: "birthseed — 30 Licenses & Certs Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mShopV105.RenderFrame(),
	})
	mShopV105.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "30_v0105_credentials_modal_ru_120x36", Title: "birthseed — 30 Licenses & Certs Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mShopV105.RenderFrame(),
	})
	mShopV105.Lang = "en"
	mShopV105.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	shots = append(shots, shotSpec{
		Name: "30b_v0105_credentials_en_80x24", Title: "birthseed — 30b Licenses & Certs Modal [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: mShopV105.RenderFrame(),
	})
	mShopV105.CloseModal("credentials")
	mShopV105.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	mShopV105.OpenPlansModal()
	shots = append(shots, shotSpec{
		Name: "31_v0105_plans_modal_en_120x36", Title: "birthseed — 31 Plans & Insurance Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mShopV105.RenderFrame(),
	})
	mShopV105.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "31_v0105_plans_modal_ru_120x36", Title: "birthseed — 31 Plans & Insurance Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mShopV105.RenderFrame(),
	})

	// 32. v0.11.0 Health, Morbidity, Wellness & Pets in [1] Life Desk & [i] Stats Drawer (120x36 en/ru + 80x24 en).
	engHealth, err := sim.NewPlayableModernEngine(99110, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingAge:       29,
		StartingEducation: 82,
		StartingCashUSD:   2_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		return nil, err
	}
	rawPet, _ := sim.MarshalPayload(sim.AdoptPetPayload{Species: "dog"})
	_, _ = engHealth.Apply(kernel.CommandEnvelope{Type: sim.CmdAdoptPet, Payload: rawPet})
	_, _ = engHealth.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy})
	_, _ = engHealth.Apply(kernel.CommandEnvelope{Type: sim.CmdPreventiveScreening})
	if pcEnt := engHealth.State.Entities.Get(engHealth.State.ActiveActorID); pcEnt != nil {
		hc, _, _ := kernel.GetComponent[modern.HealthComponent](pcEnt, engHealth.Components, modern.CompHealth)
		hc.Acute = &modern.AcuteEpisode{
			Kind:        "viral_uri",
			Vector:      "cmnn",
			Severity:    "moderate",
			MonthsLeft:  2,
			TreatedTier: "public",
		}
		hc.Chronics = []modern.ChronicCondition{{Kind: "hypertension", Stage: "managed", Severity: 0.5}}
		_ = kernel.SetComponent(pcEnt, engHealth.Components, modern.CompHealth, hc)
	}

	mHealth := tui.NewModel(engHealth, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mHealth.CloseModal("launch_fork")
	mHealth.ActiveTab = tui.TabDesk
	mHealth.ShowDrawer = true
	mHealth.Lang = "en"
	mHealth.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "32_v0110_health_desk_drawer_en_120x36", Title: "birthseed — 32 Health, Morbidity & Pets Drawer [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})
	mHealth.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "32_v0110_health_desk_drawer_ru_120x36", Title: "birthseed — 32 Health, Morbidity & Pets Drawer [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})

	mHealth.ShowDrawer = false
	mHealth.Lang = "en"
	mHealth.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "32c_v0110_health_char_en_120x36", Title: "birthseed — 32c Health, Leave & Pets Character Panel [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})
	mHealth.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "32c_v0110_health_char_ru_120x36", Title: "birthseed — 32c Health, Leave & Pets Character Panel [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})

	mHealth.Lang = "en"
	mHealth.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	shots = append(shots, shotSpec{
		Name: "32b_v0110_health_desk_en_80x24", Title: "birthseed — 32b Compact Health & Pets Desk [en 80x24]",
		Lang: "en", Width: 80, Height: 24, Frame: mHealth.RenderFrame(),
	})

	// 33. v0.11.0 Severe Acute Illness Medical Decision Interrupt Modal (120x36 en + ru).
	mHealth.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	engHealth.State.PendingInterrupts = append(engHealth.State.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "shot_v0110_health_acute_severe",
		StoryletID: modern.StoryletHealthAcuteSevere,
		Tick:       engHealth.State.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   engHealth.State.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.health_acute_severe.title", nil),
		Body:       kernel.NewTextRef("modern.story.health_acute_severe.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "public_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_public", nil)},
			{ID: "private_care", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_private", nil)},
			{ID: "endure", Label: kernel.NewTextRef("modern.story.health_acute_severe.choice_endure", nil)},
		},
	})
	mHealth.OpenModal("interrupt")
	mHealth.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "33_v0110_health_interrupt_en_120x36", Title: "birthseed — 33 Severe Acute Health Decision [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})
	mHealth.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "33_v0110_health_interrupt_ru_120x36", Title: "birthseed — 33 Severe Acute Health Decision [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHealth.RenderFrame(),
	})

	// 34 & 35. v0.11.1 H2 Interactive Craving Temptation Modal & Habits/Youth Conduct Drawer (120x36 en + ru).
	engHab, err := sim.NewPlayableModernEngine(99111, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       17,
		StartingEducation: 56,
		StartingCashUSD:   400_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		return nil, err
	}
	wsHab := engHab.State
	actorHab := wsHab.Entities.Get(wsHab.ActiveActorID)
	_ = kernel.SetComponent(actorHab, engHab.Components, modern.CompHealth, modern.HealthComponent{
		TherapyActive: true,
		Habits: []modern.HabitTrackState{
			{Kind: modern.HabitSmoking, Stage: modern.HabitStageDependent, ExposureMonths: 14},
			{Kind: modern.HabitAlcohol, Stage: modern.HabitStageRemission, MonthsSober: 3, WithdrawalLeft: 1, RehabBoostUntilTick: wsHab.Clock.Tick + 10},
		},
		YouthConduct: modern.YouthConductState{
			TruancyScore:        42,
			BadCompanyLevel:     1,
			DisciplinaryStrikes: 1,
		},
	})
	wsHab.PendingInterrupts = append(wsHab.PendingInterrupts, kernel.PendingInterrupt{
		ID:         "shot_v0111_craving_alc",
		StoryletID: modern.StoryletHabitCravingAlcohol,
		Tick:       wsHab.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   wsHab.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.habit_craving_alcohol.title", nil),
		Body:       kernel.NewTextRef("modern.story.habit_craving_alcohol.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "resist_craving", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_resist", nil)},
			{ID: "lean_on_support", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_support", nil)},
			{ID: "give_in_lapse", Label: kernel.NewTextRef("modern.story.habit_craving_alcohol.choice_lapse", nil)},
		},
	})

	mHab := tui.NewModel(engHab, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mHab.CloseModal("launch_fork")
	mHab.OpenModal("interrupt")
	mHab.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "34_v0111_craving_modal_en_120x36", Title: "birthseed — 34 Craving Temptation Odds Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHab.RenderFrame(),
	})
	mHab.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "34_v0111_craving_modal_ru_120x36", Title: "birthseed — 34 Craving Temptation Odds Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHab.RenderFrame(),
	})

	wsHab.PendingInterrupts = nil
	mHab.CloseModal("interrupt")
	mHab.ActiveTab = tui.TabDesk
	mHab.ShowDrawer = true
	mHab.Lang = "en"
	shots = append(shots, shotSpec{
		Name: "35_v0111_habits_drawer_en_120x36", Title: "birthseed — 35 Habits & Youth Conduct Drawer [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHab.RenderFrame(),
	})
	mHab.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "35_v0111_habits_drawer_ru_120x36", Title: "birthseed — 35 Habits & Youth Conduct Drawer [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHab.RenderFrame(),
	})

	// 36 & 37. v0.11.2 Hobbies & Pathways Desk/Drawer + Pro Athlete Sports Track Career Screen (120x36 en + ru).
	engHob, err := sim.NewPlayableModernEngine(99112, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingAge:       24,
		StartingEducation: 82,
		StartingCashUSD:   1_500_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		return nil, err
	}
	wsHob := engHob.State
	actorHob := wsHob.Entities.Get(wsHob.ActiveActorID)
	var healthFirmHob, usaPoolHob kernel.EntityID
	for _, fid := range wsHob.Entities.ByKind(kernel.KindFirm) {
		if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](wsHob.Entities.Get(fid), engHob.Components, modern.CompFirm); okF && fc.SectorID == "healthcare" {
			healthFirmHob = fid
			break
		}
	}
	for _, cid := range wsHob.Entities.ByKind(kernel.KindCountry) {
		if cc, okC, _ := kernel.GetComponent[modern.CountryComponent](wsHob.Entities.Get(cid), engHob.Components, modern.CompCountry); okC && cc.ISO3 == "USA" {
			usaPoolHob = cc.HouseholdPoolID
			break
		}
	}
	_ = kernel.SetComponent(actorHob, engHob.Components, modern.CompHobbies, modern.HobbiesComponent{
		Hobbies: []modern.HobbyRecord{
			{
				Discipline: modern.HobbyBasketball, Domain: modern.HobbyDomainSports,
				Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive,
				Skill: 82, Active: true, BandwidthCost: 12, ScholarshipFrac: 1.0,
			},
			{
				Discipline: modern.HobbyCoding, Domain: modern.HobbyDomainTech,
				Tier: modern.HobbyTierElite, PeakTier: modern.HobbyTierElite,
				Skill: 74, Active: true, BandwidthCost: 18, AwardsCount: 1,
			},
			{
				Discipline: modern.HobbyWriting, Domain: modern.HobbyDomainArts,
				Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual,
				Skill: 64, Active: false, BandwidthCost: 6,
			},
		},
		PublishedWorks:      2,
		CompetitionMedals:   1,
		STEMScholarshipFrac: 1.0,
		ProAthletePeakRung:  2,
	})
	wsHob.Contracts.Add(kernel.Contract{
		Kind: "creative_royalty", Direction: kernel.DirectionInflow, Priority: kernel.PriorityEssential,
		Payer: usaPoolHob, Payee: actorHob.ID, Resource: "usd", Amount: 4_500,
		CreatedAt: wsHob.Clock.Tick, ExpiresAt: wsHob.Clock.Tick + 24, Active: true,
	})
	_ = kernel.SetComponent(actorHob, engHob.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: healthFirmHob, CareerDefID: "pro_athlete_starter", SectorID: "healthcare",
		TrackID: "sports", Branch: modern.BranchCore, GradeKey: "junior",
		Rung: 2, MonthlySalary: 1_200_000, Currency: "usd", Performance: 82, TenureMonths: 14,
	})
	if pcHob, okPH, _ := kernel.GetComponent[modern.PersonComponent](actorHob, engHob.Components, modern.CompPerson); okPH {
		pcHob.JobBoardDefIDs = []string{"pro_athlete_allstar", "youth_coach", "chess_grandmaster", "indie_creator"}
		_ = kernel.SetComponent(actorHob, engHob.Components, modern.CompPerson, pcHob)
	}

	mHob := tui.NewModel(engHob, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mHob.CloseModal("launch_fork")
	mHob.ActiveTab = tui.TabDesk
	mHob.ShowDrawer = true
	mHob.PaneScroll = map[string]int{"inspect_drawer": 15}
	mHob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "36_v0112_hobbies_desk_drawer_en_120x36", Title: "birthseed — 36 Hobbies & Pathways Desk + Drawer [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})
	mHob.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "36_v0112_hobbies_desk_drawer_ru_120x36", Title: "birthseed — 36 Hobbies & Pathways Desk + Drawer [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})

	mHob.ShowDrawer = false
	mHob.ActiveTab = tui.TabDesk
	mHob.Lang = "en"
	mHob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "36b_v0112_hobbies_char_en_120x36", Title: "birthseed — 36b Hobbies Compact Life Strip [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})
	mHob.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "36b_v0112_hobbies_char_ru_120x36", Title: "birthseed — 36b Hobbies Compact Life Strip [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})

	mHob.ShowDrawer = false
	mHob.ActiveTab = tui.TabCareer
	mHob.Lang = "en"
	mHob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "37_v0112_pro_athlete_career_en_120x36", Title: "birthseed — 37 Pro Athlete & Pathways Career [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})
	mHob.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "37_v0112_pro_athlete_career_ru_120x36", Title: "birthseed — 37 Pro Athlete & Pathways Career [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mHob.RenderFrame(),
	})

	// 38 & 39. v0.12.0 Categorized Contacts + Compatibility Detail Pane & Online Dating Modal (120x36 en + ru).
	engRom, err := sim.NewPlayableModernEngine(99120, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingAge:         27,
		StartingEducation:   84,
		StartingCashUSD:     2_400_000,
		FamilyWealthClass:   modern.FamilyClassMiddleClass,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		return nil, err
	}
	wsRom := engRom.State
	actorRom := wsRom.Entities.Get(wsRom.ActiveActorID)
	actorRomPC, _, _ := kernel.GetComponent[modern.PersonComponent](actorRom, engRom.Components, modern.CompPerson)
	addRomNPC := func(nameEN, nameRU, natEN, natRU, relKind, stage, origin string, alive bool, strength, romance float64) kernel.EntityID {
		ent := wsRom.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:showcase_npc",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(nameEN),
				"ru": kernel.StrParam(nameRU),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 10, "core:stat:education": 84},
			CreatedAt: wsRom.Clock.Tick,
			Alive:     alive,
		})
		pc := modern.PersonComponent{
			FullNameEN:            nameEN,
			FullNameRU:            nameRU,
			NationalityEN:         natEN,
			NationalityRU:         natRU,
			BiologicalSex:         modern.BioSexFemale,
			GenderIdentity:        modern.GenderWoman,
			RomanticOrientation:   modern.OrientHetero,
			TransitionState:       modern.TransitionNone,
			AgeYears:              26,
			BirthCityID:           actorRomPC.ResidenceCityID,
			ResidenceCityID:       actorRomPC.ResidenceCityID,
			CitizenshipCountryID:  actorRomPC.CitizenshipCountryID,
			ResidenceCountryID:    actorRomPC.ResidenceCountryID,
			TaxResidencyCountryID: actorRomPC.ResidenceCountryID,
			Traits:                []string{"empathetic", "ambitious"},
		}
		if !alive {
			pc.AgeYears = 79
		}
		_ = kernel.SetComponent(ent, engRom.Components, modern.CompPerson, pc)
		if alive && (stage == modern.StageDating || relKind == kernel.RelColleague) {
			_ = kernel.SetComponent(ent, engRom.Components, modern.CompCareer, modern.CareerComponent{
				CareerDefID: "product_manager",
				SectorID:    "tech",
				TrackID:     "corporate",
				Rung:        2,
			})
		}
		startTick := wsRom.Clock.Tick
		if startTick > 8 {
			startTick -= 8
		} else {
			startTick = 0
		}
		rel := kernel.Relation{
			Kind:      relKind,
			From:      actorRom.ID,
			To:        ent.ID,
			Symmetric: true,
			Strength:  strength,
			CreatedAt: startTick,
			Meta: map[string]float64{
				modern.MetaRomance:           romance,
				modern.MetaCompatibility:     84,
				modern.MetaCompatUncertainty: 4,
				modern.MetaStageSince:        float64(startTick),
				modern.MetaRomanceSince:      float64(startTick),
			},
		}
		if origin != "" {
			modern.ReplaceTagPrefix(&rel, "origin:", "origin:"+origin)
		}
		if stage != "" {
			modern.SetRelationStage(&rel, stage, startTick)
		}
		wsRom.Graph.Add(rel)
		return ent.ID
	}
	partnerRomID := addRomNPC("Elena Lindner", "Елена Линднер", "German", "Немка", kernel.RelPartner, modern.StageDating, modern.OriginApp, true, 78, 84)
	addRomNPC("Katrin Schulz", "Катрин Шульц", "German", "Немка", kernel.RelAppMatch, modern.StageAppMatch, modern.OriginApp, true, 24, 18)
	addRomNPC("Jonas Weber", "Йонас Вебер", "German", "Немец", kernel.RelColleague, "", modern.OriginWorkplace, true, 54, 0)
	addRomNPC("Clara Neumann", "Клара Нойманн", "German", "Немка", kernel.RelAcquaintance, modern.StageAcquaintance, modern.OriginHobby, true, 48, 0)
	addRomNPC("Oma Helga", "Бабушка Хельга", "German", "Немка", kernel.RelGrandparent, "", "", false, 85, 0)
	wsRom.Entities.RebuildIndexes()
	wsRom.Graph.RebuildIndexes()

	cfgRomRaw, _ := sim.MarshalPayload(sim.ManageDatingProfilePayload{
		Action:          "configure",
		PlatformStyle:   modern.DatingPlatformSerious,
		Intent:          modern.DatingIntentLongTerm,
		MinAge:          23,
		MaxAge:          33,
		SearchRadius:    modern.DatingRadiusLocal,
		BioPresentation: modern.DatingBioAuthentic,
	})
	_, _ = engRom.Apply(kernel.CommandEnvelope{Type: sim.CmdManageDatingProfile, Payload: cfgRomRaw})

	mRom := tui.NewModel(engRom, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
	mRom.CloseModal("launch_fork")
	mRom.ActiveTab = tui.TabSocial
	socRom := engRom.QuerySocial("en")
	for i, c := range socRom.Contacts {
		if c.PersonID == partnerRomID {
			mRom.SocialCursor = i
			break
		}
	}
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "38_v0120_contacts_courtship_en_120x36", Title: "birthseed — 38 Categorized Contacts & Compatibility [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "38_v0120_contacts_courtship_ru_120x36", Title: "birthseed — 38 Categorized Contacts & Compatibility [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	mRom.OpenDatingModal()
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "39_v0120_online_dating_modal_en_120x36", Title: "birthseed — 39 Online Dating Profile Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "39_v0120_online_dating_modal_ru_120x36", Title: "birthseed — 39 Online Dating Profile Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	// 40-41. v0.12.1 Active Dispute & Reconciliation Modal [R] & Household Finance 4-Scheme Modal [U] (en + ru 120x36).
	mRom.CloseModal("dating")
	relSpID := addRomNPC("Markus Weber", "Маркус Вебер", "German", "Немец", kernel.RelSpouse, modern.StageMarried, modern.OriginWorkplace, true, 68, 72)
	_ = wsRom.Ledger.Mint(wsRom.Clock.Tick, relSpID, "eur", 15_000_000, "shot:spouse")
	if edges := wsRom.Graph.FindBetween(actorRom.ID, relSpID, kernel.RelSpouse); len(edges) > 0 {
		if rel := wsRom.Graph.Get(edges[0]); rel != nil {
			modern.SetRelationTag(rel, "prenup")
			rel.Meta[modern.MetaStrain] = 52
			rel.Meta[modern.MetaLDRTravelActive] = 1
		}
	}
	socConf, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actorRom, engRom.Components, modern.CompSocial)
	socConf.HouseholdFinanceMode = modern.FinanceModeProportional
	socConf.ActiveDisputes = modern.UpsertDispute(socConf.ActiveDisputes, modern.DisputeState{
		ID: "shot_disp_1", PartnerID: relSpID, Topic: modern.DisputeTopicFinances, Severity: 2, CreatedTick: wsRom.Clock.Tick,
	})
	_ = kernel.SetComponent(actorRom, engRom.Components, modern.CompSocial, socConf)

	mRom.OpenDisputeModal()
	mRom.DisputeModalCursor = 1
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "40_v0121_dispute_reconciliation_en_120x36", Title: "birthseed — 40 Active Dispute & Reconciliation Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "40_v0121_dispute_reconciliation_ru_120x36", Title: "birthseed — 40 Active Dispute & Reconciliation Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	mRom.CloseModal("dispute")
	mRom.OpenFinanceModal()
	mRom.FinanceModalCursor = 3
	mRom.FinanceEditMode = modern.FinanceModePartnerSupported
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "41_v0121_household_finance_modal_en_120x36", Title: "birthseed — 41 Household Finance 4-Scheme Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "41_v0121_household_finance_modal_ru_120x36", Title: "birthseed — 41 Household Finance 4-Scheme Modal [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	// 42-43. v0.12.2 Expanded Relationships (Poly/Affair/Expecting badges) & Contraception Modal [K] (en + ru 120x36).
	mRom.CloseModal("finance")
	actorRom.BaseStats["core:stat:stress"] = 22
	if apc, ok, _ := kernel.GetComponent[modern.PersonComponent](actorRom, engRom.Components, modern.CompPerson); ok {
		apc.ContraceptionStance = modern.ContraceptionLARC
		apc.PregnancyMonthsLeft = 6
		_ = kernel.SetComponent(actorRom, engRom.Components, modern.CompPerson, apc)
	}
	if spEdges := wsRom.Graph.FindBetween(actorRom.ID, relSpID, kernel.RelSpouse); len(spEdges) > 0 {
		if spRel := wsRom.Graph.Get(spEdges[0]); spRel != nil {
			modern.SetRelationMode(spRel, modern.RelModePolyPrimary)
		}
	}
	loverShotID := addRomNPC("Camille Laurent", "Камиль Лоран", "French", "Француз", kernel.RelPartner, modern.StageSteadyNonMarital, modern.OriginMutual, false, 70, 78)
	if affEdges := wsRom.Graph.FindBetween(actorRom.ID, loverShotID, kernel.RelPartner); len(affEdges) > 0 {
		if affRel := wsRom.Graph.Get(affEdges[0]); affRel != nil {
			modern.SetRelationMode(affRel, modern.RelModeAffairSecret)
		}
	}
	addRomNPC("Jonas Meyer", "Йонас Майер", "German", "Немец", kernel.RelFling, modern.StageCasual, modern.OriginNightlife, true, 52, 64)
	for i, c := range engRom.QuerySocial("en").Contacts {
		if c.PersonID == loverShotID {
			mRom.SocialCursor = i
			break
		}
	}
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "42_v0122_expanded_relationships_poly_affair_en_120x36", Title: "birthseed — 42 Expanded Relationships (Poly, Secret Affair, Expecting) [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "42_v0122_expanded_relationships_poly_affair_ru_120x36", Title: "birthseed — 42 Расширенные отношения (поли, роман, ожидание) [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	mRom.OpenContraceptionModal()
	mRom.ContraceptionModalCursor = 2
	mRom.ContraceptionEditStance = modern.ContraceptionLARC
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "43_v0122_contraception_modal_en_120x36", Title: "birthseed — 43 Contraception & Family Planning Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "43_v0122_contraception_modal_ru_120x36", Title: "birthseed — 43 Модальное окно контрацепции [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	// 44-45. v0.13.0 Social Circles Modal [O] & People Networking / VIP Pins / Labeled Finances [en + ru 120x36].
	mRom.CloseModal("contraception")
	invShotID := addRomNPC("Elena Kuznetsova", "Елена Кузнецова", "American", "Американка", kernel.RelInvestor, modern.StageAcquaintance, modern.OriginWorkplace, true, 78, 0)
	if invEdges := wsRom.Graph.FindBetween(actorRom.ID, invShotID, kernel.RelInvestor); len(invEdges) > 0 {
		if invRel := wsRom.Graph.Get(invEdges[0]); invRel != nil {
			modern.SetRelationTag(invRel, "tier:vc")
			invRel.Meta[modern.MetaInfluence] = 0.88
			invRel.Meta[modern.MetaFavor] = 2.0
		}
	}
	rivShotID := addRomNPC("Marcus Cole", "Маркус Коул", "American", "Американец", kernel.RelRival, modern.StageAcquaintance, modern.OriginWorkplace, true, 32, 0)
	if rivEdges := wsRom.Graph.FindBetween(actorRom.ID, rivShotID, kernel.RelRival); len(rivEdges) > 0 {
		if rivRel := wsRom.Graph.Get(rivEdges[0]); rivRel != nil {
			rivRel.Meta[modern.MetaRivalry] = 65
		}
	}
	rawPinShot, _ := sim.MarshalPayload(sim.SetContactPinPayload{TargetID: invShotID, Pin: modern.PinHigh})
	_, _ = engRom.Apply(kernel.CommandEnvelope{Type: sim.CmdSetContactPin, Payload: rawPinShot})
	rawPrioShot, _ := sim.MarshalPayload(sim.SetSocialPriorityPayload{Circle: modern.CircleWork, Priority: modern.PrioHigh})
	_, _ = engRom.Apply(kernel.CommandEnvelope{Type: sim.CmdSetSocialPriority, Payload: rawPrioShot})

	mRom.OpenSocialCirclesModal()
	mRom.SocialCirclesCursor = 3
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "44_v0130_social_circles_modal_en_120x36", Title: "birthseed — 44 Social Circles & Priorities Modal [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "44_v0130_social_circles_modal_ru_120x36", Title: "birthseed — 44 Круги общения и приоритеты [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	mRom.CloseModal("social_circles")
	mRom.ActiveTab = tui.TabSocial
	mRom.ShowDrawer = true
	for i, c := range engRom.QuerySocial("en").Contacts {
		if c.PersonID == invShotID {
			mRom.SocialCursor = i
			break
		}
	}
	mRom.Lang = "en"
	mRom.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	shots = append(shots, shotSpec{
		Name: "45_v0130_people_networking_vip_en_120x36", Title: "birthseed — 45 People Networking, VIP Pins & Labeled Finances [en 120x36]",
		Lang: "en", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})
	mRom.Lang = "ru"
	shots = append(shots, shotSpec{
		Name: "45_v0130_people_networking_vip_ru_120x36", Title: "birthseed — 45 Люди: нетворкинг, VIP и статусы финансов [ru 120x36]",
		Lang: "ru", Width: 120, Height: 36, Frame: mRom.RenderFrame(),
	})

	// 46-47. v0.13.1 Identity, Heritage, Beliefs & Church Tax Modal + People Host Law & Heritage Detail [en + ru 120x36].
	engID, err := sim.NewPlayableModernEngine(99131, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingAge:         27,
		StartingCashUSD:     3_500_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
		ReligionOverride:    string(modern.ReligionCatholic),
		ReligiosityOverride: string(modern.ReligiosityObservant),
	})
	if err != nil {
		return nil, err
	}
	wsID := engID.State
	actorID := wsID.Entities.Get(wsID.ActiveActorID)
	if pcID, okID, _ := kernel.GetComponent[modern.PersonComponent](actorID, engID.Components, modern.CompPerson); okID {
		pcID.Heritage = []modern.HeritageShare{
			{EthnicityID: "german", WeightBPS: 7500},
			{EthnicityID: "turkish", WeightBPS: 2500},
		}
		_ = kernel.SetComponent(actorID, engID.Components, modern.CompPerson, pcID)

		trID := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindTreasury, Alive: true})
		hhID := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindPool, Alive: true})
		cITA := wsID.Entities.Add(kernel.Entity{Kind: kernel.KindCountry, Alive: true})
		_ = kernel.SetComponent(cITA, engID.Components, modern.CompCountry, modern.CountryComponent{ISO3: "ITA", Currency: "eur", CPIIndex: 1.0, TreasuryID: trID.ID, HouseholdPoolID: hhID.ID})
		cityRM := wsID.Entities.Add(kernel.Entity{
			Kind:    kernel.KindCity,
			DefID:   "world:city:ita_rome",
			Alive:   true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Rome"), "ru": kernel.StrParam("Рим")}),
		})
		_ = kernel.SetComponent(cityRM, engID.Components, modern.CompCity, modern.CityComponent{CountryID: cITA.ID, MedianFormalWage: 300_000, MonthlyDepthUSD: 1_000_000_000})

		partnerShot := wsID.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Marco Conti"), "ru": kernel.StrParam("Марко Конти")}),
		})
		_ = kernel.SetComponent(partnerShot, engID.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Marco Conti", FullNameRU: "Марко Конти", NationalityEN: "Italian", NationalityRU: "Итальянец",
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHomo,
			Heritage:   []modern.HeritageShare{{EthnicityID: "italian", WeightBPS: 10_000}},
			ReligionID: string(modern.ReligionCatholic), Religiosity: string(modern.ReligiosityCultural),
			AgeYears: 28, ResidenceCountryID: pcID.ResidenceCountryID, ResidenceCityID: pcID.ResidenceCityID,
		})
		wsID.Graph.Add(kernel.Relation{
			From: actorID.ID, To: partnerShot.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 86,
			Tags: []string{modern.StageEngaged},
			Meta: map[string]float64{modern.MetaRomance: 84, modern.MetaCompatibility: 79, modern.MetaInfluence: 0.72},
		})

		mID := tui.NewModel(engID, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		mID.CloseModal("launch_fork")
		mID.OpenIdentityModal()
		mID.IdentityModalCursor = 4 // highlight Church Tax opt-out in DEU Berlin
		mID.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "46_v0131_identity_beliefs_modal_en_120x36", Title: "birthseed — 46 Identity, Heritage, Beliefs & Host Law [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mID.RenderFrame(),
		})
		mID.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "46_v0131_identity_beliefs_modal_ru_120x36", Title: "birthseed — 46 Идентичность, наследие, убеждения и закон [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mID.RenderFrame(),
		})

		// Shot 47: Move actor & partner to ITA (Civil Union CU host) and show People + Inspect Drawer!
		mID.CloseModal("identity")
		pcID.ResidenceCountryID = cITA.ID
		pcID.ResidenceCityID = cityRM.ID
		_ = kernel.SetComponent(actorID, engID.Components, modern.CompPerson, pcID)
		mID.ActiveTab = tui.TabSocial
		mID.ShowDrawer = true
		for i, c := range engID.QuerySocial("en").Contacts {
			if c.PersonID == partnerShot.ID {
				mID.SocialCursor = i
				break
			}
		}
		mID.Lang = "en"
		mID.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "47_v0131_people_heritage_law_en_120x36", Title: "birthseed — 47 People Heritage, Beliefs & Civil Union Law [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mID.RenderFrame(),
		})
		mID.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "47_v0131_people_heritage_law_ru_120x36", Title: "birthseed — 47 Люди: наследие, убеждения и гражд. союз [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mID.RenderFrame(),
		})
	}

	// Shots 48-49 (v0.13.2): Family Planning & Reproduction Modal + Active Pregnancy / Parental Leave Desk & Drawer
	engFP, err := sim.NewPlayableModernEngine(13290, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		CountryISO3:         "SWE",
		CityDefID:           "world:city:swe_stockholm",
		StartingAge:         35,
		StartingCashUSD:     25_000_000,
		BiologicalSex:       modern.BioSexFemale,
		GenderIdentity:      modern.GenderWoman,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		return nil, err
	}
	wsFP := engFP.State
	actorFP := wsFP.Entities.Get(wsFP.ActiveActorID)
	if pcFP, okFP, _ := kernel.GetComponent[modern.PersonComponent](actorFP, engFP.Components, modern.CompPerson); okFP {
		pcFP.Heritage = []modern.HeritageShare{{EthnicityID: "nordic_majority", WeightBPS: 10_000}}
		pcFP.PregnancyMonthsLeft = 5
		pcFP.PregnancyFetusCount = 1
		pcFP.PregnancyConfirmed = true
		pcFP.PrenatalPrepTier = modern.PrenatalPrepStandard
		_ = kernel.SetComponent(actorFP, engFP.Components, modern.CompPerson, pcFP)
		_ = kernel.SetComponent(actorFP, engFP.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: 99, EmployerCountryID: pcFP.ResidenceCountryID, EmployerCityID: pcFP.ResidenceCityID,
			CareerDefID: "software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
			Currency: "sek", MonthlySalary: 550_000,
		})
		partnerFP := wsFP.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Erik Lindberg"), "ru": kernel.StrParam("Эрик Линдберг")}),
		})
		_ = kernel.SetComponent(partnerFP, engFP.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Erik Lindberg", FullNameRU: "Эрик Линдберг", NationalityEN: "Swedish", NationalityRU: "Швед",
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan, RomanticOrientation: modern.OrientHetero,
			Heritage: []modern.HeritageShare{{EthnicityID: "nordic_majority", WeightBPS: 10_000}},
			AgeYears: 36, ResidenceCountryID: pcFP.ResidenceCountryID, ResidenceCityID: pcFP.ResidenceCityID,
		})
		wsFP.Graph.Add(kernel.Relation{
			From: actorFP.ID, To: partnerFP.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90,
			Tags: []string{modern.StageMarried},
			Meta: map[string]float64{modern.MetaRomance: 88, modern.MetaCompatibility: 84, modern.MetaInfluence: 0.70},
		})

		mFP := tui.NewModel(engFP, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		mFP.CloseModal("launch_fork")
		mFP.ActiveTab = tui.TabSocial
		mFP.OpenFamilyPlanModal()
		mFP.FamilyPlanModalCursor = 1 // Highlight Prenatal Care upgrade
		mFP.FamilyPlanPrepIdx = 1     // Comprehensive NIPT Care
		mFP.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "48_v0132_family_plan_modal_en_120x36", Title: "birthseed — 48 Family Planning & Reproduction Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mFP.RenderFrame(),
		})
		mFP.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "48_v0132_family_plan_modal_ru_120x36", Title: "birthseed — 48 Планирование семьи и репродукция [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mFP.RenderFrame(),
		})

		// Shot 49: Active Parental Leave + Adoption Waitlist on Desk & Inspect Drawer.
		mFP.CloseModal("family_plan")
		pcFP.PregnancyMonthsLeft = 0
		pcFP.ParentalLeaveUntilTick = wsFP.Clock.Tick + 6
		pcFP.ParentalLeavePayRatio = 0.80
		_ = kernel.SetComponent(actorFP, engFP.Components, modern.CompPerson, pcFP)
		socFP, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actorFP, engFP.Components, modern.CompSocial)
		socFP.ActiveAdoption = &modern.AdoptionState{Bracket: modern.AdoptBracketYoung, MonthsLeft: 7, TotalMonths: 11}
		_ = kernel.SetComponent(actorFP, engFP.Components, modern.CompSocial, socFP)
		mFP.ActiveTab = tui.TabDesk
		mFP.ShowDrawer = true
		mFP.Lang = "en"
		mFP.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "49_v0132_pregnancy_parental_leave_desk_en_120x36", Title: "birthseed — 49 Parental Leave, Adoption & Family Status [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mFP.RenderFrame(),
		})
		mFP.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "49_v0132_pregnancy_parental_leave_desk_ru_120x36", Title: "birthseed — 49 Декрет, усыновление и статус семьи [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mFP.RenderFrame(),
		})
	}

	// Shots 50-51 (v0.13.3): Estate, Wills, Term Life Modal & Playable Minor-Heir End Screen.
	if engEst, err := sim.NewPlayableModernEngine(13320, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 42, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 95_000_000, StartingEducation: 85, AutoPilotGuardrails: false,
	}); err == nil {
		wsEst := engEst.State
		actorEst := wsEst.Entities.Get(wsEst.ActiveActorID)
		pcEst, _, _ := kernel.GetComponent[modern.PersonComponent](actorEst, engEst.Components, modern.CompPerson)

		minorHeir := wsEst.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Mia Weber"), "ru": kernel.StrParam("Миа Вебер")}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 94, "core:stat:stress": 5},
		})
		_ = kernel.SetComponent(minorHeir, engEst.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Mia Weber", FullNameRU: "Миа Вебер", BirthTick: wsEst.Clock.Tick - 9*12, AgeYears: 9,
			ResidenceCountryID: pcEst.ResidenceCountryID, ResidenceCityID: pcEst.ResidenceCityID, TaxResidencyCountryID: pcEst.TaxResidencyCountryID,
		})
		wsEst.Graph.Add(kernel.Relation{From: actorEst.ID, To: minorHeir.ID, Kind: kernel.RelChild, Strength: 95, CreatedAt: wsEst.Clock.Tick})
		wsEst.Graph.Add(kernel.Relation{From: minorHeir.ID, To: actorEst.ID, Kind: kernel.RelParent, Strength: 95, CreatedAt: wsEst.Clock.Tick})

		adultHeir := wsEst.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Lukas Weber"), "ru": kernel.StrParam("Лукас Вебер")}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 90, "core:stat:stress": 8},
		})
		_ = kernel.SetComponent(adultHeir, engEst.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Lukas Weber", FullNameRU: "Лукас Вебер", BirthTick: wsEst.Clock.Tick - 24*12, AgeYears: 24,
			ResidenceCountryID: pcEst.ResidenceCountryID, ResidenceCityID: pcEst.ResidenceCityID, TaxResidencyCountryID: pcEst.TaxResidencyCountryID,
		})
		wsEst.Graph.Add(kernel.Relation{From: actorEst.ID, To: adultHeir.ID, Kind: kernel.RelChild, Strength: 85, CreatedAt: wsEst.Clock.Tick})
		wsEst.Graph.Add(kernel.Relation{From: adultHeir.ID, To: actorEst.ID, Kind: kernel.RelParent, Strength: 85, CreatedAt: wsEst.Clock.Tick})

		for attempt := 0; attempt < 12 && len(engEst.QueryBusinesses("en")) == 0; attempt++ {
			rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{CityID: pcEst.ResidenceCityID, SectorID: "tech", SeedCapital: 5_000_000})
			_, _ = engEst.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})
		}
		if bRows := engEst.QueryBusinesses("en"); len(bRows) > 0 {
			rawAss, _ := sim.MarshalPayload(sim.AssignBusinessHeirPayload{BusinessID: bRows[0].BusinessID, HeirID: adultHeir.ID})
			_, _ = engEst.Apply(kernel.CommandEnvelope{Type: sim.CmdAssignBusinessHeir, Payload: rawAss})
		}
		rawWill, _ := sim.MarshalPayload(sim.SetWillPayload{
			Preset: modern.WillPresetPrimaryHeir, PrimaryHeirID: minorHeir.ID, GuardianID: adultHeir.ID,
		})
		_, _ = engEst.Apply(kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: rawWill})
		rawTL, _ := sim.MarshalPayload(sim.ManageTermLifePayload{Action: "enroll", Tier: modern.TermLifeTier5x})
		_, _ = engEst.Apply(kernel.CommandEnvelope{Type: sim.CmdManageTermLife, Payload: rawTL})

		mEst := tui.NewModel(engEst, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		mEst.CloseModal("launch_fork")
		mEst.ActiveTab = tui.TabSocial
		mEst.OpenEstateModal()
		mEst.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "50_v0133_estate_wills_modal_en_120x36", Title: "birthseed — 50 Formal Wills, Forced Heirship & Term Life [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mEst.RenderFrame(),
		})
		mEst.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "50_v0133_estate_wills_modal_ru_120x36", Title: "birthseed — 50 Завещание, обязательная доля и страховка [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mEst.RenderFrame(),
		})

		// Shot 51: End-of-Life screen with Minor Heir [Trust <18] & 2% Formal Will Probate.
		mEst.CloseModal("estate")
		actorEst.Alive = false
		pcEst.DeathCauseKey = modern.DeathCauseCardiovascular
		_ = kernel.SetComponent(actorEst, engEst.Components, modern.CompPerson, pcEst)
		mEst.OpenModal("end_screen")
		mEst.EndHeirCursor = 0
		mEst.Lang = "en"
		mEst.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "51_v0133_minor_heir_endscreen_handover_en_120x36", Title: "birthseed — 51 End Screen Minor Guardianship Trust & Heir [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mEst.RenderFrame(),
		})
		mEst.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "51_v0133_minor_heir_endscreen_handover_ru_120x36", Title: "birthseed — 51 Итоги жизни и детский траст наследника [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mEst.RenderFrame(),
		})
	}

	// Shots 52-54 (v0.14.0): World Relocation Price UI, Visas & Citizenship Modal, Languages & Courses Modal.
	if engMob, err := sim.NewPlayableModernEngine(14030, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 95_000_000, StartingEducation: 88, AutoPilotGuardrails: false,
	}); err == nil {
		wsMob := engMob.State
		actMob := wsMob.Entities.Get(wsMob.ActiveActorID)
		pcMob, _, _ := kernel.GetComponent[modern.PersonComponent](actMob, engMob.Components, modern.CompPerson)
		pcMob.LanguageFluencies[modern.LangEnglish] = 78.0
		pcMob.LanguageFluencies[modern.LangJapanese] = 42.0
		pcMob.ActiveLanguageCourse = modern.LangJapanese
		pcMob.CountryStayMonths["USA"] = 18
		_ = kernel.SetComponent(actMob, engMob.Components, modern.CompPerson, pcMob)

		mMob := tui.NewModel(engMob, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		mMob.CloseModal("launch_fork")
		mMob.ActiveTab = tui.TabWorld
		for i, ci := range engMob.QueryWorld("en").Cities {
			if ci.CountryISO3 == "USA" {
				mMob.CityCursor = i
				break
			}
		}

		// Shot 52: World tab showing upfront Move/Visa/ExitTax/COL prices & [V] button.
		mMob.Lang = "en"
		mMob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "52_v0140_world_relocation_prices_en_120x36", Title: "birthseed — 52 World Relocation Prices & Visa Status [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})
		mMob.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "52_v0140_world_relocation_prices_ru_120x36", Title: "birthseed — 52 Мир: цены переезда и статус виз [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})

		// Shot 53: [V] Visas & Citizenship Modal (USA selected).
		mMob.OpenMobilityModal("USA")
		mMob.MobilitySection = 0
		mMob.Lang = "en"
		mMob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "53_v0140_visas_citizenship_modal_en_120x36", Title: "birthseed — 53 Visas, Residency & Citizenship Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})
		mMob.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "53_v0140_visas_citizenship_modal_ru_120x36", Title: "birthseed — 53 Визы, ВНЖ и гражданство [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})

		// Shot 54: [V] Languages & Courses Modal (active Japanese course).
		mMob.OpenMobilityModal("JPN")
		mMob.MobilitySection = 1
		mMob.Lang = "en"
		mMob.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "54_v0140_languages_courses_modal_en_120x36", Title: "birthseed — 54 Languages & Courses Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})
		mMob.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "54_v0140_languages_courses_modal_ru_120x36", Title: "birthseed — 54 Языки и курсы [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: mMob.RenderFrame(),
		})
	}

	// Shots 55-57 (v0.14.1): Study Abroad Destination Picker, Accompanying Family Preview Toggle, WHV/Spouse Visas Modal.
	if engV141, err := sim.NewPlayableModernEngine(14130, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 95_000_000, StartingEducation: 88, AutoPilotGuardrails: false,
	}); err == nil {
		ws141 := engV141.State
		act141 := ws141.Entities.Get(ws141.ActiveActorID)
		pc141, _, _ := kernel.GetComponent[modern.PersonComponent](act141, engV141.Components, modern.CompPerson)
		pc141.EarnedDegrees = []modern.EarnedDegree{{Tier: modern.DegreeBachelors, MajorID: "cs_ict", CountryISO3: "DEU"}}
		pc141.Degrees = []string{modern.DegreeBachelors}
		pc141.LanguageFluencies[modern.LangEnglish] = 82.0
		_ = kernel.SetComponent(act141, engV141.Components, modern.CompPerson, pc141)

		var deuID, usaID, deuCityID, usaCityID kernel.EntityID
		for _, cid := range ws141.Entities.ByKind(kernel.KindCountry) {
			if cEnt := ws141.Entities.Get(cid); cEnt != nil {
				if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, engV141.Components, modern.CompCountry); ok {
					switch cc.ISO3 {
					case "DEU":
						deuID = cid
					case "USA":
						usaID = cid
					}
				}
			}
		}
		for _, ci := range engV141.QueryWorld("en").Cities {
			if ci.CountryISO3 == "DEU" && deuCityID == 0 {
				deuCityID = ci.CityID
			} else if ci.CountryISO3 == "USA" && usaCityID == 0 {
				usaCityID = ci.CityID
			}
		}
		spEnt := ws141.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Smith"), "ru": kernel.StrParam("Алекс Смит")}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 86, "core:stat:education": 74},
		})
		_ = kernel.SetComponent(spEnt, engV141.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 25, CitizenshipCountryID: usaID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
		})
		spRel := kernel.Relation{From: act141.ID, To: spEnt.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 90, CreatedAt: 0}
		modern.SetRelationStage(&spRel, modern.StageMarried, 0)
		ws141.Graph.Add(spRel)

		childEnt := ws141.Entities.Add(kernel.Entity{
			Kind:      kernel.KindPerson,
			Alive:     true,
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 92},
		})
		_ = kernel.SetComponent(childEnt, engV141.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 4, CitizenshipCountryID: deuID, ResidenceCountryID: deuID, ResidenceCityID: deuCityID,
		})
		ws141.Graph.Add(kernel.Relation{From: act141.ID, To: childEnt.ID, Kind: kernel.RelChild, Strength: 95})

		m141 := tui.NewModel(engV141, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		m141.CloseModal("launch_fork")

		// Shot 55: Education Modal with Study Abroad picker switched to USA (Step 3 University & Tuition).
		m141.OpenEducationModal()
		for range 8 {
			if m141.EduTargetISO == "USA" {
				break
			}
			m141.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{']'}})
		}
		catUS := engV141.QueryEducationCatalogForCountry("en", m141.EduTargetISO)
		for i, d := range catUS.Degrees {
			if d.Tier == modern.DegreeMasters {
				m141.EduTierCursor = i
				break
			}
		}
		m141.EduStep = 2
		m141.Lang = "en"
		m141.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "55_v0141_study_abroad_modal_en_120x36", Title: "birthseed — 55 Study Abroad Country Picker & Tuition [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
		m141.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "55_v0141_study_abroad_modal_ru_120x36", Title: "birthseed — 55 Обучение за рубежом и стоимость [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
		m141.CloseModal("education")

		// Shot 56: Preview Modal with Accompanying Family [F] toggle (+35% move cost) for cross-border Relocation.
		modern.UpsertVisaRecord(&pc141, modern.VisaRecord{
			CountryISO3: "USA", CountryID: usaID, Kind: modern.VisaSpouseFamily, SponsorSpouseID: spEnt.ID,
			GrantedAtTick: 0, ExpiresAtTick: 24, WorkRight: modern.WorkRightFull,
		})
		_ = kernel.SetComponent(act141, engV141.Components, modern.CompPerson, pc141)

		rawRel141, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: usaCityID, AccompanyFamily: true})
		m141.Lang = "en"
		m141.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRel141})
		m141.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "56_v0141_family_preview_toggle_en_120x36", Title: "birthseed — 56 Accompanying Family Preview Toggle (+35%) [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
		m141.Lang = "ru"
		m141.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRel141})
		shots = append(shots, shotSpec{
			Name: "56_v0141_family_preview_toggle_ru_120x36", Title: "birthseed — 56 Переезд с семьёй (+35%) в окне предпросмотра [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
		m141.Update(tea.KeyMsg{Type: tea.KeyEsc})
		modern.RemoveVisaRecord(&pc141, "USA", modern.VisaSpouseFamily)
		_ = kernel.SetComponent(act141, engV141.Components, modern.CompPerson, pc141)

		// Shot 57: [V] Mobility Modal showing all 7 visa pathways including Working Holiday (SWT) and Spouse/Family Visa.
		pc141.EnrolledDegree = modern.DegreeMasters
		_ = kernel.SetComponent(act141, engV141.Components, modern.CompPerson, pc141)
		ws141.Clock.Tick = 12
		m141.OpenMobilityModal("USA")
		m141.MobilitySection = 0
		m141.MobilityCursor = 2
		m141.Lang = "en"
		m141.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "57_v0141_whv_spouse_visas_modal_en_120x36", Title: "birthseed — 57 Working Holiday & Spouse/Family Visas [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
		m141.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "57_v0141_whv_spouse_visas_modal_ru_120x36", Title: "birthseed — 57 Визы Work & Travel и семейная виза [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m141.RenderFrame(),
		})
	}

	// Shots 58-60 (v0.14.2): World MNC Transfer [T], ICT Family Preview [F], Digital Nomad Visa & Expat Tax Modal [V].
	if engV142, err := sim.NewPlayableModernEngine(14250, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 65_000_000, StartingEducation: 90, AutoPilotGuardrails: false,
	}); err == nil {
		ws142 := engV142.State
		act142 := ws142.Entities.Get(ws142.ActiveActorID)
		pc142, _, _ := kernel.GetComponent[modern.PersonComponent](act142, engV142.Components, modern.CompPerson)
		act142.BaseStats["core:stat:reputation"] = 84

		var techMNCID kernel.EntityID
		for _, fid := range ws142.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws142.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](fEnt, engV142.Components, modern.CompFirm); ok && fc.CityID == pc142.ResidenceCityID && fc.SectorID == "tech" && fc.MNCGroupID != "" {
				techMNCID = fid
				break
			}
		}
		if techMNCID != 0 {
			ws142.Graph.Add(kernel.Relation{From: act142.ID, To: techMNCID, Kind: kernel.RelEmployedBy, CreatedAt: 0})
			_ = kernel.SetComponent(act142, engV142.Components, modern.CompCareer, modern.CareerComponent{
				EmployerID: techMNCID, EmployerCityID: pc142.ResidenceCityID, EmployerCountryID: pc142.ResidenceCountryID,
				CareerDefID: "principal_architect", SectorID: "tech", TrackID: "tech", Rung: 4, RemoteTier: modern.RemoteGlobal,
				Currency: "usd", MonthlySalary: 1_450_000, BaseMonthlySalary: 1_450_000, TenureMonths: 26, Performance: 94,
			})
		}

		sp142 := ws142.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: true,
			NameRef:   kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Elena Miller"), "ru": kernel.StrParam("Елена Миллер")}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 80},
		})
		_ = kernel.SetComponent(sp142, engV142.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 28, CitizenshipCountryID: pc142.CitizenshipCountryID, ResidenceCountryID: pc142.ResidenceCountryID, ResidenceCityID: pc142.ResidenceCityID,
		})
		spRel142 := kernel.Relation{From: act142.ID, To: sp142.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 91}
		modern.SetRelationStage(&spRel142, modern.StageMarried, 0)
		ws142.Graph.Add(spRel142)

		prtID, pErr := engV142.PromoteCountryToActive("PRT")
		if pErr == nil && prtID != 0 {
			pc142.TaxResidencyCountryID = prtID
			modern.UpsertVisaRecord(&pc142, modern.VisaRecord{
				CountryISO3: "PRT", CountryID: prtID, Kind: modern.VisaDigitalNomad,
				GrantedAtTick: 0, ExpiresAtTick: 24, WorkRight: modern.WorkRightRemoteOnly,
				ExpatFlatTaxRate: 0.20, ExpatTaxActiveUntil: ws142.Clock.Tick + 120,
			})
		}
		pc142.NomadBurnoutActive = true
		_ = kernel.SetComponent(act142, engV142.Components, modern.CompPerson, pc142)

		m142 := tui.NewModel(engV142, tui.Options{Lang: "en", ForceColorUnicode: true, NerdFonts: false, Width: 120, Height: 36})
		m142.CloseModal("launch_fork")
		m142.ActiveTab = tui.TabWorld

		world142 := engV142.QueryWorld("en")
		var berlinID kernel.EntityID
		for i, ci := range world142.Cities {
			if ci.CountryISO3 == "DEU" && ci.IsMNCHub {
				m142.CityCursor = i
				berlinID = ci.CityID
				break
			}
		}

		// Shot 58: TabWorld with MNC hub tag and active [T: MNC Transfer] button.
		m142.Lang = "en"
		m142.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "58_v0142_world_mnc_transfer_en_120x36", Title: "birthseed — 58 World & Cities MNC Hub & Intra-Company Transfer [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m142.RenderFrame(),
		})
		m142.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "58_v0142_world_mnc_transfer_ru_120x36", Title: "birthseed — 58 Мир и города: хабы MNC и перевод по работе [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m142.RenderFrame(),
		})

		// Shot 59: CmdRequestICT Action Preview with [F] Family toggle and expat compensation deltas.
		if berlinID != 0 {
			rawICT142, _ := sim.MarshalPayload(sim.RequestICTPayload{TargetCityID: berlinID, AccompanyFamily: true})
			m142.Lang = "en"
			m142.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawICT142})
			m142.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			shots = append(shots, shotSpec{
				Name: "59_v0142_ict_preview_family_en_120x36", Title: "birthseed — 59 MNC Intra-Company Transfer Preview & Family Toggle [en 120x36]",
				Lang: "en", Width: 120, Height: 36, Frame: m142.RenderFrame(),
			})
			m142.Lang = "ru"
			m142.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdRequestICT, Payload: rawICT142})
			shots = append(shots, shotSpec{
				Name: "59_v0142_ict_preview_family_ru_120x36", Title: "birthseed — 59 Предпросмотр перевода MNC с семьёй [ru 120x36]",
				Lang: "ru", Width: 120, Height: 36, Frame: m142.RenderFrame(),
			})
			m142.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}

		// Shot 60: [V] Mobility Modal targeting ESP showing Digital Nomad Visa eligible odds + IFICI Tax Regime & Nomad Burnout.
		m142.OpenMobilityModal("ESP")
		m142.MobilitySection = 0
		m142.MobilityCursor = 3
		m142.Lang = "en"
		m142.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "60_v0142_digital_nomad_visas_tax_en_120x36", Title: "birthseed — 60 Digital Nomad Visa, Expat Tax & Nomad Burnout [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m142.RenderFrame(),
		})
		m142.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "60_v0142_digital_nomad_visas_tax_ru_120x36", Title: "birthseed — 60 Виза цифрового кочевника, налоговый режим и выгорание [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m142.RenderFrame(),
		})
	}

	// --- v0.14.3 Shots (Compulsory Military Service / Conscription & Deferments) ---
	if eng143, err143 := sim.NewPlayableModernEngine(14380, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 19, BiologicalSex: modern.BioSexMale,
		CountryISO3: "TUR", CityDefID: "modern:city:istanbul", StartingCashUSD: 25_000_000,
	}); err143 == nil {
		act143 := eng143.State.Entities.Get(eng143.State.ActiveActorID)
		pc143, _, _ := kernel.GetComponent[modern.PersonComponent](act143, eng143.Components, modern.CompPerson)
		pc143.EnrolledDegree = modern.DegreeBachelors
		pc143.EnrolledMajor = "computer_science"
		pc143.DegreeMonthsLeft = 24
		pc143.SecondaryCompleted = true
		_ = kernel.SetComponent(act143, eng143.Components, modern.CompPerson, pc143)

		var callupID string
		for step := 0; step < 30; step++ {
			if len(eng143.State.PendingInterrupts) > 0 {
				h := eng143.State.PendingInterrupts[0]
				if h.StoryletID == modern.StoryletConscriptionCallup {
					callupID = h.ID
					break
				}
				cID := ""
				if len(h.Choices) > 0 {
					cID = h.Choices[0].ID
				}
				rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: h.ID, ChoiceID: cID})
				_, _ = eng143.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
				continue
			}
			_, _ = eng143.StepOneTick()
		}

		if callupID != "" {
			m143 := tui.NewModel(eng143, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
			m143.CloseModal("launch_fork")
			m143.OpenModal("interrupt")
			m143.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			shots = append(shots, shotSpec{
				Name: "61_v0143_conscription_callup_en_120x36", Title: "birthseed — 61 Compulsory Military Call-Up Notice & Deferment/Buyout [en 120x36]",
				Lang: "en", Width: 120, Height: 36, Frame: m143.RenderFrame(),
			})
			m143.Lang = "ru"
			shots = append(shots, shotSpec{
				Name: "61_v0143_conscription_callup_ru_120x36", Title: "birthseed — 61 Повестка на срочную военную службу, отсрочка и откуп [ru 120x36]",
				Lang: "ru", Width: 120, Height: 36, Frame: m143.RenderFrame(),
			})

			rawServe, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: callupID, ChoiceID: "serve_active"})
			_, _ = eng143.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawServe})
			m143.CloseModal("interrupt")
			m143.Lang = "en"
			m143.ActiveTab = tui.TabDesk
			m143.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
			shots = append(shots, shotSpec{
				Name: "62_v0143_conscription_active_service_en_120x36", Title: "birthseed — 62 Desk Active Military Service Status & Pause [en 120x36]",
				Lang: "en", Width: 120, Height: 36, Frame: m143.RenderFrame(),
			})
			m143.Lang = "ru"
			shots = append(shots, shotSpec{
				Name: "62_v0143_conscription_active_service_ru_120x36", Title: "birthseed — 62 Статус срочной военной службы в профиле [ru 120x36]",
				Lang: "ru", Width: 120, Height: 36, Frame: m143.RenderFrame(),
			})
		}
	}

	// --- v0.15.0 Shots (Cashflow Tab, Housing Modal, Credit & Loans Modal w/ CRE & Auto Loan) ---
	if eng150, err150 := sim.NewPlayableModernEngine(15080, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 250_000_000, StartingEducation: 90,
	}); err150 == nil {
		act150 := eng150.State.Entities.Get(eng150.State.ActiveActorID)
		act150.BaseStats["core:stat:credit_score"] = 765
		pc150, _, _ := kernel.GetComponent[modern.PersonComponent](act150, eng150.Components, modern.CompPerson)
		_ = kernel.SetComponent(act150, eng150.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: 88, EmployerCityID: pc150.ResidenceCityID, EmployerCountryID: pc150.ResidenceCountryID,
			CareerDefID: "senior_software_engineer", SectorID: "tech", Rung: 4, RemoteTier: modern.RemoteOnsite,
			Currency: "usd", MonthlySalary: 2_200_000, BaseMonthlySalary: 2_200_000,
		})
		buyLic, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "drivers_license"})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyLic})
		buyCar, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "commuter_car", FinanceAutoLoan: true, DownPaymentPct: 0.20, TermMonths: 48})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: buyCar})
		drawCL, _ := sim.MarshalPayload(sim.DrawCreditLinePayload{Amount: 180_000})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdDrawCreditLine, Payload: drawCL})

		homeQ := eng150.EstimatePropertyQuote("en", modern.PropClassResidential, modern.TierFamily, modern.RateTypeVariable, 240, true)
		down20, _ := kernel.MulDiv(homeQ.PurchasePriceLocal, 20, 100)
		buyHome, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: pc150.ResidenceCityID, PurchasePrice: homeQ.PurchasePriceLocal, DownPayment: down20,
			IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
			RateType: modern.RateTypeVariable, TermMonths: 240,
		})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: buyHome})

		creQ := eng150.EstimatePropertyQuote("en", modern.PropClassOffice, modern.CommGradeSmall, modern.RateTypeFixed, 240, false)
		buyCRE, _ := sim.MarshalPayload(sim.TakeMortgagePayload{
			CityID: pc150.ResidenceCityID, PurchasePrice: creQ.PurchasePriceLocal,
			IsPrimary: false, PropertyClass: modern.PropClassOffice, PropertyTier: modern.CommGradeSmall,
			CashPurchase: true,
		})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: buyCRE})
		startBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{
			CityID: pc150.ResidenceCityID, SectorID: "tech", SeedCapital: 20_000_000, HireManager: false,
		})
		_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: startBiz})
		var creID, bizID kernel.EntityID
		for _, pr := range eng150.QueryItems("en").OwnedProperties {
			if pr.IsCommercial {
				creID = pr.EntityID
			}
		}
		if bzs := eng150.QueryBusinesses("en"); len(bzs) > 0 {
			bizID = bzs[0].BusinessID
		}
		if creID != 0 && bizID != 0 {
			asg, _ := sim.MarshalPayload(sim.AssignBusinessPremisesPayload{BusinessID: bizID, PropertyID: creID})
			_, _ = eng150.Apply(kernel.CommandEnvelope{Type: sim.CmdAssignBusinessPremises, Payload: asg})
		}

		m150 := tui.NewModel(eng150, tui.Options{Lang: "en", ASCII: false, Width: 120, Height: 36})
		m150.CloseModal("launch_fork")
		m150.ActiveTab = tui.TabCashflow
		m150.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "63_v0150_cashflow_tab_en_120x36", Title: "birthseed — 63 Monthly Cashflow & Passive Coverage Tab [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "63_v0150_cashflow_tab_ru_120x36", Title: "birthseed — 63 Вкладка ежемесячного денежного потока [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})

		m150.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		m150.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "63b_v0150_cashflow_tab_en_80x24", Title: "birthseed — 63b Monthly Cashflow Compact (5 Sub-Tabs Fit) [en 80x24]",
			Lang: "en", Width: 80, Height: 24, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "63b_v0150_cashflow_tab_ru_80x24", Title: "birthseed — 63b Денежный поток (компактный режим 80x24) [ru 80x24]",
			Lang: "ru", Width: 80, Height: 24, Frame: m150.RenderFrame(),
		})

		m150.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m150.OpenHousingModal()
		m150.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "64_v0150_housing_modal_en_120x36", Title: "birthseed — 64 Housing & Residential Lease Selector [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "64_v0150_housing_modal_ru_120x36", Title: "birthseed — 64 Выбор жилья и аренды [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.CloseModal("housing")

		m150.OpenCreditModal()
		m150.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "65_v0150_credit_loans_modal_en_120x36", Title: "birthseed — 65 Credit Profile, Active Loans & Credit Line [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "65_v0150_credit_loans_modal_ru_120x36", Title: "birthseed — 65 Кредитный профиль, займы и кредитная линия [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.CloseModal("credit")

		// 66. v0.15.1 5th Store Aisle ("Hobby & Fitness") & expanded catalog (en + ru at 120x36).
		m150.ActiveTab = tui.TabItems
		m150.ItemsFocusCatalog = true
		m150.ItemAisleFilter = "hobby_fitness"
		m150.ItemCatalogCursor = 0
		m150.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m150.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "66_v0151_store_hobby_aisle_en_120x36", Title: "birthseed — 66 Hobby & Fitness Store Aisle & Pills [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "66_v0151_store_hobby_aisle_ru_120x36", Title: "birthseed — 66 Отдел «Хобби и спорт» и фильтры [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.ItemAisleFilter = ""

		// 67. v0.15.1 Organic Desire Storylet Modal (desire_adopt_pet, en + ru at 120x36).
		m150.ActiveTab = tui.TabDesk
		eng150.State.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         "shot_desire_pet",
			StoryletID: "desire_adopt_pet",
			Tick:       eng150.State.Clock.Tick,
			Title:      kernel.NewTextRef("modern.story.desire_adopt_pet.title", nil),
			Body:       kernel.NewTextRef("modern.story.desire_adopt_pet.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "pass_pet", Label: kernel.NewTextRef("modern.story.desire_adopt_pet.choice_pass", nil)},
				{ID: "adopt_dog", Label: kernel.NewTextRef("modern.story.desire_adopt_pet.choice_dog", nil)},
				{ID: "adopt_cat", Label: kernel.NewTextRef("modern.story.desire_adopt_pet.choice_cat", nil)},
			},
		})
		m150.OpenModal("interrupt")
		m150.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "67_v0151_desire_storylet_en_120x36", Title: "birthseed — 67 Organic Desire Storylet Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "67_v0151_desire_storylet_ru_120x36", Title: "birthseed — 67 Сюжетное событие желания персонажа [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m150.RenderFrame(),
		})
		m150.CloseModal("interrupt")
		eng150.State.PendingInterrupts = nil
	}

	// --- v0.16.0 Shots (Global Macro Shock Regimes, Duration Bonds/Equity Vol & COLA/Trade Unions) ---
	if eng160, err160 := sim.NewPlayableModernEngine(16080, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 29, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 15_000_000, StartingEducation: 88,
	}); err160 == nil {
		ws160 := eng160.State
		act160 := ws160.Entities.Get(ws160.ActiveActorID)
		pc160, _, _ := kernel.GetComponent[modern.PersonComponent](act160, eng160.Components, modern.CompPerson)
		var firmID kernel.EntityID
		for _, fid := range ws160.Entities.ByKind(kernel.KindFirm) {
			if fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ws160.Entities.Get(fid), eng160.Components, modern.CompFirm); ok && fc.CityID == pc160.ResidenceCityID && fc.SectorID == "tech" {
				firmID = fid
				break
			}
		}
		if firmID == 0 {
			firmID = 88
		}
		_ = kernel.SetComponent(act160, eng160.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, EmployerCityID: pc160.ResidenceCityID, EmployerCountryID: pc160.ResidenceCountryID,
			CareerDefID: "software_engineer", SectorID: "tech", Rung: 2, Currency: "usd",
			MonthlySalary: 750_000, BaseMonthlySalary: 750_000, LastCOLACPIIndex: 1.0,
		})
		ws160.Graph.Add(kernel.Relation{From: act160.ID, To: firmID, Kind: kernel.RelEmployedBy})
		joinRaw, _ := sim.MarshalPayload(sim.ManageUnionPayload{Join: true})
		_, _ = eng160.Apply(kernel.CommandEnvelope{Type: sim.CmdManageUnion, Payload: joinRaw})

		usEnt160 := ws160.Entities.Get(pc160.ResidenceCountryID)
		if usCC160, ok, _ := kernel.GetComponent[modern.CountryComponent](usEnt160, eng160.Components, modern.CompCountry); ok {
			usCC160.CPIIndex = 1.18
			_ = kernel.SetComponent(usEnt160, eng160.Components, modern.CompCountry, usCC160)
		}

		buyBond160, _ := sim.MarshalPayload(sim.BuyBondPayload{CountryID: pc160.ResidenceCountryID, Principal: 500_000, TenorMonths: 120})
		_, _ = eng160.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: buyBond160})

		mrEnt160, mr160 := modern.FindOrCreateMacroRegime(ws160, eng160.Components)
		mr160.ActiveShocks = []modern.ActiveMacroShock{
			{ID: "shot_sh_energy", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 24},
			{ID: "shot_sh_credit", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 0, EndTick: 30},
		}
		mr160.CreditSpreadAdd = 0.035
		_ = kernel.SetComponent(mrEnt160, eng160.Components, modern.CompMacroRegime, mr160)

		for st := 0; st < 6; st++ {
			eng160.State.PendingInterrupts = nil
			_, _ = eng160.StepOneTick()
		}
		eng160.State.PendingInterrupts = nil

		mrEnt160, mr160 = modern.FindOrCreateMacroRegime(ws160, eng160.Components)
		mr160.ActiveShocks = []modern.ActiveMacroShock{
			{ID: "shot_sh_energy", Kind: modern.ShockEnergy, Severity: 1.0, StartTick: 0, EndTick: 24},
			{ID: "shot_sh_credit", Kind: modern.ShockCreditCrisis, Severity: 1.0, StartTick: 0, EndTick: 30},
		}
		mr160.CreditSpreadAdd = 0.035
		_ = kernel.SetComponent(mrEnt160, eng160.Components, modern.CompMacroRegime, mr160)

		usCC160, _, _ := kernel.GetComponent[modern.CountryComponent](usEnt160, eng160.Components, modern.CompCountry)
		usCC160.CPIIndex = 1.18
		_ = kernel.SetComponent(usEnt160, eng160.Components, modern.CompCountry, usCC160)

		m160 := tui.NewModel(eng160, tui.Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
		m160.CloseModal("launch_fork")
		m160.BondTenorMonths = 120
		m160.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

		mkts160 := eng160.QueryMarkets("en", 0, 0)
		usEqIdx, usBondIdx := 0, 0
		for i, eq := range mkts160.Equities {
			if eq.CountryISO3 == "USA" {
				usEqIdx = i
				break
			}
		}
		for i, bd := range mkts160.Bonds {
			if bd.CountryID == pc160.ResidenceCountryID {
				usBondIdx = i
				break
			}
		}

		// 68. v0.16.0 Active Global Macro Shock Regimes & Credit Spread in [3] People & World -> World & Cities.
		m160.ActiveTab = tui.TabWorld
		m160.ShowDrawer = false
		m160.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "68_v0160_macro_shocks_world_en_120x36", Title: "birthseed — 68 Global Macro Shocks & Credit Spread [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})
		m160.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "68_v0160_macro_shocks_world_ru_120x36", Title: "birthseed — 68 Мировые макрошоки и кредитный спред [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})

		// 69. v0.16.0 Pro Markets: 10Y Duration Sovereign Bonds (MtM) + Equity Vol/Beta/Div Inspect Drawer.
		m160.ActiveTab = tui.TabMarkets
		m160.ProMarketsMode = true
		m160.ShowDrawer = true
		m160.MarketCursor = usEqIdx
		m160.BondCursor = usBondIdx
		m160.BondTenorMonths = 120
		m160.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "69_v0160_duration_bonds_markets_en_120x36", Title: "birthseed — 69 Duration Sovereign Bonds & Equity Volatility [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})
		m160.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "69_v0160_duration_bonds_markets_ru_120x36", Title: "birthseed — 69 Дюрация гособлигаций и волатильность акций [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})
		m160.ShowDrawer = false

		// 70. v0.16.0 Career Tab: Inflation COLA Gap & Active Trade Union Membership.
		m160.ActiveTab = tui.TabCareer
		m160.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "70_v0160_cola_union_career_en_120x36", Title: "birthseed — 70 Inflation COLA Negotiation & Trade Union [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})
		m160.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "70_v0160_cola_union_career_ru_120x36", Title: "birthseed — 70 Индексация инфляции (COLA) и профсоюз [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m160.RenderFrame(),
		})
	}

	// --- v0.16.1 Shots (5-Tier Welfare, Emergency Housing & Deep Bankruptcy Modal) ---
	if eng161, err161 := sim.NewPlayableModernEngine(16180, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 31, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "SWE", CityDefID: "modern:city:stockholm",
		StartingCashUSD: 0, StartingEducation: 78,
	}); err161 == nil {
		ws161 := eng161.State
		act161 := ws161.Entities.Get(ws161.ActiveActorID)
		pc161, _, _ := kernel.GetComponent[modern.PersonComponent](act161, eng161.Components, modern.CompPerson)
		cty161 := ws161.Entities.Get(pc161.ResidenceCountryID)
		cc161, _, _ := kernel.GetComponent[modern.CountryComponent](cty161, eng161.Components, modern.CompCountry)
		if bal := ws161.Ledger.Balance(act161.ID, cc161.Currency); bal > 0 {
			_ = ws161.Ledger.Transfer(ws161.Clock.Tick, act161.ID, cc161.HouseholdPoolID, cc161.Currency, bal, "shot_drain", true)
		}
		pc161.HousingMode = modern.HousingEmergency
		pc161.EmergencyHousingMonths = 2
		pc161.LastLayoffTick = ws161.Clock.Tick
		pc161.LastLayoffSalaryLocal = 480_000
		pc161.LastLayoffInvoluntary = true
		pc161.CitizenshipISO3s = []string{"SWE"}
		_ = kernel.SetComponent(act161, eng161.Components, modern.CompPerson, pc161)

		uiRaw161, _ := sim.MarshalPayload(sim.ApplyWelfarePayload{Program: modern.WelfareProgramUnemployment})
		_, _ = eng161.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyWelfare, Payload: uiRaw161})

		// 71. v0.16.1 Emergency Housing + 5-Tier Welfare Desk (en/ru 120x36).
		m161 := tui.NewModel(eng161, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m161.ActiveTab = tui.TabDesk
		shots = append(shots, shotSpec{
			Name: "71_v0161_emergency_housing_welfare_desk_en_120x36", Title: "birthseed — 71 Emergency Housing & 5-Tier Welfare Safety Net [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m161.RenderFrame(),
		})
		m161.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "71_v0161_emergency_housing_welfare_desk_ru_120x36", Title: "birthseed — 71 Кризисное жильё и государственная соцзащита [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m161.RenderFrame(),
		})

		// 72. v0.16.1 Active Bankruptcy Credit Modal with non-dischargeable student loan & garnishment notice (en/ru 120x36).
		ws161.Contracts.Add(kernel.Contract{
			Kind: "student_loan_standard", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
			Payer: act161.ID, Payee: cc161.TreasuryID, Resource: cc161.Currency, Amount: 35_000, Active: true,
		})
		clLoan161 := ws161.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
		clCon161 := ws161.Contracts.Add(kernel.Contract{
			Kind: "credit_line", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityUnsecuredDebt,
			Payer: act161.ID, Payee: cc161.HouseholdPoolID, Resource: cc161.Currency, Amount: 200_000, ArrearsAmount: 5_000_000, Active: true,
		})
		_ = kernel.SetComponent(clLoan161, eng161.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindCreditLine, Currency: cc161.Currency, ContractID: clCon161.ID, RemainingPrincipal: 60_000_000, CreditLimit: 70_000_000,
		})
		ws161.Graph.Add(kernel.Relation{From: act161.ID, To: clLoan161.ID, Kind: kernel.RelOwes})
		ws161.Contracts.RebuildIndexes()
		bkRaw161, _ := sim.MarshalPayload(sim.FileBankruptcyPayload{})
		_, _ = eng161.Apply(kernel.CommandEnvelope{Type: sim.CmdFileBankruptcy, Payload: bkRaw161})
		// Add surviving student loan contract entity so CreditModal shows active surviving obligation too.
		slLoan161 := ws161.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, Alive: true})
		_ = kernel.SetComponent(slLoan161, eng161.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind: modern.LoanKindMortgage, Currency: cc161.Currency, RemainingPrincipal: 4_500_000, AnnualRate: 0.045, TermMonths: 180, RemainingMonths: 150,
		})
		ws161.Graph.Add(kernel.Relation{From: act161.ID, To: slLoan161.ID, Kind: kernel.RelOwes})

		m161.Lang = "en"
		m161.OpenCreditModal()
		shots = append(shots, shotSpec{
			Name: "72_v0161_bankruptcy_credit_modal_en_120x36", Title: "birthseed — 72 Personal Bankruptcy Credit Modal & Subsistence Floor [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m161.RenderFrame(),
		})
		m161.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "72_v0161_bankruptcy_credit_modal_ru_120x36", Title: "birthseed — 72 Кредитный профиль при личном банкротстве [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m161.RenderFrame(),
		})
		m161.CloseModal("credit")
	}

	// --- v0.16.2 Shots (National State Pensions & Tax-Advantaged Retirement) ---
	if eng162, err162 := sim.NewPlayableModernEngine(16210, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 45, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 8_000_000, StartingEducation: 82,
	}); err162 == nil {
		ws162 := eng162.State
		act162 := ws162.Entities.Get(ws162.ActiveActorID)
		pc162, _, _ := kernel.GetComponent[modern.PersonComponent](act162, eng162.Components, modern.CompPerson)
		pc162.PensionContribMonthsByISO = map[string]int{"USA": 180, "DEU": 36}
		pc162.PensionAvgRealWageByISO = map[string]kernel.Amount{"USA": 720_000, "DEU": 540_000}
		capPool162 := modern.FindCapitalMarketsPoolID(ws162)
		if capPool162 != 0 {
			_ = ws162.Ledger.Mint(ws162.Clock.Tick, capPool162, "eur", 1_850_000, "shot_deu_ret_seed")
		}
		pc162.RetirementAccounts = []modern.RetirementAccount{
			{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 1_850_000, CostBasis: 1_400_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
		}
		_ = kernel.SetComponent(act162, eng162.Components, modern.CompPerson, pc162)
		cRaw162, _ := sim.MarshalPayload(sim.ContributeRetirementPayload{Amount: 1_000_000})
		_, _ = eng162.Apply(kernel.CommandEnvelope{Type: sim.CmdContributeRetirement, Payload: cRaw162})

		m162 := tui.NewModel(eng162, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m162.OpenRetirementModal()
		shots = append(shots, shotSpec{
			Name: "73_v0162_retirement_modal_en_120x36", Title: "birthseed — 73 State Pension & Tax-Advantaged Retirement Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m162.RenderFrame(),
		})
		m162.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "73_v0162_retirement_modal_ru_120x36", Title: "birthseed — 73 Модальное окно госпенсии и пенсионных счетов [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m162.RenderFrame(),
		})
		m162.CloseModal("retirement")
	}

	if eng162r, err162r := sim.NewPlayableModernEngine(16211, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 68, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 4_000_000, StartingEducation: 80,
	}); err162r == nil {
		ws162r := eng162r.State
		act162r := ws162r.Entities.Get(ws162r.ActiveActorID)
		pc162r, _, _ := kernel.GetComponent[modern.PersonComponent](act162r, eng162r.Components, modern.CompPerson)
		pc162r.PensionContribMonthsByISO = map[string]int{"DEU": 360}
		pc162r.PensionAvgRealWageByISO = map[string]kernel.Amount{"DEU": 620_000}
		capPool162r := modern.FindCapitalMarketsPoolID(ws162r)
		if capPool162r != 0 {
			_ = ws162r.Ledger.Mint(ws162r.Clock.Tick, capPool162r, "eur", 6_500_000, "shot_deu_ret_seed2")
		}
		pc162r.RetirementAccounts = []modern.RetirementAccount{
			{CountryISO3: "DEU", WrapperKey: "modern.ret.deu_riester", Currency: "eur", TaxTreatment: modern.RetirementTaxEET, Balance: 6_500_000, CostBasis: 4_800_000, UnlockAge: 62, EarlyPenaltyRate: 0.10},
		}
		_ = kernel.SetComponent(act162r, eng162r.Components, modern.CompPerson, pc162r)
		_, _ = eng162r.Apply(kernel.CommandEnvelope{Type: sim.CmdRetire})
		_, _ = eng162r.StepOneTick()
		ws162r.PendingInterrupts = nil

		m162r := tui.NewModel(eng162r, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m162r.ActiveTab = tui.TabDesk
		shots = append(shots, shotSpec{
			Name: "74_v0162_retired_pension_desk_en_120x36", Title: "birthseed — 74 Retired Desk State Pension & Retirement Balance [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m162r.RenderFrame(),
		})
		m162r.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "74_v0162_retired_pension_desk_ru_120x36", Title: "birthseed — 74 Пенсия и пенсионный счёт на главной панели [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m162r.RenderFrame(),
		})
	}

	// 75–77. v0.17.0 Criminal Paths, Dual-Odds Preview & Active Prison Loop [en + ru at 120x36].
	if eng170, err170 := sim.NewPlayableModernEngine(17005, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 8_000_000, StartingEducation: 76,
	}); err170 == nil {
		ws170 := eng170.State
		act170 := ws170.Entities.Get(ws170.ActiveActorID)
		pc170, _, _ := kernel.GetComponent[modern.PersonComponent](act170, eng170.Components, modern.CompPerson)
		pc170.IllicitHeat = 38
		pc170.DirtyProceedsUSD = 4_200_000
		pc170.UnderworldRep = 24
		pc170.CriminalRecord = []modern.ConvictionRecord{
			{ID: "s_c1", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", SentenceMonths: 6, CompletedTick: 1},
		}
		_ = kernel.SetComponent(act170, eng170.Components, modern.CompPerson, pc170)

		m170 := tui.NewModel(eng170, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m170.CrimeCursor = 1 // Burglary
		m170.OpenCrimeModal()
		shots = append(shots, shotSpec{
			Name: "75_v0170_crime_modal_en_120x36", Title: "birthseed — 75 Underworld Operations, Laundering & Criminal Record Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "75_v0170_crime_modal_ru_120x36", Title: "birthseed — 75 Модальное окно теневых операций и правосудия [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.CloseModal("crime")

		// 76. Dual-Odds Action Preview (Success Odds + Detection / Arrest Risk).
		rawBurgShot, _ := sim.MarshalPayload(sim.CommitOffensePayload{OffenseID: modern.OffenseBurglary})
		m170.Lang = "en"
		m170.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurgShot})
		shots = append(shots, shotSpec{
			Name: "76_v0170_crime_preview_dual_odds_en_120x36", Title: "birthseed — 76 Dual-Odds Criminal Operation Preview (Success & Arrest Risk) [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.Lang = "ru"
		m170.OpenPreviewImmediate(kernel.CommandEnvelope{Type: sim.CmdCommitOffense, Payload: rawBurgShot})
		shots = append(shots, shotSpec{
			Name: "76_v0170_crime_preview_dual_odds_ru_120x36", Title: "birthseed — 76 Предпросмотр операции: шанс успеха и риск ареста [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.ActivePreview = nil
		m170.PendingCmd = nil

		// 77. Active Incarceration Loop & Prison Routine Modal.
		pc170, _, _ = kernel.GetComponent[modern.PersonComponent](act170, eng170.Components, modern.CompPerson)
		pc170.LegalStatus = modern.LegalStatusIncarcerated
		pc170.IncarceratedUntilTick = ws170.Clock.Tick + 18
		pc170.PrisonState = &modern.PrisonState{Routine: modern.PrisonRoutineGEDStudy, StartTick: ws170.Clock.Tick, OrigSentenceMonths: 24, ServedMonths: 6, GoodBehavior: 74, StudyMonths: 6}
		_ = kernel.SetComponent(act170, eng170.Components, modern.CompPerson, pc170)
		m170.CrimeCursor = 0
		m170.OpenCrimeModal()
		m170.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "77_v0170_prison_loop_desk_en_120x36", Title: "birthseed — 77 Active Prison Loop, Standing Routines & Custody Telemetry [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "77_v0170_prison_loop_desk_ru_120x36", Title: "birthseed — 77 Исправительное учреждение и режимы срока [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m170.RenderFrame(),
		})
		m170.CloseModal("crime")
	}

	// 78–80. v0.17.1 Organized Crime Syndicate Tab, RICO Indictment Modal & Post-WITSEC Relocation Desk [en + ru at 120x36].
	if eng171, err171 := sim.NewPlayableModernEngine(17105, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderMan, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 45_000_000, StartingEducation: 82,
	}); err171 == nil {
		ws171 := eng171.State
		act171 := ws171.Entities.Get(ws171.ActiveActorID)
		pc171, _, _ := kernel.GetComponent[modern.PersonComponent](act171, eng171.Components, modern.CompPerson)
		pc171.UnderworldRep = 76
		pc171.IllicitHeat = 42
		pc171.DirtyProceedsUSD = 5_800_000
		_ = kernel.SetComponent(act171, eng171.Components, modern.CompPerson, pc171)

		front171 := ws171.Entities.Add(kernel.Entity{
			Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.consumer", nil),
		})
		_ = kernel.SetComponent(front171, eng171.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc171.ResidenceCityID, SectorID: "consumer", Currency: kernel.ReserveCurrency,
			PlayerOwned: true, SeedCapital: 6_500_000, MonthlyRevenue: 14_000_000, Headcount: 16,
		})
		ws171.Graph.Add(kernel.Relation{From: act171.ID, To: front171.ID, Kind: kernel.RelOwns, CreatedAt: ws171.Clock.Tick})

		_ = kernel.SetComponent(act171, eng171.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo, IsIndependentCrew: true,
			BossTrust: 84, CrewLoyalty: 78, HeatSuspicion: 28,
			Rackets: []modern.ActiveRacket{
				{RacketID: modern.RacketProtectionExtortion, FrontFirmID: front171.ID, Active: true, TurfBonusMult: 1.0},
			},
			Crew: []modern.CrewMemberRecord{
				{ID: "c1", NameEN: "Marco V.", NameRU: "Марко В.", Role: modern.CrewRoleEnforcer, Loyalty: 76, Competence: 1.08},
				{ID: "c2", NameEN: "Daria S.", NameRU: "Дарья С.", Role: modern.CrewRoleAccountant, Loyalty: 74, Competence: 1.12},
				{ID: "c3", NameEN: "Tarek R.", NameRU: "Тарек Р.", Role: modern.CrewRoleSmuggler, Loyalty: 69, Competence: 1.04},
			},
			Bribes: []modern.BribeHook{
				{Role: modern.BribePoliceChief, CountryISO3: "USA", Currency: kernel.ReserveCurrency, MonthlyRetainer: 420_000},
			},
			Investigation: modern.InvestigationState{
				WiretapEvidence: 64, PredicateCount: 2, CaseStage: modern.CaseStageWiretapWarrant,
			},
		})

		m171 := tui.NewModel(eng171, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m171.CrimeTab = 1
		m171.OpenCrimeModal()
		shots = append(shots, shotSpec{
			Name: "78_v0171_syndicate_modal_en_120x36", Title: "birthseed — 78 Syndicate Hierarchy, Front Rackets & Bribery Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m171.RenderFrame(),
		})
		m171.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "78_v0171_syndicate_modal_ru_120x36", Title: "birthseed — 78 Синдикат, схемы через бизнес и подкуп властей [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m171.RenderFrame(),
		})
		m171.CloseModal("crime")
		m171.CrimeTab = 0

		// 79. 4-Choice RICO Conspiracy Indictment Interrupt Modal [en + ru at 120x36].
		ricoCase := modern.LegalCase{
			CaseID: "shot_rico_1", OffenseID: modern.OffenseUndergroundRkt, Class: modern.OffenseClassFelOrganized,
			CountryISO3: "USA", BailUSD: 8_500_000, PleaMonths: 54, TrialMonths: 96,
		}
		ricoIntr := modern.BuildRICOIndictmentInterrupt(ws171.Clock.Tick, ricoCase, 0.22)
		ricoIntr.EventSeq = ws171.NextEventSeq()
		ws171.PendingInterrupts = []kernel.PendingInterrupt{ricoIntr}
		m171.OpenModal("interrupt")
		m171.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "79_v0171_rico_indictment_modal_en_120x36", Title: "birthseed — 79 Federal RICO Conspiracy Indictment Decision Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m171.RenderFrame(),
		})
		m171.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "79_v0171_rico_indictment_modal_ru_120x36", Title: "birthseed — 79 Федеральное обвинение по делу ОПС (РИКО) [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m171.RenderFrame(),
		})

		// 80. Cooperate §5K1.1 -> Enter WITSEC relocation -> Relocated Life Desk [en + ru at 120x36].
		rawCoop, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: ricoIntr.ID, ChoiceID: "rico_cooperate_5k1"})
		if _, rErr := eng171.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawCoop}); rErr == nil && len(ws171.PendingInterrupts) > 0 {
			wIntr := ws171.PendingInterrupts[0]
			rawW, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: wIntr.ID, ChoiceID: "enter_witsec_family"})
			_, _ = eng171.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawW})
		}
		m171W := tui.NewModel(eng171, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m171W.ActiveTab = tui.TabDesk
		shots = append(shots, shotSpec{
			Name: "80_v0171_witsec_relocated_desk_en_120x36", Title: "birthseed — 80 Post-WITSEC Relocated Alias Life Desk & HUD Pill [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m171W.RenderFrame(),
		})
		m171W.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "80_v0171_witsec_relocated_desk_ru_120x36", Title: "birthseed — 80 Жизнь под программой защиты свидетелей [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m171W.RenderFrame(),
		})
	}

	// 81–83. v0.17.2 Civic Office Modal (Ladder & Campaign/Policy tabs) & Political Scandal Interrupt [en + ru at 120x36].
	if eng172, err172 := sim.NewPlayableModernEngine(17205, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 39, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 32_000_000, StartingEducation: 90,
	}); err172 == nil {
		ws172 := eng172.State
		act172 := ws172.Entities.Get(ws172.ActiveActorID)
		act172.BaseStats["core:stat:reputation"] = 86
		pc172, _, _ := kernel.GetComponent[modern.PersonComponent](act172, eng172.Components, modern.CompPerson)
		pc172.EarnedDegrees = append(pc172.EarnedDegrees, modern.EarnedDegree{
			Tier: modern.DegreeMasters, MajorID: "public_policy_diplomacy", CountryISO3: "USA",
		})
		pc172.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc172.ResidenceCountryID, CountryISO3: "USA", CityID: pc172.ResidenceCityID,
			Currency: kernel.ReserveCurrency, Track: modern.CivicModeElectoral, Rung: 2,
			TitleKey: "modern.civic.title.mayor", TermEndTick: ws172.Clock.Tick + 32,
			ApprovalRating: 68, PeakRung: 2, CampaignActive: true, CampaignTargetRung: 3,
			CampaignResolveTick: ws172.Clock.Tick + 6, CampaignWarChestLocal: 1_800_000,
			CampaignBoostLogOdds: 0.25, IllicitFundsTaken: 1, ScandalHeat: 42,
		}
		_ = kernel.SetComponent(act172, eng172.Components, modern.CompPerson, pc172)

		cEnt172 := ws172.Entities.Get(pc172.ResidenceCountryID)
		cc172, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt172, eng172.Components, modern.CompCountry)
		cc172.AntiCorruptionUntilTick = ws172.Clock.Tick + 10
		_ = kernel.SetComponent(cEnt172, eng172.Components, modern.CompCountry, cc172)

		m172 := tui.NewModel(eng172, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m172.CivicTab = 0
		m172.CivicCursor = 2
		m172.OpenCivicModal()
		shots = append(shots, shotSpec{
			Name: "81_v0172_civic_modal_en_120x36", Title: "birthseed — 81 Civic Office Ladder & Electoral Campaign Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})
		m172.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "81_v0172_civic_modal_ru_120x36", Title: "birthseed — 81 Политическая лестница и избирательная кампания [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})

		m172.Lang = "en"
		m172.CivicTab = 1
		m172.CivicCursor = 0
		m172.OpenCivicModal()
		shots = append(shots, shotSpec{
			Name: "82_v0172_civic_policy_modal_en_120x36", Title: "birthseed — 82 Campaign Operations & National Policy Levers Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})
		m172.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "82_v0172_civic_policy_modal_ru_120x36", Title: "birthseed — 82 Штаб кампании и законодательные рычаги [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})

		m172.CloseModal("civic")
		scandalIntr := modern.BuildPoliticalScandalInterrupt(ws172.Clock.Tick, modern.CivicTrackCPRES, 0.58, "$35,000")
		scandalIntr.EventSeq = ws172.NextEventSeq()
		ws172.PendingInterrupts = []kernel.PendingInterrupt{scandalIntr}
		m172.OpenModal("interrupt")
		m172.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "83_v0172_scandal_hearing_en_120x36", Title: "birthseed — 83 Ethics Inquiry & Political Scandal Interrupt Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})
		m172.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "83_v0172_scandal_hearing_ru_120x36", Title: "birthseed — 83 Парламентское расследование и политический скандал [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m172.RenderFrame(),
		})
	}

	// 84 & 85. v0.18.0 Russian 6-Case Morphology (rumorph) Desk & Memorial EndScreen captures (120x36 ru).
	if eng180, err180 := sim.NewPlayableModernEngine(18084, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 62, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 14_000_000, StartingEducation: 88,
	}); err180 == nil {
		ws180 := eng180.State
		act180 := ws180.Entities.Get(ws180.ActiveActorID)
		act180.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Anna Sokolova"),
			"ru": kernel.StrParam("Анна Соколова"),
		})
		pc180, _, _ := kernel.GetComponent[modern.PersonComponent](act180, eng180.Components, modern.CompPerson)
		pc180.FullNameEN = "Anna Sokolova"
		pc180.FullNameRU = "Анна Соколова"
		pc180.CulturePoolID = "east_slavic"
		_ = kernel.SetComponent(act180, eng180.Components, modern.CompPerson, pc180)

		ws180.Chronicle = append(ws180.Chronicle,
			kernel.ChronicleEntry{
				Tick: 1, Seq: ws180.NextEventSeq(), Category: "life",
				Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{
					"City":    kernel.StrParam("Франкфурт"),
					"Country": kernel.StrParam("Германия"),
				}),
			},
			kernel.ChronicleEntry{
				Tick: 2, Seq: ws180.NextEventSeq(), Category: "social",
				Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{
					"Target": kernel.StrParam("Светлана Иванова"),
				}),
			},
			kernel.ChronicleEntry{
				Tick: 3, Seq: ws180.NextEventSeq(), Category: "autopilot",
				Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
					"Age": kernel.IntParam(62),
				}),
			},
		)

		m180 := tui.NewModel(eng180, tui.Options{Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name: "84_v0180_rumorph_desk_ru_120x36", Title: "birthseed — 84 Русская 6-падежная морфология (Пульт жизни) [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m180.RenderFrame(),
		})

		act180.Alive = false
		pc180.AgeYears = 82
		pc180.DeathCauseKey = "old_age"
		_ = kernel.SetComponent(act180, eng180.Components, modern.CompPerson, pc180)
		m180.OpenModal("end_screen")
		shots = append(shots, shotSpec{
			Name: "85_v0180_rumorph_memorial_ru_120x36", Title: "birthseed — 85 Русская морфология: памятный экран [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m180.RenderFrame(),
		})
	}

	// 86 & 87. v0.18.1 Book-Style Life Chronicle (Desk Book Mode & Memoir Reader Overlay, en/ru 120x36).
	if eng181, err181 := sim.NewPlayableModernEngine(18186, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 62, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "RUS", CityDefID: "modern:city:moscow",
		StartingCashUSD: 14_000_000, StartingEducation: 90,
	}); err181 == nil {
		ws181 := eng181.State
		act181 := ws181.Entities.Get(ws181.ActiveActorID)
		act181.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Anna Sokolova"),
			"ru": kernel.StrParam("Анна Соколова"),
		})
		pc181, _, _ := kernel.GetComponent[modern.PersonComponent](act181, eng181.Components, modern.CompPerson)
		pc181.FullNameEN = "Anna Sokolova"
		pc181.FullNameRU = "Анна Соколова"
		pc181.CulturePoolID = "east_slavic"
		_ = kernel.SetComponent(act181, eng181.Components, modern.CompPerson, pc181)

		biParam := func(enVal, ruVal string) kernel.ParamValue {
			return kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(enVal),
				"ru": kernel.StrParam(ruVal),
			}))
		}
		ws181.Chronicle = append(ws181.Chronicle,
			kernel.ChronicleEntry{Tick: 0, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": biParam("Moscow", "Москва"), "Country": biParam("Russia", "Россия")})},
			kernel.ChronicleEntry{Tick: 72, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": biParam("Moscow", "Москва")})},
			kernel.ChronicleEntry{Tick: 216, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18)})},
			kernel.ChronicleEntry{Tick: 264, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": biParam("MSc Computer Science", "магистра информатики")})},
			kernel.ChronicleEntry{Tick: 288, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": biParam("Systems Architect", "системный архитектор"), "Remote": biParam("hybrid", "гибрид")})},
			kernel.ChronicleEntry{Tick: 348, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": biParam("Frankfurt", "Франкфурт"), "Country": biParam("Germany", "Германия")})},
			kernel.ChronicleEntry{Tick: 408, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "social", Text: kernel.NewTextRef("modern.chron.married", map[string]kernel.ParamValue{"Target": biParam("Svetlana Ivanova", "Светлана Иванова")})},
			kernel.ChronicleEntry{Tick: 432, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "social", Text: kernel.NewTextRef("modern.chron.child_born", map[string]kernel.ParamValue{"Child": biParam("Daria Sokolova", "Дарья Соколова")})},
			kernel.ChronicleEntry{Tick: 744, Seq: ws181.NextChronicleSeq(), ActorID: act181.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(62)})},
		)
		ws181.Clock.Tick = 744

		m181 := tui.NewModel(eng181, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m181.CloseModal("launch_fork")
		m181.ActiveTab = tui.TabDesk
		m181.ToggleBookMode()
		shots = append(shots, shotSpec{
			Name: "86_v0181_book_desk_en_120x36", Title: "birthseed — 86 Book-Style Life Chronicle (Desk Book Mode) [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m181.RenderFrame(),
		})
		m181.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "86_v0181_book_desk_ru_120x36", Title: "birthseed — 86 Книга жизни (Режим книги) [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m181.RenderFrame(),
		})

		m181.OpenMemoirReader()
		m181.Lang = "en"
		shots = append(shots, shotSpec{
			Name: "87_v0181_memoir_reader_en_120x36", Title: "birthseed — 87 Book-Style Memoir Reader Modal [en 120x36]",
			Lang: "en", Width: 120, Height: 36, Frame: m181.RenderFrame(),
		})
		m181.Lang = "ru"
		shots = append(shots, shotSpec{
			Name: "87_v0181_memoir_reader_ru_120x36", Title: "birthseed — 87 Читалка мемуаров и хроники жизни [ru 120x36]",
			Lang: "ru", Width: 120, Height: 36, Frame: m181.RenderFrame(),
		})
	}

	// 88. v0.19.4 Cadence HUD pill, Crime 4 pickers, Civic Tab 1 scroll, Mortgage 4-hitbox bar, Identity Name Row 9 & LifeDossier Crime/Civic/Pension (120x36 & 80x24, en/ru).
	if eng194, err194 := sim.NewPlayableModernEngine(19401, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 42, BiologicalSex: modern.BioSexFemale,
		GenderIdentity: modern.GenderWoman, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 38_000_000, StartingEducation: 88,
	}); err194 == nil {
		ws194 := eng194.State
		act194 := ws194.Entities.Get(ws194.ActiveActorID)
		act194.BaseStats["core:stat:reputation"] = 82
		pc194, _, _ := kernel.GetComponent[modern.PersonComponent](act194, eng194.Components, modern.CompPerson)
		pc194.DirtyProceedsUSD = 2_400_000
		pc194.IllicitHeat = 32
		pc194.UnderworldRep = 48
		pc194.CriminalRecord = []modern.ConvictionRecord{
			{ID: "c194_1", OffenseID: modern.OffensePettyTheft, Class: modern.OffenseClassMisdemeanor, CountryISO3: "USA", ConvictedTick: 1, SentenceMonths: 3, CompletedTick: 4},
			{ID: "c194_2", OffenseID: modern.OffenseBurglary, Class: modern.OffenseClassFelProperty, CountryISO3: "USA", ConvictedTick: 5, SentenceMonths: 6, CompletedTick: 11},
		}
		pc194.CivicOffice = &modern.CivicOfficeState{
			CountryID: pc194.ResidenceCountryID, CountryISO3: "USA", CityID: pc194.ResidenceCityID,
			Currency: kernel.ReserveCurrency, Track: modern.CivicModeElectoral, Rung: 2,
			TitleKey: "modern.civic.title.mayor", TermEndTick: ws194.Clock.Tick + 24,
			ApprovalRating: 66, PeakRung: 2, ExecTermsServed: 1,
		}
		_ = kernel.SetComponent(act194, eng194.Components, modern.CompPerson, pc194)

		front194 := ws194.Entities.Add(kernel.Entity{
			Kind: kernel.KindBusiness, Alive: true, NameRef: kernel.NewTextRef("modern.sector.consumer", nil),
		})
		_ = kernel.SetComponent(front194, eng194.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc194.ResidenceCityID, SectorID: "consumer", Currency: kernel.ReserveCurrency,
			PlayerOwned: true, SeedCapital: 5_000_000, MonthlyRevenue: 11_000_000, Headcount: 14,
		})
		ws194.Graph.Add(kernel.Relation{From: act194.ID, To: front194.ID, Kind: kernel.RelOwns, CreatedAt: ws194.Clock.Tick})
		_ = kernel.SetComponent(act194, eng194.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: modern.SyndicateMafiaCamorra, Rank: modern.SyndRankCapo, IsIndependentCrew: true,
			BossTrust: 74, CrewLoyalty: 72, HeatSuspicion: 22,
			Crew: []modern.CrewMemberRecord{
				{ID: "cr1", NameEN: "Elena K.", NameRU: "Елена К.", Role: modern.CrewRoleAccountant, Loyalty: 75, Competence: 1.08},
				{ID: "cr2", NameEN: "Victor D.", NameRU: "Виктор Д.", Role: modern.CrewRoleEnforcer, Loyalty: 70, Competence: 1.04},
			},
			Bribes: []modern.BribeHook{
				{Role: modern.BribePoliceChief, CountryISO3: "USA", Currency: kernel.ReserveCurrency, MonthlyRetainer: 250_000},
			},
		})

		m194 := tui.NewModel(eng194, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m194.CloseModal("launch_fork")
		m194.ActiveTab = tui.TabDesk
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m194.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m194.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("88_v0194_hud_cadence_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 88 v0.19.4 Quarterly Cadence HUD [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m194.RenderFrame(),
				})
			}
		}

		// CrimeModal Tab 0 pickers & RICO tooltip at 120x36 & 80x24.
		m194.CrimeTab = 0
		m194.CrimeLaunderMode = sim.LaunderModeOffshore
		m194.CrimeConvCursor = 1
		m194.OpenCrimeModal()
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m194.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m194.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("88_v0194_crime_pickers_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 88 v0.19.4 Crime Pickers & RICO Tooltip [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m194.RenderFrame(),
				})
			}
		}
		// CrimeModal Tab 1 Syndicate crew/bribe pickers in scrollable pane at 80x24.
		m194.CrimeTab = 1
		m194.CrimeCrewRoleIdx = 1
		m194.CrimeBribeRoleIdx = 1
		m194.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		for _, lang := range []string{"en", "ru"} {
			m194.Lang = lang
			shots = append(shots, shotSpec{
				Name:  fmt.Sprintf("88_v0194_crime_syndicate_%s_80x24", lang),
				Title: fmt.Sprintf("birthseed — 88 v0.19.4 Syndicate Crew/Bribe Pickers [%s 80x24]", lang),
				Lang:  lang, Width: 80, Height: 24, Frame: m194.RenderFrame(),
			})
		}
		m194.CrimeTab = 0
		m194.CloseModal("crime")

		// CivicModal Tab 1 scrollable pane at 80x24.
		m194.CivicTab = 1
		m194.OpenCivicModal()
		m194.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		for _, lang := range []string{"en", "ru"} {
			m194.Lang = lang
			shots = append(shots, shotSpec{
				Name:  fmt.Sprintf("88_v0194_civic_tab1_%s_80x24", lang),
				Title: fmt.Sprintf("birthseed — 88 v0.19.4 Civic Policy Scrollable Pane [%s 80x24]", lang),
				Lang:  lang, Width: 80, Height: 24, Frame: m194.RenderFrame(),
			})
		}
		m194.CloseModal("civic")

		// MortgageModal 4-hitbox config bar + DTI tooltip at 80x24.
		m194.OpenMortgageModal()
		m194.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		for _, lang := range []string{"en", "ru"} {
			m194.Lang = lang
			shots = append(shots, shotSpec{
				Name:  fmt.Sprintf("88_v0194_mortgage_bar_%s_80x24", lang),
				Title: fmt.Sprintf("birthseed — 88 v0.19.4 Mortgage 4-Hitbox Bar & DTI Tooltip [%s 80x24]", lang),
				Lang:  lang, Width: 80, Height: 24, Frame: m194.RenderFrame(),
			})
		}
		m194.CloseModal("mortgage")

		// IdentityModal Row 7 Discreet badge & Row 9 Change Legal Name at 120x36.
		m194.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m194.OpenIdentityModal()
		m194.IdentityModalCursor = 9
		for _, lang := range []string{"en", "ru"} {
			m194.Lang = lang
			shots = append(shots, shotSpec{
				Name:  fmt.Sprintf("88_v0194_identity_name_%s_120x36", lang),
				Title: fmt.Sprintf("birthseed — 88 v0.19.4 Identity Legal Name & Discreet Row [%s 120x36]", lang),
				Lang:  lang, Width: 120, Height: 36, Frame: m194.RenderFrame(),
			})
		}
		m194.CloseModal("identity")

		// LifeReview Dossier scrolled to Crime, Civic & Pension sections at 120x36.
		m194.OpenLifeReview()
		m194.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m194.Lang = lang
			m194.LifeReviewScroll = 0
			needle := "Ret. Balance:"
			if lang == "ru" {
				needle = "Пенс. счета:"
			}
			for off := 0; off <= 30; off++ {
				m194.LifeReviewScroll = off
				f := m194.RenderFrame()
				if strings.Contains(f, needle) {
					break
				}
			}
			shots = append(shots, shotSpec{
				Name:  fmt.Sprintf("88_v0194_dossier_sections_%s_120x36", lang),
				Title: fmt.Sprintf("birthseed — 88 v0.19.4 Life Dossier Justice/Civic/Pension [%s 120x36]", lang),
				Lang:  lang, Width: 120, Height: 36, Frame: m194.RenderFrame(),
			})
		}
		m194.CloseModal("life_review")
	}

	// 89. v0.19.5 Identity Pronoun Policy Row 10, Settings Pronoun Policy Row 13 & Clean RU/EN Book Memoir Reader (120x36 & 80x24, en/ru).
	if eng195, err195 := sim.NewPlayableModernEngine(19589, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 66, BiologicalSex: modern.BioSexMale,
		GenderIdentity: modern.GenderNonBinary, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 24_000_000, StartingEducation: 92,
	}); err195 == nil {
		ws195 := eng195.State
		act195 := ws195.Entities.Get(ws195.ActiveActorID)
		act195.NameRef = kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Alex Orlov"),
			"ru": kernel.StrParam("Саша Орлов"),
		})
		pc195, _, _ := kernel.GetComponent[modern.PersonComponent](act195, eng195.Components, modern.CompPerson)
		pc195.FullNameEN = "Alex Orlov"
		pc195.FullNameRU = "Саша Орлов"
		pc195.CulturePoolID = "east_slavic"
		pc195.IdentityHistory = []modern.IdentityChangeRecord{
			{Tick: 0, GenderIdentity: modern.GenderMan, FullNameEN: "Alexei Orlov", FullNameRU: "Алексей Орлов"},
			{Tick: 480, GenderIdentity: modern.GenderNonBinary, FullNameEN: "Alex Orlov", FullNameRU: "Саша Орлов"},
		}

		bi195 := func(enVal, ruVal string) kernel.ParamValue {
			return kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(enVal),
				"ru": kernel.StrParam(ruVal),
			}))
		}
		var deuID, usaID, berlinID, nycID kernel.EntityID
		for _, cid := range ws195.Entities.ByKind(kernel.KindCountry) {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws195.Entities.Get(cid), eng195.Components, modern.CompCountry); ok {
				switch cc.ISO3 {
				case "DEU":
					deuID = cid
				case "USA":
					usaID = cid
				}
			}
		}
		for _, cityID := range ws195.Entities.ByKind(kernel.KindCity) {
			if cEnt := ws195.Entities.Get(cityID); cEnt != nil {
				switch cEnt.DefID {
				case "modern:city:berlin":
					berlinID = cityID
				case "modern:city:nyc":
					nycID = cityID
				}
			}
		}
		pc195.BirthCityID = berlinID
		pc195.ResidenceCityID = nycID
		pc195.ResidenceCountryID = usaID
		_ = kernel.SetComponent(act195, eng195.Components, modern.CompPerson, pc195)

		ws195.Chronicle = append(ws195.Chronicle,
			kernel.ChronicleEntry{Tick: 0, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": bi195("Berlin", "Берлин"), "Country": bi195("Germany", "Германия")})},
			kernel.ChronicleEntry{Tick: 72, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": bi195("Berlin", "Берлин")})},
			kernel.ChronicleEntry{Tick: 216, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18)})},
			kernel.ChronicleEntry{Tick: 264, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": bi195("MSc Quantitative Economics", "магистра экономики")})},
			kernel.ChronicleEntry{Tick: 288, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": bi195("Principal Economist", "главный экономист"), "Remote": bi195("hybrid", "гибрид")})},
			kernel.ChronicleEntry{Tick: 320, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "market", Text: kernel.NewTextRef("modern.chron.bond_bought", map[string]kernel.ParamValue{"Country": kernel.EntityParam(deuID)})},
			// World news entry injected to confirm isolation from the personal Book narrative.
			kernel.ChronicleEntry{Tick: 330, Seq: ws195.NextChronicleSeq(), ActorID: 0, Category: "politics", Text: kernel.NewTextRef("modern.chron.election", map[string]kernel.ParamValue{"Country": kernel.EntityParam(deuID)})},
			kernel.ChronicleEntry{Tick: 360, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.relocated", map[string]kernel.ParamValue{"City": kernel.EntityParam(nycID), "Country": kernel.EntityParam(usaID)})},
			kernel.ChronicleEntry{Tick: 384, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "social", Text: kernel.NewTextRef("modern.chron.child_born_v122", map[string]kernel.ParamValue{"Target": bi195("Clara Hayes", "Клара Хейз"), "Count": kernel.IntParam(1)})},
			kernel.ChronicleEntry{Tick: 480, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.transition_updated", map[string]kernel.ParamValue{"Target": bi195("Non-binary", "Небинарная")})},
			kernel.ChronicleEntry{Tick: 540, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "world", Text: kernel.NewTextRef("modern.chron.world_inflation_hit", map[string]kernel.ParamValue{"Country": kernel.EntityParam(usaID), "Pct": kernel.IntParam(6), "City": kernel.EntityParam(nycID)})},
			kernel.ChronicleEntry{Tick: 660, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "tech", Text: kernel.NewTextRef("modern.chron.biotech_therapy", map[string]kernel.ParamValue{"Years": kernel.IntParam(4)})},
			kernel.ChronicleEntry{Tick: 780, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(65)})},
			kernel.ChronicleEntry{Tick: 792, Seq: ws195.NextChronicleSeq(), ActorID: act195.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.state_pension_started", map[string]kernel.ParamValue{"Monthly": kernel.MoneyValParam(215_000, kernel.ReserveCurrency)})},
		)
		ws195.Clock.Tick = 792

		m195 := tui.NewModel(eng195, tui.Options{
			Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, PronounPolicy: "historical",
		})
		m195.CloseModal("launch_fork")
		m195.ActiveTab = tui.TabDesk

		// IdentityModal Row 10 Chronicle Pronoun Policy across 120x36 & 80x24 in EN/RU.
		m195.OpenIdentityModal()
		m195.IdentityModalCursor = 10
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m195.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m195.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("89_v0195_identity_pronoun_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 89 v0.19.5 Identity Pronoun Policy [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m195.RenderFrame(),
				})
			}
		}
		m195.CloseModal("identity")

		// SettingsModal Row 13 Chronicle Pronouns across 120x36 & 80x24 in EN/RU.
		m195.OpenSettingsModal()
		m195.SettingsCursor = 13
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m195.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m195.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("89_v0195_settings_pronoun_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 89 v0.19.5 Settings Chronicle Pronouns [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m195.RenderFrame(),
				})
			}
		}
		m195.CloseModal("settings")

		// MemoirReaderModal with relocated adult chapter + Book parity fixes across 120x36 & 80x24 in EN/RU.
		m195.OpenMemoirReader()
		book195 := eng195.QueryLifeBook("en")
		if len(book195.Chapters) > 1 {
			m195.BookChapterIdx = len(book195.Chapters) - 1
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m195.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m195.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("89_v0195_book_memoir_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 89 v0.19.5 Book Memoir Reader [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m195.RenderFrame(),
				})
			}
		}
		m195.CloseModal("memoir")
	}

	// 90. v0.20.0 — 19th Faculty (Hospitality), 23 Career Tracks filter & Pro-Hobbies Drawer (12 PNGs across EN/RU & 120x36/80x24).
	if eng200, err200 := sim.NewPlayableModernEngine(20090, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 22, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 10_000_000, StartingEducation: 72,
	}); err200 == nil {
		ws200 := eng200.State
		act200 := ws200.Entities.Get(ws200.ActiveActorID)
		_ = kernel.SetComponent(act200, eng200.Components, modern.CompHobbies, modern.HobbiesComponent{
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
		if pc200, okP200, _ := kernel.GetComponent[modern.PersonComponent](act200, eng200.Components, modern.CompPerson); okP200 {
			pc200.JobSearchActive = true
			pc200.JobSearchTargetTrack = "hospitality"
			pc200.JobBoardDefIDs = []string{
				"line_cook_barista", "sous_chef", "hotel_front_desk_lead", "event_operations_manager",
				"hotel_general_manager", "esports_rookie",
			}
			_ = kernel.SetComponent(act200, eng200.Components, modern.CompPerson, pc200)
		}

		m200 := tui.NewModel(eng200, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m200.CloseModal("launch_fork")
		m200.ActiveTab = tui.TabDesk

		// 90a. EducationModal scrolled to 19th faculty (Hospitality, Culinary & Tourism).
		m200.OpenEducationModal()
		m200.EduStep = 1
		m200.EduFacultyCursor = 18
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m200.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m200.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("90_v0200_education_hospitality_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 90 v0.20.0 Education 19th Faculty [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m200.RenderFrame(),
				})
			}
		}
		m200.CloseModal("education")

		// 90b. JobSearchModal with Hospitality track filter active & expanded v0.20.0 vacancies.
		m200.OpenJobSearchModal()
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m200.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m200.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("90_v0200_job_search_tracks_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 90 v0.20.0 Job Search 23 Tracks [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m200.RenderFrame(),
				})
			}
		}
		m200.CloseModal("job_search")

		// 90c. Inspector Drawer showing Esports, Filmmaking & Streaming, and Culinary Arts hobbies.
		m200.ShowDrawer = true
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m200.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m200.Lang = lang
				m200.PaneScroll = map[string]int{"inspect_drawer": 15}
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("90_v0200_hobbies_esports_drawer_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 90 v0.20.0 Hobbies Inspector Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m200.RenderFrame(),
				})
			}
		}
		m200.ShowDrawer = false
	}

	// 91. v0.20.1 Private Practice, Business Archetypes, Franchising & Seasoned Hustle Incorporation (12 PNGs).
	if eng201, err201 := sim.NewPlayableModernEngine(2026201, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 150_000_000, StartingEducation: 92,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
	}); err201 == nil {
		ws201 := eng201.State
		act201 := ws201.Entities.Get(ws201.ActiveActorID)
		pc201, _, _ := kernel.GetComponent[modern.PersonComponent](act201, eng201.Components, modern.CompPerson)

		// Add MD license + home_pc so private_practice and indie_app incorporation show active state.
		medIt := ws201.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "medical_board_license", Alive: true})
		_ = kernel.SetComponent(medIt, eng201.Components, modern.CompItem, modern.ItemComponent{
			DefID: "medical_board_license", Surface: "store", Slot: "license", JurisdictionISO3: "USA",
		})
		ws201.Graph.Add(kernel.Relation{From: act201.ID, To: medIt.ID, Kind: kernel.RelOwns, Strength: 100})
		pcIt := ws201.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "home_pc", Alive: true})
		_ = kernel.SetComponent(pcIt, eng201.Components, modern.CompItem, modern.ItemComponent{
			DefID: "home_pc", Surface: "store", Slot: "computer",
		})
		ws201.Graph.Add(kernel.Relation{From: act201.ID, To: pcIt.ID, Kind: kernel.RelOwns, Strength: 100})

		pc201.ActiveSideHustle = modern.SideHustleIndieAppSideproject
		pc201.SideHustleMonths = 14
		_ = kernel.SetComponent(act201, eng201.Components, modern.CompPerson, pc201)

		// Owned boutique Private Practice (licensed MD) + Franchise Unit + SaaS Franchisor Network.
		add201Biz := func(secID string, fc modern.FirmComponent) kernel.EntityID {
			e := ws201.Entities.Add(kernel.Entity{
				Kind:  kernel.KindBusiness,
				DefID: fmt.Sprintf("modern:business:%s", secID),
				NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
					"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector."+secID, nil)),
					"City":   kernel.EntityParam(pc201.ResidenceCityID),
				}),
				CreatedAt: 1,
				Alive:     true,
			})
			_ = ws201.Ledger.Mint(0, e.ID, "usd", 25_000_000, "seed")
			_ = kernel.SetComponent(e, eng201.Components, modern.CompFirm, fc)
			ws201.Graph.Add(kernel.Relation{From: act201.ID, To: e.ID, Kind: kernel.RelOwns})
			return e.ID
		}
		_ = add201Biz("healthcare", modern.FirmComponent{
			CityID: pc201.ResidenceCityID, SectorID: "healthcare", Currency: "usd",
			Headcount: 1, PlayerOwned: true, HasGM: false, Productivity: 1.25, MarketShare: 0.08,
			MonthlyRevenue: 2_850_000, MonthlyPayroll: 680_000, MonthlyPremisesCost: 140_000,
			Archetype: modern.BizArchetypePrivatePractice, LicenseTag: "licensed_md",
			TrailingEBITDA: []kernel.Amount{2_030_000, 2_030_000, 2_030_000},
		})
		_ = add201Biz("consumer", modern.FirmComponent{
			CityID: pc201.ResidenceCityID, SectorID: "consumer", Currency: "usd",
			Headcount: 6, PlayerOwned: true, HasGM: true, Productivity: 1.15, MarketShare: 0.11,
			MonthlyRevenue: 8_200_000, MonthlyPayroll: 5_100_000, MonthlyPremisesCost: 520_000,
			Archetype: modern.BizArchetypeFranchiseUnit, FranchiseRoyaltyBps: modern.FranchiseRoyaltyDefaultBps,
			TrailingEBITDA: []kernel.Amount{2_000_000, 2_050_000, 2_100_000},
		})
		_ = add201Biz("tech", modern.FirmComponent{
			CityID: pc201.ResidenceCityID, SectorID: "tech", Currency: "usd",
			Headcount: 35, PlayerOwned: true, HasGM: true, Productivity: 1.75, MarketShare: 0.24,
			MonthlyRevenue: 44_000_000, MonthlyPayroll: 24_800_000,
			Archetype: modern.BizArchetypeSaaSDigital, FranchiseNetworkActive: true, FranchiseNetworkUnits: 4,
			TrailingEBITDA: []kernel.Amount{18_000_000, 18_500_000, 19_200_000},
		})

		m201 := tui.NewModel(eng201, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m201.CloseModal("launch_fork")
		m201.ActiveTab = tui.TabBusiness
		m201.MoneySubTab = 1
		m201.BizArchetypeCursor = 1 // Private Practice in Launch selector

		// 91a. TabBusiness showing Private Practice & Franchise cards + [A] Format selector.
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m201.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m201.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("91_v0201_business_archetypes_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 91 v0.20.1 Business Archetypes & Practice [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m201.RenderFrame(),
				})
			}
		}

		// 91b. TabBusiness on 3rd firm (SaaS Franchisor) with Inspect Drawer open.
		m201.BizCursor = 2
		m201.BizFocusLaunch = false
		m201.ShowDrawer = true
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m201.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m201.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("91_v0201_franchisor_drawer_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 91 v0.20.1 Franchisor & Inspect Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m201.RenderFrame(),
				})
			}
		}
		m201.ShowDrawer = false

		// 91c. Actions Hub Career category highlighting Side Hustles & Incorporate (-50% Seed).
		m201.OpenActionsHub()
		hubView := eng201.QueryActionsHub("en", sim.ActionHubContext{})
		for ci, cat := range hubView.Categories {
			if cat.ID == sim.ActionCatCareer {
				m201.HubCategoryIdx = ci
				for ai, act := range cat.Actions {
					if act.ID == "career:incorporate_hustle" {
						m201.HubActionCursor = ai
						break
					}
				}
				break
			}
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m201.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m201.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("91_v0201_hustles_incorporate_hub_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 91 v0.20.1 Hustles & Incorporate Hub [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m201.RenderFrame(),
				})
			}
		}
		m201.CloseModal("actions_hub")
	}

	// 92. v0.20.2 Deep Entrepreneurship: Co-Founders, CapTable, Strategic Buyout & IPO Markets.
	if eng202, err := sim.NewPlayableModernEngine(2026202, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       34,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   8_000_000_000,
		StartingEducation: 94,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
	}); err == nil {
		ws202 := eng202.State
		act202 := ws202.Entities.Get(ws202.ActiveActorID)
		pc202, _, _ := kernel.GetComponent[modern.PersonComponent](act202, eng202.Components, modern.CompPerson)

		cof202 := ws202.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			DefID: "modern:person:npc",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Alex Chen"),
				"ru": kernel.StrParam("Алекс Чен"),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 92, "core:stat:stress": 12, "core:stat:education": 88},
			CreatedAt: ws202.Clock.Tick,
			Alive:     true,
		})
		_ = kernel.SetComponent(cof202, eng202.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Alex Chen", FullNameRU: "Алекс Чен",
			AgeYears: 32, ResidenceCityID: pc202.ResidenceCityID, ResidenceCountryID: pc202.ResidenceCountryID,
		})
		ws202.Graph.Add(kernel.Relation{From: act202.ID, To: cof202.ID, Kind: kernel.RelColleague, Strength: 75})

		rival202 := ws202.Entities.Add(kernel.Entity{
			Kind:  kernel.KindFirm,
			DefID: "modern:firm:rival",
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Beta Systems"),
				"ru": kernel.StrParam("Бета Системс"),
			}),
			CreatedAt: ws202.Clock.Tick,
			Alive:     true,
		})
		_ = ws202.Ledger.Mint(0, rival202.ID, "usd", 50_000_000, "cash")
		_ = kernel.SetComponent(rival202, eng202.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc202.ResidenceCityID, SectorID: "tech", Currency: "usd",
			Headcount: 14, PlayerOwned: false, Productivity: 1.2, MarketShare: 0.06,
			TrailingEBITDA: []kernel.Amount{2_000_000, 2_100_000, 2_200_000},
		})

		biz202 := ws202.Entities.Add(kernel.Entity{
			Kind:  kernel.KindBusiness,
			DefID: "modern:business:tech",
			NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
				"Sector": kernel.RefParam(kernel.NewTextRef("modern.sector.tech", nil)),
				"City":   kernel.EntityParam(pc202.ResidenceCityID),
			}),
			CreatedAt: 1,
			Alive:     true,
		})
		_ = ws202.Ledger.Mint(0, biz202.ID, "usd", 2_500_000_000, "seed")
		_ = kernel.SetComponent(biz202, eng202.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc202.ResidenceCityID, SectorID: "tech", Currency: "usd",
			Headcount: 160, PlayerOwned: true, HasGM: true, Productivity: 2.0, MarketShare: 0.30,
			Archetype:            modern.BizArchetypeSaaSDigital,
			MonthlyRevenue:       1_200_000_000,
			MonthlyPayroll:       320_000_000,
			TrailingEBITDA:       []kernel.Amount{650_000_000, 680_000_000, 700_000_000},
			PositiveEBITDAStreak: 24,
		})
		ws202.Graph.Add(kernel.Relation{From: act202.ID, To: biz202.ID, Kind: kernel.RelOwns})

		if rawCof, mErr := sim.MarshalPayload(sim.RecruitCofounderPayload{BusinessID: biz202.ID, PersonID: cof202.ID, EquityBps: 2000}); mErr == nil {
			_, _ = eng202.Apply(kernel.CommandEnvelope{Type: sim.CmdRecruitCofounder, Payload: rawCof})
		}
		if rawSeed, mErr := sim.MarshalPayload(sim.RaiseFundingRoundPayload{BusinessID: biz202.ID}); mErr == nil {
			_, _ = eng202.Apply(kernel.CommandEnvelope{Type: sim.CmdRaiseFundingRound, Payload: rawSeed})
		}
		if fcCap, okF, _ := kernel.GetComponent[modern.FirmComponent](biz202, eng202.Components, modern.CompFirm); okF {
			fcCap.BoardPressure = 38
			for i := range fcCap.CapTable {
				if fcCap.CapTable[i].Role == modern.EquityRoleAngel || fcCap.CapTable[i].Role == modern.EquityRoleVC {
					fcCap.CapTable[i].BoardSeat = true
				}
			}
			_ = kernel.SetComponent(biz202, eng202.Components, modern.CompFirm, fcCap)
		}

		m202 := tui.NewModel(eng202, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m202.CloseModal("launch_fork")
		m202.ActiveTab = tui.TabBusiness
		m202.MoneySubTab = 1
		m202.BizFocusLaunch = false
		m202.BizCursor = 0
		m202.ShowDrawer = true

		// 92a. 6 shots: TabBusiness + CapTable Inspect Drawer across EN/RU and 120x36 / 100x30 / 80x24.
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m202.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m202.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("92_v0202_biz_captable_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 92 v0.20.2 Business & CapTable Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m202.RenderFrame(),
				})
			}
		}

		// 92b. 2 shots: Strategic Buyout Offer interrupt modal in EN/RU at 120x36.
		m202.ShowDrawer = false
		const offerAmt kernel.Amount = 9_000_000_000
		ws202.EnqueueInterrupt(kernel.PendingInterrupt{
			ID:         fmt.Sprintf("biz_buyout:%d:%d", biz202.ID, ws202.Clock.Tick),
			StoryletID: "biz_strategic_buyout_offer",
			Tick:       ws202.Clock.Tick,
			PhaseOrder: 42,
			EventSeq:   ws202.NextEventSeq(),
			TargetID:   biz202.ID,
			Resource:   "usd",
			Amount:     offerAmt,
			Title: kernel.NewTextRef("modern.story.biz_strategic_buyout.title", map[string]kernel.ParamValue{
				"Firm":   kernel.EntityParam(biz202.ID),
				"Amount": kernel.MoneyValParam(offerAmt, "usd"),
			}),
			Body: kernel.NewTextRef("modern.story.biz_strategic_buyout.body", map[string]kernel.ParamValue{
				"Firm":   kernel.EntityParam(biz202.ID),
				"Amount": kernel.MoneyValParam(offerAmt, "usd"),
			}),
			Choices: []kernel.InterruptChoice{
				{ID: "decline", Label: kernel.NewTextRef("modern.story.biz_strategic_buyout.choice.decline", nil)},
				{ID: "accept", Label: kernel.NewTextRef("modern.story.biz_strategic_buyout.choice.accept", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(offerAmt, "usd"),
				})},
			},
		})
		m202.OpenModal("interrupt")
		m202.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m202.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("92_v0202_buyout_offer_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 92 v0.20.2 Strategic Buyout Offer [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m202.RenderFrame(),
			})
		}
		m202.CloseModal("interrupt")
		ws202.PendingInterrupts = nil

		// 92c. 4 shots: IPO onto KindMarket + TabMarkets Pro Manual & Inspect Drawer across EN/RU and 120x36 / 80x24.
		if fcUnlock, okF, _ := kernel.GetComponent[modern.FirmComponent](biz202, eng202.Components, modern.CompFirm); okF {
			fcUnlock.InvestorLockUntil = 0
			for i := range fcUnlock.CapTable {
				fcUnlock.CapTable[i].LockupUntil = 0
			}
			_ = kernel.SetComponent(biz202, eng202.Components, modern.CompFirm, fcUnlock)
		}
		if rawIPO, mErr := sim.MarshalPayload(sim.TakeCompanyPublicPayload{BusinessID: biz202.ID, SecondarySellPct: 15}); mErr == nil {
			_, _ = eng202.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeCompanyPublic, Payload: rawIPO})
		}
		m202.ActiveTab = tui.TabMarkets
		m202.MoneySubTab = 0
		m202.ProMarketsMode = true
		m202.MarketCursor = 0
		m202.ShowDrawer = true
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m202.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m202.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("92_v0202_ipo_markets_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 92 v0.20.2 IPO Markets & Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m202.RenderFrame(),
				})
			}
		}
	}

	// --- v0.20.3 Shots (Ultra-Luxury Collectibles, UHNW Subs, Global ETFs/Crypto, Fixed-Term CDs & Offshore Yield) ---
	if eng203, err203 := sim.NewPlayableModernEngine(20393, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       36,
		BiologicalSex:     modern.BioSexFemale,
		GenderIdentity:    modern.GenderWoman,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   8_000_000_000,
		StartingEducation: 92,
	}); err203 == nil {
		ws203 := eng203.State
		act203 := ws203.Entities.Get(ws203.ActiveActorID)
		for _, itemID := range []string{"tourbillon_watch", "private_chef_housekeeper", "private_wealth_manager"} {
			if raw, mErr := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: itemID}); mErr == nil {
				_, _ = eng203.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: raw})
			}
		}
		for _, own := range eng203.QueryItems("en").OwnedItems {
			if own.DefID == "tourbillon_watch" {
				if ent := ws203.Entities.Get(own.EntityID); ent != nil {
					if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](ent, eng203.Components, modern.CompItem); okIC {
						ic.AcquiredTick = ws203.Clock.Tick - 36
						_ = kernel.SetComponent(ent, eng203.Components, modern.CompItem, ic)
					}
				}
			}
		}
		if pc203, okPC, _ := kernel.GetComponent[modern.PersonComponent](act203, eng203.Components, modern.CompPerson); okPC {
			pc203.OffshoreBalanceUSD = 100_000_000
			pc203.OffshoreJurisdiction = "SGP"
			_ = kernel.SetComponent(act203, eng203.Components, modern.CompPerson, pc203)
		}
		if rawCD, mErr := sim.MarshalPayload(sim.OpenCDPayload{Principal: 5_000_000, TenorMonths: 12}); mErr == nil {
			_, _ = eng203.Apply(kernel.CommandEnvelope{Type: sim.CmdOpenCD, Payload: rawCD})
		}
		mktsInit203 := eng203.QueryMarkets("en", 0, 0)
		for _, bd := range mktsInit203.Bonds {
			if bd.ISO3 == "USA" {
				if rawB, mErr := sim.MarshalPayload(sim.BuyBondPayload{CountryID: bd.CountryID, Principal: 2_500_000, TenorMonths: 60}); mErr == nil {
					_, _ = eng203.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: rawB})
				}
				break
			}
		}
		for _, eq := range mktsInit203.Equities {
			if eq.SectorID == "etf_world" {
				if rawEq, mErr := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eq.MarketID, Millis: 2500}); mErr == nil {
					_, _ = eng203.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawEq})
				}
				break
			}
		}
		for len(ws203.PendingInterrupts) > 0 {
			intr := ws203.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng203.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		_, _ = eng203.Advance(1)

		m203 := tui.NewModel(eng203, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m203.CloseModal("launch_fork")
		m203.ActiveTab = tui.TabItems
		m203.MoneySubTab = 3
		m203.ItemAisleFilter = "ultra_luxury"
		m203.ItemsFocusCatalog = false
		m203.ItemOwnedCursor = 0

		// 93a. 6 shots: Ultra-Luxury Store aisle, aged appreciating watch & UHNW subs across EN/RU and 120x36 / 100x30 / 80x24.
		for _, vp := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
			m203.ShowDrawer = vp[0] == 120
			m203.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m203.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("93_v0203_ultra_luxury_store_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 93 v0.20.3 Ultra-Luxury Store & Collectibles [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m203.RenderFrame(),
				})
			}
		}

		// 93b. 4 shots: Pro Markets with 8 Global Benchmarks, Sovereign Bonds, Active 12m CD & $1M Offshore Yield across EN/RU and 120x36 / 80x24.
		m203.ActiveTab = tui.TabMarkets
		m203.MoneySubTab = 2
		m203.ProMarketsMode = true
		m203.ShowDrawer = false
		m203.MarketCursor = 0
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m203.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m203.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("93_v0203_markets_etf_cd_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 93 v0.20.3 Global Benchmarks, CDs & Offshore Yield [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m203.RenderFrame(),
				})
			}
		}

		// 93c. 2 shots: Easy Investing showing dynamic market count, diversified ETF, bond & CD portfolio in EN/RU at 120x36.
		m203.ProMarketsMode = false
		m203.ShowDrawer = false
		m203.EasyMarketCursor = 1
		m203.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m203.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("93_v0203_easy_investing_cd_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 93 v0.20.3 Easy Investing, ETF & CD Portfolio [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m203.RenderFrame(),
			})
		}
	}

	// --- v0.20.4 Shots (Global Cross-Border RE, Golden Visa RE, Vacation/Multifamily & Fixer Flipping) ---
	if eng204, err204 := sim.NewPlayableModernEngine(20494, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       36,
		BiologicalSex:     modern.BioSexMale,
		GenderIdentity:    modern.GenderMan,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   5_000_000_000, // $50M
		StartingEducation: 90,
	}); err204 == nil {
		ws204 := eng204.State
		act204 := ws204.Entities.Get(ws204.ActiveActorID)
		pc204, _, _ := kernel.GetComponent[modern.PersonComponent](act204, eng204.Components, modern.CompPerson)
		_, _ = eng204.PromoteCountryToActive("GRC")
		_, _ = eng204.PromoteCountryToActive("SGP")
		ccEnt204 := ws204.Entities.Get(pc204.ResidenceCountryID)
		cc204, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt204, eng204.Components, modern.CompCountry)

		// Attach high-income spouse for joint co-ownership & combined DTI display.
		sp204 := ws204.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Sofia Chen"),
				"ru": kernel.StrParam("София Чен"),
			}),
			Alive: true,
			BaseStats: map[kernel.StatID]float64{
				"core:stat:health":       92,
				"core:stat:credit_score": 785,
			},
		})
		_ = kernel.SetComponent(sp204, eng204.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 34, BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			CitizenshipCountryID: pc204.CitizenshipCountryID, ResidenceCountryID: pc204.ResidenceCountryID, ResidenceCityID: pc204.ResidenceCityID,
		})
		_ = kernel.SetComponent(sp204, eng204.Components, modern.CompCareer, modern.CareerComponent{
			EmployerCityID: pc204.ResidenceCityID, EmployerCountryID: pc204.ResidenceCountryID,
			SectorID: "tech", Rung: 4, MonthlySalary: 2_500_000, Currency: cc204.Currency,
		})
		if cc204.HouseholdPoolID != 0 {
			_ = ws204.Ledger.Transfer(ws204.Clock.Tick, cc204.HouseholdPoolID, sp204.ID, cc204.Currency, 500_000_000, "tuishot:spouse_seed", false)
		}
		rel204 := kernel.Relation{From: act204.ID, To: sp204.ID, Kind: kernel.RelSpouse, Symmetric: true, Strength: 94, CreatedAt: 1}
		modern.SetRelationStage(&rel204, modern.StageMarried, 1)
		ws204.Graph.Add(rel204)

		clearIntr204 := func() {
			for guard := 0; guard < 12 && len(ws204.PendingInterrupts) > 0; guard++ {
				intr := ws204.PendingInterrupts[0]
				if len(intr.Choices) == 0 {
					break
				}
				rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
			}
		}

		// Buy solo Athens Luxury Villa (100% equity > GoldenVisaMinUSD) -> obtain GRC Investor Visa backed by real estate!
		if qGRC := eng204.EstimatePropertyQuoteForCity("en", 0, "world:city:grc_athens", modern.PropClassResidential, modern.TierLuxuryVilla, modern.RateTypeFixed, 240, modern.PropUseVacation, false, false); qGRC != nil {
			if raw, mErr := sim.MarshalPayload(sim.TakeMortgagePayload{
				CityID: qGRC.CityID, TargetCityDefID: qGRC.TargetCityDefID,
				PurchasePrice: qGRC.PurchasePriceLocal, DownPayment: qGRC.PurchasePriceLocal,
				UseMode: modern.PropUseVacation, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierLuxuryVilla,
				CashPurchase: true, JointWithSpouse: false,
			}); mErr == nil {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw})
			}
		}
		if rawGV, mErr := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "GRC", Kind: modern.VisaInvestor}); mErr == nil {
			for i := 0; i < 6; i++ {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawGV})
				pCur, _, _ := kernel.GetComponent[modern.PersonComponent](ws204.Entities.Get(ws204.ActiveActorID), eng204.Components, modern.CompPerson)
				if modern.FindActiveVisa(pCur.ActiveVisas, "GRC", ws204.Clock.Tick) != nil {
					break
				}
				clearIntr204()
				_, _ = eng204.Advance(1)
			}
		}

		// Buy NYC Penthouse co-owned 50/50 with spouse Sofia Chen.
		if qNYC := eng204.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierPenthouse, modern.RateTypeFixed, 240, modern.PropUsePrimary, true, false); qNYC != nil {
			if raw, mErr := sim.MarshalPayload(sim.TakeMortgagePayload{
				CityID: qNYC.CityID, PurchasePrice: qNYC.PurchasePriceLocal, DownPayment: qNYC.PurchasePriceLocal,
				UseMode: modern.PropUsePrimary, IsPrimary: true, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierPenthouse,
				CashPurchase: true, JointWithSpouse: true,
			}); mErr == nil {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw})
			}
		}

		// Buy distressed NYC fixer-upper + start timed renovation lock & buy local 4-plex multifamily.
		if qFix := eng204.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassResidential, modern.TierFamily, modern.RateTypeFixed, 240, modern.PropUseRental, false, true); qFix != nil {
			if raw, mErr := sim.MarshalPayload(sim.TakeMortgagePayload{
				CityID: qFix.CityID, PurchasePrice: qFix.PurchasePriceLocal, DownPayment: qFix.PurchasePriceLocal,
				UseMode: modern.PropUseRental, PropertyClass: modern.PropClassResidential, PropertyTier: modern.TierFamily,
				CashPurchase: true, Distressed: true,
			}); mErr == nil {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw})
			}
		}
		props204 := eng204.QueryItems("en").OwnedProperties
		if len(props204) > 0 {
			fixID := props204[len(props204)-1].EntityID
			if rawRen, mErr := sim.MarshalPayload(sim.RenovatePropertyPayload{PropertyID: fixID, TargetLevel: 1}); mErr == nil {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdRenovateProperty, Payload: rawRen})
			}
		}
		if qMF := eng204.EstimatePropertyQuoteForCity("en", 0, "", modern.PropClassMultifamily, modern.MFGrade4Plex, modern.RateTypeFixed, 240, modern.PropUseRental, false, false); qMF != nil {
			if raw, mErr := sim.MarshalPayload(sim.TakeMortgagePayload{
				CityID: qMF.CityID, PurchasePrice: qMF.PurchasePriceLocal, DownPayment: qMF.PurchasePriceLocal,
				UseMode: modern.PropUseRental, PropertyClass: modern.PropClassMultifamily, PropertyTier: modern.MFGrade4Plex,
				CashPurchase: true,
			}); mErr == nil {
				_, _ = eng204.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeMortgage, Payload: raw})
			}
		}
		clearIntr204()

		m204 := tui.NewModel(eng204, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m204.CloseModal("launch_fork")

		// 94a. 4 shots: Global Foreign Mortgage Configurator targeting Dubai (ARE, Golden Visa RE, Joint Spouse, Fixer -25%) across EN/RU and 120x36 / 80x24.
		m204.OpenMortgageModalForCity(0, "world:city:are_dubai", modern.PropUseVacation)
		m204.MortPropTier = modern.TierLuxuryVilla
		m204.MortJointSpouse = true
		m204.MortDistressed = true
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m204.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m204.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("94_v0204_foreign_mortgage_modal_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 94 v0.20.4 Global Foreign RE Configurator [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m204.RenderFrame(),
				})
			}
		}
		m204.CloseModal("mortgage")

		// 94b. 4 shots: TabItems portfolio (Golden Visa Athens villa, renovating fixer flip, 4-plex multifamily) & Inspector Drawer across EN/RU and 120x36 / 80x24.
		m204.ActiveTab = tui.TabItems
		m204.MoneySubTab = 3
		m204.ItemsFocusCatalog = false
		items204 := eng204.QueryItems("en")
		m204.ItemOwnedCursor = len(items204.OwnedItems) // Golden Visa co-owned Athens vacation villa
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m204.ShowDrawer = vp[0] == 120
			m204.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m204.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("94_v0204_portfolio_vacation_flip_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 94 v0.20.4 Vacation Home, Multifamily & Flipping [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m204.RenderFrame(),
				})
			}
		}

		// 94c. 4 shots: TabWorld with [M: Buy RE] action bar & Foreign RE / Golden Visa InspectCity drawer across EN/RU and 120x36 / 100x30.
		m204.ActiveTab = tui.TabWorld
		m204.WorldSubTab = 1
		m204.ShowDrawer = true
		world204 := eng204.QueryWorld("en")
		for idx, c := range world204.Cities {
			if c.CountryISO3 == "GRC" {
				m204.CityCursor = idx
				break
			}
		}
		for _, vp := range [][2]int{{120, 36}, {100, 30}} {
			m204.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m204.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("94_v0204_world_foreign_re_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 94 v0.20.4 World Tab Buy RE & City Foreign RE Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m204.RenderFrame(),
				})
			}
		}
	}

	// --- v0.20.5 Shots (Philanthropy, Family Trusts, Angel/VC LP & SBLOC) ---
	if eng205, err := sim.NewPlayableModernEngine(2026205, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 42, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 320_000_000, StartingEducation: 92,
	}); err == nil {
		ws205 := eng205.State
		actor205 := ws205.Entities.Get(ws205.ActiveActorID)
		pc205, _, _ := kernel.GetComponent[modern.PersonComponent](actor205, eng205.Components, modern.CompPerson)
		clearIntr205 := func() {
			for i := 0; i < 8 && len(ws205.PendingInterrupts) > 0; i++ {
				intr := ws205.PendingInterrupts[0]
				if len(intr.Choices) == 0 {
					break
				}
				rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
			}
		}

		// Attach living minor child so EstateModal Row 7 (Child Trust) renders live candidate + escrow count.
		child205 := ws205.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:child", Alive: true, CreatedAt: ws205.Clock.Tick,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Maya Mercer"),
				"ru": kernel.StrParam("Майя Мерсер"),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 96, "core:stat:happiness": 82, "core:stat:energy": 90, "core:stat:intellect": 78},
		})
		_ = kernel.SetComponent(child205, eng205.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Maya Mercer", FullNameRU: "Майя Мерсер", AgeYears: 11,
			BirthTick: ws205.Clock.Tick - 132, ResidenceCountryID: pc205.ResidenceCountryID, ResidenceCityID: pc205.ResidenceCityID,
		})
		ws205.Graph.Add(kernel.Relation{From: actor205.ID, To: child205.ID, Kind: kernel.RelChild, Strength: 94})
		ws205.Graph.Add(kernel.Relation{From: child205.ID, To: actor205.ID, Kind: kernel.RelParent, Strength: 94})

		// Acquire liquid equity + sovereign bond, draw SBLOC (~33% LTV), donate + endow Foundation, fund Child Trust, set charity_legacy will, invest Angel & VC LP.
		mktIDs := ws205.Entities.ByKind(kernel.KindMarket)
		if len(mktIDs) > 0 {
			mc, _, _ := kernel.GetComponent[modern.MarketComponent](ws205.Entities.Get(mktIDs[0]), eng205.Components, modern.CompMarket)
			qty := max(kernel.Amount(30_000_000)/max(mc.Price, 100), 10)
			if raw, mErr := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: mktIDs[0], Qty: int64(qty)}); mErr == nil {
				_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: raw})
			}
		}
		if raw, mErr := sim.MarshalPayload(sim.BuyBondPayload{CountryID: pc205.ResidenceCountryID, Principal: 10_000_000, TenorMonths: 60}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyBond, Payload: raw})
		}
		if raw, mErr := sim.MarshalPayload(sim.DrawSBLOCPayload{Amount: 12_000_000}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdDrawSBLOC, Payload: raw})
		}
		for _, cause := range []string{"education", "health", "climate"} {
			if raw, mErr := sim.MarshalPayload(sim.DonateCharityPayload{Amount: 1_000_000, Cause: cause}); mErr == nil {
				_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdDonateCharity, Payload: raw})
			}
		}
		if raw, mErr := sim.MarshalPayload(sim.CreateFoundationPayload{Amount: 25_000_000, Focus: "climate"}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdCreateFoundation, Payload: raw})
		}
		if raw, mErr := sim.MarshalPayload(sim.CreateChildTrustPayload{ChildID: child205.ID, Amount: 15_000_000, UnlockAge: 25, Stipulation: modern.TrustStipBachelorsDegree}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdCreateChildTrust, Payload: raw})
		}
		if raw, mErr := sim.MarshalPayload(sim.SetWillPayload{Preset: modern.WillPresetCharityLegacy, CharityShareBps: 5000}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdSetWill, Payload: raw})
		}
		if raw, mErr := sim.MarshalPayload(sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdInvestAngel, Payload: raw})
		}
		if raw, mErr := sim.MarshalPayload(sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000}); mErr == nil {
			_, _ = eng205.Apply(kernel.CommandEnvelope{Type: sim.CmdCommitLPFund, Payload: raw})
		}
		clearIntr205()

		m205 := tui.NewModel(eng205, tui.Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
		m205.CloseModal("launch_fork")

		// 95a. 4 shots: Credit Modal with live SBLOC collateral, LTV meter & [S]/[W] controls across EN/RU and 120x36 / 80x24.
		m205.OpenCreditModal()
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m205.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m205.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("95_v0205_sbloc_credit_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 95 v0.20.5 SBLOC Portfolio Credit & LTV Meter [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m205.RenderFrame(),
				})
			}
		}
		m205.CloseModal("credit")

		// 95b. 4 shots: Estate & Legacy Modal with charity_legacy will, Child Trust, Direct Charity, and Family Foundation rows 7-9.
		m205.OpenEstateModal()
		m205.EstateModalCursor = 9
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m205.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m205.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("95_v0205_estate_charity_trusts_foundation_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 95 v0.20.5 Estate, Child Trusts & Family Foundation [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m205.RenderFrame(),
				})
			}
		}
		m205.CloseModal("estate")

		// 95c. 4 shots: Pro Markets scrolled to Private Markets (Angel & VC LP deals + active holdings) across EN/RU and 120x36 / 80x24.
		m205.ActiveTab = tui.TabMarkets
		m205.MoneySubTab = 2
		m205.ProMarketsMode = true
		m205.ShowDrawer = false
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			for _, lang := range []string{"en", "ru"} {
				m205.Lang = lang
				m205.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
				for i := 0; i < 30; i++ {
					m205.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: vp[0] - 8, Y: vp[1] - 6})
				}
				_ = m205.RenderFrame()
				downs := 12
				if vp[1] <= 24 {
					downs = 3
					if lang == "ru" {
						downs = 4
					}
				}
				for i := 0; i < downs; i++ {
					m205.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: vp[0] - 8, Y: vp[1] - 6})
				}
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("95_v0205_markets_angel_lp_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 95 v0.20.5 Private Markets: Angel & VC/PE LP [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m205.RenderFrame(),
				})
			}
		}
	}

	// --- v0.21.0 Shots (Schema v3 Multi-Hazard Cities, Disasters, Climate TPS & Regional QBN Storylets) ---
	if eng210, err := sim.NewPlayableModernEngine(2026210, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 31, CountryISO3: "JPN", CityDefID: "modern:city:tokyo",
		StartingCashUSD: 6_500_000, StartingEducation: 88,
	}); err == nil {
		ws210 := eng210.State
		for i := 0; i < 8 && len(ws210.PendingInterrupts) > 0; i++ {
			intr := ws210.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng210.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		_, _ = eng210.Advance(1)
		for i := 0; i < 8 && len(ws210.PendingInterrupts) > 0; i++ {
			intr := ws210.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng210.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		act210 := ws210.Entities.Get(ws210.ActiveActorID)
		pc210, _, _ := kernel.GetComponent[modern.PersonComponent](act210, eng210.Components, modern.CompPerson)
		pc210.ClimateTPSUntilTick = ws210.Clock.Tick + 11
		pc210.ClimateTPSOriginISO3 = "JPN"
		_ = kernel.SetComponent(act210, eng210.Components, modern.CompPerson, pc210)

		if cEnt := ws210.Entities.Get(pc210.ResidenceCityID); cEnt != nil {
			if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng210.Components, modern.CompCity); okCi {
				ci.SeismicAnnualProb = 0.048
				ci.CycloneAnnualProb = 0.210
				ci.FloodAnnualProb = 0.145
				ci.DroughtHeatAnnualProb = 0.055
				ci.CoastalTsunamiRisk = true
				ci.BuildingCodeResilience = 0.88
				ci.ActiveDisasterKind = modern.HazardCyclone
				ci.ActiveDisasterUntilTick = ws210.Clock.Tick + 3
				_ = kernel.SetComponent(cEnt, eng210.Components, modern.CompCity, ci)
			}
		}

		m210 := tui.NewModel(eng210, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m210.CloseModal("launch_fork")

		// 96a. 4 shots: TabWorld World Cities + City Inspector Drawer with Schema v3 multi-hazard profile & active disaster across EN/RU and 120x36 / 80x24.
		m210.ActiveTab = tui.TabWorld
		m210.WorldSubTab = 1
		world210 := eng210.QueryWorld("en")
		tokyoIdx := 0
		for idx, c := range world210.Cities {
			if c.CityID == pc210.ResidenceCityID {
				tokyoIdx = idx
				break
			}
		}
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m210.ShowDrawer = vp[0] == 120
			m210.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			if tokyoIdx > 0 {
				m210.CityCursor = 0
				_ = m210.RenderFrame()
			}
			m210.CityCursor = tokyoIdx
			for _, lang := range []string{"en", "ru"} {
				m210.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("96_v0210_city_hazards_disaster_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 96 v0.21.0 Schema v3 City Hazards & Active Disaster [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m210.RenderFrame(),
				})
			}
		}
		m210.ShowDrawer = false

		// 96b. 4 shots: Procedural Tsunami Evacuation Disaster Interrupt across EN/RU and 120x36 / 100x30.
		m210.ActiveTab = tui.TabDesk
		ws210.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "shot_intr_tsunami_210",
			StoryletID: modern.StoryletDisasterTsunamiEvac,
			Tick:       ws210.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws210.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.disaster_tsunami_evac.title", nil),
			Body: kernel.NewTextRef("modern.story.disaster_tsunami_evac.body", map[string]kernel.ParamValue{
				"City": kernel.EntityParam(pc210.ResidenceCityID),
			}),
			Choices: []kernel.InterruptChoice{
				{ID: "shelter_rebuild", Label: kernel.NewTextRef("modern.story.disaster.choice_foot_evac", nil)},
				{ID: "evacuate", Label: kernel.NewTextRef("modern.story.disaster.choice_evacuate_highground", nil)},
				{ID: "mutual_aid", Label: kernel.NewTextRef("modern.story.disaster.choice_aid_neighbors", nil)},
			},
		}}
		m210.OpenModal("interrupt")
		m210.InterruptCursor = 0
		for _, vp := range [][2]int{{120, 36}, {100, 30}} {
			m210.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m210.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("96_v0210_disaster_tsunami_interrupt_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 96 v0.21.0 Tsunami Evacuation Disaster Interrupt [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m210.RenderFrame(),
				})
			}
		}
		m210.CloseModal("interrupt")
		ws210.PendingInterrupts = nil

		// 96c. 2 shots: Mobility Modal with Climate TPS Humanitarian Asylum Active banner + HUD pill across EN/RU at 120x36.
		m210.OpenMobilityModal("DEU")
		m210.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m210.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("96_v0210_mobility_climate_tps_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 96 v0.21.0 Climate TPS Humanitarian Asylum Banner [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m210.RenderFrame(),
			})
		}
		m210.CloseModal("mobility")

		// 96d. 2 shots: Regional QBN Storylet Modal (East Asia Lunar Lantern Reunion) across EN/RU at 120x36.
		ws210.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "shot_intr_reg_ea_210",
			StoryletID: "reg_ea_lunar_lantern_reunion",
			Tick:       ws210.Clock.Tick,
			PhaseOrder: int(kernel.PhaseEvents),
			EventSeq:   ws210.NextEventSeq(),
			Title:      kernel.NewTextRef("modern.story.reg_ea_lunar_lantern_reunion.title", nil),
			Body:       kernel.NewTextRef("modern.story.reg_ea_lunar_lantern_reunion.body", nil),
			Choices: []kernel.InterruptChoice{
				{ID: "dumpling_table", Label: kernel.NewTextRef("modern.story.reg_ea_lunar_lantern_reunion.choice_dumplings", nil)},
				{ID: "red_envelopes", Label: kernel.NewTextRef("modern.story.reg_ea_lunar_lantern_reunion.choice_envelopes", nil)},
				{ID: "watch_lanterns", Label: kernel.NewTextRef("modern.story.reg_ea_lunar_lantern_reunion.choice_lanterns", nil)},
			},
		}}
		m210.OpenModal("interrupt")
		m210.InterruptCursor = 0
		m210.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m210.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("96_v0210_qbn_regional_storylet_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 96 v0.21.0 Regional QBN Storylet: Lunar Lantern Reunion [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m210.RenderFrame(),
			})
		}
		m210.CloseModal("interrupt")
		ws210.PendingInterrupts = nil
	}

	// --- v0.21.1 Shots (Milestones, Wedding Tiers, Travel & Stamps, 6 New Hobbies, 5-Species Pets) ---
	if eng211, err := sim.NewPlayableModernEngine(2026211, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 39, CountryISO3: "USA", CityDefID: "modern:city:new_york",
		StartingCashUSD: 14_000_000, StartingEducation: 86,
	}); err == nil {
		ws211 := eng211.State
		for i := 0; i < 8 && len(ws211.PendingInterrupts) > 0; i++ {
			intr := ws211.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng211.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		act211 := ws211.Entities.Get(ws211.ActiveActorID)
		pc211, _, _ := kernel.GetComponent[modern.PersonComponent](act211, eng211.Components, modern.CompPerson)
		pc211.ParentCareMode = modern.ParentCareHandsOn
		pc211.VisitedISO3s = []string{"JPN", "FRA", "ITA"}
		pc211.TripsTaken = 4
		_ = kernel.SetComponent(act211, eng211.Components, modern.CompPerson, pc211)

		hc211, _, _ := kernel.GetComponent[modern.HealthComponent](act211, eng211.Components, modern.CompHealth)
		hc211.Pets = []modern.PetRecord{
			{
				ID: "pet_211_1", Species: modern.PetSpeciesDog, NameKey: "modern.pet.name.dog.1",
				Origin: modern.PetOriginShelter, Health: 96, TrainingSkill: 88, TherapyCertified: true, ShowAwards: 2,
			},
			{
				ID: "pet_211_2", Species: modern.PetSpeciesHorse, NameKey: "modern.pet.name.horse.2",
				Origin: modern.PetOriginBreeder, Health: 92, TrainingSkill: 70, ShowAwards: 1,
			},
		}
		_ = kernel.SetComponent(act211, eng211.Components, modern.CompHealth, hc211)
		_ = kernel.SetComponent(act211, eng211.Components, modern.CompHobbies, modern.HobbiesComponent{
			Hobbies: []modern.HobbyRecord{
				{Discipline: modern.HobbyMartialArts, Domain: modern.HobbyDomainSports, Tier: modern.HobbyTierCompetitive, PeakTier: modern.HobbyTierCompetitive, Skill: 68, Active: true, BandwidthCost: 8},
				{Discipline: modern.HobbySailing, Domain: modern.HobbyDomainCivicLifestyle, Tier: modern.HobbyTierCasual, PeakTier: modern.HobbyTierCasual, Skill: 46, Active: true, BandwidthCost: 6},
			},
		})

		partner211 := ws211.Entities.Add(kernel.Entity{
			Kind:  kernel.KindPerson,
			Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Elena Vance"),
				"ru": kernel.StrParam("Елена Ванс"),
			}),
			BaseStats: map[kernel.StatID]float64{"core:stat:health": 88, "core:stat:education": 82},
		})
		_ = kernel.SetComponent(partner211, eng211.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Elena Vance", FullNameRU: "Елена Ванс",
			BirthTick: pc211.BirthTick, AgeYears: pc211.AgeYears,
			BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman,
			ResidenceCountryID: pc211.ResidenceCountryID, ResidenceCityID: pc211.ResidenceCityID,
			CitizenshipCountryID: pc211.CitizenshipCountryID, BandwidthCap: 100,
		})
		rel211 := kernel.Relation{
			From: act211.ID, To: partner211.ID, Kind: kernel.RelPartner, Symmetric: true, Strength: 88, CreatedAt: 1,
			Tags: []string{modern.StageEngaged, "origin:" + modern.OriginMutual},
		}
		modern.SetRelationStage(&rel211, modern.StageEngaged, 1)
		ws211.Graph.Add(rel211)
		rel211Rev := rel211
		rel211Rev.From, rel211Rev.To = partner211.ID, act211.ID
		ws211.Graph.Add(rel211Rev)

		m211 := tui.NewModel(eng211, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m211.CloseModal("launch_fork")

		// 97a. 4 shots: Wedding & Ceremony Planner Modal across EN/RU and 120x36 / 80x24.
		m211.OpenWeddingModal(partner211.ID)
		m211.WeddingTierIdx = 2
		m211.WeddingHoneymoon = true
		m211.WeddingPrenup = true
		m211.WeddingCursor = 1
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m211.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m211.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("97_v0211_wedding_modal_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 97 v0.21.1 Wedding & Ceremony Planner [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m211.RenderFrame(),
				})
			}
		}
		m211.CloseModal("wedding")

		// 97b. 4 shots: Global Travel & Passport Planner Modal across EN/RU and 120x36 / 80x24.
		m211.OpenTravelModal("JPN")
		m211.TravelStyleIdx = 2
		m211.TravelCompIdx = 1
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m211.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m211.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("97_v0211_travel_modal_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 97 v0.21.1 Global Travel & Passport Planner [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m211.RenderFrame(),
				})
			}
		}
		m211.CloseModal("travel")

		// 97c. 2 shots: Desk + Inspector Drawer with Therapy Pets, New Hobbies, Parent Care & Passport Stamps (EN/RU 120x36).
		m211.ActiveTab = tui.TabDesk
		m211.ShowDrawer = true
		m211.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m211.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("97_v0211_desk_pets_hobbies_stamps_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 97 v0.21.1 Pets, Hobbies, Parent Care & Passport Stamps [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m211.RenderFrame(),
			})
		}
		m211.ShowDrawer = false

		// 97d. 2 shots: Milestone Birthday 40 Interrupt Modal across EN/RU at 120x36.
		ws211.PendingInterrupts = []kernel.PendingInterrupt{{
			ID:         "shot_intr_milestone_40_211",
			StoryletID: modern.StoryletMilestoneBirthday,
			Tick:       ws211.Clock.Tick,
			PhaseOrder: int(kernel.PhasePlayer),
			EventSeq:   ws211.NextEventSeq(),
			Amount:     40,
			Title:      kernel.NewTextRef("modern.story.milestone_birthday.title", map[string]kernel.ParamValue{"Age": kernel.IntParam(40)}),
			Body:       kernel.NewTextRef("modern.story.milestone_birthday.body", map[string]kernel.ParamValue{"Age": kernel.IntParam(40)}),
			Choices: []kernel.InterruptChoice{
				{ID: "quiet_reflection", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_quiet", nil)},
				{ID: "family_dinner", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_dinner", nil)},
				{ID: "milestone_party", Label: kernel.NewTextRef("modern.story.milestone_birthday.choice_party", nil)},
			},
		}}
		m211.OpenModal("interrupt")
		m211.InterruptCursor = 2
		m211.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		for _, lang := range []string{"en", "ru"} {
			m211.Lang = lang
			shots = append(shots, shotSpec{
				Name:   fmt.Sprintf("97_v0211_milestone_birthday_interrupt_%s_120x36", lang),
				Title:  fmt.Sprintf("birthseed — 97 v0.21.1 Milestone Birthday 40 Interrupt [%s 120x36]", lang),
				Lang:   lang,
				Width:  120,
				Height: 36,
				Frame:  m211.RenderFrame(),
			})
		}
		m211.CloseModal("interrupt")
		ws211.PendingInterrupts = nil
	}

	// 98. v0.21.2 Autonomous NPCs, 3-Generation Dynasties, Family Tree Modal & Heirlooms (12 shots).
	if eng212, err := sim.NewPlayableModernEngine(21299, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 36, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 45_000_000, StartingEducation: 88,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	}); err == nil {
		ws212 := eng212.State
		for i := 0; i < 8 && len(ws212.PendingInterrupts) > 0; i++ {
			intr := ws212.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng212.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		act212 := ws212.Entities.Get(ws212.ActiveActorID)
		pc212, _, _ := kernel.GetComponent[modern.PersonComponent](act212, eng212.Components, modern.CompPerson)
		pc212.DynastyGeneration = 3
		pc212.DynastySurnameEN = "Mercer"
		pc212.DynastySurnameRU = "Мерсер"
		pc212.DynastyLineage = []modern.AncestorRecord{
			{
				EntityID: 901, Generation: 1, FullNameEN: "Arthur Mercer", FullNameRU: "Артур Мерсер",
				BirthTick: -62 * 12, EndTick: -18 * 12, DeathCauseKey: modern.DeathCauseOldAge,
				FinalNetWorthUSD: 18_500_000, CountryISO3: "USA",
			},
			{
				EntityID: 902, Generation: 2, FullNameEN: "Claire Mercer", FullNameRU: "Клэр Мерсер",
				BirthTick: -38 * 12, EndTick: -2 * 12, DeathCauseKey: modern.DeathCauseCardiovascular,
				FinalNetWorthUSD: 34_200_000, CountryISO3: "USA",
			},
		}
		_ = kernel.SetComponent(act212, eng212.Components, modern.CompPerson, pc212)

		addShotKin := func(nameEN, nameRU, relKind, stage string, age int, alive bool) {
			ent := ws212.Entities.Add(kernel.Entity{
				Kind:  kernel.KindPerson,
				Alive: alive,
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU),
				}),
			})
			_ = kernel.SetComponent(ent, eng212.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN: nameEN, FullNameRU: nameRU, AgeYears: age,
				BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
				ResidenceCityID: pc212.ResidenceCityID, ResidenceCountryID: pc212.ResidenceCountryID,
			})
			rel := kernel.Relation{From: act212.ID, To: ent.ID, Kind: relKind, Strength: 84, CreatedAt: 1}
			if stage != "" {
				modern.SetRelationStage(&rel, stage, 1)
			}
			ws212.Graph.Add(rel)
		}
		addShotKin("Eleanor Mercer", "Элеонора Мерсер", kernel.RelGrandparent, "", 84, false)
		addShotKin("Robert Mercer", "Роберт Мерсер", kernel.RelParent, "", 64, true)
		addShotKin("David Hall", "Дэвид Холл", kernel.RelSpouse, modern.StageMarried, 37, true)
		addShotKin("Lucas Mercer", "Лукас Мерсер", kernel.RelSibling, "", 34, true)
		addShotKin("Nora Brooks", "Нора Брукс", kernel.RelCousin, "", 31, true)
		addShotKin("Emily Hall", "Эмили Холл", kernel.RelChild, "", 15, true)
		addShotKin("Sofia Hayes", "София Хейс", kernel.RelNieceNephew, "", 12, true)
		addShotKin("Liam Hall", "Лиам Холл", kernel.RelGrandchild, "", 2, true)

		rawBuyWatch, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "luxury_watch"})
		_, _ = eng212.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuyWatch})
		rawBuyArt, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "collector_art_piece"})
		_, _ = eng212.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawBuyArt})
		for _, edge := range ws212.Graph.Outgoing(act212.ID, kernel.RelOwns) {
			if it := ws212.Entities.Get(edge.To); it != nil && it.Kind == kernel.KindItem {
				ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, eng212.Components, modern.CompItem)
				if ok && ic.DefID == "luxury_watch" {
					ic.IsHeirloom = true
					ic.HeirloomOriginID = 901
					ic.HeirloomOriginNameEN = "Arthur Mercer"
					ic.HeirloomOriginNameRU = "Артур Мерсер"
					ic.HeirloomGenCount = 3
					_ = kernel.SetComponent(it, eng212.Components, modern.CompItem, ic)
				}
			}
		}

		m212 := tui.NewModel(eng212, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m212.CloseModal("launch_fork")

		// 98a. 4 shots: 5-Tier Family Tree Modal across EN/RU and 120x36 / 80x24.
		m212.OpenFamilyTreeModal(false)
		m212.FamilyTreeTab = 0
		m212.FamilyTreeCursor = 2
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m212.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m212.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("98_v0212_family_tree_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 98 v0.21.2 5-Tier Family Tree Modal [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m212.RenderFrame(),
				})
			}
		}

		// 98b. 4 shots: Dynasty Lineage & Ancestors Modal across EN/RU and 120x36 / 80x24.
		m212.FamilyTreeTab = 1
		m212.FamilyTreeCursor = 0
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m212.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m212.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("98_v0212_dynasty_lineage_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 98 v0.21.2 3-Gen Dynasty Lineage [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m212.RenderFrame(),
				})
			}
		}
		m212.CloseModal("family_tree")

		// 98c. 4 shots: TabItems Heirloom Badges & Drawer Provenance across EN/RU and 120x36 / 80x24.
		m212.ActiveTab = tui.TabItems
		m212.ItemsFocusCatalog = false
		m212.ItemOwnedCursor = 0
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m212.ShowDrawer = vp[0] >= 100
			m212.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m212.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("98_v0212_heirlooms_items_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 98 v0.21.2 Heirlooms & Provenance [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m212.RenderFrame(),
				})
			}
		}
		m212.ShowDrawer = false
	}

	// 99. v0.21.3 Bucket List Modal, Civil Court Tab & Granular Mental Health Drawer (12 shots).
	if eng213, err := sim.NewPlayableModernEngine(21399, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 25_000_000, StartingEducation: 90,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	}); err == nil {
		ws213 := eng213.State
		for i := 0; i < 8 && len(ws213.PendingInterrupts) > 0; i++ {
			intr := ws213.PendingInterrupts[0]
			if len(intr.Choices) == 0 {
				break
			}
			rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
			_, _ = eng213.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
		}
		if ws213.Clock.Tick == 0 {
			_, _ = eng213.Advance(1)
			ws213.PendingInterrupts = nil
		}
		act213 := ws213.Entities.Get(ws213.ActiveActorID)
		act213.BaseStats["core:stat:reputation"] = 68
		pc213, _, _ := kernel.GetComponent[modern.PersonComponent](act213, eng213.Components, modern.CompPerson)
		pc213.LastLayoffInvoluntary = true
		pc213.LastLayoffTick = ws213.Clock.Tick
		pc213.VisitedISO3s = []string{"USA", "DEU", "JPN", "FRA", "GBR"}
		pc213.TaxRetainerActive = true
		pc213.BucketList = []modern.BucketGoalRecord{
			{GoalID: "visit_5_countries", SelectedTick: 1, Completed: true, CompletedTick: ws213.Clock.Tick},
			{GoalID: "visit_12_countries", SelectedTick: 1},
			{GoalID: "reach_executive", SelectedTick: 1},
			{GoalID: "own_primary_home", SelectedTick: 1},
		}
		pc213.CivilHistory = []modern.CivilLawsuitRecord{
			{CaseID: "civ_hist_1", Kind: modern.CivilKindLandlordTenant, Role: modern.CivilRolePlaintiff, Outcome: modern.CivilOutcomeWon, NetDeltaUSD: 1_500_000, ResolvedTick: 1},
			{CaseID: "civ_hist_2", Kind: modern.CivilKindIPPatent, Role: modern.CivilRoleDefendant, Outcome: modern.CivilOutcomeSettled, NetDeltaUSD: -1_575_000, ResolvedTick: 1},
		}
		_ = kernel.SetComponent(act213, eng213.Components, modern.CompPerson, pc213)

		rawDef213, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA, RetainCounsel: true})
		_, _ = eng213.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawDef213})

		hc213, _, _ := kernel.GetComponent[modern.HealthComponent](act213, eng213.Components, modern.CompHealth)
		hc213.Chronics = append(hc213.Chronics,
			modern.ChronicCondition{Kind: modern.MHKindChronicBurnout, Stage: "managed", Severity: 0.50, OnsetTick: 1},
			modern.ChronicCondition{Kind: modern.MHKindAnxiety, Stage: "uncontrolled", Severity: 0.45, OnsetTick: 1},
		)
		hc213.SocialIsolationMonths = 4
		_ = kernel.SetComponent(act213, eng213.Components, modern.CompHealth, hc213)
		_, _ = eng213.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed})
		_, _ = eng213.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy})

		m213 := tui.NewModel(eng213, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m213.CloseModal("launch_fork")

		// 99a. 4 shots: Lifetime Bucket List Modal across EN/RU and 120x36 / 80x24.
		m213.OpenBucketListModal(false)
		m213.BucketListCursor = 1
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m213.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m213.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("99_v0213_bucket_list_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 99 v0.21.3 Bucket List Modal [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m213.RenderFrame(),
				})
			}
		}
		m213.CloseModal("bucket_list")

		// 99b. 4 shots: Civil Litigation Docket Tab (CrimeModal Tab 2) across EN/RU and 120x36 / 80x24.
		m213.CivilRetainCounsel = true
		m213.OpenCivilCourtModal()
		m213.CrimeCursor = 1
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m213.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m213.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("99_v0213_civil_court_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 99 v0.21.3 Civil Litigation Docket [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m213.RenderFrame(),
				})
			}
		}
		m213.CloseModal("crime")

		// 99c. 4 shots: Granular Mental Health + Psych Rx + Isolation + Bucket Summary in Inspect Drawer across EN/RU and 120x36 / 80x24.
		m213.ActiveTab = tui.TabDesk
		m213.ShowDrawer = true
		for _, vp := range [][2]int{{120, 36}, {80, 24}} {
			m213.Update(tea.WindowSizeMsg{Width: vp[0], Height: vp[1]})
			for _, lang := range []string{"en", "ru"} {
				m213.Lang = lang
				_ = m213.RenderFrame()
				if vp[0] < 100 {
					m213.Update(tea.KeyMsg{Type: tea.KeyHome})
					for d := 0; d < 5; d++ {
						m213.Update(tea.KeyMsg{Type: tea.KeyDown})
					}
				} else {
					m213.Update(tea.KeyMsg{Type: tea.KeyHome})
					for s := 0; s < 3; s++ {
						m213.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown, X: vp[0] - 4, Y: vp[1] / 2})
					}
				}
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("99_v0213_mental_health_drawer_%s_%dx%d", lang, vp[0], vp[1]),
					Title:  fmt.Sprintf("birthseed — 99 v0.21.3 Mental Health & Drawer [%s %dx%d]", lang, vp[0], vp[1]),
					Lang:   lang,
					Width:  vp[0],
					Height: vp[1],
					Frame:  m213.RenderFrame(),
				})
			}
		}
		m213.ShowDrawer = false
	}

	// 100. v0.21.4 Pre-v1.0.0 100x30 Viewport Audit Matrix (16 shots).
	if eng214, err214 := sim.NewPlayableModernEngine(21400, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 38, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 35_000_000, StartingEducation: 90,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	}); err214 == nil {
		ws214 := eng214.State
		drain214 := func() {
			for i := 0; i < 8 && len(ws214.PendingInterrupts) > 0; i++ {
				intr := ws214.PendingInterrupts[0]
				if len(intr.Choices) == 0 {
					break
				}
				rawR, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: intr.Choices[0].ID})
				_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rawR})
			}
		}
		drain214()
		for t := 0; t < 6; t++ {
			_, _ = eng214.Advance(1)
			drain214()
		}
		ws214.PendingInterrupts = nil

		act214 := ws214.Entities.Get(ws214.ActiveActorID)
		act214.BaseStats["core:stat:reputation"] = 72
		pc214, _, _ := kernel.GetComponent[modern.PersonComponent](act214, eng214.Components, modern.CompPerson)
		pc214.LastLayoffInvoluntary = true
		pc214.LastLayoffTick = ws214.Clock.Tick
		pc214.VisitedISO3s = []string{"USA", "DEU", "JPN", "FRA", "GBR"}
		pc214.TripsTaken = 5
		pc214.TaxRetainerActive = true
		pc214.DynastySurnameEN = "Mercer"
		pc214.DynastySurnameRU = "Мерсер"
		pc214.DynastyGeneration = 3
		pc214.DynastyLineage = []modern.AncestorRecord{
			{
				EntityID: 901, Generation: 1, FullNameEN: "Arthur Mercer", FullNameRU: "Артур Мерсер",
				BirthTick: -62 * 12, EndTick: -18 * 12, DeathCauseKey: modern.DeathCauseOldAge,
				FinalNetWorthUSD: 18_500_000, CountryISO3: "USA",
			},
			{
				EntityID: 902, Generation: 2, FullNameEN: "Claire Mercer", FullNameRU: "Клэр Мерсер",
				BirthTick: -38 * 12, EndTick: -2 * 12, DeathCauseKey: modern.DeathCauseCardiovascular,
				FinalNetWorthUSD: 34_200_000, CountryISO3: "USA",
			},
		}
		pc214.BucketList = []modern.BucketGoalRecord{
			{GoalID: "visit_5_countries", SelectedTick: 1, Completed: true, CompletedTick: ws214.Clock.Tick},
			{GoalID: "visit_12_countries", SelectedTick: 1},
			{GoalID: "reach_executive", SelectedTick: 1},
			{GoalID: "own_primary_home", SelectedTick: 1},
		}
		pc214.CivilHistory = []modern.CivilLawsuitRecord{
			{CaseID: "civ_hist_1", Kind: modern.CivilKindLandlordTenant, Role: modern.CivilRolePlaintiff, Outcome: modern.CivilOutcomeWon, NetDeltaUSD: 1_500_000, ResolvedTick: 1},
			{CaseID: "civ_hist_2", Kind: modern.CivilKindIPPatent, Role: modern.CivilRoleDefendant, Outcome: modern.CivilOutcomeSettled, NetDeltaUSD: -1_575_000, ResolvedTick: 1},
		}
		_ = kernel.SetComponent(act214, eng214.Components, modern.CompPerson, pc214)

		addShotKin214 := func(nameEN, nameRU, relKind, stage string, age int, alive bool) {
			ent := ws214.Entities.Add(kernel.Entity{
				Kind:  kernel.KindPerson,
				Alive: alive,
				NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(nameEN), "ru": kernel.StrParam(nameRU),
				}),
			})
			_ = kernel.SetComponent(ent, eng214.Components, modern.CompPerson, modern.PersonComponent{
				FullNameEN: nameEN, FullNameRU: nameRU, AgeYears: age,
				BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
				ResidenceCityID: pc214.ResidenceCityID, ResidenceCountryID: pc214.ResidenceCountryID,
			})
			rel := kernel.Relation{From: act214.ID, To: ent.ID, Kind: relKind, Strength: 84, CreatedAt: 1}
			if stage != "" {
				modern.SetRelationStage(&rel, stage, 1)
			}
			ws214.Graph.Add(rel)
		}
		addShotKin214("Eleanor Mercer", "Элеонора Мерсер", kernel.RelGrandparent, "", 84, false)
		addShotKin214("Robert Mercer", "Роберт Мерсер", kernel.RelParent, "", 64, true)
		addShotKin214("David Hall", "Дэвид Холл", kernel.RelSpouse, modern.StageMarried, 39, true)
		addShotKin214("Lucas Mercer", "Лукас Мерсер", kernel.RelSibling, "", 36, true)
		addShotKin214("Emily Hall", "Эмили Холл", kernel.RelChild, "", 21, true)
		addShotKin214("Sofia Hayes", "София Хейс", kernel.RelNieceNephew, "", 12, true)
		addShotKin214("Liam Hall", "Лиам Холл", kernel.RelGrandchild, "", 2, true)

		rawWatch214, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "luxury_watch"})
		_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawWatch214})
		for _, edge := range ws214.Graph.Outgoing(act214.ID, kernel.RelOwns) {
			if it := ws214.Entities.Get(edge.To); it != nil && it.Kind == kernel.KindItem {
				if ic, ok, _ := kernel.GetComponent[modern.ItemComponent](it, eng214.Components, modern.CompItem); ok && ic.DefID == "luxury_watch" {
					rawHeir, _ := sim.MarshalPayload(sim.DesignateHeirloomPayload{ItemEntityID: it.ID})
					_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdDesignateHeirloom, Payload: rawHeir})
					ic, _, _ = kernel.GetComponent[modern.ItemComponent](it, eng214.Components, modern.CompItem)
					ic.HeirloomGenCount = 3
					_ = kernel.SetComponent(it, eng214.Components, modern.CompItem, ic)
					break
				}
			}
		}

		rawDef214, _ := sim.MarshalPayload(sim.FileCivilLawsuitPayload{Kind: modern.CivilKindDefamationNDA, RetainCounsel: true})
		_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdFileCivilLawsuit, Payload: rawDef214})

		hc214, _, _ := kernel.GetComponent[modern.HealthComponent](act214, eng214.Components, modern.CompHealth)
		hc214.Chronics = append(hc214.Chronics,
			modern.ChronicCondition{Kind: modern.MHKindChronicBurnout, Stage: "managed", Severity: 0.50, OnsetTick: 1},
			modern.ChronicCondition{Kind: modern.MHKindAnxiety, Stage: "uncontrolled", Severity: 0.45, OnsetTick: 1},
		)
		hc214.SocialIsolationMonths = 4
		_ = kernel.SetComponent(act214, eng214.Components, modern.CompHealth, hc214)
		_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdTogglePsychMed})
		_, _ = eng214.Apply(kernel.CommandEnvelope{Type: sim.CmdAttendTherapy})

		bi214 := func(en, ru string) kernel.ParamValue {
			return kernel.RefParam(kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam(en), "ru": kernel.StrParam(ru),
			}))
		}
		filteredChron := make([]kernel.ChronicleEntry, 0, len(ws214.Chronicle)+8)
		filteredChron = append(filteredChron,
			kernel.ChronicleEntry{Tick: pc214.BirthTick, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.born", map[string]kernel.ParamValue{"City": bi214("New York", "Нью-Йорк"), "Country": bi214("United States", "США")})},
			kernel.ChronicleEntry{Tick: pc214.BirthTick + 72, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.started_school", map[string]kernel.ParamValue{"City": bi214("New York", "Нью-Йорк")})},
			kernel.ChronicleEntry{Tick: pc214.BirthTick + 216, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.came_of_age", map[string]kernel.ParamValue{"Age": kernel.IntParam(18), "City": bi214("New York", "Нью-Йорк")})},
			kernel.ChronicleEntry{Tick: pc214.BirthTick + 264, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.degree_graduated", map[string]kernel.ParamValue{"Degree": bi214("MSc Data Science", "магистр анализа данных")})},
			kernel.ChronicleEntry{Tick: pc214.BirthTick + 288, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "career", Text: kernel.NewTextRef("modern.chron.hired", map[string]kernel.ParamValue{"Role": bi214("Principal Architect", "главный архитектор"), "Remote": bi214("hybrid", "гибрид")})},
			kernel.ChronicleEntry{Tick: pc214.BirthTick + 360, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.milestone_birthday", map[string]kernel.ParamValue{"Age": kernel.IntParam(30)})},
		)
		for _, ce := range ws214.Chronicle {
			if ce.Text.Key == "modern.chron.reunion_25" {
				continue
			}
			filteredChron = append(filteredChron, ce)
		}
		filteredChron = append(filteredChron,
			kernel.ChronicleEntry{Tick: 1, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "travel", Text: kernel.NewTextRef("modern.chron.vacation_dest", map[string]kernel.ParamValue{"Country": bi214("Japan", "Япония"), "Style": bi214("standard", "стандартный"), "Cost": kernel.MoneyValParam(220_000, kernel.ReserveCurrency)})},
			kernel.ChronicleEntry{Tick: 4, Seq: ws214.NextChronicleSeq(), ActorID: act214.ID, Category: "life", Text: kernel.NewTextRef("modern.chron.bucket_goal_completed", map[string]kernel.ParamValue{"Goal": bi214("Visit 5 Countries", "Посетить 5 стран")})},
		)
		ws214.Chronicle = filteredChron

		m214 := tui.NewModel(eng214, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 100, Height: 30})
		m214.CloseModal("launch_fork")
		m214.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

		add100x30 := func(suffix, title string) {
			for _, lang := range []string{"en", "ru"} {
				m214.Lang = lang
				shots = append(shots, shotSpec{
					Name:   fmt.Sprintf("100%s_%s_100x30", suffix, lang),
					Title:  fmt.Sprintf("birthseed — 100 %s [%s 100x30]", title, lang),
					Lang:   lang,
					Width:  100,
					Height: 30,
					Frame:  m214.RenderFrame(),
				})
			}
		}

		// 100a: Desk + Inspector Drawer (2 shots).
		m214.ActiveTab = tui.TabDesk
		m214.ShowDrawer = true
		add100x30("a_v0214_desk", "v0.21.4 Desk & Drawer")
		m214.ShowDrawer = false

		// 100b: Actions Hub (2 shots).
		m214.OpenActionsHub()
		m214.HubCategoryIdx = 0
		add100x30("b_v0214_actions_hub", "v0.21.4 Actions Hub")
		m214.CloseModal("actions_hub")

		// 100c: Markets (2 shots).
		m214.ActiveTab = tui.TabMarkets
		m214.ProMarketsMode = true
		add100x30("c_v0214_markets", "v0.21.4 Markets")

		// 100d: Book Memoir Reader (2 shots).
		m214.ActiveTab = tui.TabDesk
		m214.OpenMemoirReader()
		if bk214 := eng214.QueryLifeBook("en"); len(bk214.Chapters) > 1 {
			m214.BookChapterIdx = len(bk214.Chapters) - 1
		}
		add100x30("d_v0214_book_memoir", "v0.21.4 Memoir Reader")
		m214.CloseModal("memoir")

		// 100e: 5-Tier Family Tree Modal (2 shots).
		m214.OpenFamilyTreeModal(false)
		m214.FamilyTreeTab = 0
		m214.FamilyTreeCursor = 2
		add100x30("e_v0214_family_tree", "v0.21.4 Family Tree")
		m214.CloseModal("family_tree")

		// 100f: Bucket List Modal (2 shots).
		m214.OpenBucketListModal(false)
		m214.BucketListCursor = 1
		add100x30("f_v0214_bucket_list", "v0.21.4 Bucket List")
		m214.CloseModal("bucket_list")

		// 100g: Civil Litigation Docket Modal (2 shots).
		m214.CivilRetainCounsel = true
		m214.OpenCivilCourtModal()
		m214.CrimeCursor = 1
		add100x30("g_v0214_civil_court", "v0.21.4 Civil Court")
		m214.CloseModal("crime")

		// 101a-101d: v1.0.3 Stitch Design System 120x36 Showcase Shots (Desk+Drawer Dark/Light/Okabe-Ito & Pro Markets Footer).
		m103Dark := tui.NewModel(eng214, tui.Options{Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36})
		m103Dark.CloseModal("launch_fork")
		m103Dark.ShowDrawer = true
		m103Dark.ActiveTab = tui.TabDesk
		m103Dark.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name:   "101a_v103_desk_drawer_en_120x36",
			Title:  "birthseed — 101a v1.0.3 Stitch 3-Pane Desk & Drawer [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m103Dark.RenderFrame(),
		})

		m103Light := tui.NewModel(eng214, tui.Options{
			Lang: "en", ForceColorUnicode: true, ColorPolarity: string(tui.PolarityLight), Width: 120, Height: 36,
		})
		m103Light.CloseModal("launch_fork")
		m103Light.ShowDrawer = true
		m103Light.ActiveTab = tui.TabDesk
		m103Light.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name:    "101b_v103_desk_light_en_120x36",
			Title:   "birthseed — 101b v1.0.3 Stitch Light Polarity Desk [en 120x36]",
			Lang:    "en",
			Width:   120,
			Height:  36,
			LightBG: true,
			Frame:   m103Light.RenderFrame(),
		})

		m103CB := tui.NewModel(eng214, tui.Options{
			Lang: "en", ForceColorUnicode: true, ColorMode: string(tui.ColorModeOkabeIto), Width: 120, Height: 36,
		})
		m103CB.CloseModal("launch_fork")
		m103CB.ShowDrawer = true
		m103CB.ActiveTab = tui.TabDesk
		m103CB.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name:   "101c_v103_desk_okabe_ito_en_120x36",
			Title:  "birthseed — 101c v1.0.3 Okabe-Ito Palette Desk [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m103CB.RenderFrame(),
		})

		m103Mkt := tui.NewModel(eng214, tui.Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
		m103Mkt.CloseModal("launch_fork")
		m103Mkt.ActiveTab = tui.TabMarkets
		m103Mkt.MarketCursor = 0
		m103Mkt.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		shots = append(shots, shotSpec{
			Name:   "101d_v103_markets_footer_en_120x36",
			Title:  "birthseed — 101d v1.0.3 Pro Markets Selected Asset Footer [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m103Mkt.RenderFrame(),
		})

		// 100h: End of Life & Succession Screen (2 shots).
		act214.Alive = false
		pc214.DeathCauseKey = modern.DeathCauseCardiovascular
		_ = kernel.SetComponent(act214, eng214.Components, modern.CompPerson, pc214)
		m214.OpenModal("end_screen")
		m214.EndHeirCursor = 0
		add100x30("h_v0214_end_screen", "v0.21.4 End Screen")
		m214.CloseModal("end_screen")
	}

	// 101e: 2-Column 186-Country Launch Explorer (RU 120x36).
	if eng103Launch, err103 := sim.NewModernEngine(10300, kernel.CadenceMonthly); err103 == nil {
		m103L := tui.NewModel(eng103Launch, tui.Options{
			Lang: "ru", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 10300,
		})
		m103L.LaunchMode = modern.LaunchModeCustomBirth
		m103L.LaunchSearchQuery = "токио"
		shots = append(shots, shotSpec{
			Name:   "101e_v103_launch_explorer_ru_120x36",
			Title:  "birthseed — 101e v1.0.3 2-Col Launch Explorer [ru 120x36]",
			Lang:   "ru",
			Width:  120,
			Height: 36,
			Frame:  m103L.RenderFrame(),
		})
	}

	// 101f: 80x24 ActionsHub with dedicated Block Reason strip & intact footer hints.
	if eng103Hub, errHub := sim.NewPlayableModernEngine(10301, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 24, CountryISO3: "USA", CityDefID: "modern:city:austin",
		StartingCashUSD: 0, StartingEducation: 20,
	}); errHub == nil {
		eng103Hub.State.PendingInterrupts = nil
		m103H := tui.NewModel(eng103Hub, tui.Options{
			Lang: "en", ForceColorUnicode: true, Width: 80, Height: 24,
		})
		m103H.CloseModal("launch_fork")
		m103H.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		m103H.OpenActionsHub()
		m103H.HubNotice = "Insufficient liquid cash or prerequisite credential for selected action"
		shots = append(shots, shotSpec{
			Name:   "101f_v103_actions_hub_blocked_en_80x24",
			Title:  "birthseed — 101f v1.0.3 ActionsHub Block Strip [en 80x24]",
			Lang:   "en",
			Width:  80,
			Height: 24,
			Frame:  m103H.RenderFrame(),
		})
	}

	// 102a-102f: v1.0.4 Showcase Shots (V101 QoL, V102 [W] Inspector + Stitch f_w, V10X Hooks & Custom Birth).
	if eng104, err104 := sim.NewPlayableModernEngine(10400, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 100_000_000, StartingEducation: 88,
		BiologicalSex: modern.BioSexFemale, GenderIdentity: modern.GenderWoman, RomanticOrientation: modern.OrientHetero,
	}); err104 == nil {
		eng104.State.PendingInterrupts = nil
		for i := 0; i < 6; i++ {
			_, _ = eng104.Advance(1)
			eng104.State.PendingInterrupts = nil
		}
		ws104 := eng104.State
		act104 := ws104.Entities.Get(ws104.ActiveActorID)
		pc104, _, _ := kernel.GetComponent[modern.PersonComponent](act104, eng104.Components, modern.CompPerson)
		pc104.BandwidthUsed = pc104.BandwidthCap + 4
		_ = kernel.SetComponent(act104, eng104.Components, modern.CompPerson, pc104)
		act104.BaseStats["core:stat:stress"] = 66
		act104.BaseStats["core:stat:health"] = 78

		deadKin := ws104.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, Alive: false,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
				"en": kernel.StrParam("Arthur Hale"), "ru": kernel.StrParam("Артур Хейл"),
			}),
		})
		_ = kernel.SetComponent(deadKin, eng104.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN: "Arthur Hale", FullNameRU: "Артур Хейл", AgeYears: 79,
			BirthTick:     pc104.BirthTick - 45*12,
			BiologicalSex: modern.BioSexMale, GenderIdentity: modern.GenderMan,
			ResidenceCityID: pc104.ResidenceCityID, ResidenceCountryID: pc104.ResidenceCountryID,
			DeathCauseKey: modern.DeathCauseCardiovascular, DeathTick: max(ws104.Clock.Tick-2, 1),
		})
		ws104.Graph.Add(kernel.Relation{From: act104.ID, To: deadKin.ID, Kind: kernel.RelGrandparent, Strength: 75, CreatedAt: 1})

		var eqID104 kernel.EntityID
		if mk104 := eng104.QueryMarkets("en", 0, 25); len(mk104.Equities) > 0 {
			eqID104 = mk104.Equities[0].MarketID
			rawBuy, _ := sim.MarshalPayload(sim.BuyAssetPayload{MarketID: eqID104, Qty: 15})
			_, _ = eng104.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyAsset, Payload: rawBuy})
		}
		rawMon, _ := sim.MarshalPayload(sim.BuyItemPayload{ItemDefID: "home_medical_monitor"})
		_, _ = eng104.Apply(kernel.CommandEnvelope{Type: sim.CmdBuyItem, Payload: rawMon})
		rawBiz, _ := sim.MarshalPayload(sim.StartBusinessPayload{SectorID: "tech", SeedCapital: 2_000_000, HireManager: false})
		_, _ = eng104.Apply(kernel.CommandEnvelope{Type: sim.CmdStartBusiness, Payload: rawBiz})

		for i := 0; i < 28; i++ {
			ws104.Chronicle = append(ws104.Chronicle, kernel.ChronicleEntry{
				Tick:     max(ws104.Clock.Tick-kernel.Tick(i), 1),
				Seq:      ws104.NextChronicleSeq(),
				ActorID:  act104.ID,
				Category: "finance",
				Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
					"en": kernel.StrParam(fmt.Sprintf("Portfolio dividend settlement batch #%d settled cleanly.", 28-i)),
					"ru": kernel.StrParam(fmt.Sprintf("Зачислена квартальная дивидендная выплата №%d.", 28-i)),
				}),
			})
		}

		// 102a: Vital & Status Causality Inspector ([W]) EN & RU (120x36).
		m104 := tui.NewModel(eng104, tui.Options{Lang: "en", ForceColorUnicode: true, ProMarketsMode: true, Width: 120, Height: 36})
		m104.CloseModal("launch_fork")
		m104.LastDelta = tui.TurnDelta{HasData: true, HealthDiff: -2.0, StressDiff: 5.5, NetWorthDiff: 120_000}
		m104.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
		m104.OpenStatusModal(0)
		shots = append(shots, shotSpec{
			Name:   "102a_v104_status_inspector_en_120x36",
			Title:  "birthseed — 102a v1.0.4 Vital & Status Causality Inspector [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
		m104.Lang = "ru"
		m104.StatusModalTab = 2 // Stress & Equilibrium (55/78/95 breakdown)
		shots = append(shots, shotSpec{
			Name:   "102a_v104_status_inspector_ru_120x36",
			Title:  "birthseed — 102a v1.0.4 Инспектор стресса и равновесия [ru 120x36]",
			Lang:   "ru",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
		m104.CloseModal("status_inspector")

		// 102b: Portfolio Liquidation [S] (EN) & Auto-Invest Config [A] (RU).
		m104.Lang = "en"
		m104.ActiveTab = tui.TabMarkets
		m104.OpenLiquidationModal(eqID104)
		shots = append(shots, shotSpec{
			Name:   "102b_v104_liquidation_en_120x36",
			Title:  "birthseed — 102b v1.0.4 Share Liquidation Modal [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
		m104.CloseModal("liquidation")

		m104.Lang = "ru"
		m104.OpenAutoInvestModal()
		shots = append(shots, shotSpec{
			Name:   "102b_v104_autoinvest_ru_120x36",
			Title:  "birthseed — 102b v1.0.4 Настройка автоинвестирования [ru 120x36]",
			Lang:   "ru",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
		m104.CloseModal("autoinvest")

		// 102c: Direct 5-Tier Lifestyle Modal (EN).
		m104.Lang = "en"
		m104.ActiveTab = tui.TabDesk
		m104.OpenLifestyleModal()
		m104.LifestyleCursor = 3
		shots = append(shots, shotSpec{
			Name:   "102c_v104_lifestyle_modal_en_120x36",
			Title:  "birthseed — 102c v1.0.4 Direct 5-Tier Lifestyle Selector [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
		m104.CloseModal("lifestyle")

		// 102d: Memorial Cause of Death + Inspector Drawer (RU).
		m104.Lang = "ru"
		m104.ActiveTab = tui.TabSocial
		soc104 := m104.Engine.QuerySocial("ru")
		m104.SocialCursor = max(len(soc104.Contacts)+len(soc104.Peers), 0)
		m104.ShowDrawer = true
		shots = append(shots, shotSpec{
			Name:   "102d_v104_drawer_memorial_ru_120x36",
			Title:  "birthseed — 102d v1.0.4 Память: причина смерти и Инспектор [ru 120x36]",
			Lang:   "ru",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})

		// 102e: Life Desk Chronicle Filter Strip, Pagination & HUD Deltas (EN).
		m104.Lang = "en"
		m104.ActiveTab = tui.TabDesk
		m104.ShowDrawer = true
		m104.ChronicleCategory = "finance"
		m104.ChroniclePageOffset = 0
		shots = append(shots, shotSpec{
			Name:   "102e_v104_chronicle_filter_en_120x36",
			Title:  "birthseed — 102e v1.0.4 Chronicle Filter, Pager & HUD Deltas [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m104.RenderFrame(),
		})
	}

	// 102f: Custom Birth Overrides Explorer (EN 120x36).
	if eng104L, err104L := sim.NewModernEngine(10401, kernel.CadenceMonthly); err104L == nil {
		m104L := tui.NewModel(eng104L, tui.Options{
			Lang: "en", ForceColorUnicode: true, Width: 120, Height: 36, StartOnFork: true, Seed: 10401,
		})
		m104L.LaunchMode = modern.LaunchModeCustomBirth
		m104L.LaunchSearchQuery = "berlin"
		m104L.Update(tea.KeyMsg{Type: tea.KeyCtrlE})
		m104L.Update(tea.KeyMsg{Type: tea.KeyCtrlY})
		m104L.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
		m104L.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		m104L.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
		shots = append(shots, shotSpec{
			Name:   "102f_v104_custom_birth_overrides_en_120x36",
			Title:  "birthseed — 102f v1.0.4 Custom Birth Heritage/Belief/Cash Overrides [en 120x36]",
			Lang:   "en",
			Width:  120,
			Height: 36,
			Frame:  m104L.RenderFrame(),
		})
	}

	return shots, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

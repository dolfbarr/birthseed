package politics_test

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/politics"
)

func TestV2200SpatialElectionsLeaderNPCsGovernanceDriftNoConfAndPostOffice(t *testing.T) {
	t.Parallel()

	// 1. CPARM (DEU): party hydration, real KindPerson leader NPCs, quarterly RoL/CPI drift, and wide-coalition no-confidence hazard.
	ws, reg, cID, cityID, trID, hhID, actorID := setupCivicWorld("DEU", "eur", 22010)
	bus := kernel.NewEventBus()
	sys := politics.New()
	sys.Subscribe(bus)

	actor := ws.Entities.Get(actorID)
	pc0, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc0.CivicOffice = &modern.CivicOfficeState{CountryID: cID, CountryISO3: "DEU", CityID: cityID, Currency: "eur"}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc0)

	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}
	ws.Clock.Tick = 3
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick 3: %v", err)
	}
	cEnt := ws.Entities.Get(cID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	if len(cc.Parties) < 5 {
		t.Fatalf("expected >= 5 CPARM parties hydrated for DEU, got %d", len(cc.Parties))
	}
	for _, p := range cc.Parties {
		if p.LeaderID == 0 {
			t.Fatalf("expected real KindPerson LeaderID populated for party %s", p.ID)
		}
		lEnt := ws.Entities.Get(p.LeaderID)
		if lEnt == nil || lEnt.Kind != kernel.KindPerson || !lEnt.Alive {
			t.Fatalf("invalid leader entity %d for party %s", p.LeaderID, p.ID)
		}
	}

	// Expose secret on active official -> increments RecentScandalCount -> drags CPI on quarterly tick.
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pc.CivicOffice = &modern.CivicOfficeState{
		CountryID: cID, CountryISO3: "DEU", CityID: cityID, Currency: "eur",
		Track: modern.CivicModeElectoral, Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
		TitleKey: "modern.civic.title.prime_minister", ApprovalRating: 60, TermEndTick: 96,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)

	bus.Emit(kernel.Event{
		Type:    modern.EventSecretExposed,
		Payload: modern.SecretExposedPayload{SubjectID: actorID, Severity: 50},
	})
	_ = bus.Drain(ctx)
	ccPostSec, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	if ccPostSec.RecentScandalCount < 1 {
		t.Fatalf("expected RecentScandalCount >= 1 after EventSecretExposed, got %d", ccPostSec.RecentScandalCount)
	}

	// Trigger high coalition diameter -> observe no-confidence collapse & interrupt over ticks.
	ccPostSec.CoalitionDiameter = 1.65
	ccPostSec.NextElectionTick = 200
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, ccPostSec)
	sawNoConf := false
	for tk := kernel.Tick(4); tk <= 80; tk++ {
		ws.Clock.Tick = tk
		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick %d: %v", tk, err)
		}
		if modern.HasPendingInterruptStorylet(ws, modern.StoryletVoteOfNoConfidence) {
			sawNoConf = true
			break
		}
	}
	if !sawNoConf {
		t.Fatal("expected wide coalition diameter D(C)=1.65 to trigger Vote of No Confidence in CPARM")
	}

	// 2. Constitutional Impeachment & Voter Recall interrupts decoupled from criminal illicit funds.
	ws.PendingInterrupts = nil
	ws.StoryletCooldowns = map[string]kernel.Tick{}
	pcImp, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcImp.CivicOffice.Rung = 5
	pcImp.CivicOffice.OfficeRole = modern.OfficeRoleHeadOfGov
	pcImp.CivicOffice.ApprovalRating = 20
	pcImp.CivicOffice.ScandalHeat = 48
	pcImp.CivicOffice.IllicitFundsTaken = 0
	pcImp.CivicOffice.ConstitutionalOverreach = 3
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcImp)
	ws.Clock.Tick = 90
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("impeachment tick: %v", err)
	}
	if !modern.HasPendingInterruptStorylet(ws, modern.StoryletConstitutionalImpeachment) {
		t.Fatal("expected formal StoryletConstitutionalImpeachment queued when overreach/low-approval triggers")
	}

	// 3. J4 Post-Presidency monthly ex-leader pension + memoir royalty SFC transfers & currency redenomination scaling.
	_ = ws.Ledger.Mint(ws.Clock.Tick, trID, "eur", 10_000_000, "test:pension_pool")
	_ = ws.Ledger.Mint(ws.Clock.Tick, hhID, "eur", 10_000_000, "test:royalty_pool")
	ws.PendingInterrupts = nil
	pcPost, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcPost.CivicOffice.Rung = 0
	pcPost.CivicOffice.OfficeRole = ""
	pcPost.CivicOffice.PostOffice = &modern.PostOfficeState{
		Eligible: true, PeakOfficeRole: modern.OfficeRoleHeadOfGov,
		PensionActive: true, MonthlyPensionLocal: 500_000,
		SecurityDetailActive: true, MemoirPublished: true,
		MemoirMonthlyRoyalty: 200_000, MemoirRemainingMonths: 12,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcPost)

	balBefore := ws.Ledger.Balance(actorID, "eur")
	ws.Clock.Tick = 95
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("post-office tick: %v", err)
	}
	if ws.Ledger.Balance(actorID, "eur") <= balBefore {
		t.Fatal("expected ex-leader pension + memoir royalty credited to actor")
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after post-office payouts: %v", err)
	}

	// Redenominate EUR by factor 10 -> rescales MonthlyPensionLocal & MemoirMonthlyRoyalty cleanly.
	bus.Emit(kernel.Event{
		Type:    modern.EventCurrencyRedenominated,
		Payload: modern.CurrencyRedenominatedPayload{Currency: "eur", Factor: 10},
	})
	_ = bus.Drain(ctx)
	pcRed, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	if pcRed.CivicOffice.PostOffice.MonthlyPensionLocal != 50_000 || pcRed.CivicOffice.PostOffice.MemoirMonthlyRoyalty != 20_000 {
		t.Fatalf("expected redenominated post-office streams (50k/20k), got %+v", pcRed.CivicOffice.PostOffice)
	}
}

func TestV320ResolveNPCExecutiveBillCoverage(t *testing.T) {
	t.Parallel()

	ws, reg, cID, cityID, _, _, actorID := setupCivicWorld("DEU", "eur", 32099)
	bus := kernel.NewEventBus()
	sys := politics.New()
	sys.Subscribe(bus)
	ctx := &kernel.TickContext{State: ws, Components: reg, Bus: bus}

	// Hydrate parties first.
	ws.Clock.Tick = 1
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("hydrate tick: %v", err)
	}

	cEnt := ws.Entities.Get(cID)
	actor := ws.Entities.Get(actorID)

	// 1. Player IS Head of Government -> NPC executive must NOT auto-sign/veto.
	pcExec, _, _ := kernel.GetComponent[modern.PersonComponent](actor, reg, modern.CompPerson)
	pcExec.CivicOffice = &modern.CivicOfficeState{
		CountryID: cID, CountryISO3: "DEU", CityID: cityID, Currency: "eur",
		Rung: 5, OfficeRole: modern.OfficeRoleHeadOfGov,
	}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcExec)

	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	rulingPartyID := cc.Parties[0].ID
	cc.Parties[0].IsRuling = true
	cc.ActiveBill = &modern.LegislativeBillState{
		ID:             "bill_player_exec",
		PolicyID:       "education_investment",
		Stage:          modern.BillStageExecutiveDesk,
		SponsorID:      actorID,
		SponsorPartyID: rulingPartyID,
		SupportBps:     8500,
		LastActionTick: 2,
	}
	_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, cc)

	ws.Clock.Tick = 2
	if err := sys.Tick(ctx); err != nil {
		t.Fatalf("tick player exec: %v", err)
	}
	ccAfter, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
	if ccAfter.ActiveBill == nil || ccAfter.ActiveBill.Stage != modern.BillStageExecutiveDesk {
		t.Fatalf("expected bill to remain on ExecutiveDesk when player is Head of Government, got %+v", ccAfter.ActiveBill)
	}

	// 2. Demote player out of Head of Government -> exercise BOTH NPC sign (aligned sponsor with city & fallback city) and NPC veto (unaligned low support).
	pcExec.CivicOffice.Rung = 2
	pcExec.CivicOffice.OfficeRole = modern.OfficeRoleLegislator
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pcExec)

	var signedWithSponsor, signedNoSponsor, vetoed bool
	for step := 0; step < 30 && (!signedWithSponsor || !signedNoSponsor || !vetoed); step++ {
		ccLoop, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
		tickNow := kernel.Tick(10 + step)
		ws.Clock.Tick = tickNow

		switch step % 3 {
		case 0:
			// Aligned ruling sponsor with real SponsorID + city -> high sign odds
			ccLoop.ActiveBill = &modern.LegislativeBillState{
				ID:             "bill_sign_sponsor_" + string(rune('a'+step%26)),
				PolicyID:       "education_investment",
				Stage:          modern.BillStageExecutiveDesk,
				SponsorID:      actorID,
				SponsorPartyID: rulingPartyID,
				SupportBps:     9000,
				LastActionTick: tickNow,
			}
		case 1:
			// Aligned ruling sponsor with SponsorID == 0 -> exercises fallback city lookup
			ccLoop.ActiveBill = &modern.LegislativeBillState{
				ID:             "bill_sign_nosponsor_" + string(rune('a'+step%26)),
				PolicyID:       "healthcare_reform",
				Stage:          modern.BillStageExecutiveDesk,
				SponsorID:      0,
				SponsorPartyID: rulingPartyID,
				SupportBps:     9000,
				LastActionTick: tickNow,
			}
		default:
			// Unaligned opposition sponsor with low support -> exercises NPC veto path
			ccLoop.ActiveBill = &modern.LegislativeBillState{
				ID:             "bill_veto_" + string(rune('a'+step%26)),
				PolicyID:       "tax_cut",
				Stage:          modern.BillStageExecutiveDesk,
				SponsorID:      actorID,
				SponsorPartyID: "opposition_party_unaligned",
				SupportBps:     1500,
				LastActionTick: tickNow,
			}
		}
		_ = kernel.SetComponent(cEnt, reg, modern.CompCountry, ccLoop)

		if err := sys.Tick(ctx); err != nil {
			t.Fatalf("tick step %d: %v", step, err)
		}
		ccDone, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry)
		if ccDone.ActiveBill == nil {
			t.Fatalf("step %d: ActiveBill unexpectedly nil", step)
		}
		if ccDone.ActiveBill.Stage == modern.BillStagePassed {
			switch step % 3 {
			case 0:
				signedWithSponsor = true
			case 1:
				signedNoSponsor = true
			}
		} else if ccDone.ActiveBill.Stage == modern.BillStageVetoed && ccDone.ActiveBill.VetoedByExec {
			vetoed = true
		}
	}
	if !signedWithSponsor || !signedNoSponsor || !vetoed {
		t.Fatalf("expected all NPC executive bill branches covered: signedWithSponsor=%v signedNoSponsor=%v vetoed=%v",
			signedWithSponsor, signedNoSponsor, vetoed)
	}
}

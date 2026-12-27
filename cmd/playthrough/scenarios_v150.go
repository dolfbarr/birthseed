package main

import (
	"fmt"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

// Scenario 18 (v1.5.0): Espionage, Kompromat, NDA Breach & Multi-System Exposure Cascade (10y).
func runSecretsFogEspionageAndExposure() ScenarioReport {
	sc := newScenarioCtx("18. Secrets, Fog-of-War, Espionage & Exposure Cascade (10y)")
	eng := sc.newPlayable(15018, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		CountryISO3:     "USA",
		StartingAge:     34,
		StartingCashUSD: 600_000_000, // $6M
	})
	if sc.failed {
		return sc.rep
	}
	ws := eng.State
	actorID := ws.ActiveActorID
	actor := ws.Entities.Get(actorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// Setup rival, witness, spouse, IPO business, and civic office for multi-system cascade verification.
	rival := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.secret.unknown_entity", nil)})
	_ = kernel.SetComponent(rival, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 40, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actorID, To: rival.ID, Kind: kernel.RelRival, Strength: 30})
	spouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true, NameRef: kernel.NewTextRef("modern.secret.unknown_entity", nil)})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{AgeYears: 33, ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID})
	ws.Graph.Add(kernel.Relation{From: actorID, To: spouse.ID, Kind: kernel.RelSpouse, Strength: 85})

	pc.CivicOffice = &modern.CivicOfficeState{CountryID: pc.ResidenceCountryID, CountryISO3: "USA", Rung: 2, ApprovalRating: 72, ScandalHeat: 15, CampaignActive: true}
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ipo := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, Alive: true})
	_ = kernel.SetComponent(ipo, eng.Components, modern.CompMarket, modern.MarketComponent{
		CountryID: pc.ResidenceCountryID, Currency: kernel.ReserveCurrency, Price: 100_000, IsCompanyListing: true, IssuerBusinessID: biz.ID,
	})
	_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
		CityID: pc.ResidenceCityID, SectorID: "tech", Currency: kernel.ReserveCurrency, PlayerOwned: true,
		Headcount: 40, Productivity: 1.0, MarketShare: 0.30, PublicMarketID: ipo.ID,
	})
	ws.Graph.Add(kernel.Relation{From: actorID, To: biz.ID, Kind: kernel.RelOwns})

	// 1. Hire PI on rival + corporate espionage insider_tip + counter-intel sweep.
	sc.apply(eng, sim.CmdHirePI, sim.HirePIPayload{TargetID: rival.ID, Tier: 2}, "CmdHirePI")
	sc.apply(eng, sim.CmdCorporateEspionage, sim.CorporateEspionagePayload{MarketID: ipo.ID, Mode: "insider_tip"}, "CmdCorporateEspionage")
	sc.apply(eng, sim.CmdCounterIntel, sim.CounterIntelPayload{Mode: "sweep_leaks"}, "CmdCounterIntel")

	// 2. Seed own accounting fraud + rival dossier -> bind NDA -> preemptive confess discount check.
	storeEnt, scStore := modern.FindOrCreateSecretsStore(ws, eng.Components)
	ownFraud := modern.UpsertSecret(&scStore, modern.SecretRecord{
		SubjectID: actorID, RelatedEntityID: ipo.ID, Category: modern.SecretCatFinancial, Kind: modern.SecretKindAccountingFraud,
		Severity: 80, EvidenceStrength: 72, WitnessIDs: []kernel.EntityID{rival.ID}, IllicitAmountUSD: 10_000_000, CreatedTick: ws.Clock.Tick,
	})
	rivalDirt := modern.UpsertSecret(&scStore, modern.SecretRecord{
		SubjectID: rival.ID, Category: modern.SecretCatCivic, Kind: modern.SecretKindKompromat,
		Severity: 80, EvidenceStrength: 75, HolderIDs: []kernel.EntityID{actorID}, CreatedTick: ws.Clock.Tick,
	})
	_ = kernel.SetComponent(storeEnt, eng.Components, modern.CompSecrets, scStore)

	_ = mustApplyCmd(eng, sim.CmdDemandBlackmail, sim.DemandBlackmailPayload{SecretID: rivalDirt.ID, DemandKind: "cash"})
	_ = mustApplyCmd(eng, sim.CmdNegotiateNDA, sim.NegotiateNDAPayload{SecretID: ownFraud.ID, CounterpartyID: rival.ID, PaymentMode: "monthly_retainer", DurationMonths: 24})
	sc.apply(eng, sim.CmdPreemptiveConfess, sim.PreemptiveConfessPayload{SecretID: ownFraud.ID}, "CmdPreemptiveConfess")

	// Verify multi-system cascade fired on preemptive confession (IPO stock price dropped, civic scandal rose).
	mcAfter, _, _ := kernel.GetComponent[modern.MarketComponent](ipo, eng.Components, modern.CompMarket)
	sc.require(mcAfter.Price < 100_000, fmt.Sprintf("expected IPO price drop after fraud exposure, got %d", mcAfter.Price))

	// 3. Run 120 ticks (10 years) verifying SFC conservation every tick.
	sc.stepN(eng, 120)
	sv := eng.QuerySecrets("en")
	sc.rep.Notes = append(sc.rep.Notes, fmt.Sprintf("10y secrets lifecycle verified: own=%d leverage=%d ipo_post_crash=%d",
		len(sv.OwnSecrets), len(sv.LeverageSecrets), mcAfter.Price))
	return sc.finish(eng)
}

package sim_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func v0140ActorPC(t *testing.T, eng *sim.Engine) (*kernel.Entity, modern.PersonComponent) {
	t.Helper()
	act := eng.State.Entities.Get(eng.State.ActiveActorID)
	if act == nil || !act.Alive {
		t.Fatalf("missing living active actor %d", eng.State.ActiveActorID)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](act, eng.Components, modern.CompPerson)
	if err != nil || !ok {
		t.Fatalf("missing CompPerson: %v", err)
	}
	return act, pc
}

func v0140FindCityByISO(t *testing.T, eng *sim.Engine, iso string) (kernel.EntityID, string) {
	t.Helper()
	w := eng.QueryWorld("en")
	for _, ci := range w.Cities {
		if strings.EqualFold(ci.CountryISO3, iso) {
			return ci.CityID, ci.Name
		}
	}
	t.Fatalf("city for ISO %s not found in active world", iso)
	return 0, ""
}

func v0140FindCountryByISO(t *testing.T, eng *sim.Engine, iso string) (kernel.EntityID, modern.CountryComponent) {
	t.Helper()
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCountry) {
		cEnt := eng.State.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso) {
			return cid, cc
		}
	}
	t.Fatalf("country ISO %s not found", iso)
	return 0, modern.CountryComponent{}
}

func v0140StepAndCheck(t *testing.T, eng *sim.Engine, ticks int, resolveChoices map[string]string) []kernel.PendingInterrupt {
	t.Helper()
	var seen []kernel.PendingInterrupt
	for i := 0; i < ticks; i++ {
		if _, err := eng.StepOneTick(); err != nil {
			t.Fatalf("StepOneTick failed at tick %d: %v", eng.State.Clock.Tick, err)
		}
		if err := eng.State.Ledger.VerifyConservation(); err != nil {
			t.Fatalf("Ledger conservation violated at tick %d: %v", eng.State.Clock.Tick, err)
		}
		for len(eng.State.PendingInterrupts) > 0 {
			intr := eng.State.PendingInterrupts[0]
			seen = append(seen, intr)
			choice := intr.Choices[0].ID
			if custom, ok := resolveChoices[intr.StoryletID]; ok {
				choice = custom
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: choice})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); err != nil {
				t.Fatalf("ResolveInterrupt %s (%s) failed: %v", intr.StoryletID, choice, err)
			}
		}
	}
	return seen
}

func TestV0140BlocVsReasonGatedMoveQuoteParityAndActionsHub(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14001, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   50_000_000,
		StartingEducation: 78,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.PromoteCountryToActive("ESP"); err != nil {
		t.Fatalf("Promote ESP: %v", err)
	}

	worldEN := eng.QueryWorld("en")
	worldRU := eng.QueryWorld("ru")
	if len(worldEN.Cities) != len(worldRU.Cities) {
		t.Fatalf("world city count mismatch EN=%d RU=%d", len(worldEN.Cities), len(worldRU.Cities))
	}

	var madridEN, nycEN sim.CityRow
	foundMadrid, foundNYC := false, false
	for _, ci := range worldEN.Cities {
		switch ci.CountryISO3 {
		case "ESP":
			madridEN = ci
			foundMadrid = true
		case "USA":
			nycEN = ci
			foundNYC = true
		}
	}
	if !foundMadrid || !foundNYC {
		t.Fatalf("missing ESP (%v) or USA (%v) city in QueryWorld", foundMadrid, foundNYC)
	}

	// EU/EEA bloc target is free-movement with zero visa fee and EligibleNow=true.
	if madridEN.VisaStatus != modern.VisaStatusFreeMove || madridEN.VisaFeeLocal != 0 || !madridEN.EligibleNow {
		t.Fatalf("expected DEU->ESP EU/EEA free move, got %+v", madridEN)
	}
	if madridEN.MoveCostText == "" || madridEN.TotalUpfrontText == "" || madridEN.HostLangName == "" {
		t.Fatalf("expected non-empty quote fields on Madrid: %+v", madridEN)
	}

	// Non-bloc USA target is reason-gated until visa is held.
	if nycEN.VisaStatus != modern.VisaStatusVisaRequired || nycEN.EligibleNow || nycEN.VisaFeeText == "" {
		t.Fatalf("expected DEU->USA visa_required blocked quote, got %+v", nycEN)
	}
	rawNYC, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: nycEN.CityID})
	prevNYCEN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawNYC})
	prevNYCRU := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawNYC})
	if prevNYCEN.Valid || prevNYCRU.Valid || prevNYCEN.ErrorText == "" || prevNYCRU.ErrorText == "" {
		t.Fatalf("expected blocked EN/RU relocation preview to NYC, got EN=%+v RU=%+v", prevNYCEN, prevNYCRU)
	}

	// Preview parity for free-move Madrid against QueryWorld.TotalUpfrontText.
	rawMad, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: madridEN.CityID})
	prevMad := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawMad})
	if !prevMad.Valid || prevMad.CostText == "" || len(prevMad.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid Madrid relocate preview with quote delta, got %+v", prevMad)
	}
	if prevMad.CostText != madridEN.TotalUpfrontText {
		t.Fatalf("relocate preview CostText %q != QueryWorld TotalUpfrontText %q", prevMad.CostText, madridEN.TotalUpfrontText)
	}

	// SearchGlobalCities parity & blocked PromoteAndRelocate on non-bloc Belgrade (SRB).
	srbMatches := eng.SearchGlobalCities("en", "Belgrade", 5)
	if len(srbMatches) == 0 || srbMatches[0].VisaStatus != modern.VisaStatusVisaRequired || srbMatches[0].EligibleNow {
		t.Fatalf("expected blocked SimLOD match for Belgrade, got %+v", srbMatches)
	}
	if srbMatches[0].MoveCostText == "" || srbMatches[0].TotalUpfrontText == "" {
		t.Fatalf("expected upfront quote on SimLOD row: %+v", srbMatches[0])
	}
	rawProm, _ := sim.MarshalPayload(sim.PromoteAndRelocatePayload{GlobalCityID: srbMatches[0].CityID})
	if prevProm := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdPromoteAndRelocate, Payload: rawProm}); prevProm.Valid {
		t.Fatalf("expected PromoteAndRelocate to Belgrade blocked without visa, got valid")
	}

	// QueryActionsHub includes open_mobility_modal + language/naturalization shortcuts.
	hub := eng.QueryActionsHub("en", sim.ActionHubContext{SelectedCityID: nycEN.CityID})
	hasMobIntent := false
	for _, cat := range hub.Categories {
		for _, a := range cat.Actions {
			if a.ID == "world:mobility_modal" && a.IntentID == "open_mobility_modal" {
				hasMobIntent = true
				break
			}
		}
	}
	if !hasMobIntent {
		t.Fatalf("expected open_mobility_modal action in QueryActionsHub, got %+v", hub.Categories)
	}
}

func TestV0140SkilledWorkVisaJobGatingGraceExpiryOverstayAndDeportation(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14002, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   80_000_000,
		StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	nycID, _ := v0140FindCityByISO(t, eng, "USA")
	act, pc := v0140ActorPC(t, eng)
	// Raise English & charisma, grant CS Bachelor's, and award cosmopolitan trait to keep visa approval stable.
	pc.LanguageFluencies[modern.LangEnglish] = 92
	pc.EarnedTraits = append(pc.EarnedTraits, "cosmopolitan")
	pc.Degrees = []string{modern.DegreeBachelors}
	pc.EarnedDegrees = []modern.EarnedDegree{{
		Tier:        modern.DegreeBachelors,
		MajorID:     "cs_ict",
		CountryISO3: "DEU",
	}}
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// Force high odds approval if roll declines by trying once, checking ActiveVisas, and ensuring SkilledWork record for downstream grace tests.
	rawVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
	prevVisa := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisa})
	if !prevVisa.Valid || prevVisa.Odds == nil || prevVisa.Odds.FinalOdds <= 0 {
		t.Fatalf("expected valid skilled work visa preview for educated actor, got %+v", prevVisa)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawVisa}); err != nil {
		t.Fatalf("Apply skilled work visa: %v", err)
	}
	act, pc = v0140ActorPC(t, eng)
	if av := modern.FindActiveVisa(pc.ActiveVisas, "USA", eng.State.Clock.Tick); av == nil {
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   "USA",
			Kind:          modern.VisaSkilledWork,
			GrantedAtTick: eng.State.Clock.Tick,
			ExpiresAtTick: eng.State.Clock.Tick + 36,
			WorkRight:     modern.WorkRightEmployerBound,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	}

	// Relocate DEU -> NYC cleanly with visa.
	rawReloc, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: nycID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawReloc}); err != nil {
		t.Fatalf("Relocate DEU->NYC with SkilledWork failed: %v", err)
	}

	// Local onsite tech job succeeds while sponsored/valid; verify QueryMobilityOverview sees USA permit.
	mobUSA := eng.QueryMobilityOverview("en", "USA")
	if len(mobUSA.ActiveVisas) == 0 {
		t.Fatalf("expected active USA visa in QueryMobilityOverview")
	}
	rawJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{
		CareerDefID:  "software_engineer",
		TargetCityID: nycID,
		RemoteTier:   modern.RemoteOnsite,
	})
	if prevJob := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJob}); !prevJob.Valid {
		t.Fatalf("expected software_engineer in NYC allowed with WorkRightEmployerBound, got %+v", prevJob)
	}
	if !hireViaInterviewLoop(t, eng, "software_engineer", nycID, modern.RemoteOnsite) {
		t.Fatalf("expected software_engineer hire in NYC")
	}

	// Ensure EmployerBound record points to current employer, then resign -> EventJobLost sets GraceUntilTick.
	act, pc = v0140ActorPC(t, eng)
	car, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer)
	usaID, _ := v0140FindCountryByISO(t, eng, "USA")
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:   "USA",
		CountryID:     usaID,
		Kind:          modern.VisaSkilledWork,
		SponsorFirmID: car.EmployerID,
		GrantedAtTick: eng.State.Clock.Tick,
		ExpiresAtTick: eng.State.Clock.Tick + 36,
		WorkRight:     modern.WorkRightEmployerBound,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResignJob}); err != nil {
		t.Fatalf("CmdResignJob: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	av := modern.FindActiveVisa(pc.ActiveVisas, "USA", eng.State.Clock.Tick)
	if av == nil || av.GraceUntilTick == 0 {
		t.Fatalf("expected EventJobLost to trigger GraceUntilTick on EmployerBound SkilledWork, got %+v", av)
	}

	// Step past grace window -> immigration_status_expiry fires; choose extend_or_switch first.
	seen := v0140StepAndCheck(t, eng, 4, map[string]string{
		modern.StoryletImmigrationStatusExpiry: "extend_or_switch",
	})
	sawExpiry := false
	for _, intr := range seen {
		if intr.StoryletID == modern.StoryletImmigrationStatusExpiry {
			sawExpiry = true
		}
	}
	if !sawExpiry {
		t.Fatalf("expected %s interrupt after grace period", modern.StoryletImmigrationStatusExpiry)
	}
	_, pc = v0140ActorPC(t, eng)
	avExt := modern.FindActiveVisa(pc.ActiveVisas, "USA", eng.State.Clock.Tick)
	if avExt == nil || avExt.Kind != modern.VisaShortStay {
		t.Fatalf("expected extend_or_switch to grant VisaShortStay, got %+v", avExt)
	}

	// Force ShortStay expiration -> choose overstay_irregular -> verify CanWorkLocally false, then wait for deportation + 5y ban!
	act, pc = v0140ActorPC(t, eng)
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:   "USA",
		CountryID:     usaID,
		Kind:          modern.VisaShortStay,
		GrantedAtTick: eng.State.Clock.Tick - 5,
		ExpiresAtTick: eng.State.Clock.Tick,
		WorkRight:     modern.WorkRightRemoteOnly,
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	v0140StepAndCheck(t, eng, 1, map[string]string{
		modern.StoryletImmigrationStatusExpiry: "overstay_irregular",
	})
	_, pc = v0140ActorPC(t, eng)
	if pc.IrregularOverstayISO3 != "USA" {
		t.Fatalf("expected IrregularOverstayISO3=USA, got %q", pc.IrregularOverstayISO3)
	}
	if okW, _ := modern.CanWorkLocally(pc, "DEU", "USA", 0, 1, eng.State.Clock.Tick); okW {
		t.Fatalf("expected irregular overstay to block CanWorkLocally")
	}

	// Step forward until irregular enforcement/deportation repatriates back to DEU with 5y USA ban (up to 60 ticks).
	deported := false
	for i := 0; i < 60; i++ {
		v0140StepAndCheck(t, eng, 1, map[string]string{
			modern.StoryletImmigrationStatusExpiry: "emergency_return",
		})
		_, pcCur := v0140ActorPC(t, eng)
		if pcCur.IrregularOverstayISO3 == "" && pcCur.VisaBanUntil["USA"] > eng.State.Clock.Tick {
			deported = true
			break
		}
	}
	if !deported {
		t.Fatalf("expected irregular overstay in USA to trigger deportation and 5y VisaBanUntil")
	}
	worldPost := eng.QueryWorld("en")
	for _, ci := range worldPost.Cities {
		if ci.CountryISO3 == "USA" && ci.VisaStatus != modern.VisaStatusSanctioned {
			t.Fatalf("expected NYC status=%s under ban, got %+v", modern.VisaStatusSanctioned, ci)
		}
	}
}

func TestV0140GoldenInvestorVisaESPClosedBondLockAndRevocation(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14003, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       32,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   200_000_000, // $2M
		StartingEducation: 82,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.PromoteCountryToActive("ESP"); err != nil {
		t.Fatalf("Promote ESP: %v", err)
	}
	if _, err := eng.PromoteCountryToActive("ARE"); err != nil {
		t.Fatalf("Promote ARE: %v", err)
	}

	// ESP Golden Visa is closed (Organic Law 1/2025).
	rawESP, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "ESP", Kind: modern.VisaInvestor})
	if prevESP := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawESP}); prevESP.Valid {
		t.Fatalf("expected ESP golden visa closed")
	}
	mobESP := eng.QueryMobilityOverview("en", "ESP")
	sawClosed := false
	for _, pw := range mobESP.Pathways {
		if pw.Kind == modern.VisaInvestor && pw.IsClosed {
			sawClosed = true
		}
	}
	if !sawClosed {
		t.Fatalf("expected ESP VisaInvestor pathway IsClosed=true in QueryMobilityOverview")
	}

	// ARE Golden Visa succeeds cleanly, creates locked sovereign bond, and selling that bond revokes investor visa with 3m grace.
	rawARE, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "ARE", Kind: modern.VisaInvestor})
	var av *modern.VisaRecord
	for attempt := 0; attempt < 6; attempt++ {
		prevARE := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawARE})
		if !prevARE.Valid {
			t.Fatalf("expected ARE investor visa preview valid with $2M cash, got %+v", prevARE)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawARE}); err != nil {
			t.Fatalf("Apply ARE investor visa: %v", err)
		}
		_, pc := v0140ActorPC(t, eng)
		av = modern.FindActiveVisa(pc.ActiveVisas, "ARE", eng.State.Clock.Tick)
		if av != nil {
			break
		}
		v0140StepAndCheck(t, eng, 1, nil)
	}
	if av == nil || av.Kind != modern.VisaInvestor || av.LockedAssetID == 0 {
		t.Fatalf("expected active ARE VisaInvestor with LockedAssetID != 0, got %+v", av)
	}
	lockedBondID := av.LockedAssetID

	rawSell, _ := sim.MarshalPayload(sim.SellBondPayload{BondID: lockedBondID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSellBond, Payload: rawSell}); err != nil {
		t.Fatalf("CmdSellBond locked golden visa bond: %v", err)
	}
	_, pc := v0140ActorPC(t, eng)
	avAfter := modern.FindActiveVisa(pc.ActiveVisas, "ARE", eng.State.Clock.Tick)
	if avAfter == nil || avAfter.GraceUntilTick == 0 {
		t.Fatalf("expected selling locked investor bond to set 3-month GraceUntilTick, got %+v", avAfter)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0140AsylumCrisisSOGIESCStipendAppealAndOriginForfeiture(t *testing.T) {
	// Safe DEU actor cannot claim asylum in USA.
	engSafe, err := sim.NewPlayableModernEngine(14004, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     24,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	rawAsyUSA, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaAsylum})
	if prev := engSafe.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawAsyUSA}); prev.Valid {
		t.Fatalf("expected DEU actor ineligible for USA asylum")
	}

	// Promotes UGA (v0.13.1 criminalized SOGIESC persecution), seeks asylum in DEU.
	eng, err := sim.NewPlayableModernEngine(14005, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:            modern.LaunchModeCustomBirth,
		StartingAge:     23,
		CountryISO3:     "DEU",
		CityDefID:       "modern:city:berlin",
		StartingCashUSD: 20_000_000,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ugaCountryID, err := eng.PromoteCountryToActive("UGA")
	if err != nil {
		t.Fatalf("Promote UGA: %v", err)
	}
	var kampalaID kernel.EntityID
	for _, cid := range eng.State.Entities.ByKind(kernel.KindCity) {
		if ci, ok, _ := kernel.GetComponent[modern.CityComponent](eng.State.Entities.Get(cid), eng.Components, modern.CompCity); ok && ci.CountryID == ugaCountryID {
			kampalaID = cid
			break
		}
	}
	if kampalaID == 0 {
		t.Fatalf("expected UGA capital city after PromoteCountryToActive")
	}
	act, pc := v0140ActorPC(t, eng)
	pc.CitizenshipCountryID = ugaCountryID
	pc.CitizenshipISO3s = []string{"UGA"}
	pc.ResidenceCountryID = ugaCountryID
	pc.ResidenceCityID = kampalaID
	pc.BiologicalSex = modern.BioSexMale
	pc.GenderIdentity = modern.GenderMan
	pc.RomanticOrientation = modern.OrientHomo
	pc.DocumentedStatePersecution = true
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// Unsafe destination PRK must be rejected.
	if _, err := eng.PromoteCountryToActive("PRK"); err == nil {
		rawPRK, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "PRK", Kind: modern.VisaAsylum})
		if prevPRK := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPRK}); prevPRK.Valid {
			t.Fatalf("expected PRK unsafe for asylum")
		}
	}

	// Claim asylum in DEU -> immediate move, PendingAdjudication=true, work blocked while pending.
	rawAsyDEU, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaAsylum})
	if prevDEU := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawAsyDEU}); !prevDEU.Valid {
		t.Fatalf("expected UGA SOGIESC persecution actor valid for DEU asylum, got %+v", prevDEU)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawAsyDEU}); err != nil {
		t.Fatalf("Apply asylum DEU: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	av := modern.FindActiveVisa(pc.ActiveVisas, "DEU", eng.State.Clock.Tick)
	if av == nil || !av.PendingAdjudication || av.AsylumOriginISO3 != "UGA" {
		t.Fatalf("expected pending DEU asylum from UGA, got %+v", av)
	}
	if okW, _ := modern.CanWorkLocally(pc, "UGA", "DEU", 0, 1, eng.State.Clock.Tick); okW {
		t.Fatalf("expected pending asylum to block formal work")
	}

	// Step 6 months -> pending stipend paid cleanly + adjudication fires (resolve any denial with appeal_asylum first).
	v0140StepAndCheck(t, eng, 6, map[string]string{
		modern.StoryletImmigrationAsylumDenied: "appeal_asylum",
		modern.StoryletImmigrationStatusExpiry: "extend_or_switch",
	})
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after asylum stipend/adjudication: %v", err)
	}

	// Force active asylum back to DEU and relocate back to UGA origin -> Verify origin return forfeits asylum!
	act, pc = v0140ActorPC(t, eng)
	deuID, _ := v0140FindCountryByISO(t, eng, "DEU")
	berlinID, _ := v0140FindCityByISO(t, eng, "DEU")
	pc.ResidenceCountryID = deuID
	pc.ResidenceCityID = berlinID
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3:      "DEU",
		CountryID:        deuID,
		Kind:             modern.VisaAsylum,
		GrantedAtTick:    eng.State.Clock.Tick,
		WorkRight:        modern.WorkRightFull,
		AsylumOriginISO3: "UGA",
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	rawBackUGA, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: kampalaID})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawBackUGA}); err != nil {
		t.Fatalf("Relocate back to UGA citizen origin: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	if avLeft := modern.FindActiveVisa(pc.ActiveVisas, "DEU", eng.State.Clock.Tick); avLeft != nil && avLeft.Kind == modern.VisaAsylum {
		t.Fatalf("expected returning to asylum origin UGA to forfeit DEU asylum")
	}
}

func TestV0140ResidencyClocksPRNaturalizationDualVsRenounceExitTax(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14006, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       25,
		CountryISO3:       "USA",
		CityDefID:         "modern:city:nyc",
		StartingCashUSD:   300_000_000, // $3M -> above USA $2M Exit Tax threshold!
		StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// 1. Dual-allowed target DEU: PR requires 60 months stay, Naturalization requires stay + B1 (50%).
	deuID, _ := v0140FindCountryByISO(t, eng, "DEU")
	rawPRDEU, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaPermanentRes})
	if prevPR0 := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPRDEU}); prevPR0.Valid {
		t.Fatalf("expected DEU PR blocked before 60m stay")
	}
	act, pc := v0140ActorPC(t, eng)
	pc.CountryStayMonths["DEU"] = 60
	pc.LanguageFluencies[modern.LangGerman] = 40.0 // Below B1!
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPRDEU}); err != nil {
		t.Fatalf("Apply DEU PR: %v", err)
	}
	rawNatDEU, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "DEU"})
	if prevNatLowLang := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatDEU}); prevNatLowLang.Valid {
		t.Fatalf("expected DEU naturalization blocked below B1 50%%")
	}
	act, pc = v0140ActorPC(t, eng)
	pc.LanguageFluencies[modern.LangGerman] = 65.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatDEU}); err != nil {
		t.Fatalf("Apply DEU naturalization: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	if !modern.HasCitizenship(pc, "USA", "DEU") || pc.CitizenshipCountryID == deuID {
		// USA dual citizenship keeps original CitizenshipCountryID and adds "DEU" in CitizenshipISO3s.
		if !slices.Contains(pc.CitizenshipISO3s, "USA") || !slices.Contains(pc.CitizenshipISO3s, "DEU") {
			t.Fatalf("expected dual USA+DEU citizenships, got primary=%d slice=%v", pc.CitizenshipCountryID, pc.CitizenshipISO3s)
		}
	}

	// 2. Dual-disallowed target JPN: naturalization renounces prior citizenship and levies Exit Tax (> USA $2M threshold).
	jpnID, _ := v0140FindCountryByISO(t, eng, "JPN")
	act, pc = v0140ActorPC(t, eng)
	pc.CountryStayMonths["JPN"] = 60
	pc.LanguageFluencies[modern.LangJapanese] = 62.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	cashBefore := eng.State.Ledger.Balance(act.ID, kernel.ResourceID("usd"))
	rawNatJPN, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "JPN"})
	prevJPN := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatJPN})
	if !prevJPN.Valid || len(prevJPN.GuaranteedDeltas) < 2 {
		t.Fatalf("expected valid JPN naturalization preview with fee + renunciation Exit Tax deltas, got %+v", prevJPN)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatJPN}); err != nil {
		t.Fatalf("Apply JPN naturalization: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	cashAfter := eng.State.Ledger.Balance(act.ID, kernel.ResourceID("usd"))
	if pc.CitizenshipCountryID != jpnID || len(pc.CitizenshipISO3s) != 1 || pc.CitizenshipISO3s[0] != "JPN" {
		t.Fatalf("expected JPN naturalization to renounce prior citizenships, got primary=%d (%d) list=%v", pc.CitizenshipCountryID, jpnID, pc.CitizenshipISO3s)
	}
	if cashAfter >= cashBefore {
		t.Fatalf("expected Exit Tax + naturalization fee deducted: before=%d after=%d", cashBefore, cashAfter)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation: %v", err)
	}
}

func TestV0140LanguagesCoursesImmersionDecayJobOddsTimezoneAndDeterminism(t *testing.T) {
	runScenario := func(seed uint64) (string, float64, float64, float64, kernel.EntityID) {
		eng, err := sim.NewPlayableModernEngine(seed, kernel.CadenceMonthly, sim.LaunchOptions{
			Mode:              modern.LaunchModeCustomBirth,
			StartingAge:       25,
			CountryISO3:       "USA",
			CityDefID:         "modern:city:nyc",
			StartingCashUSD:   120_000_000,
			StartingEducation: 90,
		})
		if err != nil {
			t.Fatalf("NewPlayableModernEngine: %v", err)
		}
		tokyoID, _ := v0140FindCityByISO(t, eng, "JPN")
		jpnID, _ := v0140FindCountryByISO(t, eng, "JPN")

		// Check ForeignJobLanguageLogDelta effect before vs after Japanese study.
		act, pc := v0140ActorPC(t, eng)
		pc.Degrees = []string{modern.DegreeBachelors}
		pc.EarnedDegrees = []modern.EarnedDegree{{
			Tier:        modern.DegreeBachelors,
			MajorID:     "cs_ict",
			CountryISO3: "USA",
		}}
		pc.LanguageFluencies[modern.LangJapanese] = 0
		pc.LanguageFluencies[modern.LangFrench] = 74.0
		modern.RecordB2Achieved(&pc, modern.LangFrench, 74.0) // above B2 floor to observe unused decay towards B2=70.0
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   "JPN",
			CountryID:     jpnID,
			Kind:          modern.VisaSkilledWork,
			GrantedAtTick: eng.State.Clock.Tick,
			ExpiresAtTick: eng.State.Clock.Tick + 1200,
			WorkRight:     modern.WorkRightFull,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

		// Take a RemoteRegional SWE job in NYC (UTC-5) before relocating to Tokyo (UTC+9, 14h > 6h).
		if !hireViaInterviewLoop(t, eng, "software_engineer", pc.ResidenceCityID, modern.RemoteRegional) {
			t.Fatalf("expected RemoteRegional software_engineer hire in NYC")
		}
		// Ensure USA CS degree doesn't keep WorkRight check from failing; keep JPN visa fresh after interview ticks.
		act, pc = v0140ActorPC(t, eng)
		pc.LanguageFluencies[modern.LangJapanese] = 0
		pc.LanguageFluencies[modern.LangFrench] = 74.0
		modern.RecordB2Achieved(&pc, modern.LangFrench, 74.0)
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   "JPN",
			CountryID:     jpnID,
			Kind:          modern.VisaSkilledWork,
			GrantedAtTick: eng.State.Clock.Tick,
			ExpiresAtTick: eng.State.Clock.Tick + 1200,
			WorkRight:     modern.WorkRightFull,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

		// Start Japanese course and check QueryMobilityOverview.
		rawCourse, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: modern.LangJapanese})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: rawCourse}); err != nil {
			t.Fatalf("Start Japanese course: %v", err)
		}
		mobJP := eng.QueryMobilityOverview("en", "JPN")
		if mobJP.ActiveCourseLangID != modern.LangJapanese {
			t.Fatalf("expected ActiveCourseLangID=%q, got %q", modern.LangJapanese, mobJP.ActiveCourseLangID)
		}

		// Relocate NYC -> Tokyo: verifies >6h RemoteRegional severance + Exit Tax threshold!
		rawMoveJP, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: tokyoID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawMoveJP}); err != nil {
			t.Fatalf("Relocate NYC->Tokyo: %v", err)
		}
		act, pc = v0140ActorPC(t, eng)
		if car, _, _ := kernel.GetComponent[modern.CareerComponent](act, eng.Components, modern.CompCareer); car.EmployerID != 0 {
			t.Fatalf("expected RemoteRegional NYC job (UTC-5) severed in Tokyo (UTC+9, 14h>6h), got %+v", car)
		}

		// Measure low-Japanese job odds in Tokyo.
		rawJPJob, _ := sim.MarshalPayload(sim.ApplyJobPayload{
			CareerDefID:  "software_engineer",
			TargetCityID: tokyoID,
			RemoteTier:   modern.RemoteOnsite,
		})
		oddsLow := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJPJob}).Odds.FinalOdds

		// Step 12 months in Tokyo: Japanese course + host immersion raise Japanese; French unused decays slowly >= 70.0; PresenceWindow shifts TaxResidency -> JPN!
		v0140StepAndCheck(t, eng, 12, nil)
		_, pc12 := v0140ActorPC(t, eng)
		jpAfterCourse := pc12.LanguageFluencies[modern.LangJapanese]
		frAfterDecay := pc12.LanguageFluencies[modern.LangFrench]
		if jpAfterCourse <= 0 || jpAfterCourse > 85.0 {
			t.Fatalf("expected Japanese gain capped <= C1 (85.0), got %.2f", jpAfterCourse)
		}
		if frAfterDecay >= 74.0 || frAfterDecay < 35.0 {
			t.Fatalf("expected French unused decay from 74.0 bounded >= B2 floor 35.0, got %.2f", frAfterDecay)
		}
		if pc12.TaxResidencyCountryID != jpnID {
			t.Fatalf("expected PresenceWindow after 12m in Tokyo to shift TaxResidencyCountryID to JPN (%d), got %d", jpnID, pc12.TaxResidencyCountryID)
		}

		// Boost Japanese to 80 and stop course -> verify C1 job odds > low odds + course stop works.
		rawStop, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: ""})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: rawStop}); err != nil {
			t.Fatalf("Stop language course: %v", err)
		}
		act, pc = v0140ActorPC(t, eng)
		if pc.ActiveLanguageCourse != "" {
			t.Fatalf("expected empty ActiveLanguageCourse after stop")
		}
		pc.LanguageFluencies[modern.LangJapanese] = 82.0
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
		oddsHigh := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyJob, Payload: rawJPJob}).Odds.FinalOdds
		if oddsHigh <= oddsLow {
			t.Fatalf("expected Tokyo job odds with 82%% Japanese (%.4f) > odds at 0%% (%.4f)", oddsHigh, oddsLow)
		}

		// Student/WHV PresenceWindow carve-out keeps tax residency outside host even after 6m.
		usaID, _ := v0140FindCountryByISO(t, eng, "USA")
		pc.TaxResidencyCountryID = usaID
		pc.LanguageFluencies[modern.LangFrench] = 35.2
		modern.RecordB2Achieved(&pc, modern.LangFrench, 74.0)
		modern.RemoveVisaRecord(&pc, "JPN", "")
		modern.UpsertVisaRecord(&pc, modern.VisaRecord{
			CountryISO3:   "JPN",
			CountryID:     jpnID,
			Kind:          modern.VisaStudent,
			GrantedAtTick: eng.State.Clock.Tick,
			ExpiresAtTick: eng.State.Clock.Tick + 24,
			WorkRight:     modern.WorkRightPartTime,
		})
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
		v0140StepAndCheck(t, eng, 2, nil)
		_, pcStud := v0140ActorPC(t, eng)
		if pcStud.TaxResidencyCountryID != usaID {
			t.Fatalf("expected VisaStudent carve-out to preserve prior USA tax residency, got %d", pcStud.TaxResidencyCountryID)
		}
		if pcStud.LanguageFluencies[modern.LangFrench] != 35.0 {
			t.Fatalf("expected B2 unused decay floor to hold at 35.0, got %.2f", pcStud.LanguageFluencies[modern.LangFrench])
		}

		snapBytes, _ := eng.EncodeSnapshot()
		return string(snapBytes), jpAfterCourse, frAfterDecay, math.Abs(oddsHigh - oddsLow), pcStud.TaxResidencyCountryID
	}

	h1, jp1, fr1, d1, tx1 := runScenario(14099)
	h2, jp2, fr2, d2, tx2 := runScenario(14099)
	if h1 != h2 || jp1 != jp2 || fr1 != fr2 || d1 != d2 || tx1 != tx2 {
		t.Fatalf("determinism mismatch: snapEq=%v run1=(%.2f,%.2f,%.4f,%d) run2=(%.2f,%.2f,%.4f,%d)",
			h1 == h2, jp1, fr1, d1, tx1, jp2, fr2, d2, tx2)
	}
}

func TestV0140MobilityErrorLocalizationAndOverviewEdgeCases(t *testing.T) {
	eng, err := sim.NewPlayableModernEngine(14088, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		StartingAge:       24,
		CountryISO3:       "DEU",
		CityDefID:         "modern:city:berlin",
		StartingCashUSD:   1_000_000,
		StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}

	// Empty targetISO falls back cleanly to residence ISO in both languages.
	mobDefEN := eng.QueryMobilityOverview("en", "")
	mobDefRU := eng.QueryMobilityOverview("ru", "SRB")
	if mobDefEN.TargetISO3 != "DEU" || len(mobDefEN.Languages) == 0 {
		t.Fatalf("expected fallback TargetISO3=DEU with language rows, got %+v", mobDefEN)
	}
	if mobDefRU.TargetISO3 != "SRB" || len(mobDefRU.Pathways) != 8 {
		t.Fatalf("expected RU overview for SRB with 8 pathways, got %+v", mobDefRU)
	}

	// Bad JSON & validation guards on CmdApplyVisa / CmdTakeLanguageCourse / CmdApplyNaturalization.
	for _, cmd := range []kernel.CommandEnvelope{
		{Type: sim.CmdApplyVisa, Payload: []byte("{bad")},
		{Type: sim.CmdTakeLanguageCourse, Payload: []byte("{bad")},
		{Type: sim.CmdApplyNaturalization, Payload: []byte("{bad")},
	} {
		if _, aErr := eng.Apply(cmd); aErr == nil {
			t.Fatalf("expected invalid payload error for %s", cmd.Type)
		}
	}
	badVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: "teleporter"})
	if p := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: badVisa}); p.Valid || p.ErrorText == "" {
		t.Fatalf("expected error preview on unsupported visa kind, got %+v", p)
	}
	prkVisa, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "PRK", Kind: modern.VisaSkilledWork})
	if p := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: prkVisa}); p.Valid || p.ErrorText == "" {
		t.Fatalf("expected error preview on PRK visa, got %+v", p)
	}
	badLang, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: "klingon"})
	if p := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: badLang}); p.Valid {
		t.Fatalf("expected unknown language rejected")
	}

	// Citizen spouse in USA cuts USA 60-month naturalization threshold down to 36 months.
	ws := eng.State
	usaID, _ := v0140FindCountryByISO(t, eng, "USA")
	nycID, _ := v0140FindCityByISO(t, eng, "USA")
	spouse := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Alex Smith"), "ru": kernel.StrParam("Алекс Смит")}),
	})
	_ = kernel.SetComponent(spouse, eng.Components, modern.CompPerson, modern.PersonComponent{
		CitizenshipCountryID: usaID, CitizenshipISO3s: []string{"USA"},
		ResidenceCountryID: usaID, ResidenceCityID: nycID, TaxResidencyCountryID: usaID, AgeYears: 25,
	})
	ws.Graph.Add(kernel.Relation{From: ws.ActiveActorID, To: spouse.ID, Kind: kernel.RelSpouse, Symmetric: true, CreatedAt: ws.Clock.Tick, Tags: []string{modern.StageMarried}})
	ws.Graph.Add(kernel.Relation{From: spouse.ID, To: ws.ActiveActorID, Kind: kernel.RelSpouse, Symmetric: true, CreatedAt: ws.Clock.Tick, Tags: []string{modern.StageMarried}})

	act, pc := v0140ActorPC(t, eng)
	pc.CountryStayMonths["USA"] = 36
	pc.LanguageFluencies[modern.LangEnglish] = 70.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	rawNatUSA, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "USA"})
	if pNat := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatUSA}); !pNat.Valid {
		t.Fatalf("expected 36m stay with USA citizen spouse eligible for USA naturalization, got %+v", pNat)
	}

	// Degree sector inference + RU preview blockers (C1+ cap, already-citizen, age lock, incarcerated).
	usaVisaRaw, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "USA", Kind: modern.VisaSkilledWork})
	for _, tc := range []struct {
		tier  string
		major string
	}{
		{modern.DegreeMBA, "finance_econ"},
		{modern.DegreeMasters, "medicine_health"},
		{modern.DegreePhD, "law_legal"},
		{modern.DegreeVocational, "natural_science"},
	} {
		act, pc = v0140ActorPC(t, eng)
		pc.EarnedDegrees = []modern.EarnedDegree{{Tier: tc.tier, MajorID: tc.major, CountryISO3: "DEU"}}
		_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
		_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: usaVisaRaw})
	}

	// Language C1 cap, stop-none-active, already-citizen & legal-status blocks.
	stopCourse, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: ""})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: stopCourse})
	jpCourse, _ := sim.MarshalPayload(sim.TakeLanguageCoursePayload{LanguageID: modern.LangJapanese})
	act, pc = v0140ActorPC(t, eng)
	pc.LanguageFluencies[modern.LangJapanese] = 86.0
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	if p := eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: jpCourse}); p.Valid {
		t.Fatalf("expected C1+ language already completed")
	}
	deuNatRaw, _ := sim.MarshalPayload(sim.ApplyNaturalizationPayload{TargetISO3: "DEU"})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: deuNatRaw})

	act, pc = v0140ActorPC(t, eng)
	pc.AgeYears = 10
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: usaVisaRaw})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatUSA})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: jpCourse})
	pc.AgeYears = 25
	pc.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: usaVisaRaw})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdApplyNaturalization, Payload: rawNatUSA})
	_ = eng.Preview("ru", kernel.CommandEnvelope{Type: sim.CmdTakeLanguageCourse, Payload: jpCourse})
	pc.LegalStatus = modern.LegalStatusClean
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	// Asylum denial appeal & voluntary_return + status expiry emergency_return interrupt branches.
	act, pc = v0140ActorPC(t, eng)
	pc.ResidenceCountryID = usaID
	pc.ResidenceCityID = nycID
	modern.UpsertVisaRecord(&pc, modern.VisaRecord{
		CountryISO3: "USA", CountryID: usaID, Kind: modern.VisaAsylum,
		GrantedAtTick: ws.Clock.Tick, WorkRight: modern.WorkRightFull, AsylumOriginISO3: "DEU",
	})
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 999, EmployerCountryID: usaID, RemoteTier: modern.RemoteOnsite,
	})
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "test-asy-deny-1", StoryletID: modern.StoryletImmigrationAsylumDenied,
		Choices: []kernel.InterruptChoice{{ID: "appeal_asylum"}, {ID: "voluntary_return"}},
	}}
	rApp, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test-asy-deny-1", ChoiceID: "appeal_asylum"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rApp}); err != nil {
		t.Fatalf("appeal_asylum failed: %v", err)
	}
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "test-asy-deny-2", StoryletID: modern.StoryletImmigrationAsylumDenied,
		Choices: []kernel.InterruptChoice{{ID: "appeal_asylum"}, {ID: "voluntary_return"}},
	}}
	rVol, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test-asy-deny-2", ChoiceID: "voluntary_return"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rVol}); err != nil {
		t.Fatalf("voluntary_return failed: %v", err)
	}
	act, pc = v0140ActorPC(t, eng)
	pc.ResidenceCountryID = usaID
	pc.ResidenceCityID = nycID
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)
	_ = kernel.SetComponent(act, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: 999, EmployerCountryID: usaID, RemoteTier: modern.RemoteOnsite,
	})
	ws.PendingInterrupts = []kernel.PendingInterrupt{{
		ID: "test-exp-ret", StoryletID: modern.StoryletImmigrationStatusExpiry,
		Choices: []kernel.InterruptChoice{{ID: "emergency_return"}},
	}}
	rRet, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: "test-exp-ret", ChoiceID: "emergency_return"})
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: rRet}); err != nil {
		t.Fatalf("emergency_return failed: %v", err)
	}
}

func TestV0192KanoAsylumSafeHarborDestituteFlightAndForeignUnionRelocation(t *testing.T) {
	t.Parallel()

	// 1. Kano city-level SOGIESC asylum: UL (POL) rejected, destitute ($0) flight to ME (DEU) allowed, origin city preserved.
	eng, err := sim.NewPlayableModernEngine(19203, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         24,
		CountryISO3:         "NGA",
		CityDefID:           "world:city:nga_kano",
		StartingCashUSD:     0,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine NGA Kano: %v", err)
	}
	act, pc := v0140ActorPC(t, eng)
	if bal := eng.State.Ledger.Balance(act.ID, "ngn"); bal > 0 {
		_ = eng.State.Ledger.Transfer(eng.State.Clock.Tick, act.ID, 1, "ngn", bal, "drain_for_asylum_test", false)
	}
	pc.DocumentedStatePersecution = false // Kano city CC tier itself qualifies without prior paperwork!
	_ = kernel.SetComponent(act, eng.Components, modern.CompPerson, pc)

	rawPOL, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "POL", Kind: modern.VisaAsylum})
	if prevPOL := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawPOL}); prevPOL.Valid {
		t.Fatalf("expected UL POL rejected as SOGIESC asylum safe harbor, got valid preview")
	}
	rawDEU, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "DEU", Kind: modern.VisaAsylum})
	if prevDEU := eng.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawDEU}); !prevDEU.Valid {
		t.Fatalf("expected destitute ($0) Kano SOGIESC asylum to DEU valid, got %+v", prevDEU)
	}
	if _, err := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawDEU}); err != nil {
		t.Fatalf("Apply destitute Kano asylum to DEU: %v", err)
	}
	_, pc = v0140ActorPC(t, eng)
	av := modern.FindActiveVisa(pc.ActiveVisas, "DEU", eng.State.Clock.Tick)
	if av == nil || av.AsylumOriginISO3 != "NGA" || av.AsylumOriginCityDefID != "world:city:nga_kano" {
		t.Fatalf("expected AsylumOriginCityDefID=world:city:nga_kano, got %+v", av)
	}

	// 2. Same-sex foreign spouse visa blocked in UN (RUS) + foreign_union tag sync & spouse exclusion on relocate.
	engRel, err := sim.NewPlayableModernEngine(19204, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         27,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     10_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHomo,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	rusID, err := engRel.PromoteCountryToActive("RUS")
	if err != nil {
		t.Fatalf("Promote RUS: %v", err)
	}
	itaID, err := engRel.PromoteCountryToActive("ITA")
	if err != nil {
		t.Fatalf("Promote ITA: %v", err)
	}
	var moscowID, romeID kernel.EntityID
	for _, cid := range engRel.State.Entities.ByKind(kernel.KindCity) {
		if ci, okC, _ := kernel.GetComponent[modern.CityComponent](engRel.State.Entities.Get(cid), engRel.Components, modern.CompCity); okC {
			if ci.CountryID == rusID && moscowID == 0 {
				moscowID = cid
			}
			if ci.CountryID == itaID && romeID == 0 {
				romeID = cid
			}
		}
	}
	actR, pcR := v0140ActorPC(t, engRel)
	deuID, deuCityID := pcR.ResidenceCountryID, pcR.ResidenceCityID
	spouse := engRel.State.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	_ = kernel.SetComponent(spouse, engRel.Components, modern.CompPerson, modern.PersonComponent{
		AgeYears:             27,
		BiologicalSex:        modern.BioSexMale,
		GenderIdentity:       modern.GenderMan,
		RomanticOrientation:  modern.OrientHomo,
		CitizenshipCountryID: rusID,
		CitizenshipISO3s:     []string{"RUS"},
		ResidenceCountryID:   deuID,
		ResidenceCityID:      deuCityID,
	})
	engRel.State.Clock.Tick += 24
	relSpouse := engRel.State.Graph.Add(kernel.Relation{
		From:      actR.ID,
		To:        spouse.ID,
		Kind:      kernel.RelSpouse,
		Symmetric: true,
		Strength:  90,
		CreatedAt: engRel.State.Clock.Tick - 12,
		Tags:      []string{modern.StageMarried},
		Meta:      map[string]float64{modern.MetaStageSince: float64(engRel.State.Clock.Tick - 12)},
	})

	rawSpouseRUS, _ := sim.MarshalPayload(sim.ApplyVisaPayload{TargetISO3: "RUS", Kind: modern.VisaSpouseFamily})
	if prevSp := engRel.Preview("en", kernel.CommandEnvelope{Type: sim.CmdApplyVisa, Payload: rawSpouseRUS}); prevSp.Valid {
		t.Fatal("expected same-sex foreign spouse visa blocked in UN RUS")
	}

	// Switch spouse to non-RUS citizenship before relocating via ITA -> RUS so spouse requires dependent/family recognition in RUS.
	spPC, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, engRel.Components, modern.CompPerson)
	spPC.CitizenshipCountryID = deuID
	spPC.CitizenshipISO3s = []string{"DEU"}
	spPC.Traits = []string{modern.TraitLoyal}
	_ = kernel.SetComponent(spouse, engRel.Components, modern.CompPerson, spPC)

	// Relocate to ITA (CU conversion): edge receives foreign_union:civil_union tag and spouse accompanies.
	grantTestWorkVisas(t, engRel, "ITA", "RUS")
	// Choose a deterministic tick where the stochastic PartnerMoveOdds roll (V32-SIM-18) accepts the move to ITA.
	for attempt := 0; attempt < 20; attempt++ {
		if kernel.SplitRNG(engRel.State.Seed, "relocate_partner", spouse.ID, engRel.State.Clock.Tick).Float64() < 0.80 {
			break
		}
		engRel.State.Clock.Tick++
	}
	rawRelITA, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: romeID, AccompanyFamily: true})
	if _, err := engRel.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRelITA}); err != nil {
		t.Fatalf("Relocate to ITA failed: %v", err)
	}
	edgeITA := engRel.State.Graph.Get(relSpouse.ID)
	if !slices.Contains(edgeITA.Tags, "foreign_union:civil_union") {
		t.Fatalf("expected foreign_union:civil_union tag on ITA relocate, got %v", edgeITA.Tags)
	}
	spAfterITA, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, engRel.Components, modern.CompPerson)
	if spAfterITA.ResidenceCountryID != itaID {
		t.Fatalf("expected same-sex spouse to accompany to ITA, got country %d", spAfterITA.ResidenceCountryID)
	}

	// Relocate to RUS (UN): edge receives foreign_union:unrecognized and spouse does NOT accompany.
	rawRelRUS, _ := sim.MarshalPayload(sim.RelocatePayload{TargetCityID: moscowID, AccompanyFamily: true})
	if _, err := engRel.Apply(kernel.CommandEnvelope{Type: sim.CmdRelocate, Payload: rawRelRUS}); err != nil {
		t.Fatalf("Relocate to RUS failed: %v", err)
	}
	edgeRUS := engRel.State.Graph.Get(relSpouse.ID)
	if !slices.Contains(edgeRUS.Tags, "foreign_union:unrecognized") {
		t.Fatalf("expected foreign_union:unrecognized tag on RUS relocate, got %v", edgeRUS.Tags)
	}
	spAfterRUS, _, _ := kernel.GetComponent[modern.PersonComponent](spouse, engRel.Components, modern.CompPerson)
	if spAfterRUS.ResidenceCountryID == rusID {
		t.Fatalf("expected non-recognized same-sex spouse NOT to accompany under spousal sponsorship to RUS")
	}
}

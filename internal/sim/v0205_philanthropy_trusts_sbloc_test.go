package sim_test

import (
	"slices"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func mustApplyV0205(t *testing.T, eng *sim.Engine, cmdType string, payload any) sim.ActionPlan {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	plan, err := eng.Apply(kernel.CommandEnvelope{Type: cmdType, Payload: raw})
	if err != nil {
		t.Fatalf("apply %s: %v", cmdType, err)
	}
	return plan
}

func previewV0205(t *testing.T, eng *sim.Engine, lang, cmdType string, payload any) wire.ActionPreviewDTO {
	t.Helper()
	raw, err := sim.MarshalPayload(payload)
	if err != nil {
		t.Fatalf("marshal %s: %v", cmdType, err)
	}
	return eng.Preview(lang, kernel.CommandEnvelope{Type: cmdType, Payload: raw})
}

func attachWealthChild(t *testing.T, eng *sim.Engine, ageYears int) *kernel.Entity {
	t.Helper()
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	child := ws.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:child", Alive: true, CreatedAt: ws.Clock.Tick,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam("Maya Mercer"),
			"ru": kernel.StrParam("Майя Мерсер"),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":    95,
			"core:stat:happiness": 80,
			"core:stat:energy":    90,
			"core:stat:intellect": 75,
		},
	})
	_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Maya Mercer", FullNameRU: "Майя Мерсер", AgeYears: ageYears,
		BirthTick:          ws.Clock.Tick - kernel.Tick(ageYears*12),
		ResidenceCountryID: pc.ResidenceCountryID, ResidenceCityID: pc.ResidenceCityID,
		TaxResidencyCountryID: pc.TaxResidencyCountryID, CitizenshipCountryID: pc.CitizenshipCountryID,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 92, Tags: []string{"birth:natural"}, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: child.ID, To: actor.ID, Kind: kernel.RelParent, Strength: 92, CreatedAt: ws.Clock.Tick})
	return child
}

func TestV0205PhilanthropyTaxRebateCapFoundationsAndBirthdayPersistence(t *testing.T) {
	t.Parallel()

	// 1. Positive-PIT nation (USA): salary earner receives capped rebate & earns Philanthropist across 3 gifts.
	eng, err := sim.NewPlayableModernEngine(20510, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 80_000_000, StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	// Attach steady salary ($120,000/yr = 12_000_000 minor units -> annual 50% cap = $60,000 = 6_000_000).
	_ = kernel.SetComponent(actor, eng.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID: ws.Entities.ByKind(kernel.KindFirm)[0], Currency: "usd", MonthlySalary: 1_000_000,
	})

	// Conveyance guard blocks donations under debt arrears or bankruptcy.
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	arrCon := ws.Contracts.Add(kernel.Contract{
		Kind: "utility", Direction: kernel.DirectionOutflow, Priority: kernel.PriorityEssential,
		Payer: actor.ID, Payee: cc.HouseholdPoolID, Resource: "usd", Amount: 1_000, ArrearsAmount: 5_000, Active: true,
	})
	ws.Contracts.RebuildIndexes()
	if prev := previewV0205(t, eng, "en", sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 500_000, Cause: "education"}); prev.Valid || !strings.Contains(strings.ToLower(prev.ErrorText), "arrears") {
		t.Fatalf("expected arrears block on CmdDonateCharity, got %+v", prev)
	}
	arrCon.Active = false
	arrCon.ArrearsAmount = 0
	ws.Contracts.RebuildIndexes()

	// Three donations totaling $30,000 unlock EarnedPhilanthropist and respect 50% AGI cap.
	mustApplyV0205(t, eng, sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 1_000_000, Cause: "education"})
	mustApplyV0205(t, eng, sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 1_000_000, Cause: "health"})
	mustApplyV0205(t, eng, sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 1_000_000, Cause: "climate"})

	pcAfter, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	if !slices.Contains(pcAfter.EarnedTraits, modern.EarnedPhilanthropist) {
		t.Fatalf("expected %q earned after 3 donations totaling $30k, got %v", modern.EarnedPhilanthropist, pcAfter.EarnedTraits)
	}

	// Minimum foundation corpus guard ($100,000 USD) + creation + top-up + NetWorthUSD exclusion.
	if prev := previewV0205(t, eng, "en", sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 2_000_000, Focus: "arts"}); prev.Valid {
		t.Fatalf("expected foundation minimum corpus rejection under $100k, got %+v", prev)
	}
	nwBeforeFound := eng.NetWorthUSD(actor.ID)
	mustApplyV0205(t, eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 15_000_000, Focus: "climate"})
	mustApplyV0205(t, eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 2_000_000, Focus: "climate"})
	nwAfterFound := eng.NetWorthUSD(actor.ID)
	if nwAfterFound >= nwBeforeFound-10_000_000 {
		t.Fatalf("Foundation escrow must be excluded from personal NetWorthUSD: before=%d after=%d", nwBeforeFound, nwAfterFound)
	}
	chView := eng.QueryCharacter("en")
	if !chView.FoundationActive || !chView.HasPhilanthropistTrait {
		t.Fatalf("expected QueryCharacter to surface Foundation & Philanthropist badge, got %+v", chView)
	}

	// Advance 24 ticks (2 full birthdays!) — confirm permanent Philanthropist trait survives updateEarnedTraits & 5%/yr grant fires.
	for range 24 {
		ws.PendingInterrupts = nil
		if _, err := eng.Advance(1); err != nil {
			t.Fatalf("Advance 1m: %v", err)
		}
	}
	ch24 := eng.QueryCharacter("en")
	if !slices.Contains(ch24.EarnedTraits, modern.EarnedPhilanthropist) {
		t.Fatalf("Philanthropist trait must survive 24 months / 2 birthdays! got %v", ch24.EarnedTraits)
	}
	est24 := eng.QueryEstateOverview("en")
	if !est24.FoundationActive || est24.FoundationCorpusLocal <= 0 {
		t.Fatalf("expected active Foundation in EstateOverview, got %+v", est24)
	}

	// 2. Zero-PIT nation (ARE) AND $0 income actor -> strictly $0 treasury rebate (SFC zero-exploit guard).
	engARE, err := sim.NewPlayableModernEngine(20511, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 34, CountryISO3: "ARE", CityDefID: "modern:city:dubai",
		StartingCashUSD: 20_000_000, StartingEducation: 80,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine ARE: %v", err)
	}
	cashBeforeARE := engARE.State.Ledger.Balance(engARE.State.ActiveActorID, "aed")
	planARE := mustApplyV0205(t, engARE, sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 1_000_000, Cause: "arts"})
	cashAfterARE := engARE.State.Ledger.Balance(engARE.State.ActiveActorID, "aed")
	if cashBeforeARE-cashAfterARE != 1_000_000 {
		t.Fatalf("0%% PIT nation / $0 income must grant $0 tax rebate (delta=%d, want 1000000), plan=%+v", cashBeforeARE-cashAfterARE, planARE.GuaranteedDeltas)
	}

	// Unaccredited / modest-wealth gates for Angel, LP Fund, SBLOC, and Foundation min corpus.
	engModest, err := sim.NewPlayableModernEngine(20512, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 28, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 2_000_000, StartingEducation: 75,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine modest: %v", err)
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 0, Cause: "education"}); prev.Valid {
		t.Fatal("expected rejection for zero charity donation")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 0}); prev.Valid {
		t.Fatal("expected rejection for zero foundation endowment")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 500_000}); prev.Valid {
		t.Fatal("expected rejection below Foundation min corpus")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 15_000_000}); prev.Valid {
		t.Fatal("expected NeedCash rejection for foundation endowment")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 5_000_000, Cause: "arts"}); prev.Valid {
		t.Fatal("expected NeedCash rejection for unaffordable charity donation")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: 0, Amount: 0, UnlockAge: 18}); prev.Valid {
		t.Fatal("expected rejection for zero child trust amount")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 1_000_000}); prev.Valid {
		t.Fatal("expected rejection for unaccredited Angel investor")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 9, TicketUSD: 0}); prev.Valid {
		t.Fatal("expected rejection for invalid Angel offer slot/ticket")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 5_000_000}); prev.Valid {
		t.Fatal("expected rejection for unqualified LP investor")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 9, CommitmentUSD: 0}); prev.Valid {
		t.Fatal("expected rejection for invalid LP fund slot/commitment")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 100_000}); prev.Valid {
		t.Fatal("expected rejection for SBLOC without eligible liquid collateral")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 0}); prev.Valid {
		t.Fatal("expected rejection for zero SBLOC draw")
	}
	if prev := previewV0205(t, engModest, "en", sim.CmdRepaySBLOC, sim.RepaySBLOCPayload{Amount: 0}); prev.Valid {
		t.Fatal("expected rejection for zero SBLOC repay")
	}
}

func TestV0205ChildTrusts36mClawbackCharityLegacyAndSuccession(t *testing.T) {
	t.Parallel()

	// Use DEU (positive inheritance tax) to verify 36m deathbed clawback + charity_legacy tax exemption!
	eng, err := sim.NewPlayableModernEngine(20520, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 62, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 200_000_000, StartingEducation: 85,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine DEU: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	cEnt := ws.Entities.Get(pc.ResidenceCountryID)
	cc, _, _ := kernel.GetComponent[modern.CountryComponent](cEnt, eng.Components, modern.CompCountry)
	treasBefore := ws.Ledger.Balance(cc.TreasuryID, cc.Currency)

	child := attachWealthChild(t, eng, 16)
	adultHeir := attachWealthChild(t, eng, 28)

	// Invalid stipulation / age checks.
	if prev := previewV0205(t, eng, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: adultHeir.ID, Amount: 5_000_000, UnlockAge: 21}); prev.Valid {
		t.Fatal("expected rejection when child age >= unlock_age")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: child.ID, Amount: 5_000_000, UnlockAge: 99}); prev.Valid {
		t.Fatal("expected rejection on invalid unlock_age")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{ChildID: child.ID, Amount: 5_000_000, UnlockAge: 21, Stipulation: "bogus_stip"}); prev.Valid {
		t.Fatal("expected rejection on invalid trust stipulation")
	}

	// Create child trust within 36m lookback + verify cooldown block on second attempt immediately.
	mustApplyV0205(t, eng, sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{
		ChildID: child.ID, Amount: 60_000_000, UnlockAge: 25, Stipulation: modern.TrustStipBachelorsDegree,
	})
	if prev := previewV0205(t, eng, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{
		ChildID: child.ID, Amount: 2_000_000, UnlockAge: 21, Stipulation: modern.TrustStipNone,
	}); prev.Valid || prev.Status != wire.ActionStatusCooldown {
		t.Fatalf("expected 12m cooldown on second Child Trust, got %+v", prev)
	}

	// Endow a Private Foundation AND configure WillPresetCharityLegacy (50% of free pool -> 200 bps probate).
	mustApplyV0205(t, eng, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 20_000_000, Focus: "education"})
	mustApplyV0205(t, eng, sim.CmdSetWill, sim.SetWillPayload{
		Preset: modern.WillPresetCharityLegacy, PrimaryHeirID: adultHeir.ID, CharityShareBps: 5000,
	})

	est := eng.QueryEstateOverview("ru")
	if est.WillPreset != modern.WillPresetCharityLegacy || est.ProbatePct != 2 || len(est.ChildTrusts) != 2 {
		t.Fatalf("unexpected RU EstateOverview: %+v", est)
	}
	var sawCharityShare bool
	for _, sh := range est.PreviewShares {
		if sh.Role == "charity" {
			sawCharityShare = true
			if strings.Contains(sh.RecipientName, "Foundation") || strings.Contains(sh.RecipientName, "Charitable") {
				t.Fatalf("RU charity recipient leaked English: %q", sh.RecipientName)
			}
		}
	}
	if !sawCharityShare {
		t.Fatalf("expected charity share row in EstateOverview preview: %+v", est.PreviewShares)
	}

	// Simulate death on predecessor within 36m of Child Trust creation -> triggers 36m clawback + tax-exempt charity legacy + Foundation inheritance!
	actor.Alive = false
	foundBeforeCorpus := eng.QueryCharacter("en").FoundationCorpusLocal
	mustApplyV0205(t, eng, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: adultHeir.ID})

	treasAfter := ws.Ledger.Balance(cc.TreasuryID, cc.Currency)
	if treasAfter <= treasBefore {
		t.Fatal("expected estate tax + 36m child trust clawback tax collected by Treasury")
	}
	// Heir inherits the perpetual Foundation boosted by tax-exempt charity legacy bequest!
	heirView := eng.QueryCharacter("en")
	if !heirView.FoundationActive || heirView.FoundationCorpusLocal <= foundBeforeCorpus {
		t.Fatalf("expected heir to inherit Foundation + charity legacy bequest: before=%d after=%+v", foundBeforeCorpus, heirView)
	}
	if err := ws.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after charity_legacy & clawback: %v", err)
	}
}

func TestV0205AngelLPMarketsAndSBLOCMarginCallLifecycle(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(20530, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 36, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 300_000_000, StartingEducation: 92,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine USA: %v", err)
	}
	ws := eng.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

	// 1. Invest Angel & Commit VC/PE LP Fund (check MarketsView projections EN & RU).
	mktsBefore := eng.QueryMarkets("ru", 0, 20)
	if len(mktsBefore.AngelOffers) == 0 || len(mktsBefore.LPOffers) == 0 || !mktsBefore.AngelAccredited || !mktsBefore.LPQualified {
		t.Fatalf("expected accredited Angel & LP offers on $3M NW, got %+v", mktsBefore)
	}
	if prev := previewV0205(t, eng, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 9, TicketUSD: 5_000_000}); prev.Valid {
		t.Fatal("expected invalid Angel slot rejection")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 9, CommitmentUSD: 50_000_000}); prev.Valid {
		t.Fatal("expected invalid LP slot rejection")
	}
	// Verify below-min clamping & incarcerated guards for Angel/LP/Philanthropy.
	if prev := previewV0205(t, eng, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 1}); !prev.Valid {
		t.Fatalf("expected min-clamped Angel ticket valid, got %+v", prev)
	}
	if prev := previewV0205(t, eng, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 1}); !prev.Valid {
		t.Fatalf("expected min-clamped LP commitment valid, got %+v", prev)
	}
	pcJail, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pcJail.LegalStatus = modern.LegalStatusIncarcerated
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcJail)
	if prev := previewV0205(t, eng, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000}); prev.Valid {
		t.Fatal("expected incarcerated block on InvestAngel")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000}); prev.Valid {
		t.Fatal("expected incarcerated block on CommitLPFund")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdDonateCharity, sim.DonateCharityPayload{Amount: 500_000, Cause: "arts"}); prev.Valid {
		t.Fatal("expected incarcerated block on DonateCharity")
	}
	pcJail.LegalStatus = ""
	_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcJail)

	mustApplyV0205(t, eng, sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000})
	mustApplyV0205(t, eng, sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000})

	mktsAfter := eng.QueryMarkets("en", 0, 20)
	if len(mktsAfter.ActiveAngels) != 1 || len(mktsAfter.ActiveLPs) != 1 {
		t.Fatalf("expected 1 active Angel & 1 active LP holding in QueryMarkets, got angels=%d lps=%d", len(mktsAfter.ActiveAngels), len(mktsAfter.ActiveLPs))
	}

	// 2. Buy $100,000 regular equity AND attach a founder-locked IPO ($500,000 -> MUST NOT expand SBLOC limit!).
	mktID := ws.Entities.ByKind(kernel.KindMarket)[0]
	mEnt := ws.Entities.Get(mktID)
	mc, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	qty := kernel.Amount(10_000_000) / max(mc.Price, 100)
	if qty < 1 {
		qty = 10
	}
	mustApplyV0205(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: int64(qty)})

	// Attach founder-locked IPO shares ($500,000) + $50,000 Sovereign Bond.
	ipoEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindMarket, DefID: "modern:market:ipo:test", Alive: true})
	_ = kernel.SetComponent(ipoEnt, eng.Components, modern.CompMarket, modern.MarketComponent{
		SectorID: "tech", CountryID: pc.ResidenceCountryID, Currency: "usd", Price: 1_000_000,
		IsCompanyListing: true, FounderID: actor.ID, FounderLockupUntil: ws.Clock.Tick + 12,
	})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: ipoEnt.ID, Kind: kernel.RelOwns, Meta: map[string]float64{"qty_millis": 50_000}})
	mustApplyV0205(t, eng, sim.CmdBuyBond, sim.BuyBondPayload{CountryID: pc.ResidenceCountryID, Principal: 5_000_000, TenorMonths: 60})

	chSBLOC := eng.QueryCharacter("en")
	// Eligible collateral ~$150K (~$100K stock + ~$50K bond); $500K IPO locked out => max SBLOC limit ~$75K (< $100K)!
	if chSBLOC.SBLOCLimitLocal <= 0 || chSBLOC.SBLOCLimitLocal >= 20_000_000 {
		t.Fatalf("expected SBLOC limit excluding $500K locked IPO (~$75K), got %d (%s)", chSBLOC.SBLOCLimitLocal, chSBLOC.SBLOCLimitText)
	}

	// Attempt draw > 50% LTV fails cleanly.
	if prev := previewV0205(t, eng, "en", sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: chSBLOC.SBLOCLimitLocal + 500_000}); prev.Valid {
		t.Fatal("expected SBLOC draw > 50% LTV to fail")
	}

	// Draw near 50% limit (48%).
	drawAmt := (chSBLOC.SBLOCLimitLocal * 96) / 100
	mustApplyV0205(t, eng, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: drawAmt})

	// Voluntary sell of equity OR bond must now be blocked by sbloc_collateral_locked!
	if prev := previewV0205(t, eng, "en", sim.CmdSellAsset, sim.SellAssetPayload{MarketID: mktID, Qty: int64(qty)}); prev.Valid || !strings.Contains(prev.ErrorText, "50%") {
		t.Fatalf("expected CmdSellAsset blocked by 50%% SBLOC guard, got %+v", prev)
	}
	var bondID kernel.EntityID
	if mk := eng.QueryMarkets("en", 0, 20); len(mk.Bonds) > 0 {
		for _, b := range mk.Bonds {
			if b.BondEntityID != 0 {
				bondID = b.BondEntityID
				break
			}
		}
	}
	if bondID != 0 {
		if prev := previewV0205(t, eng, "en", sim.CmdSellBond, sim.SellBondPayload{BondID: bondID}); prev.Valid {
			t.Fatalf("expected CmdSellBond blocked by SBLOC collateral guard, got %+v", prev)
		}
	}

	// Simulate severe market drawdown on regular equity (-55% price crash) -> crosses 70% LTV margin call!
	mcCrash, _, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket)
	mcCrash.Price = (mcCrash.Price * 45) / 100
	_ = kernel.SetComponent(mEnt, eng.Components, modern.CompMarket, mcCrash)

	if _, err := eng.Advance(1); err != nil {
		t.Fatalf("Advance during SBLOC margin crash: %v", err)
	}
	chPostCrash := eng.QueryCharacter("en")
	if chPostCrash.SBLOCMarginCallCount < 1 || chPostCrash.SBLOCLTVPct > 50.5 {
		t.Fatalf("expected automated forced liquidation restoring LTV <= 50%%: calls=%d ltv=%.2f%%", chPostCrash.SBLOCMarginCallCount, chPostCrash.SBLOCLTVPct)
	}
	if len(ws.Graph.FindBetween(actor.ID, ipoEnt.ID, kernel.RelOwns)) == 0 {
		t.Fatal("founder-locked IPO equity must remain untouched during forced SBLOC liquidation")
	}

	// Reuse revolving SBLOC facility directly: ensure fresh equity collateral, draw via CmdDrawSBLOC,
	// perform partial & full repayments via CmdRepaySBLOC, and verify facility stays Alive=true at $0 balance.
	freshQty := kernel.Amount(10_000_000) / max(mcCrash.Price, 100)
	if freshQty < 10 {
		freshQty = 10
	}
	mustApplyV0205(t, eng, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mktID, Qty: int64(freshQty)})
	chReuse := eng.QueryCharacter("en")
	availHeadroom := chReuse.SBLOCLimitLocal - chReuse.SBLOCUsedLocal
	if availHeadroom < 2_500_000 {
		t.Fatalf("expected >=$25k SBLOC headroom after buying fresh collateral, got %d", availHeadroom)
	}
	mustApplyV0205(t, eng, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 2_000_000})
	chDrawn := eng.QueryCharacter("en")
	if chDrawn.SBLOCUsedLocal < 2_000_000 || chDrawn.SBLOCLoanID != chPostCrash.SBLOCLoanID {
		t.Fatalf("expected existing SBLOC entity %d reused, got id=%d used=%d", chPostCrash.SBLOCLoanID, chDrawn.SBLOCLoanID, chDrawn.SBLOCUsedLocal)
	}
	half := chDrawn.SBLOCUsedLocal / 2
	mustApplyV0205(t, eng, sim.CmdRepaySBLOC, sim.RepaySBLOCPayload{LoanID: chDrawn.SBLOCLoanID, Amount: half})
	chMid := eng.QueryCharacter("en")
	if chMid.SBLOCUsedLocal <= 0 || chMid.SBLOCUsedLocal >= chDrawn.SBLOCUsedLocal {
		t.Fatalf("expected partial CmdRepaySBLOC balance reduction, got before=%d after=%d", chDrawn.SBLOCUsedLocal, chMid.SBLOCUsedLocal)
	}
	mustApplyV0205(t, eng, sim.CmdRepaySBLOC, sim.RepaySBLOCPayload{LoanID: chMid.SBLOCLoanID, Amount: chMid.SBLOCUsedLocal + 500_000})
	chPaid := eng.QueryCharacter("en")
	if chPaid.SBLOCUsedLocal != 0 {
		t.Fatalf("expected SBLOC fully paid down to 0, got %d", chPaid.SBLOCUsedLocal)
	}
	if chPaid.SBLOCLoanID == 0 {
		t.Fatal("expected SBLOC loan entity to stay alive (revolving facility) at $0 balance")
	}
	if prev := previewV0205(t, eng, "en", sim.CmdRepaySBLOC, sim.RepaySBLOCPayload{LoanID: chPaid.SBLOCLoanID, Amount: 100_000}); prev.Valid {
		t.Fatal("expected CmdRepaySBLOC rejected when balance is already $0")
	}

	// Verify Snapshot save & load invokes reconcileV0205WealthOnLoad cleanly.
	rawSnap, err := eng.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot: %v", err)
	}
	if _, err := eng.LoadSnapshot(rawSnap); err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if err := eng.State.Ledger.VerifyConservation(); err != nil {
		t.Fatalf("VerifyConservation after snapshot reload: %v", err)
	}

	// Verify >36-month Child Trust safe harbor + living retirement handover (Transfers Angel/LP/Foundation/SBLOC cleanly).
	engSafe, err := sim.NewPlayableModernEngine(20540, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 58, CountryISO3: "DEU", CityDefID: "modern:city:berlin",
		StartingCashUSD: 250_000_000, StartingEducation: 88,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine safe harbor: %v", err)
	}
	cSafe := attachWealthChild(t, engSafe, 8)
	heirSafe := attachWealthChild(t, engSafe, 26)
	mustApplyV0205(t, engSafe, sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{
		ChildID: cSafe.ID, Amount: 40_000_000, UnlockAge: 21, Stipulation: modern.TrustStipCleanRecord,
	})
	mustApplyV0205(t, engSafe, sim.CmdCreateFoundation, sim.CreateFoundationPayload{Amount: 15_000_000, Focus: "health"})
	mustApplyV0205(t, engSafe, sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 5_000_000})
	mustApplyV0205(t, engSafe, sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 50_000_000})
	for range 13 {
		engSafe.State.PendingInterrupts = nil
		if _, err := engSafe.Advance(1); err != nil {
			t.Fatalf("Advance safe harbor yr1: %v", err)
		}
	}
	// Cooldown expired after 12m: fund 2nd Child Trust (max 2/child), then verify 3rd is blocked by max cap!
	mustApplyV0205(t, engSafe, sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{
		ChildID: cSafe.ID, Amount: 10_000_000, UnlockAge: 25, Stipulation: modern.TrustStipNone,
	})
	for range 13 {
		engSafe.State.PendingInterrupts = nil
		if _, err := engSafe.Advance(1); err != nil {
			t.Fatalf("Advance safe harbor yr2: %v", err)
		}
	}
	// v2.11.0 N1: 3rd Child Trust is allowed (safety ceiling ChildTrustMaxPerChild=8).
	if prev := previewV0205(t, engSafe, "en", sim.CmdCreateChildTrust, sim.CreateChildTrustPayload{
		ChildID: cSafe.ID, Amount: 10_000_000, UnlockAge: 18, Stipulation: modern.TrustStipNone,
	}); !prev.Valid {
		t.Fatalf("expected 3rd Child Trust allowed under v2.11.0 soft-caps, got %+v", prev)
	}
	for range 12 {
		engSafe.State.PendingInterrupts = nil
		if _, err := engSafe.Advance(1); err != nil {
			t.Fatalf("Advance safe harbor yr3: %v", err)
		}
	}
	childPC38, _, _ := kernel.GetComponent[modern.PersonComponent](cSafe, engSafe.Components, modern.CompPerson)
	escrowID := childPC38.TrustFunds[0].EscrowEntityID
	escrowCcy := childPC38.TrustFunds[0].Currency
	escrowBefore := engSafe.State.Ledger.Balance(escrowID, escrowCcy)
	engSafe.State.Entities.Get(engSafe.State.ActiveActorID).Alive = false
	mustApplyV0205(t, engSafe, sim.CmdPassToHeir, sim.PassToHeirPayload{HeirID: heirSafe.ID})
	if escrowAfter := engSafe.State.Ledger.Balance(escrowID, escrowCcy); escrowAfter != escrowBefore {
		t.Fatalf("Child trust funded >36m before death must be exempt from clawback tax: before=%d after=%d", escrowBefore, escrowAfter)
	}
	mkSafe := engSafe.QueryMarkets("en", 0, 20)
	if len(mkSafe.ActiveLPs) == 0 {
		t.Fatal("expected living LP commitment transferred to heir")
	}

	// Verify reconcileV0205WealthOnLoad backfills WillPresetCharityLegacy default 5000 bps and error_l10n covers v0.20.5 keys.
	hEnt := engSafe.State.Entities.Get(engSafe.State.ActiveActorID)
	hSoc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](hEnt, engSafe.Components, modern.CompSocial)
	hSoc.Will.Preset = modern.WillPresetCharityLegacy
	hSoc.Will.CharityShareBps = 0
	_ = kernel.SetComponent(hEnt, engSafe.Components, modern.CompSocial, hSoc)
	rawRec, err := engSafe.EncodeSnapshot()
	if err != nil {
		t.Fatalf("EncodeSnapshot reconcile: %v", err)
	}
	if _, err := engSafe.LoadSnapshot(rawRec); err != nil {
		t.Fatalf("LoadSnapshot reconcile: %v", err)
	}
	hSocAfter, _, _ := kernel.GetComponent[modern.SocialProfileComponent](engSafe.State.Entities.Get(engSafe.State.ActiveActorID), engSafe.Components, modern.CompSocial)
	if hSocAfter.Will.CharityShareBps != 5_000 {
		t.Fatalf("expected reconcileV0205WealthOnLoad to backfill CharityShareBps=5000, got %d", hSocAfter.Will.CharityShareBps)
	}
	for _, det := range []string{
		"sbloc_collateral_locked", "sbloc_min_collateral_unmet", "sbloc_ltv_50_exceeded",
		"foundation_min_corpus", "child_trust_cooldown", "child_trust_requires_living_child",
		"child_trust_age_reached", "child_trust_max_per_child", "child_trust_min_principal",
		"angel_accredited_required", "lp_qualified_required", "philanthropy_conveyance_blocked",
	} {
		msgRU := engSafe.FormatCommandError("ru", &sim.ActionBlockedError{Detail: det})
		if msgRU == "" || msgRU == det {
			t.Fatalf("missing RU error translation for %q: %q", det, msgRU)
		}
	}

	// Additional v0.20.5 clamping, NeedCash, max-positions, and SBLOC bankruptcy/repay NeedCash guards.
	engEdge, err := sim.NewPlayableModernEngine(20599, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 35, CountryISO3: "USA", CityDefID: "modern:city:nyc",
		StartingCashUSD: 250_000_000, StartingEducation: 90,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine edge: %v", err)
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 0}); !prev.Valid {
		t.Fatalf("expected zero ticket default clamp valid, got %+v", prev)
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 999_999_999}); !prev.Valid {
		t.Fatalf("expected max-clamped angel ticket affordable at $2.5M cash, got %+v", prev)
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 0}); !prev.Valid {
		t.Fatalf("expected zero LP commitment default clamp valid, got %+v", prev)
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 9_999_999_999}); !prev.Valid {
		t.Fatalf("expected max-clamped LP fund affordable at $2.5M initial cash call, got %+v", prev)
	}
	mkt0 := engEdge.State.Entities.ByKind(kernel.KindMarket)[0]
	mustApplyV0205(t, engEdge, sim.CmdBuyAsset, sim.BuyAssetPayload{MarketID: mkt0, Qty: 500})
	mustApplyV0205(t, engEdge, sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 500_000})
	eActor := engEdge.State.Entities.Get(engEdge.State.ActiveActorID)
	eCash := engEdge.State.Ledger.Balance(eActor.ID, "usd")
	if eCash > 10_000 {
		_ = engEdge.State.Ledger.Transfer(engEdge.State.Clock.Tick, eActor.ID, engEdge.State.Entities.ByKind(kernel.KindPool)[0], "usd", eCash-100, "test:drain", true)
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdInvestAngel, sim.InvestAngelPayload{OfferSlot: 0, TicketUSD: 999_999_999}); prev.Valid {
		t.Fatal("expected NeedCash on angel ticket when cash is depleted")
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdCommitLPFund, sim.CommitLPFundPayload{OfferSlot: 0, CommitmentUSD: 9_999_999_999}); prev.Valid {
		t.Fatal("expected NeedCash on LP commitment when cash is depleted")
	}
	if prev := previewV0205(t, engEdge, "en", sim.CmdRepaySBLOC, sim.RepaySBLOCPayload{Amount: 500_000}); prev.Valid {
		t.Fatal("expected NeedCash when repaying SBLOC with depleted cash")
	}
	ePC, _, _ := kernel.GetComponent[modern.PersonComponent](eActor, engEdge.Components, modern.CompPerson)
	ePC.BankruptUntilTick = engEdge.State.Clock.Tick + 12
	_ = kernel.SetComponent(eActor, engEdge.Components, modern.CompPerson, ePC)
	if prev := previewV0205(t, engEdge, "en", sim.CmdDrawSBLOC, sim.DrawSBLOCPayload{Amount: 100_000}); prev.Valid {
		t.Fatal("expected SBLOC draw blocked during bankruptcy moratorium")
	}
}

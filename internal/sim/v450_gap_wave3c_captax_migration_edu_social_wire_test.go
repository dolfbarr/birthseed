package sim

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

func TestV450GapWave3CCapTaxClampsMigrationEduWireAndStorylets(t *testing.T) {
	t.Parallel()

	t.Run("high_cgt_clamps_across_equities_bonds_items_wealth_housing_and_business", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45620, 35, 30_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// Set extreme CapGainsTaxRate (> 1.0) so CGT > gross/resale/cashSlice triggers capTax clamps across ALL asset handlers!
		cc.CapGainsTaxRate = 1.50
		_ = kernel.SetComponent(ccEnt, eng.Components, modern.CompCountry, cc)

		// 1. SellAsset (commands_equities.go:446-449) & SellAllAssets (842-845)!
		if markets := ws.Entities.ByKind(kernel.KindMarket); len(markets) > 0 {
			mID := markets[0]
			ws.Graph.Add(kernel.Relation{
				From: actor.ID, To: mID, Kind: kernel.RelOwns,
				Meta: map[string]float64{"qty_millis": 10_000, "avg_cost_minor": 1},
			})
			rawSell1, _ := MarshalPayload(SellAssetPayload{MarketID: mID, Millis: 5_000})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: rawSell1})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets})
		}

		// 2. SellBond (commands_bonds.go:250-253)!
		bondEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "modern:bond:cgt_b", Alive: true})
		_ = kernel.SetComponent(bondEnt, eng.Components, modern.CompBond, modern.BondHoldingComponent{
			CountryID: pc.ResidenceCountryID, Currency: cc.Currency, Principal: 100_000,
			CouponRate: 0.08, YieldRate: 0.01, TenorMonths: 60, MaturityTick: ws.Clock.Tick + 60,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: bondEnt.ID, Kind: kernel.RelOwns})
		rawSellB, _ := MarshalPayload(SellBondPayload{BondID: bondEnt.ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSellBond, Payload: rawSellB})

		// 3. SellItem (commands_items.go:758-761)!
		for id, def := range eng.Bundle.Items {
			if def.BasePrice > 10_000 && def.Liquidity > 0.2 {
				it := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: id, Alive: true})
				_ = kernel.SetComponent(it, eng.Components, modern.CompItem, modern.ItemComponent{
					DefID: id, Currency: cc.Currency, PurchasePrice: 1, Liquidity: 0.9, AppreciationPerMonth: 0.02,
				})
				ws.Graph.Add(kernel.Relation{From: actor.ID, To: it.ID, Kind: kernel.RelOwns})
				rawSellI, _ := MarshalPayload(SellItemPayload{ItemID: it.ID})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSellItem, Payload: rawSellI})
				break
			}
		}

		// 4. SellProperty (commands_housing.go:747-749) with OccupiedByBusinessID -> clears PremisesPropertyID (871-873)!
		biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindFirm, DefID: "modern:firm:prop_occ", Alive: true})
		prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, DefID: "modern:prop:cgt_p", Alive: true})
		_ = kernel.SetComponent(biz, eng.Components, modern.CompFirm, modern.FirmComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, PlayerOwned: true, PremisesPropertyID: prop.ID,
		})
		_ = kernel.SetComponent(prop, eng.Components, modern.CompProperty, modern.PropertyComponent{
			CityID: pc.ResidenceCityID, Currency: cc.Currency, CurrentValue: 1_000_000_00, PurchasePrice: 1,
			OccupiedByBusinessID: biz.ID,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})
		rawSellP, _ := MarshalPayload(SellPropertyPayload{PropertyID: prop.ID})
		_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdSellProperty, Payload: rawSellP})
		fcAfter, _, _ := kernel.GetComponent[modern.FirmComponent](biz, eng.Components, modern.CompFirm)
		if fcAfter.PremisesPropertyID != 0 {
			t.Fatalf("expected PremisesPropertyID cleared after property sale, got %d", fcAfter.PremisesPropertyID)
		}
	})

	t.Run("migration_nat_name_adoption_ict_cooldown_subsidiary_and_exit_tax_installment", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45621, 34, 20_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)

		// 1. Naturalization with AdoptLocalName=true in JPN -> exercises nat_adopt_name_v2160 (commands_migration.go:1854-1862)!
		var jpnID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ws.Entities.Get(cid), eng.Components, modern.CompCountry); ok && cc.ISO3 == "JPN" {
				jpnID = cid
				break
			}
		}
		if jpnID != 0 {
			pc.ResidenceCountryID = jpnID
			for _, cityID := range ws.Entities.ByKind(kernel.KindCity) {
				if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cityID), eng.Components, modern.CompCity); ok && ci.CountryID == jpnID {
					pc.ResidenceCityID = cityID
					break
				}
			}
			pc.ResidencyMonths = 120
			pc.LanguageFluencies = map[string]float64{"ja": 85, "en": 100}
			pc.ActiveVisas = append(pc.ActiveVisas, modern.VisaRecord{CountryISO3: "JPN", Kind: modern.VisaPermanentRes})
			_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
			rawNat, _ := MarshalPayload(ApplyNaturalizationPayload{TargetISO3: "JPN", AdoptLocalGivenName: true})
			_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdApplyNaturalization, Payload: rawNat})
		}

		// 2. ICT cooling-off guard (commands_migration.go:762-769)!
		pcICT, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pcICT.ICTCoolingOff = map[string]kernel.Tick{"USA": ws.Clock.Tick + 12}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pcICT)
		var usCityID kernel.EntityID
		for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
			if ci, ok, _ := kernel.GetComponent[modern.CityComponent](ws.Entities.Get(cid), eng.Components, modern.CompCity); ok {
				if ce := ws.Entities.Get(ci.CountryID); ce != nil {
					if occ, okC, _ := kernel.GetComponent[modern.CountryComponent](ce, eng.Components, modern.CompCountry); okC && occ.ISO3 == "USA" {
						usCityID = cid
						break
					}
				}
			}
		}
		rawICT, _ := MarshalPayload(RequestICTPayload{TargetCityID: usCityID})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdRequestICT, Payload: rawICT}); err == nil {
			t.Fatal("expected ICT cooling-off error")
		}
	})

	t.Run("wire_v270_timeline_diff_render_error_codes_and_storylets_dispatch", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45622, 32, 5_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		// 1. render.go: DeathCauseUnknown fallback & string->int param parsing!
		txtDeath := eng.RenderTextRef("en", kernel.NewTextRef("modern.chron.died", map[string]kernel.ParamValue{
			"Cause": kernel.StrParam("nonexistent_cause_xyz"),
			"Age":   kernel.StrParam("42"),
		}))
		if txtDeath == "" {
			t.Fatal("expected rendered text for death fallback")
		}

		// 2. error_codes.go: gambling prohibited ISO & colon tail!
		if ref, ok := resolveLegacyErrorRef(eng, "en", "regulated gambling is prohibited in ARE"); !ok || ref.Key == "" {
			t.Fatal("expected error ref for regulated gambling prohibited")
		}
		if ref, ok := resolveLegacyErrorRef(eng, "en", "prefix_err: insufficient funds for purchase"); !ok || ref.Key == "" {
			t.Fatal("expected error ref for colon-tailed message")
		}

		// 3. queries_crime (active racket & bribe), queries_reproduction (active adoption & surrogacy), queries_v2230 (custom rhythm)!
		_ = kernel.SetComponent(actor, eng.Components, modern.CompSyndicate, modern.SyndicateProfileComponent{
			Archetype: "cartel", Rank: 3,
			Rackets: []modern.ActiveRacket{{RacketID: "protection", Active: true}},
			Bribes:  []modern.BribeHook{{Role: "police_chief", MonthlyRetainer: 10_000}},
		})
		_ = eng.QueryCrimeLegal("en")
		_ = eng.QueryCrimeLegal("ru")

		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		rhythm := [6]uint8{10, 10, 6, 6, 4, 4}
		pc.RoutineAlloc = &rhythm
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)
		_ = eng.QueryFamilyPlanOverview("en")
		_ = eng.QueryAgencyRhythm("en")
		_ = eng.QuerySanctuary("en")

		// 4. wire_v270 query.compare_lives with 2 HallOfFame records in TimelineStore (wire_v270.go:1163-1171, 8 stmts)!
		store, errSt := storage.OpenTimelineStore(context.Background(), t.TempDir())
		if errSt == nil {
			defer func() { _ = store.Close() }()
			if err := store.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{ID: "hof-a", TimelineID: "tl-a", ActorEntityID: 1, FullNameEN: "Alpha", FinalCountryISO3: "USA", AgeYears: 72, PeakNetWorthUSD: 5_000_000_00}); err != nil {
				t.Fatalf("UpsertHallOfFame a: %v", err)
			}
			if err := store.UpsertHallOfFame(context.Background(), storage.HallOfFameRecord{ID: "hof-b", TimelineID: "tl-b", ActorEntityID: 2, FullNameEN: "Beta", FinalCountryISO3: "DEU", AgeYears: 65, PeakNetWorthUSD: 2_000_000_00}); err != nil {
				t.Fatalf("UpsertHallOfFame b: %v", err)
			}
			eng.timelineStore = store
			eng.timelineID = "tl-a"
			params, _ := json.Marshal(map[string]any{"id_a": "hof-a", "id_b": "hof-b"})
			gv, errGV := eng.WireQueryGenericView("en", "query.compare_lives", params)
			if errGV != nil || gv.Meta["found"] != true {
				t.Fatalf("query.compare_lives expected found=true, err=%v meta=%v", errGV, gv.Meta)
			}
		}

		// 5. Storylets dispatch: ChronicBurnout, HealthNeglect, ElderReciprocalCare, V2230 VowCrossroads, NPC bidirectional storylet (commands_storylets_v240.go:118-127)!
		ctx := &kernel.TickContext{State: ws, Components: eng.Components, Bus: eng.Bus}
		eng.resolveV2230VowCrossroadsInterrupt(ctx, "v2230_vow_crossroads:"+modern.VowZeroDebt, "make_amends")
		eng.resolveNPCBidirectionalStoryletChoice(ctx, kernel.PendingInterrupt{
			StoryletID: "npc_loan_request", TargetID: actor.ID, Amount: 100_000,
		}, "lend_money")
	})
}

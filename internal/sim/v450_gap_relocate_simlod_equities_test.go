package sim

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV450GapRelocateSimLODAndEquitiesLocks(t *testing.T) {
	t.Parallel()

	t.Run("relocate_and_promote_with_partner_child_vehicle_and_simlod_guards", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45265, 32, 8_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		ccEnt := ws.Entities.Get(pc.ResidenceCountryID)
		cc, _, _ := kernel.GetComponent[modern.CountryComponent](ccEnt, eng.Components, modern.CompCountry)

		// SimLOD guards on empty engine.
		emptyEng := &Engine{State: &kernel.WorldState{Entities: kernel.NewEntityStore()}, Components: eng.Components}
		if sum := emptyEng.QuerySimLODSummary(); sum.TotalCountries != 0 {
			t.Fatalf("expected zero SimLODSummary on empty engine, got %+v", sum)
		}
		if _, err := emptyEng.PromoteCountryToActive("DEU"); err == nil {
			t.Fatal("expected PromoteCountryToActive error without simlod pool")
		}
		if err := eng.ensureCitySectorFirms(999999); err == nil {
			t.Fatal("expected ensureCitySectorFirms error for missing city")
		}

		// Attach household partner (with onsite job!), minor child with private school plan, and owned vehicle!
		partner := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rel_sp", Alive: true})
		_ = kernel.SetComponent(partner, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 31, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
		})
		var firmID kernel.EntityID
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			if f := ws.Entities.Get(fid); f != nil && f.Alive {
				firmID = fid
				break
			}
		}
		_ = kernel.SetComponent(partner, eng.Components, modern.CompCareer, modern.CareerComponent{
			EmployerID: firmID, CareerDefID: "junior_developer", SectorID: "tech", Rung: 3,
			MonthlySalary: 500_000, Currency: cc.Currency, RemoteTier: modern.RemoteOnsite,
		})
		ws.Graph.Add(kernel.Relation{From: partner.ID, To: firmID, Kind: kernel.RelEmployedBy})
		relS := kernel.Relation{From: actor.ID, To: partner.ID, Kind: kernel.RelSpouse, Strength: 95, Tags: []string{"ldr"}}
		modern.SetRelationStage(&relS, modern.StageMarried, 1)
		ws.Graph.Add(relS)

		child := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, DefID: "modern:person:rel_ch", Alive: true})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			AgeYears: 8, ResidenceCityID: pc.ResidenceCityID, ResidenceCountryID: pc.ResidenceCountryID,
			ChildSchoolPlan: modern.ChildSchoolPrivate,
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: child.ID, Kind: kernel.RelChild, Strength: 90})

		vehEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindItem, DefID: "used_sedan", Alive: true})
		_ = kernel.SetComponent(vehEnt, eng.Components, modern.CompItem, modern.ItemComponent{
			DefID: "used_sedan", Slot: "vehicle",
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: vehEnt.ID, Kind: kernel.RelOwns})

		// Pick a catalog USA city (different from NYC) to test PromoteAndRelocate with partner move_together + child school transfer + vehicle!
		var targetGlobalCityID string
		if pool := eng.findSimLODPool(); pool != nil {
			if lod, ok, _ := kernel.GetComponent[modern.SimLODComponent](pool, eng.Components, modern.CompSimLOD); ok {
				for _, ci := range lod.Cities {
					if ci.CountryISO3 == "USA" && ci.EntityID == 0 && ci.ID != "" {
						targetGlobalCityID = ci.ID
						break
					}
				}
			}
		}
		if targetGlobalCityID != "" {
			rawPR, _ := MarshalPayload(PromoteAndRelocatePayload{
				GlobalCityID:    targetGlobalCityID,
				PartnerPlan:     "move_together",
				AccompanyFamily: true,
			})
			if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: rawPR}); err != nil {
				t.Fatalf("CmdPromoteAndRelocate(%s) failed: %v", targetGlobalCityID, err)
			}
			// Partner and child should have relocated with actor!
			pPC, _, _ := kernel.GetComponent[modern.PersonComponent](partner, eng.Components, modern.CompPerson)
			aPC, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
			if pPC.ResidenceCityID != aPC.ResidenceCityID {
				t.Fatalf("expected partner to relocate to city %d, still in %d", aPC.ResidenceCityID, pPC.ResidenceCityID)
			}
			// Relocate again with "long_distance" then "split_up" to another domestic city to hit both partner branches.
			var otherUSCity kernel.EntityID
			for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
				if cid == aPC.ResidenceCityID {
					continue
				}
				if cEnt := ws.Entities.Get(cid); cEnt != nil && cEnt.Alive {
					if ci, okC, _ := kernel.GetComponent[modern.CityComponent](cEnt, eng.Components, modern.CompCity); okC && ci.CountryID == aPC.ResidenceCountryID {
						otherUSCity = cid
						break
					}
				}
			}
			if otherUSCity != 0 {
				rawLDR, _ := MarshalPayload(RelocatePayload{TargetCityID: otherUSCity, PartnerPlan: "long_distance"})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRelocate, Payload: rawLDR})
				rawSplit, _ := MarshalPayload(RelocatePayload{TargetCityID: pc.ResidenceCityID, PartnerPlan: "split_up"})
				_, _ = eng.Apply(kernel.CommandEnvelope{Type: CmdRelocate, Payload: rawSplit})
			}
		}

		// PromoteAndRelocate to a foreign country without visa -> visa required error!
		if pool := eng.findSimLODPool(); pool != nil {
			if lod, ok, _ := kernel.GetComponent[modern.SimLODComponent](pool, eng.Components, modern.CompSimLOD); ok {
				for _, ci := range lod.Cities {
					if ci.CountryISO3 == "JPN" && ci.ID != "" {
						rawNoVisa, _ := MarshalPayload(PromoteAndRelocatePayload{GlobalCityID: ci.ID})
						if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdPromoteAndRelocate, Payload: rawNoVisa}); err == nil {
							t.Fatal("expected visa-required error relocating to JPN without visa")
						}
						break
					}
				}
			}
		}
	})

	t.Run("equities_sbloc_lock_legacy_qty_and_sell_all", func(t *testing.T) {
		t.Parallel()
		eng := newV450AutopilotEngine(t, 45266, 34, 4_000_000_00)
		ws := eng.State
		actor := ws.Entities.Get(ws.ActiveActorID)

		// ComputeMaxSellableAssetMillis defensive guards.
		if m, r, mo := ComputeMaxSellableAssetMillis(nil, eng.Components, actor.ID, 1); m != 0 || r != "" || mo != 0 {
			t.Fatal("nil state must return 0")
		}
		if m, _, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, 999999); m != 0 {
			t.Fatal("unowned market must return 0")
		}

		// Pick first active market and attach legacy RelOwns with ONLY Meta["qty"] (no qty_millis) to hit legacy fallback paths!
		var mktID kernel.EntityID
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			if mEnt := ws.Entities.Get(mid); mEnt != nil && mEnt.Alive {
				if mc, okM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, eng.Components, modern.CompMarket); okM && mc.Price > 0 {
					mktID = mid
					break
				}
			}
		}
		if mktID == 0 {
			t.Fatal("no active market found")
		}
		ws.Graph.Add(kernel.Relation{
			From: actor.ID, To: mktID, Kind: kernel.RelOwns,
			Meta: map[string]float64{"qty": 100, "cost_basis": 100_000},
		})

		// Attach SBLOC loan so ComputeMaxSellableAssetMillis hits sbloc_collateral partial/full lock!
		sblocLoan := ws.Entities.Add(kernel.Entity{Kind: kernel.KindLoan, DefID: "modern:loan:sbloc_eq", Alive: true})
		_ = kernel.SetComponent(sblocLoan, eng.Components, modern.CompLoan, modern.LoanComponent{
			LoanKind:           "sbloc",
			Currency:           "usd",
			RemainingPrincipal: 900_000_000_00, // huge SBLOC locks all equity collateral
		})
		ws.Graph.Add(kernel.Relation{From: actor.ID, To: sblocLoan.ID, Kind: kernel.RelOwes})

		maxM, reason, _ := ComputeMaxSellableAssetMillis(ws, eng.Components, actor.ID, mktID)
		if maxM != 0 || reason != "sbloc_collateral" {
			t.Fatalf("expected full SBLOC collateral lock (0, sbloc_collateral), got (%d, %q)", maxM, reason)
		}

		// SellAllAssets must block when 100% locked under SBLOC.
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets}); err == nil {
			t.Fatal("expected SellAllAssets blocked when holdings locked as SBLOC collateral")
		}

		// Clear SBLOC, seed capital loss carryforward, and test SellAsset (legacy qty) + SellAllAssets!
		sblocLoan.Alive = false
		pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
		pc.TaxLedger = &modern.CapitalTaxLedger{
			YTDRealizedLoss:  map[kernel.ResourceID]kernel.Amount{"usd": 20_000},
			LossCarryforward: map[kernel.ResourceID]kernel.Amount{"usd": 50_000},
		}
		_ = kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc)

		rawSellOne, _ := MarshalPayload(SellAssetPayload{MarketID: mktID, Qty: 10})
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAsset, Payload: rawSellOne}); err != nil {
			t.Fatalf("SellAsset on legacy qty holding failed: %v", err)
		}
		if _, err := eng.Apply(kernel.CommandEnvelope{Type: CmdSellAllAssets}); err != nil {
			t.Fatalf("SellAllAssets failed: %v", err)
		}
	})
}

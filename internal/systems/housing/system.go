package housing

import (
	"fmt"
	"math"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statUnemployment kernel.StatID = "modern:stat:unemployment"
	statStress       kernel.StatID = "core:stat:stress"
)

// System simulates property valuation sync, physical wear, emergency repairs, rental vacancy,
// owner-occupied carry, commercial premises reconciliation, and annual primary lease renewals.
type System struct{}

// New returns a stateless housing simulation system.
func New() *System { return &System{} }

func (*System) Name() string        { return "housing" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires currency redenomination rescaling for all owned real estate.
func (s *System) Subscribe(bus *kernel.EventBus) {
	bus.Subscribe(modern.EventCurrencyRedenominated, s.onRedenominate)
}

func (*System) onRedenominate(ctx *kernel.TickContext, e kernel.Event) error {
	p, ok := e.Payload.(modern.CurrencyRedenominatedPayload)
	if !ok || p.Factor <= 1 {
		return nil
	}
	ws := ctx.State
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil {
			continue
		}
		pc, has, err := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
		if err != nil || !has || pc.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(pc.PurchasePrice, 1, p.Factor); mErr == nil {
			pc.PurchasePrice = maxAmount(v, 100)
		}
		if v, mErr := kernel.MulDiv(pc.CurrentValue, 1, p.Factor); mErr == nil {
			pc.CurrentValue = maxAmount(v, 100)
		}
		if v, mErr := kernel.MulDiv(pc.MonthlyRent, 1, p.Factor); mErr == nil {
			pc.MonthlyRent = v
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, pc); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	if err := s.tickProperties(ctx); err != nil {
		return err
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC {
			continue
		}
		changed := false

		// Auto-exit HousingParents if no living local parent remains for an adult.
		if pc.AgeYears >= 18 && pc.HousingMode == modern.HousingParents && !hasLivingLocalParent(ws, ctx.Components, pid, pc.ResidenceCityID) {
			pc.HousingMode = modern.HousingRoommates
			changed = true
		}

		// Annual primary residential lease renewal & coalition rent-control cap.
		if pc.PrimaryLeaseContractID != 0 {
			contract := ws.Contracts.Get(pc.PrimaryLeaseContractID)
			if contract == nil || !contract.Active {
				pc.PrimaryLeaseContractID = 0
				changed = true
			} else if pc.HousingMode != modern.HousingRent && contract.Kind == "rent" {
				contract.Active = false
				contract.ArrearsAmount = 0
				ws.Contracts.RebuildIndexes()
				pc.PrimaryLeaseContractID = 0
				changed = true
			} else if contract.ExpiresAt > 0 && ws.Clock.Tick >= contract.ExpiresAt {
				cityEnt := ws.Entities.Get(pc.ResidenceCityID)
				var ctryEnt *kernel.Entity
				var city modern.CityComponent
				var cc modern.CountryComponent
				hasGeo := false
				if cityEnt != nil {
					if ci, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okCi {
						city = ci
						if ce := ws.Entities.Get(ci.CountryID); ce != nil {
							if ccV, okCC, _ := kernel.GetComponent[modern.CountryComponent](ce, ctx.Components, modern.CompCountry); okCC {
								ctryEnt = ce
								cc = ccV
								hasGeo = true
							}
						}
					}
				}
				if hasGeo && cc.Currency == contract.Resource {
					scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					shortStay := modern.IsShortStayNomadRent(pc, ws.Clock.Tick)
					marketRent := modern.ComputeHousingMonthlyRent(scaledWage, city.RentIndex, pc.HousingMode, pc.HousingTier, false, false)
					if shortStay && (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && marketRent > 0 {
						if adj, errAdj := kernel.MulDiv(marketRent, 118, 100); errAdj == nil && adj > 0 {
							marketRent = adj
						}
					}
					if cc.RulingCoalition == modern.CoalitionPopulist || cc.RulingCoalition == modern.CoalitionStateCap {
						cpiRate := 0.02
						if ctryEnt != nil {
							cpiRate = clamp(ctryEnt.BaseStats["modern:stat:inflation"], 0.0, 0.25)
						}
						capBps := int64(math.Round((1.0 + cpiRate + 0.02) * 10_000))
						if cappedRent, errCap := kernel.MulDiv(contract.Amount, capBps, 10_000); errCap == nil && cappedRent > 0 && marketRent > cappedRent {
							marketRent = cappedRent
						}
					}
					if marketRent > 0 {
						contract.Amount = marketRent
					}
					pc.LeaseSignedRentIndex = city.RentIndex
				}
				contract.ExpiresAt = ws.Clock.Tick + 12
				pc.LeaseLockUntilTick = ws.Clock.Tick + 12
				changed = true
			}
		}

		if changed {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *System) tickProperties(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, propID := range ws.Entities.ByKind(kernel.KindProperty) {
		ent := ws.Entities.Get(propID)
		if ent == nil || !ent.Alive {
			continue
		}
		prop, has, err := kernel.GetComponent[modern.PropertyComponent](ent, ctx.Components, modern.CompProperty)
		if err != nil || !has {
			continue
		}
		cityEnt := ws.Entities.Get(prop.CityID)
		if cityEnt == nil {
			continue
		}
		city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
		if !okCi {
			continue
		}
		countryEnt := ws.Entities.Get(city.CountryID)
		if countryEnt == nil {
			continue
		}
		cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
		if !okCC || cc.HouseholdPoolID == 0 {
			continue
		}

		modern.NormalizePropertyDefaults(&prop, city.PropertyIndex)

		// 1. Reconcile stale commercial business premises occupancy.
		if prop.OccupiedByBusinessID != 0 {
			bizEnt := ws.Entities.Get(prop.OccupiedByBusinessID)
			stale := bizEnt == nil || !bizEnt.Alive
			if !stale {
				if fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bizEnt, ctx.Components, modern.CompFirm); !okF || fc.PremisesPropertyID != propID || fc.Headcount > prop.CapacityHeadcount {
					stale = true
				}
			}
			if stale {
				prop.OccupiedByBusinessID = 0
				if prop.VacantMonths < 2 {
					prop.VacantMonths = 2
				}
			}
		}

		// 2. Physical Condition wear, renovation fade, and live PropertyIndex valuation sync.
		wear := 0.22
		if !prop.IsPrimary {
			if modern.IsCommercialPropertyClass(prop.PropertyClass) {
				wear = 0.40
			} else {
				wear = 0.35
			}
		}
		prop.Condition = clamp(prop.Condition-wear, 20.0, 100.0)
		if prop.RenovationLevel > 0 {
			prop.RenovationAgeMonths++
		}
		prop.CurrentValue = modern.ComputePropertyCurrentValue(prop, city.PropertyIndex)

		var ownerID kernel.EntityID
		for _, own := range ws.Graph.Incoming(propID, kernel.RelOwns) {
			if oEnt := ws.Entities.Get(own.From); oEnt != nil && oEnt.Alive && oEnt.Kind == kernel.KindPerson {
				ownerID = own.From
				break
			}
		}
		ownerEnt := ws.Entities.Get(ownerID)

		// 3. Monthly Property Tax & Building Insurance carry (settled once per property without double charging).
		if ownerID != 0 && ownerEnt != nil && ownerEnt.Alive {
			resCcy, depthUSD := payerFXContext(ctx, ownerID, prop.Currency)
			propTax, insCost := modern.ComputeMonthlyPropertyCarry(prop.CurrentValue, cc.IncomeTaxRate, prop.PropertyClass)
			if propTax > 0 && cc.TreasuryID != 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.TreasuryID, prop.Currency, resCcy, propTax, depthUSD, "property:tax")
			}
			if insCost > 0 {
				_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, prop.Currency, resCcy, insCost, depthUSD, "property:insurance")
			}

			// 4. Rare emergency repair shock when Condition < 50; renter_home_insurance covers 80% deductible-free without cash payout.
			if prop.Condition < 50.0 {
				prob := 0.25 / 12.0
				if kernel.SplitRNG(ws.Seed, "prop_repair", propID, ws.Clock.Tick).Float64() < prob {
					rawCost := modern.ComputePropertyRepairCost(prop.CurrentValue, prop.Condition)
					ownerPays := rawCost
					if ownerEnt.Tags["property_insured"] {
						covered, _ := kernel.MulDiv(rawCost, 80, 100)
						ownerPays = rawCost - covered
					}
					if ownerPays > 0 {
						if pErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, prop.Currency, resCcy, ownerPays, depthUSD, "property:emergency_repair"); pErr == nil {
							prop.Condition = clamp(prop.Condition+30.0, 20.0, 100.0)
						}
					}
					if ownerID == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_repair", map[string]kernel.ParamValue{
							"Property": kernel.EntityParam(propID),
							"Amount":   kernel.MoneyValParam(ownerPays, prop.Currency),
						}), nil)
						ownerEnt.BaseStats[statStress] = clamp(ownerEnt.BaseStats[statStress]+4.0, 0, 100)
					}
				}
			}
		}

		// Primary residences and own-business commercial premises do not generate external tenant rent.
		if prop.IsPrimary || prop.OccupiedByBusinessID != 0 {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// 5. External Residential & Commercial Landlord Leasing & Vacancy Loop.
		unemp := countryEnt.BaseStats[statUnemployment]
		rng := kernel.SplitRNG(ws.Seed, "prop_rent", propID, ws.Clock.Tick)
		if prop.VacantMonths > 0 {
			prop.VacantMonths--
			if prop.VacantMonths == 0 {
				fillHazard := clamp(0.85-(prop.RentAskMult-1.0)*1.2-unemp*0.8, 0.20, 0.96)
				if rng.Float64() < fillHazard {
					if modern.IsCommercialPropertyClass(prop.PropertyClass) {
						prop.LeaseMonthsLeft = modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).LeaseMonths
					} else {
						prop.LeaseMonthsLeft = 12
					}
				} else {
					prop.VacantMonths = 1
				}
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		if prop.LeaseMonthsLeft > 0 {
			prop.LeaseMonthsLeft--
		} else {
			// Lease renewal turnover / vacancy exposure weighted by RentAskMult & Condition & CRE sector exposure.
			vacProb := 0.03 + unemp*0.35 + math.Max(0, prop.RentAskMult-1.0)*0.40
			if prop.RentAskMult < 1.0 {
				vacProb = math.Max(0.015, vacProb-(1.0-prop.RentAskMult)*0.15)
			}
			if prop.Condition < 50.0 {
				vacProb *= 1.8
			}
			if prop.PropertyClass == modern.PropClassRetail {
				vacProb *= 1.35
			}
			if _, mr, okMR := modern.FindMacroRegime(ws, ctx.Components); okMR {
				if _, hasBust := modern.HasActiveShock(mr, modern.ShockHousingBust, city.CountryID); hasBust {
					vacProb += 0.05
				}
				if _, hasTW := modern.HasActiveShock(mr, modern.ShockTradeWar, city.CountryID); hasTW && prop.PropertyClass == modern.PropClassWarehouse {
					vacProb += 0.04
				}
			}
			if rng.Float64() < clamp(vacProb, 0.015, 0.45) {
				prop.VacantMonths = 2
				if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
					return err
				}
				continue
			}
			if modern.IsCommercialPropertyClass(prop.PropertyClass) {
				prop.LeaseMonthsLeft = modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).LeaseMonths
			} else {
				prop.LeaseMonthsLeft = 12
			}
		}

		baseRent := prop.MonthlyRent
		if baseRent <= 0 {
			bps := int64(math.Round(45.0 * clamp(city.RentIndex, 0.4, 5.0)))
			baseRent, _ = kernel.MulDiv(prop.PurchasePrice, bps, 10_000)
		}
		adjMult := clamp(prop.RentAskMult, 0.85, 1.15) * modern.PropertyRenovationRentMult(prop.Condition, prop.RenovationLevel, prop.RenovationAgeMonths)
		effRent, _ := kernel.MulDiv(baseRent, int64(math.Round(adjMult*10_000)), 10_000)
		if prop.ManagedByAgency && effRent > 0 {
			effRent, _ = kernel.MulDiv(effRent, 90, 100)
		}
		if effRent > 0 && ownerID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ownerID, prop.Currency, effRent, "property:rent", true)
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
			return err
		}
	}
	return nil
}

func payerFXContext(ctx *kernel.TickContext, payerID kernel.EntityID, fallback kernel.ResourceID) (kernel.ResourceID, kernel.Amount) {
	ws := ctx.State
	ent := ws.Entities.Get(payerID)
	if ent != nil && ent.Kind == kernel.KindPerson {
		if pc, ok, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson); err == nil && ok {
			if countryEnt := ws.Entities.Get(pc.ResidenceCountryID); countryEnt != nil {
				if cc, hasCC, cErr := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry); cErr == nil && hasCC {
					var depth kernel.Amount = 1_000_000_000
					if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
						if ci, hasCi, ciErr := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); ciErr == nil && hasCi && ci.MonthlyDepthUSD > 0 {
							depth = ci.MonthlyDepthUSD
						}
					}
					return cc.Currency, depth
				}
			}
		}
	}
	return fallback, 1_000_000_000
}

func hasLivingLocalParent(ws *kernel.WorldState, reg *kernel.ComponentRegistry, pid, cityID kernel.EntityID) bool {
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if ppc, ok, _ := kernel.GetComponent[modern.PersonComponent](pEnt, reg, modern.CompPerson); ok && ppc.ResidenceCityID == cityID && edge.Strength >= 45 {
			return true
		}
	}
	return false
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
}

func (s *System) String() string { return fmt.Sprintf("system(%s)", s.Name()) }

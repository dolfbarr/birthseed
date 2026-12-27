package housing

import (
	"fmt"
	"math"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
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
		if pc.TaxArrears > 0 {
			if v, mErr := kernel.MulDiv(pc.TaxArrears, 1, p.Factor); mErr == nil {
				pc.TaxArrears = v
			}
		}
		if pc.MarketValueBasis > 0 {
			if v, mErr := kernel.MulDiv(pc.MarketValueBasis, 1, p.Factor); mErr == nil {
				pc.MarketValueBasis = maxAmount(v, 100)
			}
		}
		if pc.PurchaseStampDuty > 0 {
			if v, mErr := kernel.MulDiv(pc.PurchaseStampDuty, 1, p.Factor); mErr == nil {
				pc.PurchaseStampDuty = v
			}
		}
		if pc.RenovationCostBasis > 0 {
			if v, mErr := kernel.MulDiv(pc.RenovationCostBasis, 1, p.Factor); mErr == nil {
				pc.RenovationCostBasis = v
			}
		}
		if pc.Development != nil {
			if pc.Development.HardBudget > 0 {
				if v, mErr := kernel.MulDiv(pc.Development.HardBudget, 1, p.Factor); mErr == nil {
					pc.Development.HardBudget = maxAmount(v, 1)
				}
			}
			if pc.Development.SpentSoFar > 0 {
				if v, mErr := kernel.MulDiv(pc.Development.SpentSoFar, 1, p.Factor); mErr == nil {
					pc.Development.SpentSoFar = v
				}
			}
			if pc.Development.MonthlyDraw > 0 {
				if v, mErr := kernel.MulDiv(pc.Development.MonthlyDraw, 1, p.Factor); mErr == nil {
					pc.Development.MonthlyDraw = v
				}
			}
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
		pcPtr, hasPC, err := kernel.BorrowComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC {
			continue
		}
		needPrivCheck := pid == ws.ActiveActorID && pcPtr.AgeYears >= 18 && !pcPtr.PrivatizationOffered &&
			pcPtr.HousingMode != modern.HousingOwnedPrimary && ws.Clock.Calendar.StartYear < 2000 && len(ws.PendingInterrupts) == 0
		if (pcPtr.AgeYears < 18 || pcPtr.HousingMode != modern.HousingParents) && pcPtr.PrimaryLeaseContractID == 0 && !needPrivCheck {
			continue
		}
		pc := *pcPtr
		changed := false

		// v2.18.0 H4: One-shot 1991-1996 ex-USSR voucher / 1998-2002 China danwei housing privatization interrupt.
		if needPrivCheck {
			if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
				if rCC, okRC, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); okRC {
					var settTier string
					if ciEnt := ws.Entities.Get(pc.ResidenceCityID); ciEnt != nil {
						if rCi, okCi, _ := kernel.BorrowComponent[modern.CityComponent](ciEnt, ctx.Components, modern.CompCity); okCi {
							settTier = rCi.SettlementTier
						}
					}
					if privKind := modern.HistoricalPrivatizationKind(rCC.ISO3, ws.Clock.Year(ws.Clock.Tick), ws.Clock.Calendar.StartYear, settTier); privKind != "" {
						pc.PrivatizationOffered = true
						changed = true
						stID := "v2180_housing_privatization_ussr_1991"
						titleKey := "modern.story.v2180_priv_ussr.title"
						bodyKey := "modern.story.v2180_priv_ussr.body"
						if privKind == "china_1998" {
							stID = "v2180_housing_privatization_china_1998"
							titleKey = "modern.story.v2180_priv_china.title"
							bodyKey = "modern.story.v2180_priv_china.body"
						}
						ws.EnqueueInterrupt(kernel.PendingInterrupt{
							ID:         fmt.Sprintf("intr_%s_%d", stID, ws.Clock.Tick),
							StoryletID: stID,
							Tick:       ws.Clock.Tick,
							PhaseOrder: 44,
							EventSeq:   ws.NextEventSeq(),
							Title:      kernel.NewTextRef(titleKey, nil),
							Body:       kernel.NewTextRef(bodyKey, map[string]kernel.ParamValue{"City": kernel.EntityParam(pc.ResidenceCityID)}),
							Choices: []kernel.InterruptChoice{
								{ID: "claim_privatized_flat", Label: kernel.NewTextRef("modern.story.v2180_priv.choice_claim", nil)},
								{ID: "decline_privatization", Label: kernel.NewTextRef("modern.story.v2180_priv.choice_decline", nil)},
							},
						})
					}
				}
			}
		}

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
				if pc.LeaseDepositHeld > 0 {
					refundPool := contract.Payee
					if resCtry := ws.Entities.Get(pc.ResidenceCountryID); resCtry != nil {
						if rcc, okRC, _ := kernel.GetComponent[modern.CountryComponent](resCtry, ctx.Components, modern.CompCountry); okRC && rcc.HouseholdPoolID != 0 {
							refundPool = rcc.HouseholdPoolID
						}
					}
					leaseCcy := contract.Resource
					if leaseCcy != "" && refundPool != 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, refundPool, pid, leaseCcy, pc.LeaseDepositHeld, "housing:deposit_refund", true)
					}
					pc.LeaseDepositHeld = 0
				}
				pc.LeaseLockUntilTick = 0
				pc.PrimaryLeaseContractID = 0
				changed = true
			} else if pc.HousingMode == modern.HousingRent && contract.Kind == "rent" {
				// UP-17: Sync spousal/cohabiting rent splitting (-35%) dynamically onto active signed leases.
				sharedNow := modern.HasSharedHousingPartner(ws, ctx.Components, pid, pc.ResidenceCityID)
				if sharedNow && !pc.LeaseSharedSplitApplied && contract.Amount > 50 {
					if splitAmt, errS := kernel.MulDiv(contract.Amount, 6500, 10_000); errS == nil {
						if splitAmt < 50 {
							splitAmt = 50
						}
						contract.Amount = splitAmt
						pc.LeaseSharedSplitApplied = true
						changed = true
					}
				} else if !sharedNow && pc.LeaseSharedSplitApplied && contract.Amount > 0 {
					if fullAmt, errF := kernel.MulDiv(contract.Amount, 10_000, 6500); errF == nil && fullAmt > contract.Amount {
						contract.Amount = fullAmt
						pc.LeaseSharedSplitApplied = false
						changed = true
					}
				}
			}
			if contract != nil && contract.Active && contract.ExpiresAt > 0 && ws.Clock.Tick >= contract.ExpiresAt {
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
					if pc.CommuteZone != "" && marketRent > 0 {
						cEff := modern.ComputeCommuteEffects(pc.CommuteMode, pc.CommuteZone, false)
						if cEff.RentMult > 0 && math.Abs(cEff.RentMult-1.0) > 0.001 {
							marketRent = kernel.Amount(math.Round(float64(marketRent) * cEff.RentMult))
						}
					}
					if shortStay && (pc.HousingMode == modern.HousingRent || pc.HousingMode == modern.HousingRoommates) && marketRent > 0 {
						if adj, errAdj := kernel.MulDiv(marketRent, 118, 100); errAdj == nil && adj > 0 {
							marketRent = adj
						}
					}
					sharedRenew := modern.HasSharedHousingPartner(ws, ctx.Components, pid, pc.ResidenceCityID)
					if sharedRenew && marketRent > 50 {
						if splitRent, errS := kernel.MulDiv(marketRent, 6500, 10_000); errS == nil {
							marketRent = max(splitRent, 50)
						}
					}
					if cc.RulingCoalition == modern.CoalitionPopulist || cc.RulingCoalition == modern.CoalitionStateCap {
						cpiRate := 0.02
						if ctryEnt != nil {
							cpiRate = kernel.Clamp(ctryEnt.BaseStats["modern:stat:inflation"], 0.0, 0.25)
						}
						capBps := int64(math.Round((1.0 + cpiRate + 0.02) * 10_000))
						if cappedRent, errCap := kernel.MulDiv(contract.Amount, capBps, 10_000); errCap == nil && cappedRent > 0 && marketRent > cappedRent {
							marketRent = cappedRent
						}
					}
					if marketRent > 0 {
						contract.Amount = marketRent
						pc.LeaseSharedSplitApplied = sharedRenew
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

		var ownerID kernel.EntityID
		for _, own := range ws.Graph.Incoming(propID, kernel.RelOwns) {
			if oEnt := ws.Entities.Get(own.From); oEnt != nil && oEnt.Alive && oEnt.Kind == kernel.KindPerson {
				ownerID = own.From
				break
			}
		}
		ownerEnt := ws.Entities.Get(ownerID)

		// 1b. Timed renovation lock completion & value realization (v0.20.4).
		if prop.PendingRenovationLevel > 0 && ws.Clock.Tick >= prop.RenovationLockUntil {
			prop.RenovationLevel = prop.PendingRenovationLevel
			prop.PendingRenovationLevel = 0
			prop.RenovationLockUntil = 0
			prop.RenovationAgeMonths = 0
			prop.RenovationOverrunFired = false
			minCond := 95.0
			if prop.RenovationLevel >= 2 {
				minCond = 100.0
			}
			if prop.Condition < minCond {
				prop.Condition = minCond
			}
			restored := prop.SavedUseMode
			if restored == "" {
				if modern.IsCommercialPropertyClass(prop.PropertyClass) {
					restored = modern.PropUseCommercialRent
				} else if prop.IsPrimary {
					restored = modern.PropUsePrimary
				} else {
					restored = modern.PropUseRental
				}
			}
			prop.UseMode = restored
			prop.SavedUseMode = ""
			prop.UseMode = modern.NormalizePropertyUseMode(prop)
			prop.IsPrimary = prop.UseMode == modern.PropUsePrimary
			if prop.VacantMonths > 1 {
				prop.VacantMonths = 1
			}
			if ownerID == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_renovated", map[string]kernel.ParamValue{
					"Property": kernel.EntityParam(propID),
				}), nil)
			}
		}

		// 1c. v1.4.0 Ground-up land development permitting & construction milestone ticks.
		if prop.Development != nil && ownerID != 0 {
			dev := prop.Development
			switch dev.Phase {
			case modern.LandDevPhasePermitting:
				if ws.Clock.Tick >= dev.PhaseEndTick {
					spec, okSpec := modern.ComputeLandDevSpec(prop.PropertyTier, dev.TargetClass, dev.TargetTier, prop.CurrentValue, prop.RezonedBonusBps)
					buildMo := 16
					if okSpec && spec.BuildMonths > 0 {
						buildMo = spec.BuildMonths
					}
					dev.Phase = modern.LandDevPhaseConstruction
					dev.PhaseEndTick = ws.Clock.Tick + kernel.Tick(buildMo)
					if dev.MonthlyDraw <= 0 && dev.HardBudget > 0 {
						dev.MonthlyDraw = maxAmount(100, dev.HardBudget/kernel.Amount(buildMo))
					}
				}
			case modern.LandDevPhaseConstruction:
				drawAmt := dev.MonthlyDraw
				if drawAmt > 0 && cc.HouseholdPoolID != 0 {
					paid := false
					if dev.ConstructionLoan != 0 {
						// Funded via construction loan draw from HouseholdPoolID (incrementing loan principal).
						if clEnt := ws.Entities.Get(dev.ConstructionLoan); clEnt != nil && clEnt.Alive {
							if clc, okCL, _ := kernel.GetComponent[modern.LoanComponent](clEnt, ctx.Components, modern.CompLoan); okCL && clc.RemainingPrincipal+drawAmt <= clc.CreditLimit {
								clc.RemainingPrincipal += drawAmt
								clc.OriginalPrincipal += drawAmt
								if clc.ContractID != 0 && ws.Contracts != nil {
									if ccTr := ws.Contracts.Get(clc.ContractID); ccTr != nil {
										ccTr.Amount = modern.MonthlyLoanInterest(clc.RemainingPrincipal, clc.AnnualRate)
									}
								}
								_ = kernel.SetComponent(clEnt, ctx.Components, modern.CompLoan, clc)
								dev.SpentSoFar += drawAmt
								paid = true
							}
						}
					}
					if !paid {
						if err := ws.Ledger.Transfer(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, prop.Currency, drawAmt, "property:construction_draw", false); err == nil {
							dev.SpentSoFar += drawAmt
							paid = true
						}
					}
					if !paid {
						// Pause completion by 1 month on funding shortfall.
						dev.PhaseEndTick++
					}
				}
				// Inflation/energy overrun risk (20% per half-year if CPI > 6% or ShockEnergy active).
				_, mrDev, _ := modern.FindMacroRegime(ws, ctx.Components)
				_, hasEnergy := modern.HasActiveShock(mrDev, modern.ShockEnergy, city.CountryID)
				if ws.Clock.Tick%6 == 0 && (countryEnt.BaseStats["modern:stat:inflation"] > 0.06 || hasEnergy) && dev.OverrunCount < 2 {
					if kernel.SplitRNG(ws.Seed, "land_dev_overrun", propID, ws.Clock.Tick).Float64() < 0.20 {
						if add, aErr := kernel.MulDiv(dev.HardBudget, 1200, 10_000); aErr == nil && add > 0 {
							dev.HardBudget += add
							dev.MonthlyDraw += maxAmount(100, add/6)
							dev.OverrunCount++
						}
					}
				}
				// Completion: convert land parcel into finished residential/multifamily/commercial asset.
				if ws.Clock.Tick >= dev.PhaseEndTick {
					spec, okSpec := modern.ComputeLandDevSpec(prop.PropertyTier, dev.TargetClass, dev.TargetTier, prop.CurrentValue, prop.RezonedBonusBps)
					marginBps := int64(12400)
					if okSpec {
						marginBps = spec.DevMarginBps
						prop.TotalUnits = spec.TotalUnits
						prop.CapacityHeadcount = spec.CapacityHeadcount
					}
					if countryEnt.BaseStats["modern:stat:gdp_growth"] < 0 {
						marginBps -= 800
					}
					landBasis := prop.MarketValueBasis
					if landBasis <= 0 {
						landBasis = prop.PurchasePrice
					}
					totalCost := landBasis + dev.SpentSoFar
					prop.PropertyClass = dev.TargetClass
					prop.PropertyTier = dev.TargetTier
					prop.PurchasePrice += dev.SpentSoFar
					if completedVal, cErr := kernel.MulDiv(totalCost, marginBps, 10_000); cErr == nil && completedVal > 0 {
						prop.MarketValueBasis = completedVal
						prop.CurrentValue = completedVal
					}
					prop.Condition = 100.0
					prop.VacantMonths = 2
					if modern.IsCommercialPropertyClass(prop.PropertyClass) {
						prop.UseMode = modern.PropUseCommercialRent
					} else {
						prop.UseMode = modern.PropUseRental
					}
					// Convert construction loan to permanent 20y mortgage if present.
					if dev.ConstructionLoan != 0 {
						if clEnt := ws.Entities.Get(dev.ConstructionLoan); clEnt != nil && clEnt.Alive {
							if clc, okCL, _ := kernel.GetComponent[modern.LoanComponent](clEnt, ctx.Components, modern.CompLoan); okCL && clc.RemainingPrincipal > 0 {
								clc.LoanKind = modern.LoanKindMortgage
								clc.LienRank = 1
								clc.TermMonths = 240
								clc.RemainingMonths = 240
								if clc.ContractID != 0 && ws.Contracts != nil {
									if ccTr := ws.Contracts.Get(clc.ContractID); ccTr != nil {
										ccTr.Kind = "mortgage"
										ccTr.Amount = modern.AmortizedMonthlyPayment(clc.RemainingPrincipal, clc.AnnualRate, 240)
									}
								}
								_ = kernel.SetComponent(clEnt, ctx.Components, modern.CompLoan, clc)
								prop.LoanEntityID = clEnt.ID
							}
						}
					}
					prop.Development = nil
					if ownerID == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.land_dev_completed", map[string]kernel.ParamValue{
							"Property": kernel.EntityParam(propID),
						}), nil)
					}
				}
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// 2. Biological timber growth, class-aware wear, renovation fade, and live valuation sync.
		if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
			bio := modern.LookupLandAgriSpec(prop.PropertyTier).MonthlyBioGrowthBps
			if bio > 0 && prop.BiologicalGrowthBps < 12_000 {
				prop.BiologicalGrowthBps += bio
			}
		}
		wearFloor := 20.0
		wear := 0.22
		switch {
		case prop.UseMode == modern.PropUseRenovating || (prop.PendingRenovationLevel > 0 && ws.Clock.Tick < prop.RenovationLockUntil):
			wear = 0.0
		case modern.IsLandAgriPropertyClass(prop.PropertyClass):
			wear = 0.05
			wearFloor = 70.0
		case prop.UseMode == modern.PropUseVacation:
			if prop.ManagedByAgency {
				wear = 0.30
			} else {
				wear = 0.15
			}
		case !prop.IsPrimary:
			if modern.IsCommercialPropertyClass(prop.PropertyClass) || modern.IsMultifamilyPropertyClass(prop.PropertyClass) {
				wear = 0.40
			} else {
				wear = 0.35
			}
		}
		if wear > 0 {
			prop.Condition = kernel.Clamp(prop.Condition-wear, wearFloor, 100.0)
		}
		if prop.RenovationLevel > 0 && prop.UseMode != modern.PropUseRenovating {
			prop.RenovationAgeMonths++
		}
		prop.CurrentValue = modern.ComputePropertyCurrentValueWithCPI(prop, city.PropertyIndex, cc.CPIIndex)

		// 3. Monthly Property Tax (with TaxArrears tracking) & Building Insurance carry (settled once per property).
		if ownerID != 0 && ownerEnt != nil && ownerEnt.Alive {
			resCcy, depthUSD := payerFXContext(ctx, ownerID, prop.Currency)
			if prop.TaxArrears > 0 && cc.TreasuryID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.TreasuryID, prop.Currency, resCcy, prop.TaxArrears, depthUSD, "property:tax_arrears"); err == nil {
					prop.TaxArrears = 0
				}
			}
			propTax, insCost := modern.ComputeMonthlyPropertyCarryForCountry(prop.CurrentValue, cc.ISO3, cc.Region, cc.IncomeTaxRate, prop.PropertyClass)
			if propTax > 0 && cc.TreasuryID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.TreasuryID, prop.Currency, resCcy, propTax, depthUSD, "property:tax"); err != nil {
					prop.TaxArrears += propTax
				}
			}
			if insCost > 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, prop.Currency, resCcy, insCost, depthUSD, "property:insurance"); err != nil {
					prop.InsuranceLapsed = true
				} else {
					prop.InsuranceLapsed = false
				}
			}

			// 4. v2.18.0 H5/H4: Smooth Weibull property wear-out hazard (replacing Condition < 50 cliff)
			// plus everyday owner-occupied home emergencies (boiler/roof/mold/break-in/HOA).
			if !modern.IsLandAgriPropertyClass(prop.PropertyClass) && prop.UseMode != modern.PropUseRenovating {
				crisisMult := 1.0
				if ownerEnt != nil {
					if opc, hasOPC, _ := kernel.GetComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); hasOPC {
						crisisMult = modern.CrisisHazardMultiplier(opc.CrisisAdaptation)
					}
				}
				ageMo := int(ws.Clock.Tick - prop.AcquiredTick)
				if ageMo < 0 {
					ageMo = 0
				}
				prob := modern.WeibullPropertyFailureProb(prop.Condition, ageMo, crisisMult)
				if kernel.SplitRNG(ws.Seed, "prop_repair", propID, ws.Clock.Tick).Float64() < prob {
					var rawCost kernel.Amount
					var condRecovery float64
					var stressAdd float64
					isOwnerHome := prop.UseMode == modern.PropUsePrimary && prop.Condition >= 55.0
					if isOwnerHome {
						emSpec := modern.PickOwnerHomeEmergency(kernel.SplitRNG(ws.Seed, "owner_home_em", propID, ws.Clock.Tick))
						rawCost = kernel.Amount(math.Round(float64(prop.CurrentValue) * emSpec.CostFracVal))
						if rawCost < 15_000 {
							rawCost = 15_000
						}
						prop.Condition = kernel.Clamp(prop.Condition-emSpec.ConditionHit, 20.0, 100.0)
						condRecovery = emSpec.ConditionHit
						stressAdd = emSpec.StressHit
						if ownerEnt.Tags["property_insured"] && !prop.InsuranceLapsed && emSpec.Insurable {
							covered, _ := kernel.MulDiv(rawCost, 80, 100)
							rawCost -= covered
						}
					} else {
						rawCost = modern.ComputePropertyRepairCost(prop.CurrentValue, prop.Condition)
						condRecovery = 30.0
						stressAdd = 4.0
						if ownerEnt.Tags["property_insured"] && !prop.InsuranceLapsed {
							covered, _ := kernel.MulDiv(rawCost, 80, 100)
							rawCost -= covered
						}
					}
					if ownerEnt != nil {
						if hobOwn, hasHobOwn, _ := kernel.GetComponent[modern.HobbiesComponent](ownerEnt, ctx.Components, modern.CompHobbies); hasHobOwn {
							if diyDisc := modern.HobbyDIYMaintenanceDiscount(&hobOwn); diyDisc > 0 && rawCost > 0 {
								if saved, dErr := kernel.MulDiv(rawCost, int64(math.Round(diyDisc*10_000)), 10_000); dErr == nil && saved > 0 && saved < rawCost {
									rawCost -= saved
								}
							}
						}
					}
					ownerPays := rawCost
					if ownerPays > 0 {
						if pErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ownerID, cc.HouseholdPoolID, prop.Currency, resCcy, ownerPays, depthUSD, "property:emergency_repair"); pErr == nil {
							prop.Condition = kernel.Clamp(prop.Condition+condRecovery, 20.0, 100.0)
						}
					}
					if ownerID == ws.ActiveActorID {
						ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.property_repair", map[string]kernel.ParamValue{
							"Property": kernel.EntityParam(propID),
							"Amount":   kernel.MoneyValParam(ownerPays, prop.Currency),
						}), nil)
						ownerEnt.BaseStats[statStress] = kernel.Clamp(ownerEnt.BaseStats[statStress]+stressAdd, 0, 100)
					}
				}
			}
		}

		// 4b. Active construction permit/overrun storylet check during timed renovation locks.
		if ownerID == ws.ActiveActorID && prop.PendingRenovationLevel > 0 && ws.Clock.Tick < prop.RenovationLockUntil && !prop.RenovationOverrunFired && len(ws.PendingInterrupts) == 0 {
			if kernel.SplitRNG(ws.Seed, "prop_reno_overrun", propID, ws.Clock.Tick).Float64() < 0.18 {
				prop.RenovationOverrunFired = true
				ws.EnqueueInterrupt(kernel.PendingInterrupt{
					ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletRERenoPermitOverrun, propID, ws.Clock.Tick),
					StoryletID: modern.StoryletRERenoPermitOverrun,
					Tick:       ws.Clock.Tick,
					PhaseOrder: 43,
					EventSeq:   ws.NextEventSeq(),
					TargetID:   propID,
					Title: kernel.NewTextRef("modern.story.re_renovation_permit_overrun.title", map[string]kernel.ParamValue{
						"Property": kernel.EntityParam(propID),
					}),
					Body: kernel.NewTextRef("modern.story.re_renovation_permit_overrun.body", map[string]kernel.ParamValue{
						"Property": kernel.EntityParam(propID),
						"City":     kernel.EntityParam(prop.CityID),
					}),
					Choices: []kernel.InterruptChoice{
						{ID: "delay_permits", Label: kernel.NewTextRef("modern.story.re_renovation_permit_overrun.choice_delay", nil)},
						{ID: "pay_expedite", Label: kernel.NewTextRef("modern.story.re_renovation_permit_overrun.choice_expedite", nil)},
						{ID: "cut_corners", Label: kernel.NewTextRef("modern.story.re_renovation_permit_overrun.choice_corners", nil)},
					},
				})
			}
		}

		// Primary residences, own-business commercial premises, and properties mid-renovation do not generate external tenant rent.
		if prop.IsPrimary || prop.UseMode == modern.PropUsePrimary || prop.OccupiedByBusinessID != 0 ||
			prop.UseMode == modern.PropUseRenovating || (prop.PendingRenovationLevel > 0 && ws.Clock.Tick < prop.RenovationLockUntil) {
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		transferRentSplit := func(totalRent kernel.Amount) {
			if totalRent <= 0 || ownerID == 0 {
				return
			}
			ownerPart := totalRent
			if prop.CoOwnerID != 0 && prop.CoOwnerShareBps > 0 && prop.CoOwnerShareBps < 10_000 {
				if coEnt := ws.Entities.Get(prop.CoOwnerID); coEnt != nil && coEnt.Alive {
					if coShare, mErr := kernel.MulDiv(totalRent, prop.CoOwnerShareBps, 10_000); mErr == nil && coShare > 0 {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, prop.CoOwnerID, prop.Currency, coShare, "property:rent_co_owner", true)
						if coEnt.Kind == kernel.KindPerson {
							if cpc, okC, _ := kernel.BorrowComponent[modern.PersonComponent](coEnt, ctx.Components, modern.CompPerson); okC {
								modern.WithholdIncomeTaxWithReason(ws, ctx.Components, prop.CoOwnerID, *cpc, prop.Currency, coShare, false, city.CountryID, "tax:passive_income")
							}
						}
						ownerPart -= coShare
					}
				}
			}
			if ownerPart > 0 {
				if prop.FrozenByCountryID != 0 {
					capPoolID := modern.FindCapitalMarketsPoolID(ws)
					if capPoolID != 0 && capPoolID != cc.HouseholdPoolID {
						_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, capPoolID, prop.Currency, ownerPart, "sanctions:escrow_accrual", true)
					}
					if ownerEnt != nil && ownerEnt.Alive {
						if opc, okP, _ := kernel.GetComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
							if opc.FrozenEscrowByCcy == nil {
								opc.FrozenEscrowByCcy = make(map[kernel.ResourceID]kernel.Amount)
							}
							opc.FrozenEscrowByCcy[prop.Currency] += ownerPart
							_ = kernel.SetComponent(ownerEnt, ctx.Components, modern.CompPerson, opc)
						}
					}
				} else {
					_ = ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ownerID, prop.Currency, ownerPart, "property:rent", true)
					if ownerEnt != nil && ownerEnt.Alive && ownerEnt.Kind == kernel.KindPerson {
						if opc, okP, _ := kernel.BorrowComponent[modern.PersonComponent](ownerEnt, ctx.Components, modern.CompPerson); okP {
							modern.WithholdIncomeTaxWithReason(ws, ctx.Components, ownerID, *opc, prop.Currency, ownerPart, false, city.CountryID, "tax:passive_income")
						}
					}
				}
			}
		}

		computeBaseRent := func() kernel.Amount {
			br := prop.MonthlyRent
			if br <= 0 {
				if modern.IsMultifamilyPropertyClass(prop.PropertyClass) {
					scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					_, br, _, _ = modern.EstimatePropertyMarketQuote(scaledW, city.RentIndex, city.PropertyIndex, prop.PropertyClass, prop.PropertyTier)
				} else if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
					scaledW := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
					_, br, _, _ = modern.EstimatePropertyMarketQuote(scaledW, city.RentIndex, city.PropertyIndex, prop.PropertyClass, prop.PropertyTier)
				} else {
					bps := int64(math.Round(45.0 * kernel.Clamp(city.RentIndex, 0.4, 5.0)))
					br, _ = kernel.MulDiv(prop.PurchasePrice, bps, 10_000)
				}
			}
			adjMult := kernel.Clamp(prop.RentAskMult, 0.85, 1.15) * modern.PropertyRenovationRentMult(prop.Condition, prop.RenovationLevel, prop.RenovationAgeMonths)
			eff, _ := kernel.MulDiv(br, int64(math.Round(adjMult*10_000)), 10_000)
			// v2.17.0 G3: Cash-crop / cropland revenues scale dynamically (±15-25%) with live commodity cycles.
			if prop.PropertyClass == modern.PropClassLandAgri && prop.PropertyTier == modern.LandGradeCropland && eff > 0 {
				eff = modern.ApplyCommodityCycleToAmount(eff, modern.CommodityCycleMultiplier(ws, ctx.Components, city.CountryID))
			}
			if prop.ManagedByAgency && eff > 0 {
				eff, _ = kernel.MulDiv(eff, 90, 100)
			}
			return eff
		}

		// 4c. Vacation Home & Explicit Short-Term Rental (PropUseShortTermRental) Mode (v2.18.0 H4 / V2230 §3).
		if prop.UseMode == modern.PropUseVacation || prop.UseMode == modern.PropUseShortTermRental {
			if prop.UseMode == modern.PropUseShortTermRental || prop.ManagedByAgency {
				effRent := computeBaseRent()
				// Seasonal STR yield: explicit STR earns higher occupancy (58% gross * 85% after platform fee); vacation agency earns 45%*85%.
				// Modulate slightly by city seasonal peak (summer/holiday months).
				calMo := ws.Clock.SubUnit(ws.Clock.Tick)
				seasonMult := int64(100)
				switch calMo {
				case 6, 7, 8, 12:
					seasonMult = 120
				case 1, 2, 11:
					seasonMult = 82
				}
				occPct := int64(45)
				if prop.UseMode == modern.PropUseShortTermRental {
					occPct = 58
				}
				strNet, _ := kernel.MulDiv(effRent, occPct*85*seasonMult, 1_000_000)
				transferRentSplit(strNet)
				if ownerID == ws.ActiveActorID && ws.Clock.Tick >= prop.EventCooldownUntil && len(ws.PendingInterrupts) == 0 {
					strProb := modern.AnnualToTickHazard(0.04, 12)
					if prop.UseMode == modern.PropUseShortTermRental {
						strProb = modern.AnnualToTickHazard(0.06, 12)
					}
					if kernel.SplitRNG(ws.Seed, "prop_str_reg", propID, ws.Clock.Tick).Float64() < strProb {
						prop.EventCooldownUntil = ws.Clock.Tick + 36
						enqueuePropertyStoryInterrupt(
							ws, propID, modern.StoryletREVocationSTRReg, 44,
							kernel.NewTextRef("modern.story.re_vacation_str_regulation.title", map[string]kernel.ParamValue{
								"Property": kernel.EntityParam(propID),
							}),
							kernel.NewTextRef("modern.story.re_vacation_str_regulation.body", map[string]kernel.ParamValue{
								"Property": kernel.EntityParam(propID),
								"City":     kernel.EntityParam(prop.CityID),
							}),
							[]kernel.InterruptChoice{
								{ID: "convert_long_term", Label: kernel.NewTextRef("modern.story.re_vacation_str_regulation.choice_ltr", nil)},
								{ID: "register_str_license", Label: kernel.NewTextRef("modern.story.re_vacation_str_regulation.choice_license", nil)},
								{ID: "private_retreat_only", Label: kernel.NewTextRef("modern.story.re_vacation_str_regulation.choice_private", nil)},
							},
						)
					}
				}
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// 4d. Active non-paying tenant eviction dispute suspends rent up to a 4m safety timeout.
		if prop.TenantEvictionActive {
			prop.TenantArrearsMonths++
			if prop.TenantArrearsMonths >= 4 {
				prop.TenantEvictionActive = false
				prop.TenantArrearsMonths = 0
				prop.VacantMonths = 2
				prop.Condition = kernel.Clamp(prop.Condition-6.0, 20.0, 100.0)
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// Distressed unrepaired property (<45% condition) cannot place tenants until repaired/renovated.
		if prop.DistressedPurchase && prop.RenovationLevel == 0 && prop.Condition < 45.0 {
			if prop.VacantMonths < 1 {
				prop.VacantMonths = 1
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
				return err
			}
			continue
		}

		// 5. External Multifamily Partial-Occupancy vs Residential / Commercial / Agri Leasing Loop.
		unemp := countryEnt.BaseStats[statUnemployment]
		rng := kernel.SplitRNG(ws.Seed, "prop_rent", propID, ws.Clock.Tick)
		var hasBust, hasTW, hasCredit bool
		if _, mr, okMR := modern.FindMacroRegime(ws, ctx.Components); okMR {
			_, hasBust = modern.HasActiveShock(mr, modern.ShockHousingBust, city.CountryID)
			_, hasTW = modern.HasActiveShock(mr, modern.ShockTradeWar, city.CountryID)
			_, hasCredit = modern.HasActiveShock(mr, modern.ShockCreditCrisis, city.CountryID)
		}

		// v2.18.0 V2230 §2.6: Couple landlord fill rates & multifamily occupancy to endogenous city.HousingVacancyRate.
		cityVac := city.HousingVacancyRate
		if cityVac <= 0 {
			cityVac = 0.06
		}
		if modern.IsMultifamilyPropertyClass(prop.PropertyClass) && prop.TotalUnits > 0 {
			vacRate := cityVac + kernel.Clamp(unemp, 0, 0.35)*0.25 + math.Max(prop.RentAskMult-1.0, 0)*0.25
			if hasBust {
				vacRate += 0.05
			}
			if prop.Condition < 50.0 {
				vacRate += 0.06
			}
			vacRate = kernel.Clamp(vacRate, 0.02, 0.35)
			baseOcc := prop.TotalUnits - int(math.Round(float64(prop.TotalUnits)*vacRate))
			jitter := rng.IntN(3) - 1
			occ := min(max(baseOcc+jitter, max(1, prop.TotalUnits/2)), prop.TotalUnits)
			prop.OccupiedUnits = occ
			effRent := computeBaseRent()
			if occ < prop.TotalUnits {
				effRent, _ = kernel.MulDiv(effRent, int64(occ), int64(prop.TotalUnits))
			}
			transferRentSplit(effRent)
		} else {
			if prop.VacantMonths > 0 {
				prop.VacantMonths--
				if prop.VacantMonths == 0 {
					fillHazard := kernel.Clamp(0.88-(prop.RentAskMult-1.0)*1.2-unemp*0.6-(cityVac-0.06)*2.2, 0.20, 0.96)
					if rng.Float64() < fillHazard {
						if modern.IsCommercialPropertyClass(prop.PropertyClass) {
							prop.LeaseMonthsLeft = modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).LeaseMonths
						} else if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
							prop.LeaseMonthsLeft = modern.LookupLandAgriSpec(prop.PropertyTier).LeaseMonths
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
				vacProb := modern.ComputeLeaseTurnoverProb(unemp, prop.RentAskMult, prop.Condition, prop.PropertyClass, hasBust, hasTW)
				if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
					vacProb *= 0.45
				}
				if rng.Float64() < kernel.Clamp(vacProb, 0.04, 0.85) {
					prop.VacantMonths = 2
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
						return err
					}
					continue
				}
				if modern.IsCommercialPropertyClass(prop.PropertyClass) {
					prop.LeaseMonthsLeft = modern.LookupCommercialSpec(prop.PropertyClass, prop.PropertyTier).LeaseMonths
				} else if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
					prop.LeaseMonthsLeft = modern.LookupLandAgriSpec(prop.PropertyTier).LeaseMonths
				} else {
					prop.LeaseMonthsLeft = 12
				}
			}

			// Non-paying tenant eviction risk on active residential/CRE leases (coupled to unemployment & macro shocks via log-odds).
			if !modern.IsLandAgriPropertyClass(prop.PropertyClass) && ownerID == ws.ActiveActorID && ws.Clock.Tick >= prop.EventCooldownUntil && len(ws.PendingInterrupts) == 0 {
				var evFactors []modern.LogOddsFactor
				if unemp > 0.05 {
					evFactors = append(evFactors, modern.LogOddsFactor{LabelKey: "modern.odds.macro_unemp", LogOddsDelta: kernel.Clamp((unemp-0.05)*8.0, 0, 1.20)})
				}
				if hasCredit {
					evFactors = append(evFactors, modern.LogOddsFactor{LabelKey: "modern.odds.credit_shock", LogOddsDelta: 0.75})
				}
				if hasBust {
					evFactors = append(evFactors, modern.LogOddsFactor{LabelKey: "modern.odds.housing_bust", LogOddsDelta: 0.55})
				}
				evAnn := modern.ComputeLogOddsProb(0.015, evFactors, 0.006, 0.12)
				evictProb := modern.AnnualToTickHazard(evAnn, 12)
				if kernel.SplitRNG(ws.Seed, "prop_evict", propID, ws.Clock.Tick).Float64() < evictProb {
					prop.TenantEvictionActive = true
					prop.TenantArrearsMonths = 1
					prop.EventCooldownUntil = ws.Clock.Tick + 48
					ws.EnqueueInterrupt(kernel.PendingInterrupt{
						ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletRENonpayingEviction, propID, ws.Clock.Tick),
						StoryletID: modern.StoryletRENonpayingEviction,
						Tick:       ws.Clock.Tick,
						PhaseOrder: 44,
						EventSeq:   ws.NextEventSeq(),
						TargetID:   propID,
						Title: kernel.NewTextRef("modern.story.re_nonpaying_tenant_eviction.title", map[string]kernel.ParamValue{
							"Property": kernel.EntityParam(propID),
						}),
						Body: kernel.NewTextRef("modern.story.re_nonpaying_tenant_eviction.body", map[string]kernel.ParamValue{
							"Property": kernel.EntityParam(propID),
							"City":     kernel.EntityParam(prop.CityID),
						}),
						Choices: []kernel.InterruptChoice{
							{ID: "negotiate_payment_plan", Label: kernel.NewTextRef("modern.story.re_nonpaying_tenant_eviction.choice_negotiate", nil)},
							{ID: "file_formal_eviction", Label: kernel.NewTextRef("modern.story.re_nonpaying_tenant_eviction.choice_evict", nil)},
							{ID: "cash_for_keys", Label: kernel.NewTextRef("modern.story.re_nonpaying_tenant_eviction.choice_cash", nil)},
						},
					})
					if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
						return err
					}
					continue
				}
			}

			effRent := computeBaseRent()
			transferRentSplit(effRent)
		}

		// 6. Municipal rezoning opportunity on seasoned properties / agri-timber parcels.
		if ownerID == ws.ActiveActorID && prop.RezonedBonusBps == 0 && !prop.IsPrimary &&
			(ws.Clock.Tick-prop.AcquiredTick) >= 24 && ws.Clock.Tick >= prop.EventCooldownUntil && len(ws.PendingInterrupts) == 0 &&
			(modern.IsLandAgriPropertyClass(prop.PropertyClass) || modern.IsMultifamilyPropertyClass(prop.PropertyClass) || prop.PropertyClass == modern.PropClassResidential) {
			rezoneAnnual := 0.035
			if modern.IsLandAgriPropertyClass(prop.PropertyClass) {
				rezoneAnnual = 0.060
			}
			if kernel.SplitRNG(ws.Seed, "prop_rezone", propID, ws.Clock.Tick).Float64() < modern.AnnualToTickHazard(rezoneAnnual, 12) {
				prop.EventCooldownUntil = ws.Clock.Tick + 60
				enqueuePropertyStoryInterrupt(
					ws, propID, modern.StoryletREMunicipalRezoning, 45,
					kernel.NewTextRef("modern.story.re_municipal_rezoning_vote.title", map[string]kernel.ParamValue{
						"Property": kernel.EntityParam(propID),
					}),
					kernel.NewTextRef("modern.story.re_municipal_rezoning_vote.body", map[string]kernel.ParamValue{
						"Property": kernel.EntityParam(propID),
						"City":     kernel.EntityParam(prop.CityID),
					}),
					[]kernel.InterruptChoice{
						{ID: "attend_public_hearing", Label: kernel.NewTextRef("modern.story.re_municipal_rezoning_vote.choice_hearing", nil)},
						{ID: "hire_zoning_counsel", Label: kernel.NewTextRef("modern.story.re_municipal_rezoning_vote.choice_counsel", nil)},
						{ID: "decline_rezoning", Label: kernel.NewTextRef("modern.story.re_municipal_rezoning_vote.choice_decline", nil)},
					},
				)
			}
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompProperty, prop); err != nil {
			return err
		}
	}
	return nil
}

func enqueuePropertyStoryInterrupt(
	ws *kernel.WorldState,
	propID kernel.EntityID,
	storyletID string,
	phaseOrder int,
	title, body kernel.TextRef,
	choices []kernel.InterruptChoice,
) {
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", storyletID, propID, ws.Clock.Tick),
		StoryletID: storyletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: phaseOrder,
		EventSeq:   ws.NextEventSeq(),
		TargetID:   propID,
		Title:      title,
		Body:       body,
		Choices:    choices,
	})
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
	return modern.HasLivingLocalParent(ws, reg, pid, cityID, 45)
}

func maxAmount(a, b kernel.Amount) kernel.Amount {
	if a > b {
		return a
	}
	return b
}

func (s *System) String() string { return fmt.Sprintf("system(%s)", s.Name()) }

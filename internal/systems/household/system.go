package household

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

const (
	statHealth      kernel.StatID = "core:stat:health"
	statStress      kernel.StatID = "core:stat:stress"
	statCreditScore kernel.StatID = "core:stat:credit_score"
	statEfficiency  kernel.StatID = "modern:stat:efficiency"

	defaultBandwidthCap             = 100
	wealthVisibilityUSD             = kernel.Amount(200_000_000) // $2,000,000 in 2026 real USD minor units
	bankruptcyTermTicks kernel.Tick = 36
	maxAgeYears                     = 105
)

// System manages the 2-layer 100-slot Bandwidth + Strain engine, Chronic Burnout and max-stress debuffs,
// CPI-scaled lifestyle & item upkeep, playable 3-year bankruptcy, >$2M capital visibility friction, and aging.
type System struct{}

func New() *System { return &System{} }

func (*System) Name() string        { return "household" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires atomic currency redenomination rescaling for owned properties and durable items.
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
	for _, itemID := range ws.Entities.ByKind(kernel.KindItem) {
		ent := ws.Entities.Get(itemID)
		if ent == nil {
			continue
		}
		ic, has, err := kernel.GetComponent[modern.ItemComponent](ent, ctx.Components, modern.CompItem)
		if err != nil || !has || ic.Currency != p.Currency {
			continue
		}
		if v, mErr := kernel.MulDiv(ic.PurchasePrice, 1, p.Factor); mErr == nil {
			ic.PurchasePrice = maxAmount(v, 1)
		}
		if v, mErr := kernel.MulDiv(ic.UpkeepMonthly, 1, p.Factor); mErr == nil {
			ic.UpkeepMonthly = v
		}
		if err := kernel.SetComponent(ent, ctx.Components, modern.CompItem, ic); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
		ent := ws.Entities.Get(pid)
		if ent == nil || !ent.Alive {
			continue
		}
		pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
		if err != nil || !hasPC {
			continue
		}
		if pc.BandwidthCap <= 0 {
			pc.BandwidthCap = defaultBandwidthCap
		}

		// 1. Compute 2-layer Bandwidth & Strain.
		bwUsed, ownedProps, ownsPrimaryHome := s.computeBandwidth(ctx, pid, pc)
		pc.BandwidthUsed = bwUsed
		if err := s.updateStrainAndDebuffs(ctx, ent, &pc); err != nil {
			return err
		}
		_ = ownedProps

		// 2. Lifestyle & owned item upkeep (CPI-scaled, discounted if owning primary home).
		city, country, hasGeo := s.personGeo(ctx, pc)
		if hasGeo {
			s.payMonthlyUpkeep(ctx, ent, pc, city, country, ownsPrimaryHome)
			s.checkBankruptcy(ctx, ent, &pc, city, country)
			s.checkCapitalVisibility(ctx, ent, &pc, country)
		}

		// 3. Natural aging & mortality curve.
		s.applyAgingAndMortality(ctx, ent, &pc, country, hasGeo)

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return fmt.Errorf("save person component: %w", err)
		}
	}
	return nil
}

func (*System) computeBandwidth(ctx *kernel.TickContext, pid kernel.EntityID, pc modern.PersonComponent) (used int, propCount int, hasPrimary bool) {
	ws := ctx.State
	used = 15 // base life administration

	// Job bandwidth.
	if ent := ws.Entities.Get(pid); ent != nil {
		if cc, ok, err := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); err == nil && ok && cc.EmployerID != 0 {
			if cc.BandwidthCost > 0 {
				used += cc.BandwidthCost
			} else {
				used += 45
			}
		}
	}

	// Lifestyle overhead.
	switch pc.LifestyleTier {
	case modern.LifestyleFrugal:
		used += 8
	case modern.LifestyleComfortable:
		used += 6
	case modern.LifestyleLuxury:
		used += 12
	default:
		used += 5
	}

	// Focus bandwidth on active actor.
	if pid == ws.ActiveActorID {
		switch ws.Focus {
		case kernel.FocusGrindCareer:
			used += 25
		case kernel.FocusUpskill:
			used += 20
		case kernel.FocusNetwork:
			used += 18
		case kernel.FocusScoutDeals:
			used += 22
		case kernel.FocusRecover:
			used += 5
		}
	}

	// Owned properties & player-owned businesses consume management slots unless delegated.
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		target := ws.Entities.Get(edge.To)
		if target == nil || !target.Alive {
			continue
		}
		switch target.Kind {
		case kernel.KindProperty:
			propCount++
			if prop, ok, err := kernel.GetComponent[modern.PropertyComponent](target, ctx.Components, modern.CompProperty); err == nil && ok {
				if prop.IsPrimary && prop.CityID == pc.ResidenceCityID {
					hasPrimary = true
				}
				if !prop.ManagedByAgency {
					used += 10
				}
			}
		case kernel.KindFirm, kernel.KindBusiness:
			if fc, ok, err := kernel.GetComponent[modern.FirmComponent](target, ctx.Components, modern.CompFirm); err == nil && ok && fc.PlayerOwned && !fc.HasGM {
				used += 35
			}
		default:
		}
	}
	return used, propCount, hasPrimary
}

func (*System) updateStrainAndDebuffs(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) error {
	ws := ctx.State
	stress := ent.BaseStats[statStress]
	health := ent.BaseStats[statHealth]

	if pc.BandwidthUsed > pc.BandwidthCap {
		excess := float64(pc.BandwidthUsed - pc.BandwidthCap)
		pc.StrainLevel++
		stress += 0.35 * excess
		health -= 0.25 * excess
		if pc.StrainLevel >= 3 && !pc.ChronicBurnout {
			pc.ChronicBurnout = true
			burnTag := fmt.Sprintf("burnout_debuff:%d", ent.ID)
			if err := ws.Modifiers.Add(kernel.Modifier{
				ID:       burnTag,
				EntityID: ent.ID,
				Stat:     statEfficiency,
				Op:       kernel.ModAdd,
				Value:    -0.25,
				Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
			}); err != nil {
				return err
			}
			if ent.ID == ws.ActiveActorID {
				cause := kernel.NewTextRef("modern.cause.bandwidth_overload", nil)
				ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.burnout", nil), &cause)
			}
		}
	} else if pc.StrainLevel > 0 {
		pc.StrainLevel--
	}

	// Standing recovery focus or baseline rest decay.
	if ent.ID == ws.ActiveActorID && ws.Focus == kernel.FocusRecover {
		stress -= 8.0
		health += 3.0
	} else {
		stress -= 1.2
		switch pc.LifestyleTier {
		case modern.LifestyleComfortable:
			stress -= 1.0
			health += 0.3
		case modern.LifestyleLuxury:
			stress -= 2.0
			health += 0.5
		}
	}

	stress = clamp(stress, 0, 100)
	health = clamp(health, 0, 100)

	// Clear chronic burnout once stress and bandwidth return to healthy range.
	if pc.ChronicBurnout && stress < 40 && pc.BandwidthUsed <= 90 {
		pc.ChronicBurnout = false
		ws.Modifiers.RemoveByID(fmt.Sprintf("burnout_debuff:%d", ent.ID))
	}

	// Max-stress (>= 95) applies a -25% efficiency debuff and accelerates health loss.
	stressTag := fmt.Sprintf("stress_debuff:%d", ent.ID)
	if stress >= 95 {
		health = clamp(health-2.5, 0, 100)
		if err := ws.Modifiers.Add(kernel.Modifier{
			ID:       stressTag,
			EntityID: ent.ID,
			Stat:     statEfficiency,
			Op:       kernel.ModAdd,
			Value:    -0.25,
			Source:   kernel.NewTextRef("modern.cause.bandwidth_overload", nil),
		}); err != nil {
			return err
		}
	} else {
		ws.Modifiers.RemoveByID(stressTag)
	}

	ent.BaseStats[statStress] = stress
	ent.BaseStats[statHealth] = health
	return nil
}

func (*System) personGeo(ctx *kernel.TickContext, pc modern.PersonComponent) (modern.CityComponent, modern.CountryComponent, bool) {
	ws := ctx.State
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	city, ok1, err1 := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, ok2, err2 := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if err1 != nil || err2 != nil || !ok1 || !ok2 {
		return modern.CityComponent{}, modern.CountryComponent{}, false
	}
	return city, cc, true
}

func (*System) payMonthlyUpkeep(ctx *kernel.TickContext, ent *kernel.Entity, pc modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent, ownsPrimary bool) {
	ws := ctx.State
	if cc.HouseholdPoolID == 0 {
		return
	}
	redenom := ws.RedenomFactor[cc.Currency]
	if redenom <= 0 {
		redenom = 1.0
	}
	scale := cc.CPIIndex / redenom
	if scale < 0.001 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1.0
	}

	var tierMult float64
	switch pc.LifestyleTier {
	case modern.LifestyleFrugal:
		tierMult = 0.28
	case modern.LifestyleComfortable:
		tierMult = 0.85
	case modern.LifestyleLuxury:
		tierMult = 1.80
	default:
		tierMult = 0.45
	}
	if ownsPrimary {
		tierMult *= 0.65
	}
	bps := int64(math.Round(tierMult * scale * 10_000))
	upkeep, err := kernel.MulDiv(city.MedianFormalWage, bps, 10_000)
	if err != nil || upkeep < 100 {
		upkeep = 100
	}

	depth := city.MonthlyDepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, cc.Currency, upkeep, depth, "household:upkeep"); err != nil {
		// Shortfall on living expenses adds stress instead of crashing.
		ent.BaseStats[statStress] = clamp(ent.BaseStats[statStress]+4.0, 0, 100)
	}

	// Owned item monthly upkeep.
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelOwns) {
		itemEnt := ws.Entities.Get(edge.To)
		if itemEnt == nil || !itemEnt.Alive || itemEnt.Kind != kernel.KindItem {
			continue
		}
		ic, ok, err := kernel.GetComponent[modern.ItemComponent](itemEnt, ctx.Components, modern.CompItem)
		if err != nil || !ok || ic.UpkeepMonthly <= 0 {
			continue
		}
		_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, ic.Currency, cc.Currency, ic.UpkeepMonthly, depth, "item:upkeep")
	}
}

func (*System) checkBankruptcy(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, city modern.CityComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ws.Clock.Tick < pc.BankruptUntilTick {
		return
	}
	if ws.Ledger.Balance(ent.ID, cc.Currency) > 0 || ws.Ledger.Balance(ent.ID, kernel.ReserveCurrency) > 0 {
		return
	}
	arrearsCount := 0
	var totalArrears kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ent.ID && c.ArrearsAmount > 0 {
			arrearsCount++
			if sum, err := kernel.SafeAdd(totalArrears, c.ArrearsAmount); err == nil {
				totalArrears = sum
			}
		}
	}
	threshold, _ := kernel.MulDiv(city.MedianFormalWage, 3, 1)
	if arrearsCount < 2 || totalArrears <= threshold {
		return
	}

	// Trigger playable 3-year bankruptcy restructuring.
	pc.BankruptUntilTick = ws.Clock.Tick + bankruptcyTermTicks
	pc.MortgageLockUntilTick = ws.Clock.Tick + bankruptcyTermTicks
	ent.BaseStats[statCreditScore] = 350

	// Discharge unsecured arrears contracts so the character can rebuild cleanly.
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == ent.ID && c.Priority >= kernel.PriorityUnsecuredDebt {
			c.Active = false
			c.ArrearsAmount = 0
		}
	}
	ws.Contracts.RebuildIndexes()

	if ent.ID == ws.ActiveActorID {
		cause := kernel.NewTextRef("modern.cause.insolvency", nil)
		ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.bankruptcy", nil), &cause)
	}
	ctx.Bus.Emit(kernel.Event{
		Type:     modern.EventEntityBankrupt,
		Tick:     ws.Clock.Tick,
		Seq:      ws.NextEventSeq(),
		SourceID: ent.ID,
		Payload:  modern.EntityBankruptPayload{PersonID: ent.ID, UntilTick: pc.BankruptUntilTick},
	})
}

func (*System) checkCapitalVisibility(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent) {
	ws := ctx.State
	if ws.Clock.Tick == 0 || ws.Clock.Tick%12 != 6 {
		return
	}
	// Estimate real USD liquid cash across all currencies in canonical sorted order.
	ccys := make([]kernel.ResourceID, 0, len(ws.Ledger.FXRates))
	for ccy := range ws.Ledger.FXRates {
		ccys = append(ccys, ccy)
	}
	slices.Sort(ccys)
	var totalUSD kernel.Amount
	for _, ccy := range ccys {
		fx := ws.Ledger.FXRates[ccy]
		bal := ws.Ledger.Balance(ent.ID, ccy)
		if bal <= 0 || fx <= 0 {
			continue
		}
		usdAmt := kernel.Amount(math.Round(float64(bal) / fx))
		if sum, err := kernel.SafeAdd(totalUSD, usdAmt); err == nil {
			totalUSD = sum
		}
	}
	if totalUSD < wealthVisibilityUSD || cc.TreasuryID == 0 {
		return
	}
	if ws.RNG.Float64() >= 0.30 {
		return
	}
	// Charge 0.25% compliance / audit fee in residence currency via PayWithAutoFX.
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	feeUSD, err := kernel.MulDiv(totalUSD, 25, 10_000)
	if err != nil || feeUSD <= 0 {
		return
	}
	feeLocal := kernel.Amount(math.Round(float64(feeUSD) * fx))
	if feeLocal <= 0 {
		return
	}
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, cc.Currency, feeLocal, 1_000_000_000, "household:audit_fee"); err == nil {
		pc.AuditCount++
		if ent.ID == ws.ActiveActorID {
			cause := kernel.NewTextRef("modern.cause.wealth_visibility", nil)
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.tax_audit", map[string]kernel.ParamValue{
				"Currency": kernel.StrParam(string(cc.Currency)),
			}), &cause)
		}
		ctx.Bus.Emit(kernel.Event{
			Type:     modern.EventTaxAudit,
			Tick:     ws.Clock.Tick,
			Seq:      ws.NextEventSeq(),
			SourceID: ent.ID,
			Payload: modern.TaxAuditPayload{
				PersonID:   ent.ID,
				CountryID:  pc.ResidenceCountryID,
				Currency:   cc.Currency,
				PenaltyAmt: feeLocal,
			},
		})
	}
}

func (*System) applyAgingAndMortality(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent, cc modern.CountryComponent, hasGeo bool) {
	ws := ctx.State
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	age := int(int64(ws.Clock.Tick-pc.BirthTick) / tpy)
	if age < 0 {
		age = 0
	}
	pc.AgeYears = age

	lifeExp := 78.0
	if hasGeo && cc.LifeExpectancy > 40 {
		lifeExp = cc.LifeExpectancy
	}
	effectiveLifeExp := lifeExp + pc.BioAgeOffsetYears
	if float64(age) > effectiveLifeExp-15 {
		agingDecay := 0.15 + 0.04*(float64(age)-(effectiveLifeExp-15))
		ent.BaseStats[statHealth] = clamp(ent.BaseStats[statHealth]-agingDecay, 0, 100)
	}
	if ent.BaseStats[statHealth] <= 0 || float64(age) >= float64(maxAgeYears)+pc.BioAgeOffsetYears {
		ent.Alive = false
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.death", map[string]kernel.ParamValue{
				"Age": kernel.IntParam(int64(age)),
			}), nil)
		}
	}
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

package migration

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

const statStress kernel.StatID = "core:stat:stress"

// System manages international residency windows, 183-day + OECD Art. 4(2) tax residency,
// visa expiration/grace/deportation lifecycles, asylum adjudication, and CEFR language dynamics.
type System struct{}

// New constructs the stateless migration & language progression system.
func New() *System { return &System{} }

func (*System) Name() string        { return "migration" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

// Subscribe wires EventJobLost to initiate statutory post-layoff immigration grace periods.
func (s *System) Subscribe(bus *kernel.EventBus) {
	if bus == nil {
		return
	}
	bus.Subscribe(modern.EventJobLost, s.onJobLost)
}

func (s *System) onJobLost(ctx *kernel.TickContext, ev kernel.Event) error {
	payload, ok := ev.Payload.(modern.JobLostPayload)
	if !ok || payload.PersonID == 0 {
		return nil
	}
	ws := ctx.State
	ent := ws.Entities.Get(payload.PersonID)
	if ent == nil || !ent.Alive {
		return nil
	}
	pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
	if err != nil || !hasPC {
		return err
	}

	var empCountryID kernel.EntityID
	var empISO3 string
	if fEnt := ws.Entities.Get(payload.FirmID); fEnt != nil {
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF {
			if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
				if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC {
					empCountryID = ci.CountryID
				}
			}
		}
	}
	if empCountryID != 0 {
		if cEnt := ws.Entities.Get(empCountryID); cEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC {
				empISO3 = cc.ISO3
			}
		}
	}

	changed := false
	for i := range pc.ActiveVisas {
		v := &pc.ActiveVisas[i]
		if (v.Kind != modern.VisaSkilledWork && v.Kind != modern.VisaICT) || v.WorkRight != modern.WorkRightEmployerBound || v.GraceUntilTick > 0 {
			continue
		}
		if (v.SponsorFirmID != 0 && v.SponsorFirmID == payload.FirmID) ||
			(empISO3 != "" && strings.EqualFold(v.CountryISO3, empISO3)) {
			graceMo := modern.CountryMobilityProfileForISO(v.CountryISO3, 0).WorkVisaGraceMonths
			if graceMo < 1 {
				graceMo = 3
			}
			v.GraceUntilTick = ws.Clock.Tick + kernel.Tick(graceMo)
			changed = true
			if payload.PersonID == ws.ActiveActorID {
				ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_grace_started", map[string]kernel.ParamValue{
					"Country": kernel.EntityParam(v.CountryID),
					"Months":  kernel.IntParam(int64(graceMo)),
				}), nil)
			}
		}
	}
	if changed {
		return kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc)
	}
	return nil
}

type activeCountryInfo struct {
	id kernel.EntityID
	cc *modern.CountryComponent
}

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State
	cids := ws.Entities.ByKind(kernel.KindCountry)
	countryByID := make(map[kernel.EntityID]*modern.CountryComponent, len(cids))
	countryByISO := make(map[string]activeCountryInfo, len(cids))
	for _, cid := range cids {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		if cc, ok, _ := kernel.BorrowComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); ok {
			countryByID[cid] = cc
			countryByISO[strings.ToUpper(cc.ISO3)] = activeCountryInfo{id: cid, cc: cc}
		}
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

		resCC, hasResCountry := countryByID[pc.ResidenceCountryID]
		citCC, hasCitCountry := countryByID[pc.CitizenshipCountryID]
		if hasCitCountry && len(pc.CitizenshipISO3s) == 0 && citCC.ISO3 != "" {
			pc.CitizenshipISO3s = []string{strings.ToUpper(citCC.ISO3)}
		}
		var resCity *modern.CityComponent
		var hasResCity bool
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			if rc, okRC, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okRC {
				resCity = rc
				hasResCity = true
			}
		}

		// 1. PresenceWindow (rolling 12-tick 183-day tax residency) & OECD Art. 4(2) tie-breaker.
		if hasResCountry && resCC.ISO3 != "" {
			modern.UpsertPresenceWindow(&pc, resCC.ISO3)
			s.updateTaxResidency(ctx, ent, &pc, resCC, resCity, hasResCity, countryByID, countryByISO)
		}

		// 2. Legal residency accrual & PR / Naturalization milestone notification.
		if hasResCountry && resCC.ISO3 != "" {
			citISO := ""
			if hasCitCountry {
				citISO = citCC.ISO3
			}
			s.updateLegalStayMonths(ctx, pid, &pc, resCC, citISO)
		}

		// 3. Pending Asylum subsistence stipend + adjudication, plus Visa expiry / grace / overstay deportation.
		repatriated := false
		if hasResCountry && resCC.ISO3 != "" {
			s.tickAsylumAndVisas(ctx, ent, &pc, resCC, resCity, hasResCity, countryByID, &repatriated)
		}

		// Refresh local geo if deported/repatriated this tick.
		if repatriated {
			resCC, hasResCountry = countryByID[pc.ResidenceCountryID]
			if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
				if rc, okRC, _ := kernel.BorrowComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity); okRC {
					resCity = rc
					hasResCity = true
				}
			}
		}

		// 4. Languages: school English trajectory, paid courses, in-country immersion & unused decay.
		if hasResCountry && resCC.ISO3 != "" {
			s.tickLanguages(ctx, ent, &pc, resCC, resCity, hasResCity, countryByID)
		}

		// 5. v0.14.1: Working Holiday progression, Accompanying Spouse host job search, cross-border LDR, & v0.14.2 Nomad/MNC tracking.
		if hasResCountry && resCC.ISO3 != "" {
			s.tickWorkingHoliday(ctx, ent, &pc, resCC)
			s.tickAccompanyingSpouseJobSearch(ctx, ent, &pc, resCC, resCity, hasResCity)
			s.tickNomadBurnoutAndGlobalOperator(ctx, ent, &pc, resCC)
		}
		if pid == ws.ActiveActorID {
			s.tickCrossBorderLDR(ctx, ent, &pc)
		}
		// 6. v1.4.0 Family-reunification sponsorship visa queue adjudication.
		if len(pc.SponsoredRelatives) > 0 {
			s.tickFamilyReunificationSponsorships(ctx, ent, &pc, countryByID)
		}

		if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	return nil
}

func (s *System) tickFamilyReunificationSponsorships(
	ctx *kernel.TickContext,
	sponsorEnt *kernel.Entity,
	sponsorPC *modern.PersonComponent,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
) {
	ws := ctx.State
	for i := range sponsorPC.SponsoredRelatives {
		rec := &sponsorPC.SponsoredRelatives[i]
		if rec.Status != modern.SponsorshipStatusQueued || ws.Clock.Tick < rec.ApproveTick {
			continue
		}
		relEnt := ws.Entities.Get(rec.RelativeID)
		if relEnt == nil || !relEnt.Alive {
			rec.Status = modern.SponsorshipStatusDenied
			continue
		}
		relPC, okR, _ := kernel.GetComponent[modern.PersonComponent](relEnt, ctx.Components, modern.CompPerson)
		if !okR {
			rec.Status = modern.SponsorshipStatusDenied
			continue
		}
		// Compute sanctions & sponsor odds.
		var maxSanc float64
		for _, rid := range ws.Graph.FindBetween(rec.TargetCountryID, relPC.ResidenceCountryID, kernel.RelSanctions) {
			if e := ws.Graph.Edges[rid]; e != nil && e.Strength > maxSanc {
				maxSanc = e.Strength
			}
		}
		hasCrim := len(sponsorPC.CriminalRecord) > 0
		compRisk := sponsorPC.ComplianceRisk
		odds := modern.ComputeFamilyReunificationOdds(hasCrim, compRisk, maxSanc, 1.5)
		rng := kernel.SplitRNG(ws.Seed, "reunification_adj", rec.RelativeID, ws.Clock.Tick)
		if rng.Float64() >= odds {
			rec.Status = modern.SponsorshipStatusDenied
			if sponsorEnt.ID == ws.ActiveActorID {
				ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.reunification_denied", map[string]kernel.ParamValue{
					"Person":  kernel.EntityParam(rec.RelativeID),
					"Country": kernel.EntityParam(rec.TargetCountryID),
				}), nil)
			}
			continue
		}
		// Approved: grant VisaFamilyReunification, relocate relative, sever foreign onsite job, pause remittance.
		rec.Status = modern.SponsorshipStatusArrived
		rec.SponsorshipUntilTick = ws.Clock.Tick + 60
		relPC.ActiveVisas = append(relPC.ActiveVisas, modern.VisaRecord{
			CountryISO3:   rec.TargetISO3,
			CountryID:     rec.TargetCountryID,
			Kind:          modern.VisaFamilyReunification,
			GrantedAtTick: ws.Clock.Tick,
			ExpiresAtTick: ws.Clock.Tick + 60,
			RenewableLeft: 2,
			WorkRight:     modern.WorkRightFull,
		})
		if relPC.AgeYears < 12 && relPC.ResidenceCountryID != sponsorPC.ResidenceCountryID {
			if oldCC, okOld := countryByID[relPC.ResidenceCountryID]; okOld {
				for _, l := range modern.CountryLanguageProfileForISO(oldCC.ISO3).PrimaryLangs {
					if !slices.Contains(relPC.HeritageLangIDs, l) {
						relPC.HeritageLangIDs = append(relPC.HeritageLangIDs, l)
					}
				}
			}
			relPC.EmigratedUnderAge12 = true
			if relPC.HeritageLangPlan == "" {
				relPC.HeritageLangPlan = modern.HeritagePlanHomeOnly
			}
		}
		relPC.ResidenceCountryID = sponsorPC.ResidenceCountryID
		relPC.ResidenceCityID = sponsorPC.ResidenceCityID
		relPC.TaxResidencyCountryID = sponsorPC.ResidenceCountryID
		for _, loc := range ws.Graph.Outgoing(rec.RelativeID, kernel.RelLocatedIn) {
			ws.Graph.Remove(loc.ID)
		}
		if sponsorPC.ResidenceCityID != 0 {
			ws.Graph.Add(kernel.Relation{From: rec.RelativeID, To: sponsorPC.ResidenceCityID, Kind: kernel.RelLocatedIn, Strength: 100, CreatedAt: ws.Clock.Tick})
		}
		// Sever incompatible foreign onsite job.
		if car, okCar, _ := kernel.GetComponent[modern.CareerComponent](relEnt, ctx.Components, modern.CompCareer); okCar && car.EmployerID != 0 && car.EmployerCountryID != sponsorPC.ResidenceCountryID && (car.RemoteTier == "" || car.RemoteTier == "onsite" || car.RemoteTier == "domestic") {
			for _, emp := range ws.Graph.Outgoing(rec.RelativeID, kernel.RelEmployedBy) {
				ws.Graph.Remove(emp.ID)
			}
			car.EmployerID = 0
			car.MonthlySalary = 0
			_ = kernel.SetComponent(relEnt, ctx.Components, modern.CompCareer, car)
		}
		// Auto-pause cross-border remittance contracts to this relative.
		for j := range sponsorPC.Remittances {
			if sponsorPC.Remittances[j].RecipientID == rec.RelativeID && sponsorPC.Remittances[j].Active {
				sponsorPC.Remittances[j].Active = false
				if sponsorPC.Remittances[j].ContractID != 0 && ws.Contracts != nil {
					if c := ws.Contracts.Get(sponsorPC.Remittances[j].ContractID); c != nil {
						c.Active = false
					}
				}
			}
		}
		_ = kernel.SetComponent(relEnt, ctx.Components, modern.CompPerson, relPC)
		if sponsorEnt.ID == ws.ActiveActorID {
			ctx.RecordChronicle("migration", kernel.NewTextRef("modern.chron.reunification_arrived", map[string]kernel.ParamValue{
				"Person":  kernel.EntityParam(rec.RelativeID),
				"Country": kernel.EntityParam(rec.TargetCountryID),
			}), nil)
		}
	}
}

func (s *System) updateTaxResidency(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
	resCity *modern.CityComponent,
	hasResCity bool,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
	countryByISO map[string]activeCountryInfo,
) {
	ws := ctx.State
	rule1ISO := ""
	if n := len(pc.PresenceWindow); n > 0 {
		first := pc.PresenceWindow[0]
		allSame := true
		for _, iso := range pc.PresenceWindow[1:] {
			if iso != first {
				allSame = false
				break
			}
		}
		if allSame {
			if n >= 6 {
				rule1ISO = first
			}
		} else {
			counts := make(map[string]int, n)
			for _, iso := range pc.PresenceWindow {
				counts[iso]++
			}
			isos := make([]string, 0, len(counts))
			for k := range counts {
				isos = append(isos, k)
			}
			slices.Sort(isos)

			bestCount := 0
			for _, iso := range isos {
				if counts[iso] >= 6 && counts[iso] > bestCount {
					rule1ISO = iso
					bestCount = counts[iso]
				}
			}
		}
	}

	// Student / WHV / pending-asylum / DNV tax-exempt carve-out: keep prior home tax residency while non-domiciled.
	if rule1ISO != "" && strings.EqualFold(rule1ISO, resCC.ISO3) && pc.TaxResidencyCountryID != 0 && pc.TaxResidencyCountryID != pc.ResidenceCountryID {
		if av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick); av != nil {
			dnvExempt := av.Kind == modern.VisaDigitalNomad && modern.DigitalNomadPolicyForISO(resCC.ISO3, 0).TaxExemptDNV
			if av.Kind == modern.VisaStudent || av.Kind == modern.VisaWorkingHoliday || av.PendingAdjudication || dnvExempt {
				rule1ISO = ""
			}
		}
	}

	var nextTaxCountry kernel.EntityID
	if rule1ISO != "" {
		if info, ok := countryByISO[rule1ISO]; ok {
			nextTaxCountry = info.id
		}
	}
	if nextTaxCountry == 0 {
		nextTaxCountry = s.tieBreakTaxResidencyOECD(ws, ctx.Components, ent.ID, *pc, countryByID)
	}

	exitTaxBlocked := false
	if nextTaxCountry != 0 && pc.TaxResidencyCountryID != 0 && nextTaxCountry != pc.TaxResidencyCountryID {
		if oldCC, hasOld := countryByID[pc.TaxResidencyCountryID]; hasOld && oldCC.ExitTaxThreshold > 0 && oldCC.TreasuryID != 0 {
			nwUSD := modern.EstimateNetWorthUSD(ws, ctx.Components, ent.ID)
			if nwUSD > oldCC.ExitTaxThreshold {
				excessUSD := nwUSD - oldCC.ExitTaxThreshold
				if taxUSD, tErr := kernel.MulDiv(excessUSD, 1500, 10_000); tErr == nil && taxUSD > 0 {
					fx := ws.Ledger.FXRates[oldCC.Currency]
					if fx <= 0 {
						fx = 1.0
					}
					taxLocal := kernel.Amount(math.Round(float64(taxUSD) * fx))
					depth := resCity.MonthlyDepthUSD
					if !hasResCity || depth <= 0 {
						depth = 1_000_000_000
					}
					if payErr := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, oldCC.TreasuryID, oldCC.Currency, resCC.Currency, taxLocal, depth, "migration:exit_tax"); payErr == nil {
						if ent.ID == ws.ActiveActorID {
							ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.exit_tax", map[string]kernel.ParamValue{
								"Country": kernel.EntityParam(pc.TaxResidencyCountryID),
							}), nil)
						}
					} else {
						// E-P0-9: Do NOT silently evade exit tax; block tax residency flip & record an enforceable tax lien if absent.
						exitTaxBlocked = true
						hasExitLien := false
						if ws.Contracts != nil {
							for _, c := range ws.Contracts.OutflowsForPayer(ent.ID) {
								if c.Active && c.Kind == "tax" && c.Payee == oldCC.TreasuryID && c.ArrearsAmount > 0 {
									hasExitLien = true
									break
								}
							}
						}
						if !hasExitLien && ws.Contracts != nil {
							installment := max(taxLocal/24, 100)
							ws.Contracts.Add(kernel.Contract{
								Kind:          "tax",
								Direction:     kernel.DirectionOutflow,
								Priority:      kernel.PriorityTax,
								Payer:         ent.ID,
								Payee:         oldCC.TreasuryID,
								Resource:      oldCC.Currency,
								Amount:        installment,
								ArrearsAmount: taxLocal,
								OnDefault:     kernel.DefaultAccrueArrears,
								Source:        kernel.NewTextRef("modern.chron.exit_tax", map[string]kernel.ParamValue{"Country": kernel.EntityParam(pc.TaxResidencyCountryID)}),
								CreatedAt:     ws.Clock.Tick,
								ExpiresAt:     ws.Clock.Tick + 60,
								Active:        true,
							})
						}
						pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+15.0, 0, 100)
					}
				}
			}
		}
	}
	if nextTaxCountry != 0 && !exitTaxBlocked {
		pc.TaxResidencyCountryID = nextTaxCountry
	}
	// v0.14.2 Decision A1: Auto-apply optimal legal special expat / non-dom / DNV-exempt tax regime upon arrival.
	if nextCC, hasNext := countryByID[pc.TaxResidencyCountryID]; hasNext && pc.TaxResidencyCountryID == pc.ResidenceCountryID {
		if av := modern.FindActiveVisa(pc.ActiveVisas, nextCC.ISO3, ws.Clock.Tick); av != nil && av.ExpatTaxActiveUntil == 0 {
			sectorID := ""
			if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar {
				sectorID = car.SectorID
			}
			edu := ent.BaseStats["core:stat:education"]
			regime, flatRate, durMo, _ := modern.AutoExpatTaxRegimeForArrival(nextCC.ISO3, sectorID, edu, av.Kind)
			if durMo > 0 {
				for i := range pc.ActiveVisas {
					v := &pc.ActiveVisas[i]
					if strings.EqualFold(v.CountryISO3, av.CountryISO3) && v.Kind == av.Kind && v.GrantedAtTick == av.GrantedAtTick {
						v.ExpatTaxActiveUntil = ws.Clock.Tick + kernel.Tick(durMo)
						v.ExpatFlatTaxRate = flatRate
						break
					}
				}
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.expat_tax_applied", map[string]kernel.ParamValue{
						"Country": kernel.EntityParam(pc.TaxResidencyCountryID),
						"Regime":  kernel.RefParam(kernel.NewTextRef("ui.mob.tax_regime."+regime, nil)),
					}), nil)
				}
			}
		}
	}
}

func (s *System) tieBreakTaxResidencyOECD(
	ws *kernel.WorldState,
	reg *kernel.ComponentRegistry,
	pid kernel.EntityID,
	pc modern.PersonComponent,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
) kernel.EntityID {
	// 1. Permanent Home (occupied IsPrimary property).
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelOwns) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
			continue
		}
		if prop, ok, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, reg, modern.CompProperty); ok && prop.IsPrimary {
			if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
				if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, reg, modern.CompCity); hasC && ci.CountryID != 0 {
					return ci.CountryID
				}
			}
		}
	}
	// 2. Centre of Vital Interests (spouse / civil partner / minor child residence).
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild} {
		for _, edge := range ws.Graph.Outgoing(pid, kind) {
			other := ws.Entities.Get(edge.OtherEnd(pid))
			if other == nil || !other.Alive {
				continue
			}
			if kind == kernel.RelSpouse || kind == kernel.RelCivilPartner {
				st := modern.RelationStage(edge)
				if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
					continue
				}
			}
			if opc, ok, _ := kernel.GetComponent[modern.PersonComponent](other, reg, modern.CompPerson); ok && opc.ResidenceCountryID != 0 {
				if kind == kernel.RelChild && opc.AgeYears >= 18 {
					continue
				}
				return opc.ResidenceCountryID
			}
		}
	}
	// 3. Retained Habitual Abode.
	if pc.TaxResidencyCountryID != 0 {
		if _, ok := countryByID[pc.TaxResidencyCountryID]; ok {
			return pc.TaxResidencyCountryID
		}
	}
	// 4. Citizenship fallback.
	if pc.CitizenshipCountryID != 0 {
		return pc.CitizenshipCountryID
	}
	return pc.ResidenceCountryID
}

func (s *System) updateLegalStayMonths(ctx *kernel.TickContext, pid kernel.EntityID, pc *modern.PersonComponent, resCC *modern.CountryComponent, citISO string) {
	ws := ctx.State
	pc.ResidencyMonths++
	if pc.IrregularOverstayISO3 != "" && strings.EqualFold(pc.IrregularOverstayISO3, resCC.ISO3) {
		return
	}
	av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick)
	if av != nil && av.PendingAdjudication {
		return
	}
	isCit := modern.HasCitizenship(*pc, citISO, resCC.ISO3)
	isBloc := false
	if !isCit {
		isBloc, _ = modern.SharesMobilityBloc(modern.EffectiveCitizenships(*pc, citISO), resCC.ISO3)
	}
	if !isCit && !isBloc && av == nil {
		return
	}
	if pc.CountryStayMonths == nil {
		pc.CountryStayMonths = make(map[string]int, 4)
	}
	pc.CountryStayMonths[resCC.ISO3]++
	if pid == ws.ActiveActorID && !isCit && !isBloc {
		prof := modern.CountryMobilityProfileForISO(resCC.ISO3, resCC.GDPPerCapitaUSD)
		stay := pc.CountryStayMonths[resCC.ISO3]
		hasPR := av != nil && av.Kind == modern.VisaPermanentRes
		if !hasPR && stay == prof.PRYears*12 {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.residency_pr_eligible", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(pc.ResidenceCountryID),
			}), nil)
		}
		if stay == prof.NaturalizationYears*12 {
			ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.residency_nat_eligible", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(pc.ResidenceCountryID),
			}), nil)
		}
	}
}

func (s *System) tickAsylumAndVisas(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
	resCity *modern.CityComponent,
	hasResCity bool,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
	repatriated *bool,
) {
	ws := ctx.State
	pid := ent.ID

	// Prune visas outside current residence that cleanly expired.
	kept := pc.ActiveVisas[:0]
	for _, v := range pc.ActiveVisas {
		if !strings.EqualFold(v.CountryISO3, resCC.ISO3) && v.ExpiresAtTick > 0 && ws.Clock.Tick >= v.ExpiresAtTick {
			continue
		}
		kept = append(kept, v)
	}
	pc.ActiveVisas = kept

	// Pending asylum adjudication & subsistence stipend in active residence country.
	for i := range pc.ActiveVisas {
		v := &pc.ActiveVisas[i]
		if !strings.EqualFold(v.CountryISO3, resCC.ISO3) || v.Kind != modern.VisaAsylum || !v.PendingAdjudication {
			continue
		}
		if resCC.TreasuryID != 0 && hasResCity {
			scaledWage := modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[resCC.Currency])
			stipend, _ := kernel.MulDiv(scaledWage, 2730, 10_000)
			if stipend < 5000 {
				stipend = 5000
			}
			_ = ws.Ledger.Transfer(ws.Clock.Tick, resCC.TreasuryID, pid, resCC.Currency, stipend, "migration:asylum_stipend", true)
		}
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.5, 0, 100)

		if v.AdjudicationTick > 0 && ws.Clock.Tick >= v.AdjudicationTick {
			hasCounsel := pc.TaxRetainerActive || pc.LegalDefenseTier >= 1 || ent.Tags["retained_counsel"]
			odds := modern.ComputeAsylumAppealOdds(resCC.ISO3, hasCounsel)
			if !v.AsylumAppealUsed {
				origStab, origSanc := s.originCrisisMetrics(ws, v.AsylumOriginISO3, countryByID)
				_, sogElig, tpsAtTick, sogBoost := modern.EligibleForAsylumPathwayAtTick(v.AsylumOriginISO3, v.AsylumOriginCityDefID, origStab, origSanc, *pc, ws.Clock.Tick)
				climateTPS := v.IsClimateTPS || tpsAtTick
				odds = modern.ComputeAsylumRecognitionOddsForDest(resCC.ISO3, origStab, origSanc, sogElig, climateTPS, sogBoost).FinalOdds
			}
			rng := kernel.SplitRNG(ws.Seed, "asylum_adjudicate", pid, ws.Clock.Tick)
			if rng.Float64() < odds {
				v.PendingAdjudication = false
				v.AdjudicationTick = 0
				v.ExpiresAtTick = 0
				v.WorkRight = modern.WorkRightFull
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.asylum_granted", map[string]kernel.ParamValue{
						"Country": kernel.EntityParam(pc.ResidenceCountryID),
					}), nil)
				}
			} else if !v.AsylumAppealUsed && pid == ws.ActiveActorID {
				v.AdjudicationTick = ws.Clock.Tick + 9999 // wait for player/autopilot resolution
				enqueueMigrationInterrupt(ws, modern.StoryletImmigrationAsylumDenied, pc.ResidenceCountryID)
			} else {
				modern.RemoveVisaRecord(pc, resCC.ISO3, modern.VisaAsylum)
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.asylum_denied", map[string]kernel.ParamValue{
						"Country": kernel.EntityParam(pc.ResidenceCountryID),
					}), nil)
					enqueueMigrationInterrupt(ws, modern.StoryletImmigrationStatusExpiry, pc.ResidenceCountryID)
				}
			}
			break
		}
	}

	// Check expired active visa or expired grace period if not citizen/PR/bloc.
	citISO := ""
	if citCC, ok := countryByID[pc.CitizenshipCountryID]; ok {
		citISO = citCC.ISO3
	}
	isCit := modern.HasCitizenship(*pc, citISO, resCC.ISO3)
	isBloc := false
	if !isCit {
		isBloc, _ = modern.SharesMobilityBloc(modern.EffectiveCitizenships(*pc, citISO), resCC.ISO3)
	}
	av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick)

	if !isCit && !isBloc {
		// Detect raw slice match if FindActiveVisa skipped an exact-tick expiry; consume RenewableLeft when eligible.
		var expMatch *modern.VisaRecord
		employed := false
		if car, hasCar, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			employed = true
		}
		for i := range pc.ActiveVisas {
			v := &pc.ActiveVisas[i]
			if !strings.EqualFold(v.CountryISO3, resCC.ISO3) {
				continue
			}
			if v.GraceUntilTick > 0 && ws.Clock.Tick >= v.GraceUntilTick {
				expMatch = v
				break
			}
			if v.ExpiresAtTick > 0 && ws.Clock.Tick >= v.ExpiresAtTick {
				canRenew := v.GraceUntilTick == 0 && v.RenewableLeft > 0 && (v.WorkRight != modern.WorkRightEmployerBound || employed)
				if canRenew {
					v.RenewableLeft--
					ext := kernel.Tick(12)
					if v.GrantedAtTick < v.ExpiresAtTick && v.ExpiresAtTick-v.GrantedAtTick > ext {
						ext = v.ExpiresAtTick - v.GrantedAtTick
					}
					v.GrantedAtTick = ws.Clock.Tick
					v.ExpiresAtTick = ws.Clock.Tick + ext
					break
				}
				expMatch = v
				break
			}
		}
		if expMatch != nil {
			modern.RemoveVisaRecord(pc, resCC.ISO3, expMatch.Kind)
			if pid == ws.ActiveActorID {
				enqueueMigrationInterrupt(ws, modern.StoryletImmigrationStatusExpiry, pc.ResidenceCountryID)
			}
		} else if av == nil && pc.IrregularOverstayISO3 != "" && strings.EqualFold(pc.IrregularOverstayISO3, resCC.ISO3) {
			pc.ComplianceRisk = kernel.Clamp(pc.ComplianceRisk+3.0, 0, 100)
			deportHazard := modern.OverstayDeportationMonthlyHazard(resCC.ISO3, pc.ComplianceRisk, len(pc.CriminalRecord) > 0)
			if kernel.SplitRNG(ws.Seed, "overstay_deport", pid, ws.Clock.Tick).Float64() < deportHazard {
				if pc.VisaBanUntil == nil {
					pc.VisaBanUntil = make(map[string]kernel.Tick, 2)
				}
				pc.VisaBanUntil[resCC.ISO3] = ws.Clock.Tick + 60
				pc.IrregularOverstayISO3 = ""
				s.repatriatePerson(ctx, ent, pc, countryByID)
				*repatriated = true
				if pid == ws.ActiveActorID {
					ctx.RecordChronicle("legal", kernel.NewTextRef("modern.chron.visa_deported", map[string]kernel.ParamValue{
						"Country": kernel.EntityParam(countryIDForISO(ws, ctx.Components, resCC.ISO3)),
					}), nil)
				}
			}
		}
	}
}

func (s *System) repatriatePerson(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
) {
	ws := ctx.State
	// Sever any active employment tied to old residence country.
	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
		for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy) {
			ws.Graph.Remove(edge.ID)
		}
		_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
	}
	targetCountryID := pc.CitizenshipCountryID
	if _, ok := countryByID[targetCountryID]; !ok {
		return
	}
	var targetCityID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCity) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if ci, hasC, _ := kernel.GetComponent[modern.CityComponent](cEnt, ctx.Components, modern.CompCity); hasC && ci.CountryID == targetCountryID {
			targetCityID = cid
			break
		}
	}
	if targetCityID != 0 {
		pc.ResidenceCountryID = targetCountryID
		pc.ResidenceCityID = targetCityID
		pc.ResidencyMonths = 0
	}
}

func (s *System) originCrisisMetrics(ws *kernel.WorldState, originISO3 string, countryByID map[kernel.EntityID]*modern.CountryComponent) (stab, sanc float64) {
	stab, sanc = 65.0, 0.0
	for cid, cc := range countryByID {
		if strings.EqualFold(cc.ISO3, originISO3) {
			if cEnt := ws.Entities.Get(cid); cEnt != nil {
				stab = cEnt.BaseStats["modern:stat:stability"]
			}
			return stab, cc.SanctionRisk
		}
	}
	return stab, sanc
}

func (s *System) tickLanguages(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
	resCity *modern.CityComponent,
	hasResCity bool,
	countryByID map[kernel.EntityID]*modern.CountryComponent,
) {
	ws := ctx.State
	if pc.LanguageFluencies == nil {
		citISO := resCC.ISO3
		if cc, ok := countryByID[pc.CitizenshipCountryID]; ok && cc.ISO3 != "" {
			citISO = cc.ISO3
		}
		pc.LanguageFluencies = modern.SeedInitialLanguages(citISO, pc.AgeYears, pc.Innate.Normalized().Intellect, pc.ChildSchoolPlan)
	}

	// Age 6-18 school English acquisition toward national baseline.
	if pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.LanguageFluencies[modern.LangEnglish] < 95.0 {
		target := modern.TargetAge18EnglishBaseline(resCC.ISO3, pc.Innate.Normalized().Intellect, pc.ChildSchoolPlan)
		if pc.LanguageFluencies[modern.LangEnglish] < target {
			step := target / 144.0
			pc.LanguageFluencies[modern.LangEnglish] = math.Min(target, pc.LanguageFluencies[modern.LangEnglish]+step)
		}
	}

	// Active language courses tuition & progress (v2.11.0 N1: multi-course additive tuition + interference DR 0.80^(k-1)).
	activeCourses := pc.EffectiveLanguageCourses()
	if len(activeCourses) > 0 && pc.AgeYears >= 12 && pc.LegalStatus != modern.LegalStatusIncarcerated {
		tuition := kernel.Amount(2500)
		if hasResCity {
			scaledWage := modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[resCC.Currency])
			if t, tErr := kernel.MulDiv(scaledWage, 800, 10_000); tErr == nil && t > 100 {
				tuition = t
			}
		}
		depth := resCity.MonthlyDepthUSD
		if !hasResCity || depth <= 0 {
			depth = 1_000_000_000
		}
		keptCourses := make([]string, 0, len(activeCourses))
		for idx, langID := range activeCourses {
			paid := true
			if resCC.HouseholdPoolID != 0 {
				if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, ent.ID, resCC.HouseholdPoolID, resCC.Currency, resCC.Currency, tuition, depth, "migration:lang_course"); err != nil {
					paid = false
				}
			}
			if !paid {
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_course_stopped", map[string]kernel.ParamValue{
						"Language": langParam(langID),
					}), nil)
				}
				continue
			}
			prev := pc.LanguageFluencies[langID]
			gain := modern.LanguageCourseMonthlyGain(langID, pc.LanguageFluencies, pc.Innate.Normalized().Intellect) *
				modern.LanguageCourseInterferenceDR(idx+1)
			next := math.Min(85.0, prev+gain)
			pc.LanguageFluencies[langID] = next
			modern.RecordB2Achieved(pc, langID, next)
			s.emitLangMilestone(ctx, ent.ID, langID, prev, next)
			if next < 85.0 {
				keptCourses = append(keptCourses, langID)
			}
		}
		pc.SyncLanguageCourses(keptCourses)
	}

	// In-country residency / workplace / study / WHV immersion.
	car, hasCar, _ := kernel.BorrowComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	avRes := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick)
	workingOrStudying := (hasCar && car.EmployerID != 0 && car.EmployerCountryID == pc.ResidenceCountryID) ||
		pc.HasAnyEnrolledDegree() ||
		(avRes != nil && avRes.Kind == modern.VisaWorkingHoliday)
	resLangs := modern.CountryLanguageProfileForISO(resCC.ISO3).PrimaryLangs
	for _, l := range resLangs {
		prev := pc.LanguageFluencies[l]
		if prev >= 100.0 {
			continue
		}
		next := math.Min(100.0, prev+modern.ImmersionMonthlyGain(l, workingOrStudying))
		pc.LanguageFluencies[l] = next
		modern.RecordB2Achieved(pc, l, next)
		s.emitLangMilestone(ctx, ent.ID, l, prev, next)
	}

	// v1.4.0 Heritage-language progression & critical-period attrition for emigrant/diaspora children (<18).
	if pc.AgeYears < 18 && len(pc.HeritageLangIDs) > 0 {
		plan := modern.NormalizeHeritageLangPlan(pc.HeritageLangPlan)
		wageFrac, _, gain, capScore, _ := modern.HeritagePlanMonthlySpec(plan)
		// Charge parent monthly fee for weekend_school or bilingual_immersion.
		paid := true
		if wageFrac > 0 && hasResCity && resCC.HouseholdPoolID != 0 {
			var parentID kernel.EntityID
			for _, pe := range ws.Graph.Outgoing(ent.ID, kernel.RelParent) {
				if pEnt := ws.Entities.Get(pe.To); pEnt != nil && pEnt.Alive {
					parentID = pe.To
					break
				}
			}
			if parentID != 0 {
				scaledWage := modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[resCC.Currency])
				costBps := int64(math.Round(wageFrac * 10_000.0))
				fee, _ := kernel.MulDiv(scaledWage, costBps, 10_000)
				depth := resCity.MonthlyDepthUSD
				if depth <= 0 {
					depth = 1_000_000_000
				}
				if fee > 0 {
					if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, parentID, resCC.HouseholdPoolID, resCC.Currency, resCC.Currency, fee, depth, "education:"+plan); err != nil {
						paid = false
					}
				}
			}
		}
		if !paid {
			_, _, gain, capScore, _ = modern.HeritagePlanMonthlySpec(modern.HeritagePlanHomeOnly)
		}
		for _, hLang := range pc.HeritageLangIDs {
			if matchesAnyLang(hLang, resLangs) {
				continue
			}
			cur := pc.LanguageFluencies[hLang]
			if plan == modern.HeritagePlanNone {
				// Bypass >=95 native immunity when <12 or emigrated under 12 and still <14.
				if cur < 95.0 || pc.AgeYears < 12 || (pc.EmigratedUnderAge12 && pc.AgeYears < 14) {
					next := math.Max(10.0, cur+gain)
					pc.LanguageFluencies[hLang] = next
				}
			} else if cur < capScore {
				next := math.Min(capScore, cur+gain)
				pc.LanguageFluencies[hLang] = next
				modern.RecordB2Achieved(pc, hLang, next)
			}
		}
	}

	// Unused non-native language decay (floor 35 once B2 achieved, native >=95 never decays).
	var empLangs []string
	if hasCar && car.EmployerCountryID != 0 {
		if empCC, ok := countryByID[car.EmployerCountryID]; ok {
			empLangs = modern.CountryLanguageProfileForISO(empCC.ISO3).PrimaryLangs
		}
	}
	var keys []string
	for k, score := range pc.LanguageFluencies {
		if score <= 0 || score >= 85.0 {
			continue
		}
		if pc.HasActiveLanguageCourse(k) || matchesAnyLang(k, resLangs) || matchesAnyLang(k, empLangs) || (pc.AgeYears < 18 && slices.Contains(pc.HeritageLangIDs, k)) {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) > 1 {
		slices.Sort(keys)
	}
	for _, k := range keys {
		score := pc.LanguageFluencies[k]
		floor := 0.0
		if modern.HasB2Achieved(*pc, k) {
			floor = 35.0
		}
		if score > floor {
			pc.LanguageFluencies[k] = math.Max(floor, score-0.35)
		}
	}
}

func (s *System) emitLangMilestone(ctx *kernel.TickContext, pid kernel.EntityID, langID string, prev, next float64) {
	if pid != ctx.State.ActiveActorID {
		return
	}
	for _, th := range []float64{40, 60, 80, 95} {
		if prev < th && next >= th {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.lang_milestone", map[string]kernel.ParamValue{
				"Language": langParam(langID),
				"CEFR":     kernel.StrParam(modern.CEFRBand(next)),
			}), nil)
		}
	}
}

func matchesAnyLang(k string, langs []string) bool {
	for _, l := range langs {
		if modern.LanguagesMatch(k, l) {
			return true
		}
	}
	return false
}

func langParam(langID string) kernel.ParamValue {
	base := modern.BaseMacroLanguageID(langID)
	return kernel.RefParam(kernel.NewTextRef("modern.lang."+base, nil))
}

func (s *System) tickWorkingHoliday(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
) {
	ws := ctx.State
	av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick)
	if av == nil || av.Kind != modern.VisaWorkingHoliday {
		pc.WHVCurrentEmployerMonths = 0
		pc.WHVCurrentEmployerID = 0
		return
	}
	pc.WHVMonthsAbroad++

	// Modest experiential Education boost (soft-capped at 75) & novelty stress buffer during first 6m.
	if edu := ent.BaseStats["core:stat:education"]; edu < 75.0 {
		ent.BaseStats["core:stat:education"] = kernel.Clamp(edu+0.35, 0, 75.0)
	}
	if pc.WHVMonthsAbroad <= 6 {
		ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]-1.2, 0, 100)
	}
	if pc.WHVMonthsAbroad == 6 && !slices.Contains(pc.EarnedTraits, "cosmopolitan") {
		pc.EarnedTraits = append(pc.EarnedTraits, "cosmopolitan")
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.whv_cosmopolitan_earned", map[string]kernel.ParamValue{
				"Country": kernel.EntityParam(pc.ResidenceCountryID),
			}), nil)
		}
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	if hasCar && car.EmployerID != 0 && car.EmployerCountryID == pc.ResidenceCountryID {
		if pc.WHVCurrentEmployerID != car.EmployerID {
			pc.WHVCurrentEmployerID = car.EmployerID
			pc.WHVCurrentEmployerMonths = 1
		} else {
			pc.WHVCurrentEmployerMonths++
		}
		// Enforce 6-month single-employer cap on 12m WHV programs (prompts seasonal job hop).
		visaLen := av.ExpiresAtTick - av.GrantedAtTick
		if (av.ExpiresAtTick == 0 || visaLen > 6) && pc.WHVCurrentEmployerMonths >= 6 {
			empID := car.EmployerID
			pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, car, ws.Clock.Tick, 0)
			for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy) {
				ws.Graph.Remove(edge.ID)
			}
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.whv_employer_cap_reached", map[string]kernel.ParamValue{
					"Firm": kernel.EntityParam(empID),
				}), nil)
			}
			return
		}
		// Months 9..12 employer Skilled Sponsorship bridge offer (10%..22% by Performance >= 75).
		if ent.ID == ws.ActiveActorID && pc.WHVMonthsAbroad >= 9 && pc.WHVMonthsAbroad <= 12 &&
			car.Performance >= 75 && len(ws.PendingInterrupts) == 0 &&
			ws.StoryletCooldowns[modern.StoryletWHVSponsorshipOffer] <= ws.Clock.Tick {
			odds := 0.10 + 0.12*kernel.Clamp((car.Performance-75.0)/25.0, 0, 1)
			if kernel.SplitRNG(ws.Seed, "whv_sponsor_offer", ent.ID, ws.Clock.Tick).Float64() < odds {
				ws.StoryletCooldowns[modern.StoryletWHVSponsorshipOffer] = ws.Clock.Tick + 24
				enqueueWHVSponsorshipInterrupt(ws, car.EmployerID)
			}
		}
	}
}

func (s *System) tickAccompanyingSpouseJobSearch(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
	resCity *modern.CityComponent,
	hasResCity bool,
) {
	if pc.SpouseJobSearchMonths <= 0 || !hasResCity {
		return
	}
	ws := ctx.State
	av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick)
	if av != nil && av.WorkRight == modern.WorkRightRemoteOnly {
		return
	}
	var targetSpouse *kernel.Entity
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(ent.ID, kind) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			spEnt := ws.Entities.Get(edge.OtherEnd(ent.ID))
			if spEnt == nil || !spEnt.Alive {
				continue
			}
			spPC, okP, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson)
			if !okP || spPC.ResidenceCityID != pc.ResidenceCityID {
				continue
			}
			if spCar, okC, _ := kernel.GetComponent[modern.CareerComponent](spEnt, ctx.Components, modern.CompCareer); okC && spCar.EmployerID != 0 {
				continue
			}
			targetSpouse = spEnt
			break
		}
		if targetSpouse != nil {
			break
		}
	}
	if targetSpouse == nil {
		pc.SpouseJobSearchMonths = 0
		return
	}
	mo := pc.SpouseJobSearchMonths
	pc.SpouseJobSearchMonths++
	if mo < 2 {
		return
	}
	odds := 0.28 + 0.15*float64(mo-2)
	if mo >= 6 {
		odds = 1.0
	}
	if odds < 1.0 && kernel.SplitRNG(ws.Seed, "spouse_host_job", targetSpouse.ID, ws.Clock.Tick).Float64() >= odds {
		return
	}
	var firmID kernel.EntityID
	sectorID := "consumer"
	for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
		fEnt := ws.Entities.Get(fid)
		if fEnt == nil || !fEnt.Alive {
			continue
		}
		if fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm); hasF && fc.CityID == pc.ResidenceCityID {
			firmID = fid
			if fc.SectorID != "" {
				sectorID = fc.SectorID
			}
			break
		}
	}
	if firmID == 0 {
		pc.SpouseJobSearchMonths = 0
		return
	}
	scaledWage := modern.ScaledNominalAmount(resCity.MedianFormalWage, resCC.CPIIndex, ws.RedenomFactor[resCC.Currency])
	sal, _ := kernel.MulDiv(scaledWage, 85, 100)
	if sal < 100 {
		sal = 100
	}
	if firmID != 0 {
		ws.Graph.Add(kernel.Relation{From: targetSpouse.ID, To: firmID, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
	}
	_ = kernel.SetComponent(targetSpouse, ctx.Components, modern.CompCareer, modern.CareerComponent{
		EmployerID:        firmID,
		EmployerCityID:    pc.ResidenceCityID,
		EmployerCountryID: pc.ResidenceCountryID,
		CareerDefID:       modern.DefaultCareerIDForSector(sectorID),
		SectorID:          sectorID,
		Rung:              1,
		RemoteTier:        modern.RemoteOnsite,
		Currency:          resCC.Currency,
		MonthlySalary:     sal,
		BaseMonthlySalary: sal,
		BandwidthCost:     40,
		Performance:       60,
	})
	pc.SpouseJobSearchMonths = 0
	if ent.ID == ws.ActiveActorID {
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.spouse_host_job_found", map[string]kernel.ParamValue{
			"Target":  kernel.EntityParam(targetSpouse.ID),
			"Country": kernel.EntityParam(pc.ResidenceCountryID),
		}), nil)
	}
}

func (s *System) tickNomadBurnoutAndGlobalOperator(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	resCC *modern.CountryComponent,
) {
	ws := ctx.State
	if slices.Contains(pc.RecentMoveTicks, ws.Clock.Tick) {
		pc.SettledMonthsInCity = 0
	} else if pc.ResidenceCityID != 0 {
		pc.SettledMonthsInCity++
	}
	moves24 := modern.CountMovesInWindow(pc.RecentMoveTicks, ws.Clock.Tick, 24)
	if moves24 >= 3 && !pc.NomadBurnoutActive {
		pc.NomadBurnoutActive = true
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.nomad_burnout_started", nil), nil)
		}
	} else if pc.NomadBurnoutActive && pc.SettledMonthsInCity >= 6 && moves24 < 3 {
		pc.NomadBurnoutActive = false
		if ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("health", kernel.NewTextRef("modern.chron.nomad_burnout_cleared", nil), nil)
		}
	}

	if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
		if av := modern.FindActiveVisa(pc.ActiveVisas, resCC.ISO3, ws.Clock.Tick); av != nil && av.Kind == modern.VisaICT {
			car.ExpatMonthsAbroad++
			_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car)
			if car.ExpatMonthsAbroad >= 18 && !slices.Contains(pc.EarnedTraits, "global_operator") {
				pc.EarnedTraits = append(pc.EarnedTraits, "global_operator")
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.global_operator_earned", nil), nil)
				}
			}
		}
	}
}

func (s *System) tickCrossBorderLDR(ctx *kernel.TickContext, ent *kernel.Entity, pc *modern.PersonComponent) {
	if pc.AgeYears < 18 || pc.ResidenceCountryID == 0 {
		return
	}
	ws := ctx.State
	for _, c := range ws.Contracts.OutflowsForPayer(ent.ID) {
		if c.Kind == "ldr_travel" {
			return
		}
	}
	for _, kind := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(ent.ID, kind) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed || st == modern.StageSeparated {
				continue
			}
			spEnt := ws.Entities.Get(edge.OtherEnd(ent.ID))
			if spEnt == nil || !spEnt.Alive {
				continue
			}
			if spPC, okP, _ := kernel.GetComponent[modern.PersonComponent](spEnt, ctx.Components, modern.CompPerson); okP &&
				spPC.ResidenceCountryID != 0 && spPC.ResidenceCountryID != pc.ResidenceCountryID {
				ent.BaseStats[statStress] = kernel.Clamp(ent.BaseStats[statStress]+1.2, 0, 100)
				return
			}
		}
	}
}

func enqueueWHVSponsorshipInterrupt(ws *kernel.WorldState, firmID kernel.EntityID) {
	for _, p := range ws.PendingInterrupts {
		if p.StoryletID == modern.StoryletWHVSponsorshipOffer {
			return
		}
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", modern.StoryletWHVSponsorshipOffer, ws.Clock.Tick),
		StoryletID: modern.StoryletWHVSponsorshipOffer,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   firmID,
		Title:      kernel.NewTextRef("modern.story.whv_sponsorship_offer.title", nil),
		Body:       kernel.NewTextRef("modern.story.whv_sponsorship_offer.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "accept_whv_sponsorship", Label: kernel.NewTextRef("modern.story.whv_sponsorship_offer.choice_accept", nil)},
			{ID: "decline_whv_sponsorship", Label: kernel.NewTextRef("modern.story.whv_sponsorship_offer.choice_decline", nil)},
		},
	})
}

func enqueueMigrationInterrupt(ws *kernel.WorldState, storyletID string, countryID kernel.EntityID) {
	for _, p := range ws.PendingInterrupts {
		if p.StoryletID == storyletID {
			return
		}
	}
	var choices []kernel.InterruptChoice
	switch storyletID {
	case modern.StoryletImmigrationAsylumDenied:
		choices = []kernel.InterruptChoice{
			{ID: "appeal_asylum", Label: kernel.NewTextRef("modern.story.immigration_asylum_denied.choice_appeal", nil)},
			{ID: "voluntary_return", Label: kernel.NewTextRef("modern.story.immigration_asylum_denied.choice_return", nil)},
		}
	default:
		choices = []kernel.InterruptChoice{
			{ID: "emergency_return", Label: kernel.NewTextRef("modern.story.immigration_status_expiry.choice_return", nil)},
			{ID: "extend_or_switch", Label: kernel.NewTextRef("modern.story.immigration_status_expiry.choice_extend", nil)},
			{ID: "overstay_irregular", Label: kernel.NewTextRef("modern.story.immigration_status_expiry.choice_overstay", nil)},
		}
	}
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d", storyletID, ws.Clock.Tick),
		StoryletID: storyletID,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhasePlayer),
		EventSeq:   ws.NextEventSeq(),
		TargetID:   countryID,
		Title:      kernel.NewTextRef("modern.story."+storyletID+".title", nil),
		Body:       kernel.NewTextRef("modern.story."+storyletID+".body", nil),
		Choices:    choices,
	})
}

func countryIDForISO(ws *kernel.WorldState, reg *kernel.ComponentRegistry, iso3 string) kernel.EntityID {
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, reg, modern.CompCountry); ok && strings.EqualFold(cc.ISO3, iso3) {
				return cid
			}
		}
	}
	return 0
}

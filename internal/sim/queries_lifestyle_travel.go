package sim

import (
	"fmt"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/i18n"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func (e *Engine) QueryTravelCatalog(lang string) []TravelDestinationRow {
	if e == nil || e.State == nil {
		return nil
	}
	ws := e.State
	actor, pc, city, resCC, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	citISO := resolveCountryISO3(ws, e.Components, pc.CitizenshipCountryID)
	cits := modern.EffectiveCitizenships(pc, citISO)
	hasVacHome := false
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if pEnt := ws.Entities.Get(edge.To); pEnt != nil && pEnt.Alive && pEnt.Kind == kernel.KindProperty {
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty); okP && modern.NormalizePropertyUseMode(prop) == modern.PropUseVacation {
				hasVacHome = true
				break
			}
		}
	}
	rows := make([]TravelDestinationRow, 0, len(ws.Entities.ByKind(kernel.KindCountry)))
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil {
			continue
		}
		cc, okC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
		if !okC || cc.ISO3 == "" {
			continue
		}
		isDom := strings.EqualFold(cc.ISO3, resCC.ISO3)
		visaReq := false
		baseUSD := modern.ComputeDestinationTripUSD(isDom, modern.TripStyleStandard, modern.TripCompSolo, hasVacHome)
		if !isDom {
			needsVisa, visaFeeUSD, blocked := modern.RequiresTouristVisa(cits, cc.ISO3, cc.GDPPerCapitaUSD)
			if blocked {
				continue
			}
			if needsVisa {
				visaReq = true
				baseUSD += visaFeeUSD
			}
		}
		costLocal, _ := e.actorHealthServiceCost(ws, actor, &city, &resCC, baseUSD, false)
		rows = append(rows, TravelDestinationRow{
			ISO3:          strings.ToUpper(cc.ISO3),
			CountryName:   e.RenderTextRef(lang, cEnt.NameRef),
			Currency:      cc.Currency,
			VisaRequired:  visaReq,
			IsDomestic:    isDom,
			Visited:       slices.Contains(pc.VisitedISO3s, strings.ToUpper(cc.ISO3)),
			BaseCostLocal: costLocal,
			BaseCostText:  e.FormatDisplayMoney(costLocal, resCC.Currency),
		})
	}
	slices.SortFunc(rows, func(a, b TravelDestinationRow) int {
		if a.IsDomestic != b.IsDomestic {
			if a.IsDomestic {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ISO3, b.ISO3)
	})
	return rows
}

func (e *Engine) formatMemorialSubtitle(lang string, actor *kernel.Entity, pc modern.PersonComponent, fullName string, ageYears int, alive bool) string {
	if lang == "ru" {
		if !alive {
			nameGen := fullName
			if e.Bundle != nil && e.Bundle.Catalog != nil {
				g := e.personGenderAtTick(lang, pc, e.State.Clock.Tick)
				nameGen = e.Bundle.Catalog.InflectText("ru", fullName, i18n.CaseGen, g, i18n.ClassPersonFull, actor.DefID, pc.CulturePoolID, true)
			}
			return fmt.Sprintf("Памяти %s — прожито %d %s", nameGen, ageYears, i18n.FormatAgeRU(ageYears, false))
		}
		return fmt.Sprintf("%s на пенсии в %d %s — выберите наследие", fullName, ageYears, i18n.FormatAgeRU(ageYears, false))
	}
	if !alive {
		unit := "years"
		if ageYears == 1 {
			unit = "year"
		}
		return fmt.Sprintf("In memory of %s — lived %d %s", fullName, ageYears, unit)
	}
	return fmt.Sprintf("%s retired at age %d — choose your legacy", fullName, ageYears)
}

// AssetLiquidationPreset describes one quantity preset in the Markets [S] Liquidation Modal.
type LifestyleOptionRow struct {
	Tier             string
	Label            string
	MonthlyCostLocal kernel.Amount
	MonthlyCostText  string
	BWCost           int
	StressDelta      float64
	HealthCueText    string
	RepCueText       string
	Current          bool
	Unaffordable     bool
	AgeLocked        bool
}

// QueryLifestyleOptions projects all 5 canonical lifestyle tiers with real localized upkeep & deltas.
func (e *Engine) QueryLifestyleOptions(lang string) []LifestyleOptionRow {
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return nil
	}
	ws := e.State
	actor, pc, city, cc, err := e.activeActorContext(ws)
	if err != nil {
		return nil
	}
	cashLocal := ws.Ledger.Balance(actor.ID, cc.Currency)
	ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
	sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
	agg := e.itemAggregateEffects(ws, actor.ID)
	hobPtr := e.actorHobbies(ws, actor)

	var leaseRent kernel.Amount
	if pc.PrimaryLeaseContractID != 0 {
		if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
			leaseRent = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
		}
	}

	tiers := []struct {
		tier   string
		bw     int
		stress float64
		hpCue  string
		repCue string
	}{
		{
			tier:   modern.LifestyleFrugal,
			bw:     8,
			stress: 3.0,
			hpCue:  pick("0", "0"),
			repCue: pick("Minimal budget", "Миним. статус"),
		},
		{
			tier:   modern.LifestyleModest,
			bw:     5,
			stress: 0.0,
			hpCue:  pick("0", "0"),
			repCue: pick("Balanced baseline", "Стандарт"),
		},
		{
			tier:   modern.LifestyleComfortable,
			bw:     6,
			stress: -2.0,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("Warm hosting", "Уют и гости"),
		},
		{
			tier:   modern.LifestyleLuxury,
			bw:     12,
			stress: -3.5,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("+Elite prestige", "+Престиж"),
		},
		{
			tier:   modern.LifestyleUltra,
			bw:     15,
			stress: -4.5,
			hpCue:  pick("+0.25/mo buffer", "+0.25/мес. буфер"),
			repCue: pick("+Ultra status & events", "+Ультра-статус"),
		},
	}

	curTier := pc.LifestyleTier
	if curTier == "" {
		curTier = modern.LifestyleModest
	}
	costs := make([]kernel.Amount, len(tiers))
	var currentCost kernel.Amount
	for i, spec := range tiers {
		probePC := pc
		probePC.LifestyleTier = spec.tier
		_, livEst, totEst := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, probePC, ownsPrimary, sharedHousing, agg)
		adjLiv := household.ApplyGardeningLivingDiscount(livEst, hobPtr)
		if adjLiv < livEst {
			totEst -= (livEst - adjLiv)
		}
		if leaseRent > 0 {
			totEst = leaseRent + adjLiv
		}
		costs[i] = totEst
		if spec.tier == curTier {
			currentCost = totEst
		}
	}

	out := make([]LifestyleOptionRow, 0, len(tiers))
	for i, spec := range tiers {
		totEst := costs[i]
		isCurrent := spec.tier == curTier
		// P0-3: Switching to Frugal or any cheaper tier than current is always allowed even at $0 cash / negative net worth.
		isCheaperOrFrugal := spec.tier == modern.LifestyleFrugal || (currentCost > 0 && totEst < currentCost)
		unaffordable := cashLocal < totEst && !isCheaperOrFrugal
		out = append(out, LifestyleOptionRow{
			Tier:             spec.tier,
			Label:            e.RenderTextRef(lang, kernel.NewTextRef("modern.lifestyle."+spec.tier, nil)),
			MonthlyCostLocal: totEst,
			MonthlyCostText:  e.FormatDisplayMoney(totEst, cc.Currency),
			BWCost:           spec.bw,
			StressDelta:      spec.stress,
			HealthCueText:    spec.hpCue,
			RepCueText:       spec.repCue,
			Current:          isCurrent,
			Unaffordable:     unaffordable,
			AgeLocked:        pc.AgeYears < 18,
		})
	}
	return out
}

// ChroniclePageView holds a filtered and paginated slice of the Chronicle reverse-chronological log.

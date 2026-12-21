package sim

import (
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// FamilyOfficeView projects the active actor's SFO/MFO state and 2/20 waterfall metrics for TUI rendering (v1.4.0).
type FamilyOfficeView struct {
	Established       bool
	FOID              kernel.EntityID
	Tier              string
	Strategy          string
	Currency          kernel.ResourceID
	TotalNAV          kernel.Amount
	LiquidCash        kernel.Amount
	GPCapital         kernel.Amount
	GPEquity          kernel.Amount
	ExternalLPCapital kernel.Amount
	ExternalLPNAV     kernel.Amount
	HighWaterMark     kernel.Amount
	AccruedCarry      kernel.Amount
	MonthlyOpEx       kernel.Amount
	EligibleForSFO    bool
	EligibleForMFO    bool
	MaxAdditionalLP   kernel.Amount
}

// QueryFamilyOffice returns the active actor's Family Office summary.
func (e *Engine) QueryFamilyOffice(_ string) FamilyOfficeView {
	var out FamilyOfficeView
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	actor, pc, _, cc, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	cpi := cc.CPIIndex
	if cpi <= 0 {
		cpi = 1.0
	}
	nwUSD := modern.EstimateNetWorthUSD(ws, e.Components, actor.ID)
	minNW := kernel.Amount(float64(modern.FOMinNetWorthUSD) * cpi)
	out.Currency = cc.Currency
	out.EligibleForSFO = nwUSD >= minNW && pc.FamilyOfficeID == 0
	if pc.FamilyOfficeID == 0 {
		return out
	}
	foEnt := ws.Entities.Get(pc.FamilyOfficeID)
	if foEnt == nil || !foEnt.Alive {
		return out
	}
	fo, ok, _ := kernel.GetComponent[modern.FamilyOfficeComponent](foEnt, e.Components, modern.CompFamilyOffice)
	if !ok {
		return out
	}
	nav, liquid := modern.ComputeFamilyOfficeNAV(ws, e.Components, foEnt.ID, fo.Currency)
	gpEq := modern.ComputeFamilyOfficeGPEquity(nav, fo)
	var opex kernel.Amount
	if fo.OpExContractID != 0 && ws.Contracts != nil {
		if oc := ws.Contracts.Get(fo.OpExContractID); oc != nil && oc.Active {
			opex = oc.Amount
		}
	}
	rep := actor.BaseStats["core:stat:reputation"]
	invCount := len(ws.Graph.Outgoing(actor.ID, kernel.RelInvestor))
	hasTrack := ws.Clock.Tick >= fo.FoundedTick+modern.FOMFOTrackMonths
	_, mr, _ := modern.FindMacroRegime(ws, e.Components)
	_, hasCredit := modern.HasActiveShock(mr, modern.ShockCreditCrisis, fo.CountryID)
	gpUSD := modern.ConvertCurrencyFX(ws, fo.GPCapital, fo.Currency, kernel.ReserveCurrency)
	maxRaiseUSD := modern.ComputeFOMaxLPFundraiseUSD(gpUSD, rep, hasCredit)
	curLPUSD := modern.ConvertCurrencyFX(ws, fo.ExternalLPCapital, fo.Currency, kernel.ReserveCurrency)
	remCapUSD := max(kernel.Amount(0), maxRaiseUSD-curLPUSD)

	out.Established = true
	out.FOID = foEnt.ID
	out.Tier = fo.Tier
	out.Strategy = fo.Strategy
	out.Currency = fo.Currency
	out.TotalNAV = nav
	out.LiquidCash = liquid
	out.GPCapital = fo.GPCapital
	out.GPEquity = gpEq
	out.ExternalLPCapital = fo.ExternalLPCapital
	out.ExternalLPNAV = fo.ExternalLPNAV
	out.HighWaterMark = fo.HighWaterMark
	out.AccruedCarry = fo.AccruedCarry
	out.MonthlyOpEx = opex
	out.EligibleForMFO = (hasTrack || (rep >= 70.0 && invCount >= 2)) && remCapUSD > 0
	out.MaxAdditionalLP = modern.ConvertCurrencyFX(ws, remCapUSD, kernel.ReserveCurrency, fo.Currency)
	return out
}

// RemittanceRecipientDTO describes an eligible family recipient for remittances or family-reunification sponsorship (v1.4.0).
type RemittanceRecipientDTO struct {
	PersonID         kernel.EntityID
	Name             string
	RelationKind     string
	CountryISO3      string
	Currency         kernel.ResourceID
	Abroad           bool
	CorridorFeeBps   int64
	CorridorBlocked  bool
	ActiveMonthly    kernel.Amount
	TotalSentUSD     kernel.Amount
	SponsorshipState string // "" | queued | arrived | denied
}

// RemittanceOverview summarizes the actor's diaspora remittance corridors and sponsorships (v1.4.0).
type RemittanceOverview struct {
	SendCurrency kernel.ResourceID
	Recipients   []RemittanceRecipientDTO
}

// QueryRemittances returns eligible living family recipients and active standing remittance orders.
func (e *Engine) QueryRemittances(lang string) RemittanceOverview {
	var out RemittanceOverview
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	actor, pc, _, fromCC, err := e.activeActorContext(ws)
	if err != nil {
		return out
	}
	out.SendCurrency = fromCC.Currency
	seen := make(map[kernel.EntityID]bool)
	for _, kind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild, kernel.RelGrandparent} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			if seen[edge.To] {
				continue
			}
			rEnt := ws.Entities.Get(edge.To)
			if rEnt == nil || !rEnt.Alive || rEnt.Kind != kernel.KindPerson {
				continue
			}
			seen[edge.To] = true
			rPC, okR, _ := kernel.GetComponent[modern.PersonComponent](rEnt, e.Components, modern.CompPerson)
			if !okR {
				continue
			}
			var toCC modern.CountryComponent
			if tEnt := ws.Entities.Get(rPC.ResidenceCountryID); tEnt != nil {
				toCC, _, _ = kernel.GetComponent[modern.CountryComponent](tEnt, e.Components, modern.CompCountry)
			}
			recvCcy := toCC.Currency
			if recvCcy == "" {
				recvCcy = fromCC.Currency
			}
			var maxSanc float64
			for _, rid := range ws.Graph.FindBetween(pc.ResidenceCountryID, rPC.ResidenceCountryID, kernel.RelSanctions) {
				if se := ws.Graph.Edges[rid]; se != nil && se.Strength > maxSanc {
					maxSanc = se.Strength
				}
			}
			feeBps, blocked := modern.ComputeRemittanceCorridorFeeBps(
				fromCC.ISO3, toCC.ISO3, fromCC.Currency, recvCcy,
				fromCC.PassportTier, toCC.PassportTier, maxSanc, toCC.CapitalControlRate,
			)
			var activeMo, totalSent kernel.Amount
			for _, ord := range pc.Remittances {
				if ord.RecipientID == rEnt.ID {
					if ord.Active {
						activeMo = ord.MonthlyAmountMinor
					}
					totalSent += ord.TotalSentUSD
				}
			}
			var spStatus string
			for _, sr := range pc.SponsoredRelatives {
				if sr.RelativeID == rEnt.ID {
					spStatus = sr.Status
				}
			}
			name := rPC.FullNameEN
			if lang == "ru" && rPC.FullNameRU != "" {
				name = rPC.FullNameRU
			}
			out.Recipients = append(out.Recipients, RemittanceRecipientDTO{
				PersonID:         rEnt.ID,
				Name:             name,
				RelationKind:     kind,
				CountryISO3:      toCC.ISO3,
				Currency:         recvCcy,
				Abroad:           rPC.ResidenceCountryID != pc.ResidenceCountryID,
				CorridorFeeBps:   feeBps,
				CorridorBlocked:  blocked,
				ActiveMonthly:    activeMo,
				TotalSentUSD:     totalSent,
				SponsorshipState: spStatus,
			})
		}
	}
	slices.SortFunc(out.Recipients, func(a, b RemittanceRecipientDTO) int {
		if a.PersonID < b.PersonID {
			return -1
		}
		if a.PersonID > b.PersonID {
			return 1
		}
		return 0
	})
	return out
}

// GeopoliticsEdgeDTO describes one active bilateral sanctions, trade pact, or tariff relation (v1.4.0).
type GeopoliticsEdgeDTO struct {
	Kind     string // sanctions | trade_pact | tariffs
	FromISO3 string
	ToISO3   string
	Strength float64
}

// GeopoliticsView summarizes active bilateral diplomatic relations and actor frozen-asset status (v1.4.0 / v2.3.0).
type GeopoliticsView struct {
	Edges             []GeopoliticsEdgeDTO
	HasFrozenAssets   bool
	FrozenOffshore    kernel.Amount
	EscrowTotalUSD    kernel.Amount
	FrozenEscrowByCcy map[kernel.ResourceID]kernel.Amount
}

// QueryGeopolitics returns sorted active sanctions, trade pacts, tariffs, and actor frozen status.
func (e *Engine) QueryGeopolitics(_ string) GeopoliticsView {
	var out GeopoliticsView
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	isoByID := make(map[kernel.EntityID]string)
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		if cEnt := ws.Entities.Get(cid); cEnt != nil {
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				isoByID[cid] = cc.ISO3
			}
		}
	}
	for _, kind := range []string{kernel.RelSanctions, kernel.RelTradePact, kernel.RelTariffs} {
		for _, edge := range ws.Graph.ByKind(kind) {
			fISO := isoByID[edge.From]
			tISO := isoByID[edge.To]
			if fISO == "" || tISO == "" {
				continue
			}
			out.Edges = append(out.Edges, GeopoliticsEdgeDTO{
				Kind:     kind,
				FromISO3: fISO,
				ToISO3:   tISO,
				Strength: edge.Strength,
			})
		}
	}
	resCcy := ws.ReserveCurrency()
	if actor, pc, _, _, err := e.activeActorContext(ws); err == nil {
		out.HasFrozenAssets = e.actorHasFrozenAssets(ws, actor.ID, pc)
		out.FrozenOffshore = pc.FrozenOffshoreUSD
		if len(pc.FrozenEscrowByCcy) > 0 {
			out.FrozenEscrowByCcy = make(map[kernel.ResourceID]kernel.Amount, len(pc.FrozenEscrowByCcy))
			for ccy, amt := range pc.FrozenEscrowByCcy {
				if amt > 0 {
					out.FrozenEscrowByCcy[ccy] = amt
					out.EscrowTotalUSD += modern.ConvertCurrencyFX(ws, amt, ccy, resCcy)
				}
			}
		}
	}
	return out
}

package sim

import (
	"cmp"
	"fmt"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
)

// EstateCandidateDTO represents a sorted candidate person for Primary Heir or Minor Guardian selection.
type EstateCandidateDTO struct {
	PersonID     kernel.EntityID
	Name         string
	RelationText string
	AgeYears     int
	EligibleHeir bool
	EligibleBiz  bool
}

// BusinessHandoverDTO summarizes succession state for one player-owned KindBusiness entity.
type BusinessHandoverDTO struct {
	BusinessID         kernel.EntityID
	Name               string
	HeirGMID           kernel.EntityID
	HeirGMName         string
	HandoverActive     bool
	HandoverMonthsLeft int
}

// EstateSharePreviewDTO summarizes one projected recipient share from ComputeEstateDistribution.
type EstateSharePreviewDTO struct {
	RecipientID   kernel.EntityID
	RecipientName string
	Role          string
	AmountLocal   kernel.Amount
	Currency      kernel.ResourceID
}

// EstateOverviewDTO projects full v0.13.3 jurisdiction heirship, formal will, term life, custody, and handover state.
type EstateOverviewDTO struct {
	ISO3                    string
	Currency                kernel.ResourceID
	BaseHeirship            string
	EffectiveHeirship       string
	HeirshipLabel           string
	SupportsCivilWillOptOut bool
	CanUseCivilWillOptOut   bool
	CivilWillOptOut         bool
	WillPreset              string
	WillPresetLabel         string
	ProbatePct              int64
	PrimaryHeirID           kernel.EntityID
	PrimaryHeirName         string
	GuardianID              kernel.EntityID
	GuardianName            string
	InheritanceTaxRate      float64
	EstateExemptionUSD      kernel.Amount
	NetWorthUSD             kernel.Amount
	EstEstateTaxLocal       kernel.Amount
	EstProbateFeeLocal      kernel.Amount
	TermLifeActive          bool
	TermLifeSource          string
	TermLifeTier            string
	TermLifeFaceLocal       kernel.Amount
	TermLifeMonthlyLocal    kernel.Amount
	TermLifeExpiresAge      int
	CanEnrollTermLife       bool
	MinorChildrenCount      int
	CustodySummaryText      string
	HeirCandidates          []EstateCandidateDTO
	GuardianCandidates      []EstateCandidateDTO
	BusinessHandoverRows    []BusinessHandoverDTO
	PreviewShares           []EstateSharePreviewDTO
}

// QueryEstateOverview builds the complete v0.13.3 estate, will, custody, term life, and business handover projection.
func (e *Engine) QueryEstateOverview(lang string) EstateOverviewDTO {
	ws := e.State
	ru := lang == "ru"
	ov := EstateOverviewDTO{}
	if ws == nil || ws.ActiveActorID == 0 {
		return ov
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return ov
	}
	pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !okP {
		return ov
	}
	txCountryID := pc.TaxResidencyCountryID
	if txCountryID == 0 {
		txCountryID = pc.ResidenceCountryID
	}
	cEnt := ws.Entities.Get(txCountryID)
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	if cEnt == nil || cityEnt == nil {
		return ov
	}
	cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry)
	city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
	if !okCC || !okCi {
		return ov
	}
	soc, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
	ov.ISO3 = cc.ISO3
	ov.Currency = cc.Currency
	if base, ok := modern.ForcedHeirshipForISO(cc.ISO3); ok {
		ov.BaseHeirship = base
	} else {
		ov.BaseHeirship = modern.HeirshipCivilLawForced
	}
	rel := modern.ReligionID(pc.ReligionID)
	isMuslim := rel == modern.ReligionSunniIslam || rel == modern.ReligionShiaIslam
	ov.SupportsCivilWillOptOut = modern.SupportsCivilWillOptOut(cc.ISO3)
	ov.CanUseCivilWillOptOut = ov.SupportsCivilWillOptOut && !isMuslim
	ov.CivilWillOptOut = soc.Will.CivilWillOptOut && ov.CanUseCivilWillOptOut

	ov.EffectiveHeirship = modern.EffectiveForcedHeirship(cc.ISO3, ov.CivilWillOptOut, rel)
	ov.HeirshipLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.heirship."+ov.EffectiveHeirship, nil))

	ov.WillPreset = modern.NormalizeWillPreset(soc.Will.Preset)
	ov.WillPresetLabel = e.RenderTextRef(lang, kernel.NewTextRef("modern.will."+ov.WillPreset, nil))
	ov.ProbatePct = modern.ProbateRateBps(ov.WillPreset) / 100
	ov.PrimaryHeirID = soc.Will.PrimaryHeirID
	if ov.PrimaryHeirID != 0 {
		if ent := ws.Entities.Get(ov.PrimaryHeirID); ent != nil {
			ov.PrimaryHeirName = e.RenderTextRef(lang, ent.NameRef)
		}
	}
	ov.GuardianID = soc.Will.GuardianID
	if ov.GuardianID != 0 {
		if ent := ws.Entities.Get(ov.GuardianID); ent != nil {
			ov.GuardianName = e.RenderTextRef(lang, ent.NameRef)
		}
	}

	ov.InheritanceTaxRate = cc.InheritanceTaxRate
	ov.EstateExemptionUSD = modern.EstateExemptionUSDForISO(cc.ISO3)
	ov.NetWorthUSD = e.NetWorthUSD(actor.ID)
	localBal := ws.Ledger.Balance(actor.ID, cc.Currency)
	fx := ws.Ledger.FXRates[cc.Currency]
	if fx <= 0 {
		fx = 1.0
	}
	ov.EstEstateTaxLocal = modern.ComputeEstateTaxLocal(localBal, cc.InheritanceTaxRate, cc.ISO3, fx)
	afterTax := max(localBal-ov.EstEstateTaxLocal, 0)
	if prob, pErr := kernel.MulDiv(afterTax, modern.ProbateRateBps(ov.WillPreset), 10_000); pErr == nil {
		ov.EstProbateFeeLocal = prob
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	face, tCcy, src := activeTermLifeCoverage(ws, e.Components, actor.ID, scaledWage, cc.Currency)
	ov.TermLifeFaceLocal = face
	ov.TermLifeSource = src
	ov.TermLifeActive = face > 0
	ov.TermLifeTier = soc.TermLifeTier
	if src == "shop" && ov.TermLifeTier == "" {
		ov.TermLifeTier = modern.TermLifeTier5x
	}
	ov.TermLifeExpiresAge = soc.TermLifeExpiresAge
	if ov.TermLifeExpiresAge == 0 && ov.TermLifeActive {
		ov.TermLifeExpiresAge = modern.TermLifeExpireAge
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && c.Kind == "term_life" && c.Resource == tCcy {
			ov.TermLifeMonthlyLocal = c.Amount
			break
		}
	}
	ov.CanEnrollTermLife = pc.AgeYears >= modern.TermLifeMinAge && pc.AgeYears <= modern.TermLifeMaxEntryAge

	// Custody summary across living minor children.
	var hasShared, hasPrimaryActor, hasPrimaryOther bool
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		cEnt := ws.Entities.Get(edge.To)
		if cEnt == nil || !cEnt.Alive {
			continue
		}
		if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, e.Components, modern.CompPerson); okC && cpc.AgeYears < 18 {
			ov.MinorChildrenCount++
			switch modern.RelationCustody(edge) {
			case modern.CustodyPrimaryActor:
				hasPrimaryActor = true
			case modern.CustodyPrimaryOther:
				hasPrimaryOther = true
			default:
				hasShared = true
			}
		}
	}
	switch {
	case ov.MinorChildrenCount == 0:
		if ru {
			ov.CustodySummaryText = "Нет несовершеннолетних детей"
		} else {
			ov.CustodySummaryText = "No minor children"
		}
	case hasPrimaryActor && !hasShared && !hasPrimaryOther:
		ov.CustodySummaryText = e.RenderTextRef(lang, kernel.NewTextRef("modern.custody.primary_actor", nil))
	case hasPrimaryOther && !hasShared && !hasPrimaryActor:
		ov.CustodySummaryText = e.RenderTextRef(lang, kernel.NewTextRef("modern.custody.primary_other", nil))
	default:
		ov.CustodySummaryText = e.RenderTextRef(lang, kernel.NewTextRef("modern.custody.shared", nil))
	}

	// Deterministic candidate lists (Heirs, Guardians, Businesses).
	seen := map[kernel.EntityID]bool{actor.ID: true}
	for _, rk := range []string{kernel.RelChild, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelSibling, kernel.RelFriend, kernel.RelPeer} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, rk) {
			otherID := edge.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || !ent.Alive || ent.Kind != kernel.KindPerson {
				continue
			}
			cpc, okP, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
			if !okP {
				continue
			}
			seen[otherID] = true
			cand := EstateCandidateDTO{
				PersonID:     otherID,
				Name:         e.RenderTextRef(lang, ent.NameRef),
				RelationText: e.RenderTextRef(lang, kernel.NewTextRef("modern.rel."+rk, nil)),
				AgeYears:     cpc.AgeYears,
				EligibleHeir: true,
				EligibleBiz:  rk == kernel.RelChild && cpc.AgeYears >= 18 && cpc.LegalStatus != modern.LegalStatusIncarcerated,
			}
			ov.HeirCandidates = append(ov.HeirCandidates, cand)
			if cpc.AgeYears >= 18 && cpc.LegalStatus != modern.LegalStatusIncarcerated {
				ov.GuardianCandidates = append(ov.GuardianCandidates, cand)
			}
		}
	}
	slices.SortFunc(ov.HeirCandidates, func(a, b EstateCandidateDTO) int {
		return cmp.Compare(a.PersonID, b.PersonID)
	})
	slices.SortFunc(ov.GuardianCandidates, func(a, b EstateCandidateDTO) int {
		return cmp.Compare(a.PersonID, b.PersonID)
	})

	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		bEnt := ws.Entities.Get(edge.To)
		if bEnt == nil || !bEnt.Alive || bEnt.Kind != kernel.KindBusiness {
			continue
		}
		fc, okF, _ := kernel.GetComponent[modern.FirmComponent](bEnt, e.Components, modern.CompFirm)
		if !okF || !fc.PlayerOwned {
			continue
		}
		heirName := ""
		if fc.HeirGMID != 0 {
			if hEnt := ws.Entities.Get(fc.HeirGMID); hEnt != nil {
				heirName = e.RenderTextRef(lang, hEnt.NameRef)
			}
		}
		remM := 0
		if fc.HandoverBonusUntil > ws.Clock.Tick {
			remM = int(fc.HandoverBonusUntil - ws.Clock.Tick)
		}
		ov.BusinessHandoverRows = append(ov.BusinessHandoverRows, BusinessHandoverDTO{
			BusinessID:         bEnt.ID,
			Name:               e.RenderTextRef(lang, bEnt.NameRef),
			HeirGMID:           fc.HeirGMID,
			HeirGMName:         heirName,
			HandoverActive:     fc.HasGM && fc.HeirGMID != 0 && remM > 0,
			HandoverMonthsLeft: remM,
		})
	}
	slices.SortFunc(ov.BusinessHandoverRows, func(a, b BusinessHandoverDTO) int {
		return cmp.Compare(a.BusinessID, b.BusinessID)
	})

	// Preview estate shares on remaining net local cash.
	netDist := max(afterTax-ov.EstProbateFeeLocal, 0)
	if netDist > 0 {
		spouseID, children := collectLivingEstateFamily(ws, e.Components, actor.ID)
		fallback := ov.PrimaryHeirID
		if fallback == 0 && len(ov.HeirCandidates) > 0 {
			fallback = ov.HeirCandidates[0].PersonID
		}
		shares := modern.ComputeEstateDistribution(modern.EstateDistInput{
			NetDistributable: netDist,
			ISO3:             cc.ISO3,
			Tradition:        ov.EffectiveHeirship,
			Will:             soc.Will,
			SpouseID:         spouseID,
			Children:         children,
			FallbackHeirID:   fallback,
		})
		for _, s := range shares {
			rName := fmt.Sprintf("#%d", s.RecipientID)
			if rEnt := ws.Entities.Get(s.RecipientID); rEnt != nil {
				rName = e.RenderTextRef(lang, rEnt.NameRef)
			}
			ov.PreviewShares = append(ov.PreviewShares, EstateSharePreviewDTO{
				RecipientID:   s.RecipientID,
				RecipientName: rName,
				Role:          s.Role,
				AmountLocal:   s.Amount,
				Currency:      cc.Currency,
			})
		}
	}
	return ov
}

func collectLivingEstateFamily(ws *kernel.WorldState, comps *kernel.ComponentRegistry, personID kernel.EntityID) (spouseID kernel.EntityID, children []modern.EstateChildInfo) {
	for _, rk := range []string{kernel.RelSpouse, kernel.RelCivilPartner} {
		for _, edge := range ws.Graph.Outgoing(personID, rk) {
			st := modern.RelationStage(edge)
			if st == modern.StageDivorced || st == modern.StageWidowed {
				continue
			}
			spEnt := ws.Entities.Get(edge.OtherEnd(personID))
			if spEnt != nil && spEnt.Alive && (spouseID == 0 || spEnt.ID < spouseID) {
				spouseID = spEnt.ID
			}
		}
	}
	seenChild := map[kernel.EntityID]bool{}
	for _, edge := range ws.Graph.Outgoing(personID, kernel.RelChild) {
		cid := edge.To
		if seenChild[cid] {
			continue
		}
		cEnt := ws.Entities.Get(cid)
		if cEnt == nil || !cEnt.Alive || cEnt.Kind != kernel.KindPerson {
			continue
		}
		cpc, ok, _ := kernel.GetComponent[modern.PersonComponent](cEnt, comps, modern.CompPerson)
		if !ok {
			continue
		}
		seenChild[cid] = true
		children = append(children, modern.EstateChildInfo{
			ID:      cid,
			IsMinor: cpc.AgeYears < 18,
		})
	}
	slices.SortFunc(children, func(a, b modern.EstateChildInfo) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return spouseID, children
}

package sim

import (
	"cmp"
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// EstateCandidateDTO represents a sorted candidate person for Primary Heir or Minor Guardian selection.
type EstateCandidateDTO struct {
	PersonID     kernel.EntityID
	Name         string
	RelationText string
	AgeYears     int
	IsChild      bool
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

// ChildTrustCandidateDTO summarizes one living child eligible for a TrustKindChildTrust (v0.20.5).
type ChildTrustCandidateDTO struct {
	ChildID          kernel.EntityID
	ChildName        string
	AgeYears         int
	ActiveTrustCount int
	TotalEscrowLocal kernel.Amount
	TotalEscrowText  string
	Currency         kernel.ResourceID
}

// EstateOverviewDTO projects full v0.13.3/v0.20.5 jurisdiction heirship, formal will, philanthropy, trusts, term life, and handover state.
type EstateOverviewDTO struct {
	ISO3                     string
	Currency                 kernel.ResourceID
	BaseHeirship             string
	EffectiveHeirship        string
	HeirshipLabel            string
	SupportsCivilWillOptOut  bool
	CanUseCivilWillOptOut    bool
	CivilWillOptOut          bool
	WillPreset               string
	WillPresetLabel          string
	CharitySharePct          int64
	CharityShareBps          int64
	ProbatePct               int64
	PrimaryHeirID            kernel.EntityID
	PrimaryHeirName          string
	GuardianID               kernel.EntityID
	GuardianName             string
	InheritanceTaxRate       float64
	EstateExemptionUSD       kernel.Amount
	NetWorthUSD              kernel.Amount
	EstEstateTaxLocal        kernel.Amount
	EstProbateFeeLocal       kernel.Amount
	TermLifeActive           bool
	TermLifeSource           string
	TermLifeTier             string
	TermLifeFaceLocal        kernel.Amount
	TermLifeMonthlyLocal     kernel.Amount
	TermLifeExpiresAge       int
	CanEnrollTermLife        bool
	MinorChildrenCount       int
	CustodySummaryText       string
	HeirCandidates           []EstateCandidateDTO
	GuardianCandidates       []EstateCandidateDTO
	BusinessHandoverRows     []BusinessHandoverDTO
	PreviewShares            []EstateSharePreviewDTO
	ChildTrusts              []ChildTrustCandidateDTO
	ChildTrustCooldownMonths int
	ChildTrustMinLocal       kernel.Amount
	ChildTrustMinText        string
	FoundationActive         bool
	FoundationFocus          string
	FoundationFocusText      string
	FoundationCorpusLocal    kernel.Amount
	FoundationCorpusText     string
	FoundationGrantsPaidText string
	FoundationMinLocal       kernel.Amount
	FoundationMinText        string
	TotalCharityDonatedUSD   kernel.Amount
	TotalCharityDonatedText  string
	YTDCharityHeadroomText   string
	CharityRebateRatePct     float64
	SuggestedDonationLocal   kernel.Amount
	SuggestedDonationText    string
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
	ov.CharityShareBps = modern.ComputeEstateCharityShareBps(soc.Will)
	ov.CharitySharePct = ov.CharityShareBps / 100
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
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])

	charityPoolForPreview := cc.HouseholdPoolID
	if pc.Foundation != nil && pc.Foundation.EscrowEntityID != 0 {
		charityPoolForPreview = pc.Foundation.EscrowEntityID
		ov.FoundationActive = true
		ov.FoundationFocus = modern.NormalizeFoundationFocus(pc.Foundation.Focus)
		ov.FoundationFocusText = e.RenderTextRef(lang, kernel.NewTextRef("modern.foundation.focus."+ov.FoundationFocus, nil))
		ov.FoundationCorpusLocal = ws.Ledger.Balance(pc.Foundation.EscrowEntityID, pc.Foundation.Currency)
		ov.FoundationCorpusText = e.FormatDisplayMoney(ov.FoundationCorpusLocal, pc.Foundation.Currency)
		ov.FoundationGrantsPaidText = e.FormatDisplayMoney(pc.Foundation.TotalGrantsPaid, pc.Foundation.Currency)
	}
	ov.FoundationMinLocal = max(modern.ConvertCurrencyFX(ws, modern.FoundationMinCorpusUSD, kernel.ReserveCurrency, cc.Currency), 10_000)
	ov.FoundationMinText = e.FormatDisplayMoney(ov.FoundationMinLocal, cc.Currency)
	ov.TotalCharityDonatedUSD = pc.TotalCharityDonatedUSD
	ov.TotalCharityDonatedText = e.FormatDisplayMoney(pc.TotalCharityDonatedUSD, kernel.ReserveCurrency)

	effTaxRate, _ := modern.ComputeEffectiveTaxRateForCharity(ws, e.Components, pc)
	ov.CharityRebateRatePct = effTaxRate * 100.0
	curYear := int(ws.Clock.Tick / 12)
	ytdChar := pc.YTDCharitableGivingLocal
	if pc.YTDCharityResetYear != curYear {
		ytdChar = 0
	}
	annInc := modern.EstimateAnnualTaxableIncomeLocal(ws, e.Components, actor.ID, cc.Currency)
	annCap, _ := kernel.MulDiv(annInc, modern.CharityMaxDeductibleIncomeBps, 10_000)
	headroom := max(annCap-ytdChar, 0)
	ov.YTDCharityHeadroomText = e.FormatDisplayMoney(headroom, cc.Currency)
	ov.SuggestedDonationLocal = max(scaledWage/4, 10_000)
	ov.SuggestedDonationText = e.FormatDisplayMoney(ov.SuggestedDonationLocal, cc.Currency)
	ov.ChildTrustMinLocal = max(scaledWage, 10_000)
	ov.ChildTrustMinText = e.FormatDisplayMoney(ov.ChildTrustMinLocal, cc.Currency)
	ov.ChildTrustCooldownMonths = childTrustCooldownRemaining(ws, e.Components, actor.ID, pc)

	spouseID, children := collectLivingEstateFamily(ws, e.Components, actor.ID)
	taxBaseForPreview := localBal
	var taxExemptCharityAmt kernel.Amount
	if ov.WillPreset == modern.WillPresetCharityLegacy && localBal > 0 && charityPoolForPreview != 0 {
		preShares := modern.ComputeEstateDistribution(modern.EstateDistInput{
			NetDistributable: localBal,
			ISO3:             cc.ISO3,
			Tradition:        ov.EffectiveHeirship,
			Will:             soc.Will,
			SpouseID:         spouseID,
			Children:         children,
			FallbackHeirID:   ov.PrimaryHeirID,
			CharityPoolID:    charityPoolForPreview,
		})
		for _, sh := range preShares {
			if sh.Role == "charity" {
				taxExemptCharityAmt += sh.Amount
			}
		}
		taxBaseForPreview = max(localBal-taxExemptCharityAmt, 0)
	}
	ov.EstEstateTaxLocal = modern.ComputeEstateTaxLocal(taxBaseForPreview, cc.InheritanceTaxRate, cc.ISO3, fx)
	afterTax := max(taxBaseForPreview-ov.EstEstateTaxLocal, 0)
	if prob, pErr := kernel.MulDiv(afterTax, modern.ProbateRateBps(ov.WillPreset), 10_000); pErr == nil {
		ov.EstProbateFeeLocal = prob
	}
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
		if cpc, okC, _ := kernel.GetComponent[modern.PersonComponent](cEnt, e.Components, modern.CompPerson); okC {
			activeTrusts := 0
			var escrowSum kernel.Amount
			for _, tf := range cpc.TrustFunds {
				if tf.Kind == modern.TrustKindChildTrust && (tf.Status == modern.TrustStatusLocked || tf.Status == modern.TrustStatusStipulationPending) {
					activeTrusts++
					if tf.EscrowEntityID != 0 {
						escrowSum += modern.ConvertCurrencyFX(ws, ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency), tf.Currency, cc.Currency)
					}
				}
			}
			ov.ChildTrusts = append(ov.ChildTrusts, ChildTrustCandidateDTO{
				ChildID:          cEnt.ID,
				ChildName:        e.RenderTextRef(lang, cEnt.NameRef),
				AgeYears:         cpc.AgeYears,
				ActiveTrustCount: activeTrusts,
				TotalEscrowLocal: escrowSum,
				TotalEscrowText:  e.FormatDisplayMoney(escrowSum, cc.Currency),
				Currency:         cc.Currency,
			})
			if cpc.AgeYears < 18 {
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
	for _, rk := range []string{kernel.RelChild, kernel.RelGrandchild, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelSibling, kernel.RelFriend} {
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
				RelationText: e.ResolveRelationLabel(lang, rk, ws.ActiveActorID, otherID),
				AgeYears:     cpc.AgeYears,
				IsChild:      rk == kernel.RelChild,
				EligibleHeir: true,
				EligibleBiz:  (rk == kernel.RelChild || rk == kernel.RelGrandchild) && cpc.AgeYears >= 18 && cpc.LegalStatus != modern.LegalStatusIncarcerated,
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

	// Preview estate shares on remaining net local cash (honoring tax-exempt charity bequest).
	slices.SortFunc(ov.ChildTrusts, func(a, b ChildTrustCandidateDTO) int {
		return cmp.Compare(a.ChildID, b.ChildID)
	})
	netDist := max(afterTax-ov.EstProbateFeeLocal, 0)
	if netDist > 0 || taxExemptCharityAmt > 0 {
		fallback := ov.PrimaryHeirID
		if fallback == 0 && len(ov.HeirCandidates) > 0 {
			fallback = ov.HeirCandidates[0].PersonID
		}
		distWill := soc.Will
		if distWill.Preset == modern.WillPresetCharityLegacy {
			distWill.Preset = modern.WillPresetEqualFamily
		}
		var shares []modern.EstateShare
		if netDist > 0 {
			shares = modern.ComputeEstateDistribution(modern.EstateDistInput{
				NetDistributable: netDist,
				ISO3:             cc.ISO3,
				Tradition:        ov.EffectiveHeirship,
				Will:             distWill,
				SpouseID:         spouseID,
				Children:         children,
				FallbackHeirID:   fallback,
			})
		}
		if taxExemptCharityAmt > 0 {
			shares = append(shares, modern.EstateShare{RecipientID: charityPoolForPreview, Amount: taxExemptCharityAmt, Role: "charity"})
		}
		for _, s := range shares {
			rName := fmt.Sprintf("#%d", s.RecipientID)
			if s.Role == "charity" {
				if ov.FoundationActive {
					rName = pickLangLocal(lang, "Private Family Foundation", "Частный семейный фонд")
				} else {
					rName = pickLangLocal(lang, "Charitable Organizations", "Благотворительные организации")
				}
			} else if rEnt := ws.Entities.Get(s.RecipientID); rEnt != nil {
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
			BioSex:  cpc.BiologicalSex,
		})
	}
	slices.SortFunc(children, func(a, b modern.EstateChildInfo) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return spouseID, children
}

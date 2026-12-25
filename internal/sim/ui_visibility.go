package sim

import (
	"math"
	"slices"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical UI visibility unlock panel keys (UP-15, UP-46).
const (
	PanelLifeCareer              = "life.career"
	PanelLifeEducationUniversity = "life.education.university"
	PanelLifeHealthAdult         = "life.health.adult"
	PanelLifeHousing             = "life.housing"
	PanelLifeHousingHomestead    = "life.housing.homestead"
	PanelMoney                   = "money"
	PanelMoneyCashflow           = "money.cashflow"
	PanelMoneyBalance            = "money.balance"
	PanelMoneyMarkets            = "money.markets"
	PanelMoneyBusinesses         = "money.businesses"
	PanelMoneyFO                 = "money.fo"
	PanelMoneyPlanners           = "money.planners"
	PanelMoneyLedger             = "money.ledger"
	PanelWorldMobility           = "world.mobility"
	PanelWorldGeo                = "world.geo"
	PanelWorldRemit              = "world.remit"
	PanelPeopleSocialDating      = "people.social.dating"
	PanelPeopleSocialJointBudget = "people.social.joint_budget"
	PanelPeopleKinshipParenting  = "people.kinship.parenting"
	PanelPeopleKinshipElderCare  = "people.kinship.elder_care"
	PanelPeopleSecrets           = "people.secrets"
	PanelPeopleCrime             = "people.crime"
	PanelPeopleCivic             = "people.civic"
	PanelPeopleItems             = "people.items"
	PanelPeopleLegacyEstate      = "people.legacy.estate"
	PanelPeopleLegacyRetirement  = "people.legacy.retirement"
)

// familyOfficeVisibilityThresholdUSD is the $2.5M net worth proximity threshold for showing Family Office (UP-27).
const familyOfficeVisibilityThresholdUSD kernel.Amount = 250_000_000 // $2,500,000.00 in USD cents

// QueryUIVisibility computes the canonical progressive disclosure state for the active actor (UP-15, UP-46).
func (e *Engine) QueryUIVisibility(contentFilter string) wire.UIVisibilityDTO {
	return e.QueryUIVisibilityWithSeen(contentFilter, nil)
}

// QueryUIVisibilityWithSeen computes progressive disclosure state and diffs UnlockedPanels against seenPanels.
func (e *Engine) QueryUIVisibilityWithSeen(contentFilter string, seenPanels []string) wire.UIVisibilityDTO {
	out := wire.UIVisibilityDTO{
		UnlockedPanels: []string{},
		SeenPanels:     []string{},
		NewUnlocks:     []string{},
	}
	if e == nil || e.State == nil || e.State.ActiveActorID == 0 {
		return out
	}
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	if !hasPC {
		return out
	}
	age := pc.AgeYears
	isAdult := age >= 18

	var hasJob, hasCareerHistory bool
	if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC {
		hasJob = car.EmployerID != 0
		hasCareerHistory = hasJob || car.TenureMonths > 0
	}
	if !hasCareerHistory && len(pc.CareerHistory) > 0 {
		hasCareerHistory = true
	}

	hasDegreeOrEnrolled := pc.EnrolledDegree != "" || len(pc.EnrolledDegrees) > 0 || len(pc.EarnedDegrees) > 0 || len(pc.Degrees) > 0

	// Inspect owned assets: properties, homestead land, investments, businesses, vehicles/items.
	var ownsAnyProperty, ownsEligibleLand, hasInvestments, ownsBusiness, ownsItems bool
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive {
			continue
		}
		switch ent.Kind {
		case kernel.KindProperty:
			ownsAnyProperty = true
			if prop, okP, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty); okP {
				cls := modern.NormalizePropertyClass(prop.PropertyClass)
				var settlementTier string
				if cEnt := ws.Entities.Get(prop.CityID); cEnt != nil {
					if cityC, okCi, _ := kernel.GetComponent[modern.CityComponent](cEnt, e.Components, modern.CompCity); okCi {
						settlementTier = cityC.SettlementTier
					}
				}
				if cls == modern.PropClassLandAgri ||
					prop.PropertyTier == modern.TierSuburban ||
					prop.PropertyTier == modern.TierFamily ||
					prop.PropertyTier == modern.TierLuxuryVilla ||
					prop.PropertyTier == modern.TierPrivateIsland ||
					settlementTier == "rural" || settlementTier == "peri_urban" {
					ownsEligibleLand = true
				}
			}
		case kernel.KindMarket:
			qty := int64(math.Round(edge.Meta["qty_millis"]))
			if qty <= 0 {
				qty = int64(math.Round(edge.Meta["qty"])) * 1000
			}
			if qty > 0 {
				hasInvestments = true
			}
		case kernel.KindFirm, kernel.KindBusiness:
			ownsBusiness = true
		case kernel.KindItem:
			if dep, okD, _ := kernel.GetComponent[modern.DepositComponent](ent, e.Components, modern.CompDeposit); okD && dep.Principal > 0 {
				hasInvestments = true
			} else if bc, okB, _ := kernel.GetComponent[modern.BondHoldingComponent](ent, e.Components, modern.CompBond); okB && bc.Principal > 0 {
				hasInvestments = true
			} else {
				ownsItems = true
			}
		default:
		}
	}
	// Debt & monthly debt service check (UP-81).
	var totalDebtMinor, monthlyDebtService kernel.Amount
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwes) {
		lEnt := ws.Entities.Get(edge.To)
		if lEnt == nil || !lEnt.Alive || lEnt.Kind != kernel.KindLoan {
			continue
		}
		if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, e.Components, modern.CompLoan); okL && lc.RemainingPrincipal > 0 {
			totalDebtMinor += lc.RemainingPrincipal
		}
	}
	for _, sl := range pc.ActiveICLLoans {
		if sl.RemainingPrincipal > 0 {
			totalDebtMinor += sl.RemainingPrincipal
		}
	}
	for _, dl := range pc.PendingStudentLoans {
		if dl.Principal > 0 {
			totalDebtMinor += dl.Principal
		}
	}
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer != actor.ID {
			continue
		}
		if c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt {
			monthlyDebtService += c.Amount
		}
	}
	hasDebt := totalDebtMinor > 0 || monthlyDebtService > 0

	// Family & social edges: partner/spouse, children, abroad kin, elder-care eligible parents.
	var hasPartnerOrSpouse, exclusivelyPartnered, hasChildren, hasEligibleElderParent bool
	var eligibleAbroadKinCount int
	sp, hasSP, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, e.Components, modern.CompSocial)
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelSpouse) {
		if ent := ws.Entities.Get(edge.To); ent != nil && ent.Alive {
			hasPartnerOrSpouse = true
			if edge.Meta["open_relationship"] < 0.5 {
				exclusivelyPartnered = true
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelCivilPartner) {
		if ent := ws.Entities.Get(edge.To); ent != nil && ent.Alive {
			hasPartnerOrSpouse = true
			if edge.Meta["open_relationship"] < 0.5 {
				exclusivelyPartnered = true
			}
		}
	}
	if !hasPartnerOrSpouse {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelPartner) {
			if ent := ws.Entities.Get(edge.To); ent != nil && ent.Alive {
				hasPartnerOrSpouse = true
				break
			}
		}
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelChild) {
		if ent := ws.Entities.Get(edge.To); ent != nil && ent.Alive {
			hasChildren = true
			break
		}
	}
	if !hasChildren && (pc.PregnancyMonthsLeft > 0 || (hasSP && (sp.ActiveIVF != nil || sp.ActiveSurrogacy != nil || sp.ActiveAdoption != nil))) {
		hasChildren = true
	}

	// Eligible parents for Elder Care (UP-42: uses canonical IsParentElderCareEligible).
	parentModeByID := make(map[kernel.EntityID]string, len(pc.ParentCarePlans))
	for _, pcp := range pc.ParentCarePlans {
		parentModeByID[pcp.ParentID] = pcp.Mode
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindPerson {
			continue
		}
		if modern.IsEstrangedEdge(edge) {
			continue
		}
		ppc, okP, _ := kernel.GetComponent[modern.PersonComponent](pEnt, e.Components, modern.CompPerson)
		if !okP {
			continue
		}
		phc, _, _ := kernel.GetComponent[modern.HealthComponent](pEnt, e.Components, modern.CompHealth)
		if modern.IsParentElderCareEligible(ppc, phc, parentModeByID[pEnt.ID]) {
			hasEligibleElderParent = true
			break
		}
	}

	// Abroad living relatives for Remittances (UP-34).
	seenKin := make(map[kernel.EntityID]bool)
	for _, kind := range []string{kernel.RelParent, kernel.RelSibling, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelChild, kernel.RelGrandparent} {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			if seenKin[edge.To] {
				continue
			}
			rEnt := ws.Entities.Get(edge.To)
			if rEnt == nil || !rEnt.Alive || rEnt.Kind != kernel.KindPerson {
				continue
			}
			seenKin[edge.To] = true
			if rPC, okR, _ := kernel.GetComponent[modern.PersonComponent](rEnt, e.Components, modern.CompPerson); okR {
				if rPC.ResidenceCountryID != 0 && pc.ResidenceCountryID != 0 && rPC.ResidenceCountryID != pc.ResidenceCountryID {
					eligibleAbroadKinCount++
				}
			}
		}
	}
	for _, ord := range pc.Remittances {
		if ord.Active {
			eligibleAbroadKinCount++
			break
		}
	}

	// Active/known Secrets count (UP-43).
	secretsCount := 0
	if _, sc, okS := modern.FindSecretsStore(ws, e.Components); okS {
		for i := range sc.Secrets {
			sec := sc.Secrets[i]
			if sec.SubjectID == actor.ID {
				secretsCount++
				continue
			}
			tier, _ := modern.GetIntelTier(sc, actor.ID, sec.ID)
			if slices.Contains(sec.HolderIDs, actor.ID) || tier >= modern.IntelSuspected || sec.ExposedTick > 0 {
				secretsCount++
			}
		}
	}

	// Pension balance / eligibility (UP-51).
	hasPension := pc.Retired || len(pc.RetirementAccounts) > 0
	if !hasPension {
		for _, m := range pc.PensionContribMonthsByISO {
			if m > 0 {
				hasPension = true
				break
			}
		}
	}

	nwUSD := e.NetWorthUSD(actor.ID)
	showMoney := age >= 14 || hasInvestments || ownsBusiness || hasDebt
	showHomestead := pc.Homestead != nil || ownsEligibleLand
	showElderCare := hasEligibleElderParent || age >= 65
	showParenting := isAdult || hasChildren
	showUniversity := age >= 16 || hasDegreeOrEnrolled
	showSecrets := secretsCount > 0
	showFO := pc.FamilyOfficeID != 0 || nwUSD >= familyOfficeVisibilityThresholdUSD

	addIf := func(cond bool, key string) {
		if cond {
			out.UnlockedPanels = append(out.UnlockedPanels, key)
		}
	}

	addIf(age >= 14 || hasJob || hasCareerHistory, PanelLifeCareer)
	addIf(showUniversity, PanelLifeEducationUniversity)
	addIf(isAdult, PanelLifeHealthAdult)
	addIf(isAdult || ownsAnyProperty, PanelLifeHousing)
	addIf(showHomestead, PanelLifeHousingHomestead)
	addIf(showMoney, PanelMoney)
	addIf(showMoney, PanelMoneyCashflow)
	addIf(showMoney, PanelMoneyBalance)
	addIf(isAdult || hasInvestments, PanelMoneyMarkets)
	addIf(isAdult || ownsBusiness, PanelMoneyBusinesses)
	addIf(showFO, PanelMoneyFO)
	addIf(isAdult, PanelMoneyPlanners)
	addIf(isAdult, PanelMoneyLedger)
	addIf(isAdult, PanelWorldMobility)
	addIf(isAdult, PanelWorldGeo)
	addIf(age >= 16 && eligibleAbroadKinCount > 0, PanelWorldRemit)
	addIf(isAdult, PanelPeopleSocialDating)
	addIf(hasPartnerOrSpouse, PanelPeopleSocialJointBudget)
	addIf(showParenting, PanelPeopleKinshipParenting)
	addIf(showElderCare, PanelPeopleKinshipElderCare)
	addIf(showSecrets, PanelPeopleSecrets)
	addIf(isAdult && !strings.EqualFold(strings.TrimSpace(contentFilter), "classroom"), PanelPeopleCrime)
	addIf(isAdult, PanelPeopleCivic)
	addIf(age >= 16 || ownsItems, PanelPeopleItems)
	addIf(isAdult, PanelPeopleLegacyEstate)
	addIf(isAdult || hasJob || hasPension, PanelPeopleLegacyRetirement)

	slices.Sort(out.UnlockedPanels)

	seenSet := make(map[string]bool, len(seenPanels))
	for _, k := range seenPanels {
		trimmed := strings.TrimSpace(k)
		if trimmed != "" && !seenSet[trimmed] {
			seenSet[trimmed] = true
			out.SeenPanels = append(out.SeenPanels, trimmed)
		}
	}
	slices.Sort(out.SeenPanels)

	for _, k := range out.UnlockedPanels {
		if !seenSet[k] {
			out.NewUnlocks = append(out.NewUnlocks, k)
		}
	}

	out.IsAdult = isAdult
	out.ShowFinanceSidebar = showMoney
	out.ShowElderCare = showElderCare
	out.ShowParenting = showParenting
	out.ShowDating = isAdult && !exclusivelyPartnered
	out.ShowUniversity = showUniversity
	out.ShowHomestead = showHomestead
	out.ShowJointBudget = hasPartnerOrSpouse
	out.ShowSecrets = showSecrets
	out.ShowTotalDebt = hasDebt
	out.SecretsCount = secretsCount

	return out
}

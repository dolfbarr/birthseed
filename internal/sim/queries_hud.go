package sim

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/systems/household"
)

func (e *Engine) QueryLifeSummary(lang string) LifeSummaryView {
	ws := e.State
	v := LifeSummaryView{}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.FullName = e.RenderTextRef(lang, actor.NameRef)
	v.Alive = actor.Alive
	v.FinalNetWorthUSD = e.NetWorthUSD(actor.ID)
	v.Education = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	if hc, okH, _ := kernel.GetComponent[modern.HealthComponent](actor, e.Components, modern.CompHealth); okH {
		v.LivingPetCount = len(hc.Pets)
	}

	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		v.AgeYears = pc.AgeYears
		v.Retired = pc.Retired
		v.DynastyGeneration = modern.EffectiveDynastyGeneration(pc)
		if lang == "ru" {
			v.DynastySurname = pc.DynastySurnameRU
		} else {
			v.DynastySurname = pc.DynastySurnameEN
		}
		v.AncestorsCount = len(pc.DynastyLineage)
		if !actor.Alive {
			causeKey := pc.DeathCauseKey
			if causeKey == "" {
				causeKey = "unknown"
			}
			v.DeathCauseKey = causeKey
			v.DeathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
		}
		v.BucketCompleted, v.BucketTotal = modern.CountBucketProgress(pc.BucketList)
		v.BucketRating = modern.BucketFulfillmentRating(v.BucketCompleted, v.BucketTotal)
		v.BucketRatingText = e.RenderTextRef(lang, kernel.NewTextRef("modern.bucket.rating."+v.BucketRating, nil))
		v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
		if bEnt := ws.Entities.Get(pc.BirthCityID); bEnt != nil {
			v.BirthCityName = e.RenderTextRef(lang, bEnt.NameRef)
		}
		if v.FullName != "" {
			v.MemorialSubtitle = e.formatMemorialSubtitle(lang, actor, pc, v.FullName, v.AgeYears, actor.Alive)
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			v.FinalCityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			v.FinalCountryName = e.RenderTextRef(lang, ctEnt.NameRef)
		}
		if txEnt := ws.Entities.Get(pc.TaxResidencyCountryID); txEnt != nil {
			if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](txEnt, e.Components, modern.CompCountry); hasCC {
				v.InheritanceTax = cc.InheritanceTaxRate
			}
		}
		v.JournalHistory = slices.Clone(pc.JournalHistory)
		v.PeakNetWorthUSD = v.FinalNetWorthUSD
		for _, pt := range pc.JournalHistory {
			if pt.CashUSD > v.PeakCashUSD {
				v.PeakCashUSD = pt.CashUSD
			}
			if nw := pt.EffectiveNetWorthUSD(); nw > v.PeakNetWorthUSD {
				v.PeakNetWorthUSD = nw
			}
		}
	}

	// Gather heirs in family priority order: Children -> Spouse -> Peers -> Friends.
	seen := map[kernel.EntityID]bool{actor.ID: true}
	var eligible, ineligible []SuccessionHeirRow
	addHeirs := func(kind string) {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			otherID := edge.OtherEnd(actor.ID)
			if seen[otherID] {
				continue
			}
			ent := ws.Entities.Get(otherID)
			if ent == nil || ent.Kind != kernel.KindPerson {
				continue
			}
			seen[otherID] = true
			hpc, _, _ := kernel.GetComponent[modern.PersonComponent](ent, e.Components, modern.CompPerson)
			cityName := ""
			if cEnt := ws.Entities.Get(hpc.ResidenceCityID); cEnt != nil {
				cityName = e.RenderTextRef(lang, cEnt.NameRef)
			}
			nat := e.resolveDisplayNationality(lang, ws, hpc)
			relKey := kind
			if hpc.IsPeer && kind == kernel.RelPeer {
				relKey = "peer"
			}
			isMinorChild := !actor.Alive && ent.Alive && hpc.AgeYears < 18 &&
				(kind == kernel.RelChild || kind == kernel.RelGrandchild || kind == kernel.RelNieceNephew)
			row := SuccessionHeirRow{
				PersonID:     otherID,
				Name:         e.RenderTextRef(lang, ent.NameRef),
				Nationality:  nat,
				RelationText: e.ResolveRelationLabel(lang, relKey, ws.ActiveActorID, otherID),
				AgeYears:     hpc.AgeYears,
				CityName:     cityName,
				NetWorthUSD:  e.NetWorthUSD(otherID),
				Eligible:     ent.Alive && (hpc.AgeYears >= 18 || isMinorChild),
				IsMinorTrust: isMinorChild,
			}
			if row.Eligible {
				eligible = append(eligible, row)
			} else {
				ineligible = append(ineligible, row)
			}
		}
	}
	for _, k := range []string{kernel.RelChild, kernel.RelGrandchild, kernel.RelSpouse, kernel.RelCivilPartner, kernel.RelSibling, kernel.RelNieceNephew, kernel.RelCousin, kernel.RelPeer, kernel.RelFriend} {
		addHeirs(k)
	}
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		if itEnt := ws.Entities.Get(edge.To); itEnt != nil && itEnt.Alive && itEnt.Kind == kernel.KindItem {
			if ic, okIC, _ := kernel.GetComponent[modern.ItemComponent](itEnt, e.Components, modern.CompItem); okIC && ic.IsHeirloom {
				v.HeirloomCount++
			}
		}
	}
	v.Heirs = append(eligible, ineligible...)

	// Gather up to 8 personal biography milestones (newest first), strictly excluding global World News.
	for i := len(ws.Chronicle) - 1; i >= 0 && len(v.Milestones) < 8; i-- {
		entry := ws.Chronicle[i]
		if isWorldNewsEntry(entry) {
			continue
		}
		v.Milestones = append(v.Milestones, ChronicleRow{
			Tick:     entry.Tick,
			Date:     ws.Clock.FormatLang(entry.Tick, lang),
			Category: entry.Category,
			Text:     e.RenderTextRefAtTick(lang, entry.Text, entry.Tick),
		})
	}
	return v
}

// StatProvenanceRow projects one active modifier contributor returned by ModifierStack.InspectStat.
type StatProvenanceRow struct {
	SourceText string
	Op         kernel.ModOp
	Value      float64
	ExpiresAt  kernel.Tick
}

// StatInspectionDTO holds base value, effective modified value, and localized modifier breakdown.
type StatInspectionDTO struct {
	StatID    kernel.StatID
	Base      float64
	Effective float64
	Modifiers []StatProvenanceRow
}

// InspectActorStat returns the active actor's stat value and ModifierStack provenance across Global->Country->City->Actor scopes.
func (e *Engine) InspectActorStat(lang string, statID kernel.StatID) StatInspectionDTO {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return StatInspectionDTO{StatID: statID}
	}
	base := actor.BaseStats[statID]
	scopes := []kernel.EntityID{0}
	if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
		if pc.ResidenceCountryID != 0 {
			scopes = append(scopes, pc.ResidenceCountryID)
		}
		if pc.ResidenceCityID != 0 {
			scopes = append(scopes, pc.ResidenceCityID)
		}
	}
	scopes = append(scopes, actor.ID)

	var minVal, maxVal float64
	hasBounds := false
	if sd, ok := e.Bundle.Stats[statID]; ok && sd.HasBounds {
		minVal = sd.Min
		maxVal = sd.Max
		hasBounds = true
	}
	eff, items := ws.Modifiers.InspectStat(scopes, statID, base, minVal, maxVal, hasBounds)
	rows := make([]StatProvenanceRow, 0, len(items))
	for _, it := range items {
		rows = append(rows, StatProvenanceRow{
			SourceText: e.RenderTextRef(lang, it.Source),
			Op:         it.Op,
			Value:      it.Value,
			ExpiresAt:  it.ExpiresAt,
		})
	}
	return StatInspectionDTO{
		StatID:    statID,
		Base:      base,
		Effective: eff,
		Modifiers: rows,
	}
}

func (e *Engine) QueryBusinesses(lang string) []BusinessRow {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	var out []BusinessRow
	for _, edge := range ws.Graph.Outgoing(ws.ActiveActorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindBusiness {
			continue
		}
		fc, ok, _ := kernel.GetComponent[modern.FirmComponent](ent, e.Components, modern.CompFirm)
		if !ok {
			continue
		}
		cityName := ""
		if cEnt := ws.Entities.Get(fc.CityID); cEnt != nil {
			cityName = e.RenderTextRef(lang, cEnt.NameRef)
		}
		rivalText := ""
		if fc.RivalReaction != "" {
			rivalText = e.RenderTextRef(lang, kernel.NewTextRef("modern.rival."+fc.RivalReaction, nil))
		}
		heirGMName := ""
		if fc.HeirGMID != 0 {
			if hEnt := ws.Entities.Get(fc.HeirGMID); hEnt != nil {
				heirGMName = e.RenderTextRef(lang, hEnt.NameRef)
			}
		}
		premisesName := ""
		if fc.PremisesPropertyID != 0 {
			if pEnt := ws.Entities.Get(fc.PremisesPropertyID); pEnt != nil {
				premisesName = e.RenderTextRef(lang, pEnt.NameRef)
			}
		}
		archID := modern.NormalizeBusinessArchetype(fc.Archetype)
		archSpec, _ := modern.LookupBusinessArchetype(archID)
		archText := e.RenderTextRef(lang, kernel.NewTextRef("modern.business.archetype."+archID, nil))
		licText := ""
		if fc.LicenseTag != "" {
			if licSpec, okL := modern.LookupPrivatePracticeLicense(fc.LicenseTag); okL && e.Bundle != nil {
				if def, hasD := e.Bundle.ItemDef(licSpec.ItemID); hasD {
					licText = e.RenderTextRef(lang, kernel.NewTextRef(def.NameKey, nil))
				}
			}
		}
		bizCash := ws.Ledger.Balance(ent.ID, fc.Currency)
		eqVal := modern.ComputeFirmEquityValue(fc, bizCash)
		ownerEqVal := modern.ComputeOwnerFirmEquityValue(fc, bizCash, ws.ActiveActorID, ws.Clock.Tick)
		canFranchise := !fc.FranchiseNetworkActive && archSpec.Franchisable &&
			fc.Headcount >= modern.FranchisorMinHeadcount && fc.Productivity >= modern.FranchisorMinProductivity

		fcNorm := fc
		modern.NormalizeCapTable(&fcNorm, ws.ActiveActorID)
		stage := fcNorm.FundingStage
		if stage == "" {
			stage = modern.FundingStageBootstrapped
		}
		stageText := e.RenderTextRef(lang, kernel.NewTextRef("modern.funding_stage."+stage, nil))
		founderBps := modern.FounderEquityBps(fcNorm, ws.ActiveActorID)
		hasBoard := modern.HasBoardSeat(fcNorm)

		_, _, scaledWage := e.resolveBusinessGeo(ws, fc.CityID)
		nextSpec, nextBlock := modern.NextFundingRoundSpec(fcNorm, eqVal, scaledWage, ws.Clock.Tick)
		canRaise := nextBlock == "" && nextSpec.Stage != ""
		nextStageText := ""
		if nextSpec.Stage != "" {
			nextStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.funding_stage."+nextSpec.Stage, nil))
		}
		evUSD := modern.ConvertCurrencyFX(ws, eqVal, fc.Currency, kernel.ReserveCurrency)
		canIPO, ipoBlock := modern.CheckIPOEligibility(fcNorm, evUSD)
		if canIPO {
			if locked, _ := modern.HasActiveLockup(fcNorm, ws.Clock.Tick); locked {
				canIPO = false
				ipoBlock = "investor_lockup"
			}
		}
		canAcq := fcNorm.PublicMarketID == 0 && archID != modern.BizArchetypePrivatePractice && len(e.QueryAcquirableFirms(lang, ent.ID)) > 0

		var cofNames []string
		capRows := make([]CapTableRowDTO, 0, len(fcNorm.CapTable))
		for _, h := range fcNorm.CapTable {
			if !h.Active {
				continue
			}
			holderName := e.RenderTextRef(lang, kernel.NewTextRef("modern.cap_role."+h.Role, nil))
			if h.HolderID != 0 {
				if hEnt := ws.Entities.Get(h.HolderID); hEnt != nil && hEnt.Kind == kernel.KindPerson {
					holderName = e.RenderTextRef(lang, hEnt.NameRef)
				}
			}
			if h.Role == modern.EquityRoleCofounder && h.HolderID != 0 {
				if hEnt := ws.Entities.Get(h.HolderID); hEnt != nil && hEnt.Alive {
					cofNames = append(cofNames, holderName)
				}
			}
			capRows = append(capRows, CapTableRowDTO{
				HolderID:   h.HolderID,
				HolderName: holderName,
				Role:       h.Role,
				RoleText:   e.RenderTextRef(lang, kernel.NewTextRef("modern.cap_role."+h.Role, nil)),
				EquityBps:  h.EquityBps,
				VestedBps:  modern.VestedEquityBps(h, ws.Clock.Tick),
				BoardSeat:  h.BoardSeat,
				Active:     h.Active,
			})
		}

		isHosp := modern.IsHospitalityArchetype(archID)
		isCasino := modern.IsCasinoArchetype(archID)
		casinoScore := 0.0
		casinoSusp := false
		if isCasino && fc.CasinoCompliance != nil {
			casinoScore = fc.CasinoCompliance.ComplianceScore
			casinoSusp = fc.CasinoCompliance.SuspendedUntilTick > ws.Clock.Tick
		}
		opsNorm := modern.NormalizeHospitalityOps(fc.HospitalityOps)
		venueCount := opsNorm.VenueCount
		if !isHosp && fc.HospitalityOps == nil {
			venueCount = 1
		}
		canExpandVenue := modern.IsVenueExpandableArchetype(archID) &&
			fc.Headcount < modern.VenueExpansionMaxStaffCap &&
			venueCount < modern.MaxSMBVenueCount
		expandCost := modern.ComputeVenueExpansionCost(scaledWage, venueCount, archID)
		menuTierText := ""
		if isHosp {
			menuTierText = e.RenderTextRef(lang, kernel.NewTextRef("modern.hosp.menu."+opsNorm.MenuTier, nil))
		}

		maxHC := archSpec.MaxHeadcount
		if maxHC <= 0 {
			maxHC = 250
		}
		maxHireStep := max(12, fc.Headcount)
		onboardingPerHire, _ := kernel.MulDiv(scaledWage, 50, 100)

		out = append(out, BusinessRow{
			BusinessID:             ent.ID,
			Name:                   e.RenderTextRef(lang, ent.NameRef),
			SectorID:               fc.SectorID,
			Archetype:              archID,
			ArchetypeText:          archText,
			LicenseTag:             fc.LicenseTag,
			LicenseText:            licText,
			FranchiseRoyaltyBps:    fc.FranchiseRoyaltyBps,
			FranchiseNetworkActive: fc.FranchiseNetworkActive,
			FranchiseNetworkUnits:  fc.FranchiseNetworkUnits,
			PricingLocked:          archSpec.PricingLocked,
			Franchisable:           archSpec.Franchisable,
			CanLaunchFranchise:     canFranchise,
			EstimatedEquityValue:   eqVal,
			EstimatedOwnerEquity:   ownerEqVal,
			CityName:               cityName,
			Currency:               fc.Currency,
			Symbol:                 e.currencySymbol(fc.Currency),
			Cash:                   bizCash,
			OnboardingCostPerHire:  onboardingPerHire,
			MaxHeadcount:           maxHC,
			MaxHireStep:            maxHireStep,
			Headcount:              fc.Headcount,
			HasGM:                  fc.HasGM,
			PricingLever:           fc.PricingLever,
			MarketingLever:         fc.MarketingLever,
			ReinvestLever:          fc.ReinvestLever,
			Productivity:           fc.Productivity,
			MarketShare:            fc.MarketShare,
			MonthlyRevenue:         fc.MonthlyRevenue,
			MonthlyPayroll:         fc.MonthlyPayroll,
			DebtPrincipal:          fc.DebtPrincipal,
			RivalReaction:          fc.RivalReaction,
			RivalReactionText:      rivalText,
			RivalReactionUntil:     fc.RivalReactionUntil,
			HeirGMID:               fc.HeirGMID,
			HeirGMName:             heirGMName,
			MonthlyPremisesCost:    fc.MonthlyPremisesCost,
			PremisesPropertyID:     fc.PremisesPropertyID,
			PremisesName:           premisesName,
			UsingOwnCRE:            fc.PremisesPropertyID != 0,
			FounderEquityBps:       founderBps,
			FundingStage:           stage,
			FundingStageText:       stageText,
			CofounderCount:         len(cofNames),
			CofounderNames:         cofNames,
			BoardPressure:          fcNorm.BoardPressure,
			HasBoardSeat:           hasBoard,
			CanRaiseRound:          canRaise,
			NextRoundStage:         nextSpec.Stage,
			NextRoundText:          nextStageText,
			CanAcquireRival:        canAcq,
			CanIPO:                 canIPO,
			IPOBlockReason:         ipoBlock,
			PositiveEBITDAStreak:   fc.PositiveEBITDAStreak,
			TrailingEBITDA: func() kernel.Amount {
				var sum kernel.Amount
				start := max(0, len(fc.TrailingEBITDA)-12)
				for _, v := range fc.TrailingEBITDA[start:] {
					sum += v
				}
				return sum
			}(),
			RDAllocBps:        fc.RDAllocBps,
			RDProgramsCount:   len(fc.RDPrograms),
			DebtTranchesCount: len(fc.DebtTranches),
			ExecutiveRole:     fc.ExecutiveRole,
			DividendPayoutBps: fc.DividendPayoutBps,
			FrozenByCountryID: fc.FrozenByCountryID,
			Ticker:            fc.Ticker,
			CapTable:          capRows,
			IsHospitality:     isHosp,
			VenueCount:        venueCount,
			CanExpandVenue:    canExpandVenue,
			ExpandVenueCost:   expandCost,
			MenuTier:          opsNorm.MenuTier,
			MenuTierText:      menuTierText,
			OriginCuisineISO3: opsNorm.OriginCuisineISO3,
			KitchenFOHRatio:   opsNorm.KitchenFOHRatio,
			HygieneBudgetTier: opsNorm.HygieneBudgetTier,
			HygieneScore:      opsNorm.HygieneScore,
			StarRating:        opsNorm.StarRating,
			ReputationScore:   opsNorm.ReputationScore,
			ReviewTrend:       opsNorm.ReviewTrend,
			IsCasino:          isCasino,
			CasinoCompliance:  casinoScore,
			CasinoSuspended:   casinoSusp,
		})
	}
	return out
}

// QueryHUD returns the borderless 2-line HUD projection localized in lang.
func (e *Engine) QueryHUD(lang, timelineName string) HUDView {
	ws := e.State
	if timelineName == "" {
		timelineName = "main"
	}
	v := HUDView{
		Date:               ws.Clock.FormatLang(ws.Clock.Tick, lang),
		Tick:               ws.Clock.Tick,
		Cadence:            ws.Clock.Cadence.String(),
		FocusKey:           string(ws.Focus),
		FocusText:          e.RenderTextRef(lang, kernel.NewTextRef("core.focus."+string(ws.Focus), nil)),
		PendingInterrupts:  len(ws.PendingInterrupts),
		ActiveTimelineName: timelineName,
		CashSymbol:         "$",
		CashCurrency:       kernel.ReserveCurrency,
		BandwidthCap:       100,
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return v
	}
	v.Alive = actor.Alive
	pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	scopes := []kernel.EntityID{0}
	if hasPC {
		if pc.ResidenceCountryID != 0 {
			scopes = append(scopes, pc.ResidenceCountryID)
		}
		if pc.ResidenceCityID != 0 {
			scopes = append(scopes, pc.ResidenceCityID)
		}
	}
	scopes = append(scopes, actor.ID)
	v.Health = ws.Modifiers.EvalValue(scopes, "core:stat:health", actor.BaseStats["core:stat:health"], 0, 100, true)
	v.Stress = ws.Modifiers.EvalValue(scopes, "core:stat:stress", actor.BaseStats["core:stat:stress"], 0, 100, true)
	v.Education = ws.Modifiers.EvalValue(scopes, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	v.Reputation = ws.Modifiers.EvalValue(scopes, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	v.NetWorthUSD = e.NetWorthUSD(actor.ID)

	if hasPC {
		v.FullName = e.RenderTextRef(lang, actor.NameRef)
		v.Nationality = e.resolveDisplayNationality(lang, ws, pc)
		v.AgeYears = pc.AgeYears
		v.LifeStage = lifeStageKey(pc.AgeYears)
		v.LifeStageText = e.RenderTextRef(lang, kernel.NewTextRef("modern.stage."+v.LifeStage, nil))
		v.BandwidthUsed = pc.BandwidthUsed
		if pc.BandwidthCap > 0 {
			v.BandwidthCap = pc.BandwidthCap
		}
		v.ChronicBurnout = pc.ChronicBurnout
		v.Bankrupt = ws.Clock.Tick < pc.BankruptUntilTick
		v.EmergencyHousing = pc.HousingMode == modern.HousingEmergency
		v.WelfareActive = pc.WelfareProgram != "" && pc.WelfareMonthsLeft > 0
		if v.WelfareActive {
			v.WelfareProgramText = e.RenderTextRef(lang, kernel.NewTextRef("modern.welfare.program."+pc.WelfareProgram, nil))
		}
		v.Mode = pc.Mode
		v.LegalStatus = pc.LegalStatus
		if v.LegalStatus == "" {
			v.LegalStatus = modern.LegalStatusClean
		}
		v.ComplianceRisk = pc.ComplianceRisk
		v.OffshoreBalanceUSD = pc.OffshoreBalanceUSD
		v.IncarceratedUntilTick = pc.IncarceratedUntilTick
		v.IllicitHeat = pc.IllicitHeat
		v.DirtyProceedsUSD = pc.DirtyProceedsUSD
		v.UnderworldRep = pc.UnderworldRep
		v.ParoleMonthsLeft = pc.ParoleMonthsRemaining
		actConv, _ := modern.CountActiveConvictions(pc.CriminalRecord)
		v.ActiveConvictions = actConv
		v.RacketActive = pc.RacketActive
		hudSyn := loadSyndicate(actor, e.Components)
		v.SyndicateRank = hudSyn.Rank
		if hudSyn.Rank > modern.SyndRankNone {
			v.SyndicateRankText = e.RenderTextRef(lang, kernel.NewTextRef(fmt.Sprintf("modern.syndicate.rank.%d", hudSyn.Rank), nil))
		}
		v.InWitnessProtection = hudSyn.InWitnessProtection
		v.WiretapPct = int(hudSyn.Investigation.WiretapEvidence + 0.5)
		v.BioAgeOffsetYears = pc.BioAgeOffsetYears
		v.AutopilotEnabled = pc.Autopilot.Enabled
		if pc.Autopilot.Preset != "" {
			v.AutopilotPreset = string(modern.NormalizeAutopilotPreset(string(pc.Autopilot.Preset)))
		} else {
			v.AutopilotPreset = string(modern.AutopilotPresetPersonality)
		}
		v.AutopilotMilestones = pc.Autopilot.Milestones
		v.AutopilotPausedReasonKey = pc.Autopilot.PausedReasonKey
		if pc.Autopilot.PausedReasonKey != "" {
			v.AutopilotPausedNote = e.RenderTextRef(lang, kernel.NewTextRef(pc.Autopilot.PausedReasonKey, nil))
		}
		v.IronmanMode = ws.IronmanMode
		if _, scRT, okSc := modern.FindScenarioState(ws, e.Components); okSc && scRT.ScenarioID != "" {
			v.ScenarioID = scRT.ScenarioID
			v.ScenarioStatus = scRT.Status
			v.ScenarioMedal = scRT.BestMedal
			if e.Bundle != nil {
				if scDef, okDef := e.Bundle.Scenarios[scRT.ScenarioID]; okDef {
					v.ScenarioTitle = e.RenderTextRef(lang, kernel.NewTextRef(scDef.TitleKey, nil))
				}
			}
		}

		var city modern.CityComponent
		var hasCity bool
		v.BirthRegistered = pc.IsBirthRegistered()
		v.StatelessCohortID = pc.StatelessCohortID
		v.SocialStratum = pc.SocialStratum
		v.TraditionalLivelihoodID = pc.TraditionalLivelihoodID
		if cityEnt := ws.Entities.Get(pc.ResidenceCityID); cityEnt != nil {
			v.CityName = e.RenderTextRef(lang, cityEnt.NameRef)
			city, hasCity, _ = kernel.GetComponent[modern.CityComponent](cityEnt, e.Components, modern.CompCity)
			if hasCity {
				v.PM25AnnualUgM3 = city.PM25AnnualUgM3
				v.PowerOutageMonthlyAvg = city.PowerOutageMonthlyAvg
				v.WASHSafeWaterPct = city.WASHSafeWaterPct
				if city.ActiveDisasterKind != "" && city.ActiveDisasterUntilTick > ws.Clock.Tick {
					v.ActiveDisasterKind = city.ActiveDisasterKind
					v.ActiveDisasterMonthsLeft = int(city.ActiveDisasterUntilTick - ws.Clock.Tick)
				}
			}
		}
		if pc.ClimateTPSUntilTick > ws.Clock.Tick {
			v.ClimateTPSMonthsLeft = int(pc.ClimateTPSUntilTick - ws.Clock.Tick)
			v.ClimateTPSOriginISO3 = pc.ClimateTPSOriginISO3
		}
		if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
			v.CountryName = e.RenderTextRef(lang, cEnt.NameRef)
			if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, e.Components, modern.CompCountry); ok {
				v.CountryISO3 = cc.ISO3
				v.ActiveWarKind = cc.ActiveWarKind
				v.CashCurrency = cc.Currency
				v.CashSymbol = e.currencySymbol(cc.Currency)
				v.CashLocal = ws.Ledger.Balance(actor.ID, cc.Currency)
				if hasCity {
					ownsPrimary := e.actorOwnsPrimaryHome(actor.ID, pc.ResidenceCityID)
					sharedHousing := modern.HasSharedHousingPartner(ws, e.Components, actor.ID, pc.ResidenceCityID)
					agg := e.itemAggregateEffects(ws, actor.ID)
					rentL, livL, _ := household.EstimateMonthlyLivingCostWithHousehold(ws, city, cc, pc, ownsPrimary, sharedHousing, agg)
					livL = household.ApplyGardeningLivingDiscount(livL, e.actorHobbies(ws, actor))
					if pc.PrimaryLeaseContractID != 0 {
						if lc := ws.Contracts.Get(pc.PrimaryLeaseContractID); lc != nil && lc.Active && lc.Kind == "rent" {
							rentL = modern.ConvertCurrencyFX(ws, lc.Amount, lc.Resource, cc.Currency)
						}
					}
					v.MonthlyRentLocal = rentL
					v.MonthlyLivingLocal = livL
				}
				v.HousingMode = pc.HousingMode
				v.HousingTier = pc.HousingTier
				if v.HousingMode != "" {
					v.HousingModeText = housingModeLabel(lang, v.HousingMode)
					v.HousingTierText = housingTierLabel(lang, v.HousingTier)
				}
				v.OvercrowdedSlots = modern.ComputeOvercrowdedSlots(pc.HousingMode, pc.HousingTier, countMinorChildrenInCity(ws, e.Components, actor.ID, pc.ResidenceCityID))
				if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
					v.MonthlyIncomeLocal, v.MonthlyTaxLocal = e.monthlyIncomeAndTaxLocal(ws, pc, car, cc)
					v.MonthlyTaxLocal += e.monthlyPayrollPensionLocal(ws, pc, car, cc)
				}
				cRung, cTitleKey, cSal, cCamp, cAppr := e.actorCivicSalaryLocal(ws, actor, pc, cc)
				v.CivicRung = cRung
				v.CivicApproval = cAppr
				v.CivicCampaignActive = cCamp
				v.CivicSalaryLocal = cSal
				if cTitleKey != "" {
					v.CivicTitleText = e.RenderTextRef(lang, kernel.NewTextRef(cTitleKey, nil))
				}
				v.MonthlyIncomeLocal += cSal
				v.MonthlyPassiveIncomeLocal = e.monthlyPassiveIncomeLocal(ws, actor, cc)
			}
		}
	}

	var monthlyDebtUSD kernel.Amount
	for _, c := range ws.Contracts.ActiveOutflows() {
		if c.Payer == actor.ID && (c.Priority == kernel.PrioritySecuredDebt || c.Priority == kernel.PriorityUnsecuredDebt) {
			fx := ws.Ledger.FXRates[c.Resource]
			if fx <= 0 {
				fx = 1.0
			}
			monthlyDebtUSD += kernel.Amount(math.Round(float64(c.Amount) / fx))
		}
	}
	v.MonthlyDebtUSD = monthlyDebtUSD
	v.OwnSecretsCount, v.LeverageCount, v.ActiveCovertOps, v.ExposureRiskBand = e.secretsHUDMetrics()
	return v
}

// QueryDesk projects active opportunities and the latest chronicleLimit entries in reverse chronological order.

package household

import (
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// ComputeWelfareShield approximates national child-benefit and social-floor protection in [0.05, 0.85].
func ComputeWelfareShield(gdpPerCapitaUSD, wealthGini float64) float64 {
	d := kernel.Clamp((math.Log10(math.Max(gdpPerCapitaUSD, 300.0))-2.60)/2.18, 0.0, 1.0)
	return kernel.Clamp(0.05+0.72*d-math.Max(0, wealthGini-0.75)*0.80, 0.05, 0.85)
}

func livingParentsSorted(ws *kernel.WorldState, pid kernel.EntityID) []kernel.EntityID {
	var ids []kernel.EntityID
	for _, edge := range ws.Graph.Outgoing(pid, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt != nil && pEnt.Alive {
			ids = append(ids, pEnt.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

// CheckPovertyWorkPressure evaluates ILO/welfare-scaled youth household work pressure for Age 12..17 active actors.
func CheckPovertyWorkPressure(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) bool {
	ws := ctx.State
	if ent == nil || !ent.Alive || ent.ID != ws.ActiveActorID {
		return false
	}
	if pc.AgeYears < 12 || pc.AgeYears > 17 || pc.ActiveSideHustle == modern.SideHustleTeenPartTime || pc.PovertyWorkPressureCount >= 2 {
		return false
	}
	if modern.IsInCustody(*pc) || pc.HasAnyEnrolledDegree() ||
		pc.SchoolStatus == modern.SchoolStatusNotEnrolled || pc.SchoolStatus == modern.SchoolStatusCompleted ||
		len(livingParentsSorted(ws, ent.ID)) == 0 {
		return false
	}
	if ws.StoryletCooldowns != nil && ws.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] > ws.Clock.Tick {
		return false
	}
	isExt := pc.FamilyWealthClass == modern.FamilyClassExtremePoverty
	isDistressedWork := false
	if pc.FamilyWealthClass == modern.FamilyClassWorkingClass {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		var sumCash kernel.Amount
		for _, pid := range livingParentsSorted(ws, ent.ID) {
			sumCash += ws.Ledger.Balance(pid, cc.Currency)
		}
		if sumCash < scaledWage/2 {
			isDistressedWork = true
		}
	}
	if !isExt && !isDistressedWork {
		return false
	}

	classBase := 0.09
	if isExt {
		classBase = 0.28
	}
	shield := modern.WelfarePolicyFor(modern.EffectiveWelfareTier(cc)).FamilyPovertyShield
	pAnnual := kernel.Clamp((classBase+1.60*cc.ChildLabourRate)*(1.0-0.70*shield), 0.015, 0.580)
	pTick := 1.0 - math.Pow(1.0-pAnnual, 1.0/12.0)
	rng := kernel.SplitRNG(ws.Seed, "poverty_work_pressure", ent.ID, ws.Clock.Tick)
	if rng.Float64() >= pTick {
		return false
	}

	if ws.StoryletCooldowns != nil {
		ws.StoryletCooldowns[modern.StoryletFamilyPovertyWorkPressure] = ws.Clock.Tick + 24
	}
	pc.PovertyWorkPressureCount++
	ws.EnqueueInterrupt(kernel.PendingInterrupt{
		ID:         fmt.Sprintf("intr_%s_%d_%d", modern.StoryletFamilyPovertyWorkPressure, ws.Clock.Tick, pc.PovertyWorkPressureCount),
		StoryletID: modern.StoryletFamilyPovertyWorkPressure,
		Tick:       ws.Clock.Tick,
		PhaseOrder: int(kernel.PhaseEvents),
		EventSeq:   ws.NextEventSeq(),
		Title:      kernel.NewTextRef("modern.story.family_poverty_work_pressure.title", nil),
		Body:       kernel.NewTextRef("modern.story.family_poverty_work_pressure.body", nil),
		Choices: []kernel.InterruptChoice{
			{ID: "take_teen_work", Label: kernel.NewTextRef("modern.story.family_poverty_work_pressure.choice_work", nil)},
			{ID: "refuse_stay_school", Label: kernel.NewTextRef("modern.story.family_poverty_work_pressure.choice_school", nil)},
			{ID: "seek_aid_stipend", Label: kernel.NewTextRef("modern.story.family_poverty_work_pressure.choice_aid", nil)},
		},
	})
	return true
}

// ProcessParentalRetirement transitions Age 65+ RelParent entities to retirement and creates a modest pension stream.
func ProcessParentalRetirement(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) bool {
	ws := ctx.State
	if ent == nil || !ent.Alive || ent.ID == ws.ActiveActorID || pc.AgeYears < 65 || pc.Retired {
		return false
	}
	if ws.ActiveActorID == 0 || len(ws.Graph.FindBetween(ws.ActiveActorID, ent.ID, kernel.RelParent)) == 0 {
		return false
	}
	pc.Retired = true
	for _, edge := range ws.Graph.Outgoing(ent.ID, kernel.RelEmployedBy) {
		ws.Graph.Remove(edge.ID)
	}
	_ = kernel.SetComponent(ent, ctx.Components, modern.CompCareer, modern.CareerComponent{})
	if cc.TreasuryID != 0 && cc.Currency != "" && city.MedianFormalWage > 0 {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
		pension, err := kernel.MulDiv(scaledWage, 35, 100)
		if err == nil && pension >= 100 {
			ws.Contracts.Add(kernel.Contract{
				Kind:      "pension",
				Direction: kernel.DirectionInflow,
				Priority:  kernel.PriorityEssential,
				Payer:     cc.TreasuryID,
				Payee:     ent.ID,
				Resource:  cc.Currency,
				Amount:    pension,
				Source:    kernel.NewTextRef("modern.delta.income", nil),
				CreatedAt: ws.Clock.Tick,
				Active:    true,
			})
		}
	}
	return true
}

// HasCoParentSpouseInCity checks whether pid has an alive spouse in cityID and if that spouse owns an IsPrimary home there.
func HasCoParentSpouseInCity(ws *kernel.WorldState, comps *kernel.ComponentRegistry, pid, cityID kernel.EntityID) (hasSpouse bool, spouseOwnsPrimary bool) {
	ws.Graph.ForEachOutgoing(pid, kernel.RelSpouse, func(edge *kernel.Relation) bool {
		spEnt := ws.Entities.Get(edge.OtherEnd(pid))
		if spEnt == nil || !spEnt.Alive {
			return true
		}
		spc, ok, _ := kernel.BorrowComponent[modern.PersonComponent](spEnt, comps, modern.CompPerson)
		if !ok || spc.ResidenceCityID != cityID {
			return true
		}
		hasSpouse = true
		ws.Graph.ForEachOutgoing(spEnt.ID, kernel.RelOwns, func(own *kernel.Relation) bool {
			pEnt := ws.Entities.Get(own.To)
			if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
				return true
			}
			if prop, pOK, _ := kernel.BorrowComponent[modern.PropertyComponent](pEnt, comps, modern.CompProperty); pOK && prop.IsPrimary && prop.CityID == cityID {
				spouseOwnsPrimary = true
				return false
			}
			return true
		})
		return true
	})
	return hasSpouse, spouseOwnsPrimary
}

type qualifyingParent struct {
	id     kernel.EntityID
	excess kernel.Amount
	bal    kernel.Amount
	salary kernel.Amount
}

func collectQualifyingParents(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	childID kernel.EntityID,
	ccy kernel.ResourceID,
	minStrength float64,
	reserve kernel.Amount,
) []qualifyingParent {
	var relIDs []kernel.EntityID
	byID := make(map[kernel.EntityID]float64)
	for _, edge := range ws.Graph.Outgoing(childID, kernel.RelParent) {
		pEnt := ws.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive || edge.Strength < minStrength {
			continue
		}
		relIDs = append(relIDs, pEnt.ID)
		byID[pEnt.ID] = edge.Strength
	}
	slices.Sort(relIDs)
	out := make([]qualifyingParent, 0, len(relIDs))
	for _, pid := range relIDs {
		_ = byID[pid]
		pEnt := ws.Entities.Get(pid)
		bal := ws.Ledger.Balance(pid, ccy)
		if bal < reserve {
			continue
		}
		var sal kernel.Amount
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](pEnt, comps, modern.CompCareer); hasCar && car.Currency == ccy {
			sal = car.MonthlySalary
		}
		out = append(out, qualifyingParent{id: pid, bal: bal, excess: bal - reserve, salary: sal})
	}
	return out
}

// ProcessYouthAndStudentAllowances executes strict parent->child SFC pocket money (Ages 12-17) and student living support (18-24).
func ProcessYouthAndStudentAllowances(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) kernel.Amount {
	ws := ctx.State
	if ent == nil || !ent.Alive || cc.Currency == "" || city.MedianFormalWage <= 0 {
		return 0
	}
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage <= 0 {
		return 0
	}

	// Age 6..17 age-banded youth pocket money + standing save/spend policy (UP-16).
	if pc.AgeYears >= 6 && pc.AgeYears <= 17 {
		target := modern.ComputeYouthAllowanceTarget(scaledWage, pc.FamilyWealthClass, pc.AgeYears)
		if target <= 0 {
			return 0
		}
		parents := collectQualifyingParents(ws, ctx.Components, ent.ID, cc.Currency, 40.0, scaledWage*2)
		paid := transferFromParents(ws, parents, ent.ID, cc.Currency, target, "family:youth_allowance", false)
		if paid > 0 && cc.HouseholdPoolID != 0 {
			policy := modern.NormalizeYouthAllowancePolicy(pc.YouthAllowancePolicy)
			spendAmt := modern.ComputeYouthPocketSpend(paid, policy)
			if spendAmt > 0 && ws.Ledger.Balance(ent.ID, cc.Currency) >= spendAmt {
				if errT := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.HouseholdPoolID, cc.Currency, spendAmt, "youth:pocket_spend", false); errT == nil {
					applyYouthPocketPolicyEffects(ctx, ent, pc, policy)
				}
			}
		}
		return paid
	}

	// Age 18..24 enrolled university student living allowance.
	if pc.AgeYears >= 18 && pc.AgeYears <= 24 && pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0 {
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 && car.MonthlySalary >= (scaledWage*70)/100 {
			if !pc.StudentAllowancePaused {
				pc.StudentAllowancePaused = true
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.student_allowance_paused", nil), nil)
				}
			}
			return 0
		}
		var tierForCost string
		var share float64
		switch pc.FamilyWealthClass {
		case modern.FamilyClassMiddleClass:
			tierForCost, share = modern.LifestyleFrugal, 0.45
		case modern.FamilyClassAffluent:
			tierForCost, share = modern.LifestyleModest, 0.85
		case modern.FamilyClassUltraWealthy:
			tierForCost, share = modern.LifestyleComfortable, 1.15
		case modern.FamilyClassWorkingClass:
			tierForCost, share = modern.LifestyleFrugal, 0.25
		default:
			return 0
		}
		probePC := *pc
		probePC.LifestyleTier = tierForCost
		_, _, baseLiving := EstimateMonthlyLivingCost(ws, city, cc, probePC, false)
		target, err := kernel.MulDiv(baseLiving, int64(math.Round(share*10_000)), 10_000)
		if err != nil || target < 100 {
			return 0
		}
		reserve := scaledWage * 3
		if pc.FamilyWealthClass == modern.FamilyClassWorkingClass {
			reserve = scaledWage * 6
		}
		parents := collectQualifyingParents(ws, ctx.Components, ent.ID, cc.Currency, 50.0, reserve+target)
		paid := transferFromParents(ws, parents, ent.ID, cc.Currency, target, "family:student_allowance", true)
		if paid == 0 {
			if !pc.StudentAllowancePaused {
				pc.StudentAllowancePaused = true
				if ent.ID == ws.ActiveActorID {
					ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.student_allowance_paused", nil), nil)
				}
			}
		} else {
			pc.StudentAllowancePaused = false
		}
		return paid
	}
	return 0
}

// EstimateParentAllowanceAvailable mirrors transferFromParents without mutating the ledger,
// returning the amount parents can fund (either target or 0) including capToBudget (UP-17).
func EstimateParentAllowanceAvailable(
	ws *kernel.WorldState,
	comps *kernel.ComponentRegistry,
	childID kernel.EntityID,
	ccy kernel.ResourceID,
	minStrength float64,
	reserve kernel.Amount,
	target kernel.Amount,
	capToBudget bool,
) kernel.Amount {
	if ws == nil || comps == nil || target <= 0 {
		return 0
	}
	parents := collectQualifyingParents(ws, comps, childID, ccy, minStrength, reserve)
	if len(parents) == 0 {
		return 0
	}
	var totalCap kernel.Amount
	for _, p := range parents {
		c := p.excess
		if capToBudget {
			maxMonthly := (p.salary*30)/100 + (p.bal*2)/100
			if maxMonthly < c {
				c = maxMonthly
			}
		}
		if c > 0 {
			totalCap += c
		}
	}
	if totalCap < target {
		return 0
	}
	return target
}

func applyYouthPocketPolicyEffects(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	policy string,
) {
	ws := ctx.State
	tick := ws.Clock.Tick
	bumpFriends := func(maxCount int, delta float64) {
		var friendEdgeIDs []kernel.RelationID
		for _, rk := range []string{kernel.RelFriend, kernel.RelSibling} {
			for _, edge := range ws.Graph.Outgoing(ent.ID, rk) {
				other := ws.Entities.Get(edge.OtherEnd(ent.ID))
				if other != nil && other.Alive {
					friendEdgeIDs = append(friendEdgeIDs, edge.ID)
				}
			}
		}
		slices.Sort(friendEdgeIDs)
		for i := 0; i < len(friendEdgeIDs) && i < maxCount; i++ {
			if edge := ws.Graph.Get(friendEdgeIDs[i]); edge != nil {
				edge.Strength = kernel.Clamp(edge.Strength+delta, 0, 100)
			}
		}
	}
	switch modern.NormalizeYouthAllowancePolicy(policy) {
	case modern.YouthAllowanceSave:
		pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
			Kind:        modern.MoodletYouthPocketJoy,
			Valence:     1,
			StressNudge: -0.2,
			CreatedTick: tick,
			ExpiresTick: tick + 2,
		}, tick)
	case modern.YouthAllowanceFunFriends:
		bumpFriends(3, 0.7)
		ent.BaseStats["core:stat:social_capital"] = kernel.Clamp(ent.BaseStats["core:stat:social_capital"]+0.15, 0, 100)
		pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
			Kind:        modern.MoodletYouthPocketJoy,
			Valence:     1,
			StressNudge: -1.0,
			CreatedTick: tick,
			ExpiresTick: tick + 2,
		}, tick)
	case modern.YouthAllowanceBooksHobbies:
		eduGain := modern.ApplySoftCapGain(
			ent.BaseStats[statEducation],
			0.25,
			modern.EduRateMult(pc.Innate, pc.CongenitalTraits),
			modern.SoftCapFor(pc.Innate.Normalized().Intellect),
		)
		ent.BaseStats[statEducation] = kernel.Clamp(ent.BaseStats[statEducation]+eduGain, 0, 100)
		if hob, okH, _ := kernel.GetComponent[modern.HobbiesComponent](ent, ctx.Components, modern.CompHobbies); okH && len(hob.Hobbies) > 0 {
			for i := range hob.Hobbies {
				if hob.Hobbies[i].Active && !hob.Hobbies[i].InjuryPaused {
					hob.Hobbies[i].Skill = kernel.Clamp(hob.Hobbies[i].Skill+0.35, 0, 100)
					_ = kernel.SetComponent(ent, ctx.Components, modern.CompHobbies, hob)
					break
				}
			}
		}
		pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
			Kind:        modern.MoodletYouthPocketJoy,
			Valence:     1,
			StressNudge: -0.4,
			CreatedTick: tick,
			ExpiresTick: tick + 2,
		}, tick)
	default: // balanced
		bumpFriends(2, 0.3)
		pc.Moodlets = modern.UpsertMoodlet(pc.Moodlets, modern.Moodlet{
			Kind:        modern.MoodletYouthPocketJoy,
			Valence:     1,
			StressNudge: -0.6,
			CreatedTick: tick,
			ExpiresTick: tick + 2,
		}, tick)
	}
}

func transferFromParents(
	ws *kernel.WorldState,
	parents []qualifyingParent,
	childID kernel.EntityID,
	ccy kernel.ResourceID,
	target kernel.Amount,
	reason string,
	capToBudget bool,
) kernel.Amount {
	if len(parents) == 0 || target <= 0 {
		return 0
	}
	var totalCap kernel.Amount
	caps := make([]kernel.Amount, len(parents))
	for i, p := range parents {
		c := p.excess
		if capToBudget {
			maxMonthly := (p.salary*30)/100 + (p.bal*2)/100
			if maxMonthly < c {
				c = maxMonthly
			}
		}
		if c < 0 {
			c = 0
		}
		caps[i] = c
		totalCap += c
	}
	if totalCap < target {
		return 0
	}
	var paid kernel.Amount
	rem := target
	for i, p := range parents {
		want := rem
		if i < len(parents)-1 && totalCap > 0 {
			w, _ := kernel.MulDiv(target, int64(caps[i]), int64(totalCap))
			want = w
		}
		if want > caps[i] {
			want = caps[i]
		}
		if want > 0 && ws.Ledger.Transfer(ws.Clock.Tick, p.id, childID, ccy, want, reason, false) == nil {
			paid += want
			rem -= want
		}
	}
	return paid
}

// ProcessComingOfAgeGiftV0102 executes the Age-18 coming-of-age gift without forfeiting on non-zero youth cash.
func ProcessComingOfAgeGiftV0102(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	city modern.CityComponent,
	cc modern.CountryComponent,
) kernel.Amount {
	ws := ctx.State
	if ent == nil || !ent.Alive || ent.ID != ws.ActiveActorID || pc.AgeYears < 18 || pc.ComingOfAgeGiftPaid || cc.Currency == "" {
		return 0
	}
	pc.ComingOfAgeGiftPaid = true
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	if scaledWage <= 0 {
		return 0
	}
	parentIDs := livingParentsSorted(ws, ent.ID)
	if len(parentIDs) == 0 {
		if cc.HouseholdPoolID == 0 {
			return 0
		}
		gift, err := kernel.MulDiv(scaledWage, 50, 100)
		if err != nil || gift <= 0 {
			return 0
		}
		if ws.Ledger.Transfer(ws.Clock.Tick, cc.HouseholdPoolID, ent.ID, cc.Currency, gift, "life:coming_of_age_gift", true) == nil {
			return gift
		}
		return 0
	}

	var mult float64
	switch pc.FamilyWealthClass {
	case modern.FamilyClassExtremePoverty:
		return 0
	case modern.FamilyClassWorkingClass:
		mult = 0.35
	case modern.FamilyClassAffluent:
		mult = 3.00
	case modern.FamilyClassUltraWealthy:
		mult = 5.00
	default:
		mult = 1.50
	}
	desired, err := kernel.MulDiv(scaledWage, int64(math.Round(mult*10_000)), 10_000)
	if err != nil || desired <= 0 {
		return 0
	}
	var sumCash kernel.Amount
	for _, pid := range parentIDs {
		sumCash += ws.Ledger.Balance(pid, cc.Currency)
	}
	capAmt := (sumCash * 15) / 100
	if desired > capAmt {
		desired = capAmt
	}
	if desired < 100 {
		return 0
	}
	var paid kernel.Amount
	rem := desired
	for i, pid := range parentIDs {
		bal := ws.Ledger.Balance(pid, cc.Currency)
		want := rem
		if i < len(parentIDs)-1 && sumCash > 0 {
			w, _ := kernel.MulDiv(desired, int64(bal), int64(sumCash))
			want = w
		}
		if want > bal {
			want = bal
		}
		if want > 0 && ws.Ledger.Transfer(ws.Clock.Tick, pid, ent.ID, cc.Currency, want, "life:coming_of_age_gift", false) == nil {
			paid += want
			rem -= want
		}
	}
	return paid
}

// ProcessTrustFundsTick evaluates Age-16 reveal, Age UnlockAge disbursement, stipulations, and Age-30 50/50 failsafe.
func ProcessTrustFundsTick(
	ctx *kernel.TickContext,
	ent *kernel.Entity,
	pc *modern.PersonComponent,
	prevAge int,
	cc modern.CountryComponent,
) bool {
	if ent == nil || !ent.Alive || len(pc.TrustFunds) == 0 {
		return false
	}
	ws := ctx.State
	changed := false
	for i := range pc.TrustFunds {
		tf := &pc.TrustFunds[i]
		if tf.Status == modern.TrustStatusDisbursed || tf.Status == modern.TrustStatusForfeitedPartial || tf.EscrowEntityID == 0 {
			continue
		}
		bal := ws.Ledger.Balance(tf.EscrowEntityID, tf.Currency)
		if prevAge < 16 && pc.AgeYears >= 16 && ent.ID == ws.ActiveActorID {
			ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.trust_revealed", map[string]kernel.ParamValue{
				"Amount": kernel.MoneyValParam(bal, tf.Currency),
				"Age":    kernel.IntParam(int64(tf.UnlockAge)),
			}), nil)
		}
		if pc.AgeYears < tf.UnlockAge {
			continue
		}
		if trustStipulationSatisfied(*pc, tf.Stipulation, cc.ISO3) {
			if bal > 0 {
				if err := ws.Ledger.Transfer(ws.Clock.Tick, tf.EscrowEntityID, ent.ID, tf.Currency, bal, "trust:disbursement", false); err != nil {
					continue
				}
			}
			tf.Status = modern.TrustStatusDisbursed
			tf.DisbursedTick = ws.Clock.Tick
			changed = true
			ctx.Bus.Emit(kernel.Event{
				Type:     modern.EventReliefShock,
				Tick:     ws.Clock.Tick,
				Seq:      ws.NextEventSeq(),
				SourceID: ent.ID,
				Payload: modern.ReliefShockPayload{
					PersonID: ent.ID,
					Key:      "trust_unlocked",
					Shock:    modern.ReliefShockTrustUnlocked(),
				},
			})
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.trust_unlocked", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(bal, tf.Currency),
				}), nil)
			}
			continue
		}

		// Anti-soft-lock Age-30 alternate 50/50 settlement when stipulation remains unmet.
		if pc.AgeYears >= 30 {
			half := bal / 2
			rest := bal - half
			if half > 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, tf.EscrowEntityID, ent.ID, tf.Currency, half, "trust:partial_disbursement", false)
			}
			dest := cc.HouseholdPoolID
			if gEnt := ws.Entities.Get(tf.GrantorID); gEnt != nil && gEnt.Alive {
				dest = gEnt.ID
			}
			if rest > 0 && dest != 0 {
				_ = ws.Ledger.Transfer(ws.Clock.Tick, tf.EscrowEntityID, dest, tf.Currency, rest, "trust:stipulation_forfeit", false)
			}
			tf.Status = modern.TrustStatusForfeitedPartial
			tf.DisbursedTick = ws.Clock.Tick
			changed = true
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.trust_partial_forfeit", map[string]kernel.ParamValue{
					"Amount": kernel.MoneyValParam(half, tf.Currency),
				}), nil)
			}
			continue
		}

		if tf.Status == modern.TrustStatusLocked {
			tf.Status = modern.TrustStatusStipulationPending
			changed = true
			if ent.ID == ws.ActiveActorID {
				ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.trust_stipulation_pending", map[string]kernel.ParamValue{
					"Age": kernel.IntParam(int64(tf.UnlockAge)),
				}), nil)
			}
		}
	}
	return changed
}

func trustStipulationSatisfied(pc modern.PersonComponent, stip, iso3 string) bool {
	switch stip {
	case "", modern.TrustStipNone:
		return true
	case modern.TrustStipBachelorsDegree:
		return modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeBachelors, "", iso3, false) ||
			modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", iso3, false)
	case modern.TrustStipCleanRecord:
		return pc.LegalStatus == "" || pc.LegalStatus == modern.LegalStatusClean
	default:
		return true
	}
}

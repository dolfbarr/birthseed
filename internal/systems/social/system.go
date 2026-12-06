package social

import (
	"fmt"
	"math"
	"slices"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/statsdb"
)

const (
	statStress    kernel.StatID = "core:stat:stress"
	statEducation kernel.StatID = "core:stat:education"

	maxLivingFriends = 8
)

var milestoneAges = [...]int{25, 40, 60, 75}

// System maintains the asymmetric social graph, runs the lightweight ~150-LOC SimpleActorPolicy
// for autonomous cohort peers & grown children, and emits range-crossing Age 25/40/60/75
// milestone comparison cards that never miss under 3m or 12m cadences.
type System struct {
	CapitalMarketsPoolID kernel.EntityID
}

func New(capitalMarketsPoolID kernel.EntityID) *System {
	return &System{CapitalMarketsPoolID: capitalMarketsPoolID}
}

func (*System) Name() string        { return "social" }
func (*System) Phase() kernel.Phase { return kernel.PhasePlayer }

func (s *System) Tick(ctx *kernel.TickContext) error {
	ws := ctx.State

	// 1. Maintain social graph strength decay & active actor support-network stress buffer.
	s.tickRelationships(ctx)

	// 2. Range-crossing Age 25/40/60/75 milestone cards for active actor.
	if err := s.checkMilestones(ctx); err != nil {
		return err
	}

	// 3. Quarterly organic friendship growth & autonomous SimpleActorPolicy for alive non-active peers & grown children.
	if ws.Clock.Tick > 0 && ws.Clock.IsQuarterBoundary(ws.Clock.Tick) {
		if err := s.growOrganicFriends(ctx); err != nil {
			return err
		}
		for _, pid := range ws.Entities.ByKind(kernel.KindPerson) {
			if pid == ws.ActiveActorID {
				continue
			}
			ent := ws.Entities.Get(pid)
			if ent == nil || !ent.Alive {
				continue
			}
			pc, hasPC, err := kernel.GetComponent[modern.PersonComponent](ent, ctx.Components, modern.CompPerson)
			if err != nil || !hasPC || pc.AgeYears < 18 {
				continue
			}
			if !pc.IsPeer && !s.isFamilyOfActive(ws, pid) {
				continue
			}
			if err := s.runSimpleActorPolicy(ctx, ent, pc); err != nil {
				return err
			}
		}
	}
	return nil
}

func (*System) isFamilyOfActive(ws *kernel.WorldState, pid kernel.EntityID) bool {
	if ws.ActiveActorID == 0 {
		return false
	}
	return len(ws.Graph.FindBetween(ws.ActiveActorID, pid, kernel.RelChild)) > 0 ||
		len(ws.Graph.FindBetween(ws.ActiveActorID, pid, kernel.RelSpouse)) > 0 ||
		len(ws.Graph.FindBetween(ws.ActiveActorID, pid, kernel.RelParent)) > 0
}

func (*System) tickRelationships(ctx *kernel.TickContext) {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return
	}
	agg := modern.AggregateActorItemEffects(ws, ctx.Components, ctx.Catalog, actor.ID, nil, nil, nil, nil)
	friendDecay := 0.25 * (1.0 - agg.FriendDecayDiscount)
	hc, hasHC, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	audFamilyDecay := 0.0
	if hasHC && modern.HasActiveHabitStage(&hc, modern.HabitAlcohol, modern.HabitStageDependent) {
		audFamilyDecay = 0.5
	}
	support := 0.0
	// Close birth/chosen family relations provide steady emotional support with zero trust decay unless eroded by AUD;
	// non-family friends/mentors gently decay unless maintained.
	allRelKinds := []string{
		kernel.RelParent, kernel.RelSibling, kernel.RelGrandparent, kernel.RelAuntUncle,
		kernel.RelSpouse, kernel.RelChild, kernel.RelFriend, kernel.RelMentor,
	}
	for _, kind := range allRelKinds {
		for _, edge := range ws.Graph.Outgoing(actor.ID, kind) {
			rel := ws.Graph.Get(edge.ID)
			if rel == nil {
				continue
			}
			other := ws.Entities.Get(rel.OtherEnd(actor.ID))
			if other == nil || !other.Alive {
				continue
			}
			if kind == kernel.RelChild {
				if childPC, hasCPC, _ := kernel.GetComponent[modern.PersonComponent](other, ctx.Components, modern.CompPerson); hasCPC && childPC.AgeYears < 18 {
					continue
				}
			}
			if kind == kernel.RelFriend || kind == kernel.RelMentor {
				rel.Strength = clampVal(rel.Strength-friendDecay-audFamilyDecay, 0, 100)
			} else if audFamilyDecay > 0 {
				rel.Strength = clampVal(rel.Strength-audFamilyDecay, 0, 100)
			}
			if rel.Strength >= 60 {
				support += 0.15
			}
		}
	}
	if support > 0 {
		actor.BaseStats[statStress] = clampVal(actor.BaseStats[statStress]-minFloat(support, 0.6), 0, 100)
	}
}

func (*System) growOrganicFriends(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !has || pc.AgeYears < 6 {
		return nil
	}
	livingFriends := 0
	for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelFriend) {
		if other := ws.Entities.Get(edge.OtherEnd(actor.ID)); other != nil && other.Alive {
			livingFriends++
		}
	}
	if livingFriends >= maxLivingFriends {
		return nil
	}

	var contextKey string
	var chance float64
	switch {
	case pc.AgeYears >= 6 && pc.AgeYears < 18 && pc.SchoolStatus != modern.SchoolStatusNotEnrolled:
		contextKey = "school"
		chance = 0.18
	case pc.EnrolledDegree != "" && pc.DegreeMonthsLeft > 0:
		contextKey = "university"
		chance = 0.22
	default:
		if car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer); hasCar && car.EmployerID != 0 {
			contextKey = "work"
			chance = 0.16
		} else if ws.Focus == kernel.FocusNetwork && pc.AgeYears >= 16 {
			contextKey = "community"
			chance = 0.15
		}
	}
	var hobbyTag string
	if hob, hasHob, _ := kernel.GetComponent[modern.HobbiesComponent](actor, ctx.Components, modern.CompHobbies); hasHob {
		bestSk := -1.0
		for _, r := range hob.Hobbies {
			if r.Active && r.Skill > bestSk {
				bestSk = r.Skill
				hobbyTag = "hobby_" + r.Domain
			}
		}
	}
	if hobbyTag != "" {
		if contextKey == "" {
			contextKey = hobbyTag
			chance = 0.16
		} else if kernel.SplitRNG(ws.Seed, "organic_friend_hobby", actor.ID, ws.Clock.Tick).Float64() < 0.35 {
			contextKey = hobbyTag
			chance += 0.10
		}
	}
	if contextKey == "" {
		return nil
	}
	if ws.Focus == kernel.FocusNetwork {
		chance += 0.08
	}
	chance *= modern.SocialRateMult(pc.Innate, pc.CongenitalTraits)
	chance = clampVal(chance, 0.05, 0.45)

	fRNG := kernel.SplitRNG(ws.Seed, "organic_friend", actor.ID, ws.Clock.Tick)
	if fRNG.Float64() >= chance {
		return nil
	}

	iso := "USA"
	if cEnt := ws.Entities.Get(pc.ResidenceCountryID); cEnt != nil {
		if cc, hasCC, _ := kernel.GetComponent[modern.CountryComponent](cEnt, ctx.Components, modern.CompCountry); hasCC && cc.ISO3 != "" {
			iso = cc.ISO3
		}
	}
	ident := statsdb.GenerateIdentity(fRNG, iso)
	var friendAge int
	switch contextKey {
	case "school":
		friendAge = maxInt(6, pc.AgeYears+fRNG.IntN(3)-1)
	case "university":
		friendAge = maxInt(18, pc.AgeYears+fRNG.IntN(5)-2)
	default:
		friendAge = maxInt(18, pc.AgeYears+fRNG.IntN(11)-4)
	}
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	traitPool := [][]string{{"loyal"}, {"curious"}, {"gregarious"}, {"empathetic"}, {"diligent"}}
	friend := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindPerson,
		DefID: fmt.Sprintf("modern:friend:%d", ws.Clock.Tick),
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
			"en": kernel.StrParam(ident.FullNameEN),
			"ru": kernel.StrParam(ident.FullNameRU),
		}),
		BaseStats: map[kernel.StatID]float64{
			"core:stat:health":       90,
			"core:stat:stress":       10,
			"core:stat:education":    clampVal(actor.BaseStats[statEducation], 20, 75),
			"core:stat:credit_score": 660,
		},
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := kernel.SetComponent(friend, ctx.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN:            ident.FullNameEN,
		FullNameRU:            ident.FullNameRU,
		NationalityEN:         ident.NationalityEN,
		NationalityRU:         ident.NationalityRU,
		BirthCityID:           pc.ResidenceCityID,
		BirthTick:             ws.Clock.Tick - kernel.Tick(friendAge*int(tpy)),
		AgeYears:              friendAge,
		CitizenshipCountryID:  pc.ResidenceCountryID,
		ResidenceCountryID:    pc.ResidenceCountryID,
		ResidenceCityID:       pc.ResidenceCityID,
		TaxResidencyCountryID: pc.ResidenceCountryID,
		LifestyleTier:         modern.LifestyleModest,
		BandwidthCap:          100,
		Traits:                traitPool[fRNG.IntN(len(traitPool))],
	}); err != nil {
		return err
	}
	var friendTags []string
	if hobbyTag != "" && contextKey == hobbyTag {
		friendTags = []string{hobbyTag}
	}
	ws.Graph.Add(kernel.Relation{
		From:      actor.ID,
		To:        friend.ID,
		Kind:      kernel.RelFriend,
		Strength:  54 + float64(fRNG.IntN(15)),
		Tags:      friendTags,
		CreatedAt: ws.Clock.Tick,
	})
	ctx.RecordChronicle("social", kernel.NewTextRef("modern.chron.new_friend", map[string]kernel.ParamValue{
		"Context": kernel.RefParam(kernel.NewTextRef("modern.friend_ctx."+contextKey, nil)),
		"Target":  kernel.EntityParam(friend.ID),
	}), nil)
	return nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (*System) checkMilestones(ctx *kernel.TickContext) error {
	ws := ctx.State
	if ws.ActiveActorID == 0 {
		return nil
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil || !actor.Alive {
		return nil
	}
	pc, has, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !has {
		return nil
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return nil
	}
	for _, targetAge := range milestoneAges {
		if pc.LastMilestoneAge < targetAge && pc.AgeYears >= targetAge {
			pc.LastMilestoneAge = targetAge
			alivePeers := 0
			for _, edge := range ws.Graph.Outgoing(actor.ID, kernel.RelPeer) {
				if pEnt := ws.Entities.Get(edge.OtherEnd(actor.ID)); pEnt != nil && pEnt.Alive {
					alivePeers++
				}
			}
			if alivePeers > 0 {
				ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.milestone_peers", map[string]kernel.ParamValue{
					"Age":   kernel.IntParam(int64(targetAge)),
					"Peers": kernel.IntParam(int64(alivePeers)),
				}), nil)
			}
		}
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// runSimpleActorPolicy executes a compact deterministic autonomous policy for cohort peers
// and grown children: employment, lifestyle discipline, education growth, and SFC savings/investing.
func (s *System) runSimpleActorPolicy(ctx *kernel.TickContext, ent *kernel.Entity, pc modern.PersonComponent) error {
	ws := ctx.State
	cityEnt := ws.Entities.Get(pc.ResidenceCityID)
	countryEnt := ws.Entities.Get(pc.ResidenceCountryID)
	if cityEnt == nil || countryEnt == nil {
		return nil
	}
	city, okCi, _ := kernel.GetComponent[modern.CityComponent](cityEnt, ctx.Components, modern.CompCity)
	cc, okCC, _ := kernel.GetComponent[modern.CountryComponent](countryEnt, ctx.Components, modern.CompCountry)
	if !okCi || !okCC {
		return nil
	}

	ambitious := slices.Contains(pc.Traits, "ambitious")
	frugal := slices.Contains(pc.Traits, "frugal")
	riskTaker := slices.Contains(pc.Traits, "risk_taker")

	// 1. Education drift.
	eduGain := 0.4
	if ambitious {
		eduGain = 0.8
	}
	ent.BaseStats[statEducation] = clampVal(ent.BaseStats[statEducation]+eduGain, 0, 100)

	// 2. Employment search if unemployed (skipping retirees and extreme_poverty homemakers).
	car, _, _ := kernel.GetComponent[modern.CareerComponent](ent, ctx.Components, modern.CompCareer)
	if car.EmployerID == 0 && !pc.Retired && pc.FamilyWealthClass != modern.FamilyClassExtremePoverty {
		for _, fid := range ws.Entities.ByKind(kernel.KindFirm) {
			fEnt := ws.Entities.Get(fid)
			if fEnt == nil || !fEnt.Alive {
				continue
			}
			fc, hasF, _ := kernel.GetComponent[modern.FirmComponent](fEnt, ctx.Components, modern.CompFirm)
			if !hasF || fc.CityID != pc.ResidenceCityID {
				continue
			}
			redenom := ws.RedenomFactor[cc.Currency]
			if redenom <= 0 {
				redenom = 1.0
			}
			scale := cc.CPIIndex / redenom
			if scale < 0.001 {
				scale = 1.0
			}
			mult := 0.95
			if ambitious {
				mult = 1.25
			}
			salBps := int64(math.Round(mult * scale * 10_000))
			sal, _ := kernel.MulDiv(city.MedianFormalWage, salBps, 10_000)
			if sal < 100 {
				sal = 100
			}
			ws.Graph.Add(kernel.Relation{From: ent.ID, To: fid, Kind: kernel.RelEmployedBy, CreatedAt: ws.Clock.Tick})
			car = modern.CareerComponent{
				EmployerID:        fid,
				EmployerCityID:    pc.ResidenceCityID,
				EmployerCountryID: pc.ResidenceCountryID,
				CareerDefID:       "peer_role",
				SectorID:          fc.SectorID,
				RemoteTier:        modern.RemoteOnsite,
				Currency:          cc.Currency,
				MonthlySalary:     sal,
				BandwidthCost:     44,
				Performance:       60,
			}
			if err := kernel.SetComponent(ent, ctx.Components, modern.CompCareer, car); err != nil {
				return err
			}
			break
		}
	}

	// 3. Solvency-aware lifestyle adjustment.
	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, ws.RedenomFactor[cc.Currency])
	cash := ws.Ledger.Balance(ent.ID, cc.Currency)
	if frugal || cash < scaledWage*2 {
		pc.LifestyleTier = modern.LifestyleFrugal
	} else if cash > scaledWage*18 && !frugal {
		pc.LifestyleTier = modern.LifestyleComfortable
	} else {
		pc.LifestyleTier = modern.LifestyleModest
	}
	if err := kernel.SetComponent(ent, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}

	// 4. Surplus investing (25% of excess cash > 6x median wage into equities or sovereign bonds, 100% SFC).
	reserve := scaledWage * 6
	if cash <= reserve {
		return nil
	}
	investAmt := (cash - reserve) / 4
	if investAmt < 1_000 {
		return nil
	}

	if (riskTaker || ambitious) && s.CapitalMarketsPoolID != 0 {
		for _, mid := range ws.Entities.ByKind(kernel.KindMarket) {
			mEnt := ws.Entities.Get(mid)
			if mEnt == nil || !mEnt.Alive {
				continue
			}
			mc, hasM, _ := kernel.GetComponent[modern.MarketComponent](mEnt, ctx.Components, modern.CompMarket)
			if !hasM || mc.CountryID != pc.ResidenceCountryID || mc.Price <= 0 {
				continue
			}
			shares := int64(investAmt / mc.Price)
			if shares < 1 {
				break
			}
			cost, err := kernel.MulDiv(mc.Price, shares, 1)
			if err != nil || cost <= 0 || cost > cash {
				break
			}
			if err := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, s.CapitalMarketsPoolID, mc.Currency, cost, "peer:equity_buy", false); err == nil {
				existing := ws.Graph.FindBetween(ent.ID, mid, kernel.RelOwns)
				if len(existing) > 0 {
					rel := ws.Graph.Get(existing[0])
					rel.Meta["qty_millis"] += float64(shares * 1000)
					rel.Meta["qty"] += float64(shares)
				} else {
					ws.Graph.Add(kernel.Relation{
						From: ent.ID, To: mid, Kind: kernel.RelOwns,
						Meta:      map[string]float64{"qty": float64(shares), "qty_millis": float64(shares * 1000)},
						CreatedAt: ws.Clock.Tick,
					})
				}
			}
			return nil
		}
	}

	// Conservative peers buy domestic Sovereign Bond.
	if cc.TreasuryID != 0 {
		if err := ws.Ledger.Transfer(ws.Clock.Tick, ent.ID, cc.TreasuryID, cc.Currency, investAmt, "peer:bond_buy", false); err == nil {
			bondEnt := ws.Entities.Add(kernel.Entity{
				Kind:      kernel.KindItem,
				DefID:     "modern:bond:sovereign",
				NameRef:   kernel.NewTextRef("modern.bond.name", map[string]kernel.ParamValue{"Country": kernel.EntityParam(pc.ResidenceCountryID)}),
				CreatedAt: ws.Clock.Tick,
				Alive:     true,
			})
			_ = kernel.SetComponent(bondEnt, ctx.Components, modern.CompBond, modern.BondHoldingComponent{
				CountryID: pc.ResidenceCountryID,
				Currency:  cc.Currency,
				Principal: investAmt,
				YieldRate: countryEnt.BaseStats["modern:stat:policy_rate"],
			})
			ws.Graph.Add(kernel.Relation{From: ent.ID, To: bondEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
		}
	}
	return nil
}

func clampVal(v, lo, hi float64) float64 {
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

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

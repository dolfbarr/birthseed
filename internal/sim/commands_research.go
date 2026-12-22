package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
	"birthseed/internal/statsdb"
	"birthseed/internal/systems/techwaves"
)

// v0.9.0 Academic Publishing, IP Patents & Deep-Tech Spinout two-phase commands.
const (
	CmdPublishPaper    = "publish_paper"
	CmdFilePatent      = "file_patent"
	CmdSpinoutDeepTech = "spinout_deep_tech"
)

const (
	publishCooldownTicks kernel.Tick = 12
	patentCooldownTicks  kernel.Tick = 24
)

func (e *Engine) registerResearchCommands() {
	e.RegisterCommand(CmdPublishPaper, &publishPaperHandler{eng: e})
	e.RegisterCommand(CmdFilePatent, &filePatentHandler{eng: e})
	e.RegisterCommand(CmdSpinoutDeepTech, &spinoutDeepTechHandler{eng: e})
}

func hasEarnedFaculty(degs []modern.EarnedDegree, facultyID string) bool {
	for _, d := range degs {
		if d.MajorID == facultyID || d.MinorMajorID == facultyID {
			return true
		}
	}
	return false
}

func patentTitleKeyForSector(sectorID string) string {
	switch sectorID {
	case "tech", "energy", "finance", "real_estate", "consumer", "defense", "healthcare", "legal":
		return "modern.patent.sector." + sectorID
	default:
		return "modern.patent.sector.tech"
	}
}

func defaultPatentSector(pc modern.PersonComponent, car modern.CareerComponent, hasSector func(string) bool) string {
	if car.EmployerID != 0 && car.SectorID != "" {
		if hasSector(car.SectorID) {
			return car.SectorID
		}
	}
	for i := len(pc.EarnedDegrees) - 1; i >= 0; i-- {
		switch pc.EarnedDegrees[i].MajorID {
		case "medicine_clinical", "pharmacy_nursing", "agri_biotech_vet", "psychology_social":
			return "healthcare"
		case "elec_energy_eng", "aviation_maritime":
			return "energy"
		case "civil_mech_eng", "architecture_design":
			return "real_estate"
		case "economics_finance":
			return "finance"
		case "law_jurisprudence", "public_policy_diplomacy":
			return "legal"
		case "business_management", "arts_media_journalism", "education_pedagogy", "humanities_languages", "hospitality_culinary":
			return "consumer"
		case "cs_ict", "natural_sciences", "applied_trades":
			return "tech"
		}
	}
	return "tech"
}

func findAlignedTechWave(state *kernel.WorldState, comps *kernel.ComponentRegistry, sectorID string) (waveID, phase string, oddsDelta, royaltyMult float64) {
	royaltyMult = 1.0
	if state == nil || comps == nil {
		return "", "", 0, royaltyMult
	}
	for _, id := range state.Entities.ByKind(kernel.KindPool) {
		ent := state.Entities.Get(id)
		if ent == nil || !ent.Alive || ent.DefID != techwaves.PoolDefID {
			continue
		}
		tw, ok, _ := kernel.GetComponent[modern.TechWavesComponent](ent, comps, modern.CompTechWaves)
		if !ok {
			continue
		}
		var best modern.TechWaveRecord
		bestRank := 0
		for _, w := range tw.Waves {
			aligned := w.BoostSectorID == sectorID || (sectorID == "healthcare" && w.ID == "biotech_longevity")
			if !aligned || w.Phase == modern.WavePhaseDormant {
				continue
			}
			rank := 1
			switch w.Phase {
			case modern.WavePhaseBoom:
				rank = 3
			case modern.WavePhaseEmerging:
				rank = 2
			}
			if rank > bestRank {
				best = w
				bestRank = rank
			}
		}
		if bestRank == 0 {
			return "", "", 0, royaltyMult
		}
		switch best.Phase {
		case modern.WavePhaseBoom:
			return best.ID, best.Phase, 0.15, 1.50
		case modern.WavePhaseEmerging:
			return best.ID, best.Phase, 0.08, 1.20
		default:
			return best.ID, best.Phase, 0.03, 1.05
		}
	}
	return "", "", 0, royaltyMult
}

// --- 1. PublishPaper ---

type PublishPaperPayload struct {
	Topic     string          `json:"topic,omitempty"`
	AdvisorID kernel.EntityID `json:"advisor_id,omitempty"`
}

type publishPaperPlan struct {
	ActorID      kernel.EntityID
	HHPoolID     kernel.EntityID
	AdvisorRelID kernel.RelationID
	Currency     kernel.ResourceID
	FeeLocal     kernel.Amount
	DepthUSD     kernel.Amount
	FinalOdds    float64
	Topic        string
	Field        string
}

type publishPaperHandler struct{ eng *Engine }

func (h *publishPaperHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p PublishPaperPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: available from age 18", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot publish academic papers while incarcerated", ErrInvalidCommand)
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	inScienceJob := hasCar && car.EmployerID != 0 && (car.TrackID == "science" || car.TrackID == "education")
	enrolledGrad := pc.DegreeMonthsLeft > 0 && (pc.EnrolledDegree == modern.DegreeMasters || pc.EnrolledDegree == modern.DegreePhD)
	activeTags := h.eng.actorActiveCredTags(state, actor, cc.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, cc.ISO3)
	hasGradDeg := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeMasters, "", cc.ISO3, hasMeister) ||
		modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreeProfessional, "", cc.ISO3, hasMeister) ||
		modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreePhD, "", cc.ISO3, hasMeister)
	if !hasGradDeg && !enrolledGrad && !inScienceJob {
		return ActionPlan{}, fmt.Errorf("%w: academic publishing requires a Master's/Professional/PhD degree, graduate enrollment, or a Science role", ErrInvalidCommand)
	}
	if (pc.LastPublishTick > 0 || pc.PublicationsCount > 0) && state.Clock.Tick < pc.LastPublishTick+publishCooldownTicks {
		rem := int(pc.LastPublishTick + publishCooldownTicks - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         fmt.Sprintf("publish paper cooldown active (%d months left)", rem),
		}
	}

	var advisorRel *kernel.Relation
	for _, pe := range state.Graph.Outgoing(actor.ID, kernel.RelProfessor) {
		if other := state.Entities.Get(pe.OtherEnd(actor.ID)); other == nil || !other.Alive {
			continue
		}
		if pe.Strength >= 60 && (p.AdvisorID == 0 || pe.OtherEnd(actor.ID) == p.AdvisorID) {
			advisorRel = state.Graph.Get(pe.ID)
			break
		}
	}
	var feeLocal kernel.Amount
	if !inScienceJob && !enrolledGrad {
		scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
		feeLocal, _ = kernel.MulDiv(scaledWage, 15, 100)
		if advisorRel != nil {
			feeLocal, _ = kernel.MulDiv(feeLocal, 50, 100)
		}
		if feeLocal < 10_000 {
			feeLocal = 10_000
		}
		if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
			return ActionPlan{}, &ActionBlockedError{
				Status:        wire.ActionStatusNeedCash,
				RequiredMinor: feeLocal,
				RequiredCcy:   cc.Currency,
				Detail:        "insufficient funds for research publication fee",
			}
		}
	}

	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	n := pc.Innate.Normalized()
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-55)*0.008, -0.18, 0.22)},
		{LabelKey: "modern.odds.intellect", Delta: clampFloat(float64(n.Intellect-10)*0.015, -0.10, 0.14)},
		{LabelKey: "modern.odds.willpower", Delta: clampFloat(float64(n.Willpower-10)*0.010, -0.06, 0.08)},
	}
	if modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreePhD, "", cc.ISO3, hasMeister) {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.phd_bonus", Delta: 0.10})
	}
	if pc.PublicationsCount > 0 {
		factors = append(factors, statsdb.OddsFactor{
			LabelKey: "modern.odds.publications",
			Delta:    clampFloat(float64(pc.PublicationsCount)*0.03, 0, 0.12),
		})
	}
	if uniDelta := modern.UniTierResearchDelta(pc.EarnedDegrees, pc.EnrolledUniTier); uniDelta != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.uni_tier", Delta: uniDelta})
	}
	if pc.ChronicBurnout {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.12})
	}
	if lb := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); lb != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: lb})
	}
	if agg := h.eng.itemAggregateEffects(state, actor.ID); agg.ResearchOddsBonus > 0 || agg.HasMakerGear {
		bonus := agg.ResearchOddsBonus
		key := "modern.odds.cred_match"
		if agg.HasMakerGear {
			bonus += 0.05
			if agg.ResearchOddsBonus <= 0 {
				key = "modern.odds.pro_gear"
			}
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: key, Delta: bonus})
	}
	var advisorRelID kernel.RelationID
	if advisorRel != nil {
		advisorRelID = advisorRel.ID
		priorCo := 0
		if advisorRel.Meta != nil {
			priorCo = int(advisorRel.Meta[modern.MetaCoauthorCount])
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: 0.12 * modern.CoauthorTaper(priorCo)})
	}
	odds := statsdb.ComputeOdds(0.52, factors)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	stressBefore := actor.BaseStats["core:stat:stress"]
	deltas := []PlanDelta{{
		Label:  kernel.NewTextRef("modern.delta.stress", nil),
		Before: fmt.Sprintf("%.0f", stressBefore),
		After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+6, 0, 100)),
		Delta:  "+6",
	}}
	if feeLocal > 0 {
		balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-feeLocal, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
		})
	}

	return ActionPlan{
		CommandType:      CmdPublishPaper,
		GuaranteedDeltas: deltas,
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.publication", nil),
			Before: fmt.Sprintf("%d", pc.PublicationsCount),
			After:  fmt.Sprintf("%d (+5 Rep, +3 Edu)", pc.PublicationsCount+1),
			Delta:  "+1 paper",
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.publication", nil),
			Before: fmt.Sprintf("%d", pc.PublicationsCount),
			After:  fmt.Sprintf("%d (+1 Edu)", pc.PublicationsCount),
			Delta:  "Rejected (12m cooldown)",
		}},
		InternalData: publishPaperPlan{
			ActorID:      actor.ID,
			HHPoolID:     cc.HouseholdPoolID,
			AdvisorRelID: advisorRelID,
			Currency:     cc.Currency,
			FeeLocal:     feeLocal,
			DepthUSD:     city.MonthlyDepthUSD,
			FinalOdds:    odds.FinalOdds,
			Topic:        p.Topic,
			Field: func() string {
				if pc.EnrolledMajor != "" {
					return pc.EnrolledMajor
				}
				if len(pc.EarnedDegrees) > 0 {
					return pc.EarnedDegrees[len(pc.EarnedDegrees)-1].MajorID
				}
				return "natural_sciences"
			}(),
		},
	}, nil
}

func (h *publishPaperHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(publishPaperPlan)
	if !ok {
		return fmt.Errorf("%w: invalid publish_paper plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	if p.FeeLocal > 0 && p.HHPoolID != 0 {
		depth := p.DepthUSD
		if depth <= 0 {
			depth = 1_000_000_000
		}
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.Currency, p.FeeLocal, depth, "research:publish_fee"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+6, 0, 100)

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.LastPublishTick = ws.Clock.Tick

	if ws.RNG.Float64() < p.FinalOdds {
		pc.PublicationsCount++
		// v2.17.0 G2: Persist named ResearchRecord with JournalTier (1-3), Citations & HIndex.
		topic := p.Topic
		if topic == "" {
			topic = modern.DefaultResearchTopicForFaculty(p.Field)
		}
		jTier := modern.JournalTierForRoll(
			actor.BaseStats["core:stat:education"],
			pc.Innate.Normalized().Intellect,
			p.AdvisorRelID != 0,
			ws.RNG.Float64(),
		)
		pc.ResearchRecords = append(pc.ResearchRecords, modern.ResearchRecord{
			ID:            fmt.Sprintf("paper_%d_%d", ws.Clock.Tick, pc.PublicationsCount),
			Title:         topic,
			Field:         p.Field,
			JournalTier:   jTier,
			PublishedTick: ws.Clock.Tick,
			Citations:     1,
		})
		pc.HIndex = modern.ComputeHIndex(pc.ResearchRecords)
		if p.AdvisorRelID != 0 {
			if aRel := ws.Graph.Get(p.AdvisorRelID); aRel != nil {
				if aRel.Meta == nil {
					aRel.Meta = make(map[string]float64)
				}
				aRel.Meta[modern.MetaCoauthorCount]++
			}
		}
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+5, -100, 100)
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+3, 0, 100)
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.paper_published", map[string]kernel.ParamValue{
			"Count": kernel.IntParam(int64(pc.PublicationsCount)),
		}), nil)
		return nil
	}

	actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+1, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.paper_rejected", nil), nil)
	return nil
}

// --- 2. FilePatent ---

type FilePatentPayload struct {
	SectorID string `json:"sector_id,omitempty"`
}

type filePatentPlan struct {
	ActorID        kernel.EntityID
	TreasuryID     kernel.EntityID
	HHPoolID       kernel.EntityID
	Currency       kernel.ResourceID
	SectorID       string
	TechWaveID     string
	FeeLocal       kernel.Amount
	MonthlyRoyalty kernel.Amount
	LabAdvisorID   kernel.EntityID
	DepthUSD       kernel.Amount
	FinalOdds      float64
}

type filePatentHandler struct{ eng *Engine }

func (h *filePatentHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p FilePatentPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, city, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: available from age 18", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot file patents while incarcerated", ErrInvalidCommand)
	}

	car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer)
	stemTracks := []string{"tech", "energy", "defense", "medicine", "science"}
	hasSeniorSTEM := hasCar && car.EmployerID != 0 && car.Rung >= 3 && (slices.Contains(stemTracks, car.TrackID) || slices.Contains(stemTracks, car.SectorID))
	if !hasSeniorSTEM {
		for _, hist := range pc.CareerHistory {
			if hist.PeakRung >= 3 && (slices.Contains(stemTracks, hist.TrackID) || slices.Contains(stemTracks, hist.SectorID)) {
				hasSeniorSTEM = true
				break
			}
		}
	}
	activeTags := h.eng.actorActiveCredTags(state, actor, cc.ISO3)
	hasMeister := modern.HasMeisterParity(pc.EarnedDegrees, activeTags, cc.ISO3)
	hasPhD := modern.SatisfiesDegree(pc.EarnedDegrees, pc.Degrees, modern.DegreePhD, "", cc.ISO3, hasMeister)
	if pc.PublicationsCount < 1 && !hasSeniorSTEM && !hasPhD {
		return ActionPlan{}, fmt.Errorf("%w: patent filing requires at least 1 publication, a PhD, or a Rung 3+ STEM/engineering/medical role", ErrInvalidCommand)
	}
	if (pc.LastPatentTick > 0 || len(pc.Patents) > 0) && state.Clock.Tick < pc.LastPatentTick+patentCooldownTicks {
		rem := int(pc.LastPatentTick + patentCooldownTicks - state.Clock.Tick)
		return ActionPlan{}, &ActionBlockedError{
			Status:         wire.ActionStatusCooldown,
			CooldownMonths: rem,
			Detail:         fmt.Sprintf("patent filing cooldown active (%d months left)", rem),
		}
	}

	sectorID := p.SectorID
	if sectorID == "" {
		sectorID = defaultPatentSector(pc, car, func(id string) bool {
			_, ok := h.eng.Bundle.Sectors[id]
			return ok
		})
	}
	if _, ok := h.eng.Bundle.Sectors[sectorID]; !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown sector %q", ErrInvalidCommand, sectorID)
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	feeLocal, _ := kernel.MulDiv(scaledWage, 50, 100)
	var labAdvisorID kernel.EntityID
	for _, pe := range state.Graph.Outgoing(actor.ID, kernel.RelProfessor) {
		if other := state.Entities.Get(pe.OtherEnd(actor.ID)); other != nil && other.Alive && pe.Strength >= 65 && modern.HasRelationTag(pe, "role:lab_pi") {
			labAdvisorID = other.ID
			feeLocal, _ = kernel.MulDiv(feeLocal, 75, 100)
			break
		}
	}
	if feeLocal < 50_000 {
		feeLocal = 50_000
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, cc.Currency, feeLocal) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: feeLocal,
			RequiredCcy:   cc.Currency,
			Detail:        "insufficient funds for patent filing fee",
		}
	}

	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	n := pc.Innate.Normalized()
	waveID, wavePhase, waveOdds, waveRoyaltyMult := findAlignedTechWave(state, h.eng.Components, sectorID)

	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-60)*0.008, -0.15, 0.20)},
		{LabelKey: "modern.odds.intellect", Delta: clampFloat(float64(n.Intellect-10)*0.015, -0.08, 0.14)},
	}
	if pc.PublicationsCount > 0 {
		factors = append(factors, statsdb.OddsFactor{
			LabelKey: "modern.odds.publications",
			Delta:    clampFloat(float64(pc.PublicationsCount)*0.04, 0, 0.16),
		})
	}
	if hasPhD {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.phd_bonus", Delta: 0.08})
	}
	if waveOdds > 0 {
		waveKey := "modern.odds.tech_wave_mature"
		switch wavePhase {
		case modern.WavePhaseBoom:
			waveKey = "modern.odds.tech_wave_boom"
		case modern.WavePhaseEmerging:
			waveKey = "modern.odds.tech_wave_emerging"
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: waveKey, Delta: waveOdds})
	}
	if pc.ChronicBurnout {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.10})
	}
	if lb := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); lb != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: lb})
	}
	if agg := h.eng.itemAggregateEffects(state, actor.ID); agg.ResearchOddsBonus > 0 || agg.HasMakerGear {
		bonus := agg.ResearchOddsBonus
		key := "modern.odds.cred_match"
		if agg.HasMakerGear {
			bonus += 0.05
			if agg.ResearchOddsBonus <= 0 {
				key = "modern.odds.pro_gear"
			}
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: key, Delta: bonus})
	}
	odds := statsdb.ComputeOdds(0.48, factors)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	royaltyMult := 0.35 * waveRoyaltyMult * (1.0 + math.Min(edu/200.0, 0.50))
	monthlyRoyalty, _ := kernel.MulDiv(scaledWage, int64(math.Round(royaltyMult*10_000)), 10_000)
	if monthlyRoyalty < 5_000 {
		monthlyRoyalty = 5_000
	}

	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdFilePatent,
		GuaranteedDeltas: []PlanDelta{
			{
				Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
				Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
				After:  h.eng.FormatDisplayMoney(balBefore-feeLocal, cc.Currency),
				Delta:  "-" + h.eng.FormatDisplayMoney(feeLocal, cc.Currency),
			},
			{
				Label:  kernel.NewTextRef("modern.delta.stress", nil),
				Before: fmt.Sprintf("%.0f", stressBefore),
				After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+5, 0, 100)),
				Delta:  "+5",
			},
		},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.ip_royalty", nil),
			Before: fmt.Sprintf("%d", len(pc.Patents)),
			After:  fmt.Sprintf("%s/mo (5-10y · +8 Rep)", h.eng.FormatDisplayMoney(monthlyRoyalty, cc.Currency)),
			Delta:  "+1 patent",
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.patent", nil),
			Before: fmt.Sprintf("%d", len(pc.Patents)),
			After:  fmt.Sprintf("%d (+1 Edu)", len(pc.Patents)),
			Delta:  "Rejected (24m cooldown)",
		}},
		InternalData: filePatentPlan{
			ActorID:        actor.ID,
			TreasuryID:     cc.TreasuryID,
			HHPoolID:       cc.HouseholdPoolID,
			Currency:       cc.Currency,
			SectorID:       sectorID,
			TechWaveID:     waveID,
			FeeLocal:       feeLocal,
			MonthlyRoyalty: monthlyRoyalty,
			LabAdvisorID:   labAdvisorID,
			DepthUSD:       city.MonthlyDepthUSD,
			FinalOdds:      odds.FinalOdds,
		},
	}, nil
}

func (h *filePatentHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(filePatentPlan)
	if !ok {
		return fmt.Errorf("%w: invalid file_patent plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if p.FeeLocal > 0 && p.TreasuryID != 0 {
		if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.TreasuryID, p.Currency, p.Currency, p.FeeLocal, depth, "ip:patent_fee"); err != nil {
			return err
		}
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+5, 0, 100)

	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	pc.LastPatentTick = ws.Clock.Tick

	if ws.RNG.Float64() < p.FinalOdds {
		termMonths := 60 + ws.RNG.IntN(61) // 60..120 months (5..10 years)
		titleKey := patentTitleKeyForSector(p.SectorID)
		var contractID kernel.ContractID
		if p.HHPoolID != 0 && p.MonthlyRoyalty > 0 {
			c := ws.Contracts.Add(kernel.Contract{
				Kind:      "ip_royalty",
				Direction: kernel.DirectionInflow,
				Priority:  kernel.PriorityEssential,
				Payer:     p.HHPoolID,
				Payee:     p.ActorID,
				Resource:  p.Currency,
				Amount:    p.MonthlyRoyalty,
				Source:    kernel.NewTextRef("modern.delta.ip_royalty", nil),
				CreatedAt: ws.Clock.Tick,
				ExpiresAt: ws.Clock.Tick + kernel.Tick(termMonths),
				Active:    true,
			})
			contractID = c.ID
		}
		patentID := fmt.Sprintf("pat_%d_%d", p.ActorID, len(pc.Patents)+1)
		pc.Patents = append(pc.Patents, modern.PatentRecord{
			ID:                patentID,
			TitleKey:          titleKey,
			SectorID:          p.SectorID,
			TechWaveID:        p.TechWaveID,
			FiledTick:         ws.Clock.Tick,
			RoyaltyContractID: contractID,
			SpinoutLaunched:   false,
			LabAdvisorID:      p.LabAdvisorID,
		})
		actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+8, -100, 100)
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+2, 0, 100)
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
		ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.patent_granted", map[string]kernel.ParamValue{
			"Patent":  kernel.RefParam(kernel.NewTextRef(titleKey, nil)),
			"Royalty": kernel.MoneyValParam(p.MonthlyRoyalty, p.Currency),
			"Years":   kernel.IntParam(int64(termMonths / 12)),
		}), nil)
		return nil
	}

	actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+1, 0, 100)
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.patent_rejected", nil), nil)
	return nil
}

// --- 3. SpinoutDeepTech ---

type SpinoutDeepTechPayload struct {
	PatentID    string          `json:"patent_id,omitempty"`
	CityID      kernel.EntityID `json:"city_id,omitempty"`
	SeedCapital kernel.Amount   `json:"seed_capital,omitempty"`
	HireManager bool            `json:"hire_manager,omitempty"`
}

type spinoutDeepTechPlan struct {
	ActorID           kernel.EntityID
	CityID            kernel.EntityID
	HHPoolID          kernel.EntityID
	PatentID          string
	TitleKey          string
	SectorID          string
	SectorKey         string
	Currency          kernel.ResourceID
	ResCcy            kernel.ResourceID
	SeedCapital       kernel.Amount
	InvestorID        kernel.EntityID
	InvestorEquityBps int64
	InvestorCheck     kernel.Amount
	SunkLoss          kernel.Amount
	DepthUSD          kernel.Amount
	HireManager       bool
	FinalOdds         float64
}

type spinoutDeepTechHandler struct{ eng *Engine }

func (h *spinoutDeepTechHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SpinoutDeepTechPayload
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &p); err != nil {
			return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
		}
	}
	actor, pc, _, resCC, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, fmt.Errorf("%w: available from age 18", ErrInvalidCommand)
	}
	if pc.LegalStatus == modern.LegalStatusIncarcerated {
		return ActionPlan{}, fmt.Errorf("%w: cannot launch deep-tech spinout while incarcerated", ErrInvalidCommand)
	}

	var chosen *modern.PatentRecord
	for i := range pc.Patents {
		if p.PatentID != "" {
			if pc.Patents[i].ID == p.PatentID {
				chosen = &pc.Patents[i]
				break
			}
		} else if !pc.Patents[i].SpinoutLaunched {
			chosen = &pc.Patents[i]
			break
		}
	}
	if chosen == nil {
		return ActionPlan{}, fmt.Errorf("%w: no eligible granted patent available for deep-tech spinout", ErrInvalidCommand)
	}
	if chosen.SpinoutLaunched {
		return ActionPlan{}, fmt.Errorf("%w: patent %q has already launched a spinout", ErrInvalidCommand, chosen.ID)
	}

	sec, ok := h.eng.Bundle.Sectors[chosen.SectorID]
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: unknown sector %q", ErrInvalidCommand, chosen.SectorID)
	}
	if capErr := h.eng.checkActiveBusinessCap(state, actor.ID, pc, p.HireManager); capErr != nil {
		return ActionPlan{}, capErr
	}

	cityID := p.CityID
	if cityID == 0 {
		cityID = pc.ResidenceCityID
	}
	cityEnt := state.Entities.Get(cityID)
	city, ok, _ := kernel.GetComponent[modern.CityComponent](cityEnt, h.eng.Components, modern.CompCity)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid city %d", ErrInvalidCommand, cityID)
	}
	cEnt := state.Entities.Get(city.CountryID)
	cc, ok, _ := kernel.GetComponent[modern.CountryComponent](cEnt, h.eng.Components, modern.CompCountry)
	if !ok {
		return ActionPlan{}, fmt.Errorf("%w: invalid country", ErrInvalidCommand)
	}

	scaledWage := modern.ScaledNominalAmount(city.MedianFormalWage, cc.CPIIndex, state.RedenomFactor[cc.Currency])
	stdMinSeed, _ := kernel.MulDiv(scaledWage, 2, 1)
	minSeed, _ := kernel.MulDiv(stdMinSeed, 65, 100) // 0.65x discounted deep-tech seed floor
	if minSeed < 10_000 {
		minSeed = 10_000
	}
	seedCap := p.SeedCapital
	if seedCap <= 0 {
		seedCap = minSeed
	}
	if seedCap < minSeed {
		return ActionPlan{}, fmt.Errorf("%w: spinout seed capital must be at least %s", ErrInvalidCommand, h.eng.FormatDisplayMoney(minSeed, cc.Currency))
	}
	if !canAffordWithAutoFX(state, actor.ID, cc.Currency, resCC.Currency, seedCap) {
		return ActionPlan{}, &ActionBlockedError{
			Status:        wire.ActionStatusNeedCash,
			RequiredMinor: seedCap,
			RequiredCcy:   cc.Currency,
			Detail:        fmt.Sprintf("insufficient funds for business seed capital (%s required)", h.eng.FormatDisplayMoney(seedCap, cc.Currency)),
		}
	}
	sunkLoss, _ := kernel.MulDiv(seedCap, 35, 100)
	if sunkLoss < 100 {
		sunkLoss = 100
	}

	edu := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:education", actor.BaseStats["core:stat:education"], 0, 100, true)
	rep := state.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, "core:stat:reputation", actor.BaseStats["core:stat:reputation"], -100, 100, true)
	unemp := cEnt.BaseStats["modern:stat:unemployment"]
	baseRate := clampFloat(0.78-sec.Volatility*2.0, 0.55, 0.76)
	factors := []statsdb.OddsFactor{
		{LabelKey: "modern.odds.deep_tech_patent", Delta: 0.12},
		{LabelKey: "modern.odds.education", Delta: clampFloat((edu-45)*0.003, -0.15, 0.15)},
		{LabelKey: "modern.odds.reputation", Delta: clampFloat(rep*0.002, -0.10, 0.12)},
		{LabelKey: "modern.odds.macro_unemp", Delta: clampFloat((0.06-unemp)*0.8, -0.12, 0.08)},
	}
	if hasEarnedFaculty(pc.EarnedDegrees, "business_management") {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.business_faculty", Delta: 0.10})
	}
	if uniDelta := modern.UniTierResearchDelta(pc.EarnedDegrees, pc.EnrolledUniTier); uniDelta != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.uni_tier", Delta: uniDelta})
	}
	if seedCap >= minSeed*2 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.seed_cushion", Delta: 0.05})
	}
	if pc.ChronicBurnout {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.burnout", Delta: -0.15})
	}
	if chaBias := modern.CharismaOddsBias(pc.Innate, pc.CongenitalTraits) * 0.5; math.Abs(chaBias) >= 0.005 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.charisma", Delta: chaBias})
	}
	if luckBias := modern.LuckOddsBias(pc.Innate, pc.CongenitalTraits); luckBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.luck", Delta: luckBias})
	}
	if earnedBias := modern.EarnedTraitOddsBias(pc.EarnedTraits, "business"); earnedBias != 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.earned_traits", Delta: earnedBias})
	}
	if aggSpin := h.eng.itemAggregateEffects(state, actor.ID); aggSpin.HasMakerGear {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.pro_gear", Delta: 0.05})
	}
	var invID kernel.EntityID
	var invEqBps int64
	var invCheck kernel.Amount
	socSpin, _, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, h.eng.Components, modern.CompSocial)
	if off := socSpin.ActiveInvestorOffer; off != nil && off.ExpiresAt > state.Clock.Tick {
		invID = off.InvestorID
		invEqBps = off.EquityBps
		if chk, cErr := kernel.MulDiv(seedCap, int64(math.Round(off.MatchMult*100)), 100); cErr == nil && chk > 0 {
			if off.MaxCheckLocal > 0 && chk > off.MaxCheckLocal {
				chk = off.MaxCheckLocal
			}
			invCheck = chk
		}
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(off.LaunchLogDelta*0.25, 0.04, 0.15)})
	} else if bizNet := modern.ComputeDomainNetworkScore(state, actor.ID, "business", chosen.SectorID, cityID); bizNet > 0 {
		factors = append(factors, statsdb.OddsFactor{LabelKey: "modern.odds.network", Delta: clampFloat(bizNet*0.08, 0, 0.08)})
	}
	odds := statsdb.ComputeOdds(baseRate, factors)
	odds.FinalOdds = clampFloat(odds.FinalOdds, 0.30, 0.95)
	dtoFactors := make([]wire.OddsFactorDTO, 0, len(odds.Factors))
	for _, f := range odds.Factors {
		dtoFactors = append(dtoFactors, wire.OddsFactorDTO{
			Source: wire.LocalizedText{Key: f.LabelKey, Text: h.eng.RenderTextRef("en", kernel.NewTextRef(f.LabelKey, nil))},
			Delta:  f.Delta,
		})
	}

	balBefore := state.Ledger.Balance(actor.ID, cc.Currency)
	secName := h.eng.RenderTextRef("en", kernel.NewTextRef(sec.NameKey, nil))
	stressBefore := actor.BaseStats["core:stat:stress"]
	return ActionPlan{
		CommandType: CmdSpinoutDeepTech,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.stress", nil),
			Before: fmt.Sprintf("%.0f", stressBefore),
			After:  fmt.Sprintf("%.0f", clampFloat(stressBefore+3, 0, 100)),
			Delta:  "+3",
		}},
		Odds: &wire.OddsBreakdownDTO{
			BaseRate:      odds.BaseRate,
			Factors:       dtoFactors,
			FinalOdds:     odds.FinalOdds,
			Deterministic: false,
		},
		OnSuccess: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.spinout", nil),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  fmt.Sprintf("%s 1.35x (%s left)", secName, h.eng.FormatDisplayMoney(balBefore-seedCap, cc.Currency)),
			Delta:  "-" + h.eng.FormatDisplayMoney(seedCap, cc.Currency),
		}},
		OnFailure: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.cash", map[string]kernel.ParamValue{"Currency": kernel.StrParam(string(cc.Currency))}),
			Before: h.eng.FormatDisplayMoney(balBefore, cc.Currency),
			After:  h.eng.FormatDisplayMoney(balBefore-sunkLoss, cc.Currency),
			Delta:  "-" + h.eng.FormatDisplayMoney(sunkLoss, cc.Currency) + " (+4 Education)",
		}},
		InternalData: spinoutDeepTechPlan{
			ActorID:           actor.ID,
			CityID:            cityID,
			HHPoolID:          cc.HouseholdPoolID,
			PatentID:          chosen.ID,
			TitleKey:          chosen.TitleKey,
			SectorID:          chosen.SectorID,
			SectorKey:         sec.NameKey,
			Currency:          cc.Currency,
			ResCcy:            resCC.Currency,
			SeedCapital:       seedCap,
			InvestorID:        invID,
			InvestorEquityBps: invEqBps,
			InvestorCheck:     invCheck,
			SunkLoss:          sunkLoss,
			DepthUSD:          city.MonthlyDepthUSD,
			HireManager:       p.HireManager,
			FinalOdds:         odds.FinalOdds,
		},
	}, nil
}

func (h *spinoutDeepTechHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(spinoutDeepTechPlan)
	if !ok {
		return fmt.Errorf("%w: invalid spinout_deep_tech plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: active character not alive", ErrInvalidCommand)
	}
	actor.BaseStats["core:stat:stress"] = clampFloat(actor.BaseStats["core:stat:stress"]+3, 0, 100)

	depth := p.DepthUSD
	if depth <= 0 {
		depth = 1_000_000_000
	}
	if ws.RNG.Float64() >= p.FinalOdds {
		if p.HHPoolID != 0 && p.SunkLoss > 0 {
			_ = ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, p.HHPoolID, p.Currency, p.ResCcy, p.SunkLoss, depth, "business:spinout_failed")
		}
		actor.BaseStats["core:stat:education"] = clampFloat(actor.BaseStats["core:stat:education"]+4, 0, 100)
		ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.business_failed", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}), nil)
		return nil
	}

	bizEnt := ws.Entities.Add(kernel.Entity{
		Kind:  kernel.KindBusiness,
		DefID: fmt.Sprintf("modern:business:%s", p.SectorID),
		NameRef: kernel.NewTextRef("modern.business.name", map[string]kernel.ParamValue{
			"Sector": kernel.RefParam(kernel.NewTextRef(p.SectorKey, nil)),
			"City":   kernel.EntityParam(p.CityID),
		}),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	if err := ws.Ledger.PayWithAutoFX(ws.Clock.Tick, p.ActorID, bizEnt.ID, p.Currency, p.ResCcy, p.SeedCapital, depth, "business:spinout_seed"); err != nil {
		bizEnt.Alive = false
		return err
	}
	var lockUntil kernel.Tick
	if p.InvestorID != 0 {
		lockUntil = ws.Clock.Tick + 18
		if p.InvestorCheck > 0 && h.eng.CapPoolID != 0 {
			_ = ws.Ledger.Transfer(ws.Clock.Tick, h.eng.CapPoolID, bizEnt.ID, p.Currency, p.InvestorCheck, "business:investor_seed", true)
		}
	}
	fcSpin := modern.FirmComponent{
		CityID:            p.CityID,
		SectorID:          p.SectorID,
		Currency:          p.Currency,
		Headcount:         4,
		PlayerOwned:       true,
		HasGM:             p.HireManager,
		SeedCapital:       p.SeedCapital,
		Productivity:      1.35,
		MarketShare:       0.07,
		InvestorID:        p.InvestorID,
		InvestorEquityBps: p.InvestorEquityBps,
		InvestorPrincipal: p.InvestorCheck,
		InvestorLockUntil: lockUntil,
	}
	modern.NormalizeCapTable(&fcSpin, p.ActorID)
	if p.InvestorID != 0 {
		fcSpin.FundingStage = modern.FundingStageSeed
		fcSpin.LastRoundTick = ws.Clock.Tick
	}
	if err := kernel.SetComponent(bizEnt, ctx.Components, modern.CompFirm, fcSpin); err != nil {
		return err
	}
	if p.InvestorID != 0 {
		if socSpin, hasSoc, _ := kernel.GetComponent[modern.SocialProfileComponent](actor, ctx.Components, modern.CompSocial); hasSoc {
			socSpin.ActiveInvestorOffer = nil
			_ = kernel.SetComponent(actor, ctx.Components, modern.CompSocial, socSpin)
		}
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: bizEnt.ID, Kind: kernel.RelOwns, CreatedAt: ws.Clock.Tick})
	ws.Graph.Add(kernel.Relation{From: bizEnt.ID, To: p.CityID, Kind: kernel.RelLocatedIn, CreatedAt: ws.Clock.Tick})

	actor.BaseStats["core:stat:reputation"] = clampFloat(actor.BaseStats["core:stat:reputation"]+6, -100, 100)
	if pc, hasPC, _ := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson); hasPC {
		for i := range pc.Patents {
			if pc.Patents[i].ID == p.PatentID {
				pc.Patents[i].SpinoutLaunched = true
				break
			}
		}
		car, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, ctx.Components, modern.CompCareer)
		if !hasCar || car.EmployerID == 0 {
			pc.JobSearchActive = false
			pc.JobSearchMonthsActive = 0
			pc.NotSeekingJob = true
		}
		if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
			return err
		}
	}
	ctx.RecordChronicle("business", kernel.NewTextRef("modern.chron.spinout_launched", map[string]kernel.ParamValue{
		"Patent": kernel.RefParam(kernel.NewTextRef(p.TitleKey, nil)),
		"City":   kernel.EntityParam(p.CityID),
	}), nil)
	return nil
}

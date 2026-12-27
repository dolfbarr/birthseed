package sim

import (
	"context"
	"strings"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// TimelinePreviewMeta carries rich character/world preview metadata for Save/Load browsing (UP-59).
type TimelinePreviewMeta struct {
	CharacterName   string
	AgeYears        int
	Year            int
	Month           int
	City            string
	Country         string
	Role            string
	NetWorthDisplay string
	Generation      int
	SaveKind        string
	UpdatedAt       int64
}

// ExtractActiveTimelinePreview builds a TimelinePreviewMeta directly from a live Engine with zero I/O.
func (e *Engine) ExtractActiveTimelinePreview(lang string, meta TimelineMeta) TimelinePreviewMeta {
	out := TimelinePreviewMeta{
		SaveKind:  classifyTimelineSaveKind(meta),
		UpdatedAt: meta.CreatedAt,
	}
	if e == nil || e.State == nil {
		return out
	}
	ws := e.State
	tpy := ws.Clock.Calendar.TicksPerYear
	if tpy <= 0 {
		tpy = 12
	}
	out.Year = ws.Clock.Year(ws.Clock.Tick)
	out.Month = int(int64(ws.Clock.Tick)%tpy) + 1

	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return out
	}
	out.CharacterName = e.RenderTextRef(lang, actor.NameRef)
	out.NetWorthDisplay = e.FormatDisplayMoneyPreferLocal(e.NetWorthUSD(actor.ID), ws.ReserveCurrency())

	if pc, okP, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); okP {
		out.AgeYears = pc.AgeYears
		out.Generation = modern.EffectiveDynastyGeneration(pc)
		if cEnt := ws.Entities.Get(pc.ResidenceCityID); cEnt != nil {
			out.City = e.RenderTextRef(lang, cEnt.NameRef)
		}
		if ctEnt := ws.Entities.Get(pc.ResidenceCountryID); ctEnt != nil {
			out.Country = e.RenderTextRef(lang, ctEnt.NameRef)
		}
		if !actor.Alive {
			out.Role = e.RenderTextRef(lang, kernel.NewTextRef("modern.preview.role.deceased", nil))
		} else if pc.Retired {
			out.Role = e.RenderTextRef(lang, kernel.NewTextRef("modern.preview.role.retired", nil))
		} else if car, okC, _ := kernel.GetComponent[modern.CareerComponent](actor, e.Components, modern.CompCareer); okC && car.EmployerID != 0 && car.CareerDefID != "" {
			out.Role = e.ResolveCareerRoleLabelForEntity(lang, car.CareerDefID, car.SectorID, actor.ID)
		} else if pc.AgeYears < 18 {
			out.Role = e.RenderTextRef(lang, kernel.NewTextRef("modern.preview.role.youth", nil))
		} else if pc.EnrolledDegree != "" || len(pc.EnrolledDegrees) > 0 {
			out.Role = e.RenderTextRef(lang, kernel.NewTextRef("modern.preview.role.student", nil))
		}
	}
	return out
}

// ExtractStoredTimelinePreview decodes the nearest persisted keyframe for timeline meta without
// mutating the active engine, returning rich save-browser preview metadata immediately on boot (UP-59).
func (e *Engine) ExtractStoredTimelinePreview(ctx context.Context, archive *TimelineArchive, lang string, meta TimelineMeta) TimelinePreviewMeta {
	out := TimelinePreviewMeta{
		SaveKind:  classifyTimelineSaveKind(meta),
		UpdatedAt: meta.CreatedAt,
	}
	if e == nil || archive == nil || archive.store == nil {
		return out
	}
	raw, _, _, err := archive.store.LoadNearestKeyframe(ctx, meta.ID, meta.HeadTick)
	if err != nil || len(raw) == 0 {
		return out
	}
	ws, _, err := kernel.DecodeSnapshot(raw, e.Components)
	if err != nil || ws == nil {
		return out
	}
	// Construct a lightweight read-only view engine sharing immutable Bundle/Components.
	tmp := &Engine{
		State:             ws,
		Bundle:            e.Bundle,
		Components:        e.Components,
		displayCurrency:   e.displayCurrency,
		displayPriceBasis: e.displayPriceBasis,
		measurementUnits:  e.measurementUnits,
		contentFilter:     e.contentFilter,
	}
	return tmp.ExtractActiveTimelinePreview(lang, meta)
}

func classifyTimelineSaveKind(meta TimelineMeta) string {
	if meta.IsIronman {
		return "ironman"
	}
	if strings.TrimSpace(meta.ScenarioID) != "" {
		return "scenario"
	}
	low := strings.ToLower(strings.TrimSpace(meta.Name))
	if strings.Contains(low, "quick") {
		return "quicksave"
	}
	if strings.Contains(low, "auto") || meta.ID == "main" {
		return "autosave"
	}
	return "manual"
}

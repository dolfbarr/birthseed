package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"worldline/internal/domain/modern"
	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

const (
	// CmdRetire voluntarily retires an active character aged 55+, unlocking Life Review export.
	CmdRetire = "retire"

	minRetirementAge = 55
)

// ErrLifeReviewNotEligible is returned when ExportLifeReviewMarkdown is requested while alive and not retired.
var ErrLifeReviewNotEligible = errors.New("sim: life review export requires death or retirement (age >= 55)")

type retirePlan struct {
	ActorID kernel.EntityID
	Age     int
}

type retireHandler struct {
	eng *Engine
}

func (h *retireHandler) Plan(state *kernel.WorldState, _ json.RawMessage) (ActionPlan, error) {
	actor, pc, _, _, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.Retired {
		return ActionPlan{}, fmt.Errorf("%w: character is already retired", ErrInvalidCommand)
	}
	if pc.AgeYears < minRetirementAge {
		return ActionPlan{}, fmt.Errorf("%w: voluntary retirement requires age >= %d (current %d)", ErrInvalidCommand, minRetirementAge, pc.AgeYears)
	}

	deltas := []PlanDelta{
		{
			Label:  kernel.NewTextRef("modern.delta.status", nil),
			Before: "Active",
			After:  "Retired",
			Delta:  "Life Review Unlocked",
		},
	}
	if cc, ok, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); ok && cc.EmployerID != 0 {
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.bandwidth", nil),
			Before: fmt.Sprintf("%d/%d", pc.BandwidthUsed, pc.BandwidthCap),
			After:  fmt.Sprintf("%d/%d", maxIntSim(pc.BandwidthUsed-cc.BandwidthCost, 0), pc.BandwidthCap),
			Delta:  fmt.Sprintf("-%d", cc.BandwidthCost),
		})
	}
	return ActionPlan{
		CommandType:      CmdRetire,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{Deterministic: true, BaseRate: 1, FinalOdds: 1},
		InternalData:     retirePlan{ActorID: actor.ID, Age: pc.AgeYears},
	}, nil
}

func (h *retireHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(retirePlan)
	if !ok {
		return fmt.Errorf("%w: invalid retire plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor not alive", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return fmt.Errorf("%w: missing person component", ErrInvalidCommand)
	}
	if pc.Retired {
		return fmt.Errorf("%w: already retired", ErrInvalidCommand)
	}
	if pc.AgeYears < minRetirementAge {
		return fmt.Errorf("%w: retirement requires age >= %d", ErrInvalidCommand, minRetirementAge)
	}

	if cc, hasCar, _ := kernel.GetComponent[modern.CareerComponent](actor, h.eng.Components, modern.CompCareer); hasCar && cc.EmployerID != 0 {
		pc.CareerHistory = modern.RecordCareerHistoryTick(pc.CareerHistory, cc, ws.Clock.Tick, 0)
		for _, rid := range ws.Graph.FindBetween(actor.ID, cc.EmployerID, kernel.RelEmployedBy) {
			ws.Graph.Remove(rid)
		}
		pc.BandwidthUsed = maxIntSim(pc.BandwidthUsed-cc.BandwidthCost, 0)
		_ = kernel.SetComponent(actor, h.eng.Components, modern.CompCareer, modern.CareerComponent{})
	}
	pc.Retired = true
	if err := kernel.SetComponent(actor, h.eng.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("career", kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
		"Age": kernel.IntParam(int64(pc.AgeYears)),
	}), nil)
	return nil
}

// CanExportLifeReview reports whether the active character has reached Death or voluntary Retirement.
func (e *Engine) CanExportLifeReview() bool {
	ws := e.State
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return false
	}
	if !actor.Alive {
		return true
	}
	pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)
	return ok && pc.Retired
}

// ExportLifeReviewMarkdown exports a bilingual Markdown Life Review dossier strictly when the active
// character is deceased or voluntarily retired (age >= 55).
func (e *Engine) ExportLifeReviewMarkdown(lang string) (string, error) {
	if !e.CanExportLifeReview() {
		return "", ErrLifeReviewNotEligible
	}
	return e.ExportDossierMarkdown(lang)
}

// ExportDossierMarkdown renders a complete deterministic Markdown dossier for the active character
// (status-tagged Deceased, Retired, or Active) localized in lang ("en" or "ru").
func (e *Engine) ExportDossierMarkdown(lang string) (string, error) {
	ws := e.State
	if ws.ActiveActorID == 0 {
		return "", fmt.Errorf("%w: no active character", ErrInvalidCommand)
	}
	actor := ws.Entities.Get(ws.ActiveActorID)
	if actor == nil {
		return "", fmt.Errorf("%w: active character missing", ErrInvalidCommand)
	}
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"

	hud := e.QueryHUD(lang, "")
	ch := e.QueryCharacter(lang)
	bizList := e.QueryBusinesses(lang)
	soc := e.QuerySocial(lang)
	mkts := e.QueryMarkets(lang, 0, 100)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson)

	status := "Active"
	if !actor.Alive {
		status = "Deceased"
	} else if pc.Retired {
		status = "Retired"
	}
	if ru {
		switch status {
		case "Deceased":
			status = "Умер"
		case "Retired":
			status = "На пенсии"
		default:
			status = "Активен"
		}
	}

	deathCauseText := ""
	if !actor.Alive {
		causeKey := pc.DeathCauseKey
		if causeKey == "" {
			causeKey = "unknown"
		}
		deathCauseText = e.RenderTextRef(lang, kernel.NewTextRef("modern.death_cause."+causeKey, nil))
	}

	var b strings.Builder
	actorName := e.RenderTextRef(lang, actor.NameRef)
	if ru {
		fmt.Fprintf(&b, "# Worldline — Итоги жизни (%s)\n\n", actorName)
		fmt.Fprintf(&b, "- **Статус:** %s\n", status)
		if deathCauseText != "" {
			fmt.Fprintf(&b, "- **Причина смерти:** %s\n", deathCauseText)
		}
		fmt.Fprintf(&b, "- **Дата и тик:** %s (тик %d)\n", hud.Date, hud.Tick)
		fmt.Fprintf(&b, "- **Возраст:** %d\n", hud.AgeYears)
		fmt.Fprintf(&b, "- **Город и страна:** %s (%s)\n", hud.CityName, hud.CountryISO3)
		fmt.Fprintf(&b, "- **Налоговое резидентство:** %s (%d мес.)\n", ch.TaxResidencyCountry, ch.ResidencyMonths)
		fmt.Fprintf(&b, "- **Режим старта:** %s\n", pc.Mode)
		fmt.Fprintf(&b, "- **Чистый капитал (USD):** %s\n", FormatCompactMoney(hud.NetWorthUSD, "$"))
		fmt.Fprintf(&b, "- **Наличные (локальные):** %s\n", FormatCompactMoney(hud.CashLocal, hud.CashSymbol))
		fmt.Fprintf(&b, "- **Ежемесячный долг (USD):** %s\n", FormatCompactMoney(hud.MonthlyDebtUSD, "$"))
		fmt.Fprintf(&b, "- **Здоровье / Стресс:** %.0f / %.0f\n", hud.Health, hud.Stress)
		fmt.Fprintf(&b, "- **Образование / Репутация / Кредитный рейтинг:** %.0f / %.0f / %.0f\n\n", ch.Education, ch.Reputation, ch.CreditScore)
	} else {
		fmt.Fprintf(&b, "# Worldline — Life Review (%s)\n\n", actorName)
		fmt.Fprintf(&b, "- **Status:** %s\n", status)
		if deathCauseText != "" {
			fmt.Fprintf(&b, "- **Cause of Death:** %s\n", deathCauseText)
		}
		fmt.Fprintf(&b, "- **Date & Tick:** %s (tick %d)\n", hud.Date, hud.Tick)
		fmt.Fprintf(&b, "- **Age:** %d\n", hud.AgeYears)
		fmt.Fprintf(&b, "- **Location:** %s (%s)\n", hud.CityName, hud.CountryISO3)
		fmt.Fprintf(&b, "- **Tax Residency:** %s (%d months)\n", ch.TaxResidencyCountry, ch.ResidencyMonths)
		fmt.Fprintf(&b, "- **Launch Mode:** %s\n", pc.Mode)
		fmt.Fprintf(&b, "- **Net Worth (USD):** %s\n", FormatCompactMoney(hud.NetWorthUSD, "$"))
		fmt.Fprintf(&b, "- **Liquid Cash:** %s\n", FormatCompactMoney(hud.CashLocal, hud.CashSymbol))
		fmt.Fprintf(&b, "- **Monthly Debt Service (USD):** %s\n", FormatCompactMoney(hud.MonthlyDebtUSD, "$"))
		fmt.Fprintf(&b, "- **Health / Stress:** %.0f / %.0f\n", hud.Health, hud.Stress)
		fmt.Fprintf(&b, "- **Education / Reputation / Credit Score:** %.0f / %.0f / %.0f\n\n", ch.Education, ch.Reputation, ch.CreditScore)
	}

	// Career section.
	if ru {
		b.WriteString("## Карьера и образ жизни\n\n")
		if ch.Employed {
			fmt.Fprintf(&b, "- **Должность:** %s (%s) — %s, %s/мес., стаж %d мес.\n", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		} else if ch.OwnedBusinessCount > 0 {
			ownerTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(ch.OwnedBusinessCount))}))
			fmt.Fprintf(&b, "- **Занятость:** %s\n", ownerTxt)
		} else {
			fmt.Fprintf(&b, "- **Должность:** %s\n", status)
		}
		if len(ch.Resume) > 0 {
			b.WriteString("- **Опыт работы:**\n")
			for _, r := range ch.Resume {
				staleNote := ""
				if r.IsStale {
					staleNote = fmt.Sprintf(" (перерыв %s)", FormatHumanDuration(r.GapMonths, lang))
				}
				fmt.Fprintf(&b, "  - %s — %s (%s)%s\n", r.TrackText, r.PeakRoleName, r.DurationText, staleNote)
			}
		}
		if len(ch.DegreesText) > 0 {
			fmt.Fprintf(&b, "- **Дипломы:** %s\n", strings.Join(ch.DegreesText, ", "))
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipLine := fmt.Sprintf("- **Наука и патенты:** %d публ. · %d пат.", ch.PublicationsCount, ch.PatentsCount)
			if ch.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s/мес. роялти", ch.MonthlyRoyaltyText)
			}
			b.WriteString(ipLine + "\n")
		}
		fmt.Fprintf(&b, "- **Уровень жизни:** %s\n\n", ch.LifestyleText)
	} else {
		b.WriteString("## Career & Lifestyle\n\n")
		if ch.Employed {
			fmt.Fprintf(&b, "- **Role:** %s (%s) at %s — %s/mo (%d mo tenure)\n", ch.RoleName, ch.RemoteTierText, ch.EmployerName, ch.SalaryText, ch.TenureMonths)
		} else if ch.OwnedBusinessCount > 0 {
			ownerTxt := e.RenderTextRef(lang, kernel.NewTextRef("modern.career.business_owner", map[string]kernel.ParamValue{"Count": kernel.IntParam(int64(ch.OwnedBusinessCount))}))
			fmt.Fprintf(&b, "- **Occupation:** %s\n", ownerTxt)
		} else {
			fmt.Fprintf(&b, "- **Role:** %s\n", status)
		}
		if len(ch.Resume) > 0 {
			b.WriteString("- **Resume:**\n")
			for _, r := range ch.Resume {
				staleNote := ""
				if r.IsStale {
					staleNote = fmt.Sprintf(" (gap %s)", FormatHumanDuration(r.GapMonths, lang))
				}
				fmt.Fprintf(&b, "  - %s — %s (%s)%s\n", r.TrackText, r.PeakRoleName, r.DurationText, staleNote)
			}
		}
		if len(ch.DegreesText) > 0 {
			fmt.Fprintf(&b, "- **Degrees:** %s\n", strings.Join(ch.DegreesText, ", "))
		}
		if ch.PublicationsCount > 0 || ch.PatentsCount > 0 {
			ipLine := fmt.Sprintf("- **Research & IP:** %d publications · %d patents", ch.PublicationsCount, ch.PatentsCount)
			if ch.MonthlyRoyaltyText != "" {
				ipLine += fmt.Sprintf(" · %s/mo IP royalties", ch.MonthlyRoyaltyText)
			}
			b.WriteString(ipLine + "\n")
		}
		fmt.Fprintf(&b, "- **Lifestyle Tier:** %s\n\n", ch.LifestyleText)
	}

	// Owned Businesses & Real Estate.
	if ru {
		b.WriteString("## Бизнес и недвижимость\n\n")
	} else {
		b.WriteString("## Businesses & Real Estate\n\n")
	}
	propRows := e.collectActorProperties(lang, actor.ID)
	if len(bizList) == 0 && len(propRows) == 0 {
		if ru {
			b.WriteString("- Нет активов в бизнесе и недвижимости.\n\n")
		} else {
			b.WriteString("- No owned businesses or real estate.\n\n")
		}
	} else {
		for _, bz := range bizList {
			if ru {
				fmt.Fprintf(&b, "- **Бизнес:** %s (%s) — штат %d, доля %.1f%%, выручка %s/мес., долг %s\n",
					bz.Name, bz.CityName, bz.Headcount, bz.MarketShare*100, FormatCompactMoney(bz.MonthlyRevenue, bz.Symbol), FormatCompactMoney(bz.DebtPrincipal, bz.Symbol))
			} else {
				fmt.Fprintf(&b, "- **Business:** %s (%s) — headcount %d, share %.1f%%, rev %s/mo, debt %s\n",
					bz.Name, bz.CityName, bz.Headcount, bz.MarketShare*100, FormatCompactMoney(bz.MonthlyRevenue, bz.Symbol), FormatCompactMoney(bz.DebtPrincipal, bz.Symbol))
			}
		}
		for _, pr := range propRows {
			fmt.Fprintf(&b, "- %s\n", pr)
		}
		b.WriteString("\n")
	}

	// Financial Portfolio.
	if ru {
		b.WriteString("## Финансовый портфель и имущество\n\n")
	} else {
		b.WriteString("## Financial Portfolio & Gear\n\n")
	}
	holdingCount := 0
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		holdingCount++
		qtyStr := fmt.Sprintf("%.2f", float64(eq.OwnedMillis)/1000.0)
		val := kernel.Amount(math.Round(float64(eq.Price) * float64(eq.OwnedMillis) / 1000.0))
		fmt.Fprintf(&b, "- %s (%s): %s × %s = %s\n", eq.Name, eq.CountryISO3, qtyStr, FormatCompactMoney(eq.Price, eq.Symbol), FormatCompactMoney(val, eq.Symbol))
	}
	for _, bd := range mkts.Bonds {
		if bd.OwnedPrincipal <= 0 {
			continue
		}
		holdingCount++
		fmt.Fprintf(&b, "- %s (%s): %s @ %.1f%%\n", bd.CountryName, bd.ISO3, FormatCompactMoney(bd.OwnedPrincipal, bd.Symbol), bd.PolicyRate*100)
	}
	for _, it := range ch.OwnedItems {
		holdingCount++
		fmt.Fprintf(&b, "- %s (%s)\n", it.Name, it.PriceText)
	}
	if holdingCount == 0 {
		if ru {
			b.WriteString("- Нет финансовых позиций или имущества.\n")
		} else {
			b.WriteString("- No financial holdings or gear.\n")
		}
	}
	b.WriteString("\n")

	// Family & Cohort Peers.
	if ru {
		b.WriteString("## Семья, контакты и сверстники\n\n")
	} else {
		b.WriteString("## Family, Network & Cohort Peers\n\n")
	}
	if len(soc.Contacts) == 0 && len(soc.Peers) == 0 {
		if ru {
			b.WriteString("- Нет зарегистрированных связей.\n\n")
		} else {
			b.WriteString("- No recorded social connections.\n\n")
		}
	} else {
		for _, c := range soc.Contacts {
			fmt.Fprintf(&b, "- [%s] %s (%s, %d) — trust %.0f, NetW %s\n",
				c.Relation, c.Name, c.CityName, c.AgeYears, c.Strength, FormatCompactMoney(c.NetWorthUSD, "$"))
		}
		for _, p := range soc.Peers {
			fmt.Fprintf(&b, "- [peer] %s (%s, %d) — NetW %s\n",
				p.Name, p.CityName, p.AgeYears, FormatCompactMoney(p.NetWorthUSD, "$"))
		}
		b.WriteString("\n")
	}

	// Chronicle Highlights (up to last 20 entries in chronological order).
	if ru {
		b.WriteString("## Хроника ключевых событий\n\n")
	} else {
		b.WriteString("## Chronicle Highlights\n\n")
	}
	total := len(ws.Chronicle)
	start := 0
	if total > 20 {
		start = total - 20
	}
	if total == 0 {
		if ru {
			b.WriteString("- Записей хроники пока нет.\n")
		} else {
			b.WriteString("- No chronicle entries yet.\n")
		}
	} else {
		for _, entry := range ws.Chronicle[start:] {
			fmt.Fprintf(&b, "- **%s** [%s]: %s\n", ws.Clock.Format(entry.Tick), entry.Category, e.RenderTextRef(lang, entry.Text))
		}
	}
	return b.String(), nil
}

func (e *Engine) collectActorProperties(lang string, actorID kernel.EntityID) []string {
	ws := e.State
	var rows []string
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindProperty {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, e.Components, modern.CompProperty)
		if !ok {
			continue
		}
		sym := e.currencySymbol(pc.Currency)
		mode := "Rental"
		if pc.IsPrimary {
			mode = "Primary"
		}
		if lang == "ru" {
			mode = "Аренда"
			if pc.IsPrimary {
				mode = "Основное"
			}
		}
		rows = append(rows, fmt.Sprintf("**%s** (%s) — %s", e.RenderTextRef(lang, ent.NameRef), mode, FormatCompactMoney(pc.CurrentValue, sym)))
	}
	slices.Sort(rows)
	return rows
}

func maxIntSim(a, b int) int {
	if a > b {
		return a
	}
	return b
}

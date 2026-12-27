package sim

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

// TimelineBranchInput provides snapshot and ancestry metadata for comparing two timeline branches in memory.
type TimelineBranchInput struct {
	ID           string
	Name         string
	ParentID     string
	ForkTick     kernel.Tick
	HeadTick     kernel.Tick
	HeadSnapshot []byte
	History      map[kernel.Tick][]byte
}

// MetricDiffRow represents one side-by-side numeric comparison row between Branch A and Branch B.
type MetricDiffRow struct {
	Key            string
	Label          string
	ValueA         string
	ValueB         string
	ValueARaw      float64
	ValueBRaw      float64
	Delta          string
	DeltaRaw       float64
	PositiveIsGood bool
}

// EntityDiffItem represents an asset, business, property, or relationship exclusive to one branch.
type EntityDiffItem struct {
	Key    string
	Kind   string
	Label  string
	Detail string
}

// TimelineDiffDTO holds the complete localized 2-branch comparison payload.
type TimelineDiffDTO struct {
	BranchAID     string
	BranchAName   string
	BranchBID     string
	BranchBName   string
	LCABranchID   string
	LCAForkTick   kernel.Tick
	LCAForkDate   string
	LatestHeads   bool
	CommonTick    kernel.Tick
	ComparedTickA kernel.Tick
	ComparedTickB kernel.Tick
	ComparedDateA string
	ComparedDateB string
	ExactCommon   bool
	ContextA      string
	ContextB      string
	ActorMetrics  []MetricDiffRow
	MacroDeltas   []MetricDiffRow
	OnlyInA       []EntityDiffItem
	OnlyInB       []EntityDiffItem
}

// DiffTimelineInputs compares two in-memory timeline branches with Common-Tick USD default
// (comparing both at min(HeadTickA, HeadTickB) when latestHeads is false, or at respective tips when true).
func (e *Engine) DiffTimelineInputs(lang string, all []TimelineBranchInput, idA, idB string, latestHeads bool) (TimelineDiffDTO, error) {
	byID := make(map[string]TimelineBranchInput, len(all))
	for _, br := range all {
		byID[br.ID] = br
	}
	brA, okA := byID[idA]
	if !okA {
		return TimelineDiffDTO{}, fmt.Errorf("branch A %q not found", idA)
	}
	brB, okB := byID[idB]
	if !okB {
		return TimelineDiffDTO{}, fmt.Errorf("branch B %q not found", idB)
	}

	lcaID, lcaTick := findInputLCA(byID, idA, idB)
	commonTick := brA.HeadTick
	if brB.HeadTick < commonTick {
		commonTick = brB.HeadTick
	}

	var snapA, snapB []byte
	if latestHeads {
		snapA = brA.HeadSnapshot
		snapB = brB.HeadSnapshot
	} else {
		snapA = selectSnapshotAtOrBefore(brA, commonTick)
		snapB = selectSnapshotAtOrBefore(brB, commonTick)
	}
	if len(snapA) == 0 || len(snapB) == 0 {
		return TimelineDiffDTO{}, fmt.Errorf("missing snapshot payload for branch diff (%s vs %s)", idA, idB)
	}

	engA, err := e.engineFromSnapshot(snapA)
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("decode branch A %s: %w", idA, err)
	}
	engB, err := e.engineFromSnapshot(snapB)
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("decode branch B %s: %w", idB, err)
	}

	return e.computeStateDiff(lang, engA, engB, TimelineDiffDTO{
		BranchAID:   brA.ID,
		BranchAName: brA.Name,
		BranchBID:   brB.ID,
		BranchBName: brB.Name,
		LCABranchID: lcaID,
		LCAForkTick: lcaTick,
		LCAForkDate: engA.State.Clock.FormatLang(lcaTick, lang),
		LatestHeads: latestHeads,
		CommonTick:  commonTick,
	}), nil
}

// DiffStoredTimelines compares two SQLite-persisted timelines using TimelineStore.FindLCA and
// deterministic keyframe+command replay to exact Common-Tick USD (default) or Latest Heads.
func (e *Engine) DiffStoredTimelines(
	ctx context.Context,
	store *storage.TimelineStore,
	lang, idA, idB string,
	latestHeads bool,
) (TimelineDiffDTO, error) {
	metaA, err := store.GetTimeline(ctx, idA)
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("get timeline A %s: %w", idA, err)
	}
	metaB, err := store.GetTimeline(ctx, idB)
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("get timeline B %s: %w", idB, err)
	}
	lcaID, lcaTick, err := store.FindLCA(ctx, idA, idB)
	if err != nil {
		lcaID = ""
		lcaTick = 0
	}

	commonTick := metaA.HeadTick
	if metaB.HeadTick < commonTick {
		commonTick = metaB.HeadTick
	}
	targetA := commonTick
	targetB := commonTick
	if latestHeads {
		targetA = metaA.HeadTick
		targetB = metaB.HeadTick
	}

	engA, err := e.replayStoredBranchToTick(ctx, store, idA, targetA, e.Bundle.SimPackHash())
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("replay branch A %s to tick %d: %w", idA, targetA, err)
	}
	engB, err := e.replayStoredBranchToTick(ctx, store, idB, targetB, e.Bundle.SimPackHash())
	if err != nil {
		return TimelineDiffDTO{}, fmt.Errorf("replay branch B %s to tick %d: %w", idB, targetB, err)
	}
	engA.SetDisplayCurrency(e.DisplayCurrency())
	engA.SetMeasurementUnits(e.MeasurementUnits())
	engB.SetDisplayCurrency(e.DisplayCurrency())
	engB.SetMeasurementUnits(e.MeasurementUnits())

	return e.computeStateDiff(lang, engA, engB, TimelineDiffDTO{
		BranchAID:   metaA.ID,
		BranchAName: metaA.Name,
		BranchBID:   metaB.ID,
		BranchBName: metaB.Name,
		LCABranchID: lcaID,
		LCAForkTick: lcaTick,
		LCAForkDate: engA.State.Clock.FormatLang(lcaTick, lang),
		LatestHeads: latestHeads,
		CommonTick:  commonTick,
	}), nil
}

func (e *Engine) replayStoredBranchToTick(
	ctx context.Context,
	store *storage.TimelineStore,
	timelineID string,
	targetTick kernel.Tick,
	expectedPackHash string,
) (*Engine, error) {
	raw, kfTick, kfSeq, err := store.LoadNearestKeyframe(ctx, timelineID, targetTick)
	if err != nil {
		return nil, err
	}
	eng, err := e.engineFromSnapshot(raw)
	if err != nil {
		return nil, err
	}
	cmds, err := store.LoadCommandsAfter(ctx, timelineID, kfSeq, expectedPackHash)
	if err != nil {
		return nil, err
	}

	cmdIdx := 0
	for eng.State.Clock.Tick < targetTick {
		for cmdIdx < len(cmds) && cmds[cmdIdx].Tick <= eng.State.Clock.Tick {
			if cmds[cmdIdx].Tick >= kfTick && cmds[cmdIdx].Type != "advance" {
				if err := eng.ApplyLoggedCommand(cmds[cmdIdx]); err != nil {
					return nil, fmt.Errorf("replay cmd seq %d (%s): %w", cmds[cmdIdx].SeqNo, cmds[cmdIdx].Type, err)
				}
			}
			cmdIdx++
		}
		if len(eng.State.PendingInterrupts) > 0 {
			// Stop cleanly if an unresolved interrupt blocks further stepping.
			break
		}
		if _, err := eng.StepOneTick(); err != nil {
			return nil, fmt.Errorf("step replay at tick %d: %w", eng.State.Clock.Tick, err)
		}
	}
	// Apply any remaining commands logged right at targetTick.
	for cmdIdx < len(cmds) && cmds[cmdIdx].Tick == targetTick {
		if cmds[cmdIdx].Type != "advance" {
			if err := eng.ApplyLoggedCommand(cmds[cmdIdx]); err != nil {
				return nil, fmt.Errorf("replay cmd seq %d (%s): %w", cmds[cmdIdx].SeqNo, cmds[cmdIdx].Type, err)
			}
		}
		cmdIdx++
	}
	return eng, nil
}

func (e *Engine) engineFromSnapshot(raw []byte) (*Engine, error) {
	eng := &Engine{
		Bundle:           e.Bundle,
		Components:       e.Components,
		CapPoolID:        e.CapPoolID,
		handlers:         make(map[string]CommandHandler),
		displayCurrency:  e.displayCurrency,
		measurementUnits: e.measurementUnits,
	}
	if _, err := eng.LoadSnapshot(raw); err != nil {
		return nil, err
	}
	if eng.Bundle != nil {
		eng.wireModernRuntime(eng.CapPoolID, nil)
	} else {
		eng.registerBuiltinCommands()
	}
	return eng, nil
}

func findInputLCA(byID map[string]TimelineBranchInput, idA, idB string) (string, kernel.Tick) {
	ancA := make(map[string]kernel.Tick)
	cur := idA
	limit := kernel.Tick(1<<62 - 1)
	visited := make(map[string]bool)
	for cur != "" && !visited[cur] {
		visited[cur] = true
		br, ok := byID[cur]
		if !ok {
			break
		}
		if br.HeadTick < limit {
			limit = br.HeadTick
		}
		ancA[br.ID] = limit
		if br.ParentID == "" {
			break
		}
		if br.ForkTick < limit {
			limit = br.ForkTick
		}
		cur = br.ParentID
	}

	cur = idB
	limitB := kernel.Tick(1<<62 - 1)
	visitedB := make(map[string]bool)
	for cur != "" && !visitedB[cur] {
		visitedB[cur] = true
		br, ok := byID[cur]
		if !ok {
			break
		}
		if br.HeadTick < limitB {
			limitB = br.HeadTick
		}
		if limA, found := ancA[br.ID]; found {
			common := limA
			if limitB < common {
				common = limitB
			}
			return br.ID, common
		}
		if br.ParentID == "" {
			break
		}
		if br.ForkTick < limitB {
			limitB = br.ForkTick
		}
		cur = br.ParentID
	}
	return "", 0
}

func selectSnapshotAtOrBefore(br TimelineBranchInput, target kernel.Tick) []byte {
	if br.HeadTick <= target && len(br.HeadSnapshot) > 0 {
		return br.HeadSnapshot
	}
	if snap, ok := br.History[target]; ok && len(snap) > 0 {
		return snap
	}
	var bestTick kernel.Tick = -1
	var bestSnap []byte
	for t, s := range br.History {
		if t <= target && t > bestTick && len(s) > 0 {
			bestTick = t
			bestSnap = s
		}
	}
	if len(bestSnap) > 0 {
		return bestSnap
	}
	return br.HeadSnapshot
}

func (e *Engine) computeStateDiff(lang string, engA, engB *Engine, out TimelineDiffDTO) TimelineDiffDTO {
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"

	out.ComparedTickA = engA.State.Clock.Tick
	out.ComparedTickB = engB.State.Clock.Tick
	out.ComparedDateA = engA.State.Clock.FormatLang(out.ComparedTickA, lang)
	out.ComparedDateB = engB.State.Clock.FormatLang(out.ComparedTickB, lang)
	out.ExactCommon = out.ComparedTickA == out.ComparedTickB

	hudA := engA.QueryHUD(lang, out.BranchAName)
	hudB := engB.QueryHUD(lang, out.BranchBName)
	chA := engA.QueryCharacter(lang)
	chB := engB.QueryCharacter(lang)

	cashUSDA := actorCashUSD(engA)
	cashUSDB := actorCashUSD(engB)

	roleA := chA.RoleName
	if !chA.Employed {
		roleA = "Unemployed"
		if ru {
			roleA = "Без работы"
		}
	}
	roleB := chB.RoleName
	if !chB.Employed {
		roleB = "Unemployed"
		if ru {
			roleB = "Без работы"
		}
	}
	out.ContextA = fmt.Sprintf("Age %d · %s (%s) · %s", hudA.AgeYears, hudA.CityName, hudA.CountryISO3, roleA)
	out.ContextB = fmt.Sprintf("Age %d · %s (%s) · %s", hudB.AgeYears, hudB.CityName, hudB.CountryISO3, roleB)
	if ru {
		out.ContextA = fmt.Sprintf("%d л. · %s (%s) · %s", hudA.AgeYears, hudA.CityName, hudA.CountryISO3, roleA)
		out.ContextB = fmt.Sprintf("%d л. · %s (%s) · %s", hudB.AgeYears, hudB.CityName, hudB.CountryISO3, roleB)
	}

	lbl := func(enLbl, ruLbl string) string {
		if ru {
			return ruLbl
		}
		return enLbl
	}

	out.ActorMetrics = []MetricDiffRow{
		e.moneyDiffRow("net_worth_usd", lbl("Net Worth (USD)", "Капитал (USD)"), hudA.NetWorthUSD, hudB.NetWorthUSD, true),
		e.moneyDiffRow("cash_usd", lbl("Liquid Cash (USD)", "Кэш (USD)"), cashUSDA, cashUSDB, true),
		e.moneyDiffRow("debt_usd", lbl("Debt / mo (USD)", "Долг / мес (USD)"), hudA.MonthlyDebtUSD, hudB.MonthlyDebtUSD, false),
		floatDiffRow("health", lbl("Health", "Здоровье"), hudA.Health, hudB.Health, "%.0f", true),
		floatDiffRow("stress", lbl("Stress", "Стресс"), hudA.Stress, hudB.Stress, "%.0f", false),
		floatDiffRow("education", lbl("Education", "Образование"), chA.Education, chB.Education, "%.0f", true),
		floatDiffRow("reputation", lbl("Reputation", "Репутация"), chA.Reputation, chB.Reputation, "%.0f", true),
		floatDiffRow("credit", lbl("Credit Score", "Кредит. рейтинг"), chA.CreditScore, chB.CreditScore, "%.0f", true),
		floatDiffRow("bandwidth", lbl("Bandwidth", "Нагрузка (нагр.)"), float64(hudA.BandwidthUsed), float64(hudB.BandwidthUsed), "%.0f", false),
	}

	// Macro Deltas for Branch A's primary country (matching by ISO3 across A and B).
	worldA := engA.QueryWorld(lang)
	worldB := engB.QueryWorld(lang)
	iso := hudA.CountryISO3
	if iso == "" && len(worldA.Countries) > 0 {
		iso = worldA.Countries[0].ISO3
	}
	cA, okCA := findCountryRow(worldA.Countries, iso)
	cB, okCB := findCountryRow(worldB.Countries, iso)
	if okCA && okCB {
		ppUnit := "pp"
		if ru {
			ppUnit = "пп"
		}
		out.MacroDeltas = []MetricDiffRow{
			pctDiffRow("gdp", fmt.Sprintf("%s %s", iso, lbl("GDP", "ВВП")), cA.GDPGrowth*100, cB.GDPGrowth*100, ppUnit, true),
			pctDiffRow("cpi", fmt.Sprintf("%s %s", iso, lbl("CPI", "ИПЦ")), cA.Inflation*100, cB.Inflation*100, ppUnit, false),
			pctDiffRow("rate", fmt.Sprintf("%s %s", iso, lbl("Rate", "Ставка")), cA.PolicyRate*100, cB.PolicyRate*100, ppUnit, false),
			pctDiffRow("unemp", fmt.Sprintf("%s %s", iso, lbl("Unemp", "Безраб.")), cA.Unemployment*100, cB.Unemployment*100, ppUnit, false),
			floatDiffRow("fx", fmt.Sprintf("%s FX/USD", iso), cA.FXRate, cB.FXRate, "%.2f", false),
		}
	}

	// Exclusive entities (Only in A vs Only in B).
	entsA := collectActorDiffEntities(engA, lang)
	entsB := collectActorDiffEntities(engB, lang)
	for k, item := range entsA {
		if _, exists := entsB[k]; !exists {
			out.OnlyInA = append(out.OnlyInA, item)
		}
	}
	for k, item := range entsB {
		if _, exists := entsA[k]; !exists {
			out.OnlyInB = append(out.OnlyInB, item)
		}
	}
	sortDiffItems := func(items []EntityDiffItem) {
		slices.SortFunc(items, func(a, b EntityDiffItem) int {
			if n := cmp.Compare(a.Kind, b.Kind); n != 0 {
				return n
			}
			return cmp.Compare(a.Key, b.Key)
		})
	}
	sortDiffItems(out.OnlyInA)
	sortDiffItems(out.OnlyInB)

	return out
}

func actorCashUSD(eng *Engine) kernel.Amount {
	ws := eng.State
	if ws.ActiveActorID == 0 {
		return 0
	}
	var total float64
	for _, res := range eng.Bundle.ResourceList() {
		amt := ws.Ledger.Balance(ws.ActiveActorID, res.ID)
		if amt == 0 {
			continue
		}
		fx := ws.Ledger.FXRates[res.ID]
		if fx <= 0 {
			fx = 1.0
		}
		total += float64(amt) / fx
	}
	return kernel.Amount(math.Round(total))
}

func (e *Engine) moneyDiffRow(key, label string, valA, valB kernel.Amount, posGood bool) MetricDiffRow {
	diff := valB - valA
	deltaStr := e.FormatDisplayMoney(diff, kernel.ReserveCurrency)
	if diff > 0 {
		deltaStr = "+" + deltaStr
	}
	return MetricDiffRow{
		Key:            key,
		Label:          label,
		ValueA:         e.FormatDisplayMoney(valA, kernel.ReserveCurrency),
		ValueB:         e.FormatDisplayMoney(valB, kernel.ReserveCurrency),
		ValueARaw:      float64(valA),
		ValueBRaw:      float64(valB),
		Delta:          deltaStr,
		DeltaRaw:       float64(diff),
		PositiveIsGood: posGood,
	}
}

func floatDiffRow(key, label string, valA, valB float64, format string, posGood bool) MetricDiffRow {
	diff := valB - valA
	signFmt := "%+" + format[1:]
	return MetricDiffRow{
		Key:            key,
		Label:          label,
		ValueA:         fmt.Sprintf(format, valA),
		ValueB:         fmt.Sprintf(format, valB),
		ValueARaw:      valA,
		ValueBRaw:      valB,
		Delta:          fmt.Sprintf(signFmt, diff),
		DeltaRaw:       diff,
		PositiveIsGood: posGood,
	}
}

func pctDiffRow(key, label string, valA, valB float64, unit string, posGood bool) MetricDiffRow {
	diff := valB - valA
	if math.Abs(diff) < 0.05 {
		diff = 0
	}
	return MetricDiffRow{
		Key:            key,
		Label:          label,
		ValueA:         fmt.Sprintf("%.1f%%", valA),
		ValueB:         fmt.Sprintf("%.1f%%", valB),
		ValueARaw:      valA,
		ValueBRaw:      valB,
		Delta:          fmt.Sprintf("%+.1f%s", diff, unit),
		DeltaRaw:       diff,
		PositiveIsGood: posGood,
	}
}

func findCountryRow(list []CountryRow, iso string) (CountryRow, bool) {
	for _, c := range list {
		if c.ISO3 == iso {
			return c, true
		}
	}
	return CountryRow{}, false
}

func collectActorDiffEntities(eng *Engine, lang string) map[string]EntityDiffItem {
	out := make(map[string]EntityDiffItem)
	ws := eng.State
	actorID := ws.ActiveActorID
	if actorID == 0 {
		return out
	}

	// Businesses
	perMo := "/m"
	sharesUnit := "sh"
	if lang == "ru" {
		perMo = "/м"
		sharesUnit = "шт"
	}
	for _, bz := range eng.QueryBusinesses(lang) {
		key := fmt.Sprintf("business:%s:%s", bz.SectorID, bz.CityName)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "business",
			Label:  bz.Name,
			Detail: fmt.Sprintf("%s%s", eng.FormatDisplayMoney(bz.MonthlyRevenue, bz.Currency), perMo),
		}
	}

	// Properties
	for _, edge := range ws.Graph.Outgoing(actorID, kernel.RelOwns) {
		ent := ws.Entities.Get(edge.To)
		if ent == nil || !ent.Alive || ent.Kind != kernel.KindProperty {
			continue
		}
		pc, ok, _ := kernel.GetComponent[modern.PropertyComponent](ent, eng.Components, modern.CompProperty)
		if !ok {
			continue
		}
		key := fmt.Sprintf("property:%s:%d", ent.DefID, pc.CityID)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "property",
			Label:  eng.RenderTextRef(lang, ent.NameRef),
			Detail: eng.FormatDisplayMoney(pc.CurrentValue, pc.Currency),
		}
	}

	// Equities & Sovereign Bonds
	mkts := eng.QueryMarkets(lang, 0, 0)
	for _, eq := range mkts.Equities {
		if eq.OwnedMillis <= 0 {
			continue
		}
		key := fmt.Sprintf("equity:%s:%s", eq.CountryISO3, eq.SectorID)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "equity",
			Label:  fmt.Sprintf("%s %s", eq.CountryISO3, eq.Name),
			Detail: fmt.Sprintf("%.1f %s", float64(eq.OwnedMillis)/1000.0, sharesUnit),
		}
	}
	for _, bd := range mkts.Bonds {
		if bd.OwnedPrincipal <= 0 {
			continue
		}
		key := fmt.Sprintf("bond:%s", bd.ISO3)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "bond",
			Label:  bd.CountryName,
			Detail: eng.FormatDisplayMoney(bd.OwnedPrincipal, bd.Currency),
		}
	}

	// Owned Items
	ch := eng.QueryCharacter(lang)
	for _, it := range ch.OwnedItems {
		key := fmt.Sprintf("item:%s", it.DefID)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "item",
			Label:  it.Name,
			Detail: it.PriceText,
		}
	}

	// Social Contacts (Spouse, Children, Mentor, Friend, Rival)
	soc := eng.QuerySocial(lang)
	for _, c := range soc.Contacts {
		key := fmt.Sprintf("rel:%s:%s", c.Relation, c.Name)
		out[key] = EntityDiffItem{
			Key:    key,
			Kind:   "relation",
			Label:  fmt.Sprintf("[%s] %s", c.Relation, c.Name),
			Detail: c.CityName,
		}
	}

	return out
}

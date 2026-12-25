package sim

import (
	"testing"

	"birthseed/internal/chronicle"
	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestUP55UP56ForeignMacroFilteringAndClassification(t *testing.T) {
	t.Parallel()

	opts := DefaultLaunchOptions()
	opts.Mode = modern.LaunchModeCustomBirth
	opts.CountryISO3 = "DEU"
	opts.StartingAge = 10
	eng, err := NewPlayableModernEngine(55056, kernel.CadenceMonthly, opts)
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	actorID := ws.ActiveActorID

	// Find residence country (DEU) and two foreign countries (USA, TUR).
	var deuID, usaID, turID kernel.EntityID
	for _, cid := range ws.Entities.ByKind(kernel.KindCountry) {
		ent := ws.Entities.Get(cid)
		if ent == nil {
			continue
		}
		if cc, ok, _ := kernel.GetComponent[modern.CountryComponent](ent, eng.Components, modern.CompCountry); ok {
			switch cc.ISO3 {
			case "DEU":
				deuID = cid
			case "USA":
				usaID = cid
			case "TUR":
				turID = cid
			}
		}
	}
	if deuID == 0 || usaID == 0 || turID == 0 {
		t.Fatalf("missing test countries deu=%d usa=%d tur=%d", deuID, usaID, turID)
	}

	// Verify LegacyClassifyWorldNewsEntry covers coalition_collapsed, sanctions_*, trade_pact_signed.
	for _, k := range []string{
		"modern.chron.v2200_coalition_collapsed",
		"modern.chron.sanctions_imposed",
		"modern.chron.sanctions_lifted",
		"modern.chron.trade_pact_signed",
	} {
		e := kernel.ChronicleEntry{Category: "world", Text: kernel.NewTextRef(k, nil)}
		if !LegacyClassifyWorldNewsEntry(e) {
			t.Errorf("expected LegacyClassifyWorldNewsEntry(%s) == true", k)
		}
	}

	// Inject personal entries + foreign world news entries across categories (career/tech, finance/market, world).
	ws.Clock.Tick = 120 // 10 years
	appendEntry := func(e kernel.ChronicleEntry) {
		ws.ChronSeqCounter++
		e.Seq = ws.ChronSeqCounter
		ws.AppendChronicle(e)
	}
	appendEntry(kernel.ChronicleEntry{
		Tick:     0,
		ActorID:  actorID,
		Category: "life",
		Text:     kernel.NewTextRef("modern.chron.born", nil),
	})
	appendEntry(kernel.ChronicleEntry{
		Tick:      0,
		ActorID:   0,
		Category:  "world",
		WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.sanctions_imposed", map[string]kernel.ParamValue{
			"From": kernel.EntityParam(usaID),
			"To":   kernel.EntityParam(turID),
		}),
	})
	appendEntry(kernel.ChronicleEntry{
		Tick:      120,
		ActorID:   0,
		Category:  "tech",
		WorldNews: true,
		Text:      kernel.NewTextRef("modern.chron.tech_wave_phase", nil),
	})
	appendEntry(kernel.ChronicleEntry{
		Tick:      120,
		ActorID:   0,
		Category:  "market",
		WorldNews: true,
		Text:      kernel.NewTextRef("modern.chron.firm_bankrupt", nil),
	})
	appendEntry(kernel.ChronicleEntry{
		Tick:      120,
		ActorID:   0,
		Category:  "world",
		WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.v2200_coalition_collapsed", map[string]kernel.ParamValue{
			"Country": kernel.EntityParam(deuID),
		}),
	})
	appendEntry(kernel.ChronicleEntry{
		Tick:      120,
		ActorID:   0,
		Category:  "world",
		WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.trade_pact_signed", map[string]kernel.ParamValue{
			"From": kernel.EntityParam(usaID),
			"To":   kernel.EntityParam(deuID),
		}),
	})

	// 1. WorkstationBundle.Chronicle must NEVER include WorldNews entries.
	wb := eng.WireWorkstationBundle("en", "tl-test", nil)
	for _, row := range wb.Chronicle {
		if row.WorldNews {
			t.Fatalf("WorkstationBundle.Chronicle leaked WorldNews entry: %+v", row)
		}
		if row.Scope == "" || row.Sentiment == "" || row.Importance == "" || row.Domain == "" {
			t.Fatalf("WorkstationBundle.Chronicle missing classification metadata: %+v", row)
		}
	}

	// 2. QueryOnThisDay must NEVER return WorldNews entries.
	otd := eng.QueryOnThisDay("en")
	for _, entry := range otd {
		if entry.WorldNews {
			t.Fatalf("QueryOnThisDay leaked WorldNews entry: %+v", entry)
		}
		if entry.Scope == "" || entry.Sentiment == "" || entry.Importance == "" || entry.Domain == "" {
			t.Fatalf("QueryOnThisDay missing classification metadata: %+v", entry)
		}
	}

	// 3. BuildLifeReviewView must NEVER return WorldNews entries.
	lr, err := eng.BuildLifeReviewView("en")
	if err != nil {
		t.Fatalf("BuildLifeReviewView: %v", err)
	}
	for _, h := range lr.Highlights {
		if h.Category == "world" || h.Category == "macro" || h.Category == "tech" || h.Category == "market" {
			t.Fatalf("QueryLifeReview leaked WorldNews entry: %+v", h)
		}
	}

	// 4. QueryChroniclePage career & finance filters must exclude WorldNews entries.
	for _, cat := range []string{"career", "finance"} {
		page := eng.QueryChroniclePage("en", cat, 0, 50)
		for _, r := range page.Rows {
			if r.WorldNews {
				t.Fatalf("QueryChroniclePage(%s) leaked WorldNews entry: %+v", cat, r)
			}
		}
	}

	// 5. isWorldNewsRelevantToActor: <14 guard for coalition_collapsed and From/To checks for sanctions/trade_pact.
	relChild := eng.buildActorNewsContext()
	relChild.ageYears = 10
	coalitionDEU := kernel.ChronicleEntry{
		Category: "world", WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.v2200_coalition_collapsed", map[string]kernel.ParamValue{"Country": kernel.EntityParam(deuID)}),
	}
	if eng.isWorldNewsRelevantToActor(coalitionDEU, relChild) {
		t.Fatalf("expected coalition_collapsed to be suppressed for age < 14")
	}
	relAdult := relChild
	relAdult.ageYears = 25
	if !eng.isWorldNewsRelevantToActor(coalitionDEU, relAdult) {
		t.Fatalf("expected coalition_collapsed in residence country to be relevant for adult")
	}
	sancForeign := kernel.ChronicleEntry{
		Category: "world", WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.sanctions_imposed", map[string]kernel.ParamValue{
			"From": kernel.EntityParam(usaID),
			"To":   kernel.EntityParam(turID),
		}),
	}
	if eng.isWorldNewsRelevantToActor(sancForeign, relAdult) {
		t.Fatalf("expected unrelated USA->TUR sanctions to NOT be relevant to DEU resident")
	}
	tradeDEU := kernel.ChronicleEntry{
		Category: "world", WorldNews: true,
		Text: kernel.NewTextRef("modern.chron.trade_pact_signed", map[string]kernel.ParamValue{
			"From": kernel.EntityParam(usaID),
			"To":   kernel.EntityParam(deuID),
		}),
	}
	if !eng.isWorldNewsRelevantToActor(tradeDEU, relAdult) {
		t.Fatalf("expected USA<->DEU trade pact to be relevant to DEU adult resident")
	}

	// 6. query.world_news uses kernel.IsWorldNewsEntry and emits canonical classification fields.
	wnView, err := eng.WireQueryGenericView("en", "query.world_news", nil)
	if err != nil {
		t.Fatalf("query.world_news: %v", err)
	}
	if len(wnView.Items) < 4 {
		t.Fatalf("expected >= 4 world news items, got %d", len(wnView.Items))
	}
	for _, item := range wnView.Items {
		if item["scope"] == "" || item["sentiment"] == "" || item["importance"] == "" || item["domain"] == "" {
			t.Fatalf("query.world_news item missing classification fields: %+v", item)
		}
		if dom, _ := item["domain"].(string); !chronicle.IsCanonicalDomain(dom) {
			t.Fatalf("query.world_news non-canonical domain %q", dom)
		}
	}
}

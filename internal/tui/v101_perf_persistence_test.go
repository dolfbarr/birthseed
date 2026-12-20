package tui

import (
	"bytes"
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestSnapshotCacheBoundedEvictionAndNearestLookup(t *testing.T) {
	t.Parallel()

	cache := newSnapshotCache(1024)
	gzSmall, err := sim.CompressSnapshot([]byte(`{"tick":3,"val":1}`))
	if err != nil {
		t.Fatalf("CompressGzip: %v", err)
	}
	// Repeat large incompressible payloads so eviction strictly bounds TotalBytes <= 1024.
	payload := bytes.Repeat([]byte{0xA5, 0x5A, 0x3C, 0xC3}, 120) // ~480 bytes
	for tick := kernel.Tick(1); tick <= 10; tick++ {
		blob := append([]byte{byte(tick)}, payload...)
		cache.Put("main", tick, blob)
		if cache.TotalBytes() > 1024 {
			t.Fatalf("cache exceeded bound at tick %d: %d > 1024", tick, cache.TotalBytes())
		}
	}
	if cache.Len() >= 10 {
		t.Fatalf("expected LRU eviction to drop old entries, len=%d", cache.Len())
	}

	cache.Put("main", 99, gzSmall)
	foundTick, raw, ok := cache.NearestRawAtOrBefore("main", 105)
	if !ok || foundTick != 99 || !bytes.Contains(raw, []byte(`"val":1`)) {
		t.Fatalf("NearestRawAtOrBefore mismatch: ok=%v tick=%d raw=%q", ok, foundTick, raw)
	}
}

func TestModelSQLitePersistenceAndStoredDiffFallback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	store, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()

	eng, err := sim.NewPlayableModernEngine(7171, kernel.CadenceQuarterly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CityDefID:         "modern:city:nyc",
		CountryISO3:       "USA",
		StartingAge:       18,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:          "en",
		Width:         120,
		Height:        36,
		TimelineStore: store,
	})

	// Advance main 1 quarter -> fork-1 -> advance fork-1 -> switch main -> advance main -> open diff.
	m.AdvanceTurn()
	for m.HasModal("interrupt") || len(m.Engine.State.PendingInterrupts) > 0 {
		m.OpenModal("interrupt")
		raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{
			InterruptID: m.Engine.State.PendingInterrupts[0].ID,
			ChoiceID:    m.Engine.State.PendingInterrupts[0].Choices[0].ID,
		})
		_, _ = m.Engine.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw})
		m.CloseModal("interrupt")
	}
	m.ActiveOppID = ""

	m.ForkTimeline()
	if m.ActiveTimelineID != "fork-1" || len(m.Timelines) != 2 {
		t.Fatalf("expected fork-1 active, got active=%s count=%d", m.ActiveTimelineID, len(m.Timelines))
	}
	m.AdvanceTurn()
	m.SwitchNextTimeline()
	m.AdvanceTurn()

	// Evict in-memory LRU cache to force SQLite DiffStoredTimelines fallback path.
	m.snapCache.Clear()
	m.DiffBranchA = "main"
	m.DiffBranchB = "fork-1"
	m.DiffLatestHeads = false
	diff, err := m.resolveTimelineDiff()
	if err != nil {
		t.Fatalf("resolveTimelineDiff via SQLite fallback failed: %v", err)
	}
	if diff.BranchAID != "main" || diff.BranchBID != "fork-1" || diff.ComparedTickA != diff.ComparedTickB {
		t.Fatalf("unexpected SQLite fallback diff: %+v", diff)
	}

	list, err := store.ListTimelines(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 SQLite timelines persisted, got %+v err=%v", list, err)
	}
}

func TestV101ViewCacheInvalidatesOnDirectStateEdits(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(10103, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:   "en",
		Width:  120,
		Height: 36,
	})
	m.CloseModal("launch_fork")
	m.Playing = false
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	frame1 := m.View()
	frame2 := m.View()
	if frame1 != frame2 {
		t.Fatal("expected identical repeated cached frame on unchanged engine state")
	}
	desk1 := m.cachedDesk(4)
	desk2 := m.cachedDesk(4)
	if desk1.LockedByIntr != desk2.LockedByIntr || len(desk1.Chronicle) != len(desk2.Chronicle) || len(desk1.Opportunities) != len(desk2.Opportunities) {
		t.Fatalf("expected cached Desk parity, got %+v vs %+v", desk1, desk2)
	}

	// Mutate actor component directly without advancing Engine tick.
	actor := eng.State.Entities.Get(eng.State.ActiveActorID)
	pc, _, _ := kernel.GetComponent[modern.PersonComponent](actor, eng.Components, modern.CompPerson)
	pc.DynastySurnameEN = "Cachecheck"
	pc.AgeYears = 47
	if err := kernel.SetComponent(actor, eng.Components, modern.CompPerson, pc); err != nil {
		t.Fatalf("SetComponent: %v", err)
	}
	if ch := m.cachedCharacter(); ch.DynastySurname != "Cachecheck" || ch.AgeYears != 47 {
		t.Fatalf("expected cachedCharacter invalidation after direct SetComponent, got surname=%q age=%d", ch.DynastySurname, ch.AgeYears)
	}
	if plain := ansi.Strip(m.View()); !strings.Contains(plain, "Age 47") {
		t.Fatal("expected rendered View() to reflect direct PersonComponent AgeYears edit")
	}

	// Mutate RelationGraph directly without advancing Engine tick.
	friend := eng.State.Entities.Add(kernel.Entity{
		Kind: kernel.KindPerson, DefID: "modern:person:cache_friend", Alive: true,
		NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Linnea Graph")}),
	})
	_ = kernel.SetComponent(friend, eng.Components, modern.CompPerson, modern.PersonComponent{
		FullNameEN: "Linnea Graph", FullNameRU: "Линнея Граф", AgeYears: 24,
	})
	contactsBefore := len(m.cachedSocial().Contacts)
	eng.State.Graph.Add(kernel.Relation{
		From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 75, CreatedAt: eng.State.Clock.Tick,
	})
	if len(m.cachedSocial().Contacts) != contactsBefore+1 {
		t.Fatalf("expected cachedSocial to reflect direct Graph.Add: before=%d after=%d", contactsBefore, len(m.cachedSocial().Contacts))
	}

	// Toggle actor.Alive directly without advancing Engine tick.
	actor.Alive = false
	if hud := m.cachedHUD(); hud.Alive {
		t.Fatal("expected cachedHUD to observe direct actor.Alive = false")
	}
}

func TestV101ThreeGenerationSQLiteRAMSoakAndArchive(t *testing.T) {
	ctx := context.Background()
	store, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = store.Close() }()

	eng, err := sim.NewPlayableModernEngine(10109, kernel.CadenceYearly, sim.LaunchOptions{
		Mode:              modern.LaunchModeCustomBirth,
		CityDefID:         "modern:city:nyc",
		CountryISO3:       "USA",
		StartingAge:       22,
		StartingCashUSD:   5_000_000,
		FamilyWealthClass: modern.FamilyClassMiddleClass,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	m := NewModel(eng, Options{
		Lang:          "en",
		Width:         120,
		Height:        36,
		TimelineStore: store,
	})
	m.CloseModal("launch_fork")
	m.Playing = false
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	ws := eng.State
	gen1ID := ws.ActiveActorID
	gen2ID := kernel.EntityID(0)
	gen3ID := kernel.EntityID(0)
	spawnHeir := func(parentID kernel.EntityID, label string, age int) kernel.EntityID {
		parentEnt := ws.Entities.Get(parentID)
		pPC, _, _ := kernel.GetComponent[modern.PersonComponent](parentEnt, eng.Components, modern.CompPerson)
		child := ws.Entities.Add(kernel.Entity{
			Kind: kernel.KindPerson, DefID: "modern:person:" + label, Alive: true,
			NameRef: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{"en": kernel.StrParam("Heir " + label)}),
		})
		_ = kernel.SetComponent(child, eng.Components, modern.CompPerson, modern.PersonComponent{
			FullNameEN:          "Heir " + label,
			FullNameRU:          "Наследник " + label,
			AgeYears:            age,
			BirthTick:           ws.Clock.Tick - kernel.Tick(age*12),
			BiologicalSex:       modern.BioSexFemale,
			GenderIdentity:      modern.GenderWoman,
			RomanticOrientation: modern.OrientHetero,
			ResidenceCountryID:  pPC.ResidenceCountryID,
			ResidenceCityID:     pPC.ResidenceCityID,
		})
		ws.Graph.Add(kernel.Relation{From: parentID, To: child.ID, Kind: kernel.RelChild, Strength: 90, CreatedAt: ws.Clock.Tick})
		ws.Graph.Add(kernel.Relation{From: child.ID, To: parentID, Kind: kernel.RelParent, Strength: 90, CreatedAt: ws.Clock.Tick})
		return child.ID
	}

	resolveInterrupts := func() {
		for len(ws.PendingInterrupts) > 0 {
			intr := ws.PendingInterrupts[0]
			ch := ""
			if len(intr.Choices) > 0 {
				ch = intr.Choices[0].ID
			}
			raw, _ := sim.MarshalPayload(sim.ResolveInterruptPayload{InterruptID: intr.ID, ChoiceID: ch})
			if _, aErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdResolveInterrupt, Payload: raw}); aErr != nil {
				t.Fatalf("resolve interrupt %s: %v", intr.ID, aErr)
			}
		}
		m.CloseModal("interrupt")
	}

	passGeneration := func(label string, targetAge int) kernel.EntityID {
		resolveInterrupts()
		cur := ws.Entities.Get(ws.ActiveActorID)
		if cur != nil && cur.Alive {
			pc, ok, _ := kernel.GetComponent[modern.PersonComponent](cur, eng.Components, modern.CompPerson)
			if ok && pc.AgeYears < 55 {
				pc.AgeYears = 55
				_ = kernel.SetComponent(cur, eng.Components, modern.CompPerson, pc)
			}
		}
		heirID := spawnHeir(ws.ActiveActorID, label, targetAge)
		raw, _ := sim.MarshalPayload(sim.PassToHeirPayload{HeirID: heirID})
		if _, pErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdPassToHeir, Payload: raw}); pErr != nil {
			t.Fatalf("PassToHeir(%s): %v", label, pErr)
		}
		m.CloseModal("end_screen")
		return heirID
	}

	// Warm up one year and record heap baseline before measuring 3-generation soak delta.
	resolveInterrupts()
	m.AdvanceTurn()
	_ = m.View()
	runtime.GC()
	var msBefore runtime.MemStats
	runtime.ReadMemStats(&msBefore)

	gen := 1
	turn := 0
	gen1Injected := 0
	lastGen1Tick := ws.Clock.Tick
	for ws.Clock.Tick < 3600 {
		resolveInterrupts()
		actor := ws.Entities.Get(ws.ActiveActorID)
		if actor == nil || !actor.Alive || (gen == 1 && ws.Clock.Tick >= 1200) || (gen == 2 && ws.Clock.Tick >= 2400) {
			gen++
			nextID := passGeneration(fmt.Sprintf("G%d_T%d", gen, ws.Clock.Tick), 22)
			switch gen {
			case 2:
				gen2ID = nextID
			case 3:
				gen3ID = nextID
			}
		}
		if ws.ActiveActorID == gen1ID && gen1Injected < 260 {
			for j := 0; j < 4 && gen1Injected < 260; j++ {
				seq := ws.NextChronicleSeq()
				ws.AppendChronicle(kernel.ChronicleEntry{
					Tick:     ws.Clock.Tick,
					Seq:      seq,
					ActorID:  gen1ID,
					Category: "life",
					Text: kernel.NewTextRef("core.bilingual", map[string]kernel.ParamValue{
						"en": kernel.StrParam(fmt.Sprintf("Gen1 archival entry #%d", gen1Injected+1)),
						"ru": kernel.StrParam(fmt.Sprintf("Архивная запись 1-го поколения #%d", gen1Injected+1)),
					}),
				})
				gen1Injected++
			}
			lastGen1Tick = ws.Clock.Tick
		}
		prevTick := ws.Clock.Tick
		for step := 0; step < 12 && ws.Clock.Tick < 3600; step++ {
			resolveInterrupts()
			if _, sErr := eng.StepOneTick(); sErr != nil {
				t.Fatalf("StepOneTick at tick=%d: %v", ws.Clock.Tick, sErr)
			}
			curActor := ws.Entities.Get(ws.ActiveActorID)
			if curActor == nil || !curActor.Alive {
				break
			}
		}
		m.syncActiveTimelineHead()
		if ws.Clock.Tick <= prevTick {
			t.Fatalf("soak made zero tick progress at tick=%d turn=%d gen=%d interrupts=%d end=%v",
				ws.Clock.Tick, turn, gen, len(ws.PendingInterrupts), m.HasModal("end_screen"))
		}
		turn++
		if turn%5 == 0 {
			m.ActiveTab = Tab(turn % 8)
			_ = ansi.Strip(m.View())
		}
	}

	if gen < 3 || gen2ID == 0 || gen3ID == 0 || ws.Clock.Tick < 3600 || lastGen1Tick == 0 {
		t.Fatalf("expected >=3 generations and >=3600 ticks, got gen=%d gen2=%d gen3=%d tick=%d", gen, gen2ID, gen3ID, ws.Clock.Tick)
	}
	if gotCache := m.snapCache.TotalBytes(); gotCache > defaultSnapshotCacheMaxBytes {
		t.Fatalf("snapCache exceeded cap: %d > %d", gotCache, defaultSnapshotCacheMaxBytes)
	}
	if len(ws.Chronicle) > 420 {
		t.Fatalf("expected pruned live Chronicle <= 420 entries, got %d", len(ws.Chronicle))
	}
	if err := store.FlushAsyncKeyframes(); err != nil {
		t.Fatalf("FlushAsyncKeyframes: %v", err)
	}

	gen1Archived, err := store.QueryActorChronicle(ctx, m.ActiveTimelineID, gen1ID, 0)
	if err != nil {
		t.Fatalf("QueryActorChronicle(gen1): %v", err)
	}
	if len(gen1Archived) < 260 {
		t.Fatalf("expected all 260+ Gen1 chronicle entries archived in SQLite despite RAM prune, got %d", len(gen1Archived))
	}
	book := m.Engine.QueryLifeBook("en")
	if book.TotalEvents == 0 {
		t.Fatal("expected non-empty LifeBook DTO for final generation")
	}

	runtime.GC()
	var msAfter runtime.MemStats
	runtime.ReadMemStats(&msAfter)
	heapDelta := int64(msAfter.HeapAlloc) - int64(msBefore.HeapAlloc)
	if heapDelta >= 25<<20 {
		t.Fatalf("3-generation heap growth too high: delta=%d bytes (>= 25 MiB) before=%d after=%d",
			heapDelta, msBefore.HeapAlloc, msAfter.HeapAlloc)
	}
}

func BenchmarkWrapPlainCache(b *testing.B) {
	sample := "Deterministic global macroeconomic and personal life simulation chronicle entry wrapping repeatedly across fixed terminal column widths."
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		lines := WrapPlain(sample, 44)
		if len(lines) == 0 {
			b.Fatal("empty wrap output")
		}
	}
}

package sim_test

import (
	"context"
	"strings"
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV2220TypologyQueriesMyGrainAndLifeAlbum(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	eng, err := sim.NewPlayableModernEngine(222099, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:        modern.LaunchModeCustomBirth,
		CountryISO3: "USA",
		CityDefID:   "modern:city:nyc",
		StartingAge: 28,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if sim.SimVersion != "2.22.0" && sim.SimVersion != "2.23.0" && sim.SimVersion != "2.23.1" && sim.SimVersion != "2.23.2" && sim.SimVersion != "3.0.0" && sim.SimVersion != "3.1.0" && sim.SimVersion != "3.1.1" && sim.SimVersion != "3.2.0" && sim.SimVersion != "3.2.2" && sim.SimVersion != "4.0.0" && sim.SimVersion != "4.1.0" && sim.SimVersion != "4.2.0" && sim.SimVersion != "4.3.0" && sim.SimVersion != "4.4.0" && sim.SimVersion != "4.5.0" && sim.SimVersion != "4.6.0" && sim.SimVersion != "4.7.0" && sim.SimVersion != "4.8.0" && sim.SimVersion != "4.8.1" && sim.SimVersion != "5.0.0" {
		t.Fatalf("SimVersion = %q, want 2.22.0..5.0.0", sim.SimVersion)
	}

	// 1. QueryTypology EN + RU.
	tvEN := eng.QueryTypology("en")
	tvRU := eng.QueryTypology("ru")
	if len(tvEN.ArchetypeCode) != 4 || tvEN.ArchetypeName == "" || tvRU.ArchetypeName == "" {
		t.Fatalf("invalid QueryTypology: EN=%+v RU=%+v", tvEN, tvRU)
	}
	if len(tvEN.AxisRows) != 4 || !strings.Contains(tvEN.EmblemSVGDark, `viewBox="0 0 120 120"`) || len(tvEN.EmblemSVGDark) >= 1400 {
		t.Fatalf("invalid typology emblem/axes: len(rows)=%d len(svg)=%d", len(tvEN.AxisRows), len(tvEN.EmblemSVGDark))
	}
	if pairs := eng.QueryAspirationPairs("en"); len(pairs) != 10 {
		t.Fatalf("want 10 aspiration pairs, got %d", len(pairs))
	}

	// 2. Archive + FitAndSaveAspirationProfile + QueryMyGrain + Village Diorama pagination.
	archive, err := sim.OpenTimelineArchive(ctx, t.TempDir())
	if err != nil {
		t.Fatalf("OpenTimelineArchive: %v", err)
	}
	defer func() { _ = archive.Close() }()

	asp, err := eng.FitAndSaveAspirationProfile(ctx, archive, "en", []int{1, 1, -1, 1, 1, 0, -1, -1, 1, 1})
	if err != nil {
		t.Fatalf("FitAndSaveAspirationProfile: %v", err)
	}
	if asp == nil || len(asp.ArchetypeCode) != 4 || asp.DeltaNarrative == "" || !strings.Contains(asp.DualEmblemSVG, "stroke-dasharray") {
		t.Fatalf("unexpected aspiration DTO: %+v", asp)
	}
	tvWithAsp := eng.QueryTypologyWithArchive(ctx, archive, "ru")
	if tvWithAsp.Aspiration == nil || tvWithAsp.Aspiration.ArchetypeCode != asp.ArchetypeCode {
		t.Fatalf("expected persisted aspiration loaded in QueryTypologyWithArchive, got %+v", tvWithAsp.Aspiration)
	}

	// Record 3 lives in Hall of Fame (including BuildHallOfFameRecord).
	rec1 := eng.BuildHallOfFameRecord("tl_1", "retired")
	if len(rec1.ArchetypeID) != 4 {
		t.Fatalf("expected 4-char ArchetypeID on BuildHallOfFameRecord, got %+v", rec1)
	}
	if err := archive.UpsertHallOfFame(ctx, rec1); err != nil {
		t.Fatalf("UpsertHallOfFame 1: %v", err)
	}
	_ = archive.UpsertHallOfFame(ctx, sim.HallOfFameRecord{
		ID: "hof_2", TimelineID: "tl_2", ActorEntityID: 55,
		FullNameEN: "Sora Sato", FullNameRU: "Сора Сато",
		BirthCountryISO3: "JPN", FinalCountryISO3: "DEU",
		BirthYear: 1982, EndYear: 2064, AgeYears: 82, Outcome: "deceased",
		LaunchMode: "random_birth", DynastyGeneration: 2,
		PeakNetWorthUSD: 150_000_000, AxisHorizon: 70, AxisVenture: 45, AxisDevotion: 60, AxisPurpose: 40,
		ArchetypeID: "GBAC", ArchivedAt: 1700000200,
	})
	_ = archive.UpsertHallOfFame(ctx, sim.HallOfFameRecord{
		ID: "hof_3", TimelineID: "tl_3", ActorEntityID: 56,
		FullNameEN: "Ivan Roots", FullNameRU: "Иван Корни",
		BirthCountryISO3: "RUS", FinalCountryISO3: "RUS",
		BirthYear: 1965, EndYear: 2040, AgeYears: 75, Outcome: "deceased",
		LaunchMode: "random_birth", DynastyGeneration: 1,
		PeakNetWorthUSD: 30_000_000, AxisHorizon: -75, AxisVenture: -40, AxisDevotion: -55, AxisPurpose: 50,
		ArchetypeID: "RSKC", ArchivedAt: 1700000300,
	})

	grain := eng.QueryMyGrain(ctx, archive, "en", 0, 20)
	if grain.TotalLives != 3 || len(grain.VillagePlots) != 3 || len(grain.Sparkline) != 3 {
		t.Fatalf("unexpected QueryMyGrain: total=%d plots=%d spark=%d", grain.TotalLives, len(grain.VillagePlots), len(grain.Sparkline))
	}
	if grain.CentroidArchetype == "" || grain.ConsistencyBand == "" || grain.SignaturePoleLabel == "" {
		t.Fatalf("missing My Grain labels: %+v", grain)
	}

	// 3. QueryLifeAlbumWithArchive covers chapters, migration, curves, family tree, and typology.
	album := eng.QueryLifeAlbumWithArchive(ctx, archive, "en")
	if album.FullName == "" || len(album.Curves) == 0 || len(album.FamilyNodes) == 0 || album.Typology.Aspiration == nil {
		t.Fatalf("incomplete LifeAlbumView: %+v", album)
	}

	// 4. Fog-of-Discovery NPC typology tiers (0 / 1 / 2 / 3) & Death Farewells.
	npcPC := modern.PersonComponent{Typology: [4]int8{65, -35, 50, 75}}
	if p0 := eng.ProjectNPCTypology("en", npcPC, 10, false, false); p0.FogTier != 0 || p0.Badge != "" || p0.ArchetypeCode != "" {
		t.Fatalf("expected fog tier 0 hidden, got %+v", p0)
	}
	if p1 := eng.ProjectNPCTypology("en", npcPC, 30, false, false); p1.FogTier != 1 || p1.Badge != "" || len(p1.Axes) != 4 {
		t.Fatalf("expected fog tier 1 partial axis only, got %+v", p1)
	}
	if p2 := eng.ProjectNPCTypology("en", npcPC, 55, false, false); p2.FogTier != 2 || p2.Badge == "" || p2.ArchetypeCode != "" {
		t.Fatalf("expected fog tier 2 badge without archetype, got %+v", p2)
	}
	if p3 := eng.ProjectNPCTypology("en", npcPC, 78, false, false); p3.FogTier != 3 || p3.ArchetypeCode != "GSAC" || p3.ArchetypeName == "" {
		t.Fatalf("expected fog tier 3 full GSAC reveal, got %+v", p3)
	}

	// Exercise delta narrative across all 8 directional branches + aligned.
	deltaCases := [][2][4]int8{
		{{0, 0, 0, 0}, {5, -5, 5, -5}},
		{{-40, 0, 0, 0}, {40, 0, 0, 0}},
		{{40, 0, 0, 0}, {-40, 0, 0, 0}},
		{{0, -40, 0, 0}, {0, 40, 0, 0}},
		{{0, 40, 0, 0}, {0, -40, 0, 0}},
		{{0, 0, -40, 0}, {0, 0, 40, 0}},
		{{0, 0, 40, 0}, {0, 0, -40, 0}},
		{{0, 0, 0, -40}, {0, 0, 0, 40}},
		{{0, 0, 0, 40}, {0, 0, 0, -40}},
	}
	for _, tc := range deltaCases {
		if msg := eng.ComputeDeltaNarrative("en", tc[0], tc[1]); msg == "" {
			t.Fatalf("empty delta narrative for %v -> %v", tc[0], tc[1])
		}
	}

	// Wire generic view fallback for query.typology.
	gv, err := eng.WireQueryGenericView("en", "query.typology", nil)
	if err != nil || gv.View != "query.typology" || len(gv.Items) != 4 {
		t.Fatalf("WireQueryGenericView(query.typology): err=%v gv=%+v", err, gv)
	}
}

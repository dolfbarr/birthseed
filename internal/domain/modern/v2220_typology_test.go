package modern_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestV2220TypologyOmitZeroJSONCompat(t *testing.T) {
	t.Parallel()
	pc := modern.PersonComponent{FullNameEN: "Legacy Person", AgeYears: 30}
	raw, err := json.Marshal(pc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), `"typology"`) {
		t.Fatalf("expected zero Typology omitted via omitzero, got %s", string(raw))
	}
	pc.Typology = [4]int8{-40, 20, 55, 10}
	raw2, err := json.Marshal(pc)
	if err != nil {
		t.Fatalf("marshal non-zero: %v", err)
	}
	if !strings.Contains(string(raw2), `"typology":[-40,20,55,10]`) {
		t.Fatalf("expected compact [4]int8 typology in JSON, got %s", string(raw2))
	}
}

func TestV2220All16ArchetypesAndBadge(t *testing.T) {
	t.Parallel()
	all := modern.AllArchetypes()
	if len(all) != 16 {
		t.Fatalf("want 16 archetypes, got %d", len(all))
	}
	seen := make(map[string]bool, 16)
	signs := []int8{-60, 60}
	for _, h := range signs {
		for _, v := range signs {
			for _, d := range signs {
				for _, p := range signs {
					vec := [4]int8{h, v, d, p}
					def := modern.ArchetypeFor(vec)
					if seen[def.Code] {
						t.Fatalf("duplicate archetype code %s", def.Code)
					}
					seen[def.Code] = true
					if modern.ArchetypeByCode(def.Code).Code != def.Code {
						t.Fatalf("ArchetypeByCode(%s) mismatch", def.Code)
					}
					badge := modern.TypologyTUIBadge(vec)
					if utf8.RuneCountInString(badge) != 3 {
						t.Fatalf("badge %q for %s has %d runes, want 3", badge, def.Code, utf8.RuneCountInString(badge))
					}
				}
			}
		}
	}
	if len(seen) != 16 {
		t.Fatalf("expected all 16 archetypes reachable, got %d", len(seen))
	}
	if modern.ArchetypeByCode("UNKNOWN").Code != "RSKM" {
		t.Fatalf("expected RSKM fallback for unknown code")
	}
}

func TestV2220EmblemPaletteWCAGAndSVGSize(t *testing.T) {
	t.Parallel()
	vectors := [][4]int8{
		{-80, -70, -60, -75},
		{-80, 70, -60, 75},
		{80, -70, 60, -75},
		{80, 70, 60, 75},
		{1, 0, 0, 0},
		{100, 100, 100, 100},
		{-100, -100, -100, -100},
	}
	asp := [4]int8{55, 40, -35, 65}
	for _, v := range vectors {
		pal := modern.ComputeTypologyPalette(v)
		if r := modern.WCAGContrastRatio(pal.DarkPrimary, "#0b1120"); r < 7.5 {
			t.Fatalf("dark primary %s for %v contrast %.2f < 7.5", pal.DarkPrimary, v, r)
		}
		if r := modern.WCAGContrastRatio(pal.DarkAccent, "#0b1120"); r < 7.5 {
			t.Fatalf("dark accent %s for %v contrast %.2f < 7.5", pal.DarkAccent, v, r)
		}
		if r := modern.WCAGContrastRatio(pal.LightPrimary, "#f8fafc"); r < 6.0 {
			t.Fatalf("light primary %s for %v contrast %.2f < 6.0", pal.LightPrimary, v, r)
		}
		if r := modern.WCAGContrastRatio(pal.LightAccent, "#f8fafc"); r < 6.0 {
			t.Fatalf("light accent %s for %v contrast %.2f < 6.0", pal.LightAccent, v, r)
		}

		svg := modern.BuildTypologyEmblemSVG(v, nil, true)
		if len(svg) >= 1400 {
			t.Fatalf("standalone SVG for %v length %d >= 1400 bytes", v, len(svg))
		}
		if !strings.Contains(svg, `viewBox="0 0 120 120"`) || !strings.Contains(svg, `<use href="#tp"`) {
			t.Fatalf("SVG missing viewBox or <use> instancing: %s", svg)
		}
		svgDual := modern.BuildTypologyEmblemSVG(v, &asp, false)
		if !strings.Contains(svgDual, `stroke-dasharray="3 2"`) {
			t.Fatalf("expected dashed Aspired ghost polygon in dual SVG")
		}
	}
}

func TestV2220LiveTypologyInheritanceDriftAndCompatibility(t *testing.T) {
	t.Parallel()
	comps := kernel.NewComponentRegistry()
	if err := modern.RegisterAll(comps); err != nil {
		t.Fatalf("RegisterAll: %v", err)
	}
	ws := kernel.NewWorldState(22201, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{{ID: "usd", Symbol: "$", BaseFX: 1.0}}, 1, 2, 3)

	birthCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	farCity := ws.Entities.Add(kernel.Entity{Kind: kernel.KindCity, Alive: true})
	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	pc := modern.PersonComponent{
		AgeYears:               45,
		BirthCityID:            birthCity.ID,
		ResidenceCityID:        farCity.ID,
		VisitedISO3s:           []string{"USA", "DEU", "JPN", "SGP", "FRA", "BRA"},
		CitizenshipISO3s:       []string{"USA", "DEU"},
		B2AchievedLangs:        []string{"de", "ja"},
		WHVMonthsAbroad:        12,
		AngelInvestments:       []modern.AngelInvestment{{ID: "a1"}, {ID: "a2"}},
		Patents:                []modern.PatentRecord{{ID: "p1"}, {ID: "p2"}},
		PublicationsCount:      5,
		TotalCharityDonatedUSD: 25_000_000,
		CharityDonationCount:   6,
		Foundation:             &modern.PrivateFoundationAccount{ID: "f1", Focus: "arts"},
		VotesCastCount:         6,
		Traits:                 []string{"curious", "ambitious", "creative"},
		Innate:                 modern.InnateAttributes{Intellect: 16, Willpower: 16, Charisma: 14, Physique: 12, Luck: 14},
	}
	_ = kernel.SetComponent(actor, comps, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, comps, modern.CompCareer, modern.CareerComponent{Rung: 5, TenureMonths: 24})
	_ = kernel.SetComponent(actor, comps, modern.CompCreative, modern.CreativeStudioComponent{
		Catalog: []modern.CreativeWorkRecord{{ID: "w1", AwardTier: "gold"}, {ID: "w2", AwardTier: "silver"}},
	})

	vec := modern.ComputeLiveTypology(ws, comps, actor.ID)
	if vec[modern.AxisHorizon] <= 20 || vec[modern.AxisVenture] <= 20 || vec[modern.AxisDevotion] <= 20 || vec[modern.AxisPurpose] <= 10 {
		t.Fatalf("expected GBAC profile for global bold ambitious civic-creative actor, got %v (%s)", vec, modern.ArchetypeCode(vec))
	}
	if modern.ArchetypeCode(vec) != "GBAC" {
		t.Fatalf("expected GBAC archetype, got %s", modern.ArchetypeCode(vec))
	}

	// EnsurePersonTypology is idempotent and non-zero.
	var blank modern.PersonComponent
	if !modern.EnsurePersonTypology(&blank) {
		t.Fatal("expected EnsurePersonTypology to populate zero typology")
	}
	if modern.EnsurePersonTypology(&blank) {
		t.Fatal("expected second EnsurePersonTypology to be no-op")
	}

	// Inheritance blends 45% parental midpoint + 55% child prior.
	pA := &modern.PersonComponent{Typology: [4]int8{80, 60, 70, 50}}
	pB := &modern.PersonComponent{Typology: [4]int8{60, 40, 50, 30}}
	childVec := modern.InheritChildTypology(pA, pB, modern.PersonComponent{Traits: []string{"curious"}})
	if childVec[modern.AxisHorizon] <= 0 {
		t.Fatalf("expected inherited child Horizon > 0 from global parents, got %v", childVec)
	}

	// Generational contrast detection >= 85.
	if axis := modern.GenerationalContrastAxis([4]int8{-70, 0, 0, 0}, [4]int8{30, 0, 0, 0}); axis != modern.AxisHorizon {
		t.Fatalf("expected AxisHorizon contrast, got %d", axis)
	}
	if axis := modern.GenerationalContrastAxis([4]int8{-40, 0, 0, 0}, [4]int8{30, 0, 0, 0}); axis != -1 {
		t.Fatalf("expected no contrast below 85, got %d", axis)
	}

	// Factor 8 TypologyCompatibilityDelta bounds [-12, +12] + Venture complementarity.
	best := modern.TypologyCompatibilityDelta([4]int8{50, 10, 50, 50}, [4]int8{50, 40, 50, 50})
	if best != 12.0 {
		t.Fatalf("expected max +12.0 for aligned + complementary Venture (Δ=30), got %.2f", best)
	}
	worst := modern.TypologyCompatibilityDelta([4]int8{-100, -100, -100, -100}, [4]int8{100, 100, 100, 100})
	if worst != -12.0 {
		t.Fatalf("expected min -12.0 for opposite extremes, got %.2f", worst)
	}
	sameV := modern.TypologyCompatibilityDelta([4]int8{0, 0, 0, 0}, [4]int8{0, 0, 0, 0})
	compV := modern.TypologyCompatibilityDelta([4]int8{0, 0, 0, 0}, [4]int8{0, 30, 0, 0})
	extrV := modern.TypologyCompatibilityDelta([4]int8{0, -50, 0, 0}, [4]int8{0, 50, 0, 0})
	if !(compV > sameV && sameV > extrV) {
		t.Fatalf("expected mild Venture complementarity > identical > extreme clash: comp=%v same=%v extr=%v", compV, sameV, extrV)
	}

	// NPC decision modulators stay within spec bounds.
	rootedMod := modern.ComputeNPCDecisionModulators([4]int8{-100, -100, -100, -100})
	globalMod := modern.ComputeNPCDecisionModulators([4]int8{100, 100, 100, 100})
	if rootedMod.DomesticRelocSplit < 0.90 || globalMod.DomesticRelocSplit > 0.36 {
		t.Fatalf("DomesticRelocSplit out of bounds: rooted=%.2f global=%.2f", rootedMod.DomesticRelocSplit, globalMod.DomesticRelocSplit)
	}
	if globalMod.VentureInviteMult <= rootedMod.VentureInviteMult {
		t.Fatalf("expected Bold VentureInviteMult > Steadfast")
	}

	// Annual NPC drift stays bounded within ±3 per axis.
	npcEnt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	npcPC := modern.PersonComponent{AgeYears: 35, BirthCityID: birthCity.ID, ResidenceCityID: farCity.ID, Typology: [4]int8{10, 10, 10, 10}, Traits: []string{"ambitious", "creative"}}
	before := npcPC.Typology
	modern.ApplyAnnualNPCTypologyDrift(ws, npcEnt, &npcPC, modern.CareerComponent{Rung: 4}, true)
	for i := 0; i < 4; i++ {
		d := int(npcPC.Typology[i]) - int(before[i])
		if d < -3 || d > 3 {
			t.Fatalf("annual NPC drift axis %d = %d exceeds ±3", i, d)
		}
	}
}

func TestV2220BradleyTerryAndMyGrain(t *testing.T) {
	t.Parallel()
	if len(modern.AspirationPairs()) != 10 {
		t.Fatalf("expected 10 D-optimal aspiration pairs")
	}

	start := time.Now()
	allRight := modern.FitBradleyTerryAspiration([]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1})
	elapsed := time.Since(start)
	if elapsed > 10*time.Millisecond {
		t.Fatalf("Bradley-Terry fit took %v, expected < 10ms", elapsed)
	}
	if allRight[modern.AxisHorizon] <= 30 || allRight[modern.AxisPurpose] <= 30 {
		t.Fatalf("expected strong positive Horizon/Purpose on all-right picks, got %v", allRight)
	}
	allLeft := modern.FitBradleyTerryAspiration([]int{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1})
	if allLeft[modern.AxisHorizon] >= -30 || allLeft[modern.AxisPurpose] >= -30 {
		t.Fatalf("expected strong negative Horizon/Purpose on all-left picks, got %v", allLeft)
	}
	neutral := modern.FitBradleyTerryAspiration([]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	if neutral != ([4]int8{0, 0, 0, 0}) {
		t.Fatalf("expected zero vector on all-neutral picks, got %v", neutral)
	}

	// My Grain: steadfast vs protean + 20-life sparkline cap.
	var steadfast []modern.GrainLifeInput
	for i := 0; i < 25; i++ {
		steadfast = append(steadfast, modern.GrainLifeInput{
			ID:         "life",
			FullName:   "Tester",
			AgeYears:   75,
			Typology:   [4]int8{-60, -40, -50, 30},
			ArchivedAt: int64(1000 + i),
		})
	}
	gStead := modern.ComputeMyGrain(steadfast)
	if gStead.ConsistencyBandKey != "steadfast_grain" || gStead.CentroidArchetype != "RSKC" {
		t.Fatalf("expected steadfast_grain RSKC, got %+v", gStead)
	}
	if len(gStead.Sparkline) != 20 {
		t.Fatalf("expected sparkline capped at 20 lives, got %d", len(gStead.Sparkline))
	}

	protean := []modern.GrainLifeInput{
		{ID: "a", AgeYears: 70, Typology: [4]int8{-90, -90, -90, -90}, ArchivedAt: 1},
		{ID: "b", AgeYears: 70, Typology: [4]int8{90, 90, 90, 90}, ArchivedAt: 2},
	}
	gProt := modern.ComputeMyGrain(protean)
	if gProt.ConsistencyBandKey != "protean_explorer" {
		t.Fatalf("expected protean_explorer for polar opposites, got %+v", gProt)
	}
}

func TestV2220ParityVectorDump(t *testing.T) {
	t.Parallel()
	vectors := [][4]int8{
		{-80, -70, -60, -75},
		{-80, 70, -60, 75},
		{80, -70, 60, -75},
		{80, 70, 60, 75},
		{1, 0, 0, 0},
		{100, 100, 100, 100},
		{-100, -100, -100, -100},
		{42, -18, 65, 33},
	}
	for _, v := range vectors {
		pal := modern.ComputeTypologyPalette(v)
		t.Logf("PARITY_VECTOR %d,%d,%d,%d %s %s %s %s",
			v[0], v[1], v[2], v[3],
			pal.DarkPrimary, pal.DarkAccent, pal.LightPrimary, pal.LightAccent)
	}
}

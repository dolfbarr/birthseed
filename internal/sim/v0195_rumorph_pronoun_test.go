package sim_test

import (
	"errors"
	"strings"
	"testing"

	"worldline/internal/domain/modern"
	"worldline/internal/i18n"
	"worldline/internal/kernel"
	"worldline/internal/sim"
)

func TestV0195CmdSetPronounPolicyAndLifeReviewRender(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19501, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode:                modern.LaunchModeCustomBirth,
		StartingAge:         28,
		CountryISO3:         "DEU",
		CityDefID:           "modern:city:berlin",
		StartingCashUSD:     5_000_000,
		BiologicalSex:       modern.BioSexMale,
		GenderIdentity:      modern.GenderMan,
		RomanticOrientation: modern.OrientHetero,
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	ws := eng.State
	if _, err := eng.Advance(12); err != nil {
		t.Fatalf("Advance(12): %v", err)
	}
	tick12 := ws.Clock.Tick
	ws.AppendChronicle(kernel.ChronicleEntry{
		Tick:     tick12,
		Seq:      ws.NextEventSeq(),
		ActorID:  ws.ActiveActorID,
		Category: "career",
		Text: kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{
			"Age": kernel.IntParam(65),
		}),
	})

	if _, err := eng.Advance(12); err != nil {
		t.Fatalf("Advance(12) second: %v", err)
	}
	mustApply(t, eng, sim.CmdTransitionStep, sim.TransitionStepPayload{
		Step:         "social",
		TargetGender: modern.GenderWoman,
	})

	// 1. Default PronounPolicy is "current".
	ovDef := eng.QueryIdentityOverview("ru")
	if ovDef.PronounPolicy != "current" || ovDef.PronounPolicyLabel == "" {
		t.Fatalf("expected default PronounPolicy 'current', got %+v", ovDef)
	}

	// 2. CommandDurationMonths == 0, valid Preview, invalid policy rejected with ErrInvalidCommand.
	histRaw, _ := sim.MarshalPayload(sim.SetPronounPolicyPayload{Policy: "historical"})
	histEnv := kernel.CommandEnvelope{Type: sim.CmdSetPronounPolicy, Payload: histRaw}
	if dur := eng.CommandDurationMonths(histEnv); dur != 0 {
		t.Fatalf("expected 0 duration for CmdSetPronounPolicy, got %d", dur)
	}
	prev := eng.Preview("ru", histEnv)
	if !prev.Valid || prev.Odds == nil || !prev.Odds.Deterministic || len(prev.GuaranteedDeltas) == 0 {
		t.Fatalf("expected valid deterministic Preview for CmdSetPronounPolicy, got %+v", prev)
	}
	badRaw, _ := sim.MarshalPayload(sim.SetPronounPolicyPayload{Policy: "invalid_mode"})
	if _, bErr := eng.Apply(kernel.CommandEnvelope{Type: sim.CmdSetPronounPolicy, Payload: badRaw}); !errors.Is(bErr, sim.ErrInvalidCommand) {
		t.Fatalf("expected ErrInvalidCommand for bogus policy, got %v", bErr)
	}

	// 3. Default "current" renders tick-12 retired entry using current identity (feminine) in LifeReview & ExportDossierMarkdown.
	lrCur, err := eng.BuildLifeReviewView("ru")
	if err != nil {
		t.Fatalf("BuildLifeReviewView cur: %v", err)
	}
	var foundCur bool
	for _, row := range lrCur.Highlights {
		if strings.Contains(row.Text, "Вышла на пенсию в 65 лет") {
			foundCur = true
		}
	}
	if !foundCur {
		t.Fatalf("expected current policy to render feminine tick-12 in Highlights: %+v", lrCur.Highlights)
	}
	mdCur, err := eng.ExportDossierMarkdown("ru")
	if err != nil {
		t.Fatalf("ExportDossierMarkdown cur: %v", err)
	}
	if !strings.Contains(mdCur, "Вышла на пенсию в 65 лет") {
		t.Fatalf("expected current policy in ExportDossierMarkdown, missing feminine phrase:\n%s", mdCur)
	}

	// 4. Switching to "historical" via CmdSetPronounPolicy renders tick-12 as masculine across LifeReview & ExportDossierMarkdown.
	mustApply(t, eng, sim.CmdSetPronounPolicy, sim.SetPronounPolicyPayload{Policy: "historical"})
	ovHist := eng.QueryIdentityOverview("ru")
	if ovHist.PronounPolicy != "historical" {
		t.Fatalf("expected PronounPolicy 'historical' after apply, got %+v", ovHist)
	}
	lrHist, err := eng.BuildLifeReviewView("ru")
	if err != nil {
		t.Fatalf("BuildLifeReviewView hist: %v", err)
	}
	var foundHist bool
	for _, row := range lrHist.Highlights {
		if strings.Contains(row.Text, "Вышел на пенсию в 65 лет") {
			foundHist = true
		}
	}
	if !foundHist {
		t.Fatalf("expected historical policy to render masculine tick-12 in Highlights: %+v", lrHist.Highlights)
	}
	mdHist, err := eng.ExportDossierMarkdown("ru")
	if err != nil {
		t.Fatalf("ExportDossierMarkdown hist: %v", err)
	}
	if !strings.Contains(mdHist, "Вышел на пенсию в 65 лет") {
		t.Fatalf("expected historical policy in ExportDossierMarkdown:\n%s", mdHist)
	}

	// 5. Switching back to "current" via CmdSetPronounPolicy retroactively flips back to feminine.
	mustApply(t, eng, sim.CmdSetPronounPolicy, sim.SetPronounPolicyPayload{Policy: "current"})
	mdCur2, err := eng.ExportDossierMarkdown("ru")
	if err != nil {
		t.Fatalf("ExportDossierMarkdown cur2: %v", err)
	}
	if !strings.Contains(mdCur2, "Вышла на пенсию в 65 лет") {
		t.Fatalf("expected switched-back current policy to render feminine:\n%s", mdCur2)
	}
}

func TestV0195LocalizedQuartersNoZeroDollarsAndCrimeBribeKeys(t *testing.T) {
	t.Parallel()

	eng, err := sim.NewPlayableModernEngine(19502, kernel.CadenceMonthly, sim.LaunchOptions{
		Mode: modern.LaunchModeCustomBirth, StartingAge: 25, CountryISO3: "RUS", CityDefID: "modern:city:moscow",
	})
	if err != nil {
		t.Fatalf("NewPlayableModernEngine: %v", err)
	}
	if _, err := eng.Advance(4); err != nil {
		t.Fatalf("Advance(4): %v", err)
	}
	eng.State.AppendChronicle(kernel.ChronicleEntry{
		Tick:     eng.State.Clock.Tick,
		Seq:      eng.State.NextEventSeq(),
		ActorID:  eng.State.ActiveActorID,
		Category: "career",
		Text:     kernel.NewTextRef("modern.chron.retired", map[string]kernel.ParamValue{"Age": kernel.IntParam(65)}),
	})

	hudRU := eng.QueryHUD("ru", "main")
	hudEN := eng.QueryHUD("en", "main")
	if !strings.Contains(hudRU.Date, "кв.)") || strings.Contains(hudRU.Date, "Q") {
		t.Fatalf("expected localized RU quarter in HUD Date, got %q", hudRU.Date)
	}
	if !strings.Contains(hudEN.Date, "(Q") {
		t.Fatalf("expected EN quarter in HUD Date, got %q", hudEN.Date)
	}
	lrRU, err := eng.BuildLifeReviewView("ru")
	if err != nil {
		t.Fatalf("BuildLifeReviewView: %v", err)
	}
	if len(lrRU.Highlights) == 0 || !strings.Contains(lrRU.Highlights[0].Date, "кв.)") {
		t.Fatalf("expected RU LifeReview highlight date with кв., got %+v", lrRU.Highlights)
	}

	// Zero "$0" strings anywhere in EN or RU locale catalogs.
	for _, lang := range []string{"en", "ru"} {
		for k, entry := range eng.Bundle.Catalog.Bundles[lang] {
			if strings.Contains(entry.Text, "$0") {
				t.Errorf("locale %s key %q contains prohibited '$0': %q", lang, k, entry.Text)
			}
			for cat, form := range entry.Forms {
				if strings.Contains(form, "$0") {
					t.Errorf("locale %s key %q form %q contains prohibited '$0': %q", lang, k, cat, form)
				}
			}
		}
	}

	// Crime bribe role keys use "modern.bribe.<role>" (never "modern.bribe_role.").
	for _, role := range modern.AllBribeRoles() {
		key := "modern.bribe." + role.ID
		for _, lang := range []string{"en", "ru"} {
			rendered := eng.RenderTextRef(lang, kernel.NewTextRef(key, nil))
			if rendered == "" || strings.Contains(rendered, "[missing:") || i18n.HasUnresolvedMarkers(rendered) {
				t.Fatalf("unlocalized %q for %s: %q", key, lang, rendered)
			}
		}
		badKey := "modern.bribe_role." + role.ID
		if _, _, ok := eng.Bundle.Catalog.Lookup("en", badKey); ok {
			t.Fatalf("unexpected legacy key %q present in catalog", badKey)
		}
	}
}

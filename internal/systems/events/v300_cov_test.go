package events

import (
	"testing"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

func TestApplyAmbientExtendedHooksCoverage(t *testing.T) {
	t.Parallel()

	reg := kernel.NewComponentRegistry()
	_ = modern.RegisterAll(reg)
	ws := kernel.NewWorldState(20263011, kernel.DefaultMonthlyCalendar(), []kernel.ResourceDef{
		{ID: "usd", Symbol: "$", BaseFX: 1.0},
	}, 1, 2, 3)
	bus := kernel.NewEventBus()

	actor := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = actor.ID
	pc := modern.PersonComponent{AgeYears: 30}
	_ = kernel.SetComponent(actor, reg, modern.CompPerson, pc)
	_ = kernel.SetComponent(actor, reg, modern.CompHealth, modern.HealthComponent{})

	friend := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	rel := ws.Graph.Add(kernel.Relation{From: actor.ID, To: friend.ID, Kind: kernel.RelFriend, Strength: 50})

	prop := ws.Entities.Add(kernel.Entity{Kind: kernel.KindProperty, Alive: true})
	_ = kernel.SetComponent(prop, reg, modern.CompProperty, modern.PropertyComponent{Condition: 0})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: prop.ID, Kind: kernel.RelOwns})

	biz := ws.Entities.Add(kernel.Entity{Kind: kernel.KindBusiness, Alive: true})
	_ = kernel.SetComponent(biz, reg, modern.CompFirm, modern.FirmComponent{Productivity: 0})
	ws.Graph.Add(kernel.Relation{From: actor.ID, To: biz.ID, Kind: kernel.RelOwns})

	ctx := &kernel.TickContext{State: ws, Bus: bus, Components: reg}

	// 1. Apply full ambient extended hooks: rel strength, relief shock, property, business, secret seed, tags, chronic, chain storylet.
	byID := map[string]modern.StoryletDef{
		"chained_followup": {
			ID:       "chained_followup",
			TitleKey: "t",
			BodyKey:  "b",
			Choices:  []modern.StoryletChoiceDef{{ID: "ok", LabelKey: "l"}},
		},
	}
	ch := modern.StoryletChoiceDef{
		ID:                     "full_hook",
		RelStrengthDelta:       10,
		EmitReliefShock:        "vacation",
		PropertyConditionDelta: -15,
		BusinessProdDelta:      0.20,
		SeedSecretKind:         "affair",
		SecretEvidenceDelta:    15,
		AddTags:                []string{"tag_a", "tag_b"},
		GrantChronicKind:       "hypertension",
		ChainStoryletID:        "chained_followup",
	}
	applyAmbientExtendedHooks(ctx, actor, &pc, ch, byID)

	if rel.Strength != 60 {
		t.Fatalf("expected rel.Strength=60, got %.1f", rel.Strength)
	}
	gotProp, _, _ := kernel.GetComponent[modern.PropertyComponent](prop, reg, modern.CompProperty)
	if gotProp.Condition != 85 {
		t.Fatalf("expected prop.Condition=85, got %.1f", gotProp.Condition)
	}
	gotBiz, _, _ := kernel.GetComponent[modern.FirmComponent](biz, reg, modern.CompFirm)
	if gotBiz.Productivity < 1.19 || gotBiz.Productivity > 1.21 {
		t.Fatalf("expected biz.Productivity=1.20, got %.2f", gotBiz.Productivity)
	}
	if !actor.Tags["tag_a"] || !actor.Tags["tag_b"] {
		t.Fatalf("expected tags added: %+v", actor.Tags)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, reg, modern.CompHealth)
	if _, ok := modern.HasChronic(&hc, "hypertension"); !ok {
		t.Fatal("expected chronic hypertension granted")
	}

	// 2. Apply second hook: remove tag + increase existing secret evidence without seeding new secret.
	ch2 := modern.StoryletChoiceDef{
		ID:                  "cleanup_hook",
		SecretEvidenceDelta: 10,
		RemoveTags:          []string{"tag_a"},
	}
	applyAmbientExtendedHooks(ctx, actor, &pc, ch2, byID)
	if actor.Tags["tag_a"] {
		t.Fatal("expected tag_a removed")
	}

	// 3. Exercise matchesStorylet precondition checks across manual, one-shot, incarcerated, retired, regions, ISO3s.
	evCtx := storyletEvalCtx{
		age:           30,
		iso3:          "USA",
		region:        "north_america",
		firedOneShots: []string{"already_fired"},
	}
	if matchesStorylet(modern.StoryletDef{ID: "s_manual", ManualTrigger: true}, evCtx) {
		t.Fatal("expected ManualTrigger rejection")
	}
	if matchesStorylet(modern.StoryletDef{ID: "already_fired", OneShot: true}, evCtx) {
		t.Fatal("expected OneShot rejection")
	}
	if matchesStorylet(modern.StoryletDef{ID: "s_jail", RequireIncarcerated: true}, evCtx) {
		t.Fatal("expected RequireIncarcerated rejection")
	}
	if matchesStorylet(modern.StoryletDef{ID: "s_ret", RequireRetired: true}, evCtx) {
		t.Fatal("expected RequireRetired rejection")
	}
	if matchesStorylet(modern.StoryletDef{ID: "s_reg", RequireRegions: []string{"europe"}}, evCtx) {
		t.Fatal("expected RequireRegions rejection")
	}
	if matchesStorylet(modern.StoryletDef{ID: "s_iso", RequireISO3s: []string{"JPN"}}, evCtx) {
		t.Fatal("expected RequireISO3s rejection")
	}
	if !matchesStorylet(modern.StoryletDef{ID: "s_ok", RequireRegions: []string{"north_america"}, RequireISO3s: []string{"USA"}}, evCtx) {
		t.Fatal("expected matching storylet")
	}
}

package sim

import (
	"cmp"
	"fmt"
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// ActionCategoryID identifies one of the 8 canonical Actions Hub domain categories.
type ActionCategoryID string

const (
	ActionCatCareer        ActionCategoryID = "career"
	ActionCatEducation     ActionCategoryID = "education"
	ActionCatWellness      ActionCategoryID = "wellness"
	ActionCatPeople        ActionCategoryID = "people"
	ActionCatHousingCredit ActionCategoryID = "housing_credit"
	ActionCatBusinessMoney ActionCategoryID = "business_money"
	ActionCatWorldCivic    ActionCategoryID = "world_civic"
	ActionCatSystem        ActionCategoryID = "system"
)

// ActionKind distinguishes simulation commands evaluated via Engine.Preview() from UI intents.
type ActionKind string

const (
	ActionKindCommand ActionKind = "command"
	ActionKindIntent  ActionKind = "intent"
)

// ActionHubContext supplies client selection cursors and active queue status without importing TUI packages.
type ActionHubContext struct {
	SelectedCareerDefID   string
	SelectedBusinessID    kernel.EntityID
	SelectedSectorID      string
	SelectedArchetype     string
	SelectedMarketID      kernel.EntityID
	SelectedBondCountryID kernel.EntityID
	SelectedContactID     kernel.EntityID
	SelectedCityID        kernel.EntityID
	SelectedItemDefID     string
	SelectedOwnedItemID   kernel.EntityID
	SelectedPropertyID    kernel.EntityID
	IsSandbox             bool
	QueuedCommandTypes    map[string]int
}

// ActionSpec defines one registered Actions Hub entry emitted by an ActionProvider.
type ActionSpec struct {
	ID              string
	Category        ActionCategoryID
	Order           int
	Kind            ActionKind
	Title           string
	Subtitle        string
	Keywords        string
	Shortcut        string
	Command         *kernel.CommandEnvelope
	IntentID        string
	SandboxOnly     bool
	MinAge          int
	OverrideBlocked *ActionBlockedError
}

// ActionProvider emits domain action specs for QueryActionsHub.
type ActionProvider func(e *Engine, lang string, ctx ActionHubContext) []ActionSpec

type registeredActionProvider struct {
	id       string
	order    int
	provider ActionProvider
}

// ActionRowView is a fully evaluated, localized row ready for rendering in the Actions Hub.
type ActionRowView struct {
	ID             string
	Category       ActionCategoryID
	Kind           ActionKind
	Title          string
	Subtitle       string
	Keywords       string
	Shortcut       string
	Status         wire.ActionAvailabilityStatus
	BadgeText      string
	BlockReason    string
	CostText       string
	MinAge         int
	DurationMonths int
	Command        *kernel.CommandEnvelope
	IntentID       string
}

// ActionCategoryView represents one Actions Hub category with its evaluated action rows.
type ActionCategoryView struct {
	ID           ActionCategoryID
	Index        int // 1..8
	Title        string
	CompactTitle string
	ReadyCount   int
	Actions      []ActionRowView
}

// ActionsHubView is the complete read-only projection of all 8 categories and evaluated actions.
type ActionsHubView struct {
	Categories []ActionCategoryView
}

type actionCatMeta struct {
	id        ActionCategoryID
	titleEN   string
	titleRU   string
	compactEN string
	compactRU string
}

var canonicalActionCategories = []actionCatMeta{
	{ActionCatCareer, "Career & Hustles", "Карьера и работа", "Career", "Карьера"},
	{ActionCatEducation, "Education & Skills", "Учёба и навыки", "Edu", "Учёба"},
	{ActionCatWellness, "Wellness & Life", "Здоровье и быт", "Well", "Быт"},
	{ActionCatPeople, "People & Family", "Люди и семья", "People", "Люди"},
	{ActionCatHousingCredit, "Housing, Credit & Shop", "Жильё, кредиты и магазин", "Housing", "Жильё"},
	{ActionCatBusinessMoney, "Business & Money", "Бизнес и деньги", "Biz", "Бизнес"},
	{ActionCatWorldCivic, "World & Civic", "Мир и право", "World", "Мир"},
	{ActionCatSystem, "System & Tools", "Система", "System", "Система"},
}

// RegisterActionProvider registers (or replaces by id) an Actions Hub provider in deterministic order.
func (e *Engine) RegisterActionProvider(id string, p ActionProvider) {
	if e == nil || id == "" || p == nil {
		return
	}
	for i := range e.actionProviders {
		if e.actionProviders[i].id == id {
			e.actionProviders[i].provider = p
			return
		}
	}
	e.actionProviders = append(e.actionProviders, registeredActionProvider{
		id:       id,
		order:    len(e.actionProviders),
		provider: p,
	})
}

// QueryActionsHub evaluates all registered ActionProviders strictly read-only via Engine.Preview() (zero RNG touch).
func (e *Engine) QueryActionsHub(lang string, ctx ActionHubContext) ActionsHubView {
	if lang != "ru" {
		lang = "en"
	}
	ru := lang == "ru"
	pick := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}

	var actorAge int
	var isSandbox bool
	if e != nil && e.State != nil {
		if actor := e.State.Entities.Get(e.State.ActiveActorID); actor != nil {
			if pc, ok, _ := kernel.GetComponent[modern.PersonComponent](actor, e.Components, modern.CompPerson); ok {
				actorAge = pc.AgeYears
				isSandbox = pc.Mode == modern.LaunchModeCustomBirth && !e.IsIronman()
			}
		}
	}
	if ctx.IsSandbox {
		isSandbox = true
	}

	cats := make([]ActionCategoryView, len(canonicalActionCategories))
	catIdx := make(map[ActionCategoryID]int, len(canonicalActionCategories))
	for i, cm := range canonicalActionCategories {
		catIdx[cm.id] = i
		cats[i] = ActionCategoryView{
			ID:           cm.id,
			Index:        i + 1,
			Title:        pick(cm.titleEN, cm.titleRU),
			CompactTitle: pick(cm.compactEN, cm.compactRU),
		}
	}

	var allSpecs []ActionSpec
	for _, rp := range e.actionProviders {
		allSpecs = append(allSpecs, rp.provider(e, lang, ctx)...)
	}

	byCat := make([][]ActionSpec, len(cats))
	for _, sp := range allSpecs {
		idx, ok := catIdx[sp.Category]
		if !ok {
			continue
		}
		byCat[idx] = append(byCat[idx], sp)
	}

	for i := range byCat {
		slices.SortFunc(byCat[i], func(a, b ActionSpec) int {
			if n := cmp.Compare(a.Order, b.Order); n != 0 {
				return n
			}
			return cmp.Compare(a.ID, b.ID)
		})
		rows := make([]ActionRowView, 0, len(byCat[i]))
		for _, sp := range byCat[i] {
			row := e.evaluateActionSpec(lang, sp, ctx, actorAge, isSandbox)
			if row.Status == wire.ActionStatusReady {
				cats[i].ReadyCount++
			}
			rows = append(rows, row)
		}
		cats[i].Actions = rows
	}
	return ActionsHubView{Categories: cats}
}

func (e *Engine) evaluateActionSpec(lang string, sp ActionSpec, ctx ActionHubContext, actorAge int, isSandbox bool) ActionRowView {
	ru := lang == "ru"
	row := ActionRowView{
		ID:       sp.ID,
		Category: sp.Category,
		Kind:     sp.Kind,
		Title:    sp.Title,
		Subtitle: sp.Subtitle,
		Keywords: sp.Keywords,
		Shortcut: sp.Shortcut,
		MinAge:   sp.MinAge,
		Command:  sp.Command,
		IntentID: sp.IntentID,
	}

	if sp.OverrideBlocked != nil {
		st, badge, cost := e.formatActionBlockedMeta(lang, sp.OverrideBlocked)
		row.Status = st
		row.BadgeText = badge
		row.CostText = cost
		if sp.OverrideBlocked.MinAge > 0 {
			row.MinAge = sp.OverrideBlocked.MinAge
		}
		row.BlockReason = e.FormatCommandError(lang, sp.OverrideBlocked)
		return row
	}

	if sp.Kind == ActionKindCommand && sp.Command != nil {
		if rem, queued := ctx.QueuedCommandTypes[sp.Command.Type]; queued && rem > 0 {
			row.Status = wire.ActionStatusInProgress
			if ru {
				row.BadgeText = fmt.Sprintf("[В очереди %dм]", rem)
				row.BlockReason = fmt.Sprintf("Действие уже запланировано (осталось %d мес.).", rem)
			} else {
				row.BadgeText = fmt.Sprintf("[Queued %dm]", rem)
				row.BlockReason = fmt.Sprintf("Action is already queued (%d months remaining).", rem)
			}
			row.DurationMonths = rem
			return row
		}
		prev := e.previewInternal(lang, *sp.Command, true)
		row.Status = prev.Status
		row.BadgeText = prev.BadgeText
		row.CostText = prev.CostText
		if prev.MinAge > 0 {
			row.MinAge = prev.MinAge
		}
		row.DurationMonths = prev.DurationMonths
		if !prev.Valid {
			row.BlockReason = prev.ErrorText
		}
		return row
	}

	// Intent-kind gating (Sandbox-only / Age-locked / Ready).
	if sp.SandboxOnly && !isSandbox {
		st, badge, _ := e.formatActionBlockedMeta(lang, &ActionBlockedError{Status: wire.ActionStatusSandboxOnly})
		row.Status = st
		row.BadgeText = badge
		if ru {
			row.BlockReason = "Доступно только в режиме Песочницы."
		} else {
			row.BlockReason = "Available in Sandbox mode only."
		}
		return row
	}
	if sp.MinAge > 0 && actorAge < sp.MinAge {
		blk := &ActionBlockedError{Status: wire.ActionStatusAgeLocked, MinAge: sp.MinAge, Detail: fmt.Sprintf("available from age %d", sp.MinAge)}
		st, badge, _ := e.formatActionBlockedMeta(lang, blk)
		row.Status = st
		row.BadgeText = badge
		if ru {
			row.BlockReason = fmt.Sprintf("Доступно с %d лет.", sp.MinAge)
		} else {
			row.BlockReason = fmt.Sprintf("Available from age %d.", sp.MinAge)
		}
		return row
	}
	row.Status = wire.ActionStatusReady
	if ru {
		row.BadgeText = "[Готово]"
	} else {
		row.BadgeText = "[Ready]"
	}
	return row
}

func (e *Engine) registerModernActionProviders() {
	e.RegisterActionProvider("modern:career", provideCareerActions)
	e.RegisterActionProvider("modern:education", provideEducationActions)
	e.RegisterActionProvider("modern:wellness", provideWellnessActions)
	e.RegisterActionProvider("modern:people", providePeopleActions)
	e.RegisterActionProvider("modern:housing_credit", provideHousingCreditActions)
	e.RegisterActionProvider("modern:business_money", provideBusinessMoneyActions)
	e.RegisterActionProvider("modern:world_civic", provideWorldCivicActions)
	e.RegisterActionProvider("modern:system", provideSystemActions)
}

func hubCmd(cmdType string, payload any) *kernel.CommandEnvelope {
	var raw []byte
	if payload != nil {
		raw, _ = MarshalPayload(payload)
	}
	return &kernel.CommandEnvelope{Type: cmdType, Payload: raw}
}

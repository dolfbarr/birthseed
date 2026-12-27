package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

// Canonical v2.14.0 Memory UX, Heir Letter, Pet Naming & Reverse Mortgage commands (Wave E: D1-D4).
const (
	CmdToggleStarChronicle = "toggle_star_chronicle"
	CmdAddJournalNote      = "add_journal_note"
	CmdWriteHeirLetter     = "write_heir_letter"
	CmdSetNicknameEpitaph  = "set_nickname_epitaph"
	CmdRenamePet           = "rename_pet"
	CmdOpenReverseMortgage = "open_reverse_mortgage"
)

func (e *Engine) registerV2140Commands() {
	e.RegisterCommand(CmdToggleStarChronicle, &toggleStarChronicleHandler{eng: e})
	e.RegisterCommand(CmdAddJournalNote, &addJournalNoteHandler{eng: e})
	e.RegisterCommand(CmdWriteHeirLetter, &writeHeirLetterHandler{eng: e})
	e.RegisterCommand(CmdSetNicknameEpitaph, &setNicknameEpitaphHandler{eng: e})
	e.RegisterCommand(CmdRenamePet, &renamePetHandler{eng: e})
	e.RegisterCommand(CmdOpenReverseMortgage, &openReverseMortgageHandler{eng: e})
}

func truncateRunes(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	n := 0
	for _, r := range s {
		if n >= maxRunes {
			break
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}

// --- 1. toggle_star_chronicle ---

type ToggleStarChroniclePayload struct {
	Seq uint64 `json:"seq"`
}

type toggleStarChroniclePlan struct {
	ActorID kernel.EntityID
	Seq     uint64
	WillAdd bool
	PrevCnt int
}

type toggleStarChronicleHandler struct{ eng *Engine }

func (h *toggleStarChronicleHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p ToggleStarChroniclePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.Seq == 0 {
		return ActionPlan{}, fmt.Errorf("%w: seq must be > 0", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil {
		return ActionPlan{}, fmt.Errorf("%w: active actor missing", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return ActionPlan{}, fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	exists := slices.Contains(pc.StarredChronicleSeqs, p.Seq)
	if !exists && len(pc.StarredChronicleSeqs) >= modern.MaxStarredChronicleSeqs {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: fmt.Sprintf("bookmark limit reached (%d)", modern.MaxStarredChronicleSeqs),
		}
	}
	nextCnt := len(pc.StarredChronicleSeqs)
	deltaStr := "+1"
	if exists {
		nextCnt--
		deltaStr = "-1"
	} else {
		nextCnt++
	}
	return ActionPlan{
		CommandType: CmdToggleStarChronicle,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.bookmarks", nil),
			Before: fmt.Sprintf("%d/%d", len(pc.StarredChronicleSeqs), modern.MaxStarredChronicleSeqs),
			After:  fmt.Sprintf("%d/%d", nextCnt, modern.MaxStarredChronicleSeqs),
			Delta:  deltaStr,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: toggleStarChroniclePlan{
			ActorID: actor.ID,
			Seq:     p.Seq,
			WillAdd: !exists,
			PrevCnt: len(pc.StarredChronicleSeqs),
		},
	}, nil
}

func (h *toggleStarChronicleHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(toggleStarChroniclePlan)
	if !ok {
		return fmt.Errorf("%w: invalid star plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if p.WillAdd {
		if !slices.Contains(pc.StarredChronicleSeqs, p.Seq) {
			pc.StarredChronicleSeqs = append(pc.StarredChronicleSeqs, p.Seq)
			slices.Sort(pc.StarredChronicleSeqs)
		}
	} else {
		pc.StarredChronicleSeqs = slices.DeleteFunc(pc.StarredChronicleSeqs, func(s uint64) bool { return s == p.Seq })
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 2. add_journal_note ---

type AddJournalNotePayload struct {
	Text string `json:"text"`
	Seq  uint64 `json:"seq,omitempty"`
}

type addJournalNotePlan struct {
	ActorID kernel.EntityID
	Seq     uint64
	Text    string
}

type addJournalNoteHandler struct{ eng *Engine }

func (h *addJournalNoteHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p AddJournalNotePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if len(p.Text) > 16_384 {
		return ActionPlan{}, fmt.Errorf("%w: note text exceeds maximum length", ErrInvalidCommand)
	}
	if p.Seq > 0 && (p.Seq > state.ChronSeqCounter || p.Seq > uint64(1<<53)) {
		return ActionPlan{}, fmt.Errorf("%w: invalid chronicle sequence %d", ErrInvalidCommand, p.Seq)
	}
	clean := truncateRunes(p.Text, modern.MaxPlayerNoteRunes)
	if clean == "" {
		return ActionPlan{}, fmt.Errorf("%w: note text cannot be empty", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil {
		return ActionPlan{}, fmt.Errorf("%w: active actor missing", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return ActionPlan{}, fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if len(pc.PlayerNotes) >= modern.MaxPlayerJournalNotes {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: fmt.Sprintf("journal note limit reached (%d)", modern.MaxPlayerJournalNotes),
		}
	}
	return ActionPlan{
		CommandType: CmdAddJournalNote,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.journal_notes", nil),
			Before: fmt.Sprintf("%d/%d", len(pc.PlayerNotes), modern.MaxPlayerJournalNotes),
			After:  fmt.Sprintf("%d/%d", len(pc.PlayerNotes)+1, modern.MaxPlayerJournalNotes),
			Delta:  "+1",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: addJournalNotePlan{
			ActorID: actor.ID,
			Seq:     p.Seq,
			Text:    clean,
		},
	}, nil
}

func (h *addJournalNoteHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(addJournalNotePlan)
	if !ok {
		return fmt.Errorf("%w: invalid note plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	pc.PlayerNotes = append(pc.PlayerNotes, modern.PlayerJournalNote{
		Tick: ctx.State.Clock.Tick,
		Seq:  p.Seq,
		Text: p.Text,
	})
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 3. write_heir_letter ---

type WriteHeirLetterPayload struct {
	HeirLetter    string `json:"heir_letter"`
	FuneralWishes string `json:"funeral_wishes,omitempty"`
}

type writeHeirLetterPlan struct {
	ActorID       kernel.EntityID
	HeirLetter    string
	FuneralWishes string
}

type writeHeirLetterHandler struct{ eng *Engine }

func (h *writeHeirLetterHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p WriteHeirLetterPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	letter := truncateRunes(p.HeirLetter, modern.MaxHeirLetterRunes)
	wishes := truncateRunes(p.FuneralWishes, modern.MaxFuneralWishesRunes)
	if letter == "" && wishes == "" {
		return ActionPlan{}, fmt.Errorf("%w: heir_letter or funeral_wishes required", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil {
		return ActionPlan{}, fmt.Errorf("%w: active actor missing", ErrInvalidCommand)
	}
	if !actor.Alive {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeActorNotAlive, Status: wire.ActionStatusBlocked}
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return ActionPlan{}, fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if pc.AgeYears < 18 {
		return ActionPlan{}, &ActionBlockedError{Code: ErrCodeAge18, Status: wire.ActionStatusAgeLocked, MinAge: 18}
	}
	beforeLen := utf8.RuneCountInString(pc.HeirLetter)
	afterLen := utf8.RuneCountInString(letter)
	return ActionPlan{
		CommandType: CmdWriteHeirLetter,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.heir_letter", nil),
			Before: fmt.Sprintf("%d chars", beforeLen),
			After:  fmt.Sprintf("%d chars", afterLen),
			Delta:  "Saved",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: writeHeirLetterPlan{
			ActorID:       actor.ID,
			HeirLetter:    letter,
			FuneralWishes: wishes,
		},
	}, nil
}

func (h *writeHeirLetterHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(writeHeirLetterPlan)
	if !ok {
		return fmt.Errorf("%w: invalid heir letter plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if p.HeirLetter != "" {
		pc.HeirLetter = p.HeirLetter
		if pc.LifetimeMetrics == nil {
			pc.LifetimeMetrics = &modern.LifetimeMetrics{}
		}
		pc.LifetimeMetrics.LettersWritten++
	}
	if p.FuneralWishes != "" {
		pc.FuneralWishes = p.FuneralWishes
	}
	if err := kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc); err != nil {
		return err
	}
	ctx.RecordChronicle("life", kernel.NewTextRef("modern.chron.heir_letter_written", nil), nil)
	return nil
}

// --- 4. set_nickname_epitaph ---

type SetNicknameEpitaphPayload struct {
	CustomNickname *string `json:"custom_nickname,omitempty"`
	CustomEpitaph  *string `json:"custom_epitaph,omitempty"`
}

type setNicknameEpitaphPlan struct {
	ActorID     kernel.EntityID
	SetNickname bool
	Nickname    string
	SetEpitaph  bool
	Epitaph     string
}

type setNicknameEpitaphHandler struct{ eng *Engine }

func (h *setNicknameEpitaphHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p SetNicknameEpitaphPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	if p.CustomNickname == nil && p.CustomEpitaph == nil {
		return ActionPlan{}, fmt.Errorf("%w: custom_nickname or custom_epitaph required", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil {
		return ActionPlan{}, fmt.Errorf("%w: active actor missing", ErrInvalidCommand)
	}
	pc, ok, err := kernel.GetComponent[modern.PersonComponent](actor, h.eng.Components, modern.CompPerson)
	if err != nil || !ok {
		return ActionPlan{}, fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	planData := setNicknameEpitaphPlan{ActorID: actor.ID}
	var deltas []PlanDelta
	if p.CustomNickname != nil {
		planData.SetNickname = true
		planData.Nickname = truncateRunes(*p.CustomNickname, modern.MaxNicknameRunes)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.nickname", nil),
			Before: pc.CustomNickname,
			After:  planData.Nickname,
			Delta:  planData.Nickname,
		})
	}
	if p.CustomEpitaph != nil {
		planData.SetEpitaph = true
		planData.Epitaph = truncateRunes(*p.CustomEpitaph, modern.MaxEpitaphRunes)
		deltas = append(deltas, PlanDelta{
			Label:  kernel.NewTextRef("modern.delta.epitaph", nil),
			Before: pc.CustomEpitaph,
			After:  planData.Epitaph,
			Delta:  "Updated",
		})
	}
	return ActionPlan{
		CommandType:      CmdSetNicknameEpitaph,
		GuaranteedDeltas: deltas,
		Odds:             &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData:     planData,
	}, nil
}

func (h *setNicknameEpitaphHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(setNicknameEpitaphPlan)
	if !ok {
		return fmt.Errorf("%w: invalid nickname/epitaph plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil {
		return fmt.Errorf("%w: actor missing", ErrInvalidCommand)
	}
	pc, okPC, err := kernel.GetComponent[modern.PersonComponent](actor, ctx.Components, modern.CompPerson)
	if err != nil || !okPC {
		return fmt.Errorf("%w: person component missing", ErrInvalidCommand)
	}
	if p.SetNickname {
		pc.CustomNickname = p.Nickname
	}
	if p.SetEpitaph {
		pc.CustomEpitaph = p.Epitaph
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompPerson, pc)
}

// --- 5. rename_pet ---

type RenamePetPayload struct {
	PetID      string `json:"pet_id"`
	CustomName string `json:"custom_name"`
}

type renamePetPlan struct {
	ActorID    kernel.EntityID
	PetID      string
	CustomName string
}

type renamePetHandler struct{ eng *Engine }

func (h *renamePetHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p RenamePetPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	cleanName := truncateRunes(p.CustomName, modern.MaxPetNameRunes)
	if cleanName == "" {
		return ActionPlan{}, fmt.Errorf("%w: custom_name required", ErrInvalidCommand)
	}
	actor := state.Entities.Get(state.ActiveActorID)
	if actor == nil || !actor.Alive {
		return ActionPlan{}, fmt.Errorf("%w: active actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, h.eng.Components, modern.CompHealth)
	found := false
	beforeName := ""
	targetID := strings.TrimSpace(p.PetID)
	for _, pet := range hc.Pets {
		if targetID == "" || pet.ID == targetID {
			targetID = pet.ID
			found = true
			if pet.CustomName != "" {
				beforeName = pet.CustomName
			} else {
				beforeName = h.eng.RenderTextRef("en", kernel.NewTextRef(pet.NameKey, nil))
			}
			break
		}
	}
	if !found {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq,
			Detail: "pet not found",
		}
	}
	return ActionPlan{
		CommandType: CmdRenamePet,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.pet", nil),
			Before: beforeName,
			After:  cleanName,
			Delta:  cleanName,
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: renamePetPlan{
			ActorID:    actor.ID,
			PetID:      targetID,
			CustomName: cleanName,
		},
	}, nil
}

func (h *renamePetHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(renamePetPlan)
	if !ok {
		return fmt.Errorf("%w: invalid rename_pet plan", ErrInvalidCommand)
	}
	actor := ctx.State.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	hc, _, _ := kernel.GetComponent[modern.HealthComponent](actor, ctx.Components, modern.CompHealth)
	for i := range hc.Pets {
		if hc.Pets[i].ID == p.PetID {
			hc.Pets[i].CustomName = p.CustomName
			break
		}
	}
	return kernel.SetComponent(actor, ctx.Components, modern.CompHealth, hc)
}

// --- 6. open_reverse_mortgage (65+ Homeowners, <= 20% existing LTV -> monthly tax-free equity up to 60% LTV) ---

type OpenReverseMortgagePayload struct {
	PropertyID       kernel.EntityID `json:"property_id,omitempty"`
	MonthlyDrawLocal kernel.Amount   `json:"monthly_draw_local,omitempty"`
}

type openReverseMortgagePlan struct {
	ActorID      kernel.EntityID
	PropertyID   kernel.EntityID
	CountryID    kernel.EntityID
	LenderID     kernel.EntityID
	Currency     kernel.ResourceID
	MonthlyDraw  kernel.Amount
	MaxPrincipal kernel.Amount
	AnnualRate   float64
}

type openReverseMortgageHandler struct{ eng *Engine }

func (h *openReverseMortgageHandler) Plan(state *kernel.WorldState, payload json.RawMessage) (ActionPlan, error) {
	var p OpenReverseMortgagePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return ActionPlan{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}
	actor, pc, _, cc, err := h.eng.activeActorContext(state)
	if err != nil {
		return ActionPlan{}, err
	}
	if pc.AgeYears < 65 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusAgeLocked,
			MinAge: 65,
			Detail: "reverse mortgage available from age 65",
		}
	}
	// Locate eligible primary residence with low existing LTV (<= 20%) and no existing reverse mortgage.
	var propID kernel.EntityID
	var prop modern.PropertyComponent
	for _, edge := range state.Graph.Outgoing(actor.ID, kernel.RelOwns) {
		pEnt := state.Entities.Get(edge.To)
		if pEnt == nil || !pEnt.Alive || pEnt.Kind != kernel.KindProperty {
			continue
		}
		if p.PropertyID != 0 && pEnt.ID != p.PropertyID {
			continue
		}
		pr, okP, _ := kernel.GetComponent[modern.PropertyComponent](pEnt, h.eng.Components, modern.CompProperty)
		if !okP || !pr.IsPrimary || pr.CurrentValue <= 0 {
			continue
		}
		propID = pEnt.ID
		prop = pr
		break
	}
	if propID == 0 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq,
			Detail: "requires owned primary residence",
		}
	}
	var existingDebt kernel.Amount
	for _, lid := range modern.SortedLoanIDsForActor(state, actor.ID) {
		lEnt := state.Entities.Get(lid)
		if lEnt == nil || !lEnt.Alive {
			continue
		}
		if lc, okL, _ := kernel.GetComponent[modern.LoanComponent](lEnt, h.eng.Components, modern.CompLoan); okL && lc.CollateralEntityID == propID {
			if lc.IsReverseMortgage || lc.LoanKind == modern.LoanKindReverseMortgage {
				return ActionPlan{}, &ActionBlockedError{
					Status: wire.ActionStatusBlocked,
					Detail: "reverse mortgage already active on primary home",
				}
			}
			existingDebt += lc.RemainingPrincipal
		}
	}
	if prop.CurrentValue > 0 && float64(existingDebt)/float64(prop.CurrentValue) > 0.20 {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusPrereq,
			Detail: "primary residence LTV must be <= 20% for reverse mortgage",
		}
	}

	maxPrincipal, mErr := kernel.MulDiv(prop.CurrentValue, 6000, 10_000)
	if mErr != nil || maxPrincipal <= existingDebt {
		return ActionPlan{}, &ActionBlockedError{
			Status: wire.ActionStatusBlocked,
			Detail: "insufficient home equity for reverse mortgage",
		}
	}
	maxPrincipal -= existingDebt
	defaultDraw := maxPrincipal / 180 // ~15-year monthly draw cadence
	if defaultDraw < 1 {
		defaultDraw = 1
	}
	draw := p.MonthlyDrawLocal
	if draw <= 0 {
		draw = defaultDraw
	}
	maxDraw := maxPrincipal / 36
	if maxDraw < 1 {
		maxDraw = 1
	}
	if draw > maxDraw {
		draw = maxDraw
	}
	basePolicy := cc.PrevPolicyRate
	if basePolicy <= 0 {
		basePolicy = cc.NeutralRate
	}
	rate := kernel.Clamp(basePolicy+0.015, 0.035, 0.14)
	lenderID := cc.HouseholdPoolID
	if lenderID == 0 {
		lenderID = cc.TreasuryID
	}
	propCcy := prop.Currency
	if propCcy == "" {
		propCcy = cc.Currency
	}
	drawTxt := h.eng.FormatDisplayMoney(draw, propCcy)
	capTxt := h.eng.FormatDisplayMoney(maxPrincipal, propCcy)
	return ActionPlan{
		CommandType: CmdOpenReverseMortgage,
		GuaranteedDeltas: []PlanDelta{{
			Label:  kernel.NewTextRef("modern.delta.reverse_mortgage", nil),
			Before: h.eng.FormatDisplayMoney(0, propCcy) + "/mo",
			After:  "+" + drawTxt + "/mo (cap " + capTxt + ")",
			Delta:  "+" + drawTxt + "/mo",
		}},
		Odds: &wire.OddsBreakdownDTO{BaseRate: 1.0, FinalOdds: 1.0, Deterministic: true},
		InternalData: openReverseMortgagePlan{
			ActorID:      actor.ID,
			PropertyID:   propID,
			CountryID:    pc.ResidenceCountryID,
			LenderID:     lenderID,
			Currency:     propCcy,
			MonthlyDraw:  draw,
			MaxPrincipal: maxPrincipal,
			AnnualRate:   rate,
		},
	}, nil
}

func (h *openReverseMortgageHandler) Execute(ctx *kernel.TickContext, plan ActionPlan) error {
	p, ok := plan.InternalData.(openReverseMortgagePlan)
	if !ok {
		return fmt.Errorf("%w: invalid reverse mortgage plan", ErrInvalidCommand)
	}
	ws := ctx.State
	actor := ws.Entities.Get(p.ActorID)
	if actor == nil || !actor.Alive {
		return fmt.Errorf("%w: actor unavailable", ErrInvalidCommand)
	}
	loanEnt := ws.Entities.Add(kernel.Entity{
		Kind:      kernel.KindLoan,
		DefID:     "modern:loan:reverse_mortgage",
		NameRef:   kernel.NewTextRef("modern.loan_kind.reverse_mortgage", nil),
		CreatedAt: ws.Clock.Tick,
		Alive:     true,
	})
	lc := modern.LoanComponent{
		LoanKind:            modern.LoanKindReverseMortgage,
		RateType:            modern.RateTypeFixed,
		CountryID:           p.CountryID,
		Currency:            p.Currency,
		LenderID:            p.LenderID,
		CollateralEntityID:  p.PropertyID,
		OriginalPrincipal:   0,
		RemainingPrincipal:  0,
		CreditLimit:         p.MaxPrincipal,
		AnnualRate:          p.AnnualRate,
		InitialRate:         p.AnnualRate,
		TermMonths:          180,
		RemainingMonths:     180,
		LienRank:            2,
		IsReverseMortgage:   true,
		ReverseMonthlyDraw:  p.MonthlyDraw,
		ReverseMaxPrincipal: p.MaxPrincipal,
	}
	if err := kernel.SetComponent(loanEnt, ctx.Components, modern.CompLoan, lc); err != nil {
		return err
	}
	ws.Graph.Add(kernel.Relation{From: p.ActorID, To: loanEnt.ID, Kind: kernel.RelOwes, CreatedAt: ws.Clock.Tick})
	ctx.RecordChronicle("finance", kernel.NewTextRef("modern.chron.reverse_mortgage_opened", map[string]kernel.ParamValue{
		"Draw": kernel.MoneyValParam(p.MonthlyDraw, p.Currency),
	}), nil)
	return nil
}

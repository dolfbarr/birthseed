package kernel

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
)

// ModOp specifies the canonical phase in which a modifier applies:
// Phase 1: ModAdd (flat sum) -> Phase 2: ModMul (1 + sum) -> Phase 3: ModFloor / ModCeil clamp.
type ModOp string

const (
	ModAdd   ModOp = "add"
	ModMul   ModOp = "mul"
	ModFloor ModOp = "floor"
	ModCeil  ModOp = "ceil"
)

// TargetKey indexes modifiers by (EntityID, StatID) for O(k) stat resolution.
// EntityID == 0 represents the Global scope.
type TargetKey struct {
	EntityID EntityID
	Stat     StatID
}

// Modifier applies a non-destructive effect to a stat with language-agnostic provenance and optional TTL.
type Modifier struct {
	ID        string   `json:"id"`
	EntityID  EntityID `json:"entity_id"` // 0 = Global scope
	Stat      StatID   `json:"stat"`
	Op        ModOp    `json:"op"`
	Value     float64  `json:"value"`
	Source    TextRef  `json:"source"`
	SourceTag string   `json:"source_tag,omitempty"` // machine key for bulk removal (e.g. "item:42")
	ExpiresAt Tick     `json:"expires_at"`           // 0 = permanent
}

// BreakdownItem explains one contributor returned by InspectStat for UI tooltips.
type BreakdownItem struct {
	ModifierID string   `json:"modifier_id"`
	ScopeID    EntityID `json:"scope_id"`
	Source     TextRef  `json:"source"`
	Op         ModOp    `json:"op"`
	Value      float64  `json:"value"`
	ExpiresAt  Tick     `json:"expires_at"`
}

// ModifierStack provides O(k) zero-alloc hierarchical evaluation and O(expired) tick cleanup.
type ModifierStack struct {
	Items       map[string]Modifier `json:"-"`
	byTarget    map[TargetKey][]string
	byExpiry    map[Tick][]string
	bySource    map[string][]string // keyed by SourceTag
	allIDs      []string
	allIDsDirty bool
	minExpiry   Tick
}

// NewModifierStack constructs an empty indexed modifier stack.
func NewModifierStack() *ModifierStack {
	return &ModifierStack{
		Items:    make(map[string]Modifier),
		byTarget: make(map[TargetKey][]string),
		byExpiry: make(map[Tick][]string),
		bySource: make(map[string][]string),
	}
}

// Add inserts or safely replaces a modifier with the same ID (evicting prior index entries first).
func (ms *ModifierStack) Add(m Modifier) error {
	if m.ID == "" {
		return fmt.Errorf("modifier id must not be empty")
	}
	if _, exists := ms.Items[m.ID]; exists {
		ms.RemoveByID(m.ID)
	}
	ms.Items[m.ID] = m
	ms.allIDsDirty = true
	tk := TargetKey{EntityID: m.EntityID, Stat: m.Stat}
	ms.byTarget[tk] = insertSortedString(ms.byTarget[tk], m.ID)
	if m.ExpiresAt > 0 {
		ms.byExpiry[m.ExpiresAt] = insertSortedString(ms.byExpiry[m.ExpiresAt], m.ID)
		if ms.minExpiry == 0 || m.ExpiresAt < ms.minExpiry {
			ms.minExpiry = m.ExpiresAt
		}
	}
	if m.SourceTag != "" {
		ms.bySource[m.SourceTag] = insertSortedString(ms.bySource[m.SourceTag], m.ID)
	}
	return nil
}

// RemoveByID removes modifier id and prunes empty index buckets.
func (ms *ModifierStack) RemoveByID(id string) {
	m, ok := ms.Items[id]
	if !ok {
		return
	}
	delete(ms.Items, id)
	ms.allIDsDirty = true
	tk := TargetKey{EntityID: m.EntityID, Stat: m.Stat}
	ms.byTarget[tk] = removeSortedString(ms.byTarget[tk], id)
	if len(ms.byTarget[tk]) == 0 {
		delete(ms.byTarget, tk)
	}
	if m.ExpiresAt > 0 {
		ms.byExpiry[m.ExpiresAt] = removeSortedString(ms.byExpiry[m.ExpiresAt], id)
		if len(ms.byExpiry[m.ExpiresAt]) == 0 {
			delete(ms.byExpiry, m.ExpiresAt)
		}
	}
	if m.SourceTag != "" {
		ms.bySource[m.SourceTag] = removeSortedString(ms.bySource[m.SourceTag], id)
		if len(ms.bySource[m.SourceTag]) == 0 {
			delete(ms.bySource, m.SourceTag)
		}
	}
}

// RemoveBySourceTag deletes every modifier associated with sourceTag (e.g., when selling an item).
func (ms *ModifierStack) RemoveBySourceTag(sourceTag string) {
	ids := slices.Clone(ms.bySource[sourceTag])
	for _, id := range ids {
		ms.RemoveByID(id)
	}
}

// Expire atomically evicts all modifiers with 0 < ExpiresAt <= currentTick and prunes buckets.
func (ms *ModifierStack) Expire(currentTick Tick) {
	if len(ms.byExpiry) == 0 || (ms.minExpiry > 0 && currentTick < ms.minExpiry) {
		return
	}
	var due []Tick
	var nextMin Tick
	for t := range ms.byExpiry {
		if t > 0 && t <= currentTick {
			due = append(due, t)
		} else if t > 0 && (nextMin == 0 || t < nextMin) {
			nextMin = t
		}
	}
	slices.Sort(due)
	for _, t := range due {
		ids := slices.Clone(ms.byExpiry[t])
		delete(ms.byExpiry, t)
		for _, id := range ids {
			ms.RemoveByID(id)
		}
	}
	ms.minExpiry = nextMin
}

// HasTarget reports whether ms has any modifier targeting (entityID, stat).
func (ms *ModifierStack) HasTarget(entityID EntityID, stat StatID) bool {
	if ms == nil {
		return false
	}
	return len(ms.byTarget[TargetKey{EntityID: entityID, Stat: stat}]) > 0
}

// ForEachTarget iterates all modifiers targeting (entityID, stat) in deterministic ID order without allocating.
func (ms *ModifierStack) ForEachTarget(entityID EntityID, stat StatID, fn func(Modifier) bool) {
	if ms == nil {
		return
	}
	for _, id := range ms.byTarget[TargetKey{EntityID: entityID, Stat: stat}] {
		if m, ok := ms.Items[id]; ok {
			if !fn(m) {
				return
			}
		}
	}
}

// EvalEntity evaluates modifiers for single scope entityID without allocating a scopes slice.
func (ms *ModifierStack) EvalEntity(entityID EntityID, stat StatID, base, minVal, maxVal float64, hasBounds bool) float64 {
	var scopes [1]EntityID
	scopes[0] = entityID
	return ms.EvalValue(scopes[:], stat, base, minVal, maxVal, hasBounds)
}

// EvalValue is the zero-allocation hot-path stat evaluator across hierarchical scopes
// (typically [EntityID, CityID, CountryID, 0(Global)]).
func (ms *ModifierStack) EvalValue(scopes []EntityID, stat StatID, base, minVal, maxVal float64, hasBounds bool) float64 {
	var addSum, mulSum float64
	floorVal := math.Inf(-1)
	ceilVal := math.Inf(1)

	for _, scopeID := range scopes {
		ids := ms.byTarget[TargetKey{EntityID: scopeID, Stat: stat}]
		for _, id := range ids {
			m := ms.Items[id]
			switch m.Op {
			case ModAdd:
				addSum += m.Value
			case ModMul:
				mulSum += m.Value
			case ModFloor:
				if m.Value > floorVal {
					floorVal = m.Value
				}
			case ModCeil:
				if m.Value < ceilVal {
					ceilVal = m.Value
				}
			}
		}
	}

	return applyModResult(base, addSum, mulSum, floorVal, ceilVal, minVal, maxVal, hasBounds)
}

// InspectStat evaluates the same hierarchical scopes and allocates a provenance breakdown for UI display.
func (ms *ModifierStack) InspectStat(scopes []EntityID, stat StatID, base, minVal, maxVal float64, hasBounds bool) (float64, []BreakdownItem) {
	var addSum, mulSum float64
	floorVal := math.Inf(-1)
	ceilVal := math.Inf(1)
	var breakdown []BreakdownItem

	for _, scopeID := range scopes {
		ids := ms.byTarget[TargetKey{EntityID: scopeID, Stat: stat}]
		for _, id := range ids {
			m := ms.Items[id]
			breakdown = append(breakdown, BreakdownItem{
				ModifierID: m.ID,
				ScopeID:    scopeID,
				Source:     m.Source,
				Op:         m.Op,
				Value:      m.Value,
				ExpiresAt:  m.ExpiresAt,
			})
			switch m.Op {
			case ModAdd:
				addSum += m.Value
			case ModMul:
				mulSum += m.Value
			case ModFloor:
				if m.Value > floorVal {
					floorVal = m.Value
				}
			case ModCeil:
				if m.Value < ceilVal {
					ceilVal = m.Value
				}
			}
		}
	}

	val := applyModResult(base, addSum, mulSum, floorVal, ceilVal, minVal, maxVal, hasBounds)
	return val, breakdown
}

func applyModResult(base, addSum, mulSum, floorVal, ceilVal, minVal, maxVal float64, hasBounds bool) float64 {
	val := (base + addSum) * (1.0 + mulSum)
	if !math.IsInf(floorVal, -1) && val < floorVal {
		val = floorVal
	}
	if !math.IsInf(ceilVal, 1) && val > ceilVal {
		val = ceilVal
	}
	if hasBounds {
		if val < minVal {
			val = minVal
		}
		if val > maxVal {
			val = maxVal
		}
	}
	return val
}

// RebuildIndexes reconstructs all indexes in strict ascending Modifier.ID order.
func (ms *ModifierStack) RebuildIndexes() {
	ms.byTarget = make(map[TargetKey][]string)
	ms.byExpiry = make(map[Tick][]string)
	ms.bySource = make(map[string][]string)
	ms.allIDs = make([]string, 0, len(ms.Items))
	ms.minExpiry = 0

	for id := range ms.Items {
		ms.allIDs = append(ms.allIDs, id)
	}
	slices.Sort(ms.allIDs)
	ms.allIDsDirty = false
	for _, id := range ms.allIDs {
		m := ms.Items[id]
		tk := TargetKey{EntityID: m.EntityID, Stat: m.Stat}
		ms.byTarget[tk] = append(ms.byTarget[tk], id)
		if m.ExpiresAt > 0 {
			ms.byExpiry[m.ExpiresAt] = append(ms.byExpiry[m.ExpiresAt], id)
			if ms.minExpiry == 0 || m.ExpiresAt < ms.minExpiry {
				ms.minExpiry = m.ExpiresAt
			}
		}
		if m.SourceTag != "" {
			ms.bySource[m.SourceTag] = append(ms.bySource[m.SourceTag], id)
		}
	}
}

type modifierStackJSON struct {
	Modifiers []Modifier `json:"modifiers"`
}

// MarshalJSON encodes modifiers as an ID-sorted slice.
func (ms *ModifierStack) MarshalJSON() ([]byte, error) {
	if ms.allIDsDirty || len(ms.allIDs) != len(ms.Items) {
		ms.allIDs = make([]string, 0, len(ms.Items))
		for id := range ms.Items {
			ms.allIDs = append(ms.allIDs, id)
		}
		slices.Sort(ms.allIDs)
		ms.allIDsDirty = false
	}
	list := make([]Modifier, 0, len(ms.allIDs))
	for _, id := range ms.allIDs {
		list = append(list, ms.Items[id])
	}
	return json.Marshal(modifierStackJSON{Modifiers: list})
}

// UnmarshalJSON decodes modifiers and rebuilds all indexes deterministically.
func (ms *ModifierStack) UnmarshalJSON(data []byte) error {
	var raw modifierStackJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal modifier stack: %w", err)
	}
	ms.Items = make(map[string]Modifier, len(raw.Modifiers))
	for _, m := range raw.Modifiers {
		ms.Items[m.ID] = m
	}
	ms.RebuildIndexes()
	return nil
}

func insertSortedString(slice []string, val string) []string {
	idx, found := slices.BinarySearch(slice, val)
	if found {
		return slice
	}
	return slices.Insert(slice, idx, val)
}

func removeSortedString(slice []string, val string) []string {
	idx, found := slices.BinarySearch(slice, val)
	if !found {
		return slice
	}
	return slices.Delete(slice, idx, idx+1)
}

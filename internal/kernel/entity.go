package kernel

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sync/atomic"
)

// SimLOD is a Day-1 schema hook for future v0.2 multi-tier statistical cohorts.
// In v0.1 all instantiated economic entities execute uniformly at LODFull on atomic 1-month ticks.
type SimLOD uint8

const (
	LODFull SimLOD = iota
	LODCoarse
	LODAggregate
)

// StatDef defines a data-driven attribute loaded from scenario packs.
type StatDef struct {
	ID           StatID       `yaml:"id" json:"id"`
	AppliesTo    []EntityKind `yaml:"applies_to" json:"applies_to"`
	Default      float64      `yaml:"default" json:"default"`
	Min          float64      `yaml:"min" json:"min"`
	Max          float64      `yaml:"max" json:"max"`
	HasBounds    bool         `yaml:"has_bounds" json:"has_bounds"`
	MonthlyDrift float64      `yaml:"monthly_drift" json:"monthly_drift"`
}

// ItemModDef declares a modifier automatically granted while owning an item.
type ItemModDef struct {
	Stat  StatID  `yaml:"stat" json:"stat"`
	Op    ModOp   `yaml:"op" json:"op"`
	Value float64 `yaml:"value" json:"value"`
}

// PricingModel identifies how a pack item's local price and upkeep scale macroeconomically.
type PricingModel string

// Canonical empirical pricing regimes for items, services, and exam fees.
const (
	PricingGlobalHardware  PricingModel = "global_hardware"
	PricingLocalPPP        PricingModel = "local_ppp"
	PricingExamFee         PricingModel = "exam_fee"
	PricingRegionalIndexed PricingModel = "regional_indexed"
	PricingAssetTier       PricingModel = "asset_tier"
)

// ItemSurface separates physical durable goods, career credentials, and recurring plans.
type ItemSurface string

// Canonical UI & economic surfaces for ItemDef entries.
const (
	SurfaceStore        ItemSurface = "store"
	SurfaceCredential   ItemSurface = "credential"
	SurfaceSubscription ItemSurface = "subscription"
)

// ItemFunctionalEffects encodes mechanical capabilities without magic stat inflation.
type ItemFunctionalEffects struct {
	StudyRateBonus        float64  `yaml:"study_rate_bonus,omitempty" json:"study_rate_bonus,omitempty"`
	WorkPerfMonthly       float64  `yaml:"work_perf_monthly,omitempty" json:"work_perf_monthly,omitempty"`
	FreelanceYieldBonus   float64  `yaml:"freelance_yield_bonus,omitempty" json:"freelance_yield_bonus,omitempty"`
	RemoteInterviewAdd    float64  `yaml:"remote_interview_add,omitempty" json:"remote_interview_add,omitempty"`
	CommuteBWSave         int      `yaml:"commute_bw_save,omitempty" json:"commute_bw_save,omitempty"`
	RemoteBWSave          int      `yaml:"remote_bw_save,omitempty" json:"remote_bw_save,omitempty"`
	AmbientStressOffset   float64  `yaml:"ambient_stress_offset,omitempty" json:"ambient_stress_offset,omitempty"`
	AmbientStressCond     string   `yaml:"ambient_stress_cond,omitempty" json:"ambient_stress_cond,omitempty"`
	FoodLivingDiscount    float64  `yaml:"food_living_discount,omitempty" json:"food_living_discount,omitempty"`
	UtilLivingDiscount    float64  `yaml:"util_living_discount,omitempty" json:"util_living_discount,omitempty"`
	MedicalCostDiscount   float64  `yaml:"medical_cost_discount,omitempty" json:"medical_cost_discount,omitempty"`
	HealthRegenMonthly    float64  `yaml:"health_regen_monthly,omitempty" json:"health_regen_monthly,omitempty"`
	FriendDecayDiscount   float64  `yaml:"friend_decay_discount,omitempty" json:"friend_decay_discount,omitempty"`
	ResearchOddsBonus     float64  `yaml:"research_odds_bonus,omitempty" json:"research_odds_bonus,omitempty"`
	ExamPassOneShotEdu    float64  `yaml:"exam_pass_one_shot_edu,omitempty" json:"exam_pass_one_shot_edu,omitempty"`
	NetworkingBonus       float64  `yaml:"networking_bonus,omitempty" json:"networking_bonus,omitempty"`
	StartupCostDiscount   float64  `yaml:"startup_cost_discount,omitempty" json:"startup_cost_discount,omitempty"`
	AuditPenaltyDiscount  float64  `yaml:"audit_penalty_discount,omitempty" json:"audit_penalty_discount,omitempty"`
	HobbySpeedBonus       float64  `yaml:"hobby_speed_bonus,omitempty" json:"hobby_speed_bonus,omitempty"`
	HobbyDomains          []string `yaml:"hobby_domains,omitempty" json:"hobby_domains,omitempty"`
	InjuryRiskLogOdds     float64  `yaml:"injury_risk_log_odds,omitempty" json:"injury_risk_log_odds,omitempty"`
	DomesticBWSave        int      `yaml:"domestic_bw_save,omitempty" json:"domestic_bw_save,omitempty"`
	CrimeHazardDiscount   float64  `yaml:"crime_hazard_discount,omitempty" json:"crime_hazard_discount,omitempty"`
	TravelLDRStressExempt bool     `yaml:"travel_ldr_stress_exempt,omitempty" json:"travel_ldr_stress_exempt,omitempty"`
	WealthYieldBonusBps   int64    `yaml:"wealth_yield_bonus_bps,omitempty" json:"wealth_yield_bonus_bps,omitempty"`
}

// ItemDef defines a data-driven item, credential, or recurring subscription policy.
type ItemDef struct {
	ID                   string       `yaml:"id" json:"id"`
	NameKey              string       `yaml:"name_key" json:"name_key"`
	Category             string       `yaml:"category" json:"category"`
	BasePrice            Amount       `yaml:"base_price" json:"base_price"` // 2026 real minor units
	UpkeepPerMonth       Amount       `yaml:"upkeep_per_month" json:"upkeep_per_month"`
	DepreciationPerMonth float64      `yaml:"depreciation_per_month" json:"depreciation_per_month"`
	AppreciationPerMonth float64      `yaml:"appreciation_per_month,omitempty" json:"appreciation_per_month,omitempty"`
	Liquidity            float64      `yaml:"liquidity" json:"liquidity"`
	GrantedTags          []string     `yaml:"granted_tags" json:"granted_tags"`
	GrantedModifiers     []ItemModDef `yaml:"granted_modifiers" json:"granted_modifiers"`

	// v0.8.0–v0.10.5 surface classification, pricing, eligibility & functional capabilities.
	Surface                ItemSurface           `yaml:"surface,omitempty" json:"surface,omitempty"`
	StoreAisle             string                `yaml:"store_aisle,omitempty" json:"store_aisle,omitempty"`
	Slot                   string                `yaml:"slot,omitempty" json:"slot,omitempty"`
	PricingModel           PricingModel          `yaml:"pricing_model,omitempty" json:"pricing_model,omitempty"`
	ExamFeeScope           string                `yaml:"exam_fee_scope,omitempty" json:"exam_fee_scope,omitempty"`
	RequiredDegrees        []string              `yaml:"required_degrees,omitempty" json:"required_degrees,omitempty"`
	RequiredMajors         []string              `yaml:"required_majors,omitempty" json:"required_majors,omitempty"`
	RequiredCredTags       []string              `yaml:"required_cred_tags,omitempty" json:"required_cred_tags,omitempty"`
	RequiredSectors        []string              `yaml:"required_sectors,omitempty" json:"required_sectors,omitempty"`
	RequiredMinRung        int                   `yaml:"required_min_rung,omitempty" json:"required_min_rung,omitempty"`
	RequiredMinAge         int                   `yaml:"required_min_age,omitempty" json:"required_min_age,omitempty"`
	MaxAge                 int                   `yaml:"max_age,omitempty" json:"max_age,omitempty"`
	RequiredBranch         string                `yaml:"required_branch,omitempty" json:"required_branch,omitempty"`
	AllowBusinessOwner     bool                  `yaml:"allow_business_owner,omitempty" json:"allow_business_owner,omitempty"`
	MinBusinessHeadcount   int                   `yaml:"min_business_headcount,omitempty" json:"min_business_headcount,omitempty"`
	RequiredMinHealth      float64               `yaml:"required_min_health,omitempty" json:"required_min_health,omitempty"`
	RequiredMinEdu         float64               `yaml:"required_min_edu,omitempty" json:"required_min_edu,omitempty"`
	RequireAllPathways     bool                  `yaml:"require_all_pathways,omitempty" json:"require_all_pathways,omitempty"`
	BlocksMobilityImpaired bool                  `yaml:"blocks_mobility_impaired,omitempty" json:"blocks_mobility_impaired,omitempty"`
	CivicPermit            bool                  `yaml:"civic_permit,omitempty" json:"civic_permit,omitempty"`
	ExamBaseOdds           float64               `yaml:"exam_base_odds,omitempty" json:"exam_base_odds,omitempty"`
	JurisdictionScoped     bool                  `yaml:"jurisdiction_scoped,omitempty" json:"jurisdiction_scoped,omitempty"`
	FeatureGate            string                `yaml:"feature_gate,omitempty" json:"feature_gate,omitempty"`
	Effects                ItemFunctionalEffects `yaml:"effects,omitempty" json:"effects,omitempty"`
}

// EffectiveSurface returns the canonical surface for d, preserving backward compatibility
// when Surface is omitted in legacy packs or inline test catalogs.
func (d ItemDef) EffectiveSurface() ItemSurface {
	if d.Surface != "" {
		return d.Surface
	}
	if d.Category == "credential" {
		return SurfaceCredential
	}
	if (d.Category == "health" || d.Category == "legal") && d.BasePrice == 0 && d.UpkeepPerMonth > 0 {
		return SurfaceSubscription
	}
	return SurfaceStore
}

// EffectiveMinAge returns RequiredMinAge when specified or defaults to adult age 18.
func (d ItemDef) EffectiveMinAge() int {
	if d.RequiredMinAge > 0 {
		return d.RequiredMinAge
	}
	return 18
}

// ComponentEnvelope wraps a typed domain component payload with its own schema version
// so internal/kernel can serialize and migrate domain payloads without importing domain packages.
type ComponentEnvelope struct {
	SchemaVersion int             `json:"v"`
	Payload       json.RawMessage `json:"p"`
	validated     bool
}

// ComponentUpcaster migrates raw JSON payloads from version v to v+1.
type ComponentUpcaster func(fromVersion int, raw json.RawMessage) (int, json.RawMessage, error)

// ComponentRegistration holds metadata and optional upcasters for a registered component type.
type ComponentRegistration struct {
	ID            string
	SchemaVersion int
	Upcast        ComponentUpcaster
	Validate      func(raw json.RawMessage) error
	valType       reflect.Type
}

// ComponentRegistry tracks strongly typed domain components and validates round-trip encoding.
type ComponentRegistry struct {
	entries  map[string]ComponentRegistration
	writeSeq atomic.Uint64
}

// WriteSeq returns a monotonic write sequence bumped on every SetComponent call.
func (r *ComponentRegistry) WriteSeq() uint64 {
	if r == nil {
		return 0
	}
	return r.writeSeq.Load()
}

// NewComponentRegistry creates an empty component codec registry.
func NewComponentRegistry() *ComponentRegistry {
	return &ComponentRegistry{entries: make(map[string]ComponentRegistration)}
}

// RegisterComponent registers a strongly typed Go struct for component ID with schemaVersion.
func RegisterComponent[T any](reg *ComponentRegistry, id string, schemaVersion int, upcast ComponentUpcaster) error {
	if id == "" {
		return fmt.Errorf("component id must not be empty")
	}
	if schemaVersion <= 0 {
		return fmt.Errorf("component %q schema version must be > 0", id)
	}
	if _, exists := reg.entries[id]; exists {
		return fmt.Errorf("component %q already registered", id)
	}
	reg.entries[id] = ComponentRegistration{
		ID:            id,
		SchemaVersion: schemaVersion,
		Upcast:        upcast,
		valType:       reflect.TypeFor[T](),
		Validate: func(raw json.RawMessage) error {
			var v T
			if err := json.Unmarshal(raw, &v); err != nil {
				return fmt.Errorf("validate component %q: %w", id, err)
			}
			return nil
		},
	}
	return nil
}

// Has reports whether component id is registered.
func (r *ComponentRegistry) Has(id string) bool {
	if r == nil {
		return false
	}
	_, ok := r.entries[id]
	return ok
}

// ValidateEnvelope checks schema version, runs upcasters if needed, and validates payload decoding.
func (r *ComponentRegistry) ValidateEnvelope(id string, env ComponentEnvelope) (ComponentEnvelope, error) {
	if r == nil {
		return env, fmt.Errorf("component registry is nil")
	}
	entry, ok := r.entries[id]
	if !ok {
		return env, fmt.Errorf("unregistered component %q", id)
	}
	curVer := env.SchemaVersion
	raw := env.Payload
	if curVer <= 0 {
		return env, fmt.Errorf("component %q schema version must be > 0, got %d", id, curVer)
	}
	if curVer > entry.SchemaVersion {
		return env, fmt.Errorf("component %q version %d exceeds supported %d", id, curVer, entry.SchemaVersion)
	}
	for curVer < entry.SchemaVersion {
		if entry.Upcast == nil {
			return env, fmt.Errorf("component %q missing upcaster from v%d to v%d", id, curVer, entry.SchemaVersion)
		}
		nextVer, nextRaw, err := entry.Upcast(curVer, raw)
		if err != nil {
			return env, fmt.Errorf("upcast component %q from v%d: %w", id, curVer, err)
		}
		if nextVer <= curVer {
			return env, fmt.Errorf("upcast component %q did not advance version (%d -> %d)", id, curVer, nextVer)
		}
		if nextVer > entry.SchemaVersion {
			return env, fmt.Errorf("upcast component %q version %d exceeds supported %d", id, nextVer, entry.SchemaVersion)
		}
		curVer = nextVer
		raw = nextRaw
	}
	if err := entry.Validate(raw); err != nil {
		return env, err
	}
	return ComponentEnvelope{SchemaVersion: curVer, Payload: raw}, nil
}

type cachedComponent struct {
	id            string
	schemaVersion int
	value         any
	dirty         bool
}

// Entity is the universal simulation object shared by persons, countries, cities, firms, items, and pools.
type Entity struct {
	ID         EntityID                     `json:"id"`
	Kind       EntityKind                   `json:"kind"`
	DefID      string                       `json:"def_id,omitempty"`
	NameRef    TextRef                      `json:"name_ref"`
	LOD        SimLOD                       `json:"lod"`
	LastTick   Tick                         `json:"last_tick"`
	BaseStats  map[StatID]float64           `json:"base_stats,omitempty"`
	Tags       map[string]bool              `json:"tags,omitempty"`
	Components map[string]ComponentEnvelope `json:"components,omitempty"`
	CreatedAt  Tick                         `json:"created_at"`
	Alive      bool                         `json:"alive"`
	compCache  []cachedComponent
	compDirty  bool
}

// FlushComponents lazily marshals dirty cached domain components back into canonical JSON ComponentEnvelopes.
func (e *Entity) FlushComponents() error {
	if e == nil || !e.compDirty || len(e.compCache) == 0 {
		return nil
	}
	for i := range e.compCache {
		cc := &e.compCache[i]
		if !cc.dirty {
			continue
		}
		raw, err := json.Marshal(cc.value)
		if err != nil {
			return fmt.Errorf("marshal component %q: %w", cc.id, err)
		}
		if e.Components == nil {
			e.Components = make(map[string]ComponentEnvelope, len(e.compCache))
		}
		e.Components[cc.id] = ComponentEnvelope{
			SchemaVersion: cc.schemaVersion,
			Payload:       raw,
		}
		cc.dirty = false
	}
	e.compDirty = false
	return nil
}

// FlushAndValidate flushes dirty components and validates any unvalidated component envelopes against reg,
// skipping re-validation on clean components that were already validated at the active schema version.
func (e *Entity) FlushAndValidate(reg *ComponentRegistry) error {
	if e == nil {
		return nil
	}
	if e.compDirty && len(e.compCache) > 0 {
		for i := range e.compCache {
			cc := &e.compCache[i]
			if !cc.dirty {
				continue
			}
			raw, err := json.Marshal(cc.value)
			if err != nil {
				return fmt.Errorf("marshal component %q: %w", cc.id, err)
			}
			env := ComponentEnvelope{
				SchemaVersion: cc.schemaVersion,
				Payload:       raw,
			}
			if reg != nil {
				if entry, ok := reg.entries[cc.id]; ok && cc.schemaVersion == entry.SchemaVersion {
					env.validated = true
				} else {
					var vErr error
					env, vErr = reg.ValidateEnvelope(cc.id, env)
					if vErr != nil {
						return vErr
					}
					env.validated = true
				}
			}
			if e.Components == nil {
				e.Components = make(map[string]ComponentEnvelope, len(e.compCache))
			}
			e.Components[cc.id] = env
			cc.dirty = false
		}
		e.compDirty = false
	}
	if reg == nil || len(e.Components) == 0 {
		return nil
	}
	allValid := true
	for compID, env := range e.Components {
		entry, ok := reg.entries[compID]
		if !ok || !env.validated || env.SchemaVersion != entry.SchemaVersion {
			allValid = false
			break
		}
	}
	if allValid {
		return nil
	}
	compIDs := make([]string, 0, len(e.Components))
	for compID := range e.Components {
		compIDs = append(compIDs, compID)
	}
	slices.Sort(compIDs)
	for _, compID := range compIDs {
		env := e.Components[compID]
		if entry, ok := reg.entries[compID]; ok && env.validated && env.SchemaVersion == entry.SchemaVersion {
			continue
		}
		up, err := reg.ValidateEnvelope(compID, env)
		if err != nil {
			return err
		}
		up.validated = true
		e.Components[compID] = up
	}
	return nil
}

// SetComponent stores val in entity e's zero-JSON hot-path cache under component id using reg's schema version.
// Dirty values are canonically marshaled to JSON envelopes on FlushComponents() / snapshot encoding.
func SetComponent[T any](e *Entity, reg *ComponentRegistry, id string, val T) error {
	if e == nil {
		return fmt.Errorf("set component %q on nil entity", id)
	}
	if reg == nil {
		return fmt.Errorf("component registry is nil")
	}
	entry, ok := reg.entries[id]
	if !ok {
		return fmt.Errorf("component %q not registered", id)
	}
	if entry.valType != nil && reflect.TypeFor[T]() != entry.valType {
		return fmt.Errorf("component %q type mismatch: got %v, want %v", id, reflect.TypeFor[T](), entry.valType)
	}
	for i := range e.compCache {
		if e.compCache[i].id == id {
			if ptr, okPtr := e.compCache[i].value.(*T); okPtr && ptr != nil {
				*ptr = val
				e.compCache[i].schemaVersion = entry.SchemaVersion
				e.compCache[i].dirty = true
			} else {
				cp := val
				e.compCache[i].schemaVersion = entry.SchemaVersion
				e.compCache[i].value = &cp
				e.compCache[i].dirty = true
			}
			e.compDirty = true
			reg.writeSeq.Add(1)
			return nil
		}
	}
	cp := val
	e.compCache = append(e.compCache, cachedComponent{
		id:            id,
		schemaVersion: entry.SchemaVersion,
		value:         &cp,
		dirty:         true,
	})
	e.compDirty = true
	reg.writeSeq.Add(1)
	return nil
}

// BorrowComponent returns a read-only pointer to component id in entity e's cache (decoding on first access).
// Callers MUST NOT mutate fields through the returned pointer without calling SetComponent.
func BorrowComponent[T any](e *Entity, reg *ComponentRegistry, id string) (*T, bool, error) {
	if e == nil {
		return nil, false, nil
	}
	for i := range e.compCache {
		if e.compCache[i].id == id {
			if ptr, okPtr := e.compCache[i].value.(*T); okPtr && ptr != nil {
				return ptr, true, nil
			}
			if typed, okType := e.compCache[i].value.(T); okType {
				cp := typed
				return &cp, true, nil
			}
		}
	}
	if e.Components == nil {
		return nil, false, nil
	}
	env, ok := e.Components[id]
	if !ok {
		return nil, false, nil
	}
	if reg != nil && reg.Has(id) && !env.validated {
		var err error
		env, err = reg.ValidateEnvelope(id, env)
		if err != nil {
			return nil, true, err
		}
		env.validated = true
		e.Components[id] = env
	}
	ptr := new(T)
	if err := json.Unmarshal(env.Payload, ptr); err != nil {
		return nil, true, fmt.Errorf("unmarshal component %q: %w", id, err)
	}
	e.compCache = append(e.compCache, cachedComponent{
		id:            id,
		schemaVersion: env.SchemaVersion,
		value:         ptr,
		dirty:         false,
	})
	return ptr, true, nil
}

// GetComponent reads component id from entity e's hot-path cache, or decodes/upcasts from JSON on first access.
func GetComponent[T any](e *Entity, reg *ComponentRegistry, id string) (T, bool, error) {
	ptr, ok, err := BorrowComponent[T](e, reg, id)
	if !ok || err != nil {
		var zero T
		return zero, ok, err
	}
	return *ptr, true, nil
}

// EntityStore holds all entities with deterministically ID-sorted indexes.
type EntityStore struct {
	NextID EntityID             `json:"next_id"`
	Items  map[EntityID]*Entity `json:"-"`
	byKind map[EntityKind][]EntityID
	byDef  map[string][]EntityID
	allIDs []EntityID
}

// NewEntityStore constructs an empty entity store.
func NewEntityStore() *EntityStore {
	return &EntityStore{
		NextID: 1,
		Items:  make(map[EntityID]*Entity),
		byKind: make(map[EntityKind][]EntityID),
		byDef:  make(map[string][]EntityID),
	}
}

// Add inserts an entity, assigning an EntityID if zero, and updates sorted indexes.
func (s *EntityStore) Add(e Entity) *Entity {
	if e.ID == 0 {
		e.ID = s.NextID
		s.NextID++
	} else if e.ID >= s.NextID {
		s.NextID = e.ID + 1
	}
	if e.BaseStats == nil {
		e.BaseStats = make(map[StatID]float64)
	}
	if e.Tags == nil {
		e.Tags = make(map[string]bool)
	}
	if existing, ok := s.Items[e.ID]; ok {
		s.removeFromIndexes(existing)
	}
	cp := e
	s.Items[cp.ID] = &cp
	s.insertIntoIndexes(&cp)
	return &cp
}

// Get returns the entity with id, or nil if absent.
func (s *EntityStore) Get(id EntityID) *Entity {
	return s.Items[id]
}

// Delete removes an entity and updates sorted indexes.
func (s *EntityStore) Delete(id EntityID) {
	e, ok := s.Items[id]
	if !ok {
		return
	}
	delete(s.Items, id)
	s.removeFromIndexes(e)
}

// ByKind returns an ID-sorted slice of EntityIDs of kind k.
func (s *EntityStore) ByKind(k EntityKind) []EntityID {
	return s.byKind[k]
}

// ByDef returns an ID-sorted slice of EntityIDs with DefID d.
func (s *EntityStore) ByDef(d string) []EntityID {
	return s.byDef[d]
}

// AllIDs returns an ID-sorted slice of every entity ID in the store.
func (s *EntityStore) AllIDs() []EntityID {
	return s.allIDs
}

// RebuildIndexes deterministically reconstructs all derived slices in ascending EntityID order.
func (s *EntityStore) RebuildIndexes() {
	s.byKind = make(map[EntityKind][]EntityID)
	s.byDef = make(map[string][]EntityID)
	s.allIDs = make([]EntityID, 0, len(s.Items))
	for id := range s.Items {
		s.allIDs = append(s.allIDs, id)
	}
	slices.Sort(s.allIDs)
	for _, id := range s.allIDs {
		e := s.Items[id]
		s.byKind[e.Kind] = append(s.byKind[e.Kind], id)
		if e.DefID != "" {
			s.byDef[e.DefID] = append(s.byDef[e.DefID], id)
		}
	}
}

func (s *EntityStore) insertIntoIndexes(e *Entity) {
	s.allIDs = insertSortedEntityID(s.allIDs, e.ID)
	s.byKind[e.Kind] = insertSortedEntityID(s.byKind[e.Kind], e.ID)
	if e.DefID != "" {
		s.byDef[e.DefID] = insertSortedEntityID(s.byDef[e.DefID], e.ID)
	}
}

func (s *EntityStore) removeFromIndexes(e *Entity) {
	s.allIDs = removeSortedEntityID(s.allIDs, e.ID)
	s.byKind[e.Kind] = removeSortedEntityID(s.byKind[e.Kind], e.ID)
	if e.DefID != "" {
		s.byDef[e.DefID] = removeSortedEntityID(s.byDef[e.DefID], e.ID)
	}
}

type entityStoreJSON struct {
	NextID   EntityID  `json:"next_id"`
	Entities []*Entity `json:"entities"`
}

// MarshalJSON encodes entities as a canonically ID-sorted slice.
func (s *EntityStore) MarshalJSON() ([]byte, error) {
	list := make([]*Entity, 0, len(s.allIDs))
	if len(s.allIDs) != len(s.Items) {
		s.RebuildIndexes()
	}
	for _, id := range s.allIDs {
		e := s.Items[id]
		if err := e.FlushComponents(); err != nil {
			return nil, fmt.Errorf("flush entity %d components: %w", id, err)
		}
		list = append(list, e)
	}
	return json.Marshal(entityStoreJSON{NextID: s.NextID, Entities: list})
}

// UnmarshalJSON decodes entities and rebuilds sorted indexes.
func (s *EntityStore) UnmarshalJSON(data []byte) error {
	var raw entityStoreJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal entity store: %w", err)
	}
	s.NextID = raw.NextID
	s.Items = make(map[EntityID]*Entity, len(raw.Entities))
	for _, e := range raw.Entities {
		if e == nil {
			continue
		}
		if e.BaseStats == nil {
			e.BaseStats = make(map[StatID]float64)
		}
		if e.Tags == nil {
			e.Tags = make(map[string]bool)
		}
		s.Items[e.ID] = e
	}
	s.RebuildIndexes()
	return nil
}

func insertSortedEntityID(slice []EntityID, id EntityID) []EntityID {
	idx, found := slices.BinarySearch(slice, id)
	if found {
		return slice
	}
	return slices.Insert(slice, idx, id)
}

func removeSortedEntityID(slice []EntityID, id EntityID) []EntityID {
	idx, found := slices.BinarySearch(slice, id)
	if !found {
		return slice
	}
	return slices.Delete(slice, idx, idx+1)
}

package kernel

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Canonical relation kinds spanning spatial, social, economic, and geopolitical layers.
const (
	RelLocatedIn        = "located_in"
	RelRouteTo          = "route_to"
	RelEmployedBy       = "employed_by"
	RelOwns             = "owns"
	RelOwes             = "owes"
	RelSanctions        = "sanctions"
	RelTradePact        = "trade_pact"
	RelTariffs          = "tariffs"
	RelHistoricalScar   = "historical_scar"
	RelParent           = "parent"
	RelSibling          = "sibling"
	RelGrandparent      = "grandparent"
	RelGrandchild       = "grandchild"
	RelGreatGrandparent = "great_grandparent"
	RelGreatGrandchild  = "great_grandchild"
	RelAuntUncle        = "aunt_uncle"
	RelNieceNephew      = "niece_nephew"
	RelCousin           = "cousin"
	RelInLaw            = "in_law"
	RelSpouse           = "spouse"
	RelCivilPartner     = "civil_partner"
	RelChild            = "child"
	RelFriend           = "friend"
	RelRoommate         = "roommate"
	RelRival            = "rival"
	RelMentor           = "mentor"
	RelPeer             = "parallel_peer"
	RelAppMatch         = "app_match"
	RelAcquaintance     = "acquaintance"
	RelColleague        = "colleague"
	RelBoss             = "boss"
	RelPartner          = "partner"
	RelFling            = "fling"
	RelExPartner        = "ex_partner"
	RelExSpouse         = "ex_spouse"
	RelGuardian         = "guardian"
	RelTeacher          = "teacher"
	RelCoach            = "coach"
	RelProfessor        = "professor"
	RelProtege          = "protege"
	RelInvestor         = "investor"
	RelClient           = "client"
	RelServicePro       = "service_pro"
	RelFixer            = "fixer"
	RelSyndicateContact = "syndicate_contact"
	RelCorruptOfficial  = "corrupt_official"
)

// Relation is a typed, attributed edge between any two entities.
type Relation struct {
	ID        RelationID         `json:"id"`
	From      EntityID           `json:"from"`
	To        EntityID           `json:"to"`
	Kind      string             `json:"kind"`
	Strength  float64            `json:"strength"`
	Symmetric bool               `json:"symmetric"`
	Meta      map[string]float64 `json:"meta,omitempty"`
	Tags      []string           `json:"tags,omitempty"`
	CreatedAt Tick               `json:"created_at"`
	ExpiresAt Tick               `json:"expires_at"` // 0 means permanent
}

// OtherEnd returns the counterpart entity on an edge relative to self.
func (r *Relation) OtherEnd(self EntityID) EntityID {
	if r.From == self {
		return r.To
	}
	return r.From
}

// RelationGraph is an indexed multigraph with O(1) outgoing, incoming, kind, and expiry lookups.
// All index slices are maintained in strict ascending RelationID order (no swap-delete).
type RelationGraph struct {
	NextID    RelationID               `json:"next_id"`
	Edges     map[RelationID]*Relation `json:"-"`
	outgoing  map[EntityID][]RelationID
	incoming  map[EntityID][]RelationID
	byKind    map[string][]RelationID
	byExpiry  map[Tick][]RelationID
	allIDs    []RelationID
	rev       uint64
	minExpiry Tick
}

// Revision returns a non-serialized monotonic revision counter bumped on Add, Remove, and RebuildIndexes.
func (g *RelationGraph) Revision() uint64 {
	if g == nil {
		return 0
	}
	return g.rev
}

// NewRelationGraph creates an empty indexed graph.
func NewRelationGraph() *RelationGraph {
	return &RelationGraph{
		NextID:   1,
		Edges:    make(map[RelationID]*Relation),
		outgoing: make(map[EntityID][]RelationID),
		incoming: make(map[EntityID][]RelationID),
		byKind:   make(map[string][]RelationID),
		byExpiry: make(map[Tick][]RelationID),
	}
}

// Add inserts or replaces a relation. Symmetric relations canonicalize endpoints to (min(From,To), max(From,To)).
func (g *RelationGraph) Add(r Relation) *Relation {
	if r.ID == 0 {
		r.ID = g.NextID
		g.NextID++
	} else if r.ID >= g.NextID {
		g.NextID = r.ID + 1
	}
	if r.Symmetric && r.From > r.To {
		r.From, r.To = r.To, r.From
	}
	if r.Meta == nil {
		r.Meta = make(map[string]float64)
	}
	if len(r.Tags) > 1 {
		tags := slices.Clone(r.Tags)
		slices.Sort(tags)
		r.Tags = slices.Compact(tags)
	}
	if existing, ok := g.Edges[r.ID]; ok {
		g.unindexEdge(existing)
	}
	cp := r
	g.Edges[cp.ID] = &cp
	g.indexEdge(&cp)
	g.rev++
	return &cp
}

// Get returns the relation by ID, or nil if absent.
func (g *RelationGraph) Get(id RelationID) *Relation {
	return g.Edges[id]
}

// Remove deletes an edge by ID and cleans all derived indexes.
func (g *RelationGraph) Remove(id RelationID) {
	e, ok := g.Edges[id]
	if !ok {
		return
	}
	delete(g.Edges, id)
	g.unindexEdge(e)
	g.rev++
}

// Expire removes all edges whose ExpiresAt > 0 and ExpiresAt <= tick in deterministic ID order.
func expireByTick[ID any](byExpiry map[Tick][]ID, minExpiry *Tick, tick Tick, remove func(ID)) {
	if len(byExpiry) == 0 || (*minExpiry > 0 && tick < *minExpiry) {
		return
	}
	var due []Tick
	var nextMin Tick
	for t := range byExpiry {
		if t > 0 && t <= tick {
			due = append(due, t)
		} else if t > 0 && (nextMin == 0 || t < nextMin) {
			nextMin = t
		}
	}
	slices.Sort(due)
	for _, t := range due {
		ids := slices.Clone(byExpiry[t])
		delete(byExpiry, t)
		for _, id := range ids {
			remove(id)
		}
	}
	*minExpiry = nextMin
}

func (g *RelationGraph) Expire(tick Tick) {
	expireByTick(g.byExpiry, &g.minExpiry, tick, g.Remove)
}

// Outgoing returns all edges leaving from (filtered by kind if non-empty) in ascending RelationID order.
func (g *RelationGraph) Outgoing(from EntityID, kind string) []*Relation {
	ids := g.outgoing[from]
	if len(ids) == 0 {
		return nil
	}
	out := make([]*Relation, 0, len(ids))
	for _, id := range ids {
		e := g.Edges[id]
		if e != nil && (kind == "" || e.Kind == kind) {
			out = append(out, e)
		}
	}
	return out
}

// ForEachOutgoing iterates all edges leaving from matching kind (or all kinds if empty)
// in ascending RelationID order without allocating a slice. Returning false from fn stops iteration.
func (g *RelationGraph) ForEachOutgoing(from EntityID, kind string, fn func(*Relation) bool) {
	ids := g.outgoing[from]
	if len(ids) == 0 {
		return
	}
	for _, id := range ids {
		e := g.Edges[id]
		if e != nil && (kind == "" || e.Kind == kind) {
			if !fn(e) {
				return
			}
		}
	}
}

// HasOutgoingKind reports whether entity from has at least one outgoing edge matching kind
// without allocating a slice.
func (g *RelationGraph) HasOutgoingKind(from EntityID, kind string) bool {
	ids := g.outgoing[from]
	if len(ids) == 0 {
		return false
	}
	if kind == "" {
		return true
	}
	for _, id := range ids {
		if e := g.Edges[id]; e != nil && e.Kind == kind {
			return true
		}
	}
	return false
}

// Incoming returns all edges entering to (filtered by kind if non-empty) in ascending RelationID order.
func (g *RelationGraph) Incoming(to EntityID, kind string) []*Relation {
	ids := g.incoming[to]
	if len(ids) == 0 {
		return nil
	}
	out := make([]*Relation, 0, len(ids))
	for _, id := range ids {
		e := g.Edges[id]
		if e != nil && (kind == "" || e.Kind == kind) {
			out = append(out, e)
		}
	}
	return out
}

// ByKind returns all edges of kind in ascending RelationID order.
func (g *RelationGraph) ByKind(kind string) []*Relation {
	ids := g.byKind[kind]
	if len(ids) == 0 {
		return nil
	}
	out := make([]*Relation, 0, len(ids))
	for _, id := range ids {
		if e := g.Edges[id]; e != nil {
			out = append(out, e)
		}
	}
	return out
}

// FindBetween returns all RelationIDs matching kind (or any kind if empty) between a and b,
// sorted by ascending RelationID to support multigraphs cleanly.
func (g *RelationGraph) FindBetween(a, b EntityID, kind string) []RelationID {
	var matches []RelationID
	for _, id := range g.outgoing[a] {
		e := g.Edges[id]
		if e == nil {
			continue
		}
		if kind != "" && e.Kind != kind {
			continue
		}
		if (e.From == a && e.To == b) || (e.Symmetric && e.From == b && e.To == a) {
			matches = append(matches, id)
		}
	}
	return matches
}

// RebuildIndexes reconstructs every index in canonical ascending RelationID order.
func (g *RelationGraph) RebuildIndexes() {
	g.outgoing = make(map[EntityID][]RelationID)
	g.incoming = make(map[EntityID][]RelationID)
	g.byKind = make(map[string][]RelationID)
	g.byExpiry = make(map[Tick][]RelationID)
	g.allIDs = make([]RelationID, 0, len(g.Edges))
	g.minExpiry = 0

	for id := range g.Edges {
		g.allIDs = append(g.allIDs, id)
	}
	slices.Sort(g.allIDs)
	for _, id := range g.allIDs {
		e := g.Edges[id]
		g.appendEdgeToIndexes(e)
	}
	g.rev++
}

func (g *RelationGraph) indexEdge(e *Relation) {
	g.allIDs = insertSortedRelID(g.allIDs, e.ID)
	g.outgoing[e.From] = insertSortedRelID(g.outgoing[e.From], e.ID)
	g.incoming[e.To] = insertSortedRelID(g.incoming[e.To], e.ID)
	if e.Symmetric && e.From != e.To {
		g.outgoing[e.To] = insertSortedRelID(g.outgoing[e.To], e.ID)
		g.incoming[e.From] = insertSortedRelID(g.incoming[e.From], e.ID)
	}
	g.byKind[e.Kind] = insertSortedRelID(g.byKind[e.Kind], e.ID)
	if e.ExpiresAt > 0 {
		g.byExpiry[e.ExpiresAt] = insertSortedRelID(g.byExpiry[e.ExpiresAt], e.ID)
		if g.minExpiry == 0 || e.ExpiresAt < g.minExpiry {
			g.minExpiry = e.ExpiresAt
		}
	}
}

func (g *RelationGraph) appendEdgeToIndexes(e *Relation) {
	g.outgoing[e.From] = append(g.outgoing[e.From], e.ID)
	g.incoming[e.To] = append(g.incoming[e.To], e.ID)
	if e.Symmetric && e.From != e.To {
		g.outgoing[e.To] = append(g.outgoing[e.To], e.ID)
		g.incoming[e.From] = append(g.incoming[e.From], e.ID)
	}
	g.byKind[e.Kind] = append(g.byKind[e.Kind], e.ID)
	if e.ExpiresAt > 0 {
		g.byExpiry[e.ExpiresAt] = append(g.byExpiry[e.ExpiresAt], e.ID)
		if g.minExpiry == 0 || e.ExpiresAt < g.minExpiry {
			g.minExpiry = e.ExpiresAt
		}
	}
}

func (g *RelationGraph) unindexEdge(e *Relation) {
	g.allIDs = removeSortedRelID(g.allIDs, e.ID)
	g.outgoing[e.From] = removeSortedRelID(g.outgoing[e.From], e.ID)
	if len(g.outgoing[e.From]) == 0 {
		delete(g.outgoing, e.From)
	}
	g.incoming[e.To] = removeSortedRelID(g.incoming[e.To], e.ID)
	if len(g.incoming[e.To]) == 0 {
		delete(g.incoming, e.To)
	}
	if e.Symmetric && e.From != e.To {
		g.outgoing[e.To] = removeSortedRelID(g.outgoing[e.To], e.ID)
		if len(g.outgoing[e.To]) == 0 {
			delete(g.outgoing, e.To)
		}
		g.incoming[e.From] = removeSortedRelID(g.incoming[e.From], e.ID)
		if len(g.incoming[e.From]) == 0 {
			delete(g.incoming, e.From)
		}
	}
	g.byKind[e.Kind] = removeSortedRelID(g.byKind[e.Kind], e.ID)
	if len(g.byKind[e.Kind]) == 0 {
		delete(g.byKind, e.Kind)
	}
	if e.ExpiresAt > 0 {
		g.byExpiry[e.ExpiresAt] = removeSortedRelID(g.byExpiry[e.ExpiresAt], e.ID)
		if len(g.byExpiry[e.ExpiresAt]) == 0 {
			delete(g.byExpiry, e.ExpiresAt)
		}
	}
}

type relationGraphJSON struct {
	NextID RelationID  `json:"next_id"`
	Edges  []*Relation `json:"edges"`
}

// MarshalJSON encodes all edges in ascending RelationID order.
func (g *RelationGraph) MarshalJSON() ([]byte, error) {
	if len(g.allIDs) != len(g.Edges) {
		g.RebuildIndexes()
	}
	list := make([]*Relation, 0, len(g.allIDs))
	for _, id := range g.allIDs {
		list = append(list, g.Edges[id])
	}
	return json.Marshal(relationGraphJSON{NextID: g.NextID, Edges: list})
}

// UnmarshalJSON decodes edges and deterministically rebuilds all lookup indexes.
func (g *RelationGraph) UnmarshalJSON(data []byte) error {
	var raw relationGraphJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal relation graph: %w", err)
	}
	g.NextID = raw.NextID
	g.Edges = make(map[RelationID]*Relation, len(raw.Edges))
	for _, e := range raw.Edges {
		if e == nil {
			continue
		}
		if e.Meta == nil {
			e.Meta = make(map[string]float64)
		}
		g.Edges[e.ID] = e
	}
	g.RebuildIndexes()
	return nil
}

func insertSortedRelID(slice []RelationID, id RelationID) []RelationID {
	idx, found := slices.BinarySearch(slice, id)
	if found {
		return slice
	}
	return slices.Insert(slice, idx, id)
}

func removeSortedRelID(slice []RelationID, id RelationID) []RelationID {
	idx, found := slices.BinarySearch(slice, id)
	if !found {
		return slice
	}
	return slices.Delete(slice, idx, idx+1)
}

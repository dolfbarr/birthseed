package modern

import (
	"slices"

	"birthseed/internal/kernel"
)

// Autonomous NPC population, fertility, and sovereign bond caps (v0.21.2).
// Prevents unbounded entity growth across 100-year soaks while keeping 3-generation family trees lively.
const (
	MaxAutonomousLivingPersons = 44
	MaxAutonomousNPCChildren   = 2
	MaxAutonomousNPCBonds      = 2
)

// EffectiveDynastyGeneration returns 1-based dynasty generation (treating unset pre-v0.21.2 saves as Gen 1).
func EffectiveDynastyGeneration(pc PersonComponent) int {
	if pc.DynastyGeneration <= 0 {
		return 1
	}
	return pc.DynastyGeneration
}

// CanDesignateHeirloom reports whether an owned item is a physical store durable eligible for heirloom status.
func CanDesignateHeirloom(ic ItemComponent) bool {
	return ic.Surface == string(kernel.SurfaceStore)
}

// HeirloomResaleBonusBps returns cumulative provenance appreciation in basis points (+8% per inherited generation, capped at +40%).
func HeirloomResaleBonusBps(genCount int) int64 {
	if genCount <= 1 {
		return 0
	}
	inherited := genCount - 1
	if inherited > 5 {
		inherited = 5
	}
	return int64(inherited) * 800
}

// HeirloomPrestigeBonus returns reputation boost (+1.5 per inherited heirloom, capped at +6.0) on succession.
func HeirloomPrestigeBonus(heirloomCount int) float64 {
	if heirloomCount <= 0 {
		return 0
	}
	bonus := float64(heirloomCount) * 1.5
	if bonus > 6.0 {
		return 6.0
	}
	return bonus
}

// AllKinRelKinds returns all canonical family relation kinds (blood kin + in-laws) in deterministic order.
func AllKinRelKinds() []string {
	return []string{
		kernel.RelParent,
		kernel.RelChild,
		kernel.RelSibling,
		kernel.RelGrandparent,
		kernel.RelGrandchild,
		kernel.RelGreatGrandparent,
		kernel.RelGreatGrandchild,
		kernel.RelAuntUncle,
		kernel.RelNieceNephew,
		kernel.RelCousin,
		kernel.RelInLaw,
	}
}

// HasForbiddenRomanticEdge checks both directions of the relation graph for blood kin or active in-laws.
func HasForbiddenRomanticEdge(g *kernel.RelationGraph, a, b kernel.EntityID) bool {
	if g == nil || a == 0 || b == 0 || a == b {
		return true
	}
	for _, k := range AllKinRelKinds() {
		if len(g.FindBetween(a, b, k)) > 0 || len(g.FindBetween(b, a, k)) > 0 {
			return true
		}
	}
	return false
}

// HasForbiddenRomanticEdgeInCountry evaluates kinship romance/marriage legality under iso3 family law.
// First-cousin (RelCousin) unions are allowed only in jurisdictions where IsFirstCousinMarriageLegal(iso3) is true.
func HasForbiddenRomanticEdgeInCountry(g *kernel.RelationGraph, a, b kernel.EntityID, iso3 string) bool {
	if g == nil || a == 0 || b == 0 || a == b {
		return true
	}
	cousinAllowed := IsFirstCousinMarriageLegal(iso3)
	for _, k := range AllKinRelKinds() {
		if k == kernel.RelCousin && cousinAllowed {
			continue
		}
		if len(g.FindBetween(a, b, k)) > 0 || len(g.FindBetween(b, a, k)) > 0 {
			return true
		}
	}
	return false
}

func addDirectedKinIfMissing(ws *kernel.WorldState, from, to kernel.EntityID, kind string, strength float64, tags []string) {
	if ws == nil || ws.Graph == nil || from == 0 || to == 0 || from == to {
		return
	}
	if len(ws.Graph.FindBetween(from, to, kind)) > 0 {
		return
	}
	ws.Graph.Add(kernel.Relation{
		From:      from,
		To:        to,
		Kind:      kind,
		Symmetric: false,
		Strength:  strength,
		Tags:      tags,
		CreatedAt: ws.Clock.Tick,
	})
}

func addSymmetricKinIfMissing(ws *kernel.WorldState, a, b kernel.EntityID, kind string, strength float64) {
	if ws == nil || ws.Graph == nil || a == 0 || b == 0 || a == b {
		return
	}
	if len(ws.Graph.FindBetween(a, b, kind)) > 0 || len(ws.Graph.FindBetween(b, a, kind)) > 0 {
		return
	}
	ws.Graph.Add(kernel.Relation{
		From:      a,
		To:        b,
		Kind:      kind,
		Symmetric: true,
		Strength:  strength,
		CreatedAt: ws.Clock.Tick,
	})
}

func sortedUniqueEntityIDs(ids []kernel.EntityID, exclude ...kernel.EntityID) []kernel.EntityID {
	if len(ids) == 0 {
		return nil
	}
	out := make([]kernel.EntityID, 0, len(ids))
	for _, id := range ids {
		if id == 0 || slices.Contains(exclude, id) || slices.Contains(out, id) {
			continue
		}
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func collectConnectedIDs(ws *kernel.WorldState, center kernel.EntityID, relKind string) []kernel.EntityID {
	if ws == nil || ws.Graph == nil || center == 0 {
		return nil
	}
	var ids []kernel.EntityID
	for _, e := range ws.Graph.Outgoing(center, relKind) {
		ids = append(ids, e.To)
	}
	for _, e := range ws.Graph.Incoming(center, relKind) {
		ids = append(ids, e.From)
	}
	return sortedUniqueEntityIDs(ids, center)
}

// WireExtendedKinEdges deterministically connects a newborn/adopted child to parents, siblings,
// grandparents, aunts/uncles, and cousins without consuming RNG state.
func WireExtendedKinEdges(ws *kernel.WorldState, parentA, parentB, childID kernel.EntityID) {
	if ws == nil || ws.Graph == nil || childID == 0 {
		return
	}
	parents := sortedUniqueEntityIDs([]kernel.EntityID{parentA, parentB}, childID)
	if len(parents) == 0 {
		return
	}

	var siblingIDs, grandparentIDs, greatGrandparentIDs, auntUncleIDs, cousinIDs []kernel.EntityID
	for _, pid := range parents {
		addDirectedKinIfMissing(ws, pid, childID, kernel.RelChild, 85, nil)
		addDirectedKinIfMissing(ws, childID, pid, kernel.RelParent, 85, nil)

		// Existing children of this parent become siblings.
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelChild) {
			if e.To != childID {
				siblingIDs = append(siblingIDs, e.To)
			}
		}
		// Parents of this parent become grandparents (check both parent outgoing and child incoming).
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelParent) {
			grandparentIDs = append(grandparentIDs, e.To)
		}
		for _, e := range ws.Graph.Incoming(pid, kernel.RelChild) {
			grandparentIDs = append(grandparentIDs, e.From)
		}
		// Grandparents of this parent become great-grandparents (4th generation).
		for _, e := range ws.Graph.Outgoing(pid, kernel.RelGrandparent) {
			greatGrandparentIDs = append(greatGrandparentIDs, e.To)
		}
		for _, e := range ws.Graph.Incoming(pid, kernel.RelGrandchild) {
			greatGrandparentIDs = append(greatGrandparentIDs, e.From)
		}
		// Siblings of this parent become aunts/uncles; their children become cousins.
		for _, auID := range collectConnectedIDs(ws, pid, kernel.RelSibling) {
			auntUncleIDs = append(auntUncleIDs, auID)
			for _, ce := range ws.Graph.Outgoing(auID, kernel.RelChild) {
				cousinIDs = append(cousinIDs, ce.To)
			}
		}
	}

	for _, sibID := range sortedUniqueEntityIDs(siblingIDs, childID) {
		addSymmetricKinIfMissing(ws, childID, sibID, kernel.RelSibling, 75)
	}
	gpExcl := append([]kernel.EntityID{childID}, parents...)
	resolvedGPs := sortedUniqueEntityIDs(grandparentIDs, gpExcl...)
	for _, gpID := range resolvedGPs {
		addDirectedKinIfMissing(ws, gpID, childID, kernel.RelGrandchild, 72, nil)
		addDirectedKinIfMissing(ws, childID, gpID, kernel.RelGrandparent, 72, nil)
		// Also traverse parents of each grandparent so 4th-gen edges link even on older saves.
		for _, e := range ws.Graph.Outgoing(gpID, kernel.RelParent) {
			greatGrandparentIDs = append(greatGrandparentIDs, e.To)
		}
		for _, e := range ws.Graph.Incoming(gpID, kernel.RelChild) {
			greatGrandparentIDs = append(greatGrandparentIDs, e.From)
		}
	}
	ggpExcl := append(slices.Clone(gpExcl), resolvedGPs...)
	for _, ggpID := range sortedUniqueEntityIDs(greatGrandparentIDs, ggpExcl...) {
		addDirectedKinIfMissing(ws, ggpID, childID, kernel.RelGreatGrandchild, 66, nil)
		addDirectedKinIfMissing(ws, childID, ggpID, kernel.RelGreatGrandparent, 66, nil)
	}
	for _, auID := range sortedUniqueEntityIDs(auntUncleIDs, gpExcl...) {
		addDirectedKinIfMissing(ws, auID, childID, kernel.RelNieceNephew, 62, nil)
		addDirectedKinIfMissing(ws, childID, auID, kernel.RelAuntUncle, 62, nil)
	}
	for _, cousID := range sortedUniqueEntityIDs(cousinIDs, gpExcl...) {
		addSymmetricKinIfMissing(ws, childID, cousID, kernel.RelCousin, 58)
	}
}

// WireInLawEdges deterministically wires symmetric RelInLaw edges between each spouse
// and the living or deceased parents and siblings of the other spouse.
func WireInLawEdges(ws *kernel.WorldState, spouseA, spouseB kernel.EntityID) {
	if ws == nil || ws.Graph == nil || spouseA == 0 || spouseB == 0 || spouseA == spouseB {
		return
	}
	linkOneSide := func(selfID, otherID kernel.EntityID) {
		var rels []kernel.EntityID
		for _, e := range ws.Graph.Outgoing(otherID, kernel.RelParent) {
			rels = append(rels, e.To)
		}
		for _, e := range ws.Graph.Incoming(otherID, kernel.RelChild) {
			rels = append(rels, e.From)
		}
		rels = append(rels, collectConnectedIDs(ws, otherID, kernel.RelSibling)...)
		for _, rid := range sortedUniqueEntityIDs(rels, selfID, otherID) {
			isBlood := false
			for _, bk := range []string{kernel.RelParent, kernel.RelChild, kernel.RelSibling, kernel.RelGrandparent, kernel.RelGrandchild, kernel.RelGreatGrandparent, kernel.RelGreatGrandchild, kernel.RelAuntUncle, kernel.RelNieceNephew, kernel.RelCousin} {
				if len(ws.Graph.FindBetween(selfID, rid, bk)) > 0 || len(ws.Graph.FindBetween(rid, selfID, bk)) > 0 {
					isBlood = true
					break
				}
			}
			if isBlood {
				continue
			}
			addSymmetricKinIfMissing(ws, selfID, rid, kernel.RelInLaw, 52)
		}
	}
	linkOneSide(spouseA, spouseB)
	linkOneSide(spouseB, spouseA)
}

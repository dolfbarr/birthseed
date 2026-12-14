package modern

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestDynastyHelpersExtendedKinAndInLaws(t *testing.T) {
	t.Parallel()

	var emptyPC PersonComponent
	if EffectiveDynastyGeneration(emptyPC) != 1 {
		t.Fatalf("expected unset gen -> 1, got %d", EffectiveDynastyGeneration(emptyPC))
	}
	if EffectiveDynastyGeneration(PersonComponent{DynastyGeneration: 3}) != 3 {
		t.Fatal("expected gen 3")
	}

	if !CanDesignateHeirloom(ItemComponent{Surface: string(kernel.SurfaceStore)}) {
		t.Fatal("expected store item eligible for heirloom")
	}
	if CanDesignateHeirloom(ItemComponent{Surface: string(kernel.SurfaceCredential)}) {
		t.Fatal("expected credential ineligible for heirloom")
	}
	if HeirloomResaleBonusBps(1) != 0 || HeirloomResaleBonusBps(2) != 800 || HeirloomResaleBonusBps(10) != 4000 {
		t.Fatalf("unexpected heirloom resale bps: g1=%d g2=%d g10=%d", HeirloomResaleBonusBps(1), HeirloomResaleBonusBps(2), HeirloomResaleBonusBps(10))
	}
	if HeirloomPrestigeBonus(0) != 0 || HeirloomPrestigeBonus(2) != 3.0 || HeirloomPrestigeBonus(8) != 6.0 {
		t.Fatalf("unexpected prestige bonus: %v", HeirloomPrestigeBonus(2))
	}

	base := EstimateItemResaleValue(ItemComponent{
		Surface: string(kernel.SurfaceStore), Currency: "usd", PurchasePrice: 100_000, Liquidity: 0.70, AcquiredTick: 10,
	}, 10)
	heirloomG3 := EstimateItemResaleValue(ItemComponent{
		Surface: string(kernel.SurfaceStore), Currency: "usd", PurchasePrice: 100_000, Liquidity: 0.70, AcquiredTick: 10,
		IsHeirloom: true, HeirloomGenCount: 3,
	}, 10)
	if base != 70_000 || heirloomG3 != 81_200 {
		t.Fatalf("expected resale base=70000 heirloomG3=81200 (+16%%), got base=%d g3=%d", base, heirloomG3)
	}

	ws := kernel.NewWorldState(212, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	gp := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	pA := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	aunt := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	auntSpouse := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	pB := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	pBSib := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	cousin := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	firstChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	secondChild := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID
	unrelated := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true}).ID

	ws.Graph.Add(kernel.Relation{From: pA, To: gp, Kind: kernel.RelParent, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: gp, To: pA, Kind: kernel.RelChild, Strength: 80})
	ws.Graph.Add(kernel.Relation{From: pA, To: aunt, Kind: kernel.RelSibling, Symmetric: true, Strength: 75})
	ws.Graph.Add(kernel.Relation{From: aunt, To: cousin, Kind: kernel.RelChild, Strength: 85})
	ws.Graph.Add(kernel.Relation{From: pB, To: pBSib, Kind: kernel.RelSibling, Symmetric: true, Strength: 75})

	WireInLawEdges(ws, pA, pB)
	if len(ws.Graph.FindBetween(pA, pBSib, kernel.RelInLaw)) != 1 || len(ws.Graph.FindBetween(pB, aunt, kernel.RelInLaw)) != 1 {
		t.Fatal("expected WireInLawEdges between spouses and siblings")
	}
	if !HasForbiddenRomanticEdge(ws.Graph, pA, pBSib) || HasForbiddenRomanticEdge(ws.Graph, pA, unrelated) {
		t.Fatal("expected in-law forbidden romantically and unrelated allowed")
	}

	WireExtendedKinEdges(ws, pA, pB, firstChild)
	WireExtendedKinEdges(ws, pA, pB, secondChild)

	if len(ws.Graph.FindBetween(firstChild, secondChild, kernel.RelSibling)) != 1 {
		t.Fatal("expected sibling edge between co-children")
	}
	if len(ws.Graph.FindBetween(gp, secondChild, kernel.RelGrandchild)) != 1 ||
		len(ws.Graph.FindBetween(secondChild, gp, kernel.RelGrandparent)) != 1 {
		t.Fatal("expected reciprocal grandparent/grandchild edges")
	}
	if len(ws.Graph.FindBetween(aunt, secondChild, kernel.RelNieceNephew)) != 1 ||
		len(ws.Graph.FindBetween(secondChild, aunt, kernel.RelAuntUncle)) != 1 {
		t.Fatal("expected reciprocal aunt/niece_nephew edges")
	}
	if len(ws.Graph.FindBetween(secondChild, cousin, kernel.RelCousin)) != 1 {
		t.Fatal("expected cousin edge between children of siblings")
	}
	if !IsBloodRelativeKind(kernel.RelGrandchild) || !IsBloodRelativeKind(kernel.RelCousin) || !IsBloodRelativeKind(kernel.RelNieceNephew) {
		t.Fatal("expected new blood kin recognized by IsBloodRelativeKind")
	}
	if IsBloodRelativeKind(kernel.RelInLaw) {
		t.Fatal("expected RelInLaw NOT to be a blood relative")
	}
	if ClassifyContactCategory(&kernel.Relation{Kind: kernel.RelInLaw}, true) != ContactCatFamily ||
		CircleForRelation(&kernel.Relation{Kind: kernel.RelCousin}) != CircleFamily {
		t.Fatal("expected RelInLaw & RelCousin grouped in ContactCatFamily / CircleFamily")
	}
	if aGC, _ := BereavementShockParams(kernel.RelGrandchild, 10, 65, 100, 12, 101); aGC != 12 {
		t.Fatalf("expected RelGrandchild bereavement acute=12 at strength 100, got %v", aGC)
	}
	if aNN, _ := BereavementShockParams(kernel.RelNieceNephew, 20, 40, 100, 12, 102); aNN != 8 {
		t.Fatalf("expected RelNieceNephew bereavement acute=8 at strength 100, got %v", aNN)
	}
	if aCous, tCous := BereavementShockParams(kernel.RelCousin, 30, 30, 100, 12, 103); aCous != 6 || tCous.InitialLoad != 3 {
		t.Fatalf("expected RelCousin bereavement acute=6 L0=3 at strength 100, got %v %v", aCous, tCous.InitialLoad)
	}
	if aLaw, tLaw := BereavementShockParams(kernel.RelInLaw, 45, 35, 100, 12, 104); aLaw != 6 || tLaw.InitialLoad != 3 {
		t.Fatalf("expected RelInLaw bereavement acute=6 L0=3 at strength 100, got %v %v", aLaw, tLaw.InitialLoad)
	}
	_ = auntSpouse
}

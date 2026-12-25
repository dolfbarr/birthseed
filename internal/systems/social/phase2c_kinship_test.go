package social

import (
	"testing"

	"birthseed/internal/kernel"
)

func TestAUD12_AuntNieceDirectedKinshipNotInverted(t *testing.T) {
	t.Parallel()

	ws := kernel.NewWorldState(202612, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	active := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	baby := ws.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws.ActiveActorID = active.ID

	// Bidirectional asymmetric kinship: active -> baby is RelNieceNephew; baby -> active is RelAuntUncle.
	ws.Graph.Add(kernel.Relation{From: active.ID, To: baby.ID, Kind: kernel.RelNieceNephew, Strength: 60})
	ws.Graph.Add(kernel.Relation{From: baby.ID, To: active.ID, Kind: kernel.RelAuntUncle, Strength: 60})

	if got := isKinOfActiveActor(ws, baby.ID); got != kernel.RelNieceNephew {
		t.Fatalf("expected sibling's newborn to resolve as %q, got %q (AUD-12)", kernel.RelNieceNephew, got)
	}

	// Even if only the reverse edge baby -> active (RelAuntUncle) exists, invert to RelNieceNephew.
	ws2 := kernel.NewWorldState(202613, kernel.DefaultMonthlyCalendar(), nil, 1, 2, 3)
	active2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	baby2 := ws2.Entities.Add(kernel.Entity{Kind: kernel.KindPerson, Alive: true})
	ws2.ActiveActorID = active2.ID
	ws2.Graph.Add(kernel.Relation{From: baby2.ID, To: active2.ID, Kind: kernel.RelAuntUncle, Strength: 60})

	if got := isKinOfActiveActor(ws2, baby2.ID); got != kernel.RelNieceNephew {
		t.Fatalf("expected reverse-only RelAuntUncle edge to invert to %q, got %q (AUD-12)", kernel.RelNieceNephew, got)
	}
}

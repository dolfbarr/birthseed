package sim

import (
	"slices"

	"birthseed/internal/domain/modern"
	"birthseed/internal/kernel"
)

// runAnnualGC performs lineage-safe annual garbage collection of unreferenced dead non-person
// entities (firms, loans, matured items/bonds/CDs), stale expired contracts (>12 ticks old),
// and zero-balance dead ledger accounts.
//
// Invariant: KindPerson entities are NEVER deleted so family trees, memorials, heirs, and
// chronicle references remain intact across multi-generational runs.
func (e *Engine) runAnnualGC(currentTick kernel.Tick) {
	if e == nil || e.State == nil || e.State.Entities == nil {
		return
	}
	ws := e.State

	// 1. Collect all entity IDs still referenced by live structures (chronicle, interrupts, opportunities,
	// active contracts, properties) so no active reference can ever dangle.
	referenced := make(map[kernel.EntityID]struct{}, 64)
	markTextRef := func(ref kernel.TextRef) {
		for _, pv := range ref.Params {
			if pv.Kind == kernel.ParamEntityRef && pv.EntityID != 0 {
				referenced[pv.EntityID] = struct{}{}
			}
		}
	}
	for _, ce := range ws.Chronicle {
		if ce.ActorID != 0 {
			referenced[ce.ActorID] = struct{}{}
		}
		markTextRef(ce.Text)
		if ce.Cause != nil {
			markTextRef(*ce.Cause)
		}
	}
	for _, pi := range ws.PendingInterrupts {
		markTextRef(pi.Title)
		markTextRef(pi.Body)
	}
	for _, opp := range ws.Opportunities {
		markTextRef(opp.Title)
		markTextRef(opp.Detail)
		if opp.TargetID != 0 {
			referenced[opp.TargetID] = struct{}{}
		}
	}
	for _, pid := range ws.Entities.ByKind(kernel.KindProperty) {
		pEnt := ws.Entities.Get(pid)
		if pEnt == nil || !pEnt.Alive {
			continue
		}
		if prop, ok, _ := kernel.BorrowComponent[modern.PropertyComponent](pEnt, e.Components, modern.CompProperty); ok {
			if prop.LoanEntityID != 0 {
				referenced[prop.LoanEntityID] = struct{}{}
			}
			if prop.HELOCLoanID != 0 {
				referenced[prop.HELOCLoanID] = struct{}{}
			}
		}
	}

	// 2. Purge inactive expired contracts older than 12 ticks (or inactive with dead payer/payee and 0 arrears).
	if ws.Contracts != nil && len(ws.Contracts.Items) > 0 {
		var toRemove []kernel.ContractID
		for id, c := range ws.Contracts.Items {
			if c == nil {
				toRemove = append(toRemove, id)
				continue
			}
			if c.Active {
				if c.Payer != 0 {
					referenced[c.Payer] = struct{}{}
				}
				if c.Payee != 0 {
					referenced[c.Payee] = struct{}{}
				}
				if c.CollateralEntityID != 0 {
					referenced[c.CollateralEntityID] = struct{}{}
				}
				continue
			}
			if c.ArrearsAmount != 0 {
				if c.Payer != 0 {
					referenced[c.Payer] = struct{}{}
				}
				if c.Payee != 0 {
					referenced[c.Payee] = struct{}{}
				}
				continue
			}
			staleExpired := c.ExpiresAt > 0 && c.ExpiresAt+12 <= currentTick
			deadEndpoint := false
			if c.ExpiresAt == 0 {
				pEnt := ws.Entities.Get(c.Payer)
				yEnt := ws.Entities.Get(c.Payee)
				if (pEnt != nil && !pEnt.Alive) || (yEnt != nil && !yEnt.Alive) {
					deadEndpoint = true
				}
			}
			if staleExpired || deadEndpoint {
				toRemove = append(toRemove, id)
			}
		}
		if len(toRemove) > 0 {
			slices.Sort(toRemove)
			for _, id := range toRemove {
				ws.Contracts.Remove(id)
			}
		}
	}

	// 3. Purge dead non-person entities (KindFirm, KindLoan, KindItem) with zero balance, zero graph edges,
	// and zero live references. KindPerson is NEVER touched.
	isZeroLedger := func(id kernel.EntityID) bool {
		if ws.Ledger == nil {
			return true
		}
		for _, amt := range ws.Ledger.Accounts[id] {
			if amt != 0 {
				return false
			}
		}
		return true
	}
	for _, kind := range []kernel.EntityKind{kernel.KindFirm, kernel.KindLoan, kernel.KindItem} {
		ids := slices.Clone(ws.Entities.ByKind(kind))
		for _, id := range ids {
			if id <= 3 {
				continue
			}
			ent := ws.Entities.Get(id)
			if ent == nil || ent.Alive {
				continue
			}
			if _, ref := referenced[id]; ref {
				continue
			}
			if ws.Graph != nil && (len(ws.Graph.Outgoing(id, "")) > 0 || len(ws.Graph.Incoming(id, "")) > 0) {
				continue
			}
			if !isZeroLedger(id) {
				continue
			}
			ws.Entities.Delete(id)
			if ws.Ledger != nil {
				delete(ws.Ledger.Accounts, id)
			}
		}
	}

	// 4. Purge zero-balance ledger maps for dead or removed non-clearing entities (ID > 3).
	if ws.Ledger != nil && len(ws.Ledger.Accounts) > 0 {
		var deadAccts []kernel.EntityID
		for id, acc := range ws.Ledger.Accounts {
			if id <= 3 {
				continue
			}
			ent := ws.Entities.Get(id)
			if ent != nil && ent.Alive {
				continue
			}
			allZero := true
			for _, amt := range acc {
				if amt != 0 {
					allZero = false
					break
				}
			}
			if allZero {
				deadAccts = append(deadAccts, id)
			}
		}
		if len(deadAccts) > 0 {
			slices.Sort(deadAccts)
			for _, id := range deadAccts {
				delete(ws.Ledger.Accounts, id)
			}
		}
	}
}

package kernel

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// ContractDirection distinguishes scheduled inflows (settled first) from priority outflows.
type ContractDirection string

const (
	DirectionInflow  ContractDirection = "inflow"
	DirectionOutflow ContractDirection = "outflow"
)

// ContractPriority defines strict settlement order for outflows (lower number settles first).
type ContractPriority int

const (
	PriorityTax           ContractPriority = 1
	PriorityEssential     ContractPriority = 2
	PrioritySecuredDebt   ContractPriority = 3
	PriorityUnsecuredDebt ContractPriority = 4
	PriorityDiscretionary ContractPriority = 5
)

// DefaultPolicy specifies non-crashing behavior when a payer cannot cover a contract outflow.
type DefaultPolicy string

const (
	DefaultCancel        DefaultPolicy = "cancel"
	DefaultGracePeriod   DefaultPolicy = "grace_period"
	DefaultAccrueArrears DefaultPolicy = "accrue_arrears"
)

// Contract represents a recurring financial obligation settled deterministically each tick.
type Contract struct {
	ID                 ContractID        `json:"id"`
	Kind               string            `json:"kind"` // "payroll", "rent", "mortgage", "loan", "insurance", "retainer", "tax", "child_support"
	Direction          ContractDirection `json:"direction"`
	Priority           ContractPriority  `json:"priority"`
	Payer              EntityID          `json:"payer"`
	Payee              EntityID          `json:"payee"`
	Resource           ResourceID        `json:"resource"`
	Amount             Amount            `json:"amount"`
	CollateralEntityID EntityID          `json:"collateral_entity_id,omitempty"`
	OnDefault          DefaultPolicy     `json:"on_default"`
	GraceLimit         int               `json:"grace_limit,omitempty"`
	MissedStreak       int               `json:"missed_streak,omitempty"`
	ArrearsAmount      Amount            `json:"arrears_amount,omitempty"`
	Source             TextRef           `json:"source"`
	CreatedAt          Tick              `json:"created_at"`
	ExpiresAt          Tick              `json:"expires_at"` // 0 = permanent until canceled
	Active             bool              `json:"active"`
}

// VestingSchedule models non-cash equity vesting separately from cash settlement priorities.
type VestingSchedule struct {
	ID             ContractID `json:"id"`
	Grantor        EntityID   `json:"grantor"`
	Recipient      EntityID   `json:"recipient"`
	TargetEntityID EntityID   `json:"target_entity_id"`
	TotalUnits     int64      `json:"total_units"`
	VestedUnits    int64      `json:"vested_units"`
	CliffTick      Tick       `json:"cliff_tick"`
	EndTick        Tick       `json:"end_tick"`
	Active         bool       `json:"active"`
}

// ContractStore maintains active recurring contracts with deterministic inflow/outflow ordering.
type ContractStore struct {
	NextID          ContractID               `json:"next_id"`
	Items           map[ContractID]*Contract `json:"-"`
	Vesting         []VestingSchedule        `json:"vesting,omitempty"`
	allIDs          []ContractID
	inflows         []ContractID
	outflows        []ContractID
	inflowsByPayee  map[EntityID][]ContractID
	outflowsByPayer map[EntityID][]ContractID
	minExpiry       Tick
}

// NewContractStore constructs an empty contract store.
func NewContractStore() *ContractStore {
	return &ContractStore{
		NextID:          1,
		Items:           make(map[ContractID]*Contract),
		inflowsByPayee:  make(map[EntityID][]ContractID),
		outflowsByPayer: make(map[EntityID][]ContractID),
	}
}

// Add inserts or updates a contract and updates deterministic indexes incrementally.
func (cs *ContractStore) Add(c Contract) *Contract {
	if c.ID == 0 {
		c.ID = cs.NextID
		cs.NextID++
	} else if c.ID >= cs.NextID {
		cs.NextID = c.ID + 1
	}
	if existing, ok := cs.Items[c.ID]; ok {
		cs.unindexContract(existing)
	}
	cp := c
	cs.Items[cp.ID] = &cp
	cs.indexContract(&cp)
	return &cp
}

// Get returns contract by ID or nil if absent.
func (cs *ContractStore) Get(id ContractID) *Contract {
	return cs.Items[id]
}

// Remove deletes contract id and updates indexes incrementally.
func (cs *ContractStore) Remove(id ContractID) {
	c, ok := cs.Items[id]
	if !ok {
		return
	}
	cs.unindexContract(c)
	delete(cs.Items, id)
}

// Expire deactivates contracts whose ExpiresAt > 0 and ExpiresAt <= tick.
func (cs *ContractStore) Expire(tick Tick) {
	if cs.minExpiry == 0 || tick < cs.minExpiry {
		return
	}
	var nextMin Tick
	for _, id := range cs.allIDs {
		c := cs.Items[id]
		if c == nil || !c.Active || c.ExpiresAt <= 0 {
			continue
		}
		if c.ExpiresAt <= tick {
			cs.unindexActiveContract(c)
			c.Active = false
		} else if nextMin == 0 || c.ExpiresAt < nextMin {
			nextMin = c.ExpiresAt
		}
	}
	cs.minExpiry = nextMin
}

func (cs *ContractStore) compareOutflowIDs(a, b ContractID) int {
	ca, cb := cs.Items[a], cs.Items[b]
	if ca == nil || cb == nil {
		return cmp.Compare(a, b)
	}
	if n := cmp.Compare(ca.Priority, cb.Priority); n != 0 {
		return n
	}
	if n := cmp.Compare(ca.CreatedAt, cb.CreatedAt); n != 0 {
		return n
	}
	return cmp.Compare(ca.ID, cb.ID)
}

func (cs *ContractStore) insertSortedOutflow(slice []ContractID, id ContractID) []ContractID {
	idx, found := slices.BinarySearchFunc(slice, id, cs.compareOutflowIDs)
	if found {
		return slice
	}
	return slices.Insert(slice, idx, id)
}

func (cs *ContractStore) removeSortedOutflow(slice []ContractID, id ContractID) []ContractID {
	for i, v := range slice {
		if v == id {
			return slices.Delete(slice, i, i+1)
		}
	}
	return slice
}

func insertSortedContractID(slice []ContractID, id ContractID) []ContractID {
	idx, found := slices.BinarySearch(slice, id)
	if found {
		return slice
	}
	return slices.Insert(slice, idx, id)
}

func removeSortedContractID(slice []ContractID, id ContractID) []ContractID {
	idx, found := slices.BinarySearch(slice, id)
	if !found {
		return slice
	}
	return slices.Delete(slice, idx, idx+1)
}

func (cs *ContractStore) indexContract(c *Contract) {
	cs.allIDs = insertSortedContractID(cs.allIDs, c.ID)
	if !c.Active {
		return
	}
	if c.ExpiresAt > 0 && (cs.minExpiry == 0 || c.ExpiresAt < cs.minExpiry) {
		cs.minExpiry = c.ExpiresAt
	}
	if c.Direction == DirectionInflow {
		cs.inflows = insertSortedContractID(cs.inflows, c.ID)
		if cs.inflowsByPayee == nil {
			cs.inflowsByPayee = make(map[EntityID][]ContractID)
		}
		cs.inflowsByPayee[c.Payee] = insertSortedContractID(cs.inflowsByPayee[c.Payee], c.ID)
	} else {
		cs.outflows = cs.insertSortedOutflow(cs.outflows, c.ID)
		if cs.outflowsByPayer == nil {
			cs.outflowsByPayer = make(map[EntityID][]ContractID)
		}
		cs.outflowsByPayer[c.Payer] = cs.insertSortedOutflow(cs.outflowsByPayer[c.Payer], c.ID)
	}
}

func (cs *ContractStore) unindexActiveContract(c *Contract) {
	if c.Direction == DirectionInflow {
		cs.inflows = removeSortedContractID(cs.inflows, c.ID)
		if list, ok := cs.inflowsByPayee[c.Payee]; ok {
			list = removeSortedContractID(list, c.ID)
			if len(list) == 0 {
				delete(cs.inflowsByPayee, c.Payee)
			} else {
				cs.inflowsByPayee[c.Payee] = list
			}
		}
	} else {
		cs.outflows = cs.removeSortedOutflow(cs.outflows, c.ID)
		if list, ok := cs.outflowsByPayer[c.Payer]; ok {
			list = cs.removeSortedOutflow(list, c.ID)
			if len(list) == 0 {
				delete(cs.outflowsByPayer, c.Payer)
			} else {
				cs.outflowsByPayer[c.Payer] = list
			}
		}
	}
}

func (cs *ContractStore) unindexContract(c *Contract) {
	cs.allIDs = removeSortedContractID(cs.allIDs, c.ID)
	cs.unindexActiveContract(c)
}

// ActiveInflows returns active scheduled inflows in strict ascending ContractID order.
func (cs *ContractStore) ActiveInflows() []*Contract {
	out := make([]*Contract, 0, len(cs.inflows))
	for _, id := range cs.inflows {
		if c := cs.Items[id]; c != nil && c.Active {
			out = append(out, c)
		}
	}
	return out
}

// ActiveOutflows returns active outflows sorted strictly by (Priority ASC, CreatedAt ASC, ID ASC).
func (cs *ContractStore) ActiveOutflows() []*Contract {
	out := make([]*Contract, 0, len(cs.outflows))
	for _, id := range cs.outflows {
		if c := cs.Items[id]; c != nil && c.Active {
			out = append(out, c)
		}
	}
	return out
}

// OutflowsForPayer returns active outflows for payer in canonical (Priority ASC, CreatedAt ASC, ID ASC) order.
func (cs *ContractStore) OutflowsForPayer(payer EntityID) []*Contract {
	ids := cs.outflowsByPayer[payer]
	if len(ids) == 0 {
		return nil
	}
	out := make([]*Contract, 0, len(ids))
	for _, id := range ids {
		if c := cs.Items[id]; c != nil && c.Active {
			out = append(out, c)
		}
	}
	return out
}

// InflowsForPayee returns active inflows for payee in ascending ContractID order.
func (cs *ContractStore) InflowsForPayee(payee EntityID) []*Contract {
	ids := cs.inflowsByPayee[payee]
	if len(ids) == 0 {
		return nil
	}
	out := make([]*Contract, 0, len(ids))
	for _, id := range ids {
		if c := cs.Items[id]; c != nil && c.Active {
			out = append(out, c)
		}
	}
	return out
}

// RescaleCurrency divides Amount and ArrearsAmount for all contracts denominated in ccy during redenomination.
func (cs *ContractStore) RescaleCurrency(ccy ResourceID, factor int64) error {
	if factor <= 0 {
		return ErrDivisionByZero
	}
	for _, id := range cs.allIDs {
		c := cs.Items[id]
		if c == nil || c.Resource != ccy {
			continue
		}
		amt, err := MulDiv(c.Amount, 1, factor)
		if err != nil {
			return err
		}
		arr, err := MulDiv(c.ArrearsAmount, 1, factor)
		if err != nil {
			return err
		}
		c.Amount = amt
		c.ArrearsAmount = arr
	}
	return nil
}

// RebuildIndexes sorts allIDs, inflows, outflows, and vesting schedules deterministically.
func (cs *ContractStore) RebuildIndexes() {
	cs.allIDs = make([]ContractID, 0, len(cs.Items))
	cs.inflows = cs.inflows[:0]
	cs.outflows = cs.outflows[:0]
	cs.minExpiry = 0

	for id := range cs.Items {
		cs.allIDs = append(cs.allIDs, id)
	}
	slices.Sort(cs.allIDs)

	for _, id := range cs.allIDs {
		c := cs.Items[id]
		if !c.Active {
			continue
		}
		if c.ExpiresAt > 0 && (cs.minExpiry == 0 || c.ExpiresAt < cs.minExpiry) {
			cs.minExpiry = c.ExpiresAt
		}
		if c.Direction == DirectionInflow {
			cs.inflows = append(cs.inflows, id)
		} else {
			cs.outflows = append(cs.outflows, id)
		}
	}
	slices.SortFunc(cs.outflows, func(a, b ContractID) int {
		ca, cb := cs.Items[a], cs.Items[b]
		if n := cmp.Compare(ca.Priority, cb.Priority); n != 0 {
			return n
		}
		if n := cmp.Compare(ca.CreatedAt, cb.CreatedAt); n != 0 {
			return n
		}
		return cmp.Compare(ca.ID, cb.ID)
	})
	if cs.inflowsByPayee == nil {
		cs.inflowsByPayee = make(map[EntityID][]ContractID)
	} else {
		clear(cs.inflowsByPayee)
	}
	for _, id := range cs.inflows {
		c := cs.Items[id]
		cs.inflowsByPayee[c.Payee] = append(cs.inflowsByPayee[c.Payee], id)
	}
	if cs.outflowsByPayer == nil {
		cs.outflowsByPayer = make(map[EntityID][]ContractID)
	} else {
		clear(cs.outflowsByPayer)
	}
	for _, id := range cs.outflows {
		c := cs.Items[id]
		cs.outflowsByPayer[c.Payer] = append(cs.outflowsByPayer[c.Payer], id)
	}
	slices.SortFunc(cs.Vesting, func(a, b VestingSchedule) int {
		return cmp.Compare(a.ID, b.ID)
	})
}

type contractStoreJSON struct {
	NextID    ContractID        `json:"next_id"`
	Contracts []*Contract       `json:"contracts"`
	Vesting   []VestingSchedule `json:"vesting,omitempty"`
}

// MarshalJSON encodes contracts in canonical ascending ContractID order.
func (cs *ContractStore) MarshalJSON() ([]byte, error) {
	if len(cs.allIDs) != len(cs.Items) {
		cs.RebuildIndexes()
	}
	list := make([]*Contract, 0, len(cs.allIDs))
	for _, id := range cs.allIDs {
		list = append(list, cs.Items[id])
	}
	return json.Marshal(contractStoreJSON{
		NextID:    cs.NextID,
		Contracts: list,
		Vesting:   cs.Vesting,
	})
}

// UnmarshalJSON decodes contracts and deterministically rebuilds inflow/outflow indexes.
func (cs *ContractStore) UnmarshalJSON(data []byte) error {
	var raw contractStoreJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal contract store: %w", err)
	}
	cs.NextID = raw.NextID
	cs.Items = make(map[ContractID]*Contract, len(raw.Contracts))
	for _, c := range raw.Contracts {
		if c != nil {
			cs.Items[c.ID] = c
		}
	}
	cs.Vesting = raw.Vesting
	cs.RebuildIndexes()
	return nil
}

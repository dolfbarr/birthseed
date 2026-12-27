package wire

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"birthseed/internal/kernel"
)

// EntityIDStr encodes kernel.EntityID (uint64) as a base-10 string for lossless JS/TS BigInt transport.
type EntityIDStr string

// NewEntityIDStr formats an EntityID as a base-10 string.
func NewEntityIDStr(id kernel.EntityID) EntityIDStr {
	return EntityIDStr(strconv.FormatUint(uint64(id), 10))
}

// ParseEntityID parses a decimal EntityIDStr back into kernel.EntityID.
func (s EntityIDStr) ParseEntityID() (kernel.EntityID, error) {
	trimmed := strings.TrimSpace(string(s))
	if trimmed == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid entity_id %q: %w", string(s), err)
	}
	return kernel.EntityID(v), nil
}

// ContractIDStr encodes kernel.ContractID (uint64) as a base-10 string for lossless JS/TS transport.
type ContractIDStr string

// NewContractIDStr formats a ContractID as a base-10 string.
func NewContractIDStr(id kernel.ContractID) ContractIDStr {
	return ContractIDStr(strconv.FormatUint(uint64(id), 10))
}

// ParseContractID parses a decimal ContractIDStr back into kernel.ContractID.
func (s ContractIDStr) ParseContractID() (kernel.ContractID, error) {
	trimmed := strings.TrimSpace(string(s))
	if trimmed == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid contract_id %q: %w", string(s), err)
	}
	return kernel.ContractID(v), nil
}

// SeedStr encodes a uint64 seed as a base-10 JSON string for lossless JS/TS BigInt transport,
// while accepting both JSON strings and legacy JSON numbers during unmarshaling.
type SeedStr string

// NewSeedStr formats a uint64 seed as a base-10 string (empty when 0).
func NewSeedStr(seed uint64) SeedStr {
	if seed == 0 {
		return ""
	}
	return SeedStr(strconv.FormatUint(seed, 10))
}

// ParseUint64 parses a decimal SeedStr back into uint64.
func (s SeedStr) ParseUint64() (uint64, error) {
	trimmed := strings.TrimSpace(string(s))
	if trimmed == "" {
		return 0, nil
	}
	v, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid seed %q: %w", string(s), err)
	}
	return v, nil
}

// UnmarshalJSON accepts both JS-safe base-10 strings ("216088") and legacy numeric seeds (216088).
func (s *SeedStr) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*s = ""
		return nil
	}
	if trimmed[0] == '"' {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		*s = SeedStr(strings.TrimSpace(str))
		return nil
	}
	var num uint64
	if err := json.Unmarshal(data, &num); err != nil {
		return err
	}
	*s = NewSeedStr(num)
	return nil
}

// ParseMoneyMinor parses a MoneyDTO's decimal MinorUnits string into kernel.Amount.
func ParseMoneyMinor(m MoneyDTO) (kernel.Amount, error) {
	trimmed := strings.TrimSpace(m.MinorUnits)
	if trimmed == "" {
		return 0, fmt.Errorf("money minor_units is empty")
	}
	v, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid money minor_units %q: %w", m.MinorUnits, err)
	}
	return kernel.Amount(v), nil
}

// NewMoneyDTOWithDisplay constructs a MoneyDTO with an optional converted display currency figure.
func NewMoneyDTOWithDisplay(a kernel.Amount, r kernel.ResourceID, symbol string, display *MoneyDTO) MoneyDTO {
	m := NewMoneyDTO(a, r, symbol)
	m.Display = display
	return m
}

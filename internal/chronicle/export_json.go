package chronicle

import (
	"encoding/json"
	"fmt"
)

// ExportJSON encodes a synthesized LifeBook into deterministic indented JSON.
func ExportJSON(book LifeBook) ([]byte, error) {
	b, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal life book json: %w", err)
	}
	return b, nil
}

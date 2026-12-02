package wire_test

import (
	"encoding/json"
	"strings"
	"testing"

	"worldline/internal/kernel"
	"worldline/internal/sim/wire"
)

func TestMoneyDTOPreservesPrecisionAsJSONString(t *testing.T) {
	t.Parallel()

	big := kernel.Amount(9_007_199_254_740_993) // 2^53 + 1
	dto := wire.NewMoneyDTO(big, "usd", "$")
	raw, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal MoneyDTO: %v", err)
	}
	if !strings.Contains(string(raw), `"minor_units":"9007199254740993"`) {
		t.Fatalf("expected string-encoded minor_units in JSON, got %s", string(raw))
	}
	if !strings.HasPrefix(dto.Formatted, "$") {
		t.Fatalf("unexpected formatted money: %s", dto.Formatted)
	}
}

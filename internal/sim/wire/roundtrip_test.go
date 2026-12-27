package wire_test

import (
	"encoding/json"
	"math"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim/wire"
)

func TestV200WireBigIntMoneyAndIDRoundTrip(t *testing.T) {
	t.Parallel()

	amounts := []kernel.Amount{
		0,
		1,
		-1,
		(1 << 53) + 1,
		-((1 << 53) + 1),
		math.MaxInt64,
		math.MinInt64,
	}
	for _, amt := range amounts {
		disp := wire.NewMoneyDTO(amt, "eur", "€")
		m := wire.NewMoneyDTOWithDisplay(amt, "usd", "$", &disp)
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("marshal %d: %v", amt, err)
		}
		var dec wire.MoneyDTO
		if err := json.Unmarshal(raw, &dec); err != nil {
			t.Fatalf("unmarshal %d: %v", amt, err)
		}
		parsed, err := wire.ParseMoneyMinor(dec)
		if err != nil {
			t.Fatalf("ParseMoneyMinor(%d): %v", amt, err)
		}
		if parsed != amt {
			t.Fatalf("money round-trip drift: got %d want %d", parsed, amt)
		}
		if dec.Display == nil || dec.Display.Resource != "eur" {
			t.Fatalf("expected nested display MoneyDTO preserved")
		}
	}

	if _, err := wire.ParseMoneyMinor(wire.MoneyDTO{}); err == nil {
		t.Fatalf("expected error on empty minor_units")
	}
	if _, err := wire.ParseMoneyMinor(wire.MoneyDTO{MinorUnits: "not_an_int"}); err == nil {
		t.Fatalf("expected error on invalid minor_units")
	}

	bigID := kernel.EntityID((uint64(1) << 54) + 7)
	eStr := wire.NewEntityIDStr(bigID)
	parsedID, err := eStr.ParseEntityID()
	if err != nil || parsedID != bigID {
		t.Fatalf("EntityIDStr round-trip failed: got %d err=%v", parsedID, err)
	}
	if id, err := wire.EntityIDStr("").ParseEntityID(); err != nil || id != 0 {
		t.Fatalf("empty EntityIDStr should parse to 0, got %d err=%v", id, err)
	}
	if _, err := wire.EntityIDStr("bad").ParseEntityID(); err == nil {
		t.Fatalf("expected invalid EntityIDStr error")
	}

	bigCID := kernel.ContractID((uint64(1) << 55) + 99)
	cStr := wire.NewContractIDStr(bigCID)
	parsedCID, err := cStr.ParseContractID()
	if err != nil || parsedCID != bigCID {
		t.Fatalf("ContractIDStr round-trip failed: got %d err=%v", parsedCID, err)
	}
	if cid, err := wire.ContractIDStr("").ParseContractID(); err != nil || cid != 0 {
		t.Fatalf("empty ContractIDStr should parse to 0, got %d err=%v", cid, err)
	}
	if _, err := wire.ContractIDStr("bad").ParseContractID(); err == nil {
		t.Fatalf("expected invalid ContractIDStr error")
	}

	bigSeed := (uint64(1) << 54) + 12345
	sStr := wire.NewSeedStr(bigSeed)
	rawSeed, err := json.Marshal(sStr)
	if err != nil {
		t.Fatalf("marshal SeedStr: %v", err)
	}
	var decSeed wire.SeedStr
	if err := json.Unmarshal(rawSeed, &decSeed); err != nil {
		t.Fatalf("unmarshal SeedStr string: %v", err)
	}
	if parsedSeed, err := decSeed.ParseUint64(); err != nil || parsedSeed != bigSeed {
		t.Fatalf("SeedStr round-trip failed: got %d err=%v", parsedSeed, err)
	}
	// Legacy numeric JSON seed must still unmarshal cleanly for backward compatibility.
	var legacySeed wire.SeedStr
	if err := json.Unmarshal([]byte("216088"), &legacySeed); err != nil || legacySeed != "216088" {
		t.Fatalf("SeedStr legacy numeric unmarshal failed: got %q err=%v", legacySeed, err)
	}
}

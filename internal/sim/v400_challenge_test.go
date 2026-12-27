package sim_test

import (
	"errors"
	"strings"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/sim"
)

func TestV400DecodeChallengeCodeBoundsAndValidation(t *testing.T) {
	t.Parallel()

	// 1. Oversized code string rejected BEFORE base32/JSON decode with ErrChallengeCodeTooLong.
	oversizedRaw := "BS25-" + strings.Repeat("A", sim.MaxChallengeCodeLen+32) + "-FFFF"
	if _, err := sim.DecodeChallengeCode(oversizedRaw); !errors.Is(err, sim.ErrChallengeCodeTooLong) || !errors.Is(err, sim.ErrInvalidChallengeCode) {
		t.Fatalf("expected ErrChallengeCodeTooLong (wrapped in ErrInvalidChallengeCode), got %v", err)
	}

	// 2. Oversized padded whitespace payload rejected cleanly.
	hugePadding := strings.Repeat(" ", sim.MaxChallengeCodeLen*3) + "BS25-AAAA-0000"
	if _, err := sim.DecodeChallengeCode(hugePadding); !errors.Is(err, sim.ErrChallengeCodeTooLong) {
		t.Fatalf("expected ErrChallengeCodeTooLong on massive whitespace input, got %v", err)
	}

	// 3. Malformed inputs return ErrInvalidChallengeCode.
	for _, bad := range []string{
		"",
		"BS25-",
		"BS25--0000",
		"BS25-NOTBASE32!!!-0000",
		"BS25-AAAA-ZZ",
		"OTHER-AAAA-0000",
	} {
		if _, err := sim.DecodeChallengeCode(bad); !errors.Is(err, sim.ErrInvalidChallengeCode) {
			t.Fatalf("DecodeChallengeCode(%q): expected ErrInvalidChallengeCode, got %v", bad, err)
		}
	}

	// 4. Engine.ValidateChallengeSpec checks ScenarioID and PackHashPrefix.
	eng, err := sim.NewPlayableEngineFromPackConfig(sim.PackLoadConfig{}, 20264302, kernel.CadenceMonthly, sim.DefaultLaunchOptions())
	if err != nil {
		t.Fatalf("NewPlayableEngineFromPackConfig: %v", err)
	}
	activeHash := eng.Bundle.SimPackHash()
	validSpec := sim.WeeklyChallengeSpec(2026, 52, activeHash)
	if err := eng.ValidateChallengeSpec(validSpec); err != nil {
		t.Fatalf("ValidateChallengeSpec(valid): unexpected error %v", err)
	}

	// Empty PackHashPrefix is permitted (legacy/community codes without pack pin).
	noHashSpec := sim.ChallengeSpec{
		Version:     1,
		Seed:        12345,
		BirthRegion: "whole_world",
	}
	if err := eng.ValidateChallengeSpec(noHashSpec); err != nil {
		t.Fatalf("ValidateChallengeSpec(empty pack hash): unexpected error %v", err)
	}

	// Unknown ScenarioID -> ErrChallengeUnknownScenario.
	unknownScen := sim.ChallengeSpec{
		Version:        1,
		Seed:           12345,
		ScenarioID:     "no_such_scenario_v400",
		PackHashPrefix: activeHash[:8],
	}
	if err := eng.ValidateChallengeSpec(unknownScen); !errors.Is(err, sim.ErrChallengeUnknownScenario) {
		t.Fatalf("expected ErrChallengeUnknownScenario, got %v", err)
	}

	// Mismatched PackHashPrefix -> ErrChallengePackHashMismatch.
	wrongHash := sim.ChallengeSpec{
		Version:        1,
		Seed:           12345,
		BirthRegion:    "whole_world",
		PackHashPrefix: "00000000",
	}
	if strings.HasPrefix(strings.ToLower(activeHash), "00000000") {
		wrongHash.PackHashPrefix = "ffffffff"
	}
	if err := eng.ValidateChallengeSpec(wrongHash); !errors.Is(err, sim.ErrChallengePackHashMismatch) {
		t.Fatalf("expected ErrChallengePackHashMismatch, got %v", err)
	}
}

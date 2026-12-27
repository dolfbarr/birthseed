package wire_test

import (
	"encoding/json"
	"strings"
	"testing"

	"birthseed/internal/sim/wire"
)

func TestSeedStrFormattingAndParsing(t *testing.T) {
	t.Parallel()

	if got := wire.NewSeedStr(0); got != "" {
		t.Fatalf("NewSeedStr(0) = %q, want empty string", got)
	}
	if got := wire.NewSeedStr(18446744073709551615); got != "18446744073709551615" {
		t.Fatalf("NewSeedStr(maxUint64) = %q, want 18446744073709551615", got)
	}

	t.Run("ParseUint64 empty and whitespace returns zero", func(t *testing.T) {
		t.Parallel()
		for _, in := range []wire.SeedStr{"", "   \t\n"} {
			got, err := in.ParseUint64()
			if err != nil {
				t.Fatalf("ParseUint64(%q) unexpected error: %v", in, err)
			}
			if got != 0 {
				t.Fatalf("ParseUint64(%q) = %d, want 0", in, got)
			}
		}
	})

	t.Run("ParseUint64 valid decimal", func(t *testing.T) {
		t.Parallel()
		got, err := wire.SeedStr("  9007199254740993 ").ParseUint64()
		if err != nil {
			t.Fatalf("ParseUint64 valid unexpected error: %v", err)
		}
		if got != 9007199254740993 {
			t.Fatalf("ParseUint64 valid = %d, want 9007199254740993", got)
		}
	})

	t.Run("ParseUint64 invalid returns wrapped error", func(t *testing.T) {
		t.Parallel()
		for _, in := range []wire.SeedStr{"-1", "abc", "18446744073709551616"} {
			got, err := in.ParseUint64()
			if err == nil {
				t.Fatalf("ParseUint64(%q) expected error, got %d", in, got)
			}
			if got != 0 {
				t.Fatalf("ParseUint64(%q) on error returned %d, want 0", in, got)
			}
			if !strings.Contains(err.Error(), "invalid seed") {
				t.Fatalf("ParseUint64(%q) error = %q, want invalid seed prefix", in, err.Error())
			}
		}
	})
}

func TestSeedStrUnmarshalJSONVariants(t *testing.T) {
	t.Parallel()

	t.Run("null and empty bytes reset to empty", func(t *testing.T) {
		t.Parallel()
		for _, raw := range [][]byte{[]byte("null"), []byte("   "), []byte("")} {
			s := wire.SeedStr("999")
			if err := s.UnmarshalJSON(raw); err != nil {
				t.Fatalf("UnmarshalJSON(%q) unexpected error: %v", string(raw), err)
			}
			if s != "" {
				t.Fatalf("UnmarshalJSON(%q) = %q, want empty", string(raw), s)
			}
		}
	})

	t.Run("quoted string trims whitespace", func(t *testing.T) {
		t.Parallel()
		var s wire.SeedStr
		if err := json.Unmarshal([]byte(`" 216088 "`), &s); err != nil {
			t.Fatalf("Unmarshal quoted string error: %v", err)
		}
		if s != "216088" {
			t.Fatalf("got %q, want 216088", s)
		}
	})

	t.Run("legacy numeric seed including zero", func(t *testing.T) {
		t.Parallel()
		var s wire.SeedStr
		if err := json.Unmarshal([]byte(`216088`), &s); err != nil {
			t.Fatalf("Unmarshal numeric error: %v", err)
		}
		if s != "216088" {
			t.Fatalf("got %q, want 216088", s)
		}

		if err := json.Unmarshal([]byte(`0`), &s); err != nil {
			t.Fatalf("Unmarshal zero error: %v", err)
		}
		if s != "" {
			t.Fatalf("Unmarshal 0 got %q, want empty", s)
		}
	})

	t.Run("malformed quoted string and non-uint json return error", func(t *testing.T) {
		t.Parallel()
		var s wire.SeedStr
		if err := s.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
			t.Fatalf("expected error for malformed quoted string")
		}
		if err := json.Unmarshal([]byte(`-42`), &s); err == nil {
			t.Fatalf("expected error for negative numeric seed")
		}
		if err := json.Unmarshal([]byte(`{"seed":1}`), &s); err == nil {
			t.Fatalf("expected error for object seed")
		}
	})
}

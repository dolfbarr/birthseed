package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTSWireContracts(t *testing.T) {
	t.Parallel()
	out := generateTS()
	for _, want := range []string{
		"export const WIRE_VERSION = 1 as const;",
		"export interface MoneyDTO {",
		"export interface TickDeltaDTO {",
		"export interface WorkstationBundle {",
		"export interface CommandReceiptDTO {",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected generated TS to contain %q", want)
		}
	}

	goldenPath := filepath.Join("..", "..", "sdk", "ts", "birthseed-wire.d.ts")
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read %s: %v", goldenPath, err)
	}
	if string(raw) != out {
		t.Fatalf("%s drifted from tools/wiregen; run: go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts", goldenPath)
	}
}

func TestGenerateCommandSchemasZeroDrift(t *testing.T) {
	t.Parallel()
	simDir := filepath.Join("..", "..", "internal", "sim")
	got, err := generateCommandSchemas(simDir)
	if err != nil {
		t.Fatalf("generateCommandSchemas: %v", err)
	}
	for _, want := range []string{
		"var generatedCommandFieldSchemas = map[string][]wire.CommandFieldSchemaDTO{",
		`"set_focus":`,
		`"buy_asset":`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected generated command schemas to contain %q", want)
		}
	}
	genPath := filepath.Join(simDir, "command_schema_gen.go")
	raw, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("read %s: %v", genPath, err)
	}
	if string(raw) != got {
		t.Fatalf("%s drifted from tools/wiregen; run: go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts -cmd-schema-out internal/sim/command_schema_gen.go", genPath)
	}
}

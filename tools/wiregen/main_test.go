package main

import (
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
}

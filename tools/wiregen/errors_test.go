package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTSErrorCatalogZeroDrift(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	got, err := generateTSErrorCatalog(
		filepath.Join(root, "internal", "sim", "wire"),
		filepath.Join(root, "internal", "sim"),
		filepath.Join(root, "internal", "server"),
	)
	if err != nil {
		t.Fatalf("generateTSErrorCatalog: %v", err)
	}

	for _, want := range []string{
		"export const RPC_ERROR_CODES = {",
		"CodePackHashMismatch: -32004,",
		"CodeInterruptPending: -32005,",
		"CodeNotAuthenticated: -32007,",
		"export type RPCErrorCode =",
		"export const ALL_RPC_ERROR_CODES: readonly RPCErrorCode[] = [",
		"export const ALL_DOMAIN_ERROR_CODES = [",
		"'modern.err.no_cash.generic',",
		"'modern.err.server.pack_hash_mismatch',",
		"'modern.err.server.interrupt_pending',",
		"'modern.err.server.not_authenticated',",
		"export type DomainErrorCode = (typeof ALL_DOMAIN_ERROR_CODES)[number];",
		"export function isRPCErrorCode(",
		"export function isDomainErrorCode(",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected generated TS error catalog to contain %q", want)
		}
	}

	for _, rel := range []string{
		filepath.Join("sdk", "ts", "birthseed-errors.ts"),
		filepath.Join("desktop", "electron", "src", "birthseed_errors_gen.ts"),
	} {
		fullPath := filepath.Join(root, rel)
		raw, rErr := os.ReadFile(fullPath)
		if rErr != nil {
			t.Fatalf("read %s: %v", fullPath, rErr)
		}
		if string(raw) != got {
			t.Fatalf("%s drifted from tools/wiregen; run: go run ./tools/wiregen -out sdk/ts/birthseed-wire.d.ts -cmd-schema-out internal/sim/command_schema_gen.go -errors-out sdk/ts/birthseed-errors.ts -electron-errors-out desktop/electron/src/birthseed_errors_gen.ts", rel)
		}
	}
}

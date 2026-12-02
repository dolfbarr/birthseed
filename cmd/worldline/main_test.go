package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersionFlag(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	code := run([]string{"--version"}, &buf)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(buf.String(), version) {
		t.Fatalf("expected version %q in output %q", version, buf.String())
	}
}

func TestRunDefaultOutput(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	code := run(nil, &buf)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if !strings.Contains(buf.String(), "worldline") {
		t.Fatalf("expected banner in output %q", buf.String())
	}
}

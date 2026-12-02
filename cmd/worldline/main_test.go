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
	if !strings.Contains(buf.String(), "worldline") {
		t.Fatalf("expected version banner, got %q", buf.String())
	}
}

func TestRunDefaultHeadlessAndBatchFlags(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	if code := run(nil, &buf); code != 0 || !strings.Contains(buf.String(), "cadence=3m") {
		t.Fatalf("default run failed: code=%d out=%q", code, buf.String())
	}

	buf.Reset()
	if code := run([]string{"--headless-sim", "12", "--seed", "42", "--lang", "ru"}, &buf); code != 0 || !strings.Contains(buf.String(), "ticks=12/12") {
		t.Fatalf("headless-sim failed: code=%d out=%q", code, buf.String())
	}

	buf.Reset()
	if code := run([]string{"--sim-batch", "3", "--ticks", "6", "--seed", "10"}, &buf); code != 0 || !strings.Contains(buf.String(), "seeds=3") {
		t.Fatalf("sim-batch failed: code=%d out=%q", code, buf.String())
	}

	buf.Reset()
	if code := run([]string{"--cadence", "bogus"}, &buf); code != 2 {
		t.Fatalf("expected exit code 2 for invalid cadence, got %d", code)
	}
}

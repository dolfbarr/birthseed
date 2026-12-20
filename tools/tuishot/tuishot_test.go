package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderANSIToSVGUnit(t *testing.T) {
	t.Parallel()

	sample := "\x1b[1;38;2;56;189;248;48;2;15;23;42mBIRTHSEED\x1b[0m \x1b[2;4;38;5;244mПульт\x1b[0m \x1b[7;32m▁▂▃▄▅▆▇█\x1b[0m\n\x1b[91;100mAlert\x1b[22;24;27;39;49m"
	svg := RenderANSIToSVG(sample, "test-title", 40, 4)
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "BIRTHSEED") || !strings.Contains(svg, "Пульт") || !strings.Contains(svg, "▁▂▃▄▅▆▇█") {
		t.Fatalf("invalid rendered SVG:\n%s", svg)
	}
	if strings.Contains(svg, "\x1b[") {
		t.Fatal("SVG output leaked raw ANSI escape sequence")
	}

	// Bad flags return exit 2.
	var buf bytes.Buffer
	if code := run([]string{"--bad-flag"}, &buf); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}
	buf.Reset()
	if code := run([]string{"--limit", "-1"}, &buf); code != 2 {
		t.Fatalf("expected exit 2 on negative limit, got %d", code)
	}
}

func TestRenderANSIToSVGAndRunSVGOnly(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping full CaptureAllShots visual suite in -short mode")
	}
	t.Parallel()

	outDir := t.TempDir()
	var buf bytes.Buffer
	if code := run([]string{"--out", outDir, "--svg-only"}, &buf); code != 0 {
		t.Fatalf("tuishot --svg-only exited %d:\n%s", code, buf.String())
	}
	entries, err := os.ReadDir(outDir)
	if err != nil || len(entries) < 10 {
		t.Fatalf("expected >= 10 generated SVG shots, got %d err=%v", len(entries), err)
	}
	raw, err := os.ReadFile(filepath.Join(outDir, "03_markets_ru_120x36.svg"))
	if err != nil || !strings.Contains(string(raw), "Фондовый рынок") {
		t.Fatalf("expected Russian Markets SVG content, err=%v", err)
	}

	// Verify pure-Go PNG rasterization CLI path across a representative subset using --limit.
	pngDir := t.TempDir()
	buf.Reset()
	if code := run([]string{"--out", pngDir, "--limit", "8"}, &buf); code != 0 {
		t.Fatalf("tuishot png exited %d:\n%s", code, buf.String())
	}
	pngRaw, err := os.ReadFile(filepath.Join(pngDir, "02_desk_ru_120x36.png"))
	if err != nil || len(pngRaw) < 100 || !bytes.HasPrefix(pngRaw, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("expected valid PNG file, len=%d err=%v", len(pngRaw), err)
	}
}

func TestRenderANSIToPNGNoChrome(t *testing.T) {
	t.Parallel()

	sample := "\x1b[1;38;2;56;189;248mBIRTHSEED\x1b[0m\nline2"
	framedBytes, err := RenderANSIToPNGWithOptions(sample, "ignored", 40, 4, false, false)
	if err != nil {
		t.Fatalf("framed png: %v", err)
	}
	framelessBytes, err := RenderANSIToPNGWithOptions(sample, "ignored", 40, 4, false, true)
	if err != nil {
		t.Fatalf("frameless png: %v", err)
	}
	framedCfg, err := png.DecodeConfig(bytes.NewReader(framedBytes))
	if err != nil {
		t.Fatalf("decode framed config: %v", err)
	}
	framelessCfg, err := png.DecodeConfig(bytes.NewReader(framelessBytes))
	if err != nil {
		t.Fatalf("decode frameless config: %v", err)
	}
	if framelessCfg.Width != framedCfg.Width {
		t.Fatalf("expected matching width %d, got %d", framedCfg.Width, framelessCfg.Width)
	}
	if framelessCfg.Height != framedCfg.Height-32 {
		t.Fatalf("expected frameless height %d (framed %d - 32), got %d", framedCfg.Height-32, framedCfg.Height, framelessCfg.Height)
	}

	lightFramelessBytes, err := RenderANSIToPNGWithOptions(sample, "ignored", 40, 4, true, true)
	if err != nil {
		t.Fatalf("light frameless png: %v", err)
	}
	lightCfg, err := png.DecodeConfig(bytes.NewReader(lightFramelessBytes))
	if err != nil {
		t.Fatalf("decode light frameless config: %v", err)
	}
	if lightCfg.Width != framelessCfg.Width || lightCfg.Height != framelessCfg.Height {
		t.Fatalf("expected light dimensions %dx%d, got %dx%d", framelessCfg.Width, framelessCfg.Height, lightCfg.Width, lightCfg.Height)
	}
}

package server_test

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV270NextGenQueriesAndAdultShowcase(t *testing.T) {
	ctx := context.Background()
	launchOpts := sim.DefaultLaunchOptions()
	launchOpts.Mode = "custom_birth"
	launchOpts.QuickStartPreset = "age35_mid_family"

	srv, err := server.New(ctx, server.Config{
		DataDir:       t.TempDir(),
		Seed:          20260701,
		Cadence:       kernel.CadenceMonthly,
		DefaultLang:   "en",
		LaunchOptions: &launchOpts,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	dispatch := func(method string, params any) wire.RPCResponse {
		t.Helper()
		var raw json.RawMessage
		if params != nil {
			b, err := json.Marshal(params)
			if err != nil {
				t.Fatalf("marshal %s: %v", method, err)
			}
			raw = b
		}
		return srv.Dispatch(ctx, wire.RPCRequest{
			JSONRPC: "2.0",
			ID:      json.RawMessage("1"),
			Method:  method,
			Params:  raw,
		})
	}

	// Verify OverviewDTO includes BiologicalSex, GenderIdentity, RomanticOrientation, and Adult Age 35.
	ovResp := dispatch("query.overview", map[string]any{"lang": "en"})
	if ovResp.Error != nil {
		t.Fatalf("query.overview error: %+v", ovResp.Error)
	}
	rawOv, _ := json.Marshal(ovResp.Result)
	var ov wire.OverviewDTO
	if err := json.Unmarshal(rawOv, &ov); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	if ov.AgeYears != 35 {
		t.Fatalf("expected adult quickstart age 35, got %d", ov.AgeYears)
	}
	if ov.BiologicalSex == "" || ov.GenderIdentity == "" || ov.RomanticOrientation == "" {
		t.Fatalf("expected identity fields populated in overview, got sex=%q gender=%q orient=%q",
			ov.BiologicalSex, ov.GenderIdentity, ov.RomanticOrientation)
	}

	// Verify VitalStatusDTO 5-pillar fields.
	vsResp := dispatch("query.vital_status", map[string]any{"lang": "en"})
	if vsResp.Error != nil {
		t.Fatalf("query.vital_status error: %+v", vsResp.Error)
	}
	rawVS, _ := json.Marshal(vsResp.Result)
	var vs wire.VitalStatusDTO
	if err := json.Unmarshal(rawVS, &vs); err != nil {
		t.Fatalf("unmarshal vital_status: %v", err)
	}
	if vs.BioAge <= 0 || len(vs.Bars) < 3 {
		t.Fatalf("expected BioAge > 0 and >= 3 bars in VitalStatusDTO, got bio=%.1f bars=%d", vs.BioAge, len(vs.Bars))
	}

	// Verify LaunchCatalog includes BiologicalSexes & RomanticOrientations.
	lcResp := dispatch("query.launch_catalog", map[string]any{"lang": "ru", "limit": 5})
	if lcResp.Error != nil {
		t.Fatalf("query.launch_catalog error: %+v", lcResp.Error)
	}
	rawLC, _ := json.Marshal(lcResp.Result)
	var lc sim.LaunchCatalogDTO
	if err := json.Unmarshal(rawLC, &lc); err != nil {
		t.Fatalf("unmarshal launch_catalog: %v", err)
	}
	if len(lc.BiologicalSexes) < 3 || len(lc.RomanticOrientations) < 5 {
		t.Fatalf("expected biological_sexes & romantic_orientations in launch_catalog, got %d / %d",
			len(lc.BiologicalSexes), len(lc.RomanticOrientations))
	}

	// Verify all 17 new v2.7.0 generic queries succeed in both EN and RU.
	views := []string{
		"query.identity",
		"query.balance_sheet",
		"query.tax_breakdown",
		"query.loans",
		"query.mobility",
		"query.estate",
		"query.family_tree",
		"query.markets_extended",
		"query.parenting",
		"query.elder_care",
		"query.family_plan",
		"query.social_hub",
		"query.civil_legal",
		"query.credentials",
		"query.subscriptions",
		"query.lifestyle",
		"query.travel",
		"query.world_news",
		"query.creative_studio",
		"query.life_reflection",
		"query.inventor_lab",
		"query.sports_career",
		"query.garage",
		"query.gambling",
	}
	for _, lang := range []string{"en", "ru"} {
		for _, v := range views {
			resp := dispatch(v, map[string]any{"lang": lang})
			if resp.Error != nil {
				t.Fatalf("%s (%s) returned error: %+v", v, lang, resp.Error)
			}
			raw, _ := json.Marshal(resp.Result)
			if v == "query.identity" && !strings.Contains(string(raw), "orientation_label") {
				t.Fatalf("query.identity (%s) missing orientation_label: %s", lang, string(raw))
			}
			if v == "query.tax_breakdown" && !strings.Contains(string(raw), "effective_pit_pct") {
				t.Fatalf("query.tax_breakdown (%s) missing effective_pit_pct: %s", lang, string(raw))
			}
			if v == "query.balance_sheet" && !strings.Contains(string(raw), "total_assets") {
				t.Fatalf("query.balance_sheet (%s) missing total_assets: %s", lang, string(raw))
			}
			if v == "query.family_tree" && !strings.Contains(string(raw), "dynasty_gen") {
				t.Fatalf("query.family_tree (%s) missing dynasty_gen: %s", lang, string(raw))
			}
		}
	}

	// Verify unknown query still returns method-not-found error cleanly.
	unk := dispatch("query.nonexistent_v270", map[string]any{"lang": "en"})
	if unk.Error == nil {
		t.Fatalf("expected error for unknown query view")
	}
}

func TestV270WebSocketLargeLocaleCatalogThenAdvance(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:        42,
		Cadence:     kernel.CadenceMonthly,
		DefaultLang: "en",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	addr := strings.TrimPrefix(ts.URL, "http://")
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	hs := "GET /ws HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Protocol: birthseed-v1\r\n\r\n"
	if _, err := conn.Write([]byte(hs)); err != nil {
		t.Fatalf("write handshake: %v", err)
	}
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read handshake: %v", err)
		}
		if line == "\r\n" {
			break
		}
	}

	writeMasked := func(payload []byte) {
		var hdr []byte
		hdr = append(hdr, 0x81)
		n := len(payload)
		switch {
		case n < 126:
			hdr = append(hdr, byte(0x80|n))
		case n <= 65535:
			hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
		default:
			var ext [8]byte
			binary.BigEndian.PutUint64(ext[:], uint64(n))
			hdr = append(hdr, 0x80|127)
			hdr = append(hdr, ext[:]...)
		}
		mask := [4]byte{0x11, 0x22, 0x33, 0x44}
		hdr = append(hdr, mask[:]...)
		masked := make([]byte, n)
		for i := range payload {
			masked[i] = payload[i] ^ mask[i%4]
		}
		if _, err := conn.Write(append(hdr, masked...)); err != nil {
			t.Fatalf("write masked ws frame: %v", err)
		}
	}

	readFrame := func() []byte {
		var h [2]byte
		if _, err := io.ReadFull(br, h[:]); err != nil {
			t.Fatalf("read frame header: %v", err)
		}
		l := int64(h[1] & 0x7F)
		switch l {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(br, ext[:]); err != nil {
				t.Fatalf("read ext16: %v", err)
			}
			l = int64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(br, ext[:]); err != nil {
				t.Fatalf("read ext64: %v", err)
			}
			l = int64(binary.BigEndian.Uint64(ext[:]))
		}
		buf := make([]byte, l)
		if _, err := io.ReadFull(br, buf); err != nil {
			t.Fatalf("read payload (%d bytes): %v", l, err)
		}
		return buf
	}

	// 1. Request large locale.catalog (~1.04 MB) over WebSocket.
	writeMasked([]byte(`{"jsonrpc":"2.0","id":4,"method":"locale.catalog","params":{"lang":"en"}}`))
	catRaw := readFrame()
	var catResp wire.RPCResponse
	if err := json.Unmarshal(catRaw, &catResp); err != nil {
		t.Fatalf("unmarshal locale.catalog ws frame (%d bytes): %v", len(catRaw), err)
	}
	if catResp.Error != nil {
		t.Fatalf("locale.catalog ws error: %+v", catResp.Error)
	}

	// 2. Immediately send sim.advance (>126 byte client frame) over the same WebSocket.
	writeMasked([]byte(`{"jsonrpc":"2.0","id":5,"method":"sim.advance","params":{"timeline_id":"main","expected_seq":0,"idempotency_key":"ws-test-adv-1","ticks":1}}`))
	gotAdvanceResp := false
	for i := 0; i < 3; i++ {
		frame := readFrame()
		var obj map[string]any
		if err := json.Unmarshal(frame, &obj); err != nil {
			t.Fatalf("unmarshal ws frame %d: %v", i, err)
		}
		if id, ok := obj["id"]; ok && id != nil {
			gotAdvanceResp = true
			if obj["error"] != nil {
				t.Fatalf("sim.advance ws error: %v", obj["error"])
			}
			break
		}
	}
	if !gotAdvanceResp {
		t.Fatalf("did not receive sim.advance response over WebSocket")
	}
}

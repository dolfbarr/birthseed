package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
)

func FuzzServerHandleRawJSON(f *testing.F) {
	f.Add([]byte(`{"jsonrpc":"2.0","id":1,"method":"session.hello"}`))
	f.Add([]byte(`{"jsonrpc":"2.0","id":2,"method":"sim.preview","params":{"type":"set_focus","payload":{"focus":"rest"}}}`))
	f.Add([]byte(`{"jsonrpc":"2.0","id":3,"method":"query.markets","params":"bad"}`))
	f.Add([]byte(`{"jsonrpc":"2.0","id":4,"method":"unknown.method"}`))
	f.Add([]byte(`{invalid`))

	ctx := context.Background()
	srv, err := server.New(ctx, server.Config{
		Seed:    20262120,
		Cadence: kernel.CadenceMonthly,
	})
	if err != nil {
		f.Fatalf("server.New: %v", err)
	}
	f.Cleanup(func() { _ = srv.Close() })

	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 65536 {
			return
		}
		resp := srv.HandleRawJSON(ctx, raw)
		if !json.Valid(resp) {
			t.Fatalf("HandleRawJSON returned invalid JSON: %s", string(resp))
		}
	})
}

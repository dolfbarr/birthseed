package server

import (
	"testing"

	"birthseed/internal/sim/wire"
)

func TestV430RPCErrorExplicitCodesAndErrorKey(t *testing.T) {
	t.Parallel()
	s := &Server{}

	cases := []struct {
		name    string
		code    int
		wantKey string
	}{
		{name: "pack_hash_mismatch", code: wire.CodePackHashMismatch, wantKey: "modern.err.server.pack_hash_mismatch"},
		{name: "interrupt_pending", code: wire.CodeInterruptPending, wantKey: "modern.err.server.interrupt_pending"},
		{name: "not_authenticated", code: wire.CodeNotAuthenticated, wantKey: "modern.err.server.not_authenticated"},
		{name: "seq_mismatch", code: wire.CodeSeqMismatch, wantKey: "modern.err.server.seq_mismatch"},
		{name: "ironman_forbidden", code: wire.CodeIronmanForbidden, wantKey: "modern.err.server.ironman_fork_forbidden"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enErr := s.rpcErrorLang(tc.code, nil, "en")
			ruErr := s.rpcErrorLang(tc.code, nil, "ru")
			if enErr.Code != tc.code || ruErr.Code != tc.code {
				t.Fatalf("code mismatch: en=%d ru=%d want=%d", enErr.Code, ruErr.Code, tc.code)
			}
			if enErr.ErrorKey != tc.wantKey || ruErr.ErrorKey != tc.wantKey {
				t.Fatalf("ErrorKey mismatch: en=%q ru=%q want=%q", enErr.ErrorKey, ruErr.ErrorKey, tc.wantKey)
			}
			if enErr.Message == "" || ruErr.Message == "" {
				t.Fatalf("expected non-empty localized messages for %s", tc.name)
			}
			if enErr.Message == ruErr.Message {
				t.Fatalf("expected distinct EN/RU messages for %s, got %q", tc.name, enErr.Message)
			}
		})
	}
}

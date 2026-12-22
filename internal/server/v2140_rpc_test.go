package server_test

import (
	"context"
	"encoding/json"
	"testing"

	"birthseed/internal/kernel"
	"birthseed/internal/server"
	"birthseed/internal/sim"
	"birthseed/internal/sim/wire"
)

func TestV2140ServerPrefsStepBoundaryAndQueries(t *testing.T) {
	t.Parallel()
	srv, err := server.New(context.Background(), server.Config{
		Seed:          214099,
		Cadence:       kernel.CadenceMonthly,
		LaunchOptions: &sim.LaunchOptions{Mode: "custom_birth", CountryISO3: "USA", StartingAge: 28},
		DataDir:       t.TempDir(),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	defer func() { _ = srv.Close() }()

	dispatch := func(method string, params any) wire.RPCResponse {
		raw, _ := json.Marshal(params)
		resp := srv.Dispatch(context.Background(), wire.RPCRequest{
			JSONRPC: "2.0", ID: json.RawMessage(`1`), Method: method, Params: raw,
		})
		if resp.Error != nil {
			t.Fatalf("%s failed: %+v", method, resp.Error)
		}
		return resp
	}

	tVal := true
	vol := 70
	dispatch("session.set_prefs", wire.SessionPrefsDTO{
		Lang:                      "en",
		DisplayCurrency:           "usd",
		DisplayPriceBasis:         "real_2026",
		Units:                     "metric",
		DefaultPlaySpeed:          8,
		FontScale:                 115,
		LeaveOutFrighteningScenes: &tVal,
		PauseAndReflect:           &tVal,
		HideDecisionCardsAuto:     &tVal,
		TutorialCompleted:         &tVal,
		TutorialHintsEnabled:      &tVal,
		AudioEnabled:              &tVal,
		MasterVolume:              &vol,
		MusicVolume:               &vol,
		SFXVolume:                 &vol,
	})

	hello := dispatch("session.hello", map[string]any{})
	helloBytes, _ := json.Marshal(hello.Result)
	var hDTO wire.SessionHelloDTO
	if err := json.Unmarshal(helloBytes, &hDTO); err != nil {
		t.Fatalf("unmarshal hello: %v", err)
	}
	if hDTO.SimVersion != sim.SimVersion || hDTO.Prefs.DisplayPriceBasis != "real_2026" || hDTO.Prefs.DefaultPlaySpeed != 8 {
		t.Fatalf("unexpected hello prefs: %+v", hDTO)
	}

	dispatch("sim.step_until_boundary", map[string]any{"max_ticks": 6})
	for _, m := range []string{
		"query.life_reflection",
		"query.hall_of_fame_summary",
		"query.trophy_wall",
		"query.survival_curve",
		"query.migration_arcs",
		"query.on_this_day",
		"query.seasonal_weather",
		"query.multi_country_pensions",
		"query.journal_trajectory",
	} {
		dispatch(m, map[string]any{"lang": "en"})
	}
}

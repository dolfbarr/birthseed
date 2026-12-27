package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"birthseed/internal/sim/wire"
)

const maxServerCharacterPresets = 24

func (s *Server) handleNamePoolLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.NamePoolRequestDTO
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	req.Lang = s.effectiveLangLocked(req.Lang)
	return s.engine.WireNamePool(req), nil, nil
}

func (s *Server) handleWildcardRollLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.WildcardRollRequestDTO
	if len(params) > 0 {
		if err := json.Unmarshal(params, &req); err != nil {
			return nil, s.rpcError(wire.CodeInvalidParams, err), nil
		}
	}
	req.Lang = s.effectiveLangLocked(req.Lang)
	if seedVal, err := req.Seed.ParseUint64(); err != nil || seedVal == 0 {
		req.Seed = wire.NewSeedStr(uint64(time.Now().UTC().UnixNano())) // #nosec G115 -- positive unix nanos
	}
	return s.engine.WireWildcardRoll(req), nil, nil
}

func (s *Server) loadPresetsLocked() []wire.CharacterPresetDTO {
	if s.cfg.LoadPresets != nil {
		return slices.Clone(s.cfg.LoadPresets())
	}
	if strings.TrimSpace(s.cfg.DataDir) != "" {
		p := filepath.Join(s.cfg.DataDir, "character_presets.json")
		if raw, err := os.ReadFile(p); err == nil { // #nosec G304 -- controlled server dataDir path
			var list []wire.CharacterPresetDTO
			if json.Unmarshal(raw, &list) == nil {
				return list
			}
		}
	}
	return slices.Clone(s.memPresets)
}

func (s *Server) savePresetsLocked(list []wire.CharacterPresetDTO) error {
	if len(list) > maxServerCharacterPresets {
		list = list[:maxServerCharacterPresets]
	}
	s.memPresets = slices.Clone(list)
	if s.cfg.SavePresets != nil {
		return s.cfg.SavePresets(list)
	}
	if strings.TrimSpace(s.cfg.DataDir) != "" {
		p := filepath.Join(s.cfg.DataDir, "character_presets.json")
		raw, err := json.MarshalIndent(list, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(p, raw, 0o600)
	}
	return nil
}

func (s *Server) handlePresetsListLocked() (any, *wire.RPCError, *wire.RPCNotification) {
	return wire.PresetsListDTO{Presets: s.loadPresetsLocked()}, nil, nil
}

func (s *Server) handlePresetsSaveLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req wire.CharacterPresetDTO
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, s.rpcError(wire.CodeInvalidParams, err), nil
	}
	req.Name = strings.TrimSpace(req.Name)
	req.ID = strings.TrimSpace(req.ID)
	if req.Name == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.preset_name_required", nil), nil
	}
	if rs := []rune(req.Name); len(rs) > 48 {
		req.Name = string(rs[:48])
	}
	if req.ID == "" {
		req.ID = fmt.Sprintf("preset_%d", time.Now().UTC().UnixNano())
	}
	req.UpdatedAt = time.Now().UTC().Unix()

	list := s.loadPresetsLocked()
	replaced := false
	for i := range list {
		if strings.EqualFold(list[i].ID, req.ID) {
			list[i] = req
			replaced = true
			break
		}
	}
	if !replaced {
		list = append([]wire.CharacterPresetDTO{req}, list...)
	}
	if err := s.savePresetsLocked(list); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return wire.PresetsListDTO{Presets: s.loadPresetsLocked()}, nil, nil
}

func (s *Server) handlePresetsDeleteLocked(params json.RawMessage) (any, *wire.RPCError, *wire.RPCNotification) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, s.rpcError(wire.CodeInvalidParams, err), nil
	}
	id := strings.TrimSpace(req.ID)
	if id == "" {
		return nil, s.rpcErrorKey(wire.CodeInvalidInput, "modern.err.server.preset_id_required", nil), nil
	}
	list := s.loadPresetsLocked()
	next := make([]wire.CharacterPresetDTO, 0, len(list))
	for _, p := range list {
		if strings.EqualFold(p.ID, id) {
			continue
		}
		next = append(next, p)
	}
	if err := s.savePresetsLocked(next); err != nil {
		return nil, s.rpcError(wire.CodePersistenceFailed, err), nil
	}
	return wire.PresetsListDTO{Presets: s.loadPresetsLocked()}, nil, nil
}

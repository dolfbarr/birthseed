package sim

import (
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"strings"
	"time"

	"birthseed/internal/domain/modern"
)

const (
	challengeCodePrefix      = "BS25"
	challengeCodeVer         = 1
	MaxChallengeCodeLen      = 512
	MaxChallengePayloadBytes = 256
	maxChallengeB32Len       = 416 // base32(256 bytes) = 410 chars
)

var (
	// ErrInvalidChallengeCode indicates a malformed or checksum-corrupted BS25-* challenge seed code.
	ErrInvalidChallengeCode = errors.New("sim: invalid challenge seed code")
	// ErrChallengeCodeTooLong indicates a challenge code exceeds MaxChallengeCodeLen / MaxChallengePayloadBytes.
	ErrChallengeCodeTooLong = errors.New("sim: challenge code exceeds maximum length")
	// ErrChallengeUnknownScenario indicates a challenge code references an unknown scenario ID.
	ErrChallengeUnknownScenario = errors.New("sim: challenge references unknown scenario")
	// ErrChallengePackHashMismatch indicates a challenge code's PackHashPrefix does not match the active bundle.
	ErrChallengePackHashMismatch = errors.New("sim: challenge pack hash mismatch")
	challengeBase32              = base32.StdEncoding.WithPadding(base32.NoPadding)
)

// ChallengeSpec captures the deterministic seed, scenario/region, and Ironman parameters encoded in a BS25-* code (v2.5.0 F9).
type ChallengeSpec struct {
	Version        uint8  `json:"v"`
	Seed           uint64 `json:"s"`
	ScenarioID     string `json:"sc,omitempty"`
	BirthRegion    string `json:"r,omitempty"`
	Ironman        bool   `json:"im,omitempty"`
	WeekCode       string `json:"w,omitempty"`
	PackHashPrefix string `json:"ph,omitempty"`
}

// WeeklyChallengeSummary is a wire-safe summary of a weekly or decoded community challenge.
type WeeklyChallengeSummary struct {
	Code           string        `json:"code"`
	Spec           ChallengeSpec `json:"spec"`
	Title          string        `json:"title"`
	ScenarioID     string        `json:"scenario_id,omitempty"`
	BirthRegion    string        `json:"birth_region,omitempty"`
	Ironman        bool          `json:"ironman"`
	WeekCode       string        `json:"week_code,omitempty"`
	Seed           string        `json:"seed"`
	PackHashPrefix string        `json:"pack_hash_prefix,omitempty"`
}

var weeklyScenarioRotation = []string{
	"refugee_to_founder",
	"high_fx_survivor",
	"three_gen_dynasty",
	"clean_hands_politician",
	"singapore_family_office",
	"tokyo_polyglot_scholar",
	"lagos_fintech_builder",
	"medellin_underworld_kingpin",
	"zurich_property_baron",
	"global_nomad_bucket_master",
}

// WeeklyChallengeSpec returns the deterministic shared-seed challenge for the given ISO year and week.
func WeeklyChallengeSpec(isoYear, isoWeek int, packSimHash string) ChallengeSpec {
	if isoYear < 2000 {
		isoYear = 2026
	}
	if isoWeek < 1 {
		isoWeek = 1
	}
	if isoWeek > 53 {
		isoWeek = 53
	}
	weekCode := fmt.Sprintf("%04dW%02d", isoYear, isoWeek)
	h := sha256.Sum256([]byte("birthseed:weekly:v2.5:" + weekCode))
	seed := binary.BigEndian.Uint64(h[:8])
	if seed == 0 {
		seed = 20260001
	}
	// Alternate weekly challenges between curated scenarios (even weeks) and Ironman whole-world random births (odd weeks).
	spec := ChallengeSpec{
		Version:  challengeCodeVer,
		Seed:     seed,
		Ironman:  true,
		WeekCode: weekCode,
	}
	if len(packSimHash) >= 8 {
		spec.PackHashPrefix = strings.ToLower(packSimHash[:8])
	}
	if isoWeek%2 == 0 {
		idx := int(binary.BigEndian.Uint32(h[8:12])) % len(weeklyScenarioRotation)
		spec.ScenarioID = weeklyScenarioRotation[idx]
	} else {
		spec.BirthRegion = "whole_world"
	}
	return spec
}

// WeeklyChallengeForTime returns the deterministic shared-seed challenge for the ISO week containing t (UTC).
func WeeklyChallengeForTime(t time.Time, packSimHash string) ChallengeSpec {
	y, w := t.UTC().ISOWeek()
	return WeeklyChallengeSpec(y, w, packSimHash)
}

// EncodeChallengeCode serializes spec into a compact checksummed BS25-<base32>-<crc16> community code.
func EncodeChallengeCode(spec ChallengeSpec) string {
	if spec.Version == 0 {
		spec.Version = challengeCodeVer
	}
	spec.ScenarioID = strings.TrimSpace(spec.ScenarioID)
	spec.BirthRegion = strings.TrimSpace(spec.BirthRegion)
	spec.WeekCode = strings.ToUpper(strings.TrimSpace(spec.WeekCode))
	spec.PackHashPrefix = strings.ToLower(strings.TrimSpace(spec.PackHashPrefix))
	if len(spec.PackHashPrefix) > 8 {
		spec.PackHashPrefix = spec.PackHashPrefix[:8]
	}
	raw, _ := json.Marshal(spec)
	encoded := challengeBase32.EncodeToString(raw)
	crc := uint16(crc32.ChecksumIEEE(raw) & 0xffff)
	return fmt.Sprintf("%s-%s-%04X", challengeCodePrefix, encoded, crc)
}

// DecodeChallengeCode parses and validates a BS25-<base32>-<crc16> challenge code.
func DecodeChallengeCode(code string) (ChallengeSpec, error) {
	// Bound raw input before allocating normalized uppercase/whitespace-stripped copies.
	if len(code) > MaxChallengeCodeLen*2 {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, ErrChallengeCodeTooLong)
	}
	cleaned := strings.ToUpper(strings.TrimSpace(code))
	cleaned = strings.ReplaceAll(cleaned, " ", "")
	if len(cleaned) > MaxChallengeCodeLen {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, ErrChallengeCodeTooLong)
	}
	parts := strings.Split(cleaned, "-")
	if len(parts) != 3 || parts[0] != challengeCodePrefix {
		return ChallengeSpec{}, fmt.Errorf("%w: must start with %s-", ErrInvalidChallengeCode, challengeCodePrefix)
	}
	payloadB32 := parts[1]
	checkHex := parts[2]
	if len(checkHex) != 4 || payloadB32 == "" {
		return ChallengeSpec{}, fmt.Errorf("%w: malformed code segments", ErrInvalidChallengeCode)
	}
	if len(payloadB32) > maxChallengeB32Len {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, ErrChallengeCodeTooLong)
	}
	if challengeBase32.DecodedLen(len(payloadB32)) > MaxChallengePayloadBytes {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, ErrChallengeCodeTooLong)
	}
	raw, err := challengeBase32.DecodeString(payloadB32)
	if err != nil {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, err)
	}
	if len(raw) > MaxChallengePayloadBytes {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, ErrChallengeCodeTooLong)
	}
	wantCRC := fmt.Sprintf("%04X", uint16(crc32.ChecksumIEEE(raw)&0xffff))
	if checkHex != wantCRC {
		return ChallengeSpec{}, fmt.Errorf("%w: checksum mismatch", ErrInvalidChallengeCode)
	}
	var spec ChallengeSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return ChallengeSpec{}, fmt.Errorf("%w: %w", ErrInvalidChallengeCode, err)
	}
	if spec.Version != challengeCodeVer || spec.Seed == 0 {
		return ChallengeSpec{}, fmt.Errorf("%w: unsupported version or zero seed", ErrInvalidChallengeCode)
	}
	spec.ScenarioID = strings.TrimSpace(spec.ScenarioID)
	spec.BirthRegion = strings.TrimSpace(spec.BirthRegion)
	spec.WeekCode = strings.TrimSpace(spec.WeekCode)
	spec.PackHashPrefix = strings.ToLower(strings.TrimSpace(spec.PackHashPrefix))
	if len(spec.ScenarioID) > 64 || len(spec.BirthRegion) > 32 || len(spec.WeekCode) > 16 || len(spec.PackHashPrefix) > 16 {
		return ChallengeSpec{}, fmt.Errorf("%w: field exceeds maximum length", ErrInvalidChallengeCode)
	}
	return spec, nil
}

// ValidateChallengeSpec verifies that a decoded challenge spec matches the engine's active pack
// scenarios and simulation pack hash prefix (when PackHashPrefix is present).
func (e *Engine) ValidateChallengeSpec(spec ChallengeSpec) error {
	if e == nil || e.Bundle == nil {
		return nil
	}
	if spec.ScenarioID != "" {
		if _, ok := e.Bundle.Scenarios[spec.ScenarioID]; !ok {
			return fmt.Errorf("%w: %q", ErrChallengeUnknownScenario, spec.ScenarioID)
		}
	}
	if spec.PackHashPrefix != "" {
		activeHash := strings.ToLower(strings.TrimSpace(e.Bundle.SimPackHash()))
		if activeHash != "" && !strings.HasPrefix(activeHash, strings.ToLower(spec.PackHashPrefix)) {
			activePrefix := activeHash
			if len(activePrefix) > 8 {
				activePrefix = activePrefix[:8]
			}
			return fmt.Errorf("%w: got %q, active %q", ErrChallengePackHashMismatch, spec.PackHashPrefix, activePrefix)
		}
	}
	return nil
}

// LaunchOptionsForChallenge converts a ChallengeSpec into deterministic LaunchOptions.
func LaunchOptionsForChallenge(spec ChallengeSpec) LaunchOptions {
	opts := DefaultLaunchOptions()
	opts.Ironman = spec.Ironman
	if spec.ScenarioID != "" {
		opts.Mode = modern.LaunchModeScenario
		opts.ScenarioID = spec.ScenarioID
		return opts
	}
	opts.Mode = modern.LaunchModeRandomBirth
	if spec.BirthRegion != "" {
		opts.BirthRegion = NormalizeBirthRegion(spec.BirthRegion)
	}
	return opts
}

// SummarizeChallenge builds a wire-safe summary for TUI/WebUI/CLI rendering (EN default).
func SummarizeChallenge(spec ChallengeSpec) WeeklyChallengeSummary {
	return SummarizeChallengeLocalized("en", spec, nil)
}

// SummarizeChallengeLocalized builds a localized wire-safe summary using an optional pack renderer.
func SummarizeChallengeLocalized(lang string, spec ChallengeSpec, render func(key string) string) WeeklyChallengeSummary {
	tr := func(key, fallback string) string {
		if render != nil {
			if s := render(key); s != "" && s != key && !strings.HasPrefix(s, "[missing:") {
				return s
			}
		}
		return fallback
	}
	title := tr("ui.challenge.weekly_community", "Weekly Community Challenge")
	if spec.WeekCode != "" {
		title = fmt.Sprintf("%s %s", tr("ui.challenge.weekly_prefix", "Weekly Challenge"), spec.WeekCode)
	}
	if spec.ScenarioID != "" {
		scenName := tr("modern.scenario."+spec.ScenarioID+".title", "")
		if scenName == "" {
			scenName = tr("modern.scenario."+spec.ScenarioID+".name", spec.ScenarioID)
		}
		title += " · " + scenName
	} else if spec.BirthRegion != "" {
		regName := tr("ui.launch.region."+spec.BirthRegion, "")
		if regName != "" {
			title += " · " + regName
		}
	}
	_ = lang
	return WeeklyChallengeSummary{
		Code:           EncodeChallengeCode(spec),
		Spec:           spec,
		Title:          title,
		ScenarioID:     spec.ScenarioID,
		BirthRegion:    spec.BirthRegion,
		Ironman:        spec.Ironman,
		WeekCode:       spec.WeekCode,
		Seed:           fmt.Sprintf("%d", spec.Seed),
		PackHashPrefix: spec.PackHashPrefix,
	}
}

// SummarizeChallenge builds a localized wire-safe challenge summary using the engine's pack catalog.
func (e *Engine) SummarizeChallenge(lang string, spec ChallengeSpec) WeeklyChallengeSummary {
	return SummarizeChallengeLocalized(lang, spec, func(key string) string {
		if e != nil && e.Bundle != nil && e.Bundle.Catalog != nil {
			return e.Bundle.Catalog.Render(lang, key, nil, nil)
		}
		return ""
	})
}

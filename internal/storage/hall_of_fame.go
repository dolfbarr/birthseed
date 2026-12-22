package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"birthseed/internal/kernel"
)

// ErrHallOfFameNotFound is returned when a Hall of Fame entry ID does not exist.
var ErrHallOfFameNotFound = errors.New("storage: hall of fame entry not found")

// HallOfFameRecord stores one permanent past-life or dynasty-generation milestone in timelines.sqlite.
type HallOfFameRecord struct {
	ID                      string          `json:"id"`
	TimelineID              string          `json:"timeline_id"`
	ActorEntityID           kernel.EntityID `json:"actor_entity_id"`
	FullNameEN              string          `json:"full_name_en"`
	FullNameRU              string          `json:"full_name_ru"`
	BirthCountryISO3        string          `json:"birth_country_iso3"`
	BirthCityDefID          string          `json:"birth_city_def_id"`
	FinalCountryISO3        string          `json:"final_country_iso3"`
	FinalCityDefID          string          `json:"final_city_def_id"`
	BirthYear               int             `json:"birth_year"`
	EndYear                 int             `json:"end_year"`
	AgeYears                int             `json:"age_years"`
	Outcome                 string          `json:"outcome"` // deceased | retired | scenario_won | scenario_failed
	DeathCauseKey           string          `json:"death_cause_key,omitempty"`
	LaunchMode              string          `json:"launch_mode"` // random_birth | custom_birth | scenario
	QuickStartPreset        string          `json:"quick_start_preset,omitempty"`
	ScenarioID              string          `json:"scenario_id,omitempty"`
	ScenarioMedal           string          `json:"scenario_medal,omitempty"` // "" | bronze | silver | gold
	IsIronman               bool            `json:"is_ironman,omitempty"`
	VerifiedIronman         bool            `json:"verified_ironman,omitempty"`
	Seed                    uint64          `json:"seed"`
	DynastyGeneration       int             `json:"dynasty_generation"`
	FinalNetWorthUSD        kernel.Amount   `json:"final_net_worth_usd"`
	PeakNetWorthUSD         kernel.Amount   `json:"peak_net_worth_usd"`
	PeakCareerDefID         string          `json:"peak_career_def_id,omitempty"`
	PeakCivicRung           int             `json:"peak_civic_rung,omitempty"`
	BucketCompleted         int             `json:"bucket_completed,omitempty"`
	BucketTotal             int             `json:"bucket_total,omitempty"`
	ChildrenCount           int             `json:"children_count,omitempty"`
	CountriesLived          int             `json:"countries_lived,omitempty"`
	BusinessesFounded       int             `json:"businesses_founded,omitempty"`
	PeakEducation           float64         `json:"peak_education,omitempty"`
	PeakReputation          float64         `json:"peak_reputation,omitempty"`
	TotalCharityUSD         kernel.Amount   `json:"total_charity_usd,omitempty"`
	TotalWorkMonths         int             `json:"total_work_months,omitempty"`
	AxisHorizon             int8            `json:"axis_horizon,omitempty"`
	AxisVenture             int8            `json:"axis_venture,omitempty"`
	AxisDevotion            int8            `json:"axis_devotion,omitempty"`
	AxisPurpose             int8            `json:"axis_purpose,omitempty"`
	ArchetypeID             string          `json:"archetype_id,omitempty"`
	ChronicleHighlightsJSON string          `json:"chronicle_highlights_json,omitempty"`
	WorldSnapshotTick       kernel.Tick     `json:"world_snapshot_tick"`
	ArchivedAt              int64           `json:"archived_at"`
}

// AspirationProfileRecord stores the player's local Bradley-Terry "The Life I Wish For" profile (v2.22.0).
type AspirationProfileRecord struct {
	AxisHorizon  int8   `json:"axis_horizon"`
	AxisVenture  int8   `json:"axis_venture"`
	AxisDevotion int8   `json:"axis_devotion"`
	AxisPurpose  int8   `json:"axis_purpose"`
	ArchetypeID  string `json:"archetype_id"`
	ChoicesJSON  string `json:"choices_json"`
	UpdatedAt    int64  `json:"updated_at"`
}

// HallOfFameFilter controls filtering and sorting of Hall of Fame queries.
type HallOfFameFilter struct {
	FilterMode string // all | ironman | scenarios | dynasties
	SortBy     string // net_worth | age | generation | recent | medal
	Offset     int
	Limit      int
}

// LoadTimelineKeyframeForResume loads a keyframe for interactive play, enforcing Ironman no-rewind rules.
func (s *TimelineStore) LoadTimelineKeyframeForResume(ctx context.Context, timelineID string, maxTick kernel.Tick) ([]byte, kernel.Tick, uint64, error) {
	meta, err := s.GetTimeline(ctx, timelineID)
	if err != nil {
		return nil, 0, 0, err
	}
	if meta.IsIronman && maxTick < meta.HeadTick {
		return nil, 0, 0, fmt.Errorf("%w: timeline %s head=%d requested=%d", ErrIronmanRewindForbidden, timelineID, meta.HeadTick, maxTick)
	}
	return s.LoadNearestKeyframe(ctx, timelineID, maxTick)
}

// UpsertHallOfFame inserts or updates a permanent Hall of Fame record keyed by (timeline_id, actor_entity_id).
func (s *TimelineStore) UpsertHallOfFame(ctx context.Context, rec HallOfFameRecord) error {
	if rec.TimelineID == "" || rec.ActorEntityID == 0 {
		return fmt.Errorf("hall_of_fame requires timeline_id and actor_entity_id")
	}
	if rec.ID == "" {
		rec.ID = fmt.Sprintf("hof_%s_%d", rec.TimelineID, rec.ActorEntityID)
	}
	if rec.ArchivedAt == 0 {
		rec.ArchivedAt = time.Now().UTC().Unix()
	}
	if rec.DynastyGeneration <= 0 {
		rec.DynastyGeneration = 1
	}
	if strings.TrimSpace(rec.ChronicleHighlightsJSON) == "" {
		rec.ChronicleHighlightsJSON = "[]"
	}
	isIron := 0
	if rec.IsIronman {
		isIron = 1
	}
	verIron := 0
	if rec.VerifiedIronman {
		verIron = 1
	}

	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO hall_of_fame (
	id, timeline_id, actor_entity_id, full_name_en, full_name_ru,
	birth_country_iso3, birth_city_def_id, final_country_iso3, final_city_def_id,
	birth_year, end_year, age_years, outcome, death_cause_key,
	launch_mode, quick_start_preset, scenario_id, scenario_medal,
	is_ironman, verified_ironman, seed, dynasty_generation,
	final_net_worth_usd, peak_net_worth_usd, peak_career_def_id, peak_civic_rung,
	bucket_completed, bucket_total, children_count, countries_lived, businesses_founded,
	peak_education, peak_reputation, total_charity_usd, total_work_months,
	axis_horizon, axis_venture, axis_devotion, axis_purpose, archetype_id,
	chronicle_highlights_json, world_snapshot_tick, archived_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(timeline_id, actor_entity_id) DO UPDATE SET
	full_name_en = excluded.full_name_en,
	full_name_ru = excluded.full_name_ru,
	final_country_iso3 = excluded.final_country_iso3,
	final_city_def_id = excluded.final_city_def_id,
	end_year = excluded.end_year,
	age_years = MAX(hall_of_fame.age_years, excluded.age_years),
	outcome = excluded.outcome,
	death_cause_key = CASE WHEN excluded.death_cause_key != '' THEN excluded.death_cause_key ELSE hall_of_fame.death_cause_key END,
	scenario_id = CASE WHEN excluded.scenario_id != '' THEN excluded.scenario_id ELSE hall_of_fame.scenario_id END,
	scenario_medal = CASE
		WHEN excluded.scenario_medal = 'gold' OR hall_of_fame.scenario_medal = 'gold' THEN 'gold'
		WHEN excluded.scenario_medal = 'silver' OR hall_of_fame.scenario_medal = 'silver' THEN 'silver'
		WHEN excluded.scenario_medal = 'bronze' OR hall_of_fame.scenario_medal = 'bronze' THEN 'bronze'
		ELSE ''
	END,
	is_ironman = MAX(hall_of_fame.is_ironman, excluded.is_ironman),
	verified_ironman = MAX(hall_of_fame.verified_ironman, excluded.verified_ironman),
	dynasty_generation = MAX(hall_of_fame.dynasty_generation, excluded.dynasty_generation),
	final_net_worth_usd = excluded.final_net_worth_usd,
	peak_net_worth_usd = MAX(hall_of_fame.peak_net_worth_usd, excluded.peak_net_worth_usd),
	peak_career_def_id = CASE WHEN excluded.peak_career_def_id != '' THEN excluded.peak_career_def_id ELSE hall_of_fame.peak_career_def_id END,
	peak_civic_rung = MAX(hall_of_fame.peak_civic_rung, excluded.peak_civic_rung),
	bucket_completed = MAX(hall_of_fame.bucket_completed, excluded.bucket_completed),
	bucket_total = MAX(hall_of_fame.bucket_total, excluded.bucket_total),
	children_count = MAX(hall_of_fame.children_count, excluded.children_count),
	countries_lived = MAX(hall_of_fame.countries_lived, excluded.countries_lived),
	businesses_founded = MAX(hall_of_fame.businesses_founded, excluded.businesses_founded),
	peak_education = MAX(hall_of_fame.peak_education, excluded.peak_education),
	peak_reputation = MAX(hall_of_fame.peak_reputation, excluded.peak_reputation),
	total_charity_usd = MAX(hall_of_fame.total_charity_usd, excluded.total_charity_usd),
	total_work_months = MAX(hall_of_fame.total_work_months, excluded.total_work_months),
	axis_horizon = excluded.axis_horizon,
	axis_venture = excluded.axis_venture,
	axis_devotion = excluded.axis_devotion,
	axis_purpose = excluded.axis_purpose,
	archetype_id = CASE WHEN excluded.archetype_id != '' THEN excluded.archetype_id ELSE hall_of_fame.archetype_id END,
	chronicle_highlights_json = excluded.chronicle_highlights_json,
	world_snapshot_tick = MAX(hall_of_fame.world_snapshot_tick, excluded.world_snapshot_tick),
	archived_at = excluded.archived_at;`,
		rec.ID, rec.TimelineID, int64(rec.ActorEntityID), rec.FullNameEN, rec.FullNameRU, // #nosec G115 -- entity id
		rec.BirthCountryISO3, rec.BirthCityDefID, rec.FinalCountryISO3, rec.FinalCityDefID,
		rec.BirthYear, rec.EndYear, rec.AgeYears, rec.Outcome, rec.DeathCauseKey,
		rec.LaunchMode, rec.QuickStartPreset, rec.ScenarioID, rec.ScenarioMedal,
		isIron, verIron, int64(rec.Seed), rec.DynastyGeneration, // #nosec G115 -- seed bit pattern
		int64(rec.FinalNetWorthUSD), int64(rec.PeakNetWorthUSD), rec.PeakCareerDefID, rec.PeakCivicRung,
		rec.BucketCompleted, rec.BucketTotal, rec.ChildrenCount, max(rec.CountriesLived, 1), rec.BusinessesFounded,
		rec.PeakEducation, rec.PeakReputation, int64(rec.TotalCharityUSD), rec.TotalWorkMonths,
		int(rec.AxisHorizon), int(rec.AxisVenture), int(rec.AxisDevotion), int(rec.AxisPurpose), rec.ArchetypeID,
		rec.ChronicleHighlightsJSON, int64(rec.WorldSnapshotTick), rec.ArchivedAt,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("upsert hall_of_fame %s: %w", rec.ID, err)
	}
	return tx.Commit()
}

func clampInt8Range(v int) int8 {
	if v < -100 {
		return -100
	}
	if v > 100 {
		return 100
	}
	return int8(v)
}

func scanHallOfFameRecord(scan func(dest ...any) error) (HallOfFameRecord, error) {
	var (
		r                            HallOfFameRecord
		actorID, seed, finalNW, pkNW int64
		charityUSD, snapTick         int64
		isIron, verIron              int
		axH, axV, axD, axP           int
	)
	if err := scan(
		&r.ID, &r.TimelineID, &actorID, &r.FullNameEN, &r.FullNameRU,
		&r.BirthCountryISO3, &r.BirthCityDefID, &r.FinalCountryISO3, &r.FinalCityDefID,
		&r.BirthYear, &r.EndYear, &r.AgeYears, &r.Outcome, &r.DeathCauseKey,
		&r.LaunchMode, &r.QuickStartPreset, &r.ScenarioID, &r.ScenarioMedal,
		&isIron, &verIron, &seed, &r.DynastyGeneration,
		&finalNW, &pkNW, &r.PeakCareerDefID, &r.PeakCivicRung,
		&r.BucketCompleted, &r.BucketTotal, &r.ChildrenCount, &r.CountriesLived, &r.BusinessesFounded,
		&r.PeakEducation, &r.PeakReputation, &charityUSD, &r.TotalWorkMonths,
		&axH, &axV, &axD, &axP, &r.ArchetypeID,
		&r.ChronicleHighlightsJSON, &snapTick, &r.ArchivedAt,
	); err != nil {
		return HallOfFameRecord{}, err
	}
	r.ActorEntityID = kernel.EntityID(actorID) // #nosec G115 -- non-negative entity id
	r.Seed = uint64(seed)                      // #nosec G115 -- exact bit pattern
	r.FinalNetWorthUSD = kernel.Amount(finalNW)
	r.PeakNetWorthUSD = kernel.Amount(pkNW)
	r.TotalCharityUSD = kernel.Amount(charityUSD)
	r.WorldSnapshotTick = kernel.Tick(snapTick)
	r.IsIronman = isIron != 0
	r.VerifiedIronman = verIron != 0
	r.AxisHorizon = clampInt8Range(axH)
	r.AxisVenture = clampInt8Range(axV)
	r.AxisDevotion = clampInt8Range(axD)
	r.AxisPurpose = clampInt8Range(axP)
	return r, nil
}

const hallOfFameSelectCols = `
SELECT id, timeline_id, actor_entity_id, full_name_en, full_name_ru,
	birth_country_iso3, birth_city_def_id, final_country_iso3, final_city_def_id,
	birth_year, end_year, age_years, outcome, death_cause_key,
	launch_mode, quick_start_preset, scenario_id, scenario_medal,
	is_ironman, verified_ironman, seed, dynasty_generation,
	final_net_worth_usd, peak_net_worth_usd, peak_career_def_id, peak_civic_rung,
	bucket_completed, bucket_total, children_count, countries_lived, businesses_founded,
	peak_education, peak_reputation, total_charity_usd, total_work_months,
	axis_horizon, axis_venture, axis_devotion, axis_purpose, archetype_id,
	chronicle_highlights_json, world_snapshot_tick, archived_at
FROM hall_of_fame`

// QueryHallOfFame queries archived past lives with deterministic filter & sort semantics.
func (s *TimelineStore) QueryHallOfFame(ctx context.Context, filter HallOfFameFilter) ([]HallOfFameRecord, error) {
	whereClause := ""
	switch strings.ToLower(strings.TrimSpace(filter.FilterMode)) {
	case "ironman":
		whereClause = " WHERE is_ironman = 1"
	case "scenarios":
		whereClause = " WHERE scenario_id != ''"
	case "dynasties":
		whereClause = " WHERE dynasty_generation >= 2"
	}

	orderClause := " ORDER BY archived_at DESC, id ASC"
	switch strings.ToLower(strings.TrimSpace(filter.SortBy)) {
	case "net_worth":
		orderClause = " ORDER BY peak_net_worth_usd DESC, final_net_worth_usd DESC, id ASC"
	case "age":
		orderClause = " ORDER BY age_years DESC, archived_at DESC, id ASC"
	case "generation":
		orderClause = " ORDER BY dynasty_generation DESC, peak_net_worth_usd DESC, id ASC"
	case "medal":
		orderClause = ` ORDER BY CASE scenario_medal WHEN 'gold' THEN 3 WHEN 'silver' THEN 2 WHEN 'bronze' THEN 1 ELSE 0 END DESC, verified_ironman DESC, peak_net_worth_usd DESC, id ASC`
	case "recent", "":
		orderClause = " ORDER BY archived_at DESC, id ASC"
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 200
	}
	if limit > 5000 {
		limit = 5000
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	q := hallOfFameSelectCols + whereClause + orderClause + " LIMIT ? OFFSET ?;"
	rows, err := s.reader.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []HallOfFameRecord
	for rows.Next() {
		rec, err := scanHallOfFameRecord(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// GetHallOfFameEntry fetches a single Hall of Fame record by ID.
func (s *TimelineStore) GetHallOfFameEntry(ctx context.Context, id string) (HallOfFameRecord, error) {
	row := s.reader.QueryRowContext(ctx, hallOfFameSelectCols+" WHERE id = ?;", id)
	rec, err := scanHallOfFameRecord(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return HallOfFameRecord{}, fmt.Errorf("%w: %s", ErrHallOfFameNotFound, id)
	}
	if err != nil {
		return HallOfFameRecord{}, err
	}
	return rec, nil
}

// SaveAspirationProfile persists the player's local Bradley-Terry "The Life I Wish For" profile (singleton id=1).
func (s *TimelineStore) SaveAspirationProfile(ctx context.Context, rec AspirationProfileRecord) error {
	if rec.UpdatedAt == 0 {
		rec.UpdatedAt = time.Now().UTC().Unix()
	}
	if strings.TrimSpace(rec.ChoicesJSON) == "" {
		rec.ChoicesJSON = "[]"
	}
	tx, err := s.beginImmediate(ctx)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO player_aspiration_profile (
	id, axis_horizon, axis_venture, axis_devotion, axis_purpose, archetype_id, choices_json, updated_at
) VALUES (1, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	axis_horizon = excluded.axis_horizon,
	axis_venture = excluded.axis_venture,
	axis_devotion = excluded.axis_devotion,
	axis_purpose = excluded.axis_purpose,
	archetype_id = excluded.archetype_id,
	choices_json = excluded.choices_json,
	updated_at = excluded.updated_at;`,
		int(rec.AxisHorizon), int(rec.AxisVenture), int(rec.AxisDevotion), int(rec.AxisPurpose),
		rec.ArchetypeID, rec.ChoicesJSON, rec.UpdatedAt,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("save player_aspiration_profile: %w", err)
	}
	return tx.Commit()
}

// LoadAspirationProfile loads the player's local aspiration profile. Returns (rec, false, nil) if unset.
func (s *TimelineStore) LoadAspirationProfile(ctx context.Context) (AspirationProfileRecord, bool, error) {
	var (
		rec                AspirationProfileRecord
		axH, axV, axD, axP int
	)
	err := s.reader.QueryRowContext(ctx, `
SELECT axis_horizon, axis_venture, axis_devotion, axis_purpose, archetype_id, choices_json, updated_at
FROM player_aspiration_profile WHERE id = 1;`).Scan(
		&axH, &axV, &axD, &axP, &rec.ArchetypeID, &rec.ChoicesJSON, &rec.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AspirationProfileRecord{}, false, nil
	}
	if err != nil {
		return AspirationProfileRecord{}, false, err
	}
	rec.AxisHorizon = clampInt8Range(axH)
	rec.AxisVenture = clampInt8Range(axV)
	rec.AxisDevotion = clampInt8Range(axD)
	rec.AxisPurpose = clampInt8Range(axP)
	return rec, true, nil
}

package storage

import (
	"context"
	"fmt"
	"strings"

	"birthseed/internal/kernel"
)

const uiSeenPanelsSeedSentinel = "__seeded__"

// GetSeenPanels returns the sorted list of panel keys previously seen by actorEntityID on timelineID.
// The internal seed sentinel row is omitted from the returned slice.
func (s *TimelineStore) GetSeenPanels(ctx context.Context, timelineID string, actorEntityID kernel.EntityID) ([]string, error) {
	if s == nil || s.reader == nil || strings.TrimSpace(timelineID) == "" || actorEntityID == 0 {
		return nil, nil
	}
	rows, err := s.reader.QueryContext(ctx,
		`SELECT panel_key FROM timeline_ui_seen_panels WHERE timeline_id = ? AND actor_entity_id = ? AND panel_key != ? ORDER BY panel_key ASC;`,
		timelineID, int64(actorEntityID), uiSeenPanelsSeedSentinel, // #nosec G115 -- entity id fits int64
	)
	if err != nil {
		return nil, fmt.Errorf("query seen panels: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, fmt.Errorf("scan seen panel: %w", err)
		}
		out = append(out, key)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate seen panels: %w", err)
	}
	return out, nil
}

// MarkPanelsSeen records panelKeys as seen for (timelineID, actorEntityID) at tick without touching WorldState or command_log.
func (s *TimelineStore) MarkPanelsSeen(ctx context.Context, timelineID string, actorEntityID kernel.EntityID, panelKeys []string, tick kernel.Tick) error {
	if s == nil || s.writer == nil || strings.TrimSpace(timelineID) == "" || actorEntityID == 0 || len(panelKeys) == 0 {
		return nil
	}
	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin mark seen panels: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx,
		`INSERT OR IGNORE INTO timeline_ui_seen_panels(timeline_id, actor_entity_id, panel_key, seen_at_tick) VALUES (?, ?, ?, ?);`,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare mark seen panels: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, raw := range panelKeys {
		k := strings.TrimSpace(raw)
		if k == "" || k == uiSeenPanelsSeedSentinel {
			continue
		}
		if _, err := stmt.ExecContext(ctx, timelineID, int64(actorEntityID), k, int64(tick)); err != nil { // #nosec G115 -- entity id fits int64
			_ = tx.Rollback()
			return fmt.Errorf("insert seen panel %q: %w", k, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit mark seen panels: %w", err)
	}
	return nil
}

// SeedSeenPanels idempotently seeds initially unlocked panelKeys for a brand-new (timelineID, actorEntityID).
// If the actor has already been seeded on timelineID, SeedSeenPanels is a no-op so later live unlocks remain unseen.
func (s *TimelineStore) SeedSeenPanels(ctx context.Context, timelineID string, actorEntityID kernel.EntityID, panelKeys []string, tick kernel.Tick) error {
	if s == nil || s.writer == nil || strings.TrimSpace(timelineID) == "" || actorEntityID == 0 {
		return nil
	}
	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed seen panels: %w", err)
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM timeline_ui_seen_panels WHERE timeline_id = ? AND actor_entity_id = ?;`,
		timelineID, int64(actorEntityID), // #nosec G115 -- entity id fits int64
	).Scan(&count); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("check seeded panels: %w", err)
	}
	if count > 0 {
		_ = tx.Rollback()
		return nil
	}
	stmt, err := tx.PrepareContext(ctx,
		`INSERT OR IGNORE INTO timeline_ui_seen_panels(timeline_id, actor_entity_id, panel_key, seen_at_tick) VALUES (?, ?, ?, ?);`,
	)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare seed seen panels: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	if _, err := stmt.ExecContext(ctx, timelineID, int64(actorEntityID), uiSeenPanelsSeedSentinel, int64(tick)); err != nil { // #nosec G115 -- entity id fits int64
		_ = tx.Rollback()
		return fmt.Errorf("insert seed sentinel: %w", err)
	}
	for _, raw := range panelKeys {
		k := strings.TrimSpace(raw)
		if k == "" || k == uiSeenPanelsSeedSentinel {
			continue
		}
		if _, err := stmt.ExecContext(ctx, timelineID, int64(actorEntityID), k, int64(tick)); err != nil { // #nosec G115 -- entity id fits int64
			_ = tx.Rollback()
			return fmt.Errorf("insert seeded panel %q: %w", k, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed seen panels: %w", err)
	}
	return nil
}

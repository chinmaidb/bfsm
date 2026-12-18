package events

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"schemeapp/backend/internal/ecommerce/application"
)

// OutboxRelay polls event_outbox and dispatches events to idempotent handlers.
type OutboxRelay struct {
	DB       *sql.DB
	Logger   *slog.Logger
	Handlers []application.EventHandler
	Interval time.Duration
}

func (r *OutboxRelay) Run(ctx context.Context) {
	interval := r.Interval
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := r.ProcessBatch(ctx); err != nil && ctx.Err() == nil && r.Logger != nil {
			r.Logger.Error("outbox relay batch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (r *OutboxRelay) ProcessBatch(ctx context.Context) error {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, event_id::text, event_type, payload
		FROM event_outbox
		WHERE published_at IS NULL AND attempts < 10
		ORDER BY id ASC
		LIMIT 50`)
	if err != nil {
		return err
	}
	type outboxRow struct {
		id        int64
		eventID   string
		eventType string
		payload   []byte
	}
	var batch []outboxRow
	for rows.Next() {
		var row outboxRow
		if err := rows.Scan(&row.id, &row.eventID, &row.eventType, &row.payload); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, row)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, ev := range batch {
		var handlerErr error
		for _, h := range r.Handlers {
			if h.EventType() != ev.eventType {
				continue
			}
			var already bool
			_ = r.DB.QueryRowContext(ctx, `
				SELECT EXISTS(SELECT 1 FROM event_outbox_processed WHERE event_id=$1 AND handler_name=$2)`,
				ev.eventID, h.HandlerName(),
			).Scan(&already)
			if already {
				continue
			}
			if err := h.Handle(ctx, ev.payload); err != nil {
				handlerErr = err
				break
			}
			_, _ = r.DB.ExecContext(ctx, `
				INSERT INTO event_outbox_processed(event_id, handler_name) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
				ev.eventID, h.HandlerName(),
			)
		}
		if handlerErr != nil {
			_, _ = r.DB.ExecContext(ctx, `
				UPDATE event_outbox SET attempts = attempts + 1, last_error = $2 WHERE id = $1`,
				ev.id, handlerErr.Error(),
			)
			continue
		}
		_, _ = r.DB.ExecContext(ctx, `
			UPDATE event_outbox SET published_at = now(), last_error = NULL WHERE id = $1`,
			ev.id,
		)
	}
	return nil
}

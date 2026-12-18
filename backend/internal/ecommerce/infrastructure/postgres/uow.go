package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	"schemeapp/backend/internal/ecommerce/domain"
)

type txKey struct{}

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func execFromCtx(ctx context.Context, db *sql.DB) querier {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok && tx != nil {
		return tx
	}
	return db
}

type UnitOfWork struct {
	DB *sql.DB
}

func (u UnitOfWork) WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok && tx != nil {
		return fn(ctx)
	}
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}
	return tx.Commit()
}

type OutboxWriter struct {
	DB *sql.DB
}

func (w OutboxWriter) Append(ctx context.Context, events ...domain.DomainEvent) error {
	q := execFromCtx(ctx, w.DB)
	for _, ev := range events {
		payload, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `
			INSERT INTO event_outbox(event_type, aggregate_type, aggregate_id, payload, occurred_at)
			VALUES ($1, $2, $3, $4::jsonb, $5)`,
			ev.EventType(), ev.AggregateType(), ev.AggregateID(), string(payload), ev.OccurredAt(),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

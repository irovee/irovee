// Package txctx carries the active Auth transaction through context for
// evidence hooks whose ceremony interface does not accept a transaction
// handle explicitly.
//
// It intentionally has no dependency on the ceremony, store, or evidence
// packages so those packages can import it without creating import cycles.
// Callers inside an existing transaction must bind it with WithTx; adapters
// then write audit/outbox rows on that exact transaction so a sink failure
// rolls the mutation back (fail closed).
package txctx

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is the statement execution surface shared by pgx.Tx and pools.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Querier matches store.Querier, pgx.Tx, and *pgxpool.Pool.
type Querier interface {
	Execer
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type queryKey struct{}

// WithQuerier binds an active transaction (or explicit querier) to ctx.
func WithQuerier(ctx context.Context, q Querier) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if q == nil {
		return ctx
	}
	return context.WithValue(ctx, queryKey{}, q)
}

// WithTx binds an active pgx transaction to ctx.
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	if tx == nil {
		return WithQuerier(ctx, nil)
	}
	return WithQuerier(ctx, tx)
}

// FromContext returns the transaction/querier bound by the caller, if any.
func FromContext(ctx context.Context) (Querier, bool) {
	if ctx == nil {
		return nil, false
	}
	q, ok := ctx.Value(queryKey{}).(Querier)
	if !ok || q == nil {
		return nil, false
	}
	return q, true
}

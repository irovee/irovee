package evidence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/irovee/irovee/modules/auth/internal/evidence/txctx"
)

// Execer is the minimal statement surface needed by evidence writers.
// pgx.Tx, *pgxpool.Pool, and store.Querier all satisfy it.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Querier mirrors store.Querier so the package can bind transactions without
// importing the generated store (and without creating an import cycle).
type Querier interface {
	Execer
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// WithTx binds the active caller transaction to ctx for adapters whose hook
// interface does not accept a transaction explicitly.
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return txctx.WithTx(ctx, tx)
}

// WithQuerier binds an active transaction/querier to ctx.
func WithQuerier(ctx context.Context, q Querier) context.Context {
	return txctx.WithQuerier(ctx, q)
}

// QuerierFromContext returns the transaction/querier bound to ctx.
func QuerierFromContext(ctx context.Context) (Querier, bool) {
	q, ok := txctx.FromContext(ctx)
	if !ok {
		return nil, false
	}
	return q, true
}

// runWithQuerier executes fn inside the caller's transaction when one is
// bound to ctx. Otherwise it uses the configured default querier; when that
// default is a pool it opens one local transaction covering every evidence
// write so partial evidence cannot commit.
func runWithQuerier(ctx context.Context, defaultQ Querier, fn func(context.Context, Querier) error) error {
	if q, ok := txctx.FromContext(ctx); ok && q != nil {
		return fn(ctx, q)
	}
	if defaultQ == nil {
		return errors.New("evidence: an active transaction or default querier is required")
	}
	if tx, ok := defaultQ.(pgx.Tx); ok {
		return fn(ctx, tx)
	}
	b, ok := defaultQ.(beginner)
	if !ok {
		return fn(ctx, defaultQ)
	}
	tx, err := b.Begin(ctx)
	if err != nil {
		return fmt.Errorf("evidence: begin transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("evidence: commit transaction: %w", err)
	}
	committed = true
	return nil
}

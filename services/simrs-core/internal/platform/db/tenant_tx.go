// Package db provides tenant-scoped PostgreSQL transaction wrappers and generated sqlc queries.
package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TenantContext carries mandatory multi-facility and care-relation attributes for PostgreSQL RLS.
type TenantContext struct {
	FacilityID uuid.UUID
	ActorID    uuid.UUID
	UnitIDs    []uuid.UUID
	BTGGrantID string
	RoleScope  string
}

// WithTenantTx runs fn inside a transaction after binding transaction-local RLS session settings.
func WithTenantTx(ctx context.Context, pool *pgxpool.Pool, tc TenantContext, fn func(ctx context.Context, tx pgx.Tx) error) error {
	if tc.FacilityID == uuid.Nil {
		return errors.New("tenant context requires non-nil app.facility_id")
	}
	if pool == nil {
		return errors.New("pgxpool cannot be nil")
	}
	if fn == nil {
		return errors.New("transaction callback cannot be nil")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tenant tx: %w", err)
	}
	defer func() {
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = tx.Rollback(rbCtx)
	}()

	actorVal := ""
	if tc.ActorID != uuid.Nil {
		actorVal = tc.ActorID.String()
	}
	unitStrings := make([]string, 0, len(tc.UnitIDs))
	for _, uid := range tc.UnitIDs {
		if uid != uuid.Nil {
			unitStrings = append(unitStrings, uid.String())
		}
	}

	// is_local = true guarantees settings reset automatically upon COMMIT or ROLLBACK across pooled connections.
	_, err = tx.Exec(ctx, `
		SELECT set_config('app.facility_id', $1, true),
		       set_config('app.actor_id', $2, true),
		       set_config('app.unit_ids', $3, true),
		       set_config('app.btg_grant_id', $4, true),
		       set_config('app.role_scope', $5, true)
	`, tc.FacilityID.String(), actorVal, strings.Join(unitStrings, ","), tc.BTGGrantID, tc.RoleScope)
	if err != nil {
		return fmt.Errorf("bind local RLS session context: %w", err)
	}

	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tenant tx: %w", err)
	}
	return nil
}

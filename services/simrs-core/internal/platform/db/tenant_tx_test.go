package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/rsd-sidawangi/simrs-core/internal/platform/db"
)

func TestWithTenantTxRejectsNilFacility(t *testing.T) {
	t.Parallel()

	err := db.WithTenantTx(context.Background(), nil, db.TenantContext{
		FacilityID: uuid.Nil,
		ActorID:    uuid.Must(uuid.NewV7()),
	}, func(ctx context.Context, tx pgx.Tx) error {
		return nil
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "facility_id")
}

func TestWithTenantTxDoesNotLeakAcrossPooledConns(t *testing.T) {
	appDSN := os.Getenv("SIMRS_TEST_PG_APP_DSN")
	if appDSN == "" {
		t.Skip("SIMRS_TEST_PG_APP_DSN belum diatur — menunggu PostgreSQL 18 / Docker Desktop aktif")
	}

	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(appDSN)
	require.NoError(t, err)
	cfg.MaxConns = 1

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	defer pool.Close()

	facID := uuid.Must(uuid.NewV7())
	actorID := uuid.Must(uuid.NewV7())
	unitID := uuid.Must(uuid.NewV7())

	err = db.WithTenantTx(ctx, pool, db.TenantContext{
		FacilityID: facID,
		ActorID:    actorID,
		UnitIDs:    []uuid.UUID{unitID},
	}, func(ctx context.Context, tx pgx.Tx) error {
		var inside string
		if qErr := tx.QueryRow(ctx, `SELECT current_setting('app.facility_id', true)`).Scan(&inside); qErr != nil {
			return qErr
		}
		require.Equal(t, facID.String(), inside)
		return nil
	})
	require.NoError(t, err)

	var after string
	err = pool.QueryRow(ctx, `SELECT COALESCE(current_setting('app.facility_id', true), '')`).Scan(&after)
	require.NoError(t, err)
	require.Equal(t, "", after, "RLS facility context leaked across pooled connection")
}

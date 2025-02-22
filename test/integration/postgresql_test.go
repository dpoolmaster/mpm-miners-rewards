package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	dsn := "postgres://p1pool:Rextra516255@127.0.0.1:54321/mpmreward?sslmode=disable"

	pool, err := pgxpool.Connect(context.Background(), dsn)

	require.NoError(t, err)
	require.NotNil(t, pool)

}

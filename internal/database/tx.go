package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// TxBeginner is the minimal surface needed to start a transaction.
// Both *pgxpool.Pool and *pgx.Conn satisfy it.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

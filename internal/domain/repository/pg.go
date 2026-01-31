package repository

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/interface/postgis"
	"github.com/ducthangng/geofleet/ride-service/service/debugger"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RideStore interface {
	postgis.Querier // Nhúng interface của SQLC vào đây
	ExecTx(ctx context.Context, fn func(ctx context.Context, queries postgis.Querier) error) error
}

type DataStore struct {
	DB *pgxpool.Pool

	// Embeded this to allow DataStore inherent the functions implemented by queries
	*postgis.Queries
}

func NewDataStore(queries *postgis.Queries) *DataStore {
	return &DataStore{
		DB:      singleton.GetConn().DB,
		Queries: queries,
	}
}

func (d *DataStore) ExecTx(ctx context.Context, fn func(ctx context.Context, queries postgis.Querier) error) error {

	var (
		fnScopeError error
	)

	tx, err := d.DB.BeginTx(ctx, pgx.TxOptions{}) // default
	if err != nil {
		debugger.Debugger(err)
		return err
	}
	defer tx.Rollback(ctx)

	qtx := d.Queries.WithTx(tx)

	fnScopeError = fn(ctx, qtx)
	if fnScopeError != nil {
		tx.Rollback(ctx)
		return fnScopeError
	}

	tx.Commit(ctx)
	return nil
}

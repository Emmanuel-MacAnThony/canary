package infra

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	urldomain "github.com/handrolled/canary/internal/url/domain"
	urlinfra "github.com/handrolled/canary/internal/url/infra"
	createurl "github.com/handrolled/canary/internal/url/usecases/create_url"
)

// PostgresCreateURLTxManager satisfies create_url.TxManager.
// It runs SaveURL and InsertSchedule inside a single pgx transaction, spanning
// both the url and monitor sqlc query sets.
type PostgresCreateURLTxManager struct {
	pool *pgxpool.Pool
	ctx  context.Context
}

func NewPostgresCreateURLTxManager(ctx context.Context, pool *pgxpool.Pool) *PostgresCreateURLTxManager {
	return &PostgresCreateURLTxManager{pool: pool, ctx: ctx}
}

func (m *PostgresCreateURLTxManager) WithTx(fn func(createurl.TxRepository) error) error {
	tx, err := m.pool.BeginTx(m.ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(m.ctx) //nolint:errcheck

	repo := &createURLTxRepository{
		urlQueries:     urlinfra.New(tx),
		monitorQueries: New(tx),
		ctx:            m.ctx,
	}

	if err := fn(repo); err != nil {
		return err
	}

	return tx.Commit(m.ctx)
}

type createURLTxRepository struct {
	urlQueries     *urlinfra.Queries
	monitorQueries *Queries
	ctx            context.Context
}

func (r *createURLTxRepository) Save(u urldomain.URL) (urldomain.URL, error) {
	row, err := r.urlQueries.SaveURL(r.ctx, urlinfra.SaveURLParams{
		Address:        u.Address,
		Interval:       int32(u.Interval),
		ThresholdValue: int32(u.ThresholdValue),
		CurrentStatus:  pgtype.Text{String: string(*u.CurrentStatus), Valid: true},
	})
	if err != nil {
		return urldomain.URL{}, err
	}

	var status *urldomain.Status
	if row.CurrentStatus.Valid {
		s := urldomain.Status(row.CurrentStatus.String)
		status = &s
	}
	return urldomain.URL{
		ID:             row.ID,
		Address:        row.Address,
		Interval:       int(row.Interval),
		ThresholdValue: int(row.ThresholdValue),
		CurrentStatus:  status,
	}, nil
}

func (r *createURLTxRepository) CreateSchedule(urlID string, interval, thresholdValue, responseTimeThresholdMs, pingTimeoutMs int) error {
	_, err := r.monitorQueries.InsertSchedule(r.ctx, InsertScheduleParams{
		UrlID:                   urlID,
		Interval:                int32(interval),
		ThresholdValue:          int32(thresholdValue),
		ResponseTimeThresholdMs: int32(responseTimeThresholdMs),
		PingTimeoutMs:           int32(pingTimeoutMs),
	})
	return err
}

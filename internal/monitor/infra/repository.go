package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/handrolled/canary/internal/monitor/domain"
	processresult "github.com/handrolled/canary/internal/monitor/usecases/process_result"
	urldomain "github.com/handrolled/canary/internal/url/domain"
)

// PostgresScheduleRepository satisfies both getdueurls.ScheduleRepository
// and processresult.ScheduleRepository via implicit interface matching.
type PostgresScheduleRepository struct {
	queries *Queries
	ctx     context.Context
}

func NewPostgresScheduleRepository(ctx context.Context, pool *pgxpool.Pool) *PostgresScheduleRepository {
	return &PostgresScheduleRepository{
		queries: New(pool),
		ctx:     ctx,
	}
}

func (r *PostgresScheduleRepository) FetchAndMarkInFlight(stuckThreshold time.Duration) ([]domain.URLSchedule, error) {
	rows, err := r.queries.FetchAndMarkInFlight(r.ctx, durationToInterval(stuckThreshold))
	if err != nil {
		return nil, err
	}
	schedules := make([]domain.URLSchedule, len(rows))
	for i, row := range rows {
		schedules[i] = toDomainScheduleFromFetch(row)
	}
	return schedules, nil
}

func (r *PostgresScheduleRepository) GetByURLID(urlID string) (domain.URLSchedule, error) {
	row, err := r.queries.GetScheduleByURLID(r.ctx, urlID)
	if err != nil {
		return domain.URLSchedule{}, err
	}
	return toDomainScheduleFromGet(row), nil
}

// PostgresPingResultRepository satisfies get_ping_results.PingResultRepository.
type PostgresPingResultRepository struct {
	queries *Queries
	ctx     context.Context
}

func NewPostgresPingResultRepository(ctx context.Context, pool *pgxpool.Pool) *PostgresPingResultRepository {
	return &PostgresPingResultRepository{queries: New(pool), ctx: ctx}
}

func (r *PostgresPingResultRepository) GetRecent(urlID string, limit int) ([]domain.PingResult, error) {
	rows, err := r.queries.GetRecentPingResults(r.ctx, GetRecentPingResultsParams{
		UrlID:   urlID,
		Column2: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	results := make([]domain.PingResult, len(rows))
	for i, row := range rows {
		results[i] = domain.PingResult{
			URLID:          row.UrlID,
			Reachable:      row.Reachable,
			StatusCode:     int(row.StatusCode),
			ResponseTimeMs: int(row.ResponseTimeMs),
			TimedOut:       row.TimedOut,
			CheckedAt:      row.CheckedAt.Time,
		}
	}
	return results, nil
}

// PostgresURLRepository satisfies processresult.URLRepository.
type PostgresURLRepository struct {
	queries *Queries
	ctx     context.Context
}

func NewPostgresURLRepository(ctx context.Context, pool *pgxpool.Pool) *PostgresURLRepository {
	return &PostgresURLRepository{
		queries: New(pool),
		ctx:     ctx,
	}
}

func (r *PostgresURLRepository) GetCurrentStatus(urlID string) (urldomain.Status, error) {
	raw, err := r.queries.GetURLCurrentStatus(r.ctx, urlID)
	if err != nil {
		return "", err
	}
	if !raw.Valid {
		return urldomain.StatusPending, nil
	}
	return urldomain.Status(raw.String), nil
}

// PostgresTxManager satisfies processresult.TxManager.
// It opens a pgx transaction, runs fn, then commits or rolls back.
type PostgresTxManager struct {
	pool *pgxpool.Pool
	ctx  context.Context
}

func NewPostgresTxManager(ctx context.Context, pool *pgxpool.Pool) *PostgresTxManager {
	return &PostgresTxManager{pool: pool, ctx: ctx}
}

func (m *PostgresTxManager) WithTx(fn func(processresult.TxRepository) error) error {
	tx, err := m.pool.BeginTx(m.ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(m.ctx) //nolint:errcheck

	repo := &PostgresTxRepository{queries: New(tx), ctx: m.ctx}

	if err := fn(repo); err != nil {
		return err
	}

	return tx.Commit(m.ctx)
}

// PostgresTxRepository satisfies processresult.TxRepository.
// All methods execute inside the transaction opened by PostgresTxManager.
type PostgresTxRepository struct {
	queries *Queries
	ctx     context.Context
}

func (r *PostgresTxRepository) SavePingResult(result domain.PingResult) error {
	_, err := r.queries.InsertPingResult(r.ctx, InsertPingResultParams{
		UrlID:          result.URLID,
		Reachable:      result.Reachable,
		StatusCode:     int32(result.StatusCode),
		ResponseTimeMs: int32(result.ResponseTimeMs),
		TimedOut:       result.TimedOut,
		CheckedAt:      pgtype.Timestamptz{Time: result.CheckedAt, Valid: true},
	})
	return err
}

func (r *PostgresTxRepository) UpdateScheduleAfterPing(urlID string, interval, consecutiveFails int) error {
	_, err := r.queries.UpdateAfterPing(r.ctx, UpdateAfterPingParams{
		UrlID:               urlID,
		Column2:             float64(interval),
		ConsecutiveFailures: int32(consecutiveFails),
	})
	return err
}

func (r *PostgresTxRepository) UpdateURLStatus(urlID string, status urldomain.Status) error {
	return r.queries.UpdateURLCurrentStatus(r.ctx, UpdateURLCurrentStatusParams{
		ID:            urlID,
		CurrentStatus: pgtype.Text{String: string(status), Valid: true},
	})
}

func (r *PostgresTxRepository) InsertAlert(urlID string, oldStatus, newStatus urldomain.Status) error {
	_, err := r.queries.InsertAlert(r.ctx, InsertAlertParams{
		UrlID:     urlID,
		OldStatus: string(oldStatus),
		NewStatus: string(newStatus),
	})
	return err
}

func durationToInterval(d time.Duration) pgtype.Interval {
	return pgtype.Interval{
		Microseconds: d.Microseconds(),
		Valid:        true,
	}
}

func toDomainScheduleFromFetch(row FetchAndMarkInFlightRow) domain.URLSchedule {
	return domain.URLSchedule{
		URLID:                   row.UrlID,
		Address:                 row.Address,
		InFlight:                row.InFlight,
		InFlightSince:           nullableTime(row.InFlightSince),
		LastPingedAt:            nullableTime(row.LastPingedAt),
		NextPingAt:              row.NextPingAt.Time,
		ConsecutiveFailures:     int(row.ConsecutiveFailures),
		Interval:                int(row.Interval),
		ThresholdValue:          int(row.ThresholdValue),
		ResponseTimeThresholdMs: int(row.ResponseTimeThresholdMs),
		PingTimeoutMs:           int(row.PingTimeoutMs),
	}
}

func toDomainScheduleFromGet(row GetScheduleByURLIDRow) domain.URLSchedule {
	return domain.URLSchedule{
		URLID:                   row.UrlID,
		Address:                 row.Address,
		InFlight:                row.InFlight,
		InFlightSince:           nullableTime(row.InFlightSince),
		LastPingedAt:            nullableTime(row.LastPingedAt),
		NextPingAt:              row.NextPingAt.Time,
		ConsecutiveFailures:     int(row.ConsecutiveFailures),
		Interval:                int(row.Interval),
		ThresholdValue:          int(row.ThresholdValue),
		ResponseTimeThresholdMs: int(row.ResponseTimeThresholdMs),
		PingTimeoutMs:           int(row.PingTimeoutMs),
	}
}

func nullableTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

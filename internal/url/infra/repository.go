package infra

import (
	"context"
	"fmt"
	"time"

	"github.com/handrolled/canary/internal/url/domain"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresURLRepository struct {
	queries *Queries
	ctx     context.Context
}

func NewPostgresURLRepository(ctx context.Context, db *pgxpool.Pool) *PostgresURLRepository {
	return &PostgresURLRepository{
		queries: New(db),
		ctx:     ctx,
	}
}

func (r *PostgresURLRepository) ExistsByAddress(address string) (bool, error) {
	exists, err := r.queries.ExistsByAddress(r.ctx, address)
	if err != nil {
		return false, fmt.Errorf("checking address existence: %w", err)
	}
	return exists, nil
}

func (r *PostgresURLRepository) Save(u domain.URL) (domain.URL, error) {
	row, err := r.queries.SaveURL(r.ctx, SaveURLParams{
		Address:        u.Address,
		Interval:       int32(u.Interval),
		ThresholdValue: int32(u.ThresholdValue),
		CurrentStatus:  pgtype.Text{String: string(*u.CurrentStatus), Valid: true},
	})
	if err != nil {
		return domain.URL{}, fmt.Errorf("saving url: %w", err)
	}
	return toDomain(row), nil
}

func (r *PostgresURLRepository) ListAll() ([]domain.URLSummary, error) {
	rows, err := r.queries.ListURLs(r.ctx)
	if err != nil {
		return nil, err
	}
	summaries := make([]domain.URLSummary, len(rows))
	for i, row := range rows {
		summaries[i] = rowToURLSummary(
			row.ID, row.Address, row.CurrentStatus, row.CreatedAt,
			int(row.Interval), int(row.ThresholdValue),
			row.ResponseTimeThresholdMs, row.LastPingedAt, int(row.LatestResponseTimeMs),
		)
	}
	return summaries, nil
}

func (r *PostgresURLRepository) GetByID(id string) (domain.URLSummary, error) {
	row, err := r.queries.GetURLByID(r.ctx, id)
	if err != nil {
		return domain.URLSummary{}, err
	}
	return rowToURLSummary(
		row.ID, row.Address, row.CurrentStatus, row.CreatedAt,
		int(row.Interval), int(row.ThresholdValue),
		row.ResponseTimeThresholdMs, row.LastPingedAt, int(row.LatestResponseTimeMs),
	), nil
}

func rowToURLSummary(
	id, address string,
	currentStatus pgtype.Text,
	createdAt pgtype.Timestamptz,
	interval, thresholdValue int,
	responseTimeThresholdMs pgtype.Int4,
	lastPingedAt pgtype.Timestamptz,
	latestResponseTimeMs int,
) domain.URLSummary {
	var status domain.Status
	if currentStatus.Valid {
		status = domain.Status(currentStatus.String)
	}

	var responseThreshold int
	if responseTimeThresholdMs.Valid {
		responseThreshold = int(responseTimeThresholdMs.Int32)
	}

	var lastPinged *time.Time
	if lastPingedAt.Valid {
		lastPinged = &lastPingedAt.Time
	}

	var latestMs *int
	if latestResponseTimeMs > 0 {
		latestMs = &latestResponseTimeMs
	}

	return domain.URLSummary{
		ID:                      id,
		Address:                 address,
		Status:                  status,
		Interval:                interval,
		ThresholdValue:          thresholdValue,
		ResponseTimeThresholdMs: responseThreshold,
		LastPingedAt:            lastPinged,
		LatestResponseTimeMs:    latestMs,
		CreatedAt:               createdAt.Time,
	}
}

func toDomain(row SaveURLRow) domain.URL {
	var status *domain.Status
	if row.CurrentStatus.Valid {
		s := domain.Status(row.CurrentStatus.String)
		status = &s
	}
	return domain.URL{
		ID:             row.ID,
		Address:        row.Address,
		Interval:       int(row.Interval),
		ThresholdValue: int(row.ThresholdValue),
		CurrentStatus:  status,
	}
}

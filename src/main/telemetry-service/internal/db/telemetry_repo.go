package db

import (
	"context"
	"errors"
	"time"
    "strconv"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type TelemetryData struct {
	ID         int64     `json:"id"`
	DeviceID   int64     `json:"device_id"`
	Metric     string    `json:"metric"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	RecordedAt time.Time `json:"recorded_at"`
}

type TelemetryRepo struct {
	pool *pgxpool.Pool
}

func NewTelemetryRepo(pool *pgxpool.Pool) *TelemetryRepo {
	return &TelemetryRepo{pool: pool}
}

func (r *TelemetryRepo) GetCurrent(ctx context.Context, deviceID int64) (*TelemetryData, error) {
	var t TelemetryData
	err := r.pool.QueryRow(ctx,
		`SELECT id, device_id, metric, value, unit, recorded_at
		 FROM telemetry.telemetry_data
		 WHERE device_id = $1
		 ORDER BY recorded_at DESC
		 LIMIT 1`, deviceID,
	).Scan(&t.ID, &t.DeviceID, &t.Metric, &t.Value, &t.Unit, &t.RecordedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TelemetryRepo) GetHistory(ctx context.Context, deviceID int64, from, to *time.Time) ([]TelemetryData, error) {
	query := `SELECT id, device_id, metric, value, unit, recorded_at
	          FROM telemetry.telemetry_data
	          WHERE device_id = $1`
	args := []interface{}{deviceID}

	if from != nil {
		query += ` AND recorded_at >= $2`
		args = append(args, *from)
	}
	if to != nil {
		query += ` AND recorded_at <= $` + itoa(len(args)+1)
		args = append(args, *to)
	}
	query += ` ORDER BY recorded_at DESC LIMIT 1000`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []TelemetryData
	for rows.Next() {
		var t TelemetryData
		if err := rows.Scan(&t.ID, &t.DeviceID, &t.Metric, &t.Value, &t.Unit, &t.RecordedAt); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func (r *TelemetryRepo) Insert(ctx context.Context, deviceID int64, metric string, value float64, unit string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO telemetry.telemetry_data (device_id, metric, value, unit)
		 VALUES ($1, $2, $3, $4)`,
		deviceID, metric, value, unit,
	)
	return err
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

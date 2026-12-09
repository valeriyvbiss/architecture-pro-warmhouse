package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Device struct {
	ID           int64  `json:"id"`
	HouseID      int64  `json:"house_id"`
	TypeID       int64  `json:"type_id"`
	SerialNumber string `json:"serial_number"`
	Status       string `json:"status"`
}

type DeviceRepo struct {
	pool *pgxpool.Pool
}

func NewDeviceRepo(pool *pgxpool.Pool) *DeviceRepo {
	return &DeviceRepo{pool: pool}
}

func (r *DeviceRepo) GetByID(ctx context.Context, id int64) (*Device, error) {
	var d Device
	err := r.pool.QueryRow(ctx,
		`SELECT id, house_id, type_id, serial_number, status
		 FROM devices.device WHERE id = $1`, id,
	).Scan(&d.ID, &d.HouseID, &d.TypeID, &d.SerialNumber, &d.Status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DeviceRepo) UpdateStatus(ctx context.Context, id int64, status string) (*Device, error) {
	var d Device
	err := r.pool.QueryRow(ctx,
		`UPDATE devices.device SET status = $2
		 WHERE id = $1
		 RETURNING id, house_id, type_id, serial_number, status`,
		id, status,
	).Scan(&d.ID, &d.HouseID, &d.TypeID, &d.SerialNumber, &d.Status)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

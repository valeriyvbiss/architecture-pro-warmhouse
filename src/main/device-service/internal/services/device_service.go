package services

import (
	"context"

	"warmhouse/device-service/internal/db"
)

type DeviceService struct {
	repo *db.DeviceRepo
}

func NewDeviceService(repo *db.DeviceRepo) *DeviceService {
	return &DeviceService{repo: repo}
}

func (s *DeviceService) GetDevice(ctx context.Context, id int64) (*db.Device, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *DeviceService) UpdateState(ctx context.Context, id int64, status string) (*db.Device, error) {
	return s.repo.UpdateStatus(ctx, id, status)
}

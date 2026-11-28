// Vehicles in PostgreSQL, loaded with their devices ordered by serial.

package repository

import (
	"context"
	"errors"

	"simon-fleet-api/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) List(ctx context.Context) ([]database.Vehicle, error) {
	var vehicles []database.Vehicle
	err := r.db.WithContext(ctx).Preload("Devices", orderBySerial).Order("name").Find(&vehicles).Error
	return vehicles, err
}

func (r *VehicleRepository) FindByID(ctx context.Context, id uuid.UUID) (*database.Vehicle, error) {
	var v database.Vehicle
	err := r.db.WithContext(ctx).Preload("Devices", orderBySerial).Where("id = ?", id).Take(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, database.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func orderBySerial(db *gorm.DB) *gorm.DB {
	return db.Order("serial")
}

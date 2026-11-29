// Alerts in PostgreSQL. A partial unique index allows a single active alert per vehicle and type.

package repository

import (
	"context"
	"errors"

	"simon-fleet-api/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

type AlertRepository struct {
	db *gorm.DB
}

func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) FindActive(ctx context.Context, vehicleID uuid.UUID, alertType database.AlertType) (*database.Alert, error) {
	var alert database.Alert
	err := r.db.WithContext(ctx).
		Where("vehicle_id = ? AND type = ? AND status <> ?", vehicleID, alertType, database.AlertStatusResolved).
		Take(&alert).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &alert, nil
}

func (r *AlertRepository) Create(ctx context.Context, alert *database.Alert) error {
	err := r.db.WithContext(ctx).Create(alert).Error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return database.ErrAlreadyExists
	}
	return err
}

func (r *AlertRepository) FindByID(ctx context.Context, id uuid.UUID) (*database.Alert, error) {
	var alert database.Alert
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&alert).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, database.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &alert, nil
}

func (r *AlertRepository) List(ctx context.Context, statuses []database.AlertStatus, limit int) ([]database.Alert, error) {
	q := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit)
	if len(statuses) > 0 {
		q = q.Where("status IN ?", statuses)
	}
	var alerts []database.Alert
	err := q.Find(&alerts).Error
	return alerts, err
}

func (r *AlertRepository) Save(ctx context.Context, alert *database.Alert) error {
	err := r.db.WithContext(ctx).Save(alert).Error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
		return database.ErrMissingRef
	}
	return err
}

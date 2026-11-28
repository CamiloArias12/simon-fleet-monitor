// GORM models with UUIDv7 keys (DESIGN.md §4). A vehicle has devices; each device message is one telemetry row
// with every sensor. last_seen_at and api_key_last_used_at are copied from memory at most once a minute.

package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func newID(id uuid.UUID) (uuid.UUID, error) {
	if id != uuid.Nil {
		return id, nil
	}
	return uuid.NewV7()
}

type UserRole string

const (
	UserRoleAdmin  UserRole = "admin"
	UserRoleViewer UserRole = "viewer"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name         string    `gorm:"type:varchar(80);not null"`
	Email        string    `gorm:"type:varchar(120);not null;uniqueIndex:uq_users_email"`
	PasswordHash string    `gorm:"type:varchar(72);not null"`
	Role         UserRole  `gorm:"type:varchar(10);not null;check:chk_users_role,role IN ('admin','viewer')"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;not null"`
}

func (u *User) BeforeCreate(*gorm.DB) (err error) {
	u.ID, err = newID(u.ID)
	return err
}

type Vehicle struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name               string    `gorm:"type:varchar(80);not null"`
	Plate              string    `gorm:"type:varchar(10);not null;uniqueIndex:uq_vehicles_plate"`
	TankCapacityLiters float64   `gorm:"type:double precision;not null;check:chk_vehicles_tank_capacity,tank_capacity_liters > 0"`
	Devices            []Device  `gorm:"foreignKey:VehicleID"`
	CreatedAt          time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt          time.Time `gorm:"type:timestamptz;not null"`
}

func (v *Vehicle) BeforeCreate(*gorm.DB) (err error) {
	v.ID, err = newID(v.ID)
	return err
}

type DeviceStatus string

const (
	DeviceStatusActive   DeviceStatus = "active"
	DeviceStatusInactive DeviceStatus = "inactive"
)

type Device struct {
	ID               uuid.UUID    `gorm:"type:uuid;primaryKey"`
	VehicleID        *uuid.UUID   `gorm:"type:uuid;index:idx_devices_vehicle"`
	Vehicle          *Vehicle     `gorm:"constraint:OnDelete:SET NULL"`
	Serial           string       `gorm:"type:varchar(32);not null;uniqueIndex:uq_devices_serial"`
	APIKeyHash       *string      `gorm:"type:char(64);uniqueIndex:uq_devices_api_key_hash"`
	Status           DeviceStatus `gorm:"type:varchar(10);not null;default:'active';check:chk_devices_status,status IN ('active','inactive')"`
	LastSeenAt       *time.Time   `gorm:"type:timestamptz"`
	APIKeyLastUsedAt *time.Time   `gorm:"type:timestamptz"`
	InstalledAt      *time.Time   `gorm:"type:timestamptz"`
	CreatedAt        time.Time    `gorm:"type:timestamptz;not null"`
	UpdatedAt        time.Time    `gorm:"type:timestamptz;not null"`
}

func (d *Device) BeforeCreate(*gorm.DB) (err error) {
	d.ID, err = newID(d.ID)
	return err
}

type Telemetry struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey"`
	DeviceID           uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_telemetry_device_recorded,priority:1"`
	Device             *Device   `gorm:"constraint:OnDelete:CASCADE"`
	RecordedAt         time.Time `gorm:"type:timestamptz;not null;uniqueIndex:uq_telemetry_device_recorded,priority:2,sort:desc"`
	ReceivedAt         time.Time `gorm:"type:timestamptz;not null;default:now()"`
	Latitude           float64   `gorm:"type:double precision;not null;check:chk_telemetry_latitude,latitude BETWEEN -90 AND 90"`
	Longitude          float64   `gorm:"type:double precision;not null;check:chk_telemetry_longitude,longitude BETWEEN -180 AND 180"`
	SpeedKmh           float64   `gorm:"type:double precision;not null;check:chk_telemetry_speed,speed_kmh BETWEEN 0 AND 300"`
	HeadingDeg         *float64  `gorm:"type:double precision;check:chk_telemetry_heading,heading_deg >= 0 AND heading_deg < 360"`
	AccuracyM          *float64  `gorm:"type:double precision;check:chk_telemetry_accuracy,accuracy_m >= 0"`
	FuelLiters         float64   `gorm:"type:double precision;not null;check:chk_telemetry_fuel,fuel_liters >= 0"`
	TemperatureCelsius float64   `gorm:"type:double precision;not null;check:chk_telemetry_temperature,temperature_celsius BETWEEN -50 AND 200"`
}

func (Telemetry) TableName() string { return "telemetry" }

func (t *Telemetry) BeforeCreate(*gorm.DB) (err error) {
	t.ID, err = newID(t.ID)
	return err
}

type AlertType string

const AlertTypeLowFuel AlertType = "low_fuel"

type AlertSeverity string

const (
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

type AlertStatus string

const (
	AlertStatusOpen         AlertStatus = "open"
	AlertStatusAcknowledged AlertStatus = "acknowledged"
	AlertStatusResolved     AlertStatus = "resolved"
)

type Alert struct {
	ID                 uuid.UUID     `gorm:"type:uuid;primaryKey"`
	VehicleID          uuid.UUID     `gorm:"type:uuid;not null;index:idx_alerts_vehicle"`
	Vehicle            *Vehicle      `gorm:"constraint:OnDelete:CASCADE"`
	Type               AlertType     `gorm:"type:varchar(20);not null;check:chk_alerts_type,type IN ('low_fuel')"`
	Severity           AlertSeverity `gorm:"type:varchar(10);not null;check:chk_alerts_severity,severity IN ('warning','critical')"`
	Status             AlertStatus   `gorm:"type:varchar(15);not null;default:'open';index:idx_alerts_status_created,priority:1;check:chk_alerts_status,status IN ('open','acknowledged','resolved')"`
	Message            string        `gorm:"type:text;not null"`
	AutonomyMinutes    float64       `gorm:"type:double precision;not null"`
	ConsumptionLph     float64       `gorm:"type:double precision;not null"`
	FuelLiters         float64       `gorm:"type:double precision;not null"`
	CreatedAt          time.Time     `gorm:"type:timestamptz;not null;index:idx_alerts_status_created,priority:2,sort:desc"`
	UpdatedAt          time.Time     `gorm:"type:timestamptz;not null"`
	AcknowledgedAt     *time.Time    `gorm:"type:timestamptz"`
	AcknowledgedBy     *uuid.UUID    `gorm:"type:uuid"`
	AcknowledgedByUser *User         `gorm:"foreignKey:AcknowledgedBy;constraint:OnDelete:SET NULL"`
	ResolvedAt         *time.Time    `gorm:"type:timestamptz"`
}

func (a *Alert) BeforeCreate(*gorm.DB) (err error) {
	a.ID, err = newID(a.ID)
	return err
}

type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
)

type PushToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index:idx_push_tokens_user"`
	User      *User     `gorm:"constraint:OnDelete:CASCADE"`
	Token     string    `gorm:"type:varchar(255);not null;uniqueIndex:uq_push_tokens_token"`
	Platform  Platform  `gorm:"type:varchar(10);not null;check:chk_push_tokens_platform,platform IN ('ios','android')"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null"`
}

func (p *PushToken) BeforeCreate(*gorm.DB) (err error) {
	p.ID, err = newID(p.ID)
	return err
}

//go:build integration

// Integration tests against a real PostgreSQL started with testcontainers and migrated with the app's own
// migrations. Run with: go test -tags integration ./tests/integration/... (needs Docker).

package integration

import (
	"context"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"simon-fleet-api/database"
	"simon-fleet-api/pkg/dto"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var (
	db  *gorm.DB
	ctx = context.Background()
	t0  = time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
)

func TestMain(m *testing.M) {
	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("simon_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Fatalf("starting postgres: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatalf("connection string: %v", err)
	}
	db, err = gorm.Open(gormpostgres.Open(dsn), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		log.Fatalf("opening database: %v", err)
	}
	quiet := logrus.New()
	quiet.SetOutput(io.Discard)
	database.RunMigrations(db, quiet)

	code := m.Run()
	_ = testcontainers.TerminateContainer(container)
	os.Exit(code)
}

func reset(t *testing.T) {
	t.Helper()
	require.NoError(t, db.Exec(`TRUNCATE users, vehicles, devices, telemetry, alerts, push_tokens CASCADE`).Error)
}

func seedVehicle(t *testing.T, name, plate string) database.Vehicle {
	t.Helper()
	v := database.Vehicle{Name: name, Plate: plate, TankCapacityLiters: 60}
	require.NoError(t, db.Create(&v).Error)
	return v
}

func seedDevice(t *testing.T, vehicleID *uuid.UUID, serial, keyHash string, status database.DeviceStatus) database.Device {
	t.Helper()
	d := database.Device{VehicleID: vehicleID, Serial: serial, APIKeyHash: &keyHash, Status: status}
	require.NoError(t, db.Create(&d).Error)
	return d
}

func seedUser(t *testing.T, email string, role database.UserRole) database.User {
	t.Helper()
	u := database.User{Name: email, Email: email, PasswordHash: "x", Role: role}
	require.NoError(t, db.Create(&u).Error)
	return u
}

func reading(at time.Time, liters float64) dto.ReadingInput {
	return dto.ReadingInput{
		RecordedAt:  at,
		GPS:         &dto.GPSInput{Latitude: 4.65, Longitude: -74.08, SpeedKmh: 40},
		Fuel:        &dto.FuelInput{Liters: liters},
		Temperature: &dto.TemperatureInput{Celsius: 88},
	}
}

func message(device database.Device, readings ...dto.ReadingInput) dto.TelemetryMessage {
	return dto.TelemetryMessage{DeviceID: device.ID, VehicleID: *device.VehicleID, ReceivedAt: t0, Readings: readings}
}

func count(t *testing.T, table string) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.Table(table).Count(&n).Error)
	return n
}

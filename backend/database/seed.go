// Demo seed (SETUP.md): upserts users, vehicles and one device per vehicle, regenerating device keys into the
// git-ignored device-keys.json because a lost plain key cannot be recovered from its hash.

package database

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"simon-fleet-api/pkg/security"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const DeviceKeysFile = "device-keys.json"

type DeviceKey struct {
	DeviceID           uuid.UUID `json:"deviceId"`
	DeviceSerial       string    `json:"deviceSerial"`
	VehicleID          uuid.UUID `json:"vehicleId"`
	Name               string    `json:"name"`
	Plate              string    `json:"plate"`
	TankCapacityLiters float64   `json:"tankCapacityLiters"`
	APIKey             string    `json:"apiKey"`
}

type seedUser struct {
	name, email, password string
	role                  UserRole
}

var seedUsers = []seedUser{
	{"Administrador", "admin@simon.co", "Admin123!", UserRoleAdmin},
	{"Operador", "viewer@simon.co", "Viewer123!", UserRoleViewer},
}

type seedVehicle struct {
	serial  string
	vehicle Vehicle
}

var seedVehicles = []seedVehicle{
	{"DEV-4821-XC54", Vehicle{Name: "Camión 01", Plate: "KLM123", TankCapacityLiters: 60}},
	{"DEV-7310-BQ19", Vehicle{Name: "Camión 02", Plate: "NOP456", TankCapacityLiters: 80}},
	{"DEV-1958-HT07", Vehicle{Name: "Furgón 03", Plate: "QRS789", TankCapacityLiters: 50}},
	{"DEV-6642-MZ33", Vehicle{Name: "Furgón 04", Plate: "TUV012", TankCapacityLiters: 50}},
	{"DEV-3075-RW88", Vehicle{Name: "Camión 05", Plate: "WXY345", TankCapacityLiters: 100}},
}

func RunSeeders(db *gorm.DB, logger *logrus.Logger) {
	var keys []DeviceKey
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := seedAllUsers(tx); err != nil {
			return err
		}
		var err error
		keys, err = seedAllVehicles(tx)
		return err
	})
	if err != nil {
		logger.WithError(err).Fatal("seeding failed")
	}

	if err := writeDeviceKeys(keys); err != nil {
		logger.WithError(err).Fatal("writing device keys")
	}
	logger.WithField("file", DeviceKeysFile).Infof("Seeded %d users and %d vehicles", len(seedUsers), len(keys))
}

func seedAllUsers(tx *gorm.DB) error {
	for _, su := range seedUsers {
		hash, err := security.HashPassword(su.password)
		if err != nil {
			return fmt.Errorf("hashing password for %s: %w", su.email, err)
		}
		user := User{Name: su.name, Email: su.email, PasswordHash: hash, Role: su.role}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "email"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "password_hash", "role", "updated_at"}),
		}).Create(&user).Error
		if err != nil {
			return fmt.Errorf("seeding user %s: %w", su.email, err)
		}
	}
	return nil
}

func seedAllVehicles(tx *gorm.DB) ([]DeviceKey, error) {
	keys := make([]DeviceKey, 0, len(seedVehicles))
	for _, sv := range seedVehicles {
		vehicle := sv.vehicle
		err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "plate"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "tank_capacity_liters", "updated_at"}),
		}).Create(&vehicle).Error
		if err != nil {
			return nil, fmt.Errorf("seeding vehicle %s: %w", sv.vehicle.Plate, err)
		}
		if err := tx.Select("id").Where("plate = ?", sv.vehicle.Plate).Take(&vehicle).Error; err != nil {
			return nil, fmt.Errorf("reading vehicle %s: %w", sv.vehicle.Plate, err)
		}

		plain, hash, err := security.GenerateDeviceKey()
		if err != nil {
			return nil, fmt.Errorf("generating key for %s: %w", sv.serial, err)
		}
		installed := time.Now().UTC()
		device := Device{VehicleID: &vehicle.ID, Serial: sv.serial, APIKeyHash: &hash, Status: DeviceStatusActive, InstalledAt: &installed}
		err = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "serial"}},
			DoUpdates: clause.AssignmentColumns([]string{"vehicle_id", "api_key_hash", "status", "updated_at"}),
		}).Create(&device).Error
		if err != nil {
			return nil, fmt.Errorf("seeding device %s: %w", sv.serial, err)
		}
		if err := tx.Select("id").Where("serial = ?", sv.serial).Take(&device).Error; err != nil {
			return nil, fmt.Errorf("reading device %s: %w", sv.serial, err)
		}

		keys = append(keys, DeviceKey{
			DeviceID:           device.ID,
			DeviceSerial:       sv.serial,
			VehicleID:          vehicle.ID,
			Name:               sv.vehicle.Name,
			Plate:              sv.vehicle.Plate,
			TankCapacityLiters: sv.vehicle.TankCapacityLiters,
			APIKey:             plain,
		})
	}
	return keys, nil
}

func writeDeviceKeys(keys []DeviceKey) error {
	data, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(DeviceKeysFile, append(data, '\n'), 0o600)
}

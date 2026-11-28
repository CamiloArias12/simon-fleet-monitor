// Schema migrations. The partial unique index on active alerts is idempotent raw SQL because GORM tags
// cannot express it.

package database

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func models() []any {
	return []any{&User{}, &Vehicle{}, &Device{}, &Telemetry{}, &Alert{}, &PushToken{}}
}

var sqlIndexes = []string{
	`CREATE UNIQUE INDEX IF NOT EXISTS uq_alerts_vehicle_type_active
		ON alerts (vehicle_id, type) WHERE status <> 'resolved'`,
}

func RunMigrations(db *gorm.DB, logger *logrus.Logger) {
	for _, m := range models() {
		if err := db.AutoMigrate(m); err != nil {
			logger.WithError(err).Fatalf("migration failed for %T", m)
		}
	}

	for _, ddl := range sqlIndexes {
		if err := db.Exec(ddl).Error; err != nil {
			logger.WithError(err).Fatalf("creating index: %s", ddl)
		}
	}

	logger.Info("Migrations applied")
}

func DropAllTables(db *gorm.DB, logger *logrus.Logger) {
	ms := models()
	for i := len(ms) - 1; i >= 0; i-- {
		if err := db.Migrator().DropTable(ms[i]); err != nil {
			logger.WithError(err).Errorf("drop failed for %T", ms[i])
		}
	}
	logger.Info("Tables dropped")
}

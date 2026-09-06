package database

import (
	"log/slog"

	"github.com/tonysanchez64/diagram2iac/internal/config"
	"github.com/tonysanchez64/diagram2iac/internal/database/models"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg *config.Config, log *slog.Logger) *gorm.DB {
	var db *gorm.DB
	var err error

	switch cfg.DBDriver {
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(cfg.DatabaseURL), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		log.Info("Connected to SQLite (Local/Test Mode)")

	default: // Postgres
		db, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		})
		log.Info("Connected to PostgreSQL")
	}

	if err != nil {
		log.Error("Error connecting to database", slog.String("error", err.Error()))
		return nil
	}

	err = db.AutoMigrate(&models.UserModel{}, &models.ProjectModel{}, &models.DiagramModel{}, &models.TargetModel{}, &models.DeploymentModel{})
	if err != nil {
		log.Error("Error running migrations", slog.String("error", err.Error()))
		return nil
	}

	return db
}

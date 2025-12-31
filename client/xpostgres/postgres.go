package xpostgres

import (
	"github.com/joyant/koda/client/xgorm"
	"github.com/joyant/koda/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Build creates a new gorm.DB instance
func (c *Config) Build() *gorm.DB {
	dsn := c.DSN()

	gormConfig := &gorm.Config{}

	logLevel := logger.Silent
	if c.LogMode {
		logLevel = logger.Info
	}
	gormConfig.Logger = xgorm.NewLogger(logLevel, c.SlowThreshold)

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		log.Panic("failed to connect database", log.FieldMod("postgres"), log.FieldErr(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Panic("failed to get sql db", log.FieldMod("postgres"), log.FieldErr(err))
	}

	sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(c.ConnMaxLifetime)

	return db
}

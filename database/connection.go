package database

import (
	"fmt"
	"log"
	"sync"

	"ahsan_payverificator/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var onceDb sync.Once
var instance *gorm.DB

func GetInstance() *gorm.DB {
	onceDb.Do(func() {
		databaseConfig := config.DatabaseNew().(*config.DatabaseConfig)
		dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s",
			databaseConfig.Psql.DbHost,
			databaseConfig.Psql.DbPort,
			databaseConfig.Psql.DbUsername,
			databaseConfig.Psql.DbName,
			databaseConfig.Psql.DbPassword)

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Fatalf("Could not connect to database :%v", err)
		}
		instance = db
	})
	return instance
}

package database

import (
	MootaPoolModels "ahsan_payverificator/moota_pools/models"
	TransactionPoolModels "ahsan_payverificator/transaction_pools/models"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func GetMigrations(db *gorm.DB) *gormigrate.Gormigrate {
	return gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "20220221182700",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&MootaPoolModels.MootaPools{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("MootaPools")
			},
		},
		{
			ID: "20220221182701",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&TransactionPoolModels.TransactionPools{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("TransactionPools")
			},
		},
	})
}

package database

import (
	"ahsan_payverificator/models"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func GetMigrations(db *gorm.DB) *gormigrate.Gormigrate {
	return gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "20220221182700",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.MootaPools{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("MootaPools")
			},
		},
		{
			ID: "20220221182701",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.TransactionPools{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("TransactionPools")
			},
		},
		{
			ID: "20220221182702",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.AhsanWalletTransactions{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("AhsanWalletTransactions")
			},
		},
		{
			ID: "20220221182703",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.AhsanWallets{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("AhsanWallets")
			},
		},
		{
			ID: "20220221182704",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.TransactionPools{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("TransactionPools")
			},
		},
		{
			ID: "20220318172000",
			Migrate: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&models.AhsanWallets{})
			},
			Rollback: func(tx *gorm.DB) error {
				return tx.Migrator().DropTable("AhsanWallets")
			},
		},
	})
}

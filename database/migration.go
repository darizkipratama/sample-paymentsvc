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
		{
			ID: "20220322112001",
			Migrate: func(tx *gorm.DB) error {
				if errDrop := tx.Exec("DROP INDEX idx_ahsan_wallets_customer_id").Error; errDrop != nil {
					return errDrop
				}
				if err := tx.Exec("CREATE UNIQUE INDEX idx_ahsan_wallets_customer_id ON ahsan_wallets(customer_id)").Error; err != nil {
					return err
				}
				return nil
			},
			Rollback: func(tx *gorm.DB) error {
				if err := tx.Exec("DROP INDEX idx_unique_customerId_ahsanwallets").Error; err != nil {
					return err
				}
				return nil
			},
		},
		{
			ID: "20230817112001",
			Migrate: func(tx *gorm.DB) error {
				if errDrop := tx.Exec("DROP INDEX idx_ahsan_wallets_customer_id").Error; errDrop != nil {
					return errDrop
				}
				if err := tx.Exec("CREATE UNIQUE INDEX idx_ahsan_wallets_customer_id ON ahsan_wallets(customer_id)").Error; err != nil {
					return err
				}
				return nil
			},
			Rollback: func(tx *gorm.DB) error {
				if err := tx.Exec("DROP INDEX idx_unique_customerId_ahsanwallets").Error; err != nil {
					return err
				}
				return nil
			},
		},
	})
}

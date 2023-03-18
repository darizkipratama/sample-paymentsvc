package models

import (
	"ahsan_payverificator/common/models"

	uuid "github.com/satori/go.uuid"
)

type AhsanWallets struct {
	models.Base
	CustomerId              uuid.UUID `gorm:"index"`
	Balance                 string
	AhsanWalletTransactions []AhsanWalletTransactions `gorm:"foreignKey:AhsanWalletID"`
}

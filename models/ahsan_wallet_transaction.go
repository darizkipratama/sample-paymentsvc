package models

import (
	"ahsan_payverificator/common/models"
	"time"

	uuid "github.com/satori/go.uuid"
)

type AhsanWalletTransactions struct {
	models.Base
	TransactionDate time.Time `gorm:"index"`
	TransactionType string
	TransactionDesc string
	Amount          uint
	AhsanWalletID   uuid.UUID
}

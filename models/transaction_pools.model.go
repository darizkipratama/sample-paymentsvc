package models

import (
	"ahsan_payverificator/common/models"
	"time"

	uuid "github.com/satori/go.uuid"
)

type TransactionPools struct {
	models.Base
	AhsanId             uuid.UUID `gorm:"index"`
	CustomerId          uuid.UUID
	Price               int
	TransactionTyps     string
	TransactionDate     time.Time
	ExpiredDate         time.Time
	CheckingDate        time.Time
	TransactionStatus   string `gorm:"index"`
	AhsanTransactionRef string
}

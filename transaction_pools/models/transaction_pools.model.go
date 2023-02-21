package models

import (
	"ahsan_payverificator/common/models"
	"time"

	uuid "github.com/satori/go.uuid"
)

type TransactionPools struct {
	models.Base
	AhsanId         uuid.UUID
	CustomerId      uuid.UUID
	Price           uint
	TransactionDate time.Time
	CheckingDate    time.Time
}

package dto

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type NewAhsanWallet struct {
	CustomerId uuid.UUID `json:"customer_id" validate:"required"`
}

type AhsanWalletDto struct {
	ID         uuid.UUID
	CustomerId uuid.UUID
	Balance    int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}

package dto

import uuid "github.com/satori/go.uuid"

type NewAhsanWallet struct {
	CustomerId uuid.UUID `json:"customer_id" validate:"required"`
}

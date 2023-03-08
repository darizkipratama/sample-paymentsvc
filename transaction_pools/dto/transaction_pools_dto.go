package dto

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type NewPaymentRequest struct {
	Id            uuid.UUID
	CustomerId    uuid.UUID
	Price         uint
	Status        string
	PaymentMethod string
	RequestDate   time.Time
	ExpireDate    time.Time
}

type NewTopupRequest struct {
	CustomerId uuid.UUID `json:"customer_id"`
	Price      uint      `json:"price"`
	ExpiredAt  time.Time `json:"expired_at"`
}

type NewTransactionRequest struct {
	Id         uuid.UUID `json:"id"`
	CustomerId uuid.UUID `json:"customer_id"`
	Price      uint      `json:"price"`
}

type PaymentUpdateDto struct {
	Id            uuid.UUID
	PaymentStatus bool
}

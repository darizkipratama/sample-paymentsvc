package dto

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type NewPaymentRequest struct {
	Id            uuid.UUID
	CustomerId    uuid.UUID
	Price         int
	Status        string
	PaymentMethod string
	RequestDate   time.Time
	ExpireDate    time.Time
}

type NewTopupRequest struct {
	Id         uuid.UUID `json:"id"`
	CustomerId uuid.UUID `json:"customer_id"`
	Price      int       `json:"price"`
	ExpiredAt  time.Time `json:"expired_at"`
}

type NewTransactionRequest struct {
	Id         uuid.UUID `json:"id"`
	CustomerId uuid.UUID `json:"customer_id"`
	Price      int       `json:"price"`
	AhsanRef   string    `json:"tracking_no"`
}

type NewCancelRequest struct {
	Id          uuid.UUID `json:"id"`
	CustomerId  uuid.UUID `json:"customer_id"`
	Price       int       `json:"price"`
	AhsanRef    string    `json:"tracking_no"`
	RequestDate time.Time
}

type PaymentUpdateDto struct {
	Id            uuid.UUID
	PaymentStatus bool
}

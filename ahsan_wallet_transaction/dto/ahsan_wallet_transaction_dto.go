package dto

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type QueryAhsanWalletTransDto struct {
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	AhsanWalletId uuid.UUID `json:"ahsan_wallet_id"`
}

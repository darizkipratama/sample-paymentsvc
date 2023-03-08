package dto

import (
	"ahsan_payverificator/common"

	uuid "github.com/satori/go.uuid"
)

type QueryAhsanWalletTransDto struct {
	StartTime     common.CustomTime `json:"start_time"`
	EndTime       common.CustomTime `json:"end_time"`
	AhsanWalletId uuid.UUID         `json:"ahsan_wallet_id"`
}

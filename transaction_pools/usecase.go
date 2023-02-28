package transactionpools

import (
	"ahsan_payverificator/models"
	"ahsan_payverificator/transaction_pools/dto"
)

type Usecase interface {
	ProcessNewPaymentRequestFromAhsan(Message string) error
	// GetRequestValidated(AmountValidated uint) error
	StoreTopUpRequest(Topup dto.NewTopupRequest) (NewData models.TransactionPools)
}

package usecase

import (
	"ahsan_payverificator/models"
	transactionpools "ahsan_payverificator/transaction_pools"
	"ahsan_payverificator/transaction_pools/dto"
	"encoding/json"
	"fmt"
	"time"
)

type transactionPoolUsecase struct {
	dbTransactionPoolRepo transactionpools.Repository
}

func NewDbTransactionPoolUsecase(tp transactionpools.Repository) transactionpools.Usecase {
	return &transactionPoolUsecase{
		dbTransactionPoolRepo: tp,
	}
}

func (t *transactionPoolUsecase) ProcessNewPaymentRequestFromAhsan(Message string) error {
	var requestObj dto.NewPaymentRequest

	errDecode := json.Unmarshal([]byte(Message), &requestObj)

	if errDecode != nil {
		fmt.Errorf(errDecode.Error())
	}

	var transactionPools models.TransactionPools

	transactionPools.AhsanId = requestObj.Id
	transactionPools.CustomerId = requestObj.CustomerId
	transactionPools.Price = requestObj.Price
	transactionPools.TransactionDate = requestObj.RequestDate

	_, err := t.dbTransactionPoolRepo.Store(transactionPools)

	if err != nil {
		return err
	}

	return nil
}

func (t *transactionPoolUsecase) StoreTopUpRequest(Topup dto.NewTopupRequest) (NewData models.TransactionPools) {
	var data = models.TransactionPools{}

	data.Price = Topup.Price
	data.TransactionDate = time.Now()
	data.ExpiredDate = time.Now().Add(24 * time.Hour)
	data.CustomerId = Topup.CustomerId
	data.TransactionTyps = "top-up-wallet"

	NewData, err := t.dbTransactionPoolRepo.Store(data)

	if err != nil {
		fmt.Errorf(err.Error())
	}

	return NewData
}

package businesslayer

import (
	"ahsan_payverificator/database"
	"ahsan_payverificator/models"
	"encoding/json"
	"log"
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
}

func processNewPaymentRequest(jsonMessage string) {
	var requestObj NewPaymentRequest

	errDecode := json.Unmarshal([]byte(jsonMessage), &requestObj)

	if errDecode != nil {
		log.Fatal(errDecode.Error())
	}

	var transactionPools models.TransactionPools

	transactionPools.AhsanId = requestObj.Id
	transactionPools.CustomerId = requestObj.CustomerId
	transactionPools.Price = requestObj.Price
	transactionPools.TransactionDate = requestObj.RequestDate

	db := database.GetInstance()
	db.Create(&transactionPools)

}

func ValidateTransferRequest(TransferReq string) {

}

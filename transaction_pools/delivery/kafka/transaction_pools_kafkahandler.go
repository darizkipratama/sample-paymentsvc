package kafka

import (
	"ahsan_payverificator/common"
	"ahsan_payverificator/config"
	"ahsan_payverificator/database"
	"ahsan_payverificator/middlewares"
	"ahsan_payverificator/models"
	"ahsan_payverificator/transaction_pools/dto"
	"encoding/json"
	"fmt"
	"log"

	"os"
	"time"

	"github.com/lovoo/goka"
	"github.com/lovoo/goka/codec"
	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

func ProcessTransactionIntoTransactionPools(ctx goka.Context, msg interface{}) {
	var dtoTransaction dto.NewTransactionRequest
	var findWallet models.AhsanWallets
	var intBalance int

	con := database.GetInstance()
	if val := ctx.Value(); val != nil {
		log.Print("Starting Consuming")
	}
	err := json.Unmarshal([]byte(msg.(string)), &dtoTransaction)
	if err != nil {
		log.Print(err.Error())
	}
	newTransactionPools := models.TransactionPools{
		CustomerId:        dtoTransaction.CustomerId,
		Price:             dtoTransaction.Price,
		AhsanId:           dtoTransaction.Id,
		TransactionTyps:   "pay-by-wallet",
		TransactionDate:   time.Now(),
		TransactionStatus: "unchecked",
		AhsanTrackingNo:   dtoTransaction.AhsanRef,
	}
	con.Create(&newTransactionPools)
	con.First(&findWallet, "customer_id=?", dtoTransaction.CustomerId)
	if findWallet.Balance == "" {
		intBalance = 0
	}
	intBalance, _ = common.DecryBalance(findWallet.Balance)
	err = internalProcessLedger(con, 2, dtoTransaction.Price, findWallet.ID, newTransactionPools.ID, intBalance, dtoTransaction.AhsanRef)
	if err != nil {
		log.Print(err.Error())
	}
	middlewares.PutPaymentStatusFrWallet(dtoTransaction.Id)

}

func ProcessTopupIntoTransactionPools(ctx goka.Context, msg interface{}) {
	var dtoTopup dto.NewTopupRequest
	con := database.GetInstance()
	if val := ctx.Value(); val != nil {
		log.Print("Starting Consuming")
	}
	err := json.Unmarshal([]byte(msg.(string)), &dtoTopup)
	if err != nil {
		log.Print(err.Error())
	}
	con.Create(&models.TransactionPools{
		AhsanId:           dtoTopup.Id,
		CustomerId:        dtoTopup.CustomerId,
		Price:             dtoTopup.Price,
		ExpiredDate:       dtoTopup.ExpiredAt,
		TransactionTyps:   "top-up-wallet",
		TransactionDate:   time.Now(),
		TransactionStatus: "unchecked",
	})
}

func ProcessCancelIntoTransactionPools(ctx goka.Context, msg interface{}) {
	var dtoCancelation dto.NewCancelRequest
	var existingCancelTransaction models.TransactionPools
	var existingPaymentTransaction models.TransactionPools
	var findWallet models.AhsanWallets

	con := database.GetInstance()
	if val := ctx.Value(); val != nil {
		log.Print("Starting Consuming")
	}
	err := json.Unmarshal([]byte(msg.(string)), &dtoCancelation)
	if err != nil {
		log.Print(err.Error())
	}
	//01 Cancelation cannot be processed twice
	res := con.Where("ahsan_id=? AND customer_id=? AND transaction_typs=?", dtoCancelation.Id, dtoCancelation.CustomerId, "cancel-payment").First(&existingCancelTransaction)
	//02 Cancelation MUST have payment based on TRANSACTION_ID parameter
	res_payment := con.Where("ahsan_id=? AND customer_id=? AND transaction_typs=?", dtoCancelation.Id, dtoCancelation.CustomerId, "pay-by-wallet").First(&existingPaymentTransaction)

	if res.RowsAffected < 1 && res_payment.RowsAffected == 1 {
		newTransactionPools := models.TransactionPools{
			CustomerId:        dtoCancelation.CustomerId,
			Price:             dtoCancelation.Price,
			AhsanId:           dtoCancelation.Id,
			TransactionTyps:   "cancel-payment",
			TransactionDate:   time.Now(),
			TransactionStatus: "unchecked",
			AhsanTrackingNo:   dtoCancelation.AhsanRef,
		}
		con.Create(&newTransactionPools)
		con.First(&findWallet, "customer_id=?", dtoCancelation.CustomerId)
		intBalance, _ := common.DecryBalance(findWallet.Balance)
		err = internalProcessLedger(con, 3, dtoCancelation.Price, findWallet.ID, newTransactionPools.ID, intBalance, dtoCancelation.AhsanRef)
		if err != nil {
			log.Print(err.Error())
		}

	} else {
		log.Printf("Duplicate Cancelation Process For TransactionId : %s", dtoCancelation.Id)
	}
}

func ProcessPendingTransactionPools(ctx goka.Context, msg interface{}) {
	var dtoObj []models.MootaPools
	con := database.GetInstance()
	if val := ctx.Value(); val != nil {
		log.Print("Starting Consuming")
	}
	err := json.Unmarshal([]byte(msg.(string)), &dtoObj)
	if err != nil {
		log.Print(err.Error())
	}
	for _, data := range dtoObj {
		var tempData models.TransactionPools
		var findWallet models.AhsanWallets
		var intBalance int
		amountMutation := data.Amount
		test := con.Where("expired_date >= ? and price = ? and transaction_status !=?", time.Now(), amountMutation, "done").Find(&tempData)
		if test != nil {
			fmt.Print(test)
		}
		if tempData.ID != uuid.Nil {
			payType := tempData.TransactionTyps
			//con.FirstOrCreate(&findWallet, "customer_id=?", tempData.CustomerId)
			result := con.Where(models.AhsanWallets{CustomerId: tempData.CustomerId}).
				Attrs(models.AhsanWallets{CustomerId: tempData.CustomerId}).
				FirstOrCreate(&findWallet)
			log.Printf("Created/Found Data: {}", result.Name())
			if payType == "top-up-wallet" {
				if findWallet.Balance == "" {
					intBalance = 0
				}
				intBalance, _ = common.DecryBalance(findWallet.Balance)
				err := internalProcessLedger(con, 1, amountMutation, findWallet.ID, tempData.ID, intBalance, "")
				if err != nil {
					log.Print(err.Error())
				}
				middlewares.UpdateTopupStatus(tempData.AhsanId, "success")
			}
		}
	}
}

func runEmitterForUpdateTransactionStatus(TransactionId uuid.UUID, Status bool) error {
	var dto = dto.PaymentUpdateDto{
		Id:            TransactionId,
		PaymentStatus: Status,
	}
	configEmitter := config.KafkaNew().(*config.KafkaConfig)
	var updatePaymentOutbox = goka.Stream(os.Getenv("UPDATEPAYMENTOUTBOX"))

	emiter, err := goka.NewEmitter(configEmitter.KafkaBrokers, updatePaymentOutbox, new(codec.String))
	if err != nil {
		log.Printf("error creating emitter: %v", err)
	}

	defer emiter.Finish()

	key := time.Now().GoString()

	val, errMarshal := json.Marshal(dto)
	if errMarshal != nil {
		log.Printf("error marshalling value %v", errMarshal.Error())
	}
	err = emiter.EmitSync(key, string(val))
	if err != nil {
		return err
	}
	return nil

}

func internalProcessLedger(conn *gorm.DB, typeTransaction int,
	amount int, ahsanWalletId uuid.UUID, transactionPoolId uuid.UUID, ahsanWalletBalance int, ahsanRef string) error {
	var (
		transType string
		transDesc string
	)

	if typeTransaction == 1 {
		transType = "Dr"
		transDesc = "Topup Coin"
	} else if typeTransaction == 2 {
		transType = "Cr"
		transDesc = "Pembayaran " + ahsanRef + " Dengan Coin"
	} else if typeTransaction == 3 {
		transType = "Dr"
		transDesc = "Transaksi " + ahsanRef + " Yang Dibatalkan"
	}

	conn.Transaction(func(tx *gorm.DB) error {

		if err1 := tx.Create(&models.AhsanWalletTransactions{
			TransactionDate: time.Now(),
			TransactionType: transType,
			TransactionDesc: transDesc,
			Amount:          amount,
			AhsanWalletID:   ahsanWalletId,
		}).Error; err1 != nil {
			return err1
		}

		if transType == "Dr" {
			ahsanWalletBalance = ahsanWalletBalance + amount
		} else {
			ahsanWalletBalance = ahsanWalletBalance - amount
		}

		encBalance, _ := common.EncryBalance(ahsanWalletBalance)

		if err2 := tx.Model(&models.AhsanWallets{}).Where("id=?", ahsanWalletId).Update("balance", encBalance).Error; err2 != nil {
			return err2
		}

		if err3 := tx.Model(&models.TransactionPools{}).Where("id=?", transactionPoolId).Updates(map[string]interface{}{
			"checking_date":      time.Now(),
			"transaction_status": "done",
		}).Error; err3 != nil {
			return err3
		}

		return nil
	})

	return nil
}

package transactionpools

import "ahsan_payverificator/models"

type Repository interface {
	Store(NewData models.TransactionPools) (Data models.TransactionPools, err error)
	FindByAmount(Amount int) (Data models.TransactionPools)
}

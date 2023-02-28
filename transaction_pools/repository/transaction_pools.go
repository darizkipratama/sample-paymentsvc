package repository

import (
	"ahsan_payverificator/models"
	transactionpools "ahsan_payverificator/transaction_pools"

	"gorm.io/gorm"
)

type dbTransactionPoolRepository struct {
	Conn *gorm.DB
}

func NewDbTransactionPoolRepository(Db *gorm.DB) transactionpools.Repository {
	return &dbTransactionPoolRepository{Db}
}

func (t *dbTransactionPoolRepository) Store(NewData models.TransactionPools) (Data models.TransactionPools, err error) {
	result := t.Conn.Create(&NewData)

	if result.Error != nil {
		return Data, result.Error
	}

	return NewData, result.Error
}

func (t *dbTransactionPoolRepository) FindByAmount(Amount uint) (Data models.TransactionPools) {
	var entity = models.TransactionPools{}
	t.Conn.Where(&models.TransactionPools{Price: Amount}).First(&entity)

	return entity
}

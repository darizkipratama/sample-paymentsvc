package repository

import (
	ahsanWalletTransaction "ahsan_payverificator/ahsan_wallet_transaction"
	"ahsan_payverificator/models"
	"time"

	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type dbAhsanWalletTransactionRepository struct {
	Conn gorm.DB
}

func NewDbAhsanWalletTransactionRepository(Db *gorm.DB) ahsanWalletTransaction.Repository {
	return &dbAhsanWalletTransactionRepository{Conn: *Db}
}
func (w *dbAhsanWalletTransactionRepository) Fetch(ahsanWalletId uuid.UUID, startTime time.Time, endStart time.Time, offset int, limit int, sort bool) (res []*models.AhsanWalletTransactions, err error) {
	var (
		data     []*models.AhsanWalletTransactions
		errFetch error
		sortDate = "transaction_date asc"
	)
	if sort {
		sortDate = "transaction_date desc"
	}
	errFetch = w.Conn.Where("TO_CHAR(transaction_date,'YYYY-MM-DD HH24:MI:SS') >= ? AND TO_CHAR(transaction_date,'YYYY-MM-DD HH24:MI:SS') <= ? AND ahsan_wallet_id = ?", startTime.String(), endStart.String(), ahsanWalletId).Offset(offset).Limit(limit).Order(sortDate).Find(&data).Error
	return data, errFetch
}

func (w *dbAhsanWalletTransactionRepository) GetTotalExpense(AhsanWalletId uuid.UUID) (balance uint, err error) {
	var (
		totalExpense  uint
		errGetBalance error
	)

	errGetBalance = w.Conn.Model(&models.AhsanWalletTransactions{}).
		Where("ahsan_wallet_id=? AND transaction_type='Cr'", AhsanWalletId).
		Select("sum(amount) as total_expense").
		Group("transaction_type").
		Group("ahsan_wallet_id").
		Find(&totalExpense).Error
	return totalExpense, errGetBalance
}

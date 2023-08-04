package usecase

import (
	ahsanwallettransaction "ahsan_payverificator/ahsan_wallet_transaction"
	"ahsan_payverificator/models"
	"time"

	uuid "github.com/satori/go.uuid"
)

type ahsanWalletTransactionUsecase struct {
	dbAhsanWalletTransactionRepo ahsanwallettransaction.Repository
}

func NewAhsanWalletTransactionUsecase(wt ahsanwallettransaction.Repository) ahsanwallettransaction.Usecase {
	return &ahsanWalletTransactionUsecase{
		dbAhsanWalletTransactionRepo: wt,
	}
}

func (wtu *ahsanWalletTransactionUsecase) Fetch(ahsanWalletId uuid.UUID, startTime time.Time, endStart time.Time, offset int, limit int, sort bool) (res []*models.AhsanWalletTransactions, err error) {
	return wtu.dbAhsanWalletTransactionRepo.Fetch(ahsanWalletId, startTime, endStart, offset, limit, sort)
}

func (wtu *ahsanWalletTransactionUsecase) GetTotalExpense(ahsanwalletId uuid.UUID) (balance uint, err error) {
	return wtu.dbAhsanWalletTransactionRepo.GetTotalExpense(ahsanwalletId)
}

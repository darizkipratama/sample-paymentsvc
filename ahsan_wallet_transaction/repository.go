package ahsanwallettransaction

import (
	"ahsan_payverificator/models"
	"time"

	uuid "github.com/satori/go.uuid"
)

type Repository interface {
	Fetch(ahsanWalletId uuid.UUID, startTime time.Time, endStart time.Time, offset int, limit int, sort bool) (res []*models.AhsanWalletTransactions, err error)
	GetTotalExpense(AhsanWalletId uuid.UUID) (balance uint, err error)
}

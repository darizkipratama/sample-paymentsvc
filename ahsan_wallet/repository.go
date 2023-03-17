package ahsanwallet

import (
	"ahsan_payverificator/models"

	uuid "github.com/satori/go.uuid"
)

type Repository interface {
	Fetch(search string, offset int, limit int) (res []*models.AhsanWallets, err error)
	CreateNew(CustomerId uuid.UUID) (res models.AhsanWallets, err error)
	IsExists(CustomerId uuid.UUID) (res models.AhsanWallets, err error)
	GetWalletBalance(AhsanWalletId uuid.UUID) (lastBalance int, err error)
	PayWithWallet(AhsanWalletId uuid.UUID, Amount int) (res models.AhsanWallets, err error)
}

package ahsanwallet

import (
	"ahsan_payverificator/models"

	uuid "github.com/satori/go.uuid"
)

type Usecase interface {
	Fetch(search string, offset int, limit int) (res []*models.AhsanWallets, err error)
	CreateWallet(CustomerId uuid.UUID) (res models.AhsanWallets, err error)
	IsWalletExisted(CustomerId uuid.UUID) (res models.AhsanWallets, err error)
	CheckWalletBalance(WalletId uuid.UUID, CustomerId uuid.UUID) (balance uint, err error)
	PayWithWallet(CustomerId uuid.UUID, amount uint) (res models.AhsanWallets, err error)
}

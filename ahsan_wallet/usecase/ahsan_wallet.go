package usecase

import (
	ahsanwallet "ahsan_payverificator/ahsan_wallet"
	"ahsan_payverificator/models"

	uuid "github.com/satori/go.uuid"
)

type ahsanWalletUsecase struct {
	dbAhsanWalletRepo ahsanwallet.Repository
}

func NewAhsanWalletUsecase(ar ahsanwallet.Repository) ahsanwallet.Usecase {
	return &ahsanWalletUsecase{
		dbAhsanWalletRepo: ar,
	}
}

func (a *ahsanWalletUsecase) Fetch(search string, offset int, limit int) (res []*models.AhsanWallets, err error) {
	return a.dbAhsanWalletRepo.Fetch(search, offset, limit)
}

func (a *ahsanWalletUsecase) CreateWallet(CustomerId uuid.UUID) (res models.AhsanWallets, err error) {
	return a.dbAhsanWalletRepo.CreateNew(CustomerId)
}

func (a *ahsanWalletUsecase) IsWalletExisted(CustomerId uuid.UUID) (res models.AhsanWallets, err error) {
	return a.dbAhsanWalletRepo.IsExists(CustomerId)
}

func (a *ahsanWalletUsecase) CheckWalletBalance(WalletId uuid.UUID, CustomerId uuid.UUID) (balance int, err error) {
	return a.dbAhsanWalletRepo.GetWalletBalance(WalletId)
}

func (a *ahsanWalletUsecase) PayWithWallet(CustomerId uuid.UUID, amount int) (res models.AhsanWallets, err error) {
	findWallet, _ := a.IsWalletExisted(CustomerId)
	return a.dbAhsanWalletRepo.PayWithWallet(findWallet.ID, amount)
}

func (a *ahsanWalletUsecase) IsWalletExistedOrCreate(CustomerId uuid.UUID) (res models.AhsanWallets, err error) {
	findWallet, _ := a.IsWalletExisted(CustomerId)
	if findWallet.ID == uuid.Nil {
		newWallet, _ := a.CreateWallet(CustomerId)
		return newWallet, nil
	} else {
		return findWallet, nil
	}
}

package repository

import (
	ahsanwallets "ahsan_payverificator/ahsan_wallet"
	"ahsan_payverificator/common"
	"ahsan_payverificator/models"
	"time"

	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

type dbAhsanWalletRepository struct {
	Conn *gorm.DB
}

func NewDbAhsanWalletRepository(Db *gorm.DB) ahsanwallets.Repository {
	return &dbAhsanWalletRepository{Db}
}

func (a *dbAhsanWalletRepository) Fetch(search string, offset int, limit int) (res []*models.AhsanWallets, err error) {
	var (
		data     []*models.AhsanWallets
		errFetch error = nil
	)
	if len(search) > 0 {
		errFetch = a.Conn.Offset(offset).Limit(limit).Where("customer_id=?", search).Find(&data).Error
	} else {
		errFetch = a.Conn.Offset(offset).Limit(limit).Find(&data).Error
	}
	return data, errFetch
}

func (a *dbAhsanWalletRepository) CreateNew(CustomerId uuid.UUID) (res models.AhsanWallets, err error) {
	initBalance, _ := common.EncryBalance(0)
	var data = models.AhsanWallets{
		CustomerId: CustomerId,
		Balance:    initBalance,
	}

	errCreate := a.Conn.Create(&data).Error
	return data, errCreate
}

func (a *dbAhsanWalletRepository) IsExists(CustomerId uuid.UUID) (res models.AhsanWallets, err error) {
	var (
		data       = models.AhsanWallets{}
		errIsExist error
	)

	errIsExist = a.Conn.Where("customer_id = ?", CustomerId).Find(&data).Error

	return data, errIsExist
}

func (a *dbAhsanWalletRepository) GetWalletBalance(AhsanWalletId uuid.UUID) (lastBalance int, err error) {
	var (
		ahsanWallet   = models.AhsanWallets{}
		errGetBalance error
	)

	errGetBalance = a.Conn.Where("id=?", AhsanWalletId).Select("balance").First(&ahsanWallet).Error
	lastBalance, errGetBalance = common.DecryBalance(ahsanWallet.Balance)
	return lastBalance, errGetBalance
}

func (a *dbAhsanWalletRepository) PayWithWallet(AhsanWalletId uuid.UUID, Amount int) (res models.AhsanWallets, err error) {
	var (
		ahsanWallet   = models.AhsanWallets{}
		errGetBalance error
	)

	a.Conn.Transaction(func(tx *gorm.DB) error {
		if err1 := tx.Create(&models.AhsanWalletTransactions{
			TransactionDate: time.Now(),
			TransactionType: "Cr",
			TransactionDesc: "Pembayaran Pickup Request",
			Amount:          Amount,
			AhsanWalletID:   AhsanWalletId,
		}).Error; err1 != nil {
			return err1
		}

		if err2 := tx.Model(&models.AhsanWallets{}).Where("id=?", AhsanWalletId).Update("balance", gorm.Expr("balance-?", Amount)).Error; err2 != nil {
			return err2
		}

		return nil
	})

	errGetBalance = a.Conn.First(ahsanWallet, AhsanWalletId).Error
	return ahsanWallet, errGetBalance
}

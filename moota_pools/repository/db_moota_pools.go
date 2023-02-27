package repository

import (
	"ahsan_payverificator/models"
	mootapools "ahsan_payverificator/moota_pools"
	"errors"
	"time"

	"gorm.io/gorm"
)

type dbMootaRepository struct {
	Conn *gorm.DB
}

func NewDbMootaRepository(Db *gorm.DB) mootapools.Repository {
	return &dbMootaRepository{Db}
}

func (m *dbMootaRepository) FetchByDateAndAmount(dateTx time.Time, amount uint) models.MootaPools {
	var res = models.MootaPools{}

	m.Conn.Where(map[string]interface{}{
		"MutationDate": dateTx,
		"Amount":       amount,
	}).First(&res)

	return res
}

func (m *dbMootaRepository) PostNewMutations(data []models.MootaPools) error {
	m.Conn.CreateInBatches(data, 20)
	return errors.New("error in creating batch of mutations")
}

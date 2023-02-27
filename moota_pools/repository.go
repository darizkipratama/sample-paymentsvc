package mootapools

import (
	"ahsan_payverificator/models"
	"time"
)

type Repository interface {
	PostNewMutations(data []models.MootaPools) error
	FetchByDateAndAmount(dateTx time.Time, amount uint) models.MootaPools
}

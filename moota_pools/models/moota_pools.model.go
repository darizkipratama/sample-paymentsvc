package models

import (
	"ahsan_payverificator/common/models"
	"time"
)

type MootaPools struct {
	models.Base
	MutationDate  time.Time
	MutationId    string
	Token         string
	MutationTypes string
	Amount        uint
	Descriptions  string
}

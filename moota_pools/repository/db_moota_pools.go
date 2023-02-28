package repository

import (
	"ahsan_payverificator/config"
	"ahsan_payverificator/models"
	mootapools "ahsan_payverificator/moota_pools"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/lovoo/goka"
	"github.com/lovoo/goka/codec"
	"gorm.io/gorm"
)

var (
	inputMutation goka.Stream = "request-payment-in"
	group         goka.Group  = "ahsan-payment"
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
	result := m.Conn.CreateInBatches(data, 20)

	if result.Error != nil {
		return errors.New("error in creating batch of mutations")
	}

	errEmiter := runEmitterForEnqueuNewMutations(data)
	if errEmiter != nil {
		return errors.New("error in emiting batch of mutations")
	}

	return nil
}

func runEmitterForEnqueuNewMutations(mutations []models.MootaPools) error {
	config := config.KafkaNew().(*config.KafkaConfig)

	emiter, err := goka.NewEmitter(config.KafkaBrokers, inputMutation, new(codec.String))
	if err != nil {
		log.Fatalf("error creating emitter: %v", err)
	}

	defer emiter.Finish()

	key := time.Now().GoString()

	val, errMarshal := json.Marshal(mutations)
	if errMarshal != nil {
		fmt.Errorf("error marshalling value %w", errMarshal.Error())
	}
	err = emiter.EmitSync(key, string(val))
	if err != nil {
		return err
	}
	return nil

}

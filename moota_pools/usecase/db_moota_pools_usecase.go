package usecase

import (
	"ahsan_payverificator/models"
	mootapools "ahsan_payverificator/moota_pools"
	"ahsan_payverificator/moota_pools/dto"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
)

type mootaPoolUsecase struct {
	dbMootaPoolRepo mootapools.Repository
}

func NewDbMootaPoolUsecase(mp mootapools.Repository) mootapools.Usecase {
	return &mootaPoolUsecase{
		dbMootaPoolRepo: mp,
	}
}

func (m *mootaPoolUsecase) PostNewMutation(ctx echo.Context) error {
	dataBinds := new([]dto.NewMootaPoolRequest)
	mootaPoolmodels := []models.MootaPools{}
	if err := ctx.Bind(dataBinds); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	for _, data := range *dataBinds {
		var newModel models.MootaPools
		if data.Types != "D" {
			parseDate, _ := time.Parse("2022-02-22", data.Date)
			// parseAmount, _ := strconv.ParseUint(data.Amount, 2, 0)
			newModel.MutationDate = parseDate
			newModel.MutationId = data.MutationId
			newModel.Amount, _ = strconv.Atoi(data.Amount)
			newModel.MutationTypes = data.Types
			newModel.Token = data.Token
			newModel.Descriptions = data.Descriptions

			mootaPoolmodels = append(mootaPoolmodels, newModel)
		}
	}

	if len(mootaPoolmodels) > 0 {
		errorUsecase := m.dbMootaPoolRepo.PostNewMutations(mootaPoolmodels)

		return errorUsecase
	}

	return nil
}

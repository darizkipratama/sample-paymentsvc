package mootapools

import (
	"ahsan_payverificator/common"
	"ahsan_payverificator/database"
	"ahsan_payverificator/moota_pools/models"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type (
	MootaPoolsController struct{}
	NewMootaPoolRequest  struct {
		Date         string `json:"date" validate:"required"`
		MutationId   string `json:"mutation_id"`
		Amount       uint   `json: "amount"`
		Types        string `json:"types"`
		Token        string `json:"token"`
		Descriptions string `json:"description"`
	}
)

func (controller MootaPoolsController) Routes() []common.Route {
	return []common.Route{
		{
			Method:  echo.POST,
			Path:    "/mutation-consumer",
			Handler: controller.AddMutation,
		},
	}
}

func (controller MootaPoolsController) AddMutation(ctx echo.Context) error {
	data := new(NewMootaPoolRequest)

	if err := ctx.Bind(data); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	db := database.GetInstance()

	var NewMootaPools models.MootaPools
	NewMootaPools.MutationDate = time.Now()
	NewMootaPools.MutationId = data.MutationId
	NewMootaPools.Amount = data.Amount
	NewMootaPools.MutationTypes = data.Types
	NewMootaPools.Token = data.Token
	NewMootaPools.Descriptions = data.Descriptions

	db.Create(&NewMootaPools)

	return ctx.JSON(http.StatusOK, NewMootaPools)

}

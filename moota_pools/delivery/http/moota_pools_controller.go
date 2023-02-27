package http

import (
	"ahsan_payverificator/common"
	mootapools "ahsan_payverificator/moota_pools"
	"net/http"

	"github.com/labstack/echo/v4"
)

type (
	MootaPoolsController struct {
		MPoolUsecase mootapools.Usecase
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

func (ctr MootaPoolsController) AddMutation(ctx echo.Context) error {
	error := ctr.MPoolUsecase.PostNewMutation(ctx)

	if error != nil {
		return ctx.JSON(http.StatusInternalServerError, "Something Wrong")
	}
	return ctx.JSON(http.StatusOK, "Succesfully Consuming Records")
}

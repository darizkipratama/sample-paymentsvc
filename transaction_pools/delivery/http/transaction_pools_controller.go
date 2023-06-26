package http

import (
	"ahsan_payverificator/common"
	"ahsan_payverificator/middlewares"
	transactionpools "ahsan_payverificator/transaction_pools"
	"ahsan_payverificator/transaction_pools/dto"
	"net/http"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
)

type TransactionPoolsController struct {
	TPoolsUsecase transactionpools.Usecase
}

func (controller TransactionPoolsController) Routes() []common.Route {
	return []common.Route{
		{
			Method:     echo.POST,
			Path:       "/topup-wallet",
			Handler:    controller.TopUpWallet,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessBearer()},
		},
	}
}

func (ctr TransactionPoolsController) TopUpWallet(ctx echo.Context) error {
	var dtoTopup = dto.NewTopupRequest{}
	if err := ctx.Bind(&dtoTopup); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err)
	}

	Data := ctr.TPoolsUsecase.StoreTopUpRequest(dtoTopup)

	if Data.ID != uuid.Nil {
		return ctx.JSON(http.StatusOK, Data)
	}

	return ctx.JSON(http.StatusOK, Data)
}

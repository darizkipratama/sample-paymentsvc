package http

import (
	ahsanWalletTransUsecase "ahsan_payverificator/ahsan_wallet_transaction"
	"ahsan_payverificator/ahsan_wallet_transaction/dto"
	"ahsan_payverificator/common"
	"ahsan_payverificator/middlewares"

	"net/http"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
)

type AhsanWalletTransactionController struct {
	AhsanWalletTransUsecase ahsanWalletTransUsecase.Usecase
}

func (ctr AhsanWalletTransactionController) Routes() []common.Route {
	return []common.Route{
		{
			Method:     echo.POST,
			Path:       "/wallet-trx",
			Handler:    ctr.Fetch,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessBearer()},
		},
		{
			Method:     echo.GET,
			Path:       "/get-expense",
			Handler:    ctr.GetExpense,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessBearer()},
		},
	}
}

func (ctr AhsanWalletTransactionController) Fetch(ctx echo.Context) error {
	var offset, limit, _ = common.MappingQuery(ctx)
	common.MappingAhsanContext(ctx)
	var queryDto = new(dto.QueryAhsanWalletTransDto)
	if err := ctx.Bind(queryDto); err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}

	data, errFetch := ctr.AhsanWalletTransUsecase.Fetch(queryDto.AhsanWalletId, queryDto.StartTime.Time, queryDto.EndTime.Time, offset, limit)
	if errFetch != nil {
		return ctx.JSON(http.StatusInternalServerError, errFetch)
	}
	return ctx.JSON(http.StatusOK, data)
}

func (ctr AhsanWalletTransactionController) GetExpense(ctx echo.Context) error {
	var ahsanWalletId = uuid.FromStringOrNil(ctx.QueryParam("ahsan_wallet_id"))

	if ahsanWalletId == uuid.Nil {
		return ctx.JSON(http.StatusBadRequest, "null ahsan_wallet_id")
	}

	data, errGetBalance := ctr.AhsanWalletTransUsecase.GetTotalExpense(ahsanWalletId)
	if errGetBalance != nil {
		return ctx.JSON(http.StatusInternalServerError, errGetBalance)
	}
	return ctx.JSON(http.StatusOK, data)
}

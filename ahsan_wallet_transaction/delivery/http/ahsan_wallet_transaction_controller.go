package http

import (
	ahsanWalletUsecase "ahsan_payverificator/ahsan_wallet"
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
	AhsanWalletUsecase      ahsanWalletUsecase.Usecase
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
			Method:     echo.POST,
			Path:       "/admin/wallet-trx",
			Handler:    ctr.Fetch,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessAdminBearer()},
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
	var offset, limit, _, sort = common.MappingQuery(ctx)
	custId := ctx.Request().Header.Get("CustId")
	var queryDto = new(dto.QueryAhsanWalletTransDto)
	if err := ctx.Bind(queryDto); err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}
	ahsanwallet, errFetch := ctr.AhsanWalletUsecase.IsWalletExisted(uuid.FromStringOrNil(custId))
	if errFetch != nil {
		return ctx.JSON(http.StatusInternalServerError, errFetch)
	}
	queryDto.AhsanWalletId = ahsanwallet.ID
	data, errFetch := ctr.AhsanWalletTransUsecase.Fetch(queryDto.AhsanWalletId, queryDto.StartTime.Time, queryDto.EndTime.Time, offset, limit, sort)
	if errFetch != nil {
		return ctx.JSON(http.StatusInternalServerError, errFetch)
	}
	return ctx.JSON(http.StatusOK, data)
}

func (ctr AhsanWalletTransactionController) GetExpense(ctx echo.Context) error {
	custId := ctx.Request().Header.Get("CustId")
	ahsanwallet, errFetch := ctr.AhsanWalletUsecase.IsWalletExistedOrCreate(uuid.FromStringOrNil(custId))
	if errFetch != nil {
		return ctx.JSON(http.StatusInternalServerError, errFetch)
	}

	if ahsanwallet.ID == uuid.Nil {
		return ctx.JSON(http.StatusBadRequest, "null ahsan_wallet_id")
	}

	data, errGetBalance := ctr.AhsanWalletTransUsecase.GetTotalExpense(ahsanwallet.ID)
	if errGetBalance != nil {
		return ctx.JSON(http.StatusInternalServerError, errGetBalance)
	}
	return ctx.JSON(http.StatusOK, data)
}

func (ctr AhsanWalletTransactionController) FetchByAdmin(ctx echo.Context) error {
	var offset, limit, _, sort = common.MappingQuery(ctx)
	var queryDto = new(dto.QueryAhsanWalletTransDto)
	if err := ctx.Bind(queryDto); err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}
	data, errFetch := ctr.AhsanWalletTransUsecase.Fetch(queryDto.AhsanWalletId, queryDto.StartTime.Time, queryDto.EndTime.Time, offset, limit, sort)
	if errFetch != nil {
		return ctx.JSON(http.StatusInternalServerError, errFetch)
	}
	return ctx.JSON(http.StatusOK, data)
}

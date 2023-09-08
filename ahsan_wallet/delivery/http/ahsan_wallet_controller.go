package http

import (
	ahsanwallet "ahsan_payverificator/ahsan_wallet"
	"ahsan_payverificator/ahsan_wallet/dto"
	"ahsan_payverificator/common"
	"ahsan_payverificator/middlewares"
	"net/http"

	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
)

type AhsanWalletController struct {
	AhsanWalletUsecase ahsanwallet.Usecase
}

func (ctr AhsanWalletController) Routes() []common.Route {
	return []common.Route{
		{
			Method:     echo.POST,
			Path:       "/wallet/create",
			Handler:    ctr.Create,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessBearer()},
		},
		{
			Method:     echo.GET,
			Path:       "/wallet",
			Handler:    ctr.Fetch,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessAdminBearer()},
		},
		{
			Method:     echo.GET,
			Path:       "/wallet-customer",
			Handler:    ctr.GetWallet,
			Middleware: []echo.MiddlewareFunc{middlewares.ProcessBearer()},
		},
	}
}

func (ctr AhsanWalletController) Create(ctx echo.Context) error {
	var dto = new(dto.NewAhsanWallet)
	if err := ctx.Bind(dto); err != nil {
		return ctx.JSON(http.StatusBadRequest, "Request Not Supported")
	}

	data, err := ctr.AhsanWalletUsecase.CreateWallet(dto.CustomerId)

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, err)
	}
	return ctx.JSON(http.StatusOK, data)
}

func (ctr AhsanWalletController) Fetch(ctx echo.Context) error {
	var offset, limit, search, _ = common.MappingQuery(ctx)
	var fetchDtos []dto.AhsanWalletDto

	data, err := ctr.AhsanWalletUsecase.Fetch(search, offset, limit)

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, err)
	}

	for _, val := range data {
		curBalance, _ := common.DecryBalance(val.Balance)
		fetchDto := dto.AhsanWalletDto{
			ID:         val.ID,
			CustomerId: val.CustomerId,
			Balance:    curBalance,
			CreatedAt:  val.CreatedAt,
			UpdatedAt:  val.UpdatedAt,
			DeletedAt:  *val.DeletedAt,
		}
		fetchDtos = append(fetchDtos, fetchDto)
	}

	return ctx.JSON(http.StatusOK, fetchDtos)
}

func (ctr AhsanWalletController) GetWallet(ctx echo.Context) error {
	customerId := ctx.QueryParam("customer_id")
	var fetchDto dto.AhsanWalletDto
	data, err := ctr.AhsanWalletUsecase.IsWalletExistedOrCreate(uuid.FromStringOrNil(customerId))

	fetchDto.ID = data.ID
	fetchDto.CustomerId = data.CustomerId
	fetchDto.Balance, _ = common.DecryBalance(data.Balance)
	fetchDto.CreatedAt = data.CreatedAt
	fetchDto.UpdatedAt = data.UpdatedAt

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, err)
	}
	return ctx.JSON(http.StatusOK, fetchDto)
}

func (ctr AhsanWalletController) CheckBalance(ctx echo.Context) error {
	customerId := ctx.QueryParam("customer_id")
	walletId := ctx.QueryParam("wallet_id")

	data, err := ctr.AhsanWalletUsecase.CheckWalletBalance(uuid.FromStringOrNil(walletId), uuid.FromStringOrNil(customerId))

	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, err)
	}
	return ctx.JSON(http.StatusOK, data)
}

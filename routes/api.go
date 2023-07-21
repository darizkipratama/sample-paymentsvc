package routes

import (
	ahsanwallet "ahsan_payverificator/ahsan_wallet"
	ahsanwallettransaction "ahsan_payverificator/ahsan_wallet_transaction"
	"ahsan_payverificator/common"

	AhsanWalletDelivery "ahsan_payverificator/ahsan_wallet/delivery/http"
	AhsanWalletTransDelivery "ahsan_payverificator/ahsan_wallet_transaction/delivery/http"
	mootapools "ahsan_payverificator/moota_pools"
	MootaPoolsDelivery "ahsan_payverificator/moota_pools/delivery/http"
	transactionpools "ahsan_payverificator/transaction_pools"
	TransactionPoolsDelivery "ahsan_payverificator/transaction_pools/delivery/http"

	"github.com/labstack/echo/v4"
)

func DefineApiRoute(e *echo.Echo,
	awUsecase ahsanwallet.Usecase,
	atUsecase ahsanwallettransaction.Usecase,
	mpUsecase mootapools.Usecase,
	tpUsecase transactionpools.Usecase,
) {
	controllers := []common.Controller{
		AhsanWalletDelivery.AhsanWalletController{AhsanWalletUsecase: awUsecase},
		AhsanWalletTransDelivery.AhsanWalletTransactionController{AhsanWalletTransUsecase: atUsecase, AhsanWalletUsecase: awUsecase},
		MootaPoolsDelivery.MootaPoolsController{MPoolUsecase: mpUsecase},
		TransactionPoolsDelivery.TransactionPoolsController{TPoolsUsecase: tpUsecase},
	}
	var routes []common.Route
	for _, controller := range controllers {
		routes = append(routes, controller.Routes()...)
	}
	api := e.Group("/api/v0")
	for _, route := range routes {
		switch route.Method {
		case echo.POST:
			{
				api.POST(route.Path, route.Handler, route.Middleware...)
				break
			}
		case echo.GET:
			{
				api.GET(route.Path, route.Handler, route.Middleware...)
				break
			}
		case echo.DELETE:
			{
				api.DELETE(route.Path, route.Handler, route.Middleware...)
				break
			}
		case echo.PUT:
			{
				api.PUT(route.Path, route.Handler, route.Middleware...)
				break
			}
		case echo.PATCH:
			{
				api.PATCH(route.Path, route.Handler, route.Middleware...)
				break
			}
		}
	}
}

package ahsanwallettransaction

import (
	"ahsan_payverificator/models"

	"github.com/labstack/echo"
)

type Repository interface {
	Fetch(c echo.Context, search string, offset int, limit int) (res []*models.AhsanWalletTransactions, err error)
}

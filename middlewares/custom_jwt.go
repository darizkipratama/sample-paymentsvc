package middlewares

import (
	"github.com/labstack/echo/v4"
)

// type CustomJwt struct {
// 	Name       string `json:"name"`
// 	Authorized bool   `json:"authorized"`
// }

func ProcessBearer() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			headers := req.Header
			token := headers.Get("Authorization")

			return nil
		}
	}

}

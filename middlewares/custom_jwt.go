package middlewares

import (
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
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
			err := fetchCustomerFromAhsanBe(token)
			if err != nil {
				log.Fatal("Invalid Bearer Token")
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Bearer Token")
			}
			return nil
		}
	}

}

func fetchCustomerFromAhsanBe(bearer string) error {
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatal("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{}
	req, err := http.NewRequest("GET", apiUrl+"/customer/me", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", bearer)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("Unauthorized")
	}
	return nil
}

package middlewares

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

type CustomerData struct {
	Id   string `json:id`
	Name string `json:name`
}

type JwtResponse struct {
	Code int          `json:code`
	Data CustomerData `json:data`
}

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
	var jwtData *JwtResponse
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
	data, _ := io.ReadAll(res.Body)
	json.Unmarshal(data, &jwtData)
	if res.StatusCode != 200 {
		return errors.New("Unauthorized")
	}
	return nil
}

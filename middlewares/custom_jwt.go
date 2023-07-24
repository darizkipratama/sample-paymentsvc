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

type AhsanContext struct {
	echo.Context
	CustId string
}

func (a *AhsanContext) GetCustId() string {
	return a.CustId
}

func ProcessBearer() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			headers := req.Header
			token := headers.Get("Authorization")
			err, custData := fetchCustomerFromAhsanBe(token)
			if err != nil && custData != nil {
				cc := &AhsanContext{c, custData.Data.Id}
				cc.Request().Header.Add("CustId", custData.Data.Id)
			} else {
				log.Fatal("Not Found Bearer Token")
				return echo.NewHTTPError(http.StatusUnauthorized, "Not Found Bearer Token")
			}
			if err != nil {
				log.Fatal("Invalid Bearer Token")
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Bearer Token")
			}
			return next(cc)
		}
	}
}

func fetchCustomerFromAhsanBe(bearer string) (error, *JwtResponse) {
	var jwtData *JwtResponse
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatal("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{}
	req, err := http.NewRequest("GET", apiUrl+"/customer/me", nil)
	if err != nil {
		return err, jwtData
	}
	req.Header.Set("Authorization", bearer)
	res, err := client.Do(req)
	if err != nil {
		return err, jwtData
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	json.Unmarshal(data, &jwtData)
	if res.StatusCode != 200 {
		return errors.New("Unauthorized"), jwtData
	}
	return nil, jwtData
}

package middlewares

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	uuid "github.com/satori/go.uuid"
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
			custData, err := fetchCustomerFromAhsanBe(token)
			if err != nil {
				log.Print(err)
				return echo.NewHTTPError(http.StatusUnauthorized, "Not Found Bearer Token")
			} else {
				cc := &AhsanContext{c, ""}
				if custData != nil {
					cc.Request().Header.Add("CustId", custData.Data.Id)
				}
				return next(cc)
			}
		}
	}
}

func fetchCustomerFromAhsanBe(bearer string) (*JwtResponse, error) {
	var jwtData *JwtResponse
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Print("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	req, err := http.NewRequest("GET", apiUrl+"/customer/me", nil)
	if err != nil {
		return jwtData, err
	}
	req.Header.Set("Authorization", bearer)
	res, err := client.Do(req)
	if err != nil {
		return jwtData, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	json.Unmarshal(data, &jwtData)
	if res.StatusCode != 200 {
		return jwtData, errors.New("Unauthorized")
	}
	return jwtData, nil
}

func getAdminToken() (token string) {
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Print("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	postBody := []byte(`{"username":"` + os.Getenv("AHSAN_ADMIN") + `","password":"` + os.Getenv("AHSAN_PASS") + `"}`)
	req, err := http.NewRequest("POST", apiUrl+"/login-user", bytes.NewBuffer(postBody))
	if err != nil {
		return ""
	}

	res, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	log.Print(data)
	//json.Unmarshal(data, &jwtData)
	if res.StatusCode != 200 {
		return ""
	}
	return ""
}

func PutPaymentStatusFrWallet(transactionId uuid.UUID) {
	var token = getAdminToken()
	log.Print(token)
}

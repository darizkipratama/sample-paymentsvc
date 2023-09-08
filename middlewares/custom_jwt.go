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

type AhsanAdminResponse struct {
	Id    string `json:id`
	Token string `json:token`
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

func ProcessAdminBearer() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			headers := req.Header
			token := headers.Get("Authorization")
			custData, err := fetchAdminFromAhsanBe(token)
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

func fetchAdminFromAhsanBe(bearer string) (*JwtResponse, error) {
	var jwtData *JwtResponse
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Print("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	req, err := http.NewRequest("GET", apiUrl+"/me", nil)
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
	var adminToken *AhsanAdminResponse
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
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	if err != nil {
		return ""
	}

	res, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	json.Unmarshal(data, &adminToken)
	if res.StatusCode != 200 {
		return ""
	}
	return adminToken.Token
}

func PutPaymentStatusFrWallet(transactionId uuid.UUID) {
	var token = getAdminToken()
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Print("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	req, err := http.NewRequest("PUT", apiUrl+"/admin/transaction/"+transactionId.String()+"/set-paid", nil)
	if err != nil {
		log.Printf("Error Create Request %s", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		log.Printf("Error PUT Request %s", err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	log.Print(data)
	if res.StatusCode != 200 {
		log.Printf("Error Failed To Update Transaction Id : %s", transactionId.String())
	}
}

func UpdateTopupStatus(topupId uuid.UUID, status string) {
	var token = getAdminToken()
	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Print("Error Loading Env File")
	}
	var apiUrl = os.Getenv("AHSAN_URL")
	var client = &http.Client{
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}

	req, err := http.NewRequest("POST", apiUrl+"/admin/topup/"+topupId.String()+"/update-status?status="+status, nil)
	if err != nil {
		log.Printf("Error Create Request %s", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := client.Do(req)
	if err != nil {
		log.Printf("Error PUT Request %s", err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	log.Print(data)
	if res.StatusCode != 200 {
		log.Printf("Error Failed To Update Topup Status Id : %s", topupId.String())
	}
}

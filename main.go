package main

import (
	"ahsan_payverificator/database"
	mootapoolsRepo "ahsan_payverificator/moota_pools/repository"
	mootapoolsUsecase "ahsan_payverificator/moota_pools/usecase"
	"ahsan_payverificator/routes"
	transactionPoolRepo "ahsan_payverificator/transaction_pools/repository"
	transactionPoolUsecase "ahsan_payverificator/transaction_pools/usecase"
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	fmt.Println("Loading Ahsan Payment Service")

	errEnv := godotenv.Load()
	if errEnv != nil {
		log.Fatal("Error Loading Env File")
	}

	db := database.GetInstance()
	m := database.GetMigrations(db)

	errMigration := m.Migrate()

	if errMigration != nil {
		println("Error In Migrating")
	}

	api := echo.New()
	// api.Use(middleware.Logger())

	//initializatio of repository
	mootapoolRepo := mootapoolsRepo.NewDbMootaRepository(db)
	transactionPoolRepo := transactionPoolRepo.NewDbTransactionPoolRepository(db)
	//initializaiton of usecase
	mootapoolusecase := mootapoolsUsecase.NewDbMootaPoolUsecase(mootapoolRepo)
	transactionPoolUsecase := transactionPoolUsecase.NewDbTransactionPoolUsecase(transactionPoolRepo)

	routes.DefineApiRoute(api,
		mootapoolusecase,
		transactionPoolUsecase,
	)

	server := echo.New()
	server.Any("/*", func(c echo.Context) (err error) {
		req := c.Request()
		res := c.Response()
		if req.URL.Path[:4] == "/api" {
			api.ServeHTTP(res, req)
		}

		return
	})

	//Kafka Initialization
	// var requestInbox goka.Stream
	// var ahsanGroup goka.Group

	// requestInbox = "request-payment-in"
	// ahsanGroup = "ahsan-payment"

	// go businesslayer.RunProcessor(requestInbox, ahsanGroup)
	server.Logger.Fatal(server.Start(":1200"))

}

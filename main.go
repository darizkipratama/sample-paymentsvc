package main

import (
	ahsanWalletRepo "ahsan_payverificator/ahsan_wallet/repository"
	ahsanWalletUsecase "ahsan_payverificator/ahsan_wallet/usecase"
	ahsanWalletTransRepo "ahsan_payverificator/ahsan_wallet_transaction/repository"
	ahsanWalletTransUsecase "ahsan_payverificator/ahsan_wallet_transaction/usecase"
	"ahsan_payverificator/businesslayer"
	"ahsan_payverificator/common"
	"ahsan_payverificator/config"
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
	"github.com/lovoo/goka"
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
	ahsanWalletRepo := ahsanWalletRepo.NewDbAhsanWalletRepository(db)
	ahsanWalletTransRepo := ahsanWalletTransRepo.NewDbAhsanWalletTransactionRepository(db)
	mootapoolRepo := mootapoolsRepo.NewDbMootaRepository(db)
	transactionPoolRepo := transactionPoolRepo.NewDbTransactionPoolRepository(db)
	//initializaiton of usecase
	ahsanwalletusecase := ahsanWalletUsecase.NewAhsanWalletUsecase(ahsanWalletRepo)
	ahsanwallettransusecase := ahsanWalletTransUsecase.NewAhsanWalletTransactionUsecase(ahsanWalletTransRepo)
	mootapoolusecase := mootapoolsUsecase.NewDbMootaPoolUsecase(mootapoolRepo)
	transactionPoolUsecase := transactionPoolUsecase.NewDbTransactionPoolUsecase(transactionPoolRepo)

	routes.DefineApiRoute(api,
		ahsanwalletusecase,
		ahsanwallettransusecase,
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

	//Enc test
	// test, _ := common.EncryBalance(151200)
	// fmt.Print(test)
	dec, _ := common.DecryBalance("OTDiaxo=")
	fmt.Print(dec)

	//Kafka Initialization
	var tmc *goka.TopicManagerConfig
	var requestInbox goka.Stream
	var topupInbox goka.Stream
	var transactionInbox goka.Stream
	var updatePaymentOutbox goka.Stream
	var ahsanGroup goka.Group
	//Initialization Channel in-out
	requestInbox = "request-payment-in"
	topupInbox = "request-topup-out"
	transactionInbox = "request-transaction-out"
	updatePaymentOutbox = "update-payment-in"
	ahsanGroup = "ahsan-payment"

	config := config.KafkaNew().(*config.KafkaConfig)

	tmc = goka.NewTopicManagerConfig()
	tmc.Table.Replication = 1
	tmc.Stream.Replication = 1
	tm, err := goka.NewTopicManager(config.KafkaBrokers, goka.DefaultConfig(), tmc)
	if err != nil {
		log.Fatalf("error creating topic manager: %v", err)
	}
	defer tm.Close()

	for _, topicName := range []string{string(requestInbox), string(topupInbox), string(transactionInbox), string(updatePaymentOutbox)} {
		err = tm.EnsureStreamExists(topicName, 2)
		if err != nil {
			log.Printf("Error creating kafka topic %s: %v", topicName, err)
		}
	}

	init := make(chan struct{})

	go businesslayer.RunProcessor(ahsanGroup, init, tmc)

	server.Logger.Fatal(server.Start(":1200"))

}
